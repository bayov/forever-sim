# Shortlist: paladin_protection_max_survival

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `386ba774ffe4bdac4a79`, in 31m57s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.3% (below 8% hit), Defense 405.0 (below 440 Defense), miss+dodge+parry+block 61.8% (below uncrushable).

Final set: hit 7.3% (below 8% hit), Defense 414.0 (below 440 Defense), miss+dodge+parry+block 64.3% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 35.2923, Parry 34.3184, Hit 14.8687, Block 12.8340, Expertise 12.3985, Crit 8.6601
- below 8% hit: Dodge 36.0371, Parry 35.7238, Hit 27.0846, Expertise 23.3384, Block 11.2095, Crit 10.4390
- above 8% hit: Dodge 29.8974, Parry 28.9948, Block 13.4839, Expertise 11.8855, Crit 11.5703, MeleeHaste 8.8084
- below 440 Defense: Parry 40.9170, Dodge 40.6349, Block 18.9644, Expertise 16.0478, Hit 14.0216, Crit 10.5107
- above 440 Defense: Dodge 36.2797, Parry 35.2834, Hit 15.9096, Expertise 14.2336, Crit 12.6078, Block 12.0068
- below uncrushable: Parry 22.7814, Dodge 21.6938, Expertise 10.3769, Crit 9.4726, Hit 8.0058, SpellHaste -7.6627
- above uncrushable: Parry 22.6421, Dodge 21.6128, Expertise 13.1158, Crit 9.5101, Hit 8.1171, MeleeHaste 7.0356

## head (46 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 238.9 |  |  | 16.8 | 255.8 | 256.0 | 251.0 | 267.1 | 247.3 | 209.6 | 206.5 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Helm of the Unbreakable (278315) | 217.4 |  |  |  | 217.4 | 240.3 | 208.1 | 222.3 | 211.5 | 191.2 | 195.1 | top |  |
| 3 | Vanguard Greathelm (279490) | 230.2 |  |  |  | 230.2 | 237.1 | 222.4 | 229.0 | 222.4 | 208.9 | 207.4 | top |  |
| 4 | Crown of the Crescent Hunt (278302) | 204.7 |  |  |  | 204.7 | 222.2 | 178.0 | 209.6 | 193.2 | 164.5 | 162.2 | top |  |
| 5 | Judgement Crown (16955) | 198.2 |  |  |  | 198.2 | 203.6 | 196.7 | 195.0 | 188.5 | 191.9 | 188.7 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 6 | Stalwart Helm (250599) | 168.9 |  |  |  | 168.9 | 203.3 | 150.3 | 166.1 | 166.3 | 152.1 | 152.4 | top, guide |  |
| 7 | Helm of the Empty Vessel (278432) | 181.8 |  |  |  | 181.8 | 199.7 | 178.1 | 181.2 | 175.3 | 175.5 | 176.3 | top |  |
| 8 | Soulforge Faceguard (226989) | 183.4 |  |  | 9.1 | 192.4 | 195.3 | 186.2 | 189.0 | 184.4 | 179.2 | 176.6 | top, guide |  |
| 9 | Enriched Thorium Helm (250597) | 187.0 |  |  |  | 187.0 | 194.1 | 180.4 | 188.3 | 181.7 | 164.4 | 164.3 | top, guide |  |
| 10 | Greathelm of the Colossus (278258) | 172.3 |  |  |  | 172.3 | 192.3 | 158.3 | 166.3 | 162.8 | 161.2 | 161.4 | top |  |
| 11 | Helm of Awareness (18313) | 179.3 |  |  |  | 179.3 | 185.3 | 165.7 | 185.9 | 173.7 | 149.3 | 149.1 | top |  |
| 12 | Justice Crown (280930) | 171.9 |  |  | 8.0 | 180.0 | 184.9 | 177.9 | 175.5 | 171.9 | 176.2 | 173.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Mask of the Dreadmother (278936) | 175.7 |  |  |  | 175.7 | 178.7 | 161.0 | 182.7 | 169.4 | 136.7 | 136.3 | top |  |
| 14 | Enchanted Thorium Helm (12620) | 177.4 |  |  |  | 177.4 | 182.6 | 169.3 | 178.5 | 170.9 | 152.6 | 152.4 | top, guide |  |
| 15 | Helm of the Executioner (22411) | 156.0 |  |  |  | 156.0 | 180.2 | 137.6 | 149.8 | 148.3 | 142.1 | 142.3 | top, guide |  |
| 16 | Lionheart Helm (12640) | 145.7 |  |  |  | 145.7 | 179.7 | 132.7 | 145.6 | 149.6 | 131.2 | 131.5 | top, guide |  |
| 17 | Helm of Valor (16731) | 166.2 |  |  | 6.7 | 172.8 | 179.1 | 164.5 | 170.2 | 161.1 | 160.9 | 160.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Mask of Festering Madness (278237) | 161.7 |  |  |  | 161.7 | 178.9 | 137.2 | 166.6 | 151.6 | 125.9 | 125.6 | top |  |
| 19 | The Black Helm (276071) | 169.2 |  |  |  | 169.2 | 174.3 | 161.5 | 169.7 | 162.6 | 146.8 | 146.7 | top, guide |  |
| 20 | Howling Peak Helm (279515) | 169.5 |  |  |  | 169.5 | 169.5 | 157.5 | 174.0 | 158.3 | 143.1 | 139.6 | top |  |
| 21 | Exalted Helmet of the Defender (14979, suffix 990598) | 163.6 |  |  |  | 163.6 | 168.9 | 157.2 | 164.9 | 158.5 | 141.5 | 141.4 | top |  |
| 21 | Exalted Helmet of the Monkey (14979, suffix 638) | 168.2 |  |  |  | 168.2 | 173.5 | 158.0 | 169.8 | 156.1 | 148.0 | 147.7 | top |  |
| 22 | Roostkeeper's Visage (278273) | 161.1 |  |  |  | 161.1 | 173.4 | 149.9 | 167.1 | 159.1 | 130.3 | 132.6 | top |  |
| 24 | Helm of Narv (2245) | 163.9 |  |  |  | 163.9 | 168.1 | 151.3 | 164.2 | 151.8 | 144.1 | 143.8 | top |  |
| 25 | Hyperion Helm of Agility (10388, suffix 370) | 159.3 |  |  |  | 159.3 | 164.7 | 149.4 | 166.2 | 148.2 | 132.1 | 131.6 | top |  |
| 25 | Hyperion Helm of the Defender (10388, suffix 990598) | 162.5 |  |  |  | 162.5 | 167.7 | 156.0 | 163.8 | 157.4 | 140.5 | 140.3 | guide |  |
| 26 | Crown of Vigilance (278451) | 164.5 |  |  |  | 164.5 | 167.4 | 166.0 | 161.4 | 160.8 | 162.2 | 158.0 | top |  |
| 27 | Soulforge Greathelm (226976) | 154.1 |  |  | 9.1 | 163.2 | 166.8 | 163.4 | 161.5 | 159.3 | 159.7 | 156.7 | top |  |
| 28 | Justice Headpiece (280936) | 160.5 |  |  | 2.7 | 163.2 | 166.7 | 161.6 | 158.7 | 155.3 | 158.8 | 155.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 29 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 161.0 |  |  |  | 161.0 | 166.0 | 154.8 | 163.4 | 155.7 | 137.0 | 136.9 | guide |  |
| 31 | Crown of the Blackmaw (278960) | 155.7 |  |  |  | 155.7 | 164.3 | 154.2 | 152.4 | 149.6 | 152.6 | 152.7 | top |  |
| 33 | Lightforge Helm (16727) | 150.1 |  |  | 11.2 | 161.3 | 160.0 | 154.6 | 159.7 | 150.4 | 149.7 | 146.4 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Grand Crusader's Helm (18718) | 147.7 |  |  |  | 147.7 | 154.7 | 145.1 | 145.5 | 138.0 | 141.5 | 141.6 | guide |  |
| 42 | Soulforge Crown (226981) | 139.4 |  |  | 9.1 | 148.4 | 153.6 | 150.5 | 147.0 | 146.1 | 145.5 | 143.1 | set partner |  |
| 43 | Beaststalker's Cap (16677) | 143.2 |  |  | 6.1 | 149.3 | 150.5 | 139.4 | 152.0 | 139.7 | 128.8 | 126.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Blessed Plate Helm (250593) | 117.9 |  |  | 13.8 | 131.8 | 139.1 | 130.6 | 129.7 | 126.6 | 129.0 | 129.0 | set partner |  |
| 60 | Imperial Plate Helm (12427) | 112.0 |  |  | 19.0 | 131.1 | 136.4 | 127.8 | 127.2 | 123.5 | 128.1 | 128.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Shadowcraft Cap (16707) | 120.1 |  |  | 6.1 | 126.2 | 129.3 | 115.5 | 129.8 | 117.6 | 105.4 | 105.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Coif of Elements (16667) | 89.8 |  |  | 11.2 | 101.0 | 101.2 | 100.5 | 98.9 | 97.8 | 98.6 | 95.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Defias Enforcer's Mask (287019) | 73.8 |  |  |  | 73.8 | 86.7 | 69.4 | 74.4 | 71.2 | 69.7 | 72.4 | unvalued: set not in the sim |  |
| 154 | Dreadmist Mask (16698) | 56.3 |  |  | 11.2 | 67.6 | 65.6 | 66.7 | 66.1 | 66.6 | 65.9 | 62.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Wildheart Cowl (16720) | 50.6 |  |  | 13.0 | 63.6 | 62.5 | 63.7 | 62.7 | 62.4 | 61.5 | 58.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Magister's Crown (16686) | 45.0 |  |  | 11.2 | 56.2 | 52.0 | 56.2 | 54.7 | 55.9 | 55.8 | 51.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Crown (16693) | 44.7 |  |  | 11.2 | 55.9 | 53.1 | 55.6 | 54.6 | 55.2 | 54.4 | 51.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Twilight Cultist Cowl (20408) | 10.0 |  |  |  | 10.0 | 10.5 | 10.0 | 9.7 | 9.3 | 9.7 | 9.7 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 95.7 |  |  |  | 95.7 | 96.9 | 84.8 | 102.2 | 95.4 | 69.1 | 68.9 | top, current | yes |
| 2 | Talisman of Evasion (13177) | 87.5 |  |  |  | 87.5 | 88.3 | 76.8 | 99.5 | 88.6 | 52.5 | 52.1 | top, guide |  |
| 3 | Hunter's Trophy (278980) | 79.0 |  |  |  | 79.0 | 99.2 | 57.5 | 80.0 | 76.4 | 56.5 | 56.4 | top |  |
| 4 | Evil Eye Pendant (18381) | 77.7 |  |  |  | 77.7 | 77.9 | 69.4 | 87.1 | 76.6 | 47.5 | 47.1 | top |  |
| 5 | Locket of Forbidden Love (279498) | 72.9 |  |  |  | 72.9 | 87.0 | 71.2 | 81.1 | 77.0 | 62.4 | 65.0 | top |  |
| 6 | Amulet of the Darkmoon (19491) | 79.2 |  |  |  | 79.2 | 80.7 | 70.0 | 83.8 | 73.3 | 61.1 | 60.8 | top |  |
| 7 | Great Bear's Mark (278323) | 71.3 |  |  |  | 71.3 | 82.9 | 65.5 | 76.3 | 72.0 | 56.3 | 58.9 | top |  |
| 8 | Skywarden Pendant (278298) | 68.4 |  |  |  | 68.4 | 82.1 | 54.5 | 71.7 | 67.6 | 49.7 | 49.6 | top |  |
| 9 | Horn of Ve'han (275736) | 61.2 |  |  |  | 61.2 | 77.0 | 45.2 | 62.3 | 62.7 | 39.9 | 40.0 | top, guide |  |
| 10 | Gorget of Remorse (278475) | 55.2 |  |  |  | 55.2 | 74.4 | 46.7 | 56.8 | 55.1 | 48.7 | 51.8 | top |  |
| 11 | Onyxia Tooth Pendant (18404) | 58.6 |  |  |  | 58.6 | 73.0 | 48.0 | 60.7 | 60.8 | 45.7 | 45.7 | top |  |
| 12 | Verek's Collar (11755) | 65.3 |  |  |  | 65.3 | 66.4 | 57.3 | 71.8 | 66.1 | 44.1 | 44.0 | top, guide |  |
| 13 | Prismatic Pendant of Eluding (12048, suffix 1773) | 61.8 |  |  |  | 61.8 | 62.9 | 53.1 | 70.0 | 60.8 | 40.0 | 39.8 | top |  |
| 14 | Jungle Necklace of Eluding (12046, suffix 1769) | 58.9 |  |  |  | 58.9 | 59.9 | 50.5 | 66.7 | 58.1 | 38.0 | 37.8 | top |  |
| 15 | Medallion of Grand Marshal Morris (13091) | 60.4 |  |  |  | 60.4 | 59.9 | 55.1 | 66.3 | 62.5 | 36.3 | 36.1 | top, guide |  |
| 16 | Scout's Medallion (19534) | 62.3 |  |  |  | 62.3 | 63.0 | 54.9 | 65.6 | 57.5 | 48.0 | 47.8 | top |  |
| 17 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 55.9 |  |  |  | 55.9 | 57.0 | 48.0 | 63.4 | 55.4 | 36.0 | 35.8 | top |  |
| 18 | Swamp Pendant of Eluding (12045, suffix 1766) | 55.9 |  |  |  | 55.9 | 57.0 | 48.0 | 63.4 | 55.4 | 36.0 | 35.8 | top |  |
| 19 | King's Covenant (278495) | 48.0 |  |  |  | 48.0 | 63.2 | 38.0 | 47.6 | 50.3 | 40.0 | 39.3 | top |  |
| 20 | Arctic Pendant of Eluding (12044, suffix 1764) | 53.0 |  |  |  | 53.0 | 54.0 | 45.4 | 60.2 | 52.7 | 33.9 | 33.7 | top |  |
| 21 | Pendant of Celerity (22340) | 44.4 |  |  |  | 44.4 | 57.0 | 31.3 | 46.6 | 43.2 | 28.4 | 28.3 | top |  |
| 24 | Obsidian Pendant of Eluding (12035, suffix 1760) | 50.0 |  |  |  | 50.0 | 51.0 | 42.8 | 56.9 | 49.9 | 31.9 | 31.7 | top |  |
| 25 | Granite Necklace of Eluding (12036, suffix 1760) | 50.0 |  |  |  | 50.0 | 51.0 | 42.8 | 56.9 | 49.9 | 31.9 | 31.7 | top |  |
| 26 | Artifact Seeker's Pendant (277202) | 53.5 |  |  |  | 53.5 | 54.5 | 47.6 | 54.1 | 49.4 | 45.2 | 45.1 | top |  |
| 30 | Shockseed Amulet (278546) | 48.8 |  |  |  | 48.8 | 52.7 | 49.7 | 50.1 | 52.2 | 49.9 | 50.0 | top |  |
| 32 | Whisperchain Amulet (278453) | 49.3 |  |  |  | 49.3 | 51.2 | 49.9 | 50.4 | 49.5 | 47.3 | 47.3 | top |  |
| 35 | Nacreous Shell Necklace (22403) | 38.7 |  |  |  | 38.7 | 50.3 | 28.4 | 37.0 | 39.3 | 31.3 | 30.3 | guide |  |
| 36 | Woven Ivy Necklace (19159) | 47.7 |  |  |  | 47.7 | 48.5 | 42.3 | 49.2 | 44.0 | 38.8 | 38.6 | top |  |
| 38 | Orb of the Darkmoon (19426) | 44.9 |  |  |  | 44.9 | 47.7 | 43.2 | 44.3 | 44.2 | 43.2 | 43.3 | top, guide |  |
| 52 | Archlight Talisman (15856) | 29.2 |  |  |  | 29.2 | 28.6 | 28.3 | 28.4 | 28.9 | 28.7 | 27.3 | guide |  |
| 53 | Beads of Ogre Mojo (22149) | 28.8 |  |  |  | 28.8 | 27.8 | 28.2 | 28.1 | 28.8 | 28.3 | 26.7 | guide |  |
| 76 | Lei of Lilies (1315) | 17.6 |  |  |  | 17.6 | 18.2 | 16.3 | 16.9 | 16.5 | 16.0 | 16.0 | unvalued: unmodelled use |  |
| 77 | Drakefire Amulet (16309) | 18.0 |  |  |  | 18.0 | 18.2 | 16.2 | 16.7 | 16.5 | 17.4 | 17.4 | guide |  |
| 87 | Lady Alizabeth's Pendant (13002) | 14.0 |  |  |  | 14.0 | 14.6 | 13.1 | 13.6 | 13.2 | 12.6 | 12.6 | guide |  |

