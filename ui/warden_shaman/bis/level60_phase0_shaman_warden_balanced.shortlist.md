# Shortlist: shaman_warden_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2a1a2004a7d57165b91b`, in 5m2s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 319.0 (below 440 Defense), miss+dodge+parry+block 59.4% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 319.0 (below 440 Defense), miss+dodge+parry+block 59.6% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 30.4393, Crit 11.9887, Block -4.6759, Parry 2.8323, Stamina 1.2334, Defense 1.2263
- below 8% hit: Hit 33.0116, Expertise 29.2832, Crit 6.9225, Parry 3.2833, SpellPenetration 3.0739, Dodge 2.2528
- above 8% hit: Expertise 30.4393, Crit 11.9887, Block -4.6759, Parry 2.8323, Stamina 1.2334, Defense 1.2263
- below 440 Defense: Expertise 26.4885, Dodge 11.3411, Parry 10.8397, Crit 7.9467, Defense 2.6595, SpellPenetration 1.4342
- above 440 Defense: Expertise 32.2206, Dodge 17.3196, Parry 16.6858, Crit 8.5552, Block -2.8491, SpellPenetration 1.7980
- below uncrushable: Expertise 34.5635, Parry 16.0791, Dodge 14.3776, Crit 11.5887, Block 7.2404, Defense 2.5168
- above uncrushable: Expertise 34.5839, Parry 28.9298, Dodge 26.8270, Block 20.7976, Crit 12.2614, Defense 4.2483

