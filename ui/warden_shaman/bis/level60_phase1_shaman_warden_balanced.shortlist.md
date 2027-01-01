# Shortlist: shaman_warden_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `881661d095ec84eb1eb8`, in 6m7s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.3% (above 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 60.4% (below uncrushable).

Final set: hit 9.3% (above 8% hit), Defense 368.0 (below 440 Defense), miss+dodge+parry+block 61.9% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 5.0649, MeleeHaste 4.4367, Crit 3.8658, Dodge 2.8935, Parry 2.6932, Block -1.1829
- below 8% hit: Hit 10.6963, Crit 3.2634, Parry 2.7980, Dodge 2.3588, Block -1.8740, MeleeHaste 1.8282
- above 8% hit: Expertise 5.0649, MeleeHaste 4.4367, Crit 3.8658, Dodge 2.8935, Parry 2.6932, Block -1.1829
- below 440 Defense: Parry 4.8750, Dodge 4.2476, MeleeHaste 3.2382, Crit 2.8870, Expertise 2.2653, Block -1.8832
- above 440 Defense: Parry 7.9358, Dodge 7.7712, Expertise 6.0062, Crit 4.2935, MeleeHaste 3.8764, Block 2.8883
- below uncrushable: Parry 8.1298, Dodge 7.7525, Expertise 4.9176, Block 4.1305, MeleeHaste 3.8991, Crit 3.5974
- above uncrushable: Parry 16.9445, Dodge 16.4465, Block 12.1447, Expertise 5.1265, MeleeHaste 4.4342, Crit 4.0896

