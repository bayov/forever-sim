# Shortlist: druid_bear_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `58bcdd60b8be4cddd236`, in 2m17s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 317.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 4.4794, Dodge 3.1245, Hit 2.0724, Defense 1.5482, Crit 1.2588, Stamina 0.7699
- below 8% hit: Crit 2.7610, Hit 2.3303, Expertise 1.9841, Defense 1.2333, Dodge 1.1514, Stamina 0.7579
- above 8% hit: Expertise 4.6227, Dodge 3.4976, Defense 1.3811, Crit 1.1922, Stamina 0.9136, Hit 0.7077
- below 440 Defense: Expertise 3.1822, Dodge 2.6902, Hit 1.4551, Crit 1.0574, Defense 0.8868, Stamina 0.5729
- above 440 Defense: Dodge 4.8824, Expertise 2.7883, Hit 1.5262, Defense 0.8244, Stamina 0.5184, Crit 0.5067

## head (30 of 1233 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Faceguard (226801) | 67.8 |  |  | 0.7 | 68.5 | 65.3 | 72.4 | 48.4 | 45.0 | top, guide |  |
| 2 | Warbear Helm (252485) | 61.9 |  |  |  | 61.9 | 60.4 | 67.1 | 44.6 | 42.0 | top, guide |  |
| 3 | Bone Ring Helm (14539) | 58.9 |  |  |  | 58.9 | 56.0 | 62.9 | 40.9 | 37.8 | top, guide |  |
| 4 | Shadowcraft Cap (16707) | 50.5 |  |  | 1.0 | 51.5 | 49.9 | 55.1 | 37.0 | 35.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Feralheart Cap (226792) | 51.0 |  |  | 0.7 | 51.7 | 51.9 | 54.6 | 37.5 | 35.1 | top |  |
| 6 | Supreme Crown of the Champion (15439, suffix 990575) | 51.3 |  |  |  | 51.3 | 48.2 | 53.4 | 34.9 | 32.2 | top |  |
| 7 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 50.9 |  |  |  | 50.9 | 47.9 | 53.0 | 34.6 | 32.0 | top |  |
| 8 | Mighty Helmet of the Champion (10150, suffix 990575) | 50.8 |  |  |  | 50.8 | 47.7 | 52.9 | 34.5 | 31.9 | top |  |
| 9 | Grand Crown of the Champion (15193, suffix 990575) | 50.8 |  |  |  | 50.8 | 47.7 | 52.9 | 34.5 | 31.9 | top |  |
| 10 | Tattered Leather Hood (18698) | 50.0 |  |  |  | 50.0 | 48.5 | 52.6 | 35.2 | 33.0 | top, guide |  |
| 11 | Nightshade Helmet of the Champion (10226, suffix 990575) | 50.4 |  |  |  | 50.4 | 47.3 | 52.5 | 34.2 | 31.6 | top |  |
| 12 | Ghostshroud (11925) | 49.4 |  |  |  | 49.4 | 47.4 | 52.2 | 35.0 | 33.5 | top |  |
| 13 | Shapeshifter's Helm (270117) | 50.9 |  |  |  | 50.9 | 47.1 | 52.1 | 34.5 | 32.7 | top |  |
| 14 | Peerless Headband of the Champion (15430, suffix 990543) | 49.2 |  |  |  | 49.2 | 46.2 | 51.1 | 33.5 | 30.9 | top |  |
| 15 | Felhide Cap (18325) | 48.1 |  |  |  | 48.1 | 45.8 | 50.5 | 33.5 | 32.2 | top |  |
| 16 | Horns of Varrox (280076) | 48.2 |  |  |  | 48.2 | 46.1 | 50.4 | 33.6 | 31.4 | top |  |
| 17 | Mask of the Unforgiven (13404) | 50.0 |  |  |  | 50.0 | 48.8 | 48.4 | 33.5 | 30.6 | top, current |  |
| 18 | Defias Enforcer's Mask (287019) | 45.3 |  |  |  | 45.3 | 41.8 | 48.5 | 32.1 | 29.6 | top, guide: set not in the sim |  |
| 19 | Wanderer's Hat of the Champion (10111, suffix 990546) | 45.8 |  |  |  | 45.8 | 43.1 | 47.8 | 31.2 | 28.8 | top |  |
| 20 | Praetorian Coif of the Champion (15185, suffix 990546) | 45.8 |  |  |  | 45.8 | 43.1 | 47.8 | 31.2 | 28.8 | top |  |
| 21 | Eye of Rend (12587) | 45.2 |  |  |  | 45.2 | 46.5 | 47.1 | 32.1 | 29.1 | top |  |
| 24 | Feralheart Headdress (226786) | 42.3 |  |  | 0.7 | 43.0 | 42.9 | 45.6 | 29.9 | 26.9 | set partner |  |
| 25 | Feralheart Cowl (226773) | 41.5 |  |  | 0.7 | 42.2 | 42.1 | 44.7 | 29.4 | 26.4 | set partner |  |
| 41 | Wildheart Cowl (16720) | 35.5 |  |  | 1.0 | 36.5 | 35.2 | 38.2 | 25.5 | 23.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Mask (16698) | 25.1 |  |  | 0.7 | 25.8 | 25.0 | 28.1 | 18.4 | 16.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Crown (16693) | 23.6 |  |  | 0.7 | 24.2 | 23.5 | 26.4 | 17.2 | 15.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Crown (16686) | 21.3 |  |  | 0.7 | 21.9 | 21.2 | 23.6 | 15.6 | 14.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | The Postmaster's Band (13390) | 21.1 |  |  | 0.8 | 21.9 | 21.2 | 23.6 | 15.6 | 14.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 108 | Twilight Cultist Cowl (20408) | 12.1 |  |  |  | 12.1 | 11.5 | 12.2 | 8.0 | 7.3 | unvalued: set not in the sim |  |
| 115 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Medallion of Grand Marshal Morris (13091) | 20.9 |  |  |  | 20.9 | 17.6 | 20.2 | 12.9 | 11.8 | top, guide |  |
| 2 | Horn of Ve'han (275736) | 18.1 |  |  |  | 18.1 | 16.8 | 16.9 | 12.1 | 11.3 | top, guide |  |
| 3 | Mark of Captivity (287024) | 17.1 |  |  |  | 17.1 | 15.6 | 17.8 | 11.7 | 10.8 | top |  |
| 4 | Amulet of the Darkmoon (19491) | 15.9 |  |  |  | 15.9 | 15.8 | 17.6 | 12.7 | 12.9 | top, current |  |
| 5 | Artifact Seeker's Pendant (277202) | 14.8 |  |  |  | 14.8 | 14.8 | 16.9 | 11.6 | 11.2 | top |  |
| 6 | Prismatic Pendant of the Champion (12048, suffix 990417) | 14.7 |  |  |  | 14.7 | 13.8 | 15.9 | 10.4 | 9.7 | top |  |
| 6 | Prismatic Pendant of the Defender (12048, suffix 990423) | 15.4 |  |  |  | 15.4 | 14.1 | 16.5 | 10.4 | 9.5 | top |  |
| 7 | Evil Eye Pendant (18381) | 16.4 |  |  |  | 16.4 | 13.9 | 15.5 | 10.7 | 10.8 | top, guide |  |
| 8 | Vermilion Necklace of the Champion (12027, suffix 990421) | 13.8 |  |  |  | 13.8 | 12.9 | 14.8 | 9.8 | 9.0 | top |  |
| 8 | Vermilion Necklace of the Defender (12027, suffix 990424) | 14.7 |  |  |  | 14.7 | 13.2 | 15.6 | 9.8 | 9.0 | top |  |
| 9 | Granite Necklace of the Champion (12036, suffix 990421) | 13.8 |  |  |  | 13.8 | 12.9 | 14.8 | 9.8 | 9.0 | top |  |
| 9 | Granite Necklace of the Defender (12036, suffix 990424) | 14.7 |  |  |  | 14.7 | 13.2 | 15.6 | 9.8 | 9.0 | top |  |
| 10 | Jungle Necklace of the Champion (12046, suffix 990421) | 13.8 |  |  |  | 13.8 | 12.9 | 14.8 | 9.8 | 9.0 | top |  |
| 10 | Jungle Necklace of the Defender (12046, suffix 990424) | 14.7 |  |  |  | 14.7 | 13.2 | 15.6 | 9.8 | 9.0 | top |  |
| 11 | Talisman of Evasion (13177) | 15.3 |  |  |  | 15.3 | 11.4 | 14.9 | 10.4 | 12.5 | top, guide |  |
| 12 | Scout's Medallion (19534) | 13.2 |  |  |  | 13.2 | 12.9 | 14.9 | 10.2 | 10.2 | top |  |
| 13 | Abyssal War Beads (20695) | 12.7 |  |  |  | 12.7 | 12.8 | 14.8 | 9.8 | 9.1 | top |  |
| 14 | Verek's Collar (11755) | 13.8 |  |  |  | 13.8 | 11.1 | 14.7 | 10.2 | 11.8 | top |  |
| 15 | Quicksilver Pendant of the Champion (12026, suffix 990240) | 13.1 |  |  |  | 13.1 | 12.2 | 13.9 | 9.2 | 8.5 | top |  |
| 15 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 13.9 |  |  |  | 13.9 | 12.5 | 14.7 | 9.3 | 8.5 | top |  |
| 16 | Obsidian Pendant of the Champion (12035, suffix 990240) | 13.1 |  |  |  | 13.1 | 12.2 | 13.9 | 9.2 | 8.5 | top |  |
| 16 | Obsidian Pendant of the Defender (12035, suffix 990244) | 13.9 |  |  |  | 13.9 | 12.5 | 14.7 | 9.3 | 8.5 | top |  |
| 17 | Swamp Pendant of the Champion (12045, suffix 990240) | 13.1 |  |  |  | 13.1 | 12.2 | 13.9 | 9.2 | 8.5 | top |  |
| 17 | Swamp Pendant of the Defender (12045, suffix 990244) | 13.9 |  |  |  | 13.9 | 12.5 | 14.7 | 9.3 | 8.5 | top |  |
| 18 | Frostwolf Legionnaire's Pendant (19095) | 12.6 |  |  |  | 12.6 | 12.6 | 14.7 | 9.7 | 8.9 | top |  |
| 19 | Anastari Heirloom (18728) | 12.2 |  |  |  | 12.2 | 11.7 | 14.2 | 8.7 | 7.8 | top |  |
| 20 | Selenium Chain of the Defender (12025, suffix 990245) | 13.1 |  |  |  | 13.1 | 11.8 | 13.8 | 8.7 | 8.0 | top |  |
| 21 | Marble Necklace of the Defender (12034, suffix 990245) | 13.1 |  |  |  | 13.1 | 11.8 | 13.8 | 8.7 | 8.0 | top |  |
| 25 | Woven Ivy Necklace (19159) | 11.8 |  |  |  | 11.8 | 11.7 | 13.3 | 9.2 | 9.0 | top |  |
| 26 | Conqueror's Medallion (12059) | 11.5 |  |  |  | 11.5 | 11.6 | 13.1 | 9.1 | 8.8 | top |  |
| 31 | Everstaring Abomination Eye (284097) | 12.1 |  |  |  | 12.1 | 12.2 | 12.6 | 8.9 | 8.2 | top |  |
| 43 | Beads of Ogre Might (22150) | 8.8 |  |  |  | 8.8 | 9.3 | 8.3 | 6.9 | 6.7 | guide |  |
| 50 | Lei of Lilies (1315) | 7.7 |  |  |  | 7.7 | 7.5 | 9.1 | 5.7 | 5.2 | unvalued: unmodelled use |  |

