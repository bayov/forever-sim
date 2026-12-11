# Shortlist: paladin_protection_balanced

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `bf6f7f10c59046fdb9ef`, in 12m29s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 354.0 (below 440 Defense), miss+dodge+parry+block 44.2% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 354.0 (below 440 Defense), miss+dodge+parry+block 44.2% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 34.9810, Crit 32.1788, Block 11.2008, Parry 10.6385, Hit 10.1916, Dodge 7.7017
- below 8% hit: Hit 52.7220, Expertise 34.8964, Crit 30.4527, Parry 11.7334, Block 10.3777, Dodge 6.3464
- above 8% hit: Expertise 35.2787, Crit 32.1960, Block 11.2497, Parry 10.8257, Hit 10.8151, Dodge 7.8432
- below 440 Defense: Expertise 33.4785, Crit 32.0429, Parry 13.3019, Block 11.2145, Dodge 10.7673, Hit 10.4683
- above 440 Defense: Crit 33.9868, Expertise 28.6254, Parry 22.7334, Block 20.8321, Dodge 17.7035, Hit 10.4043
- below uncrushable: Crit 34.1996, Expertise 28.7332, Hit 10.4956, Parry 7.5023, Dodge 3.9621, SpellPower 3.1742
- above uncrushable: Crit 35.1587, Expertise 31.5666, Hit 10.5988, Parry 7.5463, Dodge 4.5726, SpellPower 3.1913

## head (48 of 2527 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 216.9 |  |  |  | 216.9 | 303.2 | 218.3 | 211.1 | 211.0 | 219.2 | 222.0 | top, guide |  |
| 2 | Lionheart Helm (12640) | 173.0 |  |  |  | 173.0 | 259.8 | 174.3 | 166.9 | 171.3 | 175.9 | 180.0 | top, guide |  |
| 3 | Justice Greathelm (280937) | 206.5 |  |  | 12.7 | 219.2 | 226.5 | 219.6 | 221.6 | 244.5 | 195.0 | 197.6 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 4 | Judgement Crown (16955) | 232.0 |  |  |  | 232.0 | 237.4 | 232.2 | 224.4 | 223.1 | 233.6 | 237.9 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Vanguard Greathelm (279490) | 215.2 |  |  |  | 215.2 | 224.9 | 215.4 | 218.3 | 221.4 | 213.7 | 218.2 | top |  |
| 6 | Soulforge Greathelm (226976) | 189.3 |  |  | 20.7 | 209.9 | 214.2 | 210.0 | 203.8 | 204.5 | 212.4 | 216.7 | top |  |
| 7 | Helm of the Unbreakable (278315) | 200.3 |  |  |  | 200.3 | 211.8 | 200.9 | 202.6 | 199.9 | 187.5 | 195.6 | top |  |
| 8 | Helm of the Empty Vessel (278432) | 202.1 |  |  |  | 202.1 | 206.6 | 202.3 | 197.7 | 200.3 | 200.4 | 203.7 | top |  |
| 9 | Helm of the Executioner (22411) | 132.9 |  |  |  | 132.9 | 206.6 | 133.9 | 129.0 | 127.2 | 133.6 | 137.4 | top, guide |  |
| 10 | Helm of the Murkwatch (278417) | 158.0 |  |  |  | 158.0 | 205.4 | 158.8 | 155.3 | 153.2 | 160.3 | 163.6 | top |  |
| 11 | Justice Crown (280930) | 184.8 |  |  | 10.4 | 195.3 | 200.9 | 195.4 | 189.0 | 187.6 | 196.4 | 200.1 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Greathelm of the Colossus (278258) | 145.6 |  |  |  | 145.6 | 195.3 | 146.3 | 136.7 | 137.6 | 144.0 | 147.0 | top |  |
| 13 | Soulforge Faceguard (226989) | 163.1 |  |  | 20.7 | 183.8 | 194.3 | 183.9 | 183.6 | 184.3 | 182.3 | 186.6 | top, guide |  |
| 14 | Crown of the Blackmaw (278960) | 176.1 |  |  |  | 176.1 | 185.7 | 176.3 | 173.6 | 183.3 | 175.3 | 180.2 | top |  |
| 15 | Enriched Thorium Helm (250597) | 174.8 |  |  |  | 174.8 | 182.7 | 175.0 | 179.5 | 184.4 | 171.9 | 175.3 | top, guide |  |
| 16 | Mask of the Unforgiven (13404) | 96.3 |  |  |  | 96.3 | 183.9 | 97.6 | 103.1 | 108.8 | 96.3 | 98.6 | top |  |
| 17 | Soulforge Crown (226981) | 156.3 |  |  | 20.7 | 177.0 | 182.3 | 177.1 | 170.8 | 171.9 | 177.8 | 181.9 | top |  |
| 18 | Mask of Festering Madness (278237) | 124.6 |  |  |  | 124.6 | 175.7 | 125.6 | 128.3 | 135.8 | 119.7 | 120.7 | top |  |
| 19 | Blessed Plate Helm (250593) | 148.9 |  |  | 21.8 | 170.7 | 174.1 | 170.8 | 166.0 | 165.5 | 172.0 | 174.5 | top |  |
| 20 | Outlaw's Collar (279253) | 161.9 |  |  |  | 161.9 | 162.8 | 162.2 | 165.0 | 172.5 | 162.0 | 165.2 | top |  |
| 21 | Blue Dragonscale Helm (252604) | 125.2 |  |  |  | 125.2 | 167.2 | 125.9 | 120.9 | 121.1 | 125.6 | 127.2 | top |  |
| 23 | Grand Crusader's Helm (18718) | 156.1 |  |  |  | 156.1 | 162.7 | 156.1 | 151.3 | 149.9 | 157.4 | 160.8 | top, guide |  |
| 24 | Helm of Valor (16731) | 142.9 |  |  | 9.0 | 151.8 | 160.3 | 152.0 | 149.1 | 150.2 | 150.4 | 153.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Starsong Circlet (278457) | 151.9 |  |  |  | 151.9 | 151.5 | 152.1 | 150.4 | 148.0 | 156.0 | 159.7 | top |  |
| 27 | Exalted Helmet of Magic (14979, suffix 990558) | 156.3 |  |  |  | 156.3 | 158.0 | 156.4 | 150.6 | 150.8 | 156.8 | 159.1 | top |  |
| 28 | Justice Headpiece (280936) | 143.6 |  |  | 6.9 | 150.6 | 158.8 | 150.7 | 144.3 | 142.9 | 149.6 | 153.3 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 29 | Moon Guard Warhelm (278524) | 150.4 |  |  |  | 150.4 | 154.5 | 150.4 | 147.8 | 149.2 | 154.3 | 158.4 | top |  |
| 30 | Hyperion Helm of Magic (10388, suffix 990558) | 155.5 |  |  |  | 155.5 | 157.1 | 155.6 | 149.9 | 150.1 | 156.1 | 158.3 | top, guide |  |
| 31 | Mask of the Dreadmother (278936) | 131.7 |  |  |  | 131.7 | 135.2 | 132.1 | 145.6 | 156.2 | 126.7 | 128.2 | top |  |
| 32 | Lightforge Helm (16727) | 127.4 |  |  | 21.8 | 149.2 | 155.6 | 149.3 | 144.6 | 145.8 | 146.7 | 149.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Roostkeeper's Visage (278273) | 141.9 |  |  |  | 141.9 | 149.4 | 142.3 | 153.0 | 153.6 | 135.0 | 140.0 | top |  |
| 35 | Crown of the Crescent Hunt (278302) | 142.0 |  |  |  | 142.0 | 141.5 | 142.4 | 143.1 | 153.1 | 133.8 | 134.9 | top |  |
| 46 | Enchanted Thorium Helm (12620) | 127.8 |  |  |  | 127.8 | 138.4 | 128.0 | 134.1 | 139.7 | 123.5 | 126.8 | guide |  |
| 53 | The Black Helm (276071) | 125.1 |  |  |  | 125.1 | 135.3 | 125.2 | 130.5 | 135.2 | 121.5 | 124.8 | guide |  |
| 64 | Coif of Elements (16667) | 104.0 |  |  | 21.5 | 125.6 | 128.3 | 125.7 | 122.1 | 121.1 | 126.1 | 128.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Beaststalker's Cap (16677) | 111.0 |  |  | 7.6 | 118.6 | 120.5 | 118.9 | 118.7 | 124.3 | 113.5 | 115.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Imperial Plate Helm (12427) | 103.4 |  |  | 12.9 | 116.4 | 123.9 | 116.4 | 112.5 | 111.3 | 116.8 | 119.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 88 | Shadowcraft Cap (16707) | 100.0 |  |  | 7.6 | 107.6 | 108.4 | 107.8 | 110.2 | 115.4 | 104.5 | 105.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Savage Gladiator Helm (11729) | 110.0 |  |  |  | 110.0 | 115.2 | 110.1 | 110.4 | 112.4 | 108.6 | 110.9 | unvalued: set not in the sim |  |
| 91 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 101.2 |  |  |  | 101.2 | 111.1 | 101.3 | 107.2 | 113.4 | 95.4 | 98.2 | guide |  |
| 117 | Defias Enforcer's Mask (287019) | 97.6 |  |  |  | 97.6 | 102.5 | 97.9 | 96.2 | 89.5 | 93.1 | 97.8 | unvalued: set not in the sim |  |
| 121 | Dreadmist Mask (16698) | 78.3 |  |  | 20.4 | 98.8 | 99.7 | 98.9 | 98.0 | 96.6 | 100.5 | 102.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | The Postmaster's Band (13390) | 73.5 |  |  | 12.4 | 86.0 | 85.6 | 86.1 | 84.7 | 83.8 | 87.3 | 88.4 | set partner |  |
| 154 | Wildheart Cowl (16720) | 58.4 |  |  | 26.0 | 84.4 | 85.9 | 84.5 | 82.6 | 81.9 | 84.9 | 86.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Magister's Crown (16686) | 62.1 |  |  | 20.4 | 82.6 | 82.3 | 82.6 | 81.0 | 80.2 | 83.3 | 84.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Devout Crown (16693) | 53.8 |  |  | 20.4 | 74.2 | 75.4 | 74.3 | 73.2 | 72.1 | 75.0 | 76.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Cowl (20408) | 7.1 |  |  |  | 7.1 | 7.7 | 7.1 | 6.3 | 6.4 | 6.7 | 6.9 | unvalued: set not in the sim |  |
| 227 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 79.0 |  |  |  | 79.0 | 120.0 | 79.7 | 78.0 | 82.7 | 79.7 | 81.7 | top |  |
| 2 | King's Covenant (278495) | 84.2 |  |  |  | 84.2 | 106.4 | 84.7 | 84.0 | 83.6 | 86.8 | 87.2 | top |  |
| 3 | Skywarden Pendant (278298) | 54.7 |  |  |  | 54.7 | 96.3 | 55.5 | 57.5 | 61.0 | 52.9 | 53.1 | top |  |
| 4 | Horn of Ve'han (275736) | 36.0 |  |  |  | 36.0 | 93.6 | 36.9 | 42.9 | 46.0 | 34.8 | 35.5 | top, guide |  |
| 5 | Nacreous Shell Necklace (22403) | 50.2 |  |  |  | 50.2 | 92.7 | 50.9 | 50.6 | 49.8 | 51.9 | 52.6 | top, guide |  |
| 6 | Orb of the Darkmoon (19426) | 85.2 |  |  |  | 85.2 | 85.1 | 85.3 | 86.1 | 84.6 | 88.5 | 89.7 | top, guide |  |
| 7 | Gorget of Remorse (278475) | 65.8 |  |  |  | 65.8 | 88.9 | 66.2 | 66.3 | 62.4 | 65.4 | 68.0 | top |  |
| 8 | Great Bear's Mark (278323) | 82.5 |  |  |  | 82.5 | 85.1 | 82.9 | 88.1 | 85.7 | 76.2 | 80.0 | top, current | yes |
| 9 | Star of Mystaria (12103) | 25.5 |  |  |  | 25.5 | 81.8 | 26.3 | 26.1 | 25.3 | 26.3 | 27.0 | top |  |
| 10 | Amulet of the Darkmoon (19491) | 71.5 |  |  |  | 71.5 | 68.7 | 71.8 | 74.9 | 80.6 | 68.9 | 68.8 | top |  |
| 11 | Beads of Ogre Might (22150) | 34.7 |  |  |  | 34.7 | 78.3 | 35.4 | 35.6 | 34.8 | 36.2 | 36.8 | top |  |
| 12 | Everstaring Abomination Eye (284097) | 31.1 |  |  |  | 31.1 | 76.4 | 31.7 | 32.4 | 31.0 | 32.6 | 33.7 | top |  |
| 13 | Whisperchain Amulet (278453) | 69.7 |  |  |  | 69.7 | 69.4 | 69.8 | 70.4 | 71.2 | 73.4 | 75.3 | top |  |
| 14 | Emberfury Talisman (12929) | 69.4 |  |  |  | 69.4 | 68.8 | 69.4 | 68.0 | 69.8 | 72.3 | 74.4 | top |  |
| 15 | Oath of Elune (278538) | 54.5 |  |  |  | 54.5 | 56.7 | 54.7 | 64.8 | 74.0 | 50.6 | 52.4 | top |  |
| 16 | Eskhandar's Collar (18205) | 62.4 |  |  |  | 62.4 | 62.3 | 62.6 | 66.4 | 73.9 | 62.0 | 64.6 | top |  |
| 17 | Pendant of Celerity (22340) | 32.1 |  |  |  | 32.1 | 72.3 | 32.8 | 33.7 | 37.2 | 30.0 | 29.6 | top |  |
| 18 | Riptide Pendant (278933) | 66.4 |  |  |  | 66.4 | 66.1 | 66.4 | 67.1 | 67.9 | 70.5 | 72.2 | top |  |
| 19 | Evil Eye Pendant (18381) | 42.1 |  |  |  | 42.1 | 38.9 | 42.4 | 52.3 | 63.4 | 35.1 | 34.1 | top |  |
| 20 | Shockseed Amulet (278546) | 57.9 |  |  |  | 57.9 | 56.3 | 57.9 | 57.8 | 58.6 | 61.0 | 63.4 | top |  |
| 21 | Sentimental Locket (276740) | 19.9 |  |  |  | 19.9 | 62.1 | 20.6 | 20.3 | 20.2 | 20.9 | 21.0 | top |  |
| 22 | Talisman of Evasion (13177) | 33.2 |  |  |  | 33.2 | 30.2 | 33.5 | 44.3 | 59.1 | 24.6 | 24.5 | top, guide |  |
| 23 | Artifact Seeker's Pendant (277202) | 52.5 |  |  |  | 52.5 | 53.2 | 52.6 | 54.8 | 56.1 | 52.8 | 53.5 | top |  |
| 24 | Scout's Medallion (19534) | 48.9 |  |  |  | 48.9 | 47.5 | 49.1 | 51.6 | 56.0 | 46.3 | 46.3 | top |  |
| 25 | Seed of Unreason (278271) | 52.1 |  |  |  | 52.1 | 49.7 | 52.1 | 52.0 | 54.0 | 54.8 | 55.8 | top |  |
| 26 | Beads of Ogre Mojo (22149) | 52.9 |  |  |  | 52.9 | 52.1 | 52.9 | 52.8 | 52.0 | 54.5 | 55.2 | top, guide |  |
| 27 | Lady Maye's Pendant (14558) | 52.6 |  |  |  | 52.6 | 52.2 | 52.6 | 52.4 | 51.4 | 54.1 | 54.9 | top |  |
| 28 | Conqueror's Pendant (270126) | 52.1 |  |  |  | 52.1 | 51.8 | 52.2 | 52.4 | 51.5 | 54.0 | 54.7 | top |  |
| 29 | Museum Keeper's Chain (281636) | 51.3 |  |  |  | 51.3 | 51.5 | 51.3 | 51.6 | 50.5 | 53.1 | 53.9 | top |  |
| 30 | Archlight Talisman (15856) | 51.1 |  |  |  | 51.1 | 50.9 | 51.2 | 51.3 | 50.3 | 52.8 | 53.6 | top, guide |  |
| 39 | Verek's Collar (11755) | 31.3 |  |  |  | 31.3 | 31.2 | 31.5 | 38.5 | 47.1 | 27.3 | 28.3 | guide |  |
| 45 | Medallion of Grand Marshal Morris (13091) | 24.6 |  |  |  | 24.6 | 26.4 | 24.8 | 36.8 | 44.3 | 20.3 | 20.3 | guide |  |
| 64 | Drakefire Amulet (16309) | 28.8 |  |  |  | 28.8 | 31.1 | 28.8 | 25.5 | 26.3 | 28.6 | 30.4 | guide |  |
| 86 | Lei of Lilies (1315) | 16.1 |  |  |  | 16.1 | 18.2 | 16.1 | 16.8 | 15.8 | 17.0 | 17.8 | unvalued: unmodelled use |  |
| 91 | Lady Alizabeth's Pendant (13002) | 12.9 |  |  |  | 12.9 | 14.6 | 12.9 | 13.5 | 12.7 | 13.6 | 14.2 | guide |  |