## shoulder (42 of 2199 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 221.7 |  |  |  | 221.7 | 240.7 | 210.6 | 230.3 | 214.7 | 187.0 | 189.7 | top, current | yes |
| 2 | Justice Pauldrons (280942) | 198.1 |  |  | 16.8 | 214.9 | 219.6 | 210.4 | 213.2 | 208.3 | 202.2 | 200.0 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Defiler's Plate Spaulders (20212) | 183.0 |  |  | 4.4 | 187.3 | 194.2 | 177.3 | 188.0 | 174.6 | 168.3 | 168.1 | top |  |
| 4 | Justice Pauldrons (273918) | 172.0 |  |  | 16.8 | 188.8 | 193.0 | 185.0 | 187.1 | 183.1 | 178.5 | 176.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Drake Root Pauldrons (278394) | 182.3 |  |  |  | 182.3 | 189.6 | 173.4 | 183.0 | 169.8 | 164.3 | 164.0 | top |  |
| 6 | Justice Spaulders (280929) | 158.7 |  |  | 8.0 | 166.7 | 185.1 | 154.8 | 162.1 | 160.5 | 156.0 | 154.3 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Defiler's Lamellar Spaulders (20184) | 175.0 |  |  |  | 175.0 | 179.7 | 166.4 | 176.2 | 163.4 | 156.5 | 154.8 | top |  |
| 8 | Stockade Pauldrons (14552) | 172.3 |  |  |  | 172.3 | 177.5 | 165.0 | 175.1 | 168.0 | 145.5 | 145.4 | top, guide |  |
| 9 | Soulforge Pauldrons (226987) | 161.0 |  |  | 9.1 | 170.0 | 171.3 | 166.5 | 175.5 | 163.8 | 142.6 | 140.8 | top, guide |  |
| 10 | Pauldrons of Zin-Azshari (278526) | 158.0 |  |  |  | 158.0 | 174.5 | 155.9 | 158.2 | 152.9 | 152.7 | 153.7 | top |  |
| 11 | Spaulders of the King's Hunt (278410) | 154.0 |  |  |  | 154.0 | 168.2 | 135.0 | 155.6 | 146.0 | 127.4 | 125.1 | top |  |
| 12 | Spaulders of Valor (16733) | 156.3 |  |  | 6.7 | 163.0 | 168.1 | 155.0 | 164.6 | 154.7 | 142.4 | 142.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Darkspear Epaulets (272106) | 159.3 |  |  |  | 159.3 | 165.0 | 150.3 | 166.8 | 152.3 | 133.7 | 133.3 | top |  |
| 14 | Mantle of the Greatstag (278212) | 157.3 |  |  |  | 157.3 | 159.4 | 144.3 | 164.6 | 153.0 | 119.1 | 118.8 | top |  |
| 15 | Darkspear Mantle (272107) | 153.2 |  |  |  | 153.2 | 161.5 | 152.1 | 150.2 | 148.4 | 150.4 | 150.4 | top |  |
| 16 | Lightforge Spaulders (16729) | 135.2 |  |  | 11.2 | 146.4 | 160.4 | 134.0 | 143.5 | 139.5 | 133.2 | 131.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Justice Spaulders (273910) | 135.6 |  |  | 8.0 | 143.7 | 159.0 | 133.9 | 139.7 | 138.3 | 134.7 | 133.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 18 | Darkspear Spaulders (272108) | 151.0 |  |  |  | 151.0 | 158.7 | 149.0 | 147.4 | 145.0 | 148.0 | 148.1 | top |  |
| 19 | Justice Epaulets (280935) | 146.7 |  |  | 2.7 | 149.4 | 155.6 | 150.9 | 147.5 | 146.0 | 146.5 | 144.8 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Ebonsteel Spaulders (12557) | 146.0 |  |  |  | 146.0 | 151.8 | 139.9 | 144.7 | 135.8 | 134.6 | 134.5 | top, guide |  |
| 21 | Soulforge Spaulders (226969) | 127.9 |  |  | 9.1 | 137.0 | 151.7 | 135.2 | 137.5 | 132.6 | 132.4 | 133.6 | top, guide |  |
| 22 | Defiler's Chain Pauldrons (20158) | 142.6 |  |  | 4.4 | 146.9 | 147.2 | 137.4 | 149.5 | 137.5 | 126.9 | 124.2 | top |  |
| 23 | Bleak Eye Shoulderplates (280075) | 144.5 |  |  |  | 144.5 | 147.0 | 137.8 | 145.1 | 135.0 | 129.5 | 127.5 | top |  |
| 24 | Patient Terror Pauldrons (278425) | 141.3 |  |  |  | 141.3 | 145.7 | 142.0 | 138.7 | 137.8 | 139.1 | 136.9 | top |  |
| 25 | Skullforged Pauldrons (278925) | 141.2 |  |  |  | 141.2 | 141.1 | 132.5 | 145.2 | 132.2 | 119.7 | 116.5 | top |  |
| 26 | Warder's Pauldrons (250578) | 140.9 |  |  |  | 140.9 | 144.8 | 134.8 | 144.9 | 138.6 | 114.9 | 114.8 | top, guide |  |
| 29 | Bile-etched Spaulders (18384) | 137.8 |  |  |  | 137.8 | 141.0 | 133.7 | 139.5 | 133.7 | 118.8 | 117.5 | guide |  |
| 38 | Slamshot Shoulders (13166) | 123.5 |  |  |  | 123.5 | 134.4 | 115.1 | 118.6 | 115.9 | 116.8 | 116.9 | guide |  |
| 41 | Justice Epaulets (273914) | 123.6 |  |  | 2.7 | 126.3 | 131.6 | 128.1 | 124.9 | 123.9 | 124.0 | 122.7 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 50 | Soulforge Epaulets (226979) | 110.9 |  |  | 9.1 | 119.9 | 123.1 | 119.4 | 117.1 | 114.3 | 116.8 | 115.0 | set partner |  |
| 60 | Shadowcraft Spaulders (16708) | 104.2 |  |  | 6.1 | 110.3 | 114.9 | 98.7 | 115.3 | 103.0 | 87.9 | 87.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Beaststalker's Mantle (16679) | 105.7 |  |  | 6.1 | 111.8 | 113.6 | 105.5 | 112.3 | 104.7 | 99.6 | 98.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Blessed Plate Pauldrons (250586) | 91.4 |  |  | 13.8 | 105.3 | 110.6 | 104.2 | 103.3 | 100.8 | 103.1 | 103.1 | set partner |  |
| 71 | Imperial Plate Shoulders (12428) | 86.1 |  |  | 19.0 | 105.1 | 109.3 | 103.1 | 102.3 | 99.4 | 102.9 | 102.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 97 | Stormshroud Shoulders (15058) | 85.5 |  |  | 2.9 | 88.4 | 92.2 | 83.8 | 93.6 | 90.3 | 74.5 | 74.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Pauldrons of Elements (16669) | 70.9 |  |  | 11.2 | 82.1 | 82.2 | 81.0 | 80.0 | 78.8 | 81.2 | 79.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Dreadmist Mantle (16701) | 49.5 |  |  | 11.2 | 60.8 | 59.6 | 59.1 | 58.9 | 59.1 | 59.8 | 57.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Spaulders (16718) | 46.0 |  |  | 13.0 | 59.0 | 57.6 | 58.8 | 57.7 | 57.7 | 57.8 | 55.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Defias Enforcer's Shoulderpads (276741) | 51.3 |  |  |  | 51.3 | 53.9 | 50.1 | 50.1 | 50.0 | 50.1 | 50.1 | unvalued: set not in the sim |  |
| 187 | Magister's Mantle (16689) | 32.4 |  |  | 11.2 | 43.6 | 40.6 | 43.8 | 42.6 | 43.4 | 43.3 | 40.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Devout Mantle (16695) | 23.8 |  |  | 11.2 | 35.0 | 32.1 | 35.9 | 34.6 | 35.3 | 34.4 | 31.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Mantle (20406) | 9.2 |  |  |  | 9.2 | 9.7 | 9.2 | 9.0 | 8.6 | 9.0 | 9.0 | unvalued: set not in the sim |  |

