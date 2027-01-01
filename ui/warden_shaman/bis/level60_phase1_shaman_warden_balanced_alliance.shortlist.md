# Shortlist: shaman_warden_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d7ca43f026ad86c6cfee`, in 5m27s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 58.2% (below uncrushable).

Final set: hit 8.3% (above 8% hit), Defense 377.0 (below 440 Defense), miss+dodge+parry+block 62.7% (below uncrushable).

Weights per point (the six largest):

- current: Parry 4.5895, Dodge 4.3292, Crit 3.3730, MeleeHaste 2.9061, Expertise 2.7911, Block -2.7550
- below 8% hit: Hit 10.9453, Parry 6.4610, Dodge 5.7344, Crit 3.9602, MeleeHaste 3.8899, Expertise 3.2599
- above 8% hit: Parry 4.5895, Dodge 4.3292, Crit 3.3730, MeleeHaste 2.9061, Expertise 2.7911, Block -2.7550
- below 440 Defense: Dodge 8.3672, Parry 8.2935, Block 3.7979, MeleeHaste 3.5164, Crit 3.1927, Expertise 3.0095
- above 440 Defense: Parry 5.3181, Dodge 4.7699, Expertise 4.5933, MeleeHaste 3.1630, Crit 3.0391, Block -0.7318
- below uncrushable: Parry 11.0797, Dodge 10.8935, Block 6.8303, MeleeHaste 4.1771, Crit 3.8438, Expertise 3.7433
- above uncrushable: Parry 15.7215, Dodge 15.4635, Block 11.4973, Crit 3.1984, MeleeHaste 2.5413, Defense 2.2920