## shoulder (33 of 1093 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Leather Shoulders (20194) | 55.3 |  |  | 2.5 | 57.8 | 55.6 | 60.6 | 41.8 | 39.4 | top, current |  |
| 2 | Defiler's Lizardhide Shoulders (20175) | 53.1 |  |  | 2.5 | 55.5 | 53.5 | 58.3 | 40.1 | 37.4 | top |  |
| 3 | Feralheart Pauldrons (226798) | 54.5 |  |  | 0.7 | 55.2 | 52.1 | 57.3 | 38.2 | 35.6 | top, guide |  |
| 4 | Darkspear Pauldrons (272105) | 48.9 |  |  |  | 48.9 | 48.4 | 51.4 | 34.7 | 33.0 | top, guide |  |
| 5 | Golden Mantle of the Dawn (19058) | 45.8 |  |  |  | 45.8 | 44.5 | 49.0 | 32.8 | 30.9 | top |  |
| 6 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 41.1 |  |  |  | 41.1 | 39.3 | 44.1 | 28.4 | 25.7 | top, guide |  |
| 6 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 40.5 |  |  |  | 40.5 | 38.6 | 42.8 | 28.3 | 26.4 | top |  |
| 7 | Wyrmtongue Shoulders (13358) | 41.5 |  |  |  | 41.5 | 39.8 | 43.7 | 29.3 | 28.2 | top |  |
| 8 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 41.8 |  |  |  | 41.8 | 39.5 | 43.5 | 28.5 | 26.3 | top |  |
| 9 | Supreme Shoulders of the Champion (15441, suffix 990458) | 41.8 |  |  |  | 41.8 | 39.5 | 43.5 | 28.5 | 26.3 | top |  |
| 10 | Mighty Spaulders of the Champion (10153, suffix 990374) | 41.5 |  |  |  | 41.5 | 39.1 | 43.2 | 28.2 | 26.1 | top |  |
| 11 | Feralheart Epaulets (226790) | 40.0 |  |  | 0.7 | 40.8 | 40.2 | 42.8 | 29.1 | 27.2 | top |  |
| 12 | Shadowcraft Spaulders (16708) | 39.8 |  |  | 1.0 | 40.9 | 39.2 | 42.5 | 29.1 | 28.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Darkspear Shoulders (272104) | 39.9 |  |  |  | 39.9 | 38.4 | 42.5 | 27.5 | 25.1 | top |  |
| 14 | Nightshade Spaulders of the Champion (10228, suffix 990374) | 40.8 |  |  |  | 40.8 | 38.5 | 42.5 | 27.8 | 25.6 | top |  |
| 15 | Grand Shoulders of the Champion (15693, suffix 990438) | 39.8 |  |  |  | 39.8 | 37.5 | 41.4 | 27.1 | 24.9 | top |  |
| 16 | Peerless Shoulders of the Champion (15432, suffix 990438) | 39.6 |  |  |  | 39.6 | 37.3 | 41.1 | 26.9 | 24.9 | top |  |
| 17 | Flamescarred Shoulders (18374) | 38.5 |  |  |  | 38.5 | 37.9 | 40.8 | 27.5 | 25.9 | top |  |
| 18 | Icy Tomb Spaulders (18699) | 39.0 |  |  |  | 39.0 | 36.6 | 40.5 | 26.6 | 25.2 | top |  |
| 19 | Stormshroud Shoulders (15058) | 37.8 |  |  | 0.3 | 38.0 | 36.2 | 40.4 | 26.9 | 26.6 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 20 | Death's Clutch (14503) | 39.0 |  |  |  | 39.0 | 37.9 | 40.0 | 27.5 | 26.1 | top |  |
| 21 | Spaulders of the Unseen (13116) | 38.2 |  |  |  | 38.2 | 36.6 | 40.0 | 26.9 | 26.0 | top |  |
| 22 | Wanderer's Shoulders of the Champion (10113, suffix 990439) | 38.3 |  |  |  | 38.3 | 36.0 | 39.8 | 25.9 | 23.9 | top |  |
| 26 | Feralheart Mantle (226785) | 35.3 |  |  | 0.7 | 36.0 | 34.5 | 38.0 | 24.9 | 22.8 | set partner |  |
| 27 | Dark Warder's Pauldrons (22241) | 36.4 |  |  |  | 36.4 | 35.2 | 37.9 | 25.9 | 25.1 | top |  |
| 28 | Feralheart Spaulders (226778) | 36.6 |  |  | 0.7 | 37.3 | 36.1 | 37.9 | 25.7 | 23.8 | set partner |  |
| 31 | Truestrike Shoulders (12927) | 36.9 |  |  |  | 36.9 | 36.2 | 36.5 | 25.7 | 24.1 | guide |  |
| 34 | Defias Enforcer's Shoulderpads (276741) | 34.2 |  |  |  | 34.2 | 34.1 | 36.2 | 24.2 | 22.2 | unvalued: set not in the sim |  |
| 41 | Wildheart Spaulders (16718) | 31.2 |  |  | 1.0 | 32.3 | 31.0 | 33.9 | 22.4 | 20.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Dreadmist Mantle (16701) | 23.1 |  |  | 0.7 | 23.7 | 22.9 | 25.9 | 16.9 | 15.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Mantle (16689) | 16.9 |  |  | 0.7 | 17.6 | 16.9 | 18.6 | 12.3 | 11.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Mantle (16695) | 15.3 |  |  | 0.7 | 16.0 | 15.4 | 16.8 | 11.2 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Twilight Cultist Mantle (20406) | 11.1 |  |  |  | 11.1 | 10.6 | 11.2 | 7.3 | 6.8 | unvalued: set not in the sim |  |

## back (29 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Redoubt Cloak (18495) | 31.0 |  |  |  | 31.0 | 28.2 | 32.1 | 20.5 | 18.8 | top, guide |  |
| 2 | Bloodmoon Cloak (12967) | 26.6 |  |  |  | 26.6 | 24.8 | 28.5 | 18.1 | 16.8 | top |  |
| 3 | Stoneskin Gargoyle Cape (13397) | 25.5 |  |  |  | 25.5 | 24.7 | 27.6 | 18.6 | 17.4 | top, guide |  |
| 4 | Shifting Cloak (18511) | 24.8 |  |  |  | 24.8 | 22.0 | 26.7 | 18.4 | 20.3 | top |  |
| 5 | Stalwart Cloak (272415) | 25.7 |  |  |  | 25.7 | 24.9 | 26.3 | 18.0 | 16.3 | top, guide |  |
| 6 | The Emperor's New Cape (11930) | 23.5 |  |  |  | 23.5 | 22.8 | 26.1 | 17.0 | 16.0 | top |  |
| 7 | Predator's Shroud (287044) | 22.9 |  |  |  | 22.9 | 22.4 | 25.2 | 16.8 | 16.0 | top |  |
| 8 | Cloak of Warding (18413) | 24.7 |  |  |  | 24.7 | 21.7 | 23.7 | 15.8 | 13.8 | top, guide |  |
| 9 | Chromatic Cloak (18509) | 22.8 |  |  |  | 22.8 | 23.2 | 24.1 | 15.7 | 13.9 | top |  |
| 10 | Pale Moon Cloak (18734) | 23.2 |  |  |  | 23.2 | 22.1 | 24.1 | 16.1 | 15.2 | top |  |
| 11 | Deathguard's Cloak (20068) | 21.8 |  |  |  | 21.8 | 21.6 | 23.4 | 16.1 | 15.4 | top |  |
| 12 | Phantasmal Cloak (18689) | 21.9 |  |  |  | 21.9 | 21.2 | 23.4 | 15.8 | 14.3 | top |  |
| 13 | Graverot Cape (11677) | 21.1 |  |  |  | 21.1 | 20.2 | 23.2 | 14.8 | 13.4 | top |  |
| 14 | Shadow Prowler's Cloak (22269) | 21.4 |  |  |  | 21.4 | 20.7 | 23.1 | 15.6 | 15.2 | top |  |
| 15 | Master's Cloak of the Champion (10249, suffix 990421) | 21.3 |  |  |  | 21.3 | 20.1 | 22.4 | 14.7 | 13.6 | top |  |
| 15 | Master's Cloak of the Defender (10249, suffix 990424) | 22.1 |  |  |  | 22.1 | 20.4 | 23.1 | 14.8 | 13.6 | top |  |
| 16 | Adventurer's Cape of the Champion (10258, suffix 990421) | 21.3 |  |  |  | 21.3 | 20.1 | 22.4 | 14.7 | 13.6 | top |  |
| 16 | Adventurer's Cape of the Defender (10258, suffix 990424) | 22.1 |  |  |  | 22.1 | 20.4 | 23.1 | 14.8 | 13.6 | top |  |
| 17 | Masterwork Cape of the Champion (10267, suffix 990421) | 21.3 |  |  |  | 21.3 | 20.1 | 22.4 | 14.7 | 13.6 | top |  |
| 17 | Masterwork Cape of the Defender (10267, suffix 990424) | 22.1 |  |  |  | 22.1 | 20.4 | 23.1 | 14.8 | 13.6 | top |  |
| 18 | Supreme Cape of the Champion (15437, suffix 990421) | 21.3 |  |  |  | 21.3 | 20.1 | 22.4 | 14.7 | 13.6 | top |  |
| 18 | Supreme Cape of the Defender (15437, suffix 990424) | 22.1 |  |  |  | 22.1 | 20.4 | 23.1 | 14.8 | 13.6 | top |  |
| 19 | Armswake Cloak (13203) | 20.7 |  |  |  | 20.7 | 20.3 | 22.9 | 15.0 | 13.8 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 21.1 |  |  |  | 21.1 | 20.4 | 22.3 | 14.9 | 13.4 | top |  |
| 22 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 21.1 |  |  |  | 21.1 | 19.4 | 22.1 | 14.1 | 12.9 | top |  |
| 24 | Mercurial Cloak of the Defender (10159, suffix 990244) | 21.1 |  |  |  | 21.1 | 19.4 | 22.1 | 14.1 | 12.9 | top |  |
| 25 | Eternal Cloak of the Defender (14331, suffix 990244) | 21.1 |  |  |  | 21.1 | 19.4 | 22.1 | 14.1 | 12.9 | top |  |
| 29 | Horseman's Unyielding Shroud (284100) | 19.9 |  |  |  | 19.9 | 19.7 | 21.8 | 14.7 | 13.6 | top |  |
| 57 | Howler's Furs (272414) | 18.6 |  |  |  | 18.6 | 18.7 | 18.4 | 13.6 | 12.8 | current |  |