## shoulder (43 of 2195 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 162.4 |  |  |  | 162.4 | 210.9 | 163.3 | 167.2 | 175.4 | 157.2 | 159.7 | top, current | yes |
| 2 | Justice Spaulders (280929) | 149.2 |  |  | 10.4 | 159.6 | 207.8 | 160.3 | 154.0 | 153.2 | 159.8 | 162.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Justice Spaulders (273910) | 137.5 |  |  | 10.4 | 147.9 | 191.4 | 148.5 | 142.7 | 141.9 | 148.1 | 150.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Pauldrons of the Hollow God (278431) | 114.2 |  |  |  | 114.2 | 181.8 | 115.2 | 111.1 | 109.9 | 114.7 | 117.2 | top |  |
| 5 | Darkspear Mantle (272107) | 169.5 |  |  |  | 169.5 | 177.5 | 169.6 | 164.8 | 164.9 | 171.6 | 176.5 | top |  |
| 6 | Lightforge Spaulders (16729) | 110.8 |  |  | 21.8 | 132.6 | 176.8 | 133.2 | 128.8 | 129.7 | 130.7 | 133.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Soulforge Spaulders (226969) | 149.5 |  |  | 20.7 | 170.1 | 175.7 | 170.5 | 163.1 | 157.8 | 163.2 | 168.7 | top, guide |  |
| 8 | Pauldrons of Zin-Azshari (278526) | 169.1 |  |  |  | 169.1 | 173.9 | 169.2 | 163.3 | 162.4 | 170.4 | 173.6 | top |  |
| 9 | Defiler's Plate Spaulders (20212) | 156.3 |  |  | 10.6 | 166.9 | 172.2 | 167.1 | 164.4 | 169.1 | 163.0 | 165.7 | top |  |
| 10 | Soulforge Pauldrons (226987) | 132.9 |  |  | 20.7 | 153.6 | 160.4 | 153.8 | 154.3 | 166.9 | 139.7 | 142.0 | top, guide |  |
| 11 | Darkspear Spaulders (272108) | 154.2 |  |  |  | 154.2 | 163.5 | 154.2 | 149.8 | 149.7 | 156.4 | 161.4 | top |  |
| 12 | Drake Root Pauldrons (278394) | 152.4 |  |  |  | 152.4 | 158.0 | 152.7 | 151.4 | 163.4 | 146.0 | 148.4 | top |  |
| 13 | Justice Pauldrons (280942) | 138.3 |  |  | 12.7 | 151.0 | 159.4 | 151.2 | 151.3 | 154.0 | 147.8 | 151.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 14 | Darkspear Epaulets (272106) | 145.4 |  |  |  | 145.4 | 143.3 | 145.8 | 146.2 | 157.0 | 140.3 | 141.9 | top |  |
| 15 | Justice Epaulets (280935) | 142.9 |  |  | 6.9 | 149.8 | 156.0 | 149.9 | 144.0 | 145.0 | 150.3 | 154.4 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 16 | Defiler's Lamellar Spaulders (20184) | 149.7 |  |  |  | 149.7 | 153.3 | 149.9 | 146.3 | 151.6 | 145.0 | 147.3 | top |  |
| 17 | Spaulders of the King's Hunt (278410) | 106.7 |  |  |  | 106.7 | 152.2 | 107.5 | 105.9 | 109.6 | 103.0 | 104.8 | top |  |
| 18 | Justice Pauldrons (273918) | 130.3 |  |  | 12.7 | 143.0 | 150.7 | 143.2 | 143.8 | 146.5 | 139.9 | 143.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 19 | Stockade Pauldrons (14552) | 135.2 |  |  |  | 135.2 | 143.4 | 135.4 | 142.8 | 149.6 | 130.4 | 133.3 | top, guide |  |
| 20 | Auroral Epaulets (278607) | 109.6 |  |  |  | 109.6 | 149.4 | 110.3 | 107.1 | 107.0 | 111.1 | 112.0 | top |  |
| 21 | Dreamless Sky Epaulets (278441) | 103.4 |  |  |  | 103.4 | 146.2 | 104.2 | 103.0 | 101.6 | 106.1 | 107.7 | top |  |
| 22 | Justice Epaulets (273914) | 132.0 |  |  | 6.9 | 138.9 | 144.4 | 139.0 | 133.5 | 134.6 | 139.4 | 143.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Darkspear Pauldrons (272105) | 127.1 |  |  |  | 127.1 | 123.2 | 127.4 | 129.7 | 140.3 | 123.0 | 124.0 | top |  |
| 25 | Spaulders of Valor (16733) | 120.3 |  |  | 9.0 | 129.3 | 135.4 | 129.5 | 131.0 | 136.4 | 124.9 | 127.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Slamshot Shoulders (13166) | 102.6 |  |  |  | 102.6 | 132.9 | 102.9 | 98.8 | 97.3 | 102.2 | 105.4 | guide |  |
| 27 | Skyhowl Spaulder (278959) | 128.7 |  |  |  | 128.7 | 124.6 | 128.9 | 123.5 | 123.9 | 129.6 | 132.0 | top |  |
| 28 | Blessed Plate Pauldrons (250586) | 106.0 |  |  | 21.8 | 127.7 | 131.3 | 127.8 | 124.0 | 123.5 | 128.2 | 130.2 | top |  |
| 32 | Savage Gladiator Shoulders (277117) | 79.7 |  |  |  | 79.7 | 127.7 | 80.3 | 78.3 | 76.9 | 80.9 | 83.1 | unvalued: set not in the sim |  |
| 36 | Soulforge Epaulets (226979) | 99.4 |  |  | 20.7 | 120.1 | 126.4 | 120.1 | 114.4 | 114.0 | 118.4 | 121.1 | set partner |  |
| 40 | Ebonsteel Spaulders (12557) | 117.7 |  |  |  | 117.7 | 124.5 | 117.8 | 113.8 | 116.2 | 114.5 | 117.2 | guide |  |
| 43 | Warder's Pauldrons (250578) | 103.8 |  |  |  | 103.8 | 109.9 | 104.0 | 112.1 | 119.5 | 98.7 | 100.7 | guide |  |
| 51 | Bile-etched Spaulders (18384) | 104.7 |  |  |  | 104.7 | 110.7 | 104.8 | 107.6 | 113.1 | 100.4 | 102.5 | guide |  |
| 84 | Shadowcraft Spaulders (16708) | 78.8 |  |  | 7.6 | 86.4 | 93.1 | 86.8 | 88.6 | 95.7 | 81.4 | 81.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Imperial Plate Shoulders (12428) | 76.9 |  |  | 12.9 | 89.9 | 95.6 | 89.9 | 86.4 | 85.7 | 89.6 | 91.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 91 | Beaststalker's Mantle (16679) | 82.2 |  |  | 7.6 | 89.7 | 93.2 | 89.9 | 89.0 | 91.7 | 86.9 | 88.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Stormshroud Shoulders (15058) | 73.3 |  |  | 7.7 | 81.0 | 81.8 | 81.2 | 83.4 | 91.2 | 79.6 | 82.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 100 | Dreadmist Mantle (16701) | 65.6 |  |  | 20.4 | 86.0 | 87.5 | 86.1 | 85.6 | 84.3 | 87.6 | 89.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Pauldrons of Elements (16669) | 63.7 |  |  | 21.5 | 85.2 | 88.4 | 85.2 | 82.1 | 81.3 | 85.0 | 87.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Wildheart Spaulders (16718) | 52.8 |  |  | 26.0 | 78.7 | 80.1 | 78.8 | 77.1 | 76.4 | 79.0 | 80.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Defias Enforcer's Shoulderpads (276741) | 65.4 |  |  |  | 65.4 | 68.0 | 65.4 | 65.0 | 64.8 | 67.4 | 69.3 | unvalued: set not in the sim |  |
| 161 | Magister's Mantle (16689) | 44.5 |  |  | 20.4 | 65.0 | 64.6 | 65.0 | 63.6 | 63.2 | 65.3 | 66.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Devout Mantle (16695) | 28.9 |  |  | 20.4 | 49.4 | 49.1 | 49.4 | 47.9 | 47.7 | 49.1 | 49.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 6.5 |  |  |  | 6.5 | 7.1 | 6.5 | 5.8 | 5.9 | 6.1 | 6.3 | unvalued: set not in the sim |  |

## back (32 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 89.5 |  |  |  | 89.5 | 136.4 | 90.3 | 89.6 | 88.4 | 92.1 | 93.4 | top, current | yes |
| 2 | Eskhandar's Pelt (18204) | 72.1 |  |  |  | 72.1 | 116.6 | 72.7 | 72.8 | 73.2 | 75.5 | 77.9 | top |  |
| 3 | Cloak of the Unerring (278412) | 71.3 |  |  |  | 71.3 | 114.5 | 72.0 | 73.0 | 74.1 | 72.1 | 73.0 | top |  |
| 4 | Arcanoweave Cloak (272411) | 65.6 |  |  |  | 65.6 | 106.3 | 66.3 | 65.0 | 64.8 | 67.1 | 67.6 | top, guide |  |
| 5 | Omenfur Pelt (278962) | 75.8 |  |  |  | 75.8 | 96.8 | 76.3 | 78.9 | 83.8 | 72.9 | 73.4 | top |  |
| 6 | Cloak of the Verdant Conclave (278446) | 88.0 |  |  |  | 88.0 | 91.3 | 88.4 | 95.3 | 94.7 | 80.2 | 84.1 | top |  |
| 7 | Stalwart Cloak (272415) | 46.1 |  |  |  | 46.1 | 93.0 | 46.8 | 46.1 | 44.8 | 47.1 | 48.6 | top, guide |  |
| 8 | Sapphiron Drape (17078) | 86.8 |  |  |  | 86.8 | 85.9 | 86.9 | 86.4 | 86.3 | 89.7 | 91.3 | top |  |
| 9 | Howler's Furs (272414) | 43.7 |  |  |  | 43.7 | 87.9 | 44.3 | 44.1 | 43.3 | 45.0 | 45.9 | top |  |
| 10 | Shifting Cloak (18511) | 63.1 |  |  |  | 63.1 | 60.0 | 63.5 | 68.5 | 80.7 | 55.8 | 56.4 | top, guide |  |
| 11 | Drape of the Black Thorn (278215) | 74.5 |  |  |  | 74.5 | 76.8 | 74.5 | 75.1 | 75.3 | 78.1 | 80.6 | top |  |
| 12 | Decayer's Drape (278270) | 36.5 |  |  |  | 36.5 | 76.6 | 37.2 | 35.7 | 35.2 | 37.6 | 39.8 | top |  |
| 13 | Regal Direhorn Drape (280045) | 69.5 |  |  |  | 69.5 | 70.7 | 69.5 | 69.9 | 68.6 | 71.9 | 73.1 | top, guide |  |
| 14 | Shroud of Bygone Thrones (278514) | 65.8 |  |  |  | 65.8 | 65.1 | 66.0 | 67.2 | 70.0 | 64.7 | 65.3 | top |  |
| 15 | Phantom Commander Cloak (278259) | 59.2 |  |  |  | 59.2 | 54.5 | 59.5 | 61.6 | 69.5 | 54.0 | 53.1 | top |  |
| 16 | Fel Cape (279269) | 63.5 |  |  |  | 63.5 | 65.7 | 63.5 | 64.0 | 64.4 | 66.7 | 69.0 | top, guide |  |
| 17 | Frostwolf Advisor's Cloak (19085) | 65.4 |  |  |  | 65.4 | 66.7 | 65.5 | 65.8 | 64.5 | 67.7 | 68.9 | top |  |
| 18 | Chromatic Cloak (18509) | 63.8 |  |  |  | 63.8 | 64.9 | 63.8 | 60.6 | 63.0 | 65.6 | 68.3 | top |  |
| 19 | Hide of the Wild (18510) | 62.6 |  |  |  | 62.6 | 62.7 | 62.7 | 62.2 | 61.3 | 64.3 | 65.2 | top |  |
| 20 | Cloak of Flames (3475) | 21.7 |  |  |  | 21.7 | 64.9 | 22.3 | 19.5 | 20.4 | 21.2 | 22.0 | top |  |
| 21 | Stoneskin Gargoyle Cape (13397) | 59.9 |  |  |  | 59.9 | 61.6 | 60.0 | 61.0 | 62.5 | 59.4 | 60.4 | top |  |
| 22 | Master's Cloak of Magic (10249, suffix 990410) | 59.6 |  |  |  | 59.6 | 58.0 | 59.6 | 59.2 | 58.9 | 61.3 | 61.7 | top |  |
| 23 | Adventurer's Cape of Magic (10258, suffix 990410) | 59.6 |  |  |  | 59.6 | 58.0 | 59.6 | 59.2 | 58.9 | 61.3 | 61.7 | top |  |
| 24 | Masterwork Cape of Magic (10267, suffix 990410) | 59.6 |  |  |  | 59.6 | 58.0 | 59.6 | 59.2 | 58.9 | 61.3 | 61.7 | top |  |
| 25 | Supreme Cape of Magic (15437, suffix 990410) | 59.6 |  |  |  | 59.6 | 58.0 | 59.6 | 59.2 | 58.9 | 61.3 | 61.7 | top |  |
| 26 | Shadow Prowler's Cloak (22269) | 54.5 |  |  |  | 54.5 | 53.2 | 54.7 | 56.8 | 61.6 | 51.3 | 51.4 | top |  |
| 27 | Cloak of the Tidemistress (276737) | 36.4 |  |  |  | 36.4 | 61.4 | 36.7 | 36.4 | 35.2 | 37.2 | 38.5 | top, guide |  |
| 28 | Regent's Veil (278550) | 52.8 |  |  |  | 52.8 | 57.4 | 52.9 | 58.5 | 59.8 | 53.0 | 54.5 | top |  |
| 29 | Shroud of Vitality (278317) | 56.3 |  |  |  | 56.3 | 56.8 | 56.3 | 56.0 | 55.1 | 57.8 | 58.7 | top |  |
| 54 | Redoubt Cloak (18495) | 38.5 |  |  |  | 38.5 | 42.4 | 38.6 | 47.3 | 51.6 | 36.1 | 37.1 | guide |  |
| 75 | Horseman's Unyielding Shroud (284100) | 40.8 |  |  |  | 40.8 | 43.5 | 40.8 | 41.3 | 40.0 | 42.2 | 43.4 | unvalued: set not in the sim |  |
| 77 | Bloodmoon Cloak (12967) | 36.4 |  |  |  | 36.4 | 40.6 | 36.4 | 40.6 | 41.5 | 36.2 | 37.5 | guide |  |

