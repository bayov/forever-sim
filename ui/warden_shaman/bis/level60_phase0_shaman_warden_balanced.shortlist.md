# Shortlist: shaman_warden_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2a1a2004a7d57165b91b`, in 5m2s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 319.0 (below 440 Defense), miss+dodge+parry+block 59.4% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 319.0 (below 440 Defense), miss+dodge+parry+block 59.6% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 15.2196, Crit 5.9943, Block -2.3380, Parry 1.4162, Stamina 0.6167, Defense 0.6131
- below 8% hit: Hit 16.5058, Expertise 14.6416, Crit 3.4613, Parry 1.6417, SpellPenetration 1.5370, Dodge 1.1264
- above 8% hit: Expertise 15.2196, Crit 5.9943, Block -2.3380, Parry 1.4162, Stamina 0.6167, Defense 0.6131
- below 440 Defense: Expertise 13.2442, Dodge 5.6706, Parry 5.4199, Crit 3.9733, Defense 1.3297, SpellPenetration 0.7171
- above 440 Defense: Expertise 16.1103, Dodge 8.6598, Parry 8.3429, Crit 4.2776, Block -1.4245, SpellPenetration 0.8990
- below uncrushable: Expertise 17.2817, Parry 8.0396, Dodge 7.1888, Crit 5.7943, Block 3.6202, Defense 1.2584
- above uncrushable: Expertise 17.2919, Parry 14.4649, Dodge 13.4135, Block 10.3988, Crit 6.1307, Defense 2.1242

