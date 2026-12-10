# Shortlist: paladin_protection_max_survival

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `3ae69884b9e61bbb5451`, in 10m37s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.0% (below 8% hit), Defense 321.0 (below 440 Defense), miss+dodge+parry+block 42.0% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 356.0 (below 440 Defense), miss+dodge+parry+block 43.5% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 61.3111, Hit 39.9118, Parry 34.4807, Crit 31.0896, Dodge 27.4570, Block 19.3043
- below 8% hit: Hit 38.8151, Parry 33.6215, Crit 31.1530, Expertise 30.8543, Dodge 29.0834, Block 20.3916
- above 8% hit: Crit 31.0316, Expertise 28.1776, Parry 26.5890, Dodge 22.7168, Hit 8.5024, Block 8.2684
- below 440 Defense: Parry 41.5627, Dodge 37.5400, Expertise 34.3764, Crit 28.0451, Hit 26.3622, Block 16.6255
- above 440 Defense: Expertise 47.8151, Crit 29.3159, Hit 28.8131, Parry 23.2509, Dodge 22.2857, Block 15.9493
- below uncrushable: Expertise 41.4192, Hit 33.0615, Crit 30.8821, Parry 17.0740, Dodge 15.3251, BlockValue 3.4682
- above uncrushable: Expertise 46.3542, Hit 33.0098, Crit 31.7504, Parry 17.5347, Dodge 14.9423, BlockValue 3.4676

## head (46 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 393.7 |  |  | 27.8 | 421.5 | 423.0 | 390.1 | 346.7 | 271.9 | 311.7 | 310.9 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Helm of the Unbreakable (278315) | 416.1 |  |  |  | 416.1 | 368.5 | 359.5 | 306.1 | 253.6 | 311.7 | 318.8 | top |  |
| 3 | Vanguard Greathelm (279490) | 396.0 |  |  |  | 396.0 | 393.4 | 389.6 | 321.8 | 244.2 | 321.4 | 321.4 | top | yes |
| 4 | Judgement Crown (16955) | 368.3 |  |  |  | 368.3 | 363.2 | 365.5 | 300.9 | 237.8 | 319.7 | 319.5 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Stalwart Helm (250599) | 359.3 |  |  |  | 359.3 | 348.8 | 296.3 | 285.7 | 253.6 | 315.5 | 314.7 | top, guide |  |
| 6 | Helm of the Empty Vessel (278432) | 345.7 |  |  |  | 345.7 | 347.7 | 342.6 | 286.5 | 218.8 | 293.6 | 294.0 | top |  |
| 7 | Soulforge Faceguard (226989) | 325.8 |  |  | 21.3 | 347.1 | 346.8 | 342.1 | 279.3 | 207.7 | 283.1 | 283.5 | top, current |  |
| 8 | Crown of the Blackmaw (278960) | 330.4 |  |  |  | 330.4 | 325.3 | 323.2 | 273.3 | 198.2 | 265.9 | 267.7 | top |  |
| 9 | Enriched Thorium Helm (250597) | 329.1 |  |  |  | 329.1 | 326.0 | 322.2 | 267.1 | 203.5 | 262.0 | 261.4 | top, guide |  |
| 10 | Justice Crown (280930) | 305.2 |  |  | 22.5 | 327.7 | 323.8 | 324.8 | 269.3 | 213.7 | 284.5 | 285.1 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Soulforge Greathelm (226976) | 301.8 |  |  | 21.3 | 323.1 | 320.1 | 321.0 | 265.5 | 214.9 | 282.2 | 283.2 | top |  |
| 12 | Lionheart Helm (12640) | 312.0 |  |  |  | 312.0 | 305.2 | 247.6 | 236.5 | 209.7 | 267.2 | 268.1 | top, guide |  |
| 13 | Helm of the Executioner (22411) | 299.8 |  |  |  | 299.8 | 294.6 | 253.5 | 223.2 | 172.9 | 245.9 | 246.3 | top, guide |  |
| 14 | Helm of Valor (16731) | 282.4 |  |  | 10.2 | 292.6 | 293.2 | 293.0 | 235.7 | 172.1 | 242.3 | 243.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Roostkeeper's Visage (278273) | 293.2 |  |  |  | 293.2 | 266.9 | 255.6 | 228.2 | 188.2 | 217.0 | 222.3 | top |  |
| 16 | Greathelm of the Colossus (278258) | 292.7 |  |  |  | 292.7 | 284.0 | 259.7 | 218.2 | 171.5 | 242.0 | 241.6 | top |  |
| 17 | Enchanted Thorium Helm (12620) | 292.2 |  |  |  | 292.2 | 291.2 | 284.1 | 229.6 | 163.0 | 220.1 | 219.7 | top, guide |  |
| 18 | Soulforge Crown (226981) | 267.2 |  |  | 21.3 | 288.4 | 286.7 | 285.9 | 232.3 | 183.2 | 247.1 | 248.0 | top |  |
| 19 | Helm of the Murkwatch (278417) | 282.1 |  |  |  | 282.1 | 279.5 | 249.9 | 225.3 | 182.9 | 242.3 | 242.8 | top |  |
| 20 | Crown of the Crescent Hunt (278302) | 267.5 |  |  |  | 267.5 | 281.9 | 262.8 | 234.3 | 171.9 | 219.3 | 220.3 | top |  |
| 21 | The Black Helm (276071) | 281.4 |  |  |  | 281.4 | 280.3 | 274.4 | 221.3 | 157.4 | 213.9 | 213.6 | top, guide |  |
| 22 | Justice Headpiece (280936) | 272.1 |  |  | 6.9 | 279.0 | 277.1 | 276.0 | 219.0 | 160.6 | 231.8 | 232.6 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Outlaw's Collar (279253) | 268.9 |  |  |  | 268.9 | 278.3 | 269.2 | 234.1 | 182.6 | 229.3 | 232.2 | top |  |
| 24 | Mask of the Dreadmother (278936) | 267.6 |  |  |  | 267.6 | 275.0 | 258.3 | 232.2 | 174.5 | 205.0 | 205.2 | top |  |
| 25 | Exalted Helmet of the Defender (14979, suffix 990598) | 274.4 |  |  |  | 274.4 | 273.0 | 267.2 | 217.7 | 158.6 | 210.0 | 209.4 | top |  |
| 26 | Lightforge Helm (16727) | 250.6 |  |  | 22.0 | 272.5 | 273.9 | 270.2 | 220.8 | 164.4 | 227.5 | 227.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Hyperion Helm of the Defender (10388, suffix 990598) | 272.6 |  |  |  | 272.6 | 271.2 | 265.4 | 216.4 | 157.7 | 208.6 | 208.0 | guide |  |
| 29 | Mask of Festering Madness (278237) | 258.3 |  |  |  | 258.3 | 268.5 | 219.4 | 219.2 | 173.0 | 213.3 | 214.5 | top |  |
| 30 | Grand Crusader's Helm (18718) | 265.4 |  |  |  | 265.4 | 260.0 | 266.1 | 212.2 | 163.5 | 226.6 | 226.7 | top, guide |  |
| 32 | Blessed Plate Helm (250593) | 230.4 |  |  | 31.8 | 262.2 | 256.4 | 262.5 | 220.1 | 183.7 | 233.0 | 232.8 | top |  |
| 39 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 253.5 |  |  |  | 253.5 | 253.2 | 244.9 | 196.1 | 135.4 | 184.8 | 184.2 | guide |  |
| 42 | Grovekeeper Headdress (280986) | 242.1 |  |  |  | 242.1 | 245.1 | 227.8 | 215.9 | 153.9 | 172.9 | 172.8 | unvalued: set not in the sim |  |
| 44 | Imperial Plate Helm (12427) | 202.6 |  |  | 38.2 | 240.7 | 237.3 | 241.3 | 194.5 | 150.7 | 205.5 | 205.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 52 | Beaststalker's Cap (16677) | 216.5 |  |  | 8.5 | 225.0 | 234.3 | 221.9 | 192.8 | 141.3 | 185.4 | 186.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Grovekeeper Cowl (280998) | 221.7 |  |  |  | 221.7 | 221.1 | 188.9 | 178.6 | 146.7 | 191.3 | 192.6 | unvalued: set not in the sim |  |
| 62 | Savage Gladiator Helm (11729) | 214.7 |  |  |  | 214.7 | 218.7 | 215.3 | 177.8 | 128.3 | 177.2 | 178.3 | unvalued: set not in the sim |  |
| 75 | Shadowcraft Cap (16707) | 183.1 |  |  | 8.5 | 191.6 | 199.8 | 191.1 | 170.2 | 128.9 | 161.1 | 162.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Grovekeeper Antlers (280992) | 191.1 |  |  |  | 191.1 | 198.1 | 187.7 | 167.5 | 127.2 | 163.0 | 164.5 | unvalued: set not in the sim |  |
| 81 | Coif of Elements (16667) | 172.2 |  |  | 23.0 | 195.2 | 195.2 | 192.3 | 163.4 | 130.7 | 171.0 | 171.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Defias Enforcer's Mask (287019) | 179.9 |  |  |  | 179.9 | 149.0 | 148.6 | 129.7 | 116.9 | 141.1 | 146.9 | unvalued: set not in the sim |  |
| 131 | Dreadmist Mask (16698) | 117.8 |  |  | 22.0 | 139.7 | 141.5 | 137.7 | 123.2 | 102.2 | 126.6 | 127.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Wildheart Cowl (16720) | 97.9 |  |  | 27.1 | 125.0 | 126.3 | 122.6 | 107.6 | 87.9 | 111.3 | 111.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Magister's Crown (16686) | 91.5 |  |  | 22.0 | 113.4 | 116.3 | 109.6 | 101.1 | 84.5 | 103.4 | 103.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Devout Crown (16693) | 89.1 |  |  | 22.0 | 111.0 | 113.6 | 108.4 | 96.7 | 78.1 | 99.0 | 99.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Twilight Cultist Cowl (20408) | 16.2 |  |  |  | 16.2 | 15.8 | 16.0 | 11.5 | 7.8 | 12.7 | 12.6 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 618 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 159.7 |  |  |  | 159.7 | 130.3 | 123.1 | 118.8 | 111.6 | 115.9 | 121.0 | top | yes |
| 2 | Onyxia Tooth Pendant (18404) | 137.7 |  |  |  | 137.7 | 134.4 | 102.3 | 113.2 | 96.6 | 114.6 | 116.6 | top |  |
| 3 | Oath of Elune (278538) | 131.1 |  |  |  | 131.1 | 134.1 | 123.1 | 125.1 | 86.5 | 92.9 | 92.8 | top |  |
| 4 | Skywarden Pendant (278298) | 119.3 |  |  |  | 119.3 | 124.2 | 87.5 | 100.9 | 84.8 | 99.4 | 100.1 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 113.3 |  |  |  | 113.3 | 121.3 | 112.3 | 109.1 | 86.3 | 97.8 | 98.5 | top, current |  |
| 6 | Gorget of Remorse (278475) | 118.9 |  |  |  | 118.9 | 102.6 | 88.1 | 89.0 | 84.4 | 98.4 | 101.5 | top |  |
| 7 | Horn of Ve'han (275736) | 116.0 |  |  |  | 116.0 | 116.2 | 71.1 | 88.2 | 75.7 | 85.6 | 85.4 | top, guide |  |
| 8 | Eskhandar's Collar (18205) | 108.4 |  |  |  | 108.4 | 110.6 | 105.0 | 105.6 | 78.4 | 87.3 | 88.5 | top |  |
| 9 | Orb of the Darkmoon (19426) | 107.4 |  |  |  | 107.4 | 105.4 | 109.2 | 97.1 | 85.0 | 101.0 | 101.5 | top, guide |  |
| 10 | Evil Eye Pendant (18381) | 90.4 |  |  |  | 90.4 | 98.7 | 81.6 | 88.5 | 69.3 | 61.2 | 60.7 | top |  |
| 11 | Talisman of Evasion (13177) | 88.6 |  |  |  | 88.6 | 95.2 | 76.9 | 96.3 | 67.9 | 54.0 | 53.0 | top, guide |  |
| 12 | Nacreous Shell Necklace (22403) | 93.7 |  |  |  | 93.7 | 93.0 | 61.9 | 74.5 | 69.1 | 82.7 | 82.9 | top, guide |  |
| 13 | Scout's Medallion (19534) | 86.1 |  |  |  | 86.1 | 93.0 | 85.5 | 81.6 | 61.7 | 72.1 | 72.8 | top |  |
| 14 | Artifact Seeker's Pendant (277202) | 89.2 |  |  |  | 89.2 | 92.6 | 89.8 | 80.4 | 61.4 | 76.8 | 77.6 | top |  |
| 15 | Whisperchain Amulet (278453) | 88.4 |  |  |  | 88.4 | 88.1 | 89.6 | 77.5 | 68.8 | 82.1 | 83.5 | top |  |
| 16 | Emberfury Talisman (12929) | 88.4 |  |  |  | 88.4 | 84.2 | 86.6 | 76.7 | 64.4 | 78.2 | 79.9 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 86.2 |  |  |  | 86.2 | 85.6 | 56.1 | 63.5 | 53.7 | 71.2 | 71.8 | top |  |
| 18 | Riptide Pendant (278933) | 84.5 |  |  |  | 84.5 | 84.2 | 85.6 | 74.1 | 65.7 | 78.9 | 80.3 | top |  |
| 19 | Prismatic Pendant of the Defender (12048, suffix 990423) | 84.2 |  |  |  | 84.2 | 85.0 | 81.5 | 72.5 | 55.7 | 64.6 | 64.7 | top |  |
| 20 | Shockseed Amulet (278546) | 83.3 |  |  |  | 83.3 | 84.8 | 81.1 | 68.4 | 54.0 | 71.6 | 73.7 | top |  |
| 21 | Medallion of Grand Marshal Morris (13091) | 82.0 |  |  |  | 82.0 | 84.7 | 72.5 | 70.8 | 51.7 | 47.0 | 46.3 | top, guide |  |
| 22 | Vermilion Necklace of the Defender (12027, suffix 990424) | 80.6 |  |  |  | 80.6 | 81.4 | 77.8 | 69.6 | 53.8 | 61.6 | 61.7 | top |  |
| 23 | Granite Necklace of the Defender (12036, suffix 990424) | 80.6 |  |  |  | 80.6 | 81.4 | 77.8 | 69.6 | 53.8 | 61.6 | 61.7 | top |  |
| 24 | Jungle Necklace of the Defender (12046, suffix 990424) | 80.6 |  |  |  | 80.6 | 81.4 | 77.8 | 69.6 | 53.8 | 61.6 | 61.7 | top |  |
| 25 | Verek's Collar (11755) | 77.7 |  |  |  | 77.7 | 80.0 | 70.7 | 80.8 | 55.1 | 52.4 | 52.1 | top, guide |  |
| 28 | Beads of Ogre Might (22150) | 77.2 |  |  |  | 77.2 | 76.1 | 46.6 | 58.8 | 54.6 | 66.5 | 66.8 | top |  |
| 30 | Pendant of Celerity (22340) | 73.6 |  |  |  | 73.6 | 76.8 | 41.1 | 61.7 | 57.2 | 61.5 | 61.6 | top |  |
| 35 | Lady Maye's Pendant (14558) | 71.9 |  |  |  | 71.9 | 73.7 | 70.2 | 64.4 | 52.8 | 65.9 | 66.3 | top |  |
| 37 | Museum Keeper's Chain (281636) | 70.9 |  |  |  | 70.9 | 71.4 | 70.6 | 63.0 | 52.0 | 64.9 | 65.3 | top |  |
| 41 | Archlight Talisman (15856) | 66.8 |  |  |  | 66.8 | 67.2 | 66.4 | 60.2 | 51.1 | 62.1 | 62.5 | guide |  |
| 42 | Beads of Ogre Mojo (22149) | 66.6 |  |  |  | 66.6 | 67.1 | 65.8 | 60.7 | 52.3 | 62.5 | 62.8 | guide |  |
| 52 | Drakefire Amulet (16309) | 57.6 |  |  |  | 57.6 | 49.5 | 52.6 | 45.4 | 24.0 | 40.3 | 41.7 | guide |  |
| 77 | Lei of Lilies (1315) | 35.6 |  |  |  | 35.6 | 36.0 | 36.6 | 28.6 | 19.2 | 29.4 | 29.9 | unvalued: unmodelled use |  |
| 84 | Lady Alizabeth's Pendant (13002) | 28.5 |  |  |  | 28.5 | 28.8 | 29.3 | 22.9 | 15.3 | 23.5 | 23.9 | guide |  |

