# Shortlist: shaman_warden_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2178e62befc000a0955c`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 351.0 (below 440 Defense), miss+dodge+parry+block 59.5% (below uncrushable).

Final set: hit 9.3% (above 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 60.4% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 4.4073, Crit 3.6927, MeleeHaste 2.4982, Block -1.8533, Dodge 1.5888, Parry 1.5591
- below 8% hit: Hit 11.9088, Expertise 6.0753, Crit 3.4174, Dodge 2.4812, Parry 2.3497, MeleeHaste 2.1006
- above 8% hit: Expertise 4.4073, Crit 3.6927, MeleeHaste 2.4982, Block -1.8533, Dodge 1.5888, Parry 1.5591
- below 440 Defense: Parry 4.7244, Dodge 4.4555, Expertise 4.4228, Crit 4.0480, MeleeHaste 2.6171, Defense 1.2653
- above 440 Defense: Parry 5.8606, Dodge 5.8388, Crit 2.9707, MeleeHaste 2.8131, Expertise 2.5617, Defense 0.8901
- below uncrushable: Parry 9.0719, Dodge 8.8939, Block 5.7668, Expertise 4.6605, Crit 3.7024, MeleeHaste 2.5265
- above uncrushable: Parry 17.0076, Dodge 16.7884, Block 12.6742, Expertise 4.4781, Crit 3.8451, MeleeHaste 2.8248

## head (42 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Dreadmother (278936) | 38.0 |  |  |  | 38.0 | 43.3 | 38.0 | 46.4 | 44.4 | 53.6 | 71.2 | top |  |
| 2 | Crown of the Crescent Hunt (278302) | 41.8 |  |  |  | 41.8 | 61.9 | 41.8 | 45.0 | 47.8 | 53.8 | 68.5 | top | yes |
| 3 | Roostkeeper's Visage (278273) | 40.4 |  |  |  | 40.4 | 47.0 | 40.4 | 47.4 | 42.2 | 52.3 | 65.3 | top |  |
| 4 | Howling Peak Helm (279515) | 40.3 |  |  |  | 40.3 | 44.6 | 40.3 | 42.9 | 45.2 | 50.5 | 63.0 | top |  |
| 5 | Outlaw's Collar (279253) | 38.9 |  |  |  | 38.9 | 43.4 | 38.9 | 41.9 | 42.6 | 47.4 | 58.8 | top |  |
| 6 | Helm of Narv (2245) | 41.0 |  |  |  | 41.0 | 46.5 | 41.0 | 42.2 | 44.2 | 48.2 | 58.3 | top, guide |  |
| 7 | Thaloruun, Crown of the Wild King (278488) | 39.7 |  |  |  | 39.7 | 44.7 | 39.7 | 42.2 | 40.6 | 47.8 | 57.3 | top, current |  |
| 8 | Spiritcaller Headdress (280963) | 37.8 |  |  | 0.6 | 38.4 | 56.9 | 38.4 | 38.2 | 37.4 | 39.9 | 41.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Starsong Circlet (278457) | 29.1 |  |  |  | 29.1 | 56.7 | 29.1 | 30.0 | 29.2 | 30.6 | 31.9 | top |  |
| 10 | Hood of Fractured Halls (278972) | 31.5 |  |  |  | 31.5 | 55.5 | 31.5 | 33.6 | 35.4 | 39.3 | 48.9 | top |  |
| 11 | Shapeshifter's Helm (270117) | 25.7 |  |  |  | 25.7 | 28.7 | 25.7 | 32.9 | 31.8 | 39.3 | 54.2 | top |  |
| 12 | Beaststalker's Cap (16677) | 35.0 |  |  | 1.8 | 36.7 | 40.7 | 36.7 | 38.4 | 40.1 | 44.3 | 54.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Mask of Festering Madness (278237) | 30.7 |  |  |  | 30.7 | 48.8 | 30.7 | 34.2 | 36.5 | 40.8 | 53.5 | top |  |
| 14 | Dinofrill Casque (280019) | 37.6 |  |  |  | 37.6 | 41.6 | 37.6 | 39.0 | 39.7 | 44.2 | 53.3 | top, guide |  |
| 15 | Helm of the Murkwatch (278417) | 34.8 |  |  |  | 34.8 | 53.2 | 34.8 | 33.4 | 33.4 | 35.0 | 37.1 | top |  |
| 16 | Backwood Helm (18421) | 34.0 |  |  |  | 34.0 | 36.9 | 34.0 | 35.7 | 36.2 | 41.0 | 50.0 | top, guide |  |
| 17 | Spiritcaller Crown (280957) | 42.1 |  |  | 1.7 | 43.7 | 49.5 | 43.7 | 42.1 | 40.6 | 44.4 | 46.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 18 | Warbear Helm (252485) | 34.5 |  |  |  | 34.5 | 39.6 | 34.5 | 35.9 | 37.7 | 40.6 | 49.2 | top |  |
| 19 | Black Dragonscale Helm (252605) | 32.8 |  |  |  | 32.8 | 34.3 | 32.8 | 35.0 | 35.1 | 40.1 | 48.8 | top |  |
| 20 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 30.9 |  |  |  | 30.9 | 34.6 | 30.9 | 32.3 | 34.2 | 38.1 | 47.4 | top |  |
| 21 | Savage Gladiator Helm (11729) | 33.3 |  |  | 1.7 | 35.0 | 39.3 | 35.0 | 35.4 | 36.8 | 39.9 | 47.0 | top, guide |  |
| 22 | Shadowcraft Cap (16707) | 27.1 |  |  | 1.8 | 28.9 | 32.6 | 28.9 | 31.2 | 33.1 | 36.7 | 46.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Mask of the Unforgiven (13404) | 20.2 |  |  |  | 20.2 | 45.9 | 20.2 | 24.2 | 21.1 | 26.3 | 33.2 | top |  |
| 24 | Masterwork Circlet of the Monkey (10272, suffix 635) | 29.7 |  |  |  | 29.7 | 33.3 | 29.7 | 31.0 | 32.8 | 36.5 | 45.4 | top |  |
| 29 | Helmet of Ten Storms (16947) | 40.1 |  |  |  | 40.1 | 43.1 | 40.1 | 39.2 | 37.9 | 40.0 | 42.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Crown of the Hollow Queen (278615) | 23.8 |  |  |  | 23.8 | 40.4 | 23.8 | 24.7 | 24.2 | 24.9 | 26.3 | top |  |
| 39 | Face of The Five Thunders (227021) | 35.3 |  |  | 1.5 | 36.9 | 40.0 | 36.9 | 35.8 | 34.7 | 37.1 | 38.8 | top |  |
| 41 | Phantomspeaker Mask (278450) | 36.7 |  |  |  | 36.7 | 39.8 | 36.7 | 35.5 | 34.3 | 36.8 | 38.7 | top |  |
| 47 | Coif of The Five Thunders (227002) | 33.6 |  |  | 1.5 | 35.1 | 39.1 | 35.1 | 35.0 | 33.3 | 35.8 | 36.7 | top |  |
| 49 | Dreamcaller's Visage (278206) | 34.8 |  |  |  | 34.8 | 38.9 | 34.8 | 33.4 | 33.4 | 35.2 | 37.6 | top |  |
| 50 | Skyfury Helm (20134) | 35.5 |  |  |  | 35.5 | 38.3 | 35.5 | 34.3 | 32.8 | 35.7 | 37.6 | top |  |
| 54 | Spiritcaller Helmet (280951) | 33.7 |  |  | 0.5 | 34.2 | 37.6 | 34.2 | 32.7 | 32.4 | 34.5 | 36.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 59 | Crown of The Five Thunders (227013) | 31.5 |  |  | 1.5 | 33.1 | 35.7 | 33.1 | 32.0 | 30.9 | 33.1 | 34.7 | set partner |  |
| 72 | Coif of Elements (16667) | 27.8 |  |  | 1.9 | 29.7 | 32.4 | 29.7 | 28.4 | 28.3 | 29.8 | 31.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Defias Enforcer's Mask (287019) | 23.7 |  |  |  | 23.7 | 28.2 | 23.7 | 23.1 | 21.7 | 24.4 | 26.0 | unvalued: set not in the sim |  |
| 113 | Dreadmist Mask (16698) | 18.1 |  |  | 1.9 | 20.0 | 22.3 | 20.0 | 20.1 | 20.0 | 20.3 | 21.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Wildheart Cowl (16720) | 17.5 |  |  | 2.7 | 20.2 | 22.0 | 20.2 | 19.7 | 19.5 | 20.3 | 21.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Devout Crown (16693) | 16.0 |  |  | 1.9 | 17.9 | 19.7 | 17.9 | 17.9 | 17.8 | 18.2 | 19.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Magister's Crown (16686) | 15.7 |  |  | 1.9 | 17.7 | 19.3 | 17.7 | 17.8 | 17.6 | 17.9 | 18.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | The Postmaster's Band (13390) | 15.6 |  |  | 1.3 | 16.9 | 18.7 | 16.9 | 17.0 | 16.8 | 17.1 | 18.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 2.8 |  |  |  | 2.8 | 2.9 | 2.8 | 2.4 | 2.4 | 2.7 | 2.7 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (46 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 16.1 |  |  |  | 16.1 | 19.4 | 16.1 | 22.6 | 22.5 | 28.8 | 43.0 | top |  |
| 2 | Talisman of Evasion (13177) | 8.2 |  |  |  | 8.2 | 9.9 | 8.2 | 16.6 | 16.3 | 24.3 | 41.0 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 10.0 |  |  |  | 10.0 | 11.3 | 10.0 | 17.3 | 15.9 | 22.4 | 35.0 | top, guide |  |
| 4 | Hunter's Trophy (278980) | 11.2 |  |  |  | 11.2 | 32.1 | 11.2 | 13.1 | 14.3 | 16.0 | 21.8 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 15.3 |  |  |  | 15.3 | 17.6 | 15.3 | 18.2 | 20.0 | 22.7 | 31.3 | top, guide |  |
| 6 | Verek's Collar (11755) | 8.3 |  |  |  | 8.3 | 10.3 | 8.3 | 13.3 | 13.8 | 18.8 | 30.1 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 18.5 |  |  |  | 18.5 | 22.5 | 18.5 | 22.1 | 18.7 | 24.1 | 30.1 | top |  |
| 8 | Medallion of Grand Marshal Morris (13091) | 9.5 |  |  |  | 9.5 | 10.9 | 9.5 | 16.7 | 13.1 | 19.4 | 29.4 | top |  |
| 9 | Locket of Forbidden Love (279498) | 19.8 |  |  |  | 19.8 | 22.6 | 19.8 | 21.9 | 19.4 | 24.0 | 29.0 | top, current |  |
| 10 | Prismatic Pendant of Eluding (12048, suffix 1772) | 5.3 |  |  |  | 5.3 | 6.6 | 5.3 | 9.5 | 11.6 | 15.9 | 27.4 | top |  |
| 10 | Prismatic Pendant of the Beast (12048, suffix 990309) | 10.6 |  |  |  | 10.6 | 12.4 | 10.6 | 11.8 | 12.6 | 13.6 | 17.5 | top |  |
| 10 | Prismatic Pendant of the Defender (12048, suffix 990423) | 10.0 |  |  |  | 10.0 | 11.8 | 10.0 | 13.0 | 11.7 | 14.3 | 19.1 | top |  |
| 10 | Prismatic Pendant of the Monkey (12048, suffix 612) | 10.2 |  |  |  | 10.2 | 11.9 | 10.2 | 12.0 | 13.1 | 14.6 | 19.9 | top |  |
| 11 | Jungle Necklace of Eluding (12046, suffix 1769) | 4.9 |  |  |  | 4.9 | 6.2 | 4.9 | 9.0 | 11.0 | 15.1 | 26.3 | top |  |
| 12 | Gorget of Remorse (278475) | 15.9 |  |  |  | 15.9 | 25.5 | 15.9 | 15.8 | 14.2 | 16.6 | 17.8 | top |  |
| 13 | Horn of Ve'han (275736) | 8.4 |  |  |  | 8.4 | 25.4 | 8.4 | 12.1 | 10.4 | 13.6 | 19.2 | top |  |
| 14 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 4.5 |  |  |  | 4.5 | 5.7 | 4.5 | 8.4 | 10.3 | 14.4 | 25.1 | top |  |
| 15 | Swamp Pendant of Eluding (12045, suffix 1767) | 4.5 |  |  |  | 4.5 | 5.7 | 4.5 | 8.4 | 10.3 | 14.4 | 25.1 | top |  |
| 16 | Scout's Medallion (19534) | 11.9 |  |  |  | 11.9 | 13.7 | 11.9 | 14.2 | 15.6 | 17.7 | 24.6 | top |  |
| 17 | Onyxia Tooth Pendant (18404) | 11.1 |  |  |  | 11.1 | 24.0 | 11.1 | 12.6 | 12.4 | 14.0 | 17.8 | top |  |
| 18 | Arctic Pendant of Eluding (12044, suffix 1764) | 4.1 |  |  |  | 4.1 | 5.3 | 4.1 | 7.8 | 9.7 | 13.6 | 23.9 | top |  |
| 19 | Skywarden Pendant (278298) | 10.6 |  |  |  | 10.6 | 23.7 | 10.6 | 12.8 | 13.4 | 15.6 | 21.4 | top |  |
| 20 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 3.6 |  |  |  | 3.6 | 4.8 | 3.6 | 7.3 | 9.1 | 12.8 | 22.7 | top |  |
| 21 | Vermilion Necklace of Eluding (12027, suffix 1760) | 3.6 |  |  |  | 3.6 | 4.8 | 3.6 | 7.3 | 9.1 | 12.8 | 22.7 | top |  |
| 22 | Obsidian Pendant of Eluding (12035, suffix 1760) | 3.6 |  |  |  | 3.6 | 4.8 | 3.6 | 7.3 | 9.1 | 12.8 | 22.7 | top |  |
| 23 | Granite Necklace of Eluding (12036, suffix 1760) | 3.6 |  |  |  | 3.6 | 4.8 | 3.6 | 7.3 | 9.1 | 12.8 | 22.7 | top |  |
| 24 | Star of Mystaria (12103) | 5.3 |  |  |  | 5.3 | 21.5 | 5.3 | 5.4 | 5.4 | 5.5 | 6.1 | top |  |
| 27 | Marble Necklace of Eluding (12034, suffix 1757) | 3.2 |  |  |  | 3.2 | 4.3 | 3.2 | 6.7 | 8.4 | 12.0 | 21.5 | top |  |
| 28 | Mark of Captivity (287024) | 10.2 |  |  |  | 10.2 | 12.0 | 10.2 | 13.9 | 12.2 | 15.4 | 21.1 | top |  |
| 29 | Everstaring Abomination Eye (284097) | 7.5 |  |  |  | 7.5 | 20.9 | 7.5 | 7.6 | 7.8 | 7.9 | 9.0 | top |  |
| 30 | Artifact Seeker's Pendant (277202) | 12.9 |  |  |  | 12.9 | 15.1 | 12.9 | 14.2 | 15.1 | 16.3 | 20.8 | top |  |
| 31 | Nacreous Shell Necklace (22403) | 6.8 |  |  |  | 6.8 | 19.8 | 6.8 | 7.0 | 7.1 | 7.0 | 7.7 | top |  |
| 32 | Scout's Medallion (19535) | 9.5 |  |  |  | 9.5 | 11.0 | 9.5 | 11.4 | 12.5 | 14.2 | 19.7 | top |  |
| 33 | King's Covenant (278495) | 5.5 |  |  |  | 5.5 | 19.5 | 5.5 | 5.8 | 5.5 | 5.5 | 5.5 | top |  |
| 35 | Beads of Ogre Might (22150) | 6.0 |  |  |  | 6.0 | 18.9 | 6.0 | 5.9 | 6.1 | 6.2 | 6.8 | top |  |
| 36 | Woven Ivy Necklace (19159) | 10.5 |  |  |  | 10.5 | 12.2 | 10.5 | 11.9 | 12.8 | 14.1 | 18.7 | top |  |
| 37 | Shockseed Amulet (278546) | 15.2 |  |  |  | 15.2 | 18.3 | 15.2 | 16.5 | 15.1 | 16.2 | 17.2 | top |  |
| 38 | Whisperchain Amulet (278453) | 14.5 |  |  |  | 14.5 | 15.8 | 14.5 | 15.5 | 14.4 | 14.7 | 16.6 | top |  |
| 39 | Pendant of Celerity (22340) | 4.1 |  |  |  | 4.1 | 16.5 | 4.1 | 5.6 | 6.4 | 7.8 | 11.8 | top |  |
| 41 | Eskhandar's Collar (18205) | 12.3 |  |  | 1.2 | 13.5 | 14.8 | 13.5 | 13.9 | 13.1 | 13.8 | 15.1 | top |  |
| 42 | Sentimental Locket (276740) | 3.1 |  |  |  | 3.1 | 15.0 | 3.1 | 3.5 | 3.3 | 3.0 | 3.6 | top |  |
| 43 | Riptide Pendant (278933) | 12.5 |  |  |  | 12.5 | 13.7 | 12.5 | 12.8 | 11.9 | 12.9 | 14.0 | top |  |
| 44 | Umbrinoth's Heart (278913) | 10.8 |  |  |  | 10.8 | 12.6 | 10.8 | 11.2 | 11.1 | 11.2 | 12.3 | top |  |
| 46 | Lady Maye's Pendant (14558) | 10.7 |  |  |  | 10.7 | 12.2 | 10.7 | 11.1 | 11.1 | 11.0 | 12.0 | top |  |
| 48 | Darkspear Warding Pendant (272072) | 10.3 |  |  |  | 10.3 | 11.9 | 10.3 | 10.5 | 10.7 | 10.7 | 12.1 | top |  |
| 81 | Lei of Lilies (1315) | 5.9 |  |  |  | 5.9 | 7.0 | 5.9 | 6.0 | 6.1 | 6.2 | 7.1 | unvalued: unmodelled use |  |

## shoulder (45 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mantle of the Greatstag (278212) | 32.7 |  |  |  | 32.7 | 37.3 | 32.7 | 41.6 | 38.8 | 48.1 | 65.0 | top |  |
| 2 | Darkspear Epaulets (272106) | 35.4 |  |  |  | 35.4 | 38.6 | 35.4 | 38.1 | 39.4 | 45.3 | 57.4 | top, guide |  |
| 3 | Doomwarden Spaulders (278987) | 34.1 |  |  |  | 34.1 | 40.1 | 34.1 | 39.7 | 34.6 | 43.7 | 54.2 | top |  |
| 4 | Defiler's Chain Pauldrons (20158) | 35.1 |  |  | 1.8 | 36.9 | 40.6 | 36.9 | 38.5 | 40.2 | 44.4 | 54.1 | top, guide |  |
| 5 | Skullforged Pauldrons (278925) | 33.8 |  |  |  | 33.8 | 37.0 | 33.8 | 35.5 | 37.2 | 41.8 | 51.7 | top |  |
| 6 | Darkspear Pauldrons (272105) | 28.2 |  |  |  | 28.2 | 30.9 | 28.2 | 31.9 | 33.1 | 38.3 | 50.4 | top |  |
| 7 | Spaulders of the King's Hunt (278410) | 33.6 |  |  |  | 33.6 | 50.2 | 33.6 | 34.9 | 36.5 | 40.7 | 49.7 | top |  |
| 8 | Defiler's Leather Shoulders (20194) | 30.9 |  |  | 1.8 | 32.7 | 36.5 | 32.7 | 34.0 | 35.7 | 39.5 | 48.3 | top |  |
| 9 | Pauldrons of the Hollow God (278431) | 26.7 |  |  |  | 26.7 | 47.1 | 26.7 | 25.3 | 25.1 | 26.6 | 27.5 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 26.9 |  |  |  | 26.9 | 29.7 | 26.9 | 28.9 | 30.7 | 34.9 | 44.6 | top |  |
| 11 | Defiler's Mail Pauldrons (20203) | 33.1 |  |  | 1.8 | 34.9 | 38.3 | 34.9 | 34.9 | 35.7 | 38.8 | 44.5 | top |  |
| 12 | Spiritcaller Spaulders (280956) | 37.0 |  |  | 1.7 | 38.7 | 44.0 | 38.7 | 37.1 | 35.0 | 39.2 | 40.6 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 13 | Defiler's Lizardhide Shoulders (20175) | 30.5 |  |  | 1.4 | 31.8 | 35.3 | 31.8 | 32.4 | 33.6 | 36.4 | 42.8 | top |  |
| 14 | Bone Golem Shoulders (18686) | 27.0 |  |  |  | 27.0 | 29.6 | 27.0 | 28.6 | 30.1 | 34.0 | 42.4 | top, guide |  |
| 15 | Pauldrons of The Five Thunders (227003) | 24.0 |  |  | 1.5 | 25.6 | 40.0 | 25.6 | 24.3 | 24.2 | 25.5 | 26.5 | top |  |
| 16 | Wyrmtongue Shoulders (13358) | 21.0 |  |  |  | 21.0 | 23.6 | 21.0 | 23.8 | 25.8 | 29.6 | 39.7 | top |  |
| 17 | Twin Fang Mantle (278660) | 27.0 |  |  |  | 27.0 | 36.2 | 27.0 | 28.3 | 29.7 | 32.5 | 39.7 | top |  |
| 18 | Shadowcraft Spaulders (16708) | 19.8 |  |  | 1.8 | 21.5 | 26.3 | 21.5 | 24.2 | 26.1 | 29.8 | 39.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Spaulders of Lost Paths (278421) | 23.5 |  |  |  | 23.5 | 38.5 | 23.5 | 25.6 | 27.2 | 30.6 | 39.2 | top |  |
| 20 | Beaststalker's Mantle (16679) | 27.2 |  |  | 1.8 | 28.9 | 32.0 | 28.9 | 29.3 | 30.4 | 33.2 | 39.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Demondash Spaulders (18320) | 26.7 |  |  |  | 26.7 | 29.8 | 26.7 | 27.4 | 28.8 | 32.0 | 38.9 | top |  |
| 22 | Skyhowl Spaulder (278959) | 22.8 |  |  |  | 22.8 | 38.9 | 22.8 | 22.7 | 21.5 | 23.6 | 22.9 | top |  |
| 23 | Golem Fitted Pauldrons (22212) | 27.0 |  |  |  | 27.0 | 30.2 | 27.0 | 27.8 | 29.1 | 32.0 | 38.8 | top |  |
| 24 | Auroral Epaulets (278607) | 12.5 |  |  |  | 12.5 | 38.7 | 12.5 | 12.0 | 11.6 | 12.3 | 12.3 | top |  |
| 25 | Spiritcaller Spaulders (273934) | 32.4 |  |  | 1.7 | 34.0 | 38.7 | 34.0 | 32.6 | 30.8 | 34.5 | 35.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Savage Gladiator Shoulders (277117) | 22.3 |  |  | 1.7 | 23.9 | 38.5 | 23.9 | 22.5 | 22.8 | 24.2 | 25.6 | top |  |
| 27 | Deepburn Mantle (278946) | 17.9 |  |  |  | 17.9 | 37.8 | 17.9 | 18.1 | 17.0 | 18.2 | 19.3 | top |  |
| 28 | Spiritcaller Mantle (280962) | 34.0 |  |  | 0.6 | 34.5 | 37.5 | 34.5 | 33.5 | 32.3 | 34.7 | 36.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 35 | Dreamless Sky Epaulets (278441) | 16.6 |  |  |  | 16.6 | 35.4 | 16.6 | 16.6 | 16.5 | 16.8 | 17.9 | top |  |
| 36 | Stormshroud Shoulders (15058) | 17.7 |  |  | 0.5 | 18.2 | 20.4 | 18.2 | 20.8 | 21.3 | 25.7 | 34.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 40 | Gravesilk Mantle (278942) | 30.8 |  |  |  | 30.8 | 34.1 | 30.8 | 29.3 | 29.4 | 31.0 | 32.9 | top |  |
| 41 | Spaulders of The Five Thunders (227019) | 28.2 |  |  | 1.5 | 29.8 | 33.9 | 29.8 | 28.4 | 26.5 | 30.1 | 30.9 | top |  |
| 42 | Spiritcaller Epaulets (280944) | 29.5 |  |  | 0.5 | 29.9 | 32.9 | 29.9 | 28.5 | 28.3 | 30.1 | 31.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 44 | Spiritcaller Mantle (276540) | 29.6 |  |  | 0.6 | 30.2 | 32.6 | 30.2 | 29.3 | 28.2 | 30.4 | 31.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 49 | Eternity Pauldrons (279255) | 27.6 |  |  |  | 27.6 | 31.0 | 27.6 | 26.0 | 26.2 | 27.8 | 29.7 | top |  |
| 57 | Darkspear Shoulderguards (272958) | 27.8 |  |  |  | 27.8 | 30.4 | 27.8 | 26.5 | 26.3 | 27.7 | 28.9 | top |  |
| 59 | Pauldrons of Elements (16669) | 24.2 |  |  | 1.9 | 26.2 | 29.5 | 26.2 | 25.4 | 25.2 | 26.7 | 27.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Spiritcaller Epaulets (273938) | 25.6 |  |  | 0.5 | 26.1 | 28.7 | 26.1 | 24.8 | 24.7 | 26.2 | 27.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 76 | Mantle of The Five Thunders (227011) | 22.9 |  |  | 1.5 | 24.5 | 26.7 | 24.5 | 23.1 | 23.1 | 24.5 | 25.5 | set partner |  |
| 104 | Wildheart Spaulders (16718) | 15.0 |  |  | 2.7 | 17.8 | 19.3 | 17.8 | 17.4 | 17.3 | 17.9 | 18.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Dreadmist Mantle (16701) | 15.2 |  |  | 1.9 | 17.1 | 19.2 | 17.1 | 17.1 | 17.2 | 17.4 | 18.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Defias Enforcer's Shoulderpads (276741) | 16.6 |  |  |  | 16.6 | 18.5 | 16.6 | 16.1 | 15.9 | 16.8 | 18.1 | unvalued: set not in the sim |  |
| 135 | Magister's Mantle (16689) | 11.3 |  |  | 1.9 | 13.2 | 14.3 | 13.2 | 13.2 | 13.1 | 13.3 | 13.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Devout Mantle (16695) | 9.4 |  |  | 1.9 | 11.4 | 12.1 | 11.4 | 11.3 | 11.1 | 11.4 | 11.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 2.5 |  |  |  | 2.5 | 2.7 | 2.5 | 2.2 | 2.2 | 2.5 | 2.5 | unvalued: set not in the sim |  |

## back (36 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 15.3 |  |  |  | 15.3 | 18.0 | 15.3 | 20.5 | 23.4 | 29.0 | 44.5 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 20.8 |  |  |  | 20.8 | 25.4 | 20.8 | 25.5 | 20.1 | 28.3 | 35.5 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 15.3 |  |  |  | 15.3 | 32.9 | 15.3 | 17.8 | 19.5 | 22.2 | 30.3 | top |  |
| 4 | Regent's Veil (278550) | 17.7 |  |  |  | 17.7 | 32.5 | 17.7 | 20.4 | 19.3 | 22.2 | 27.9 | top |  |
| 5 | Phantom Commander Cloak (278259) | 12.6 |  |  |  | 12.6 | 14.0 | 12.6 | 15.8 | 17.6 | 21.0 | 30.2 | top |  |
| 6 | Redoubt Cloak (18495) | 14.4 |  |  |  | 14.4 | 16.6 | 14.4 | 19.2 | 16.9 | 21.6 | 29.5 | top, guide |  |
| 7 | Cloak of the Unerring (278412) | 15.0 |  |  |  | 15.0 | 29.1 | 15.0 | 15.7 | 16.5 | 18.0 | 21.9 | top |  |
| 8 | Decayer's Drape (278270) | 12.0 |  |  |  | 12.0 | 27.9 | 12.0 | 13.2 | 12.4 | 13.3 | 13.4 | top |  |
| 9 | Astral Veil (278539) | 12.8 |  |  |  | 12.8 | 27.8 | 12.8 | 12.9 | 12.8 | 13.1 | 14.0 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 17.4 |  |  |  | 17.4 | 19.7 | 17.4 | 19.0 | 20.0 | 21.8 | 27.4 | top |  |
| 11 | Stalwart Cloak (272415) | 13.5 |  |  |  | 13.5 | 27.3 | 13.5 | 12.9 | 13.2 | 13.8 | 15.0 | top |  |
| 12 | Eskhandar's Pelt (18204) | 12.9 |  |  | 1.2 | 14.1 | 27.1 | 14.1 | 14.2 | 13.3 | 14.3 | 15.3 | top |  |
| 13 | Shadow Prowler's Cloak (22269) | 13.7 |  |  |  | 13.7 | 15.6 | 13.7 | 15.9 | 17.4 | 19.8 | 27.1 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 16.7 |  |  |  | 16.7 | 19.0 | 16.7 | 17.4 | 18.3 | 20.0 | 24.5 | top, guide |  |
| 15 | Predator's Shroud (287044) | 14.5 |  |  |  | 14.5 | 16.7 | 14.5 | 15.7 | 16.7 | 18.2 | 23.0 | top |  |
| 16 | Blisterbane Wrap (12552) | 10.8 |  |  |  | 10.8 | 11.9 | 10.8 | 13.2 | 14.3 | 16.3 | 23.0 | top |  |
| 17 | The Emperor's New Cape (11930) | 14.3 |  |  |  | 14.3 | 16.6 | 14.3 | 15.4 | 16.4 | 17.7 | 22.3 | top, guide |  |
| 18 | Howler's Furs (272414) | 8.9 |  |  |  | 8.9 | 22.1 | 8.9 | 8.6 | 8.8 | 9.0 | 9.8 | top |  |
| 19 | Cloak of Warding (18413) | 12.1 |  |  |  | 12.1 | 13.0 | 12.1 | 14.5 | 12.6 | 16.7 | 21.4 | top |  |
| 20 | Cape of the Black Baron (13340) | 9.8 |  |  |  | 9.8 | 10.9 | 9.8 | 11.8 | 12.9 | 15.3 | 21.3 | top |  |
| 21 | Bloodmoon Cloak (12967) | 13.4 |  |  |  | 13.4 | 15.8 | 13.4 | 15.4 | 14.7 | 16.7 | 21.2 | top |  |
| 22 | Master's Cloak of the Monkey (10249, suffix 611) | 11.5 |  |  |  | 11.5 | 13.2 | 11.5 | 12.9 | 13.9 | 15.5 | 20.4 | top |  |
| 23 | Masterwork Cape of the Monkey (10267, suffix 611) | 11.5 |  |  |  | 11.5 | 13.2 | 11.5 | 12.9 | 13.9 | 15.5 | 20.4 | top |  |
| 24 | Supreme Cape of the Monkey (15437, suffix 611) | 11.5 |  |  |  | 11.5 | 13.2 | 11.5 | 12.9 | 13.9 | 15.5 | 20.4 | top |  |
| 25 | Adventurer's Cape of the Defender (10258, suffix 990424) | 11.2 |  |  |  | 11.2 | 13.0 | 11.2 | 13.9 | 12.6 | 15.3 | 20.1 | top |  |
| 32 | Cloak of the Tidemistress (276737) | 11.7 |  |  |  | 11.7 | 19.3 | 11.7 | 11.2 | 11.5 | 11.9 | 13.1 | top |  |
| 39 | Arcanoweave Cloak (272411) | 6.0 |  |  |  | 6.0 | 18.6 | 6.0 | 6.0 | 5.8 | 6.0 | 6.0 | top |  |
| 43 | Deathguard's Cloak (20068) | 13.3 |  |  |  | 13.3 | 15.3 | 13.3 | 13.8 | 14.4 | 15.4 | 18.4 | top |  |
| 50 | Drape of the Black Thorn (278215) | 16.2 |  |  |  | 16.2 | 17.9 | 16.2 | 16.3 | 15.5 | 16.5 | 17.9 | top |  |
| 51 | Pale Moon Cloak (18734) | 12.4 |  |  |  | 12.4 | 17.5 | 12.4 | 12.7 | 12.8 | 12.6 | 14.3 | top |  |
| 52 | Fel Cape (279269) | 15.0 |  |  |  | 15.0 | 16.6 | 15.0 | 15.2 | 14.5 | 15.4 | 17.0 | top |  |
| 54 | Cloak of Wild Majesty (280205) | 15.2 |  |  |  | 15.2 | 15.4 | 15.2 | 15.3 | 14.9 | 15.2 | 16.6 | top |  |
| 57 | Cloak of Earth and Sky (279270) | 14.0 |  |  |  | 14.0 | 16.4 | 14.0 | 14.0 | 14.1 | 14.4 | 15.8 | top |  |
| 64 | Drape of the Black March (278917) | 15.0 |  |  |  | 15.0 | 15.9 | 15.0 | 15.4 | 13.9 | 15.2 | 16.1 | top |  |
| 66 | Sapphiron Drape (17078) | 14.2 |  |  |  | 14.2 | 16.0 | 14.2 | 14.4 | 13.9 | 14.4 | 15.4 | top |  |
| 67 | Chromatic Cloak (18509) | 13.9 |  |  |  | 13.9 | 14.7 | 13.9 | 14.7 | 13.8 | 14.0 | 16.0 | top |  |

## chest (46 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreambound Husk (278429) | 39.3 |  |  |  | 39.3 | 44.4 | 39.3 | 48.6 | 45.6 | 56.4 | 74.8 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 51.3 |  |  |  | 51.3 | 55.6 | 51.3 | 53.7 | 54.4 | 61.3 | 74.3 | top, current | yes |
| 3 | Warhide Vest (278973) | 47.2 |  |  |  | 47.2 | 52.0 | 47.2 | 49.4 | 51.8 | 57.9 | 71.4 | top |  |
| 4 | Tunic of the Restless (278449) | 35.4 |  |  |  | 35.4 | 55.1 | 35.4 | 39.6 | 42.2 | 47.0 | 61.9 | top |  |
| 5 | Onyxia Scale Breastplate (15141) | 47.8 |  |  |  | 47.8 | 51.6 | 47.8 | 47.5 | 47.7 | 53.2 | 60.9 | top |  |
| 6 | Wildfang Chainmail (278544) | 41.4 |  |  |  | 41.4 | 57.3 | 41.4 | 42.8 | 44.6 | 49.8 | 60.5 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 34.8 |  |  |  | 34.8 | 51.2 | 34.8 | 38.1 | 40.8 | 45.9 | 59.4 | top |  |
| 8 | Ritualforged Breastplate (280210) | 42.2 |  |  |  | 42.2 | 58.8 | 42.2 | 40.0 | 40.1 | 42.4 | 44.4 | top |  |
| 9 | Scarletfang Vest (278935) | 29.5 |  |  |  | 29.5 | 57.6 | 29.5 | 34.1 | 35.0 | 43.6 | 58.6 | top |  |
| 10 | Beaststalker's Tunic (16674) | 37.7 |  |  | 1.8 | 39.5 | 43.4 | 39.5 | 40.8 | 42.6 | 47.3 | 57.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Blightbark Hauberk (278251) | 34.4 |  |  |  | 34.4 | 57.2 | 34.4 | 32.6 | 32.3 | 34.4 | 35.8 | top |  |
| 12 | Dawn Armor (252483) | 27.1 |  |  |  | 27.1 | 41.1 | 27.1 | 32.1 | 33.8 | 40.6 | 55.6 | top |  |
| 13 | Savage Gladiator Chain (11726) | 40.7 |  |  | 1.7 | 42.3 | 45.9 | 42.3 | 42.9 | 42.7 | 47.7 | 55.2 | top, guide |  |
| 14 | Ogre Forged Hauberk (18530) | 38.2 |  |  |  | 38.2 | 41.4 | 38.2 | 39.6 | 40.3 | 45.5 | 54.9 | top, guide |  |
| 15 | Songbird Blouse (13378) | 30.3 |  |  |  | 30.3 | 34.4 | 30.3 | 36.0 | 34.6 | 41.3 | 53.9 | top |  |
| 16 | Furbolg Rib Protector (280084) | 31.6 |  |  |  | 31.6 | 53.0 | 31.6 | 32.9 | 34.7 | 39.0 | 48.4 | top, guide |  |
| 17 | Chain of the Dark Elder (278314) | 38.0 |  |  |  | 38.0 | 41.2 | 38.0 | 38.6 | 39.7 | 44.6 | 52.4 | top |  |
| 18 | Spiritcaller Armor (280955) | 45.9 |  |  | 1.7 | 47.6 | 51.6 | 47.6 | 45.7 | 44.6 | 47.9 | 50.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Hyena Hide Jerkin (18478) | 24.2 |  |  |  | 24.2 | 27.3 | 24.2 | 30.7 | 29.5 | 36.7 | 50.5 | top |  |
| 20 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 33.9 |  |  |  | 33.9 | 37.8 | 33.9 | 34.9 | 36.8 | 41.0 | 50.4 | top |  |
| 21 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 33.9 |  |  |  | 33.9 | 37.8 | 33.9 | 34.9 | 36.8 | 41.0 | 50.4 | top |  |
| 22 | Vest of the Lightless Sky (278509) | 34.3 |  |  |  | 34.3 | 49.4 | 34.3 | 36.4 | 36.5 | 41.3 | 50.2 | top |  |
| 23 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 33.7 |  |  |  | 33.7 | 37.6 | 33.7 | 34.8 | 36.6 | 40.8 | 50.2 | top |  |
| 24 | Scales of the Devourer (282027) | 37.4 |  |  |  | 37.4 | 41.9 | 37.4 | 37.6 | 38.9 | 42.8 | 50.0 | top |  |
| 25 | Shadowcraft Tunic (16721) | 26.0 |  |  | 1.8 | 27.8 | 40.5 | 27.8 | 30.8 | 33.0 | 37.5 | 49.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Bloodmail Hauberk (14611) | 30.6 |  |  | 1.8 | 32.4 | 36.0 | 32.4 | 33.5 | 34.9 | 39.8 | 49.1 | set partner |  |
| 27 | Spiritcaller Embrace (280961) | 44.1 |  |  | 0.6 | 44.7 | 48.7 | 44.7 | 43.1 | 41.8 | 44.9 | 47.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 28 | Royal Decorated Armor (11820) | 36.5 |  |  |  | 36.5 | 41.0 | 36.5 | 36.5 | 37.9 | 41.3 | 48.5 | top |  |
| 38 | Spiritcaller Breastplate (280950) | 39.8 |  |  | 0.5 | 40.3 | 44.3 | 40.3 | 38.3 | 38.1 | 40.5 | 42.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Chain of The Five Thunders (227024) | 39.1 |  |  | 1.5 | 40.7 | 44.2 | 40.7 | 39.2 | 38.1 | 40.8 | 42.6 | top |  |
| 40 | Robe of Withered Boughs (278236) | 17.7 |  |  |  | 17.7 | 43.9 | 17.7 | 17.5 | 17.4 | 17.9 | 18.9 | top |  |
| 41 | Cutthroat Chestguard (276739) | 28.2 |  |  |  | 28.2 | 43.5 | 28.2 | 26.4 | 26.8 | 28.3 | 30.1 | top |  |
| 43 | Defias Enforcer's Chest (287020) | 24.7 |  |  |  | 24.7 | 27.7 | 24.7 | 27.2 | 29.1 | 33.1 | 42.9 | unvalued: set not in the sim |  |
| 46 | Breastplate of the Drowned Moon (278931) | 39.8 |  |  |  | 39.8 | 42.7 | 39.8 | 38.4 | 36.6 | 39.6 | 41.0 | top |  |
| 51 | Vest of The Five Thunders (227004) | 34.6 |  |  | 1.5 | 36.1 | 41.6 | 36.1 | 35.8 | 34.7 | 37.2 | 37.9 | top |  |
| 62 | Tunic of The Five Thunders (227016) | 34.7 |  |  | 1.5 | 36.3 | 39.1 | 36.3 | 34.8 | 33.6 | 36.2 | 37.8 | top |  |
| 69 | Vest of Elements (16666) | 31.9 |  |  | 1.9 | 33.8 | 37.9 | 33.8 | 32.8 | 32.3 | 34.2 | 35.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Stormshroud Armor (15056) | 16.1 |  |  | 0.5 | 16.7 | 17.4 | 16.7 | 19.3 | 18.5 | 23.8 | 31.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 103 | Cadaverous Armor (14637) | 19.0 |  |  | 0.7 | 19.7 | 22.3 | 19.7 | 20.1 | 21.0 | 23.4 | 28.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 111 | Dreadmist Robe (16700) | 20.6 |  |  | 1.9 | 22.5 | 26.4 | 22.5 | 23.2 | 22.8 | 23.6 | 25.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Dragonscale Breastplate (8367) | 22.9 |  |  |  | 22.9 | 24.9 | 22.9 | 21.8 | 22.0 | 22.6 | 24.7 | unvalued: unmodelled use |  |
| 126 | Wildheart Vest (16706) | 19.5 |  |  | 2.7 | 22.2 | 24.2 | 22.2 | 21.6 | 21.4 | 22.3 | 23.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | The Postmaster's Tunic (13388) | 17.7 |  |  | 1.3 | 19.0 | 21.3 | 19.0 | 19.0 | 18.9 | 19.3 | 20.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 154 | Devout Robe (16690) | 16.7 |  |  | 1.9 | 18.7 | 20.6 | 18.7 | 18.6 | 18.5 | 18.9 | 20.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Magister's Robes (16688) | 15.9 |  |  | 1.9 | 17.8 | 19.4 | 17.8 | 17.8 | 17.6 | 18.0 | 18.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Twilight Cultist Robe (20407) | 3.4 |  |  |  | 3.4 | 3.6 | 3.4 | 2.9 | 2.9 | 3.3 | 3.3 | unvalued: set not in the sim |  |

## wrist (43 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 25.7 |  |  |  | 25.7 | 40.4 | 25.7 | 27.6 | 29.2 | 32.8 | 41.5 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 17.7 |  |  |  | 17.7 | 37.8 | 17.7 | 20.1 | 21.8 | 24.8 | 33.4 | top |  |
| 3 | Astral Bindings (278300) | 23.1 |  |  |  | 23.1 | 27.5 | 23.1 | 27.0 | 23.5 | 29.7 | 36.8 | top |  |
| 4 | Destructive Bindings (278948) | 20.1 |  |  |  | 20.1 | 33.8 | 20.1 | 21.4 | 22.0 | 24.2 | 30.1 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 18.2 |  |  |  | 18.2 | 20.5 | 18.2 | 20.6 | 22.2 | 25.4 | 33.8 | top |  |
| 6 | Sky-Shorn Bracers (278473) | 20.0 |  |  |  | 20.0 | 21.9 | 20.0 | 21.4 | 22.5 | 25.5 | 32.0 | top |  |
| 7 | Beaststalker's Bindings (16681) | 17.2 |  |  | 1.8 | 19.0 | 21.0 | 19.0 | 20.5 | 21.8 | 24.6 | 31.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Stillwind's Bindings (278502) | 16.7 |  |  |  | 16.7 | 30.8 | 16.7 | 18.5 | 19.9 | 22.5 | 29.5 | top |  |
| 9 | Bands of the Abyss (278435) | 16.8 |  |  |  | 16.8 | 19.0 | 16.8 | 18.9 | 20.4 | 23.2 | 30.8 | top |  |
| 10 | Magistrate's Cuffs (18726) | 15.6 |  |  |  | 15.6 | 17.9 | 15.6 | 20.3 | 18.0 | 22.8 | 30.7 | top |  |
| 11 | Forest Stalker's Bracers (19589) | 15.9 |  |  |  | 15.9 | 17.9 | 15.9 | 18.1 | 19.5 | 22.4 | 29.9 | top |  |
| 12 | Time-Forgotten Bindings (287041) | 14.3 |  |  |  | 14.3 | 28.0 | 14.3 | 13.5 | 13.7 | 14.5 | 15.6 | top |  |
| 13 | Shadowcraft Bracers (16710) | 13.3 |  |  | 1.8 | 15.0 | 16.8 | 15.0 | 17.0 | 18.3 | 20.7 | 27.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Slashclaw Bracers (13211) | 13.8 |  |  |  | 13.8 | 27.2 | 13.8 | 14.0 | 14.6 | 16.4 | 19.8 | top, guide |  |
| 15 | Blackmist Armguards (12966) | 13.1 |  |  |  | 13.1 | 26.7 | 13.1 | 13.1 | 13.2 | 13.3 | 14.9 | top |  |
| 16 | Malefic Bracers (18700) | 15.9 |  |  |  | 15.9 | 18.2 | 15.9 | 17.9 | 18.0 | 20.4 | 26.1 | top |  |
| 17 | Marksman Bands (18296) | 15.9 |  |  |  | 15.9 | 17.8 | 15.9 | 17.0 | 18.0 | 20.4 | 25.9 | top |  |
| 18 | Bracers of Elsewhere (278943) | 21.3 |  |  |  | 21.3 | 25.9 | 21.3 | 21.8 | 20.9 | 22.5 | 22.9 | top |  |
| 19 | Rubicund Armguards (11679) | 18.1 |  |  |  | 18.1 | 20.4 | 18.1 | 18.6 | 19.5 | 21.2 | 25.7 | top, guide |  |
| 20 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 16.3 |  |  |  | 16.3 | 18.3 | 16.3 | 17.1 | 18.2 | 20.1 | 25.2 | top |  |
| 21 | Dreamsap Wristguards (278542) | 11.8 |  |  |  | 11.8 | 25.1 | 11.8 | 11.5 | 11.4 | 11.9 | 12.5 | top |  |
| 22 | Masterwork Bracers of the Monkey (10265, suffix 611) | 16.2 |  |  |  | 16.2 | 18.2 | 16.2 | 17.0 | 17.9 | 20.0 | 24.9 | top |  |
| 23 | Triumphant Bracers of the Monkey (15679, suffix 611) | 16.1 |  |  |  | 16.1 | 18.1 | 16.1 | 16.9 | 17.8 | 19.9 | 24.8 | top |  |
| 24 | Blackmaw Bindings (287030) | 14.2 |  |  |  | 14.2 | 15.7 | 14.2 | 15.6 | 16.5 | 19.2 | 24.8 | top |  |
| 25 | Satyrhide Armbands (270125) | 13.8 |  |  |  | 13.8 | 14.9 | 13.8 | 15.2 | 16.2 | 18.8 | 24.4 | top |  |
| 26 | Vambraces of Echoing Stone (279494) | 22.4 |  |  |  | 22.4 | 24.3 | 22.4 | 21.9 | 20.7 | 22.4 | 23.2 | top |  |
| 28 | Bracers of Natural Order (278458) | 21.7 |  |  |  | 21.7 | 24.1 | 21.7 | 20.7 | 20.8 | 21.9 | 23.0 | top |  |
| 30 | Bracers of Unending Watch (278978) | 22.6 |  |  |  | 22.6 | 22.7 | 22.6 | 21.9 | 21.4 | 22.4 | 24.0 | top |  |
| 31 | Moonwake Bands (278210) | 10.3 |  |  |  | 10.3 | 23.9 | 10.3 | 10.2 | 10.2 | 10.5 | 11.4 | top |  |
| 37 | Snowdrift Bindings (278321) | 21.2 |  |  |  | 21.2 | 23.1 | 21.2 | 20.7 | 20.2 | 21.4 | 22.5 | top |  |
| 39 | Tranquil Wristguards (279256) | 20.6 |  |  |  | 20.6 | 22.9 | 20.6 | 19.6 | 19.8 | 20.8 | 22.2 | top, guide |  |
| 46 | Bands of The Five Thunders (227017) | 17.7 |  |  | 1.5 | 19.2 | 21.2 | 19.2 | 18.5 | 18.5 | 19.4 | 20.3 | top |  |
| 47 | Bindings of The Five Thunders (227001) | 16.6 |  |  | 1.5 | 18.2 | 21.2 | 18.2 | 18.3 | 17.7 | 18.9 | 19.3 | top |  |
| 48 | Stormroot Bindings (278213) | 18.9 |  |  |  | 18.9 | 21.1 | 18.9 | 18.2 | 18.0 | 19.0 | 19.9 | top |  |
| 58 | Demon Howl Wristguards (18394) | 17.5 |  |  |  | 17.5 | 19.9 | 17.5 | 16.7 | 17.1 | 17.8 | 19.4 | top |  |
| 62 | Bindings of Elements (16671) | 12.8 |  |  | 1.9 | 14.8 | 19.6 | 14.8 | 14.1 | 14.0 | 14.8 | 15.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Rootsilk Cuffs (279511) | 17.4 |  |  |  | 17.4 | 19.4 | 17.4 | 16.8 | 16.9 | 17.6 | 18.7 | top |  |
| 67 | Spiritbound Wristguards (278257) | 17.4 |  |  |  | 17.4 | 19.3 | 17.4 | 16.6 | 16.5 | 17.5 | 18.4 | top |  |
| 76 | Bracers of The Five Thunders (227009) | 14.6 |  |  | 1.5 | 16.1 | 17.6 | 16.1 | 15.4 | 15.3 | 16.1 | 16.9 | set partner |  |
| 103 | Dreadmist Bracers (16703) | 10.0 |  |  | 1.9 | 11.9 | 13.3 | 11.9 | 12.0 | 12.0 | 12.2 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Magister's Bindings (16683) | 8.3 |  |  | 1.9 | 10.2 | 11.9 | 10.2 | 10.7 | 10.4 | 10.8 | 11.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Bracers (16697) | 7.7 |  |  | 1.9 | 9.6 | 10.6 | 9.6 | 9.6 | 9.6 | 9.8 | 10.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Wildheart Bracers (16714) | 7.1 |  |  | 2.7 | 9.8 | 10.2 | 9.8 | 9.6 | 9.4 | 9.7 | 9.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 33.3 |  |  |  | 33.3 | 39.8 | 33.3 | 39.1 | 33.8 | 44.7 | 56.0 | top, current | yes |
| 2 | Mooncrusher Handguards (278924) | 33.4 |  |  |  | 33.4 | 39.1 | 33.4 | 38.1 | 33.5 | 41.9 | 51.3 | top |  |
| 3 | Felclaw Gauntlets (278655) | 32.5 |  |  |  | 32.5 | 36.0 | 32.5 | 34.5 | 36.4 | 40.7 | 51.0 | top |  |
| 4 | Mourning Handguards (279257) | 32.7 |  |  |  | 32.7 | 36.4 | 32.7 | 34.7 | 36.6 | 40.7 | 50.7 | top, guide |  |
| 5 | Raider Gloves (272099) | 27.1 |  |  |  | 27.1 | 30.6 | 27.1 | 30.5 | 32.9 | 37.4 | 49.6 | top |  |
| 6 | Quickdraw Gloves (18377) | 21.2 |  |  |  | 21.2 | 24.1 | 21.2 | 28.4 | 27.2 | 34.8 | 49.5 | top |  |
| 7 | Longwatch Handguards (278205) | 28.4 |  |  |  | 28.4 | 30.1 | 28.4 | 31.6 | 32.4 | 38.1 | 49.1 | top |  |
| 8 | Gloves of Bitter Service (278464) | 26.9 |  |  |  | 26.9 | 44.4 | 26.9 | 33.3 | 28.4 | 37.2 | 47.9 | top |  |
| 9 | Legionmaster's Handgrips (278988) | 29.0 |  |  |  | 29.0 | 47.8 | 29.0 | 29.0 | 27.3 | 29.9 | 30.6 | top |  |
| 10 | Thunderwake Handguards (278510) | 26.7 |  |  |  | 26.7 | 46.7 | 26.7 | 25.6 | 25.7 | 26.9 | 28.5 | top |  |
| 11 | Gloves of Stolen Divinity (280209) | 27.8 |  |  |  | 27.8 | 30.6 | 27.8 | 30.8 | 31.7 | 36.2 | 46.3 | top |  |
| 12 | Spiritcaller Grips (280952) | 28.6 |  |  | 1.7 | 30.2 | 45.2 | 30.2 | 28.9 | 28.9 | 30.5 | 31.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Gauntlets of Deftness (22410) | 27.7 |  |  |  | 27.7 | 30.6 | 27.7 | 29.3 | 30.9 | 35.1 | 44.0 | top, guide |  |
| 14 | Songwood Grasps (278941) | 20.5 |  |  |  | 20.5 | 43.9 | 20.5 | 20.3 | 19.8 | 20.5 | 22.0 | top |  |
| 15 | Voone's Vice Grips (13963) | 22.0 |  |  |  | 22.0 | 42.5 | 22.0 | 22.2 | 23.2 | 25.5 | 30.4 | top, guide |  |
| 16 | Spiritcaller Gloves (280958) | 26.9 |  |  | 0.6 | 27.5 | 42.3 | 27.5 | 26.3 | 26.2 | 27.7 | 29.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Raider Gloves (272100) | 22.9 |  |  |  | 22.9 | 25.8 | 22.9 | 25.8 | 27.8 | 31.6 | 42.0 | top |  |
| 18 | Godhunter Grips (278390) | 25.4 |  |  |  | 25.4 | 34.7 | 25.4 | 27.5 | 29.3 | 32.8 | 41.8 | top |  |
| 19 | Plaguebat Fur Gloves (18744) | 22.1 |  |  |  | 22.1 | 24.7 | 22.1 | 27.0 | 26.5 | 30.9 | 41.7 | top |  |
| 20 | Desertstalkers's Gauntlets (20713) | 27.0 |  |  |  | 27.0 | 30.0 | 27.0 | 28.3 | 29.8 | 33.0 | 40.8 | top |  |
| 21 | Spiritcaller Grips (273933) | 24.7 |  |  | 1.7 | 26.4 | 39.8 | 26.4 | 25.2 | 25.2 | 26.6 | 27.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Skyfury Gauntlets (20133) | 23.8 |  |  |  | 23.8 | 37.8 | 23.8 | 22.9 | 21.9 | 23.8 | 25.1 | top |  |
| 23 | Spiritcaller Gloves (276539) | 23.4 |  |  | 0.6 | 24.0 | 37.2 | 24.0 | 23.0 | 22.8 | 24.2 | 25.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Gauntlets of The Five Thunders (227006) | 21.1 |  |  | 1.5 | 22.7 | 36.8 | 22.7 | 21.7 | 21.7 | 22.7 | 23.8 | top |  |
| 25 | Beaststalker's Gloves (16676) | 22.9 |  |  | 1.8 | 24.6 | 27.0 | 24.6 | 25.7 | 26.8 | 29.8 | 36.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 23.3 |  |  |  | 23.3 | 26.1 | 23.3 | 24.5 | 25.9 | 28.9 | 36.2 | top |  |
| 27 | Scalegut Clenchers (275616) | 25.1 |  |  |  | 25.1 | 28.3 | 25.1 | 25.7 | 26.9 | 29.5 | 35.6 | top, guide |  |
| 28 | Vaelorian's Clutches (278264) | 20.7 |  |  |  | 20.7 | 23.3 | 20.7 | 22.6 | 24.3 | 27.2 | 35.2 | top |  |
| 29 | Starbreaker Gauntlets (278496) | 32.3 |  |  |  | 32.3 | 35.0 | 32.3 | 31.2 | 30.0 | 32.4 | 33.5 | top |  |
| 30 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 22.4 |  |  |  | 22.4 | 25.1 | 22.4 | 23.4 | 24.8 | 27.7 | 34.5 | top |  |
| 31 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 22.4 |  |  |  | 22.4 | 25.1 | 22.4 | 23.4 | 24.8 | 27.7 | 34.5 | top |  |
| 33 | Savage Gladiator Grips (11730) | 23.9 |  |  | 1.7 | 25.6 | 28.2 | 25.6 | 25.9 | 26.8 | 29.1 | 34.0 | set partner |  |
| 34 | Raider Handguards (272101) | 30.6 |  |  |  | 30.6 | 33.6 | 30.6 | 29.0 | 28.9 | 30.6 | 31.9 | top |  |
| 39 | Soulwake Gauntlets (278438) | 29.5 |  |  |  | 29.5 | 32.2 | 29.5 | 28.6 | 27.6 | 29.7 | 31.5 | top |  |
| 40 | Shadowcraft Gloves (16712) | 17.9 |  |  | 1.8 | 19.6 | 21.9 | 19.6 | 21.2 | 22.4 | 25.0 | 31.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Darkspinner Claws (13532) | 19.0 |  |  |  | 19.0 | 31.2 | 19.0 | 18.6 | 18.3 | 19.0 | 20.6 | top |  |
| 44 | Spiritcaller Gauntlets (280949) | 27.6 |  |  | 0.5 | 28.1 | 30.8 | 28.1 | 27.0 | 26.9 | 28.3 | 29.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 58 | Gauntlets of Elements (16672) | 14.8 |  |  | 1.9 | 16.7 | 28.6 | 16.7 | 15.7 | 15.4 | 16.5 | 16.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Gemcutter's Grips (278918) | 26.0 |  |  |  | 26.0 | 28.4 | 26.0 | 24.7 | 24.1 | 26.1 | 27.5 | top |  |
| 71 | Fists of The Five Thunders (227022) | 24.0 |  |  | 1.5 | 25.5 | 27.4 | 25.5 | 24.8 | 23.8 | 25.6 | 26.7 | set partner |  |
| 75 | Dreadmist Wraps (16705) | 11.4 |  |  | 1.9 | 13.4 | 26.8 | 13.4 | 13.3 | 13.3 | 13.7 | 14.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Spiritcaller Gauntlets (273937) | 23.9 |  |  | 0.5 | 24.4 | 26.8 | 24.4 | 23.5 | 23.4 | 24.6 | 25.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 79 | Bloodmail Gauntlets (14615) | 23.0 |  |  | 1.8 | 24.8 | 26.4 | 24.8 | 24.0 | 23.0 | 24.9 | 26.0 | set partner |  |
| 107 | Grasp of The Five Thunders (227014) | 18.9 |  |  | 1.5 | 20.5 | 22.4 | 20.5 | 19.5 | 19.3 | 20.5 | 21.4 | set partner |  |
| 113 | Stormshroud Gloves (21278) | 8.5 |  |  | 0.5 | 9.0 | 20.9 | 9.0 | 8.7 | 7.6 | 8.9 | 9.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 128 | Cadaverous Gloves (14640) | 14.7 |  |  | 0.7 | 15.5 | 17.3 | 15.5 | 14.7 | 14.8 | 15.6 | 16.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 147 | Magister's Gloves (16684) | 10.6 |  |  | 1.9 | 12.5 | 13.8 | 12.5 | 12.5 | 12.4 | 12.7 | 13.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Devout Gloves (16692) | 9.6 |  |  | 1.9 | 11.5 | 12.7 | 11.5 | 11.5 | 11.4 | 11.7 | 12.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Wildheart Gloves (16717) | 7.1 |  |  | 2.7 | 9.8 | 10.2 | 9.8 | 9.4 | 9.1 | 9.7 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (44 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 32.6 |  |  |  | 32.6 | 36.9 | 32.6 | 44.5 | 42.4 | 54.2 | 77.3 | top, current | yes |
| 2 | Blackmaw Chain Belt (280067) | 24.3 |  |  |  | 24.3 | 27.9 | 24.3 | 28.7 | 31.6 | 38.0 | 53.8 | top, guide |  |
| 3 | Darklash Girdle (278951) | 35.2 |  |  |  | 35.2 | 38.3 | 35.2 | 37.7 | 38.5 | 43.4 | 53.8 | top |  |
| 4 | Belt of Endless Marches (278256) | 29.0 |  |  |  | 29.0 | 31.9 | 29.0 | 32.0 | 34.0 | 38.9 | 50.5 | top |  |
| 5 | Veilpiercer Girdle (280070) | 20.0 |  |  |  | 20.0 | 22.7 | 20.0 | 27.2 | 24.7 | 32.0 | 44.8 | top |  |
| 6 | Vosh'gajin's Strand (13962) | 16.2 |  |  |  | 16.2 | 18.1 | 16.2 | 23.2 | 21.4 | 29.4 | 43.6 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 30.3 |  |  |  | 30.3 | 43.3 | 30.3 | 28.9 | 29.1 | 30.6 | 32.3 | top |  |
| 8 | Lover's Guile (278965) | 25.1 |  |  |  | 25.1 | 42.8 | 25.1 | 27.7 | 29.7 | 33.3 | 43.2 | top |  |
| 9 | Waistband of Ala'ro (278320) | 27.2 |  |  |  | 27.2 | 42.5 | 27.2 | 26.3 | 26.4 | 27.5 | 29.2 | top |  |
| 10 | Moonsplitter Cord (278308) | 20.6 |  |  |  | 20.6 | 33.8 | 20.6 | 24.2 | 24.8 | 29.4 | 39.2 | top |  |
| 11 | Nagmara's Whipping Belt (11866) | 18.3 |  |  |  | 18.3 | 20.8 | 18.3 | 24.3 | 21.2 | 27.4 | 37.1 | top |  |
| 12 | Scalegut Belt (275617) | 24.3 |  |  |  | 24.3 | 27.4 | 24.3 | 25.5 | 26.8 | 29.8 | 36.9 | top, guide |  |
| 13 | Wildkeeper's Cord (278204) | 16.9 |  |  |  | 16.9 | 36.9 | 16.9 | 16.7 | 16.6 | 17.2 | 18.4 | top |  |
| 14 | Sash of the Grand Hunt (22207) | 23.9 |  |  |  | 23.9 | 26.7 | 23.9 | 25.2 | 26.6 | 29.6 | 36.9 | top |  |
| 15 | Belt of the Trickster (22325) | 18.5 |  |  |  | 18.5 | 20.8 | 18.5 | 21.3 | 23.2 | 26.7 | 36.4 | top |  |
| 16 | Girdle of The Five Thunders (227018) | 20.7 |  |  | 1.5 | 22.2 | 36.3 | 22.2 | 21.2 | 21.2 | 22.3 | 23.4 | top |  |
| 17 | Bloodmail Belt (14614) | 23.8 |  |  | 1.8 | 25.6 | 28.2 | 25.6 | 26.4 | 27.5 | 30.2 | 36.1 | top |  |
| 18 | Warpwood Binding (18393) | 24.1 |  |  |  | 24.1 | 25.9 | 24.1 | 25.4 | 25.4 | 28.9 | 35.1 | top, guide |  |
| 19 | Dinosaur Hide Belt (287040) | 23.9 |  |  |  | 23.9 | 26.9 | 23.9 | 24.7 | 26.0 | 28.6 | 35.0 | top |  |
| 20 | Foresight Girdle of the Monkey (13387, suffix 621) | 22.1 |  |  |  | 22.1 | 24.7 | 22.1 | 23.1 | 24.5 | 27.3 | 34.1 | top |  |
| 21 | Marksman's Girdle (22232) | 17.6 |  |  |  | 17.6 | 31.0 | 17.6 | 19.6 | 21.2 | 25.1 | 33.5 | top |  |
| 22 | Masterwork Girdle of the Monkey (10269, suffix 621) | 21.4 |  |  |  | 21.4 | 24.0 | 21.4 | 22.5 | 23.9 | 26.7 | 33.5 | top |  |
| 23 | Starcaller Cord (279489) | 28.7 |  |  |  | 28.7 | 33.4 | 28.7 | 28.5 | 28.0 | 29.5 | 30.7 | top |  |
| 24 | Mercurial Girdle of the Monkey (10154, suffix 621) | 21.3 |  |  |  | 21.3 | 23.9 | 21.3 | 22.4 | 23.8 | 26.6 | 33.4 | top |  |
| 25 | Frostwolf Mail Belt (19088) | 22.6 |  |  |  | 22.6 | 25.0 | 22.6 | 23.5 | 24.5 | 27.1 | 33.0 | top, guide |  |
| 28 | Girdle of Soothing Winds (278295) | 29.4 |  |  |  | 29.4 | 31.9 | 29.4 | 28.8 | 27.7 | 29.5 | 31.2 | top |  |
| 31 | Shadowcraft Belt (16713) | 17.3 |  |  | 1.8 | 19.1 | 21.3 | 19.1 | 20.7 | 21.9 | 24.5 | 31.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Webwoven Sash (278659) | 16.6 |  |  |  | 16.6 | 30.8 | 16.6 | 16.6 | 16.7 | 17.0 | 18.4 | top |  |
| 35 | Belt of Faded Steps (278416) | 27.6 |  |  |  | 27.6 | 29.8 | 27.6 | 26.8 | 25.8 | 27.8 | 29.3 | top |  |
| 43 | Beaststalker's Belt (16680) | 19.1 |  |  | 1.8 | 20.9 | 22.7 | 20.9 | 21.4 | 22.1 | 24.6 | 29.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Grovemender's Cinch (278392) | 26.7 |  |  |  | 26.7 | 28.7 | 26.7 | 26.0 | 24.8 | 26.7 | 27.9 | top |  |
| 47 | Winterhide Cinch (278616) | 25.1 |  |  |  | 25.1 | 28.4 | 25.1 | 25.0 | 22.4 | 25.7 | 27.0 | top |  |
| 58 | Cord of The Five Thunders (227008) | 23.0 |  |  | 1.5 | 24.5 | 26.2 | 24.5 | 24.0 | 22.9 | 24.6 | 25.6 | top |  |
| 72 | Sash of The Five Thunders (227010) | 21.4 |  |  | 1.5 | 23.0 | 24.9 | 23.0 | 22.2 | 21.7 | 23.1 | 24.2 | set partner |  |
| 73 | Defiler's Chain Girdle (20150) | 21.3 |  |  | 1.8 | 23.1 | 24.8 | 23.1 | 22.3 | 21.4 | 23.1 | 24.2 | top |  |
| 74 | Cadaverous Belt (14636) | 15.2 |  |  | 0.7 | 15.9 | 18.4 | 15.9 | 16.8 | 17.7 | 19.8 | 24.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 77 | Defiler's Mail Girdle (20195) | 21.4 |  |  | 1.8 | 23.2 | 24.5 | 23.2 | 22.6 | 21.6 | 23.2 | 24.3 | top |  |
| 88 | Cord of Elements (16673) | 17.5 |  |  | 1.9 | 19.5 | 21.8 | 19.5 | 19.1 | 18.6 | 19.9 | 20.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Defiler's Leather Girdle (20190) | 17.4 |  |  | 1.8 | 19.2 | 20.5 | 19.2 | 18.7 | 17.7 | 19.3 | 20.0 | set partner |  |
| 98 | Defiler's Lizardhide Girdle (20171) | 17.5 |  |  | 1.4 | 18.9 | 19.8 | 18.9 | 18.6 | 17.5 | 18.9 | 19.8 | set partner |  |
| 120 | Wildheart Belt (16716) | 12.9 |  |  | 2.7 | 15.6 | 17.0 | 15.6 | 15.4 | 15.3 | 15.8 | 16.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Dreadmist Belt (16702) | 12.2 |  |  | 1.9 | 14.2 | 16.2 | 14.2 | 14.5 | 14.3 | 14.6 | 15.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Magister's Belt (16685) | 10.7 |  |  | 1.9 | 12.6 | 14.1 | 12.6 | 13.0 | 12.7 | 13.0 | 13.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Devout Belt (16696) | 8.5 |  |  | 1.9 | 10.4 | 11.1 | 10.4 | 10.5 | 10.2 | 10.5 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (49 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 42.1 |  |  |  | 42.1 | 49.0 | 42.1 | 50.5 | 46.5 | 57.9 | 75.3 | top |  |
| 2 | Outrider's Chain Leggings (22673) | 42.6 |  |  |  | 42.6 | 58.6 | 42.6 | 46.4 | 48.3 | 55.6 | 71.1 | top, current |  |
| 3 | Dusksong Dungarees (278294) | 42.8 |  |  |  | 42.8 | 48.3 | 42.8 | 47.1 | 46.2 | 53.1 | 66.7 | top |  |
| 4 | Legguards of the Chromatic Defier (12903) | 40.9 |  |  |  | 40.9 | 45.2 | 40.9 | 44.0 | 46.6 | 52.3 | 66.6 | top, guide |  |
| 5 | Outrider's Leather Pants (22740) | 40.9 |  |  |  | 40.9 | 45.6 | 40.9 | 44.3 | 46.0 | 51.7 | 65.5 | top |  |
| 6 | Leggings of Forgotten Duty (278248) | 35.5 |  |  |  | 35.5 | 40.9 | 35.5 | 44.6 | 38.9 | 49.9 | 65.2 | top |  |
| 7 | Warstrife Leggings (11821) | 28.6 |  |  |  | 28.6 | 33.3 | 28.6 | 36.9 | 36.6 | 45.8 | 65.1 | top |  |
| 8 | Prestor's Stride (278553) | 41.3 |  |  |  | 41.3 | 57.7 | 41.3 | 43.4 | 45.9 | 51.1 | 63.5 | top |  |
| 9 | Leggings of Borrowed Flesh (278436) | 37.1 |  |  |  | 37.1 | 39.4 | 37.1 | 40.4 | 41.6 | 48.5 | 61.5 | top |  |
| 10 | Nightsaber Leggings (279488) | 36.2 |  |  |  | 36.2 | 53.1 | 36.2 | 39.6 | 42.4 | 47.1 | 61.0 | top |  |
| 11 | Leggings of Freedom and Sorrow (270115) | 27.3 |  |  |  | 27.3 | 31.0 | 27.3 | 34.8 | 33.4 | 41.3 | 56.9 | top |  |
| 12 | Tristam Legguards (12964) | 30.0 |  |  |  | 30.0 | 34.6 | 30.0 | 32.5 | 34.9 | 41.1 | 54.5 | top, guide |  |
| 13 | Overgrowth Leggings (279516) | 37.7 |  |  |  | 37.7 | 54.0 | 37.7 | 36.2 | 36.3 | 37.9 | 40.1 | top |  |
| 14 | Cured Staghide Leggings (276339) | 23.8 |  |  |  | 23.8 | 26.9 | 23.8 | 31.7 | 29.7 | 37.9 | 53.2 | top |  |
| 15 | Beaststalker's Pants (16678) | 30.9 |  |  | 1.8 | 32.6 | 35.6 | 32.6 | 35.0 | 36.9 | 42.1 | 53.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Savage Gladiator Leggings (11728) | 33.4 |  |  | 1.7 | 35.1 | 39.1 | 35.1 | 36.2 | 38.0 | 42.0 | 51.0 | top |  |
| 17 | Leggings of Destruction (18524) | 37.9 |  |  |  | 37.9 | 41.4 | 37.9 | 38.8 | 39.1 | 43.2 | 50.9 | top, guide |  |
| 18 | Leggings of the White Summit (278319) | 31.5 |  |  |  | 31.5 | 50.7 | 31.5 | 30.9 | 30.4 | 32.2 | 35.0 | top |  |
| 19 | Spearfisher's Waders (287031) | 24.7 |  |  |  | 24.7 | 27.1 | 24.7 | 28.2 | 30.5 | 36.7 | 50.2 | top |  |
| 20 | Kaldorei Resistance Leggings (278511) | 39.5 |  |  |  | 39.5 | 43.8 | 39.5 | 39.2 | 40.2 | 43.5 | 49.6 | top |  |
| 21 | Masterwork Legplates of the Monkey (10273, suffix 638) | 31.8 |  |  |  | 31.8 | 35.6 | 31.8 | 33.1 | 34.9 | 39.0 | 48.3 | top |  |
| 22 | Plaguehound Leggings (18736) | 24.2 |  |  |  | 24.2 | 39.0 | 24.2 | 27.9 | 30.4 | 35.3 | 48.2 | top |  |
| 23 | Outrider's Lizardhide Pants (22741) | 37.9 |  |  |  | 37.9 | 42.3 | 37.9 | 38.3 | 39.1 | 42.0 | 48.1 | top |  |
| 24 | Spiritcaller Leggings (280954) | 42.6 |  |  | 1.7 | 44.2 | 48.1 | 44.2 | 42.7 | 41.6 | 44.6 | 46.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 25 | Shadowcraft Pants (16709) | 25.1 |  |  | 1.8 | 26.8 | 30.0 | 26.8 | 29.9 | 32.0 | 36.3 | 47.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Dreadspun Legwraps (278934) | 26.8 |  |  |  | 26.8 | 47.3 | 26.8 | 27.6 | 26.4 | 27.0 | 29.7 | top |  |
| 30 | Bloodmail Legguards (14612) | 33.2 |  |  | 1.8 | 35.0 | 38.5 | 35.0 | 35.2 | 36.3 | 39.6 | 45.9 | set partner |  |
| 32 | Spiritcaller Kilt (280960) | 40.4 |  |  | 0.6 | 41.0 | 45.5 | 41.0 | 39.4 | 39.2 | 41.3 | 43.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 33 | Wildweave Pants (278389) | 23.0 |  |  |  | 23.0 | 45.2 | 23.0 | 23.0 | 23.2 | 23.4 | 25.4 | top |  |
| 34 | Kilt of The Five Thunders (227005) | 28.3 |  |  | 1.5 | 29.9 | 44.7 | 29.9 | 28.4 | 28.2 | 29.8 | 31.0 | top |  |
| 35 | Leggings of Ancient Council (278443) | 41.0 |  |  |  | 41.0 | 44.6 | 41.0 | 39.9 | 38.2 | 41.1 | 43.0 | top |  |
| 36 | Spiritcaller Pants (280947) | 40.6 |  |  | 0.5 | 41.1 | 44.6 | 41.1 | 39.7 | 38.5 | 41.4 | 43.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Spiritcaller Leggings (273932) | 37.1 |  |  | 1.7 | 38.8 | 42.1 | 38.8 | 37.5 | 36.5 | 39.2 | 41.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 43 | Outrider's Mail Leggings (22676) | 38.6 |  |  |  | 38.6 | 41.8 | 38.6 | 37.3 | 36.2 | 38.9 | 41.1 | top |  |
| 49 | Legguards of Bitter Cold (278611) | 37.5 |  |  |  | 37.5 | 40.7 | 37.5 | 36.0 | 35.1 | 37.8 | 39.6 | top |  |
| 50 | Kilt of Eternal Devotion (278967) | 37.2 |  |  |  | 37.2 | 40.1 | 37.2 | 35.8 | 34.6 | 37.1 | 38.8 | top |  |
| 57 | Spiritcaller Kilt (276538) | 34.5 |  |  | 0.6 | 35.1 | 39.0 | 35.1 | 33.8 | 33.6 | 35.4 | 37.2 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 62 | Spiritcaller Pants (273936) | 35.0 |  |  | 0.5 | 35.5 | 38.5 | 35.5 | 34.4 | 33.3 | 35.8 | 37.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 64 | Legplates of The Five Thunders (227020) | 32.7 |  |  | 1.5 | 34.2 | 37.7 | 34.2 | 32.6 | 32.7 | 34.4 | 36.0 | set partner |  |
| 96 | Leggings of The Five Thunders (227012) | 28.0 |  |  | 1.5 | 29.6 | 32.4 | 29.6 | 28.1 | 27.9 | 29.6 | 31.0 | set partner |  |
| 97 | Cadaverous Leggings (14638) | 21.9 |  |  | 0.7 | 22.6 | 26.0 | 22.6 | 23.2 | 24.3 | 26.6 | 32.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 101 | Stormshroud Pants (15057) | 15.0 |  |  | 0.5 | 15.6 | 16.2 | 15.6 | 18.3 | 17.5 | 22.7 | 30.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 107 | Defias Enforcer's Legguards (276746) | 14.3 |  |  |  | 14.3 | 27.6 | 14.3 | 16.6 | 18.4 | 21.5 | 29.8 | unvalued: set not in the sim |  |
| 110 | Kilt of Elements (16668) | 24.0 |  |  | 1.9 | 25.9 | 28.9 | 25.9 | 25.0 | 24.3 | 26.2 | 26.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Magister's Leggings (16687) | 14.2 |  |  | 1.9 | 16.1 | 28.6 | 16.1 | 16.0 | 15.9 | 16.3 | 17.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Wildheart Kilt (16719) | 20.6 |  |  | 2.7 | 23.4 | 25.8 | 23.4 | 22.8 | 22.7 | 23.7 | 25.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Dreadmist Leggings (16699) | 16.5 |  |  | 1.9 | 18.5 | 20.7 | 18.5 | 18.4 | 18.3 | 18.8 | 20.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | The Postmaster's Trousers (13389) | 15.9 |  |  | 1.3 | 17.2 | 19.1 | 17.2 | 17.2 | 17.1 | 17.4 | 18.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Devout Skirt (16694) | 14.4 |  |  | 1.9 | 16.3 | 18.1 | 16.3 | 16.2 | 16.1 | 16.5 | 17.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ash Covered Boots (18716) | 21.2 |  |  |  | 21.2 | 24.7 | 21.2 | 27.6 | 29.1 | 36.4 | 53.5 | top |  |
| 2 | Pulsewalker Boots (278919) | 33.0 |  |  |  | 33.0 | 36.0 | 33.0 | 35.4 | 36.4 | 41.8 | 52.7 | top, current |  |
| 3 | Stillwater Striders (278930) | 29.7 |  |  |  | 29.7 | 32.9 | 29.7 | 33.3 | 34.6 | 39.6 | 51.6 | top |  |
| 4 | Boots of Emerald Lightning (278444) | 32.4 |  |  |  | 32.4 | 49.8 | 32.4 | 34.2 | 36.0 | 40.4 | 50.3 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 25.9 |  |  |  | 25.9 | 29.1 | 25.9 | 29.7 | 32.3 | 37.2 | 50.3 | top |  |
| 6 | Foreststalker Treads (278480) | 29.4 |  |  |  | 29.4 | 32.6 | 29.4 | 32.3 | 33.2 | 37.5 | 47.8 | top |  |
| 7 | Summitrider Footpads (278274) | 21.6 |  |  |  | 21.6 | 47.0 | 21.6 | 21.2 | 21.2 | 21.9 | 23.6 | top |  |
| 8 | Ashleaf Treads (278409) | 28.4 |  |  |  | 28.4 | 46.9 | 28.4 | 33.4 | 31.0 | 36.9 | 46.8 | top |  |
| 9 | Drudge Boots (21532) | 28.9 |  |  |  | 28.9 | 32.5 | 28.9 | 30.7 | 32.2 | 35.9 | 44.4 | top |  |
| 10 | Beaststalker's Boots (16675) | 24.8 |  |  | 1.8 | 26.6 | 29.2 | 26.6 | 28.5 | 30.3 | 34.3 | 43.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Defiler's Chain Greaves (20154) | 27.9 |  |  | 1.8 | 29.6 | 32.8 | 29.6 | 30.7 | 32.1 | 35.3 | 42.8 | top, guide |  |
| 12 | Defiler's Mail Greaves (20199) | 27.9 |  |  | 1.8 | 29.6 | 32.8 | 29.6 | 30.7 | 32.1 | 35.3 | 42.8 | top |  |
| 13 | Wind Dancer Boots (13260) | 17.6 |  |  |  | 17.6 | 19.7 | 17.6 | 20.9 | 23.0 | 29.0 | 41.7 | top |  |
| 14 | Boots of Ferocity (22472) | 21.8 |  |  |  | 21.8 | 24.6 | 21.8 | 26.8 | 25.5 | 31.2 | 41.7 | top |  |
| 15 | Timmy's Galoshes (13402) | 26.1 |  |  |  | 26.1 | 28.8 | 26.1 | 27.6 | 29.1 | 32.8 | 41.0 | top, guide |  |
| 16 | Savage Gladiator Greaves (11731) | 25.5 |  |  | 1.7 | 27.1 | 30.1 | 27.1 | 28.1 | 29.5 | 32.8 | 40.0 | top, guide |  |
| 17 | Swiftdart Battleboots (13284) | 25.3 |  |  |  | 25.3 | 28.0 | 25.3 | 26.8 | 28.2 | 31.6 | 39.5 | top, guide |  |
| 18 | Bloodmail Boots (14616) | 23.2 |  |  | 1.8 | 25.0 | 39.2 | 25.0 | 24.9 | 25.7 | 28.0 | 32.2 | top |  |
| 19 | Mongoose Boots (18506) | 19.9 |  |  |  | 19.9 | 22.3 | 19.9 | 22.8 | 24.7 | 28.5 | 38.5 | top |  |
| 20 | Shadowcraft Boots (16711) | 18.8 |  |  | 1.8 | 20.6 | 26.5 | 20.6 | 23.2 | 25.0 | 28.5 | 37.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Octoclaw Chain Boots (280017) | 27.2 |  |  |  | 27.2 | 30.2 | 27.2 | 27.7 | 28.8 | 31.4 | 37.3 | top |  |
| 22 | Fleetfoot Greaves (11627) | 21.8 |  |  |  | 21.8 | 24.0 | 21.8 | 23.6 | 25.1 | 28.8 | 36.9 | top |  |
| 25 | Defiler's Leather Boots (20186) | 23.3 |  |  | 1.8 | 25.1 | 28.1 | 25.1 | 26.0 | 27.2 | 29.8 | 36.0 | top |  |
| 28 | Spiritcaller Treads (280953) | 31.2 |  |  | 1.7 | 32.9 | 35.4 | 32.9 | 31.7 | 30.5 | 33.0 | 34.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 32 | Windreaver Greaves (13967) | 19.8 |  |  |  | 19.8 | 33.3 | 19.8 | 21.4 | 22.9 | 26.8 | 34.9 | top |  |
| 35 | Spiritcaller Boots (280959) | 30.0 |  |  | 0.6 | 30.5 | 33.9 | 30.5 | 29.3 | 29.2 | 30.7 | 32.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 41 | Greaves of Withering Despair (22240) | 18.8 |  |  |  | 18.8 | 32.7 | 18.8 | 17.8 | 17.8 | 18.8 | 19.7 | top |  |
| 42 | Defiler's Lizardhide Boots (20167) | 23.0 |  |  | 1.4 | 24.4 | 27.2 | 24.4 | 24.8 | 25.7 | 27.6 | 32.3 | set partner |  |
| 46 | Spiritcaller Treads (273935) | 27.5 |  |  | 1.7 | 29.2 | 31.4 | 29.2 | 28.3 | 27.1 | 29.4 | 30.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 48 | Flickerstep Treads (278937) | 28.5 |  |  |  | 28.5 | 31.3 | 28.5 | 26.9 | 27.0 | 28.7 | 30.0 | top |  |
| 49 | Spiritcaller Greaves (280945) | 27.8 |  |  | 0.5 | 28.3 | 31.2 | 28.3 | 27.0 | 26.8 | 28.5 | 29.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 52 | Snowrunners (278656) | 27.4 |  |  |  | 27.4 | 30.5 | 27.4 | 26.2 | 26.2 | 27.5 | 28.9 | top |  |
| 63 | Treads of The Five Thunders (227023) | 25.6 |  |  | 1.5 | 27.1 | 29.8 | 27.1 | 25.9 | 25.8 | 27.2 | 28.5 | top |  |
| 64 | Spiritcaller Boots (276541) | 26.1 |  |  | 0.6 | 26.7 | 29.7 | 26.7 | 25.6 | 25.5 | 26.9 | 28.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 67 | Slippers of The Five Thunders (227007) | 24.9 |  |  | 1.5 | 26.4 | 29.1 | 26.4 | 25.3 | 25.1 | 26.4 | 27.5 | top |  |
| 81 | Spiritcaller Greaves (273939) | 24.1 |  |  | 0.5 | 24.6 | 27.1 | 24.6 | 23.4 | 23.3 | 24.7 | 26.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 93 | Boots of Elements (16670) | 16.8 |  |  | 1.9 | 18.7 | 20.3 | 18.7 | 18.9 | 19.3 | 21.8 | 25.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Greaves of The Five Thunders (227015) | 21.6 |  |  | 1.5 | 23.2 | 25.3 | 23.2 | 22.0 | 21.8 | 23.2 | 24.2 | set partner |  |
| 98 | Cadaverous Walkers (14641) | 20.3 |  |  | 0.7 | 21.1 | 23.9 | 21.1 | 20.2 | 20.6 | 21.4 | 23.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 129 | Dreadmist Sandals (16704) | 15.1 |  |  | 1.9 | 17.0 | 19.3 | 17.0 | 16.9 | 17.1 | 17.4 | 19.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Defias Enforcer's Prowlers (287021) | 16.0 |  |  |  | 16.0 | 18.4 | 16.0 | 15.5 | 15.8 | 16.4 | 17.8 | unvalued: set not in the sim |  |
| 144 | The Postmaster's Treads (13391) | 14.7 |  |  | 1.3 | 16.0 | 18.0 | 16.0 | 16.0 | 16.1 | 16.3 | 17.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 148 | Wildheart Boots (16715) | 13.2 |  |  | 2.7 | 15.9 | 17.4 | 15.9 | 15.5 | 15.4 | 16.0 | 17.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Magister's Boots (16682) | 10.6 |  |  | 1.9 | 12.5 | 13.7 | 12.5 | 12.5 | 12.3 | 12.6 | 13.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Stormcloth Boots (10039) | 11.6 |  |  |  | 11.6 | 13.7 | 11.6 | 11.6 | 11.7 | 11.9 | 12.8 | unvalued: set not in the sim |  |
| 168 | Devout Sandals (16691) | 10.3 |  |  | 1.9 | 12.2 | 13.5 | 12.2 | 12.1 | 12.0 | 12.4 | 13.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (48 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 19.6 |  |  |  | 19.6 | 24.0 | 19.6 | 25.5 | 21.1 | 28.2 | 37.3 | top, current |  |
| 2 | Nordrassil's Ward (279518) | 19.6 |  |  |  | 19.6 | 22.5 | 19.6 | 25.0 | 22.3 | 27.9 | 37.0 | top |  |
| 3 | Drakeclaw Band of Eluding (10795, suffix 1769) | 7.1 |  |  |  | 7.1 | 8.7 | 7.1 | 14.0 | 14.5 | 21.2 | 36.1 | top |  |
| 3 | Drakeclaw Band of the Monkey (10795, suffix 610) | 11.6 |  |  |  | 11.6 | 13.4 | 11.6 | 15.9 | 15.3 | 19.1 | 27.4 | top |  |
| 3 | Drakeclaw Band of the Monkey (10795, suffix 609) | 11.4 |  |  |  | 11.4 | 13.2 | 11.4 | 15.9 | 15.4 | 19.3 | 27.9 | top |  |
| 4 | The Uncertain Circle (278945) | 19.1 |  |  |  | 19.1 | 22.9 | 19.1 | 22.2 | 22.4 | 27.0 | 36.0 | top, current |  |
| 5 | Watcher's Signet of Vigilance (275980) | 17.9 |  |  |  | 17.9 | 21.9 | 17.9 | 23.8 | 19.3 | 26.4 | 35.2 | top, guide |  |
| 6 | Basaltus' Seal (278269) | 14.4 |  |  |  | 14.4 | 16.4 | 14.4 | 18.9 | 16.9 | 24.7 | 32.8 | top |  |
| 7 | Gloomrunner's Ring (278426) | 12.8 |  |  |  | 12.8 | 32.7 | 12.8 | 14.8 | 16.1 | 17.9 | 24.3 | top |  |
| 8 | Tracker's Signet of Vigilance (275975) | 16.2 |  |  |  | 16.2 | 19.9 | 16.2 | 21.4 | 17.2 | 23.7 | 31.4 | top, guide |  |
| 9 | Ring of Awareness (272409) | 12.1 |  |  |  | 12.1 | 14.0 | 12.1 | 18.6 | 15.4 | 21.2 | 30.6 | top |  |
| 10 | Band of Fallen Ambition (280212) | 8.7 |  |  |  | 8.7 | 28.8 | 8.7 | 10.7 | 11.8 | 13.9 | 19.6 | top |  |
| 11 | Signet of Darkhallow (278981) | 10.9 |  |  |  | 10.9 | 28.1 | 10.9 | 11.9 | 11.4 | 11.8 | 12.3 | top |  |
| 12 | Prismatic Band of Eluding (12017, suffix 1772) | 5.3 |  |  |  | 5.3 | 6.6 | 5.3 | 9.5 | 11.6 | 15.9 | 27.4 | top |  |
| 13 | Band of the Steadfast Hero (22331) | 12.0 |  |  |  | 12.0 | 13.9 | 12.0 | 17.0 | 14.7 | 19.2 | 26.8 | top |  |
| 14 | Ring of Root and Star (278506) | 16.9 |  |  |  | 16.9 | 20.8 | 16.9 | 19.8 | 16.6 | 21.5 | 26.4 | top |  |
| 15 | Jungle Ring of Eluding (12016, suffix 1771) | 4.9 |  |  |  | 4.9 | 6.2 | 4.9 | 9.0 | 11.0 | 15.1 | 26.3 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 13.4 |  |  |  | 13.4 | 16.6 | 13.4 | 17.8 | 13.9 | 19.8 | 26.1 | top |  |
| 17 | Ezra's Seal of Authenticity (276396) | 10.9 |  |  |  | 10.9 | 13.1 | 10.9 | 14.5 | 14.4 | 17.9 | 25.8 | top |  |
| 18 | Warden's Signet of Ferocity (275981) | 11.4 |  |  |  | 11.4 | 25.4 | 11.4 | 11.4 | 11.8 | 11.9 | 13.2 | top |  |
| 19 | Purified Loop (278927) | 12.1 |  |  |  | 12.1 | 13.9 | 12.1 | 16.5 | 14.5 | 18.3 | 25.1 | top |  |
| 20 | Dark Iron Ring of Eluding (11945, suffix 1766) | 4.5 |  |  |  | 4.5 | 5.7 | 4.5 | 8.4 | 10.3 | 14.4 | 25.1 | top |  |
| 21 | Arctic Ring of Eluding (12014, suffix 1766) | 4.5 |  |  |  | 4.5 | 5.7 | 4.5 | 8.4 | 10.3 | 14.4 | 25.1 | top |  |
| 22 | Swamp Ring of Eluding (12015, suffix 1766) | 4.5 |  |  |  | 4.5 | 5.7 | 4.5 | 8.4 | 10.3 | 14.4 | 25.1 | top |  |
| 23 | Ring of Demonic Potency (18315) | 9.5 |  |  |  | 9.5 | 11.1 | 9.5 | 14.6 | 12.2 | 16.6 | 24.1 | top |  |
| 24 | Innervating Band (18701) | 11.3 |  |  |  | 11.3 | 13.1 | 11.3 | 13.7 | 15.0 | 17.1 | 24.0 | top |  |
| 25 | Band of the Bound Wyrm (278395) | 7.1 |  |  |  | 7.1 | 23.9 | 7.1 | 7.2 | 7.3 | 7.3 | 8.0 | top |  |
| 26 | Cutthroat's Signet (272408) | 10.3 |  |  |  | 10.3 | 23.8 | 10.3 | 12.5 | 13.8 | 15.7 | 22.1 | top, guide |  |
| 27 | Watcher's Signet of Ferocity (275976) | 9.9 |  |  |  | 9.9 | 23.6 | 9.9 | 9.9 | 10.2 | 10.2 | 11.4 | top |  |
| 28 | Don Julio's Band (19325) | 10.5 |  |  |  | 10.5 | 23.4 | 10.5 | 10.9 | 10.1 | 10.8 | 11.9 | top |  |
| 29 | Nighthunt Signet (278547) | 14.7 |  |  |  | 14.7 | 16.9 | 14.7 | 16.3 | 17.1 | 18.4 | 23.0 | top |  |
| 37 | Ring of Last Light (278311) | 11.6 |  |  |  | 11.6 | 22.2 | 11.6 | 11.9 | 11.1 | 11.9 | 13.0 | top |  |
| 38 | Myrmidon's Signet (2246) | 14.6 |  |  |  | 14.6 | 17.0 | 14.6 | 15.7 | 16.6 | 17.7 | 22.1 | top, guide |  |
| 39 | Naglering (11669) | 11.1 | 0.3 |  |  | 11.4 | 13.0 | 11.4 | 14.7 | 13.0 | 16.4 | 22.0 | top |  |
| 40 | Tracker's Signet of Ferocity (275972) | 8.2 |  |  |  | 8.2 | 21.6 | 8.2 | 8.3 | 8.5 | 8.6 | 9.5 | top |  |
| 48 | Legionnaire's Band (19510) | 11.3 |  |  |  | 11.3 | 13.0 | 11.3 | 12.9 | 14.0 | 15.6 | 20.8 | top |  |
| 49 | Venomvessel Ring (280015) | 6.4 |  |  |  | 6.4 | 20.7 | 6.4 | 6.5 | 6.6 | 6.7 | 7.7 | top |  |
| 50 | Initiate's Signet of Ferocity (275968) | 7.3 |  |  |  | 7.3 | 20.6 | 7.3 | 7.4 | 7.6 | 7.6 | 8.5 | top |  |
| 52 | Rune Band of Wizardry (22339) | 6.3 |  |  |  | 6.3 | 19.6 | 6.3 | 6.4 | 6.6 | 6.5 | 7.2 | top |  |
| 55 | Blackstone Ring (17713) | 5.1 |  |  |  | 5.1 | 17.9 | 5.1 | 5.1 | 5.2 | 5.2 | 5.8 | top |  |
| 56 | Band of the Better Half (284716) | 14.3 |  |  |  | 14.3 | 17.7 | 14.3 | 14.2 | 12.2 | 15.0 | 15.7 | top |  |
| 57 | Band of Flesh (13373) | 13.2 |  |  |  | 13.2 | 15.4 | 13.2 | 13.5 | 14.1 | 14.8 | 17.4 | top |  |
| 62 | Warden's Signet of Brilliance (275982) | 14.1 |  |  |  | 14.1 | 15.8 | 14.1 | 14.7 | 13.7 | 14.5 | 15.8 | top |  |
| 65 | Ring of Feral Hunger (279512) | 13.1 |  |  |  | 13.1 | 15.1 | 13.1 | 13.3 | 13.4 | 13.5 | 14.6 | top |  |
| 67 | Ouroboros Ring (260216) | 13.1 |  |  |  | 13.1 | 14.9 | 13.1 | 12.5 | 12.8 | 13.4 | 14.6 | top |  |
| 69 | Dragonslayer's Signet (18403) | 13.0 |  |  |  | 13.0 | 14.1 | 13.0 | 13.6 | 12.7 | 13.3 | 14.6 | top |  |
| 112 | The Postmaster's Seal (13392) | 6.3 |  |  | 1.3 | 7.5 | 8.6 | 7.5 | 7.7 | 7.6 | 7.7 | 8.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 5.9 |  |  |  | 5.9 | 7.3 | 5.9 | 14.8 | 13.4 | 21.3 | 37.1 | top |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 3.2 |  |  |  | 3.2 | 5.0 | 3.2 | 8.9 | 11.7 | 17.8 | 33.6 | top, guide: unmodelled use |  |
| 3 | Defender's Grip Stabilizer (272440) | 7.1 |  |  |  | 7.1 | 8.0 | 7.1 | 16.4 | 11.6 | 19.8 | 32.0 | top, guide |  |
| 4 | Seed of Eternity (278208) | 11.2 |  |  |  | 11.2 | 13.0 | 11.2 | 18.4 | 14.9 | 21.2 | 31.5 | top |  |
| 5 | The Lion Horn of Stormwind (14557) | 4.4 | 4.4 |  |  | 8.7 | 9.3 | 8.7 | 14.5 | 11.5 | 16.5 | 24.0 | top |  |
| 6 | Smotts' Compass (4130) | 1.6 |  |  |  | 1.6 | 2.5 | 1.6 | 4.5 | 5.8 | 8.9 | 16.8 | top |  |
| 7 | Mark of Tyranny (13966) | 1.6 |  |  |  | 1.6 | 2.5 | 1.6 | 4.5 | 5.8 | 8.9 | 16.8 | top, guide |  |
| 8 | Frostwolf Insignia Rank 3 (17906) | 1.6 |  |  |  | 1.6 | 2.5 | 1.6 | 4.5 | 5.8 | 8.9 | 16.8 | top, unvalued: unmodelled use |  |
| 9 | Frostwolf Insignia Rank 4 (17907) | 1.6 |  |  |  | 1.6 | 2.5 | 1.6 | 4.5 | 5.8 | 8.9 | 16.8 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 5 (17908) | 1.6 |  |  |  | 1.6 | 2.5 | 1.6 | 4.5 | 5.8 | 8.9 | 16.8 | top, unvalued: unmodelled use |  |
| 11 | Arena Grand Master (19024) | 1.6 |  |  |  | 1.6 | 2.5 | 1.6 | 4.5 | 5.8 | 8.9 | 16.8 | top, unvalued: unmodelled use |  |
| 12 | Prism of Duality (278304) | 0.0 | 0.9 |  |  | 0.9 | 15.2 | 0.9 | 0.9 | 0.9 | 0.9 | 0.9 | top |  |
| 13 | Fingerbreaker Stamp (276743) | 3.3 |  |  |  | 3.3 | 3.7 | 3.3 | 7.6 | 5.3 | 9.1 | 14.8 | top |  |
| 14 | Demon's Blood (10779) | 5.2 |  |  |  | 5.2 | 5.3 | 5.2 | 8.9 | 7.0 | 8.8 | 13.5 | top |  |
| 15 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 13.1 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 16 | The Hanging Thread (278939) | 11.2 |  |  |  | 11.2 | 12.5 | 11.2 | 12.0 | 11.9 | 11.2 | 13.0 | top |  |
| 17 | Smolderweb's Eye (13213) | 0.3 |  |  |  | 0.3 | 12.2 | 0.3 | 0.3 | 0.3 | 0.4 | 0.3 | top |  |
| 18 | Cannonball Runner (13382) | 0.0 | 5.5 |  |  | 5.5 | 11.5 | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | top |  |
| 19 | Adaptive Combat Assistant (272437) | 4.8 | 4.3 |  |  | 9.2 | 11.0 | 9.2 | 9.2 | 7.2 | 9.5 | 9.3 | top |  |
| 20 | Force of Will (11810) | 2.2 | 0.8 |  |  | 3.0 | 3.3 | 3.0 | 5.9 | 4.4 | 6.9 | 10.6 | top |  |
| 21 | Chained Essence of Eranikus (10455) | 0.0 | 9.8 |  |  | 9.8 | 9.8 | 9.8 | 9.8 | 9.8 | 9.8 | 9.8 | top, current |  |
| 22 | Rune of the Guard Captain (19120) | 1.1 |  |  |  | 1.1 | 9.6 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top |  |
| 23 | Scalding Flamehoof (280074) | 5.4 |  |  |  | 5.4 | 6.1 | 5.4 | 6.0 | 6.4 | 7.0 | 9.0 | top |  |
| 24 | Shen'dralar Relic (277559) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 7.5 | 7.8 | 7.3 | 8.8 | top |  |
| 25 | Relentless Raider's Seal (272060) | 6.9 |  |  |  | 6.9 | 8.0 | 6.9 | 7.1 | 7.3 | 7.1 | 8.3 | top |  |
| 26 | Defiler's Talisman (20072) | 6.9 |  |  |  | 6.9 | 8.2 | 6.9 | 6.9 | 7.2 | 7.2 | 8.3 | top, unvalued: unmodelled use |  |
| 27 | Blackhand's Breadth (13965) | 3.7 | 3.1 |  |  | 6.8 | 6.5 | 6.8 | 7.2 | 6.1 | 6.8 | 7.0 | top, current |  |
| 28 | Darkspear Voodoo Seal (272061) | 5.8 |  |  |  | 5.8 | 6.8 | 5.8 | 5.9 | 6.0 | 6.1 | 7.0 | top |  |
| 29 | Defiler's Talisman (21115) | 5.7 |  |  |  | 5.7 | 6.8 | 5.7 | 5.8 | 6.0 | 6.0 | 6.9 | top, unvalued: unmodelled use |  |
| 30 | Right Tusk of Umbrinoth (280573) | 4.8 |  |  |  | 4.8 | 6.7 | 4.8 | 4.9 | 2.8 | 5.1 | 4.9 | top |  |
| 31 | Darkmoon Card: Heroism (19287) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top |  |
| 32 | Guardian Talisman (1490) | 5.1 |  |  |  | 5.1 | 6.1 | 5.1 | 5.2 | 5.4 | 5.4 | 6.2 | top |  |
| 33 | Mark of the Chosen (17774) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | 5.9 | 5.9 | 5.9 | 5.9 | top, current |  |
| 34 | Ultra-Flash Shadow Reflector (18639) | 4.0 |  |  |  | 4.0 | 3.8 | 4.0 | 5.1 | 4.6 | 3.7 | 4.9 | unvalued: unmodelled use |  |
| 60 | Vigilance Charm (18370) | 1.8 |  |  |  | 1.8 | 2.0 | 1.8 | 1.8 | 1.8 | 1.9 | 1.9 | guide |  |
| 70 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.7 | 0.7 | 0.8 | 0.7 | 0.9 | 0.8 | unvalued: unmodelled use |  |
| 75 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.3 | 0.0 | 0.3 | unvalued: unmodelled use |  |
| 79 | Ankh of Life (1713) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.1 | 0.2 | 0.1 | unvalued: unmodelled use |  |
| 81 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (37 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 157.1 |  |  | 157.1 | 157.1 | 157.1 | 157.1 | 157.1 | 157.1 | 157.1 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 10.9 | 12.3 | 62.6 |  | 85.8 | 87.5 | 85.8 | 88.0 | 89.3 | 91.2 | 97.7 | top |  |
| 3 | Stormwraith's Talon (278220) | 15.4 |  | 58.4 |  | 73.8 | 77.0 | 73.8 | 75.0 | 73.1 | 76.6 | 79.9 | top |  |
| 4 | Bandalar's Grasp (278209) | 19.7 |  | 40.6 |  | 60.3 | 77.2 | 60.3 | 61.1 | 60.4 | 60.4 | 61.0 | top |  |
| 5 | Greenhammer (279261) | 10.1 |  | 51.5 |  | 61.6 | 75.3 | 61.6 | 62.9 | 63.8 | 64.9 | 69.2 | top, guide |  |
| 6 | Deathbringer (17068) | 0.0 | 8.9 | 65.9 |  | 74.8 | 74.8 | 74.8 | 74.8 | 74.8 | 74.8 | 74.8 | top |  |
| 7 | Dreadmire Hatchet (278227) | 6.2 |  | 64.6 |  | 70.8 | 71.8 | 70.8 | 70.8 | 70.9 | 71.1 | 71.7 | top |  |
| 8 | Deepscar Knucklebreaker (278555) | 6.2 |  | 64.9 |  | 71.0 | 71.6 | 71.0 | 71.2 | 70.8 | 71.2 | 71.7 | top |  |
| 9 | Ironfoe (11684) | 0.0 | 24.9 | 45.3 |  | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | 70.2 | top, guide |  |
| 10 | Bagh Nakh (250618) | 8.2 |  | 50.7 |  | 59.0 | 60.2 | 59.0 | 61.0 | 62.1 | 63.9 | 69.6 | top |  |
| 11 | The Tangleclaw (278668) | 23.7 |  | 38.8 |  | 62.6 | 68.1 | 62.6 | 64.2 | 63.1 | 63.5 | 63.8 | top |  |
| 12 | Secare'alas, Edge of Shattering Skies (278461) | 4.6 | 5.2 | 39.5 |  | 49.3 | 65.6 | 49.3 | 49.3 | 49.5 | 49.5 | 50.2 | top |  |
| 13 | Deceit (228162) | 6.7 |  | 42.0 |  | 48.7 | 50.6 | 48.7 | 51.6 | 53.2 | 56.3 | 65.0 | top |  |
| 14 | Edge of Obsession (278670) | 9.2 |  | 43.4 |  | 52.6 | 53.9 | 52.6 | 54.7 | 56.0 | 57.9 | 64.1 | top |  |
| 15 | Beastbreaker (278222) | 5.5 |  | 57.0 |  | 62.5 | 63.5 | 62.5 | 62.5 | 62.7 | 62.7 | 63.3 | top |  |
| 16 | Eskhandar's Right Claw (18203) | 0.0 | 8.3 | 53.9 | 1.2 | 63.3 | 63.3 | 63.3 | 63.3 | 63.3 | 63.3 | 63.3 | top |  |
| 17 | Bone Slicing Hatchet (18737) | 8.2 |  | 40.2 |  | 48.4 | 49.6 | 48.4 | 50.4 | 51.5 | 53.3 | 59.0 | top |  |
| 18 | Riftbite (278665) | 0.0 |  | 57.5 |  | 57.5 | 57.5 | 57.5 | 57.5 | 57.5 | 57.5 | 57.5 | top |  |
| 19 | Hurley's Tankard (18044) | 9.0 |  | 40.9 |  | 49.8 | 51.4 | 49.8 | 50.6 | 51.3 | 52.0 | 55.1 | top |  |
| 20 | Well Balanced Axe (18347) | 9.7 |  | 35.7 |  | 45.4 | 46.9 | 45.4 | 47.1 | 48.2 | 49.7 | 54.9 | top |  |
| 21 | Darkspear Skirmisher's Bludgeon (272091) | 8.3 |  | 44.5 |  | 52.8 | 54.4 | 52.8 | 52.9 | 53.2 | 53.2 | 54.4 | top |  |
| 22 | Matron's Call (278551) | 16.3 |  | 35.0 |  | 51.2 | 54.2 | 51.2 | 51.8 | 51.4 | 51.5 | 52.3 | top |  |
| 23 | Mastersmith's Hammer (18048) | 17.0 |  | 21.4 |  | 38.4 | 53.6 | 38.4 | 39.0 | 38.6 | 38.7 | 39.6 | top |  |
| 24 | Mass of McGowan (13006) | 7.5 |  | 44.2 |  | 51.7 | 53.0 | 51.7 | 51.7 | 51.9 | 52.0 | 53.0 | top |  |
| 25 | Cinderedge Crescent (280029) | 8.7 |  | 42.9 |  | 51.6 | 52.7 | 51.6 | 51.8 | 51.5 | 51.8 | 52.8 | top |  |
| 29 | Frostbite (19103) | 2.7 |  | 48.7 |  | 51.4 | 51.7 | 51.4 | 51.3 | 51.3 | 51.5 | 51.5 | top |  |
| 37 | Hand of Edward the Odd (2243) | 17.3 | -0.3 | 28.5 |  | 45.5 | 48.5 | 45.5 | 46.4 | 45.4 | 45.5 | 45.5 | guide |  |
| 78 | Masterwork Stormhammer (12794) | 0.0 | 3.6 | 35.7 |  | 39.3 | 39.3 | 39.3 | 39.3 | 39.3 | 39.3 | 39.3 | guide |  |
| 81 | Demonfork (12621) | 0.0 |  | 38.7 |  | 38.7 | 38.7 | 38.7 | 38.7 | 38.7 | 38.7 | 38.7 | unvalued: unmodelled chance on hit |  |
| 90 | Fist of Stone (17733) | 6.4 |  | 28.6 |  | 34.9 | 36.2 | 34.9 | 35.0 | 35.2 | 35.2 | 36.2 | unvalued: unmodelled chance on hit |  |
| 91 | Hurd Smasher (13198) | 0.0 |  | 35.8 |  | 35.8 | 35.8 | 35.8 | 35.8 | 35.8 | 35.8 | 35.8 | unvalued: unmodelled chance on hit |  |
| 100 | Serenity (12781) | 0.0 |  | 33.7 |  | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | 33.7 | unvalued: unmodelled chance on hit |  |
| 116 | Fist of the Damned (10804) | 1.1 |  | 26.2 |  | 27.3 | 27.5 | 27.3 | 28.8 | 28.0 | 29.3 | 31.1 | unvalued: unmodelled chance on hit |  |
| 120 | Fist of Stone (17943) | 1.8 |  | 28.1 |  | 29.8 | 29.9 | 29.8 | 29.6 | 29.6 | 29.8 | 29.8 | unvalued: unmodelled chance on hit |  |
| 153 | Keris of Zul'Serak (12582) | 0.0 | 0.8 | 18.4 |  | 19.2 | 19.2 | 19.2 | 19.2 | 19.2 | 19.2 | 19.2 | guide |  |
| 170 | Enchanted Azsharite Felbane Dagger (10697) | 1.5 |  | 9.4 |  | 10.9 | 11.1 | 10.9 | 10.8 | 10.8 | 10.9 | 10.9 | unvalued: unmodelled use |  |
| 171 | Julie's Dagger (6660) | 0.0 |  | 9.3 |  | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | unvalued: unmodelled chance on hit |  |

## offhand (60 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 124.1 |  |  |  | 124.1 | 132.7 | 124.1 | 117.8 | 116.3 | 142.5 | 159.2 | top, top shield |  |
| 2 | Bulwark of Lost Seasons (278216) | 129.8 |  |  |  | 129.8 | 137.9 | 129.8 | 121.0 | 117.4 | 143.1 | 153.8 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 129.3 |  |  |  | 129.3 | 149.1 | 129.3 | 115.0 | 114.1 | 134.7 | 137.8 | top, top shield, current |  |
| 4 | Masterwork Shield of Blocking (10271, suffix 1678) | 82.9 |  |  |  | 82.9 | 89.9 | 82.9 | 76.5 | 76.3 | 117.7 | 147.0 | top, top shield |  |
| 4 | Masterwork Shield of the Defender (10271, suffix 990423) | 98.2 |  |  |  | 98.2 | 104.5 | 98.2 | 90.3 | 88.3 | 106.7 | 113.1 | top |  |
| 4 | Masterwork Shield of the Monkey (10271, suffix 612) | 98.4 |  |  |  | 98.4 | 104.6 | 98.4 | 89.3 | 89.7 | 107.0 | 113.9 | top |  |
| 5 | Hyperion Shield of Blocking (10367, suffix 1678) | 82.9 |  |  |  | 82.9 | 89.9 | 82.9 | 76.5 | 76.3 | 117.7 | 147.0 | top, top shield |  |
| 5 | Hyperion Shield of the Defender (10367, suffix 990423) | 98.2 |  |  |  | 98.2 | 104.5 | 98.2 | 90.3 | 88.3 | 106.7 | 113.1 | top |  |
| 5 | Hyperion Shield of the Monkey (10367, suffix 612) | 98.4 |  |  |  | 98.4 | 104.6 | 98.4 | 89.3 | 89.7 | 107.0 | 113.9 | top |  |
| 6 | Exalted Shield of Blocking (14982, suffix 1678) | 82.9 |  |  |  | 82.9 | 89.9 | 82.9 | 76.5 | 76.3 | 117.7 | 147.0 | top, top shield |  |
| 6 | Exalted Shield of the Defender (14982, suffix 990423) | 98.2 |  |  |  | 98.2 | 104.5 | 98.2 | 90.3 | 88.3 | 106.7 | 113.1 | top |  |
| 6 | Exalted Shield of the Monkey (14982, suffix 612) | 98.4 |  |  |  | 98.4 | 104.6 | 98.4 | 89.3 | 89.7 | 107.0 | 113.9 | top |  |
| 7 | Mercurial Guard of Blocking (10158, suffix 1678) | 81.6 |  |  |  | 81.6 | 88.5 | 81.6 | 75.3 | 75.1 | 116.3 | 145.5 | top, top shield |  |
| 8 | Bloodfur Bulwark (280063) | 94.4 |  |  |  | 94.4 | 101.1 | 94.4 | 85.5 | 85.1 | 116.6 | 133.7 | top, top shield |  |
| 9 | Evergreen Shield (279262) | 124.2 |  |  |  | 124.2 | 131.7 | 124.2 | 111.1 | 109.4 | 129.3 | 132.8 | top, top shield, guide |  |
| 10 | Barrier Shield (18499) | 91.8 |  |  |  | 91.8 | 97.5 | 91.8 | 82.6 | 81.9 | 115.3 | 131.8 | top, top shield |  |
| 11 | Draconian Deflector (12602) | 105.5 |  |  |  | 105.5 | 112.0 | 105.5 | 100.9 | 96.7 | 119.8 | 131.7 | top, top shield |  |
| 12 | Demon Guard of Blocking (10366, suffix 1675) | 82.2 |  |  |  | 82.2 | 88.5 | 82.2 | 74.9 | 74.6 | 109.1 | 131.4 | top |  |
| 13 | Heroic Guard of Blocking (15887, suffix 1675) | 81.0 |  |  |  | 81.0 | 87.2 | 81.0 | 73.9 | 73.6 | 107.9 | 130.2 | top |  |
| 14 | Engraved Wall of Blocking (10363, suffix 1674) | 78.4 |  |  |  | 78.4 | 84.5 | 78.4 | 71.6 | 71.3 | 105.0 | 127.3 | top |  |
| 15 | Glorious Shield of Blocking (14973, suffix 1674) | 78.4 |  |  |  | 78.4 | 84.5 | 78.4 | 71.6 | 71.3 | 105.0 | 127.3 | top |  |
| 16 | Emerald Shield of Blocking (10365, suffix 1674) | 77.1 |  |  |  | 77.1 | 83.2 | 77.1 | 70.5 | 70.2 | 103.6 | 125.8 | top |  |
| 17 | The Immovable Object (19321) | 111.2 |  |  |  | 111.2 | 117.7 | 111.2 | 98.8 | 98.2 | 120.2 | 124.4 | top, top shield |  |
| 18 | Ornate Shield of Blocking (10362, suffix 1674) | 75.8 |  |  |  | 75.8 | 81.8 | 75.8 | 69.3 | 69.1 | 102.2 | 124.3 | top |  |
| 19 | Templar Shield of Blocking (10364, suffix 1674) | 75.8 |  |  |  | 75.8 | 81.8 | 75.8 | 69.3 | 69.1 | 102.2 | 124.3 | top |  |
| 20 | Antique Bulwark (281637) | 100.7 |  |  |  | 100.7 | 107.3 | 100.7 | 95.5 | 92.1 | 112.7 | 123.0 | top, top shield |  |
| 23 | Darrowshire Strongguard (14002) | 104.0 |  |  |  | 104.0 | 110.1 | 104.0 | 95.8 | 93.2 | 113.6 | 120.7 | top, top shield |  |
| 28 | Crest of Supremacy (10835) | 97.6 |  |  |  | 97.6 | 103.6 | 97.6 | 91.5 | 89.5 | 108.6 | 117.9 | top |  |
| 29 | Observer's Shield (18485) | 99.5 |  |  |  | 99.5 | 117.0 | 99.5 | 88.2 | 87.5 | 103.8 | 106.1 | top, top shield |  |
| 33 | Raptorscale Bulwark (280014) | 99.8 |  |  |  | 99.8 | 105.4 | 99.8 | 89.8 | 89.6 | 108.9 | 115.3 | top |  |
| 35 | Triumphant Shield of the Defender (15687, suffix 990423) | 98.2 |  |  |  | 98.2 | 104.5 | 98.2 | 90.3 | 88.3 | 106.7 | 113.1 | top |  |
| 35 | Triumphant Shield of the Monkey (15687, suffix 614) | 99.0 |  |  |  | 99.0 | 105.3 | 99.0 | 89.8 | 90.3 | 107.6 | 114.6 | top |  |
| 38 | Intricately Runed Shield (18696) | 101.1 |  |  |  | 101.1 | 106.8 | 101.1 | 89.7 | 89.0 | 109.5 | 113.0 | top |  |
| 39 | Sacred Protector (16998) | 104.9 |  |  |  | 104.9 | 111.4 | 104.9 | 93.4 | 92.9 | 109.5 | 112.6 | top, top shield |  |
| 40 | Skullflame Shield (1168) | 102.6 | 3.1 |  |  | 105.7 | 110.8 | 105.7 | 93.7 | 92.9 | 109.7 | 112.2 | top, top shield, guide |  |
| 43 | Husk of Nerub'enkan (13529) | 100.9 |  |  |  | 100.9 | 106.9 | 100.9 | 90.9 | 89.5 | 107.4 | 111.8 | top |  |
| 44 | Avalanchion's Stony Hide (18673) | 101.4 |  |  |  | 101.4 | 107.7 | 101.4 | 90.2 | 89.8 | 108.0 | 111.7 | top |  |
| 45 | Draconian Aegis of the Legion (22336) | 103.1 |  |  |  | 103.1 | 109.4 | 103.1 | 91.4 | 90.6 | 107.6 | 110.0 | top, top shield |  |
| 46 | Rattlecage Buckler (14528) | 102.9 |  |  |  | 102.9 | 108.6 | 102.9 | 91.8 | 90.9 | 107.2 | 110.0 | top |  |
| 48 | Burrow Barricade (274418) | 101.1 |  |  |  | 101.1 | 107.6 | 101.1 | 89.7 | 89.3 | 105.3 | 108.2 | top |  |
| 49 | Argent Defender (13243) | 100.9 |  |  |  | 100.9 | 107.0 | 100.9 | 89.3 | 88.8 | 105.4 | 108.1 | top |  |
| 50 | Dreadguard's Protector (18756) | 100.7 |  |  |  | 100.7 | 106.6 | 100.7 | 89.0 | 88.3 | 105.2 | 107.4 | top |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 10.8 |  |  |  | 10.8 | 12.6 | 10.8 | 12.6 | 13.7 | 15.2 | 20.6 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 10.8 |  |  |  | 10.8 | 12.6 | 10.8 | 12.6 | 13.7 | 15.2 | 20.6 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 10.8 |  |  |  | 10.8 | 12.6 | 10.8 | 12.6 | 13.7 | 15.2 | 20.6 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 9.8 |  |  |  | 9.8 | 11.4 | 9.8 | 11.4 | 12.4 | 13.8 | 18.7 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 9.8 |  |  |  | 9.8 | 11.4 | 9.8 | 11.4 | 12.4 | 13.8 | 18.7 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 9.8 |  |  |  | 9.8 | 11.4 | 9.8 | 11.4 | 12.4 | 13.8 | 18.7 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 9.8 |  |  |  | 9.8 | 11.4 | 9.8 | 11.4 | 12.4 | 13.8 | 18.7 | top held |  |
| 99 | Tome of Knowledge (13385) | 10.7 |  |  |  | 10.7 | 12.1 | 10.7 | 12.0 | 12.7 | 13.9 | 17.9 | top held |  |
| 100 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 8.8 |  |  |  | 8.8 | 10.3 | 8.8 | 10.3 | 11.2 | 12.4 | 16.9 | top held |  |
| 105 | Arachnidian Branch of the Monkey (15985, suffix 608) | 8.8 |  |  |  | 8.8 | 10.3 | 8.8 | 10.3 | 11.2 | 12.4 | 16.9 | top held |  |
| 109 | Despair's End (278405) | 12.6 |  |  |  | 12.6 | 14.6 | 12.6 | 12.9 | 13.1 | 13.0 | 14.4 | top held |  |
| 110 | Tome of the Darkspear Prophecy (272087) | 12.2 |  |  |  | 12.2 | 14.3 | 12.2 | 12.5 | 12.7 | 12.7 | 14.2 | top held |  |
| 111 | Skull of Burning Shadows (13524) | 2.0 |  |  |  | 2.0 | 13.8 | 2.0 | 2.6 | 2.5 | 1.9 | 2.6 | top held |  |
| 113 | Tome of the Darkspear Prophecy (272088) | 9.8 |  |  |  | 9.8 | 11.5 | 9.8 | 10.0 | 10.3 | 10.2 | 11.5 | top held |  |
| 114 | Brightly Glowing Stone (18523) | 9.7 |  |  |  | 9.7 | 11.5 | 9.7 | 9.8 | 10.0 | 10.1 | 11.3 | top held |  |
| 128 | Furbolg Medicine Pouch (16768) | 5.7 |  |  |  | 5.7 | 6.8 | 5.7 | 5.8 | 6.0 | 6.0 | 6.9 | unvalued: unmodelled use |  |
| 151 | Testament of Hope (13315) | 1.1 |  |  |  | 1.1 | 1.3 | 1.1 | 1.1 | 1.0 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -5.1 |  |  |  | -5.1 | -5.9 | -5.1 | -7.3 | -8.7 | -10.7 | -16.7 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 0.1 |  |  | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