## head (42 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Dreadmother (278936) | 42.8 |  |  |  | 42.8 | 45.3 | 42.8 | 50.0 | 36.9 | 55.7 | 67.1 | top |  |
| 2 | Crown of the Crescent Hunt (278302) | 43.0 |  |  |  | 43.0 | 62.5 | 43.0 | 48.6 | 41.9 | 58.8 | 66.2 | top | yes |
| 3 | Howling Peak Helm (279515) | 41.4 |  |  |  | 41.4 | 45.8 | 41.4 | 46.3 | 39.9 | 54.4 | 60.8 | top |  |
| 4 | Roostkeeper's Visage (278273) | 43.8 |  |  |  | 43.8 | 43.2 | 43.8 | 49.4 | 37.5 | 50.0 | 56.3 | top |  |
| 5 | Outlaw's Collar (279253) | 39.2 |  |  |  | 39.2 | 41.7 | 39.2 | 42.6 | 36.9 | 49.6 | 55.5 | top |  |
| 6 | Helm of Narv (2245) | 41.7 |  |  |  | 41.7 | 42.7 | 41.7 | 45.0 | 38.7 | 48.9 | 54.9 | top, guide |  |
| 7 | Hood of Fractured Halls (278972) | 32.2 |  |  |  | 32.2 | 54.3 | 32.2 | 35.6 | 31.2 | 42.3 | 47.4 | top |  |
| 8 | Mask of Festering Madness (278237) | 31.7 |  |  |  | 31.7 | 49.3 | 31.7 | 36.8 | 31.6 | 45.4 | 52.2 | top |  |
| 9 | Shapeshifter's Helm (270117) | 29.4 |  |  |  | 29.4 | 33.6 | 29.4 | 35.8 | 26.4 | 43.3 | 52.2 | top |  |
| 10 | Beaststalker's Cap (16677) | 35.6 |  |  | 1.7 | 37.3 | 39.8 | 37.3 | 41.1 | 35.5 | 46.4 | 51.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Thaloruun, Crown of the Wild King (278488) | 38.2 |  |  |  | 38.2 | 43.2 | 38.2 | 41.5 | 38.9 | 50.1 | 50.5 | top, current |  |
| 12 | Dinofrill Casque (280019) | 37.8 |  |  |  | 37.8 | 39.8 | 37.8 | 40.9 | 35.3 | 45.5 | 49.8 | top, guide |  |
| 13 | Spiritcaller Headdress (280963) | 37.9 |  |  | 0.6 | 38.5 | 49.5 | 38.5 | 40.7 | 34.7 | 37.4 | 37.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 14 | Starsong Circlet (278457) | 29.2 |  |  |  | 29.2 | 49.4 | 29.2 | 31.1 | 26.5 | 28.9 | 29.3 | top |  |
| 15 | Black Dragonscale Helm (252605) | 33.4 |  |  |  | 33.4 | 39.2 | 33.4 | 37.1 | 32.6 | 44.6 | 47.1 | top |  |
| 16 | Backwood Helm (18421) | 34.1 |  |  |  | 34.1 | 37.6 | 34.1 | 37.6 | 32.6 | 43.5 | 47.1 | top, guide |  |
| 17 | Warbear Helm (252485) | 35.1 |  |  |  | 35.1 | 35.3 | 35.1 | 37.5 | 32.4 | 40.9 | 46.6 | top |  |
| 18 | Helm of the Murkwatch (278417) | 34.9 |  |  |  | 34.9 | 46.3 | 34.9 | 35.5 | 30.8 | 32.3 | 33.6 | top |  |
| 19 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 31.5 |  |  |  | 31.5 | 33.8 | 31.5 | 34.9 | 30.0 | 40.2 | 45.1 | top |  |
| 20 | Shadowcraft Cap (16707) | 27.6 |  |  | 1.7 | 29.2 | 31.6 | 29.2 | 32.9 | 28.4 | 39.1 | 44.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Mask of the Unforgiven (13404) | 22.5 |  |  |  | 22.5 | 44.6 | 22.5 | 25.4 | 18.1 | 25.8 | 29.9 | top |  |
| 22 | Masterwork Circlet of Agility (10272, suffix 370) | 24.3 |  |  |  | 24.3 | 30.6 | 24.3 | 29.2 | 25.4 | 39.2 | 43.9 | top |  |
| 23 | Savage Gladiator Helm (11729) | 33.7 |  |  | 1.5 | 35.2 | 35.4 | 35.2 | 37.6 | 32.5 | 39.6 | 43.9 | top, guide |  |
| 24 | Spiritcaller Crown (280957) | 41.0 |  |  | 1.8 | 42.8 | 41.9 | 42.8 | 43.4 | 40.0 | 41.1 | 39.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 25 | Mercurial Circlet of the Monkey (10160, suffix 635) | 30.1 |  |  |  | 30.1 | 32.3 | 30.1 | 33.4 | 28.7 | 38.3 | 42.9 | top |  |
| 29 | Helmet of Ten Storms (16947) | 40.0 |  |  |  | 40.0 | 38.4 | 40.0 | 41.7 | 35.5 | 37.5 | 38.1 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Phantomspeaker Mask (278450) | 36.3 |  |  |  | 36.3 | 35.3 | 36.3 | 37.0 | 32.1 | 34.3 | 34.6 | top |  |
| 44 | Face of The Five Thunders (227021) | 35.0 |  |  | 1.5 | 36.6 | 36.3 | 36.6 | 36.9 | 32.8 | 35.1 | 35.2 | top |  |
| 47 | Coif of The Five Thunders (227002) | 33.4 |  |  | 1.5 | 34.9 | 36.2 | 34.9 | 36.2 | 31.7 | 34.4 | 33.3 | top |  |
| 50 | Dreamcaller's Visage (278206) | 34.7 |  |  |  | 34.7 | 32.3 | 34.7 | 35.6 | 30.4 | 31.9 | 33.7 | top |  |
| 53 | Spiritcaller Helmet (280951) | 33.5 |  |  | 0.3 | 33.9 | 31.6 | 33.9 | 34.9 | 29.9 | 31.2 | 32.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Crown of Tyranny (13359) | 34.1 |  |  |  | 34.1 | 32.7 | 34.1 | 34.2 | 29.9 | 32.0 | 33.1 | top |  |
| 64 | Crown of The Five Thunders (227013) | 31.1 |  |  | 1.5 | 32.6 | 31.7 | 32.6 | 33.2 | 29.0 | 30.9 | 31.0 | set partner |  |
| 72 | Coif of Elements (16667) | 27.7 |  |  | 1.9 | 29.6 | 28.8 | 29.6 | 30.3 | 26.6 | 27.8 | 28.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Defias Enforcer's Mask (287019) | 22.1 |  |  |  | 22.1 | 20.9 | 22.1 | 22.6 | 21.5 | 21.5 | 19.7 | unvalued: set not in the sim |  |
| 113 | Wildheart Cowl (16720) | 17.3 |  |  | 2.7 | 20.0 | 19.2 | 20.0 | 20.6 | 18.1 | 19.0 | 19.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Dreadmist Mask (16698) | 18.2 |  |  | 1.9 | 20.1 | 19.1 | 20.1 | 20.4 | 17.9 | 19.0 | 20.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Devout Crown (16693) | 16.0 |  |  | 1.9 | 17.9 | 16.8 | 17.9 | 18.3 | 15.9 | 16.9 | 18.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Magister's Crown (16686) | 16.2 |  |  | 1.9 | 18.0 | 17.7 | 18.0 | 18.2 | 16.1 | 17.2 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | The Postmaster's Band (13390) | 15.9 |  |  | 1.3 | 17.2 | 16.7 | 17.2 | 17.5 | 15.4 | 16.4 | 17.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 182 | Twilight Cultist Cowl (20408) | 2.7 |  |  |  | 2.7 | 2.7 | 2.7 | 2.8 | 2.4 | 2.5 | 2.3 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (43 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 21.0 |  |  |  | 21.0 | 21.7 | 21.0 | 27.5 | 18.0 | 30.1 | 39.7 | top |  |
| 2 | Talisman of Evasion (13177) | 13.8 |  |  |  | 13.8 | 18.0 | 13.8 | 21.9 | 12.7 | 29.0 | 38.9 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 13.5 |  |  |  | 13.5 | 18.2 | 13.5 | 19.2 | 12.2 | 26.9 | 34.3 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 16.0 |  |  |  | 16.0 | 19.6 | 16.0 | 19.0 | 16.7 | 26.4 | 31.2 | top, guide |  |
| 5 | Hunter's Trophy (278980) | 11.7 |  |  |  | 11.7 | 30.8 | 11.7 | 13.6 | 11.7 | 17.9 | 21.5 | top |  |
| 6 | Verek's Collar (11755) | 12.4 |  |  |  | 12.4 | 13.7 | 12.4 | 17.8 | 11.1 | 20.7 | 27.9 | top, guide |  |
| 7 | Medallion of Grand Marshal Morris (13091) | 13.8 |  |  |  | 13.8 | 14.9 | 13.8 | 18.6 | 9.5 | 20.3 | 27.3 | top |  |
| 8 | Prismatic Pendant of Eluding (12048, suffix 1772) | 8.3 |  |  |  | 8.3 | 11.8 | 8.3 | 13.8 | 9.5 | 20.0 | 26.4 | top |  |
| 8 | Prismatic Pendant of the Defender (12048, suffix 990423) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | 13.8 | 9.3 | 14.0 | 17.7 | top |  |
| 8 | Prismatic Pendant of the Monkey (12048, suffix 612) | 10.7 |  |  |  | 10.7 | 12.2 | 10.7 | 12.4 | 10.7 | 16.4 | 19.6 | top |  |
| 9 | Jungle Necklace of Eluding (12046, suffix 1769) | 7.9 |  |  |  | 7.9 | 11.1 | 7.9 | 13.2 | 9.0 | 19.0 | 25.2 | top |  |
| 9 | Jungle Necklace of the Defender (12046, suffix 990424) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | 13.2 | 8.8 | 13.4 | 17.1 | top |  |
| 10 | Locket of Forbidden Love (279498) | 18.1 |  |  |  | 18.1 | 20.7 | 18.1 | 19.6 | 19.3 | 24.9 | 23.4 | top, current |  |
| 11 | Horn of Ve'han (275736) | 10.7 |  |  |  | 10.7 | 24.8 | 10.7 | 13.1 | 7.9 | 13.5 | 17.7 | top |  |
| 12 | Skywarden Pendant (278298) | 11.0 |  |  |  | 11.0 | 24.5 | 11.0 | 12.9 | 11.3 | 18.3 | 21.2 | top |  |
| 13 | Sentinel's Medallion (19538) | 12.5 |  |  |  | 12.5 | 14.9 | 12.5 | 14.9 | 12.8 | 20.5 | 24.5 | top |  |
| 14 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 7.5 |  |  |  | 7.5 | 10.4 | 7.5 | 12.6 | 8.5 | 18.0 | 24.0 | top |  |
| 15 | Swamp Pendant of Eluding (12045, suffix 1768) | 7.5 |  |  |  | 7.5 | 10.4 | 7.5 | 12.6 | 8.5 | 18.0 | 24.0 | top |  |
| 16 | Great Bear's Mark (278323) | 19.1 |  |  |  | 19.1 | 19.1 | 19.1 | 21.6 | 17.5 | 22.7 | 24.0 | top |  |
| 17 | Onyxia Tooth Pendant (18404) | 11.2 |  |  |  | 11.2 | 23.5 | 11.2 | 12.1 | 10.7 | 15.1 | 16.7 | top |  |
| 18 | Arctic Pendant of Eluding (12044, suffix 1764) | 7.0 |  |  |  | 7.0 | 9.8 | 7.0 | 12.0 | 8.0 | 17.0 | 22.8 | top |  |
| 19 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 6.6 |  |  |  | 6.6 | 9.1 | 6.6 | 11.4 | 7.4 | 16.0 | 21.5 | top |  |
| 20 | Vermilion Necklace of Eluding (12027, suffix 1760) | 6.6 |  |  |  | 6.6 | 9.1 | 6.6 | 11.4 | 7.4 | 16.0 | 21.5 | top |  |
| 20 | Vermilion Necklace of the Defender (12027, suffix 990424) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | 13.2 | 8.8 | 13.4 | 17.1 | top |  |
| 21 | Obsidian Pendant of Eluding (12035, suffix 1760) | 6.6 |  |  |  | 6.6 | 9.1 | 6.6 | 11.4 | 7.4 | 16.0 | 21.5 | top |  |
| 22 | Granite Necklace of Eluding (12036, suffix 1760) | 6.6 |  |  |  | 6.6 | 9.1 | 6.6 | 11.4 | 7.4 | 16.0 | 21.5 | top |  |
| 22 | Granite Necklace of the Defender (12036, suffix 990424) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | 13.2 | 8.8 | 13.4 | 17.1 | top |  |
| 22 | Granite Necklace of the Monkey (12036, suffix 611) | 10.2 |  |  |  | 10.2 | 11.5 | 10.2 | 11.8 | 10.1 | 15.4 | 18.4 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 13.3 |  |  |  | 13.3 | 13.9 | 13.3 | 14.5 | 12.6 | 17.2 | 20.2 | top |  |
| 27 | Sentinel's Medallion (19539) | 10.0 |  |  |  | 10.0 | 11.9 | 10.0 | 11.9 | 10.2 | 16.4 | 19.6 | top |  |
| 28 | Mark of Captivity (287024) | 12.5 |  |  |  | 12.5 | 12.4 | 12.5 | 14.8 | 9.6 | 15.3 | 19.6 | top |  |
| 29 | Gorget of Remorse (278475) | 14.2 |  |  |  | 14.2 | 19.3 | 14.2 | 14.3 | 14.8 | 14.7 | 12.2 | top |  |
| 31 | Star of Mystaria (12103) | 5.3 |  |  |  | 5.3 | 18.8 | 5.3 | 5.4 | 4.5 | 4.9 | 5.6 | top |  |
| 32 | King's Covenant (278495) | 5.7 |  |  |  | 5.7 | 18.6 | 5.7 | 5.6 | 5.5 | 5.7 | 5.7 | top |  |
| 33 | Pendant of Celerity (22340) | 4.5 |  |  |  | 4.5 | 17.7 | 4.5 | 6.0 | 5.3 | 10.2 | 12.1 | top |  |
| 34 | Nacreous Shell Necklace (22403) | 7.0 |  |  |  | 7.0 | 17.6 | 7.0 | 7.0 | 6.2 | 6.7 | 7.4 | top |  |
| 35 | Everstaring Abomination Eye (284097) | 7.5 |  |  |  | 7.5 | 17.0 | 7.5 | 7.6 | 6.3 | 6.8 | 8.1 | top |  |
| 36 | Beads of Ogre Might (22150) | 6.0 |  |  |  | 6.0 | 16.5 | 6.0 | 6.0 | 5.3 | 5.6 | 6.3 | top |  |
| 37 | Shockseed Amulet (278546) | 14.8 |  |  |  | 14.8 | 15.6 | 14.8 | 15.7 | 13.5 | 15.6 | 15.5 | top |  |
| 38 | Whisperchain Amulet (278453) | 14.6 |  |  |  | 14.6 | 13.7 | 14.6 | 15.4 | 13.0 | 14.0 | 15.1 | top |  |
| 40 | Eskhandar's Collar (18205) | 12.1 |  |  | 1.0 | 13.1 | 12.7 | 13.1 | 12.9 | 11.6 | 12.9 | 13.5 | top |  |
| 41 | Riptide Pendant (278933) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | 12.0 | 10.9 | 12.3 | 12.7 | top |  |
| 76 | Lei of Lilies (1315) | 5.7 |  |  |  | 5.7 | 4.4 | 5.7 | 6.0 | 4.8 | 5.2 | 6.2 | unvalued: unmodelled use |  |

## shoulder (44 of 1636 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 37.9 |  |  |  | 37.9 | 40.1 | 37.9 | 45.1 | 31.8 | 49.9 | 61.1 | top |  |
| 2 | Theramore Epaulets (271956) | 35.8 |  |  |  | 35.8 | 41.2 | 35.8 | 40.4 | 35.2 | 49.8 | 54.8 | top | yes |
| 3 | Highlander's Chain Pauldrons (20055) | 35.9 |  |  | 1.7 | 37.6 | 40.4 | 37.6 | 41.3 | 35.8 | 46.8 | 51.7 | top |  |
| 4 | Skullforged Pauldrons (278925) | 34.6 |  |  |  | 34.6 | 38.7 | 34.6 | 38.7 | 33.4 | 45.2 | 49.7 | top |  |
| 5 | Spaulders of the King's Hunt (278410) | 34.3 |  |  |  | 34.3 | 49.3 | 34.3 | 37.9 | 32.6 | 43.0 | 47.3 | top |  |
| 6 | Theramore Pauldrons (271955) | 28.7 |  |  |  | 28.7 | 34.2 | 28.7 | 33.1 | 28.9 | 43.4 | 48.9 | top |  |
| 7 | Highlander's Leather Shoulders (20059) | 31.4 |  |  | 1.7 | 33.1 | 35.8 | 33.1 | 36.4 | 31.8 | 41.4 | 46.0 | top |  |
| 8 | Doomwarden Spaulders (278987) | 36.0 |  |  |  | 36.0 | 36.1 | 36.0 | 40.8 | 31.8 | 41.5 | 45.0 | top |  |
| 9 | Stratholme Militia Shoulderguard (18742) | 27.6 |  |  |  | 27.6 | 31.7 | 27.6 | 31.5 | 27.2 | 38.6 | 43.1 | top |  |
| 10 | Pauldrons of the Hollow God (278431) | 26.9 |  |  |  | 26.9 | 43.0 | 26.9 | 27.4 | 24.0 | 25.1 | 25.2 | top |  |
| 11 | Highlander's Mail Pauldrons (20056) | 33.3 |  |  | 1.4 | 34.7 | 35.5 | 34.7 | 37.0 | 32.1 | 38.3 | 41.2 | top |  |
| 12 | Bone Golem Shoulders (18686) | 27.7 |  |  |  | 27.7 | 31.2 | 27.7 | 31.2 | 26.9 | 36.9 | 40.8 | top, guide |  |
| 13 | Highlander's Lizardhide Shoulders (20060) | 30.9 |  |  | 1.4 | 32.3 | 33.8 | 32.3 | 34.6 | 30.2 | 37.2 | 40.6 | top |  |
| 14 | Wyrmtongue Shoulders (13358) | 21.7 |  |  |  | 21.7 | 25.9 | 21.7 | 25.6 | 22.1 | 33.8 | 39.0 | top |  |
| 15 | Shadowcraft Spaulders (16708) | 20.5 |  |  | 1.7 | 22.2 | 28.4 | 22.2 | 25.9 | 22.6 | 33.7 | 38.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Twin Fang Mantle (278660) | 27.5 |  |  |  | 27.5 | 35.1 | 27.5 | 30.0 | 26.2 | 34.3 | 38.2 | top |  |
| 17 | Spiritcaller Spaulders (280956) | 35.4 |  |  | 1.8 | 37.2 | 36.6 | 37.2 | 37.8 | 35.6 | 36.1 | 32.8 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Spaulders of Lost Paths (278421) | 24.3 |  |  |  | 24.3 | 37.5 | 24.3 | 27.3 | 23.5 | 33.0 | 37.6 | top |  |
| 19 | Demondash Spaulders (18320) | 27.1 |  |  |  | 27.1 | 29.0 | 27.1 | 29.7 | 25.7 | 33.4 | 36.8 | top |  |
| 20 | Golem Fitted Pauldrons (22212) | 27.5 |  |  |  | 27.5 | 28.7 | 27.5 | 30.0 | 25.7 | 33.0 | 36.6 | top |  |
| 21 | Beaststalker's Mantle (16679) | 27.4 |  |  | 1.7 | 29.1 | 29.8 | 29.1 | 31.4 | 27.1 | 33.4 | 36.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Spaulders of the Unseen (13116) | 20.2 |  |  |  | 20.2 | 24.5 | 20.2 | 23.9 | 20.7 | 31.8 | 36.5 | top |  |
| 23 | Auroral Epaulets (278607) | 12.7 |  |  |  | 12.7 | 36.4 | 12.7 | 12.8 | 11.7 | 12.1 | 11.6 | top |  |
| 24 | Skyhowl Spaulder (278959) | 22.6 |  |  |  | 22.6 | 36.1 | 22.6 | 24.7 | 21.2 | 22.9 | 20.7 | top |  |
| 25 | Pauldrons of The Five Thunders (227003) | 24.1 |  |  | 1.5 | 25.7 | 36.1 | 25.7 | 26.1 | 23.0 | 23.9 | 24.2 | top |  |
| 26 | Spiritcaller Mantle (280962) | 33.9 |  |  | 0.6 | 34.5 | 33.7 | 34.5 | 34.8 | 30.5 | 32.7 | 32.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 31 | Deepburn Mantle (278946) | 17.8 |  |  |  | 17.8 | 34.3 | 17.8 | 17.6 | 16.0 | 17.3 | 17.6 | top |  |
| 33 | Spiritcaller Spaulders (273934) | 30.9 |  |  | 1.8 | 32.7 | 32.1 | 32.7 | 33.2 | 31.3 | 31.8 | 28.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 34 | Savage Gladiator Shoulders (277117) | 22.2 |  |  | 1.5 | 23.7 | 33.2 | 23.7 | 24.1 | 21.0 | 22.0 | 22.8 | top |  |
| 40 | Gravesilk Mantle (278942) | 30.8 |  |  |  | 30.8 | 29.0 | 30.8 | 31.5 | 27.0 | 28.3 | 29.5 | top |  |
| 42 | Stormshroud Shoulders (15058) | 20.1 |  |  | 0.0 | 20.1 | 20.9 | 20.1 | 24.2 | 18.5 | 26.0 | 30.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 43 | Spiritcaller Epaulets (280944) | 29.4 |  |  | 0.3 | 29.8 | 28.0 | 29.8 | 30.5 | 26.2 | 27.5 | 28.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 45 | Spiritcaller Mantle (276540) | 29.5 |  |  | 0.6 | 30.1 | 29.4 | 30.1 | 30.3 | 26.6 | 28.6 | 28.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 54 | Spaulders of The Five Thunders (227019) | 26.6 |  |  | 1.5 | 28.2 | 28.0 | 28.2 | 28.8 | 27.3 | 27.5 | 24.2 | top |  |
| 55 | Theramore Shoulderguards (272957) | 28.0 |  |  |  | 28.0 | 27.5 | 28.0 | 28.5 | 24.9 | 26.2 | 26.5 | top |  |
| 65 | Pauldrons of Elements (16669) | 24.1 |  |  | 1.9 | 25.9 | 25.4 | 25.9 | 27.2 | 23.3 | 24.8 | 24.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Spiritcaller Epaulets (273938) | 25.6 |  |  | 0.3 | 25.9 | 24.4 | 25.9 | 26.5 | 22.8 | 23.9 | 24.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 76 | Mantle of The Five Thunders (227011) | 22.8 |  |  | 1.5 | 24.3 | 23.2 | 24.3 | 25.0 | 21.6 | 22.5 | 22.9 | set partner |  |
| 105 | Wildheart Spaulders (16718) | 15.1 |  |  | 2.7 | 17.8 | 17.1 | 17.8 | 18.1 | 16.0 | 16.8 | 17.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Mantle (16701) | 15.5 |  |  | 1.9 | 17.3 | 16.4 | 17.3 | 17.4 | 15.4 | 16.3 | 17.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Defias Enforcer's Shoulderpads (276741) | 16.4 |  |  |  | 16.4 | 15.7 | 16.4 | 16.5 | 14.5 | 15.5 | 16.2 | unvalued: set not in the sim |  |
| 133 | Magister's Mantle (16689) | 11.6 |  |  | 1.9 | 13.5 | 13.3 | 13.5 | 13.6 | 12.1 | 12.9 | 13.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Devout Mantle (16695) | 9.5 |  |  | 1.9 | 11.4 | 11.2 | 11.4 | 11.7 | 10.3 | 10.9 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Twilight Cultist Mantle (20406) | 2.5 |  |  |  | 2.5 | 2.5 | 2.5 | 2.6 | 2.2 | 2.3 | 2.1 | unvalued: set not in the sim |  |

## back (40 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 18.6 |  |  |  | 18.6 | 23.1 | 18.6 | 25.4 | 19.5 | 34.2 | 42.9 | top, guide |  |
| 2 | Omenfur Pelt (278962) | 16.0 |  |  |  | 16.0 | 33.3 | 16.0 | 18.9 | 16.3 | 25.5 | 30.0 | top |  |
| 3 | Phantom Commander Cloak (278259) | 13.3 |  |  |  | 13.3 | 18.6 | 13.3 | 17.0 | 15.0 | 26.2 | 30.6 | top |  |
| 4 | Regent's Veil (278550) | 19.5 |  |  |  | 19.5 | 29.2 | 19.5 | 21.5 | 15.9 | 21.0 | 25.5 | top |  |
| 5 | Redoubt Cloak (18495) | 17.5 |  |  |  | 17.5 | 17.2 | 17.5 | 20.9 | 13.3 | 21.2 | 27.1 | top, guide |  |
| 6 | Cloak of the Unerring (278412) | 15.2 |  |  |  | 15.2 | 26.9 | 15.2 | 16.4 | 14.4 | 18.6 | 21.0 | top |  |
| 7 | Cloak of the Verdant Conclave (278446) | 21.2 |  |  |  | 21.2 | 22.4 | 21.2 | 24.9 | 20.3 | 26.9 | 26.5 | top, current | yes |
| 8 | Shroud of Bygone Thrones (278514) | 17.9 |  |  |  | 17.9 | 19.6 | 17.9 | 19.8 | 17.3 | 23.5 | 26.8 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 14.3 |  |  |  | 14.3 | 17.0 | 14.3 | 16.9 | 14.6 | 22.7 | 26.7 | top |  |
| 10 | Astral Veil (278539) | 13.1 |  |  |  | 13.1 | 24.8 | 13.1 | 13.1 | 11.7 | 12.3 | 13.2 | top |  |
| 11 | Eskhandar's Pelt (18204) | 12.6 |  |  | 1.0 | 13.6 | 24.3 | 13.6 | 13.5 | 12.1 | 13.3 | 13.6 | top |  |
| 12 | Decayer's Drape (278270) | 11.8 |  |  |  | 11.8 | 24.2 | 11.8 | 13.6 | 11.2 | 12.8 | 12.1 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 17.0 |  |  |  | 17.0 | 17.5 | 17.0 | 18.4 | 15.9 | 20.5 | 23.2 | top, guide |  |
| 14 | Stalwart Cloak (272415) | 13.5 |  |  |  | 13.5 | 23.0 | 13.5 | 13.8 | 11.6 | 12.3 | 13.3 | top |  |
| 15 | Blisterbane Wrap (12552) | 11.5 |  |  |  | 11.5 | 14.4 | 11.5 | 14.6 | 12.3 | 19.5 | 22.9 | top |  |
| 16 | Predator's Shroud (287044) | 14.9 |  |  |  | 14.9 | 15.6 | 14.9 | 16.4 | 14.1 | 19.1 | 22.2 | top |  |
| 17 | Cape of the Black Baron (13340) | 10.3 |  |  |  | 10.3 | 13.9 | 10.3 | 12.7 | 11.3 | 18.6 | 21.5 | top |  |
| 18 | The Emperor's New Cape (11930) | 14.7 |  |  |  | 14.7 | 14.9 | 14.7 | 16.0 | 13.6 | 18.2 | 21.3 | top, guide |  |
| 19 | Bloodmoon Cloak (12967) | 15.1 |  |  |  | 15.1 | 13.8 | 15.1 | 16.6 | 12.0 | 15.9 | 19.8 | top |  |
| 20 | Master's Cloak of the Defender (10249, suffix 990424) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | 14.9 | 10.3 | 15.0 | 18.5 | top |  |
| 20 | Master's Cloak of the Monkey (10249, suffix 611) | 11.9 |  |  |  | 11.9 | 13.2 | 11.9 | 13.6 | 11.6 | 16.9 | 19.8 | top |  |
| 21 | Masterwork Cape of the Defender (10267, suffix 990424) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | 14.9 | 10.3 | 15.0 | 18.5 | top |  |
| 21 | Masterwork Cape of the Monkey (10267, suffix 611) | 11.9 |  |  |  | 11.9 | 13.2 | 11.9 | 13.6 | 11.6 | 16.9 | 19.8 | top |  |
| 22 | Supreme Cape of the Monkey (15437, suffix 611) | 11.9 |  |  |  | 11.9 | 13.2 | 11.9 | 13.6 | 11.6 | 16.9 | 19.8 | top |  |
| 23 | Adventurer's Cape of Agility (10258, suffix 267) | 8.4 |  |  |  | 8.4 | 11.8 | 8.4 | 10.8 | 9.5 | 16.8 | 19.6 | top |  |
| 23 | Adventurer's Cape of the Defender (10258, suffix 990424) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | 14.9 | 10.3 | 15.0 | 18.5 | top |  |
| 24 | Dark Phantom Cape (13122) | 8.3 |  |  |  | 8.3 | 11.6 | 8.3 | 10.9 | 9.5 | 16.7 | 19.6 | top |  |
| 28 | Blackveil Cape (11626) | 8.9 |  |  |  | 8.9 | 12.2 | 8.9 | 11.3 | 9.9 | 16.8 | 19.5 | top |  |
| 29 | Howler's Furs (272414) | 8.9 |  |  |  | 8.9 | 19.3 | 8.9 | 8.9 | 7.9 | 8.3 | 9.0 | top |  |
| 30 | Cloak of Warding (18413) | 14.1 |  |  |  | 14.1 | 14.9 | 14.1 | 16.8 | 11.3 | 16.7 | 19.2 | top |  |
| 43 | Arcanoweave Cloak (272411) | 6.2 |  |  |  | 6.2 | 17.7 | 6.2 | 6.2 | 5.8 | 6.0 | 5.9 | top |  |
| 44 | Cloak of the Honor Guard (20073) | 13.5 |  |  |  | 13.5 | 13.9 | 13.5 | 14.4 | 12.6 | 15.6 | 17.6 | top |  |
| 49 | Drape of the Black Thorn (278215) | 15.9 |  |  |  | 15.9 | 15.4 | 15.9 | 15.8 | 14.0 | 15.4 | 16.1 | top |  |
| 52 | Cloak of Wild Majesty (280205) | 15.2 |  |  |  | 15.2 | 15.4 | 15.2 | 15.9 | 14.2 | 15.7 | 15.0 | top |  |
| 59 | Cloak of the Tidemistress (276737) | 11.7 |  |  |  | 11.7 | 15.8 | 11.7 | 11.9 | 10.0 | 10.6 | 11.7 | top |  |
| 62 | Chromatic Cloak (18509) | 14.1 |  |  |  | 14.1 | 13.1 | 14.1 | 15.2 | 12.6 | 13.3 | 14.0 | top |  |
| 63 | Drape of the Black March (278917) | 14.7 |  |  |  | 14.7 | 15.1 | 14.7 | 14.5 | 13.0 | 14.7 | 14.4 | top |  |
| 64 | Fel Cape (279269) | 14.8 |  |  |  | 14.8 | 13.7 | 14.8 | 14.7 | 12.7 | 14.2 | 15.0 | top |  |
| 65 | Sapphiron Drape (17078) | 14.7 |  |  |  | 14.7 | 14.6 | 14.7 | 14.6 | 12.9 | 14.1 | 15.0 | top |  |
| 69 | Cloak of Earth and Sky (279270) | 13.9 |  |  |  | 13.9 | 12.5 | 13.9 | 14.2 | 12.2 | 12.8 | 14.3 | top |  |

## chest (45 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreambound Husk (278429) | 44.8 |  |  |  | 44.8 | 48.5 | 44.8 | 52.8 | 38.5 | 58.9 | 70.5 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 51.8 |  |  |  | 51.8 | 56.8 | 51.8 | 56.5 | 49.1 | 64.9 | 70.2 | top, current | yes |
| 3 | Warhide Vest (278973) | 48.3 |  |  |  | 48.3 | 53.0 | 48.3 | 53.6 | 46.2 | 61.9 | 68.3 | top |  |
| 4 | Tunic of the Restless (278449) | 36.8 |  |  |  | 36.8 | 55.6 | 36.8 | 43.1 | 36.5 | 52.1 | 60.2 | top |  |
| 5 | Scarletfang Vest (278935) | 28.9 |  |  |  | 28.9 | 59.9 | 28.9 | 35.4 | 33.1 | 50.8 | 53.8 | top |  |
| 6 | Breastplate of Bloodthirst (12757) | 35.7 |  |  |  | 35.7 | 51.6 | 35.7 | 40.6 | 35.4 | 50.6 | 57.9 | top |  |
| 7 | Wildfang Chainmail (278544) | 42.2 |  |  |  | 42.2 | 56.9 | 42.2 | 46.6 | 40.2 | 52.8 | 57.7 | top |  |
| 8 | Onyxia Scale Breastplate (15141) | 47.6 |  |  |  | 47.6 | 50.2 | 47.6 | 50.8 | 44.3 | 53.8 | 56.0 | top |  |
| 9 | Dawn Armor (252483) | 28.0 |  |  |  | 28.0 | 47.8 | 28.0 | 33.9 | 29.9 | 48.8 | 54.9 | top |  |
| 10 | Beaststalker's Tunic (16674) | 38.3 |  |  | 1.7 | 40.0 | 43.3 | 40.0 | 44.0 | 38.3 | 49.7 | 54.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Ritualforged Breastplate (280210) | 42.3 |  |  |  | 42.3 | 52.3 | 42.3 | 42.9 | 37.8 | 39.6 | 40.4 | top |  |
| 12 | Ogre Forged Hauberk (18530) | 38.4 |  |  |  | 38.4 | 42.4 | 38.4 | 42.0 | 36.7 | 48.3 | 51.8 | top, guide |  |
| 13 | Furbolg Rib Protector (280084) | 32.2 |  |  |  | 32.2 | 51.5 | 32.2 | 35.9 | 30.9 | 41.4 | 45.9 | top, guide |  |
| 14 | Savage Gladiator Chain (11726) | 40.5 |  |  | 1.5 | 42.0 | 44.5 | 42.0 | 44.5 | 39.3 | 48.5 | 51.0 | top, guide |  |
| 15 | Blightbark Hauberk (278251) | 34.3 |  |  |  | 34.3 | 50.8 | 34.3 | 35.2 | 30.6 | 31.8 | 32.2 | top |  |
| 16 | Songbird Blouse (13378) | 33.6 |  |  |  | 33.6 | 35.2 | 33.6 | 38.8 | 29.1 | 42.4 | 50.6 | top |  |
| 17 | Chain of the Dark Elder (278314) | 38.5 |  |  |  | 38.5 | 44.1 | 38.5 | 42.1 | 37.7 | 48.0 | 50.4 | top |  |
| 18 | Vest of the Lightless Sky (278509) | 34.3 |  |  |  | 34.3 | 49.2 | 34.3 | 37.2 | 33.0 | 44.0 | 47.6 | top |  |
| 19 | Hyena Hide Jerkin (18478) | 27.7 |  |  |  | 27.7 | 31.0 | 27.7 | 33.7 | 24.5 | 39.7 | 48.0 | top |  |
| 20 | Spiritcaller Armor (280955) | 45.8 |  |  | 1.8 | 47.6 | 46.8 | 47.6 | 48.0 | 42.5 | 45.3 | 45.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 21 | Masterwork Breastplate of Agility (10266, suffix 371) | 27.9 |  |  |  | 27.9 | 34.4 | 27.9 | 33.0 | 28.7 | 43.1 | 47.8 | top |  |
| 22 | Triumphant Chestpiece of Agility (15680, suffix 371) | 27.9 |  |  |  | 27.9 | 34.4 | 27.9 | 33.0 | 28.7 | 43.1 | 47.8 | top |  |
| 23 | Shadowcraft Tunic (16721) | 26.7 |  |  | 1.7 | 28.3 | 41.4 | 28.3 | 32.9 | 28.5 | 41.7 | 47.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Mercurial Breastplate of Agility (10157, suffix 371) | 27.7 |  |  |  | 27.7 | 34.2 | 27.7 | 32.8 | 28.5 | 42.9 | 47.6 | top |  |
| 25 | Scales of the Devourer (282027) | 37.8 |  |  |  | 37.8 | 39.9 | 37.8 | 40.5 | 35.5 | 43.6 | 47.1 | top |  |
| 29 | Spiritcaller Embrace (280961) | 44.0 |  |  | 0.6 | 44.6 | 43.3 | 44.6 | 45.2 | 39.5 | 42.0 | 42.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Royal Decorated Armor (11820) | 36.8 |  |  |  | 36.8 | 37.0 | 36.8 | 39.3 | 33.8 | 41.0 | 45.0 | top |  |
| 32 | Bloodmail Hauberk (14611) | 33.2 |  |  | 1.8 | 35.0 | 35.2 | 35.0 | 39.8 | 32.1 | 39.4 | 44.5 | top |  |
| 33 | Breastplate of the Chosen (13090) | 35.3 |  |  |  | 35.3 | 37.2 | 35.3 | 38.3 | 33.2 | 41.2 | 44.3 | top |  |
| 39 | Defias Enforcer's Chest (287020) | 25.4 |  |  |  | 25.4 | 29.6 | 25.4 | 29.1 | 25.5 | 36.9 | 41.9 | unvalued: set not in the sim |  |
| 46 | Spiritcaller Breastplate (280950) | 39.8 |  |  | 0.3 | 40.1 | 37.7 | 40.1 | 41.1 | 35.3 | 37.0 | 37.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 47 | Chain of The Five Thunders (227024) | 38.9 |  |  | 1.5 | 40.4 | 40.3 | 40.4 | 40.8 | 36.3 | 38.7 | 38.6 | top |  |
| 49 | Breastplate of the Drowned Moon (278931) | 39.5 |  |  |  | 39.5 | 40.1 | 39.5 | 39.9 | 35.3 | 37.9 | 36.8 | top |  |
| 55 | Vest of The Five Thunders (227004) | 34.3 |  |  | 1.5 | 35.8 | 36.7 | 35.8 | 38.4 | 32.6 | 35.2 | 34.1 | top |  |
| 68 | Tunic of The Five Thunders (227016) | 34.2 |  |  | 1.5 | 35.7 | 34.9 | 35.7 | 36.4 | 31.8 | 33.8 | 33.7 | top |  |
| 73 | Vest of Elements (16666) | 32.0 |  |  | 1.9 | 33.8 | 34.0 | 33.8 | 35.1 | 30.6 | 32.3 | 32.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Stormshroud Armor (15056) | 18.1 |  |  | 0.0 | 18.2 | 20.7 | 18.2 | 22.1 | 17.2 | 25.0 | 27.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 106 | Dragonscale Breastplate (8367) | 24.1 |  |  |  | 24.1 | 21.9 | 24.1 | 25.6 | 20.9 | 21.3 | 22.7 | unvalued: unmodelled use |  |
| 109 | Cadaverous Armor (14637) | 20.3 |  |  | 0.4 | 20.6 | 21.0 | 20.6 | 22.8 | 19.0 | 22.7 | 25.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 116 | Dreadmist Robe (16700) | 20.5 |  |  | 1.9 | 22.4 | 21.5 | 22.4 | 23.9 | 20.0 | 21.9 | 22.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Wildheart Vest (16706) | 19.3 |  |  | 2.7 | 22.0 | 20.7 | 22.0 | 22.7 | 19.6 | 20.6 | 21.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | The Postmaster's Tunic (13388) | 17.9 |  |  | 1.3 | 19.2 | 18.5 | 19.2 | 19.5 | 17.2 | 18.2 | 19.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 149 | Devout Robe (16690) | 16.8 |  |  | 1.9 | 18.7 | 17.6 | 18.7 | 19.1 | 16.6 | 17.6 | 18.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Magister's Robes (16688) | 16.1 |  |  | 1.9 | 18.0 | 17.6 | 18.0 | 18.3 | 16.2 | 17.2 | 17.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Twilight Cultist Robe (20407) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | 3.4 | 3.0 | 3.0 | 2.8 | unvalued: set not in the sim |  |

## wrist (42 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 26.4 |  |  |  | 26.4 | 40.5 | 26.4 | 29.8 | 25.7 | 35.7 | 40.1 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 18.3 |  |  |  | 18.3 | 38.0 | 18.3 | 21.5 | 18.5 | 28.2 | 32.8 | top |  |
| 3 | Destructive Bindings (278948) | 20.3 |  |  |  | 20.3 | 35.1 | 20.3 | 22.8 | 20.4 | 27.2 | 28.4 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 18.8 |  |  |  | 18.8 | 22.5 | 18.8 | 21.9 | 19.2 | 29.0 | 33.3 | top |  |
| 5 | Sky-Shorn Bracers (278473) | 20.6 |  |  |  | 20.6 | 23.6 | 20.6 | 23.3 | 20.2 | 28.1 | 31.0 | top |  |
| 6 | Stillwind's Bindings (278502) | 17.2 |  |  |  | 17.2 | 30.4 | 17.2 | 19.8 | 17.0 | 24.8 | 28.6 | top |  |
| 7 | Beaststalker's Bindings (16681) | 17.7 |  |  | 1.7 | 19.4 | 21.9 | 19.4 | 22.0 | 19.2 | 26.9 | 30.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Bands of the Abyss (278435) | 17.4 |  |  |  | 17.4 | 20.6 | 17.4 | 20.2 | 17.6 | 26.3 | 30.2 | top |  |
| 9 | Astral Bindings (278300) | 24.3 |  |  |  | 24.3 | 24.1 | 24.3 | 27.5 | 21.6 | 28.0 | 30.2 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 16.5 |  |  |  | 16.5 | 19.8 | 16.5 | 19.3 | 16.9 | 25.6 | 29.5 | top |  |
| 11 | Magistrate's Cuffs (18726) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | 22.1 | 14.4 | 22.3 | 28.1 | top |  |
| 12 | Shadowcraft Bracers (16710) | 13.8 |  |  | 1.7 | 15.5 | 18.1 | 15.5 | 18.0 | 15.7 | 23.3 | 26.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Slashclaw Bracers (13211) | 13.8 |  |  |  | 13.8 | 25.5 | 13.8 | 15.3 | 13.1 | 16.8 | 18.5 | top, guide |  |
| 14 | Marksman Bands (18296) | 16.3 |  |  |  | 16.3 | 18.2 | 16.3 | 18.4 | 15.9 | 22.1 | 24.9 | top |  |
| 15 | Malefic Bracers (18700) | 17.0 |  |  |  | 17.0 | 17.1 | 17.0 | 19.0 | 14.9 | 20.6 | 24.5 | top |  |
| 16 | Blackmaw Bindings (287030) | 14.5 |  |  |  | 14.5 | 17.8 | 14.5 | 17.1 | 15.0 | 21.9 | 24.2 | top |  |
| 17 | Rubicund Armguards (11679) | 18.4 |  |  |  | 18.4 | 18.8 | 18.4 | 19.9 | 17.0 | 21.6 | 24.2 | top, guide |  |
| 18 | Satyrhide Armbands (270125) | 14.3 |  |  |  | 14.3 | 17.5 | 14.3 | 16.7 | 14.6 | 21.7 | 24.0 | top |  |
| 19 | Deepfury Bracers (13120) | 12.7 |  |  |  | 12.7 | 15.8 | 12.7 | 15.2 | 13.3 | 20.8 | 24.0 | top |  |
| 20 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 16.7 |  |  |  | 16.7 | 17.9 | 16.7 | 18.5 | 15.9 | 21.2 | 23.8 | top |  |
| 21 | Time-Forgotten Bindings (287041) | 14.2 |  |  |  | 14.2 | 23.7 | 14.2 | 14.5 | 12.3 | 12.9 | 13.7 | top |  |
| 22 | Masterwork Bracers of the Monkey (10265, suffix 611) | 16.5 |  |  |  | 16.5 | 17.7 | 16.5 | 18.3 | 15.7 | 21.1 | 23.7 | top |  |
| 24 | Bracers of Unending Watch (278978) | 22.5 |  |  |  | 22.5 | 22.9 | 22.5 | 23.6 | 21.0 | 22.8 | 21.3 | top |  |
| 27 | Bracers of Elsewhere (278943) | 21.1 |  |  |  | 21.1 | 22.2 | 21.1 | 23.1 | 19.4 | 21.3 | 20.5 | top |  |
| 28 | Blackmist Armguards (12966) | 13.4 |  |  |  | 13.4 | 22.8 | 13.4 | 14.2 | 11.7 | 12.1 | 13.5 | top |  |
| 30 | Vambraces of Echoing Stone (279494) | 22.2 |  |  |  | 22.2 | 22.6 | 22.2 | 22.3 | 19.9 | 21.4 | 21.0 | top |  |
| 34 | Dreamsap Wristguards (278542) | 11.7 |  |  |  | 11.7 | 22.2 | 11.7 | 12.1 | 10.5 | 11.0 | 11.5 | top |  |
| 35 | Bracers of Natural Order (278458) | 21.7 |  |  |  | 21.7 | 21.2 | 21.7 | 22.0 | 19.4 | 20.5 | 21.1 | top |  |
| 39 | Snowdrift Bindings (278321) | 21.3 |  |  |  | 21.3 | 20.7 | 21.3 | 21.5 | 18.7 | 20.1 | 20.5 | top |  |
| 41 | Tranquil Wristguards (279256) | 20.6 |  |  |  | 20.6 | 19.6 | 20.6 | 20.9 | 18.2 | 19.3 | 20.2 | top, guide |  |
| 47 | Moonwake Bands (278210) | 10.2 |  |  |  | 10.2 | 20.3 | 10.2 | 10.4 | 9.1 | 9.5 | 10.4 | top |  |
| 49 | Bands of The Five Thunders (227017) | 17.8 |  |  | 1.5 | 19.3 | 18.8 | 19.3 | 19.5 | 17.3 | 18.2 | 18.7 | top |  |
| 51 | Bindings of The Five Thunders (227001) | 16.6 |  |  | 1.5 | 18.1 | 18.7 | 18.1 | 19.4 | 16.6 | 18.0 | 17.5 | top |  |
| 55 | Stormroot Bindings (278213) | 19.0 |  |  |  | 19.0 | 18.3 | 19.0 | 19.3 | 17.0 | 17.7 | 18.0 | top |  |
| 66 | Demon Howl Wristguards (18394) | 17.5 |  |  |  | 17.5 | 15.9 | 17.5 | 17.8 | 15.2 | 16.0 | 17.3 | top |  |
| 68 | Rootsilk Cuffs (279511) | 17.5 |  |  |  | 17.5 | 16.5 | 17.5 | 17.8 | 15.3 | 16.2 | 17.1 | top |  |
| 73 | Bindings of Elements (16671) | 12.7 |  |  | 1.9 | 14.6 | 17.2 | 14.6 | 15.0 | 13.1 | 13.6 | 13.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Bracers of The Five Thunders (227009) | 14.4 |  |  | 1.5 | 16.0 | 15.2 | 16.0 | 16.4 | 14.3 | 14.9 | 15.2 | set partner |  |
| 100 | Dreadmist Bracers (16703) | 10.1 |  |  | 1.9 | 12.0 | 11.2 | 12.0 | 12.1 | 10.7 | 11.3 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Magister's Bindings (16683) | 8.2 |  |  | 1.9 | 10.1 | 10.3 | 10.1 | 11.0 | 9.3 | 10.3 | 10.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Wildheart Bracers (16714) | 7.2 |  |  | 2.7 | 9.9 | 10.2 | 9.9 | 10.0 | 9.2 | 9.7 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Bracers (16697) | 7.6 |  |  | 1.9 | 9.5 | 8.8 | 9.5 | 9.8 | 8.6 | 9.0 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (48 of 1766 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felclaw Gauntlets (278655) | 33.4 |  |  |  | 33.4 | 37.0 | 33.4 | 37.3 | 32.2 | 44.0 | 49.0 | top |  |
| 2 | Mourning Handguards (279257) | 33.5 |  |  |  | 33.5 | 36.6 | 33.5 | 37.3 | 32.1 | 43.5 | 48.8 | top, guide |  |
| 3 | Theramore Gloves (271948) | 28.0 |  |  |  | 28.0 | 32.8 | 28.0 | 32.4 | 28.3 | 42.2 | 48.7 | top |  |
| 4 | Longwatch Handguards (278205) | 29.0 |  |  |  | 29.0 | 35.8 | 29.0 | 33.5 | 29.5 | 43.8 | 47.8 | top |  |
| 5 | Quickdraw Gloves (18377) | 25.9 |  |  |  | 25.9 | 28.9 | 25.9 | 32.7 | 22.6 | 37.7 | 46.7 | top |  |
| 6 | Talons of the Iron Raven (279503) | 33.4 |  |  |  | 33.4 | 37.0 | 33.4 | 38.9 | 33.5 | 44.8 | 44.9 | top, current | yes |
| 7 | Gloves of Stolen Divinity (280209) | 28.2 |  |  |  | 28.2 | 32.9 | 28.2 | 31.7 | 28.0 | 40.2 | 44.8 | top |  |
| 8 | Legionmaster's Handgrips (278988) | 28.5 |  |  |  | 28.5 | 42.9 | 28.5 | 30.0 | 25.9 | 28.4 | 27.1 | top |  |
| 9 | Gloves of Bitter Service (278464) | 29.8 |  |  |  | 29.8 | 42.9 | 29.8 | 34.9 | 25.6 | 36.3 | 40.9 | top |  |
| 10 | Mooncrusher Handguards (278924) | 35.0 |  |  |  | 35.0 | 35.0 | 35.0 | 39.3 | 31.1 | 39.8 | 42.6 | top |  |
| 11 | Gauntlets of Deftness (22410) | 28.4 |  |  |  | 28.4 | 31.9 | 28.4 | 32.0 | 27.6 | 38.1 | 42.2 | top, guide |  |
| 12 | Songwood Grasps (278941) | 20.6 |  |  |  | 20.6 | 41.8 | 20.6 | 21.4 | 19.2 | 20.8 | 20.0 | top |  |
| 13 | Theramore Gloves (271949) | 23.6 |  |  |  | 23.6 | 27.9 | 23.6 | 27.4 | 23.9 | 35.8 | 41.3 | top |  |
| 14 | Thunderwake Handguards (278510) | 26.9 |  |  |  | 26.9 | 41.0 | 26.9 | 27.2 | 23.7 | 24.9 | 26.0 | top |  |
| 15 | Godhunter Grips (278390) | 26.0 |  |  |  | 26.0 | 34.7 | 26.0 | 29.2 | 25.6 | 35.7 | 40.6 | top |  |
| 16 | Spiritcaller Grips (280952) | 28.8 |  |  | 1.8 | 30.5 | 40.6 | 30.5 | 30.8 | 27.4 | 28.8 | 29.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Plaguebat Fur Gloves (18744) | 24.6 |  |  |  | 24.6 | 26.4 | 24.6 | 29.7 | 22.4 | 33.2 | 39.8 | top |  |
| 18 | Voone's Vice Grips (13963) | 22.2 |  |  |  | 22.2 | 39.1 | 22.2 | 24.0 | 20.5 | 25.7 | 28.3 | top, guide |  |
| 19 | Desertstalkers's Gauntlets (20713) | 27.6 |  |  |  | 27.6 | 29.8 | 27.6 | 30.5 | 26.2 | 35.0 | 39.0 | top |  |
| 20 | Spiritcaller Gloves (280958) | 27.0 |  |  | 0.6 | 27.6 | 37.0 | 27.6 | 28.1 | 24.4 | 25.5 | 26.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Spiritcaller Grips (273933) | 24.9 |  |  | 1.8 | 26.6 | 35.7 | 26.6 | 26.9 | 23.9 | 25.1 | 25.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Beaststalker's Gloves (16676) | 23.2 |  |  | 1.7 | 24.9 | 26.9 | 24.9 | 27.6 | 23.9 | 31.4 | 34.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 23.7 |  |  |  | 23.7 | 25.7 | 23.7 | 26.4 | 22.7 | 30.7 | 34.5 | top |  |
| 24 | Skyfury Gauntlets (20133) | 23.5 |  |  |  | 23.5 | 34.1 | 23.5 | 23.6 | 20.8 | 22.3 | 22.1 | top |  |
| 25 | Vaelorian's Clutches (278264) | 21.3 |  |  |  | 21.3 | 24.2 | 21.3 | 24.1 | 21.1 | 30.0 | 34.1 | top |  |
| 26 | Scalegut Clenchers (275616) | 25.6 |  |  |  | 25.6 | 25.9 | 25.6 | 27.6 | 23.6 | 29.9 | 33.3 | top, guide |  |
| 27 | Masterwork Gauntlets of Agility (10268, suffix 363) | 18.4 |  |  |  | 18.4 | 23.1 | 18.4 | 22.1 | 19.2 | 29.6 | 33.1 | top |  |
| 28 | Triumphant Gauntlets of Agility (15682, suffix 363) | 18.4 |  |  |  | 18.4 | 23.1 | 18.4 | 22.1 | 19.2 | 29.6 | 33.1 | top |  |
| 29 | Starbreaker Gauntlets (278496) | 32.1 |  |  |  | 32.1 | 32.8 | 32.1 | 32.2 | 29.0 | 31.1 | 30.6 | top |  |
| 30 | Gauntlets of The Five Thunders (227006) | 21.1 |  |  | 1.5 | 22.6 | 32.7 | 22.6 | 23.1 | 20.2 | 21.1 | 21.7 | top |  |
| 32 | Spiritcaller Gloves (276539) | 23.4 |  |  | 0.6 | 24.0 | 32.5 | 24.0 | 24.5 | 21.3 | 22.3 | 22.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 34 | Savage Gladiator Grips (11730) | 24.3 |  |  | 1.5 | 25.8 | 26.7 | 25.8 | 27.6 | 24.0 | 29.4 | 32.0 | top |  |
| 36 | Theramore Handguards (271950) | 30.8 |  |  |  | 30.8 | 29.9 | 30.8 | 31.3 | 27.2 | 28.5 | 29.0 | top |  |
| 40 | Shadowcraft Gloves (16712) | 18.1 |  |  | 1.7 | 19.8 | 21.9 | 19.8 | 22.3 | 19.6 | 26.9 | 30.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Soulwake Gauntlets (278438) | 29.0 |  |  |  | 29.0 | 27.7 | 29.0 | 29.5 | 25.5 | 27.4 | 27.9 | top |  |
| 50 | Spiritcaller Gauntlets (280949) | 28.0 |  |  | 0.3 | 28.3 | 27.0 | 28.3 | 28.7 | 24.9 | 26.3 | 26.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 64 | Gemcutter's Grips (278918) | 26.0 |  |  |  | 26.0 | 25.7 | 26.0 | 26.1 | 22.9 | 24.8 | 25.4 | top |  |
| 68 | Gauntlets of Elements (16672) | 14.5 |  |  | 1.9 | 16.3 | 25.8 | 16.3 | 17.0 | 14.8 | 15.3 | 15.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Fists of The Five Thunders (227022) | 23.7 |  |  | 1.5 | 25.3 | 25.4 | 25.3 | 25.4 | 22.7 | 24.4 | 24.1 | set partner |  |
| 78 | Spiritcaller Gauntlets (273937) | 24.3 |  |  | 0.3 | 24.6 | 23.4 | 24.6 | 24.9 | 21.6 | 22.8 | 23.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 84 | Bloodmail Gauntlets (14615) | 22.6 |  |  | 1.8 | 24.4 | 24.4 | 24.4 | 24.6 | 21.9 | 23.6 | 23.3 | set partner |  |
| 98 | Dreadmist Wraps (16705) | 11.3 |  |  | 1.9 | 13.2 | 22.7 | 13.2 | 13.6 | 11.6 | 12.3 | 13.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Grasp of The Five Thunders (227014) | 18.7 |  |  | 1.5 | 20.2 | 19.2 | 20.2 | 20.9 | 18.1 | 18.8 | 19.1 | set partner |  |
| 113 | Stormshroud Gloves (21278) | 8.1 |  |  | 0.0 | 8.1 | 19.6 | 8.1 | 8.1 | 7.3 | 8.2 | 7.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 133 | Cadaverous Gloves (14640) | 14.7 |  |  | 0.4 | 15.1 | 14.6 | 15.1 | 15.2 | 13.5 | 14.0 | 14.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 144 | Magister's Gloves (16684) | 10.5 |  |  | 1.9 | 12.4 | 11.7 | 12.4 | 12.7 | 11.2 | 11.8 | 12.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Gloves (16692) | 9.5 |  |  | 1.9 | 11.3 | 10.5 | 11.3 | 11.7 | 10.2 | 10.7 | 11.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Wildheart Gloves (16717) | 6.7 |  |  | 2.7 | 9.4 | 9.3 | 9.4 | 10.0 | 8.8 | 9.0 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (45 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 38.7 |  |  |  | 38.7 | 45.3 | 38.7 | 48.6 | 34.5 | 60.4 | 74.3 | top, current | yes |
| 2 | Darklash Girdle (278951) | 35.7 |  |  |  | 35.7 | 39.9 | 35.7 | 39.5 | 34.3 | 46.9 | 51.4 | top |  |
| 3 | Blackmaw Chain Belt (280067) | 27.6 |  |  |  | 27.6 | 31.6 | 27.6 | 34.6 | 27.4 | 42.4 | 51.0 | top, guide |  |
| 4 | Belt of Endless Marches (278256) | 29.9 |  |  |  | 29.9 | 35.2 | 29.9 | 34.7 | 30.0 | 43.9 | 49.3 | top |  |
| 5 | Lover's Guile (278965) | 25.8 |  |  |  | 25.8 | 42.4 | 25.8 | 29.3 | 25.5 | 36.6 | 42.1 | top |  |
| 6 | Veilpiercer Girdle (280070) | 24.0 |  |  |  | 24.0 | 26.0 | 24.0 | 29.9 | 19.8 | 33.6 | 42.0 | top |  |
| 7 | Vosh'gajin's Strand (13962) | 21.1 |  |  |  | 21.1 | 23.5 | 21.1 | 28.0 | 18.0 | 31.6 | 39.6 | top |  |
| 8 | Moonsplitter Cord (278308) | 21.2 |  |  |  | 21.2 | 38.4 | 21.2 | 25.0 | 22.1 | 34.9 | 38.7 | top |  |
| 9 | Warbelt of the Wildlord (279497) | 30.3 |  |  |  | 30.3 | 38.2 | 30.3 | 30.7 | 27.1 | 28.6 | 29.6 | top |  |
| 10 | Waistband of Ala'ro (278320) | 27.5 |  |  |  | 27.5 | 37.2 | 27.5 | 27.8 | 24.2 | 25.5 | 26.7 | top |  |
| 11 | Belt of the Trickster (22325) | 19.2 |  |  |  | 19.2 | 23.3 | 19.2 | 22.8 | 19.8 | 30.9 | 35.9 | top |  |
| 12 | Sash of the Grand Hunt (22207) | 24.5 |  |  |  | 24.5 | 26.5 | 24.5 | 27.2 | 23.4 | 31.5 | 35.3 | top |  |
| 13 | Scalegut Belt (275617) | 24.9 |  |  |  | 24.9 | 26.1 | 24.9 | 27.4 | 23.5 | 31.1 | 34.9 | top, guide |  |
| 14 | Bloodmail Belt (14614) | 24.2 |  |  | 1.8 | 26.0 | 28.0 | 26.0 | 28.2 | 24.8 | 31.6 | 34.5 | top |  |
| 15 | Nagmara's Whipping Belt (11866) | 22.2 |  |  |  | 22.2 | 22.5 | 22.2 | 26.6 | 17.1 | 27.3 | 34.1 | top |  |
| 16 | Marksman's Girdle (22232) | 18.1 |  |  |  | 18.1 | 33.7 | 18.1 | 21.8 | 18.9 | 29.2 | 32.8 | top |  |
| 17 | Warpwood Binding (18393) | 24.2 |  |  |  | 24.2 | 26.8 | 24.2 | 26.4 | 23.0 | 30.8 | 33.0 | top, guide |  |
| 18 | Dinosaur Hide Belt (287040) | 24.3 |  |  |  | 24.3 | 25.1 | 24.3 | 26.5 | 22.7 | 29.3 | 33.0 | top |  |
| 19 | Girdle of The Five Thunders (227018) | 20.7 |  |  | 1.5 | 22.3 | 32.6 | 22.3 | 22.6 | 20.0 | 20.9 | 21.4 | top |  |
| 20 | Wildkeeper's Cord (278204) | 17.0 |  |  |  | 17.0 | 32.6 | 17.0 | 17.4 | 15.1 | 15.8 | 16.9 | top |  |
| 21 | Foresight Girdle of the Monkey (13387, suffix 621) | 22.5 |  |  |  | 22.5 | 24.3 | 22.5 | 25.0 | 21.5 | 29.0 | 32.5 | top |  |
| 22 | Masterwork Girdle of the Monkey (10269, suffix 621) | 21.8 |  |  |  | 21.8 | 23.6 | 21.8 | 24.4 | 20.9 | 28.4 | 31.9 | top |  |
| 23 | Mercurial Girdle of the Monkey (10154, suffix 621) | 21.7 |  |  |  | 21.7 | 23.5 | 21.7 | 24.2 | 20.8 | 28.2 | 31.8 | top |  |
| 24 | Frostbite Girdle (14502) | 20.1 |  |  |  | 20.1 | 22.1 | 20.1 | 22.7 | 19.5 | 27.5 | 31.7 | top |  |
| 25 | Stormpike Mail Girdle (19092) | 23.1 |  |  |  | 23.1 | 24.7 | 23.1 | 25.3 | 21.8 | 28.5 | 31.5 | top, guide |  |
| 29 | Starcaller Cord (279489) | 28.8 |  |  |  | 28.8 | 28.9 | 28.8 | 30.1 | 25.9 | 27.8 | 28.0 | top |  |
| 31 | Shadowcraft Belt (16713) | 17.6 |  |  | 1.7 | 19.2 | 21.4 | 19.2 | 21.8 | 19.1 | 26.4 | 30.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Girdle of Soothing Winds (278295) | 29.3 |  |  |  | 29.3 | 28.8 | 29.3 | 29.5 | 25.9 | 27.9 | 28.2 | top |  |
| 40 | Beaststalker's Belt (16680) | 19.3 |  |  | 1.7 | 20.9 | 22.7 | 20.9 | 23.0 | 20.2 | 25.6 | 27.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Belt of Faded Steps (278416) | 27.3 |  |  |  | 27.3 | 27.0 | 27.3 | 27.5 | 24.2 | 26.3 | 26.4 | top |  |
| 50 | Webwoven Sash (278659) | 16.9 |  |  |  | 16.9 | 26.8 | 16.9 | 17.0 | 14.8 | 15.8 | 17.3 | top |  |
| 51 | Grovemender's Cinch (278392) | 26.6 |  |  |  | 26.6 | 26.6 | 26.6 | 26.8 | 23.6 | 25.5 | 25.2 | top |  |
| 63 | Cord of The Five Thunders (227008) | 22.8 |  |  | 1.5 | 24.3 | 24.3 | 24.3 | 24.5 | 21.7 | 23.4 | 23.2 | top |  |
| 69 | Winterhide Cinch (278616) | 23.4 |  |  |  | 23.4 | 23.5 | 23.4 | 23.6 | 22.6 | 23.7 | 21.0 | top |  |
| 73 | Sash of The Five Thunders (227010) | 21.2 |  |  | 1.5 | 22.7 | 21.9 | 22.7 | 23.2 | 20.2 | 21.4 | 21.7 | set partner |  |
| 78 | Highlander's Mail Girdle (20044) | 21.2 |  |  | 1.4 | 22.6 | 22.3 | 22.6 | 22.8 | 20.0 | 21.7 | 21.5 | set partner |  |
| 79 | Highlander's Chain Girdle (20043) | 20.9 |  |  | 1.7 | 22.6 | 22.5 | 22.6 | 22.7 | 20.3 | 21.7 | 21.5 | set partner |  |
| 81 | Cadaverous Belt (14636) | 16.5 |  |  | 0.4 | 16.9 | 16.8 | 16.9 | 19.0 | 15.5 | 19.1 | 22.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 89 | Cord of Elements (16673) | 17.4 |  |  | 1.9 | 19.2 | 19.6 | 19.2 | 20.4 | 17.6 | 18.9 | 18.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Highlander's Leather Girdle (20045) | 17.1 |  |  | 1.7 | 18.7 | 19.0 | 18.7 | 18.8 | 17.0 | 18.2 | 17.8 | set partner |  |
| 97 | Highlander's Lizardhide Girdle (20046) | 17.4 |  |  | 1.4 | 18.7 | 18.8 | 18.7 | 18.9 | 16.7 | 18.2 | 17.8 | set partner |  |
| 114 | Wildheart Belt (16716) | 12.9 |  |  | 2.7 | 15.6 | 14.8 | 15.6 | 16.0 | 14.0 | 14.8 | 15.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Dreadmist Belt (16702) | 12.3 |  |  | 1.9 | 14.1 | 13.7 | 14.1 | 14.7 | 12.8 | 13.7 | 14.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Belt (16685) | 10.9 |  |  | 1.9 | 12.8 | 13.0 | 12.8 | 13.2 | 11.6 | 12.6 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Devout Belt (16696) | 8.6 |  |  | 1.9 | 10.4 | 10.2 | 10.4 | 10.7 | 9.5 | 10.0 | 10.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (48 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 43.4 |  |  |  | 43.4 | 61.2 | 43.4 | 49.3 | 42.9 | 61.5 | 68.3 | top |  |
| 2 | Greatbear Legguards (278958) | 45.3 |  |  |  | 45.3 | 48.3 | 45.3 | 52.7 | 41.2 | 59.1 | 66.9 | top |  |
| 3 | Legguards of the Chromatic Defier (12903) | 42.4 |  |  |  | 42.4 | 47.7 | 42.4 | 48.2 | 41.5 | 57.6 | 64.7 | top, guide |  |
| 4 | Sentinel's Leather Pants (22749) | 41.5 |  |  |  | 41.5 | 45.7 | 41.5 | 46.2 | 39.9 | 55.6 | 62.6 | top |  |
| 5 | Prestor's Stride (278553) | 42.4 |  |  |  | 42.4 | 57.2 | 42.4 | 47.1 | 40.6 | 54.5 | 60.6 | top |  |
| 6 | Warstrife Leggings (11821) | 34.6 |  |  |  | 34.6 | 36.8 | 34.6 | 43.4 | 30.4 | 48.3 | 60.5 | top |  |
| 7 | Leggings of Borrowed Flesh (278436) | 37.9 |  |  |  | 37.9 | 45.9 | 37.9 | 43.4 | 38.0 | 55.1 | 59.6 | top |  |
| 8 | Dusksong Dungarees (278294) | 42.1 |  |  |  | 42.1 | 46.5 | 42.1 | 48.3 | 43.1 | 56.5 | 59.6 | top, current |  |
| 9 | Nightsaber Leggings (279488) | 37.2 |  |  |  | 37.2 | 51.5 | 37.2 | 42.0 | 36.0 | 50.8 | 58.9 | top |  |
| 10 | Leggings of Forgotten Duty (278248) | 40.7 |  |  |  | 40.7 | 41.5 | 40.7 | 47.7 | 33.4 | 49.0 | 58.0 | top |  |
| 11 | Leggings of Freedom and Sorrow (270115) | 31.3 |  |  |  | 31.3 | 34.5 | 31.3 | 37.9 | 27.4 | 44.4 | 54.1 | top |  |
| 12 | Beaststalker's Pants (16678) | 31.5 |  |  | 1.7 | 33.1 | 38.4 | 33.1 | 38.0 | 33.1 | 46.5 | 51.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Cured Staghide Leggings (276339) | 28.1 |  |  |  | 28.1 | 31.5 | 28.1 | 34.8 | 24.2 | 41.0 | 50.5 | top |  |
| 14 | Tristam Legguards (12964) | 34.0 |  |  |  | 34.0 | 34.6 | 34.0 | 40.5 | 31.4 | 41.6 | 49.3 | top, guide |  |
| 15 | Savage Gladiator Leggings (11728) | 33.9 |  |  | 1.5 | 35.5 | 37.8 | 35.5 | 38.8 | 33.8 | 43.7 | 48.3 | top |  |
| 16 | Spearfisher's Waders (287031) | 27.6 |  |  |  | 27.6 | 32.8 | 27.6 | 34.2 | 27.6 | 41.6 | 47.9 | top |  |
| 17 | Plaguehound Leggings (18736) | 25.2 |  |  |  | 25.2 | 42.0 | 25.2 | 30.1 | 26.1 | 41.2 | 47.6 | top |  |
| 18 | Leggings of Destruction (18524) | 38.1 |  |  |  | 38.1 | 39.8 | 38.1 | 40.7 | 35.2 | 44.1 | 47.5 | top, guide |  |
| 19 | Overgrowth Leggings (279516) | 38.0 |  |  |  | 38.0 | 47.4 | 38.0 | 38.6 | 33.6 | 35.3 | 36.7 | top |  |
| 20 | Kaldorei Resistance Leggings (278511) | 39.9 |  |  |  | 39.9 | 40.6 | 39.9 | 42.0 | 36.6 | 43.2 | 46.4 | top |  |
| 21 | Shadowcraft Pants (16709) | 25.7 |  |  | 1.7 | 27.3 | 31.3 | 27.3 | 31.8 | 27.5 | 40.2 | 46.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Masterwork Legplates of Agility (10273, suffix 371) | 25.8 |  |  |  | 25.8 | 32.4 | 25.8 | 30.9 | 26.9 | 41.2 | 46.1 | top |  |
| 23 | Sentinel's Lizardhide Pants (22750) | 38.3 |  |  |  | 38.3 | 39.2 | 38.3 | 40.4 | 35.4 | 42.0 | 45.5 | top |  |
| 26 | Spiritcaller Leggings (280954) | 42.5 |  |  | 1.8 | 44.2 | 43.4 | 44.2 | 44.5 | 39.5 | 42.2 | 42.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 28 | Leggings of the White Summit (278319) | 31.2 |  |  |  | 31.2 | 43.6 | 31.2 | 31.3 | 27.4 | 29.7 | 31.4 | top |  |
| 29 | Bloodmail Legguards (14612) | 33.6 |  |  | 1.8 | 35.4 | 37.0 | 35.4 | 37.8 | 33.1 | 40.3 | 43.4 | set partner |  |
| 31 | Dreadspun Legwraps (278934) | 27.1 |  |  |  | 27.1 | 42.3 | 27.1 | 28.3 | 24.2 | 25.7 | 27.3 | top |  |
| 32 | Spiritcaller Kilt (280960) | 40.9 |  |  | 0.6 | 41.5 | 39.9 | 41.5 | 41.9 | 36.8 | 38.5 | 39.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 37 | Spiritcaller Pants (280947) | 40.4 |  |  | 0.3 | 40.7 | 38.9 | 40.7 | 41.4 | 35.8 | 38.3 | 38.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 38 | Leggings of Ancient Council (278443) | 40.7 |  |  |  | 40.7 | 40.6 | 40.7 | 41.0 | 36.3 | 38.9 | 38.7 | top |  |
| 41 | Wildweave Pants (278389) | 23.6 |  |  |  | 23.6 | 40.1 | 23.6 | 23.6 | 20.8 | 22.1 | 23.8 | top |  |
| 43 | Kilt of The Five Thunders (227005) | 28.3 |  |  | 1.5 | 29.8 | 39.9 | 29.8 | 30.5 | 26.7 | 27.7 | 28.1 | top |  |
| 50 | Spiritcaller Leggings (273932) | 37.0 |  |  | 1.8 | 38.8 | 38.0 | 38.8 | 39.0 | 34.6 | 37.0 | 37.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 53 | Legguards of Bitter Cold (278611) | 37.2 |  |  |  | 37.2 | 36.7 | 37.2 | 37.6 | 33.1 | 35.6 | 35.7 | top |  |
| 54 | Kilt of Eternal Devotion (278967) | 36.9 |  |  |  | 36.9 | 36.3 | 36.9 | 37.5 | 32.7 | 34.9 | 34.8 | top |  |
| 62 | Spiritcaller Kilt (276538) | 34.9 |  |  | 0.6 | 35.5 | 34.2 | 35.5 | 35.9 | 31.5 | 33.0 | 33.9 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 67 | Spiritcaller Pants (273936) | 34.8 |  |  | 0.3 | 35.1 | 33.6 | 35.1 | 35.7 | 30.9 | 33.1 | 33.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 74 | Legplates of The Five Thunders (227020) | 32.8 |  |  | 1.5 | 34.3 | 33.5 | 34.3 | 34.8 | 30.7 | 32.3 | 33.0 | set partner |  |
| 98 | Defias Enforcer's Legguards (276746) | 15.0 |  |  |  | 15.0 | 30.4 | 15.0 | 18.3 | 16.0 | 25.7 | 29.3 | unvalued: set not in the sim |  |
| 99 | Leggings of The Five Thunders (227012) | 27.8 |  |  | 1.5 | 29.3 | 27.9 | 29.3 | 30.2 | 26.1 | 27.2 | 27.7 | set partner |  |
| 105 | Cadaverous Leggings (14638) | 23.3 |  |  | 0.4 | 23.6 | 23.1 | 23.6 | 25.9 | 21.4 | 25.3 | 29.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 110 | Kilt of Elements (16668) | 23.6 |  |  | 1.9 | 25.5 | 25.6 | 25.5 | 27.0 | 23.2 | 24.5 | 23.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Stormshroud Pants (15057) | 17.0 |  |  | 0.0 | 17.1 | 19.6 | 17.1 | 21.0 | 16.2 | 24.0 | 26.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Magister's Leggings (16687) | 14.0 |  |  | 1.9 | 15.9 | 24.6 | 15.9 | 16.4 | 14.2 | 14.9 | 16.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Wildheart Kilt (16719) | 20.5 |  |  | 2.7 | 23.2 | 22.2 | 23.2 | 23.7 | 20.9 | 22.0 | 23.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Leggings (16699) | 16.4 |  |  | 1.9 | 18.3 | 16.9 | 18.3 | 18.8 | 16.3 | 17.2 | 18.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | The Postmaster's Trousers (13389) | 16.0 |  |  | 1.3 | 17.3 | 16.4 | 17.3 | 17.7 | 15.5 | 16.4 | 17.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Devout Skirt (16694) | 14.2 |  |  | 1.9 | 16.1 | 14.9 | 16.1 | 16.6 | 14.4 | 15.1 | 16.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 1676 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 25.7 |  |  |  | 25.7 | 29.2 | 25.7 | 33.4 | 24.3 | 40.5 | 50.6 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 33.2 |  |  |  | 33.2 | 50.4 | 33.2 | 37.2 | 32.2 | 43.9 | 48.5 | top |  |
| 3 | Pulsewalker Boots (278919) | 33.4 |  |  |  | 33.4 | 38.1 | 33.4 | 37.4 | 32.6 | 45.7 | 50.2 | top, current |  |
| 4 | Stillwater Striders (278930) | 30.3 |  |  |  | 30.3 | 35.1 | 30.3 | 34.5 | 30.0 | 44.2 | 49.9 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 26.9 |  |  |  | 26.9 | 32.5 | 26.9 | 31.9 | 27.6 | 42.8 | 49.5 | top |  |
| 6 | Foreststalker Treads (278480) | 29.8 |  |  |  | 29.8 | 33.2 | 29.8 | 33.2 | 28.8 | 40.7 | 45.7 | top |  |
| 7 | Ashleaf Treads (278409) | 31.9 |  |  |  | 31.9 | 44.2 | 31.9 | 35.9 | 25.9 | 35.6 | 42.9 | top |  |
| 8 | Drudge Boots (21532) | 29.7 |  |  |  | 29.7 | 31.3 | 29.7 | 32.5 | 28.3 | 37.7 | 42.2 | top |  |
| 9 | Beaststalker's Boots (16675) | 25.5 |  |  | 1.7 | 27.1 | 31.0 | 27.1 | 30.9 | 26.9 | 37.7 | 42.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Summitrider Footpads (278274) | 21.7 |  |  |  | 21.7 | 41.0 | 21.7 | 22.1 | 19.0 | 20.1 | 21.6 | top |  |
| 11 | Highlander's Chain Greaves (20050) | 28.4 |  |  | 1.7 | 30.1 | 31.9 | 30.1 | 32.9 | 28.5 | 36.8 | 40.6 | top, guide |  |
| 12 | Highlander's Mail Greaves (20051) | 28.4 |  |  | 1.4 | 29.8 | 31.6 | 29.8 | 32.6 | 28.2 | 36.4 | 40.3 | top |  |
| 13 | Timmy's Galoshes (13402) | 26.7 |  |  |  | 26.7 | 29.8 | 26.7 | 30.0 | 25.9 | 35.4 | 39.4 | top, guide |  |
| 14 | Boots of Ferocity (22472) | 24.6 |  |  |  | 24.6 | 26.7 | 24.6 | 29.1 | 21.4 | 32.8 | 39.4 | top |  |
| 15 | Wind Dancer Boots (13260) | 20.3 |  |  |  | 20.3 | 24.1 | 20.3 | 26.9 | 20.6 | 32.7 | 38.9 | top |  |
| 16 | Savage Gladiator Greaves (11731) | 25.9 |  |  | 1.5 | 27.4 | 29.6 | 27.4 | 30.1 | 26.3 | 34.4 | 38.0 | top, guide |  |
| 17 | Mongoose Boots (18506) | 20.6 |  |  |  | 20.6 | 24.9 | 20.6 | 24.5 | 21.2 | 32.8 | 37.9 | top |  |
| 18 | Swiftdart Battleboots (13284) | 25.9 |  |  |  | 25.9 | 28.8 | 25.9 | 29.0 | 25.0 | 34.1 | 37.9 | top, guide |  |
| 19 | Bloodmail Boots (14616) | 23.4 |  |  | 1.8 | 25.2 | 37.3 | 25.2 | 26.9 | 23.6 | 28.4 | 30.3 | top |  |
| 20 | Shadowcraft Boots (16711) | 19.5 |  |  | 1.7 | 21.2 | 28.3 | 21.2 | 24.7 | 21.6 | 32.2 | 37.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Fleetfoot Greaves (11627) | 22.4 |  |  |  | 22.4 | 26.2 | 22.4 | 25.8 | 22.3 | 32.1 | 35.8 | top |  |
| 22 | Windreaver Greaves (13967) | 20.3 |  |  |  | 20.3 | 35.8 | 20.3 | 23.9 | 20.8 | 30.7 | 34.0 | top |  |
| 23 | Swiftwalker Boots (12553) | 19.8 |  |  |  | 19.8 | 23.9 | 19.8 | 23.3 | 20.3 | 31.0 | 35.6 | top |  |
| 25 | Octoclaw Chain Boots (280017) | 27.7 |  |  |  | 27.7 | 28.7 | 27.7 | 29.9 | 25.6 | 32.1 | 35.2 | top |  |
| 26 | Highlander's Leather Boots (20052) | 23.7 |  |  | 1.7 | 25.4 | 26.7 | 25.4 | 27.6 | 24.1 | 30.7 | 34.2 | set partner |  |
| 32 | Spiritcaller Treads (280953) | 31.0 |  |  | 1.8 | 32.8 | 32.9 | 32.8 | 32.9 | 29.6 | 31.6 | 31.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 35 | Grovewalker Treads (278211) | 16.6 |  |  |  | 16.6 | 32.3 | 16.6 | 19.9 | 17.6 | 27.6 | 31.1 | top |  |
| 41 | Spiritcaller Boots (280959) | 30.3 |  |  | 0.6 | 30.9 | 29.9 | 30.9 | 31.2 | 27.5 | 28.7 | 29.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 44 | Highlander's Lizardhide Boots (20053) | 23.4 |  |  | 1.4 | 24.8 | 25.2 | 24.8 | 26.3 | 22.9 | 27.7 | 30.4 | set partner |  |
| 49 | Spiritcaller Treads (273935) | 27.3 |  |  | 1.8 | 29.1 | 29.2 | 29.1 | 29.2 | 26.3 | 28.1 | 27.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 53 | Flickerstep Treads (278937) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | 29.0 | 25.4 | 26.8 | 27.3 | top |  |
| 54 | Spiritcaller Greaves (280945) | 27.8 |  |  | 0.3 | 28.2 | 26.6 | 28.2 | 28.8 | 24.9 | 26.0 | 26.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 64 | Snowrunners (278656) | 27.6 |  |  |  | 27.6 | 26.6 | 27.6 | 28.0 | 24.4 | 25.6 | 26.4 | top |  |
| 67 | Treads of The Five Thunders (227023) | 25.5 |  |  | 1.5 | 27.0 | 26.4 | 27.0 | 27.6 | 24.3 | 25.4 | 25.9 | top |  |
| 70 | Spiritcaller Boots (276541) | 26.4 |  |  | 0.6 | 27.0 | 26.1 | 27.0 | 27.3 | 24.1 | 25.1 | 25.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 75 | Slippers of The Five Thunders (227007) | 24.9 |  |  | 1.5 | 26.4 | 25.7 | 26.4 | 27.0 | 23.7 | 24.7 | 25.1 | set partner |  |
| 86 | Spiritcaller Greaves (273939) | 24.1 |  |  | 0.3 | 24.5 | 23.1 | 24.5 | 25.0 | 21.6 | 22.6 | 23.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 92 | Boots of Elements (16670) | 16.7 |  |  | 1.9 | 18.6 | 20.6 | 18.6 | 20.6 | 18.3 | 22.8 | 23.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Greaves of The Five Thunders (227015) | 21.3 |  |  | 1.5 | 22.8 | 21.6 | 22.8 | 23.7 | 20.4 | 21.2 | 21.5 | set partner |  |
| 112 | Cadaverous Walkers (14641) | 20.3 |  |  | 0.4 | 20.7 | 18.9 | 20.7 | 20.9 | 18.0 | 19.0 | 20.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | Dreadmist Sandals (16704) | 15.1 |  |  | 1.9 | 17.0 | 15.4 | 17.0 | 17.2 | 15.0 | 15.8 | 17.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | The Postmaster's Treads (13391) | 14.9 |  |  | 1.3 | 16.2 | 15.1 | 16.2 | 16.4 | 14.3 | 15.2 | 16.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 146 | Defias Enforcer's Prowlers (287021) | 16.1 |  |  |  | 16.1 | 14.7 | 16.1 | 16.2 | 14.0 | 14.8 | 16.1 | unvalued: set not in the sim |  |
| 147 | Wildheart Boots (16715) | 13.0 |  |  | 2.7 | 15.6 | 14.6 | 15.6 | 16.2 | 14.1 | 14.7 | 15.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Magister's Boots (16682) | 10.6 |  |  | 1.9 | 12.4 | 11.9 | 12.4 | 12.8 | 11.3 | 11.8 | 12.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Devout Sandals (16691) | 10.1 |  |  | 1.9 | 12.0 | 11.0 | 12.0 | 12.4 | 10.7 | 11.3 | 12.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Stormcloth Boots (10039) | 11.8 |  |  |  | 11.8 | 11.5 | 11.8 | 11.8 | 10.6 | 11.1 | 12.0 | unvalued: set not in the sim |  |

## finger (47 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 11.8 |  |  |  | 11.8 | 15.7 | 11.8 | 19.0 | 11.5 | 25.7 | 34.4 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 13.7 |  |  |  | 13.7 | 15.4 | 13.7 | 17.0 | 12.1 | 21.0 | 26.4 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 609) | 13.6 |  |  |  | 13.6 | 15.6 | 13.6 | 17.1 | 12.1 | 21.5 | 27.0 | top |  |
| 2 | Nordrassil's Ward (279518) | 23.1 |  |  |  | 23.1 | 22.8 | 23.1 | 27.0 | 18.1 | 27.4 | 34.0 | top |  |
| 3 | The Uncertain Circle (278945) | 18.4 |  |  |  | 18.4 | 22.1 | 18.4 | 21.7 | 20.6 | 30.0 | 32.0 | top, current |  |
| 4 | Gloomrunner's Ring (278426) | 13.3 |  |  |  | 13.3 | 31.4 | 13.3 | 15.4 | 13.2 | 20.0 | 23.9 | top |  |
| 5 | Basaltus' Seal (278269) | 17.1 |  |  |  | 17.1 | 16.1 | 17.1 | 20.9 | 13.2 | 25.3 | 30.5 | top |  |
| 6 | Warden's Signet of Vigilance (275984) | 21.6 |  |  |  | 21.6 | 21.5 | 21.6 | 25.6 | 18.7 | 27.0 | 30.5 | top, current |  |
| 7 | Band of Fallen Ambition (280212) | 9.1 |  |  |  | 9.1 | 30.2 | 9.1 | 11.2 | 10.2 | 17.3 | 20.0 | top |  |
| 8 | Watcher's Signet of Vigilance (275980) | 19.9 |  |  |  | 19.9 | 20.1 | 19.9 | 23.9 | 17.2 | 25.4 | 28.6 | top, guide |  |
| 9 | Ring of Awareness (272409) | 16.0 |  |  |  | 16.0 | 16.8 | 16.0 | 20.3 | 11.8 | 21.7 | 28.4 | top |  |
| 10 | Prismatic Band of Eluding (12017, suffix 1772) | 8.3 |  |  |  | 8.3 | 11.8 | 8.3 | 13.8 | 9.5 | 20.0 | 26.4 | top |  |
| 11 | Jungle Ring of Eluding (12016, suffix 1770) | 7.9 |  |  |  | 7.9 | 11.1 | 7.9 | 13.2 | 9.0 | 19.0 | 25.2 | top |  |
| 12 | Tracker's Signet of Vigilance (275975) | 17.7 |  |  |  | 17.7 | 18.0 | 17.7 | 21.3 | 15.7 | 22.7 | 25.0 | top, guide |  |
| 13 | Band of the Steadfast Hero (22331) | 15.0 |  |  |  | 15.0 | 15.2 | 15.0 | 18.3 | 11.3 | 19.2 | 24.9 | top |  |
| 14 | Signet of Darkhallow (278981) | 11.0 |  |  |  | 11.0 | 24.8 | 11.0 | 12.0 | 10.1 | 11.4 | 11.6 | top |  |
| 15 | Cutthroat's Signet (272408) | 10.9 |  |  |  | 10.9 | 24.2 | 10.9 | 13.1 | 11.3 | 18.4 | 22.0 | top, guide |  |
| 16 | Dark Iron Ring of Eluding (11945, suffix 1766) | 7.5 |  |  |  | 7.5 | 10.4 | 7.5 | 12.6 | 8.5 | 18.0 | 24.0 | top |  |
| 17 | Arctic Ring of Eluding (12014, suffix 1766) | 7.5 |  |  |  | 7.5 | 10.4 | 7.5 | 12.6 | 8.5 | 18.0 | 24.0 | top |  |
| 18 | Swamp Ring of Eluding (12015, suffix 1766) | 7.5 |  |  |  | 7.5 | 10.4 | 7.5 | 12.6 | 8.5 | 18.0 | 24.0 | top |  |
| 19 | Innervating Band (18701) | 11.9 |  |  |  | 11.9 | 14.4 | 11.9 | 14.3 | 12.3 | 19.9 | 23.9 | top |  |
| 20 | Ezra's Seal of Authenticity (276396) | 13.6 |  |  |  | 13.6 | 13.9 | 13.6 | 17.1 | 11.6 | 18.4 | 23.8 | top |  |
| 21 | Purified Loop (278927) | 14.8 |  |  |  | 14.8 | 14.7 | 14.8 | 17.7 | 11.3 | 18.2 | 23.4 | top |  |
| 22 | Nighthunt Signet (278547) | 15.2 |  |  |  | 15.2 | 17.0 | 15.2 | 16.6 | 14.9 | 19.9 | 22.8 | top |  |
| 23 | Ring of Demonic Potency (18315) | 12.6 |  |  |  | 12.6 | 12.8 | 12.6 | 16.0 | 9.1 | 16.9 | 22.3 | top |  |
| 31 | Warden's Signet of Ferocity (275981) | 11.5 |  |  |  | 11.5 | 21.4 | 11.5 | 11.5 | 10.1 | 10.7 | 12.3 | top |  |
| 32 | Myrmidon's Signet (2246) | 14.9 |  |  |  | 14.9 | 15.0 | 14.9 | 16.0 | 13.9 | 18.1 | 21.2 | top, guide |  |
| 33 | Band of the Bound Wyrm (278395) | 7.2 |  |  |  | 7.2 | 21.0 | 7.2 | 7.1 | 6.4 | 6.8 | 7.6 | top |  |
| 34 | Don Julio's Band (19325) | 10.3 |  |  |  | 10.3 | 21.0 | 10.3 | 10.1 | 9.0 | 10.2 | 10.6 | top |  |
| 35 | Protector's Band (19514) | 11.7 |  |  |  | 11.7 | 13.6 | 11.7 | 13.4 | 11.8 | 17.6 | 20.6 | top |  |
| 43 | Initiate's Signet of Vigilance (275971) | 14.4 |  |  |  | 14.4 | 14.9 | 14.4 | 17.5 | 13.1 | 18.9 | 20.2 | top |  |
| 44 | Naglering (11669) | 13.3 | 0.3 |  |  | 13.6 | 13.4 | 13.6 | 16.1 | 10.5 | 16.2 | 20.2 | top |  |
| 45 | Ring of Root and Star (278506) | 16.9 |  |  |  | 16.9 | 16.8 | 16.9 | 19.0 | 16.0 | 19.9 | 20.1 | top |  |
| 46 | Watcher's Signet of Ferocity (275976) | 10.0 |  |  |  | 10.0 | 19.9 | 10.0 | 9.9 | 8.7 | 9.2 | 10.6 | top |  |
| 47 | Ring of Last Light (278311) | 11.3 |  |  |  | 11.3 | 19.9 | 11.3 | 11.1 | 10.0 | 11.4 | 11.7 | top |  |
| 49 | Ring of Binding (18813) | 12.2 |  |  |  | 12.2 | 12.8 | 12.2 | 15.8 | 10.2 | 15.9 | 18.6 | top |  |
| 50 | Tracker's Signet of Ferocity (275972) | 8.3 |  |  |  | 8.3 | 18.4 | 8.3 | 8.3 | 7.3 | 7.7 | 8.9 | top |  |
| 52 | Tarnished Elven Ring (18500) | 5.2 |  |  |  | 5.2 | 18.3 | 5.2 | 6.7 | 5.6 | 10.7 | 13.5 | top |  |
| 53 | Initiate's Signet of Ferocity (275968) | 7.4 |  |  |  | 7.4 | 17.6 | 7.4 | 7.4 | 6.4 | 6.9 | 7.9 | top |  |
| 54 | Rune Band of Wizardry (22339) | 6.8 |  |  |  | 6.8 | 17.3 | 6.8 | 6.7 | 5.8 | 6.2 | 7.6 | top |  |
| 55 | Venomvessel Ring (280015) | 6.3 |  |  |  | 6.3 | 17.1 | 6.3 | 6.5 | 5.3 | 5.7 | 6.9 | top |  |
| 57 | Band of Flesh (13373) | 13.4 |  |  |  | 13.4 | 12.6 | 13.4 | 13.9 | 11.9 | 14.1 | 16.3 | top |  |
| 63 | Warden's Signet of Brilliance (275982) | 14.0 |  |  |  | 14.0 | 13.7 | 14.0 | 13.7 | 12.4 | 13.7 | 14.4 | top |  |
| 66 | Ring of Feral Hunger (279512) | 13.3 |  |  |  | 13.3 | 12.9 | 13.3 | 13.2 | 11.9 | 12.8 | 14.0 | top |  |
| 67 | Band of the Better Half (284716) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | 12.6 | 13.5 | 13.2 | 9.9 | top |  |
| 110 | The Postmaster's Seal (13392) | 6.2 |  |  | 1.3 | 7.5 | 7.1 | 7.5 | 7.7 | 6.9 | 7.2 | 7.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 12.6 |  |  |  | 12.6 | 15.8 | 12.6 | 19.9 | 10.4 | 24.4 | 34.1 | top |  |
| 2 | Defender's Grip Stabilizer (272440) | 12.7 | 1.3 |  |  | 14.0 | 16.3 | 14.0 | 20.2 | 9.2 | 22.9 | 31.1 | top, guide |  |
| 3 | Stormpike Insignia Rank 6 (17904) | 8.7 |  |  |  | 8.7 | 11.5 | 8.7 | 16.7 | 9.5 | 21.8 | 30.9 | top, guide: unmodelled use |  |
| 4 | Seed of Eternity (278208) | 15.6 |  |  |  | 15.6 | 16.3 | 15.6 | 20.3 | 11.0 | 21.8 | 29.2 | top | yes |
| 5 | Arena Grand Master (19024) | 4.3 | 13.3 |  |  | 17.6 | 19.0 | 17.6 | 21.7 | 18.1 | 24.2 | 28.8 | top |  |
| 6 | The Lion Horn of Stormwind (14557) | 7.8 | 3.6 |  |  | 11.4 | 12.8 | 11.4 | 15.2 | 8.5 | 16.9 | 21.9 | top |  |
| 7 | Vigilance Charm (18370) | 1.8 | 18.2 |  |  | 20.0 | 20.3 | 20.0 | 20.0 | 20.0 | 20.2 | 20.1 | top, guide | yes |
| 8 | Talisman of Arathor (20071) | 6.9 | 10.5 |  |  | 17.4 | 16.2 | 17.4 | 17.4 | 16.3 | 16.8 | 18.0 | top |  |
| 9 | Mark of Tyranny (13966) | 4.3 | 1.5 |  |  | 5.8 | 7.2 | 5.8 | 9.9 | 6.3 | 12.4 | 17.0 | top, guide |  |
| 10 | Smotts' Compass (4130) | 4.3 |  |  |  | 4.3 | 5.7 | 4.3 | 8.4 | 4.8 | 10.9 | 15.5 | top |  |
| 11 | Stormpike Insignia Rank 3 (17901) | 4.3 |  |  |  | 4.3 | 5.7 | 4.3 | 8.4 | 4.8 | 10.9 | 15.5 | top, unvalued: unmodelled use |  |
| 12 | Stormpike Insignia Rank 4 (17902) | 4.3 |  |  |  | 4.3 | 5.7 | 4.3 | 8.4 | 4.8 | 10.9 | 15.5 | top, unvalued: unmodelled use |  |
| 13 | Stormpike Insignia Rank 5 (17903) | 4.3 |  |  |  | 4.3 | 5.7 | 4.3 | 8.4 | 4.8 | 10.9 | 15.5 | top, unvalued: unmodelled use |  |
| 14 | Talisman of Arathor (21117) | 5.8 | 8.3 |  |  | 14.1 | 13.1 | 14.1 | 14.1 | 13.2 | 13.6 | 14.6 | top |  |
| 15 | Fingerbreaker Stamp (276743) | 5.9 |  |  |  | 5.9 | 6.9 | 5.9 | 8.7 | 3.7 | 10.0 | 13.8 | top |  |
| 16 | The Hanging Thread (278939) | 11.7 |  |  |  | 11.7 | 10.5 | 11.7 | 13.2 | 10.7 | 10.6 | 12.3 | top |  |
| 17 | Prism of Duality (278304) | 0.0 | 0.1 |  |  | 0.1 | 13.2 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | top |  |
| 18 | Demon's Blood (10779) | 7.4 |  |  |  | 7.4 | 7.5 | 7.4 | 10.8 | 5.9 | 9.6 | 12.7 | top |  |
| 19 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 12.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 20 | Cannonball Runner (13382) | 0.0 | 6.4 |  |  | 6.4 | 11.9 | 6.4 | 6.4 | 6.4 | 6.4 | 6.4 | top |  |
| 21 | Smolderweb's Eye (13213) | 0.4 |  |  |  | 0.4 | 11.2 | 0.4 | 0.3 | 0.3 | 0.3 | 0.2 | top |  |
| 22 | Ankh of Life (1713) | -0.1 | 10.6 |  |  | 10.5 | 10.3 | 10.5 | 10.8 | 10.6 | 10.5 | 10.5 | top |  |
| 23 | Force of Will (11810) | 3.9 | 1.5 |  |  | 5.4 | 6.1 | 5.4 | 7.3 | 3.9 | 8.1 | 10.6 | top |  |
| 24 | Chained Essence of Eranikus (10455) | 0.0 | 10.6 |  |  | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | top, current |  |
| 25 | Darkmoon Card: Heroism (19287) | 0.0 | 10.5 |  |  | 10.5 | 10.5 | 10.5 | 10.5 | 10.5 | 10.5 | 10.5 | top |  |
| 26 | Blackhand's Breadth (13965) | 3.4 | 6.3 |  |  | 9.7 | 10.3 | 9.7 | 9.5 | 9.3 | 10.1 | 9.5 | top, current |  |
| 27 | Adaptive Combat Assistant (272437) | 3.1 | 4.9 |  |  | 7.9 | 8.4 | 7.9 | 8.2 | 9.9 | 9.0 | 5.1 | top |  |
| 28 | Major Recombobulator (18637) | 0.0 | 9.4 |  |  | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | top |  |
| 29 | Cleansed Vilebranch Medallion (270275) | 1.1 |  |  |  | 1.1 | 9.0 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top |  |
| 30 | Smoking Heart of the Mountain (11811) | 2.2 | 6.2 |  |  | 8.4 | 7.9 | 8.4 | 9.0 | 8.2 | 8.0 | 8.1 | top |  |
| 32 | Lifestone (833) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 34 | Mark of Resolution (17759) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | top |  |
| 35 | Behemoth Bones (280065) | 2.8 | 4.3 |  |  | 7.1 | 7.5 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | top |  |
| 36 | Ultra-Flash Shadow Reflector (18639) | 4.7 |  |  |  | 4.7 | 3.9 | 4.7 | 6.7 | 4.6 | 3.9 | 4.7 | unvalued: unmodelled use |  |
| 64 | Mark of the Chosen (17774) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | current |  |
| 79 | Heart of Noxxion (17744) | 0.9 |  |  |  | 0.9 | 0.6 | 0.9 | 0.8 | 0.8 | 0.8 | 0.6 | unvalued: unmodelled use |  |
| 88 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.0 | 0.1 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 117 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (38 of 595 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 160.1 |  |  | 160.1 | 160.1 | 160.1 | 160.1 | 160.1 | 160.1 | 160.1 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 11.4 | 12.0 | 60.0 |  | 83.4 | 85.6 | 83.4 | 85.6 | 83.7 | 90.9 | 94.6 | top |  |
| 3 | Stormwraith's Talon (278220) | 13.8 |  | 60.3 |  | 74.1 | 75.2 | 74.1 | 75.2 | 75.4 | 78.2 | 76.3 | top |  |
| 4 | Bandalar's Grasp (278209) | 20.3 |  | 42.3 |  | 62.6 | 76.7 | 62.6 | 62.1 | 61.8 | 62.3 | 62.9 | top |  |
| 5 | Greenhammer (279261) | 10.5 |  | 52.7 |  | 63.2 | 74.8 | 63.2 | 64.5 | 62.8 | 67.1 | 70.0 | top, guide |  |
| 6 | Deathbringer (17068) | 0.0 | 12.1 | 62.6 |  | 74.7 | 74.7 | 74.7 | 74.7 | 74.7 | 74.7 | 74.7 | top |  |
| 7 | Deepscar Knucklebreaker (278555) | 6.0 |  | 66.9 |  | 73.0 | 73.0 | 73.0 | 72.9 | 72.3 | 72.9 | 73.1 | top |  |
| 8 | Dreadmire Hatchet (278227) | 6.2 |  | 65.3 |  | 71.5 | 71.1 | 71.5 | 71.5 | 70.8 | 71.3 | 72.0 | top |  |
| 9 | Ironfoe (11684) | 0.0 | 26.4 | 44.8 |  | 71.2 | 71.2 | 71.2 | 71.2 | 71.2 | 71.2 | 71.2 | top, guide |  |
| 10 | Beastbreaker (278222) | 5.5 |  | 60.6 |  | 66.2 | 65.7 | 66.2 | 66.1 | 65.5 | 65.8 | 66.5 | top |  |
| 11 | Edge of Obsession (278670) | 9.7 |  | 44.6 |  | 54.3 | 56.9 | 54.3 | 56.5 | 54.9 | 61.9 | 65.3 | top |  |
| 12 | The Tangleclaw (278668) | 24.3 |  | 37.5 |  | 61.8 | 64.8 | 61.8 | 62.4 | 60.9 | 62.3 | 62.4 | top |  |
| 13 | Bagh Nakh (250618) | 8.7 |  | 44.8 |  | 53.5 | 56.0 | 53.5 | 55.6 | 54.2 | 60.7 | 63.8 | top |  |
| 14 | Eskhandar's Right Claw (18203) | 0.0 | 7.7 | 54.5 | 1.0 | 63.2 | 63.2 | 63.2 | 63.2 | 63.2 | 63.2 | 63.2 | top |  |
| 15 | Secare'alas, Edge of Shattering Skies (278461) | 4.6 | 3.6 | 40.5 |  | 48.7 | 62.1 | 48.7 | 48.7 | 47.9 | 48.2 | 49.1 | top |  |
| 16 | Deceit (228162) | 9.5 |  | 40.5 |  | 50.0 | 50.5 | 50.0 | 54.1 | 49.6 | 56.1 | 61.6 | top |  |
| 17 | Well Balanced Axe (18347) | 10.1 |  | 39.9 |  | 50.1 | 51.6 | 50.1 | 51.8 | 50.1 | 55.8 | 59.0 | top |  |
| 18 | Bone Slicing Hatchet (18737) | 8.7 |  | 38.0 |  | 46.7 | 49.2 | 46.7 | 48.8 | 47.4 | 53.9 | 57.0 | top |  |
| 19 | Riftbite (278665) | 0.0 |  | 56.9 |  | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | top |  |
| 20 | Lefty's Brass Knuckle (22317) | 6.8 |  | 39.1 |  | 45.9 | 48.8 | 45.9 | 47.8 | 46.9 | 52.9 | 55.2 | top |  |
| 21 | Axe of the Deep Woods (811) | 0.0 | 7.8 | 46.6 |  | 54.3 | 54.3 | 54.3 | 54.3 | 54.3 | 54.3 | 54.3 | top |  |
| 22 | Stormstrike Hammer (19104) | 2.7 |  | 50.2 |  | 52.8 | 53.2 | 52.8 | 52.8 | 52.8 | 53.0 | 53.0 | top |  |
| 23 | Guerrilla's Jagged Mace (271936) | 8.3 |  | 43.7 |  | 52.0 | 50.8 | 52.0 | 52.1 | 50.8 | 51.3 | 52.7 | top |  |
| 24 | Matron's Call (278551) | 16.5 |  | 35.5 |  | 52.1 | 52.7 | 52.1 | 52.0 | 51.0 | 51.6 | 52.5 | top |  |
| 25 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 14.9 |  | 35.9 |  | 50.8 | 51.8 | 50.8 | 50.5 | 49.9 | 50.5 | 51.1 | top |  |
| 26 | Hand of Edward the Odd (2243) | 17.8 | 0.1 | 31.3 |  | 49.2 | 51.6 | 49.2 | 49.0 | 48.8 | 49.2 | 49.2 | guide |  |
| 27 | Flurry Axe (871) | 0.0 | 26.2 | 25.3 |  | 51.6 | 51.6 | 51.6 | 51.6 | 51.6 | 51.6 | 51.6 | top |  |
| 28 | Bloody Claws of Attack (280068) | 2.3 |  | 48.7 |  | 51.0 | 51.4 | 51.0 | 50.9 | 50.8 | 51.2 | 50.9 | top |  |
| 56 | Masterwork Stormhammer (12794) | 0.0 | 4.7 | 38.9 |  | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | guide |  |
| 72 | Demonfork (12621) | 0.0 |  | 39.2 |  | 39.2 | 39.2 | 39.2 | 39.2 | 39.2 | 39.2 | 39.2 | unvalued: unmodelled chance on hit |  |
| 87 | Serenity (12781) | 0.0 |  | 36.5 |  | 36.5 | 36.5 | 36.5 | 36.5 | 36.5 | 36.5 | 36.5 | unvalued: unmodelled chance on hit |  |
| 89 | Fist of the Damned (10804) | 2.0 |  | 31.9 |  | 33.8 | 34.2 | 33.8 | 34.8 | 33.1 | 35.2 | 36.4 | unvalued: unmodelled chance on hit |  |
| 95 | Hurd Smasher (13198) | 0.0 |  | 34.8 |  | 34.8 | 34.8 | 34.8 | 34.8 | 34.8 | 34.8 | 34.8 | unvalued: unmodelled chance on hit |  |
| 103 | Fist of Stone (17733) | 6.3 |  | 26.3 |  | 32.7 | 31.5 | 32.7 | 32.8 | 31.7 | 32.1 | 33.2 | unvalued: unmodelled chance on hit |  |
| 121 | Fist of Stone (17943) | 1.7 |  | 27.2 |  | 28.9 | 28.9 | 28.9 | 28.9 | 28.7 | 28.7 | 28.6 | unvalued: unmodelled chance on hit |  |
| 144 | Keris of Zul'Serak (12582) | 0.0 | 3.4 | 17.7 |  | 21.1 | 21.1 | 21.1 | 21.1 | 21.1 | 21.1 | 21.1 | guide |  |
| 161 | Enchanted Azsharite Felbane Dagger (10697) | 1.5 |  | 11.7 |  | 13.1 | 13.3 | 13.1 | 13.1 | 13.1 | 13.1 | 13.1 | unvalued: unmodelled use |  |
| 163 | Julie's Dagger (6660) | 0.0 |  | 12.4 |  | 12.4 | 12.4 | 12.4 | 12.4 | 12.4 | 12.4 | 12.4 | unvalued: unmodelled chance on hit |  |

## offhand (54 of 2053 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 131.5 |  |  |  | 131.5 | 129.3 | 131.5 | 141.5 | 114.3 | 136.0 | 134.0 | top, top shield |  |
| 2 | Barrow Bastion (278992) | 128.0 |  |  |  | 128.0 | 126.6 | 128.0 | 140.5 | 112.5 | 137.3 | 139.2 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 127.8 |  |  |  | 127.8 | 136.0 | 127.8 | 133.9 | 113.4 | 126.9 | 119.7 | top, top shield, current |  |
| 4 | Masterwork Shield of Blocking (10271, suffix 1678) | 78.0 |  |  |  | 78.0 | 80.6 | 78.0 | 108.8 | 76.2 | 116.7 | 129.1 | top, top shield |  |
| 5 | Hyperion Shield of Blocking (10367, suffix 1678) | 78.0 |  |  |  | 78.0 | 80.6 | 78.0 | 108.8 | 76.2 | 116.7 | 129.1 | top, top shield |  |
| 5 | Hyperion Shield of the Monkey (10367, suffix 612) | 97.5 |  |  |  | 97.5 | 97.3 | 97.5 | 104.0 | 87.7 | 103.5 | 100.4 | top |  |
| 6 | Exalted Shield of Blocking (14982, suffix 1677) | 78.0 |  |  |  | 78.0 | 80.6 | 78.0 | 108.8 | 76.2 | 116.7 | 129.1 | top, top shield |  |
| 6 | Exalted Shield of the Monkey (14982, suffix 612) | 97.5 |  |  |  | 97.5 | 97.3 | 97.5 | 104.0 | 87.7 | 103.5 | 100.4 | top |  |
| 7 | Evergreen Shield (279262) | 122.4 |  |  |  | 122.4 | 119.5 | 122.4 | 127.9 | 108.3 | 121.5 | 114.7 | top, top shield, guide |  |
| 8 | Mercurial Guard of Blocking (10158, suffix 1677) | 76.7 |  |  |  | 76.7 | 79.4 | 76.7 | 107.4 | 75.1 | 115.3 | 127.8 | top, top shield |  |
| 9 | Draconian Deflector (12602) | 108.5 |  |  |  | 108.5 | 107.6 | 108.5 | 118.2 | 93.5 | 114.9 | 115.0 | top, top shield |  |
| 10 | Bloodfur Bulwark (280063) | 91.3 |  |  |  | 91.3 | 90.1 | 91.3 | 109.8 | 84.0 | 113.0 | 116.7 | top, top shield |  |
| 11 | The Immovable Object (19321) | 109.8 |  |  |  | 109.8 | 105.6 | 109.8 | 116.1 | 96.8 | 113.9 | 107.9 | top, top shield |  |
| 12 | Demon Guard of Blocking (10366, suffix 1675) | 78.2 |  |  |  | 78.2 | 79.9 | 78.2 | 102.3 | 74.7 | 107.1 | 115.0 | top, top shield |  |
| 13 | Barrier Shield (18499) | 88.7 |  |  |  | 88.7 | 88.1 | 88.7 | 107.7 | 81.9 | 112.5 | 115.0 | top |  |
| 14 | Heroic Guard of Blocking (15887, suffix 1676) | 77.0 |  |  |  | 77.0 | 78.7 | 77.0 | 101.1 | 73.6 | 106.0 | 114.0 | top |  |
| 15 | Darrowshire Strongguard (14002) | 104.9 |  |  |  | 104.9 | 102.8 | 104.9 | 112.2 | 91.5 | 107.8 | 104.7 | top, top shield |  |
| 16 | Engraved Wall of Blocking (10363, suffix 1674) | 74.4 |  |  |  | 74.4 | 76.2 | 74.4 | 98.3 | 71.4 | 103.3 | 111.4 | top |  |
| 17 | Glorious Shield of Blocking (14973, suffix 1674) | 74.4 |  |  |  | 74.4 | 76.2 | 74.4 | 98.3 | 71.4 | 103.3 | 111.4 | top |  |
| 18 | Antique Bulwark (281637) | 102.9 |  |  |  | 102.9 | 101.3 | 102.9 | 111.4 | 88.9 | 107.4 | 107.5 | top, top shield |  |
| 19 | Emerald Shield of Blocking (10365, suffix 1674) | 73.2 |  |  |  | 73.2 | 75.0 | 73.2 | 97.0 | 70.3 | 101.9 | 110.2 | top |  |
| 20 | Skullflame Shield (1168) | 101.5 | 2.4 |  |  | 103.9 | 101.5 | 103.9 | 110.1 | 92.7 | 103.0 | 96.3 | top, top shield, guide |  |
| 21 | Ornate Shield of Blocking (10362, suffix 1674) | 71.9 |  |  |  | 71.9 | 73.8 | 71.9 | 95.6 | 69.1 | 100.5 | 108.9 | top |  |
| 22 | Templar Shield of Blocking (10364, suffix 1674) | 71.9 |  |  |  | 71.9 | 73.8 | 71.9 | 95.6 | 69.1 | 100.5 | 108.9 | top |  |
| 23 | Sacred Protector (16998) | 103.7 |  |  |  | 103.7 | 100.4 | 103.7 | 108.7 | 91.6 | 102.7 | 97.6 | top, top shield |  |
| 24 | Rattlecage Buckler (14528) | 101.9 |  |  |  | 101.9 | 99.4 | 101.9 | 107.6 | 90.5 | 101.1 | 95.4 | top, top shield |  |
| 26 | Raptorscale Bulwark (280014) | 100.3 |  |  |  | 100.3 | 99.5 | 100.3 | 107.4 | 89.9 | 104.2 | 99.9 | top |  |
| 27 | Observer's Shield (18485) | 98.3 |  |  |  | 98.3 | 107.0 | 98.3 | 103.3 | 87.1 | 97.8 | 91.9 | top, top shield |  |
| 28 | Draconian Aegis of the Legion (22336) | 101.8 |  |  |  | 101.8 | 99.6 | 101.8 | 106.7 | 90.4 | 101.3 | 95.2 | top |  |
| 29 | Crest of Supremacy (10835) | 98.7 |  |  |  | 98.7 | 98.8 | 98.7 | 106.5 | 87.1 | 105.0 | 104.0 | top |  |
| 30 | Husk of Nerub'enkan (13529) | 100.7 |  |  |  | 100.7 | 97.8 | 100.7 | 106.3 | 88.5 | 101.1 | 96.5 | top |  |
| 33 | Intricately Runed Shield (18696) | 99.8 |  |  |  | 99.8 | 96.6 | 99.8 | 105.7 | 88.2 | 104.1 | 98.0 | top |  |
| 34 | Avalanchion's Stony Hide (18673) | 100.1 |  |  |  | 100.1 | 96.3 | 100.1 | 105.5 | 88.3 | 101.7 | 96.7 | top |  |
| 35 | Triumphant Shield of the Monkey (15687, suffix 614) | 98.1 |  |  |  | 98.1 | 97.7 | 98.1 | 104.6 | 88.2 | 104.0 | 101.1 | top |  |
| 38 | Burrow Barricade (274418) | 99.8 |  |  |  | 99.8 | 96.5 | 99.8 | 104.6 | 88.2 | 98.4 | 93.4 | top |  |
| 39 | Argent Defender (13243) | 99.5 |  |  |  | 99.5 | 96.6 | 99.5 | 104.5 | 88.0 | 98.8 | 93.2 | top |  |
| 40 | Dreadguard's Protector (18756) | 99.3 |  |  |  | 99.3 | 97.4 | 99.3 | 104.2 | 88.3 | 99.1 | 92.9 | top |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 11.3 |  |  |  | 11.3 | 12.6 | 11.3 | 13.0 | 11.2 | 16.9 | 20.3 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 11.3 |  |  |  | 11.3 | 12.6 | 11.3 | 13.0 | 11.2 | 16.9 | 20.3 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 11.3 |  |  |  | 11.3 | 12.6 | 11.3 | 13.0 | 11.2 | 16.9 | 20.3 | top held |  |
| 93 | Elegant Scepter of the Monkey (15940, suffix 611) | 10.2 |  |  |  | 10.2 | 11.5 | 10.2 | 11.8 | 10.1 | 15.4 | 18.4 | top held |  |
| 94 | Bonecaster's Star of the Monkey (15986, suffix 611) | 10.2 |  |  |  | 10.2 | 11.5 | 10.2 | 11.8 | 10.1 | 15.4 | 18.4 | top held |  |
| 95 | Astral Orb of the Monkey (15987, suffix 611) | 10.2 |  |  |  | 10.2 | 11.5 | 10.2 | 11.8 | 10.1 | 15.4 | 18.4 | top held |  |
| 96 | Resplendent Orb of the Monkey (15988, suffix 611) | 10.2 |  |  |  | 10.2 | 11.5 | 10.2 | 11.8 | 10.1 | 15.4 | 18.4 | top held |  |
| 97 | Tome of Knowledge (13385) | 11.1 |  |  |  | 11.1 | 12.4 | 11.1 | 12.3 | 10.8 | 15.3 | 17.7 | top held |  |
| 99 | Councillor's Scepter of Agility (15939, suffix 212) | 6.2 |  |  |  | 6.2 | 9.4 | 6.2 | 8.5 | 7.4 | 14.2 | 17.0 | top held |  |
| 101 | Arachnidian Branch of Agility (15985, suffix 212) | 6.2 |  |  |  | 6.2 | 9.4 | 6.2 | 8.5 | 7.4 | 14.2 | 17.0 | top held |  |
| 108 | Despair's End (278405) | 12.9 |  |  |  | 12.9 | 11.9 | 12.9 | 12.9 | 11.2 | 12.1 | 13.7 | top held |  |
| 109 | Ancient Cornerstone Grimoire (17067) | 10.7 | 2.3 |  |  | 13.0 | 12.8 | 13.0 | 13.1 | 11.9 | 12.6 | 13.4 | top held |  |
| 110 | Insurgent's Manifesto (271932) | 12.5 |  |  |  | 12.5 | 11.1 | 12.5 | 12.5 | 10.7 | 11.5 | 13.3 | top held |  |
| 111 | Skull of Burning Shadows (13524) | 2.4 |  |  |  | 2.4 | 12.9 | 2.4 | 3.4 | 2.4 | 1.9 | 2.4 | top held |  |
| 129 | Furbolg Medicine Pouch (16768) | 5.8 |  |  |  | 5.8 | 4.8 | 5.8 | 5.8 | 4.8 | 5.2 | 6.3 | unvalued: unmodelled use |  |
| 153 | Testament of Hope (13315) | 1.0 |  |  |  | 1.0 | 1.1 | 1.0 | 1.1 | 1.0 | 1.0 | 1.0 | unvalued: unmodelled use |  |
| 162 | Lapidis Tankard of Tidesippe (4696) | -5.9 |  |  |  | -5.9 | -9.5 | -5.9 | -7.9 | -7.1 | -14.4 | -17.4 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of the Maelstrom (272432) | 0.0 | -1.4 |  |  | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | top |  |

