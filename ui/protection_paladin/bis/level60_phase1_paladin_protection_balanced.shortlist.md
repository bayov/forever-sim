# Shortlist: paladin_protection_balanced

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `923090587494e9be1a5a`, in 1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense), miss+dodge+parry+block 41.3% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 354.0 (below 440 Defense), miss+dodge+parry+block 44.2% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 71.3138, Crit 30.3764, Block 14.0812, Parry 11.9585, Hit 9.7339, Dodge 7.3982
- below 8% hit: Expertise 76.4561, Hit 55.8639, Crit 29.9974, Parry 13.7002, Block 12.9998, Dodge 8.9594
- above 8% hit: Expertise 73.2545, Crit 30.4102, Block 15.2306, Parry 12.5713, Hit 11.4371, Dodge 7.9578
- below 440 Defense: Expertise 66.7830, Crit 31.3953, Parry 18.6266, Block 17.8398, Dodge 14.9850, Hit 10.0289
- above 440 Defense: Expertise 69.8608, Crit 32.8315, Block 21.5795, Parry 21.0668, Dodge 14.3567, Hit 9.6080
- below uncrushable: Expertise 73.6943, Crit 32.0306, Parry 10.3657, Hit 9.6628, Dodge 8.4582, SpellPower 3.0962
- above uncrushable: Expertise 72.2828, Crit 32.4525, Hit 9.1501, Parry 8.0656, Dodge 6.0858, SpellPower 3.0954

## head (47 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 219.8 |  |  |  | 219.8 | 307.7 | 223.3 | 219.3 | 204.0 | 217.4 | 215.9 | top, current |  |
| 2 | Helm of the Unbreakable (278315) | 272.4 |  |  |  | 272.4 | 279.3 | 276.5 | 275.0 | 259.5 | 264.5 | 259.4 | top |  |
| 3 | Justice Greathelm (280937) | 227.3 |  |  | 25.3 | 252.6 | 246.0 | 256.1 | 267.8 | 257.3 | 216.2 | 210.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled | yes |
| 4 | Lionheart Helm (12640) | 175.8 |  |  |  | 175.8 | 266.7 | 179.2 | 176.7 | 165.7 | 172.5 | 171.9 | top, guide |  |
| 5 | Judgement Crown (16955) | 242.0 |  |  |  | 242.0 | 233.7 | 242.2 | 241.7 | 221.9 | 235.8 | 234.6 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 6 | Vanguard Greathelm (279490) | 231.1 |  |  |  | 231.1 | 226.5 | 232.3 | 239.8 | 218.7 | 221.3 | 218.2 | top |  |
| 7 | Soulforge Greathelm (226976) | 197.0 |  |  | 21.0 | 218.0 | 212.7 | 218.2 | 219.2 | 204.2 | 213.4 | 212.9 | top |  |
| 8 | Helm of the Empty Vessel (278432) | 213.9 |  |  |  | 213.9 | 208.9 | 214.5 | 217.3 | 197.2 | 207.5 | 204.7 | top |  |
| 9 | Helm of the Executioner (22411) | 145.1 |  |  |  | 145.1 | 212.0 | 147.7 | 146.8 | 126.7 | 136.8 | 135.7 | top, guide |  |
| 10 | Justice Crown (280930) | 194.4 |  |  | 11.4 | 205.8 | 199.5 | 206.0 | 205.8 | 188.6 | 199.8 | 198.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Soulforge Faceguard (226989) | 178.9 |  |  | 21.0 | 199.9 | 195.2 | 200.7 | 205.4 | 185.6 | 189.5 | 187.2 | top, guide |  |
| 12 | Helm of the Murkwatch (278417) | 165.4 |  |  |  | 165.4 | 204.7 | 167.4 | 167.1 | 153.2 | 161.3 | 160.0 | top |  |
| 13 | Greathelm of the Colossus (278258) | 155.3 |  |  |  | 155.3 | 200.6 | 157.0 | 153.3 | 134.1 | 146.7 | 145.7 | top |  |
| 14 | Crown of the Blackmaw (278960) | 189.1 |  |  |  | 189.1 | 188.0 | 189.8 | 198.0 | 180.8 | 180.7 | 178.5 | top |  |
| 15 | Enriched Thorium Helm (250597) | 188.1 |  |  |  | 188.1 | 186.2 | 189.4 | 196.9 | 179.9 | 179.4 | 176.3 | top, guide |  |
| 16 | Roostkeeper's Visage (278273) | 187.4 |  |  |  | 187.4 | 191.1 | 190.6 | 196.7 | 189.0 | 183.8 | 179.5 | top |  |
| 17 | Mask of the Unforgiven (13404) | 100.7 |  |  |  | 100.7 | 193.1 | 105.0 | 109.3 | 104.7 | 97.6 | 95.0 | top |  |
| 18 | Mask of Festering Madness (278237) | 132.8 |  |  |  | 132.8 | 188.4 | 135.8 | 141.8 | 128.2 | 129.9 | 125.2 | top |  |
| 19 | Soulforge Crown (226981) | 164.8 |  |  | 21.0 | 185.8 | 180.1 | 186.0 | 186.3 | 172.0 | 179.4 | 178.7 | top |  |
| 20 | Outlaw's Collar (279253) | 170.1 |  |  |  | 170.1 | 168.7 | 171.0 | 180.0 | 166.9 | 168.8 | 166.3 | top |  |
| 21 | Blessed Plate Helm (250593) | 154.6 |  |  | 21.1 | 175.8 | 172.5 | 175.9 | 175.6 | 161.9 | 172.5 | 172.1 | top |  |
| 22 | Helm of Valor (16731) | 156.9 |  |  | 9.3 | 166.2 | 164.2 | 166.5 | 170.1 | 148.7 | 158.3 | 156.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Grovekeeper Cowl (280998) | 128.5 |  |  |  | 128.5 | 167.8 | 130.5 | 130.7 | 121.5 | 126.3 | 125.1 | unvalued: set not in the sim |  |
| 25 | Grand Crusader's Helm (18718) | 165.6 |  |  |  | 165.6 | 161.5 | 165.7 | 166.3 | 148.3 | 160.2 | 159.8 | top, guide |  |
| 27 | Justice Headpiece (280936) | 155.5 |  |  | 6.7 | 162.2 | 156.1 | 162.3 | 162.2 | 144.3 | 153.2 | 152.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 28 | Lightforge Helm (16727) | 138.9 |  |  | 20.2 | 159.1 | 156.6 | 159.4 | 161.6 | 144.1 | 151.5 | 149.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Mask of the Dreadmother (278936) | 144.1 |  |  |  | 144.1 | 144.6 | 146.0 | 160.2 | 149.6 | 139.2 | 134.0 | top |  |
| 31 | Exalted Helmet of Magic (14979, suffix 990558) | 160.0 |  |  |  | 160.0 | 156.7 | 160.1 | 158.8 | 146.4 | 157.1 | 156.5 | top |  |
| 32 | Hyperion Helm of Magic (10388, suffix 990558) | 159.1 |  |  |  | 159.1 | 155.8 | 159.2 | 158.0 | 145.7 | 156.3 | 155.8 | guide |  |
| 38 | Enchanted Thorium Helm (12620) | 144.2 |  |  |  | 144.2 | 144.1 | 145.5 | 154.3 | 137.2 | 133.2 | 129.9 | guide |  |
| 39 | The Black Helm (276071) | 140.7 |  |  |  | 140.7 | 140.3 | 141.9 | 150.0 | 133.1 | 130.4 | 127.5 | guide |  |
| 47 | Defias Enforcer's Mask (287019) | 139.8 |  |  |  | 139.8 | 142.8 | 141.8 | 137.5 | 131.5 | 139.4 | 138.0 | unvalued: set not in the sim |  |
| 57 | Grovekeeper Headdress (280986) | 115.2 |  |  |  | 115.2 | 116.7 | 117.3 | 136.2 | 127.6 | 110.5 | 104.7 | unvalued: set not in the sim |  |
| 59 | Beaststalker's Cap (16677) | 120.6 |  |  | 7.5 | 128.1 | 126.2 | 128.8 | 133.8 | 120.6 | 123.0 | 119.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Coif of Elements (16667) | 109.4 |  |  | 20.8 | 130.2 | 124.2 | 130.3 | 130.1 | 121.8 | 126.7 | 125.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Imperial Plate Helm (12427) | 113.5 |  |  | 13.5 | 127.1 | 125.1 | 127.1 | 127.9 | 112.0 | 120.8 | 120.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 73 | Savage Gladiator Helm (11729) | 120.6 |  |  |  | 120.6 | 119.1 | 121.1 | 125.9 | 110.3 | 115.9 | 114.0 | unvalued: set not in the sim |  |
| 74 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 116.4 |  |  |  | 116.4 | 117.3 | 117.7 | 125.8 | 110.8 | 105.0 | 101.6 | guide |  |
| 77 | Grovekeeper Antlers (280992) | 119.3 |  |  |  | 119.3 | 115.7 | 119.8 | 124.2 | 115.3 | 117.7 | 115.1 | unvalued: set not in the sim |  |
| 83 | Shadowcraft Cap (16707) | 107.6 |  |  | 7.5 | 115.1 | 113.6 | 115.8 | 122.0 | 110.6 | 113.0 | 110.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Dreadmist Mask (16698) | 81.2 |  |  | 20.2 | 101.3 | 95.2 | 101.5 | 102.2 | 98.4 | 100.5 | 99.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | The Postmaster's Band (13390) | 74.9 |  |  | 12.8 | 87.7 | 81.8 | 87.9 | 87.9 | 85.9 | 87.4 | 86.6 | set partner |  |
| 154 | Wildheart Cowl (16720) | 61.7 |  |  | 25.4 | 87.1 | 81.7 | 87.2 | 87.1 | 83.2 | 85.1 | 84.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Magister's Crown (16686) | 63.7 |  |  | 20.2 | 83.9 | 78.7 | 84.0 | 83.8 | 82.6 | 83.0 | 82.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | Devout Crown (16693) | 56.7 |  |  | 20.2 | 76.9 | 71.3 | 77.0 | 77.3 | 74.6 | 75.4 | 74.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Twilight Cultist Cowl (20408) | 7.9 |  |  |  | 7.9 | 8.0 | 7.9 | 7.7 | 6.3 | 7.0 | 7.0 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 618 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Great Bear's Mark (278323) | 124.0 |  |  |  | 124.0 | 128.6 | 126.6 | 126.3 | 126.1 | 124.8 | 121.9 | top | yes |
| 2 | Onyxia Tooth Pendant (18404) | 76.0 |  |  |  | 76.0 | 120.6 | 78.0 | 80.7 | 78.0 | 78.3 | 77.8 | top |  |
| 3 | Gorget of Remorse (278475) | 86.5 |  |  |  | 86.5 | 109.9 | 88.4 | 86.3 | 83.3 | 88.1 | 87.3 | top |  |
| 4 | Skywarden Pendant (278298) | 57.2 |  |  |  | 57.2 | 103.5 | 59.4 | 61.9 | 57.1 | 57.0 | 54.6 | top |  |
| 5 | Horn of Ve'han (275736) | 39.7 |  |  |  | 39.7 | 100.1 | 42.6 | 46.1 | 44.0 | 37.3 | 35.1 | top, guide |  |
| 6 | Nacreous Shell Necklace (22403) | 50.5 |  |  |  | 50.5 | 94.2 | 52.2 | 51.4 | 49.6 | 50.8 | 50.1 | top, guide |  |
| 7 | Orb of the Darkmoon (19426) | 85.9 |  |  |  | 85.9 | 82.0 | 86.0 | 87.6 | 83.4 | 87.7 | 87.8 | top, guide |  |
| 8 | Star of Mystaria (12103) | 26.5 |  |  |  | 26.5 | 84.6 | 28.8 | 27.5 | 25.7 | 25.8 | 24.9 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 74.4 |  |  |  | 74.4 | 74.5 | 75.1 | 80.4 | 75.3 | 75.4 | 72.7 | top, current |  |
| 10 | Beads of Ogre Might (22150) | 35.3 |  |  |  | 35.3 | 80.3 | 37.0 | 36.5 | 33.9 | 35.1 | 34.7 | top |  |
| 11 | Pendant of Celerity (22340) | 31.9 |  |  |  | 31.9 | 78.8 | 34.0 | 34.6 | 33.2 | 32.4 | 30.3 | top |  |
| 12 | Everstaring Abomination Eye (284097) | 34.0 |  |  |  | 34.0 | 78.6 | 35.7 | 35.9 | 31.4 | 32.8 | 32.4 | top |  |
| 13 | Oath of Elune (278538) | 60.2 |  |  |  | 60.2 | 61.2 | 61.5 | 75.0 | 70.2 | 59.1 | 55.2 | top |  |
| 14 | Eskhandar's Collar (18205) | 63.9 |  |  |  | 63.9 | 64.0 | 64.5 | 74.2 | 70.7 | 65.4 | 63.6 | top |  |
| 15 | Whisperchain Amulet (278453) | 69.8 |  |  |  | 69.8 | 67.9 | 69.9 | 72.2 | 70.3 | 71.5 | 72.0 | top |  |
| 16 | Emberfury Talisman (12929) | 66.9 |  |  |  | 66.9 | 64.5 | 67.0 | 69.5 | 67.8 | 69.4 | 70.3 | top |  |
| 17 | Riptide Pendant (278933) | 66.7 |  |  |  | 66.7 | 64.9 | 66.8 | 69.2 | 67.3 | 68.7 | 69.3 | top |  |
| 18 | Sentimental Locket (276740) | 19.3 |  |  |  | 19.3 | 65.0 | 21.0 | 19.7 | 19.1 | 19.8 | 19.4 | top |  |
| 19 | Shockseed Amulet (278546) | 57.1 |  |  |  | 57.1 | 55.5 | 57.3 | 60.5 | 58.8 | 59.0 | 58.9 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 56.1 |  |  |  | 56.1 | 55.1 | 56.4 | 59.9 | 54.7 | 56.2 | 55.1 | top |  |
| 21 | Scout's Medallion (19534) | 52.0 |  |  |  | 52.0 | 52.2 | 52.5 | 56.8 | 52.2 | 51.9 | 49.7 | top |  |
| 22 | Evil Eye Pendant (18381) | 45.0 |  |  |  | 45.0 | 47.8 | 46.5 | 55.3 | 56.0 | 43.8 | 39.3 | top |  |
| 23 | Lady Maye's Pendant (14558) | 53.5 |  |  |  | 53.5 | 49.5 | 53.7 | 54.1 | 53.1 | 53.8 | 53.3 | top |  |
| 24 | Beads of Ogre Mojo (22149) | 53.1 |  |  |  | 53.1 | 49.8 | 53.2 | 53.7 | 52.6 | 53.9 | 53.6 | top, guide |  |
| 25 | Museum Keeper's Chain (281636) | 52.5 |  |  |  | 52.5 | 49.5 | 52.6 | 53.5 | 51.3 | 52.9 | 52.6 | top |  |
| 26 | Conqueror's Pendant (270126) | 52.5 |  |  |  | 52.5 | 49.4 | 52.6 | 53.3 | 51.5 | 53.4 | 53.2 | top |  |
| 27 | Archlight Talisman (15856) | 51.7 |  |  |  | 51.7 | 48.7 | 51.8 | 52.5 | 50.9 | 52.4 | 52.1 | top, guide |  |
| 28 | Prismatic Pendant of the Knight (12048, suffix 990418) | 49.7 |  |  |  | 49.7 | 47.8 | 49.8 | 51.4 | 47.4 | 50.1 | 50.2 | top |  |
| 29 | Seed of Unreason (278271) | 49.1 |  |  |  | 49.1 | 47.2 | 49.1 | 50.2 | 51.7 | 51.5 | 52.0 | top |  |
| 30 | Talisman of Evasion (13177) | 35.2 |  |  |  | 35.2 | 38.8 | 36.8 | 50.5 | 50.9 | 35.0 | 29.4 | guide |  |
| 43 | Verek's Collar (11755) | 33.6 |  |  |  | 33.6 | 35.1 | 34.6 | 45.1 | 43.1 | 33.8 | 30.5 | guide |  |
| 48 | Medallion of Grand Marshal Morris (13091) | 29.8 |  |  |  | 29.8 | 31.7 | 31.2 | 40.2 | 41.2 | 26.4 | 23.2 | guide |  |
| 68 | Drakefire Amulet (16309) | 26.8 |  |  |  | 26.8 | 24.4 | 26.9 | 29.1 | 25.1 | 27.5 | 28.5 | guide |  |
| 84 | Lei of Lilies (1315) | 18.6 |  |  |  | 18.6 | 16.6 | 18.7 | 19.9 | 16.8 | 17.8 | 17.9 | unvalued: unmodelled use |  |
| 91 | Lady Alizabeth's Pendant (13002) | 14.9 |  |  |  | 14.9 | 13.0 | 14.9 | 15.9 | 13.4 | 14.3 | 14.3 | guide |  |

