# Shortlist: paladin_protection_max_survival

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `461158b069911447517f`, in 13m0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 356.0 (below 440 Defense), miss+dodge+parry+block 43.5% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 356.0 (below 440 Defense), miss+dodge+parry+block 43.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 45.8899, Parry 36.3795, Crit 33.9083, Dodge 28.0092, Block 18.3194, Hit 13.0519
- below 8% hit: Hit 38.6417, Parry 33.3811, Crit 30.0078, Expertise 27.7623, Dodge 26.5465, Block 7.6025
- above 8% hit: Expertise 45.8370, Parry 36.2412, Crit 34.1597, Dodge 28.6566, Block 18.2014, Hit 13.5610
- below 440 Defense: Expertise 46.0396, Crit 30.6636, Parry 26.4537, Dodge 23.8585, Hit 11.6897, Block 8.6630
- above 440 Defense: Expertise 47.0151, Crit 29.8200, Parry 23.2881, Dodge 18.7382, Block 17.3629, Hit 8.4783
- below uncrushable: Expertise 34.8475, Crit 34.6484, Parry 15.0869, Dodge 10.5522, Hit 9.3451, SpellPower 3.0265
- above uncrushable: Expertise 40.9217, Crit 34.9720, Parry 14.8330, Dodge 10.3857, Hit 9.1463, SpellPower 3.0241