## head (42 of 1901 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 23.6 |  |  |  | 23.6 | 56.4 | 23.6 | 24.9 | 23.9 | 26.5 | 30.9 | top |  |
| 2 | Helm of Narv (2245) | 44.1 |  |  |  | 44.1 | 48.2 | 44.1 | 45.9 | 48.1 | 45.4 | 50.2 | top, current |  |
| 3 | Black Dragonscale Helm (252605) | 39.0 |  |  |  | 39.0 | 38.5 | 39.0 | 40.8 | 39.8 | 42.0 | 50.2 | top |  |
| 4 | Beaststalker's Cap (16677) | 38.0 |  |  | 1.9 | 39.8 | 42.8 | 39.8 | 42.8 | 43.6 | 42.0 | 48.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Dinofrill Casque (280019) | 42.0 |  |  |  | 42.0 | 42.6 | 42.0 | 41.6 | 43.6 | 43.2 | 48.4 | top, guide |  |
| 6 | Shapeshifter's Helm (270117) | 28.4 |  |  |  | 28.4 | 30.3 | 28.4 | 37.1 | 33.5 | 35.4 | 48.2 | top |  |
| 7 | Backwood Helm (18421) | 38.8 |  |  |  | 38.8 | 38.2 | 38.8 | 39.2 | 40.0 | 40.9 | 47.5 | top, guide |  |
| 8 | Coif of The Five Thunders (227002) | 40.8 |  |  | 2.1 | 43.0 | 47.4 | 43.0 | 39.9 | 42.4 | 42.0 | 40.6 | top |  |
| 9 | Face of The Five Thunders (227021) | 42.4 |  |  | 2.1 | 44.5 | 46.0 | 44.5 | 40.5 | 42.9 | 43.2 | 41.6 | top |  |
| 10 | Tattered Leather Hood (18698) | 25.8 |  |  |  | 25.8 | 45.1 | 25.8 | 27.2 | 28.9 | 26.2 | 28.9 | top |  |
| 11 | Carrion Scorpid Helm (18479) | 25.1 |  |  |  | 25.1 | 44.5 | 25.1 | 23.1 | 25.1 | 24.0 | 22.1 | top |  |
| 12 | Blue Dragonscale Helm (252604) | 25.2 |  |  |  | 25.2 | 44.2 | 25.2 | 23.4 | 24.1 | 24.6 | 23.2 | top |  |
| 13 | Warbear Helm (252485) | 37.7 |  |  |  | 37.7 | 41.5 | 37.7 | 39.7 | 41.9 | 38.8 | 42.7 | top |  |
| 14 | Skyfury Helm (20134) | 42.1 |  |  |  | 42.1 | 42.1 | 42.1 | 37.0 | 39.7 | 40.7 | 39.2 | top |  |
| 15 | Savage Gladiator Helm (11729) | 35.6 |  |  | 2.8 | 38.5 | 42.0 | 38.5 | 39.1 | 41.2 | 39.1 | 41.8 | top, guide |  |
| 16 | Shadowcraft Cap (16707) | 29.4 |  |  | 1.7 | 31.1 | 32.8 | 31.1 | 34.7 | 35.4 | 33.7 | 41.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Crown of Tyranny (13359) | 39.0 |  |  |  | 39.0 | 40.9 | 39.0 | 34.5 | 37.6 | 37.1 | 34.9 | top |  |
| 18 | Triumphant Skullcap of the Monkey (15684, suffix 638) | 32.8 |  |  |  | 32.8 | 35.1 | 32.8 | 35.1 | 36.0 | 34.8 | 40.8 | top |  |
| 19 | Crown of The Five Thunders (227013) | 37.4 |  |  | 2.1 | 39.5 | 40.6 | 39.5 | 35.9 | 38.4 | 38.1 | 36.8 | top |  |
| 20 | Masterwork Circlet of Agility (10272, suffix 370) | 24.9 |  |  |  | 24.9 | 24.7 | 24.9 | 29.1 | 27.9 | 29.4 | 39.9 | top |  |
| 20 | Masterwork Circlet of the Beast (10272, suffix 990574) | 31.7 |  |  |  | 31.7 | 34.6 | 31.7 | 32.1 | 33.8 | 32.5 | 35.0 | top |  |
| 20 | Masterwork Circlet of the Monkey (10272, suffix 635) | 31.5 |  |  |  | 31.5 | 33.8 | 31.5 | 33.6 | 34.6 | 33.5 | 39.0 | top |  |
| 21 | Mercurial Circlet of the Monkey (10160, suffix 635) | 31.3 |  |  |  | 31.3 | 33.6 | 31.3 | 33.5 | 34.4 | 33.2 | 38.9 | top |  |
| 22 | Magnificent Helmet of the Monkey (15670, suffix 635) | 31.1 |  |  |  | 31.1 | 33.4 | 31.1 | 33.4 | 34.2 | 33.1 | 38.7 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 36.4 |  |  |  | 36.4 | 38.7 | 36.4 | 33.4 | 38.2 | 37.4 | 36.0 | top, unvalued: set not in the sim |  |
| 24 | Braincage (12549) | 19.5 |  |  |  | 19.5 | 38.4 | 19.5 | 18.4 | 19.4 | 18.9 | 17.8 | top |  |
| 25 | Bone Ring Helm (14539) | 32.4 |  |  |  | 32.4 | 36.7 | 32.4 | 35.7 | 36.2 | 34.5 | 38.2 | top |  |
| 26 | Ghostshroud (11925) | 28.9 |  |  |  | 28.9 | 30.9 | 28.9 | 32.5 | 33.1 | 31.6 | 38.1 | top |  |
| 27 | Coif of Elements (16667) | 32.0 |  |  | 2.2 | 34.2 | 38.0 | 34.2 | 32.9 | 34.6 | 33.3 | 31.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Scarlet Executioner's Guise (284086) | 12.4 |  |  |  | 12.4 | 37.5 | 12.4 | 11.0 | 11.5 | 12.5 | 12.0 | top |  |
| 29 | Impenetrable Helmet of Agility (15664, suffix 368) | 23.4 |  |  |  | 23.4 | 23.3 | 23.4 | 27.4 | 26.1 | 27.6 | 37.4 | top |  |
| 30 | Engraved Helm of Agility (10235, suffix 368) | 23.3 |  |  |  | 23.3 | 23.1 | 23.3 | 27.2 | 26.0 | 27.4 | 37.2 | top |  |
| 35 | Warstrike Helmet (14814) | 31.7 |  |  |  | 31.7 | 35.1 | 31.7 | 32.1 | 34.1 | 32.0 | 34.0 | top |  |
| 37 | Helm of Latent Power (18807) | 34.1 |  |  |  | 34.1 | 34.7 | 34.1 | 30.4 | 32.5 | 32.9 | 31.6 | top |  |
| 45 | Cap of the Scarlet Savant (12752) | 33.3 |  |  |  | 33.3 | 31.9 | 33.3 | 29.6 | 31.9 | 31.9 | 31.7 | top |  |
| 73 | Dreadmist Mask (16698) | 22.0 |  |  | 2.2 | 24.2 | 27.2 | 24.2 | 24.7 | 25.9 | 23.5 | 23.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Wildheart Cowl (16720) | 20.6 |  |  | 3.3 | 23.9 | 26.2 | 23.9 | 23.6 | 24.7 | 23.3 | 22.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Crown (16686) | 19.5 |  |  | 2.2 | 21.8 | 24.8 | 21.8 | 22.4 | 23.1 | 21.2 | 20.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | The Postmaster's Band (13390) | 19.6 |  |  | 2.0 | 21.6 | 24.2 | 21.6 | 22.1 | 22.9 | 21.1 | 20.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 89 | Devout Crown (16693) | 19.2 |  |  | 2.2 | 21.5 | 24.1 | 21.5 | 22.0 | 23.1 | 20.9 | 20.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Twilight Cultist Cowl (20408) | 2.8 |  |  |  | 2.8 | 3.1 | 2.8 | 2.4 | 2.5 | 2.7 | 2.4 | unvalued: set not in the sim |  |
| 160 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (51 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 7.7 |  |  |  | 7.7 | 8.3 | 7.7 | 19.1 | 18.6 | 19.8 | 34.6 | top, guide |  |
| 2 | Horn of Ve'han (275736) | 9.2 |  |  |  | 9.2 | 32.1 | 9.2 | 12.9 | 11.3 | 12.1 | 16.0 | top |  |
| 3 | Evil Eye Pendant (18381) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | 19.5 | 15.0 | 18.2 | 30.7 | top, guide |  |
| 4 | Star of Mystaria (12103) | 6.2 |  |  |  | 6.2 | 28.6 | 6.2 | 6.5 | 7.1 | 5.9 | 5.9 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 17.1 |  |  |  | 17.1 | 17.4 | 17.1 | 21.4 | 20.7 | 20.1 | 27.9 | top, current |  |
| 6 | Nacreous Shell Necklace (22403) | 8.6 |  |  |  | 8.6 | 26.4 | 8.6 | 8.9 | 9.4 | 8.3 | 8.2 | top |  |
| 7 | Everstaring Abomination Eye (284097) | 8.2 |  |  |  | 8.2 | 26.1 | 8.2 | 8.3 | 9.4 | 7.7 | 7.2 | top |  |
| 8 | Verek's Collar (11755) | 8.0 |  |  |  | 8.0 | 9.7 | 8.0 | 15.3 | 17.5 | 16.5 | 25.1 | top, guide |  |
| 9 | Medallion of Grand Marshal Morris (13091) | 10.4 |  |  |  | 10.4 | 11.8 | 10.4 | 17.6 | 13.4 | 16.6 | 25.0 | top |  |
| 10 | Beads of Ogre Might (22150) | 6.9 |  |  |  | 6.9 | 24.3 | 6.9 | 6.8 | 7.3 | 6.7 | 6.3 | top |  |
| 11 | Prismatic Pendant of Eluding (12048, suffix 1772) | 4.5 |  |  |  | 4.5 | 4.8 | 4.5 | 11.8 | 14.1 | 12.8 | 22.9 | top |  |
| 11 | Prismatic Pendant of the Beast (12048, suffix 990309) | 11.8 |  |  |  | 11.8 | 12.8 | 11.8 | 13.3 | 13.8 | 12.6 | 15.1 | top |  |
| 11 | Prismatic Pendant of the Defender (12048, suffix 990423) | 11.4 |  |  |  | 11.4 | 13.1 | 11.4 | 14.3 | 13.5 | 13.5 | 16.5 | top |  |
| 12 | Jungle Necklace of Eluding (12046, suffix 1769) | 4.0 |  |  |  | 4.0 | 4.3 | 4.0 | 11.1 | 13.5 | 12.2 | 21.9 | top |  |
| 12 | Jungle Necklace of the Defender (12046, suffix 990424) | 10.8 |  |  |  | 10.8 | 12.3 | 10.8 | 13.8 | 12.8 | 12.9 | 16.0 | top |  |
| 13 | Scout's Medallion (19534) | 12.9 |  |  |  | 12.9 | 13.3 | 12.9 | 16.4 | 16.1 | 15.2 | 21.2 | top |  |
| 14 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 3.5 |  |  |  | 3.5 | 4.0 | 3.5 | 10.4 | 12.8 | 11.6 | 20.8 | top |  |
| 15 | Swamp Pendant of Eluding (12045, suffix 1767) | 3.5 |  |  |  | 3.5 | 4.0 | 3.5 | 10.4 | 12.8 | 11.6 | 20.8 | top |  |
| 15 | Swamp Pendant of the Defender (12045, suffix 990244) | 9.9 |  |  |  | 9.9 | 11.3 | 9.9 | 12.8 | 11.8 | 12.1 | 15.2 | top |  |
| 16 | Pendant of Celerity (22340) | 4.5 |  |  |  | 4.5 | 20.6 | 4.5 | 6.8 | 6.0 | 6.3 | 10.6 | top |  |
| 17 | Sentimental Locket (276740) | 3.5 |  |  |  | 3.5 | 20.2 | 3.5 | 3.9 | 4.2 | 3.9 | 3.4 | top |  |
| 18 | Arctic Pendant of Eluding (12044, suffix 1764) | 3.1 |  |  |  | 3.1 | 3.5 | 3.1 | 9.8 | 12.2 | 10.9 | 19.8 | top |  |
| 19 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 19 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 9.9 |  |  |  | 9.9 | 11.3 | 9.9 | 12.8 | 11.8 | 12.1 | 15.2 | top |  |
| 20 | Vermilion Necklace of Eluding (12027, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 20 | Vermilion Necklace of the Defender (12027, suffix 990424) | 10.8 |  |  |  | 10.8 | 12.3 | 10.8 | 13.8 | 12.8 | 12.9 | 16.0 | top |  |
| 20 | Vermilion Necklace of the Monkey (12027, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top |  |
| 21 | Obsidian Pendant of Eluding (12035, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 21 | Obsidian Pendant of the Defender (12035, suffix 990244) | 9.9 |  |  |  | 9.9 | 11.3 | 9.9 | 12.8 | 11.8 | 12.1 | 15.2 | top |  |
| 22 | Granite Necklace of Eluding (12036, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 22 | Granite Necklace of the Defender (12036, suffix 990424) | 10.8 |  |  |  | 10.8 | 12.3 | 10.8 | 13.8 | 12.8 | 12.9 | 16.0 | top |  |
| 22 | Granite Necklace of the Monkey (12036, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top |  |
| 23 | Artifact Seeker's Pendant (277202) | 14.3 |  |  |  | 14.3 | 15.7 | 14.3 | 16.1 | 16.7 | 15.3 | 18.2 | top |  |
| 24 | Mark of Captivity (287024) | 11.5 |  |  |  | 11.5 | 13.1 | 11.5 | 15.0 | 13.6 | 14.2 | 18.1 | top |  |
| 25 | Vanadium Talisman of Eluding (12024, suffix 1757) | 2.2 |  |  |  | 2.2 | 2.8 | 2.2 | 8.4 | 11.1 | 9.7 | 17.6 | top |  |
| 26 | Selenium Chain of Eluding (12025, suffix 1757) | 2.2 |  |  |  | 2.2 | 2.8 | 2.2 | 8.4 | 11.1 | 9.7 | 17.6 | top |  |
| 27 | Marble Necklace of Eluding (12034, suffix 1757) | 2.2 |  |  |  | 2.2 | 2.8 | 2.2 | 8.4 | 11.1 | 9.7 | 17.6 | top |  |
| 28 | Scout's Medallion (19535) | 10.3 |  |  |  | 10.3 | 10.7 | 10.3 | 13.2 | 12.9 | 12.2 | 16.9 | top |  |
| 30 | Woven Ivy Necklace (19159) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | 13.7 | 13.8 | 12.9 | 16.4 | top |  |
| 31 | Lady Maye's Pendant (14558) | 13.7 |  |  |  | 13.7 | 15.8 | 13.7 | 14.4 | 15.1 | 13.2 | 13.2 | top |  |
| 32 | Orb of the Darkmoon (19426) | 12.8 |  |  |  | 12.8 | 14.2 | 12.8 | 12.8 | 13.9 | 12.3 | 12.0 | top |  |
| 33 | Anastari Heirloom (18728) | 10.4 |  |  |  | 10.4 | 14.1 | 10.4 | 10.8 | 12.4 | 10.0 | 9.4 | top |  |
| 34 | Conqueror's Medallion (12059) | 11.6 |  |  |  | 11.6 | 12.5 | 11.6 | 12.7 | 13.2 | 12.1 | 13.9 | top |  |
| 35 | Darkspear Warding Pendant (272072) | 11.7 |  |  |  | 11.7 | 13.8 | 11.7 | 12.2 | 13.3 | 11.1 | 10.7 | top |  |
| 36 | Museum Keeper's Chain (281636) | 11.4 |  |  |  | 11.4 | 13.2 | 11.4 | 11.9 | 12.7 | 11.1 | 10.8 | top |  |
| 37 | Abyssal War Beads (20695) | 11.4 |  |  |  | 11.4 | 13.2 | 11.4 | 11.3 | 12.6 | 10.8 | 10.2 | top |  |
| 38 | Frostwolf Legionnaire's Pendant (19095) | 11.2 |  |  |  | 11.2 | 13.0 | 11.2 | 11.2 | 12.4 | 10.6 | 10.0 | top |  |
| 39 | Barbed Thorn Necklace (18289) | 11.2 |  |  |  | 11.2 | 12.6 | 11.2 | 11.4 | 12.1 | 10.9 | 10.8 | top |  |
| 40 | Emberfury Talisman (12929) | 12.6 |  |  |  | 12.6 | 10.9 | 12.6 | 10.5 | 11.6 | 12.2 | 12.1 | top |  |
| 41 | Beads of Ogre Mojo (22149) | 10.7 |  |  |  | 10.7 | 12.2 | 10.7 | 11.1 | 11.6 | 10.3 | 10.3 | top |  |
| 70 | Lei of Lilies (1315) | 6.6 |  |  |  | 6.6 | 7.3 | 6.6 | 6.7 | 7.7 | 6.2 | 6.0 | unvalued: unmodelled use |  |

## shoulder (41 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Epaulets (272106) | 39.5 |  |  |  | 39.5 | 38.4 | 39.5 | 41.4 | 41.5 | 43.0 | 52.9 | top, guide |  |
| 2 | Defiler's Chain Pauldrons (20158) | 38.2 |  |  | 3.1 | 41.4 | 44.5 | 41.4 | 44.4 | 45.0 | 43.6 | 50.1 | top, current |  |
| 3 | Pauldrons of The Five Thunders (227003) | 27.5 |  |  | 2.1 | 29.6 | 49.4 | 29.6 | 27.9 | 29.6 | 28.6 | 26.9 | top |  |
| 4 | Darkspear Pauldrons (272105) | 32.2 |  |  |  | 32.2 | 30.4 | 32.2 | 35.3 | 35.0 | 36.0 | 46.6 | top |  |
| 5 | Spaulders of The Five Thunders (227019) | 42.0 |  |  | 2.1 | 44.1 | 46.6 | 44.1 | 40.2 | 44.7 | 45.3 | 43.5 | top |  |
| 6 | Savage Gladiator Shoulders (277117) | 23.9 |  |  | 2.8 | 26.6 | 46.0 | 26.6 | 24.6 | 26.7 | 25.6 | 23.7 | top |  |
| 7 | Defiler's Leather Shoulders (20194) | 33.4 |  |  | 2.4 | 35.8 | 38.0 | 35.8 | 37.8 | 38.5 | 37.8 | 43.5 | top |  |
| 8 | Defiler's Mail Pauldrons (20203) | 36.8 |  |  | 2.4 | 39.1 | 42.4 | 39.1 | 39.5 | 40.9 | 39.7 | 42.1 | top |  |
| 9 | Truestrike Shoulders (12927) | 14.6 |  |  |  | 14.6 | 41.0 | 14.6 | 13.4 | 14.6 | 13.9 | 12.8 | top |  |
| 10 | Stratholme Militia Shoulderguard (18742) | 28.9 |  |  |  | 28.9 | 30.2 | 28.9 | 32.1 | 31.9 | 31.9 | 39.6 | top |  |
| 11 | Defiler's Lizardhide Shoulders (20175) | 33.6 |  |  | 1.7 | 35.3 | 38.4 | 35.3 | 36.4 | 37.5 | 36.2 | 39.6 | top |  |
| 12 | Spaulders of Containment (287022) | 37.2 |  |  |  | 37.2 | 39.5 | 37.2 | 33.5 | 38.2 | 38.4 | 36.6 | top |  |
| 13 | Bone Golem Shoulders (18686) | 29.3 |  |  |  | 29.3 | 31.1 | 29.3 | 32.0 | 32.0 | 31.8 | 38.4 | top, guide |  |
| 14 | Hermit's Pauldron (275737) | 15.2 |  |  |  | 15.2 | 37.6 | 15.2 | 13.0 | 13.8 | 14.8 | 13.6 | top |  |
| 15 | Darkspear Shoulderguards (272958) | 32.1 |  |  |  | 32.1 | 36.2 | 32.1 | 30.9 | 32.4 | 31.1 | 29.4 | top |  |
| 16 | Beaststalker's Mantle (16679) | 29.2 |  |  | 1.9 | 31.1 | 33.8 | 31.1 | 31.9 | 33.3 | 31.9 | 34.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Wyrmtongue Shoulders (13358) | 22.4 |  |  |  | 22.4 | 23.1 | 22.4 | 26.8 | 26.2 | 25.9 | 34.6 | top |  |
| 18 | Shadowcraft Spaulders (16708) | 21.1 |  |  | 1.7 | 22.9 | 26.7 | 22.9 | 27.0 | 26.4 | 26.1 | 34.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Naga Scale Spaulders (279829) | 18.7 |  |  |  | 18.7 | 34.4 | 18.7 | 17.1 | 19.0 | 17.7 | 16.1 | top |  |
| 20 | Demondash Spaulders (18320) | 28.6 |  |  |  | 28.6 | 30.7 | 28.6 | 29.8 | 30.6 | 30.2 | 34.2 | top |  |
| 21 | Pauldrons of Elements (16669) | 26.7 |  |  | 2.2 | 28.9 | 34.1 | 28.9 | 27.8 | 29.9 | 28.1 | 26.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Golem Fitted Pauldrons (22212) | 29.0 |  |  |  | 29.0 | 31.6 | 29.0 | 30.4 | 31.5 | 30.1 | 33.9 | top |  |
| 23 | Crystalline Pauldrons (279904) | 30.9 |  |  |  | 30.9 | 33.1 | 30.9 | 27.9 | 30.6 | 29.5 | 27.6 | top |  |
| 24 | Death's Clutch (14503) | 21.4 |  |  |  | 21.4 | 33.0 | 21.4 | 22.9 | 23.2 | 22.6 | 25.9 | top |  |
| 25 | Spaulders of the Unseen (13116) | 21.0 |  |  |  | 21.0 | 21.4 | 21.0 | 25.2 | 24.4 | 24.4 | 32.9 | top |  |
| 26 | Defiler's Epaulets (20176) | 27.1 |  |  | 1.7 | 28.8 | 32.1 | 28.8 | 28.0 | 29.9 | 27.7 | 26.5 | top |  |
| 27 | Masterwork Pauldrons of Agility (10274, suffix 363) | 20.8 |  |  |  | 20.8 | 20.9 | 20.8 | 23.6 | 22.8 | 24.1 | 31.7 | top |  |
| 27 | Masterwork Pauldrons of the Monkey (10274, suffix 622) | 25.9 |  |  |  | 25.9 | 27.9 | 25.9 | 26.9 | 27.9 | 27.1 | 30.8 | top |  |
| 27 | Masterwork Pauldrons of the Monkey (10274, suffix 621) | 25.6 |  |  |  | 25.6 | 27.5 | 25.6 | 27.0 | 27.8 | 27.1 | 31.3 | top |  |
| 28 | Triumphant Shoulder Pads of Agility (15686, suffix 363) | 20.8 |  |  |  | 20.8 | 20.9 | 20.8 | 23.6 | 22.8 | 24.1 | 31.7 | top |  |
| 29 | Wyrmhide Spaulders (12082) | 6.3 |  |  |  | 6.3 | 31.6 | 6.3 | 5.4 | 5.7 | 6.2 | 5.5 | top |  |
| 30 | Mercurial Pauldrons of Agility (10163, suffix 363) | 20.6 |  |  |  | 20.6 | 20.6 | 20.6 | 23.5 | 22.6 | 23.9 | 31.6 | top |  |
| 31 | Stormshroud Shoulders (15058) | 19.4 |  |  | 0.8 | 20.1 | 20.2 | 20.1 | 22.6 | 27.2 | 26.1 | 31.5 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Mantle of The Five Thunders (227011) | 25.6 |  |  | 2.1 | 27.7 | 30.6 | 27.7 | 26.1 | 27.9 | 26.6 | 25.1 | top |  |
| 35 | Golden Mantle of the Dawn (19058) | 26.1 |  |  |  | 26.1 | 28.5 | 26.1 | 27.6 | 28.8 | 27.2 | 30.4 | top |  |
| 67 | Wildheart Spaulders (16718) | 17.6 |  |  | 3.3 | 20.9 | 23.2 | 20.9 | 20.8 | 21.7 | 20.4 | 19.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Mantle (16701) | 18.0 |  |  | 2.2 | 20.2 | 23.0 | 20.2 | 20.4 | 21.6 | 19.6 | 18.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Defias Enforcer's Shoulderpads (276741) | 19.2 |  |  |  | 19.2 | 20.0 | 19.2 | 17.1 | 18.7 | 18.4 | 17.4 | unvalued: set not in the sim |  |
| 96 | Magister's Mantle (16689) | 14.0 |  |  | 2.2 | 16.2 | 18.4 | 16.2 | 16.6 | 17.0 | 15.9 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Mantle (16695) | 11.8 |  |  | 2.2 | 14.0 | 15.5 | 14.0 | 14.3 | 14.6 | 13.7 | 13.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Twilight Cultist Mantle (20406) | 2.6 |  |  |  | 2.6 | 2.9 | 2.6 | 2.1 | 2.3 | 2.5 | 2.2 | unvalued: set not in the sim |  |

## back (44 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 15.2 |  |  |  | 15.2 | 16.2 | 15.2 | 24.0 | 26.5 | 24.6 | 37.5 | top, current |  |
| 2 | Stalwart Cloak (272415) | 14.3 |  |  |  | 14.3 | 32.9 | 14.3 | 13.4 | 15.0 | 13.4 | 12.3 | top |  |
| 3 | Howler's Furs (272414) | 10.1 |  |  |  | 10.1 | 27.8 | 10.1 | 9.5 | 10.2 | 9.6 | 9.1 | top |  |
| 4 | Arcanoweave Cloak (272411) | 8.2 |  |  |  | 8.2 | 25.5 | 8.2 | 8.1 | 8.2 | 8.1 | 8.0 | top |  |
| 5 | Redoubt Cloak (18495) | 15.6 |  |  |  | 15.6 | 17.8 | 15.6 | 20.4 | 18.4 | 19.4 | 24.6 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 14.8 |  |  |  | 14.8 | 15.2 | 14.8 | 18.1 | 17.8 | 17.1 | 23.4 | top |  |
| 7 | Cloak of the Tidemistress (276737) | 12.3 |  |  |  | 12.3 | 22.5 | 12.3 | 11.7 | 13.1 | 11.7 | 10.7 | top |  |
| 8 | Stoneskin Gargoyle Cape (13397) | 18.1 |  |  |  | 18.1 | 19.8 | 18.1 | 19.2 | 20.1 | 18.9 | 21.2 | top, guide |  |
| 9 | Pale Moon Cloak (18734) | 13.5 |  |  |  | 13.5 | 20.4 | 13.5 | 13.8 | 15.2 | 13.3 | 12.2 | top |  |
| 10 | Blisterbane Wrap (12552) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | 15.1 | 14.4 | 14.2 | 20.1 | top |  |
| 11 | Predator's Shroud (287044) | 15.8 |  |  |  | 15.8 | 17.2 | 15.8 | 17.6 | 18.1 | 16.8 | 19.9 | top |  |
| 12 | Cape of the Black Baron (13340) | 10.9 |  |  |  | 10.9 | 10.5 | 10.9 | 13.8 | 12.8 | 13.6 | 19.7 | top |  |
| 13 | Cloak of Flames (3475) | 2.3 |  |  |  | 2.3 | 18.9 | 2.3 | 1.9 | 2.0 | 2.4 | 2.0 | top |  |
| 14 | Cloak of Warding (18413) | 12.7 |  |  |  | 12.7 | 13.8 | 12.7 | 14.6 | 12.8 | 15.5 | 18.7 | top |  |
| 15 | The Emperor's New Cape (11930) | 15.4 |  |  |  | 15.4 | 17.0 | 15.4 | 17.0 | 17.9 | 16.1 | 18.6 | top, guide |  |
| 16 | Shroud of Arcane Mastery (22330) | 12.9 |  |  |  | 12.9 | 18.4 | 12.9 | 13.6 | 15.1 | 12.8 | 12.3 | top |  |
| 17 | Blackveil Cape (11626) | 9.6 |  |  |  | 9.6 | 9.0 | 9.6 | 12.3 | 11.4 | 12.1 | 17.9 | top |  |
| 18 | Dark Phantom Cape (13122) | 8.7 |  |  |  | 8.7 | 8.0 | 8.7 | 11.8 | 10.8 | 11.2 | 17.6 | top |  |
| 19 | Master's Cloak of the Defender (10249, suffix 990424) | 12.6 |  |  |  | 12.6 | 14.2 | 12.6 | 15.2 | 14.3 | 14.6 | 17.4 | top |  |
| 19 | Master's Cloak of the Monkey (10249, suffix 611) | 12.4 |  |  |  | 12.4 | 13.2 | 12.4 | 14.5 | 14.7 | 13.7 | 17.4 | top |  |
| 20 | Adventurer's Cape of the Defender (10258, suffix 990424) | 12.6 |  |  |  | 12.6 | 14.2 | 12.6 | 15.2 | 14.3 | 14.6 | 17.4 | top |  |
| 21 | Masterwork Cape of the Defender (10267, suffix 990424) | 12.6 |  |  |  | 12.6 | 14.2 | 12.6 | 15.2 | 14.3 | 14.6 | 17.4 | top |  |
| 21 | Masterwork Cape of the Monkey (10267, suffix 611) | 12.4 |  |  |  | 12.4 | 13.2 | 12.4 | 14.5 | 14.7 | 13.7 | 17.4 | top |  |
| 22 | Supreme Cape of the Defender (15437, suffix 990424) | 12.6 |  |  |  | 12.6 | 14.2 | 12.6 | 15.2 | 14.3 | 14.6 | 17.4 | top |  |
| 22 | Supreme Cape of the Monkey (15437, suffix 611) | 12.4 |  |  |  | 12.4 | 13.2 | 12.4 | 14.5 | 14.7 | 13.7 | 17.4 | top |  |
| 23 | Bloodmoon Cloak (12967) | 14.5 |  |  |  | 14.5 | 16.9 | 14.5 | 16.4 | 16.5 | 15.5 | 17.4 | top |  |
| 24 | Mighty Cloak of Agility (10148, suffix 267) | 8.4 |  |  |  | 8.4 | 7.9 | 8.4 | 11.6 | 10.6 | 11.1 | 17.2 | top |  |
| 24 | Mighty Cloak of the Defender (10148, suffix 990244) | 11.7 |  |  |  | 11.7 | 13.2 | 11.7 | 14.2 | 13.3 | 13.7 | 16.6 | top |  |
| 25 | Mercurial Cloak of Agility (10159, suffix 267) | 8.4 |  |  |  | 8.4 | 7.9 | 8.4 | 11.6 | 10.6 | 11.1 | 17.2 | top |  |
| 25 | Mercurial Cloak of the Defender (10159, suffix 990244) | 11.7 |  |  |  | 11.7 | 13.2 | 11.7 | 14.2 | 13.3 | 13.7 | 16.6 | top |  |
| 25 | Mercurial Cloak of the Monkey (10159, suffix 610) | 11.9 |  |  |  | 11.9 | 12.8 | 11.9 | 13.8 | 14.1 | 13.1 | 16.3 | top |  |
| 26 | Triumphant Cloak of Agility (15681, suffix 267) | 8.4 |  |  |  | 8.4 | 7.9 | 8.4 | 11.6 | 10.6 | 11.1 | 17.2 | top |  |
| 26 | Triumphant Cloak of the Defender (15681, suffix 990244) | 11.7 |  |  |  | 11.7 | 13.2 | 11.7 | 14.2 | 13.3 | 13.7 | 16.6 | top |  |
| 27 | Chromatic Cloak (18509) | 16.9 |  |  |  | 16.9 | 15.8 | 16.9 | 15.2 | 16.8 | 16.8 | 15.8 | top |  |
| 28 | Deathguard's Cloak (20068) | 14.9 |  |  |  | 14.9 | 16.3 | 14.9 | 15.5 | 16.1 | 15.3 | 16.8 | top |  |
| 30 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 11.7 |  |  |  | 11.7 | 13.2 | 11.7 | 14.2 | 13.3 | 13.7 | 16.6 | top |  |
| 31 | Eternal Cloak of the Defender (14331, suffix 990244) | 11.7 |  |  |  | 11.7 | 13.2 | 11.7 | 14.2 | 13.3 | 13.7 | 16.6 | top |  |
| 35 | Phantasmal Cloak (18689) | 14.7 |  |  |  | 14.7 | 16.6 | 14.7 | 13.8 | 14.9 | 14.2 | 13.2 | top |  |
| 46 | Regal Direhorn Drape (280045) | 13.9 |  |  |  | 13.9 | 15.6 | 13.9 | 13.4 | 14.6 | 13.3 | 12.7 | top |  |
| 47 | Hide of the Wild (18510) | 13.2 |  |  |  | 13.2 | 14.9 | 13.2 | 13.2 | 13.9 | 12.8 | 12.3 | top |  |
| 48 | Armswake Cloak (13203) | 12.9 |  |  |  | 12.9 | 14.8 | 12.9 | 12.6 | 13.9 | 12.2 | 11.4 | top |  |
| 49 | Graverot Cape (11677) | 12.9 |  |  |  | 12.9 | 14.8 | 12.9 | 12.4 | 14.0 | 12.2 | 11.2 | top |  |
| 50 | Horseman's Unyielding Shroud (284100) | 12.9 |  |  |  | 12.9 | 14.7 | 12.9 | 12.4 | 13.7 | 12.3 | 11.6 | top |  |
| 51 | Nightfall Drape (12465) | 12.7 |  |  |  | 12.7 | 14.6 | 12.7 | 12.5 | 13.8 | 12.1 | 11.3 | top |  |

## chest (45 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Furbolg Rib Protector (280084) | 33.4 |  |  |  | 33.4 | 60.3 | 33.4 | 35.5 | 36.2 | 35.7 | 42.0 | top, guide |  |
| 2 | Onyxia Scale Breastplate (15141) | 54.0 |  |  |  | 54.0 | 55.0 | 54.0 | 51.5 | 53.4 | 55.2 | 58.8 | top, current |  |
| 3 | Breastplate of Bloodthirst (12757) | 38.0 |  |  |  | 38.0 | 56.2 | 38.0 | 43.0 | 43.0 | 42.1 | 52.8 | top |  |
| 4 | Savage Gladiator Chain (11726) | 46.7 |  |  | 2.8 | 49.5 | 48.7 | 49.5 | 46.7 | 48.6 | 50.5 | 54.3 | top, guide |  |
| 5 | Dawn Armor (252483) | 31.1 |  |  |  | 31.1 | 44.0 | 31.1 | 36.0 | 34.0 | 37.1 | 52.2 | top |  |
| 6 | Beaststalker's Tunic (16674) | 41.1 |  |  | 1.9 | 43.0 | 45.8 | 43.0 | 45.4 | 46.0 | 45.5 | 52.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Ogre Forged Hauberk (18530) | 43.2 |  |  |  | 43.2 | 43.1 | 43.2 | 43.2 | 44.0 | 45.5 | 52.0 | top, guide |  |
| 8 | Chain of The Five Thunders (227024) | 46.4 |  |  | 2.1 | 48.5 | 50.8 | 48.5 | 44.1 | 46.7 | 47.2 | 45.1 | top |  |
| 9 | Vest of The Five Thunders (227004) | 39.5 |  |  | 2.1 | 41.6 | 50.7 | 41.6 | 40.4 | 43.4 | 40.9 | 38.8 | top |  |
| 10 | Cutthroat Chestguard (276739) | 30.2 |  |  |  | 30.2 | 50.5 | 30.2 | 27.6 | 30.2 | 28.8 | 26.4 | top |  |
| 11 | Robes of Dark Summons (280057) | 17.9 |  |  |  | 17.9 | 49.9 | 17.9 | 17.3 | 18.9 | 17.1 | 16.2 | top |  |
| 12 | Songbird Blouse (13378) | 33.0 |  |  |  | 33.0 | 36.2 | 33.0 | 39.0 | 37.2 | 38.3 | 47.0 | top |  |
| 13 | Scales of the Devourer (282027) | 41.5 |  |  |  | 41.5 | 44.7 | 41.5 | 41.7 | 43.2 | 42.8 | 46.1 | top |  |
| 14 | Bloodmail Hauberk (14611) | 32.5 |  |  | 2.8 | 35.2 | 39.5 | 35.2 | 38.1 | 43.2 | 41.0 | 45.1 | top |  |
| 15 | Vest of Elements (16666) | 36.6 |  |  | 2.2 | 38.9 | 45.0 | 38.9 | 37.1 | 39.5 | 37.9 | 35.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Tunic of The Five Thunders (227016) | 40.6 |  |  | 2.1 | 42.8 | 44.2 | 42.8 | 38.5 | 41.2 | 41.2 | 39.5 | top |  |
| 17 | Breastplate of the Chosen (13090) | 38.6 |  |  |  | 38.6 | 41.5 | 38.6 | 39.4 | 40.5 | 40.0 | 44.0 | top |  |
| 18 | Masterwork Breastplate of Agility (10266, suffix 371) | 28.6 |  |  |  | 28.6 | 28.6 | 28.6 | 32.5 | 31.4 | 33.1 | 43.7 | top |  |
| 18 | Masterwork Breastplate of the Beast (10266, suffix 990594) | 36.0 |  |  |  | 36.0 | 39.4 | 36.0 | 36.1 | 38.0 | 36.8 | 39.3 | top |  |
| 18 | Masterwork Breastplate of the Monkey (10266, suffix 638) | 35.9 |  |  |  | 35.9 | 38.5 | 35.9 | 37.6 | 38.8 | 37.8 | 43.4 | top |  |
| 19 | Triumphant Chestpiece of Agility (15680, suffix 371) | 28.6 |  |  |  | 28.6 | 28.6 | 28.6 | 32.5 | 31.4 | 33.1 | 43.7 | top |  |
| 19 | Triumphant Chestpiece of the Beast (15680, suffix 990594) | 36.0 |  |  |  | 36.0 | 39.4 | 36.0 | 36.1 | 38.0 | 36.8 | 39.3 | top |  |
| 19 | Triumphant Chestpiece of the Monkey (15680, suffix 638) | 35.9 |  |  |  | 35.9 | 38.5 | 35.9 | 37.6 | 38.8 | 37.8 | 43.4 | top |  |
| 20 | Shadowcraft Tunic (16721) | 27.9 |  |  | 1.7 | 29.7 | 43.5 | 29.7 | 34.4 | 34.1 | 33.4 | 43.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Mercurial Breastplate of Agility (10157, suffix 371) | 28.4 |  |  |  | 28.4 | 28.4 | 28.4 | 32.4 | 31.1 | 33.0 | 43.5 | top |  |
| 21 | Mercurial Breastplate of the Monkey (10157, suffix 638) | 35.6 |  |  |  | 35.6 | 38.2 | 35.6 | 37.5 | 38.6 | 37.5 | 43.2 | top |  |
| 22 | Hyena Hide Jerkin (18478) | 26.0 |  |  |  | 26.0 | 27.7 | 26.0 | 33.3 | 30.4 | 32.3 | 43.5 | top |  |
| 23 | Royal Decorated Armor (11820) | 39.0 |  |  |  | 39.0 | 42.9 | 39.0 | 39.1 | 41.4 | 39.5 | 41.9 | top |  |
| 24 | Magnificent Breastplate of Agility (15669, suffix 370) | 27.5 |  |  |  | 27.5 | 27.5 | 27.5 | 31.3 | 30.1 | 31.9 | 42.1 | top |  |
| 24 | Magnificent Breastplate of the Beast (15669, suffix 990574) | 34.3 |  |  |  | 34.3 | 37.5 | 34.3 | 34.2 | 36.0 | 34.9 | 37.1 | top |  |
| 24 | Magnificent Breastplate of the Monkey (15669, suffix 635) | 34.1 |  |  |  | 34.1 | 36.6 | 34.1 | 35.8 | 36.9 | 36.0 | 41.2 | top |  |
| 25 | Impenetrable Breastplate of Agility (15660, suffix 370) | 27.3 |  |  |  | 27.3 | 27.3 | 27.3 | 31.1 | 29.9 | 31.6 | 41.9 | top |  |
| 25 | Impenetrable Breastplate of the Beast (15660, suffix 990574) | 34.0 |  |  |  | 34.0 | 37.2 | 34.0 | 34.1 | 35.9 | 34.7 | 37.0 | top |  |
| 25 | Impenetrable Breastplate of the Monkey (15660, suffix 635) | 33.9 |  |  |  | 33.9 | 36.4 | 33.9 | 35.6 | 36.7 | 35.7 | 41.0 | top |  |
| 26 | Atal'ai Breastplate of the Monkey (10784, suffix 632) | 34.5 |  |  |  | 34.5 | 37.0 | 34.5 | 35.9 | 36.9 | 36.2 | 41.2 | top |  |
| 36 | Defias Enforcer's Chest (287020) | 27.0 |  |  |  | 27.0 | 27.9 | 27.0 | 30.6 | 30.4 | 30.4 | 38.5 | unvalued: set not in the sim |  |
| 66 | Stormshroud Armor (15056) | 19.6 |  |  | 0.8 | 20.4 | 16.8 | 20.4 | 20.4 | 24.5 | 26.6 | 32.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 68 | Dreadmist Robe (16700) | 23.4 |  |  | 2.2 | 25.7 | 31.9 | 25.7 | 26.4 | 28.6 | 25.0 | 24.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Wildheart Vest (16706) | 22.4 |  |  | 3.3 | 25.6 | 28.4 | 25.6 | 25.2 | 26.7 | 24.8 | 24.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dragonscale Breastplate (8367) | 23.8 |  |  |  | 23.8 | 26.8 | 23.8 | 22.1 | 24.3 | 23.1 | 20.8 | unvalued: unmodelled use |  |
| 96 | The Postmaster's Tunic (13388) | 21.8 |  |  | 2.0 | 23.8 | 26.6 | 23.8 | 24.0 | 25.2 | 23.1 | 22.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 101 | Cadaverous Armor (14637) | 20.6 |  |  | 0.7 | 21.2 | 23.7 | 21.2 | 22.1 | 24.9 | 23.9 | 25.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 110 | Devout Robe (16690) | 20.1 |  |  | 2.2 | 22.4 | 25.1 | 22.4 | 22.7 | 23.8 | 21.6 | 21.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Robes (16688) | 19.7 |  |  | 2.2 | 21.9 | 24.6 | 21.9 | 22.4 | 23.1 | 21.4 | 21.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Twilight Cultist Robe (20407) | 3.5 |  |  |  | 3.5 | 3.8 | 3.5 | 2.9 | 3.1 | 3.3 | 2.9 | unvalued: set not in the sim |  |

## wrist (40 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Time-Forgotten Bindings (287041) | 15.1 |  |  |  | 15.1 | 33.6 | 15.1 | 14.0 | 15.6 | 14.2 | 13.1 | top |  |
| 2 | Blackmist Armguards (12966) | 14.1 |  |  |  | 14.1 | 32.6 | 14.1 | 13.9 | 15.4 | 13.7 | 12.4 | top |  |
| 3 | Slashclaw Bracers (13211) | 14.7 |  |  |  | 14.7 | 32.0 | 14.7 | 15.2 | 15.7 | 15.3 | 17.4 | top, guide |  |
| 4 | Forest Stalker's Bracers (19587) | 19.9 |  |  |  | 19.9 | 20.4 | 19.9 | 23.5 | 22.9 | 22.9 | 30.3 | top, current |  |
| 5 | Beaststalker's Bindings (16681) | 18.4 |  |  | 1.9 | 20.1 | 20.9 | 20.1 | 22.5 | 22.4 | 22.2 | 27.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Forest Stalker's Bracers (19589) | 17.4 |  |  |  | 17.4 | 17.9 | 17.4 | 20.6 | 20.1 | 20.1 | 26.8 | top |  |
| 7 | Bindings of The Five Thunders (227001) | 18.9 |  |  | 2.1 | 21.1 | 26.1 | 21.1 | 20.6 | 22.2 | 20.8 | 19.7 | top |  |
| 8 | Magistrate's Cuffs (18726) | 16.8 |  |  |  | 16.8 | 19.1 | 16.8 | 21.4 | 19.5 | 20.6 | 25.7 | top |  |
| 9 | Bands of The Five Thunders (227017) | 20.3 |  |  | 2.1 | 22.4 | 24.9 | 22.4 | 21.4 | 22.6 | 21.9 | 20.8 | top |  |
| 10 | Shadowcraft Bracers (16710) | 14.2 |  |  | 1.7 | 16.0 | 16.4 | 16.0 | 18.9 | 18.6 | 18.2 | 24.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Blackmaw Bindings (287030) | 15.9 |  |  |  | 15.9 | 15.9 | 15.9 | 17.9 | 17.4 | 18.1 | 23.4 | top |  |
| 12 | Bindings of Elements (16671) | 14.4 |  |  | 2.2 | 16.7 | 23.3 | 16.7 | 15.9 | 16.9 | 16.1 | 15.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Satyrhide Armbands (270125) | 15.2 |  |  |  | 15.2 | 15.5 | 15.2 | 17.6 | 16.8 | 17.4 | 22.7 | top |  |
| 14 | Marksman Bands (18296) | 16.9 |  |  |  | 16.9 | 17.8 | 16.9 | 18.6 | 18.8 | 18.4 | 22.5 | top |  |
| 15 | Rubicund Armguards (11679) | 19.4 |  |  |  | 19.4 | 21.3 | 19.4 | 20.4 | 21.2 | 19.9 | 22.1 | top, guide |  |
| 16 | Malefic Bracers (18700) | 17.1 |  |  |  | 17.1 | 18.9 | 17.1 | 19.4 | 19.6 | 18.6 | 21.9 | top |  |
| 17 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 17.4 |  |  |  | 17.4 | 18.6 | 17.4 | 18.5 | 19.1 | 18.8 | 21.6 | top |  |
| 18 | Deepfury Bracers (13120) | 13.2 |  |  |  | 13.2 | 13.3 | 13.2 | 16.1 | 15.5 | 15.7 | 21.6 | top |  |
| 19 | Masterwork Bracers of the Beast (10265, suffix 990420) | 17.1 |  |  |  | 17.1 | 18.8 | 17.1 | 17.4 | 18.3 | 17.6 | 18.9 | top |  |
| 19 | Masterwork Bracers of the Monkey (10265, suffix 611) | 17.1 |  |  |  | 17.1 | 18.4 | 17.1 | 18.4 | 18.9 | 18.2 | 21.4 | top |  |
| 20 | Demon Howl Wristguards (18394) | 18.8 |  |  |  | 18.8 | 21.4 | 18.8 | 17.6 | 19.4 | 17.8 | 16.2 | top |  |
| 21 | Lordly Armguards (13135) | 18.5 |  |  |  | 18.5 | 19.9 | 18.5 | 19.1 | 19.7 | 19.2 | 21.4 | top |  |
| 22 | Windtalker's Wristguards (19582) | 19.4 |  |  |  | 19.4 | 21.4 | 19.4 | 18.0 | 19.1 | 18.7 | 17.7 | top |  |
| 23 | Triumphant Bracers of the Monkey (15679, suffix 611) | 17.1 |  |  |  | 17.1 | 18.4 | 17.1 | 18.4 | 18.9 | 18.2 | 21.4 | top |  |
| 24 | Mercurial Bracers of Agility (10156, suffix 267) | 13.1 |  |  |  | 13.1 | 12.9 | 13.1 | 15.4 | 14.7 | 15.5 | 21.1 | top |  |
| 24 | Mercurial Bracers of the Beast (10156, suffix 990420) | 17.0 |  |  |  | 17.0 | 18.6 | 17.0 | 17.3 | 18.1 | 17.4 | 18.8 | top |  |
| 24 | Mercurial Bracers of the Monkey (10156, suffix 610) | 16.6 |  |  |  | 16.6 | 17.9 | 16.6 | 17.6 | 18.1 | 17.4 | 20.2 | top |  |
| 24 | Mercurial Bracers of the Monkey (10156, suffix 609) | 16.4 |  |  |  | 16.4 | 17.5 | 16.4 | 17.6 | 18.1 | 17.5 | 20.7 | top |  |
| 25 | Magnificent Bracers of Agility (15668, suffix 267) | 12.9 |  |  |  | 12.9 | 12.8 | 12.9 | 15.2 | 14.5 | 15.3 | 21.0 | top |  |
| 26 | Wristguards of Renown (22204) | 16.1 |  |  |  | 16.1 | 17.1 | 16.1 | 17.8 | 18.1 | 17.4 | 20.9 | top |  |
| 27 | Bracers of the Eclipse (18375) | 16.1 |  |  |  | 16.1 | 17.0 | 16.1 | 17.6 | 17.8 | 17.3 | 20.9 | top |  |
| 28 | Yeti Hide Bracers (19113) | 17.4 |  |  |  | 17.4 | 18.9 | 17.4 | 18.6 | 19.4 | 18.1 | 20.6 | top |  |
| 29 | Bracers of The Five Thunders (227009) | 16.4 |  |  | 2.1 | 18.6 | 20.4 | 18.6 | 17.8 | 18.9 | 18.0 | 17.1 | top |  |
| 31 | Shamanic Wristguards (280069) | 17.8 |  |  |  | 17.8 | 20.1 | 17.8 | 17.0 | 18.4 | 17.0 | 16.0 | top |  |
| 33 | Seascale Bracers (276736) | 15.4 |  |  |  | 15.4 | 19.9 | 15.4 | 14.8 | 16.4 | 15.2 | 14.1 | top |  |
| 37 | Brazecore Armguards (13179) | 17.6 |  |  |  | 17.6 | 19.4 | 17.6 | 16.6 | 17.9 | 16.9 | 16.0 | top |  |
| 67 | Dreadmist Bracers (16703) | 11.8 |  |  | 2.2 | 14.1 | 15.8 | 14.1 | 14.3 | 15.2 | 13.6 | 13.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Bindings (16683) | 9.8 |  |  | 2.2 | 12.0 | 15.2 | 12.0 | 12.6 | 13.4 | 11.9 | 11.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Wildheart Bracers (16714) | 8.8 |  |  | 3.3 | 12.1 | 13.2 | 12.1 | 12.1 | 12.0 | 12.1 | 11.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Devout Bracers (16697) | 9.2 |  |  | 2.2 | 11.4 | 12.6 | 11.4 | 11.5 | 12.2 | 11.1 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1738 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Voone's Vice Grips (13963) | 23.2 |  |  |  | 23.2 | 50.1 | 23.2 | 23.7 | 24.9 | 23.8 | 25.9 | top, guide |  |
| 2 | Gauntlets of The Five Thunders (227006) | 24.2 |  |  | 2.1 | 26.3 | 45.8 | 26.3 | 25.2 | 26.8 | 25.4 | 24.2 | top |  |
| 3 | Skyfury Gauntlets (20133) | 28.2 |  |  |  | 28.2 | 44.8 | 28.2 | 24.4 | 26.4 | 27.1 | 25.6 | top |  |
| 4 | Raider Gloves (272099) | 29.6 |  |  |  | 29.6 | 30.6 | 29.6 | 34.6 | 34.2 | 33.6 | 43.9 | top, current | yes |
| 5 | Quickdraw Gloves (18377) | 22.9 |  |  |  | 22.9 | 25.4 | 22.9 | 31.9 | 30.4 | 31.8 | 43.6 | top |  |
| 6 | Storm Gauntlets (12632) | 18.8 | 4.0 |  |  | 22.7 | 41.2 | 22.7 | 21.1 | 22.4 | 22.1 | 20.6 | top |  |
| 7 | Raider Handguards (272101) | 34.6 |  |  |  | 34.6 | 39.0 | 34.6 | 32.8 | 34.9 | 33.4 | 31.3 | top |  |
| 8 | Gauntlets of Deftness (22410) | 29.7 |  |  |  | 29.7 | 31.4 | 29.7 | 32.3 | 32.4 | 32.3 | 39.0 | top, guide |  |
| 9 | Raider Gloves (272100) | 24.9 |  |  |  | 24.9 | 25.8 | 24.9 | 29.3 | 28.9 | 28.5 | 37.3 | top |  |
| 10 | Darkspinner Claws (13532) | 19.6 |  |  |  | 19.6 | 37.0 | 19.6 | 19.0 | 20.9 | 19.1 | 17.2 | top |  |
| 11 | Desertstalkers's Gauntlets (20713) | 29.2 |  |  |  | 29.2 | 31.6 | 29.2 | 31.6 | 32.2 | 31.1 | 36.2 | top |  |
| 12 | Plaguebat Fur Gloves (18744) | 23.6 |  |  |  | 23.6 | 25.4 | 23.6 | 29.3 | 28.2 | 28.0 | 35.5 | top |  |
| 13 | Gauntlets of Elements (16672) | 16.6 |  |  | 2.2 | 18.9 | 35.3 | 18.9 | 17.6 | 18.6 | 18.4 | 17.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Grimm's Packing Gloves (276395) | 14.7 |  |  |  | 14.7 | 33.6 | 14.7 | 14.4 | 16.2 | 13.8 | 12.7 | top |  |
| 15 | Gauntlets of Accuracy (18349) | 17.2 |  |  |  | 17.2 | 33.6 | 17.2 | 18.9 | 18.5 | 19.4 | 24.9 | top |  |
| 16 | Dreadmist Wraps (16705) | 12.9 |  |  | 2.2 | 15.2 | 33.5 | 15.2 | 15.2 | 16.4 | 14.5 | 14.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Beaststalker's Gloves (16676) | 24.9 |  |  | 1.9 | 26.8 | 28.4 | 26.8 | 28.8 | 29.1 | 28.4 | 33.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Compound Gloves (287018) | 14.2 |  |  |  | 14.2 | 32.8 | 14.2 | 13.9 | 15.4 | 13.5 | 12.7 | top |  |
| 19 | Savage Gladiator Grips (11730) | 26.2 |  |  | 2.8 | 29.0 | 31.6 | 29.0 | 29.9 | 30.9 | 29.7 | 32.1 | top |  |
| 20 | Raider Handguards (272102) | 28.5 |  |  |  | 28.5 | 32.1 | 28.5 | 26.9 | 28.6 | 27.4 | 25.7 | top |  |
| 21 | Fists of The Five Thunders (227022) | 29.1 |  |  | 2.1 | 31.2 | 31.4 | 31.2 | 27.8 | 29.4 | 30.3 | 29.2 | top |  |
| 22 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 24.9 |  |  |  | 24.9 | 26.8 | 24.9 | 26.6 | 27.4 | 26.3 | 30.6 | top |  |
| 22 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 24.7 |  |  |  | 24.7 | 26.4 | 24.7 | 26.6 | 27.2 | 26.4 | 31.2 | top |  |
| 23 | Scalegut Clenchers (275616) | 26.6 |  |  |  | 26.6 | 29.1 | 26.6 | 27.7 | 29.1 | 27.3 | 30.3 | top, guide |  |
| 24 | Wastewalker's Gauntlets (20712) | 26.1 |  |  |  | 26.1 | 28.0 | 26.1 | 26.9 | 27.6 | 27.1 | 30.1 | top |  |
| 25 | Bloodmail Gauntlets (14615) | 27.2 |  |  | 2.8 | 30.1 | 30.1 | 30.1 | 26.6 | 28.2 | 29.2 | 28.1 | top |  |
| 26 | Masterwork Gauntlets of Agility (10268, suffix 363) | 18.9 |  |  |  | 18.9 | 18.8 | 18.9 | 22.1 | 21.1 | 22.2 | 30.1 | top |  |
| 26 | Masterwork Gauntlets of the Monkey (10268, suffix 621) | 23.8 |  |  |  | 23.8 | 25.4 | 23.8 | 25.4 | 26.1 | 25.3 | 29.7 | top |  |
| 26 | Masterwork Gauntlets of the Monkey (10268, suffix 622) | 23.9 |  |  |  | 23.9 | 25.8 | 23.9 | 25.4 | 26.1 | 25.2 | 29.2 | top |  |
| 27 | Triumphant Gauntlets of Agility (15682, suffix 363) | 18.9 |  |  |  | 18.9 | 18.8 | 18.9 | 22.1 | 21.1 | 22.2 | 30.1 | top |  |
| 27 | Triumphant Gauntlets of the Monkey (15682, suffix 621) | 23.8 |  |  |  | 23.8 | 25.4 | 23.8 | 25.4 | 26.1 | 25.3 | 29.7 | top |  |
| 28 | Mercurial Gauntlets of the Monkey (10161, suffix 621) | 23.4 |  |  |  | 23.4 | 25.1 | 23.4 | 25.2 | 25.8 | 25.1 | 29.4 | top |  |
| 29 | Edgemaster's Handguards (14551) | 24.2 |  | 3.2 |  | 27.4 | 27.7 | 27.4 | 23.9 | 27.4 | 29.2 | 28.1 | top |  |
| 30 | Albinofur Grips (280026) | 26.9 |  | -2.1 |  | 24.7 | 27.1 | 24.7 | 25.8 | 27.1 | 25.6 | 28.9 | top |  |
| 31 | Timbermaw Brawlers (19049) | 21.6 |  |  |  | 21.6 | 22.6 | 21.6 | 23.7 | 23.6 | 23.8 | 28.9 | top |  |
| 32 | Magnificent Gauntlets of Agility (15672, suffix 362) | 18.1 |  |  |  | 18.1 | 17.9 | 18.1 | 21.1 | 20.1 | 21.2 | 28.7 | top |  |
| 33 | Shadowcraft Gloves (16712) | 19.6 |  |  | 1.7 | 21.4 | 22.1 | 21.4 | 23.6 | 23.8 | 23.3 | 28.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Handguards of Savagery (22343) | 24.7 |  |  |  | 24.7 | 27.8 | 24.7 | 23.1 | 24.6 | 23.8 | 22.2 | top |  |
| 38 | Stonerender Gauntlets (17007) | 24.9 |  |  |  | 24.9 | 27.6 | 24.9 | 23.4 | 24.8 | 24.4 | 22.9 | top |  |
| 41 | Gordok's Gauntlets (18367) | 27.4 |  |  |  | 27.4 | 27.5 | 27.4 | 24.1 | 25.8 | 26.4 | 25.3 | top |  |
| 46 | Stormshroud Gloves (21278) | 10.9 |  |  | 0.8 | 11.6 | 26.1 | 11.6 | 8.8 | 9.4 | 11.2 | 11.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Grasp of The Five Thunders (227014) | 21.4 |  |  | 2.1 | 23.6 | 25.8 | 23.6 | 22.4 | 23.9 | 22.8 | 21.7 | set partner |  |
| 98 | Cadaverous Gloves (14640) | 16.4 |  |  | 0.7 | 17.1 | 18.9 | 17.1 | 15.8 | 16.9 | 16.6 | 15.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | Magister's Gloves (16684) | 12.9 |  |  | 2.2 | 15.2 | 16.6 | 15.2 | 15.3 | 16.1 | 14.7 | 14.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Gloves (16692) | 11.4 |  |  | 2.2 | 13.7 | 15.0 | 13.7 | 13.8 | 14.6 | 13.3 | 13.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Wildheart Gloves (16717) | 8.5 |  |  | 3.3 | 11.8 | 12.2 | 11.8 | 11.3 | 11.8 | 11.6 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (44 of 1591 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chain Belt (280067) | 24.5 |  |  |  | 24.5 | 26.6 | 24.5 | 32.2 | 35.5 | 33.5 | 45.5 | top, current |  |
| 2 | Girdle of The Five Thunders (227018) | 23.5 |  |  | 2.1 | 25.6 | 45.0 | 25.6 | 24.4 | 25.7 | 24.9 | 23.6 | top |  |
| 3 | Vosh'gajin's Strand (13962) | 18.0 |  |  |  | 18.0 | 17.6 | 18.0 | 24.9 | 26.1 | 28.1 | 39.1 | top |  |
| 4 | Veilpiercer Girdle (280070) | 21.7 |  |  |  | 21.7 | 23.4 | 21.7 | 29.4 | 25.9 | 28.2 | 38.5 | top |  |
| 5 | Marksman's Girdle (22232) | 18.8 |  |  |  | 18.8 | 34.9 | 18.8 | 21.9 | 20.9 | 22.1 | 30.1 | top |  |
| 6 | Bloodmail Belt (14614) | 26.2 |  |  | 2.8 | 29.1 | 31.1 | 29.1 | 30.5 | 30.9 | 30.5 | 34.3 | top |  |
| 7 | Warpwood Binding (18393) | 27.9 |  |  |  | 27.9 | 26.9 | 27.9 | 27.6 | 28.1 | 29.3 | 33.9 | top, guide |  |
| 8 | Sash of the Grand Hunt (22207) | 25.8 |  |  |  | 25.8 | 27.8 | 25.8 | 28.0 | 28.5 | 27.5 | 32.5 | top |  |
| 9 | Ban'thok Sash (11662) | 13.7 |  |  |  | 13.7 | 32.1 | 13.7 | 13.8 | 14.7 | 13.2 | 12.8 | top |  |
| 10 | Nagmara's Whipping Belt (11866) | 20.0 |  |  |  | 20.0 | 22.5 | 20.0 | 25.8 | 22.9 | 25.2 | 32.0 | top |  |
| 11 | Belt of the Trickster (22325) | 19.8 |  |  |  | 19.8 | 20.2 | 19.8 | 24.1 | 23.5 | 23.1 | 31.7 | top |  |
| 12 | Clutch of Andros (13956) | 13.0 |  |  |  | 13.0 | 31.7 | 13.0 | 13.4 | 14.1 | 12.4 | 12.2 | top |  |
| 13 | Scalegut Belt (275617) | 25.8 |  |  |  | 25.8 | 27.9 | 25.8 | 27.8 | 28.7 | 27.1 | 31.6 | top, guide |  |
| 14 | Cord of The Five Thunders (227008) | 28.1 |  |  | 2.1 | 30.1 | 30.4 | 30.1 | 27.1 | 28.7 | 29.1 | 28.2 | top |  |
| 15 | Stormseeker's Girdle (272399) | 26.5 |  |  |  | 26.5 | 30.0 | 26.5 | 25.9 | 27.1 | 25.6 | 24.5 | top |  |
| 16 | Dinosaur Hide Belt (287040) | 25.4 |  |  |  | 25.4 | 27.6 | 25.4 | 26.7 | 27.9 | 26.4 | 29.8 | top |  |
| 17 | Frostwolf Mail Belt (19088) | 24.6 |  |  |  | 24.6 | 26.8 | 24.6 | 26.4 | 26.9 | 25.9 | 29.8 | top, guide |  |
| 18 | Foresight Girdle of the Monkey (13387, suffix 622) | 23.6 |  |  |  | 23.6 | 25.4 | 23.6 | 25.1 | 25.9 | 24.9 | 28.9 | top |  |
| 18 | Foresight Girdle of the Monkey (13387, suffix 621) | 23.4 |  |  |  | 23.4 | 25.0 | 23.4 | 25.1 | 25.8 | 24.9 | 29.4 | top |  |
| 19 | Windseeker's Belt (272410) | 26.4 |  |  |  | 26.4 | 28.9 | 26.4 | 24.4 | 25.9 | 25.8 | 24.2 | top |  |
| 20 | Masterwork Girdle of the Monkey (10269, suffix 622) | 22.9 |  |  |  | 22.9 | 24.6 | 22.9 | 24.5 | 25.2 | 24.2 | 28.3 | top |  |
| 20 | Masterwork Girdle of the Monkey (10269, suffix 621) | 22.7 |  |  |  | 22.7 | 24.3 | 22.7 | 24.6 | 25.1 | 24.3 | 28.9 | top |  |
| 21 | Mercurial Girdle of the Monkey (10154, suffix 622) | 22.8 |  |  |  | 22.8 | 24.4 | 22.8 | 24.4 | 25.1 | 24.1 | 28.2 | top |  |
| 21 | Mercurial Girdle of the Monkey (10154, suffix 621) | 22.6 |  |  |  | 22.6 | 24.1 | 22.6 | 24.4 | 25.0 | 24.2 | 28.7 | top |  |
| 22 | Sash of The Five Thunders (227010) | 25.1 |  |  | 2.1 | 27.2 | 28.6 | 27.2 | 25.1 | 26.9 | 26.2 | 25.2 | top |  |
| 23 | Defiler's Chain Girdle (20150) | 25.1 |  |  | 3.1 | 28.4 | 27.9 | 28.4 | 24.5 | 26.2 | 27.4 | 26.2 | top |  |
| 24 | Frostbite Girdle (14502) | 21.1 |  |  |  | 21.1 | 22.6 | 21.1 | 23.9 | 24.2 | 23.0 | 28.4 | top |  |
| 25 | Might of the Timbermaw (19044) | 21.0 |  |  |  | 21.0 | 21.9 | 21.0 | 23.2 | 23.1 | 23.2 | 28.3 | top |  |
| 26 | Defiler's Mail Girdle (20195) | 25.6 |  |  | 2.4 | 27.9 | 28.2 | 27.9 | 25.1 | 26.6 | 26.9 | 26.1 | top |  |
| 27 | Shadowcraft Belt (16713) | 19.1 |  |  | 1.7 | 20.8 | 21.4 | 20.8 | 23.2 | 23.4 | 22.8 | 28.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Serpentine Sash (13118) | 21.2 |  |  |  | 21.2 | 22.6 | 21.2 | 23.6 | 24.0 | 23.1 | 28.0 | top |  |
| 30 | Beaststalker's Belt (16680) | 21.2 |  |  | 1.9 | 23.1 | 24.3 | 23.1 | 24.1 | 24.4 | 24.4 | 27.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Ketharas' Linked Belt (275741) | 23.6 |  |  |  | 23.6 | 26.4 | 23.6 | 22.6 | 23.9 | 22.9 | 21.6 | top |  |
| 34 | Broodwatcher's Belt (275620) | 23.1 |  |  |  | 23.1 | 26.4 | 23.1 | 21.9 | 24.2 | 21.9 | 20.2 | top |  |
| 35 | Cord of Elements (16673) | 19.9 |  |  | 2.2 | 22.2 | 26.2 | 22.2 | 21.6 | 22.8 | 21.9 | 21.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defiler's Cloth Girdle (20163) | 22.1 |  |  | 1.7 | 23.9 | 23.2 | 23.9 | 20.9 | 22.2 | 23.1 | 22.4 | top |  |
| 53 | Belt of the Archmage (18405) | 23.7 |  |  |  | 23.7 | 23.6 | 23.7 | 21.9 | 23.1 | 23.0 | 22.9 | top |  |
| 56 | Defiler's Leather Girdle (20190) | 21.1 |  |  | 2.4 | 23.4 | 22.5 | 23.4 | 20.0 | 21.3 | 22.7 | 21.9 | top |  |
| 58 | Defiler's Lizardhide Girdle (20171) | 21.6 |  |  | 1.7 | 23.2 | 22.9 | 23.2 | 20.8 | 21.8 | 22.4 | 22.0 | top |  |
| 71 | Cadaverous Belt (14636) | 16.2 |  |  | 0.7 | 16.9 | 19.2 | 16.9 | 18.6 | 21.4 | 19.7 | 21.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 89 | Wildheart Belt (16716) | 15.2 |  |  | 3.3 | 18.4 | 20.5 | 18.4 | 18.5 | 19.4 | 17.9 | 17.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Belt (16702) | 14.8 |  |  | 2.2 | 17.1 | 19.9 | 17.1 | 17.4 | 18.5 | 16.6 | 16.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 13.3 |  |  | 2.2 | 15.6 | 18.4 | 15.6 | 16.1 | 16.6 | 15.3 | 15.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Belt (16696) | 10.7 |  |  | 2.2 | 12.9 | 14.3 | 12.9 | 13.4 | 13.7 | 12.7 | 12.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 1975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 47.4 |  |  |  | 47.4 | 62.9 | 47.4 | 50.6 | 50.5 | 52.0 | 64.9 | top, current |  |
| 2 | Legguards of the Chromatic Defier (12903) | 44.2 |  |  |  | 44.2 | 46.5 | 44.2 | 49.0 | 49.0 | 48.6 | 59.5 | top, guide |  |
| 3 | Outrider's Leather Pants (22740) | 45.7 |  |  |  | 45.7 | 45.9 | 45.7 | 48.5 | 49.6 | 48.9 | 59.0 | top |  |
| 4 | Warstrife Leggings (11821) | 29.8 |  |  |  | 29.8 | 33.6 | 29.8 | 40.6 | 42.0 | 41.2 | 54.9 | top |  |
| 5 | Kilt of The Five Thunders (227005) | 32.4 |  |  | 2.1 | 34.5 | 54.6 | 34.5 | 32.6 | 34.6 | 33.4 | 31.6 | top |  |
| 6 | Beaststalker's Pants (16678) | 33.7 |  |  | 1.9 | 35.5 | 36.5 | 35.5 | 39.4 | 38.8 | 39.4 | 49.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Leggings of Freedom and Sorrow (270115) | 29.4 |  |  |  | 29.4 | 31.6 | 29.4 | 37.9 | 34.8 | 36.4 | 48.8 | top |  |
| 8 | Leggings of Destruction (18524) | 43.0 |  |  |  | 43.0 | 44.0 | 43.0 | 42.3 | 44.0 | 43.8 | 47.8 | top, guide |  |
| 9 | Outrider's Lizardhide Pants (22741) | 43.5 |  |  |  | 43.5 | 47.8 | 43.5 | 44.5 | 46.0 | 44.2 | 46.7 | top |  |
| 10 | Outrider's Mail Leggings (22676) | 45.2 |  |  |  | 45.2 | 47.1 | 45.2 | 41.0 | 43.8 | 43.6 | 41.8 | top |  |
| 11 | Tristam Legguards (12964) | 30.3 |  |  |  | 30.3 | 35.0 | 30.3 | 35.6 | 42.5 | 39.2 | 46.1 | top, guide |  |
| 12 | Savage Gladiator Leggings (11728) | 35.9 |  |  | 2.8 | 38.7 | 41.3 | 38.7 | 40.5 | 41.5 | 40.7 | 46.1 | top |  |
| 13 | Cured Staghide Leggings (276339) | 25.6 |  |  |  | 25.6 | 27.4 | 25.6 | 34.4 | 30.4 | 33.1 | 45.8 | top |  |
| 14 | Spearfisher's Waders (287031) | 26.1 |  |  |  | 26.1 | 28.0 | 26.1 | 32.8 | 34.5 | 34.2 | 45.4 | top |  |
| 15 | Legplates of The Five Thunders (227020) | 37.1 |  |  | 2.1 | 39.3 | 43.8 | 39.3 | 37.3 | 39.4 | 38.2 | 36.1 | top |  |
| 16 | Bloodmail Legguards (14612) | 36.5 |  |  | 2.8 | 39.4 | 42.7 | 39.4 | 40.1 | 41.2 | 40.5 | 43.5 | top |  |
| 17 | Plaguehound Leggings (18736) | 25.9 |  |  |  | 25.9 | 42.6 | 25.9 | 31.6 | 30.6 | 30.6 | 42.2 | top |  |
| 18 | Silvermoon Leggings (18378) | 37.0 |  |  |  | 37.0 | 42.5 | 37.0 | 36.9 | 39.0 | 37.0 | 37.6 | top |  |
| 19 | Shadowcraft Pants (16709) | 27.0 |  |  | 1.7 | 28.8 | 29.4 | 28.8 | 33.4 | 33.2 | 32.3 | 41.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Masterwork Legplates of Agility (10273, suffix 371) | 26.5 |  |  |  | 26.5 | 26.3 | 26.5 | 30.8 | 29.4 | 31.1 | 41.9 | top |  |
| 20 | Masterwork Legplates of the Monkey (10273, suffix 638) | 33.7 |  |  |  | 33.7 | 36.1 | 33.7 | 35.9 | 36.9 | 35.7 | 41.5 | top |  |
| 21 | Blademaster Leggings (12963) | 16.2 |  |  |  | 16.2 | 32.5 | 16.2 | 23.4 | 30.1 | 29.4 | 41.4 | top |  |
| 22 | Mercurial Legguards of Agility (10162, suffix 370) | 25.9 |  |  |  | 25.9 | 25.7 | 25.9 | 29.9 | 28.6 | 30.3 | 40.7 | top |  |
| 22 | Mercurial Legguards of the Beast (10162, suffix 990574) | 32.6 |  |  |  | 32.6 | 35.6 | 32.6 | 32.9 | 34.5 | 33.4 | 35.8 | top |  |
| 22 | Mercurial Legguards of the Monkey (10162, suffix 635) | 32.5 |  |  |  | 32.5 | 34.9 | 32.5 | 34.4 | 35.4 | 34.4 | 39.8 | top |  |
| 23 | Triumphant Legplates of Agility (15685, suffix 370) | 25.9 |  |  |  | 25.9 | 25.7 | 25.9 | 29.9 | 28.6 | 30.3 | 40.7 | top |  |
| 23 | Triumphant Legplates of the Beast (15685, suffix 990574) | 32.6 |  |  |  | 32.6 | 35.6 | 32.6 | 32.9 | 34.5 | 33.4 | 35.8 | top |  |
| 23 | Triumphant Legplates of the Monkey (15685, suffix 635) | 32.5 |  |  |  | 32.5 | 34.9 | 32.5 | 34.4 | 35.4 | 34.4 | 39.8 | top |  |
| 24 | Magnificent Leggings of the Monkey (15676, suffix 635) | 32.0 |  |  |  | 32.0 | 34.4 | 32.0 | 34.0 | 35.0 | 34.0 | 39.5 | top |  |
| 26 | Outrider's Silk Leggings (22747) | 34.8 |  |  |  | 34.8 | 39.2 | 34.8 | 34.2 | 36.6 | 33.5 | 32.1 | top |  |
| 27 | Maelstrom Leggings (14522) | 33.9 |  |  |  | 33.9 | 38.3 | 33.9 | 32.4 | 34.8 | 32.5 | 30.6 | top |  |
| 30 | Legplates of the Chromatic Defier (12945) | 34.1 |  |  |  | 34.1 | 37.9 | 34.1 | 32.4 | 34.8 | 33.0 | 31.1 | top |  |
| 33 | Leggings of The Five Thunders (227012) | 31.4 |  |  | 2.1 | 33.6 | 37.1 | 33.6 | 31.7 | 33.9 | 32.4 | 30.6 | top |  |
| 39 | Magister's Leggings (16687) | 16.9 |  |  | 2.2 | 19.1 | 36.0 | 19.1 | 19.2 | 20.4 | 18.4 | 18.2 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Pristine Scorpid Leggings (252606) | 35.5 |  |  |  | 35.5 | 35.1 | 35.5 | 30.5 | 31.9 | 35.0 | 33.5 | top |  |
| 47 | Kilt of Elements (16668) | 27.4 |  |  | 2.2 | 29.7 | 34.1 | 29.7 | 28.1 | 30.1 | 29.1 | 27.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Stormshroud Pants (15057) | 18.6 |  |  | 0.8 | 19.3 | 15.6 | 19.3 | 19.5 | 23.5 | 25.4 | 31.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 64 | Defias Enforcer's Legguards (276746) | 15.4 |  |  |  | 15.4 | 31.3 | 15.4 | 18.7 | 17.6 | 19.1 | 26.6 | unvalued: set not in the sim |  |
| 73 | Wildheart Kilt (16719) | 24.1 |  |  | 3.3 | 27.4 | 30.1 | 27.4 | 26.7 | 28.2 | 26.6 | 25.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Cadaverous Leggings (14638) | 23.6 |  |  | 0.7 | 24.4 | 27.6 | 24.4 | 25.6 | 28.9 | 26.8 | 28.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 113 | Dreadmist Leggings (16699) | 19.8 |  |  | 2.2 | 22.0 | 24.4 | 22.0 | 22.1 | 23.6 | 21.2 | 20.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | The Postmaster's Trousers (13389) | 19.5 |  |  | 2.0 | 21.6 | 23.9 | 21.6 | 21.8 | 22.9 | 20.9 | 20.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 133 | Devout Skirt (16694) | 17.1 |  |  | 2.2 | 19.4 | 21.4 | 19.4 | 19.5 | 20.8 | 18.8 | 18.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 25.4 |  |  | 2.8 | 28.2 | 47.0 | 28.2 | 28.4 | 29.2 | 28.9 | 30.8 | top |  |
| 2 | Ash Covered Boots (18716) | 21.4 |  |  |  | 21.4 | 23.6 | 21.4 | 31.0 | 33.0 | 31.6 | 45.0 | top |  |
| 3 | Greaves of Withering Despair (22240) | 21.2 |  |  |  | 21.2 | 40.4 | 21.2 | 20.0 | 21.4 | 20.4 | 19.1 | top |  |
| 4 | Defiler's Chain Greaves (20154) | 30.0 |  |  | 3.1 | 33.2 | 35.7 | 33.2 | 35.0 | 35.9 | 34.7 | 39.3 | top, current |  |
| 5 | Drudge Boots (21532) | 31.2 |  |  |  | 31.2 | 33.6 | 31.2 | 34.2 | 35.1 | 33.1 | 39.2 | top |  |
| 6 | Beaststalker's Boots (16675) | 26.5 |  |  | 1.9 | 28.4 | 29.5 | 28.4 | 31.4 | 31.2 | 31.2 | 38.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Defiler's Mail Greaves (20199) | 30.0 |  |  | 2.4 | 32.4 | 34.9 | 32.4 | 34.2 | 35.0 | 33.9 | 38.5 | top |  |
| 8 | Windreaver Greaves (13967) | 21.1 |  |  |  | 21.1 | 37.8 | 21.1 | 23.9 | 23.0 | 24.1 | 31.5 | top |  |
| 9 | Timmy's Galoshes (13402) | 28.2 |  |  |  | 28.2 | 30.1 | 28.2 | 30.9 | 31.1 | 30.6 | 36.7 | top, guide |  |
| 10 | Boots of Ferocity (22472) | 23.9 |  |  |  | 23.9 | 25.8 | 23.9 | 29.2 | 27.1 | 28.8 | 36.6 | top |  |
| 11 | Savage Gladiator Greaves (11731) | 27.4 |  |  | 2.8 | 30.1 | 31.9 | 30.1 | 31.7 | 32.3 | 31.9 | 36.6 | top, guide |  |
| 12 | Wind Dancer Boots (13260) | 17.3 |  |  |  | 17.3 | 18.1 | 17.3 | 23.4 | 26.4 | 25.8 | 36.1 | top |  |
| 13 | Swiftdart Battleboots (13284) | 27.4 |  |  |  | 27.4 | 29.3 | 27.4 | 30.0 | 30.1 | 29.6 | 35.4 | top, guide |  |
| 14 | Treads of The Five Thunders (227023) | 29.6 |  |  | 2.1 | 31.7 | 34.6 | 31.7 | 29.9 | 31.6 | 30.8 | 29.3 | top |  |
| 15 | Slippers of The Five Thunders (227007) | 29.0 |  |  | 2.1 | 31.1 | 34.4 | 31.1 | 29.8 | 31.5 | 30.1 | 28.8 | top |  |
| 16 | Kayser's Boots of Precision (22231) | 14.9 |  |  |  | 14.9 | 33.8 | 14.9 | 15.2 | 16.1 | 14.3 | 13.9 | top |  |
| 17 | Mongoose Boots (18506) | 21.3 |  |  |  | 21.3 | 21.7 | 21.3 | 25.7 | 25.1 | 24.8 | 33.6 | top |  |
| 18 | Octoclaw Chain Boots (280017) | 29.6 |  |  |  | 29.6 | 32.6 | 29.6 | 30.9 | 31.9 | 30.4 | 33.5 | top |  |
| 19 | Shadowcraft Boots (16711) | 20.2 |  |  | 1.7 | 21.9 | 27.4 | 21.9 | 25.9 | 25.4 | 25.1 | 33.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Fleetfoot Greaves (11627) | 23.5 |  |  |  | 23.5 | 24.4 | 23.5 | 26.4 | 26.0 | 26.2 | 33.0 | top |  |
| 21 | Dunestalker's Boots (20715) | 22.3 |  |  |  | 22.3 | 23.1 | 22.3 | 25.6 | 25.4 | 25.1 | 32.2 | top |  |
| 22 | Defiler's Leather Boots (20186) | 25.1 |  |  | 2.4 | 27.4 | 29.5 | 27.4 | 28.8 | 29.8 | 28.6 | 32.2 | top |  |
| 23 | Swiftwalker Boots (12553) | 20.8 |  |  |  | 20.8 | 21.1 | 20.8 | 24.6 | 24.0 | 24.0 | 32.0 | top |  |
| 24 | Potent Treads (279906) | 23.1 |  |  |  | 23.1 | 26.1 | 23.1 | 27.6 | 25.6 | 26.9 | 32.0 | top |  |
| 25 | Dawn Treaders (19052) | 24.6 |  |  |  | 24.6 | 26.6 | 24.6 | 26.9 | 27.7 | 26.3 | 31.0 | top |  |
| 26 | Masterwork Boots of the Beast (10270, suffix 990353) | 25.3 |  |  |  | 25.3 | 27.6 | 25.3 | 25.6 | 26.9 | 25.9 | 28.0 | top |  |
| 26 | Masterwork Boots of the Monkey (10270, suffix 621) | 24.7 |  |  |  | 24.7 | 26.4 | 24.7 | 26.2 | 26.9 | 26.2 | 30.5 | top |  |
| 26 | Masterwork Boots of the Monkey (10270, suffix 622) | 24.9 |  |  |  | 24.9 | 26.8 | 24.9 | 26.1 | 27.0 | 26.1 | 29.9 | top |  |
| 27 | Triumphant Sabatons of the Beast (15678, suffix 990353) | 25.3 |  |  |  | 25.3 | 27.6 | 25.3 | 25.6 | 26.9 | 25.9 | 28.0 | top |  |
| 27 | Triumphant Sabatons of the Monkey (15678, suffix 622) | 24.9 |  |  |  | 24.9 | 26.8 | 24.9 | 26.1 | 27.0 | 26.1 | 29.9 | top |  |
| 27 | Triumphant Sabatons of the Monkey (15678, suffix 621) | 24.7 |  |  |  | 24.7 | 26.4 | 24.7 | 26.2 | 26.9 | 26.2 | 30.5 | top |  |
| 28 | Shadowy Mail Greaves (18694) | 27.1 |  |  |  | 27.1 | 30.8 | 27.1 | 25.9 | 28.5 | 26.1 | 23.6 | top |  |
| 30 | Odious Greaves (18379) | 26.9 |  |  |  | 26.9 | 30.5 | 26.9 | 25.3 | 27.4 | 25.7 | 23.9 | top |  |
| 32 | Heavy Timbermaw Boots (19048) | 26.2 |  |  |  | 26.2 | 29.6 | 26.2 | 24.3 | 26.8 | 24.9 | 22.8 | top |  |
| 33 | Defiler's Lizardhide Boots (20167) | 25.2 |  |  | 1.7 | 26.9 | 29.6 | 26.9 | 27.7 | 28.8 | 27.4 | 29.4 | top |  |
| 39 | Greaves of The Five Thunders (227015) | 24.4 |  |  | 2.1 | 26.6 | 29.0 | 26.6 | 25.1 | 26.8 | 25.7 | 24.5 | top |  |
| 42 | Bloodshot Greaves (10846) | 25.6 |  |  |  | 25.6 | 28.4 | 25.6 | 25.8 | 26.9 | 25.7 | 26.8 | top |  |
| 48 | Defiler's Cloth Boots (20159) | 22.1 |  |  | 1.7 | 23.9 | 26.9 | 23.9 | 23.0 | 24.8 | 22.9 | 21.6 | set partner |  |
| 60 | Cadaverous Walkers (14641) | 22.0 |  |  | 0.7 | 22.7 | 25.8 | 22.7 | 21.4 | 23.6 | 21.6 | 20.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 65 | Boots of Elements (16670) | 18.9 |  |  | 2.2 | 21.2 | 21.6 | 21.2 | 21.4 | 21.6 | 22.4 | 25.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | The Postmaster's Treads (13391) | 17.5 |  |  | 2.0 | 19.6 | 22.1 | 19.6 | 19.8 | 20.9 | 18.9 | 18.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 88 | Dreadmist Sandals (16704) | 17.4 |  |  | 2.2 | 19.6 | 22.1 | 19.6 | 19.6 | 21.2 | 18.9 | 18.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Wildheart Boots (16715) | 15.0 |  |  | 3.3 | 18.3 | 20.0 | 18.3 | 17.9 | 19.1 | 17.7 | 17.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defias Enforcer's Prowlers (287021) | 17.6 |  |  |  | 17.6 | 19.9 | 17.6 | 16.7 | 18.3 | 16.8 | 15.6 | unvalued: set not in the sim |  |
| 128 | Magister's Boots (16682) | 13.1 |  |  | 2.2 | 15.3 | 16.8 | 15.3 | 15.4 | 16.1 | 14.9 | 14.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Stormcloth Boots (10039) | 14.4 |  |  |  | 14.4 | 16.1 | 14.4 | 14.1 | 15.2 | 13.9 | 13.3 | unvalued: set not in the sim |  |
| 136 | Devout Sandals (16691) | 12.1 |  |  | 2.2 | 14.3 | 15.8 | 14.3 | 14.3 | 15.3 | 13.8 | 13.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (56 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drakeclaw Band of Eluding (10795, suffix 1769) | 6.5 |  |  |  | 6.5 | 7.0 | 6.5 | 16.4 | 16.9 | 17.2 | 30.4 | top |  |
| 1 | Drakeclaw Band of Stamina (10795, suffix 287) | 11.7 |  |  |  | 11.7 | 13.6 | 11.7 | 14.7 | 14.1 | 13.7 | 16.6 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 610) | 12.7 |  |  |  | 12.7 | 13.6 | 12.7 | 17.6 | 15.9 | 16.4 | 23.4 | top |  |
| 1 | Drakeclaw Band of the Monkey (10795, suffix 609) | 12.5 |  |  |  | 12.5 | 13.2 | 12.5 | 17.7 | 15.8 | 16.5 | 23.9 | top |  |
| 2 | Don Julio's Band (19325) | 13.7 |  |  |  | 13.7 | 28.9 | 13.7 | 11.6 | 12.8 | 13.1 | 13.1 | top, current |  |
| 3 | Cutthroat's Signet (272408) | 11.2 |  |  |  | 11.2 | 28.0 | 11.2 | 14.5 | 14.1 | 13.4 | 19.1 | top, current |  |
| 4 | Ring of Awareness (272409) | 13.6 |  |  |  | 13.6 | 15.2 | 13.6 | 20.0 | 16.5 | 19.1 | 26.4 | top |  |
| 5 | Venomvessel Ring (280015) | 7.0 |  |  |  | 7.0 | 26.2 | 7.0 | 7.2 | 8.2 | 6.5 | 6.3 | top |  |
| 6 | Rune Band of Wizardry (22339) | 7.9 |  |  |  | 7.9 | 25.6 | 7.9 | 7.8 | 8.5 | 7.5 | 7.3 | top |  |
| 7 | Blackstone Ring (17713) | 5.8 |  |  |  | 5.8 | 23.1 | 5.8 | 5.8 | 6.2 | 5.6 | 5.4 | top |  |
| 8 | Band of the Steadfast Hero (22331) | 13.3 |  |  |  | 13.3 | 15.1 | 13.3 | 18.4 | 16.0 | 17.4 | 23.1 | top |  |
| 9 | Channeler's Ring (272406) | 5.8 |  |  |  | 5.8 | 23.1 | 5.8 | 6.3 | 6.1 | 5.8 | 6.0 | top |  |
| 10 | Prismatic Band of Eluding (12017, suffix 1773) | 4.5 |  |  |  | 4.5 | 4.8 | 4.5 | 11.8 | 14.1 | 12.8 | 22.9 | top |  |
| 10 | Prismatic Band of the Beast (12017, suffix 990309) | 11.8 |  |  |  | 11.8 | 12.8 | 11.8 | 13.3 | 13.8 | 12.6 | 15.1 | top |  |
| 10 | Prismatic Band of the Defender (12017, suffix 990423) | 11.4 |  |  |  | 11.4 | 13.1 | 11.4 | 14.3 | 13.5 | 13.5 | 16.5 | top |  |
| 11 | Jungle Ring of Eluding (12016, suffix 1770) | 4.0 |  |  |  | 4.0 | 4.3 | 4.0 | 11.1 | 13.5 | 12.2 | 21.9 | top |  |
| 11 | Jungle Ring of the Defender (12016, suffix 990424) | 10.8 |  |  |  | 10.8 | 12.3 | 10.8 | 13.8 | 12.8 | 12.9 | 16.0 | top |  |
| 12 | Ezra's Seal of Authenticity (276396) | 11.6 |  |  |  | 11.6 | 13.5 | 11.6 | 16.3 | 17.4 | 16.5 | 21.8 | top |  |
| 13 | Tarnished Elven Ring (18500) | 4.8 |  |  |  | 4.8 | 21.1 | 4.8 | 6.9 | 6.2 | 6.3 | 10.8 | top |  |
| 14 | Dark Iron Ring of Eluding (11945, suffix 1766) | 3.5 |  |  |  | 3.5 | 4.0 | 3.5 | 10.4 | 12.8 | 11.6 | 20.8 | top |  |
| 15 | Arctic Ring of Eluding (12014, suffix 1766) | 3.5 |  |  |  | 3.5 | 4.0 | 3.5 | 10.4 | 12.8 | 11.6 | 20.8 | top |  |
| 16 | Swamp Ring of Eluding (12015, suffix 1768) | 3.5 |  |  |  | 3.5 | 4.0 | 3.5 | 10.4 | 12.8 | 11.6 | 20.8 | top |  |
| 17 | Innervating Band (18701) | 12.3 |  |  |  | 12.3 | 12.7 | 12.3 | 15.8 | 15.4 | 14.6 | 20.6 | top |  |
| 18 | Ring of Demonic Potency (18315) | 10.4 |  |  |  | 10.4 | 11.9 | 10.4 | 15.6 | 13.1 | 14.6 | 20.2 | top |  |
| 19 | Ring of Demonic Guile (18314) | 2.9 |  |  |  | 2.9 | 19.4 | 2.9 | 3.1 | 3.0 | 2.9 | 3.2 | top |  |
| 20 | Myrmidon's Signet (2246) | 16.2 |  |  |  | 16.2 | 17.9 | 16.2 | 17.8 | 18.6 | 16.9 | 19.2 | top, guide |  |
| 21 | Legionnaire's Band (19510) | 12.7 |  |  |  | 12.7 | 13.2 | 12.7 | 15.1 | 14.9 | 14.5 | 18.9 | top |  |
| 22 | Jasper Link of Eluding (11978, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 23 | Peridot Circle of Eluding (11979, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 23 | Peridot Circle of the Defender (11979, suffix 990424) | 10.8 |  |  |  | 10.8 | 12.3 | 10.8 | 13.8 | 12.8 | 12.9 | 16.0 | top |  |
| 23 | Peridot Circle of the Monkey (11979, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top |  |
| 24 | Opal Ring of Eluding (11980, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 24 | Opal Ring of the Defender (11980, suffix 990423) | 11.4 |  |  |  | 11.4 | 13.1 | 11.4 | 14.3 | 13.5 | 13.5 | 16.5 | top |  |
| 24 | Opal Ring of the Monkey (11980, suffix 614) | 11.8 |  |  |  | 11.8 | 12.5 | 11.8 | 14.3 | 14.4 | 13.2 | 17.6 | top |  |
| 25 | Quicksilver Ring of Eluding (11991, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 26 | Vermilion Band of the Defender (11992, suffix 990424) | 10.8 |  |  |  | 10.8 | 12.3 | 10.8 | 13.8 | 12.8 | 12.9 | 16.0 | top |  |
| 26 | Vermilion Band of the Monkey (11992, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top |  |
| 27 | Obsidian Band of Eluding (12004, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 28 | Granite Ring of Eluding (12005, suffix 1760) | 2.6 |  |  |  | 2.6 | 3.1 | 2.6 | 9.1 | 11.7 | 10.3 | 18.7 | top |  |
| 28 | Granite Ring of the Defender (12005, suffix 990424) | 10.8 |  |  |  | 10.8 | 12.3 | 10.8 | 13.8 | 12.8 | 12.9 | 16.0 | top |  |
| 28 | Granite Ring of the Monkey (12005, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top |  |
| 29 | Magma Forged Band (22255) | 11.4 |  |  |  | 11.4 | 11.7 | 11.4 | 14.1 | 13.7 | 13.3 | 18.1 | top |  |
| 36 | Magus Ring (13283) | 8.1 |  |  |  | 8.1 | 17.6 | 8.1 | 8.6 | 9.1 | 7.7 | 7.7 | top |  |
| 38 | Wrex's Pinky Ring (276734) | 10.5 |  |  |  | 10.5 | 11.0 | 10.5 | 13.1 | 13.0 | 12.1 | 16.4 | top |  |
| 39 | Band of Flesh (13373) | 14.4 |  |  |  | 14.4 | 16.3 | 14.4 | 14.8 | 16.1 | 14.3 | 14.8 | top |  |
| 40 | Ouroboros Ring (260216) | 14.2 |  |  |  | 14.2 | 16.1 | 14.2 | 13.4 | 14.8 | 13.5 | 12.5 | top |  |
| 42 | Don Rodrigo's Band (21563) | 12.7 |  |  |  | 12.7 | 15.6 | 12.7 | 11.3 | 13.1 | 12.7 | 12.7 | top |  |
| 44 | Don Mauricio's Band of Domination (22433) | 15.1 |  |  |  | 15.1 | 13.8 | 15.1 | 13.1 | 14.2 | 14.4 | 14.4 | top |  |
| 47 | Ring of Protection (15855) | 12.2 |  |  |  | 12.2 | 13.9 | 12.2 | 11.2 | 12.4 | 11.6 | 10.5 | top |  |
| 48 | Thrall's Resolve (12544) | 12.4 |  |  |  | 12.4 | 13.9 | 12.4 | 11.2 | 12.2 | 11.9 | 10.9 | top |  |
| 50 | Insurgent's Band (272064) | 11.7 |  |  |  | 11.7 | 13.6 | 11.7 | 11.7 | 13.1 | 11.1 | 10.4 | top |  |
| 52 | Blood of the Martyr (17045) | 11.8 |  |  |  | 11.8 | 13.5 | 11.8 | 12.2 | 12.9 | 11.3 | 11.1 | top |  |
| 53 | Deep Rooted Ring (19109) | 11.8 |  |  |  | 11.8 | 13.5 | 11.8 | 12.2 | 12.9 | 11.3 | 11.1 | top |  |
| 56 | Painweaver Band (13098) | 12.8 |  |  |  | 12.8 | 11.4 | 12.8 | 10.8 | 11.8 | 12.2 | 12.2 | top |  |
| 63 | The Postmaster's Seal (13392) | 8.2 |  |  | 2.0 | 10.2 | 10.9 | 10.2 | 10.3 | 10.9 | 9.9 | 10.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 129 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 8.0 |  |  |  | 8.0 | 8.6 | 8.0 | 17.3 | 11.1 | 16.4 | 27.6 | top, guide |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 0.8 |  |  |  | 0.8 | 2.2 | 0.8 | 11.3 | 17.3 | 14.4 | 26.9 | top, guide: unmodelled use |  |
| 3 | Adaptive Combat Assistant (272437) | 16.8 | 3.4 |  |  | 20.1 | 19.5 | 20.1 | 17.9 | 21.1 | 22.4 | 22.4 | top, current |  |
| 4 | Cannonball Runner (13382) | 0.0 | 11.3 |  |  | 11.3 | 19.6 | 11.3 | 11.3 | 11.3 | 11.3 | 11.3 | top |  |
| 5 | Chained Essence of Eranikus (10455) | 0.0 | 17.7 |  |  | 17.7 | 17.7 | 17.7 | 17.7 | 17.7 | 17.7 | 17.7 | top, current |  |
| 6 | The Lion Horn of Stormwind (14557) | 4.9 |  |  |  | 4.9 | 5.3 | 4.9 | 10.7 | 6.8 | 10.1 | 17.0 | top |  |
| 7 | Smolderweb's Eye (13213) | 0.3 |  |  |  | 0.3 | 16.9 | 0.3 | 0.4 | 0.4 | 0.2 | 0.3 | top |  |
| 8 | Smotts' Compass (4130) | 0.4 |  |  |  | 0.4 | 1.1 | 0.4 | 5.7 | 8.7 | 7.2 | 13.4 | top |  |
| 9 | Mark of Tyranny (13966) | 0.4 |  |  |  | 0.4 | 1.1 | 0.4 | 5.7 | 8.7 | 7.2 | 13.4 | top, guide |  |
| 10 | Frostwolf Insignia Rank 3 (17906) | 0.4 |  |  |  | 0.4 | 1.1 | 0.4 | 5.7 | 8.7 | 7.2 | 13.4 | top, unvalued: unmodelled use |  |
| 11 | Frostwolf Insignia Rank 4 (17907) | 0.4 |  |  |  | 0.4 | 1.1 | 0.4 | 5.7 | 8.7 | 7.2 | 13.4 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 5 (17908) | 0.4 |  |  |  | 0.4 | 1.1 | 0.4 | 5.7 | 8.7 | 7.2 | 13.4 | top, unvalued: unmodelled use |  |
| 13 | Arena Grand Master (19024) | 0.4 |  |  |  | 0.4 | 1.1 | 0.4 | 5.7 | 8.7 | 7.2 | 13.4 | top, unvalued: unmodelled use |  |
| 14 | Rune of the Guard Captain (19120) | 1.5 |  |  |  | 1.5 | 13.2 | 1.5 | 1.4 | 1.4 | 1.5 | 1.5 | top |  |
| 15 | Fingerbreaker Stamp (276743) | 3.7 |  |  |  | 3.7 | 4.0 | 3.7 | 8.0 | 5.1 | 7.5 | 12.8 | top |  |
| 16 | Blackhand's Breadth (13965) | 6.0 | 6.2 |  |  | 12.2 | 9.7 | 12.2 | 10.2 | 10.5 | 12.0 | 12.3 | top |  |
| 17 | Demon's Blood (10779) | 5.5 |  |  |  | 5.5 | 6.1 | 5.5 | 9.2 | 7.8 | 8.5 | 11.3 | top |  |
| 18 | Force of Will (11810) | 2.5 | 1.8 |  |  | 4.2 | 4.4 | 4.2 | 7.0 | 5.2 | 6.8 | 10.2 | top |  |
| 19 | Infernal Lasso (219345) | 2.1 | 7.5 |  |  | 9.6 | 9.7 | 9.6 | 9.5 | 9.6 | 9.6 | 9.6 | top |  |
| 20 | Shen'dralar Relic (277559) | 7.7 |  |  |  | 7.7 | 9.0 | 7.7 | 8.1 | 9.1 | 7.5 | 7.0 | top |  |
| 21 | Defiler's Talisman (20072) | 7.4 |  |  |  | 7.4 | 8.8 | 7.4 | 7.5 | 8.5 | 6.9 | 6.5 | top, unvalued: unmodelled use |  |
| 22 | Relentless Raider's Seal (272060) | 7.3 |  |  |  | 7.3 | 8.7 | 7.3 | 7.7 | 8.7 | 7.0 | 6.5 | top |  |
| 23 | Scalding Flamehoof (280074) | 6.3 |  |  |  | 6.3 | 6.7 | 6.3 | 7.3 | 7.3 | 6.9 | 8.6 | top |  |
| 24 | Everlook Delivery Bot (274760) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top |  |
| 25 | Darkmoon Card: Heroism (19287) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | 8.1 | 8.1 | 8.1 | 8.1 | top |  |
| 26 | Mark of the Chosen (17774) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | top |  |
| 27 | Darkspear Voodoo Seal (272061) | 6.8 |  |  |  | 6.8 | 7.3 | 6.8 | 6.7 | 7.5 | 6.3 | 6.2 | top |  |
| 28 | Heart of Wyrmthalak (22321) | 0.1 | 7.0 |  |  | 7.1 | 7.0 | 7.1 | 7.0 | 7.0 | 7.4 | 7.2 | top |  |
| 29 | Defiler's Talisman (21115) | 6.2 |  |  |  | 6.2 | 7.3 | 6.2 | 6.2 | 7.1 | 5.8 | 5.4 | top, unvalued: unmodelled use |  |
| 30 | Everlook Pathcarver (274759) | 1.1 | 5.4 |  |  | 6.5 | 6.7 | 6.5 | 7.0 | 7.0 | 6.3 | 6.8 | top |  |
| 31 | Hand of Justice (11815) | 1.3 | 5.7 |  |  | 7.0 | 7.0 | 7.0 | 6.8 | 6.8 | 7.0 | 7.0 | top |  |
| 34 | Eye of the Beast (13968) | 6.0 | -0.3 |  |  | 5.7 | 3.1 | 5.7 | 3.7 | 4.0 | 5.5 | 5.8 | top |  |
| 35 | Ultra-Flash Shadow Reflector (18639) | 4.0 |  |  |  | 4.0 | 4.6 | 4.0 | 5.2 | 5.8 | 4.7 | 3.8 | unvalued: unmodelled use |  |
| 38 | Second Wind (11819) | 1.3 | 4.3 |  |  | 5.7 | 5.8 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | top |  |
| 57 | Vigilance Charm (18370) | 2.4 |  |  |  | 2.4 | 2.5 | 2.4 | 2.2 | 2.1 | 2.5 | 2.5 | guide |  |
| 63 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.8 | 0.7 | 0.9 | 0.9 | 0.6 | 0.9 | unvalued: unmodelled use |  |
| 67 | Hyper-Radiant Flame Reflector (18638) | 0.2 |  |  |  | 0.2 | 0.0 | 0.2 | 0.0 | 0.0 | 0.7 | 0.2 | unvalued: unmodelled use |  |
| 68 | Ankh of Life (1713) | 0.3 |  |  |  | 0.3 | 0.1 | 0.3 | 0.3 | 0.5 | 0.3 | 0.5 | unvalued: unmodelled use |  |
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
| 1 | Iceblade Hacker (13952) | 0.0 | 173.4 |  |  | 173.4 | 173.4 | 173.4 | 173.4 | 173.4 | 173.4 | 173.4 | top, current |  |
| 2 | Ironfoe (11684) | 0.0 | 29.9 | 38.1 |  | 68.0 | 68.0 | 68.0 | 68.0 | 68.0 | 68.0 | 68.0 | top, guide |  |
| 3 | Well Balanced Axe (18347) | 10.5 |  | 44.2 |  | 54.8 | 55.2 | 54.8 | 57.3 | 57.2 | 56.3 | 60.7 | top |  |
| 4 | Hand of Edward the Odd (2243) | 26.9 | 0.2 | 28.7 |  | 56.0 | 57.6 | 56.0 | 56.1 | 56.5 | 56.0 | 56.3 | top, guide |  |
| 5 | Bone Slicing Hatchet (18737) | 8.9 |  | 39.8 |  | 48.7 | 48.6 | 48.7 | 51.7 | 51.1 | 50.8 | 56.1 | top |  |
| 6 | Bagh Nakh (250618) | 8.9 |  | 39.6 |  | 48.6 | 48.5 | 48.6 | 51.6 | 51.0 | 50.7 | 56.0 | top |  |
| 7 | Lefty's Brass Knuckle (22317) | 7.3 |  | 41.0 |  | 48.2 | 47.8 | 48.2 | 50.9 | 49.9 | 50.5 | 55.6 | top |  |
| 8 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 20.8 |  | 32.5 |  | 53.4 | 55.3 | 53.4 | 53.5 | 54.2 | 53.1 | 53.0 | top |  |
| 9 | Mastersmith's Hammer (18048) | 23.9 |  | 12.6 |  | 36.5 | 55.2 | 36.5 | 36.4 | 37.6 | 36.1 | 35.8 | top |  |
| 10 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 19.2 |  | 31.6 |  | 50.8 | 52.6 | 50.8 | 51.0 | 51.6 | 50.5 | 50.5 | top |  |
| 11 | Bloodfist (11744) | 5.0 | 9.9 | 36.5 |  | 51.5 | 52.2 | 51.5 | 51.4 | 51.9 | 51.2 | 51.0 | top |  |
| 12 | Timeworn Mace (18376) | 10.7 |  | 39.5 |  | 50.1 | 51.6 | 50.1 | 49.8 | 50.8 | 49.7 | 49.0 | top |  |
| 13 | Axe of the Deep Woods (811) | 0.0 | 10.5 | 39.8 |  | 50.3 | 50.3 | 50.3 | 50.3 | 50.3 | 50.3 | 50.3 | top |  |
| 14 | Darkspear Skirmisher's Bludgeon (272091) | 9.2 |  | 39.5 |  | 48.7 | 50.2 | 48.7 | 48.8 | 49.8 | 48.1 | 47.7 | top |  |
| 15 | Flurry Axe (871) | 0.0 | 17.6 | 32.2 |  | 49.9 | 49.9 | 49.9 | 49.9 | 49.9 | 49.9 | 49.9 | top |  |
| 16 | Hedgecutter (18498) | 8.0 | 0.8 | 39.4 |  | 48.2 | 49.5 | 48.2 | 48.2 | 49.1 | 47.8 | 47.4 | top |  |
| 17 | Lightcrest Hammer (276419) | 0.0 | 18.6 | 30.2 |  | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | top |  |
| 18 | Serathil (13015) | 6.6 |  | 41.8 |  | 48.4 | 48.8 | 48.4 | 47.5 | 47.7 | 48.3 | 47.8 | top |  |
| 19 | Mass of McGowan (13006) | 8.5 |  | 39.0 |  | 47.6 | 48.8 | 47.6 | 47.5 | 48.4 | 47.3 | 46.9 | top |  |
| 20 | Frostbite (19103) | 3.5 |  | 42.6 |  | 46.2 | 46.3 | 46.2 | 46.0 | 45.9 | 46.4 | 46.4 | top |  |
| 21 | Warlord's Axe of the Sorcerer (15238, suffix 990629) | 19.2 |  | 25.0 |  | 44.2 | 46.0 | 44.2 | 44.5 | 45.1 | 44.0 | 43.9 | top |  |
| 22 | The Jaw Breaker (22322) | 6.7 |  | 39.2 |  | 45.9 | 43.4 | 45.9 | 43.8 | 44.1 | 45.6 | 46.0 | top |  |
| 25 | Masterwork Stormhammer (12794) | 0.0 | 2.5 | 42.2 |  | 44.6 | 44.6 | 44.6 | 44.6 | 44.6 | 44.6 | 44.6 | top, guide |  |
| 68 | Fist of Stone (17733) | 6.9 |  | 29.2 |  | 36.1 | 37.2 | 36.1 | 36.2 | 37.1 | 35.6 | 35.3 | unvalued: unmodelled chance on hit |  |
| 73 | Fist of the Damned (10804) | 1.2 |  | 31.6 |  | 32.8 | 32.9 | 32.8 | 34.2 | 33.2 | 34.0 | 35.8 | unvalued: unmodelled chance on hit |  |
| 77 | Hurd Smasher (13198) | 0.0 |  | 35.0 |  | 35.0 | 35.0 | 35.0 | 35.0 | 35.0 | 35.0 | 35.0 | unvalued: unmodelled chance on hit |  |
| 84 | Demonfork (12621) | 0.0 |  | 33.9 |  | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | unvalued: unmodelled chance on hit |  |
| 106 | Fist of Stone (17943) | 1.8 |  | 27.8 |  | 29.6 | 29.7 | 29.6 | 29.2 | 29.4 | 29.4 | 29.2 | unvalued: unmodelled chance on hit |  |
| 113 | Serenity (12781) | 0.0 |  | 28.1 |  | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | unvalued: unmodelled chance on hit |  |
| 136 | Keris of Zul'Serak (12582) | 0.0 | 2.6 | 19.1 |  | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | 21.8 | guide |  |
| 139 | Julie's Dagger (6660) | 0.0 |  | 20.9 |  | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | 20.9 | unvalued: unmodelled chance on hit |  |
| 144 | Enchanted Azsharite Felbane Dagger (10697) | 1.9 |  | 16.3 |  | 18.2 | 18.4 | 18.2 | 18.1 | 18.1 | 18.2 | 18.2 | unvalued: unmodelled use |  |

## offhand (66 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 101.8 |  |  |  | 101.8 | 128.3 | 101.8 | 87.6 | 95.2 | 106.0 | 94.3 | top, top shield |  |
| 2 | Masterwork Shield of Blocking (10271, suffix 1678) | 82.5 |  |  |  | 82.5 | 100.0 | 82.5 | 75.0 | 78.8 | 111.1 | 127.2 | top, top shield |  |
| 2 | Masterwork Shield of the Defender (10271, suffix 990423) | 100.4 |  |  |  | 100.4 | 110.2 | 100.4 | 89.4 | 95.5 | 107.2 | 99.2 | top |  |
| 2 | Masterwork Shield of the Monkey (10271, suffix 613) | 100.3 |  |  |  | 100.3 | 109.2 | 100.3 | 88.7 | 95.8 | 106.2 | 99.1 | top |  |
| 3 | Hyperion Shield of Blocking (10367, suffix 1677) | 82.5 |  |  |  | 82.5 | 100.0 | 82.5 | 75.0 | 78.8 | 111.1 | 127.2 | top, top shield |  |
| 3 | Hyperion Shield of the Defender (10367, suffix 990423) | 100.4 |  |  |  | 100.4 | 110.2 | 100.4 | 89.4 | 95.5 | 107.2 | 99.2 | top, top shield |  |
| 3 | Hyperion Shield of the Monkey (10367, suffix 613) | 100.3 |  |  |  | 100.3 | 109.2 | 100.3 | 88.7 | 95.8 | 106.2 | 99.1 | top |  |
| 4 | Exalted Shield of Blocking (14982, suffix 1678) | 82.5 |  |  |  | 82.5 | 100.0 | 82.5 | 75.0 | 78.8 | 111.1 | 127.2 | top, top shield |  |
| 4 | Exalted Shield of the Defender (14982, suffix 990423) | 100.4 |  |  |  | 100.4 | 110.2 | 100.4 | 89.4 | 95.5 | 107.2 | 99.2 | top, top shield |  |
| 4 | Exalted Shield of the Monkey (14982, suffix 613) | 100.3 |  |  |  | 100.3 | 109.2 | 100.3 | 88.7 | 95.8 | 106.2 | 99.1 | top |  |
| 5 | Mercurial Guard of Blocking (10158, suffix 1677) | 81.2 |  |  |  | 81.2 | 98.5 | 81.2 | 73.9 | 77.6 | 109.7 | 125.9 | top, top shield |  |
| 5 | Mercurial Guard of the Defender (10158, suffix 990423) | 99.1 |  |  |  | 99.1 | 108.7 | 99.1 | 88.3 | 94.2 | 105.7 | 97.8 | top |  |
| 6 | The Immovable Object (19321) | 112.2 |  |  |  | 112.2 | 123.2 | 112.2 | 96.8 | 106.7 | 121.7 | 108.0 | top, top shield |  |
| 7 | Draconian Deflector (12602) | 107.5 |  |  |  | 107.5 | 117.5 | 107.5 | 99.5 | 102.7 | 118.7 | 114.9 | top, top shield, current |  |
| 8 | Sacred Protector (16998) | 107.2 |  |  |  | 107.2 | 118.1 | 107.2 | 92.8 | 101.2 | 111.2 | 99.0 | top, top shield |  |
| 9 | Draconian Aegis of the Legion (22336) | 106.0 |  |  |  | 106.0 | 115.9 | 106.0 | 90.8 | 99.0 | 110.5 | 98.2 | top, top shield |  |
| 10 | Rattlecage Buckler (14528) | 105.5 |  |  |  | 105.5 | 115.8 | 105.5 | 91.4 | 99.3 | 110.0 | 97.8 | top, top shield |  |
| 11 | Darrowshire Strongguard (14002) | 105.5 |  |  |  | 105.5 | 115.6 | 105.5 | 94.2 | 100.0 | 113.1 | 105.5 | top, top shield |  |
| 12 | Bloodfur Bulwark (280063) | 94.3 |  |  |  | 94.3 | 108.5 | 94.3 | 83.7 | 90.6 | 113.5 | 115.1 | top, top shield |  |
| 13 | Demon Guard of Blocking (10366, suffix 1675) | 82.2 |  |  |  | 82.2 | 97.2 | 82.2 | 73.5 | 77.8 | 104.6 | 114.2 | top, top shield |  |
| 14 | Skullflame Shield (1168) | 103.8 | 1.1 |  |  | 104.8 | 114.2 | 104.8 | 89.2 | 97.3 | 109.9 | 96.8 | top, top shield, guide |  |
| 15 | Barrier Shield (18499) | 91.2 |  |  |  | 91.2 | 104.5 | 91.2 | 80.2 | 86.8 | 112.7 | 114.0 | top, top shield |  |
| 16 | Heroic Guard of Blocking (15887, suffix 1676) | 81.0 |  |  |  | 81.0 | 95.8 | 81.0 | 72.5 | 76.7 | 103.4 | 113.2 | top, top shield |  |
| 17 | Burrow Barricade (274418) | 102.8 |  |  |  | 102.8 | 113.0 | 102.8 | 88.1 | 96.5 | 106.2 | 94.1 | top, top shield |  |
| 18 | Avalanchion's Stony Hide (18673) | 102.7 |  |  |  | 102.7 | 113.0 | 102.7 | 88.7 | 97.5 | 109.1 | 96.9 | top, top shield |  |
| 19 | Antique Bulwark (281637) | 102.8 |  |  |  | 102.8 | 112.8 | 102.8 | 94.5 | 98.6 | 111.5 | 106.9 | top, top shield |  |
| 20 | Argent Defender (13243) | 102.3 |  |  |  | 102.3 | 112.2 | 102.3 | 87.4 | 95.7 | 106.5 | 94.3 | top |  |
| 21 | Husk of Nerub'enkan (13529) | 102.3 |  |  |  | 102.3 | 112.2 | 102.3 | 89.3 | 96.5 | 107.5 | 97.7 | top |  |
| 22 | Dreadguard's Protector (18756) | 102.8 |  |  |  | 102.8 | 112.2 | 102.8 | 87.6 | 95.3 | 107.5 | 95.5 | top, top shield |  |
| 23 | Intricately Runed Shield (18696) | 102.3 |  |  |  | 102.3 | 112.0 | 102.3 | 88.1 | 96.8 | 111.5 | 99.1 | top, top shield |  |
| 24 | Blackskull Shield (1169) | 103.6 |  |  |  | 103.6 | 111.3 | 103.6 | 88.1 | 97.8 | 108.5 | 97.9 | top, top shield |  |
| 25 | Plague Defiled Buckler (276456) | 101.5 |  |  |  | 101.5 | 111.2 | 101.5 | 87.2 | 95.2 | 105.7 | 94.2 | top |  |
| 26 | Engraved Wall of Blocking (10363, suffix 1674) | 78.4 |  |  |  | 78.4 | 93.0 | 78.4 | 70.2 | 74.3 | 100.5 | 110.6 | top, top shield |  |
| 27 | Glorious Shield of Blocking (14973, suffix 1674) | 78.4 |  |  |  | 78.4 | 93.0 | 78.4 | 70.2 | 74.3 | 100.5 | 110.6 | top |  |
| 28 | Milli's Shield (18535) | 100.9 |  |  |  | 100.9 | 110.5 | 100.9 | 85.9 | 93.8 | 104.8 | 92.8 | top |  |
| 29 | Raptorscale Bulwark (280014) | 101.2 |  |  |  | 101.2 | 110.3 | 101.2 | 88.4 | 97.7 | 110.0 | 102.2 | top, top shield |  |
| 30 | Triumphant Shield of the Defender (15687, suffix 990423) | 100.4 |  |  |  | 100.4 | 110.2 | 100.4 | 89.4 | 95.5 | 107.2 | 99.2 | top |  |
| 30 | Triumphant Shield of the Monkey (15687, suffix 614) | 100.8 |  |  |  | 100.8 | 109.5 | 100.8 | 89.4 | 96.3 | 106.8 | 100.2 | top |  |
| 31 | Rhombeard Protector (13205) | 100.8 |  |  |  | 100.8 | 110.0 | 100.8 | 86.5 | 93.7 | 105.3 | 94.0 | top |  |
| 32 | Emerald Shield of Blocking (10365, suffix 1674) | 77.1 |  |  |  | 77.1 | 91.5 | 77.1 | 69.2 | 73.1 | 99.0 | 109.3 | top |  |
| 33 | Crest of Supremacy (10835) | 100.2 |  |  |  | 100.2 | 109.2 | 100.2 | 91.7 | 95.9 | 108.3 | 104.3 | top, top shield |  |
| 35 | Ornate Shield of Blocking (10362, suffix 1674) | 75.8 |  |  |  | 75.8 | 90.2 | 75.8 | 68.0 | 71.8 | 97.5 | 108.0 | top |  |
| 36 | Templar Shield of Blocking (10364, suffix 1674) | 75.8 |  |  |  | 75.8 | 90.2 | 75.8 | 68.0 | 71.8 | 97.5 | 108.0 | top |  |
| 38 | Lofty Shield of Blocking (14930, suffix 1672) | 74.3 |  |  |  | 74.3 | 88.5 | 74.3 | 66.7 | 70.5 | 95.9 | 106.5 | top |  |
| 44 | High Chief's Shield of Blocking (14964, suffix 1672) | 73.0 |  |  |  | 73.0 | 87.2 | 73.0 | 65.7 | 69.2 | 94.5 | 105.2 | top |  |
| 88 | Book of the Dead (13353) | 8.8 | 8.9 |  |  | 17.8 | 19.1 | 17.8 | 18.4 | 18.9 | 17.4 | 17.6 | top held |  |
| 89 | Skull of Burning Shadows (13524) | 2.1 |  |  |  | 2.1 | 18.8 | 2.1 | 2.6 | 2.9 | 2.6 | 2.0 | top held |  |
| 90 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 11.8 |  |  |  | 11.8 | 12.5 | 11.8 | 14.3 | 14.4 | 13.2 | 17.6 | top held |  |
| 91 | Master's Rod of the Monkey (15942, suffix 614) | 11.8 |  |  |  | 11.8 | 12.5 | 11.8 | 14.3 | 14.4 | 13.2 | 17.6 | top held |  |
| 92 | Eternal Rod of the Monkey (15989, suffix 614) | 11.8 |  |  |  | 11.8 | 12.5 | 11.8 | 14.3 | 14.4 | 13.2 | 17.6 | top held |  |
| 93 | Tome of Knowledge (13385) | 12.3 |  |  |  | 12.3 | 13.3 | 12.3 | 14.4 | 14.3 | 13.6 | 16.8 | top held |  |
| 94 | Tome of the Darkspear Prophecy (272087) | 14.3 |  |  |  | 14.3 | 16.6 | 14.3 | 14.7 | 16.1 | 13.6 | 13.1 | top held |  |
| 95 | Cloud Stone (17737) | 2.2 |  |  |  | 2.2 | 16.0 | 2.2 | 2.4 | 2.2 | 2.0 | 2.3 | top held |  |
| 96 | Elegant Scepter of the Monkey (15940, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top held |  |
| 97 | Bonecaster's Star of the Monkey (15986, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top held |  |
| 98 | Astral Orb of the Monkey (15987, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top held |  |
| 99 | Resplendent Orb of the Monkey (15988, suffix 611) | 10.7 |  |  |  | 10.7 | 11.3 | 10.7 | 13.1 | 13.1 | 12.1 | 15.9 | top held |  |
| 103 | Arachnidian Branch of Agility (15985, suffix 212) | 6.3 |  |  |  | 6.3 | 5.7 | 6.3 | 9.5 | 8.4 | 8.8 | 14.8 | top held |  |
| 106 | Scepter of Interminable Focus (22329) | 8.2 |  |  |  | 8.2 | 14.1 | 8.2 | 6.5 | 6.7 | 8.0 | 8.6 | top held |  |
| 107 | Tome of the Darkspear Prophecy (272088) | 11.4 |  |  |  | 11.4 | 13.3 | 11.4 | 11.8 | 12.8 | 10.8 | 10.4 | top held |  |
| 108 | Brightly Glowing Stone (18523) | 11.2 |  |  |  | 11.2 | 13.0 | 11.2 | 11.3 | 12.6 | 10.7 | 10.2 | top held |  |
| 110 | Tome of the Lost (22253) | 11.3 |  |  |  | 11.3 | 12.8 | 11.3 | 11.6 | 12.2 | 11.0 | 10.8 | top held |  |
| 114 | Faintly Glowing Orb (279912) | 11.1 |  |  |  | 11.1 | 12.6 | 11.1 | 11.2 | 12.4 | 10.6 | 10.2 | top held |  |
| 127 | Furbolg Medicine Pouch (16768) | 6.2 |  |  |  | 6.2 | 7.3 | 6.2 | 6.2 | 7.1 | 5.8 | 5.4 | unvalued: unmodelled use |  |
| 146 | Testament of Hope (13315) | 1.7 |  |  |  | 1.7 | 1.7 | 1.7 | 1.7 | 1.8 | 1.7 | 1.8 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -5.1 |  |  |  | -5.1 | -4.5 | -5.1 | -8.3 | -7.1 | -7.8 | -13.8 | unvalued: unmodelled use |  |

## ranged (6 of 6 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | 5.3 | 5.3 | 5.3 | 5.3 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

