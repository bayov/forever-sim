# Shortlist: shaman_warden_max_threat

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a450ad7b267d7370f35a`, in 5m32s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 12.0% (above 8% hit), Defense 309.0 (below 440 Defense), miss+dodge+parry+block 51.9% (below uncrushable).

Final set: hit 12.0% (above 8% hit), Defense 309.0 (below 440 Defense), miss+dodge+parry+block 51.9% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 16.5877, Crit 7.8389, Parry 4.9897, Dodge 4.2869, Block 2.6533, Defense 2.0636
- below 8% hit: Hit 26.2824, Expertise 23.8229, Crit 9.1182, Dodge 5.6161, Parry 5.5981, SpellPenetration 3.6307
- above 8% hit: Expertise 16.5877, Crit 7.8389, Parry 4.9897, Dodge 4.2869, Block 2.6533, Defense 2.0636
- below 440 Defense: Expertise 17.8655, Crit 8.0306, Block -3.9289, SpellPenetration 1.4452, Stamina 0.7101, Defense 0.5879
- above 440 Defense: Expertise 17.0703, Crit 5.6002, Parry 4.3228, Dodge 3.3510, SpellPenetration 1.0692, Stamina 0.6062
- below uncrushable: Expertise 16.5247, Crit 7.8346, Parry 7.5369, Dodge 6.8249, Block 4.1283, SpellPenetration 1.6949
- above uncrushable: Parry 20.3049, Dodge 19.5969, Block 16.9970, Expertise 16.5388, Crit 7.8352, Defense 3.1909

## head (46 of 1901 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 47.2 |  |  |  | 47.2 | 100.2 | 47.2 | 25.1 | 19.9 | 33.8 | 43.4 | top |  |
| 2 | Helm of Narv (2245) | 81.9 |  |  |  | 81.9 | 79.2 | 81.9 | 44.2 | 41.7 | 57.5 | 73.8 | top, guide |  |
| 3 | Coif of The Five Thunders (227002) | 64.6 |  |  | 2.9 | 67.5 | 76.6 | 67.5 | 50.7 | 44.5 | 56.8 | 54.7 | top |  |
| 4 | Tattered Leather Hood (18698) | 52.4 |  |  |  | 52.4 | 76.5 | 52.4 | 26.4 | 24.4 | 34.9 | 44.2 | top |  |
| 5 | Warbear Helm (252485) | 74.7 |  |  |  | 74.7 | 72.4 | 74.7 | 40.9 | 38.0 | 52.0 | 65.2 | top |  |
| 6 | Dinofrill Casque (280019) | 73.1 |  |  |  | 73.1 | 71.8 | 73.1 | 42.4 | 38.4 | 53.8 | 69.1 | top, guide |  |
| 7 | Shapeshifter's Helm (270117) | 57.1 |  |  |  | 57.1 | 55.2 | 57.1 | 29.0 | 26.8 | 43.4 | 72.7 | top |  |
| 8 | Face of The Five Thunders (227021) | 68.1 |  |  | 2.9 | 71.0 | 72.5 | 71.0 | 50.0 | 44.6 | 56.1 | 54.5 | top |  |
| 9 | Beaststalker's Cap (16677) | 65.7 |  |  | 4.0 | 69.7 | 67.5 | 69.7 | 41.4 | 39.8 | 52.9 | 71.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Bone Ring Helm (14539) | 69.5 |  |  |  | 69.5 | 67.6 | 69.5 | 34.7 | 30.6 | 46.5 | 57.7 | top |  |
| 11 | Savage Gladiator Helm (11729) | 65.9 |  |  | 3.3 | 69.2 | 67.2 | 69.2 | 38.8 | 36.7 | 49.2 | 59.7 | top, guide |  |
| 12 | Crown of Tyranny (13359) | 68.7 |  |  |  | 68.7 | 69.1 | 68.7 | 41.8 | 36.5 | 49.2 | 47.8 | top |  |
| 13 | Black Dragonscale Helm (252605) | 54.5 |  |  |  | 54.5 | 55.1 | 54.5 | 41.3 | 38.3 | 49.8 | 69.1 | top, current |  |
| 14 | Carrion Scorpid Helm (18479) | 42.5 |  |  |  | 42.5 | 69.0 | 42.5 | 25.1 | 23.5 | 30.3 | 28.9 | top |  |
| 15 | Skyfury Helm (20134) | 66.8 |  |  |  | 66.8 | 68.9 | 66.8 | 45.9 | 39.3 | 51.4 | 49.5 | top |  |
| 16 | Backwood Helm (18421) | 61.0 |  |  |  | 61.0 | 60.7 | 61.0 | 39.0 | 35.8 | 48.6 | 65.7 | top, guide |  |
| 17 | Eye of Rend (12587) | 50.5 |  |  |  | 50.5 | 65.1 | 50.5 | 34.0 | 28.3 | 38.1 | 37.4 | top |  |
| 18 | Defias Enforcer's Mask (287019) | 58.3 |  |  |  | 58.3 | 64.9 | 58.3 | 40.7 | 37.6 | 44.1 | 43.5 | top, unvalued: set not in the sim |  |
| 19 | Crown of The Five Thunders (227013) | 59.2 |  |  | 2.9 | 62.0 | 63.7 | 62.0 | 42.5 | 37.4 | 47.8 | 45.9 | top |  |
| 20 | Triumphant Skullcap of Shadow Protection (15684, suffix 990562) | 62.4 |  |  |  | 62.4 | 60.9 | 62.4 | 27.0 | 25.4 | 37.5 | 40.2 | top |  |
| 20 | Triumphant Skullcap of the Knight (15684, suffix 990577) | 54.6 |  |  |  | 54.6 | 54.4 | 54.6 | 31.5 | 29.0 | 38.0 | 36.5 | top |  |
| 20 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 57.8 |  |  |  | 57.8 | 55.4 | 57.8 | 31.0 | 30.1 | 41.9 | 59.4 | top |  |
| 21 | Shadowcraft Cap (16707) | 54.1 |  |  | 4.0 | 58.1 | 56.0 | 58.1 | 33.7 | 32.7 | 43.4 | 62.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Masterwork Circlet of Agility (10272, suffix 370) | 35.1 |  |  |  | 35.1 | 33.2 | 35.1 | 21.3 | 23.0 | 31.0 | 57.3 | top |  |
| 22 | Masterwork Circlet of Shadow Protection (10272, suffix 990562) | 62.1 |  |  |  | 62.1 | 60.7 | 62.1 | 26.9 | 25.3 | 37.4 | 40.1 | top |  |
| 22 | Masterwork Circlet of the Beast (10272, suffix 990574) | 56.3 |  |  |  | 56.3 | 54.8 | 56.3 | 31.1 | 29.5 | 40.1 | 49.6 | top |  |
| 23 | Blue Dragonscale Helm (252604) | 33.6 |  |  |  | 33.6 | 61.7 | 33.6 | 26.0 | 25.0 | 29.4 | 27.7 | top |  |
| 24 | Cap of the Scarlet Savant (12752) | 59.4 |  |  |  | 59.4 | 61.1 | 59.4 | 40.7 | 32.6 | 45.2 | 44.9 | top |  |
| 25 | Ghostshroud (11925) | 56.5 |  |  |  | 56.5 | 54.3 | 56.5 | 30.2 | 29.4 | 40.8 | 60.1 | top |  |
| 26 | Felhide Cap (18325) | 52.7 |  |  |  | 52.7 | 50.2 | 52.7 | 25.9 | 25.8 | 37.6 | 59.9 | top |  |
| 27 | Mercurial Circlet of Shadow Protection (10160, suffix 990572) | 59.4 |  |  |  | 59.4 | 58.0 | 59.4 | 25.8 | 24.3 | 35.8 | 38.3 | top |  |
| 27 | Mercurial Circlet of the Monkey (10160, suffix 635) | 55.1 |  |  |  | 55.1 | 52.9 | 55.1 | 29.5 | 28.7 | 40.0 | 56.5 | top |  |
| 28 | Magnificent Helmet of Shadow Protection (15670, suffix 990572) | 59.2 |  |  |  | 59.2 | 57.8 | 59.2 | 25.7 | 24.1 | 35.7 | 38.2 | top |  |
| 28 | Magnificent Helmet of the Monkey (15670, suffix 635) | 54.9 |  |  |  | 54.9 | 52.6 | 54.9 | 29.4 | 28.6 | 39.8 | 56.3 | top |  |
| 29 | Warstrike Helmet (14814) | 58.3 |  |  |  | 58.3 | 56.4 | 58.3 | 30.7 | 28.7 | 40.2 | 48.7 | top |  |
| 30 | Coif of Elements (16667) | 51.0 |  |  | 4.8 | 55.8 | 56.7 | 55.8 | 38.8 | 36.0 | 43.7 | 42.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Impenetrable Helmet of the Monkey (15664, suffix 632) | 52.4 |  |  |  | 52.4 | 50.3 | 52.4 | 28.1 | 27.3 | 38.1 | 53.6 | top |  |
| 36 | Supreme Crown of the Monkey (15439, suffix 638) | 49.9 |  |  |  | 49.9 | 47.4 | 49.9 | 26.2 | 25.4 | 35.9 | 54.1 | top |  |
| 38 | Helm of Latent Power (18807) | 52.4 |  |  |  | 52.4 | 54.3 | 52.4 | 36.3 | 31.8 | 40.9 | 39.1 | top |  |
| 70 | Dreadmist Mask (16698) | 40.2 |  |  | 4.8 | 45.0 | 45.6 | 45.0 | 31.2 | 28.4 | 34.6 | 34.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Wildheart Cowl (16720) | 33.5 |  |  | 6.3 | 39.7 | 40.5 | 39.7 | 29.0 | 26.7 | 31.5 | 30.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Crown (16686) | 34.5 |  |  | 4.8 | 39.4 | 39.9 | 39.4 | 29.1 | 26.5 | 32.1 | 31.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Crown (16693) | 34.7 |  |  | 4.8 | 39.5 | 39.9 | 39.5 | 27.5 | 24.8 | 30.3 | 29.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | The Postmaster's Band (13390) | 33.7 |  |  | 2.9 | 36.7 | 37.6 | 36.7 | 26.8 | 24.4 | 29.4 | 28.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 159 | Twilight Cultist Cowl (20408) | 3.4 |  |  |  | 3.4 | 3.4 | 3.4 | 2.0 | 2.0 | 2.6 | 2.3 | unvalued: set not in the sim |  |
| 160 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (54 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 25.6 |  |  |  | 25.6 | 59.0 | 25.6 | 10.0 | 7.9 | 16.4 | 25.0 | top |  |
| 2 | Talisman of Evasion (13177) | 22.4 |  |  |  | 22.4 | 23.1 | 22.4 | 7.3 | 9.6 | 21.3 | 52.3 | top, guide |  |
| 3 | Evil Eye Pendant (18381) | 25.3 |  |  |  | 25.3 | 24.1 | 25.3 | 10.8 | 10.2 | 20.9 | 47.8 | top, guide |  |
| 4 | Star of Mystaria (12103) | 13.0 |  |  |  | 13.0 | 47.0 | 13.0 | 7.5 | 6.3 | 8.6 | 8.5 | top |  |
| 5 | Everstaring Abomination Eye (284097) | 19.6 |  |  |  | 19.6 | 45.2 | 19.6 | 9.2 | 7.8 | 11.4 | 11.3 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 32.3 |  |  |  | 32.3 | 30.7 | 32.3 | 19.0 | 19.1 | 25.8 | 44.7 | top, current |  |
| 7 | Nacreous Shell Necklace (22403) | 17.1 |  |  |  | 17.1 | 43.6 | 17.1 | 11.2 | 10.0 | 12.7 | 12.8 | top |  |
| 8 | Beads of Ogre Might (22150) | 14.3 |  |  |  | 14.3 | 40.5 | 14.3 | 8.7 | 7.8 | 9.9 | 9.9 | top |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 31.3 |  |  |  | 31.3 | 30.7 | 31.3 | 10.8 | 7.9 | 21.0 | 38.2 | top |  |
| 10 | Verek's Collar (11755) | 23.2 |  |  |  | 23.2 | 24.2 | 23.2 | 9.1 | 10.7 | 19.6 | 37.6 | top, guide |  |
| 11 | Sentimental Locket (276740) | 11.0 |  |  |  | 11.0 | 37.3 | 11.0 | 4.6 | 4.7 | 6.6 | 8.6 | top |  |
| 12 | Prismatic Pendant of Eluding (12048, suffix 1772) | 10.8 |  |  |  | 10.8 | 11.5 | 10.8 | 4.2 | 7.9 | 13.2 | 34.9 | top |  |
| 12 | Prismatic Pendant of the Beast (12048, suffix 990309) | 25.0 |  |  |  | 25.0 | 24.0 | 25.0 | 13.4 | 12.5 | 17.4 | 24.4 | top |  |
| 12 | Prismatic Pendant of the Defender (12048, suffix 990423) | 28.9 |  |  |  | 28.9 | 28.4 | 28.9 | 13.1 | 11.0 | 19.0 | 25.9 | top |  |
| 13 | Scout's Medallion (19534) | 26.1 |  |  |  | 26.1 | 24.4 | 26.1 | 13.8 | 13.7 | 19.6 | 34.5 | top |  |
| 14 | Jungle Necklace of Eluding (12046, suffix 1769) | 10.1 |  |  |  | 10.1 | 10.8 | 10.1 | 3.8 | 7.4 | 12.5 | 33.2 | top |  |
| 14 | Jungle Necklace of the Beast (12046, suffix 990420) | 22.8 |  |  |  | 22.8 | 21.9 | 22.8 | 12.2 | 11.4 | 15.8 | 21.8 | top |  |
| 14 | Jungle Necklace of the Defender (12046, suffix 990424) | 27.3 |  |  |  | 27.3 | 26.9 | 27.3 | 12.4 | 10.3 | 18.1 | 25.0 | top |  |
| 15 | Pendant of Celerity (22340) | 7.2 |  |  |  | 7.2 | 32.8 | 7.2 | 4.4 | 5.1 | 7.0 | 17.0 | top |  |
| 16 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 9.3 |  |  |  | 9.3 | 10.2 | 9.3 | 3.3 | 6.9 | 11.8 | 31.5 | top |  |
| 17 | Swamp Pendant of Eluding (12045, suffix 1767) | 9.3 |  |  |  | 9.3 | 10.2 | 9.3 | 3.3 | 6.9 | 11.8 | 31.5 | top |  |
| 17 | Swamp Pendant of the Defender (12045, suffix 990244) | 25.4 |  |  |  | 25.4 | 25.0 | 25.4 | 11.3 | 9.4 | 16.8 | 23.7 | top |  |
| 18 | Artifact Seeker's Pendant (277202) | 30.1 |  |  |  | 30.1 | 29.0 | 30.1 | 16.6 | 15.6 | 21.3 | 29.3 | top |  |
| 19 | Arctic Pendant of Eluding (12044, suffix 1764) | 8.6 |  |  |  | 8.6 | 9.5 | 8.6 | 2.9 | 6.4 | 11.0 | 29.8 | top |  |
| 20 | Mark of Captivity (287024) | 29.3 |  |  |  | 29.3 | 28.8 | 29.3 | 13.1 | 10.7 | 19.5 | 28.1 | top |  |
| 21 | Anastari Heirloom (18728) | 25.6 |  |  |  | 25.6 | 29.2 | 25.6 | 13.5 | 11.2 | 16.9 | 16.6 | top |  |
| 22 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 7.9 |  |  |  | 7.9 | 8.9 | 7.9 | 2.4 | 5.9 | 10.3 | 28.1 | top |  |
| 22 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 25.4 |  |  |  | 25.4 | 25.0 | 25.4 | 11.3 | 9.4 | 16.8 | 23.7 | top |  |
| 23 | Vermilion Necklace of Eluding (12027, suffix 1760) | 7.9 |  |  |  | 7.9 | 8.9 | 7.9 | 2.4 | 5.9 | 10.3 | 28.1 | top |  |
| 23 | Vermilion Necklace of the Beast (12027, suffix 990420) | 22.8 |  |  |  | 22.8 | 21.9 | 22.8 | 12.2 | 11.4 | 15.8 | 21.8 | top |  |
| 23 | Vermilion Necklace of the Defender (12027, suffix 990424) | 27.3 |  |  |  | 27.3 | 26.9 | 27.3 | 12.4 | 10.3 | 18.1 | 25.0 | top |  |
| 24 | Obsidian Pendant of Eluding (12035, suffix 1760) | 7.9 |  |  |  | 7.9 | 8.9 | 7.9 | 2.4 | 5.9 | 10.3 | 28.1 | top |  |
| 24 | Obsidian Pendant of the Defender (12035, suffix 990244) | 25.4 |  |  |  | 25.4 | 25.0 | 25.4 | 11.3 | 9.4 | 16.8 | 23.7 | top |  |
| 25 | Granite Necklace of Eluding (12036, suffix 1760) | 7.9 |  |  |  | 7.9 | 8.9 | 7.9 | 2.4 | 5.9 | 10.3 | 28.1 | top |  |
| 25 | Granite Necklace of the Beast (12036, suffix 990420) | 22.8 |  |  |  | 22.8 | 21.9 | 22.8 | 12.2 | 11.4 | 15.8 | 21.8 | top |  |
| 25 | Granite Necklace of the Defender (12036, suffix 990424) | 27.3 |  |  |  | 27.3 | 26.9 | 27.3 | 12.4 | 10.3 | 18.1 | 25.0 | top |  |
| 26 | Scout's Medallion (19535) | 20.9 |  |  |  | 20.9 | 19.5 | 20.9 | 11.0 | 10.9 | 15.7 | 27.6 | top |  |
| 27 | Lady Maye's Pendant (14558) | 26.6 |  |  |  | 26.6 | 26.9 | 26.6 | 18.0 | 16.0 | 20.2 | 20.3 | top |  |
| 28 | Sunprism Pendant (20649) | 19.3 |  |  |  | 19.3 | 18.1 | 19.3 | 10.3 | 10.3 | 14.8 | 26.7 | top |  |
| 29 | Darkspear Warding Pendant (272072) | 26.6 |  |  |  | 26.6 | 25.9 | 26.6 | 14.2 | 12.2 | 17.2 | 17.3 | top |  |
| 32 | Marble Necklace of Eluding (12034, suffix 1757) | 7.2 |  |  |  | 7.2 | 8.2 | 7.2 | 2.0 | 5.4 | 9.6 | 26.4 | top |  |
| 33 | Woven Ivy Necklace (19159) | 23.8 |  |  |  | 23.8 | 22.7 | 23.8 | 13.2 | 12.6 | 17.4 | 26.4 | top |  |
| 34 | Abyssal War Beads (20695) | 25.9 |  |  |  | 25.9 | 25.3 | 25.9 | 13.7 | 12.1 | 16.5 | 16.5 | top |  |
| 35 | Orb of the Darkmoon (19426) | 24.9 |  |  |  | 24.9 | 25.6 | 24.9 | 15.9 | 14.7 | 18.0 | 17.8 | top |  |
| 36 | Frostwolf Legionnaire's Pendant (19095) | 25.6 |  |  |  | 25.6 | 25.0 | 25.6 | 13.4 | 11.8 | 16.2 | 16.2 | top |  |
| 37 | Conqueror's Medallion (12059) | 23.5 |  |  |  | 23.5 | 22.9 | 23.5 | 13.5 | 12.5 | 16.6 | 21.5 | top |  |
| 38 | Emberfury Talisman (12929) | 22.3 |  |  |  | 22.3 | 23.5 | 22.3 | 15.9 | 12.7 | 17.3 | 17.4 | top |  |
| 39 | Museum Keeper's Chain (281636) | 23.2 |  |  |  | 23.2 | 23.4 | 23.2 | 14.7 | 13.2 | 16.9 | 17.0 | top |  |
| 40 | Darkspear Warding Pendant (272073) | 23.2 |  |  |  | 23.2 | 22.5 | 23.2 | 12.5 | 10.7 | 15.0 | 15.1 | top |  |
| 43 | Barbed Thorn Necklace (18289) | 20.6 |  |  |  | 20.6 | 21.4 | 20.6 | 14.5 | 13.5 | 16.2 | 16.2 | top |  |
| 45 | Archlight Talisman (15856) | 20.5 |  |  |  | 20.5 | 20.9 | 20.5 | 13.7 | 12.4 | 15.5 | 15.5 | top |  |
| 46 | Beads of Ogre Mojo (22149) | 20.1 |  |  |  | 20.1 | 20.6 | 20.1 | 14.1 | 12.8 | 15.7 | 15.8 | top |  |
| 47 | Vision of Voodress (19608) | 20.6 |  |  |  | 20.6 | 20.6 | 20.6 | 12.7 | 11.1 | 14.3 | 14.2 | top |  |
| 68 | Lei of Lilies (1315) | 14.6 |  |  |  | 14.6 | 14.3 | 14.6 | 7.0 | 5.9 | 8.3 | 8.0 | unvalued: unmodelled use |  |

## shoulder (43 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 62.6 |  |  |  | 62.6 | 61.3 | 62.6 | 38.7 | 36.6 | 50.5 | 75.7 | top, guide |  |
| 2 | Pauldrons of The Five Thunders (227003) | 44.1 |  |  | 2.9 | 46.9 | 73.9 | 46.9 | 31.3 | 29.4 | 36.3 | 34.8 | top |  |
| 3 | Defiler's Chain Pauldrons (20158) | 65.2 |  |  | 5.8 | 71.0 | 68.9 | 71.0 | 43.7 | 42.2 | 55.2 | 73.5 | top, guide |  |
| 4 | Savage Gladiator Shoulders (277117) | 41.9 |  |  | 3.3 | 45.2 | 71.0 | 45.2 | 26.8 | 24.8 | 32.0 | 30.6 | top |  |
| 5 | Spaulders of The Five Thunders (227019) | 59.4 |  |  | 2.9 | 62.3 | 69.9 | 62.3 | 48.2 | 45.5 | 51.6 | 50.2 | top, current |  |
| 6 | Darkspear Pauldrons (272105) | 53.7 |  |  |  | 53.7 | 52.4 | 53.7 | 33.3 | 31.3 | 43.7 | 69.8 | top |  |
| 7 | Defiler's Mail Pauldrons (20203) | 62.2 |  |  | 5.8 | 68.0 | 66.0 | 68.0 | 43.1 | 40.7 | 52.1 | 60.3 | top |  |
| 8 | Defiler's Leather Shoulders (20194) | 57.4 |  |  | 5.8 | 63.2 | 61.6 | 63.2 | 38.9 | 38.0 | 48.9 | 65.4 | top |  |
| 9 | Truestrike Shoulders (12927) | 25.8 |  |  |  | 25.8 | 65.1 | 25.8 | 15.0 | 13.8 | 17.9 | 17.2 | top |  |
| 10 | Defiler's Lizardhide Shoulders (20175) | 57.6 |  |  | 5.2 | 62.8 | 61.7 | 62.8 | 39.9 | 38.1 | 48.5 | 59.1 | top |  |
| 11 | Spaulders of Containment (287022) | 55.5 |  |  |  | 55.5 | 62.2 | 55.5 | 39.6 | 37.0 | 43.1 | 41.9 | top |  |
| 12 | Stratholme Militia Shoulderguard (18742) | 46.3 |  |  |  | 46.3 | 44.4 | 46.3 | 26.9 | 27.0 | 36.8 | 57.2 | top |  |
| 13 | Pauldrons of Elements (16669) | 45.5 |  |  | 4.8 | 50.3 | 54.7 | 50.3 | 33.4 | 30.2 | 38.8 | 37.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Bone Golem Shoulders (18686) | 46.8 |  |  |  | 46.8 | 45.2 | 46.8 | 28.0 | 27.6 | 37.2 | 54.7 | top, guide |  |
| 15 | Beaststalker's Mantle (16679) | 50.6 |  |  | 4.0 | 54.7 | 53.2 | 54.7 | 32.1 | 30.5 | 40.3 | 49.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Defiler's Epaulets (20176) | 49.0 |  |  | 5.2 | 54.2 | 53.1 | 54.2 | 34.5 | 31.7 | 40.1 | 39.0 | top |  |
| 17 | Shadowcraft Spaulders (16708) | 36.5 |  |  | 4.0 | 40.5 | 43.7 | 40.5 | 24.3 | 24.7 | 32.9 | 54.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Crystalline Pauldrons (279904) | 53.5 |  |  |  | 53.5 | 54.0 | 53.5 | 31.9 | 28.6 | 38.1 | 36.6 | top |  |
| 19 | Naga Scale Spaulders (279829) | 33.3 |  |  |  | 33.3 | 53.7 | 33.3 | 17.2 | 15.6 | 21.7 | 20.4 | top |  |
| 20 | Hermit's Pauldron (275737) | 18.0 |  |  |  | 18.0 | 53.0 | 18.0 | 12.7 | 12.4 | 14.4 | 12.7 | top |  |
| 21 | Wyrmtongue Shoulders (13358) | 39.0 |  |  |  | 39.0 | 36.8 | 39.0 | 21.6 | 22.0 | 30.6 | 52.8 | top |  |
| 22 | Darkspear Shoulderguards (272958) | 51.5 |  |  |  | 51.5 | 52.2 | 51.5 | 34.2 | 31.6 | 39.8 | 38.2 | top |  |
| 23 | Death's Clutch (14503) | 36.7 |  |  |  | 36.7 | 51.7 | 36.7 | 22.9 | 21.8 | 28.6 | 37.9 | top |  |
| 24 | Golem Fitted Pauldrons (22212) | 51.1 |  |  |  | 51.1 | 49.4 | 51.1 | 28.1 | 26.8 | 37.0 | 48.6 | top |  |
| 25 | Golden Mantle of the Dawn (19058) | 49.8 |  |  |  | 49.8 | 48.3 | 49.8 | 27.8 | 26.2 | 35.5 | 45.8 | top |  |
| 26 | Spaulders of the Unseen (13116) | 35.1 |  |  |  | 35.1 | 33.2 | 35.1 | 20.4 | 20.8 | 28.6 | 49.8 | top |  |
| 27 | Demondash Spaulders (18320) | 48.5 |  |  |  | 48.5 | 47.1 | 48.5 | 27.7 | 26.9 | 36.2 | 48.7 | top |  |
| 28 | Masterwork Pauldrons of Agility (10274, suffix 363) | 28.9 |  |  |  | 28.9 | 27.5 | 28.9 | 17.5 | 18.8 | 25.2 | 44.7 | top |  |
| 28 | Masterwork Pauldrons of Shadow Protection (10274, suffix 990365) | 48.6 |  |  |  | 48.6 | 47.5 | 48.6 | 21.5 | 20.2 | 29.6 | 31.4 | top |  |
| 29 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 28.9 |  |  |  | 28.9 | 27.5 | 28.9 | 17.5 | 18.8 | 25.2 | 44.7 | top |  |
| 29 | Triumphant Shoulder Pads of Shadow Protection (15686, suffix 990365) | 48.6 |  |  |  | 48.6 | 47.5 | 48.6 | 21.5 | 20.2 | 29.6 | 31.4 | top |  |
| 31 | Darkspear Shoulders (272104) | 45.6 |  |  |  | 45.6 | 45.9 | 45.6 | 29.6 | 26.6 | 34.2 | 33.5 | top |  |
| 32 | Mercurial Pauldrons of Agility (10163, suffix 363) | 28.7 |  |  |  | 28.7 | 27.3 | 28.7 | 17.4 | 18.7 | 25.0 | 44.6 | top |  |
| 33 | Magnificent Shoulders of Agility (15677, suffix 363) | 28.5 |  |  |  | 28.5 | 27.1 | 28.5 | 17.3 | 18.5 | 24.9 | 44.4 | top |  |
| 37 | Mantle of The Five Thunders (227011) | 40.9 |  |  | 2.9 | 43.7 | 44.0 | 43.7 | 27.9 | 25.8 | 32.4 | 30.7 | top |  |
| 40 | Stormshroud Shoulders (15058) | 37.3 |  |  | 0.2 | 37.4 | 39.4 | 37.4 | 21.0 | 20.4 | 30.8 | 42.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Necropile Mantle (14633) | 36.6 |  |  | 3.0 | 39.6 | 39.5 | 39.6 | 24.4 | 22.0 | 28.0 | 27.6 | set partner |  |
| 51 | Dreadmist Mantle (16701) | 34.6 |  |  | 4.8 | 39.5 | 39.5 | 39.5 | 26.3 | 24.1 | 29.8 | 29.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Wildheart Spaulders (16718) | 29.7 |  |  | 6.3 | 36.0 | 36.3 | 36.0 | 25.8 | 23.9 | 28.6 | 27.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Defias Enforcer's Shoulderpads (276741) | 34.2 |  |  |  | 34.2 | 34.6 | 34.2 | 21.3 | 18.5 | 24.5 | 23.9 | unvalued: set not in the sim |  |
| 103 | Magister's Mantle (16689) | 23.9 |  |  | 4.8 | 28.7 | 29.2 | 28.7 | 22.0 | 20.3 | 24.1 | 23.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Devout Mantle (16695) | 18.6 |  |  | 4.8 | 23.4 | 24.0 | 23.4 | 18.7 | 17.2 | 19.9 | 19.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Twilight Cultist Mantle (20406) | 3.1 |  |  |  | 3.1 | 3.2 | 3.1 | 1.9 | 1.9 | 2.4 | 2.1 | unvalued: set not in the sim |  |

## back (45 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 31.4 |  |  |  | 31.4 | 31.0 | 31.4 | 15.0 | 18.4 | 28.0 | 57.4 | top, current |  |
| 2 | Stalwart Cloak (272415) | 28.2 |  |  |  | 28.2 | 53.7 | 28.2 | 14.0 | 12.5 | 17.8 | 17.2 | top |  |
| 3 | Howler's Furs (272414) | 18.9 |  |  |  | 18.9 | 45.2 | 18.9 | 11.5 | 10.5 | 13.3 | 13.0 | top |  |
| 4 | Pale Moon Cloak (18734) | 33.3 |  |  |  | 33.3 | 40.6 | 33.3 | 15.4 | 14.3 | 20.4 | 22.4 | top |  |
| 5 | Redoubt Cloak (18495) | 39.8 |  |  |  | 39.8 | 38.7 | 39.8 | 16.2 | 13.1 | 25.7 | 37.5 | top, guide |  |
| 6 | Arcanoweave Cloak (272411) | 11.6 |  |  |  | 11.6 | 38.9 | 11.6 | 10.3 | 9.9 | 11.0 | 10.8 | top |  |
| 7 | Chromatic Cloak (18509) | 37.3 |  |  |  | 37.3 | 37.7 | 37.3 | 19.5 | 16.3 | 24.5 | 27.0 | top |  |
| 8 | Cloak of the Tidemistress (276737) | 25.1 |  |  |  | 25.1 | 37.5 | 25.1 | 12.4 | 11.0 | 15.7 | 15.2 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 27.7 |  |  |  | 27.7 | 26.1 | 27.7 | 15.0 | 15.0 | 21.2 | 36.9 | top |  |
| 10 | Shroud of Arcane Mastery (22330) | 26.7 |  |  |  | 26.7 | 35.4 | 26.7 | 17.9 | 14.8 | 21.3 | 20.4 | top |  |
| 11 | Bloodmoon Cloak (12967) | 34.7 |  |  |  | 34.7 | 33.6 | 34.7 | 15.4 | 12.8 | 21.9 | 26.9 | top |  |
| 12 | Stoneskin Gargoyle Cape (13397) | 34.6 |  |  |  | 34.6 | 33.4 | 34.6 | 19.0 | 17.9 | 24.5 | 32.0 | top, guide |  |
| 13 | Blisterbane Wrap (12552) | 23.3 |  |  |  | 23.3 | 21.9 | 23.3 | 11.5 | 12.3 | 17.7 | 33.7 | top |  |
| 14 | The Emperor's New Cape (11930) | 32.5 |  |  |  | 32.5 | 31.0 | 32.5 | 16.3 | 15.1 | 21.8 | 29.6 | top, guide |  |
| 15 | Predator's Shroud (287044) | 31.8 |  |  |  | 31.8 | 30.6 | 31.8 | 17.0 | 16.1 | 22.4 | 31.1 | top |  |
| 16 | Juno's Shadow (17061) | 30.7 |  |  |  | 30.7 | 30.0 | 30.7 | 12.3 | 11.6 | 17.8 | 20.9 | top |  |
| 17 | Cape of the Black Baron (13340) | 16.3 |  |  |  | 16.3 | 15.6 | 16.3 | 11.2 | 12.0 | 15.4 | 30.1 | top |  |
| 18 | Master's Cloak of the Defender (10249, suffix 990424) | 29.5 |  |  |  | 29.5 | 29.1 | 29.5 | 13.6 | 11.6 | 19.7 | 26.4 | top |  |
| 18 | Master's Cloak of the Monkey (10249, suffix 611) | 24.6 |  |  |  | 24.6 | 23.3 | 24.6 | 12.8 | 12.4 | 17.7 | 27.4 | top |  |
| 19 | Adventurer's Cape of Agility (10258, suffix 267) | 12.9 |  |  |  | 12.9 | 11.9 | 12.9 | 7.9 | 8.9 | 12.2 | 26.9 | top |  |
| 19 | Adventurer's Cape of the Beast (10258, suffix 990420) | 24.9 |  |  |  | 24.9 | 24.0 | 24.9 | 13.5 | 12.6 | 17.5 | 23.2 | top |  |
| 19 | Adventurer's Cape of the Defender (10258, suffix 990424) | 29.5 |  |  |  | 29.5 | 29.1 | 29.5 | 13.6 | 11.6 | 19.7 | 26.4 | top |  |
| 20 | Masterwork Cape of the Defender (10267, suffix 990424) | 29.5 |  |  |  | 29.5 | 29.1 | 29.5 | 13.6 | 11.6 | 19.7 | 26.4 | top |  |
| 20 | Masterwork Cape of the Monkey (10267, suffix 611) | 24.6 |  |  |  | 24.6 | 23.3 | 24.6 | 12.8 | 12.4 | 17.7 | 27.4 | top |  |
| 21 | Supreme Cape of the Defender (15437, suffix 990424) | 29.5 |  |  |  | 29.5 | 29.1 | 29.5 | 13.6 | 11.6 | 19.7 | 26.4 | top |  |
| 21 | Supreme Cape of the Monkey (15437, suffix 611) | 24.6 |  |  |  | 24.6 | 23.3 | 24.6 | 12.8 | 12.4 | 17.7 | 27.4 | top |  |
| 22 | Cloak of Flames (3475) | 2.7 |  |  |  | 2.7 | 29.0 | 2.7 | 1.6 | 1.6 | 2.1 | 1.8 | top |  |
| 23 | Deathguard's Cloak (20068) | 28.2 |  |  |  | 28.2 | 27.8 | 28.2 | 16.9 | 15.9 | 20.6 | 25.3 | top |  |
| 24 | Armswake Cloak (13203) | 27.6 |  |  |  | 27.6 | 27.0 | 27.6 | 14.5 | 12.8 | 17.7 | 17.5 | top |  |
| 25 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 27.5 |  |  |  | 27.5 | 27.1 | 27.5 | 12.5 | 10.6 | 18.4 | 25.1 | top |  |
| 26 | Mighty Cloak of Agility (10148, suffix 267) | 12.9 |  |  |  | 12.9 | 11.8 | 12.9 | 7.9 | 8.8 | 12.1 | 26.8 | top |  |
| 27 | Mercurial Cloak of Agility (10159, suffix 267) | 12.9 |  |  |  | 12.9 | 11.8 | 12.9 | 7.9 | 8.8 | 12.1 | 26.8 | top |  |
| 27 | Mercurial Cloak of the Defender (10159, suffix 990244) | 27.5 |  |  |  | 27.5 | 27.1 | 27.5 | 12.5 | 10.6 | 18.4 | 25.1 | top |  |
| 28 | Eternal Cloak of the Defender (14331, suffix 990244) | 27.5 |  |  |  | 27.5 | 27.1 | 27.5 | 12.5 | 10.6 | 18.4 | 25.1 | top |  |
| 29 | Triumphant Cloak of Agility (15681, suffix 267) | 12.9 |  |  |  | 12.9 | 11.8 | 12.9 | 7.9 | 8.8 | 12.1 | 26.8 | top |  |
| 33 | Phantasmal Cloak (18689) | 27.0 |  |  |  | 27.0 | 26.8 | 27.0 | 15.7 | 14.3 | 18.7 | 18.1 | top |  |
| 35 | Blackveil Cape (11626) | 14.0 |  |  |  | 14.0 | 13.3 | 14.0 | 9.5 | 10.3 | 13.3 | 26.9 | top |  |
| 36 | Nightfall Drape (12465) | 26.9 |  |  |  | 26.9 | 26.5 | 26.9 | 14.5 | 13.0 | 17.6 | 17.4 | top |  |
| 37 | Regal Direhorn Drape (280045) | 26.5 |  |  |  | 26.5 | 26.8 | 26.5 | 16.5 | 15.2 | 19.0 | 18.8 | top |  |
| 38 | Dark Phantom Cape (13122) | 12.7 |  |  |  | 12.7 | 11.8 | 12.7 | 7.9 | 8.8 | 11.9 | 26.5 | top |  |
| 39 | Deep River Cloak (15789) | 20.6 |  |  |  | 20.6 | 19.4 | 20.6 | 11.0 | 11.0 | 15.5 | 26.3 | top |  |
| 40 | Horseman's Unyielding Shroud (284100) | 26.2 |  |  |  | 26.2 | 26.0 | 26.2 | 14.8 | 13.3 | 17.5 | 17.3 | top |  |
| 51 | Frostwolf Advisor's Cloak (19085) | 24.5 |  |  |  | 24.5 | 24.6 | 24.5 | 14.4 | 13.2 | 17.0 | 16.8 | top |  |
| 53 | Hide of the Wild (18510) | 23.9 |  |  |  | 23.9 | 24.4 | 23.9 | 16.0 | 14.7 | 18.2 | 18.0 | top |  |
| 68 | Shroud of the Exile (15421) | 21.2 |  |  |  | 21.2 | 21.7 | 21.2 | 14.4 | 13.1 | 16.1 | 15.8 | top |  |

## chest (49 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Furbolg Rib Protector (280084) | 55.7 |  |  |  | 55.7 | 92.9 | 55.7 | 30.5 | 30.1 | 41.5 | 59.6 | top, guide |  |
| 2 | Breastplate of Bloodthirst (12757) | 67.4 |  |  |  | 67.4 | 91.1 | 67.4 | 39.2 | 38.6 | 52.1 | 79.9 | top |  |
| 3 | Robes of Dark Summons (280057) | 34.0 |  |  |  | 34.0 | 81.6 | 34.0 | 20.4 | 18.9 | 24.1 | 23.7 | top |  |
| 4 | Onyxia Scale Breastplate (15141) | 81.0 |  |  |  | 81.0 | 81.6 | 81.0 | 53.3 | 49.1 | 64.2 | 76.0 | top, current |  |
| 5 | Vest of The Five Thunders (227004) | 64.1 |  |  | 2.9 | 66.9 | 79.2 | 66.9 | 47.4 | 42.6 | 54.7 | 51.8 | top |  |
| 6 | Savage Gladiator Chain (11726) | 74.7 |  |  | 3.3 | 78.0 | 78.6 | 78.0 | 51.9 | 46.9 | 61.8 | 73.8 | top, guide |  |
| 7 | Cutthroat Chestguard (276739) | 52.8 |  |  |  | 52.8 | 78.5 | 52.8 | 29.6 | 27.2 | 36.1 | 34.4 | top |  |
| 8 | Chain of The Five Thunders (227024) | 73.4 |  |  | 2.9 | 76.2 | 78.5 | 76.2 | 53.8 | 48.4 | 60.6 | 58.6 | top |  |
| 9 | Dawn Armor (252483) | 44.7 |  |  |  | 44.7 | 69.7 | 44.7 | 30.5 | 30.4 | 41.6 | 77.3 | top |  |
| 10 | Beaststalker's Tunic (16674) | 66.9 |  |  | 4.0 | 71.0 | 69.3 | 71.0 | 44.2 | 42.9 | 55.7 | 74.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Ogre Forged Hauberk (18530) | 67.6 |  |  |  | 67.6 | 67.2 | 67.6 | 43.7 | 40.5 | 54.4 | 72.3 | top, guide |  |
| 12 | Alanna's Embrace (13314) | 58.7 |  |  |  | 58.7 | 70.6 | 58.7 | 40.2 | 35.2 | 46.6 | 45.4 | top |  |
| 13 | Shadowcraft Tunic (16721) | 47.7 |  |  | 4.0 | 51.7 | 70.4 | 51.7 | 30.5 | 30.6 | 40.7 | 65.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Royal Decorated Armor (11820) | 70.0 |  |  |  | 70.0 | 68.0 | 70.0 | 38.1 | 35.9 | 49.1 | 59.3 | top |  |
| 15 | Songbird Blouse (13378) | 68.9 |  |  |  | 68.9 | 67.2 | 68.9 | 34.4 | 31.0 | 48.8 | 69.9 | top |  |
| 16 | Vest of Elements (16666) | 58.9 |  |  | 4.8 | 63.7 | 69.3 | 63.7 | 44.6 | 41.4 | 51.4 | 49.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Scales of the Devourer (282027) | 68.5 |  |  |  | 68.5 | 68.0 | 68.5 | 42.0 | 40.6 | 52.4 | 64.4 | top |  |
| 18 | Tunic of The Five Thunders (227016) | 63.2 |  |  | 2.9 | 66.1 | 67.8 | 66.1 | 44.9 | 39.8 | 50.9 | 48.6 | top |  |
| 19 | Masterwork Breastplate of Shadow Protection (10266, suffix 990562) | 66.1 |  |  |  | 66.1 | 64.7 | 66.1 | 29.2 | 27.6 | 40.4 | 42.7 | top |  |
| 19 | Masterwork Breastplate of the Beast (10266, suffix 990594) | 62.5 |  |  |  | 62.5 | 60.9 | 62.5 | 34.6 | 33.0 | 44.7 | 54.8 | top |  |
| 19 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 61.5 |  |  |  | 61.5 | 59.2 | 61.5 | 33.2 | 32.3 | 44.8 | 61.8 | top |  |
| 20 | Triumphant Chestpiece of Shadow Protection (15680, suffix 990562) | 66.1 |  |  |  | 66.1 | 64.7 | 66.1 | 29.2 | 27.6 | 40.4 | 42.7 | top |  |
| 20 | Triumphant Chestpiece of the Beast (15680, suffix 990594) | 62.5 |  |  |  | 62.5 | 60.9 | 62.5 | 34.6 | 33.0 | 44.7 | 54.8 | top |  |
| 20 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 61.5 |  |  |  | 61.5 | 59.2 | 61.5 | 33.2 | 32.3 | 44.8 | 61.8 | top |  |
| 21 | Mercurial Breastplate of Shadow Protection (10157, suffix 990562) | 65.8 |  |  |  | 65.8 | 64.4 | 65.8 | 29.1 | 27.4 | 40.2 | 42.5 | top |  |
| 21 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 61.3 |  |  |  | 61.3 | 58.9 | 61.3 | 33.0 | 32.1 | 44.6 | 61.6 | top |  |
| 22 | Hyena Hide Jerkin (18478) | 53.5 |  |  |  | 53.5 | 51.5 | 53.5 | 25.0 | 23.0 | 38.9 | 65.0 | top |  |
| 23 | Spiderchitin Wrap (280016) | 52.2 |  | 11.0 |  | 63.2 | 62.4 | 63.2 | 40.0 | 37.2 | 46.0 | 45.1 | top |  |
| 24 | Magnificent Breastplate of Agility (15669, suffix 370) | 38.2 |  |  |  | 38.2 | 36.4 | 38.2 | 23.2 | 24.9 | 33.4 | 59.4 | top |  |
| 24 | Magnificent Breastplate of Shadow Protection (15669, suffix 990572) | 62.8 |  |  |  | 62.8 | 61.4 | 62.8 | 27.8 | 26.3 | 38.4 | 40.6 | top |  |
| 25 | Impenetrable Breastplate of Agility (15660, suffix 370) | 38.0 |  |  |  | 38.0 | 36.1 | 38.0 | 23.0 | 24.7 | 33.2 | 59.2 | top |  |
| 25 | Impenetrable Breastplate of Shadow Protection (15660, suffix 990572) | 62.5 |  |  |  | 62.5 | 61.2 | 62.5 | 27.7 | 26.1 | 38.2 | 40.4 | top |  |
| 26 | Ghansurok Hide Tunic (275708) | 45.6 |  |  |  | 45.6 | 43.2 | 45.6 | 25.3 | 26.1 | 36.1 | 60.9 | top |  |
| 27 | Breastplate of the Chosen (13090) | 60.9 |  |  |  | 60.9 | 60.2 | 60.9 | 38.0 | 36.3 | 47.0 | 58.8 | top |  |
| 28 | Bloodmail Hauberk (14611) | 56.5 |  |  | 4.1 | 60.6 | 60.8 | 60.6 | 35.8 | 36.3 | 48.7 | 59.4 | top |  |
| 29 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 58.4 |  |  |  | 58.4 | 56.7 | 58.4 | 33.1 | 32.2 | 43.4 | 58.6 | top |  |
| 33 | Dreadmist Robe (16700) | 46.8 |  |  | 4.8 | 51.6 | 57.9 | 51.6 | 33.8 | 29.4 | 38.9 | 37.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Defias Enforcer's Chest (287020) | 45.8 |  |  |  | 45.8 | 44.1 | 45.8 | 27.5 | 27.5 | 36.6 | 57.7 | unvalued: set not in the sim |  |
| 40 | Timbermaw Tunic (252484) | 42.0 |  |  |  | 42.0 | 43.3 | 42.0 | 33.6 | 31.8 | 39.5 | 56.4 | top |  |
| 71 | Necropile Robe (14626) | 48.0 |  |  | 3.0 | 51.0 | 51.0 | 51.0 | 31.2 | 28.2 | 36.0 | 35.4 | set partner |  |
| 80 | Tombstone Breastplate (13944) | 47.4 |  |  |  | 47.4 | 49.8 | 47.4 | 34.4 | 28.1 | 37.8 | 36.9 | top |  |
| 102 | Dragonscale Breastplate (8367) | 45.4 |  |  |  | 45.4 | 44.6 | 45.4 | 20.7 | 19.9 | 29.2 | 30.5 | unvalued: unmodelled use |  |
| 107 | Wildheart Vest (16706) | 37.6 |  |  | 6.3 | 43.8 | 44.1 | 43.8 | 29.8 | 27.2 | 33.2 | 32.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | The Postmaster's Tunic (13388) | 38.5 |  |  | 2.9 | 41.5 | 42.2 | 41.5 | 28.8 | 26.3 | 32.1 | 31.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 122 | Stormshroud Armor (15056) | 28.8 |  |  | 0.2 | 29.0 | 32.9 | 29.0 | 21.8 | 19.9 | 29.4 | 41.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 129 | Devout Robe (16690) | 35.7 |  |  | 4.8 | 40.5 | 40.9 | 40.5 | 28.1 | 25.4 | 31.1 | 30.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 33.3 |  |  | 4.8 | 38.1 | 38.9 | 38.1 | 28.6 | 26.2 | 31.2 | 30.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Cadaverous Armor (14637) | 35.7 |  |  | 1.5 | 37.2 | 38.4 | 37.2 | 23.6 | 23.6 | 29.9 | 35.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 213 | Twilight Cultist Robe (20407) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 2.5 | 2.5 | 3.2 | 2.8 | unvalued: set not in the sim |  |

## wrist (46 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmist Armguards (12966) | 32.4 |  |  |  | 32.4 | 58.0 | 32.4 | 15.1 | 13.8 | 19.9 | 21.0 | top |  |
| 2 | Time-Forgotten Bindings (287041) | 28.0 |  |  |  | 28.0 | 53.7 | 28.0 | 14.2 | 12.8 | 17.9 | 17.0 | top |  |
| 3 | Slashclaw Bracers (13211) | 23.8 |  |  |  | 23.8 | 49.4 | 23.8 | 13.1 | 12.7 | 17.2 | 23.2 | top, guide |  |
| 4 | Forest Stalker's Bracers (19587) | 34.3 |  |  |  | 34.3 | 32.9 | 34.3 | 20.7 | 20.9 | 27.9 | 46.3 | top, current |  |
| 5 | Bindings of The Five Thunders (227001) | 32.5 |  |  | 2.9 | 35.3 | 42.4 | 35.3 | 25.2 | 22.6 | 29.2 | 27.8 | top |  |
| 6 | Beaststalker's Bindings (16681) | 31.1 |  |  | 4.0 | 35.1 | 33.6 | 35.1 | 21.2 | 21.2 | 27.9 | 42.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Magistrate's Cuffs (18726) | 41.3 |  |  |  | 41.3 | 40.3 | 41.3 | 17.1 | 14.0 | 26.8 | 38.5 | top |  |
| 8 | Forest Stalker's Bracers (19589) | 30.0 |  |  |  | 30.0 | 28.8 | 30.0 | 18.1 | 18.3 | 24.4 | 41.0 | top |  |
| 9 | Shadowcraft Bracers (16710) | 25.4 |  |  | 4.0 | 29.4 | 27.9 | 29.4 | 18.0 | 18.2 | 23.8 | 38.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Bands of The Five Thunders (227017) | 34.1 |  |  | 2.9 | 37.0 | 37.4 | 37.0 | 25.1 | 23.4 | 28.6 | 27.8 | top |  |
| 11 | Malefic Bracers (18700) | 36.8 |  |  |  | 36.8 | 35.4 | 36.8 | 17.5 | 15.8 | 24.5 | 33.6 | top |  |
| 12 | Bindings of Elements (16671) | 23.2 |  |  | 4.8 | 28.0 | 36.2 | 28.0 | 19.3 | 18.0 | 21.6 | 20.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Demon Howl Wristguards (18394) | 36.1 |  |  |  | 36.1 | 35.3 | 36.1 | 18.8 | 16.9 | 23.4 | 22.6 | top |  |
| 14 | Rubicund Armguards (11679) | 36.0 |  |  |  | 36.0 | 34.7 | 36.0 | 19.2 | 18.1 | 25.2 | 32.5 | top, guide |  |
| 15 | Tearfall Bracers of Stamina (13409, suffix 287) | 35.4 |  |  |  | 35.4 | 34.2 | 35.4 | 14.4 | 13.1 | 20.1 | 22.4 | top |  |
| 16 | Seascale Bracers (276736) | 27.5 |  |  |  | 27.5 | 34.4 | 27.5 | 18.1 | 16.1 | 21.7 | 20.5 | top |  |
| 17 | Yeti Hide Bracers (19113) | 33.7 |  |  |  | 33.7 | 32.5 | 33.7 | 18.4 | 17.4 | 23.8 | 31.4 | top |  |
| 18 | Darkwater Bracers of Agility (10800, suffix 267) | 21.1 |  |  |  | 21.1 | 19.9 | 21.1 | 10.4 | 11.6 | 16.6 | 32.7 | top |  |
| 18 | Darkwater Bracers of Stamina (10800, suffix 287) | 33.2 |  |  |  | 33.2 | 32.1 | 33.2 | 14.4 | 13.0 | 19.5 | 20.7 | top |  |
| 19 | Deepfury Bracers (13120) | 22.0 |  |  |  | 22.0 | 20.9 | 22.0 | 13.1 | 13.6 | 18.4 | 32.9 | top |  |
| 20 | Marksman Bands (18296) | 28.8 |  |  |  | 28.8 | 27.5 | 28.8 | 15.7 | 15.6 | 21.7 | 32.8 | top |  |
| 21 | Masterwork Bracers of Shadow Protection (10265, suffix 990414) | 32.8 |  |  |  | 32.8 | 32.0 | 32.8 | 14.2 | 13.3 | 19.7 | 21.1 | top |  |
| 21 | Masterwork Bracers of the Monkey (10265, suffix 611) | 30.3 |  |  |  | 30.3 | 29.1 | 30.3 | 16.2 | 15.8 | 22.0 | 31.2 | top |  |
| 22 | Blackmaw Bindings (287030) | 22.0 |  |  |  | 22.0 | 21.8 | 22.0 | 14.8 | 15.6 | 19.7 | 32.7 | top |  |
| 23 | Triumphant Bracers of Shadow Protection (15679, suffix 990414) | 32.6 |  |  |  | 32.6 | 31.9 | 32.6 | 14.1 | 13.3 | 19.6 | 21.1 | top |  |
| 23 | Triumphant Bracers of the Monkey (15679, suffix 611) | 30.2 |  |  |  | 30.2 | 29.0 | 30.2 | 16.2 | 15.7 | 21.9 | 31.1 | top |  |
| 24 | Mercurial Bracers of Agility (10156, suffix 267) | 18.5 |  |  |  | 18.5 | 17.5 | 18.5 | 11.2 | 12.1 | 16.4 | 30.5 | top |  |
| 24 | Mercurial Bracers of Shadow Protection (10156, suffix 990414) | 32.5 |  |  |  | 32.5 | 31.7 | 32.5 | 14.0 | 13.2 | 19.5 | 21.0 | top |  |
| 25 | Shamanic Wristguards (280069) | 32.5 |  |  |  | 32.5 | 31.2 | 32.5 | 17.9 | 16.0 | 22.0 | 21.1 | top |  |
| 26 | Satyrhide Armbands (270125) | 21.5 |  |  |  | 21.5 | 20.7 | 21.5 | 14.2 | 14.7 | 19.3 | 32.4 | top |  |
| 27 | Wristguards of Renown (22204) | 29.5 |  |  |  | 29.5 | 28.5 | 29.5 | 17.1 | 16.5 | 22.2 | 31.7 | top |  |
| 28 | Bracers of the Eclipse (18375) | 28.7 |  |  |  | 28.7 | 27.9 | 28.7 | 17.0 | 16.5 | 21.9 | 31.4 | top |  |
| 29 | Pyremail Wristguards of Stamina (11765, suffix 287) | 30.9 |  |  |  | 30.9 | 30.1 | 30.9 | 15.5 | 13.8 | 19.6 | 18.9 | top |  |
| 29 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 30.5 |  |  |  | 30.5 | 29.3 | 30.5 | 16.3 | 15.9 | 22.1 | 31.4 | top |  |
| 30 | Windtalker's Wristguards (19582) | 30.4 |  |  |  | 30.4 | 31.0 | 30.4 | 20.3 | 18.7 | 23.0 | 21.9 | top |  |
| 31 | Magnificent Bracers of Agility (15668, suffix 267) | 18.3 |  |  |  | 18.3 | 17.3 | 18.3 | 11.1 | 12.0 | 16.2 | 30.4 | top |  |
| 31 | Magnificent Bracers of Stamina (15668, suffix 287) | 30.3 |  |  |  | 30.3 | 29.5 | 30.3 | 15.1 | 13.5 | 19.2 | 18.4 | top |  |
| 32 | Brazecore Armguards (13179) | 30.2 |  |  |  | 30.2 | 29.3 | 30.2 | 18.0 | 16.4 | 21.6 | 20.6 | top |  |
| 34 | Lordly Armguards (13135) | 30.2 |  |  |  | 30.2 | 29.8 | 30.2 | 18.7 | 17.7 | 23.1 | 29.1 | top |  |
| 36 | Bracers of The Five Thunders (227009) | 26.5 |  |  | 2.9 | 29.3 | 29.6 | 29.3 | 19.4 | 17.9 | 22.1 | 21.0 | top |  |
| 37 | Necropile Cuffs (14629) | 26.6 |  |  | 3.0 | 29.6 | 29.5 | 29.6 | 18.9 | 17.0 | 21.5 | 21.3 | top |  |
| 48 | Dreadmist Bracers (16703) | 23.0 |  |  | 4.8 | 27.8 | 27.8 | 27.8 | 18.8 | 17.2 | 21.0 | 20.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Magister's Bindings (16683) | 18.3 |  |  | 4.8 | 23.2 | 27.7 | 23.2 | 17.8 | 15.7 | 19.6 | 19.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Dryad's Wrist Bindings (19595) | 25.7 |  |  |  | 25.7 | 26.8 | 25.7 | 18.1 | 16.8 | 20.1 | 19.8 | top |  |
| 93 | Devout Bracers (16697) | 16.7 |  |  | 4.8 | 21.5 | 21.7 | 21.5 | 15.2 | 14.0 | 16.6 | 16.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Bracers (16714) | 12.3 |  |  | 6.3 | 18.6 | 19.2 | 18.6 | 16.8 | 16.0 | 17.6 | 17.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 1738 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 29.4 | 33.7 |  |  | 63.1 | 90.1 | 63.1 | 52.4 | 51.6 | 55.9 | 54.7 | top, current | yes |
| 2 | Voone's Vice Grips (13963) | 41.4 |  |  |  | 41.4 | 79.3 | 41.4 | 21.8 | 20.7 | 29.0 | 36.7 | top, guide |  |
| 3 | Skyfury Gauntlets (20133) | 45.0 |  |  |  | 45.0 | 72.7 | 45.0 | 29.8 | 26.0 | 34.3 | 32.9 | top |  |
| 4 | Gauntlets of The Five Thunders (227006) | 39.9 |  |  | 2.9 | 42.7 | 69.5 | 42.7 | 28.0 | 25.9 | 32.2 | 30.9 | top |  |
| 5 | Raider Gloves (272099) | 52.7 |  |  |  | 52.7 | 50.3 | 52.7 | 30.5 | 30.4 | 41.4 | 67.6 | top |  |
| 6 | Quickdraw Gloves (18377) | 49.2 |  |  |  | 49.2 | 49.0 | 49.2 | 24.1 | 23.0 | 38.6 | 64.4 | top |  |
| 7 | Darkspinner Claws (13532) | 40.6 |  |  |  | 40.6 | 63.5 | 40.6 | 17.8 | 17.3 | 25.1 | 26.6 | top |  |
| 8 | Grimm's Packing Gloves (276395) | 33.3 |  |  |  | 33.3 | 58.4 | 33.3 | 15.9 | 13.8 | 20.2 | 19.9 | top |  |
| 9 | Plaguebat Fur Gloves (18744) | 54.2 |  |  |  | 54.2 | 52.2 | 54.2 | 23.8 | 22.5 | 36.6 | 58.1 | top |  |
| 10 | Raider Gloves (272100) | 44.1 |  |  |  | 44.1 | 42.2 | 44.1 | 25.7 | 25.8 | 34.9 | 57.2 | top |  |
| 11 | Raider Handguards (272101) | 56.4 |  |  |  | 56.4 | 56.9 | 56.4 | 35.8 | 33.0 | 42.2 | 40.4 | top |  |
| 12 | Dreadmist Wraps (16705) | 25.4 |  |  | 4.8 | 30.3 | 56.2 | 30.3 | 18.9 | 17.0 | 21.4 | 20.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Compound Gloves (287018) | 29.6 |  |  |  | 29.6 | 55.6 | 29.6 | 16.2 | 14.7 | 19.7 | 19.4 | top |  |
| 14 | Gauntlets of Deftness (22410) | 47.7 |  |  |  | 47.7 | 45.9 | 47.7 | 27.6 | 27.4 | 37.3 | 55.6 | top, guide |  |
| 15 | Desertstalkers's Gauntlets (20713) | 50.7 |  |  |  | 50.7 | 48.9 | 50.7 | 28.8 | 27.7 | 38.0 | 52.7 | top |  |
| 16 | Gauntlets of Elements (16672) | 23.3 |  |  | 4.8 | 28.1 | 52.5 | 28.1 | 20.5 | 19.4 | 22.7 | 21.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Fists of The Five Thunders (227022) | 45.4 |  |  | 2.9 | 48.2 | 50.0 | 48.2 | 35.3 | 31.1 | 39.1 | 38.0 | top |  |
| 18 | Albinofur Grips (280026) | 48.7 |  | 1.0 |  | 49.7 | 47.8 | 49.7 | 26.6 | 25.4 | 35.2 | 45.9 | top |  |
| 19 | Scalegut Clenchers (275616) | 48.8 |  |  |  | 48.8 | 47.0 | 48.8 | 25.5 | 24.2 | 34.0 | 43.7 | top, guide |  |
| 20 | Savage Gladiator Grips (11730) | 45.5 |  |  | 3.3 | 48.8 | 47.7 | 48.8 | 30.1 | 28.5 | 37.1 | 45.0 | top |  |
| 21 | Bloodmail Gauntlets (14615) | 42.7 |  |  | 4.1 | 46.8 | 48.1 | 46.8 | 33.9 | 29.7 | 37.6 | 36.5 | top |  |
| 22 | Gauntlets of Accuracy (18349) | 22.5 |  |  |  | 22.5 | 48.1 | 22.5 | 13.9 | 14.7 | 19.2 | 32.7 | top |  |
| 23 | Beaststalker's Gloves (16676) | 40.5 |  |  | 4.0 | 44.5 | 43.4 | 44.5 | 28.0 | 27.2 | 35.1 | 47.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Raider Handguards (272102) | 46.1 |  |  |  | 46.1 | 46.5 | 46.1 | 29.3 | 27.1 | 34.6 | 33.0 | top |  |
| 25 | Masterwork Gauntlets of Agility (10268, suffix 363) | 26.6 |  |  |  | 26.6 | 25.2 | 26.6 | 16.1 | 17.4 | 23.4 | 43.2 | top |  |
| 25 | Masterwork Gauntlets of Shadow Protection (10268, suffix 990365) | 46.2 |  |  |  | 46.2 | 45.1 | 46.2 | 20.1 | 18.9 | 27.9 | 29.8 | top |  |
| 26 | Triumphant Gauntlets of Agility (15682, suffix 363) | 26.6 |  |  |  | 26.6 | 25.2 | 26.6 | 16.1 | 17.4 | 23.4 | 43.2 | top |  |
| 26 | Triumphant Gauntlets of Shadow Protection (15682, suffix 990365) | 46.2 |  |  |  | 46.2 | 45.1 | 46.2 | 20.1 | 18.9 | 27.9 | 29.8 | top |  |
| 27 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 44.2 |  |  |  | 44.2 | 42.4 | 44.2 | 23.6 | 22.8 | 31.9 | 44.7 | top |  |
| 27 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 43.4 |  |  |  | 43.4 | 41.6 | 43.4 | 23.3 | 22.7 | 31.7 | 45.5 | top |  |
| 28 | Gordok's Gauntlets (18367) | 43.0 |  |  |  | 43.0 | 44.6 | 43.0 | 30.0 | 25.9 | 33.9 | 32.7 | top |  |
| 29 | Edgemaster's Handguards (14551) | 27.5 |  | 9.4 |  | 36.9 | 44.2 | 36.9 | 33.8 | 32.9 | 34.2 | 33.1 | top |  |
| 30 | Mercurial Gauntlets of Shadow Protection (10161, suffix 990386) | 43.4 |  |  |  | 43.4 | 42.4 | 43.4 | 18.9 | 17.8 | 26.2 | 28.0 | top |  |
| 30 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 41.0 |  |  |  | 41.0 | 39.3 | 41.0 | 22.1 | 21.5 | 30.0 | 42.8 | top |  |
| 31 | Magnificent Gauntlets of Agility (15672, suffix 362) | 25.3 |  |  |  | 25.3 | 24.0 | 25.3 | 15.4 | 16.6 | 22.4 | 41.1 | top |  |
| 32 | Shadowcraft Gloves (16712) | 33.6 |  |  | 4.0 | 37.6 | 36.6 | 37.6 | 23.8 | 23.4 | 29.8 | 42.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Timbermaw Brawlers (19049) | 36.7 |  |  |  | 36.7 | 35.9 | 36.7 | 23.4 | 23.0 | 29.6 | 42.9 | top |  |
| 35 | Panic Hands (260211) | 39.0 |  |  |  | 39.0 | 37.8 | 39.0 | 22.8 | 22.0 | 29.4 | 41.9 | top |  |
| 36 | Wastewalker's Gauntlets (20712) | 41.7 |  |  |  | 41.7 | 41.2 | 41.7 | 26.1 | 24.9 | 32.2 | 40.8 | top |  |
| 37 | Stonerender Gauntlets (17007) | 40.9 |  |  |  | 40.9 | 41.6 | 40.9 | 27.4 | 25.5 | 31.4 | 30.3 | top |  |
| 38 | Handguards of Savagery (22343) | 41.5 |  |  |  | 41.5 | 41.6 | 41.5 | 25.9 | 23.7 | 30.3 | 29.1 | top |  |
| 39 | Stormshroud Gloves (21278) | 13.8 |  |  | 0.2 | 13.9 | 41.5 | 13.9 | 11.7 | 9.3 | 12.5 | 11.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 47 | Dracorian Gauntlets (13344) | 38.8 |  |  |  | 38.8 | 39.7 | 38.8 | 25.5 | 23.8 | 29.5 | 28.1 | top |  |
| 48 | Gordok's Gloves (18368) | 39.1 |  |  |  | 39.1 | 39.3 | 39.1 | 26.2 | 22.7 | 31.2 | 39.7 | top |  |
| 63 | Grasp of The Five Thunders (227014) | 33.8 |  |  | 2.9 | 36.6 | 37.1 | 36.6 | 24.0 | 22.2 | 27.4 | 25.9 | set partner |  |
| 105 | Cadaverous Gloves (14640) | 27.7 |  |  | 1.5 | 29.2 | 29.5 | 29.2 | 19.1 | 17.9 | 21.8 | 21.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 115 | Magister's Gloves (16684) | 22.4 |  |  | 4.8 | 27.2 | 27.6 | 27.2 | 19.8 | 18.1 | 21.4 | 20.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Gloves (16692) | 20.0 |  |  | 4.8 | 24.8 | 25.1 | 24.8 | 17.6 | 16.1 | 19.0 | 18.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Wildheart Gloves (16717) | 9.7 |  |  | 6.3 | 16.0 | 16.9 | 16.0 | 14.3 | 13.7 | 14.5 | 13.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 1591 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of The Five Thunders (227018) | 38.9 |  |  | 2.9 | 41.8 | 68.5 | 41.8 | 28.0 | 26.1 | 32.1 | 31.0 | top, current |  |
| 2 | Blackmaw Chain Belt (280067) | 45.8 |  |  |  | 45.8 | 45.3 | 45.8 | 22.9 | 25.7 | 37.9 | 66.5 | top, guide |  |
| 3 | Veilpiercer Girdle (280070) | 49.1 |  |  |  | 49.1 | 47.8 | 49.1 | 21.2 | 18.3 | 34.2 | 57.0 | top |  |
| 4 | Vosh'gajin's Strand (13962) | 38.8 |  |  |  | 38.8 | 41.0 | 38.8 | 19.1 | 17.8 | 32.8 | 55.4 | top |  |
| 5 | Ban'thok Sash (11662) | 25.9 |  |  |  | 25.9 | 52.4 | 25.9 | 16.5 | 15.0 | 19.1 | 18.9 | top |  |
| 6 | Clutch of Andros (13956) | 25.0 |  |  |  | 25.0 | 51.0 | 25.0 | 15.5 | 13.5 | 18.0 | 17.9 | top |  |
| 7 | Marksman's Girdle (22232) | 26.4 |  |  |  | 26.4 | 50.8 | 26.4 | 15.9 | 17.1 | 23.2 | 42.9 | top |  |
| 8 | Bloodmail Belt (14614) | 43.8 |  |  | 4.1 | 47.8 | 47.0 | 47.8 | 31.2 | 30.1 | 38.2 | 49.1 | top |  |
| 9 | Belt of the Trickster (22325) | 34.9 |  |  |  | 34.9 | 32.8 | 34.9 | 19.3 | 19.7 | 27.6 | 48.9 | top |  |
| 10 | Cord of The Five Thunders (227008) | 44.2 |  |  | 2.9 | 47.0 | 48.6 | 47.0 | 34.0 | 29.8 | 37.9 | 36.8 | top |  |
| 11 | Defiler's Mail Girdle (20195) | 40.7 |  |  | 5.8 | 46.5 | 47.6 | 46.5 | 33.8 | 29.4 | 37.5 | 36.5 | top |  |
| 12 | Warpwood Binding (18393) | 44.2 |  |  |  | 44.2 | 44.2 | 44.2 | 28.9 | 26.0 | 35.6 | 47.5 | top, guide |  |
| 13 | Sash of the Grand Hunt (22207) | 45.2 |  |  |  | 45.2 | 43.5 | 45.2 | 25.2 | 24.4 | 33.6 | 47.5 | top |  |
| 14 | Nagmara's Whipping Belt (11866) | 47.4 |  |  |  | 47.4 | 46.7 | 47.4 | 20.9 | 17.3 | 32.3 | 47.3 | top |  |
| 15 | Dinosaur Hide Belt (287040) | 46.8 |  |  |  | 46.8 | 45.0 | 46.8 | 24.5 | 23.3 | 32.8 | 43.7 | top |  |
| 16 | Scalegut Belt (275617) | 46.8 |  |  |  | 46.8 | 44.9 | 46.8 | 24.7 | 23.9 | 33.4 | 46.3 | top, guide |  |
| 17 | Defiler's Chain Girdle (20150) | 39.5 |  |  | 5.8 | 45.3 | 46.6 | 45.3 | 33.0 | 29.2 | 36.3 | 35.2 | top |  |
| 18 | Broodwatcher's Belt (275620) | 44.6 |  |  |  | 44.6 | 43.7 | 44.6 | 23.1 | 21.0 | 29.0 | 28.0 | top |  |
| 19 | Stormseeker's Girdle (272399) | 43.7 |  |  |  | 43.7 | 44.4 | 43.7 | 29.4 | 27.0 | 33.8 | 32.8 | top |  |
| 20 | Sash of The Five Thunders (227010) | 40.5 |  |  | 2.9 | 43.3 | 44.2 | 43.3 | 29.2 | 25.9 | 32.9 | 31.6 | top |  |
| 21 | Windseeker's Belt (272410) | 42.7 |  |  |  | 42.7 | 43.9 | 42.7 | 29.1 | 27.5 | 33.2 | 32.1 | top |  |
| 22 | Frostbite Girdle (14502) | 40.0 |  |  |  | 40.0 | 38.2 | 40.0 | 21.5 | 20.9 | 29.1 | 43.5 | top |  |
| 23 | Foresight Girdle of Shadow Protection (13387, suffix 990386) | 43.3 |  |  |  | 43.3 | 42.3 | 43.3 | 18.9 | 17.7 | 26.2 | 27.9 | top |  |
| 23 | Foresight Girdle of the Monkey (13387, suffix 621) | 40.9 |  |  |  | 40.9 | 39.2 | 40.9 | 22.0 | 21.5 | 29.9 | 42.7 | top |  |
| 24 | Frostwolf Mail Belt (19088) | 42.3 |  |  |  | 42.3 | 41.0 | 42.3 | 24.6 | 23.5 | 31.9 | 42.8 | top, guide |  |
| 25 | Serpentine Sash (13118) | 39.5 |  |  |  | 39.5 | 38.0 | 39.5 | 22.3 | 21.6 | 29.3 | 42.8 | top |  |
| 26 | Shadowcraft Belt (16713) | 33.0 |  |  | 4.0 | 37.0 | 36.0 | 37.0 | 23.5 | 23.1 | 29.3 | 42.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Masterwork Girdle of Shadow Protection (10269, suffix 990386) | 42.5 |  |  |  | 42.5 | 41.5 | 42.5 | 18.4 | 17.3 | 25.5 | 27.4 | top |  |
| 27 | Masterwork Girdle of the Monkey (10269, suffix 621) | 40.1 |  |  |  | 40.1 | 38.4 | 40.1 | 21.5 | 21.0 | 29.3 | 42.2 | top |  |
| 28 | Might of the Timbermaw (19044) | 35.9 |  |  |  | 35.9 | 35.1 | 35.9 | 22.9 | 22.6 | 29.0 | 42.4 | top |  |
| 29 | Mercurial Girdle of Shadow Protection (10154, suffix 990386) | 42.3 |  |  |  | 42.3 | 41.3 | 42.3 | 18.3 | 17.2 | 25.4 | 27.3 | top |  |
| 29 | Mercurial Girdle of the Monkey (10154, suffix 621) | 39.9 |  |  |  | 39.9 | 38.2 | 39.9 | 21.4 | 20.9 | 29.1 | 42.1 | top |  |
| 30 | Hivethrasher's Girdle (275614) | 42.3 |  |  |  | 42.3 | 40.6 | 42.3 | 21.1 | 19.5 | 27.9 | 34.4 | top |  |
| 31 | Triumphant Girdle of Agility (15683, suffix 362) | 24.3 |  |  |  | 24.3 | 22.9 | 24.3 | 14.8 | 16.0 | 21.5 | 40.4 | top |  |
| 33 | Belt of the Archmage (18405) | 39.7 |  |  |  | 39.7 | 41.7 | 39.7 | 30.0 | 25.7 | 32.6 | 32.4 | top |  |
| 34 | Defiler's Cloth Girdle (20163) | 34.3 |  |  | 5.2 | 39.5 | 41.3 | 39.5 | 30.4 | 26.9 | 33.1 | 32.3 | top |  |
| 35 | Cord of Elements (16673) | 31.4 |  |  | 4.8 | 36.2 | 41.3 | 36.2 | 27.5 | 25.0 | 30.6 | 29.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defiler's Lizardhide Girdle (20171) | 33.5 |  |  | 5.2 | 38.7 | 39.9 | 38.7 | 29.5 | 25.4 | 32.2 | 31.4 | top |  |
| 38 | Defiler's Leather Girdle (20190) | 32.2 |  |  | 5.8 | 38.0 | 39.6 | 38.0 | 29.2 | 25.8 | 31.6 | 30.7 | top |  |
| 39 | Ketharas' Linked Belt (275741) | 38.7 |  |  |  | 38.7 | 39.5 | 38.7 | 25.7 | 23.9 | 29.8 | 28.8 | top |  |
| 45 | Beaststalker's Belt (16680) | 32.4 |  |  | 4.0 | 36.4 | 36.1 | 36.4 | 25.0 | 24.3 | 30.0 | 38.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Verek's Leash (22242) | 37.3 |  |  |  | 37.3 | 37.4 | 37.3 | 24.6 | 23.6 | 29.8 | 35.7 | top |  |
| 70 | Dreadmist Belt (16702) | 27.4 |  |  | 4.8 | 32.2 | 34.8 | 32.2 | 23.2 | 21.0 | 25.6 | 25.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Cadaverous Belt (14636) | 31.7 |  |  | 1.5 | 33.2 | 33.9 | 33.2 | 19.5 | 19.5 | 25.7 | 31.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 84 | Wildheart Belt (16716) | 26.2 |  |  | 6.3 | 32.5 | 32.7 | 32.5 | 23.2 | 21.4 | 25.6 | 25.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Belt (16685) | 23.5 |  |  | 4.8 | 28.3 | 31.0 | 28.3 | 22.1 | 20.1 | 24.3 | 23.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Devout Belt (16696) | 17.2 |  |  | 4.8 | 22.1 | 22.6 | 22.1 | 17.8 | 16.3 | 18.8 | 18.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (48 of 1975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 75.7 |  |  |  | 75.7 | 100.1 | 75.7 | 46.0 | 44.1 | 61.0 | 93.8 | top, current |  |
| 2 | Legguards of the Chromatic Defier (12903) | 75.0 |  |  |  | 75.0 | 72.4 | 75.0 | 42.8 | 42.8 | 58.3 | 88.4 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 81.9 |  |  |  | 81.9 | 79.6 | 81.9 | 47.2 | 43.7 | 61.5 | 88.1 | top |  |
| 4 | Warstrife Leggings (11821) | 67.8 |  |  |  | 67.8 | 67.5 | 67.8 | 30.5 | 30.1 | 50.6 | 81.6 | top |  |
| 5 | Kilt of The Five Thunders (227005) | 51.0 |  |  | 2.9 | 53.9 | 81.1 | 53.9 | 35.8 | 33.4 | 41.2 | 39.3 | top |  |
| 6 | Outrider's Mail Leggings (22676) | 74.8 |  |  |  | 74.8 | 74.3 | 74.8 | 48.2 | 42.0 | 55.8 | 53.7 | top |  |
| 7 | Outrider's Lizardhide Pants (22741) | 74.5 |  |  |  | 74.5 | 74.5 | 74.5 | 48.2 | 45.0 | 57.2 | 65.6 | top |  |
| 8 | Leggings of Freedom and Sorrow (270115) | 63.0 |  |  |  | 63.0 | 60.7 | 63.0 | 29.1 | 26.4 | 45.0 | 73.9 | top |  |
| 9 | Leggings of Destruction (18524) | 72.4 |  |  |  | 72.4 | 71.8 | 72.4 | 44.3 | 39.9 | 54.8 | 67.0 | top, guide |  |
| 10 | Beaststalker's Pants (16678) | 50.3 |  |  | 4.0 | 54.3 | 52.9 | 54.3 | 35.7 | 35.9 | 45.9 | 69.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Cured Staghide Leggings (276339) | 55.5 |  |  |  | 55.5 | 53.6 | 55.5 | 24.9 | 22.4 | 40.1 | 68.8 | top |  |
| 12 | Plaguehound Leggings (18736) | 43.6 |  |  |  | 43.6 | 67.3 | 43.6 | 24.6 | 25.6 | 35.5 | 64.5 | top |  |
| 13 | Silvermoon Leggings (18378) | 61.3 |  |  |  | 61.3 | 66.1 | 61.3 | 39.7 | 36.6 | 47.6 | 51.4 | top |  |
| 14 | Savage Gladiator Leggings (11728) | 62.1 |  |  | 3.3 | 65.4 | 63.5 | 65.4 | 38.6 | 37.5 | 49.4 | 65.7 | top |  |
| 15 | Bloodmail Legguards (14612) | 60.8 |  |  | 4.1 | 64.8 | 63.9 | 64.8 | 41.6 | 39.6 | 50.6 | 60.9 | top |  |
| 16 | Legplates of The Five Thunders (227020) | 61.3 |  |  | 2.9 | 64.2 | 64.8 | 64.2 | 42.7 | 39.7 | 49.2 | 47.5 | top |  |
| 17 | Shadowcraft Pants (16709) | 47.0 |  |  | 4.0 | 51.0 | 48.7 | 51.0 | 29.9 | 29.9 | 39.8 | 63.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Masterwork Legplates of Shadow Protection (10273, suffix 990562) | 63.5 |  |  |  | 63.5 | 62.0 | 63.5 | 27.7 | 26.1 | 38.4 | 41.0 | top |  |
| 18 | Masterwork Legplates of the Monkey (10273, suffix 638) | 58.9 |  |  |  | 58.9 | 56.6 | 58.9 | 31.6 | 30.8 | 42.8 | 60.1 | top |  |
| 19 | Outrider's Silk Leggings (22747) | 62.7 |  |  |  | 62.7 | 63.5 | 62.7 | 39.6 | 36.1 | 45.7 | 44.7 | top |  |
| 20 | Mercurial Legguards of Agility (10162, suffix 370) | 36.2 |  |  |  | 36.2 | 34.4 | 36.2 | 22.0 | 23.7 | 31.9 | 58.1 | top |  |
| 20 | Mercurial Legguards of Shadow Protection (10162, suffix 990562) | 63.3 |  |  |  | 63.3 | 61.8 | 63.3 | 27.6 | 25.9 | 38.2 | 40.8 | top |  |
| 20 | Mercurial Legguards of the Monkey (10162, suffix 635) | 56.5 |  |  |  | 56.5 | 54.2 | 56.5 | 30.4 | 29.5 | 41.0 | 57.4 | top |  |
| 21 | Triumphant Legplates of Agility (15685, suffix 370) | 36.2 |  |  |  | 36.2 | 34.4 | 36.2 | 22.0 | 23.7 | 31.9 | 58.1 | top |  |
| 21 | Triumphant Legplates of Shadow Protection (15685, suffix 990562) | 63.3 |  |  |  | 63.3 | 61.8 | 63.3 | 27.6 | 25.9 | 38.2 | 40.8 | top |  |
| 22 | Spearfisher's Waders (287031) | 39.3 |  |  |  | 39.3 | 39.6 | 39.3 | 24.3 | 27.0 | 37.1 | 63.0 | top |  |
| 23 | Tristam Legguards (12964) | 57.1 |  |  |  | 57.1 | 58.9 | 57.1 | 29.5 | 32.0 | 45.5 | 62.9 | top, guide |  |
| 24 | High Priestess's Kilt (286640) | 52.1 |  |  |  | 52.1 | 62.5 | 52.1 | 32.0 | 26.9 | 38.5 | 37.4 | top |  |
| 25 | Magnificent Leggings of Agility (15676, suffix 370) | 35.7 |  |  |  | 35.7 | 33.9 | 35.7 | 21.7 | 23.4 | 31.5 | 57.8 | top |  |
| 25 | Magnificent Leggings of Shadow Protection (15676, suffix 990572) | 60.3 |  |  |  | 60.3 | 58.9 | 60.3 | 26.3 | 24.8 | 36.5 | 38.9 | top |  |
| 26 | Crypt Stalker Leggings (13531) | 60.1 |  |  |  | 60.1 | 58.8 | 60.1 | 23.0 | 21.1 | 37.1 | 50.4 | top |  |
| 27 | Blademaster Leggings (12963) | 28.3 |  |  |  | 28.3 | 59.1 | 28.3 | 17.2 | 20.8 | 31.4 | 56.1 | top |  |
| 28 | Magister's Leggings (16687) | 29.8 |  |  | 4.8 | 34.7 | 58.7 | 34.7 | 23.7 | 21.5 | 26.0 | 25.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Maelstrom Leggings (14522) | 58.0 |  |  |  | 58.0 | 57.9 | 58.0 | 34.7 | 31.4 | 41.2 | 39.4 | top |  |
| 30 | Impenetrable Legguards of Shadow Protection (15665, suffix 990531) | 57.6 |  |  |  | 57.6 | 56.3 | 57.6 | 25.2 | 23.8 | 34.9 | 37.2 | top |  |
| 33 | Legplates of the Chromatic Defier (12945) | 56.4 |  |  |  | 56.4 | 57.1 | 56.4 | 33.9 | 31.5 | 40.7 | 39.6 | top |  |
| 45 | Leggings of The Five Thunders (227012) | 50.3 |  |  | 2.9 | 53.2 | 53.6 | 53.2 | 33.9 | 31.2 | 39.2 | 37.2 | top |  |
| 50 | Pristine Scorpid Leggings (252606) | 47.1 |  |  |  | 47.1 | 51.3 | 47.1 | 39.5 | 36.6 | 42.7 | 40.9 | top |  |
| 52 | Kilt of Elements (16668) | 40.6 |  |  | 4.8 | 45.4 | 51.2 | 45.4 | 33.4 | 30.9 | 37.5 | 35.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Necropile Leggings (14632) | 45.5 |  |  | 3.0 | 48.4 | 48.2 | 48.4 | 29.7 | 26.5 | 34.2 | 33.6 | set partner |  |
| 64 | Wildheart Kilt (16719) | 41.2 |  |  | 6.3 | 47.5 | 48.1 | 47.5 | 33.2 | 30.7 | 36.8 | 35.8 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Cadaverous Leggings (14638) | 45.5 |  |  | 1.5 | 47.0 | 47.6 | 47.0 | 27.3 | 26.6 | 35.0 | 40.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 71 | Defias Enforcer's Legguards (276746) | 21.9 |  |  |  | 21.9 | 46.9 | 21.9 | 13.4 | 14.6 | 19.8 | 39.0 | unvalued: set not in the sim |  |
| 95 | Ironfeather Leggings (252486) | 38.0 |  |  |  | 38.0 | 41.8 | 38.0 | 33.8 | 30.5 | 35.8 | 35.0 | top |  |
| 99 | Dreadmist Leggings (16699) | 36.0 |  |  | 4.8 | 40.8 | 41.3 | 40.8 | 27.3 | 24.9 | 30.3 | 29.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Stormshroud Pants (15057) | 27.5 |  |  | 0.2 | 27.6 | 31.6 | 27.6 | 20.9 | 19.1 | 28.4 | 40.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | The Postmaster's Trousers (13389) | 34.3 |  |  | 2.9 | 37.2 | 37.9 | 37.2 | 25.9 | 23.5 | 28.6 | 28.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Devout Skirt (16694) | 30.1 |  |  | 4.8 | 35.0 | 35.5 | 35.0 | 24.1 | 21.9 | 26.3 | 25.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 41.2 |  |  | 4.1 | 45.2 | 70.9 | 45.2 | 29.5 | 28.2 | 35.7 | 42.3 | top, current |  |
| 2 | Ash Covered Boots (18716) | 46.1 |  |  |  | 46.1 | 45.7 | 46.1 | 20.8 | 22.7 | 37.0 | 67.2 | top |  |
| 3 | Greaves of Withering Despair (22240) | 35.0 |  |  |  | 35.0 | 61.6 | 35.0 | 21.8 | 20.2 | 25.9 | 24.8 | top |  |
| 4 | Defiler's Chain Greaves (20154) | 52.1 |  |  | 5.8 | 57.9 | 56.1 | 57.9 | 35.0 | 33.8 | 44.2 | 57.8 | top, guide |  |
| 5 | Defiler's Mail Greaves (20199) | 52.1 |  |  | 5.8 | 57.9 | 56.1 | 57.9 | 35.0 | 33.8 | 44.2 | 57.8 | top |  |
| 6 | Drudge Boots (21532) | 56.5 |  |  |  | 56.5 | 54.7 | 56.5 | 31.8 | 31.1 | 41.9 | 57.9 | top |  |
| 7 | Beaststalker's Boots (16675) | 43.0 |  |  | 4.0 | 47.1 | 45.2 | 47.1 | 28.6 | 28.8 | 37.9 | 57.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Shadowy Mail Greaves (18694) | 55.8 |  |  |  | 55.8 | 54.8 | 55.8 | 26.9 | 24.9 | 35.2 | 36.0 | top |  |
| 9 | Boots of Ferocity (22472) | 49.1 |  |  |  | 49.1 | 48.1 | 49.1 | 24.8 | 22.4 | 35.9 | 54.5 | top |  |
| 10 | Kayser's Boots of Precision (22231) | 28.3 |  |  |  | 28.3 | 54.5 | 28.3 | 17.7 | 15.7 | 20.6 | 20.3 | top |  |
| 11 | Windreaver Greaves (13967) | 29.3 |  |  |  | 29.3 | 54.4 | 29.3 | 18.3 | 19.3 | 25.7 | 44.3 | top |  |
| 12 | Timmy's Galoshes (13402) | 46.8 |  |  |  | 46.8 | 45.1 | 46.8 | 27.3 | 26.7 | 36.3 | 52.9 | top, guide |  |
| 13 | Savage Gladiator Greaves (11731) | 46.3 |  |  | 3.3 | 49.6 | 48.2 | 49.6 | 29.9 | 29.3 | 38.3 | 51.9 | top, guide |  |
| 14 | Shadowcraft Boots (16711) | 35.1 |  |  | 4.0 | 39.2 | 45.1 | 39.2 | 23.5 | 23.8 | 31.7 | 51.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Mongoose Boots (18506) | 36.8 |  |  |  | 36.8 | 34.7 | 36.8 | 20.5 | 21.0 | 29.2 | 51.5 | top |  |
| 16 | Octoclaw Chain Boots (280017) | 51.4 |  |  |  | 51.4 | 50.0 | 51.4 | 29.5 | 27.8 | 37.8 | 47.5 | top |  |
| 17 | Treads of The Five Thunders (227023) | 48.3 |  |  | 2.9 | 51.1 | 50.8 | 51.1 | 34.0 | 31.7 | 39.2 | 37.7 | top |  |
| 18 | Defiler's Leather Boots (20186) | 45.3 |  |  | 5.8 | 51.1 | 49.6 | 51.1 | 30.9 | 29.8 | 38.5 | 49.5 | top |  |
| 19 | Swiftdart Battleboots (13284) | 45.6 |  |  |  | 45.6 | 44.0 | 45.6 | 26.6 | 26.0 | 35.3 | 51.0 | top, guide |  |
| 20 | Defiler's Lizardhide Boots (20167) | 45.4 |  |  | 5.2 | 50.6 | 49.5 | 50.6 | 31.3 | 29.6 | 38.0 | 45.1 | top |  |
| 21 | Slippers of The Five Thunders (227007) | 46.3 |  |  | 2.9 | 49.2 | 50.2 | 49.2 | 33.5 | 31.2 | 38.1 | 36.5 | top |  |
| 22 | Potent Treads (279906) | 49.4 |  |  |  | 49.4 | 49.0 | 49.4 | 25.0 | 21.3 | 35.0 | 46.5 | top |  |
| 23 | Dunestalker's Boots (20715) | 38.5 |  |  |  | 38.5 | 37.0 | 38.5 | 22.6 | 22.6 | 30.5 | 48.7 | top |  |
| 24 | Swiftwalker Boots (12553) | 35.3 |  |  |  | 35.3 | 33.5 | 35.3 | 20.5 | 20.9 | 28.4 | 48.7 | top |  |
| 25 | Heavy Timbermaw Boots (19048) | 48.4 |  |  |  | 48.4 | 47.6 | 48.4 | 26.0 | 23.6 | 32.1 | 30.8 | top |  |
| 26 | Wind Dancer Boots (13260) | 25.7 |  |  |  | 25.7 | 26.6 | 25.7 | 13.5 | 17.2 | 24.7 | 47.8 | top |  |
| 27 | Odious Greaves (18379) | 47.7 |  |  |  | 47.7 | 47.3 | 47.7 | 27.6 | 25.0 | 33.2 | 31.9 | top |  |
| 28 | Fleetfoot Greaves (11627) | 36.9 |  |  |  | 36.9 | 35.4 | 36.9 | 21.9 | 22.1 | 30.0 | 47.7 | top |  |
| 29 | Masterwork Boots of Shadow Protection (10270, suffix 990365) | 47.4 |  |  |  | 47.4 | 46.3 | 47.4 | 20.8 | 19.5 | 28.7 | 30.6 | top |  |
| 30 | Triumphant Sabatons of Shadow Protection (15678, suffix 990365) | 47.4 |  |  |  | 47.4 | 46.3 | 47.4 | 20.8 | 19.5 | 28.7 | 30.6 | top |  |
| 31 | Dawn Treaders (19052) | 46.8 |  |  |  | 46.8 | 45.0 | 46.8 | 25.8 | 24.7 | 33.8 | 47.2 | top |  |
| 32 | Boots of the Shrieker (13398) | 42.4 |  |  |  | 42.4 | 47.0 | 42.4 | 24.3 | 22.2 | 30.3 | 31.6 | top |  |
| 33 | Defiler's Cloth Boots (20159) | 40.7 |  |  | 5.2 | 45.9 | 45.8 | 45.9 | 29.1 | 27.0 | 33.8 | 33.0 | top |  |
| 35 | Hivethrasher's Boots (275615) | 35.3 |  |  |  | 35.3 | 33.5 | 35.3 | 19.3 | 19.6 | 27.3 | 45.5 | top |  |
| 39 | Bloodshot Greaves (10846) | 44.2 |  |  |  | 44.2 | 43.4 | 44.2 | 26.2 | 24.3 | 32.5 | 37.3 | top |  |
| 41 | Cadaverous Walkers (14641) | 42.7 |  |  | 1.5 | 44.2 | 43.4 | 44.2 | 24.5 | 22.2 | 29.6 | 28.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 51 | Greaves of The Five Thunders (227015) | 38.2 |  |  | 2.9 | 41.0 | 41.0 | 41.0 | 26.5 | 24.4 | 30.4 | 28.5 | top |  |
| 63 | Dreadmist Sandals (16704) | 34.7 |  |  | 4.8 | 39.6 | 39.4 | 39.6 | 24.6 | 22.4 | 28.1 | 27.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Necropile Boots (14631) | 34.5 |  |  | 3.0 | 37.4 | 37.6 | 37.4 | 23.9 | 21.8 | 27.2 | 26.8 | set partner |  |
| 78 | The Postmaster's Treads (13391) | 33.4 |  |  | 2.9 | 36.4 | 36.4 | 36.4 | 23.5 | 21.3 | 26.7 | 26.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 93 | Defias Enforcer's Prowlers (287021) | 34.3 |  |  |  | 34.3 | 33.9 | 34.3 | 19.1 | 17.2 | 22.9 | 22.4 | unvalued: set not in the sim |  |
| 98 | Boots of Elements (16670) | 24.2 |  |  | 4.8 | 29.0 | 29.6 | 29.0 | 21.7 | 22.0 | 25.6 | 32.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Boots (16715) | 25.7 |  |  | 6.3 | 32.0 | 32.1 | 32.0 | 21.8 | 20.1 | 24.1 | 23.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Magister's Boots (16682) | 21.9 |  |  | 4.8 | 26.7 | 27.4 | 26.7 | 20.0 | 18.4 | 21.5 | 21.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Stormcloth Boots (10039) | 26.6 |  |  |  | 26.6 | 27.4 | 26.6 | 17.1 | 16.1 | 19.7 | 19.5 | unvalued: set not in the sim |  |
| 133 | Devout Sandals (16691) | 21.4 |  |  | 4.8 | 26.3 | 26.5 | 26.3 | 18.1 | 16.5 | 19.8 | 19.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (54 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 25.2 |  |  |  | 25.2 | 52.4 | 25.2 | 17.3 | 13.7 | 18.9 | 19.0 | top, current |  |
| 2 | Cutthroat's Signet (272408) | 22.3 |  |  |  | 22.3 | 47.1 | 22.3 | 11.9 | 12.0 | 17.1 | 31.0 | top, current |  |
| 3 | Drakeclaw Band of Eluding (10795, suffix 1769) | 18.3 |  |  |  | 18.3 | 19.0 | 18.3 | 6.1 | 8.9 | 18.4 | 45.9 | top |  |
| 3 | Drakeclaw Band of Stamina (10795, suffix 287) | 31.1 |  |  |  | 31.1 | 30.1 | 31.1 | 13.0 | 10.6 | 19.4 | 26.3 | top |  |
| 3 | Drakeclaw Band of the Monkey (10795, suffix 610) | 30.0 |  |  |  | 30.0 | 28.7 | 30.0 | 13.4 | 12.1 | 21.2 | 37.1 | top |  |
| 4 | Venomvessel Ring (280015) | 16.4 |  |  |  | 16.4 | 44.8 | 16.4 | 7.8 | 6.6 | 9.5 | 9.3 | top |  |
| 5 | Rune Band of Wizardry (22339) | 15.9 |  |  |  | 15.9 | 42.4 | 15.9 | 9.9 | 9.0 | 11.7 | 11.7 | top |  |
| 6 | Ring of Awareness (272409) | 36.5 |  |  |  | 36.5 | 36.0 | 36.5 | 15.2 | 12.0 | 25.0 | 40.5 | top |  |
| 7 | Blackstone Ring (17713) | 12.1 |  |  |  | 12.1 | 38.4 | 12.1 | 7.4 | 6.6 | 8.4 | 8.4 | top |  |
| 8 | Don Rodrigo's Band (21563) | 23.7 |  |  |  | 23.7 | 36.1 | 23.7 | 19.5 | 14.6 | 21.7 | 20.9 | top |  |
| 9 | Channeler's Ring (272406) | 8.7 |  |  |  | 8.7 | 35.7 | 8.7 | 8.3 | 7.7 | 8.6 | 8.7 | top |  |
| 10 | Band of the Steadfast Hero (22331) | 35.1 |  |  |  | 35.1 | 34.5 | 35.1 | 15.1 | 12.2 | 23.5 | 35.6 | top |  |
| 11 | Prismatic Band of Eluding (12017, suffix 1773) | 10.8 |  |  |  | 10.8 | 11.5 | 10.8 | 4.2 | 7.9 | 13.2 | 34.9 | top |  |
| 11 | Prismatic Band of the Beast (12017, suffix 990309) | 25.0 |  |  |  | 25.0 | 24.0 | 25.0 | 13.4 | 12.5 | 17.4 | 24.4 | top |  |
| 11 | Prismatic Band of the Defender (12017, suffix 990423) | 28.9 |  |  |  | 28.9 | 28.4 | 28.9 | 13.1 | 11.0 | 19.0 | 25.9 | top |  |
| 12 | Myrmidon's Signet (2246) | 34.7 |  |  |  | 34.7 | 33.5 | 34.7 | 19.0 | 17.5 | 24.0 | 31.0 | top, guide |  |
| 13 | Innervating Band (18701) | 24.6 |  |  |  | 24.6 | 22.9 | 24.6 | 13.0 | 13.1 | 18.7 | 33.6 | top |  |
| 14 | Ezra's Seal of Authenticity (276396) | 29.6 |  |  |  | 29.6 | 29.8 | 29.6 | 13.5 | 13.1 | 21.7 | 33.3 | top |  |
| 15 | Jungle Ring of Eluding (12016, suffix 1770) | 10.1 |  |  |  | 10.1 | 10.8 | 10.1 | 3.8 | 7.4 | 12.5 | 33.2 | top |  |
| 15 | Jungle Ring of the Defender (12016, suffix 990424) | 27.3 |  |  |  | 27.3 | 26.9 | 27.3 | 12.4 | 10.3 | 18.1 | 25.0 | top |  |
| 16 | Tarnished Elven Ring (18500) | 7.5 |  |  |  | 7.5 | 33.1 | 7.5 | 4.7 | 5.1 | 7.6 | 17.6 | top |  |
| 17 | Dark Iron Ring of Eluding (11945, suffix 1766) | 9.3 |  |  |  | 9.3 | 10.2 | 9.3 | 3.3 | 6.9 | 11.8 | 31.5 | top |  |
| 18 | Arctic Ring of Eluding (12014, suffix 1766) | 9.3 |  |  |  | 9.3 | 10.2 | 9.3 | 3.3 | 6.9 | 11.8 | 31.5 | top |  |
| 19 | Swamp Ring of Eluding (12015, suffix 1768) | 9.3 |  |  |  | 9.3 | 10.2 | 9.3 | 3.3 | 6.9 | 11.8 | 31.5 | top |  |
| 20 | Ring of Demonic Potency (18315) | 29.7 |  |  |  | 29.7 | 29.0 | 29.7 | 11.2 | 8.6 | 19.3 | 31.4 | top |  |
| 21 | Band of Flesh (13373) | 30.8 |  |  |  | 30.8 | 29.8 | 30.8 | 16.1 | 14.5 | 20.2 | 23.0 | top |  |
| 22 | Legionnaire's Band (19510) | 24.2 |  |  |  | 24.2 | 23.3 | 24.2 | 14.7 | 14.5 | 19.1 | 30.0 | top |  |
| 23 | Ring of Demonic Guile (18314) | 4.3 |  |  |  | 4.3 | 29.7 | 4.3 | 3.6 | 3.1 | 3.9 | 3.7 | top |  |
| 24 | Naglering (11669) | 28.8 | 0.7 |  |  | 29.5 | 28.8 | 29.5 | 12.6 | 10.5 | 19.5 | 27.8 | top |  |
| 25 | Magus Ring (13283) | 16.4 |  |  |  | 16.4 | 29.4 | 16.4 | 10.0 | 8.5 | 11.3 | 11.2 | top |  |
| 26 | Magma Forged Band (22255) | 21.7 |  |  |  | 21.7 | 20.7 | 21.7 | 12.7 | 12.7 | 17.1 | 29.1 | top |  |
| 27 | Opal Ring of the Beast (11980, suffix 990309) | 25.0 |  |  |  | 25.0 | 24.0 | 25.0 | 13.4 | 12.5 | 17.4 | 24.4 | top |  |
| 27 | Opal Ring of the Defender (11980, suffix 990423) | 28.9 |  |  |  | 28.9 | 28.4 | 28.9 | 13.1 | 11.0 | 19.0 | 25.9 | top |  |
| 27 | Opal Ring of the Monkey (11980, suffix 614) | 24.7 |  |  |  | 24.7 | 23.3 | 24.7 | 12.7 | 12.3 | 17.6 | 28.6 | top |  |
| 28 | Don Mauricio's Band of Domination (22433) | 27.3 |  |  |  | 27.3 | 28.6 | 27.3 | 19.2 | 15.7 | 21.1 | 21.1 | top |  |
| 29 | Jasper Link of Eluding (11978, suffix 1760) | 7.9 |  |  |  | 7.9 | 8.9 | 7.9 | 2.4 | 5.9 | 10.3 | 28.1 | top |  |
| 29 | Jasper Link of the Defender (11978, suffix 990244) | 25.4 |  |  |  | 25.4 | 25.0 | 25.4 | 11.3 | 9.4 | 16.8 | 23.7 | top |  |
| 30 | Peridot Circle of Eluding (11979, suffix 1760) | 7.9 |  |  |  | 7.9 | 8.9 | 7.9 | 2.4 | 5.9 | 10.3 | 28.1 | top |  |
| 30 | Peridot Circle of the Defender (11979, suffix 990424) | 27.3 |  |  |  | 27.3 | 26.9 | 27.3 | 12.4 | 10.3 | 18.1 | 25.0 | top |  |
| 31 | Quicksilver Ring of the Defender (11991, suffix 990244) | 25.4 |  |  |  | 25.4 | 25.0 | 25.4 | 11.3 | 9.4 | 16.8 | 23.7 | top |  |
| 32 | Vermilion Band of the Defender (11992, suffix 990424) | 27.3 |  |  |  | 27.3 | 26.9 | 27.3 | 12.4 | 10.3 | 18.1 | 25.0 | top |  |
| 33 | Obsidian Band of Eluding (12004, suffix 1760) | 7.9 |  |  |  | 7.9 | 8.9 | 7.9 | 2.4 | 5.9 | 10.3 | 28.1 | top |  |
| 33 | Obsidian Band of the Defender (12004, suffix 990244) | 25.4 |  |  |  | 25.4 | 25.0 | 25.4 | 11.3 | 9.4 | 16.8 | 23.7 | top |  |
| 34 | Granite Ring of Eluding (12005, suffix 1760) | 7.9 |  |  |  | 7.9 | 8.9 | 7.9 | 2.4 | 5.9 | 10.3 | 28.1 | top |  |
| 34 | Granite Ring of the Defender (12005, suffix 990424) | 27.3 |  |  |  | 27.3 | 26.9 | 27.3 | 12.4 | 10.3 | 18.1 | 25.0 | top |  |
| 35 | Ouroboros Ring (260216) | 27.6 |  |  |  | 27.6 | 27.1 | 27.6 | 14.9 | 13.4 | 18.2 | 17.7 | top |  |
| 36 | Insurgent's Band (272064) | 26.9 |  |  |  | 26.9 | 26.3 | 26.9 | 14.0 | 12.2 | 16.9 | 17.0 | top |  |
| 46 | Band of the Ogre King (18522) | 24.5 |  |  |  | 24.5 | 24.2 | 24.5 | 14.1 | 12.6 | 16.5 | 16.5 | top |  |
| 47 | Painweaver Band (13098) | 23.4 |  |  |  | 23.4 | 24.3 | 23.4 | 16.3 | 12.8 | 17.7 | 17.7 | top |  |
| 49 | Blood of the Martyr (17045) | 23.6 |  |  |  | 23.6 | 23.8 | 23.6 | 15.1 | 13.6 | 17.3 | 17.4 | top |  |
| 50 | Deep Rooted Ring (19109) | 23.6 |  |  |  | 23.6 | 23.8 | 23.6 | 15.1 | 13.6 | 17.3 | 17.4 | top |  |
| 74 | Amalgam's Band (22326) | 18.1 |  |  |  | 18.1 | 18.4 | 18.1 | 13.7 | 10.5 | 14.7 | 14.6 | top |  |
| 75 | The Postmaster's Seal (13392) | 14.8 |  |  | 2.9 | 17.7 | 18.4 | 17.7 | 13.0 | 12.2 | 13.9 | 13.7 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 26.8 |  |  |  | 26.8 | 26.6 | 26.8 | 7.6 | 4.8 | 19.2 | 41.5 | top, guide |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 8.6 |  |  |  | 8.6 | 11.2 | 8.6 | 0.5 | 6.7 | 13.6 | 39.2 | top, guide: unmodelled use |  |
| 3 | Adaptive Combat Assistant (272437) | 18.2 | 4.5 |  |  | 22.7 | 30.7 | 22.7 | 24.1 | 23.3 | 22.7 | 22.7 | top, current |  |
| 4 | Smolderweb's Eye (13213) | 0.2 |  |  |  | 0.2 | 26.5 | 0.2 | 0.1 | 0.2 | 0.3 | 0.2 | top |  |
| 5 | The Lion Horn of Stormwind (14557) | 16.5 |  |  |  | 16.5 | 16.4 | 16.5 | 4.7 | 2.9 | 11.8 | 25.5 | top |  |
| 6 | Demon's Blood (10779) | 22.7 |  |  |  | 22.7 | 22.3 | 22.7 | 5.9 | 5.4 | 13.0 | 23.1 | top |  |
| 7 | Cannonball Runner (13382) | 0.0 | 7.9 |  |  | 7.9 | 21.0 | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | top |  |
| 8 | Shen'dralar Relic (277559) | 21.0 |  |  |  | 21.0 | 20.3 | 21.0 | 8.4 | 7.6 | 12.2 | 13.8 | top |  |
| 9 | Rune of the Guard Captain (19120) | 2.1 |  |  |  | 2.1 | 20.7 | 2.1 | 2.2 | 2.1 | 2.1 | 2.1 | top |  |
| 10 | Smotts' Compass (4130) | 4.3 |  |  |  | 4.3 | 5.6 | 4.3 | 0.2 | 3.4 | 6.8 | 19.6 | top |  |
| 11 | Mark of Tyranny (13966) | 4.3 |  |  |  | 4.3 | 5.6 | 4.3 | 0.2 | 3.4 | 6.8 | 19.6 | top, guide |  |
| 12 | Frostwolf Insignia Rank 3 (17906) | 4.3 |  |  |  | 4.3 | 5.6 | 4.3 | 0.2 | 3.4 | 6.8 | 19.6 | top, unvalued: unmodelled use |  |
| 13 | Frostwolf Insignia Rank 4 (17907) | 4.3 |  |  |  | 4.3 | 5.6 | 4.3 | 0.2 | 3.4 | 6.8 | 19.6 | top, unvalued: unmodelled use |  |
| 14 | Frostwolf Insignia Rank 5 (17908) | 4.3 |  |  |  | 4.3 | 5.6 | 4.3 | 0.2 | 3.4 | 6.8 | 19.6 | top, unvalued: unmodelled use |  |
| 15 | Arena Grand Master (19024) | 4.3 |  |  |  | 4.3 | 5.6 | 4.3 | 0.2 | 3.4 | 6.8 | 19.6 | top, unvalued: unmodelled use |  |
| 16 | Relentless Raider's Seal (272060) | 19.4 |  |  |  | 19.4 | 18.7 | 19.4 | 8.2 | 7.3 | 11.3 | 12.3 | top |  |
| 17 | Ultra-Flash Shadow Reflector (18639) | 19.3 |  |  |  | 19.3 | 18.8 | 19.3 | 4.7 | 5.2 | 9.4 | 13.8 | top, unvalued: unmodelled use |  |
| 18 | Parachute-Priest Pager (274761) | 19.3 |  |  |  | 19.3 | 18.8 | 19.3 | 4.7 | 5.2 | 9.4 | 13.8 | top |  |
| 19 | Sayaad Charm (284231) | 19.3 |  |  |  | 19.3 | 18.8 | 19.3 | 4.7 | 5.2 | 9.4 | 13.8 | top |  |
| 20 | Fingerbreaker Stamp (276743) | 12.4 |  |  |  | 12.4 | 12.3 | 12.4 | 3.5 | 2.2 | 8.8 | 19.1 | top |  |
| 21 | Chained Essence of Eranikus (10455) | 0.0 | 18.6 |  |  | 18.6 | 18.6 | 18.6 | 18.6 | 18.6 | 18.6 | 18.6 | top, current |  |
| 22 | Defiler's Talisman (20072) | 18.3 |  |  |  | 18.3 | 17.6 | 18.3 | 8.5 | 7.3 | 10.8 | 10.8 | top, unvalued: unmodelled use |  |
| 23 | Darkspear Voodoo Seal (272061) | 15.9 |  |  |  | 15.9 | 14.1 | 15.9 | 7.1 | 6.0 | 9.2 | 9.0 | top |  |
| 24 | Defiler's Talisman (21115) | 15.3 |  |  |  | 15.3 | 14.6 | 15.3 | 7.1 | 6.1 | 9.0 | 9.0 | top, unvalued: unmodelled use |  |
| 25 | Mushgog's Crown of Thorns (277558) | 14.4 |  |  |  | 14.4 | 14.1 | 14.4 | 3.5 | 3.9 | 7.1 | 10.4 | top |  |
| 26 | Mark of the Chosen (17774) | 0.0 | 14.1 |  |  | 14.1 | 14.1 | 14.1 | 14.1 | 14.1 | 14.1 | 14.1 | top |  |
| 27 | Guardian Talisman (1490) | 13.7 |  |  |  | 13.7 | 13.2 | 13.7 | 6.4 | 5.5 | 8.1 | 8.1 | top |  |
| 28 | Force of Will (11810) | 8.3 | 0.8 |  |  | 9.1 | 9.0 | 9.1 | 3.2 | 2.3 | 6.7 | 13.6 | top |  |
| 29 | Blackhand's Breadth (13965) | 7.8 | 4.2 |  |  | 12.0 | 13.3 | 12.0 | 12.2 | 9.8 | 12.0 | 12.0 | top |  |
| 30 | Scalding Flamehoof (280074) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | 7.4 | 7.0 | 9.1 | 13.0 | top |  |
| 31 | Second Wind (11819) | 1.9 | 10.4 |  |  | 12.4 | 12.6 | 12.4 | 12.3 | 12.3 | 12.4 | 12.4 | top |  |
| 32 | Golden Banana (270226) | 0.0 | 10.9 |  |  | 10.9 | 10.9 | 10.9 | 10.9 | 10.9 | 10.9 | 10.9 | top |  |
| 33 | Infernal Lasso (219345) | 3.1 | 6.1 |  |  | 9.2 | 9.6 | 9.2 | 9.0 | 9.0 | 9.2 | 9.2 | top |  |
| 34 | Burst of Knowledge (11832) | 1.0 | 8.2 |  |  | 9.2 | 7.3 | 9.2 | 8.2 | 8.1 | 8.5 | 8.1 | top |  |
| 35 | Heart of Wyrmthalak (22321) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | 8.9 | top |  |
| 36 | Royal Seal of Eldre'Thalas (18471) | 7.6 |  |  |  | 7.6 | 8.7 | 7.6 | 7.0 | 7.4 | 7.7 | 7.6 | top |  |
| 38 | Jewel of the Guard Captain (270225) | 7.0 |  |  |  | 7.0 | 8.1 | 7.0 | 7.0 | 5.7 | 7.0 | 7.0 | top |  |
| 39 | Hand of Justice (11815) | 1.8 | 5.4 |  |  | 7.2 | 7.5 | 7.2 | 7.3 | 7.2 | 7.2 | 7.2 | top |  |
| 41 | Darkmoon Card: Maelstrom (19289) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | top |  |
| 52 | Vigilance Charm (18370) | 3.3 |  |  |  | 3.3 | 3.7 | 3.3 | 3.5 | 3.3 | 3.4 | 3.4 | guide |  |
| 62 | Heart of Noxxion (17744) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | 0.3 | 0.6 | 0.6 | 0.5 | unvalued: unmodelled use |  |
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
| 105 | Ankh of Life (1713) | -0.5 |  |  |  | -0.5 | -0.2 | -0.5 | -0.0 | -0.1 | -0.6 | -0.8 | unvalued: unmodelled use |  |

## mainhand (38 of 582 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 291.7 |  |  | 291.7 | 291.7 | 291.7 | 291.7 | 291.7 | 291.7 | 291.7 | top, current |  |
| 2 | Ironfoe (11684) | 0.0 | 47.8 | 83.3 |  | 131.1 | 131.1 | 131.1 | 131.1 | 131.1 | 131.1 | 131.1 | top, guide |  |
| 3 | Mastersmith's Hammer (18048) | 41.3 |  | 41.3 |  | 82.6 | 112.0 | 82.6 | 73.5 | 72.4 | 76.3 | 76.4 | top |  |
| 4 | Bone Slicing Hatchet (18737) | 17.0 |  | 81.2 |  | 98.2 | 96.9 | 98.2 | 90.5 | 90.8 | 94.8 | 107.7 | top |  |
| 5 | Lefty's Brass Knuckle (22317) | 11.3 |  | 83.1 |  | 94.5 | 93.9 | 94.5 | 91.3 | 91.9 | 94.3 | 106.3 | top |  |
| 6 | Hand of Edward the Odd (2243) | 38.9 | -1.4 | 63.1 |  | 100.5 | 106.0 | 100.5 | 99.5 | 98.7 | 100.4 | 100.3 | top, guide |  |
| 7 | Bloodfist (11744) | 10.9 | 24.0 | 70.8 |  | 105.8 | 105.6 | 105.8 | 101.0 | 100.3 | 102.0 | 102.0 | top |  |
| 8 | Lightcrest Hammer (276419) | 0.0 | 33.9 | 69.6 |  | 103.5 | 103.5 | 103.5 | 103.5 | 103.5 | 103.5 | 103.5 | top |  |
| 9 | Flurry Axe (871) | 0.0 | 38.7 | 63.4 |  | 102.0 | 102.0 | 102.0 | 102.0 | 102.0 | 102.0 | 102.0 | top |  |
| 10 | Bagh Nakh (250618) | 17.0 |  | 75.1 |  | 92.1 | 90.9 | 92.1 | 84.5 | 84.8 | 88.8 | 101.7 | top |  |
| 11 | Demon's Claw of the Channeler (15240, suffix 990630) | 35.3 |  | 63.6 |  | 98.9 | 101.7 | 98.9 | 91.0 | 90.0 | 93.3 | 93.2 | top |  |
| 11 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 34.3 |  | 63.6 |  | 97.9 | 100.9 | 97.9 | 92.1 | 91.0 | 94.2 | 94.2 | top |  |
| 12 | Well Balanced Axe (18347) | 21.7 |  | 74.6 |  | 96.3 | 95.0 | 96.3 | 85.9 | 85.7 | 90.5 | 101.4 | top |  |
| 13 | Bonechill Hammer (14487) | 0.0 | 24.2 | 73.6 |  | 97.8 | 97.8 | 97.8 | 97.8 | 97.8 | 97.8 | 97.8 | top |  |
| 14 | Hedgecutter (18498) | 18.5 | 10.1 | 68.7 |  | 97.2 | 96.7 | 97.2 | 88.3 | 87.1 | 90.4 | 90.4 | top |  |
| 15 | Timeworn Mace (18376) | 21.8 |  | 74.8 |  | 96.7 | 96.3 | 96.7 | 86.7 | 85.4 | 89.2 | 89.0 | top |  |
| 16 | Darkspear Skirmisher's Bludgeon (272091) | 21.5 |  | 73.7 |  | 95.2 | 94.6 | 95.2 | 84.7 | 83.2 | 87.1 | 87.1 | top |  |
| 17 | Cinderedge Crescent (280029) | 21.3 |  | 73.6 |  | 94.9 | 95.2 | 94.9 | 86.9 | 84.6 | 88.7 | 88.7 | top |  |
| 18 | Mindfang (20214) | 55.4 |  | 32.3 |  | 87.7 | 93.4 | 87.7 | 79.5 | 76.1 | 82.3 | 82.1 | top |  |
| 19 | Mass of McGowan (13006) | 18.6 |  | 73.9 |  | 92.5 | 92.3 | 92.5 | 84.5 | 83.3 | 86.4 | 86.4 | top |  |
| 20 | Axe of the Deep Woods (811) | 0.0 | 17.8 | 74.7 |  | 92.5 | 92.5 | 92.5 | 92.5 | 92.5 | 92.5 | 92.5 | top |  |
| 21 | Hammer of the Vesper (18683) | 21.0 |  | 71.2 |  | 92.2 | 91.8 | 92.2 | 82.5 | 81.2 | 84.8 | 84.8 | top |  |
| 24 | Willey's Back Scratcher (22404) | 20.7 |  | 69.5 |  | 90.2 | 89.8 | 90.2 | 80.5 | 79.2 | 82.7 | 82.8 | top |  |
| 28 | Alcor's Sunrazor (14555) | 0.0 | 12.1 | 75.9 |  | 88.0 | 88.0 | 88.0 | 88.0 | 88.0 | 88.0 | 88.1 | top |  |
| 29 | Masterwork Stormhammer (12794) | 0.0 | 13.6 | 74.5 |  | 88.1 | 88.1 | 88.1 | 88.1 | 88.1 | 88.1 | 88.1 | top, guide |  |
| 30 | Frostbite (19103) | 5.0 |  | 81.8 |  | 86.8 | 87.4 | 86.8 | 87.1 | 86.8 | 87.0 | 87.0 | top |  |
| 31 | Hammer of the Northern Wind (810) | 0.0 | 20.5 | 66.8 |  | 87.3 | 87.3 | 87.3 | 87.3 | 87.3 | 87.3 | 87.3 | top |  |
| 32 | Bloody Claws of Attack (280068) | 5.1 |  | 80.9 |  | 86.0 | 86.8 | 86.0 | 86.2 | 84.9 | 86.0 | 86.0 | top |  |
| 35 | Blood Talon (12795) | 0.0 | 0.1 | 84.8 |  | 84.9 | 84.9 | 84.9 | 84.9 | 84.9 | 84.9 | 84.9 | top |  |
| 78 | Demonfork (12621) | 0.0 |  | 67.7 |  | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | 67.7 | unvalued: unmodelled chance on hit |  |
| 88 | Fist of Stone (17733) | 16.6 |  | 49.0 |  | 65.5 | 65.0 | 65.5 | 56.7 | 55.6 | 58.6 | 58.6 | unvalued: unmodelled chance on hit |  |
| 99 | Hurd Smasher (13198) | 0.0 |  | 60.1 |  | 60.1 | 60.1 | 60.1 | 60.1 | 60.1 | 60.1 | 60.1 | unvalued: unmodelled chance on hit |  |
| 104 | Serenity (12781) | 0.0 |  | 58.8 |  | 58.8 | 58.8 | 58.8 | 58.8 | 58.8 | 58.8 | 58.8 | unvalued: unmodelled chance on hit |  |
| 111 | Fist of the Damned (10804) | 4.1 |  | 49.4 |  | 53.5 | 53.5 | 53.5 | 50.5 | 50.1 | 52.3 | 55.7 | unvalued: unmodelled chance on hit |  |
| 129 | Fist of Stone (17943) | 2.2 |  | 45.7 |  | 47.9 | 47.9 | 47.9 | 47.0 | 47.0 | 47.4 | 47.2 | unvalued: unmodelled chance on hit |  |
| 131 | Julie's Dagger (6660) | 0.0 |  | 47.5 |  | 47.5 | 47.5 | 47.5 | 47.5 | 47.5 | 47.5 | 47.5 | unvalued: unmodelled chance on hit |  |
| 136 | Keris of Zul'Serak (12582) | 0.0 | 13.7 | 30.1 |  | 43.9 | 43.9 | 43.9 | 43.9 | 43.9 | 43.9 | 43.9 | guide |  |
| 145 | Enchanted Azsharite Felbane Dagger (10697) | 2.7 |  | 32.8 |  | 35.5 | 35.8 | 35.5 | 35.6 | 35.5 | 35.5 | 35.5 | unvalued: unmodelled use |  |

## offhand (78 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 130.2 |  |  |  | 130.2 | 156.6 | 130.2 | 78.7 | 76.7 | 104.7 | 94.2 | top, top shield, current |  |
| 2 | Masterwork Shield of Blocking (10271, suffix 1678) | 122.7 |  |  |  | 122.7 | 122.1 | 122.7 | 53.4 | 68.0 | 109.2 | 150.7 | top, top shield |  |
| 2 | Masterwork Shield of the Defender (10271, suffix 990423) | 136.9 |  |  |  | 136.9 | 136.7 | 136.9 | 78.1 | 75.4 | 107.6 | 104.5 | top, top shield |  |
| 3 | Hyperion Shield of Blocking (10367, suffix 1677) | 122.7 |  |  |  | 122.7 | 122.1 | 122.7 | 53.4 | 68.0 | 109.2 | 150.7 | top, top shield |  |
| 3 | Hyperion Shield of the Defender (10367, suffix 990423) | 136.9 |  |  |  | 136.9 | 136.7 | 136.9 | 78.1 | 75.4 | 107.6 | 104.5 | top, top shield |  |
| 3 | Hyperion Shield of the Monkey (10367, suffix 613) | 132.1 |  |  |  | 132.1 | 130.9 | 132.1 | 77.2 | 76.2 | 105.5 | 105.5 | top |  |
| 4 | Exalted Shield of Blocking (14982, suffix 1678) | 122.7 |  |  |  | 122.7 | 122.1 | 122.7 | 53.4 | 68.0 | 109.2 | 150.7 | top, top shield |  |
| 4 | Exalted Shield of the Defender (14982, suffix 990423) | 136.9 |  |  |  | 136.9 | 136.7 | 136.9 | 78.1 | 75.4 | 107.6 | 104.5 | top, top shield |  |
| 4 | Exalted Shield of the Monkey (14982, suffix 613) | 132.1 |  |  |  | 132.1 | 130.9 | 132.1 | 77.2 | 76.2 | 105.5 | 105.5 | top |  |
| 5 | Mercurial Guard of Blocking (10158, suffix 1677) | 121.1 |  |  |  | 121.1 | 120.5 | 121.1 | 52.5 | 67.0 | 107.8 | 149.5 | top, top shield |  |
| 5 | Mercurial Guard of the Defender (10158, suffix 990423) | 135.3 |  |  |  | 135.3 | 135.1 | 135.3 | 77.1 | 74.4 | 106.2 | 103.3 | top |  |
| 6 | Draconian Deflector (12602) | 149.1 |  |  |  | 149.1 | 148.8 | 149.1 | 81.6 | 78.1 | 117.3 | 123.7 | top, top shield |  |
| 7 | The Immovable Object (19321) | 147.2 |  |  |  | 147.2 | 146.3 | 147.2 | 85.8 | 83.9 | 119.4 | 108.4 | top, top shield |  |
| 8 | Antique Bulwark (281637) | 145.4 |  |  |  | 145.4 | 144.8 | 145.4 | 79.5 | 75.8 | 112.5 | 116.1 | top, top shield |  |
| 9 | Sacred Protector (16998) | 142.6 |  |  |  | 142.6 | 142.2 | 142.6 | 84.0 | 81.3 | 112.0 | 101.3 | top, top shield |  |
| 10 | Darrowshire Strongguard (14002) | 140.8 |  |  |  | 140.8 | 140.5 | 140.8 | 79.6 | 77.4 | 111.4 | 109.0 | top, top shield |  |
| 11 | Rattlecage Buckler (14528) | 139.8 |  |  |  | 139.8 | 140.0 | 139.8 | 82.5 | 80.8 | 110.7 | 101.6 | top, top shield |  |
| 12 | Avalanchion's Stony Hide (18673) | 137.2 |  |  |  | 137.2 | 136.3 | 137.2 | 79.2 | 77.1 | 108.6 | 98.5 | top, top shield |  |
| 13 | Triumphant Shield of the Defender (15687, suffix 990423) | 136.9 |  |  |  | 136.9 | 136.7 | 136.9 | 78.1 | 75.4 | 107.6 | 104.5 | top |  |
| 13 | Triumphant Shield of the Monkey (15687, suffix 614) | 132.8 |  |  |  | 132.8 | 131.6 | 132.8 | 77.7 | 76.7 | 106.2 | 107.2 | top |  |
| 14 | Skullflame Shield (1168) | 133.0 | 3.5 |  |  | 136.5 | 136.6 | 136.5 | 80.0 | 79.6 | 108.7 | 99.5 | top, top shield, guide |  |
| 15 | Burrow Barricade (274418) | 136.4 |  |  |  | 136.4 | 135.8 | 136.4 | 78.9 | 76.7 | 105.9 | 95.4 | top |  |
| 16 | Draconian Aegis of the Legion (22336) | 135.3 |  |  |  | 135.3 | 136.2 | 135.3 | 82.4 | 81.1 | 109.5 | 98.6 | top, top shield |  |
| 17 | Crest of Supremacy (10835) | 135.5 |  |  |  | 135.5 | 135.2 | 135.5 | 78.6 | 76.2 | 108.7 | 113.5 | top |  |
| 18 | Blackskull Shield (1169) | 127.8 |  |  |  | 127.8 | 135.0 | 127.8 | 83.6 | 81.7 | 104.8 | 95.1 | top, top shield |  |
| 19 | Husk of Nerub'enkan (13529) | 134.3 |  |  |  | 134.3 | 134.1 | 134.3 | 77.3 | 75.6 | 106.0 | 98.8 | top |  |
| 20 | Bloodfur Bulwark (280063) | 133.4 |  |  |  | 133.4 | 132.2 | 133.4 | 67.2 | 73.3 | 112.0 | 127.7 | top, top shield |  |
| 21 | Argent Defender (13243) | 132.8 |  |  |  | 132.8 | 132.4 | 132.8 | 77.5 | 75.8 | 104.7 | 94.0 | top |  |
| 22 | Wall of the Dead (1979) | 132.5 |  |  |  | 132.5 | 132.3 | 132.5 | 78.1 | 75.9 | 103.5 | 93.7 | top |  |
| 23 | Demon Guard of Blocking (10366, suffix 1675) | 116.9 |  |  |  | 116.9 | 116.6 | 116.9 | 55.5 | 66.2 | 102.3 | 131.3 | top, top shield |  |
| 24 | Intricately Runed Shield (18696) | 131.0 |  |  |  | 131.0 | 130.8 | 131.0 | 78.1 | 76.9 | 108.6 | 98.3 | top |  |
| 25 | Plague Defiled Buckler (276456) | 130.2 |  |  |  | 130.2 | 130.7 | 130.2 | 78.3 | 77.2 | 104.6 | 94.2 | top |  |
| 27 | Heroic Guard of Blocking (15887, suffix 1676) | 115.4 |  |  |  | 115.4 | 115.1 | 115.4 | 54.6 | 65.3 | 101.2 | 130.3 | top, top shield |  |
| 28 | Dreadguard's Protector (18756) | 129.7 |  |  |  | 129.7 | 130.3 | 129.7 | 79.6 | 78.2 | 105.4 | 94.7 | top, top shield |  |
| 33 | Engraved Wall of Blocking (10363, suffix 1674) | 112.2 |  |  |  | 112.2 | 111.9 | 112.2 | 52.7 | 63.4 | 98.4 | 127.8 | top, top shield |  |
| 34 | Glorious Shield of Blocking (14973, suffix 1674) | 112.2 |  |  |  | 112.2 | 111.9 | 112.2 | 52.7 | 63.4 | 98.4 | 127.8 | top, top shield |  |
| 36 | Emerald Shield of Blocking (10365, suffix 1674) | 110.7 |  |  |  | 110.7 | 110.4 | 110.7 | 51.7 | 62.5 | 97.1 | 126.6 | top, top shield |  |
| 37 | Raptorscale Bulwark (280014) | 125.2 |  |  |  | 125.2 | 126.4 | 125.2 | 75.4 | 77.3 | 105.4 | 102.2 | top, top shield |  |
| 39 | Ornate Shield of Blocking (10362, suffix 1674) | 109.1 |  |  |  | 109.1 | 108.8 | 109.1 | 50.8 | 61.5 | 95.7 | 125.4 | top |  |
| 40 | Templar Shield of Blocking (10364, suffix 1674) | 109.1 |  |  |  | 109.1 | 108.8 | 109.1 | 50.8 | 61.5 | 95.7 | 125.4 | top |  |
| 41 | Rhombeard Protector (13205) | 123.8 |  |  |  | 123.8 | 125.2 | 123.8 | 78.1 | 76.8 | 102.7 | 92.1 | top |  |
| 46 | Lofty Shield of Blocking (14930, suffix 1672) | 107.2 |  |  |  | 107.2 | 106.9 | 107.2 | 49.5 | 60.3 | 94.0 | 123.8 | top |  |
| 47 | Barrier Shield (18499) | 121.8 |  |  |  | 121.8 | 121.1 | 121.8 | 62.4 | 69.6 | 107.3 | 122.8 | top |  |
| 48 | High Chief's Shield of Blocking (14964, suffix 1672) | 105.7 |  |  |  | 105.7 | 105.4 | 105.7 | 48.6 | 59.3 | 92.7 | 122.6 | top |  |
| 49 | Crusader's Shield of Blocking (10195, suffix 1673) | 104.1 |  |  |  | 104.1 | 103.8 | 104.1 | 47.6 | 58.4 | 91.3 | 121.3 | top |  |
| 50 | Heavy Lamellar Shield of Blocking (10204, suffix 1672) | 104.1 |  |  |  | 104.1 | 103.8 | 104.1 | 47.6 | 58.4 | 91.3 | 121.3 | top |  |
| 56 | Revenant Deflector of Blocking (10093, suffix 1671) | 102.2 |  |  |  | 102.2 | 101.9 | 102.2 | 46.3 | 57.1 | 89.6 | 119.8 | top |  |
| 57 | Nimble Buckler (18303) | 108.9 |  |  |  | 108.9 | 107.9 | 108.9 | 54.5 | 62.2 | 93.8 | 119.5 | top |  |
| 88 | Skull of Burning Shadows (13524) | 9.6 |  |  |  | 9.6 | 35.7 | 9.6 | 2.4 | 2.6 | 4.7 | 7.0 | top held |  |
| 89 | Tome of the Darkspear Prophecy (272087) | 31.6 |  |  |  | 31.6 | 31.1 | 31.6 | 17.5 | 15.4 | 21.0 | 21.0 | top held |  |
| 90 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 27.4 |  |  |  | 27.4 | 26.4 | 27.4 | 10.4 | 9.5 | 15.1 | 17.5 | top held |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 24.7 |  |  |  | 24.7 | 23.3 | 24.7 | 12.7 | 12.3 | 17.6 | 28.6 | top held |  |
| 91 | Master's Rod of Shadow Protection (15942, suffix 990319) | 27.4 |  |  |  | 27.4 | 26.4 | 27.4 | 10.4 | 9.5 | 15.1 | 17.5 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 24.7 |  |  |  | 24.7 | 23.3 | 24.7 | 12.7 | 12.3 | 17.6 | 28.6 | top held |  |
| 92 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 27.4 |  |  |  | 27.4 | 26.4 | 27.4 | 10.4 | 9.5 | 15.1 | 17.5 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 24.7 |  |  |  | 24.7 | 23.3 | 24.7 | 12.7 | 12.3 | 17.6 | 28.6 | top held |  |
| 93 | Tome of Knowledge (13385) | 23.6 |  |  |  | 23.6 | 23.0 | 23.6 | 14.9 | 14.1 | 18.5 | 26.5 | top held |  |
| 94 | Elegant Scepter of Shadow Protection (15940, suffix 990414) | 24.9 |  |  |  | 24.9 | 24.0 | 24.9 | 9.5 | 8.7 | 13.7 | 15.9 | top held |  |
| 94 | Elegant Scepter of the Monkey (15940, suffix 611) | 22.5 |  |  |  | 22.5 | 21.2 | 22.5 | 11.5 | 11.1 | 16.0 | 26.0 | top held |  |
| 95 | Bonecaster's Star of Shadow Protection (15986, suffix 990414) | 24.9 |  |  |  | 24.9 | 24.0 | 24.9 | 9.5 | 8.7 | 13.7 | 15.9 | top held |  |
| 95 | Bonecaster's Star of the Monkey (15986, suffix 611) | 22.5 |  |  |  | 22.5 | 21.2 | 22.5 | 11.5 | 11.1 | 16.0 | 26.0 | top held |  |
| 96 | Astral Orb of Shadow Protection (15987, suffix 990414) | 24.9 |  |  |  | 24.9 | 24.0 | 24.9 | 9.5 | 8.7 | 13.7 | 15.9 | top held |  |
| 96 | Astral Orb of the Monkey (15987, suffix 611) | 22.5 |  |  |  | 22.5 | 21.2 | 22.5 | 11.5 | 11.1 | 16.0 | 26.0 | top held |  |
| 97 | Resplendent Orb of Shadow Protection (15988, suffix 990414) | 24.9 |  |  |  | 24.9 | 24.0 | 24.9 | 9.5 | 8.7 | 13.7 | 15.9 | top held |  |
| 97 | Resplendent Orb of the Monkey (15988, suffix 611) | 22.5 |  |  |  | 22.5 | 21.2 | 22.5 | 11.5 | 11.1 | 16.0 | 26.0 | top held |  |
| 98 | Tome of the Darkspear Prophecy (272088) | 25.5 |  |  |  | 25.5 | 25.0 | 25.5 | 13.9 | 12.2 | 16.7 | 16.8 | top held |  |
| 99 | Scepter of Interminable Focus (22329) | 10.5 |  |  |  | 10.5 | 25.2 | 10.5 | 10.9 | 8.0 | 10.4 | 10.3 | top held |  |
| 100 | Brightly Glowing Stone (18523) | 25.2 |  |  |  | 25.2 | 24.9 | 25.2 | 13.6 | 12.2 | 16.4 | 16.5 | top held |  |
| 101 | Cloud Stone (17737) | 3.3 |  |  |  | 3.3 | 24.4 | 3.3 | 3.1 | 2.5 | 3.6 | 3.6 | top held |  |
| 103 | Councillor's Scepter of Agility (15939, suffix 212) | 10.1 |  |  |  | 10.1 | 9.1 | 10.1 | 6.2 | 7.1 | 9.9 | 23.8 | top held |  |
| 105 | Arachnidian Branch of Agility (15985, suffix 212) | 10.1 |  |  |  | 10.1 | 9.1 | 10.1 | 6.2 | 7.1 | 9.9 | 23.8 | top held |  |
| 106 | Faintly Glowing Orb (279912) | 23.7 |  |  |  | 23.7 | 23.7 | 23.7 | 13.3 | 11.8 | 15.6 | 15.4 | top held |  |
| 109 | Tome of the Lost (22253) | 21.7 |  |  |  | 21.7 | 22.3 | 21.7 | 14.8 | 13.7 | 16.7 | 16.7 | top held |  |
| 110 | Spellbound Tome (18695) | 17.8 |  |  |  | 17.8 | 22.3 | 17.8 | 12.9 | 10.7 | 14.7 | 14.5 | top held |  |
| 123 | Furbolg Medicine Pouch (16768) | 15.3 |  |  |  | 15.3 | 14.6 | 15.3 | 7.1 | 6.1 | 9.0 | 9.0 | unvalued: unmodelled use |  |
| 124 | Obsidian Bauble (18316) | 13.0 |  |  |  | 13.0 | 14.7 | 13.0 | 12.8 | 11.1 | 13.0 | 13.0 | top held |  |
| 145 | Testament of Hope (13315) | 2.1 |  |  |  | 2.1 | 2.5 | 2.1 | 2.2 | 2.2 | 2.1 | 2.0 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -9.6 |  |  |  | -9.6 | -8.1 | -9.6 | -4.9 | -6.3 | -9.4 | -24.6 | unvalued: unmodelled use |  |

## ranged (6 of 6 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 | -1.1 |  |  | -1.1 | -1.1 | -1.1 | -1.1 | -1.1 | -1.1 | -1.1 | top |  |