## shoulder (46 of 2197 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 175.7 |  |  |  | 175.7 | 222.1 | 178.7 | 185.6 | 168.5 | 167.1 | 162.5 | top | yes |
| 2 | Soulforge Spaulders (226969) | 194.3 |  |  | 21.0 | 215.2 | 217.2 | 217.3 | 210.2 | 199.3 | 211.3 | 209.1 | top, current |  |
| 3 | Justice Spaulders (280929) | 157.5 |  |  | 11.4 | 168.9 | 211.1 | 170.7 | 168.8 | 153.1 | 162.6 | 161.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Defiler's Plate Spaulders (20212) | 169.1 |  |  | 11.4 | 180.5 | 179.5 | 181.1 | 185.5 | 164.8 | 173.5 | 170.6 | top |  |
| 5 | Pauldrons of the Hollow God (278431) | 119.9 |  |  |  | 119.9 | 184.5 | 122.6 | 120.5 | 110.4 | 115.3 | 113.6 | top |  |
| 6 | Justice Spaulders (273910) | 145.2 |  |  |  | 145.2 | 183.1 | 146.8 | 145.1 | 130.5 | 139.4 | 138.2 | top |  |
| 7 | Darkspear Mantle (272107) | 180.4 |  |  |  | 180.4 | 177.1 | 180.5 | 182.7 | 163.6 | 173.7 | 173.6 | top |  |
| 8 | Justice Pauldrons (280942) | 151.5 |  |  | 25.3 | 176.8 | 173.8 | 177.6 | 181.9 | 166.0 | 166.9 | 164.4 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 9 | Lightforge Spaulders (16729) | 120.4 |  |  | 20.2 | 140.5 | 179.9 | 142.3 | 142.0 | 127.0 | 133.4 | 131.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Soulforge Pauldrons (226987) | 147.9 |  |  | 21.0 | 168.9 | 165.6 | 170.9 | 177.6 | 167.0 | 146.8 | 143.2 | top, guide |  |
| 11 | Pauldrons of Zin-Azshari (278526) | 177.4 |  |  |  | 177.4 | 172.3 | 177.5 | 177.2 | 161.3 | 172.4 | 171.6 | top |  |
| 12 | Drake Root Pauldrons (278394) | 164.9 |  |  |  | 164.9 | 165.5 | 165.9 | 174.1 | 157.1 | 156.9 | 152.4 | top |  |
| 13 | Darkspear Spaulders (272108) | 166.6 |  |  |  | 166.6 | 163.8 | 166.7 | 169.3 | 149.6 | 159.3 | 159.3 | top |  |
| 14 | Defiler's Lamellar Spaulders (20184) | 160.9 |  |  |  | 160.9 | 159.2 | 161.5 | 164.8 | 147.0 | 154.1 | 150.9 | top |  |
| 15 | Darkspear Epaulets (272106) | 152.0 |  |  |  | 152.0 | 152.7 | 152.9 | 159.9 | 147.9 | 149.5 | 145.6 | top |  |
| 16 | Stockade Pauldrons (14552) | 149.1 |  |  |  | 149.1 | 148.9 | 150.6 | 159.7 | 145.4 | 139.4 | 135.7 | top, guide |  |
| 17 | Justice Epaulets (280935) | 151.9 |  |  | 6.7 | 158.5 | 154.4 | 158.7 | 159.4 | 144.5 | 151.7 | 151.4 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 18 | Spaulders of the King's Hunt (278410) | 115.3 |  |  |  | 115.3 | 158.8 | 117.5 | 119.5 | 106.9 | 109.7 | 106.5 | top |  |
| 19 | Spaulders of Lost Paths (278421) | 105.6 |  |  |  | 105.6 | 153.3 | 108.5 | 119.4 | 108.2 | 104.0 | 98.4 | top |  |
| 20 | Auroral Epaulets (278607) | 108.0 |  |  |  | 108.0 | 149.2 | 109.9 | 107.4 | 105.4 | 108.8 | 107.5 | top |  |
| 21 | Spaulders of Valor (16733) | 132.5 |  |  | 9.3 | 141.7 | 141.7 | 142.6 | 148.4 | 132.7 | 134.0 | 131.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Justice Pauldrons (273918) | 142.5 |  |  |  | 142.5 | 139.9 | 143.4 | 147.7 | 133.0 | 133.4 | 131.0 | top |  |
| 24 | Spaulders of Containment (287022) | 142.2 |  |  |  | 142.2 | 145.8 | 144.2 | 138.9 | 131.9 | 140.9 | 139.4 | top |  |
| 25 | Justice Epaulets (273914) | 140.0 |  |  |  | 140.0 | 136.3 | 140.1 | 140.8 | 127.3 | 133.8 | 133.5 | top |  |
| 26 | Darkspear Pauldrons (272105) | 131.3 |  |  |  | 131.3 | 132.0 | 132.3 | 139.8 | 131.5 | 131.2 | 127.5 | top |  |
| 29 | Slamshot Shoulders (13166) | 113.5 |  |  |  | 113.5 | 134.8 | 114.5 | 114.8 | 97.4 | 105.5 | 104.9 | guide |  |
| 30 | Blessed Plate Pauldrons (250586) | 111.4 |  |  | 21.1 | 132.5 | 130.3 | 132.6 | 132.4 | 121.1 | 128.9 | 128.6 | set partner |  |
| 33 | Ebonsteel Spaulders (12557) | 129.4 |  |  |  | 129.4 | 128.8 | 129.7 | 131.8 | 113.5 | 121.5 | 119.8 | guide |  |
| 34 | Savage Gladiator Shoulders (277117) | 86.5 |  |  |  | 86.5 | 130.9 | 88.2 | 88.1 | 76.8 | 82.5 | 81.9 | unvalued: set not in the sim |  |
| 38 | Soulforge Epaulets (226979) | 108.5 |  |  | 21.0 | 129.5 | 125.6 | 129.5 | 128.7 | 115.0 | 121.9 | 121.1 | set partner |  |
| 40 | Grovekeeper Spaulders (280987) | 115.8 |  |  |  | 115.8 | 115.9 | 117.3 | 128.4 | 119.0 | 111.2 | 107.3 | unvalued: set not in the sim |  |
| 43 | Warder's Pauldrons (250578) | 114.9 |  |  |  | 114.9 | 115.5 | 116.4 | 125.0 | 115.2 | 106.8 | 103.2 | guide |  |
| 47 | Bile-etched Spaulders (18384) | 115.5 |  |  |  | 115.5 | 114.9 | 116.5 | 121.7 | 110.7 | 107.2 | 104.4 | guide |  |
| 76 | Grovekeeper Mantle (280993) | 99.1 |  |  |  | 99.1 | 96.1 | 99.5 | 103.1 | 94.2 | 97.1 | 95.5 | unvalued: set not in the sim |  |
| 80 | Beaststalker's Mantle (16679) | 90.4 |  |  | 7.5 | 97.9 | 96.1 | 98.4 | 101.5 | 90.0 | 93.2 | 91.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Shadowcraft Spaulders (16708) | 83.6 |  |  | 7.5 | 91.1 | 101.2 | 92.2 | 97.1 | 89.2 | 89.6 | 86.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Imperial Plate Shoulders (12428) | 84.6 |  |  | 13.5 | 98.2 | 96.9 | 98.2 | 98.4 | 86.2 | 92.9 | 92.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 89 | Grovekeeper Shoulderpads (280999) | 94.3 |  |  |  | 94.3 | 91.3 | 94.5 | 97.3 | 90.1 | 94.7 | 93.7 | unvalued: set not in the sim |  |
| 94 | Stormshroud Shoulders (15058) | 76.0 |  |  | 9.4 | 85.4 | 85.7 | 86.0 | 95.1 | 89.3 | 85.3 | 83.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Pauldrons of Elements (16669) | 69.0 |  |  | 20.8 | 89.7 | 87.0 | 89.9 | 90.8 | 82.1 | 86.0 | 85.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Dreadmist Mantle (16701) | 68.6 |  |  | 20.2 | 88.7 | 84.9 | 88.9 | 89.8 | 85.6 | 87.8 | 87.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Wildheart Spaulders (16718) | 55.6 |  |  | 25.4 | 81.0 | 77.0 | 81.1 | 81.0 | 77.5 | 79.1 | 78.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Defias Enforcer's Shoulderpads (276741) | 68.5 |  |  |  | 68.5 | 66.7 | 68.5 | 70.3 | 64.4 | 67.2 | 67.3 | unvalued: set not in the sim |  |
| 164 | Magister's Mantle (16689) | 45.6 |  |  | 20.2 | 65.7 | 62.0 | 65.8 | 65.4 | 64.7 | 65.0 | 64.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Devout Mantle (16695) | 29.8 |  |  | 20.2 | 50.0 | 46.2 | 50.1 | 49.4 | 49.4 | 48.9 | 48.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Twilight Cultist Mantle (20406) | 7.3 |  |  |  | 7.3 | 7.3 | 7.3 | 7.1 | 5.8 | 6.5 | 6.4 | unvalued: set not in the sim |  |

## back (32 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 90.3 |  |  |  | 90.3 | 137.3 | 92.3 | 91.6 | 87.5 | 90.8 | 89.9 | top | yes |
| 2 | Cloak of the Unerring (278412) | 74.3 |  |  |  | 74.3 | 119.3 | 76.3 | 77.9 | 71.7 | 74.3 | 72.8 | top |  |
| 3 | Eskhandar's Pelt (18204) | 74.4 |  |  |  | 74.4 | 119.0 | 76.2 | 77.4 | 72.6 | 74.0 | 73.9 | top |  |
| 4 | Arcanoweave Cloak (272411) | 64.0 |  |  |  | 64.0 | 107.6 | 65.8 | 64.1 | 63.0 | 65.1 | 64.3 | top, guide |  |
| 5 | Omenfur Pelt (278962) | 81.0 |  |  |  | 81.0 | 104.0 | 82.5 | 87.3 | 79.2 | 79.8 | 76.8 | top |  |
| 6 | Stalwart Cloak (272415) | 50.9 |  |  |  | 50.9 | 96.1 | 52.7 | 52.5 | 45.1 | 48.0 | 47.5 | top, guide |  |
| 7 | Howler's Furs (272414) | 45.0 |  |  |  | 45.0 | 89.9 | 46.7 | 46.2 | 42.3 | 44.2 | 43.7 | top |  |
| 8 | Sapphiron Drape (17078) | 87.1 |  |  |  | 87.1 | 83.3 | 87.2 | 88.3 | 86.0 | 88.3 | 88.1 | top |  |
| 9 | Decayer's Drape (278270) | 34.1 |  |  |  | 34.1 | 81.7 | 35.9 | 37.9 | 33.0 | 35.9 | 34.8 | top |  |
| 10 | Drape of the Black Thorn (278215) | 77.5 |  |  |  | 77.5 | 75.4 | 77.6 | 80.7 | 75.4 | 77.3 | 77.7 | top |  |
| 11 | Shifting Cloak (18511) | 66.1 |  |  |  | 66.1 | 68.2 | 67.2 | 78.6 | 72.7 | 66.6 | 61.7 | top, current |  |
| 12 | Shroud of Bygone Thrones (278514) | 69.3 |  |  |  | 69.3 | 67.4 | 69.7 | 73.0 | 68.4 | 69.0 | 67.1 | top |  |
| 13 | Regal Direhorn Drape (280045) | 71.2 |  |  |  | 71.2 | 68.7 | 71.3 | 72.7 | 67.8 | 71.5 | 71.5 | top, guide |  |
| 14 | Fel Cape (279269) | 66.5 |  |  |  | 66.5 | 64.9 | 66.6 | 69.4 | 64.7 | 66.1 | 66.6 | top, guide |  |
| 15 | Frostwolf Advisor's Cloak (19085) | 67.5 |  |  |  | 67.5 | 65.2 | 67.6 | 69.0 | 64.1 | 67.8 | 67.7 | top |  |
| 16 | Stoneskin Gargoyle Cape (13397) | 64.7 |  |  |  | 64.7 | 63.9 | 65.0 | 68.2 | 60.9 | 63.3 | 62.2 | top |  |
| 17 | Regent's Veil (278550) | 59.8 |  |  |  | 59.8 | 58.9 | 60.4 | 66.1 | 59.9 | 56.9 | 55.7 | top |  |
| 18 | Phantom Commander Cloak (278259) | 60.4 |  |  |  | 60.4 | 61.7 | 61.0 | 65.5 | 62.2 | 60.9 | 57.6 | top |  |
| 19 | Cloak of Flames (3475) | 19.9 |  |  |  | 19.9 | 65.2 | 21.6 | 20.4 | 18.5 | 19.8 | 19.7 | top |  |
| 20 | Chromatic Cloak (18509) | 61.6 |  |  |  | 61.6 | 59.2 | 61.7 | 64.5 | 61.1 | 63.0 | 64.2 | top |  |
| 21 | Hide of the Wild (18510) | 63.7 |  |  |  | 63.7 | 60.5 | 63.8 | 64.4 | 61.6 | 64.0 | 63.6 | top |  |
| 22 | Cloak of the Tidemistress (276737) | 40.7 |  |  |  | 40.7 | 62.9 | 41.6 | 42.2 | 35.9 | 38.3 | 38.1 | top, guide |  |
| 23 | Shadow Prowler's Cloak (22269) | 58.0 |  |  |  | 58.0 | 58.4 | 58.5 | 62.8 | 57.4 | 57.4 | 55.0 | top |  |
| 24 | Predator's Shroud (287044) | 57.2 |  |  |  | 57.2 | 56.5 | 57.6 | 61.0 | 54.8 | 56.1 | 54.8 | top |  |
| 25 | Master's Cloak of Magic (10249, suffix 990410) | 58.4 |  |  |  | 58.4 | 56.5 | 58.5 | 58.6 | 57.0 | 60.1 | 60.0 | top |  |
| 26 | Adventurer's Cape of Magic (10258, suffix 990410) | 58.4 |  |  |  | 58.4 | 56.5 | 58.5 | 58.6 | 57.0 | 60.1 | 60.0 | top |  |
| 27 | Masterwork Cape of Magic (10267, suffix 990410) | 58.4 |  |  |  | 58.4 | 56.5 | 58.5 | 58.6 | 57.0 | 60.1 | 60.0 | top |  |
| 28 | Supreme Cape of Magic (15437, suffix 990410) | 58.4 |  |  |  | 58.4 | 56.5 | 58.5 | 58.6 | 57.0 | 60.1 | 60.0 | top |  |
| 29 | Nightfall Drape (12465) | 57.6 |  |  |  | 57.6 | 55.6 | 57.7 | 59.4 | 53.8 | 57.1 | 57.1 | top |  |
| 43 | Redoubt Cloak (18495) | 45.4 |  |  |  | 45.4 | 45.9 | 46.4 | 53.8 | 50.2 | 41.5 | 39.2 | guide |  |
| 64 | Bloodmoon Cloak (12967) | 42.4 |  |  |  | 42.4 | 41.8 | 42.9 | 47.2 | 41.8 | 39.5 | 38.5 | guide |  |
| 73 | Horseman's Unyielding Shroud (284100) | 43.8 |  |  |  | 43.8 | 42.2 | 43.9 | 45.4 | 40.4 | 42.7 | 42.7 | unvalued: set not in the sim |  |