## chest (32 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Armor (226804) | 78.2 |  |  | 0.7 | 78.8 | 74.8 | 82.5 | 55.1 | 51.1 | top, guide |  |
| 2 | Breastplate of Bloodthirst (12757) | 66.7 |  |  |  | 66.7 | 64.9 | 69.0 | 47.8 | 46.0 | top |  |
| 3 | Songbird Blouse (13378) | 64.8 |  |  |  | 64.8 | 61.0 | 67.2 | 44.5 | 41.6 | top, guide |  |
| 4 | Feralheart Tunic (226795) | 57.2 |  |  | 0.7 | 58.0 | 57.7 | 61.0 | 41.5 | 38.8 | top |  |
| 5 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 58.5 |  |  |  | 58.5 | 55.1 | 60.9 | 39.8 | 36.7 | top |  |
| 6 | Supreme Breastplate of the Champion (15442, suffix 990595) | 58.5 |  |  |  | 58.5 | 55.1 | 60.9 | 39.8 | 36.7 | top |  |
| 7 | Mighty Tunic of the Champion (10151, suffix 990575) | 57.2 |  |  |  | 57.2 | 53.9 | 59.5 | 38.8 | 35.9 | top |  |
| 8 | Nightshade Tunic of the Champion (10220, suffix 990575) | 56.6 |  |  |  | 56.6 | 53.4 | 58.9 | 38.5 | 35.5 | top |  |
| 9 | Grand Breastplate of the Champion (15195, suffix 990575) | 56.3 |  |  |  | 56.3 | 53.0 | 58.5 | 38.2 | 35.2 | top |  |
| 10 | Peerless Armor of the Champion (15433, suffix 990575) | 55.9 |  |  |  | 55.9 | 52.6 | 58.0 | 38.0 | 35.0 | top |  |
| 11 | Feralheart Embrace (226783) | 54.8 |  |  | 0.7 | 55.5 | 52.7 | 58.0 | 38.0 | 34.3 | top |  |
| 12 | Shadowcraft Tunic (16721) | 55.0 |  |  | 1.0 | 56.0 | 54.0 | 57.7 | 39.6 | 38.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Hyena Hide Jerkin (18478) | 55.9 |  |  |  | 55.9 | 51.9 | 57.2 | 37.6 | 35.5 | top |  |
| 14 | Wanderer's Armor of the Champion (10105, suffix 990543) | 54.8 |  |  |  | 54.8 | 51.5 | 56.8 | 37.1 | 34.2 | top |  |
| 15 | Ghansurok Hide Tunic (275708) | 52.1 |  |  |  | 52.1 | 50.2 | 54.8 | 36.5 | 35.2 | top |  |
| 16 | Swashbuckler's Breastplate of the Champion (10182, suffix 990546) | 51.5 |  |  |  | 51.5 | 48.6 | 53.6 | 35.0 | 32.3 | top |  |
| 17 | Feralheart Vest (226776) | 50.5 |  |  | 0.7 | 51.1 | 48.4 | 53.5 | 34.1 | 31.3 | top |  |
| 18 | Praetorian Padded Armor of the Champion (15179, suffix 990546) | 51.1 |  |  |  | 51.1 | 48.2 | 53.2 | 34.8 | 32.1 | top |  |
| 19 | Mixologist's Tunic (12793) | 50.0 |  |  |  | 50.0 | 48.6 | 53.0 | 35.6 | 33.5 | top |  |
| 20 | Hakkari Breastplate (10781) | 51.3 |  |  |  | 51.3 | 47.5 | 53.0 | 34.2 | 31.6 | top |  |
| 21 | Dawn Armor (252483) | 52.9 |  |  |  | 52.9 | 52.3 | 52.5 | 37.2 | 36.1 | top, current |  |
| 25 | Nightbrace Tunic (12603) | 49.5 |  |  |  | 49.5 | 48.0 | 51.2 | 34.6 | 32.6 | top |  |
| 27 | Defias Enforcer's Chest (287020) | 48.2 |  |  |  | 48.2 | 46.6 | 50.5 | 34.4 | 33.1 | top, unvalued: set not in the sim |  |
| 31 | Cadaverous Armor (14637) | 45.5 |  |  | 1.2 | 46.8 | 44.8 | 48.5 | 33.6 | 32.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 34 | Timbermaw Tunic (252484) | 47.7 |  |  |  | 47.7 | 48.1 | 48.2 | 34.4 | 32.9 | top, guide |  |
| 38 | Wildheart Vest (16706) | 43.8 |  |  | 1.0 | 44.8 | 43.0 | 47.0 | 30.9 | 28.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Stormshroud Armor (15056) | 36.9 |  |  | 0.3 | 37.1 | 36.6 | 37.8 | 25.7 | 25.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 81 | Dreadmist Robe (16700) | 33.4 |  |  | 0.7 | 34.0 | 32.6 | 36.9 | 23.6 | 21.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Robe (16690) | 27.1 |  |  | 0.7 | 27.7 | 26.8 | 29.9 | 19.5 | 17.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | The Postmaster's Tunic (13388) | 26.7 |  |  | 0.8 | 27.5 | 26.6 | 29.6 | 19.4 | 17.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 119 | Magister's Robes (16688) | 24.0 |  |  | 0.7 | 24.6 | 23.8 | 26.2 | 17.2 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Twilight Cultist Robe (20407) | 14.8 |  |  |  | 14.8 | 14.1 | 14.9 | 9.8 | 9.0 | unvalued: set not in the sim |  |

