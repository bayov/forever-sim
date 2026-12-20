# Shortlist: druid_bear_max_survival

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ba1d02b0ed8549acfe91`, in 13m57s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 2.0% (below 8% hit), Defense 330.0 (below 440 Defense).

Final set: hit 3.7% (below 8% hit), Defense 403.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 77.7147, Hit 57.5968, Dodge 33.8059, MeleeHaste 17.7955, Crit 11.3095, Defense 3.6378
- below 8% hit: Expertise 42.7306, Hit 31.3908, Dodge 20.6315, MeleeHaste 8.4560, Defense 2.4872, Stamina 1.9969
- above 8% hit: Dodge 36.1625, Expertise 28.7375, MeleeHaste 13.9441, Crit 4.8582, Defense 4.3455, Hit 3.4279
- below 440 Defense: Expertise 59.4247, Hit 56.2918, MeleeHaste 25.0933, Crit 22.7779, Dodge 13.7475, Defense 4.0208
- above 440 Defense: Expertise 56.4590, Hit 44.8342, Dodge 30.6401, Crit 17.1737, MeleeHaste 13.7314, Defense 4.0052

## head (35 of 1250 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 305.5 |  |  |  | 305.5 | 217.0 | 238.3 | 292.9 | 287.3 | top |  |
| 2 | Roostkeeper's Visage (278273) | 303.8 |  |  |  | 303.8 | 246.9 | 257.3 | 282.0 | 261.5 | top |  |
| 3 | Grovekeeper Headdress (280986) | 253.6 |  |  | 34.8 | 288.4 | 249.5 | 290.3 | 260.3 | 263.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Mask of Festering Madness (278237) | 277.6 |  |  |  | 277.6 | 200.0 | 205.9 | 262.9 | 266.0 | top |  |
| 5 | Mask of the Unforgiven (13404) | 257.0 |  |  |  | 257.0 | 179.0 | 144.0 | 259.9 | 222.4 | top, guide |  |
| 6 | Starsong Circlet (278457) | 258.2 |  |  |  | 258.2 | 200.3 | 158.6 | 247.5 | 216.1 | top |  |
| 7 | Grovekeeper Cowl (280998) | 216.2 |  |  | 30.2 | 246.4 | 211.4 | 187.4 | 239.9 | 211.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Mask of the Dreadmother (278936) | 246.1 |  |  |  | 246.1 | 205.3 | 244.1 | 240.3 | 238.4 | top |  |
| 9 | Outlaw's Collar (279253) | 228.9 |  |  |  | 228.9 | 173.1 | 212.0 | 236.7 | 234.5 | top, current |  |
| 10 | Feralheart Faceguard (226801) | 220.6 |  |  | 3.5 | 224.1 | 193.7 | 216.4 | 216.5 | 211.4 | top, guide |  |
| 11 | Tattered Leather Hood (18698) | 213.4 |  |  |  | 213.4 | 165.4 | 153.9 | 204.7 | 191.4 | top, guide |  |
| 12 | Warbear Helm (252485) | 210.4 |  |  |  | 210.4 | 180.9 | 200.6 | 202.2 | 200.1 | top, guide |  |
| 13 | Grovekeeper Antlers (280992) | 204.3 |  |  | 6.0 | 210.3 | 179.3 | 201.0 | 203.0 | 200.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 14 | Defias Enforcer's Mask (287019) | 207.6 |  |  |  | 207.6 | 164.6 | 152.9 | 182.4 | 168.3 | top, guide: set not in the sim |  |
| 15 | Feralheart Cap (226792) | 189.9 |  |  | 3.5 | 193.4 | 152.0 | 180.0 | 198.0 | 194.3 | top |  |
| 16 | Scarlet Executioner's Guise (284086) | 192.4 |  |  |  | 192.4 | 147.4 | 107.5 | 180.9 | 155.8 | top |  |
| 17 | Eye of Rend (12587) | 182.1 |  |  |  | 182.1 | 143.3 | 139.9 | 190.3 | 164.6 | top |  |
| 18 | Shadowcraft Cap (16707) | 179.4 |  |  | 10.3 | 189.7 | 155.0 | 183.7 | 180.8 | 189.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Bone Ring Helm (14539) | 181.4 |  |  |  | 181.4 | 160.4 | 177.5 | 176.5 | 166.9 | top, guide |  |
| 20 | Ghostshroud (11925) | 175.5 |  |  |  | 175.5 | 140.9 | 169.2 | 164.6 | 174.6 | top |  |
| 21 | Shapeshifter's Helm (270117) | 169.1 |  |  |  | 169.1 | 130.7 | 170.5 | 165.5 | 173.1 | top |  |
| 22 | Felhide Cap (18325) | 169.9 |  |  |  | 169.9 | 131.6 | 166.0 | 155.3 | 171.4 | top |  |
| 23 | Cowl of Winter's Grace (278313) | 163.0 |  |  |  | 163.0 | 143.0 | 152.5 | 169.5 | 148.1 | top |  |
| 24 | Supreme Crown of the Monkey (15439, suffix 638) | 164.6 |  |  |  | 164.6 | 131.7 | 159.7 | 156.2 | 164.5 | top |  |
| 25 | Stormrage Cover (16900) | 164.2 |  |  |  | 164.2 | 151.2 | 160.5 | 153.2 | 141.3 | top, unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Adventurer's Bandana of the Monkey (10261, suffix 635) | 159.0 |  |  |  | 159.0 | 127.6 | 154.3 | 150.7 | 158.3 | top |  |
| 32 | Grovekeeper Cover (280977) | 152.0 |  |  |  | 152.0 | 142.8 | 147.6 | 145.2 | 129.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 35 | Feralheart Headdress (226786) | 137.4 |  |  | 3.5 | 140.9 | 122.6 | 131.8 | 147.1 | 128.9 | set partner |  |
| 36 | Feralheart Cowl (226773) | 135.5 |  |  | 3.5 | 139.0 | 122.6 | 130.4 | 146.7 | 128.1 | set partner |  |
| 57 | Wildheart Cowl (16720) | 112.6 |  |  | 10.3 | 122.9 | 116.7 | 120.4 | 117.9 | 106.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Mask (16698) | 75.7 |  |  | 9.8 | 85.5 | 82.4 | 83.2 | 87.1 | 77.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Crown (16693) | 71.3 |  |  | 9.8 | 81.1 | 77.5 | 79.0 | 82.1 | 72.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Crown (16686) | 65.0 |  |  | 9.8 | 74.9 | 72.0 | 73.3 | 77.1 | 67.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Twilight Cultist Cowl (20408) | 38.6 |  |  |  | 38.6 | 36.1 | 38.5 | 34.2 | 31.3 | unvalued: set not in the sim |  |
| 132 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gorget of Remorse (278475) | 158.4 |  |  |  | 158.4 | 104.4 | 72.3 | 139.1 | 125.4 | top |  |
| 2 | Hunter's Trophy (278980) | 142.9 |  |  |  | 142.9 | 83.6 | 53.5 | 141.3 | 132.2 | top |  |
| 3 | Great Bear's Mark (278323) | 140.1 |  |  |  | 140.1 | 96.8 | 90.0 | 125.2 | 117.5 | top |  |
| 4 | Locket of Forbidden Love (279498) | 138.8 |  |  |  | 138.8 | 71.6 | 77.6 | 138.1 | 134.3 | top |  |
| 5 | Horn of Ve'han (275736) | 114.5 |  |  |  | 114.5 | 73.2 | 45.8 | 115.5 | 98.2 | top, guide |  |
| 6 | Onyxia Tooth Pendant (18404) | 101.9 |  |  |  | 101.9 | 53.6 | 39.4 | 112.5 | 100.4 | top |  |
| 7 | Skywarden Pendant (278298) | 105.6 |  |  |  | 105.6 | 55.5 | 46.2 | 110.1 | 107.2 | top |  |
| 8 | Oath of Elune (278538) | 97.2 |  |  |  | 97.2 | 75.5 | 98.7 | 80.6 | 92.6 | top |  |
| 9 | Star of Mystaria (12103) | 89.8 |  |  |  | 89.8 | 54.8 | 18.2 | 89.9 | 72.6 | top |  |
| 10 | Amulet of the Darkmoon (19491) | 72.8 |  |  |  | 72.8 | 46.1 | 68.1 | 73.1 | 88.6 | top, current | yes |
| 11 | Everstaring Abomination Eye (284097) | 85.4 |  |  |  | 85.4 | 57.4 | 29.0 | 85.1 | 70.7 | top |  |
| 12 | Beads of Ogre Might (22150) | 81.5 |  |  |  | 81.5 | 54.0 | 24.5 | 80.9 | 67.1 | top, guide |  |
| 13 | Talisman of Evasion (13177) | 73.8 |  |  |  | 73.8 | 43.1 | 79.8 | 55.7 | 80.4 | top, guide |  |
| 14 | Pendant of Celerity (22340) | 80.3 |  |  |  | 80.3 | 40.9 | 25.4 | 78.6 | 77.0 | top |  |
| 15 | Evil Eye Pendant (18381) | 59.5 |  |  |  | 59.5 | 31.6 | 63.4 | 61.7 | 76.3 | top, guide |  |
| 16 | Nacreous Shell Necklace (22403) | 72.7 |  |  |  | 72.7 | 46.6 | 17.5 | 74.2 | 59.9 | top |  |
| 17 | Sentimental Locket (276740) | 72.0 |  |  |  | 72.0 | 42.7 | 16.7 | 66.1 | 58.1 | top |  |
| 18 | Sentinel's Medallion (19538) | 55.4 |  |  |  | 55.4 | 34.2 | 52.6 | 55.7 | 68.1 | top |  |
| 19 | Verek's Collar (11755) | 64.7 |  |  |  | 64.7 | 46.9 | 67.0 | 46.4 | 61.2 | top |  |
| 20 | King's Covenant (278495) | 63.7 |  |  |  | 63.7 | 38.1 | 4.8 | 65.8 | 51.7 | top |  |
| 21 | Eskhandar's Collar (18205) | 45.2 |  |  | 5.0 | 50.2 | 36.5 | 40.1 | 62.7 | 53.7 | top |  |
| 22 | Artifact Seeker's Pendant (277202) | 55.6 |  |  |  | 55.6 | 42.8 | 51.2 | 56.6 | 60.5 | top |  |
| 23 | Prismatic Pendant of Eluding (12048, suffix 1773) | 54.2 |  |  |  | 54.2 | 29.2 | 55.9 | 33.9 | 59.6 | top |  |
| 24 | Riptide Pendant (278933) | 46.8 |  |  |  | 46.8 | 33.4 | 36.0 | 59.4 | 50.1 | top |  |
| 25 | Medallion of Grand Marshal Morris (13091) | 51.4 |  |  |  | 51.4 | 38.9 | 57.2 | 55.8 | 54.0 | top, guide |  |
| 26 | Whisperchain Amulet (278453) | 48.8 |  |  |  | 48.8 | 32.9 | 40.1 | 56.8 | 52.4 | top |  |
| 27 | Jungle Necklace of Eluding (12046, suffix 1769) | 51.9 |  |  |  | 51.9 | 28.2 | 53.7 | 31.6 | 56.4 | top |  |
| 30 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 49.7 |  |  |  | 49.7 | 27.3 | 51.5 | 29.4 | 53.1 | top |  |
| 31 | Swamp Pendant of Eluding (12045, suffix 1766) | 49.7 |  |  |  | 49.7 | 27.3 | 51.5 | 29.4 | 53.1 | top |  |
| 34 | Granite Necklace of Eluding (12036, suffix 1760) | 45.1 |  |  |  | 45.1 | 25.4 | 47.1 | 24.9 | 46.7 | top |  |
| 35 | Mark of Captivity (287024) | 47.3 |  |  |  | 47.3 | 39.8 | 47.9 | 50.2 | 47.1 | top |  |
| 36 | Arctic Pendant of Eluding (12044, suffix 1763) | 47.4 |  |  |  | 47.4 | 26.3 | 49.3 | 27.2 | 49.9 | top |  |
| 38 | Obsidian Pendant of Eluding (12035, suffix 1760) | 45.1 |  |  |  | 45.1 | 25.4 | 47.1 | 24.9 | 46.7 | top |  |
| 73 | Lei of Lilies (1315) | 21.3 |  |  |  | 21.3 | 20.0 | 19.6 | 22.0 | 19.9 | unvalued: unmodelled use |  |

## shoulder (37 of 1110 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 218.1 |  |  | 34.8 | 252.9 | 218.3 | 250.1 | 246.4 | 242.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Spaulders of Lost Paths (278421) | 225.2 |  |  |  | 225.2 | 166.3 | 166.0 | 213.8 | 209.0 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 187.7 |  |  | 34.8 | 222.5 | 194.3 | 220.2 | 216.8 | 211.7 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 216.1 |  |  |  | 216.1 | 179.5 | 217.0 | 211.7 | 209.2 | top |  |
| 5 | Auroral Epaulets (278607) | 211.9 |  |  |  | 211.9 | 154.3 | 98.6 | 203.0 | 170.3 | top |  |
| 6 | Twin Fang Mantle (278660) | 204.8 |  |  |  | 204.8 | 164.7 | 170.8 | 196.5 | 191.1 | top |  |
| 7 | Highlander's Leather Shoulders (20059) | 194.9 |  |  | 8.6 | 203.5 | 170.0 | 194.6 | 192.6 | 197.6 | top, current |  |
| 8 | Theramore Pauldrons (271955) | 188.9 |  |  |  | 188.9 | 134.1 | 178.1 | 190.0 | 201.5 | top |  |
| 9 | Truestrike Shoulders (12927) | 195.7 |  |  |  | 195.7 | 149.7 | 110.9 | 185.7 | 159.6 | top, guide |  |
| 10 | Highlander's Lizardhide Shoulders (20060) | 181.3 |  |  | 5.4 | 186.7 | 161.1 | 178.2 | 178.1 | 175.8 | top |  |
| 11 | Grovekeeper Mantle (280993) | 179.8 |  |  | 6.0 | 185.8 | 162.2 | 177.8 | 178.5 | 172.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Deepburn Mantle (278946) | 172.4 |  |  |  | 172.4 | 119.8 | 83.3 | 179.4 | 149.5 | top |  |
| 13 | Feralheart Pauldrons (226798) | 175.3 |  |  | 3.5 | 178.8 | 153.8 | 175.5 | 171.9 | 167.9 | top, guide |  |
| 14 | Shadowcraft Spaulders (16708) | 158.4 |  |  | 10.3 | 168.8 | 128.3 | 154.6 | 159.6 | 171.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Feralheart Spaulders (226778) | 164.7 |  |  | 3.5 | 168.1 | 137.4 | 112.3 | 162.1 | 139.9 | top |  |
| 16 | Grovekeeper Shoulderpads (280999) | 137.0 |  |  | 30.2 | 167.2 | 155.2 | 165.0 | 158.7 | 148.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 17 | Death's Clutch (14503) | 167.1 |  |  |  | 167.1 | 131.5 | 130.4 | 159.6 | 152.3 | top |  |
| 18 | Grovekeeper Mantle (273890) | 155.3 |  |  | 6.0 | 161.3 | 141.7 | 154.4 | 154.8 | 149.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 19 | Wyrmhide Spaulders (12082) | 160.0 |  |  |  | 160.0 | 116.2 | 77.8 | 150.2 | 127.6 | top |  |
| 20 | Wyrmtongue Shoulders (13358) | 154.4 |  |  |  | 154.4 | 117.5 | 150.8 | 145.2 | 159.5 | top |  |
| 21 | Golden Mantle of the Dawn (19058) | 157.5 |  |  |  | 157.5 | 134.9 | 151.0 | 149.9 | 149.3 | top |  |
| 22 | Dreamless Sky Epaulets (278441) | 155.3 |  |  |  | 155.3 | 116.4 | 77.9 | 153.9 | 128.6 | top |  |
| 23 | Stormshroud Shoulders (15058) | 148.0 |  |  | 3.4 | 151.3 | 119.9 | 144.9 | 134.9 | 137.7 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 24 | Grovekeeper Shoulderpads (273886) | 120.8 |  |  | 30.2 | 151.0 | 139.8 | 149.2 | 143.1 | 134.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 25 | Spaulders of the Unseen (13116) | 143.9 |  |  |  | 143.9 | 108.9 | 140.9 | 135.4 | 149.0 | top |  |
| 26 | Feralheart Epaulets (226790) | 143.4 |  |  | 3.5 | 146.9 | 120.9 | 139.3 | 145.8 | 142.0 | top |  |
| 29 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 138.1 |  |  |  | 138.1 | 113.8 | 133.0 | 129.7 | 133.5 | guide |  |
| 30 | Flamescarred Shoulders (18374) | 137.9 |  |  |  | 137.9 | 115.4 | 133.5 | 129.4 | 132.1 | top |  |
| 35 | Grovekeeper Pauldrons (280976) | 132.3 |  |  |  | 132.3 | 124.4 | 128.9 | 125.4 | 112.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Grovekeeper Pauldrons (273894) | 116.1 |  |  |  | 116.1 | 109.1 | 113.1 | 109.9 | 98.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 48 | Defias Enforcer's Shoulderpads (276741) | 114.3 |  |  |  | 114.3 | 101.8 | 106.7 | 113.2 | 101.3 | unvalued: set not in the sim |  |
| 51 | Feralheart Mantle (226785) | 109.0 |  |  | 3.5 | 112.4 | 106.4 | 110.4 | 106.8 | 96.2 | set partner |  |
| 55 | Wildheart Spaulders (16718) | 97.1 |  |  | 10.3 | 107.4 | 102.1 | 105.9 | 103.1 | 93.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Mantle (16701) | 69.3 |  |  | 9.8 | 79.2 | 76.0 | 76.9 | 79.5 | 71.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Magister's Mantle (16689) | 52.1 |  |  | 9.8 | 62.0 | 59.6 | 61.0 | 62.7 | 55.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Mantle (16695) | 47.7 |  |  | 9.8 | 57.6 | 55.1 | 56.9 | 57.5 | 51.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Twilight Cultist Mantle (20406) | 35.5 |  |  |  | 35.5 | 33.3 | 35.4 | 31.5 | 28.8 | unvalued: set not in the sim |  |

## back (30 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 212.6 |  |  |  | 212.6 | 144.8 | 135.8 | 183.2 | 172.8 | top | yes |
| 2 | Omenfur Pelt (278962) | 167.7 |  |  |  | 167.7 | 106.5 | 94.2 | 162.7 | 160.9 | top, guide |  |
| 3 | Regent's Veil (278550) | 154.8 |  |  |  | 154.8 | 118.8 | 98.6 | 153.1 | 133.9 | top |  |
| 4 | Cloak of the Unerring (278412) | 145.5 |  |  |  | 145.5 | 105.9 | 86.2 | 141.4 | 130.3 | top |  |
| 5 | Eskhandar's Pelt (18204) | 126.9 |  |  | 5.0 | 131.9 | 90.4 | 68.3 | 139.4 | 117.3 | top |  |
| 6 | Stalwart Cloak (272415) | 127.4 |  |  |  | 127.4 | 96.4 | 68.9 | 122.8 | 105.3 | top, guide |  |
| 7 | Shifting Cloak (18511) | 118.9 |  |  |  | 118.9 | 80.3 | 118.5 | 95.5 | 125.1 | top, current |  |
| 8 | Astral Veil (278539) | 116.9 |  |  |  | 116.9 | 86.9 | 55.9 | 116.1 | 97.1 | top |  |
| 9 | Howler's Furs (272414) | 113.3 |  |  |  | 113.3 | 83.8 | 55.7 | 109.6 | 93.3 | top, guide |  |
| 10 | Decayer's Drape (278270) | 110.0 |  |  |  | 110.0 | 78.1 | 56.0 | 104.3 | 92.4 | top |  |
| 11 | Phantom Commander Cloak (278259) | 87.7 |  |  |  | 87.7 | 55.2 | 85.3 | 83.4 | 103.3 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 90.4 |  |  |  | 90.4 | 72.0 | 85.7 | 89.6 | 93.2 | top |  |
| 13 | Shadow Prowler's Cloak (22269) | 83.1 |  |  |  | 83.1 | 59.0 | 80.3 | 80.1 | 91.7 | top |  |
| 14 | Drape of the Black Thorn (278215) | 82.3 |  |  |  | 82.3 | 66.3 | 71.4 | 91.6 | 79.6 | top |  |
| 15 | Cloak of Flames (3475) | 88.2 |  |  |  | 88.2 | 60.1 | 34.0 | 83.4 | 69.7 | top |  |
| 16 | Stoneskin Gargoyle Cape (13397) | 88.1 |  |  |  | 88.1 | 73.1 | 82.9 | 85.3 | 86.9 | top, guide |  |
| 17 | Cloak of the Tidemistress (276737) | 88.0 |  |  |  | 88.0 | 70.9 | 57.3 | 84.9 | 73.9 | top |  |
| 18 | Redoubt Cloak (18495) | 85.1 |  |  |  | 85.1 | 73.2 | 87.4 | 85.9 | 80.3 | top, guide |  |
| 19 | Pale Moon Cloak (18734) | 86.9 |  |  |  | 86.9 | 72.1 | 67.0 | 79.3 | 74.9 | top |  |
| 20 | Arcanoweave Cloak (272411) | 86.0 |  |  |  | 86.0 | 59.9 | 32.1 | 84.4 | 69.4 | top |  |
| 21 | Fel Cape (279269) | 76.2 |  |  |  | 76.2 | 60.3 | 66.8 | 85.4 | 73.9 | top |  |
| 22 | Cloak of Wild Majesty (280205) | 75.1 |  |  |  | 75.1 | 63.5 | 69.6 | 82.4 | 64.4 | top |  |
| 23 | Predator's Shroud (287044) | 80.8 |  |  |  | 80.8 | 65.1 | 76.9 | 78.7 | 82.0 | top |  |
| 24 | The Emperor's New Cape (11930) | 78.7 |  |  |  | 78.7 | 64.2 | 75.3 | 76.7 | 78.9 | top |  |
| 25 | Blisterbane Wrap (12552) | 70.0 |  |  |  | 70.0 | 46.3 | 68.3 | 63.9 | 78.8 | top |  |
| 26 | Cloak of the Honor Guard (20073) | 78.1 |  |  |  | 78.1 | 67.6 | 73.4 | 75.6 | 74.6 | top |  |
| 27 | Cape of the Black Baron (13340) | 69.0 |  |  |  | 69.0 | 47.2 | 66.5 | 65.5 | 77.5 | top |  |
| 29 | Bloodmoon Cloak (12967) | 75.9 |  |  |  | 75.9 | 68.0 | 75.2 | 74.7 | 69.2 | top |  |
| 34 | Phantasmal Cloak (18689) | 70.6 |  |  |  | 70.6 | 66.3 | 65.2 | 67.6 | 61.4 | top |  |
| 35 | Cloak of Warding (18413) | 69.8 |  |  |  | 69.8 | 60.4 | 69.6 | 66.2 | 62.5 | top, guide |  |

## chest (37 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 412.4 |  |  |  | 412.4 | 263.4 | 247.2 | 374.0 | 375.9 | top |  |
| 2 | Tunic of the Restless (278449) | 326.1 |  |  |  | 326.1 | 236.9 | 249.6 | 305.1 | 310.9 | top |  |
| 3 | Grovekeeper Armor (280988) | 269.6 |  |  | 34.8 | 304.4 | 264.1 | 300.1 | 294.1 | 288.1 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Breastplate of Bloodthirst (12757) | 296.6 |  |  |  | 296.6 | 221.6 | 234.0 | 282.9 | 285.4 | top |  |
| 5 | Vest of the Lightless Sky (278509) | 287.1 |  |  |  | 287.1 | 209.5 | 215.6 | 290.3 | 273.9 | top |  |
| 6 | Grovekeeper Vest (281000) | 256.1 |  |  | 30.2 | 286.3 | 242.1 | 211.4 | 275.8 | 242.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Dreambound Husk (278429) | 277.0 |  |  |  | 277.0 | 234.2 | 275.6 | 268.4 | 263.9 | top |  |
| 8 | Dawn Armor (252483) | 267.3 |  |  |  | 267.3 | 173.4 | 203.8 | 263.2 | 274.0 | top |  |
| 9 | Feralheart Armor (226804) | 253.1 |  |  | 3.5 | 256.5 | 221.9 | 248.5 | 246.0 | 240.1 | top, current |  |
| 10 | Grovekeeper Leathers (280994) | 249.7 |  |  | 6.0 | 255.7 | 213.6 | 245.8 | 244.3 | 246.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Shadowcraft Tunic (16721) | 240.5 |  |  | 10.3 | 250.9 | 187.1 | 203.2 | 237.6 | 243.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 208.1 |  |  | 3.5 | 211.6 | 170.4 | 198.5 | 213.4 | 207.6 | top |  |
| 13 | Spiderchitin Wrap (280016) | 174.0 |  | 38.5 |  | 212.5 | 201.9 | 205.3 | 202.4 | 187.5 | top |  |
| 14 | Songbird Blouse (13378) | 207.9 |  |  |  | 207.9 | 176.8 | 205.9 | 200.7 | 196.8 | top, guide |  |
| 15 | Robe of Withered Boughs (278236) | 200.4 |  |  |  | 200.4 | 146.1 | 90.7 | 196.6 | 164.2 | top |  |
| 16 | Cadaverous Armor (14637) | 165.9 |  |  | 31.9 | 197.8 | 182.5 | 192.9 | 177.0 | 173.4 | top |  |
| 17 | Timbermaw Tunic (252484) | 193.9 |  |  |  | 193.9 | 150.7 | 180.9 | 192.3 | 193.3 | top, guide |  |
| 18 | Ghansurok Hide Tunic (275708) | 191.5 |  |  |  | 191.5 | 147.2 | 186.0 | 178.6 | 192.5 | top |  |
| 19 | Robes of Dark Summons (280057) | 185.4 |  |  |  | 185.4 | 135.5 | 85.8 | 180.2 | 151.9 | top |  |
| 20 | Adventurer's Tunic of the Champion (10264, suffix 990595) | 177.8 |  |  |  | 177.8 | 161.2 | 176.2 | 170.4 | 157.1 | top |  |
| 20 | Adventurer's Tunic of the Monkey (10264, suffix 638) | 184.8 |  |  |  | 184.8 | 150.6 | 179.8 | 174.1 | 180.9 | top |  |
| 21 | Supreme Breastplate of the Champion (15442, suffix 990595) | 177.8 |  |  |  | 177.8 | 161.2 | 176.2 | 170.4 | 157.1 | top |  |
| 21 | Supreme Breastplate of the Monkey (15442, suffix 638) | 184.8 |  |  |  | 184.8 | 150.6 | 179.8 | 174.1 | 180.9 | top |  |
| 22 | Mighty Tunic of the Champion (10151, suffix 990575) | 173.6 |  |  |  | 173.6 | 157.3 | 172.4 | 166.2 | 153.3 | top |  |
| 22 | Mighty Tunic of the Monkey (10151, suffix 638) | 183.6 |  |  |  | 183.6 | 149.5 | 178.6 | 173.0 | 180.0 | top |  |
| 23 | Grovekeeper Chestguard (280974) | 183.3 |  |  |  | 183.3 | 172.1 | 178.4 | 174.5 | 155.9 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 24 | Hyena Hide Jerkin (18478) | 181.6 |  |  |  | 181.6 | 146.0 | 183.0 | 174.0 | 178.7 | top |  |
| 25 | Defias Enforcer's Chest (287020) | 180.5 |  |  |  | 180.5 | 143.7 | 174.7 | 170.0 | 180.9 | top, unvalued: set not in the sim |  |
| 27 | Tombstone Breastplate (13944) | 164.8 |  |  |  | 164.8 | 132.8 | 147.7 | 176.7 | 154.0 | top |  |
| 33 | Feralheart Embrace (226783) | 167.9 |  |  | 3.5 | 171.3 | 161.9 | 165.6 | 161.6 | 146.1 | top |  |
| 43 | Stormshroud Armor (15056) | 156.2 |  |  | 3.4 | 159.6 | 116.8 | 148.8 | 151.1 | 149.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 44 | Feralheart Vest (226776) | 155.4 |  |  | 3.5 | 158.8 | 146.9 | 157.6 | 149.2 | 139.0 | set partner |  |
| 52 | Wildheart Vest (16706) | 135.5 |  |  | 10.3 | 145.8 | 137.8 | 143.5 | 138.4 | 125.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Robe (16700) | 99.9 |  |  | 9.8 | 109.8 | 100.8 | 106.9 | 107.0 | 98.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Robe (16690) | 82.3 |  |  | 9.8 | 92.1 | 87.8 | 90.0 | 91.8 | 81.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Magister's Robes (16688) | 73.8 |  |  | 9.8 | 83.7 | 80.5 | 82.3 | 84.3 | 74.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Twilight Cultist Robe (20407) | 47.1 |  |  |  | 47.1 | 44.2 | 47.0 | 41.8 | 38.3 | unvalued: set not in the sim |  |

## wrist (31 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 208.4 |  |  |  | 208.4 | 139.0 | 123.9 | 200.1 | 195.0 | top | yes |
| 2 | Astral Bindings (278300) | 191.2 |  |  |  | 191.2 | 146.8 | 146.6 | 172.7 | 161.1 | top |  |
| 3 | Stillwind's Bindings (278502) | 174.6 |  |  |  | 174.6 | 123.2 | 117.2 | 166.8 | 163.2 | top |  |
| 4 | Blackmist Armguards (12966) | 143.4 |  |  |  | 143.4 | 109.9 | 86.0 | 134.2 | 118.9 | top, current |  |
| 5 | Forest Stalker's Bracers (19587) | 122.0 |  |  |  | 122.0 | 92.2 | 117.4 | 116.2 | 128.2 | top |  |
| 6 | Dreamsap Wristguards (278542) | 127.7 |  |  |  | 127.7 | 98.6 | 72.6 | 123.5 | 105.0 | top |  |
| 7 | Bands of the Abyss (278435) | 116.7 |  |  |  | 116.7 | 89.5 | 112.9 | 110.6 | 120.9 | top |  |
| 8 | Feralheart Wristguards (226796) | 111.5 |  |  | 3.5 | 115.0 | 99.4 | 112.6 | 111.8 | 108.8 | top, guide |  |
| 9 | Forest Stalker's Bracers (19589) | 106.9 |  |  |  | 106.9 | 80.4 | 103.0 | 101.8 | 112.8 | top |  |
| 10 | Black Court Bindings (279047) | 110.0 |  |  |  | 110.0 | 84.5 | 54.9 | 109.1 | 92.0 | top |  |
| 11 | Shadowcraft Bracers (16710) | 92.5 |  |  | 10.3 | 102.8 | 79.3 | 100.4 | 97.9 | 107.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Moonwake Bands (278210) | 106.0 |  |  |  | 106.0 | 78.6 | 50.5 | 103.7 | 87.7 | top |  |
| 13 | Magistrate's Cuffs (18726) | 102.3 |  |  |  | 102.3 | 89.3 | 104.5 | 101.0 | 94.2 | top |  |
| 14 | Yeti Hide Bracers (19113) | 101.1 |  |  |  | 101.1 | 85.4 | 96.8 | 96.6 | 97.2 | top |  |
| 15 | Malefic Bracers (18700) | 99.2 |  |  |  | 99.2 | 83.9 | 97.3 | 96.0 | 94.9 | top, guide |  |
| 16 | Feralheart Bands (226788) | 94.1 |  |  | 3.5 | 97.5 | 82.4 | 93.7 | 94.3 | 94.6 | top |  |
| 17 | Bracers of the Eclipse (18375) | 97.4 |  |  |  | 97.4 | 79.7 | 93.3 | 92.6 | 96.1 | top |  |
| 18 | Wristguards of Renown (22204) | 96.8 |  |  |  | 96.8 | 79.2 | 92.9 | 92.3 | 95.7 | top |  |
| 19 | Deepfury Bracers (13120) | 88.1 |  |  |  | 88.1 | 65.0 | 85.7 | 83.2 | 93.6 | top |  |
| 20 | Darkwater Bracers of the Monkey (10800, suffix 609) | 89.0 |  |  |  | 89.0 | 69.7 | 86.6 | 81.1 | 89.0 | top |  |
| 21 | Cinderhide Armsplints of the Monkey (11764, suffix 611) | 87.6 |  |  |  | 87.6 | 70.2 | 85.0 | 83.1 | 87.4 | top |  |
| 22 | Adventurer's Bracers of the Champion (10256, suffix 990421) | 81.1 |  |  |  | 81.1 | 73.3 | 80.2 | 78.4 | 72.3 | top |  |
| 22 | Adventurer's Bracers of the Monkey (10256, suffix 611) | 85.7 |  |  |  | 85.7 | 68.5 | 83.1 | 81.4 | 85.9 | top |  |
| 23 | Mighty Armsplints of the Monkey (10147, suffix 609) | 83.0 |  |  |  | 83.0 | 65.9 | 80.6 | 78.7 | 83.4 | top |  |
| 27 | Tattered Explorer's Cuffs (287039) | 79.8 |  |  |  | 79.8 | 75.6 | 76.3 | 76.3 | 69.2 | top |  |
| 44 | Feralheart Wraps (226775) | 65.5 |  |  | 3.5 | 69.0 | 65.8 | 67.7 | 66.7 | 59.9 | set partner |  |
| 45 | Feralheart Bindings (226782) | 65.5 |  |  | 3.5 | 68.9 | 65.6 | 67.7 | 66.2 | 59.6 | set partner |  |
| 57 | Wildheart Bracers (16714) | 47.6 |  |  | 10.3 | 58.0 | 55.5 | 57.2 | 56.1 | 50.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Dreadmist Bracers (16703) | 42.9 |  |  | 9.8 | 52.7 | 50.6 | 51.1 | 53.5 | 48.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Devout Bracers (16697) | 36.4 |  |  | 9.8 | 46.2 | 44.4 | 45.1 | 46.1 | 41.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Magister's Bindings (16683) | 36.0 |  |  | 9.8 | 45.9 | 41.9 | 45.3 | 45.0 | 42.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (34 of 1170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 330.9 |  |  |  | 330.9 | 232.2 | 231.9 | 288.3 | 281.4 | top |  |
| 2 | Grovekeeper Gauntlets (280991) | 259.4 |  |  | 34.8 | 294.2 | 236.1 | 239.5 | 269.9 | 253.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 3 | Gloves of Bitter Service (278464) | 291.8 |  |  |  | 291.8 | 215.8 | 194.4 | 271.7 | 245.6 | top |  |
| 4 | Grovekeeper Gauntlets (273897) | 218.5 |  |  | 34.8 | 253.3 | 205.6 | 207.9 | 232.8 | 218.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Songwood Grasps (278941) | 233.4 |  |  |  | 233.4 | 169.8 | 124.8 | 233.9 | 190.1 | top |  |
| 6 | Godhunter Grips (278390) | 199.1 |  |  |  | 199.1 | 153.4 | 165.1 | 190.2 | 192.3 | top |  |
| 7 | Gloves of Stolen Divinity (280209) | 179.7 |  |  |  | 179.7 | 131.9 | 167.4 | 182.2 | 188.4 | top |  |
| 8 | Feralheart Grips (226802) | 182.5 |  |  | 3.5 | 186.0 | 149.0 | 188.3 | 162.2 | 176.6 | top, current |  |
| 9 | Theramore Gloves (271948) | 177.8 |  |  |  | 177.8 | 135.0 | 171.3 | 169.6 | 186.3 | top |  |
| 10 | Grovekeeper Mitts (280997) | 166.4 |  |  | 6.0 | 172.4 | 142.6 | 165.2 | 166.2 | 168.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Devilsaur Gauntlets (15063) | 104.0 |  |  | 57.6 | 161.6 | 144.4 | 151.5 | 166.8 | 153.6 | top |  |
| 12 | Theramore Gloves (271949) | 152.2 |  |  |  | 152.2 | 115.8 | 146.8 | 145.1 | 159.2 | top |  |
| 13 | Quickdraw Gloves (18377) | 154.5 |  |  |  | 154.5 | 123.5 | 157.0 | 141.8 | 149.1 | top |  |
| 14 | Grovekeeper Mitts (273889) | 145.9 |  |  | 6.0 | 151.9 | 125.8 | 145.6 | 146.4 | 148.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Grovekeeper Grips (281003) | 118.8 |  |  | 30.2 | 149.0 | 143.4 | 145.7 | 145.8 | 132.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 16 | Vaelorian's Clutches (278264) | 148.7 |  |  |  | 148.7 | 119.6 | 143.9 | 140.3 | 147.9 | top |  |
| 17 | Plaguebat Fur Gloves (18744) | 146.6 |  |  |  | 146.6 | 115.6 | 145.8 | 136.4 | 145.6 | top |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 144.0 |  |  |  | 144.0 | 116.9 | 138.1 | 135.7 | 141.4 | top, guide |  |
| 18 | Slaghide Gauntlets of the Monkey (13258, suffix 625) | 143.9 |  |  |  | 143.9 | 118.0 | 137.9 | 135.7 | 140.2 | top |  |
| 19 | Stormshroud Gloves (21278) | 135.6 |  |  | 3.4 | 139.0 | 96.9 | 78.2 | 141.6 | 119.6 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 20 | Cadaverous Gloves (14640) | 105.5 |  |  | 31.9 | 137.4 | 131.1 | 132.0 | 130.5 | 121.9 | top |  |
| 21 | Grovekeeper Handguards (280965) | 129.9 |  |  |  | 129.9 | 110.7 | 119.7 | 136.6 | 118.4 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 22 | Shadowcraft Gloves (16712) | 124.8 |  |  | 10.3 | 135.1 | 111.1 | 131.0 | 128.2 | 134.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Grovekeeper Grips (273885) | 104.5 |  |  | 30.2 | 134.7 | 129.7 | 131.7 | 131.8 | 120.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 24 | Timbermaw Brawlers (19049) | 133.9 |  |  |  | 133.9 | 109.6 | 128.0 | 127.1 | 132.2 | top |  |
| 28 | Rothide Handguards (278430) | 128.7 |  |  |  | 128.7 | 119.2 | 125.4 | 119.7 | 111.9 | top |  |
| 29 | Feralheart Fists (226793) | 124.6 |  |  | 3.5 | 128.1 | 106.5 | 123.5 | 122.9 | 125.4 | set partner |  |
| 30 | Dreadmist Wraps (16705) | 117.2 |  |  | 9.8 | 127.0 | 97.0 | 70.6 | 124.6 | 106.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Grovekeeper Handguards (273893) | 115.5 |  |  |  | 115.5 | 97.1 | 105.8 | 122.5 | 106.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 63 | Feralheart Hands (226777) | 89.8 |  |  | 3.5 | 93.3 | 89.9 | 91.8 | 90.6 | 81.2 | set partner |  |
| 69 | Feralheart Gauntlets (226784) | 87.5 |  |  | 3.5 | 90.9 | 86.5 | 89.4 | 86.8 | 78.3 | set partner |  |
| 87 | Wildheart Gloves (16717) | 64.2 |  |  | 10.3 | 74.5 | 71.1 | 74.6 | 69.0 | 63.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Magister's Gloves (16684) | 48.9 |  |  | 9.8 | 58.8 | 56.6 | 57.6 | 58.9 | 53.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Gloves (16692) | 48.9 |  |  | 9.8 | 58.7 | 56.3 | 57.5 | 57.9 | 52.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (34 of 966 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 233.2 |  |  |  | 233.2 | 166.9 | 161.9 | 224.1 | 221.0 | top |  |
| 2 | Cord of Ancient Burden (278497) | 217.1 |  |  |  | 217.1 | 161.8 | 219.8 | 213.4 | 229.0 | top | yes |
| 3 | Moonsplitter Cord (278308) | 191.3 |  |  |  | 191.3 | 117.5 | 128.8 | 195.2 | 195.1 | top |  |
| 4 | Winterhide Cinch (278616) | 190.0 |  |  |  | 190.0 | 140.3 | 134.8 | 180.9 | 161.8 | top |  |
| 5 | Wildkeeper's Cord (278204) | 182.3 |  |  |  | 182.3 | 138.9 | 99.1 | 177.0 | 150.1 | top |  |
| 6 | Shifter's Belt (272396) | 153.2 |  |  |  | 153.2 | 115.7 | 147.3 | 146.3 | 161.5 | top, current |  |
| 7 | Feralheart Girdle (226789) | 157.3 |  |  | 3.5 | 160.7 | 123.5 | 118.5 | 155.4 | 147.9 | top, guide |  |
| 8 | Feralheart Waistguard (226797) | 156.0 |  |  | 3.5 | 159.4 | 132.8 | 158.8 | 156.3 | 155.4 | top, guide |  |
| 9 | Cadaverous Belt (14636) | 116.8 |  |  | 31.9 | 148.8 | 136.2 | 145.0 | 133.2 | 133.2 | top |  |
| 10 | Veilpiercer Girdle (280070) | 138.0 |  |  |  | 138.0 | 111.6 | 141.5 | 135.4 | 135.9 | top |  |
| 11 | Dinosaur Hide Belt (287040) | 139.7 |  |  |  | 139.7 | 116.3 | 133.3 | 132.5 | 134.7 | top, guide |  |
| 12 | Vosh'gajin's Strand (13962) | 138.0 |  |  |  | 138.0 | 101.7 | 136.9 | 125.5 | 131.0 | top |  |
| 13 | Belt of the Trickster (22325) | 128.6 |  |  |  | 128.6 | 94.5 | 125.3 | 121.7 | 136.9 | top |  |
| 14 | Frostbite Girdle (14502) | 128.6 |  |  |  | 128.6 | 102.8 | 124.3 | 122.5 | 129.1 | top |  |
| 15 | Shadowcraft Belt (16713) | 117.4 |  |  | 10.3 | 127.8 | 104.2 | 123.6 | 121.7 | 128.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Webwoven Sash (278659) | 128.2 |  |  |  | 128.2 | 98.9 | 71.4 | 128.1 | 107.9 | top |  |
| 17 | Mugger's Belt (18505) | 103.4 |  | 17.3 |  | 120.7 | 103.1 | 111.5 | 126.5 | 113.0 | top |  |
| 18 | Nagmara's Whipping Belt (11866) | 123.8 |  |  |  | 123.8 | 107.9 | 126.4 | 122.3 | 114.3 | top |  |
| 19 | Serpentine Sash (13118) | 125.5 |  |  |  | 125.5 | 101.3 | 120.5 | 119.9 | 125.5 | top |  |
| 20 | Might of the Timbermaw (19044) | 125.3 |  |  |  | 125.3 | 101.6 | 119.4 | 119.5 | 125.3 | top |  |
| 21 | Stormpike Leather Girdle (19093) | 122.1 |  |  |  | 122.1 | 102.8 | 116.9 | 116.5 | 117.7 | top |  |
| 22 | Highlander's Leather Girdle (20045) | 108.2 |  |  | 8.6 | 116.8 | 99.2 | 105.4 | 121.3 | 107.9 | top |  |
| 23 | Hivethrasher's Girdle (275614) | 118.8 |  |  |  | 118.8 | 102.4 | 114.0 | 113.4 | 111.0 | top, guide |  |
| 24 | Cloudrunner Girdle (13252) | 118.1 |  |  |  | 118.1 | 94.3 | 112.4 | 109.5 | 116.7 | top, guide |  |
| 25 | Girdle of Beastial Fury (11686) | 115.5 |  |  |  | 115.5 | 103.2 | 114.6 | 112.7 | 104.7 | top |  |
| 26 | Adventurer's Belt of the Monkey (10259, suffix 621) | 114.1 |  |  |  | 114.1 | 90.3 | 110.7 | 108.4 | 115.1 | top |  |
| 29 | Elderwild Waistcord (279252) | 112.9 |  |  |  | 112.9 | 107.0 | 109.4 | 107.6 | 97.7 | top |  |
| 33 | Highlander's Lizardhide Girdle (20046) | 95.6 |  |  | 5.4 | 101.0 | 83.8 | 91.9 | 108.4 | 94.0 | set partner |  |
| 34 | Feralheart Sash (226772) | 95.3 |  |  | 3.5 | 98.8 | 83.1 | 90.7 | 107.4 | 92.9 | set partner |  |
| 54 | Feralheart Cord (226780) | 88.1 |  |  | 3.5 | 91.6 | 86.9 | 89.6 | 88.3 | 79.3 | set partner |  |
| 60 | Wildheart Belt (16716) | 76.2 |  |  | 10.3 | 86.5 | 82.2 | 85.0 | 84.1 | 75.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Belt (16702) | 50.5 |  |  | 9.8 | 60.3 | 57.4 | 59.1 | 60.6 | 55.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Magister's Belt (16685) | 42.0 |  |  | 9.8 | 51.8 | 49.1 | 51.1 | 52.9 | 47.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Belt (16696) | 36.7 |  |  | 9.8 | 46.5 | 44.8 | 45.9 | 47.6 | 42.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (35 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dusksong Dungarees (278294) | 330.0 |  |  |  | 330.0 | 229.1 | 263.6 | 301.4 | 312.5 | top |  |
| 2 | Greatbear Legguards (278958) | 325.3 |  |  |  | 325.3 | 249.4 | 274.5 | 300.8 | 295.9 | top, guide |  |
| 3 | Grovekeeper Leggings (280989) | 261.3 |  |  | 34.8 | 296.1 | 250.6 | 291.4 | 287.3 | 287.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Nightsaber Leggings (279488) | 295.9 |  |  |  | 295.9 | 221.4 | 234.3 | 283.0 | 284.1 | top |  |
| 5 | Leggings of the White Summit (278319) | 273.9 |  |  |  | 273.9 | 216.9 | 188.5 | 273.8 | 237.1 | top |  |
| 6 | Leggings of Forgotten Duty (278248) | 267.0 |  |  |  | 267.0 | 222.8 | 244.3 | 253.4 | 236.5 | top |  |
| 7 | Grovekeeper Leggings (273896) | 223.7 |  |  | 34.8 | 258.5 | 219.8 | 254.5 | 250.9 | 250.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 8 | Sentinel's Leather Pants (22749) | 247.3 |  |  |  | 247.3 | 187.4 | 232.5 | 247.0 | 254.2 | top |  |
| 9 | Blademaster Leggings (12963) | 239.7 |  |  |  | 239.7 | 169.3 | 182.0 | 199.1 | 208.2 | top |  |
| 10 | Plaguehound Leggings (18736) | 238.0 |  |  |  | 238.0 | 165.0 | 179.8 | 225.7 | 234.8 | top |  |
| 11 | Feralheart Legguards (226799) | 230.7 |  |  | 3.5 | 234.2 | 201.0 | 231.8 | 228.9 | 222.0 | top, current |  |
| 12 | Grovekeeper Kilt (280995) | 220.4 |  |  | 6.0 | 226.4 | 193.2 | 216.8 | 217.6 | 214.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Warstrife Leggings (11821) | 217.0 |  |  |  | 217.0 | 177.7 | 218.5 | 191.2 | 202.7 | top, guide |  |
| 14 | Dreadspun Legwraps (278934) | 208.6 |  |  |  | 208.6 | 149.7 | 117.6 | 210.7 | 182.6 | top |  |
| 15 | Sentinel's Lizardhide Pants (22750) | 207.0 |  |  |  | 207.0 | 184.0 | 197.3 | 200.4 | 191.8 | top |  |
| 16 | Devilsaur Leggings (15062) | 144.7 |  |  | 57.6 | 202.3 | 182.6 | 190.4 | 204.7 | 188.2 | top |  |
| 17 | Grovekeeper Kilt (273888) | 193.2 |  |  | 6.0 | 199.2 | 170.0 | 190.6 | 191.7 | 189.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 18 | Cadaverous Leggings (14638) | 166.6 |  |  | 31.9 | 198.5 | 182.9 | 192.8 | 179.8 | 175.7 | top |  |
| 19 | Grovekeeper Trousers (281001) | 166.9 |  |  | 30.2 | 197.1 | 188.3 | 192.6 | 191.2 | 173.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Shadowcraft Pants (16709) | 178.4 |  |  | 10.3 | 188.7 | 148.1 | 184.4 | 178.4 | 193.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Wildweave Pants (278389) | 190.7 |  |  |  | 190.7 | 145.7 | 101.3 | 189.9 | 159.5 | top |  |
| 22 | Leggings of Freedom and Sorrow (270115) | 188.4 |  |  |  | 188.4 | 150.2 | 189.6 | 182.7 | 187.9 | top |  |
| 23 | Defias Enforcer's Legguards (276746) | 187.4 |  |  |  | 187.4 | 129.5 | 131.7 | 175.8 | 177.8 | top, unvalued: set not in the sim |  |
| 24 | Warbear Woolies (15065) | 176.6 |  |  |  | 176.6 | 145.2 | 168.8 | 167.6 | 173.8 | guide |  |
| 25 | Grovekeeper Trousers (273884) | 144.3 |  |  | 30.2 | 174.5 | 167.0 | 170.6 | 169.6 | 154.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 28 | Feralheart Trousers (226791) | 170.2 |  |  | 3.5 | 173.7 | 151.6 | 167.4 | 165.9 | 162.0 | set partner |  |
| 31 | Grovekeeper Legguards (280971) | 166.8 |  |  |  | 166.8 | 156.8 | 162.0 | 159.9 | 142.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Stormshroud Pants (15057) | 140.9 |  |  | 3.4 | 144.3 | 102.5 | 133.5 | 137.5 | 137.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Grovekeeper Legguards (273892) | 144.2 |  |  |  | 144.2 | 135.5 | 140.0 | 138.3 | 123.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 50 | Wildheart Kilt (16719) | 131.7 |  |  | 10.3 | 142.1 | 135.1 | 137.9 | 136.1 | 123.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Magister's Leggings (16687) | 124.0 |  |  | 9.8 | 133.8 | 106.6 | 83.2 | 131.5 | 113.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Feralheart Pants (226787) | 130.1 |  |  | 3.5 | 133.5 | 126.6 | 131.0 | 127.2 | 114.5 | set partner |  |
| 71 | Feralheart Kilt (226779) | 126.0 |  |  | 3.5 | 129.5 | 124.6 | 127.7 | 124.4 | 111.7 | set partner |  |
| 112 | Dreadmist Leggings (16699) | 78.6 |  |  | 9.8 | 88.5 | 85.0 | 86.2 | 87.8 | 79.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Skirt (16694) | 72.1 |  |  | 9.8 | 82.0 | 78.5 | 80.1 | 80.9 | 73.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 224.3 |  |  | 34.8 | 259.1 | 219.1 | 214.2 | 252.6 | 230.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Ashleaf Treads (278409) | 255.3 |  |  |  | 255.3 | 205.1 | 188.7 | 249.1 | 221.5 | top | yes |
| 3 | Summitrider Footpads (278274) | 236.2 |  |  |  | 236.2 | 180.1 | 130.4 | 229.0 | 194.5 | top |  |
| 4 | Grovekeeper Treads (273899) | 196.2 |  |  | 34.8 | 231.0 | 196.0 | 191.8 | 225.2 | 205.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Grovekeeper Stompers (281002) | 182.0 |  |  | 30.2 | 212.2 | 179.2 | 154.8 | 205.5 | 181.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Stillwater Striders (278930) | 190.9 |  |  |  | 190.9 | 137.1 | 179.5 | 192.9 | 202.7 | top |  |
| 7 | Boots of Hidden Tracks (278503) | 187.4 |  |  |  | 187.4 | 140.2 | 182.9 | 176.7 | 196.4 | top |  |
| 8 | Grovewalker Treads (278211) | 194.5 |  |  |  | 194.5 | 136.5 | 137.2 | 183.2 | 184.4 | top |  |
| 9 | Foreststalker Treads (278480) | 186.0 |  |  |  | 186.0 | 138.4 | 174.4 | 188.4 | 192.6 | top |  |
| 10 | Drudge Boots (21532) | 192.5 |  |  |  | 192.5 | 158.6 | 183.7 | 181.7 | 184.0 | top, current |  |
| 11 | Grovekeeper Stompers (273887) | 161.3 |  |  | 30.2 | 191.5 | 161.9 | 139.9 | 185.5 | 163.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 12 | Grovekeeper Sandals (280996) | 182.7 |  |  | 6.0 | 188.7 | 152.0 | 181.5 | 180.5 | 188.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Ash Covered Boots (18716) | 174.3 |  |  |  | 174.3 | 134.1 | 175.4 | 147.7 | 169.0 | top, guide |  |
| 14 | Feralheart Treads (226803) | 170.2 |  |  | 3.5 | 173.6 | 152.1 | 168.6 | 167.9 | 162.1 | top, guide |  |
| 15 | Shadowcraft Boots (16711) | 154.6 |  |  | 10.3 | 164.9 | 123.6 | 145.4 | 156.5 | 166.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Grovekeeper Sandals (273891) | 159.3 |  |  | 6.0 | 165.3 | 133.7 | 159.1 | 158.0 | 164.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Cadaverous Walkers (14641) | 129.8 |  |  | 31.9 | 161.7 | 153.6 | 155.5 | 154.7 | 143.6 | top, guide |  |
| 18 | Highlander's Leather Boots (20052) | 150.2 |  |  | 8.6 | 158.8 | 135.1 | 152.6 | 150.5 | 152.0 | top |  |
| 19 | Boots of Ferocity (22472) | 152.2 |  |  |  | 152.2 | 126.8 | 151.6 | 147.2 | 146.7 | top, guide |  |
| 20 | Mongoose Boots (18506) | 144.9 |  |  |  | 144.9 | 108.6 | 141.5 | 136.5 | 151.5 | top |  |
| 21 | Dunestalker's Boots (20715) | 146.0 |  |  |  | 146.0 | 114.7 | 141.4 | 137.9 | 148.1 | top |  |
| 22 | Dawn Treaders (19052) | 147.5 |  |  |  | 147.5 | 121.9 | 141.8 | 140.7 | 144.4 | top |  |
| 23 | Highlander's Lizardhide Boots (20053) | 141.1 |  |  | 5.4 | 146.5 | 128.1 | 140.6 | 139.8 | 136.4 | top |  |
| 25 | Feralheart Walkers (226794) | 140.4 |  |  | 3.5 | 143.8 | 122.4 | 138.9 | 137.9 | 137.7 | set partner |  |
| 30 | Rootbinder's Boots (278456) | 133.2 |  |  |  | 133.2 | 125.6 | 129.5 | 127.6 | 114.6 | top |  |
| 39 | Grovekeeper Boots (280967) | 124.5 |  |  |  | 124.5 | 116.9 | 121.0 | 120.5 | 106.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 60 | Grovekeeper Boots (273895) | 109.5 |  |  |  | 109.5 | 102.8 | 106.4 | 105.9 | 93.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 61 | Defias Enforcer's Prowlers (287021) | 108.9 |  |  |  | 108.9 | 102.2 | 104.1 | 103.0 | 93.7 | unvalued: set not in the sim |  |
| 66 | Feralheart Galoshes (226774) | 101.5 |  |  | 3.5 | 105.0 | 101.2 | 103.5 | 101.8 | 91.1 | set partner |  |
| 67 | Feralheart Sandals (226781) | 101.2 |  |  | 3.5 | 104.6 | 99.2 | 102.9 | 99.5 | 89.8 | set partner |  |
| 71 | Wildheart Boots (16715) | 91.7 |  |  | 10.3 | 102.1 | 96.8 | 100.4 | 96.7 | 88.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Dreadmist Sandals (16704) | 71.9 |  |  | 9.8 | 81.8 | 78.3 | 79.0 | 81.1 | 73.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Devout Sandals (16691) | 54.7 |  |  | 9.8 | 64.5 | 61.6 | 63.1 | 63.2 | 57.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Magister's Boots (16682) | 50.5 |  |  | 9.8 | 60.3 | 58.3 | 59.4 | 60.1 | 54.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Stormcloth Boots (10039) | 49.1 |  |  |  | 49.1 | 46.9 | 47.4 | 47.4 | 42.9 | unvalued: set not in the sim |  |

## finger (39 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 145.4 |  |  |  | 145.4 | 98.6 | 98.9 | 131.6 | 124.3 | top, guide |  |
| 2 | Gloomrunner's Ring (278426) | 143.7 |  |  |  | 143.7 | 85.4 | 59.2 | 142.4 | 134.9 | top |  |
| 3 | Watcher's Signet of Vigilance (275980) | 141.1 |  |  |  | 141.1 | 94.6 | 94.9 | 127.1 | 120.3 | top |  |
| 4 | The Uncertain Circle (278945) | 141.0 |  |  |  | 141.0 | 81.4 | 93.4 | 124.8 | 139.0 | top |  |
| 5 | Ring of Root and Star (278506) | 138.0 |  |  |  | 138.0 | 92.6 | 83.2 | 120.7 | 113.3 | top |  |
| 6 | Band of Fallen Ambition (280212) | 137.1 |  |  |  | 137.1 | 76.4 | 47.1 | 134.9 | 129.0 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 133.2 |  |  |  | 133.2 | 88.1 | 86.7 | 118.7 | 112.4 | top |  |
| 8 | Band of the Better Half (284716) | 129.6 |  |  |  | 129.6 | 85.8 | 66.3 | 108.7 | 101.5 | top |  |
| 9 | Initiate's Signet of Vigilance (275971) | 121.0 |  |  |  | 121.0 | 77.6 | 74.5 | 105.8 | 100.4 | top |  |
| 10 | Don Julio's Band (19325) | 95.5 |  |  |  | 95.5 | 56.0 | 32.2 | 106.6 | 86.7 | top, guide |  |
| 11 | Cutthroat's Signet (272408) | 106.5 |  |  |  | 106.5 | 60.6 | 49.9 | 105.3 | 105.8 | top, current | yes |
| 12 | Warden's Signet of Ferocity (275981) | 100.2 |  |  |  | 100.2 | 71.6 | 41.2 | 100.2 | 84.4 | top |  |
| 13 | Ring of Last Light (278311) | 88.7 |  |  |  | 88.7 | 54.4 | 35.4 | 100.2 | 82.1 | top |  |
| 14 | Watcher's Signet of Ferocity (275976) | 96.6 |  |  |  | 96.6 | 68.1 | 38.1 | 96.5 | 81.1 | top |  |
| 15 | Band of the Bound Wyrm (278395) | 92.2 |  |  |  | 92.2 | 58.8 | 20.7 | 92.5 | 75.3 | top |  |
| 16 | Signet of Darkhallow (278981) | 91.3 |  |  |  | 91.3 | 57.7 | 25.8 | 91.7 | 76.8 | top |  |
| 17 | Tracker's Signet of Ferocity (275972) | 90.1 |  |  |  | 90.1 | 62.0 | 32.3 | 89.8 | 75.0 | top |  |
| 18 | Nordrassil's Ward (279518) | 85.9 |  |  |  | 85.9 | 73.0 | 85.4 | 89.4 | 83.7 | top |  |
| 19 | Ring of Violet Diamonds (278921) | 87.0 |  |  |  | 87.0 | 54.2 | 36.9 | 72.5 | 66.9 | top |  |
| 20 | Venomvessel Ring (280015) | 86.8 |  |  |  | 86.8 | 56.5 | 25.4 | 86.2 | 71.2 | top |  |
| 21 | Initiate's Signet of Ferocity (275968) | 86.4 |  |  |  | 86.4 | 58.5 | 29.1 | 86.1 | 71.6 | top |  |
| 22 | Tarnished Elven Ring (18500) | 82.4 |  |  |  | 82.4 | 42.4 | 28.0 | 79.6 | 78.9 | top |  |
| 25 | Drakeclaw Band of Eluding (10795, suffix 1769) | 66.5 |  |  |  | 66.5 | 38.2 | 71.1 | 47.7 | 72.4 | top |  |
| 28 | Ring of Awareness (272409) | 60.8 |  |  |  | 60.8 | 48.8 | 64.2 | 65.2 | 62.1 | top, guide |  |
| 29 | Basaltus' Seal (278269) | 61.4 |  |  |  | 61.4 | 52.2 | 61.6 | 65.0 | 60.8 | top |  |
| 30 | Myrmidon's Signet (2246) | 61.4 |  |  |  | 61.4 | 49.5 | 56.2 | 62.7 | 64.8 | top, current | yes |
| 31 | Ezra's Seal of Authenticity (276396) | 61.0 |  |  |  | 61.0 | 49.0 | 60.8 | 53.2 | 58.1 | top |  |
| 32 | Band of the Steadfast Hero (22331) | 57.0 |  |  |  | 57.0 | 47.0 | 58.7 | 60.7 | 57.3 | top, guide |  |
| 35 | Prismatic Band of Eluding (12017, suffix 1772) | 54.2 |  |  |  | 54.2 | 29.2 | 55.9 | 33.9 | 59.6 | top |  |
| 40 | Jungle Ring of Eluding (12016, suffix 1770) | 51.9 |  |  |  | 51.9 | 28.2 | 53.7 | 31.6 | 56.4 | top |  |
| 41 | Purified Loop (278927) | 49.7 |  |  |  | 49.7 | 40.9 | 51.6 | 54.4 | 50.4 | top |  |
| 43 | Dark Iron Ring of Eluding (11945, suffix 1766) | 49.7 |  |  |  | 49.7 | 27.3 | 51.5 | 29.4 | 53.1 | top |  |
| 44 | Arctic Ring of Eluding (12014, suffix 1766) | 49.7 |  |  |  | 49.7 | 27.3 | 51.5 | 29.4 | 53.1 | top |  |
| 46 | Band of Flesh (13373) | 51.8 |  |  |  | 51.8 | 45.0 | 47.0 | 52.5 | 50.9 | guide |  |
| 51 | Ring of Demonic Potency (18315) | 46.9 |  |  |  | 46.9 | 37.4 | 50.1 | 50.4 | 47.9 | guide |  |
| 54 | Ouroboros Ring (260216) | 48.1 |  |  |  | 48.1 | 45.0 | 42.6 | 47.9 | 43.3 | guide |  |
| 63 | Naglering (11669) | 48.3 | -3.6 |  |  | 44.7 | 36.8 | 45.2 | 46.6 | 43.6 | guide |  |
| 75 | Ring of Protection (15855) | 41.0 |  |  |  | 41.0 | 38.0 | 36.2 | 39.6 | 36.1 | guide |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (65 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 244.6 |  |  | 244.6 | 244.6 | 244.6 | 244.6 | 244.6 | top, current | yes |
| 2 | Infernal Lasso (219345) | 0.1 | 156.2 |  |  | 156.3 | 157.3 | 156.5 | 157.1 | 156.8 | top |  |
| 3 | Everlook Pathcarver (274759) | 4.8 | 138.8 |  |  | 143.6 | 141.2 | 141.7 | 142.4 | 140.8 | top |  |
| 4 | Smokey's Lighter (13171) | 0.0 | 102.3 |  |  | 102.3 | 102.3 | 102.3 | 102.3 | 102.3 | top |  |
| 5 | Darkmoon Card: Heroism (19287) | 0.0 | 101.6 |  |  | 101.6 | 101.6 | 101.6 | 101.6 | 101.6 | top | yes |
| 6 | Adaptive Combat Assistant (272437) | 85.5 | -4.5 |  |  | 81.0 | 42.5 | 27.1 | 60.9 | 57.6 | top, current |  |
| 7 | Stormpike Insignia Rank 6 (17904) | 67.6 |  |  |  | 67.6 | 41.3 | 72.3 | 27.5 | 61.3 | top, unvalued: unmodelled use |  |
| 8 | Prism of Duality (278304) | 69.1 |  |  |  | 69.1 | 37.7 | 4.1 | 67.6 | 53.8 | top |  |
| 9 | Everlook Delivery Bot (274760) | 0.0 | 67.8 |  |  | 67.8 | 67.8 | 67.8 | 67.8 | 67.8 | top |  |
| 10 | Seed of Eternity (278208) | 57.8 |  |  |  | 57.8 | 44.8 | 63.1 | 62.4 | 60.0 | top |  |
| 11 | Smolderweb's Eye (13213) | 58.8 |  |  |  | 58.8 | 32.0 | 4.2 | 57.2 | 45.3 | top |  |
| 12 | Second Wind (11819) | 0.1 | 57.7 |  |  | 57.8 | 58.4 | 57.9 | 58.3 | 58.1 | top |  |
| 13 | Defender's Grip Stabilizer (272440) | 47.3 |  |  |  | 47.3 | 32.3 | 56.5 | 52.3 | 52.1 | top, guide |  |
| 14 | The Hanging Thread (278939) | 46.8 |  |  |  | 46.8 | 40.1 | 42.9 | 40.0 | 43.4 | top |  |
| 15 | Cleansed Vilebranch Medallion (270275) | 45.5 |  |  |  | 45.5 | 27.0 | 6.6 | 44.7 | 36.2 | top, guide |  |
| 16 | Inverted Stopwatch (278975) | 26.7 |  |  |  | 26.7 | 12.7 | 20.9 | 37.6 | 20.6 | top |  |
| 17 | Smotts' Compass (4130) | 33.8 |  |  |  | 33.8 | 20.6 | 36.2 | 13.7 | 30.6 | top |  |
| 18 | Mark of Tyranny (13966) | 33.8 |  |  |  | 33.8 | 20.6 | 36.2 | 13.7 | 30.6 | top, guide |  |
| 19 | Stormpike Insignia Rank 3 (17901) | 33.8 |  |  |  | 33.8 | 20.6 | 36.2 | 13.7 | 30.6 | top, unvalued: unmodelled use |  |
| 20 | Stormpike Insignia Rank 4 (17902) | 33.8 |  |  |  | 33.8 | 20.6 | 36.2 | 13.7 | 30.6 | top, unvalued: unmodelled use |  |
| 21 | Stormpike Insignia Rank 5 (17903) | 33.8 |  |  |  | 33.8 | 20.6 | 36.2 | 13.7 | 30.6 | top, unvalued: unmodelled use |  |
| 22 | Arena Grand Master (19024) | 33.8 |  |  |  | 33.8 | 20.6 | 36.2 | 13.7 | 30.6 | top, unvalued: unmodelled use |  |
| 23 | Darkmoon Card: Maelstrom (19289) | 0.0 | 35.3 |  |  | 35.3 | 35.3 | 35.3 | 35.3 | 35.3 | top, guide |  |
| 24 | The Lion Horn of Stormwind (14557) | 29.1 |  |  |  | 29.1 | 19.9 | 34.8 | 32.2 | 32.0 | top, guide |  |
| 25 | Onyxia Blood Talisman (18406) | 29.1 |  |  |  | 29.1 | 19.9 | 34.8 | 32.2 | 32.0 | top |  |
| 26 | Bolt's Charged Eyeball (280032) | 0.0 | 32.9 |  |  | 32.9 | 32.9 | 32.9 | 32.9 | 32.9 | top, guide |  |
| 28 | Hand of Justice (11815) | 4.5 | 26.5 |  |  | 31.0 | 30.8 | 30.2 | 31.0 | 30.7 | top, guide |  |
| 30 | Cannonball Runner (13382) | 28.8 |  |  |  | 28.8 | 15.7 | 1.7 | 28.1 | 22.4 | guide: unmodelled use |  |
| 31 | Heart of Wyrmthalak (22321) | 0.0 | 28.2 |  |  | 28.2 | 28.2 | 28.2 | 28.2 | 28.2 | top, guide |  |
| 33 | Talisman of Arathor (20071) | 25.7 |  |  |  | 25.7 | 24.0 | 23.6 | 26.6 | 23.9 | top, unvalued: unmodelled use |  |
| 36 | Force of Will (11810) | 14.6 | 5.2 |  |  | 19.7 | 15.1 | 22.6 | 21.3 | 21.2 | guide |  |
| 37 | Talisman of Arathor (21117) | 21.4 |  |  |  | 21.4 | 20.0 | 19.6 | 22.2 | 19.9 | unvalued: unmodelled use |  |
| 40 | Ultra-Flash Shadow Reflector (18639) | 19.1 |  |  |  | 19.1 | 12.5 | 18.9 | 8.6 | 17.5 | unvalued: unmodelled use |  |
| 51 | Mark of the Chosen (17774) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | 8.6 | 8.6 | guide |  |
| 52 | Vigilance Charm (18370) | 8.3 |  |  |  | 8.3 | 8.1 | 6.8 | 8.5 | 7.7 | guide |  |
| 53 | Smoking Heart of the Mountain (11811) | 8.4 |  |  |  | 8.4 | 5.2 | 7.6 | 4.3 | 6.8 | guide |  |
| 65 | Heart of Noxxion (17744) | 2.9 |  |  |  | 2.9 | 1.5 | 1.8 | 2.2 | 1.2 | unvalued: unmodelled use |  |
| 71 | Thunderbrew's Boot Flask (744) | -0.1 |  |  |  | -0.1 | 0.0 | -0.0 | -0.1 | -0.0 | unvalued: unmodelled use |  |
| 72 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ankh of Life (1713) | -0.1 |  |  |  | -0.1 | 0.0 | -0.0 | -0.2 | -0.0 | unvalued: unmodelled use |  |
| 74 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |
| 81 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 82 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 114 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (62 of 887 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 24.6 | 310.7 |  |  | 335.3 | 328.4 | 332.5 | 335.4 | 339.1 | top, top two-hand, guide |  |
| 2 | Impervious Giant (11921) | 117.5 |  |  |  | 117.5 | 70.8 | 49.8 | 134.4 | 110.0 | top, top two-hand, guide |  |
| 3 | Sorlandris, Branch of a Thousand Shapes (278477) | 111.4 |  |  |  | 111.4 | 75.4 | 103.7 | 115.3 | 132.1 | top, top two-hand | yes |
| 4 | Stormwraith's Talon (278220) | 128.3 |  |  |  | 128.3 | 74.5 | 68.8 | 114.6 | 111.9 | top, top one-hand |  |
| 5 | Parallax (278671) | 94.6 |  |  |  | 94.6 | 84.0 | 84.7 | 124.8 | 89.9 | top, top two-hand |  |
| 6 | Soulrip Staff (278229) | 83.8 |  |  |  | 83.8 | 68.3 | 68.4 | 121.5 | 98.4 | top, top two-hand |  |
| 7 | Enchanted Battlehammer (12776) | 116.1 |  |  |  | 116.1 | 63.4 | 7.9 | 113.0 | 90.4 | top, top two-hand |  |
| 8 | Worldspine Maul (278427) | 98.3 |  |  |  | 98.3 | 84.0 | 83.4 | 114.5 | 99.2 | top, top two-hand |  |
| 9 | Ancient Verdict (278991) | 109.9 |  |  |  | 109.9 | 95.4 | 105.1 | 114.5 | 104.6 | top, top two-hand |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 103.5 |  |  |  | 103.5 | 83.0 | 47.4 | 114.3 | 93.2 | top, top two-hand |  |
| 11 | Ironbark Staff (20069) | 79.7 |  |  |  | 79.7 | 63.0 | 63.2 | 113.2 | 92.1 | top, top two-hand |  |
| 12 | Unyielding Maul (18531) | 107.0 |  |  |  | 107.0 | 89.4 | 106.9 | 109.0 | 103.0 | top, top two-hand, guide |  |
| 13 | Abysswalker Greathammer (280206) | 75.9 | 26.2 |  |  | 102.0 | 97.9 | 93.5 | 104.5 | 96.6 | top, top two-hand |  |
| 14 | Greenhammer (279261) | 101.4 |  |  |  | 101.4 | 62.9 | 44.6 | 100.8 | 94.4 | top, top one-hand, guide |  |
| 15 | Gallowsbough (278664) | 69.1 |  |  |  | 69.1 | 55.6 | 56.8 | 99.7 | 79.9 | top |  |
| 16 | The Unstoppable Force (19323) | 73.9 |  |  |  | 73.9 | 47.8 | 55.3 | 98.5 | 82.0 | top, current: unmodelled chance on hit |  |
| 17 | Staff of Sorrow (280082) | 87.0 |  |  |  | 87.0 | 55.9 | 7.6 | 93.7 | 73.0 | top |  |
| 18 | Fierce Mauler of the Champion (15266, suffix 990575) | 73.8 |  |  |  | 73.8 | 63.8 | 72.8 | 77.8 | 72.3 | top |  |
| 18 | Fierce Mauler of the Monkey (15266, suffix 635) | 79.4 |  |  |  | 79.4 | 53.0 | 74.9 | 80.2 | 93.7 | top, top two-hand |  |
| 19 | Brutehammer of the Champion (15267, suffix 990575) | 73.8 |  |  |  | 73.8 | 63.8 | 72.8 | 77.8 | 72.3 | top |  |
| 19 | Brutehammer of the Monkey (15267, suffix 635) | 79.4 |  |  |  | 79.4 | 53.0 | 74.9 | 80.2 | 93.7 | top, top two-hand |  |
| 20 | Dream's Divide (279513) | 82.3 |  |  |  | 82.3 | 65.4 | 28.5 | 91.4 | 73.8 | top, top one-hand |  |
| 21 | Secare'alas, Edge of Shattering Skies (278461) | 92.0 | -1.7 |  |  | 90.3 | 55.1 | 18.5 | 89.2 | 72.5 | top, top one-hand |  |
| 22 | Painbringer of the Monkey (15265, suffix 632) | 75.0 |  |  |  | 75.0 | 50.1 | 70.7 | 75.7 | 88.5 | top |  |
| 23 | Magus Long Staff of the Monkey (15276, suffix 632) | 75.0 |  |  |  | 75.0 | 50.1 | 70.7 | 75.7 | 88.5 | top, top two-hand |  |
| 24 | Solstice Staff of the Monkey (15278, suffix 632) | 75.0 |  |  |  | 75.0 | 50.1 | 70.7 | 75.7 | 88.5 | top |  |
| 25 | Mastersmith's Hammer (18048) | 79.9 |  |  |  | 79.9 | 60.5 | 25.7 | 85.6 | 69.8 | top, top one-hand |  |
| 26 | Bandalar's Grasp (278209) | 77.4 |  |  |  | 77.4 | 59.6 | 19.3 | 85.5 | 68.5 | top one-hand |  |
| 27 | Backbreaker of the Monkey (15264, suffix 629) | 70.5 |  |  |  | 70.5 | 47.1 | 66.6 | 71.3 | 83.3 | top |  |
| 30 | Shadowblade (2163) | 68.9 | 10.8 |  |  | 79.7 | 46.9 | 25.2 | 78.3 | 71.7 | top, top one-hand |  |
| 32 | Diviner Long Staff of the Monkey (15274, suffix 626) | 66.1 |  |  |  | 66.1 | 44.2 | 62.4 | 66.8 | 78.1 | top |  |
| 33 | Thaumaturgist Staff of the Monkey (15275, suffix 626) | 66.1 |  |  |  | 66.1 | 44.2 | 62.4 | 66.8 | 78.1 | top |  |
| 34 | Headmaster's Charge (13937) | 65.2 | 1.7 |  |  | 66.9 | 73.7 | 64.1 | 77.5 | 68.1 | top, top two-hand |  |
| 35 | Royal Mallet of the Monkey (15263, suffix 623) | 61.7 |  |  |  | 61.7 | 41.2 | 58.3 | 62.4 | 72.9 | top |  |
| 37 | Crackling Staff (19102) | 54.5 |  |  |  | 54.5 | 59.8 | 51.9 | 67.8 | 56.7 | top |  |
| 43 | Swiftstrike Cudgel (11964) | 57.4 |  |  |  | 57.4 | 29.9 | 13.7 | 56.2 | 51.9 | top one-hand |  |
| 44 | Edge of Obsession (278670) | 44.6 |  |  |  | 44.6 | 25.3 | 42.5 | 44.6 | 56.9 | top one-hand |  |
| 47 | Spire of the Stoneshaper (12532) | 43.6 |  |  |  | 43.6 | 48.5 | 41.7 | 54.2 | 45.5 | unvalued: unmodelled use |  |
| 48 | Sageclaw (20070) | 33.9 |  |  |  | 33.9 | 31.4 | 27.6 | 53.7 | 43.3 | top one-hand |  |
| 51 | Might of Hakkar (10838) | 52.3 |  |  |  | 52.3 | 37.7 | 23.3 | 52.5 | 44.3 | top one-hand |  |
| 52 | Scarlet Kris (5267) | 44.1 |  |  |  | 44.1 | 29.5 | 41.6 | 44.6 | 52.0 | top one-hand |  |
| 53 | Sentinel's Blade (19546) | 40.2 |  |  |  | 40.2 | 22.3 | 38.4 | 40.2 | 51.7 | top one-hand |  |
| 54 | Bagh Nakh (250618) | 40.2 |  |  |  | 40.2 | 22.3 | 38.4 | 40.2 | 51.7 | top one-hand |  |
| 55 | Fist of Revelation (280077) | 47.8 |  |  |  | 47.8 | 36.3 | 15.4 | 51.3 | 41.9 | top one-hand |  |
| 65 | Sentinel's Blade (19547) | 35.7 |  |  |  | 35.7 | 20.4 | 34.0 | 35.7 | 45.3 | top one-hand |  |
| 68 | Dire Nail of the Monkey (10828, suffix 603) | 37.9 |  |  |  | 37.9 | 24.7 | 36.0 | 35.6 | 44.0 | top one-hand |  |
| 75 | Bloodstrike Dagger of the Champion (15247, suffix 990241) | 34.3 |  |  |  | 34.3 | 29.5 | 34.1 | 36.3 | 33.8 | top one-hand |  |
| 78 | Hurley's Tankard (18044) | 37.0 |  |  |  | 37.0 | 28.7 | 34.6 | 37.8 | 40.0 | top one-hand |  |
| 85 | Fang of the Forlorn (278223) | 30.6 |  |  |  | 30.6 | 36.1 | 29.8 | 37.3 | 32.4 | top one-hand |  |
| 130 | Fist of Stone (17733) | 23.5 |  |  |  | 23.5 | 22.0 | 21.6 | 24.3 | 21.9 | unvalued: unmodelled chance on hit |  |
| 143 | Eskhandar's Right Claw (18203) | 0.0 | 13.4 |  | 5.0 | 18.4 | 18.4 | 18.4 | 18.4 | 18.4 | set partner |  |
| 155 | Enchanted Azsharite Felbane Staff (10698) | 14.8 |  |  |  | 14.8 | 14.4 | 12.1 | 15.1 | 13.8 | unvalued: unmodelled use |  |
| 159 | Hammer of the Titans (12796) | 12.4 |  |  |  | 12.4 | 12.1 | 10.1 | 12.7 | 11.5 | unvalued: unmodelled chance on hit |  |
| 175 | Fist of the Damned (10804) | 7.3 |  |  |  | 7.3 | 5.0 | 8.7 | 8.0 | 8.0 | unvalued: unmodelled chance on hit |  |
| 188 | Enchanted Azsharite Felbane Dagger (10697) | 6.7 |  |  |  | 6.7 | 6.5 | 5.5 | 6.8 | 6.2 | unvalued: unmodelled use |  |
| 194 | Fist of Stone (17943) | 5.8 |  |  |  | 5.8 | 5.3 | 4.9 | 5.2 | 4.8 | unvalued: unmodelled chance on hit |  |
| 209 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 211 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 212 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 214 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 217 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (38 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skull of Burning Shadows (13524) | 67.1 |  |  |  | 67.1 | 37.6 | 12.9 | 60.6 | 53.6 | top |  |
| 2 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 48.5 |  |  |  | 48.5 | 32.4 | 45.8 | 49.0 | 57.3 | top |  |
| 3 | Master's Rod of the Monkey (15942, suffix 614) | 48.5 |  |  |  | 48.5 | 32.4 | 45.8 | 49.0 | 57.3 | top |  |
| 4 | Eternal Rod of the Monkey (15989, suffix 614) | 48.5 |  |  |  | 48.5 | 32.4 | 45.8 | 49.0 | 57.3 | top |  |
| 5 | Scepter of Interminable Focus (22329) | 40.0 |  |  |  | 40.0 | 15.3 | 6.6 | 52.2 | 40.1 | top |  |
| 6 | Elegant Scepter of Stamina (15940, suffix 287) | 32.1 |  |  |  | 32.1 | 30.0 | 29.5 | 33.3 | 29.9 | top |  |
| 6 | Elegant Scepter of the Monkey (15940, suffix 611) | 44.1 |  |  |  | 44.1 | 29.5 | 41.6 | 44.6 | 52.0 | top |  |
| 7 | Bonecaster's Star of Stamina (15986, suffix 287) | 32.1 |  |  |  | 32.1 | 30.0 | 29.5 | 33.3 | 29.9 | top |  |
| 7 | Bonecaster's Star of the Monkey (15986, suffix 611) | 44.1 |  |  |  | 44.1 | 29.5 | 41.6 | 44.6 | 52.0 | top |  |
| 8 | Astral Orb of Stamina (15987, suffix 287) | 32.1 |  |  |  | 32.1 | 30.0 | 29.5 | 33.3 | 29.9 | top |  |
| 8 | Astral Orb of the Monkey (15987, suffix 611) | 44.1 |  |  |  | 44.1 | 29.5 | 41.6 | 44.6 | 52.0 | top |  |
| 9 | Resplendent Orb of Stamina (15988, suffix 287) | 32.1 |  |  |  | 32.1 | 30.0 | 29.5 | 33.3 | 29.9 | top |  |
| 9 | Resplendent Orb of the Monkey (15988, suffix 611) | 44.1 |  |  |  | 44.1 | 29.5 | 41.6 | 44.6 | 52.0 | top |  |
| 10 | Tome of Knowledge (13385) | 41.9 |  |  |  | 41.9 | 30.0 | 38.7 | 43.9 | 48.2 | top |  |
| 11 | Cloud Stone (17737) | 48.2 |  |  |  | 48.2 | 26.6 | 5.3 | 47.4 | 38.3 | top |  |
| 12 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 39.7 |  |  |  | 39.7 | 26.5 | 37.4 | 40.1 | 46.8 | top |  |
| 13 | Duskwoven Branch of the Monkey (15936, suffix 608) | 39.7 |  |  |  | 39.7 | 26.5 | 37.4 | 40.1 | 46.8 | top |  |
| 14 | Mystical Orb of Stamina (15938, suffix 218) | 30.0 |  |  |  | 30.0 | 28.0 | 27.5 | 31.1 | 27.9 | top |  |
| 14 | Mystical Orb of the Monkey (15938, suffix 608) | 39.7 |  |  |  | 39.7 | 26.5 | 37.4 | 40.1 | 46.8 | top |  |
| 15 | Councillor's Scepter of Stamina (15939, suffix 218) | 30.0 |  |  |  | 30.0 | 28.0 | 27.5 | 31.1 | 27.9 | top |  |
| 15 | Councillor's Scepter of the Monkey (15939, suffix 608) | 39.7 |  |  |  | 39.7 | 26.5 | 37.4 | 40.1 | 46.8 | top |  |
| 16 | Opulent Scepter of Stamina (15984, suffix 218) | 30.0 |  |  |  | 30.0 | 28.0 | 27.5 | 31.1 | 27.9 | top |  |
| 16 | Opulent Scepter of the Monkey (15984, suffix 608) | 39.7 |  |  |  | 39.7 | 26.5 | 37.4 | 40.1 | 46.8 | top |  |
| 17 | Arachnidian Branch of Stamina (15985, suffix 218) | 30.0 |  |  |  | 30.0 | 28.0 | 27.5 | 31.1 | 27.9 | top |  |
| 17 | Arachnidian Branch of the Monkey (15985, suffix 608) | 39.7 |  |  |  | 39.7 | 26.5 | 37.4 | 40.1 | 46.8 | top |  |
| 18 | Gossamer Rod of the Monkey (7557, suffix 605) | 35.3 |  |  |  | 35.3 | 23.6 | 33.3 | 35.6 | 41.6 | top |  |
| 19 | Bloodwoven Rod of the Monkey (15982, suffix 605) | 35.3 |  |  |  | 35.3 | 23.6 | 33.3 | 35.6 | 41.6 | top |  |
| 20 | Gaea's Scepter of the Monkey (15983, suffix 605) | 35.3 |  |  |  | 35.3 | 23.6 | 33.3 | 35.6 | 41.6 | top |  |
| 21 | Insurgent's Manifesto (271932) | 36.5 |  |  |  | 36.5 | 35.0 | 33.7 | 39.9 | 34.8 | top |  |
| 22 | Despair's End (278405) | 32.3 |  |  |  | 32.3 | 31.4 | 29.9 | 36.8 | 31.4 | top |  |
| 23 | Insurgent's Manifesto (271933) | 30.0 |  |  |  | 30.0 | 28.6 | 27.7 | 32.7 | 28.6 | top |  |
| 25 | Brightly Glowing Stone (18523) | 30.1 |  |  |  | 30.1 | 29.3 | 27.9 | 32.1 | 28.6 | top |  |
| 26 | Faintly Glowing Orb (279912) | 27.9 |  |  |  | 27.9 | 27.4 | 26.0 | 29.9 | 26.7 | top |  |
| 30 | Ancient Cornerstone Grimoire (17067) | 17.3 |  |  |  | 17.3 | 18.8 | 16.5 | 22.4 | 18.3 | unvalued: unmodelled use |  |
| 32 | Furbolg Medicine Pouch (16768) | 21.4 |  |  |  | 21.4 | 20.0 | 19.6 | 22.2 | 19.9 | unvalued: unmodelled use |  |
| 35 | Book of the Dead (13353) | 17.0 |  |  |  | 17.0 | 16.0 | 15.7 | 20.3 | 16.8 | unvalued: unmodelled use |  |
| 64 | Testament of Hope (13315) | 0.0 |  |  |  | 0.0 | 0.8 | 0.2 | 0.6 | 0.4 | unvalued: unmodelled use |  |
| 73 | Lapidis Tankard of Tidesippe (4696) | -34.2 |  |  |  | -34.2 | -14.2 | -33.0 | -32.9 | -47.9 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | top, guide |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