## shoulder (45 of 2197 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 345.7 |  |  |  | 345.7 | 346.2 | 306.3 | 276.5 | 214.5 | 272.5 | 272.0 | top | yes |
| 2 | Defiler's Plate Spaulders (20212) | 295.4 |  |  | 13.3 | 308.7 | 312.2 | 307.5 | 256.0 | 191.8 | 257.3 | 257.9 | top, current |  |
| 3 | Justice Pauldrons (280942) | 281.8 |  |  | 27.8 | 309.6 | 308.9 | 302.6 | 249.9 | 188.6 | 249.9 | 250.0 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Justice Spaulders (280929) | 282.7 |  |  | 22.5 | 305.3 | 300.4 | 271.6 | 240.9 | 196.7 | 260.6 | 260.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Drake Root Pauldrons (278394) | 298.4 |  |  |  | 298.4 | 300.2 | 290.6 | 254.6 | 181.8 | 237.3 | 237.9 | top |  |
| 6 | Darkspear Mantle (272107) | 296.0 |  |  |  | 296.0 | 292.2 | 297.2 | 233.7 | 178.3 | 249.9 | 251.3 | top |  |
| 7 | Soulforge Pauldrons (226987) | 271.7 |  |  | 21.3 | 292.9 | 293.3 | 275.4 | 236.3 | 180.5 | 219.2 | 218.3 | top, guide |  |
| 8 | Soulforge Spaulders (226969) | 270.7 |  |  | 21.3 | 292.0 | 258.7 | 257.0 | 219.0 | 190.1 | 237.4 | 242.2 | top, guide |  |
| 9 | Darkspear Spaulders (272108) | 286.0 |  |  |  | 286.0 | 282.8 | 287.2 | 222.6 | 165.1 | 238.5 | 240.0 | top |  |
| 10 | Stockade Pauldrons (14552) | 286.9 |  |  |  | 286.9 | 285.8 | 277.7 | 230.2 | 169.6 | 217.5 | 216.8 | top, guide |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 278.7 |  |  |  | 278.7 | 283.4 | 275.3 | 230.0 | 169.8 | 230.5 | 230.7 | top |  |
| 12 | Pauldrons of Zin-Azshari (278526) | 274.6 |  |  |  | 274.6 | 270.2 | 273.0 | 222.4 | 174.3 | 237.1 | 237.0 | top |  |
| 13 | Justice Pauldrons (273918) | 264.2 |  |  |  | 264.2 | 263.3 | 257.4 | 208.8 | 151.9 | 207.9 | 208.0 | top |  |
| 14 | Lightforge Spaulders (16729) | 240.6 |  |  | 22.0 | 262.6 | 262.1 | 232.3 | 206.0 | 161.5 | 218.5 | 218.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Spaulders of Valor (16733) | 249.7 |  |  | 10.2 | 259.9 | 261.8 | 255.3 | 211.8 | 156.1 | 206.5 | 206.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Justice Epaulets (280935) | 253.7 |  |  | 6.9 | 260.7 | 258.4 | 258.6 | 204.9 | 156.4 | 219.0 | 220.3 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Justice Spaulders (273910) | 260.3 |  |  |  | 260.3 | 255.9 | 230.0 | 201.1 | 160.1 | 219.1 | 219.3 | top |  |
| 18 | Darkspear Epaulets (272106) | 245.0 |  |  |  | 245.0 | 255.2 | 242.3 | 214.9 | 167.3 | 205.7 | 207.1 | top |  |
| 19 | Ebonsteel Spaulders (12557) | 238.8 |  |  |  | 238.8 | 239.2 | 238.1 | 188.4 | 134.2 | 193.8 | 194.3 | top, guide |  |
| 20 | Spaulders of the King's Hunt (278410) | 233.1 |  |  |  | 233.1 | 238.6 | 198.7 | 186.6 | 142.7 | 190.1 | 190.6 | top |  |
| 21 | Defiler's Chain Pauldrons (20158) | 213.7 |  |  | 13.3 | 227.0 | 236.7 | 222.9 | 195.2 | 144.5 | 187.7 | 188.4 | top |  |
| 22 | Patient Terror Pauldrons (278425) | 236.4 |  |  |  | 236.4 | 234.6 | 234.6 | 181.6 | 129.1 | 193.5 | 193.7 | top |  |
| 23 | Pauldrons of the Hollow God (278431) | 233.2 |  |  |  | 233.2 | 231.7 | 183.6 | 178.6 | 147.2 | 196.2 | 196.4 | top |  |
| 24 | Justice Epaulets (273914) | 233.1 |  |  |  | 233.1 | 231.0 | 231.1 | 181.8 | 137.7 | 194.9 | 196.2 | top |  |
| 25 | Spaulders of Lost Paths (278421) | 223.5 |  |  |  | 223.5 | 231.4 | 186.2 | 200.6 | 151.0 | 176.3 | 177.2 | top |  |
| 27 | Warder's Pauldrons (250578) | 227.7 |  |  |  | 227.7 | 227.3 | 218.0 | 183.5 | 135.5 | 168.1 | 167.1 | guide |  |
| 29 | Slamshot Shoulders (13166) | 226.0 |  |  |  | 226.0 | 222.9 | 211.1 | 169.6 | 122.9 | 183.3 | 183.7 | guide |  |
| 30 | Bile-etched Spaulders (18384) | 224.7 |  |  |  | 224.7 | 223.9 | 215.8 | 177.2 | 129.0 | 170.7 | 169.8 | guide |  |
| 32 | Grovekeeper Spaulders (280987) | 219.1 |  |  |  | 219.1 | 224.0 | 211.7 | 187.2 | 138.8 | 167.1 | 167.7 | unvalued: set not in the sim |  |
| 34 | Soulforge Epaulets (226979) | 196.4 |  |  | 21.3 | 217.6 | 215.9 | 215.4 | 171.3 | 128.2 | 181.7 | 181.6 | set partner |  |
| 44 | Blessed Plate Pauldrons (250586) | 174.2 |  |  | 31.8 | 206.0 | 202.0 | 206.2 | 171.6 | 141.4 | 181.4 | 181.2 | set partner |  |
| 53 | Imperial Plate Shoulders (12428) | 153.4 |  |  | 38.2 | 191.5 | 188.8 | 191.7 | 155.3 | 121.9 | 164.0 | 164.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Beaststalker's Mantle (16679) | 166.8 |  |  | 8.5 | 175.4 | 180.0 | 174.0 | 145.8 | 105.7 | 144.0 | 144.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Savage Gladiator Shoulders (277117) | 177.3 |  |  |  | 177.3 | 174.5 | 146.9 | 133.4 | 105.3 | 146.8 | 147.3 | unvalued: set not in the sim |  |
| 78 | Grovekeeper Mantle (280993) | 163.5 |  |  |  | 163.5 | 167.9 | 161.7 | 139.9 | 104.4 | 138.5 | 139.8 | unvalued: set not in the sim |  |
| 81 | Shadowcraft Spaulders (16708) | 146.8 |  |  | 8.5 | 155.3 | 164.2 | 147.2 | 140.5 | 109.6 | 129.7 | 130.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Pauldrons of Elements (16669) | 130.0 |  |  | 23.0 | 153.0 | 153.4 | 150.1 | 121.9 | 89.8 | 127.4 | 128.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Grovekeeper Shoulderpads (280999) | 148.6 |  |  |  | 148.6 | 148.5 | 144.2 | 120.3 | 89.2 | 124.7 | 126.7 | unvalued: set not in the sim |  |
| 115 | Stormshroud Shoulders (15058) | 133.7 |  |  | 3.9 | 137.7 | 139.0 | 133.7 | 126.9 | 94.1 | 110.7 | 111.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 125 | Dreadmist Mantle (16701) | 102.2 |  |  | 22.0 | 124.1 | 125.1 | 123.2 | 108.9 | 90.0 | 112.0 | 112.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Wildheart Spaulders (16718) | 88.5 |  |  | 27.1 | 115.6 | 116.8 | 113.4 | 99.8 | 82.0 | 103.0 | 103.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Defias Enforcer's Shoulderpads (276741) | 105.8 |  |  |  | 105.8 | 105.3 | 107.0 | 86.7 | 68.2 | 91.7 | 92.6 | unvalued: set not in the sim |  |
| 173 | Magister's Mantle (16689) | 65.2 |  |  | 22.0 | 87.1 | 89.1 | 84.2 | 78.1 | 66.6 | 79.9 | 80.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Mantle (16695) | 45.6 |  |  | 22.0 | 67.5 | 69.7 | 64.4 | 60.3 | 51.0 | 61.5 | 61.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Twilight Cultist Mantle (20406) | 14.9 |  |  |  | 14.9 | 14.5 | 14.8 | 10.6 | 7.1 | 11.7 | 11.6 | unvalued: set not in the sim |  |

## back (26 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 150.4 |  |  |  | 150.4 | 158.0 | 134.2 | 131.6 | 102.2 | 124.8 | 125.7 | top |  |
| 2 | Astral Veil (278539) | 149.3 |  |  |  | 149.3 | 147.6 | 114.6 | 122.0 | 110.2 | 133.2 | 133.4 | top | yes |
| 3 | Cloak of the Unerring (278412) | 139.7 |  |  |  | 139.7 | 140.8 | 108.7 | 114.7 | 97.7 | 119.8 | 120.4 | top |  |
| 4 | Eskhandar's Pelt (18204) | 137.3 |  |  |  | 137.3 | 136.5 | 107.2 | 106.4 | 93.0 | 118.0 | 119.5 | top |  |
| 5 | Shifting Cloak (18511) | 125.5 |  |  |  | 125.5 | 134.5 | 119.6 | 129.2 | 91.7 | 96.8 | 97.0 | top, current |  |
| 6 | Stalwart Cloak (272415) | 120.7 |  |  |  | 120.7 | 119.2 | 90.5 | 88.4 | 70.5 | 98.3 | 99.0 | top, guide |  |
| 7 | Regent's Veil (278550) | 116.5 |  |  |  | 116.5 | 117.5 | 114.4 | 96.0 | 69.0 | 89.4 | 89.9 | top |  |
| 8 | Drape of the Black Thorn (278215) | 115.3 |  |  |  | 115.3 | 115.5 | 117.0 | 95.9 | 77.2 | 101.3 | 103.0 | top |  |
| 9 | Shroud of Bygone Thrones (278514) | 109.0 |  |  |  | 109.0 | 114.7 | 107.2 | 98.8 | 75.9 | 93.6 | 94.3 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 109.6 |  |  |  | 109.6 | 112.5 | 110.1 | 94.2 | 69.9 | 92.0 | 92.9 | top |  |
| 11 | Sapphiron Drape (17078) | 111.3 |  |  |  | 111.3 | 111.2 | 110.8 | 98.4 | 85.6 | 103.2 | 103.9 | top |  |
| 12 | Redoubt Cloak (18495) | 105.0 |  |  |  | 105.0 | 107.0 | 99.2 | 86.6 | 61.0 | 71.6 | 71.5 | top, guide |  |
| 13 | Shadow Prowler's Cloak (22269) | 97.5 |  |  |  | 97.5 | 104.5 | 96.5 | 90.5 | 68.1 | 81.0 | 81.6 | top |  |
| 14 | Fel Cape (279269) | 101.0 |  |  |  | 101.0 | 101.3 | 102.4 | 82.9 | 66.1 | 87.9 | 89.5 | top, guide |  |
| 15 | Arcanoweave Cloak (272411) | 102.2 |  |  |  | 102.2 | 100.3 | 69.9 | 83.8 | 81.7 | 93.2 | 93.0 | top, guide |  |
| 16 | Phantom Commander Cloak (278259) | 92.0 |  |  |  | 92.0 | 101.2 | 89.6 | 92.0 | 73.7 | 78.0 | 78.3 | top |  |
| 17 | Predator's Shroud (287044) | 96.9 |  |  |  | 96.9 | 100.9 | 97.3 | 85.4 | 63.3 | 81.3 | 82.0 | top |  |
| 18 | The Emperor's New Cape (11930) | 95.0 |  |  |  | 95.0 | 98.8 | 95.6 | 81.9 | 58.6 | 78.4 | 79.2 | top |  |
| 19 | Regal Direhorn Drape (280045) | 97.2 |  |  |  | 97.2 | 95.8 | 98.7 | 84.8 | 70.8 | 88.5 | 88.9 | top, guide |  |
| 20 | Chromatic Cloak (18509) | 96.7 |  |  |  | 96.7 | 90.0 | 92.6 | 78.9 | 58.3 | 78.6 | 80.7 | top |  |
| 21 | Frostwolf Advisor's Cloak (19085) | 93.6 |  |  |  | 93.6 | 92.3 | 95.1 | 81.1 | 67.1 | 84.7 | 85.1 | top |  |
| 22 | Howler's Furs (272414) | 94.6 |  |  |  | 94.6 | 93.2 | 64.1 | 72.1 | 64.3 | 80.8 | 81.1 | top |  |
| 28 | Bloodmoon Cloak (12967) | 89.3 |  |  |  | 89.3 | 90.3 | 87.8 | 72.1 | 49.6 | 66.9 | 67.4 | guide |  |
| 29 | Cloak of the Tidemistress (276737) | 90.1 |  |  |  | 90.1 | 89.3 | 75.5 | 67.3 | 50.8 | 73.3 | 73.9 | guide |  |
| 32 | Hide of the Wild (18510) | 85.4 |  |  |  | 85.4 | 85.3 | 84.9 | 75.0 | 62.8 | 78.0 | 78.3 | top |  |
| 62 | Horseman's Unyielding Shroud (284100) | 71.5 |  |  |  | 71.5 | 71.4 | 72.9 | 59.1 | 44.3 | 61.5 | 62.0 | unvalued: set not in the sim |  |

