# Shortlist: shaman_warden_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `31c538d1ccedf25c2435`, in 5m10s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.3% (above 8% hit), Defense 369.0 (below 440 Defense), miss+dodge+parry+block 61.8% (below uncrushable).

Final set: hit 8.3% (above 8% hit), Defense 387.0 (below 440 Defense), miss+dodge+parry+block 63.2% (below uncrushable).

Weights per point (the six largest):

- current: Parry 6.1896, Dodge 6.1113, Expertise 4.9665, Crit 4.4757, MeleeHaste 4.2471, Block -1.1042
- below 8% hit: Hit 13.7316, Dodge 7.7270, Expertise 7.4559, Parry 7.1655, Crit 5.7431, MeleeHaste 5.2275
- above 8% hit: Parry 6.1896, Dodge 6.1113, Expertise 4.9665, Crit 4.4757, MeleeHaste 4.2471, Block -1.1042
- below 440 Defense: Parry 8.0394, Dodge 7.5322, Crit 3.1029, MeleeHaste 3.0199, Expertise 2.2248, Defense 1.2466
- above 440 Defense: Parry 5.7352, Expertise 5.7212, Dodge 5.1439, MeleeHaste 4.8820, Crit 3.9768, Block 1.6476
- below uncrushable: Parry 8.4903, Dodge 8.2522, Expertise 4.6911, MeleeHaste 3.8338, Crit 3.7449, Block 2.3928
- above uncrushable: Parry 15.0802, Dodge 14.9473, Block 7.7943, Expertise 4.9402, Crit 4.2551, MeleeHaste 3.9479

