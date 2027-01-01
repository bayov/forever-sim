# Shortlist: druid_bear_balanced

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `975a5e899a7eab88a981`, in 2m18s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 306.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 317.0 (below 440 Defense).

Weights per point (the six largest):

- current: Dodge 4.7104, Expertise 2.3275, Crit 2.0785, Hit 1.2780, Defense 1.2522, Stamina 0.8586
- below 8% hit: Dodge 4.3457, Hit 3.6808, Crit 1.6551, Expertise 1.5301, Defense 1.3253, Stamina 1.0091
- above 8% hit: Expertise 6.5938, Dodge 5.5211, Crit 2.6672, Defense 1.3774, Stamina 0.8911, ShadowResistance 0.3604
- below 440 Defense: Expertise 4.9638, Hit 2.7232, Crit 2.5050, Defense 0.9644, Stamina 0.6306, ShadowResistance 0.1921
- above 440 Defense: Dodge 5.6830, Expertise 4.8613, Hit 1.9638, Crit 1.5059, Defense 0.7822, Stamina 0.5445

## head (31 of 1231 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Faceguard (226801) | 70.2 |  |  | 2.0 | 72.2 | 77.9 | 73.7 | 50.6 | 46.0 | top, guide |  |
| 2 | Warbear Helm (252485) | 65.3 |  |  |  | 65.3 | 71.4 | 66.5 | 45.0 | 41.9 | top, guide |  |
| 3 | Bone Ring Helm (14539) | 61.1 |  |  |  | 61.1 | 66.5 | 62.8 | 42.8 | 37.5 | top, guide |  |
| 4 | Feralheart Cap (226792) | 53.9 |  |  | 2.0 | 56.0 | 59.2 | 57.2 | 39.5 | 37.1 | top |  |
| 5 | Shadowcraft Cap (16707) | 52.9 |  |  | 2.0 | 54.9 | 59.0 | 55.8 | 37.1 | 36.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Tattered Leather Hood (18698) | 52.0 |  |  |  | 52.0 | 58.8 | 52.1 | 37.2 | 33.6 | top, guide |  |
| 7 | Mask of the Unforgiven (13404) | 49.4 |  |  |  | 49.4 | 56.5 | 49.5 | 39.3 | 31.8 | top, current |  |
| 8 | Supreme Crown of the Champion (15439, suffix 990575) | 52.0 |  |  |  | 52.0 | 55.9 | 53.5 | 37.0 | 31.4 | top |  |
| 8 | Supreme Crown of the Monkey (15439, suffix 638) | 49.2 |  |  |  | 49.2 | 53.0 | 50.1 | 32.5 | 31.8 | top |  |
| 9 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 51.6 |  |  |  | 51.6 | 55.5 | 53.1 | 36.7 | 31.2 | top |  |
| 10 | Ghostshroud (11925) | 51.2 |  |  |  | 51.2 | 55.4 | 52.0 | 33.9 | 33.8 | top |  |
| 11 | Mighty Helmet of the Champion (10150, suffix 990575) | 51.4 |  |  |  | 51.4 | 55.2 | 52.9 | 36.5 | 31.1 | top |  |
| 12 | Grand Crown of the Champion (15193, suffix 990575) | 51.4 |  |  |  | 51.4 | 55.2 | 52.9 | 36.5 | 31.1 | top |  |
| 13 | Nightshade Helmet of the Champion (10226, suffix 990575) | 51.0 |  |  |  | 51.0 | 54.9 | 52.5 | 36.3 | 30.9 | top |  |
| 14 | Horns of Varrox (280076) | 50.0 |  |  |  | 50.0 | 54.4 | 50.6 | 34.6 | 31.2 | top |  |
| 15 | Shapeshifter's Helm (270117) | 50.4 |  |  |  | 50.4 | 53.6 | 52.0 | 33.9 | 32.5 | top |  |
| 16 | Peerless Headband of the Champion (15430, suffix 990543) | 49.8 |  |  |  | 49.8 | 53.5 | 51.2 | 35.4 | 30.1 | top |  |
| 17 | Felhide Cap (18325) | 49.1 |  |  |  | 49.1 | 53.4 | 50.2 | 31.6 | 32.9 | top |  |
| 18 | Eye of Rend (12587) | 48.3 |  |  |  | 48.3 | 51.9 | 49.3 | 36.3 | 30.1 | top |  |
| 19 | Defias Enforcer's Mask (287019) | 45.6 |  |  |  | 45.6 | 48.2 | 50.5 | 35.5 | 31.1 | top, guide: set not in the sim |  |
| 20 | Wanderer's Hat of the Champion (10111, suffix 990546) | 46.5 |  |  |  | 46.5 | 50.0 | 47.9 | 33.0 | 28.1 | top |  |
| 21 | Praetorian Coif of the Champion (15185, suffix 990546) | 46.5 |  |  |  | 46.5 | 50.0 | 47.9 | 33.0 | 28.1 | top |  |
| 22 | Feralheart Headdress (226786) | 45.5 |  |  | 2.0 | 47.5 | 49.8 | 48.9 | 34.4 | 28.9 | top |  |
| 24 | Feralheart Cowl (226773) | 44.6 |  |  | 2.0 | 46.6 | 48.8 | 48.0 | 33.7 | 28.3 | top |  |
| 43 | Wildheart Cowl (16720) | 37.1 |  |  | 2.0 | 39.1 | 41.0 | 39.7 | 27.5 | 23.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Dreadmist Mask (16698) | 26.9 |  |  | 2.0 | 28.9 | 31.4 | 29.6 | 20.8 | 18.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Devout Crown (16693) | 25.2 |  |  | 2.0 | 27.2 | 29.3 | 27.8 | 19.6 | 16.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Crown (16686) | 22.6 |  |  | 2.0 | 24.6 | 26.3 | 25.1 | 17.6 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | The Postmaster's Band (13390) | 22.4 |  |  | 0.5 | 22.9 | 24.6 | 23.4 | 16.0 | 13.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 106 | Twilight Cultist Cowl (20408) | 12.4 |  |  |  | 12.4 | 12.6 | 12.6 | 8.3 | 7.0 | unvalued: set not in the sim |  |
| 113 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (28 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 16.5 |  |  |  | 16.5 | 21.5 | 16.1 | 14.7 | 11.9 | top, guide |  |
| 2 | Medallion of Grand Marshal Morris (13091) | 18.6 |  |  |  | 18.6 | 20.3 | 20.0 | 14.1 | 11.7 | top, guide |  |
| 3 | Amulet of the Darkmoon (19491) | 16.5 |  |  |  | 16.5 | 18.8 | 16.7 | 10.5 | 13.4 | top, current |  |
| 4 | Mark of Captivity (287024) | 16.5 |  |  |  | 16.5 | 18.6 | 17.4 | 12.6 | 10.7 | top |  |
| 5 | Artifact Seeker's Pendant (277202) | 15.8 |  |  |  | 15.8 | 18.4 | 16.2 | 11.1 | 11.6 | top |  |
| 6 | Prismatic Pendant of the Champion (12048, suffix 990417) | 14.8 |  |  |  | 14.8 | 16.9 | 15.5 | 11.2 | 9.7 | top |  |
| 6 | Prismatic Pendant of the Defender (12048, suffix 990423) | 15.3 |  |  |  | 15.3 | 17.4 | 16.2 | 11.4 | 9.7 | top |  |
| 7 | Everstaring Abomination Eye (284097) | 12.4 |  |  |  | 12.4 | 16.8 | 11.8 | 10.9 | 9.1 | top |  |
| 8 | Talisman of Evasion (13177) | 15.1 |  |  |  | 15.1 | 15.4 | 16.6 | 7.1 | 13.2 | top, guide |  |
| 9 | Verek's Collar (11755) | 15.2 |  |  |  | 15.2 | 16.1 | 16.4 | 8.0 | 12.6 | top |  |
| 10 | Vermilion Necklace of the Defender (12027, suffix 990424) | 14.4 |  |  |  | 14.4 | 16.4 | 15.3 | 10.8 | 9.1 | top |  |
| 11 | Granite Necklace of the Defender (12036, suffix 990424) | 14.4 |  |  |  | 14.4 | 16.4 | 15.3 | 10.8 | 9.1 | top |  |
| 12 | Jungle Necklace of the Defender (12046, suffix 990424) | 14.4 |  |  |  | 14.4 | 16.4 | 15.3 | 10.8 | 9.1 | top |  |
| 13 | Abyssal War Beads (20695) | 13.9 |  |  |  | 13.9 | 16.3 | 14.2 | 10.5 | 9.2 | top |  |
| 14 | Stormpike Soldier's Pendant (19097) | 13.8 |  |  |  | 13.8 | 16.1 | 14.2 | 10.4 | 9.1 | top |  |
| 15 | Sentinel's Medallion (19538) | 13.9 |  |  |  | 13.9 | 16.0 | 14.3 | 8.8 | 10.8 | top |  |
| 16 | Anastari Heirloom (18728) | 13.2 |  |  |  | 13.2 | 15.6 | 13.9 | 9.4 | 8.4 | top |  |
| 17 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 13.6 |  |  |  | 13.6 | 15.4 | 14.4 | 10.2 | 8.6 | top |  |
| 18 | Obsidian Pendant of the Defender (12035, suffix 990244) | 13.6 |  |  |  | 13.6 | 15.4 | 14.4 | 10.2 | 8.6 | top |  |
| 19 | Swamp Pendant of the Defender (12045, suffix 990244) | 13.6 |  |  |  | 13.6 | 15.4 | 14.4 | 10.2 | 8.6 | top |  |
| 20 | Evil Eye Pendant (18381) | 14.2 |  |  |  | 14.2 | 15.2 | 15.1 | 9.2 | 10.9 | top, guide |  |
| 21 | Necklace of the Dawn (13811) | 12.9 |  |  |  | 12.9 | 15.2 | 13.3 | 9.4 | 8.2 | top |  |
| 22 | Seal of the Expedition (271917) | 12.9 |  |  |  | 12.9 | 15.2 | 13.3 | 9.4 | 8.2 | top |  |
| 23 | Selenium Chain of the Defender (12025, suffix 990245) | 12.8 |  |  |  | 12.8 | 14.4 | 13.6 | 9.6 | 8.1 | top |  |
| 24 | Marble Necklace of the Defender (12034, suffix 990245) | 12.8 |  |  |  | 12.8 | 14.4 | 13.6 | 9.6 | 8.1 | top |  |
| 30 | Sentinel's Medallion (19539) | 11.2 |  |  |  | 11.2 | 12.8 | 11.4 | 7.0 | 8.7 | top |  |
| 32 | Beads of Ogre Might (22150) | 8.6 |  |  |  | 8.6 | 12.2 | 7.5 | 8.3 | 7.0 | guide |  |
| 47 | Lei of Lilies (1315) | 8.6 |  |  |  | 8.6 | 10.1 | 8.9 | 6.3 | 5.5 | unvalued: unmodelled use |  |

## shoulder (35 of 1091 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Highlander's Leather Shoulders (20059) | 57.9 |  |  | 2.9 | 60.8 | 64.3 | 61.2 | 41.1 | 39.5 | top, current |  |
| 2 | Highlander's Lizardhide Shoulders (20060) | 55.8 |  |  | 2.9 | 58.6 | 62.0 | 59.0 | 40.2 | 37.4 | top |  |
| 3 | Feralheart Pauldrons (226798) | 55.5 |  |  | 2.0 | 57.5 | 61.3 | 58.8 | 40.4 | 36.4 | top, guide |  |
| 4 | Theramore Pauldrons (271955) | 51.3 |  |  |  | 51.3 | 54.0 | 52.6 | 34.0 | 34.1 | top |  |
| 5 | Golden Mantle of the Dawn (19058) | 48.0 |  |  |  | 48.0 | 51.9 | 48.8 | 32.8 | 30.6 | top |  |
| 6 | Atal'ai Spaulders of Stamina (10783, suffix 337) | 43.9 |  |  |  | 43.9 | 47.0 | 44.6 | 30.1 | 25.5 | top, guide |  |
| 6 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 42.5 |  |  |  | 42.5 | 45.1 | 43.1 | 27.9 | 26.4 | top |  |
| 7 | Feralheart Epaulets (226790) | 42.0 |  |  | 2.0 | 44.0 | 46.3 | 44.9 | 30.9 | 28.6 | top |  |
| 8 | Shadowcraft Spaulders (16708) | 41.0 |  |  | 2.0 | 43.0 | 45.9 | 43.4 | 28.6 | 29.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 42.6 |  |  |  | 42.6 | 45.5 | 43.7 | 30.1 | 25.6 | top |  |
| 10 | Supreme Shoulders of the Champion (15441, suffix 990458) | 42.6 |  |  |  | 42.6 | 45.5 | 43.7 | 30.1 | 25.6 | top |  |
| 11 | Wyrmtongue Shoulders (13358) | 42.9 |  |  |  | 42.9 | 45.5 | 43.5 | 27.4 | 28.4 | top |  |
| 12 | Mighty Spaulders of the Champion (10153, suffix 990374) | 42.3 |  |  |  | 42.3 | 45.2 | 43.4 | 29.9 | 25.4 | top |  |
| 12 | Mighty Spaulders of the Monkey (10153, suffix 622) | 40.2 |  |  |  | 40.2 | 43.0 | 40.9 | 26.6 | 25.5 | top |  |
| 13 | Theramore Shoulders (271954) | 42.1 |  |  |  | 42.1 | 44.7 | 43.0 | 28.9 | 24.6 | top |  |
| 14 | Nightshade Spaulders of the Champion (10228, suffix 990374) | 41.5 |  |  |  | 41.5 | 44.4 | 42.6 | 29.3 | 24.9 | top |  |
| 15 | Stormshroud Shoulders (15058) | 42.0 |  |  | 0.1 | 42.1 | 43.5 | 44.2 | 26.8 | 27.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 16 | Feralheart Spaulders (226778) | 37.6 |  |  | 2.0 | 39.6 | 44.0 | 39.2 | 29.6 | 25.1 | top |  |
| 17 | Death's Clutch (14503) | 40.0 |  |  |  | 40.0 | 43.6 | 39.8 | 27.9 | 25.9 | top |  |
| 18 | Grand Shoulders of the Champion (15693, suffix 990438) | 40.5 |  |  |  | 40.5 | 43.2 | 41.5 | 28.6 | 24.3 | top |  |
| 19 | Icy Tomb Spaulders (18699) | 40.1 |  |  |  | 40.1 | 43.1 | 40.9 | 26.1 | 25.7 | top |  |
| 20 | Peerless Shoulders of the Champion (15432, suffix 990438) | 40.2 |  |  |  | 40.2 | 43.0 | 41.4 | 28.4 | 24.2 | top |  |
| 21 | Truestrike Shoulders (12927) | 37.2 |  |  |  | 37.2 | 42.8 | 36.1 | 28.6 | 23.9 | top, guide |  |
| 22 | Flamescarred Shoulders (18374) | 39.8 |  |  |  | 39.8 | 42.3 | 40.4 | 26.4 | 25.6 | top |  |
| 23 | Highlander's Epaulets (20061) | 36.4 |  |  | 2.9 | 39.2 | 42.0 | 39.8 | 27.7 | 23.9 | top |  |
| 24 | Spaulders of the Unseen (13116) | 39.4 |  |  |  | 39.4 | 41.5 | 39.9 | 25.0 | 26.1 | top |  |
| 25 | Wanderer's Shoulders of the Champion (10113, suffix 990439) | 38.9 |  |  |  | 38.9 | 41.5 | 40.0 | 27.4 | 23.3 | top |  |
| 26 | Feralheart Mantle (226785) | 37.2 |  |  | 2.0 | 39.2 | 41.3 | 39.9 | 27.4 | 23.6 | top |  |
| 29 | Dark Warder's Pauldrons (22241) | 37.4 |  |  |  | 37.4 | 39.5 | 37.8 | 24.4 | 24.7 | top |  |
| 33 | Defias Enforcer's Shoulderpads (276741) | 36.4 |  |  |  | 36.4 | 38.5 | 37.1 | 26.0 | 22.1 | unvalued: set not in the sim |  |
| 39 | Wildheart Spaulders (16718) | 32.9 |  |  | 2.0 | 34.9 | 36.5 | 35.4 | 24.4 | 21.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Dreadmist Mantle (16701) | 24.6 |  |  | 2.0 | 26.7 | 28.9 | 27.3 | 19.2 | 16.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Mantle (16689) | 17.8 |  |  | 2.0 | 19.8 | 20.9 | 20.1 | 14.2 | 12.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Mantle (16695) | 16.1 |  |  | 2.0 | 18.1 | 18.9 | 18.4 | 12.9 | 11.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Twilight Cultist Mantle (20406) | 11.4 |  |  |  | 11.4 | 11.6 | 11.6 | 7.7 | 6.4 | unvalued: set not in the sim |  |

## back (22 of 1457 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Redoubt Cloak (18495) | 30.6 |  |  |  | 30.6 | 33.4 | 32.0 | 22.1 | 18.6 | top, guide |  |
| 2 | Stalwart Cloak (272415) | 26.8 |  |  |  | 26.8 | 31.3 | 26.2 | 20.2 | 16.8 | top, guide |  |
| 3 | Bloodmoon Cloak (12967) | 27.4 |  |  |  | 27.4 | 30.3 | 28.4 | 19.7 | 16.8 | top |  |
| 4 | Stoneskin Gargoyle Cape (13397) | 27.1 |  |  |  | 27.1 | 29.6 | 27.4 | 18.4 | 17.5 | top, guide |  |
| 5 | Shifting Cloak (18511) | 27.1 |  |  |  | 27.1 | 28.7 | 28.4 | 14.1 | 21.5 | top |  |
| 6 | The Emperor's New Cape (11930) | 25.1 |  |  |  | 25.1 | 27.9 | 25.7 | 17.1 | 16.4 | top |  |
| 7 | Pale Moon Cloak (18734) | 23.9 |  |  |  | 23.9 | 27.5 | 24.1 | 17.1 | 15.8 | top |  |
| 8 | Predator's Shroud (287044) | 24.3 |  |  |  | 24.3 | 26.9 | 24.8 | 16.5 | 16.2 | top |  |
| 9 | Chromatic Cloak (18509) | 24.1 |  |  |  | 24.1 | 26.6 | 25.4 | 17.1 | 15.7 | top |  |
| 10 | Cloak of the Tidemistress (276737) | 22.4 |  |  |  | 22.4 | 25.6 | 22.3 | 16.4 | 13.8 | top |  |
| 11 | Phantasmal Cloak (18689) | 23.3 |  |  |  | 23.3 | 25.1 | 23.4 | 16.4 | 14.1 | top |  |
| 12 | Graverot Cape (11677) | 22.8 |  |  |  | 22.8 | 25.1 | 23.3 | 15.9 | 13.6 | top |  |
| 13 | Cloak of the Honor Guard (20073) | 22.9 |  |  |  | 22.9 | 25.0 | 23.1 | 16.1 | 15.2 | top |  |
| 14 | Cloak of Warding (18413) | 24.3 |  |  |  | 24.3 | 24.6 | 24.7 | 16.2 | 13.3 | top, guide |  |
| 15 | Armswake Cloak (13203) | 22.2 |  |  |  | 22.2 | 24.6 | 22.6 | 15.9 | 13.8 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 22.4 |  |  |  | 22.4 | 24.4 | 22.8 | 14.2 | 15.7 | top |  |
| 17 | Master's Cloak of the Defender (10249, suffix 990424) | 22.1 |  |  |  | 22.1 | 24.2 | 23.1 | 15.9 | 13.4 | top |  |
| 18 | Adventurer's Cape of the Defender (10258, suffix 990424) | 22.1 |  |  |  | 22.1 | 24.2 | 23.1 | 15.9 | 13.4 | top |  |
| 19 | Masterwork Cape of the Defender (10267, suffix 990424) | 22.1 |  |  |  | 22.1 | 24.2 | 23.1 | 15.9 | 13.4 | top |  |
| 20 | Supreme Cape of the Defender (15437, suffix 990424) | 22.1 |  |  |  | 22.1 | 24.2 | 23.1 | 15.9 | 13.4 | top |  |
| 22 | Horseman's Unyielding Shroud (284100) | 21.2 |  |  |  | 21.2 | 23.4 | 21.6 | 15.3 | 13.4 | top |  |
| 32 | Howler's Furs (272414) | 18.7 |  |  |  | 18.7 | 22.6 | 17.9 | 15.2 | 12.9 | top, current |  |

## chest (35 of 1819 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Armor (226804) | 80.6 |  |  | 2.0 | 82.7 | 88.2 | 84.2 | 57.4 | 51.8 | top, guide |  |
| 2 | Breastplate of Bloodthirst (12757) | 68.2 |  |  |  | 68.2 | 75.3 | 68.1 | 47.0 | 46.3 | top |  |
| 3 | Songbird Blouse (13378) | 65.4 |  |  |  | 65.4 | 70.1 | 67.2 | 45.5 | 41.0 | top, guide |  |
| 4 | Feralheart Tunic (226795) | 60.4 |  |  | 2.0 | 62.4 | 65.7 | 63.7 | 43.8 | 40.5 | top |  |
| 5 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 59.5 |  |  |  | 59.5 | 63.6 | 61.1 | 42.0 | 35.8 | top |  |
| 6 | Supreme Breastplate of the Champion (15442, suffix 990595) | 59.5 |  |  |  | 59.5 | 63.6 | 61.1 | 42.0 | 35.8 | top |  |
| 7 | Shadowcraft Tunic (16721) | 56.2 |  |  | 2.0 | 58.3 | 63.5 | 58.3 | 39.8 | 39.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Feralheart Embrace (226783) | 58.0 |  |  | 2.0 | 60.0 | 62.6 | 60.7 | 41.0 | 35.0 | top |  |
| 9 | Mighty Tunic of the Champion (10151, suffix 990575) | 58.1 |  |  |  | 58.1 | 62.0 | 59.7 | 41.0 | 34.9 | top |  |
| 9 | Mighty Tunic of the Monkey (10151, suffix 638) | 55.4 |  |  |  | 55.4 | 59.2 | 56.3 | 36.5 | 35.2 | top |  |
| 10 | Nightshade Tunic of the Champion (10220, suffix 990575) | 57.5 |  |  |  | 57.5 | 61.5 | 59.1 | 40.6 | 34.5 | top |  |
| 11 | Spiderchitin Wrap (280016) | 57.4 |  | -0.6 |  | 56.9 | 61.1 | 57.8 | 39.8 | 34.1 | top |  |
| 12 | Grand Breastplate of the Champion (15195, suffix 990575) | 57.1 |  |  |  | 57.1 | 61.0 | 58.7 | 40.4 | 34.4 | top |  |
| 13 | Peerless Armor of the Champion (15433, suffix 990575) | 56.8 |  |  |  | 56.8 | 60.6 | 58.3 | 40.1 | 34.1 | top |  |
| 14 | Wanderer's Armor of the Champion (10105, suffix 990543) | 55.5 |  |  |  | 55.5 | 59.2 | 57.0 | 39.2 | 33.4 | top |  |
| 15 | Hyena Hide Jerkin (18478) | 55.8 |  |  |  | 55.8 | 59.0 | 57.4 | 37.6 | 35.0 | top |  |
| 16 | Feralheart Vest (226776) | 52.2 |  |  | 2.0 | 54.2 | 57.5 | 55.9 | 37.0 | 32.4 | top |  |
| 17 | Dawn Armor (252483) | 53.5 |  |  |  | 53.5 | 57.2 | 53.6 | 35.9 | 37.5 | top, current |  |
| 18 | Ghansurok Hide Tunic (275708) | 53.6 |  |  |  | 53.6 | 56.9 | 54.5 | 34.7 | 35.0 | top |  |
| 19 | Swashbuckler's Breastplate of Stamina (10182, suffix 343) | 52.0 |  |  |  | 52.0 | 56.2 | 53.1 | 36.1 | 30.8 | top |  |
| 19 | Swashbuckler's Breastplate of the Champion (10182, suffix 990546) | 52.5 |  |  |  | 52.5 | 56.0 | 53.9 | 37.0 | 31.4 | top |  |
| 20 | Mixologist's Tunic (12793) | 52.2 |  |  |  | 52.2 | 55.9 | 53.0 | 35.8 | 33.0 | top |  |
| 21 | Praetorian Padded Armor of the Champion (15179, suffix 990546) | 52.1 |  |  |  | 52.1 | 55.6 | 53.5 | 36.8 | 31.2 | top |  |
| 22 | Hakkari Breastplate (10781) | 51.5 |  |  |  | 51.5 | 55.0 | 53.2 | 35.9 | 31.1 | top |  |
| 28 | Defias Enforcer's Chest (287020) | 49.7 |  |  |  | 49.7 | 52.6 | 50.2 | 32.6 | 32.8 | top, unvalued: set not in the sim |  |
| 29 | Tombstone Breastplate (13944) | 50.2 |  |  |  | 50.2 | 51.6 | 52.0 | 36.8 | 30.2 | top |  |
| 31 | Cadaverous Armor (14637) | 48.1 |  |  | 1.3 | 49.4 | 51.4 | 50.0 | 33.4 | 31.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 36 | Wildheart Vest (16706) | 46.0 |  |  | 2.0 | 48.0 | 50.3 | 48.8 | 33.4 | 28.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Timbermaw Tunic (252484) | 49.1 |  |  |  | 49.1 | 50.1 | 49.6 | 33.6 | 32.5 | top, guide |  |
| 61 | Stormshroud Armor (15056) | 41.1 |  |  | 0.1 | 41.2 | 40.4 | 43.6 | 26.6 | 26.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 72 | Dreadmist Robe (16700) | 35.3 |  |  | 2.0 | 37.3 | 40.6 | 38.5 | 26.3 | 23.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Robe (16690) | 28.8 |  |  | 2.0 | 30.8 | 32.9 | 31.4 | 21.9 | 18.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | The Postmaster's Tunic (13388) | 28.4 |  |  | 0.5 | 28.9 | 31.0 | 29.4 | 20.1 | 17.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 118 | Magister's Robes (16688) | 25.3 |  |  | 2.0 | 27.4 | 28.9 | 27.8 | 19.4 | 16.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Twilight Cultist Robe (20407) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | 10.2 | 8.6 | unvalued: set not in the sim |  |

## wrist (32 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Wristguards (226796) | 35.8 |  |  | 2.0 | 37.8 | 40.9 | 38.8 | 27.1 | 24.6 | top, guide |  |
| 2 | Magistrate's Cuffs (18726) | 36.1 |  |  |  | 36.1 | 39.0 | 37.6 | 25.8 | 21.8 | top |  |
| 3 | Blackmist Armguards (12966) | 30.6 |  |  |  | 30.6 | 35.9 | 30.2 | 22.9 | 20.1 | top, current |  |
| 4 | Malefic Bracers (18700) | 32.6 |  |  |  | 32.6 | 35.5 | 33.5 | 22.4 | 20.4 | top, guide |  |
| 5 | Forest Stalker's Bracers (19587) | 31.9 |  |  |  | 31.9 | 34.0 | 32.2 | 20.6 | 22.0 | top |  |
| 6 | Yeti Hide Bracers (19113) | 30.9 |  |  |  | 30.9 | 33.5 | 31.4 | 21.1 | 19.9 | top |  |
| 7 | Darkwater Bracers of Stamina (10800, suffix 287) | 28.4 |  |  |  | 28.4 | 31.4 | 29.1 | 19.5 | 17.4 | top |  |
| 7 | Darkwater Bracers of the Monkey (10800, suffix 610) | 27.3 |  |  |  | 27.3 | 29.9 | 27.9 | 17.8 | 17.9 | top |  |
| 8 | Feralheart Bands (226788) | 27.3 |  |  | 2.0 | 29.4 | 31.2 | 29.6 | 20.5 | 19.7 | top |  |
| 9 | Wristguards of Renown (22204) | 27.8 |  |  |  | 27.8 | 29.9 | 28.1 | 18.6 | 18.3 | top |  |
| 10 | Forest Stalker's Bracers (19589) | 27.9 |  |  |  | 27.9 | 29.9 | 28.2 | 18.1 | 19.3 | top |  |
| 11 | Bracers of the Eclipse (18375) | 27.6 |  |  |  | 27.6 | 29.6 | 27.9 | 18.6 | 18.2 | top |  |
| 12 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 27.3 |  |  |  | 27.3 | 29.4 | 28.1 | 19.4 | 16.6 | top |  |
| 12 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 25.6 |  |  |  | 25.6 | 27.6 | 26.1 | 16.9 | 16.6 | top |  |
| 13 | Cinderhide Armsplints of Stamina (11764, suffix 287) | 26.6 |  |  |  | 26.6 | 29.3 | 27.4 | 18.5 | 16.1 | top |  |
| 13 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 25.9 |  |  |  | 25.9 | 28.1 | 26.6 | 17.0 | 16.9 | top |  |
| 14 | Arena Bracers (18710) | 26.8 |  |  |  | 26.8 | 29.2 | 27.4 | 18.2 | 16.9 | top |  |
| 15 | Mighty Armsplints of the Champion (10147, suffix 990421) | 27.1 |  |  |  | 27.1 | 29.2 | 27.9 | 19.3 | 16.4 | top |  |
| 16 | Supreme Bracers of the Champion (15436, suffix 990421) | 27.1 |  |  |  | 27.1 | 29.2 | 27.9 | 19.3 | 16.4 | top |  |
| 17 | Shadowcraft Bracers (16710) | 25.4 |  |  | 2.0 | 27.4 | 29.1 | 27.9 | 18.2 | 19.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Tattered Explorer's Cuffs (287039) | 26.6 |  |  |  | 26.6 | 28.9 | 27.1 | 18.8 | 16.2 | top |  |
| 19 | Nightshade Armguards of Stamina (10223, suffix 287) | 25.9 |  |  |  | 25.9 | 28.3 | 26.6 | 18.1 | 15.5 | top |  |
| 19 | Nightshade Armguards of the Champion (10223, suffix 990240) | 26.1 |  |  |  | 26.1 | 28.0 | 26.8 | 18.6 | 15.8 | top |  |
| 19 | Nightshade Armguards of the Monkey (10223, suffix 610) | 24.9 |  |  |  | 24.9 | 26.8 | 25.4 | 16.4 | 16.0 | top |  |
| 20 | Grand Armguards of the Champion (15188, suffix 990240) | 25.9 |  |  |  | 25.9 | 27.8 | 26.6 | 18.4 | 15.7 | top |  |
| 26 | Feralheart Wraps (226775) | 22.5 |  |  | 2.0 | 24.5 | 25.9 | 24.9 | 17.4 | 15.2 | set partner |  |
| 27 | Feralheart Bindings (226782) | 22.5 |  |  | 2.0 | 24.5 | 25.9 | 24.9 | 17.4 | 15.2 | set partner |  |
| 32 | Deepfury Bracers (13120) | 22.9 |  |  |  | 22.9 | 24.2 | 23.1 | 14.5 | 15.7 | top |  |
| 55 | Dreadmist Bracers (16703) | 15.5 |  |  | 2.0 | 17.5 | 19.1 | 17.9 | 12.9 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Wildheart Bracers (16714) | 14.6 |  |  | 2.0 | 16.6 | 16.8 | 16.7 | 11.9 | 10.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Devout Bracers (16697) | 12.9 |  |  | 2.0 | 14.9 | 16.1 | 15.2 | 11.1 | 9.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Magister's Bindings (16683) | 12.4 |  |  | 2.0 | 14.4 | 15.5 | 14.9 | 10.4 | 9.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1148 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Grips (226802) | 51.4 |  |  | 2.0 | 53.5 | 56.5 | 55.7 | 34.8 | 37.1 | top, guide |  |
| 2 | Theramore Gloves (271948) | 48.0 |  |  |  | 48.0 | 51.6 | 48.7 | 31.2 | 32.8 | top, current |  |
| 3 | Plaguebat Fur Gloves (18744) | 45.5 |  |  |  | 45.5 | 49.5 | 46.9 | 30.3 | 29.6 | top |  |
| 4 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 44.5 |  |  |  | 44.5 | 47.4 | 45.1 | 29.1 | 27.7 | top, guide |  |
| 5 | Quickdraw Gloves (18377) | 44.9 |  |  |  | 44.9 | 47.3 | 46.6 | 29.4 | 29.5 | top |  |
| 6 | Hivethrasher's Claws (275613) | 40.5 |  |  |  | 40.5 | 44.1 | 41.4 | 27.7 | 25.1 | top |  |
| 7 | Theramore Gloves (271949) | 41.0 |  |  |  | 41.0 | 44.0 | 41.5 | 26.6 | 27.9 | top |  |
| 8 | Adventurer's Gloves of the Champion (10260, suffix 990458) | 38.6 |  |  |  | 38.6 | 41.5 | 39.7 | 27.4 | 23.4 | top |  |
| 9 | Supreme Gloves of the Champion (15438, suffix 990458) | 38.6 |  |  |  | 38.6 | 41.5 | 39.7 | 27.4 | 23.4 | top |  |
| 10 | Mighty Gauntlets of the Champion (10149, suffix 990374) | 38.0 |  |  |  | 38.0 | 40.8 | 39.0 | 26.9 | 22.9 | top |  |
| 10 | Mighty Gauntlets of the Monkey (10149, suffix 622) | 35.9 |  |  |  | 35.9 | 38.6 | 36.5 | 23.7 | 23.1 | top |  |
| 11 | Grand Gauntlets of the Champion (15192, suffix 990374) | 37.8 |  |  |  | 37.8 | 40.6 | 38.8 | 26.8 | 22.9 | top |  |
| 12 | Bileblister Claws (275610) | 37.0 |  |  |  | 37.0 | 40.1 | 37.8 | 25.9 | 21.9 | top |  |
| 13 | Feralheart Fists (226793) | 35.5 |  |  | 2.0 | 37.5 | 39.9 | 38.0 | 25.8 | 25.1 | top |  |
| 14 | Panic Hands (260211) | 37.0 |  |  |  | 37.0 | 39.8 | 37.5 | 24.9 | 24.4 | top |  |
| 15 | Shadowcraft Gloves (16712) | 35.4 |  |  | 2.0 | 37.4 | 39.7 | 37.8 | 25.4 | 25.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Nightshade Gloves of the Champion (10225, suffix 990438) | 36.7 |  |  |  | 36.7 | 39.4 | 37.8 | 26.1 | 22.2 | top |  |
| 16 | Nightshade Gloves of the Monkey (10225, suffix 620) | 34.6 |  |  |  | 34.6 | 37.2 | 35.2 | 22.8 | 22.3 | top |  |
| 17 | Peerless Gloves of the Champion (15429, suffix 990438) | 36.5 |  |  |  | 36.5 | 39.2 | 37.5 | 25.9 | 22.1 | top |  |
| 17 | Peerless Gloves of the Monkey (15429, suffix 620) | 34.4 |  |  |  | 34.4 | 37.0 | 35.0 | 22.7 | 22.2 | top |  |
| 18 | Timbermaw Brawlers (19049) | 36.2 |  |  |  | 36.2 | 38.5 | 36.5 | 24.4 | 24.2 | top |  |
| 19 | Stonebark Gauntlets (18344) | 35.2 |  |  |  | 35.2 | 37.8 | 35.9 | 23.3 | 22.8 | top |  |
| 20 | Wanderer's Gloves of the Champion (10110, suffix 990439) | 34.8 |  |  |  | 34.8 | 37.2 | 35.8 | 24.6 | 21.0 | top |  |
| 21 | Gordok's Gloves (18368) | 34.9 |  |  |  | 34.9 | 36.5 | 36.0 | 24.2 | 21.9 | top |  |
| 22 | Gargoyle Slashers (13957) | 34.6 |  |  |  | 34.6 | 36.4 | 35.7 | 25.2 | 21.1 | top |  |
| 23 | Cadaverous Gloves (14640) | 32.9 |  |  | 1.3 | 34.1 | 36.0 | 34.2 | 24.4 | 21.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 28 | Feralheart Hands (226777) | 30.8 |  |  | 2.0 | 32.8 | 34.7 | 33.4 | 23.1 | 19.9 | set partner |  |
| 30 | Devilsaur Gauntlets (15063) | 31.6 |  |  | 1.3 | 32.9 | 34.2 | 33.8 | 24.4 | 20.6 | top |  |
| 34 | Feralheart Gauntlets (226784) | 29.9 |  |  | 2.0 | 31.9 | 33.7 | 32.5 | 22.5 | 19.4 | set partner |  |
| 48 | Dreadmist Wraps (16705) | 22.7 |  |  | 2.0 | 24.8 | 29.2 | 24.2 | 19.8 | 16.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Stormshroud Gloves (21278) | 24.9 |  |  | 0.1 | 25.1 | 27.2 | 24.9 | 19.7 | 15.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 69 | Wildheart Gloves (16717) | 20.8 |  |  | 2.0 | 22.8 | 23.0 | 23.0 | 15.8 | 13.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Gloves (16684) | 17.1 |  |  | 2.0 | 19.1 | 20.5 | 19.6 | 13.9 | 12.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Devout Gloves (16692) | 17.1 |  |  | 2.0 | 19.1 | 20.5 | 19.6 | 13.9 | 12.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Waistguard (226797) | 48.8 |  |  | 2.0 | 50.9 | 54.8 | 52.4 | 36.2 | 33.1 | top, guide |  |
| 2 | Dinosaur Hide Belt (287040) | 44.4 |  |  |  | 44.4 | 47.6 | 45.0 | 29.4 | 27.5 | top, guide |  |
| 3 | Veilpiercer Girdle (280070) | 44.5 |  |  |  | 44.5 | 47.5 | 46.2 | 30.9 | 27.8 | top |  |
| 4 | Nagmara's Whipping Belt (11866) | 41.8 |  |  |  | 41.8 | 44.9 | 43.4 | 30.1 | 25.4 | top |  |
| 5 | Shifter's Belt (272396) | 40.1 |  |  |  | 40.1 | 43.0 | 40.5 | 26.1 | 27.8 | top, current |  |
| 6 | Hivethrasher's Girdle (275614) | 39.1 |  |  |  | 39.1 | 42.9 | 40.0 | 26.9 | 24.4 | top, guide |  |
| 7 | Feralheart Girdle (226789) | 35.2 |  |  | 2.0 | 37.2 | 41.2 | 37.0 | 27.0 | 25.4 | top, guide |  |
| 8 | Frostbite Girdle (14502) | 38.0 |  |  |  | 38.0 | 41.0 | 38.6 | 25.1 | 24.8 | top |  |
| 9 | Vosh'gajin's Strand (13962) | 38.2 |  |  |  | 38.2 | 39.0 | 40.8 | 24.6 | 25.6 | top |  |
| 10 | Stormpike Leather Girdle (19093) | 36.5 |  |  |  | 36.5 | 39.4 | 37.0 | 24.8 | 23.6 | top |  |
| 11 | Adventurer's Belt of the Champion (10259, suffix 990374) | 36.4 |  |  |  | 36.4 | 39.2 | 37.5 | 25.9 | 22.1 | top |  |
| 11 | Adventurer's Belt of the Monkey (10259, suffix 622) | 34.2 |  |  |  | 34.2 | 37.0 | 35.0 | 22.6 | 22.1 | top |  |
| 12 | Serpentine Sash (13118) | 36.2 |  |  |  | 36.2 | 39.1 | 36.8 | 24.2 | 23.9 | top |  |
| 13 | Supreme Sash of the Champion (15434, suffix 990374) | 36.1 |  |  |  | 36.1 | 39.0 | 37.2 | 25.8 | 21.9 | top |  |
| 13 | Supreme Sash of the Monkey (15434, suffix 622) | 34.0 |  |  |  | 34.0 | 36.8 | 34.8 | 22.6 | 22.1 | top |  |
| 14 | Girdle of Beastial Fury (11686) | 36.1 |  |  |  | 36.1 | 38.5 | 37.0 | 26.2 | 22.5 | top |  |
| 15 | Flamescarred Girdle (13526) | 35.5 |  |  |  | 35.5 | 38.2 | 37.0 | 24.6 | 21.4 | top |  |
| 16 | Mighty Girdle of the Champion (10145, suffix 990438) | 34.9 |  |  |  | 34.9 | 37.6 | 36.0 | 24.9 | 21.2 | top |  |
| 17 | Shadowcraft Belt (16713) | 33.0 |  |  | 2.0 | 35.0 | 37.3 | 35.4 | 23.8 | 23.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Cadaverous Belt (14636) | 34.0 |  |  | 1.3 | 35.2 | 37.3 | 36.0 | 23.7 | 23.6 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 19 | Nightshade Girdle of the Champion (10221, suffix 990438) | 34.5 |  |  |  | 34.5 | 37.2 | 35.5 | 24.6 | 20.9 | top |  |
| 20 | Belt of the Trickster (22325) | 34.8 |  |  |  | 34.8 | 37.1 | 35.3 | 22.1 | 23.6 | top |  |
| 22 | Highlander's Leather Girdle (20045) | 32.8 |  |  | 2.9 | 35.6 | 36.5 | 36.2 | 26.6 | 22.6 | top |  |
| 24 | Wicked Leather Belt (15088) | 33.4 |  |  |  | 33.4 | 36.0 | 34.0 | 21.9 | 21.8 | top |  |
| 26 | Might of the Timbermaw (19044) | 33.5 |  |  |  | 33.5 | 35.8 | 33.6 | 22.5 | 22.6 | top |  |
| 31 | Highlander's Lizardhide Girdle (20046) | 30.9 |  |  | 2.9 | 33.8 | 34.6 | 34.8 | 24.8 | 20.8 | top |  |
| 32 | Feralheart Cord (226780) | 30.4 |  |  | 2.0 | 32.5 | 34.5 | 33.1 | 23.0 | 19.9 | set partner |  |
| 34 | Feralheart Sash (226772) | 30.9 |  |  | 2.0 | 32.9 | 34.1 | 34.0 | 24.2 | 20.2 | top |  |
| 40 | Cloudrunner Girdle (13252) | 31.8 |  |  |  | 31.8 | 32.5 | 31.6 | 20.2 | 20.2 | guide |  |
| 43 | Wildheart Belt (16716) | 26.1 |  |  | 2.0 | 28.1 | 29.7 | 28.6 | 19.9 | 17.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Highlander's Cloth Girdle (20047) | 23.4 |  |  | 2.9 | 26.4 | 26.9 | 27.1 | 19.6 | 16.4 | set partner |  |
| 71 | Dreadmist Belt (16702) | 17.9 |  |  | 2.0 | 19.9 | 21.5 | 20.4 | 14.3 | 12.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Magister's Belt (16685) | 14.4 |  |  | 2.0 | 16.4 | 17.5 | 16.9 | 11.8 | 10.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Devout Belt (16696) | 12.6 |  |  | 2.0 | 14.6 | 15.2 | 14.8 | 10.6 | 9.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (33 of 1293 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Legguards (226799) | 74.5 |  |  | 2.0 | 76.5 | 82.7 | 78.8 | 54.5 | 48.8 | top, guide |  |
| 2 | Sentinel's Leather Pants (22749) | 72.8 |  |  |  | 72.8 | 77.7 | 74.5 | 48.9 | 47.0 | top, current |  |
| 3 | Warstrife Leggings (11821) | 64.2 |  |  |  | 64.2 | 68.3 | 66.8 | 41.5 | 42.5 | top, guide |  |
| 4 | Sentinel's Lizardhide Pants (22750) | 64.0 |  |  |  | 64.0 | 68.2 | 64.7 | 43.6 | 39.6 | top |  |
| 5 | Leggings of Freedom and Sorrow (270115) | 58.5 |  |  |  | 58.5 | 62.6 | 60.4 | 39.9 | 37.1 | top |  |
| 6 | Crypt Stalker Leggings (13531) | 56.6 |  |  |  | 56.6 | 61.5 | 58.3 | 38.9 | 34.6 | top |  |
| 7 | Unbridled Leggings (18298) | 55.6 |  |  |  | 55.6 | 59.5 | 57.5 | 39.6 | 33.6 | top |  |
| 8 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 54.0 |  |  |  | 54.0 | 57.9 | 55.5 | 38.3 | 32.5 | top |  |
| 8 | Adventurer's Legguards of the Monkey (10262, suffix 638) | 51.1 |  |  |  | 51.1 | 55.0 | 52.1 | 33.8 | 33.0 | top |  |
| 9 | Mighty Leggings of the Champion (10152, suffix 990575) | 53.5 |  |  |  | 53.5 | 57.5 | 55.1 | 38.0 | 32.4 | top |  |
| 10 | Supreme Leggings of the Champion (15440, suffix 990575) | 53.5 |  |  |  | 53.5 | 57.5 | 55.1 | 38.0 | 32.4 | top |  |
| 11 | Nightshade Leggings of the Champion (10227, suffix 990575) | 53.2 |  |  |  | 53.2 | 57.0 | 54.7 | 37.8 | 32.1 | top |  |
| 12 | Feralheart Trousers (226791) | 51.5 |  |  | 2.0 | 53.6 | 57.0 | 54.2 | 37.1 | 34.5 | top |  |
| 13 | Grand Legguards of the Champion (15194, suffix 990575) | 52.8 |  |  |  | 52.8 | 56.6 | 54.3 | 37.5 | 31.9 | top |  |
| 14 | Cured Staghide Leggings (276339) | 53.0 |  |  |  | 53.0 | 56.3 | 54.8 | 36.1 | 33.5 | top |  |
| 15 | Shadowcraft Pants (16709) | 50.6 |  |  | 2.0 | 52.6 | 55.9 | 53.5 | 34.6 | 35.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Peerless Leggings of the Champion (15431, suffix 990543) | 51.4 |  |  |  | 51.4 | 55.0 | 52.8 | 36.5 | 31.1 | top |  |
| 17 | Plaguehound Leggings (18736) | 49.8 |  |  |  | 49.8 | 54.9 | 49.5 | 33.3 | 34.5 | top |  |
| 18 | Cadaverous Leggings (14638) | 50.2 |  |  | 1.3 | 51.5 | 54.6 | 52.4 | 35.0 | 33.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 19 | Wanderer's Leggings of the Champion (10112, suffix 990546) | 48.7 |  |  |  | 48.7 | 52.2 | 50.0 | 34.5 | 29.4 | top |  |
| 20 | Warbear Woolies (15065) | 47.9 |  |  |  | 47.9 | 51.0 | 48.2 | 32.2 | 31.9 | top, guide |  |
| 21 | Swashbuckler's Leggings of the Champion (10188, suffix 990516) | 47.0 |  |  |  | 47.0 | 50.4 | 48.4 | 33.4 | 28.4 | top |  |
| 26 | Feralheart Pants (226787) | 44.5 |  |  | 2.0 | 46.5 | 49.1 | 47.4 | 32.5 | 27.9 | set partner |  |
| 27 | Wildheart Kilt (16719) | 43.0 |  |  | 2.0 | 45.0 | 47.6 | 45.6 | 31.9 | 27.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Devilsaur Leggings (15062) | 44.0 |  |  | 1.3 | 45.4 | 47.2 | 46.2 | 33.2 | 28.1 | set partner |  |
| 31 | Feralheart Kilt (226779) | 42.8 |  |  | 2.0 | 44.8 | 47.1 | 45.6 | 31.2 | 26.8 | set partner |  |
| 32 | Blademaster Leggings (12963) | 44.5 |  |  |  | 44.5 | 46.2 | 45.8 | 26.7 | 33.1 | top |  |
| 58 | Defias Enforcer's Legguards (276746) | 35.3 |  |  |  | 35.3 | 39.0 | 34.9 | 23.6 | 24.6 | unvalued: set not in the sim |  |
| 62 | Stormshroud Pants (15057) | 36.1 |  |  | 0.1 | 36.3 | 35.4 | 38.6 | 23.3 | 24.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 85 | Magister's Leggings (16687) | 26.4 |  |  | 2.0 | 28.5 | 32.6 | 28.1 | 22.0 | 18.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Leggings (16699) | 27.9 |  |  | 2.0 | 29.9 | 32.4 | 30.6 | 21.4 | 18.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Devout Skirt (16694) | 25.3 |  |  | 2.0 | 27.4 | 29.3 | 27.9 | 19.6 | 16.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | The Postmaster's Trousers (13389) | 25.3 |  |  | 0.5 | 25.8 | 27.8 | 26.4 | 18.1 | 15.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (37 of 1087 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Treads (226803) | 55.0 |  |  | 2.0 | 57.0 | 61.9 | 58.4 | 40.5 | 36.5 | top, guide |  |
| 2 | Drudge Boots (21532) | 56.8 |  |  |  | 56.8 | 61.3 | 57.6 | 38.5 | 36.6 | top, current |  |
| 3 | Highlander's Leather Boots (20052) | 46.1 |  |  | 2.9 | 49.0 | 52.0 | 49.5 | 33.6 | 31.8 | top |  |
| 4 | Highlander's Lizardhide Boots (20053) | 44.6 |  |  | 2.9 | 47.5 | 50.5 | 48.0 | 33.0 | 30.3 | top |  |
| 5 | Ash Covered Boots (18716) | 47.6 |  |  |  | 47.6 | 50.1 | 49.5 | 28.8 | 32.9 | top, guide |  |
| 6 | Boots of Ferocity (22472) | 46.5 |  |  |  | 46.5 | 49.6 | 47.8 | 32.3 | 29.4 | top, guide |  |
| 7 | Cadaverous Walkers (14641) | 44.0 |  |  | 1.3 | 45.3 | 48.6 | 45.9 | 32.0 | 27.6 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 8 | Ravasaur Hide Footpads (279905) | 45.5 |  |  |  | 45.5 | 48.5 | 47.0 | 32.4 | 27.4 | top |  |
| 9 | Dawn Treaders (19052) | 44.0 |  |  |  | 44.0 | 47.5 | 44.7 | 29.6 | 28.5 | top |  |
| 10 | Coal Miner Boots (18043) | 43.9 |  |  |  | 43.9 | 47.2 | 45.2 | 31.1 | 26.6 | top |  |
| 11 | Feralheart Walkers (226794) | 41.5 |  |  | 2.0 | 43.5 | 46.3 | 44.1 | 30.1 | 28.5 | top |  |
| 12 | Sedge Boots (18424) | 41.5 |  |  |  | 41.5 | 45.0 | 42.4 | 28.6 | 24.8 | top |  |
| 13 | Supreme Shoes of the Champion (15435, suffix 990458) | 40.6 |  |  |  | 40.6 | 43.5 | 41.7 | 28.8 | 24.5 | top |  |
| 14 | Shadefiend Boots (11675) | 40.2 |  |  |  | 40.2 | 43.5 | 40.8 | 26.8 | 26.2 | top |  |
| 15 | Shadowcraft Boots (16711) | 38.4 |  |  | 2.0 | 40.4 | 43.4 | 40.6 | 27.1 | 27.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Adventurer's Boots of the Champion (10257, suffix 990374) | 40.3 |  |  |  | 40.3 | 43.2 | 41.4 | 28.6 | 24.3 | top |  |
| 17 | Dunestalker's Boots (20715) | 40.3 |  |  |  | 40.3 | 42.9 | 40.8 | 26.3 | 26.8 | top |  |
| 18 | Mighty Boots of the Champion (10146, suffix 990374) | 39.9 |  |  |  | 39.9 | 42.8 | 41.0 | 28.2 | 24.1 | top |  |
| 19 | Slitherscale Boots (10801) | 40.2 |  |  |  | 40.2 | 42.8 | 41.6 | 28.6 | 24.1 | top |  |
| 20 | Grand Boots of the Champion (15189, suffix 990374) | 39.7 |  |  |  | 39.7 | 42.6 | 40.8 | 28.1 | 23.9 | top |  |
| 21 | Mud Stained Boots (18476) | 39.6 |  |  |  | 39.6 | 42.5 | 40.8 | 28.1 | 23.9 | top |  |
| 22 | Mongoose Boots (18506) | 39.6 |  |  |  | 39.6 | 42.1 | 40.2 | 25.2 | 26.5 | top |  |
| 23 | Nightshade Boots of the Champion (10222, suffix 990438) | 38.6 |  |  |  | 38.6 | 41.4 | 39.8 | 27.4 | 23.3 | top |  |
| 25 | Peerless Boots of the Champion (15426, suffix 990438) | 38.2 |  |  |  | 38.2 | 41.0 | 39.4 | 27.1 | 23.1 | top |  |
| 26 | Hivethrasher's Boots (275615) | 38.1 |  |  |  | 38.1 | 40.6 | 38.8 | 24.6 | 25.1 | top |  |
| 28 | Apprentice's Protective Treads (280078) | 38.5 |  |  |  | 38.5 | 40.5 | 39.7 | 26.6 | 24.4 | top |  |
| 30 | Swiftwalker Boots (12553) | 37.6 |  |  |  | 37.6 | 39.9 | 38.1 | 24.1 | 25.2 | top |  |
| 36 | Defias Enforcer's Prowlers (287021) | 36.0 |  |  |  | 36.0 | 38.8 | 36.5 | 25.4 | 21.9 | unvalued: set not in the sim |  |
| 37 | Feralheart Galoshes (226774) | 34.5 |  |  | 2.0 | 36.5 | 38.5 | 37.2 | 25.6 | 22.1 | set partner |  |
| 38 | Feralheart Sandals (226781) | 34.5 |  |  | 2.0 | 36.5 | 38.5 | 37.2 | 25.6 | 22.1 | set partner |  |
| 42 | Highlander's Cloth Boots (20054) | 31.3 |  |  | 2.9 | 34.1 | 36.6 | 34.6 | 24.3 | 20.9 | set partner |  |
| 47 | Wildheart Boots (16715) | 31.3 |  |  | 2.0 | 33.4 | 35.1 | 33.9 | 23.4 | 20.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Dreadmist Sandals (16704) | 26.1 |  |  | 2.0 | 28.1 | 30.8 | 28.8 | 20.4 | 17.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | The Postmaster's Treads (13391) | 23.9 |  |  | 0.5 | 24.4 | 26.6 | 24.9 | 17.2 | 14.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 88 | Devout Sandals (16691) | 19.2 |  |  | 2.0 | 21.2 | 22.7 | 21.6 | 15.3 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Magister's Boots (16682) | 17.4 |  |  | 2.0 | 19.5 | 20.6 | 19.9 | 14.1 | 12.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Stormcloth Boots (10039) | 17.5 |  |  |  | 17.5 | 19.1 | 17.9 | 12.2 | 10.4 | unvalued: set not in the sim |  |

## finger (30 of 961 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ring of Awareness (272409) | 20.8 |  |  |  | 20.8 | 23.0 | 22.1 | 15.8 | 13.4 | top, guide |  |
| 2 | Band of the Steadfast Hero (22331) | 19.9 |  |  |  | 19.9 | 22.2 | 21.0 | 15.1 | 12.8 | top, guide |  |
| 3 | Myrmidon's Signet (2246) | 18.3 |  |  |  | 18.3 | 21.2 | 18.7 | 13.1 | 13.1 | top |  |
| 4 | Drakeclaw Band of Stamina (10795, suffix 287) | 17.9 |  |  |  | 17.9 | 20.4 | 18.9 | 13.3 | 11.3 | top |  |
| 4 | Drakeclaw Band of the Monkey (10795, suffix 610) | 16.8 |  |  |  | 16.8 | 18.9 | 17.6 | 11.7 | 11.8 | top |  |
| 5 | Band of Flesh (13373) | 17.6 |  |  |  | 17.6 | 20.2 | 18.1 | 12.6 | 11.6 | top, guide |  |
| 6 | Ezra's Seal of Authenticity (276396) | 17.4 |  |  |  | 17.4 | 19.4 | 18.4 | 11.4 | 12.8 | top |  |
| 7 | Ouroboros Ring (260216) | 17.4 |  |  |  | 17.4 | 19.4 | 17.6 | 12.2 | 10.6 | top, guide |  |
| 8 | Ring of Demonic Potency (18315) | 17.4 |  |  |  | 17.4 | 19.4 | 18.6 | 13.1 | 10.9 | top, guide |  |
| 9 | Naglering (11669) | 18.1 | -1.4 |  |  | 16.8 | 18.6 | 17.6 | 11.8 | 9.6 | top, guide |  |
| 10 | Opal Ring of the Defender (11980, suffix 990423) | 15.3 |  |  |  | 15.3 | 17.4 | 16.2 | 11.4 | 9.7 | top |  |
| 10 | Opal Ring of the Monkey (11980, suffix 614) | 13.4 |  |  |  | 13.4 | 15.4 | 13.8 | 8.8 | 9.9 | top |  |
| 11 | Prismatic Band of the Champion (12017, suffix 990417) | 14.8 |  |  |  | 14.8 | 16.9 | 15.5 | 11.2 | 9.7 | top |  |
| 11 | Prismatic Band of the Defender (12017, suffix 990423) | 15.3 |  |  |  | 15.3 | 17.4 | 16.2 | 11.4 | 9.7 | top |  |
| 12 | Cutthroat's Signet (272408) | 13.2 |  |  |  | 13.2 | 17.2 | 12.4 | 10.1 | 11.3 | top, current |  |
| 13 | Ring of Protection (15855) | 16.0 |  |  |  | 16.0 | 17.1 | 16.0 | 10.7 | 8.8 | top, guide |  |
| 14 | Theramore Signet (271908) | 14.7 |  |  |  | 14.7 | 17.1 | 15.0 | 10.9 | 9.6 | top |  |
| 15 | Peridot Circle of the Defender (11979, suffix 990424) | 14.4 |  |  |  | 14.4 | 16.4 | 15.3 | 10.8 | 9.1 | top |  |
| 16 | Vermilion Band of the Defender (11992, suffix 990424) | 14.4 |  |  |  | 14.4 | 16.4 | 15.3 | 10.8 | 9.1 | top |  |
| 17 | Granite Ring of the Defender (12005, suffix 990424) | 14.4 |  |  |  | 14.4 | 16.4 | 15.3 | 10.8 | 9.1 | top |  |
| 18 | Jungle Ring of the Defender (12016, suffix 990424) | 14.4 |  |  |  | 14.4 | 16.4 | 15.3 | 10.8 | 9.1 | top |  |
| 19 | Don Julio's Band (19325) | 12.7 |  |  |  | 12.7 | 16.2 | 12.4 | 12.2 | 9.7 | top, current |  |
| 20 | Militant's Band (271913) | 13.8 |  |  |  | 13.8 | 16.1 | 14.2 | 10.1 | 8.7 | top |  |
| 21 | Jasper Link of the Defender (11978, suffix 990244) | 13.6 |  |  |  | 13.6 | 15.4 | 14.4 | 10.2 | 8.6 | top |  |
| 23 | Obsidian Band of the Defender (12004, suffix 990244) | 13.6 |  |  |  | 13.6 | 15.4 | 14.4 | 10.2 | 8.6 | top |  |
| 25 | Ironback Signet (284041) | 13.6 |  |  |  | 13.6 | 15.4 | 14.4 | 10.2 | 8.6 | top |  |
| 29 | Innervating Band (18701) | 13.1 |  |  |  | 13.1 | 14.9 | 13.4 | 8.2 | 10.3 | top |  |
| 41 | Protector's Band (19514) | 12.1 |  |  |  | 12.1 | 13.9 | 12.2 | 8.2 | 9.7 | top |  |
| 90 | The Postmaster's Seal (13392) | 5.2 |  |  | 0.5 | 5.7 | 6.5 | 5.8 | 4.2 | 3.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 119 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 111 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 16.3 |  |  |  | 16.3 | 17.2 | 17.9 | 12.6 | 10.2 | top, guide |  |
| 2 | Volunteer's Lucky Seal (271906) | 10.2 |  |  |  | 10.2 | 12.3 | 10.7 | 7.3 | 6.9 | top |  |
| 3 | Talisman of Arathor (20071) | 10.3 |  |  |  | 10.3 | 12.1 | 10.7 | 7.5 | 6.5 | top, unvalued: unmodelled use |  |
| 4 | Demon's Blood (10779) | 10.2 |  |  |  | 10.2 | 11.9 | 10.9 | 6.8 | 7.2 | top |  |
| 5 | Stormpike Insignia Rank 6 (17904) | 9.4 |  |  |  | 9.4 | 8.7 | 11.1 | -0.1 | 11.3 | top, unvalued: unmodelled use |  |
| 6 | The Lion Horn of Stormwind (14557) | 10.0 |  |  |  | 10.0 | 10.6 | 11.0 | 7.7 | 6.2 | top, guide |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 10.5 |  |  | 10.5 | 10.5 | 10.5 | 10.5 | 10.5 | top, current |  |
| 8 | Adaptive Combat Assistant (272437) | 2.5 | 2.9 |  |  | 5.5 | 4.6 | 10.2 | 8.3 | 8.2 | top, current |  |
| 9 | Talisman of Arathor (21117) | 8.6 |  |  |  | 8.6 | 10.1 | 8.9 | 6.3 | 5.5 | top, unvalued: unmodelled use |  |
| 10 | Enriched Seal (271903) | 8.6 |  |  |  | 8.6 | 10.1 | 8.9 | 6.3 | 5.5 | top |  |
| 11 | Guardian Talisman (1490) | 7.8 |  |  |  | 7.8 | 9.1 | 8.0 | 5.7 | 4.9 | top |  |
| 12 | Ultra-Flash Shadow Reflector (18639) | 7.0 |  |  |  | 7.0 | 8.8 | 7.2 | 3.9 | 5.5 | top, unvalued: unmodelled use |  |
| 13 | Parachute-Priest Pager (274761) | 7.0 |  |  |  | 7.0 | 8.8 | 7.2 | 3.9 | 5.5 | top |  |
| 14 | Sayaad Charm (284231) | 7.0 |  |  |  | 7.0 | 8.8 | 7.2 | 3.9 | 5.5 | top |  |
| 15 | Fingerbreaker Stamp (276743) | 7.5 |  |  |  | 7.5 | 8.0 | 8.2 | 5.8 | 4.7 | top |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | top |  |
| 17 | Mark of the Chosen (17774) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | 6.7 | 6.7 | top, guide |  |
| 18 | Mushgog's Crown of Thorns (277558) | 5.2 |  |  |  | 5.2 | 6.6 | 5.4 | 2.9 | 4.2 | top |  |
| 19 | Scalding Flamehoof (280074) | 5.3 |  |  |  | 5.3 | 6.1 | 5.4 | 3.6 | 4.1 | top |  |
| 20 | Force of Will (11810) | 5.0 | 0.4 |  |  | 5.4 | 5.7 | 5.9 | 4.2 | 3.5 | top, guide |  |
| 21 | Smotts' Compass (4130) | 4.7 |  |  |  | 4.7 | 4.3 | 5.5 | -0.0 | 5.7 | top |  |
| 22 | Mark of Tyranny (13966) | 4.7 |  |  |  | 4.7 | 4.3 | 5.5 | -0.0 | 5.7 | top, guide |  |
| 23 | Stormpike Insignia Rank 3 (17901) | 4.7 |  |  |  | 4.7 | 4.3 | 5.5 | -0.0 | 5.7 | top, unvalued: unmodelled use |  |
| 24 | Stormpike Insignia Rank 4 (17902) | 4.7 |  |  |  | 4.7 | 4.3 | 5.5 | -0.0 | 5.7 | top, unvalued: unmodelled use |  |
| 25 | Stormpike Insignia Rank 5 (17903) | 4.7 |  |  |  | 4.7 | 4.3 | 5.5 | -0.0 | 5.7 | top, unvalued: unmodelled use |  |
| 26 | Arena Grand Master (19024) | 4.7 |  |  |  | 4.7 | 4.3 | 5.5 | -0.0 | 5.7 | top, unvalued: unmodelled use |  |
| 27 | Cannonball Runner (13382) | 0.7 | 3.2 |  |  | 3.9 | 5.0 | 3.4 | 4.6 | 4.2 | top, guide |  |
| 28 | Hand of Justice (11815) | 0.7 | 3.5 |  |  | 4.1 | 4.2 | 4.0 | 4.1 | 4.1 | top, guide |  |
| 30 | Infernal Lasso (219345) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 31 | Barov Peasant Caller (14023) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 33 | Heart of Wyrmthalak (22321) | -0.3 | 3.8 |  |  | 3.5 | 3.8 | 3.6 | 3.4 | 3.9 | guide |  |
| 35 | Smoking Heart of the Mountain (11811) | 2.7 |  |  |  | 2.7 | 3.6 | 2.9 | 1.6 | 2.2 | guide |  |
| 37 | Cleansed Vilebranch Medallion (270275) | 1.6 |  |  |  | 1.6 | 3.4 | 0.8 | 2.6 | 2.1 | guide |  |
| 39 | Darkmoon Card: Maelstrom (19289) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | guide |  |
| 43 | Bolt's Charged Eyeball (280032) | 0.0 | 2.1 |  |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | guide |  |
| 53 | Vigilance Charm (18370) | 1.1 |  |  |  | 1.1 | 1.2 | 0.9 | 1.1 | 1.1 | guide |  |
| 55 | Heart of Noxxion (17744) | 0.8 |  |  |  | 0.8 | 1.0 | 0.8 | 0.7 | 0.5 | unvalued: unmodelled use |  |
| 58 | Hyper-Radiant Flame Reflector (18638) | -0.5 |  |  |  | -0.5 | -0.1 | -0.2 | -0.6 | 0.1 | unvalued: unmodelled use |  |
| 61 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 73 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 74 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 103 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (62 of 888 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Unyielding Maul (18531) | 39.9 |  |  |  | 39.9 | 42.6 | 41.3 | 28.0 | 23.1 | top, top two-hand, guide | yes |
| 2 | Tuskblade Halberd (280059) | 25.1 |  |  |  | 25.1 | 26.7 | 34.2 | 23.6 | 24.6 | top, top two-hand, guide |  |
| 3 | Headmaster's Charge (13937) | 25.8 | 0.1 |  |  | 25.9 | 30.4 | 26.9 | 19.0 | 16.4 | top, top two-hand |  |
| 4 | Ice Barbed Spear (19106) | 26.1 |  |  |  | 26.1 | 30.1 | 26.6 | 17.4 | 19.9 | top, top two-hand |  |
| 5 | Fierce Mauler of the Champion (15266, suffix 990575) | 25.9 |  |  |  | 25.9 | 29.5 | 27.1 | 19.6 | 16.9 | top, top two-hand |  |
| 6 | Brutehammer of the Champion (15267, suffix 990575) | 25.9 |  |  |  | 25.9 | 29.5 | 27.1 | 19.6 | 16.9 | top, top two-hand |  |
| 7 | Headspike (10799) | 25.9 |  |  |  | 25.9 | 29.3 | 27.1 | 19.8 | 17.0 | top, top two-hand |  |
| 8 | Manual Crowd Pummeler (9449) | 3.5 | 24.9 |  |  | 28.5 | 28.9 | 28.2 | 27.5 | 28.6 | top, top two-hand, guide |  |
| 9 | Ironbark Staff (20069) | 26.2 |  |  |  | 26.2 | 27.9 | 27.8 | 20.4 | 16.0 | top, top two-hand |  |
| 10 | Painbringer of Stamina (15265, suffix 343) | 22.3 |  |  |  | 22.3 | 26.2 | 23.1 | 16.4 | 14.2 | top |  |
| 10 | Painbringer of the Champion (15265, suffix 990546) | 22.8 |  |  |  | 22.8 | 26.1 | 23.9 | 17.2 | 14.8 | top, top two-hand |  |
| 10 | Painbringer of the Monkey (15265, suffix 632) | 20.6 |  |  |  | 20.6 | 23.9 | 21.2 | 13.5 | 15.4 | top |  |
| 11 | Magus Long Staff of Stamina (15276, suffix 343) | 22.3 |  |  |  | 22.3 | 26.2 | 23.1 | 16.4 | 14.2 | top, top two-hand |  |
| 11 | Magus Long Staff of the Monkey (15276, suffix 632) | 20.6 |  |  |  | 20.6 | 23.9 | 21.2 | 13.5 | 15.4 | top |  |
| 12 | Solstice Staff of Stamina (15278, suffix 343) | 22.3 |  |  |  | 22.3 | 26.2 | 23.1 | 16.4 | 14.2 | top |  |
| 12 | Solstice Staff of the Monkey (15278, suffix 632) | 20.6 |  |  |  | 20.6 | 23.9 | 21.2 | 13.5 | 15.4 | top |  |
| 13 | Impervious Giant (11921) | 21.5 |  |  |  | 21.5 | 25.9 | 21.9 | 18.8 | 14.8 | top, top two-hand, guide |  |
| 14 | Backbreaker of Stamina (15264, suffix 342) | 21.4 |  |  |  | 21.4 | 25.2 | 22.3 | 15.8 | 13.6 | top |  |
| 14 | Backbreaker of the Champion (15264, suffix 990516) | 21.9 |  |  |  | 21.9 | 25.0 | 23.0 | 16.6 | 14.3 | top |  |
| 14 | Backbreaker of the Monkey (15264, suffix 629) | 19.4 |  |  |  | 19.4 | 22.4 | 20.0 | 12.7 | 14.5 | top |  |
| 15 | Crackling Staff (19102) | 21.4 |  |  |  | 21.4 | 25.2 | 22.3 | 15.8 | 13.6 | top |  |
| 16 | Lord Valthalak's Staff of Command (22335) | 19.3 |  |  |  | 19.3 | 24.9 | 19.0 | 15.9 | 13.4 | top |  |
| 17 | Monstrous Glaive (18502) | 21.0 |  |  |  | 21.0 | 24.6 | 21.6 | 15.8 | 13.8 | top |  |
| 18 | Scarlet Bonebreaker (276403) | 20.9 |  |  |  | 20.9 | 24.4 | 21.4 | 15.6 | 13.7 | top |  |
| 19 | Hand of the Zealous (276397) | 20.9 |  |  |  | 20.9 | 23.9 | 22.2 | 16.4 | 13.5 | top |  |
| 20 | Diviner Long Staff of Stamina (15274, suffix 340) | 19.8 |  |  |  | 19.8 | 23.2 | 20.5 | 14.5 | 12.5 | top |  |
| 23 | The Unstoppable Force (19323) | 20.8 |  |  |  | 20.8 | 22.7 | 22.2 | 17.7 | 14.3 | top, top two-hand, current: unmodelled chance on hit |  |
| 25 | Stoneraven (13059) | 18.9 |  |  |  | 18.9 | 21.9 | 19.3 | 13.0 | 14.3 | top |  |
| 26 | Hammer of Thundering Hooves (280018) | 19.3 |  |  |  | 19.3 | 21.8 | 20.1 | 15.8 | 13.5 | top |  |
| 27 | Thorium Poleaxe (250615) | 18.9 |  |  |  | 18.9 | 21.5 | 19.1 | 11.8 | 15.9 | top, top two-hand |  |
| 32 | Spire of the Stoneshaper (12532) | 17.1 |  |  |  | 17.1 | 20.2 | 17.8 | 12.6 | 10.9 | unvalued: unmodelled use |  |
| 33 | Bear Poking Stick (274419) | 17.7 |  |  |  | 17.7 | 20.1 | 17.9 | 11.0 | 15.0 | top |  |
| 35 | Flame Wrath (11809) | 15.7 | 0.5 |  |  | 16.2 | 18.9 | 16.6 | 12.3 | 10.9 | guide |  |
| 50 | Blade of the New Moon (18372) | 12.9 |  |  |  | 12.9 | 15.2 | 13.3 | 9.4 | 8.2 | top one-hand |  |
| 53 | Timeworn Mace (18376) | 12.9 |  |  |  | 12.9 | 14.7 | 13.2 | 9.3 | 8.1 | top one-hand |  |
| 54 | Dire Nail of Stamina (10828, suffix 188) | 12.1 |  |  |  | 12.1 | 14.3 | 12.5 | 8.6 | 7.9 | top one-hand |  |
| 54 | Dire Nail of the Monkey (10828, suffix 604) | 11.1 |  |  |  | 11.1 | 13.0 | 11.4 | 7.2 | 8.2 | top one-hand |  |
| 55 | Hurley's Tankard (18044) | 12.1 |  |  |  | 12.1 | 14.1 | 12.5 | 8.4 | 8.3 | top one-hand |  |
| 56 | Scarlet Kris (5267) | 12.2 |  |  |  | 12.2 | 14.0 | 12.5 | 8.0 | 9.1 | top one-hand |  |
| 57 | Mastersmith's Hammer (18048) | 9.8 |  |  |  | 9.8 | 13.8 | 9.2 | 9.1 | 7.4 | top one-hand |  |
| 58 | Guerrilla's Jagged Mace (271936) | 11.7 |  |  |  | 11.7 | 13.7 | 12.1 | 8.7 | 7.6 | top one-hand |  |
| 59 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 12.1 |  |  |  | 12.1 | 13.7 | 12.7 | 9.1 | 7.8 | top one-hand |  |
| 61 | Hammer of the Vesper (18683) | 11.2 |  |  |  | 11.2 | 13.1 | 11.4 | 8.4 | 7.5 | top one-hand |  |
| 63 | Willey's Back Scratcher (22404) | 11.2 |  |  |  | 11.2 | 13.1 | 11.4 | 8.4 | 7.4 | top one-hand |  |
| 65 | Dustwallow Dirk (279474) | 10.8 |  |  |  | 10.8 | 12.4 | 11.1 | 7.3 | 7.6 | top one-hand |  |
| 74 | Tunnelweb Pincer (280085) | 10.2 |  |  |  | 10.2 | 11.6 | 10.8 | 7.2 | 7.5 | top one-hand |  |
| 75 | Sageclaw (20070) | 10.6 |  |  |  | 10.6 | 11.3 | 11.4 | 8.6 | 6.7 | top one-hand |  |
| 79 | Fist of Stone (17733) | 9.4 |  |  |  | 9.4 | 11.1 | 9.8 | 7.0 | 6.0 | unvalued: unmodelled chance on hit |  |
| 140 | Fist of the Damned (10804) | 2.5 |  |  |  | 2.5 | 2.6 | 2.8 | 1.9 | 1.6 | unvalued: unmodelled chance on hit |  |
| 145 | Enchanted Azsharite Felbane Staff (10698) | 2.1 |  |  |  | 2.1 | 2.3 | 1.8 | 2.0 | 2.1 | unvalued: unmodelled use |  |
| 147 | Fist of Stone (17943) | 2.2 |  |  |  | 2.2 | 2.1 | 2.1 | 1.3 | 1.1 | unvalued: unmodelled chance on hit |  |
| 151 | Hammer of the Titans (12796) | 1.6 |  |  |  | 1.6 | 1.9 | 1.4 | 1.6 | 1.7 | unvalued: unmodelled chance on hit |  |
| 170 | Enchanted Azsharite Felbane Dagger (10697) | 0.9 |  |  |  | 0.9 | 1.1 | 0.8 | 0.9 | 0.9 | unvalued: unmodelled use |  |
| 196 | Smoldering Claw (12243) | -0.2 |  |  |  | -0.2 | -0.1 | -0.1 | -0.3 | 0.1 | unvalued: unmodelled chance on hit |  |
| 200 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 201 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 203 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 205 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 206 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 207 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 209 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 216 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (40 of 724 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Insurgent's Manifesto (271932) | 14.6 |  |  |  | 14.6 | 17.1 | 15.2 | 10.7 | 9.2 | top |  |
| 2 | High Councillor's Scepter of Stamina (15941, suffix 333) | 13.8 |  |  |  | 13.8 | 16.1 | 14.2 | 10.1 | 8.7 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 13.4 |  |  |  | 13.4 | 15.4 | 13.8 | 8.8 | 9.9 | top |  |
| 3 | Master's Rod of Stamina (15942, suffix 333) | 13.8 |  |  |  | 13.8 | 16.1 | 14.2 | 10.1 | 8.7 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 13.4 |  |  |  | 13.4 | 15.4 | 13.8 | 8.8 | 9.9 | top |  |
| 4 | Eternal Rod of Stamina (15989, suffix 333) | 13.8 |  |  |  | 13.8 | 16.1 | 14.2 | 10.1 | 8.7 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 13.4 |  |  |  | 13.4 | 15.4 | 13.8 | 8.8 | 9.9 | top |  |
| 5 | Elegant Scepter of Stamina (15940, suffix 287) | 12.9 |  |  |  | 12.9 | 15.2 | 13.3 | 9.4 | 8.2 | top |  |
| 5 | Elegant Scepter of the Monkey (15940, suffix 611) | 12.2 |  |  |  | 12.2 | 14.0 | 12.5 | 8.0 | 9.1 | top |  |
| 6 | Bonecaster's Star of Stamina (15986, suffix 287) | 12.9 |  |  |  | 12.9 | 15.2 | 13.3 | 9.4 | 8.2 | top |  |
| 6 | Bonecaster's Star of the Monkey (15986, suffix 611) | 12.2 |  |  |  | 12.2 | 14.0 | 12.5 | 8.0 | 9.1 | top |  |
| 7 | Astral Orb of Stamina (15987, suffix 287) | 12.9 |  |  |  | 12.9 | 15.2 | 13.3 | 9.4 | 8.2 | top |  |
| 7 | Astral Orb of the Monkey (15987, suffix 611) | 12.2 |  |  |  | 12.2 | 14.0 | 12.5 | 8.0 | 9.1 | top |  |
| 8 | Resplendent Orb of Stamina (15988, suffix 287) | 12.9 |  |  |  | 12.9 | 15.2 | 13.3 | 9.4 | 8.2 | top |  |
| 8 | Resplendent Orb of the Monkey (15988, suffix 611) | 12.2 |  |  |  | 12.2 | 14.0 | 12.5 | 8.0 | 9.1 | top |  |
| 9 | Mystical Orb of Stamina (15938, suffix 218) | 12.0 |  |  |  | 12.0 | 14.2 | 12.5 | 8.8 | 7.6 | top |  |
| 9 | Mystical Orb of the Monkey (15938, suffix 608) | 10.9 |  |  |  | 10.9 | 12.6 | 11.2 | 7.2 | 8.2 | top |  |
| 10 | Councillor's Scepter of Stamina (15939, suffix 218) | 12.0 |  |  |  | 12.0 | 14.2 | 12.5 | 8.8 | 7.6 | top |  |
| 10 | Councillor's Scepter of the Monkey (15939, suffix 608) | 10.9 |  |  |  | 10.9 | 12.6 | 11.2 | 7.2 | 8.2 | top |  |
| 11 | Opulent Scepter of Stamina (15984, suffix 218) | 12.0 |  |  |  | 12.0 | 14.2 | 12.5 | 8.8 | 7.6 | top |  |
| 11 | Opulent Scepter of the Monkey (15984, suffix 608) | 10.9 |  |  |  | 10.9 | 12.6 | 11.2 | 7.2 | 8.2 | top |  |
| 12 | Arachnidian Branch of Stamina (15985, suffix 218) | 12.0 |  |  |  | 12.0 | 14.2 | 12.5 | 8.8 | 7.6 | top |  |
| 12 | Arachnidian Branch of the Monkey (15985, suffix 608) | 10.9 |  |  |  | 10.9 | 12.6 | 11.2 | 7.2 | 8.2 | top |  |
| 13 | Brightly Glowing Stone (18523) | 12.0 |  |  |  | 12.0 | 14.2 | 12.5 | 8.8 | 7.6 | top |  |
| 14 | Insurgent's Manifesto (271933) | 12.0 |  |  |  | 12.0 | 14.2 | 12.5 | 8.8 | 7.6 | top |  |
| 15 | Abjurer's Crystal of Stamina (9944, suffix 217) | 11.2 |  |  |  | 11.2 | 13.1 | 11.6 | 8.2 | 7.1 | top |  |
| 15 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 10.9 |  |  |  | 10.9 | 12.6 | 11.2 | 7.2 | 8.2 | top |  |
| 16 | Duskwoven Branch of Stamina (15936, suffix 217) | 11.2 |  |  |  | 11.2 | 13.1 | 11.6 | 8.2 | 7.1 | top |  |
| 16 | Duskwoven Branch of the Monkey (15936, suffix 608) | 10.9 |  |  |  | 10.9 | 12.6 | 11.2 | 7.2 | 8.2 | top |  |
| 17 | Faintly Glowing Orb (279912) | 11.2 |  |  |  | 11.2 | 13.1 | 11.6 | 8.2 | 7.1 | top |  |
| 18 | Tome of Knowledge (13385) | 10.6 |  |  |  | 10.6 | 12.2 | 10.8 | 7.2 | 8.2 | top |  |
| 19 | Gossamer Rod of Stamina (7557, suffix 188) | 10.3 |  |  |  | 10.3 | 12.1 | 10.7 | 7.5 | 6.5 | top |  |
| 19 | Gossamer Rod of the Monkey (7557, suffix 605) | 9.8 |  |  |  | 9.8 | 11.2 | 10.0 | 6.3 | 7.2 | top |  |
| 20 | Bloodwoven Rod of Stamina (15982, suffix 188) | 10.3 |  |  |  | 10.3 | 12.1 | 10.7 | 7.5 | 6.5 | top |  |
| 20 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 9.8 |  |  |  | 9.8 | 11.2 | 10.0 | 6.3 | 7.2 | top |  |
| 21 | Gaea's Scepter of Stamina (15983, suffix 188) | 10.3 |  |  |  | 10.3 | 12.1 | 10.7 | 7.5 | 6.5 | top |  |
| 21 | Gaea's Scepter of the Monkey (15983, suffix 605) | 9.8 |  |  |  | 9.8 | 11.2 | 10.0 | 6.3 | 7.2 | top |  |
| 25 | Furbolg Medicine Pouch (16768) | 8.6 |  |  |  | 8.6 | 10.1 | 8.9 | 6.3 | 5.5 | unvalued: unmodelled use |  |
| 54 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Lapidis Tankard of Tidesippe (4696) | -5.3 |  |  |  | -5.3 | -5.9 | -5.4 | -2.5 | -5.4 | unvalued: unmodelled use |  |

## ranged (8 of 8 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | top, current |  |
| 2 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