## chest (46 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Chestguards (226992) | 426.9 |  |  | 21.3 | 448.1 | 410.5 | 401.6 | 340.6 | 279.9 | 352.6 | 358.4 | top, current |  |
| 2 | Convergence Plate (278500) | 446.7 |  |  |  | 446.7 | 445.7 | 443.6 | 367.1 | 282.9 | 380.5 | 380.7 | top | yes |
| 3 | Justice Breastplate (280928) | 422.2 |  |  | 22.5 | 444.7 | 394.5 | 392.4 | 333.9 | 288.1 | 361.6 | 369.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Justice Chestguard (280941) | 413.9 |  |  | 27.8 | 441.7 | 442.7 | 409.8 | 357.0 | 274.4 | 323.9 | 323.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Ironoak Breastplate (278207) | 428.0 |  |  |  | 428.0 | 425.0 | 417.8 | 329.9 | 230.6 | 322.8 | 322.6 | top |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 404.6 |  |  |  | 404.6 | 402.2 | 393.7 | 328.0 | 233.9 | 315.6 | 316.3 | top, guide |  |
| 7 | Soulforge Breastplate (226973) | 347.3 |  |  | 21.3 | 368.5 | 364.3 | 366.2 | 301.0 | 242.5 | 320.6 | 321.3 | top |  |
| 8 | Dynastic Breastplate (279486) | 365.6 |  |  |  | 365.6 | 360.5 | 366.3 | 286.7 | 218.4 | 308.3 | 310.0 | top |  |
| 9 | Ornate Adamantium Breastplate (15413) | 352.5 |  |  |  | 352.5 | 349.9 | 342.6 | 271.6 | 190.6 | 263.8 | 263.2 | top, guide |  |
| 10 | Enriched Thorium Breastplate (250595) | 350.2 |  |  |  | 350.2 | 347.8 | 342.1 | 277.4 | 202.7 | 270.9 | 270.3 | top, guide |  |
| 11 | Deathbone Chestplate (14624) | 319.1 |  |  | 19.1 | 338.2 | 340.4 | 318.8 | 269.5 | 194.2 | 240.2 | 238.3 | top, guide |  |
| 12 | Justice Tunic (280934) | 332.4 |  |  | 6.9 | 339.3 | 336.8 | 335.5 | 266.8 | 202.3 | 284.7 | 286.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 13 | Kromcrush's Chestplate (18503) | 333.4 |  |  |  | 333.4 | 330.3 | 323.0 | 258.6 | 184.8 | 250.5 | 249.6 | top |  |
| 14 | Warplate of Burden (278452) | 329.3 |  |  |  | 329.3 | 331.6 | 325.3 | 274.2 | 216.7 | 279.1 | 279.3 | top |  |
| 15 | Enchanted Thorium Breastplate (12618) | 329.4 |  |  |  | 329.4 | 327.7 | 321.1 | 256.5 | 181.1 | 249.4 | 248.8 | top, guide |  |
| 16 | Cuirass of the Broken Oath (278275) | 313.0 |  |  |  | 313.0 | 324.8 | 308.6 | 267.2 | 201.7 | 260.8 | 262.6 | top |  |
| 17 | Breastplate of Valor (16730) | 308.7 |  |  | 10.2 | 319.0 | 319.1 | 318.5 | 254.6 | 185.4 | 262.7 | 263.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Soulforge Embrace (226984) | 297.0 |  |  | 21.3 | 318.2 | 315.6 | 316.3 | 250.6 | 185.9 | 265.5 | 265.7 | top |  |
| 19 | Hyperion Armor of the Defender (10384, suffix 990600) | 312.7 |  |  |  | 312.7 | 310.4 | 305.3 | 246.1 | 178.6 | 240.7 | 240.1 | top |  |
| 20 | Exalted Harness of the Defender (14975, suffix 990600) | 312.7 |  |  |  | 312.7 | 310.4 | 305.3 | 246.1 | 178.6 | 240.7 | 240.1 | top |  |
| 21 | General's Ceremonial Plate (12970) | 309.3 |  |  |  | 309.3 | 305.1 | 310.3 | 229.9 | 154.6 | 246.1 | 247.0 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 308.5 |  |  |  | 308.5 | 307.9 | 301.3 | 254.7 | 191.0 | 255.1 | 257.2 | top |  |
| 24 | Warrior's Embrace (10845) | 302.8 |  |  |  | 302.8 | 306.7 | 286.6 | 262.0 | 177.7 | 216.3 | 214.9 | top |  |
| 26 | Lightforge Breastplate (16726) | 279.1 |  |  | 22.0 | 301.0 | 299.0 | 298.7 | 236.3 | 176.4 | 251.5 | 252.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Energized Chestplate (18312) | 295.7 |  |  |  | 295.7 | 291.7 | 294.5 | 234.3 | 176.2 | 249.6 | 249.7 | top, guide |  |
| 32 | Breastplate of Bloodthirst (12757) | 281.0 |  |  |  | 281.0 | 291.0 | 248.0 | 243.6 | 195.2 | 236.9 | 238.0 | top |  |
| 33 | Breastplate of the Drowned Moon (278931) | 290.8 |  |  |  | 290.8 | 289.3 | 289.0 | 240.1 | 190.5 | 253.5 | 254.4 | top |  |
| 41 | Savage Gladiator Chain (11726) | 274.7 |  |  |  | 274.7 | 278.3 | 274.0 | 232.1 | 184.8 | 236.1 | 238.0 | unvalued: set not in the sim |  |
| 44 | Blessed Plate Chest (250594) | 245.1 |  |  | 31.8 | 277.0 | 271.0 | 276.7 | 226.4 | 182.8 | 240.9 | 240.6 | set partner |  |
| 47 | Chain of the Dark Elder (278314) | 268.8 |  |  |  | 268.8 | 273.1 | 263.7 | 239.0 | 197.6 | 237.7 | 237.3 | top |  |
| 50 | Imperial Plate Chest (12422) | 231.9 |  |  | 38.2 | 270.0 | 265.9 | 270.3 | 215.3 | 164.8 | 228.4 | 228.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 57 | Grovekeeper Armor (280988) | 253.4 |  |  |  | 253.4 | 258.7 | 245.9 | 216.0 | 160.3 | 195.7 | 196.6 | unvalued: set not in the sim |  |
| 59 | Dawn Armor (252483) | 243.6 |  |  |  | 243.6 | 257.5 | 207.6 | 219.4 | 186.1 | 206.8 | 207.9 | top |  |
| 64 | Beaststalker's Tunic (16674) | 235.3 |  |  | 8.5 | 243.9 | 252.5 | 240.1 | 209.0 | 156.1 | 202.6 | 203.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Vest of Elements (16666) | 218.2 |  |  | 23.0 | 241.2 | 239.4 | 237.7 | 200.8 | 161.4 | 210.6 | 211.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Grovekeeper Leathers (280994) | 221.1 |  |  |  | 221.1 | 229.9 | 217.8 | 194.9 | 147.6 | 187.0 | 188.6 | unvalued: set not in the sim |  |
| 76 | Shadowcraft Tunic (16721) | 211.0 |  |  | 8.5 | 219.6 | 229.4 | 192.4 | 190.9 | 151.9 | 182.5 | 183.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Grovekeeper Vest (281000) | 228.2 |  |  |  | 228.2 | 226.6 | 189.2 | 181.6 | 151.0 | 196.2 | 197.3 | unvalued: set not in the sim |  |
| 126 | Defias Enforcer's Chest (287020) | 172.6 |  |  |  | 172.6 | 180.7 | 171.0 | 156.5 | 121.2 | 146.3 | 147.0 | unvalued: set not in the sim |  |
| 181 | Stormshroud Armor (15056) | 131.6 |  |  | 3.9 | 135.5 | 136.2 | 130.2 | 127.4 | 104.9 | 113.8 | 114.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 182 | Wildheart Vest (16706) | 106.3 |  |  | 27.1 | 133.4 | 135.1 | 131.0 | 111.5 | 87.1 | 115.4 | 115.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Dragonscale Breastplate (8367) | 134.2 |  |  |  | 134.2 | 125.0 | 128.4 | 99.7 | 61.1 | 100.3 | 101.9 | unvalued: unmodelled use |  |
| 197 | Dreadmist Robe (16700) | 101.3 |  |  | 22.0 | 123.2 | 125.9 | 119.8 | 100.4 | 72.0 | 102.4 | 103.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Magister's Robes (16688) | 95.4 |  |  | 22.0 | 117.4 | 119.7 | 113.8 | 104.2 | 87.6 | 107.0 | 107.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Devout Robe (16690) | 93.7 |  |  | 22.0 | 115.7 | 118.1 | 113.0 | 100.0 | 80.3 | 102.6 | 103.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 296 | Twilight Cultist Robe (20407) | 19.8 |  |  |  | 19.8 | 19.3 | 19.6 | 14.1 | 9.5 | 15.5 | 15.4 | unvalued: set not in the sim |  |