## head (45 of 1924 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 39.9 |  |  |  | 39.9 | 77.2 | 39.9 | 46.4 | 39.6 | 39.9 | 58.4 | top, current |  |
| 2 | Hood of Fractured Halls (278972) | 30.7 |  |  |  | 30.7 | 67.1 | 30.7 | 34.6 | 30.4 | 30.4 | 42.0 | top |  |
| 3 | Mask of Festering Madness (278237) | 29.8 |  |  |  | 29.8 | 62.2 | 29.8 | 35.5 | 30.0 | 29.9 | 46.0 | top |  |
| 4 | Starsong Circlet (278457) | 26.9 |  |  |  | 26.9 | 58.2 | 26.9 | 27.3 | 26.1 | 22.9 | 23.9 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 40.8 |  |  |  | 40.8 | 57.9 | 40.8 | 39.9 | 40.2 | 39.4 | 52.2 | top |  |
| 6 | Spiritcaller Headdress (280963) | 34.4 |  |  | 0.7 | 35.1 | 56.2 | 35.1 | 35.3 | 32.9 | 29.4 | 30.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Howling Peak Helm (279515) | 38.3 |  |  |  | 38.3 | 55.6 | 38.3 | 43.7 | 38.0 | 37.7 | 53.3 | top |  |
| 8 | Mask of the Dreadmother (278936) | 41.5 |  |  |  | 41.5 | 52.3 | 41.5 | 45.7 | 35.7 | 40.3 | 55.1 | top |  |
| 9 | Mask of the Unforgiven (13404) | 22.5 |  |  |  | 22.5 | 53.1 | 22.5 | 21.8 | 18.1 | 20.0 | 24.6 | top |  |
| 10 | Outlaw's Collar (279253) | 38.0 |  |  |  | 38.0 | 52.6 | 38.0 | 40.2 | 36.3 | 34.6 | 47.8 | top |  |
| 11 | Helm of the Murkwatch (278417) | 31.8 |  |  |  | 31.8 | 52.1 | 31.8 | 31.0 | 29.2 | 26.4 | 26.8 | top |  |
| 12 | Roostkeeper's Visage (278273) | 44.1 |  |  |  | 44.1 | 50.5 | 44.1 | 42.9 | 37.1 | 39.8 | 47.9 | top |  |
| 13 | Helm of Narv (2245) | 38.0 |  |  |  | 38.0 | 50.3 | 38.0 | 41.2 | 35.9 | 34.1 | 45.0 | top, guide |  |
| 14 | Spiritcaller Crown (280957) | 40.1 |  |  | 2.2 | 42.2 | 48.8 | 42.2 | 39.1 | 39.5 | 36.5 | 37.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Black Dragonscale Helm (252605) | 32.7 |  |  |  | 32.7 | 48.3 | 32.7 | 35.6 | 33.0 | 33.5 | 45.7 | top |  |
| 16 | Dinofrill Casque (280019) | 35.7 |  |  |  | 35.7 | 48.0 | 35.7 | 37.5 | 33.6 | 32.1 | 42.8 | top, guide |  |
| 17 | Beaststalker's Cap (16677) | 32.7 |  |  | 1.6 | 34.3 | 47.4 | 34.3 | 38.2 | 33.5 | 32.7 | 44.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Backwood Helm (18421) | 32.8 |  |  |  | 32.8 | 46.2 | 32.8 | 35.1 | 31.6 | 31.3 | 42.8 | top, guide |  |
| 19 | Shapeshifter's Helm (270117) | 28.8 |  |  |  | 28.8 | 40.4 | 28.8 | 33.6 | 25.9 | 30.2 | 45.0 | top |  |
| 20 | Helmet of Ten Storms (16947) | 36.9 |  |  |  | 36.9 | 43.2 | 36.9 | 35.1 | 34.5 | 29.8 | 31.4 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Tattered Leather Hood (18698) | 22.0 |  |  |  | 22.0 | 42.5 | 22.0 | 24.0 | 20.9 | 19.1 | 25.3 | top |  |
| 22 | Warbear Helm (252485) | 32.4 |  |  |  | 32.4 | 42.2 | 32.4 | 35.0 | 30.8 | 28.9 | 37.4 | top |  |
| 23 | Triumphant Skullcap of Agility (15684, suffix 370) | 23.4 |  |  |  | 23.4 | 38.9 | 23.4 | 29.0 | 23.6 | 25.9 | 41.9 | top |  |
| 24 | Masterwork Circlet of Agility (10272, suffix 370) | 23.2 |  |  |  | 23.2 | 38.7 | 23.2 | 28.9 | 23.5 | 25.8 | 41.8 | top |  |
| 26 | Coif of The Five Thunders (227002) | 32.0 |  |  | 1.7 | 33.7 | 40.9 | 33.7 | 32.3 | 32.1 | 29.5 | 30.5 | top |  |
| 27 | Savage Gladiator Helm (11729) | 30.6 |  |  | 1.5 | 32.1 | 40.9 | 32.1 | 34.1 | 30.1 | 28.4 | 35.8 | top, guide |  |
| 28 | Face of The Five Thunders (227021) | 33.8 |  |  | 1.7 | 35.5 | 40.7 | 35.5 | 33.4 | 32.8 | 30.5 | 31.3 | top |  |
| 29 | Mercurial Circlet of Agility (10160, suffix 369) | 22.6 |  |  |  | 22.6 | 37.6 | 22.6 | 28.1 | 22.8 | 25.1 | 40.5 | top |  |
| 30 | Magnificent Helmet of Agility (15670, suffix 369) | 22.5 |  |  |  | 22.5 | 37.4 | 22.5 | 27.9 | 22.7 | 24.9 | 40.4 | top |  |
| 31 | Phantomspeaker Mask (278450) | 34.2 |  |  |  | 34.2 | 39.4 | 34.2 | 32.1 | 31.5 | 28.5 | 29.3 | top |  |
| 32 | Shadowcraft Cap (16707) | 25.7 |  |  | 1.6 | 27.4 | 39.1 | 27.4 | 31.4 | 26.9 | 26.7 | 38.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Impenetrable Helmet of Agility (15664, suffix 368) | 21.9 |  |  |  | 21.9 | 36.3 | 21.9 | 27.1 | 22.1 | 24.2 | 39.1 | top |  |
| 34 | Engraved Helm of Agility (10235, suffix 368) | 21.7 |  |  |  | 21.7 | 36.1 | 21.7 | 26.9 | 21.9 | 24.1 | 38.9 | top |  |
| 40 | Crown of Tyranny (13359) | 31.9 |  |  |  | 31.9 | 36.5 | 31.9 | 29.9 | 28.6 | 25.6 | 26.7 | top |  |
| 48 | Crown of The Five Thunders (227013) | 29.4 |  |  | 1.7 | 31.2 | 35.6 | 31.2 | 29.2 | 28.7 | 26.2 | 27.0 | set partner |  |
| 57 | Spiritcaller Helmet (280951) | 30.2 |  |  | 0.4 | 30.6 | 34.1 | 30.6 | 29.8 | 27.9 | 25.1 | 25.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 70 | Coif of Elements (16667) | 25.5 |  |  | 1.9 | 27.4 | 31.0 | 27.4 | 26.8 | 25.7 | 23.8 | 24.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Defias Enforcer's Mask (287019) | 22.3 |  |  |  | 22.3 | 26.8 | 22.3 | 19.3 | 21.5 | 18.3 | 19.0 | unvalued: set not in the sim |  |
| 114 | Dreadmist Mask (16698) | 16.9 |  |  | 1.9 | 18.9 | 21.3 | 18.9 | 18.7 | 18.3 | 16.4 | 16.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Wildheart Cowl (16720) | 16.0 |  |  | 2.8 | 18.8 | 21.1 | 18.8 | 18.5 | 18.1 | 16.6 | 16.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Magister's Crown (16686) | 15.0 |  |  | 1.9 | 17.0 | 19.6 | 17.0 | 16.9 | 16.9 | 15.3 | 15.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Crown (16693) | 14.7 |  |  | 1.9 | 16.6 | 18.9 | 16.6 | 16.5 | 16.3 | 14.5 | 14.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | The Postmaster's Band (13390) | 14.9 |  |  | 1.5 | 16.5 | 18.8 | 16.5 | 16.3 | 16.2 | 14.8 | 14.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 182 | Twilight Cultist Cowl (20408) | 2.4 |  |  |  | 2.4 | 2.7 | 2.4 | 2.3 | 2.1 | 2.0 | 2.0 | unvalued: set not in the sim |  |
| 183 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (43 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 11.0 |  |  |  | 11.0 | 39.5 | 11.0 | 13.6 | 11.3 | 11.3 | 18.3 | top |  |
| 2 | Talisman of Evasion (13177) | 16.3 |  |  |  | 16.3 | 22.6 | 16.3 | 20.4 | 13.2 | 20.7 | 35.7 | top, guide |  |
| 3 | Oath of Elune (278538) | 22.2 |  |  |  | 22.2 | 25.4 | 22.2 | 24.3 | 18.2 | 22.6 | 32.8 | top |  |
| 4 | Skywarden Pendant (278298) | 11.2 |  |  |  | 11.2 | 32.4 | 11.2 | 13.4 | 11.5 | 12.0 | 19.7 | top |  |
| 5 | Locket of Forbidden Love (279498) | 21.3 |  |  |  | 21.3 | 31.2 | 21.3 | 18.7 | 21.5 | 20.0 | 26.9 | top, current | yes |
| 6 | Evil Eye Pendant (18381) | 14.5 |  |  |  | 14.5 | 22.9 | 14.5 | 18.9 | 12.4 | 18.0 | 31.0 | top, guide |  |
| 7 | Onyxia Tooth Pendant (18404) | 11.7 |  |  |  | 11.7 | 30.6 | 11.7 | 11.8 | 11.3 | 10.9 | 15.5 | top |  |
| 8 | Horn of Ve'han (275736) | 10.5 |  |  |  | 10.5 | 29.3 | 10.5 | 11.2 | 7.8 | 9.8 | 13.2 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 15.8 |  |  |  | 15.8 | 26.2 | 15.8 | 19.9 | 16.4 | 17.3 | 28.3 | top, guide |  |
| 10 | Gorget of Remorse (278475) | 15.9 |  |  |  | 15.9 | 26.8 | 15.9 | 12.8 | 16.0 | 13.7 | 14.2 | top |  |
| 11 | Prismatic Pendant of Eluding (12048, suffix 1772) | 10.3 |  |  |  | 10.3 | 16.4 | 10.3 | 13.6 | 9.8 | 13.8 | 25.6 | top |  |
| 11 | Prismatic Pendant of the Defender (12048, suffix 990423) | 11.6 |  |  |  | 11.6 | 12.6 | 11.6 | 12.1 | 9.2 | 10.5 | 13.2 | top |  |
| 11 | Prismatic Pendant of the Monkey (12048, suffix 612) | 10.1 |  |  |  | 10.1 | 16.1 | 10.1 | 12.5 | 10.3 | 10.3 | 16.7 | top |  |
| 12 | Great Bear's Mark (278323) | 20.9 |  |  |  | 20.9 | 25.0 | 20.9 | 18.8 | 18.6 | 19.2 | 22.9 | top |  |
| 13 | Verek's Collar (11755) | 14.1 |  |  |  | 14.1 | 16.5 | 14.1 | 15.9 | 11.5 | 15.8 | 24.5 | top, guide |  |
| 14 | Jungle Necklace of Eluding (12046, suffix 1769) | 9.8 |  |  |  | 9.8 | 15.5 | 9.8 | 13.0 | 9.3 | 13.2 | 24.4 | top |  |
| 15 | Pendant of Celerity (22340) | 4.6 |  |  |  | 4.6 | 23.4 | 4.6 | 6.8 | 5.2 | 6.2 | 11.8 | top |  |
| 16 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 9.3 |  |  |  | 9.3 | 14.5 | 9.3 | 12.3 | 8.8 | 12.6 | 23.2 | top |  |
| 17 | Swamp Pendant of Eluding (12045, suffix 1768) | 9.3 |  |  |  | 9.3 | 14.5 | 9.3 | 12.3 | 8.8 | 12.6 | 23.2 | top |  |
| 18 | Star of Mystaria (12103) | 4.7 |  |  |  | 4.7 | 23.2 | 4.7 | 4.7 | 4.6 | 3.7 | 3.8 | top |  |
| 19 | King's Covenant (278495) | 6.4 |  |  |  | 6.4 | 22.3 | 6.4 | 6.1 | 6.1 | 6.5 | 6.4 | top |  |
| 20 | Arctic Pendant of Eluding (12044, suffix 1764) | 8.9 |  |  |  | 8.9 | 13.5 | 8.9 | 11.6 | 8.3 | 11.9 | 22.0 | top |  |
| 21 | Medallion of Grand Marshal Morris (13091) | 14.4 |  |  |  | 14.4 | 15.8 | 14.4 | 16.0 | 9.7 | 15.0 | 21.5 | top |  |
| 22 | Sentinel's Medallion (19538) | 11.9 |  |  |  | 11.9 | 19.9 | 11.9 | 15.2 | 12.4 | 12.8 | 21.5 | top |  |
| 23 | Nacreous Shell Necklace (22403) | 6.7 |  |  |  | 6.7 | 21.3 | 6.7 | 6.6 | 6.5 | 5.7 | 5.8 | top |  |
| 24 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 25 | Vermilion Necklace of Eluding (12027, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 26 | Obsidian Pendant of Eluding (12035, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 27 | Granite Necklace of Eluding (12036, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 27 | Granite Necklace of the Defender (12036, suffix 990424) | 11.1 |  |  |  | 11.1 | 12.1 | 11.1 | 11.6 | 8.7 | 10.1 | 12.8 | top |  |
| 28 | Everstaring Abomination Eye (284097) | 6.5 |  |  |  | 6.5 | 20.7 | 6.5 | 6.5 | 6.0 | 4.6 | 4.8 | top |  |
| 29 | Beads of Ogre Might (22150) | 5.6 |  |  |  | 5.6 | 20.1 | 5.6 | 5.6 | 5.2 | 4.6 | 4.7 | top |  |
| 32 | Marble Necklace of Eluding (12034, suffix 1757) | 8.0 |  |  |  | 8.0 | 11.6 | 8.0 | 10.2 | 7.2 | 10.7 | 19.7 | top |  |
| 33 | Shockseed Amulet (278546) | 15.1 |  |  |  | 15.1 | 19.3 | 15.1 | 14.2 | 14.5 | 12.5 | 13.7 | top |  |
| 34 | Sentimental Locket (276740) | 2.9 |  |  |  | 2.9 | 17.7 | 2.9 | 3.2 | 3.3 | 2.0 | 2.7 | top |  |
| 35 | Artifact Seeker's Pendant (277202) | 12.5 |  |  |  | 12.5 | 17.5 | 12.5 | 14.2 | 12.3 | 11.8 | 16.6 | top |  |
| 36 | Sentinel's Medallion (19539) | 9.5 |  |  |  | 9.5 | 15.9 | 9.5 | 12.1 | 9.9 | 10.2 | 17.2 | top |  |
| 37 | Whisperchain Amulet (278453) | 14.2 |  |  |  | 14.2 | 17.1 | 14.2 | 13.1 | 13.5 | 10.5 | 12.1 | top |  |
| 39 | Eskhandar's Collar (18205) | 12.4 |  |  | 0.9 | 13.4 | 15.5 | 13.4 | 11.9 | 12.3 | 10.9 | 11.6 | top |  |
| 40 | Riptide Pendant (278933) | 12.9 |  |  |  | 12.9 | 15.2 | 12.9 | 11.4 | 11.8 | 10.9 | 11.6 | top |  |
| 41 | Mark of Captivity (287024) | 12.3 |  |  |  | 12.3 | 13.5 | 12.3 | 13.0 | 9.6 | 11.5 | 14.9 | top |  |
| 42 | Lady Maye's Pendant (14558) | 10.5 |  |  |  | 10.5 | 12.2 | 10.5 | 10.4 | 10.4 | 9.2 | 9.2 | top |  |
| 84 | Lei of Lilies (1315) | 5.0 |  |  |  | 5.0 | 5.3 | 5.0 | 5.0 | 4.6 | 3.5 | 3.7 | unvalued: unmodelled use |  |

## shoulder (46 of 1636 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 31.5 |  |  |  | 31.5 | 59.3 | 31.5 | 35.1 | 30.7 | 30.2 | 41.3 | top |  |
| 2 | Theramore Epaulets (271956) | 34.7 |  |  |  | 34.7 | 51.6 | 34.7 | 38.7 | 33.7 | 34.4 | 50.6 | top, current |  |
| 3 | Mantle of the Greatstag (278212) | 36.9 |  |  |  | 36.9 | 45.7 | 36.9 | 40.7 | 30.8 | 36.0 | 49.7 | top |  |
| 4 | Pauldrons of the Hollow God (278431) | 24.7 |  |  |  | 24.7 | 48.9 | 24.7 | 24.0 | 22.9 | 21.3 | 21.4 | top |  |
| 5 | Highlander's Chain Pauldrons (20055) | 32.9 |  |  | 1.6 | 34.6 | 47.9 | 34.6 | 38.5 | 33.9 | 33.2 | 44.8 | top |  |
| 6 | Spaulders of Lost Paths (278421) | 22.5 |  |  |  | 22.5 | 46.7 | 22.5 | 26.2 | 21.8 | 21.8 | 32.5 | top |  |
| 7 | Skullforged Pauldrons (278925) | 32.1 |  |  |  | 32.1 | 46.5 | 32.1 | 36.4 | 31.7 | 31.8 | 44.5 | top |  |
| 8 | Theramore Pauldrons (271955) | 28.5 |  |  |  | 28.5 | 44.7 | 28.5 | 32.8 | 28.3 | 29.2 | 45.3 | top |  |
| 9 | Spiritcaller Spaulders (280956) | 35.3 |  |  | 2.2 | 37.5 | 44.1 | 37.5 | 33.7 | 35.5 | 32.5 | 33.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Doomwarden Spaulders (278987) | 37.3 |  |  |  | 37.3 | 43.7 | 37.3 | 35.0 | 32.2 | 34.0 | 40.5 | top |  |
| 11 | Auroral Epaulets (278607) | 12.5 |  |  |  | 12.5 | 43.1 | 12.5 | 12.0 | 11.6 | 11.6 | 11.6 | top |  |
| 12 | Twin Fang Mantle (278660) | 26.0 |  |  |  | 26.0 | 42.7 | 26.0 | 28.7 | 25.5 | 25.1 | 33.3 | top |  |
| 13 | Highlander's Leather Shoulders (20059) | 29.2 |  |  | 1.6 | 30.9 | 42.4 | 30.9 | 34.2 | 29.7 | 29.5 | 40.1 | top |  |
| 14 | Deepburn Mantle (278946) | 18.3 |  |  |  | 18.3 | 41.5 | 18.3 | 16.5 | 16.4 | 15.4 | 16.1 | top |  |
| 15 | Skyhowl Spaulder (278959) | 21.2 |  |  |  | 21.2 | 41.1 | 21.2 | 21.4 | 20.5 | 19.3 | 20.0 | top |  |
| 16 | Pauldrons of The Five Thunders (227003) | 22.2 |  |  | 1.7 | 23.9 | 40.5 | 23.9 | 23.2 | 21.9 | 20.5 | 20.7 | top |  |
| 17 | Highlander's Mail Pauldrons (20056) | 30.5 |  |  | 1.3 | 31.8 | 40.3 | 31.8 | 33.4 | 30.5 | 29.0 | 34.9 | top |  |
| 18 | Highlander's Lizardhide Shoulders (20060) | 28.5 |  |  | 1.3 | 29.8 | 39.0 | 29.8 | 32.0 | 28.7 | 27.6 | 34.7 | top |  |
| 19 | Spiritcaller Spaulders (273934) | 30.9 |  |  | 2.2 | 33.0 | 38.9 | 33.0 | 29.6 | 31.4 | 28.7 | 29.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Stratholme Militia Shoulderguard (18742) | 25.7 |  |  |  | 25.7 | 38.9 | 25.7 | 30.1 | 25.4 | 26.1 | 38.8 | top |  |
| 21 | Spiritcaller Mantle (280962) | 32.2 |  |  | 0.7 | 32.9 | 37.7 | 32.9 | 30.8 | 29.8 | 27.4 | 28.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Bone Golem Shoulders (18686) | 25.7 |  |  |  | 25.7 | 37.7 | 25.7 | 29.4 | 25.3 | 25.6 | 36.6 | top, guide |  |
| 24 | Savage Gladiator Shoulders (277117) | 19.8 |  |  | 1.5 | 21.3 | 37.4 | 21.3 | 20.8 | 19.2 | 17.4 | 17.8 | set partner |  |
| 25 | Shadowcraft Spaulders (16708) | 19.4 |  |  | 1.6 | 21.1 | 35.9 | 21.1 | 25.6 | 21.3 | 22.3 | 35.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Wyrmtongue Shoulders (13358) | 20.6 |  |  |  | 20.6 | 33.3 | 20.6 | 25.4 | 20.8 | 21.8 | 35.1 | top |  |
| 27 | Beaststalker's Mantle (16679) | 24.8 |  |  | 1.6 | 26.5 | 34.4 | 26.5 | 28.4 | 25.2 | 24.0 | 30.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Demondash Spaulders (18320) | 25.0 |  |  |  | 25.0 | 34.3 | 25.0 | 27.6 | 23.8 | 23.5 | 31.8 | top |  |
| 30 | Spaulders of The Five Thunders (227019) | 26.8 |  |  | 1.7 | 28.5 | 34.0 | 28.5 | 25.2 | 27.4 | 24.9 | 25.4 | top |  |
| 31 | Golem Fitted Pauldrons (22212) | 25.0 |  |  |  | 25.0 | 33.8 | 25.0 | 27.4 | 23.9 | 22.9 | 30.7 | top |  |
| 33 | Spaulders of the Unseen (13116) | 19.2 |  |  |  | 19.2 | 31.5 | 19.2 | 23.8 | 19.7 | 20.8 | 33.4 | top |  |
| 34 | Spiritcaller Mantle (276540) | 28.1 |  |  | 0.7 | 28.8 | 33.0 | 28.8 | 26.8 | 26.0 | 23.9 | 24.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 35 | Masterwork Pauldrons of Agility (10274, suffix 363) | 19.2 |  |  |  | 19.2 | 31.1 | 19.2 | 23.4 | 19.2 | 20.8 | 32.9 | top |  |
| 36 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 19.2 |  |  |  | 19.2 | 31.1 | 19.2 | 23.4 | 19.2 | 20.8 | 32.9 | top |  |
| 37 | Mercurial Pauldrons of Agility (10163, suffix 363) | 19.1 |  |  |  | 19.1 | 30.9 | 19.1 | 23.2 | 19.0 | 20.7 | 32.7 | top |  |
| 42 | Gravesilk Mantle (278942) | 27.6 |  |  |  | 27.6 | 30.9 | 27.6 | 26.8 | 25.2 | 22.5 | 22.9 | top |  |
| 44 | Spiritcaller Epaulets (280944) | 26.5 |  |  | 0.4 | 26.9 | 30.2 | 26.9 | 26.3 | 24.5 | 22.2 | 22.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Stormshroud Shoulders (15058) | 21.4 |  |  | 0.6 | 22.0 | 26.0 | 22.0 | 21.8 | 19.3 | 20.8 | 28.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 58 | Pauldrons of Elements (16669) | 21.4 |  |  | 1.9 | 23.3 | 27.6 | 23.3 | 23.3 | 22.2 | 19.8 | 20.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Spiritcaller Epaulets (273938) | 23.0 |  |  | 0.4 | 23.4 | 26.3 | 23.4 | 22.9 | 21.3 | 19.3 | 19.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 74 | Mantle of The Five Thunders (227011) | 20.4 |  |  | 1.7 | 22.2 | 24.8 | 22.2 | 21.6 | 20.4 | 18.7 | 18.9 | set partner |  |
| 99 | Wildheart Spaulders (16718) | 13.8 |  |  | 2.8 | 16.6 | 18.7 | 16.6 | 16.4 | 16.0 | 14.6 | 14.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Mantle (16701) | 14.2 |  |  | 1.9 | 16.1 | 18.1 | 16.1 | 15.9 | 15.4 | 13.8 | 13.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defias Enforcer's Shoulderpads (276741) | 15.6 |  |  |  | 15.6 | 17.8 | 15.6 | 14.6 | 14.1 | 12.6 | 13.1 | unvalued: set not in the sim |  |
| 129 | Magister's Mantle (16689) | 10.8 |  |  | 1.9 | 12.7 | 14.7 | 12.7 | 12.6 | 12.7 | 11.6 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Devout Mantle (16695) | 8.8 |  |  | 1.9 | 10.7 | 12.4 | 10.7 | 10.7 | 10.8 | 9.9 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Twilight Cultist Mantle (20406) | 2.2 |  |  |  | 2.2 | 2.5 | 2.2 | 2.1 | 1.9 | 1.8 | 1.8 | unvalued: set not in the sim |  |

## back (38 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 15.2 |  |  |  | 15.2 | 42.8 | 15.2 | 19.0 | 15.6 | 16.2 | 26.6 | top |  |
| 2 | Shifting Cloak (18511) | 19.8 |  |  |  | 19.8 | 30.5 | 19.8 | 24.8 | 19.2 | 23.1 | 39.6 | top, guide |  |
| 3 | Regent's Veil (278550) | 18.3 |  |  |  | 18.3 | 33.8 | 18.3 | 18.7 | 15.3 | 15.6 | 18.5 | top |  |
| 4 | Cloak of the Unerring (278412) | 14.5 |  |  |  | 14.5 | 33.1 | 14.5 | 15.8 | 14.0 | 13.6 | 17.8 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 24.6 |  |  |  | 24.6 | 30.4 | 24.6 | 21.2 | 22.0 | 23.6 | 28.7 | top, current |  |
| 6 | Phantom Commander Cloak (278259) | 13.4 |  |  |  | 13.4 | 25.5 | 13.4 | 18.4 | 14.5 | 16.7 | 29.7 | top |  |
| 7 | Eskhandar's Pelt (18204) | 12.8 |  |  | 0.9 | 13.7 | 29.7 | 13.7 | 12.2 | 12.5 | 11.2 | 11.9 | top |  |
| 8 | Decayer's Drape (278270) | 11.0 |  |  |  | 11.0 | 29.2 | 11.0 | 11.8 | 11.2 | 9.6 | 10.4 | top |  |
| 9 | Astral Veil (278539) | 12.5 |  |  |  | 12.5 | 29.2 | 12.5 | 12.2 | 11.7 | 10.8 | 10.9 | top |  |
| 10 | Stalwart Cloak (272415) | 11.8 |  |  |  | 11.8 | 26.7 | 11.8 | 11.5 | 10.5 | 8.9 | 9.2 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 17.1 |  |  |  | 17.1 | 24.4 | 17.1 | 19.4 | 17.2 | 16.9 | 23.3 | top |  |
| 12 | Shadow Prowler's Cloak (22269) | 13.6 |  |  |  | 13.6 | 22.3 | 13.6 | 17.0 | 13.9 | 14.4 | 23.7 | top |  |
| 13 | Howler's Furs (272414) | 8.2 |  |  |  | 8.2 | 23.0 | 8.2 | 8.1 | 7.5 | 6.8 | 6.9 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 15.7 |  |  |  | 15.7 | 21.0 | 15.7 | 17.2 | 15.0 | 14.3 | 19.1 | top, guide |  |
| 15 | Arcanoweave Cloak (272411) | 6.3 |  |  |  | 6.3 | 21.0 | 6.3 | 6.1 | 6.0 | 6.1 | 6.0 | top |  |
| 16 | Cape of the Black Baron (13340) | 10.4 |  |  |  | 10.4 | 18.5 | 10.4 | 13.5 | 11.0 | 12.4 | 20.9 | top |  |
| 17 | Blisterbane Wrap (12552) | 10.9 |  |  |  | 10.9 | 19.3 | 10.9 | 14.3 | 11.7 | 11.9 | 20.9 | top |  |
| 18 | Redoubt Cloak (18495) | 16.9 |  |  |  | 16.9 | 18.4 | 16.9 | 17.8 | 12.9 | 15.5 | 20.2 | top, guide |  |
| 19 | Predator's Shroud (287044) | 13.8 |  |  |  | 13.8 | 19.3 | 13.8 | 15.6 | 13.4 | 12.8 | 18.2 | top |  |
| 20 | Blackveil Cape (11626) | 9.1 |  |  |  | 9.1 | 16.5 | 9.1 | 12.0 | 9.7 | 11.1 | 19.0 | top |  |
| 21 | Master's Cloak of Agility (10249, suffix 267) | 8.4 |  |  |  | 8.4 | 16.1 | 8.4 | 11.6 | 9.1 | 10.4 | 19.0 | top |  |
| 22 | Adventurer's Cape of Agility (10258, suffix 267) | 8.4 |  |  |  | 8.4 | 16.1 | 8.4 | 11.6 | 9.1 | 10.4 | 19.0 | top |  |
| 23 | Masterwork Cape of Agility (10267, suffix 267) | 8.4 |  |  |  | 8.4 | 16.1 | 8.4 | 11.6 | 9.1 | 10.4 | 19.0 | top |  |
| 24 | Supreme Cape of Agility (15437, suffix 267) | 8.4 |  |  |  | 8.4 | 16.1 | 8.4 | 11.6 | 9.1 | 10.4 | 19.0 | top |  |
| 25 | Dark Phantom Cape (13122) | 8.4 |  |  |  | 8.4 | 16.1 | 8.4 | 11.6 | 9.1 | 10.4 | 19.0 | top |  |
| 26 | Mighty Cloak of Agility (10148, suffix 267) | 8.3 |  |  |  | 8.3 | 16.1 | 8.3 | 11.6 | 9.0 | 10.4 | 18.9 | top |  |
| 27 | Mercurial Cloak of Agility (10159, suffix 267) | 8.3 |  |  |  | 8.3 | 16.1 | 8.3 | 11.6 | 9.0 | 10.4 | 18.9 | top |  |
| 28 | Triumphant Cloak of Agility (15681, suffix 267) | 8.3 |  |  |  | 8.3 | 16.1 | 8.3 | 11.6 | 9.0 | 10.4 | 18.9 | top |  |
| 29 | Cloak of Wild Majesty (280205) | 15.6 |  |  |  | 15.6 | 18.7 | 15.6 | 14.4 | 15.3 | 13.5 | 13.7 | top |  |
| 30 | Drape of the Black March (278917) | 15.6 |  |  |  | 15.6 | 18.6 | 15.6 | 13.4 | 14.3 | 13.1 | 13.9 | top |  |
| 31 | Drape of the Black Thorn (278215) | 15.9 |  |  |  | 15.9 | 18.4 | 15.9 | 14.3 | 14.4 | 12.8 | 13.5 | top |  |
| 32 | The Emperor's New Cape (11930) | 13.3 |  |  |  | 13.3 | 18.3 | 13.3 | 15.0 | 12.9 | 12.0 | 16.8 | top, guide |  |
| 44 | Sapphiron Drape (17078) | 14.2 |  |  |  | 14.2 | 16.7 | 14.2 | 13.3 | 13.4 | 12.3 | 12.8 | top |  |
| 45 | Fel Cape (279269) | 14.4 |  |  |  | 14.4 | 16.6 | 14.4 | 12.9 | 12.9 | 11.0 | 11.8 | top |  |
| 47 | Cloak of the Honor Guard (20073) | 12.7 |  |  |  | 12.7 | 16.5 | 12.7 | 13.6 | 12.1 | 11.6 | 14.6 | top |  |
| 54 | Chromatic Cloak (18509) | 13.3 |  |  |  | 13.3 | 16.3 | 13.3 | 12.2 | 12.7 | 9.5 | 11.2 | top |  |
| 55 | Cloak of Warding (18413) | 13.5 |  |  |  | 13.5 | 15.1 | 13.5 | 13.9 | 10.2 | 13.0 | 16.2 | top |  |
| 64 | Bloodmoon Cloak (12967) | 13.5 |  |  |  | 13.5 | 15.0 | 13.5 | 13.9 | 11.3 | 11.2 | 13.6 | top |  |

## chest (43 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 30.7 |  |  |  | 30.7 | 81.1 | 30.7 | 35.6 | 32.7 | 35.0 | 56.9 | top |  |
| 2 | Tunic of the Restless (278449) | 33.9 |  |  |  | 33.9 | 70.2 | 33.9 | 40.6 | 34.2 | 33.3 | 52.2 | top |  |
| 3 | Cuirass of the Broken Oath (278275) | 49.6 |  |  |  | 49.6 | 69.2 | 49.6 | 52.7 | 47.8 | 46.9 | 63.4 | top, current |  |
| 4 | Wildfang Chainmail (278544) | 38.8 |  |  |  | 38.8 | 68.2 | 38.8 | 43.1 | 37.9 | 37.4 | 50.7 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 34.0 |  |  |  | 34.0 | 64.7 | 34.0 | 39.9 | 33.7 | 34.5 | 51.3 | top |  |
| 6 | Warhide Vest (278973) | 44.5 |  |  |  | 44.5 | 63.4 | 44.5 | 50.1 | 43.6 | 43.3 | 60.0 | top |  |
| 7 | Dawn Armor (252483) | 28.6 |  |  |  | 28.6 | 63.2 | 28.6 | 35.0 | 29.3 | 32.4 | 53.9 | top |  |
| 8 | Furbolg Rib Protector (280084) | 29.5 |  |  |  | 29.5 | 62.5 | 29.5 | 33.2 | 28.3 | 28.2 | 40.0 | top, guide |  |
| 9 | Vest of the Lightless Sky (278509) | 34.6 |  |  |  | 34.6 | 61.7 | 34.6 | 36.0 | 33.1 | 33.0 | 44.3 | top |  |
| 10 | Dreambound Husk (278429) | 44.4 |  |  |  | 44.4 | 55.3 | 44.4 | 48.5 | 37.6 | 44.2 | 59.6 | top |  |
| 11 | Onyxia Scale Breastplate (15141) | 45.0 |  |  |  | 45.0 | 58.4 | 45.0 | 45.9 | 42.2 | 41.1 | 50.5 | top |  |
| 12 | Ritualforged Breastplate (280210) | 39.2 |  |  |  | 39.2 | 58.1 | 39.2 | 38.1 | 35.8 | 33.5 | 33.9 | top |  |
| 13 | Blightbark Hauberk (278251) | 31.5 |  |  |  | 31.5 | 57.3 | 31.5 | 30.5 | 28.6 | 26.6 | 26.9 | top |  |
| 14 | Savage Gladiator Chain (11726) | 39.3 |  |  | 1.5 | 40.8 | 53.0 | 40.8 | 41.1 | 38.1 | 37.0 | 46.2 | top, guide |  |
| 15 | Spiritcaller Armor (280955) | 43.5 |  |  | 2.2 | 45.7 | 52.2 | 45.7 | 43.3 | 41.7 | 39.0 | 40.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Tunic (16721) | 25.1 |  |  | 1.6 | 26.7 | 52.2 | 26.7 | 32.1 | 26.8 | 27.7 | 42.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Chain of the Dark Elder (278314) | 37.5 |  |  |  | 37.5 | 51.5 | 37.5 | 40.6 | 36.3 | 38.0 | 48.8 | top |  |
| 18 | Ogre Forged Hauberk (18530) | 37.0 |  |  |  | 37.0 | 51.4 | 37.0 | 39.3 | 35.4 | 35.2 | 47.4 | top, guide |  |
| 19 | Beaststalker's Tunic (16674) | 35.5 |  |  | 1.6 | 37.1 | 51.2 | 37.1 | 41.1 | 36.1 | 35.8 | 48.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Spiritcaller Embrace (280961) | 41.4 |  |  | 0.7 | 42.1 | 47.9 | 42.1 | 39.7 | 38.0 | 35.1 | 36.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Scales of the Devourer (282027) | 35.5 |  |  |  | 35.5 | 45.9 | 35.5 | 37.6 | 33.2 | 32.7 | 41.2 | top |  |
| 23 | Masterwork Breastplate of Agility (10266, suffix 371) | 26.4 |  |  |  | 26.4 | 42.8 | 26.4 | 32.2 | 26.4 | 28.7 | 45.3 | top |  |
| 24 | Triumphant Chestpiece of Agility (15680, suffix 371) | 26.4 |  |  |  | 26.4 | 42.8 | 26.4 | 32.2 | 26.4 | 28.7 | 45.3 | top |  |
| 25 | Mercurial Breastplate of Agility (10157, suffix 371) | 26.3 |  |  |  | 26.3 | 42.6 | 26.3 | 32.0 | 26.2 | 28.5 | 45.1 | top |  |
| 26 | Chain of The Five Thunders (227024) | 37.3 |  |  | 1.7 | 39.1 | 44.8 | 39.1 | 36.8 | 35.9 | 33.6 | 34.4 | top |  |
| 27 | Breastplate of the Drowned Moon (278931) | 38.4 |  |  |  | 38.4 | 44.7 | 38.4 | 35.4 | 35.1 | 33.0 | 33.9 | top |  |
| 28 | Magnificent Breastplate of Agility (15669, suffix 370) | 25.4 |  |  |  | 25.4 | 41.2 | 25.4 | 31.0 | 25.4 | 27.6 | 43.6 | top |  |
| 29 | Impenetrable Breastplate of Agility (15660, suffix 370) | 25.2 |  |  |  | 25.2 | 41.0 | 25.2 | 30.8 | 25.2 | 27.5 | 43.5 | top |  |
| 39 | Spiritcaller Breastplate (280950) | 35.7 |  |  | 0.4 | 36.2 | 40.6 | 36.2 | 35.3 | 32.9 | 29.8 | 30.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 41 | Vest of The Five Thunders (227004) | 31.0 |  |  | 1.7 | 32.8 | 40.4 | 32.8 | 33.0 | 31.8 | 28.5 | 29.4 | set partner |  |
| 49 | Bloodmail Hauberk (14611) | 32.0 |  |  | 2.0 | 34.0 | 39.1 | 34.0 | 34.7 | 30.9 | 31.9 | 38.8 | top |  |
| 52 | Tunic of The Five Thunders (227016) | 32.2 |  |  | 1.7 | 34.0 | 38.8 | 34.0 | 31.8 | 31.1 | 28.5 | 29.3 | top |  |
| 56 | Defias Enforcer's Chest (287020) | 24.3 |  |  |  | 24.3 | 37.2 | 24.3 | 28.8 | 24.3 | 25.3 | 38.0 | unvalued: set not in the sim |  |
| 60 | Vest of Elements (16666) | 29.3 |  |  | 1.9 | 31.2 | 36.5 | 31.2 | 30.8 | 29.4 | 27.1 | 27.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Stormshroud Armor (15056) | 21.2 |  |  | 0.6 | 21.9 | 26.8 | 21.9 | 20.3 | 19.0 | 21.5 | 29.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 110 | Dreadmist Robe (16700) | 18.2 |  |  | 1.9 | 20.1 | 24.6 | 20.1 | 20.6 | 20.1 | 16.8 | 17.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Cadaverous Armor (14637) | 19.9 |  |  | 0.5 | 20.3 | 23.4 | 20.3 | 20.6 | 18.3 | 18.8 | 22.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | Dragonscale Breastplate (8367) | 19.8 |  |  |  | 19.8 | 23.4 | 19.8 | 19.8 | 18.0 | 14.5 | 16.8 | unvalued: unmodelled use |  |
| 121 | Wildheart Vest (16706) | 17.4 |  |  | 2.8 | 20.2 | 22.6 | 20.2 | 19.9 | 19.3 | 17.3 | 17.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | The Postmaster's Tunic (13388) | 16.8 |  |  | 1.5 | 18.3 | 20.7 | 18.3 | 18.1 | 17.6 | 16.1 | 16.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 133 | Devout Robe (16690) | 15.4 |  |  | 1.9 | 17.3 | 19.6 | 17.3 | 17.2 | 16.9 | 15.1 | 15.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 15.1 |  |  | 1.9 | 17.0 | 19.5 | 17.0 | 16.8 | 16.8 | 15.4 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Twilight Cultist Robe (20407) | 2.9 |  |  |  | 2.9 | 3.3 | 2.9 | 2.8 | 2.5 | 2.4 | 2.4 | unvalued: set not in the sim |  |

## wrist (42 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 24.5 |  |  |  | 24.5 | 50.0 | 24.5 | 28.3 | 24.4 | 24.5 | 35.4 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 17.3 |  |  |  | 17.3 | 48.4 | 17.3 | 21.3 | 17.5 | 18.2 | 29.2 | top |  |
| 3 | Destructive Bindings (278948) | 20.9 |  |  |  | 20.9 | 44.6 | 20.9 | 21.9 | 20.8 | 20.2 | 26.8 | top |  |
| 4 | Stillwind's Bindings (278502) | 16.1 |  |  |  | 16.1 | 38.3 | 16.1 | 19.2 | 16.0 | 16.2 | 24.9 | top |  |
| 5 | Slashclaw Bracers (13211) | 12.6 |  |  |  | 12.6 | 30.8 | 12.6 | 13.8 | 11.9 | 11.6 | 15.8 | top, guide |  |
| 6 | Forest Stalker's Bracers (19587) | 18.2 |  |  |  | 18.2 | 29.0 | 18.2 | 22.1 | 18.5 | 19.5 | 30.5 | top |  |
| 7 | Astral Bindings (278300) | 25.3 |  |  |  | 25.3 | 29.7 | 25.3 | 23.5 | 22.0 | 22.9 | 27.3 | top |  |
| 8 | Sky-Shorn Bracers (278473) | 19.2 |  |  |  | 19.2 | 28.7 | 19.2 | 22.2 | 19.3 | 19.7 | 28.2 | top |  |
| 9 | Bands of the Abyss (278435) | 16.7 |  |  |  | 16.7 | 26.3 | 16.7 | 20.2 | 16.8 | 17.5 | 27.4 | top |  |
| 10 | Time-Forgotten Bindings (287041) | 12.4 |  |  |  | 12.4 | 27.4 | 12.4 | 12.1 | 11.0 | 9.5 | 9.7 | top |  |
| 11 | Blackmist Armguards (12966) | 11.6 |  |  |  | 11.6 | 27.1 | 11.6 | 11.6 | 10.9 | 8.5 | 9.3 | top |  |
| 12 | Beaststalker's Bindings (16681) | 16.5 |  |  | 1.6 | 18.1 | 26.8 | 18.1 | 21.1 | 17.9 | 18.3 | 27.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Forest Stalker's Bracers (19589) | 16.0 |  |  |  | 16.0 | 25.6 | 16.0 | 19.5 | 16.2 | 17.2 | 27.0 | top |  |
| 14 | Bracers of Unending Watch (278978) | 22.4 |  |  |  | 22.4 | 26.7 | 22.4 | 20.6 | 21.4 | 19.1 | 19.4 | top |  |
| 15 | Dreamsap Wristguards (278542) | 11.0 |  |  |  | 11.0 | 26.1 | 11.0 | 10.7 | 10.3 | 9.5 | 9.5 | top |  |
| 16 | Vambraces of Echoing Stone (279494) | 22.1 |  |  |  | 22.1 | 25.5 | 22.1 | 20.2 | 20.0 | 18.9 | 19.6 | top |  |
| 17 | Bracers of Elsewhere (278943) | 19.2 |  |  |  | 19.2 | 24.9 | 19.2 | 19.7 | 18.8 | 16.4 | 17.3 | top |  |
| 18 | Shadowcraft Bracers (16710) | 13.1 |  |  | 1.6 | 14.7 | 22.9 | 14.7 | 17.9 | 14.9 | 15.6 | 24.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Moonwake Bands (278210) | 9.6 |  |  |  | 9.6 | 24.2 | 9.6 | 9.4 | 8.7 | 7.9 | 8.1 | top |  |
| 20 | Blackmaw Bindings (287030) | 14.2 |  |  |  | 14.2 | 22.1 | 14.2 | 16.9 | 14.1 | 15.4 | 23.4 | top |  |
| 21 | Snowdrift Bindings (278321) | 19.9 |  |  |  | 19.9 | 23.1 | 19.9 | 18.9 | 18.6 | 16.7 | 17.1 | top |  |
| 22 | Bracers of Natural Order (278458) | 20.3 |  |  |  | 20.3 | 23.1 | 20.3 | 19.8 | 18.8 | 17.5 | 17.7 | top |  |
| 23 | Satyrhide Armbands (270125) | 13.6 |  |  |  | 13.6 | 21.9 | 13.6 | 16.4 | 13.9 | 14.9 | 22.8 | top |  |
| 24 | Pyremail Wristguards of Agility (11765, suffix 267) | 12.5 |  |  |  | 12.5 | 20.8 | 12.5 | 15.5 | 12.6 | 13.9 | 22.4 | top |  |
| 25 | Masterwork Bracers of Agility (10265, suffix 267) | 12.4 |  |  |  | 12.4 | 20.7 | 12.4 | 15.4 | 12.5 | 13.8 | 22.3 | top |  |
| 26 | Triumphant Bracers of Agility (15679, suffix 267) | 12.3 |  |  |  | 12.3 | 20.6 | 12.3 | 15.3 | 12.5 | 13.7 | 22.3 | top |  |
| 27 | Deepfury Bracers (13120) | 12.3 |  |  |  | 12.3 | 20.6 | 12.3 | 15.5 | 12.7 | 13.6 | 22.3 | top |  |
| 28 | Mercurial Bracers of Agility (10156, suffix 267) | 12.2 |  |  |  | 12.2 | 20.5 | 12.2 | 15.3 | 12.4 | 13.6 | 22.2 | top |  |
| 29 | Marksman Bands (18296) | 15.0 |  |  |  | 15.0 | 22.2 | 15.0 | 17.4 | 14.7 | 14.8 | 21.8 | top |  |
| 30 | Rubicund Armguards (11679) | 16.6 |  |  |  | 16.6 | 22.1 | 16.6 | 18.1 | 15.8 | 14.9 | 19.7 | top, guide |  |
| 31 | Magnificent Bracers of Agility (15668, suffix 267) | 12.1 |  |  |  | 12.1 | 20.3 | 12.1 | 15.1 | 12.3 | 13.5 | 22.1 | top |  |
| 32 | Tranquil Wristguards (279256) | 18.8 |  |  |  | 18.8 | 21.5 | 18.8 | 18.5 | 17.5 | 15.8 | 16.1 | top, guide |  |
| 34 | Magistrate's Cuffs (18726) | 17.9 |  |  |  | 17.9 | 19.6 | 17.9 | 18.8 | 13.8 | 16.4 | 21.1 | top |  |
| 38 | Bindings of The Five Thunders (227001) | 15.0 |  |  | 1.7 | 16.7 | 20.7 | 16.7 | 17.0 | 16.3 | 14.6 | 15.1 | top |  |
| 40 | Bands of The Five Thunders (227017) | 16.5 |  |  | 1.7 | 18.2 | 20.4 | 18.2 | 17.8 | 16.9 | 15.8 | 16.0 | top |  |
| 50 | Stormroot Bindings (278213) | 17.8 |  |  |  | 17.8 | 19.8 | 17.8 | 17.3 | 16.0 | 15.0 | 15.4 | top |  |
| 54 | Bindings of Elements (16671) | 11.5 |  |  | 1.9 | 13.4 | 19.0 | 13.4 | 13.1 | 12.5 | 11.5 | 11.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Bracers of The Five Thunders (227009) | 13.0 |  |  | 1.7 | 14.8 | 16.4 | 14.8 | 14.4 | 13.7 | 12.6 | 12.7 | set partner |  |
| 99 | Dreadmist Bracers (16703) | 9.2 |  |  | 1.9 | 11.1 | 12.4 | 11.1 | 11.1 | 10.8 | 9.6 | 9.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Bindings (16683) | 7.3 |  |  | 1.9 | 9.3 | 11.8 | 9.3 | 9.7 | 9.7 | 8.3 | 8.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Wildheart Bracers (16714) | 6.9 |  |  | 2.8 | 9.7 | 11.1 | 9.7 | 9.6 | 9.7 | 9.4 | 9.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Bracers (16697) | 7.0 |  |  | 1.9 | 8.9 | 9.8 | 8.9 | 8.8 | 8.6 | 7.7 | 7.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (50 of 1766 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Bitter Service (278464) | 31.3 |  |  |  | 31.3 | 51.4 | 31.3 | 30.3 | 26.0 | 29.8 | 36.7 | top |  |
| 2 | Songwood Grasps (278941) | 20.8 |  |  |  | 20.8 | 50.6 | 20.8 | 19.3 | 19.9 | 18.0 | 18.2 | top |  |
| 3 | Legionmaster's Handgrips (278988) | 27.4 |  |  |  | 27.4 | 50.3 | 27.4 | 26.1 | 25.4 | 23.1 | 24.5 | top |  |
| 4 | Talons of the Iron Raven (279503) | 37.5 |  |  |  | 37.5 | 50.1 | 37.5 | 34.9 | 35.1 | 37.1 | 48.0 | top, current |  |
| 5 | Voone's Vice Grips (13963) | 20.0 |  |  |  | 20.0 | 46.9 | 20.0 | 21.6 | 18.7 | 17.8 | 23.2 | top, guide |  |
| 6 | Thunderwake Handguards (278510) | 24.5 |  |  |  | 24.5 | 46.7 | 24.5 | 23.9 | 22.3 | 20.3 | 20.6 | top |  |
| 7 | Longwatch Handguards (278205) | 29.0 |  |  |  | 29.0 | 45.9 | 29.0 | 33.1 | 29.1 | 30.8 | 46.7 | top |  |
| 8 | Spiritcaller Grips (280952) | 26.7 |  |  | 2.2 | 28.9 | 46.1 | 28.9 | 28.2 | 26.5 | 24.9 | 25.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Felclaw Gauntlets (278655) | 30.9 |  |  |  | 30.9 | 44.8 | 30.9 | 35.2 | 30.4 | 30.3 | 43.1 | top |  |
| 10 | Mourning Handguards (279257) | 30.9 |  |  |  | 30.9 | 44.3 | 30.9 | 35.1 | 30.5 | 30.0 | 42.2 | top, guide |  |
| 11 | Theramore Gloves (271948) | 26.8 |  |  |  | 26.8 | 42.1 | 26.8 | 32.4 | 27.0 | 28.1 | 43.7 | top |  |
| 12 | Godhunter Grips (278390) | 24.8 |  |  |  | 24.8 | 43.2 | 24.8 | 28.6 | 24.5 | 24.9 | 36.0 | top |  |
| 13 | Gloves of Stolen Divinity (280209) | 28.3 |  |  |  | 28.3 | 42.3 | 28.3 | 31.4 | 27.8 | 28.5 | 41.7 | top |  |
| 14 | Mooncrusher Handguards (278924) | 36.0 |  |  |  | 36.0 | 42.0 | 36.0 | 33.7 | 31.2 | 32.6 | 38.5 | top |  |
| 15 | Spiritcaller Gloves (280958) | 24.5 |  |  | 0.7 | 25.2 | 41.9 | 25.2 | 24.6 | 23.0 | 21.0 | 21.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Spiritcaller Grips (273933) | 23.1 |  |  | 2.2 | 25.3 | 40.6 | 25.3 | 24.7 | 23.2 | 21.8 | 22.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Quickdraw Gloves (18377) | 26.5 |  |  |  | 26.5 | 33.8 | 26.5 | 29.8 | 22.6 | 27.9 | 40.3 | top |  |
| 18 | Skyfury Gauntlets (20133) | 22.7 |  |  |  | 22.7 | 39.6 | 22.7 | 20.7 | 20.1 | 18.6 | 19.4 | top |  |
| 19 | Gauntlets of Deftness (22410) | 26.2 |  |  |  | 26.2 | 38.5 | 26.2 | 30.1 | 25.7 | 26.0 | 37.6 | top, guide |  |
| 20 | Gauntlets of Accuracy (18349) | 15.4 |  |  |  | 15.4 | 37.7 | 15.4 | 18.3 | 15.1 | 16.2 | 24.9 | top |  |
| 21 | Theramore Gloves (271949) | 22.7 |  |  |  | 22.7 | 35.7 | 22.7 | 27.5 | 22.9 | 23.9 | 37.2 | top |  |
| 22 | Gauntlets of The Five Thunders (227006) | 19.2 |  |  | 1.7 | 20.9 | 37.2 | 20.9 | 20.5 | 19.5 | 17.9 | 18.0 | top |  |
| 23 | Spiritcaller Gloves (276539) | 21.3 |  |  | 0.7 | 22.0 | 36.9 | 22.0 | 21.5 | 20.0 | 18.3 | 18.7 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Starbreaker Gauntlets (278496) | 31.7 |  |  |  | 31.7 | 36.9 | 31.7 | 29.6 | 29.2 | 27.9 | 28.6 | top |  |
| 25 | Desertstalkers's Gauntlets (20713) | 25.3 |  |  |  | 25.3 | 35.7 | 25.3 | 28.4 | 24.7 | 24.2 | 33.5 | top |  |
| 27 | Plaguebat Fur Gloves (18744) | 22.9 |  |  |  | 22.9 | 31.9 | 22.9 | 26.5 | 21.3 | 21.8 | 32.8 | top |  |
| 28 | Albinofur Grips (280026) | 23.3 |  | 1.6 |  | 24.9 | 32.8 | 24.9 | 27.0 | 23.6 | 22.6 | 29.8 | top |  |
| 29 | Beaststalker's Gloves (16676) | 21.4 |  |  | 1.6 | 23.0 | 32.1 | 23.0 | 25.7 | 22.6 | 22.4 | 30.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Theramore Handguards (271950) | 27.9 |  |  |  | 27.9 | 31.8 | 27.9 | 27.2 | 25.7 | 23.6 | 23.8 | top |  |
| 32 | Masterwork Gauntlets of Agility (10268, suffix 363) | 17.6 |  |  |  | 17.6 | 29.2 | 17.6 | 21.8 | 17.8 | 19.5 | 31.5 | top |  |
| 33 | Triumphant Gauntlets of Agility (15682, suffix 363) | 17.6 |  |  |  | 17.6 | 29.2 | 17.6 | 21.8 | 17.8 | 19.5 | 31.5 | top |  |
| 34 | Soulwake Gauntlets (278438) | 27.4 |  |  |  | 27.4 | 31.3 | 27.4 | 25.4 | 24.8 | 22.2 | 23.0 | top |  |
| 36 | Savage Gladiator Grips (11730) | 22.2 |  |  | 1.5 | 23.7 | 30.7 | 23.7 | 25.3 | 22.9 | 21.8 | 27.2 | set partner |  |
| 37 | Scalegut Clenchers (275616) | 23.1 |  |  |  | 23.1 | 30.5 | 23.1 | 25.1 | 21.6 | 20.5 | 27.3 | guide |  |
| 38 | Vaelorian's Clutches (278264) | 20.2 |  |  |  | 20.2 | 30.2 | 20.2 | 23.6 | 20.0 | 20.5 | 30.4 | top |  |
| 39 | Mercurial Gauntlets of Agility (10161, suffix 362) | 16.9 |  |  |  | 16.9 | 28.0 | 16.9 | 20.9 | 17.0 | 18.7 | 30.1 | top |  |
| 40 | Magnificent Gauntlets of Agility (15672, suffix 362) | 16.8 |  |  |  | 16.8 | 27.9 | 16.8 | 20.8 | 16.9 | 18.6 | 30.0 | top |  |
| 41 | Spiritcaller Gauntlets (280949) | 25.3 |  |  | 0.4 | 25.7 | 29.3 | 25.7 | 25.2 | 23.8 | 21.6 | 21.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Gauntlets of Elements (16672) | 13.1 |  |  | 1.9 | 15.1 | 29.2 | 15.1 | 14.6 | 14.0 | 13.1 | 13.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Fists of The Five Thunders (227022) | 23.2 |  |  | 1.7 | 25.0 | 28.8 | 25.0 | 23.1 | 22.9 | 21.5 | 22.2 | top |  |
| 50 | Bloodmail Gauntlets (14615) | 21.9 |  |  | 2.0 | 23.9 | 27.7 | 23.9 | 22.2 | 22.1 | 20.5 | 21.2 | set partner |  |
| 55 | Shadowcraft Gloves (16712) | 17.2 |  |  | 1.6 | 18.8 | 27.1 | 18.8 | 21.6 | 18.7 | 18.9 | 27.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Dreadmist Wraps (16705) | 10.0 |  |  | 1.9 | 11.9 | 26.9 | 11.9 | 11.9 | 11.4 | 9.8 | 9.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Spiritcaller Gauntlets (273937) | 21.9 |  |  | 0.4 | 22.3 | 25.4 | 22.3 | 21.9 | 20.7 | 18.7 | 19.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 76 | Stormshroud Gloves (21278) | 8.6 |  |  | 0.6 | 9.2 | 24.8 | 9.2 | 7.7 | 8.2 | 7.8 | 8.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 104 | Grasp of The Five Thunders (227014) | 16.9 |  |  | 1.7 | 18.6 | 20.7 | 18.6 | 18.2 | 17.3 | 15.8 | 16.0 | set partner |  |
| 133 | Cadaverous Gloves (14640) | 13.6 |  |  | 0.5 | 14.0 | 15.8 | 14.0 | 13.7 | 12.8 | 11.8 | 12.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 147 | Magister's Gloves (16684) | 9.8 |  |  | 1.9 | 11.7 | 13.1 | 11.7 | 11.6 | 11.4 | 10.3 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Devout Gloves (16692) | 8.7 |  |  | 1.9 | 10.6 | 11.7 | 10.6 | 10.5 | 10.2 | 9.2 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Wildheart Gloves (16717) | 6.3 |  |  | 2.8 | 9.1 | 10.0 | 9.1 | 8.9 | 8.8 | 8.5 | 8.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 1610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 38.7 |  |  |  | 38.7 | 54.6 | 38.7 | 46.0 | 33.6 | 41.8 | 64.4 | top, current |  |
| 2 | Lover's Guile (278965) | 24.6 |  |  |  | 24.6 | 53.3 | 24.6 | 28.9 | 24.4 | 24.8 | 37.1 | top |  |
| 3 | Moonsplitter Cord (278308) | 21.9 |  |  |  | 21.9 | 50.4 | 21.9 | 25.7 | 22.7 | 24.3 | 38.4 | top |  |
| 4 | Darklash Girdle (278951) | 34.4 |  |  |  | 34.4 | 49.6 | 34.4 | 37.5 | 33.7 | 33.4 | 46.6 | top |  |
| 5 | Blackmaw Chain Belt (280067) | 27.6 |  |  |  | 27.6 | 39.3 | 27.6 | 32.3 | 26.0 | 29.3 | 45.9 | top, guide |  |
| 6 | Belt of Endless Marches (278256) | 28.2 |  |  |  | 28.2 | 44.2 | 28.2 | 33.8 | 28.7 | 29.8 | 45.2 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 28.2 |  |  |  | 28.2 | 43.1 | 28.2 | 27.6 | 26.1 | 24.2 | 24.5 | top |  |
| 8 | Marksman's Girdle (22232) | 17.3 |  |  |  | 17.3 | 42.5 | 17.3 | 21.5 | 17.5 | 19.2 | 31.2 | top |  |
| 9 | Waistband of Ala'ro (278320) | 25.1 |  |  |  | 25.1 | 42.0 | 25.1 | 24.5 | 23.1 | 20.9 | 21.2 | top |  |
| 10 | Wildkeeper's Cord (278204) | 15.8 |  |  |  | 15.8 | 38.1 | 15.8 | 15.3 | 14.7 | 13.2 | 13.4 | top |  |
| 11 | Girdle of The Five Thunders (227018) | 19.1 |  |  | 1.7 | 20.8 | 37.2 | 20.8 | 20.3 | 19.3 | 18.0 | 18.2 | top |  |
| 12 | Vosh'gajin's Strand (13962) | 23.7 |  |  |  | 23.7 | 28.0 | 23.7 | 24.5 | 18.9 | 24.6 | 35.8 | top |  |
| 13 | Veilpiercer Girdle (280070) | 23.7 |  |  |  | 23.7 | 29.6 | 23.7 | 26.6 | 19.1 | 23.8 | 34.4 | top |  |
| 14 | Warpwood Binding (18393) | 23.6 |  |  |  | 23.6 | 33.2 | 23.6 | 24.8 | 22.6 | 22.3 | 30.4 | top, guide |  |
| 15 | Bloodmail Belt (14614) | 22.6 |  |  | 2.0 | 24.6 | 33.1 | 24.6 | 26.9 | 24.0 | 23.8 | 30.8 | top |  |
| 16 | Girdle of Soothing Winds (278295) | 28.0 |  |  |  | 28.0 | 32.5 | 28.0 | 26.1 | 25.9 | 23.5 | 24.2 | top |  |
| 17 | Belt of the Trickster (22325) | 18.3 |  |  |  | 18.3 | 30.3 | 18.3 | 22.9 | 18.7 | 19.8 | 32.4 | top |  |
| 18 | Sash of the Grand Hunt (22207) | 22.5 |  |  |  | 22.5 | 32.0 | 22.5 | 25.4 | 21.9 | 21.5 | 30.3 | top |  |
| 19 | Starcaller Cord (279489) | 26.5 |  |  |  | 26.5 | 31.8 | 26.5 | 26.4 | 25.1 | 22.6 | 23.2 | top |  |
| 20 | Scalegut Belt (275617) | 22.7 |  |  |  | 22.7 | 31.4 | 22.7 | 25.4 | 21.6 | 21.0 | 29.4 | top, guide |  |
| 21 | Webwoven Sash (278659) | 15.6 |  |  |  | 15.6 | 31.4 | 15.6 | 15.4 | 14.8 | 13.0 | 13.2 | top |  |
| 22 | Winterhide Cinch (278616) | 25.0 |  |  |  | 25.0 | 30.9 | 25.0 | 20.9 | 24.3 | 21.5 | 22.4 | top |  |
| 23 | Belt of Faded Steps (278416) | 26.4 |  |  |  | 26.4 | 30.8 | 26.4 | 24.5 | 24.3 | 22.3 | 23.1 | top |  |
| 24 | Foresight Girdle of Agility (13387, suffix 362) | 16.8 |  |  |  | 16.8 | 27.9 | 16.8 | 20.9 | 17.0 | 18.6 | 30.1 | top |  |
| 25 | Grovemender's Cinch (278392) | 25.7 |  |  |  | 25.7 | 30.0 | 25.7 | 23.8 | 23.7 | 21.9 | 22.5 | top |  |
| 26 | Dinosaur Hide Belt (287040) | 22.0 |  |  |  | 22.0 | 29.8 | 22.0 | 24.2 | 20.9 | 19.9 | 27.1 | top |  |
| 27 | Masterwork Girdle of Agility (10269, suffix 362) | 16.3 |  |  |  | 16.3 | 27.3 | 16.3 | 20.3 | 16.5 | 18.2 | 29.6 | top |  |
| 28 | Mercurial Girdle of Agility (10154, suffix 362) | 16.2 |  |  |  | 16.2 | 27.2 | 16.2 | 20.2 | 16.4 | 18.1 | 29.5 | top |  |
| 29 | Triumphant Girdle of Agility (15683, suffix 362) | 16.0 |  |  |  | 16.0 | 27.0 | 16.0 | 20.1 | 16.3 | 18.0 | 29.4 | top |  |
| 30 | Stormpike Mail Girdle (19092) | 21.1 |  |  |  | 21.1 | 29.3 | 21.1 | 23.4 | 20.6 | 20.0 | 27.0 | top, guide |  |
| 31 | Magnificent Belt of Agility (15673, suffix 361) | 15.4 |  |  |  | 15.4 | 25.9 | 15.4 | 19.2 | 15.6 | 17.2 | 28.1 | top |  |
| 32 | Cord of The Five Thunders (227008) | 22.2 |  |  | 1.7 | 23.9 | 27.6 | 23.9 | 22.1 | 22.1 | 20.4 | 21.1 | top |  |
| 34 | Might of the Timbermaw (19044) | 18.7 |  |  |  | 18.7 | 27.4 | 18.7 | 21.5 | 18.5 | 19.1 | 27.3 | top |  |
| 37 | Shadowcraft Belt (16713) | 16.8 |  |  | 1.6 | 18.4 | 26.6 | 18.4 | 21.2 | 18.3 | 18.6 | 26.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Nagmara's Whipping Belt (11866) | 21.8 |  |  |  | 21.8 | 24.1 | 21.8 | 23.0 | 16.7 | 20.7 | 26.7 | top |  |
| 40 | Beaststalker's Belt (16680) | 18.0 |  |  | 1.6 | 19.7 | 26.6 | 19.7 | 21.5 | 19.2 | 19.2 | 25.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Highlander's Chain Girdle (20043) | 20.4 |  |  | 1.6 | 22.0 | 25.3 | 22.0 | 20.2 | 19.8 | 18.5 | 19.2 | top |  |
| 50 | Highlander's Mail Girdle (20044) | 20.3 |  |  | 1.3 | 21.6 | 25.2 | 21.6 | 19.9 | 20.1 | 18.2 | 18.8 | set partner |  |
| 57 | Sash of The Five Thunders (227010) | 19.7 |  |  | 1.7 | 21.5 | 24.4 | 21.5 | 20.4 | 19.9 | 18.1 | 18.5 | set partner |  |
| 76 | Cord of Elements (16673) | 15.8 |  |  | 1.9 | 17.7 | 21.6 | 17.7 | 17.8 | 17.4 | 15.9 | 16.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Highlander's Leather Girdle (20045) | 17.0 |  |  | 1.6 | 18.6 | 21.5 | 18.6 | 16.9 | 16.9 | 15.9 | 16.6 | set partner |  |
| 80 | Highlander's Lizardhide Girdle (20046) | 16.9 |  |  | 1.3 | 18.2 | 21.5 | 18.2 | 16.6 | 17.1 | 15.6 | 16.1 | set partner |  |
| 96 | Cadaverous Belt (14636) | 16.3 |  |  | 0.5 | 16.7 | 19.2 | 16.7 | 17.2 | 15.1 | 15.4 | 19.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 118 | Wildheart Belt (16716) | 11.7 |  |  | 2.8 | 14.5 | 16.3 | 14.5 | 14.4 | 14.1 | 12.8 | 12.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Dreadmist Belt (16702) | 11.3 |  |  | 1.9 | 13.3 | 15.5 | 13.3 | 13.3 | 13.1 | 11.6 | 11.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Magister's Belt (16685) | 10.1 |  |  | 1.9 | 12.1 | 14.6 | 12.1 | 12.2 | 12.3 | 11.1 | 11.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Devout Belt (16696) | 8.0 |  |  | 1.9 | 9.9 | 11.4 | 9.9 | 9.9 | 10.0 | 9.2 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (51 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 41.8 |  |  |  | 41.8 | 77.0 | 41.8 | 47.5 | 40.9 | 42.0 | 62.8 | top |  |
| 2 | Prestor's Stride (278553) | 38.9 |  |  |  | 38.9 | 69.3 | 38.9 | 44.0 | 38.1 | 37.7 | 52.8 | top |  |
| 3 | Nightsaber Leggings (279488) | 34.4 |  |  |  | 34.4 | 64.4 | 34.4 | 40.1 | 33.8 | 33.3 | 49.7 | top |  |
| 4 | Dusksong Dungarees (278294) | 42.3 |  |  |  | 42.3 | 63.1 | 42.3 | 44.0 | 43.1 | 39.6 | 57.4 | top, current |  |
| 5 | Greatbear Legguards (278958) | 46.2 |  |  |  | 46.2 | 59.5 | 46.2 | 47.6 | 41.2 | 44.8 | 59.9 | top | yes |
| 6 | Legguards of the Chromatic Defier (12903) | 39.2 |  |  |  | 39.2 | 58.6 | 39.2 | 45.6 | 38.9 | 39.0 | 57.7 | top, guide |  |
| 7 | Leggings of Borrowed Flesh (278436) | 37.2 |  |  |  | 37.2 | 57.6 | 37.2 | 42.2 | 37.2 | 39.1 | 57.8 | top |  |
| 8 | Sentinel's Leather Pants (22749) | 39.7 |  |  |  | 39.7 | 57.4 | 39.7 | 44.0 | 38.5 | 37.8 | 54.8 | top |  |
| 9 | Plaguehound Leggings (18736) | 24.1 |  |  |  | 24.1 | 54.1 | 24.1 | 30.3 | 24.7 | 26.4 | 43.7 | top |  |
| 10 | Overgrowth Leggings (279516) | 34.8 |  |  |  | 34.8 | 52.9 | 34.8 | 33.9 | 32.0 | 29.1 | 29.4 | top |  |
| 11 | Leggings of the White Summit (278319) | 29.7 |  |  |  | 29.7 | 51.7 | 29.7 | 27.8 | 26.9 | 23.9 | 25.0 | top |  |
| 12 | Dreadspun Legwraps (278934) | 25.9 |  |  |  | 25.9 | 51.0 | 25.9 | 24.5 | 24.5 | 20.4 | 22.2 | top |  |
| 13 | Warstrife Leggings (11821) | 35.0 |  |  |  | 35.0 | 42.9 | 35.0 | 38.8 | 29.6 | 35.3 | 50.9 | top |  |
| 14 | Spiritcaller Leggings (280954) | 40.4 |  |  | 2.2 | 42.6 | 48.6 | 42.6 | 40.3 | 38.8 | 36.3 | 37.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Leggings of Forgotten Duty (278248) | 41.1 |  |  |  | 41.1 | 46.6 | 41.1 | 41.5 | 33.2 | 38.9 | 48.4 | top |  |
| 16 | Beaststalker's Pants (16678) | 29.8 |  |  | 1.6 | 31.4 | 47.0 | 31.4 | 36.5 | 31.4 | 32.7 | 47.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Leggings of Destruction (18524) | 35.9 |  |  |  | 35.9 | 47.5 | 35.9 | 37.1 | 34.0 | 32.3 | 41.1 | top, guide |  |
| 18 | Wildweave Pants (278389) | 22.1 |  |  |  | 22.1 | 46.9 | 22.1 | 21.7 | 20.9 | 18.9 | 19.0 | top |  |
| 19 | Kaldorei Resistance Leggings (278511) | 36.8 |  |  |  | 36.8 | 46.3 | 36.8 | 38.2 | 34.8 | 33.1 | 39.1 | top |  |
| 20 | Leggings of Ancient Council (278443) | 39.5 |  |  |  | 39.5 | 45.5 | 39.5 | 36.5 | 35.8 | 33.2 | 34.4 | top |  |
| 21 | Spearfisher's Waders (287031) | 27.5 |  |  |  | 27.5 | 40.0 | 27.5 | 32.0 | 26.8 | 30.2 | 45.4 | top |  |
| 22 | Sentinel's Lizardhide Pants (22750) | 35.9 |  |  |  | 35.9 | 45.4 | 35.9 | 37.5 | 34.5 | 33.0 | 38.9 | top |  |
| 23 | Leggings of Freedom and Sorrow (270115) | 30.3 |  |  |  | 30.3 | 40.7 | 30.3 | 34.8 | 26.3 | 30.6 | 45.1 | top |  |
| 24 | Savage Gladiator Leggings (11728) | 31.4 |  |  | 1.5 | 32.9 | 44.7 | 32.9 | 36.2 | 31.5 | 31.1 | 41.8 | top |  |
| 25 | Kilt of The Five Thunders (227005) | 25.8 |  |  | 1.7 | 27.6 | 44.6 | 27.6 | 26.8 | 25.4 | 23.6 | 23.8 | set partner |  |
| 27 | Masterwork Legplates of Agility (10273, suffix 371) | 24.6 |  |  |  | 24.6 | 40.8 | 24.6 | 30.5 | 24.8 | 27.2 | 43.8 | top |  |
| 28 | Spiritcaller Pants (280947) | 37.6 |  |  | 0.4 | 38.1 | 43.6 | 38.1 | 36.0 | 34.6 | 31.3 | 32.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 29 | Spiritcaller Kilt (280960) | 37.6 |  |  | 0.7 | 38.3 | 43.0 | 38.3 | 37.3 | 34.9 | 32.2 | 32.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Spiritcaller Leggings (273932) | 35.4 |  |  | 2.2 | 37.5 | 42.8 | 37.5 | 35.4 | 34.1 | 31.9 | 33.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 31 | Tristam Legguards (12964) | 33.8 |  |  |  | 33.8 | 39.2 | 33.8 | 35.3 | 29.7 | 32.3 | 42.8 | top, guide |  |
| 32 | Bloodmail Legguards (14612) | 31.0 |  |  | 2.0 | 33.1 | 42.7 | 33.1 | 35.1 | 31.8 | 30.8 | 37.9 | set partner |  |
| 33 | Cured Staghide Leggings (276339) | 27.6 |  |  |  | 27.6 | 36.9 | 27.6 | 31.9 | 23.3 | 28.6 | 42.5 | top |  |
| 34 | Mercurial Legguards of Agility (10162, suffix 370) | 24.0 |  |  |  | 24.0 | 39.6 | 24.0 | 29.6 | 24.2 | 26.5 | 42.5 | top |  |
| 35 | Triumphant Legplates of Agility (15685, suffix 370) | 24.0 |  |  |  | 24.0 | 39.6 | 24.0 | 29.6 | 24.2 | 26.5 | 42.5 | top |  |
| 36 | Magnificent Leggings of Agility (15676, suffix 370) | 23.7 |  |  |  | 23.7 | 39.2 | 23.7 | 29.3 | 23.9 | 26.2 | 42.2 | top |  |
| 38 | Shadowcraft Pants (16709) | 24.2 |  |  | 1.6 | 25.8 | 39.6 | 25.8 | 31.0 | 25.9 | 26.6 | 41.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Legguards of Bitter Cold (278611) | 35.4 |  |  |  | 35.4 | 41.1 | 35.4 | 33.3 | 32.5 | 30.1 | 30.9 | top |  |
| 40 | Kilt of Eternal Devotion (278967) | 34.8 |  |  |  | 34.8 | 40.4 | 34.8 | 32.7 | 32.2 | 29.5 | 30.2 | top |  |
| 44 | Defias Enforcer's Legguards (276746) | 14.4 |  |  |  | 14.4 | 38.9 | 14.4 | 18.6 | 14.9 | 16.6 | 28.0 | unvalued: set not in the sim |  |
| 48 | Spiritcaller Pants (273936) | 32.6 |  |  | 0.4 | 33.0 | 37.9 | 33.0 | 31.1 | 30.0 | 27.1 | 28.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 56 | Spiritcaller Kilt (276538) | 32.1 |  |  | 0.7 | 32.8 | 36.8 | 32.8 | 32.0 | 29.9 | 27.6 | 28.1 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 58 | Legplates of The Five Thunders (227020) | 30.2 |  |  | 1.7 | 31.9 | 36.2 | 31.9 | 31.2 | 29.7 | 27.6 | 27.8 | set partner |  |
| 88 | Leggings of The Five Thunders (227012) | 25.0 |  |  | 1.7 | 26.8 | 30.0 | 26.8 | 26.1 | 24.7 | 22.5 | 22.8 | set partner |  |
| 95 | Magister's Leggings (16687) | 12.8 |  |  | 1.9 | 14.8 | 28.8 | 14.8 | 14.6 | 14.2 | 12.6 | 12.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Stormshroud Pants (15057) | 20.3 |  |  | 0.6 | 20.9 | 25.7 | 20.9 | 19.4 | 18.2 | 20.7 | 28.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 103 | Kilt of Elements (16668) | 21.5 |  |  | 1.9 | 23.4 | 27.6 | 23.4 | 23.2 | 22.2 | 20.5 | 20.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Cadaverous Leggings (14638) | 22.4 |  |  | 0.5 | 22.8 | 26.0 | 22.8 | 23.1 | 20.6 | 20.3 | 24.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 122 | Wildheart Kilt (16719) | 19.1 |  |  | 2.8 | 21.9 | 24.4 | 21.9 | 21.5 | 20.7 | 19.1 | 19.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Leggings (16699) | 15.2 |  |  | 1.9 | 17.1 | 18.9 | 17.1 | 16.9 | 16.3 | 14.5 | 14.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | The Postmaster's Trousers (13389) | 14.9 |  |  | 1.5 | 16.4 | 18.5 | 16.4 | 16.2 | 15.9 | 14.4 | 14.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Devout Skirt (16694) | 13.0 |  |  | 1.9 | 15.0 | 16.6 | 15.0 | 14.8 | 14.4 | 12.8 | 12.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 1676 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 30.8 |  |  |  | 30.8 | 61.5 | 30.8 | 35.1 | 30.6 | 30.7 | 43.4 | top |  |
| 2 | Ashleaf Treads (278409) | 30.4 |  |  |  | 30.4 | 50.1 | 30.4 | 31.3 | 24.9 | 27.1 | 32.7 | top |  |
| 3 | Summitrider Footpads (278274) | 19.8 |  |  |  | 19.8 | 48.4 | 19.8 | 19.4 | 18.5 | 16.4 | 16.6 | top |  |
| 4 | Pulsewalker Boots (278919) | 32.3 |  |  |  | 32.3 | 47.6 | 32.3 | 35.7 | 31.3 | 31.7 | 46.2 | top, current | yes |
| 5 | Stillwater Striders (278930) | 29.8 |  |  |  | 29.8 | 45.6 | 29.8 | 33.8 | 29.4 | 29.8 | 45.4 | top |  |
| 6 | Boots of Hidden Tracks (278503) | 25.6 |  |  |  | 25.6 | 42.0 | 25.6 | 31.9 | 26.1 | 27.5 | 44.8 | top |  |
| 7 | Ash Covered Boots (18716) | 26.3 |  |  |  | 26.3 | 36.0 | 26.3 | 30.8 | 23.6 | 28.3 | 44.6 | top |  |
| 8 | Windreaver Greaves (13967) | 19.2 |  |  |  | 19.2 | 44.5 | 19.2 | 23.2 | 19.3 | 20.8 | 32.2 | top |  |
| 9 | Bloodmail Boots (14616) | 21.6 |  |  | 2.0 | 23.6 | 43.9 | 23.6 | 24.9 | 22.6 | 21.9 | 26.6 | top |  |
| 10 | Foreststalker Treads (278480) | 29.0 |  |  |  | 29.0 | 42.4 | 29.0 | 31.9 | 28.2 | 27.8 | 40.6 | top |  |
| 11 | Grovewalker Treads (278211) | 16.4 |  |  |  | 16.4 | 41.2 | 16.4 | 20.4 | 16.8 | 18.7 | 30.1 | top |  |
| 12 | Drudge Boots (21532) | 27.9 |  |  |  | 27.9 | 38.5 | 27.9 | 31.2 | 26.3 | 26.2 | 36.7 | top |  |
| 13 | Beaststalker's Boots (16675) | 23.8 |  |  | 1.6 | 25.4 | 37.7 | 25.4 | 29.6 | 25.1 | 25.8 | 37.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Highlander's Chain Greaves (20050) | 25.9 |  |  | 1.6 | 27.6 | 37.5 | 27.6 | 30.4 | 26.7 | 26.0 | 34.8 | top, guide |  |
| 15 | Highlander's Mail Greaves (20051) | 25.9 |  |  | 1.3 | 27.2 | 37.2 | 27.2 | 30.1 | 26.3 | 25.6 | 34.5 | top |  |
| 16 | Spiritcaller Treads (280953) | 30.3 |  |  | 2.2 | 32.5 | 37.1 | 32.5 | 30.4 | 29.5 | 28.2 | 29.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Wind Dancer Boots (13260) | 20.9 |  |  |  | 20.9 | 29.7 | 20.9 | 24.6 | 19.5 | 23.3 | 37.0 | top |  |
| 18 | Timmy's Galoshes (13402) | 24.7 |  |  |  | 24.7 | 36.1 | 24.7 | 28.3 | 24.4 | 24.4 | 34.8 | top, guide |  |
| 19 | Shadowcraft Boots (16711) | 18.5 |  |  | 1.6 | 20.1 | 35.8 | 20.1 | 24.5 | 20.4 | 21.3 | 33.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Savage Gladiator Greaves (11731) | 24.0 |  |  | 1.5 | 25.5 | 35.1 | 25.5 | 28.3 | 24.6 | 24.5 | 33.4 | top, guide |  |
| 21 | Swiftdart Battleboots (13284) | 24.0 |  |  |  | 24.0 | 34.7 | 24.0 | 27.3 | 23.6 | 23.6 | 33.4 | top, guide |  |
| 22 | Mongoose Boots (18506) | 19.6 |  |  |  | 19.6 | 32.2 | 19.6 | 24.4 | 20.0 | 21.1 | 34.4 | top |  |
| 23 | Octoclaw Chain Boots (280017) | 25.1 |  |  |  | 25.1 | 33.4 | 25.1 | 27.1 | 24.2 | 23.0 | 29.5 | top |  |
| 24 | Spiritcaller Treads (273935) | 26.8 |  |  | 2.2 | 29.0 | 33.2 | 29.0 | 27.0 | 26.3 | 25.1 | 25.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Boots of Ferocity (22472) | 24.1 |  |  |  | 24.1 | 30.8 | 24.1 | 26.7 | 20.7 | 23.9 | 33.1 | top |  |
| 27 | Fleetfoot Greaves (11627) | 21.0 |  |  |  | 21.0 | 32.3 | 21.0 | 24.8 | 20.9 | 21.7 | 32.6 | top |  |
| 28 | Swiftwalker Boots (12553) | 19.0 |  |  |  | 19.0 | 30.7 | 19.0 | 23.4 | 19.3 | 20.4 | 32.5 | top |  |
| 31 | Spiritcaller Boots (280959) | 28.0 |  |  | 0.7 | 28.7 | 32.1 | 28.7 | 27.9 | 26.0 | 24.3 | 24.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 34 | Highlander's Leather Boots (20052) | 21.8 |  |  | 1.6 | 23.4 | 31.3 | 23.4 | 25.7 | 22.4 | 21.8 | 28.9 | top |  |
| 40 | Flickerstep Treads (278937) | 26.1 |  |  |  | 26.1 | 30.0 | 26.1 | 25.6 | 24.3 | 22.5 | 22.7 | top |  |
| 44 | Highlander's Lizardhide Boots (20053) | 21.3 |  |  | 1.3 | 22.6 | 29.0 | 22.6 | 24.1 | 21.7 | 20.4 | 25.3 | set partner |  |
| 46 | Spiritcaller Greaves (280945) | 25.2 |  |  | 0.4 | 25.6 | 28.7 | 25.6 | 25.0 | 23.3 | 21.2 | 21.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 47 | Snowrunners (278656) | 25.2 |  |  |  | 25.2 | 28.4 | 25.2 | 24.5 | 23.1 | 21.2 | 21.4 | top |  |
| 49 | Treads of The Five Thunders (227023) | 23.6 |  |  | 1.7 | 25.3 | 28.3 | 25.3 | 24.6 | 23.4 | 21.9 | 22.2 | top |  |
| 52 | Spiritcaller Boots (276541) | 24.4 |  |  | 0.7 | 25.1 | 28.1 | 25.1 | 24.4 | 22.8 | 21.3 | 21.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 54 | Slippers of The Five Thunders (227007) | 23.0 |  |  | 1.7 | 24.7 | 27.7 | 24.7 | 24.1 | 22.9 | 21.4 | 21.5 | set partner |  |
| 77 | Spiritcaller Greaves (273939) | 21.8 |  |  | 0.4 | 22.3 | 24.9 | 22.3 | 21.7 | 20.2 | 18.4 | 18.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 88 | Boots of Elements (16670) | 16.0 |  |  | 1.9 | 17.9 | 23.7 | 17.9 | 19.3 | 17.0 | 17.7 | 22.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Greaves of The Five Thunders (227015) | 19.2 |  |  | 1.7 | 20.9 | 23.2 | 20.9 | 20.3 | 19.3 | 17.7 | 17.8 | set partner |  |
| 108 | Cadaverous Walkers (14641) | 18.1 |  |  | 0.5 | 18.6 | 20.6 | 18.6 | 18.2 | 16.8 | 14.6 | 15.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 136 | Dreadmist Sandals (16704) | 13.7 |  |  | 1.9 | 15.6 | 17.1 | 15.6 | 15.4 | 14.7 | 12.8 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | The Postmaster's Treads (13391) | 13.6 |  |  | 1.5 | 15.2 | 17.0 | 15.2 | 15.0 | 14.6 | 12.9 | 13.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 145 | Defias Enforcer's Prowlers (287021) | 14.5 |  |  |  | 14.5 | 16.1 | 14.5 | 14.2 | 13.1 | 11.5 | 11.8 | unvalued: set not in the sim |  |
| 148 | Wildheart Boots (16715) | 11.7 |  |  | 2.8 | 14.5 | 15.9 | 14.5 | 14.3 | 13.7 | 12.3 | 12.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Magister's Boots (16682) | 9.9 |  |  | 1.9 | 11.8 | 13.2 | 11.8 | 11.7 | 11.5 | 10.5 | 10.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Stormcloth Boots (10039) | 11.5 |  |  |  | 11.5 | 12.5 | 11.5 | 11.1 | 10.4 | 9.7 | 9.9 | unvalued: set not in the sim |  |
| 168 | Devout Sandals (16691) | 9.2 |  |  | 1.9 | 11.1 | 12.3 | 11.1 | 11.0 | 10.7 | 9.5 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (51 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 12.5 |  |  |  | 12.5 | 40.2 | 12.5 | 15.3 | 12.7 | 12.6 | 20.2 | top |  |
| 2 | Band of Fallen Ambition (280212) | 9.7 |  |  |  | 9.7 | 39.3 | 9.7 | 12.6 | 10.4 | 12.0 | 19.9 | top |  |
| 3 | The Uncertain Circle (278945) | 19.7 |  |  |  | 19.7 | 32.5 | 19.7 | 21.6 | 21.0 | 20.8 | 32.6 | top, current | yes |
| 4 | Drakeclaw Band of Eluding (10795, suffix 1769) | 14.2 |  |  |  | 14.2 | 20.2 | 14.2 | 17.9 | 11.9 | 18.2 | 32.0 | top |  |
| 4 | Drakeclaw Band of the Monkey (10795, suffix 609) | 13.5 |  |  |  | 13.5 | 19.3 | 13.5 | 16.3 | 11.9 | 14.4 | 22.7 | top |  |
| 5 | Cutthroat's Signet (272408) | 10.5 |  |  |  | 10.5 | 31.6 | 10.5 | 13.5 | 10.9 | 11.5 | 19.5 | top, guide |  |
| 6 | Signet of Darkhallow (278981) | 10.4 |  |  |  | 10.4 | 30.2 | 10.4 | 10.9 | 10.7 | 9.2 | 9.7 | top |  |
| 7 | Warden's Signet of Vigilance (275984) | 23.2 |  |  |  | 23.2 | 27.4 | 23.2 | 21.7 | 19.6 | 21.5 | 27.1 | top, current | yes |
| 8 | Don Julio's Band (19325) | 10.7 |  |  |  | 10.7 | 26.4 | 10.7 | 9.3 | 9.7 | 8.5 | 9.2 | top |  |
| 9 | Nordrassil's Ward (279518) | 22.4 |  |  |  | 22.4 | 24.7 | 22.4 | 23.4 | 17.6 | 20.6 | 26.0 | top |  |
| 10 | Watcher's Signet of Vigilance (275980) | 21.7 |  |  |  | 21.7 | 25.7 | 21.7 | 20.2 | 18.2 | 20.4 | 26.0 | top, guide |  |
| 11 | Prismatic Band of Eluding (12017, suffix 1772) | 10.3 |  |  |  | 10.3 | 16.4 | 10.3 | 13.6 | 9.8 | 13.8 | 25.6 | top |  |
| 12 | Warden's Signet of Ferocity (275981) | 10.6 |  |  |  | 10.6 | 25.6 | 10.6 | 10.5 | 9.8 | 8.4 | 8.7 | top |  |
| 13 | Band of the Bound Wyrm (278395) | 7.0 |  |  |  | 7.0 | 25.4 | 7.0 | 6.8 | 6.4 | 5.8 | 6.0 | top |  |
| 14 | Ring of Last Light (278311) | 11.9 |  |  |  | 11.9 | 25.0 | 11.9 | 10.4 | 10.9 | 9.8 | 10.5 | top |  |
| 15 | Jungle Ring of Eluding (12016, suffix 1770) | 9.8 |  |  |  | 9.8 | 15.5 | 9.8 | 13.0 | 9.3 | 13.2 | 24.4 | top |  |
| 16 | Basaltus' Seal (278269) | 16.9 |  |  |  | 16.9 | 18.5 | 16.9 | 17.4 | 13.8 | 19.4 | 24.1 | top |  |
| 17 | Watcher's Signet of Ferocity (275976) | 9.2 |  |  |  | 9.2 | 24.0 | 9.2 | 9.1 | 8.5 | 7.3 | 7.5 | top |  |
| 18 | Tarnished Elven Ring (18500) | 4.6 |  |  |  | 4.6 | 23.8 | 4.6 | 6.9 | 5.4 | 6.2 | 12.3 | top |  |
| 19 | Tracker's Signet of Vigilance (275975) | 19.6 |  |  |  | 19.6 | 23.4 | 19.6 | 17.9 | 16.7 | 18.4 | 23.4 | top, guide |  |
| 20 | Dark Iron Ring of Eluding (11945, suffix 1766) | 9.3 |  |  |  | 9.3 | 14.5 | 9.3 | 12.3 | 8.8 | 12.6 | 23.2 | top |  |
| 21 | Arctic Ring of Eluding (12014, suffix 1766) | 9.3 |  |  |  | 9.3 | 14.5 | 9.3 | 12.3 | 8.8 | 12.6 | 23.2 | top |  |
| 22 | Swamp Ring of Eluding (12015, suffix 1766) | 9.3 |  |  |  | 9.3 | 14.5 | 9.3 | 12.3 | 8.8 | 12.6 | 23.2 | top |  |
| 23 | Ring of Root and Star (278506) | 18.8 |  |  |  | 18.8 | 22.8 | 18.8 | 16.3 | 17.1 | 17.0 | 20.0 | top |  |
| 24 | Ring of Awareness (272409) | 16.4 |  |  |  | 16.4 | 18.1 | 16.4 | 17.8 | 12.0 | 16.5 | 22.4 | top |  |
| 25 | Tracker's Signet of Ferocity (275972) | 7.6 |  |  |  | 7.6 | 22.2 | 7.6 | 7.6 | 7.1 | 6.0 | 6.2 | top |  |
| 26 | Initiate's Signet of Ferocity (275968) | 6.8 |  |  |  | 6.8 | 21.3 | 6.8 | 6.7 | 6.3 | 5.3 | 5.5 | top |  |
| 27 | Nighthunt Signet (278547) | 15.1 |  |  |  | 15.1 | 21.1 | 15.1 | 16.9 | 15.2 | 15.2 | 20.4 | top |  |
| 28 | Innervating Band (18701) | 11.4 |  |  |  | 11.4 | 19.4 | 11.4 | 14.7 | 11.9 | 12.4 | 21.1 | top |  |
| 29 | Venomvessel Ring (280015) | 5.5 |  |  |  | 5.5 | 21.0 | 5.5 | 5.5 | 5.0 | 3.9 | 4.1 | top |  |
| 30 | Jasper Link of Eluding (11978, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 31 | Peridot Circle of Eluding (11979, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 32 | Opal Ring of Eluding (11980, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 33 | Quicksilver Ring of Eluding (11991, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 35 | Obsidian Band of Eluding (12004, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 36 | Granite Ring of Eluding (12005, suffix 1760) | 8.4 |  |  |  | 8.4 | 12.6 | 8.4 | 10.9 | 7.7 | 11.3 | 20.9 | top |  |
| 38 | Initiate's Signet of Vigilance (275971) | 16.5 |  |  |  | 16.5 | 20.1 | 16.5 | 14.7 | 14.2 | 15.8 | 20.0 | top |  |
| 45 | Ezra's Seal of Authenticity (276396) | 14.2 |  |  |  | 14.2 | 16.1 | 14.2 | 15.3 | 11.8 | 14.0 | 19.5 | top |  |
| 46 | Band of the Steadfast Hero (22331) | 15.1 |  |  |  | 15.1 | 16.6 | 15.1 | 16.1 | 11.4 | 14.5 | 19.2 | top |  |
| 49 | Band of the Better Half (284716) | 14.6 |  |  |  | 14.6 | 18.7 | 14.6 | 11.2 | 14.9 | 13.0 | 13.4 | top |  |
| 50 | Myrmidon's Signet (2246) | 14.0 |  |  |  | 14.0 | 18.6 | 14.0 | 15.4 | 13.5 | 12.7 | 16.9 | top, guide |  |
| 51 | Protector's Band (19514) | 11.5 |  |  |  | 11.5 | 17.8 | 11.5 | 13.8 | 11.7 | 12.1 | 18.5 | top |  |
| 54 | Purified Loop (278927) | 14.4 |  |  |  | 14.4 | 16.1 | 14.4 | 15.4 | 11.5 | 13.6 | 17.5 | top |  |
| 56 | Ring of Demonic Potency (18315) | 12.6 |  |  |  | 12.6 | 13.8 | 12.6 | 13.7 | 9.1 | 12.3 | 16.9 | top |  |
| 57 | Warden's Signet of Brilliance (275982) | 14.6 |  |  |  | 14.6 | 16.7 | 14.6 | 13.0 | 13.2 | 11.9 | 12.7 | top |  |
| 58 | Ring of Violet Diamonds (278921) | 12.7 |  |  |  | 12.7 | 16.5 | 12.7 | 9.7 | 13.3 | 12.6 | 12.7 | top |  |
| 61 | Dragonslayer's Signet (18403) | 13.3 |  |  |  | 13.3 | 15.7 | 13.3 | 11.9 | 12.5 | 11.0 | 11.6 | top |  |
| 62 | Naglering (11669) | 12.7 | 0.2 |  |  | 13.0 | 14.2 | 13.0 | 13.6 | 10.0 | 11.9 | 15.3 | top |  |
| 66 | Ring of Feral Hunger (279512) | 12.9 |  |  |  | 12.9 | 14.7 | 12.9 | 12.8 | 12.4 | 11.4 | 11.5 | top |  |
| 98 | The Postmaster's Seal (13392) | 6.1 |  |  | 1.5 | 7.6 | 8.2 | 7.6 | 7.5 | 7.3 | 6.8 | 6.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (52 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 14.9 |  |  |  | 14.9 | 16.7 | 14.9 | 18.0 | 10.9 | 18.5 | 30.2 | top |  |
| 2 | Stormpike Insignia Rank 6 (17904) | 12.2 |  |  |  | 12.2 | 15.5 | 12.2 | 15.1 | 10.3 | 16.5 | 29.9 | top, guide: unmodelled use |  |
| 3 | Arena Grand Master (19024) | 6.1 | 11.0 |  |  | 17.1 | 18.7 | 17.1 | 18.5 | 16.1 | 19.2 | 25.9 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 14.2 | -0.2 |  |  | 14.0 | 15.3 | 14.0 | 16.0 | 8.3 | 16.1 | 24.3 | top, guide |  |
| 5 | Vigilance Charm (18370) | 2.0 | 21.0 |  |  | 23.0 | 23.3 | 23.0 | 22.9 | 22.9 | 23.1 | 23.1 | top, current |  |
| 6 | Seed of Eternity (278208) | 15.9 |  |  |  | 15.9 | 17.4 | 15.9 | 17.5 | 11.1 | 16.1 | 22.6 | top, current |  |
| 7 | The Lion Horn of Stormwind (14557) | 8.7 | 6.5 |  |  | 15.2 | 16.0 | 15.2 | 16.4 | 11.7 | 16.5 | 21.6 | top |  |
| 8 | Mark of Tyranny (13966) | 6.1 | 3.0 |  |  | 9.1 | 10.7 | 9.1 | 10.5 | 8.2 | 11.3 | 18.0 | top, guide |  |
| 9 | Prism of Duality (278304) | 0.0 | -0.0 |  |  | -0.0 | 16.5 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | top |  |
| 10 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 15.1 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 5.5 | 6.9 |  |  | 12.3 | 15.1 | 12.3 | 9.3 | 13.2 | 12.0 | 12.3 | top |  |
| 12 | Smotts' Compass (4130) | 6.1 |  |  |  | 6.1 | 7.7 | 6.1 | 7.5 | 5.1 | 8.3 | 14.9 | top |  |
| 13 | Stormpike Insignia Rank 3 (17901) | 6.1 |  |  |  | 6.1 | 7.7 | 6.1 | 7.5 | 5.1 | 8.3 | 14.9 | top, unvalued: unmodelled use |  |
| 14 | Stormpike Insignia Rank 4 (17902) | 6.1 |  |  |  | 6.1 | 7.7 | 6.1 | 7.5 | 5.1 | 8.3 | 14.9 | top, unvalued: unmodelled use |  |
| 15 | Stormpike Insignia Rank 5 (17903) | 6.1 |  |  |  | 6.1 | 7.7 | 6.1 | 7.5 | 5.1 | 8.3 | 14.9 | top, unvalued: unmodelled use |  |
| 16 | Cannonball Runner (13382) | 0.0 | 7.6 |  |  | 7.6 | 14.5 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | top |  |
| 17 | Smolderweb's Eye (13213) | 0.4 |  |  |  | 0.4 | 14.1 | 0.4 | 0.4 | 0.2 | 0.2 | 0.4 | top |  |
| 18 | The Hanging Thread (278939) | 10.2 |  |  |  | 10.2 | 12.4 | 10.2 | 10.6 | 10.3 | 7.1 | 8.5 | top |  |
| 19 | Chained Essence of Eranikus (10455) | 0.0 | 11.9 |  |  | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | top, guide |  |
| 20 | Fingerbreaker Stamp (276743) | 6.5 |  |  |  | 6.5 | 7.2 | 6.5 | 7.5 | 3.9 | 7.5 | 11.3 | top |  |
| 21 | Blackhand's Breadth (13965) | 4.5 | 5.6 |  |  | 10.0 | 11.3 | 10.0 | 8.7 | 9.5 | 9.3 | 9.8 | top |  |
| 22 | Cleansed Vilebranch Medallion (270275) | 1.2 |  |  |  | 1.2 | 11.1 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | top |  |
| 23 | Demon's Blood (10779) | 6.9 |  |  |  | 6.9 | 8.6 | 6.9 | 8.0 | 5.8 | 5.9 | 9.7 | top |  |
| 24 | Talisman of Arathor (20071) | 6.0 | 2.7 |  |  | 8.7 | 9.2 | 8.7 | 8.7 | 8.2 | 7.0 | 7.2 | top |  |
| 25 | Inverted Stopwatch (278975) | 5.9 |  |  |  | 5.9 | 8.3 | 5.9 | 4.3 | 6.4 | 5.5 | 5.7 | top |  |
| 27 | Force of Will (11810) | 4.4 | 0.6 |  |  | 4.9 | 5.4 | 4.9 | 5.6 | 3.2 | 5.6 | 8.1 | top |  |
| 28 | Talisman of Arathor (21117) | 5.0 | 2.6 |  |  | 7.7 | 8.1 | 7.7 | 7.6 | 7.2 | 6.2 | 6.4 | top |  |
| 29 | Scalding Flamehoof (280074) | 5.3 |  |  |  | 5.3 | 7.9 | 5.3 | 6.2 | 5.5 | 5.4 | 7.7 | top |  |
| 30 | Infernal Lasso (219345) | 1.6 | 5.9 |  |  | 7.5 | 7.6 | 7.5 | 7.4 | 7.3 | 7.5 | 7.5 | top |  |
| 31 | Hand of Justice (11815) | 1.1 | 6.1 |  |  | 7.2 | 7.4 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | top |  |
| 33 | Major Recombobulator (18637) | 0.0 | 6.9 |  |  | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | top |  |
| 35 | Highborne Research Tablet (260205) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top |  |
| 44 | Ultra-Flash Shadow Reflector (18639) | 3.3 |  |  |  | 3.3 | 5.1 | 3.3 | 4.0 | 4.3 | 1.1 | 2.8 | unvalued: unmodelled use |  |
| 80 | Heart of Noxxion (17744) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | 0.9 | 0.4 | 0.6 | 0.9 | unvalued: unmodelled use |  |
| 89 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 116 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (36 of 595 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 171.9 |  |  | 171.9 | 171.9 | 171.9 | 171.9 | 171.9 | 171.9 | 171.9 | top, current |  |
| 2 | Amalgamation Splitter (280207) | 11.0 | 13.2 | 64.9 |  | 89.1 | 96.5 | 89.1 | 92.1 | 89.5 | 89.9 | 98.0 | top |  |
| 3 | Stormwraith's Talon (278220) | 16.0 |  | 62.8 |  | 78.7 | 85.6 | 78.7 | 76.3 | 79.2 | 77.4 | 81.5 | top |  |
| 4 | Greenhammer (279261) | 9.7 |  | 55.8 |  | 65.5 | 83.8 | 65.5 | 67.3 | 65.5 | 65.0 | 69.8 | top, guide |  |
| 5 | Deathbringer (17068) | 0.0 | 12.9 | 69.1 |  | 81.9 | 81.9 | 81.9 | 81.9 | 81.9 | 81.9 | 81.9 | top |  |
| 6 | Bandalar's Grasp (278209) | 22.5 |  | 40.5 |  | 63.0 | 80.1 | 63.0 | 61.9 | 61.0 | 62.1 | 62.2 | top |  |
| 7 | Deepscar Knucklebreaker (278555) | 6.3 |  | 64.3 |  | 70.6 | 71.8 | 70.6 | 69.9 | 70.1 | 69.5 | 69.9 | top |  |
| 8 | Dreadmire Hatchet (278227) | 5.9 |  | 64.7 |  | 70.6 | 71.3 | 70.6 | 70.5 | 70.2 | 69.7 | 69.8 | top |  |
| 9 | Beastbreaker (278222) | 5.1 |  | 63.3 |  | 68.4 | 69.0 | 68.4 | 68.4 | 68.1 | 67.4 | 67.5 | top |  |
| 10 | Secare'alas, Edge of Shattering Skies (278461) | 4.0 | 6.5 | 40.0 |  | 50.5 | 68.7 | 50.5 | 50.5 | 50.1 | 49.3 | 49.4 | top |  |
| 11 | The Tangleclaw (278668) | 26.0 |  | 37.5 |  | 63.5 | 68.1 | 63.5 | 63.1 | 62.4 | 62.4 | 62.9 | top |  |
| 12 | Bagh Nakh (250618) | 8.5 |  | 50.6 |  | 59.1 | 65.8 | 59.1 | 61.9 | 59.6 | 60.4 | 67.8 | top |  |
| 13 | Ironfoe (11684) | 0.0 | 24.8 | 42.9 |  | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | top, guide |  |
| 14 | Edge of Obsession (278670) | 9.5 |  | 48.3 |  | 57.7 | 65.0 | 57.7 | 60.8 | 58.3 | 59.0 | 67.0 | top |  |
| 15 | Eskhandar's Right Claw (18203) | 0.0 | 5.9 | 57.1 | 0.9 | 64.0 | 64.0 | 64.0 | 64.0 | 64.0 | 64.0 | 64.0 | top |  |
| 16 | Deceit (228162) | 10.6 |  | 42.3 |  | 52.9 | 54.9 | 52.9 | 54.3 | 51.5 | 53.7 | 60.6 | top |  |
| 17 | Bone Slicing Hatchet (18737) | 8.5 |  | 42.2 |  | 50.7 | 57.5 | 50.7 | 53.5 | 51.3 | 52.0 | 59.5 | top |  |
| 18 | Riftbite (278665) | 0.0 |  | 59.0 |  | 59.0 | 59.0 | 59.0 | 59.0 | 59.0 | 59.0 | 59.0 | top |  |
| 19 | Guerrilla's Jagged Mace (271936) | 7.4 |  | 50.3 |  | 57.7 | 58.4 | 57.7 | 57.7 | 57.1 | 55.8 | 56.1 | top |  |
| 20 | Lefty's Brass Knuckle (22317) | 7.1 |  | 42.5 |  | 49.6 | 56.0 | 49.6 | 52.2 | 50.3 | 51.5 | 58.3 | top |  |
| 21 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 15.9 |  | 40.4 |  | 56.3 | 58.0 | 56.3 | 55.7 | 55.3 | 55.5 | 55.5 | top |  |
| 22 | Mass of McGowan (13006) | 7.0 |  | 48.8 |  | 55.8 | 56.6 | 55.8 | 55.8 | 55.3 | 54.5 | 54.6 | top |  |
| 23 | Well Balanced Axe (18347) | 9.6 |  | 40.1 |  | 49.7 | 55.6 | 49.7 | 52.1 | 49.9 | 50.1 | 56.5 | top |  |
| 24 | Axe of the Deep Woods (811) | 0.0 | 10.9 | 44.4 |  | 55.3 | 55.3 | 55.3 | 55.3 | 55.3 | 55.3 | 55.3 | top |  |
| 25 | Matron's Call (278551) | 17.5 |  | 36.1 |  | 53.6 | 55.2 | 53.6 | 52.9 | 52.3 | 52.3 | 52.4 | top |  |
| 32 | Hand of Edward the Odd (2243) | 20.1 | 1.1 | 27.9 |  | 49.1 | 51.3 | 49.1 | 48.2 | 48.0 | 49.2 | 49.1 | guide |  |
| 61 | Demonfork (12621) | 0.0 |  | 43.2 |  | 43.2 | 43.2 | 43.2 | 43.2 | 43.2 | 43.2 | 43.2 | unvalued: unmodelled chance on hit |  |
| 65 | Masterwork Stormhammer (12794) | 0.0 | 3.8 | 38.4 |  | 42.2 | 42.2 | 42.2 | 42.2 | 42.2 | 42.2 | 42.2 | guide |  |
| 96 | Hurd Smasher (13198) | 0.0 |  | 35.6 |  | 35.6 | 35.6 | 35.6 | 35.6 | 35.6 | 35.6 | 35.6 | unvalued: unmodelled chance on hit |  |
| 99 | Fist of Stone (17733) | 5.5 |  | 28.8 |  | 34.3 | 34.7 | 34.3 | 34.3 | 33.9 | 32.7 | 32.9 | unvalued: unmodelled chance on hit |  |
| 103 | Serenity (12781) | 0.0 |  | 33.2 |  | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | unvalued: unmodelled chance on hit |  |
| 105 | Fist of the Damned (10804) | 2.2 |  | 29.2 |  | 31.3 | 31.5 | 31.3 | 31.6 | 30.5 | 31.7 | 32.9 | unvalued: unmodelled chance on hit |  |
| 116 | Fist of Stone (17943) | 1.5 |  | 27.9 |  | 29.4 | 29.6 | 29.4 | 29.3 | 29.2 | 29.1 | 29.1 | unvalued: unmodelled chance on hit |  |
| 144 | Keris of Zul'Serak (12582) | 0.0 | 2.8 | 17.8 |  | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | guide |  |
| 159 | Julie's Dagger (6660) | 0.0 |  | 13.1 |  | 13.1 | 13.1 | 13.1 | 13.1 | 13.1 | 13.1 | 13.1 | unvalued: unmodelled chance on hit |  |
| 162 | Enchanted Azsharite Felbane Dagger (10697) | 1.6 |  | 9.3 |  | 10.9 | 11.1 | 10.9 | 10.8 | 10.8 | 10.9 | 10.9 | unvalued: unmodelled use |  |

## offhand (63 of 2053 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 113.1 |  |  |  | 113.1 | 141.3 | 113.1 | 107.7 | 99.4 | 102.1 | 104.8 | top, top shield, current |  |
| 2 | Bulwark of Lost Seasons (278216) | 117.2 |  |  |  | 117.2 | 131.6 | 117.2 | 113.1 | 99.8 | 107.0 | 115.0 | top, top shield | yes |
| 3 | Barrow Bastion (278992) | 116.0 |  |  |  | 116.0 | 131.1 | 116.0 | 113.4 | 99.0 | 107.6 | 121.1 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 109.2 |  |  |  | 109.2 | 123.4 | 109.2 | 102.8 | 95.5 | 97.1 | 100.3 | top, top shield, guide |  |
| 5 | Observer's Shield (18485) | 86.4 |  |  |  | 86.4 | 111.6 | 86.4 | 82.3 | 76.1 | 78.0 | 80.1 | top, top shield |  |
| 6 | Draconian Deflector (12602) | 97.4 |  |  |  | 97.4 | 109.4 | 97.4 | 94.7 | 82.0 | 90.4 | 99.0 | top, top shield |  |
| 7 | The Immovable Object (19321) | 96.4 |  |  |  | 96.4 | 108.3 | 96.4 | 91.4 | 84.5 | 89.9 | 93.2 | top, top shield |  |
| 8 | Masterwork Shield of Blocking (10271, suffix 1678) | 74.2 |  |  |  | 74.2 | 98.4 | 74.2 | 70.3 | 75.3 | 81.5 | 105.2 | top, top shield |  |
| 8 | Masterwork Shield of the Monkey (10271, suffix 612) | 86.3 |  |  |  | 86.3 | 102.0 | 86.3 | 84.7 | 76.6 | 79.7 | 88.2 | top |  |
| 9 | Hyperion Shield of Blocking (10367, suffix 1678) | 74.2 |  |  |  | 74.2 | 98.4 | 74.2 | 70.3 | 75.3 | 81.5 | 105.2 | top, top shield |  |
| 9 | Hyperion Shield of the Defender (10367, suffix 990423) | 87.8 |  |  |  | 87.8 | 98.6 | 87.8 | 84.3 | 75.5 | 79.9 | 84.7 | top |  |
| 9 | Hyperion Shield of the Monkey (10367, suffix 612) | 86.3 |  |  |  | 86.3 | 102.0 | 86.3 | 84.7 | 76.6 | 79.7 | 88.2 | top |  |
| 10 | Exalted Shield of Blocking (14982, suffix 1677) | 74.2 |  |  |  | 74.2 | 98.4 | 74.2 | 70.3 | 75.3 | 81.5 | 105.2 | top, top shield |  |
| 10 | Exalted Shield of the Defender (14982, suffix 990423) | 87.8 |  |  |  | 87.8 | 98.6 | 87.8 | 84.3 | 75.5 | 79.9 | 84.7 | top |  |
| 10 | Exalted Shield of the Monkey (14982, suffix 612) | 86.3 |  |  |  | 86.3 | 102.0 | 86.3 | 84.7 | 76.6 | 79.7 | 88.2 | top |  |
| 11 | Darrowshire Strongguard (14002) | 93.2 |  |  |  | 93.2 | 104.7 | 93.2 | 89.7 | 79.5 | 85.0 | 90.7 | top, top shield |  |
| 12 | Mercurial Guard of Blocking (10158, suffix 1677) | 73.1 |  |  |  | 73.1 | 97.1 | 73.1 | 69.2 | 74.3 | 80.4 | 104.0 | top, top shield |  |
| 12 | Mercurial Guard of the Monkey (10158, suffix 612) | 85.2 |  |  |  | 85.2 | 100.7 | 85.2 | 83.6 | 75.6 | 78.6 | 87.0 | top |  |
| 13 | Antique Bulwark (281637) | 92.1 |  |  |  | 92.1 | 103.3 | 92.1 | 89.3 | 78.0 | 84.3 | 91.5 | top, top shield |  |
| 14 | Sacred Protector (16998) | 91.0 |  |  |  | 91.0 | 102.7 | 91.0 | 86.8 | 80.0 | 81.3 | 83.6 | top, top shield |  |
| 15 | Triumphant Shield of the Monkey (15687, suffix 614) | 86.8 |  |  |  | 86.8 | 102.6 | 86.8 | 85.2 | 77.1 | 80.1 | 88.6 | top |  |
| 16 | Crest of Supremacy (10835) | 88.5 |  |  |  | 88.5 | 102.5 | 88.5 | 86.7 | 76.9 | 82.4 | 90.9 | top, top shield |  |
| 17 | Rattlecage Buckler (14528) | 89.5 |  |  |  | 89.5 | 101.7 | 89.5 | 85.5 | 79.2 | 80.2 | 83.0 | top, top shield |  |
| 18 | Raptorscale Bulwark (280014) | 89.9 |  |  |  | 89.9 | 101.6 | 89.9 | 86.6 | 78.4 | 83.5 | 89.9 | top, top shield |  |
| 19 | Skullflame Shield (1168) | 88.6 | 0.8 |  |  | 89.4 | 101.4 | 89.4 | 85.2 | 78.5 | 79.9 | 83.0 | top, guide |  |
| 20 | Draconian Aegis of the Legion (22336) | 90.1 |  |  |  | 90.1 | 101.4 | 90.1 | 85.6 | 78.7 | 81.4 | 83.7 | top, top shield |  |
| 21 | Bloodfur Bulwark (280063) | 82.8 |  |  |  | 82.8 | 100.4 | 82.8 | 78.5 | 77.7 | 83.3 | 96.8 | top |  |
| 22 | Husk of Nerub'enkan (13529) | 88.8 |  |  |  | 88.8 | 99.8 | 88.8 | 85.0 | 76.5 | 79.8 | 83.7 | top |  |
| 23 | A Bigger Shield (260210) | 85.5 |  |  |  | 85.5 | 99.3 | 85.5 | 83.8 | 74.2 | 79.2 | 87.8 | top |  |
| 24 | Dreadguard's Protector (18756) | 87.9 |  |  |  | 87.9 | 99.2 | 87.9 | 83.5 | 76.9 | 79.7 | 82.0 | top |  |
| 25 | Intricately Runed Shield (18696) | 88.0 |  |  |  | 88.0 | 98.9 | 88.0 | 83.3 | 77.1 | 82.9 | 85.8 | top |  |
| 26 | Avalanchion's Stony Hide (18673) | 87.9 |  |  |  | 87.9 | 98.7 | 87.9 | 83.5 | 77.0 | 80.1 | 82.8 | top |  |
| 27 | Demon Guard of Blocking (10366, suffix 1675) | 73.1 |  |  |  | 73.1 | 93.5 | 73.1 | 69.3 | 71.6 | 76.9 | 95.1 | top |  |
| 30 | Barrier Shield (18499) | 80.6 |  |  |  | 80.6 | 98.1 | 80.6 | 76.0 | 75.7 | 83.6 | 97.2 | top, top shield |  |
| 34 | Heroic Guard of Blocking (15887, suffix 1676) | 72.0 |  |  |  | 72.0 | 92.3 | 72.0 | 68.3 | 70.7 | 76.0 | 94.2 | top |  |
| 42 | Engraved Wall of Blocking (10363, suffix 1674) | 69.8 |  |  |  | 69.8 | 89.8 | 69.8 | 66.2 | 68.8 | 73.9 | 91.9 | top |  |
| 43 | Glorious Shield of Blocking (14973, suffix 1674) | 69.8 |  |  |  | 69.8 | 89.8 | 69.8 | 66.2 | 68.8 | 73.9 | 91.9 | top |  |
| 45 | Emerald Shield of Blocking (10365, suffix 1674) | 68.7 |  |  |  | 68.7 | 88.5 | 68.7 | 65.1 | 67.8 | 72.8 | 90.8 | top |  |
| 90 | High Councillor's Scepter of Agility (15941, suffix 358) | 7.4 |  |  |  | 7.4 | 15.5 | 7.4 | 10.9 | 8.3 | 9.8 | 18.9 | top held |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 10.6 |  |  |  | 10.6 | 16.6 | 10.6 | 13.0 | 10.8 | 10.7 | 17.1 | top held |  |
| 91 | Master's Rod of Agility (15942, suffix 358) | 7.4 |  |  |  | 7.4 | 15.5 | 7.4 | 10.9 | 8.3 | 9.8 | 18.9 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 10.6 |  |  |  | 10.6 | 16.6 | 10.6 | 13.0 | 10.8 | 10.7 | 17.1 | top held |  |
| 92 | Eternal Rod of Agility (15989, suffix 358) | 7.4 |  |  |  | 7.4 | 15.5 | 7.4 | 10.9 | 8.3 | 9.8 | 18.9 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 10.6 |  |  |  | 10.6 | 16.6 | 10.6 | 13.0 | 10.8 | 10.7 | 17.1 | top held |  |
| 93 | Elegant Scepter of Agility (15940, suffix 267) | 6.9 |  |  |  | 6.9 | 14.5 | 6.9 | 10.2 | 7.8 | 9.2 | 17.7 | top held |  |
| 93 | Elegant Scepter of the Monkey (15940, suffix 611) | 9.6 |  |  |  | 9.6 | 15.1 | 9.6 | 11.8 | 9.8 | 9.7 | 15.5 | top held |  |
| 94 | Bonecaster's Star of Agility (15986, suffix 267) | 6.9 |  |  |  | 6.9 | 14.5 | 6.9 | 10.2 | 7.8 | 9.2 | 17.7 | top held |  |
| 94 | Bonecaster's Star of the Monkey (15986, suffix 611) | 9.6 |  |  |  | 9.6 | 15.1 | 9.6 | 11.8 | 9.8 | 9.7 | 15.5 | top held |  |
| 95 | Astral Orb of Agility (15987, suffix 267) | 6.9 |  |  |  | 6.9 | 14.5 | 6.9 | 10.2 | 7.8 | 9.2 | 17.7 | top held |  |
| 95 | Astral Orb of the Monkey (15987, suffix 611) | 9.6 |  |  |  | 9.6 | 15.1 | 9.6 | 11.8 | 9.8 | 9.7 | 15.5 | top held |  |
| 96 | Resplendent Orb of Agility (15988, suffix 267) | 6.9 |  |  |  | 6.9 | 14.5 | 6.9 | 10.2 | 7.8 | 9.2 | 17.7 | top held |  |
| 96 | Resplendent Orb of the Monkey (15988, suffix 611) | 9.6 |  |  |  | 9.6 | 15.1 | 9.6 | 11.8 | 9.8 | 9.7 | 15.5 | top held |  |
| 97 | Mystical Orb of Agility (15938, suffix 212) | 6.4 |  |  |  | 6.4 | 13.5 | 6.4 | 9.5 | 7.3 | 8.6 | 16.6 | top held |  |
| 98 | Councillor's Scepter of Agility (15939, suffix 212) | 6.4 |  |  |  | 6.4 | 13.5 | 6.4 | 9.5 | 7.3 | 8.6 | 16.6 | top held |  |
| 100 | Arachnidian Branch of Agility (15985, suffix 212) | 6.4 |  |  |  | 6.4 | 13.5 | 6.4 | 9.5 | 7.3 | 8.6 | 16.6 | top held |  |
| 101 | Skull of Burning Shadows (13524) | 1.7 |  |  |  | 1.7 | 16.3 | 1.7 | 2.0 | 2.1 | 0.6 | 1.4 | top held |  |
| 102 | Tome of Knowledge (13385) | 10.7 |  |  |  | 10.7 | 15.8 | 10.7 | 12.4 | 11.0 | 10.9 | 15.5 | top held |  |
| 105 | Ancient Cornerstone Grimoire (17067) | 10.6 | 2.7 |  |  | 13.3 | 14.7 | 13.3 | 13.1 | 13.0 | 12.3 | 12.2 | top held |  |
| 110 | Despair's End (278405) | 11.9 |  |  |  | 11.9 | 13.5 | 11.9 | 11.9 | 11.5 | 9.9 | 10.0 | top held |  |
| 113 | Insurgent's Manifesto (271932) | 11.3 |  |  |  | 11.3 | 12.6 | 11.3 | 11.2 | 10.6 | 8.9 | 9.1 | top held |  |
| 131 | Furbolg Medicine Pouch (16768) | 5.0 |  |  |  | 5.0 | 5.4 | 5.0 | 5.0 | 4.6 | 3.6 | 3.7 | unvalued: unmodelled use |  |
| 151 | Testament of Hope (13315) | 1.2 |  |  |  | 1.2 | 1.2 | 1.2 | 1.1 | 1.1 | 1.2 | 1.2 | unvalued: unmodelled use |  |
| 162 | Lapidis Tankard of Tidesippe (4696) | -6.1 |  |  |  | -6.1 | -13.5 | -6.1 | -9.3 | -6.8 | -8.4 | -16.9 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