## chest (53 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Breastplate (280928) | 303.7 |  |  | 11.4 | 315.1 | 317.5 | 318.1 | 308.2 | 291.2 | 309.6 | 306.4 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled | yes |
| 2 | Soulforge Chestguards (226992) | 277.8 |  |  | 21.0 | 298.8 | 300.8 | 302.0 | 298.8 | 281.4 | 289.6 | 285.1 | top, current |  |
| 3 | Convergence Plate (278500) | 279.3 |  |  |  | 279.3 | 273.6 | 279.9 | 282.3 | 255.6 | 270.9 | 268.1 | top |  |
| 4 | Justice Chestguard (280941) | 229.9 |  |  | 25.3 | 255.1 | 249.3 | 258.6 | 269.7 | 256.2 | 216.1 | 210.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Soulforge Breastplate (226973) | 225.3 |  |  | 21.0 | 246.3 | 240.4 | 246.5 | 247.0 | 228.9 | 240.3 | 239.7 | top |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 215.2 |  |  |  | 215.2 | 213.8 | 216.6 | 226.4 | 201.6 | 204.8 | 200.8 | top, guide |  |
| 7 | Dynastic Breastplate (279486) | 221.4 |  |  |  | 221.4 | 217.9 | 221.5 | 224.1 | 200.8 | 213.3 | 213.5 | top |  |
| 8 | Ironoak Breastplate (278207) | 207.8 |  |  |  | 207.8 | 208.1 | 209.4 | 219.2 | 191.7 | 189.9 | 185.6 | top |  |
| 9 | Scarletfang Vest (278935) | 120.3 |  |  |  | 120.3 | 216.7 | 124.7 | 130.4 | 121.1 | 121.7 | 115.0 | top |  |
| 10 | Warplate of Burden (278452) | 208.4 |  |  |  | 208.4 | 207.1 | 209.0 | 212.1 | 194.5 | 203.3 | 200.2 | top |  |
| 11 | Justice Tunic (280934) | 198.6 |  |  | 6.7 | 205.3 | 200.2 | 205.5 | 205.7 | 186.5 | 196.0 | 195.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 12 | Breastplate of Bloodthirst (12757) | 158.4 |  |  |  | 158.4 | 204.3 | 161.1 | 167.8 | 153.8 | 157.0 | 152.1 | top |  |
| 13 | Furbolg Rib Protector (280084) | 129.5 |  |  |  | 129.5 | 199.1 | 132.7 | 135.5 | 120.5 | 124.3 | 120.3 | top |  |
| 14 | Wildfang Chainmail (278544) | 153.0 |  |  |  | 153.0 | 197.0 | 155.5 | 158.9 | 143.5 | 146.1 | 141.2 | top |  |
| 15 | Robes of Dark Summons (280057) | 116.6 |  |  |  | 116.6 | 196.3 | 119.8 | 119.0 | 111.1 | 116.7 | 115.8 | top |  |
| 16 | Cuirass of the Broken Oath (278275) | 187.1 |  |  |  | 187.1 | 185.1 | 188.0 | 195.2 | 179.3 | 181.8 | 177.6 | top |  |
| 17 | Breastplate of the Drowned Moon (278931) | 193.3 |  |  |  | 193.3 | 186.2 | 193.6 | 194.7 | 180.9 | 189.4 | 188.5 | top |  |
| 18 | Enriched Thorium Breastplate (250595) | 184.7 |  |  |  | 184.7 | 183.7 | 186.1 | 194.4 | 174.2 | 172.6 | 169.1 | top, guide |  |
| 19 | Dawn Armor (252483) | 145.8 |  |  |  | 145.8 | 194.2 | 148.7 | 155.4 | 148.5 | 146.5 | 140.7 | top |  |
| 20 | Chain of the Dark Elder (278314) | 189.7 |  |  |  | 189.7 | 186.0 | 190.4 | 192.8 | 182.7 | 189.2 | 185.6 | top |  |
| 21 | Onyxia Scale Breastplate (15141) | 186.1 |  |  |  | 186.1 | 181.6 | 186.7 | 190.9 | 175.3 | 181.7 | 179.7 | top |  |
| 22 | Tunic of the Restless (278449) | 142.2 |  |  |  | 142.2 | 188.7 | 144.9 | 151.7 | 137.1 | 138.9 | 133.8 | top |  |
| 23 | Soulforge Embrace (226984) | 166.4 |  |  | 21.0 | 187.4 | 181.7 | 187.6 | 187.4 | 166.5 | 177.1 | 176.0 | top |  |
| 24 | Savage Gladiator Chain (11726) | 178.4 |  |  |  | 178.4 | 176.8 | 178.9 | 184.5 | 171.1 | 176.3 | 174.6 | top, unvalued: set not in the sim |  |
| 26 | Scales of the Devourer (282027) | 178.5 |  |  |  | 178.5 | 175.8 | 179.1 | 183.4 | 167.3 | 175.9 | 173.6 | top |  |
| 27 | Breastplate of Valor (16730) | 170.0 |  |  | 9.3 | 179.3 | 176.7 | 179.7 | 182.6 | 159.1 | 169.8 | 167.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Ornate Adamantium Breastplate (15413) | 170.1 |  |  |  | 170.1 | 170.9 | 171.5 | 179.8 | 157.9 | 155.0 | 151.1 | top, guide |  |
| 29 | Blightbark Hauberk (278251) | 177.3 |  |  |  | 177.3 | 171.0 | 177.5 | 179.3 | 161.4 | 172.8 | 172.4 | top |  |
| 30 | Energized Chestplate (18312) | 178.6 |  |  |  | 178.6 | 173.8 | 178.7 | 178.9 | 159.5 | 171.0 | 170.2 | top, guide |  |
| 31 | Hyperion Armor of Magic (10384, suffix 990589) | 178.4 |  |  |  | 178.4 | 175.1 | 178.5 | 176.9 | 161.6 | 173.9 | 173.2 | top |  |
| 32 | Exalted Harness of Magic (14975, suffix 990589) | 178.4 |  |  |  | 178.4 | 175.1 | 178.5 | 176.9 | 161.6 | 173.9 | 173.2 | top |  |
| 34 | Grovekeeper Vest (281000) | 129.2 |  |  |  | 129.2 | 178.0 | 131.5 | 131.1 | 121.5 | 126.7 | 125.5 | unvalued: set not in the sim |  |
| 35 | Vest of the Lightless Sky (278509) | 169.3 |  |  |  | 169.3 | 167.3 | 170.0 | 177.2 | 164.9 | 169.2 | 167.0 | top |  |
| 36 | Lightforge Breastplate (16726) | 156.5 |  |  | 20.2 | 176.7 | 172.1 | 176.8 | 177.1 | 158.3 | 167.4 | 166.6 | guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Blessed Plate Chest (250594) | 153.6 |  |  | 21.1 | 174.7 | 172.0 | 174.8 | 174.3 | 157.9 | 169.3 | 168.9 | set partner |  |
| 40 | Enchanted Thorium Breastplate (12618) | 162.5 |  |  |  | 162.5 | 162.4 | 163.8 | 172.3 | 151.9 | 149.6 | 146.2 | guide |  |
| 44 | Vest of Elements (16666) | 142.4 |  |  | 20.8 | 163.1 | 158.3 | 163.3 | 163.8 | 152.8 | 160.3 | 159.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Deathbone Chestplate (14624) | 139.7 |  |  | 7.9 | 147.6 | 149.6 | 150.0 | 163.2 | 150.5 | 132.3 | 125.8 | guide |  |
| 52 | Shadowcraft Tunic (16721) | 111.9 |  |  | 7.5 | 119.4 | 156.2 | 121.7 | 126.9 | 116.0 | 117.1 | 112.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Grovekeeper Armor (280988) | 136.1 |  |  |  | 136.1 | 135.9 | 137.6 | 149.5 | 137.8 | 130.9 | 126.7 | unvalued: set not in the sim |  |
| 63 | Beaststalker's Tunic (16674) | 135.4 |  |  | 7.5 | 142.9 | 141.0 | 143.7 | 148.3 | 134.4 | 137.9 | 134.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Grovekeeper Leathers (280994) | 135.8 |  |  |  | 135.8 | 133.2 | 136.5 | 142.4 | 131.1 | 133.8 | 130.4 | unvalued: set not in the sim |  |
| 74 | Imperial Plate Chest (12422) | 127.9 |  |  | 13.5 | 141.4 | 139.5 | 141.4 | 141.9 | 123.4 | 133.5 | 133.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 114 | Bloodmail Hauberk (14611) | 96.7 |  |  | 12.5 | 109.2 | 108.0 | 109.9 | 117.4 | 105.6 | 104.8 | 101.7 | set partner |  |
| 124 | Defias Enforcer's Chest (287020) | 108.0 |  |  |  | 108.0 | 108.1 | 108.8 | 114.4 | 105.1 | 107.2 | 103.9 | unvalued: set not in the sim |  |
| 150 | Stormshroud Armor (15056) | 88.7 |  |  | 9.4 | 98.1 | 98.9 | 98.7 | 107.1 | 105.7 | 100.1 | 98.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 156 | The Postmaster's Tunic (13388) | 91.0 |  |  | 12.8 | 103.8 | 97.9 | 104.0 | 104.5 | 100.5 | 103.4 | 102.8 | set partner |  |
| 202 | Magister's Robes (16688) | 66.9 |  |  | 20.2 | 87.0 | 81.4 | 87.2 | 86.8 | 85.3 | 86.1 | 85.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Wildheart Vest (16706) | 60.6 |  |  | 25.4 | 85.9 | 80.7 | 86.0 | 86.1 | 80.6 | 82.6 | 81.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Devout Robe (16690) | 59.0 |  |  | 20.2 | 79.2 | 73.6 | 79.3 | 79.5 | 76.4 | 77.4 | 76.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Dreadmist Robe (16700) | 52.3 |  |  | 20.2 | 72.4 | 68.7 | 72.6 | 74.9 | 69.0 | 70.6 | 69.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 242 | Dragonscale Breastplate (8367) | 64.2 |  |  |  | 64.2 | 62.2 | 64.3 | 65.5 | 54.7 | 60.4 | 61.0 | unvalued: unmodelled use |  |
| 296 | Twilight Cultist Robe (20407) | 9.7 |  |  |  | 9.7 | 9.7 | 9.7 | 9.4 | 7.7 | 8.6 | 8.5 | unvalued: set not in the sim |  |