## head (42 of 1901 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 47.2 |  |  |  | 47.2 | 112.8 | 47.2 | 49.9 | 47.8 | 53.0 | 61.7 | top |  |
| 2 | Helm of Narv (2245) | 88.2 |  |  |  | 88.2 | 96.5 | 88.2 | 91.7 | 96.2 | 90.7 | 100.5 | top, current |  |
| 3 | Black Dragonscale Helm (252605) | 78.0 |  |  |  | 78.0 | 77.0 | 78.0 | 81.6 | 79.6 | 83.9 | 100.4 | top |  |
| 4 | Beaststalker's Cap (16677) | 76.0 |  |  | 3.7 | 79.6 | 85.6 | 79.6 | 85.5 | 87.3 | 84.0 | 97.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Dinofrill Casque (280019) | 83.9 |  |  |  | 83.9 | 85.2 | 83.9 | 83.3 | 87.2 | 86.4 | 96.7 | top, guide |  |
| 6 | Shapeshifter's Helm (270117) | 56.8 |  |  |  | 56.8 | 60.6 | 56.8 | 74.2 | 67.1 | 70.7 | 96.4 | top |  |
| 7 | Backwood Helm (18421) | 77.5 |  |  |  | 77.5 | 76.5 | 77.5 | 78.5 | 80.0 | 81.7 | 95.1 | top, guide |  |
| 8 | Coif of The Five Thunders (227002) | 81.6 |  |  | 4.3 | 85.9 | 94.7 | 85.9 | 79.8 | 84.8 | 84.0 | 81.2 | top |  |
| 9 | Face of The Five Thunders (227021) | 84.7 |  |  | 4.3 | 89.0 | 92.1 | 89.0 | 81.0 | 85.8 | 86.5 | 83.2 | top |  |
| 10 | Tattered Leather Hood (18698) | 51.5 |  |  |  | 51.5 | 90.3 | 51.5 | 54.5 | 57.9 | 52.5 | 57.8 | top |  |
| 11 | Carrion Scorpid Helm (18479) | 50.2 |  |  |  | 50.2 | 89.0 | 50.2 | 46.2 | 50.3 | 48.0 | 44.3 | top |  |
| 12 | Blue Dragonscale Helm (252604) | 50.4 |  |  |  | 50.4 | 88.4 | 50.4 | 46.8 | 48.3 | 49.3 | 46.5 | top |  |
| 13 | Warbear Helm (252485) | 75.4 |  |  |  | 75.4 | 83.1 | 75.4 | 79.4 | 83.7 | 77.6 | 85.4 | top |  |
| 14 | Skyfury Helm (20134) | 84.2 |  |  |  | 84.2 | 84.2 | 84.2 | 73.9 | 79.4 | 81.4 | 78.4 | top |  |
| 15 | Savage Gladiator Helm (11729) | 71.3 |  |  | 5.6 | 76.9 | 84.0 | 76.9 | 78.3 | 82.4 | 78.2 | 83.6 | top, guide |  |
| 16 | Shadowcraft Cap (16707) | 58.9 |  |  | 3.4 | 62.3 | 65.6 | 62.3 | 69.4 | 70.8 | 67.4 | 81.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Crown of Tyranny (13359) | 77.9 |  |  |  | 77.9 | 81.8 | 77.9 | 69.0 | 75.3 | 74.3 | 69.7 | top |  |
| 18 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 65.5 |  |  |  | 65.5 | 70.3 | 65.5 | 70.2 | 72.1 | 69.6 | 81.5 | top |  |
| 19 | Crown of The Five Thunders (227013) | 74.7 |  |  | 4.3 | 79.0 | 81.3 | 79.0 | 71.7 | 76.7 | 76.2 | 73.5 | top |  |
| 20 | Masterwork Circlet of Agility (10272, suffix 370) | 49.8 |  |  |  | 49.8 | 49.4 | 49.8 | 58.3 | 55.7 | 58.7 | 79.8 | top |  |
| 20 | Masterwork Circlet of the Beast (10272, suffix 990574) | 63.4 |  |  |  | 63.4 | 69.3 | 63.4 | 64.2 | 67.5 | 64.9 | 69.9 | top |  |
| 20 | Masterwork Circlet of the Monkey (10272, suffix 635) | 63.0 |  |  |  | 63.0 | 67.6 | 63.0 | 67.3 | 69.2 | 66.9 | 78.1 | top |  |
| 21 | Mercurial Circlet of the Monkey (10160, suffix 635) | 62.6 |  |  |  | 62.6 | 67.2 | 62.6 | 67.0 | 68.8 | 66.5 | 77.7 | top |  |
| 22 | Magnificent Helmet of the Monkey (15670, suffix 635) | 62.3 |  |  |  | 62.3 | 66.8 | 62.3 | 66.7 | 68.5 | 66.2 | 77.4 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 72.7 |  |  |  | 72.7 | 77.4 | 72.7 | 66.7 | 76.4 | 74.7 | 72.0 | top, unvalued: set not in the sim |  |
| 24 | Braincage (12549) | 39.0 |  |  |  | 39.0 | 76.7 | 39.0 | 36.9 | 38.7 | 37.7 | 35.6 | top |  |
| 25 | Bone Ring Helm (14539) | 64.8 |  |  |  | 64.8 | 73.4 | 64.8 | 71.4 | 72.5 | 68.9 | 76.5 | top |  |
| 26 | Ghostshroud (11925) | 57.9 |  |  |  | 57.9 | 61.7 | 57.9 | 65.1 | 66.2 | 63.2 | 76.2 | top |  |
| 27 | Coif of Elements (16667) | 64.0 |  |  | 4.5 | 68.5 | 76.0 | 68.5 | 65.8 | 69.2 | 66.6 | 63.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Scarlet Executioner's Guise (284086) | 24.9 |  |  |  | 24.9 | 75.1 | 24.9 | 22.0 | 23.0 | 25.0 | 24.0 | top |  |
| 29 | Impenetrable Helmet of Agility (15664, suffix 368) | 46.9 |  |  |  | 46.9 | 46.6 | 46.9 | 54.7 | 52.3 | 55.2 | 74.7 | top |  |
| 30 | Engraved Helm of Agility (10235, suffix 368) | 46.6 |  |  |  | 46.6 | 46.2 | 46.6 | 54.4 | 52.0 | 54.9 | 74.4 | top |  |
| 35 | Warstrike Helmet (14814) | 63.4 |  |  |  | 63.4 | 70.2 | 63.4 | 64.3 | 68.2 | 64.0 | 68.1 | top |  |
| 37 | Helm of Latent Power (18807) | 68.2 |  |  |  | 68.2 | 69.4 | 68.2 | 60.8 | 65.1 | 65.7 | 63.2 | top |  |
| 45 | Cap of the Scarlet Savant (12752) | 66.6 |  |  |  | 66.6 | 63.7 | 66.6 | 59.2 | 63.8 | 63.7 | 63.4 | top |  |
| 73 | Dreadmist Mask (16698) | 44.0 |  |  | 4.5 | 48.5 | 54.5 | 48.5 | 49.4 | 51.9 | 47.0 | 46.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Wildheart Cowl (16720) | 41.2 |  |  | 6.6 | 47.8 | 52.4 | 47.8 | 47.2 | 49.4 | 46.6 | 45.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Crown (16686) | 39.0 |  |  | 4.5 | 43.5 | 49.5 | 43.5 | 44.9 | 46.1 | 42.4 | 41.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | The Postmaster's Band (13390) | 39.2 |  |  | 4.1 | 43.2 | 48.4 | 43.2 | 44.2 | 45.8 | 42.2 | 41.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 89 | Devout Crown (16693) | 38.5 |  |  | 4.5 | 43.0 | 48.3 | 43.0 | 44.0 | 46.2 | 41.7 | 41.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Twilight Cultist Cowl (20408) | 5.6 |  |  |  | 5.6 | 6.2 | 5.6 | 4.7 | 5.0 | 5.4 | 4.8 | unvalued: set not in the sim |  |
| 160 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (51 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 15.3 |  |  |  | 15.3 | 16.6 | 15.3 | 38.1 | 37.2 | 39.5 | 69.2 | top, guide |  |
| 2 | Horn of Ve'han (275736) | 18.5 |  |  |  | 18.5 | 64.2 | 18.5 | 25.8 | 22.7 | 24.1 | 32.0 | top |  |
| 3 | Evil Eye Pendant (18381) | 22.1 |  |  |  | 22.1 | 21.4 | 22.1 | 39.0 | 30.0 | 36.5 | 61.4 | top, guide |  |
| 4 | Star of Mystaria (12103) | 12.4 |  |  |  | 12.4 | 57.3 | 12.4 | 13.1 | 14.2 | 11.8 | 11.8 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 34.2 |  |  |  | 34.2 | 34.8 | 34.2 | 42.7 | 41.4 | 40.3 | 55.8 | top, current |  |
| 6 | Nacreous Shell Necklace (22403) | 17.2 |  |  |  | 17.2 | 52.8 | 17.2 | 17.9 | 18.9 | 16.6 | 16.4 | top |  |
| 7 | Everstaring Abomination Eye (284097) | 16.4 |  |  |  | 16.4 | 52.1 | 16.4 | 16.6 | 18.9 | 15.3 | 14.5 | top |  |
| 8 | Verek's Collar (11755) | 15.9 |  |  |  | 15.9 | 19.4 | 15.9 | 30.7 | 35.0 | 33.0 | 50.1 | top, guide |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 20.9 |  |  |  | 20.9 | 23.5 | 20.9 | 35.3 | 26.9 | 33.2 | 50.0 | top |  |
| 10 | Beads of Ogre Might (22150) | 13.8 |  |  |  | 13.8 | 48.6 | 13.8 | 13.5 | 14.7 | 13.3 | 12.7 | top |  |
| 11 | Prismatic Pendant of Eluding (12048, suffix 1772) | 8.9 |  |  |  | 8.9 | 9.5 | 8.9 | 23.5 | 28.2 | 25.7 | 45.8 | top |  |
| 11 | Prismatic Pendant of the Beast (12048, suffix 990309) | 23.5 |  |  |  | 23.5 | 25.6 | 23.5 | 26.7 | 27.6 | 25.1 | 30.1 | top |  |
| 11 | Prismatic Pendant of the Defender (12048, suffix 990423) | 22.8 |  |  |  | 22.8 | 26.2 | 22.8 | 28.7 | 27.0 | 27.0 | 33.0 | top |  |
| 12 | Jungle Necklace of Eluding (12046, suffix 1769) | 8.0 |  |  |  | 8.0 | 8.7 | 8.0 | 22.2 | 27.0 | 24.4 | 43.7 | top |  |
| 12 | Jungle Necklace of the Defender (12046, suffix 990424) | 21.6 |  |  |  | 21.6 | 24.7 | 21.6 | 27.5 | 25.6 | 25.8 | 32.0 | top |  |
| 13 | Scout's Medallion (19534) | 25.9 |  |  |  | 25.9 | 26.7 | 25.9 | 32.8 | 32.2 | 30.3 | 42.4 | top |  |
| 14 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 7.1 |  |  |  | 7.1 | 7.9 | 7.1 | 20.8 | 25.7 | 23.2 | 41.6 | top |  |
| 15 | Swamp Pendant of Eluding (12045, suffix 1767) | 7.1 |  |  |  | 7.1 | 7.9 | 7.1 | 20.8 | 25.7 | 23.2 | 41.6 | top |  |
| 15 | Swamp Pendant of the Defender (12045, suffix 990244) | 19.9 |  |  |  | 19.9 | 22.7 | 19.9 | 25.7 | 23.6 | 24.2 | 30.4 | top |  |
| 16 | Pendant of Celerity (22340) | 9.0 |  |  |  | 9.0 | 41.1 | 9.0 | 13.6 | 12.0 | 12.6 | 21.1 | top |  |
| 17 | Sentimental Locket (276740) | 6.9 |  |  |  | 6.9 | 40.5 | 6.9 | 7.8 | 8.3 | 7.7 | 6.8 | top |  |
| 18 | Arctic Pendant of Eluding (12044, suffix 1764) | 6.2 |  |  |  | 6.2 | 7.1 | 6.2 | 19.5 | 24.5 | 21.9 | 39.5 | top |  |
| 19 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 19 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 19.9 |  |  |  | 19.9 | 22.7 | 19.9 | 25.7 | 23.6 | 24.2 | 30.4 | top |  |
| 20 | Vermilion Necklace of Eluding (12027, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 20 | Vermilion Necklace of the Defender (12027, suffix 990424) | 21.6 |  |  |  | 21.6 | 24.7 | 21.6 | 27.5 | 25.6 | 25.8 | 32.0 | top |  |
| 20 | Vermilion Necklace of the Monkey (12027, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top |  |
| 21 | Obsidian Pendant of Eluding (12035, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 21 | Obsidian Pendant of the Defender (12035, suffix 990244) | 19.9 |  |  |  | 19.9 | 22.7 | 19.9 | 25.7 | 23.6 | 24.2 | 30.4 | top |  |
| 22 | Granite Necklace of Eluding (12036, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 22 | Granite Necklace of the Defender (12036, suffix 990424) | 21.6 |  |  |  | 21.6 | 24.7 | 21.6 | 27.5 | 25.6 | 25.8 | 32.0 | top |  |
| 22 | Granite Necklace of the Monkey (12036, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top |  |
| 23 | Artifact Seeker's Pendant (277202) | 28.7 |  |  |  | 28.7 | 31.3 | 28.7 | 32.3 | 33.4 | 30.6 | 36.4 | top |  |
| 24 | Mark of Captivity (287024) | 23.0 |  |  |  | 23.0 | 26.1 | 23.0 | 30.0 | 27.1 | 28.5 | 36.3 | top |  |
| 25 | Vanadium Talisman of Eluding (12024, suffix 1757) | 4.4 |  |  |  | 4.4 | 5.5 | 4.4 | 16.8 | 22.1 | 19.4 | 35.3 | top |  |
| 26 | Selenium Chain of Eluding (12025, suffix 1757) | 4.4 |  |  |  | 4.4 | 5.5 | 4.4 | 16.8 | 22.1 | 19.4 | 35.3 | top |  |
| 27 | Marble Necklace of Eluding (12034, suffix 1757) | 4.4 |  |  |  | 4.4 | 5.5 | 4.4 | 16.8 | 22.1 | 19.4 | 35.3 | top |  |
| 28 | Scout's Medallion (19535) | 20.7 |  |  |  | 20.7 | 21.4 | 20.7 | 26.3 | 25.8 | 24.3 | 33.9 | top |  |
| 30 | Woven Ivy Necklace (19159) | 23.3 |  |  |  | 23.3 | 24.8 | 23.3 | 27.3 | 27.6 | 25.8 | 32.7 | top |  |
| 31 | Lady Maye's Pendant (14558) | 27.3 |  |  |  | 27.3 | 31.7 | 27.3 | 28.9 | 30.1 | 26.5 | 26.4 | top |  |
| 32 | Orb of the Darkmoon (19426) | 25.5 |  |  |  | 25.5 | 28.3 | 25.5 | 25.5 | 27.8 | 24.6 | 24.0 | top |  |
| 33 | Anastari Heirloom (18728) | 20.9 |  |  |  | 20.9 | 28.1 | 20.9 | 21.6 | 24.9 | 20.0 | 18.8 | top |  |
| 34 | Conqueror's Medallion (12059) | 23.1 |  |  |  | 23.1 | 25.0 | 23.1 | 25.3 | 26.4 | 24.2 | 27.8 | top |  |
| 35 | Darkspear Warding Pendant (272072) | 23.4 |  |  |  | 23.4 | 27.7 | 23.4 | 24.4 | 26.6 | 22.1 | 21.3 | top |  |
| 36 | Museum Keeper's Chain (281636) | 22.9 |  |  |  | 22.9 | 26.5 | 22.9 | 23.8 | 25.3 | 22.1 | 21.7 | top |  |
| 37 | Abyssal War Beads (20695) | 22.8 |  |  |  | 22.8 | 26.4 | 22.8 | 22.7 | 25.2 | 21.6 | 20.5 | top |  |
| 38 | Frostwolf Legionnaire's Pendant (19095) | 22.4 |  |  |  | 22.4 | 26.0 | 22.4 | 22.3 | 24.8 | 21.1 | 20.0 | top |  |
| 39 | Barbed Thorn Necklace (18289) | 22.5 |  |  |  | 22.5 | 25.2 | 22.5 | 22.9 | 24.1 | 21.9 | 21.6 | top |  |
| 40 | Emberfury Talisman (12929) | 25.2 |  |  |  | 25.2 | 21.9 | 25.2 | 21.0 | 23.1 | 24.4 | 24.2 | top |  |
| 41 | Beads of Ogre Mojo (22149) | 21.3 |  |  |  | 21.3 | 24.4 | 21.3 | 22.2 | 23.2 | 20.7 | 20.6 | top |  |
| 70 | Lei of Lilies (1315) | 13.2 |  |  |  | 13.2 | 14.7 | 13.2 | 13.3 | 15.3 | 12.3 | 12.1 | unvalued: unmodelled use |  |

## shoulder (41 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 79.1 |  |  |  | 79.1 | 76.8 | 79.1 | 82.7 | 83.1 | 86.1 | 105.7 | top, guide |  |
| 2 | Defiler's Chain Pauldrons (20158) | 76.5 |  |  | 6.3 | 82.8 | 89.1 | 82.8 | 88.7 | 90.0 | 87.3 | 100.3 | top, current |  |
| 3 | Pauldrons of The Five Thunders (227003) | 55.0 |  |  | 4.3 | 59.3 | 98.8 | 59.3 | 55.9 | 59.2 | 57.3 | 53.9 | top |  |
| 4 | Darkspear Pauldrons (272105) | 64.4 |  |  |  | 64.4 | 60.7 | 64.4 | 70.6 | 69.9 | 72.0 | 93.3 | top |  |
| 5 | Spaulders of The Five Thunders (227019) | 83.9 |  |  | 4.3 | 88.2 | 93.3 | 88.2 | 80.5 | 89.4 | 90.6 | 87.1 | top |  |
| 6 | Savage Gladiator Shoulders (277117) | 47.7 |  |  | 5.6 | 53.2 | 92.1 | 53.2 | 49.3 | 53.4 | 51.3 | 47.4 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 66.8 |  |  | 4.7 | 71.5 | 76.0 | 71.5 | 75.5 | 77.0 | 75.5 | 87.0 | top |  |
| 8 | Defiler's Mail Pauldrons (20203) | 73.5 |  |  | 4.7 | 78.2 | 84.8 | 78.2 | 79.0 | 81.7 | 79.4 | 84.2 | top |  |
| 9 | Truestrike Shoulders (12927) | 29.1 |  |  |  | 29.1 | 82.1 | 29.1 | 26.9 | 29.2 | 27.8 | 25.7 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 57.7 |  |  |  | 57.7 | 60.4 | 57.7 | 64.2 | 63.7 | 63.8 | 79.3 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 67.3 |  |  | 3.4 | 70.6 | 76.8 | 70.6 | 72.8 | 74.9 | 72.5 | 79.2 | top |  |
| 12 | Spaulders of Containment (287022) | 74.5 |  |  |  | 74.5 | 78.9 | 74.5 | 66.9 | 76.5 | 76.8 | 73.3 | top |  |
| 13 | Bone Golem Shoulders (18686) | 58.6 |  |  |  | 58.6 | 62.2 | 58.6 | 64.1 | 64.0 | 63.6 | 76.7 | top, guide |  |
| 14 | Hermit's Pauldron (275737) | 30.5 |  |  |  | 30.5 | 75.3 | 30.5 | 26.0 | 27.7 | 29.6 | 27.2 | top |  |
| 15 | Darkspear Shoulderguards (272958) | 64.2 |  |  |  | 64.2 | 72.5 | 64.2 | 61.7 | 64.8 | 62.1 | 58.8 | top |  |
| 16 | Beaststalker's Mantle (16679) | 58.5 |  |  | 3.7 | 62.2 | 67.5 | 62.2 | 63.9 | 66.6 | 63.7 | 69.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Wyrmtongue Shoulders (13358) | 44.9 |  |  |  | 44.9 | 46.1 | 44.9 | 53.5 | 52.5 | 51.7 | 69.3 | top |  |
| 18 | Shadowcraft Spaulders (16708) | 42.3 |  |  | 3.4 | 45.8 | 53.4 | 45.8 | 54.0 | 52.9 | 52.3 | 69.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Naga Scale Spaulders (279829) | 37.4 |  |  |  | 37.4 | 68.7 | 37.4 | 34.2 | 38.0 | 35.4 | 32.2 | top |  |
| 20 | Demondash Spaulders (18320) | 57.3 |  |  |  | 57.3 | 61.4 | 57.3 | 59.6 | 61.3 | 60.4 | 68.5 | top |  |
| 21 | Pauldrons of Elements (16669) | 53.4 |  |  | 4.5 | 57.9 | 68.3 | 57.9 | 55.6 | 59.8 | 56.3 | 53.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Golem Fitted Pauldrons (22212) | 58.0 |  |  |  | 58.0 | 63.2 | 58.0 | 60.8 | 63.0 | 60.3 | 67.7 | top |  |
| 23 | Crystalline Pauldrons (279904) | 61.8 |  |  |  | 61.8 | 66.3 | 61.8 | 55.8 | 61.1 | 59.0 | 55.1 | top |  |
| 24 | Death's Clutch (14503) | 42.7 |  |  |  | 42.7 | 65.9 | 42.7 | 45.8 | 46.4 | 45.2 | 51.9 | top |  |
| 25 | Spaulders of the Unseen (13116) | 42.0 |  |  |  | 42.0 | 42.9 | 42.0 | 50.4 | 48.9 | 48.7 | 65.8 | top |  |
| 26 | Defiler's Epaulets (20176) | 54.2 |  |  | 3.4 | 57.6 | 64.3 | 57.6 | 56.0 | 59.7 | 55.4 | 53.0 | top |  |
| 27 | Masterwork Pauldrons of Agility (10274, suffix 363) | 41.6 |  |  |  | 41.6 | 41.7 | 41.6 | 47.3 | 45.5 | 48.1 | 63.4 | top |  |
| 27 | Masterwork Pauldrons of the Monkey (10274, suffix 622) | 51.7 |  |  |  | 51.7 | 55.7 | 51.7 | 53.9 | 55.8 | 54.2 | 61.6 | top |  |
| 27 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 51.3 |  |  |  | 51.3 | 55.0 | 51.3 | 54.0 | 55.6 | 54.3 | 62.6 | top |  |
| 28 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 41.6 |  |  |  | 41.6 | 41.7 | 41.6 | 47.3 | 45.5 | 48.1 | 63.4 | top |  |
| 29 | Wyrmhide Spaulders (12082) | 12.7 |  |  |  | 12.7 | 63.3 | 12.7 | 10.8 | 11.4 | 12.3 | 11.1 | top |  |
| 30 | Mercurial Pauldrons of Agility (10163, suffix 363) | 41.3 |  |  |  | 41.3 | 41.3 | 41.3 | 47.0 | 45.2 | 47.8 | 63.1 | top |  |
| 31 | Stormshroud Shoulders (15058) | 38.8 |  |  | 1.5 | 40.3 | 40.5 | 40.3 | 45.1 | 54.5 | 52.1 | 63.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Mantle of The Five Thunders (227011) | 51.1 |  |  | 4.3 | 55.4 | 61.3 | 55.4 | 52.2 | 55.7 | 53.3 | 50.3 | top |  |
| 35 | Golden Mantle of the Dawn (19058) | 52.3 |  |  |  | 52.3 | 57.0 | 52.3 | 55.2 | 57.6 | 54.4 | 60.9 | top |  |
| 67 | Wildheart Spaulders (16718) | 35.3 |  |  | 6.6 | 41.9 | 46.5 | 41.9 | 41.5 | 43.4 | 40.7 | 39.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Mantle (16701) | 36.0 |  |  | 4.5 | 40.5 | 46.0 | 40.5 | 40.9 | 43.2 | 39.1 | 37.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Defias Enforcer's Shoulderpads (276741) | 38.4 |  |  |  | 38.4 | 40.0 | 38.4 | 34.3 | 37.4 | 36.7 | 34.9 | unvalued: set not in the sim |  |
| 96 | Magister's Mantle (16689) | 28.0 |  |  | 4.5 | 32.5 | 36.7 | 32.5 | 33.3 | 34.0 | 31.8 | 31.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Mantle (16695) | 23.5 |  |  | 4.5 | 28.0 | 31.0 | 28.0 | 28.7 | 29.2 | 27.4 | 27.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Twilight Cultist Mantle (20406) | 5.2 |  |  |  | 5.2 | 5.7 | 5.2 | 4.3 | 4.6 | 5.0 | 4.4 | unvalued: set not in the sim |  |

## back (44 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 30.3 |  |  |  | 30.3 | 32.4 | 30.3 | 48.0 | 53.0 | 49.1 | 74.9 | top, current |  |
| 2 | Stalwart Cloak (272415) | 28.6 |  |  |  | 28.6 | 65.8 | 28.6 | 26.9 | 30.0 | 26.9 | 24.6 | top |  |
| 3 | Howler's Furs (272414) | 20.1 |  |  |  | 20.1 | 55.5 | 20.1 | 19.0 | 20.5 | 19.2 | 18.2 | top |  |
| 4 | Arcanoweave Cloak (272411) | 16.4 |  |  |  | 16.4 | 51.0 | 16.4 | 16.2 | 16.4 | 16.2 | 16.0 | top |  |
| 5 | Redoubt Cloak (18495) | 31.1 |  |  |  | 31.1 | 35.6 | 31.1 | 40.7 | 36.8 | 38.7 | 49.3 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 29.6 |  |  |  | 29.6 | 30.5 | 29.6 | 36.3 | 35.6 | 34.3 | 46.9 | top |  |
| 7 | Cloak of the Tidemistress (276737) | 24.7 |  |  |  | 24.7 | 45.0 | 24.7 | 23.4 | 26.2 | 23.3 | 21.3 | top |  |
| 8 | Stoneskin Gargoyle Cape (13397) | 36.2 |  |  |  | 36.2 | 39.5 | 36.2 | 38.4 | 40.1 | 37.7 | 42.5 | top, guide |  |
| 9 | Pale Moon Cloak (18734) | 27.0 |  |  |  | 27.0 | 40.7 | 27.0 | 27.5 | 30.3 | 26.7 | 24.4 | top |  |
| 10 | Blisterbane Wrap (12552) | 23.2 |  |  |  | 23.2 | 23.1 | 23.2 | 30.1 | 28.9 | 28.4 | 40.1 | top |  |
| 11 | Predator's Shroud (287044) | 31.6 |  |  |  | 31.6 | 34.4 | 31.6 | 35.1 | 36.3 | 33.5 | 39.7 | top |  |
| 12 | Cape of the Black Baron (13340) | 21.9 |  |  |  | 21.9 | 21.0 | 21.9 | 27.7 | 25.6 | 27.1 | 39.4 | top |  |
| 13 | Cloak of Flames (3475) | 4.6 |  |  |  | 4.6 | 37.9 | 4.6 | 3.7 | 4.0 | 4.8 | 4.0 | top |  |
| 14 | Cloak of Warding (18413) | 25.3 |  |  |  | 25.3 | 27.5 | 25.3 | 29.2 | 25.6 | 31.0 | 37.4 | top |  |
| 15 | The Emperor's New Cape (11930) | 30.8 |  |  |  | 30.8 | 34.0 | 30.8 | 34.0 | 35.8 | 32.1 | 37.3 | top, guide |  |
| 16 | Shroud of Arcane Mastery (22330) | 25.8 |  |  |  | 25.8 | 36.9 | 25.8 | 27.1 | 30.1 | 25.6 | 24.6 | top |  |
| 17 | Blackveil Cape (11626) | 19.1 |  |  |  | 19.1 | 18.0 | 19.1 | 24.7 | 22.8 | 24.1 | 35.7 | top |  |
| 18 | Dark Phantom Cape (13122) | 17.4 |  |  |  | 17.4 | 16.0 | 17.4 | 23.6 | 21.6 | 22.5 | 35.1 | top |  |
| 19 | Master's Cloak of the Defender (10249, suffix 990424) | 25.1 |  |  |  | 25.1 | 28.5 | 25.1 | 30.4 | 28.7 | 29.2 | 34.9 | top |  |
| 19 | Master's Cloak of the Monkey (10249, suffix 611) | 24.9 |  |  |  | 24.9 | 26.5 | 24.9 | 29.0 | 29.4 | 27.4 | 34.8 | top |  |
| 20 | Adventurer's Cape of the Defender (10258, suffix 990424) | 25.1 |  |  |  | 25.1 | 28.5 | 25.1 | 30.4 | 28.7 | 29.2 | 34.9 | top |  |
| 21 | Masterwork Cape of the Defender (10267, suffix 990424) | 25.1 |  |  |  | 25.1 | 28.5 | 25.1 | 30.4 | 28.7 | 29.2 | 34.9 | top |  |
| 21 | Masterwork Cape of the Monkey (10267, suffix 611) | 24.9 |  |  |  | 24.9 | 26.5 | 24.9 | 29.0 | 29.4 | 27.4 | 34.8 | top |  |
| 22 | Supreme Cape of the Defender (15437, suffix 990424) | 25.1 |  |  |  | 25.1 | 28.5 | 25.1 | 30.4 | 28.7 | 29.2 | 34.9 | top |  |
| 22 | Supreme Cape of the Monkey (15437, suffix 611) | 24.9 |  |  |  | 24.9 | 26.5 | 24.9 | 29.0 | 29.4 | 27.4 | 34.8 | top |  |
| 23 | Bloodmoon Cloak (12967) | 29.0 |  |  |  | 29.0 | 33.7 | 29.0 | 32.7 | 33.0 | 31.0 | 34.7 | top |  |
| 24 | Mighty Cloak of Agility (10148, suffix 267) | 16.9 |  |  |  | 16.9 | 15.8 | 16.9 | 23.2 | 21.1 | 22.1 | 34.5 | top |  |
| 24 | Mighty Cloak of the Defender (10148, suffix 990244) | 23.3 |  |  |  | 23.3 | 26.4 | 23.3 | 28.5 | 26.7 | 27.4 | 33.2 | top |  |
| 25 | Mercurial Cloak of Agility (10159, suffix 267) | 16.9 |  |  |  | 16.9 | 15.8 | 16.9 | 23.2 | 21.1 | 22.1 | 34.5 | top |  |
| 25 | Mercurial Cloak of the Defender (10159, suffix 990244) | 23.3 |  |  |  | 23.3 | 26.4 | 23.3 | 28.5 | 26.7 | 27.4 | 33.2 | top |  |
| 25 | Mercurial Cloak of the Monkey (10159, suffix 610) | 23.9 |  |  |  | 23.9 | 25.6 | 23.9 | 27.5 | 28.1 | 26.1 | 32.6 | top |  |
| 26 | Triumphant Cloak of Agility (15681, suffix 267) | 16.9 |  |  |  | 16.9 | 15.8 | 16.9 | 23.2 | 21.1 | 22.1 | 34.5 | top |  |
| 26 | Triumphant Cloak of the Defender (15681, suffix 990244) | 23.3 |  |  |  | 23.3 | 26.4 | 23.3 | 28.5 | 26.7 | 27.4 | 33.2 | top |  |
| 27 | Chromatic Cloak (18509) | 33.8 |  |  |  | 33.8 | 31.7 | 33.8 | 30.3 | 33.6 | 33.6 | 31.5 | top |  |
| 28 | Deathguard's Cloak (20068) | 29.9 |  |  |  | 29.9 | 32.6 | 29.9 | 31.0 | 32.3 | 30.6 | 33.5 | top |  |
| 30 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 23.3 |  |  |  | 23.3 | 26.4 | 23.3 | 28.5 | 26.7 | 27.4 | 33.2 | top |  |
| 31 | Eternal Cloak of the Defender (14331, suffix 990244) | 23.3 |  |  |  | 23.3 | 26.4 | 23.3 | 28.5 | 26.7 | 27.4 | 33.2 | top |  |
| 35 | Phantasmal Cloak (18689) | 29.4 |  |  |  | 29.4 | 33.1 | 29.4 | 27.5 | 29.9 | 28.4 | 26.4 | top |  |
| 46 | Regal Direhorn Drape (280045) | 27.8 |  |  |  | 27.8 | 31.2 | 27.8 | 26.9 | 29.1 | 26.7 | 25.4 | top |  |
| 47 | Hide of the Wild (18510) | 26.4 |  |  |  | 26.4 | 29.9 | 26.4 | 26.4 | 27.9 | 25.5 | 24.7 | top |  |
| 48 | Armswake Cloak (13203) | 25.8 |  |  |  | 25.8 | 29.7 | 25.8 | 25.1 | 27.9 | 24.4 | 22.9 | top |  |
| 49 | Graverot Cape (11677) | 25.9 |  |  |  | 25.9 | 29.7 | 25.9 | 24.9 | 28.0 | 24.3 | 22.5 | top |  |
| 50 | Horseman's Unyielding Shroud (284100) | 25.8 |  |  |  | 25.8 | 29.4 | 25.8 | 24.9 | 27.3 | 24.6 | 23.2 | top |  |
| 51 | Nightfall Drape (12465) | 25.4 |  |  |  | 25.4 | 29.2 | 25.4 | 25.0 | 27.7 | 24.1 | 22.6 | top |  |

## chest (45 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Furbolg Rib Protector (280084) | 66.8 |  |  |  | 66.8 | 120.6 | 66.8 | 71.0 | 72.4 | 71.4 | 83.9 | top, guide |  |
| 2 | Onyxia Scale Breastplate (15141) | 108.0 |  |  |  | 108.0 | 110.0 | 108.0 | 103.0 | 106.8 | 110.5 | 117.6 | top, current |  |
| 3 | Breastplate of Bloodthirst (12757) | 75.9 |  |  |  | 75.9 | 112.5 | 75.9 | 85.9 | 85.9 | 84.2 | 105.5 | top |  |
| 4 | Savage Gladiator Chain (11726) | 93.4 |  |  | 5.6 | 99.0 | 97.4 | 99.0 | 93.4 | 97.3 | 100.9 | 108.6 | top, guide |  |
| 5 | Dawn Armor (252483) | 62.1 |  |  |  | 62.1 | 88.1 | 62.1 | 72.0 | 68.1 | 74.2 | 104.5 | top |  |
| 6 | Beaststalker's Tunic (16674) | 82.2 |  |  | 3.7 | 85.9 | 91.6 | 85.9 | 90.8 | 92.1 | 90.9 | 104.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Ogre Forged Hauberk (18530) | 86.4 |  |  |  | 86.4 | 86.3 | 86.4 | 86.5 | 88.0 | 90.9 | 104.1 | top, guide |  |
| 8 | Chain of The Five Thunders (227024) | 92.8 |  |  | 4.3 | 97.1 | 101.5 | 97.1 | 88.2 | 93.4 | 94.4 | 90.2 | top |  |
| 9 | Vest of The Five Thunders (227004) | 78.9 |  |  | 4.3 | 83.2 | 101.4 | 83.2 | 80.7 | 86.7 | 81.7 | 77.6 | top |  |
| 10 | Cutthroat Chestguard (276739) | 60.5 |  |  |  | 60.5 | 100.9 | 60.5 | 55.3 | 60.5 | 57.6 | 52.8 | top |  |
| 11 | Robes of Dark Summons (280057) | 35.8 |  |  |  | 35.8 | 99.7 | 35.8 | 34.6 | 37.7 | 34.3 | 32.4 | top |  |
| 12 | Songbird Blouse (13378) | 66.1 |  |  |  | 66.1 | 72.4 | 66.1 | 78.1 | 74.4 | 76.6 | 93.9 | top |  |
| 13 | Scales of the Devourer (282027) | 83.0 |  |  |  | 83.0 | 89.4 | 83.0 | 83.4 | 86.5 | 85.5 | 92.3 | top |  |
| 14 | Bloodmail Hauberk (14611) | 64.9 |  |  | 5.6 | 70.5 | 79.1 | 70.5 | 76.3 | 86.4 | 81.9 | 90.2 | top |  |
| 15 | Vest of Elements (16666) | 73.3 |  |  | 4.5 | 77.8 | 90.1 | 77.8 | 74.3 | 78.9 | 75.8 | 71.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Tunic of The Five Thunders (227016) | 81.3 |  |  | 4.3 | 85.6 | 88.5 | 85.6 | 77.1 | 82.5 | 82.4 | 78.9 | top |  |
| 17 | Breastplate of the Chosen (13090) | 77.2 |  |  |  | 77.2 | 83.0 | 77.2 | 78.8 | 80.9 | 80.1 | 88.0 | top |  |
| 18 | Masterwork Breastplate of Agility (10266, suffix 371) | 57.3 |  |  |  | 57.3 | 57.3 | 57.3 | 65.1 | 62.7 | 66.3 | 87.4 | top |  |
| 18 | Masterwork Breastplate of the Beast (10266, suffix 990594) | 72.1 |  |  |  | 72.1 | 78.7 | 72.1 | 72.2 | 75.9 | 73.5 | 78.6 | top |  |
| 18 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 71.7 |  |  |  | 71.7 | 77.0 | 71.7 | 75.3 | 77.6 | 75.6 | 86.8 | top |  |
| 19 | Triumphant Chestpiece of Agility (15680, suffix 371) | 57.3 |  |  |  | 57.3 | 57.3 | 57.3 | 65.1 | 62.7 | 66.3 | 87.4 | top |  |
| 19 | Triumphant Chestpiece of the Beast (15680, suffix 990594) | 72.1 |  |  |  | 72.1 | 78.7 | 72.1 | 72.2 | 75.9 | 73.5 | 78.6 | top |  |
| 19 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 71.7 |  |  |  | 71.7 | 77.0 | 71.7 | 75.3 | 77.6 | 75.6 | 86.8 | top |  |
| 20 | Shadowcraft Tunic (16721) | 55.9 |  |  | 3.4 | 59.4 | 87.1 | 59.4 | 68.7 | 68.2 | 66.8 | 86.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Mercurial Breastplate of Agility (10157, suffix 371) | 56.8 |  |  |  | 56.8 | 56.8 | 56.8 | 64.7 | 62.3 | 65.9 | 87.1 | top |  |
| 21 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 71.2 |  |  |  | 71.2 | 76.5 | 71.2 | 74.9 | 77.2 | 75.1 | 86.4 | top |  |
| 22 | Hyena Hide Jerkin (18478) | 52.0 |  |  |  | 52.0 | 55.4 | 52.0 | 66.6 | 60.7 | 64.6 | 87.0 | top |  |
| 23 | Royal Decorated Armor (11820) | 77.9 |  |  |  | 77.9 | 85.7 | 77.9 | 78.3 | 82.8 | 79.0 | 83.7 | top |  |
| 24 | Magnificent Breastplate of Agility (15669, suffix 370) | 55.0 |  |  |  | 55.0 | 55.0 | 55.0 | 62.6 | 60.3 | 63.7 | 84.2 | top |  |
| 24 | Magnificent Breastplate of the Beast (15669, suffix 990574) | 68.6 |  |  |  | 68.6 | 75.0 | 68.6 | 68.5 | 72.1 | 69.8 | 74.2 | top |  |
| 24 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 68.2 |  |  |  | 68.2 | 73.3 | 68.2 | 71.6 | 73.8 | 71.9 | 82.4 | top |  |
| 25 | Impenetrable Breastplate of Agility (15660, suffix 370) | 54.6 |  |  |  | 54.6 | 54.6 | 54.6 | 62.3 | 59.9 | 63.3 | 83.8 | top |  |
| 25 | Impenetrable Breastplate of the Beast (15660, suffix 990574) | 68.1 |  |  |  | 68.1 | 74.5 | 68.1 | 68.2 | 71.7 | 69.4 | 73.9 | top |  |
| 25 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 67.7 |  |  |  | 67.7 | 72.8 | 67.7 | 71.2 | 73.4 | 71.4 | 82.1 | top |  |
| 26 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 68.9 |  |  |  | 68.9 | 73.9 | 68.9 | 71.8 | 73.8 | 72.4 | 82.4 | top |  |
| 36 | Defias Enforcer's Chest (287020) | 54.0 |  |  |  | 54.0 | 55.9 | 54.0 | 61.3 | 60.7 | 60.7 | 77.0 | unvalued: set not in the sim |  |
| 66 | Stormshroud Armor (15056) | 39.3 |  |  | 1.5 | 40.8 | 33.5 | 40.8 | 40.8 | 49.0 | 53.1 | 65.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 68 | Dreadmist Robe (16700) | 46.9 |  |  | 4.5 | 51.4 | 63.9 | 51.4 | 52.8 | 57.3 | 50.0 | 48.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Vest (16706) | 44.7 |  |  | 6.6 | 51.3 | 56.7 | 51.3 | 50.4 | 53.4 | 49.6 | 48.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dragonscale Breastplate (8367) | 47.5 |  |  |  | 47.5 | 53.5 | 47.5 | 44.3 | 48.6 | 46.2 | 41.6 | unvalued: unmodelled use |  |
| 96 | The Postmaster's Tunic (13388) | 43.5 |  |  | 4.1 | 47.6 | 53.2 | 47.6 | 48.0 | 50.4 | 46.2 | 45.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 101 | Cadaverous Armor (14637) | 41.1 |  |  | 1.4 | 42.5 | 47.4 | 42.5 | 44.3 | 49.8 | 47.9 | 51.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 110 | Devout Robe (16690) | 40.2 |  |  | 4.5 | 44.7 | 50.1 | 44.7 | 45.4 | 47.6 | 43.2 | 42.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Robes (16688) | 39.4 |  |  | 4.5 | 43.9 | 49.2 | 43.9 | 44.8 | 46.2 | 42.8 | 42.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Twilight Cultist Robe (20407) | 6.9 |  |  |  | 6.9 | 7.5 | 6.9 | 5.7 | 6.2 | 6.6 | 5.8 | unvalued: set not in the sim |  |

## wrist (40 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Time-Forgotten Bindings (287041) | 30.2 |  |  |  | 30.2 | 67.2 | 30.2 | 28.0 | 31.2 | 28.5 | 26.1 | top |  |
| 2 | Blackmist Armguards (12966) | 28.1 |  |  |  | 28.1 | 65.2 | 28.1 | 27.8 | 30.8 | 27.3 | 24.9 | top |  |
| 3 | Slashclaw Bracers (13211) | 29.3 |  |  |  | 29.3 | 64.1 | 29.3 | 30.3 | 31.4 | 30.7 | 34.8 | top, guide |  |
| 4 | Forest Stalker's Bracers (19587) | 39.9 |  |  |  | 39.9 | 40.8 | 39.9 | 47.0 | 45.9 | 45.9 | 60.6 | top, current |  |
| 5 | Beaststalker's Bindings (16681) | 36.7 |  |  | 3.7 | 40.3 | 41.9 | 40.3 | 45.0 | 44.9 | 44.4 | 55.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Forest Stalker's Bracers (19589) | 34.9 |  |  |  | 34.9 | 35.7 | 34.9 | 41.3 | 40.3 | 40.3 | 53.5 | top |  |
| 7 | Bindings of The Five Thunders (227001) | 37.9 |  |  | 4.3 | 42.2 | 52.3 | 42.2 | 41.3 | 44.5 | 41.5 | 39.4 | top |  |
| 8 | Magistrate's Cuffs (18726) | 33.6 |  |  |  | 33.6 | 38.3 | 33.6 | 42.8 | 39.0 | 41.1 | 51.4 | top |  |
| 9 | Bands of The Five Thunders (227017) | 40.6 |  |  | 4.3 | 44.9 | 49.8 | 44.9 | 42.9 | 45.3 | 43.7 | 41.5 | top |  |
| 10 | Shadowcraft Bracers (16710) | 28.5 |  |  | 3.4 | 32.0 | 32.7 | 32.0 | 37.8 | 37.1 | 36.4 | 48.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Blackmaw Bindings (287030) | 31.9 |  |  |  | 31.9 | 31.8 | 31.9 | 35.8 | 34.8 | 36.3 | 46.9 | top |  |
| 12 | Bindings of Elements (16671) | 28.9 |  |  | 4.5 | 33.4 | 46.6 | 33.4 | 31.9 | 33.9 | 32.3 | 30.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Satyrhide Armbands (270125) | 30.3 |  |  |  | 30.3 | 31.0 | 30.3 | 35.1 | 33.5 | 34.7 | 45.4 | top |  |
| 14 | Marksman Bands (18296) | 33.8 |  |  |  | 33.8 | 35.6 | 33.8 | 37.1 | 37.5 | 36.8 | 45.0 | top |  |
| 15 | Rubicund Armguards (11679) | 38.8 |  |  |  | 38.8 | 42.6 | 38.8 | 40.7 | 42.5 | 39.9 | 44.3 | top, guide |  |
| 16 | Malefic Bracers (18700) | 34.1 |  |  |  | 34.1 | 37.9 | 34.1 | 38.8 | 39.1 | 37.1 | 43.8 | top |  |
| 17 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 34.9 |  |  |  | 34.9 | 37.2 | 34.9 | 37.0 | 38.1 | 37.5 | 43.3 | top |  |
| 18 | Deepfury Bracers (13120) | 26.5 |  |  |  | 26.5 | 26.6 | 26.5 | 32.2 | 31.0 | 31.4 | 43.2 | top |  |
| 19 | Masterwork Bracers of the Beast (10265, suffix 990420) | 34.3 |  |  |  | 34.3 | 37.5 | 34.3 | 34.9 | 36.6 | 35.1 | 37.9 | top |  |
| 19 | Masterwork Bracers of the Monkey (10265, suffix 611) | 34.3 |  |  |  | 34.3 | 36.9 | 34.3 | 36.8 | 37.8 | 36.5 | 42.8 | top |  |
| 20 | Demon Howl Wristguards (18394) | 37.5 |  |  |  | 37.5 | 42.7 | 37.5 | 35.1 | 38.9 | 35.5 | 32.5 | top |  |
| 21 | Lordly Armguards (13135) | 37.0 |  |  |  | 37.0 | 39.8 | 37.0 | 38.3 | 39.4 | 38.5 | 42.7 | top |  |
| 22 | Windtalker's Wristguards (19582) | 38.7 |  |  |  | 38.7 | 42.7 | 38.7 | 36.0 | 38.2 | 37.4 | 35.4 | top |  |
| 23 | Triumphant Bracers of the Monkey (15679, suffix 611) | 34.2 |  |  |  | 34.2 | 36.7 | 34.2 | 36.7 | 37.7 | 36.4 | 42.7 | top |  |
| 24 | Mercurial Bracers of Agility (10156, suffix 267) | 26.2 |  |  |  | 26.2 | 25.9 | 26.2 | 30.8 | 29.3 | 31.0 | 42.3 | top |  |
| 24 | Mercurial Bracers of the Beast (10156, suffix 990420) | 34.0 |  |  |  | 34.0 | 37.1 | 34.0 | 34.6 | 36.3 | 34.8 | 37.6 | top |  |
| 24 | Mercurial Bracers of the Monkey (10156, suffix 610) | 33.1 |  |  |  | 33.1 | 35.7 | 33.1 | 35.2 | 36.3 | 34.9 | 40.4 | top |  |
| 24 | Mercurial Bracers of the Monkey (10156, suffix 609) | 32.8 |  |  |  | 32.8 | 35.0 | 32.8 | 35.3 | 36.1 | 35.0 | 41.4 | top |  |
| 25 | Magnificent Bracers of Agility (15668, suffix 267) | 25.8 |  |  |  | 25.8 | 25.5 | 25.8 | 30.5 | 29.0 | 30.6 | 42.0 | top |  |
| 26 | Wristguards of Renown (22204) | 32.2 |  |  |  | 32.2 | 34.3 | 32.2 | 35.5 | 36.1 | 34.9 | 41.9 | top |  |
| 27 | Bracers of the Eclipse (18375) | 32.1 |  |  |  | 32.1 | 34.0 | 32.1 | 35.2 | 35.6 | 34.6 | 41.7 | top |  |
| 28 | Yeti Hide Bracers (19113) | 34.7 |  |  |  | 34.7 | 37.9 | 34.7 | 37.1 | 38.7 | 36.2 | 41.2 | top |  |
| 29 | Bracers of The Five Thunders (227009) | 32.9 |  |  | 4.3 | 37.2 | 40.9 | 37.2 | 35.5 | 37.8 | 36.0 | 34.3 | top |  |
| 31 | Shamanic Wristguards (280069) | 35.6 |  |  |  | 35.6 | 40.2 | 35.6 | 34.0 | 36.8 | 34.0 | 32.0 | top |  |
| 33 | Seascale Bracers (276736) | 30.8 |  |  |  | 30.8 | 39.7 | 30.8 | 29.6 | 32.9 | 30.3 | 28.1 | top |  |
| 37 | Brazecore Armguards (13179) | 35.2 |  |  |  | 35.2 | 38.9 | 35.2 | 33.3 | 35.7 | 33.8 | 32.0 | top |  |
| 67 | Dreadmist Bracers (16703) | 23.7 |  |  | 4.5 | 28.2 | 31.7 | 28.2 | 28.7 | 30.3 | 27.2 | 26.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Bindings (16683) | 19.5 |  |  | 4.5 | 24.0 | 30.4 | 24.0 | 25.2 | 26.8 | 23.8 | 23.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Wildheart Bracers (16714) | 17.6 |  |  | 6.6 | 24.2 | 26.3 | 24.2 | 24.1 | 24.0 | 24.1 | 23.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Bracers (16697) | 18.3 |  |  | 4.5 | 22.8 | 25.1 | 22.8 | 23.0 | 24.3 | 22.1 | 21.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1738 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Voone's Vice Grips (13963) | 46.4 |  |  |  | 46.4 | 100.3 | 46.4 | 47.4 | 49.8 | 47.6 | 51.8 | top, guide |  |
| 2 | Gauntlets of The Five Thunders (227006) | 48.4 |  |  | 4.3 | 52.6 | 91.5 | 52.6 | 50.5 | 53.6 | 50.8 | 48.4 | top |  |
| 3 | Skyfury Gauntlets (20133) | 56.4 |  |  |  | 56.4 | 89.6 | 56.4 | 48.7 | 52.9 | 54.1 | 51.3 | top |  |
| 4 | Raider Gloves (272099) | 59.1 |  |  |  | 59.1 | 61.1 | 59.1 | 69.3 | 68.4 | 67.2 | 87.8 | top, current | yes |
| 5 | Quickdraw Gloves (18377) | 45.9 |  |  |  | 45.9 | 50.7 | 45.9 | 63.9 | 60.9 | 63.6 | 87.2 | top |  |
| 6 | Storm Gauntlets (12632) | 37.6 | 7.9 |  |  | 45.4 | 82.4 | 45.4 | 42.1 | 44.7 | 44.1 | 41.3 | top |  |
| 7 | Raider Handguards (272101) | 69.3 |  |  |  | 69.3 | 78.1 | 69.3 | 65.6 | 69.7 | 66.8 | 62.6 | top |  |
| 8 | Gauntlets of Deftness (22410) | 59.4 |  |  |  | 59.4 | 62.7 | 59.4 | 64.6 | 64.8 | 64.6 | 78.1 | top, guide |  |
| 9 | Raider Gloves (272100) | 49.9 |  |  |  | 49.9 | 51.5 | 49.9 | 58.6 | 57.7 | 57.0 | 74.6 | top |  |
| 10 | Darkspinner Claws (13532) | 39.3 |  |  |  | 39.3 | 74.0 | 39.3 | 38.0 | 41.8 | 38.1 | 34.5 | top |  |
| 11 | Desertstalkers's Gauntlets (20713) | 58.5 |  |  |  | 58.5 | 63.2 | 58.5 | 63.3 | 64.4 | 62.1 | 72.5 | top |  |
| 12 | Plaguebat Fur Gloves (18744) | 47.2 |  |  |  | 47.2 | 50.9 | 47.2 | 58.6 | 56.4 | 56.0 | 71.0 | top |  |
| 13 | Gauntlets of Elements (16672) | 33.3 |  |  | 4.5 | 37.8 | 70.6 | 37.8 | 35.3 | 37.3 | 36.7 | 35.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Grimm's Packing Gloves (276395) | 29.3 |  |  |  | 29.3 | 67.3 | 29.3 | 28.9 | 32.5 | 27.5 | 25.4 | top |  |
| 15 | Gauntlets of Accuracy (18349) | 34.4 |  |  |  | 34.4 | 67.2 | 34.4 | 37.8 | 37.0 | 38.9 | 49.8 | top |  |
| 16 | Dreadmist Wraps (16705) | 25.8 |  |  | 4.5 | 30.3 | 66.9 | 30.3 | 30.5 | 32.9 | 29.0 | 28.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Beaststalker's Gloves (16676) | 49.9 |  |  | 3.7 | 53.6 | 56.8 | 53.6 | 57.6 | 58.2 | 56.9 | 66.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Compound Gloves (287018) | 28.5 |  |  |  | 28.5 | 65.6 | 28.5 | 27.9 | 30.8 | 27.0 | 25.4 | top |  |
| 19 | Savage Gladiator Grips (11730) | 52.5 |  |  | 5.6 | 58.0 | 63.3 | 58.0 | 59.9 | 61.7 | 59.4 | 64.2 | top |  |
| 20 | Raider Handguards (272102) | 57.0 |  |  |  | 57.0 | 64.2 | 57.0 | 53.8 | 57.2 | 54.9 | 51.4 | top |  |
| 21 | Fists of The Five Thunders (227022) | 58.1 |  |  | 4.3 | 62.4 | 62.8 | 62.4 | 55.6 | 58.8 | 60.6 | 58.5 | top |  |
| 22 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 49.7 |  |  |  | 49.7 | 53.5 | 49.7 | 53.1 | 54.7 | 52.6 | 61.3 | top |  |
| 22 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 49.4 |  |  |  | 49.4 | 52.8 | 49.4 | 53.2 | 54.5 | 52.7 | 62.4 | top |  |
| 23 | Scalegut Clenchers (275616) | 53.2 |  |  |  | 53.2 | 58.3 | 53.2 | 55.4 | 58.2 | 54.6 | 60.6 | top, guide |  |
| 24 | Wastewalker's Gauntlets (20712) | 52.2 |  |  |  | 52.2 | 56.0 | 52.2 | 53.8 | 55.1 | 54.3 | 60.3 | top |  |
| 25 | Bloodmail Gauntlets (14615) | 54.5 |  |  | 5.6 | 60.1 | 60.3 | 60.1 | 53.2 | 56.4 | 58.4 | 56.2 | top |  |
| 26 | Masterwork Gauntlets of Agility (10268, suffix 363) | 37.8 |  |  |  | 37.8 | 37.5 | 37.8 | 44.1 | 42.1 | 44.4 | 60.2 | top |  |
| 26 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 47.5 |  |  |  | 47.5 | 50.8 | 47.5 | 50.8 | 52.1 | 50.6 | 59.4 | top |  |
| 26 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 47.8 |  |  |  | 47.8 | 51.5 | 47.8 | 50.7 | 52.3 | 50.5 | 58.4 | top |  |
| 27 | Triumphant Gauntlets of Agility (15682, suffix 363) | 37.8 |  |  |  | 37.8 | 37.5 | 37.8 | 44.1 | 42.1 | 44.4 | 60.2 | top |  |
| 27 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 47.5 |  |  |  | 47.5 | 50.8 | 47.5 | 50.8 | 52.1 | 50.6 | 59.4 | top |  |
| 28 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 46.9 |  |  |  | 46.9 | 50.2 | 46.9 | 50.4 | 51.6 | 50.1 | 58.9 | top |  |
| 29 | Edgemaster's Handguards (14551) | 48.4 |  | 6.5 |  | 54.9 | 55.4 | 54.9 | 47.9 | 54.8 | 58.4 | 56.3 | top |  |
| 30 | Albinofur Grips (280026) | 53.7 |  | -4.3 |  | 49.4 | 54.3 | 49.4 | 51.6 | 54.2 | 51.3 | 57.8 | top |  |
| 31 | Timbermaw Brawlers (19049) | 43.2 |  |  |  | 43.2 | 45.1 | 43.2 | 47.4 | 47.3 | 47.6 | 57.7 | top |  |
| 32 | Magnificent Gauntlets of Agility (15672, suffix 362) | 36.1 |  |  |  | 36.1 | 35.8 | 36.1 | 42.1 | 40.2 | 42.4 | 57.4 | top |  |
| 33 | Shadowcraft Gloves (16712) | 39.2 |  |  | 3.4 | 42.7 | 44.1 | 42.7 | 47.3 | 47.6 | 46.6 | 57.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Handguards of Savagery (22343) | 49.4 |  |  |  | 49.4 | 55.5 | 49.4 | 46.2 | 49.3 | 47.5 | 44.4 | top |  |
| 38 | Stonerender Gauntlets (17007) | 49.8 |  |  |  | 49.8 | 55.3 | 49.8 | 46.7 | 49.5 | 48.7 | 45.8 | top |  |
| 41 | Gordok's Gauntlets (18367) | 54.7 |  |  |  | 54.7 | 55.0 | 54.7 | 48.2 | 51.5 | 52.7 | 50.6 | top |  |
| 46 | Stormshroud Gloves (21278) | 21.8 |  |  | 1.5 | 23.2 | 52.1 | 23.2 | 17.5 | 18.8 | 22.5 | 22.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Grasp of The Five Thunders (227014) | 42.8 |  |  | 4.3 | 47.1 | 51.6 | 47.1 | 44.7 | 47.7 | 45.5 | 43.4 | set partner |  |
| 98 | Cadaverous Gloves (14640) | 32.9 |  |  | 1.4 | 34.3 | 37.8 | 34.3 | 31.6 | 33.8 | 33.1 | 31.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | Magister's Gloves (16684) | 25.8 |  |  | 4.5 | 30.3 | 33.3 | 30.3 | 30.7 | 32.2 | 29.4 | 29.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Gloves (16692) | 22.9 |  |  | 4.5 | 27.4 | 30.0 | 27.4 | 27.6 | 29.2 | 26.6 | 26.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Wildheart Gloves (16717) | 17.0 |  |  | 6.6 | 23.6 | 24.5 | 23.6 | 22.7 | 23.5 | 23.2 | 23.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (44 of 1591 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 49.0 |  |  |  | 49.0 | 53.3 | 49.0 | 64.4 | 71.0 | 66.9 | 90.9 | top, current |  |
| 2 | Girdle of The Five Thunders (227018) | 47.0 |  |  | 4.3 | 51.3 | 90.0 | 51.3 | 48.7 | 51.4 | 49.9 | 47.1 | top |  |
| 3 | Vosh'gajin's Strand (13962) | 36.0 |  |  |  | 36.0 | 35.2 | 36.0 | 49.8 | 52.2 | 56.1 | 78.2 | top |  |
| 4 | Veilpiercer Girdle (280070) | 43.4 |  |  |  | 43.4 | 46.9 | 43.4 | 58.7 | 51.8 | 56.4 | 77.1 | top |  |
| 5 | Marksman's Girdle (22232) | 37.5 |  |  |  | 37.5 | 69.7 | 37.5 | 43.8 | 41.8 | 44.2 | 60.2 | top |  |
| 6 | Bloodmail Belt (14614) | 52.5 |  |  | 5.6 | 58.1 | 62.2 | 58.1 | 61.0 | 61.8 | 61.0 | 68.6 | top |  |
| 7 | Warpwood Binding (18393) | 55.8 |  |  |  | 55.8 | 53.8 | 55.8 | 55.2 | 56.3 | 58.6 | 67.8 | top, guide |  |
| 8 | Sash of the Grand Hunt (22207) | 51.6 |  |  |  | 51.6 | 55.5 | 51.6 | 56.0 | 57.0 | 55.0 | 64.9 | top |  |
| 9 | Ban'thok Sash (11662) | 27.3 |  |  |  | 27.3 | 64.2 | 27.3 | 27.5 | 29.3 | 26.3 | 25.5 | top |  |
| 10 | Nagmara's Whipping Belt (11866) | 40.0 |  |  |  | 40.0 | 45.0 | 40.0 | 51.6 | 45.8 | 50.4 | 64.0 | top |  |
| 11 | Belt of the Trickster (22325) | 39.6 |  |  |  | 39.6 | 40.4 | 39.6 | 48.3 | 47.0 | 46.3 | 63.4 | top |  |
| 12 | Clutch of Andros (13956) | 26.0 |  |  |  | 26.0 | 63.4 | 26.0 | 26.9 | 28.2 | 24.9 | 24.3 | top |  |
| 13 | Scalegut Belt (275617) | 51.6 |  |  |  | 51.6 | 55.8 | 51.6 | 55.5 | 57.4 | 54.3 | 63.3 | top, guide |  |
| 14 | Cord of The Five Thunders (227008) | 56.1 |  |  | 4.3 | 60.3 | 60.9 | 60.3 | 54.2 | 57.4 | 58.3 | 56.5 | top |  |
| 15 | Stormseeker's Girdle (272399) | 53.0 |  |  |  | 53.0 | 60.0 | 53.0 | 51.7 | 54.2 | 51.3 | 49.0 | top |  |
| 16 | Dinosaur Hide Belt (287040) | 50.7 |  |  |  | 50.7 | 55.3 | 50.7 | 53.4 | 55.8 | 52.7 | 59.6 | top |  |
| 17 | Frostwolf Mail Belt (19088) | 49.3 |  |  |  | 49.3 | 53.6 | 49.3 | 52.8 | 53.8 | 51.8 | 59.5 | top, guide |  |
| 18 | Foresight Girdle of the Monkey (13387, suffix 622) | 47.1 |  |  |  | 47.1 | 50.7 | 47.1 | 50.1 | 51.7 | 49.8 | 57.8 | top |  |
| 18 | Foresight Girdle of the Monkey (13387, suffix 621) | 46.8 |  |  |  | 46.8 | 50.0 | 46.8 | 50.2 | 51.5 | 49.9 | 58.8 | top |  |
| 19 | Windseeker's Belt (272410) | 52.7 |  |  |  | 52.7 | 57.8 | 52.7 | 48.7 | 51.8 | 51.6 | 48.4 | top |  |
| 20 | Masterwork Girdle of the Monkey (10269, suffix 622) | 45.8 |  |  |  | 45.8 | 49.2 | 45.8 | 49.0 | 50.5 | 48.5 | 56.6 | top |  |
| 20 | Masterwork Girdle of the Monkey (10269, suffix 621) | 45.4 |  |  |  | 45.4 | 48.6 | 45.4 | 49.1 | 50.3 | 48.6 | 57.7 | top |  |
| 21 | Mercurial Girdle of the Monkey (10154, suffix 622) | 45.5 |  |  |  | 45.5 | 48.9 | 45.5 | 48.8 | 50.3 | 48.2 | 56.4 | top |  |
| 21 | Mercurial Girdle of the Monkey (10154, suffix 621) | 45.2 |  |  |  | 45.2 | 48.3 | 45.2 | 48.9 | 50.0 | 48.4 | 57.4 | top |  |
| 22 | Sash of The Five Thunders (227010) | 50.1 |  |  | 4.3 | 54.4 | 57.2 | 54.4 | 50.3 | 53.7 | 52.4 | 50.4 | top |  |
| 23 | Defiler's Chain Girdle (20150) | 50.3 |  |  | 6.3 | 56.7 | 55.9 | 56.7 | 49.0 | 52.4 | 54.7 | 52.5 | top |  |
| 24 | Frostbite Girdle (14502) | 42.2 |  |  |  | 42.2 | 45.1 | 42.2 | 47.7 | 48.5 | 46.0 | 56.7 | top |  |
| 25 | Might of the Timbermaw (19044) | 42.0 |  |  |  | 42.0 | 43.8 | 42.0 | 46.4 | 46.2 | 46.4 | 56.6 | top |  |
| 26 | Defiler's Mail Girdle (20195) | 51.2 |  |  | 4.7 | 55.9 | 56.4 | 55.9 | 50.2 | 53.1 | 53.9 | 52.2 | top |  |
| 27 | Shadowcraft Belt (16713) | 38.1 |  |  | 3.4 | 41.6 | 42.9 | 41.6 | 46.4 | 46.7 | 45.6 | 56.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Serpentine Sash (13118) | 42.4 |  |  |  | 42.4 | 45.1 | 42.4 | 47.3 | 48.0 | 46.1 | 56.0 | top |  |
| 30 | Beaststalker's Belt (16680) | 42.5 |  |  | 3.7 | 46.1 | 48.6 | 46.1 | 48.3 | 48.7 | 48.7 | 55.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Ketharas' Linked Belt (275741) | 47.2 |  |  |  | 47.2 | 52.9 | 47.2 | 45.2 | 47.8 | 45.7 | 43.2 | top |  |
| 34 | Broodwatcher's Belt (275620) | 46.3 |  |  |  | 46.3 | 52.9 | 46.3 | 43.8 | 48.5 | 43.7 | 40.4 | top |  |
| 35 | Cord of Elements (16673) | 39.9 |  |  | 4.5 | 44.4 | 52.5 | 44.4 | 43.2 | 45.5 | 43.9 | 42.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defiler's Cloth Girdle (20163) | 44.3 |  |  | 3.4 | 47.7 | 46.4 | 47.7 | 41.8 | 44.4 | 46.1 | 44.9 | top |  |
| 53 | Belt of the Archmage (18405) | 47.4 |  |  |  | 47.4 | 47.1 | 47.4 | 43.8 | 46.1 | 46.0 | 45.9 | top |  |
| 56 | Defiler's Leather Girdle (20190) | 42.2 |  |  | 4.7 | 46.9 | 45.0 | 46.9 | 40.0 | 42.6 | 45.4 | 43.9 | top |  |
| 58 | Defiler's Lizardhide Girdle (20171) | 43.1 |  |  | 3.4 | 46.5 | 45.9 | 46.5 | 41.5 | 43.6 | 44.9 | 44.0 | top |  |
| 71 | Cadaverous Belt (14636) | 32.5 |  |  | 1.4 | 33.9 | 38.5 | 33.9 | 37.2 | 42.7 | 39.4 | 43.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 89 | Wildheart Belt (16716) | 30.3 |  |  | 6.6 | 36.9 | 41.0 | 36.9 | 37.0 | 38.7 | 35.8 | 35.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Belt (16702) | 29.6 |  |  | 4.5 | 34.1 | 39.8 | 34.1 | 34.9 | 37.0 | 33.3 | 32.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 26.6 |  |  | 4.5 | 31.1 | 36.8 | 31.1 | 32.3 | 33.3 | 30.6 | 30.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Belt (16696) | 21.4 |  |  | 4.5 | 25.9 | 28.7 | 25.9 | 26.8 | 27.3 | 25.4 | 25.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 1975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 94.7 |  |  |  | 94.7 | 125.7 | 94.7 | 101.2 | 101.1 | 104.1 | 129.8 | top, current |  |
| 2 | Legguards of the Chromatic Defier (12903) | 88.4 |  |  |  | 88.4 | 92.9 | 88.4 | 98.1 | 98.0 | 97.3 | 119.0 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 91.4 |  |  |  | 91.4 | 91.8 | 91.4 | 97.0 | 99.2 | 97.8 | 118.0 | top |  |
| 4 | Warstrife Leggings (11821) | 59.5 |  |  |  | 59.5 | 67.3 | 59.5 | 81.2 | 83.9 | 82.4 | 109.8 | top |  |
| 5 | Kilt of The Five Thunders (227005) | 64.7 |  |  | 4.3 | 69.0 | 109.3 | 69.0 | 65.2 | 69.2 | 66.7 | 63.1 | top |  |
| 6 | Beaststalker's Pants (16678) | 67.4 |  |  | 3.7 | 71.1 | 73.0 | 71.1 | 78.8 | 77.5 | 78.8 | 98.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Leggings of Freedom and Sorrow (270115) | 58.8 |  |  |  | 58.8 | 63.3 | 58.8 | 75.7 | 69.5 | 72.8 | 97.5 | top |  |
| 8 | Leggings of Destruction (18524) | 85.9 |  |  |  | 85.9 | 88.1 | 85.9 | 84.6 | 88.1 | 87.5 | 95.6 | top, guide |  |
| 9 | Outrider's Lizardhide Pants (22741) | 87.0 |  |  |  | 87.0 | 95.5 | 87.0 | 88.9 | 92.0 | 88.4 | 93.4 | top |  |
| 10 | Outrider's Mail Leggings (22676) | 90.4 |  |  |  | 90.4 | 94.3 | 90.4 | 82.0 | 87.6 | 87.2 | 83.6 | top |  |
| 11 | Tristam Legguards (12964) | 60.6 |  |  |  | 60.6 | 69.9 | 60.6 | 71.2 | 84.9 | 78.4 | 92.3 | top, guide |  |
| 12 | Savage Gladiator Leggings (11728) | 71.8 |  |  | 5.6 | 77.4 | 82.6 | 77.4 | 81.0 | 83.1 | 81.4 | 92.3 | top |  |
| 13 | Cured Staghide Leggings (276339) | 51.3 |  |  |  | 51.3 | 54.8 | 51.3 | 68.7 | 60.9 | 66.3 | 91.5 | top |  |
| 14 | Spearfisher's Waders (287031) | 52.2 |  |  |  | 52.2 | 56.0 | 52.2 | 65.6 | 69.1 | 68.5 | 90.8 | top |  |
| 15 | Legplates of The Five Thunders (227020) | 74.3 |  |  | 4.3 | 78.6 | 87.6 | 78.6 | 74.6 | 78.8 | 76.5 | 72.2 | top |  |
| 16 | Bloodmail Legguards (14612) | 73.1 |  |  | 5.6 | 78.7 | 85.4 | 78.7 | 80.3 | 82.4 | 80.9 | 87.1 | top |  |
| 17 | Plaguehound Leggings (18736) | 51.8 |  |  |  | 51.8 | 85.2 | 51.8 | 63.2 | 61.1 | 61.1 | 84.5 | top |  |
| 18 | Silvermoon Leggings (18378) | 73.9 |  |  |  | 73.9 | 84.9 | 73.9 | 73.7 | 77.9 | 74.0 | 75.3 | top |  |
| 19 | Shadowcraft Pants (16709) | 54.0 |  |  | 3.4 | 57.5 | 58.9 | 57.5 | 66.8 | 66.5 | 64.6 | 83.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Masterwork Legplates of Agility (10273, suffix 371) | 53.0 |  |  |  | 53.0 | 52.6 | 53.0 | 61.5 | 58.9 | 62.2 | 83.8 | top |  |
| 20 | Masterwork Legplates of the Monkey (10273, suffix 638) | 67.4 |  |  |  | 67.4 | 72.3 | 67.4 | 71.7 | 73.8 | 71.4 | 83.1 | top |  |
| 21 | Blademaster Leggings (12963) | 32.5 |  |  |  | 32.5 | 64.9 | 32.5 | 46.9 | 60.2 | 58.8 | 82.8 | top |  |
| 22 | Mercurial Legguards of Agility (10162, suffix 370) | 51.7 |  |  |  | 51.7 | 51.4 | 51.7 | 59.9 | 57.3 | 60.6 | 81.4 | top |  |
| 22 | Mercurial Legguards of the Beast (10162, suffix 990574) | 65.3 |  |  |  | 65.3 | 71.3 | 65.3 | 65.8 | 69.1 | 66.7 | 71.5 | top |  |
| 22 | Mercurial Legguards of the Monkey (10162, suffix 635) | 64.9 |  |  |  | 64.9 | 69.7 | 64.9 | 68.8 | 70.8 | 68.7 | 79.6 | top |  |
| 23 | Triumphant Legplates of Agility (15685, suffix 370) | 51.7 |  |  |  | 51.7 | 51.4 | 51.7 | 59.9 | 57.3 | 60.6 | 81.4 | top |  |
| 23 | Triumphant Legplates of the Beast (15685, suffix 990574) | 65.3 |  |  |  | 65.3 | 71.3 | 65.3 | 65.8 | 69.1 | 66.7 | 71.5 | top |  |
| 23 | Triumphant Legplates of the Monkey (15685, suffix 635) | 64.9 |  |  |  | 64.9 | 69.7 | 64.9 | 68.8 | 70.8 | 68.7 | 79.6 | top |  |
| 24 | Magnificent Leggings of the Monkey (15676, suffix 635) | 64.1 |  |  |  | 64.1 | 68.8 | 64.1 | 68.1 | 70.1 | 67.9 | 79.0 | top |  |
| 26 | Outrider's Silk Leggings (22747) | 69.6 |  |  |  | 69.6 | 78.5 | 69.6 | 68.5 | 73.3 | 67.0 | 64.3 | top |  |
| 27 | Maelstrom Leggings (14522) | 67.8 |  |  |  | 67.8 | 76.6 | 67.8 | 64.8 | 69.6 | 65.0 | 61.1 | top |  |
| 30 | Legplates of the Chromatic Defier (12945) | 68.2 |  |  |  | 68.2 | 75.7 | 68.2 | 64.8 | 69.5 | 66.0 | 62.2 | top |  |
| 33 | Leggings of The Five Thunders (227012) | 62.9 |  |  | 4.3 | 67.2 | 74.3 | 67.2 | 63.4 | 67.8 | 64.7 | 61.1 | top |  |
| 39 | Magister's Leggings (16687) | 33.7 |  |  | 4.5 | 38.2 | 71.9 | 38.2 | 38.4 | 40.8 | 36.9 | 36.4 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Pristine Scorpid Leggings (252606) | 71.1 |  |  |  | 71.1 | 70.3 | 71.1 | 61.0 | 63.9 | 70.0 | 67.0 | top |  |
| 47 | Kilt of Elements (16668) | 54.9 |  |  | 4.5 | 59.4 | 68.2 | 59.4 | 56.3 | 60.1 | 58.1 | 55.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Stormshroud Pants (15057) | 37.1 |  |  | 1.5 | 38.6 | 31.1 | 38.6 | 39.0 | 47.0 | 50.9 | 63.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 64 | Defias Enforcer's Legguards (276746) | 30.8 |  |  |  | 30.8 | 62.6 | 30.8 | 37.4 | 35.1 | 38.1 | 53.1 | unvalued: set not in the sim |  |
| 73 | Wildheart Kilt (16719) | 48.1 |  |  | 6.6 | 54.7 | 60.2 | 54.7 | 53.4 | 56.4 | 53.3 | 51.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Cadaverous Leggings (14638) | 47.3 |  |  | 1.4 | 48.7 | 55.2 | 48.7 | 51.1 | 57.8 | 53.5 | 56.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 39.5 |  |  | 4.5 | 44.0 | 48.7 | 44.0 | 44.2 | 47.2 | 42.5 | 41.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | The Postmaster's Trousers (13389) | 39.0 |  |  | 4.1 | 43.1 | 47.9 | 43.1 | 43.6 | 45.8 | 41.8 | 41.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 133 | Devout Skirt (16694) | 34.3 |  |  | 4.5 | 38.8 | 42.7 | 38.8 | 39.0 | 41.5 | 37.6 | 37.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 50.8 |  |  | 5.6 | 56.4 | 94.0 | 56.4 | 56.9 | 58.4 | 57.7 | 61.5 | top |  |
| 2 | Ash Covered Boots (18716) | 42.8 |  |  |  | 42.8 | 47.3 | 42.8 | 62.0 | 66.0 | 63.3 | 89.9 | top |  |
| 3 | Greaves of Withering Despair (22240) | 42.5 |  |  |  | 42.5 | 80.8 | 42.5 | 40.0 | 42.8 | 40.9 | 38.2 | top |  |
| 4 | Defiler's Chain Greaves (20154) | 60.0 |  |  | 6.3 | 66.4 | 71.4 | 66.4 | 70.1 | 71.8 | 69.4 | 78.6 | top, current |  |
| 5 | Drudge Boots (21532) | 62.4 |  |  |  | 62.4 | 67.2 | 62.4 | 68.4 | 70.2 | 66.2 | 78.5 | top |  |
| 6 | Beaststalker's Boots (16675) | 53.0 |  |  | 3.7 | 56.7 | 59.0 | 56.7 | 62.9 | 62.5 | 62.5 | 77.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Defiler's Mail Greaves (20199) | 60.0 |  |  | 4.7 | 64.7 | 69.7 | 64.7 | 68.5 | 70.1 | 67.7 | 77.0 | top |  |
| 8 | Windreaver Greaves (13967) | 42.1 |  |  |  | 42.1 | 75.6 | 42.1 | 47.7 | 46.0 | 48.3 | 63.0 | top |  |
| 9 | Timmy's Galoshes (13402) | 56.5 |  |  |  | 56.5 | 60.2 | 56.5 | 61.9 | 62.1 | 61.1 | 73.4 | top, guide |  |
| 10 | Boots of Ferocity (22472) | 47.7 |  |  |  | 47.7 | 51.6 | 47.7 | 58.5 | 54.1 | 57.5 | 73.3 | top |  |
| 11 | Savage Gladiator Greaves (11731) | 54.7 |  |  | 5.6 | 60.2 | 63.8 | 60.2 | 63.4 | 64.6 | 63.9 | 73.2 | top, guide |  |
| 12 | Wind Dancer Boots (13260) | 34.6 |  |  |  | 34.6 | 36.2 | 34.6 | 46.9 | 52.7 | 51.6 | 72.2 | top |  |
| 13 | Swiftdart Battleboots (13284) | 54.9 |  |  |  | 54.9 | 58.6 | 54.9 | 60.0 | 60.3 | 59.2 | 70.7 | top, guide |  |
| 14 | Treads of The Five Thunders (227023) | 59.1 |  |  | 4.3 | 63.4 | 69.3 | 63.4 | 59.7 | 63.1 | 61.6 | 58.6 | top |  |
| 15 | Slippers of The Five Thunders (227007) | 58.0 |  |  | 4.3 | 62.3 | 68.8 | 62.3 | 59.5 | 63.0 | 60.3 | 57.5 | top |  |
| 16 | Kayser's Boots of Precision (22231) | 29.8 |  |  |  | 29.8 | 67.6 | 29.8 | 30.4 | 32.1 | 28.6 | 27.8 | top |  |
| 17 | Mongoose Boots (18506) | 42.6 |  |  |  | 42.6 | 43.4 | 42.6 | 51.4 | 50.1 | 49.6 | 67.3 | top |  |
| 18 | Octoclaw Chain Boots (280017) | 59.3 |  |  |  | 59.3 | 65.3 | 59.3 | 61.8 | 63.8 | 60.9 | 67.0 | top |  |
| 19 | Shadowcraft Boots (16711) | 40.4 |  |  | 3.4 | 43.8 | 54.7 | 43.8 | 51.7 | 50.7 | 50.1 | 66.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Fleetfoot Greaves (11627) | 47.0 |  |  |  | 47.0 | 48.9 | 47.0 | 52.8 | 52.0 | 52.4 | 66.1 | top |  |
| 21 | Dunestalker's Boots (20715) | 44.6 |  |  |  | 44.6 | 46.2 | 44.6 | 51.2 | 50.7 | 50.3 | 64.4 | top |  |
| 22 | Defiler's Leather Boots (20186) | 50.3 |  |  | 4.7 | 54.9 | 59.0 | 54.9 | 57.6 | 59.5 | 57.2 | 64.4 | top |  |
| 23 | Swiftwalker Boots (12553) | 41.5 |  |  |  | 41.5 | 42.3 | 41.5 | 49.2 | 48.0 | 48.0 | 64.1 | top |  |
| 24 | Potent Treads (279906) | 46.2 |  |  |  | 46.2 | 52.2 | 46.2 | 55.2 | 51.1 | 53.9 | 64.0 | top |  |
| 25 | Dawn Treaders (19052) | 49.3 |  |  |  | 49.3 | 53.1 | 49.3 | 53.9 | 55.4 | 52.6 | 62.0 | top |  |
| 26 | Masterwork Boots of the Beast (10270, suffix 990353) | 50.6 |  |  |  | 50.6 | 55.2 | 50.6 | 51.2 | 53.7 | 51.9 | 56.0 | top |  |
| 26 | Masterwork Boots of the Monkey (10270, suffix 621) | 49.4 |  |  |  | 49.4 | 52.9 | 49.4 | 52.4 | 53.8 | 52.4 | 61.0 | top |  |
| 26 | Masterwork Boots of the Monkey (10270, suffix 622) | 49.7 |  |  |  | 49.7 | 53.5 | 49.7 | 52.3 | 54.0 | 52.3 | 59.9 | top |  |
| 27 | Triumphant Sabatons of the Beast (15678, suffix 990353) | 50.6 |  |  |  | 50.6 | 55.2 | 50.6 | 51.2 | 53.7 | 51.9 | 56.0 | top |  |
| 27 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 49.7 |  |  |  | 49.7 | 53.5 | 49.7 | 52.3 | 54.0 | 52.3 | 59.9 | top |  |
| 27 | Triumphant Sabatons of the Monkey (15678, suffix 621) | 49.4 |  |  |  | 49.4 | 52.9 | 49.4 | 52.4 | 53.8 | 52.4 | 61.0 | top |  |
| 28 | Shadowy Mail Greaves (18694) | 54.2 |  |  |  | 54.2 | 61.5 | 54.2 | 51.7 | 57.0 | 52.3 | 47.2 | top |  |
| 30 | Odious Greaves (18379) | 53.8 |  |  |  | 53.8 | 61.0 | 53.8 | 50.6 | 54.8 | 51.4 | 47.8 | top |  |
| 32 | Heavy Timbermaw Boots (19048) | 52.4 |  |  |  | 52.4 | 59.3 | 52.4 | 48.6 | 53.5 | 49.7 | 45.6 | top |  |
| 33 | Defiler's Lizardhide Boots (20167) | 50.5 |  |  | 3.4 | 53.9 | 59.1 | 53.9 | 55.4 | 57.6 | 54.7 | 58.8 | top |  |
| 39 | Greaves of The Five Thunders (227015) | 48.9 |  |  | 4.3 | 53.2 | 58.0 | 53.2 | 50.2 | 53.6 | 51.4 | 49.0 | top |  |
| 42 | Bloodshot Greaves (10846) | 51.2 |  |  |  | 51.2 | 56.9 | 51.2 | 51.6 | 53.9 | 51.4 | 53.6 | top |  |
| 48 | Defiler's Cloth Boots (20159) | 44.3 |  |  | 3.4 | 47.7 | 53.8 | 47.7 | 46.0 | 49.5 | 45.8 | 43.2 | set partner |  |
| 60 | Cadaverous Walkers (14641) | 44.0 |  |  | 1.4 | 45.4 | 51.5 | 45.4 | 42.9 | 47.1 | 43.2 | 40.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 65 | Boots of Elements (16670) | 37.9 |  |  | 4.5 | 42.4 | 43.1 | 42.4 | 42.7 | 43.2 | 44.7 | 50.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | The Postmaster's Treads (13391) | 35.0 |  |  | 4.1 | 39.1 | 44.1 | 39.1 | 39.5 | 41.9 | 37.7 | 36.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 88 | Dreadmist Sandals (16704) | 34.8 |  |  | 4.5 | 39.3 | 44.1 | 39.3 | 39.2 | 42.5 | 37.7 | 36.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Wildheart Boots (16715) | 30.0 |  |  | 6.6 | 36.6 | 40.0 | 36.6 | 35.8 | 38.2 | 35.4 | 34.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defias Enforcer's Prowlers (287021) | 35.2 |  |  |  | 35.2 | 39.9 | 35.2 | 33.4 | 36.6 | 33.5 | 31.2 | unvalued: set not in the sim |  |
| 128 | Magister's Boots (16682) | 26.1 |  |  | 4.5 | 30.6 | 33.6 | 30.6 | 30.9 | 32.3 | 29.8 | 29.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Stormcloth Boots (10039) | 28.9 |  |  |  | 28.9 | 32.2 | 28.9 | 28.2 | 30.4 | 27.9 | 26.7 | unvalued: set not in the sim |  |
| 136 | Devout Sandals (16691) | 24.2 |  |  | 4.5 | 28.7 | 31.5 | 28.7 | 28.7 | 30.6 | 27.7 | 27.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (56 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 12.9 |  |  |  | 12.9 | 14.0 | 12.9 | 32.8 | 33.8 | 34.5 | 60.7 | top |  |
| 1 | Drakeclaw Band of Stamina (10795, suffix 287) | 23.4 |  |  |  | 23.4 | 27.2 | 23.4 | 29.4 | 28.1 | 27.3 | 33.1 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 25.4 |  |  |  | 25.4 | 27.2 | 25.4 | 35.3 | 31.8 | 32.9 | 46.7 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 609) | 25.0 |  |  |  | 25.0 | 26.5 | 25.0 | 35.4 | 31.6 | 33.0 | 47.8 | top |  |
| 2 | Don Julio's Band (19325) | 27.4 |  |  |  | 27.4 | 57.7 | 27.4 | 23.2 | 25.5 | 26.1 | 26.1 | top, current |  |
| 3 | Cutthroat's Signet (272408) | 22.5 |  |  |  | 22.5 | 56.0 | 22.5 | 29.0 | 28.2 | 26.8 | 38.2 | top, current |  |
| 4 | Ring of Awareness (272409) | 27.1 |  |  |  | 27.1 | 30.4 | 27.1 | 40.0 | 33.0 | 38.1 | 52.9 | top |  |
| 5 | Venomvessel Ring (280015) | 14.1 |  |  |  | 14.1 | 52.5 | 14.1 | 14.3 | 16.3 | 13.1 | 12.6 | top |  |
| 6 | Rune Band of Wizardry (22339) | 15.8 |  |  |  | 15.8 | 51.1 | 15.8 | 15.6 | 17.0 | 15.0 | 14.7 | top |  |
| 7 | Blackstone Ring (17713) | 11.7 |  |  |  | 11.7 | 46.3 | 11.7 | 11.5 | 12.5 | 11.2 | 10.8 | top |  |
| 8 | Band of the Steadfast Hero (22331) | 26.7 |  |  |  | 26.7 | 30.2 | 26.7 | 36.7 | 32.0 | 34.9 | 46.1 | top |  |
| 9 | Channeler's Ring (272406) | 11.5 |  |  |  | 11.5 | 46.1 | 11.5 | 12.6 | 12.2 | 11.5 | 12.0 | top |  |
| 10 | Prismatic Band of Eluding (12017, suffix 1773) | 8.9 |  |  |  | 8.9 | 9.5 | 8.9 | 23.5 | 28.2 | 25.7 | 45.8 | top |  |
| 10 | Prismatic Band of the Beast (12017, suffix 990309) | 23.5 |  |  |  | 23.5 | 25.6 | 23.5 | 26.7 | 27.6 | 25.1 | 30.1 | top |  |
| 10 | Prismatic Band of the Defender (12017, suffix 990423) | 22.8 |  |  |  | 22.8 | 26.2 | 22.8 | 28.7 | 27.0 | 27.0 | 33.0 | top |  |
| 11 | Jungle Ring of Eluding (12016, suffix 1770) | 8.0 |  |  |  | 8.0 | 8.7 | 8.0 | 22.2 | 27.0 | 24.4 | 43.7 | top |  |
| 11 | Jungle Ring of the Defender (12016, suffix 990424) | 21.6 |  |  |  | 21.6 | 24.7 | 21.6 | 27.5 | 25.6 | 25.8 | 32.0 | top |  |
| 12 | Ezra's Seal of Authenticity (276396) | 23.1 |  |  |  | 23.1 | 27.0 | 23.1 | 32.6 | 34.7 | 33.0 | 43.5 | top |  |
| 13 | Tarnished Elven Ring (18500) | 9.6 |  |  |  | 9.6 | 42.1 | 9.6 | 13.8 | 12.3 | 12.7 | 21.6 | top |  |
| 14 | Dark Iron Ring of Eluding (11945, suffix 1766) | 7.1 |  |  |  | 7.1 | 7.9 | 7.1 | 20.8 | 25.7 | 23.2 | 41.6 | top |  |
| 15 | Arctic Ring of Eluding (12014, suffix 1766) | 7.1 |  |  |  | 7.1 | 7.9 | 7.1 | 20.8 | 25.7 | 23.2 | 41.6 | top |  |
| 16 | Swamp Ring of Eluding (12015, suffix 1768) | 7.1 |  |  |  | 7.1 | 7.9 | 7.1 | 20.8 | 25.7 | 23.2 | 41.6 | top |  |
| 17 | Innervating Band (18701) | 24.6 |  |  |  | 24.6 | 25.3 | 24.6 | 31.6 | 30.8 | 29.2 | 41.3 | top |  |
| 18 | Ring of Demonic Potency (18315) | 20.9 |  |  |  | 20.9 | 23.9 | 20.9 | 31.1 | 26.1 | 29.1 | 40.5 | top |  |
| 19 | Ring of Demonic Guile (18314) | 5.8 |  |  |  | 5.8 | 38.9 | 5.8 | 6.3 | 5.9 | 5.8 | 6.4 | top |  |
| 20 | Myrmidon's Signet (2246) | 32.5 |  |  |  | 32.5 | 35.8 | 32.5 | 35.6 | 37.3 | 33.8 | 38.5 | top, guide |  |
| 21 | Legionnaire's Band (19510) | 25.4 |  |  |  | 25.4 | 26.4 | 25.4 | 30.2 | 29.8 | 29.0 | 37.7 | top |  |
| 22 | Jasper Link of Eluding (11978, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 23 | Peridot Circle of Eluding (11979, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 23 | Peridot Circle of the Defender (11979, suffix 990424) | 21.6 |  |  |  | 21.6 | 24.7 | 21.6 | 27.5 | 25.6 | 25.8 | 32.0 | top |  |
| 23 | Peridot Circle of the Monkey (11979, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top |  |
| 24 | Opal Ring of Eluding (11980, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 24 | Opal Ring of the Defender (11980, suffix 990423) | 22.8 |  |  |  | 22.8 | 26.2 | 22.8 | 28.7 | 27.0 | 27.0 | 33.0 | top |  |
| 24 | Opal Ring of the Monkey (11980, suffix 614) | 23.5 |  |  |  | 23.5 | 25.0 | 23.5 | 28.7 | 28.9 | 26.5 | 35.1 | top |  |
| 25 | Quicksilver Ring of Eluding (11991, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 26 | Vermilion Band of the Defender (11992, suffix 990424) | 21.6 |  |  |  | 21.6 | 24.7 | 21.6 | 27.5 | 25.6 | 25.8 | 32.0 | top |  |
| 26 | Vermilion Band of the Monkey (11992, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top |  |
| 27 | Obsidian Band of Eluding (12004, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 28 | Granite Ring of Eluding (12005, suffix 1760) | 5.3 |  |  |  | 5.3 | 6.3 | 5.3 | 18.1 | 23.3 | 20.7 | 37.4 | top |  |
| 28 | Granite Ring of the Defender (12005, suffix 990424) | 21.6 |  |  |  | 21.6 | 24.7 | 21.6 | 27.5 | 25.6 | 25.8 | 32.0 | top |  |
| 28 | Granite Ring of the Monkey (12005, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top |  |
| 29 | Magma Forged Band (22255) | 22.8 |  |  |  | 22.8 | 23.3 | 22.8 | 28.1 | 27.4 | 26.6 | 36.3 | top |  |
| 36 | Magus Ring (13283) | 16.1 |  |  |  | 16.1 | 35.2 | 16.1 | 17.2 | 18.2 | 15.4 | 15.4 | top |  |
| 38 | Wrex's Pinky Ring (276734) | 21.0 |  |  |  | 21.0 | 22.0 | 21.0 | 26.2 | 26.0 | 24.2 | 32.9 | top |  |
| 39 | Band of Flesh (13373) | 28.8 |  |  |  | 28.8 | 32.6 | 28.8 | 29.7 | 32.1 | 28.6 | 29.5 | top |  |
| 40 | Ouroboros Ring (260216) | 28.3 |  |  |  | 28.3 | 32.2 | 28.3 | 26.8 | 29.5 | 27.0 | 25.0 | top |  |
| 42 | Don Rodrigo's Band (21563) | 25.3 |  |  |  | 25.3 | 31.1 | 25.3 | 22.6 | 26.1 | 25.4 | 25.4 | top |  |
| 44 | Don Mauricio's Band of Domination (22433) | 30.1 |  |  |  | 30.1 | 27.6 | 30.1 | 26.1 | 28.5 | 28.8 | 28.8 | top |  |
| 47 | Ring of Protection (15855) | 24.5 |  |  |  | 24.5 | 27.8 | 24.5 | 22.4 | 24.8 | 23.2 | 21.0 | top |  |
| 48 | Thrall's Resolve (12544) | 24.9 |  |  |  | 24.9 | 27.8 | 24.9 | 22.5 | 24.5 | 23.9 | 21.8 | top |  |
| 50 | Insurgent's Band (272064) | 23.4 |  |  |  | 23.4 | 27.2 | 23.4 | 23.4 | 26.1 | 22.1 | 20.9 | top |  |
| 52 | Blood of the Martyr (17045) | 23.5 |  |  |  | 23.5 | 27.0 | 23.5 | 24.3 | 25.8 | 22.6 | 22.2 | top |  |
| 53 | Deep Rooted Ring (19109) | 23.5 |  |  |  | 23.5 | 27.0 | 23.5 | 24.3 | 25.8 | 22.6 | 22.2 | top |  |
| 56 | Painweaver Band (13098) | 25.7 |  |  |  | 25.7 | 22.8 | 25.7 | 21.6 | 23.7 | 24.5 | 24.5 | top |  |
| 63 | The Postmaster's Seal (13392) | 16.3 |  |  | 4.1 | 20.4 | 21.9 | 20.4 | 20.7 | 21.9 | 19.9 | 20.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 15.9 |  |  |  | 15.9 | 17.2 | 15.9 | 34.6 | 22.1 | 32.7 | 55.2 | top, guide |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 1.5 |  |  |  | 1.5 | 4.5 | 1.5 | 22.7 | 34.6 | 28.8 | 53.7 | top, guide: unmodelled use |  |
| 3 | Adaptive Combat Assistant (272437) | 33.5 | 6.7 |  |  | 40.2 | 39.0 | 40.2 | 35.9 | 42.2 | 44.8 | 44.8 | top, current |  |
| 4 | Cannonball Runner (13382) | 0.0 | 22.6 |  |  | 22.6 | 39.1 | 22.6 | 22.6 | 22.6 | 22.6 | 22.6 | top |  |
| 5 | Chained Essence of Eranikus (10455) | 0.0 | 35.4 |  |  | 35.4 | 35.4 | 35.4 | 35.4 | 35.4 | 35.4 | 35.4 | top, current |  |
| 6 | The Lion Horn of Stormwind (14557) | 9.8 |  |  |  | 9.8 | 10.6 | 9.8 | 21.3 | 13.6 | 20.1 | 34.0 | top |  |
| 7 | Smolderweb's Eye (13213) | 0.6 |  |  |  | 0.6 | 33.7 | 0.6 | 0.8 | 0.8 | 0.5 | 0.7 | top |  |
| 8 | Smotts' Compass (4130) | 0.8 |  |  |  | 0.8 | 2.3 | 0.8 | 11.3 | 17.3 | 14.4 | 26.8 | top |  |
| 9 | Mark of Tyranny (13966) | 0.8 |  |  |  | 0.8 | 2.3 | 0.8 | 11.3 | 17.3 | 14.4 | 26.8 | top, guide |  |
| 10 | Frostwolf Insignia Rank 3 (17906) | 0.8 |  |  |  | 0.8 | 2.3 | 0.8 | 11.3 | 17.3 | 14.4 | 26.8 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 4 (17907) | 0.8 |  |  |  | 0.8 | 2.3 | 0.8 | 11.3 | 17.3 | 14.4 | 26.8 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 5 (17908) | 0.8 |  |  |  | 0.8 | 2.3 | 0.8 | 11.3 | 17.3 | 14.4 | 26.8 | top, unvalued: unmodelled use |  |
| 13 | Arena Grand Master (19024) | 0.8 |  |  |  | 0.8 | 2.3 | 0.8 | 11.3 | 17.3 | 14.4 | 26.8 | top, unvalued: unmodelled use |  |
| 14 | Rune of the Guard Captain (19120) | 3.0 |  |  |  | 3.0 | 26.3 | 3.0 | 2.8 | 2.8 | 3.0 | 3.0 | top |  |
| 15 | Fingerbreaker Stamp (276743) | 7.4 |  |  |  | 7.4 | 7.9 | 7.4 | 16.0 | 10.2 | 15.1 | 25.5 | top |  |
| 16 | Blackhand's Breadth (13965) | 12.0 | 12.4 |  |  | 24.4 | 19.4 | 24.4 | 20.4 | 21.0 | 24.0 | 24.7 | top |  |
| 17 | Demon's Blood (10779) | 11.0 |  |  |  | 11.0 | 12.2 | 11.0 | 18.5 | 15.5 | 17.0 | 22.6 | top |  |
| 18 | Force of Will (11810) | 4.9 | 3.5 |  |  | 8.4 | 8.8 | 8.4 | 14.1 | 10.3 | 13.6 | 20.5 | top |  |
| 19 | Infernal Lasso (219345) | 4.2 | 14.9 |  |  | 19.1 | 19.3 | 19.1 | 19.0 | 19.1 | 19.1 | 19.1 | top |  |
| 20 | Shen'dralar Relic (277559) | 15.3 |  |  |  | 15.3 | 18.0 | 15.3 | 16.2 | 18.1 | 14.9 | 13.9 | top |  |
| 21 | Defiler's Talisman (20072) | 14.8 |  |  |  | 14.8 | 17.5 | 14.8 | 15.0 | 17.0 | 13.8 | 12.9 | top, unvalued: unmodelled use |  |
| 22 | Relentless Raider's Seal (272060) | 14.7 |  |  |  | 14.7 | 17.4 | 14.7 | 15.3 | 17.3 | 14.1 | 13.1 | top |  |
| 23 | Scalding Flamehoof (280074) | 12.6 |  |  |  | 12.6 | 13.4 | 12.6 | 14.7 | 14.6 | 13.8 | 17.1 | top |  |
| 24 | Everlook Delivery Bot (274760) | 0.0 | 16.5 |  |  | 16.5 | 16.5 | 16.5 | 16.5 | 16.5 | 16.5 | 16.5 | top |  |
| 25 | Darkmoon Card: Heroism (19287) | 0.0 | 16.1 |  |  | 16.1 | 16.1 | 16.1 | 16.1 | 16.1 | 16.1 | 16.1 | top |  |
| 26 | Mark of the Chosen (17774) | 0.0 | 15.4 |  |  | 15.4 | 15.4 | 15.4 | 15.4 | 15.4 | 15.4 | 15.4 | top |  |
| 27 | Darkspear Voodoo Seal (272061) | 13.5 |  |  |  | 13.5 | 14.7 | 13.5 | 13.3 | 15.0 | 12.6 | 12.3 | top |  |
| 28 | Heart of Wyrmthalak (22321) | 0.3 | 13.9 |  |  | 14.2 | 13.9 | 14.2 | 13.9 | 13.9 | 14.8 | 14.3 | top |  |
| 29 | Defiler's Talisman (21115) | 12.3 |  |  |  | 12.3 | 14.6 | 12.3 | 12.5 | 14.2 | 11.5 | 10.8 | top, unvalued: unmodelled use |  |
| 30 | Everlook Pathcarver (274759) | 2.3 | 10.8 |  |  | 13.1 | 13.4 | 13.1 | 13.9 | 14.0 | 12.7 | 13.7 | top |  |
| 31 | Hand of Justice (11815) | 2.6 | 11.3 |  |  | 13.9 | 14.0 | 13.9 | 13.7 | 13.7 | 13.9 | 13.9 | top |  |
| 34 | Eye of the Beast (13968) | 12.0 | -0.6 |  |  | 11.4 | 6.3 | 11.4 | 7.4 | 8.0 | 11.0 | 11.7 | top |  |
| 35 | Ultra-Flash Shadow Reflector (18639) | 8.1 |  |  |  | 8.1 | 9.2 | 8.1 | 10.5 | 11.6 | 9.3 | 7.5 | unvalued: unmodelled use |  |
| 38 | Second Wind (11819) | 2.6 | 8.7 |  |  | 11.4 | 11.5 | 11.4 | 11.3 | 11.4 | 11.4 | 11.4 | top |  |
| 57 | Vigilance Charm (18370) | 4.7 |  |  |  | 4.7 | 4.9 | 4.7 | 4.4 | 4.3 | 5.0 | 4.9 | guide |  |
| 63 | Heart of Noxxion (17744) | 1.4 |  |  |  | 1.4 | 1.6 | 1.4 | 1.8 | 1.9 | 1.2 | 1.8 | unvalued: unmodelled use |  |
| 67 | Hyper-Radiant Flame Reflector (18638) | 0.4 |  |  |  | 0.4 | 0.0 | 0.4 | 0.0 | 0.0 | 1.3 | 0.5 | unvalued: unmodelled use |  |
| 68 | Ankh of Life (1713) | 0.7 |  |  |  | 0.7 | 0.1 | 0.7 | 0.7 | 0.9 | 0.7 | 1.0 | unvalued: unmodelled use |  |
| 71 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (32 of 582 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 346.8 |  |  | 346.8 | 346.8 | 346.8 | 346.8 | 346.8 | 346.8 | 346.8 | top, current |  |
| 2 | Ironfoe (11684) | 0.0 | 59.8 | 76.2 |  | 136.0 | 136.0 | 136.0 | 136.0 | 136.0 | 136.0 | 136.0 | top, guide |  |
| 3 | Well Balanced Axe (18347) | 21.0 |  | 88.5 |  | 109.5 | 110.5 | 109.5 | 114.6 | 114.5 | 112.6 | 121.4 | top |  |
| 4 | Hand of Edward the Odd (2243) | 53.9 | 0.5 | 57.4 |  | 111.9 | 115.3 | 111.9 | 112.3 | 113.0 | 111.9 | 112.6 | top, guide |  |
| 5 | Bone Slicing Hatchet (18737) | 17.9 |  | 79.5 |  | 97.4 | 97.3 | 97.4 | 103.4 | 102.2 | 101.6 | 112.3 | top |  |
| 6 | Bagh Nakh (250618) | 17.9 |  | 79.3 |  | 97.2 | 97.1 | 97.2 | 103.2 | 102.0 | 101.4 | 112.1 | top |  |
| 7 | Lefty's Brass Knuckle (22317) | 14.6 |  | 81.9 |  | 96.5 | 95.5 | 96.5 | 101.7 | 99.8 | 101.0 | 111.2 | top |  |
| 8 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 41.6 |  | 65.1 |  | 106.7 | 110.6 | 106.7 | 107.1 | 108.4 | 106.2 | 106.0 | top |  |
| 9 | Mastersmith's Hammer (18048) | 47.9 |  | 25.2 |  | 73.1 | 110.4 | 73.1 | 72.7 | 75.2 | 72.2 | 71.5 | top |  |
| 10 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 38.5 |  | 63.1 |  | 101.6 | 105.3 | 101.6 | 102.0 | 103.3 | 101.1 | 100.9 | top |  |
| 11 | Bloodfist (11744) | 10.0 | 19.9 | 73.0 |  | 102.9 | 104.4 | 102.9 | 102.8 | 103.8 | 102.4 | 102.0 | top |  |
| 12 | Timeworn Mace (18376) | 21.3 |  | 79.0 |  | 100.3 | 103.3 | 100.3 | 99.5 | 101.6 | 99.4 | 98.0 | top |  |
| 13 | Axe of the Deep Woods (811) | 0.0 | 21.0 | 79.6 |  | 100.6 | 100.6 | 100.6 | 100.6 | 100.6 | 100.6 | 100.6 | top |  |
| 14 | Darkspear Skirmisher's Bludgeon (272091) | 18.4 |  | 79.0 |  | 97.4 | 100.5 | 97.4 | 97.5 | 99.6 | 96.3 | 95.4 | top |  |
| 15 | Flurry Axe (871) | 0.0 | 35.3 | 64.5 |  | 99.8 | 99.8 | 99.8 | 99.8 | 99.8 | 99.8 | 99.8 | top |  |
| 16 | Hedgecutter (18498) | 15.9 | 1.7 | 78.8 |  | 96.4 | 99.0 | 96.4 | 96.5 | 98.3 | 95.6 | 94.8 | top |  |
| 17 | Lightcrest Hammer (276419) | 0.0 | 37.3 | 60.5 |  | 97.8 | 97.8 | 97.8 | 97.8 | 97.8 | 97.8 | 97.8 | top |  |
| 18 | Serathil (13015) | 13.2 |  | 83.5 |  | 96.7 | 97.6 | 96.7 | 94.9 | 95.4 | 96.6 | 95.5 | top |  |
| 19 | Mass of McGowan (13006) | 17.0 |  | 78.1 |  | 95.2 | 97.6 | 95.2 | 95.0 | 96.7 | 94.6 | 93.8 | top |  |
| 20 | Frostbite (19103) | 7.1 |  | 85.3 |  | 92.4 | 92.6 | 92.4 | 91.9 | 91.8 | 92.8 | 92.7 | top |  |
| 21 | Warlord's Axe of the Sorcerer (15238, suffix 990629) | 38.5 |  | 50.0 |  | 88.5 | 92.1 | 88.5 | 88.9 | 90.2 | 88.0 | 87.8 | top |  |
| 22 | The Jaw Breaker (22322) | 13.3 |  | 78.5 |  | 91.7 | 86.7 | 91.7 | 87.6 | 88.2 | 91.3 | 92.0 | top |  |
| 25 | Masterwork Stormhammer (12794) | 0.0 | 4.9 | 84.4 |  | 89.3 | 89.3 | 89.3 | 89.3 | 89.3 | 89.3 | 89.3 | top, guide |  |
| 68 | Fist of Stone (17733) | 13.8 |  | 58.4 |  | 72.2 | 74.5 | 72.2 | 72.4 | 74.3 | 71.3 | 70.6 | unvalued: unmodelled chance on hit |  |
| 73 | Fist of the Damned (10804) | 2.5 |  | 63.1 |  | 65.5 | 65.7 | 65.5 | 68.4 | 66.5 | 68.1 | 71.6 | unvalued: unmodelled chance on hit |  |
| 77 | Hurd Smasher (13198) | 0.0 |  | 70.0 |  | 70.0 | 70.0 | 70.0 | 70.0 | 70.0 | 70.0 | 70.0 | unvalued: unmodelled chance on hit |  |
| 84 | Demonfork (12621) | 0.0 |  | 67.8 |  | 67.8 | 67.8 | 67.8 | 67.8 | 67.8 | 67.8 | 67.8 | unvalued: unmodelled chance on hit |  |
| 106 | Fist of Stone (17943) | 3.6 |  | 55.5 |  | 59.1 | 59.4 | 59.1 | 58.5 | 58.7 | 58.9 | 58.5 | unvalued: unmodelled chance on hit |  |
| 113 | Serenity (12781) | 0.0 |  | 56.1 |  | 56.1 | 56.1 | 56.1 | 56.1 | 56.1 | 56.1 | 56.1 | unvalued: unmodelled chance on hit |  |
| 136 | Keris of Zul'Serak (12582) | 0.0 | 5.3 | 38.3 |  | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | guide |  |
| 139 | Julie's Dagger (6660) | 0.0 |  | 41.9 |  | 41.9 | 41.9 | 41.9 | 41.9 | 41.9 | 41.9 | 41.9 | unvalued: unmodelled chance on hit |  |
| 144 | Enchanted Azsharite Felbane Dagger (10697) | 3.9 |  | 32.6 |  | 36.5 | 36.7 | 36.5 | 36.2 | 36.2 | 36.5 | 36.5 | unvalued: unmodelled use |  |

## offhand (66 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 203.6 |  |  |  | 203.6 | 256.6 | 203.6 | 175.2 | 190.4 | 211.9 | 188.7 | top, top shield |  |
| 2 | Masterwork Shield of Blocking (10271, suffix 1678) | 164.9 |  |  |  | 164.9 | 199.9 | 164.9 | 150.0 | 157.7 | 222.2 | 254.4 | top, top shield |  |
| 2 | Masterwork Shield of the Defender (10271, suffix 990423) | 200.8 |  |  |  | 200.8 | 220.3 | 200.8 | 178.8 | 190.9 | 214.3 | 198.3 | top |  |
| 2 | Masterwork Shield of the Monkey (10271, suffix 613) | 200.6 |  |  |  | 200.6 | 218.3 | 200.6 | 177.4 | 191.5 | 212.5 | 198.2 | top |  |
| 3 | Hyperion Shield of Blocking (10367, suffix 1677) | 164.9 |  |  |  | 164.9 | 199.9 | 164.9 | 150.0 | 157.7 | 222.2 | 254.4 | top, top shield |  |
| 3 | Hyperion Shield of the Defender (10367, suffix 990423) | 200.8 |  |  |  | 200.8 | 220.3 | 200.8 | 178.8 | 190.9 | 214.3 | 198.3 | top, top shield |  |
| 3 | Hyperion Shield of the Monkey (10367, suffix 613) | 200.6 |  |  |  | 200.6 | 218.3 | 200.6 | 177.4 | 191.5 | 212.5 | 198.2 | top |  |
| 4 | Exalted Shield of Blocking (14982, suffix 1678) | 164.9 |  |  |  | 164.9 | 199.9 | 164.9 | 150.0 | 157.7 | 222.2 | 254.4 | top, top shield |  |
| 4 | Exalted Shield of the Defender (14982, suffix 990423) | 200.8 |  |  |  | 200.8 | 220.3 | 200.8 | 178.8 | 190.9 | 214.3 | 198.3 | top, top shield |  |
| 4 | Exalted Shield of the Monkey (14982, suffix 613) | 200.6 |  |  |  | 200.6 | 218.3 | 200.6 | 177.4 | 191.5 | 212.5 | 198.2 | top |  |
| 5 | Mercurial Guard of Blocking (10158, suffix 1677) | 162.3 |  |  |  | 162.3 | 197.0 | 162.3 | 147.8 | 155.2 | 219.3 | 251.8 | top, top shield |  |
| 5 | Mercurial Guard of the Defender (10158, suffix 990423) | 198.2 |  |  |  | 198.2 | 217.4 | 198.2 | 176.6 | 188.4 | 211.3 | 195.7 | top |  |
| 6 | The Immovable Object (19321) | 224.3 |  |  |  | 224.3 | 246.3 | 224.3 | 193.6 | 213.3 | 243.3 | 216.1 | top, top shield |  |
| 7 | Draconian Deflector (12602) | 215.1 |  |  |  | 215.1 | 235.1 | 215.1 | 198.9 | 205.4 | 237.3 | 229.8 | top, top shield, current |  |
| 8 | Sacred Protector (16998) | 214.4 |  |  |  | 214.4 | 236.2 | 214.4 | 185.5 | 202.3 | 222.4 | 198.0 | top, top shield |  |
| 9 | Draconian Aegis of the Legion (22336) | 212.0 |  |  |  | 212.0 | 231.8 | 212.0 | 181.5 | 197.9 | 221.0 | 196.5 | top, top shield |  |
| 10 | Rattlecage Buckler (14528) | 211.0 |  |  |  | 211.0 | 231.6 | 211.0 | 182.8 | 198.7 | 220.0 | 195.7 | top, top shield |  |
| 11 | Darrowshire Strongguard (14002) | 211.1 |  |  |  | 211.1 | 231.2 | 211.1 | 188.4 | 199.9 | 226.2 | 210.9 | top, top shield |  |
| 12 | Bloodfur Bulwark (280063) | 188.7 |  |  |  | 188.7 | 217.1 | 188.7 | 167.4 | 181.2 | 227.1 | 230.2 | top, top shield |  |
| 13 | Demon Guard of Blocking (10366, suffix 1675) | 164.4 |  |  |  | 164.4 | 194.3 | 164.4 | 146.9 | 155.7 | 209.2 | 228.4 | top, top shield |  |
| 14 | Skullflame Shield (1168) | 207.5 | 2.1 |  |  | 209.6 | 228.4 | 209.6 | 178.5 | 194.6 | 219.8 | 193.5 | top, top shield, guide |  |
| 15 | Barrier Shield (18499) | 182.4 |  |  |  | 182.4 | 209.0 | 182.4 | 160.5 | 173.5 | 225.3 | 228.1 | top, top shield |  |
| 16 | Heroic Guard of Blocking (15887, suffix 1676) | 161.9 |  |  |  | 161.9 | 191.5 | 161.9 | 144.9 | 153.4 | 206.8 | 226.3 | top, top shield |  |
| 17 | Burrow Barricade (274418) | 205.5 |  |  |  | 205.5 | 225.9 | 205.5 | 176.2 | 193.0 | 212.3 | 188.2 | top, top shield |  |
| 18 | Avalanchion's Stony Hide (18673) | 205.4 |  |  |  | 205.4 | 225.9 | 205.4 | 177.3 | 195.0 | 218.2 | 193.8 | top, top shield |  |
| 19 | Antique Bulwark (281637) | 205.5 |  |  |  | 205.5 | 225.5 | 205.5 | 188.9 | 197.2 | 223.1 | 213.8 | top, top shield |  |
| 20 | Argent Defender (13243) | 204.6 |  |  |  | 204.6 | 224.5 | 204.6 | 174.8 | 191.3 | 212.9 | 188.6 | top |  |
| 21 | Husk of Nerub'enkan (13529) | 204.7 |  |  |  | 204.7 | 224.5 | 204.7 | 178.7 | 193.0 | 215.1 | 195.3 | top |  |
| 22 | Dreadguard's Protector (18756) | 205.7 |  |  |  | 205.7 | 224.5 | 205.7 | 175.2 | 190.6 | 215.0 | 191.0 | top, top shield |  |
| 23 | Intricately Runed Shield (18696) | 204.7 |  |  |  | 204.7 | 224.1 | 204.7 | 176.2 | 193.7 | 223.1 | 198.2 | top, top shield |  |
| 24 | Blackskull Shield (1169) | 207.2 |  |  |  | 207.2 | 222.7 | 207.2 | 176.2 | 195.6 | 217.1 | 195.8 | top, top shield |  |
| 25 | Plague Defiled Buckler (276456) | 203.1 |  |  |  | 203.1 | 222.3 | 203.1 | 174.5 | 190.3 | 211.3 | 188.3 | top |  |
| 26 | Engraved Wall of Blocking (10363, suffix 1674) | 156.8 |  |  |  | 156.8 | 185.9 | 156.8 | 140.5 | 148.6 | 200.9 | 221.2 | top, top shield |  |
| 27 | Glorious Shield of Blocking (14973, suffix 1674) | 156.8 |  |  |  | 156.8 | 185.9 | 156.8 | 140.5 | 148.6 | 200.9 | 221.2 | top |  |
| 28 | Milli's Shield (18535) | 201.8 |  |  |  | 201.8 | 220.9 | 201.8 | 171.8 | 187.6 | 209.6 | 185.6 | top |  |
| 29 | Raptorscale Bulwark (280014) | 202.5 |  |  |  | 202.5 | 220.7 | 202.5 | 176.8 | 195.3 | 220.1 | 204.3 | top, top shield |  |
| 30 | Triumphant Shield of the Defender (15687, suffix 990423) | 200.8 |  |  |  | 200.8 | 220.3 | 200.8 | 178.8 | 190.9 | 214.3 | 198.3 | top |  |
| 30 | Triumphant Shield of the Monkey (15687, suffix 614) | 201.5 |  |  |  | 201.5 | 219.1 | 201.5 | 178.8 | 192.7 | 213.7 | 200.3 | top |  |
| 31 | Rhombeard Protector (13205) | 201.7 |  |  |  | 201.7 | 220.1 | 201.7 | 173.1 | 187.3 | 210.6 | 188.0 | top |  |
| 32 | Emerald Shield of Blocking (10365, suffix 1674) | 154.2 |  |  |  | 154.2 | 183.1 | 154.2 | 138.3 | 146.2 | 198.1 | 218.6 | top |  |
| 33 | Crest of Supremacy (10835) | 200.3 |  |  |  | 200.3 | 218.3 | 200.3 | 183.3 | 191.8 | 216.6 | 208.6 | top, top shield |  |
| 35 | Ornate Shield of Blocking (10362, suffix 1674) | 151.6 |  |  |  | 151.6 | 180.3 | 151.6 | 136.0 | 143.7 | 195.1 | 216.0 | top |  |
| 36 | Templar Shield of Blocking (10364, suffix 1674) | 151.6 |  |  |  | 151.6 | 180.3 | 151.6 | 136.0 | 143.7 | 195.1 | 216.0 | top |  |
| 38 | Lofty Shield of Blocking (14930, suffix 1672) | 148.6 |  |  |  | 148.6 | 177.0 | 148.6 | 133.4 | 140.9 | 191.8 | 213.0 | top |  |
| 44 | High Chief's Shield of Blocking (14964, suffix 1672) | 146.1 |  |  |  | 146.1 | 174.3 | 146.1 | 131.3 | 138.5 | 188.9 | 210.5 | top |  |
| 88 | Book of the Dead (13353) | 17.7 | 17.8 |  |  | 35.6 | 38.3 | 35.6 | 36.9 | 37.9 | 34.9 | 35.1 | top held |  |
| 89 | Skull of Burning Shadows (13524) | 4.3 |  |  |  | 4.3 | 37.6 | 4.3 | 5.2 | 5.8 | 5.3 | 4.0 | top held |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 23.5 |  |  |  | 23.5 | 25.0 | 23.5 | 28.7 | 28.9 | 26.5 | 35.1 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 23.5 |  |  |  | 23.5 | 25.0 | 23.5 | 28.7 | 28.9 | 26.5 | 35.1 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 23.5 |  |  |  | 23.5 | 25.0 | 23.5 | 28.7 | 28.9 | 26.5 | 35.1 | top held |  |
| 93 | Tome of Knowledge (13385) | 24.7 |  |  |  | 24.7 | 26.7 | 24.7 | 28.9 | 28.7 | 27.1 | 33.6 | top held |  |
| 94 | Tome of the Darkspear Prophecy (272087) | 28.6 |  |  |  | 28.6 | 33.3 | 28.6 | 29.3 | 32.1 | 27.1 | 26.1 | top held |  |
| 95 | Cloud Stone (17737) | 4.4 |  |  |  | 4.4 | 32.0 | 4.4 | 4.8 | 4.5 | 4.1 | 4.6 | top held |  |
| 96 | Elegant Scepter of the Monkey (15940, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top held |  |
| 97 | Bonecaster's Star of the Monkey (15986, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top held |  |
| 98 | Astral Orb of the Monkey (15987, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top held |  |
| 99 | Resplendent Orb of the Monkey (15988, suffix 611) | 21.4 |  |  |  | 21.4 | 22.7 | 21.4 | 26.1 | 26.2 | 24.1 | 31.9 | top held |  |
| 103 | Arachnidian Branch of Agility (15985, suffix 212) | 12.6 |  |  |  | 12.6 | 11.3 | 12.6 | 19.0 | 16.9 | 17.6 | 29.6 | top held |  |
| 106 | Scepter of Interminable Focus (22329) | 16.3 |  |  |  | 16.3 | 28.1 | 16.3 | 12.9 | 13.4 | 15.9 | 17.1 | top held |  |
| 107 | Tome of the Darkspear Prophecy (272088) | 22.8 |  |  |  | 22.8 | 26.7 | 22.8 | 23.5 | 25.7 | 21.6 | 20.8 | top held |  |
| 108 | Brightly Glowing Stone (18523) | 22.5 |  |  |  | 22.5 | 26.0 | 22.5 | 22.7 | 25.1 | 21.3 | 20.3 | top held |  |
| 110 | Tome of the Lost (22253) | 22.7 |  |  |  | 22.7 | 25.7 | 22.7 | 23.2 | 24.5 | 22.0 | 21.6 | top held |  |
| 114 | Faintly Glowing Orb (279912) | 22.2 |  |  |  | 22.2 | 25.1 | 22.2 | 22.4 | 24.8 | 21.1 | 20.4 | top held |  |
| 127 | Furbolg Medicine Pouch (16768) | 12.3 |  |  |  | 12.3 | 14.6 | 12.3 | 12.5 | 14.2 | 11.5 | 10.8 | unvalued: unmodelled use |  |
| 146 | Testament of Hope (13315) | 3.4 |  |  |  | 3.4 | 3.4 | 3.4 | 3.4 | 3.5 | 3.4 | 3.6 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -10.2 |  |  |  | -10.2 | -9.1 | -10.2 | -16.6 | -14.2 | -15.5 | -27.7 | unvalued: unmodelled use |  |

## ranged (6 of 6 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 10.6 |  |  | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 0.4 |  |  | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | 0.4 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