## wrist (30 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Wristguards (226796) | 34.9 |  |  | 0.7 | 35.6 | 33.9 | 37.6 | 25.0 | 23.4 | top, guide |  |
| 2 | Magistrate's Cuffs (18726) | 36.4 |  |  |  | 36.4 | 33.3 | 37.5 | 24.1 | 22.1 | top |  |
| 3 | Malefic Bracers (18700) | 31.4 |  |  |  | 31.4 | 29.9 | 33.7 | 21.9 | 20.4 | top, guide |  |
| 4 | Forest Stalker's Bracers (19587) | 31.0 |  |  |  | 31.0 | 30.1 | 32.6 | 22.6 | 22.0 | top |  |
| 5 | Yeti Hide Bracers (19113) | 29.4 |  |  |  | 29.4 | 28.5 | 31.6 | 21.1 | 19.9 | top |  |
| 6 | Blackmist Armguards (12966) | 30.1 |  |  |  | 30.1 | 29.0 | 30.5 | 20.8 | 19.4 | top, current |  |
| 7 | War Painted Cuffs (277222) | 28.9 |  |  |  | 28.9 | 26.2 | 29.3 | 18.9 | 17.3 | top |  |
| 8 | Darkwater Bracers of Stamina (10800, suffix 287) | 26.9 |  |  |  | 26.9 | 25.4 | 28.9 | 18.4 | 17.0 | top |  |
| 8 | Darkwater Bracers of the Monkey (10800, suffix 610) | 26.4 |  |  |  | 26.4 | 24.9 | 27.9 | 18.2 | 17.4 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 27.1 |  |  |  | 27.1 | 26.4 | 28.6 | 19.8 | 19.3 | top |  |
| 10 | Feralheart Bands (226788) | 26.2 |  |  | 0.7 | 26.9 | 26.2 | 28.4 | 19.6 | 18.6 | top |  |
| 11 | Wristguards of Renown (22204) | 26.6 |  |  |  | 26.6 | 25.9 | 28.4 | 19.2 | 18.4 | top |  |
| 12 | Bracers of the Eclipse (18375) | 26.6 |  |  |  | 26.6 | 25.9 | 28.1 | 19.2 | 18.4 | top |  |
| 13 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 26.9 |  |  |  | 26.9 | 25.3 | 28.1 | 18.4 | 16.9 | top |  |
| 14 | Mighty Armsplints of the Champion (10147, suffix 990421) | 26.6 |  |  |  | 26.6 | 25.1 | 27.9 | 18.2 | 16.8 | top |  |
| 15 | Supreme Bracers of the Champion (15436, suffix 990421) | 26.6 |  |  |  | 26.6 | 25.1 | 27.9 | 18.2 | 16.8 | top |  |
| 16 | Cinderhide Armsplints of Stamina (11764, suffix 287) | 25.1 |  |  |  | 25.1 | 24.9 | 27.9 | 17.8 | 16.1 | top |  |
| 16 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 24.9 |  |  |  | 24.9 | 24.6 | 27.1 | 17.9 | 16.8 | top |  |
| 17 | Arena Bracers (18710) | 25.2 |  |  |  | 25.2 | 24.4 | 27.6 | 17.9 | 16.7 | top |  |
| 18 | Tattered Explorer's Cuffs (287039) | 25.1 |  |  |  | 25.1 | 24.5 | 27.1 | 17.9 | 16.4 | top |  |
| 19 | Shadowcraft Bracers (16710) | 24.6 |  |  | 1.0 | 25.6 | 24.6 | 27.0 | 18.5 | 17.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Nightshade Armguards of the Champion (10223, suffix 990240) | 25.7 |  |  |  | 25.7 | 24.2 | 26.8 | 17.5 | 16.2 | top |  |
| 21 | Grand Armguards of the Champion (15188, suffix 990240) | 25.5 |  |  |  | 25.5 | 24.0 | 26.6 | 17.4 | 16.1 | top |  |
| 22 | Chillhide Bracers (13537) | 25.8 |  |  |  | 25.8 | 23.7 | 26.3 | 16.9 | 15.6 | top |  |
| 30 | Feralheart Wraps (226775) | 21.3 |  |  | 0.7 | 21.9 | 21.1 | 23.4 | 15.3 | 14.0 | set partner |  |
| 31 | Feralheart Bindings (226782) | 21.3 |  |  | 0.7 | 21.9 | 21.1 | 23.3 | 15.3 | 14.0 | set partner |  |
| 57 | Dreadmist Bracers (16703) | 14.4 |  |  | 0.7 | 15.1 | 14.7 | 16.6 | 10.9 | 9.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Wildheart Bracers (16714) | 14.2 |  |  | 1.0 | 15.2 | 14.7 | 15.4 | 10.8 | 10.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Devout Bracers (16697) | 12.1 |  |  | 0.7 | 12.8 | 12.3 | 13.8 | 9.2 | 8.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Magister's Bindings (16683) | 11.9 |  |  | 0.7 | 12.6 | 11.9 | 13.4 | 8.7 | 7.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (29 of 1151 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Grips (226802) | 50.1 |  |  | 0.7 | 50.8 | 45.6 | 52.5 | 35.4 | 35.5 | top, guide |  |
| 2 | Raider Gloves (272099) | 46.5 |  |  |  | 46.5 | 45.0 | 49.3 | 33.6 | 32.6 | top, current |  |
| 3 | Plaguebat Fur Gloves (18744) | 45.4 |  |  |  | 45.4 | 41.9 | 46.8 | 30.6 | 29.1 | top |  |
| 4 | Quickdraw Gloves (18377) | 44.8 |  |  |  | 44.8 | 40.5 | 45.6 | 30.4 | 29.8 | top |  |
| 5 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 42.2 |  |  |  | 42.2 | 40.2 | 44.8 | 29.7 | 27.6 | top, guide |  |
| 6 | Raider Gloves (272100) | 39.6 |  |  |  | 39.6 | 38.4 | 42.0 | 28.7 | 27.9 | top, guide |  |
| 7 | Hivethrasher's Claws (275613) | 38.2 |  |  |  | 38.2 | 37.0 | 41.5 | 26.9 | 25.1 | top |  |
| 8 | Adventurer's Gloves of the Champion (10260, suffix 990458) | 38.0 |  |  |  | 38.0 | 35.9 | 39.6 | 25.9 | 23.9 | top |  |
| 9 | Supreme Gloves of the Champion (15438, suffix 990458) | 38.0 |  |  |  | 38.0 | 35.9 | 39.6 | 25.9 | 23.9 | top |  |
| 10 | Mighty Gauntlets of the Champion (10149, suffix 990374) | 37.3 |  |  |  | 37.3 | 35.1 | 39.0 | 25.4 | 23.5 | top |  |
| 11 | Grand Gauntlets of the Champion (15192, suffix 990374) | 37.1 |  |  |  | 37.1 | 35.0 | 38.8 | 25.3 | 23.4 | top |  |
| 12 | Panic Hands (260211) | 35.5 |  |  |  | 35.5 | 34.6 | 37.8 | 25.6 | 24.5 | top |  |
| 13 | Bileblister Claws (275610) | 34.8 |  |  |  | 34.8 | 33.6 | 37.8 | 24.2 | 22.1 | top |  |
| 14 | Nightshade Gloves of the Champion (10225, suffix 990438) | 36.1 |  |  |  | 36.1 | 34.0 | 37.6 | 24.6 | 22.8 | top |  |
| 15 | Peerless Gloves of the Champion (15429, suffix 990438) | 36.0 |  |  |  | 36.0 | 33.9 | 37.5 | 24.5 | 22.6 | top |  |
| 16 | Shadowcraft Gloves (16712) | 34.0 |  |  | 1.0 | 35.1 | 34.0 | 37.0 | 25.4 | 24.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Feralheart Fists (226793) | 34.2 |  |  | 0.7 | 35.0 | 34.0 | 36.8 | 25.2 | 24.1 | top |  |
| 18 | Timbermaw Brawlers (19049) | 35.1 |  |  |  | 35.1 | 34.4 | 36.8 | 25.6 | 24.7 | top |  |
| 19 | Stonebark Gauntlets (18344) | 34.1 |  |  |  | 34.1 | 33.0 | 36.2 | 23.8 | 22.9 | top |  |
| 20 | Wanderer's Gloves of the Champion (10110, suffix 990439) | 34.3 |  |  |  | 34.3 | 32.2 | 35.6 | 23.3 | 21.5 | top |  |
| 21 | Gordok's Gloves (18368) | 32.6 |  |  |  | 32.6 | 32.9 | 34.4 | 22.9 | 21.1 | top |  |
| 26 | Cadaverous Gloves (14640) | 31.4 |  |  | 1.2 | 32.6 | 31.9 | 33.9 | 23.6 | 21.9 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 33 | Feralheart Hands (226777) | 29.1 |  |  | 0.7 | 29.9 | 28.7 | 31.7 | 20.7 | 18.9 | set partner |  |
| 38 | Feralheart Gauntlets (226784) | 28.4 |  |  | 0.7 | 29.1 | 27.9 | 30.8 | 20.1 | 18.4 | set partner |  |
| 56 | Stormshroud Gloves (21278) | 24.2 |  |  | 0.3 | 24.5 | 25.2 | 23.4 | 16.6 | 15.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 66 | Dreadmist Wraps (16705) | 22.1 |  |  | 0.7 | 22.7 | 22.3 | 23.4 | 16.2 | 14.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Wildheart Gloves (16717) | 20.1 |  |  | 1.0 | 21.1 | 20.1 | 21.4 | 14.3 | 13.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Magister's Gloves (16684) | 16.1 |  |  | 0.7 | 16.8 | 16.2 | 18.1 | 11.9 | 10.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Devout Gloves (16692) | 16.1 |  |  | 0.7 | 16.8 | 16.2 | 18.1 | 11.8 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (33 of 954 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Waistguard (226797) | 48.9 |  |  | 0.7 | 49.5 | 46.4 | 51.3 | 34.2 | 32.2 | top, guide |  |
| 2 | Veilpiercer Girdle (280070) | 45.5 |  |  |  | 45.5 | 41.5 | 46.2 | 30.1 | 28.1 | top |  |
| 3 | Dinosaur Hide Belt (287040) | 41.9 |  |  |  | 41.9 | 40.0 | 44.8 | 29.6 | 27.4 | top, guide |  |
| 4 | Nagmara's Whipping Belt (11866) | 42.8 |  |  |  | 42.8 | 39.1 | 43.4 | 28.3 | 26.1 | top |  |
| 5 | Shifter's Belt (272396) | 39.0 |  |  |  | 39.0 | 37.9 | 41.1 | 28.4 | 27.8 | top, current |  |
| 6 | Hivethrasher's Girdle (275614) | 36.9 |  |  |  | 36.9 | 35.7 | 40.3 | 26.1 | 24.2 | top, guide |  |
| 7 | Frostbite Girdle (14502) | 36.2 |  |  |  | 36.2 | 35.0 | 38.9 | 25.9 | 24.6 | top |  |
| 8 | Flamescarred Girdle (13526) | 35.7 |  |  |  | 35.7 | 34.2 | 37.6 | 24.1 | 21.8 | top |  |
| 9 | Adventurer's Belt of the Champion (10259, suffix 990374) | 35.8 |  |  |  | 35.8 | 33.7 | 37.4 | 24.4 | 22.6 | top |  |
| 10 | Frostwolf Leather Belt (19089) | 34.8 |  |  |  | 34.8 | 33.9 | 37.2 | 25.0 | 23.7 | top |  |
| 11 | Supreme Sash of the Champion (15434, suffix 990374) | 35.5 |  |  |  | 35.5 | 33.5 | 37.2 | 24.3 | 22.4 | top |  |
| 12 | Girdle of Beastial Fury (11686) | 36.6 |  |  |  | 36.6 | 34.5 | 37.1 | 25.1 | 23.6 | top |  |
| 13 | Serpentine Sash (13118) | 34.6 |  |  |  | 34.6 | 33.6 | 37.1 | 25.0 | 23.9 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 36.5 |  |  |  | 36.5 | 33.1 | 36.9 | 24.6 | 24.5 | top |  |
| 15 | Feralheart Girdle (226789) | 34.4 |  |  | 0.7 | 35.0 | 34.2 | 36.0 | 25.2 | 24.1 | top, guide |  |
| 16 | Mighty Girdle of the Champion (10145, suffix 990438) | 34.4 |  |  |  | 34.4 | 32.4 | 35.9 | 23.5 | 21.7 | top |  |
| 17 | Belt of the Trickster (22325) | 33.6 |  |  |  | 33.6 | 32.3 | 35.6 | 24.0 | 23.3 | top |  |
| 18 | Nightshade Girdle of the Champion (10221, suffix 990438) | 34.0 |  |  |  | 34.0 | 32.0 | 35.5 | 23.2 | 21.4 | top |  |
| 19 | Bramblewood Belt (22761) | 32.5 |  |  |  | 32.5 | 31.6 | 35.0 | 22.3 | 20.6 | top |  |
| 20 | Mugger's Belt (18505) | 31.6 |  | 1.1 |  | 32.6 | 33.0 | 35.0 | 23.1 | 20.8 | top |  |
| 21 | Cadaverous Belt (14636) | 31.6 |  |  | 1.2 | 32.8 | 31.2 | 34.8 | 24.1 | 23.7 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 22 | Shadowcraft Belt (16713) | 31.8 |  |  | 1.0 | 32.8 | 31.9 | 34.6 | 23.9 | 22.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Grand Belt of the Champion (15191, suffix 990439) | 33.0 |  |  |  | 33.0 | 30.9 | 34.3 | 22.4 | 20.7 | top |  |
| 27 | Might of the Timbermaw (19044) | 32.5 |  |  |  | 32.5 | 31.9 | 34.0 | 23.8 | 23.1 | top |  |
| 28 | Defiler's Leather Girdle (20190) | 30.6 |  |  | 2.5 | 33.0 | 33.5 | 34.0 | 24.1 | 21.9 | top |  |
| 36 | Defiler's Lizardhide Girdle (20171) | 28.6 |  |  | 2.5 | 31.1 | 31.2 | 32.2 | 22.2 | 19.8 | set partner |  |
| 38 | Feralheart Cord (226780) | 28.8 |  |  | 0.7 | 29.4 | 28.4 | 31.4 | 20.6 | 18.8 | set partner |  |
| 39 | Cloudrunner Girdle (13252) | 30.9 |  |  |  | 30.9 | 29.5 | 31.1 | 21.9 | 20.8 | guide |  |
| 40 | Feralheart Sash (226772) | 28.5 |  |  | 0.7 | 29.2 | 29.6 | 30.8 | 20.4 | 18.2 | set partner |  |
| 44 | Wildheart Belt (16716) | 24.8 |  |  | 1.0 | 25.8 | 24.8 | 27.3 | 18.1 | 16.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Belt (16702) | 16.9 |  |  | 0.7 | 17.5 | 16.8 | 18.9 | 12.3 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Magister's Belt (16685) | 13.8 |  |  | 0.7 | 14.4 | 13.8 | 15.3 | 10.1 | 9.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Belt (16696) | 11.9 |  |  | 0.7 | 12.6 | 12.1 | 13.2 | 8.9 | 8.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (30 of 1291 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Legguards (226799) | 73.7 |  |  | 0.7 | 74.4 | 70.0 | 77.8 | 51.4 | 48.0 | top, guide |  |
| 2 | Outrider's Leather Pants (22740) | 68.6 |  |  |  | 68.6 | 67.3 | 73.2 | 48.8 | 45.6 | top, current |  |
| 3 | Warstrife Leggings (11821) | 62.0 |  |  |  | 62.0 | 56.4 | 64.8 | 42.9 | 42.3 | top, guide |  |
| 4 | Outrider's Lizardhide Pants (22741) | 61.0 |  |  |  | 61.0 | 59.0 | 64.4 | 43.5 | 40.4 | top, guide |  |
| 5 | Leggings of Freedom and Sorrow (270115) | 58.6 |  |  |  | 58.6 | 54.4 | 60.5 | 39.6 | 37.4 | top |  |
| 6 | Crypt Stalker Leggings (13531) | 57.1 |  |  |  | 57.1 | 52.2 | 57.9 | 36.9 | 34.5 | top |  |
| 7 | Unbridled Leggings (18298) | 56.0 |  |  |  | 56.0 | 51.9 | 57.3 | 37.5 | 34.6 | top |  |
| 8 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 53.2 |  |  |  | 53.2 | 50.0 | 55.4 | 36.1 | 33.4 | top |  |
| 9 | Mighty Leggings of the Champion (10152, suffix 990575) | 52.9 |  |  |  | 52.9 | 49.7 | 55.0 | 35.9 | 33.1 | top |  |
| 10 | Supreme Leggings of the Champion (15440, suffix 990575) | 52.9 |  |  |  | 52.9 | 49.7 | 55.0 | 35.9 | 33.1 | top |  |
| 11 | Cured Staghide Leggings (276339) | 53.9 |  |  |  | 53.9 | 49.5 | 54.8 | 36.0 | 33.9 | top |  |
| 12 | Nightshade Leggings of the Champion (10227, suffix 990575) | 52.5 |  |  |  | 52.5 | 49.4 | 54.6 | 35.6 | 32.9 | top |  |
| 13 | Grand Legguards of the Champion (15194, suffix 990575) | 52.0 |  |  |  | 52.0 | 49.0 | 54.2 | 35.4 | 32.7 | top |  |
| 14 | Feralheart Trousers (226791) | 49.4 |  |  | 0.7 | 50.0 | 48.6 | 53.0 | 35.8 | 33.6 | top |  |
| 15 | Peerless Leggings of the Champion (15431, suffix 990543) | 50.7 |  |  |  | 50.7 | 47.6 | 52.7 | 34.5 | 31.8 | top |  |
| 16 | Shadowcraft Pants (16709) | 48.8 |  |  | 1.0 | 49.8 | 47.8 | 52.6 | 35.5 | 34.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Cadaverous Leggings (14638) | 47.0 |  |  | 1.2 | 48.2 | 46.3 | 51.2 | 35.0 | 33.8 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 18 | Plaguehound Leggings (18736) | 49.2 |  |  |  | 49.2 | 47.5 | 50.0 | 34.8 | 33.9 | top |  |
| 19 | Wanderer's Leggings of the Champion (10112, suffix 990546) | 47.9 |  |  |  | 47.9 | 45.1 | 49.9 | 32.6 | 30.1 | top |  |
| 20 | Warbear Woolies (15065) | 46.5 |  |  |  | 46.5 | 45.5 | 48.6 | 33.9 | 32.6 | top, guide |  |
| 26 | Feralheart Pants (226787) | 42.2 |  |  | 0.7 | 42.9 | 41.2 | 45.5 | 29.6 | 27.1 | set partner |  |
| 30 | Wildheart Kilt (16719) | 41.0 |  |  | 1.0 | 42.0 | 40.8 | 44.3 | 29.6 | 27.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Feralheart Kilt (226779) | 40.6 |  |  | 0.7 | 41.4 | 39.7 | 43.6 | 28.4 | 26.1 | set partner |  |
| 45 | Blademaster Leggings (12963) | 40.5 |  |  |  | 40.5 | 37.1 | 40.0 | 28.8 | 31.3 | top |  |
| 64 | Defias Enforcer's Legguards (276746) | 35.9 |  |  |  | 35.9 | 35.5 | 35.8 | 25.2 | 24.2 | unvalued: set not in the sim |  |
| 76 | Stormshroud Pants (15057) | 32.1 |  |  | 0.3 | 32.4 | 32.1 | 33.0 | 22.6 | 22.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 87 | Dreadmist Leggings (16699) | 26.1 |  |  | 0.7 | 26.8 | 25.9 | 29.1 | 18.9 | 17.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Leggings (16687) | 25.6 |  |  | 0.7 | 26.3 | 25.7 | 27.0 | 18.6 | 17.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | The Postmaster's Trousers (13389) | 23.8 |  |  | 0.8 | 24.6 | 23.8 | 26.6 | 17.4 | 15.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 97 | Devout Skirt (16694) | 23.8 |  |  | 0.7 | 24.4 | 23.6 | 26.4 | 17.2 | 15.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 1089 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drudge Boots (21532) | 54.5 |  |  |  | 54.5 | 53.3 | 58.3 | 38.8 | 37.0 | top, current |  |
| 2 | Feralheart Treads (226803) | 53.0 |  |  | 0.7 | 53.7 | 51.5 | 57.3 | 38.0 | 35.4 | top, guide |  |
| 3 | Defiler's Leather Boots (20186) | 43.9 |  |  | 2.5 | 46.3 | 44.6 | 49.0 | 33.5 | 31.5 | top |  |
| 4 | Boots of Ferocity (22472) | 46.7 |  |  |  | 46.7 | 43.7 | 47.9 | 31.9 | 30.1 | top, guide |  |
| 5 | Ash Covered Boots (18716) | 45.2 |  |  |  | 45.2 | 40.8 | 47.5 | 31.6 | 32.2 | top, guide |  |
| 6 | Defiler's Lizardhide Boots (20167) | 42.4 |  |  | 2.5 | 44.9 | 43.2 | 47.4 | 32.4 | 30.1 | top |  |
| 7 | Potent Treads (279906) | 45.7 |  |  |  | 45.7 | 42.5 | 46.8 | 30.6 | 28.2 | top |  |
| 8 | Cadaverous Walkers (14641) | 41.4 |  |  | 1.2 | 42.5 | 41.2 | 45.5 | 30.4 | 27.9 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 9 | Coal Miner Boots (18043) | 43.4 |  |  |  | 43.4 | 41.1 | 45.4 | 29.6 | 27.2 | top |  |
| 10 | Dawn Treaders (19052) | 42.0 |  |  |  | 42.0 | 40.7 | 45.0 | 30.1 | 28.6 | top |  |
| 11 | Feralheart Walkers (226794) | 39.9 |  |  | 0.7 | 40.5 | 39.4 | 42.9 | 29.1 | 27.6 | top |  |
| 12 | Sedge Boots (18424) | 39.4 |  |  |  | 39.4 | 37.6 | 42.0 | 26.9 | 24.8 | top |  |
| 13 | Supreme Shoes of the Champion (15435, suffix 990458) | 39.9 |  |  |  | 39.9 | 37.6 | 41.6 | 27.2 | 25.1 | top |  |
| 14 | Slitherscale Boots (10801) | 40.6 |  |  |  | 40.6 | 37.4 | 41.4 | 26.9 | 24.8 | top |  |
| 15 | Adventurer's Boots of the Champion (10257, suffix 990374) | 39.6 |  |  |  | 39.6 | 37.4 | 41.3 | 26.9 | 24.9 | top |  |
| 16 | Dunestalker's Boots (20715) | 39.0 |  |  |  | 39.0 | 37.7 | 41.0 | 27.9 | 26.9 | top |  |
| 17 | Mighty Boots of the Champion (10146, suffix 990374) | 39.2 |  |  |  | 39.2 | 37.0 | 40.9 | 26.7 | 24.6 | top |  |
| 18 | Shadefiend Boots (11675) | 38.9 |  |  |  | 38.9 | 37.1 | 40.8 | 27.3 | 26.0 | top |  |
| 19 | Grand Boots of the Champion (15189, suffix 990374) | 39.0 |  |  |  | 39.0 | 36.8 | 40.7 | 26.6 | 24.6 | top |  |
| 20 | Mud Stained Boots (18476) | 38.9 |  |  |  | 38.9 | 36.6 | 40.6 | 26.4 | 24.4 | top |  |
| 21 | Mongoose Boots (18506) | 38.5 |  |  |  | 38.5 | 36.9 | 40.5 | 27.2 | 26.4 | top |  |
| 22 | Shadowcraft Boots (16711) | 37.4 |  |  | 1.0 | 38.4 | 37.0 | 39.9 | 27.4 | 26.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Hivethrasher's Boots (275615) | 36.9 |  |  |  | 36.9 | 35.5 | 39.0 | 26.0 | 25.0 | top |  |
| 28 | Swiftwalker Boots (12553) | 36.5 |  |  |  | 36.5 | 35.2 | 38.4 | 26.1 | 25.2 | top |  |
| 35 | Defias Enforcer's Prowlers (287021) | 34.0 |  |  |  | 34.0 | 33.2 | 36.5 | 24.1 | 22.4 | unvalued: set not in the sim |  |
| 40 | Feralheart Galoshes (226774) | 32.8 |  |  | 0.7 | 33.5 | 32.1 | 35.4 | 23.1 | 21.1 | set partner |  |
| 41 | Feralheart Sandals (226781) | 32.8 |  |  | 0.7 | 33.5 | 32.1 | 35.4 | 23.1 | 21.1 | set partner |  |
| 51 | Wildheart Boots (16715) | 29.8 |  |  | 1.0 | 30.8 | 29.6 | 32.5 | 21.4 | 19.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Dreadmist Sandals (16704) | 24.2 |  |  | 0.7 | 24.9 | 24.1 | 27.4 | 17.8 | 16.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | The Postmaster's Treads (13391) | 22.3 |  |  | 0.8 | 23.1 | 22.4 | 25.2 | 16.5 | 15.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 94 | Devout Sandals (16691) | 18.1 |  |  | 0.7 | 18.7 | 18.1 | 20.1 | 13.2 | 12.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Boots (16682) | 16.5 |  |  | 0.7 | 17.1 | 16.6 | 18.3 | 12.1 | 11.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Stormcloth Boots (10039) | 16.3 |  |  |  | 16.3 | 15.8 | 17.9 | 11.4 | 10.4 | unvalued: set not in the sim |  |

