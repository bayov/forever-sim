# Shortlist: shaman_warden_max_threat

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a450ad7b267d7370f35a`, in 5m32s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 12.0% (above 8% hit), Defense 309.0 (below 440 Defense), miss+dodge+parry+block 51.9% (below uncrushable).

Final set: hit 12.0% (above 8% hit), Defense 309.0 (below 440 Defense), miss+dodge+parry+block 51.9% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 8.2939, Crit 3.9194, Parry 2.4949, Dodge 2.1435, Block 1.3267, Defense 1.0318
- below 8% hit: Hit 13.1412, Expertise 11.9115, Crit 4.5591, Dodge 2.8081, Parry 2.7990, SpellPenetration 1.8154
- above 8% hit: Expertise 8.2939, Crit 3.9194, Parry 2.4949, Dodge 2.1435, Block 1.3267, Defense 1.0318
- below 440 Defense: Expertise 8.9328, Crit 4.0153, Block -1.9645, SpellPenetration 0.7226, Stamina 0.3550, Defense 0.2939
- above 440 Defense: Expertise 8.5351, Crit 2.8001, Parry 2.1614, Dodge 1.6755, SpellPenetration 0.5346, Stamina 0.3031
- below uncrushable: Expertise 8.2623, Crit 3.9173, Parry 3.7685, Dodge 3.4125, Block 2.0642, SpellPenetration 0.8475
- above uncrushable: Parry 10.1524, Dodge 9.7985, Block 8.4985, Expertise 8.2694, Crit 3.9176, Defense 1.5955

## head (46 of 1901 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 23.6 |  |  |  | 23.6 | 50.1 | 23.6 | 12.6 | 9.9 | 16.9 | 21.7 | top |  |
| 2 | Helm of Narv (2245) | 41.0 |  |  |  | 41.0 | 39.6 | 41.0 | 22.1 | 20.9 | 28.8 | 36.9 | top, guide |  |
| 3 | Coif of The Five Thunders (227002) | 32.3 |  |  | 1.4 | 33.8 | 38.3 | 33.8 | 25.4 | 22.2 | 28.4 | 27.4 | top |  |
| 4 | Tattered Leather Hood (18698) | 26.2 |  |  |  | 26.2 | 38.2 | 26.2 | 13.2 | 12.2 | 17.4 | 22.1 | top |  |
| 5 | Warbear Helm (252485) | 37.4 |  |  |  | 37.4 | 36.2 | 37.4 | 20.4 | 19.0 | 26.0 | 32.6 | top |  |
| 6 | Dinofrill Casque (280019) | 36.5 |  |  |  | 36.5 | 35.9 | 36.5 | 21.2 | 19.2 | 26.9 | 34.5 | top, guide |  |
| 7 | Shapeshifter's Helm (270117) | 28.6 |  |  |  | 28.6 | 27.6 | 28.6 | 14.5 | 13.4 | 21.7 | 36.4 | top |  |
| 8 | Face of The Five Thunders (227021) | 34.0 |  |  | 1.4 | 35.5 | 36.2 | 35.5 | 25.0 | 22.3 | 28.1 | 27.2 | top |  |
| 9 | Beaststalker's Cap (16677) | 32.9 |  |  | 2.0 | 34.9 | 33.8 | 34.9 | 20.7 | 19.9 | 26.4 | 35.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Bone Ring Helm (14539) | 34.8 |  |  |  | 34.8 | 33.8 | 34.8 | 17.4 | 15.3 | 23.2 | 28.9 | top |  |
| 11 | Savage Gladiator Helm (11729) | 33.0 |  |  | 1.6 | 34.6 | 33.6 | 34.6 | 19.4 | 18.4 | 24.6 | 29.9 | top, guide |  |
| 12 | Crown of Tyranny (13359) | 34.4 |  |  |  | 34.4 | 34.5 | 34.4 | 20.9 | 18.2 | 24.6 | 23.9 | top |  |
| 13 | Black Dragonscale Helm (252605) | 27.2 |  |  |  | 27.2 | 27.6 | 27.2 | 20.6 | 19.1 | 24.9 | 34.5 | top, current |  |
| 14 | Carrion Scorpid Helm (18479) | 21.2 |  |  |  | 21.2 | 34.5 | 21.2 | 12.6 | 11.8 | 15.2 | 14.4 | top |  |
| 15 | Skyfury Helm (20134) | 33.4 |  |  |  | 33.4 | 34.5 | 33.4 | 22.9 | 19.6 | 25.7 | 24.8 | top |  |
| 16 | Backwood Helm (18421) | 30.5 |  |  |  | 30.5 | 30.4 | 30.5 | 19.5 | 17.9 | 24.3 | 32.9 | top, guide |  |
| 17 | Eye of Rend (12587) | 25.2 |  |  |  | 25.2 | 32.5 | 25.2 | 17.0 | 14.2 | 19.1 | 18.7 | top |  |
| 18 | Defias Enforcer's Mask (287019) | 29.1 |  |  |  | 29.1 | 32.5 | 29.1 | 20.4 | 18.8 | 22.1 | 21.8 | top, unvalued: set not in the sim |  |
| 19 | Crown of The Five Thunders (227013) | 29.6 |  |  | 1.4 | 31.0 | 31.9 | 31.0 | 21.2 | 18.7 | 23.9 | 22.9 | top |  |
| 20 | Triumphant Skullcap of Shadow Protection (15684, suffix 990562) | 31.2 |  |  |  | 31.2 | 30.4 | 31.2 | 13.5 | 12.7 | 18.8 | 20.1 | top |  |
| 20 | Triumphant Skullcap of the Knight (15684, suffix 990577) | 27.3 |  |  |  | 27.3 | 27.2 | 27.3 | 15.8 | 14.5 | 19.0 | 18.2 | top |  |
| 20 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 28.9 |  |  |  | 28.9 | 27.7 | 28.9 | 15.5 | 15.1 | 20.9 | 29.7 | top |  |
| 21 | Shadowcraft Cap (16707) | 27.1 |  |  | 2.0 | 29.1 | 28.0 | 29.1 | 16.9 | 16.4 | 21.7 | 31.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Masterwork Circlet of Agility (10272, suffix 370) | 17.6 |  |  |  | 17.6 | 16.6 | 17.6 | 10.7 | 11.5 | 15.5 | 28.6 | top |  |
| 22 | Masterwork Circlet of Shadow Protection (10272, suffix 990562) | 31.1 |  |  |  | 31.1 | 30.4 | 31.1 | 13.4 | 12.7 | 18.7 | 20.1 | top |  |
| 22 | Masterwork Circlet of the Beast (10272, suffix 990574) | 28.1 |  |  |  | 28.1 | 27.4 | 28.1 | 15.6 | 14.8 | 20.1 | 24.8 | top |  |
| 23 | Blue Dragonscale Helm (252604) | 16.8 |  |  |  | 16.8 | 30.9 | 16.8 | 13.0 | 12.5 | 14.7 | 13.8 | top |  |
| 24 | Cap of the Scarlet Savant (12752) | 29.7 |  |  |  | 29.7 | 30.6 | 29.7 | 20.4 | 16.3 | 22.6 | 22.4 | top |  |
| 25 | Ghostshroud (11925) | 28.2 |  |  |  | 28.2 | 27.1 | 28.2 | 15.1 | 14.7 | 20.4 | 30.1 | top |  |
| 26 | Felhide Cap (18325) | 26.4 |  |  |  | 26.4 | 25.1 | 26.4 | 12.9 | 12.9 | 18.8 | 29.9 | top |  |
| 27 | Mercurial Circlet of Shadow Protection (10160, suffix 990572) | 29.7 |  |  |  | 29.7 | 29.0 | 29.7 | 12.9 | 12.2 | 17.9 | 19.1 | top |  |
| 27 | Mercurial Circlet of the Monkey (10160, suffix 635) | 27.6 |  |  |  | 27.6 | 26.4 | 27.6 | 14.8 | 14.3 | 20.0 | 28.2 | top |  |
| 28 | Magnificent Helmet of Shadow Protection (15670, suffix 990572) | 29.6 |  |  |  | 29.6 | 28.9 | 29.6 | 12.8 | 12.1 | 17.9 | 19.1 | top |  |
| 28 | Magnificent Helmet of the Monkey (15670, suffix 635) | 27.4 |  |  |  | 27.4 | 26.3 | 27.4 | 14.7 | 14.3 | 19.9 | 28.1 | top |  |
| 29 | Warstrike Helmet (14814) | 29.1 |  |  |  | 29.1 | 28.2 | 29.1 | 15.3 | 14.3 | 20.1 | 24.4 | top |  |
| 30 | Coif of Elements (16667) | 25.5 |  |  | 2.4 | 27.9 | 28.4 | 27.9 | 19.4 | 18.0 | 21.9 | 21.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 26.2 |  |  |  | 26.2 | 25.1 | 26.2 | 14.1 | 13.7 | 19.1 | 26.8 | top |  |
| 36 | Supreme Crown of the Monkey (15439, suffix 638) | 24.9 |  |  |  | 24.9 | 23.7 | 24.9 | 13.1 | 12.7 | 17.9 | 27.1 | top |  |
| 38 | Helm of Latent Power (18807) | 26.2 |  |  |  | 26.2 | 27.1 | 26.2 | 18.1 | 15.9 | 20.4 | 19.6 | top |  |
| 70 | Dreadmist Mask (16698) | 20.1 |  |  | 2.4 | 22.5 | 22.8 | 22.5 | 15.6 | 14.2 | 17.3 | 17.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Wildheart Cowl (16720) | 16.8 |  |  | 3.1 | 19.9 | 20.2 | 19.9 | 14.5 | 13.3 | 15.8 | 15.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Crown (16686) | 17.2 |  |  | 2.4 | 19.7 | 19.9 | 19.7 | 14.6 | 13.2 | 16.1 | 15.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Crown (16693) | 17.4 |  |  | 2.4 | 19.8 | 19.9 | 19.8 | 13.8 | 12.4 | 15.2 | 14.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | The Postmaster's Band (13390) | 16.9 |  |  | 1.4 | 18.4 | 18.8 | 18.4 | 13.4 | 12.2 | 14.7 | 14.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 159 | Twilight Cultist Cowl (20408) | 1.7 |  |  |  | 1.7 | 1.7 | 1.7 | 1.0 | 1.0 | 1.3 | 1.1 | unvalued: set not in the sim |  |
| 160 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (54 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 12.8 |  |  |  | 12.8 | 29.5 | 12.8 | 5.0 | 4.0 | 8.2 | 12.5 | top |  |
| 2 | Talisman of Evasion (13177) | 11.2 |  |  |  | 11.2 | 11.6 | 11.2 | 3.6 | 4.8 | 10.7 | 26.1 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 12.7 |  |  |  | 12.7 | 12.1 | 12.7 | 5.4 | 5.1 | 10.4 | 23.9 | top, guide |  |
| 4 | Star of Mystaria (12103) | 6.5 |  |  |  | 6.5 | 23.5 | 6.5 | 3.8 | 3.1 | 4.3 | 4.2 | top |  |
| 5 | Everstaring Abomination Eye (284097) | 9.8 |  |  |  | 9.8 | 22.6 | 9.8 | 4.6 | 3.9 | 5.7 | 5.7 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 16.1 |  |  |  | 16.1 | 15.3 | 16.1 | 9.5 | 9.6 | 12.9 | 22.4 | top, current |  |
| 7 | Nacreous Shell Necklace (22403) | 8.6 |  |  |  | 8.6 | 21.8 | 8.6 | 5.6 | 5.0 | 6.3 | 6.4 | top |  |
| 8 | Beads of Ogre Might (22150) | 7.2 |  |  |  | 7.2 | 20.2 | 7.2 | 4.3 | 3.9 | 5.0 | 5.0 | top |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 15.7 |  |  |  | 15.7 | 15.3 | 15.7 | 5.4 | 4.0 | 10.5 | 19.1 | top |  |
| 10 | Verek's Collar (11755) | 11.6 |  |  |  | 11.6 | 12.1 | 11.6 | 4.5 | 5.3 | 9.8 | 18.8 | top, guide |  |
| 11 | Sentimental Locket (276740) | 5.5 |  |  |  | 5.5 | 18.6 | 5.5 | 2.3 | 2.4 | 3.3 | 4.3 | top |  |
| 12 | Prismatic Pendant of Eluding (12048, suffix 1772) | 5.4 |  |  |  | 5.4 | 5.8 | 5.4 | 2.1 | 4.0 | 6.6 | 17.4 | top |  |
| 12 | Prismatic Pendant of the Beast (12048, suffix 990309) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | 6.7 | 6.2 | 8.7 | 12.2 | top |  |
| 12 | Prismatic Pendant of the Defender (12048, suffix 990423) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | 6.5 | 5.5 | 9.5 | 12.9 | top |  |
| 13 | Scout's Medallion (19534) | 13.1 |  |  |  | 13.1 | 12.2 | 13.1 | 6.9 | 6.8 | 9.8 | 17.2 | top |  |
| 14 | Jungle Necklace of Eluding (12046, suffix 1769) | 5.0 |  |  |  | 5.0 | 5.4 | 5.0 | 1.9 | 3.7 | 6.2 | 16.6 | top |  |
| 14 | Jungle Necklace of the Beast (12046, suffix 990420) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | 6.1 | 5.7 | 7.9 | 10.9 | top |  |
| 14 | Jungle Necklace of the Defender (12046, suffix 990424) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | 6.2 | 5.2 | 9.1 | 12.5 | top |  |
| 15 | Pendant of Celerity (22340) | 3.6 |  |  |  | 3.6 | 16.4 | 3.6 | 2.2 | 2.5 | 3.5 | 8.5 | top |  |
| 16 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 4.7 |  |  |  | 4.7 | 5.1 | 4.7 | 1.6 | 3.5 | 5.9 | 15.8 | top |  |
| 17 | Swamp Pendant of Eluding (12045, suffix 1767) | 4.7 |  |  |  | 4.7 | 5.1 | 4.7 | 1.6 | 3.5 | 5.9 | 15.8 | top |  |
| 17 | Swamp Pendant of the Defender (12045, suffix 990244) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | 5.7 | 4.7 | 8.4 | 11.8 | top |  |
| 18 | Artifact Seeker's Pendant (277202) | 15.1 |  |  |  | 15.1 | 14.5 | 15.1 | 8.3 | 7.8 | 10.7 | 14.7 | top |  |
| 19 | Arctic Pendant of Eluding (12044, suffix 1764) | 4.3 |  |  |  | 4.3 | 4.8 | 4.3 | 1.4 | 3.2 | 5.5 | 14.9 | top |  |
| 20 | Mark of Captivity (287024) | 14.7 |  |  |  | 14.7 | 14.4 | 14.7 | 6.5 | 5.3 | 9.8 | 14.1 | top |  |
| 21 | Anastari Heirloom (18728) | 12.8 |  |  |  | 12.8 | 14.6 | 12.8 | 6.8 | 5.6 | 8.4 | 8.3 | top |  |
| 22 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 3.0 | 5.2 | 14.1 | top |  |
| 22 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | 5.7 | 4.7 | 8.4 | 11.8 | top |  |
| 23 | Vermilion Necklace of Eluding (12027, suffix 1760) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 3.0 | 5.2 | 14.1 | top |  |
| 23 | Vermilion Necklace of the Beast (12027, suffix 990420) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | 6.1 | 5.7 | 7.9 | 10.9 | top |  |
| 23 | Vermilion Necklace of the Defender (12027, suffix 990424) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | 6.2 | 5.2 | 9.1 | 12.5 | top |  |
| 24 | Obsidian Pendant of Eluding (12035, suffix 1760) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 3.0 | 5.2 | 14.1 | top |  |
| 24 | Obsidian Pendant of the Defender (12035, suffix 990244) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | 5.7 | 4.7 | 8.4 | 11.8 | top |  |
| 25 | Granite Necklace of Eluding (12036, suffix 1760) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 3.0 | 5.2 | 14.1 | top |  |
| 25 | Granite Necklace of the Beast (12036, suffix 990420) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | 6.1 | 5.7 | 7.9 | 10.9 | top |  |
| 25 | Granite Necklace of the Defender (12036, suffix 990424) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | 6.2 | 5.2 | 9.1 | 12.5 | top |  |
| 26 | Scout's Medallion (19535) | 10.4 |  |  |  | 10.4 | 9.8 | 10.4 | 5.5 | 5.5 | 7.8 | 13.8 | top |  |
| 27 | Lady Maye's Pendant (14558) | 13.3 |  |  |  | 13.3 | 13.4 | 13.3 | 9.0 | 8.0 | 10.1 | 10.2 | top |  |
| 28 | Sunprism Pendant (20649) | 9.7 |  |  |  | 9.7 | 9.1 | 9.7 | 5.2 | 5.2 | 7.4 | 13.3 | top |  |
| 29 | Darkspear Warding Pendant (272072) | 13.3 |  |  |  | 13.3 | 12.9 | 13.3 | 7.1 | 6.1 | 8.6 | 8.7 | top |  |
| 32 | Marble Necklace of Eluding (12034, suffix 1757) | 3.6 |  |  |  | 3.6 | 4.1 | 3.6 | 1.0 | 2.7 | 4.8 | 13.2 | top |  |
| 33 | Woven Ivy Necklace (19159) | 11.9 |  |  |  | 11.9 | 11.3 | 11.9 | 6.6 | 6.3 | 8.7 | 13.2 | top |  |
| 34 | Abyssal War Beads (20695) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | 6.8 | 6.0 | 8.2 | 8.2 | top |  |
| 35 | Orb of the Darkmoon (19426) | 12.4 |  |  |  | 12.4 | 12.8 | 12.4 | 8.0 | 7.3 | 9.0 | 8.9 | top |  |
| 36 | Frostwolf Legionnaire's Pendant (19095) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | 6.7 | 5.9 | 8.1 | 8.1 | top |  |
| 37 | Conqueror's Medallion (12059) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | 6.8 | 6.2 | 8.3 | 10.8 | top |  |
| 38 | Emberfury Talisman (12929) | 11.2 |  |  |  | 11.2 | 11.8 | 11.2 | 8.0 | 6.3 | 8.7 | 8.7 | top |  |
| 39 | Museum Keeper's Chain (281636) | 11.6 |  |  |  | 11.6 | 11.7 | 11.6 | 7.3 | 6.6 | 8.4 | 8.5 | top |  |
| 40 | Darkspear Warding Pendant (272073) | 11.6 |  |  |  | 11.6 | 11.2 | 11.6 | 6.2 | 5.3 | 7.5 | 7.5 | top |  |
| 43 | Barbed Thorn Necklace (18289) | 10.3 |  |  |  | 10.3 | 10.7 | 10.3 | 7.2 | 6.8 | 8.1 | 8.1 | top |  |
| 45 | Archlight Talisman (15856) | 10.2 |  |  |  | 10.2 | 10.4 | 10.2 | 6.8 | 6.2 | 7.8 | 7.8 | top |  |
| 46 | Beads of Ogre Mojo (22149) | 10.1 |  |  |  | 10.1 | 10.3 | 10.1 | 7.0 | 6.4 | 7.8 | 7.9 | top |  |
| 47 | Vision of Voodress (19608) | 10.3 |  |  |  | 10.3 | 10.3 | 10.3 | 6.3 | 5.5 | 7.2 | 7.1 | top |  |
| 68 | Lei of Lilies (1315) | 7.3 |  |  |  | 7.3 | 7.2 | 7.3 | 3.5 | 3.0 | 4.2 | 4.0 | unvalued: unmodelled use |  |

## shoulder (43 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 31.3 |  |  |  | 31.3 | 30.6 | 31.3 | 19.4 | 18.3 | 25.2 | 37.9 | top, guide |  |
| 2 | Pauldrons of The Five Thunders (227003) | 22.1 |  |  | 1.4 | 23.4 | 37.0 | 23.4 | 15.7 | 14.7 | 18.1 | 17.4 | top |  |
| 3 | Defiler's Chain Pauldrons (20158) | 32.6 |  |  | 2.9 | 35.5 | 34.5 | 35.5 | 21.9 | 21.1 | 27.6 | 36.8 | top, guide |  |
| 4 | Savage Gladiator Shoulders (277117) | 20.9 |  |  | 1.6 | 22.6 | 35.5 | 22.6 | 13.4 | 12.4 | 16.0 | 15.3 | top |  |
| 5 | Spaulders of The Five Thunders (227019) | 29.7 |  |  | 1.4 | 31.1 | 35.0 | 31.1 | 24.1 | 22.8 | 25.8 | 25.1 | top, current |  |
| 6 | Darkspear Pauldrons (272105) | 26.9 |  |  |  | 26.9 | 26.2 | 26.9 | 16.6 | 15.7 | 21.9 | 34.9 | top |  |
| 7 | Defiler's Mail Pauldrons (20203) | 31.1 |  |  | 2.9 | 34.0 | 33.0 | 34.0 | 21.6 | 20.4 | 26.1 | 30.1 | top |  |
| 8 | Defiler's Leather Shoulders (20194) | 28.7 |  |  | 2.9 | 31.6 | 30.8 | 31.6 | 19.4 | 19.0 | 24.4 | 32.7 | top |  |
| 9 | Truestrike Shoulders (12927) | 12.9 |  |  |  | 12.9 | 32.5 | 12.9 | 7.5 | 6.9 | 8.9 | 8.6 | top |  |
| 10 | Defiler's Lizardhide Shoulders (20175) | 28.8 |  |  | 2.6 | 31.4 | 30.9 | 31.4 | 19.9 | 19.1 | 24.2 | 29.6 | top |  |
| 11 | Spaulders of Containment (287022) | 27.8 |  |  |  | 27.8 | 31.1 | 27.8 | 19.8 | 18.5 | 21.6 | 20.9 | top |  |
| 12 | Stratholme Militia Shoulderguard (18742) | 23.1 |  |  |  | 23.1 | 22.2 | 23.1 | 13.4 | 13.5 | 18.4 | 28.6 | top |  |
| 13 | Pauldrons of Elements (16669) | 22.8 |  |  | 2.4 | 25.1 | 27.4 | 25.1 | 16.7 | 15.1 | 19.4 | 18.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Bone Golem Shoulders (18686) | 23.4 |  |  |  | 23.4 | 22.6 | 23.4 | 14.0 | 13.8 | 18.6 | 27.4 | top, guide |  |
| 15 | Beaststalker's Mantle (16679) | 25.3 |  |  | 2.0 | 27.4 | 26.6 | 27.4 | 16.1 | 15.2 | 20.1 | 24.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Defiler's Epaulets (20176) | 24.5 |  |  | 2.6 | 27.1 | 26.6 | 27.1 | 17.2 | 15.8 | 20.1 | 19.5 | top |  |
| 17 | Shadowcraft Spaulders (16708) | 18.2 |  |  | 2.0 | 20.2 | 21.9 | 20.2 | 12.2 | 12.3 | 16.4 | 27.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Crystalline Pauldrons (279904) | 26.8 |  |  |  | 26.8 | 27.0 | 26.8 | 15.9 | 14.3 | 19.1 | 18.3 | top |  |
| 19 | Naga Scale Spaulders (279829) | 16.6 |  |  |  | 16.6 | 26.9 | 16.6 | 8.6 | 7.8 | 10.8 | 10.2 | top |  |
| 20 | Hermit's Pauldron (275737) | 9.0 |  |  |  | 9.0 | 26.5 | 9.0 | 6.3 | 6.2 | 7.2 | 6.3 | top |  |
| 21 | Wyrmtongue Shoulders (13358) | 19.5 |  |  |  | 19.5 | 18.4 | 19.5 | 10.8 | 11.0 | 15.3 | 26.4 | top |  |
| 22 | Darkspear Shoulderguards (272958) | 25.8 |  |  |  | 25.8 | 26.1 | 25.8 | 17.1 | 15.8 | 19.9 | 19.1 | top |  |
| 23 | Death's Clutch (14503) | 18.4 |  |  |  | 18.4 | 25.9 | 18.4 | 11.4 | 10.9 | 14.3 | 18.9 | top |  |
| 24 | Golem Fitted Pauldrons (22212) | 25.6 |  |  |  | 25.6 | 24.7 | 25.6 | 14.1 | 13.4 | 18.5 | 24.3 | top |  |
| 25 | Golden Mantle of the Dawn (19058) | 24.9 |  |  |  | 24.9 | 24.1 | 24.9 | 13.9 | 13.1 | 17.8 | 22.9 | top |  |
| 26 | Spaulders of the Unseen (13116) | 17.6 |  |  |  | 17.6 | 16.6 | 17.6 | 10.2 | 10.4 | 14.3 | 24.9 | top |  |
| 27 | Demondash Spaulders (18320) | 24.2 |  |  |  | 24.2 | 23.6 | 24.2 | 13.8 | 13.4 | 18.1 | 24.4 | top |  |
| 28 | Masterwork Pauldrons of Agility (10274, suffix 363) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | 8.8 | 9.4 | 12.6 | 22.4 | top |  |
| 28 | Masterwork Pauldrons of Shadow Protection (10274, suffix 990365) | 24.3 |  |  |  | 24.3 | 23.8 | 24.3 | 10.8 | 10.1 | 14.8 | 15.7 | top |  |
| 29 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | 8.8 | 9.4 | 12.6 | 22.4 | top |  |
| 29 | Triumphant Shoulder Pads of Shadow Protection (15686, suffix 990365) | 24.3 |  |  |  | 24.3 | 23.8 | 24.3 | 10.8 | 10.1 | 14.8 | 15.7 | top |  |
| 31 | Darkspear Shoulders (272104) | 22.8 |  |  |  | 22.8 | 22.9 | 22.8 | 14.8 | 13.3 | 17.1 | 16.8 | top |  |
| 32 | Mercurial Pauldrons of Agility (10163, suffix 363) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | 8.7 | 9.3 | 12.5 | 22.3 | top |  |
| 33 | Magnificent Shoulders of Agility (15677, suffix 363) | 14.2 |  |  |  | 14.2 | 13.6 | 14.2 | 8.7 | 9.2 | 12.4 | 22.2 | top |  |
| 37 | Mantle of The Five Thunders (227011) | 20.4 |  |  | 1.4 | 21.9 | 22.0 | 21.9 | 13.9 | 12.9 | 16.2 | 15.3 | top |  |
| 40 | Stormshroud Shoulders (15058) | 18.6 |  |  | 0.1 | 18.7 | 19.7 | 18.7 | 10.5 | 10.2 | 15.4 | 21.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Necropile Mantle (14633) | 18.3 |  |  | 1.5 | 19.8 | 19.8 | 19.8 | 12.2 | 11.0 | 14.0 | 13.8 | set partner |  |
| 51 | Dreadmist Mantle (16701) | 17.3 |  |  | 2.4 | 19.8 | 19.8 | 19.8 | 13.2 | 12.1 | 14.9 | 14.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Wildheart Spaulders (16718) | 14.8 |  |  | 3.1 | 18.0 | 18.1 | 18.0 | 12.9 | 11.9 | 14.3 | 13.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Defias Enforcer's Shoulderpads (276741) | 17.1 |  |  |  | 17.1 | 17.3 | 17.1 | 10.7 | 9.2 | 12.2 | 11.9 | unvalued: set not in the sim |  |
| 103 | Magister's Mantle (16689) | 11.9 |  |  | 2.4 | 14.3 | 14.6 | 14.3 | 11.0 | 10.2 | 12.1 | 11.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Devout Mantle (16695) | 9.3 |  |  | 2.4 | 11.7 | 12.0 | 11.7 | 9.3 | 8.6 | 9.9 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Twilight Cultist Mantle (20406) | 1.6 |  |  |  | 1.6 | 1.6 | 1.6 | 0.9 | 0.9 | 1.2 | 1.1 | unvalued: set not in the sim |  |

## back (45 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 15.7 |  |  |  | 15.7 | 15.5 | 15.7 | 7.5 | 9.2 | 14.0 | 28.7 | top, current |  |
| 2 | Stalwart Cloak (272415) | 14.1 |  |  |  | 14.1 | 26.9 | 14.1 | 7.0 | 6.2 | 8.9 | 8.6 | top |  |
| 3 | Howler's Furs (272414) | 9.4 |  |  |  | 9.4 | 22.6 | 9.4 | 5.8 | 5.2 | 6.7 | 6.5 | top |  |
| 4 | Pale Moon Cloak (18734) | 16.6 |  |  |  | 16.6 | 20.3 | 16.6 | 7.7 | 7.2 | 10.2 | 11.2 | top |  |
| 5 | Redoubt Cloak (18495) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | 8.1 | 6.5 | 12.8 | 18.8 | top, guide |  |
| 6 | Arcanoweave Cloak (272411) | 5.8 |  |  |  | 5.8 | 19.4 | 5.8 | 5.2 | 5.0 | 5.5 | 5.4 | top |  |
| 7 | Chromatic Cloak (18509) | 18.6 |  |  |  | 18.6 | 18.9 | 18.6 | 9.8 | 8.2 | 12.2 | 13.5 | top |  |
| 8 | Cloak of the Tidemistress (276737) | 12.6 |  |  |  | 12.6 | 18.8 | 12.6 | 6.2 | 5.5 | 7.8 | 7.6 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 13.8 |  |  |  | 13.8 | 13.1 | 13.8 | 7.5 | 7.5 | 10.6 | 18.4 | top |  |
| 10 | Shroud of Arcane Mastery (22330) | 13.3 |  |  |  | 13.3 | 17.7 | 13.3 | 8.9 | 7.4 | 10.7 | 10.2 | top |  |
| 11 | Bloodmoon Cloak (12967) | 17.4 |  |  |  | 17.4 | 16.8 | 17.4 | 7.7 | 6.4 | 10.9 | 13.4 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 17.3 |  |  |  | 17.3 | 16.7 | 17.3 | 9.5 | 8.9 | 12.2 | 16.0 | top, guide |  |
| 13 | Blisterbane Wrap (12552) | 11.7 |  |  |  | 11.7 | 10.9 | 11.7 | 5.8 | 6.2 | 8.8 | 16.9 | top |  |
| 14 | The Emperor's New Cape (11930) | 16.2 |  |  |  | 16.2 | 15.5 | 16.2 | 8.2 | 7.5 | 10.9 | 14.8 | top, guide |  |
| 15 | Predator's Shroud (287044) | 15.9 |  |  |  | 15.9 | 15.3 | 15.9 | 8.5 | 8.1 | 11.2 | 15.6 | top |  |
| 16 | Juno's Shadow (17061) | 15.3 |  |  |  | 15.3 | 15.0 | 15.3 | 6.2 | 5.8 | 8.9 | 10.4 | top |  |
| 17 | Cape of the Black Baron (13340) | 8.2 |  |  |  | 8.2 | 7.8 | 8.2 | 5.6 | 6.0 | 7.7 | 15.1 | top |  |
| 18 | Master's Cloak of the Defender (10249, suffix 990424) | 14.8 |  |  |  | 14.8 | 14.6 | 14.8 | 6.8 | 5.8 | 9.8 | 13.2 | top |  |
| 18 | Master's Cloak of the Monkey (10249, suffix 611) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | 6.4 | 6.2 | 8.8 | 13.7 | top |  |
| 19 | Adventurer's Cape of Agility (10258, suffix 267) | 6.5 |  |  |  | 6.5 | 6.0 | 6.5 | 4.0 | 4.5 | 6.1 | 13.4 | top |  |
| 19 | Adventurer's Cape of the Beast (10258, suffix 990420) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | 6.8 | 6.3 | 8.8 | 11.6 | top |  |
| 19 | Adventurer's Cape of the Defender (10258, suffix 990424) | 14.8 |  |  |  | 14.8 | 14.6 | 14.8 | 6.8 | 5.8 | 9.8 | 13.2 | top |  |
| 20 | Masterwork Cape of the Defender (10267, suffix 990424) | 14.8 |  |  |  | 14.8 | 14.6 | 14.8 | 6.8 | 5.8 | 9.8 | 13.2 | top |  |
| 20 | Masterwork Cape of the Monkey (10267, suffix 611) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | 6.4 | 6.2 | 8.8 | 13.7 | top |  |
| 21 | Supreme Cape of the Defender (15437, suffix 990424) | 14.8 |  |  |  | 14.8 | 14.6 | 14.8 | 6.8 | 5.8 | 9.8 | 13.2 | top |  |
| 21 | Supreme Cape of the Monkey (15437, suffix 611) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | 6.4 | 6.2 | 8.8 | 13.7 | top |  |
| 22 | Cloak of Flames (3475) | 1.4 |  |  |  | 1.4 | 14.5 | 1.4 | 0.8 | 0.8 | 1.1 | 0.9 | top |  |
| 23 | Deathguard's Cloak (20068) | 14.1 |  |  |  | 14.1 | 13.9 | 14.1 | 8.4 | 8.0 | 10.3 | 12.7 | top |  |
| 24 | Armswake Cloak (13203) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | 7.2 | 6.4 | 8.8 | 8.8 | top |  |
| 25 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 13.8 |  |  |  | 13.8 | 13.6 | 13.8 | 6.2 | 5.3 | 9.2 | 12.6 | top |  |
| 26 | Mighty Cloak of Agility (10148, suffix 267) | 6.5 |  |  |  | 6.5 | 5.9 | 6.5 | 4.0 | 4.4 | 6.0 | 13.4 | top |  |
| 27 | Mercurial Cloak of Agility (10159, suffix 267) | 6.5 |  |  |  | 6.5 | 5.9 | 6.5 | 4.0 | 4.4 | 6.0 | 13.4 | top |  |
| 27 | Mercurial Cloak of the Defender (10159, suffix 990244) | 13.8 |  |  |  | 13.8 | 13.6 | 13.8 | 6.2 | 5.3 | 9.2 | 12.6 | top |  |
| 28 | Eternal Cloak of the Defender (14331, suffix 990244) | 13.8 |  |  |  | 13.8 | 13.6 | 13.8 | 6.2 | 5.3 | 9.2 | 12.6 | top |  |
| 29 | Triumphant Cloak of Agility (15681, suffix 267) | 6.5 |  |  |  | 6.5 | 5.9 | 6.5 | 4.0 | 4.4 | 6.0 | 13.4 | top |  |
| 33 | Phantasmal Cloak (18689) | 13.5 |  |  |  | 13.5 | 13.4 | 13.5 | 7.8 | 7.2 | 9.3 | 9.1 | top |  |
| 35 | Blackveil Cape (11626) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | 4.8 | 5.2 | 6.7 | 13.4 | top |  |
| 36 | Nightfall Drape (12465) | 13.4 |  |  |  | 13.4 | 13.2 | 13.4 | 7.2 | 6.5 | 8.8 | 8.7 | top |  |
| 37 | Regal Direhorn Drape (280045) | 13.2 |  |  |  | 13.2 | 13.4 | 13.2 | 8.2 | 7.6 | 9.5 | 9.4 | top |  |
| 38 | Dark Phantom Cape (13122) | 6.3 |  |  |  | 6.3 | 5.9 | 6.3 | 4.0 | 4.4 | 6.0 | 13.2 | top |  |
| 39 | Deep River Cloak (15789) | 10.3 |  |  |  | 10.3 | 9.7 | 10.3 | 5.5 | 5.5 | 7.8 | 13.2 | top |  |
| 40 | Horseman's Unyielding Shroud (284100) | 13.1 |  |  |  | 13.1 | 13.0 | 13.1 | 7.4 | 6.7 | 8.8 | 8.7 | top |  |
| 51 | Frostwolf Advisor's Cloak (19085) | 12.2 |  |  |  | 12.2 | 12.3 | 12.2 | 7.2 | 6.6 | 8.5 | 8.4 | top |  |
| 53 | Hide of the Wild (18510) | 11.9 |  |  |  | 11.9 | 12.2 | 11.9 | 8.0 | 7.3 | 9.1 | 9.0 | top |  |
| 68 | Shroud of the Exile (15421) | 10.6 |  |  |  | 10.6 | 10.8 | 10.6 | 7.2 | 6.5 | 8.1 | 7.9 | top |  |

## chest (49 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Furbolg Rib Protector (280084) | 27.9 |  |  |  | 27.9 | 46.5 | 27.9 | 15.2 | 15.1 | 20.8 | 29.8 | top, guide |  |
| 2 | Breastplate of Bloodthirst (12757) | 33.7 |  |  |  | 33.7 | 45.5 | 33.7 | 19.6 | 19.3 | 26.1 | 40.0 | top |  |
| 3 | Robes of Dark Summons (280057) | 17.0 |  |  |  | 17.0 | 40.8 | 17.0 | 10.2 | 9.4 | 12.1 | 11.8 | top |  |
| 4 | Onyxia Scale Breastplate (15141) | 40.5 |  |  |  | 40.5 | 40.8 | 40.5 | 26.6 | 24.6 | 32.1 | 38.0 | top, current |  |
| 5 | Vest of The Five Thunders (227004) | 32.0 |  |  | 1.4 | 33.5 | 39.6 | 33.5 | 23.7 | 21.3 | 27.4 | 25.9 | top |  |
| 6 | Savage Gladiator Chain (11726) | 37.4 |  |  | 1.6 | 39.0 | 39.3 | 39.0 | 25.9 | 23.4 | 30.9 | 36.9 | top, guide |  |
| 7 | Cutthroat Chestguard (276739) | 26.4 |  |  |  | 26.4 | 39.2 | 26.4 | 14.8 | 13.6 | 18.1 | 17.2 | top |  |
| 8 | Chain of The Five Thunders (227024) | 36.7 |  |  | 1.4 | 38.1 | 39.2 | 38.1 | 26.9 | 24.2 | 30.3 | 29.3 | top |  |
| 9 | Dawn Armor (252483) | 22.4 |  |  |  | 22.4 | 34.9 | 22.4 | 15.2 | 15.2 | 20.8 | 38.6 | top |  |
| 10 | Beaststalker's Tunic (16674) | 33.5 |  |  | 2.0 | 35.5 | 34.6 | 35.5 | 22.1 | 21.4 | 27.9 | 37.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Ogre Forged Hauberk (18530) | 33.8 |  |  |  | 33.8 | 33.6 | 33.8 | 21.9 | 20.2 | 27.2 | 36.1 | top, guide |  |
| 12 | Alanna's Embrace (13314) | 29.4 |  |  |  | 29.4 | 35.3 | 29.4 | 20.1 | 17.6 | 23.3 | 22.7 | top |  |
| 13 | Shadowcraft Tunic (16721) | 23.9 |  |  | 2.0 | 25.9 | 35.2 | 25.9 | 15.2 | 15.3 | 20.4 | 32.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Royal Decorated Armor (11820) | 35.0 |  |  |  | 35.0 | 34.0 | 35.0 | 19.1 | 17.9 | 24.6 | 29.6 | top |  |
| 15 | Songbird Blouse (13378) | 34.5 |  |  |  | 34.5 | 33.6 | 34.5 | 17.2 | 15.5 | 24.4 | 35.0 | top |  |
| 16 | Vest of Elements (16666) | 29.4 |  |  | 2.4 | 31.9 | 34.6 | 31.9 | 22.3 | 20.7 | 25.7 | 24.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Scales of the Devourer (282027) | 34.2 |  |  |  | 34.2 | 34.0 | 34.2 | 21.0 | 20.3 | 26.2 | 32.2 | top |  |
| 18 | Tunic of The Five Thunders (227016) | 31.6 |  |  | 1.4 | 33.0 | 33.9 | 33.0 | 22.4 | 19.9 | 25.4 | 24.3 | top |  |
| 19 | Masterwork Breastplate of Shadow Protection (10266, suffix 990562) | 33.0 |  |  |  | 33.0 | 32.4 | 33.0 | 14.6 | 13.8 | 20.2 | 21.4 | top |  |
| 19 | Masterwork Breastplate of the Beast (10266, suffix 990594) | 31.2 |  |  |  | 31.2 | 30.4 | 31.2 | 17.3 | 16.5 | 22.4 | 27.4 | top |  |
| 19 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 30.8 |  |  |  | 30.8 | 29.6 | 30.8 | 16.6 | 16.1 | 22.4 | 30.9 | top |  |
| 20 | Triumphant Chestpiece of Shadow Protection (15680, suffix 990562) | 33.0 |  |  |  | 33.0 | 32.4 | 33.0 | 14.6 | 13.8 | 20.2 | 21.4 | top |  |
| 20 | Triumphant Chestpiece of the Beast (15680, suffix 990594) | 31.2 |  |  |  | 31.2 | 30.4 | 31.2 | 17.3 | 16.5 | 22.4 | 27.4 | top |  |
| 20 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 30.8 |  |  |  | 30.8 | 29.6 | 30.8 | 16.6 | 16.1 | 22.4 | 30.9 | top |  |
| 21 | Mercurial Breastplate of Shadow Protection (10157, suffix 990562) | 32.9 |  |  |  | 32.9 | 32.2 | 32.9 | 14.6 | 13.7 | 20.1 | 21.2 | top |  |
| 21 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 30.6 |  |  |  | 30.6 | 29.4 | 30.6 | 16.5 | 16.1 | 22.3 | 30.8 | top |  |
| 22 | Hyena Hide Jerkin (18478) | 26.8 |  |  |  | 26.8 | 25.8 | 26.8 | 12.5 | 11.5 | 19.4 | 32.5 | top |  |
| 23 | Spiderchitin Wrap (280016) | 26.1 |  | 5.5 |  | 31.6 | 31.2 | 31.6 | 20.0 | 18.6 | 23.0 | 22.6 | top |  |
| 24 | Magnificent Breastplate of Agility (15669, suffix 370) | 19.1 |  |  |  | 19.1 | 18.2 | 19.1 | 11.6 | 12.4 | 16.7 | 29.7 | top |  |
| 24 | Magnificent Breastplate of Shadow Protection (15669, suffix 990572) | 31.4 |  |  |  | 31.4 | 30.7 | 31.4 | 13.9 | 13.2 | 19.2 | 20.3 | top |  |
| 25 | Impenetrable Breastplate of Agility (15660, suffix 370) | 19.0 |  |  |  | 19.0 | 18.1 | 19.0 | 11.5 | 12.3 | 16.6 | 29.6 | top |  |
| 25 | Impenetrable Breastplate of Shadow Protection (15660, suffix 990572) | 31.2 |  |  |  | 31.2 | 30.6 | 31.2 | 13.8 | 13.1 | 19.1 | 20.2 | top |  |
| 26 | Ghansurok Hide Tunic (275708) | 22.8 |  |  |  | 22.8 | 21.6 | 22.8 | 12.7 | 13.1 | 18.1 | 30.4 | top |  |
| 27 | Breastplate of the Chosen (13090) | 30.4 |  |  |  | 30.4 | 30.1 | 30.4 | 19.0 | 18.1 | 23.5 | 29.4 | top |  |
| 28 | Bloodmail Hauberk (14611) | 28.2 |  |  | 2.0 | 30.3 | 30.4 | 30.3 | 17.9 | 18.1 | 24.4 | 29.7 | top |  |
| 29 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 29.2 |  |  |  | 29.2 | 28.4 | 29.2 | 16.6 | 16.1 | 21.7 | 29.3 | top |  |
| 33 | Dreadmist Robe (16700) | 23.4 |  |  | 2.4 | 25.8 | 28.9 | 25.8 | 16.9 | 14.7 | 19.4 | 18.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Defias Enforcer's Chest (287020) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | 13.8 | 13.8 | 18.3 | 28.9 | unvalued: set not in the sim |  |
| 40 | Timbermaw Tunic (252484) | 21.0 |  |  |  | 21.0 | 21.6 | 21.0 | 16.8 | 15.9 | 19.8 | 28.2 | top |  |
| 71 | Necropile Robe (14626) | 24.0 |  |  | 1.5 | 25.5 | 25.5 | 25.5 | 15.6 | 14.1 | 18.0 | 17.7 | set partner |  |
| 80 | Tombstone Breastplate (13944) | 23.7 |  |  |  | 23.7 | 24.9 | 23.7 | 17.2 | 14.1 | 18.9 | 18.4 | top |  |
| 102 | Dragonscale Breastplate (8367) | 22.7 |  |  |  | 22.7 | 22.3 | 22.7 | 10.3 | 9.9 | 14.6 | 15.2 | unvalued: unmodelled use |  |
| 107 | Wildheart Vest (16706) | 18.8 |  |  | 3.1 | 21.9 | 22.1 | 21.9 | 14.9 | 13.6 | 16.6 | 16.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | The Postmaster's Tunic (13388) | 19.2 |  |  | 1.4 | 20.8 | 21.1 | 20.8 | 14.4 | 13.2 | 16.1 | 15.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 122 | Stormshroud Armor (15056) | 14.4 |  |  | 0.1 | 14.5 | 16.4 | 14.5 | 10.9 | 9.9 | 14.7 | 20.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 129 | Devout Robe (16690) | 17.9 |  |  | 2.4 | 20.2 | 20.4 | 20.2 | 14.1 | 12.7 | 15.6 | 15.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 16.6 |  |  | 2.4 | 19.1 | 19.4 | 19.1 | 14.3 | 13.1 | 15.6 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Cadaverous Armor (14637) | 17.9 |  |  | 0.8 | 18.6 | 19.2 | 18.6 | 11.8 | 11.8 | 14.9 | 17.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 213 | Twilight Cultist Robe (20407) | 2.1 |  |  |  | 2.1 | 2.1 | 2.1 | 1.2 | 1.2 | 1.6 | 1.4 | unvalued: set not in the sim |  |

## wrist (46 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmist Armguards (12966) | 16.2 |  |  |  | 16.2 | 29.0 | 16.2 | 7.5 | 6.9 | 9.9 | 10.5 | top |  |
| 2 | Time-Forgotten Bindings (287041) | 14.0 |  |  |  | 14.0 | 26.9 | 14.0 | 7.1 | 6.4 | 8.9 | 8.5 | top |  |
| 3 | Slashclaw Bracers (13211) | 11.9 |  |  |  | 11.9 | 24.7 | 11.9 | 6.5 | 6.3 | 8.6 | 11.6 | top, guide |  |
| 4 | Forest Stalker's Bracers (19587) | 17.1 |  |  |  | 17.1 | 16.4 | 17.1 | 10.3 | 10.4 | 13.9 | 23.1 | top, current |  |
| 5 | Bindings of The Five Thunders (227001) | 16.2 |  |  | 1.4 | 17.6 | 21.2 | 17.6 | 12.6 | 11.3 | 14.6 | 13.9 | top |  |
| 6 | Beaststalker's Bindings (16681) | 15.6 |  |  | 2.0 | 17.6 | 16.8 | 17.6 | 10.6 | 10.6 | 13.9 | 21.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Magistrate's Cuffs (18726) | 20.6 |  |  |  | 20.6 | 20.1 | 20.6 | 8.6 | 7.0 | 13.4 | 19.2 | top |  |
| 8 | Forest Stalker's Bracers (19589) | 15.0 |  |  |  | 15.0 | 14.4 | 15.0 | 9.1 | 9.2 | 12.2 | 20.5 | top |  |
| 9 | Shadowcraft Bracers (16710) | 12.7 |  |  | 2.0 | 14.7 | 13.9 | 14.7 | 9.0 | 9.1 | 11.9 | 19.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Bands of The Five Thunders (227017) | 17.1 |  |  | 1.4 | 18.5 | 18.7 | 18.5 | 12.6 | 11.7 | 14.3 | 13.9 | top |  |
| 11 | Malefic Bracers (18700) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | 8.8 | 7.9 | 12.2 | 16.8 | top |  |
| 12 | Bindings of Elements (16671) | 11.6 |  |  | 2.4 | 14.0 | 18.1 | 14.0 | 9.7 | 9.0 | 10.8 | 10.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Demon Howl Wristguards (18394) | 18.1 |  |  |  | 18.1 | 17.6 | 18.1 | 9.4 | 8.4 | 11.7 | 11.3 | top |  |
| 14 | Rubicund Armguards (11679) | 18.0 |  |  |  | 18.0 | 17.4 | 18.0 | 9.6 | 9.1 | 12.6 | 16.2 | top, guide |  |
| 15 | Tearfall Bracers of Stamina (13409, suffix 287) | 17.7 |  |  |  | 17.7 | 17.1 | 17.7 | 7.2 | 6.5 | 10.1 | 11.2 | top |  |
| 16 | Seascale Bracers (276736) | 13.8 |  |  |  | 13.8 | 17.2 | 13.8 | 9.1 | 8.1 | 10.8 | 10.2 | top |  |
| 17 | Yeti Hide Bracers (19113) | 16.9 |  |  |  | 16.9 | 16.2 | 16.9 | 9.2 | 8.7 | 11.9 | 15.7 | top |  |
| 18 | Darkwater Bracers of Agility (10800, suffix 267) | 10.6 |  |  |  | 10.6 | 9.9 | 10.6 | 5.2 | 5.8 | 8.3 | 16.4 | top |  |
| 18 | Darkwater Bracers of Stamina (10800, suffix 287) | 16.6 |  |  |  | 16.6 | 16.1 | 16.6 | 7.2 | 6.5 | 9.8 | 10.3 | top |  |
| 19 | Deepfury Bracers (13120) | 11.0 |  |  |  | 11.0 | 10.4 | 11.0 | 6.5 | 6.8 | 9.2 | 16.4 | top |  |
| 20 | Marksman Bands (18296) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | 7.8 | 7.8 | 10.8 | 16.4 | top |  |
| 21 | Masterwork Bracers of Shadow Protection (10265, suffix 990414) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | 7.1 | 6.7 | 9.8 | 10.6 | top |  |
| 21 | Masterwork Bracers of the Monkey (10265, suffix 611) | 15.2 |  |  |  | 15.2 | 14.6 | 15.2 | 8.1 | 7.9 | 11.0 | 15.6 | top |  |
| 22 | Blackmaw Bindings (287030) | 11.0 |  |  |  | 11.0 | 10.9 | 11.0 | 7.4 | 7.8 | 9.8 | 16.4 | top |  |
| 23 | Triumphant Bracers of Shadow Protection (15679, suffix 990414) | 16.3 |  |  |  | 16.3 | 15.9 | 16.3 | 7.0 | 6.7 | 9.8 | 10.6 | top |  |
| 23 | Triumphant Bracers of the Monkey (15679, suffix 611) | 15.1 |  |  |  | 15.1 | 14.5 | 15.1 | 8.1 | 7.8 | 10.9 | 15.6 | top |  |
| 24 | Mercurial Bracers of Agility (10156, suffix 267) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | 5.6 | 6.0 | 8.2 | 15.2 | top |  |
| 24 | Mercurial Bracers of Shadow Protection (10156, suffix 990414) | 16.2 |  |  |  | 16.2 | 15.8 | 16.2 | 7.0 | 6.6 | 9.8 | 10.5 | top |  |
| 25 | Shamanic Wristguards (280069) | 16.2 |  |  |  | 16.2 | 15.6 | 16.2 | 8.9 | 8.0 | 11.0 | 10.6 | top |  |
| 26 | Satyrhide Armbands (270125) | 10.8 |  |  |  | 10.8 | 10.3 | 10.8 | 7.1 | 7.3 | 9.7 | 16.2 | top |  |
| 27 | Wristguards of Renown (22204) | 14.8 |  |  |  | 14.8 | 14.2 | 14.8 | 8.6 | 8.2 | 11.1 | 15.8 | top |  |
| 28 | Bracers of the Eclipse (18375) | 14.3 |  |  |  | 14.3 | 13.9 | 14.3 | 8.5 | 8.2 | 10.9 | 15.7 | top |  |
| 29 | Pyremail Wristguards of Stamina (11765, suffix 287) | 15.4 |  |  |  | 15.4 | 15.1 | 15.4 | 7.8 | 6.9 | 9.8 | 9.4 | top |  |
| 29 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | 8.2 | 8.0 | 11.1 | 15.7 | top |  |
| 30 | Windtalker's Wristguards (19582) | 15.2 |  |  |  | 15.2 | 15.5 | 15.2 | 10.2 | 9.3 | 11.5 | 10.9 | top |  |
| 31 | Magnificent Bracers of Agility (15668, suffix 267) | 9.2 |  |  |  | 9.2 | 8.7 | 9.2 | 5.5 | 6.0 | 8.1 | 15.2 | top |  |
| 31 | Magnificent Bracers of Stamina (15668, suffix 287) | 15.2 |  |  |  | 15.2 | 14.8 | 15.2 | 7.5 | 6.8 | 9.6 | 9.2 | top |  |
| 32 | Brazecore Armguards (13179) | 15.1 |  |  |  | 15.1 | 14.7 | 15.1 | 9.0 | 8.2 | 10.8 | 10.3 | top |  |
| 34 | Lordly Armguards (13135) | 15.1 |  |  |  | 15.1 | 14.9 | 15.1 | 9.3 | 8.8 | 11.6 | 14.6 | top |  |
| 36 | Bracers of The Five Thunders (227009) | 13.2 |  |  | 1.4 | 14.7 | 14.8 | 14.7 | 9.7 | 8.9 | 11.1 | 10.5 | top |  |
| 37 | Necropile Cuffs (14629) | 13.3 |  |  | 1.5 | 14.8 | 14.8 | 14.8 | 9.4 | 8.5 | 10.8 | 10.7 | top |  |
| 48 | Dreadmist Bracers (16703) | 11.5 |  |  | 2.4 | 13.9 | 13.9 | 13.9 | 9.4 | 8.6 | 10.5 | 10.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Magister's Bindings (16683) | 9.2 |  |  | 2.4 | 11.6 | 13.8 | 11.6 | 8.9 | 7.8 | 9.8 | 9.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Dryad's Wrist Bindings (19595) | 12.8 |  |  |  | 12.8 | 13.4 | 12.8 | 9.1 | 8.4 | 10.1 | 9.9 | top |  |
| 93 | Devout Bracers (16697) | 8.3 |  |  | 2.4 | 10.8 | 10.8 | 10.8 | 7.6 | 7.0 | 8.3 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Bracers (16714) | 6.2 |  |  | 3.1 | 9.3 | 9.6 | 9.3 | 8.4 | 8.0 | 8.8 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 1738 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 14.7 | 16.9 |  |  | 31.6 | 45.0 | 31.6 | 26.2 | 25.8 | 27.9 | 27.4 | top, current | yes |
| 2 | Voone's Vice Grips (13963) | 20.7 |  |  |  | 20.7 | 39.6 | 20.7 | 10.9 | 10.3 | 14.5 | 18.4 | top, guide |  |
| 3 | Skyfury Gauntlets (20133) | 22.5 |  |  |  | 22.5 | 36.4 | 22.5 | 14.9 | 13.0 | 17.1 | 16.4 | top |  |
| 4 | Gauntlets of The Five Thunders (227006) | 19.9 |  |  | 1.4 | 21.4 | 34.8 | 21.4 | 14.0 | 12.9 | 16.1 | 15.4 | top |  |
| 5 | Raider Gloves (272099) | 26.4 |  |  |  | 26.4 | 25.1 | 26.4 | 15.2 | 15.2 | 20.7 | 33.8 | top |  |
| 6 | Quickdraw Gloves (18377) | 24.6 |  |  |  | 24.6 | 24.5 | 24.6 | 12.1 | 11.5 | 19.3 | 32.2 | top |  |
| 7 | Darkspinner Claws (13532) | 20.3 |  |  |  | 20.3 | 31.8 | 20.3 | 8.9 | 8.7 | 12.6 | 13.3 | top |  |
| 8 | Grimm's Packing Gloves (276395) | 16.6 |  |  |  | 16.6 | 29.2 | 16.6 | 8.0 | 6.9 | 10.1 | 9.9 | top |  |
| 9 | Plaguebat Fur Gloves (18744) | 27.1 |  |  |  | 27.1 | 26.1 | 27.1 | 11.9 | 11.2 | 18.3 | 29.1 | top |  |
| 10 | Raider Gloves (272100) | 22.1 |  |  |  | 22.1 | 21.1 | 22.1 | 12.8 | 12.9 | 17.4 | 28.6 | top |  |
| 11 | Raider Handguards (272101) | 28.2 |  |  |  | 28.2 | 28.4 | 28.2 | 17.9 | 16.5 | 21.1 | 20.2 | top |  |
| 12 | Dreadmist Wraps (16705) | 12.7 |  |  | 2.4 | 15.2 | 28.1 | 15.2 | 9.4 | 8.5 | 10.7 | 10.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Compound Gloves (287018) | 14.8 |  |  |  | 14.8 | 27.8 | 14.8 | 8.1 | 7.3 | 9.8 | 9.7 | top |  |
| 14 | Gauntlets of Deftness (22410) | 23.9 |  |  |  | 23.9 | 22.9 | 23.9 | 13.8 | 13.7 | 18.6 | 27.8 | top, guide |  |
| 15 | Desertstalkers's Gauntlets (20713) | 25.4 |  |  |  | 25.4 | 24.4 | 25.4 | 14.4 | 13.8 | 19.0 | 26.4 | top |  |
| 16 | Gauntlets of Elements (16672) | 11.7 |  |  | 2.4 | 14.1 | 26.2 | 14.1 | 10.2 | 9.7 | 11.3 | 10.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Fists of The Five Thunders (227022) | 22.7 |  |  | 1.4 | 24.1 | 25.0 | 24.1 | 17.6 | 15.6 | 19.6 | 19.0 | top |  |
| 18 | Albinofur Grips (280026) | 24.4 |  | 0.5 |  | 24.9 | 23.9 | 24.9 | 13.3 | 12.7 | 17.6 | 22.9 | top |  |
| 19 | Scalegut Clenchers (275616) | 24.4 |  |  |  | 24.4 | 23.5 | 24.4 | 12.8 | 12.1 | 17.0 | 21.9 | top, guide |  |
| 20 | Savage Gladiator Grips (11730) | 22.8 |  |  | 1.6 | 24.4 | 23.9 | 24.4 | 15.1 | 14.2 | 18.6 | 22.5 | top |  |
| 21 | Bloodmail Gauntlets (14615) | 21.4 |  |  | 2.0 | 23.4 | 24.1 | 23.4 | 16.9 | 14.8 | 18.8 | 18.2 | top |  |
| 22 | Gauntlets of Accuracy (18349) | 11.2 |  |  |  | 11.2 | 24.1 | 11.2 | 7.0 | 7.3 | 9.6 | 16.4 | top |  |
| 23 | Beaststalker's Gloves (16676) | 20.2 |  |  | 2.0 | 22.2 | 21.7 | 22.2 | 14.0 | 13.6 | 17.6 | 23.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Raider Handguards (272102) | 23.1 |  |  |  | 23.1 | 23.2 | 23.1 | 14.7 | 13.6 | 17.3 | 16.5 | top |  |
| 25 | Masterwork Gauntlets of Agility (10268, suffix 363) | 13.3 |  |  |  | 13.3 | 12.6 | 13.3 | 8.1 | 8.7 | 11.7 | 21.6 | top |  |
| 25 | Masterwork Gauntlets of Shadow Protection (10268, suffix 990365) | 23.1 |  |  |  | 23.1 | 22.6 | 23.1 | 10.1 | 9.4 | 13.9 | 14.9 | top |  |
| 26 | Triumphant Gauntlets of Agility (15682, suffix 363) | 13.3 |  |  |  | 13.3 | 12.6 | 13.3 | 8.1 | 8.7 | 11.7 | 21.6 | top |  |
| 26 | Triumphant Gauntlets of Shadow Protection (15682, suffix 990365) | 23.1 |  |  |  | 23.1 | 22.6 | 23.1 | 10.1 | 9.4 | 13.9 | 14.9 | top |  |
| 27 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 22.1 |  |  |  | 22.1 | 21.2 | 22.1 | 11.8 | 11.4 | 15.9 | 22.4 | top |  |
| 27 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 21.7 |  |  |  | 21.7 | 20.8 | 21.7 | 11.7 | 11.3 | 15.8 | 22.8 | top |  |
| 28 | Gordok's Gauntlets (18367) | 21.5 |  |  |  | 21.5 | 22.3 | 21.5 | 15.0 | 12.9 | 16.9 | 16.4 | top |  |
| 29 | Edgemaster's Handguards (14551) | 13.8 |  | 4.7 |  | 18.4 | 22.1 | 18.4 | 16.9 | 16.4 | 17.1 | 16.6 | top |  |
| 30 | Mercurial Gauntlets of Shadow Protection (10161, suffix 990386) | 21.7 |  |  |  | 21.7 | 21.2 | 21.7 | 9.4 | 8.9 | 13.1 | 14.0 | top |  |
| 30 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 20.5 |  |  |  | 20.5 | 19.6 | 20.5 | 11.1 | 10.8 | 15.0 | 21.4 | top |  |
| 31 | Magnificent Gauntlets of Agility (15672, suffix 362) | 12.7 |  |  |  | 12.7 | 12.0 | 12.7 | 7.7 | 8.3 | 11.2 | 20.6 | top |  |
| 32 | Shadowcraft Gloves (16712) | 16.8 |  |  | 2.0 | 18.8 | 18.3 | 18.8 | 11.9 | 11.7 | 14.9 | 21.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Timbermaw Brawlers (19049) | 18.4 |  |  |  | 18.4 | 17.9 | 18.4 | 11.7 | 11.5 | 14.8 | 21.4 | top |  |
| 35 | Panic Hands (260211) | 19.5 |  |  |  | 19.5 | 18.9 | 19.5 | 11.4 | 11.0 | 14.7 | 20.9 | top |  |
| 36 | Wastewalker's Gauntlets (20712) | 20.9 |  |  |  | 20.9 | 20.6 | 20.9 | 13.1 | 12.4 | 16.1 | 20.4 | top |  |
| 37 | Stonerender Gauntlets (17007) | 20.4 |  |  |  | 20.4 | 20.8 | 20.4 | 13.7 | 12.8 | 15.7 | 15.2 | top |  |
| 38 | Handguards of Savagery (22343) | 20.8 |  |  |  | 20.8 | 20.8 | 20.8 | 12.9 | 11.8 | 15.2 | 14.6 | top |  |
| 39 | Stormshroud Gloves (21278) | 6.9 |  |  | 0.1 | 7.0 | 20.8 | 7.0 | 5.8 | 4.7 | 6.2 | 6.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 47 | Dracorian Gauntlets (13344) | 19.4 |  |  |  | 19.4 | 19.9 | 19.4 | 12.8 | 11.9 | 14.8 | 14.1 | top |  |
| 48 | Gordok's Gloves (18368) | 19.6 |  |  |  | 19.6 | 19.6 | 19.6 | 13.1 | 11.3 | 15.6 | 19.9 | top |  |
| 63 | Grasp of The Five Thunders (227014) | 16.9 |  |  | 1.4 | 18.3 | 18.6 | 18.3 | 12.0 | 11.1 | 13.7 | 12.9 | set partner |  |
| 105 | Cadaverous Gloves (14640) | 13.8 |  |  | 0.8 | 14.6 | 14.8 | 14.6 | 9.6 | 8.9 | 10.9 | 10.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 115 | Magister's Gloves (16684) | 11.2 |  |  | 2.4 | 13.6 | 13.8 | 13.6 | 9.9 | 9.1 | 10.7 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Gloves (16692) | 10.0 |  |  | 2.4 | 12.4 | 12.6 | 12.4 | 8.8 | 8.1 | 9.5 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Wildheart Gloves (16717) | 4.8 |  |  | 3.1 | 8.0 | 8.4 | 8.0 | 7.2 | 6.8 | 7.2 | 6.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 1591 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of The Five Thunders (227018) | 19.4 |  |  | 1.4 | 20.9 | 34.2 | 20.9 | 14.0 | 13.1 | 16.1 | 15.5 | top, current |  |
| 2 | Blackmaw Chain Belt (280067) | 22.9 |  |  |  | 22.9 | 22.6 | 22.9 | 11.4 | 12.8 | 18.9 | 33.2 | top, guide |  |
| 3 | Veilpiercer Girdle (280070) | 24.6 |  |  |  | 24.6 | 23.9 | 24.6 | 10.6 | 9.2 | 17.1 | 28.5 | top |  |
| 4 | Vosh'gajin's Strand (13962) | 19.4 |  |  |  | 19.4 | 20.5 | 19.4 | 9.6 | 8.9 | 16.4 | 27.7 | top |  |
| 5 | Ban'thok Sash (11662) | 12.9 |  |  |  | 12.9 | 26.2 | 12.9 | 8.2 | 7.5 | 9.6 | 9.4 | top |  |
| 6 | Clutch of Andros (13956) | 12.5 |  |  |  | 12.5 | 25.5 | 12.5 | 7.8 | 6.8 | 9.0 | 8.9 | top |  |
| 7 | Marksman's Girdle (22232) | 13.2 |  |  |  | 13.2 | 25.4 | 13.2 | 8.0 | 8.6 | 11.6 | 21.4 | top |  |
| 8 | Bloodmail Belt (14614) | 21.9 |  |  | 2.0 | 23.9 | 23.5 | 23.9 | 15.6 | 15.1 | 19.1 | 24.6 | top |  |
| 9 | Belt of the Trickster (22325) | 17.4 |  |  |  | 17.4 | 16.4 | 17.4 | 9.7 | 9.8 | 13.8 | 24.4 | top |  |
| 10 | Cord of The Five Thunders (227008) | 22.1 |  |  | 1.4 | 23.5 | 24.3 | 23.5 | 17.0 | 14.9 | 18.9 | 18.4 | top |  |
| 11 | Defiler's Mail Girdle (20195) | 20.4 |  |  | 2.9 | 23.2 | 23.8 | 23.2 | 16.9 | 14.7 | 18.8 | 18.2 | top |  |
| 12 | Warpwood Binding (18393) | 22.1 |  |  |  | 22.1 | 22.1 | 22.1 | 14.4 | 13.0 | 17.8 | 23.8 | top, guide |  |
| 13 | Sash of the Grand Hunt (22207) | 22.6 |  |  |  | 22.6 | 21.8 | 22.6 | 12.6 | 12.2 | 16.8 | 23.8 | top |  |
| 14 | Nagmara's Whipping Belt (11866) | 23.7 |  |  |  | 23.7 | 23.4 | 23.7 | 10.4 | 8.7 | 16.1 | 23.6 | top |  |
| 15 | Dinosaur Hide Belt (287040) | 23.4 |  |  |  | 23.4 | 22.5 | 23.4 | 12.2 | 11.7 | 16.4 | 21.9 | top |  |
| 16 | Scalegut Belt (275617) | 23.4 |  |  |  | 23.4 | 22.4 | 23.4 | 12.3 | 11.9 | 16.7 | 23.1 | top, guide |  |
| 17 | Defiler's Chain Girdle (20150) | 19.8 |  |  | 2.9 | 22.6 | 23.3 | 22.6 | 16.5 | 14.6 | 18.1 | 17.6 | top |  |
| 18 | Broodwatcher's Belt (275620) | 22.3 |  |  |  | 22.3 | 21.9 | 22.3 | 11.6 | 10.5 | 14.5 | 14.0 | top |  |
| 19 | Stormseeker's Girdle (272399) | 21.9 |  |  |  | 21.9 | 22.2 | 21.9 | 14.7 | 13.5 | 16.9 | 16.4 | top |  |
| 20 | Sash of The Five Thunders (227010) | 20.2 |  |  | 1.4 | 21.6 | 22.1 | 21.6 | 14.6 | 12.9 | 16.4 | 15.8 | top |  |
| 21 | Windseeker's Belt (272410) | 21.4 |  |  |  | 21.4 | 21.9 | 21.4 | 14.6 | 13.8 | 16.6 | 16.1 | top |  |
| 22 | Frostbite Girdle (14502) | 20.0 |  |  |  | 20.0 | 19.1 | 20.0 | 10.8 | 10.4 | 14.6 | 21.8 | top |  |
| 23 | Foresight Girdle of Shadow Protection (13387, suffix 990386) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | 9.4 | 8.8 | 13.1 | 13.9 | top |  |
| 23 | Foresight Girdle of the Monkey (13387, suffix 621) | 20.4 |  |  |  | 20.4 | 19.6 | 20.4 | 11.0 | 10.8 | 14.9 | 21.4 | top |  |
| 24 | Frostwolf Mail Belt (19088) | 21.1 |  |  |  | 21.1 | 20.5 | 21.1 | 12.3 | 11.8 | 15.9 | 21.4 | top, guide |  |
| 25 | Serpentine Sash (13118) | 19.8 |  |  |  | 19.8 | 19.0 | 19.8 | 11.2 | 10.8 | 14.7 | 21.4 | top |  |
| 26 | Shadowcraft Belt (16713) | 16.5 |  |  | 2.0 | 18.5 | 18.0 | 18.5 | 11.8 | 11.6 | 14.7 | 21.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Masterwork Girdle of Shadow Protection (10269, suffix 990386) | 21.2 |  |  |  | 21.2 | 20.8 | 21.2 | 9.2 | 8.7 | 12.8 | 13.7 | top |  |
| 27 | Masterwork Girdle of the Monkey (10269, suffix 621) | 20.1 |  |  |  | 20.1 | 19.2 | 20.1 | 10.8 | 10.5 | 14.7 | 21.1 | top |  |
| 28 | Might of the Timbermaw (19044) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | 11.4 | 11.3 | 14.5 | 21.2 | top |  |
| 29 | Mercurial Girdle of Shadow Protection (10154, suffix 990386) | 21.1 |  |  |  | 21.1 | 20.6 | 21.1 | 9.2 | 8.6 | 12.7 | 13.7 | top |  |
| 29 | Mercurial Girdle of the Monkey (10154, suffix 621) | 19.9 |  |  |  | 19.9 | 19.1 | 19.9 | 10.7 | 10.4 | 14.6 | 21.1 | top |  |
| 30 | Hivethrasher's Girdle (275614) | 21.1 |  |  |  | 21.1 | 20.3 | 21.1 | 10.6 | 9.8 | 13.9 | 17.2 | top |  |
| 31 | Triumphant Girdle of Agility (15683, suffix 362) | 12.2 |  |  |  | 12.2 | 11.4 | 12.2 | 7.4 | 8.0 | 10.8 | 20.2 | top |  |
| 33 | Belt of the Archmage (18405) | 19.9 |  |  |  | 19.9 | 20.9 | 19.9 | 15.0 | 12.8 | 16.3 | 16.2 | top |  |
| 34 | Defiler's Cloth Girdle (20163) | 17.1 |  |  | 2.6 | 19.8 | 20.6 | 19.8 | 15.2 | 13.4 | 16.6 | 16.1 | top |  |
| 35 | Cord of Elements (16673) | 15.7 |  |  | 2.4 | 18.1 | 20.6 | 18.1 | 13.8 | 12.5 | 15.3 | 14.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defiler's Lizardhide Girdle (20171) | 16.8 |  |  | 2.6 | 19.4 | 19.9 | 19.4 | 14.8 | 12.7 | 16.1 | 15.7 | top |  |
| 38 | Defiler's Leather Girdle (20190) | 16.1 |  |  | 2.9 | 19.0 | 19.8 | 19.0 | 14.6 | 12.9 | 15.8 | 15.3 | top |  |
| 39 | Ketharas' Linked Belt (275741) | 19.4 |  |  |  | 19.4 | 19.8 | 19.4 | 12.8 | 11.9 | 14.9 | 14.4 | top |  |
| 45 | Beaststalker's Belt (16680) | 16.2 |  |  | 2.0 | 18.2 | 18.1 | 18.2 | 12.5 | 12.2 | 15.0 | 19.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Verek's Leash (22242) | 18.6 |  |  |  | 18.6 | 18.7 | 18.6 | 12.3 | 11.8 | 14.9 | 17.9 | top |  |
| 70 | Dreadmist Belt (16702) | 13.7 |  |  | 2.4 | 16.1 | 17.4 | 16.1 | 11.6 | 10.5 | 12.8 | 12.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Cadaverous Belt (14636) | 15.8 |  |  | 0.8 | 16.6 | 16.9 | 16.6 | 9.8 | 9.8 | 12.8 | 15.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 84 | Wildheart Belt (16716) | 13.1 |  |  | 3.1 | 16.2 | 16.4 | 16.2 | 11.6 | 10.7 | 12.8 | 12.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Belt (16685) | 11.8 |  |  | 2.4 | 14.2 | 15.5 | 14.2 | 11.1 | 10.1 | 12.2 | 11.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Devout Belt (16696) | 8.6 |  |  | 2.4 | 11.1 | 11.3 | 11.1 | 8.9 | 8.2 | 9.4 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (48 of 1975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 37.9 |  |  |  | 37.9 | 50.0 | 37.9 | 23.0 | 22.1 | 30.5 | 46.9 | top, current |  |
| 2 | Legguards of the Chromatic Defier (12903) | 37.5 |  |  |  | 37.5 | 36.2 | 37.5 | 21.4 | 21.4 | 29.1 | 44.2 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 41.0 |  |  |  | 41.0 | 39.8 | 41.0 | 23.6 | 21.9 | 30.8 | 44.0 | top |  |
| 4 | Warstrife Leggings (11821) | 33.9 |  |  |  | 33.9 | 33.8 | 33.9 | 15.2 | 15.1 | 25.3 | 40.8 | top |  |
| 5 | Kilt of The Five Thunders (227005) | 25.5 |  |  | 1.4 | 26.9 | 40.5 | 26.9 | 17.9 | 16.7 | 20.6 | 19.6 | top |  |
| 6 | Outrider's Mail Leggings (22676) | 37.4 |  |  |  | 37.4 | 37.1 | 37.4 | 24.1 | 21.0 | 27.9 | 26.9 | top |  |
| 7 | Outrider's Lizardhide Pants (22741) | 37.2 |  |  |  | 37.2 | 37.2 | 37.2 | 24.1 | 22.5 | 28.6 | 32.8 | top |  |
| 8 | Leggings of Freedom and Sorrow (270115) | 31.5 |  |  |  | 31.5 | 30.4 | 31.5 | 14.6 | 13.2 | 22.5 | 37.0 | top |  |
| 9 | Leggings of Destruction (18524) | 36.2 |  |  |  | 36.2 | 35.9 | 36.2 | 22.1 | 19.9 | 27.4 | 33.5 | top, guide |  |
| 10 | Beaststalker's Pants (16678) | 25.1 |  |  | 2.0 | 27.1 | 26.4 | 27.1 | 17.9 | 17.9 | 22.9 | 35.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Cured Staghide Leggings (276339) | 27.8 |  |  |  | 27.8 | 26.8 | 27.8 | 12.4 | 11.2 | 20.1 | 34.4 | top |  |
| 12 | Plaguehound Leggings (18736) | 21.8 |  |  |  | 21.8 | 33.6 | 21.8 | 12.3 | 12.8 | 17.8 | 32.2 | top |  |
| 13 | Silvermoon Leggings (18378) | 30.6 |  |  |  | 30.6 | 33.0 | 30.6 | 19.9 | 18.3 | 23.8 | 25.7 | top |  |
| 14 | Savage Gladiator Leggings (11728) | 31.1 |  |  | 1.6 | 32.7 | 31.8 | 32.7 | 19.3 | 18.8 | 24.7 | 32.9 | top |  |
| 15 | Bloodmail Legguards (14612) | 30.4 |  |  | 2.0 | 32.4 | 31.9 | 32.4 | 20.8 | 19.8 | 25.3 | 30.4 | top |  |
| 16 | Legplates of The Five Thunders (227020) | 30.6 |  |  | 1.4 | 32.1 | 32.4 | 32.1 | 21.4 | 19.9 | 24.6 | 23.8 | top |  |
| 17 | Shadowcraft Pants (16709) | 23.5 |  |  | 2.0 | 25.5 | 24.4 | 25.5 | 14.9 | 14.9 | 19.9 | 31.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Masterwork Legplates of Shadow Protection (10273, suffix 990562) | 31.8 |  |  |  | 31.8 | 31.0 | 31.8 | 13.8 | 13.1 | 19.2 | 20.5 | top |  |
| 18 | Masterwork Legplates of the Monkey (10273, suffix 638) | 29.4 |  |  |  | 29.4 | 28.3 | 29.4 | 15.8 | 15.4 | 21.4 | 30.1 | top |  |
| 19 | Outrider's Silk Leggings (22747) | 31.4 |  |  |  | 31.4 | 31.8 | 31.4 | 19.8 | 18.1 | 22.9 | 22.4 | top |  |
| 20 | Mercurial Legguards of Agility (10162, suffix 370) | 18.1 |  |  |  | 18.1 | 17.2 | 18.1 | 11.0 | 11.8 | 15.9 | 29.1 | top |  |
| 20 | Mercurial Legguards of Shadow Protection (10162, suffix 990562) | 31.6 |  |  |  | 31.6 | 30.9 | 31.6 | 13.8 | 12.9 | 19.1 | 20.4 | top |  |
| 20 | Mercurial Legguards of the Monkey (10162, suffix 635) | 28.2 |  |  |  | 28.2 | 27.1 | 28.2 | 15.2 | 14.8 | 20.5 | 28.7 | top |  |
| 21 | Triumphant Legplates of Agility (15685, suffix 370) | 18.1 |  |  |  | 18.1 | 17.2 | 18.1 | 11.0 | 11.8 | 15.9 | 29.1 | top |  |
| 21 | Triumphant Legplates of Shadow Protection (15685, suffix 990562) | 31.6 |  |  |  | 31.6 | 30.9 | 31.6 | 13.8 | 12.9 | 19.1 | 20.4 | top |  |
| 22 | Spearfisher's Waders (287031) | 19.6 |  |  |  | 19.6 | 19.8 | 19.6 | 12.2 | 13.5 | 18.6 | 31.5 | top |  |
| 23 | Tristam Legguards (12964) | 28.6 |  |  |  | 28.6 | 29.4 | 28.6 | 14.8 | 16.0 | 22.8 | 31.4 | top, guide |  |
| 24 | High Priestess's Kilt (286640) | 26.1 |  |  |  | 26.1 | 31.2 | 26.1 | 16.0 | 13.4 | 19.2 | 18.7 | top |  |
| 25 | Magnificent Leggings of Agility (15676, suffix 370) | 17.9 |  |  |  | 17.9 | 16.9 | 17.9 | 10.8 | 11.7 | 15.8 | 28.9 | top |  |
| 25 | Magnificent Leggings of Shadow Protection (15676, suffix 990572) | 30.1 |  |  |  | 30.1 | 29.4 | 30.1 | 13.2 | 12.4 | 18.2 | 19.4 | top |  |
| 26 | Crypt Stalker Leggings (13531) | 30.1 |  |  |  | 30.1 | 29.4 | 30.1 | 11.5 | 10.6 | 18.6 | 25.2 | top |  |
| 27 | Blademaster Leggings (12963) | 14.2 |  |  |  | 14.2 | 29.6 | 14.2 | 8.6 | 10.4 | 15.7 | 28.1 | top |  |
| 28 | Magister's Leggings (16687) | 14.9 |  |  | 2.4 | 17.4 | 29.4 | 17.4 | 11.8 | 10.8 | 13.0 | 12.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Maelstrom Leggings (14522) | 29.0 |  |  |  | 29.0 | 28.9 | 29.0 | 17.4 | 15.7 | 20.6 | 19.7 | top |  |
| 30 | Impenetrable Legguards of Shadow Protection (15665, suffix 990531) | 28.8 |  |  |  | 28.8 | 28.1 | 28.8 | 12.6 | 11.9 | 17.4 | 18.6 | top |  |
| 33 | Legplates of the Chromatic Defier (12945) | 28.2 |  |  |  | 28.2 | 28.6 | 28.2 | 16.9 | 15.8 | 20.4 | 19.8 | top |  |
| 45 | Leggings of The Five Thunders (227012) | 25.1 |  |  | 1.4 | 26.6 | 26.8 | 26.6 | 16.9 | 15.6 | 19.6 | 18.6 | top |  |
| 50 | Pristine Scorpid Leggings (252606) | 23.6 |  |  |  | 23.6 | 25.6 | 23.6 | 19.8 | 18.3 | 21.4 | 20.4 | top |  |
| 52 | Kilt of Elements (16668) | 20.3 |  |  | 2.4 | 22.7 | 25.6 | 22.7 | 16.7 | 15.4 | 18.8 | 17.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Necropile Leggings (14632) | 22.8 |  |  | 1.5 | 24.2 | 24.1 | 24.2 | 14.8 | 13.2 | 17.1 | 16.8 | set partner |  |
| 64 | Wildheart Kilt (16719) | 20.6 |  |  | 3.1 | 23.8 | 24.1 | 23.8 | 16.6 | 15.3 | 18.4 | 17.9 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Cadaverous Leggings (14638) | 22.8 |  |  | 0.8 | 23.5 | 23.8 | 23.5 | 13.7 | 13.3 | 17.5 | 20.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 71 | Defias Enforcer's Legguards (276746) | 10.9 |  |  |  | 10.9 | 23.4 | 10.9 | 6.7 | 7.3 | 9.9 | 19.5 | unvalued: set not in the sim |  |
| 95 | Ironfeather Leggings (252486) | 19.0 |  |  |  | 19.0 | 20.9 | 19.0 | 16.9 | 15.2 | 17.9 | 17.5 | top |  |
| 99 | Dreadmist Leggings (16699) | 18.0 |  |  | 2.4 | 20.4 | 20.6 | 20.4 | 13.7 | 12.4 | 15.2 | 14.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Stormshroud Pants (15057) | 13.8 |  |  | 0.1 | 13.8 | 15.8 | 13.8 | 10.4 | 9.6 | 14.2 | 20.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | The Postmaster's Trousers (13389) | 17.1 |  |  | 1.4 | 18.6 | 18.9 | 18.6 | 12.9 | 11.8 | 14.3 | 14.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Devout Skirt (16694) | 15.1 |  |  | 2.4 | 17.5 | 17.8 | 17.5 | 12.1 | 10.9 | 13.2 | 12.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 20.6 |  |  | 2.0 | 22.6 | 35.5 | 22.6 | 14.8 | 14.1 | 17.9 | 21.1 | top, current |  |
| 2 | Ash Covered Boots (18716) | 23.1 |  |  |  | 23.1 | 22.9 | 23.1 | 10.4 | 11.3 | 18.5 | 33.6 | top |  |
| 3 | Greaves of Withering Despair (22240) | 17.5 |  |  |  | 17.5 | 30.8 | 17.5 | 10.9 | 10.1 | 12.9 | 12.4 | top |  |
| 4 | Defiler's Chain Greaves (20154) | 26.1 |  |  | 2.9 | 28.9 | 28.1 | 28.9 | 17.5 | 16.9 | 22.1 | 28.9 | top, guide |  |
| 5 | Defiler's Mail Greaves (20199) | 26.1 |  |  | 2.9 | 28.9 | 28.1 | 28.9 | 17.5 | 16.9 | 22.1 | 28.9 | top |  |
| 6 | Drudge Boots (21532) | 28.2 |  |  |  | 28.2 | 27.4 | 28.2 | 15.9 | 15.6 | 20.9 | 28.9 | top |  |
| 7 | Beaststalker's Boots (16675) | 21.5 |  |  | 2.0 | 23.6 | 22.6 | 23.6 | 14.3 | 14.4 | 18.9 | 28.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Shadowy Mail Greaves (18694) | 27.9 |  |  |  | 27.9 | 27.4 | 27.9 | 13.4 | 12.4 | 17.6 | 18.0 | top |  |
| 9 | Boots of Ferocity (22472) | 24.6 |  |  |  | 24.6 | 24.1 | 24.6 | 12.4 | 11.2 | 17.9 | 27.2 | top |  |
| 10 | Kayser's Boots of Precision (22231) | 14.2 |  |  |  | 14.2 | 27.2 | 14.2 | 8.8 | 7.8 | 10.3 | 10.2 | top |  |
| 11 | Windreaver Greaves (13967) | 14.7 |  |  |  | 14.7 | 27.2 | 14.7 | 9.2 | 9.7 | 12.8 | 22.1 | top |  |
| 12 | Timmy's Galoshes (13402) | 23.4 |  |  |  | 23.4 | 22.6 | 23.4 | 13.7 | 13.3 | 18.1 | 26.4 | top, guide |  |
| 13 | Savage Gladiator Greaves (11731) | 23.1 |  |  | 1.6 | 24.8 | 24.1 | 24.8 | 14.9 | 14.7 | 19.1 | 25.9 | top, guide |  |
| 14 | Shadowcraft Boots (16711) | 17.6 |  |  | 2.0 | 19.6 | 22.6 | 19.6 | 11.8 | 11.9 | 15.8 | 25.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Mongoose Boots (18506) | 18.4 |  |  |  | 18.4 | 17.4 | 18.4 | 10.2 | 10.5 | 14.6 | 25.8 | top |  |
| 16 | Octoclaw Chain Boots (280017) | 25.7 |  |  |  | 25.7 | 25.0 | 25.7 | 14.8 | 13.9 | 18.9 | 23.8 | top |  |
| 17 | Treads of The Five Thunders (227023) | 24.1 |  |  | 1.4 | 25.6 | 25.4 | 25.6 | 17.0 | 15.8 | 19.6 | 18.9 | top |  |
| 18 | Defiler's Leather Boots (20186) | 22.6 |  |  | 2.9 | 25.6 | 24.8 | 25.6 | 15.4 | 14.9 | 19.2 | 24.8 | top |  |
| 19 | Swiftdart Battleboots (13284) | 22.8 |  |  |  | 22.8 | 22.0 | 22.8 | 13.3 | 13.0 | 17.6 | 25.5 | top, guide |  |
| 20 | Defiler's Lizardhide Boots (20167) | 22.7 |  |  | 2.6 | 25.3 | 24.8 | 25.3 | 15.7 | 14.8 | 19.0 | 22.6 | top |  |
| 21 | Slippers of The Five Thunders (227007) | 23.1 |  |  | 1.4 | 24.6 | 25.1 | 24.6 | 16.8 | 15.6 | 19.1 | 18.2 | top |  |
| 22 | Potent Treads (279906) | 24.7 |  |  |  | 24.7 | 24.5 | 24.7 | 12.5 | 10.7 | 17.5 | 23.2 | top |  |
| 23 | Dunestalker's Boots (20715) | 19.2 |  |  |  | 19.2 | 18.5 | 19.2 | 11.3 | 11.3 | 15.2 | 24.4 | top |  |
| 24 | Swiftwalker Boots (12553) | 17.6 |  |  |  | 17.6 | 16.8 | 17.6 | 10.2 | 10.4 | 14.2 | 24.4 | top |  |
| 25 | Heavy Timbermaw Boots (19048) | 24.2 |  |  |  | 24.2 | 23.8 | 24.2 | 13.0 | 11.8 | 16.1 | 15.4 | top |  |
| 26 | Wind Dancer Boots (13260) | 12.8 |  |  |  | 12.8 | 13.3 | 12.8 | 6.8 | 8.6 | 12.3 | 23.9 | top |  |
| 27 | Odious Greaves (18379) | 23.9 |  |  |  | 23.9 | 23.6 | 23.9 | 13.8 | 12.5 | 16.6 | 15.9 | top |  |
| 28 | Fleetfoot Greaves (11627) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | 10.9 | 11.1 | 15.0 | 23.9 | top |  |
| 29 | Masterwork Boots of Shadow Protection (10270, suffix 990365) | 23.7 |  |  |  | 23.7 | 23.1 | 23.7 | 10.4 | 9.8 | 14.3 | 15.3 | top |  |
| 30 | Triumphant Sabatons of Shadow Protection (15678, suffix 990365) | 23.7 |  |  |  | 23.7 | 23.1 | 23.7 | 10.4 | 9.8 | 14.3 | 15.3 | top |  |
| 31 | Dawn Treaders (19052) | 23.4 |  |  |  | 23.4 | 22.5 | 23.4 | 12.9 | 12.3 | 16.9 | 23.6 | top |  |
| 32 | Boots of the Shrieker (13398) | 21.2 |  |  |  | 21.2 | 23.5 | 21.2 | 12.2 | 11.1 | 15.2 | 15.8 | top |  |
| 33 | Defiler's Cloth Boots (20159) | 20.4 |  |  | 2.6 | 22.9 | 22.9 | 22.9 | 14.6 | 13.5 | 16.9 | 16.5 | top |  |
| 35 | Hivethrasher's Boots (275615) | 17.6 |  |  |  | 17.6 | 16.8 | 17.6 | 9.7 | 9.8 | 13.7 | 22.8 | top |  |
| 39 | Bloodshot Greaves (10846) | 22.1 |  |  |  | 22.1 | 21.7 | 22.1 | 13.1 | 12.2 | 16.2 | 18.6 | top |  |
| 41 | Cadaverous Walkers (14641) | 21.4 |  |  | 0.8 | 22.1 | 21.7 | 22.1 | 12.2 | 11.1 | 14.8 | 14.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 51 | Greaves of The Five Thunders (227015) | 19.1 |  |  | 1.4 | 20.5 | 20.5 | 20.5 | 13.2 | 12.2 | 15.2 | 14.2 | top |  |
| 63 | Dreadmist Sandals (16704) | 17.4 |  |  | 2.4 | 19.8 | 19.7 | 19.8 | 12.3 | 11.2 | 14.1 | 13.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Necropile Boots (14631) | 17.2 |  |  | 1.5 | 18.7 | 18.8 | 18.7 | 11.9 | 10.9 | 13.6 | 13.4 | set partner |  |
| 78 | The Postmaster's Treads (13391) | 16.7 |  |  | 1.4 | 18.2 | 18.2 | 18.2 | 11.8 | 10.7 | 13.3 | 13.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 93 | Defias Enforcer's Prowlers (287021) | 17.1 |  |  |  | 17.1 | 16.9 | 17.1 | 9.6 | 8.6 | 11.4 | 11.2 | unvalued: set not in the sim |  |
| 98 | Boots of Elements (16670) | 12.1 |  |  | 2.4 | 14.5 | 14.8 | 14.5 | 10.8 | 11.0 | 12.8 | 16.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Boots (16715) | 12.8 |  |  | 3.1 | 16.0 | 16.1 | 16.0 | 10.9 | 10.1 | 12.1 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Magister's Boots (16682) | 10.9 |  |  | 2.4 | 13.3 | 13.7 | 13.3 | 10.0 | 9.2 | 10.8 | 10.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Stormcloth Boots (10039) | 13.3 |  |  |  | 13.3 | 13.7 | 13.3 | 8.6 | 8.1 | 9.8 | 9.8 | unvalued: set not in the sim |  |
| 133 | Devout Sandals (16691) | 10.7 |  |  | 2.4 | 13.2 | 13.2 | 13.2 | 9.1 | 8.2 | 9.9 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (54 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 12.6 |  |  |  | 12.6 | 26.2 | 12.6 | 8.7 | 6.8 | 9.4 | 9.5 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 11.2 |  |  |  | 11.2 | 23.6 | 11.2 | 6.0 | 6.0 | 8.6 | 15.5 | top, current |  |
| 3 | Drakeclaw Band of Eluding (10795, suffix 1769) | 9.2 |  |  |  | 9.2 | 9.5 | 9.2 | 3.0 | 4.5 | 9.2 | 22.9 | top |  |
| 3 | Drakeclaw Band of Stamina (10795, suffix 287) | 15.6 |  |  |  | 15.6 | 15.1 | 15.6 | 6.5 | 5.3 | 9.7 | 13.2 | top |  |
| 3 | Drakeclaw Band of the Monkey (10795, suffix 610) | 15.0 |  |  |  | 15.0 | 14.3 | 15.0 | 6.7 | 6.0 | 10.6 | 18.6 | top |  |
| 4 | Venomvessel Ring (280015) | 8.2 |  |  |  | 8.2 | 22.4 | 8.2 | 3.9 | 3.3 | 4.8 | 4.7 | top |  |
| 5 | Rune Band of Wizardry (22339) | 8.0 |  |  |  | 8.0 | 21.2 | 8.0 | 5.0 | 4.5 | 5.8 | 5.8 | top |  |
| 6 | Ring of Awareness (272409) | 18.2 |  |  |  | 18.2 | 18.0 | 18.2 | 7.6 | 6.0 | 12.5 | 20.2 | top |  |
| 7 | Blackstone Ring (17713) | 6.0 |  |  |  | 6.0 | 19.2 | 6.0 | 3.7 | 3.3 | 4.2 | 4.2 | top |  |
| 8 | Don Rodrigo's Band (21563) | 11.8 |  |  |  | 11.8 | 18.1 | 11.8 | 9.8 | 7.3 | 10.8 | 10.4 | top |  |
| 9 | Channeler's Ring (272406) | 4.3 |  |  |  | 4.3 | 17.9 | 4.3 | 4.2 | 3.9 | 4.3 | 4.3 | top |  |
| 10 | Band of the Steadfast Hero (22331) | 17.6 |  |  |  | 17.6 | 17.2 | 17.6 | 7.5 | 6.1 | 11.8 | 17.8 | top |  |
| 11 | Prismatic Band of Eluding (12017, suffix 1773) | 5.4 |  |  |  | 5.4 | 5.8 | 5.4 | 2.1 | 4.0 | 6.6 | 17.4 | top |  |
| 11 | Prismatic Band of the Beast (12017, suffix 990309) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | 6.7 | 6.2 | 8.7 | 12.2 | top |  |
| 11 | Prismatic Band of the Defender (12017, suffix 990423) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | 6.5 | 5.5 | 9.5 | 12.9 | top |  |
| 12 | Myrmidon's Signet (2246) | 17.4 |  |  |  | 17.4 | 16.8 | 17.4 | 9.5 | 8.8 | 12.0 | 15.5 | top, guide |  |
| 13 | Innervating Band (18701) | 12.3 |  |  |  | 12.3 | 11.4 | 12.3 | 6.5 | 6.5 | 9.3 | 16.8 | top |  |
| 14 | Ezra's Seal of Authenticity (276396) | 14.8 |  |  |  | 14.8 | 14.9 | 14.8 | 6.8 | 6.5 | 10.8 | 16.6 | top |  |
| 15 | Jungle Ring of Eluding (12016, suffix 1770) | 5.0 |  |  |  | 5.0 | 5.4 | 5.0 | 1.9 | 3.7 | 6.2 | 16.6 | top |  |
| 15 | Jungle Ring of the Defender (12016, suffix 990424) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | 6.2 | 5.2 | 9.1 | 12.5 | top |  |
| 16 | Tarnished Elven Ring (18500) | 3.8 |  |  |  | 3.8 | 16.6 | 3.8 | 2.4 | 2.5 | 3.8 | 8.8 | top |  |
| 17 | Dark Iron Ring of Eluding (11945, suffix 1766) | 4.7 |  |  |  | 4.7 | 5.1 | 4.7 | 1.6 | 3.5 | 5.9 | 15.8 | top |  |
| 18 | Arctic Ring of Eluding (12014, suffix 1766) | 4.7 |  |  |  | 4.7 | 5.1 | 4.7 | 1.6 | 3.5 | 5.9 | 15.8 | top |  |
| 19 | Swamp Ring of Eluding (12015, suffix 1768) | 4.7 |  |  |  | 4.7 | 5.1 | 4.7 | 1.6 | 3.5 | 5.9 | 15.8 | top |  |
| 20 | Ring of Demonic Potency (18315) | 14.8 |  |  |  | 14.8 | 14.5 | 14.8 | 5.6 | 4.3 | 9.7 | 15.7 | top |  |
| 21 | Band of Flesh (13373) | 15.4 |  |  |  | 15.4 | 14.9 | 15.4 | 8.1 | 7.2 | 10.1 | 11.5 | top |  |
| 22 | Legionnaire's Band (19510) | 12.1 |  |  |  | 12.1 | 11.7 | 12.1 | 7.3 | 7.2 | 9.6 | 15.0 | top |  |
| 23 | Ring of Demonic Guile (18314) | 2.1 |  |  |  | 2.1 | 14.8 | 2.1 | 1.8 | 1.6 | 1.9 | 1.9 | top |  |
| 24 | Naglering (11669) | 14.4 | 0.3 |  |  | 14.8 | 14.4 | 14.8 | 6.3 | 5.2 | 9.8 | 13.9 | top |  |
| 25 | Magus Ring (13283) | 8.2 |  |  |  | 8.2 | 14.7 | 8.2 | 5.0 | 4.2 | 5.7 | 5.6 | top |  |
| 26 | Magma Forged Band (22255) | 10.8 |  |  |  | 10.8 | 10.3 | 10.8 | 6.3 | 6.3 | 8.6 | 14.6 | top |  |
| 27 | Opal Ring of the Beast (11980, suffix 990309) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | 6.7 | 6.2 | 8.7 | 12.2 | top |  |
| 27 | Opal Ring of the Defender (11980, suffix 990423) | 14.4 |  |  |  | 14.4 | 14.2 | 14.4 | 6.5 | 5.5 | 9.5 | 12.9 | top |  |
| 27 | Opal Ring of the Monkey (11980, suffix 614) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | 6.3 | 6.2 | 8.8 | 14.3 | top |  |
| 28 | Don Mauricio's Band of Domination (22433) | 13.7 |  |  |  | 13.7 | 14.3 | 13.7 | 9.6 | 7.8 | 10.6 | 10.6 | top |  |
| 29 | Jasper Link of Eluding (11978, suffix 1760) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 3.0 | 5.2 | 14.1 | top |  |
| 29 | Jasper Link of the Defender (11978, suffix 990244) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | 5.7 | 4.7 | 8.4 | 11.8 | top |  |
| 30 | Peridot Circle of Eluding (11979, suffix 1760) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 3.0 | 5.2 | 14.1 | top |  |
| 30 | Peridot Circle of the Defender (11979, suffix 990424) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | 6.2 | 5.2 | 9.1 | 12.5 | top |  |
| 31 | Quicksilver Ring of the Defender (11991, suffix 990244) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | 5.7 | 4.7 | 8.4 | 11.8 | top |  |
| 32 | Vermilion Band of the Defender (11992, suffix 990424) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | 6.2 | 5.2 | 9.1 | 12.5 | top |  |
| 33 | Obsidian Band of Eluding (12004, suffix 1760) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 3.0 | 5.2 | 14.1 | top |  |
| 33 | Obsidian Band of the Defender (12004, suffix 990244) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | 5.7 | 4.7 | 8.4 | 11.8 | top |  |
| 34 | Granite Ring of Eluding (12005, suffix 1760) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 3.0 | 5.2 | 14.1 | top |  |
| 34 | Granite Ring of the Defender (12005, suffix 990424) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | 6.2 | 5.2 | 9.1 | 12.5 | top |  |
| 35 | Ouroboros Ring (260216) | 13.8 |  |  |  | 13.8 | 13.6 | 13.8 | 7.5 | 6.7 | 9.1 | 8.8 | top |  |
| 36 | Insurgent's Band (272064) | 13.4 |  |  |  | 13.4 | 13.2 | 13.4 | 7.0 | 6.1 | 8.4 | 8.5 | top |  |
| 46 | Band of the Ogre King (18522) | 12.2 |  |  |  | 12.2 | 12.1 | 12.2 | 7.0 | 6.3 | 8.2 | 8.2 | top |  |
| 47 | Painweaver Band (13098) | 11.7 |  |  |  | 11.7 | 12.2 | 11.7 | 8.2 | 6.4 | 8.8 | 8.8 | top |  |
| 49 | Blood of the Martyr (17045) | 11.8 |  |  |  | 11.8 | 11.9 | 11.8 | 7.5 | 6.8 | 8.7 | 8.7 | top |  |
| 50 | Deep Rooted Ring (19109) | 11.8 |  |  |  | 11.8 | 11.9 | 11.8 | 7.5 | 6.8 | 8.7 | 8.7 | top |  |
| 74 | Amalgam's Band (22326) | 9.1 |  |  |  | 9.1 | 9.2 | 9.1 | 6.8 | 5.2 | 7.3 | 7.3 | top |  |
| 75 | The Postmaster's Seal (13392) | 7.4 |  |  | 1.4 | 8.8 | 9.2 | 8.8 | 6.5 | 6.1 | 7.0 | 6.8 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 13.4 |  |  |  | 13.4 | 13.3 | 13.4 | 3.8 | 2.4 | 9.6 | 20.8 | top, guide |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 4.3 |  |  |  | 4.3 | 5.6 | 4.3 | 0.2 | 3.4 | 6.8 | 19.6 | top, guide: unmodelled use |  |
| 3 | Adaptive Combat Assistant (272437) | 9.1 | 2.2 |  |  | 11.3 | 15.3 | 11.3 | 12.1 | 11.7 | 11.3 | 11.3 | top, current |  |
| 4 | Smolderweb's Eye (13213) | 0.1 |  |  |  | 0.1 | 13.2 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | top |  |
| 5 | The Lion Horn of Stormwind (14557) | 8.2 |  |  |  | 8.2 | 8.2 | 8.2 | 2.4 | 1.4 | 5.9 | 12.8 | top |  |
| 6 | Demon's Blood (10779) | 11.3 |  |  |  | 11.3 | 11.2 | 11.3 | 3.0 | 2.7 | 6.5 | 11.6 | top |  |
| 7 | Cannonball Runner (13382) | 0.0 | 4.0 |  |  | 4.0 | 10.5 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 8 | Shen'dralar Relic (277559) | 10.5 |  |  |  | 10.5 | 10.2 | 10.5 | 4.2 | 3.8 | 6.1 | 6.9 | top |  |
| 9 | Rune of the Guard Captain (19120) | 1.1 |  |  |  | 1.1 | 10.3 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top |  |
| 10 | Smotts' Compass (4130) | 2.1 |  |  |  | 2.1 | 2.8 | 2.1 | 0.1 | 1.7 | 3.4 | 9.8 | top |  |
| 11 | Mark of Tyranny (13966) | 2.1 |  |  |  | 2.1 | 2.8 | 2.1 | 0.1 | 1.7 | 3.4 | 9.8 | top, guide |  |
| 12 | Frostwolf Insignia Rank 3 (17906) | 2.1 |  |  |  | 2.1 | 2.8 | 2.1 | 0.1 | 1.7 | 3.4 | 9.8 | top, unvalued: unmodelled use |  |
| 13 | Frostwolf Insignia Rank 4 (17907) | 2.1 |  |  |  | 2.1 | 2.8 | 2.1 | 0.1 | 1.7 | 3.4 | 9.8 | top, unvalued: unmodelled use |  |
| 14 | Frostwolf Insignia Rank 5 (17908) | 2.1 |  |  |  | 2.1 | 2.8 | 2.1 | 0.1 | 1.7 | 3.4 | 9.8 | top, unvalued: unmodelled use |  |
| 15 | Arena Grand Master (19024) | 2.1 |  |  |  | 2.1 | 2.8 | 2.1 | 0.1 | 1.7 | 3.4 | 9.8 | top, unvalued: unmodelled use |  |
| 16 | Relentless Raider's Seal (272060) | 9.7 |  |  |  | 9.7 | 9.3 | 9.7 | 4.1 | 3.6 | 5.7 | 6.2 | top |  |
| 17 | Ultra-Flash Shadow Reflector (18639) | 9.7 |  |  |  | 9.7 | 9.4 | 9.7 | 2.4 | 2.6 | 4.7 | 6.9 | top, unvalued: unmodelled use |  |
| 18 | Parachute-Priest Pager (274761) | 9.7 |  |  |  | 9.7 | 9.4 | 9.7 | 2.4 | 2.6 | 4.7 | 6.9 | top |  |
| 19 | Sayaad Charm (284231) | 9.7 |  |  |  | 9.7 | 9.4 | 9.7 | 2.4 | 2.6 | 4.7 | 6.9 | top |  |
| 20 | Fingerbreaker Stamp (276743) | 6.2 |  |  |  | 6.2 | 6.2 | 6.2 | 1.8 | 1.1 | 4.4 | 9.6 | top |  |
| 21 | Chained Essence of Eranikus (10455) | 0.0 | 9.3 |  |  | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | top, current |  |
| 22 | Defiler's Talisman (20072) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | 4.2 | 3.6 | 5.4 | 5.4 | top, unvalued: unmodelled use |  |
| 23 | Darkspear Voodoo Seal (272061) | 8.0 |  |  |  | 8.0 | 7.0 | 8.0 | 3.5 | 3.0 | 4.6 | 4.5 | top |  |
| 24 | Defiler's Talisman (21115) | 7.7 |  |  |  | 7.7 | 7.3 | 7.7 | 3.5 | 3.0 | 4.5 | 4.5 | top, unvalued: unmodelled use |  |
| 25 | Mushgog's Crown of Thorns (277558) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | 1.8 | 1.9 | 3.5 | 5.2 | top |  |
| 26 | Mark of the Chosen (17774) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | 7.0 | 7.0 | 7.0 | 7.0 | top |  |
| 27 | Guardian Talisman (1490) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | 3.2 | 2.8 | 4.0 | 4.0 | top |  |
| 28 | Force of Will (11810) | 4.2 | 0.4 |  |  | 4.5 | 4.5 | 4.5 | 1.6 | 1.1 | 3.4 | 6.8 | top |  |
| 29 | Blackhand's Breadth (13965) | 3.9 | 2.1 |  |  | 6.0 | 6.7 | 6.0 | 6.1 | 4.9 | 6.0 | 6.0 | top |  |
| 30 | Scalding Flamehoof (280074) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 3.7 | 3.5 | 4.5 | 6.5 | top |  |
| 31 | Second Wind (11819) | 0.9 | 5.2 |  |  | 6.2 | 6.3 | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | top |  |
| 32 | Golden Banana (270226) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | top |  |
| 33 | Infernal Lasso (219345) | 1.6 | 3.0 |  |  | 4.6 | 4.8 | 4.6 | 4.5 | 4.5 | 4.6 | 4.6 | top |  |
| 34 | Burst of Knowledge (11832) | 0.5 | 4.1 |  |  | 4.6 | 3.6 | 4.6 | 4.1 | 4.0 | 4.2 | 4.0 | top |  |
| 35 | Heart of Wyrmthalak (22321) | 0.0 | 4.4 |  |  | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | 4.5 | top |  |
| 36 | Royal Seal of Eldre'Thalas (18471) | 3.8 |  |  |  | 3.8 | 4.3 | 3.8 | 3.5 | 3.7 | 3.9 | 3.8 | top |  |
| 38 | Jewel of the Guard Captain (270225) | 3.5 |  |  |  | 3.5 | 4.0 | 3.5 | 3.5 | 2.9 | 3.5 | 3.5 | top |  |
| 39 | Hand of Justice (11815) | 0.9 | 2.7 |  |  | 3.6 | 3.8 | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | top |  |
| 41 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | 3.4 | top |  |
| 52 | Vigilance Charm (18370) | 1.6 |  |  |  | 1.6 | 1.9 | 1.6 | 1.8 | 1.6 | 1.7 | 1.7 | guide |  |
| 62 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | 0.1 | 0.3 | 0.3 | 0.2 | unvalued: unmodelled use |  |
| 65 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 67 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 105 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.1 | -0.2 | -0.0 | -0.1 | -0.3 | -0.4 | unvalued: unmodelled use |  |

## mainhand (38 of 582 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 145.8 |  |  | 145.8 | 145.8 | 145.8 | 145.8 | 145.8 | 145.8 | 145.8 | top, current |  |
| 2 | Ironfoe (11684) | 0.0 | 23.9 | 41.6 |  | 65.5 | 65.5 | 65.5 | 65.5 | 65.5 | 65.5 | 65.5 | top, guide |  |
| 3 | Mastersmith's Hammer (18048) | 20.6 |  | 20.6 |  | 41.3 | 56.0 | 41.3 | 36.8 | 36.2 | 38.1 | 38.2 | top |  |
| 4 | Bone Slicing Hatchet (18737) | 8.5 |  | 40.6 |  | 49.1 | 48.5 | 49.1 | 45.2 | 45.4 | 47.4 | 53.9 | top |  |
| 5 | Lefty's Brass Knuckle (22317) | 5.7 |  | 41.5 |  | 47.2 | 47.0 | 47.2 | 45.6 | 46.0 | 47.1 | 53.1 | top |  |
| 6 | Hand of Edward the Odd (2243) | 19.4 | -0.7 | 31.6 |  | 50.2 | 53.0 | 50.2 | 49.8 | 49.4 | 50.2 | 50.1 | top, guide |  |
| 7 | Bloodfist (11744) | 5.5 | 12.0 | 35.4 |  | 52.9 | 52.8 | 52.9 | 50.5 | 50.1 | 51.0 | 51.0 | top |  |
| 8 | Lightcrest Hammer (276419) | 0.0 | 16.9 | 34.8 |  | 51.8 | 51.8 | 51.8 | 51.8 | 51.8 | 51.8 | 51.8 | top |  |
| 9 | Flurry Axe (871) | 0.0 | 19.4 | 31.7 |  | 51.0 | 51.0 | 51.0 | 51.0 | 51.0 | 51.0 | 51.0 | top |  |
| 10 | Bagh Nakh (250618) | 8.5 |  | 37.5 |  | 46.0 | 45.5 | 46.0 | 42.2 | 42.4 | 44.4 | 50.9 | top |  |
| 11 | Demon's Claw of the Channeler (15240, suffix 990630) | 17.6 |  | 31.8 |  | 49.5 | 50.9 | 49.5 | 45.5 | 45.0 | 46.6 | 46.6 | top |  |
| 11 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 17.1 |  | 31.8 |  | 49.0 | 50.5 | 49.0 | 46.0 | 45.5 | 47.1 | 47.1 | top |  |
| 12 | Well Balanced Axe (18347) | 10.8 |  | 37.3 |  | 48.1 | 47.5 | 48.1 | 43.0 | 42.9 | 45.2 | 50.7 | top |  |
| 13 | Bonechill Hammer (14487) | 0.0 | 12.1 | 36.8 |  | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | top |  |
| 14 | Hedgecutter (18498) | 9.2 | 5.0 | 34.4 |  | 48.6 | 48.4 | 48.6 | 44.1 | 43.5 | 45.2 | 45.2 | top |  |
| 15 | Timeworn Mace (18376) | 10.9 |  | 37.4 |  | 48.4 | 48.1 | 48.4 | 43.4 | 42.7 | 44.6 | 44.5 | top |  |
| 16 | Darkspear Skirmisher's Bludgeon (272091) | 10.8 |  | 36.9 |  | 47.6 | 47.3 | 47.6 | 42.4 | 41.6 | 43.5 | 43.5 | top |  |
| 17 | Cinderedge Crescent (280029) | 10.7 |  | 36.8 |  | 47.5 | 47.6 | 47.5 | 43.5 | 42.3 | 44.4 | 44.4 | top |  |
| 18 | Mindfang (20214) | 27.7 |  | 16.1 |  | 43.9 | 46.7 | 43.9 | 39.8 | 38.0 | 41.1 | 41.0 | top |  |
| 19 | Mass of McGowan (13006) | 9.3 |  | 37.0 |  | 46.2 | 46.1 | 46.2 | 42.2 | 41.6 | 43.2 | 43.2 | top |  |
| 20 | Axe of the Deep Woods (811) | 0.0 | 8.9 | 37.4 |  | 46.2 | 46.2 | 46.2 | 46.2 | 46.2 | 46.2 | 46.2 | top |  |
| 21 | Hammer of the Vesper (18683) | 10.5 |  | 35.6 |  | 46.1 | 45.9 | 46.1 | 41.2 | 40.6 | 42.4 | 42.4 | top |  |
| 24 | Willey's Back Scratcher (22404) | 10.3 |  | 34.8 |  | 45.1 | 44.9 | 45.1 | 40.2 | 39.6 | 41.4 | 41.4 | top |  |
| 28 | Alcor's Sunrazor (14555) | 0.0 | 6.0 | 38.0 |  | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | top |  |
| 29 | Masterwork Stormhammer (12794) | 0.0 | 6.8 | 37.2 |  | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | 44.0 | top, guide |  |
| 30 | Frostbite (19103) | 2.5 |  | 40.9 |  | 43.4 | 43.7 | 43.4 | 43.5 | 43.4 | 43.5 | 43.5 | top |  |
| 31 | Hammer of the Northern Wind (810) | 0.0 | 10.2 | 33.4 |  | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | 43.6 | top |  |
| 32 | Bloody Claws of Attack (280068) | 2.5 |  | 40.5 |  | 43.0 | 43.4 | 43.0 | 43.1 | 42.5 | 43.0 | 43.0 | top |  |
| 35 | Blood Talon (12795) | 0.0 | 0.1 | 42.4 |  | 42.5 | 42.5 | 42.5 | 42.5 | 42.5 | 42.5 | 42.5 | top |  |
| 78 | Demonfork (12621) | 0.0 |  | 33.9 |  | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | unvalued: unmodelled chance on hit |  |
| 88 | Fist of Stone (17733) | 8.3 |  | 24.5 |  | 32.8 | 32.5 | 32.8 | 28.4 | 27.8 | 29.3 | 29.3 | unvalued: unmodelled chance on hit |  |
| 99 | Hurd Smasher (13198) | 0.0 |  | 30.1 |  | 30.1 | 30.1 | 30.1 | 30.1 | 30.1 | 30.1 | 30.1 | unvalued: unmodelled chance on hit |  |
| 104 | Serenity (12781) | 0.0 |  | 29.4 |  | 29.4 | 29.4 | 29.4 | 29.4 | 29.4 | 29.4 | 29.4 | unvalued: unmodelled chance on hit |  |
| 111 | Fist of the Damned (10804) | 2.0 |  | 24.7 |  | 26.8 | 26.8 | 26.8 | 25.2 | 25.1 | 26.1 | 27.9 | unvalued: unmodelled chance on hit |  |
| 129 | Fist of Stone (17943) | 1.1 |  | 22.9 |  | 23.9 | 23.9 | 23.9 | 23.5 | 23.5 | 23.7 | 23.6 | unvalued: unmodelled chance on hit |  |
| 131 | Julie's Dagger (6660) | 0.0 |  | 23.8 |  | 23.8 | 23.8 | 23.8 | 23.8 | 23.8 | 23.8 | 23.8 | unvalued: unmodelled chance on hit |  |
| 136 | Keris of Zul'Serak (12582) | 0.0 | 6.8 | 15.1 |  | 21.9 | 21.9 | 21.9 | 21.9 | 21.9 | 21.9 | 21.9 | guide |  |
| 145 | Enchanted Azsharite Felbane Dagger (10697) | 1.4 |  | 16.4 |  | 17.8 | 17.9 | 17.8 | 17.8 | 17.8 | 17.8 | 17.8 | unvalued: unmodelled use |  |

## offhand (78 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 65.1 |  |  |  | 65.1 | 78.3 | 65.1 | 39.4 | 38.4 | 52.4 | 47.1 | top, top shield, current |  |
| 2 | Masterwork Shield of Blocking (10271, suffix 1678) | 61.4 |  |  |  | 61.4 | 61.0 | 61.4 | 26.7 | 34.0 | 54.6 | 75.3 | top, top shield |  |
| 2 | Masterwork Shield of the Defender (10271, suffix 990423) | 68.5 |  |  |  | 68.5 | 68.3 | 68.5 | 39.0 | 37.7 | 53.8 | 52.2 | top, top shield |  |
| 3 | Hyperion Shield of Blocking (10367, suffix 1677) | 61.4 |  |  |  | 61.4 | 61.0 | 61.4 | 26.7 | 34.0 | 54.6 | 75.3 | top, top shield |  |
| 3 | Hyperion Shield of the Defender (10367, suffix 990423) | 68.5 |  |  |  | 68.5 | 68.3 | 68.5 | 39.0 | 37.7 | 53.8 | 52.2 | top, top shield |  |
| 3 | Hyperion Shield of the Monkey (10367, suffix 613) | 66.0 |  |  |  | 66.0 | 65.5 | 66.0 | 38.6 | 38.1 | 52.8 | 52.8 | top |  |
| 4 | Exalted Shield of Blocking (14982, suffix 1678) | 61.4 |  |  |  | 61.4 | 61.0 | 61.4 | 26.7 | 34.0 | 54.6 | 75.3 | top, top shield |  |
| 4 | Exalted Shield of the Defender (14982, suffix 990423) | 68.5 |  |  |  | 68.5 | 68.3 | 68.5 | 39.0 | 37.7 | 53.8 | 52.2 | top, top shield |  |
| 4 | Exalted Shield of the Monkey (14982, suffix 613) | 66.0 |  |  |  | 66.0 | 65.5 | 66.0 | 38.6 | 38.1 | 52.8 | 52.8 | top |  |
| 5 | Mercurial Guard of Blocking (10158, suffix 1677) | 60.5 |  |  |  | 60.5 | 60.2 | 60.5 | 26.2 | 33.5 | 53.9 | 74.8 | top, top shield |  |
| 5 | Mercurial Guard of the Defender (10158, suffix 990423) | 67.7 |  |  |  | 67.7 | 67.5 | 67.7 | 38.5 | 37.2 | 53.1 | 51.6 | top |  |
| 6 | Draconian Deflector (12602) | 74.5 |  |  |  | 74.5 | 74.4 | 74.5 | 40.8 | 39.0 | 58.6 | 61.9 | top, top shield |  |
| 7 | The Immovable Object (19321) | 73.6 |  |  |  | 73.6 | 73.2 | 73.6 | 42.9 | 42.0 | 59.7 | 54.2 | top, top shield |  |
| 8 | Antique Bulwark (281637) | 72.7 |  |  |  | 72.7 | 72.4 | 72.7 | 39.8 | 37.9 | 56.2 | 58.0 | top, top shield |  |
| 9 | Sacred Protector (16998) | 71.3 |  |  |  | 71.3 | 71.1 | 71.3 | 42.0 | 40.6 | 56.0 | 50.6 | top, top shield |  |
| 10 | Darrowshire Strongguard (14002) | 70.4 |  |  |  | 70.4 | 70.2 | 70.4 | 39.8 | 38.7 | 55.7 | 54.5 | top, top shield |  |
| 11 | Rattlecage Buckler (14528) | 69.9 |  |  |  | 69.9 | 70.0 | 69.9 | 41.2 | 40.4 | 55.4 | 50.8 | top, top shield |  |
| 12 | Avalanchion's Stony Hide (18673) | 68.6 |  |  |  | 68.6 | 68.2 | 68.6 | 39.6 | 38.5 | 54.3 | 49.2 | top, top shield |  |
| 13 | Triumphant Shield of the Defender (15687, suffix 990423) | 68.5 |  |  |  | 68.5 | 68.3 | 68.5 | 39.0 | 37.7 | 53.8 | 52.2 | top |  |
| 13 | Triumphant Shield of the Monkey (15687, suffix 614) | 66.4 |  |  |  | 66.4 | 65.8 | 66.4 | 38.9 | 38.4 | 53.1 | 53.6 | top |  |
| 14 | Skullflame Shield (1168) | 66.5 | 1.8 |  |  | 68.2 | 68.3 | 68.2 | 40.0 | 39.8 | 54.4 | 49.8 | top, top shield, guide |  |
| 15 | Burrow Barricade (274418) | 68.2 |  |  |  | 68.2 | 67.9 | 68.2 | 39.5 | 38.4 | 53.0 | 47.7 | top |  |
| 16 | Draconian Aegis of the Legion (22336) | 67.7 |  |  |  | 67.7 | 68.1 | 67.7 | 41.2 | 40.5 | 54.8 | 49.3 | top, top shield |  |
| 17 | Crest of Supremacy (10835) | 67.8 |  |  |  | 67.8 | 67.6 | 67.8 | 39.3 | 38.1 | 54.4 | 56.8 | top |  |
| 18 | Blackskull Shield (1169) | 63.9 |  |  |  | 63.9 | 67.5 | 63.9 | 41.8 | 40.9 | 52.4 | 47.5 | top, top shield |  |
| 19 | Husk of Nerub'enkan (13529) | 67.2 |  |  |  | 67.2 | 67.0 | 67.2 | 38.6 | 37.8 | 53.0 | 49.4 | top |  |
| 20 | Bloodfur Bulwark (280063) | 66.7 |  |  |  | 66.7 | 66.1 | 66.7 | 33.6 | 36.6 | 56.0 | 63.9 | top, top shield |  |
| 21 | Argent Defender (13243) | 66.4 |  |  |  | 66.4 | 66.2 | 66.4 | 38.8 | 37.9 | 52.4 | 47.0 | top |  |
| 22 | Wall of the Dead (1979) | 66.2 |  |  |  | 66.2 | 66.2 | 66.2 | 39.0 | 38.0 | 51.8 | 46.9 | top |  |
| 23 | Demon Guard of Blocking (10366, suffix 1675) | 58.5 |  |  |  | 58.5 | 58.3 | 58.5 | 27.8 | 33.1 | 51.1 | 65.7 | top, top shield |  |
| 24 | Intricately Runed Shield (18696) | 65.5 |  |  |  | 65.5 | 65.4 | 65.5 | 39.0 | 38.5 | 54.3 | 49.1 | top |  |
| 25 | Plague Defiled Buckler (276456) | 65.1 |  |  |  | 65.1 | 65.3 | 65.1 | 39.1 | 38.6 | 52.3 | 47.1 | top |  |
| 27 | Heroic Guard of Blocking (15887, suffix 1676) | 57.7 |  |  |  | 57.7 | 57.5 | 57.7 | 27.3 | 32.6 | 50.6 | 65.2 | top, top shield |  |
| 28 | Dreadguard's Protector (18756) | 64.8 |  |  |  | 64.8 | 65.2 | 64.8 | 39.8 | 39.1 | 52.7 | 47.4 | top, top shield |  |
| 33 | Engraved Wall of Blocking (10363, suffix 1674) | 56.1 |  |  |  | 56.1 | 56.0 | 56.1 | 26.4 | 31.7 | 49.2 | 63.9 | top, top shield |  |
| 34 | Glorious Shield of Blocking (14973, suffix 1674) | 56.1 |  |  |  | 56.1 | 56.0 | 56.1 | 26.4 | 31.7 | 49.2 | 63.9 | top, top shield |  |
| 36 | Emerald Shield of Blocking (10365, suffix 1674) | 55.4 |  |  |  | 55.4 | 55.2 | 55.4 | 25.9 | 31.2 | 48.5 | 63.3 | top, top shield |  |
| 37 | Raptorscale Bulwark (280014) | 62.6 |  |  |  | 62.6 | 63.2 | 62.6 | 37.7 | 38.6 | 52.7 | 51.1 | top, top shield |  |
| 39 | Ornate Shield of Blocking (10362, suffix 1674) | 54.5 |  |  |  | 54.5 | 54.4 | 54.5 | 25.4 | 30.8 | 47.9 | 62.7 | top |  |
| 40 | Templar Shield of Blocking (10364, suffix 1674) | 54.5 |  |  |  | 54.5 | 54.4 | 54.5 | 25.4 | 30.8 | 47.9 | 62.7 | top |  |
| 41 | Rhombeard Protector (13205) | 61.9 |  |  |  | 61.9 | 62.6 | 61.9 | 39.0 | 38.4 | 51.4 | 46.0 | top |  |
| 46 | Lofty Shield of Blocking (14930, suffix 1672) | 53.6 |  |  |  | 53.6 | 53.5 | 53.6 | 24.8 | 30.1 | 47.0 | 61.9 | top |  |
| 47 | Barrier Shield (18499) | 60.9 |  |  |  | 60.9 | 60.5 | 60.9 | 31.2 | 34.8 | 53.6 | 61.4 | top |  |
| 48 | High Chief's Shield of Blocking (14964, suffix 1672) | 52.9 |  |  |  | 52.9 | 52.7 | 52.9 | 24.3 | 29.6 | 46.4 | 61.3 | top |  |
| 49 | Crusader's Shield of Blocking (10195, suffix 1673) | 52.0 |  |  |  | 52.0 | 51.9 | 52.0 | 23.8 | 29.2 | 45.6 | 60.6 | top |  |
| 50 | Heavy Lamellar Shield of Blocking (10204, suffix 1672) | 52.0 |  |  |  | 52.0 | 51.9 | 52.0 | 23.8 | 29.2 | 45.6 | 60.6 | top |  |
| 56 | Revenant Deflector of Blocking (10093, suffix 1671) | 51.1 |  |  |  | 51.1 | 51.0 | 51.1 | 23.1 | 28.6 | 44.8 | 59.9 | top |  |
| 57 | Nimble Buckler (18303) | 54.5 |  |  |  | 54.5 | 54.0 | 54.5 | 27.2 | 31.1 | 46.9 | 59.8 | top |  |
| 88 | Skull of Burning Shadows (13524) | 4.8 |  |  |  | 4.8 | 17.9 | 4.8 | 1.2 | 1.3 | 2.4 | 3.5 | top held |  |
| 89 | Tome of the Darkspear Prophecy (272087) | 15.8 |  |  |  | 15.8 | 15.6 | 15.8 | 8.8 | 7.7 | 10.5 | 10.5 | top held |  |
| 90 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 13.7 |  |  |  | 13.7 | 13.2 | 13.7 | 5.2 | 4.8 | 7.5 | 8.8 | top held |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | 6.3 | 6.2 | 8.8 | 14.3 | top held |  |
| 91 | Master's Rod of Shadow Protection (15942, suffix 990319) | 13.7 |  |  |  | 13.7 | 13.2 | 13.7 | 5.2 | 4.8 | 7.5 | 8.8 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | 6.3 | 6.2 | 8.8 | 14.3 | top held |  |
| 92 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 13.7 |  |  |  | 13.7 | 13.2 | 13.7 | 5.2 | 4.8 | 7.5 | 8.8 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | 6.3 | 6.2 | 8.8 | 14.3 | top held |  |
| 93 | Tome of Knowledge (13385) | 11.8 |  |  |  | 11.8 | 11.5 | 11.8 | 7.5 | 7.0 | 9.2 | 13.2 | top held |  |
| 94 | Elegant Scepter of Shadow Protection (15940, suffix 990414) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | 4.8 | 4.3 | 6.8 | 8.0 | top held |  |
| 94 | Elegant Scepter of the Monkey (15940, suffix 611) | 11.2 |  |  |  | 11.2 | 10.6 | 11.2 | 5.8 | 5.5 | 8.0 | 13.0 | top held |  |
| 95 | Bonecaster's Star of Shadow Protection (15986, suffix 990414) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | 4.8 | 4.3 | 6.8 | 8.0 | top held |  |
| 95 | Bonecaster's Star of the Monkey (15986, suffix 611) | 11.2 |  |  |  | 11.2 | 10.6 | 11.2 | 5.8 | 5.5 | 8.0 | 13.0 | top held |  |
| 96 | Astral Orb of Shadow Protection (15987, suffix 990414) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | 4.8 | 4.3 | 6.8 | 8.0 | top held |  |
| 96 | Astral Orb of the Monkey (15987, suffix 611) | 11.2 |  |  |  | 11.2 | 10.6 | 11.2 | 5.8 | 5.5 | 8.0 | 13.0 | top held |  |
| 97 | Resplendent Orb of Shadow Protection (15988, suffix 990414) | 12.4 |  |  |  | 12.4 | 12.0 | 12.4 | 4.8 | 4.3 | 6.8 | 8.0 | top held |  |
| 97 | Resplendent Orb of the Monkey (15988, suffix 611) | 11.2 |  |  |  | 11.2 | 10.6 | 11.2 | 5.8 | 5.5 | 8.0 | 13.0 | top held |  |
| 98 | Tome of the Darkspear Prophecy (272088) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | 7.0 | 6.1 | 8.3 | 8.4 | top held |  |
| 99 | Scepter of Interminable Focus (22329) | 5.2 |  |  |  | 5.2 | 12.6 | 5.2 | 5.5 | 4.0 | 5.2 | 5.2 | top held |  |
| 100 | Brightly Glowing Stone (18523) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | 6.8 | 6.1 | 8.2 | 8.2 | top held |  |
| 101 | Cloud Stone (17737) | 1.6 |  |  |  | 1.6 | 12.2 | 1.6 | 1.6 | 1.2 | 1.8 | 1.8 | top held |  |
| 103 | Councillor's Scepter of Agility (15939, suffix 212) | 5.0 |  |  |  | 5.0 | 4.5 | 5.0 | 3.1 | 3.5 | 5.0 | 11.9 | top held |  |
| 105 | Arachnidian Branch of Agility (15985, suffix 212) | 5.0 |  |  |  | 5.0 | 4.5 | 5.0 | 3.1 | 3.5 | 5.0 | 11.9 | top held |  |
| 106 | Faintly Glowing Orb (279912) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | 6.7 | 5.9 | 7.8 | 7.7 | top held |  |
| 109 | Tome of the Lost (22253) | 10.8 |  |  |  | 10.8 | 11.2 | 10.8 | 7.4 | 6.8 | 8.3 | 8.3 | top held |  |
| 110 | Spellbound Tome (18695) | 8.9 |  |  |  | 8.9 | 11.2 | 8.9 | 6.5 | 5.3 | 7.3 | 7.2 | top held |  |
| 123 | Furbolg Medicine Pouch (16768) | 7.7 |  |  |  | 7.7 | 7.3 | 7.7 | 3.5 | 3.0 | 4.5 | 4.5 | unvalued: unmodelled use |  |
| 124 | Obsidian Bauble (18316) | 6.5 |  |  |  | 6.5 | 7.3 | 6.5 | 6.4 | 5.5 | 6.5 | 6.5 | top held |  |
| 145 | Testament of Hope (13315) | 1.1 |  |  |  | 1.1 | 1.2 | 1.1 | 1.1 | 1.1 | 1.1 | 1.0 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -4.8 |  |  |  | -4.8 | -4.0 | -4.8 | -2.5 | -3.1 | -4.7 | -12.3 | unvalued: unmodelled use |  |

## ranged (6 of 6 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 | -0.6 |  |  | -0.6 | -0.6 | -0.6 | -0.6 | -0.6 | -0.6 | -0.6 | top |  |