## wrist (41 of 1963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 282.2 |  |  |  | 282.2 | 278.6 | 250.1 | 225.1 | 181.3 | 229.7 | 229.5 | top | yes |
| 2 | Vambraces of Bound Spirit (278445) | 210.0 |  |  |  | 210.0 | 208.3 | 200.5 | 176.3 | 120.1 | 154.9 | 155.3 | top |  |
| 3 | Soulforge Wristguards (226985) | 169.8 |  |  | 21.3 | 191.1 | 190.9 | 187.6 | 155.6 | 118.0 | 155.3 | 155.3 | top, guide |  |
| 4 | Astral Bindings (278300) | 186.0 |  |  |  | 186.0 | 159.9 | 151.7 | 138.9 | 121.4 | 134.0 | 138.5 | top |  |
| 5 | Bearclaw Bracers (278322) | 181.9 |  |  |  | 181.9 | 179.6 | 182.4 | 144.7 | 113.1 | 155.5 | 156.7 | top |  |
| 6 | Berserker Bracers (19578) | 175.2 |  |  |  | 175.2 | 175.9 | 174.8 | 144.4 | 108.7 | 147.2 | 147.5 | top |  |
| 7 | Vambraces of Echoing Stone (279494) | 174.8 |  |  |  | 174.8 | 173.8 | 173.8 | 147.2 | 123.6 | 156.3 | 157.4 | top |  |
| 8 | Soulforge Bracers (226970) | 153.0 |  |  | 21.3 | 174.3 | 172.5 | 173.4 | 144.4 | 115.8 | 152.1 | 152.2 | top, current |  |
| 9 | Kindred Bands (278499) | 162.1 |  |  |  | 162.1 | 171.6 | 158.0 | 142.0 | 103.9 | 132.9 | 133.5 | top |  |
| 10 | Vigorsteel Vambraces (13951) | 168.9 |  |  |  | 168.9 | 170.4 | 159.6 | 133.0 | 95.9 | 136.6 | 137.2 | top, guide |  |
| 11 | Warder's Wristguards (250583) | 165.9 |  |  |  | 165.9 | 166.1 | 158.4 | 135.3 | 100.5 | 121.7 | 121.1 | top, guide |  |
| 12 | Bracers of Valor (16735) | 148.1 |  |  | 10.2 | 158.4 | 158.6 | 156.7 | 128.2 | 94.6 | 127.6 | 127.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Deepwell Armguards (278657) | 158.2 |  |  |  | 158.2 | 157.0 | 157.2 | 124.5 | 91.5 | 132.0 | 132.2 | top |  |
| 14 | Gargantuan Wristguards (280010) | 155.2 |  |  |  | 155.2 | 152.7 | 130.5 | 115.4 | 89.8 | 127.1 | 127.3 | top, guide |  |
| 15 | Lightforge Bracers (16722) | 131.4 |  |  | 22.0 | 153.3 | 154.7 | 152.0 | 127.9 | 98.7 | 130.3 | 130.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Scarlet Forgemaster's Bindings (284091) | 151.3 |  |  |  | 151.3 | 154.7 | 150.4 | 123.8 | 88.2 | 122.3 | 122.6 | top |  |
| 17 | Sentinel's Wristguards (250582) | 152.5 |  |  |  | 152.5 | 153.0 | 144.8 | 122.4 | 88.1 | 108.5 | 107.9 | top |  |
| 18 | Spike Crested Bracers (280061) | 152.3 |  |  |  | 152.3 | 149.7 | 124.4 | 112.8 | 89.2 | 124.9 | 125.0 | top, guide |  |
| 19 | Emberplate Armguards of the Monkey (11767, suffix 611) | 151.1 |  |  |  | 151.1 | 148.5 | 146.2 | 122.9 | 82.9 | 117.5 | 118.5 | top |  |
| 20 | Berserker Bracers (19580) | 149.7 |  |  |  | 149.7 | 150.3 | 149.2 | 123.7 | 93.5 | 126.0 | 126.2 | top |  |
| 21 | Bracers of Royal Authority (278549) | 148.9 |  |  |  | 148.9 | 145.8 | 149.2 | 117.3 | 88.1 | 125.8 | 125.9 | top |  |
| 22 | Fel Hardened Bracers (18754) | 149.1 |  |  |  | 149.1 | 147.8 | 146.6 | 117.5 | 85.2 | 117.2 | 117.2 | top |  |
| 23 | Stormroot Bindings (278213) | 147.9 |  |  |  | 147.9 | 144.8 | 148.7 | 124.8 | 102.6 | 131.5 | 132.1 | top |  |
| 24 | Sky-Shorn Bracers (278473) | 141.7 |  |  |  | 141.7 | 148.7 | 138.9 | 121.8 | 88.1 | 116.0 | 116.5 | top |  |
| 25 | Snowdrift Bindings (278321) | 146.5 |  |  |  | 146.5 | 147.0 | 145.9 | 118.6 | 90.1 | 125.0 | 126.0 | top |  |
| 27 | Soulforge Bindings (226977) | 124.3 |  |  | 21.3 | 145.5 | 144.5 | 144.2 | 117.6 | 91.3 | 124.0 | 124.0 | set partner |  |
| 28 | Battleborn Armbraces (12936) | 144.8 |  |  |  | 144.8 | 142.0 | 112.5 | 107.0 | 93.5 | 121.6 | 122.1 | top |  |
| 30 | Blessed Plate Bracers (250590) | 109.8 |  |  | 31.8 | 141.6 | 139.3 | 141.8 | 119.1 | 98.7 | 125.3 | 125.3 | top, guide |  |
| 32 | Black Steel Bindings (22205) | 140.0 |  |  |  | 140.0 | 141.2 | 139.6 | 114.6 | 84.4 | 116.1 | 116.3 | guide |  |
| 34 | Iron-Wrought Cuffs (287023) | 136.9 |  |  |  | 136.9 | 137.6 | 128.8 | 108.2 | 76.0 | 93.7 | 92.9 | guide |  |
| 36 | Imperial Plate Bracers (12425) | 98.7 |  |  | 38.2 | 136.9 | 135.2 | 137.1 | 114.3 | 93.1 | 119.8 | 119.9 | top, unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 37 | Forest Stalker's Bracers (19587) | 129.6 |  |  |  | 129.6 | 137.0 | 128.3 | 120.5 | 94.3 | 110.6 | 111.2 | top |  |
| 43 | Beaststalker's Bindings (16681) | 117.1 |  |  | 8.5 | 125.6 | 131.5 | 124.3 | 111.5 | 84.6 | 104.5 | 104.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Gordok Bracers of Power (18533) | 122.1 |  |  |  | 122.1 | 119.5 | 122.1 | 95.4 | 71.3 | 102.6 | 102.6 | guide |  |
| 59 | Bindings of Elements (16671) | 91.4 |  |  | 23.0 | 114.4 | 113.9 | 104.1 | 94.2 | 78.5 | 99.7 | 99.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Blackmist Armguards (12966) | 112.9 |  |  |  | 112.9 | 111.5 | 82.6 | 84.3 | 69.8 | 93.9 | 94.4 | guide |  |
| 75 | Shadowcraft Bracers (16710) | 93.7 |  |  | 8.5 | 102.2 | 108.6 | 101.1 | 94.5 | 73.2 | 86.1 | 86.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Dreadmist Bracers (16703) | 61.4 |  |  | 22.0 | 83.4 | 84.5 | 82.6 | 73.6 | 60.9 | 75.2 | 75.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Devout Bracers (16697) | 47.3 |  |  | 22.0 | 69.2 | 69.9 | 68.6 | 61.6 | 52.0 | 63.0 | 63.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Wildheart Bracers (16714) | 36.2 |  |  | 27.1 | 63.2 | 64.2 | 60.7 | 58.1 | 52.5 | 59.6 | 59.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Magister's Bindings (16683) | 35.0 |  |  | 22.0 | 57.0 | 58.5 | 54.2 | 48.7 | 38.2 | 49.0 | 49.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (43 of 2326 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Handguards (280938) | 278.8 |  |  | 27.8 | 306.6 | 305.3 | 300.1 | 254.1 | 199.5 | 253.5 | 253.6 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Suffocating Gauntlets (278418) | 304.6 |  |  |  | 304.6 | 305.4 | 276.6 | 243.3 | 182.6 | 205.5 | 204.4 | top |  |
| 3 | Justice Gauntlets (280925) | 278.5 |  |  | 22.5 | 301.0 | 296.8 | 268.2 | 240.4 | 197.8 | 258.9 | 259.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled | yes |
| 4 | Huntmaster's Gauntlets (278277) | 274.3 |  |  |  | 274.3 | 275.2 | 272.2 | 229.7 | 178.9 | 235.4 | 235.7 | top |  |
| 5 | Soulforge Handguards (226990) | 249.1 |  |  | 21.3 | 270.4 | 269.2 | 257.9 | 232.3 | 172.0 | 209.9 | 209.9 | top, guide |  |
| 6 | Heavy Thorium Gauntlets (279264) | 265.7 |  |  |  | 265.7 | 265.0 | 253.8 | 213.6 | 157.3 | 195.6 | 194.4 | top, current |  |
| 7 | Great-Horn Gauntlets (278537) | 262.1 |  |  |  | 262.1 | 257.6 | 231.7 | 199.0 | 153.6 | 217.5 | 217.9 | top |  |
| 8 | Justice Handguards (273917) | 260.2 |  |  |  | 260.2 | 259.1 | 253.7 | 211.1 | 159.7 | 209.6 | 209.7 | top |  |
| 9 | Justice Gauntlets (273909) | 254.1 |  |  |  | 254.1 | 250.1 | 224.3 | 198.9 | 160.0 | 215.7 | 216.2 | top |  |
| 10 | Raider Gauntlets (272095) | 246.1 |  |  |  | 246.1 | 246.8 | 245.3 | 202.5 | 152.5 | 206.7 | 207.0 | top |  |
| 11 | Warder's Gloves (250553) | 246.7 |  |  |  | 246.7 | 246.5 | 236.4 | 200.5 | 149.2 | 183.0 | 182.1 | top, guide |  |
| 12 | Chillhowl's Dominion (279493) | 246.0 |  |  |  | 246.0 | 243.1 | 239.8 | 193.9 | 142.9 | 191.8 | 191.1 | top |  |
| 13 | Venomclasp Gauntlets (278938) | 244.8 |  |  |  | 244.8 | 241.5 | 245.5 | 193.8 | 149.7 | 207.6 | 208.8 | top |  |
| 14 | Stronghold Gauntlets (12639) | 243.2 |  |  |  | 243.2 | 240.2 | 235.7 | 201.8 | 141.4 | 189.4 | 191.1 | top, guide |  |
| 15 | Thunderwake Handguards (278510) | 234.5 |  |  |  | 234.5 | 232.2 | 202.5 | 187.3 | 154.7 | 202.2 | 202.6 | top |  |
| 16 | Grovekeeper Gauntlets (280991) | 232.2 |  |  |  | 232.2 | 202.6 | 192.4 | 176.5 | 153.1 | 169.0 | 174.2 | top, unvalued: set not in the sim |  |
| 17 | Deathbone Gauntlets (14622) | 210.6 |  |  | 19.1 | 229.6 | 231.6 | 217.9 | 184.5 | 134.1 | 167.8 | 166.9 | top, guide |  |
| 18 | Soulforge Gauntlets (226975) | 209.2 |  |  | 21.3 | 230.5 | 228.2 | 229.0 | 190.4 | 157.1 | 202.6 | 203.4 | top, guide |  |
| 19 | Sentinel's Gloves (250552) | 225.0 |  |  |  | 225.0 | 225.4 | 214.4 | 179.8 | 129.1 | 161.5 | 160.6 | top, guide |  |
| 20 | Stonegrip Gauntlets (13072) | 220.1 |  |  |  | 220.1 | 220.0 | 210.3 | 174.7 | 125.3 | 159.2 | 158.3 | top, guide |  |
| 21 | Boneclenched Gauntlets (14525) | 219.2 |  |  |  | 219.2 | 218.0 | 212.6 | 173.9 | 126.5 | 166.7 | 166.1 | top |  |
| 22 | Force Imbued Gauntlets (18383) | 211.3 | 7.9 |  |  | 219.2 | 218.3 | 212.2 | 170.0 | 119.8 | 162.4 | 161.9 | top, guide |  |
| 23 | Gauntlets of Lunar Resolve (278310) | 214.1 |  |  |  | 214.1 | 211.9 | 212.9 | 167.7 | 123.3 | 178.3 | 178.5 | top |  |
| 24 | Justice Gloves (280931) | 206.6 |  |  | 6.9 | 213.5 | 213.2 | 209.9 | 167.8 | 122.6 | 177.3 | 177.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 28 | Starbreaker Gauntlets (278496) | 207.0 |  |  |  | 207.0 | 204.4 | 208.2 | 167.9 | 132.9 | 179.5 | 181.0 | top |  |
| 30 | Justicar's Gloves (250555) | 203.3 |  |  |  | 203.3 | 198.8 | 204.1 | 166.3 | 132.7 | 177.1 | 177.1 | top |  |
| 32 | Longwatch Handguards (278205) | 190.3 |  |  |  | 190.3 | 202.3 | 184.5 | 173.1 | 139.1 | 161.4 | 162.3 | top |  |
| 33 | Raider Gloves (272099) | 191.0 |  |  |  | 191.0 | 201.9 | 189.4 | 175.6 | 135.0 | 161.4 | 162.3 | top |  |
| 35 | Gauntlets of Valor (16737) | 191.1 |  |  | 10.2 | 201.4 | 200.5 | 197.0 | 163.3 | 123.3 | 160.6 | 160.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Blessed Plate Gauntlet (250588) | 160.8 |  |  | 31.8 | 192.6 | 189.9 | 193.3 | 158.6 | 126.3 | 166.9 | 167.1 | set partner |  |
| 50 | Imperial Plate Gauntlets (250589) | 146.4 |  |  | 38.2 | 184.6 | 182.1 | 184.9 | 150.7 | 118.8 | 158.7 | 158.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Soulforge Fists (226982) | 162.8 |  |  | 21.3 | 184.1 | 182.6 | 182.4 | 147.4 | 113.1 | 155.8 | 155.8 | set partner |  |
| 63 | Lightforge Gauntlets (16724) | 151.1 |  |  | 22.0 | 173.1 | 170.8 | 172.2 | 138.0 | 105.7 | 146.6 | 146.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Grovekeeper Grips (281003) | 159.1 |  |  |  | 159.1 | 158.6 | 158.1 | 136.7 | 111.2 | 142.3 | 143.2 | unvalued: set not in the sim |  |
| 84 | Beaststalker's Gloves (16676) | 140.0 |  |  | 8.5 | 148.5 | 155.0 | 145.7 | 128.1 | 95.2 | 122.7 | 123.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Gauntlets of Elements (16672) | 126.0 |  |  | 23.0 | 149.0 | 147.5 | 119.0 | 117.5 | 101.8 | 128.2 | 128.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Savage Gladiator Grips (11730) | 142.7 |  |  |  | 142.7 | 147.1 | 140.6 | 119.0 | 86.0 | 117.7 | 118.2 | unvalued: set not in the sim |  |
| 110 | Shadowcraft Gloves (16712) | 122.1 |  |  | 8.5 | 130.6 | 135.9 | 129.9 | 117.9 | 92.2 | 111.8 | 112.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Dreadmist Wraps (16705) | 100.7 |  |  | 22.0 | 122.6 | 122.9 | 90.9 | 96.4 | 82.9 | 104.7 | 105.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Stormshroud Gloves (21278) | 99.0 |  |  | 3.9 | 103.0 | 101.3 | 71.2 | 78.3 | 75.5 | 89.8 | 90.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 184 | Magister's Gloves (16684) | 65.2 |  |  | 22.0 | 87.2 | 88.3 | 85.7 | 77.4 | 65.3 | 79.4 | 79.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Devout Gloves (16692) | 58.5 |  |  | 22.0 | 80.5 | 81.3 | 79.7 | 70.8 | 59.1 | 72.7 | 72.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Wildheart Gloves (16717) | 40.4 |  |  | 27.1 | 67.5 | 67.7 | 65.9 | 59.7 | 52.5 | 61.7 | 61.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (38 of 2160 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 320.8 |  |  |  | 320.8 | 317.1 | 284.8 | 255.5 | 204.2 | 259.6 | 259.3 | top | yes |
| 2 | Belt of Fallen Kingdoms (278513) | 275.2 |  |  |  | 275.2 | 273.3 | 261.2 | 232.0 | 159.9 | 200.7 | 200.9 | top |  |
| 3 | Shattering Star Girdle (278303) | 265.3 |  |  |  | 265.3 | 262.0 | 250.9 | 207.3 | 162.0 | 224.2 | 225.7 | top |  |
| 4 | Girdle of the Drowned (278424) | 263.4 |  |  |  | 263.4 | 259.5 | 230.7 | 207.7 | 169.8 | 225.7 | 225.8 | top |  |
| 5 | Cord of Ancient Burden (278497) | 253.3 |  |  |  | 253.3 | 262.6 | 241.8 | 220.5 | 162.9 | 185.9 | 186.0 | top |  |
| 6 | Redeemer's Waistcord (272405) | 240.4 |  |  |  | 240.4 | 238.1 | 241.9 | 191.0 | 146.0 | 203.7 | 205.2 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 237.9 |  |  |  | 237.9 | 240.7 | 236.9 | 206.0 | 162.8 | 207.2 | 207.9 | top |  |
| 8 | Soulforge Waistguard (226986) | 217.7 |  |  | 21.3 | 239.0 | 238.4 | 234.8 | 195.4 | 150.1 | 197.4 | 197.4 | top, guide |  |
| 9 | Soulforge Belt (226971) | 216.6 |  |  | 21.3 | 237.9 | 234.8 | 205.0 | 187.7 | 155.5 | 203.6 | 203.5 | top, current |  |
| 10 | Warder's Waistguard (250573) | 236.7 |  |  |  | 236.7 | 236.1 | 227.5 | 194.9 | 148.6 | 179.5 | 178.7 | top, guide |  |
| 11 | Waistband of Ala'ro (278320) | 227.8 |  |  |  | 227.8 | 225.7 | 195.9 | 182.5 | 151.5 | 197.0 | 197.5 | top |  |
| 12 | Vindicator's Belt (272404) | 220.7 |  |  |  | 220.7 | 215.5 | 221.5 | 182.0 | 146.8 | 194.0 | 194.1 | top, guide |  |
| 13 | Belt of Valor (16736) | 207.4 |  |  | 10.2 | 217.7 | 219.6 | 211.2 | 181.0 | 136.6 | 169.8 | 169.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Deathbone Girdle (14620) | 198.2 |  |  | 19.1 | 217.2 | 219.2 | 206.7 | 174.9 | 127.3 | 160.1 | 159.3 | top, guide |  |
| 15 | Brigam Girdle (13142) | 218.2 |  |  |  | 218.2 | 214.5 | 187.6 | 164.2 | 127.3 | 180.1 | 180.5 | top, guide |  |
| 16 | Handcrafted Mastersmith Girdle (13502) | 215.0 |  |  |  | 215.0 | 215.5 | 213.9 | 171.8 | 124.8 | 175.6 | 176.0 | top |  |
| 17 | Belt of Endless Marches (278256) | 202.1 |  |  |  | 202.1 | 213.5 | 198.7 | 178.8 | 132.0 | 166.0 | 166.8 | top |  |
| 18 | Sentinel's Waistguard (250572) | 208.1 |  |  |  | 208.1 | 208.2 | 198.5 | 167.6 | 122.2 | 151.3 | 150.5 | top, guide |  |
| 19 | Rainbow Girdle (13384) | 201.2 |  |  |  | 201.2 | 201.0 | 200.8 | 168.5 | 132.0 | 172.5 | 172.6 | top |  |
| 20 | Lightforge Belt (16723) | 176.9 |  |  | 22.0 | 198.8 | 197.1 | 180.9 | 160.0 | 130.6 | 171.3 | 171.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Defiler's Plate Girdle (20204) | 184.9 |  |  | 13.3 | 198.3 | 195.3 | 198.3 | 160.4 | 129.8 | 172.1 | 173.0 | top |  |
| 22 | Winterhide Cinch (278616) | 198.1 |  |  |  | 198.1 | 177.0 | 165.9 | 158.1 | 140.1 | 159.3 | 164.4 | top |  |
| 23 | Soulforge Cord (226978) | 176.2 |  |  | 21.3 | 197.4 | 196.6 | 195.5 | 159.1 | 124.3 | 168.5 | 169.0 | top |  |
| 25 | Justicar's Waistguard (250575) | 192.9 |  |  |  | 192.9 | 189.1 | 194.0 | 157.7 | 124.6 | 167.6 | 167.8 | top, guide |  |
| 26 | Blackmaw Chain Belt (280067) | 179.4 |  |  |  | 179.4 | 187.6 | 173.4 | 168.9 | 118.3 | 139.5 | 139.7 | top |  |
| 29 | Officer's Waistguard (250571) | 182.5 |  |  |  | 182.5 | 184.4 | 181.9 | 150.6 | 111.7 | 151.8 | 152.2 | guide |  |
| 32 | Blessed Plate Belt (250592) | 147.3 |  |  | 31.8 | 179.1 | 175.4 | 179.2 | 150.8 | 126.3 | 159.4 | 159.3 | set partner |  |
| 36 | Clutchlord's Support (275626) | 172.4 |  |  |  | 172.4 | 170.5 | 173.4 | 132.0 | 91.5 | 140.2 | 141.0 | guide |  |
| 45 | Goregasher Support (275623) | 167.8 |  |  |  | 167.8 | 165.3 | 168.4 | 130.1 | 93.1 | 138.5 | 139.3 | guide |  |
| 47 | Imperial Plate Belt (12424) | 129.0 |  |  | 38.2 | 167.1 | 165.0 | 167.5 | 137.9 | 110.2 | 144.9 | 145.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Defiler's Chain Girdle (20150) | 137.7 |  |  | 13.3 | 151.0 | 149.7 | 151.6 | 125.6 | 105.0 | 133.6 | 134.7 | set partner |  |
| 98 | Shadowcraft Belt (16713) | 119.0 |  |  | 8.5 | 127.6 | 132.9 | 126.9 | 115.7 | 90.8 | 109.4 | 109.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Beaststalker's Belt (16680) | 116.7 |  |  | 8.5 | 125.2 | 129.3 | 122.8 | 108.5 | 83.6 | 105.9 | 106.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Cord of Elements (16673) | 88.5 |  |  | 23.0 | 111.4 | 112.0 | 107.6 | 91.4 | 71.0 | 95.2 | 95.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Dreadmist Belt (16702) | 78.5 |  |  | 22.0 | 100.5 | 101.4 | 98.8 | 88.6 | 73.8 | 90.7 | 91.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Wildheart Belt (16716) | 70.4 |  |  | 27.1 | 97.5 | 99.1 | 95.4 | 84.4 | 69.0 | 86.6 | 86.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Belt (16685) | 58.9 |  |  | 22.0 | 80.9 | 82.8 | 77.5 | 72.3 | 61.0 | 73.5 | 73.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Belt (16696) | 40.8 |  |  | 22.0 | 62.8 | 64.9 | 59.9 | 56.9 | 48.7 | 57.7 | 57.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 387.4 |  |  | 27.8 | 415.2 | 413.8 | 364.1 | 327.0 | 256.4 | 332.5 | 332.5 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Soulforge Legguards (226988) | 393.0 |  |  | 21.3 | 414.3 | 408.1 | 397.5 | 335.3 | 249.4 | 336.7 | 336.0 | top, guide | yes |
| 3 | Legguards of the Last Stand (278267) | 398.8 |  |  |  | 398.8 | 400.7 | 375.8 | 319.4 | 235.8 | 293.9 | 292.9 | top |  |
| 4 | Talusguard Legplates (278920) | 386.4 |  |  |  | 386.4 | 384.4 | 367.2 | 305.0 | 224.0 | 284.1 | 283.3 | top |  |
| 5 | Outrider's Plate Legguards (22651) | 371.8 |  |  |  | 371.8 | 365.9 | 341.4 | 287.5 | 226.5 | 313.2 | 314.5 | top, current |  |
| 6 | Justice Legguards (273916) | 360.7 |  |  |  | 360.7 | 359.6 | 312.8 | 278.9 | 213.0 | 282.6 | 282.6 | top |  |
| 7 | Azerothium Legplates (279265) | 355.9 |  |  |  | 355.9 | 359.1 | 355.0 | 291.3 | 214.1 | 294.7 | 295.5 | top, guide |  |
| 8 | Legplates of Vigilance (22328) | 351.8 |  |  |  | 351.8 | 351.5 | 305.6 | 270.7 | 199.2 | 252.9 | 251.5 | top, guide |  |
| 9 | Outrider's Chain Leggings (22673) | 335.9 |  |  |  | 335.9 | 348.3 | 301.0 | 287.6 | 230.9 | 280.7 | 282.3 | top |  |
| 10 | Justice Leggings (280927) | 325.3 |  |  | 22.5 | 347.8 | 344.7 | 344.7 | 281.8 | 222.8 | 299.4 | 301.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Legplates of Valor (16732) | 326.2 |  |  | 10.2 | 336.4 | 329.6 | 327.9 | 272.8 | 200.5 | 289.4 | 289.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Enriched Thorium Leggings (250596) | 335.3 |  |  |  | 335.3 | 333.3 | 327.5 | 267.1 | 195.8 | 259.4 | 259.0 | top, guide |  |
| 13 | Greatbear Legguards (278958) | 332.2 |  |  |  | 332.2 | 309.1 | 289.8 | 269.0 | 223.9 | 249.0 | 254.2 | top |  |
| 14 | Undertow Legplates (278932) | 326.2 |  |  |  | 326.2 | 319.8 | 323.3 | 270.7 | 230.5 | 291.8 | 292.2 | top |  |
| 15 | Magically Fortified Legguards (284261) | 323.3 |  |  |  | 323.3 | 320.5 | 318.8 | 257.4 | 189.8 | 257.0 | 257.0 | top, guide |  |
| 16 | Justice Legplates (280933) | 305.2 |  |  | 6.9 | 312.1 | 309.7 | 309.2 | 246.3 | 187.7 | 262.6 | 264.1 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Deathbone Legguards (14623) | 290.3 |  |  | 19.1 | 309.4 | 311.7 | 294.2 | 246.4 | 177.0 | 225.7 | 224.5 | top, guide |  |
| 18 | Titanic Leggings (22385) | 305.8 |  |  |  | 305.8 | 298.1 | 241.6 | 230.6 | 200.4 | 260.1 | 260.2 | top |  |
| 19 | Overgrowth Leggings (279516) | 305.2 |  |  |  | 305.2 | 302.6 | 272.5 | 245.5 | 200.0 | 263.4 | 264.0 | top |  |
| 20 | Justice Leggings (273908) | 304.6 |  |  |  | 304.6 | 301.7 | 301.9 | 243.0 | 188.0 | 259.6 | 261.0 | top |  |
| 21 | Wraithplate Leggings (18690) | 301.2 |  |  |  | 301.2 | 295.8 | 291.9 | 241.3 | 156.7 | 226.3 | 227.5 | top, guide |  |
| 22 | Legplates of the Eternal Guardian (11927) | 296.6 |  |  |  | 296.6 | 297.9 | 257.6 | 232.2 | 172.0 | 175.2 | 172.2 | guide |  |
| 23 | Soulforge Legplates (226972) | 274.8 |  |  | 21.3 | 296.0 | 293.2 | 293.4 | 238.6 | 184.1 | 252.8 | 252.8 | top |  |
| 24 | Enchanted Thorium Leggings (12619) | 295.8 |  |  |  | 295.8 | 293.7 | 288.3 | 232.8 | 168.2 | 227.0 | 226.5 | guide |  |
| 26 | Outrider's Leather Pants (22740) | 280.3 |  |  |  | 280.3 | 292.0 | 279.4 | 246.0 | 188.6 | 235.8 | 238.2 | top |  |
| 27 | Warmaster Legguards (12935) | 291.5 |  |  |  | 291.5 | 290.5 | 278.9 | 260.2 | 172.6 | 218.6 | 218.1 | top, guide |  |
| 33 | Blessed Plate Leggings (250591) | 247.4 |  |  | 31.8 | 279.3 | 275.1 | 280.4 | 227.1 | 177.7 | 239.9 | 240.2 | set partner |  |
| 38 | Lightforge Legplates (16728) | 252.1 |  |  | 22.0 | 274.0 | 275.3 | 271.1 | 224.3 | 170.3 | 230.4 | 230.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Grovekeeper Leggings (280989) | 257.5 |  |  |  | 257.5 | 264.8 | 249.2 | 224.7 | 169.7 | 200.6 | 201.5 | unvalued: set not in the sim |  |
| 45 | Pristine Scorpid Leggings (252606) | 262.0 |  |  |  | 262.0 | 254.8 | 262.4 | 228.6 | 206.0 | 244.5 | 244.9 | top |  |
| 46 | Soulforge Leggings (226980) | 240.9 |  |  | 21.3 | 262.2 | 260.0 | 259.6 | 206.5 | 154.6 | 219.1 | 219.0 | set partner |  |
| 47 | Imperial Plate Leggings (12429) | 219.2 |  |  | 38.2 | 257.4 | 253.7 | 257.9 | 206.7 | 158.9 | 218.7 | 218.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 60 | Krol'dok Warplate Legplates (287013) | 234.7 |  |  |  | 234.7 | 234.1 | 227.2 | 184.2 | 130.4 | 174.6 | 174.1 | guide: set not in the sim |  |
| 62 | Savage Gladiator Leggings (11728) | 220.9 |  |  |  | 220.9 | 226.8 | 220.1 | 188.2 | 139.8 | 183.7 | 184.5 | unvalued: set not in the sim |  |
| 73 | Beaststalker's Pants (16678) | 199.3 |  |  | 8.5 | 207.8 | 218.4 | 203.1 | 184.9 | 141.4 | 173.2 | 173.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Grovekeeper Kilt (280995) | 203.4 |  |  |  | 203.4 | 210.5 | 200.3 | 177.5 | 134.0 | 172.7 | 174.2 | unvalued: set not in the sim |  |
| 98 | Shadowcraft Pants (16709) | 172.6 |  |  | 8.5 | 181.2 | 191.6 | 179.4 | 164.3 | 124.7 | 151.0 | 151.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Grovekeeper Trousers (281001) | 190.4 |  |  |  | 190.4 | 190.3 | 188.9 | 160.9 | 127.3 | 167.4 | 168.7 | unvalued: set not in the sim |  |
| 112 | Kilt of Elements (16668) | 154.2 |  |  | 23.0 | 177.2 | 175.8 | 173.8 | 145.9 | 116.5 | 153.2 | 153.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Legguards (276746) | 166.1 |  |  |  | 166.1 | 163.9 | 125.7 | 140.3 | 107.7 | 129.3 | 130.4 | unvalued: set not in the sim |  |
| 138 | Wildheart Kilt (16719) | 131.3 |  |  | 27.1 | 158.4 | 158.3 | 157.5 | 136.8 | 112.8 | 142.1 | 142.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Magister's Leggings (16687) | 121.7 |  |  | 22.0 | 143.6 | 143.9 | 114.1 | 117.1 | 101.9 | 125.8 | 126.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Leggings (16699) | 111.8 |  |  | 22.0 | 133.8 | 134.5 | 133.1 | 116.7 | 96.2 | 120.4 | 120.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Stormshroud Pants (15057) | 125.1 |  |  | 3.9 | 129.1 | 129.9 | 123.8 | 122.8 | 101.9 | 108.8 | 109.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 212 | Devout Skirt (16694) | 88.8 |  |  | 22.0 | 110.8 | 111.9 | 109.6 | 96.4 | 78.9 | 99.2 | 99.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (45 of 2202 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 319.1 |  |  | 27.8 | 346.9 | 322.0 | 313.4 | 269.0 | 221.2 | 273.8 | 277.9 | top, guide: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Earthshaker Sabatons (278961) | 296.4 |  |  |  | 296.4 | 257.6 | 260.2 | 215.1 | 173.1 | 230.7 | 236.9 | top |  |
| 3 | Justice Sabatons (273919) | 296.0 |  |  |  | 296.0 | 274.1 | 266.1 | 225.0 | 180.0 | 228.3 | 231.8 | top |  |
| 4 | Depleted Thorium Sabatons (279263) | 289.5 |  |  |  | 289.5 | 284.0 | 291.0 | 234.4 | 182.3 | 249.2 | 249.6 | top, current |  |
| 5 | Justice Greaves (280926) | 264.5 |  |  | 22.5 | 287.0 | 283.1 | 285.2 | 237.0 | 195.3 | 252.2 | 253.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Soulforge Sabatons (226991) | 256.9 |  |  | 21.3 | 278.1 | 277.6 | 274.6 | 222.6 | 164.8 | 226.3 | 226.6 | top, guide |  |
| 7 | Broodweaver's Sabatons (279496) | 272.7 |  |  |  | 272.7 | 269.1 | 270.9 | 217.1 | 165.5 | 231.1 | 231.0 | top |  |
| 8 | Monolith Sabatons (278439) | 269.7 |  |  |  | 269.7 | 268.2 | 259.8 | 214.7 | 157.3 | 202.5 | 201.5 | top |  |
| 9 | Pulsewalker Boots (278919) | 242.4 |  |  |  | 242.4 | 251.7 | 240.5 | 210.9 | 163.2 | 203.6 | 205.3 | top |  |
| 10 | Rootbreaker Boots (278214) | 249.4 |  |  |  | 249.4 | 251.0 | 247.5 | 203.4 | 150.0 | 205.8 | 206.6 | top |  |
| 11 | Justice Treads (280932) | 241.7 |  |  | 6.9 | 248.6 | 246.8 | 246.6 | 196.3 | 150.5 | 209.5 | 210.8 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 12 | Boots of Emerald Lightning (278444) | 239.4 |  |  |  | 239.4 | 248.2 | 203.8 | 198.1 | 153.7 | 196.1 | 196.6 | top |  |
| 13 | Soulforge Warboots (226974) | 225.1 |  |  | 21.3 | 246.3 | 243.4 | 244.9 | 201.0 | 158.6 | 212.7 | 212.7 | top, guide |  |
| 14 | Justice Greaves (273911) | 241.9 |  |  |  | 241.9 | 238.6 | 240.6 | 195.8 | 157.7 | 210.1 | 210.9 | top |  |
| 15 | Froststride Sabatons (278316) | 238.0 |  |  |  | 238.0 | 236.5 | 236.5 | 185.1 | 133.1 | 196.5 | 196.8 | top |  |
| 16 | Warder's Sabatons (250563) | 237.8 |  |  |  | 237.8 | 236.6 | 229.2 | 193.5 | 146.3 | 181.3 | 180.4 | top, guide |  |
| 17 | Fallen Grove Sabatons (278253) | 236.2 |  |  |  | 236.2 | 232.7 | 237.2 | 182.7 | 131.8 | 194.8 | 195.1 | top |  |
| 18 | Defiler's Plate Greaves (20208) | 218.6 |  |  | 13.3 | 231.9 | 233.9 | 230.7 | 191.6 | 144.6 | 193.6 | 193.8 | top |  |
| 19 | Deathbone Sabatons (14621) | 210.5 |  |  | 19.1 | 229.6 | 231.6 | 216.9 | 183.7 | 133.6 | 167.4 | 166.2 | top, guide |  |
| 20 | Boots of Valor (16734) | 220.9 |  |  | 10.2 | 231.1 | 231.3 | 229.4 | 185.0 | 134.5 | 186.6 | 186.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Ribsteel Footguards (13259) | 227.7 |  |  |  | 227.7 | 229.4 | 227.4 | 183.3 | 131.9 | 186.6 | 187.1 | top |  |
| 22 | Master Cannoneer Boots (13381) | 220.5 |  |  |  | 220.5 | 219.0 | 210.4 | 170.3 | 123.4 | 164.5 | 164.5 | guide |  |
| 23 | Justice Treads (273915) | 218.3 |  |  |  | 218.3 | 216.5 | 216.1 | 170.8 | 130.2 | 183.1 | 184.3 | top |  |
| 26 | Stillwater Striders (278930) | 203.9 |  |  |  | 203.9 | 214.1 | 202.4 | 183.5 | 144.8 | 173.5 | 175.3 | top |  |
| 27 | Lightforge Boots (16725) | 188.3 |  |  | 22.0 | 210.2 | 207.5 | 210.9 | 165.8 | 123.2 | 175.8 | 176.1 | guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Sapphiron's Scale Boots (13070) | 206.6 |  |  |  | 206.6 | 207.6 | 206.0 | 167.0 | 122.2 | 170.6 | 170.9 | guide |  |
| 34 | Grovekeeper Treads (280990) | 206.2 |  |  |  | 206.2 | 206.0 | 174.3 | 165.6 | 129.9 | 156.6 | 156.9 | unvalued: set not in the sim |  |
| 35 | Foreststalker Treads (278480) | 197.9 |  |  |  | 197.9 | 205.7 | 197.5 | 173.7 | 135.4 | 168.2 | 170.1 | top |  |
| 37 | Soulforge Treads (226983) | 183.2 |  |  | 21.3 | 204.4 | 202.9 | 202.2 | 161.6 | 121.6 | 171.2 | 171.1 | set partner |  |
| 40 | Imperial Plate Boots (12426) | 159.9 |  |  | 38.2 | 198.0 | 195.2 | 198.2 | 160.6 | 125.9 | 169.6 | 169.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 45 | Defiler's Chain Greaves (20154) | 174.0 |  |  | 13.3 | 187.4 | 193.9 | 185.3 | 160.0 | 118.6 | 155.2 | 155.8 | set partner |  |
| 50 | Entrenching Boots (22270) | 192.8 |  |  |  | 192.8 | 191.3 | 188.3 | 153.8 | 115.4 | 155.8 | 155.5 | guide |  |
| 56 | Grovekeeper Sandals (280996) | 177.1 |  |  |  | 177.1 | 185.7 | 174.6 | 158.9 | 120.7 | 149.4 | 150.6 | unvalued: set not in the sim |  |
| 58 | Beaststalker's Boots (16675) | 164.8 |  |  | 8.5 | 173.4 | 181.7 | 170.8 | 152.9 | 115.2 | 143.3 | 143.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Blessed Plate Boots (250587) | 149.3 |  |  | 31.8 | 181.2 | 177.8 | 181.2 | 149.9 | 122.0 | 158.5 | 158.4 | set partner |  |
| 64 | Grovekeeper Stompers (281002) | 177.2 |  |  |  | 177.2 | 176.0 | 145.0 | 141.1 | 118.1 | 152.6 | 153.5 | unvalued: set not in the sim |  |
| 68 | Savage Gladiator Greaves (11731) | 169.1 |  |  |  | 169.1 | 174.0 | 168.2 | 144.9 | 108.0 | 140.6 | 141.1 | unvalued: set not in the sim |  |
| 85 | Shadowcraft Boots (16711) | 144.3 |  |  | 8.5 | 152.9 | 161.3 | 141.7 | 137.4 | 108.1 | 127.8 | 128.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Boots of Elements (16670) | 135.4 |  |  | 23.0 | 158.4 | 159.3 | 157.2 | 140.5 | 118.8 | 140.6 | 140.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Sandals (16704) | 104.2 |  |  | 22.0 | 126.2 | 126.4 | 126.8 | 109.1 | 88.5 | 112.5 | 113.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Wildheart Boots (16715) | 78.7 |  |  | 27.1 | 105.8 | 106.2 | 105.1 | 90.1 | 72.9 | 93.1 | 93.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Defias Enforcer's Prowlers (287021) | 98.4 |  |  |  | 98.4 | 98.0 | 99.9 | 79.4 | 58.1 | 83.1 | 83.7 | unvalued: set not in the sim |  |
| 197 | Magister's Boots (16682) | 69.4 |  |  | 22.0 | 91.3 | 92.2 | 89.9 | 81.6 | 69.9 | 83.9 | 84.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Devout Sandals (16691) | 60.5 |  |  | 22.0 | 82.5 | 83.4 | 81.7 | 71.8 | 58.9 | 73.7 | 74.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Stormcloth Boots (10039) | 72.0 |  |  |  | 72.0 | 71.2 | 73.1 | 60.7 | 48.0 | 63.4 | 63.8 | unvalued: set not in the sim |  |