## finger (35 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ring of Awareness (272409) | 22.6 |  |  |  | 22.6 | 19.9 | 22.4 | 14.8 | 13.7 | top, guide |  |
| 2 | Band of the Steadfast Hero (22331) | 20.9 |  |  |  | 20.9 | 18.8 | 21.4 | 14.0 | 12.9 | top, guide |  |
| 3 | Myrmidon's Signet (2246) | 17.0 |  |  |  | 17.0 | 17.0 | 19.5 | 13.2 | 12.7 | top |  |
| 4 | Drakeclaw Band of Stamina (10795, suffix 287) | 17.8 |  |  |  | 17.8 | 16.3 | 19.2 | 12.2 | 11.1 | top |  |
| 4 | Drakeclaw Band of the Monkey (10795, suffix 610) | 17.2 |  |  |  | 17.2 | 15.7 | 18.1 | 11.9 | 11.5 | top |  |
| 5 | Ring of Demonic Potency (18315) | 18.6 |  |  |  | 18.6 | 16.2 | 18.8 | 11.9 | 10.9 | top, guide |  |
| 6 | Band of Flesh (13373) | 16.1 |  |  |  | 16.1 | 15.8 | 18.4 | 12.2 | 11.2 | top, guide |  |
| 7 | Naglering (11669) | 18.4 | -0.6 |  |  | 17.9 | 15.8 | 18.4 | 11.6 | 10.3 | top, guide |  |
| 8 | Ezra's Seal of Authenticity (276396) | 16.5 |  |  |  | 16.5 | 14.7 | 17.9 | 12.1 | 12.3 | top |  |
| 9 | Ouroboros Ring (260216) | 15.8 |  |  |  | 15.8 | 15.3 | 17.5 | 11.7 | 10.4 | top, guide |  |
| 10 | Opal Ring of the Champion (11980, suffix 990417) | 14.7 |  |  |  | 14.7 | 13.8 | 15.9 | 10.4 | 9.7 | top |  |
| 10 | Opal Ring of the Defender (11980, suffix 990423) | 15.4 |  |  |  | 15.4 | 14.1 | 16.5 | 10.4 | 9.5 | top |  |
| 11 | Prismatic Band of the Champion (12017, suffix 990417) | 14.7 |  |  |  | 14.7 | 13.8 | 15.9 | 10.4 | 9.7 | top |  |
| 11 | Prismatic Band of the Defender (12017, suffix 990423) | 15.4 |  |  |  | 15.4 | 14.1 | 16.5 | 10.4 | 9.5 | top |  |
| 12 | Peridot Circle of the Champion (11979, suffix 990421) | 13.8 |  |  |  | 13.8 | 12.9 | 14.8 | 9.8 | 9.0 | top |  |
| 12 | Peridot Circle of the Defender (11979, suffix 990424) | 14.7 |  |  |  | 14.7 | 13.2 | 15.6 | 9.8 | 9.0 | top |  |
| 13 | Vermilion Band of the Champion (11992, suffix 990421) | 13.8 |  |  |  | 13.8 | 12.9 | 14.8 | 9.8 | 9.0 | top |  |
| 13 | Vermilion Band of the Defender (11992, suffix 990424) | 14.7 |  |  |  | 14.7 | 13.2 | 15.6 | 9.8 | 9.0 | top |  |
| 14 | Granite Ring of the Champion (12005, suffix 990421) | 13.8 |  |  |  | 13.8 | 12.9 | 14.8 | 9.8 | 9.0 | top |  |
| 14 | Granite Ring of the Defender (12005, suffix 990424) | 14.7 |  |  |  | 14.7 | 13.2 | 15.6 | 9.8 | 9.0 | top |  |
| 15 | Jungle Ring of the Champion (12016, suffix 990421) | 13.8 |  |  |  | 13.8 | 12.9 | 14.8 | 9.8 | 9.0 | top |  |
| 15 | Jungle Ring of the Defender (12016, suffix 990424) | 14.7 |  |  |  | 14.7 | 13.2 | 15.6 | 9.8 | 9.0 | top |  |
| 16 | Insurgent's Band (272064) | 13.2 |  |  |  | 13.2 | 13.3 | 15.5 | 10.2 | 9.4 | top |  |
| 17 | Ring of Protection (15855) | 14.4 |  |  |  | 14.4 | 13.4 | 15.5 | 10.2 | 8.7 | top, guide |  |
| 18 | Jasper Link of the Defender (11978, suffix 990244) | 13.9 |  |  |  | 13.9 | 12.5 | 14.7 | 9.3 | 8.5 | top |  |
| 19 | Quicksilver Ring of the Defender (11991, suffix 990244) | 13.9 |  |  |  | 13.9 | 12.5 | 14.7 | 9.3 | 8.5 | top |  |
| 20 | Obsidian Band of the Defender (12004, suffix 990244) | 13.9 |  |  |  | 13.9 | 12.5 | 14.7 | 9.3 | 8.5 | top |  |
| 22 | Ironback Signet (284041) | 13.9 |  |  |  | 13.9 | 12.5 | 14.7 | 9.3 | 8.5 | top |  |
| 24 | Thrall's Resolve (12544) | 13.7 |  |  |  | 13.7 | 12.8 | 14.3 | 9.8 | 8.5 | top, guide |  |
| 25 | Innervating Band (18701) | 12.5 |  |  |  | 12.5 | 12.2 | 14.1 | 9.7 | 9.7 | top |  |
| 32 | Don Julio's Band (19325) | 11.8 |  |  |  | 11.8 | 13.7 | 11.8 | 9.1 | 8.1 | top, current |  |
| 35 | Cutthroat's Signet (272408) | 13.4 |  |  |  | 13.4 | 13.3 | 13.4 | 10.2 | 10.3 | top, current |  |
| 40 | Legionnaire's Band (19510) | 11.7 |  |  |  | 11.7 | 11.8 | 12.9 | 9.4 | 9.4 | top |  |
| 89 | The Postmaster's Seal (13392) | 4.6 |  |  | 0.8 | 5.5 | 5.3 | 6.3 | 4.2 | 3.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 126 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (63 of 109 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 20.1 |  |  |  | 20.1 | 16.1 | 17.9 | 11.6 | 10.7 | top, guide |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 12.7 |  |  | 12.7 | 12.7 | 12.7 | 12.7 | 12.7 | top, current |  |
| 3 | The Lion Horn of Stormwind (14557) | 12.4 |  |  |  | 12.4 | 9.8 | 11.1 | 7.1 | 6.6 | top, guide |  |
| 4 | Demon's Blood (10779) | 12.1 |  |  |  | 12.1 | 9.3 | 10.7 | 6.8 | 6.5 | top |  |
| 5 | Shen'dralar Relic (277559) | 10.5 |  |  |  | 10.5 | 9.9 | 11.6 | 7.2 | 6.8 | top |  |
| 6 | Relentless Raider's Seal (272060) | 9.8 |  |  |  | 9.8 | 9.3 | 11.1 | 6.9 | 6.5 | top |  |
| 7 | Defiler's Talisman (20072) | 9.2 |  |  |  | 9.2 | 9.1 | 10.9 | 6.9 | 6.2 | top, guide: unmodelled use |  |
| 8 | Frostwolf Insignia Rank 6 (17909) | 6.2 |  |  |  | 6.2 | 2.3 | 7.0 | 5.4 | 9.8 | top, guide: unmodelled use |  |
| 9 | Cannonball Runner (13382) | 1.1 | 8.2 |  |  | 9.2 | 9.3 | 8.6 | 8.9 | 8.9 | top, guide |  |
| 10 | Fingerbreaker Stamp (276743) | 9.3 |  |  |  | 9.3 | 7.4 | 8.3 | 5.3 | 5.0 | top |  |
| 11 | Defiler's Talisman (21115) | 7.7 |  |  |  | 7.7 | 7.6 | 9.2 | 5.8 | 5.2 | top, unvalued: unmodelled use |  |
| 12 | Darkspear Voodoo Seal (272061) | 7.7 |  |  |  | 7.7 | 7.5 | 9.1 | 5.7 | 5.2 | top |  |
| 13 | Darkmoon Card: Heroism (19287) | 0.0 | 9.1 |  |  | 9.1 | 9.1 | 9.1 | 9.1 | 9.1 | top |  |
| 14 | Guardian Talisman (1490) | 7.0 |  |  |  | 7.0 | 6.8 | 8.2 | 5.2 | 4.7 | top |  |
| 15 | Ultra-Flash Shadow Reflector (18639) | 7.8 |  |  |  | 7.8 | 5.8 | 6.8 | 4.2 | 4.3 | top, unvalued: unmodelled use |  |
| 16 | Parachute-Priest Pager (274761) | 7.8 |  |  |  | 7.8 | 5.8 | 6.8 | 4.2 | 4.3 | top |  |
| 17 | Sayaad Charm (284231) | 7.8 |  |  |  | 7.8 | 5.8 | 6.8 | 4.2 | 4.3 | top |  |
| 18 | Force of Will (11810) | 6.2 | 0.6 |  |  | 6.8 | 5.5 | 6.1 | 4.2 | 3.9 | top, guide |  |
| 19 | Adaptive Combat Assistant (272437) | 5.0 | 1.5 |  |  | 6.4 | 3.6 | 6.5 | 5.0 | 4.5 | top, current |  |
| 20 | Mushgog's Crown of Thorns (277558) | 5.8 |  |  |  | 5.8 | 4.4 | 5.1 | 3.2 | 3.2 | top |  |
| 21 | Scalding Flamehoof (280074) | 5.0 |  |  |  | 5.0 | 5.0 | 5.7 | 4.0 | 4.0 | top |  |
| 22 | Everlook Pathcarver (274759) | 1.4 | 3.9 |  |  | 5.3 | 5.7 | 5.5 | 4.7 | 4.9 | top |  |
| 23 | Smotts' Compass (4130) | 3.1 |  |  |  | 3.1 | 1.1 | 3.5 | 2.7 | 4.9 | top |  |
| 24 | Mark of Tyranny (13966) | 3.1 |  |  |  | 3.1 | 1.1 | 3.5 | 2.7 | 4.9 | top, guide |  |
| 25 | Frostwolf Insignia Rank 3 (17906) | 3.1 |  |  |  | 3.1 | 1.1 | 3.5 | 2.7 | 4.9 | top, unvalued: unmodelled use |  |
| 26 | Frostwolf Insignia Rank 4 (17907) | 3.1 |  |  |  | 3.1 | 1.1 | 3.5 | 2.7 | 4.9 | top, unvalued: unmodelled use |  |
| 27 | Frostwolf Insignia Rank 5 (17908) | 3.1 |  |  |  | 3.1 | 1.1 | 3.5 | 2.7 | 4.9 | top, unvalued: unmodelled use |  |
| 28 | Arena Grand Master (19024) | 3.1 |  |  |  | 3.1 | 1.1 | 3.5 | 2.7 | 4.9 | top, unvalued: unmodelled use |  |
| 29 | Mark of the Chosen (17774) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | top, guide |  |
| 30 | Infernal Lasso (219345) | 0.0 | 4.4 |  |  | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | top |  |
| 33 | Smoking Heart of the Mountain (11811) | 3.2 |  |  |  | 3.2 | 3.0 | 3.2 | 1.9 | 1.9 | guide |  |
| 34 | Hand of Justice (11815) | 0.7 | 2.2 |  |  | 2.9 | 3.0 | 2.9 | 3.0 | 3.0 | guide |  |
| 36 | Heart of Wyrmthalak (22321) | -0.1 | 1.9 |  |  | 1.9 | 2.7 | 2.4 | 2.2 | 1.9 | guide |  |
| 45 | Vigilance Charm (18370) | 1.2 |  |  |  | 1.2 | 1.4 | 1.1 | 1.3 | 1.4 | guide |  |
| 50 | Heart of Noxxion (17744) | 0.8 |  |  |  | 0.8 | 1.1 | 1.0 | 0.5 | 0.7 | unvalued: unmodelled use |  |
| 51 | Hyper-Radiant Flame Reflector (18638) | -0.1 |  |  |  | -0.1 | 1.0 | 0.7 | 0.4 | -0.1 | unvalued: unmodelled use |  |
| 56 | Darkmoon Card: Maelstrom (19289) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | 0.7 | 0.7 | guide |  |
| 57 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 65 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 66 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 100 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 104 | Bolt's Charged Eyeball (280032) | 0.0 | -0.2 |  |  | -0.2 | -0.2 | -0.2 | -0.2 | -0.2 | guide |  |