## back (32 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 107.5 |  |  |  | 107.5 | 109.4 | 94.3 | 116.9 | 103.0 | 77.7 | 77.4 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 98.4 |  |  |  | 98.4 | 115.5 | 77.7 | 101.4 | 93.7 | 72.3 | 72.1 | top |  |
| 3 | Cloak of the Verdant Conclave (278446) | 85.0 |  |  |  | 85.0 | 103.3 | 79.3 | 94.1 | 87.8 | 64.2 | 68.5 | top |  |
| 4 | Regent's Veil (278550) | 83.7 |  |  |  | 83.7 | 96.8 | 68.6 | 82.7 | 82.1 | 65.8 | 65.8 | top |  |
| 5 | Cloak of the Unerring (278412) | 73.9 |  |  |  | 73.9 | 88.0 | 59.3 | 73.5 | 70.7 | 59.5 | 59.5 | top |  |
| 6 | Phantom Commander Cloak (278259) | 78.0 |  |  |  | 78.0 | 79.5 | 69.4 | 84.9 | 72.3 | 56.7 | 56.3 | top |  |
| 7 | Astral Veil (278539) | 65.5 |  |  |  | 65.5 | 79.5 | 53.9 | 63.4 | 65.7 | 56.9 | 55.7 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 70.6 |  |  |  | 70.6 | 71.7 | 63.0 | 74.2 | 65.2 | 55.3 | 55.0 | top |  |
| 9 | Stalwart Cloak (272415) | 59.2 |  |  |  | 59.2 | 72.6 | 47.2 | 56.0 | 56.8 | 50.9 | 51.0 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 68.8 |  |  |  | 68.8 | 68.2 | 62.8 | 70.4 | 64.3 | 57.9 | 56.2 | top |  |
| 11 | Redoubt Cloak (18495) | 67.6 |  |  |  | 67.6 | 67.8 | 62.1 | 70.3 | 67.1 | 50.0 | 49.9 | top, guide |  |
| 12 | Decayer's Drape (278270) | 54.6 |  |  |  | 54.6 | 69.6 | 44.6 | 54.4 | 56.2 | 49.2 | 49.3 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 66.8 |  |  |  | 66.8 | 68.5 | 61.0 | 67.1 | 61.8 | 58.1 | 58.0 | top |  |
| 14 | Eskhandar's Pelt (18204) | 52.5 |  |  |  | 52.5 | 67.4 | 44.0 | 52.0 | 55.4 | 45.4 | 45.6 | top |  |
| 15 | Blisterbane Wrap (12552) | 60.6 |  |  |  | 60.6 | 61.0 | 54.6 | 65.2 | 55.3 | 45.5 | 45.2 | top |  |
| 16 | Predator's Shroud (287044) | 60.7 |  |  |  | 60.7 | 61.8 | 54.7 | 61.5 | 56.1 | 51.3 | 51.2 | top |  |
| 17 | The Emperor's New Cape (11930) | 59.3 |  |  |  | 59.3 | 60.2 | 53.3 | 59.5 | 54.6 | 50.9 | 50.7 | top |  |
| 18 | Cape of the Black Baron (13340) | 55.2 |  |  |  | 55.2 | 56.5 | 49.5 | 59.6 | 51.3 | 41.0 | 40.8 | top |  |
| 19 | Cloak of Warding (18413) | 55.8 |  |  |  | 55.8 | 57.3 | 53.9 | 58.5 | 55.2 | 43.0 | 42.9 | top |  |
| 20 | Master's Cloak of the Defender (10249, suffix 990424) | 52.0 |  |  |  | 52.0 | 52.9 | 48.4 | 53.3 | 51.4 | 41.6 | 41.6 | top |  |
| 20 | Master's Cloak of the Monkey (10249, suffix 611) | 53.7 |  |  |  | 53.7 | 54.6 | 48.2 | 55.4 | 49.6 | 43.9 | 43.7 | top |  |
| 21 | Masterwork Cape of the Monkey (10267, suffix 611) | 53.7 |  |  |  | 53.7 | 54.6 | 48.2 | 55.4 | 49.6 | 43.9 | 43.7 | top |  |
| 22 | Supreme Cape of the Monkey (15437, suffix 611) | 53.7 |  |  |  | 53.7 | 54.6 | 48.2 | 55.4 | 49.6 | 43.9 | 43.7 | top |  |
| 23 | Howler's Furs (272414) | 41.9 |  |  |  | 41.9 | 55.2 | 30.8 | 39.9 | 41.1 | 33.9 | 34.1 | top |  |
| 25 | Adventurer's Cape of the Defender (10258, suffix 990424) | 52.0 |  |  |  | 52.0 | 52.9 | 48.4 | 53.3 | 51.4 | 41.6 | 41.6 | top |  |
| 30 | Arcanoweave Cloak (272411) | 41.3 |  |  |  | 41.3 | 54.1 | 32.5 | 40.6 | 42.9 | 34.1 | 33.1 | guide |  |
| 31 | Bloodmoon Cloak (12967) | 52.6 |  |  |  | 52.6 | 53.3 | 48.5 | 52.6 | 50.5 | 44.5 | 44.4 | top, guide |  |
| 33 | Sapphiron Drape (17078) | 51.2 |  |  |  | 51.2 | 52.7 | 52.0 | 51.4 | 52.4 | 50.9 | 49.4 | top |  |
| 34 | Cloak of the Tidemistress (276737) | 45.6 |  |  |  | 45.6 | 52.7 | 38.5 | 43.1 | 43.1 | 40.9 | 41.0 | guide |  |
| 43 | Drape of the Black Thorn (278215) | 47.2 |  |  |  | 47.2 | 50.1 | 47.2 | 47.0 | 48.3 | 46.5 | 46.5 | top |  |
| 53 | Fel Cape (279269) | 45.4 |  |  |  | 45.4 | 47.9 | 45.4 | 45.0 | 46.5 | 45.1 | 45.2 | top, guide |  |
| 55 | Regal Direhorn Drape (280045) | 44.2 |  |  |  | 44.2 | 46.4 | 42.0 | 42.9 | 42.3 | 42.8 | 42.8 | guide |  |

## chest (42 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 287.5 |  |  |  | 287.5 | 299.2 | 279.6 | 285.3 | 277.1 | 270.9 | 270.8 | top |  |
| 2 | Justice Chestguard (280941) | 269.3 |  |  | 16.8 | 286.1 | 287.1 | 281.0 | 298.5 | 275.7 | 234.5 | 231.5 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Convergence Plate (278500) | 231.3 |  |  |  | 231.3 | 252.9 | 227.1 | 230.3 | 221.9 | 223.6 | 224.7 | top |  |
| 4 | Breastplate of the Chromatic Flight (12895) | 243.6 |  |  |  | 243.6 | 251.6 | 230.7 | 246.3 | 230.5 | 211.2 | 210.9 | top, guide |  |
| 5 | Justice Breastplate (280928) | 218.4 |  |  | 8.0 | 226.4 | 250.5 | 222.7 | 226.6 | 218.6 | 218.6 | 220.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Ironoak Breastplate (278207) | 241.2 |  |  |  | 241.2 | 248.1 | 230.3 | 241.2 | 231.4 | 210.1 | 210.0 | top |  |
| 7 | Soulforge Chestguards (226992) | 217.2 |  |  | 9.1 | 226.3 | 243.3 | 219.9 | 228.0 | 220.1 | 208.0 | 208.6 | top, guide |  |
| 8 | Warrior's Embrace (10845) | 223.8 |  |  |  | 223.8 | 229.9 | 208.2 | 235.3 | 218.6 | 176.2 | 175.8 | top |  |
| 9 | Warplate of Burden (278452) | 222.3 |  |  |  | 222.3 | 234.5 | 216.8 | 228.1 | 212.4 | 199.5 | 199.2 | top |  |
| 10 | Deathbone Chestplate (14624) | 211.9 |  |  | 14.8 | 226.7 | 229.3 | 218.2 | 233.8 | 223.7 | 183.5 | 181.7 | top, guide |  |
| 11 | Scarletfang Vest (278935) | 187.9 |  |  |  | 187.9 | 227.6 | 154.6 | 201.2 | 181.5 | 136.6 | 139.2 | top |  |
| 12 | Dynastic Breastplate (279486) | 199.3 |  |  |  | 199.3 | 226.0 | 187.5 | 195.6 | 195.4 | 187.2 | 187.5 | top |  |
| 13 | Ornate Adamantium Breastplate (15413) | 218.0 |  |  |  | 218.0 | 225.3 | 210.3 | 219.1 | 209.5 | 189.9 | 189.7 | top, guide |  |
| 14 | Kromcrush's Chestplate (18503) | 206.3 |  |  |  | 206.3 | 213.7 | 199.5 | 208.3 | 198.8 | 178.5 | 178.3 | top |  |
| 15 | Enriched Thorium Breastplate (250595) | 206.5 |  |  |  | 206.5 | 213.6 | 198.9 | 207.4 | 199.5 | 181.2 | 181.0 | top, guide |  |
| 16 | Cuirass of the Broken Oath (278275) | 202.9 |  |  |  | 202.9 | 207.1 | 194.8 | 209.5 | 196.1 | 177.1 | 174.2 | top |  |
| 17 | Enchanted Thorium Breastplate (12618) | 200.0 |  |  |  | 200.0 | 206.3 | 191.8 | 200.4 | 192.0 | 174.6 | 174.4 | top, guide |  |
| 18 | Tunic of the Restless (278449) | 188.1 |  |  |  | 188.1 | 206.3 | 160.9 | 194.0 | 175.4 | 147.1 | 146.7 | top |  |
| 19 | Justice Tunic (280934) | 193.6 |  |  | 2.7 | 196.3 | 202.3 | 197.6 | 192.6 | 190.6 | 193.2 | 190.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Breastplate of Valor (16730) | 184.1 |  |  | 6.7 | 190.7 | 198.5 | 183.2 | 188.8 | 178.3 | 176.8 | 176.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Ursa's Embrace (21322) | 185.2 |  |  |  | 185.2 | 190.2 | 175.5 | 195.3 | 179.0 | 144.1 | 143.7 | top |  |
| 23 | Soulforge Breastplate (226973) | 178.2 |  |  | 9.1 | 187.2 | 194.7 | 188.1 | 184.7 | 182.8 | 184.3 | 182.0 | top |  |
| 25 | Exalted Harness of the Defender (14975, suffix 990600) | 186.0 |  |  |  | 186.0 | 192.5 | 179.5 | 186.8 | 179.5 | 163.4 | 163.3 | top |  |
| 26 | Dreambound Husk (278429) | 184.5 |  |  |  | 184.5 | 188.5 | 170.3 | 193.3 | 179.3 | 141.6 | 141.2 | top |  |
| 29 | General's Ceremonial Plate (12970) | 178.7 |  |  |  | 178.7 | 186.0 | 173.6 | 171.8 | 166.0 | 173.9 | 173.9 | top |  |
| 33 | Aerieguard Breastplate (278296) | 180.3 |  |  |  | 180.3 | 183.1 | 179.9 | 175.6 | 172.0 | 176.1 | 171.6 | top |  |
| 39 | Soulforge Embrace (226984) | 164.7 |  |  | 9.1 | 173.7 | 178.6 | 171.6 | 169.1 | 165.0 | 169.1 | 166.8 | set partner |  |
| 44 | Lightforge Breastplate (16726) | 154.2 |  |  | 11.2 | 165.4 | 170.1 | 164.4 | 161.5 | 158.4 | 161.9 | 159.6 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Energized Chestplate (18312) | 158.8 |  |  |  | 158.8 | 164.5 | 156.0 | 154.2 | 150.4 | 155.1 | 153.5 | guide |  |
| 53 | Beaststalker's Tunic (16674) | 154.6 |  |  | 6.1 | 160.7 | 163.0 | 151.1 | 164.0 | 150.6 | 139.1 | 136.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Shadowcraft Tunic (16721) | 139.5 |  |  | 6.1 | 145.6 | 158.6 | 126.7 | 151.2 | 137.4 | 114.3 | 114.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Imperial Plate Chest (12422) | 130.1 |  |  | 19.0 | 149.1 | 155.4 | 145.9 | 144.8 | 140.4 | 145.7 | 145.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 64 | Blessed Plate Chest (250594) | 131.2 |  |  | 13.8 | 145.0 | 152.9 | 143.5 | 142.2 | 138.0 | 141.8 | 141.9 | set partner |  |
| 101 | Vest of Elements (16666) | 110.1 |  |  | 11.2 | 121.3 | 123.3 | 120.7 | 119.2 | 118.0 | 120.1 | 117.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Defias Enforcer's Chest (287020) | 116.6 |  |  |  | 116.6 | 119.8 | 106.2 | 121.4 | 108.2 | 95.1 | 94.7 | unvalued: set not in the sim |  |
| 156 | Stormshroud Armor (15056) | 78.4 |  |  | 2.9 | 81.3 | 87.0 | 81.9 | 89.7 | 88.5 | 68.7 | 68.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 168 | Dragonscale Breastplate (8367) | 79.9 |  |  |  | 79.9 | 82.0 | 79.1 | 79.0 | 72.6 | 76.0 | 76.0 | unvalued: unmodelled use |  |
| 183 | Wildheart Vest (16706) | 57.3 |  |  | 13.0 | 70.3 | 69.1 | 70.0 | 68.8 | 68.4 | 68.1 | 65.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Dreadmist Robe (16700) | 51.4 |  |  | 11.2 | 62.6 | 60.0 | 61.1 | 60.9 | 61.1 | 62.4 | 59.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Robe (16690) | 47.6 |  |  | 11.2 | 58.8 | 56.1 | 58.4 | 57.4 | 57.8 | 57.1 | 53.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Magister's Robes (16688) | 46.7 |  |  | 11.2 | 57.9 | 54.7 | 58.3 | 56.9 | 57.7 | 56.9 | 53.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 295 | Twilight Cultist Robe (20407) | 12.2 |  |  |  | 12.2 | 12.9 | 12.2 | 11.9 | 11.4 | 11.9 | 11.9 | unvalued: set not in the sim |  |