## chest (49 of 3256 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Convergence Plate (278500) | 264.6 |  |  |  | 264.6 | 271.0 | 264.8 | 257.6 | 260.2 | 263.0 | 267.5 | top |  |
| 2 | Justice Breastplate (280928) | 236.2 |  |  | 10.4 | 246.6 | 255.2 | 247.2 | 236.8 | 228.2 | 237.1 | 245.6 | top, current: Justice Battlegear: 3 piece bonus not modelled | yes |
| 3 | Soulforge Chestguards (226992) | 217.4 |  |  | 20.7 | 238.1 | 248.9 | 238.6 | 235.4 | 231.7 | 227.5 | 235.3 | top, guide |  |
| 4 | Soulforge Breastplate (226973) | 216.0 |  |  | 20.7 | 236.7 | 242.0 | 236.8 | 229.2 | 230.1 | 238.9 | 243.8 | top |  |
| 5 | Justice Chestguard (280941) | 206.6 |  |  | 12.7 | 219.3 | 228.7 | 219.6 | 220.1 | 243.3 | 193.7 | 196.7 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Ritualforged Breastplate (280210) | 215.6 |  |  |  | 215.6 | 216.5 | 215.9 | 215.1 | 219.8 | 214.6 | 217.1 | top |  |
| 7 | Dynastic Breastplate (279486) | 207.7 |  |  |  | 207.7 | 217.5 | 207.8 | 201.2 | 202.2 | 210.9 | 217.0 | top |  |
| 8 | Breastplate of the Chromatic Flight (12895) | 199.6 |  |  |  | 199.6 | 208.7 | 199.9 | 199.8 | 209.5 | 192.3 | 196.5 | top, guide |  |
| 9 | Warplate of Burden (278452) | 200.3 |  |  |  | 200.3 | 200.2 | 200.5 | 194.5 | 204.4 | 195.8 | 198.5 | top |  |
| 10 | Justice Tunic (280934) | 186.9 |  |  | 6.9 | 193.8 | 201.5 | 193.9 | 185.7 | 186.5 | 193.7 | 198.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 11 | Ironoak Breastplate (278207) | 183.4 |  |  |  | 183.4 | 200.0 | 183.6 | 187.9 | 195.1 | 176.3 | 181.3 | top |  |
| 12 | Scarletfang Vest (278935) | 121.3 |  |  |  | 121.3 | 196.8 | 123.0 | 123.0 | 135.2 | 113.3 | 113.7 | top |  |
| 13 | Robes of Dark Summons (280057) | 114.7 |  |  |  | 114.7 | 192.8 | 115.9 | 115.3 | 113.5 | 118.3 | 120.1 | top |  |
| 14 | Breastplate of the Drowned Moon (278931) | 185.8 |  |  |  | 185.8 | 189.8 | 185.9 | 181.5 | 180.5 | 188.5 | 192.5 | top |  |
| 15 | Breastplate of Bloodthirst (12757) | 150.7 |  |  |  | 150.7 | 191.9 | 151.7 | 154.3 | 162.7 | 146.4 | 147.3 | top |  |
| 16 | Chain of the Dark Elder (278314) | 186.4 |  |  |  | 186.4 | 181.9 | 186.8 | 183.6 | 190.5 | 183.4 | 184.2 | top |  |
| 17 | Furbolg Rib Protector (280084) | 121.0 |  |  |  | 121.0 | 186.9 | 122.2 | 121.2 | 127.2 | 116.1 | 117.5 | top |  |
| 18 | Wildfang Chainmail (278544) | 142.4 |  |  |  | 142.4 | 186.8 | 143.3 | 141.3 | 148.2 | 135.9 | 137.7 | top |  |
| 19 | Cuirass of the Broken Oath (278275) | 176.5 |  |  |  | 176.5 | 177.2 | 176.9 | 176.0 | 185.5 | 171.6 | 174.5 | top |  |
| 20 | Soulforge Embrace (226984) | 152.7 |  |  | 20.7 | 173.3 | 183.2 | 173.4 | 166.3 | 165.0 | 172.1 | 176.3 | top |  |
| 21 | Onyxia Scale Breastplate (15141) | 179.7 |  |  |  | 179.7 | 182.0 | 180.0 | 173.5 | 181.2 | 176.7 | 180.5 | top |  |
| 23 | Enriched Thorium Breastplate (250595) | 167.6 |  |  |  | 167.6 | 178.5 | 167.8 | 172.4 | 178.0 | 163.0 | 166.8 | top, guide |  |
| 25 | Savage Gladiator Chain (11726) | 171.4 |  |  |  | 171.4 | 172.5 | 171.6 | 170.3 | 176.8 | 172.0 | 175.5 | top, unvalued: set not in the sim |  |
| 26 | Hyperion Armor of Magic (10384, suffix 990589) | 173.1 |  |  |  | 173.1 | 176.0 | 173.3 | 166.0 | 166.3 | 173.0 | 175.7 | top |  |
| 27 | Exalted Harness of Magic (14975, suffix 990589) | 173.1 |  |  |  | 173.1 | 176.0 | 173.3 | 166.0 | 166.3 | 173.0 | 175.7 | top |  |
| 29 | Energized Chestplate (18312) | 167.1 |  |  |  | 167.1 | 174.8 | 167.2 | 161.0 | 159.6 | 167.6 | 171.4 | guide |  |
| 31 | Blightbark Hauberk (278251) | 168.0 |  |  |  | 168.0 | 174.6 | 168.1 | 165.0 | 162.7 | 170.6 | 174.2 | top |  |
| 32 | Lightforge Breastplate (16726) | 143.8 |  |  | 21.8 | 165.6 | 174.5 | 165.6 | 158.8 | 158.6 | 165.2 | 169.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Breastplate of Valor (16730) | 154.9 |  |  | 9.0 | 163.9 | 172.9 | 164.0 | 159.5 | 161.5 | 161.1 | 164.7 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Scales of the Devourer (282027) | 170.4 |  |  |  | 170.4 | 172.3 | 170.6 | 169.5 | 172.8 | 169.6 | 171.8 | top |  |
| 35 | Blessed Plate Chest (250594) | 145.4 |  |  | 21.8 | 167.1 | 172.6 | 167.2 | 161.2 | 160.8 | 167.5 | 170.4 | set partner |  |
| 37 | Vest of the Lightless Sky (278509) | 162.6 |  |  |  | 162.6 | 162.5 | 162.8 | 164.5 | 170.6 | 163.4 | 166.0 | top |  |
| 40 | Ornate Adamantium Breastplate (15413) | 150.3 |  |  |  | 150.3 | 163.4 | 150.5 | 154.4 | 161.6 | 143.5 | 147.4 | guide |  |
| 41 | Vest of Elements (16666) | 138.0 |  |  | 21.5 | 159.6 | 161.1 | 159.7 | 155.0 | 154.1 | 160.4 | 163.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Enchanted Thorium Breastplate (12618) | 144.1 |  |  |  | 144.1 | 156.3 | 144.2 | 149.0 | 154.6 | 139.1 | 142.9 | guide |  |
| 51 | Deathbone Chestplate (14624) | 121.3 |  |  | 5.2 | 126.5 | 136.5 | 126.8 | 139.5 | 153.0 | 115.3 | 117.8 | guide |  |
| 64 | Shadowcraft Tunic (16721) | 105.6 |  |  | 7.6 | 113.2 | 145.8 | 114.0 | 115.8 | 123.9 | 107.5 | 107.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Beaststalker's Tunic (16674) | 126.1 |  |  | 7.6 | 133.6 | 134.9 | 133.9 | 132.8 | 139.2 | 128.3 | 129.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Imperial Plate Chest (12422) | 116.2 |  |  | 12.9 | 129.1 | 137.9 | 129.1 | 123.9 | 122.9 | 128.8 | 132.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 131 | Defias Enforcer's Chest (287020) | 102.7 |  |  |  | 102.7 | 100.9 | 103.0 | 104.8 | 111.6 | 98.9 | 99.3 | unvalued: set not in the sim |  |
| 138 | Stormshroud Armor (15056) | 90.3 |  |  | 7.7 | 98.0 | 95.0 | 98.2 | 98.9 | 110.0 | 97.3 | 100.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 146 | Bloodmail Hauberk (14611) | 89.3 |  |  | 13.9 | 103.2 | 107.1 | 103.3 | 102.1 | 108.1 | 98.8 | 101.7 | set partner |  |
| 150 | The Postmaster's Tunic (13388) | 88.8 |  |  | 12.4 | 101.2 | 101.6 | 101.3 | 100.2 | 98.9 | 103.2 | 104.7 | set partner |  |
| 197 | Magister's Robes (16688) | 65.3 |  |  | 20.4 | 85.7 | 85.4 | 85.8 | 84.0 | 83.3 | 86.4 | 87.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Wildheart Vest (16706) | 55.8 |  |  | 26.0 | 81.8 | 84.6 | 81.8 | 79.7 | 78.8 | 81.7 | 83.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Devout Robe (16690) | 55.8 |  |  | 20.4 | 76.3 | 77.6 | 76.3 | 75.0 | 74.0 | 76.9 | 78.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Dreadmist Robe (16700) | 48.5 |  |  | 20.4 | 69.0 | 70.8 | 69.0 | 67.9 | 66.4 | 69.8 | 72.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 234 | Dragonscale Breastplate (8367) | 61.4 |  |  |  | 61.4 | 67.1 | 61.4 | 55.3 | 56.0 | 59.5 | 62.1 | unvalued: unmodelled use |  |
| 294 | Twilight Cultist Robe (20407) | 8.6 |  |  |  | 8.6 | 9.4 | 8.6 | 7.7 | 7.8 | 8.1 | 8.4 | unvalued: set not in the sim |  |