## mainhand (59 of 895 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Unyielding Maul (18531) | 40.6 |  |  |  | 40.6 | 35.5 | 40.5 | 26.4 | 23.3 | top, top two-hand, guide | yes |
| 2 | Manual Crowd Pummeler (9449) | 3.8 | 33.3 |  |  | 37.1 | 37.5 | 37.0 | 36.9 | 37.2 | top, top two-hand, guide |  |
| 3 | Tuskblade Halberd (280059) | 28.0 |  |  |  | 28.0 | 22.6 | 31.1 | 20.9 | 19.6 | top, top two-hand, guide |  |
| 4 | Nature's Cull (281588) | 27.1 |  |  |  | 27.1 | 26.4 | 30.6 | 20.1 | 18.1 | top, top two-hand |  |
| 5 | Headmaster's Charge (13937) | 23.1 | 1.1 |  |  | 24.1 | 23.8 | 28.4 | 18.2 | 16.6 | top, top two-hand |  |
| 6 | Ice Barbed Spear (19106) | 24.7 |  |  |  | 24.7 | 24.5 | 27.9 | 19.4 | 19.1 | top, top two-hand |  |
| 7 | Headspike (10799) | 26.5 |  |  |  | 26.5 | 24.5 | 27.8 | 18.4 | 17.1 | top, top two-hand |  |
| 8 | Fierce Mauler of the Champion (15266, suffix 990575) | 26.0 |  |  |  | 26.0 | 24.2 | 27.8 | 18.2 | 16.9 | top, top two-hand |  |
| 9 | Brutehammer of the Champion (15267, suffix 990575) | 26.0 |  |  |  | 26.0 | 24.2 | 27.8 | 18.2 | 16.9 | top, top two-hand |  |
| 10 | Ironbark Staff (20220) | 22.4 |  |  |  | 22.4 | 24.5 | 24.6 | 16.6 | 13.6 | top, top two-hand |  |
| 11 | Painbringer of the Champion (15265, suffix 990546) | 22.8 |  |  |  | 22.8 | 21.3 | 24.5 | 16.1 | 14.8 | top, top two-hand |  |
| 12 | Magus Long Staff of Stamina (15276, suffix 343) | 20.0 |  |  |  | 20.0 | 19.7 | 23.8 | 14.9 | 13.5 | top |  |
| 12 | Magus Long Staff of the Monkey (15276, suffix 632) | 19.4 |  |  |  | 19.4 | 18.9 | 22.1 | 14.8 | 14.5 | top |  |
| 13 | Solstice Staff of Stamina (15278, suffix 343) | 20.0 |  |  |  | 20.0 | 19.7 | 23.8 | 14.9 | 13.5 | top |  |
| 13 | Solstice Staff of the Beast (15278, suffix 990542) | 19.6 |  |  |  | 19.6 | 19.5 | 22.6 | 15.2 | 14.6 | top |  |
| 14 | Backbreaker of the Champion (15264, suffix 990516) | 22.0 |  |  |  | 22.0 | 20.5 | 23.6 | 15.4 | 14.3 | top |  |
| 15 | Whiteout Staff (19101) | 19.2 |  |  |  | 19.2 | 19.0 | 22.9 | 14.5 | 12.9 | top |  |
| 16 | Monstrous Glaive (18502) | 19.1 |  |  |  | 19.1 | 19.1 | 22.2 | 14.6 | 13.4 | top |  |
| 17 | Scarlet Bonebreaker (276403) | 18.9 |  |  |  | 18.9 | 18.9 | 22.1 | 14.5 | 13.3 | top |  |
| 18 | Impervious Giant (11921) | 19.4 |  |  |  | 19.4 | 21.4 | 20.4 | 14.3 | 12.4 | top, guide |  |
| 19 | Hand of the Zealous (276397) | 18.2 |  |  |  | 18.2 | 19.4 | 21.3 | 13.8 | 11.9 | top |  |
| 20 | The Unstoppable Force (19323) | 17.8 |  |  |  | 17.8 | 21.1 | 19.9 | 14.2 | 12.3 | top, current: unmodelled chance on hit |  |
| 21 | Diviner Long Staff of Stamina (15274, suffix 340) | 17.7 |  |  |  | 17.7 | 17.4 | 21.0 | 13.2 | 11.9 | top |  |
| 22 | Thaumaturgist Staff of Stamina (15275, suffix 340) | 17.7 |  |  |  | 17.7 | 17.4 | 21.0 | 13.2 | 11.9 | top |  |
| 24 | Thorium Poleaxe (250615) | 18.5 |  |  |  | 18.5 | 18.4 | 20.3 | 14.8 | 15.3 | top, top two-hand |  |
| 25 | Royal Mallet of the Champion (15263, suffix 990458) | 18.8 |  |  |  | 18.8 | 17.6 | 20.2 | 13.3 | 12.3 | top |  |
| 26 | Stoneraven (13059) | 17.9 |  |  |  | 17.9 | 17.9 | 20.2 | 14.2 | 13.9 | top |  |
| 28 | Hammer of Thundering Hooves (280018) | 17.2 |  |  |  | 17.2 | 19.2 | 19.4 | 13.9 | 12.6 | top |  |
| 35 | Bear Poking Stick (274419) | 17.3 |  |  |  | 17.3 | 17.2 | 18.9 | 13.9 | 14.4 | top |  |
| 36 | Spire of the Stoneshaper (12532) | 15.4 |  |  |  | 15.4 | 15.2 | 18.3 | 11.6 | 10.3 | unvalued: unmodelled use |  |
| 39 | Flame Wrath (11809) | 14.3 | 0.3 |  |  | 14.6 | 14.7 | 16.9 | 11.3 | 10.5 | guide |  |
| 53 | Blade of the New Moon (18372) | 11.6 |  |  |  | 11.6 | 11.3 | 13.7 | 8.6 | 7.8 | top one-hand |  |
| 55 | Timeworn Mace (18376) | 11.8 |  |  |  | 11.8 | 11.6 | 13.2 | 8.9 | 8.0 | top one-hand |  |
| 56 | Scarlet Kris (5267) | 11.4 |  |  |  | 11.4 | 11.2 | 13.0 | 8.7 | 8.5 | top one-hand |  |
| 58 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 12.2 |  |  |  | 12.2 | 11.2 | 12.9 | 8.4 | 7.8 | top one-hand |  |
| 59 | Hurley's Tankard (18044) | 11.1 |  |  |  | 11.1 | 10.8 | 12.9 | 8.3 | 7.9 | top one-hand |  |
| 60 | Dire Nail of Stamina (10828, suffix 188) | 11.2 |  |  |  | 11.2 | 10.6 | 12.7 | 8.0 | 7.3 | top one-hand |  |
| 60 | Dire Nail of the Monkey (10828, suffix 604) | 10.7 |  |  |  | 10.7 | 10.0 | 11.8 | 7.8 | 7.5 | top one-hand |  |
| 61 | Darkspear Skirmisher's Bludgeon (272091) | 10.6 |  |  |  | 10.6 | 10.6 | 12.4 | 8.1 | 7.5 | top one-hand |  |
| 63 | Hammer of the Vesper (18683) | 10.2 |  |  |  | 10.2 | 10.2 | 11.8 | 7.9 | 7.3 | top one-hand |  |
| 64 | Willey's Back Scratcher (22404) | 10.2 |  |  |  | 10.2 | 10.2 | 11.8 | 7.8 | 7.2 | top one-hand |  |
| 67 | Dustwallow Dirk (279474) | 9.9 |  |  |  | 9.9 | 9.7 | 11.4 | 7.5 | 7.2 | top one-hand |  |
| 73 | Blesswind Hammer of the Defender (15229, suffix 990177) | 10.1 |  |  |  | 10.1 | 9.0 | 10.6 | 6.7 | 6.1 | top one-hand |  |
| 78 | Mindfang (20214) | 8.9 |  |  |  | 8.9 | 10.2 | 9.9 | 6.7 | 5.5 | top one-hand |  |
| 81 | Fist of Stone (17733) | 8.4 |  |  |  | 8.4 | 8.3 | 10.1 | 6.3 | 5.7 | unvalued: unmodelled chance on hit |  |
| 147 | Fist of the Damned (10804) | 3.1 |  |  |  | 3.1 | 2.5 | 2.8 | 1.8 | 1.6 | unvalued: unmodelled chance on hit |  |
| 152 | Enchanted Azsharite Felbane Staff (10698) | 2.2 |  |  |  | 2.2 | 2.8 | 2.1 | 2.4 | 2.5 | unvalued: unmodelled use |  |
| 158 | Hammer of the Titans (12796) | 1.8 |  |  |  | 1.8 | 2.2 | 1.7 | 1.9 | 2.0 | unvalued: unmodelled chance on hit |  |
| 162 | Fist of Stone (17943) | 2.0 |  |  |  | 2.0 | 1.8 | 1.9 | 1.4 | 1.1 | unvalued: unmodelled chance on hit |  |
| 181 | Enchanted Azsharite Felbane Dagger (10697) | 1.0 |  |  |  | 1.0 | 1.2 | 0.9 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 199 | Smoldering Claw (12243) | -0.1 |  |  |  | -0.1 | 0.6 | 0.3 | 0.2 | -0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 219 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 221 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 222 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 223 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 224 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 227 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (50 of 720 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of the Darkspear Prophecy (272087) | 13.1 |  |  |  | 13.1 | 12.9 | 15.6 | 9.8 | 8.8 | top |  |
| 2 | High Councillor's Scepter of Shadow Protection (15941, suffix 990319) | 12.8 |  |  |  | 12.8 | 11.6 | 13.8 | 8.7 | 8.1 | top |  |
| 2 | High Councillor's Scepter of Stamina (15941, suffix 333) | 12.3 |  |  |  | 12.3 | 12.2 | 14.6 | 9.2 | 8.3 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 12.6 |  |  |  | 12.6 | 12.2 | 14.3 | 9.6 | 9.3 | top |  |
| 3 | Master's Rod of Shadow Protection (15942, suffix 990319) | 12.8 |  |  |  | 12.8 | 11.6 | 13.8 | 8.7 | 8.1 | top |  |
| 3 | Master's Rod of Stamina (15942, suffix 333) | 12.3 |  |  |  | 12.3 | 12.2 | 14.6 | 9.2 | 8.3 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 12.6 |  |  |  | 12.6 | 12.2 | 14.3 | 9.6 | 9.3 | top |  |
| 4 | Eternal Rod of Shadow Protection (15989, suffix 990319) | 12.8 |  |  |  | 12.8 | 11.6 | 13.8 | 8.7 | 8.1 | top |  |
| 4 | Eternal Rod of Stamina (15989, suffix 333) | 12.3 |  |  |  | 12.3 | 12.2 | 14.6 | 9.2 | 8.3 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 12.6 |  |  |  | 12.6 | 12.2 | 14.3 | 9.6 | 9.3 | top |  |
| 5 | Elegant Scepter of Shadow Protection (15940, suffix 990414) | 11.6 |  |  |  | 11.6 | 10.5 | 12.6 | 7.8 | 7.3 | top |  |
| 5 | Elegant Scepter of Stamina (15940, suffix 287) | 11.6 |  |  |  | 11.6 | 11.3 | 13.7 | 8.6 | 7.8 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 11.4 |  |  |  | 11.4 | 11.2 | 13.0 | 8.7 | 8.5 | top |  |
| 6 | Bonecaster's Star of Shadow Protection (15986, suffix 990414) | 11.6 |  |  |  | 11.6 | 10.5 | 12.6 | 7.8 | 7.3 | top |  |
| 6 | Bonecaster's Star of Stamina (15986, suffix 287) | 11.6 |  |  |  | 11.6 | 11.3 | 13.7 | 8.6 | 7.8 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 11.4 |  |  |  | 11.4 | 11.2 | 13.0 | 8.7 | 8.5 | top |  |
| 7 | Astral Orb of Shadow Protection (15987, suffix 990414) | 11.6 |  |  |  | 11.6 | 10.5 | 12.6 | 7.8 | 7.3 | top |  |
| 7 | Astral Orb of Stamina (15987, suffix 287) | 11.6 |  |  |  | 11.6 | 11.3 | 13.7 | 8.6 | 7.8 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 11.4 |  |  |  | 11.4 | 11.2 | 13.0 | 8.7 | 8.5 | top |  |
| 8 | Resplendent Orb of Shadow Protection (15988, suffix 990414) | 11.6 |  |  |  | 11.6 | 10.5 | 12.6 | 7.8 | 7.3 | top |  |
| 8 | Resplendent Orb of Stamina (15988, suffix 287) | 11.6 |  |  |  | 11.6 | 11.3 | 13.7 | 8.6 | 7.8 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 11.4 |  |  |  | 11.4 | 11.2 | 13.0 | 8.7 | 8.5 | top |  |
| 9 | Tome of the Darkspear Prophecy (272088) | 10.8 |  |  |  | 10.8 | 10.6 | 12.8 | 8.1 | 7.2 | top |  |
| 10 | Mystical Orb of Stamina (15938, suffix 218) | 10.8 |  |  |  | 10.8 | 10.6 | 12.8 | 8.0 | 7.2 | top |  |
| 10 | Mystical Orb of the Monkey (15938, suffix 608) | 10.2 |  |  |  | 10.2 | 10.0 | 11.7 | 7.8 | 7.7 | top |  |
| 11 | Councillor's Scepter of Stamina (15939, suffix 218) | 10.8 |  |  |  | 10.8 | 10.6 | 12.8 | 8.0 | 7.2 | top |  |
| 11 | Councillor's Scepter of the Monkey (15939, suffix 608) | 10.2 |  |  |  | 10.2 | 10.0 | 11.7 | 7.8 | 7.7 | top |  |
| 12 | Opulent Scepter of Stamina (15984, suffix 218) | 10.8 |  |  |  | 10.8 | 10.6 | 12.8 | 8.0 | 7.2 | top |  |
| 12 | Opulent Scepter of the Monkey (15984, suffix 608) | 10.2 |  |  |  | 10.2 | 10.0 | 11.7 | 7.8 | 7.7 | top |  |
| 13 | Arachnidian Branch of Stamina (15985, suffix 218) | 10.8 |  |  |  | 10.8 | 10.6 | 12.8 | 8.0 | 7.2 | top |  |
| 13 | Arachnidian Branch of the Monkey (15985, suffix 608) | 10.2 |  |  |  | 10.2 | 10.0 | 11.7 | 7.8 | 7.7 | top |  |
| 14 | Brightly Glowing Stone (18523) | 10.8 |  |  |  | 10.8 | 10.6 | 12.8 | 8.0 | 7.2 | top |  |
| 15 | Abjurer's Crystal of Shadow Protection (9944, suffix 990075) | 10.4 |  |  |  | 10.4 | 9.4 | 11.3 | 7.0 | 6.7 | top |  |
| 15 | Abjurer's Crystal of Stamina (9944, suffix 217) | 10.0 |  |  |  | 10.0 | 9.8 | 11.9 | 7.5 | 6.8 | top |  |
| 15 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 10.2 |  |  |  | 10.2 | 10.0 | 11.7 | 7.8 | 7.7 | top |  |
| 16 | Duskwoven Branch of Shadow Protection (15936, suffix 990075) | 10.4 |  |  |  | 10.4 | 9.4 | 11.3 | 7.0 | 6.7 | top |  |
| 16 | Duskwoven Branch of Stamina (15936, suffix 217) | 10.0 |  |  |  | 10.0 | 9.8 | 11.9 | 7.5 | 6.8 | top |  |
| 16 | Duskwoven Branch of the Monkey (15936, suffix 608) | 10.2 |  |  |  | 10.2 | 10.0 | 11.7 | 7.8 | 7.7 | top |  |
| 17 | Faintly Glowing Orb (279912) | 10.0 |  |  |  | 10.0 | 9.8 | 11.8 | 7.5 | 6.8 | top |  |
| 18 | Tome of Knowledge (13385) | 10.1 |  |  |  | 10.1 | 10.1 | 11.3 | 8.1 | 7.9 | top |  |
| 19 | Gossamer Rod of the Monkey (7557, suffix 605) | 9.1 |  |  |  | 9.1 | 8.9 | 10.4 | 7.0 | 6.8 | top |  |
| 20 | Bloodwoven Rod of Shadow Protection (15982, suffix 990208) | 9.2 |  |  |  | 9.2 | 8.4 | 10.1 | 6.3 | 5.9 | top |  |
| 20 | Bloodwoven Rod of Stamina (15982, suffix 188) | 9.2 |  |  |  | 9.2 | 9.1 | 10.9 | 6.9 | 6.2 | top |  |
| 20 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 9.1 |  |  |  | 9.1 | 8.9 | 10.4 | 7.0 | 6.8 | top |  |
| 21 | Gaea's Scepter of Shadow Protection (15983, suffix 990208) | 9.2 |  |  |  | 9.2 | 8.4 | 10.1 | 6.3 | 5.9 | top |  |
| 21 | Gaea's Scepter of Stamina (15983, suffix 188) | 9.2 |  |  |  | 9.2 | 9.1 | 10.9 | 6.9 | 6.2 | top |  |
| 21 | Gaea's Scepter of the Monkey (15983, suffix 605) | 9.1 |  |  |  | 9.1 | 8.9 | 10.4 | 7.0 | 6.8 | top |  |
| 25 | Furbolg Medicine Pouch (16768) | 7.7 |  |  |  | 7.7 | 7.6 | 9.2 | 5.8 | 5.2 | unvalued: unmodelled use |  |
| 60 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 66 | Lapidis Tankard of Tidesippe (4696) | -5.5 |  |  |  | -5.5 | -5.3 | -5.8 | -4.5 | -5.0 | unvalued: unmodelled use |  |

## ranged (8 of 8 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.9 | top, current |  |
| 2 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