## wrist (41 of 1970 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 149.4 |  |  |  | 149.4 | 165.8 | 136.2 | 149.0 | 146.3 | 128.7 | 128.7 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 140.2 |  |  |  | 140.2 | 144.9 | 130.8 | 144.5 | 135.7 | 119.0 | 118.8 | top |  |
| 3 | Kindred Bands (278499) | 126.6 |  |  |  | 126.6 | 139.2 | 108.7 | 129.2 | 120.1 | 101.2 | 99.4 | top |  |
| 4 | Bracers of Borrowed Power (280211) | 127.8 |  |  |  | 127.8 | 131.8 | 122.5 | 128.1 | 120.6 | 117.1 | 115.7 | top |  |
| 5 | Nightwarden Bindings (278977) | 111.3 |  |  |  | 111.3 | 131.3 | 88.3 | 114.2 | 106.2 | 82.7 | 82.6 | top |  |
| 6 | Berserker Bracers (19578) | 104.3 |  |  |  | 104.3 | 108.7 | 99.0 | 104.2 | 97.2 | 94.8 | 94.7 | top |  |
| 7 | Soulforge Wristguards (226985) | 97.7 |  |  | 9.1 | 106.8 | 108.5 | 103.4 | 105.8 | 102.9 | 97.8 | 96.6 | top, guide |  |
| 8 | Stillwind's Bindings (278502) | 94.3 |  |  |  | 94.3 | 108.1 | 77.4 | 96.3 | 89.4 | 72.8 | 72.6 | top |  |
| 9 | Vigorsteel Vambraces (13951) | 100.6 |  |  |  | 100.6 | 107.2 | 92.2 | 99.2 | 93.9 | 90.1 | 90.0 | top, guide |  |
| 10 | Warder's Wristguards (250583) | 102.6 |  |  |  | 102.6 | 105.1 | 97.6 | 106.0 | 101.4 | 82.1 | 82.0 | top, guide |  |
| 11 | Astral Bindings (278300) | 91.0 |  |  |  | 91.0 | 102.1 | 84.6 | 95.8 | 90.7 | 73.4 | 75.8 | top |  |
| 12 | Bearclaw Bracers (278322) | 96.2 |  |  |  | 96.2 | 102.0 | 96.2 | 94.9 | 94.2 | 94.7 | 94.7 | top |  |
| 13 | Scarlet Forgemaster's Bindings (284091) | 98.5 |  |  |  | 98.5 | 101.6 | 92.6 | 99.4 | 91.4 | 86.8 | 86.6 | top |  |
| 14 | Bracers of Royal Authority (278549) | 90.6 |  |  |  | 90.6 | 101.2 | 83.7 | 87.7 | 85.7 | 84.9 | 85.0 | top |  |
| 15 | Sentinel's Wristguards (250582) | 97.7 |  |  |  | 97.7 | 99.8 | 92.5 | 100.9 | 96.1 | 77.2 | 77.0 | top |  |
| 16 | Bracers of Valor (16735) | 88.5 |  |  | 6.7 | 95.1 | 98.1 | 90.7 | 94.8 | 90.3 | 85.7 | 85.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Iron-Wrought Cuffs (287023) | 91.0 |  |  |  | 91.0 | 93.1 | 86.9 | 94.9 | 90.1 | 70.3 | 70.2 | top, guide |  |
| 18 | Forest Stalker's Bracers (19587) | 89.7 |  |  |  | 89.7 | 92.0 | 81.0 | 94.3 | 83.2 | 71.4 | 71.1 | top |  |
| 19 | Gargantuan Wristguards (280010) | 80.8 |  |  |  | 80.8 | 93.8 | 71.5 | 77.9 | 77.1 | 73.0 | 73.1 | top, guide |  |
| 20 | Berserker Bracers (19580) | 89.1 |  |  |  | 89.1 | 92.9 | 84.6 | 89.1 | 83.0 | 80.9 | 80.8 | top |  |
| 21 | Spike Crested Bracers (280061) | 78.6 |  |  |  | 78.6 | 92.5 | 68.3 | 75.5 | 75.1 | 70.5 | 70.6 | top, guide |  |
| 22 | Soulforge Bracers (226970) | 80.7 |  |  | 9.1 | 89.8 | 92.2 | 88.5 | 87.6 | 85.9 | 88.0 | 86.7 | top, guide |  |
| 23 | Lightforge Bracers (16722) | 78.9 |  |  | 11.2 | 90.1 | 91.8 | 86.8 | 89.4 | 85.1 | 84.1 | 83.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Emberplate Armguards of the Monkey (11767, suffix 611) | 88.8 |  |  |  | 88.8 | 91.6 | 83.5 | 89.7 | 82.5 | 78.2 | 78.0 | top |  |
| 25 | Beaststalker's Bindings (16681) | 82.1 |  |  | 6.1 | 88.2 | 90.2 | 81.3 | 91.3 | 82.2 | 73.6 | 73.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Deepwell Armguards (278657) | 91.2 |  |  |  | 91.2 | 85.9 | 87.8 | 86.5 | 85.3 | 83.3 | 84.7 | top |  |
| 28 | Sky-Shorn Bracers (278473) | 86.4 |  |  |  | 86.4 | 86.1 | 80.8 | 89.5 | 80.9 | 72.0 | 69.9 | top |  |
| 29 | Black Steel Bindings (22205) | 85.1 |  |  |  | 85.1 | 88.4 | 80.6 | 85.0 | 79.2 | 77.0 | 76.9 | guide |  |
| 31 | Vambraces of Echoing Stone (279494) | 83.1 |  |  |  | 83.1 | 87.9 | 85.2 | 83.7 | 84.9 | 82.4 | 81.5 | top |  |
| 37 | Dawnbloom Bracers (278545) | 83.6 |  |  |  | 83.6 | 83.9 | 82.6 | 80.8 | 79.4 | 81.9 | 79.5 | top |  |
| 45 | Soulforge Bindings (226977) | 68.7 |  |  | 9.1 | 77.8 | 79.7 | 77.5 | 76.2 | 74.6 | 75.7 | 74.4 | set partner |  |
| 47 | Shadowcraft Bracers (16710) | 68.1 |  |  | 6.1 | 74.2 | 75.5 | 67.4 | 77.7 | 69.1 | 59.9 | 59.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Imperial Plate Bracers (12425) | 54.6 |  |  | 19.0 | 73.7 | 76.3 | 72.1 | 71.8 | 70.0 | 72.2 | 72.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Blessed Plate Bracers (250590) | 58.6 |  |  | 13.8 | 72.4 | 75.6 | 71.2 | 70.8 | 69.0 | 70.9 | 70.9 | guide |  |
| 66 | Blackmist Armguards (12966) | 58.7 |  |  |  | 58.7 | 71.4 | 46.8 | 56.4 | 55.4 | 49.3 | 49.4 | guide |  |
| 69 | Gordok Bracers of Power (18533) | 66.8 |  |  |  | 66.8 | 70.4 | 65.2 | 64.8 | 62.4 | 65.0 | 65.0 | guide |  |
| 92 | Bindings of Elements (16671) | 46.8 |  |  | 11.2 | 58.0 | 62.3 | 54.9 | 56.8 | 56.6 | 54.4 | 53.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Dreadmist Bracers (16703) | 30.3 |  |  | 11.2 | 41.5 | 40.4 | 40.5 | 40.4 | 40.5 | 40.6 | 39.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Devout Bracers (16697) | 23.3 |  |  | 11.2 | 34.5 | 34.0 | 34.1 | 33.9 | 33.9 | 33.4 | 32.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Wildheart Bracers (16714) | 18.8 |  |  | 13.0 | 31.8 | 30.0 | 32.6 | 31.5 | 31.8 | 31.7 | 29.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Magister's Bindings (16683) | 17.1 |  |  | 11.2 | 28.3 | 26.4 | 28.6 | 28.2 | 28.6 | 28.8 | 26.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 2331 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Suffocating Gauntlets (278418) | 183.5 |  |  |  | 183.5 | 185.2 | 177.5 | 195.8 | 175.4 | 138.0 | 137.8 | top |  |
| 2 | Justice Handguards (280938) | 169.8 |  |  | 16.8 | 186.6 | 190.0 | 181.9 | 186.6 | 181.9 | 169.3 | 167.1 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Justice Gauntlets (280925) | 150.3 |  |  | 8.0 | 158.4 | 176.1 | 145.9 | 153.8 | 152.9 | 147.8 | 146.1 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Heavy Thorium Gauntlets (279264) | 166.3 |  |  |  | 166.3 | 171.1 | 158.7 | 171.0 | 162.8 | 135.0 | 134.8 | top, guide |  |
| 5 | Soulforge Handguards (226990) | 155.5 |  |  | 9.1 | 164.5 | 168.1 | 156.5 | 170.1 | 161.6 | 141.2 | 139.4 | top, guide |  |
| 6 | Justice Handguards (273917) | 146.8 |  |  | 16.8 | 163.7 | 166.6 | 159.6 | 163.5 | 159.4 | 149.2 | 147.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Talons of the Iron Raven (279503) | 141.6 |  |  |  | 141.6 | 166.1 | 131.5 | 154.8 | 141.6 | 110.3 | 115.5 | top |  |
| 8 | Huntmaster's Gauntlets (278277) | 148.8 |  |  |  | 148.8 | 165.7 | 145.7 | 149.1 | 143.9 | 143.4 | 144.7 | top |  |
| 9 | Great-Horn Gauntlets (278537) | 141.7 |  |  |  | 141.7 | 162.8 | 131.3 | 138.9 | 139.0 | 131.9 | 132.0 | top |  |
| 10 | Gloves of Bitter Service (278464) | 132.0 |  |  |  | 132.0 | 156.2 | 114.1 | 138.5 | 133.7 | 97.5 | 99.6 | top |  |
| 11 | Warder's Gloves (250553) | 151.1 |  |  |  | 151.1 | 155.1 | 144.1 | 155.5 | 148.9 | 122.7 | 122.5 | top, guide |  |
| 12 | Deathbone Gauntlets (14622) | 137.1 |  |  | 14.8 | 151.8 | 152.7 | 146.3 | 155.3 | 149.4 | 126.2 | 124.5 | top, guide |  |
| 13 | Raider Gauntlets (272095) | 146.3 |  |  |  | 146.3 | 152.6 | 139.1 | 146.1 | 136.3 | 133.2 | 133.1 | top |  |
| 14 | Stronghold Gauntlets (12639) | 145.2 |  |  |  | 145.2 | 152.5 | 139.8 | 149.7 | 143.0 | 131.9 | 131.8 | top, guide |  |
| 15 | Chillhowl's Dominion (279493) | 146.3 |  |  |  | 146.3 | 152.2 | 141.5 | 147.0 | 140.5 | 129.1 | 129.0 | top |  |
| 16 | Justice Gauntlets (273909) | 129.3 |  |  | 8.0 | 137.4 | 152.1 | 127.1 | 133.4 | 132.6 | 128.6 | 127.1 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Octofinger Gauntlets (280086) | 135.1 |  |  |  | 135.1 | 149.1 | 119.5 | 136.3 | 130.7 | 113.7 | 113.7 | top |  |
| 18 | Sentinel's Gloves (250552) | 143.1 |  |  |  | 143.1 | 146.4 | 135.9 | 147.3 | 140.3 | 114.7 | 114.5 | top, guide |  |
| 19 | Stonegrip Gauntlets (13072) | 139.6 |  |  |  | 139.6 | 143.3 | 133.2 | 143.3 | 136.5 | 113.6 | 113.4 | top, guide |  |
| 20 | Legionmaster's Handgrips (278988) | 119.0 |  |  |  | 119.0 | 141.1 | 109.3 | 119.0 | 121.7 | 111.3 | 111.5 | top |  |
| 21 | Mourning Handguards (279257) | 137.0 |  |  |  | 137.0 | 137.4 | 126.9 | 140.1 | 127.7 | 116.2 | 113.8 | top |  |
| 22 | Longwatch Handguards (278205) | 130.8 |  |  |  | 130.8 | 133.2 | 124.7 | 139.9 | 126.8 | 106.3 | 104.1 | top |  |
| 23 | Venomclasp Gauntlets (278938) | 131.8 |  |  |  | 131.8 | 139.3 | 131.6 | 129.7 | 128.4 | 129.6 | 129.6 | top |  |
| 24 | Force Imbued Gauntlets (18383) | 133.4 | 1.9 |  |  | 135.3 | 139.3 | 130.3 | 136.6 | 130.6 | 116.2 | 116.0 | top, guide |  |
| 26 | Raider Gloves (272099) | 131.8 |  |  |  | 131.8 | 134.8 | 118.8 | 137.8 | 122.1 | 105.7 | 105.2 | top |  |
| 27 | Boneclenched Gauntlets (14525) | 132.6 |  |  |  | 132.6 | 136.9 | 127.0 | 134.0 | 128.1 | 113.4 | 113.3 | top |  |
| 33 | Gauntlets of Valor (16737) | 115.5 |  |  | 6.7 | 122.2 | 126.9 | 117.8 | 123.5 | 117.3 | 107.2 | 107.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Justice Gloves (280931) | 122.2 |  |  | 2.7 | 124.9 | 125.5 | 123.8 | 121.0 | 118.9 | 122.5 | 119.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 42 | Soulforge Gauntlets (226975) | 104.9 |  |  | 9.1 | 113.9 | 118.8 | 115.7 | 113.2 | 113.0 | 112.6 | 111.2 | guide |  |
| 57 | Justice Gloves (273913) | 105.1 |  |  | 2.7 | 107.8 | 108.2 | 106.8 | 104.4 | 102.6 | 105.7 | 102.7 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 63 | Imperial Plate Gauntlets (250589) | 81.4 |  |  | 19.0 | 100.5 | 104.3 | 98.2 | 97.7 | 95.0 | 98.3 | 98.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Blessed Plate Gauntlet (250588) | 86.2 |  |  | 13.8 | 100.0 | 104.2 | 97.7 | 97.3 | 94.9 | 97.8 | 97.8 | set partner |  |
| 70 | Beaststalker's Gloves (16676) | 94.5 |  |  | 6.1 | 100.7 | 101.5 | 94.8 | 103.3 | 94.7 | 86.1 | 84.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Soulforge Fists (226982) | 90.0 |  |  | 9.1 | 99.0 | 101.9 | 98.9 | 97.2 | 95.0 | 96.0 | 94.5 | set partner |  |
| 77 | Lightforge Gauntlets (16724) | 84.6 |  |  | 11.2 | 95.8 | 99.6 | 94.9 | 93.8 | 90.9 | 92.9 | 92.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Shadowcraft Gloves (16712) | 80.2 |  |  | 6.1 | 86.4 | 88.9 | 79.6 | 89.5 | 80.8 | 71.8 | 71.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Gauntlets of Elements (16672) | 62.5 |  |  | 11.2 | 73.7 | 85.9 | 65.9 | 72.4 | 73.1 | 65.6 | 64.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Dreadmist Wraps (16705) | 47.0 |  |  | 11.2 | 58.3 | 69.7 | 47.6 | 56.1 | 57.7 | 49.8 | 48.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Stormshroud Gloves (21278) | 40.8 |  |  | 2.9 | 43.7 | 58.6 | 37.3 | 44.3 | 47.6 | 37.2 | 37.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 202 | Magister's Gloves (16684) | 31.7 |  |  | 11.2 | 42.9 | 41.9 | 42.9 | 42.4 | 42.6 | 41.6 | 39.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Devout Gloves (16692) | 28.9 |  |  | 11.2 | 40.1 | 39.8 | 39.9 | 39.7 | 39.6 | 38.5 | 37.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Wildheart Gloves (16717) | 21.5 |  |  | 13.0 | 34.5 | 34.8 | 36.0 | 35.1 | 34.7 | 32.9 | 31.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 2164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 184.4 |  |  |  | 184.4 | 186.5 | 167.2 | 198.3 | 178.8 | 130.9 | 130.2 | top |  |
| 2 | Rootbound Girdle (278240) | 171.2 |  |  |  | 171.2 | 189.3 | 155.9 | 170.7 | 167.4 | 147.0 | 147.0 | top |  |
| 3 | Primeval Beast Girdle (278393) | 181.3 |  |  |  | 181.3 | 186.4 | 175.6 | 184.0 | 177.5 | 158.9 | 157.3 | top |  |
| 4 | Belt of Fallen Kingdoms (278513) | 178.5 |  |  |  | 178.5 | 184.2 | 166.4 | 185.6 | 174.0 | 147.4 | 147.1 | top, current | yes |
| 5 | Lover's Guile (278965) | 133.5 |  |  |  | 133.5 | 150.9 | 111.2 | 136.5 | 126.2 | 104.5 | 104.3 | top |  |
| 6 | Blackmaw Chain Belt (280067) | 139.0 |  |  |  | 139.0 | 142.4 | 125.3 | 147.3 | 132.4 | 108.5 | 108.2 | top |  |
| 7 | Girdle of the Drowned (278424) | 131.4 |  |  |  | 131.4 | 147.3 | 120.1 | 127.5 | 126.9 | 121.9 | 120.2 | top |  |
| 8 | Shattering Star Girdle (278303) | 133.3 |  |  |  | 133.3 | 146.1 | 126.9 | 130.1 | 129.5 | 127.4 | 127.5 | top |  |
| 9 | Warder's Waistguard (250573) | 141.5 |  |  |  | 141.5 | 145.6 | 135.2 | 145.7 | 139.8 | 115.5 | 115.4 | top, guide |  |
| 10 | Deathbone Girdle (14620) | 127.8 |  |  | 14.8 | 142.5 | 143.1 | 137.1 | 145.4 | 140.0 | 119.3 | 117.6 | top, guide |  |
| 11 | Belt of Valor (16736) | 131.9 |  |  | 6.7 | 138.6 | 142.7 | 131.5 | 142.3 | 133.5 | 115.6 | 115.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Belt of Endless Marches (278256) | 134.0 |  |  |  | 134.0 | 134.4 | 123.9 | 140.6 | 125.3 | 107.9 | 105.3 | top |  |
| 13 | Handcrafted Mastersmith Girdle (13502) | 133.6 |  |  |  | 133.6 | 139.3 | 128.1 | 133.5 | 124.4 | 121.7 | 121.5 | top |  |
| 14 | Sentinel's Waistguard (250572) | 130.9 |  |  |  | 130.9 | 134.2 | 124.3 | 134.8 | 128.4 | 105.1 | 104.9 | top, guide |  |
| 15 | Soulforge Belt (226971) | 110.3 |  |  | 9.1 | 119.4 | 134.3 | 108.6 | 115.8 | 115.5 | 110.4 | 108.9 | top, guide |  |
| 16 | Soulforge Waistguard (226986) | 122.0 |  |  | 9.1 | 131.1 | 133.2 | 127.7 | 129.6 | 126.5 | 121.6 | 119.7 | top, guide |  |
| 17 | Brigam Girdle (13142) | 112.9 |  |  |  | 112.9 | 129.4 | 100.1 | 108.4 | 107.2 | 103.4 | 103.5 | top, guide |  |
| 18 | Redeemer's Waistcord (272405) | 122.1 |  |  |  | 122.1 | 128.4 | 120.8 | 119.6 | 118.8 | 119.9 | 120.0 | top |  |
| 19 | Moonsplitter Cord (278308) | 113.2 |  |  |  | 113.2 | 126.4 | 98.7 | 121.1 | 112.4 | 85.2 | 83.1 | top |  |
| 20 | Waistband of Ala'ro (278320) | 112.2 |  |  |  | 112.2 | 126.1 | 100.2 | 108.3 | 109.2 | 103.2 | 101.3 | top |  |
| 22 | Stonewall Girdle (11703) | 118.6 |  |  |  | 118.6 | 123.1 | 114.9 | 118.0 | 113.0 | 106.4 | 106.3 | top |  |
| 24 | Rainbow Girdle (13384) | 114.3 |  |  |  | 114.3 | 119.9 | 109.8 | 114.8 | 108.0 | 104.2 | 104.1 | top |  |
| 25 | Hyperion Girdle of the Monkey (10387, suffix 621) | 116.3 |  |  |  | 116.3 | 119.9 | 109.0 | 117.8 | 108.0 | 101.6 | 101.4 | top |  |
| 26 | Waistguard of Hidden Splendor (278916) | 112.8 |  |  |  | 112.8 | 119.6 | 118.2 | 114.1 | 115.9 | 112.4 | 111.2 | top |  |
| 27 | Waistguard of the Inexorable (278944) | 112.9 |  |  |  | 112.9 | 118.3 | 109.6 | 109.0 | 105.3 | 109.9 | 109.9 | top |  |
| 28 | Vindicator's Belt (272404) | 111.4 |  |  |  | 111.4 | 118.2 | 109.1 | 109.0 | 105.9 | 108.6 | 108.7 | top, guide |  |
| 30 | Officer's Waistguard (250571) | 111.4 |  |  |  | 111.4 | 115.6 | 105.2 | 111.6 | 103.6 | 100.1 | 99.9 | guide |  |
| 34 | Lightforge Belt (16723) | 92.3 |  |  | 11.2 | 103.6 | 111.1 | 98.1 | 100.8 | 100.0 | 98.4 | 96.3 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Soulforge Cord (226978) | 93.9 |  |  | 9.1 | 103.0 | 105.8 | 103.8 | 101.6 | 100.6 | 100.8 | 99.0 | set partner |  |
| 44 | Defiler's Plate Girdle (20204) | 93.8 |  |  | 4.4 | 98.2 | 104.3 | 99.1 | 97.4 | 96.5 | 96.8 | 96.8 | set partner |  |
| 47 | Justicar's Waistguard (250575) | 98.2 |  |  |  | 98.2 | 103.6 | 95.8 | 95.7 | 93.3 | 95.8 | 95.8 | guide |  |
| 55 | Clutchlord's Support (275626) | 96.0 |  |  |  | 96.0 | 99.6 | 92.2 | 92.0 | 89.2 | 93.4 | 93.4 | guide |  |
| 61 | Goregasher Support (275623) | 92.6 |  |  |  | 92.6 | 96.6 | 89.4 | 89.1 | 86.2 | 90.1 | 90.1 | guide |  |
| 65 | Blessed Plate Belt (250592) | 76.9 |  |  | 13.8 | 90.7 | 95.4 | 89.6 | 89.1 | 86.7 | 88.8 | 88.8 | set partner |  |
| 69 | Imperial Plate Belt (12424) | 71.1 |  |  | 19.0 | 90.1 | 93.5 | 88.0 | 87.7 | 85.3 | 88.2 | 88.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 81 | Shadowcraft Belt (16713) | 78.3 |  |  | 6.1 | 84.5 | 86.9 | 77.7 | 87.6 | 79.1 | 69.9 | 69.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Beaststalker's Belt (16680) | 75.5 |  |  | 6.1 | 81.7 | 82.8 | 77.8 | 83.7 | 77.2 | 70.9 | 69.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Defiler's Chain Girdle (20150) | 66.1 |  |  | 4.4 | 70.5 | 74.8 | 71.3 | 70.2 | 70.6 | 69.4 | 69.4 | set partner |  |
| 153 | Cord of Elements (16673) | 47.1 |  |  | 11.2 | 58.3 | 57.6 | 58.7 | 57.6 | 57.0 | 58.0 | 55.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Wildheart Belt (16716) | 37.0 |  |  | 13.0 | 50.0 | 48.2 | 49.8 | 48.9 | 49.0 | 48.8 | 46.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Belt (16702) | 36.6 |  |  | 11.2 | 47.8 | 46.9 | 47.4 | 47.2 | 47.5 | 47.1 | 45.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Belt (16685) | 28.1 |  |  | 11.2 | 39.3 | 36.3 | 39.6 | 38.7 | 39.6 | 39.6 | 36.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Belt (16696) | 20.8 |  |  | 11.2 | 32.1 | 29.2 | 32.9 | 31.7 | 32.4 | 31.5 | 28.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (42 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 239.0 |  |  | 16.8 | 255.8 | 275.6 | 236.5 | 254.1 | 250.0 | 223.4 | 220.2 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Talusguard Legplates (278920) | 255.3 |  |  |  | 255.3 | 264.2 | 249.9 | 260.4 | 246.7 | 229.3 | 229.2 | top |  |
| 3 | Legguards of the Last Stand (278267) | 254.9 |  |  |  | 254.9 | 259.3 | 246.9 | 261.8 | 247.0 | 213.8 | 212.0 | top |  |
| 4 | Mortal King Legguards (278486) | 232.2 |  |  |  | 232.2 | 256.9 | 224.9 | 238.7 | 224.4 | 211.7 | 215.0 | top |  |
| 5 | Soulforge Legguards (226988) | 224.0 |  |  | 9.1 | 233.0 | 238.2 | 227.1 | 233.1 | 227.3 | 213.8 | 211.4 | top, guide |  |
| 6 | Justice Legguards (273916) | 203.3 |  |  | 16.8 | 220.2 | 236.8 | 203.7 | 218.8 | 215.5 | 192.1 | 189.2 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Legplates of Vigilance (22328) | 217.1 |  |  |  | 217.1 | 233.9 | 198.2 | 221.6 | 213.8 | 171.5 | 171.3 | top, guide |  |
| 8 | Outrider's Chain Leggings (22673) | 211.4 |  |  |  | 211.4 | 230.2 | 189.5 | 220.0 | 202.7 | 171.3 | 170.9 | top |  |
| 9 | Legplates of Predatory Instinct (278411) | 200.5 |  |  |  | 200.5 | 224.8 | 183.2 | 194.1 | 192.5 | 186.0 | 184.0 | top |  |
| 10 | Azerothium Legplates (279265) | 216.3 |  |  |  | 216.3 | 224.5 | 204.5 | 216.1 | 201.2 | 195.6 | 195.3 | top, guide |  |
| 11 | Legplates of the Eternal Guardian (11927) | 203.4 |  |  |  | 203.4 | 205.2 | 199.3 | 223.4 | 199.6 | 139.7 | 139.4 | top, guide |  |
| 12 | Cloudkeeper Legplates (14554) | 203.0 | 10.5 |  |  | 213.4 | 221.1 | 202.3 | 214.8 | 199.3 | 191.4 | 191.1 | top |  |
| 13 | Warmaster Legguards (12935) | 210.8 |  |  |  | 210.8 | 218.9 | 195.0 | 220.0 | 204.7 | 175.8 | 175.6 | top, guide |  |
| 14 | Outrider's Plate Legguards (22651) | 188.8 |  |  |  | 188.8 | 210.5 | 177.0 | 184.0 | 182.6 | 178.3 | 178.5 | top |  |
| 15 | Deathbone Legguards (14623) | 187.7 |  |  | 14.8 | 202.4 | 204.0 | 194.9 | 206.6 | 198.6 | 168.9 | 166.6 | top, guide |  |
| 16 | Enriched Thorium Leggings (250596) | 196.9 |  |  |  | 196.9 | 203.4 | 189.0 | 198.0 | 190.5 | 171.8 | 171.6 | top, guide |  |
| 17 | Prestor's Stride (278553) | 189.3 |  |  |  | 189.3 | 203.0 | 167.7 | 192.4 | 178.5 | 156.5 | 154.1 | top |  |
| 18 | Justice Leggings (280927) | 187.8 |  |  | 8.0 | 195.8 | 202.5 | 196.1 | 192.4 | 190.3 | 192.6 | 189.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 19 | Legplates of Valor (16732) | 186.7 |  |  | 6.7 | 193.4 | 202.4 | 187.3 | 191.7 | 182.4 | 186.7 | 186.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Wraithplate Leggings (18690) | 193.3 |  |  |  | 193.3 | 201.7 | 183.7 | 195.9 | 183.8 | 175.4 | 175.2 | top, guide |  |
| 21 | Greatbear Legguards (278958) | 187.3 |  |  |  | 187.3 | 201.2 | 172.2 | 198.0 | 182.9 | 146.3 | 148.6 | top |  |
| 22 | Dusksong Dungarees (278294) | 180.9 |  |  |  | 180.9 | 196.2 | 169.7 | 192.9 | 172.9 | 150.2 | 152.8 | top |  |
| 25 | Magically Fortified Legguards (284261) | 183.9 |  |  |  | 183.9 | 190.5 | 176.9 | 182.8 | 176.6 | 165.7 | 165.7 | top, guide |  |
| 26 | Justice Legplates (280933) | 177.6 |  |  | 2.7 | 180.3 | 186.4 | 181.5 | 177.4 | 175.5 | 176.4 | 173.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 27 | Enchanted Thorium Leggings (12619) | 177.3 |  |  |  | 177.3 | 183.4 | 170.2 | 178.0 | 170.4 | 154.7 | 154.6 | guide |  |
| 36 | Justice Leggings (273908) | 158.9 |  |  | 8.0 | 166.9 | 172.6 | 167.4 | 164.1 | 162.6 | 164.3 | 162.0 | unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 40 | Lightforge Legplates (16728) | 152.6 |  |  | 11.2 | 163.8 | 164.6 | 157.6 | 163.4 | 153.3 | 151.1 | 148.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Soulforge Legplates (226972) | 149.0 |  |  | 9.1 | 158.1 | 161.9 | 156.1 | 153.8 | 150.4 | 154.8 | 152.2 | set partner |  |
| 46 | Justice Legplates (273912) | 151.5 |  |  | 2.7 | 154.2 | 159.6 | 155.6 | 152.0 | 150.7 | 151.0 | 148.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 51 | Beaststalker's Pants (16678) | 141.1 |  |  | 6.1 | 147.2 | 149.8 | 137.6 | 153.8 | 138.1 | 121.4 | 119.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Blessed Plate Leggings (250591) | 132.3 |  |  | 13.8 | 146.1 | 152.5 | 142.6 | 142.0 | 138.4 | 142.7 | 142.8 | set partner |  |
| 59 | Krol'dok Warplate Legplates (287013) | 144.4 |  |  |  | 144.4 | 148.5 | 137.9 | 145.9 | 139.6 | 122.7 | 122.6 | guide: set not in the sim |  |
| 60 | Soulforge Leggings (226980) | 134.7 |  |  | 9.1 | 143.8 | 147.7 | 143.2 | 140.5 | 137.2 | 139.8 | 137.5 | set partner |  |
| 64 | Imperial Plate Leggings (12429) | 121.9 |  |  | 19.0 | 140.9 | 146.7 | 137.5 | 136.8 | 132.7 | 137.7 | 137.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 83 | Shadowcraft Pants (16709) | 122.3 |  |  | 6.1 | 128.4 | 131.4 | 117.2 | 134.4 | 119.7 | 103.4 | 103.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Defias Enforcer's Legguards (276746) | 95.7 |  |  |  | 95.7 | 109.9 | 79.0 | 100.5 | 90.9 | 70.1 | 69.9 | unvalued: set not in the sim |  |
| 152 | Kilt of Elements (16668) | 79.1 |  |  | 11.2 | 90.3 | 92.5 | 91.3 | 89.9 | 88.6 | 88.5 | 86.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Stormshroud Pants (15057) | 74.4 |  |  | 2.9 | 77.3 | 82.9 | 77.9 | 85.9 | 84.8 | 64.9 | 64.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 181 | Wildheart Kilt (16719) | 65.3 |  |  | 13.0 | 78.4 | 79.1 | 76.9 | 76.7 | 75.9 | 76.0 | 74.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Leggings (16687) | 56.0 |  |  | 11.2 | 67.2 | 77.4 | 58.3 | 65.6 | 67.2 | 58.9 | 56.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Dreadmist Leggings (16699) | 53.6 |  |  | 11.2 | 64.9 | 64.9 | 63.8 | 63.8 | 63.6 | 62.5 | 60.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Devout Skirt (16694) | 43.7 |  |  | 11.2 | 54.9 | 54.3 | 54.5 | 54.2 | 54.1 | 52.7 | 50.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (44 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Monolith Sabatons (278439) | 190.2 |  |  |  | 190.2 | 206.8 | 174.2 | 193.2 | 184.4 | 154.7 | 154.7 | top, current | yes |
| 2 | Justice Sabatons (280939) | 175.9 |  |  | 16.8 | 192.8 | 204.4 | 187.7 | 194.4 | 188.1 | 176.2 | 176.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Justice Sabatons (273919) | 156.1 |  |  | 16.8 | 172.9 | 183.1 | 168.3 | 174.8 | 169.1 | 156.9 | 156.9 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Boots of Emerald Lightning (278444) | 154.4 |  |  |  | 154.4 | 168.8 | 134.2 | 157.4 | 146.9 | 124.7 | 121.8 | top |  |
| 5 | Rootbreaker Boots (278214) | 157.3 |  |  |  | 157.3 | 163.5 | 149.6 | 157.9 | 146.5 | 141.6 | 141.4 | top |  |
| 6 | Earthshaker Sabatons (278961) | 141.2 |  |  |  | 141.2 | 161.0 | 137.0 | 141.5 | 135.1 | 135.3 | 138.8 | top |  |
| 7 | Justice Greaves (280926) | 145.2 |  |  | 8.0 | 153.2 | 160.3 | 154.6 | 151.7 | 150.5 | 150.9 | 149.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Soulforge Sabatons (226991) | 146.0 |  |  | 9.1 | 155.1 | 157.8 | 150.1 | 152.1 | 148.2 | 144.9 | 143.1 | top, guide |  |
| 9 | Shalehusk Boots (11787) | 151.7 |  |  |  | 151.7 | 157.4 | 142.1 | 156.5 | 146.4 | 128.7 | 128.6 | top |  |
| 10 | Depleted Thorium Sabatons (279263) | 149.4 |  |  |  | 149.4 | 157.3 | 145.6 | 145.3 | 141.5 | 145.6 | 145.7 | top, guide |  |
| 11 | Deathbone Sabatons (14621) | 138.3 |  |  | 14.8 | 153.1 | 153.6 | 148.3 | 156.8 | 150.8 | 127.5 | 125.4 | top, guide |  |
| 12 | Pulsewalker Boots (278919) | 146.4 |  |  |  | 146.4 | 151.7 | 138.4 | 153.0 | 140.3 | 123.6 | 123.2 | top |  |
| 13 | Ashleaf Treads (278409) | 133.9 |  |  |  | 133.9 | 150.7 | 114.3 | 134.5 | 132.0 | 104.4 | 104.4 | top |  |
| 14 | Broodweaver's Sabatons (279496) | 145.7 |  |  |  | 145.7 | 150.5 | 144.2 | 142.0 | 139.0 | 142.5 | 140.6 | top |  |
| 15 | Grimy Metal Boots (18521) | 142.9 |  |  |  | 142.9 | 149.5 | 136.1 | 145.3 | 136.8 | 126.4 | 126.4 | top |  |
| 16 | Warder's Sabatons (250563) | 142.0 |  |  |  | 142.0 | 146.5 | 136.4 | 145.4 | 139.5 | 118.3 | 118.2 | top, guide |  |
| 17 | Defiler's Plate Greaves (20208) | 135.7 |  |  | 4.4 | 140.1 | 145.5 | 133.4 | 140.6 | 130.8 | 126.6 | 126.4 | top |  |
| 18 | Stillwater Striders (278930) | 136.5 |  |  |  | 136.5 | 140.8 | 126.9 | 143.8 | 130.9 | 112.2 | 111.8 | top |  |
| 19 | Boots of Valor (16734) | 132.1 |  |  | 6.7 | 138.7 | 143.4 | 132.5 | 137.5 | 130.8 | 126.6 | 126.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Ribsteel Footguards (13259) | 138.2 |  |  |  | 138.2 | 143.3 | 131.0 | 137.2 | 128.5 | 126.2 | 126.1 | top |  |
| 21 | Justice Treads (280932) | 139.5 |  |  | 2.7 | 142.2 | 141.6 | 141.9 | 141.1 | 137.5 | 137.5 | 133.9 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 22 | Direclaw Greaves (278459) | 133.4 |  |  |  | 133.4 | 142.1 | 136.4 | 134.0 | 131.9 | 131.3 | 130.2 | top |  |
| 23 | Boots of Hidden Tracks (278503) | 134.3 |  |  |  | 134.3 | 137.0 | 121.1 | 141.5 | 124.3 | 105.8 | 105.3 | top |  |
| 24 | Ash Covered Boots (18716) | 130.1 |  |  |  | 130.1 | 132.4 | 116.4 | 139.4 | 126.0 | 96.4 | 96.0 | top |  |
| 25 | Justice Greaves (273911) | 121.8 |  |  | 8.0 | 129.8 | 136.1 | 131.4 | 128.9 | 128.0 | 128.1 | 126.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 31 | Soulforge Warboots (226974) | 121.7 |  |  | 9.1 | 130.8 | 130.2 | 128.0 | 128.5 | 123.5 | 126.0 | 122.9 | top, guide |  |
| 32 | Sapphiron's Scale Boots (13070) | 125.0 |  |  |  | 125.0 | 130.0 | 119.0 | 124.4 | 116.3 | 114.2 | 114.0 | guide |  |
| 33 | Master Cannoneer Boots (13381) | 125.1 |  |  |  | 125.1 | 128.2 | 122.0 | 127.0 | 116.5 | 109.3 | 109.3 | guide |  |
| 37 | Beaststalker's Boots (16675) | 116.5 |  |  | 6.1 | 122.6 | 125.0 | 113.5 | 127.0 | 114.3 | 102.1 | 101.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Lightforge Boots (16725) | 104.9 |  |  | 11.2 | 116.2 | 121.1 | 113.2 | 112.7 | 109.2 | 112.8 | 112.8 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Justice Treads (273915) | 117.4 |  |  | 2.7 | 120.1 | 118.8 | 120.2 | 119.6 | 116.4 | 115.9 | 112.6 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 47 | Defiler's Chain Greaves (20154) | 114.3 |  |  | 4.4 | 118.6 | 120.0 | 110.8 | 120.2 | 110.7 | 103.3 | 101.9 | set partner |  |
| 60 | Soulforge Treads (226983) | 103.7 |  |  | 9.1 | 112.8 | 113.6 | 112.1 | 111.0 | 107.3 | 108.3 | 105.8 | set partner |  |
| 62 | Imperial Plate Boots (12426) | 89.4 |  |  | 19.0 | 108.4 | 112.7 | 106.1 | 105.5 | 102.4 | 106.1 | 106.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 63 | Entrenching Boots (22270) | 109.9 |  |  |  | 109.9 | 112.7 | 107.5 | 109.3 | 105.8 | 100.6 | 99.2 | guide |  |
| 64 | Shadowcraft Boots (16711) | 100.8 |  |  | 6.1 | 107.0 | 112.6 | 94.8 | 111.6 | 100.1 | 84.8 | 84.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Blessed Plate Boots (250587) | 80.3 |  |  | 13.8 | 94.1 | 98.7 | 92.8 | 92.1 | 89.5 | 92.1 | 92.1 | set partner |  |
| 94 | Boots of Elements (16670) | 80.1 |  |  | 11.2 | 91.3 | 95.9 | 88.9 | 94.3 | 87.9 | 80.9 | 80.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Dreadmist Sandals (16704) | 50.6 |  |  | 11.2 | 61.8 | 62.5 | 59.5 | 60.0 | 59.6 | 59.9 | 59.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Wildheart Boots (16715) | 41.2 |  |  | 13.0 | 54.3 | 54.6 | 53.7 | 53.3 | 52.7 | 52.3 | 51.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Defias Enforcer's Prowlers (287021) | 50.8 |  |  |  | 50.8 | 52.5 | 47.6 | 48.3 | 47.1 | 49.0 | 49.0 | unvalued: set not in the sim |  |
| 220 | Magister's Boots (16682) | 33.1 |  |  | 11.2 | 44.4 | 43.6 | 44.5 | 44.0 | 44.2 | 43.0 | 41.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Devout Sandals (16691) | 30.5 |  |  | 11.2 | 41.7 | 41.3 | 41.4 | 41.1 | 41.0 | 40.1 | 38.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Stormcloth Boots (10039) | 34.4 |  |  |  | 34.4 | 35.8 | 32.5 | 33.1 | 32.6 | 33.4 | 33.4 | unvalued: set not in the sim |  |

## finger (39 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 84.1 |  |  |  | 84.1 | 103.1 | 62.7 | 85.2 | 80.8 | 61.2 | 61.1 | top |  |
| 2 | The Uncertain Circle (278945) | 91.8 |  |  |  | 91.8 | 102.6 | 81.7 | 99.7 | 87.2 | 71.1 | 73.2 | top |  |
| 3 | Basaltus' Seal (278269) | 97.4 |  |  |  | 97.4 | 100.5 | 93.0 | 97.9 | 96.4 | 91.4 | 91.3 | top, current | yes |
| 4 | Band of Fallen Ambition (280212) | 73.3 |  |  |  | 73.3 | 94.3 | 52.6 | 76.3 | 71.5 | 49.3 | 49.2 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 83.1 |  |  |  | 83.1 | 93.8 | 76.0 | 89.9 | 84.7 | 61.1 | 63.7 | top, guide |  |
| 6 | Watcher's Signet of Vigilance (275980) | 79.5 |  |  |  | 79.5 | 90.2 | 72.8 | 86.5 | 81.4 | 57.6 | 60.2 | top |  |
| 7 | Nordrassil's Ward (279518) | 86.5 |  |  |  | 86.5 | 87.5 | 79.8 | 89.4 | 85.3 | 66.0 | 65.9 | top, current | yes |
| 8 | Drakeclaw Band of Eluding (10795, suffix 1769) | 78.0 |  |  |  | 78.0 | 78.8 | 68.1 | 88.6 | 78.5 | 47.6 | 47.4 | top, guide |  |
| 9 | Cutthroat's Signet (272408) | 70.6 |  |  |  | 70.6 | 83.5 | 54.5 | 73.0 | 67.3 | 50.5 | 50.4 | top, guide |  |
| 10 | Tracker's Signet of Vigilance (275975) | 71.1 |  |  |  | 71.1 | 81.8 | 65.2 | 77.7 | 73.0 | 51.7 | 54.3 | top |  |
| 11 | Purified Loop (278927) | 77.9 |  |  |  | 77.9 | 78.5 | 73.4 | 81.1 | 78.4 | 62.4 | 61.2 | top |  |
| 12 | Ring of Root and Star (278506) | 63.4 |  |  |  | 63.4 | 75.8 | 58.2 | 68.2 | 64.2 | 50.7 | 53.6 | top |  |
| 13 | Ring of Awareness (272409) | 65.1 |  |  |  | 65.1 | 65.2 | 59.5 | 70.0 | 66.3 | 43.1 | 42.9 | top, guide |  |
| 14 | Prismatic Band of Eluding (12017, suffix 1772) | 61.8 |  |  |  | 61.8 | 62.9 | 53.1 | 70.0 | 60.8 | 40.0 | 39.8 | top |  |
| 15 | Initiate's Signet of Vigilance (275971) | 59.1 |  |  |  | 59.1 | 69.8 | 54.3 | 65.6 | 61.3 | 42.3 | 44.9 | top |  |
| 16 | Band of the Bound Wyrm (278395) | 51.0 |  |  |  | 51.0 | 68.6 | 37.3 | 49.2 | 51.6 | 41.3 | 41.4 | top |  |
| 17 | Nighthunt Signet (278547) | 66.1 |  |  |  | 66.1 | 67.0 | 61.1 | 67.9 | 63.3 | 57.0 | 55.7 | top |  |
| 18 | Signet of Darkhallow (278981) | 52.8 |  |  |  | 52.8 | 67.8 | 40.9 | 51.8 | 54.7 | 45.3 | 44.2 | top |  |
| 19 | Jungle Ring of Eluding (12016, suffix 1771) | 58.9 |  |  |  | 58.9 | 59.9 | 50.5 | 66.7 | 58.1 | 38.0 | 37.8 | top |  |
| 20 | Innervating Band (18701) | 60.5 |  |  |  | 60.5 | 61.2 | 53.2 | 64.0 | 55.8 | 46.3 | 46.0 | top |  |
| 21 | Dark Iron Ring of Eluding (11945, suffix 1766) | 55.9 |  |  |  | 55.9 | 57.0 | 48.0 | 63.4 | 55.4 | 36.0 | 35.8 | top |  |
| 22 | Arctic Ring of Eluding (12014, suffix 1766) | 55.9 |  |  |  | 55.9 | 57.0 | 48.0 | 63.4 | 55.4 | 36.0 | 35.8 | top |  |
| 24 | Band of the Steadfast Hero (22331) | 58.7 |  |  |  | 58.7 | 58.9 | 53.5 | 61.9 | 58.9 | 41.3 | 41.1 | top, guide |  |
| 25 | Ezra's Seal of Authenticity (276396) | 58.2 |  |  |  | 58.2 | 59.1 | 51.9 | 61.4 | 57.7 | 43.5 | 43.4 | top, guide |  |
| 26 | Warden's Signet of Ferocity (275981) | 46.6 |  |  |  | 46.6 | 59.6 | 34.2 | 43.9 | 45.3 | 38.3 | 38.5 | guide |  |
| 27 | Don Julio's Band (19325) | 44.2 |  |  |  | 44.2 | 58.6 | 35.7 | 43.9 | 47.6 | 37.4 | 37.5 | guide |  |
| 29 | Myrmidon's Signet (2246) | 57.0 |  |  |  | 57.0 | 58.1 | 50.9 | 56.9 | 52.6 | 49.4 | 49.3 | top |  |
| 30 | Rune Band of Wizardry (22339) | 43.1 |  |  |  | 43.1 | 57.3 | 32.8 | 42.0 | 43.6 | 35.7 | 35.9 | guide |  |
| 50 | Warden's Signet of Brilliance (275982) | 49.8 |  |  |  | 49.8 | 53.7 | 50.5 | 50.5 | 52.5 | 49.6 | 49.6 | top, guide |  |
| 54 | Venomvessel Ring (280015) | 35.9 |  |  |  | 35.9 | 49.8 | 23.9 | 34.0 | 35.7 | 27.2 | 27.3 | guide |  |
| 56 | Naglering (11669) | 50.7 | -4.7 |  |  | 46.0 | 46.3 | 42.2 | 47.9 | 45.4 | 33.3 | 33.2 | guide |  |
| 57 | Band of Flesh (13373) | 46.7 |  |  |  | 46.7 | 47.7 | 42.4 | 45.4 | 43.0 | 42.7 | 42.6 | guide |  |
| 58 | Watcher's Signet of Brilliance (275977) | 43.9 |  |  |  | 43.9 | 47.5 | 45.0 | 44.8 | 46.9 | 43.8 | 43.9 | top |  |
| 63 | Sawyer Family Seal (276333) | 38.8 |  |  |  | 38.8 | 40.6 | 37.7 | 36.6 | 37.2 | 43.9 | 43.9 | top |  |
| 64 | Ouroboros Ring (260216) | 41.7 |  |  |  | 41.7 | 43.2 | 39.1 | 39.7 | 38.6 | 40.4 | 40.4 | guide |  |
| 65 | Don Mauricio's Band of Domination (22433) | 39.3 |  |  |  | 39.3 | 42.5 | 40.4 | 40.2 | 42.1 | 39.3 | 39.4 | guide |  |
| 66 | Blackstone Ring (17713) | 29.5 |  |  |  | 29.5 | 42.2 | 18.8 | 27.9 | 29.5 | 21.9 | 22.1 | guide |  |
| 80 | Blood of the Martyr (17045) | 32.8 |  |  |  | 32.8 | 32.2 | 31.6 | 31.8 | 32.2 | 32.2 | 30.8 | guide |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 72.5 |  |  |  | 72.5 | 73.5 | 64.0 | 84.6 | 76.0 | 42.1 | 41.8 | top, current | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 70.6 |  |  |  | 70.6 | 72.1 | 59.8 | 81.3 | 72.6 | 43.4 | 43.2 | top, current: unmodelled use | yes |
| 3 | Seed of Eternity (278208) | 65.8 |  |  |  | 65.8 | 65.4 | 60.0 | 71.4 | 67.4 | 41.6 | 41.4 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 62.1 |  |  |  | 62.1 | 61.4 | 56.9 | 71.0 | 66.2 | 31.3 | 31.1 | top, guide |  |
| 5 | The Lion Horn of Stormwind (14557) | 38.2 |  |  |  | 38.2 | 37.8 | 35.0 | 43.7 | 40.7 | 19.3 | 19.1 | top, guide |  |
| 6 | Smotts' Compass (4130) | 35.3 |  |  |  | 35.3 | 36.0 | 29.9 | 40.6 | 36.3 | 21.7 | 21.6 | top, guide |  |
| 7 | Mark of Tyranny (13966) | 35.3 |  |  |  | 35.3 | 36.0 | 29.9 | 40.6 | 36.3 | 21.7 | 21.6 | top, guide |  |
| 8 | Frostwolf Insignia Rank 3 (17906) | 35.3 |  |  |  | 35.3 | 36.0 | 29.9 | 40.6 | 36.3 | 21.7 | 21.6 | top, unvalued: unmodelled use |  |
| 9 | Frostwolf Insignia Rank 4 (17907) | 35.3 |  |  |  | 35.3 | 36.0 | 29.9 | 40.6 | 36.3 | 21.7 | 21.6 | top, unvalued: unmodelled use |  |
| 10 | Frostwolf Insignia Rank 5 (17908) | 35.3 |  |  |  | 35.3 | 36.0 | 29.9 | 40.6 | 36.3 | 21.7 | 21.6 | top, unvalued: unmodelled use |  |
| 11 | Arena Grand Master (19024) | 35.3 |  |  |  | 35.3 | 36.0 | 29.9 | 40.6 | 36.3 | 21.7 | 21.6 | top, guide: unmodelled use |  |
| 12 | Prism of Duality (278304) | 17.8 | 3.6 |  |  | 21.5 | 36.1 | 10.2 | 20.5 | 22.7 | 13.2 | 13.4 | top |  |
| 13 | Chained Essence of Eranikus (10455) | 0.0 | 36.1 |  |  | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | 36.1 | top |  |
| 14 | The Hanging Thread (278939) | 35.7 |  |  |  | 35.7 | 35.0 | 33.7 | 35.6 | 31.0 | 31.8 | 31.8 | top |  |
| 15 | Demon's Blood (10779) | 31.1 |  |  |  | 31.1 | 29.4 | 29.7 | 35.0 | 29.3 | 18.8 | 18.7 | top |  |
| 16 | Fingerbreaker Stamp (276743) | 28.6 |  |  |  | 28.6 | 28.3 | 26.3 | 32.8 | 30.5 | 14.5 | 14.4 | top |  |
| 17 | Adaptive Combat Assistant (272437) | 13.6 | 7.1 |  |  | 20.7 | 32.7 | 20.1 | 24.7 | 22.7 | 18.5 | 21.5 | top, guide |  |
| 18 | Darkmoon Card: Heroism (19287) | 0.0 | 32.6 |  |  | 32.6 | 32.6 | 32.6 | 32.6 | 32.6 | 32.6 | 32.6 | top |  |
| 19 | Smolderweb's Eye (13213) | 15.5 |  |  |  | 15.5 | 27.7 | 6.2 | 14.6 | 16.5 | 8.7 | 8.8 | top, guide |  |
| 20 | Weakness Analyzer (272438) | 20.7 | 2.9 |  |  | 23.6 | 25.6 | 23.6 | 24.0 | 24.2 | 23.2 | 23.2 | top |  |
| 21 | Blackhand's Breadth (13965) | 8.7 | 12.2 |  |  | 20.9 | 22.7 | 23.8 | 22.7 | 24.8 | 21.7 | 21.7 | top |  |
| 22 | Force of Will (11810) | 19.1 | 2.3 |  |  | 21.4 | 21.2 | 19.8 | 24.1 | 22.6 | 11.9 | 11.9 | top, guide |  |
| 23 | Shen'dralar Relic (277559) | 23.5 |  |  |  | 23.5 | 23.2 | 22.2 | 23.1 | 20.7 | 21.8 | 21.8 | top, guide |  |
| 25 | Relentless Raider's Seal (272060) | 22.2 |  |  |  | 22.2 | 22.1 | 20.6 | 21.4 | 19.8 | 20.9 | 20.9 | top |  |
| 27 | Defiler's Talisman (20072) | 21.6 |  |  |  | 21.6 | 21.8 | 19.4 | 20.1 | 19.8 | 20.9 | 20.9 | top, unvalued: unmodelled use |  |
| 29 | Briarwood Reed (12930) | 17.2 |  |  |  | 17.2 | 18.9 | 17.3 | 17.6 | 17.7 | 16.9 | 16.9 | guide |  |
| 31 | Defiler's Talisman (21115) | 18.0 |  |  |  | 18.0 | 18.2 | 16.2 | 16.7 | 16.5 | 17.4 | 17.4 | unvalued: unmodelled use |  |
| 32 | Ultra-Flash Shadow Reflector (18639) | 16.0 |  |  |  | 16.0 | 14.1 | 16.2 | 17.5 | 12.0 | 12.2 | 12.2 | unvalued: unmodelled use |  |
| 35 | Guardian Talisman (1490) | 16.2 |  |  |  | 16.2 | 16.3 | 14.6 | 15.1 | 14.9 | 15.7 | 15.7 | guide |  |
| 37 | Glimmering Mithril Insignia (10418) | 14.7 |  |  |  | 14.7 | 15.5 | 14.7 | 14.3 | 13.7 | 14.2 | 14.2 | unvalued: unmodelled use |  |
| 39 | Cannonball Runner (13382) | 7.4 |  |  |  | 7.4 | 13.5 | 2.7 | 7.0 | 8.0 | 4.0 | 4.1 | unvalued: unmodelled use |  |
| 48 | Smoking Heart of the Mountain (11811) | 6.5 |  |  |  | 6.5 | 5.8 | 6.7 | 7.0 | 5.1 | 5.2 | 5.2 | guide |  |
| 58 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | guide |  |
| 67 | Heart of Noxxion (17744) | 1.6 |  |  |  | 1.6 | 1.4 | 1.7 | 1.5 | 1.5 | 1.6 | 1.6 | unvalued: unmodelled use |  |
| 70 | Ankh of Life (1713) | -0.4 |  |  |  | -0.4 | 0.1 | 0.1 | 0.2 | 0.0 | -1.1 | -1.1 | unvalued: unmodelled use |  |
| 72 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 109 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 113 | Heart of Wyrmthalak (22321) | 0.0 | -1.7 |  |  | -1.7 | -1.7 | -1.7 | -1.7 | -1.7 | -1.7 | -1.7 | guide |  |

## mainhand (35 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 104.4 | -1.0 | -20.1 |  | 83.4 | 91.0 | 84.7 | 85.8 | 87.3 | 81.1 | 79.3 | top, guide |  |
| 2 | Blade of Necromancy (22332) | 82.7 |  |  |  | 82.7 | 90.7 | 82.8 | 84.4 | 85.1 | 81.1 | 81.2 | top, current | yes |
| 3 | Flurry Axe (871) | 0.0 | 55.8 | 11.0 |  | 66.9 | 66.9 | 66.9 | 66.9 | 66.9 | 66.9 | 66.9 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 74.0 |  | -14.0 |  | 60.0 | 66.1 | 58.8 | 60.4 | 60.7 | 58.0 | 58.0 | top, guide |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 61.9 |  | -31.7 |  | 30.1 | 35.2 | 29.1 | 30.5 | 30.7 | 28.5 | 28.5 | top |  |
| 6 | Bone Slicing Hatchet (18737) | 47.4 |  | -20.2 |  | 27.1 | 27.7 | 21.4 | 30.5 | 23.5 | 15.0 | 14.8 | top |  |
| 7 | Grave Scepter (15863) | 53.5 |  | -33.1 |  | 20.4 | 24.0 | 21.1 | 21.6 | 22.5 | 19.2 | 18.1 | top, guide |  |
| 8 | Swiftstrike Cudgel (11964) | 26.6 |  | -17.0 |  | 9.6 | 19.6 | 0.3 | 10.5 | 9.4 | -0.4 | -0.4 | top |  |
| 9 | The Jaw Breaker (22322) | 9.8 |  | 5.9 |  | 15.7 | 17.6 | 18.5 | 17.5 | 19.6 | 16.4 | 16.4 | top |  |
| 10 | Hanzo Sword (8190) | 0.0 | 4.2 | 13.7 |  | 17.9 | 17.9 | 17.9 | 17.9 | 17.9 | 17.9 | 17.9 | top |  |
| 11 | Masterwork Stormhammer (12794) | 0.0 | 9.2 | 2.8 |  | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | 11.9 | top |  |
| 12 | Eluvi'tor (284042) | -0.3 |  | 5.9 |  | 5.6 | 5.9 | 5.9 | 6.0 | 5.9 | 5.1 | 5.1 | top |  |
| 13 | Soul Breaker (13408) | 0.0 | 9.5 | -7.3 |  | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | 2.2 | top |  |
| 14 | Silent Fang (13953) | 0.0 |  | 1.1 |  | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top, unvalued: unmodelled chance on hit |  |
| 15 | Quel'Serrar (18348) | 19.8 | 49.8 | -84.5 |  | -14.9 | -14.8 | -17.0 | -16.3 | -16.6 | -15.6 | -15.6 | top |  |
| 16 | Mirah's Song (15806) | 31.2 |  | -51.7 |  | -20.6 | -19.7 | -24.1 | -17.8 | -22.7 | -28.9 | -29.1 | top |  |
| 17 | Eventide Blade (278221) | 121.2 |  | -153.2 |  | -31.9 | -19.3 | -28.9 | -27.8 | -24.7 | -33.3 | -33.1 | top |  |
| 18 | Beastbreaker (278222) | 16.1 |  | -40.6 |  | -24.5 | -24.1 | -26.0 | -25.4 | -25.7 | -25.3 | -25.2 | top |  |
| 19 | Amalgamation Splitter (280207) | 57.5 |  | -86.6 |  | -29.1 | -28.4 | -36.0 | -25.9 | -33.6 | -42.4 | -42.6 | top |  |
| 20 | Riftbite (278665) | 0.0 |  | -31.4 |  | -31.4 | -31.4 | -31.4 | -31.4 | -31.4 | -31.4 | -31.4 | top |  |
| 25 | Greenhammer (279261) | 60.1 |  | -120.9 |  | -60.8 | -48.1 | -75.4 | -60.7 | -63.4 | -75.7 | -75.7 | guide |  |
| 29 | Fist of Stone (17733) | 19.7 |  | -75.7 |  | -56.0 | -55.7 | -57.9 | -57.2 | -57.5 | -57.0 | -57.0 | unvalued: unmodelled chance on hit |  |
| 34 | Iceblade Hacker (13952) | 0.0 | 106.0 | -170.1 |  | -64.0 | -64.0 | -64.0 | -64.0 | -64.0 | -64.0 | -64.0 | guide |  |
| 37 | Fist of Stone (17943) | 5.9 |  | -77.8 |  | -71.9 | -71.6 | -71.9 | -72.1 | -72.3 | -72.1 | -72.1 | unvalued: unmodelled chance on hit |  |
| 45 | Fist of the Damned (10804) | 9.5 |  | -90.6 |  | -81.0 | -81.1 | -81.8 | -79.7 | -80.4 | -85.7 | -85.8 | unvalued: unmodelled chance on hit |  |
| 48 | Mastersmith's Hammer (18048) | 111.0 |  | -211.9 |  | -100.9 | -81.0 | -112.1 | -101.4 | -99.1 | -109.8 | -109.7 | guide |  |
| 50 | Hammer of the Fallen Thane (227935) | 89.0 |  | -175.5 |  | -86.5 | -83.2 | -87.3 | -85.2 | -85.1 | -89.1 | -91.2 | guide: unmodelled chance on hit |  |
| 54 | Jang'thraze the Protector (9380) | 0.0 |  | -93.4 |  | -93.4 | -93.4 | -93.4 | -93.4 | -93.4 | -93.4 | -93.4 | unvalued: unmodelled use, chance on hit |  |
| 55 | Jang'thraze the Protector (11086) | 0.0 |  | -93.4 |  | -93.4 | -93.4 | -93.4 | -93.4 | -93.4 | -93.4 | -93.4 | unvalued: unmodelled use, chance on hit |  |
| 63 | Ironwood Blade (279259) | 40.6 |  | -153.9 |  | -113.3 | -100.4 | -125.1 | -115.7 | -114.2 | -121.0 | -120.9 | guide |  |
| 71 | Arbiter's Blade (11784) | 94.3 |  | -224.4 |  | -130.1 | -115.8 | -137.8 | -130.3 | -128.3 | -136.6 | -137.1 | guide |  |
| 82 | Elderwild Construction Hammer (281586) | 93.4 |  | -235.2 |  | -141.8 | -136.1 | -142.5 | -141.1 | -140.1 | -143.8 | -145.1 | guide |  |
| 111 | Serenity (12781) | 0.0 |  | -172.0 |  | -172.0 | -172.0 | -172.0 | -172.0 | -172.0 | -172.0 | -172.0 | unvalued: unmodelled chance on hit |  |
| 144 | Mass of McGowan (13006) | 23.2 |  | -235.9 |  | -212.7 | -212.0 | -214.8 | -214.0 | -214.4 | -213.5 | -213.5 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -245.7 |  | -245.7 | -245.7 | -245.7 | -245.7 | -245.7 | -245.7 | -245.7 | unvalued: unmodelled chance on hit |  |

## offhand (50 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 553.6 |  |  |  | 553.6 | 594.6 | 547.2 | 538.2 | 526.6 | 555.8 | 554.4 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 557.6 |  |  |  | 557.6 | 586.2 | 556.4 | 547.9 | 530.6 | 547.8 | 547.6 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 553.8 |  |  |  | 553.8 | 581.1 | 547.3 | 548.8 | 528.7 | 534.0 | 533.8 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 508.2 |  |  |  | 508.2 | 537.9 | 512.1 | 495.7 | 484.3 | 516.8 | 516.8 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 494.2 |  |  |  | 494.2 | 522.3 | 496.4 | 478.9 | 467.8 | 511.8 | 511.8 | top, top shield, guide |  |
| 6 | Draconian Deflector (12602) | 465.6 |  |  |  | 465.6 | 488.7 | 463.9 | 460.5 | 445.2 | 449.9 | 449.7 | top, top shield, guide |  |
| 7 | Barrier Shield (18499) | 461.3 |  |  |  | 461.3 | 483.9 | 467.1 | 461.0 | 437.1 | 453.0 | 453.0 | top, top shield, guide |  |
| 8 | Intricately Runed Shield (18696) | 457.0 |  |  |  | 457.0 | 483.6 | 460.0 | 443.5 | 433.4 | 473.7 | 473.7 | top, top shield, guide |  |
| 9 | Bloodfur Bulwark (280063) | 454.7 |  |  |  | 454.7 | 475.8 | 458.2 | 454.0 | 429.8 | 442.4 | 442.4 | top, top shield, guide |  |
| 10 | Darrowshire Strongguard (14002) | 444.8 |  |  |  | 444.8 | 468.1 | 445.0 | 436.1 | 422.7 | 440.9 | 440.8 | top, top shield, guide |  |
| 11 | Draconian Aegis of the Legion (22336) | 438.5 |  |  |  | 438.5 | 464.2 | 440.8 | 427.0 | 415.6 | 446.1 | 446.1 | top, guide |  |
| 12 | Avalanchion's Stony Hide (18673) | 435.0 |  |  |  | 435.0 | 459.1 | 435.9 | 421.5 | 410.9 | 446.8 | 446.8 | top, top shield |  |
| 13 | Raptorscale Bulwark (280014) | 433.3 |  |  |  | 433.3 | 458.3 | 433.4 | 426.1 | 411.1 | 434.5 | 434.4 | top |  |
| 14 | Skullflame Shield (1168) | 429.5 | 5.0 |  |  | 434.5 | 458.1 | 438.3 | 423.9 | 409.0 | 440.6 | 440.6 | top, guide |  |
| 15 | Petrified Bark Shield (18352) | 431.9 |  |  |  | 431.9 | 457.4 | 436.4 | 419.3 | 409.6 | 449.4 | 449.4 | top, top shield |  |
| 16 | Antique Bulwark (281637) | 435.2 |  |  |  | 435.2 | 456.7 | 432.9 | 428.9 | 415.0 | 422.9 | 422.8 | top |  |
| 17 | Observer's Shield (18485) | 420.8 |  |  |  | 420.8 | 453.0 | 414.3 | 408.3 | 399.7 | 421.6 | 419.8 | top, guide |  |
| 18 | Triumphant Shield of the Monkey (15687, suffix 614) | 426.1 |  |  |  | 426.1 | 448.5 | 423.3 | 417.9 | 401.4 | 423.7 | 423.5 | top |  |
| 19 | Sacred Protector (16998) | 426.6 |  |  |  | 426.6 | 447.9 | 427.9 | 413.7 | 402.7 | 434.0 | 432.6 | top, guide |  |
| 20 | Masterwork Shield of Blocking (10271, suffix 1678) | 431.3 |  |  |  | 431.3 | 447.3 | 436.9 | 445.6 | 407.1 | 388.0 | 388.0 | top |  |
| 21 | Hyperion Shield of Blocking (10367, suffix 1678) | 431.3 |  |  |  | 431.3 | 447.3 | 436.9 | 445.6 | 407.1 | 388.0 | 388.0 | top, top shield |  |
| 22 | Exalted Shield of Blocking (14982, suffix 1678) | 431.3 |  |  |  | 431.3 | 447.3 | 436.9 | 445.6 | 407.1 | 388.0 | 388.0 | top, top shield |  |
| 23 | Rattlecage Buckler (14528) | 423.7 |  |  |  | 423.7 | 444.4 | 426.7 | 412.5 | 399.9 | 430.2 | 428.5 | top |  |
| 25 | Argent Defender (13243) | 418.4 |  |  |  | 418.4 | 441.7 | 419.8 | 406.1 | 394.6 | 425.8 | 425.8 | top, guide |  |
| 26 | Plague Defiled Buckler (276456) | 417.5 |  |  |  | 417.5 | 441.4 | 419.5 | 406.1 | 395.2 | 424.7 | 424.7 | top |  |
| 27 | Dreadguard's Protector (18756) | 416.8 |  |  |  | 416.8 | 441.1 | 418.8 | 405.3 | 393.5 | 424.2 | 424.3 | top |  |
| 28 | Mercurial Guard of Blocking (10158, suffix 1678) | 425.1 |  |  |  | 425.1 | 440.7 | 430.6 | 439.6 | 401.2 | 381.5 | 381.5 | top |  |
| 30 | Garrett Family Crest (13083) | 413.1 |  |  |  | 413.1 | 436.3 | 415.7 | 404.6 | 390.7 | 415.7 | 415.1 | guide |  |
| 50 | Blackskull Shield (1169) | 368.5 |  |  |  | 368.5 | 399.6 | 369.9 | 362.2 | 349.9 | 371.4 | 374.1 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 52.3 |  |  |  | 52.3 | 52.9 | 46.2 | 54.3 | 48.2 | 41.6 | 41.4 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 52.3 |  |  |  | 52.3 | 52.9 | 46.2 | 54.3 | 48.2 | 41.6 | 41.4 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 52.3 |  |  |  | 52.3 | 52.9 | 46.2 | 54.3 | 48.2 | 41.6 | 41.4 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 47.5 |  |  |  | 47.5 | 48.1 | 42.0 | 49.3 | 43.8 | 37.8 | 37.7 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 47.5 |  |  |  | 47.5 | 48.1 | 42.0 | 49.3 | 43.8 | 37.8 | 37.7 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 47.5 |  |  |  | 47.5 | 48.1 | 42.0 | 49.3 | 43.8 | 37.8 | 37.7 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 47.5 |  |  |  | 47.5 | 48.1 | 42.0 | 49.3 | 43.8 | 37.8 | 37.7 | top held |  |
| 99 | Mystical Orb of Agility (15938, suffix 212) | 41.3 |  |  |  | 41.3 | 41.8 | 36.1 | 45.6 | 38.2 | 28.5 | 28.3 | top held |  |
| 100 | Councillor's Scepter of Agility (15939, suffix 212) | 41.3 |  |  |  | 41.3 | 41.8 | 36.1 | 45.6 | 38.2 | 28.5 | 28.3 | top held |  |
| 100 | Councillor's Scepter of the Monkey (15939, suffix 608) | 42.8 |  |  |  | 42.8 | 43.2 | 37.8 | 44.4 | 39.4 | 34.1 | 33.9 | top held |  |
| 102 | Arachnidian Branch of Agility (15985, suffix 212) | 41.3 |  |  |  | 41.3 | 41.8 | 36.1 | 45.6 | 38.2 | 28.5 | 28.3 | top held |  |
| 102 | Arachnidian Branch of the Monkey (15985, suffix 608) | 42.8 |  |  |  | 42.8 | 43.2 | 37.8 | 44.4 | 39.4 | 34.1 | 33.9 | top held |  |
| 103 | Abjurer's Crystal of the Monkey (9944, suffix 608) | 42.8 |  |  |  | 42.8 | 43.2 | 37.8 | 44.4 | 39.4 | 34.1 | 33.9 | top held |  |
| 105 | Tome of Knowledge (13385) | 42.9 |  |  |  | 42.9 | 42.2 | 38.7 | 44.3 | 40.2 | 35.2 | 33.9 | top held |  |
| 106 | Despair's End (278405) | 41.0 |  |  |  | 41.0 | 39.7 | 39.0 | 39.2 | 39.8 | 40.2 | 38.4 | top held |  |
| 107 | Tome of the Darkspear Prophecy (272087) | 40.6 |  |  |  | 40.6 | 40.2 | 37.8 | 38.5 | 38.6 | 39.5 | 38.6 | top held |  |
| 108 | Ancient Cornerstone Grimoire (17067) | 39.8 |  |  |  | 39.8 | 39.5 | 39.4 | 39.4 | 40.2 | 38.7 | 36.7 | top held, unvalued: unmodelled use |  |
| 131 | Furbolg Medicine Pouch (16768) | 18.0 |  |  |  | 18.0 | 18.2 | 16.2 | 16.7 | 16.5 | 17.4 | 17.4 | unvalued: unmodelled use |  |
| 135 | Book of the Dead (13353) | 15.6 |  |  |  | 15.6 | 13.0 | 15.4 | 14.9 | 15.5 | 14.9 | 12.8 | unvalued: unmodelled use |  |
| 148 | Testament of Hope (13315) | 6.7 |  |  |  | 6.7 | 7.6 | 6.9 | 7.1 | 7.1 | 6.3 | 6.3 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -44.2 |  |  |  | -44.2 | -45.3 | -37.8 | -48.2 | -40.2 | -31.5 | -31.9 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 48.4 |  |  |  | 48.4 | 51.9 | 49.7 | 46.1 | 47.9 | 60.5 | 60.5 | top, current | yes |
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