## wrist (42 of 1963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 154.8 |  |  |  | 154.8 | 194.3 | 157.2 | 161.1 | 147.8 | 149.2 | 146.7 | top | yes |
| 2 | Astral Bindings (278300) | 129.0 |  |  |  | 129.0 | 133.3 | 131.6 | 132.7 | 129.8 | 127.2 | 124.0 | top |  |
| 3 | Vambraces of Echoing Stone (279494) | 126.0 |  |  |  | 126.0 | 121.9 | 126.2 | 127.4 | 121.7 | 125.6 | 125.5 | top |  |
| 4 | Battleborn Armbraces (12936) | 76.2 |  |  |  | 76.2 | 121.5 | 77.9 | 76.5 | 71.0 | 73.7 | 73.3 | top |  |
| 5 | Soulforge Bracers (226970) | 95.9 |  |  | 21.0 | 116.9 | 113.9 | 117.0 | 117.0 | 107.9 | 113.7 | 113.2 | top, guide |  |
| 6 | Bearclaw Bracers (278322) | 114.8 |  |  |  | 114.8 | 112.8 | 114.9 | 116.7 | 106.2 | 111.9 | 112.1 | top |  |
| 7 | Soulforge Wristguards (226985) | 90.9 |  |  | 21.0 | 111.8 | 110.0 | 112.4 | 115.5 | 105.5 | 106.1 | 104.6 | top, current |  |
| 8 | Vambraces of Bound Spirit (278445) | 102.7 |  |  |  | 102.7 | 103.4 | 103.8 | 113.1 | 103.3 | 95.0 | 91.7 | top |  |
| 9 | Dreamsap Wristguards (278542) | 70.4 |  |  |  | 70.4 | 112.8 | 72.2 | 71.0 | 67.4 | 69.9 | 69.0 | top |  |
| 10 | Spike Crested Bracers (280061) | 72.3 |  |  |  | 72.3 | 112.7 | 73.8 | 72.9 | 63.2 | 67.9 | 67.2 | top, guide |  |
| 11 | Gargantuan Wristguards (280010) | 74.8 |  |  |  | 74.8 | 110.1 | 76.2 | 75.5 | 65.2 | 70.2 | 69.5 | top, guide |  |
| 12 | Berserker Bracers (19578) | 104.7 |  |  |  | 104.7 | 103.7 | 105.0 | 107.2 | 95.4 | 101.4 | 100.0 | top |  |
| 13 | Stormroot Bindings (278213) | 103.9 |  |  |  | 103.9 | 100.2 | 104.1 | 105.0 | 97.0 | 103.2 | 103.0 | top |  |
| 14 | Slashclaw Bracers (13211) | 57.8 |  |  |  | 57.8 | 103.2 | 59.8 | 60.1 | 53.3 | 55.3 | 53.6 | top |  |
| 15 | Vigorsteel Vambraces (13951) | 85.8 |  |  |  | 85.8 | 98.9 | 86.6 | 88.7 | 76.2 | 80.7 | 79.2 | top, guide |  |
| 16 | Time-Forgotten Bindings (287041) | 53.5 |  |  |  | 53.5 | 98.2 | 55.2 | 54.9 | 46.9 | 50.1 | 49.5 | top |  |
| 17 | Kindred Bands (278499) | 92.6 |  |  |  | 92.6 | 91.3 | 93.3 | 97.2 | 89.1 | 89.3 | 85.8 | top |  |
| 18 | Lightforge Bracers (16722) | 74.3 |  |  | 20.2 | 94.4 | 93.0 | 94.6 | 95.8 | 87.1 | 90.8 | 89.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blackmist Armguards (12966) | 50.5 |  |  |  | 50.5 | 95.4 | 52.2 | 52.2 | 45.9 | 48.7 | 48.2 | top, guide |  |
| 20 | Deepwell Armguards (278657) | 92.2 |  |  |  | 92.2 | 89.7 | 92.3 | 92.8 | 82.2 | 87.6 | 87.0 | top |  |
| 21 | Snowdrift Bindings (278321) | 90.9 |  |  |  | 90.9 | 87.4 | 91.0 | 92.6 | 84.9 | 88.2 | 87.9 | top |  |
| 22 | Berserker Bracers (19580) | 90.0 |  |  |  | 90.0 | 89.1 | 90.3 | 92.2 | 82.2 | 87.3 | 86.1 | top |  |
| 23 | Warder's Wristguards (250583) | 83.8 |  |  |  | 83.8 | 84.2 | 84.9 | 92.1 | 85.7 | 78.2 | 75.4 | top, guide |  |
| 24 | Soulforge Bindings (226977) | 71.0 |  |  | 21.0 | 92.0 | 89.0 | 92.1 | 91.7 | 83.5 | 87.8 | 87.2 | top |  |
| 25 | Bracers of Valor (16735) | 78.5 |  |  | 9.3 | 87.7 | 86.9 | 88.1 | 91.3 | 81.3 | 83.1 | 81.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Vambraces of the Sadist (13400) | 89.3 |  |  |  | 89.3 | 88.1 | 89.3 | 90.5 | 83.1 | 87.0 | 87.2 | top |  |
| 27 | Bracers of Royal Authority (278549) | 89.2 |  |  |  | 89.2 | 87.1 | 89.2 | 89.7 | 78.9 | 85.8 | 85.7 | top |  |
| 28 | Blessed Plate Bracers (250590) | 67.8 |  |  | 21.1 | 89.0 | 87.7 | 89.0 | 89.2 | 81.6 | 86.6 | 86.5 | top, guide |  |
| 29 | Forest Stalker's Bracers (19587) | 82.9 |  |  |  | 82.9 | 83.1 | 83.5 | 88.3 | 81.9 | 82.9 | 80.1 | top |  |
| 30 | Justicar's Wristguards (250585) | 87.8 |  |  |  | 87.8 | 85.7 | 87.9 | 88.3 | 80.0 | 85.9 | 85.7 | top |  |
| 31 | Dryad's Wrist Bindings (19595) | 86.8 |  |  |  | 86.8 | 82.4 | 86.9 | 87.6 | 84.4 | 88.1 | 87.8 | top |  |
| 40 | Black Steel Bindings (22205) | 80.6 |  |  |  | 80.6 | 80.0 | 80.9 | 82.8 | 73.0 | 77.3 | 76.1 | guide |  |
| 43 | Bindings of Elements (16671) | 50.4 |  |  | 20.8 | 71.1 | 82.2 | 71.7 | 71.3 | 66.5 | 68.9 | 68.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Beaststalker's Bindings (16681) | 66.8 |  |  | 7.5 | 74.4 | 74.9 | 74.9 | 78.5 | 71.2 | 72.3 | 70.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Gordok Bracers of Power (18533) | 72.3 |  |  |  | 72.3 | 71.0 | 72.3 | 72.4 | 63.5 | 69.2 | 69.0 | guide |  |
| 63 | Imperial Plate Bracers (12425) | 55.5 |  |  | 13.5 | 69.0 | 68.0 | 69.0 | 69.4 | 61.6 | 65.9 | 65.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Shadowcraft Bracers (16710) | 55.3 |  |  | 7.5 | 62.8 | 63.3 | 63.3 | 67.1 | 61.8 | 62.0 | 59.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Iron-Wrought Cuffs (287023) | 59.0 |  |  |  | 59.0 | 59.8 | 60.1 | 66.8 | 61.3 | 52.6 | 49.8 | guide |  |
| 97 | Dreadmist Bracers (16703) | 39.2 |  |  | 20.2 | 59.3 | 56.4 | 59.4 | 60.1 | 57.4 | 58.5 | 58.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Wildheart Bracers (16714) | 26.4 |  |  | 25.4 | 51.7 | 49.6 | 51.8 | 51.0 | 51.2 | 51.3 | 50.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Bracers (16697) | 30.3 |  |  | 20.2 | 50.4 | 47.8 | 50.5 | 50.9 | 48.8 | 49.7 | 49.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Magister's Bindings (16683) | 18.0 |  |  | 20.2 | 38.1 | 36.4 | 38.2 | 39.0 | 37.8 | 37.9 | 37.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 2326 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 103.7 | 119.2 |  |  | 222.9 | 266.7 | 224.7 | 223.6 | 215.4 | 221.4 | 220.6 | top, current | yes |
| 2 | Force Imbued Gauntlets (18383) | 97.2 | 112.6 |  |  | 209.8 | 210.8 | 210.8 | 216.6 | 203.8 | 200.0 | 197.3 | top, guide |  |
| 3 | Justice Gauntlets (280925) | 158.2 |  |  | 11.4 | 169.6 | 211.3 | 171.5 | 170.4 | 155.4 | 164.4 | 163.3 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Justice Handguards (280938) | 162.9 |  |  | 25.3 | 188.1 | 184.4 | 189.0 | 193.5 | 179.8 | 180.9 | 178.4 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Justice Gauntlets (273909) | 144.8 |  |  |  | 144.8 | 182.3 | 146.5 | 145.4 | 131.8 | 140.1 | 139.0 | top |  |
| 6 | Suffocating Gauntlets (278418) | 164.4 |  |  |  | 164.4 | 161.5 | 167.7 | 180.3 | 171.8 | 129.4 | 124.6 | top |  |
| 7 | Great-Horn Gauntlets (278537) | 135.4 |  |  |  | 135.4 | 179.1 | 137.2 | 137.1 | 119.4 | 129.0 | 128.3 | top |  |
| 8 | Thunderwake Handguards (278510) | 137.1 |  |  |  | 137.1 | 178.3 | 139.0 | 138.5 | 127.6 | 134.1 | 132.9 | top |  |
| 9 | Huntmaster's Gauntlets (278277) | 175.0 |  |  |  | 175.0 | 171.2 | 175.4 | 177.8 | 162.4 | 171.0 | 169.0 | top |  |
| 10 | Fiery Plate Gauntlets (12631) | 53.2 | 121.2 |  |  | 174.4 | 173.5 | 174.4 | 173.7 | 164.6 | 170.0 | 170.2 | top |  |
| 11 | Grovekeeper Gauntlets (280991) | 159.2 |  |  |  | 159.2 | 164.0 | 162.3 | 164.8 | 161.1 | 157.4 | 153.5 | top, unvalued: set not in the sim |  |
| 12 | Soulforge Handguards (226990) | 132.3 |  |  | 21.0 | 153.3 | 152.4 | 154.6 | 163.6 | 154.6 | 145.1 | 140.9 | top, guide |  |
| 13 | Soulforge Gauntlets (226975) | 138.6 |  |  | 21.0 | 159.6 | 156.1 | 159.7 | 160.4 | 150.6 | 156.6 | 156.4 | top, guide |  |
| 14 | Voone's Vice Grips (13963) | 90.4 |  |  |  | 90.4 | 159.1 | 93.3 | 94.1 | 82.9 | 86.3 | 84.0 | top |  |
| 15 | Justice Handguards (273917) | 150.7 |  |  |  | 150.7 | 147.3 | 151.5 | 156.1 | 143.4 | 143.7 | 141.4 | top |  |
| 16 | Venomclasp Gauntlets (278938) | 151.7 |  |  |  | 151.7 | 149.0 | 151.8 | 153.5 | 138.5 | 146.5 | 146.5 | top |  |
| 17 | Raider Gauntlets (272095) | 147.1 |  |  |  | 147.1 | 145.6 | 147.5 | 150.5 | 133.9 | 142.3 | 140.5 | top |  |
| 18 | Heavy Thorium Gauntlets (279264) | 132.8 |  |  |  | 132.8 | 133.7 | 134.4 | 144.7 | 133.3 | 123.5 | 119.4 | top, guide |  |
| 19 | Stronghold Gauntlets (12639) | 131.4 |  |  |  | 131.4 | 131.5 | 132.1 | 139.8 | 128.1 | 123.7 | 121.4 | top, guide |  |
| 20 | Warder's Gloves (250553) | 126.4 |  |  |  | 126.4 | 126.8 | 128.0 | 137.8 | 127.6 | 118.2 | 114.3 | top, guide |  |
| 21 | Chillhowl's Dominion (279493) | 131.6 |  |  |  | 131.6 | 131.2 | 132.4 | 137.4 | 123.2 | 123.6 | 121.3 | top |  |
| 22 | Starbreaker Gauntlets (278496) | 134.6 |  |  |  | 134.6 | 131.7 | 134.7 | 137.3 | 125.8 | 132.5 | 132.9 | top |  |
| 23 | Gloves of Bitter Service (278464) | 90.9 |  |  |  | 90.9 | 136.6 | 93.8 | 101.3 | 96.3 | 87.0 | 83.6 | top |  |
| 24 | Justicar's Gloves (250555) | 134.6 |  |  |  | 134.6 | 131.5 | 134.7 | 135.2 | 122.8 | 131.8 | 131.5 | top |  |
| 25 | Heartflame Gauntlets (280028) | 133.2 |  |  |  | 133.2 | 129.9 | 133.3 | 132.5 | 125.8 | 130.9 | 130.5 | top |  |
| 32 | Justice Gloves (280931) | 117.2 |  |  | 6.7 | 123.9 | 119.5 | 124.1 | 123.6 | 110.9 | 116.8 | 115.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 35 | Gauntlets of Elements (16672) | 62.6 |  |  | 20.8 | 83.4 | 121.6 | 85.0 | 83.0 | 77.6 | 80.5 | 79.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Gauntlets of Valor (16737) | 103.7 |  |  | 9.3 | 113.0 | 112.0 | 113.6 | 117.7 | 106.5 | 107.2 | 105.2 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Sentinel's Gloves (250552) | 105.9 |  |  |  | 105.9 | 107.0 | 107.5 | 117.3 | 107.4 | 97.2 | 93.3 | guide |  |
| 43 | Blessed Plate Gauntlet (250588) | 95.3 |  |  | 21.1 | 116.5 | 114.5 | 116.5 | 117.2 | 105.5 | 112.3 | 112.0 | set partner |  |
| 45 | Stonegrip Gauntlets (13072) | 104.4 |  |  |  | 104.4 | 105.5 | 105.8 | 114.5 | 104.2 | 95.7 | 92.1 | guide |  |
| 46 | Soulforge Fists (226982) | 93.1 |  |  | 21.0 | 114.1 | 110.0 | 114.2 | 113.6 | 102.8 | 108.6 | 107.8 | set partner |  |
| 48 | Grovekeeper Grips (281003) | 112.5 |  |  |  | 112.5 | 107.3 | 112.7 | 113.9 | 107.4 | 112.0 | 111.4 | unvalued: set not in the sim |  |
| 52 | Deathbone Gauntlets (14622) | 94.2 |  |  | 7.9 | 102.1 | 102.4 | 103.5 | 111.6 | 102.7 | 92.3 | 88.4 | guide |  |
| 56 | Stormshroud Gloves (21278) | 53.8 |  |  | 9.4 | 63.2 | 109.0 | 64.9 | 64.2 | 62.7 | 63.2 | 63.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 60 | Bloodmail Gauntlets (14615) | 93.4 |  |  | 12.5 | 105.9 | 103.2 | 106.0 | 107.1 | 101.5 | 104.4 | 104.4 | set partner |  |
| 64 | Lightforge Gauntlets (16724) | 85.0 |  |  | 20.2 | 105.1 | 102.2 | 105.1 | 104.9 | 93.8 | 100.1 | 99.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Wraps (16705) | 41.5 |  |  | 20.2 | 61.7 | 104.7 | 63.5 | 63.0 | 58.6 | 59.7 | 58.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Imperial Plate Gauntlets (250589) | 81.3 |  |  | 13.5 | 94.9 | 93.5 | 94.9 | 95.4 | 83.8 | 90.1 | 89.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 100 | Beaststalker's Gloves (16676) | 78.3 |  |  | 7.5 | 85.8 | 84.2 | 86.3 | 89.3 | 81.2 | 82.5 | 79.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Shadowcraft Gloves (16712) | 75.2 |  |  | 7.5 | 82.7 | 81.6 | 83.2 | 87.1 | 80.1 | 81.9 | 79.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Savage Gladiator Grips (11730) | 80.8 |  |  |  | 80.8 | 78.9 | 81.2 | 83.6 | 75.1 | 77.4 | 75.6 | unvalued: set not in the sim |  |
| 170 | Magister's Gloves (16684) | 43.9 |  |  | 20.2 | 64.0 | 60.0 | 64.1 | 64.3 | 62.3 | 63.3 | 62.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Devout Gloves (16692) | 37.5 |  |  | 20.2 | 57.6 | 54.0 | 57.7 | 58.1 | 55.6 | 56.7 | 56.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Wildheart Gloves (16717) | 26.1 |  |  | 25.4 | 51.5 | 48.4 | 51.5 | 50.8 | 49.5 | 50.4 | 50.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 2160 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 173.6 |  |  |  | 173.6 | 217.5 | 176.2 | 181.1 | 165.8 | 166.8 | 163.9 | top | yes |
| 2 | Girdle of the Drowned (278424) | 152.9 |  |  |  | 152.9 | 194.5 | 154.7 | 153.5 | 140.2 | 148.8 | 147.6 | top |  |
| 3 | Soulforge Belt (226971) | 116.7 |  |  | 21.0 | 137.7 | 180.6 | 139.5 | 137.9 | 126.4 | 133.0 | 131.9 | top, guide |  |
| 4 | Waistband of Ala'ro (278320) | 133.8 |  |  |  | 133.8 | 175.0 | 135.7 | 135.3 | 125.0 | 131.2 | 130.1 | top |  |
| 5 | Shattering Star Girdle (278303) | 153.9 |  |  |  | 153.9 | 174.2 | 154.9 | 157.0 | 141.1 | 149.2 | 149.1 | top |  |
| 6 | Warbelt of the Wildlord (279497) | 156.9 |  |  |  | 156.9 | 153.4 | 157.4 | 161.4 | 148.9 | 155.6 | 153.6 | top |  |
| 7 | Winterhide Cinch (278616) | 153.7 |  |  |  | 153.7 | 156.0 | 155.9 | 153.7 | 149.9 | 154.8 | 151.2 | top |  |
| 8 | Brigam Girdle (13142) | 108.7 |  |  |  | 108.7 | 153.0 | 110.5 | 110.3 | 95.7 | 103.2 | 102.5 | top, guide |  |
| 9 | Redeemer's Waistcord (272405) | 147.3 |  |  |  | 147.3 | 144.4 | 147.5 | 150.2 | 135.1 | 142.5 | 142.7 | top |  |
| 10 | Vindicator's Belt (272404) | 149.1 |  |  |  | 149.1 | 145.6 | 149.2 | 149.8 | 136.7 | 146.9 | 146.7 | top, guide |  |
| 11 | Belt of Fallen Kingdoms (278513) | 134.1 |  |  |  | 134.1 | 135.4 | 135.7 | 148.9 | 137.3 | 124.1 | 119.3 | top |  |
| 12 | Soulforge Waistguard (226986) | 123.6 |  |  | 21.0 | 144.6 | 141.4 | 145.1 | 148.0 | 136.0 | 138.1 | 136.4 | top, current |  |
| 13 | Cord of Ancient Burden (278497) | 127.1 |  |  |  | 127.1 | 128.7 | 129.3 | 145.1 | 136.4 | 121.2 | 115.1 | top |  |
| 14 | Lightforge Belt (16723) | 100.7 |  |  | 20.2 | 120.8 | 140.5 | 121.8 | 120.6 | 111.4 | 116.8 | 115.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Warder's Waistguard (250573) | 128.2 |  |  |  | 128.2 | 128.1 | 129.7 | 138.6 | 129.5 | 121.5 | 117.9 | top, guide |  |
| 16 | Defiler's Plate Girdle (20204) | 118.6 |  |  | 11.4 | 130.0 | 128.2 | 130.1 | 131.3 | 121.0 | 127.1 | 127.4 | top |  |
| 17 | Rainbow Girdle (13384) | 128.6 |  |  |  | 128.6 | 126.1 | 128.9 | 130.9 | 118.7 | 125.7 | 124.2 | top |  |
| 18 | Wildkeeper's Cord (278204) | 63.0 |  |  |  | 63.0 | 129.8 | 65.7 | 65.2 | 58.1 | 59.8 | 58.5 | top |  |
| 19 | Marksman's Girdle (22232) | 81.5 |  |  |  | 81.5 | 129.4 | 83.9 | 86.3 | 79.2 | 79.6 | 75.7 | top |  |
| 20 | Belt of Valor (16736) | 109.9 |  |  | 9.3 | 119.2 | 119.3 | 120.2 | 127.1 | 116.6 | 113.2 | 110.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Justicar's Waistguard (250575) | 126.1 |  |  |  | 126.1 | 123.1 | 126.3 | 127.1 | 114.9 | 123.4 | 123.2 | top, guide |  |
| 22 | Webwoven Sash (278659) | 85.2 |  |  |  | 85.2 | 126.7 | 87.1 | 87.5 | 80.4 | 84.7 | 84.2 | top |  |
| 23 | Soulforge Cord (226978) | 104.7 |  |  | 21.0 | 125.7 | 121.7 | 125.8 | 125.9 | 115.8 | 120.7 | 120.2 | top |  |
| 24 | Belt of Endless Marches (278256) | 116.1 |  |  |  | 116.1 | 115.3 | 117.0 | 123.0 | 111.6 | 112.7 | 108.3 | top |  |
| 25 | Handcrafted Mastersmith Girdle (13502) | 119.7 |  |  |  | 119.7 | 119.5 | 120.0 | 121.7 | 106.0 | 113.2 | 111.3 | top |  |
| 26 | Starcaller Cord (279489) | 118.3 |  |  |  | 118.3 | 113.9 | 118.5 | 120.2 | 111.2 | 116.9 | 115.9 | top |  |
| 27 | Grovemender's Cinch (278392) | 119.2 |  |  |  | 119.2 | 114.8 | 119.3 | 120.1 | 115.0 | 118.0 | 117.7 | top |  |
| 28 | Belt of the Archmage (18405) | 117.1 |  |  |  | 117.1 | 112.1 | 117.3 | 118.8 | 117.3 | 119.4 | 119.3 | top |  |
| 29 | Blessed Plate Belt (250592) | 96.1 |  |  | 21.1 | 117.2 | 115.3 | 117.3 | 117.2 | 107.9 | 114.8 | 114.6 | set partner |  |
| 33 | Sentinel's Waistguard (250572) | 101.3 |  |  |  | 101.3 | 102.1 | 102.7 | 111.7 | 102.9 | 93.9 | 90.5 | guide |  |
| 38 | Officer's Waistguard (250571) | 106.2 |  |  |  | 106.2 | 105.4 | 106.6 | 109.4 | 96.8 | 102.3 | 100.7 | guide |  |
| 43 | Deathbone Girdle (14620) | 89.4 |  |  | 7.9 | 97.3 | 97.3 | 98.6 | 106.0 | 97.5 | 88.2 | 84.7 | guide |  |
| 45 | Bloodmail Belt (14614) | 89.9 |  |  | 12.5 | 102.4 | 100.9 | 102.8 | 105.8 | 97.6 | 100.2 | 98.0 | set partner |  |
| 63 | Goregasher Support (275623) | 93.6 |  |  |  | 93.6 | 91.8 | 93.7 | 94.9 | 81.7 | 88.7 | 88.5 | guide |  |
| 69 | Clutchlord's Support (275626) | 91.6 |  |  |  | 91.6 | 89.8 | 91.6 | 93.2 | 78.8 | 85.6 | 85.4 | guide |  |
| 85 | Imperial Plate Belt (12424) | 72.7 |  |  | 13.5 | 86.2 | 84.9 | 86.2 | 86.8 | 76.7 | 82.3 | 82.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 90 | Shadowcraft Belt (16713) | 73.7 |  |  | 7.5 | 81.2 | 80.1 | 81.7 | 85.6 | 78.9 | 80.6 | 78.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Beaststalker's Belt (16680) | 69.6 |  |  | 7.5 | 77.1 | 75.1 | 77.5 | 79.3 | 73.2 | 75.0 | 73.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Dreadmist Belt (16702) | 53.2 |  |  | 20.2 | 73.4 | 69.7 | 73.5 | 74.4 | 71.7 | 73.3 | 72.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Cord of Elements (16673) | 50.6 |  |  | 20.8 | 71.3 | 68.7 | 71.4 | 71.6 | 67.2 | 69.6 | 68.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Wildheart Belt (16716) | 42.3 |  |  | 25.4 | 67.7 | 63.9 | 67.8 | 67.8 | 65.0 | 65.9 | 65.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Magister's Belt (16685) | 40.7 |  |  | 20.2 | 60.8 | 57.6 | 60.9 | 61.0 | 60.5 | 60.7 | 59.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Devout Belt (16696) | 27.4 |  |  | 20.2 | 47.6 | 44.0 | 47.7 | 47.1 | 47.4 | 46.8 | 46.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (49 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 190.5 |  |  | 25.3 | 215.7 | 272.1 | 219.1 | 223.1 | 204.8 | 203.6 | 199.5 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Titanic Leggings (22385) | 165.9 |  |  |  | 165.9 | 256.6 | 169.3 | 165.9 | 152.5 | 161.6 | 160.6 | top |  |
| 3 | Outrider's Plate Legguards (22651) | 209.8 |  |  |  | 209.8 | 252.4 | 211.6 | 212.7 | 190.3 | 202.5 | 202.1 | top |  |
| 4 | Outrider's Chain Leggings (22673) | 191.6 |  |  |  | 191.6 | 238.8 | 194.5 | 201.9 | 186.6 | 188.5 | 182.8 | top |  |
| 5 | Undertow Legplates (278932) | 236.6 |  |  |  | 236.6 | 231.4 | 236.7 | 236.2 | 223.9 | 235.2 | 235.0 | top | yes |
| 6 | Soulforge Legguards (226988) | 203.5 |  |  | 21.0 | 224.5 | 221.7 | 225.9 | 236.1 | 216.8 | 224.4 | 220.4 | top, current |  |
| 7 | Justice Legguards (273916) | 176.6 |  |  |  | 176.6 | 228.7 | 179.8 | 183.9 | 167.2 | 165.2 | 161.2 | top |  |
| 8 | Greatbear Legguards (278958) | 217.1 |  |  |  | 217.1 | 222.7 | 220.9 | 228.6 | 220.8 | 214.4 | 207.7 | top |  |
| 9 | Legguards of the Last Stand (278267) | 213.9 |  |  |  | 213.9 | 209.4 | 216.7 | 228.2 | 213.0 | 187.8 | 182.3 | top |  |
| 10 | Overgrowth Leggings (279516) | 182.9 |  |  |  | 182.9 | 222.2 | 184.9 | 184.5 | 170.1 | 178.8 | 177.3 | top |  |
| 11 | Talusguard Legplates (278920) | 204.1 |  |  |  | 204.1 | 202.3 | 206.5 | 217.7 | 199.2 | 178.4 | 173.9 | top |  |
| 12 | Justice Leggings (280927) | 203.7 |  |  | 11.4 | 215.1 | 209.5 | 215.3 | 216.2 | 198.7 | 208.5 | 208.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Pristine Scorpid Leggings (252606) | 211.1 |  |  |  | 211.1 | 205.9 | 211.2 | 211.8 | 203.7 | 214.2 | 214.4 | top |  |
| 14 | Azerothium Legplates (279265) | 204.2 |  |  |  | 204.2 | 202.5 | 204.9 | 210.1 | 184.9 | 195.9 | 192.8 | top, guide |  |
| 15 | Handcrafted Mastersmith Leggings (13498) | 196.6 |  |  |  | 196.6 | 199.9 | 198.6 | 192.1 | 178.7 | 192.5 | 190.8 | top |  |
| 16 | Legplates of Vigilance (22328) | 148.2 |  |  |  | 148.2 | 196.5 | 152.0 | 163.6 | 148.0 | 133.9 | 128.0 | top, guide |  |
| 17 | Legplates of Valor (16732) | 176.4 |  |  | 9.3 | 185.7 | 184.1 | 186.0 | 191.7 | 169.9 | 192.8 | 190.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Justice Leggings (273908) | 191.2 |  |  |  | 191.2 | 186.1 | 191.4 | 192.4 | 176.1 | 185.2 | 184.8 | top |  |
| 19 | Justice Legplates (280933) | 183.6 |  |  | 6.7 | 190.3 | 184.4 | 190.5 | 191.1 | 173.6 | 182.2 | 181.6 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Enriched Thorium Leggings (250596) | 177.5 |  |  |  | 177.5 | 176.4 | 178.9 | 187.6 | 168.7 | 166.4 | 162.9 | top, guide |  |
| 21 | Soulforge Legplates (226972) | 165.3 |  |  | 21.0 | 186.3 | 181.2 | 186.4 | 186.0 | 168.9 | 179.0 | 178.0 | top |  |
| 22 | Magically Fortified Legguards (284261) | 178.0 |  |  |  | 178.0 | 175.9 | 179.0 | 185.5 | 165.7 | 168.2 | 165.7 | top, guide |  |
| 23 | Outrider's Leather Pants (22740) | 171.6 |  |  |  | 171.6 | 171.3 | 172.7 | 182.0 | 167.1 | 169.2 | 165.3 | top |  |
| 27 | Ironfeather Leggings (252486) | 166.0 |  |  |  | 166.0 | 159.7 | 166.3 | 166.3 | 165.0 | 169.8 | 169.5 | top |  |
| 28 | Blessed Plate Leggings (250591) | 147.2 |  |  | 21.1 | 168.4 | 165.3 | 168.5 | 169.5 | 151.6 | 162.0 | 161.6 | set partner |  |
| 29 | Lightforge Legplates (16728) | 144.3 |  |  | 20.2 | 164.5 | 162.2 | 164.8 | 166.6 | 149.9 | 157.5 | 155.5 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Enchanted Thorium Leggings (12619) | 152.1 |  |  |  | 152.1 | 151.7 | 153.2 | 160.7 | 143.3 | 141.7 | 138.8 | guide |  |
| 43 | Warmaster Legguards (12935) | 139.4 |  |  |  | 139.4 | 141.6 | 140.8 | 157.5 | 139.0 | 132.6 | 126.5 | guide |  |
| 44 | Legplates of the Eternal Guardian (11927) | 137.6 |  |  |  | 137.6 | 139.5 | 141.9 | 157.1 | 154.1 | 97.9 | 90.1 | guide |  |
| 45 | Grovekeeper Leggings (280989) | 142.6 |  |  |  | 142.6 | 142.9 | 144.3 | 157.0 | 146.3 | 138.5 | 133.7 | unvalued: set not in the sim |  |
| 47 | Soulforge Leggings (226980) | 135.1 |  |  | 21.0 | 156.1 | 150.9 | 156.3 | 155.4 | 138.9 | 147.4 | 146.3 | set partner |  |
| 53 | Wraithplate Leggings (18690) | 143.8 |  |  |  | 143.8 | 144.9 | 144.6 | 151.7 | 131.9 | 129.9 | 126.5 | guide |  |
| 54 | Deathbone Legguards (14623) | 130.8 |  |  | 7.9 | 138.7 | 139.0 | 140.5 | 151.1 | 138.1 | 125.2 | 120.1 | guide |  |
| 69 | Imperial Plate Leggings (12429) | 121.8 |  |  | 13.5 | 135.3 | 133.3 | 135.4 | 136.1 | 118.8 | 128.3 | 128.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 74 | Savage Gladiator Leggings (11728) | 129.0 |  |  |  | 129.0 | 128.3 | 129.6 | 134.8 | 120.3 | 125.1 | 122.3 | unvalued: set not in the sim |  |
| 75 | Bloodmail Legguards (14612) | 118.2 |  |  | 12.5 | 130.7 | 128.1 | 131.2 | 134.1 | 122.6 | 126.6 | 124.2 | set partner |  |
| 79 | Beaststalker's Pants (16678) | 117.9 |  |  | 7.5 | 125.4 | 124.5 | 126.3 | 130.9 | 120.7 | 122.1 | 117.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Grovekeeper Kilt (280995) | 125.2 |  |  |  | 125.2 | 121.8 | 125.8 | 130.7 | 120.5 | 123.3 | 120.6 | unvalued: set not in the sim |  |
| 81 | Grovekeeper Trousers (281001) | 128.6 |  |  |  | 128.6 | 121.4 | 128.8 | 130.3 | 121.7 | 126.9 | 126.2 | unvalued: set not in the sim |  |
| 85 | Defias Enforcer's Legguards (276746) | 80.3 |  |  |  | 80.3 | 126.1 | 82.6 | 85.9 | 79.5 | 80.8 | 78.2 | unvalued: set not in the sim |  |
| 93 | Krol'dok Warplate Legplates (287013) | 113.7 |  |  |  | 113.7 | 113.9 | 114.8 | 122.4 | 109.1 | 104.5 | 101.6 | guide: set not in the sim |  |
| 97 | Magister's Leggings (16687) | 63.2 |  |  | 20.2 | 83.4 | 119.9 | 85.0 | 84.3 | 80.2 | 81.9 | 81.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Kilt of Elements (16668) | 96.9 |  |  | 20.8 | 117.7 | 113.1 | 117.8 | 117.8 | 109.7 | 115.1 | 114.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Shadowcraft Pants (16709) | 100.5 |  |  | 7.5 | 108.0 | 107.5 | 108.9 | 115.2 | 105.0 | 106.0 | 102.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Wildheart Kilt (16719) | 86.7 |  |  | 25.4 | 112.0 | 106.9 | 112.1 | 113.0 | 106.6 | 110.6 | 110.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Stormshroud Pants (15057) | 85.5 |  |  | 9.4 | 94.9 | 95.8 | 95.5 | 104.1 | 103.2 | 97.3 | 95.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 160 | Dreadmist Leggings (16699) | 74.8 |  |  | 20.2 | 95.0 | 89.3 | 95.1 | 96.1 | 91.2 | 94.0 | 93.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | The Postmaster's Trousers (13389) | 72.9 |  |  | 12.8 | 85.7 | 80.0 | 85.8 | 86.2 | 83.0 | 85.0 | 84.3 | set partner |  |
| 201 | Devout Skirt (16694) | 57.4 |  |  | 20.2 | 77.6 | 72.3 | 77.7 | 78.3 | 74.5 | 76.3 | 75.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 2202 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 202.8 |  |  | 25.3 | 228.1 | 229.2 | 230.4 | 229.7 | 217.3 | 220.8 | 217.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Earthshaker Sabatons (278961) | 199.4 |  |  |  | 199.4 | 201.5 | 201.4 | 196.4 | 181.4 | 195.4 | 194.3 | top |  |
| 3 | Justice Sabatons (273919) | 187.0 |  |  |  | 187.0 | 188.0 | 189.2 | 189.1 | 177.6 | 180.2 | 176.8 | top |  |
| 4 | Justice Greaves (280926) | 176.2 |  |  | 11.4 | 187.6 | 183.4 | 187.7 | 188.4 | 175.5 | 184.1 | 183.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Depleted Thorium Sabatons (279263) | 184.4 |  |  |  | 184.4 | 180.1 | 184.5 | 185.9 | 166.8 | 179.3 | 179.0 | top, current |  |
| 6 | Broodweaver's Sabatons (279496) | 168.1 |  |  |  | 168.1 | 163.3 | 168.2 | 167.7 | 150.9 | 161.1 | 160.1 | top |  |
| 7 | Boots of Emerald Lightning (278444) | 122.1 |  |  |  | 122.1 | 167.0 | 124.5 | 127.6 | 116.0 | 117.5 | 113.1 | top |  |
| 8 | Soulforge Sabatons (226991) | 137.8 |  |  | 21.0 | 158.8 | 155.6 | 159.4 | 162.9 | 146.4 | 149.9 | 148.2 | top, guide |  |
| 9 | Justice Greaves (273911) | 160.9 |  |  |  | 160.9 | 157.2 | 161.0 | 161.6 | 149.8 | 157.6 | 157.4 | top |  |
| 10 | Soulforge Warboots (226974) | 139.1 |  |  | 21.0 | 160.1 | 156.4 | 160.2 | 160.4 | 146.4 | 155.0 | 154.3 | top, guide |  |
| 11 | Pulsewalker Boots (278919) | 149.5 |  |  |  | 149.5 | 149.7 | 150.3 | 157.3 | 144.9 | 146.9 | 143.5 | top |  |
| 12 | Summitrider Footpads (278274) | 77.3 |  |  |  | 77.3 | 156.3 | 80.5 | 79.5 | 70.7 | 73.2 | 71.8 | top |  |
| 13 | Justice Treads (280932) | 145.4 |  |  | 6.7 | 152.1 | 149.2 | 152.3 | 153.6 | 139.7 | 146.1 | 145.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 14 | Furbolg Berserker's Boots (287033) | 148.2 |  |  |  | 148.2 | 152.0 | 150.2 | 142.5 | 135.9 | 146.3 | 144.6 | top |  |
| 15 | Bloodmail Boots (14616) | 90.6 |  |  | 12.5 | 103.1 | 147.6 | 105.1 | 105.4 | 96.7 | 99.7 | 97.6 | top |  |
| 16 | Monolith Sabatons (278439) | 137.1 |  |  |  | 137.1 | 137.5 | 138.4 | 147.1 | 133.7 | 127.7 | 124.1 | top |  |
| 17 | Rootbreaker Boots (278214) | 143.2 |  |  |  | 143.2 | 142.4 | 143.7 | 146.8 | 129.4 | 137.1 | 134.9 | top |  |
| 18 | Grovekeeper Stompers (281002) | 99.8 |  |  |  | 99.8 | 140.8 | 101.6 | 101.4 | 94.1 | 98.0 | 97.1 | top, unvalued: set not in the sim |  |
| 19 | Defiler's Plate Greaves (20208) | 124.9 |  |  | 11.4 | 136.4 | 135.8 | 136.8 | 139.4 | 124.1 | 130.8 | 128.7 | top |  |
| 20 | Stillwater Striders (278930) | 130.6 |  |  |  | 130.6 | 130.7 | 131.5 | 138.9 | 130.0 | 130.2 | 126.9 | top |  |
| 21 | Warder's Sabatons (250563) | 128.2 |  |  |  | 128.2 | 128.1 | 129.6 | 137.4 | 127.1 | 121.0 | 117.7 | top, guide |  |
| 22 | Froststride Sabatons (278316) | 134.4 |  |  |  | 134.4 | 130.3 | 134.5 | 134.8 | 118.4 | 126.5 | 125.6 | top |  |
| 23 | Grovekeeper Treads (280990) | 97.3 |  |  |  | 97.3 | 133.9 | 99.9 | 107.6 | 100.2 | 92.9 | 90.0 | top, unvalued: set not in the sim |  |
| 24 | Fallen Grove Sabatons (278253) | 132.7 |  |  |  | 132.7 | 129.1 | 132.8 | 133.7 | 115.3 | 125.0 | 124.5 | top |  |
| 25 | Justice Treads (273915) | 132.1 |  |  |  | 132.1 | 129.6 | 132.2 | 133.4 | 121.1 | 126.7 | 126.4 | top |  |
| 28 | Foreststalker Treads (278480) | 124.7 |  |  |  | 124.7 | 124.1 | 125.4 | 132.1 | 122.5 | 123.7 | 121.4 | top |  |
| 29 | Boots of Valor (16734) | 117.3 |  |  | 9.3 | 126.6 | 125.6 | 127.1 | 130.9 | 115.1 | 119.4 | 117.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Snowrunners (278656) | 129.7 |  |  |  | 129.7 | 125.0 | 129.9 | 130.5 | 120.0 | 126.8 | 126.1 | top |  |
| 33 | Master Cannoneer Boots (13381) | 121.9 |  |  |  | 121.9 | 118.9 | 123.2 | 127.0 | 114.1 | 101.9 | 100.5 | guide |  |
| 36 | Lightforge Boots (16725) | 101.9 |  |  | 20.2 | 122.0 | 119.5 | 122.1 | 123.0 | 107.6 | 115.5 | 115.2 | guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Soulforge Treads (226983) | 101.6 |  |  | 21.0 | 122.6 | 118.4 | 122.7 | 122.1 | 109.4 | 115.8 | 114.9 | set partner |  |
| 40 | Sapphiron's Scale Boots (13070) | 117.6 |  |  |  | 117.6 | 116.6 | 117.9 | 120.3 | 105.4 | 112.2 | 110.6 | guide |  |
| 47 | Grovekeeper Sandals (280996) | 108.6 |  |  |  | 108.6 | 107.3 | 109.3 | 114.9 | 105.8 | 107.3 | 104.1 | unvalued: set not in the sim |  |
| 48 | Boots of Elements (16670) | 91.8 |  |  | 20.8 | 112.5 | 110.4 | 112.9 | 114.1 | 107.2 | 111.3 | 109.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Entrenching Boots (22270) | 110.5 |  |  |  | 110.5 | 108.3 | 111.0 | 113.1 | 102.9 | 104.9 | 103.4 | guide |  |
| 51 | Blessed Plate Boots (250587) | 91.6 |  |  | 21.1 | 112.7 | 111.1 | 112.8 | 112.7 | 102.4 | 109.2 | 109.0 | set partner |  |
| 55 | Deathbone Sabatons (14621) | 94.0 |  |  | 7.9 | 101.9 | 102.1 | 103.3 | 110.7 | 102.3 | 91.7 | 87.6 | guide |  |
| 61 | Beaststalker's Boots (16675) | 94.0 |  |  | 7.5 | 101.5 | 102.0 | 102.2 | 106.7 | 96.8 | 98.3 | 94.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Savage Gladiator Greaves (11731) | 99.1 |  |  |  | 99.1 | 98.8 | 99.6 | 103.7 | 92.7 | 96.3 | 93.9 | unvalued: set not in the sim |  |
| 70 | Shadowcraft Boots (16711) | 80.8 |  |  | 7.5 | 88.3 | 103.0 | 89.5 | 94.2 | 86.6 | 87.0 | 83.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Imperial Plate Boots (12426) | 88.6 |  |  | 13.5 | 102.1 | 100.7 | 102.2 | 102.5 | 89.9 | 96.8 | 96.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 107 | Dreadmist Sandals (16704) | 66.5 |  |  | 20.2 | 86.7 | 82.8 | 86.8 | 88.5 | 82.5 | 85.5 | 85.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | The Postmaster's Treads (13391) | 62.1 |  |  | 12.8 | 74.9 | 70.8 | 75.1 | 76.0 | 71.9 | 73.8 | 73.4 | set partner |  |
| 173 | Wildheart Boots (16715) | 46.0 |  |  | 25.4 | 71.4 | 67.8 | 71.5 | 71.9 | 67.2 | 69.3 | 69.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Boots (16682) | 48.7 |  |  | 20.2 | 68.9 | 64.7 | 69.0 | 69.1 | 67.1 | 68.4 | 67.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Defias Enforcer's Prowlers (287021) | 57.6 |  |  |  | 57.6 | 55.8 | 57.7 | 59.4 | 52.0 | 55.4 | 55.4 | unvalued: set not in the sim |  |
| 206 | Devout Sandals (16691) | 37.1 |  |  | 20.2 | 57.3 | 53.7 | 57.3 | 57.8 | 54.9 | 56.1 | 55.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Stormcloth Boots (10039) | 48.1 |  |  |  | 48.1 | 46.5 | 48.2 | 49.3 | 44.9 | 47.6 | 47.6 | unvalued: set not in the sim |  |

## finger (41 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ring of Violet Diamonds (278921) | 149.5 |  |  |  | 149.5 | 151.9 | 151.5 | 145.6 | 147.7 | 155.7 | 154.4 | top | yes |
| 2 | Gloomrunner's Ring (278426) | 67.7 |  |  |  | 67.7 | 136.8 | 70.7 | 72.9 | 67.0 | 67.2 | 64.5 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 81.2 |  |  |  | 81.2 | 133.9 | 83.4 | 83.7 | 78.0 | 81.7 | 81.1 | top |  |
| 4 | Band of the Better Half (284716) | 128.7 |  |  |  | 128.7 | 133.2 | 131.1 | 124.8 | 125.1 | 132.4 | 130.9 | top, unvalued: set not in the sim | yes |
| 5 | Warden's Signet of Vigilance (275984) | 118.3 |  |  |  | 118.3 | 123.9 | 121.4 | 123.6 | 123.6 | 116.9 | 113.0 | top, guide |  |
| 6 | Watcher's Signet of Vigilance (275980) | 114.5 |  |  |  | 114.5 | 120.4 | 117.6 | 119.7 | 120.2 | 113.3 | 109.4 | top |  |
| 7 | Tracker's Signet of Vigilance (275975) | 109.1 |  |  |  | 109.1 | 114.9 | 112.1 | 113.1 | 113.9 | 108.4 | 104.8 | top |  |
| 8 | Don Julio's Band (19325) | 66.0 |  |  |  | 66.0 | 110.7 | 67.8 | 68.7 | 66.6 | 67.1 | 67.1 | top, current |  |
| 9 | Warden's Signet of Brilliance (275982) | 103.3 |  |  |  | 103.3 | 100.1 | 103.4 | 106.1 | 103.1 | 106.1 | 106.5 | top, guide |  |
| 10 | Initiate's Signet of Vigilance (275971) | 100.0 |  |  |  | 100.0 | 105.8 | 102.8 | 102.5 | 104.3 | 99.9 | 96.5 | top |  |
| 11 | Rune Band of Wizardry (22339) | 61.4 |  |  |  | 61.4 | 105.6 | 63.2 | 62.8 | 59.7 | 62.4 | 61.9 | top, guide |  |
| 12 | Cutthroat's Signet (272408) | 55.7 |  |  |  | 55.7 | 102.2 | 57.9 | 60.4 | 56.1 | 55.7 | 53.1 | top, current |  |
| 13 | Purified Loop (278927) | 93.1 |  |  |  | 93.1 | 90.8 | 94.1 | 100.4 | 98.5 | 92.7 | 90.5 | top |  |
| 14 | Warden's Signet of Ferocity (275981) | 53.5 |  |  |  | 53.5 | 97.8 | 55.3 | 55.7 | 50.9 | 53.0 | 52.6 | top, guide |  |
| 15 | Watcher's Signet of Brilliance (275977) | 93.6 |  |  |  | 93.6 | 90.8 | 93.7 | 96.1 | 93.9 | 96.3 | 96.7 | top |  |
| 16 | Watcher's Signet of Ferocity (275976) | 49.6 |  |  |  | 49.6 | 94.0 | 51.3 | 51.6 | 47.1 | 49.1 | 48.6 | top |  |
| 17 | Tracker's Signet of Ferocity (275972) | 42.7 |  |  |  | 42.7 | 87.5 | 44.5 | 44.5 | 40.6 | 42.3 | 41.8 | top |  |
| 18 | Don Mauricio's Band of Domination (22433) | 81.7 |  |  |  | 81.7 | 79.4 | 81.8 | 84.2 | 82.1 | 83.9 | 84.4 | top, guide |  |
| 19 | Initiate's Signet of Ferocity (275968) | 38.8 |  |  |  | 38.8 | 83.7 | 40.5 | 40.4 | 36.9 | 38.3 | 37.9 | top |  |
| 20 | Channeler's Ring (272406) | 38.1 |  |  |  | 38.1 | 81.8 | 39.9 | 37.9 | 39.0 | 38.9 | 38.0 | top |  |
| 21 | Ring of Feral Hunger (279512) | 79.8 |  |  |  | 79.8 | 75.8 | 80.0 | 81.3 | 78.3 | 81.5 | 81.3 | top |  |
| 22 | Venomvessel Ring (280015) | 31.2 |  |  |  | 31.2 | 80.3 | 33.1 | 32.9 | 29.0 | 30.2 | 29.7 | top, guide |  |
| 23 | Dragonslayer's Signet (18403) | 76.2 |  |  |  | 76.2 | 72.4 | 76.4 | 78.7 | 77.5 | 78.3 | 78.8 | top |  |
| 25 | Tracker's Signet of Brilliance (275973) | 75.0 |  |  |  | 75.0 | 72.9 | 75.1 | 77.2 | 75.8 | 77.3 | 77.7 | top |  |
| 26 | Nordrassil's Ward (279518) | 67.1 |  |  |  | 67.1 | 67.4 | 68.3 | 76.9 | 72.0 | 63.1 | 60.6 | top |  |
| 27 | Blackstone Ring (17713) | 31.3 |  |  |  | 31.3 | 76.5 | 33.0 | 32.4 | 30.2 | 31.2 | 30.7 | guide |  |
| 28 | Nighthunt Signet (278547) | 71.0 |  |  |  | 71.0 | 69.0 | 71.4 | 74.9 | 71.9 | 72.9 | 71.2 | top |  |
| 29 | Ring of Root and Star (278506) | 65.2 |  |  |  | 65.2 | 64.9 | 66.0 | 72.7 | 68.5 | 64.1 | 61.9 | top |  |
| 30 | Ring of Last Light (278311) | 69.4 |  |  |  | 69.4 | 67.5 | 69.5 | 71.9 | 70.0 | 71.6 | 72.2 | top |  |
| 31 | Initiate's Signet of Brilliance (275969) | 65.3 |  |  |  | 65.3 | 63.6 | 65.4 | 67.2 | 66.5 | 67.5 | 67.9 | top |  |
| 33 | The Postmaster's Seal (13392) | 50.2 |  |  | 12.8 | 63.0 | 59.8 | 63.1 | 63.8 | 61.8 | 64.1 | 64.0 | top |  |
| 37 | Blood of the Martyr (17045) | 55.5 |  |  |  | 55.5 | 52.3 | 55.6 | 56.5 | 54.2 | 56.0 | 55.7 | guide |  |
| 44 | Ring of Awareness (272409) | 44.6 |  |  |  | 44.6 | 45.6 | 45.9 | 54.6 | 54.1 | 41.9 | 39.1 | guide |  |
| 48 | Drakeclaw Band of the Monkey (10795, suffix 609) | 45.7 |  |  |  | 45.7 | 46.6 | 46.6 | 53.0 | 50.5 | 44.3 | 41.5 | guide |  |
| 52 | Band of Flesh (13373) | 49.3 |  |  |  | 49.3 | 48.0 | 49.5 | 52.0 | 45.8 | 48.2 | 47.8 | guide |  |
| 53 | Band of the Steadfast Hero (22331) | 43.6 |  |  |  | 43.6 | 44.0 | 44.6 | 51.9 | 50.3 | 41.3 | 39.1 | guide |  |
| 54 | Ezra's Seal of Authenticity (276396) | 43.3 |  |  |  | 43.3 | 43.5 | 44.1 | 51.6 | 48.4 | 42.8 | 40.8 | guide |  |
| 67 | Ouroboros Ring (260216) | 45.4 |  |  |  | 45.4 | 44.2 | 45.4 | 46.8 | 40.6 | 43.7 | 43.7 | guide |  |
| 72 | Signet of the Soulless Rider (284102) | 23.9 |  |  |  | 23.9 | 45.5 | 24.7 | 24.2 | 23.9 | 25.1 | 25.0 | unvalued: set not in the sim |  |
| 94 | Naglering (11669) | 34.0 | -1.5 |  |  | 32.5 | 33.0 | 33.2 | 38.3 | 35.5 | 29.5 | 27.9 | guide |  |
| 158 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 199.9 |  |  | 199.9 | 199.9 | 199.9 | 199.9 | 199.9 | 199.9 | 199.9 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 30.4 | 118.6 |  |  | 148.9 | 148.6 | 149.0 | 150.0 | 151.4 | 150.6 | 151.0 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 78.4 | 49.8 |  |  | 128.2 | 133.9 | 130.4 | 123.3 | 126.6 | 130.9 | 129.3 | top, current | yes |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 92.5 |  |  | 92.5 | 92.5 | 92.5 | 92.5 | 92.5 | 92.5 | 92.5 | top |  |
| 5 | Prism of Duality (278304) | 11.7 |  |  |  | 11.7 | 67.0 | 13.7 | 12.0 | 11.5 | 11.6 | 11.0 | top |  |
| 6 | Everlook Pathcarver (274759) | 0.0 | 62.8 |  |  | 62.8 | 62.8 | 62.8 | 63.1 | 63.1 | 62.8 | 62.9 | top |  |
| 7 | Flamebreak Talisman (280071) | 9.3 | 50.9 |  |  | 60.2 | 58.4 | 60.2 | 61.3 | 60.3 | 61.9 | 63.0 | top |  |
| 8 | Onyxia Blood Talisman (18406) | 39.0 |  |  |  | 39.0 | 40.0 | 40.7 | 54.9 | 58.4 | 37.7 | 34.4 | top |  |
| 9 | Weakness Analyzer (272438) | 53.5 | 2.4 |  |  | 55.9 | 53.9 | 55.9 | 56.2 | 55.5 | 58.1 | 58.1 | top |  |
| 10 | Smolderweb's Eye (13213) | 9.7 |  |  |  | 9.7 | 55.9 | 11.4 | 10.1 | 9.7 | 9.7 | 9.2 | top, guide |  |
| 11 | Briarwood Reed (12930) | 44.6 |  |  |  | 44.6 | 43.0 | 44.6 | 44.8 | 44.3 | 46.4 | 46.4 | top, guide |  |
| 12 | Seed of Eternity (278208) | 35.4 |  |  |  | 35.4 | 37.0 | 36.8 | 46.2 | 46.2 | 31.7 | 28.5 | top |  |
| 13 | Rune of the Guard Captain (19120) | 14.1 |  |  |  | 14.1 | 46.1 | 15.3 | 14.3 | 14.1 | 14.4 | 14.0 | top |  |
| 14 | Golden Banana (270226) | 0.0 | 44.4 |  |  | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | top |  |
| 15 | Heart of Wyrmthalak (22321) | 7.1 | 35.1 |  |  | 42.2 | 40.8 | 42.2 | 43.0 | 42.3 | 43.5 | 44.4 | top, guide |  |
| 16 | Jewel of the Guard Captain (270225) | 39.0 |  |  |  | 39.0 | 37.9 | 39.0 | 39.6 | 40.0 | 40.8 | 41.0 | top |  |
| 17 | Defender's Grip Stabilizer (272440) | 21.8 |  |  |  | 21.8 | 24.9 | 23.5 | 34.2 | 38.2 | 18.1 | 13.9 | top, guide |  |
| 18 | Zarla's Snack Pouch (276744) | 32.7 |  |  |  | 32.7 | 31.5 | 32.7 | 33.1 | 32.7 | 34.1 | 34.1 | top |  |
| 19 | Draconic Infused Emblem (22268) | 8.2 | 22.7 |  |  | 30.8 | 29.2 | 30.8 | 31.8 | 31.0 | 32.4 | 33.3 | top |  |
| 20 | Darkmoon Card: Heroism (19287) | 0.0 | 33.3 |  |  | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | 33.3 | top |  |
| 21 | Mark of the Chosen (17774) | 0.0 | 31.0 |  |  | 31.0 | 31.0 | 31.0 | 31.0 | 31.0 | 31.0 | 31.0 | top |  |
| 22 | Second Wind (11819) | 14.9 | 15.2 |  |  | 30.1 | 29.5 | 30.1 | 30.2 | 30.0 | 30.7 | 30.7 | top |  |
| 23 | Darkmoon Card: Maelstrom (19289) | 0.0 | 30.3 |  |  | 30.3 | 30.3 | 30.3 | 30.3 | 30.3 | 30.3 | 30.3 | top, guide |  |
| 24 | Frostwolf Insignia Rank 6 (17909) | 14.8 |  |  |  | 14.8 | 17.9 | 15.9 | 30.0 | 28.7 | 16.9 | 12.2 | unvalued: unmodelled use |  |
| 25 | Cannonball Runner (13382) | 4.9 |  |  |  | 4.9 | 27.9 | 5.7 | 5.0 | 4.8 | 4.8 | 4.6 | unvalued: unmodelled use |  |
| 26 | Bolt's Charged Eyeball (280032) | 0.0 | 27.7 |  |  | 27.7 | 27.7 | 27.7 | 27.7 | 27.7 | 27.7 | 27.7 | top |  |
| 27 | Defiler's Talisman (20072) | 22.4 |  |  |  | 22.4 | 21.4 | 22.4 | 23.9 | 20.1 | 21.4 | 21.4 | unvalued: unmodelled use |  |
| 30 | The Lion Horn of Stormwind (14557) | 13.4 |  |  |  | 13.4 | 15.3 | 14.5 | 21.0 | 23.5 | 11.1 | 8.5 | guide |  |
| 33 | Shen'dralar Relic (277559) | 20.6 |  |  |  | 20.6 | 19.2 | 20.6 | 22.3 | 19.1 | 20.6 | 21.1 | guide |  |
| 35 | Defiler's Talisman (21115) | 18.6 |  |  |  | 18.6 | 17.9 | 18.7 | 19.9 | 16.8 | 17.8 | 17.9 | unvalued: unmodelled use |  |
| 39 | Guardian Talisman (1490) | 16.8 |  |  |  | 16.8 | 16.1 | 16.8 | 17.9 | 15.1 | 16.0 | 16.1 | guide |  |
| 41 | Force of Will (11810) | 6.7 | 4.6 |  |  | 11.3 | 12.2 | 11.8 | 15.1 | 16.3 | 10.1 | 8.8 | guide |  |
| 45 | Smotts' Compass (4130) | 7.4 |  |  |  | 7.4 | 9.0 | 8.0 | 15.0 | 14.4 | 8.5 | 6.1 | guide |  |
| 46 | Mark of Tyranny (13966) | 7.4 |  |  |  | 7.4 | 9.0 | 8.0 | 15.0 | 14.4 | 8.5 | 6.1 | guide |  |
| 47 | Frostwolf Insignia Rank 3 (17906) | 7.4 |  |  |  | 7.4 | 9.0 | 8.0 | 15.0 | 14.4 | 8.5 | 6.1 | unvalued: unmodelled use |  |
| 48 | Frostwolf Insignia Rank 4 (17907) | 7.4 |  |  |  | 7.4 | 9.0 | 8.0 | 15.0 | 14.4 | 8.5 | 6.1 | unvalued: unmodelled use |  |
| 49 | Frostwolf Insignia Rank 5 (17908) | 7.4 |  |  |  | 7.4 | 9.0 | 8.0 | 15.0 | 14.4 | 8.5 | 6.1 | unvalued: unmodelled use |  |
| 50 | Arena Grand Master (19024) | 7.4 |  |  |  | 7.4 | 9.0 | 8.0 | 15.0 | 14.4 | 8.5 | 6.1 | guide: unmodelled use |  |
| 53 | Hyper-Radiant Flame Reflector (18638) | 9.8 |  |  |  | 9.8 | 7.9 | 9.8 | 11.0 | 10.0 | 11.6 | 12.8 | unvalued: unmodelled use |  |
| 54 | Glimmering Mithril Insignia (10418) | 11.6 |  |  |  | 11.6 | 11.8 | 11.6 | 11.3 | 9.2 | 10.3 | 10.3 | unvalued: unmodelled use |  |
| 59 | Smoking Heart of the Mountain (11811) | 3.8 |  |  |  | 3.8 | 3.1 | 3.8 | 4.4 | 4.0 | 4.5 | 5.0 | guide |  |
| 65 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.2 | 0.2 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 68 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -1.0 | -0.0 | -0.0 | -0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 106 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (36 of 658 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 269.0 | -0.0 |  |  | 269.0 | 257.1 | 269.4 | 269.9 | 268.2 | 280.0 | 279.5 | top, current | yes |
| 2 | Blade of Necromancy (22332) | 214.0 |  | 38.5 |  | 252.5 | 244.8 | 252.8 | 253.7 | 250.9 | 261.5 | 261.4 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 144.7 | 85.9 |  | 230.6 | 230.6 | 230.6 | 230.6 | 230.6 | 230.6 | 230.6 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 169.4 |  | 30.5 |  | 200.0 | 193.3 | 200.3 | 201.9 | 197.4 | 205.8 | 205.8 | top, guide |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 140.8 |  | 2.1 |  | 143.0 | 137.4 | 143.2 | 144.6 | 140.7 | 147.8 | 147.7 | top |  |
| 6 | Eventide Blade (278221) | 328.4 |  | -222.2 |  | 106.2 | 95.0 | 106.7 | 110.1 | 104.8 | 118.7 | 119.1 | top |  |
| 7 | The Jaw Breaker (22322) | 33.5 |  | 64.1 |  | 97.6 | 97.1 | 97.6 | 98.6 | 100.0 | 99.4 | 99.8 | top |  |
| 8 | Hanzo Sword (8190) | 0.0 | 8.0 | 91.9 |  | 99.9 | 99.9 | 99.9 | 99.9 | 99.9 | 99.9 | 99.9 | top |  |
| 9 | Masterwork Stormhammer (12794) | 0.0 | 21.3 | 72.3 |  | 93.6 | 93.6 | 93.6 | 93.6 | 93.6 | 93.6 | 93.6 | top |  |
| 10 | Grave Scepter (15863) | 137.6 |  | -50.9 |  | 86.7 | 80.5 | 86.9 | 87.1 | 86.4 | 92.3 | 92.0 | top, guide |  |
| 11 | Swiftstrike Cudgel (11964) | 18.9 |  | 16.3 |  | 35.2 | 72.4 | 36.7 | 36.6 | 35.8 | 35.3 | 34.2 | top |  |
| 12 | Soul Breaker (13408) | 0.0 | 21.4 | 48.9 |  | 70.3 | 70.3 | 70.3 | 70.3 | 70.3 | 70.3 | 70.3 | top |  |
| 13 | Felstone Reaver of the Channeler (15239, suffix 990622) | 169.4 |  | -105.7 |  | 63.8 | 57.1 | 64.0 | 65.6 | 61.1 | 69.6 | 69.6 | top |  |
| 14 | Silent Fang (13953) | 0.0 |  | 68.4 |  | 68.4 | 68.4 | 68.4 | 68.4 | 68.4 | 68.4 | 68.4 | top, unvalued: unmodelled chance on hit |  |
| 15 | Bone Slicing Hatchet (18737) | 38.2 |  | 20.1 |  | 58.3 | 58.8 | 58.7 | 62.0 | 59.2 | 58.5 | 56.6 | top |  |
| 16 | Holy War Sword of the Channeler (15221, suffix 990630) | 186.2 |  | -143.0 |  | 43.1 | 35.9 | 43.4 | 45.2 | 40.2 | 49.5 | 49.5 | top |  |
| 17 | Mind Carver (18396) | 214.0 |  | -188.9 |  | 25.0 | 17.4 | 25.4 | 26.2 | 23.5 | 34.0 | 33.9 | top |  |
| 18 | Beastbreaker (278222) | 22.4 |  | 5.7 |  | 28.1 | 27.2 | 28.2 | 29.1 | 26.9 | 27.9 | 28.0 | top |  |
| 19 | Widow Blade of the Channeler (15217, suffix 990614) | 157.6 |  | -135.3 |  | 22.3 | 16.1 | 22.5 | 24.1 | 19.7 | 27.6 | 27.6 | top |  |
| 20 | Demon's Claw of the Channeler (15240, suffix 990630) | 186.2 |  | -165.3 |  | 20.9 | 13.6 | 21.2 | 22.9 | 18.0 | 27.2 | 27.2 | top |  |
| 21 | Ironfoe (11684) | 0.0 | 180.4 | -153.4 |  | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | 27.0 | top |  |
| 27 | Iceblade Hacker (13952) | 0.0 | 228.3 | -222.3 |  | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | guide |  |
| 32 | Greenhammer (279261) | 49.9 |  | -94.7 |  | -44.8 | 1.0 | -42.8 | -41.1 | -46.0 | -45.4 | -47.1 | guide |  |
| 37 | Mastersmith's Hammer (18048) | 230.5 |  | -292.2 |  | -61.7 | -23.6 | -59.7 | -59.0 | -65.2 | -54.1 | -54.7 | guide |  |
| 41 | Fist of Stone (17733) | 20.5 |  | -53.3 |  | -32.8 | -34.0 | -32.7 | -31.4 | -34.8 | -33.6 | -33.6 | unvalued: unmodelled chance on hit |  |
| 42 | Ironwood Blade (279259) | 43.0 |  | -119.5 |  | -76.5 | -31.7 | -74.8 | -74.6 | -78.8 | -76.8 | -77.2 | guide |  |
| 49 | Fist of Stone (17943) | 4.6 |  | -57.3 |  | -52.6 | -52.6 | -52.6 | -52.8 | -53.6 | -53.2 | -53.2 | unvalued: unmodelled chance on hit |  |
| 55 | Fist of the Damned (10804) | 3.4 |  | -66.2 |  | -62.8 | -62.3 | -62.5 | -60.9 | -60.3 | -63.4 | -64.0 | unvalued: unmodelled chance on hit |  |
| 56 | Elderwild Construction Hammer (281586) | 218.2 |  | -290.5 |  | -72.3 | -81.6 | -72.0 | -70.6 | -74.4 | -64.7 | -65.0 | guide |  |
| 62 | Arbiter's Blade (11784) | 200.6 |  | -308.7 |  | -108.1 | -83.4 | -106.6 | -106.1 | -110.5 | -101.4 | -102.0 | guide |  |
| 64 | Jang'thraze the Protector (9380) | 0.0 |  | -90.0 |  | -90.0 | -90.0 | -90.0 | -90.0 | -90.0 | -90.0 | -90.0 | unvalued: unmodelled use, chance on hit |  |
| 65 | Jang'thraze the Protector (11086) | 0.0 |  | -90.0 |  | -90.0 | -90.0 | -90.0 | -90.0 | -90.0 | -90.0 | -90.0 | unvalued: unmodelled use, chance on hit |  |
| 118 | Blade of Senseless Slaughter (284101) | 33.2 |  | -222.9 |  | -189.8 | -190.4 | -189.6 | -188.0 | -190.1 | -189.0 | -189.5 | unvalued: set not in the sim |  |
| 127 | Mass of McGowan (13006) | 32.2 |  | -236.9 |  | -204.7 | -206.0 | -204.7 | -203.3 | -206.5 | -204.6 | -204.5 | guide |  |
| 128 | Serenity (12781) | 0.0 |  | -209.5 |  | -209.5 | -209.5 | -209.5 | -209.5 | -209.5 | -209.5 | -209.5 | unvalued: unmodelled chance on hit |  |
| 146 | Demonfork (12621) | 0.0 |  | -255.1 |  | -255.1 | -255.1 | -255.1 | -255.1 | -255.1 | -255.1 | -255.1 | unvalued: unmodelled chance on hit |  |

## offhand (52 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 454.9 |  |  |  | 454.9 | 475.2 | 455.8 | 456.0 | 388.2 | 456.0 | 452.6 | top, top shield | yes |
| 2 | Evergreen Shield (279262) | 453.2 |  |  |  | 453.2 | 452.1 | 453.1 | 455.7 | 387.9 | 454.7 | 452.3 | top, top shield, current |  |
| 3 | Barrow Bastion (278992) | 414.6 |  |  |  | 414.6 | 417.8 | 415.9 | 429.3 | 361.9 | 413.0 | 405.8 | top, top shield |  |
| 4 | The Immovable Object (19321) | 402.3 |  |  |  | 402.3 | 402.6 | 402.2 | 408.0 | 339.7 | 421.6 | 418.8 | top, top shield, guide |  |
| 5 | Skullflame Shield (1168) | 342.6 | 72.8 |  |  | 415.4 | 415.6 | 415.3 | 415.4 | 356.4 | 416.5 | 414.4 | top, top shield, guide |  |
| 6 | Intricately Runed Shield (18696) | 382.3 |  |  |  | 382.3 | 382.3 | 382.2 | 387.1 | 325.1 | 402.0 | 399.3 | top, top shield, guide |  |
| 7 | Bulwark of Lost Seasons (278216) | 389.3 |  |  |  | 389.3 | 393.6 | 390.7 | 400.1 | 339.8 | 386.1 | 379.3 | top, top shield |  |
| 8 | Draconian Aegis of the Legion (22336) | 390.8 |  |  |  | 390.8 | 389.5 | 390.7 | 391.7 | 332.7 | 393.9 | 391.4 | top, top shield, guide |  |
| 9 | Barrier Shield (18499) | 377.7 |  |  |  | 377.7 | 376.8 | 379.8 | 388.9 | 337.1 | 371.4 | 366.5 | top, top shield, guide |  |
| 10 | Bloodfur Bulwark (280063) | 376.3 |  |  |  | 376.3 | 374.6 | 378.5 | 387.4 | 335.5 | 362.8 | 358.1 | top, top shield, guide |  |
| 11 | Masterwork Shield of Blocking (10271, suffix 1678) | 371.8 |  |  |  | 371.8 | 368.0 | 376.2 | 387.0 | 350.1 | 323.4 | 316.7 | top, top shield |  |
| 11 | Masterwork Shield of Magic (10271, suffix 990400) | 355.6 |  |  |  | 355.6 | 354.7 | 355.6 | 355.9 | 303.5 | 360.4 | 358.0 | top |  |
| 12 | Hyperion Shield of Blocking (10367, suffix 1677) | 371.8 |  |  |  | 371.8 | 368.0 | 376.2 | 387.0 | 350.1 | 323.4 | 316.7 | top, top shield |  |
| 12 | Hyperion Shield of Magic (10367, suffix 990400) | 355.6 |  |  |  | 355.6 | 354.7 | 355.6 | 355.9 | 303.5 | 360.4 | 358.0 | top |  |
| 13 | Exalted Shield of Blocking (14982, suffix 1678) | 371.8 |  |  |  | 371.8 | 368.0 | 376.2 | 387.0 | 350.1 | 323.4 | 316.7 | top, top shield |  |
| 13 | Exalted Shield of Magic (14982, suffix 990400) | 355.6 |  |  |  | 355.6 | 354.7 | 355.6 | 355.9 | 303.5 | 360.4 | 358.0 | top |  |
| 14 | Observer's Shield (18485) | 337.9 |  |  |  | 337.9 | 383.1 | 339.5 | 338.0 | 283.0 | 337.9 | 334.5 | top, top shield, guide |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1678) | 366.8 |  |  |  | 366.8 | 363.0 | 371.3 | 381.9 | 345.9 | 318.1 | 311.4 | top, top shield |  |
| 15 | Mercurial Guard of Magic (10158, suffix 990400) | 350.6 |  |  |  | 350.6 | 349.7 | 350.6 | 350.8 | 299.3 | 355.0 | 352.7 | top |  |
| 16 | Draconian Deflector (12602) | 358.4 |  |  |  | 358.4 | 360.6 | 359.6 | 369.0 | 313.4 | 357.3 | 352.0 | top, guide |  |
| 17 | Petrified Bark Shield (18352) | 345.5 |  |  |  | 345.5 | 346.8 | 345.3 | 349.5 | 290.9 | 365.6 | 363.0 | top, top shield |  |
| 18 | Plague Defiled Buckler (276456) | 363.0 |  |  |  | 363.0 | 362.2 | 363.0 | 364.1 | 307.6 | 365.2 | 362.9 | top |  |
| 19 | Avalanchion's Stony Hide (18673) | 355.3 |  |  |  | 355.3 | 355.3 | 355.2 | 359.1 | 298.4 | 364.9 | 362.4 | top |  |
| 20 | Blackskull Shield (1169) | 358.1 |  |  |  | 358.1 | 364.0 | 359.9 | 353.0 | 306.3 | 357.3 | 353.8 | top, guide |  |
| 21 | Triumphant Shield of Magic (15687, suffix 990400) | 355.6 |  |  |  | 355.6 | 354.7 | 355.6 | 355.9 | 303.5 | 360.4 | 358.0 | top |  |
| 22 | Demon Guard of Blocking (10366, suffix 1675) | 347.9 |  |  |  | 347.9 | 345.1 | 351.2 | 359.1 | 320.2 | 311.7 | 306.2 | top |  |
| 23 | Heroic Guard of Blocking (15887, suffix 1675) | 344.3 |  |  |  | 344.3 | 341.6 | 347.7 | 355.7 | 317.4 | 308.6 | 303.1 | top |  |
| 24 | Dreadguard's Protector (18756) | 352.6 |  |  |  | 352.6 | 352.6 | 352.5 | 353.2 | 296.2 | 355.0 | 352.7 | top |  |
| 25 | Darrowshire Strongguard (14002) | 347.5 |  |  |  | 347.5 | 349.3 | 348.1 | 353.1 | 296.1 | 346.9 | 342.8 | guide |  |
| 31 | Sacred Protector (16998) | 348.0 |  |  |  | 348.0 | 346.9 | 347.9 | 349.1 | 290.6 | 347.8 | 345.0 | guide |  |
| 32 | Engraved Wall of Blocking (10363, suffix 1674) | 334.5 |  |  |  | 334.5 | 331.7 | 337.8 | 345.7 | 309.0 | 297.9 | 292.5 | top |  |
| 33 | Glorious Shield of Blocking (14973, suffix 1674) | 334.5 |  |  |  | 334.5 | 331.7 | 337.8 | 345.7 | 309.0 | 297.9 | 292.5 | top |  |
| 38 | Argent Defender (13243) | 339.4 |  |  |  | 339.4 | 339.7 | 339.3 | 340.4 | 281.8 | 339.6 | 337.1 | guide |  |
| 46 | Garrett Family Crest (13083) | 330.4 |  |  |  | 330.4 | 330.1 | 330.4 | 331.0 | 276.0 | 331.8 | 328.4 | guide |  |
| 92 | Therazane's Touch (19315) | 86.2 |  |  |  | 86.2 | 83.1 | 86.3 | 86.7 | 85.6 | 89.8 | 89.8 | top held |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 76.0 |  |  |  | 76.0 | 71.1 | 76.1 | 76.7 | 75.3 | 77.6 | 77.2 | top held, unvalued: unmodelled use |  |
| 94 | Tome of the Lost (22253) | 69.2 |  |  |  | 69.2 | 65.9 | 69.3 | 70.2 | 68.0 | 70.7 | 70.5 | top held |  |
| 95 | Spirit of Aquementas (11904) | 62.4 |  |  |  | 62.4 | 60.2 | 62.5 | 62.8 | 62.0 | 65.0 | 65.0 | top held |  |
| 96 | Obsidian Bauble (18316) | 60.8 |  |  |  | 60.8 | 58.0 | 60.9 | 61.2 | 62.5 | 63.4 | 63.3 | top held |  |
| 97 | Despair's End (278405) | 60.3 |  |  |  | 60.3 | 56.6 | 60.4 | 61.7 | 58.6 | 60.3 | 60.0 | top held |  |
| 98 | Skull of Burning Shadows (13524) | 15.2 |  |  |  | 15.2 | 60.2 | 16.9 | 16.1 | 15.2 | 16.1 | 16.3 | top held |  |
| 99 | High Councillor's Scepter of Magic (15941, suffix 990400) | 56.5 |  |  |  | 56.5 | 54.4 | 56.6 | 56.8 | 56.1 | 58.8 | 58.8 | top held |  |
| 100 | Master's Rod of Magic (15942, suffix 990400) | 56.5 |  |  |  | 56.5 | 54.4 | 56.6 | 56.8 | 56.1 | 58.8 | 58.8 | top held |  |
| 101 | Eternal Rod of Magic (15989, suffix 990400) | 56.5 |  |  |  | 56.5 | 54.4 | 56.6 | 56.8 | 56.1 | 58.8 | 58.8 | top held |  |
| 102 | Faintly Glowing Orb (279912) | 56.9 |  |  |  | 56.9 | 54.1 | 57.0 | 58.7 | 54.3 | 57.2 | 57.3 | top held |  |
| 103 | Tome of the Darkspear Prophecy (272087) | 56.3 |  |  |  | 56.3 | 53.3 | 56.4 | 58.2 | 53.6 | 55.8 | 55.6 | top held |  |
| 104 | Brightly Glowing Stone (18523) | 55.8 |  |  |  | 55.8 | 53.7 | 55.9 | 57.7 | 53.0 | 55.9 | 56.0 | top held |  |
| 105 | Lei of the Lifegiver (19312) | 55.4 |  |  |  | 55.4 | 53.7 | 55.5 | 57.5 | 53.4 | 56.1 | 56.2 | top held |  |
| 106 | Scepter of Interminable Focus (22329) | 36.2 |  |  |  | 36.2 | 57.3 | 37.1 | 37.0 | 39.3 | 37.7 | 37.6 | top held |  |
| 136 | Furbolg Medicine Pouch (16768) | 18.6 |  |  |  | 18.6 | 17.9 | 18.7 | 19.9 | 16.8 | 17.8 | 17.9 | unvalued: unmodelled use |  |
| 139 | Book of the Dead (13353) | 16.6 |  |  |  | 16.6 | 13.6 | 16.7 | 17.0 | 16.5 | 15.8 | 15.4 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -32.7 |  |  |  | -32.7 | -35.7 | -33.2 | -36.6 | -34.4 | -33.5 | -31.4 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 40.0 |  |  |  | 40.0 | 40.1 | 40.0 | 45.3 | 39.9 | 64.1 | 63.9 | top, current | yes |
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

