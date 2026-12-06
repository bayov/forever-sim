# Shortlist: paladin_protection_max_survival

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b4729be4de72d346073d`, in 2m28s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 327.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 321.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 51.9118, Crit 32.1883, Parry 31.8795, Dodge 28.2401, Block 25.9081, Hit 10.1653
- below 8% hit: Hit 48.6878, Crit 29.6526, Expertise 22.9425, Parry 18.4115, Block 17.4543, Dodge 16.0349
- above 8% hit: Expertise 52.0640, Parry 32.7346, Crit 32.3301, Dodge 29.4826, Block 25.7622, Hit 11.5839
- below 440 Defense: Expertise 42.8138, Parry 41.7479, Dodge 38.2163, Crit 30.3941, Block 22.2419, Hit 14.0956
- above 440 Defense: Expertise 39.2026, Parry 33.6230, Dodge 33.1911, Crit 28.0757, Block 17.2531, Hit 10.8451

## head (39 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 267.7 |  |  |  | 267.7 | 340.5 | 270.8 | 259.7 | 228.4 | top, current |  |
| 2 | Lionheart Helm (12640) | 225.8 |  |  |  | 225.8 | 297.2 | 229.2 | 214.9 | 181.9 | top, current |  |
| 3 | Soulforge Faceguard (226989) | 275.8 |  |  | 20.1 | 295.9 | 289.9 | 297.0 | 282.5 | 245.0 | top, guide | yes |
| 4 | Soulforge Greathelm (226976) | 264.9 |  |  | 20.1 | 285.0 | 282.9 | 285.8 | 268.4 | 234.9 | top |  |
| 5 | Enriched Thorium Helm (250597) | 280.0 |  |  |  | 280.0 | 263.9 | 280.8 | 272.3 | 238.0 | top, guide |  |
| 6 | Helm of the Executioner (22411) | 217.4 |  |  |  | 217.4 | 273.6 | 220.3 | 206.9 | 171.7 | top, guide |  |
| 7 | Helm of Valor (16731) | 246.3 |  |  | 15.6 | 261.9 | 255.8 | 263.5 | 247.6 | 209.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Outlaw's Collar (279253) | 255.6 |  |  |  | 255.6 | 240.3 | 258.4 | 251.2 | 212.7 | top |  |
| 9 | Soulforge Crown (226981) | 231.7 |  |  | 20.1 | 251.8 | 250.6 | 252.7 | 233.8 | 202.7 | top |  |
| 10 | Lightforge Helm (16727) | 216.6 |  |  | 27.1 | 243.7 | 241.8 | 245.0 | 233.3 | 195.9 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Helm of Narv (2245) | 241.3 |  |  |  | 241.3 | 230.8 | 243.7 | 234.9 | 195.9 | top |  |
| 12 | Enchanted Thorium Helm (12620) | 241.9 |  |  |  | 241.9 | 225.8 | 242.7 | 235.4 | 201.1 | top, guide |  |
| 13 | Dinofrill Casque (280019) | 232.2 |  |  |  | 232.2 | 220.5 | 234.5 | 224.6 | 187.7 | top |  |
| 14 | The Black Helm (276071) | 233.7 |  |  |  | 233.7 | 219.1 | 234.4 | 226.7 | 193.8 | top, guide |  |
| 15 | Exalted Helmet of the Defender (14979, suffix 990598) | 229.1 |  |  |  | 229.1 | 214.4 | 229.9 | 222.9 | 191.6 | top |  |
| 15 | Exalted Helmet of the Monkey (14979, suffix 638) | 231.6 |  |  |  | 231.6 | 221.7 | 233.9 | 221.7 | 180.3 | top |  |
| 16 | Grand Crusader's Helm (18718) | 229.3 |  |  |  | 229.3 | 226.4 | 229.8 | 213.1 | 184.4 | top, guide |  |
| 17 | Hyperion Helm of the Defender (10388, suffix 990598) | 227.7 |  |  |  | 227.7 | 213.0 | 228.4 | 221.6 | 190.6 | top, guide |  |
| 17 | Hyperion Helm of the Monkey (10388, suffix 635) | 223.3 |  |  |  | 223.3 | 214.0 | 225.5 | 213.4 | 173.5 | top |  |
| 18 | Blessed Plate Helm (250593) | 201.5 |  |  | 21.3 | 222.8 | 219.8 | 223.2 | 209.4 | 186.8 | top |  |
| 19 | Commander's Helm of the Defender (10379, suffix 990599) | 220.4 |  |  |  | 220.4 | 207.3 | 221.1 | 213.6 | 183.5 | top |  |
| 19 | Commander's Helm of the Monkey (10379, suffix 635) | 220.4 |  |  |  | 220.4 | 211.1 | 222.6 | 210.9 | 171.5 | top |  |
| 20 | Helm of Awareness (18313) | 211.6 |  |  |  | 211.6 | 186.7 | 214.8 | 217.1 | 180.7 | top |  |
| 21 | Heroic Skullcap of the Defender (14935, suffix 990597) | 215.6 |  |  |  | 215.6 | 202.6 | 216.3 | 209.1 | 179.8 | top |  |
| 22 | Beaststalker's Cap (16677) | 198.9 |  |  | 14.0 | 213.0 | 204.7 | 215.3 | 208.5 | 173.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Mask of the Unforgiven (13404) | 146.4 |  |  |  | 146.4 | 210.7 | 149.7 | 154.3 | 132.7 | top |  |
| 31 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 206.9 |  |  |  | 206.9 | 191.7 | 207.7 | 201.5 | 170.0 | guide |  |
| 37 | Imperial Plate Helm (12427) | 171.3 |  |  | 26.1 | 197.4 | 195.9 | 197.9 | 183.5 | 158.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Savage Gladiator Helm (11729) | 192.9 |  |  |  | 192.9 | 185.6 | 194.6 | 186.2 | 155.6 | unvalued: set not in the sim |  |
| 43 | Shadowcraft Cap (16707) | 173.5 |  |  | 14.0 | 187.5 | 176.6 | 189.6 | 186.9 | 158.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Coif of Elements (16667) | 149.2 |  |  | 27.1 | 176.3 | 178.2 | 176.8 | 167.0 | 149.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Defias Enforcer's Mask (287019) | 154.9 |  |  |  | 154.9 | 124.4 | 155.6 | 140.8 | 124.0 | unvalued: set not in the sim |  |
| 101 | Dreadmist Mask (16698) | 105.2 |  |  | 27.1 | 132.3 | 134.1 | 132.7 | 128.9 | 119.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Wildheart Cowl (16720) | 84.9 |  |  | 32.1 | 117.0 | 119.2 | 117.3 | 112.3 | 102.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | The Postmaster's Band (13390) | 92.7 |  |  | 18.4 | 111.0 | 113.3 | 111.4 | 108.1 | 100.7 | set partner |  |
| 123 | Magister's Crown (16686) | 81.2 |  |  | 27.1 | 108.3 | 111.9 | 108.7 | 105.5 | 98.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Devout Crown (16693) | 78.1 |  |  | 27.1 | 105.1 | 108.0 | 105.5 | 102.1 | 93.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Twilight Cultist Cowl (20408) | 13.1 |  |  |  | 13.1 | 13.1 | 13.1 | 11.4 | 9.0 | unvalued: set not in the sim |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (38 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Amulet of the Darkmoon (19491) | 114.7 |  |  |  | 114.7 | 104.5 | 116.4 | 118.4 | 100.0 | top, current | yes |
| 2 | Horn of Ve'han (275736) | 66.0 |  |  |  | 66.0 | 107.5 | 68.1 | 75.7 | 65.4 | top, guide |  |
| 3 | Talisman of Evasion (13177) | 84.0 |  |  |  | 84.0 | 58.2 | 85.9 | 102.5 | 89.2 | top, guide |  |
| 4 | Orb of the Darkmoon (19426) | 100.3 |  |  |  | 100.3 | 97.5 | 100.5 | 98.8 | 92.6 | top, guide |  |
| 5 | Nacreous Shell Necklace (22403) | 59.6 |  |  |  | 59.6 | 98.2 | 61.2 | 62.7 | 56.1 | top, guide |  |
| 6 | Evil Eye Pendant (18381) | 86.1 |  |  |  | 86.1 | 67.4 | 87.3 | 97.4 | 83.6 | top |  |
| 7 | Scout's Medallion (19534) | 86.7 |  |  |  | 86.7 | 78.9 | 88.1 | 89.5 | 74.1 | top |  |
| 8 | Everstaring Abomination Eye (284097) | 50.5 |  |  |  | 50.5 | 88.5 | 52.3 | 53.3 | 44.6 | top |  |
| 9 | Emberfury Talisman (12929) | 88.1 |  |  |  | 88.1 | 75.7 | 88.3 | 77.8 | 70.5 | top |  |
| 10 | Star of Mystaria (12103) | 35.5 |  |  |  | 35.5 | 86.5 | 37.5 | 40.0 | 33.0 | top |  |
| 11 | Artifact Seeker's Pendant (277202) | 85.1 |  |  |  | 85.1 | 80.0 | 85.9 | 85.6 | 73.8 | top |  |
| 12 | Verek's Collar (11755) | 71.0 |  |  |  | 71.0 | 53.3 | 72.3 | 83.5 | 74.4 | top, guide |  |
| 13 | Beads of Ogre Might (22150) | 44.0 |  |  |  | 44.0 | 81.7 | 45.6 | 47.3 | 41.2 | top |  |
| 14 | Pendant of Celerity (22340) | 47.2 |  |  |  | 47.2 | 80.9 | 49.5 | 53.7 | 42.9 | top |  |
| 15 | Prismatic Pendant of the Defender (12048, suffix 990423) | 72.7 |  |  |  | 72.7 | 65.0 | 73.0 | 75.8 | 68.9 | top |  |
| 15 | Prismatic Pendant of the Monkey (12048, suffix 612) | 71.8 |  |  |  | 71.8 | 66.0 | 73.0 | 73.7 | 61.2 | top |  |
| 16 | Medallion of Grand Marshal Morris (13091) | 65.3 |  |  |  | 65.3 | 48.7 | 65.4 | 75.5 | 68.8 | top, guide |  |
| 17 | Woven Ivy Necklace (19159) | 72.4 |  |  |  | 72.4 | 67.2 | 73.3 | 73.6 | 62.7 | top |  |
| 18 | Vermilion Necklace of the Defender (12027, suffix 990424) | 69.6 |  |  |  | 69.6 | 62.0 | 69.8 | 72.8 | 66.3 | top |  |
| 18 | Vermilion Necklace of the Monkey (12027, suffix 611) | 68.1 |  |  |  | 68.1 | 62.8 | 69.2 | 69.7 | 58.0 | top |  |
| 19 | Granite Necklace of the Defender (12036, suffix 990424) | 69.6 |  |  |  | 69.6 | 62.0 | 69.8 | 72.8 | 66.3 | top |  |
| 19 | Granite Necklace of the Monkey (12036, suffix 611) | 68.1 |  |  |  | 68.1 | 62.8 | 69.2 | 69.7 | 58.0 | top |  |
| 20 | Jungle Necklace of the Defender (12046, suffix 990424) | 69.6 |  |  |  | 69.6 | 62.0 | 69.8 | 72.8 | 66.3 | top |  |
| 21 | Scout's Medallion (19535) | 69.3 |  |  |  | 69.3 | 63.1 | 70.5 | 71.6 | 59.2 | top |  |
| 22 | Sunprism Pendant (20649) | 66.2 |  |  |  | 66.2 | 60.1 | 67.4 | 68.6 | 56.6 | top |  |
| 23 | Mark of Captivity (287024) | 63.5 |  |  |  | 63.5 | 54.5 | 63.7 | 67.9 | 61.5 | top |  |
| 24 | Lady Maye's Pendant (14558) | 65.6 |  |  |  | 65.6 | 67.3 | 65.9 | 64.6 | 60.1 | top |  |
| 25 | Quicksilver Pendant of the Defender (12026, suffix 990244) | 63.5 |  |  |  | 63.5 | 56.0 | 63.7 | 66.8 | 60.8 | top |  |
| 26 | Obsidian Pendant of the Defender (12035, suffix 990244) | 63.5 |  |  |  | 63.5 | 56.0 | 63.7 | 66.8 | 60.8 | top |  |
| 27 | Swamp Pendant of the Defender (12045, suffix 990244) | 63.5 |  |  |  | 63.5 | 56.0 | 63.7 | 66.8 | 60.8 | top |  |
| 28 | Conqueror's Medallion (12059) | 65.9 |  |  |  | 65.9 | 62.5 | 66.5 | 66.0 | 57.7 | top |  |
| 30 | Museum Keeper's Chain (281636) | 64.9 |  |  |  | 64.9 | 65.0 | 65.2 | 63.8 | 59.1 | top |  |
| 33 | Beads of Ogre Mojo (22149) | 61.8 |  |  |  | 61.8 | 62.1 | 61.9 | 60.9 | 57.3 | guide |  |
| 35 | Archlight Talisman (15856) | 61.7 |  |  |  | 61.7 | 61.8 | 61.9 | 60.8 | 56.8 | guide |  |
| 37 | Drakefire Amulet (16309) | 58.9 |  |  |  | 58.9 | 39.5 | 59.0 | 41.6 | 35.0 | guide |  |
| 51 | Mark of Fordring (15411) | 45.3 |  |  |  | 45.3 | 42.2 | 45.4 | 43.5 | 41.2 | current |  |
| 69 | Lei of Lilies (1315) | 31.1 |  |  |  | 31.1 | 30.6 | 31.3 | 30.2 | 26.0 | unvalued: unmodelled use |  |
| 76 | Lady Alizabeth's Pendant (13002) | 24.8 |  |  |  | 24.8 | 24.5 | 25.0 | 24.1 | 20.8 | guide |  |

## shoulder (36 of 2170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defiler's Plate Spaulders (20212) | 263.8 |  |  | 12.6 | 276.4 | 266.5 | 278.4 | 263.9 | 221.4 | top, current | yes |
| 2 | Darkspear Mantle (272107) | 257.6 |  |  |  | 257.6 | 253.0 | 258.7 | 238.9 | 204.0 | top |  |
| 3 | Soulforge Pauldrons (226987) | 236.8 |  |  | 20.1 | 256.9 | 240.9 | 257.5 | 243.6 | 209.1 | top, guide |  |
| 4 | Defiler's Lamellar Spaulders (20184) | 249.0 |  |  |  | 249.0 | 241.2 | 251.0 | 237.1 | 196.9 | top |  |
| 5 | Soulforge Spaulders (226969) | 229.5 |  |  | 20.1 | 249.5 | 220.9 | 250.2 | 225.9 | 197.6 | top, current |  |
| 6 | Darkspear Spaulders (272108) | 246.7 |  |  |  | 246.7 | 242.6 | 247.8 | 227.8 | 192.7 | top |  |
| 7 | Lightforge Spaulders (16729) | 184.6 |  |  | 27.1 | 211.6 | 244.7 | 213.9 | 202.6 | 171.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Stockade Pauldrons (14552) | 239.7 |  |  |  | 239.7 | 221.5 | 240.4 | 236.1 | 204.7 | top, guide |  |
| 9 | Darkspear Epaulets (272106) | 234.3 |  |  |  | 234.3 | 218.3 | 237.1 | 230.0 | 190.2 | top |  |
| 10 | Spaulders of Valor (16733) | 215.7 |  |  | 15.6 | 231.3 | 219.4 | 232.7 | 223.8 | 190.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Defiler's Chain Pauldrons (20158) | 196.2 |  |  | 12.6 | 208.7 | 201.3 | 211.1 | 204.0 | 169.8 | top |  |
| 12 | Ebonsteel Spaulders (12557) | 207.1 |  |  |  | 207.1 | 201.9 | 208.5 | 193.5 | 158.8 | top, guide |  |
| 13 | Darkspear Pauldrons (272105) | 200.2 |  |  |  | 200.2 | 184.1 | 203.0 | 200.2 | 166.9 | top |  |
| 14 | Defiler's Leather Shoulders (20194) | 186.5 |  |  | 12.6 | 199.1 | 189.1 | 201.2 | 195.7 | 165.3 | top |  |
| 15 | Bleak Eye Shoulderplates (280075) | 197.0 |  |  |  | 197.0 | 191.9 | 198.9 | 186.6 | 151.6 | top |  |
| 16 | Slamshot Shoulders (13166) | 177.9 |  |  |  | 177.9 | 196.1 | 179.5 | 165.7 | 137.0 | top, guide |  |
| 17 | Hyperion Pauldrons of the Defender (10390, suffix 990519) | 189.7 |  |  |  | 189.7 | 178.7 | 190.4 | 183.0 | 156.4 | top |  |
| 18 | Defiler's Mail Pauldrons (20203) | 173.5 |  |  | 12.6 | 186.0 | 183.5 | 187.4 | 182.3 | 151.9 | top |  |
| 19 | Soulforge Epaulets (226979) | 164.6 |  |  | 20.1 | 184.6 | 185.9 | 185.3 | 170.2 | 145.2 | top |  |
| 20 | Bile-etched Spaulders (18384) | 185.4 |  |  |  | 185.4 | 174.5 | 185.8 | 179.1 | 153.8 | top, guide |  |
| 21 | Bulky Iron Spaulders (18493) | 185.2 |  |  |  | 185.2 | 172.7 | 185.6 | 179.0 | 153.2 | top |  |
| 22 | Exalted Epaulets of the Monkey (14981, suffix 621) | 183.8 |  |  |  | 183.8 | 176.6 | 185.6 | 174.6 | 141.4 | top |  |
| 30 | Sentinel's Pauldrons (250577) | 172.3 |  |  |  | 172.3 | 155.3 | 172.8 | 172.0 | 148.3 | top |  |
| 31 | Blessed Plate Pauldrons (250586) | 150.9 |  |  | 21.3 | 172.2 | 170.2 | 172.6 | 161.4 | 142.8 | set partner |  |
| 37 | Beaststalker's Mantle (16679) | 149.3 |  |  | 14.0 | 163.4 | 158.6 | 164.9 | 157.7 | 132.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Savage Gladiator Shoulders (277117) | 127.2 |  |  |  | 127.2 | 164.5 | 129.0 | 122.8 | 103.0 | unvalued: set not in the sim |  |
| 49 | Imperial Plate Shoulders (12428) | 128.9 |  |  | 26.1 | 155.0 | 154.1 | 155.4 | 143.8 | 124.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 53 | Shadowcraft Spaulders (16708) | 137.9 |  |  | 14.0 | 151.9 | 148.6 | 154.3 | 154.1 | 128.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Stormshroud Shoulders (15058) | 123.9 |  |  | 10.1 | 134.0 | 118.7 | 135.7 | 137.8 | 120.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 75 | Pauldrons of Elements (16669) | 108.9 |  |  | 27.1 | 136.0 | 136.7 | 136.5 | 126.8 | 110.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Dreadmist Mantle (16701) | 91.0 |  |  | 27.1 | 118.1 | 118.9 | 118.5 | 115.0 | 106.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Wildheart Spaulders (16718) | 76.8 |  |  | 32.1 | 108.9 | 110.9 | 109.2 | 104.7 | 95.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Defias Enforcer's Shoulderpads (276741) | 94.4 |  |  |  | 94.4 | 92.1 | 94.9 | 89.4 | 78.3 | unvalued: set not in the sim |  |
| 137 | Magister's Mantle (16689) | 57.7 |  |  | 27.1 | 84.8 | 87.5 | 85.0 | 82.5 | 77.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Devout Mantle (16695) | 39.4 |  |  | 27.1 | 66.5 | 69.5 | 66.7 | 64.5 | 60.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Twilight Cultist Mantle (20406) | 12.0 |  |  |  | 12.0 | 12.1 | 12.1 | 10.5 | 8.3 | unvalued: set not in the sim |  |

## back (30 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 126.1 |  |  |  | 126.1 | 105.3 | 128.9 | 138.3 | 115.3 | top, guide | yes |
| 2 | Stalwart Cloak (272415) | 78.6 |  |  |  | 78.6 | 116.6 | 80.4 | 78.2 | 64.4 | top, current |  |
| 3 | Arcanoweave Cloak (272411) | 68.4 |  |  |  | 68.4 | 106.7 | 69.9 | 70.9 | 64.8 | top, current |  |
| 4 | Stoneskin Gargoyle Cape (13397) | 101.2 |  |  |  | 101.2 | 96.3 | 102.1 | 99.5 | 84.1 | top |  |
| 5 | Shadow Prowler's Cloak (22269) | 96.6 |  |  |  | 96.6 | 88.4 | 98.1 | 98.6 | 81.1 | top |  |
| 6 | Howler's Furs (272414) | 58.7 |  |  |  | 58.7 | 96.3 | 60.3 | 60.7 | 52.3 | top |  |
| 7 | Chromatic Cloak (18509) | 95.5 |  |  |  | 95.5 | 77.3 | 95.8 | 78.4 | 68.1 | top |  |
| 8 | Fel Cape (279269) | 92.3 |  |  |  | 92.3 | 89.0 | 92.8 | 87.7 | 76.7 | top, guide |  |
| 9 | Predator's Shroud (287044) | 91.3 |  |  |  | 91.3 | 86.1 | 92.4 | 91.2 | 76.9 | top |  |
| 10 | Redoubt Cloak (18495) | 86.4 |  |  |  | 86.4 | 74.4 | 86.7 | 91.4 | 80.8 | top, guide |  |
| 11 | The Emperor's New Cape (11930) | 88.3 |  |  |  | 88.3 | 83.7 | 89.3 | 87.7 | 73.3 | top |  |
| 12 | Regal Direhorn Drape (280045) | 88.6 |  |  |  | 88.6 | 86.5 | 88.9 | 86.2 | 79.0 | top, guide |  |
| 13 | Frostwolf Advisor's Cloak (19085) | 85.2 |  |  |  | 85.2 | 83.2 | 85.4 | 82.7 | 75.4 | top |  |
| 14 | Cloak of the Tidemistress (276737) | 64.7 |  |  |  | 64.7 | 83.4 | 65.8 | 63.1 | 52.4 | top, guide |  |
| 15 | Deathguard's Cloak (20068) | 80.2 |  |  |  | 80.2 | 76.6 | 80.9 | 79.2 | 68.9 | top |  |
| 16 | Master's Cloak of the Defender (10249, suffix 990424) | 77.7 |  |  |  | 77.7 | 70.1 | 77.9 | 79.9 | 71.8 | top |  |
| 16 | Master's Cloak of the Monkey (10249, suffix 611) | 76.2 |  |  |  | 76.2 | 70.9 | 77.3 | 76.8 | 63.6 | top |  |
| 17 | Adventurer's Cape of the Defender (10258, suffix 990424) | 77.7 |  |  |  | 77.7 | 70.1 | 77.9 | 79.9 | 71.8 | top |  |
| 18 | Masterwork Cape of the Defender (10267, suffix 990424) | 77.7 |  |  |  | 77.7 | 70.1 | 77.9 | 79.9 | 71.8 | top |  |
| 19 | Supreme Cape of the Defender (15437, suffix 990424) | 77.7 |  |  |  | 77.7 | 70.1 | 77.9 | 79.9 | 71.8 | top |  |
| 20 | Nightfall Drape (12465) | 78.4 |  |  |  | 78.4 | 76.8 | 78.7 | 76.0 | 67.9 | top |  |
| 21 | Hide of the Wild (18510) | 77.7 |  |  |  | 77.7 | 77.6 | 77.9 | 75.5 | 69.4 | top |  |
| 22 | Cape of the Black Baron (13340) | 75.0 |  |  |  | 75.0 | 67.3 | 76.3 | 77.6 | 64.6 | top |  |
| 23 | Bloodmoon Cloak (12967) | 75.2 |  |  |  | 75.2 | 69.6 | 75.6 | 75.7 | 65.7 | top, guide |  |
| 26 | Mercurial Cloak of the Defender (10159, suffix 990244) | 71.4 |  |  |  | 71.4 | 63.9 | 71.6 | 73.7 | 66.2 | top |  |
| 28 | High Councillor's Cloak of the Defender (10138, suffix 990244) | 71.4 |  |  |  | 71.4 | 63.9 | 71.6 | 73.7 | 66.2 | top |  |
| 29 | Eternal Cloak of the Defender (14331, suffix 990244) | 71.4 |  |  |  | 71.4 | 63.9 | 71.6 | 73.7 | 66.2 | top |  |
| 34 | Phantasmal Cloak (18689) | 72.7 |  |  |  | 72.7 | 71.6 | 72.9 | 68.7 | 59.9 | top |  |
| 35 | Pale Moon Cloak (18734) | 61.4 |  |  |  | 61.4 | 71.9 | 62.0 | 60.1 | 52.5 | top |  |
| 56 | Horseman's Unyielding Shroud (284100) | 63.1 |  |  |  | 63.1 | 62.0 | 63.4 | 60.8 | 53.7 | unvalued: set not in the sim |  |

## chest (43 of 3229 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Chestguards (226992) | 359.6 |  |  | 20.1 | 379.7 | 337.5 | 381.0 | 353.4 | 307.8 | top, guide | yes |
| 2 | Breastplate of the Chromatic Flight (12895) | 357.2 |  |  |  | 357.2 | 325.6 | 359.2 | 335.1 | 281.4 | top, current |  |
| 3 | Soulforge Breastplate (226973) | 303.6 |  |  | 20.1 | 323.7 | 320.9 | 324.6 | 301.8 | 264.9 | top |  |
| 4 | Enriched Thorium Breastplate (250595) | 293.2 |  |  |  | 293.2 | 276.3 | 294.2 | 283.4 | 243.4 | top, guide |  |
| 5 | Ornate Adamantium Breastplate (15413) | 289.0 |  |  |  | 289.0 | 271.8 | 290.0 | 277.0 | 233.1 | top, guide |  |
| 6 | Onyxia Scale Breastplate (15141) | 283.6 |  |  |  | 283.6 | 263.6 | 285.5 | 260.3 | 218.4 | top |  |
| 7 | Breastplate of Valor (16730) | 267.9 |  |  | 15.6 | 283.5 | 277.1 | 285.2 | 266.3 | 223.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Deathbone Chestplate (14624) | 256.8 |  |  | 24.8 | 281.6 | 255.5 | 282.4 | 281.9 | 244.4 | top, guide |  |
| 9 | Kromcrush's Chestplate (18503) | 273.8 |  |  |  | 273.8 | 256.4 | 274.5 | 262.9 | 222.6 | top |  |
| 10 | Enchanted Thorium Breastplate (12618) | 272.2 |  |  |  | 272.2 | 256.1 | 273.1 | 262.1 | 222.4 | top, guide |  |
| 11 | Soulforge Embrace (226984) | 250.7 |  |  | 20.1 | 270.8 | 271.6 | 271.9 | 250.6 | 213.8 | top |  |
| 12 | Warrior's Embrace (10845) | 260.6 |  |  |  | 260.6 | 226.1 | 263.6 | 269.6 | 226.6 | top |  |
| 13 | Lightforge Breastplate (16726) | 236.2 |  |  | 27.1 | 263.3 | 263.4 | 264.2 | 243.1 | 208.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Hyperion Armor of the Defender (10384, suffix 990600) | 260.7 |  |  |  | 260.7 | 246.0 | 261.6 | 251.2 | 214.6 | top |  |
| 14 | Hyperion Armor of the Monkey (10384, suffix 638) | 257.1 |  |  |  | 257.1 | 247.3 | 259.5 | 244.0 | 197.8 | top |  |
| 15 | Exalted Harness of the Defender (14975, suffix 990600) | 260.7 |  |  |  | 260.7 | 246.0 | 261.6 | 251.2 | 214.6 | top |  |
| 15 | Exalted Harness of the Monkey (14975, suffix 638) | 257.1 |  |  |  | 257.1 | 247.3 | 259.5 | 244.0 | 197.8 | top |  |
| 16 | General's Ceremonial Plate (12970) | 256.5 |  |  |  | 256.5 | 255.6 | 257.8 | 233.4 | 190.1 | top |  |
| 17 | Savage Gladiator Chain (11726) | 253.9 |  |  |  | 253.9 | 241.8 | 255.8 | 243.1 | 207.3 | top, unvalued: set not in the sim |  |
| 18 | Energized Chestplate (18312) | 253.4 |  |  |  | 253.4 | 252.7 | 254.2 | 235.0 | 201.8 | top, guide |  |
| 19 | Furbolg Rib Protector (280084) | 206.1 |  |  |  | 206.1 | 253.7 | 210.5 | 206.8 | 167.5 | top |  |
| 20 | Scales of the Devourer (282027) | 251.5 |  |  |  | 251.5 | 241.6 | 253.2 | 243.2 | 209.8 | top |  |
| 21 | Commander's Armor of the Defender (10378, suffix 990598) | 250.9 |  |  |  | 250.9 | 236.3 | 251.7 | 241.9 | 206.6 | top |  |
| 22 | Burnished Pridescales (280073) | 213.3 |  |  |  | 213.3 | 250.6 | 215.4 | 198.8 | 164.1 | top |  |
| 23 | Silithid Queen's Husk (286590) | 247.9 |  |  |  | 247.9 | 244.2 | 249.1 | 227.4 | 190.6 | top |  |
| 24 | Plate of the Shaman King (13168) | 247.8 |  |  |  | 247.8 | 247.4 | 248.6 | 229.5 | 197.9 | top |  |
| 25 | Heroic Armor of the Defender (14931, suffix 990599) | 244.7 |  |  |  | 244.7 | 231.7 | 245.5 | 234.8 | 200.2 | top |  |
| 32 | Dawn Armor (252483) | 218.3 |  |  |  | 218.3 | 236.4 | 223.0 | 224.8 | 184.2 | current |  |
| 35 | Beaststalker's Tunic (16674) | 216.0 |  |  | 14.0 | 230.0 | 221.1 | 232.3 | 224.0 | 187.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Blessed Plate Chest (250594) | 210.6 |  |  | 21.3 | 231.9 | 229.4 | 232.3 | 215.3 | 188.6 | set partner |  |
| 41 | Imperial Plate Chest (12422) | 195.0 |  |  | 26.1 | 221.0 | 219.6 | 221.7 | 204.2 | 175.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 44 | Vest of Elements (16666) | 190.3 |  |  | 27.1 | 217.3 | 216.9 | 217.9 | 205.2 | 183.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Shadowcraft Tunic (16721) | 181.4 |  |  | 14.0 | 195.5 | 213.2 | 199.1 | 199.3 | 164.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Bloodmail Hauberk (14611) | 165.1 |  |  | 20.0 | 185.2 | 175.1 | 186.9 | 187.9 | 159.3 | set partner |  |
| 87 | Defias Enforcer's Chest (287020) | 166.6 |  |  |  | 166.6 | 154.8 | 168.7 | 166.8 | 139.7 | unvalued: set not in the sim |  |
| 126 | Stormshroud Armor (15056) | 126.4 |  |  | 10.1 | 136.6 | 119.4 | 138.2 | 138.7 | 122.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 135 | The Postmaster's Tunic (13388) | 114.1 |  |  | 18.4 | 132.5 | 133.5 | 132.9 | 128.8 | 119.1 | set partner |  |
| 149 | Wildheart Vest (16706) | 90.5 |  |  | 32.1 | 122.6 | 125.1 | 123.1 | 116.9 | 104.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Dragonscale Breastplate (8367) | 118.9 |  |  |  | 118.9 | 102.0 | 119.0 | 96.1 | 77.4 | unvalued: unmodelled use |  |
| 168 | Magister's Robes (16688) | 84.7 |  |  | 27.1 | 111.8 | 115.0 | 112.1 | 108.5 | 101.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Dreadmist Robe (16700) | 85.9 |  |  | 27.1 | 112.9 | 114.0 | 113.5 | 107.6 | 95.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Devout Robe (16690) | 81.8 |  |  | 27.1 | 108.9 | 111.7 | 109.3 | 105.3 | 96.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 268 | Twilight Cultist Robe (20407) | 16.0 |  |  |  | 16.0 | 16.0 | 16.0 | 14.0 | 11.0 | unvalued: set not in the sim |  |

## wrist (38 of 1940 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Wristguards (226985) | 142.9 |  |  | 20.1 | 162.9 | 158.2 | 163.5 | 156.9 | 137.3 | top, current |  |
| 2 | Berserker Bracers (19578) | 156.0 |  |  |  | 156.0 | 150.8 | 157.0 | 148.2 | 125.1 | top |  |
| 3 | Soulforge Bracers (226970) | 132.2 |  |  | 20.1 | 152.2 | 152.1 | 152.6 | 143.3 | 127.2 | top, current | yes |
| 4 | Vigorsteel Vambraces (13951) | 140.5 |  |  |  | 140.5 | 148.1 | 142.1 | 134.5 | 110.1 | top, guide |  |
| 5 | Bracers of Valor (16735) | 126.8 |  |  | 15.6 | 142.4 | 136.8 | 143.1 | 137.1 | 118.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Lightforge Bracers (16722) | 114.9 |  |  | 27.1 | 142.0 | 140.0 | 142.8 | 135.4 | 117.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Gargantuan Wristguards (280010) | 111.9 |  |  |  | 111.9 | 142.0 | 113.5 | 106.6 | 88.2 | top, guide |  |
| 8 | Emberplate Armguards of the Monkey (11767, suffix 611) | 140.9 |  |  |  | 140.9 | 123.1 | 142.0 | 124.7 | 101.2 | top |  |
| 9 | Spike Crested Bracers (280061) | 107.2 |  |  |  | 107.2 | 141.1 | 108.9 | 102.6 | 84.9 | top, guide |  |
| 10 | Warder's Wristguards (250583) | 138.0 |  |  |  | 138.0 | 123.9 | 138.3 | 139.4 | 122.3 | top, guide |  |
| 11 | Battleborn Armbraces (12936) | 101.9 |  |  |  | 101.9 | 138.1 | 103.7 | 96.5 | 79.8 | top |  |
| 12 | Scarlet Forgemaster's Bindings (284091) | 135.5 |  |  |  | 135.5 | 129.9 | 136.9 | 129.6 | 105.4 | top |  |
| 13 | Berserker Bracers (19580) | 133.5 |  |  |  | 133.5 | 128.9 | 134.3 | 126.9 | 107.3 | top |  |
| 14 | Forest Stalker's Bracers (19587) | 127.7 |  |  |  | 127.7 | 117.6 | 129.4 | 129.2 | 108.4 | top |  |
| 15 | Beaststalker's Bindings (16681) | 111.2 |  |  | 14.0 | 125.2 | 117.6 | 126.7 | 124.4 | 104.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Sentinel's Wristguards (250582) | 124.9 |  |  |  | 124.9 | 111.2 | 125.2 | 126.4 | 109.9 | top |  |
| 17 | Soulforge Bindings (226977) | 105.0 |  |  | 20.1 | 125.1 | 125.8 | 125.5 | 116.5 | 101.4 | top |  |
| 18 | Black Steel Bindings (22205) | 124.4 |  |  |  | 124.4 | 120.2 | 125.3 | 118.2 | 98.7 | top, guide |  |
| 19 | Fel Hardened Bracers (18754) | 125.0 |  |  |  | 125.0 | 119.1 | 125.3 | 119.5 | 102.4 | top |  |
| 20 | Slashclaw Bracers (13211) | 90.0 |  |  |  | 90.0 | 124.9 | 92.3 | 91.0 | 73.5 | top |  |
| 21 | Vambraces of the Sadist (13400) | 123.2 |  |  |  | 123.2 | 120.1 | 123.6 | 113.3 | 97.0 | top |  |
| 22 | Hyperion Vambraces of the Defender (10391, suffix 990424) | 121.3 |  |  |  | 121.3 | 113.8 | 121.7 | 118.0 | 101.7 | top |  |
| 23 | Time-Forgotten Bindings (287041) | 82.7 |  |  |  | 82.7 | 120.7 | 84.5 | 81.4 | 66.7 | top |  |
| 24 | Pyremail Wristguards of the Monkey (11765, suffix 611) | 117.4 |  |  |  | 117.4 | 99.5 | 118.4 | 104.2 | 85.1 | top |  |
| 25 | Justicar's Wristguards (250585) | 116.8 |  |  |  | 116.8 | 115.0 | 117.1 | 109.7 | 96.4 | top |  |
| 28 | Blessed Plate Bracers (250590) | 94.4 |  |  | 21.3 | 115.7 | 114.6 | 115.9 | 108.7 | 96.7 | top, guide |  |
| 29 | Blackmaw Bindings (287030) | 113.7 |  |  |  | 113.7 | 106.0 | 114.9 | 113.0 | 95.8 | top |  |
| 30 | Forest Stalker's Bracers (19589) | 112.2 |  |  |  | 112.2 | 103.2 | 113.8 | 113.7 | 95.2 | top |  |
| 33 | Iron-Wrought Cuffs (287023) | 110.3 |  |  |  | 110.3 | 97.1 | 110.6 | 111.9 | 96.0 | guide |  |
| 34 | Blackmist Armguards (12966) | 73.1 |  |  |  | 73.1 | 110.8 | 74.9 | 73.8 | 62.1 | guide |  |
| 35 | Bindings of Elements (16671) | 71.2 |  |  | 27.1 | 98.2 | 110.4 | 99.0 | 94.8 | 85.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Imperial Plate Bracers (12425) | 83.5 |  |  | 26.1 | 109.6 | 108.8 | 109.8 | 102.8 | 90.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Shadowcraft Bracers (16710) | 92.1 |  |  | 14.0 | 106.1 | 98.6 | 107.6 | 107.4 | 90.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Gordok Bracers of Power (18533) | 103.8 |  |  |  | 103.8 | 102.8 | 104.0 | 95.3 | 81.3 | guide |  |
| 83 | Dreadmist Bracers (16703) | 54.2 |  |  | 27.1 | 81.3 | 82.2 | 81.6 | 79.4 | 73.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Bracers (16697) | 41.7 |  |  | 27.1 | 68.7 | 69.4 | 68.9 | 67.1 | 62.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Wildheart Bracers (16714) | 31.6 |  |  | 32.1 | 63.7 | 65.7 | 63.7 | 61.7 | 59.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Magister's Bindings (16683) | 29.3 |  |  | 27.1 | 56.4 | 57.3 | 56.6 | 54.1 | 50.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (40 of 2298 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Handguards (226990) | 212.4 |  |  | 20.1 | 232.4 | 213.7 | 233.7 | 233.9 | 203.3 | top, guide |  |
| 2 | Raider Gauntlets (272095) | 218.8 |  |  |  | 218.8 | 211.6 | 220.1 | 207.6 | 175.3 | top, current |  |
| 3 | Heavy Thorium Gauntlets (279264) | 219.2 |  |  |  | 219.2 | 198.3 | 219.6 | 218.4 | 190.3 | top, guide | yes |
| 4 | Stronghold Gauntlets (12639) | 211.5 |  |  |  | 211.5 | 194.9 | 213.2 | 206.4 | 171.2 | top, guide |  |
| 5 | Warder's Gloves (250553) | 205.6 |  |  |  | 205.6 | 186.0 | 206.1 | 206.3 | 180.7 | top, guide |  |
| 6 | Soulforge Gauntlets (226975) | 184.6 |  |  | 20.1 | 204.6 | 202.2 | 205.2 | 191.3 | 169.2 | top, current |  |
| 7 | Deathbone Gauntlets (14622) | 170.5 |  |  | 24.8 | 195.3 | 180.6 | 195.9 | 194.5 | 169.7 | top, guide |  |
| 8 | Voone's Vice Grips (13963) | 141.1 |  |  |  | 141.1 | 193.9 | 144.4 | 142.1 | 115.5 | top |  |
| 9 | Mourning Handguards (279257) | 188.8 |  |  |  | 188.8 | 180.3 | 191.2 | 185.7 | 152.6 | top |  |
| 10 | Raider Gloves (272099) | 186.8 |  |  |  | 186.8 | 172.5 | 189.3 | 188.7 | 157.5 | top |  |
| 11 | Raider Gauntlets (272096) | 186.4 |  |  |  | 186.4 | 180.0 | 187.5 | 177.0 | 149.4 | top |  |
| 12 | Sentinel's Gloves (250552) | 184.4 |  |  |  | 184.4 | 165.6 | 184.9 | 185.2 | 160.5 | top, guide |  |
| 13 | Boneclenched Gauntlets (14525) | 182.1 |  |  |  | 182.1 | 169.4 | 182.6 | 177.4 | 152.9 | top |  |
| 14 | Octofinger Gauntlets (280086) | 163.5 |  |  |  | 163.5 | 181.6 | 166.5 | 165.4 | 136.5 | top |  |
| 15 | Stonegrip Gauntlets (13072) | 180.3 |  |  |  | 180.3 | 163.2 | 180.8 | 179.4 | 154.6 | top, guide |  |
| 16 | Force Imbued Gauntlets (18383) | 172.0 | 7.8 |  |  | 179.7 | 168.0 | 180.4 | 173.8 | 146.9 | top, guide |  |
| 17 | Storm Gauntlets (12632) | 131.2 | 12.4 |  |  | 143.6 | 180.1 | 145.3 | 140.8 | 124.8 | top |  |
| 18 | Justicar's Gloves (250555) | 178.1 |  |  |  | 178.1 | 175.3 | 178.5 | 167.1 | 147.0 | top |  |
| 19 | Gauntlets of Valor (16737) | 162.2 |  |  | 15.6 | 177.9 | 168.8 | 178.4 | 171.6 | 148.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Reiver Claws (13162) | 176.0 |  |  |  | 176.0 | 172.4 | 176.6 | 162.2 | 138.1 | top |  |
| 21 | Backusarian Gauntlets (12637) | 171.1 |  |  |  | 171.1 | 160.3 | 171.6 | 166.9 | 143.0 | top |  |
| 22 | Raider Handguards (272101) | 169.6 |  |  |  | 169.6 | 171.0 | 170.2 | 158.9 | 138.1 | top |  |
| 23 | Hyperion Gauntlets of the Defender (10386, suffix 990520) | 165.8 |  |  |  | 165.8 | 156.4 | 166.3 | 160.0 | 137.0 | top |  |
| 23 | Hyperion Gauntlets of the Monkey (10386, suffix 621) | 168.6 |  |  |  | 168.6 | 161.5 | 170.4 | 161.3 | 131.0 | top |  |
| 24 | Heartflame Gauntlets (280028) | 168.7 |  |  |  | 168.7 | 167.2 | 169.2 | 155.9 | 136.6 | top |  |
| 26 | Gauntlets of Deftness (22410) | 165.2 |  |  |  | 165.2 | 156.2 | 167.3 | 161.9 | 131.6 | top |  |
| 31 | Blessed Plate Gauntlet (250588) | 137.9 |  |  | 21.3 | 159.2 | 157.7 | 159.7 | 149.3 | 130.8 | set partner |  |
| 32 | Soulforge Fists (226982) | 137.5 |  |  | 20.1 | 157.6 | 158.4 | 158.1 | 146.3 | 126.5 | set partner |  |
| 37 | Lightforge Gauntlets (16724) | 127.0 |  |  | 27.1 | 154.1 | 154.0 | 154.5 | 142.9 | 124.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Imperial Plate Gauntlets (250589) | 123.5 |  |  | 26.1 | 149.6 | 148.6 | 150.0 | 139.4 | 121.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 45 | Gauntlets of Elements (16672) | 85.6 |  |  | 27.1 | 112.7 | 148.4 | 114.3 | 110.1 | 96.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Bloodmail Gauntlets (14615) | 125.3 |  |  | 20.0 | 145.4 | 143.6 | 145.8 | 136.6 | 121.7 | set partner |  |
| 53 | Beaststalker's Gloves (16676) | 129.0 |  |  | 14.0 | 143.0 | 137.6 | 144.6 | 140.0 | 117.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Shadowcraft Gloves (16712) | 116.7 |  |  | 14.0 | 130.7 | 123.0 | 132.1 | 130.4 | 111.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Savage Gladiator Grips (11730) | 128.2 |  |  |  | 128.2 | 125.1 | 129.4 | 123.6 | 103.1 | unvalued: set not in the sim |  |
| 81 | Dreadmist Wraps (16705) | 62.1 |  |  | 27.1 | 89.1 | 128.6 | 90.9 | 90.6 | 80.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Stormshroud Gloves (21278) | 65.0 |  |  | 10.1 | 75.1 | 111.1 | 76.7 | 74.4 | 64.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 150 | Magister's Gloves (16684) | 57.8 |  |  | 27.1 | 84.9 | 86.2 | 85.1 | 82.7 | 77.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Devout Gloves (16692) | 51.5 |  |  | 27.1 | 78.5 | 79.4 | 78.8 | 76.4 | 70.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Wildheart Gloves (16717) | 34.5 |  |  | 32.1 | 66.6 | 67.8 | 66.7 | 63.8 | 59.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (38 of 2137 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Belt (226971) | 161.4 |  |  | 20.1 | 181.4 | 220.2 | 183.3 | 174.1 | 151.2 | top, guide | yes |
| 2 | Redeemer's Waistcord (272405) | 210.7 |  |  |  | 210.7 | 206.4 | 211.6 | 196.5 | 168.5 | top, current |  |
| 3 | Soulforge Waistguard (226986) | 184.9 |  |  | 20.1 | 205.0 | 200.5 | 205.7 | 196.5 | 172.4 | top, guide |  |
| 4 | Warder's Waistguard (250573) | 199.3 |  |  |  | 199.3 | 181.1 | 199.8 | 200.1 | 176.8 | top, guide |  |
| 5 | Brigam Girdle (13142) | 161.2 |  |  |  | 161.2 | 198.4 | 163.2 | 153.6 | 128.5 | top, guide |  |
| 6 | Belt of Valor (16736) | 178.7 |  |  | 15.6 | 194.3 | 180.1 | 195.2 | 192.2 | 166.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Vindicator's Belt (272404) | 194.0 |  |  |  | 194.0 | 190.7 | 194.2 | 182.1 | 161.4 | top, guide |  |
| 8 | Handcrafted Mastersmith Girdle (13502) | 188.2 |  |  |  | 188.2 | 182.6 | 189.5 | 176.5 | 145.0 | top |  |
| 9 | Lightforge Belt (16723) | 139.3 |  |  | 27.1 | 166.4 | 186.7 | 167.5 | 158.3 | 139.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Deathbone Girdle (14620) | 161.0 |  |  | 24.8 | 185.8 | 172.6 | 186.4 | 184.8 | 161.6 | top, guide |  |
| 11 | Rainbow Girdle (13384) | 180.8 |  |  |  | 180.8 | 174.9 | 181.8 | 172.5 | 148.2 | top |  |
| 12 | Blackmaw Chain Belt (280067) | 170.4 |  |  |  | 170.4 | 149.5 | 173.5 | 178.3 | 147.6 | top |  |
| 13 | Defiler's Plate Girdle (20204) | 162.4 |  |  | 12.6 | 175.0 | 171.3 | 175.4 | 162.3 | 141.5 | top |  |
| 14 | Sentinel's Waistguard (250572) | 171.5 |  |  |  | 171.5 | 154.1 | 171.9 | 172.3 | 150.2 | top, guide |  |
| 15 | Soulforge Cord (226978) | 151.3 |  |  | 20.1 | 171.4 | 171.4 | 172.0 | 159.4 | 138.3 | top |  |
| 16 | Justicar's Waistguard (250575) | 169.0 |  |  |  | 169.0 | 166.3 | 169.4 | 158.8 | 139.6 | top, guide |  |
| 17 | Officer's Waistguard (250571) | 163.2 |  |  |  | 163.2 | 157.2 | 164.5 | 155.8 | 130.3 | top, guide |  |
| 18 | Hyperion Girdle of the Defender (10387, suffix 990520) | 157.0 |  |  |  | 157.0 | 147.7 | 157.6 | 152.4 | 131.1 | top |  |
| 18 | Hyperion Girdle of the Monkey (10387, suffix 621) | 159.9 |  |  |  | 159.9 | 152.7 | 161.6 | 153.7 | 125.1 | top |  |
| 19 | Stonewall Girdle (11703) | 160.7 |  |  |  | 160.7 | 153.6 | 161.2 | 151.7 | 126.7 | top |  |
| 20 | Marksman's Girdle (22232) | 129.8 |  |  |  | 129.8 | 158.6 | 133.1 | 135.5 | 106.8 | top |  |
| 21 | Bloodmail Belt (14614) | 137.2 |  |  | 20.0 | 157.2 | 151.9 | 158.5 | 153.7 | 132.6 | top |  |
| 22 | Exalted Girdle of the Defender (14977, suffix 990520) | 155.8 |  |  |  | 155.8 | 146.4 | 156.3 | 151.3 | 130.2 | top |  |
| 26 | Blessed Plate Belt (250592) | 127.8 |  |  | 21.3 | 149.2 | 147.4 | 149.3 | 140.0 | 125.0 | set partner |  |
| 33 | Clutchlord's Support (275626) | 145.3 |  |  |  | 145.3 | 144.1 | 145.9 | 134.5 | 112.3 | guide |  |
| 36 | Goregasher Support (275623) | 142.2 |  |  |  | 142.2 | 140.8 | 142.6 | 131.6 | 111.1 | guide |  |
| 46 | Defiler's Chain Girdle (20150) | 123.5 |  |  | 12.6 | 136.1 | 132.5 | 136.7 | 128.0 | 113.5 | set partner |  |
| 48 | Belt of the Archmage (18405) | 135.8 |  |  |  | 135.8 | 133.5 | 136.3 | 131.4 | 121.7 | current |  |
| 52 | Imperial Plate Belt (12424) | 109.2 |  |  | 26.1 | 135.3 | 134.3 | 135.6 | 126.6 | 111.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 61 | Shadowcraft Belt (16713) | 114.2 |  |  | 14.0 | 128.2 | 120.5 | 129.6 | 128.2 | 110.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Beaststalker's Belt (16680) | 107.1 |  |  | 14.0 | 121.1 | 117.2 | 122.2 | 117.9 | 100.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Defiler's Mail Girdle (20195) | 107.8 |  |  | 12.6 | 120.4 | 120.4 | 120.9 | 112.3 | 98.1 | set partner |  |
| 89 | Defiler's Leather Girdle (20190) | 103.2 |  |  | 12.6 | 115.8 | 112.3 | 116.2 | 109.4 | 98.1 | set partner |  |
| 111 | Cord of Elements (16673) | 74.4 |  |  | 27.1 | 101.4 | 102.6 | 101.7 | 94.9 | 84.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Dreadmist Belt (16702) | 70.0 |  |  | 27.1 | 97.0 | 97.5 | 97.3 | 94.4 | 87.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Wildheart Belt (16716) | 60.6 |  |  | 32.1 | 92.7 | 94.9 | 93.1 | 89.5 | 82.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Magister's Belt (16685) | 52.1 |  |  | 27.1 | 79.2 | 81.2 | 79.4 | 76.9 | 72.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Devout Belt (16696) | 35.6 |  |  | 27.1 | 62.7 | 65.5 | 62.8 | 61.1 | 57.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (38 of 2597 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Legguards (226988) | 329.8 |  |  | 20.1 | 349.8 | 329.0 | 350.8 | 329.7 | 292.2 | top, current |  |
| 2 | Outrider's Plate Legguards (22651) | 297.4 |  |  |  | 297.4 | 331.0 | 299.8 | 279.6 | 237.7 | top | yes |
| 3 | Azerothium Legplates (279265) | 316.5 |  |  |  | 316.5 | 305.6 | 318.8 | 301.1 | 251.3 | top, guide |  |
| 4 | Outrider's Chain Leggings (22673) | 294.2 |  |  |  | 294.2 | 312.7 | 299.3 | 294.2 | 241.9 | top |  |
| 5 | Legplates of Valor (16732) | 284.4 |  |  | 15.6 | 300.0 | 285.2 | 301.4 | 272.1 | 236.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Titanic Leggings (22385) | 216.4 |  |  |  | 216.4 | 289.6 | 219.5 | 206.2 | 174.3 | top |  |
| 7 | Enriched Thorium Leggings (250596) | 281.3 |  |  |  | 281.3 | 264.4 | 282.3 | 273.4 | 235.7 | top, guide |  |
| 8 | Legplates of Vigilance (22328) | 263.1 |  |  |  | 263.1 | 276.6 | 265.4 | 266.2 | 225.8 | top, guide |  |
| 9 | Magically Fortified Legguards (284261) | 273.7 |  |  |  | 273.7 | 261.3 | 274.6 | 262.8 | 226.4 | top, guide |  |
| 10 | Outrider's Leather Pants (22740) | 267.3 |  |  |  | 267.3 | 250.0 | 270.5 | 264.1 | 220.6 | top |  |
| 11 | Warmaster Legguards (12935) | 255.5 |  |  |  | 255.5 | 224.6 | 259.0 | 262.6 | 220.3 | top, guide |  |
| 12 | Deathbone Legguards (14623) | 235.4 |  |  | 24.8 | 260.3 | 241.0 | 261.1 | 258.0 | 223.5 | top, guide |  |
| 13 | Legguards of the Chromatic Defier (12903) | 255.7 |  |  |  | 255.7 | 234.6 | 258.7 | 247.5 | 203.6 | top |  |
| 14 | Legplates of the Eternal Guardian (11927) | 256.3 |  |  |  | 256.3 | 215.4 | 256.4 | 247.8 | 206.1 | top, guide |  |
| 15 | Soulforge Legplates (226972) | 234.6 |  |  | 20.1 | 254.7 | 255.5 | 255.4 | 237.0 | 206.2 | top |  |
| 16 | Wraithplate Leggings (18690) | 252.5 |  |  |  | 252.5 | 235.9 | 254.6 | 243.6 | 196.8 | top, guide |  |
| 17 | Lightforge Legplates (16728) | 219.8 |  |  | 27.1 | 246.8 | 243.6 | 248.1 | 235.7 | 199.0 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Enchanted Thorium Leggings (12619) | 245.9 |  |  |  | 245.9 | 231.2 | 246.5 | 237.2 | 203.2 | top, guide |  |
| 19 | Direwing Legguards (13075) | 244.5 |  |  |  | 244.5 | 236.0 | 246.4 | 231.4 | 191.2 | top |  |
| 20 | Reinforced Muck Protectors (279902) | 244.5 |  |  |  | 244.5 | 229.8 | 245.2 | 236.0 | 201.9 | top |  |
| 21 | Legplates of Reinforced Crystal (280024) | 243.7 |  |  |  | 243.7 | 239.5 | 244.6 | 224.5 | 190.7 | top |  |
| 22 | Hyperion Legplates of the Defender (10389, suffix 990598) | 237.0 |  |  |  | 237.0 | 222.3 | 237.8 | 229.7 | 197.0 | top |  |
| 23 | Pristine Scorpid Leggings (252606) | 241.6 |  |  |  | 241.6 | 234.4 | 241.8 | 229.7 | 211.2 | top, current |  |
| 26 | Blessed Plate Leggings (250591) | 212.4 |  |  | 21.3 | 233.7 | 231.3 | 234.4 | 218.6 | 190.2 | top |  |
| 30 | Soulforge Leggings (226980) | 202.7 |  |  | 20.1 | 222.7 | 224.1 | 223.5 | 205.5 | 175.4 | set partner |  |
| 36 | Imperial Plate Leggings (12429) | 185.0 |  |  | 26.1 | 211.1 | 209.6 | 211.7 | 195.8 | 168.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 39 | Beaststalker's Pants (16678) | 189.1 |  |  | 14.0 | 203.2 | 191.9 | 205.7 | 200.8 | 166.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Savage Gladiator Leggings (11728) | 203.1 |  |  |  | 203.1 | 193.0 | 205.1 | 197.8 | 164.9 | unvalued: set not in the sim |  |
| 43 | Bloodmail Legguards (14612) | 180.6 |  |  | 20.0 | 200.7 | 196.1 | 202.1 | 193.8 | 166.3 | set partner |  |
| 60 | Shadowcraft Pants (16709) | 167.3 |  |  | 14.0 | 181.3 | 168.6 | 183.8 | 182.4 | 151.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Kilt of Elements (16668) | 132.8 |  |  | 27.1 | 159.8 | 159.8 | 160.3 | 149.9 | 133.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Defias Enforcer's Legguards (276746) | 142.6 |  |  |  | 142.6 | 151.3 | 145.6 | 130.5 | 104.3 | unvalued: set not in the sim |  |
| 99 | Wildheart Kilt (16719) | 115.7 |  |  | 32.1 | 147.8 | 148.2 | 148.1 | 142.3 | 130.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Leggings (16687) | 84.4 |  |  | 27.1 | 111.5 | 147.5 | 113.1 | 111.9 | 100.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Stormshroud Pants (15057) | 121.3 |  |  | 10.1 | 131.4 | 114.2 | 133.0 | 134.1 | 119.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 141 | Dreadmist Leggings (16699) | 99.5 |  |  | 27.1 | 126.6 | 127.1 | 127.0 | 123.1 | 113.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | The Postmaster's Trousers (13389) | 93.7 |  |  | 18.4 | 112.1 | 113.6 | 112.4 | 108.8 | 100.4 | set partner |  |
| 171 | Devout Skirt (16694) | 78.3 |  |  | 27.1 | 105.3 | 106.6 | 105.7 | 102.2 | 94.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (43 of 2169 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Depleted Thorium Sabatons (279263) | 252.1 |  |  |  | 252.1 | 248.5 | 252.8 | 236.2 | 206.2 | top, current | yes |
| 2 | Soulforge Sabatons (226991) | 216.4 |  |  | 20.1 | 236.4 | 231.8 | 237.4 | 224.9 | 194.3 | top, guide |  |
| 3 | Soulforge Warboots (226974) | 193.6 |  |  | 20.1 | 213.7 | 214.0 | 214.2 | 203.5 | 175.4 | top, current |  |
| 4 | Defiler's Plate Greaves (20208) | 194.1 |  |  | 12.6 | 206.7 | 199.8 | 208.2 | 196.5 | 165.0 | top |  |
| 5 | Boots of Valor (16734) | 189.3 |  |  | 15.6 | 204.9 | 198.1 | 206.0 | 195.2 | 165.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Ribsteel Footguards (13259) | 200.2 |  |  |  | 200.2 | 194.2 | 201.7 | 189.3 | 156.9 | top |  |
| 7 | Warder's Sabatons (250563) | 199.7 |  |  |  | 199.7 | 183.2 | 200.2 | 198.1 | 173.6 | top, guide |  |
| 8 | Master Cannoneer Boots (13381) | 195.3 |  |  |  | 195.3 | 185.6 | 195.8 | 178.1 | 147.3 | top, guide |  |
| 9 | Deathbone Sabatons (14621) | 169.7 |  |  | 24.8 | 194.6 | 180.5 | 195.1 | 193.0 | 168.0 | top, guide |  |
| 10 | Bloodmail Boots (14616) | 134.9 |  |  | 20.0 | 154.9 | 190.5 | 157.3 | 153.3 | 130.6 | top |  |
| 11 | Grimy Metal Boots (18521) | 185.6 |  |  |  | 185.6 | 172.5 | 187.2 | 180.5 | 151.3 | top |  |
| 12 | Lightforge Boots (16725) | 158.5 |  |  | 27.1 | 185.6 | 184.4 | 186.2 | 172.6 | 148.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Defiler's Lamellar Greaves (20181) | 182.3 |  |  |  | 182.3 | 177.0 | 183.7 | 172.5 | 142.9 | top |  |
| 14 | Sapphiron's Scale Boots (13070) | 181.9 |  |  |  | 181.9 | 176.4 | 183.2 | 171.7 | 143.0 | top, guide |  |
| 15 | Exalted Sabatons of the Defender (14978, suffix 990519) | 181.8 |  |  |  | 181.8 | 170.8 | 182.4 | 176.1 | 151.0 | top |  |
| 16 | Shalehusk Boots (11787) | 179.2 |  |  |  | 179.2 | 160.8 | 181.7 | 180.1 | 148.4 | top |  |
| 17 | Hyperion Greaves of the Defender (10385, suffix 990520) | 173.2 |  |  |  | 173.2 | 163.9 | 173.8 | 166.6 | 142.2 | top |  |
| 17 | Hyperion Greaves of the Monkey (10385, suffix 621) | 176.1 |  |  |  | 176.1 | 168.9 | 177.9 | 167.9 | 136.2 | top |  |
| 18 | Drudge Boots (21532) | 175.0 |  |  |  | 175.0 | 164.9 | 176.6 | 173.6 | 145.7 | top |  |
| 19 | Battlechaser's Greaves (12555) | 174.0 |  |  |  | 174.0 | 166.8 | 175.4 | 165.8 | 137.4 | top |  |
| 20 | Soulforge Treads (226983) | 153.7 |  |  | 20.1 | 173.7 | 175.3 | 174.4 | 162.2 | 137.2 | top |  |
| 21 | Sentinel's Sabatons (250562) | 173.5 |  |  |  | 173.5 | 157.9 | 173.9 | 172.0 | 148.6 | top |  |
| 22 | Defiler's Chain Greaves (20154) | 158.9 |  |  | 12.6 | 171.5 | 164.9 | 173.3 | 167.1 | 139.4 | top |  |
| 23 | Defiler's Mail Greaves (20199) | 158.9 |  |  | 12.6 | 171.5 | 164.9 | 173.3 | 167.1 | 139.4 | set partner |  |
| 24 | Justicar's Sabatons (250565) | 172.3 |  |  |  | 172.3 | 169.9 | 172.8 | 160.9 | 140.1 | top |  |
| 25 | Beaststalker's Boots (16675) | 155.8 |  |  | 14.0 | 169.9 | 159.9 | 172.0 | 168.0 | 139.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Commander's Boots of the Defender (10376, suffix 990520) | 170.7 |  |  |  | 170.7 | 161.4 | 171.3 | 164.4 | 140.5 | top |  |
| 27 | Death Knight Sabatons (18692) | 170.7 |  |  |  | 170.7 | 170.6 | 171.2 | 158.2 | 136.6 | top |  |
| 30 | Ash Covered Boots (18716) | 154.3 |  |  |  | 154.3 | 130.4 | 157.0 | 166.5 | 140.6 | top |  |
| 33 | Entrenching Boots (22270) | 162.9 |  |  |  | 162.9 | 158.2 | 163.3 | 154.6 | 133.6 | guide |  |
| 36 | Imperial Plate Boots (12426) | 134.6 |  |  | 26.1 | 160.7 | 159.7 | 161.1 | 149.2 | 129.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 41 | Savage Gladiator Greaves (11731) | 156.3 |  |  |  | 156.3 | 148.0 | 157.9 | 152.5 | 126.8 | unvalued: set not in the sim |  |
| 44 | Boots of Elements (16670) | 125.2 |  |  | 27.1 | 152.3 | 146.6 | 153.2 | 148.0 | 130.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Defiler's Leather Boots (20186) | 138.9 |  |  | 12.6 | 151.5 | 144.7 | 153.0 | 148.5 | 125.9 | set partner |  |
| 50 | Blessed Plate Boots (250587) | 128.0 |  |  | 21.3 | 149.3 | 147.9 | 149.6 | 139.3 | 122.7 | set partner |  |
| 51 | Shadowcraft Boots (16711) | 132.7 |  |  | 14.0 | 146.8 | 147.8 | 149.2 | 149.3 | 124.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Dreadmist Sandals (16704) | 92.4 |  |  | 27.1 | 119.5 | 119.0 | 119.9 | 116.3 | 106.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | The Postmaster's Treads (13391) | 84.2 |  |  | 18.4 | 102.5 | 103.6 | 102.9 | 99.6 | 91.1 | set partner |  |
| 136 | Wildheart Boots (16715) | 67.7 |  |  | 32.1 | 99.8 | 100.5 | 100.1 | 95.8 | 87.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Magister's Boots (16682) | 61.9 |  |  | 27.1 | 89.0 | 90.2 | 89.2 | 86.7 | 81.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Defias Enforcer's Prowlers (287021) | 85.6 |  |  |  | 85.6 | 84.3 | 86.0 | 81.4 | 70.7 | unvalued: set not in the sim |  |
| 166 | Devout Sandals (16691) | 52.8 |  |  | 27.1 | 79.9 | 80.8 | 80.1 | 77.5 | 71.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Stormcloth Boots (10039) | 64.4 |  |  |  | 64.4 | 63.2 | 64.7 | 62.2 | 55.6 | unvalued: set not in the sim |  |

## finger (35 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cutthroat's Signet (272408) | 86.9 |  |  |  | 86.9 | 118.3 | 89.6 | 93.6 | 76.5 | top, current | yes |
| 2 | Don Julio's Band (19325) | 80.5 |  |  |  | 80.5 | 115.7 | 82.2 | 81.7 | 72.0 | top, current | yes |
| 3 | Rune Band of Wizardry (22339) | 71.0 |  |  |  | 71.0 | 107.8 | 72.5 | 74.0 | 66.8 | top, guide |  |
| 4 | Don Mauricio's Band of Domination (22433) | 96.3 |  |  |  | 96.3 | 92.2 | 96.7 | 93.4 | 86.0 | top, guide |  |
| 5 | Myrmidon's Signet (2246) | 93.3 |  |  |  | 93.3 | 88.5 | 94.2 | 93.3 | 81.0 | top |  |
| 6 | Drakeclaw Band of Eluding (10795, suffix 1769) | 75.3 |  |  |  | 75.3 | 52.7 | 77.2 | 91.6 | 79.1 | top |  |
| 6 | Drakeclaw Band of the Monkey (10795, suffix 609) | 82.4 |  |  |  | 82.4 | 70.7 | 83.4 | 88.4 | 75.7 | top, guide |  |
| 7 | Ring of Awareness (272409) | 80.8 |  |  |  | 80.8 | 65.3 | 80.9 | 89.5 | 82.0 | top, guide |  |
| 8 | Venomvessel Ring (280015) | 45.3 |  |  |  | 45.3 | 87.2 | 47.2 | 48.7 | 40.5 | top, guide |  |
| 9 | Innervating Band (18701) | 83.5 |  |  |  | 83.5 | 75.8 | 85.0 | 86.5 | 71.5 | top |  |
| 10 | Band of the Steadfast Hero (22331) | 77.0 |  |  |  | 77.0 | 64.7 | 77.2 | 83.4 | 75.8 | top, guide |  |
| 11 | Ezra's Seal of Authenticity (276396) | 76.4 |  |  |  | 76.4 | 64.4 | 77.2 | 83.3 | 74.8 | top, guide |  |
| 12 | Legionnaire's Band (19510) | 81.5 |  |  |  | 81.5 | 75.2 | 82.5 | 83.3 | 71.8 | top |  |
| 13 | Tarnished Elven Ring (18500) | 47.2 |  |  |  | 47.2 | 80.9 | 49.5 | 53.7 | 42.9 | top |  |
| 14 | Channeler's Ring (272406) | 38.3 |  |  |  | 38.3 | 78.3 | 39.8 | 42.1 | 38.6 | top, current |  |
| 15 | Magma Forged Band (22255) | 75.5 |  |  |  | 75.5 | 69.0 | 76.6 | 77.7 | 65.8 | top |  |
| 16 | Band of Flesh (13373) | 76.5 |  |  |  | 76.5 | 74.0 | 77.0 | 74.7 | 64.3 | top, guide |  |
| 17 | Blackstone Ring (17713) | 38.9 |  |  |  | 38.9 | 76.7 | 40.4 | 42.3 | 36.5 | top, guide |  |
| 18 | Opal Ring of the Defender (11980, suffix 990423) | 72.7 |  |  |  | 72.7 | 65.0 | 73.0 | 75.8 | 68.9 | top |  |
| 18 | Opal Ring of the Monkey (11980, suffix 614) | 74.9 |  |  |  | 74.9 | 69.1 | 76.1 | 76.7 | 63.8 | top |  |
| 19 | The Postmaster's Seal (13392) | 57.9 |  |  | 18.4 | 76.3 | 75.2 | 76.4 | 75.5 | 72.1 | top |  |
| 20 | Prismatic Band of the Defender (12017, suffix 990423) | 72.7 |  |  |  | 72.7 | 65.0 | 73.0 | 75.8 | 68.9 | top |  |
| 20 | Prismatic Band of the Monkey (12017, suffix 612) | 71.8 |  |  |  | 71.8 | 66.0 | 73.0 | 73.7 | 61.2 | top |  |
| 21 | Peridot Circle of the Defender (11979, suffix 990424) | 69.6 |  |  |  | 69.6 | 62.0 | 69.8 | 72.8 | 66.3 | top |  |
| 22 | Vermilion Band of the Defender (11992, suffix 990424) | 69.6 |  |  |  | 69.6 | 62.0 | 69.8 | 72.8 | 66.3 | top |  |
| 23 | Granite Ring of the Defender (12005, suffix 990424) | 69.6 |  |  |  | 69.6 | 62.0 | 69.8 | 72.8 | 66.3 | top |  |
| 24 | Jungle Ring of the Defender (12016, suffix 990424) | 69.6 |  |  |  | 69.6 | 62.0 | 69.8 | 72.8 | 66.3 | top |  |
| 25 | Wrex's Pinky Ring (276734) | 68.7 |  |  |  | 68.7 | 63.0 | 69.8 | 70.7 | 58.6 | top |  |
| 26 | Sawyer Family Seal (276333) | 69.9 |  |  |  | 69.9 | 63.0 | 70.1 | 57.4 | 53.7 | top |  |
| 28 | Ouroboros Ring (260216) | 68.9 |  |  |  | 68.9 | 68.0 | 69.2 | 65.3 | 56.2 | top, guide |  |
| 30 | Blood of the Martyr (17045) | 67.9 |  |  |  | 67.9 | 67.9 | 68.2 | 66.8 | 62.0 | top, guide |  |
| 31 | Deep Rooted Ring (19109) | 67.9 |  |  |  | 67.9 | 67.9 | 68.2 | 66.8 | 62.0 | top |  |
| 50 | Naglering (11669) | 64.4 | -10.0 |  |  | 54.4 | 45.9 | 54.6 | 57.5 | 49.3 | guide |  |
| 83 | Signet of the Soulless Rider (284102) | 23.6 |  |  |  | 23.6 | 42.2 | 24.2 | 25.3 | 23.8 | unvalued: set not in the sim |  |
| 126 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 194.5 |  |  | 194.5 | 194.5 | 194.5 | 194.5 | 194.5 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 32.2 | 99.6 |  |  | 131.8 | 129.2 | 131.9 | 130.0 | 127.7 | top, current |  |
| 3 | Adaptive Combat Assistant (272437) | 57.1 | 65.7 |  |  | 122.8 | 90.9 | 122.9 | 112.8 | 108.8 | top, current | yes |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 99.3 |  |  | 99.3 | 99.3 | 99.3 | 99.3 | 99.3 | top |  |
| 5 | Everlook Pathcarver (274759) | 0.2 | 96.1 |  |  | 96.3 | 96.1 | 96.1 | 96.9 | 96.1 | top |  |
| 6 | Weakness Analyzer (272438) | 54.1 | 33.8 |  |  | 87.9 | 86.1 | 87.9 | 87.5 | 86.2 | top |  |
| 7 | Flamebreak Talisman (280071) | 31.6 | 51.0 |  |  | 82.6 | 61.1 | 82.4 | 64.0 | 61.3 | top |  |
| 8 | Frostwolf Insignia Rank 6 (17909) | 56.5 |  |  |  | 56.5 | 32.1 | 59.0 | 76.4 | 66.4 | top, unvalued: unmodelled use |  |
| 9 | Defender's Grip Stabilizer (272440) | 56.6 |  |  |  | 56.6 | 35.5 | 56.5 | 70.6 | 65.9 | top, guide |  |
| 10 | Golden Banana (270226) | 0.0 | 54.7 |  |  | 54.7 | 54.7 | 54.7 | 54.7 | 54.7 | top |  |
| 11 | Heart of Wyrmthalak (22321) | 24.1 | 28.9 |  |  | 53.0 | 36.6 | 52.9 | 38.8 | 36.7 | top, guide |  |
| 12 | Darkmoon Card: Heroism (19287) | 0.0 | 52.9 |  |  | 52.9 | 52.9 | 52.9 | 52.9 | 52.9 | top |  |
| 13 | Draconic Infused Emblem (22268) | 27.8 | 23.6 |  |  | 51.5 | 32.5 | 51.3 | 35.1 | 32.7 | top |  |
| 14 | Smolderweb's Eye (13213) | 10.2 |  |  |  | 10.2 | 48.7 | 11.6 | 14.3 | 10.8 | top, guide |  |
| 15 | Briarwood Reed (12930) | 45.1 |  |  |  | 45.1 | 43.5 | 45.1 | 44.8 | 43.6 | top, guide |  |
| 16 | The Lion Horn of Stormwind (14557) | 34.8 |  |  |  | 34.8 | 21.8 | 34.8 | 43.5 | 40.5 | top, guide |  |
| 17 | Serenity Field (272439) | 21.0 | 21.7 |  |  | 42.7 | 42.0 | 42.7 | 42.6 | 42.1 | top |  |
| 18 | Shen'dralar Relic (277559) | 41.0 |  |  |  | 41.0 | 31.7 | 41.1 | 32.8 | 27.6 | top, guide |  |
| 19 | Rune of the Guard Captain (19120) | 14.2 |  |  |  | 14.2 | 40.8 | 15.2 | 16.9 | 14.7 | top |  |
| 20 | Jewel of the Guard Captain (270225) | 40.1 |  |  |  | 40.1 | 38.0 | 40.2 | 39.1 | 37.3 | top |  |
| 21 | Relentless Raider's Seal (272060) | 38.5 |  |  |  | 38.5 | 33.0 | 38.7 | 33.4 | 28.4 | top |  |
| 22 | Smotts' Compass (4130) | 28.2 |  |  |  | 28.2 | 16.0 | 29.5 | 38.2 | 33.2 | guide |  |
| 23 | Mark of Tyranny (13966) | 28.2 |  |  |  | 28.2 | 16.0 | 29.5 | 38.2 | 33.2 | guide |  |
| 24 | Frostwolf Insignia Rank 3 (17906) | 28.2 |  |  |  | 28.2 | 16.0 | 29.5 | 38.2 | 33.2 | top, unvalued: unmodelled use |  |
| 25 | Frostwolf Insignia Rank 4 (17907) | 28.2 |  |  |  | 28.2 | 16.0 | 29.5 | 38.2 | 33.2 | top, unvalued: unmodelled use |  |
| 26 | Frostwolf Insignia Rank 5 (17908) | 28.2 |  |  |  | 28.2 | 16.0 | 29.5 | 38.2 | 33.2 | top, unvalued: unmodelled use |  |
| 27 | Arena Grand Master (19024) | 28.2 |  |  |  | 28.2 | 16.0 | 29.5 | 38.2 | 33.2 | top, guide: unmodelled use |  |
| 28 | Defiler's Talisman (20072) | 37.3 |  |  |  | 37.3 | 36.7 | 37.5 | 36.2 | 31.1 | top, unvalued: unmodelled use |  |
| 31 | Hyper-Radiant Flame Reflector (18638) | 33.4 |  |  |  | 33.4 | 10.7 | 33.2 | 13.8 | 10.9 | unvalued: unmodelled use |  |
| 34 | Defiler's Talisman (21115) | 31.1 |  |  |  | 31.1 | 30.6 | 31.3 | 30.2 | 26.0 | unvalued: unmodelled use |  |
| 35 | Force of Will (11810) | 17.4 | 7.8 |  |  | 25.2 | 18.7 | 25.2 | 29.5 | 28.0 | guide |  |
| 36 | Guardian Talisman (1490) | 28.0 |  |  |  | 28.0 | 27.5 | 28.2 | 27.1 | 23.4 | guide |  |
| 39 | Cannonball Runner (13382) | 5.1 |  |  |  | 5.1 | 24.3 | 5.8 | 7.0 | 5.4 | unvalued: unmodelled use |  |
| 42 | Darkmoon Card: Maelstrom (19289) | 0.0 | 21.6 |  |  | 21.6 | 21.6 | 21.6 | 21.6 | 21.6 | guide |  |
| 46 | Glimmering Mithril Insignia (10418) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | 17.0 | 13.3 | unvalued: unmodelled use |  |
| 58 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.0 | 0.0 | 0.5 | 0.0 | unvalued: unmodelled use |  |
| 61 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (36 of 648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 271.5 |  |  |  | 271.5 | 264.4 | 271.4 | 269.7 | 263.3 | top, current | yes |
| 2 | Blade of Necromancy (22332) | 216.3 |  | 53.9 |  | 270.2 | 262.8 | 270.2 | 268.7 | 263.4 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 129.2 | 97.8 |  | 227.0 | 227.0 | 227.0 | 227.0 | 227.0 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 181.1 |  | 31.8 |  | 212.8 | 207.1 | 213.0 | 211.0 | 203.8 | top, guide |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 150.9 |  | -2.0 |  | 148.9 | 144.2 | 149.1 | 147.4 | 141.3 | top |  |
| 6 | Hanzo Sword (8190) | 0.0 | 35.3 | 103.6 |  | 138.9 | 138.9 | 138.9 | 138.9 | 138.9 | top |  |
| 7 | Felstone Reaver of the Channeler (15239, suffix 990622) | 181.1 |  | -46.5 |  | 134.6 | 128.9 | 134.8 | 132.8 | 125.6 | top |  |
| 8 | Bone Slicing Hatchet (18737) | 63.7 |  | 58.7 |  | 122.4 | 115.8 | 123.6 | 125.2 | 113.3 | top |  |
| 9 | Holy War Sword of the Channeler (15221, suffix 990630) | 199.2 |  | -75.6 |  | 123.6 | 117.3 | 123.8 | 121.6 | 113.6 | top |  |
| 10 | Mind Carver (18396) | 216.3 |  | -104.8 |  | 111.5 | 104.0 | 111.5 | 110.0 | 104.6 | top |  |
| 11 | Demon's Claw of the Channeler (15240, suffix 990630) | 199.2 |  | -97.1 |  | 102.1 | 95.8 | 102.3 | 100.1 | 92.1 | top |  |
| 12 | Battlefell Sabre of the Channeler (15220, suffix 990622) | 181.1 |  | -83.3 |  | 97.8 | 92.0 | 97.9 | 96.0 | 88.8 | top |  |
| 13 | Widow Blade of the Channeler (15217, suffix 990614) | 169.1 |  | -73.0 |  | 96.1 | 90.7 | 96.2 | 94.3 | 87.4 | top |  |
| 14 | Masterwork Stormhammer (12794) | 0.0 | 27.1 | 62.8 |  | 89.9 | 89.9 | 89.9 | 89.9 | 89.9 | top |  |
| 15 | The Jaw Breaker (22322) | 35.2 |  | 53.6 |  | 88.8 | 86.1 | 88.9 | 87.0 | 84.7 | top |  |
| 16 | Grave Scepter (15863) | 138.9 |  | -50.2 |  | 88.6 | 85.2 | 88.6 | 87.7 | 84.5 | top, guide |  |
| 17 | Iceblade Hacker (13952) | 0.0 | 228.0 | -141.0 |  | 86.9 | 86.9 | 86.9 | 86.9 | 86.9 | top, guide |  |
| 18 | Greenhammer (279261) | 77.1 |  | -36.4 |  | 40.7 | 74.8 | 43.1 | 45.5 | 31.3 | top, guide |  |
| 19 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 169.1 |  | -94.6 |  | 74.4 | 69.1 | 74.6 | 72.7 | 65.8 | top |  |
| 20 | Soul Breaker (13408) | 0.0 | 32.3 | 40.2 |  | 72.5 | 72.5 | 72.5 | 72.5 | 72.5 | top |  |
| 21 | Well Balanced Axe (18347) | 68.7 |  | 0.9 |  | 69.6 | 63.8 | 70.7 | 71.5 | 59.5 | top |  |
| 22 | Mirah's Song (15806) | 45.3 |  | 23.4 |  | 68.7 | 63.9 | 69.4 | 70.8 | 64.1 | top |  |
| 24 | Silent Fang (13953) | 0.0 |  | 59.1 |  | 59.1 | 59.1 | 59.1 | 59.1 | 59.1 | unvalued: unmodelled chance on hit |  |
| 29 | Mastersmith's Hammer (18048) | 245.5 |  | -229.5 |  | 16.1 | 47.1 | 17.7 | 17.7 | 5.2 | guide |  |
| 33 | Ironwood Blade (279259) | 58.0 |  | -63.1 |  | -5.0 | 32.5 | -3.4 | -2.3 | -10.6 | guide |  |
| 36 | Fist of Stone (17733) | 34.2 |  | -8.7 |  | 25.5 | 24.9 | 25.7 | 24.5 | 19.9 | unvalued: unmodelled chance on hit |  |
| 49 | Elderwild Construction Hammer (281586) | 230.0 |  | -234.5 |  | -4.6 | -10.3 | -4.4 | -6.7 | -14.8 | guide |  |
| 50 | Fist of Stone (17943) | 7.7 |  | -13.2 |  | -5.5 | -5.4 | -5.4 | -6.4 | -7.8 | unvalued: unmodelled chance on hit |  |
| 53 | Arbiter's Blade (11784) | 212.6 |  | -253.2 |  | -40.5 | -19.3 | -39.4 | -39.7 | -49.7 | guide |  |
| 56 | Fist of the Damned (10804) | 8.7 |  | -32.8 |  | -24.1 | -27.4 | -24.1 | -22.0 | -22.7 | unvalued: unmodelled chance on hit |  |
| 73 | Jang'thraze the Protector (9380) | 0.0 |  | -64.2 |  | -64.2 | -64.2 | -64.2 | -64.2 | -64.2 | unvalued: unmodelled use, chance on hit |  |
| 74 | Jang'thraze the Protector (11086) | 0.0 |  | -64.2 |  | -64.2 | -64.2 | -64.2 | -64.2 | -64.2 | unvalued: unmodelled use, chance on hit |  |
| 97 | Blade of Senseless Slaughter (284101) | 44.9 |  | -153.5 |  | -108.5 | -111.3 | -108.2 | -108.2 | -113.2 | unvalued: set not in the sim |  |
| 112 | Mass of McGowan (13006) | 44.3 |  | -166.9 |  | -122.6 | -123.6 | -122.4 | -123.7 | -127.8 | guide |  |
| 115 | Serenity (12781) | 0.0 |  | -133.8 |  | -133.8 | -133.8 | -133.8 | -133.8 | -133.8 | unvalued: unmodelled chance on hit |  |
| 139 | Demonfork (12621) | 0.0 |  | -193.2 |  | -193.2 | -193.2 | -193.2 | -193.2 | -193.2 | unvalued: unmodelled chance on hit |  |

## offhand (42 of 2044 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 750.1 |  |  |  | 750.1 | 726.8 | 752.3 | 645.1 | 539.7 | top, top shield, current | yes |
| 2 | The Immovable Object (19321) | 716.8 |  |  |  | 716.8 | 686.7 | 718.7 | 600.2 | 505.7 | top, top shield, guide |  |
| 3 | Barrier Shield (18499) | 677.9 |  |  |  | 677.9 | 633.3 | 679.0 | 563.0 | 471.0 | top, top shield, guide |  |
| 4 | Intricately Runed Shield (18696) | 668.9 |  |  |  | 668.9 | 640.3 | 670.5 | 560.6 | 474.7 | top, top shield, guide |  |
| 5 | Bloodfur Bulwark (280063) | 668.7 |  |  |  | 668.7 | 627.8 | 670.0 | 562.1 | 468.3 | top, top shield, guide |  |
| 6 | Skullflame Shield (1168) | 606.7 | 61.1 |  |  | 667.9 | 637.9 | 669.3 | 564.3 | 475.2 | top, top shield, guide |  |
| 7 | Draconian Deflector (12602) | 646.9 |  |  |  | 646.9 | 602.8 | 648.4 | 558.4 | 467.0 | top, top shield, current |  |
| 8 | Draconian Aegis of the Legion (22336) | 642.6 |  |  |  | 642.6 | 623.0 | 644.2 | 551.7 | 463.9 | top, top shield, guide |  |
| 9 | Masterwork Shield of Blocking (10271, suffix 1677) | 643.4 |  |  |  | 643.4 | 592.3 | 644.0 | 544.9 | 448.4 | top, top shield |  |
| 10 | Hyperion Shield of Blocking (10367, suffix 1678) | 643.4 |  |  |  | 643.4 | 592.3 | 644.0 | 544.9 | 448.4 | top, top shield |  |
| 11 | Exalted Shield of Blocking (14982, suffix 1677) | 643.4 |  |  |  | 643.4 | 592.3 | 644.0 | 544.9 | 448.4 | top, top shield |  |
| 12 | Mercurial Guard of Blocking (10158, suffix 1677) | 634.3 |  |  |  | 634.3 | 583.8 | 635.0 | 537.4 | 442.1 | top |  |
| 13 | Avalanchion's Stony Hide (18673) | 626.5 |  |  |  | 626.5 | 603.6 | 628.3 | 529.3 | 442.9 | top, top shield |  |
| 14 | Petrified Bark Shield (18352) | 619.5 |  |  |  | 619.5 | 591.7 | 620.9 | 513.1 | 431.9 | top |  |
| 15 | Darrowshire Strongguard (14002) | 613.5 |  |  |  | 613.5 | 587.5 | 615.1 | 528.5 | 439.4 | top, guide |  |
| 16 | Plague Defiled Buckler (276456) | 604.9 |  |  |  | 604.9 | 586.5 | 606.4 | 518.4 | 433.9 | top |  |
| 17 | Sacred Protector (16998) | 604.5 |  |  |  | 604.5 | 588.6 | 606.4 | 515.0 | 426.6 | top, guide |  |
| 18 | Observer's Shield (18485) | 580.5 |  |  |  | 580.5 | 604.6 | 583.6 | 497.3 | 410.4 | top, top shield, guide |  |
| 19 | Raptorscale Bulwark (280014) | 601.9 |  |  |  | 601.9 | 575.7 | 603.7 | 517.9 | 429.2 | top |  |
| 20 | Triumphant Shield of the Defender (15687, suffix 990423) | 596.5 |  |  |  | 596.5 | 572.3 | 598.2 | 516.1 | 432.5 | top |  |
| 20 | Triumphant Shield of the Monkey (15687, suffix 614) | 598.8 |  |  |  | 598.8 | 576.3 | 601.3 | 516.9 | 427.5 | top |  |
| 21 | Demon Guard of Blocking (10366, suffix 1675) | 599.6 |  |  |  | 599.6 | 557.9 | 600.4 | 508.0 | 418.7 | top |  |
| 22 | Antique Bulwark (281637) | 597.0 |  |  |  | 597.0 | 567.7 | 598.6 | 522.0 | 436.3 | top |  |
| 23 | Dreadguard's Protector (18756) | 596.5 |  |  |  | 596.5 | 578.4 | 597.9 | 507.4 | 423.2 | top |  |
| 24 | Rattlecage Buckler (14528) | 594.9 |  |  |  | 594.9 | 579.1 | 596.5 | 505.9 | 420.7 | top |  |
| 26 | Argent Defender (13243) | 591.3 |  |  |  | 591.3 | 573.8 | 593.0 | 502.0 | 415.2 | guide |  |
| 34 | Garrett Family Crest (13083) | 576.0 |  |  |  | 576.0 | 557.3 | 577.9 | 489.0 | 403.1 | guide |  |
| 49 | Blackskull Shield (1169) | 549.2 |  |  |  | 549.2 | 507.1 | 550.8 | 465.2 | 386.1 | guide |  |
| 88 | Therazane's Touch (19315) | 87.1 |  |  |  | 87.1 | 84.1 | 87.1 | 86.5 | 84.4 | top held |  |
| 89 | Tome of the Lost (22253) | 79.5 |  |  |  | 79.5 | 78.5 | 79.7 | 78.4 | 73.9 | top held |  |
| 90 | Tome of the Darkspear Prophecy (272087) | 77.4 |  |  |  | 77.4 | 77.0 | 77.8 | 75.7 | 68.2 | top held |  |
| 91 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 74.9 |  |  |  | 74.9 | 69.1 | 76.1 | 76.7 | 63.8 | top held |  |
| 92 | Master's Rod of the Monkey (15942, suffix 614) | 74.9 |  |  |  | 74.9 | 69.1 | 76.1 | 76.7 | 63.8 | top held |  |
| 93 | Eternal Rod of the Monkey (15989, suffix 614) | 74.9 |  |  |  | 74.9 | 69.1 | 76.1 | 76.7 | 63.8 | top held |  |
| 94 | Brightly Glowing Stone (18523) | 73.5 |  |  |  | 73.5 | 71.8 | 73.8 | 72.1 | 65.4 | top held |  |
| 95 | Faintly Glowing Orb (279912) | 73.4 |  |  |  | 73.4 | 71.7 | 73.7 | 72.0 | 65.7 | top held |  |
| 96 | Lei of the Lifegiver (19312) | 69.9 |  |  |  | 69.9 | 69.0 | 70.2 | 73.3 | 63.2 | top held |  |
| 99 | Astral Orb of the Monkey (15987, suffix 611) | 68.1 |  |  |  | 68.1 | 62.8 | 69.2 | 69.7 | 58.0 | top held |  |
| 102 | Spirit of Aquementas (11904) | 63.1 |  |  |  | 63.1 | 60.9 | 63.1 | 62.7 | 61.1 | top held |  |
| 127 | Furbolg Medicine Pouch (16768) | 31.1 |  |  |  | 31.1 | 30.6 | 31.3 | 30.2 | 26.0 | unvalued: unmodelled use |  |
| 130 | Book of the Dead (13353) | 26.0 |  |  |  | 26.0 | 28.3 | 26.3 | 25.4 | 22.4 | unvalued: unmodelled use |  |
| 153 | Lapidis Tankard of Tidesippe (4696) | -55.2 |  |  |  | -55.2 | -47.1 | -56.4 | -58.9 | -47.5 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 89.9 |  |  |  | 89.9 | 76.0 | 89.8 | 64.8 | 65.1 | top, current | yes |
| 2 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 9 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