## head (47 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 35.2 |  |  |  | 35.2 | 44.7 | 35.2 | 40.9 | 47.7 | 50.6 | 64.0 | top, current |  |
| 2 | Mask of the Dreadmother (278936) | 36.1 |  |  |  | 36.1 | 33.0 | 36.1 | 46.5 | 46.5 | 49.6 | 63.8 | top |  |
| 3 | Howling Peak Helm (279515) | 34.8 |  |  |  | 34.8 | 31.0 | 34.8 | 39.3 | 44.9 | 47.6 | 58.8 | top |  |
| 4 | Roostkeeper's Visage (278273) | 41.7 |  |  |  | 41.7 | 36.6 | 41.7 | 48.0 | 47.9 | 48.0 | 57.2 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 36.2 |  |  |  | 36.2 | 29.7 | 36.2 | 36.3 | 46.6 | 45.7 | 55.1 | top |  |
| 6 | Outlaw's Collar (279253) | 34.2 |  |  |  | 34.2 | 30.1 | 34.2 | 38.5 | 45.4 | 44.3 | 53.2 | top |  |
| 7 | Helm of Narv (2245) | 36.4 |  |  |  | 36.4 | 33.6 | 36.4 | 41.2 | 45.0 | 44.3 | 51.3 | top, guide |  |
| 8 | Shapeshifter's Helm (270117) | 23.3 |  |  |  | 23.3 | 20.0 | 23.3 | 30.9 | 32.7 | 37.1 | 50.7 | top |  |
| 9 | Spiritcaller Headdress (280963) | 37.1 |  |  | 0.7 | 37.8 | 50.2 | 37.8 | 38.3 | 38.4 | 36.8 | 35.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Mask of Festering Madness (278237) | 24.5 |  |  |  | 24.5 | 34.2 | 24.5 | 31.0 | 37.1 | 39.0 | 50.1 | top |  |
| 11 | Starsong Circlet (278457) | 28.8 |  |  |  | 28.8 | 50.0 | 28.8 | 29.7 | 30.5 | 29.0 | 27.5 | top |  |
| 12 | Beaststalker's Cap (16677) | 30.7 |  |  | 1.3 | 32.0 | 28.8 | 32.0 | 35.5 | 39.7 | 41.1 | 49.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Black Dragonscale Helm (252605) | 29.4 |  |  |  | 29.4 | 26.2 | 29.4 | 29.7 | 35.3 | 38.8 | 48.6 | top |  |
| 14 | Dinofrill Casque (280019) | 33.6 |  |  |  | 33.6 | 30.1 | 33.6 | 36.5 | 41.4 | 40.7 | 48.0 | top, guide |  |
| 15 | Backwood Helm (18421) | 30.2 |  |  |  | 30.2 | 26.7 | 30.2 | 32.1 | 37.3 | 38.6 | 47.0 | top, guide |  |
| 16 | Helm of the Murkwatch (278417) | 34.7 |  |  |  | 34.7 | 46.5 | 34.7 | 34.1 | 33.6 | 32.6 | 32.2 | top |  |
| 17 | Hood of Fractured Halls (278972) | 27.2 |  |  |  | 27.2 | 43.5 | 27.2 | 31.3 | 35.9 | 37.3 | 45.6 | top |  |
| 18 | Spiritcaller Crown (280957) | 42.1 |  |  | 1.9 | 44.0 | 41.1 | 44.0 | 41.7 | 44.2 | 41.9 | 41.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Triumphant Skullcap of Agility (15684, suffix 370) | 18.1 |  |  |  | 18.1 | 14.9 | 18.1 | 22.4 | 28.1 | 31.8 | 44.1 | top |  |
| 19 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 26.5 |  |  |  | 26.5 | 23.5 | 26.5 | 30.5 | 34.3 | 35.1 | 42.9 | top |  |
| 20 | Masterwork Circlet of Agility (10272, suffix 370) | 18.0 |  |  |  | 18.0 | 14.7 | 18.0 | 22.2 | 27.9 | 31.6 | 43.9 | top |  |
| 21 | Warbear Helm (252485) | 30.8 |  |  |  | 30.8 | 28.9 | 30.8 | 35.5 | 38.9 | 37.6 | 42.8 | top |  |
| 22 | Mercurial Circlet of Agility (10160, suffix 369) | 17.6 |  |  |  | 17.6 | 14.4 | 17.6 | 21.7 | 27.1 | 30.7 | 42.6 | top |  |
| 23 | Magnificent Helmet of Agility (15670, suffix 369) | 17.4 |  |  |  | 17.4 | 14.2 | 17.4 | 21.5 | 27.0 | 30.6 | 42.4 | top |  |
| 24 | Shadowcraft Cap (16707) | 22.8 |  |  | 1.3 | 24.1 | 21.4 | 24.1 | 28.6 | 33.2 | 34.3 | 42.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Savage Gladiator Helm (11729) | 30.0 |  |  | 2.2 | 32.2 | 30.1 | 32.2 | 35.5 | 37.9 | 37.1 | 41.7 | top, guide |  |
| 28 | Mask of the Unforgiven (13404) | 20.9 |  |  |  | 20.9 | 40.3 | 20.9 | 24.1 | 23.4 | 23.8 | 29.3 | top |  |
| 32 | Helmet of Ten Storms (16947) | 39.3 |  |  |  | 39.3 | 37.0 | 39.3 | 38.4 | 39.1 | 38.0 | 38.0 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Bone Ring Helm (14539) | 28.6 |  |  |  | 28.6 | 26.7 | 28.6 | 33.5 | 33.5 | 33.1 | 38.0 | top |  |
| 41 | Phantomspeaker Mask (278450) | 36.8 |  |  |  | 36.8 | 35.0 | 36.8 | 34.6 | 35.4 | 34.4 | 34.6 | top |  |
| 42 | Face of The Five Thunders (227021) | 35.3 |  |  | 1.5 | 36.7 | 35.9 | 36.7 | 35.0 | 36.1 | 34.7 | 35.0 | top |  |
| 45 | Crown of the Hollow Queen (278615) | 23.9 |  |  |  | 23.9 | 35.9 | 23.9 | 24.5 | 25.2 | 24.2 | 23.1 | top |  |
| 46 | Coif of The Five Thunders (227002) | 33.7 |  |  | 1.5 | 35.2 | 35.5 | 35.2 | 33.3 | 34.6 | 33.8 | 33.7 | top |  |
| 48 | Skyfury Helm (20134) | 35.2 |  |  |  | 35.2 | 33.7 | 35.2 | 33.3 | 34.9 | 33.1 | 33.6 | top |  |
| 55 | Crown of Tyranny (13359) | 33.3 |  |  |  | 33.3 | 32.2 | 33.3 | 33.4 | 34.5 | 31.1 | 31.0 | top |  |
| 56 | Dreamcaller's Visage (278206) | 34.4 |  |  |  | 34.4 | 32.9 | 34.4 | 33.9 | 33.6 | 32.4 | 31.8 | top |  |
| 57 | Spiritcaller Helmet (280951) | 33.6 |  |  | 0.5 | 34.1 | 32.8 | 34.1 | 33.0 | 32.4 | 32.0 | 31.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 61 | Crown of The Five Thunders (227013) | 31.7 |  |  | 1.5 | 33.1 | 31.4 | 33.1 | 31.1 | 32.0 | 31.0 | 31.2 | top |  |
| 74 | Coif of Elements (16667) | 27.9 |  |  | 1.6 | 29.5 | 28.9 | 29.5 | 28.2 | 27.8 | 27.9 | 27.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Defias Enforcer's Mask (287019) | 23.7 |  |  |  | 23.7 | 19.5 | 23.7 | 22.0 | 25.8 | 22.7 | 22.4 | unvalued: set not in the sim |  |
| 116 | Wildheart Cowl (16720) | 17.8 |  |  | 2.4 | 20.2 | 19.7 | 20.2 | 19.3 | 19.1 | 19.5 | 19.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Mask (16698) | 18.5 |  |  | 1.6 | 20.1 | 19.7 | 20.1 | 19.7 | 19.9 | 19.7 | 19.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Devout Crown (16693) | 16.4 |  |  | 1.6 | 18.0 | 17.5 | 18.0 | 17.4 | 17.5 | 17.6 | 17.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Magister's Crown (16686) | 16.2 |  |  | 1.6 | 17.8 | 17.7 | 17.8 | 17.0 | 17.2 | 17.5 | 17.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | The Postmaster's Band (13390) | 16.2 |  |  | 1.5 | 17.7 | 17.4 | 17.7 | 16.8 | 17.0 | 17.3 | 17.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 2.7 |  |  |  | 2.7 | 2.6 | 2.7 | 2.5 | 2.3 | 2.3 | 2.4 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (50 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 9.0 |  |  |  | 9.0 | 6.9 | 9.0 | 15.5 | 19.0 | 22.3 | 39.7 | top, guide |  |
| 2 | Oath of Elune (278538) | 17.7 |  |  |  | 17.7 | 16.3 | 17.7 | 23.5 | 25.8 | 26.0 | 38.5 | top |  |
| 3 | Evil Eye Pendant (18381) | 8.4 |  |  |  | 8.4 | 6.0 | 8.4 | 15.5 | 16.7 | 21.3 | 34.0 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 11.5 |  |  |  | 11.5 | 9.8 | 11.5 | 15.9 | 20.5 | 22.0 | 29.9 | top, guide |  |
| 5 | Locket of Forbidden Love (279498) | 18.6 |  |  |  | 18.6 | 12.5 | 18.6 | 16.9 | 25.2 | 23.4 | 28.4 | top, current |  |
| 6 | Verek's Collar (11755) | 9.9 |  |  |  | 9.9 | 9.0 | 9.9 | 13.7 | 16.4 | 16.9 | 28.0 | top, guide |  |
| 7 | Prismatic Pendant of Eluding (12048, suffix 1772) | 4.9 |  |  |  | 4.9 | 3.5 | 4.9 | 8.0 | 13.6 | 14.7 | 27.3 | top |  |
| 7 | Prismatic Pendant of the Defender (12048, suffix 990423) | 10.5 |  |  |  | 10.5 | 9.8 | 10.5 | 13.8 | 12.7 | 13.2 | 16.3 | top |  |
| 8 | Great Bear's Mark (278323) | 19.5 |  |  |  | 19.5 | 15.0 | 19.5 | 21.1 | 23.5 | 22.8 | 27.0 | top |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 11.0 |  |  |  | 11.0 | 9.5 | 11.0 | 17.7 | 14.6 | 17.7 | 26.3 | top |  |
| 10 | Jungle Necklace of Eluding (12046, suffix 1769) | 4.7 |  |  |  | 4.7 | 3.4 | 4.7 | 7.5 | 12.9 | 13.9 | 26.1 | top |  |
| 10 | Jungle Necklace of the Defender (12046, suffix 990424) | 10.0 |  |  |  | 10.0 | 9.3 | 10.0 | 13.2 | 12.1 | 12.6 | 15.8 | top |  |
| 11 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 4.5 |  |  |  | 4.5 | 3.2 | 4.5 | 7.1 | 12.3 | 13.2 | 24.9 | top |  |
| 12 | Swamp Pendant of Eluding (12045, suffix 1767) | 4.5 |  |  |  | 4.5 | 3.2 | 4.5 | 7.1 | 12.3 | 13.2 | 24.9 | top |  |
| 13 | Hunter's Trophy (278980) | 8.7 |  |  |  | 8.7 | 24.3 | 8.7 | 11.8 | 14.7 | 15.2 | 20.0 | top |  |
| 14 | Arctic Pendant of Eluding (12044, suffix 1764) | 4.2 |  |  |  | 4.2 | 3.1 | 4.2 | 6.7 | 11.6 | 12.4 | 23.7 | top |  |
| 15 | Scout's Medallion (19534) | 8.8 |  |  |  | 8.8 | 7.1 | 8.8 | 12.4 | 16.0 | 17.0 | 23.1 | top |  |
| 16 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 6.3 | 11.0 | 11.6 | 22.5 | top |  |
| 17 | Vermilion Necklace of Eluding (12027, suffix 1760) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 6.3 | 11.0 | 11.6 | 22.5 | top |  |
| 17 | Vermilion Necklace of the Defender (12027, suffix 990424) | 10.0 |  |  |  | 10.0 | 9.3 | 10.0 | 13.2 | 12.1 | 12.6 | 15.8 | top |  |
| 18 | Obsidian Pendant of Eluding (12035, suffix 1760) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 6.3 | 11.0 | 11.6 | 22.5 | top |  |
| 18 | Obsidian Pendant of the Defender (12035, suffix 990244) | 9.3 |  |  |  | 9.3 | 8.5 | 9.3 | 12.4 | 11.3 | 11.9 | 15.1 | top |  |
| 19 | Granite Necklace of Eluding (12036, suffix 1760) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 6.3 | 11.0 | 11.6 | 22.5 | top |  |
| 19 | Granite Necklace of the Defender (12036, suffix 990424) | 10.0 |  |  |  | 10.0 | 9.3 | 10.0 | 13.2 | 12.1 | 12.6 | 15.8 | top |  |
| 20 | Horn of Ve'han (275736) | 9.1 |  |  |  | 9.1 | 22.0 | 9.1 | 12.9 | 11.4 | 12.4 | 16.5 | top |  |
| 22 | Selenium Chain of Eluding (12025, suffix 1757) | 3.8 |  |  |  | 3.8 | 2.9 | 3.8 | 5.9 | 10.3 | 10.8 | 21.3 | top |  |
| 23 | Marble Necklace of Eluding (12034, suffix 1757) | 3.8 |  |  |  | 3.8 | 2.9 | 3.8 | 5.9 | 10.3 | 10.8 | 21.3 | top |  |
| 24 | Skywarden Pendant (278298) | 8.1 |  |  |  | 8.1 | 17.1 | 8.1 | 10.5 | 14.3 | 15.1 | 20.7 | top |  |
| 25 | Onyxia Tooth Pendant (18404) | 9.8 |  |  |  | 9.8 | 19.0 | 9.8 | 10.7 | 13.9 | 13.3 | 16.6 | top |  |
| 26 | Star of Mystaria (12103) | 5.3 |  |  |  | 5.3 | 19.0 | 5.3 | 5.4 | 5.6 | 5.4 | 5.1 | top |  |
| 27 | Gorget of Remorse (278475) | 16.1 |  |  |  | 16.1 | 17.5 | 16.1 | 14.3 | 18.7 | 16.0 | 15.9 | top |  |
| 28 | Scout's Medallion (19535) | 7.1 |  |  |  | 7.1 | 5.7 | 7.1 | 9.9 | 12.8 | 13.6 | 18.5 | top |  |
| 29 | Artifact Seeker's Pendant (277202) | 11.0 |  |  |  | 11.0 | 10.2 | 11.0 | 13.6 | 15.7 | 15.5 | 18.5 | top |  |
| 30 | King's Covenant (278495) | 6.1 |  |  |  | 6.1 | 18.4 | 6.1 | 5.6 | 5.8 | 6.1 | 6.1 | top |  |
| 31 | Mark of Captivity (287024) | 10.8 |  |  |  | 10.8 | 10.1 | 10.8 | 14.7 | 13.3 | 14.1 | 18.2 | top |  |
| 33 | Nacreous Shell Necklace (22403) | 7.0 |  |  |  | 7.0 | 17.7 | 7.0 | 7.1 | 7.3 | 7.0 | 6.8 | top |  |
| 34 | Everstaring Abomination Eye (284097) | 7.3 |  |  |  | 7.3 | 17.5 | 7.3 | 8.1 | 8.3 | 7.2 | 6.8 | top |  |
| 35 | Shockseed Amulet (278546) | 15.0 |  |  |  | 15.0 | 15.8 | 15.0 | 15.3 | 17.5 | 15.5 | 15.0 | top |  |
| 36 | Woven Ivy Necklace (19159) | 8.5 |  |  |  | 8.5 | 7.6 | 8.5 | 11.0 | 13.3 | 13.5 | 17.1 | top |  |
| 37 | Beads of Ogre Might (22150) | 5.8 |  |  |  | 5.8 | 16.7 | 5.8 | 6.3 | 6.5 | 5.7 | 5.5 | top |  |
| 38 | Whisperchain Amulet (278453) | 13.7 |  |  |  | 13.7 | 12.5 | 13.7 | 14.9 | 16.4 | 14.6 | 14.6 | top |  |
| 39 | Eskhandar's Collar (18205) | 12.2 |  |  | 1.3 | 13.4 | 12.9 | 13.4 | 13.4 | 15.1 | 13.1 | 13.2 | top |  |
| 40 | Riptide Pendant (278933) | 12.3 |  |  |  | 12.3 | 12.1 | 12.3 | 12.2 | 13.9 | 12.2 | 12.5 | top |  |
| 42 | Sentimental Locket (276740) | 2.4 |  |  |  | 2.4 | 13.0 | 2.4 | 3.6 | 3.5 | 3.6 | 3.5 | top |  |
| 44 | Pendant of Celerity (22340) | 2.2 |  |  |  | 2.2 | 12.0 | 2.2 | 4.1 | 6.4 | 7.7 | 12.0 | top |  |
| 45 | Umbrinoth's Heart (278913) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | 11.3 | 11.6 | 11.1 | 10.8 | top |  |
| 46 | Lady Maye's Pendant (14558) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | 11.0 | 11.3 | 11.1 | 10.8 | top |  |
| 49 | Darkspear Warding Pendant (272072) | 10.1 |  |  |  | 10.1 | 9.7 | 10.1 | 10.8 | 11.1 | 10.1 | 9.6 | top |  |
| 51 | Orb of the Darkmoon (19426) | 10.3 |  |  |  | 10.3 | 10.2 | 10.3 | 10.7 | 11.0 | 10.2 | 9.9 | top |  |
| 81 | Lei of Lilies (1315) | 5.9 |  |  |  | 5.9 | 5.3 | 5.9 | 6.3 | 6.4 | 5.9 | 5.6 | unvalued: unmodelled use |  |

## shoulder (48 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 31.8 |  |  |  | 31.8 | 28.7 | 31.8 | 41.9 | 40.9 | 44.3 | 58.2 | top |  |
| 2 | Darkspear Epaulets (272106) | 29.8 |  |  |  | 29.8 | 25.6 | 29.8 | 33.7 | 40.6 | 42.4 | 54.3 | top, guide |  |
| 3 | Defiler's Chain Pauldrons (20158) | 30.8 |  |  | 1.8 | 32.6 | 29.6 | 32.6 | 36.0 | 40.0 | 41.7 | 50.0 | top, guide |  |
| 4 | Skullforged Pauldrons (278925) | 29.4 |  |  |  | 29.4 | 26.3 | 29.4 | 32.3 | 36.7 | 39.4 | 48.8 | top |  |
| 5 | Darkspear Pauldrons (272105) | 22.8 |  |  |  | 22.8 | 18.9 | 22.8 | 27.2 | 34.6 | 36.4 | 48.2 | top |  |
| 6 | Doomwarden Spaulders (278987) | 35.5 |  |  |  | 35.5 | 29.3 | 35.5 | 39.0 | 40.6 | 40.5 | 48.2 | top |  |
| 7 | Spaulders of the King's Hunt (278410) | 29.6 |  |  |  | 29.6 | 38.4 | 29.6 | 32.5 | 36.2 | 38.0 | 45.9 | top |  |
| 8 | Defiler's Leather Shoulders (20194) | 26.7 |  |  | 1.8 | 28.5 | 26.3 | 28.5 | 32.3 | 36.1 | 36.8 | 44.2 | top |  |
| 9 | Pauldrons of the Hollow God (278431) | 26.8 |  |  |  | 26.8 | 42.3 | 26.8 | 25.4 | 24.8 | 24.9 | 24.8 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 22.3 |  |  |  | 22.3 | 19.4 | 22.3 | 25.9 | 30.4 | 32.8 | 42.1 | top |  |
| 11 | Defiler's Mail Pauldrons (20203) | 30.8 |  |  | 1.8 | 32.6 | 30.8 | 32.6 | 33.7 | 35.6 | 36.3 | 40.3 | top |  |
| 12 | Bone Golem Shoulders (18686) | 23.1 |  |  |  | 23.1 | 20.5 | 23.1 | 25.9 | 29.7 | 31.9 | 40.0 | top, guide |  |
| 13 | Spiritcaller Spaulders (280956) | 37.3 |  |  | 1.9 | 39.2 | 34.9 | 39.2 | 35.8 | 39.4 | 37.2 | 37.2 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Defiler's Lizardhide Shoulders (20175) | 27.7 |  |  | 1.5 | 29.2 | 27.6 | 29.2 | 31.4 | 33.8 | 34.2 | 39.0 | top |  |
| 15 | Wyrmtongue Shoulders (13358) | 16.2 |  |  |  | 16.2 | 13.5 | 16.2 | 20.8 | 25.9 | 28.0 | 37.7 | top |  |
| 16 | Shadowcraft Spaulders (16708) | 15.3 |  |  | 1.3 | 16.6 | 16.1 | 16.6 | 20.9 | 25.8 | 27.8 | 37.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Twin Fang Mantle (278660) | 23.9 |  |  |  | 23.9 | 27.9 | 23.9 | 26.8 | 30.0 | 30.8 | 36.5 | top |  |
| 18 | Spaulders of Lost Paths (278421) | 19.5 |  |  |  | 19.5 | 27.9 | 19.5 | 23.7 | 27.6 | 28.4 | 35.8 | top |  |
| 19 | Skyhowl Spaulder (278959) | 22.8 |  |  |  | 22.8 | 35.7 | 22.8 | 21.7 | 21.7 | 22.2 | 21.5 | top |  |
| 20 | Auroral Epaulets (278607) | 13.0 |  |  |  | 13.0 | 35.7 | 13.0 | 11.8 | 11.6 | 12.1 | 12.2 | top |  |
| 21 | Pauldrons of The Five Thunders (227003) | 24.0 |  |  | 1.5 | 25.4 | 35.6 | 25.4 | 24.6 | 24.1 | 23.7 | 23.6 | top |  |
| 22 | Spaulders of the Unseen (13116) | 15.0 |  |  |  | 15.0 | 12.4 | 15.0 | 19.1 | 23.9 | 26.3 | 35.6 | top |  |
| 23 | Demondash Spaulders (18320) | 23.4 |  |  |  | 23.4 | 21.5 | 23.4 | 26.2 | 28.9 | 29.5 | 35.3 | top |  |
| 24 | Golem Fitted Pauldrons (22212) | 24.0 |  |  |  | 24.0 | 21.8 | 24.0 | 26.6 | 29.1 | 29.6 | 34.8 | top |  |
| 25 | Spiritcaller Spaulders (273934) | 32.6 |  |  | 1.9 | 34.5 | 30.6 | 34.5 | 31.5 | 34.8 | 32.8 | 32.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Beaststalker's Mantle (16679) | 24.6 |  |  | 1.3 | 25.9 | 23.7 | 25.9 | 27.9 | 29.9 | 30.3 | 34.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Spiritcaller Mantle (280962) | 33.9 |  |  | 0.7 | 34.5 | 33.3 | 34.5 | 33.0 | 33.8 | 32.2 | 32.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Savage Gladiator Shoulders (277117) | 21.5 |  |  | 2.2 | 23.7 | 33.9 | 23.7 | 24.0 | 23.6 | 22.2 | 22.0 | top |  |
| 33 | Deepburn Mantle (278946) | 18.2 |  |  |  | 18.2 | 33.6 | 18.2 | 17.5 | 18.9 | 17.4 | 17.6 | top |  |
| 36 | Dreamless Sky Epaulets (278441) | 17.0 |  |  |  | 17.0 | 31.9 | 17.0 | 16.6 | 16.7 | 16.5 | 16.2 | top |  |
| 38 | Stormshroud Shoulders (15058) | 18.7 |  |  | 0.2 | 18.9 | 17.2 | 18.9 | 19.7 | 24.5 | 22.7 | 31.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 42 | Gravesilk Mantle (278942) | 30.4 |  |  |  | 30.4 | 29.3 | 30.4 | 29.8 | 29.4 | 28.5 | 28.1 | top |  |
| 43 | Spiritcaller Mantle (276540) | 29.5 |  |  | 0.7 | 30.2 | 29.0 | 30.2 | 28.8 | 29.6 | 28.1 | 28.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 45 | Spaulders of The Five Thunders (227019) | 28.6 |  |  | 1.5 | 30.1 | 25.8 | 30.1 | 26.6 | 29.8 | 28.3 | 28.4 | top |  |
| 46 | Spiritcaller Epaulets (280944) | 29.3 |  |  | 0.5 | 29.8 | 28.8 | 29.8 | 28.9 | 28.3 | 27.8 | 27.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Truestrike Shoulders (12927) | 12.9 |  |  |  | 12.9 | 28.8 | 12.9 | 13.2 | 13.1 | 12.1 | 11.9 | top |  |
| 58 | Darkspear Shoulderguards (272958) | 27.9 |  |  |  | 27.9 | 27.3 | 27.9 | 26.5 | 26.0 | 26.1 | 25.9 | top |  |
| 62 | Eternity Pauldrons (279255) | 27.1 |  |  |  | 27.1 | 25.8 | 27.1 | 27.1 | 26.5 | 25.2 | 24.8 | top |  |
| 63 | Crystalline Pauldrons (279904) | 26.7 |  |  |  | 26.7 | 25.6 | 26.7 | 26.6 | 26.8 | 24.9 | 24.7 | top |  |
| 65 | Spiritcaller Epaulets (273938) | 25.4 |  |  | 0.5 | 25.9 | 25.1 | 25.9 | 25.2 | 24.6 | 24.2 | 23.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 71 | Pauldrons of Elements (16669) | 23.8 |  |  | 1.6 | 25.4 | 25.5 | 25.4 | 25.1 | 25.0 | 24.4 | 23.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Mantle of The Five Thunders (227011) | 22.8 |  |  | 1.5 | 24.3 | 23.3 | 24.3 | 23.3 | 22.8 | 22.6 | 22.4 | set partner |  |
| 109 | Wildheart Spaulders (16718) | 15.3 |  |  | 2.4 | 17.7 | 17.2 | 17.7 | 17.0 | 16.8 | 17.0 | 16.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Mantle (16701) | 15.2 |  |  | 1.6 | 16.9 | 16.6 | 16.9 | 17.0 | 17.1 | 16.5 | 16.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Defias Enforcer's Shoulderpads (276741) | 16.2 |  |  |  | 16.2 | 15.8 | 16.2 | 16.3 | 17.0 | 15.3 | 15.2 | unvalued: set not in the sim |  |
| 136 | Magister's Mantle (16689) | 11.7 |  |  | 1.6 | 13.3 | 13.2 | 13.3 | 12.6 | 12.6 | 12.9 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Devout Mantle (16695) | 9.9 |  |  | 1.6 | 11.5 | 11.3 | 11.5 | 10.5 | 10.5 | 11.2 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 2.5 |  |  |  | 2.5 | 2.4 | 2.5 | 2.3 | 2.1 | 2.1 | 2.2 | unvalued: set not in the sim |  |

## back (46 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 13.1 |  |  |  | 13.1 | 10.6 | 13.1 | 18.1 | 25.5 | 27.0 | 42.8 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 22.7 |  |  |  | 22.7 | 15.5 | 22.7 | 23.1 | 26.9 | 26.9 | 33.2 | top, current |  |
| 3 | Phantom Commander Cloak (278259) | 8.2 |  |  |  | 8.2 | 6.0 | 8.2 | 12.3 | 17.5 | 20.5 | 30.4 | top |  |
| 4 | Omenfur Pelt (278962) | 11.6 |  |  |  | 11.6 | 23.4 | 11.6 | 15.6 | 19.7 | 21.1 | 28.6 | top |  |
| 5 | Regent's Veil (278550) | 17.8 |  |  |  | 17.8 | 27.5 | 17.8 | 21.7 | 20.6 | 20.2 | 23.1 | top |  |
| 6 | Shadow Prowler's Cloak (22269) | 10.4 |  |  |  | 10.4 | 8.5 | 10.4 | 13.9 | 17.6 | 18.9 | 25.5 | top |  |
| 7 | Shroud of Bygone Thrones (278514) | 15.2 |  |  |  | 15.2 | 14.1 | 15.2 | 17.6 | 20.3 | 21.0 | 25.4 | top |  |
| 8 | Redoubt Cloak (18495) | 15.1 |  |  |  | 15.1 | 13.7 | 15.1 | 20.4 | 18.2 | 19.5 | 25.3 | top, guide |  |
| 9 | Astral Veil (278539) | 13.1 |  |  |  | 13.1 | 24.8 | 13.1 | 13.1 | 13.2 | 12.7 | 12.5 | top |  |
| 10 | Decayer's Drape (278270) | 11.7 |  |  |  | 11.7 | 24.7 | 11.7 | 12.7 | 13.5 | 12.6 | 11.5 | top |  |
| 11 | Eskhandar's Pelt (18204) | 12.7 |  |  | 1.3 | 14.0 | 24.0 | 14.0 | 13.6 | 15.1 | 13.4 | 13.6 | top |  |
| 12 | Cloak of the Unerring (278412) | 13.3 |  |  |  | 13.3 | 23.5 | 13.3 | 15.4 | 17.1 | 16.9 | 19.6 | top |  |
| 13 | Stalwart Cloak (272415) | 13.0 |  |  |  | 13.0 | 23.1 | 13.0 | 13.6 | 13.4 | 12.2 | 11.9 | top |  |
| 14 | Blisterbane Wrap (12552) | 7.4 |  |  |  | 7.4 | 5.6 | 7.4 | 11.1 | 14.4 | 16.2 | 22.5 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 14.7 |  |  |  | 14.7 | 13.6 | 14.7 | 16.9 | 18.8 | 18.5 | 21.6 | top, guide |  |
| 16 | Cape of the Black Baron (13340) | 6.9 |  |  |  | 6.9 | 5.7 | 6.9 | 9.6 | 13.0 | 14.8 | 21.3 | top |  |
| 17 | Predator's Shroud (287044) | 12.4 |  |  |  | 12.4 | 11.2 | 12.4 | 15.0 | 17.2 | 17.0 | 20.5 | top |  |
| 18 | Dark Phantom Cape (13122) | 5.2 |  |  |  | 5.2 | 3.6 | 5.2 | 7.7 | 11.1 | 13.2 | 19.7 | top |  |
| 19 | Blackveil Cape (11626) | 5.9 |  |  |  | 5.9 | 4.7 | 5.9 | 8.4 | 11.5 | 13.4 | 19.5 | top |  |
| 20 | Master's Cloak of Agility (10249, suffix 267) | 5.0 |  |  |  | 5.0 | 3.5 | 5.0 | 7.7 | 11.1 | 13.0 | 19.5 | top |  |
| 20 | Master's Cloak of the Defender (10249, suffix 990424) | 11.6 |  |  |  | 11.6 | 10.8 | 11.6 | 14.7 | 13.5 | 14.1 | 17.3 | top |  |
| 20 | Master's Cloak of the Monkey (10249, suffix 611) | 9.4 |  |  |  | 9.4 | 8.0 | 9.4 | 11.8 | 14.2 | 14.6 | 18.6 | top |  |
| 21 | Adventurer's Cape of Agility (10258, suffix 267) | 5.0 |  |  |  | 5.0 | 3.5 | 5.0 | 7.7 | 11.1 | 13.0 | 19.5 | top |  |
| 21 | Adventurer's Cape of the Defender (10258, suffix 990424) | 11.6 |  |  |  | 11.6 | 10.8 | 11.6 | 14.7 | 13.5 | 14.1 | 17.3 | top |  |
| 22 | Masterwork Cape of Agility (10267, suffix 267) | 5.0 |  |  |  | 5.0 | 3.5 | 5.0 | 7.7 | 11.1 | 13.0 | 19.5 | top |  |
| 22 | Masterwork Cape of the Defender (10267, suffix 990424) | 11.6 |  |  |  | 11.6 | 10.8 | 11.6 | 14.7 | 13.5 | 14.1 | 17.3 | top |  |
| 22 | Masterwork Cape of the Monkey (10267, suffix 611) | 9.4 |  |  |  | 9.4 | 8.0 | 9.4 | 11.8 | 14.2 | 14.6 | 18.6 | top |  |
| 23 | Supreme Cape of Agility (15437, suffix 267) | 5.0 |  |  |  | 5.0 | 3.5 | 5.0 | 7.7 | 11.1 | 13.0 | 19.5 | top |  |
| 23 | Supreme Cape of the Defender (15437, suffix 990424) | 11.6 |  |  |  | 11.6 | 10.8 | 11.6 | 14.7 | 13.5 | 14.1 | 17.3 | top |  |
| 24 | Howler's Furs (272414) | 8.6 |  |  |  | 8.6 | 19.5 | 8.6 | 9.1 | 9.2 | 8.3 | 8.1 | top |  |
| 26 | Mercurial Cloak of Agility (10159, suffix 267) | 5.0 |  |  |  | 5.0 | 3.4 | 5.0 | 7.7 | 11.0 | 13.0 | 19.4 | top |  |
| 28 | Cloak of Warding (18413) | 12.7 |  |  |  | 12.7 | 11.6 | 12.7 | 15.0 | 12.8 | 14.8 | 19.4 | top |  |
| 29 | The Emperor's New Cape (11930) | 12.4 |  |  |  | 12.4 | 11.0 | 12.4 | 14.9 | 16.9 | 16.4 | 19.4 | top, guide |  |
| 38 | Drape of the Black Thorn (278215) | 15.9 |  |  |  | 15.9 | 15.3 | 15.9 | 15.8 | 17.4 | 15.3 | 15.4 | top |  |
| 39 | Bloodmoon Cloak (12967) | 13.4 |  |  |  | 13.4 | 12.6 | 13.4 | 16.6 | 15.7 | 15.1 | 17.4 | top |  |
| 40 | Arcanoweave Cloak (272411) | 6.4 |  |  |  | 6.4 | 17.3 | 6.4 | 5.8 | 5.8 | 6.2 | 6.2 | top |  |
| 48 | Cloak of Wild Majesty (280205) | 16.7 |  |  |  | 16.7 | 13.2 | 16.7 | 16.0 | 16.3 | 15.9 | 16.2 | top |  |
| 50 | Fel Cape (279269) | 14.7 |  |  |  | 14.7 | 13.6 | 14.7 | 14.8 | 16.3 | 14.1 | 14.1 | top |  |
| 51 | Deathguard's Cloak (20068) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | 13.6 | 15.0 | 14.4 | 16.2 | top |  |
| 52 | Drape of the Black March (278917) | 15.3 |  |  |  | 15.3 | 14.2 | 15.3 | 13.9 | 16.1 | 14.6 | 15.1 | top |  |
| 53 | Cloak of the Tidemistress (276737) | 11.2 |  |  |  | 11.2 | 16.0 | 11.2 | 11.9 | 11.8 | 10.6 | 10.3 | top |  |
| 62 | Chromatic Cloak (18509) | 12.8 |  |  |  | 12.8 | 11.5 | 12.8 | 14.0 | 15.3 | 13.8 | 13.9 | top |  |
| 64 | Sapphiron Drape (17078) | 14.5 |  |  |  | 14.5 | 14.4 | 14.5 | 14.2 | 14.9 | 14.0 | 14.2 | top |  |
| 65 | Cloak of Earth and Sky (279270) | 14.0 |  |  |  | 14.0 | 13.5 | 14.0 | 14.6 | 14.7 | 13.7 | 13.2 | top |  |
| 69 | Pale Moon Cloak (18734) | 11.3 |  |  |  | 11.3 | 14.1 | 11.3 | 13.4 | 13.4 | 12.3 | 11.9 | top |  |
| 71 | Phantasmal Cloak (18689) | 13.0 |  |  |  | 13.0 | 12.9 | 13.0 | 13.5 | 13.4 | 12.4 | 12.2 | top |  |

## chest (46 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 45.7 |  |  |  | 45.7 | 40.8 | 45.7 | 48.6 | 56.1 | 57.4 | 69.4 | top, current |  |
| 2 | Dreambound Husk (278429) | 38.1 |  |  |  | 38.1 | 35.5 | 38.1 | 48.8 | 47.9 | 52.2 | 68.1 | top |  |
| 3 | Warhide Vest (278973) | 41.1 |  |  |  | 41.1 | 36.9 | 41.1 | 45.6 | 51.4 | 54.2 | 66.4 | top |  |
| 4 | Scarletfang Vest (278935) | 22.8 |  |  |  | 22.8 | 35.8 | 22.8 | 26.2 | 38.5 | 42.2 | 59.0 | top |  |
| 5 | Tunic of the Restless (278449) | 28.0 |  |  |  | 28.0 | 37.6 | 28.0 | 35.9 | 42.7 | 45.0 | 57.7 | top |  |
| 6 | Onyxia Scale Breastplate (15141) | 44.5 |  |  |  | 44.5 | 41.3 | 44.5 | 44.7 | 48.4 | 49.3 | 56.3 | top |  |
| 7 | Wildfang Chainmail (278544) | 36.6 |  |  |  | 36.6 | 43.8 | 36.6 | 39.7 | 44.1 | 46.6 | 56.3 | top |  |
| 8 | Dawn Armor (252483) | 20.1 |  |  |  | 20.1 | 26.3 | 20.1 | 25.4 | 34.9 | 39.0 | 55.6 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 28.5 |  |  |  | 28.5 | 36.1 | 28.5 | 34.9 | 41.4 | 43.4 | 55.4 | top |  |
| 10 | Beaststalker's Tunic (16674) | 33.3 |  |  | 1.3 | 34.6 | 31.6 | 34.6 | 37.8 | 41.9 | 43.9 | 52.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Ritualforged Breastplate (280210) | 41.8 |  |  |  | 41.8 | 52.3 | 41.8 | 41.1 | 40.3 | 39.2 | 39.0 | top |  |
| 12 | Ogre Forged Hauberk (18530) | 33.9 |  |  |  | 33.9 | 30.6 | 33.9 | 36.1 | 41.4 | 42.5 | 51.5 | top, guide |  |
| 13 | Chain of the Dark Elder (278314) | 34.5 |  |  |  | 34.5 | 33.2 | 34.5 | 35.8 | 39.3 | 42.6 | 51.2 | top |  |
| 14 | Savage Gladiator Chain (11726) | 37.3 |  |  | 2.2 | 39.5 | 36.6 | 39.5 | 40.8 | 45.4 | 44.7 | 51.2 | top, guide |  |
| 15 | Blightbark Hauberk (278251) | 34.5 |  |  |  | 34.5 | 50.6 | 34.5 | 33.1 | 32.3 | 32.0 | 31.8 | top |  |
| 16 | Songbird Blouse (13378) | 28.8 |  |  |  | 28.8 | 26.5 | 28.8 | 36.1 | 36.1 | 38.1 | 48.0 | top |  |
| 17 | Masterwork Breastplate of Agility (10266, suffix 371) | 21.3 |  |  |  | 21.3 | 17.8 | 21.3 | 25.5 | 31.2 | 35.1 | 47.8 | top |  |
| 18 | Triumphant Chestpiece of Agility (15680, suffix 371) | 21.3 |  |  |  | 21.3 | 17.8 | 21.3 | 25.5 | 31.2 | 35.1 | 47.8 | top |  |
| 19 | Mercurial Breastplate of Agility (10157, suffix 371) | 21.1 |  |  |  | 21.1 | 17.6 | 21.1 | 25.3 | 31.0 | 34.9 | 47.6 | top |  |
| 20 | Spiritcaller Armor (280955) | 45.5 |  |  | 1.9 | 47.4 | 46.7 | 47.4 | 45.8 | 46.4 | 44.6 | 44.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 21 | Vest of the Lightless Sky (278509) | 30.5 |  |  |  | 30.5 | 38.6 | 30.5 | 33.0 | 39.0 | 39.0 | 47.2 | top |  |
| 22 | Hyena Hide Jerkin (18478) | 22.1 |  |  |  | 22.1 | 19.0 | 22.1 | 29.6 | 30.6 | 34.0 | 46.4 | top |  |
| 23 | Shadowcraft Tunic (16721) | 20.8 |  |  | 1.3 | 22.1 | 27.2 | 22.1 | 27.0 | 32.7 | 35.2 | 46.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Scales of the Devourer (282027) | 34.1 |  |  |  | 34.1 | 32.4 | 34.1 | 36.8 | 39.3 | 39.7 | 45.5 | top |  |
| 27 | Bloodmail Hauberk (14611) | 31.4 |  |  | 2.0 | 33.4 | 32.0 | 33.4 | 33.7 | 36.7 | 36.2 | 44.8 | set partner |  |
| 28 | Spiritcaller Embrace (280961) | 44.1 |  |  | 0.7 | 44.7 | 43.2 | 44.7 | 42.8 | 43.3 | 41.7 | 41.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Furbolg Rib Protector (280084) | 27.1 |  |  |  | 27.1 | 40.1 | 27.1 | 30.8 | 34.6 | 35.9 | 44.3 | top, guide |  |
| 35 | Royal Decorated Armor (11820) | 33.1 |  |  |  | 33.1 | 30.9 | 33.1 | 36.2 | 38.4 | 37.6 | 42.3 | top |  |
| 45 | Defias Enforcer's Chest (287020) | 20.1 |  |  |  | 20.1 | 17.9 | 20.1 | 24.6 | 29.4 | 31.3 | 40.6 | unvalued: set not in the sim |  |
| 46 | Chain of The Five Thunders (227024) | 39.0 |  |  | 1.5 | 40.5 | 39.6 | 40.5 | 38.7 | 39.4 | 38.0 | 38.4 | top |  |
| 47 | Breastplate of the Drowned Moon (278931) | 40.2 |  |  |  | 40.2 | 38.6 | 40.2 | 36.9 | 38.2 | 37.2 | 37.9 | top |  |
| 48 | Spiritcaller Breastplate (280950) | 39.6 |  |  | 0.5 | 40.0 | 38.7 | 40.0 | 38.9 | 38.0 | 37.3 | 36.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 51 | Robe of Withered Boughs (278236) | 18.0 |  |  |  | 18.0 | 39.5 | 18.0 | 17.8 | 17.8 | 17.4 | 17.2 | top |  |
| 58 | Cutthroat Chestguard (276739) | 27.2 |  |  |  | 27.2 | 37.3 | 27.2 | 27.6 | 27.1 | 25.2 | 24.8 | top |  |
| 59 | Vest of The Five Thunders (227004) | 34.4 |  |  | 1.5 | 35.8 | 37.2 | 35.8 | 34.8 | 34.9 | 34.8 | 33.8 | top |  |
| 67 | Tunic of The Five Thunders (227016) | 34.8 |  |  | 1.5 | 36.2 | 34.4 | 36.2 | 34.0 | 34.6 | 33.6 | 33.9 | top |  |
| 73 | Vest of Elements (16666) | 31.8 |  |  | 1.6 | 33.4 | 33.7 | 33.4 | 32.4 | 32.0 | 31.7 | 31.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Stormshroud Armor (15056) | 17.6 |  |  | 0.2 | 17.8 | 15.7 | 17.8 | 16.6 | 22.5 | 21.2 | 31.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Cadaverous Armor (14637) | 19.1 |  |  | 0.4 | 19.4 | 19.6 | 19.4 | 20.4 | 22.0 | 20.8 | 24.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 115 | Dreadmist Robe (16700) | 20.3 |  |  | 1.6 | 22.0 | 22.5 | 22.0 | 22.5 | 23.1 | 22.2 | 21.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Dragonscale Breastplate (8367) | 20.9 |  |  |  | 20.9 | 20.4 | 20.9 | 23.1 | 22.0 | 20.7 | 20.9 | unvalued: unmodelled use |  |
| 122 | Wildheart Vest (16706) | 19.7 |  |  | 2.4 | 22.1 | 21.2 | 22.1 | 21.2 | 21.0 | 21.1 | 20.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | The Postmaster's Tunic (13388) | 18.2 |  |  | 1.5 | 19.6 | 19.3 | 19.6 | 19.1 | 19.2 | 19.1 | 18.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 153 | Devout Robe (16690) | 17.2 |  |  | 1.6 | 18.8 | 18.2 | 18.8 | 18.1 | 18.2 | 18.3 | 18.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Magister's Robes (16688) | 16.5 |  |  | 1.6 | 18.1 | 17.8 | 18.1 | 17.1 | 17.1 | 17.6 | 17.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Twilight Cultist Robe (20407) | 3.3 |  |  |  | 3.3 | 3.1 | 3.3 | 3.0 | 2.8 | 2.8 | 2.9 | unvalued: set not in the sim |  |

## wrist (47 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 21.8 |  |  |  | 21.8 | 29.9 | 21.8 | 25.1 | 29.1 | 30.9 | 38.9 | top, current |  |
| 2 | Astral Bindings (278300) | 24.1 |  |  |  | 24.1 | 19.6 | 24.1 | 26.4 | 27.9 | 27.6 | 32.6 | top |  |
| 3 | Forest Stalker's Bracers (19587) | 14.2 |  |  |  | 14.2 | 12.4 | 14.2 | 18.2 | 22.5 | 24.2 | 32.3 | top |  |
| 4 | Nightwarden Bindings (278977) | 13.7 |  |  |  | 13.7 | 27.4 | 13.7 | 17.7 | 22.0 | 23.5 | 31.5 | top |  |
| 5 | Sky-Shorn Bracers (278473) | 17.1 |  |  |  | 17.1 | 15.2 | 17.1 | 19.1 | 22.1 | 24.2 | 30.6 | top |  |
| 6 | Destructive Bindings (278948) | 19.2 |  |  |  | 19.2 | 26.2 | 19.2 | 21.0 | 23.7 | 24.1 | 29.3 | top |  |
| 7 | Bands of the Abyss (278435) | 13.3 |  |  |  | 13.3 | 11.5 | 13.3 | 16.8 | 20.7 | 22.0 | 29.2 | top |  |
| 8 | Beaststalker's Bindings (16681) | 14.0 |  |  | 1.3 | 15.3 | 13.4 | 15.3 | 18.2 | 21.4 | 22.6 | 28.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Forest Stalker's Bracers (19589) | 12.4 |  |  |  | 12.4 | 10.8 | 12.4 | 15.9 | 19.8 | 21.4 | 28.5 | top |  |
| 10 | Stillwind's Bindings (278502) | 13.5 |  |  |  | 13.5 | 22.2 | 13.5 | 16.8 | 20.1 | 21.1 | 27.3 | top |  |
| 11 | Magistrate's Cuffs (18726) | 16.3 |  |  |  | 16.3 | 14.8 | 16.3 | 21.5 | 19.3 | 20.5 | 26.3 | top |  |
| 12 | Shadowcraft Bracers (16710) | 10.2 |  |  | 1.3 | 11.5 | 9.7 | 11.5 | 14.6 | 18.0 | 19.3 | 25.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Blackmaw Bindings (287030) | 11.7 |  |  |  | 11.7 | 10.1 | 11.7 | 13.5 | 16.4 | 18.4 | 24.6 | top |  |
| 14 | Bracers of Unending Watch (278978) | 24.2 |  |  |  | 24.2 | 19.5 | 24.2 | 23.0 | 22.9 | 22.3 | 22.9 | top |  |
| 15 | Satyrhide Armbands (270125) | 11.2 |  |  |  | 11.2 | 9.5 | 11.2 | 12.9 | 15.8 | 18.0 | 24.1 | top |  |
| 16 | Marksman Bands (18296) | 13.3 |  |  |  | 13.3 | 11.6 | 13.3 | 15.6 | 18.1 | 18.9 | 24.0 | top |  |
| 17 | Time-Forgotten Bindings (287041) | 13.8 |  |  |  | 13.8 | 23.8 | 13.8 | 14.2 | 13.9 | 12.9 | 12.6 | top |  |
| 18 | Pyremail Wristguards of Agility (11765, suffix 267) | 9.7 |  |  |  | 9.7 | 8.0 | 9.7 | 12.0 | 15.0 | 17.0 | 23.6 | top |  |
| 19 | Masterwork Bracers of Agility (10265, suffix 267) | 9.5 |  |  |  | 9.5 | 7.8 | 9.5 | 11.8 | 14.9 | 16.9 | 23.5 | top |  |
| 20 | Deepfury Bracers (13120) | 9.2 |  |  |  | 9.2 | 7.6 | 9.2 | 12.1 | 15.4 | 17.0 | 23.4 | top |  |
| 21 | Triumphant Bracers of Agility (15679, suffix 267) | 9.5 |  |  |  | 9.5 | 7.7 | 9.5 | 11.8 | 14.8 | 16.8 | 23.4 | top |  |
| 22 | Mercurial Bracers of Agility (10156, suffix 267) | 9.4 |  |  |  | 9.4 | 7.6 | 9.4 | 11.7 | 14.8 | 16.7 | 23.3 | top |  |
| 24 | Bracers of Elsewhere (278943) | 20.8 |  |  |  | 20.8 | 22.7 | 20.8 | 21.2 | 21.7 | 20.9 | 19.8 | top |  |
| 25 | Rubicund Armguards (11679) | 16.1 |  |  |  | 16.1 | 14.6 | 16.1 | 18.0 | 19.7 | 19.6 | 22.7 | top, guide |  |
| 26 | Vambraces of Echoing Stone (279494) | 22.6 |  |  |  | 22.6 | 21.9 | 22.6 | 21.1 | 22.1 | 21.1 | 21.5 | top |  |
| 27 | Malefic Bracers (18700) | 14.6 |  |  |  | 14.6 | 13.1 | 14.6 | 17.9 | 18.6 | 18.7 | 22.6 | top |  |
| 28 | Dreamsap Wristguards (278542) | 12.1 |  |  |  | 12.1 | 22.5 | 12.1 | 11.5 | 11.5 | 11.6 | 11.4 | top |  |
| 29 | Blackmist Armguards (12966) | 12.1 |  |  |  | 12.1 | 22.3 | 12.1 | 13.8 | 13.7 | 12.6 | 12.2 | top |  |
| 34 | Slashclaw Bracers (13211) | 12.2 |  |  |  | 12.2 | 21.6 | 12.2 | 13.3 | 14.6 | 15.1 | 18.1 | top, guide |  |
| 35 | Bracers of Natural Order (278458) | 21.4 |  |  |  | 21.4 | 21.5 | 21.4 | 21.2 | 21.0 | 20.4 | 20.3 | top |  |
| 37 | Snowdrift Bindings (278321) | 21.3 |  |  |  | 21.3 | 20.4 | 21.3 | 20.2 | 20.7 | 20.0 | 20.0 | top |  |
| 40 | Moonwake Bands (278210) | 10.4 |  |  |  | 10.4 | 20.8 | 10.4 | 10.6 | 10.7 | 10.1 | 9.9 | top |  |
| 49 | Tranquil Wristguards (279256) | 20.1 |  |  |  | 20.1 | 20.0 | 20.1 | 20.2 | 20.1 | 19.2 | 19.0 | top, guide |  |
| 53 | Bands of The Five Thunders (227017) | 17.5 |  |  | 1.5 | 19.0 | 18.9 | 19.0 | 18.8 | 18.6 | 18.1 | 17.9 | top |  |
| 56 | Stormroot Bindings (278213) | 19.0 |  |  |  | 19.0 | 18.8 | 19.0 | 18.6 | 18.3 | 17.9 | 17.7 | top |  |
| 58 | Bindings of The Five Thunders (227001) | 16.4 |  |  | 1.5 | 17.8 | 18.8 | 17.8 | 17.8 | 18.0 | 17.6 | 16.9 | top |  |
| 63 | Black Court Bindings (279047) | 7.7 |  |  |  | 7.7 | 18.0 | 7.7 | 8.2 | 8.2 | 7.3 | 7.0 | top |  |
| 66 | Demon Howl Wristguards (18394) | 16.9 |  |  |  | 16.9 | 16.3 | 16.9 | 17.6 | 17.4 | 15.9 | 15.5 | top |  |
| 67 | Spiritbound Wristguards (278257) | 17.5 |  |  |  | 17.5 | 16.8 | 17.5 | 16.8 | 16.5 | 16.4 | 16.2 | top |  |
| 69 | Rootsilk Cuffs (279511) | 17.2 |  |  |  | 17.2 | 16.7 | 17.2 | 17.1 | 16.9 | 16.3 | 16.0 | top |  |
| 70 | Bindings of Elements (16671) | 12.8 |  |  | 1.6 | 14.5 | 17.2 | 14.5 | 13.9 | 13.6 | 13.6 | 13.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Windtalker's Wristguards (19582) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | 16.5 | 16.2 | 15.8 | 15.7 | top |  |
| 79 | Bracers of The Five Thunders (227009) | 14.6 |  |  | 1.5 | 16.1 | 15.5 | 16.1 | 15.4 | 15.1 | 15.1 | 15.0 | top |  |
| 103 | Dreadmist Bracers (16703) | 10.1 |  |  | 1.6 | 11.7 | 11.4 | 11.7 | 11.8 | 11.9 | 11.5 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Magister's Bindings (16683) | 8.3 |  |  | 1.6 | 9.9 | 10.6 | 9.9 | 9.9 | 10.3 | 10.3 | 9.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Wildheart Bracers (16714) | 7.3 |  |  | 2.4 | 9.8 | 9.9 | 9.8 | 8.9 | 8.8 | 9.4 | 9.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Bracers (16697) | 7.8 |  |  | 1.6 | 9.5 | 9.1 | 9.5 | 9.3 | 9.4 | 9.3 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (53 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 33.4 |  |  |  | 33.4 | 23.9 | 33.4 | 34.5 | 42.0 | 42.7 | 53.4 | top, current |  |
| 2 | Longwatch Handguards (278205) | 23.5 |  |  |  | 23.5 | 19.8 | 23.5 | 26.1 | 33.1 | 36.5 | 48.8 | top |  |
| 3 | Felclaw Gauntlets (278655) | 28.0 |  |  |  | 28.0 | 24.9 | 28.0 | 31.6 | 36.2 | 38.3 | 47.5 | top |  |
| 4 | Mourning Handguards (279257) | 28.3 |  |  |  | 28.3 | 25.2 | 28.3 | 32.1 | 36.5 | 38.2 | 46.8 | top, guide |  |
| 5 | Raider Gloves (272099) | 21.4 |  |  |  | 21.4 | 18.6 | 21.4 | 27.3 | 33.4 | 35.5 | 46.8 | top |  |
| 6 | Quickdraw Gloves (18377) | 21.3 |  |  |  | 21.3 | 19.2 | 21.3 | 27.9 | 29.1 | 32.3 | 46.0 | top |  |
| 7 | Mooncrusher Handguards (278924) | 34.6 |  |  |  | 34.6 | 28.9 | 34.6 | 37.5 | 38.9 | 38.8 | 45.6 | top |  |
| 8 | Gloves of Stolen Divinity (280209) | 23.4 |  |  |  | 23.4 | 20.5 | 23.4 | 27.0 | 33.4 | 34.4 | 44.2 | top |  |
| 9 | Gloves of Bitter Service (278464) | 28.5 |  |  |  | 28.5 | 35.9 | 28.5 | 33.2 | 32.9 | 34.5 | 43.2 | top |  |
| 10 | Legionmaster's Handgrips (278988) | 28.6 |  |  |  | 28.6 | 42.2 | 28.6 | 27.9 | 29.4 | 27.6 | 27.2 | top |  |
| 11 | Gauntlets of Deftness (22410) | 23.5 |  |  |  | 23.5 | 20.7 | 23.5 | 26.7 | 30.7 | 32.7 | 41.2 | top, guide |  |
| 12 | Spiritcaller Grips (280952) | 28.2 |  |  | 1.9 | 30.2 | 41.0 | 30.2 | 29.9 | 29.5 | 28.6 | 28.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Thunderwake Handguards (278510) | 26.5 |  |  |  | 26.5 | 40.8 | 26.5 | 26.3 | 26.0 | 24.9 | 24.5 | top |  |
| 14 | Raider Gloves (272100) | 18.1 |  |  |  | 18.1 | 15.7 | 18.1 | 23.0 | 28.2 | 30.1 | 39.7 | top |  |
| 15 | Songwood Grasps (278941) | 22.0 |  |  |  | 22.0 | 38.9 | 22.0 | 21.1 | 21.2 | 20.7 | 21.0 | top |  |
| 16 | Godhunter Grips (278390) | 21.2 |  |  |  | 21.2 | 24.7 | 21.2 | 25.6 | 29.9 | 31.0 | 38.9 | top |  |
| 17 | Plaguebat Fur Gloves (18744) | 19.1 |  |  |  | 19.1 | 16.3 | 19.1 | 25.9 | 27.5 | 29.5 | 38.1 | top |  |
| 18 | Spiritcaller Gloves (280958) | 26.9 |  |  | 0.7 | 27.5 | 37.5 | 27.5 | 26.9 | 26.4 | 25.9 | 25.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Desertstalkers's Gauntlets (20713) | 23.5 |  |  |  | 23.5 | 21.1 | 23.5 | 26.4 | 29.7 | 30.9 | 37.4 | top |  |
| 20 | Spiritcaller Grips (273933) | 24.4 |  |  | 1.9 | 26.3 | 36.1 | 26.3 | 26.1 | 25.7 | 25.0 | 24.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 21 | Voone's Vice Grips (13963) | 19.6 |  |  |  | 19.6 | 33.9 | 19.6 | 21.6 | 23.3 | 23.2 | 26.7 | top, guide |  |
| 22 | Beaststalker's Gloves (16676) | 20.1 |  |  | 1.3 | 21.4 | 19.2 | 21.4 | 23.4 | 26.2 | 27.7 | 33.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Skyfury Gauntlets (20133) | 23.6 |  |  |  | 23.6 | 33.1 | 23.6 | 22.5 | 23.4 | 21.8 | 22.1 | top |  |
| 24 | Masterwork Gauntlets of Agility (10268, suffix 363) | 13.7 |  |  |  | 13.7 | 11.2 | 13.7 | 16.9 | 21.1 | 23.9 | 33.1 | top |  |
| 25 | Triumphant Gauntlets of Agility (15682, suffix 363) | 13.7 |  |  |  | 13.7 | 11.2 | 13.7 | 16.9 | 21.1 | 23.9 | 33.1 | top |  |
| 26 | Spiritcaller Gloves (276539) | 23.3 |  |  | 0.7 | 24.0 | 33.0 | 24.0 | 23.5 | 23.0 | 22.5 | 22.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 27 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 19.8 |  |  |  | 19.8 | 17.6 | 19.8 | 23.0 | 26.0 | 26.7 | 32.9 | top |  |
| 28 | Vaelorian's Clutches (278264) | 17.0 |  |  |  | 17.0 | 15.3 | 17.0 | 20.7 | 24.4 | 25.7 | 32.8 | top |  |
| 29 | Gauntlets of The Five Thunders (227006) | 21.2 |  |  | 1.5 | 22.6 | 32.6 | 22.6 | 21.9 | 21.5 | 21.3 | 21.1 | top |  |
| 30 | Starbreaker Gauntlets (278496) | 32.4 |  |  |  | 32.4 | 32.3 | 32.4 | 30.5 | 31.5 | 30.6 | 31.1 | top |  |
| 31 | Mercurial Gauntlets of Agility (10161, suffix 362) | 13.2 |  |  |  | 13.2 | 10.8 | 13.2 | 16.2 | 20.2 | 22.9 | 31.7 | top |  |
| 34 | Savage Gladiator Grips (11730) | 21.8 |  |  | 2.2 | 24.0 | 22.5 | 24.0 | 25.5 | 27.3 | 27.7 | 31.3 | top |  |
| 35 | Scalegut Clenchers (275616) | 22.3 |  |  |  | 22.3 | 20.4 | 22.3 | 25.1 | 27.2 | 26.9 | 31.2 | guide |  |
| 36 | Raider Handguards (272101) | 30.5 |  |  |  | 30.5 | 29.7 | 30.5 | 29.3 | 28.7 | 28.3 | 28.1 | top |  |
| 40 | Soulwake Gauntlets (278438) | 29.4 |  |  |  | 29.4 | 27.6 | 29.4 | 28.1 | 29.1 | 27.4 | 27.5 | top |  |
| 41 | Shadowcraft Gloves (16712) | 15.0 |  |  | 1.3 | 16.3 | 14.6 | 16.3 | 19.1 | 22.2 | 23.4 | 29.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Spiritcaller Gauntlets (280949) | 27.5 |  |  | 0.5 | 28.0 | 27.4 | 28.0 | 27.2 | 26.8 | 26.3 | 26.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 53 | Storm Gauntlets (12632) | 16.4 | 0.4 |  |  | 16.9 | 27.3 | 16.9 | 16.5 | 16.0 | 15.5 | 15.5 | top |  |
| 61 | Darkspinner Claws (13532) | 17.4 |  |  |  | 17.4 | 26.2 | 17.4 | 19.2 | 18.6 | 17.7 | 17.4 | top |  |
| 62 | Gloves of Flourishing Grace (278407) | 24.3 |  |  |  | 24.3 | 23.1 | 24.3 | 24.2 | 25.9 | 23.6 | 23.4 | top |  |
| 64 | Gemcutter's Grips (278918) | 25.3 |  |  |  | 25.3 | 25.0 | 25.3 | 24.9 | 25.7 | 23.6 | 24.3 | top |  |
| 67 | Gauntlets of Elements (16672) | 14.9 |  |  | 1.6 | 16.6 | 25.5 | 16.6 | 15.3 | 14.8 | 15.3 | 15.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Fists of The Five Thunders (227022) | 24.0 |  |  | 1.5 | 25.4 | 24.7 | 25.4 | 24.0 | 25.0 | 23.9 | 24.3 | top |  |
| 72 | Raider Handguards (272102) | 25.1 |  |  |  | 25.1 | 24.4 | 25.1 | 24.1 | 23.6 | 23.3 | 23.1 | top |  |
| 75 | Bloodmail Gauntlets (14615) | 22.8 |  |  | 2.0 | 24.7 | 23.8 | 24.7 | 23.4 | 24.4 | 23.2 | 23.6 | top |  |
| 76 | Spiritcaller Gauntlets (273937) | 23.8 |  |  | 0.5 | 24.3 | 23.8 | 24.3 | 23.7 | 23.3 | 22.8 | 22.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 93 | Dreadmist Wraps (16705) | 11.4 |  |  | 1.6 | 13.0 | 23.1 | 13.0 | 13.2 | 13.3 | 12.7 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Grasp of The Five Thunders (227014) | 19.0 |  |  | 1.5 | 20.5 | 19.6 | 20.5 | 19.5 | 19.1 | 19.2 | 19.0 | set partner |  |
| 114 | Stormshroud Gloves (21278) | 8.5 |  |  | 0.2 | 8.7 | 18.6 | 8.7 | 7.4 | 8.5 | 7.8 | 8.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 132 | Cadaverous Gloves (14640) | 14.3 |  |  | 0.4 | 14.7 | 14.9 | 14.7 | 14.9 | 14.8 | 13.8 | 13.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 146 | Magister's Gloves (16684) | 10.9 |  |  | 1.6 | 12.6 | 12.2 | 12.6 | 12.0 | 12.1 | 12.3 | 12.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Gloves (16692) | 9.9 |  |  | 1.6 | 11.5 | 11.0 | 11.5 | 11.1 | 11.1 | 11.2 | 11.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Wildheart Gloves (16717) | 7.5 |  |  | 2.4 | 9.9 | 9.5 | 9.9 | 8.7 | 8.5 | 9.4 | 9.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (48 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 29.2 |  |  |  | 29.2 | 24.7 | 29.2 | 42.2 | 44.2 | 50.8 | 72.2 | top, current |  |
| 2 | Darklash Girdle (278951) | 30.8 |  |  |  | 30.8 | 27.2 | 30.8 | 33.6 | 39.6 | 41.0 | 50.7 | top |  |
| 3 | Blackmaw Chain Belt (280067) | 21.9 |  |  |  | 21.9 | 18.9 | 21.9 | 26.6 | 33.6 | 34.8 | 50.6 | top, guide |  |
| 4 | Belt of Endless Marches (278256) | 23.9 |  |  |  | 23.9 | 20.5 | 23.9 | 27.9 | 33.7 | 37.2 | 48.8 | top |  |
| 5 | Vosh'gajin's Strand (13962) | 18.4 |  |  |  | 18.4 | 16.1 | 18.4 | 22.6 | 25.4 | 26.4 | 40.8 | top |  |
| 6 | Veilpiercer Girdle (280070) | 19.7 |  |  |  | 19.7 | 17.1 | 19.7 | 27.2 | 26.1 | 29.5 | 40.6 | top |  |
| 7 | Lover's Guile (278965) | 20.6 |  |  |  | 20.6 | 31.2 | 20.6 | 25.4 | 30.2 | 31.5 | 40.1 | top |  |
| 8 | Moonsplitter Cord (278308) | 16.5 |  |  |  | 16.5 | 24.0 | 16.5 | 19.1 | 25.8 | 28.7 | 39.6 | top |  |
| 9 | Warbelt of the Wildlord (279497) | 29.8 |  |  |  | 29.8 | 38.5 | 29.8 | 29.8 | 29.5 | 28.4 | 28.2 | top |  |
| 10 | Waistband of Ala'ro (278320) | 27.1 |  |  |  | 27.1 | 37.2 | 27.1 | 26.9 | 26.6 | 25.6 | 25.2 | top |  |
| 11 | Belt of the Trickster (22325) | 14.0 |  |  |  | 14.0 | 11.4 | 14.0 | 18.4 | 23.4 | 25.4 | 34.7 | top |  |
| 12 | Sash of the Grand Hunt (22207) | 20.6 |  |  |  | 20.6 | 18.4 | 20.6 | 23.5 | 26.7 | 27.6 | 33.8 | top |  |
| 13 | Bloodmail Belt (14614) | 21.1 |  |  | 2.0 | 23.1 | 21.7 | 23.1 | 25.2 | 27.6 | 28.6 | 33.6 | top |  |
| 14 | Scalegut Belt (275617) | 21.0 |  |  |  | 21.0 | 18.9 | 21.0 | 24.3 | 27.2 | 27.4 | 33.0 | top, guide |  |
| 15 | Warpwood Binding (18393) | 21.4 |  |  |  | 21.4 | 18.9 | 21.4 | 22.6 | 26.6 | 27.1 | 33.0 | top, guide |  |
| 16 | Marksman's Girdle (22232) | 13.4 |  |  |  | 13.4 | 21.6 | 13.4 | 16.5 | 20.8 | 23.7 | 32.9 | top |  |
| 17 | Wildkeeper's Cord (278204) | 17.1 |  |  |  | 17.1 | 32.7 | 17.1 | 16.7 | 16.8 | 16.5 | 16.1 | top |  |
| 18 | Nagmara's Whipping Belt (11866) | 19.3 |  |  |  | 19.3 | 17.9 | 19.3 | 25.6 | 22.7 | 24.9 | 32.5 | top |  |
| 19 | Girdle of The Five Thunders (227018) | 20.5 |  |  | 1.5 | 21.9 | 32.4 | 21.9 | 21.5 | 21.2 | 20.7 | 20.6 | top |  |
| 20 | Foresight Girdle of Agility (13387, suffix 362) | 13.1 |  |  |  | 13.1 | 10.7 | 13.1 | 16.1 | 20.2 | 22.8 | 31.6 | top |  |
| 21 | Masterwork Girdle of Agility (10269, suffix 362) | 12.5 |  |  |  | 12.5 | 10.1 | 12.5 | 15.6 | 19.6 | 22.3 | 31.0 | top |  |
| 22 | Dinosaur Hide Belt (287040) | 20.9 |  |  |  | 20.9 | 18.8 | 20.9 | 23.8 | 26.3 | 26.2 | 31.0 | top |  |
| 23 | Mercurial Girdle of Agility (10154, suffix 362) | 12.3 |  |  |  | 12.3 | 10.0 | 12.3 | 15.4 | 19.5 | 22.2 | 30.9 | top |  |
| 24 | Triumphant Girdle of Agility (15683, suffix 362) | 12.2 |  |  |  | 12.2 | 9.9 | 12.2 | 15.3 | 19.4 | 22.1 | 30.8 | top |  |
| 25 | Frostwolf Mail Belt (19088) | 20.0 |  |  |  | 20.0 | 18.1 | 20.0 | 22.0 | 24.4 | 25.4 | 30.3 | top, guide |  |
| 27 | Girdle of Soothing Winds (278295) | 29.5 |  |  |  | 29.5 | 28.2 | 29.5 | 27.9 | 28.9 | 27.7 | 27.9 | top |  |
| 29 | Starcaller Cord (279489) | 28.5 |  |  |  | 28.5 | 29.4 | 28.5 | 28.5 | 28.7 | 27.7 | 26.8 | top |  |
| 32 | Shadowcraft Belt (16713) | 14.5 |  |  | 1.3 | 15.8 | 14.1 | 15.8 | 18.6 | 21.8 | 23.0 | 28.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Belt of Faded Steps (278416) | 27.3 |  |  |  | 27.3 | 26.6 | 27.3 | 26.1 | 27.2 | 25.8 | 26.1 | top |  |
| 40 | Beaststalker's Belt (16680) | 17.2 |  |  | 1.3 | 18.5 | 17.1 | 18.5 | 19.6 | 21.5 | 22.9 | 27.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Winterhide Cinch (278616) | 25.6 |  |  |  | 25.6 | 21.4 | 25.6 | 22.3 | 27.1 | 24.6 | 25.0 | top |  |
| 42 | Webwoven Sash (278659) | 16.7 |  |  |  | 16.7 | 27.1 | 16.7 | 16.9 | 17.1 | 16.3 | 15.8 | top |  |
| 43 | Grovemender's Cinch (278392) | 26.9 |  |  |  | 26.9 | 25.8 | 26.9 | 25.0 | 26.0 | 25.2 | 25.5 | top |  |
| 60 | Cord of The Five Thunders (227008) | 23.1 |  |  | 1.5 | 24.6 | 23.5 | 24.6 | 22.9 | 24.0 | 23.0 | 23.4 | top |  |
| 68 | Defiler's Mail Girdle (20195) | 21.4 |  |  | 1.8 | 23.2 | 22.0 | 23.2 | 21.6 | 22.6 | 21.7 | 22.1 | top |  |
| 70 | Sash of The Five Thunders (227010) | 21.5 |  |  | 1.5 | 23.0 | 21.8 | 23.0 | 21.8 | 22.1 | 21.6 | 21.6 | top |  |
| 71 | Windseeker's Belt (272410) | 22.5 |  |  |  | 22.5 | 23.0 | 22.5 | 22.5 | 22.2 | 21.4 | 21.3 | top |  |
| 72 | Defiler's Chain Girdle (20150) | 20.9 |  |  | 1.8 | 22.7 | 22.0 | 22.7 | 21.8 | 22.9 | 21.2 | 21.5 | top |  |
| 74 | Stormseeker's Girdle (272399) | 22.8 |  |  |  | 22.8 | 22.4 | 22.8 | 21.7 | 21.4 | 21.5 | 21.3 | top |  |
| 79 | Ban'thok Sash (11662) | 11.4 |  |  |  | 11.4 | 22.0 | 11.4 | 11.5 | 11.6 | 11.1 | 10.8 | top |  |
| 81 | Cadaverous Belt (14636) | 15.4 |  |  | 0.4 | 15.7 | 15.6 | 15.7 | 17.0 | 18.8 | 17.5 | 21.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 88 | Cord of Elements (16673) | 17.4 |  |  | 1.6 | 19.1 | 19.7 | 19.1 | 18.3 | 18.3 | 18.6 | 18.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Defiler's Leather Girdle (20190) | 17.2 |  |  | 1.8 | 19.0 | 18.5 | 19.0 | 18.1 | 19.2 | 17.8 | 18.2 | set partner |  |
| 95 | Defiler's Lizardhide Girdle (20171) | 17.7 |  |  | 1.5 | 19.2 | 18.1 | 19.2 | 17.5 | 18.6 | 18.0 | 18.4 | set partner |  |
| 117 | Wildheart Belt (16716) | 13.1 |  |  | 2.4 | 15.6 | 15.1 | 15.6 | 15.0 | 14.9 | 15.0 | 14.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Dreadmist Belt (16702) | 12.4 |  |  | 1.6 | 14.1 | 14.2 | 14.1 | 14.0 | 14.2 | 14.1 | 13.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Magister's Belt (16685) | 11.0 |  |  | 1.6 | 12.6 | 13.0 | 12.6 | 12.1 | 12.4 | 12.6 | 12.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Devout Belt (16696) | 8.9 |  |  | 1.6 | 10.6 | 10.3 | 10.6 | 9.7 | 9.7 | 10.4 | 10.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (51 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 40.9 |  |  |  | 40.9 | 33.9 | 40.9 | 48.4 | 52.1 | 54.2 | 68.6 | top |  |
| 2 | Outrider's Chain Leggings (22673) | 35.4 |  |  |  | 35.4 | 41.0 | 35.4 | 40.8 | 49.5 | 52.1 | 67.4 | top, current |  |
| 3 | Dusksong Dungarees (278294) | 36.6 |  |  |  | 36.6 | 27.7 | 36.6 | 40.5 | 52.0 | 51.8 | 63.4 | top |  |
| 4 | Legguards of the Chromatic Defier (12903) | 33.9 |  |  |  | 33.9 | 30.2 | 33.9 | 40.3 | 46.7 | 49.5 | 62.7 | top, guide |  |
| 5 | Leggings of Borrowed Flesh (278436) | 31.2 |  |  |  | 31.2 | 26.8 | 31.2 | 34.1 | 41.9 | 46.3 | 60.8 | top |  |
| 6 | Outrider's Leather Pants (22740) | 34.8 |  |  |  | 34.8 | 30.3 | 34.8 | 40.3 | 47.9 | 48.4 | 60.2 | top |  |
| 7 | Warstrife Leggings (11821) | 29.1 |  |  |  | 29.1 | 26.3 | 29.1 | 37.2 | 40.1 | 41.6 | 58.9 | top |  |
| 8 | Prestor's Stride (278553) | 35.8 |  |  |  | 35.8 | 42.7 | 35.8 | 40.2 | 45.5 | 47.7 | 58.6 | top |  |
| 9 | Leggings of Forgotten Duty (278248) | 37.4 |  |  |  | 37.4 | 33.5 | 37.4 | 45.9 | 43.2 | 45.8 | 57.8 | top |  |
| 10 | Nightsaber Leggings (279488) | 29.9 |  |  |  | 29.9 | 36.7 | 29.9 | 36.7 | 43.1 | 44.1 | 55.3 | top |  |
| 11 | Leggings of Freedom and Sorrow (270115) | 25.1 |  |  |  | 25.1 | 21.7 | 25.1 | 33.8 | 34.8 | 38.3 | 51.8 | top |  |
| 12 | Beaststalker's Pants (16678) | 25.8 |  |  | 1.3 | 27.1 | 23.9 | 27.1 | 30.7 | 36.0 | 39.6 | 50.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Spearfisher's Waders (287031) | 22.7 |  |  |  | 22.7 | 20.0 | 22.7 | 25.2 | 31.3 | 34.3 | 49.1 | top |  |
| 14 | Tristam Legguards (12964) | 31.0 |  |  |  | 31.0 | 29.8 | 31.0 | 33.3 | 38.1 | 36.3 | 49.0 | top, guide |  |
| 15 | Cured Staghide Leggings (276339) | 22.2 |  |  |  | 22.2 | 19.0 | 22.2 | 30.9 | 31.0 | 35.1 | 48.8 | top |  |
| 16 | Overgrowth Leggings (279516) | 37.6 |  |  |  | 37.6 | 47.4 | 37.6 | 37.0 | 36.5 | 35.3 | 34.9 | top |  |
| 17 | Savage Gladiator Leggings (11728) | 29.2 |  |  | 2.2 | 31.3 | 28.9 | 31.3 | 35.2 | 38.8 | 39.5 | 46.9 | top |  |
| 18 | Plaguehound Leggings (18736) | 18.1 |  |  |  | 18.1 | 25.3 | 18.1 | 23.9 | 30.5 | 33.6 | 46.3 | top |  |
| 19 | Leggings of Destruction (18524) | 34.7 |  |  |  | 34.7 | 31.6 | 34.7 | 36.3 | 40.4 | 40.2 | 46.2 | top, guide |  |
| 20 | Masterwork Legplates of Agility (10273, suffix 371) | 19.3 |  |  |  | 19.3 | 15.8 | 19.3 | 23.6 | 29.5 | 33.3 | 46.0 | top |  |
| 21 | Mercurial Legguards of Agility (10162, suffix 370) | 18.9 |  |  |  | 18.9 | 15.5 | 18.9 | 23.1 | 28.7 | 32.4 | 44.7 | top |  |
| 24 | Shadowcraft Pants (16709) | 20.0 |  |  | 1.3 | 21.3 | 18.0 | 21.3 | 26.2 | 31.8 | 34.1 | 44.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Kaldorei Resistance Leggings (278511) | 36.9 |  |  |  | 36.9 | 35.5 | 36.9 | 38.6 | 40.4 | 40.4 | 44.4 | top |  |
| 27 | Spiritcaller Leggings (280954) | 42.2 |  |  | 1.9 | 44.1 | 43.4 | 44.1 | 42.7 | 43.5 | 41.6 | 41.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 28 | Outrider's Lizardhide Pants (22741) | 35.8 |  |  |  | 35.8 | 34.7 | 35.8 | 37.4 | 39.5 | 39.9 | 43.8 | top |  |
| 29 | Leggings of the White Summit (278319) | 30.7 |  |  |  | 30.7 | 43.7 | 30.7 | 31.3 | 32.7 | 29.5 | 29.3 | top |  |
| 31 | Bloodmail Legguards (14612) | 30.4 |  |  | 2.0 | 32.3 | 30.7 | 32.3 | 34.1 | 36.4 | 37.1 | 42.1 | set partner |  |
| 34 | Leggings of Ancient Council (278443) | 41.1 |  |  |  | 41.1 | 39.5 | 41.1 | 38.9 | 40.3 | 38.4 | 38.8 | top |  |
| 35 | Spiritcaller Pants (280947) | 40.5 |  |  | 0.5 | 41.0 | 39.2 | 41.0 | 39.2 | 39.8 | 38.3 | 38.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Spiritcaller Kilt (280960) | 40.3 |  |  | 0.7 | 40.9 | 40.4 | 40.9 | 40.2 | 39.6 | 38.5 | 38.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 37 | Dreadspun Legwraps (278934) | 25.9 |  |  |  | 25.9 | 40.6 | 25.9 | 27.1 | 28.6 | 26.6 | 26.4 | top |  |
| 38 | Wildweave Pants (278389) | 23.3 |  |  |  | 23.3 | 40.3 | 23.3 | 23.3 | 23.6 | 22.7 | 22.2 | top |  |
| 44 | Kilt of The Five Thunders (227005) | 28.4 |  |  | 1.5 | 29.8 | 39.7 | 29.8 | 28.6 | 27.9 | 27.8 | 27.7 | top |  |
| 49 | Spiritcaller Leggings (273932) | 36.7 |  |  | 1.9 | 38.6 | 38.0 | 38.6 | 37.6 | 38.4 | 36.5 | 36.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 51 | Outrider's Mail Leggings (22676) | 38.4 |  |  |  | 38.4 | 36.8 | 38.4 | 36.4 | 37.5 | 36.1 | 36.2 | top |  |
| 52 | Kilt of Eternal Devotion (278967) | 37.4 |  |  |  | 37.4 | 35.8 | 37.4 | 34.8 | 35.5 | 34.9 | 35.2 | top |  |
| 54 | Legguards of Bitter Cold (278611) | 37.1 |  |  |  | 37.1 | 36.3 | 37.1 | 35.6 | 36.5 | 34.9 | 35.2 | top |  |
| 62 | Spiritcaller Pants (273936) | 34.9 |  |  | 0.5 | 35.4 | 33.8 | 35.4 | 33.8 | 34.6 | 33.1 | 33.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 68 | Spiritcaller Kilt (276538) | 34.4 |  |  | 0.7 | 35.1 | 34.6 | 35.1 | 34.5 | 34.0 | 33.0 | 32.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 72 | Moonscribe Trousers (278520) | 24.0 |  |  |  | 24.0 | 34.6 | 24.0 | 23.5 | 23.7 | 23.5 | 23.0 | top |  |
| 73 | Legplates of The Five Thunders (227020) | 32.4 |  |  | 1.5 | 33.8 | 33.6 | 33.8 | 33.1 | 32.7 | 32.0 | 31.8 | set partner |  |
| 93 | Stormshroud Pants (15057) | 16.5 |  |  | 0.2 | 16.7 | 14.7 | 16.7 | 15.6 | 21.6 | 20.2 | 30.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Leggings of The Five Thunders (227012) | 28.0 |  |  | 1.5 | 29.5 | 28.3 | 29.5 | 28.3 | 27.6 | 27.5 | 27.3 | set partner |  |
| 100 | Defias Enforcer's Legguards (276746) | 10.4 |  |  |  | 10.4 | 18.9 | 10.4 | 13.6 | 17.9 | 20.5 | 29.2 | unvalued: set not in the sim |  |
| 108 | Cadaverous Leggings (14638) | 21.9 |  |  | 0.4 | 22.2 | 22.1 | 22.2 | 23.8 | 25.6 | 23.7 | 27.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 113 | Kilt of Elements (16668) | 24.1 |  |  | 1.6 | 25.8 | 25.8 | 25.8 | 24.3 | 23.9 | 24.4 | 24.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Leggings (16687) | 14.5 |  |  | 1.6 | 16.1 | 25.1 | 16.1 | 15.7 | 15.7 | 15.7 | 15.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Wildheart Kilt (16719) | 20.7 |  |  | 2.4 | 23.1 | 22.9 | 23.1 | 22.8 | 22.7 | 22.4 | 22.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Dreadmist Leggings (16699) | 16.9 |  |  | 1.6 | 18.5 | 17.9 | 18.5 | 18.2 | 18.4 | 18.1 | 17.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | The Postmaster's Trousers (13389) | 16.4 |  |  | 1.5 | 17.8 | 17.4 | 17.8 | 17.2 | 17.3 | 17.4 | 17.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 165 | Devout Skirt (16694) | 14.7 |  |  | 1.6 | 16.4 | 15.7 | 16.4 | 15.8 | 15.9 | 16.0 | 15.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (50 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 20.1 |  |  |  | 20.1 | 17.3 | 20.1 | 26.3 | 31.7 | 33.3 | 49.9 | top |  |
| 2 | Pulsewalker Boots (278919) | 28.0 |  |  |  | 28.0 | 24.1 | 28.0 | 31.4 | 37.7 | 39.1 | 49.8 | top, current |  |
| 3 | Stillwater Striders (278930) | 24.4 |  |  |  | 24.4 | 20.6 | 24.4 | 29.0 | 36.3 | 37.5 | 48.8 | top |  |
| 4 | Boots of Hidden Tracks (278503) | 19.8 |  |  |  | 19.8 | 16.2 | 19.8 | 25.8 | 32.5 | 35.3 | 47.9 | top |  |
| 5 | Boots of Emerald Lightning (278444) | 28.0 |  |  |  | 28.0 | 37.8 | 28.0 | 31.0 | 35.5 | 38.1 | 47.5 | top |  |
| 6 | Foreststalker Treads (278480) | 25.0 |  |  |  | 25.0 | 21.5 | 25.0 | 28.8 | 35.0 | 35.3 | 44.3 | top |  |
| 7 | Summitrider Footpads (278274) | 21.7 |  |  |  | 21.7 | 41.3 | 21.7 | 21.6 | 21.5 | 20.8 | 20.4 | top |  |
| 8 | Beaststalker's Boots (16675) | 20.4 |  |  | 1.3 | 21.7 | 19.0 | 21.7 | 25.4 | 29.7 | 31.8 | 40.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Wind Dancer Boots (13260) | 16.6 |  |  |  | 16.6 | 14.1 | 16.6 | 18.9 | 24.5 | 26.6 | 40.6 | top |  |
| 10 | Ashleaf Treads (278409) | 28.9 |  |  |  | 28.9 | 40.3 | 28.9 | 35.4 | 32.8 | 33.5 | 39.9 | top |  |
| 11 | Drudge Boots (21532) | 24.8 |  |  |  | 24.8 | 23.3 | 24.8 | 29.3 | 33.0 | 33.2 | 40.1 | top |  |
| 12 | Defiler's Chain Greaves (20154) | 24.5 |  |  | 1.8 | 26.3 | 23.9 | 26.3 | 29.1 | 32.1 | 32.9 | 39.1 | top, guide |  |
| 13 | Defiler's Mail Greaves (20199) | 24.5 |  |  | 1.8 | 26.3 | 23.9 | 26.3 | 29.1 | 32.1 | 32.9 | 39.1 | top |  |
| 14 | Timmy's Galoshes (13402) | 22.3 |  |  |  | 22.3 | 19.8 | 22.3 | 25.3 | 28.9 | 30.7 | 38.3 | top, guide |  |
| 15 | Boots of Ferocity (22472) | 20.6 |  |  |  | 20.6 | 18.8 | 20.6 | 26.6 | 26.7 | 28.9 | 37.8 | top |  |
| 16 | Savage Gladiator Greaves (11731) | 22.0 |  |  | 2.2 | 24.2 | 22.2 | 24.2 | 27.2 | 30.2 | 31.0 | 37.3 | top, guide |  |
| 17 | Swiftdart Battleboots (13284) | 21.8 |  |  |  | 21.8 | 19.4 | 21.8 | 24.6 | 28.0 | 29.7 | 36.8 | top, guide |  |
| 18 | Mongoose Boots (18506) | 15.2 |  |  |  | 15.2 | 12.5 | 15.2 | 19.8 | 24.8 | 27.0 | 36.7 | top |  |
| 19 | Shadowcraft Boots (16711) | 14.5 |  |  | 1.3 | 15.8 | 16.5 | 15.8 | 20.0 | 24.7 | 26.6 | 35.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Fleetfoot Greaves (11627) | 18.0 |  |  |  | 18.0 | 15.5 | 18.0 | 21.0 | 24.9 | 27.1 | 35.2 | top |  |
| 21 | Swiftwalker Boots (12553) | 14.9 |  |  |  | 14.9 | 12.6 | 14.9 | 19.0 | 23.7 | 25.7 | 34.6 | top |  |
| 23 | Windreaver Greaves (13967) | 15.8 |  |  |  | 15.8 | 24.0 | 15.8 | 18.5 | 22.4 | 25.3 | 34.0 | top |  |
| 27 | Octoclaw Chain Boots (280017) | 24.7 |  |  |  | 24.7 | 22.7 | 24.7 | 26.5 | 28.6 | 29.2 | 33.6 | top |  |
| 28 | Spiritcaller Treads (280953) | 31.1 |  |  | 1.9 | 33.0 | 32.7 | 33.0 | 31.5 | 32.3 | 31.1 | 31.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 29 | Bloodmail Boots (14616) | 21.3 |  |  | 2.0 | 23.2 | 32.8 | 23.2 | 24.3 | 25.7 | 26.2 | 29.6 | top |  |
| 30 | Defiler's Leather Boots (20186) | 20.4 |  |  | 1.8 | 22.2 | 20.5 | 22.2 | 25.1 | 27.6 | 27.7 | 32.4 | top |  |
| 41 | Spiritcaller Boots (280959) | 29.9 |  |  | 0.7 | 30.5 | 30.3 | 30.5 | 30.0 | 29.5 | 28.7 | 28.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 45 | Spiritcaller Treads (273935) | 27.5 |  |  | 1.9 | 29.4 | 28.9 | 29.4 | 27.9 | 28.8 | 27.6 | 28.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 49 | Defiler's Lizardhide Boots (20167) | 21.0 |  |  | 1.5 | 22.6 | 21.3 | 22.6 | 24.3 | 26.0 | 25.8 | 28.9 | set partner |  |
| 50 | Greaves of Withering Despair (22240) | 18.7 |  |  |  | 18.7 | 28.9 | 18.7 | 18.1 | 17.8 | 17.3 | 17.2 | top |  |
| 51 | Spiritcaller Greaves (280945) | 27.7 |  |  | 0.5 | 28.2 | 27.4 | 28.2 | 27.4 | 26.9 | 26.3 | 26.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 52 | Flickerstep Treads (278937) | 28.1 |  |  |  | 28.1 | 27.9 | 28.1 | 27.4 | 27.0 | 26.4 | 26.3 | top |  |
| 64 | Snowrunners (278656) | 27.2 |  |  |  | 27.2 | 26.6 | 27.2 | 26.7 | 26.3 | 25.5 | 25.2 | top |  |
| 66 | Treads of The Five Thunders (227023) | 25.4 |  |  | 1.5 | 26.9 | 26.6 | 26.9 | 26.1 | 25.8 | 25.4 | 25.3 | top |  |
| 67 | Spiritcaller Boots (276541) | 26.1 |  |  | 0.7 | 26.7 | 26.5 | 26.7 | 26.3 | 25.8 | 25.1 | 24.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 68 | Slippers of The Five Thunders (227007) | 25.1 |  |  | 1.5 | 26.5 | 25.9 | 26.5 | 25.4 | 25.0 | 25.0 | 24.8 | top |  |
| 71 | Boots of Gentle Rain (279492) | 26.3 |  |  |  | 26.3 | 25.2 | 26.3 | 25.1 | 24.7 | 24.5 | 24.3 | top |  |
| 80 | Phasewalkers (278301) | 22.8 |  |  |  | 22.8 | 25.1 | 22.8 | 21.6 | 21.7 | 22.4 | 21.7 | top |  |
| 81 | Legionstriders (278266) | 25.0 |  |  |  | 25.0 | 25.0 | 25.0 | 24.4 | 24.0 | 23.2 | 23.1 | top |  |
| 82 | Boots of Elements (16670) | 15.3 |  |  | 1.6 | 16.9 | 15.6 | 16.9 | 17.3 | 18.7 | 20.5 | 24.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Spiritcaller Greaves (273939) | 24.0 |  |  | 0.5 | 24.5 | 23.8 | 24.5 | 23.9 | 23.4 | 22.9 | 22.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 93 | Greaves of The Five Thunders (227015) | 21.8 |  |  | 1.5 | 23.2 | 22.1 | 23.2 | 21.9 | 21.4 | 21.7 | 21.5 | set partner |  |
| 111 | Cadaverous Walkers (14641) | 19.6 |  |  | 0.4 | 19.9 | 19.5 | 19.9 | 20.9 | 20.9 | 18.9 | 18.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 132 | Dreadmist Sandals (16704) | 15.0 |  |  | 1.6 | 16.6 | 16.1 | 16.6 | 17.1 | 17.3 | 16.3 | 15.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | The Postmaster's Treads (13391) | 14.9 |  |  | 1.5 | 16.3 | 15.9 | 16.3 | 16.3 | 16.5 | 16.0 | 15.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 146 | Defias Enforcer's Prowlers (287021) | 15.5 |  |  |  | 15.5 | 15.3 | 15.5 | 16.3 | 16.4 | 14.8 | 14.3 | unvalued: set not in the sim |  |
| 150 | Wildheart Boots (16715) | 13.3 |  |  | 2.4 | 15.7 | 15.0 | 15.7 | 15.3 | 15.2 | 15.1 | 14.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Magister's Boots (16682) | 11.0 |  |  | 1.6 | 12.6 | 12.3 | 12.6 | 12.0 | 12.0 | 12.3 | 12.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Stormcloth Boots (10039) | 11.8 |  |  |  | 11.8 | 11.9 | 11.8 | 12.2 | 12.2 | 11.5 | 11.2 | unvalued: set not in the sim |  |
| 170 | Devout Sandals (16691) | 10.5 |  |  | 1.6 | 12.1 | 11.6 | 12.1 | 11.8 | 11.8 | 11.8 | 11.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (53 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 7.6 |  |  |  | 7.6 | 5.7 | 7.6 | 12.9 | 17.0 | 19.5 | 35.2 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 10.4 |  |  |  | 10.4 | 8.7 | 10.4 | 15.2 | 16.2 | 17.9 | 25.0 | top |  |
| 2 | The Uncertain Circle (278945) | 15.6 |  |  |  | 15.6 | 9.8 | 15.6 | 17.7 | 25.9 | 26.4 | 34.8 | top, current |  |
| 3 | Warden's Signet of Vigilance (275984) | 21.2 |  |  |  | 21.2 | 15.7 | 21.2 | 24.7 | 26.2 | 26.3 | 33.0 | top, current |  |
| 4 | Nordrassil's Ward (279518) | 20.4 |  |  |  | 20.4 | 19.0 | 20.4 | 26.4 | 23.9 | 25.3 | 31.9 | top |  |
| 5 | Watcher's Signet of Vigilance (275980) | 19.6 |  |  |  | 19.6 | 14.2 | 19.6 | 22.9 | 24.3 | 24.7 | 31.5 | top, guide |  |
| 6 | Basaltus' Seal (278269) | 15.0 |  |  |  | 15.0 | 14.1 | 15.0 | 20.4 | 18.3 | 23.3 | 29.1 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 17.7 |  |  |  | 17.7 | 12.5 | 17.7 | 20.3 | 22.0 | 22.2 | 28.2 | top, guide |  |
| 8 | Prismatic Band of Eluding (12017, suffix 1772) | 4.9 |  |  |  | 4.9 | 3.5 | 4.9 | 8.0 | 13.6 | 14.7 | 27.3 | top |  |
| 8 | Prismatic Band of the Defender (12017, suffix 990423) | 10.5 |  |  |  | 10.5 | 9.8 | 10.5 | 13.8 | 12.7 | 13.2 | 16.3 | top |  |
| 9 | Ring of Awareness (272409) | 13.4 |  |  |  | 13.4 | 12.2 | 13.4 | 19.7 | 17.0 | 19.5 | 27.1 | top |  |
| 10 | Jungle Ring of Eluding (12016, suffix 1771) | 4.7 |  |  |  | 4.7 | 3.4 | 4.7 | 7.5 | 12.9 | 13.9 | 26.1 | top |  |
| 11 | Signet of Darkhallow (278981) | 10.9 |  |  |  | 10.9 | 25.2 | 10.9 | 11.5 | 12.2 | 11.7 | 10.8 | top |  |
| 12 | Dark Iron Ring of Eluding (11945, suffix 1766) | 4.5 |  |  |  | 4.5 | 3.2 | 4.5 | 7.1 | 12.3 | 13.2 | 24.9 | top |  |
| 13 | Arctic Ring of Eluding (12014, suffix 1766) | 4.5 |  |  |  | 4.5 | 3.2 | 4.5 | 7.1 | 12.3 | 13.2 | 24.9 | top |  |
| 14 | Swamp Ring of Eluding (12015, suffix 1766) | 4.5 |  |  |  | 4.5 | 3.2 | 4.5 | 7.1 | 12.3 | 13.2 | 24.9 | top |  |
| 15 | Gloomrunner's Ring (278426) | 10.0 |  |  |  | 10.0 | 24.4 | 10.0 | 13.4 | 16.6 | 17.1 | 22.3 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 14.8 |  |  |  | 14.8 | 9.9 | 14.8 | 16.5 | 18.4 | 18.7 | 23.9 | top |  |
| 17 | Ring of Root and Star (278506) | 17.9 |  |  |  | 17.9 | 12.9 | 17.9 | 18.4 | 21.5 | 20.4 | 23.7 | top |  |
| 18 | Band of the Steadfast Hero (22331) | 12.8 |  |  |  | 12.8 | 11.8 | 12.8 | 18.1 | 16.0 | 17.6 | 23.4 | top |  |
| 19 | Ezra's Seal of Authenticity (276396) | 11.8 |  |  |  | 11.8 | 11.1 | 11.8 | 15.2 | 16.2 | 16.2 | 22.9 | top |  |
| 20 | Innervating Band (18701) | 8.3 |  |  |  | 8.3 | 6.6 | 8.3 | 11.8 | 15.4 | 16.5 | 22.6 | top |  |
| 21 | Jasper Link of Eluding (11978, suffix 1760) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 6.3 | 11.0 | 11.6 | 22.5 | top |  |
| 23 | Opal Ring of the Defender (11980, suffix 990423) | 10.5 |  |  |  | 10.5 | 9.8 | 10.5 | 13.8 | 12.7 | 13.2 | 16.3 | top |  |
| 27 | Granite Ring of Eluding (12005, suffix 1760) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 6.3 | 11.0 | 11.6 | 22.5 | top |  |
| 28 | Band of Fallen Ambition (280212) | 6.0 |  |  |  | 6.0 | 22.4 | 6.0 | 8.7 | 12.0 | 13.8 | 19.9 | top |  |
| 29 | Warden's Signet of Ferocity (275981) | 11.0 |  |  |  | 11.0 | 21.9 | 11.0 | 12.2 | 12.6 | 10.9 | 10.5 | top |  |
| 30 | Purified Loop (278927) | 12.9 |  |  |  | 12.9 | 11.8 | 12.9 | 17.3 | 15.6 | 16.9 | 21.8 | top |  |
| 31 | Nighthunt Signet (278547) | 13.2 |  |  |  | 13.2 | 12.6 | 13.2 | 15.2 | 17.6 | 18.2 | 21.8 | top |  |
| 38 | Band of the Bound Wyrm (278395) | 7.1 |  |  |  | 7.1 | 21.1 | 7.1 | 7.6 | 7.8 | 7.1 | 6.8 | top |  |
| 39 | Ring of Demonic Potency (18315) | 10.5 |  |  |  | 10.5 | 9.3 | 10.5 | 15.5 | 13.4 | 15.2 | 21.0 | top |  |
| 40 | Cutthroat's Signet (272408) | 7.5 |  |  |  | 7.5 | 16.6 | 7.5 | 10.7 | 14.1 | 15.1 | 20.9 | top, guide |  |
| 41 | Don Julio's Band (19325) | 10.4 |  |  |  | 10.4 | 20.5 | 10.4 | 10.2 | 11.9 | 10.1 | 10.3 | top |  |
| 43 | Watcher's Signet of Ferocity (275976) | 9.5 |  |  |  | 9.5 | 20.4 | 9.5 | 10.5 | 10.9 | 9.5 | 9.0 | top |  |
| 44 | Legionnaire's Band (19510) | 9.0 |  |  |  | 9.0 | 8.1 | 9.0 | 11.7 | 14.4 | 15.1 | 19.6 | top |  |
| 45 | Ring of Last Light (278311) | 11.5 |  |  |  | 11.5 | 19.6 | 11.5 | 11.3 | 12.9 | 11.3 | 11.5 | top |  |
| 47 | Myrmidon's Signet (2246) | 12.8 |  |  |  | 12.8 | 12.1 | 12.8 | 15.4 | 17.4 | 16.7 | 19.2 | top, guide |  |
| 48 | Naglering (11669) | 11.6 | 0.2 |  |  | 11.8 | 10.8 | 11.8 | 15.4 | 13.8 | 14.8 | 18.9 | top |  |
| 49 | Tracker's Signet of Ferocity (275972) | 7.9 |  |  |  | 7.9 | 18.7 | 7.9 | 8.8 | 9.1 | 7.9 | 7.5 | top |  |
| 51 | Initiate's Signet of Ferocity (275968) | 7.1 |  |  |  | 7.1 | 17.8 | 7.1 | 7.9 | 8.1 | 7.0 | 6.7 | top |  |
| 53 | Venomvessel Ring (280015) | 6.3 |  |  |  | 6.3 | 17.6 | 6.3 | 6.9 | 7.0 | 6.2 | 5.9 | top |  |
| 54 | Rune Band of Wizardry (22339) | 6.2 |  |  |  | 6.2 | 17.2 | 6.2 | 7.0 | 7.1 | 6.2 | 6.2 | top |  |
| 55 | Band of the Better Half (284716) | 14.7 |  |  |  | 14.7 | 10.5 | 14.7 | 12.2 | 17.0 | 14.7 | 14.7 | top |  |
| 57 | Blackstone Ring (17713) | 4.9 |  |  |  | 4.9 | 15.8 | 4.9 | 5.4 | 5.5 | 4.9 | 4.7 | top |  |
| 58 | Warden's Signet of Brilliance (275982) | 14.3 |  |  |  | 14.3 | 13.6 | 14.3 | 14.1 | 15.8 | 13.9 | 14.0 | top |  |
| 60 | Channeler's Ring (272406) | 4.3 |  |  |  | 4.3 | 15.2 | 4.3 | 3.7 | 3.8 | 4.3 | 4.3 | top |  |
| 62 | Band of Flesh (13373) | 12.2 |  |  |  | 12.2 | 11.6 | 12.2 | 13.8 | 14.7 | 13.6 | 14.4 | top |  |
| 63 | Dragonslayer's Signet (18403) | 13.2 |  |  |  | 13.2 | 12.5 | 13.2 | 12.6 | 14.2 | 13.0 | 13.1 | top |  |
| 65 | Ring of Feral Hunger (279512) | 13.1 |  |  |  | 13.1 | 13.6 | 13.1 | 13.6 | 14.0 | 13.3 | 12.9 | top |  |
| 68 | Ouroboros Ring (260216) | 12.6 |  |  |  | 12.6 | 12.3 | 12.6 | 13.3 | 13.2 | 12.0 | 11.7 | top |  |
| 70 | Ring of Violet Diamonds (278921) | 12.4 |  |  |  | 12.4 | 9.3 | 12.4 | 9.1 | 13.0 | 12.4 | 12.7 | top |  |
| 110 | The Postmaster's Seal (13392) | 6.6 |  |  | 1.5 | 8.0 | 7.9 | 8.0 | 8.0 | 8.1 | 8.0 | 7.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (55 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 8.5 |  |  |  | 8.5 | 7.6 | 8.5 | 15.5 | 16.0 | 19.3 | 35.2 | top |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 5.8 |  |  |  | 5.8 | 4.7 | 5.8 | 8.5 | 15.5 | 15.5 | 32.9 | top, guide: unmodelled use |  |
| 3 | Defender's Grip Stabilizer (272440) | 9.4 | 0.8 |  |  | 10.2 | 8.5 | 10.2 | 18.2 | 14.0 | 18.9 | 30.4 | top, guide | yes |
| 4 | Arena Grand Master (19024) | 2.9 | 11.6 |  |  | 14.5 | 14.0 | 14.5 | 15.9 | 19.4 | 19.4 | 28.1 | top |  |
| 5 | Seed of Eternity (278208) | 12.7 |  |  |  | 12.7 | 11.1 | 12.7 | 19.5 | 16.5 | 19.3 | 27.9 | top |  |
| 6 | The Lion Horn of Stormwind (14557) | 5.8 | 9.5 |  |  | 15.3 | 14.3 | 15.3 | 20.2 | 17.6 | 20.7 | 27.8 | top |  |
| 7 | Vigilance Charm (18370) | 1.8 | 21.8 |  |  | 23.6 | 24.0 | 23.6 | 23.6 | 23.7 | 23.7 | 23.7 | top, guide | yes |
| 8 | Mark of Tyranny (13966) | 2.9 | 4.3 |  |  | 7.2 | 6.6 | 7.2 | 8.5 | 12.0 | 12.0 | 20.7 | top, guide |  |
| 9 | Smotts' Compass (4130) | 2.9 |  |  |  | 2.9 | 2.4 | 2.9 | 4.2 | 7.8 | 7.8 | 16.4 | top |  |
| 10 | Frostwolf Insignia Rank 3 (17906) | 2.9 |  |  |  | 2.9 | 2.4 | 2.9 | 4.2 | 7.8 | 7.8 | 16.4 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 4 (17907) | 2.9 |  |  |  | 2.9 | 2.4 | 2.9 | 4.2 | 7.8 | 7.8 | 16.4 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 5 (17908) | 2.9 |  |  |  | 2.9 | 2.4 | 2.9 | 4.2 | 7.8 | 7.8 | 16.4 | top, unvalued: unmodelled use |  |
| 13 | Defiler's Talisman (20072) | 6.5 | 7.8 |  |  | 14.4 | 14.0 | 14.4 | 15.3 | 15.4 | 14.3 | 13.9 | top |  |
| 14 | Prism of Duality (278304) | 0.0 | 1.5 |  |  | 1.5 | 14.4 | 1.5 | 1.5 | 1.5 | 1.5 | 1.5 | top |  |
| 15 | Fingerbreaker Stamp (276743) | 4.3 |  |  |  | 4.3 | 3.5 | 4.3 | 8.0 | 6.1 | 8.4 | 13.7 | top |  |
| 16 | Demon's Blood (10779) | 4.7 |  |  |  | 4.7 | 3.7 | 4.7 | 9.1 | 7.8 | 9.4 | 12.7 | top |  |
| 17 | The Hanging Thread (278939) | 9.7 |  |  |  | 9.7 | 9.5 | 9.7 | 12.5 | 12.6 | 11.6 | 11.1 | top |  |
| 18 | Defiler's Talisman (21115) | 5.5 | 6.2 |  |  | 11.7 | 11.4 | 11.7 | 12.4 | 12.6 | 11.7 | 11.3 | top |  |
| 19 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 11.8 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 20 | Adaptive Combat Assistant (272437) | 5.6 | 5.0 |  |  | 10.6 | 6.3 | 10.6 | 7.5 | 11.6 | 10.4 | 10.6 | top |  |
| 21 | Smolderweb's Eye (13213) | 0.3 |  |  |  | 0.3 | 11.1 | 0.3 | 0.4 | 0.3 | 0.3 | 0.3 | top |  |
| 22 | Behemoth Bones (280065) | 2.7 | 7.4 |  |  | 10.2 | 10.8 | 10.2 | 10.3 | 10.4 | 10.2 | 10.2 | top |  |
| 23 | Force of Will (11810) | 2.9 | 1.4 |  |  | 4.3 | 3.8 | 4.3 | 6.8 | 5.5 | 7.0 | 10.5 | top |  |
| 24 | Cannonball Runner (13382) | 0.0 | 5.0 |  |  | 5.0 | 10.3 | 5.0 | 5.0 | 5.0 | 5.0 | 5.0 | top |  |
| 25 | Chained Essence of Eranikus (10455) | 0.0 | 10.3 |  |  | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | top, current |  |
| 26 | Major Recombobulator (18637) | 0.0 | 9.6 |  |  | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | top |  |
| 27 | Blackhand's Breadth (13965) | 3.9 | 5.1 |  |  | 8.9 | 8.3 | 8.9 | 8.0 | 9.4 | 8.7 | 9.2 | top, current |  |
| 28 | Ankh of Life (1713) | 0.3 | 8.8 |  |  | 9.1 | 8.9 | 9.1 | 8.8 | 8.8 | 9.1 | 9.1 | top |  |
| 29 | Rune of the Guard Captain (19120) | 1.1 |  |  |  | 1.1 | 8.9 | 1.1 | 1.2 | 1.2 | 1.1 | 1.1 | top |  |
| 30 | Lifestone (833) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | 8.5 | 8.5 | 8.5 | 8.5 | top |  |
| 32 | Shen'dralar Relic (277559) | 6.2 |  |  |  | 6.2 | 6.2 | 6.2 | 8.2 | 8.2 | 7.1 | 6.9 | top |  |
| 34 | Mark of Resolution (17759) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | top |  |
| 35 | Darkmoon Card: Heroism (19287) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | top |  |
| 36 | Darkmoon Card: Maelstrom (19289) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | top |  |
| 45 | Ultra-Flash Shadow Reflector (18639) | 2.5 |  |  |  | 2.5 | 1.8 | 2.5 | 5.1 | 4.9 | 5.1 | 4.8 | unvalued: unmodelled use |  |
| 50 | Mark of the Chosen (17774) | 0.0 | 4.7 |  |  | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | current |  |
| 81 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 1.0 | 0.7 | 0.9 | 0.8 | 0.7 | 0.7 | unvalued: unmodelled use |  |
| 89 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 117 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (37 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 164.1 |  |  | 164.1 | 164.1 | 164.1 | 164.1 | 164.1 | 164.1 | 164.1 | top, current |  |
| 2 | Amalgamation Splitter (280207) | 8.0 | 12.9 | 58.9 |  | 79.9 | 78.3 | 79.9 | 83.2 | 86.6 | 87.5 | 93.3 | top |  |
| 3 | Stormwraith's Talon (278220) | 14.9 |  | 61.5 |  | 76.4 | 70.9 | 76.4 | 74.8 | 81.1 | 79.3 | 82.0 | top |  |
| 4 | Deathbringer (17068) | 0.0 | 10.9 | 70.5 |  | 81.4 | 81.4 | 81.4 | 81.4 | 81.4 | 81.4 | 81.4 | top |  |
| 5 | Bandalar's Grasp (278209) | 21.2 |  | 42.0 |  | 63.3 | 76.7 | 63.3 | 62.9 | 63.3 | 63.2 | 63.1 | top |  |
| 6 | Ironfoe (11684) | 0.0 | 30.1 | 45.8 |  | 76.0 | 76.0 | 76.0 | 76.0 | 76.0 | 76.0 | 76.0 | top, guide |  |
| 7 | Deepscar Knucklebreaker (278555) | 6.1 |  | 66.9 |  | 73.0 | 72.9 | 73.0 | 72.9 | 73.8 | 72.8 | 72.9 | top |  |
| 8 | Dreadmire Hatchet (278227) | 6.0 |  | 66.1 |  | 72.0 | 72.3 | 72.0 | 72.6 | 72.8 | 72.1 | 71.9 | top |  |
| 9 | Greenhammer (279261) | 8.3 |  | 54.8 |  | 63.1 | 72.7 | 63.1 | 65.5 | 67.5 | 67.4 | 70.5 | top, guide |  |
| 10 | The Tangleclaw (278668) | 25.2 |  | 39.4 |  | 64.6 | 67.7 | 64.6 | 64.5 | 65.5 | 65.4 | 64.6 | top |  |
| 11 | Beastbreaker (278222) | 5.3 |  | 60.8 |  | 66.1 | 66.2 | 66.1 | 66.6 | 66.8 | 66.0 | 65.8 | top |  |
| 12 | Bagh Nakh (250618) | 5.6 |  | 47.8 |  | 53.4 | 52.0 | 53.4 | 56.2 | 59.3 | 60.5 | 65.9 | top |  |
| 13 | Eskhandar's Right Claw (18203) | 0.0 | 5.9 | 57.5 | 1.3 | 64.6 | 64.6 | 64.6 | 64.6 | 64.6 | 64.6 | 64.6 | top |  |
| 14 | Secare'alas, Edge of Shattering Skies (278461) | 4.4 | 4.9 | 40.7 |  | 50.0 | 63.6 | 50.0 | 50.6 | 50.7 | 49.9 | 49.7 | top |  |
| 15 | Edge of Obsession (278670) | 6.4 |  | 42.4 |  | 48.8 | 47.3 | 48.8 | 51.9 | 55.2 | 56.5 | 62.3 | top |  |
| 16 | Riftbite (278665) | 0.0 |  | 59.0 |  | 59.0 | 59.0 | 59.0 | 59.0 | 59.0 | 59.0 | 59.0 | top |  |
| 17 | Darkspear Skirmisher's Bludgeon (272091) | 8.0 |  | 49.0 |  | 56.9 | 56.8 | 56.9 | 57.9 | 58.2 | 56.9 | 56.5 | top |  |
| 18 | Deceit (228162) | 7.8 |  | 36.4 |  | 44.2 | 43.4 | 44.2 | 46.2 | 49.9 | 49.0 | 57.4 | top |  |
| 19 | Well Balanced Axe (18347) | 7.4 |  | 39.3 |  | 46.7 | 45.3 | 46.7 | 49.4 | 52.1 | 52.7 | 57.1 | top |  |
| 20 | Mass of McGowan (13006) | 7.2 |  | 48.7 |  | 55.9 | 56.0 | 55.9 | 56.7 | 56.9 | 56.0 | 55.7 | top |  |
| 21 | Bone Slicing Hatchet (18737) | 5.6 |  | 38.4 |  | 44.0 | 42.6 | 44.0 | 46.8 | 49.9 | 51.1 | 56.6 | top |  |
| 22 | Demon's Claw of the Channeler (15240, suffix 990630) | 15.5 |  | 36.6 |  | 52.2 | 52.9 | 52.2 | 52.2 | 52.6 | 52.2 | 51.9 | top |  |
| 22 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 15.4 |  | 36.6 |  | 52.1 | 53.0 | 52.1 | 51.7 | 52.0 | 52.1 | 51.9 | top |  |
| 23 | Axe of the Deep Woods (811) | 0.0 | 8.1 | 44.9 |  | 53.0 | 53.0 | 53.0 | 53.0 | 53.0 | 53.0 | 53.0 | top |  |
| 24 | Cinderedge Crescent (280029) | 8.5 |  | 43.0 |  | 51.5 | 51.2 | 51.5 | 51.8 | 52.7 | 51.4 | 51.3 | top |  |
| 25 | Matron's Call (278551) | 17.4 |  | 34.3 |  | 51.7 | 52.5 | 51.7 | 51.4 | 51.8 | 51.7 | 51.4 | top |  |
| 34 | Hand of Edward the Odd (2243) | 19.3 | 1.3 | 27.4 |  | 47.9 | 49.5 | 47.9 | 46.4 | 46.8 | 48.0 | 48.0 | guide |  |
| 58 | Demonfork (12621) | 0.0 |  | 43.5 |  | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | unvalued: unmodelled chance on hit |  |
| 69 | Masterwork Stormhammer (12794) | 0.0 | 4.6 | 36.6 |  | 41.2 | 41.2 | 41.2 | 41.2 | 41.2 | 41.2 | 41.2 | guide |  |
| 90 | Hurd Smasher (13198) | 0.0 |  | 36.4 |  | 36.4 | 36.4 | 36.4 | 36.4 | 36.4 | 36.4 | 36.4 | unvalued: unmodelled chance on hit |  |
| 93 | Fist of Stone (17733) | 6.1 |  | 29.2 |  | 35.3 | 34.9 | 35.3 | 36.0 | 36.2 | 35.3 | 35.0 | unvalued: unmodelled chance on hit |  |
| 106 | Serenity (12781) | 0.0 |  | 33.3 |  | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | unvalued: unmodelled chance on hit |  |
| 109 | Fist of the Damned (10804) | 1.4 |  | 28.4 |  | 29.8 | 29.5 | 29.8 | 31.0 | 30.4 | 31.1 | 32.9 | unvalued: unmodelled chance on hit |  |
| 119 | Fist of Stone (17943) | 1.7 |  | 28.4 |  | 30.1 | 30.0 | 30.1 | 29.9 | 29.8 | 29.8 | 29.9 | unvalued: unmodelled chance on hit |  |
| 147 | Keris of Zul'Serak (12582) | 0.0 | 0.5 | 21.1 |  | 21.5 | 21.5 | 21.5 | 21.5 | 21.5 | 21.5 | 21.5 | guide |  |
| 166 | Enchanted Azsharite Felbane Dagger (10697) | 1.5 |  | 11.9 |  | 13.4 | 13.7 | 13.4 | 13.4 | 13.5 | 13.4 | 13.4 | unvalued: unmodelled use |  |
| 168 | Julie's Dagger (6660) | 0.0 |  | 13.6 |  | 13.6 | 13.6 | 13.6 | 13.6 | 13.6 | 13.6 | 13.6 | unvalued: unmodelled chance on hit |  |

## offhand (74 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 122.9 |  |  |  | 122.9 | 116.3 | 122.9 | 121.5 | 115.3 | 124.9 | 142.2 | top, top shield |  |
| 2 | Bulwark of Lost Seasons (278216) | 127.5 |  |  |  | 127.5 | 120.6 | 127.5 | 125.1 | 114.2 | 125.7 | 136.5 | top, top shield |  |
| 3 | Masterwork Shield of Blocking (10271, suffix 1678) | 83.1 |  |  |  | 83.1 | 76.7 | 83.1 | 74.2 | 87.0 | 99.5 | 134.8 | top, top shield |  |
| 3 | Masterwork Shield of the Defender (10271, suffix 990423) | 96.2 |  |  |  | 96.2 | 91.4 | 96.2 | 93.4 | 85.9 | 93.9 | 100.2 | top |  |
| 4 | Hyperion Shield of Blocking (10367, suffix 1678) | 83.1 |  |  |  | 83.1 | 76.7 | 83.1 | 74.2 | 87.0 | 99.5 | 134.8 | top, top shield |  |
| 4 | Hyperion Shield of the Defender (10367, suffix 990423) | 96.2 |  |  |  | 96.2 | 91.4 | 96.2 | 93.4 | 85.9 | 93.9 | 100.2 | top |  |
| 5 | Exalted Shield of Blocking (14982, suffix 1678) | 83.1 |  |  |  | 83.1 | 76.7 | 83.1 | 74.2 | 87.0 | 99.5 | 134.8 | top, top shield |  |
| 5 | Exalted Shield of the Defender (14982, suffix 990423) | 96.2 |  |  |  | 96.2 | 91.4 | 96.2 | 93.4 | 85.9 | 93.9 | 100.2 | top |  |
| 6 | Mercurial Guard of Blocking (10158, suffix 1678) | 81.8 |  |  |  | 81.8 | 75.5 | 81.8 | 73.0 | 85.9 | 98.3 | 133.5 | top, top shield |  |
| 7 | Crystalline Rampart (278658) | 126.2 |  |  |  | 126.2 | 131.6 | 126.2 | 118.1 | 110.0 | 119.1 | 122.8 | top, top shield, current |  |
| 8 | Evergreen Shield (279262) | 121.0 |  |  |  | 121.0 | 115.0 | 121.0 | 113.4 | 107.2 | 113.9 | 117.7 | top, top shield, guide |  |
| 9 | Bloodfur Bulwark (280063) | 92.9 |  |  |  | 92.9 | 86.9 | 92.9 | 86.1 | 88.9 | 100.8 | 120.3 | top, top shield |  |
| 10 | Barrier Shield (18499) | 90.5 |  |  |  | 90.5 | 84.7 | 90.5 | 83.0 | 85.3 | 99.7 | 120.0 | top, top shield |  |
| 11 | Demon Guard of Blocking (10366, suffix 1675) | 81.8 |  |  |  | 81.8 | 76.2 | 81.8 | 73.7 | 82.0 | 92.9 | 120.0 | top, top shield |  |
| 12 | Heroic Guard of Blocking (15887, suffix 1675) | 80.6 |  |  |  | 80.6 | 75.1 | 80.6 | 72.6 | 81.0 | 91.9 | 119.0 | top |  |
| 13 | Draconian Deflector (12602) | 104.4 |  |  |  | 104.4 | 98.5 | 104.4 | 104.3 | 94.3 | 105.4 | 117.4 | top, top shield |  |
| 14 | Engraved Wall of Blocking (10363, suffix 1674) | 78.1 |  |  |  | 78.1 | 72.7 | 78.1 | 70.3 | 78.8 | 89.3 | 116.3 | top |  |
| 15 | Glorious Shield of Blocking (14973, suffix 1674) | 78.1 |  |  |  | 78.1 | 72.7 | 78.1 | 70.3 | 78.8 | 89.3 | 116.3 | top |  |
| 16 | Emerald Shield of Blocking (10365, suffix 1674) | 76.8 |  |  |  | 76.8 | 71.5 | 76.8 | 69.1 | 77.7 | 88.1 | 115.0 | top |  |
| 17 | Ornate Shield of Blocking (10362, suffix 1674) | 75.6 |  |  |  | 75.6 | 70.3 | 75.6 | 67.9 | 76.6 | 86.8 | 113.6 | top |  |
| 18 | Templar Shield of Blocking (10364, suffix 1674) | 75.6 |  |  |  | 75.6 | 70.3 | 75.6 | 67.9 | 76.6 | 86.8 | 113.6 | top |  |
| 19 | Lofty Shield of Blocking (14930, suffix 1673) | 74.2 |  |  |  | 74.2 | 68.9 | 74.2 | 66.6 | 75.4 | 85.4 | 112.1 | top |  |
| 20 | High Chief's Shield of Blocking (14964, suffix 1673) | 72.9 |  |  |  | 72.9 | 67.7 | 72.9 | 65.4 | 74.3 | 84.1 | 110.8 | top |  |
| 21 | The Immovable Object (19321) | 107.9 |  |  |  | 107.9 | 102.7 | 107.9 | 102.3 | 94.8 | 106.1 | 110.3 | top, top shield |  |
| 25 | Antique Bulwark (281637) | 99.3 |  |  |  | 99.3 | 93.8 | 99.3 | 98.9 | 90.1 | 99.2 | 108.9 | top, top shield |  |
| 27 | Darrowshire Strongguard (14002) | 101.9 |  |  |  | 101.9 | 96.8 | 101.9 | 99.0 | 90.5 | 99.6 | 107.1 | top, top shield |  |
| 30 | Crest of Supremacy (10835) | 94.8 |  |  |  | 94.8 | 89.7 | 94.8 | 93.2 | 87.0 | 96.3 | 106.1 | top |  |
| 33 | Raptorscale Bulwark (280014) | 97.7 |  |  |  | 97.7 | 94.0 | 97.7 | 92.5 | 87.4 | 95.4 | 104.1 | top |  |
| 35 | Observer's Shield (18485) | 97.0 |  |  |  | 97.0 | 103.3 | 97.0 | 90.4 | 83.9 | 91.4 | 94.4 | top, top shield |  |
| 36 | Triumphant Shield of the Defender (15687, suffix 990423) | 96.2 |  |  |  | 96.2 | 91.4 | 96.2 | 93.4 | 85.9 | 93.9 | 100.2 | top |  |
| 36 | Triumphant Shield of the Monkey (15687, suffix 614) | 94.2 |  |  |  | 94.2 | 88.7 | 94.2 | 90.9 | 87.2 | 95.2 | 102.7 | top |  |
| 40 | Skullflame Shield (1168) | 99.0 | 3.2 |  |  | 102.2 | 97.3 | 102.2 | 96.4 | 89.1 | 97.3 | 100.6 | top, top shield, guide |  |
| 41 | Sacred Protector (16998) | 102.0 |  |  |  | 102.0 | 97.3 | 102.0 | 96.1 | 89.6 | 96.4 | 99.2 | top, top shield |  |
| 42 | Intricately Runed Shield (18696) | 98.3 |  |  |  | 98.3 | 93.8 | 98.3 | 92.8 | 85.7 | 96.9 | 100.9 | top |  |
| 43 | Draconian Aegis of the Legion (22336) | 100.5 |  |  |  | 100.5 | 96.2 | 100.5 | 94.1 | 87.4 | 94.8 | 98.0 | top, top shield |  |
| 44 | Rattlecage Buckler (14528) | 99.8 |  |  |  | 99.8 | 95.2 | 99.8 | 94.1 | 87.4 | 95.1 | 98.1 | top |  |
| 45 | Husk of Nerub'enkan (13529) | 98.3 |  |  |  | 98.3 | 93.9 | 98.3 | 94.0 | 86.7 | 94.0 | 98.7 | top |  |
| 46 | Avalanchion's Stony Hide (18673) | 98.4 |  |  |  | 98.4 | 93.7 | 98.4 | 93.4 | 86.8 | 95.1 | 98.3 | top |  |
| 48 | Burrow Barricade (274418) | 98.1 |  |  |  | 98.1 | 93.4 | 98.1 | 92.7 | 86.3 | 92.2 | 94.8 | top |  |
| 49 | Argent Defender (13243) | 98.0 |  |  |  | 98.0 | 93.3 | 98.0 | 92.1 | 85.5 | 92.3 | 95.2 | top |  |
| 50 | Dreadguard's Protector (18756) | 97.9 |  |  |  | 97.9 | 94.1 | 97.9 | 91.7 | 85.1 | 92.4 | 95.7 | top |  |
| 92 | High Councillor's Scepter of Agility (15941, suffix 358) | 3.6 |  |  |  | 3.6 | 2.0 | 3.6 | 6.6 | 10.3 | 12.3 | 19.2 | top held |  |
| 92 | High Councillor's Scepter of Stamina (15941, suffix 333) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | 9.9 | 10.2 | 8.7 | 8.2 | top held |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 8.5 |  |  |  | 8.5 | 7.1 | 8.5 | 11.4 | 14.1 | 14.4 | 18.8 | top held |  |
| 93 | Master's Rod of Agility (15942, suffix 358) | 3.6 |  |  |  | 3.6 | 2.0 | 3.6 | 6.6 | 10.3 | 12.3 | 19.2 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 8.5 |  |  |  | 8.5 | 7.1 | 8.5 | 11.4 | 14.1 | 14.4 | 18.8 | top held |  |
| 94 | Eternal Rod of Agility (15989, suffix 358) | 3.6 |  |  |  | 3.6 | 2.0 | 3.6 | 6.6 | 10.3 | 12.3 | 19.2 | top held |  |
| 94 | Eternal Rod of Stamina (15989, suffix 333) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | 9.9 | 10.2 | 8.7 | 8.2 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 8.5 |  |  |  | 8.5 | 7.1 | 8.5 | 11.4 | 14.1 | 14.4 | 18.8 | top held |  |
| 95 | Elegant Scepter of Agility (15940, suffix 267) | 3.4 |  |  |  | 3.4 | 1.9 | 3.4 | 6.2 | 9.6 | 11.6 | 18.0 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 7.7 |  |  |  | 7.7 | 6.4 | 7.7 | 10.3 | 12.8 | 13.1 | 17.1 | top held |  |
| 96 | Bonecaster's Star of Agility (15986, suffix 267) | 3.4 |  |  |  | 3.4 | 1.9 | 3.4 | 6.2 | 9.6 | 11.6 | 18.0 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 7.7 |  |  |  | 7.7 | 6.4 | 7.7 | 10.3 | 12.8 | 13.1 | 17.1 | top held |  |
| 97 | Astral Orb of Agility (15987, suffix 267) | 3.4 |  |  |  | 3.4 | 1.9 | 3.4 | 6.2 | 9.6 | 11.6 | 18.0 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 7.7 |  |  |  | 7.7 | 6.4 | 7.7 | 10.3 | 12.8 | 13.1 | 17.1 | top held |  |
| 98 | Resplendent Orb of Agility (15988, suffix 267) | 3.4 |  |  |  | 3.4 | 1.9 | 3.4 | 6.2 | 9.6 | 11.6 | 18.0 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 7.7 |  |  |  | 7.7 | 6.4 | 7.7 | 10.3 | 12.8 | 13.1 | 17.1 | top held |  |
| 99 | Mystical Orb of Agility (15938, suffix 212) | 3.1 |  |  |  | 3.1 | 1.8 | 3.1 | 5.8 | 9.0 | 10.8 | 16.8 | top held |  |
| 100 | Councillor's Scepter of Agility (15939, suffix 212) | 3.1 |  |  |  | 3.1 | 1.8 | 3.1 | 5.8 | 9.0 | 10.8 | 16.8 | top held |  |
| 102 | Arachnidian Branch of Agility (15985, suffix 212) | 3.1 |  |  |  | 3.1 | 1.8 | 3.1 | 5.8 | 9.0 | 10.8 | 16.8 | top held |  |
| 103 | Tome of Knowledge (13385) | 9.1 |  |  |  | 9.1 | 8.4 | 9.1 | 10.9 | 13.0 | 13.6 | 16.8 | top held |  |
| 110 | Despair's End (278405) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | 13.2 | 13.5 | 12.6 | 12.2 | top held |  |
| 111 | Tome of the Darkspear Prophecy (272087) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | 13.0 | 13.3 | 12.0 | 11.5 | top held |  |
| 112 | Skull of Burning Shadows (13524) | 1.2 |  |  |  | 1.2 | 11.6 | 1.2 | 2.5 | 2.5 | 2.5 | 2.4 | top held |  |
| 113 | Tome of the Darkspear Prophecy (272088) | 9.7 |  |  |  | 9.7 | 9.4 | 9.7 | 10.5 | 10.7 | 9.7 | 9.2 | top held |  |
| 114 | Brightly Glowing Stone (18523) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | 10.4 | 10.7 | 9.4 | 9.0 | top held |  |
| 115 | Cloud Stone (17737) | 1.6 |  |  |  | 1.6 | 10.5 | 1.6 | 1.7 | 1.7 | 1.6 | 1.9 | top held |  |
| 116 | Ancient Cornerstone Grimoire (17067) | 11.1 | -0.7 |  |  | 10.3 | 10.4 | 10.3 | 10.1 | 10.3 | 10.4 | 10.1 | top held |  |
| 117 | Faintly Glowing Orb (279912) | 9.3 |  |  |  | 9.3 | 9.0 | 9.3 | 10.0 | 10.3 | 9.3 | 8.9 | top held |  |
| 118 | Scepter of Interminable Focus (22329) | 5.6 |  |  |  | 5.6 | 10.2 | 5.6 | 4.1 | 5.6 | 5.4 | 5.9 | top held |  |
| 119 | Tome of the Lost (22253) | 9.0 |  |  |  | 9.0 | 9.1 | 9.0 | 9.2 | 9.4 | 9.0 | 8.7 | top held |  |
| 130 | Furbolg Medicine Pouch (16768) | 5.5 |  |  |  | 5.5 | 5.2 | 5.5 | 6.2 | 6.3 | 5.4 | 5.1 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 1.2 |  |  |  | 1.2 | 1.3 | 1.2 | 1.1 | 1.1 | 1.3 | 1.3 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -2.0 |  |  |  | -2.0 | -0.8 | -2.0 | -5.3 | -8.8 | -10.1 | -16.6 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of the Maelstrom (272432) | 0.0 | -0.2 |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | top |  |