## wrist (44 of 1964 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 146.0 |  |  |  | 146.0 | 189.8 | 146.7 | 149.0 | 151.6 | 145.2 | 147.9 | top, current | yes |
| 2 | Vambraces of Echoing Stone (279494) | 124.0 |  |  |  | 124.0 | 124.3 | 124.1 | 121.7 | 122.7 | 127.1 | 129.8 | top |  |
| 3 | Battleborn Armbraces (12936) | 74.5 |  |  |  | 74.5 | 118.4 | 75.1 | 71.3 | 73.6 | 75.1 | 77.1 | top |  |
| 4 | Bearclaw Bracers (278322) | 108.9 |  |  |  | 108.9 | 113.0 | 109.0 | 106.2 | 107.1 | 111.5 | 114.6 | top |  |
| 5 | Soulforge Bracers (226970) | 90.7 |  |  | 20.7 | 111.3 | 114.6 | 111.4 | 108.3 | 107.6 | 111.9 | 113.8 | top, guide |  |
| 6 | Dreamsap Wristguards (278542) | 69.3 |  |  |  | 69.3 | 112.3 | 70.0 | 68.7 | 67.9 | 70.7 | 71.8 | top |  |
| 7 | Spike Crested Bracers (280061) | 67.0 |  |  |  | 67.0 | 109.9 | 67.6 | 64.8 | 64.2 | 66.9 | 68.7 | top, guide |  |
| 8 | Soulforge Wristguards (226985) | 82.4 |  |  | 20.7 | 103.1 | 108.6 | 103.2 | 104.0 | 105.2 | 101.7 | 103.8 | top, guide |  |
| 9 | Gargantuan Wristguards (280010) | 69.0 |  |  |  | 69.0 | 108.1 | 69.6 | 66.8 | 66.0 | 68.9 | 70.8 | top, guide |  |
| 10 | Vambraces of Bound Spirit (278445) | 91.5 |  |  |  | 91.5 | 99.3 | 91.7 | 96.0 | 105.4 | 87.5 | 89.8 | top |  |
| 11 | Stormroot Bindings (278213) | 100.9 |  |  |  | 100.9 | 102.7 | 101.0 | 99.7 | 98.4 | 102.9 | 104.7 | top |  |
| 12 | Berserker Bracers (19578) | 97.8 |  |  |  | 97.8 | 100.7 | 97.9 | 96.1 | 98.1 | 96.7 | 98.3 | top |  |
| 13 | Slashclaw Bracers (13211) | 54.1 |  |  |  | 54.1 | 98.2 | 54.8 | 54.0 | 56.0 | 52.5 | 53.3 | top |  |
| 14 | Time-Forgotten Bindings (287041) | 48.4 |  |  |  | 48.4 | 95.4 | 49.1 | 47.9 | 46.7 | 49.0 | 50.6 | top |  |
| 15 | Vigorsteel Vambraces (13951) | 77.4 |  |  |  | 77.4 | 95.2 | 77.7 | 76.4 | 77.5 | 75.7 | 77.6 | top, guide |  |
| 16 | Astral Bindings (278300) | 89.1 |  |  |  | 89.1 | 93.6 | 89.5 | 95.1 | 94.1 | 82.1 | 86.0 | top |  |
| 17 | Lightforge Bracers (16722) | 68.4 |  |  | 21.8 | 90.2 | 93.0 | 90.2 | 88.3 | 89.4 | 88.8 | 90.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Kindred Bands (278499) | 86.4 |  |  |  | 86.4 | 85.7 | 86.7 | 86.6 | 92.7 | 81.3 | 81.9 | top |  |
| 19 | Blackmist Armguards (12966) | 46.7 |  |  |  | 46.7 | 92.5 | 47.3 | 47.1 | 45.8 | 48.2 | 49.5 | top, guide |  |
| 20 | Deepwell Armguards (278657) | 85.8 |  |  |  | 85.8 | 90.2 | 85.8 | 82.1 | 81.2 | 85.3 | 87.5 | top |  |
| 21 | Dryad's Wrist Bindings (19595) | 86.4 |  |  |  | 86.4 | 85.7 | 86.5 | 86.2 | 85.1 | 89.0 | 90.1 | top |  |
| 22 | Soulforge Bindings (226977) | 65.7 |  |  | 20.7 | 86.4 | 90.0 | 86.4 | 83.1 | 82.7 | 85.7 | 87.3 | top |  |
| 23 | Snowdrift Bindings (278321) | 85.5 |  |  |  | 85.5 | 89.0 | 85.6 | 84.1 | 83.6 | 87.4 | 89.9 | top |  |
| 24 | Vambraces of the Sadist (13400) | 85.5 |  |  |  | 85.5 | 88.0 | 85.5 | 82.8 | 84.3 | 87.2 | 89.7 | top |  |
| 25 | Warder's Wristguards (250583) | 75.7 |  |  |  | 75.7 | 80.0 | 75.9 | 83.2 | 88.9 | 72.1 | 73.4 | top, guide |  |
| 26 | Blessed Plate Bracers (250590) | 63.8 |  |  | 21.8 | 85.5 | 88.3 | 85.5 | 83.3 | 82.9 | 86.0 | 87.4 | top, guide |  |
| 27 | Forest Stalker's Bracers (19587) | 79.3 |  |  |  | 79.3 | 77.0 | 79.6 | 81.6 | 87.6 | 76.1 | 76.1 | top |  |
| 28 | Bracers of Royal Authority (278549) | 82.9 |  |  |  | 82.9 | 87.3 | 82.9 | 80.1 | 79.3 | 83.8 | 85.8 | top |  |
| 29 | Justicar's Wristguards (250585) | 83.9 |  |  |  | 83.9 | 86.4 | 83.9 | 81.9 | 81.1 | 85.0 | 86.7 | top |  |
| 30 | Berserker Bracers (19580) | 84.2 |  |  |  | 84.2 | 86.6 | 84.3 | 82.8 | 84.6 | 83.3 | 84.6 | top |  |
| 31 | Hyperion Vambraces of Magic (10391, suffix 990410) | 83.1 |  |  |  | 83.1 | 83.8 | 83.2 | 80.2 | 80.3 | 83.5 | 84.6 | top |  |
| 32 | Bracers of Valor (16735) | 70.7 |  |  | 9.0 | 79.7 | 84.5 | 79.8 | 80.5 | 82.1 | 78.3 | 80.1 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Bindings of Elements (16671) | 47.4 |  |  | 21.5 | 68.9 | 83.7 | 69.1 | 67.4 | 66.9 | 69.0 | 70.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Blackmaw Bindings (287030) | 78.4 |  |  |  | 78.4 | 75.7 | 78.6 | 78.5 | 83.5 | 75.3 | 75.3 | top |  |
| 45 | Black Steel Bindings (22205) | 74.5 |  |  |  | 74.5 | 77.3 | 74.6 | 73.3 | 75.0 | 73.1 | 74.5 | guide |  |
| 52 | Beaststalker's Bindings (16681) | 62.2 |  |  | 7.6 | 69.8 | 69.6 | 70.0 | 70.7 | 75.4 | 66.1 | 66.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Gordok Bracers of Power (18533) | 67.0 |  |  |  | 67.0 | 70.7 | 67.1 | 64.4 | 63.9 | 67.5 | 69.1 | guide |  |
| 67 | Imperial Plate Bracers (12425) | 50.6 |  |  | 12.9 | 63.5 | 67.1 | 63.5 | 61.6 | 61.0 | 63.7 | 65.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 70 | Shadowcraft Bracers (16710) | 52.0 |  |  | 7.6 | 59.6 | 58.3 | 59.8 | 61.3 | 66.0 | 56.3 | 56.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Iron-Wrought Cuffs (287023) | 50.9 |  |  |  | 50.9 | 55.4 | 51.0 | 57.9 | 64.1 | 46.1 | 47.2 | guide |  |
| 96 | Dreadmist Bracers (16703) | 36.9 |  |  | 20.4 | 57.4 | 58.6 | 57.4 | 57.2 | 56.3 | 58.3 | 59.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Wildheart Bracers (16714) | 26.3 |  |  | 26.0 | 52.3 | 51.4 | 52.3 | 50.7 | 50.9 | 52.1 | 52.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Devout Bracers (16697) | 28.6 |  |  | 20.4 | 49.0 | 49.9 | 49.1 | 48.8 | 48.1 | 49.7 | 50.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Magister's Bindings (16683) | 17.7 |  |  | 20.4 | 38.1 | 37.6 | 38.2 | 37.2 | 36.9 | 38.2 | 39.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 2327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 101.1 | 132.7 |  |  | 233.7 | 278.1 | 234.4 | 232.0 | 231.3 | 235.3 | 236.9 | top, current | yes |
| 2 | Force Imbued Gauntlets (18383) | 84.7 | 126.9 |  |  | 211.6 | 219.9 | 211.7 | 215.3 | 220.4 | 206.6 | 208.9 | top, guide |  |
| 3 | Justice Gauntlets (280925) | 150.3 |  |  | 10.4 | 160.8 | 208.7 | 161.5 | 156.5 | 155.1 | 162.0 | 165.1 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Fiery Plate Gauntlets (12631) | 50.9 | 137.0 |  |  | 187.9 | 192.1 | 187.9 | 180.8 | 182.5 | 184.9 | 186.9 | top |  |
| 5 | Justice Gauntlets (273909) | 137.7 |  |  | 10.4 | 148.1 | 191.2 | 148.7 | 144.1 | 142.9 | 149.2 | 152.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Thunderwake Handguards (278510) | 131.6 |  |  |  | 131.6 | 177.6 | 132.3 | 129.6 | 127.9 | 133.7 | 136.3 | top |  |
| 7 | Great-Horn Gauntlets (278537) | 124.8 |  |  |  | 124.8 | 175.6 | 125.4 | 121.5 | 119.8 | 126.1 | 129.5 | top |  |
| 8 | Suffocating Gauntlets (278418) | 144.2 |  |  |  | 144.2 | 152.0 | 144.4 | 149.0 | 172.1 | 120.6 | 122.3 | top |  |
| 9 | Justice Handguards (280938) | 152.2 |  |  | 12.7 | 165.0 | 171.0 | 165.2 | 166.3 | 168.8 | 163.1 | 166.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 10 | Huntmaster's Gauntlets (278277) | 166.6 |  |  |  | 166.6 | 169.2 | 166.8 | 163.4 | 165.8 | 165.8 | 168.2 | top |  |
| 11 | Soulforge Gauntlets (226975) | 133.8 |  |  | 20.7 | 154.5 | 157.0 | 154.6 | 150.2 | 151.5 | 156.5 | 159.7 | top, guide |  |
| 12 | Justice Handguards (273917) | 140.6 |  |  | 12.7 | 153.3 | 159.0 | 153.5 | 155.0 | 157.6 | 151.3 | 154.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 13 | Soulforge Handguards (226990) | 121.7 |  |  | 20.7 | 142.4 | 148.7 | 142.7 | 146.3 | 157.0 | 137.3 | 139.7 | top, guide |  |
| 14 | Voone's Vice Grips (13963) | 83.8 |  |  |  | 83.8 | 151.1 | 84.9 | 84.0 | 85.9 | 82.2 | 83.8 | top |  |
| 15 | Venomclasp Gauntlets (278938) | 143.4 |  |  |  | 143.4 | 149.3 | 143.5 | 139.3 | 139.9 | 145.4 | 149.4 | top |  |
| 16 | Raider Gauntlets (272095) | 137.4 |  |  |  | 137.4 | 141.5 | 137.5 | 134.9 | 137.7 | 135.8 | 138.1 | top |  |
| 17 | Heavy Thorium Gauntlets (279264) | 119.4 |  |  |  | 119.4 | 126.5 | 119.6 | 129.2 | 138.2 | 113.8 | 115.9 | top, guide |  |
| 18 | Starbreaker Gauntlets (278496) | 128.1 |  |  |  | 128.1 | 132.4 | 128.1 | 126.2 | 126.4 | 132.1 | 135.7 | top |  |
| 19 | Gloves of Stolen Divinity (280209) | 124.9 |  |  |  | 124.9 | 121.4 | 125.1 | 127.0 | 135.4 | 123.2 | 124.5 | top |  |
| 20 | Heartflame Gauntlets (280028) | 131.2 |  |  |  | 131.2 | 131.2 | 131.3 | 125.6 | 128.0 | 132.1 | 134.7 | top |  |
| 21 | Longwatch Handguards (278205) | 122.2 |  |  |  | 122.2 | 116.1 | 122.6 | 122.0 | 134.0 | 115.9 | 116.4 | top |  |
| 22 | Justicar's Gloves (250555) | 128.9 |  |  |  | 128.9 | 132.6 | 129.0 | 125.7 | 124.7 | 130.6 | 133.0 | top |  |
| 23 | Warder's Gloves (250553) | 114.6 |  |  |  | 114.6 | 120.9 | 114.8 | 124.4 | 132.2 | 109.5 | 111.6 | top, guide |  |
| 24 | Stronghold Gauntlets (12639) | 121.1 |  |  |  | 121.1 | 129.0 | 121.3 | 119.9 | 130.1 | 119.0 | 122.8 | top, guide |  |
| 25 | Gloves of Bitter Service (278464) | 83.5 |  |  |  | 83.5 | 129.7 | 84.3 | 94.1 | 100.1 | 81.5 | 82.8 | top |  |
| 31 | Gauntlets of Elements (16672) | 59.9 |  |  | 21.5 | 81.4 | 121.5 | 82.0 | 78.9 | 78.8 | 81.0 | 82.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Justice Gloves (280931) | 108.3 |  |  | 6.9 | 115.2 | 121.1 | 115.3 | 110.0 | 109.0 | 114.1 | 116.9 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 39 | Blessed Plate Gauntlet (250588) | 88.4 |  |  | 21.8 | 110.2 | 115.3 | 110.2 | 107.5 | 106.5 | 110.8 | 113.0 | set partner |  |
| 46 | Soulforge Fists (226982) | 86.2 |  |  | 20.7 | 106.9 | 111.6 | 106.9 | 102.5 | 102.0 | 105.9 | 108.1 | set partner |  |
| 47 | Sentinel's Gloves (250552) | 93.4 |  |  |  | 93.4 | 100.5 | 93.5 | 103.2 | 111.2 | 88.0 | 89.9 | guide |  |
| 50 | Justice Gloves (273913) | 97.9 |  |  | 6.9 | 104.8 | 110.2 | 104.9 | 100.0 | 99.1 | 103.7 | 106.2 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 52 | Gauntlets of Valor (16737) | 94.9 |  |  | 9.0 | 103.8 | 108.6 | 103.9 | 105.3 | 109.1 | 101.3 | 103.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Bloodmail Gauntlets (14615) | 90.2 |  |  | 13.9 | 104.1 | 105.7 | 104.1 | 101.7 | 103.0 | 106.3 | 108.8 | set partner |  |
| 55 | Stonegrip Gauntlets (13072) | 92.3 |  |  |  | 92.3 | 99.3 | 92.4 | 100.5 | 107.8 | 87.0 | 89.0 | guide |  |
| 61 | Lightforge Gauntlets (16724) | 77.9 |  |  | 21.8 | 99.7 | 104.7 | 99.7 | 95.7 | 95.3 | 99.3 | 101.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Stormshroud Gloves (21278) | 54.6 |  |  | 7.7 | 62.3 | 104.3 | 62.9 | 61.2 | 63.2 | 64.0 | 65.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 64 | Dreadmist Wraps (16705) | 38.2 |  |  | 20.4 | 58.7 | 103.9 | 59.3 | 58.9 | 57.7 | 59.6 | 60.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Deathbone Gauntlets (14622) | 82.0 |  |  | 5.2 | 87.2 | 94.0 | 87.4 | 94.7 | 102.2 | 80.7 | 82.6 | guide |  |
| 90 | Imperial Plate Gauntlets (250589) | 73.9 |  |  | 12.9 | 86.9 | 92.4 | 86.9 | 84.0 | 83.1 | 87.0 | 89.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 111 | Beaststalker's Gloves (16676) | 72.5 |  |  | 7.6 | 80.1 | 80.7 | 80.3 | 79.7 | 84.1 | 76.1 | 76.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Shadowcraft Gloves (16712) | 71.0 |  |  | 7.6 | 78.5 | 78.1 | 78.7 | 80.0 | 84.1 | 76.4 | 76.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Savage Gladiator Grips (11730) | 74.5 |  |  |  | 74.5 | 76.6 | 74.6 | 73.8 | 75.9 | 72.5 | 73.8 | unvalued: set not in the sim |  |
| 171 | Magister's Gloves (16684) | 42.2 |  |  | 20.4 | 62.6 | 63.2 | 62.7 | 62.0 | 61.2 | 63.4 | 64.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Devout Gloves (16692) | 35.5 |  |  | 20.4 | 55.9 | 57.0 | 56.0 | 55.4 | 54.7 | 56.6 | 57.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Wildheart Gloves (16717) | 25.3 |  |  | 26.0 | 51.3 | 51.4 | 51.3 | 49.6 | 49.8 | 50.8 | 51.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 2161 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 162.8 |  |  |  | 162.8 | 212.2 | 163.7 | 166.9 | 169.9 | 161.8 | 165.0 | top, current | yes |
| 2 | Girdle of the Drowned (278424) | 146.3 |  |  |  | 146.3 | 193.0 | 147.0 | 142.3 | 141.2 | 147.8 | 150.7 | top |  |
| 3 | Primeval Beast Girdle (278393) | 181.2 |  |  |  | 181.2 | 185.5 | 181.3 | 185.3 | 189.4 | 179.8 | 182.7 | top |  |
| 4 | Soulforge Belt (226971) | 110.5 |  |  | 20.7 | 131.1 | 177.9 | 131.8 | 127.4 | 126.6 | 131.5 | 133.9 | top, guide |  |
| 5 | Waistband of Ala'ro (278320) | 128.7 |  |  |  | 128.7 | 174.5 | 129.4 | 127.0 | 125.2 | 130.9 | 133.5 | top |  |
| 6 | Shattering Star Girdle (278303) | 144.6 |  |  |  | 144.6 | 172.9 | 144.9 | 141.7 | 141.7 | 147.9 | 152.2 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 150.1 |  |  |  | 150.1 | 151.2 | 150.3 | 149.9 | 152.4 | 150.4 | 152.3 | top |  |
| 8 | Brigam Girdle (13142) | 99.9 |  |  |  | 99.9 | 149.5 | 100.6 | 97.4 | 95.9 | 100.9 | 103.7 | top, guide |  |
| 9 | Vindicator's Belt (272404) | 143.3 |  |  |  | 143.3 | 146.7 | 143.3 | 139.9 | 138.8 | 145.8 | 148.3 | top, guide |  |
| 10 | Redeemer's Waistcord (272405) | 138.4 |  |  |  | 138.4 | 145.0 | 138.5 | 135.6 | 135.6 | 141.2 | 145.4 | top |  |
| 11 | Cord of Ancient Burden (278497) | 114.4 |  |  |  | 114.4 | 117.7 | 114.7 | 130.9 | 143.7 | 107.2 | 108.2 | top |  |
| 12 | Lightforge Belt (16723) | 95.3 |  |  | 21.8 | 117.1 | 141.6 | 117.4 | 113.3 | 112.8 | 117.2 | 119.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Belt of Fallen Kingdoms (278513) | 119.7 |  |  |  | 119.7 | 129.2 | 120.0 | 127.4 | 141.0 | 113.8 | 116.5 | top |  |
| 14 | Soulforge Waistguard (226986) | 114.2 |  |  | 20.7 | 134.8 | 140.6 | 135.0 | 134.6 | 135.8 | 133.6 | 136.2 | top, guide |  |
| 15 | Warder's Waistguard (250573) | 118.1 |  |  |  | 118.1 | 123.2 | 118.4 | 127.1 | 134.2 | 114.1 | 116.0 | top, guide |  |
| 16 | Defiler's Plate Girdle (20204) | 113.2 |  |  | 10.6 | 123.8 | 127.3 | 123.9 | 120.3 | 121.6 | 126.1 | 129.1 | top |  |
| 17 | Webwoven Sash (278659) | 82.1 |  |  |  | 82.1 | 127.2 | 82.7 | 82.9 | 81.1 | 84.9 | 86.6 | top |  |
| 18 | Wildkeeper's Cord (278204) | 58.3 |  |  |  | 58.3 | 125.9 | 59.2 | 57.6 | 55.9 | 58.9 | 60.7 | top |  |
| 19 | Rainbow Girdle (13384) | 122.5 |  |  |  | 122.5 | 124.6 | 122.6 | 120.5 | 122.5 | 121.6 | 123.4 | top |  |
| 20 | Justicar's Waistguard (250575) | 120.2 |  |  |  | 120.2 | 124.1 | 120.2 | 117.5 | 116.3 | 122.0 | 124.4 | top, guide |  |
| 21 | Belt of the Archmage (18405) | 118.0 |  |  |  | 118.0 | 115.7 | 118.1 | 117.2 | 118.0 | 122.2 | 124.4 | top |  |
| 22 | Soulforge Cord (226978) | 98.2 |  |  | 20.7 | 118.9 | 123.1 | 118.9 | 114.7 | 115.0 | 118.9 | 121.6 | top |  |
| 23 | Grovemender's Cinch (278392) | 116.9 |  |  |  | 116.9 | 117.2 | 117.0 | 114.0 | 115.2 | 119.3 | 121.9 | top |  |
| 24 | Belt of Valor (16736) | 100.3 |  |  | 9.0 | 109.3 | 113.3 | 109.4 | 114.2 | 120.9 | 104.9 | 106.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Starcaller Cord (279489) | 115.0 |  |  |  | 115.0 | 115.8 | 115.1 | 112.1 | 110.8 | 116.6 | 119.4 | top |  |
| 27 | Belt of Endless Marches (278256) | 108.3 |  |  |  | 108.3 | 107.5 | 108.7 | 109.8 | 118.0 | 101.9 | 102.6 | top |  |
| 28 | Winterhide Cinch (278616) | 116.2 |  |  |  | 116.2 | 115.7 | 116.7 | 115.9 | 114.9 | 109.0 | 112.4 | top |  |
| 29 | Blessed Plate Belt (250592) | 91.8 |  |  | 21.8 | 113.5 | 116.2 | 113.6 | 110.4 | 110.1 | 114.4 | 116.1 | top |  |
| 30 | Moonsplitter Cord (278308) | 103.8 |  |  |  | 103.8 | 93.7 | 104.1 | 104.6 | 115.5 | 99.8 | 101.1 | top |  |
| 40 | Sentinel's Waistguard (250572) | 90.2 |  |  |  | 90.2 | 96.3 | 90.4 | 99.3 | 106.5 | 85.7 | 87.5 | guide |  |
| 48 | Officer's Waistguard (250571) | 98.5 |  |  |  | 98.5 | 101.7 | 98.7 | 97.2 | 99.8 | 96.7 | 98.3 | guide |  |
| 49 | Bloodmail Belt (14614) | 84.5 |  |  | 13.9 | 98.4 | 98.9 | 98.6 | 98.2 | 101.6 | 96.2 | 97.2 | set partner |  |
| 56 | Deathbone Girdle (14620) | 77.8 |  |  | 5.2 | 83.0 | 89.5 | 83.1 | 89.8 | 96.4 | 77.3 | 79.2 | guide |  |
| 71 | Goregasher Support (275623) | 85.0 |  |  |  | 85.0 | 91.6 | 85.0 | 82.6 | 81.1 | 85.8 | 88.3 | guide |  |
| 78 | Clutchlord's Support (275626) | 81.7 |  |  |  | 81.7 | 89.5 | 81.7 | 79.5 | 77.7 | 82.2 | 84.9 | guide |  |
| 91 | Imperial Plate Belt (12424) | 66.3 |  |  | 12.9 | 79.2 | 84.0 | 79.2 | 76.9 | 76.0 | 79.6 | 81.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 96 | Shadowcraft Belt (16713) | 69.6 |  |  | 7.6 | 77.2 | 76.6 | 77.4 | 78.8 | 82.9 | 75.1 | 75.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Beaststalker's Belt (16680) | 65.6 |  |  | 7.6 | 73.1 | 73.1 | 73.3 | 72.3 | 75.5 | 70.6 | 71.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Dreadmist Belt (16702) | 52.0 |  |  | 20.4 | 72.4 | 72.5 | 72.5 | 71.8 | 70.9 | 73.6 | 74.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Cord of Elements (16673) | 48.5 |  |  | 21.5 | 70.0 | 70.4 | 70.1 | 67.1 | 67.0 | 69.8 | 71.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Wildheart Belt (16716) | 39.6 |  |  | 26.0 | 65.6 | 66.9 | 65.6 | 64.4 | 63.7 | 65.7 | 66.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Magister's Belt (16685) | 40.4 |  |  | 20.4 | 60.9 | 59.8 | 60.9 | 59.6 | 59.2 | 61.3 | 62.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Devout Belt (16696) | 26.7 |  |  | 20.4 | 47.2 | 46.8 | 47.2 | 46.0 | 45.8 | 47.1 | 47.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (50 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 175.2 |  |  | 12.7 | 187.9 | 252.9 | 188.9 | 189.8 | 193.8 | 183.7 | 187.7 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Titanic Leggings (22385) | 161.3 |  |  |  | 161.3 | 249.4 | 162.5 | 155.0 | 157.4 | 162.9 | 166.3 | top |  |
| 3 | Outrider's Plate Legguards (22651) | 197.1 |  |  |  | 197.1 | 249.1 | 197.7 | 192.0 | 191.8 | 200.5 | 205.9 | top |  |
| 4 | Undertow Legplates (278932) | 233.7 |  |  |  | 233.7 | 233.4 | 233.8 | 225.7 | 229.0 | 237.5 | 241.7 | top, current | yes |
| 5 | Justice Legguards (273916) | 162.3 |  |  | 12.7 | 175.1 | 235.0 | 176.0 | 177.4 | 181.5 | 170.9 | 174.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Outrider's Chain Leggings (22673) | 183.8 |  |  |  | 183.8 | 223.5 | 184.8 | 185.4 | 198.8 | 177.1 | 178.8 | top |  |
| 7 | Overgrowth Leggings (279516) | 175.4 |  |  |  | 175.4 | 222.6 | 176.2 | 172.3 | 170.0 | 177.9 | 181.4 | top |  |
| 8 | Pristine Scorpid Leggings (252606) | 212.3 |  |  |  | 212.3 | 209.2 | 212.5 | 208.4 | 210.0 | 217.9 | 220.8 | top |  |
| 9 | Soulforge Legguards (226988) | 189.0 |  |  | 20.7 | 209.7 | 219.0 | 209.9 | 212.9 | 220.1 | 213.9 | 217.7 | top, guide |  |
| 10 | Mortal King Legguards (278486) | 208.5 |  |  |  | 208.5 | 214.2 | 208.7 | 204.8 | 210.0 | 207.8 | 212.2 | top |  |
| 11 | Legguards of the Last Stand (278267) | 192.7 |  |  |  | 192.7 | 202.7 | 193.0 | 198.1 | 213.8 | 177.0 | 180.5 | top |  |
| 12 | Justice Leggings (280927) | 193.5 |  |  | 10.4 | 203.9 | 210.2 | 204.0 | 197.2 | 197.7 | 205.9 | 210.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Leggings of Ancient Council (278443) | 200.2 |  |  |  | 200.2 | 203.2 | 200.3 | 196.9 | 197.7 | 205.2 | 210.0 | top |  |
| 14 | Talusguard Legplates (278920) | 182.0 |  |  |  | 182.0 | 193.7 | 182.2 | 186.4 | 201.6 | 167.5 | 170.9 | top |  |
| 15 | Justice Leggings (273908) | 181.8 |  |  | 10.4 | 192.2 | 198.0 | 192.3 | 186.0 | 186.6 | 194.2 | 198.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 16 | Azerothium Legplates (279265) | 188.5 |  |  |  | 188.5 | 195.7 | 188.7 | 185.6 | 190.0 | 185.0 | 188.5 | top, guide |  |
| 17 | Justice Legplates (280933) | 172.9 |  |  | 6.9 | 179.8 | 187.0 | 179.9 | 173.0 | 173.6 | 180.3 | 185.1 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 18 | Legplates of Valor (16732) | 166.5 |  |  | 9.0 | 175.5 | 181.3 | 175.6 | 170.3 | 175.0 | 183.8 | 186.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Greatbear Legguards (278958) | 168.2 |  |  |  | 168.2 | 171.7 | 168.8 | 180.4 | 186.2 | 156.8 | 161.2 | top |  |
| 20 | Legplates of Vigilance (22328) | 130.0 |  |  |  | 130.0 | 183.7 | 130.8 | 142.6 | 153.6 | 121.3 | 124.3 | top, guide |  |
| 21 | Wildweave Pants (278389) | 140.5 |  |  |  | 140.5 | 183.6 | 141.3 | 137.4 | 136.6 | 143.3 | 146.1 | top |  |
| 22 | Soulforge Legplates (226972) | 154.8 |  |  | 20.7 | 175.4 | 182.1 | 175.5 | 169.0 | 168.0 | 175.4 | 179.0 | top |  |
| 24 | Ironfeather Leggings (252486) | 169.7 |  |  |  | 169.7 | 164.4 | 169.9 | 166.9 | 168.6 | 174.2 | 176.3 | top |  |
| 25 | Justice Legplates (273912) | 162.7 |  |  | 6.9 | 169.6 | 176.2 | 169.7 | 163.3 | 164.0 | 170.3 | 174.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 26 | Outrider's Leather Pants (22740) | 162.4 |  |  |  | 162.4 | 162.4 | 162.8 | 165.4 | 174.9 | 159.0 | 161.4 | top |  |
| 27 | Magically Fortified Legguards (284261) | 162.9 |  |  |  | 162.9 | 173.0 | 163.0 | 165.4 | 168.2 | 160.7 | 164.6 | guide |  |
| 28 | Enriched Thorium Leggings (250596) | 161.1 |  |  |  | 161.1 | 171.5 | 161.3 | 166.9 | 172.3 | 157.1 | 160.8 | top, guide |  |
| 29 | Miststalker Leggings (278414) | 165.7 |  |  |  | 165.7 | 160.2 | 165.9 | 162.4 | 164.2 | 169.7 | 171.8 | top |  |
| 30 | Blessed Plate Leggings (250591) | 136.7 |  |  | 21.8 | 158.5 | 166.2 | 158.6 | 154.4 | 152.8 | 159.4 | 162.8 | set partner |  |
| 34 | Lightforge Legplates (16728) | 133.9 |  |  | 21.8 | 155.6 | 160.5 | 155.8 | 150.7 | 153.2 | 152.6 | 155.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Legplates of the Eternal Guardian (11927) | 117.4 |  |  |  | 117.4 | 123.5 | 117.8 | 127.0 | 159.8 | 85.0 | 85.1 | guide |  |
| 44 | Soulforge Leggings (226980) | 124.4 |  |  | 20.7 | 145.1 | 152.5 | 145.1 | 138.4 | 137.7 | 143.3 | 146.6 | set partner |  |
| 52 | Enchanted Thorium Leggings (12619) | 136.7 |  |  |  | 136.7 | 146.5 | 136.8 | 141.0 | 146.2 | 132.9 | 136.2 | guide |  |
| 53 | Warmaster Legguards (12935) | 127.8 |  |  |  | 127.8 | 134.5 | 128.2 | 129.7 | 146.4 | 118.3 | 122.7 | guide |  |
| 61 | Wraithplate Leggings (18690) | 126.9 |  |  |  | 126.9 | 140.5 | 127.2 | 123.1 | 133.5 | 120.7 | 124.7 | guide |  |
| 64 | Deathbone Legguards (14623) | 113.9 |  |  | 5.2 | 119.1 | 128.7 | 119.3 | 128.5 | 138.2 | 110.6 | 113.3 | guide |  |
| 75 | Imperial Plate Leggings (12429) | 110.8 |  |  | 12.9 | 123.7 | 132.0 | 123.7 | 119.3 | 118.1 | 123.9 | 127.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 78 | Beaststalker's Pants (16678) | 111.6 |  |  | 7.6 | 119.1 | 116.8 | 119.5 | 118.9 | 128.1 | 111.9 | 112.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Bloodmail Legguards (14612) | 110.3 |  |  | 13.9 | 124.2 | 126.4 | 124.3 | 122.7 | 125.8 | 121.8 | 123.5 | set partner |  |
| 86 | Savage Gladiator Leggings (11728) | 119.7 |  |  |  | 119.7 | 122.2 | 120.0 | 120.3 | 125.1 | 116.6 | 118.2 | unvalued: set not in the sim |  |
| 90 | Defias Enforcer's Legguards (276746) | 82.9 |  |  |  | 82.9 | 122.5 | 83.8 | 79.9 | 89.1 | 76.5 | 77.2 | unvalued: set not in the sim |  |
| 93 | Magister's Leggings (16687) | 60.6 |  |  | 20.4 | 81.1 | 121.0 | 81.7 | 80.6 | 79.5 | 82.3 | 83.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Kilt of Elements (16668) | 93.9 |  |  | 21.5 | 115.4 | 116.4 | 115.5 | 111.2 | 111.0 | 115.3 | 117.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Wildheart Kilt (16719) | 82.6 |  |  | 26.0 | 108.6 | 110.7 | 108.6 | 107.3 | 106.0 | 110.4 | 112.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Shadowcraft Pants (16709) | 94.0 |  |  | 7.6 | 101.5 | 100.3 | 101.8 | 104.2 | 111.9 | 96.1 | 96.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Krol'dok Warplate Legplates (287013) | 100.4 |  |  |  | 100.4 | 108.8 | 100.5 | 106.2 | 111.5 | 96.3 | 98.8 | guide: set not in the sim |  |
| 131 | Stormshroud Pants (15057) | 87.5 |  |  | 7.7 | 95.2 | 91.9 | 95.4 | 96.4 | 107.4 | 94.7 | 97.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 160 | Dreadmist Leggings (16699) | 71.5 |  |  | 20.4 | 91.9 | 93.7 | 92.0 | 91.5 | 90.0 | 93.7 | 95.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | The Postmaster's Trousers (13389) | 70.6 |  |  | 12.4 | 83.0 | 83.7 | 83.1 | 82.1 | 81.0 | 84.4 | 85.7 | set partner |  |
| 198 | Devout Skirt (16694) | 54.5 |  |  | 20.4 | 75.0 | 76.5 | 75.0 | 74.3 | 73.2 | 76.0 | 77.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greaves (280926) | 170.3 |  |  | 10.4 | 180.7 | 183.8 | 180.8 | 175.3 | 176.4 | 183.1 | 186.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Direclaw Greaves (278459) | 180.3 |  |  |  | 180.3 | 180.3 | 180.4 | 174.1 | 176.3 | 183.1 | 186.3 | top |  |
| 3 | Justice Sabatons (280939) | 161.1 |  |  | 12.7 | 173.9 | 181.7 | 174.3 | 173.5 | 172.2 | 165.9 | 171.3 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 4 | Depleted Thorium Sabatons (279263) | 174.4 |  |  |  | 174.4 | 181.3 | 174.5 | 170.3 | 168.4 | 176.8 | 180.5 | top, guide |  |
| 5 | Justice Greaves (273911) | 155.4 |  |  | 10.4 | 165.8 | 168.7 | 165.9 | 160.7 | 162.1 | 168.0 | 171.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Justice Sabatons (273919) | 150.0 |  |  | 12.7 | 162.7 | 169.8 | 163.1 | 162.9 | 162.2 | 155.5 | 160.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Broodweaver's Sabatons (279496) | 158.7 |  |  |  | 158.7 | 164.7 | 158.8 | 152.4 | 151.5 | 158.4 | 161.8 | top |  |
| 8 | Earthshaker Sabatons (278961) | 154.2 |  |  |  | 154.2 | 162.8 | 154.5 | 146.3 | 140.9 | 147.6 | 154.2 | top |  |
| 9 | Boots of Emerald Lightning (278444) | 114.4 |  |  |  | 114.4 | 157.3 | 115.3 | 114.5 | 121.0 | 109.0 | 110.1 | top |  |
| 10 | Soulforge Warboots (226974) | 131.5 |  |  | 20.7 | 152.2 | 156.9 | 152.2 | 146.8 | 145.9 | 152.3 | 155.1 | top, guide |  |
| 11 | Soulforge Sabatons (226991) | 124.7 |  |  | 20.7 | 145.4 | 154.3 | 145.5 | 144.8 | 145.3 | 143.9 | 147.4 | top, guide |  |
| 12 | Summitrider Footpads (278274) | 71.0 |  |  |  | 71.0 | 152.7 | 72.1 | 70.9 | 68.9 | 72.3 | 74.5 | top |  |
| 13 | Pulsewalker Boots (278919) | 142.4 |  |  |  | 142.4 | 141.6 | 142.7 | 143.3 | 152.6 | 138.5 | 140.5 | top |  |
| 14 | Ashleaf Treads (278409) | 96.9 |  |  |  | 96.9 | 149.8 | 97.7 | 105.8 | 109.0 | 96.6 | 98.7 | top |  |
| 15 | Justice Treads (280932) | 137.5 |  |  | 6.9 | 144.4 | 149.8 | 144.5 | 138.6 | 139.5 | 144.7 | 148.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 16 | Bloodmail Boots (14616) | 85.4 |  |  | 13.9 | 99.3 | 143.6 | 100.0 | 98.1 | 100.2 | 97.6 | 98.9 | top |  |
| 17 | Monolith Sabatons (278439) | 123.5 |  |  |  | 123.5 | 131.3 | 123.6 | 130.5 | 137.8 | 118.7 | 121.1 | top |  |
| 18 | Stillwater Striders (278930) | 125.6 |  |  |  | 125.6 | 123.2 | 125.9 | 128.3 | 137.4 | 122.7 | 124.1 | top |  |
| 19 | Rootbreaker Boots (278214) | 132.8 |  |  |  | 132.8 | 137.3 | 133.0 | 130.0 | 133.6 | 129.5 | 131.8 | top |  |
| 20 | Justice Treads (273915) | 125.3 |  |  | 6.9 | 132.2 | 136.7 | 132.3 | 126.7 | 127.8 | 132.4 | 136.0 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 21 | Warder's Sabatons (250563) | 118.0 |  |  |  | 118.0 | 123.5 | 118.2 | 125.0 | 131.5 | 113.9 | 115.9 | top, guide |  |
| 22 | Froststride Sabatons (278316) | 123.4 |  |  |  | 123.4 | 131.2 | 123.4 | 118.3 | 116.9 | 122.8 | 126.2 | top |  |
| 24 | Defiler's Plate Greaves (20208) | 115.6 |  |  | 10.6 | 126.2 | 130.1 | 126.4 | 123.6 | 127.2 | 123.0 | 125.0 | top |  |
| 25 | Fallen Grove Sabatons (278253) | 121.2 |  |  |  | 121.2 | 130.0 | 121.2 | 116.9 | 115.3 | 121.1 | 124.6 | top |  |
| 26 | Phasewalkers (278301) | 126.0 |  |  |  | 126.0 | 121.5 | 126.1 | 121.0 | 121.4 | 126.9 | 129.2 | top |  |
| 27 | Snowrunners (278656) | 124.0 |  |  |  | 124.0 | 127.4 | 124.1 | 121.3 | 119.9 | 125.6 | 128.1 | top |  |
| 28 | Foreststalker Treads (278480) | 118.9 |  |  |  | 118.9 | 118.7 | 119.2 | 121.1 | 127.6 | 117.8 | 119.8 | top |  |
| 29 | Exalted Sabatons of Magic (14978, suffix 990447) | 122.6 |  |  |  | 122.6 | 124.2 | 122.7 | 117.9 | 118.0 | 122.7 | 124.6 | top |  |
| 32 | Boots of Valor (16734) | 105.8 |  |  | 9.0 | 114.7 | 122.0 | 114.8 | 114.4 | 116.3 | 112.7 | 115.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Lightforge Boots (16725) | 91.7 |  |  | 21.8 | 113.5 | 121.3 | 113.5 | 110.0 | 108.7 | 113.6 | 116.4 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Soulforge Treads (226983) | 93.5 |  |  | 20.7 | 114.1 | 119.8 | 114.2 | 108.7 | 108.2 | 112.5 | 115.0 | set partner |  |
| 39 | Master Cannoneer Boots (13381) | 107.9 |  |  |  | 107.9 | 115.7 | 108.0 | 104.5 | 112.6 | 97.6 | 100.0 | guide |  |
| 41 | Sapphiron's Scale Boots (13070) | 108.4 |  |  |  | 108.4 | 113.0 | 108.5 | 105.9 | 108.2 | 106.3 | 108.4 | guide |  |
| 43 | Boots of Elements (16670) | 89.5 |  |  | 21.5 | 111.0 | 110.0 | 111.2 | 109.5 | 112.8 | 109.0 | 109.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Blessed Plate Boots (250587) | 86.0 |  |  | 21.8 | 107.8 | 111.6 | 107.8 | 104.5 | 104.0 | 108.2 | 110.0 | set partner |  |
| 51 | Entrenching Boots (22270) | 102.8 |  |  |  | 102.8 | 107.2 | 102.9 | 102.0 | 103.9 | 101.2 | 103.3 | guide |  |
| 62 | Beaststalker's Boots (16675) | 87.7 |  |  | 7.6 | 95.3 | 94.7 | 95.5 | 95.8 | 102.7 | 89.6 | 90.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Deathbone Sabatons (14621) | 82.1 |  |  | 5.2 | 87.3 | 93.6 | 87.4 | 93.9 | 101.9 | 80.2 | 82.0 | guide |  |
| 67 | Imperial Plate Boots (12426) | 80.6 |  |  | 12.9 | 93.5 | 99.5 | 93.5 | 90.1 | 89.3 | 93.5 | 95.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 74 | Savage Gladiator Greaves (11731) | 92.3 |  |  |  | 92.3 | 93.6 | 92.5 | 92.7 | 97.0 | 89.4 | 90.5 | unvalued: set not in the sim |  |
| 82 | Shadowcraft Boots (16711) | 76.3 |  |  | 7.6 | 83.9 | 94.9 | 84.3 | 86.1 | 92.8 | 79.2 | 79.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Sandals (16704) | 62.4 |  |  | 20.4 | 82.9 | 85.7 | 82.9 | 83.2 | 81.5 | 84.9 | 86.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | The Postmaster's Treads (13391) | 59.0 |  |  | 12.4 | 71.5 | 73.1 | 71.5 | 71.1 | 69.8 | 72.9 | 74.2 | set partner |  |
| 170 | Wildheart Boots (16715) | 42.5 |  |  | 26.0 | 68.5 | 70.8 | 68.5 | 67.5 | 66.7 | 68.9 | 70.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Magister's Boots (16682) | 47.4 |  |  | 20.4 | 67.8 | 68.0 | 67.9 | 67.0 | 66.4 | 68.6 | 69.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Defias Enforcer's Prowlers (287021) | 53.0 |  |  |  | 53.0 | 57.0 | 53.0 | 53.0 | 51.5 | 54.4 | 55.9 | unvalued: set not in the sim |  |
| 206 | Devout Sandals (16691) | 34.7 |  |  | 20.4 | 55.1 | 56.6 | 55.2 | 54.7 | 53.9 | 55.7 | 56.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 217 | Stormcloth Boots (10039) | 45.7 |  |  |  | 45.7 | 47.4 | 45.7 | 45.9 | 44.8 | 47.2 | 48.2 | unvalued: set not in the sim |  |

## finger (41 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 79.3 |  |  |  | 79.3 | 132.0 | 80.1 | 80.8 | 79.0 | 82.6 | 84.0 | top |  |
| 2 | Gloomrunner's Ring (278426) | 64.6 |  |  |  | 64.6 | 128.2 | 65.7 | 67.7 | 71.0 | 63.2 | 63.7 | top |  |
| 3 | Ring of Violet Diamonds (278921) | 115.5 |  |  |  | 115.5 | 112.5 | 115.9 | 114.3 | 108.9 | 112.8 | 116.0 | top, current | yes |
| 4 | Warden's Signet of Brilliance (275982) | 103.6 |  |  |  | 103.6 | 102.6 | 103.7 | 104.4 | 104.9 | 108.6 | 110.7 | top, guide |  |
| 5 | Don Julio's Band (19325) | 66.2 |  |  |  | 66.2 | 108.9 | 66.8 | 67.1 | 68.0 | 69.7 | 71.5 | top, guide |  |
| 6 | Rune Band of Wizardry (22339) | 61.3 |  |  |  | 61.3 | 103.9 | 62.0 | 62.2 | 61.2 | 63.7 | 64.5 | top, guide |  |
| 7 | Watcher's Signet of Brilliance (275977) | 94.3 |  |  |  | 94.3 | 93.0 | 94.3 | 94.9 | 95.6 | 98.8 | 100.8 | top |  |
| 8 | Purified Loop (278927) | 89.7 |  |  |  | 89.7 | 90.1 | 89.9 | 97.3 | 100.7 | 89.8 | 90.8 | top |  |
| 9 | Warden's Signet of Ferocity (275981) | 51.5 |  |  |  | 51.5 | 96.4 | 52.2 | 52.9 | 51.4 | 53.8 | 54.9 | top, guide |  |
| 10 | Cutthroat's Signet (272408) | 53.7 |  |  |  | 53.7 | 94.7 | 54.5 | 56.4 | 60.5 | 51.4 | 51.5 | top, guide |  |
| 11 | Watcher's Signet of Ferocity (275976) | 47.7 |  |  |  | 47.7 | 92.4 | 48.3 | 49.0 | 47.6 | 49.8 | 50.9 | top |  |
| 12 | Don Mauricio's Band of Domination (22433) | 82.0 |  |  |  | 82.0 | 81.2 | 82.1 | 82.7 | 83.4 | 86.1 | 88.0 | top, guide |  |
| 13 | Tracker's Signet of Ferocity (275972) | 41.2 |  |  |  | 41.2 | 85.6 | 41.8 | 42.3 | 41.1 | 43.0 | 43.9 | top |  |
| 14 | Band of the Better Half (284716) | 83.1 |  |  |  | 83.1 | 84.2 | 83.5 | 82.3 | 75.3 | 78.2 | 82.4 | top, current: set not in the sim | yes |
| 15 | Warden's Signet of Vigilance (275984) | 74.6 |  |  |  | 74.6 | 78.6 | 75.0 | 83.8 | 83.7 | 66.1 | 69.8 | top, guide |  |
| 16 | Dragonslayer's Signet (18403) | 78.0 |  |  |  | 78.0 | 77.2 | 78.1 | 76.6 | 78.1 | 81.0 | 83.3 | top |  |
| 17 | Ring of Feral Hunger (279512) | 78.7 |  |  |  | 78.7 | 78.5 | 78.8 | 79.3 | 77.8 | 82.1 | 83.2 | top |  |
| 18 | Initiate's Signet of Ferocity (275968) | 37.3 |  |  |  | 37.3 | 81.6 | 38.0 | 38.4 | 37.3 | 39.0 | 39.8 | top |  |
| 19 | Tracker's Signet of Brilliance (275973) | 75.7 |  |  |  | 75.7 | 74.6 | 75.8 | 76.2 | 77.2 | 79.6 | 81.3 | top |  |
| 20 | Watcher's Signet of Vigilance (275980) | 71.4 |  |  |  | 71.4 | 74.9 | 71.8 | 80.4 | 80.6 | 62.6 | 66.3 | top |  |
| 21 | Channeler's Ring (272406) | 39.8 |  |  |  | 39.8 | 80.4 | 40.5 | 39.4 | 39.3 | 40.6 | 40.8 | top |  |
| 22 | Venomvessel Ring (280015) | 28.9 |  |  |  | 28.9 | 78.0 | 29.6 | 30.0 | 28.9 | 30.3 | 31.2 | top, guide |  |
| 23 | Ring of Last Light (278311) | 69.1 |  |  |  | 69.1 | 68.8 | 69.2 | 69.9 | 70.7 | 73.4 | 75.2 | top |  |
| 24 | Tracker's Signet of Vigilance (275975) | 66.8 |  |  |  | 66.8 | 69.9 | 67.3 | 74.5 | 74.1 | 58.4 | 61.9 | top |  |
| 25 | Blackstone Ring (17713) | 30.9 |  |  |  | 30.9 | 74.3 | 31.5 | 31.7 | 31.0 | 32.2 | 32.7 | guide |  |
| 26 | Nighthunt Signet (278547) | 70.7 |  |  |  | 70.7 | 67.5 | 70.8 | 71.8 | 74.0 | 70.7 | 71.4 | top |  |
| 27 | Nordrassil's Ward (279518) | 59.1 |  |  |  | 59.1 | 63.5 | 59.2 | 68.9 | 73.8 | 57.1 | 58.3 | top |  |
| 29 | Initiate's Signet of Brilliance (275969) | 66.4 |  |  |  | 66.4 | 65.0 | 66.4 | 66.7 | 67.9 | 69.8 | 71.3 | top |  |
| 30 | Ring of Root and Star (278506) | 60.1 |  |  |  | 60.1 | 61.2 | 60.2 | 66.9 | 71.1 | 58.8 | 59.5 | top |  |
| 32 | The Postmaster's Seal (13392) | 50.0 |  |  | 12.4 | 62.4 | 62.1 | 62.5 | 62.8 | 61.9 | 64.3 | 64.9 | top |  |
| 34 | Eye of Orgrimmar (12545) | 58.5 |  |  |  | 58.5 | 54.7 | 58.6 | 57.8 | 57.7 | 60.3 | 60.9 | top |  |
| 40 | Blood of the Martyr (17045) | 54.3 |  |  |  | 54.3 | 54.5 | 54.4 | 54.6 | 53.5 | 56.2 | 57.1 | guide |  |
| 42 | Ring of Awareness (272409) | 39.2 |  |  |  | 39.2 | 41.2 | 39.4 | 50.5 | 56.9 | 36.4 | 36.7 | guide |  |
| 47 | Drakeclaw Band of the Monkey (10795, suffix 609) | 41.7 |  |  |  | 41.7 | 41.4 | 41.9 | 48.3 | 54.3 | 38.2 | 38.2 | guide |  |
| 53 | Band of the Steadfast Hero (22331) | 38.4 |  |  |  | 38.4 | 40.8 | 38.5 | 47.5 | 52.0 | 36.6 | 37.2 | guide |  |
| 56 | Ezra's Seal of Authenticity (276396) | 39.7 |  |  |  | 39.7 | 41.2 | 39.8 | 45.7 | 50.4 | 38.2 | 39.3 | guide |  |
| 68 | Band of Flesh (13373) | 44.8 |  |  |  | 44.8 | 47.6 | 44.8 | 46.0 | 45.5 | 45.9 | 47.1 | guide |  |
| 72 | Signet of the Soulless Rider (284102) | 24.6 |  |  |  | 24.6 | 45.1 | 24.9 | 24.9 | 24.7 | 26.0 | 26.1 | unvalued: set not in the sim |  |
| 75 | Ouroboros Ring (260216) | 41.0 |  |  |  | 41.0 | 44.5 | 41.0 | 41.0 | 39.8 | 42.4 | 43.7 | guide |  |
| 88 | Naglering (11669) | 29.0 | 4.1 |  |  | 33.1 | 36.0 | 33.2 | 39.0 | 42.3 | 31.2 | 31.9 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 192.9 |  |  | 192.9 | 192.9 | 192.9 | 192.9 | 192.9 | 192.9 | 192.9 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 32.2 | 122.2 |  |  | 154.4 | 152.6 | 154.4 | 154.2 | 156.2 | 156.4 | 157.3 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 38.5 | 46.0 |  |  | 84.5 | 84.4 | 84.8 | 82.9 | 77.5 | 77.6 | 80.7 | top, current | yes |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 84.3 |  |  | 84.3 | 84.3 | 84.3 | 84.3 | 84.3 | 84.3 | 84.3 | top |  |
| 5 | Onyxia Blood Talisman (18406) | 42.5 |  |  |  | 42.5 | 44.2 | 42.8 | 47.7 | 66.7 | 33.5 | 34.9 | top |  |
| 6 | Everlook Pathcarver (274759) | 0.1 | 65.1 |  |  | 65.2 | 65.3 | 65.2 | 65.5 | 65.1 | 65.1 | 65.1 | top |  |
| 7 | Flamebreak Talisman (280071) | 14.4 | 49.1 |  |  | 63.5 | 63.7 | 63.5 | 58.9 | 60.9 | 62.2 | 63.4 | top |  |
| 8 | Prism of Duality (278304) | 12.2 |  |  |  | 12.2 | 63.3 | 13.0 | 12.6 | 12.5 | 12.6 | 12.7 | top |  |
| 9 | Weakness Analyzer (272438) | 55.2 | 2.8 |  |  | 58.0 | 56.1 | 58.1 | 58.1 | 57.7 | 59.9 | 60.2 | top |  |
| 10 | Smolderweb's Eye (13213) | 10.2 |  |  |  | 10.2 | 52.8 | 10.8 | 10.6 | 10.4 | 10.5 | 10.6 | top, guide |  |
| 11 | Seed of Eternity (278208) | 29.4 |  |  |  | 29.4 | 31.8 | 29.6 | 41.8 | 49.1 | 25.4 | 25.6 | top |  |
| 12 | Golden Banana (270226) | 0.0 | 48.6 |  |  | 48.6 | 48.6 | 48.6 | 48.6 | 48.6 | 48.6 | 48.6 | top |  |
| 13 | Briarwood Reed (12930) | 46.0 |  |  |  | 46.0 | 44.4 | 46.1 | 46.1 | 45.8 | 47.6 | 47.9 | top, guide |  |
| 14 | Heart of Wyrmthalak (22321) | 11.0 | 36.1 |  |  | 47.1 | 47.3 | 47.1 | 43.6 | 45.1 | 46.2 | 47.1 | top, guide |  |
| 15 | Rune of the Guard Captain (19120) | 14.9 |  |  |  | 14.9 | 44.4 | 15.3 | 15.1 | 15.1 | 15.4 | 15.4 | top |  |
| 16 | Defender's Grip Stabilizer (272440) | 17.4 |  |  |  | 17.4 | 17.7 | 17.6 | 32.5 | 43.2 | 10.9 | 10.3 | top, guide |  |
| 17 | Jewel of the Guard Captain (270225) | 40.6 |  |  |  | 40.6 | 38.9 | 40.7 | 40.6 | 41.4 | 42.5 | 43.1 | top |  |
| 18 | Draconic Infused Emblem (22268) | 12.7 | 25.6 |  |  | 38.3 | 38.5 | 38.3 | 34.2 | 36.0 | 37.2 | 38.2 | top |  |
| 19 | Frostwolf Insignia Rank 6 (17909) | 15.4 |  |  |  | 15.4 | 12.7 | 15.7 | 21.5 | 35.4 | 7.9 | 9.1 | top, unvalued: unmodelled use |  |
| 20 | Zarla's Snack Pouch (276744) | 33.8 |  |  |  | 33.8 | 32.7 | 33.9 | 34.0 | 33.6 | 34.9 | 35.1 | top |  |
| 21 | Darkmoon Card: Heroism (19287) | 0.0 | 35.1 |  |  | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | top |  |
| 22 | Bolt's Charged Eyeball (280032) | 0.0 | 33.9 |  |  | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | 33.9 | top |  |
| 23 | Darkmoon Card: Maelstrom (19289) | 0.0 | 32.5 |  |  | 32.5 | 32.5 | 32.5 | 32.5 | 32.5 | 32.5 | 32.5 | top, guide |  |
| 24 | Second Wind (11819) | 15.3 | 15.6 |  |  | 31.0 | 30.4 | 31.0 | 31.0 | 30.9 | 31.5 | 31.6 | top |  |
| 25 | The Lion Horn of Stormwind (14557) | 10.7 |  |  |  | 10.7 | 10.9 | 10.8 | 20.0 | 26.6 | 6.7 | 6.3 | guide |  |
| 26 | Cannonball Runner (13382) | 5.1 |  |  |  | 5.1 | 26.4 | 5.4 | 5.2 | 5.2 | 5.2 | 5.3 | unvalued: unmodelled use |  |
| 27 | Infernal Lasso (219345) | 24.5 |  |  |  | 24.5 | 23.7 | 24.6 | 24.6 | 24.4 | 25.4 | 25.5 | top, unvalued: unmodelled use |  |
| 32 | Shen'dralar Relic (277559) | 20.4 |  |  |  | 20.4 | 22.5 | 20.4 | 19.3 | 19.1 | 20.7 | 21.9 | guide |  |
| 34 | Defiler's Talisman (20072) | 19.3 |  |  |  | 19.3 | 21.9 | 19.3 | 20.2 | 19.0 | 20.4 | 21.3 | unvalued: unmodelled use |  |
| 39 | Defiler's Talisman (21115) | 16.1 |  |  |  | 16.1 | 18.2 | 16.1 | 16.8 | 15.8 | 17.0 | 17.8 | unvalued: unmodelled use |  |
| 40 | Force of Will (11810) | 5.3 | 4.5 |  |  | 9.8 | 9.9 | 9.9 | 14.5 | 17.8 | 7.8 | 7.6 | guide |  |
| 41 | Smotts' Compass (4130) | 7.7 |  |  |  | 7.7 | 6.3 | 7.8 | 10.8 | 17.7 | 4.0 | 4.6 | guide |  |
| 42 | Mark of Tyranny (13966) | 7.7 |  |  |  | 7.7 | 6.3 | 7.8 | 10.8 | 17.7 | 4.0 | 4.6 | guide |  |
| 43 | Frostwolf Insignia Rank 3 (17906) | 7.7 |  |  |  | 7.7 | 6.3 | 7.8 | 10.8 | 17.7 | 4.0 | 4.6 | unvalued: unmodelled use |  |
| 44 | Frostwolf Insignia Rank 4 (17907) | 7.7 |  |  |  | 7.7 | 6.3 | 7.8 | 10.8 | 17.7 | 4.0 | 4.6 | unvalued: unmodelled use |  |
| 45 | Frostwolf Insignia Rank 5 (17908) | 7.7 |  |  |  | 7.7 | 6.3 | 7.8 | 10.8 | 17.7 | 4.0 | 4.6 | unvalued: unmodelled use |  |
| 46 | Arena Grand Master (19024) | 7.7 |  |  |  | 7.7 | 6.3 | 7.8 | 10.8 | 17.7 | 4.0 | 4.6 | guide: unmodelled use |  |
| 50 | Guardian Talisman (1490) | 14.5 |  |  |  | 14.5 | 16.4 | 14.5 | 15.2 | 14.2 | 15.3 | 16.0 | guide |  |
| 52 | Hyper-Radiant Flame Reflector (18638) | 15.2 |  |  |  | 15.2 | 15.5 | 15.2 | 10.4 | 12.5 | 13.9 | 15.2 | unvalued: unmodelled use |  |
| 58 | Glimmering Mithril Insignia (10418) | 10.4 |  |  |  | 10.4 | 11.4 | 10.4 | 9.3 | 9.5 | 9.9 | 10.2 | unvalued: unmodelled use |  |
| 60 | Smoking Heart of the Mountain (11811) | 6.0 |  |  |  | 6.0 | 6.1 | 6.0 | 4.2 | 4.9 | 5.4 | 5.9 | guide |  |
| 67 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.2 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 109 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (36 of 661 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 277.9 |  |  |  | 277.9 | 267.3 | 278.3 | 277.5 | 276.1 | 287.1 | 288.6 | top, current | yes |
| 2 | Flurry Axe (871) | 0.0 | 193.0 | 78.8 |  | 271.9 | 271.9 | 271.9 | 271.9 | 271.9 | 271.9 | 271.9 | top, guide |  |
| 3 | Blade of Necromancy (22332) | 220.9 |  | 29.7 |  | 250.5 | 242.7 | 250.8 | 250.7 | 249.5 | 258.2 | 259.5 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 172.4 |  | 28.2 |  | 200.6 | 196.6 | 200.8 | 201.3 | 199.6 | 206.9 | 208.4 | top, guide |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 143.2 |  | -1.8 |  | 141.4 | 138.2 | 141.5 | 142.0 | 140.6 | 146.6 | 147.9 | top |  |
| 6 | Eventide Blade (278221) | 336.6 |  | -221.5 |  | 115.1 | 105.2 | 115.4 | 116.0 | 115.2 | 128.1 | 131.4 | top |  |
| 7 | Hanzo Sword (8190) | 0.0 | 25.5 | 85.3 |  | 110.8 | 110.8 | 110.8 | 110.8 | 110.8 | 110.8 | 110.8 | top |  |
| 8 | The Jaw Breaker (22322) | 35.5 |  | 68.4 |  | 103.9 | 102.0 | 103.9 | 103.7 | 105.7 | 106.0 | 107.0 | top |  |
| 9 | Masterwork Stormhammer (12794) | 0.0 | 25.7 | 77.7 |  | 103.3 | 103.3 | 103.3 | 103.3 | 103.3 | 103.3 | 103.3 | top |  |
| 10 | Grave Scepter (15863) | 142.3 |  | -54.2 |  | 88.1 | 82.6 | 88.3 | 87.8 | 87.1 | 92.8 | 93.5 | top, guide |  |
| 11 | Soul Breaker (13408) | 0.0 | 21.6 | 52.8 |  | 74.4 | 74.4 | 74.4 | 74.4 | 74.4 | 74.4 | 74.4 | top |  |
| 12 | Silent Fang (13953) | 0.0 |  | 73.5 |  | 73.5 | 73.5 | 73.5 | 73.5 | 73.5 | 73.5 | 73.5 | top, unvalued: unmodelled chance on hit |  |
| 13 | Bone Slicing Hatchet (18737) | 36.5 |  | 26.4 |  | 62.9 | 61.0 | 63.1 | 65.0 | 69.1 | 60.3 | 60.1 | top |  |
| 14 | Swiftstrike Cudgel (11964) | 19.1 |  | 15.5 |  | 34.6 | 67.5 | 35.2 | 35.5 | 37.2 | 33.7 | 33.5 | top |  |
| 15 | Eluvi'tor (284042) | -0.0 |  | 66.0 |  | 66.0 | 66.0 | 66.0 | 66.0 | 66.0 | 66.0 | 66.0 | top |  |
| 16 | Felstone Reaver of the Channeler (15239, suffix 990622) | 172.4 |  | -117.6 |  | 54.8 | 50.8 | 55.0 | 55.5 | 53.8 | 61.1 | 62.6 | top |  |
| 17 | Ironfoe (11684) | 0.0 | 218.2 | -157.8 |  | 60.3 | 60.3 | 60.3 | 60.3 | 60.3 | 60.3 | 60.3 | top |  |
| 18 | Holy War Sword of the Channeler (15221, suffix 990630) | 189.3 |  | -147.5 |  | 41.8 | 37.5 | 42.0 | 42.7 | 40.8 | 48.8 | 50.4 | top |  |
| 19 | Mind Carver (18396) | 220.9 |  | -197.7 |  | 23.1 | 15.2 | 23.4 | 23.3 | 22.0 | 30.8 | 32.0 | top |  |
| 20 | Beastbreaker (278222) | 21.2 |  | 3.4 |  | 24.6 | 25.7 | 24.6 | 25.2 | 24.5 | 25.6 | 26.1 | top |  |
| 24 | Iceblade Hacker (13952) | 0.0 | 252.2 | -232.6 |  | 19.6 | 19.6 | 19.6 | 19.6 | 19.6 | 19.6 | 19.6 | top, guide |  |
| 34 | Greenhammer (279261) | 47.0 |  | -95.0 |  | -48.0 | -4.8 | -47.3 | -45.7 | -44.2 | -48.4 | -47.8 | guide |  |
| 41 | Fist of Stone (17733) | 17.7 |  | -48.8 |  | -31.1 | -28.7 | -31.1 | -30.2 | -31.4 | -30.1 | -29.2 | unvalued: unmodelled chance on hit |  |
| 42 | Hammer of the Fallen Thane (227935) | 217.9 |  | -257.8 |  | -39.9 | -47.0 | -39.6 | -40.0 | -41.6 | -32.6 | -31.2 | guide: unmodelled chance on hit |  |
| 45 | Mastersmith's Hammer (18048) | 234.9 |  | -308.2 |  | -73.4 | -36.2 | -72.5 | -72.2 | -74.4 | -64.9 | -62.9 | guide |  |
| 48 | Ironwood Blade (279259) | 40.6 |  | -123.6 |  | -83.0 | -38.4 | -82.4 | -81.7 | -83.1 | -80.9 | -79.8 | guide |  |
| 51 | Fist of Stone (17943) | 4.1 |  | -53.3 |  | -49.1 | -48.7 | -49.1 | -49.6 | -49.5 | -49.3 | -49.2 | unvalued: unmodelled chance on hit |  |
| 59 | Fist of the Damned (10804) | 2.7 |  | -79.3 |  | -76.6 | -76.5 | -76.6 | -74.3 | -72.6 | -77.6 | -77.7 | unvalued: unmodelled chance on hit |  |
| 61 | Elderwild Construction Hammer (281586) | 222.9 |  | -307.6 |  | -84.8 | -91.1 | -84.5 | -84.5 | -86.4 | -77.1 | -75.3 | guide |  |
| 66 | Jang'thraze the Protector (9380) | 0.0 |  | -95.9 |  | -95.9 | -95.9 | -95.9 | -95.9 | -95.9 | -95.9 | -95.9 | unvalued: unmodelled use, chance on hit |  |
| 67 | Jang'thraze the Protector (11086) | 0.0 |  | -95.9 |  | -95.9 | -95.9 | -95.9 | -95.9 | -95.9 | -95.9 | -95.9 | unvalued: unmodelled use, chance on hit |  |
| 69 | Arbiter's Blade (11784) | 204.8 |  | -327.5 |  | -122.7 | -98.1 | -122.1 | -122.0 | -123.9 | -115.5 | -113.8 | guide |  |
| 122 | Blade of Senseless Slaughter (284101) | 32.1 |  | -225.6 |  | -193.5 | -193.9 | -193.4 | -192.4 | -191.6 | -192.9 | -192.7 | unvalued: set not in the sim |  |
| 130 | Mass of McGowan (13006) | 30.0 |  | -236.5 |  | -206.5 | -204.9 | -206.5 | -205.7 | -206.8 | -204.7 | -203.9 | guide |  |
| 133 | Serenity (12781) | 0.0 |  | -216.9 |  | -216.9 | -216.9 | -216.9 | -216.9 | -216.9 | -216.9 | -216.9 | unvalued: unmodelled chance on hit |  |
| 148 | Demonfork (12621) | 0.0 |  | -255.2 |  | -255.2 | -255.2 | -255.2 | -255.2 | -255.2 | -255.2 | -255.2 | unvalued: unmodelled chance on hit |  |

## offhand (51 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 422.7 |  |  |  | 422.7 | 471.7 | 423.2 | 390.5 | 396.9 | 438.8 | 449.1 | top, top shield, current | yes |
| 2 | Evergreen Shield (279262) | 420.8 |  |  |  | 420.8 | 449.0 | 420.8 | 389.0 | 397.2 | 438.1 | 449.4 | top, top shield, guide |  |
| 3 | Skullflame Shield (1168) | 317.4 | 71.6 |  |  | 389.0 | 414.2 | 389.0 | 356.2 | 364.7 | 400.0 | 408.9 | top, top shield, guide |  |
| 4 | The Immovable Object (19321) | 372.1 |  |  |  | 372.1 | 401.1 | 372.1 | 340.2 | 348.8 | 401.5 | 411.2 | top, top shield, guide |  |
| 5 | Barrow Bastion (278992) | 378.2 |  |  |  | 378.2 | 407.7 | 378.5 | 356.6 | 374.8 | 385.8 | 396.3 | top, top shield |  |
| 6 | Intricately Runed Shield (18696) | 356.1 |  |  |  | 356.1 | 381.3 | 356.2 | 326.2 | 334.7 | 384.1 | 392.9 | top, top shield, guide |  |
| 7 | Draconian Aegis of the Legion (22336) | 363.9 |  |  |  | 363.9 | 387.4 | 364.0 | 335.6 | 341.7 | 378.8 | 387.5 | top, top shield, guide |  |
| 8 | Bulwark of Lost Seasons (278216) | 354.4 |  |  |  | 354.4 | 382.1 | 354.6 | 335.4 | 353.3 | 361.4 | 369.8 | top, top shield |  |
| 9 | Observer's Shield (18485) | 310.9 |  |  |  | 310.9 | 377.2 | 311.6 | 283.1 | 289.3 | 322.9 | 331.1 | top, top shield, guide |  |
| 10 | Barrier Shield (18499) | 347.3 |  |  |  | 347.3 | 369.8 | 347.4 | 316.8 | 345.3 | 352.8 | 359.5 | top, top shield, guide |  |
| 11 | Bloodfur Bulwark (280063) | 343.5 |  |  |  | 343.5 | 367.2 | 343.6 | 315.3 | 341.9 | 344.6 | 351.7 | top, top shield, guide |  |
| 12 | Plague Defiled Buckler (276456) | 336.7 |  |  |  | 336.7 | 359.9 | 336.7 | 309.9 | 315.5 | 350.4 | 358.8 | top, top shield |  |
| 13 | Avalanchion's Stony Hide (18673) | 326.5 |  |  |  | 326.5 | 353.1 | 326.5 | 299.1 | 305.5 | 347.3 | 356.2 | top |  |
| 14 | Petrified Bark Shield (18352) | 321.3 |  |  |  | 321.3 | 345.2 | 321.3 | 291.3 | 300.4 | 348.1 | 356.0 | top |  |
| 15 | Masterwork Shield of Blocking (10271, suffix 1678) | 336.2 |  |  |  | 336.2 | 354.3 | 336.4 | 309.8 | 354.8 | 307.4 | 311.9 | top, top shield |  |
| 15 | Masterwork Shield of Magic (10271, suffix 990400) | 333.0 |  |  |  | 333.0 | 352.9 | 333.0 | 306.4 | 312.8 | 347.2 | 354.7 | top |  |
| 16 | Hyperion Shield of Blocking (10367, suffix 1677) | 336.2 |  |  |  | 336.2 | 354.3 | 336.4 | 309.8 | 354.8 | 307.4 | 311.9 | top, top shield |  |
| 16 | Hyperion Shield of Magic (10367, suffix 990400) | 333.0 |  |  |  | 333.0 | 352.9 | 333.0 | 306.4 | 312.8 | 347.2 | 354.7 | top |  |
| 17 | Exalted Shield of Blocking (14982, suffix 1678) | 336.2 |  |  |  | 336.2 | 354.3 | 336.4 | 309.8 | 354.8 | 307.4 | 311.9 | top, top shield |  |
| 17 | Exalted Shield of Magic (14982, suffix 990400) | 333.0 |  |  |  | 333.0 | 352.9 | 333.0 | 306.4 | 312.8 | 347.2 | 354.7 | top |  |
| 18 | Triumphant Shield of Magic (15687, suffix 990400) | 333.0 |  |  |  | 333.0 | 352.9 | 333.0 | 306.4 | 312.8 | 347.2 | 354.7 | top |  |
| 19 | Draconian Deflector (12602) | 328.8 |  |  |  | 328.8 | 354.7 | 329.0 | 309.9 | 325.6 | 336.3 | 344.7 | top, guide |  |
| 20 | Mercurial Guard of Blocking (10158, suffix 1678) | 331.5 |  |  |  | 331.5 | 349.3 | 331.7 | 305.5 | 350.5 | 302.3 | 306.7 | top, top shield |  |
| 20 | Mercurial Guard of Magic (10158, suffix 990400) | 328.3 |  |  |  | 328.3 | 347.9 | 328.4 | 302.2 | 308.4 | 342.0 | 349.5 | top |  |
| 21 | Dreadguard's Protector (18756) | 325.5 |  |  |  | 325.5 | 349.3 | 325.5 | 297.7 | 304.0 | 339.5 | 347.8 | top |  |
| 22 | Rhombeard Protector (13205) | 326.3 |  |  |  | 326.3 | 347.3 | 326.4 | 297.7 | 304.5 | 338.6 | 346.4 | top |  |
| 25 | Sacred Protector (16998) | 318.0 |  |  |  | 318.0 | 344.1 | 318.0 | 290.3 | 295.8 | 331.0 | 339.8 | guide |  |
| 26 | Darrowshire Strongguard (14002) | 317.0 |  |  |  | 317.0 | 342.9 | 317.1 | 294.7 | 305.0 | 327.6 | 335.8 | guide |  |
| 27 | Demon Guard of Blocking (10366, suffix 1675) | 315.8 |  |  |  | 315.8 | 334.0 | 315.9 | 290.2 | 325.4 | 296.6 | 301.6 | top |  |
| 31 | Heroic Guard of Blocking (15887, suffix 1675) | 312.6 |  |  |  | 312.6 | 330.6 | 312.8 | 287.4 | 322.5 | 293.6 | 298.5 | top |  |
| 33 | Argent Defender (13243) | 310.1 |  |  |  | 310.1 | 336.1 | 310.1 | 282.6 | 288.5 | 323.1 | 331.6 | guide |  |
| 39 | Engraved Wall of Blocking (10363, suffix 1674) | 303.4 |  |  |  | 303.4 | 320.8 | 303.6 | 279.1 | 313.9 | 283.5 | 288.2 | top |  |
| 40 | Glorious Shield of Blocking (14973, suffix 1674) | 303.4 |  |  |  | 303.4 | 320.8 | 303.6 | 279.1 | 313.9 | 283.5 | 288.2 | top |  |
| 43 | Garrett Family Crest (13083) | 303.9 |  |  |  | 303.9 | 326.1 | 304.0 | 276.0 | 284.8 | 314.6 | 322.1 | guide |  |
| 47 | Blackskull Shield (1169) | 296.6 |  |  |  | 296.6 | 318.6 | 296.9 | 270.7 | 271.1 | 298.5 | 308.6 | guide |  |
| 92 | Therazane's Touch (19315) | 89.0 |  |  |  | 89.0 | 85.8 | 89.1 | 89.0 | 88.5 | 92.1 | 92.5 | top held |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 76.2 |  |  |  | 76.2 | 74.8 | 76.3 | 76.2 | 75.2 | 78.7 | 79.6 | top held, unvalued: unmodelled use |  |
| 94 | Tome of the Lost (22253) | 69.1 |  |  |  | 69.1 | 68.4 | 69.2 | 69.4 | 68.3 | 71.5 | 72.4 | top held |  |
| 95 | Spirit of Aquementas (11904) | 64.4 |  |  |  | 64.4 | 62.1 | 64.5 | 64.5 | 64.1 | 66.7 | 67.0 | top held |  |
| 96 | Obsidian Bauble (18316) | 63.4 |  |  |  | 63.4 | 60.3 | 63.5 | 62.9 | 63.7 | 65.7 | 66.4 | top held |  |
| 97 | Despair's End (278405) | 58.1 |  |  |  | 58.1 | 59.1 | 58.2 | 58.6 | 57.1 | 60.2 | 61.4 | top held |  |
| 98 | Skull of Burning Shadows (13524) | 18.7 |  |  |  | 18.7 | 61.3 | 19.3 | 16.2 | 17.4 | 18.2 | 19.0 | top held |  |
| 99 | High Councillor's Scepter of Magic (15941, suffix 990400) | 58.3 |  |  |  | 58.3 | 56.2 | 58.4 | 58.3 | 58.0 | 60.3 | 60.6 | top held |  |
| 100 | Master's Rod of Magic (15942, suffix 990400) | 58.3 |  |  |  | 58.3 | 56.2 | 58.4 | 58.3 | 58.0 | 60.3 | 60.6 | top held |  |
| 101 | Eternal Rod of Magic (15989, suffix 990400) | 58.3 |  |  |  | 58.3 | 56.2 | 58.4 | 58.3 | 58.0 | 60.3 | 60.6 | top held |  |
| 102 | Faintly Glowing Orb (279912) | 54.6 |  |  |  | 54.6 | 56.2 | 54.7 | 55.7 | 54.2 | 57.0 | 58.2 | top held |  |
| 103 | Scepter of Interminable Focus (22329) | 38.4 |  |  |  | 38.4 | 57.4 | 38.8 | 38.0 | 40.0 | 40.3 | 41.3 | top held |  |
| 106 | Astral Orb of Magic (15987, suffix 990410) | 55.2 |  |  |  | 55.2 | 53.2 | 55.3 | 55.3 | 54.9 | 57.1 | 57.4 | top held |  |
| 137 | Furbolg Medicine Pouch (16768) | 16.1 |  |  |  | 16.1 | 18.2 | 16.1 | 16.8 | 15.8 | 17.0 | 17.8 | unvalued: unmodelled use |  |
| 140 | Book of the Dead (13353) | 15.0 |  |  |  | 15.0 | 15.7 | 15.1 | 14.9 | 14.2 | 15.3 | 15.8 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -32.1 |  |  |  | -32.1 | -28.9 | -32.2 | -34.3 | -39.6 | -28.7 | -28.0 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 42.3 |  |  |  | 42.3 | 43.0 | 42.3 | 39.5 | 42.6 | 61.4 | 61.8 | top, current | yes |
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

