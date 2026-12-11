# Shortlist: paladin_protection_max_survival

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1a891af41423d7ed2141`, in 12m12s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.5% (below 8% hit), Defense 368.0 (below 440 Defense), miss+dodge+parry+block 45.4% (below uncrushable).

Final set: hit 7.5% (below 8% hit), Defense 368.0 (below 440 Defense), miss+dodge+parry+block 45.4% (below uncrushable).

Weights per point (the six largest):

- current: Crit 34.5884, Expertise 13.7886, Hit 11.2445, Parry 8.9775, Dodge 5.6417, Stamina 3.0627
- below 8% hit: Hit 51.5210, Expertise 42.5833, Crit 32.8624, Parry 6.9441, Dodge 3.4565, SpellPower 2.9255
- above 8% hit: Crit 34.7882, Expertise 31.9148, Hit 10.5151, Parry 7.9137, Block 6.7533, Dodge 5.7466
- below 440 Defense: Expertise 33.2172, Crit 31.3465, Parry 22.4939, Dodge 21.7006, Hit 17.3633, Block 12.3614
- above 440 Defense: Expertise 35.3091, Crit 31.6526, Parry 23.2388, Block 20.0102, Dodge 18.6618, Hit 16.2655
- below uncrushable: Expertise 38.1937, Crit 33.7337, Dodge 19.6716, Parry 17.7290, Hit 15.9924, SpellPower 2.9988
- above uncrushable: Expertise 42.1227, Crit 33.7935, Hit 17.2517, Dodge 16.8067, Parry 14.8389, SpellPower 3.0113

## head (41 of 2527 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 268.2 |  |  |  | 268.2 | 338.1 | 267.6 | 267.6 | 236.4 | 249.1 | 249.7 | top, guide |  |
| 2 | Judgement Crown (16955) | 318.6 |  |  |  | 318.6 | 303.7 | 320.1 | 298.7 | 255.9 | 271.2 | 266.0 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 3 | Vanguard Greathelm (279490) | 313.2 |  |  |  | 313.2 | 293.5 | 311.3 | 304.7 | 265.4 | 272.7 | 263.5 | top, current | yes |
| 4 | Justice Greathelm (280937) | 278.5 |  |  | 16.2 | 294.7 | 274.2 | 303.8 | 308.8 | 288.0 | 258.3 | 245.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Lionheart Helm (12640) | 231.9 |  |  |  | 231.9 | 300.4 | 230.7 | 224.8 | 198.4 | 211.0 | 211.2 | top, guide |  |
| 6 | Helm of the Empty Vessel (278432) | 282.0 |  |  |  | 282.0 | 269.4 | 288.1 | 276.3 | 234.9 | 240.1 | 231.9 | top |  |
| 7 | Soulforge Greathelm (226976) | 265.6 |  |  | 20.7 | 286.4 | 272.5 | 287.1 | 266.6 | 232.6 | 245.8 | 241.2 | top |  |
| 8 | Helm of the Unbreakable (278315) | 262.7 |  |  |  | 262.7 | 286.5 | 286.1 | 285.8 | 254.7 | 263.8 | 259.9 | top |  |
| 9 | Soulforge Faceguard (226989) | 259.9 |  |  | 20.7 | 280.7 | 264.1 | 279.8 | 267.8 | 229.3 | 236.4 | 228.2 | top, guide |  |
| 10 | Justice Crown (280930) | 262.6 |  |  | 13.2 | 275.9 | 262.3 | 276.3 | 258.1 | 220.8 | 233.6 | 228.7 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Crown of the Blackmaw (278960) | 265.3 |  |  |  | 265.3 | 246.6 | 263.0 | 257.0 | 219.9 | 227.2 | 218.4 | top |  |
| 12 | Helm of the Executioner (22411) | 217.1 |  |  |  | 217.1 | 263.8 | 214.7 | 209.2 | 172.5 | 181.4 | 177.6 | top, guide |  |
| 13 | Soulforge Crown (226981) | 231.8 |  |  | 20.7 | 252.6 | 240.3 | 253.8 | 233.3 | 201.0 | 212.0 | 207.9 | top |  |
| 14 | Enriched Thorium Helm (250597) | 251.5 |  |  |  | 251.5 | 234.4 | 249.0 | 248.6 | 218.8 | 223.5 | 215.7 | top, guide |  |
| 15 | Helm of the Murkwatch (278417) | 221.2 |  |  |  | 221.2 | 251.2 | 221.3 | 214.6 | 185.1 | 192.9 | 189.9 | top |  |
| 16 | Greathelm of the Colossus (278258) | 221.4 |  |  |  | 221.4 | 248.8 | 220.2 | 209.1 | 171.8 | 185.1 | 182.9 | top |  |
| 17 | Helm of Valor (16731) | 226.8 |  |  | 9.8 | 236.6 | 223.1 | 239.3 | 228.5 | 189.8 | 193.8 | 185.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Justice Headpiece (280936) | 228.2 |  |  | 6.7 | 235.0 | 222.3 | 235.6 | 216.7 | 179.0 | 189.0 | 184.0 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Grand Crusader's Helm (18718) | 227.4 |  |  |  | 227.4 | 214.4 | 226.7 | 211.8 | 178.1 | 189.3 | 184.9 | top, guide |  |
| 20 | Lightforge Helm (16727) | 201.3 |  |  | 22.1 | 223.4 | 212.5 | 226.6 | 214.5 | 180.1 | 184.8 | 178.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Outlaw's Collar (279253) | 216.7 |  |  |  | 216.7 | 206.8 | 225.4 | 224.2 | 197.5 | 191.6 | 182.1 | top |  |
| 22 | Blessed Plate Helm (250593) | 200.0 |  |  | 21.7 | 221.8 | 211.7 | 221.9 | 209.8 | 183.3 | 193.5 | 190.9 | top |  |
| 26 | Enchanted Thorium Helm (12620) | 210.8 |  |  |  | 210.8 | 193.1 | 207.0 | 208.8 | 180.3 | 182.7 | 173.3 | top, guide |  |
| 27 | Crown of the Crescent Hunt (278302) | 188.2 |  |  |  | 188.2 | 184.0 | 203.7 | 210.7 | 179.5 | 165.7 | 154.7 | top |  |
| 29 | Hyperion Helm of the Knight (10388, suffix 990577) | 208.5 |  |  |  | 208.5 | 195.6 | 207.6 | 193.0 | 160.0 | 169.5 | 164.6 | guide |  |
| 31 | The Black Helm (276071) | 206.0 |  |  |  | 206.0 | 188.9 | 202.3 | 202.8 | 174.5 | 177.4 | 168.5 | guide |  |
| 33 | Roostkeeper's Visage (278273) | 180.8 |  |  |  | 180.8 | 190.6 | 191.7 | 204.5 | 190.1 | 191.0 | 185.1 | top |  |
| 37 | Mask of the Dreadmother (278936) | 177.5 |  |  |  | 177.5 | 164.8 | 179.5 | 199.9 | 183.2 | 172.8 | 161.0 | top |  |
| 55 | Imperial Plate Helm (12427) | 170.0 |  |  | 12.7 | 182.7 | 171.3 | 181.6 | 168.6 | 139.8 | 148.1 | 143.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Beaststalker's Cap (16677) | 158.5 |  |  | 8.2 | 166.8 | 161.5 | 176.4 | 177.2 | 150.4 | 143.1 | 134.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 175.6 |  |  |  | 175.6 | 160.2 | 172.4 | 175.3 | 150.6 | 151.3 | 143.0 | guide |  |
| 62 | Savage Gladiator Helm (11729) | 168.0 |  |  |  | 168.0 | 158.9 | 172.3 | 169.1 | 141.2 | 139.6 | 132.0 | unvalued: set not in the sim |  |
| 64 | Coif of Elements (16667) | 148.2 |  |  | 21.8 | 170.0 | 163.5 | 171.3 | 160.2 | 139.7 | 146.1 | 143.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Shadowcraft Cap (16707) | 133.6 |  |  | 8.2 | 141.8 | 137.1 | 150.2 | 155.9 | 135.0 | 126.5 | 118.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Defias Enforcer's Mask (287019) | 116.0 |  |  |  | 116.0 | 137.6 | 133.1 | 128.3 | 115.0 | 120.7 | 121.3 | unvalued: set not in the sim |  |
| 118 | Dreadmist Mask (16698) | 104.4 |  |  | 21.0 | 125.4 | 121.7 | 126.7 | 120.3 | 108.5 | 111.7 | 109.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Wildheart Cowl (16720) | 84.5 |  |  | 26.2 | 110.7 | 107.2 | 111.7 | 105.0 | 93.5 | 96.8 | 94.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Magister's Crown (16686) | 80.8 |  |  | 21.0 | 101.8 | 100.1 | 103.8 | 97.7 | 88.9 | 91.5 | 89.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Devout Crown (16693) | 77.5 |  |  | 21.0 | 98.5 | 95.8 | 99.8 | 93.8 | 83.8 | 86.0 | 84.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Twilight Cultist Cowl (20408) | 12.9 |  |  |  | 12.9 | 12.1 | 12.9 | 11.5 | 8.8 | 9.6 | 9.4 | unvalued: set not in the sim |  |
| 228 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 90.9 |  |  |  | 90.9 | 128.2 | 95.4 | 107.2 | 95.8 | 93.9 | 94.3 | top |  |
| 2 | Great Bear's Mark (278323) | 81.8 |  |  |  | 81.8 | 103.9 | 97.4 | 106.3 | 104.1 | 105.2 | 104.7 | top, current | yes |
| 3 | King's Covenant (278495) | 82.4 |  |  |  | 82.4 | 105.8 | 83.3 | 86.0 | 82.5 | 85.5 | 86.6 | top |  |
| 4 | Gorget of Remorse (278475) | 74.2 |  |  |  | 74.2 | 104.3 | 81.7 | 83.9 | 77.0 | 80.6 | 80.9 | top |  |
| 5 | Skywarden Pendant (278298) | 64.8 |  |  |  | 64.8 | 104.2 | 69.8 | 82.8 | 73.8 | 66.3 | 63.3 | top |  |
| 6 | Orb of the Darkmoon (19426) | 99.5 |  |  |  | 99.5 | 95.3 | 99.4 | 97.1 | 88.8 | 92.2 | 90.8 | top, guide |  |
| 7 | Nacreous Shell Necklace (22403) | 60.3 |  |  |  | 60.3 | 98.9 | 60.0 | 64.8 | 59.3 | 60.4 | 60.8 | top, guide |  |
| 8 | Horn of Ve'han (275736) | 50.9 |  |  |  | 50.9 | 98.6 | 48.0 | 65.2 | 62.6 | 59.0 | 57.3 | top, guide |  |
| 9 | Oath of Elune (278538) | 77.4 |  |  |  | 77.4 | 68.0 | 74.9 | 97.9 | 89.2 | 88.2 | 80.6 | top |  |
| 10 | Amulet of the Darkmoon (19491) | 77.9 |  |  |  | 77.9 | 77.0 | 86.1 | 96.0 | 86.3 | 76.6 | 70.8 | top |  |
| 11 | Eskhandar's Collar (18205) | 83.1 |  |  |  | 83.1 | 75.7 | 82.6 | 92.9 | 83.0 | 86.7 | 81.9 | top |  |
| 12 | Everstaring Abomination Eye (284097) | 51.1 |  |  |  | 51.1 | 88.1 | 49.6 | 54.4 | 46.6 | 46.9 | 46.3 | top |  |
| 13 | Star of Mystaria (12103) | 36.7 |  |  |  | 36.7 | 87.9 | 35.9 | 43.1 | 38.2 | 38.1 | 38.7 | top |  |
| 14 | Whisperchain Amulet (278453) | 86.1 |  |  |  | 86.1 | 81.5 | 86.0 | 80.8 | 75.1 | 78.5 | 77.2 | top |  |
| 15 | Emberfury Talisman (12929) | 82.8 |  |  |  | 82.8 | 78.6 | 84.2 | 83.2 | 75.2 | 78.4 | 78.6 | top |  |
| 16 | Beads of Ogre Might (22150) | 45.1 |  |  |  | 45.1 | 83.2 | 44.1 | 49.7 | 45.1 | 45.5 | 45.7 | top |  |
| 17 | Riptide Pendant (278933) | 83.0 |  |  |  | 83.0 | 77.8 | 82.3 | 77.4 | 71.9 | 75.8 | 74.2 | top |  |
| 18 | Shockseed Amulet (278546) | 77.2 |  |  |  | 77.2 | 72.9 | 76.0 | 70.0 | 63.5 | 68.1 | 66.8 | top |  |
| 19 | Artifact Seeker's Pendant (277202) | 69.3 |  |  |  | 69.3 | 66.2 | 72.1 | 74.8 | 65.4 | 62.3 | 58.3 | top |  |
| 20 | Scout's Medallion (19534) | 57.1 |  |  |  | 57.1 | 56.5 | 63.7 | 71.1 | 62.8 | 54.3 | 49.7 | top |  |
| 21 | Pendant of Celerity (22340) | 28.9 |  |  |  | 28.9 | 70.4 | 33.0 | 45.8 | 42.5 | 36.4 | 35.5 | top |  |
| 22 | Lady Maye's Pendant (14558) | 65.3 |  |  |  | 65.3 | 63.6 | 66.4 | 62.9 | 56.8 | 58.6 | 57.3 | top |  |
| 23 | Museum Keeper's Chain (281636) | 64.4 |  |  |  | 64.4 | 62.0 | 64.9 | 62.2 | 55.9 | 57.7 | 56.4 | top |  |
| 24 | Evil Eye Pendant (18381) | 34.4 |  |  |  | 34.4 | 33.4 | 39.7 | 62.5 | 64.7 | 50.8 | 44.8 | top |  |
| 25 | Prismatic Pendant of the Defender (12048, suffix 990423) | 59.2 |  |  |  | 59.2 | 54.1 | 57.6 | 63.4 | 59.7 | 58.1 | 54.9 | top |  |
| 25 | Prismatic Pendant of the Knight (12048, suffix 990418) | 64.3 |  |  |  | 64.3 | 60.4 | 63.5 | 61.6 | 54.4 | 56.4 | 54.6 | top |  |
| 26 | Beads of Ogre Mojo (22149) | 61.4 |  |  |  | 61.4 | 59.8 | 62.2 | 59.8 | 54.9 | 56.8 | 55.9 | top, guide |  |
| 28 | Archlight Talisman (15856) | 61.3 |  |  |  | 61.3 | 59.3 | 61.9 | 59.5 | 54.1 | 56.0 | 55.0 | top, guide |  |
| 29 | Talisman of Evasion (13177) | 26.6 |  |  |  | 26.6 | 22.9 | 28.8 | 61.4 | 61.4 | 53.3 | 46.3 | top, guide |  |
| 30 | Conqueror's Pendant (270126) | 61.0 |  |  |  | 61.0 | 58.9 | 61.4 | 59.4 | 54.4 | 56.3 | 55.5 | top |  |
| 36 | Verek's Collar (11755) | 38.7 |  |  |  | 38.7 | 33.0 | 37.4 | 58.2 | 53.7 | 53.4 | 48.2 | guide |  |
| 48 | Medallion of Grand Marshal Morris (13091) | 32.8 |  |  |  | 32.8 | 26.8 | 29.6 | 48.3 | 52.5 | 45.5 | 40.6 | guide |  |
| 51 | Drakefire Amulet (16309) | 42.9 |  |  |  | 42.9 | 40.3 | 45.6 | 52.2 | 39.6 | 40.2 | 41.3 | guide |  |
| 79 | Lei of Lilies (1315) | 30.6 |  |  |  | 30.6 | 28.1 | 30.1 | 28.5 | 23.4 | 23.8 | 22.4 | unvalued: unmodelled use |  |
| 87 | Lady Alizabeth's Pendant (13002) | 24.5 |  |  |  | 24.5 | 22.5 | 24.1 | 22.8 | 18.7 | 19.0 | 17.9 | guide |  |

## shoulder (41 of 2195 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Spaulders (280929) | 217.5 |  |  | 13.2 | 230.7 | 259.6 | 230.1 | 221.4 | 188.6 | 198.8 | 196.1 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Thundercrest Pauldrons (278297) | 231.9 |  |  |  | 231.9 | 257.6 | 232.8 | 244.5 | 214.0 | 212.9 | 204.3 | top, current | yes |
| 3 | Darkspear Mantle (272107) | 257.2 |  |  |  | 257.2 | 241.5 | 256.7 | 236.5 | 199.7 | 211.2 | 206.0 | top |  |
| 4 | Defiler's Plate Spaulders (20212) | 229.1 |  |  | 14.0 | 243.0 | 231.7 | 249.9 | 244.5 | 206.3 | 205.9 | 197.0 | top |  |
| 5 | Darkspear Spaulders (272108) | 246.9 |  |  |  | 246.9 | 230.4 | 245.6 | 225.3 | 187.8 | 199.3 | 193.2 | top |  |
| 6 | Justice Spaulders (273910) | 200.7 |  |  | 13.2 | 213.9 | 239.6 | 213.3 | 205.1 | 174.8 | 184.3 | 181.7 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Pauldrons of Zin-Azshari (278526) | 236.7 |  |  |  | 236.7 | 224.7 | 237.2 | 221.1 | 188.2 | 200.1 | 196.0 | top |  |
| 8 | Justice Pauldrons (280942) | 217.9 |  |  | 16.2 | 234.1 | 219.8 | 233.1 | 225.5 | 194.0 | 199.5 | 192.6 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 9 | Soulforge Spaulders (226969) | 189.9 |  |  | 20.7 | 210.6 | 229.7 | 229.2 | 216.1 | 189.9 | 201.6 | 202.0 | top, guide |  |
| 10 | Drake Root Pauldrons (278394) | 217.4 |  |  |  | 217.4 | 205.5 | 222.8 | 228.6 | 194.0 | 190.2 | 180.1 | top |  |
| 11 | Justice Epaulets (280935) | 219.1 |  |  | 6.7 | 225.9 | 213.1 | 226.3 | 206.6 | 174.4 | 185.0 | 180.8 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 12 | Lightforge Spaulders (16729) | 174.3 |  |  | 22.1 | 196.4 | 223.6 | 198.1 | 193.3 | 163.5 | 167.7 | 163.7 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Defiler's Lamellar Spaulders (20184) | 214.7 |  |  |  | 214.7 | 205.4 | 222.6 | 217.0 | 181.6 | 181.0 | 172.8 | top |  |
| 14 | Justice Pauldrons (273918) | 203.4 |  |  | 16.2 | 219.6 | 206.1 | 218.5 | 212.3 | 183.5 | 188.4 | 182.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 15 | Soulforge Pauldrons (226987) | 194.1 |  |  | 20.7 | 214.8 | 200.6 | 219.2 | 218.9 | 199.0 | 185.7 | 177.2 | top, guide |  |
| 16 | Pauldrons of the Hollow God (278431) | 164.5 |  |  |  | 164.5 | 218.0 | 164.6 | 163.2 | 139.7 | 145.3 | 144.0 | top |  |
| 17 | Justice Epaulets (273914) | 201.7 |  |  | 6.7 | 208.5 | 196.7 | 208.9 | 190.6 | 161.2 | 171.0 | 167.3 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 18 | Stockade Pauldrons (14552) | 205.1 |  |  |  | 205.1 | 189.0 | 201.8 | 207.3 | 183.5 | 184.5 | 176.1 | top, guide |  |
| 19 | Darkspear Epaulets (272106) | 182.9 |  |  |  | 182.9 | 177.5 | 195.6 | 199.2 | 174.3 | 164.9 | 156.3 | top |  |
| 20 | Patient Terror Pauldrons (278425) | 196.6 |  |  |  | 196.6 | 185.3 | 197.2 | 180.0 | 146.2 | 154.9 | 150.3 | top |  |
| 21 | Spaulders of Valor (16733) | 183.7 |  |  | 9.8 | 193.6 | 181.9 | 195.8 | 195.7 | 167.8 | 167.4 | 159.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Ebonsteel Spaulders (12557) | 187.7 |  |  |  | 187.7 | 177.2 | 191.3 | 181.8 | 148.0 | 151.1 | 144.8 | top, guide |  |
| 23 | Spaulders of the King's Hunt (278410) | 156.2 |  |  |  | 156.2 | 190.9 | 162.5 | 166.4 | 140.2 | 136.3 | 130.8 | top |  |
| 24 | Slamshot Shoulders (13166) | 176.5 |  |  |  | 176.5 | 184.9 | 175.3 | 164.6 | 133.4 | 140.4 | 136.3 | guide |  |
| 25 | Soulforge Epaulets (226979) | 162.6 |  |  | 20.7 | 183.4 | 174.4 | 184.2 | 169.3 | 141.2 | 148.9 | 145.4 | set partner |  |
| 26 | Defiler's Chain Pauldrons (20158) | 155.9 |  |  | 14.0 | 169.8 | 165.2 | 179.9 | 180.4 | 154.0 | 146.8 | 138.8 | top |  |
| 34 | Blessed Plate Pauldrons (250586) | 149.5 |  |  | 21.7 | 171.2 | 163.3 | 171.3 | 161.3 | 139.9 | 147.3 | 145.0 | set partner |  |
| 40 | Bile-etched Spaulders (18384) | 161.9 |  |  |  | 161.9 | 149.7 | 159.9 | 160.4 | 139.7 | 142.8 | 136.5 | guide |  |
| 43 | Warder's Pauldrons (250578) | 154.8 |  |  |  | 154.8 | 141.9 | 151.8 | 160.7 | 144.9 | 144.0 | 137.0 | guide |  |
| 48 | Savage Gladiator Shoulders (277117) | 127.3 |  |  |  | 127.3 | 159.5 | 125.5 | 124.1 | 103.6 | 108.3 | 106.1 | unvalued: set not in the sim |  |
| 71 | Imperial Plate Shoulders (12428) | 127.9 |  |  | 12.7 | 140.6 | 132.1 | 139.9 | 129.6 | 107.3 | 113.8 | 110.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 74 | Beaststalker's Mantle (16679) | 126.6 |  |  | 8.2 | 134.8 | 129.0 | 139.8 | 137.0 | 114.8 | 112.3 | 106.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Pauldrons of Elements (16669) | 106.8 |  |  | 21.8 | 128.6 | 122.5 | 128.1 | 118.7 | 100.1 | 105.9 | 103.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Shadowcraft Spaulders (16708) | 94.6 |  |  | 8.2 | 102.9 | 109.8 | 112.8 | 123.1 | 108.1 | 97.0 | 90.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Stormshroud Shoulders (15058) | 102.8 |  |  | 2.2 | 105.0 | 96.4 | 104.7 | 112.4 | 98.2 | 103.4 | 98.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 113 | Dreadmist Mantle (16701) | 90.2 |  |  | 21.0 | 111.2 | 107.4 | 111.9 | 106.6 | 95.8 | 98.5 | 96.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Wildheart Spaulders (16718) | 76.1 |  |  | 26.2 | 102.3 | 99.4 | 103.4 | 97.3 | 86.9 | 89.7 | 88.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Defias Enforcer's Shoulderpads (276741) | 95.1 |  |  |  | 95.1 | 89.0 | 94.7 | 88.2 | 76.8 | 80.3 | 78.1 | unvalued: set not in the sim |  |
| 162 | Magister's Mantle (16689) | 57.4 |  |  | 21.0 | 78.4 | 77.4 | 80.0 | 75.4 | 69.2 | 71.1 | 70.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Devout Mantle (16695) | 39.2 |  |  | 21.0 | 60.2 | 59.9 | 61.7 | 57.7 | 52.9 | 54.3 | 53.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 11.9 |  |  |  | 11.9 | 11.1 | 11.9 | 10.6 | 8.1 | 8.9 | 8.6 | unvalued: set not in the sim |  |

## back (31 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 108.0 |  |  |  | 108.0 | 148.8 | 107.8 | 111.3 | 100.9 | 103.9 | 103.9 | top, current | yes |
| 2 | Eskhandar's Pelt (18204) | 102.0 |  |  |  | 102.0 | 136.1 | 100.7 | 100.6 | 90.0 | 93.1 | 92.0 | top |  |
| 3 | Cloak of the Unerring (278412) | 91.1 |  |  |  | 91.1 | 127.5 | 92.7 | 100.8 | 89.2 | 87.6 | 85.1 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 91.6 |  |  |  | 91.6 | 112.3 | 106.7 | 118.4 | 115.7 | 115.8 | 114.4 | top |  |
| 5 | Omenfur Pelt (278962) | 96.6 |  |  |  | 96.6 | 114.4 | 104.0 | 114.6 | 99.8 | 90.4 | 84.6 | top |  |
| 6 | Stalwart Cloak (272415) | 78.8 |  |  |  | 78.8 | 113.9 | 77.3 | 79.3 | 65.8 | 67.7 | 66.6 | top, guide |  |
| 7 | Arcanoweave Cloak (272411) | 69.2 |  |  |  | 69.2 | 108.5 | 69.5 | 74.2 | 69.4 | 71.8 | 73.1 | top, guide |  |
| 8 | Drape of the Black Thorn (278215) | 107.2 |  |  |  | 107.2 | 100.1 | 106.5 | 99.0 | 88.0 | 91.7 | 89.0 | top |  |
| 9 | Sapphiron Drape (17078) | 103.9 |  |  |  | 103.9 | 100.0 | 104.8 | 99.1 | 90.9 | 94.9 | 93.7 | top |  |
| 10 | Shifting Cloak (18511) | 70.0 |  |  |  | 70.0 | 67.3 | 77.8 | 101.6 | 88.7 | 80.7 | 72.8 | top, guide |  |
| 11 | Howler's Furs (272414) | 59.7 |  |  |  | 59.7 | 96.8 | 58.6 | 63.0 | 55.9 | 57.0 | 57.0 | top |  |
| 12 | Fel Cape (279269) | 93.8 |  |  |  | 93.8 | 87.4 | 93.2 | 86.0 | 76.0 | 79.4 | 77.0 | top, guide |  |
| 13 | Shroud of Bygone Thrones (278514) | 82.5 |  |  |  | 82.5 | 80.3 | 87.6 | 90.3 | 79.4 | 75.1 | 70.6 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 85.1 |  |  |  | 85.1 | 80.9 | 88.0 | 88.7 | 75.5 | 73.3 | 69.1 | top |  |
| 15 | Regal Direhorn Drape (280045) | 88.1 |  |  |  | 88.1 | 83.7 | 87.8 | 84.7 | 75.8 | 78.6 | 77.1 | top, guide |  |
| 16 | Decayer's Drape (278270) | 50.4 |  |  |  | 50.4 | 87.7 | 46.0 | 51.3 | 43.0 | 48.5 | 49.6 | top |  |
| 17 | Chromatic Cloak (18509) | 84.9 |  |  |  | 84.9 | 79.9 | 87.2 | 87.6 | 74.8 | 78.0 | 78.4 | top |  |
| 18 | Regent's Veil (278550) | 85.6 |  |  |  | 85.6 | 77.7 | 83.2 | 86.9 | 77.3 | 76.6 | 71.8 | top |  |
| 19 | Frostwolf Advisor's Cloak (19085) | 84.4 |  |  |  | 84.4 | 80.1 | 84.1 | 81.0 | 71.9 | 74.7 | 73.2 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 64.4 |  |  |  | 64.4 | 80.1 | 63.4 | 62.7 | 51.5 | 53.1 | 51.6 | top, guide |  |
| 21 | Shadow Prowler's Cloak (22269) | 65.0 |  |  |  | 65.0 | 64.2 | 72.2 | 79.3 | 69.4 | 60.9 | 56.0 | top |  |
| 22 | Predator's Shroud (287044) | 73.3 |  |  |  | 73.3 | 70.1 | 76.9 | 79.0 | 68.1 | 64.1 | 60.0 | top |  |
| 23 | Hide of the Wild (18510) | 77.1 |  |  |  | 77.1 | 74.4 | 77.8 | 74.2 | 66.6 | 69.3 | 68.1 | top |  |
| 24 | Nightfall Drape (12465) | 77.6 |  |  |  | 77.6 | 73.0 | 77.0 | 73.7 | 63.9 | 66.1 | 64.1 | top |  |
| 25 | Phantom Commander Cloak (278259) | 54.3 |  |  |  | 54.3 | 56.2 | 64.8 | 76.9 | 70.0 | 57.8 | 52.9 | top |  |
| 26 | The Emperor's New Cape (11930) | 71.9 |  |  |  | 71.9 | 68.4 | 74.9 | 76.2 | 64.4 | 60.9 | 56.7 | top |  |
| 27 | Phantasmal Cloak (18689) | 72.4 |  |  |  | 72.4 | 67.4 | 71.5 | 67.5 | 56.6 | 59.7 | 57.5 | top |  |
| 29 | Shroud of Vitality (278317) | 71.3 |  |  |  | 71.3 | 68.4 | 71.7 | 68.3 | 60.8 | 63.3 | 62.1 | top |  |
| 30 | Redoubt Cloak (18495) | 63.1 |  |  |  | 63.1 | 55.8 | 60.4 | 70.8 | 66.7 | 62.8 | 57.7 | top, guide |  |
| 40 | Bloodmoon Cloak (12967) | 64.7 |  |  |  | 64.7 | 58.6 | 62.9 | 65.1 | 56.9 | 56.0 | 52.2 | guide |  |
| 46 | Horseman's Unyielding Shroud (284100) | 62.8 |  |  |  | 62.8 | 58.5 | 62.2 | 59.0 | 50.5 | 52.1 | 50.0 | unvalued: set not in the sim |  |

## chest (41 of 3256 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Convergence Plate (278500) | 368.4 |  |  |  | 368.4 | 351.4 | 374.4 | 356.9 | 302.9 | 313.1 | 303.8 | top, current | yes |
| 2 | Justice Breastplate (280928) | 300.2 |  |  | 13.2 | 313.4 | 340.7 | 340.7 | 321.2 | 280.2 | 298.2 | 298.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Soulforge Chestguards (226992) | 294.5 |  |  | 20.7 | 315.3 | 332.2 | 336.2 | 325.4 | 286.8 | 298.1 | 294.4 | top, guide |  |
| 4 | Soulforge Breastplate (226973) | 303.9 |  |  | 20.7 | 324.7 | 308.9 | 325.6 | 302.0 | 262.2 | 277.5 | 272.4 | top |  |
| 5 | Justice Chestguard (280941) | 291.9 |  |  | 16.2 | 308.1 | 286.0 | 317.1 | 319.1 | 293.0 | 264.4 | 251.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Dynastic Breastplate (279486) | 318.5 |  |  |  | 318.5 | 297.8 | 317.1 | 290.9 | 245.2 | 261.3 | 254.3 | top |  |
| 7 | Ironoak Breastplate (278207) | 313.3 |  |  |  | 313.3 | 287.9 | 308.7 | 304.6 | 257.0 | 263.0 | 250.7 | top |  |
| 8 | Breastplate of the Chromatic Flight (12895) | 296.0 |  |  |  | 296.0 | 278.0 | 302.1 | 308.2 | 260.0 | 259.0 | 248.2 | top, guide |  |
| 9 | Justice Tunic (280934) | 285.3 |  |  | 6.7 | 292.0 | 276.2 | 293.1 | 267.6 | 225.1 | 238.7 | 233.3 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 10 | Ritualforged Breastplate (280210) | 273.1 |  |  |  | 273.1 | 262.2 | 281.3 | 279.7 | 244.1 | 243.9 | 235.3 | top |  |
| 11 | Warplate of Burden (278452) | 262.0 |  |  |  | 262.0 | 251.1 | 271.4 | 263.4 | 226.7 | 229.4 | 221.7 | top |  |
| 12 | Soulforge Embrace (226984) | 247.8 |  |  | 20.7 | 268.5 | 254.4 | 269.2 | 248.1 | 206.4 | 217.4 | 211.7 | top |  |
| 13 | Enriched Thorium Breastplate (250595) | 261.1 |  |  |  | 261.1 | 241.7 | 258.0 | 256.6 | 221.8 | 226.2 | 216.9 | top, guide |  |
| 14 | Breastplate of Valor (16730) | 246.1 |  |  | 9.8 | 256.0 | 241.6 | 259.5 | 246.7 | 203.8 | 208.7 | 200.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Lightforge Breastplate (16726) | 235.3 |  |  | 22.1 | 257.4 | 243.1 | 257.6 | 236.2 | 197.5 | 209.0 | 203.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Breastplate of the Drowned Moon (278931) | 255.7 |  |  |  | 255.7 | 243.8 | 257.2 | 239.6 | 207.6 | 218.2 | 213.8 | top |  |
| 17 | Onyxia Scale Breastplate (15141) | 246.2 |  |  |  | 246.2 | 235.6 | 255.6 | 250.5 | 212.1 | 214.3 | 208.4 | top |  |
| 18 | Ornate Adamantium Breastplate (15413) | 254.0 |  |  |  | 254.0 | 233.3 | 250.3 | 248.6 | 210.9 | 215.4 | 205.4 | top, guide |  |
| 19 | Cuirass of the Broken Oath (278275) | 240.6 |  |  |  | 240.6 | 232.0 | 253.4 | 250.8 | 215.9 | 208.8 | 198.3 | top |  |
| 20 | General's Ceremonial Plate (12970) | 253.0 |  |  |  | 253.0 | 235.2 | 251.8 | 229.2 | 180.4 | 191.5 | 184.5 | top |  |
| 21 | Energized Chestplate (18312) | 251.3 |  |  |  | 251.3 | 237.4 | 251.5 | 232.9 | 194.4 | 206.2 | 201.0 | top, guide |  |
| 22 | Silithid Queen's Husk (286590) | 247.8 |  |  |  | 247.8 | 231.7 | 247.3 | 225.5 | 187.1 | 198.5 | 192.9 | top |  |
| 23 | Plate of the Shaman King (13168) | 245.8 |  |  |  | 245.8 | 233.0 | 246.5 | 228.2 | 191.6 | 203.6 | 199.1 | top |  |
| 25 | Enchanted Thorium Breastplate (12618) | 240.7 |  |  |  | 240.7 | 221.0 | 236.9 | 235.6 | 201.0 | 205.0 | 195.1 | top, guide |  |
| 29 | Burnished Pridescales (280073) | 212.5 |  |  |  | 212.5 | 239.4 | 210.9 | 200.7 | 163.7 | 173.8 | 170.1 | top |  |
| 30 | Kromcrush's Chestplate (18503) | 239.4 |  |  |  | 239.4 | 220.0 | 235.8 | 235.7 | 202.0 | 206.7 | 197.4 | top |  |
| 31 | Savage Gladiator Chain (11726) | 229.1 |  |  |  | 229.1 | 217.9 | 234.9 | 227.0 | 198.8 | 200.8 | 193.6 | unvalued: set not in the sim |  |
| 34 | Blessed Plate Chest (250594) | 209.2 |  |  | 21.7 | 231.0 | 219.2 | 230.6 | 216.0 | 184.9 | 196.3 | 192.7 | set partner |  |
| 50 | Deathbone Chestplate (14624) | 199.7 |  |  | 3.9 | 203.5 | 185.0 | 199.2 | 214.6 | 193.1 | 189.3 | 178.0 | guide |  |
| 51 | Vest of Elements (16666) | 187.4 |  |  | 21.8 | 209.3 | 201.3 | 209.9 | 197.3 | 172.4 | 181.8 | 179.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Imperial Plate Chest (12422) | 193.4 |  |  | 12.7 | 206.1 | 193.1 | 205.0 | 189.4 | 155.7 | 165.5 | 160.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Beaststalker's Tunic (16674) | 173.9 |  |  | 8.2 | 182.2 | 176.5 | 192.3 | 192.8 | 164.3 | 158.0 | 149.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Shadowcraft Tunic (16721) | 130.7 |  |  | 8.2 | 138.9 | 168.9 | 150.2 | 165.2 | 144.5 | 131.7 | 124.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Chest (287020) | 123.6 |  |  |  | 123.6 | 120.6 | 133.2 | 141.3 | 123.6 | 114.5 | 107.3 | unvalued: set not in the sim |  |
| 171 | Wildheart Vest (16706) | 89.6 |  |  | 26.2 | 115.8 | 111.6 | 116.8 | 108.8 | 94.7 | 97.9 | 95.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Stormshroud Armor (15056) | 108.2 |  |  | 2.2 | 110.4 | 102.7 | 111.0 | 116.3 | 107.0 | 114.2 | 110.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 191 | Magister's Robes (16688) | 84.2 |  |  | 21.0 | 105.2 | 103.3 | 107.2 | 100.9 | 91.7 | 94.6 | 93.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Dragonscale Breastplate (8367) | 104.7 |  |  |  | 104.7 | 97.5 | 106.7 | 105.5 | 80.3 | 84.7 | 84.4 | unvalued: unmodelled use |  |
| 203 | Dreadmist Robe (16700) | 83.3 |  |  | 21.0 | 104.3 | 99.7 | 103.4 | 96.7 | 82.7 | 86.7 | 84.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Devout Robe (16690) | 81.2 |  |  | 21.0 | 102.2 | 99.3 | 103.5 | 97.1 | 86.3 | 88.8 | 86.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 294 | Twilight Cultist Robe (20407) | 15.8 |  |  |  | 15.8 | 14.8 | 15.8 | 14.0 | 10.8 | 11.8 | 11.5 | unvalued: set not in the sim |  |

## wrist (42 of 1964 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 203.4 |  |  |  | 203.4 | 227.2 | 201.1 | 205.5 | 181.7 | 185.7 | 181.4 | top, current | yes |
| 2 | Bearclaw Bracers (278322) | 161.4 |  |  |  | 161.4 | 151.0 | 160.6 | 147.7 | 126.5 | 134.7 | 131.2 | top |  |
| 3 | Vambraces of Echoing Stone (279494) | 159.8 |  |  |  | 159.8 | 152.6 | 160.8 | 149.4 | 133.6 | 140.8 | 138.7 | top |  |
| 4 | Soulforge Wristguards (226985) | 131.7 |  |  | 20.7 | 152.4 | 143.6 | 151.6 | 147.4 | 128.5 | 131.4 | 126.9 | top, guide |  |
| 5 | Soulforge Bracers (226970) | 131.3 |  |  | 20.7 | 152.0 | 145.2 | 152.3 | 143.0 | 124.0 | 130.2 | 127.6 | top, guide |  |
| 6 | Vambraces of Bound Spirit (278445) | 145.3 |  |  |  | 145.3 | 132.6 | 142.3 | 151.7 | 132.1 | 130.5 | 122.7 | top |  |
| 7 | Berserker Bracers (19578) | 139.9 |  |  |  | 139.9 | 132.6 | 142.8 | 138.7 | 116.7 | 118.5 | 113.6 | top |  |
| 8 | Battleborn Armbraces (12936) | 104.6 |  |  |  | 104.6 | 139.4 | 104.2 | 101.1 | 88.1 | 93.5 | 93.8 | top |  |
| 9 | Gargantuan Wristguards (280010) | 111.8 |  |  |  | 111.8 | 137.2 | 110.8 | 107.9 | 89.3 | 93.5 | 91.8 | top, guide |  |
| 10 | Spike Crested Bracers (280061) | 107.2 |  |  |  | 107.2 | 137.0 | 106.2 | 104.4 | 86.8 | 90.7 | 89.4 | top, guide |  |
| 11 | Deepwell Armguards (278657) | 133.5 |  |  |  | 133.5 | 126.3 | 133.9 | 123.3 | 102.2 | 107.9 | 104.9 | top |  |
| 12 | Stormroot Bindings (278213) | 131.1 |  |  |  | 131.1 | 124.5 | 130.9 | 124.8 | 109.1 | 114.5 | 112.7 | top |  |
| 13 | Vigorsteel Vambraces (13951) | 125.7 |  |  |  | 125.7 | 130.8 | 128.1 | 125.2 | 102.6 | 102.7 | 98.1 | top, guide |  |
| 14 | Snowdrift Bindings (278321) | 128.7 |  |  |  | 128.7 | 121.6 | 129.0 | 119.0 | 101.8 | 106.6 | 103.5 | top |  |
| 15 | Lightforge Bracers (16722) | 104.5 |  |  | 22.1 | 126.5 | 121.3 | 128.8 | 123.7 | 106.3 | 107.8 | 104.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Kindred Bands (278499) | 114.3 |  |  |  | 114.3 | 112.3 | 124.1 | 127.4 | 108.7 | 100.5 | 94.0 | top |  |
| 17 | Bracers of Royal Authority (278549) | 126.8 |  |  |  | 126.8 | 118.6 | 125.9 | 117.1 | 97.3 | 104.1 | 101.0 | top |  |
| 18 | Soulforge Bindings (226977) | 103.9 |  |  | 20.7 | 124.6 | 119.1 | 125.2 | 116.2 | 99.0 | 103.8 | 101.7 | top |  |
| 19 | Vambraces of the Sadist (13400) | 124.7 |  |  |  | 124.7 | 117.0 | 124.5 | 113.6 | 97.9 | 104.5 | 102.2 | top |  |
| 20 | Dreamsap Wristguards (278542) | 87.1 |  |  |  | 87.1 | 124.5 | 87.1 | 89.7 | 80.1 | 82.7 | 82.8 | top |  |
| 21 | Astral Bindings (278300) | 102.3 |  |  |  | 102.3 | 119.7 | 116.1 | 124.2 | 118.0 | 118.3 | 116.6 | top |  |
| 22 | Bracers of Valor (16735) | 113.4 |  |  | 9.8 | 123.3 | 115.4 | 123.3 | 120.9 | 103.3 | 104.7 | 100.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Dawnbloom Bracers (278545) | 122.3 |  |  |  | 122.3 | 116.0 | 123.2 | 112.3 | 92.1 | 97.4 | 94.5 | top |  |
| 24 | Berserker Bracers (19580) | 119.5 |  |  |  | 119.5 | 113.3 | 122.0 | 118.7 | 100.1 | 101.6 | 97.4 | top |  |
| 25 | Emberplate Armguards of the Monkey (11767, suffix 611) | 109.9 |  |  |  | 109.9 | 105.2 | 116.5 | 120.4 | 97.0 | 94.9 | 92.1 | top |  |
| 26 | Time-Forgotten Bindings (287041) | 82.8 |  |  |  | 82.8 | 117.8 | 81.4 | 82.7 | 68.4 | 70.6 | 69.4 | top |  |
| 27 | Scarlet Forgemaster's Bindings (284091) | 112.9 |  |  |  | 112.9 | 107.7 | 117.7 | 115.9 | 95.5 | 93.1 | 88.1 | top |  |
| 28 | Warder's Wristguards (250583) | 111.0 |  |  |  | 111.0 | 101.4 | 108.5 | 117.1 | 107.1 | 105.5 | 100.0 | top, guide |  |
| 29 | Justicar's Wristguards (250585) | 115.9 |  |  |  | 115.9 | 109.7 | 115.7 | 108.9 | 93.3 | 98.7 | 96.7 | top |  |
| 30 | Blessed Plate Bracers (250590) | 93.9 |  |  | 21.7 | 115.6 | 110.0 | 115.2 | 108.9 | 94.8 | 99.7 | 97.7 | top, guide |  |
| 34 | Black Steel Bindings (22205) | 110.1 |  |  |  | 110.1 | 104.4 | 112.8 | 109.5 | 91.3 | 92.0 | 87.8 | guide |  |
| 37 | Blackmist Armguards (12966) | 73.7 |  |  |  | 73.7 | 109.3 | 72.1 | 75.2 | 63.9 | 65.7 | 64.7 | guide |  |
| 43 | Gordok Bracers of Power (18533) | 103.4 |  |  |  | 103.4 | 96.8 | 102.7 | 95.2 | 78.7 | 84.4 | 82.0 | guide |  |
| 47 | Bindings of Elements (16671) | 70.8 |  |  | 21.8 | 92.6 | 101.4 | 92.8 | 89.6 | 79.0 | 81.6 | 80.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Beaststalker's Bindings (16681) | 81.3 |  |  | 8.2 | 89.5 | 87.5 | 96.3 | 100.7 | 87.0 | 80.4 | 75.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Bracers (12425) | 82.9 |  |  | 12.7 | 95.6 | 90.0 | 95.0 | 88.7 | 74.7 | 78.8 | 76.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Iron-Wrought Cuffs (287023) | 83.5 |  |  |  | 83.5 | 75.0 | 81.0 | 89.9 | 81.8 | 79.4 | 74.2 | guide |  |
| 85 | Shadowcraft Bracers (16710) | 62.5 |  |  | 8.2 | 70.7 | 69.9 | 77.5 | 83.8 | 73.9 | 66.2 | 61.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Bracers (16703) | 53.7 |  |  | 21.0 | 74.8 | 72.4 | 75.2 | 71.7 | 64.7 | 66.2 | 64.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Devout Bracers (16697) | 41.3 |  |  | 21.0 | 62.3 | 60.5 | 62.6 | 59.9 | 54.5 | 55.8 | 54.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Bracers (16714) | 31.7 |  |  | 26.2 | 57.9 | 57.7 | 59.0 | 56.0 | 52.8 | 54.5 | 54.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Magister's Bindings (16683) | 28.0 |  |  | 21.0 | 49.0 | 48.0 | 48.7 | 46.1 | 41.5 | 43.5 | 42.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 2327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Gauntlets (280925) | 215.8 |  |  | 13.2 | 229.0 | 258.1 | 228.3 | 220.9 | 189.8 | 199.1 | 196.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Justice Gauntlets (273909) | 197.1 |  |  | 13.2 | 210.3 | 236.4 | 209.7 | 202.9 | 174.4 | 183.0 | 180.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Justice Handguards (280938) | 219.7 |  |  | 16.2 | 236.0 | 222.7 | 235.1 | 229.8 | 202.1 | 207.6 | 201.4 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 4 | Huntmaster's Gauntlets (278277) | 224.9 |  |  |  | 224.9 | 215.0 | 229.7 | 221.7 | 190.1 | 194.4 | 188.1 | top |  |
| 5 | Great-Horn Gauntlets (278537) | 198.6 |  |  |  | 198.6 | 226.2 | 196.5 | 189.6 | 157.3 | 165.9 | 162.0 | top |  |
| 6 | Justice Handguards (273917) | 203.6 |  |  | 16.2 | 219.9 | 207.3 | 218.9 | 214.7 | 189.2 | 193.9 | 188.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Suffocating Gauntlets (278418) | 200.7 |  |  |  | 200.7 | 181.7 | 207.8 | 218.6 | 206.8 | 174.5 | 162.0 | top |  |
| 8 | Venomclasp Gauntlets (278938) | 214.0 |  |  |  | 214.0 | 201.1 | 213.7 | 196.6 | 167.0 | 176.9 | 172.8 | top |  |
| 9 | Thunderwake Handguards (278510) | 180.7 |  |  |  | 180.7 | 212.9 | 180.7 | 177.0 | 153.6 | 159.8 | 157.8 | top |  |
| 10 | Soulforge Gauntlets (226975) | 185.8 |  |  | 20.7 | 206.5 | 196.8 | 207.2 | 192.1 | 169.4 | 178.9 | 176.0 | top, guide |  |
| 11 | Soulforge Handguards (226990) | 176.1 |  |  | 20.7 | 196.9 | 184.4 | 195.2 | 204.0 | 183.1 | 182.1 | 174.4 | top, guide |  |
| 12 | Raider Gauntlets (272095) | 196.6 |  |  |  | 196.6 | 186.4 | 200.6 | 194.6 | 163.7 | 166.5 | 159.7 | top |  |
| 13 | Stronghold Gauntlets (12639) | 189.0 |  |  |  | 189.0 | 175.0 | 187.4 | 185.5 | 158.7 | 161.6 | 154.6 | top, guide |  |
| 14 | Heavy Thorium Gauntlets (279264) | 179.6 |  |  |  | 179.6 | 163.5 | 175.2 | 186.3 | 168.1 | 167.9 | 159.0 | top, guide |  |
| 15 | Starbreaker Gauntlets (278496) | 185.2 |  |  |  | 185.2 | 173.2 | 183.9 | 170.9 | 147.7 | 156.8 | 152.5 | top |  |
| 16 | Chillhowl's Dominion (279493) | 184.7 |  |  |  | 184.7 | 170.6 | 182.0 | 180.1 | 155.1 | 160.4 | 153.9 | top |  |
| 17 | Gauntlets of Lunar Resolve (278310) | 180.2 |  |  |  | 180.2 | 170.4 | 180.8 | 166.4 | 137.5 | 145.5 | 141.6 | top |  |
| 18 | Justice Gloves (280931) | 172.8 |  |  | 6.7 | 179.5 | 170.5 | 180.6 | 165.4 | 136.8 | 144.3 | 140.5 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Storm Gauntlets (12632) | 131.1 | 13.5 |  |  | 144.6 | 179.1 | 144.1 | 144.4 | 128.3 | 133.4 | 133.1 | top |  |
| 20 | Voone's Vice Grips (13963) | 123.9 |  |  |  | 123.9 | 178.8 | 126.5 | 134.7 | 114.1 | 111.7 | 108.7 | top |  |
| 21 | Reiver Claws (13162) | 177.0 |  |  |  | 177.0 | 165.6 | 176.4 | 161.5 | 136.8 | 145.7 | 141.9 | top |  |
| 22 | Justicar's Gloves (250555) | 176.7 |  |  |  | 176.7 | 167.4 | 176.5 | 166.2 | 142.5 | 150.9 | 148.1 | top |  |
| 23 | Warder's Gloves (250553) | 168.3 |  |  |  | 168.3 | 154.2 | 164.8 | 175.5 | 159.3 | 157.9 | 150.1 | top, guide |  |
| 24 | Heartflame Gauntlets (280028) | 169.7 |  |  |  | 169.7 | 162.9 | 171.6 | 157.2 | 138.3 | 147.6 | 146.4 | top |  |
| 28 | Justice Gloves (273913) | 156.5 |  |  | 6.7 | 163.3 | 155.1 | 164.3 | 150.4 | 124.3 | 131.2 | 127.7 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 30 | Gloves of Stolen Divinity (280209) | 145.6 |  |  |  | 145.6 | 141.3 | 155.0 | 159.7 | 144.1 | 136.9 | 130.2 | top |  |
| 35 | Blessed Plate Gauntlet (250588) | 136.5 |  |  | 21.7 | 158.2 | 149.9 | 157.8 | 148.2 | 126.7 | 132.8 | 129.8 | set partner |  |
| 36 | Soulforge Fists (226982) | 136.0 |  |  | 20.7 | 156.7 | 149.5 | 157.5 | 145.7 | 123.2 | 129.6 | 126.8 | set partner |  |
| 38 | Longwatch Handguards (278205) | 136.7 |  |  |  | 136.7 | 136.0 | 151.0 | 156.6 | 140.3 | 129.6 | 123.0 | top |  |
| 39 | Force Imbued Gauntlets (18383) | 147.5 | 9.0 |  |  | 156.5 | 143.9 | 154.1 | 155.0 | 133.3 | 134.7 | 128.3 | guide |  |
| 40 | Sentinel's Gloves (250552) | 147.7 |  |  |  | 147.7 | 133.7 | 143.7 | 154.7 | 139.5 | 137.6 | 129.5 | guide |  |
| 42 | Gauntlets of Valor (16737) | 142.7 |  |  | 9.8 | 152.5 | 142.5 | 152.1 | 151.5 | 131.8 | 134.1 | 128.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Stonegrip Gauntlets (13072) | 146.8 |  |  |  | 146.8 | 133.3 | 143.2 | 151.8 | 135.5 | 134.7 | 127.1 | guide |  |
| 50 | Lightforge Gauntlets (16724) | 126.2 |  |  | 22.1 | 148.2 | 140.4 | 148.0 | 137.4 | 115.9 | 122.6 | 119.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Deathbone Gauntlets (14622) | 136.7 |  |  | 3.9 | 140.6 | 128.6 | 138.1 | 145.5 | 129.6 | 127.8 | 120.5 | guide |  |
| 59 | Gauntlets of Elements (16672) | 85.8 |  |  | 21.8 | 107.7 | 140.5 | 107.9 | 107.3 | 94.6 | 98.0 | 97.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Imperial Plate Gauntlets (250589) | 122.6 |  |  | 12.7 | 135.3 | 127.0 | 134.5 | 124.9 | 103.9 | 109.9 | 106.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 94 | Dreadmist Wraps (16705) | 62.5 |  |  | 21.0 | 83.5 | 120.6 | 82.8 | 85.6 | 75.8 | 76.7 | 75.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Beaststalker's Gloves (16676) | 100.9 |  |  | 8.2 | 109.1 | 106.3 | 116.2 | 117.1 | 99.9 | 94.7 | 89.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Savage Gladiator Grips (11730) | 109.9 |  |  |  | 109.9 | 105.4 | 114.3 | 111.6 | 93.6 | 92.0 | 87.2 | unvalued: set not in the sim |  |
| 121 | Shadowcraft Gloves (16712) | 89.1 |  |  | 8.2 | 97.4 | 94.6 | 103.3 | 107.8 | 94.8 | 89.2 | 84.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Stormshroud Gloves (21278) | 68.1 |  |  | 2.2 | 70.4 | 107.5 | 69.9 | 70.8 | 65.4 | 68.6 | 69.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 175 | Magister's Gloves (16684) | 57.4 |  |  | 21.0 | 78.4 | 76.4 | 79.2 | 75.3 | 68.5 | 70.3 | 69.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Devout Gloves (16692) | 51.0 |  |  | 21.0 | 72.0 | 69.8 | 72.5 | 69.0 | 62.3 | 63.9 | 62.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Wildheart Gloves (16717) | 34.3 |  |  | 26.2 | 60.5 | 59.6 | 61.3 | 58.0 | 53.3 | 55.1 | 54.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (40 of 2161 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 230.1 |  |  |  | 230.1 | 255.8 | 227.3 | 232.7 | 205.5 | 209.6 | 204.2 | top, current | yes |
| 2 | Primeval Beast Girdle (278393) | 240.2 |  |  |  | 240.2 | 226.7 | 239.0 | 239.1 | 214.4 | 219.4 | 213.1 | top |  |
| 3 | Girdle of the Drowned (278424) | 204.0 |  |  |  | 204.0 | 234.4 | 203.6 | 197.4 | 169.4 | 178.4 | 175.9 | top |  |
| 4 | Shattering Star Girdle (278303) | 220.5 |  |  |  | 220.5 | 226.4 | 218.9 | 205.7 | 174.8 | 184.7 | 180.1 | top |  |
| 5 | Soulforge Belt (226971) | 161.3 |  |  | 20.7 | 182.1 | 214.3 | 181.7 | 177.0 | 153.0 | 160.0 | 158.2 | top, guide |  |
| 6 | Redeemer's Waistcord (272405) | 210.8 |  |  |  | 210.8 | 197.6 | 210.1 | 193.9 | 164.6 | 173.6 | 168.9 | top |  |
| 7 | Waistband of Ala'ro (278320) | 175.4 |  |  |  | 175.4 | 207.9 | 175.3 | 172.2 | 149.9 | 155.8 | 153.9 | top |  |
| 8 | Warbelt of the Wildlord (279497) | 194.4 |  |  |  | 194.4 | 186.1 | 199.4 | 196.9 | 171.6 | 172.6 | 165.9 | top |  |
| 9 | Belt of Fallen Kingdoms (278513) | 185.3 |  |  |  | 185.3 | 168.7 | 181.0 | 196.7 | 174.0 | 171.0 | 160.5 | top |  |
| 10 | Soulforge Waistguard (226986) | 173.4 |  |  | 20.7 | 194.1 | 183.7 | 193.8 | 186.7 | 162.6 | 167.5 | 162.5 | top, guide |  |
| 11 | Vindicator's Belt (272404) | 193.2 |  |  |  | 193.2 | 182.7 | 192.5 | 181.8 | 156.8 | 166.7 | 163.4 | top, guide |  |
| 12 | Brigam Girdle (13142) | 161.0 |  |  |  | 161.0 | 191.0 | 159.2 | 154.8 | 128.3 | 134.9 | 131.9 | top, guide |  |
| 13 | Cord of Ancient Burden (278497) | 154.9 |  |  |  | 154.9 | 143.0 | 157.2 | 182.9 | 170.2 | 156.0 | 143.7 | top |  |
| 14 | Defiler's Plate Girdle (20204) | 164.0 |  |  | 14.0 | 178.0 | 167.7 | 177.4 | 164.1 | 142.8 | 151.8 | 148.7 | top |  |
| 15 | Lightforge Belt (16723) | 139.0 |  |  | 22.1 | 161.0 | 174.6 | 161.4 | 154.2 | 133.6 | 140.0 | 138.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Soulforge Cord (226978) | 151.0 |  |  | 20.7 | 171.7 | 163.6 | 172.5 | 158.9 | 136.4 | 143.4 | 140.4 | top |  |
| 17 | Warder's Waistguard (250573) | 165.4 |  |  |  | 165.4 | 152.5 | 162.4 | 172.1 | 157.3 | 156.6 | 149.7 | top, guide |  |
| 18 | Handcrafted Mastersmith Girdle (13502) | 167.4 |  |  |  | 167.4 | 158.7 | 171.6 | 164.7 | 135.2 | 137.2 | 131.7 | top |  |
| 19 | Justicar's Waistguard (250575) | 167.7 |  |  |  | 167.7 | 158.4 | 167.2 | 157.5 | 134.7 | 142.5 | 139.4 | top, guide |  |
| 20 | Rainbow Girdle (13384) | 164.1 |  |  |  | 164.1 | 156.7 | 167.6 | 162.8 | 139.6 | 142.2 | 137.7 | top |  |
| 21 | Belt of Valor (16736) | 144.9 |  |  | 9.8 | 154.7 | 144.6 | 155.5 | 162.0 | 144.0 | 141.7 | 134.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Belt of Endless Marches (278256) | 140.5 |  |  |  | 140.5 | 137.6 | 152.9 | 160.0 | 136.9 | 125.1 | 116.5 | top |  |
| 23 | Belt of Faded Steps (278416) | 158.0 |  |  |  | 158.0 | 148.9 | 158.1 | 145.3 | 126.1 | 133.3 | 129.6 | top |  |
| 24 | Starcaller Cord (279489) | 157.5 |  |  |  | 157.5 | 150.6 | 157.3 | 147.4 | 126.6 | 134.5 | 132.0 | top |  |
| 27 | Wildkeeper's Cord (278204) | 95.6 |  |  |  | 95.6 | 151.2 | 94.7 | 98.3 | 83.0 | 84.7 | 83.6 | top |  |
| 29 | Blessed Plate Belt (250592) | 127.2 |  |  | 21.7 | 148.9 | 142.0 | 148.7 | 140.6 | 122.9 | 129.8 | 127.7 | set partner |  |
| 33 | Officer's Waistguard (250571) | 142.9 |  |  |  | 142.9 | 135.7 | 146.8 | 143.5 | 120.3 | 120.5 | 114.9 | guide |  |
| 36 | Sentinel's Waistguard (250572) | 138.3 |  |  |  | 138.3 | 125.5 | 134.6 | 144.8 | 131.2 | 130.0 | 122.5 | guide |  |
| 38 | Clutchlord's Support (275626) | 143.9 |  |  |  | 143.9 | 133.6 | 142.7 | 131.6 | 106.0 | 111.9 | 107.5 | guide |  |
| 40 | Goregasher Support (275623) | 141.4 |  |  |  | 141.4 | 131.4 | 140.0 | 129.8 | 105.7 | 112.2 | 108.2 | guide |  |
| 43 | Defiler's Chain Girdle (20150) | 125.4 |  |  | 14.0 | 139.4 | 131.9 | 139.2 | 129.3 | 115.8 | 121.4 | 119.3 | set partner |  |
| 46 | Deathbone Girdle (14620) | 130.4 |  |  | 3.9 | 134.3 | 123.0 | 132.1 | 138.2 | 122.7 | 121.2 | 114.2 | guide |  |
| 75 | Imperial Plate Belt (12424) | 108.4 |  |  | 12.7 | 121.1 | 113.8 | 120.4 | 112.2 | 94.0 | 99.3 | 96.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 102 | Shadowcraft Belt (16713) | 86.7 |  |  | 8.2 | 94.9 | 92.3 | 100.9 | 105.6 | 93.1 | 87.4 | 82.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Beaststalker's Belt (16680) | 87.3 |  |  | 8.2 | 95.5 | 92.9 | 100.6 | 100.5 | 86.9 | 84.4 | 80.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Cord of Elements (16673) | 73.0 |  |  | 21.8 | 94.9 | 91.5 | 94.7 | 88.2 | 76.6 | 81.5 | 80.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Dreadmist Belt (16702) | 68.9 |  |  | 21.0 | 89.9 | 87.3 | 90.1 | 86.2 | 78.2 | 81.0 | 79.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Wildheart Belt (16716) | 60.1 |  |  | 26.2 | 86.3 | 84.0 | 87.2 | 82.1 | 73.4 | 75.4 | 73.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Magister's Belt (16685) | 51.3 |  |  | 21.0 | 72.3 | 71.4 | 73.3 | 69.4 | 63.8 | 66.1 | 65.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 192 | Devout Belt (16696) | 35.5 |  |  | 21.0 | 56.5 | 56.2 | 57.9 | 54.3 | 50.3 | 51.4 | 50.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 269.9 |  |  | 16.2 | 286.1 | 321.4 | 283.8 | 285.7 | 248.3 | 253.4 | 246.5 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Outrider's Plate Legguards (22651) | 299.0 |  |  |  | 299.0 | 320.5 | 296.7 | 281.3 | 238.0 | 252.0 | 246.4 | top |  |
| 3 | Soulforge Legguards (226988) | 295.6 |  |  | 20.7 | 316.3 | 294.2 | 313.4 | 306.9 | 267.4 | 285.2 | 276.9 | top, current | yes |
| 4 | Mortal King Legguards (278486) | 299.2 |  |  |  | 299.2 | 283.1 | 304.5 | 291.1 | 247.6 | 253.2 | 243.8 | top |  |
| 5 | Justice Legguards (273916) | 249.6 |  |  | 16.2 | 265.9 | 298.3 | 263.7 | 266.4 | 232.3 | 236.6 | 230.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Justice Leggings (280927) | 283.3 |  |  | 13.2 | 296.5 | 280.6 | 296.8 | 273.9 | 234.6 | 248.7 | 243.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Undertow Legplates (278932) | 294.3 |  |  |  | 294.3 | 281.0 | 295.6 | 274.4 | 243.3 | 260.6 | 258.0 | top |  |
| 8 | Legguards of the Last Stand (278267) | 283.8 |  |  |  | 283.8 | 262.8 | 286.9 | 290.3 | 261.4 | 247.4 | 234.7 | top |  |
| 9 | Titanic Leggings (22385) | 220.5 |  |  |  | 220.5 | 289.5 | 218.8 | 215.7 | 187.0 | 199.3 | 199.0 | top |  |
| 10 | Azerothium Legplates (279265) | 279.5 |  |  |  | 279.5 | 264.9 | 286.4 | 278.3 | 232.1 | 233.3 | 222.6 | top, guide |  |
| 11 | Talusguard Legplates (278920) | 276.0 |  |  |  | 276.0 | 252.9 | 277.1 | 280.0 | 249.1 | 237.5 | 224.9 | top |  |
| 12 | Justice Leggings (273908) | 265.8 |  |  | 13.2 | 279.0 | 264.0 | 279.2 | 257.7 | 221.2 | 234.4 | 229.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Legplates of Valor (16732) | 258.8 |  |  | 9.8 | 268.6 | 251.6 | 271.5 | 257.2 | 213.6 | 234.1 | 227.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Overgrowth Leggings (279516) | 241.9 |  |  |  | 241.9 | 271.4 | 242.3 | 234.5 | 202.9 | 211.6 | 208.5 | top |  |
| 15 | Leggings of Ancient Council (278443) | 270.0 |  |  |  | 270.0 | 256.3 | 270.8 | 251.6 | 222.0 | 233.6 | 229.2 | top |  |
| 16 | Justice Legplates (280933) | 263.1 |  |  | 6.7 | 269.8 | 254.9 | 270.5 | 247.5 | 208.9 | 221.2 | 216.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Outrider's Chain Leggings (22673) | 228.1 |  |  |  | 228.1 | 262.5 | 243.7 | 257.4 | 225.9 | 212.2 | 202.6 | top |  |
| 18 | Justice Legplates (273912) | 247.1 |  |  | 6.7 | 253.8 | 239.8 | 254.5 | 232.8 | 196.9 | 208.4 | 203.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Soulforge Legplates (226972) | 233.0 |  |  | 20.7 | 253.7 | 241.3 | 254.4 | 236.1 | 200.3 | 211.7 | 206.8 | top |  |
| 20 | Magically Fortified Legguards (284261) | 251.4 |  |  |  | 251.4 | 233.8 | 249.0 | 243.3 | 208.8 | 214.6 | 206.5 | top, guide |  |
| 21 | Enriched Thorium Leggings (250596) | 249.4 |  |  |  | 249.4 | 230.7 | 246.2 | 246.3 | 214.1 | 217.6 | 208.4 | top, guide |  |
| 22 | Legplates of Reinforced Crystal (280024) | 244.3 |  |  |  | 244.3 | 228.3 | 243.1 | 223.2 | 187.1 | 199.2 | 193.6 | top |  |
| 23 | Pristine Scorpid Leggings (252606) | 243.3 |  |  |  | 243.3 | 233.3 | 244.0 | 232.1 | 212.4 | 225.5 | 224.4 | top |  |
| 24 | Greatbear Legguards (278958) | 193.9 |  |  |  | 193.9 | 209.9 | 214.1 | 235.5 | 220.3 | 213.0 | 205.0 | top |  |
| 25 | Legplates of Vigilance (22328) | 213.3 |  |  |  | 213.3 | 234.3 | 207.6 | 227.4 | 202.5 | 199.4 | 189.5 | top, guide |  |
| 27 | Blessed Plate Leggings (250591) | 210.2 |  |  | 21.7 | 231.9 | 219.2 | 231.3 | 216.6 | 183.7 | 193.1 | 188.4 | set partner |  |
| 29 | Lightforge Legplates (16728) | 201.0 |  |  | 22.1 | 223.1 | 213.1 | 227.3 | 216.9 | 183.5 | 187.8 | 181.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Wraithplate Leggings (18690) | 222.1 |  |  |  | 222.1 | 205.1 | 220.2 | 217.9 | 177.4 | 180.7 | 172.0 | guide |  |
| 32 | Soulforge Leggings (226980) | 200.3 |  |  | 20.7 | 221.1 | 210.2 | 222.1 | 204.2 | 170.3 | 179.7 | 175.5 | set partner |  |
| 33 | Warmaster Legguards (12935) | 199.3 |  |  |  | 199.3 | 181.8 | 198.3 | 220.4 | 181.5 | 190.6 | 179.0 | guide |  |
| 36 | Enchanted Thorium Leggings (12619) | 218.4 |  |  |  | 218.4 | 200.9 | 214.9 | 214.4 | 184.6 | 189.0 | 180.3 | guide |  |
| 51 | Deathbone Legguards (14623) | 191.3 |  |  | 3.9 | 195.1 | 178.6 | 191.9 | 200.3 | 177.1 | 175.3 | 165.3 | guide |  |
| 55 | Imperial Plate Leggings (12429) | 183.5 |  |  | 12.7 | 196.2 | 183.9 | 195.1 | 180.8 | 149.3 | 158.3 | 153.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 61 | Legplates of the Eternal Guardian (11927) | 157.3 |  |  |  | 157.3 | 139.3 | 164.1 | 189.7 | 188.3 | 150.0 | 137.5 | guide |  |
| 77 | Savage Gladiator Leggings (11728) | 167.0 |  |  |  | 167.0 | 159.8 | 174.4 | 175.5 | 148.8 | 144.0 | 136.0 | unvalued: set not in the sim |  |
| 87 | Krol'dok Warplate Legplates (287013) | 166.0 |  |  |  | 166.0 | 151.7 | 162.8 | 165.8 | 143.9 | 145.1 | 137.4 | guide: set not in the sim |  |
| 88 | Beaststalker's Pants (16678) | 137.9 |  |  | 8.2 | 146.1 | 144.2 | 159.0 | 165.6 | 143.5 | 132.9 | 125.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Kilt of Elements (16668) | 130.4 |  |  | 21.8 | 152.3 | 146.7 | 152.6 | 142.9 | 124.3 | 131.6 | 130.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Shadowcraft Pants (16709) | 117.7 |  |  | 8.2 | 125.9 | 123.6 | 137.2 | 146.5 | 127.6 | 115.3 | 107.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Wildheart Kilt (16719) | 115.2 |  |  | 26.2 | 141.4 | 135.7 | 141.6 | 134.6 | 119.9 | 124.6 | 121.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Magister's Leggings (16687) | 84.7 |  |  | 21.0 | 105.7 | 138.8 | 105.8 | 106.8 | 95.9 | 98.0 | 97.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Defias Enforcer's Legguards (276746) | 87.9 |  |  |  | 87.9 | 128.8 | 100.3 | 124.7 | 105.5 | 95.3 | 94.4 | unvalued: set not in the sim |  |
| 156 | Dreadmist Leggings (16699) | 98.7 |  |  | 21.0 | 119.7 | 115.3 | 120.2 | 114.6 | 102.5 | 105.6 | 103.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Stormshroud Pants (15057) | 103.1 |  |  | 2.2 | 105.3 | 97.9 | 105.9 | 111.8 | 103.5 | 110.4 | 107.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 201 | Devout Skirt (16694) | 77.6 |  |  | 21.0 | 98.6 | 95.3 | 99.3 | 94.1 | 84.2 | 86.6 | 84.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (44 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Depleted Thorium Sabatons (279263) | 250.0 |  |  |  | 250.0 | 235.8 | 249.3 | 234.0 | 198.6 | 210.1 | 205.1 | top, guide |  |
| 2 | Justice Sabatons (280939) | 219.5 |  |  | 16.2 | 235.7 | 245.0 | 249.2 | 243.7 | 215.8 | 223.0 | 219.5 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Justice Greaves (280926) | 234.2 |  |  | 13.2 | 247.4 | 234.8 | 247.6 | 230.0 | 200.8 | 213.0 | 209.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Broodweaver's Sabatons (279496) | 231.9 |  |  |  | 231.9 | 220.4 | 233.1 | 215.6 | 181.0 | 191.7 | 187.7 | top |  |
| 5 | Justice Sabatons (273919) | 204.2 |  |  | 16.2 | 220.5 | 227.7 | 232.0 | 227.7 | 202.2 | 208.6 | 205.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Direclaw Greaves (278459) | 227.4 |  |  |  | 227.4 | 217.0 | 228.2 | 212.4 | 187.8 | 201.2 | 199.1 | top |  |
| 7 | Justice Greaves (273911) | 214.3 |  |  | 13.2 | 227.5 | 216.2 | 228.0 | 211.3 | 184.8 | 196.0 | 192.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Earthshaker Sabatons (278961) | 207.5 |  |  |  | 207.5 | 223.2 | 225.8 | 217.2 | 182.9 | 194.9 | 195.2 | top |  |
| 9 | Soulforge Sabatons (226991) | 204.3 |  |  | 20.7 | 225.0 | 211.6 | 224.2 | 213.9 | 182.4 | 188.1 | 181.6 | top, guide |  |
| 10 | Justice Treads (280932) | 209.5 |  |  | 6.7 | 216.2 | 204.1 | 216.6 | 197.9 | 167.7 | 177.7 | 173.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 11 | Soulforge Warboots (226974) | 192.1 |  |  | 20.7 | 212.8 | 202.8 | 213.3 | 199.2 | 170.8 | 180.1 | 176.4 | top, guide |  |
| 12 | Froststride Sabatons (278316) | 199.4 |  |  |  | 199.4 | 188.1 | 199.9 | 183.4 | 150.3 | 158.8 | 154.0 | top |  |
| 13 | Rootbreaker Boots (278214) | 194.9 |  |  |  | 194.9 | 184.7 | 199.7 | 194.1 | 161.3 | 162.5 | 155.5 | top |  |
| 14 | Fallen Grove Sabatons (278253) | 198.0 |  |  |  | 198.0 | 185.5 | 197.4 | 182.2 | 148.8 | 157.3 | 152.6 | top |  |
| 15 | Pulsewalker Boots (278919) | 184.5 |  |  |  | 184.5 | 178.1 | 195.5 | 197.3 | 172.1 | 164.3 | 155.9 | top |  |
| 16 | Justice Treads (273915) | 189.6 |  |  | 6.7 | 196.3 | 185.5 | 196.8 | 179.6 | 152.6 | 161.8 | 158.3 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Monolith Sabatons (278439) | 189.8 |  |  |  | 189.8 | 173.7 | 185.9 | 191.9 | 169.6 | 171.5 | 163.1 | top |  |
| 18 | Boots of Emerald Lightning (278444) | 154.2 |  |  |  | 154.2 | 190.8 | 164.0 | 173.1 | 148.0 | 139.5 | 133.1 | top |  |
| 19 | Defiler's Plate Greaves (20208) | 169.6 |  |  | 14.0 | 183.6 | 175.2 | 188.6 | 183.6 | 155.1 | 155.7 | 149.4 | top |  |
| 20 | Summitrider Footpads (278274) | 116.7 |  |  |  | 116.7 | 183.1 | 115.4 | 119.8 | 101.1 | 103.2 | 101.8 | top |  |
| 21 | Ribsteel Footguards (13259) | 179.2 |  |  |  | 179.2 | 169.3 | 182.9 | 176.0 | 145.1 | 146.5 | 139.8 | top |  |
| 22 | Boots of Valor (16734) | 171.4 |  |  | 9.8 | 181.3 | 169.9 | 182.0 | 176.2 | 148.0 | 150.8 | 144.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Lightforge Boots (16725) | 157.0 |  |  | 22.1 | 179.0 | 168.2 | 178.0 | 165.5 | 137.9 | 145.1 | 140.7 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Ashleaf Treads (278409) | 145.2 |  |  |  | 145.2 | 177.5 | 140.8 | 155.2 | 140.2 | 139.2 | 133.4 | top |  |
| 25 | Soulforge Treads (226983) | 151.9 |  |  | 20.7 | 172.6 | 164.4 | 173.5 | 159.6 | 133.6 | 140.7 | 137.5 | set partner |  |
| 26 | Master Cannoneer Boots (13381) | 169.1 |  |  |  | 169.1 | 156.0 | 173.3 | 165.6 | 143.5 | 133.1 | 126.1 | guide |  |
| 27 | Warder's Sabatons (250563) | 168.8 |  |  |  | 168.8 | 156.0 | 166.2 | 173.0 | 155.8 | 156.3 | 149.7 | top, guide |  |
| 30 | Stillwater Striders (278930) | 153.8 |  |  |  | 153.8 | 149.3 | 164.7 | 170.0 | 151.1 | 141.4 | 133.5 | top |  |
| 33 | Sapphiron's Scale Boots (13070) | 163.3 |  |  |  | 163.3 | 154.5 | 166.7 | 160.4 | 133.0 | 135.0 | 129.2 | guide |  |
| 47 | Entrenching Boots (22270) | 152.2 |  |  |  | 152.2 | 142.8 | 151.7 | 146.0 | 125.3 | 130.5 | 126.3 | guide |  |
| 50 | Defiler's Chain Greaves (20154) | 128.4 |  |  | 14.0 | 142.4 | 137.6 | 149.5 | 149.3 | 127.3 | 122.3 | 115.8 | set partner |  |
| 52 | Blessed Plate Boots (250587) | 127.2 |  |  | 21.7 | 148.9 | 141.4 | 148.5 | 139.5 | 120.2 | 126.9 | 124.4 | set partner |  |
| 56 | Imperial Plate Boots (12426) | 133.5 |  |  | 12.7 | 146.3 | 137.3 | 145.5 | 134.9 | 111.8 | 118.5 | 115.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 61 | Deathbone Sabatons (14621) | 136.0 |  |  | 3.9 | 139.8 | 128.3 | 137.8 | 144.5 | 128.5 | 127.1 | 120.0 | guide |  |
| 71 | Beaststalker's Boots (16675) | 114.0 |  |  | 8.2 | 122.2 | 119.8 | 132.2 | 137.6 | 118.3 | 109.3 | 102.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Savage Gladiator Greaves (11731) | 126.3 |  |  |  | 126.3 | 121.3 | 132.7 | 134.3 | 114.1 | 109.7 | 103.6 | unvalued: set not in the sim |  |
| 77 | Boots of Elements (16670) | 106.9 |  |  | 21.8 | 128.7 | 125.8 | 133.5 | 133.1 | 119.3 | 118.8 | 116.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Shadowcraft Boots (16711) | 91.6 |  |  | 8.2 | 99.8 | 110.7 | 109.2 | 119.8 | 105.4 | 94.7 | 88.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Sandals (16704) | 91.5 |  |  | 21.0 | 112.5 | 107.5 | 112.3 | 107.5 | 95.4 | 98.0 | 95.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Wildheart Boots (16715) | 66.9 |  |  | 26.2 | 93.1 | 89.6 | 93.4 | 88.3 | 78.0 | 80.4 | 78.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Defias Enforcer's Prowlers (287021) | 85.0 |  |  |  | 85.0 | 79.1 | 84.2 | 79.2 | 66.6 | 69.1 | 66.4 | unvalued: set not in the sim |  |
| 183 | Magister's Boots (16682) | 61.5 |  |  | 21.0 | 82.5 | 80.6 | 83.4 | 79.5 | 72.7 | 74.8 | 73.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Devout Sandals (16691) | 52.3 |  |  | 21.0 | 73.3 | 70.9 | 73.7 | 70.0 | 62.6 | 64.2 | 62.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Stormcloth Boots (10039) | 63.8 |  |  |  | 63.8 | 60.1 | 63.4 | 60.6 | 52.6 | 54.7 | 53.2 | unvalued: set not in the sim |  |

## finger (40 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 101.3 |  |  |  | 101.3 | 145.0 | 99.9 | 105.4 | 94.7 | 96.9 | 96.4 | top |  |
| 2 | Gloomrunner's Ring (278426) | 79.6 |  |  |  | 79.6 | 138.4 | 84.0 | 100.0 | 88.9 | 81.4 | 78.6 | top |  |
| 3 | Warden's Signet of Brilliance (275982) | 122.2 |  |  |  | 122.2 | 116.3 | 122.1 | 116.4 | 108.5 | 113.3 | 111.8 | top, current | yes |
| 4 | Ring of Violet Diamonds (278921) | 92.5 |  |  |  | 92.5 | 118.9 | 110.6 | 111.7 | 110.7 | 117.7 | 121.5 | top, current | yes |
| 5 | Don Julio's Band (19325) | 83.7 |  |  |  | 83.7 | 119.5 | 82.7 | 84.4 | 78.5 | 81.0 | 80.9 | top, guide |  |
| 6 | Purified Loop (278927) | 105.6 |  |  |  | 105.6 | 99.4 | 104.2 | 112.9 | 108.6 | 107.3 | 103.4 | top |  |
| 7 | Watcher's Signet of Brilliance (275977) | 110.1 |  |  |  | 110.1 | 104.9 | 110.1 | 104.7 | 98.1 | 102.5 | 101.3 | top |  |
| 8 | Rune Band of Wizardry (22339) | 71.6 |  |  |  | 71.6 | 109.2 | 70.7 | 76.2 | 69.9 | 71.6 | 72.0 | top, guide |  |
| 9 | Warden's Signet of Ferocity (275981) | 71.7 |  |  |  | 71.7 | 107.9 | 70.3 | 74.8 | 66.6 | 67.5 | 66.7 | top, guide |  |
| 10 | Warden's Signet of Vigilance (275984) | 78.0 |  |  |  | 78.0 | 98.9 | 92.9 | 107.1 | 106.3 | 104.1 | 102.3 | top, guide |  |
| 11 | Watcher's Signet of Ferocity (275976) | 66.6 |  |  |  | 66.6 | 103.1 | 65.2 | 69.9 | 62.2 | 63.0 | 62.3 | top |  |
| 12 | Band of the Better Half (284716) | 71.8 |  |  |  | 71.8 | 102.5 | 92.5 | 92.7 | 89.2 | 95.0 | 97.8 | top, unvalued: set not in the sim |  |
| 13 | Watcher's Signet of Vigilance (275980) | 71.9 |  |  |  | 71.9 | 93.3 | 86.9 | 101.4 | 101.6 | 99.4 | 97.8 | top |  |
| 14 | Cutthroat's Signet (272408) | 60.5 |  |  |  | 60.5 | 100.5 | 66.0 | 80.0 | 71.7 | 63.5 | 60.6 | top, guide |  |
| 15 | Nordrassil's Ward (279518) | 90.4 |  |  |  | 90.4 | 80.9 | 86.9 | 98.4 | 91.8 | 88.5 | 82.4 | top |  |
| 16 | Don Mauricio's Band of Domination (22433) | 98.1 |  |  |  | 98.1 | 93.2 | 98.0 | 92.7 | 86.6 | 90.5 | 89.3 | top, guide |  |
| 17 | Dragonslayer's Signet (18403) | 95.1 |  |  |  | 95.1 | 91.0 | 97.0 | 94.0 | 85.1 | 88.5 | 88.1 | top |  |
| 18 | Tracker's Signet of Ferocity (275972) | 57.4 |  |  |  | 57.4 | 94.5 | 56.1 | 61.1 | 54.4 | 55.0 | 54.7 | top |  |
| 19 | Ring of Feral Hunger (279512) | 94.3 |  |  |  | 94.3 | 90.4 | 94.3 | 91.4 | 83.3 | 86.8 | 84.9 | top |  |
| 20 | Tracker's Signet of Vigilance (275975) | 64.6 |  |  |  | 64.6 | 86.9 | 80.0 | 92.9 | 93.3 | 91.7 | 90.9 | top |  |
| 21 | Naglering (11669) | 47.7 | 39.8 |  |  | 87.5 | 82.1 | 85.6 | 92.7 | 89.0 | 86.5 | 83.0 | top, guide |  |
| 22 | Initiate's Signet of Ferocity (275968) | 52.2 |  |  |  | 52.2 | 89.6 | 51.0 | 56.2 | 50.0 | 50.5 | 50.3 | top |  |
| 23 | Tracker's Signet of Brilliance (275973) | 89.0 |  |  |  | 89.0 | 84.6 | 89.0 | 84.0 | 79.0 | 82.8 | 81.8 | top |  |
| 24 | Ring of Root and Star (278506) | 77.9 |  |  |  | 77.9 | 72.5 | 79.0 | 88.8 | 82.2 | 77.0 | 71.5 | top |  |
| 25 | Venomvessel Ring (280015) | 46.1 |  |  |  | 46.1 | 87.6 | 44.6 | 50.4 | 43.6 | 43.8 | 43.6 | top, guide |  |
| 26 | Ring of Last Light (278311) | 85.7 |  |  |  | 85.7 | 80.4 | 84.9 | 80.1 | 74.5 | 78.7 | 76.9 | top |  |
| 27 | Nighthunt Signet (278547) | 79.1 |  |  |  | 79.1 | 77.6 | 82.7 | 85.7 | 77.4 | 75.6 | 72.4 | top |  |
| 28 | Myrmidon's Signet (2246) | 79.5 |  |  |  | 79.5 | 75.3 | 81.6 | 83.2 | 72.4 | 70.2 | 66.0 | top |  |
| 29 | Initiate's Signet of Vigilance (275971) | 51.2 |  |  |  | 51.2 | 75.0 | 67.1 | 78.7 | 80.4 | 79.3 | 79.4 | top |  |
| 31 | Blackstone Ring (17713) | 40.0 |  |  |  | 40.0 | 78.4 | 39.0 | 44.8 | 40.7 | 41.0 | 41.4 | guide |  |
| 32 | Initiate's Signet of Brilliance (275969) | 76.9 |  |  |  | 76.9 | 73.1 | 76.9 | 72.4 | 68.6 | 72.0 | 71.3 | top |  |
| 34 | Band of Flesh (13373) | 70.1 |  |  |  | 70.1 | 65.6 | 70.5 | 69.0 | 58.3 | 58.3 | 55.1 | guide |  |
| 38 | Ouroboros Ring (260216) | 68.4 |  |  |  | 68.4 | 63.4 | 67.5 | 63.6 | 52.5 | 55.0 | 52.7 | guide |  |
| 42 | Blood of the Martyr (17045) | 67.4 |  |  |  | 67.4 | 65.0 | 67.9 | 65.1 | 58.8 | 60.7 | 59.4 | guide |  |
| 46 | Ring of Awareness (272409) | 51.8 |  |  |  | 51.8 | 44.9 | 48.5 | 64.8 | 66.3 | 61.1 | 55.9 | guide |  |
| 48 | Ezra's Seal of Authenticity (276396) | 55.3 |  |  |  | 55.3 | 49.3 | 53.6 | 65.7 | 59.9 | 59.7 | 55.2 | guide |  |
| 49 | Drakeclaw Band of the Monkey (10795, suffix 610) | 51.1 |  |  |  | 51.1 | 48.0 | 53.7 | 65.4 | 61.5 | 53.7 | 48.7 | guide |  |
| 56 | Band of the Steadfast Hero (22331) | 54.3 |  |  |  | 54.3 | 47.8 | 51.5 | 63.5 | 62.5 | 58.6 | 54.0 | guide |  |
| 107 | Signet of the Soulless Rider (284102) | 24.8 |  |  |  | 24.8 | 43.9 | 24.0 | 27.6 | 26.4 | 27.7 | 28.0 | unvalued: set not in the sim |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 202.8 |  |  | 202.8 | 202.8 | 202.8 | 202.8 | 202.8 | 202.8 | 202.8 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 34.6 | 131.0 |  |  | 165.6 | 163.9 | 165.8 | 162.4 | 162.7 | 164.8 | 164.8 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 15.2 | 63.2 |  |  | 78.4 | 110.1 | 98.3 | 99.8 | 102.1 | 105.2 | 109.6 | top, current | yes |
| 4 | Onyxia Blood Talisman (18406) | 38.5 |  |  |  | 38.5 | 32.9 | 40.7 | 84.7 | 79.3 | 68.1 | 66.3 | top |  |
| 5 | Everlook Delivery Bot (274760) | 0.0 | 82.4 |  |  | 82.4 | 82.4 | 82.4 | 82.4 | 82.4 | 82.4 | 82.4 | top |  |
| 6 | Flamebreak Talisman (280071) | 13.9 | 46.6 |  |  | 60.5 | 60.4 | 64.2 | 73.5 | 65.1 | 65.2 | 68.1 | top |  |
| 7 | Prism of Duality (278304) | 13.5 |  |  |  | 13.5 | 61.8 | 12.6 | 20.8 | 19.5 | 19.2 | 20.7 | top |  |
| 8 | Seed of Eternity (278208) | 42.0 |  |  |  | 42.0 | 35.2 | 38.6 | 56.8 | 59.5 | 52.7 | 47.3 | top |  |
| 9 | Weakness Analyzer (272438) | 53.8 | 4.9 |  |  | 58.7 | 57.5 | 59.1 | 58.7 | 56.5 | 58.8 | 59.1 | top |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 53.5 |  |  | 53.5 | 53.5 | 53.5 | 53.5 | 53.5 | 53.5 | 53.5 | top |  |
| 11 | Everlook Pathcarver (274759) | 1.2 | 51.6 |  |  | 52.8 | 51.9 | 52.1 | 52.5 | 51.6 | 51.6 | 51.6 | top |  |
| 12 | Smolderweb's Eye (13213) | 11.6 |  |  |  | 11.6 | 51.6 | 10.6 | 17.6 | 16.3 | 16.0 | 17.3 | top, guide |  |
| 13 | Defender's Grip Stabilizer (272440) | 14.7 |  |  |  | 14.7 | 9.3 | 11.1 | 36.8 | 47.0 | 37.5 | 32.4 | top, guide |  |
| 14 | Draconic Infused Emblem (22268) | 12.3 | 22.4 |  |  | 34.7 | 34.6 | 37.9 | 46.1 | 38.7 | 38.8 | 41.3 | top |  |
| 15 | Golden Banana (270226) | 0.0 | 46.0 |  |  | 46.0 | 46.0 | 46.0 | 46.0 | 46.0 | 46.0 | 46.0 | top |  |
| 16 | Briarwood Reed (12930) | 44.9 |  |  |  | 44.9 | 43.9 | 45.2 | 44.9 | 43.0 | 45.0 | 45.2 | top, guide |  |
| 17 | Heart of Wyrmthalak (22321) | 10.6 | 23.3 |  |  | 33.9 | 33.8 | 36.7 | 43.8 | 37.4 | 37.5 | 39.7 | top, guide |  |
| 18 | Frostwolf Insignia Rank 6 (17909) | 11.3 |  |  |  | 11.3 | 6.9 | 11.5 | 43.4 | 37.3 | 39.3 | 33.6 | top, unvalued: unmodelled use |  |
| 19 | Rune of the Guard Captain (19120) | 15.1 |  |  |  | 15.1 | 43.1 | 14.6 | 19.4 | 18.7 | 18.7 | 19.6 | top |  |
| 20 | Jewel of the Guard Captain (270225) | 41.2 |  |  |  | 41.2 | 39.8 | 41.5 | 39.6 | 38.8 | 40.9 | 41.0 | top |  |
| 21 | Shen'dralar Relic (277559) | 33.7 |  |  |  | 33.7 | 31.1 | 34.5 | 37.0 | 28.6 | 29.1 | 29.0 | top, guide |  |
| 22 | Defiler's Talisman (20072) | 36.8 |  |  |  | 36.8 | 33.7 | 36.1 | 34.2 | 28.0 | 28.6 | 26.8 | top, unvalued: unmodelled use |  |
| 23 | Relentless Raider's Seal (272060) | 34.1 |  |  |  | 34.1 | 31.4 | 34.3 | 35.0 | 27.7 | 28.2 | 27.4 | top |  |
| 24 | Zarla's Snack Pouch (276744) | 33.7 |  |  |  | 33.7 | 32.4 | 33.4 | 33.5 | 31.6 | 33.0 | 33.1 | top |  |
| 25 | Mark of the Chosen (17774) | 0.0 | 33.2 |  |  | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | top |  |
| 26 | Defiler's Talisman (21115) | 30.6 |  |  |  | 30.6 | 28.1 | 30.1 | 28.5 | 23.4 | 23.8 | 22.4 | unvalued: unmodelled use |  |
| 28 | The Lion Horn of Stormwind (14557) | 9.1 |  |  |  | 9.1 | 5.7 | 6.9 | 22.7 | 28.9 | 23.1 | 20.0 | top, guide |  |
| 29 | Hyper-Radiant Flame Reflector (18638) | 14.7 |  |  |  | 14.7 | 14.6 | 18.6 | 28.5 | 19.5 | 19.7 | 22.7 | unvalued: unmodelled use |  |
| 31 | Guardian Talisman (1490) | 27.6 |  |  |  | 27.6 | 25.3 | 27.1 | 25.6 | 21.0 | 21.4 | 20.1 | guide |  |
| 32 | Cannonball Runner (13382) | 5.6 |  |  |  | 5.6 | 25.8 | 5.3 | 8.7 | 8.1 | 8.0 | 8.6 | unvalued: unmodelled use |  |
| 34 | Infernal Lasso (219345) | 23.9 |  |  |  | 23.9 | 23.4 | 24.1 | 23.9 | 23.0 | 24.0 | 24.1 | unvalued: unmodelled use |  |
| 36 | Darkmoon Card: Maelstrom (19289) | 0.0 | 23.6 |  |  | 23.6 | 23.6 | 23.6 | 23.6 | 23.6 | 23.6 | 23.6 | guide |  |
| 38 | Smotts' Compass (4130) | 5.6 |  |  |  | 5.6 | 3.5 | 5.7 | 21.7 | 18.7 | 19.7 | 16.8 | guide |  |
| 39 | Mark of Tyranny (13966) | 5.6 |  |  |  | 5.6 | 3.5 | 5.7 | 21.7 | 18.7 | 19.7 | 16.8 | guide |  |
| 40 | Frostwolf Insignia Rank 3 (17906) | 5.6 |  |  |  | 5.6 | 3.5 | 5.7 | 21.7 | 18.7 | 19.7 | 16.8 | unvalued: unmodelled use |  |
| 41 | Frostwolf Insignia Rank 4 (17907) | 5.6 |  |  |  | 5.6 | 3.5 | 5.7 | 21.7 | 18.7 | 19.7 | 16.8 | unvalued: unmodelled use |  |
| 42 | Frostwolf Insignia Rank 5 (17908) | 5.6 |  |  |  | 5.6 | 3.5 | 5.7 | 21.7 | 18.7 | 19.7 | 16.8 | unvalued: unmodelled use |  |
| 43 | Arena Grand Master (19024) | 5.6 |  |  |  | 5.6 | 3.5 | 5.7 | 21.7 | 18.7 | 19.7 | 16.8 | guide: unmodelled use |  |
| 45 | Force of Will (11810) | 4.5 | 6.4 |  |  | 10.9 | 9.2 | 9.8 | 17.7 | 20.9 | 17.9 | 16.4 | guide |  |
| 46 | Glimmering Mithril Insignia (10418) | 19.0 |  |  |  | 19.0 | 17.8 | 19.1 | 17.1 | 13.0 | 14.2 | 14.0 | unvalued: unmodelled use |  |
| 57 | Smoking Heart of the Mountain (11811) | 6.2 |  |  |  | 6.2 | 5.8 | 7.4 | 11.4 | 7.6 | 7.6 | 8.8 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.2 | 0.3 | 0.5 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 105 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 110 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (37 of 661 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 270.3 |  |  |  | 270.3 | 265.6 | 273.4 | 270.2 | 259.6 | 271.1 | 272.3 | top, current | yes |
| 2 | Blade of Necromancy (22332) | 215.3 |  | 25.5 |  | 240.8 | 236.2 | 242.5 | 240.9 | 232.2 | 241.4 | 242.3 | top, guide |  |
| 3 | Dimensional Blade of the Channeler (15219, suffix 990622) | 180.0 |  | 22.5 |  | 202.5 | 197.1 | 203.2 | 200.8 | 190.4 | 197.4 | 196.9 | top, guide |  |
| 4 | Flurry Axe (871) | 0.0 | 127.2 | 67.7 |  | 194.9 | 194.9 | 194.9 | 194.9 | 194.9 | 194.9 | 194.9 | top, guide |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 150.0 |  | -8.0 |  | 142.0 | 137.5 | 142.6 | 140.5 | 131.8 | 137.6 | 137.1 | top |  |
| 6 | Eventide Blade (278221) | 346.3 |  | -235.6 |  | 110.7 | 100.3 | 112.5 | 105.3 | 89.2 | 103.8 | 103.6 | top |  |
| 7 | Hanzo Sword (8190) | 0.0 | 33.3 | 73.8 |  | 107.0 | 107.0 | 107.0 | 107.0 | 107.0 | 107.0 | 107.0 | top |  |
| 8 | The Jaw Breaker (22322) | 37.7 |  | 65.2 |  | 102.9 | 101.1 | 103.1 | 99.7 | 100.0 | 102.2 | 102.2 | top |  |
| 9 | Masterwork Stormhammer (12794) | 0.0 | 23.1 | 70.4 |  | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | top |  |
| 10 | Grave Scepter (15863) | 138.3 |  | -50.9 |  | 87.4 | 85.1 | 89.1 | 87.3 | 82.0 | 87.8 | 88.4 | top, guide |  |
| 11 | Soul Breaker (13408) | 0.0 | 21.6 | 47.2 |  | 68.8 | 68.8 | 68.8 | 68.8 | 68.8 | 68.8 | 68.8 | top |  |
| 12 | Silent Fang (13953) | 0.0 |  | 66.6 |  | 66.6 | 66.6 | 66.6 | 66.6 | 66.6 | 66.6 | 66.6 | top, unvalued: unmodelled chance on hit |  |
| 13 | Bone Slicing Hatchet (18737) | 38.3 |  | 12.9 |  | 51.2 | 51.6 | 57.1 | 64.1 | 58.7 | 51.3 | 47.8 | top |  |
| 14 | Felstone Reaver of the Channeler (15239, suffix 990622) | 180.0 |  | -120.0 |  | 60.0 | 54.6 | 60.7 | 58.3 | 47.9 | 54.9 | 54.4 | top |  |
| 15 | Swiftstrike Cudgel (11964) | 17.8 |  | 9.6 |  | 27.5 | 60.3 | 29.3 | 37.8 | 35.8 | 32.6 | 32.5 | top |  |
| 16 | Eluvi'tor (284042) | -0.0 |  | 55.8 |  | 55.8 | 55.8 | 55.8 | 55.8 | 55.8 | 55.8 | 55.8 | top |  |
| 17 | Holy War Sword of the Channeler (15221, suffix 990630) | 198.0 |  | -162.3 |  | 35.7 | 29.8 | 36.5 | 33.8 | 22.3 | 30.1 | 29.5 | top |  |
| 18 | Quel'Serrar (18348) | 33.7 | 49.6 | -52.9 |  | 30.4 | 27.6 | 29.8 | 28.0 | 22.4 | 22.9 | 21.3 | top |  |
| 19 | Mind Carver (18396) | 215.3 |  | -194.7 |  | 20.6 | 16.0 | 22.3 | 20.7 | 12.0 | 21.2 | 22.1 | top |  |
| 20 | Widow Blade of the Channeler (15217, suffix 990614) | 168.0 |  | -147.3 |  | 20.8 | 15.6 | 21.4 | 19.1 | 9.2 | 15.7 | 15.1 | top |  |
| 21 | Talon of Tor'Rel (280012) | 23.6 |  | -3.8 |  | 19.8 | 18.3 | 19.6 | 18.7 | 16.2 | 16.6 | 15.9 | top |  |
| 28 | Mastersmith's Hammer (18048) | 245.2 |  | -284.9 |  | -39.7 | -6.4 | -39.4 | -35.7 | -50.2 | -41.2 | -40.6 | guide |  |
| 29 | Greenhammer (279261) | 62.1 |  | -109.4 |  | -47.3 | -9.0 | -44.9 | -35.1 | -44.1 | -48.6 | -50.8 | guide |  |
| 32 | Iceblade Hacker (13952) | 0.0 | 217.6 | -230.0 |  | -12.4 | -12.4 | -12.4 | -12.4 | -12.4 | -12.4 | -12.4 | guide |  |
| 34 | Ironwood Blade (279259) | 58.9 |  | -112.8 |  | -53.9 | -17.2 | -55.5 | -50.4 | -58.1 | -57.0 | -57.6 | guide |  |
| 35 | Fist of Stone (17733) | 33.7 |  | -51.5 |  | -17.8 | -20.6 | -18.4 | -20.2 | -25.8 | -25.3 | -26.9 | unvalued: unmodelled chance on hit |  |
| 44 | Fist of Stone (17943) | 7.6 |  | -49.4 |  | -41.8 | -42.3 | -41.8 | -42.6 | -44.2 | -43.8 | -43.8 | unvalued: unmodelled chance on hit |  |
| 46 | Hammer of the Fallen Thane (227935) | 219.4 |  | -264.9 |  | -45.4 | -50.3 | -43.4 | -46.6 | -57.2 | -48.3 | -48.1 | guide: unmodelled chance on hit |  |
| 55 | Arbiter's Blade (11784) | 212.3 |  | -305.1 |  | -92.9 | -70.2 | -92.1 | -90.4 | -102.4 | -94.5 | -94.0 | guide |  |
| 57 | Elderwild Construction Hammer (281586) | 228.8 |  | -306.2 |  | -77.4 | -83.1 | -75.6 | -79.3 | -91.4 | -82.3 | -82.6 | guide |  |
| 60 | Fist of the Damned (10804) | 2.3 |  | -89.3 |  | -87.0 | -87.9 | -87.6 | -83.6 | -82.1 | -83.5 | -84.3 | unvalued: unmodelled chance on hit |  |
| 75 | Jang'thraze the Protector (9380) | 0.0 |  | -114.7 |  | -114.7 | -114.7 | -114.7 | -114.7 | -114.7 | -114.7 | -114.7 | unvalued: unmodelled use, chance on hit |  |
| 76 | Jang'thraze the Protector (11086) | 0.0 |  | -114.7 |  | -114.7 | -114.7 | -114.7 | -114.7 | -114.7 | -114.7 | -114.7 | unvalued: unmodelled use, chance on hit |  |
| 124 | Blade of Senseless Slaughter (284101) | 37.4 |  | -240.9 |  | -203.5 | -205.0 | -202.2 | -200.4 | -204.4 | -205.4 | -207.2 | unvalued: set not in the sim |  |
| 127 | Mass of McGowan (13006) | 44.3 |  | -251.9 |  | -207.6 | -210.8 | -208.4 | -209.9 | -215.5 | -214.0 | -215.6 | guide |  |
| 135 | Serenity (12781) | 0.0 |  | -223.4 |  | -223.4 | -223.4 | -223.4 | -223.4 | -223.4 | -223.4 | -223.4 | unvalued: unmodelled chance on hit |  |
| 154 | Demonfork (12621) | 0.0 |  | -272.7 |  | -272.7 | -272.7 | -272.7 | -272.7 | -272.7 | -272.7 | -272.7 | unvalued: unmodelled chance on hit |  |

## offhand (46 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 736.9 |  |  |  | 736.9 | 683.7 | 734.8 | 656.5 | 520.4 | 598.6 | 589.6 | top, top shield, guide |  |
| 2 | Crystalline Rampart (278658) | 732.7 |  |  |  | 732.7 | 702.2 | 731.2 | 658.9 | 522.0 | 599.2 | 591.1 | top, top shield, current | yes |
| 3 | The Immovable Object (19321) | 698.1 |  |  |  | 698.1 | 642.5 | 694.0 | 615.9 | 477.5 | 572.2 | 565.0 | top, top shield, guide |  |
| 4 | Barrow Bastion (278992) | 688.3 |  |  |  | 688.3 | 632.5 | 684.0 | 637.5 | 503.8 | 575.5 | 561.3 | top, top shield |  |
| 5 | Intricately Runed Shield (18696) | 651.6 |  |  |  | 651.6 | 600.7 | 648.1 | 576.2 | 449.4 | 538.5 | 532.7 | top, top shield, guide |  |
| 6 | Skullflame Shield (1168) | 582.8 | 66.2 |  |  | 649.1 | 606.2 | 649.8 | 589.4 | 468.2 | 536.1 | 531.6 | top, top shield, guide |  |
| 7 | Bulwark of Lost Seasons (278216) | 643.0 |  |  |  | 643.0 | 591.0 | 638.1 | 589.6 | 471.8 | 537.5 | 525.9 | top, top shield |  |
| 8 | Draconian Aegis of the Legion (22336) | 628.8 |  |  |  | 628.8 | 584.5 | 627.4 | 562.3 | 444.7 | 513.9 | 507.2 | top, top shield, guide |  |
| 9 | Barrier Shield (18499) | 612.1 |  |  |  | 612.1 | 560.7 | 619.5 | 560.2 | 453.5 | 505.8 | 496.7 | top, top shield, guide |  |
| 10 | Bloodfur Bulwark (280063) | 604.3 |  |  |  | 604.3 | 554.2 | 611.7 | 555.4 | 451.0 | 494.0 | 483.3 | top, top shield, guide |  |
| 11 | Avalanchion's Stony Hide (18673) | 611.2 |  |  |  | 611.2 | 563.5 | 608.0 | 540.6 | 419.4 | 495.4 | 488.0 | top, top shield |  |
| 12 | Petrified Bark Shield (18352) | 603.2 |  |  |  | 603.2 | 554.6 | 599.6 | 530.1 | 409.0 | 496.6 | 491.9 | top, top shield |  |
| 13 | Draconian Deflector (12602) | 592.9 |  |  |  | 592.9 | 545.4 | 590.0 | 549.5 | 437.9 | 497.6 | 488.1 | top, top shield, guide |  |
| 14 | Plague Defiled Buckler (276456) | 592.3 |  |  |  | 592.3 | 549.4 | 590.3 | 528.4 | 415.5 | 480.9 | 474.3 | top |  |
| 15 | Sacred Protector (16998) | 591.1 |  |  |  | 591.1 | 547.4 | 589.6 | 523.8 | 406.4 | 472.2 | 464.2 | top, guide |  |
| 16 | Darrowshire Strongguard (14002) | 584.4 |  |  |  | 584.4 | 538.3 | 580.7 | 526.0 | 413.5 | 476.8 | 467.7 | top, guide |  |
| 17 | Dreadguard's Protector (18756) | 584.1 |  |  |  | 584.1 | 540.9 | 581.9 | 518.9 | 405.5 | 472.8 | 465.8 | top |  |
| 18 | Rattlecage Buckler (14528) | 581.7 |  |  |  | 581.7 | 539.9 | 580.9 | 516.2 | 402.3 | 468.3 | 461.5 | top |  |
| 19 | Argent Defender (13243) | 577.9 |  |  |  | 577.9 | 534.5 | 575.9 | 511.7 | 396.1 | 461.7 | 454.3 | top, guide |  |
| 20 | Raptorscale Bulwark (280014) | 576.0 |  |  |  | 576.0 | 532.0 | 573.1 | 518.7 | 406.3 | 470.8 | 462.9 | top |  |
| 24 | Masterwork Shield of Blocking (10271, suffix 1678) | 533.9 |  |  |  | 533.9 | 488.7 | 553.1 | 517.0 | 443.7 | 435.9 | 421.6 | top |  |
| 25 | Hyperion Shield of Blocking (10367, suffix 1677) | 533.9 |  |  |  | 533.9 | 488.7 | 553.1 | 517.0 | 443.7 | 435.9 | 421.6 | top |  |
| 25 | Hyperion Shield of Magic (10367, suffix 990400) | 568.3 |  |  |  | 568.3 | 528.6 | 567.3 | 508.1 | 402.6 | 467.4 | 462.2 | top |  |
| 25 | Hyperion Shield of the Defender (10367, suffix 990423) | 570.7 |  |  |  | 570.7 | 527.2 | 567.6 | 514.8 | 407.8 | 468.5 | 459.9 | top |  |
| 26 | Exalted Shield of Blocking (14982, suffix 1678) | 533.9 |  |  |  | 533.9 | 488.7 | 553.1 | 517.0 | 443.7 | 435.9 | 421.6 | top |  |
| 26 | Exalted Shield of Magic (14982, suffix 990400) | 568.3 |  |  |  | 568.3 | 528.6 | 567.3 | 508.1 | 402.6 | 467.4 | 462.2 | top |  |
| 26 | Exalted Shield of the Defender (14982, suffix 990423) | 570.7 |  |  |  | 570.7 | 527.2 | 567.6 | 514.8 | 407.8 | 468.5 | 459.9 | top |  |
| 28 | Observer's Shield (18485) | 568.8 |  |  |  | 568.8 | 568.5 | 567.4 | 510.5 | 398.0 | 461.8 | 456.2 | top, top shield, guide |  |
| 31 | Mercurial Guard of Blocking (10158, suffix 1678) | 525.2 |  |  |  | 525.2 | 480.7 | 544.4 | 509.3 | 437.8 | 428.6 | 414.4 | top |  |
| 33 | Garrett Family Crest (13083) | 553.4 |  |  |  | 553.4 | 513.7 | 554.7 | 494.9 | 383.9 | 446.1 | 439.2 | guide |  |
| 36 | Demon Guard of Blocking (10366, suffix 1675) | 515.1 |  |  |  | 515.1 | 472.8 | 529.2 | 489.4 | 412.0 | 419.3 | 407.3 | top |  |
| 51 | Blackskull Shield (1169) | 500.2 |  |  |  | 500.2 | 493.1 | 517.1 | 463.8 | 367.8 | 424.2 | 422.1 | guide |  |
| 92 | Therazane's Touch (19315) | 86.7 |  |  |  | 86.7 | 84.8 | 87.4 | 86.7 | 83.2 | 87.0 | 87.3 | top held |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 85.6 |  |  |  | 85.6 | 83.4 | 86.7 | 83.7 | 77.5 | 80.3 | 79.4 | top held, unvalued: unmodelled use |  |
| 94 | Tome of the Lost (22253) | 79.0 |  |  |  | 79.0 | 76.4 | 79.5 | 77.2 | 71.1 | 73.7 | 72.8 | top held |  |
| 95 | Despair's End (278405) | 77.0 |  |  |  | 77.0 | 73.8 | 77.4 | 73.8 | 65.6 | 67.5 | 65.7 | top held |  |
| 96 | Tome of the Darkspear Prophecy (272087) | 76.6 |  |  |  | 76.6 | 72.4 | 76.4 | 72.9 | 63.4 | 65.1 | 62.8 | top held |  |
| 97 | Brightly Glowing Stone (18523) | 72.8 |  |  |  | 72.8 | 68.6 | 72.2 | 69.8 | 61.4 | 63.3 | 61.4 | top held |  |
| 98 | Faintly Glowing Orb (279912) | 72.7 |  |  |  | 72.7 | 68.7 | 72.2 | 69.9 | 61.9 | 63.9 | 62.2 | top held |  |
| 99 | Lei of the Lifegiver (19312) | 69.2 |  |  |  | 69.2 | 65.7 | 68.9 | 66.9 | 59.8 | 61.8 | 60.3 | top held |  |
| 100 | Obsidian Bauble (18316) | 63.0 |  |  |  | 63.0 | 61.9 | 64.1 | 61.2 | 59.8 | 62.7 | 62.9 | top held |  |
| 101 | Spirit of Aquementas (11904) | 62.8 |  |  |  | 62.8 | 61.4 | 63.3 | 62.8 | 60.3 | 63.0 | 63.2 | top held |  |
| 104 | Eternal Rod of the Monkey (15989, suffix 614) | 53.1 |  |  |  | 53.1 | 51.7 | 57.8 | 62.6 | 54.6 | 48.6 | 44.6 | top held |  |
| 133 | Furbolg Medicine Pouch (16768) | 30.6 |  |  |  | 30.6 | 28.1 | 30.1 | 28.5 | 23.4 | 23.8 | 22.4 | unvalued: unmodelled use |  |
| 137 | Book of the Dead (13353) | 25.9 |  |  |  | 25.9 | 25.1 | 26.6 | 24.0 | 20.2 | 20.5 | 19.3 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -26.0 |  |  |  | -26.0 | -27.5 | -32.8 | -42.3 | -38.9 | -30.1 | -26.8 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 84.7 |  |  |  | 84.7 | 74.5 | 82.4 | 71.9 | 56.3 | 86.0 | 87.4 | top, current | yes |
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

