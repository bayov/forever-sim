# Shortlist: druid_bear_max_threat

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `6c3895c0ec5e9f995cfe`, in 4m3s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 421.0 (below 440 Defense).

Final set: hit 6.5% (below 8% hit), Defense 437.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise -6.9043, Defense 2.8532, Dodge -2.3651, Crit 2.2669, Stamina 0.9056, Agility 0.6459
- below 8% hit: Dodge 9.6239, Hit 7.7643, Defense 3.3740, Crit 2.6694, Stamina 0.9759, MeleeHaste -0.9009
- above 8% hit: Expertise -6.9296, Defense 2.8558, Dodge -2.3580, Crit 2.2999, Stamina 0.9045, Agility 0.6444
- below 440 Defense: Crit 3.8295, Defense 3.6394, Dodge 2.9043, Expertise 2.0426, Agility 1.4441, MeleeHaste 0.9053
- above 440 Defense: Crit 2.2883, Expertise 2.2305, MeleeHaste 0.8329, Dodge 0.6829, Agility 0.1626, Strength 0.1626

## head (45 of 1257 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Headdress (280986) | 82.4 |  |  | 15.1 | 97.5 | 118.8 | 97.5 | 117.3 | 29.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Mask of the Dreadmother (278936) | 87.4 |  |  |  | 87.4 | 96.1 | 87.4 | 113.1 | 15.6 | top |  |
| 3 | Roostkeeper's Visage (278273) | 85.6 |  |  |  | 85.6 | 100.1 | 85.5 | 107.6 | 16.8 | top, current | yes |
| 4 | Feralheart Faceguard (226801) | 75.1 |  |  | 3.0 | 78.1 | 83.5 | 78.0 | 95.7 | 17.3 | top, guide |  |
| 5 | Premier Field Marshal's Beasthide Helmet (272760) | 69.8 |  |  | 9.8 | 79.6 | 83.4 | 79.5 | 93.1 | 24.5 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 6 | Outlaw's Collar (279253) | 65.6 |  |  |  | 65.6 | 69.6 | 65.6 | 91.0 | 15.7 | top, guide |  |
| 7 | Thaloruun, Crown of the Wild King (278488) | 50.6 |  |  |  | 50.6 | 60.7 | 50.5 | 85.3 | 21.0 | top |  |
| 8 | Shapeshifter's Helm (270117) | 58.7 |  |  |  | 58.7 | 64.3 | 58.7 | 83.7 | 9.6 | top |  |
| 9 | Mask of Festering Madness (278237) | 55.4 |  |  |  | 55.4 | 67.6 | 55.3 | 83.5 | 13.6 | top |  |
| 10 | Warbear Helm (252485) | 61.4 |  |  |  | 61.4 | 65.1 | 61.3 | 78.4 | 14.0 | top, guide |  |
| 11 | Grovekeeper Antlers (280992) | 60.1 |  |  | 0.3 | 60.4 | 63.7 | 60.3 | 78.0 | 14.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Hood of Fractured Halls (278972) | 54.5 |  |  |  | 54.5 | 70.6 | 54.5 | 77.7 | 14.7 | top |  |
| 13 | Shadowcraft Cap (16707) | 50.1 |  |  | 3.0 | 53.2 | 55.9 | 53.1 | 74.8 | 14.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Bone Ring Helm (14539) | 60.9 |  |  |  | 60.9 | 65.7 | 60.9 | 73.5 | 10.6 | top, guide |  |
| 15 | Feralheart Cap (226792) | 50.0 |  |  | 3.0 | 53.0 | 56.2 | 53.0 | 73.5 | 17.6 | top |  |
| 16 | Premier Field Marshal's Lunarhide Helmet (273394) | 55.9 |  |  | 9.8 | 65.7 | 68.5 | 65.6 | 72.1 | 19.8 | top |  |
| 17 | Premier Field Marshal's Dreamhide Helmet (273402) | 53.2 |  |  | 9.8 | 63.0 | 65.5 | 62.9 | 69.4 | 19.4 | top |  |
| 18 | Mask of the Unforgiven (13404) | 48.4 |  |  |  | 48.4 | 68.2 | 48.5 | 60.1 | 9.2 | top, guide |  |
| 19 | Ghostshroud (11925) | 47.4 |  |  |  | 47.4 | 50.0 | 47.3 | 67.8 | 11.4 | top |  |
| 20 | Supreme Crown of the Champion (15439, suffix 990575) | 54.0 |  |  |  | 54.0 | 58.9 | 53.9 | 63.9 | 9.4 | top |  |
| 20 | Supreme Crown of the Monkey (15439, suffix 638) | 46.5 |  |  |  | 46.5 | 48.9 | 46.4 | 66.9 | 9.6 | top |  |
| 21 | Felhide Cap (18325) | 43.9 |  |  |  | 43.9 | 46.2 | 43.8 | 66.1 | 9.9 | top |  |
| 22 | Premier Beasthide Shroud (272733) | 51.0 |  |  | 3.8 | 54.8 | 57.5 | 54.7 | 65.7 | 14.9 | top |  |
| 23 | Adventurer's Bandana of the Champion (10261, suffix 990575) | 53.7 |  |  |  | 53.7 | 58.6 | 53.7 | 63.6 | 9.3 | top |  |
| 24 | Mighty Helmet of the Champion (10150, suffix 990575) | 53.6 |  |  |  | 53.6 | 58.5 | 53.6 | 63.4 | 9.3 | top |  |
| 25 | Grand Crown of the Champion (15193, suffix 990575) | 53.6 |  |  |  | 53.6 | 58.5 | 53.6 | 63.4 | 9.3 | top |  |
| 26 | Nightshade Helmet of the Champion (10226, suffix 990575) | 53.3 |  |  |  | 53.3 | 58.3 | 53.3 | 63.1 | 9.2 | top |  |
| 28 | Grovekeeper Cowl (280998) | 49.8 |  |  | 0.1 | 49.8 | 59.4 | 49.8 | 55.4 | 8.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 29 | Tattered Leather Hood (18698) | 46.0 |  |  |  | 46.0 | 56.0 | 45.9 | 59.0 | 8.9 | guide |  |
| 30 | Helm of Fire (8348) | 35.2 | 4.2 |  |  | 39.5 | 41.2 | 39.4 | 57.9 | 12.0 | top |  |
| 41 | Grovekeeper Cover (280977) | 47.0 |  |  |  | 47.0 | 48.7 | 46.9 | 52.5 | 8.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 48 | Premier Lunarhide Headguard (272669) | 41.2 |  |  | 3.3 | 44.5 | 46.4 | 44.4 | 49.8 | 10.9 | set partner |  |
| 49 | Premier Dreamhide Headguard (273374) | 41.2 |  |  | 3.3 | 44.5 | 46.4 | 44.4 | 49.8 | 10.8 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 50 | Stormrage Cover (16900) | 42.1 |  |  |  | 42.1 | 43.7 | 42.0 | 49.6 | 9.0 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Eye of Rend (12587) | 39.6 |  |  |  | 39.6 | 45.8 | 39.7 | 47.8 | 12.5 | top |  |
| 52 | Feralheart Headdress (226786) | 36.1 |  |  | 3.0 | 39.1 | 40.7 | 39.1 | 46.8 | 12.2 | top |  |
| 53 | Feralheart Cowl (226773) | 35.2 |  |  | 3.0 | 38.2 | 39.8 | 38.2 | 45.9 | 12.0 | top |  |
| 56 | Defias Enforcer's Mask (287019) | 29.4 |  |  |  | 29.4 | 37.6 | 29.3 | 43.2 | 10.9 | guide: set not in the sim |  |
| 68 | Wildheart Cowl (16720) | 28.2 |  |  | 3.0 | 31.2 | 32.2 | 31.2 | 37.0 | 9.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Dreadmist Mask (16698) | 22.7 |  |  | 3.0 | 25.8 | 26.9 | 25.7 | 28.5 | 7.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Devout Crown (16693) | 20.9 |  |  | 3.0 | 24.0 | 25.0 | 23.9 | 26.7 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Magister's Crown (16686) | 18.2 |  |  | 3.0 | 21.3 | 22.1 | 21.2 | 24.1 | 6.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | The Postmaster's Band (13390) | 18.1 |  |  | 0.0 | 18.1 | 18.9 | 18.1 | 20.9 | 3.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 131 | Twilight Cultist Cowl (20408) | 8.1 |  |  |  | 8.1 | 8.1 | 8.1 | 10.8 | 2.0 | unvalued: set not in the sim |  |
| 139 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (39 of 623 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evil Eye Pendant (18381) | 29.7 |  |  |  | 29.7 | 34.1 | 29.7 | 47.1 | 3.5 | top, guide |  |
| 2 | Oath of Elune (278538) | 29.5 |  |  |  | 29.5 | 45.6 | 29.5 | 38.3 | 4.9 | top |  |
| 3 | Medallion of Grand Marshal Morris (13091) | 34.9 |  |  |  | 34.9 | 40.6 | 34.9 | 42.6 | 2.4 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 22.9 |  |  |  | 22.9 | 25.0 | 22.9 | 37.9 | 5.9 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 23.5 |  |  |  | 23.5 | 36.7 | 23.5 | 27.2 | 2.1 | top, guide |  |
| 6 | Talisman of Evasion (13177) | 19.9 |  |  |  | 19.9 | 35.5 | 19.9 | 36.3 | 2.9 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 23.8 |  |  |  | 23.8 | 34.2 | 23.7 | 36.3 | 6.9 | top |  |
| 8 | Hunter's Trophy (278980) | 17.9 |  |  |  | 17.9 | 31.6 | 17.9 | 27.3 | 3.5 | top, current | yes |
| 9 | Locket of Forbidden Love (279498) | 12.0 |  |  |  | 12.0 | 20.2 | 12.0 | 31.1 | 8.5 | top |  |
| 10 | Sentinel's Medallion (19538) | 18.7 |  |  |  | 18.7 | 20.3 | 18.7 | 30.5 | 3.7 | top |  |
| 11 | Mark of Captivity (287024) | 25.3 |  |  |  | 25.3 | 28.9 | 25.3 | 29.0 | 3.2 | top |  |
| 12 | Verek's Collar (11755) | 13.5 |  |  |  | 13.5 | 27.7 | 13.5 | 21.0 | 3.0 | top |  |
| 13 | Skywarden Pendant (278298) | 15.1 |  |  |  | 15.1 | 24.1 | 15.1 | 26.1 | 4.1 | top |  |
| 14 | Artifact Seeker's Pendant (277202) | 19.3 |  |  |  | 19.3 | 21.0 | 19.2 | 25.4 | 4.5 | top |  |
| 15 | Prismatic Pendant of the Defender (12048, suffix 990423) | 22.3 |  |  |  | 22.3 | 25.2 | 22.3 | 25.2 | 2.1 | top |  |
| 15 | Prismatic Pendant of the Tiger (12048, suffix 697) | 8.7 |  |  |  | 8.7 | 9.6 | 8.7 | 17.5 | 3.4 | top |  |
| 16 | Sentinel's Medallion (19539) | 15.0 |  |  |  | 15.0 | 16.2 | 15.0 | 24.4 | 2.9 | top |  |
| 17 | Vermilion Necklace of the Defender (12027, suffix 990424) | 21.4 |  |  |  | 21.4 | 24.2 | 21.4 | 24.3 | 2.0 | top |  |
| 18 | Granite Necklace of the Defender (12036, suffix 990424) | 21.4 |  |  |  | 21.4 | 24.2 | 21.4 | 24.3 | 2.0 | top |  |
| 19 | Jungle Necklace of the Defender (12046, suffix 990424) | 21.4 |  |  |  | 21.4 | 24.2 | 21.4 | 24.3 | 2.0 | top |  |
| 20 | Sunprism Pendant (20649) | 14.1 |  |  |  | 14.1 | 15.2 | 14.1 | 23.5 | 2.8 | top |  |
| 21 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 20.5 |  |  |  | 20.5 | 23.3 | 20.5 | 23.4 | 1.8 | top |  |
| 22 | Obsidian Pendant of the Defender (12035, suffix 990244) | 20.5 |  |  |  | 20.5 | 23.3 | 20.5 | 23.4 | 1.8 | top |  |
| 23 | Swamp Pendant of the Defender (12045, suffix 990244) | 20.5 |  |  |  | 20.5 | 23.3 | 20.5 | 23.4 | 1.8 | top |  |
| 24 | Onyxia Tooth Pendant (18404) | 14.1 |  |  |  | 14.1 | 23.2 | 14.2 | 21.2 | 4.5 | top |  |
| 25 | Selenium Chain of the Defender (12025, suffix 990245) | 19.6 |  |  |  | 19.6 | 22.3 | 19.6 | 22.5 | 1.7 | top |  |
| 26 | Marble Necklace of the Defender (12034, suffix 990245) | 19.6 |  |  |  | 19.6 | 22.3 | 19.6 | 22.5 | 1.7 | top |  |
| 28 | Gorget of Remorse (278475) | 7.8 |  |  |  | 7.8 | 20.1 | 7.8 | 17.4 | 7.0 | top |  |
| 32 | Drake Tooth Necklace (21531) | 18.2 |  |  |  | 18.2 | 19.0 | 18.2 | 15.4 | 1.3 | top |  |
| 33 | Eskhandar's Collar (18205) | 14.8 |  |  | 0.7 | 15.4 | 17.0 | 15.4 | 16.7 | 6.1 | top |  |
| 35 | Beads of Ogre Might (22150) | 8.2 |  |  |  | 8.2 | 16.7 | 8.2 | 8.1 | 2.8 | guide |  |
| 38 | Shockseed Amulet (278546) | 13.6 |  |  |  | 13.6 | 15.2 | 13.7 | 16.1 | 3.9 | top |  |
| 39 | Whisperchain Amulet (278453) | 14.4 |  |  |  | 14.4 | 15.8 | 14.5 | 15.7 | 4.4 | top |  |
| 40 | Riptide Pendant (278933) | 14.0 |  |  |  | 14.0 | 15.7 | 14.0 | 15.4 | 6.3 | top |  |
| 51 | Will of the Martyr (17044) | 11.3 |  |  |  | 11.3 | 12.4 | 11.2 | 11.0 | 3.5 | top |  |
| 59 | Imperial Jewel (11933) | 9.6 |  |  |  | 9.6 | 10.6 | 9.6 | 9.4 | 3.4 | top |  |
| 67 | Lei of Lilies (1315) | 9.0 |  |  |  | 9.0 | 9.8 | 9.0 | 8.8 | 1.2 | unvalued: unmodelled use |  |
| 83 | Seed of Unreason (278271) | 4.9 |  |  |  | 4.9 | 5.9 | 4.9 | 6.5 | 5.1 | top |  |
| 85 | Mark of Fordring (15411) | 4.2 |  |  |  | 4.2 | 5.0 | 4.2 | 5.7 | 4.2 | top |  |

## shoulder (41 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 79.9 |  |  | 15.1 | 95.0 | 102.2 | 94.9 | 115.2 | 28.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 81.0 |  |  |  | 81.0 | 89.5 | 81.0 | 104.3 | 12.9 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 69.0 |  |  | 15.1 | 84.1 | 90.3 | 84.1 | 100.5 | 26.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 62.6 |  |  |  | 62.6 | 77.1 | 62.5 | 86.8 | 14.9 | top |  |
| 5 | Highlander's Leather Shoulders (20059) | 59.6 |  |  | 2.7 | 62.3 | 65.0 | 62.2 | 82.5 | 15.5 | top |  |
| 6 | Premier Marshal's Beasthide Spaulders (272758) | 57.4 |  |  | 9.8 | 67.2 | 70.1 | 67.1 | 79.5 | 21.8 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 7 | Feralheart Pauldrons (226798) | 60.3 |  |  | 3.0 | 63.3 | 68.1 | 63.3 | 79.0 | 14.0 | top, guide |  |
| 8 | Theramore Pauldrons (271955) | 49.6 |  |  |  | 49.6 | 52.4 | 49.6 | 78.9 | 12.9 | top |  |
| 9 | Highlander's Lizardhide Shoulders (20060) | 55.8 |  |  | 2.7 | 58.5 | 60.9 | 58.4 | 73.9 | 14.6 | top |  |
| 10 | Spaulders of Lost Paths (278421) | 50.0 |  |  |  | 50.0 | 59.9 | 50.0 | 69.4 | 9.8 | top |  |
| 11 | Premier Marshal's Lunarhide Spaulders (273392) | 53.5 |  |  | 9.8 | 63.3 | 65.4 | 63.2 | 69.2 | 18.8 | top |  |
| 12 | Grovekeeper Mantle (280993) | 53.1 |  |  | 0.3 | 53.4 | 56.2 | 53.3 | 66.6 | 12.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Wyrmtongue Shoulders (13358) | 40.9 |  |  |  | 40.9 | 42.9 | 40.9 | 64.7 | 9.2 | top |  |
| 14 | Shadowcraft Spaulders (16708) | 38.7 |  |  | 3.0 | 41.8 | 45.2 | 41.7 | 64.6 | 11.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Twin Fang Mantle (278660) | 46.4 |  |  |  | 46.4 | 52.9 | 46.4 | 63.9 | 12.3 | top |  |
| 16 | Premier Marshal's Dreamhide Spaulders (273400) | 46.1 |  |  | 9.8 | 55.9 | 58.0 | 55.8 | 61.9 | 18.3 | top |  |
| 17 | Spaulders of the Unseen (13116) | 37.2 |  |  |  | 37.2 | 38.9 | 37.1 | 60.1 | 8.6 | top |  |
| 18 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 43.0 |  |  |  | 43.0 | 44.7 | 42.9 | 57.8 | 7.9 | top, guide |  |
| 19 | Golden Mantle of the Dawn (19058) | 43.9 |  |  |  | 43.9 | 46.4 | 43.8 | 57.8 | 10.4 | top |  |
| 20 | Grovekeeper Mantle (273890) | 45.8 |  |  | 0.3 | 46.1 | 48.4 | 46.0 | 57.1 | 10.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 21 | Feralheart Epaulets (226790) | 36.7 |  |  | 3.0 | 39.7 | 41.6 | 39.6 | 54.1 | 13.2 | top |  |
| 24 | Adventurer's Shoulders of the Champion (10263, suffix 990458) | 41.9 |  |  |  | 41.9 | 45.3 | 41.8 | 49.9 | 7.7 | top |  |
| 25 | Supreme Shoulders of the Champion (15441, suffix 990458) | 41.9 |  |  |  | 41.9 | 45.3 | 41.8 | 49.9 | 7.7 | top |  |
| 27 | Premier Beasthide Epaulets (272732) | 39.3 |  |  | 3.8 | 43.0 | 45.1 | 43.0 | 52.1 | 12.7 | top |  |
| 32 | Premier Lunarhide Shoulders (272670) | 39.6 |  |  | 3.3 | 42.9 | 44.4 | 42.9 | 47.9 | 10.2 | top |  |
| 37 | Grovekeeper Shoulderpads (280999) | 38.8 |  |  | 0.1 | 38.8 | 40.7 | 38.8 | 46.1 | 7.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 41 | Grovekeeper Pauldrons (280976) | 39.4 |  |  |  | 39.4 | 40.8 | 39.4 | 44.8 | 7.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Premier Dreamhide Shoulders (273375) | 34.5 |  |  | 3.3 | 37.7 | 39.2 | 37.7 | 42.8 | 9.8 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 46 | Highlander's Epaulets (20061) | 37.3 |  |  | 2.7 | 40.0 | 41.4 | 40.0 | 42.7 | 8.2 | set partner |  |
| 50 | Grovekeeper Shoulderpads (273886) | 33.9 |  |  | 0.1 | 34.0 | 35.6 | 33.9 | 40.6 | 6.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 51 | Stormshroud Shoulders (15058) | 27.0 |  |  | 0.3 | 27.3 | 40.6 | 27.4 | 39.3 | 8.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Truestrike Shoulders (12927) | 27.6 |  |  |  | 27.6 | 40.2 | 27.6 | 33.0 | 7.3 | guide |  |
| 53 | Grovekeeper Pauldrons (273894) | 34.6 |  |  |  | 34.6 | 35.8 | 34.6 | 39.3 | 6.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Feralheart Spaulders (226778) | 27.6 |  |  | 3.0 | 30.6 | 39.1 | 30.6 | 36.3 | 8.9 | set partner |  |
| 59 | Feralheart Mantle (226785) | 28.4 |  |  | 3.0 | 31.4 | 32.4 | 31.4 | 37.0 | 8.9 | set partner |  |
| 64 | Defias Enforcer's Shoulderpads (276741) | 29.8 |  |  |  | 29.8 | 31.3 | 29.7 | 35.2 | 8.5 | unvalued: set not in the sim |  |
| 66 | Wildheart Spaulders (16718) | 24.5 |  |  | 3.0 | 27.5 | 28.3 | 27.5 | 32.8 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Mantle (16701) | 20.9 |  |  | 3.0 | 24.0 | 25.0 | 23.9 | 26.4 | 6.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Magister's Mantle (16689) | 13.7 |  |  | 3.0 | 16.7 | 17.2 | 16.7 | 19.4 | 6.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Devout Mantle (16695) | 11.9 |  |  | 3.0 | 14.9 | 15.3 | 14.9 | 17.6 | 5.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Twilight Cultist Mantle (20406) | 7.5 |  |  |  | 7.5 | 7.5 | 7.5 | 10.0 | 1.8 | unvalued: set not in the sim |  |

## back (39 of 1478 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Regent's Veil (278550) | 38.3 |  |  |  | 38.3 | 49.8 | 38.4 | 43.3 | 6.1 | top, current | yes |
| 2 | Cloak of the Verdant Conclave (278446) | 26.5 |  |  |  | 26.5 | 41.3 | 26.5 | 48.4 | 9.2 | top |  |
| 3 | Redoubt Cloak (18495) | 39.4 |  |  |  | 39.4 | 44.1 | 39.3 | 46.5 | 4.3 | top, guide |  |
| 4 | Omenfur Pelt (278962) | 27.3 |  |  |  | 27.3 | 38.9 | 27.3 | 43.6 | 5.9 | top, guide |  |
| 5 | Cloak of Warding (18413) | 37.5 |  |  |  | 37.5 | 40.1 | 37.5 | 43.1 | 3.5 | top, guide |  |
| 6 | Phantom Commander Cloak (278259) | 22.3 |  |  |  | 22.3 | 23.7 | 22.2 | 42.9 | 6.1 | top |  |
| 7 | Shifting Cloak (18511) | 22.0 |  |  |  | 22.0 | 35.5 | 22.0 | 42.8 | 5.9 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 24.3 |  |  |  | 24.3 | 25.8 | 24.2 | 38.8 | 5.1 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 29.8 |  |  |  | 29.8 | 31.4 | 29.7 | 37.7 | 5.9 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 26.2 |  |  |  | 26.2 | 28.0 | 26.1 | 36.8 | 6.7 | top |  |
| 11 | Stalwart Cloak (272415) | 27.0 |  |  |  | 27.0 | 35.6 | 27.0 | 28.6 | 3.9 | top, guide |  |
| 12 | Cloak of the Unerring (278412) | 25.0 |  |  |  | 25.0 | 34.4 | 25.0 | 32.7 | 7.0 | top |  |
| 13 | Bloodmoon Cloak (12967) | 29.8 |  |  |  | 29.8 | 32.6 | 29.7 | 33.7 | 4.0 | top |  |
| 14 | Predator's Shroud (287044) | 24.8 |  |  |  | 24.8 | 26.5 | 24.8 | 33.6 | 5.4 | top |  |
| 15 | The Emperor's New Cape (11930) | 25.2 |  |  |  | 25.2 | 26.8 | 25.2 | 33.1 | 4.6 | top |  |
| 16 | Blisterbane Wrap (12552) | 17.7 |  |  |  | 17.7 | 18.7 | 17.6 | 31.3 | 4.3 | top |  |
| 17 | Hide of Mongress (284197) | 25.9 |  |  |  | 25.9 | 29.1 | 25.9 | 31.1 | 2.8 | top |  |
| 18 | Master's Cloak of the Defender (10249, suffix 990424) | 26.4 |  |  |  | 26.4 | 29.3 | 26.4 | 31.0 | 3.2 | top |  |
| 19 | Adventurer's Cape of the Defender (10258, suffix 990424) | 26.4 |  |  |  | 26.4 | 29.3 | 26.4 | 31.0 | 3.2 | top |  |
| 20 | Masterwork Cape of the Defender (10267, suffix 990424) | 26.4 |  |  |  | 26.4 | 29.3 | 26.4 | 31.0 | 3.2 | top |  |
| 21 | Supreme Cape of the Defender (15437, suffix 990424) | 26.4 |  |  |  | 26.4 | 29.3 | 26.4 | 31.0 | 3.2 | top |  |
| 22 | Cape of the Black Baron (13340) | 17.0 |  |  |  | 17.0 | 18.1 | 16.9 | 30.9 | 5.4 | top |  |
| 23 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 25.4 |  |  |  | 25.4 | 28.2 | 25.4 | 29.9 | 3.0 | top |  |
| 24 | Mighty Cloak of the Defender (10148, suffix 990244) | 25.4 |  |  |  | 25.4 | 28.2 | 25.4 | 29.9 | 3.0 | top |  |
| 25 | Mercurial Cloak of the Defender (10159, suffix 990244) | 25.4 |  |  |  | 25.4 | 28.2 | 25.4 | 29.9 | 3.0 | top |  |
| 26 | Eternal Cloak of the Defender (14331, suffix 990244) | 25.4 |  |  |  | 25.4 | 28.2 | 25.4 | 29.9 | 3.0 | top |  |
| 31 | Eskhandar's Pelt (18204) | 19.1 |  |  | 0.7 | 19.7 | 28.7 | 19.8 | 23.2 | 7.1 | top |  |
| 38 | Premier Sergeant's Cape (272589) | 26.9 |  |  |  | 26.9 | 28.1 | 26.9 | 28.4 | 3.8 | top |  |
| 39 | Premier Sergeant's Cape (272699) | 26.9 |  |  |  | 26.9 | 28.1 | 26.9 | 28.4 | 3.8 | top |  |
| 45 | Cloak of the Honor Guard (20073) | 22.1 |  |  |  | 22.1 | 23.7 | 22.1 | 28.0 | 6.3 | top |  |
| 48 | Stoneshield Cloak (12551) | 26.1 |  |  |  | 26.1 | 26.5 | 26.1 | 27.5 | 3.2 | top |  |
| 51 | Drape of the Black Thorn (278215) | 23.4 |  |  |  | 23.4 | 25.3 | 23.4 | 26.9 | 7.7 | top |  |
| 52 | Fel Cape (279269) | 23.2 |  |  |  | 23.2 | 24.7 | 23.2 | 26.6 | 5.8 | top |  |
| 53 | Phantasmal Cloak (18689) | 24.8 |  |  |  | 24.8 | 25.9 | 24.7 | 26.3 | 5.2 | top |  |
| 65 | Howler's Furs (272414) | 15.3 |  |  |  | 15.3 | 24.0 | 15.3 | 17.2 | 4.6 | guide |  |
| 72 | Drape of the Black March (278917) | 17.7 |  |  |  | 17.7 | 18.9 | 17.8 | 22.3 | 6.2 | top |  |
| 76 | Chromatic Cloak (18509) | 18.0 |  |  |  | 18.0 | 19.2 | 18.0 | 21.4 | 5.7 | top |  |
| 79 | Horseman's Unyielding Shroud (284100) | 19.4 |  |  |  | 19.4 | 20.8 | 19.4 | 21.0 | 5.0 | top |  |
| 92 | Shroud of Domination (22337) | 15.7 |  |  |  | 15.7 | 16.9 | 15.7 | 17.5 | 5.2 | top |  |

## chest (44 of 1843 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Armor (280988) | 93.9 |  |  | 15.1 | 109.0 | 116.7 | 109.0 | 133.0 | 31.9 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Dreambound Husk (278429) | 94.6 |  |  |  | 94.6 | 104.1 | 94.5 | 123.1 | 18.7 | top |  |
| 3 | Feralheart Armor (226804) | 87.3 |  |  | 3.0 | 90.4 | 96.3 | 90.3 | 111.1 | 19.0 | top, guide |  |
| 4 | Tunic of the Restless (278449) | 65.7 |  |  |  | 65.7 | 78.9 | 65.7 | 99.1 | 14.8 | top |  |
| 5 | Grovekeeper Leathers (280994) | 71.8 |  |  | 0.3 | 72.1 | 75.8 | 72.0 | 97.1 | 17.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Breastplate of Bloodthirst (12757) | 64.1 |  |  |  | 64.1 | 75.4 | 64.0 | 95.0 | 16.1 | top |  |
| 7 | Scarletfang Vest (278935) | 43.6 |  |  |  | 43.6 | 68.0 | 43.6 | 92.6 | 15.4 | top |  |
| 8 | Songbird Blouse (13378) | 69.8 |  |  |  | 69.8 | 76.1 | 69.8 | 89.9 | 12.9 | top, guide |  |
| 9 | Dawn Armor (252483) | 50.4 |  |  |  | 50.4 | 60.5 | 50.4 | 89.5 | 14.4 | top |  |
| 10 | Premier Field Marshal's Beasthide Breastplate (272761) | 66.9 |  |  | 9.8 | 76.6 | 80.3 | 76.6 | 86.5 | 25.8 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 11 | Hyena Hide Jerkin (18478) | 61.3 |  |  |  | 61.3 | 66.7 | 61.2 | 85.1 | 10.0 | top |  |
| 12 | Ghansurok Hide Tunic (275708) | 57.8 |  |  |  | 57.8 | 60.2 | 57.7 | 83.7 | 11.3 | top |  |
| 13 | Vest of the Lightless Sky (278509) | 57.7 |  |  |  | 57.7 | 68.8 | 57.7 | 82.6 | 18.3 | top |  |
| 14 | Shadowcraft Tunic (16721) | 51.3 |  |  | 3.0 | 54.3 | 62.9 | 54.3 | 82.4 | 14.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Premier Field Marshal's Lunarhide Breastplate (273395) | 61.2 |  |  | 9.8 | 71.0 | 74.0 | 70.9 | 80.9 | 23.3 | top |  |
| 16 | Feralheart Tunic (226795) | 53.7 |  |  | 3.0 | 56.7 | 59.8 | 56.7 | 77.9 | 18.4 | top |  |
| 17 | Premier Field Marshal's Dreamhide Breastplate (273403) | 58.8 |  |  | 9.8 | 68.5 | 71.1 | 68.5 | 76.8 | 20.8 | top |  |
| 18 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 59.3 |  |  |  | 59.3 | 64.3 | 59.2 | 70.6 | 10.7 | top |  |
| 18 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 50.7 |  |  |  | 50.7 | 53.2 | 50.7 | 72.6 | 10.7 | top |  |
| 19 | Supreme Breastplate of the Champion (15442, suffix 990595) | 59.3 |  |  |  | 59.3 | 64.3 | 59.2 | 70.6 | 10.7 | top |  |
| 19 | Supreme Breastplate of the Monkey (15442, suffix 638) | 50.7 |  |  |  | 50.7 | 53.2 | 50.7 | 72.6 | 10.7 | top |  |
| 20 | Mighty Tunic of the Champion (10151, suffix 990575) | 58.0 |  |  |  | 58.0 | 62.9 | 57.9 | 69.3 | 10.3 | top |  |
| 20 | Mighty Tunic of the Monkey (10151, suffix 638) | 50.5 |  |  |  | 50.5 | 52.9 | 50.4 | 72.2 | 10.6 | top |  |
| 21 | Defias Enforcer's Chest (287020) | 46.5 |  |  |  | 46.5 | 49.0 | 46.4 | 70.5 | 12.2 | top, unvalued: set not in the sim |  |
| 24 | Nightshade Tunic of the Champion (10220, suffix 990575) | 57.6 |  |  |  | 57.6 | 62.5 | 57.5 | 68.7 | 10.2 | top |  |
| 26 | Grand Breastplate of the Champion (15195, suffix 990575) | 57.3 |  |  |  | 57.3 | 62.3 | 57.3 | 68.4 | 10.2 | top |  |
| 27 | Peerless Armor of the Champion (15433, suffix 990575) | 57.1 |  |  |  | 57.1 | 62.0 | 57.0 | 68.1 | 10.1 | top |  |
| 28 | Timbermaw Tunic (252484) | 43.2 |  |  |  | 43.2 | 45.7 | 43.1 | 67.1 | 16.5 | top, guide |  |
| 30 | Grovekeeper Vest (281000) | 53.7 |  |  | 0.1 | 53.7 | 65.5 | 53.7 | 61.2 | 10.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 34 | Feralheart Embrace (226783) | 52.8 |  |  | 3.0 | 55.8 | 57.1 | 55.8 | 63.2 | 12.1 | set partner |  |
| 38 | Grovekeeper Chestguard (280974) | 54.4 |  |  |  | 54.4 | 56.3 | 54.4 | 61.9 | 10.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 41 | Premier Beasthide Tunic (272730) | 48.2 |  |  | 3.8 | 51.9 | 54.4 | 51.9 | 59.4 | 15.3 | top |  |
| 44 | Premier Lunarhide Tunic (273371) | 46.5 |  |  | 3.3 | 49.7 | 51.8 | 49.7 | 57.2 | 13.0 | top |  |
| 47 | Premier Dreamhide Tunic (273380) | 45.3 |  |  | 3.3 | 48.6 | 50.5 | 48.5 | 55.3 | 11.9 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 50 | Feralheart Vest (226776) | 38.4 |  |  | 3.0 | 41.5 | 43.4 | 41.4 | 51.4 | 11.2 | set partner |  |
| 56 | Tombstone Breastplate (13944) | 39.7 |  |  |  | 39.7 | 41.8 | 39.7 | 50.0 | 13.5 | top |  |
| 59 | Cadaverous Armor (14637) | 34.4 |  |  | 0.6 | 35.0 | 42.7 | 35.0 | 44.8 | 12.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 60 | Wildheart Vest (16706) | 34.5 |  |  | 3.0 | 37.5 | 38.5 | 37.4 | 44.8 | 10.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Stormshroud Armor (15056) | 23.2 |  |  | 0.3 | 23.5 | 36.4 | 23.6 | 38.9 | 10.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 92 | Dreadmist Robe (16700) | 29.2 |  |  | 3.0 | 32.2 | 34.0 | 32.2 | 36.8 | 8.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Robe (16690) | 23.3 |  |  | 3.0 | 26.3 | 27.3 | 26.2 | 29.8 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | The Postmaster's Tunic (13388) | 23.0 |  |  | 0.0 | 23.0 | 24.0 | 23.0 | 26.5 | 4.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 134 | Magister's Robes (16688) | 19.6 |  |  | 3.0 | 22.7 | 23.4 | 22.6 | 26.3 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Twilight Cultist Robe (20407) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | 13.2 | 2.5 | unvalued: set not in the sim |  |

## wrist (35 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Bindings (278300) | 39.9 |  |  |  | 39.9 | 50.3 | 39.8 | 55.9 | 9.5 | top |  |
| 2 | Nightwarden Bindings (278977) | 33.6 |  |  |  | 33.6 | 46.9 | 33.6 | 52.6 | 7.5 | top, current | yes |
| 3 | Magistrate's Cuffs (18726) | 43.0 |  |  |  | 43.0 | 47.7 | 43.0 | 51.3 | 5.2 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 32.3 |  |  |  | 32.3 | 34.3 | 32.3 | 51.0 | 8.6 | top |  |
| 5 | Feralheart Wristguards (226796) | 37.7 |  |  | 3.0 | 40.7 | 44.0 | 40.7 | 50.1 | 10.1 | top, guide |  |
| 6 | Bands of the Abyss (278435) | 31.0 |  |  |  | 31.0 | 32.8 | 30.9 | 48.3 | 7.8 | top |  |
| 7 | Stillwind's Bindings (278502) | 32.3 |  |  |  | 32.3 | 41.5 | 32.3 | 48.2 | 7.0 | top |  |
| 8 | Premier Knight-Captain's Beasthide Bracers (272754) | 37.0 |  |  |  | 37.0 | 39.3 | 37.0 | 46.0 | 8.5 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 28.4 |  |  |  | 28.4 | 30.1 | 28.4 | 45.0 | 7.5 | top |  |
| 10 | Destructive Bindings (278948) | 31.2 |  |  |  | 31.2 | 40.4 | 31.3 | 44.8 | 9.1 | top |  |
| 11 | Shadowcraft Bracers (16710) | 25.2 |  |  | 3.0 | 28.2 | 29.5 | 28.2 | 43.1 | 8.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Malefic Bracers (18700) | 33.3 |  |  |  | 33.3 | 35.9 | 33.3 | 42.5 | 5.5 | top, guide |  |
| 13 | Yeti Hide Bracers (19113) | 28.9 |  |  |  | 28.9 | 30.5 | 28.8 | 38.3 | 6.6 | top |  |
| 14 | Feralheart Bands (226788) | 25.1 |  |  | 3.0 | 28.1 | 29.6 | 28.1 | 37.7 | 9.6 | top |  |
| 15 | Deepfury Bracers (13120) | 22.8 |  |  |  | 22.8 | 24.1 | 22.8 | 37.7 | 5.8 | top |  |
| 16 | Wristguards of Renown (22204) | 26.5 |  |  |  | 26.5 | 28.0 | 26.4 | 37.4 | 6.7 | top |  |
| 17 | Bracers of the Eclipse (18375) | 26.2 |  |  |  | 26.2 | 27.7 | 26.1 | 37.2 | 6.9 | top |  |
| 18 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 24.7 |  |  |  | 24.7 | 26.0 | 24.6 | 35.5 | 5.1 | top |  |
| 19 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 28.2 |  |  |  | 28.2 | 30.8 | 28.2 | 33.3 | 4.9 | top |  |
| 19 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 24.3 |  |  |  | 24.3 | 25.6 | 24.2 | 35.0 | 5.0 | top |  |
| 20 | Premier Knight-Captain's Lunarhide Bracers (273389) | 31.5 |  |  |  | 31.5 | 33.1 | 31.5 | 34.9 | 5.6 | top |  |
| 21 | Premier Knight-Captain's Dreamhide Bracers (273397) | 30.6 |  |  |  | 30.6 | 32.2 | 30.6 | 34.1 | 5.5 | top |  |
| 23 | Mighty Armsplints of the Champion (10147, suffix 990421) | 28.1 |  |  |  | 28.1 | 30.7 | 28.1 | 33.1 | 4.9 | top |  |
| 24 | Supreme Bracers of the Champion (15436, suffix 990421) | 28.1 |  |  |  | 28.1 | 30.7 | 28.1 | 33.1 | 4.9 | top |  |
| 26 | Chillhide Bracers (13537) | 27.3 |  |  |  | 27.3 | 29.9 | 27.3 | 33.5 | 3.8 | top |  |
| 27 | Premier Beasthide Armsplints (272707) | 26.8 |  |  |  | 26.8 | 28.3 | 26.8 | 32.9 | 6.0 | top |  |
| 32 | Blackmist Armguards (12966) | 22.9 |  |  |  | 22.9 | 31.6 | 22.9 | 25.9 | 5.3 | top, guide |  |
| 37 | Rootsilk Cuffs (279511) | 28.8 |  |  |  | 28.8 | 29.8 | 28.8 | 30.3 | 3.9 | top |  |
| 38 | Elven Chain Wristguards (269501) | 28.9 |  |  |  | 28.9 | 29.6 | 28.9 | 30.0 | 3.5 | top |  |
| 51 | Feralheart Wraps (226775) | 17.4 |  |  | 3.0 | 20.5 | 21.1 | 20.4 | 23.7 | 6.6 | top |  |
| 52 | Feralheart Bindings (226782) | 17.4 |  |  | 3.0 | 20.4 | 21.1 | 20.4 | 23.7 | 6.6 | top |  |
| 72 | Dreadmist Bracers (16703) | 13.6 |  |  | 3.0 | 16.6 | 17.3 | 16.6 | 17.9 | 5.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Wildheart Bracers (16714) | 10.0 |  |  | 3.0 | 13.0 | 13.2 | 12.9 | 16.0 | 6.2 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Devout Bracers (16697) | 10.9 |  |  | 3.0 | 13.9 | 14.4 | 13.9 | 15.2 | 5.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Magister's Bindings (16683) | 9.7 |  |  | 3.0 | 12.7 | 13.4 | 12.7 | 14.9 | 5.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (40 of 1178 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Gauntlets (280991) | 61.4 |  |  | 15.1 | 76.5 | 90.3 | 76.4 | 97.5 | 28.6 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Grovekeeper Gauntlets (273897) | 51.4 |  |  | 15.1 | 66.5 | 77.7 | 66.4 | 83.7 | 26.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Mooncrusher Handguards (278924) | 61.3 |  |  |  | 61.3 | 74.6 | 61.2 | 82.6 | 13.9 | top |  |
| 4 | Talons of the Iron Raven (279503) | 44.6 |  |  |  | 44.6 | 63.0 | 44.5 | 81.6 | 16.3 | top |  |
| 5 | Gloves of Bitter Service (278464) | 57.0 |  |  |  | 57.0 | 77.4 | 57.0 | 77.5 | 12.6 | top |  |
| 6 | Premier Lieutenant Commander's Beasthide Gauntlets (272757) | 54.2 |  |  | 9.8 | 63.9 | 66.9 | 63.8 | 76.8 | 21.7 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 7 | Theramore Gloves (271948) | 48.6 |  |  |  | 48.6 | 51.5 | 48.5 | 75.1 | 11.9 | top |  |
| 8 | Feralheart Grips (226802) | 51.4 |  |  | 3.0 | 54.4 | 71.9 | 54.4 | 75.1 | 13.0 | top, guide |  |
| 9 | Gloves of Stolen Divinity (280209) | 46.7 |  |  |  | 46.7 | 49.6 | 46.6 | 71.3 | 13.7 | top |  |
| 10 | Quickdraw Gloves (18377) | 48.2 |  |  |  | 48.2 | 59.2 | 48.1 | 67.2 | 8.6 | top |  |
| 11 | Grovekeeper Mitts (280997) | 49.6 |  |  | 0.3 | 49.9 | 52.6 | 49.8 | 66.8 | 11.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Godhunter Grips (278390) | 45.6 |  |  |  | 45.6 | 52.2 | 45.6 | 66.1 | 12.1 | top |  |
| 13 | Theramore Gloves (271949) | 41.2 |  |  |  | 41.2 | 43.7 | 41.1 | 64.0 | 10.3 | top |  |
| 14 | Plaguebat Fur Gloves (18744) | 46.1 |  |  |  | 46.1 | 50.0 | 46.1 | 63.8 | 8.2 | top |  |
| 15 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 46.5 |  |  |  | 46.5 | 48.3 | 46.4 | 62.6 | 8.3 | top |  |
| 15 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 46.7 |  |  |  | 46.7 | 48.6 | 46.7 | 62.1 | 8.3 | top, guide |  |
| 16 | Grovekeeper Mitts (273889) | 43.5 |  |  | 0.3 | 43.8 | 46.2 | 43.7 | 58.6 | 10.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Vaelorian's Clutches (278264) | 39.0 |  |  |  | 39.0 | 41.1 | 38.9 | 57.8 | 9.8 | top |  |
| 18 | Premier Lieutenant Commander's Lunarhide Gauntlets (273391) | 42.8 |  |  | 9.8 | 52.5 | 54.7 | 52.5 | 57.4 | 17.5 | top |  |
| 19 | Premier Lieutenant Commander's Dreamhide Gauntlets (273399) | 40.9 |  |  | 9.8 | 50.7 | 52.7 | 50.7 | 55.7 | 17.2 | top |  |
| 20 | Stonebark Gauntlets (18344) | 40.5 |  |  |  | 40.5 | 42.2 | 40.4 | 54.0 | 7.1 | top |  |
| 21 | Shadowcraft Gloves (16712) | 33.0 |  |  | 3.0 | 36.1 | 37.9 | 36.0 | 51.5 | 11.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Premier Beasthide Gloves (272709) | 37.2 |  |  | 3.8 | 41.0 | 43.1 | 40.9 | 49.9 | 12.2 | top |  |
| 23 | Timbermaw Brawlers (19049) | 34.3 |  |  |  | 34.3 | 36.4 | 34.2 | 49.9 | 10.2 | top |  |
| 24 | Feralheart Fists (226793) | 32.6 |  |  | 3.0 | 35.6 | 37.5 | 35.6 | 49.6 | 11.7 | top |  |
| 26 | Adventurer's Gloves of the Champion (10260, suffix 990458) | 39.3 |  |  |  | 39.3 | 42.8 | 39.3 | 46.4 | 7.1 | top |  |
| 33 | Grovekeeper Handguards (280965) | 39.3 |  |  |  | 39.3 | 41.1 | 39.3 | 45.0 | 8.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Grovekeeper Grips (281003) | 37.0 |  |  | 0.1 | 37.1 | 38.5 | 37.0 | 41.3 | 6.5 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 47 | Grovekeeper Handguards (273893) | 34.8 |  |  |  | 34.8 | 36.4 | 34.8 | 40.1 | 8.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 48 | Premier Lunarhide Gloves (273368) | 32.7 |  |  | 3.3 | 35.9 | 37.5 | 35.9 | 40.0 | 9.2 | set partner |  |
| 56 | Premier Dreamhide Gloves (273377) | 30.9 |  |  | 3.3 | 34.1 | 35.5 | 34.1 | 38.3 | 9.0 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 60 | Grovekeeper Grips (273885) | 32.5 |  |  | 0.1 | 32.6 | 33.8 | 32.6 | 36.3 | 5.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 67 | Cadaverous Gloves (14640) | 28.3 |  |  | 0.6 | 28.9 | 30.2 | 28.8 | 33.2 | 8.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 74 | Feralheart Hands (226777) | 23.9 |  |  | 3.0 | 26.9 | 27.8 | 26.9 | 31.3 | 7.9 | set partner |  |
| 77 | Feralheart Gauntlets (226784) | 23.0 |  |  | 3.0 | 26.0 | 26.8 | 26.0 | 30.4 | 7.8 | set partner |  |
| 78 | Dreadmist Wraps (16705) | 18.6 |  |  | 3.0 | 21.6 | 30.2 | 21.6 | 23.6 | 6.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Stormshroud Gloves (21278) | 16.4 |  |  | 0.3 | 16.8 | 24.9 | 16.8 | 23.0 | 6.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Wildheart Gloves (16717) | 13.5 |  |  | 3.0 | 16.5 | 16.6 | 16.5 | 21.1 | 6.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Gloves (16684) | 14.0 |  |  | 3.0 | 17.0 | 17.6 | 17.0 | 19.0 | 5.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Devout Gloves (16692) | 13.9 |  |  | 3.0 | 17.0 | 17.6 | 17.0 | 19.0 | 5.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 973 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 81.8 |  |  |  | 81.8 | 90.8 | 81.8 | 117.1 | 13.0 | top, current | yes |
| 2 | Feralheart Waistguard (226797) | 57.0 |  |  | 3.0 | 60.0 | 65.8 | 59.9 | 76.7 | 12.8 | top, guide |  |
| 3 | Veilpiercer Girdle (280070) | 55.1 |  |  |  | 55.1 | 61.2 | 55.1 | 72.5 | 7.4 | top |  |
| 4 | Lover's Guile (278965) | 45.3 |  |  |  | 45.3 | 57.2 | 45.3 | 66.8 | 11.2 | top |  |
| 5 | Shifter's Belt (272396) | 41.1 |  |  |  | 41.1 | 43.6 | 41.0 | 64.5 | 10.8 | top, guide |  |
| 6 | Nagmara's Whipping Belt (11866) | 51.1 |  |  |  | 51.1 | 57.0 | 51.1 | 61.7 | 7.2 | top |  |
| 7 | Premier Knight-Captain's Beasthide Waistguard (272756) | 47.9 |  |  |  | 47.9 | 50.9 | 47.9 | 60.3 | 10.9 | top |  |
| 8 | Dinosaur Hide Belt (287040) | 46.9 |  |  |  | 46.9 | 48.8 | 46.8 | 60.1 | 8.0 | top, guide |  |
| 9 | Moonsplitter Cord (278308) | 32.2 |  |  |  | 32.2 | 41.6 | 32.2 | 57.7 | 9.9 | top |  |
| 10 | Belt of the Trickster (22325) | 34.9 |  |  |  | 34.9 | 36.7 | 34.8 | 56.4 | 7.8 | top |  |
| 11 | Frostbite Girdle (14502) | 36.4 |  |  |  | 36.4 | 38.4 | 36.3 | 52.2 | 7.9 | top |  |
| 12 | Cloudrunner Girdle (13252) | 35.7 |  |  |  | 35.7 | 36.9 | 35.7 | 50.8 | 8.4 | top, guide |  |
| 13 | Vosh'gajin's Strand (13962) | 34.7 |  |  |  | 34.7 | 50.7 | 34.7 | 50.2 | 7.7 | top |  |
| 14 | Serpentine Sash (13118) | 35.0 |  |  |  | 35.0 | 37.1 | 34.9 | 49.8 | 8.4 | top |  |
| 15 | Shadowcraft Belt (16713) | 31.5 |  |  | 3.0 | 34.5 | 36.3 | 34.5 | 49.5 | 10.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Girdle of Beastial Fury (11686) | 41.1 |  |  |  | 41.1 | 45.7 | 41.1 | 49.4 | 8.5 | top |  |
| 17 | Might of the Timbermaw (19044) | 32.5 |  |  |  | 32.5 | 34.6 | 32.4 | 47.5 | 9.7 | top |  |
| 18 | Adventurer's Belt of the Champion (10259, suffix 990374) | 37.7 |  |  |  | 37.7 | 41.2 | 37.7 | 44.4 | 6.6 | top |  |
| 18 | Adventurer's Belt of the Monkey (10259, suffix 621) | 32.3 |  |  |  | 32.3 | 34.0 | 32.2 | 47.0 | 6.7 | top |  |
| 19 | Supreme Sash of the Champion (15434, suffix 990374) | 37.6 |  |  |  | 37.6 | 41.0 | 37.6 | 44.2 | 6.5 | top |  |
| 19 | Supreme Sash of the Monkey (15434, suffix 621) | 32.1 |  |  |  | 32.1 | 33.9 | 32.1 | 46.8 | 6.7 | top |  |
| 20 | Wicked Leather Belt (15088) | 32.0 |  |  |  | 32.0 | 33.7 | 32.0 | 46.7 | 6.6 | top |  |
| 21 | Hivethrasher's Girdle (275614) | 37.9 |  |  |  | 37.9 | 39.8 | 37.8 | 46.5 | 6.7 | top, guide |  |
| 22 | Feralheart Girdle (226789) | 31.2 |  |  | 3.0 | 34.3 | 41.3 | 34.2 | 46.4 | 11.0 | top, guide |  |
| 23 | Stormpike Leather Girdle (19093) | 34.0 |  |  |  | 34.0 | 36.0 | 34.0 | 45.8 | 8.3 | top |  |
| 24 | Flamescarred Girdle (13526) | 37.8 |  |  |  | 37.8 | 41.3 | 37.7 | 45.6 | 5.4 | top |  |
| 25 | Premier Knight-Captain's Lunarhide Waistguard (273390) | 41.1 |  |  |  | 41.1 | 43.2 | 41.0 | 45.4 | 7.3 | top |  |
| 26 | Mighty Girdle of the Champion (10145, suffix 990438) | 36.4 |  |  |  | 36.4 | 39.8 | 36.4 | 43.0 | 6.4 | top |  |
| 27 | Nightshade Girdle of the Champion (10221, suffix 990438) | 36.2 |  |  |  | 36.2 | 39.5 | 36.2 | 42.6 | 6.3 | top |  |
| 28 | Premier Knight-Captain's Dreamhide Waistguard (273398) | 39.3 |  |  |  | 39.3 | 41.2 | 39.2 | 43.6 | 7.0 | top |  |
| 29 | Premier Beasthide Girdle (272711) | 35.1 |  |  |  | 35.1 | 37.1 | 35.0 | 43.5 | 8.1 | top |  |
| 38 | Winterhide Cinch (278616) | 25.1 |  |  |  | 25.1 | 32.7 | 25.1 | 39.2 | 11.7 | top |  |
| 41 | Highlander's Leather Girdle (20045) | 30.0 |  |  | 2.7 | 32.7 | 34.2 | 32.7 | 38.3 | 12.0 | top |  |
| 43 | Bramblewood Belt (22761) | 35.5 |  |  |  | 35.5 | 36.7 | 35.4 | 37.8 | 5.4 | top |  |
| 47 | Highlander's Lizardhide Girdle (20046) | 27.6 |  |  | 2.7 | 30.2 | 31.2 | 30.2 | 35.8 | 9.6 | top |  |
| 57 | Feralheart Sash (226772) | 24.5 |  |  | 3.0 | 27.5 | 28.7 | 27.5 | 33.2 | 9.9 | top |  |
| 58 | Cadaverous Belt (14636) | 25.1 |  |  | 0.6 | 25.7 | 33.2 | 25.7 | 32.2 | 8.5 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 60 | Highlander's Cloth Girdle (20047) | 25.4 |  |  | 2.7 | 28.1 | 29.0 | 28.1 | 31.5 | 8.2 | top |  |
| 61 | Feralheart Cord (226780) | 24.0 |  |  | 3.0 | 27.0 | 28.0 | 27.0 | 31.2 | 7.8 | set partner |  |
| 72 | Wildheart Belt (16716) | 20.1 |  |  | 3.0 | 23.2 | 23.9 | 23.1 | 27.0 | 7.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Belt (16702) | 14.9 |  |  | 3.0 | 17.9 | 18.7 | 17.9 | 20.0 | 5.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Belt (16685) | 11.2 |  |  | 3.0 | 14.3 | 14.9 | 14.2 | 16.5 | 5.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Belt (16696) | 9.6 |  |  | 3.0 | 12.6 | 12.9 | 12.6 | 14.5 | 5.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (42 of 1323 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 91.6 |  |  | 15.1 | 106.7 | 114.6 | 106.6 | 133.5 | 32.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Grovekeeper Leggings (273896) | 78.8 |  |  | 15.1 | 93.9 | 100.7 | 93.8 | 116.6 | 29.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Greatbear Legguards (278958) | 80.4 |  |  |  | 80.4 | 95.3 | 80.3 | 115.2 | 17.9 | top, guide |  |
| 4 | Leggings of Forgotten Duty (278248) | 84.3 |  |  |  | 84.3 | 97.3 | 84.3 | 106.7 | 15.6 | top |  |
| 5 | Feralheart Legguards (226799) | 82.7 |  |  | 3.0 | 85.7 | 93.7 | 85.7 | 106.2 | 17.3 | top, guide |  |
| 6 | Sentinel's Leather Pants (22749) | 73.3 |  |  |  | 73.3 | 77.2 | 73.2 | 104.0 | 16.1 | top |  |
| 7 | Nightsaber Leggings (279488) | 68.2 |  |  |  | 68.2 | 79.5 | 68.1 | 97.8 | 14.0 | top |  |
| 8 | Dusksong Dungarees (278294) | 55.4 |  |  |  | 55.4 | 65.9 | 55.3 | 95.9 | 18.3 | top |  |
| 9 | Premier Marshal's Beasthide Legguards (272759) | 62.8 |  |  | 9.8 | 72.6 | 89.3 | 72.5 | 94.2 | 25.3 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 10 | Leggings of Freedom and Sorrow (270115) | 67.2 |  |  |  | 67.2 | 73.6 | 67.2 | 91.8 | 10.4 | top |  |
| 11 | Cured Staghide Leggings (276339) | 63.1 |  |  |  | 63.1 | 69.5 | 63.1 | 86.6 | 9.4 | top |  |
| 12 | Warstrife Leggings (11821) | 61.9 |  |  |  | 61.9 | 79.7 | 61.8 | 83.9 | 11.5 | top, guide |  |
| 13 | Grovekeeper Kilt (280995) | 64.6 |  |  | 0.3 | 64.9 | 68.3 | 64.8 | 83.9 | 15.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Plaguehound Leggings (18736) | 47.2 |  |  |  | 47.2 | 57.2 | 47.2 | 77.5 | 10.9 | top |  |
| 15 | Shadowcraft Pants (16709) | 48.1 |  |  | 3.0 | 51.2 | 53.6 | 51.1 | 77.3 | 13.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Premier Marshal's Lunarhide Legguards (273393) | 57.8 |  |  | 9.8 | 67.6 | 70.6 | 67.6 | 76.5 | 22.4 | top |  |
| 17 | Sentinel's Lizardhide Pants (22750) | 61.5 |  |  |  | 61.5 | 64.4 | 61.3 | 76.3 | 14.3 | top |  |
| 18 | Premier Marshal's Dreamhide Legguards (273401) | 59.0 |  |  | 9.8 | 68.8 | 71.7 | 68.7 | 75.9 | 20.5 | top |  |
| 19 | Unbridled Leggings (18298) | 61.7 |  |  |  | 61.7 | 68.1 | 61.7 | 74.5 | 9.8 | top |  |
| 20 | Grovekeeper Kilt (273888) | 57.7 |  |  | 0.3 | 58.0 | 61.1 | 57.9 | 74.3 | 13.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 21 | Crypt Stalker Leggings (13531) | 60.5 |  |  |  | 60.5 | 64.9 | 60.5 | 69.0 | 8.6 | top |  |
| 22 | Adventurer's Legguards of the Champion (10262, suffix 990575) | 55.3 |  |  |  | 55.3 | 60.2 | 55.2 | 65.6 | 9.7 | top |  |
| 23 | Leggings of the White Summit (278319) | 54.3 |  |  |  | 54.3 | 67.4 | 54.3 | 63.0 | 15.1 | top |  |
| 27 | Warbear Woolies (15065) | 45.2 |  |  |  | 45.2 | 48.0 | 45.1 | 65.4 | 13.5 | top, guide |  |
| 30 | Premier Beasthide Leggings (272731) | 46.6 |  |  | 3.8 | 50.3 | 58.8 | 50.2 | 62.7 | 14.7 | top |  |
| 31 | Feralheart Trousers (226791) | 45.0 |  |  | 3.0 | 48.0 | 50.4 | 47.9 | 62.5 | 14.5 | top |  |
| 37 | Grovekeeper Trousers (281001) | 51.0 |  |  | 0.1 | 51.0 | 52.9 | 51.0 | 57.3 | 9.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Legguards (280971) | 51.0 |  |  |  | 51.0 | 52.9 | 50.9 | 57.2 | 9.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 52 | Premier Lunarhide Leggings (272656) | 43.8 |  |  | 3.3 | 47.0 | 49.1 | 47.0 | 53.6 | 12.4 | top |  |
| 54 | Defias Enforcer's Legguards (276746) | 30.8 |  |  |  | 30.8 | 39.7 | 30.8 | 52.7 | 7.8 | unvalued: set not in the sim |  |
| 58 | Premier Dreamhide Leggings (273373) | 42.6 |  |  | 3.3 | 45.9 | 47.8 | 45.8 | 51.7 | 11.2 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 65 | Grovekeeper Trousers (273884) | 44.3 |  |  | 0.1 | 44.4 | 46.0 | 44.3 | 49.7 | 7.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 66 | Grovekeeper Legguards (273892) | 44.3 |  |  |  | 44.3 | 46.0 | 44.3 | 49.7 | 7.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 71 | Cadaverous Leggings (14638) | 38.3 |  |  | 0.6 | 38.9 | 46.9 | 38.8 | 47.5 | 11.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 78 | Feralheart Pants (226787) | 34.2 |  |  | 3.0 | 37.2 | 38.4 | 37.2 | 43.8 | 10.1 | set partner |  |
| 82 | Wildheart Kilt (16719) | 33.9 |  |  | 3.0 | 36.9 | 38.4 | 36.9 | 43.1 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Feralheart Kilt (226779) | 32.4 |  |  | 3.0 | 35.4 | 36.4 | 35.4 | 42.0 | 9.8 | set partner |  |
| 103 | Stormshroud Pants (15057) | 19.9 |  |  | 0.3 | 20.3 | 33.1 | 20.3 | 34.6 | 10.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 115 | Magister's Leggings (16687) | 20.8 |  |  | 3.0 | 23.8 | 31.6 | 23.8 | 26.8 | 7.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Dreadmist Leggings (16699) | 23.4 |  |  | 3.0 | 26.4 | 27.5 | 26.4 | 29.4 | 7.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Skirt (16694) | 20.7 |  |  | 3.0 | 23.7 | 24.6 | 23.7 | 26.7 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | The Postmaster's Trousers (13389) | 20.7 |  |  | 0.0 | 20.7 | 21.6 | 20.7 | 23.7 | 4.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |

## feet (45 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 67.9 |  |  | 15.1 | 83.0 | 95.5 | 83.0 | 94.0 | 26.5 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Grovekeeper Treads (273899) | 59.2 |  |  | 15.1 | 74.3 | 85.2 | 74.3 | 84.0 | 25.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 3 | Ashleaf Treads (278409) | 67.6 |  |  |  | 67.6 | 83.3 | 67.6 | 79.5 | 11.7 | top |  |
| 4 | Drudge Boots (21532) | 63.1 |  |  |  | 63.1 | 66.1 | 63.0 | 80.2 | 12.6 | top |  |
| 5 | Boots of Hidden Tracks (278503) | 49.9 |  |  |  | 49.9 | 52.5 | 49.9 | 80.2 | 11.2 | top |  |
| 6 | Stillwater Striders (278930) | 51.7 |  |  |  | 51.7 | 54.7 | 51.7 | 79.7 | 13.0 | top |  |
| 7 | Grovekeeper Sandals (280996) | 53.4 |  |  | 0.3 | 53.7 | 56.6 | 53.6 | 75.2 | 12.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 51.2 |  |  |  | 51.2 | 54.1 | 51.2 | 75.2 | 12.5 | top |  |
| 9 | Premier Knight-Champion's Beasthide Boots (272768) | 51.3 |  |  | 9.8 | 61.1 | 64.0 | 61.0 | 74.5 | 21.5 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 10 | Feralheart Treads (226803) | 54.9 |  |  | 3.0 | 57.9 | 62.1 | 57.8 | 70.8 | 13.8 | top, guide |  |
| 11 | Boots of Ferocity (22472) | 51.8 |  |  |  | 51.8 | 56.8 | 51.8 | 68.5 | 9.7 | top, guide |  |
| 12 | Grovekeeper Sandals (273891) | 46.5 |  |  | 0.3 | 46.8 | 49.3 | 46.8 | 65.4 | 10.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Ash Covered Boots (18716) | 41.6 |  |  |  | 41.6 | 56.8 | 41.5 | 64.4 | 8.6 | top, guide |  |
| 14 | Highlander's Leather Boots (20052) | 45.2 |  |  | 2.7 | 47.9 | 49.9 | 47.8 | 62.2 | 12.1 | top |  |
| 15 | Mongoose Boots (18506) | 38.5 |  |  |  | 38.5 | 40.4 | 38.4 | 61.8 | 8.7 | top |  |
| 16 | Shadowcraft Boots (16711) | 36.6 |  |  | 3.0 | 39.6 | 43.7 | 39.5 | 61.1 | 11.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Ravasaur Hide Footpads (279905) | 49.5 |  |  |  | 49.5 | 54.5 | 49.5 | 59.9 | 8.2 | top |  |
| 18 | Premier Knight-Champion's Lunarhide Boots (273396) | 44.4 |  |  | 9.8 | 54.2 | 56.3 | 54.1 | 59.7 | 17.9 | top |  |
| 19 | Dunestalker's Boots (20715) | 38.3 |  |  |  | 38.3 | 40.4 | 38.3 | 58.5 | 9.6 | top |  |
| 20 | Swiftwalker Boots (12553) | 36.4 |  |  |  | 36.4 | 38.3 | 36.4 | 57.9 | 8.9 | top |  |
| 21 | Premier Knight-Champion's Dreamhide Boots (273404) | 42.6 |  |  | 9.8 | 52.4 | 54.4 | 52.3 | 57.9 | 17.6 | top |  |
| 24 | Highlander's Lizardhide Boots (20053) | 42.6 |  |  | 2.7 | 45.3 | 47.2 | 45.2 | 56.5 | 11.5 | top |  |
| 25 | Slitherscale Boots (10801) | 45.0 |  |  |  | 45.0 | 49.7 | 45.0 | 54.7 | 6.7 | top |  |
| 26 | Feralheart Walkers (226794) | 37.1 |  |  | 3.0 | 40.2 | 42.2 | 40.1 | 54.1 | 12.5 | top |  |
| 29 | Coal Miner Boots (18043) | 45.5 |  |  |  | 45.5 | 49.7 | 45.5 | 53.9 | 7.9 | top |  |
| 30 | Premier Beasthide Footwraps (272705) | 37.9 |  |  | 3.8 | 41.7 | 43.8 | 41.6 | 51.0 | 12.7 | top |  |
| 31 | Summitrider Footpads (278274) | 35.1 |  |  |  | 35.1 | 51.0 | 35.1 | 40.9 | 7.1 | top |  |
| 44 | Grovekeeper Stompers (281002) | 37.9 |  |  | 0.1 | 37.9 | 46.9 | 37.9 | 42.7 | 6.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 50 | Bramblewood Boots (22760) | 42.6 |  |  |  | 42.6 | 43.9 | 42.6 | 44.7 | 6.1 | top |  |
| 51 | Cadaverous Walkers (14641) | 39.2 |  |  | 0.6 | 39.8 | 41.6 | 39.7 | 44.4 | 8.9 | guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 55 | Grovekeeper Boots (280967) | 37.8 |  |  |  | 37.8 | 39.1 | 37.7 | 42.6 | 6.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Grovekeeper Stompers (273887) | 33.3 |  |  | 0.1 | 33.3 | 41.4 | 33.3 | 37.6 | 6.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 58 | Premier Lunarhide Footwraps (273370) | 33.1 |  |  | 3.3 | 36.3 | 37.8 | 36.3 | 40.9 | 9.5 | set partner |  |
| 61 | Premier Dreamhide Footwraps (273379) | 32.2 |  |  | 3.3 | 35.4 | 36.8 | 35.4 | 40.0 | 9.3 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 67 | Highlander's Cloth Boots (20054) | 32.7 |  |  | 2.7 | 35.4 | 36.5 | 35.3 | 37.5 | 7.4 | set partner |  |
| 68 | Grovekeeper Boots (273895) | 33.2 |  |  |  | 33.2 | 34.4 | 33.1 | 37.4 | 6.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 72 | Feralheart Galoshes (226774) | 26.3 |  |  | 3.0 | 29.4 | 30.2 | 29.3 | 34.6 | 8.5 | set partner |  |
| 73 | Feralheart Sandals (226781) | 26.3 |  |  | 3.0 | 29.3 | 30.2 | 29.3 | 34.6 | 8.5 | set partner |  |
| 74 | Defias Enforcer's Prowlers (287021) | 30.1 |  |  |  | 30.1 | 31.6 | 30.0 | 34.2 | 7.4 | unvalued: set not in the sim |  |
| 76 | Wildheart Boots (16715) | 23.9 |  |  | 3.0 | 26.9 | 27.7 | 26.9 | 31.6 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Sandals (16704) | 22.9 |  |  | 3.0 | 25.9 | 27.1 | 25.9 | 28.0 | 7.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | The Postmaster's Treads (13391) | 20.4 |  |  | 0.0 | 20.4 | 21.5 | 20.4 | 22.7 | 3.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 115 | Devout Sandals (16691) | 15.6 |  |  | 3.0 | 18.6 | 19.3 | 18.6 | 21.0 | 6.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Magister's Boots (16682) | 13.8 |  |  | 3.0 | 16.8 | 17.4 | 16.8 | 19.2 | 5.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Stormcloth Boots (10039) | 14.9 |  |  |  | 14.9 | 15.6 | 14.8 | 16.6 | 2.6 | unvalued: set not in the sim |  |

## finger (42 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nordrassil's Ward (279518) | 48.6 |  |  |  | 48.6 | 54.3 | 48.6 | 54.5 | 5.4 | top | yes |
| 2 | Warden's Signet of Vigilance (275984) | 33.1 |  |  |  | 33.1 | 45.0 | 33.1 | 48.0 | 5.8 | top, guide |  |
| 3 | Watcher's Signet of Vigilance (275980) | 30.4 |  |  |  | 30.4 | 42.0 | 30.4 | 45.3 | 5.4 | top |  |
| 4 | Ring of Awareness (272409) | 36.0 |  |  |  | 36.0 | 41.6 | 36.0 | 42.9 | 3.9 | top, guide |  |
| 5 | The Uncertain Circle (278945) | 17.6 |  |  |  | 17.6 | 25.2 | 17.5 | 41.3 | 6.7 | top |  |
| 6 | Tracker's Signet of Vigilance (275975) | 25.7 |  |  |  | 25.7 | 36.7 | 25.7 | 39.9 | 5.0 | top |  |
| 7 | Band of the Steadfast Hero (22331) | 31.9 |  |  |  | 31.9 | 36.7 | 31.9 | 37.2 | 3.7 | top, guide |  |
| 8 | Drakeclaw Band of the Monkey (10795, suffix 610) | 26.3 |  |  |  | 26.3 | 29.6 | 26.3 | 36.4 | 3.3 | top |  |
| 8 | Drakeclaw Band of the Monkey (10795, suffix 609) | 26.0 |  |  |  | 26.0 | 29.3 | 26.0 | 37.0 | 3.3 | top |  |
| 9 | Basaltus' Seal (278269) | 32.1 |  |  |  | 32.1 | 36.6 | 32.1 | 36.5 | 4.2 | top |  |
| 10 | Ring of Demonic Potency (18315) | 29.0 |  |  |  | 29.0 | 33.4 | 29.0 | 34.3 | 2.3 | top, guide |  |
| 11 | Gloomrunner's Ring (278426) | 20.3 |  |  |  | 20.3 | 33.4 | 20.4 | 30.5 | 3.8 | top, current |  |
| 12 | Purified Loop (278927) | 28.9 |  |  |  | 28.9 | 33.0 | 28.9 | 33.3 | 2.6 | top |  |
| 13 | Naglering (11669) | 29.5 | 0.1 |  |  | 29.6 | 32.9 | 29.6 | 33.2 | 2.5 | top, guide |  |
| 14 | Initiate's Signet of Vigilance (275971) | 19.3 |  |  |  | 19.3 | 29.4 | 19.2 | 32.7 | 4.4 | top |  |
| 15 | Ring of Root and Star (278506) | 18.5 |  |  |  | 18.5 | 28.8 | 18.5 | 31.2 | 6.0 | top |  |
| 16 | Ring of Binding (18813) | 22.8 |  |  |  | 22.8 | 29.4 | 22.9 | 30.9 | 2.9 | top |  |
| 17 | Innervating Band (18701) | 17.8 |  |  |  | 17.8 | 19.3 | 17.8 | 29.6 | 3.5 | top |  |
| 18 | Ezra's Seal of Authenticity (276396) | 19.7 |  |  |  | 19.7 | 28.4 | 19.7 | 24.4 | 3.7 | top |  |
| 19 | Cutthroat's Signet (272408) | 16.4 |  |  |  | 16.4 | 25.4 | 16.4 | 27.4 | 3.4 | top, guide |  |
| 20 | Myrmidon's Signet (2246) | 21.7 |  |  |  | 21.7 | 23.6 | 21.6 | 26.9 | 5.0 | top |  |
| 21 | Opal Ring of the Defender (11980, suffix 990423) | 22.3 |  |  |  | 22.3 | 25.2 | 22.3 | 25.2 | 2.1 | top |  |
| 21 | Opal Ring of the Monkey (11980, suffix 614) | 17.1 |  |  |  | 17.1 | 18.4 | 17.0 | 25.6 | 3.1 | top |  |
| 22 | Warden's Signet of Ferocity (275981) | 16.3 |  |  |  | 16.3 | 25.5 | 16.3 | 16.0 | 4.6 | top |  |
| 23 | Band of Fallen Ambition (280212) | 11.8 |  |  |  | 11.8 | 25.3 | 11.8 | 23.0 | 5.0 | top, current | yes |
| 24 | Prismatic Band of the Defender (12017, suffix 990423) | 22.3 |  |  |  | 22.3 | 25.2 | 22.3 | 25.2 | 2.1 | top |  |
| 25 | Protector's Band (19514) | 16.3 |  |  |  | 16.3 | 17.8 | 16.2 | 24.9 | 4.7 | top |  |
| 27 | Ouroboros Ring (260216) | 23.2 |  |  |  | 23.2 | 24.3 | 23.2 | 22.8 | 3.5 | top, guide |  |
| 30 | Granite Ring of the Defender (12005, suffix 990424) | 21.4 |  |  |  | 21.4 | 24.2 | 21.4 | 24.3 | 2.0 | top |  |
| 31 | Jungle Ring of the Defender (12016, suffix 990424) | 21.4 |  |  |  | 21.4 | 24.2 | 21.4 | 24.3 | 2.0 | top |  |
| 32 | Ring of Protection (15855) | 23.6 |  |  |  | 23.6 | 24.3 | 23.6 | 23.3 | 2.3 | top, guide |  |
| 34 | Band of Flesh (13373) | 21.5 |  |  |  | 21.5 | 23.0 | 21.5 | 23.5 | 3.7 | top, guide |  |
| 40 | Nighthunt Signet (278547) | 16.3 |  |  |  | 16.3 | 17.8 | 16.3 | 23.3 | 4.2 | top |  |
| 47 | Don Julio's Band (19325) | 12.5 |  |  |  | 12.5 | 21.4 | 12.5 | 13.8 | 4.7 | top, guide |  |
| 49 | Ring of Last Light (278311) | 13.3 |  |  |  | 13.3 | 20.9 | 13.3 | 14.7 | 5.5 | top |  |
| 75 | Band of the Better Half (284716) | 3.6 |  |  |  | 3.6 | 12.5 | 3.6 | 14.1 | 6.8 | top |  |
| 88 | Painweaver Band (13098) | 11.3 |  |  |  | 11.3 | 12.5 | 11.3 | 12.7 | 4.3 | top |  |
| 91 | Magni's Will (12548) | 10.6 |  |  |  | 10.6 | 11.8 | 10.6 | 12.0 | 4.4 | top |  |
| 129 | Loop of Lingering Echoes (278433) | 5.1 |  |  |  | 5.1 | 6.1 | 5.1 | 6.6 | 5.2 | top |  |
| 134 | The Postmaster's Seal (13392) | 5.4 |  |  | 0.0 | 5.5 | 5.9 | 5.4 | 5.3 | 0.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 143 | Ring of Violet Diamonds (278921) | -5.2 |  |  |  | -5.2 | 1.6 | -5.2 | 3.8 | 4.1 | top |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 37.1 |  |  |  | 37.1 | 43.9 | 37.1 | 47.3 | 2.0 | top, guide |  |
| 2 | Seed of Eternity (278208) | 37.6 |  |  |  | 37.6 | 43.5 | 37.6 | 45.2 | 2.8 | top, current | yes |
| 3 | The Lion Horn of Stormwind (14557) | 22.8 | 14.1 |  |  | 36.9 | 41.1 | 37.0 | 43.2 | 15.4 | top, guide | yes |
| 4 | Arena Grand Master (19024) | -2.4 | 24.5 |  |  | 22.1 | 34.1 | 22.2 | 27.4 | 25.2 | top |  |
| 5 | Onyxia Blood Talisman (18406) | 22.8 |  |  |  | 22.8 | 27.1 | 22.8 | 29.1 | 1.3 | top |  |
| 6 | Talisman of Arathor (20071) | 10.9 | 15.9 |  |  | 26.8 | 27.6 | 26.8 | 26.5 | 17.4 | top |  |
| 7 | Vigilance Charm (18370) | 1.6 | 22.3 |  |  | 23.9 | 24.2 | 23.9 | 23.9 | 23.9 | top, guide |  |
| 8 | Talisman of Arathor (21117) | 9.1 | 13.4 |  |  | 22.4 | 23.1 | 22.4 | 22.2 | 14.6 | top |  |
| 9 | Fingerbreaker Stamp (276743) | 17.1 |  |  |  | 17.1 | 20.2 | 17.1 | 21.8 | 0.9 | top |  |
| 10 | Stormpike Insignia Rank 6 (17904) | -4.7 |  |  |  | -4.7 | 19.2 | -4.7 | 5.8 | 1.4 | top, unvalued: unmodelled use |  |
| 11 | Smoking Heart of the Mountain (11811) | 4.4 | 13.4 |  |  | 17.8 | 17.9 | 17.8 | 16.9 | 13.9 | top, guide |  |
| 12 | Mark of Resolution (17759) | 0.0 | 17.8 |  |  | 17.8 | 17.8 | 17.8 | 17.8 | 17.8 | top |  |
| 13 | Everlook Pathcarver (274759) | 11.8 | 5.2 |  |  | 17.0 | 17.3 | 17.0 | 14.4 | 5.5 | top |  |
| 14 | Force of Will (11810) | 11.4 | 1.4 |  |  | 12.8 | 14.9 | 12.8 | 16.0 | 2.0 | top, guide |  |
| 15 | Demon's Blood (10779) | 12.0 |  |  |  | 12.0 | 14.1 | 12.0 | 15.2 | 1.4 | top |  |
| 16 | Darkmoon Card: Heroism (19287) | 0.0 | 14.5 |  |  | 14.5 | 14.5 | 14.5 | 14.5 | 14.5 | top |  |
| 17 | Ankh of Life (1713) | -0.0 | 14.3 |  |  | 14.3 | 14.3 | 14.3 | 14.3 | 14.3 | top |  |
| 18 | The Hanging Thread (278939) | 11.9 |  |  |  | 11.9 | 13.0 | 11.8 | 11.7 | 4.2 | top |  |
| 19 | Major Recombobulator (18637) | 0.0 | 12.4 |  |  | 12.4 | 12.4 | 12.4 | 12.4 | 12.4 | top |  |
| 20 | Lifestone (833) | 0.0 | 12.4 |  |  | 12.4 | 12.4 | 12.4 | 12.4 | 12.4 | top |  |
| 22 | Lucky Shovelnose Tuft (280060) | 1.7 | 10.1 |  |  | 11.8 | 12.2 | 11.8 | 11.8 | 11.9 | top |  |
| 24 | Wild God's Blessing (291869) | 11.8 |  |  |  | 11.8 | 12.1 | 11.8 | 9.2 | 0.3 | top |  |
| 29 | Stormpike Insignia Rank 3 (17901) | -2.4 |  |  |  | -2.4 | 9.6 | -2.4 | 2.9 | 0.7 | unvalued: unmodelled use |  |
| 30 | Stormpike Insignia Rank 4 (17902) | -2.4 |  |  |  | -2.4 | 9.6 | -2.4 | 2.9 | 0.7 | unvalued: unmodelled use |  |
| 31 | Stormpike Insignia Rank 5 (17903) | -2.4 |  |  |  | -2.4 | 9.6 | -2.4 | 2.9 | 0.7 | unvalued: unmodelled use |  |
| 32 | Cannonball Runner (13382) | 0.1 | 5.7 |  |  | 5.7 | 9.6 | 5.8 | 5.8 | 5.7 | top, guide |  |
| 39 | Chained Essence of Eranikus (10455) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | top, guide |  |
| 42 | Prismcharm (15867) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | 8.5 | 8.5 | top |  |
| 43 | Behemoth Bones (280065) | 2.5 | 5.4 |  |  | 7.9 | 8.4 | 7.9 | 7.9 | 7.9 | top |  |
| 45 | Heart of Noxxion (17744) | 7.1 |  |  |  | 7.1 | 7.3 | 7.1 | 5.5 | 0.2 | unvalued: unmodelled use |  |
| 46 | Blackhand's Breadth (13965) | 2.3 | 3.3 |  |  | 5.5 | 5.9 | 5.6 | 7.1 | 5.5 | top |  |
| 47 | Mark of Tyranny (13966) | -2.4 | -2.9 |  |  | -5.2 | 6.8 | -5.2 | 0.0 | -2.2 | guide |  |
| 48 | Cleansed Vilebranch Medallion (270275) | 1.1 |  |  |  | 1.1 | 6.7 | 1.1 | 1.1 | 1.1 | guide |  |
| 49 | Mark of the Chosen (17774) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top, guide |  |
| 52 | Thunderbrew's Boot Flask (744) | -0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | top, current |  |
| 53 | Adaptive Combat Assistant (272437) | -7.6 | 2.4 |  |  | -5.2 | 1.8 | -5.2 | 4.7 | 4.9 | guide |  |
| 55 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | guide |  |
| 58 | Heart of Wyrmthalak (22321) | 0.0 | 4.4 |  |  | 4.4 | 4.5 | 4.4 | 4.4 | 4.4 | guide |  |
| 60 | Highborne Research Tablet (260205) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | guide |  |
| 67 | Hand of Justice (11815) | 0.9 | 0.8 |  |  | 1.7 | 1.9 | 1.7 | 1.7 | 1.7 | guide |  |
| 69 | Heart of the Scale (13164) | 0.0 | 1.8 |  |  | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | guide |  |
| 73 | Bolt's Charged Eyeball (280032) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | guide |  |
| 76 | Ultra-Flash Shadow Reflector (18639) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | 0.8 | 1.0 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 91 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (79 of 925 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Halberd of Regret (278228) | 69.1 |  |  |  | 69.1 | 78.2 | 69.1 | 85.1 | 10.5 | top, top two-hand, current | yes |
| 2 | Unyielding Maul (18531) | 69.7 |  |  |  | 69.7 | 76.5 | 69.7 | 77.8 | 5.4 | top, top two-hand, guide |  |
| 3 | Ancient Verdict (278991) | 59.2 |  |  |  | 59.2 | 65.8 | 59.1 | 62.0 | 8.2 | top, top two-hand |  |
| 4 | Sorlandris, Branch of a Thousand Shapes (278477) | 36.1 |  |  |  | 36.1 | 39.4 | 36.0 | 55.6 | 9.3 | top, top two-hand |  |
| 5 | Strataspike (278614) | 31.1 |  |  |  | 31.1 | 33.9 | 31.1 | 52.3 | 8.2 | top, top two-hand |  |
| 6 | Ice Barbed Spear (19106) | 33.7 |  |  |  | 33.7 | 36.7 | 33.7 | 50.1 | 8.0 | top, top two-hand |  |
| 7 | Thorium Poleaxe (250615) | 27.3 |  |  |  | 27.3 | 29.7 | 27.2 | 47.0 | 7.4 | top, top two-hand |  |
| 8 | Bear Poking Stick (274419) | 25.6 |  |  |  | 25.6 | 28.0 | 25.6 | 44.6 | 7.0 | top, top two-hand |  |
| 9 | Headspike (10799) | 38.6 |  |  |  | 38.6 | 44.0 | 38.6 | 43.8 | 5.7 | top, top two-hand |  |
| 10 | Huntsman's Harpoon (22314) | 19.4 |  |  |  | 19.4 | 21.0 | 19.3 | 43.3 | 4.9 | top, top two-hand |  |
| 11 | Fierce Mauler of the Champion (15266, suffix 990575) | 37.0 |  |  |  | 37.0 | 41.9 | 36.9 | 41.3 | 5.1 | top, top two-hand |  |
| 11 | Fierce Mauler of the Monkey (15266, suffix 635) | 27.9 |  |  |  | 27.9 | 30.2 | 27.9 | 41.9 | 5.1 | top |  |
| 12 | Brutehammer of the Champion (15267, suffix 990575) | 37.0 |  |  |  | 37.0 | 41.9 | 36.9 | 41.3 | 5.1 | top, top two-hand |  |
| 12 | Brutehammer of the Monkey (15267, suffix 635) | 27.9 |  |  |  | 27.9 | 30.2 | 27.9 | 41.9 | 5.1 | top |  |
| 13 | Premier Grand Marshal's Battle Hammer (272848) | 37.9 |  |  |  | 37.9 | 41.4 | 37.8 | 38.7 | 9.7 | top, top two-hand |  |
| 14 | Premier Grand Marshal's Glaive (272849) | 37.9 |  |  |  | 37.9 | 41.4 | 37.8 | 38.7 | 9.7 | top, top two-hand |  |
| 15 | Tuskblade Halberd (280059) | 11.5 |  |  |  | 11.5 | 26.2 | 11.4 | 40.2 | 8.9 | top, top two-hand, guide |  |
| 16 | Painbringer of the Champion (15265, suffix 990546) | 32.2 |  |  |  | 32.2 | 36.3 | 32.1 | 35.7 | 4.6 | top |  |
| 16 | Painbringer of the Monkey (15265, suffix 632) | 26.4 |  |  |  | 26.4 | 28.5 | 26.3 | 39.6 | 4.8 | top |  |
| 17 | Magus Long Staff of the Monkey (15276, suffix 632) | 26.4 |  |  |  | 26.4 | 28.5 | 26.3 | 39.6 | 4.8 | top |  |
| 18 | Solstice Staff of the Monkey (15278, suffix 632) | 26.4 |  |  |  | 26.4 | 28.5 | 26.3 | 39.6 | 4.8 | top |  |
| 19 | Worldspine Maul (278427) | 34.7 |  |  |  | 34.7 | 38.1 | 34.7 | 35.6 | 9.7 | top, top two-hand |  |
| 20 | Beastslayer's Trident (279910) | 17.0 |  |  |  | 17.0 | 30.6 | 17.0 | 37.8 | 4.4 | top |  |
| 21 | Manual Crowd Pummeler (9449) | 5.8 | 28.0 |  |  | 33.7 | 34.5 | 33.7 | 37.7 | 31.4 | top, top two-hand, guide |  |
| 22 | Backbreaker of the Champion (15264, suffix 990516) | 31.2 |  |  |  | 31.2 | 35.4 | 31.2 | 34.8 | 4.5 | top |  |
| 23 | Ironbark Staff (20069) | 33.2 |  |  |  | 33.2 | 35.4 | 33.3 | 35.8 | 7.8 | top |  |
| 24 | Premier Grand Marshal's Stave (272850) | 32.2 |  |  |  | 32.2 | 35.8 | 32.1 | 35.3 | 4.7 | top |  |
| 28 | Drazhuul, Harvester of Empires (278678) | 18.6 |  |  |  | 18.6 | 32.8 | 18.6 | 18.3 | 6.2 | top |  |
| 29 | Soulrip Staff (278229) | 29.9 |  |  |  | 29.9 | 32.7 | 29.9 | 32.5 | 8.1 | top |  |
| 31 | Impervious Giant (11921) | 22.9 |  |  |  | 22.9 | 32.4 | 23.0 | 24.9 | 6.0 | top, guide |  |
| 32 | Abysswalker Greathammer (280206) | 26.9 | 0.4 |  |  | 27.3 | 29.9 | 27.2 | 26.8 | 7.8 | top |  |
| 33 | Headmaster's Charge (13937) | 27.2 | 0.2 |  |  | 27.4 | 29.5 | 27.4 | 26.8 | 3.9 | top |  |
| 38 | Gallowsbough (278664) | 25.2 |  |  |  | 25.2 | 27.6 | 25.2 | 27.0 | 6.6 | top |  |
| 39 | Legionite Glaive (250619) | 14.4 |  |  |  | 14.4 | 23.7 | 14.4 | 27.2 | 6.8 | top |  |
| 41 | The Unstoppable Force (19323) | 22.8 |  |  |  | 22.8 | 25.4 | 22.8 | 25.5 | 9.6 | top, top two-hand, guide: unmodelled chance on hit |  |
| 42 | Edge of Obsession (278670) | 14.5 |  |  |  | 14.5 | 15.7 | 14.4 | 25.5 | 3.0 | top one-hand |  |
| 43 | Greenhammer (279261) | 16.1 |  |  |  | 16.1 | 25.1 | 16.2 | 22.3 | 2.9 | top one-hand, guide |  |
| 49 | Hammer of Thundering Hooves (280018) | 21.5 |  |  |  | 21.5 | 23.8 | 21.4 | 22.7 | 8.3 | top, top two-hand |  |
| 51 | Scarlet Kris (5267) | 15.5 |  |  |  | 15.5 | 16.8 | 15.5 | 23.3 | 2.8 | top one-hand |  |
| 52 | Sentinel's Blade (19546) | 12.9 |  |  |  | 12.9 | 14.0 | 12.9 | 23.2 | 2.7 | top one-hand |  |
| 53 | Bagh Nakh (250618) | 12.9 |  |  |  | 12.9 | 14.0 | 12.9 | 23.2 | 2.7 | top one-hand |  |
| 56 | Stormwraith's Talon (278220) | 7.4 |  |  |  | 7.4 | 15.6 | 7.3 | 22.6 | 5.9 | top one-hand |  |
| 61 | Sentinel's Blade (19547) | 11.6 |  |  |  | 11.6 | 12.6 | 11.6 | 20.3 | 2.4 | top one-hand |  |
| 62 | Reforged Atal'ai Spear (286645) | 18.0 |  |  |  | 18.0 | 19.9 | 17.9 | 19.2 | 7.1 | top |  |
| 63 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 17.5 |  |  |  | 17.5 | 19.9 | 17.5 | 19.7 | 2.4 | top one-hand |  |
| 64 | Spire of the Stoneshaper (12532) | 18.1 |  |  |  | 18.1 | 19.6 | 18.1 | 17.7 | 2.6 | unvalued: unmodelled use |  |
| 65 | Tooth of the Matriarch (280021) | 11.7 |  |  |  | 11.7 | 12.6 | 11.7 | 19.6 | 2.9 | top one-hand |  |
| 66 | Flame Wrath (11809) | 17.0 | 0.7 |  |  | 17.7 | 19.2 | 17.7 | 17.4 | 4.4 | guide |  |
| 67 | Tunnelweb Pincer (280085) | 12.7 |  |  |  | 12.7 | 13.9 | 12.7 | 18.8 | 3.1 | top one-hand |  |
| 69 | Lefty's Brass Knuckle (22317) | 9.0 |  |  |  | 9.0 | 9.9 | 9.0 | 18.6 | 3.3 | top one-hand |  |
| 70 | Dream's Divide (279513) | 10.1 |  |  |  | 10.1 | 18.5 | 10.1 | 9.9 | 1.5 | top one-hand |  |
| 72 | Deceit (228162) | 5.8 |  |  |  | 5.8 | 18.4 | 5.8 | 10.9 | 1.8 | top one-hand |  |
| 73 | Secare'alas, Edge of Shattering Skies (278461) | 7.4 | 0.5 |  |  | 7.8 | 18.4 | 7.9 | 7.7 | 1.6 | top one-hand |  |
| 75 | Hurley's Tankard (18044) | 14.1 |  |  |  | 14.1 | 15.2 | 14.1 | 17.8 | 2.3 | top one-hand |  |
| 78 | Mastersmith's Hammer (18048) | 9.2 |  |  |  | 9.2 | 17.5 | 9.2 | 9.0 | 1.3 | top one-hand |  |
| 80 | Timeworn Mace (18376) | 16.2 |  |  |  | 16.2 | 17.2 | 16.2 | 15.9 | 2.9 | top one-hand |  |
| 83 | Blesswind Hammer of the Defender (15229, suffix 990177) | 14.9 |  |  |  | 14.9 | 17.0 | 14.9 | 17.1 | 1.3 | top one-hand |  |
| 84 | Premier Grand Marshal's Dirk (272843) | 15.4 |  |  |  | 15.4 | 16.8 | 15.3 | 15.8 | 4.4 | top one-hand |  |
| 85 | Premier Grand Marshal's Right Hand Blade (272844) | 15.4 |  |  |  | 15.4 | 16.8 | 15.3 | 15.8 | 4.4 | top one-hand |  |
| 86 | Premier Grand Marshal's Punisher (272847) | 15.4 |  |  |  | 15.4 | 16.8 | 15.3 | 15.8 | 4.4 | top one-hand |  |
| 106 | Sageclaw (20070) | 12.6 |  |  |  | 12.6 | 13.6 | 12.6 | 14.0 | 3.5 | top one-hand |  |
| 134 | Fist of Stone (17733) | 10.0 |  |  |  | 10.0 | 10.7 | 9.9 | 9.7 | 1.3 | unvalued: unmodelled chance on hit |  |
| 146 | Grove Subjugator's Blade (287034) | 7.7 |  |  |  | 7.7 | 8.5 | 7.7 | 9.1 | 3.0 | top one-hand |  |
| 157 | Deepscar Knucklebreaker (278555) | 7.0 |  |  |  | 7.0 | 7.8 | 7.0 | 7.7 | 3.1 | top one-hand |  |
| 158 | Fist of the Damned (10804) | 5.7 |  |  |  | 5.7 | 6.7 | 5.7 | 7.3 | 0.3 | unvalued: unmodelled chance on hit |  |
| 178 | Fist of Stone (17943) | 4.1 |  |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 0.3 | unvalued: unmodelled chance on hit |  |
| 182 | Enchanted Azsharite Felbane Staff (10698) | 2.9 |  |  |  | 2.9 | 3.5 | 2.9 | 2.9 | 3.0 | unvalued: unmodelled use |  |
| 184 | Hammer of the Titans (12796) | 2.4 |  |  |  | 2.4 | 2.9 | 2.4 | 2.4 | 2.4 | unvalued: unmodelled chance on hit |  |
| 198 | Enchanted Azsharite Felbane Dagger (10697) | 1.3 |  |  |  | 1.3 | 1.6 | 1.3 | 1.3 | 1.4 | unvalued: unmodelled use |  |
| 206 | Eskhandar's Right Claw (18203) | 0.0 | 0.6 |  | 0.7 | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | set partner |  |
| 240 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 243 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 244 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 248 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 249 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 250 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 251 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 254 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (43 of 728 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 17.1 |  |  |  | 17.1 | 18.4 | 17.0 | 25.6 | 3.1 | top |  |
| 1 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 8.8 |  |  |  | 8.8 | 9.8 | 8.8 | 17.6 | 3.6 | top |  |
| 2 | Master's Rod of the Monkey (15942, suffix 614) | 17.1 |  |  |  | 17.1 | 18.4 | 17.0 | 25.6 | 3.1 | top |  |
| 2 | Master's Rod of the Tiger (15942, suffix 699) | 8.8 |  |  |  | 8.8 | 9.8 | 8.8 | 17.6 | 3.6 | top |  |
| 3 | Eternal Rod of the Monkey (15989, suffix 614) | 17.1 |  |  |  | 17.1 | 18.4 | 17.0 | 25.6 | 3.1 | top |  |
| 3 | Eternal Rod of the Tiger (15989, suffix 699) | 8.8 |  |  |  | 8.8 | 9.8 | 8.8 | 17.6 | 3.6 | top |  |
| 4 | Elegant Scepter of the Monkey (15940, suffix 611) | 15.5 |  |  |  | 15.5 | 16.8 | 15.5 | 23.3 | 2.8 | top |  |
| 4 | Elegant Scepter of the Tiger (15940, suffix 696) | 8.0 |  |  |  | 8.0 | 8.9 | 8.0 | 16.0 | 3.3 | top |  |
| 5 | Bonecaster's Star of the Monkey (15986, suffix 611) | 15.5 |  |  |  | 15.5 | 16.8 | 15.5 | 23.3 | 2.8 | top |  |
| 5 | Bonecaster's Star of the Tiger (15986, suffix 696) | 8.0 |  |  |  | 8.0 | 8.9 | 8.0 | 16.0 | 3.3 | top |  |
| 6 | Astral Orb of the Monkey (15987, suffix 611) | 15.5 |  |  |  | 15.5 | 16.8 | 15.5 | 23.3 | 2.8 | top |  |
| 6 | Astral Orb of the Tiger (15987, suffix 696) | 8.0 |  |  |  | 8.0 | 8.9 | 8.0 | 16.0 | 3.3 | top |  |
| 7 | Resplendent Orb of the Monkey (15988, suffix 611) | 15.5 |  |  |  | 15.5 | 16.8 | 15.5 | 23.3 | 2.8 | top |  |
| 7 | Resplendent Orb of the Tiger (15988, suffix 696) | 8.0 |  |  |  | 8.0 | 8.9 | 8.0 | 16.0 | 3.3 | top |  |
| 8 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 14.0 |  |  |  | 14.0 | 15.1 | 13.9 | 21.0 | 2.6 | top |  |
| 8 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 7.2 |  |  |  | 7.2 | 8.0 | 7.2 | 14.4 | 2.9 | top |  |
| 9 | Duskwoven Branch of the Monkey (15936, suffix 608) | 14.0 |  |  |  | 14.0 | 15.1 | 13.9 | 21.0 | 2.6 | top |  |
| 9 | Duskwoven Branch of the Tiger (15936, suffix 693) | 7.2 |  |  |  | 7.2 | 8.0 | 7.2 | 14.4 | 2.9 | top |  |
| 10 | Mystical Orb of the Monkey (15938, suffix 608) | 14.0 |  |  |  | 14.0 | 15.1 | 13.9 | 21.0 | 2.6 | top |  |
| 10 | Mystical Orb of the Tiger (15938, suffix 693) | 7.2 |  |  |  | 7.2 | 8.0 | 7.2 | 14.4 | 2.9 | top |  |
| 11 | Councillor's Scepter of the Monkey (15939, suffix 608) | 14.0 |  |  |  | 14.0 | 15.1 | 13.9 | 21.0 | 2.6 | top |  |
| 11 | Councillor's Scepter of the Tiger (15939, suffix 693) | 7.2 |  |  |  | 7.2 | 8.0 | 7.2 | 14.4 | 2.9 | top |  |
| 12 | Opulent Scepter of the Monkey (15984, suffix 608) | 14.0 |  |  |  | 14.0 | 15.1 | 13.9 | 21.0 | 2.6 | top |  |
| 12 | Opulent Scepter of the Tiger (15984, suffix 693) | 7.2 |  |  |  | 7.2 | 8.0 | 7.2 | 14.4 | 2.9 | top |  |
| 13 | Arachnidian Branch of the Monkey (15985, suffix 608) | 14.0 |  |  |  | 14.0 | 15.1 | 13.9 | 21.0 | 2.6 | top |  |
| 13 | Arachnidian Branch of the Tiger (15985, suffix 693) | 7.2 |  |  |  | 7.2 | 8.0 | 7.2 | 14.4 | 2.9 | top |  |
| 14 | Tome of Knowledge (13385) | 13.7 |  |  |  | 13.7 | 15.0 | 13.6 | 19.9 | 3.6 | top |  |
| 15 | Gossamer Rod of the Monkey (7557, suffix 605) | 12.4 |  |  |  | 12.4 | 13.4 | 12.4 | 18.6 | 2.3 | top |  |
| 15 | Gossamer Rod of the Tiger (7557, suffix 690) | 6.4 |  |  |  | 6.4 | 7.1 | 6.4 | 12.8 | 2.6 | top |  |
| 16 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 12.4 |  |  |  | 12.4 | 13.4 | 12.4 | 18.6 | 2.3 | top |  |
| 16 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 6.4 |  |  |  | 6.4 | 7.1 | 6.4 | 12.8 | 2.6 | top |  |
| 17 | Gaea's Scepter of the Monkey (15983, suffix 605) | 12.4 |  |  |  | 12.4 | 13.4 | 12.4 | 18.6 | 2.3 | top |  |
| 17 | Gaea's Scepter of the Tiger (15983, suffix 690) | 6.4 |  |  |  | 6.4 | 7.1 | 6.4 | 12.8 | 2.6 | top |  |
| 18 | Premier Grand Marshal's Tome of Power (278158) | 17.2 |  |  |  | 17.2 | 18.6 | 17.2 | 16.8 | 2.4 | top |  |
| 19 | Insurgent's Manifesto (271932) | 15.4 |  |  |  | 15.4 | 16.6 | 15.4 | 15.1 | 2.1 | top |  |
| 20 | Despair's End (278405) | 13.6 |  |  |  | 13.6 | 14.7 | 13.6 | 13.3 | 1.9 | top |  |
| 21 | Drakestone of the Falcon (10796, suffix 441) | 6.5 |  |  |  | 6.5 | 7.0 | 6.4 | 14.5 | 1.7 | top |  |
| 22 | Insurgent's Manifesto (271933) | 12.7 |  |  |  | 12.7 | 13.7 | 12.7 | 12.4 | 1.7 | top |  |
| 23 | Brightly Glowing Stone (18523) | 12.7 |  |  |  | 12.7 | 13.7 | 12.7 | 12.4 | 1.7 | top |  |
| 28 | Furbolg Medicine Pouch (16768) | 9.1 |  |  |  | 9.1 | 9.8 | 9.0 | 8.8 | 1.2 | unvalued: unmodelled use |  |
| 41 | Scepter of Interminable Focus (22329) | 2.3 |  |  |  | 2.3 | 6.6 | 2.4 | 3.9 | 2.4 | top |  |
| 68 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 75 | Lapidis Tankard of Tidesippe (4696) | -9.7 |  |  |  | -9.7 | -10.5 | -9.7 | -21.7 | -2.4 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Ursine Twins (279251) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | top, current | yes |
| 2 | Enraged Idol (272428) | 0.0 | 0.0 |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