## finger (37 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Vigilance (275984) | 171.1 |  |  |  | 171.1 | 143.3 | 131.6 | 126.4 | 112.9 | 115.4 | 120.4 | top, guide |  |
| 2 | Watcher's Signet of Vigilance (275980) | 164.0 |  |  |  | 164.0 | 136.1 | 124.3 | 120.7 | 109.1 | 109.6 | 114.4 | top |  |
| 3 | Gloomrunner's Ring (278426) | 149.9 |  |  |  | 149.9 | 154.4 | 102.7 | 122.6 | 105.0 | 124.8 | 125.5 | top |  |
| 4 | Tracker's Signet of Vigilance (275975) | 151.1 |  |  |  | 151.1 | 122.9 | 112.3 | 109.9 | 101.4 | 101.1 | 105.9 | top |  |
| 5 | Band of the Bound Wyrm (278395) | 144.7 |  |  |  | 144.7 | 142.5 | 109.0 | 116.3 | 104.0 | 127.5 | 128.1 | top |  |
| 6 | Purified Loop (278927) | 142.1 |  |  |  | 142.1 | 143.1 | 136.5 | 127.1 | 105.2 | 116.0 | 115.9 | top |  |
| 7 | Ring of Violet Diamonds (278921) | 142.1 |  |  |  | 142.1 | 108.7 | 109.8 | 112.6 | 124.2 | 123.7 | 128.6 | top | yes |
| 8 | Nordrassil's Ward (279518) | 139.8 |  |  |  | 139.8 | 141.3 | 133.5 | 116.4 | 84.9 | 100.4 | 100.5 | top |  |
| 9 | Band of the Better Half (284716) | 133.9 |  |  |  | 133.9 | 96.6 | 95.3 | 94.0 | 100.4 | 104.9 | 111.3 | top, unvalued: set not in the sim |  |
| 10 | Initiate's Signet of Vigilance (275971) | 131.2 |  |  |  | 131.2 | 102.6 | 92.9 | 93.4 | 89.9 | 86.7 | 91.4 | top |  |
| 11 | Warden's Signet of Brilliance (275982) | 126.5 |  |  |  | 126.5 | 125.2 | 128.2 | 113.1 | 101.7 | 119.2 | 120.7 | top, guide | yes |
| 12 | Cutthroat's Signet (272408) | 115.5 |  |  |  | 115.5 | 120.8 | 83.4 | 98.7 | 83.8 | 96.4 | 96.9 | top, current |  |
| 13 | Ring of Root and Star (278506) | 114.9 |  |  |  | 114.9 | 118.8 | 111.7 | 102.7 | 78.4 | 90.3 | 90.7 | top |  |
| 14 | Watcher's Signet of Brilliance (275977) | 113.2 |  |  |  | 113.2 | 112.0 | 114.6 | 101.4 | 92.1 | 107.1 | 108.4 | top |  |
| 15 | Don Julio's Band (19325) | 113.8 |  |  |  | 113.8 | 113.0 | 83.5 | 90.2 | 84.5 | 100.8 | 102.1 | top, current |  |
| 16 | Warden's Signet of Ferocity (275981) | 107.3 |  |  |  | 107.3 | 106.3 | 77.5 | 83.9 | 73.2 | 92.4 | 93.0 | top, guide |  |
| 17 | Nighthunt Signet (278547) | 101.4 |  |  |  | 101.4 | 105.9 | 98.6 | 93.4 | 74.4 | 88.9 | 89.9 | top |  |
| 18 | Rune Band of Wizardry (22339) | 105.1 |  |  |  | 105.1 | 102.9 | 74.9 | 85.2 | 80.0 | 94.2 | 94.5 | top, guide |  |
| 19 | Myrmidon's Signet (2246) | 99.2 |  |  |  | 99.2 | 102.2 | 100.3 | 88.1 | 67.0 | 85.6 | 86.6 | top |  |
| 20 | Ring of Feral Hunger (279512) | 102.0 |  |  |  | 102.0 | 101.7 | 102.2 | 92.1 | 78.9 | 95.6 | 96.2 | top |  |
| 21 | Don Mauricio's Band of Domination (22433) | 100.8 |  |  |  | 100.8 | 100.1 | 102.1 | 89.4 | 80.4 | 94.6 | 95.9 | top, guide |  |
| 22 | Dragonslayer's Signet (18403) | 102.0 |  |  |  | 102.0 | 99.9 | 99.1 | 88.8 | 73.7 | 90.7 | 92.4 | top |  |
| 23 | Watcher's Signet of Ferocity (275976) | 101.7 |  |  |  | 101.7 | 100.7 | 71.7 | 79.0 | 69.2 | 87.3 | 87.9 | top |  |
| 24 | Basaltus' Seal (278269) | 98.4 |  |  |  | 98.4 | 100.5 | 94.0 | 81.9 | 57.4 | 68.7 | 69.0 | top |  |
| 25 | Ring of Awareness (272409) | 97.9 |  |  |  | 97.9 | 100.1 | 89.8 | 85.0 | 64.2 | 64.7 | 64.2 | guide |  |
| 26 | Drakeclaw Band of the Monkey (10795, suffix 610) | 88.7 |  |  |  | 88.7 | 94.0 | 84.7 | 80.7 | 60.0 | 65.6 | 65.7 | guide |  |
| 27 | Band of the Steadfast Hero (22331) | 92.3 |  |  |  | 92.3 | 94.0 | 86.4 | 79.2 | 59.0 | 63.8 | 63.6 | guide |  |
| 28 | Tracker's Signet of Brilliance (275973) | 90.6 |  |  |  | 90.6 | 89.9 | 91.7 | 80.7 | 73.7 | 85.6 | 86.9 | top |  |
| 32 | Ezra's Seal of Authenticity (276396) | 85.9 |  |  |  | 85.9 | 87.4 | 81.8 | 80.4 | 57.5 | 63.7 | 63.8 | guide |  |
| 34 | Band of Flesh (13373) | 84.9 |  |  |  | 84.9 | 86.1 | 86.2 | 71.2 | 51.7 | 71.6 | 72.5 | guide |  |
| 38 | Venomvessel Ring (280015) | 83.1 |  |  |  | 83.1 | 82.3 | 49.7 | 60.4 | 52.8 | 68.7 | 69.2 | guide |  |
| 39 | Naglering (11669) | 78.5 | 3.3 |  |  | 81.8 | 82.9 | 77.7 | 67.5 | 48.5 | 57.1 | 57.1 | guide |  |
| 45 | Ouroboros Ring (260216) | 79.8 |  |  |  | 79.8 | 79.0 | 81.1 | 63.6 | 45.7 | 66.8 | 67.6 | guide |  |
| 55 | Blood of the Martyr (17045) | 74.0 |  |  |  | 74.0 | 74.4 | 73.7 | 65.9 | 54.9 | 68.0 | 68.4 | guide |  |
| 60 | Blackstone Ring (17713) | 71.6 |  |  |  | 71.6 | 70.5 | 40.9 | 53.8 | 50.6 | 61.4 | 61.6 | guide |  |
| 125 | Signet of the Soulless Rider (284102) | 39.1 |  |  |  | 39.1 | 37.8 | 23.6 | 32.0 | 32.9 | 36.6 | 36.6 | unvalued: set not in the sim |  |
| 158 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 200.8 |  |  | 200.8 | 200.8 | 200.8 | 200.8 | 200.8 | 200.8 | 200.8 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 31.1 | 112.8 |  |  | 143.8 | 143.9 | 143.8 | 140.8 | 142.1 | 143.6 | 144.5 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 67.4 | 71.7 |  |  | 139.2 | 105.7 | 102.7 | 109.6 | 124.3 | 117.3 | 122.7 | top, current | yes |
| 4 | Onyxia Blood Talisman (18406) | 116.7 |  |  |  | 116.7 | 103.8 | 90.6 | 110.3 | 62.0 | 56.4 | 57.6 | top |  |
| 5 | Flamebreak Talisman (280071) | 24.9 | 82.1 |  |  | 107.0 | 97.5 | 100.2 | 101.2 | 87.7 | 94.5 | 95.6 | top |  |
| 6 | Seed of Eternity (278208) | 92.7 |  |  |  | 92.7 | 95.5 | 83.5 | 79.4 | 57.4 | 55.8 | 55.2 | top |  |
| 7 | Everlook Delivery Bot (274760) | 0.0 | 95.0 |  |  | 95.0 | 95.0 | 95.0 | 95.0 | 95.0 | 95.0 | 95.0 | top |  |
| 8 | Everlook Pathcarver (274759) | 1.2 | 81.8 |  |  | 83.0 | 82.6 | 82.0 | 82.6 | 81.8 | 81.8 | 82.9 | top |  |
| 9 | Defender's Grip Stabilizer (272440) | 74.1 |  |  |  | 74.1 | 77.4 | 60.9 | 66.0 | 49.7 | 34.4 | 33.0 | top, guide |  |
| 10 | Frostwolf Insignia Rank 6 (17909) | 54.9 |  |  |  | 54.9 | 58.2 | 45.4 | 75.1 | 44.6 | 30.7 | 29.9 | top, unvalued: unmodelled use |  |
| 11 | Weakness Analyzer (272438) | 55.8 | 11.4 |  |  | 67.1 | 65.2 | 67.7 | 65.1 | 63.7 | 67.6 | 67.6 | top |  |
| 12 | Darkmoon Card: Heroism (19287) | 0.0 | 64.4 |  |  | 64.4 | 64.4 | 64.4 | 64.4 | 64.4 | 64.4 | 64.4 | top |  |
| 13 | Mark of the Chosen (17774) | 0.0 | 59.3 |  |  | 59.3 | 59.3 | 59.3 | 59.3 | 59.3 | 59.3 | 59.3 | top |  |
| 14 | Golden Banana (270226) | 0.0 | 57.7 |  |  | 57.7 | 57.7 | 57.7 | 57.7 | 57.7 | 57.7 | 57.7 | top |  |
| 15 | Heart of Wyrmthalak (22321) | 19.0 | 38.0 |  |  | 57.1 | 49.8 | 51.8 | 52.6 | 42.3 | 47.5 | 48.3 | top, guide |  |
| 16 | Prism of Duality (278304) | 47.9 |  |  |  | 47.9 | 46.6 | 10.2 | 31.6 | 34.6 | 39.7 | 39.6 | top |  |
| 17 | The Lion Horn of Stormwind (14557) | 45.6 |  |  |  | 45.6 | 47.6 | 37.5 | 40.6 | 30.6 | 21.2 | 20.3 | top, guide |  |
| 18 | Briarwood Reed (12930) | 46.5 |  |  |  | 46.5 | 44.9 | 47.0 | 44.8 | 43.6 | 46.9 | 46.8 | top, guide |  |
| 19 | Draconic Infused Emblem (22268) | 22.0 | 23.7 |  |  | 45.7 | 37.2 | 39.6 | 40.5 | 28.6 | 34.6 | 35.5 | top |  |
| 20 | Defiler's Talisman (20072) | 42.8 |  |  |  | 42.8 | 43.2 | 44.0 | 34.3 | 23.0 | 35.2 | 35.8 | top, unvalued: unmodelled use |  |
| 21 | Shen'dralar Relic (277559) | 42.7 |  |  |  | 42.7 | 39.0 | 40.5 | 33.9 | 19.5 | 31.5 | 32.8 | top, guide |  |
| 22 | Relentless Raider's Seal (272060) | 41.7 |  |  |  | 41.7 | 39.8 | 40.9 | 33.2 | 20.5 | 32.3 | 33.2 | top |  |
| 23 | Jewel of the Guard Captain (270225) | 40.3 |  |  |  | 40.3 | 39.5 | 40.6 | 37.9 | 37.9 | 40.4 | 40.8 | top |  |
| 24 | Smolderweb's Eye (13213) | 40.2 |  |  |  | 40.2 | 39.0 | 8.5 | 26.6 | 28.8 | 33.1 | 33.3 | top, guide |  |
| 25 | Smotts' Compass (4130) | 27.5 |  |  |  | 27.5 | 29.1 | 22.7 | 37.5 | 22.3 | 15.3 | 14.9 | guide |  |
| 26 | Mark of Tyranny (13966) | 27.5 |  |  |  | 27.5 | 29.1 | 22.7 | 37.5 | 22.3 | 15.3 | 14.9 | guide |  |
| 27 | Frostwolf Insignia Rank 3 (17906) | 27.5 |  |  |  | 27.5 | 29.1 | 22.7 | 37.5 | 22.3 | 15.3 | 14.9 | unvalued: unmodelled use |  |
| 28 | Frostwolf Insignia Rank 4 (17907) | 27.5 |  |  |  | 27.5 | 29.1 | 22.7 | 37.5 | 22.3 | 15.3 | 14.9 | unvalued: unmodelled use |  |
| 29 | Frostwolf Insignia Rank 5 (17908) | 27.5 |  |  |  | 27.5 | 29.1 | 22.7 | 37.5 | 22.3 | 15.3 | 14.9 | unvalued: unmodelled use |  |
| 30 | Arena Grand Master (19024) | 27.5 |  |  |  | 27.5 | 29.1 | 22.7 | 37.5 | 22.3 | 15.3 | 14.9 | top, guide: unmodelled use |  |
| 31 | Defiler's Talisman (21115) | 35.6 |  |  |  | 35.6 | 36.0 | 36.6 | 28.6 | 19.2 | 29.4 | 29.9 | unvalued: unmodelled use |  |
| 36 | Zarla's Snack Pouch (276744) | 34.8 |  |  |  | 34.8 | 33.4 | 34.5 | 33.3 | 32.0 | 34.4 | 35.1 | top |  |
| 37 | Force of Will (11810) | 22.8 | 10.0 |  |  | 32.8 | 33.8 | 28.7 | 30.3 | 25.3 | 20.6 | 20.1 | guide |  |
| 38 | Guardian Talisman (1490) | 32.1 |  |  |  | 32.1 | 32.4 | 33.0 | 25.7 | 17.2 | 26.4 | 26.9 | guide |  |
| 41 | Hyper-Radiant Flame Reflector (18638) | 26.4 |  |  |  | 26.4 | 16.2 | 19.1 | 20.2 | 5.9 | 13.1 | 14.2 | unvalued: unmodelled use |  |
| 42 | Darkmoon Card: Maelstrom (19289) | 0.0 | 25.4 |  |  | 25.4 | 25.4 | 25.4 | 25.4 | 25.4 | 25.4 | 25.4 | guide |  |
| 44 | Glimmering Mithril Insignia (10418) | 23.8 |  |  |  | 23.8 | 23.0 | 23.8 | 17.0 | 11.5 | 18.6 | 18.7 | unvalued: unmodelled use |  |
| 50 | Cannonball Runner (13382) | 20.0 |  |  |  | 20.0 | 19.4 | 4.3 | 13.2 | 14.4 | 16.5 | 16.5 | unvalued: unmodelled use |  |
| 58 | Smoking Heart of the Mountain (11811) | 10.7 |  |  |  | 10.7 | 6.6 | 7.5 | 8.1 | 2.3 | 5.1 | 5.9 | guide |  |
| 64 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.5 | 0.1 | 0.5 | 0.0 | 0.0 | 0.7 | unvalued: unmodelled use |  |
| 66 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 107 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (38 of 658 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 280.3 |  |  |  | 280.3 | 272.6 | 281.2 | 270.6 | 262.8 | 282.6 | 282.4 | top, current | yes |
| 2 | Blade of Necromancy (22332) | 223.0 |  | 54.6 |  | 277.7 | 270.1 | 280.1 | 269.5 | 263.9 | 279.6 | 279.4 | top, guide |  |
| 3 | Dimensional Blade of the Channeler (15219, suffix 990622) | 189.6 |  | 49.8 |  | 239.4 | 234.2 | 241.9 | 227.8 | 216.3 | 235.7 | 236.0 | top, guide |  |
| 4 | Flurry Axe (871) | 0.0 | 139.8 | 99.5 |  | 239.3 | 239.3 | 239.3 | 239.3 | 239.3 | 239.3 | 239.3 | top, guide |  |
| 5 | Eventide Blade (278221) | 357.9 |  | -162.4 |  | 195.5 | 186.1 | 199.7 | 174.7 | 159.3 | 191.5 | 192.6 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 158.1 |  | 18.1 |  | 176.3 | 172.0 | 178.4 | 166.4 | 156.5 | 173.0 | 173.2 | top |  |
| 7 | Holy War Sword of the Channeler (15221, suffix 990630) | 208.6 |  | -59.7 |  | 149.0 | 143.3 | 151.8 | 136.1 | 123.3 | 144.8 | 145.2 | top |  |
| 8 | Felstone Reaver of the Channeler (15239, suffix 990622) | 189.6 |  | -41.4 |  | 148.2 | 143.1 | 150.8 | 136.6 | 125.1 | 144.6 | 144.9 | top |  |
| 9 | Quel'Serrar (18348) | 39.2 | 73.5 | 19.7 |  | 132.4 | 132.8 | 133.5 | 124.7 | 114.3 | 125.5 | 126.1 | top |  |
| 10 | Hanzo Sword (8190) | 0.0 | 24.6 | 105.4 |  | 130.1 | 130.1 | 130.1 | 130.1 | 130.1 | 130.1 | 130.1 | top |  |
| 11 | Bone Slicing Hatchet (18737) | 61.6 |  | 58.3 |  | 119.9 | 125.7 | 118.9 | 118.5 | 104.7 | 110.0 | 110.4 | top |  |
| 12 | Demon's Claw of the Channeler (15240, suffix 990630) | 208.6 |  | -88.1 |  | 120.5 | 114.9 | 123.4 | 107.7 | 94.8 | 116.4 | 116.7 | top |  |
| 13 | Battlefell Sabre of the Channeler (15220, suffix 990622) | 189.6 |  | -70.3 |  | 119.3 | 114.2 | 121.9 | 107.7 | 96.2 | 115.7 | 116.0 | top |  |
| 14 | Widow Blade of the Channeler (15217, suffix 990614) | 177.2 |  | -71.3 |  | 105.9 | 101.2 | 108.4 | 94.8 | 83.6 | 102.2 | 102.4 | top |  |
| 15 | The Jaw Breaker (22322) | 34.2 |  | 63.0 |  | 97.2 | 97.2 | 97.2 | 94.2 | 95.5 | 97.1 | 98.0 | top |  |
| 16 | Mind Carver (18396) | 223.0 |  | -128.3 |  | 94.8 | 87.2 | 97.2 | 86.6 | 81.0 | 96.6 | 96.5 | top |  |
| 17 | Masterwork Stormhammer (12794) | 0.0 | 24.7 | 72.2 |  | 96.9 | 96.9 | 96.9 | 96.9 | 96.9 | 96.9 | 96.9 | top |  |
| 18 | Grave Scepter (15863) | 143.4 |  | -49.9 |  | 93.5 | 89.8 | 93.8 | 88.6 | 84.5 | 94.7 | 94.6 | top, guide |  |
| 19 | Swiftstrike Cudgel (11964) | 48.8 |  | 34.6 |  | 83.4 | 84.7 | 57.7 | 73.4 | 71.9 | 75.3 | 75.4 | top |  |
| 20 | Mirah's Song (15806) | 42.6 |  | 33.4 |  | 76.0 | 79.4 | 75.1 | 77.3 | 70.8 | 71.9 | 72.0 | top |  |
| 21 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 177.2 |  | -102.2 |  | 75.0 | 70.3 | 77.5 | 63.9 | 52.7 | 71.3 | 71.6 | top |  |
| 22 | Greenhammer (279261) | 109.6 |  | -37.5 |  | 72.1 | 74.9 | 41.0 | 51.4 | 36.9 | 53.5 | 54.2 | guide |  |
| 24 | Soul Breaker (13408) | 0.0 | 22.7 | 49.1 |  | 71.8 | 71.8 | 71.8 | 71.8 | 71.8 | 71.8 | 71.8 | top |  |
| 25 | Silent Fang (13953) | 0.0 |  | 68.3 |  | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | 68.3 | unvalued: unmodelled chance on hit |  |
| 26 | Iceblade Hacker (13952) | 0.0 | 224.8 | -158.7 |  | 66.1 | 66.1 | 66.1 | 66.1 | 66.1 | 66.1 | 66.1 | guide |  |
| 27 | Mastersmith's Hammer (18048) | 286.2 |  | -221.6 |  | 64.6 | 56.7 | 36.5 | 36.2 | 24.0 | 53.2 | 53.5 | guide |  |
| 34 | Ironwood Blade (279259) | 93.6 |  | -48.0 |  | 45.7 | 44.5 | 15.5 | 23.4 | 14.4 | 31.8 | 32.3 | guide |  |
| 40 | Fist of Stone (17733) | 39.2 |  | -17.7 |  | 21.5 | 21.9 | 22.6 | 13.8 | 3.4 | 14.6 | 15.2 | unvalued: unmodelled chance on hit |  |
| 41 | Elderwild Construction Hammer (281586) | 240.3 |  | -221.0 |  | 19.4 | 13.9 | 20.8 | 6.4 | -7.1 | 16.1 | 16.3 | guide |  |
| 48 | Arbiter's Blade (11784) | 242.9 |  | -235.9 |  | 7.0 | 0.9 | -13.0 | -14.8 | -25.6 | -1.3 | -1.1 | guide |  |
| 53 | Fist of Stone (17943) | 9.5 |  | -18.4 |  | -8.9 | -9.2 | -8.9 | -11.6 | -13.8 | -11.0 | -11.0 | unvalued: unmodelled chance on hit |  |
| 69 | Fist of the Damned (10804) | 11.4 |  | -51.2 |  | -39.8 | -39.3 | -41.8 | -41.0 | -43.5 | -45.9 | -46.1 | unvalued: unmodelled chance on hit |  |
| 84 | Jang'thraze the Protector (9380) | 0.0 |  | -64.2 |  | -64.2 | -64.2 | -64.2 | -64.2 | -64.2 | -64.2 | -64.2 | unvalued: unmodelled use, chance on hit |  |
| 85 | Jang'thraze the Protector (11086) | 0.0 |  | -64.2 |  | -64.2 | -64.2 | -64.2 | -64.2 | -64.2 | -64.2 | -64.2 | unvalued: unmodelled use, chance on hit |  |
| 120 | Blade of Senseless Slaughter (284101) | 46.4 |  | -179.4 |  | -133.1 | -131.8 | -132.9 | -136.2 | -143.9 | -137.6 | -137.3 | unvalued: set not in the sim |  |
| 121 | Mass of McGowan (13006) | 49.3 |  | -183.0 |  | -133.7 | -133.9 | -132.6 | -141.0 | -150.6 | -139.3 | -138.8 | guide |  |
| 129 | Serenity (12781) | 0.0 |  | -149.6 |  | -149.6 | -149.6 | -149.6 | -149.6 | -149.6 | -149.6 | -149.6 | unvalued: unmodelled chance on hit |  |
| 150 | Demonfork (12621) | 0.0 |  | -209.6 |  | -209.6 | -209.6 | -209.6 | -209.6 | -209.6 | -209.6 | -209.6 | unvalued: unmodelled chance on hit |  |

## offhand (45 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 919.4 |  |  |  | 919.4 | 884.4 | 877.3 | 684.7 | 479.6 | 763.5 | 761.0 | top, top shield | yes |
| 2 | Barrow Bastion (278992) | 908.2 |  |  |  | 908.2 | 877.2 | 871.8 | 687.3 | 459.0 | 723.6 | 720.8 | top, top shield |  |
| 3 | Evergreen Shield (279262) | 905.4 |  |  |  | 905.4 | 870.7 | 880.6 | 673.7 | 468.3 | 751.3 | 749.8 | top, top shield, current |  |
| 4 | The Immovable Object (19321) | 875.7 |  |  |  | 875.7 | 833.4 | 841.4 | 645.6 | 430.5 | 730.3 | 728.0 | top, top shield, guide |  |
| 5 | Bulwark of Lost Seasons (278216) | 860.9 |  |  |  | 860.9 | 829.4 | 822.1 | 637.0 | 430.9 | 680.1 | 675.7 | top, top shield |  |
| 6 | Skullflame Shield (1168) | 738.3 | 87.7 |  |  | 826.0 | 788.9 | 797.8 | 624.9 | 442.6 | 686.9 | 684.7 | top, top shield, guide |  |
| 7 | Intricately Runed Shield (18696) | 814.8 |  |  |  | 814.8 | 774.5 | 782.4 | 604.0 | 408.2 | 683.3 | 681.1 | top, top shield, guide |  |
| 8 | Barrier Shield (18499) | 806.3 |  |  |  | 806.3 | 768.5 | 750.8 | 596.5 | 407.3 | 642.1 | 638.4 | top, top shield, guide |  |
| 9 | Bloodfur Bulwark (280063) | 793.3 |  |  |  | 793.3 | 760.1 | 742.9 | 588.0 | 402.0 | 627.4 | 624.3 | top, top shield, guide |  |
| 10 | Draconian Deflector (12602) | 790.8 |  |  |  | 790.8 | 758.3 | 754.2 | 586.8 | 393.1 | 624.1 | 621.1 | top, top shield, guide |  |
| 11 | Draconian Aegis of the Legion (22336) | 777.8 |  |  |  | 777.8 | 745.4 | 755.3 | 580.8 | 404.6 | 648.0 | 645.6 | top, top shield, guide |  |
| 12 | Avalanchion's Stony Hide (18673) | 765.3 |  |  |  | 765.3 | 731.4 | 738.9 | 563.4 | 376.1 | 633.6 | 631.8 | top |  |
| 13 | Petrified Bark Shield (18352) | 760.1 |  |  |  | 760.1 | 720.1 | 726.2 | 557.8 | 371.4 | 634.7 | 632.6 | top, top shield |  |
| 14 | Darrowshire Strongguard (14002) | 754.8 |  |  |  | 754.8 | 725.3 | 726.1 | 555.7 | 373.3 | 608.0 | 605.6 | top, guide |  |
| 15 | Observer's Shield (18485) | 740.0 |  |  |  | 740.0 | 711.5 | 684.2 | 538.3 | 370.8 | 606.7 | 604.3 | top, guide |  |
| 16 | Sacred Protector (16998) | 739.9 |  |  |  | 739.9 | 711.7 | 716.4 | 542.8 | 362.7 | 606.5 | 604.6 | top, guide |  |
| 17 | Masterwork Shield of Blocking (10271, suffix 1678) | 737.8 |  |  |  | 737.8 | 712.7 | 671.4 | 551.5 | 392.9 | 547.7 | 543.3 | top |  |
| 18 | Hyperion Shield of Blocking (10367, suffix 1677) | 737.8 |  |  |  | 737.8 | 712.7 | 671.4 | 551.5 | 392.9 | 547.7 | 543.3 | top |  |
| 19 | Exalted Shield of Blocking (14982, suffix 1678) | 737.8 |  |  |  | 737.8 | 712.7 | 671.4 | 551.5 | 392.9 | 547.7 | 543.3 | top |  |
| 19 | Exalted Shield of the Defender (14982, suffix 990423) | 728.3 |  |  |  | 728.3 | 700.3 | 703.2 | 541.3 | 369.0 | 593.1 | 590.8 | top |  |
| 20 | Raptorscale Bulwark (280014) | 734.9 |  |  |  | 734.9 | 702.6 | 705.9 | 548.6 | 368.7 | 598.7 | 596.8 | top |  |
| 21 | Plague Defiled Buckler (276456) | 734.6 |  |  |  | 734.6 | 704.0 | 712.6 | 545.9 | 376.5 | 609.1 | 607.5 | top |  |
| 22 | Antique Bulwark (281637) | 733.9 |  |  |  | 733.9 | 708.2 | 705.3 | 544.5 | 367.4 | 584.8 | 582.0 | top |  |
| 24 | Dreadguard's Protector (18756) | 727.8 |  |  |  | 727.8 | 696.7 | 705.2 | 536.9 | 366.5 | 601.8 | 599.4 | top |  |
| 25 | Rattlecage Buckler (14528) | 727.1 |  |  |  | 727.1 | 698.3 | 702.7 | 535.2 | 362.1 | 598.9 | 596.5 | top |  |
| 26 | Mercurial Guard of Blocking (10158, suffix 1678) | 726.8 |  |  |  | 726.8 | 702.2 | 660.8 | 543.4 | 387.5 | 538.4 | 534.0 | top |  |
| 27 | Argent Defender (13243) | 724.5 |  |  |  | 724.5 | 694.7 | 702.3 | 529.8 | 354.2 | 593.6 | 591.5 | guide |  |
| 36 | Garrett Family Crest (13083) | 702.6 |  |  |  | 702.6 | 675.2 | 678.1 | 516.7 | 347.6 | 576.0 | 573.4 | guide |  |
| 47 | Blackskull Shield (1169) | 672.2 |  |  |  | 672.2 | 616.9 | 621.0 | 479.0 | 345.3 | 539.3 | 542.4 | guide |  |
| 92 | Ancient Cornerstone Grimoire (17067) | 92.1 |  |  |  | 92.1 | 92.2 | 91.3 | 84.7 | 74.7 | 87.6 | 87.9 | top held, unvalued: unmodelled use |  |
| 93 | Therazane's Touch (19315) | 89.8 |  |  |  | 89.8 | 86.8 | 90.8 | 86.5 | 84.3 | 90.6 | 90.5 | top held |  |
| 94 | Tome of the Darkspear Prophecy (272087) | 86.2 |  |  |  | 86.2 | 86.9 | 87.0 | 73.5 | 56.4 | 75.7 | 76.5 | top held |  |
| 95 | Despair's End (278405) | 85.5 |  |  |  | 85.5 | 86.6 | 85.1 | 74.9 | 60.0 | 77.0 | 77.6 | top held |  |
| 96 | Tome of the Lost (22253) | 85.1 |  |  |  | 85.1 | 84.4 | 85.3 | 77.7 | 68.3 | 80.5 | 80.9 | top held |  |
| 97 | Brightly Glowing Stone (18523) | 80.9 |  |  |  | 80.9 | 80.3 | 82.6 | 69.8 | 55.9 | 72.4 | 73.0 | top held |  |
| 98 | Faintly Glowing Orb (279912) | 80.4 |  |  |  | 80.4 | 79.7 | 82.1 | 70.0 | 56.9 | 72.5 | 73.2 | top held |  |
| 99 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 76.2 |  |  |  | 76.2 | 81.4 | 76.1 | 70.3 | 52.2 | 63.6 | 64.3 | top held |  |
| 100 | Master's Rod of the Monkey (15942, suffix 614) | 76.2 |  |  |  | 76.2 | 81.4 | 76.1 | 70.3 | 52.2 | 63.6 | 64.3 | top held |  |
| 101 | Eternal Rod of the Monkey (15989, suffix 614) | 76.2 |  |  |  | 76.2 | 81.4 | 76.1 | 70.3 | 52.2 | 63.6 | 64.3 | top held |  |
| 102 | Lei of the Lifegiver (19312) | 76.0 |  |  |  | 76.0 | 75.2 | 77.5 | 66.9 | 55.6 | 69.4 | 69.9 | top held |  |
| 115 | Spirit of Aquementas (11904) | 65.1 |  |  |  | 65.1 | 62.9 | 65.8 | 62.7 | 61.0 | 65.6 | 65.6 | top held |  |
| 116 | Obsidian Bauble (18316) | 63.1 |  |  |  | 63.1 | 62.7 | 62.1 | 60.2 | 59.1 | 63.3 | 63.7 | top held |  |
| 132 | Furbolg Medicine Pouch (16768) | 35.6 |  |  |  | 35.6 | 36.0 | 36.6 | 28.6 | 19.2 | 29.4 | 29.9 | unvalued: unmodelled use |  |
| 136 | Book of the Dead (13353) | 30.3 |  |  |  | 30.3 | 32.6 | 28.6 | 25.2 | 16.7 | 25.2 | 25.5 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -49.9 |  |  |  | -49.9 | -55.7 | -49.1 | -52.2 | -42.1 | -42.1 | -42.4 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 107.5 |  |  |  | 107.5 | 94.7 | 94.3 | 84.6 | 55.2 | 104.0 | 104.0 | top, current | yes |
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