## head (42 of 2527 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 341.5 |  |  | 21.8 | 363.2 | 322.9 | 363.4 | 315.9 | 281.4 | 238.9 | 234.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Vanguard Greathelm (279490) | 344.2 |  |  |  | 344.2 | 323.0 | 344.5 | 313.8 | 258.2 | 247.2 | 246.7 | top, current | yes |
| 3 | Helm of the Unbreakable (278315) | 342.0 |  |  |  | 342.0 | 296.7 | 342.0 | 315.7 | 264.9 | 231.7 | 239.9 | top |  |
| 4 | Judgement Crown (16955) | 332.8 |  |  |  | 332.8 | 315.7 | 333.2 | 302.2 | 252.1 | 262.2 | 263.1 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Stalwart Helm (250599) | 283.6 |  |  |  | 283.6 | 321.1 | 284.7 | 261.3 | 219.7 | 232.4 | 232.4 | top, guide |  |
| 6 | Helm of the Empty Vessel (278432) | 309.6 |  |  |  | 309.6 | 290.3 | 309.7 | 279.6 | 231.5 | 230.1 | 231.2 | top |  |
| 7 | Soulforge Faceguard (226989) | 281.8 |  |  | 22.0 | 303.8 | 287.3 | 304.1 | 273.7 | 223.9 | 217.7 | 218.0 | top, guide |  |
| 8 | Crown of the Blackmaw (278960) | 303.2 |  |  |  | 303.2 | 284.3 | 303.3 | 262.1 | 213.6 | 215.3 | 216.4 | top |  |
| 9 | Soulforge Greathelm (226976) | 275.7 |  |  | 22.0 | 297.7 | 281.3 | 298.1 | 269.5 | 228.5 | 239.8 | 241.0 | top |  |
| 10 | Justice Crown (280930) | 273.7 |  |  | 21.9 | 295.5 | 282.1 | 295.8 | 269.1 | 225.8 | 234.2 | 234.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Enriched Thorium Helm (250597) | 283.0 |  |  |  | 283.0 | 264.1 | 283.1 | 259.8 | 212.8 | 199.2 | 198.1 | top, guide |  |
| 12 | Lionheart Helm (12640) | 243.4 |  |  |  | 243.4 | 278.2 | 244.8 | 216.6 | 177.5 | 195.2 | 195.9 | top, guide |  |
| 13 | Soulforge Crown (226981) | 242.0 |  |  | 22.0 | 264.0 | 248.9 | 264.5 | 236.0 | 196.8 | 206.2 | 207.4 | top |  |
| 14 | Helm of Valor (16731) | 249.0 |  |  | 10.5 | 259.5 | 244.1 | 259.3 | 230.8 | 186.3 | 183.7 | 184.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Helm of the Executioner (22411) | 230.0 |  |  |  | 230.0 | 257.5 | 230.8 | 202.0 | 156.5 | 161.7 | 162.4 | top, guide |  |
| 16 | Greathelm of the Colossus (278258) | 236.2 |  |  |  | 236.2 | 249.3 | 236.7 | 209.6 | 161.6 | 172.1 | 172.5 | top |  |
| 17 | Outlaw's Collar (279253) | 248.1 |  |  |  | 248.1 | 226.6 | 248.2 | 222.5 | 192.1 | 183.7 | 185.2 | top |  |
| 18 | Justice Headpiece (280936) | 239.6 |  |  | 6.9 | 246.5 | 234.3 | 246.7 | 218.2 | 174.9 | 180.0 | 180.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Helm of the Murkwatch (278417) | 231.4 |  |  |  | 231.4 | 246.2 | 232.2 | 208.8 | 173.8 | 178.6 | 179.3 | top |  |
| 20 | Lightforge Helm (16727) | 220.2 |  |  | 23.4 | 243.6 | 230.2 | 243.7 | 218.1 | 178.0 | 177.1 | 178.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Enchanted Thorium Helm (12620) | 243.2 |  |  |  | 243.2 | 225.9 | 243.3 | 220.4 | 173.3 | 154.8 | 153.6 | top, guide |  |
| 22 | Grand Crusader's Helm (18718) | 238.1 |  |  |  | 238.1 | 225.9 | 238.1 | 214.2 | 174.9 | 181.7 | 182.5 | top, guide |  |
| 23 | Roostkeeper's Visage (278273) | 237.8 |  |  |  | 237.8 | 207.9 | 237.9 | 225.0 | 194.0 | 160.0 | 163.5 | top |  |
| 24 | Crown of the Crescent Hunt (278302) | 237.3 |  |  |  | 237.3 | 215.6 | 237.0 | 213.8 | 178.3 | 157.3 | 158.3 | top |  |
| 26 | The Black Helm (276071) | 235.4 |  |  |  | 235.4 | 219.1 | 235.5 | 213.0 | 167.8 | 151.7 | 150.7 | guide |  |
| 27 | Blessed Plate Helm (250593) | 209.6 |  |  | 22.6 | 232.1 | 221.2 | 232.2 | 213.7 | 182.3 | 189.7 | 190.2 | top |  |
| 30 | Hyperion Helm of the Defender (10388, suffix 990598) | 229.3 |  |  |  | 229.3 | 213.0 | 229.4 | 208.7 | 166.4 | 150.6 | 149.4 | guide |  |
| 32 | Mask of the Dreadmother (278936) | 224.5 |  |  |  | 224.5 | 204.7 | 224.4 | 211.1 | 177.9 | 145.1 | 143.4 | top |  |
| 44 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 207.6 |  |  |  | 207.6 | 191.8 | 207.7 | 187.2 | 144.1 | 124.7 | 123.4 | guide |  |
| 53 | Beaststalker's Cap (16677) | 191.1 |  |  | 8.9 | 200.0 | 184.4 | 199.9 | 179.5 | 149.2 | 136.1 | 137.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Imperial Plate Helm (12427) | 178.4 |  |  | 18.6 | 197.0 | 187.8 | 197.0 | 176.0 | 142.3 | 146.4 | 147.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Savage Gladiator Helm (11729) | 190.1 |  |  |  | 190.1 | 177.2 | 189.9 | 169.2 | 138.2 | 130.8 | 131.8 | unvalued: set not in the sim |  |
| 71 | Coif of Elements (16667) | 154.2 |  |  | 22.1 | 176.3 | 168.6 | 176.6 | 161.1 | 137.6 | 141.1 | 141.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Shadowcraft Cap (16707) | 163.6 |  |  | 8.9 | 172.5 | 158.8 | 172.3 | 157.2 | 134.4 | 120.8 | 121.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Defias Enforcer's Mask (287019) | 151.5 |  |  |  | 151.5 | 128.5 | 151.4 | 139.6 | 124.0 | 111.7 | 118.4 | unvalued: set not in the sim |  |
| 125 | Dreadmist Mask (16698) | 107.1 |  |  | 22.1 | 129.2 | 124.3 | 129.5 | 120.1 | 107.7 | 108.9 | 109.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Wildheart Cowl (16720) | 87.3 |  |  | 27.3 | 114.6 | 110.4 | 114.9 | 105.9 | 93.0 | 94.5 | 94.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | The Postmaster's Band (13390) | 94.4 |  |  | 16.8 | 111.2 | 106.9 | 111.6 | 104.2 | 94.3 | 96.0 | 96.3 | set partner |  |
| 164 | Magister's Crown (16686) | 82.8 |  |  | 22.1 | 104.9 | 101.0 | 105.3 | 97.9 | 88.6 | 89.7 | 90.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Devout Crown (16693) | 79.5 |  |  | 22.1 | 101.6 | 98.0 | 101.9 | 93.7 | 83.2 | 83.5 | 83.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Cowl (20408) | 14.0 |  |  |  | 14.0 | 13.1 | 14.0 | 12.0 | 8.6 | 9.1 | 9.2 | unvalued: set not in the sim |  |
| 228 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (37 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 126.8 |  |  |  | 126.8 | 102.8 | 126.9 | 123.3 | 112.7 | 88.5 | 93.6 | top, current | yes |
| 2 | Onyxia Tooth Pendant (18404) | 105.5 |  |  |  | 105.5 | 117.8 | 106.2 | 99.6 | 86.6 | 85.2 | 86.4 | top |  |
| 3 | Oath of Elune (278538) | 113.0 |  |  |  | 113.0 | 105.3 | 113.7 | 103.8 | 85.9 | 64.9 | 64.0 | top |  |
| 4 | Eskhandar's Collar (18205) | 105.7 |  |  |  | 105.7 | 98.6 | 106.6 | 92.6 | 79.6 | 75.1 | 75.7 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 103.4 |  |  |  | 103.4 | 93.1 | 103.1 | 96.8 | 86.6 | 73.7 | 74.1 | top |  |
| 6 | Skywarden Pendant (278298) | 84.5 |  |  |  | 84.5 | 102.9 | 84.8 | 77.2 | 65.7 | 56.9 | 57.0 | top |  |
| 7 | Orb of the Darkmoon (19426) | 101.6 |  |  |  | 101.6 | 97.1 | 101.7 | 96.0 | 87.9 | 90.1 | 90.3 | top, guide |  |
| 8 | King's Covenant (278495) | 84.9 |  |  |  | 84.9 | 96.7 | 85.4 | 82.9 | 78.2 | 82.2 | 82.0 | top |  |
| 9 | Horn of Ve'han (275736) | 66.2 |  |  |  | 66.2 | 94.6 | 66.9 | 62.5 | 49.9 | 38.1 | 36.9 | top, guide |  |
| 10 | Gorget of Remorse (278475) | 91.6 |  |  |  | 91.6 | 93.0 | 91.9 | 86.1 | 77.6 | 72.5 | 75.8 | top |  |
| 11 | Whisperchain Amulet (278453) | 86.6 |  |  |  | 86.6 | 80.4 | 86.8 | 78.9 | 72.2 | 77.2 | 77.8 | top |  |
| 12 | Nacreous Shell Necklace (22403) | 63.0 |  |  |  | 63.0 | 86.4 | 63.7 | 58.3 | 50.8 | 52.3 | 52.3 | top, guide |  |
| 13 | Emberfury Talisman (12929) | 85.6 |  |  |  | 85.6 | 76.2 | 85.9 | 80.9 | 73.0 | 77.0 | 78.0 | top |  |
| 14 | Riptide Pendant (278933) | 82.6 |  |  |  | 82.6 | 76.9 | 82.9 | 75.6 | 69.0 | 74.4 | 75.0 | top |  |
| 15 | Artifact Seeker's Pendant (277202) | 80.6 |  |  |  | 80.6 | 74.8 | 80.5 | 73.9 | 64.4 | 58.7 | 59.1 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 53.7 |  |  |  | 53.7 | 77.6 | 54.2 | 47.0 | 37.3 | 37.1 | 37.3 | top |  |
| 17 | Scout's Medallion (19534) | 77.6 |  |  |  | 77.6 | 69.5 | 77.4 | 71.4 | 62.7 | 51.5 | 51.9 | top |  |
| 18 | Shockseed Amulet (278546) | 77.2 |  |  |  | 77.2 | 68.7 | 77.6 | 69.0 | 60.3 | 64.4 | 65.6 | top |  |
| 19 | Talisman of Evasion (13177) | 74.2 |  |  |  | 74.2 | 64.9 | 74.8 | 71.5 | 60.4 | 32.2 | 30.5 | top, guide |  |
| 20 | Evil Eye Pendant (18381) | 71.4 |  |  |  | 71.4 | 59.7 | 71.3 | 72.3 | 63.9 | 36.6 | 34.9 | top |  |
| 21 | Star of Mystaria (12103) | 39.4 |  |  |  | 39.4 | 71.7 | 40.1 | 34.7 | 27.2 | 27.7 | 27.7 | top |  |
| 22 | Beads of Ogre Might (22150) | 47.4 |  |  |  | 47.4 | 71.6 | 47.9 | 43.2 | 36.5 | 37.2 | 37.2 | top |  |
| 23 | Prismatic Pendant of the Defender (12048, suffix 990423) | 70.2 |  |  |  | 70.2 | 65.0 | 70.3 | 66.7 | 57.3 | 47.5 | 46.8 | top |  |
| 24 | Verek's Collar (11755) | 68.7 |  |  |  | 68.7 | 64.0 | 69.4 | 63.1 | 52.2 | 36.8 | 36.0 | top, guide |  |
| 26 | Granite Necklace of the Defender (12036, suffix 990424) | 67.1 |  |  |  | 67.1 | 62.0 | 67.1 | 64.0 | 55.1 | 45.4 | 44.6 | top |  |
| 27 | Jungle Necklace of the Defender (12046, suffix 990424) | 67.1 |  |  |  | 67.1 | 62.0 | 67.1 | 64.0 | 55.1 | 45.4 | 44.6 | top |  |
| 28 | Woven Ivy Necklace (19159) | 67.1 |  |  |  | 67.1 | 61.5 | 67.0 | 61.9 | 54.3 | 48.0 | 48.3 | top |  |
| 29 | Lady Maye's Pendant (14558) | 66.2 |  |  |  | 66.2 | 63.4 | 66.5 | 61.6 | 55.8 | 56.4 | 56.7 | top |  |
| 30 | Museum Keeper's Chain (281636) | 65.6 |  |  |  | 65.6 | 62.8 | 65.8 | 61.0 | 54.9 | 55.6 | 55.8 | top |  |
| 33 | Beads of Ogre Mojo (22149) | 62.5 |  |  |  | 62.5 | 59.7 | 62.7 | 59.0 | 54.2 | 55.4 | 55.6 | top, guide |  |
| 34 | Archlight Talisman (15856) | 62.4 |  |  |  | 62.4 | 59.7 | 62.6 | 58.5 | 53.4 | 54.3 | 54.5 | top, guide |  |
| 35 | Conqueror's Pendant (270126) | 62.1 |  |  |  | 62.1 | 59.4 | 62.2 | 58.6 | 53.7 | 54.9 | 55.1 | top |  |
| 41 | Medallion of Grand Marshal Morris (13091) | 57.7 |  |  |  | 57.7 | 49.8 | 57.9 | 59.2 | 49.0 | 24.2 | 21.8 | guide |  |
| 49 | Seed of Unreason (278271) | 52.6 |  |  |  | 52.6 | 48.0 | 52.8 | 49.4 | 48.6 | 54.0 | 54.3 | top |  |
| 54 | Drakefire Amulet (16309) | 49.2 |  |  |  | 49.2 | 40.0 | 49.2 | 49.5 | 39.7 | 36.5 | 37.9 | guide |  |
| 79 | Lei of Lilies (1315) | 31.3 |  |  |  | 31.3 | 30.0 | 31.3 | 27.2 | 22.2 | 21.4 | 21.7 | unvalued: unmodelled use |  |
| 87 | Lady Alizabeth's Pendant (13002) | 25.0 |  |  |  | 25.0 | 24.0 | 25.0 | 21.7 | 17.7 | 17.1 | 17.3 | guide |  |

## shoulder (41 of 2195 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 273.9 |  |  |  | 273.9 | 279.4 | 274.3 | 250.6 | 201.5 | 184.1 | 182.9 | top, current | yes |
| 2 | Defiler's Plate Spaulders (20212) | 261.8 |  |  | 11.7 | 273.5 | 255.0 | 273.3 | 245.8 | 201.2 | 194.2 | 195.2 | top |  |
| 3 | Drake Root Pauldrons (278394) | 269.1 |  |  |  | 269.1 | 249.7 | 268.7 | 235.7 | 191.6 | 179.8 | 180.5 | top |  |
| 4 | Darkspear Mantle (272107) | 268.2 |  |  |  | 268.2 | 252.0 | 268.5 | 237.0 | 193.4 | 202.3 | 203.7 | top |  |
| 5 | Justice Spaulders (280929) | 229.1 |  |  | 21.9 | 251.0 | 265.6 | 251.7 | 227.0 | 186.5 | 194.1 | 194.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Justice Pauldrons (280942) | 240.9 |  |  | 21.8 | 262.6 | 247.7 | 262.9 | 238.1 | 193.9 | 186.2 | 185.7 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Darkspear Spaulders (272108) | 257.1 |  |  |  | 257.1 | 241.6 | 257.3 | 225.5 | 181.1 | 189.4 | 190.9 | top |  |
| 8 | Soulforge Pauldrons (226987) | 233.3 |  |  | 22.0 | 255.3 | 230.5 | 255.4 | 223.9 | 192.5 | 168.6 | 166.4 | top, guide |  |
| 9 | Soulforge Spaulders (226969) | 231.4 |  |  | 22.0 | 253.3 | 225.3 | 253.4 | 232.7 | 200.0 | 193.1 | 199.8 | top, guide |  |
| 10 | Pauldrons of Zin-Azshari (278526) | 247.4 |  |  |  | 247.4 | 234.7 | 247.6 | 224.1 | 185.2 | 193.2 | 193.9 | top |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 246.9 |  |  |  | 246.9 | 229.0 | 246.7 | 221.2 | 179.4 | 172.6 | 173.6 | top |  |
| 12 | Stockade Pauldrons (14552) | 239.7 |  |  |  | 239.7 | 221.9 | 239.8 | 220.3 | 177.1 | 156.6 | 154.9 | top, guide |  |
| 13 | Justice Epaulets (280935) | 228.7 |  |  | 6.9 | 235.6 | 221.5 | 236.0 | 207.9 | 169.1 | 178.2 | 179.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 14 | Lightforge Spaulders (16729) | 191.1 |  |  | 23.4 | 214.5 | 226.6 | 215.0 | 191.7 | 154.9 | 155.6 | 156.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Justice Pauldrons (273918) | 225.6 |  |  |  | 225.6 | 211.4 | 225.8 | 203.2 | 162.1 | 154.2 | 153.6 | top |  |
| 16 | Spaulders of Valor (16733) | 214.3 |  |  | 10.5 | 224.7 | 208.8 | 224.6 | 203.6 | 164.6 | 152.2 | 152.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Justice Spaulders (273910) | 211.4 |  |  |  | 211.4 | 224.3 | 212.0 | 189.2 | 151.8 | 158.9 | 159.1 | top |  |
| 18 | Darkspear Epaulets (272106) | 223.9 |  |  |  | 223.9 | 202.1 | 223.8 | 202.0 | 172.0 | 159.8 | 160.8 | top |  |
| 19 | Justice Epaulets (273914) | 210.5 |  |  |  | 210.5 | 197.3 | 210.8 | 184.9 | 149.4 | 158.1 | 159.0 | top |  |
| 20 | Ebonsteel Spaulders (12557) | 209.7 |  |  |  | 209.7 | 195.8 | 209.6 | 184.7 | 145.1 | 142.7 | 143.6 | top, guide |  |
| 21 | Patient Terror Pauldrons (278425) | 207.5 |  |  |  | 207.5 | 196.3 | 207.6 | 181.7 | 142.3 | 146.2 | 147.1 | top |  |
| 22 | Pauldrons of the Hollow God (278431) | 173.8 |  |  |  | 173.8 | 204.3 | 174.9 | 155.1 | 125.4 | 129.5 | 129.8 | top |  |
| 23 | Defiler's Chain Pauldrons (20158) | 188.4 |  |  | 11.7 | 200.2 | 184.6 | 200.1 | 180.0 | 150.0 | 137.1 | 138.0 | top |  |
| 26 | Soulforge Epaulets (226979) | 172.2 |  |  | 22.0 | 194.2 | 184.8 | 194.4 | 172.9 | 139.4 | 143.4 | 144.1 | set partner |  |
| 30 | Slamshot Shoulders (13166) | 186.8 |  |  |  | 186.8 | 190.1 | 187.0 | 162.6 | 125.6 | 128.4 | 129.2 | guide |  |
| 31 | Darkspear Pauldrons (272105) | 187.6 |  |  |  | 187.6 | 168.0 | 187.5 | 170.9 | 149.6 | 136.0 | 136.9 | top |  |
| 32 | Bile-etched Spaulders (18384) | 187.4 |  |  |  | 187.4 | 173.8 | 187.6 | 171.3 | 135.1 | 122.9 | 121.7 | guide |  |
| 33 | Warder's Pauldrons (250578) | 187.1 |  |  |  | 187.1 | 172.0 | 187.3 | 173.8 | 139.6 | 118.5 | 116.6 | guide |  |
| 41 | Blessed Plate Pauldrons (250586) | 157.1 |  |  | 22.6 | 179.7 | 171.3 | 179.7 | 164.4 | 139.0 | 144.0 | 144.4 | set partner |  |
| 66 | Beaststalker's Mantle (16679) | 146.6 |  |  | 8.9 | 155.5 | 144.8 | 155.5 | 138.6 | 113.4 | 106.6 | 107.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Savage Gladiator Shoulders (277117) | 134.2 |  |  |  | 134.2 | 153.8 | 134.7 | 118.5 | 93.1 | 95.9 | 96.3 | unvalued: set not in the sim |  |
| 72 | Imperial Plate Shoulders (12428) | 134.8 |  |  | 18.6 | 153.3 | 146.2 | 153.3 | 137.0 | 110.7 | 114.1 | 114.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 90 | Stormshroud Shoulders (15058) | 127.4 |  |  | 10.0 | 137.4 | 128.8 | 138.3 | 121.1 | 102.4 | 99.1 | 99.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 94 | Shadowcraft Spaulders (16708) | 126.8 |  |  | 8.9 | 135.8 | 128.1 | 135.6 | 124.7 | 107.4 | 92.7 | 93.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Pauldrons of Elements (16669) | 111.8 |  |  | 22.1 | 133.9 | 126.3 | 134.1 | 120.1 | 98.0 | 99.6 | 100.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Mantle (16701) | 92.7 |  |  | 22.1 | 114.7 | 110.5 | 115.0 | 106.4 | 95.1 | 95.9 | 96.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Wildheart Spaulders (16718) | 79.0 |  |  | 27.3 | 106.3 | 102.4 | 106.5 | 98.2 | 86.6 | 87.7 | 88.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Defias Enforcer's Shoulderpads (276741) | 97.6 |  |  |  | 97.6 | 91.9 | 97.8 | 87.1 | 74.1 | 76.8 | 77.4 | unvalued: set not in the sim |  |
| 167 | Magister's Mantle (16689) | 59.0 |  |  | 22.1 | 81.1 | 78.3 | 81.4 | 76.2 | 69.4 | 70.4 | 70.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Devout Mantle (16695) | 40.4 |  |  | 22.1 | 62.5 | 60.6 | 62.8 | 58.6 | 53.3 | 53.9 | 54.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 12.9 |  |  |  | 12.9 | 12.1 | 12.9 | 11.0 | 7.9 | 8.4 | 8.4 | unvalued: set not in the sim |  |

## back (29 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 142.4 |  |  |  | 142.4 | 116.3 | 142.4 | 138.1 | 123.7 | 94.7 | 99.4 | top |  |
| 2 | Astral Veil (278539) | 112.4 |  |  |  | 112.4 | 136.0 | 113.2 | 104.4 | 91.3 | 94.3 | 94.3 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 123.2 |  |  |  | 123.2 | 125.2 | 123.2 | 111.8 | 95.2 | 82.3 | 82.8 | top |  |
| 4 | Eskhandar's Pelt (18204) | 104.9 |  |  |  | 104.9 | 124.1 | 105.7 | 92.6 | 78.4 | 83.3 | 83.9 | top |  |
| 5 | Cloak of the Unerring (278412) | 103.4 |  |  |  | 103.4 | 123.0 | 103.8 | 94.9 | 80.5 | 77.5 | 77.7 | top |  |
| 6 | Shifting Cloak (18511) | 116.1 |  |  |  | 116.1 | 105.3 | 116.6 | 104.8 | 88.9 | 68.8 | 69.0 | top, guide |  |
| 7 | Drape of the Black Thorn (278215) | 108.5 |  |  |  | 108.5 | 101.4 | 108.8 | 96.4 | 83.9 | 87.9 | 88.8 | top |  |
| 8 | Sapphiron Drape (17078) | 105.9 |  |  |  | 105.9 | 99.8 | 106.2 | 98.2 | 89.0 | 93.2 | 93.6 | top |  |
| 9 | Stalwart Cloak (272415) | 83.5 |  |  |  | 83.5 | 105.7 | 84.0 | 72.5 | 56.0 | 56.7 | 56.9 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 98.1 |  |  |  | 98.1 | 90.5 | 98.1 | 90.3 | 78.6 | 71.5 | 72.0 | top |  |
| 11 | Stoneskin Gargoyle Cape (13397) | 97.9 |  |  |  | 97.9 | 91.0 | 97.8 | 88.3 | 74.2 | 69.0 | 69.5 | top |  |
| 12 | Regent's Veil (278550) | 97.4 |  |  |  | 97.4 | 91.0 | 97.4 | 89.5 | 73.8 | 63.6 | 63.1 | top |  |
| 13 | Arcanoweave Cloak (272411) | 72.7 |  |  |  | 72.7 | 95.4 | 73.4 | 69.1 | 61.7 | 65.1 | 65.0 | top, guide |  |
| 14 | Fel Cape (279269) | 95.0 |  |  |  | 95.0 | 88.4 | 95.3 | 83.7 | 72.2 | 76.1 | 76.9 | top, guide |  |
| 15 | Regal Direhorn Drape (280045) | 90.4 |  |  |  | 90.4 | 86.3 | 90.4 | 83.9 | 74.6 | 76.0 | 76.3 | top, guide |  |
| 16 | Chromatic Cloak (18509) | 90.1 |  |  |  | 90.1 | 78.0 | 90.4 | 84.8 | 72.5 | 75.1 | 76.6 | top |  |
| 17 | Shadow Prowler's Cloak (22269) | 87.5 |  |  |  | 87.5 | 78.5 | 87.3 | 80.1 | 69.3 | 57.9 | 58.3 | top |  |
| 18 | Predator's Shroud (287044) | 86.8 |  |  |  | 86.8 | 80.2 | 86.7 | 78.4 | 67.0 | 60.2 | 60.6 | top |  |
| 19 | Frostwolf Advisor's Cloak (19085) | 86.7 |  |  |  | 86.7 | 82.7 | 86.7 | 80.2 | 70.7 | 72.1 | 72.4 | top |  |
| 20 | Howler's Furs (272414) | 62.8 |  |  |  | 62.8 | 86.2 | 63.3 | 56.7 | 47.1 | 48.2 | 48.2 | top |  |
| 21 | The Emperor's New Cape (11930) | 84.3 |  |  |  | 84.3 | 78.0 | 84.1 | 75.2 | 63.0 | 56.5 | 57.0 | top |  |
| 22 | Phantom Commander Cloak (278259) | 84.2 |  |  |  | 84.2 | 73.4 | 83.9 | 79.5 | 71.4 | 56.9 | 57.0 | top |  |
| 23 | Redoubt Cloak (18495) | 82.0 |  |  |  | 82.0 | 74.5 | 82.1 | 77.4 | 62.9 | 45.0 | 43.7 | top, guide |  |
| 24 | Nightfall Drape (12465) | 79.7 |  |  |  | 79.7 | 76.1 | 79.7 | 72.3 | 62.2 | 62.7 | 63.1 | top |  |
| 25 | Hide of the Wild (18510) | 79.1 |  |  |  | 79.1 | 75.5 | 79.3 | 73.7 | 65.7 | 67.3 | 67.6 | top |  |
| 27 | Cloak of the Tidemistress (276737) | 67.7 |  |  |  | 67.7 | 77.6 | 68.0 | 58.8 | 45.8 | 45.9 | 46.2 | guide |  |
| 33 | Bloodmoon Cloak (12967) | 73.9 |  |  |  | 73.9 | 69.0 | 73.9 | 66.8 | 53.9 | 45.6 | 45.3 | guide |  |
| 34 | Shroud of Vitality (278317) | 73.3 |  |  |  | 73.3 | 69.9 | 73.4 | 67.8 | 59.9 | 61.3 | 61.5 | top |  |
| 63 | Horseman's Unyielding Shroud (284100) | 64.4 |  |  |  | 64.4 | 61.6 | 64.4 | 57.7 | 49.0 | 48.7 | 49.1 | unvalued: set not in the sim |  |

## chest (41 of 3256 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Convergence Plate (278500) | 400.7 |  |  |  | 400.7 | 376.6 | 400.7 | 362.1 | 298.8 | 301.2 | 302.5 | top, current | yes |
| 2 | Justice Breastplate (280928) | 361.7 |  |  | 21.9 | 383.6 | 341.6 | 383.7 | 351.9 | 302.0 | 291.9 | 301.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Soulforge Chestguards (226992) | 359.4 |  |  | 22.0 | 381.4 | 341.0 | 381.6 | 349.4 | 295.2 | 273.4 | 280.7 | top, guide |  |
| 4 | Justice Chestguard (280941) | 357.0 |  |  | 21.8 | 378.7 | 337.2 | 378.8 | 327.2 | 285.9 | 243.8 | 239.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Ironoak Breastplate (278207) | 357.7 |  |  |  | 357.7 | 332.8 | 357.8 | 320.2 | 247.3 | 226.4 | 225.1 | top |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 347.6 |  |  |  | 347.6 | 317.3 | 347.4 | 318.0 | 254.9 | 233.9 | 234.5 | top, guide |  |
| 7 | Soulforge Breastplate (226973) | 316.4 |  |  | 22.0 | 338.4 | 319.7 | 338.9 | 306.0 | 257.7 | 270.6 | 271.9 | top |  |
| 8 | Dynastic Breastplate (279486) | 331.1 |  |  |  | 331.1 | 310.7 | 331.5 | 292.3 | 237.0 | 250.4 | 252.2 | top |  |
| 9 | Ritualforged Breastplate (280210) | 307.5 |  |  |  | 307.5 | 286.7 | 307.3 | 282.8 | 242.3 | 236.0 | 236.9 | top |  |
| 10 | Justice Tunic (280934) | 298.2 |  |  | 6.9 | 305.1 | 287.4 | 305.6 | 269.6 | 218.7 | 229.7 | 230.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 11 | Warplate of Burden (278452) | 299.6 |  |  |  | 299.6 | 275.2 | 299.5 | 270.7 | 224.1 | 224.1 | 225.0 | top |  |
| 12 | Enriched Thorium Breastplate (250595) | 296.6 |  |  |  | 296.6 | 276.2 | 296.8 | 269.1 | 214.5 | 197.8 | 196.6 | top, guide |  |
| 13 | Ornate Adamantium Breastplate (15413) | 293.3 |  |  |  | 293.3 | 272.1 | 293.4 | 263.4 | 203.0 | 184.2 | 182.8 | top, guide |  |
| 14 | Soulforge Embrace (226984) | 261.4 |  |  | 22.0 | 283.4 | 269.4 | 283.6 | 251.6 | 202.8 | 208.0 | 209.1 | top |  |
| 15 | Cuirass of the Broken Oath (278275) | 282.6 |  |  |  | 282.6 | 258.2 | 282.7 | 252.6 | 211.7 | 199.9 | 201.4 | top |  |
| 16 | Breastplate of Valor (16730) | 271.7 |  |  | 10.5 | 282.2 | 265.0 | 282.0 | 250.5 | 200.3 | 198.2 | 199.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Onyxia Scale Breastplate (15141) | 278.2 |  |  |  | 278.2 | 252.9 | 278.4 | 252.4 | 208.6 | 206.1 | 208.0 | top |  |
| 18 | Kromcrush's Chestplate (18503) | 277.6 |  |  |  | 277.6 | 257.3 | 277.7 | 251.3 | 195.0 | 177.1 | 175.5 | top |  |
| 19 | Enchanted Thorium Breastplate (12618) | 275.3 |  |  |  | 275.3 | 256.2 | 275.4 | 248.0 | 193.4 | 175.9 | 174.8 | top, guide |  |
| 20 | Deathbone Chestplate (14624) | 253.0 |  |  | 21.6 | 274.6 | 251.8 | 274.9 | 255.2 | 202.2 | 164.7 | 161.2 | top, guide |  |
| 21 | Lightforge Breastplate (16726) | 246.9 |  |  | 23.4 | 270.3 | 256.1 | 270.6 | 239.5 | 193.4 | 200.6 | 201.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | General's Ceremonial Plate (12970) | 268.3 |  |  |  | 268.3 | 253.7 | 268.3 | 230.9 | 174.3 | 178.1 | 179.5 | top |  |
| 23 | Breastplate of the Drowned Moon (278931) | 265.2 |  |  |  | 265.2 | 250.8 | 265.7 | 239.7 | 203.0 | 210.5 | 211.6 | top |  |
| 26 | Energized Chestplate (18312) | 263.5 |  |  |  | 263.5 | 249.8 | 263.7 | 235.3 | 190.3 | 196.9 | 197.9 | top, guide |  |
| 29 | Plate of the Shaman King (13168) | 258.0 |  |  |  | 258.0 | 244.4 | 258.2 | 231.4 | 188.1 | 195.5 | 196.4 | top |  |
| 32 | Savage Gladiator Chain (11726) | 253.7 |  |  |  | 253.7 | 233.5 | 253.8 | 228.1 | 193.9 | 194.6 | 195.9 | unvalued: set not in the sim |  |
| 39 | Chain of the Dark Elder (278314) | 246.4 |  |  |  | 246.4 | 228.3 | 246.4 | 230.2 | 200.1 | 195.6 | 196.0 | top |  |
| 41 | Blessed Plate Chest (250594) | 220.0 |  |  | 22.6 | 242.5 | 230.9 | 242.5 | 220.7 | 183.3 | 191.1 | 191.7 | set partner |  |
| 56 | Imperial Plate Chest (12422) | 203.7 |  |  | 18.6 | 222.3 | 211.5 | 222.3 | 197.6 | 157.9 | 162.9 | 163.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 60 | Vest of Elements (16666) | 195.6 |  |  | 22.1 | 217.7 | 205.8 | 218.1 | 199.8 | 170.3 | 175.6 | 176.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Beaststalker's Tunic (16674) | 208.6 |  |  | 8.9 | 217.5 | 200.6 | 217.4 | 196.4 | 163.5 | 151.4 | 152.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Shadowcraft Tunic (16721) | 170.4 |  |  | 8.9 | 179.3 | 184.0 | 179.4 | 163.6 | 138.8 | 122.0 | 122.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Defias Enforcer's Chest (287020) | 155.7 |  |  |  | 155.7 | 141.6 | 155.4 | 143.4 | 123.5 | 110.1 | 110.6 | unvalued: set not in the sim |  |
| 143 | Stormshroud Armor (15056) | 132.0 |  |  | 10.0 | 141.9 | 130.5 | 143.1 | 126.1 | 110.7 | 113.4 | 114.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 156 | The Postmaster's Tunic (13388) | 116.4 |  |  | 16.8 | 133.2 | 127.8 | 133.5 | 124.2 | 111.5 | 113.5 | 113.9 | set partner |  |
| 180 | Wildheart Vest (16706) | 93.3 |  |  | 27.3 | 120.6 | 116.0 | 120.9 | 109.5 | 93.7 | 94.5 | 95.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Dragonscale Breastplate (8367) | 114.6 |  |  |  | 114.6 | 103.1 | 114.6 | 104.6 | 79.2 | 79.2 | 80.3 | unvalued: unmodelled use |  |
| 203 | Magister's Robes (16688) | 86.6 |  |  | 22.1 | 108.6 | 104.6 | 109.0 | 101.5 | 91.6 | 93.0 | 93.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Dreadmist Robe (16700) | 85.7 |  |  | 22.1 | 107.8 | 101.0 | 108.0 | 97.2 | 81.3 | 80.7 | 81.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Devout Robe (16690) | 83.5 |  |  | 22.1 | 105.6 | 101.7 | 105.9 | 97.1 | 85.6 | 86.1 | 86.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 294 | Twilight Cultist Robe (20407) | 17.1 |  |  |  | 17.1 | 16.0 | 17.1 | 14.6 | 10.5 | 11.1 | 11.2 | unvalued: set not in the sim |  |

## wrist (39 of 1964 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 225.9 |  |  |  | 225.9 | 235.4 | 226.5 | 207.2 | 170.5 | 163.5 | 162.7 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 183.4 |  |  |  | 183.4 | 171.1 | 183.4 | 159.8 | 127.9 | 113.7 | 113.2 | top |  |
| 3 | Soulforge Wristguards (226985) | 145.3 |  |  | 22.0 | 167.3 | 158.2 | 167.4 | 152.4 | 126.1 | 120.7 | 120.6 | top, guide |  |
| 4 | Bearclaw Bracers (278322) | 166.8 |  |  |  | 166.8 | 156.1 | 167.0 | 147.8 | 122.1 | 129.7 | 130.6 | top |  |
| 5 | Vambraces of Echoing Stone (279494) | 164.2 |  |  |  | 164.2 | 153.7 | 164.6 | 149.0 | 130.0 | 137.8 | 138.6 | top |  |
| 6 | Soulforge Bracers (226970) | 137.1 |  |  | 22.0 | 159.1 | 152.1 | 159.2 | 145.4 | 123.3 | 127.0 | 127.5 | top, guide |  |
| 7 | Berserker Bracers (19578) | 156.2 |  |  |  | 156.2 | 146.0 | 156.1 | 140.8 | 115.1 | 113.2 | 113.8 | top |  |
| 8 | Astral Bindings (278300) | 148.5 |  |  |  | 148.5 | 124.1 | 148.6 | 141.2 | 124.5 | 98.6 | 103.1 | top |  |
| 9 | Kindred Bands (278499) | 143.4 |  |  |  | 143.4 | 130.5 | 143.4 | 129.2 | 107.9 | 95.4 | 96.0 | top |  |
| 10 | Vigorsteel Vambraces (13951) | 141.4 |  |  |  | 141.4 | 139.9 | 141.5 | 124.1 | 97.9 | 94.2 | 94.9 | top, guide |  |
| 11 | Deepwell Armguards (278657) | 140.2 |  |  |  | 140.2 | 132.8 | 140.3 | 124.2 | 99.7 | 102.4 | 103.0 | top |  |
| 12 | Lightforge Bracers (16722) | 115.8 |  |  | 23.4 | 139.2 | 131.8 | 139.3 | 126.3 | 106.0 | 104.6 | 105.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Bracers of Valor (16735) | 127.5 |  |  | 10.5 | 138.0 | 129.5 | 137.9 | 124.6 | 101.2 | 96.0 | 96.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Stormroot Bindings (278213) | 135.8 |  |  |  | 135.8 | 129.4 | 135.8 | 124.9 | 107.7 | 111.5 | 111.7 | top |  |
| 15 | Warder's Wristguards (250583) | 135.7 |  |  |  | 135.7 | 124.5 | 135.8 | 127.0 | 103.0 | 85.5 | 83.9 | top, guide |  |
| 16 | Gargantuan Wristguards (280010) | 118.8 |  |  |  | 118.8 | 133.6 | 119.2 | 104.2 | 80.9 | 83.3 | 83.7 | top, guide |  |
| 17 | Berserker Bracers (19580) | 133.6 |  |  |  | 133.6 | 124.8 | 133.4 | 120.5 | 98.8 | 97.1 | 97.6 | top |  |
| 18 | Scarlet Forgemaster's Bindings (284091) | 133.1 |  |  |  | 133.1 | 122.7 | 132.9 | 117.8 | 94.0 | 87.9 | 88.5 | top |  |
| 19 | Snowdrift Bindings (278321) | 132.8 |  |  |  | 132.8 | 125.2 | 133.1 | 117.7 | 98.2 | 101.4 | 102.2 | top |  |
| 20 | Bracers of Royal Authority (278549) | 132.4 |  |  |  | 132.4 | 125.8 | 132.4 | 118.6 | 95.2 | 99.2 | 99.7 | top |  |
| 21 | Emberplate Armguards of the Monkey (11767, suffix 611) | 131.9 |  |  |  | 131.9 | 117.3 | 131.8 | 121.1 | 96.5 | 89.3 | 90.6 | top |  |
| 22 | Spike Crested Bracers (280061) | 114.1 |  |  |  | 114.1 | 131.8 | 114.6 | 100.2 | 77.7 | 80.2 | 80.5 | top, guide |  |
| 23 | Soulforge Bindings (226977) | 109.6 |  |  | 22.0 | 131.6 | 125.7 | 131.7 | 118.6 | 98.4 | 100.9 | 101.4 | top |  |
| 24 | Vambraces of the Sadist (13400) | 129.1 |  |  |  | 129.1 | 120.1 | 129.3 | 114.0 | 94.2 | 101.3 | 102.1 | top |  |
| 26 | Battleborn Armbraces (12936) | 110.6 |  |  |  | 110.6 | 128.3 | 111.3 | 96.9 | 77.6 | 85.5 | 85.9 | top |  |
| 29 | Black Steel Bindings (22205) | 124.2 |  |  |  | 124.2 | 115.7 | 124.1 | 111.0 | 89.9 | 87.4 | 87.9 | guide |  |
| 33 | Justicar's Wristguards (250585) | 120.9 |  |  |  | 120.9 | 114.8 | 121.0 | 109.9 | 91.9 | 95.3 | 95.7 | top |  |
| 34 | Blessed Plate Bracers (250590) | 98.3 |  |  | 22.6 | 120.9 | 115.8 | 120.9 | 110.9 | 94.3 | 97.4 | 97.7 | top, guide |  |
| 40 | Beaststalker's Bindings (16681) | 104.1 |  |  | 8.9 | 113.1 | 103.3 | 112.9 | 103.0 | 87.4 | 77.6 | 78.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Gordok Bracers of Power (18533) | 108.4 |  |  |  | 108.4 | 102.8 | 108.3 | 96.8 | 77.1 | 80.5 | 80.9 | guide |  |
| 48 | Iron-Wrought Cuffs (287023) | 107.8 |  |  |  | 107.8 | 97.8 | 107.9 | 100.2 | 77.9 | 59.8 | 58.1 | guide |  |
| 53 | Imperial Plate Bracers (12425) | 87.0 |  |  | 18.6 | 105.6 | 101.1 | 105.6 | 95.4 | 78.9 | 81.0 | 81.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 58 | Bindings of Elements (16671) | 74.5 |  |  | 22.1 | 96.5 | 100.6 | 96.8 | 88.3 | 75.6 | 77.1 | 77.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Blackmist Armguards (12966) | 77.5 |  |  |  | 77.5 | 100.2 | 78.0 | 68.5 | 54.4 | 55.4 | 55.6 | guide |  |
| 76 | Shadowcraft Bracers (16710) | 83.9 |  |  | 8.9 | 92.9 | 84.3 | 92.7 | 85.6 | 74.7 | 64.4 | 64.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Dreadmist Bracers (16703) | 55.1 |  |  | 22.1 | 77.2 | 74.7 | 77.3 | 71.7 | 64.6 | 64.7 | 65.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Devout Bracers (16697) | 42.4 |  |  | 22.1 | 64.5 | 62.6 | 64.6 | 60.3 | 54.7 | 54.9 | 55.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Bracers (16714) | 32.7 |  |  | 27.3 | 60.0 | 58.4 | 60.2 | 57.7 | 53.6 | 55.0 | 55.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Magister's Bindings (16683) | 28.7 |  |  | 22.1 | 50.8 | 47.6 | 51.0 | 47.5 | 41.9 | 41.8 | 42.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (43 of 2327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Handguards (280938) | 241.6 |  |  | 21.8 | 263.4 | 248.7 | 263.7 | 242.2 | 202.8 | 195.7 | 195.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Justice Gauntlets (280925) | 226.4 |  |  | 21.9 | 248.2 | 263.3 | 248.9 | 225.3 | 187.5 | 194.2 | 194.5 | top, current: Justice Battlegear: 3 piece bonus not modelled | yes |
| 3 | Suffocating Gauntlets (278418) | 260.5 |  |  |  | 260.5 | 224.0 | 260.3 | 220.1 | 195.4 | 150.7 | 146.3 | top |  |
| 4 | Huntmaster's Gauntlets (278277) | 247.0 |  |  |  | 247.0 | 231.6 | 247.0 | 224.7 | 187.9 | 187.3 | 188.1 | top |  |
| 5 | Soulforge Handguards (226990) | 218.5 |  |  | 22.0 | 240.5 | 225.6 | 240.6 | 215.5 | 180.1 | 164.9 | 164.1 | top, guide |  |
| 6 | Justice Handguards (273917) | 224.8 |  |  |  | 224.8 | 210.9 | 225.1 | 205.2 | 168.3 | 160.8 | 160.1 | top |  |
| 7 | Great-Horn Gauntlets (278537) | 209.1 |  |  |  | 209.1 | 224.8 | 209.6 | 185.0 | 145.7 | 150.6 | 151.4 | top |  |
| 8 | Stronghold Gauntlets (12639) | 224.3 |  |  |  | 224.3 | 209.1 | 224.4 | 189.8 | 153.4 | 152.1 | 153.0 | top, guide |  |
| 9 | Venomclasp Gauntlets (278938) | 222.9 |  |  |  | 222.9 | 209.0 | 223.2 | 197.2 | 161.7 | 170.1 | 171.3 | top |  |
| 10 | Justice Gauntlets (273909) | 206.8 |  |  |  | 206.8 | 220.2 | 207.4 | 185.9 | 151.4 | 157.7 | 158.0 | top |  |
| 11 | Raider Gauntlets (272095) | 219.3 |  |  |  | 219.3 | 205.0 | 219.2 | 197.6 | 161.4 | 159.1 | 159.9 | top |  |
| 12 | Heavy Thorium Gauntlets (279264) | 217.2 |  |  |  | 217.2 | 199.7 | 217.3 | 202.5 | 161.8 | 137.4 | 135.0 | top, guide |  |
| 13 | Soulforge Gauntlets (226975) | 192.6 |  |  | 22.0 | 214.6 | 202.4 | 215.0 | 194.5 | 166.5 | 175.8 | 176.6 | top, guide |  |
| 14 | Chillhowl's Dominion (279493) | 208.6 |  |  |  | 208.6 | 194.5 | 208.6 | 190.0 | 150.5 | 141.7 | 140.8 | top |  |
| 15 | Thunderwake Handguards (278510) | 189.1 |  |  |  | 189.1 | 206.0 | 189.8 | 171.1 | 143.1 | 147.3 | 147.7 | top |  |
| 16 | Warder's Gloves (250553) | 203.1 |  |  |  | 203.1 | 186.8 | 203.3 | 189.3 | 153.5 | 129.9 | 127.7 | top, guide |  |
| 17 | Starbreaker Gauntlets (278496) | 190.3 |  |  |  | 190.3 | 178.9 | 190.5 | 170.3 | 142.9 | 150.9 | 151.9 | top |  |
| 18 | Deathbone Gauntlets (14622) | 168.7 |  |  | 21.6 | 190.2 | 175.9 | 190.5 | 176.2 | 141.6 | 119.3 | 117.5 | top, guide |  |
| 19 | Gauntlets of Lunar Resolve (278310) | 189.7 |  |  |  | 189.7 | 179.6 | 189.8 | 167.9 | 134.3 | 138.3 | 139.0 | top |  |
| 20 | Justice Gloves (280931) | 181.4 |  |  | 6.9 | 188.3 | 179.0 | 188.6 | 166.6 | 133.6 | 137.4 | 137.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 21 | Raider Gauntlets (272096) | 186.4 |  |  |  | 186.4 | 174.0 | 186.3 | 168.1 | 137.5 | 135.1 | 135.8 | top |  |
| 22 | Justicar's Gloves (250555) | 184.6 |  |  |  | 184.6 | 175.1 | 184.6 | 167.9 | 140.5 | 146.0 | 146.5 | top |  |
| 23 | Reiver Claws (13162) | 183.8 |  |  |  | 183.8 | 172.1 | 184.1 | 162.1 | 132.0 | 139.9 | 140.9 | top |  |
| 25 | Octofinger Gauntlets (280086) | 171.2 |  |  |  | 171.2 | 183.0 | 172.2 | 147.6 | 112.1 | 106.2 | 106.6 | top |  |
| 26 | Force Imbued Gauntlets (18383) | 173.6 | 9.0 |  |  | 182.6 | 169.5 | 182.7 | 164.9 | 128.2 | 113.8 | 112.7 | guide |  |
| 27 | Sentinel's Gloves (250552) | 181.6 |  |  |  | 181.6 | 166.4 | 181.7 | 168.6 | 133.5 | 109.3 | 107.2 | top, guide |  |
| 29 | Stonegrip Gauntlets (13072) | 178.6 |  |  |  | 178.6 | 164.0 | 178.7 | 165.0 | 129.9 | 108.6 | 106.7 | guide |  |
| 30 | Heartflame Gauntlets (280028) | 176.9 |  |  |  | 176.9 | 165.1 | 177.3 | 159.7 | 135.3 | 145.7 | 146.3 | top |  |
| 33 | Gloves of Stolen Divinity (280209) | 175.2 |  |  |  | 175.2 | 158.2 | 175.1 | 160.8 | 142.1 | 133.7 | 134.6 | top |  |
| 34 | Gauntlets of Valor (16737) | 163.3 |  |  | 10.5 | 173.8 | 162.3 | 173.8 | 159.1 | 129.2 | 121.5 | 121.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Blessed Plate Gauntlet (250588) | 143.2 |  |  | 22.6 | 165.8 | 158.3 | 165.8 | 150.0 | 125.1 | 128.3 | 128.8 | set partner |  |
| 43 | Soulforge Fists (226982) | 143.6 |  |  | 22.0 | 165.6 | 157.8 | 165.8 | 148.6 | 122.1 | 125.5 | 126.0 | set partner |  |
| 52 | Lightforge Gauntlets (16724) | 132.9 |  |  | 23.4 | 156.3 | 149.3 | 156.4 | 140.7 | 115.0 | 118.8 | 119.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Imperial Plate Gauntlets (250589) | 128.8 |  |  | 18.6 | 147.4 | 140.7 | 147.4 | 132.0 | 107.3 | 110.3 | 110.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 85 | Beaststalker's Gloves (16676) | 123.5 |  |  | 8.9 | 132.5 | 121.9 | 132.4 | 119.5 | 99.7 | 90.9 | 91.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Gauntlets of Elements (16672) | 91.6 |  |  | 22.1 | 113.7 | 132.4 | 114.3 | 103.6 | 86.7 | 89.7 | 89.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Savage Gladiator Grips (11730) | 125.9 |  |  |  | 125.9 | 117.0 | 125.9 | 112.3 | 91.9 | 86.7 | 87.3 | unvalued: set not in the sim |  |
| 112 | Shadowcraft Gloves (16712) | 109.9 |  |  | 8.9 | 118.8 | 109.4 | 118.6 | 109.6 | 95.1 | 86.4 | 86.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Dreadmist Wraps (16705) | 65.9 |  |  | 22.1 | 88.0 | 111.2 | 88.6 | 79.6 | 67.4 | 67.6 | 67.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Stormshroud Gloves (21278) | 71.1 |  |  | 10.0 | 81.1 | 101.3 | 81.9 | 73.0 | 63.2 | 69.8 | 70.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 182 | Magister's Gloves (16684) | 58.9 |  |  | 22.1 | 81.0 | 78.3 | 81.2 | 75.7 | 68.5 | 69.2 | 69.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Gloves (16692) | 52.5 |  |  | 22.1 | 74.6 | 72.2 | 74.8 | 69.4 | 62.3 | 62.7 | 63.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Wildheart Gloves (16717) | 36.1 |  |  | 27.3 | 63.4 | 61.4 | 63.5 | 59.9 | 54.1 | 55.4 | 55.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (40 of 2161 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Primeval Beast Girdle (278393) | 267.4 |  |  |  | 267.4 | 250.3 | 267.7 | 248.7 | 209.6 | 199.0 | 197.9 | top |  |
| 2 | Rootbound Girdle (278240) | 256.4 |  |  |  | 256.4 | 266.4 | 257.0 | 234.8 | 192.6 | 183.4 | 182.5 | top, current | yes |
| 3 | Belt of Fallen Kingdoms (278513) | 238.0 |  |  |  | 238.0 | 221.1 | 237.9 | 209.6 | 168.4 | 146.3 | 145.1 | top |  |
| 4 | Girdle of the Drowned (278424) | 214.0 |  |  |  | 214.0 | 229.5 | 214.7 | 193.4 | 159.0 | 165.5 | 166.0 | top |  |
| 5 | Shattering Star Girdle (278303) | 229.0 |  |  |  | 229.0 | 228.5 | 229.5 | 202.4 | 165.0 | 173.3 | 174.5 | top |  |
| 6 | Redeemer's Waistcord (272405) | 218.7 |  |  |  | 218.7 | 205.4 | 219.0 | 193.1 | 158.8 | 165.9 | 167.2 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 215.7 |  |  |  | 215.7 | 202.0 | 215.7 | 198.3 | 169.8 | 166.1 | 166.8 | top |  |
| 8 | Soulforge Waistguard (226986) | 188.9 |  |  | 22.0 | 210.9 | 199.5 | 211.1 | 192.1 | 159.9 | 155.7 | 155.7 | top, guide |  |
| 9 | Soulforge Belt (226971) | 170.4 |  |  | 22.0 | 192.3 | 209.8 | 193.0 | 174.2 | 144.1 | 149.2 | 149.6 | top, guide |  |
| 10 | Cord of Ancient Burden (278497) | 207.7 |  |  |  | 207.7 | 187.2 | 207.7 | 196.4 | 164.6 | 124.8 | 122.6 | top |  |
| 11 | Vindicator's Belt (272404) | 200.9 |  |  |  | 200.9 | 190.9 | 200.9 | 183.9 | 154.7 | 161.6 | 162.1 | top, guide |  |
| 12 | Waistband of Ala'ro (278320) | 183.3 |  |  |  | 183.3 | 200.6 | 184.1 | 166.2 | 139.5 | 143.5 | 143.9 | top |  |
| 13 | Warder's Waistguard (250573) | 197.3 |  |  |  | 197.3 | 181.9 | 197.4 | 184.9 | 152.2 | 131.5 | 129.5 | top, guide |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 189.6 |  |  |  | 189.6 | 176.4 | 189.5 | 168.1 | 133.1 | 130.6 | 131.3 | top |  |
| 15 | Brigam Girdle (13142) | 169.9 |  |  |  | 169.9 | 187.6 | 170.4 | 149.8 | 117.2 | 121.0 | 121.6 | top, guide |  |
| 16 | Belt of Valor (16736) | 175.1 |  |  | 10.5 | 185.5 | 171.3 | 185.5 | 171.7 | 141.1 | 124.9 | 124.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Defiler's Plate Girdle (20204) | 169.8 |  |  | 11.7 | 181.6 | 170.6 | 181.8 | 162.9 | 136.5 | 145.2 | 146.1 | top |  |
| 18 | Rainbow Girdle (13384) | 181.7 |  |  |  | 181.7 | 170.0 | 181.6 | 165.2 | 138.2 | 137.3 | 137.8 | top |  |
| 19 | Deathbone Girdle (14620) | 159.3 |  |  | 21.6 | 180.9 | 167.7 | 181.1 | 167.3 | 135.0 | 114.8 | 113.1 | top, guide |  |
| 20 | Soulforge Cord (226978) | 158.0 |  |  | 22.0 | 180.0 | 170.4 | 180.3 | 161.1 | 134.1 | 139.3 | 140.1 | top |  |
| 21 | Belt of Endless Marches (278256) | 179.6 |  |  |  | 179.6 | 162.8 | 179.3 | 162.3 | 136.2 | 118.9 | 119.7 | top |  |
| 22 | Lightforge Belt (16723) | 146.2 |  |  | 23.4 | 169.6 | 175.1 | 170.0 | 154.3 | 129.0 | 133.4 | 133.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Justicar's Waistguard (250575) | 174.8 |  |  |  | 174.8 | 166.0 | 174.8 | 158.6 | 132.5 | 137.2 | 137.8 | top, guide |  |
| 24 | Winterhide Cinch (278616) | 169.6 |  |  |  | 169.6 | 143.5 | 169.5 | 158.9 | 143.2 | 124.4 | 130.4 | top |  |
| 25 | Sentinel's Waistguard (250572) | 168.9 |  |  |  | 168.9 | 155.1 | 169.0 | 157.5 | 125.9 | 104.4 | 102.4 | guide |  |
| 29 | Belt of Faded Steps (278416) | 161.9 |  |  |  | 161.9 | 151.9 | 162.3 | 144.2 | 121.5 | 128.0 | 129.0 | top |  |
| 30 | Officer's Waistguard (250571) | 162.2 |  |  |  | 162.2 | 151.0 | 162.0 | 145.4 | 118.5 | 114.6 | 115.2 | guide |  |
| 32 | Grovemender's Cinch (278392) | 158.1 |  |  |  | 158.1 | 147.8 | 158.6 | 142.7 | 123.3 | 130.9 | 131.6 | top |  |
| 36 | Blessed Plate Belt (250592) | 133.1 |  |  | 22.6 | 155.7 | 148.8 | 155.7 | 143.5 | 122.4 | 127.3 | 127.6 | set partner |  |
| 39 | Clutchlord's Support (275626) | 150.7 |  |  |  | 150.7 | 143.3 | 150.7 | 131.4 | 102.4 | 104.3 | 105.0 | guide |  |
| 44 | Goregasher Support (275623) | 147.6 |  |  |  | 147.6 | 140.5 | 147.6 | 130.1 | 102.7 | 105.7 | 106.2 | guide |  |
| 53 | Defiler's Chain Girdle (20150) | 128.9 |  |  | 11.7 | 140.7 | 132.0 | 140.9 | 126.8 | 110.0 | 116.2 | 116.9 | set partner |  |
| 72 | Imperial Plate Belt (12424) | 113.7 |  |  | 18.6 | 132.3 | 126.5 | 132.3 | 119.0 | 97.7 | 100.3 | 100.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 101 | Shadowcraft Belt (16713) | 107.2 |  |  | 8.9 | 116.1 | 106.9 | 115.9 | 107.3 | 93.4 | 84.7 | 85.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Beaststalker's Belt (16680) | 103.8 |  |  | 8.9 | 112.8 | 104.5 | 112.7 | 102.9 | 87.0 | 81.9 | 82.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Cord of Elements (16673) | 76.1 |  |  | 22.1 | 98.2 | 92.4 | 98.4 | 90.1 | 75.7 | 77.8 | 78.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Dreadmist Belt (16702) | 70.6 |  |  | 22.1 | 92.7 | 88.5 | 92.9 | 86.8 | 78.1 | 79.0 | 79.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Wildheart Belt (16716) | 62.2 |  |  | 27.3 | 89.5 | 86.5 | 89.7 | 82.6 | 73.2 | 73.6 | 73.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Magister's Belt (16685) | 52.5 |  |  | 22.1 | 74.6 | 71.2 | 74.9 | 70.4 | 64.2 | 65.0 | 65.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Belt (16696) | 36.4 |  |  | 22.1 | 58.5 | 56.7 | 58.7 | 55.1 | 50.7 | 51.2 | 51.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (46 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Legguards (226988) | 330.5 |  |  | 22.0 | 352.4 | 329.3 | 352.7 | 322.6 | 262.0 | 258.4 | 257.6 | top, current | yes |
| 2 | Legguards of the Last Stand (278267) | 338.6 |  |  |  | 338.6 | 306.0 | 338.9 | 299.4 | 250.4 | 215.1 | 212.0 | top |  |
| 3 | Justice Legguards (280940) | 301.7 |  |  | 21.8 | 323.4 | 338.6 | 324.5 | 293.4 | 236.8 | 225.9 | 224.7 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Mortal King Legguards (278486) | 329.0 |  |  |  | 329.0 | 305.8 | 329.0 | 294.0 | 242.0 | 242.9 | 244.5 | top |  |
| 5 | Talusguard Legplates (278920) | 328.3 |  |  |  | 328.3 | 296.9 | 328.3 | 289.1 | 238.7 | 207.4 | 204.5 | top |  |
| 6 | Outrider's Plate Legguards (22651) | 312.2 |  |  |  | 312.2 | 320.4 | 313.0 | 276.7 | 223.3 | 234.8 | 236.1 | top |  |
| 7 | Justice Leggings (280927) | 294.1 |  |  | 21.9 | 315.9 | 299.1 | 316.4 | 283.9 | 237.1 | 248.9 | 249.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Azerothium Legplates (279265) | 315.5 |  |  |  | 315.5 | 294.0 | 315.2 | 281.9 | 228.3 | 221.3 | 222.7 | top, guide |  |
| 9 | Undertow Legplates (278932) | 305.0 |  |  |  | 305.0 | 285.8 | 305.5 | 278.9 | 239.0 | 257.5 | 258.4 | top |  |
| 10 | Legplates of Valor (16732) | 283.7 |  |  | 10.5 | 294.2 | 274.8 | 293.9 | 264.4 | 212.2 | 226.2 | 227.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Justice Legguards (273916) | 280.4 |  |  |  | 280.4 | 293.9 | 281.3 | 252.8 | 200.2 | 188.9 | 187.6 | top |  |
| 12 | Enriched Thorium Leggings (250596) | 283.8 |  |  |  | 283.8 | 264.3 | 283.9 | 258.1 | 206.9 | 189.5 | 188.3 | top, guide |  |
| 13 | Outrider's Chain Leggings (22673) | 282.6 |  |  |  | 282.6 | 281.6 | 282.8 | 255.3 | 215.8 | 199.1 | 200.2 | top |  |
| 14 | Justice Legplates (280933) | 274.5 |  |  | 6.9 | 281.4 | 265.0 | 281.8 | 248.9 | 202.8 | 212.9 | 214.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 15 | Leggings of Ancient Council (278443) | 277.9 |  |  |  | 277.9 | 260.7 | 278.5 | 250.5 | 215.5 | 226.9 | 228.2 | top |  |
| 16 | Magically Fortified Legguards (284261) | 278.3 |  |  |  | 278.3 | 260.7 | 278.4 | 251.4 | 202.4 | 192.3 | 191.9 | top, guide |  |
| 17 | Justice Leggings (273908) | 275.7 |  |  |  | 275.7 | 259.8 | 276.2 | 245.7 | 202.1 | 213.3 | 214.3 | top |  |
| 18 | Greatbear Legguards (278958) | 273.3 |  |  |  | 273.3 | 235.1 | 273.1 | 259.6 | 226.7 | 181.8 | 186.2 | top |  |
| 19 | Titanic Leggings (22385) | 232.9 |  |  |  | 232.9 | 270.7 | 234.1 | 208.6 | 167.9 | 182.3 | 182.6 | top |  |
| 20 | Wraithplate Leggings (18690) | 268.7 |  |  |  | 268.7 | 252.6 | 268.5 | 225.3 | 172.6 | 167.0 | 167.8 | top, guide |  |
| 21 | Legplates of Vigilance (22328) | 263.1 |  |  |  | 263.1 | 267.4 | 263.8 | 241.0 | 186.1 | 153.5 | 150.4 | top, guide |  |
| 22 | Warmaster Legguards (12935) | 265.5 |  |  |  | 265.5 | 250.9 | 266.7 | 228.8 | 178.0 | 163.0 | 163.4 | top, guide |  |
| 23 | Overgrowth Leggings (279516) | 252.8 |  |  |  | 252.8 | 266.5 | 253.6 | 228.7 | 191.5 | 197.0 | 197.7 | top |  |
| 24 | Soulforge Legplates (226972) | 244.2 |  |  | 22.0 | 266.2 | 253.5 | 266.4 | 240.0 | 197.8 | 204.4 | 205.3 | top |  |
| 25 | Justice Legplates (273912) | 257.6 |  |  |  | 257.6 | 242.2 | 258.1 | 227.1 | 184.2 | 193.8 | 194.9 | top |  |
| 26 | Deathbone Legguards (14623) | 233.6 |  |  | 21.6 | 255.2 | 235.9 | 255.5 | 235.0 | 187.0 | 158.2 | 155.9 | guide |  |
| 28 | Legplates of Reinforced Crystal (280024) | 254.4 |  |  |  | 254.4 | 239.0 | 254.6 | 224.3 | 180.9 | 190.4 | 191.7 | top |  |
| 29 | Pristine Scorpid Leggings (252606) | 250.4 |  |  |  | 250.4 | 235.6 | 250.8 | 234.8 | 210.2 | 224.9 | 225.4 | top |  |
| 30 | Enchanted Thorium Leggings (12619) | 248.7 |  |  |  | 248.7 | 231.6 | 248.8 | 225.8 | 178.2 | 163.8 | 162.7 | guide |  |
| 32 | Lightforge Legplates (16728) | 222.6 |  |  | 23.4 | 246.0 | 231.7 | 246.0 | 221.7 | 182.1 | 181.2 | 182.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Blessed Plate Leggings (250591) | 220.5 |  |  | 22.6 | 243.1 | 231.7 | 243.1 | 218.8 | 180.8 | 185.7 | 186.5 | set partner |  |
| 38 | Legplates of the Eternal Guardian (11927) | 239.1 |  |  |  | 239.1 | 197.9 | 239.0 | 204.9 | 176.7 | 114.5 | 107.5 | guide |  |
| 43 | Soulforge Leggings (226980) | 211.8 |  |  | 22.0 | 233.8 | 222.3 | 234.0 | 208.1 | 167.9 | 172.8 | 173.7 | set partner |  |
| 57 | Imperial Plate Leggings (12429) | 192.9 |  |  | 18.6 | 211.4 | 201.4 | 211.4 | 188.4 | 151.5 | 155.9 | 156.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 66 | Savage Gladiator Leggings (11728) | 196.7 |  |  |  | 196.7 | 181.6 | 196.5 | 177.3 | 146.9 | 136.6 | 137.5 | unvalued: set not in the sim |  |
| 68 | Krol'dok Warplate Legplates (287013) | 193.9 |  |  |  | 193.9 | 179.7 | 194.0 | 176.2 | 138.1 | 121.4 | 120.2 | guide: set not in the sim |  |
| 79 | Beaststalker's Pants (16678) | 177.6 |  |  | 8.9 | 186.6 | 169.5 | 186.3 | 170.6 | 144.3 | 129.0 | 129.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Shadowcraft Pants (16709) | 154.2 |  |  | 8.9 | 163.2 | 148.0 | 162.8 | 149.1 | 128.0 | 110.9 | 111.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Kilt of Elements (16668) | 136.8 |  |  | 22.1 | 158.9 | 149.7 | 159.1 | 145.6 | 123.0 | 127.1 | 127.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Wildheart Kilt (16719) | 118.6 |  |  | 27.3 | 145.9 | 140.4 | 146.1 | 135.3 | 119.0 | 121.3 | 121.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Stormshroud Pants (15057) | 126.4 |  |  | 10.0 | 136.4 | 125.3 | 137.5 | 121.4 | 107.2 | 109.8 | 110.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 152 | Defias Enforcer's Legguards (276746) | 124.5 |  |  |  | 124.5 | 130.8 | 124.7 | 120.6 | 100.0 | 85.6 | 86.9 | unvalued: set not in the sim |  |
| 154 | Magister's Leggings (16687) | 88.6 |  |  | 22.1 | 110.7 | 130.1 | 111.3 | 101.8 | 88.4 | 89.7 | 89.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Dreadmist Leggings (16699) | 101.4 |  |  | 22.1 | 123.5 | 118.8 | 123.7 | 114.4 | 101.8 | 102.7 | 103.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | The Postmaster's Trousers (13389) | 95.5 |  |  | 16.8 | 112.4 | 107.9 | 112.7 | 104.4 | 93.3 | 94.6 | 95.0 | set partner |  |
| 207 | Devout Skirt (16694) | 79.9 |  |  | 22.1 | 102.0 | 98.3 | 102.2 | 94.3 | 83.6 | 84.3 | 84.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (44 of 2202 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 267.4 |  |  | 21.8 | 289.1 | 260.3 | 289.4 | 266.2 | 225.3 | 207.4 | 211.7 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Justice Greaves (280926) | 242.6 |  |  | 21.9 | 264.5 | 250.1 | 264.9 | 240.4 | 204.9 | 216.5 | 217.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Depleted Thorium Sabatons (279263) | 261.0 |  |  |  | 261.0 | 247.8 | 261.1 | 235.6 | 194.9 | 201.6 | 202.5 | top, guide |  |
| 4 | Earthshaker Sabatons (278961) | 251.4 |  |  |  | 251.4 | 219.5 | 251.4 | 230.5 | 191.4 | 182.6 | 189.9 | top |  |
| 5 | Justice Sabatons (273919) | 248.2 |  |  |  | 248.2 | 221.9 | 248.4 | 227.2 | 189.1 | 172.4 | 176.0 | top |  |
| 6 | Broodweaver's Sabatons (279496) | 243.9 |  |  |  | 243.9 | 230.9 | 244.1 | 218.3 | 177.6 | 184.0 | 184.9 | top |  |
| 7 | Soulforge Sabatons (226991) | 221.6 |  |  | 22.0 | 243.5 | 230.5 | 243.7 | 218.9 | 178.3 | 173.7 | 174.0 | top, guide |  |
| 8 | Justice Treads (280932) | 218.2 |  |  | 6.9 | 225.1 | 211.6 | 225.5 | 198.9 | 162.6 | 171.2 | 172.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 9 | Monolith Sabatons (278439) | 223.4 |  |  |  | 223.4 | 206.5 | 223.5 | 205.9 | 163.6 | 144.3 | 142.5 | top |  |
| 10 | Soulforge Warboots (226974) | 201.3 |  |  | 22.0 | 223.2 | 212.8 | 223.4 | 202.6 | 169.3 | 174.9 | 175.6 | top, guide |  |
| 11 | Justice Greaves (273911) | 222.4 |  |  |  | 222.4 | 208.7 | 222.8 | 200.0 | 167.3 | 177.9 | 178.9 | top |  |
| 12 | Pulsewalker Boots (278919) | 221.4 |  |  |  | 221.4 | 200.7 | 221.3 | 199.1 | 169.2 | 158.5 | 159.6 | top |  |
| 13 | Rootbreaker Boots (278214) | 220.5 |  |  |  | 220.5 | 205.7 | 220.3 | 197.2 | 159.1 | 155.2 | 155.7 | top |  |
| 14 | Froststride Sabatons (278316) | 209.7 |  |  |  | 209.7 | 198.7 | 209.9 | 184.5 | 146.3 | 149.9 | 150.9 | top |  |
| 15 | Fallen Grove Sabatons (278253) | 208.6 |  |  |  | 208.6 | 197.6 | 208.6 | 183.4 | 144.8 | 148.6 | 149.5 | top |  |
| 16 | Defiler's Plate Greaves (20208) | 193.6 |  |  | 11.7 | 205.3 | 191.6 | 205.1 | 184.7 | 150.9 | 146.7 | 147.5 | top |  |
| 17 | Boots of Valor (16734) | 191.2 |  |  | 10.5 | 201.7 | 189.3 | 201.7 | 180.4 | 144.9 | 139.2 | 139.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Ribsteel Footguards (13259) | 200.8 |  |  |  | 200.8 | 187.5 | 200.7 | 177.9 | 142.2 | 138.3 | 139.2 | top |  |
| 19 | Boots of Emerald Lightning (278444) | 189.3 |  |  |  | 189.3 | 199.6 | 189.7 | 169.7 | 139.0 | 126.4 | 127.0 | top |  |
| 20 | Warder's Sabatons (250563) | 199.0 |  |  |  | 199.0 | 183.9 | 199.2 | 185.0 | 150.8 | 132.9 | 131.2 | top, guide |  |
| 21 | Justice Treads (273915) | 197.5 |  |  |  | 197.5 | 185.1 | 197.9 | 173.7 | 141.0 | 149.5 | 150.3 | top |  |
| 22 | Master Cannoneer Boots (13381) | 194.5 |  |  |  | 194.5 | 174.7 | 194.4 | 162.6 | 137.0 | 124.3 | 123.3 | guide |  |
| 24 | Deathbone Sabatons (14621) | 168.4 |  |  | 21.6 | 189.9 | 175.5 | 190.2 | 175.9 | 140.7 | 119.0 | 117.1 | top, guide |  |
| 25 | Lightforge Boots (16725) | 165.1 |  |  | 23.4 | 188.5 | 179.9 | 188.5 | 167.9 | 135.8 | 138.8 | 139.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Stillwater Striders (278930) | 188.2 |  |  |  | 188.2 | 169.6 | 188.1 | 170.7 | 148.7 | 136.8 | 137.8 | top |  |
| 28 | Ashleaf Treads (278409) | 167.9 |  |  |  | 167.9 | 185.4 | 168.6 | 155.3 | 126.5 | 111.1 | 109.8 | top |  |
| 30 | Soulforge Treads (226983) | 160.8 |  |  | 22.0 | 182.8 | 173.9 | 182.9 | 163.0 | 132.0 | 135.8 | 136.4 | set partner |  |
| 31 | Sapphiron's Scale Boots (13070) | 182.8 |  |  |  | 182.8 | 170.7 | 182.7 | 162.9 | 130.7 | 128.2 | 128.9 | guide |  |
| 35 | Snowrunners (278656) | 178.5 |  |  |  | 178.5 | 169.6 | 178.8 | 161.9 | 136.5 | 140.3 | 141.0 | top |  |
| 45 | Entrenching Boots (22270) | 166.9 |  |  |  | 166.9 | 156.6 | 167.1 | 151.4 | 122.1 | 119.2 | 119.0 | guide |  |
| 48 | Defiler's Chain Greaves (20154) | 153.4 |  |  | 11.7 | 165.2 | 152.9 | 165.1 | 148.4 | 123.4 | 113.8 | 114.5 | set partner |  |
| 56 | Imperial Plate Boots (12426) | 140.6 |  |  | 18.6 | 159.1 | 151.8 | 159.1 | 142.3 | 115.0 | 118.5 | 119.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Blessed Plate Boots (250587) | 133.5 |  |  | 22.6 | 156.1 | 149.1 | 156.1 | 142.4 | 119.3 | 123.6 | 124.0 | set partner |  |
| 59 | Beaststalker's Boots (16675) | 146.4 |  |  | 8.9 | 155.3 | 141.4 | 155.1 | 141.0 | 118.7 | 105.4 | 106.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Savage Gladiator Greaves (11731) | 150.7 |  |  |  | 150.7 | 138.7 | 150.5 | 136.1 | 113.0 | 104.4 | 105.0 | unvalued: set not in the sim |  |
| 73 | Boots of Elements (16670) | 123.8 |  |  | 22.1 | 145.8 | 136.5 | 145.7 | 136.3 | 119.6 | 117.3 | 117.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Shadowcraft Boots (16711) | 122.4 |  |  | 8.9 | 131.3 | 126.8 | 131.2 | 120.6 | 103.9 | 89.9 | 90.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Dreadmist Sandals (16704) | 94.0 |  |  | 22.1 | 116.1 | 111.9 | 116.2 | 106.9 | 94.4 | 94.7 | 95.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | The Postmaster's Treads (13391) | 85.7 |  |  | 16.8 | 102.5 | 98.6 | 102.7 | 94.4 | 83.5 | 84.0 | 84.5 | set partner |  |
| 163 | Wildheart Boots (16715) | 69.6 |  |  | 27.3 | 96.9 | 93.5 | 97.0 | 89.0 | 77.6 | 78.2 | 78.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Defias Enforcer's Prowlers (287021) | 87.8 |  |  |  | 87.8 | 83.8 | 87.8 | 78.0 | 64.5 | 64.5 | 65.0 | unvalued: set not in the sim |  |
| 192 | Magister's Boots (16682) | 63.3 |  |  | 22.1 | 85.3 | 82.4 | 85.5 | 80.2 | 72.9 | 73.9 | 74.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Devout Sandals (16691) | 53.9 |  |  | 22.1 | 76.0 | 73.5 | 76.2 | 70.3 | 62.5 | 62.7 | 63.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Stormcloth Boots (10039) | 65.7 |  |  |  | 65.7 | 62.7 | 65.7 | 59.8 | 51.4 | 52.1 | 52.4 | unvalued: set not in the sim |  |

## finger (39 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 105.3 |  |  |  | 105.3 | 132.1 | 106.0 | 96.9 | 83.9 | 85.7 | 85.8 | top |  |
| 2 | Gloomrunner's Ring (278426) | 100.4 |  |  |  | 100.4 | 131.2 | 100.9 | 91.2 | 76.6 | 68.0 | 68.1 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 130.9 |  |  |  | 130.9 | 104.8 | 130.9 | 127.1 | 113.7 | 80.7 | 85.2 | top, guide |  |
| 4 | Ring of Violet Diamonds (278921) | 125.4 |  |  |  | 125.4 | 103.9 | 125.4 | 125.0 | 122.8 | 114.9 | 121.0 | top, current | yes |
| 5 | Watcher's Signet of Vigilance (275980) | 124.6 |  |  |  | 124.6 | 98.8 | 124.7 | 121.7 | 109.3 | 76.4 | 80.9 | top |  |
| 6 | Warden's Signet of Brilliance (275982) | 123.4 |  |  |  | 123.4 | 115.5 | 123.7 | 114.4 | 105.5 | 111.8 | 112.4 | top, current | yes |
| 7 | Purified Loop (278927) | 122.3 |  |  |  | 122.3 | 113.7 | 122.5 | 118.6 | 105.7 | 92.9 | 91.6 | top |  |
| 8 | Tracker's Signet of Vigilance (275975) | 114.8 |  |  |  | 114.8 | 89.9 | 114.8 | 112.2 | 101.5 | 71.2 | 75.9 | top |  |
| 9 | Nordrassil's Ward (279518) | 112.2 |  |  |  | 112.2 | 102.9 | 112.3 | 106.1 | 87.4 | 67.9 | 66.3 | top |  |
| 10 | Watcher's Signet of Brilliance (275977) | 111.0 |  |  |  | 111.0 | 103.7 | 111.3 | 102.9 | 95.3 | 101.4 | 102.0 | top |  |
| 11 | Band of the Better Half (284716) | 110.5 |  |  |  | 110.5 | 86.7 | 110.5 | 107.0 | 102.2 | 88.6 | 96.2 | top, unvalued: set not in the sim |  |
| 12 | Don Julio's Band (19325) | 85.5 |  |  |  | 85.5 | 105.6 | 86.3 | 76.8 | 67.8 | 72.9 | 73.3 | top, guide |  |
| 13 | Cutthroat's Signet (272408) | 81.3 |  |  |  | 81.3 | 99.5 | 81.6 | 74.7 | 64.0 | 54.6 | 54.7 | top, guide |  |
| 14 | Don Mauricio's Band of Domination (22433) | 98.8 |  |  |  | 98.8 | 92.0 | 99.1 | 90.9 | 83.8 | 89.3 | 89.9 | top, guide |  |
| 15 | Initiate's Signet of Vigilance (275971) | 98.7 |  |  |  | 98.7 | 75.0 | 98.7 | 97.3 | 89.3 | 61.8 | 66.5 | top |  |
| 16 | Dragonslayer's Signet (18403) | 97.6 |  |  |  | 97.6 | 88.2 | 98.1 | 91.3 | 82.5 | 86.4 | 87.5 | top |  |
| 17 | Warden's Signet of Ferocity (275981) | 74.5 |  |  |  | 74.5 | 97.6 | 75.0 | 67.4 | 57.3 | 57.6 | 57.8 | top, guide |  |
| 18 | Ring of Root and Star (278506) | 97.6 |  |  |  | 97.6 | 89.3 | 97.6 | 92.5 | 80.0 | 65.4 | 64.8 | top |  |
| 19 | Rune Band of Wizardry (22339) | 74.6 |  |  |  | 74.6 | 97.5 | 75.2 | 69.8 | 61.5 | 63.7 | 63.6 | top, guide |  |
| 20 | Ring of Feral Hunger (279512) | 95.4 |  |  |  | 95.4 | 91.5 | 95.6 | 90.2 | 82.2 | 84.3 | 84.5 | top |  |
| 21 | Watcher's Signet of Ferocity (275976) | 69.3 |  |  |  | 69.3 | 92.6 | 69.8 | 62.6 | 53.0 | 53.3 | 53.4 | top |  |
| 22 | Nighthunt Signet (278547) | 91.6 |  |  |  | 91.6 | 83.1 | 91.7 | 86.4 | 77.2 | 72.1 | 72.8 | top |  |
| 23 | Tracker's Signet of Brilliance (275973) | 89.5 |  |  |  | 89.5 | 83.1 | 89.8 | 82.5 | 76.4 | 82.0 | 82.5 | top |  |
| 24 | Myrmidon's Signet (2246) | 89.5 |  |  |  | 89.5 | 83.8 | 89.5 | 81.8 | 71.0 | 66.0 | 66.4 | top |  |
| 25 | Ring of Last Light (278311) | 85.3 |  |  |  | 85.3 | 79.5 | 85.6 | 78.3 | 71.7 | 77.2 | 77.8 | top |  |
| 29 | Initiate's Signet of Brilliance (275969) | 77.1 |  |  |  | 77.1 | 71.3 | 77.4 | 71.0 | 66.2 | 71.7 | 72.2 | top |  |
| 30 | The Postmaster's Seal (13392) | 58.7 |  |  | 16.8 | 75.5 | 72.9 | 75.6 | 72.4 | 68.0 | 69.3 | 69.4 | top |  |
| 31 | Band of Flesh (13373) | 75.6 |  |  |  | 75.6 | 71.4 | 75.6 | 67.5 | 56.5 | 54.1 | 54.5 | guide |  |
| 32 | Venomvessel Ring (280015) | 48.8 |  |  |  | 48.8 | 75.5 | 49.3 | 42.8 | 33.7 | 33.8 | 33.9 | guide |  |
| 34 | Ezra's Seal of Authenticity (276396) | 74.4 |  |  |  | 74.4 | 69.6 | 74.7 | 68.9 | 57.8 | 46.4 | 45.9 | guide |  |
| 36 | Ring of Awareness (272409) | 74.3 |  |  |  | 74.3 | 66.3 | 74.4 | 74.3 | 62.8 | 41.0 | 38.9 | guide |  |
| 37 | Drakeclaw Band of the Monkey (10795, suffix 610) | 73.4 |  |  |  | 73.4 | 65.2 | 73.3 | 69.8 | 59.9 | 43.2 | 42.4 | guide |  |
| 38 | Band of the Steadfast Hero (22331) | 72.0 |  |  |  | 72.0 | 65.2 | 72.1 | 70.3 | 59.2 | 42.0 | 40.5 | guide |  |
| 40 | Ouroboros Ring (260216) | 70.7 |  |  |  | 70.7 | 67.4 | 70.7 | 62.5 | 50.7 | 51.1 | 51.5 | guide |  |
| 43 | Naglering (11669) | 61.6 | 8.1 |  |  | 69.7 | 64.1 | 69.7 | 65.9 | 54.7 | 42.2 | 41.2 | guide |  |
| 44 | Blood of the Martyr (17045) | 68.6 |  |  |  | 68.6 | 65.7 | 68.8 | 64.0 | 57.8 | 58.6 | 58.9 | guide |  |
| 55 | Blackstone Ring (17713) | 42.2 |  |  |  | 42.2 | 66.6 | 42.7 | 38.4 | 32.2 | 32.9 | 32.9 | guide |  |
| 124 | Signet of the Soulless Rider (284102) | 25.3 |  |  |  | 25.3 | 37.5 | 25.6 | 25.0 | 22.6 | 24.4 | 24.3 | unvalued: set not in the sim |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 199.4 |  |  | 199.4 | 199.4 | 199.4 | 199.4 | 199.4 | 199.4 | 199.4 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 33.9 | 125.9 |  |  | 159.9 | 156.0 | 160.1 | 156.6 | 155.8 | 160.6 | 160.9 | top |  |
| 3 | Flamebreak Talisman (280071) | 20.3 | 91.8 |  |  | 112.1 | 103.1 | 112.1 | 117.0 | 111.6 | 108.9 | 110.2 | top |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 101.4 |  |  | 101.4 | 101.4 | 101.4 | 101.4 | 101.4 | 101.4 | 101.4 | top |  |
| 5 | Adaptive Combat Assistant (272437) | 50.5 | 48.2 |  |  | 98.6 | 78.7 | 98.6 | 98.8 | 99.9 | 86.5 | 93.2 | top, current | yes |
| 6 | Onyxia Blood Talisman (18406) | 94.9 |  |  |  | 94.9 | 73.1 | 94.9 | 95.8 | 79.2 | 47.6 | 47.2 | top |  |
| 7 | Everlook Pathcarver (274759) | 0.0 | 81.3 |  |  | 81.3 | 82.4 | 81.3 | 81.3 | 81.3 | 81.9 | 81.3 | top |  |
| 8 | Seed of Eternity (278208) | 67.1 |  |  |  | 67.1 | 58.8 | 67.2 | 67.4 | 55.6 | 30.6 | 28.3 | top |  |
| 9 | Mark of the Chosen (17774) | 0.0 | 66.7 |  |  | 66.7 | 66.7 | 66.7 | 66.7 | 66.7 | 66.7 | 66.7 | top |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 61.5 |  |  | 61.5 | 61.5 | 61.5 | 61.5 | 61.5 | 61.5 | 61.5 | top |  |
| 11 | Weakness Analyzer (272438) | 55.0 | 5.2 |  |  | 60.2 | 57.6 | 60.2 | 59.3 | 57.1 | 59.6 | 59.6 | top |  |
| 12 | Frostwolf Insignia Rank 6 (17909) | 56.0 |  |  |  | 56.0 | 53.1 | 57.3 | 47.7 | 37.5 | 21.1 | 20.8 | top, unvalued: unmodelled use |  |
| 13 | Golden Banana (270226) | 0.0 | 56.4 |  |  | 56.4 | 56.4 | 56.4 | 56.4 | 56.4 | 56.4 | 56.4 | top |  |
| 14 | Heart of Wyrmthalak (22321) | 15.5 | 36.1 |  |  | 51.6 | 44.8 | 51.6 | 55.4 | 51.2 | 49.1 | 50.1 | top, guide |  |
| 15 | Defender's Grip Stabilizer (272440) | 46.6 |  |  |  | 46.6 | 37.4 | 46.8 | 52.2 | 43.5 | 12.0 | 8.6 | top, guide |  |
| 16 | Prism of Duality (278304) | 15.7 |  |  |  | 15.7 | 46.4 | 16.3 | 14.0 | 10.2 | 11.2 | 11.0 | top |  |
| 17 | Briarwood Reed (12930) | 45.8 |  |  |  | 45.8 | 43.7 | 45.9 | 45.1 | 43.3 | 45.4 | 45.4 | top, guide |  |
| 18 | Draconic Infused Emblem (22268) | 17.9 | 23.1 |  |  | 41.0 | 33.1 | 41.0 | 45.4 | 40.5 | 38.2 | 39.3 | top |  |
| 19 | Jewel of the Guard Captain (270225) | 41.4 |  |  |  | 41.4 | 38.3 | 41.5 | 39.4 | 38.0 | 41.5 | 41.7 | top |  |
| 20 | Smolderweb's Eye (13213) | 13.1 |  |  |  | 13.1 | 38.9 | 13.6 | 11.7 | 8.5 | 9.5 | 9.1 | top, guide |  |
| 21 | Defiler's Talisman (20072) | 37.5 |  |  |  | 37.5 | 36.0 | 37.5 | 32.6 | 26.6 | 25.7 | 26.0 | top, unvalued: unmodelled use |  |
| 22 | Shen'dralar Relic (277559) | 36.5 |  |  |  | 36.5 | 32.1 | 36.5 | 34.9 | 28.1 | 26.5 | 27.1 | top, guide |  |
| 23 | Relentless Raider's Seal (272060) | 36.0 |  |  |  | 36.0 | 32.9 | 36.0 | 33.1 | 26.8 | 25.5 | 26.0 | top |  |
| 25 | Zarla's Snack Pouch (276744) | 33.6 |  |  |  | 33.6 | 32.7 | 33.6 | 33.1 | 31.8 | 33.7 | 33.3 | top |  |
| 26 | Bolt's Charged Eyeball (280032) | 0.0 | 32.6 |  |  | 32.6 | 32.6 | 32.6 | 32.6 | 32.6 | 32.6 | 32.6 | top |  |
| 27 | The Lion Horn of Stormwind (14557) | 28.7 |  |  |  | 28.7 | 23.0 | 28.8 | 32.1 | 26.8 | 7.4 | 5.3 | guide |  |
| 28 | Darkmoon Card: Maelstrom (19289) | 0.0 | 31.7 |  |  | 31.7 | 31.7 | 31.7 | 31.7 | 31.7 | 31.7 | 31.7 | top, guide |  |
| 29 | Defiler's Talisman (21115) | 31.3 |  |  |  | 31.3 | 30.0 | 31.3 | 27.2 | 22.2 | 21.4 | 21.7 | unvalued: unmodelled use |  |
| 32 | Smotts' Compass (4130) | 28.0 |  |  |  | 28.0 | 26.5 | 28.7 | 23.9 | 18.7 | 10.6 | 10.4 | guide |  |
| 33 | Mark of Tyranny (13966) | 28.0 |  |  |  | 28.0 | 26.5 | 28.7 | 23.9 | 18.7 | 10.6 | 10.4 | guide |  |
| 34 | Frostwolf Insignia Rank 3 (17906) | 28.0 |  |  |  | 28.0 | 26.5 | 28.7 | 23.9 | 18.7 | 10.6 | 10.4 | unvalued: unmodelled use |  |
| 35 | Frostwolf Insignia Rank 4 (17907) | 28.0 |  |  |  | 28.0 | 26.5 | 28.7 | 23.9 | 18.7 | 10.6 | 10.4 | unvalued: unmodelled use |  |
| 36 | Frostwolf Insignia Rank 5 (17908) | 28.0 |  |  |  | 28.0 | 26.5 | 28.7 | 23.9 | 18.7 | 10.6 | 10.4 | unvalued: unmodelled use |  |
| 37 | Arena Grand Master (19024) | 28.0 |  |  |  | 28.0 | 26.5 | 28.7 | 23.9 | 18.7 | 10.6 | 10.4 | guide: unmodelled use |  |
| 38 | Guardian Talisman (1490) | 28.1 |  |  |  | 28.1 | 27.0 | 28.1 | 24.5 | 20.0 | 19.2 | 19.5 | guide |  |
| 39 | Hyper-Radiant Flame Reflector (18638) | 21.5 |  |  |  | 21.5 | 12.0 | 21.5 | 26.8 | 21.0 | 18.1 | 19.5 | unvalued: unmodelled use |  |
| 41 | Infernal Lasso (219345) | 24.4 |  |  |  | 24.4 | 23.3 | 24.5 | 24.1 | 23.1 | 24.2 | 24.2 | unvalued: unmodelled use |  |
| 47 | Glimmering Mithril Insignia (10418) | 20.6 |  |  |  | 20.6 | 19.3 | 20.6 | 17.6 | 12.7 | 13.4 | 13.5 | unvalued: unmodelled use |  |
| 48 | Cannonball Runner (13382) | 6.5 |  |  |  | 6.5 | 19.3 | 6.8 | 5.8 | 4.2 | 4.7 | 4.6 | unvalued: unmodelled use |  |
| 49 | Force of Will (11810) | 14.3 | 3.1 |  |  | 17.5 | 14.7 | 17.5 | 19.2 | 16.5 | 6.8 | 5.8 | guide |  |
| 59 | Smoking Heart of the Mountain (11811) | 8.4 |  |  |  | 8.4 | 5.1 | 8.4 | 10.4 | 8.2 | 7.3 | 7.6 | guide |  |
| 66 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.7 | 0.0 | 0.0 | 0.0 | 0.4 | 0.0 | unvalued: unmodelled use |  |
| 68 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 104 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 109 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (37 of 661 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blade of Necromancy (22332) | 219.9 |  | 65.8 |  | 285.7 | 275.5 | 286.0 | 282.2 | 273.7 | 283.7 | 283.5 | top, guide |  |
| 2 | Hand of Edward the Odd (2243) | 275.9 |  |  |  | 275.9 | 263.0 | 276.4 | 271.5 | 261.1 | 273.6 | 273.4 | top, current | yes |
| 3 | Dimensional Blade of the Channeler (15219, suffix 990622) | 183.9 |  | 60.4 |  | 244.2 | 235.8 | 244.4 | 238.4 | 228.3 | 234.8 | 234.9 | top, guide |  |
| 4 | Flurry Axe (871) | 0.0 | 125.6 | 116.5 |  | 242.1 | 242.1 | 242.1 | 242.1 | 242.1 | 242.1 | 242.1 | top, guide |  |
| 5 | Eventide Blade (278221) | 352.3 |  | -194.7 |  | 157.7 | 139.1 | 158.3 | 145.8 | 128.8 | 145.9 | 146.2 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 153.2 |  | 4.4 |  | 157.6 | 150.6 | 157.8 | 152.7 | 144.1 | 149.5 | 149.6 | top |  |
| 7 | Hanzo Sword (8190) | 0.0 | 2.1 | 122.6 |  | 124.7 | 124.7 | 124.7 | 124.7 | 124.7 | 124.7 | 124.7 | top |  |
| 8 | Felstone Reaver of the Channeler (15239, suffix 990622) | 183.9 |  | -74.3 |  | 109.6 | 101.2 | 109.8 | 103.8 | 93.6 | 100.2 | 100.3 | top |  |
| 9 | Eluvi'tor (284042) | -0.0 |  | 104.5 |  | 104.5 | 104.5 | 104.5 | 104.5 | 104.5 | 104.5 | 104.5 | top |  |
| 10 | Bone Slicing Hatchet (18737) | 55.8 |  | 47.8 |  | 103.5 | 97.0 | 103.3 | 99.6 | 93.9 | 84.6 | 84.8 | top |  |
| 11 | Masterwork Stormhammer (12794) | 0.0 | 29.4 | 72.4 |  | 101.9 | 101.9 | 101.9 | 101.9 | 101.9 | 101.9 | 101.9 | top |  |
| 12 | The Jaw Breaker (22322) | 37.0 |  | 61.7 |  | 98.8 | 94.7 | 99.0 | 95.5 | 94.7 | 99.6 | 99.9 | top |  |
| 13 | Grave Scepter (15863) | 141.1 |  | -50.6 |  | 90.5 | 83.9 | 90.8 | 88.3 | 83.0 | 89.4 | 89.3 | top, guide |  |
| 14 | Quel'Serrar (18348) | 34.4 | 45.3 | 4.5 |  | 84.3 | 82.9 | 84.3 | 79.8 | 74.3 | 73.4 | 73.7 | top |  |
| 15 | Holy War Sword of the Channeler (15221, suffix 990630) | 202.3 |  | -121.7 |  | 80.5 | 71.3 | 80.7 | 74.1 | 62.8 | 70.0 | 70.1 | top |  |
| 16 | Soul Breaker (13408) | 0.0 | 29.2 | 49.1 |  | 78.3 | 78.3 | 78.3 | 78.3 | 78.3 | 78.3 | 78.3 | top |  |
| 17 | Mind Carver (18396) | 219.9 |  | -143.5 |  | 76.5 | 66.2 | 76.7 | 73.0 | 64.5 | 74.4 | 74.3 | top |  |
| 18 | Widow Blade of the Channeler (15217, suffix 990614) | 171.6 |  | -101.8 |  | 69.8 | 62.0 | 70.0 | 64.2 | 54.5 | 60.6 | 60.7 | top |  |
| 19 | Silent Fang (13953) | 0.0 |  | 68.6 |  | 68.6 | 68.6 | 68.6 | 68.6 | 68.6 | 68.6 | 68.6 | top, unvalued: unmodelled chance on hit |  |
| 20 | Demon's Claw of the Channeler (15240, suffix 990630) | 202.3 |  | -141.5 |  | 60.7 | 51.5 | 61.0 | 54.3 | 43.1 | 50.2 | 50.4 | top |  |
| 22 | Swiftstrike Cudgel (11964) | 25.9 |  | 11.7 |  | 37.6 | 55.8 | 37.9 | 35.8 | 32.0 | 29.3 | 29.1 | top |  |
| 24 | Iceblade Hacker (13952) | 0.0 | 222.9 | -178.5 |  | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | top, guide |  |
| 36 | Greenhammer (279261) | 75.3 |  | -92.1 |  | -16.8 | 3.6 | -16.4 | -24.2 | -35.4 | -41.0 | -40.8 | guide |  |
| 40 | Hammer of the Fallen Thane (227935) | 223.9 |  | -229.2 |  | -5.3 | -15.6 | -4.9 | -10.6 | -20.9 | -11.9 | -12.0 | guide: unmodelled chance on hit |  |
| 41 | Mastersmith's Hammer (18048) | 252.0 |  | -272.7 |  | -20.6 | -6.0 | -19.9 | -29.4 | -45.6 | -36.1 | -36.2 | guide |  |
| 44 | Fist of Stone (17733) | 34.4 |  | -47.0 |  | -12.7 | -14.0 | -12.6 | -17.1 | -22.6 | -23.5 | -23.2 | unvalued: unmodelled chance on hit |  |
| 45 | Ironwood Blade (279259) | 61.3 |  | -97.7 |  | -36.4 | -12.7 | -35.9 | -42.5 | -52.2 | -51.4 | -51.3 | guide |  |
| 54 | Elderwild Construction Hammer (281586) | 233.5 |  | -267.3 |  | -33.9 | -44.6 | -33.5 | -40.4 | -52.3 | -43.5 | -43.5 | guide |  |
| 58 | Fist of Stone (17943) | 8.2 |  | -48.2 |  | -40.0 | -40.5 | -40.0 | -41.2 | -43.1 | -42.8 | -42.8 | unvalued: unmodelled chance on hit |  |
| 67 | Fist of the Damned (10804) | 7.2 |  | -68.6 |  | -61.5 | -62.9 | -61.5 | -60.6 | -62.0 | -66.8 | -67.3 | unvalued: unmodelled chance on hit |  |
| 69 | Arbiter's Blade (11784) | 217.8 |  | -290.4 |  | -72.6 | -64.3 | -72.0 | -79.7 | -93.0 | -84.7 | -84.8 | guide |  |
| 79 | Jang'thraze the Protector (9380) | 0.0 |  | -87.9 |  | -87.9 | -87.9 | -87.9 | -87.9 | -87.9 | -87.9 | -87.9 | unvalued: unmodelled use, chance on hit |  |
| 80 | Jang'thraze the Protector (11086) | 0.0 |  | -87.9 |  | -87.9 | -87.9 | -87.9 | -87.9 | -87.9 | -87.9 | -87.9 | unvalued: unmodelled use, chance on hit |  |
| 122 | Blade of Senseless Slaughter (284101) | 42.8 |  | -213.3 |  | -170.5 | -173.4 | -170.6 | -172.9 | -177.0 | -179.0 | -178.9 | unvalued: set not in the sim |  |
| 125 | Serenity (12781) | 0.0 |  | -173.1 |  | -173.1 | -173.1 | -173.1 | -173.1 | -173.1 | -173.1 | -173.1 | unvalued: unmodelled chance on hit |  |
| 128 | Mass of McGowan (13006) | 44.7 |  | -224.5 |  | -179.8 | -181.5 | -179.8 | -183.7 | -189.2 | -189.0 | -188.7 | guide |  |
| 154 | Demonfork (12621) | 0.0 |  | -244.6 |  | -244.6 | -244.6 | -244.6 | -244.6 | -244.6 | -244.6 | -244.6 | unvalued: unmodelled chance on hit |  |

## offhand (48 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 780.8 |  |  |  | 780.8 | 729.9 | 780.8 | 679.6 | 510.1 | 575.7 | 580.0 | top, top shield, guide |  |
| 2 | Crystalline Rampart (278658) | 778.5 |  |  |  | 778.5 | 743.1 | 778.7 | 680.2 | 510.0 | 572.7 | 576.5 | top, top shield, current | yes |
| 3 | Barrow Bastion (278992) | 768.9 |  |  |  | 768.9 | 717.9 | 769.3 | 670.1 | 493.7 | 531.1 | 533.0 | top, top shield |  |
| 4 | The Immovable Object (19321) | 739.6 |  |  |  | 739.6 | 691.4 | 739.3 | 642.1 | 470.5 | 549.6 | 554.1 | top, top shield, guide |  |
| 5 | Bulwark of Lost Seasons (278216) | 715.5 |  |  |  | 715.5 | 663.1 | 715.3 | 629.6 | 461.8 | 493.7 | 494.1 | top, top shield |  |
| 6 | Skullflame Shield (1168) | 626.0 | 78.4 |  |  | 704.4 | 659.1 | 704.2 | 624.2 | 475.1 | 529.0 | 533.0 | top, top shield, guide |  |
| 7 | Intricately Runed Shield (18696) | 690.1 |  |  |  | 690.1 | 645.0 | 689.9 | 601.3 | 443.6 | 519.0 | 523.0 | top, top shield, guide |  |
| 8 | Barrier Shield (18499) | 683.4 |  |  |  | 683.4 | 618.7 | 682.9 | 578.8 | 443.3 | 487.3 | 487.5 | top, top shield, guide |  |
| 9 | Bloodfur Bulwark (280063) | 674.9 |  |  |  | 674.9 | 611.8 | 674.4 | 570.8 | 439.5 | 473.8 | 473.9 | top, top shield, guide |  |
| 10 | Draconian Aegis of the Legion (22336) | 668.1 |  |  |  | 668.1 | 626.0 | 667.9 | 584.4 | 438.4 | 495.1 | 498.3 | top, top shield, guide |  |
| 11 | Draconian Deflector (12602) | 658.5 |  |  |  | 658.5 | 607.7 | 658.4 | 582.4 | 429.2 | 457.9 | 459.2 | top, top shield, guide |  |
| 12 | Avalanchion's Stony Hide (18673) | 648.4 |  |  |  | 648.4 | 606.8 | 648.2 | 562.2 | 412.4 | 474.5 | 478.3 | top |  |
| 13 | Petrified Bark Shield (18352) | 639.7 |  |  |  | 639.7 | 597.4 | 639.4 | 555.4 | 404.2 | 479.4 | 482.9 | top, top shield |  |
| 14 | Masterwork Shield of Blocking (10271, suffix 1678) | 635.5 |  |  |  | 635.5 | 556.3 | 634.8 | 523.4 | 427.9 | 418.4 | 414.0 | top |  |
| 14 | Masterwork Shield of Magic (10271, suffix 990400) | 604.1 |  |  |  | 604.1 | 565.6 | 604.0 | 529.5 | 397.6 | 451.7 | 454.5 | top |  |
| 15 | Hyperion Shield of Blocking (10367, suffix 1677) | 635.5 |  |  |  | 635.5 | 556.3 | 634.8 | 523.4 | 427.9 | 418.4 | 414.0 | top |  |
| 15 | Hyperion Shield of Magic (10367, suffix 990400) | 604.1 |  |  |  | 604.1 | 565.6 | 604.0 | 529.5 | 397.6 | 451.7 | 454.5 | top |  |
| 15 | Hyperion Shield of the Defender (10367, suffix 990423) | 616.2 |  |  |  | 616.2 | 575.3 | 616.1 | 539.1 | 400.1 | 441.7 | 443.9 | top |  |
| 16 | Exalted Shield of Blocking (14982, suffix 1678) | 635.5 |  |  |  | 635.5 | 556.3 | 634.8 | 523.4 | 427.9 | 418.4 | 414.0 | top |  |
| 16 | Exalted Shield of Magic (14982, suffix 990400) | 604.1 |  |  |  | 604.1 | 565.6 | 604.0 | 529.5 | 397.6 | 451.7 | 454.5 | top |  |
| 16 | Exalted Shield of the Defender (14982, suffix 990423) | 616.2 |  |  |  | 616.2 | 575.3 | 616.1 | 539.1 | 400.1 | 441.7 | 443.9 | top |  |
| 17 | Darrowshire Strongguard (14002) | 634.1 |  |  |  | 634.1 | 591.5 | 634.0 | 553.1 | 405.4 | 447.7 | 449.4 | top, guide |  |
| 18 | Raptorscale Bulwark (280014) | 629.2 |  |  |  | 629.2 | 588.7 | 628.9 | 543.6 | 400.6 | 452.0 | 454.6 | top |  |
| 19 | Plague Defiled Buckler (276456) | 629.0 |  |  |  | 629.0 | 589.8 | 628.8 | 548.8 | 409.3 | 462.8 | 465.7 | top |  |
| 20 | Sacred Protector (16998) | 628.9 |  |  |  | 628.9 | 589.0 | 628.8 | 544.2 | 398.9 | 451.2 | 454.6 | top, guide |  |
| 21 | Mercurial Guard of Blocking (10158, suffix 1678) | 626.2 |  |  |  | 626.2 | 547.7 | 625.5 | 515.4 | 422.0 | 411.3 | 406.9 | top |  |
| 22 | Dreadguard's Protector (18756) | 621.1 |  |  |  | 621.1 | 581.7 | 620.9 | 540.8 | 399.3 | 454.3 | 457.4 | top |  |
| 23 | Rattlecage Buckler (14528) | 619.3 |  |  |  | 619.3 | 579.7 | 619.2 | 537.6 | 395.8 | 449.4 | 452.6 | top |  |
| 24 | Triumphant Shield of Magic (15687, suffix 990400) | 604.1 |  |  |  | 604.1 | 565.6 | 604.0 | 529.5 | 397.6 | 451.7 | 454.5 | top |  |
| 25 | Argent Defender (13243) | 615.7 |  |  |  | 615.7 | 576.3 | 615.4 | 532.6 | 389.0 | 441.7 | 445.0 | guide |  |
| 31 | Observer's Shield (18485) | 607.3 |  |  |  | 607.3 | 594.7 | 607.8 | 525.7 | 383.7 | 436.3 | 439.3 | top, guide |  |
| 35 | Garrett Family Crest (13083) | 597.0 |  |  |  | 597.0 | 556.8 | 596.7 | 517.7 | 378.5 | 428.6 | 431.7 | guide |  |
| 48 | Blackskull Shield (1169) | 565.5 |  |  |  | 565.5 | 514.0 | 565.3 | 494.9 | 373.7 | 404.3 | 413.0 | guide |  |
| 92 | Therazane's Touch (19315) | 88.6 |  |  |  | 88.6 | 84.5 | 88.7 | 87.2 | 83.7 | 87.8 | 87.7 | top held |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 87.1 |  |  |  | 87.1 | 83.3 | 87.4 | 82.9 | 76.9 | 78.9 | 79.1 | top held, unvalued: unmodelled use |  |
| 94 | Tome of the Lost (22253) | 80.5 |  |  |  | 80.5 | 76.9 | 80.7 | 76.4 | 70.4 | 72.2 | 72.4 | top held |  |
| 95 | Despair's End (278405) | 78.3 |  |  |  | 78.3 | 75.0 | 78.5 | 72.0 | 64.1 | 64.4 | 64.8 | top held |  |
| 96 | Tome of the Darkspear Prophecy (272087) | 78.1 |  |  |  | 78.1 | 74.8 | 78.2 | 70.8 | 61.5 | 61.2 | 61.6 | top held |  |
| 97 | Brightly Glowing Stone (18523) | 74.3 |  |  |  | 74.3 | 71.1 | 74.4 | 68.1 | 59.9 | 60.2 | 60.6 | top held |  |
| 98 | Faintly Glowing Orb (279912) | 74.2 |  |  |  | 74.2 | 71.0 | 74.3 | 68.4 | 60.6 | 61.1 | 61.4 | top held |  |
| 99 | Lei of the Lifegiver (19312) | 70.7 |  |  |  | 70.7 | 67.6 | 70.7 | 65.6 | 58.7 | 59.5 | 59.7 | top held |  |
| 100 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 68.4 |  |  |  | 68.4 | 62.0 | 68.2 | 62.3 | 54.1 | 45.6 | 46.0 | top held |  |
| 102 | Eternal Rod of the Monkey (15989, suffix 614) | 68.4 |  |  |  | 68.4 | 62.0 | 68.2 | 62.3 | 54.1 | 45.6 | 46.0 | top held |  |
| 103 | Spirit of Aquementas (11904) | 64.1 |  |  |  | 64.1 | 61.2 | 64.2 | 63.1 | 60.6 | 63.6 | 63.5 | top held |  |
| 104 | Obsidian Bauble (18316) | 63.4 |  |  |  | 63.4 | 59.3 | 63.7 | 61.1 | 59.1 | 63.5 | 63.7 | top held |  |
| 133 | Furbolg Medicine Pouch (16768) | 31.3 |  |  |  | 31.3 | 30.0 | 31.3 | 27.2 | 22.2 | 21.4 | 21.7 | unvalued: unmodelled use |  |
| 137 | Book of the Dead (13353) | 26.1 |  |  |  | 26.1 | 25.1 | 26.3 | 22.8 | 19.2 | 18.5 | 18.7 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -45.9 |  |  |  | -45.9 | -39.2 | -45.7 | -43.8 | -40.0 | -29.7 | -29.8 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 85.4 |  |  |  | 85.4 | 78.6 | 85.4 | 76.8 | 57.3 | 85.5 | 86.5 | top, current | yes |
| 2 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 9 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Libram of the Wild Sky (278278) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

