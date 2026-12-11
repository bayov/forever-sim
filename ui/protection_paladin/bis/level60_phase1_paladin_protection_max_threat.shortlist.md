# Shortlist: paladin_protection_max_threat

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1c7052a47f64d7766575`, in 13m6s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.5% (above 8% hit), Defense 330.0 (below 440 Defense), miss+dodge+parry+block 37.8% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 330.0 (below 440 Defense), miss+dodge+parry+block 37.8% (below uncrushable).

Weights per point (the six largest):

- current: Crit 36.8739, Expertise 32.4808, Block 19.6541, Parry 15.1417, Hit 10.6423, Dodge 9.4309
- below 8% hit: Hit 54.3353, Crit 34.6180, Expertise 32.9117, Block 17.0341, Parry 11.5049, Dodge 6.4139
- above 8% hit: Crit 36.9750, Expertise 32.5258, Block 19.7462, Parry 15.1936, Hit 11.3289, Dodge 9.6351
- below 440 Defense: Crit 37.2155, Expertise 33.2161, Block 10.6829, Hit 10.2298, Parry 4.2076, SpellPower 3.2783
- above 440 Defense: Crit 37.4339, Expertise 33.1180, Block 13.2429, Hit 10.0267, Parry 4.1821, SpellPower 3.2798
- below uncrushable: Crit 37.7495, Expertise 33.7238, Hit 10.2951, Dodge -5.6604, SpellPower 3.4080, SpellDamage 3.4080
- above uncrushable: Crit 37.6989, Expertise 33.7162, Hit 10.1412, Dodge -7.2383, SpellPower 3.4088, SpellDamage 3.4088

## head (51 of 2527 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 191.0 |  |  |  | 191.0 | 272.5 | 192.5 | 184.8 | 186.2 | 193.5 | 191.8 | top, current | yes |
| 2 | Lionheart Helm (12640) | 149.1 |  |  |  | 149.1 | 230.0 | 150.8 | 143.2 | 144.9 | 148.4 | 146.6 | top, guide |  |
| 3 | Justice Greathelm (280937) | 182.4 |  |  | 14.6 | 196.9 | 182.7 | 197.2 | 157.5 | 164.9 | 138.2 | 130.8 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Judgement Crown (16955) | 187.4 |  |  |  | 187.4 | 178.7 | 187.5 | 175.8 | 178.6 | 185.7 | 183.4 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Soulforge Greathelm (226976) | 154.8 |  |  | 21.5 | 176.3 | 167.8 | 176.4 | 166.6 | 169.1 | 173.8 | 171.9 | top |  |
| 6 | Mask of the Unforgiven (13404) | 91.5 |  |  |  | 91.5 | 173.6 | 93.0 | 79.3 | 79.6 | 73.9 | 71.6 | top |  |
| 7 | Vanguard Greathelm (279490) | 173.0 |  |  |  | 173.0 | 163.7 | 173.1 | 151.2 | 153.8 | 150.9 | 147.1 | top |  |
| 8 | Helm of the Murkwatch (278417) | 130.9 |  |  |  | 130.9 | 168.6 | 131.6 | 121.8 | 123.6 | 127.9 | 126.3 | top |  |
| 9 | Spellweaver's Turban (22267) | 122.1 |  |  |  | 122.1 | 162.1 | 122.9 | 121.4 | 121.4 | 126.0 | 125.8 | top |  |
| 10 | Helm of the Empty Vessel (278432) | 159.3 |  |  |  | 159.3 | 150.1 | 159.2 | 142.2 | 144.2 | 146.9 | 143.4 | top |  |
| 11 | Justice Crown (280930) | 144.1 |  |  | 13.4 | 157.5 | 150.5 | 157.5 | 147.2 | 149.6 | 155.1 | 153.1 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Mask of Festering Madness (278237) | 107.4 |  |  |  | 107.4 | 152.5 | 108.1 | 87.9 | 87.6 | 83.9 | 79.6 | top |  |
| 13 | Helm of the Executioner (22411) | 89.4 |  |  |  | 89.4 | 151.9 | 90.4 | 78.9 | 81.2 | 84.0 | 81.9 | top, guide |  |
| 14 | Helm of the Unbreakable (278315) | 151.8 |  |  |  | 151.8 | 146.1 | 151.9 | 130.9 | 133.1 | 127.6 | 123.6 | top |  |
| 15 | Blue Dragonscale Helm (252604) | 111.4 |  |  |  | 111.4 | 150.2 | 112.2 | 107.0 | 107.7 | 111.8 | 110.9 | top |  |
| 16 | Outlaw's Collar (279253) | 146.0 |  |  |  | 146.0 | 136.0 | 145.9 | 128.6 | 129.6 | 127.2 | 123.5 | top |  |
| 17 | Blessed Plate Helm (250593) | 121.8 |  |  | 23.0 | 144.8 | 140.5 | 144.9 | 139.0 | 140.7 | 145.4 | 144.1 | top |  |
| 18 | Soulforge Crown (226981) | 121.3 |  |  | 21.5 | 142.8 | 135.8 | 142.9 | 133.4 | 135.9 | 139.0 | 137.2 | top |  |
| 19 | Enriched Thorium Helm (250597) | 141.7 |  |  |  | 141.7 | 134.3 | 141.8 | 122.0 | 123.8 | 118.8 | 115.3 | top, guide |  |
| 20 | Soulforge Faceguard (226989) | 118.1 |  |  | 21.5 | 139.5 | 132.2 | 139.5 | 121.2 | 123.9 | 122.6 | 119.5 | top, guide |  |
| 21 | Carrion Scorpid Helm (18479) | 98.0 |  |  |  | 98.0 | 138.5 | 98.7 | 92.4 | 93.6 | 96.9 | 95.8 | top |  |
| 22 | Greathelm of the Colossus (278258) | 97.0 |  |  |  | 97.0 | 137.6 | 97.8 | 88.5 | 90.8 | 94.7 | 92.5 | top |  |
| 23 | Crown of the Blackmaw (278960) | 137.3 |  |  |  | 137.3 | 127.9 | 137.3 | 116.1 | 119.1 | 118.4 | 114.7 | top |  |
| 24 | Exalted Helmet of Magic (14979, suffix 990558) | 132.6 |  |  |  | 132.6 | 128.1 | 132.8 | 128.0 | 129.5 | 134.6 | 133.5 | top |  |
| 25 | Hyperion Helm of Magic (10388, suffix 990558) | 132.3 |  |  |  | 132.3 | 127.8 | 132.4 | 127.7 | 129.2 | 134.3 | 133.2 | top, guide |  |
| 26 | Starsong Circlet (278457) | 133.5 |  |  |  | 133.5 | 126.1 | 133.4 | 126.2 | 127.7 | 132.5 | 131.2 | top |  |
| 27 | Commander's Helm of Magic (10379, suffix 990568) | 128.3 |  |  |  | 128.3 | 123.9 | 128.5 | 123.9 | 125.3 | 130.2 | 129.2 | top |  |
| 28 | Crown of the Hollow Queen (278615) | 129.3 |  |  |  | 129.3 | 122.4 | 129.3 | 123.3 | 124.4 | 129.0 | 128.0 | top |  |
| 29 | Moon Guard Warhelm (278524) | 126.8 |  |  |  | 126.8 | 120.5 | 126.9 | 120.1 | 122.3 | 125.0 | 123.6 | top |  |
| 30 | Triumphant Skullcap of Magic (15684, suffix 990558) | 121.8 |  |  |  | 121.8 | 117.7 | 122.0 | 119.4 | 120.3 | 125.0 | 124.4 | top |  |
| 31 | Masterwork Circlet of Magic (10272, suffix 990558) | 121.6 |  |  |  | 121.6 | 117.5 | 121.8 | 119.2 | 120.1 | 124.8 | 124.2 | top |  |
| 40 | Grand Crusader's Helm (18718) | 118.9 |  |  |  | 118.9 | 114.5 | 118.8 | 110.5 | 112.8 | 117.2 | 115.5 | guide |  |
| 64 | Lightforge Helm (16727) | 86.6 |  |  | 22.5 | 109.1 | 102.8 | 109.0 | 95.1 | 97.2 | 98.3 | 95.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Helm of Valor (16731) | 98.3 |  |  | 8.3 | 106.6 | 101.3 | 106.4 | 91.6 | 93.8 | 94.8 | 91.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Justice Headpiece (280936) | 99.1 |  |  | 7.4 | 106.5 | 100.9 | 106.4 | 95.2 | 97.8 | 101.0 | 99.0 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 78 | Coif of Elements (16667) | 82.2 |  |  | 22.4 | 104.7 | 99.7 | 104.7 | 97.9 | 99.3 | 102.2 | 101.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Beaststalker's Cap (16677) | 85.4 |  |  | 7.0 | 92.4 | 85.2 | 92.3 | 75.0 | 75.6 | 73.0 | 69.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Shadowcraft Cap (16707) | 83.8 |  |  | 7.0 | 90.8 | 84.8 | 90.7 | 75.8 | 76.0 | 73.6 | 70.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Dreadmist Mask (16698) | 69.6 |  |  | 21.0 | 90.6 | 86.0 | 90.6 | 85.8 | 86.6 | 88.9 | 88.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Enchanted Thorium Helm (12620) | 89.7 |  |  |  | 89.7 | 83.6 | 89.7 | 67.7 | 69.6 | 61.4 | 57.5 | guide |  |
| 115 | The Black Helm (276071) | 87.8 |  |  |  | 87.8 | 82.0 | 87.8 | 67.3 | 69.2 | 62.3 | 58.6 | guide |  |
| 122 | Imperial Plate Helm (12427) | 67.2 |  |  | 15.1 | 82.3 | 79.5 | 82.2 | 74.3 | 76.5 | 78.9 | 77.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 124 | Savage Gladiator Helm (11729) | 81.5 |  |  |  | 81.5 | 76.5 | 81.4 | 67.8 | 69.1 | 68.5 | 65.7 | unvalued: set not in the sim |  |
| 128 | The Postmaster's Band (13390) | 67.7 |  |  | 11.7 | 79.4 | 74.8 | 79.4 | 75.5 | 76.0 | 78.4 | 77.8 | set partner |  |
| 131 | Defias Enforcer's Mask (287019) | 77.5 |  |  |  | 77.5 | 75.9 | 77.4 | 73.1 | 74.3 | 76.1 | 75.3 | unvalued: set not in the sim |  |
| 132 | Magister's Crown (16686) | 55.5 |  |  | 21.0 | 76.5 | 71.9 | 76.5 | 72.2 | 72.7 | 74.6 | 74.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Wildheart Cowl (16720) | 46.3 |  |  | 26.6 | 72.9 | 69.4 | 72.9 | 68.4 | 69.2 | 70.8 | 70.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 66.3 |  |  |  | 66.3 | 61.2 | 66.4 | 45.4 | 47.0 | 37.9 | 34.2 | guide |  |
| 153 | Devout Crown (16693) | 44.7 |  |  | 21.0 | 65.7 | 62.0 | 65.7 | 61.1 | 61.8 | 63.2 | 62.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Cowl (20408) | 3.2 |  |  |  | 3.2 | 3.1 | 3.2 | 2.5 | 2.7 | 2.8 | 2.7 | unvalued: set not in the sim |  |
| 227 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 76.6 |  |  |  | 76.6 | 115.9 | 77.3 | 69.6 | 70.6 | 70.2 | 68.3 | top |  |
| 2 | King's Covenant (278495) | 89.7 |  |  |  | 89.7 | 112.3 | 90.2 | 89.2 | 89.0 | 92.5 | 92.4 | top |  |
| 3 | Skywarden Pendant (278298) | 51.7 |  |  |  | 51.7 | 92.0 | 52.3 | 43.0 | 42.5 | 40.7 | 38.7 | top |  |
| 4 | Nacreous Shell Necklace (22403) | 49.1 |  |  |  | 49.1 | 90.6 | 49.7 | 46.9 | 47.0 | 48.6 | 48.2 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 35.2 |  |  |  | 35.2 | 89.7 | 36.1 | 26.1 | 25.9 | 20.6 | 19.0 | top, guide |  |
| 6 | Orb of the Darkmoon (19426) | 83.9 |  |  |  | 83.9 | 80.9 | 83.9 | 82.0 | 82.6 | 85.6 | 85.3 | top, guide |  |
| 7 | Gorget of Remorse (278475) | 58.5 |  |  |  | 58.5 | 79.0 | 58.8 | 56.2 | 56.6 | 58.5 | 57.9 | top |  |
| 8 | Star of Mystaria (12103) | 22.7 |  |  |  | 22.7 | 78.5 | 23.5 | 20.4 | 20.4 | 20.9 | 20.5 | top |  |
| 9 | Great Bear's Mark (278323) | 76.3 |  |  |  | 76.3 | 73.6 | 76.4 | 67.6 | 67.7 | 63.8 | 62.1 | top, current | yes |
| 10 | Pendant of Celerity (22340) | 33.8 |  |  |  | 33.8 | 75.3 | 34.5 | 28.5 | 27.7 | 26.3 | 25.0 | top |  |
| 11 | Beads of Ogre Might (22150) | 31.8 |  |  |  | 31.8 | 74.6 | 32.4 | 30.0 | 30.2 | 31.1 | 30.7 | top |  |
| 12 | Whisperchain Amulet (278453) | 70.7 |  |  |  | 70.7 | 67.1 | 70.8 | 69.2 | 69.9 | 71.2 | 70.9 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 69.1 |  |  |  | 69.1 | 63.9 | 69.1 | 58.0 | 57.3 | 55.0 | 52.4 | top |  |
| 14 | Emberfury Talisman (12929) | 68.1 |  |  |  | 68.1 | 64.6 | 68.2 | 65.6 | 66.9 | 68.1 | 67.5 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 24.9 |  |  |  | 24.9 | 67.8 | 25.5 | 21.9 | 22.3 | 22.8 | 22.3 | top |  |
| 16 | Riptide Pendant (278933) | 66.3 |  |  |  | 66.3 | 62.8 | 66.3 | 64.7 | 65.4 | 66.8 | 66.4 | top |  |
| 17 | Sentimental Locket (276740) | 20.6 |  |  |  | 20.6 | 63.9 | 21.3 | 20.2 | 20.0 | 20.8 | 20.6 | top |  |
| 18 | Eskhandar's Collar (18205) | 61.7 |  |  |  | 61.7 | 55.6 | 61.9 | 51.5 | 51.5 | 45.6 | 43.5 | top |  |
| 19 | Seed of Unreason (278271) | 57.0 |  |  |  | 57.0 | 54.1 | 57.1 | 57.5 | 57.7 | 58.8 | 58.8 | top |  |
| 20 | Shockseed Amulet (278546) | 55.1 |  |  |  | 55.1 | 50.5 | 55.1 | 52.3 | 52.9 | 53.8 | 53.2 | top |  |
| 21 | Mark of Fordring (15411) | 51.4 |  |  |  | 51.4 | 48.7 | 51.5 | 51.8 | 52.1 | 53.0 | 52.9 | top |  |
| 22 | Beads of Ogre Mojo (22149) | 52.1 |  |  |  | 52.1 | 49.2 | 52.1 | 50.2 | 50.5 | 52.4 | 52.1 | top, guide |  |
| 23 | Conqueror's Pendant (270126) | 51.3 |  |  |  | 51.3 | 48.9 | 51.3 | 49.7 | 50.0 | 51.8 | 51.6 | top |  |
| 24 | Oath of Elune (278538) | 50.9 |  |  |  | 50.9 | 44.7 | 51.1 | 33.1 | 32.6 | 21.3 | 18.0 | top |  |
| 25 | Lady Maye's Pendant (14558) | 50.1 |  |  |  | 50.1 | 46.6 | 50.1 | 47.1 | 47.5 | 49.2 | 48.8 | top |  |
| 26 | Archlight Talisman (15856) | 49.6 |  |  |  | 49.6 | 47.0 | 49.6 | 47.6 | 48.0 | 49.7 | 49.4 | top, guide |  |
| 27 | Illegible Dogtags (274384) | 48.6 |  |  |  | 48.6 | 46.5 | 48.6 | 47.6 | 47.8 | 49.6 | 49.4 | top |  |
| 28 | Evil Eye Pendant (18381) | 49.2 |  |  |  | 49.2 | 43.6 | 49.4 | 32.8 | 31.3 | 20.7 | 17.4 | top |  |
| 29 | Museum Keeper's Chain (281636) | 48.6 |  |  |  | 48.6 | 45.9 | 48.5 | 46.2 | 46.6 | 48.2 | 47.9 | top |  |
| 32 | Tempest Talisman (18317) | 44.4 |  |  |  | 44.4 | 41.4 | 44.5 | 44.4 | 44.6 | 45.2 | 45.2 | top |  |
| 36 | Talisman of Evasion (13177) | 40.4 |  |  |  | 40.4 | 33.6 | 40.7 | 20.9 | 19.0 | 4.3 | 0.4 | guide |  |
| 53 | Verek's Collar (11755) | 31.8 |  |  |  | 31.8 | 27.1 | 32.0 | 18.8 | 18.0 | 8.6 | 6.2 | guide |  |
| 59 | Medallion of Grand Marshal Morris (13091) | 28.4 |  |  |  | 28.4 | 24.6 | 28.6 | 14.0 | 13.4 | 2.0 | -0.4 | guide |  |
| 76 | Drakefire Amulet (16309) | 17.2 |  |  |  | 17.2 | 16.3 | 17.0 | 12.3 | 14.2 | 14.4 | 13.3 | guide |  |
| 90 | Lei of Lilies (1315) | 11.0 |  |  |  | 11.0 | 10.4 | 10.9 | 9.0 | 9.5 | 9.6 | 9.3 | unvalued: unmodelled use |  |
| 93 | Lady Alizabeth's Pendant (13002) | 8.8 |  |  |  | 8.8 | 8.3 | 8.7 | 7.2 | 7.6 | 7.7 | 7.5 | guide |  |

## shoulder (53 of 2195 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Spaulders (280929) | 112.4 |  |  | 13.4 | 125.8 | 164.7 | 126.5 | 116.8 | 118.8 | 122.9 | 121.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Thundercrest Pauldrons (278297) | 127.8 |  |  |  | 127.8 | 163.8 | 128.6 | 104.7 | 105.6 | 99.2 | 94.4 | top |  |
| 3 | Pauldrons of the Hollow God (278431) | 90.9 |  |  |  | 90.9 | 151.8 | 91.9 | 83.1 | 84.2 | 87.1 | 85.7 | top |  |
| 4 | Justice Spaulders (273910) | 103.3 |  |  | 13.4 | 116.8 | 151.7 | 117.4 | 108.5 | 110.3 | 114.1 | 112.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Auroral Epaulets (278607) | 106.6 |  |  |  | 106.6 | 145.3 | 107.4 | 103.7 | 103.9 | 107.9 | 107.3 | top |  |
| 6 | Dreamless Sky Epaulets (278441) | 97.0 |  |  |  | 97.0 | 136.0 | 97.7 | 92.5 | 93.0 | 96.3 | 95.6 | top |  |
| 7 | Soulforge Spaulders (226969) | 112.3 |  |  | 21.5 | 133.8 | 130.3 | 133.8 | 126.6 | 128.5 | 132.0 | 130.5 | top, current | yes |
| 8 | Lightforge Spaulders (16729) | 75.8 |  |  | 22.5 | 98.2 | 133.4 | 98.8 | 87.1 | 88.7 | 89.9 | 87.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Pauldrons of Zin-Azshari (278526) | 133.0 |  |  |  | 133.0 | 127.0 | 133.0 | 124.3 | 126.4 | 131.6 | 129.8 | top |  |
| 10 | Darkspear Mantle (272107) | 130.3 |  |  |  | 130.3 | 124.4 | 130.3 | 120.5 | 123.4 | 126.6 | 124.7 | top |  |
| 11 | Soulforge Pauldrons (226987) | 106.8 |  |  | 21.5 | 128.3 | 119.9 | 128.4 | 103.4 | 107.8 | 93.0 | 88.4 | top, guide |  |
| 12 | Darkspear Epaulets (272106) | 128.3 |  |  |  | 128.3 | 118.9 | 128.3 | 110.0 | 110.1 | 106.5 | 102.2 | top |  |
| 13 | Defiler's Plate Spaulders (20212) | 114.7 |  |  | 11.3 | 126.1 | 119.3 | 126.0 | 108.3 | 109.9 | 109.6 | 105.6 | top |  |
| 14 | Spaulders of Lost Paths (278421) | 86.7 |  |  |  | 86.7 | 122.3 | 87.5 | 65.2 | 64.3 | 55.5 | 50.8 | top |  |
| 15 | Darkspear Pauldrons (272105) | 120.0 |  |  |  | 120.0 | 110.9 | 120.0 | 103.4 | 103.0 | 99.2 | 95.2 | top |  |
| 16 | Spaulders of the King's Hunt (278410) | 80.9 |  |  |  | 80.9 | 118.7 | 81.5 | 66.1 | 66.8 | 65.6 | 62.5 | top |  |
| 17 | Drake Root Pauldrons (278394) | 116.7 |  |  |  | 116.7 | 107.8 | 116.7 | 92.2 | 93.6 | 90.3 | 85.6 | top |  |
| 18 | Skyhowl Spaulder (278959) | 113.7 |  |  |  | 113.7 | 107.5 | 113.9 | 109.8 | 110.6 | 115.3 | 114.3 | top |  |
| 19 | Justice Epaulets (280935) | 107.1 |  |  | 7.4 | 114.4 | 108.5 | 114.5 | 105.4 | 107.9 | 110.4 | 108.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Justice Pauldrons (280942) | 99.8 |  |  | 14.6 | 114.3 | 107.9 | 114.4 | 97.3 | 99.4 | 96.4 | 93.4 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 21 | Darkspear Spaulders (272108) | 111.4 |  |  |  | 111.4 | 106.0 | 111.4 | 100.9 | 104.0 | 106.5 | 104.4 | top |  |
| 22 | Truestrike Shoulders (12927) | 46.9 |  |  |  | 46.9 | 111.1 | 47.9 | 43.1 | 43.6 | 44.9 | 44.1 | top |  |
| 23 | Defiler's Lamellar Spaulders (20184) | 110.9 |  |  |  | 110.9 | 103.6 | 110.9 | 93.6 | 94.8 | 94.5 | 90.7 | top |  |
| 24 | Justice Pauldrons (273918) | 95.2 |  |  | 14.6 | 109.8 | 103.7 | 109.8 | 93.6 | 95.5 | 92.5 | 89.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 25 | Justice Epaulets (273914) | 99.4 |  |  | 7.4 | 106.8 | 101.2 | 106.9 | 98.6 | 100.9 | 103.2 | 101.6 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 26 | Stockade Pauldrons (14552) | 105.7 |  |  |  | 105.7 | 99.0 | 105.8 | 84.0 | 85.5 | 76.6 | 72.8 | top, guide |  |
| 27 | Blessed Plate Pauldrons (250586) | 82.6 |  |  | 23.0 | 105.6 | 102.6 | 105.6 | 100.6 | 102.1 | 105.1 | 104.1 | top |  |
| 28 | Hyperion Pauldrons of Magic (10390, suffix 990447) | 104.3 |  |  |  | 104.3 | 100.7 | 104.4 | 100.0 | 101.4 | 105.3 | 104.4 | top |  |
| 30 | Crystalline Pauldrons (279904) | 102.1 |  |  |  | 102.1 | 97.7 | 102.1 | 95.9 | 97.7 | 100.6 | 99.4 | top |  |
| 32 | Mantle of the Timbermaw (19050) | 97.9 |  |  |  | 97.9 | 92.5 | 98.0 | 97.0 | 97.3 | 100.1 | 99.8 | top |  |
| 33 | Savage Gladiator Shoulders (277117) | 56.6 |  |  |  | 56.6 | 98.4 | 57.2 | 50.5 | 51.8 | 53.6 | 52.3 | unvalued: set not in the sim |  |
| 34 | Exalted Epaulets of Magic (14981, suffix 990454) | 97.4 |  |  |  | 97.4 | 94.1 | 97.5 | 93.2 | 94.5 | 98.2 | 97.3 | top |  |
| 35 | Commander's Pauldrons of Magic (10383, suffix 990454) | 97.0 |  |  |  | 97.0 | 93.7 | 97.2 | 92.9 | 94.2 | 97.9 | 97.0 | top |  |
| 37 | Masterwork Pauldrons of Magic (10274, suffix 990447) | 94.4 |  |  |  | 94.4 | 91.2 | 94.5 | 92.1 | 92.9 | 96.6 | 96.0 | top |  |
| 38 | Triumphant Shoulder Pads of Magic (15686, suffix 990447) | 94.4 |  |  |  | 94.4 | 91.2 | 94.5 | 92.1 | 92.9 | 96.6 | 96.0 | top |  |
| 41 | Spaulders of Valor (16733) | 87.1 |  |  | 8.3 | 95.4 | 89.7 | 95.4 | 77.7 | 79.0 | 74.7 | 71.2 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Soulforge Epaulets (226979) | 63.8 |  |  | 21.5 | 85.3 | 81.7 | 85.3 | 77.1 | 79.1 | 81.1 | 79.6 | set partner |  |
| 71 | Warder's Pauldrons (250578) | 83.4 |  |  |  | 83.4 | 77.5 | 83.5 | 64.0 | 64.8 | 55.3 | 51.9 | guide |  |
| 72 | Slamshot Shoulders (13166) | 63.3 |  |  |  | 63.3 | 82.7 | 63.5 | 54.2 | 56.5 | 58.2 | 56.5 | guide |  |
| 82 | Shadowcraft Spaulders (16708) | 69.3 |  |  | 7.0 | 76.3 | 79.5 | 76.4 | 62.5 | 62.0 | 58.6 | 55.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Mantle (16701) | 57.0 |  |  | 21.0 | 78.0 | 74.6 | 78.0 | 73.9 | 74.6 | 76.5 | 75.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Ebonsteel Spaulders (12557) | 77.3 |  |  |  | 77.3 | 73.0 | 77.2 | 64.3 | 66.1 | 66.3 | 63.6 | guide |  |
| 95 | Bile-etched Spaulders (18384) | 75.6 |  |  |  | 75.6 | 70.1 | 75.7 | 59.1 | 60.3 | 54.6 | 51.5 | guide |  |
| 98 | Defiler's Epaulets (20176) | 70.5 |  |  | 3.9 | 74.4 | 69.5 | 74.4 | 67.8 | 69.1 | 71.3 | 70.4 | set partner |  |
| 100 | Stormshroud Shoulders (15058) | 65.8 |  |  | 8.1 | 73.9 | 67.7 | 74.2 | 62.9 | 63.2 | 57.4 | 55.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Wildheart Spaulders (16718) | 42.2 |  |  | 26.6 | 68.8 | 65.7 | 68.8 | 64.7 | 65.4 | 66.8 | 66.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Beaststalker's Mantle (16679) | 58.7 |  |  | 7.0 | 65.7 | 61.2 | 65.6 | 53.9 | 54.8 | 53.7 | 51.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Imperial Plate Shoulders (12428) | 48.3 |  |  | 15.1 | 63.3 | 61.4 | 63.3 | 57.3 | 59.0 | 60.7 | 59.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 141 | Pauldrons of Elements (16669) | 39.9 |  |  | 22.4 | 62.4 | 59.0 | 62.3 | 56.0 | 57.3 | 58.6 | 57.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Mantle (16689) | 39.6 |  |  | 21.0 | 60.6 | 57.3 | 60.7 | 57.6 | 58.0 | 59.4 | 58.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Defias Enforcer's Shoulderpads (276741) | 54.2 |  |  |  | 54.2 | 51.5 | 54.2 | 50.7 | 51.7 | 52.9 | 52.3 | unvalued: set not in the sim |  |
| 172 | Devout Mantle (16695) | 24.2 |  |  | 21.0 | 45.2 | 42.6 | 45.2 | 42.6 | 42.8 | 43.7 | 43.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 2.9 |  |  |  | 2.9 | 2.8 | 2.9 | 2.3 | 2.5 | 2.6 | 2.5 | unvalued: set not in the sim |  |

## back (34 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 85.7 |  |  |  | 85.7 | 130.2 | 86.4 | 82.4 | 82.7 | 85.6 | 85.0 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 66.6 |  |  |  | 66.6 | 107.7 | 67.3 | 65.4 | 65.3 | 67.8 | 67.5 | top, guide |  |
| 3 | Eskhandar's Pelt (18204) | 66.5 |  |  |  | 66.5 | 107.0 | 67.2 | 63.0 | 63.8 | 64.7 | 64.0 | top |  |
| 4 | Cloak of the Unerring (278412) | 63.8 |  |  |  | 63.8 | 104.4 | 64.4 | 57.2 | 57.3 | 57.8 | 56.2 | top |  |
| 5 | Sapphiron Drape (17078) | 84.9 |  |  |  | 84.9 | 80.5 | 85.0 | 82.4 | 83.0 | 85.5 | 85.1 | top |  |
| 6 | Omenfur Pelt (278962) | 67.0 |  |  |  | 67.0 | 84.0 | 67.3 | 54.5 | 54.2 | 51.6 | 48.8 | top |  |
| 7 | Cloak of the Verdant Conclave (278446) | 80.2 |  |  |  | 80.2 | 76.8 | 80.2 | 68.3 | 68.4 | 62.1 | 59.9 | top |  |
| 8 | Howler's Furs (272414) | 37.4 |  |  |  | 37.4 | 80.0 | 38.1 | 35.0 | 35.3 | 36.4 | 36.0 | top |  |
| 9 | Stalwart Cloak (272415) | 32.0 |  |  |  | 32.0 | 74.7 | 32.6 | 27.7 | 28.5 | 29.2 | 28.3 | top, guide |  |
| 10 | Decayer's Drape (278270) | 27.3 |  |  |  | 27.3 | 68.8 | 28.0 | 24.7 | 24.8 | 25.9 | 25.1 | top |  |
| 11 | Drape of the Black Thorn (278215) | 67.0 |  |  |  | 67.0 | 63.3 | 67.0 | 63.3 | 64.5 | 65.5 | 64.8 | top |  |
| 12 | Regal Direhorn Drape (280045) | 63.6 |  |  |  | 63.6 | 61.2 | 63.6 | 61.2 | 61.8 | 64.0 | 63.6 | top, guide |  |
| 13 | Master's Cloak of Magic (10249, suffix 990410) | 60.8 |  |  |  | 60.8 | 58.7 | 60.8 | 60.6 | 60.7 | 63.1 | 63.0 | top |  |
| 14 | Adventurer's Cape of Magic (10258, suffix 990410) | 60.8 |  |  |  | 60.8 | 58.7 | 60.8 | 60.6 | 60.7 | 63.1 | 63.0 | top |  |
| 15 | Masterwork Cape of Magic (10267, suffix 990410) | 60.8 |  |  |  | 60.8 | 58.7 | 60.8 | 60.6 | 60.7 | 63.1 | 63.0 | top |  |
| 16 | Supreme Cape of Magic (15437, suffix 990410) | 60.8 |  |  |  | 60.8 | 58.7 | 60.8 | 60.6 | 60.7 | 63.1 | 63.0 | top |  |
| 17 | Frostwolf Advisor's Cloak (19085) | 60.0 |  |  |  | 60.0 | 57.7 | 59.9 | 57.5 | 58.2 | 60.2 | 59.8 | top |  |
| 18 | Shifting Cloak (18511) | 60.0 |  |  |  | 60.0 | 52.7 | 60.1 | 41.9 | 40.6 | 31.4 | 27.5 | top, guide |  |
| 19 | Cloak of Flames (3475) | 16.1 |  |  |  | 16.1 | 59.5 | 16.7 | 13.8 | 14.4 | 14.8 | 14.1 | top |  |
| 20 | Phantom Commander Cloak (278259) | 59.0 |  |  |  | 59.0 | 54.0 | 59.1 | 47.9 | 46.8 | 43.3 | 40.6 | top |  |
| 21 | Hide of the Wild (18510) | 58.6 |  |  |  | 58.6 | 55.6 | 58.6 | 56.1 | 56.6 | 58.7 | 58.3 | top |  |
| 22 | Shroud of Bygone Thrones (278514) | 58.6 |  |  |  | 58.6 | 53.9 | 58.5 | 49.8 | 49.8 | 49.1 | 47.2 | top |  |
| 23 | Fel Cape (279269) | 56.9 |  |  |  | 56.9 | 53.7 | 56.9 | 53.6 | 54.7 | 55.4 | 54.8 | top, guide |  |
| 24 | High Councillor's Cloak of Magic (10138, suffix 990225) | 54.2 |  |  |  | 54.2 | 52.4 | 54.2 | 54.0 | 54.1 | 56.2 | 56.2 | top |  |
| 25 | Mighty Cloak of Magic (10148, suffix 990225) | 54.2 |  |  |  | 54.2 | 52.4 | 54.2 | 54.0 | 54.1 | 56.2 | 56.2 | top |  |
| 26 | Mercurial Cloak of Magic (10159, suffix 990225) | 54.2 |  |  |  | 54.2 | 52.4 | 54.2 | 54.0 | 54.1 | 56.2 | 56.2 | top |  |
| 27 | Eternal Cloak of Magic (14331, suffix 990225) | 54.2 |  |  |  | 54.2 | 52.4 | 54.2 | 54.0 | 54.1 | 56.2 | 56.2 | top |  |
| 28 | Triumphant Cloak of Magic (15681, suffix 990225) | 54.2 |  |  |  | 54.2 | 52.4 | 54.2 | 54.0 | 54.1 | 56.2 | 56.2 | top |  |
| 29 | Elegant Cloak of Magic (10212, suffix 990225) | 54.1 |  |  |  | 54.1 | 52.3 | 54.2 | 53.9 | 54.1 | 56.2 | 56.1 | top |  |
| 32 | Chromatic Cloak (18509) | 55.2 |  |  |  | 55.2 | 52.1 | 55.2 | 50.8 | 52.8 | 53.4 | 52.3 | top |  |
| 60 | Cloak of the Tidemistress (276737) | 24.2 |  |  |  | 24.2 | 45.2 | 24.5 | 20.6 | 21.4 | 21.8 | 21.2 | guide |  |
| 80 | Redoubt Cloak (18495) | 33.3 |  |  |  | 33.3 | 29.9 | 33.3 | 20.7 | 20.9 | 13.2 | 11.1 | guide |  |
| 84 | Horseman's Unyielding Shroud (284100) | 31.6 |  |  |  | 31.6 | 30.2 | 31.5 | 28.7 | 29.4 | 30.3 | 29.8 | unvalued: set not in the sim |  |
| 93 | Bloodmoon Cloak (12967) | 27.1 |  |  |  | 27.1 | 25.1 | 27.1 | 19.4 | 20.1 | 17.0 | 15.7 | guide |  |

## chest (55 of 3256 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Convergence Plate (278500) | 208.2 |  |  |  | 208.2 | 197.6 | 208.2 | 188.6 | 191.4 | 196.1 | 191.9 | top |  |
| 2 | Soulforge Breastplate (226973) | 174.4 |  |  | 21.5 | 195.9 | 187.1 | 196.0 | 185.1 | 188.1 | 193.5 | 191.3 | top |  |
| 3 | Justice Breastplate (280928) | 180.5 |  |  | 13.4 | 193.9 | 188.2 | 193.9 | 182.8 | 185.7 | 191.4 | 189.0 | top, current: Justice Battlegear: 3 piece bonus not modelled | yes |
| 4 | Scarletfang Vest (278935) | 112.2 |  |  |  | 112.2 | 190.7 | 113.6 | 93.2 | 91.4 | 87.1 | 82.2 | top |  |
| 5 | Justice Chestguard (280941) | 172.9 |  |  | 14.6 | 187.5 | 173.6 | 187.7 | 146.6 | 154.4 | 127.3 | 119.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Ritualforged Breastplate (280210) | 187.1 |  |  |  | 187.1 | 177.7 | 187.1 | 170.1 | 171.2 | 173.3 | 169.4 | top |  |
| 7 | Soulforge Chestguards (226992) | 164.5 |  |  | 21.5 | 185.9 | 178.7 | 186.0 | 166.7 | 169.4 | 167.9 | 164.4 | top, guide |  |
| 8 | Robes of Dark Summons (280057) | 107.3 |  |  |  | 107.3 | 182.7 | 108.5 | 103.3 | 103.8 | 107.3 | 106.5 | top |  |
| 9 | Dawn Armor (252483) | 142.6 |  |  |  | 142.6 | 175.6 | 143.4 | 122.7 | 121.1 | 115.7 | 110.7 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 133.4 |  |  |  | 133.4 | 168.4 | 134.0 | 113.1 | 112.7 | 109.9 | 105.2 | top |  |
| 11 | Chain of the Dark Elder (278314) | 168.2 |  |  |  | 168.2 | 158.3 | 168.3 | 154.0 | 154.1 | 156.2 | 152.7 | top |  |
| 12 | Warplate of Burden (278452) | 163.0 |  |  |  | 163.0 | 153.5 | 163.2 | 146.2 | 147.4 | 147.8 | 143.6 | top |  |
| 13 | Breastplate of the Drowned Moon (278931) | 156.7 |  |  |  | 156.7 | 148.5 | 156.8 | 147.1 | 149.4 | 154.3 | 152.6 | top |  |
| 14 | Dynastic Breastplate (279486) | 156.2 |  |  |  | 156.2 | 148.7 | 156.3 | 144.0 | 147.7 | 151.7 | 149.1 | top |  |
| 15 | Furbolg Rib Protector (280084) | 95.8 |  |  |  | 95.8 | 155.5 | 96.7 | 79.1 | 79.3 | 77.1 | 73.3 | top |  |
| 16 | Tunic of the Restless (278449) | 114.1 |  |  |  | 114.1 | 149.7 | 114.7 | 92.9 | 92.5 | 88.3 | 83.6 | top |  |
| 17 | Savage Gladiator Chain (11726) | 148.8 |  |  |  | 148.8 | 139.8 | 148.9 | 135.2 | 136.7 | 136.9 | 133.7 | top, unvalued: set not in the sim |  |
| 18 | Cuirass of the Broken Oath (278275) | 147.0 |  |  |  | 147.0 | 135.6 | 147.1 | 124.9 | 125.8 | 122.9 | 118.1 | top |  |
| 19 | Vest of the Lightless Sky (278509) | 146.3 |  |  |  | 146.3 | 137.3 | 146.3 | 131.5 | 132.3 | 132.0 | 128.5 | top |  |
| 20 | Justice Tunic (280934) | 138.8 |  |  | 7.4 | 146.2 | 138.2 | 146.3 | 133.9 | 137.2 | 140.7 | 138.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 21 | Wildfang Chainmail (278544) | 110.5 |  |  |  | 110.5 | 145.3 | 111.1 | 89.5 | 90.0 | 87.5 | 83.0 | top |  |
| 22 | Breastplate of the Chromatic Flight (12895) | 144.9 |  |  |  | 144.9 | 135.6 | 144.9 | 115.4 | 118.3 | 112.0 | 105.9 | top, guide |  |
| 23 | Scales of the Devourer (282027) | 144.1 |  |  |  | 144.1 | 136.9 | 144.1 | 130.3 | 131.4 | 133.1 | 130.0 | top |  |
| 24 | Hyperion Armor of Magic (10384, suffix 990589) | 142.1 |  |  |  | 142.1 | 137.3 | 142.3 | 136.2 | 138.1 | 143.5 | 142.2 | top |  |
| 25 | Exalted Harness of Magic (14975, suffix 990589) | 142.1 |  |  |  | 142.1 | 137.3 | 142.3 | 136.2 | 138.1 | 143.5 | 142.2 | top |  |
| 26 | Onyxia Scale Breastplate (15141) | 142.4 |  |  |  | 142.4 | 132.9 | 142.5 | 124.6 | 127.1 | 127.2 | 123.1 | top |  |
| 27 | Commander's Armor of Magic (10378, suffix 990558) | 137.9 |  |  |  | 137.9 | 133.2 | 138.1 | 132.2 | 134.1 | 139.3 | 138.0 | top |  |
| 28 | Blightbark Hauberk (278251) | 135.5 |  |  |  | 135.5 | 130.4 | 135.5 | 126.9 | 129.3 | 133.8 | 132.2 | top |  |
| 29 | Heroic Armor of Magic (14931, suffix 990568) | 134.2 |  |  |  | 134.2 | 129.6 | 134.4 | 128.6 | 130.4 | 135.5 | 134.2 | top |  |
| 30 | Vest of Elements (16666) | 113.0 |  |  | 22.4 | 135.4 | 129.2 | 135.4 | 128.1 | 129.7 | 133.8 | 132.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Glorious Breastplate of Magic (14966, suffix 990568) | 133.8 |  |  |  | 133.8 | 129.2 | 133.9 | 128.2 | 130.0 | 135.1 | 133.8 | top |  |
| 34 | Blessed Plate Chest (250594) | 108.9 |  |  | 23.0 | 131.8 | 127.9 | 131.9 | 124.6 | 126.7 | 131.0 | 129.3 | set partner |  |
| 35 | Masterwork Breastplate of Magic (10266, suffix 990589) | 128.6 |  |  |  | 128.6 | 124.2 | 128.7 | 125.4 | 126.5 | 131.5 | 130.7 | top |  |
| 36 | Triumphant Chestpiece of Magic (15680, suffix 990589) | 128.6 |  |  |  | 128.6 | 124.2 | 128.7 | 125.4 | 126.5 | 131.5 | 130.7 | top |  |
| 41 | Shadowcraft Tunic (16721) | 91.8 |  |  | 7.0 | 98.8 | 127.1 | 99.3 | 81.6 | 81.0 | 77.3 | 73.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Enriched Thorium Breastplate (250595) | 124.5 |  |  |  | 124.5 | 117.3 | 124.6 | 101.4 | 103.7 | 96.6 | 92.5 | guide |  |
| 51 | Soulforge Embrace (226984) | 101.7 |  |  | 21.5 | 123.1 | 117.8 | 123.1 | 110.8 | 113.8 | 117.0 | 114.8 | set partner |  |
| 52 | Energized Chestplate (18312) | 122.5 |  |  |  | 122.5 | 116.9 | 122.5 | 111.8 | 114.5 | 118.9 | 116.8 | guide |  |
| 62 | Lightforge Breastplate (16726) | 95.8 |  |  | 22.5 | 118.2 | 112.6 | 118.2 | 106.7 | 109.6 | 112.3 | 110.1 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Breastplate of Valor (16730) | 103.9 |  |  | 8.3 | 112.2 | 106.7 | 112.1 | 96.0 | 98.5 | 99.4 | 95.9 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Beaststalker's Tunic (16674) | 98.4 |  |  | 7.0 | 105.4 | 97.6 | 105.3 | 87.5 | 88.1 | 86.1 | 82.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Stormshroud Armor (15056) | 91.4 |  |  | 8.1 | 99.5 | 91.7 | 99.9 | 90.8 | 90.8 | 85.3 | 83.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 126 | Ornate Adamantium Breastplate (15413) | 97.8 |  |  |  | 97.8 | 91.2 | 97.9 | 72.4 | 74.9 | 65.7 | 61.0 | guide |  |
| 128 | Enchanted Thorium Breastplate (12618) | 97.4 |  |  |  | 97.4 | 91.0 | 97.4 | 73.8 | 76.2 | 68.3 | 64.0 | guide |  |
| 139 | Deathbone Chestplate (14624) | 86.9 |  |  | 6.8 | 93.6 | 84.8 | 93.9 | 61.1 | 62.1 | 44.0 | 38.3 | guide |  |
| 141 | The Postmaster's Tunic (13388) | 80.8 |  |  | 11.7 | 92.5 | 87.9 | 92.5 | 88.1 | 88.9 | 91.7 | 91.1 | set partner |  |
| 148 | Defias Enforcer's Chest (287020) | 90.7 |  |  |  | 90.7 | 84.3 | 90.7 | 76.3 | 76.0 | 73.8 | 70.4 | unvalued: set not in the sim |  |
| 159 | Imperial Plate Chest (12422) | 73.0 |  |  | 15.1 | 88.0 | 85.1 | 88.0 | 78.9 | 81.4 | 84.0 | 82.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 168 | Magister's Robes (16688) | 58.3 |  |  | 21.0 | 79.3 | 74.8 | 79.3 | 75.1 | 75.6 | 77.7 | 77.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Bloodmail Hauberk (14611) | 62.0 |  |  | 15.5 | 77.5 | 70.4 | 77.7 | 61.8 | 62.6 | 57.9 | 55.0 | set partner |  |
| 192 | Devout Robe (16690) | 45.6 |  |  | 21.0 | 66.7 | 62.8 | 66.6 | 61.9 | 62.6 | 64.0 | 63.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Wildheart Vest (16706) | 39.6 |  |  | 26.6 | 66.2 | 62.9 | 66.1 | 60.7 | 61.7 | 62.9 | 62.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Dreadmist Robe (16700) | 32.3 |  |  | 21.0 | 53.3 | 49.4 | 53.2 | 47.1 | 48.1 | 49.0 | 48.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 256 | Dragonscale Breastplate (8367) | 31.8 |  |  |  | 31.8 | 30.4 | 31.7 | 24.2 | 26.8 | 27.6 | 25.9 | unvalued: unmodelled use |  |
| 295 | Twilight Cultist Robe (20407) | 3.9 |  |  |  | 3.9 | 3.7 | 3.9 | 3.1 | 3.3 | 3.5 | 3.3 | unvalued: set not in the sim |  |

## wrist (50 of 1964 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 122.6 |  |  |  | 122.6 | 156.4 | 123.3 | 108.8 | 110.1 | 108.0 | 105.5 | top, current | yes |
| 2 | Vambraces of Echoing Stone (279494) | 113.7 |  |  |  | 113.7 | 107.6 | 113.8 | 109.3 | 110.6 | 113.5 | 112.7 | top |  |
| 3 | Dreamsap Wristguards (278542) | 63.5 |  |  |  | 63.5 | 104.5 | 64.2 | 60.4 | 60.8 | 62.9 | 62.3 | top |  |
| 4 | Battleborn Armbraces (12936) | 62.0 |  |  |  | 62.0 | 102.9 | 62.8 | 59.0 | 59.9 | 60.9 | 60.1 | top |  |
| 5 | Soulforge Bracers (226970) | 69.6 |  |  | 21.5 | 91.1 | 87.7 | 91.1 | 85.7 | 87.0 | 89.5 | 88.5 | top, guide |  |
| 6 | Stormroot Bindings (278213) | 88.7 |  |  |  | 88.7 | 85.5 | 88.8 | 85.2 | 86.2 | 89.4 | 88.7 | top |  |
| 7 | Bearclaw Bracers (278322) | 87.0 |  |  |  | 87.0 | 82.7 | 87.0 | 81.3 | 83.1 | 85.2 | 83.9 | top |  |
| 8 | Dryad's Wrist Bindings (19595) | 84.2 |  |  |  | 84.2 | 80.5 | 84.2 | 82.0 | 82.5 | 85.5 | 85.2 | top |  |
| 9 | Slashclaw Bracers (13211) | 42.3 |  |  |  | 42.3 | 83.8 | 43.0 | 35.6 | 35.8 | 35.2 | 33.7 | top |  |
| 10 | Spike Crested Bracers (280061) | 45.6 |  |  |  | 45.6 | 83.4 | 46.2 | 40.5 | 41.6 | 42.9 | 41.9 | top, guide |  |
| 11 | Soulforge Wristguards (226985) | 59.7 |  |  | 21.5 | 81.1 | 77.3 | 81.1 | 70.6 | 71.9 | 70.1 | 68.3 | top, guide |  |
| 12 | Gargantuan Wristguards (280010) | 46.3 |  |  |  | 46.3 | 79.7 | 46.8 | 40.9 | 42.1 | 43.4 | 42.4 | top, guide |  |
| 13 | Blackmist Armguards (12966) | 35.9 |  |  |  | 35.9 | 78.4 | 36.5 | 32.2 | 32.8 | 33.7 | 33.0 | top, guide |  |
| 14 | Dryad's Wrist Bindings (19596) | 75.9 |  |  |  | 75.9 | 72.7 | 75.9 | 74.0 | 74.4 | 77.2 | 76.9 | top |  |
| 15 | Astral Bindings (278300) | 77.0 |  |  |  | 77.0 | 73.7 | 77.0 | 65.4 | 65.9 | 60.4 | 58.4 | top |  |
| 16 | Time-Forgotten Bindings (287041) | 32.7 |  |  |  | 32.7 | 75.4 | 33.3 | 28.2 | 29.0 | 29.8 | 28.9 | top |  |
| 17 | Black Court Bindings (279047) | 31.7 |  |  |  | 31.7 | 74.3 | 32.3 | 28.9 | 29.3 | 30.0 | 29.5 | top |  |
| 18 | Berserker Bracers (19578) | 73.8 |  |  |  | 73.8 | 69.9 | 73.8 | 64.6 | 65.6 | 66.4 | 64.2 | top |  |
| 19 | Blackmaw Bindings (287030) | 72.8 |  |  |  | 72.8 | 68.4 | 72.8 | 64.6 | 64.2 | 63.4 | 61.4 | top |  |
| 20 | Forest Stalker's Bracers (19587) | 72.7 |  |  |  | 72.7 | 67.4 | 72.6 | 61.1 | 60.6 | 58.4 | 55.7 | top |  |
| 21 | Hyperion Vambraces of Magic (10391, suffix 990410) | 71.4 |  |  |  | 71.4 | 68.9 | 71.5 | 69.0 | 69.8 | 72.5 | 72.0 | top |  |
| 22 | Lightforge Bracers (16722) | 48.2 |  |  | 22.5 | 70.7 | 67.5 | 70.7 | 63.3 | 64.2 | 64.6 | 63.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Kindred Bands (278499) | 70.3 |  |  |  | 70.3 | 63.7 | 70.3 | 55.7 | 55.7 | 53.1 | 49.9 | top |  |
| 24 | Blessed Plate Bracers (250590) | 47.2 |  |  | 23.0 | 70.2 | 68.4 | 70.2 | 66.7 | 67.7 | 69.5 | 68.7 | top, guide |  |
| 25 | Bindings of Elements (16671) | 36.0 |  |  | 22.4 | 58.5 | 69.6 | 58.7 | 55.0 | 55.7 | 56.8 | 56.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Vambraces of the Sadist (13400) | 69.4 |  |  |  | 69.4 | 65.8 | 69.5 | 65.4 | 66.8 | 68.2 | 67.3 | top |  |
| 27 | Vambraces of Bound Spirit (278445) | 69.2 |  |  |  | 69.2 | 62.9 | 69.3 | 48.4 | 49.8 | 43.5 | 40.1 | top |  |
| 28 | Snowdrift Bindings (278321) | 69.0 |  |  |  | 69.0 | 64.8 | 68.9 | 63.1 | 64.5 | 66.1 | 65.2 | top |  |
| 29 | Justicar's Wristguards (250585) | 68.1 |  |  |  | 68.1 | 65.6 | 68.2 | 64.4 | 65.4 | 68.0 | 67.2 | top |  |
| 30 | Masterwork Bracers of Magic (10265, suffix 990410) | 66.1 |  |  |  | 66.1 | 63.9 | 66.2 | 64.8 | 65.3 | 67.9 | 67.6 | top |  |
| 31 | Triumphant Bracers of Magic (15679, suffix 990410) | 66.0 |  |  |  | 66.0 | 63.8 | 66.1 | 64.8 | 65.2 | 67.8 | 67.5 | top |  |
| 32 | Mercurial Bracers of Magic (10156, suffix 990410) | 65.9 |  |  |  | 65.9 | 63.7 | 66.0 | 64.7 | 65.1 | 67.7 | 67.4 | top |  |
| 33 | Soulforge Bindings (226977) | 44.8 |  |  | 21.5 | 66.3 | 63.8 | 66.3 | 61.2 | 62.5 | 63.9 | 63.0 | set partner |  |
| 34 | Commander's Vambraces of Magic (10377, suffix 990225) | 64.6 |  |  |  | 64.6 | 62.4 | 64.7 | 62.3 | 63.1 | 65.5 | 65.0 | top |  |
| 35 | Exalted Armsplints of Magic (14983, suffix 990225) | 64.6 |  |  |  | 64.6 | 62.4 | 64.7 | 62.3 | 63.1 | 65.5 | 65.0 | top |  |
| 36 | Emerald Vambraces of Magic (10282, suffix 990225) | 64.1 |  |  |  | 64.1 | 61.9 | 64.2 | 61.9 | 62.6 | 65.0 | 64.5 | top |  |
| 37 | Heroic Bracers of Magic (14938, suffix 990225) | 64.1 |  |  |  | 64.1 | 61.9 | 64.2 | 61.9 | 62.6 | 65.0 | 64.5 | top |  |
| 47 | Warder's Wristguards (250583) | 63.2 |  |  |  | 63.2 | 58.7 | 63.3 | 48.3 | 48.8 | 41.0 | 38.5 | guide |  |
| 51 | Vigorsteel Vambraces (13951) | 52.3 |  |  |  | 52.3 | 62.4 | 52.4 | 42.6 | 43.7 | 43.4 | 41.4 | guide |  |
| 60 | Beaststalker's Bindings (16681) | 51.0 |  |  | 7.0 | 58.0 | 54.0 | 57.9 | 47.6 | 47.6 | 45.4 | 43.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Bracers of Valor (16735) | 49.6 |  |  | 8.3 | 57.8 | 54.9 | 57.8 | 48.4 | 49.4 | 47.8 | 46.0 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Black Steel Bindings (22205) | 54.5 |  |  |  | 54.5 | 51.5 | 54.5 | 46.5 | 47.4 | 47.5 | 45.8 | guide |  |
| 81 | Shadowcraft Bracers (16710) | 46.0 |  |  | 7.0 | 53.0 | 49.2 | 52.9 | 43.6 | 43.3 | 40.9 | 38.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Bracers (16703) | 30.9 |  |  | 21.0 | 51.9 | 49.7 | 51.9 | 49.0 | 49.5 | 50.5 | 50.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Wildheart Bracers (16714) | 23.0 |  |  | 26.6 | 49.6 | 47.5 | 49.6 | 48.0 | 48.2 | 49.2 | 48.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Imperial Plate Bracers (12425) | 32.9 |  |  | 15.1 | 48.0 | 46.6 | 47.9 | 44.1 | 45.2 | 46.3 | 45.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 114 | Gordok Bracers of Power (18533) | 46.3 |  |  |  | 46.3 | 44.5 | 46.3 | 42.0 | 43.2 | 45.1 | 44.1 | guide |  |
| 119 | Devout Bracers (16697) | 23.9 |  |  | 21.0 | 44.9 | 43.2 | 44.8 | 42.7 | 43.1 | 43.8 | 43.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Iron-Wrought Cuffs (287023) | 37.7 |  |  |  | 37.7 | 34.1 | 37.8 | 23.2 | 23.5 | 14.9 | 12.3 | guide |  |
| 152 | Magister's Bindings (16683) | 12.1 |  |  | 21.0 | 33.1 | 31.0 | 33.1 | 30.7 | 31.0 | 31.4 | 31.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (54 of 2327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 88.1 | 128.4 |  |  | 216.5 | 257.5 | 217.3 | 212.7 | 213.5 | 216.6 | 215.8 | top, current | yes |
| 2 | Force Imbued Gauntlets (18383) | 53.7 | 124.0 |  |  | 177.7 | 173.7 | 177.8 | 161.1 | 162.5 | 155.4 | 152.4 | top, guide |  |
| 3 | Justice Gauntlets (280925) | 117.7 |  |  | 13.4 | 131.1 | 169.7 | 131.8 | 122.3 | 124.2 | 128.3 | 126.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Justice Gauntlets (273909) | 107.8 |  |  | 13.4 | 121.2 | 156.0 | 121.9 | 113.3 | 115.0 | 118.8 | 117.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Fiery Plate Gauntlets (12631) | 23.3 | 132.6 |  |  | 155.9 | 155.0 | 155.9 | 150.1 | 152.2 | 152.9 | 151.5 | top |  |
| 6 | Thunderwake Handguards (278510) | 111.2 |  |  |  | 111.2 | 149.9 | 111.8 | 104.0 | 105.3 | 109.0 | 107.7 | top |  |
| 7 | Justice Handguards (280938) | 122.2 |  |  | 14.6 | 136.7 | 129.7 | 136.8 | 121.2 | 122.9 | 120.9 | 118.2 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Huntmaster's Gauntlets (278277) | 135.1 |  |  |  | 135.1 | 127.8 | 135.1 | 122.2 | 123.6 | 126.2 | 123.4 | top |  |
| 9 | Soulforge Gauntlets (226975) | 111.5 |  |  | 21.5 | 133.0 | 127.1 | 133.1 | 126.9 | 128.7 | 131.8 | 130.4 | top, guide |  |
| 10 | Great-Horn Gauntlets (278537) | 86.7 |  |  |  | 86.7 | 127.3 | 87.3 | 77.6 | 79.7 | 82.7 | 80.7 | top |  |
| 11 | Justice Handguards (273917) | 112.7 |  |  | 14.6 | 127.2 | 120.6 | 127.3 | 112.2 | 113.8 | 111.5 | 108.9 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 12 | Voone's Vice Grips (13963) | 64.4 |  |  |  | 64.4 | 126.7 | 65.4 | 54.2 | 54.7 | 54.2 | 52.0 | top |  |
| 13 | Suffocating Gauntlets (278418) | 126.1 |  |  |  | 126.1 | 115.5 | 126.3 | 89.7 | 96.6 | 68.1 | 61.1 | top |  |
| 14 | Soulforge Handguards (226990) | 99.8 |  |  | 21.5 | 121.3 | 112.8 | 121.4 | 98.5 | 99.9 | 93.4 | 89.7 | top, guide |  |
| 15 | Gloves of Stolen Divinity (280209) | 119.3 |  |  |  | 119.3 | 111.1 | 119.4 | 106.1 | 106.0 | 103.9 | 100.7 | top |  |
| 16 | Gloves of Bitter Service (278464) | 76.4 |  |  |  | 76.4 | 115.1 | 77.2 | 60.3 | 60.3 | 52.0 | 49.0 | top |  |
| 17 | Longwatch Handguards (278205) | 114.7 |  |  |  | 114.7 | 104.9 | 114.8 | 98.5 | 97.8 | 94.1 | 90.2 | top |  |
| 18 | Heartflame Gauntlets (280028) | 114.6 |  |  |  | 114.6 | 108.6 | 114.8 | 110.1 | 111.5 | 114.8 | 113.8 | top |  |
| 19 | Venomclasp Gauntlets (278938) | 112.6 |  |  |  | 112.6 | 107.3 | 112.6 | 104.8 | 107.2 | 109.9 | 108.3 | top |  |
| 20 | Compound Gloves (287018) | 65.4 |  |  |  | 65.4 | 106.9 | 66.0 | 61.7 | 62.3 | 64.3 | 63.7 | top |  |
| 21 | Gauntlets of Elements (16672) | 46.3 |  |  | 22.4 | 68.7 | 105.8 | 69.3 | 64.8 | 65.4 | 66.9 | 66.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Starbreaker Gauntlets (278496) | 105.4 |  |  |  | 105.4 | 100.3 | 105.4 | 99.0 | 101.0 | 103.9 | 102.4 | top |  |
| 23 | Justicar's Gloves (250555) | 105.1 |  |  |  | 105.1 | 101.3 | 105.1 | 99.5 | 101.1 | 105.0 | 103.9 | top |  |
| 24 | Raider Gauntlets (272095) | 103.5 |  |  |  | 103.5 | 98.0 | 103.4 | 90.6 | 92.0 | 93.2 | 90.2 | top |  |
| 25 | Sandworm Skin Gloves (20716) | 100.6 |  |  |  | 100.6 | 96.7 | 100.7 | 98.5 | 99.1 | 102.8 | 102.4 | top |  |
| 26 | Stormshroud Gloves (21278) | 53.0 |  |  | 8.1 | 61.1 | 102.4 | 61.9 | 59.9 | 60.3 | 61.1 | 60.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 27 | Raider Gloves (272099) | 100.7 |  |  |  | 100.7 | 93.2 | 100.7 | 83.5 | 83.0 | 79.6 | 75.7 | top |  |
| 28 | Grips of Fading Life (278239) | 93.6 |  |  |  | 93.6 | 89.1 | 93.9 | 93.3 | 94.1 | 97.0 | 96.3 | top |  |
| 29 | Gloves of Flourishing Grace (278407) | 96.8 |  |  |  | 96.8 | 91.0 | 96.8 | 91.4 | 92.8 | 94.8 | 93.9 | top |  |
| 31 | Gordok's Gauntlets (18367) | 96.6 |  |  |  | 96.6 | 91.3 | 96.7 | 92.3 | 93.6 | 95.9 | 95.0 | top |  |
| 34 | Hyperion Gauntlets of Magic (10386, suffix 990454) | 93.7 |  |  |  | 93.7 | 90.5 | 93.8 | 90.2 | 91.4 | 94.9 | 94.1 | top |  |
| 35 | Warder's Gloves (250553) | 94.5 |  |  |  | 94.5 | 88.0 | 94.7 | 73.4 | 74.3 | 63.9 | 60.2 | guide |  |
| 37 | Masterwork Gauntlets of Magic (10268, suffix 990447) | 92.3 |  |  |  | 92.3 | 89.1 | 92.4 | 90.4 | 91.1 | 94.6 | 94.2 | top |  |
| 38 | Triumphant Gauntlets of Magic (15682, suffix 990447) | 92.3 |  |  |  | 92.3 | 89.1 | 92.4 | 90.4 | 91.1 | 94.6 | 94.2 | top |  |
| 40 | Stronghold Gauntlets (12639) | 94.0 |  |  |  | 94.0 | 86.3 | 94.1 | 75.4 | 77.7 | 75.0 | 72.0 | guide |  |
| 41 | Heavy Thorium Gauntlets (279264) | 93.4 |  |  |  | 93.4 | 86.6 | 93.5 | 70.2 | 71.2 | 60.0 | 55.7 | guide |  |
| 42 | Dreadmist Wraps (16705) | 29.0 |  |  | 21.0 | 50.0 | 92.1 | 50.7 | 46.0 | 46.5 | 47.1 | 46.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Bloodmail Gauntlets (14615) | 76.5 |  |  | 15.5 | 92.0 | 87.3 | 92.1 | 87.5 | 88.8 | 90.6 | 89.6 | set partner |  |
| 55 | Blessed Plate Gauntlet (250588) | 63.7 |  |  | 23.0 | 86.7 | 84.3 | 86.7 | 81.0 | 82.6 | 84.7 | 83.6 | set partner |  |
| 76 | Justice Gloves (280931) | 74.1 |  |  | 7.4 | 81.4 | 76.6 | 81.4 | 72.3 | 74.3 | 76.7 | 75.1 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 79 | Soulforge Fists (226982) | 58.8 |  |  | 21.5 | 80.3 | 77.1 | 80.3 | 73.7 | 75.3 | 77.2 | 76.0 | set partner |  |
| 86 | Gauntlets of Valor (16737) | 69.8 |  |  | 8.3 | 78.1 | 74.0 | 78.2 | 65.5 | 66.6 | 63.6 | 61.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Justice Gloves (273913) | 66.6 |  |  | 7.4 | 73.9 | 69.6 | 73.9 | 65.7 | 67.5 | 69.6 | 68.2 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 108 | Lightforge Gauntlets (16724) | 50.1 |  |  | 22.5 | 72.5 | 70.2 | 72.5 | 66.6 | 68.1 | 70.0 | 68.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Sentinel's Gloves (250552) | 71.4 |  |  |  | 71.4 | 65.6 | 71.5 | 50.2 | 51.0 | 39.9 | 36.1 | guide |  |
| 119 | Stonegrip Gauntlets (13072) | 68.7 |  |  |  | 68.7 | 63.3 | 68.8 | 48.9 | 49.8 | 39.8 | 36.3 | guide |  |
| 123 | Shadowcraft Gloves (16712) | 61.4 |  |  | 7.0 | 68.4 | 64.2 | 68.4 | 58.7 | 58.6 | 57.2 | 55.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Deathbone Gauntlets (14622) | 58.1 |  |  | 6.8 | 64.8 | 58.9 | 65.0 | 44.3 | 45.1 | 34.6 | 31.1 | guide |  |
| 138 | Beaststalker's Gloves (16676) | 56.0 |  |  | 7.0 | 63.1 | 58.2 | 63.0 | 51.5 | 51.7 | 49.9 | 47.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Imperial Plate Gauntlets (250589) | 47.3 |  |  | 15.1 | 62.4 | 60.4 | 62.3 | 56.6 | 58.1 | 59.8 | 58.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 148 | Magister's Gloves (16684) | 36.6 |  |  | 21.0 | 57.6 | 55.1 | 57.6 | 54.8 | 55.2 | 56.5 | 56.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Savage Gladiator Grips (11730) | 55.9 |  |  |  | 55.9 | 51.5 | 55.9 | 46.0 | 46.7 | 46.2 | 44.1 | unvalued: set not in the sim |  |
| 169 | Devout Gloves (16692) | 29.4 |  |  | 21.0 | 50.4 | 48.4 | 50.4 | 47.8 | 48.3 | 49.2 | 48.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Wildheart Gloves (16717) | 19.9 |  |  | 26.6 | 46.5 | 45.1 | 46.5 | 44.9 | 45.2 | 46.0 | 45.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 2161 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 135.7 |  |  |  | 135.7 | 173.1 | 136.4 | 119.3 | 120.8 | 117.9 | 114.9 | top |  |
| 2 | Primeval Beast Girdle (278393) | 159.1 |  |  |  | 159.1 | 150.8 | 159.2 | 142.1 | 143.4 | 140.6 | 137.6 | top, current | yes |
| 3 | Girdle of the Drowned (278424) | 117.6 |  |  |  | 117.6 | 156.2 | 118.3 | 109.6 | 111.2 | 115.5 | 113.9 | top |  |
| 4 | Waistband of Ala'ro (278320) | 109.9 |  |  |  | 109.9 | 148.7 | 110.5 | 103.0 | 104.2 | 107.8 | 106.6 | top |  |
| 5 | Soulforge Belt (226971) | 84.1 |  |  | 21.5 | 105.5 | 145.5 | 106.2 | 98.5 | 99.9 | 102.9 | 101.5 | top, guide |  |
| 6 | Shattering Star Girdle (278303) | 112.2 |  |  |  | 112.2 | 128.8 | 112.5 | 103.4 | 105.9 | 108.6 | 106.8 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 128.7 |  |  |  | 128.7 | 121.5 | 128.6 | 116.3 | 117.2 | 119.1 | 116.3 | top |  |
| 8 | Belt of the Archmage (18405) | 118.6 |  |  |  | 118.6 | 112.0 | 118.7 | 115.7 | 116.5 | 119.7 | 119.2 | top |  |
| 9 | Vindicator's Belt (272404) | 117.8 |  |  |  | 117.8 | 113.5 | 117.8 | 112.0 | 113.6 | 118.3 | 117.0 | top, guide |  |
| 10 | Webwoven Sash (278659) | 73.5 |  |  |  | 73.5 | 114.7 | 74.1 | 69.5 | 70.2 | 72.5 | 71.8 | top |  |
| 11 | Lightforge Belt (16723) | 72.0 |  |  | 22.5 | 94.4 | 112.5 | 94.8 | 88.2 | 89.5 | 92.1 | 90.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Brigam Girdle (13142) | 68.9 |  |  |  | 68.9 | 110.1 | 69.5 | 61.2 | 62.9 | 65.2 | 63.6 | top, guide |  |
| 13 | Redeemer's Waistcord (272405) | 108.8 |  |  |  | 108.8 | 103.6 | 108.8 | 100.6 | 103.0 | 105.4 | 103.8 | top |  |
| 14 | Soulforge Waistguard (226986) | 86.5 |  |  | 21.5 | 108.0 | 102.8 | 108.0 | 96.0 | 97.7 | 96.8 | 94.7 | top, guide |  |
| 15 | Marksman's Girdle (22232) | 69.4 |  |  |  | 69.4 | 107.8 | 70.1 | 56.5 | 55.7 | 52.7 | 49.6 | top |  |
| 16 | Wildkeeper's Cord (278204) | 43.5 |  |  |  | 43.5 | 105.6 | 44.4 | 36.8 | 37.5 | 38.5 | 37.5 | top |  |
| 17 | Ban'thok Sash (11662) | 64.6 |  |  |  | 64.6 | 105.5 | 65.3 | 61.4 | 61.7 | 63.9 | 63.3 | top |  |
| 18 | Grovemender's Cinch (278392) | 105.1 |  |  |  | 105.1 | 98.8 | 105.3 | 100.2 | 101.5 | 104.2 | 103.3 | top |  |
| 19 | Cord of Ancient Burden (278497) | 104.4 |  |  |  | 104.4 | 95.0 | 104.4 | 75.0 | 74.6 | 59.5 | 53.9 | top |  |
| 20 | Defiler's Cloth Girdle (20163) | 98.4 |  |  | 3.9 | 102.4 | 97.4 | 102.5 | 99.8 | 100.7 | 103.2 | 102.6 | top |  |
| 21 | Moonsplitter Cord (278308) | 102.6 |  |  |  | 102.6 | 93.5 | 102.8 | 90.1 | 89.1 | 86.0 | 82.6 | top |  |
| 22 | Winterhide Cinch (278616) | 102.3 |  |  |  | 102.3 | 97.0 | 102.3 | 92.1 | 92.1 | 92.0 | 89.7 | top |  |
| 23 | Defiler's Plate Girdle (20204) | 90.6 |  |  | 11.3 | 101.9 | 97.5 | 102.0 | 96.6 | 98.3 | 100.7 | 99.5 | top |  |
| 24 | Warder's Waistguard (250573) | 101.5 |  |  |  | 101.5 | 95.0 | 101.6 | 82.5 | 83.2 | 74.4 | 71.1 | top, guide |  |
| 25 | Rainbow Girdle (13384) | 100.1 |  |  |  | 100.1 | 95.3 | 100.1 | 90.9 | 92.0 | 93.6 | 91.6 | top |  |
| 26 | Justicar's Waistguard (250575) | 97.1 |  |  |  | 97.1 | 93.5 | 97.1 | 91.4 | 93.0 | 96.6 | 95.4 | top, guide |  |
| 27 | Barrage Girdle (18721) | 95.4 |  |  |  | 95.4 | 91.4 | 95.5 | 91.6 | 92.6 | 96.0 | 95.4 | top |  |
| 28 | Blessed Plate Belt (250592) | 72.1 |  |  | 23.0 | 95.1 | 92.4 | 95.1 | 91.0 | 92.2 | 95.1 | 94.1 | top |  |
| 29 | Starcaller Cord (279489) | 94.9 |  |  |  | 94.9 | 89.0 | 94.9 | 88.2 | 89.5 | 92.9 | 91.6 | top |  |
| 30 | Soulforge Cord (226978) | 72.6 |  |  | 21.5 | 94.0 | 89.7 | 94.1 | 87.3 | 89.0 | 90.9 | 89.6 | set partner |  |
| 32 | Hyperion Girdle of Magic (10387, suffix 990454) | 91.6 |  |  |  | 91.6 | 88.5 | 91.7 | 88.5 | 89.5 | 93.0 | 92.3 | top |  |
| 33 | Exalted Girdle of Magic (14977, suffix 990454) | 91.3 |  |  |  | 91.3 | 88.2 | 91.4 | 88.3 | 89.3 | 92.8 | 92.1 | top |  |
| 41 | Belt of Valor (16736) | 78.9 |  |  | 8.3 | 87.2 | 81.6 | 87.2 | 70.1 | 70.7 | 64.5 | 61.1 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Bloodmail Belt (14614) | 68.6 |  |  | 15.5 | 84.1 | 79.0 | 84.0 | 73.5 | 73.9 | 73.3 | 71.0 | set partner |  |
| 84 | Officer's Waistguard (250571) | 73.6 |  |  |  | 73.6 | 69.4 | 73.6 | 63.0 | 63.9 | 64.0 | 61.7 | guide |  |
| 95 | Sentinel's Waistguard (250572) | 70.9 |  |  |  | 70.9 | 65.5 | 71.0 | 51.8 | 52.5 | 42.8 | 39.3 | guide |  |
| 107 | Shadowcraft Belt (16713) | 60.8 |  |  | 7.0 | 67.8 | 63.6 | 67.8 | 58.2 | 58.1 | 56.7 | 54.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Dreadmist Belt (16702) | 45.8 |  |  | 21.0 | 66.8 | 63.7 | 66.8 | 63.6 | 64.1 | 65.7 | 65.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Deathbone Girdle (14620) | 55.1 |  |  | 6.8 | 61.8 | 56.3 | 61.9 | 42.8 | 43.7 | 34.3 | 31.0 | guide |  |
| 129 | Beaststalker's Belt (16680) | 52.3 |  |  | 7.0 | 59.3 | 55.3 | 59.3 | 50.8 | 51.1 | 50.4 | 48.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Imperial Plate Belt (12424) | 43.5 |  |  | 15.1 | 58.5 | 56.8 | 58.5 | 53.5 | 54.8 | 56.4 | 55.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 135 | Wildheart Belt (16716) | 30.5 |  |  | 26.6 | 57.1 | 54.5 | 57.1 | 53.4 | 54.0 | 55.0 | 54.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Magister's Belt (16685) | 36.1 |  |  | 21.0 | 57.1 | 53.8 | 57.1 | 54.2 | 54.5 | 55.8 | 55.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Cord of Elements (16673) | 33.5 |  |  | 22.4 | 55.9 | 52.8 | 55.9 | 51.7 | 52.4 | 53.9 | 53.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Goregasher Support (275623) | 55.7 |  |  |  | 55.7 | 53.4 | 55.6 | 48.9 | 50.7 | 52.6 | 51.3 | guide |  |
| 157 | Clutchlord's Support (275626) | 50.2 |  |  |  | 50.2 | 48.0 | 50.1 | 42.6 | 44.6 | 46.0 | 44.6 | guide |  |
| 171 | Devout Belt (16696) | 23.1 |  |  | 21.0 | 44.1 | 41.6 | 44.2 | 41.8 | 42.0 | 42.8 | 42.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (57 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 130.9 |  |  |  | 130.9 | 213.4 | 132.5 | 124.4 | 126.0 | 130.1 | 128.2 | top |  |
| 2 | Undertow Legplates (278932) | 207.2 |  |  |  | 207.2 | 197.7 | 207.5 | 200.7 | 203.0 | 209.8 | 208.1 | top, current | yes |
| 3 | Pristine Scorpid Leggings (252606) | 203.9 |  |  |  | 203.9 | 195.9 | 204.2 | 201.2 | 202.5 | 209.7 | 208.8 | top |  |
| 4 | Outrider's Chain Leggings (22673) | 163.3 |  |  |  | 163.3 | 195.7 | 164.1 | 139.6 | 139.4 | 134.8 | 129.3 | top |  |
| 5 | Justice Legguards (280940) | 131.3 |  |  | 14.6 | 145.9 | 194.4 | 146.8 | 123.5 | 125.6 | 121.1 | 117.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Outrider's Plate Legguards (22651) | 149.5 |  |  |  | 149.5 | 186.7 | 150.1 | 137.6 | 140.7 | 145.0 | 142.4 | top |  |
| 7 | Overgrowth Leggings (279516) | 147.0 |  |  |  | 147.0 | 183.9 | 147.7 | 137.3 | 139.2 | 144.1 | 142.4 | top |  |
| 8 | Justice Legguards (273916) | 122.2 |  |  | 14.6 | 136.7 | 181.3 | 137.6 | 115.4 | 117.2 | 112.4 | 108.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 9 | Leggings of Ancient Council (278443) | 177.5 |  |  |  | 177.5 | 168.3 | 177.6 | 169.0 | 171.5 | 176.0 | 174.4 | top |  |
| 10 | Ironfeather Leggings (252486) | 172.3 |  |  |  | 172.3 | 164.0 | 172.5 | 170.4 | 171.0 | 176.6 | 176.1 | top |  |
| 11 | Miststalker Leggings (278414) | 167.6 |  |  |  | 167.6 | 158.7 | 167.8 | 165.0 | 165.7 | 171.1 | 170.6 | top |  |
| 12 | Wildweave Pants (278389) | 127.7 |  |  |  | 127.7 | 165.1 | 128.4 | 119.9 | 121.7 | 125.9 | 124.4 | top |  |
| 13 | Justice Leggings (280927) | 151.0 |  |  | 13.4 | 164.4 | 156.1 | 164.5 | 153.2 | 156.2 | 160.7 | 158.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 14 | Mortal King Legguards (278486) | 163.7 |  |  |  | 163.7 | 154.6 | 163.7 | 146.0 | 148.4 | 149.7 | 145.7 | top |  |
| 15 | Soulforge Legguards (226988) | 136.7 |  |  | 21.5 | 158.2 | 149.0 | 158.2 | 134.5 | 136.4 | 133.6 | 129.4 | top, guide |  |
| 16 | Legguards of the Last Stand (278267) | 156.3 |  |  |  | 156.3 | 143.9 | 156.5 | 120.5 | 125.4 | 106.0 | 99.6 | top |  |
| 17 | Justice Leggings (273908) | 142.4 |  |  | 13.4 | 155.8 | 148.1 | 155.9 | 145.5 | 148.3 | 152.4 | 150.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 18 | Greatbear Legguards (278958) | 150.9 |  |  |  | 150.9 | 142.1 | 151.0 | 124.8 | 124.7 | 113.6 | 108.4 | top |  |
| 19 | Nightsaber Leggings (279488) | 112.5 |  |  |  | 112.5 | 148.5 | 113.1 | 91.8 | 91.8 | 88.2 | 83.7 | top |  |
| 20 | Outrider's Leather Pants (22740) | 142.8 |  |  |  | 142.8 | 132.5 | 142.7 | 122.0 | 122.5 | 118.8 | 114.2 | top |  |
| 21 | Talusguard Legplates (278920) | 139.8 |  |  |  | 139.8 | 129.9 | 139.9 | 106.5 | 111.6 | 93.4 | 87.0 | top |  |
| 22 | Azerothium Legplates (279265) | 137.9 |  |  |  | 137.9 | 130.1 | 137.8 | 117.4 | 119.5 | 119.7 | 115.3 | top, guide |  |
| 23 | Justice Legplates (280933) | 130.2 |  |  | 7.4 | 137.6 | 130.3 | 137.7 | 126.5 | 129.5 | 132.8 | 130.6 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Hyperion Legplates of Magic (10389, suffix 990558) | 134.5 |  |  |  | 134.5 | 130.0 | 134.7 | 129.5 | 131.2 | 136.3 | 135.1 | top |  |
| 25 | Exalted Legplates of Magic (14980, suffix 990558) | 134.1 |  |  |  | 134.1 | 129.6 | 134.3 | 129.2 | 130.8 | 135.9 | 134.8 | top |  |
| 26 | Plaguehound Leggings (18736) | 97.6 |  |  |  | 97.6 | 134.0 | 98.3 | 79.3 | 78.3 | 73.8 | 69.5 | top |  |
| 27 | Soulforge Legplates (226972) | 112.2 |  |  | 21.5 | 133.7 | 127.8 | 133.7 | 123.3 | 125.7 | 129.9 | 127.9 | top |  |
| 28 | Dreadspun Legwraps (278934) | 131.8 |  |  |  | 131.8 | 126.0 | 131.9 | 127.6 | 129.1 | 132.5 | 131.7 | top |  |
| 29 | Commander's Leggings of Magic (10382, suffix 990568) | 130.5 |  |  |  | 130.5 | 126.1 | 130.7 | 125.6 | 127.2 | 132.2 | 131.1 | top |  |
| 30 | Heroic Legplates of Magic (14936, suffix 990568) | 130.1 |  |  |  | 130.1 | 125.7 | 130.3 | 125.3 | 126.9 | 131.8 | 130.8 | top |  |
| 31 | Legplates of Vigilance (22328) | 95.0 |  |  |  | 95.0 | 131.2 | 95.8 | 64.7 | 65.9 | 50.2 | 44.9 | guide |  |
| 34 | Justice Legplates (273912) | 123.3 |  |  | 7.4 | 130.6 | 123.7 | 130.7 | 120.3 | 123.1 | 126.1 | 124.1 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 42 | Magically Fortified Legguards (284261) | 122.5 |  |  |  | 122.5 | 116.1 | 122.5 | 103.8 | 106.2 | 102.7 | 99.4 | guide |  |
| 44 | Blessed Plate Leggings (250591) | 99.1 |  |  | 23.0 | 122.1 | 118.3 | 122.1 | 113.4 | 115.7 | 119.1 | 117.4 | set partner |  |
| 45 | Enriched Thorium Leggings (250596) | 122.0 |  |  |  | 122.0 | 114.8 | 122.0 | 99.4 | 101.5 | 94.3 | 90.3 | guide |  |
| 53 | Legplates of Valor (16732) | 110.4 |  |  | 8.3 | 118.7 | 112.8 | 118.6 | 104.4 | 106.1 | 111.9 | 108.6 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Lightforge Legplates (16728) | 94.6 |  |  | 22.5 | 117.1 | 110.6 | 117.0 | 103.2 | 104.9 | 106.2 | 103.3 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Magister's Leggings (16687) | 52.0 |  |  | 21.0 | 73.0 | 109.4 | 73.5 | 68.7 | 69.2 | 70.8 | 70.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Defias Enforcer's Legguards (276746) | 70.5 |  |  |  | 70.5 | 109.3 | 71.1 | 55.9 | 56.5 | 53.7 | 49.9 | unvalued: set not in the sim |  |
| 89 | Legplates of the Eternal Guardian (11927) | 104.3 |  |  |  | 104.3 | 92.7 | 104.8 | 59.9 | 65.7 | 26.7 | 18.2 | guide |  |
| 92 | Soulforge Leggings (226980) | 82.2 |  |  | 21.5 | 103.6 | 99.1 | 103.6 | 93.7 | 96.1 | 98.8 | 97.0 | set partner |  |
| 102 | Bloodmail Legguards (14612) | 85.0 |  |  | 15.5 | 100.5 | 94.3 | 100.5 | 87.5 | 88.4 | 88.4 | 85.6 | set partner |  |
| 103 | Beaststalker's Pants (16678) | 92.8 |  |  | 7.0 | 99.9 | 92.1 | 99.9 | 82.3 | 81.9 | 78.6 | 74.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Stormshroud Pants (15057) | 90.2 |  |  | 8.1 | 98.3 | 90.5 | 98.7 | 89.8 | 89.8 | 84.1 | 82.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 112 | Enchanted Thorium Leggings (12619) | 97.1 |  |  |  | 97.1 | 91.1 | 97.1 | 76.6 | 78.6 | 72.2 | 68.4 | guide |  |
| 117 | Kilt of Elements (16668) | 73.4 |  |  | 22.4 | 95.8 | 91.5 | 95.9 | 90.5 | 91.6 | 94.3 | 93.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Wildheart Kilt (16719) | 68.4 |  |  | 26.6 | 95.0 | 91.2 | 95.0 | 90.1 | 91.1 | 93.6 | 92.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Savage Gladiator Leggings (11728) | 94.5 |  |  |  | 94.5 | 88.3 | 94.4 | 79.0 | 79.7 | 78.4 | 74.9 | unvalued: set not in the sim |  |
| 134 | Warmaster Legguards (12935) | 90.0 |  |  |  | 90.0 | 79.8 | 90.3 | 61.1 | 61.8 | 49.4 | 43.9 | guide |  |
| 137 | Shadowcraft Pants (16709) | 80.8 |  |  | 7.0 | 87.8 | 81.3 | 87.7 | 71.4 | 71.0 | 67.2 | 63.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Deathbone Legguards (14623) | 79.4 |  |  | 6.8 | 86.2 | 78.3 | 86.3 | 58.7 | 60.0 | 46.5 | 41.7 | guide |  |
| 142 | Imperial Plate Leggings (12429) | 70.9 |  |  | 15.1 | 85.9 | 83.1 | 85.9 | 77.3 | 79.6 | 82.1 | 80.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 148 | Dreadmist Leggings (16699) | 61.8 |  |  | 21.0 | 82.8 | 79.3 | 82.8 | 78.5 | 79.3 | 81.3 | 80.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Wraithplate Leggings (18690) | 77.0 |  |  |  | 77.0 | 70.2 | 77.1 | 52.6 | 55.8 | 52.3 | 48.3 | guide |  |
| 163 | The Postmaster's Trousers (13389) | 62.8 |  |  | 11.7 | 74.6 | 70.5 | 74.5 | 70.4 | 71.1 | 73.2 | 72.6 | set partner |  |
| 171 | Krol'dok Warplate Legplates (287013) | 70.5 |  |  |  | 70.5 | 65.5 | 70.5 | 51.9 | 53.3 | 45.8 | 42.4 | guide: set not in the sim |  |
| 184 | Devout Skirt (16694) | 45.6 |  |  | 21.0 | 66.7 | 63.6 | 66.6 | 62.7 | 63.4 | 64.9 | 64.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (51 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Direclaw Greaves (278459) | 158.6 |  |  |  | 158.6 | 151.6 | 158.8 | 153.6 | 155.3 | 160.7 | 159.4 | top |  |
| 2 | Justice Greaves (280926) | 141.4 |  |  | 13.4 | 154.8 | 147.8 | 154.9 | 147.4 | 149.6 | 153.9 | 152.3 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Justice Greaves (273911) | 128.9 |  |  | 13.4 | 142.3 | 135.9 | 142.4 | 135.5 | 137.5 | 141.4 | 139.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Justice Sabatons (280939) | 123.4 |  |  | 14.6 | 138.0 | 132.0 | 138.1 | 122.0 | 123.9 | 121.3 | 118.4 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 5 | Depleted Thorium Sabatons (279263) | 137.1 |  |  |  | 137.1 | 131.9 | 137.1 | 128.1 | 130.6 | 135.5 | 133.7 | top, guide |  |
| 6 | Justice Sabatons (273919) | 115.8 |  |  | 14.6 | 130.4 | 124.6 | 130.4 | 115.2 | 116.8 | 114.1 | 111.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Boots of Emerald Lightning (278444) | 92.6 |  |  |  | 92.6 | 129.1 | 93.3 | 75.3 | 75.3 | 72.8 | 69.1 | top |  |
| 8 | Summitrider Footpads (278274) | 52.5 |  |  |  | 52.5 | 128.4 | 53.6 | 45.2 | 46.2 | 47.4 | 46.1 | top |  |
| 9 | Ashleaf Treads (278409) | 81.8 |  |  |  | 81.8 | 125.0 | 82.5 | 65.9 | 66.6 | 60.6 | 57.8 | top |  |
| 10 | Pulsewalker Boots (278919) | 124.4 |  |  |  | 124.4 | 115.5 | 124.4 | 107.0 | 107.5 | 104.4 | 100.4 | top |  |
| 11 | Bloodmail Boots (14616) | 67.0 |  |  | 15.5 | 82.5 | 122.1 | 83.2 | 73.2 | 73.7 | 73.9 | 71.9 | top |  |
| 12 | Soulforge Warboots (226974) | 99.3 |  |  | 21.5 | 120.8 | 115.4 | 120.8 | 112.4 | 114.4 | 118.1 | 116.5 | top, guide |  |
| 13 | Broodweaver's Sabatons (279496) | 120.0 |  |  |  | 120.0 | 114.4 | 120.0 | 110.6 | 112.9 | 117.1 | 115.3 | top |  |
| 14 | Stillwater Striders (278930) | 116.8 |  |  |  | 116.8 | 108.2 | 116.8 | 101.0 | 101.0 | 97.7 | 94.0 | top |  |
| 15 | Phasewalkers (278301) | 112.6 |  |  |  | 112.6 | 106.3 | 112.8 | 108.9 | 109.6 | 114.2 | 113.3 | top |  |
| 16 | Justice Treads (280932) | 104.7 |  |  | 7.4 | 112.1 | 105.2 | 112.1 | 102.9 | 105.3 | 107.7 | 106.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Greaves of Withering Despair (22240) | 70.2 |  |  |  | 70.2 | 110.8 | 70.9 | 65.2 | 66.0 | 68.3 | 67.4 | top |  |
| 18 | Windreaver Greaves (13967) | 70.1 |  |  |  | 70.1 | 108.6 | 70.8 | 57.2 | 56.6 | 53.8 | 50.8 | top |  |
| 19 | Soulforge Sabatons (226991) | 86.6 |  |  | 21.5 | 108.1 | 102.8 | 108.0 | 93.7 | 95.9 | 94.8 | 92.3 | top, guide |  |
| 20 | Earthshaker Sabatons (278961) | 107.8 |  |  |  | 107.8 | 105.1 | 107.7 | 98.1 | 101.1 | 104.3 | 102.1 | top |  |
| 21 | Foreststalker Treads (278480) | 107.3 |  |  |  | 107.3 | 99.8 | 107.3 | 93.6 | 94.1 | 91.9 | 88.9 | top |  |
| 22 | Exalted Sabatons of Magic (14978, suffix 990447) | 102.4 |  |  |  | 102.4 | 98.9 | 102.5 | 98.5 | 99.7 | 103.6 | 102.7 | top |  |
| 23 | Justice Treads (273915) | 96.1 |  |  | 7.4 | 103.5 | 97.1 | 103.6 | 95.3 | 97.4 | 99.6 | 98.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Snowrunners (278656) | 102.8 |  |  |  | 102.8 | 97.9 | 102.8 | 96.2 | 97.7 | 101.3 | 100.1 | top |  |
| 25 | Boots of Elements (16670) | 78.7 |  |  | 22.4 | 101.1 | 97.2 | 101.2 | 94.5 | 94.7 | 95.3 | 93.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Warder's Sabatons (250563) | 97.7 |  |  |  | 97.7 | 91.6 | 97.8 | 79.6 | 80.6 | 72.9 | 69.7 | top, guide |  |
| 28 | Hyperion Greaves of Magic (10385, suffix 990454) | 95.5 |  |  |  | 95.5 | 92.3 | 95.6 | 91.7 | 92.9 | 96.5 | 95.7 | top |  |
| 29 | Commander's Boots of Magic (10376, suffix 990454) | 94.9 |  |  |  | 94.9 | 91.7 | 95.0 | 91.2 | 92.4 | 96.0 | 95.2 | top |  |
| 30 | Masterwork Boots of Magic (10270, suffix 990447) | 93.3 |  |  |  | 93.3 | 90.2 | 93.4 | 91.3 | 92.0 | 95.6 | 95.1 | top |  |
| 31 | Triumphant Sabatons of Magic (15678, suffix 990447) | 93.3 |  |  |  | 93.3 | 90.2 | 93.4 | 91.3 | 92.0 | 95.6 | 95.1 | top |  |
| 32 | Defiler's Plate Greaves (20208) | 83.6 |  |  | 11.3 | 94.9 | 90.1 | 94.9 | 82.2 | 83.4 | 83.4 | 80.5 | set partner |  |
| 47 | Blessed Plate Boots (250587) | 63.0 |  |  | 23.0 | 86.0 | 83.6 | 86.0 | 81.2 | 82.6 | 85.0 | 84.0 | set partner |  |
| 59 | Shadowcraft Boots (16711) | 67.5 |  |  | 7.0 | 74.5 | 82.3 | 74.6 | 61.2 | 60.7 | 57.5 | 54.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Soulforge Treads (226983) | 60.8 |  |  | 21.5 | 82.2 | 78.5 | 82.3 | 74.3 | 76.2 | 78.1 | 76.8 | set partner |  |
| 69 | Boots of Valor (16734) | 71.8 |  |  | 8.3 | 80.1 | 76.0 | 80.1 | 66.8 | 68.5 | 67.1 | 64.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Lightforge Boots (16725) | 56.8 |  |  | 22.5 | 79.2 | 76.9 | 79.1 | 71.4 | 73.5 | 75.3 | 73.8 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Master Cannoneer Boots (13381) | 79.0 |  |  |  | 79.0 | 73.9 | 79.0 | 61.5 | 66.3 | 56.7 | 53.2 | guide |  |
| 81 | Beaststalker's Boots (16675) | 71.1 |  |  | 7.0 | 78.1 | 72.3 | 78.1 | 63.5 | 63.4 | 60.4 | 57.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Entrenching Boots (22270) | 77.4 |  |  |  | 77.4 | 72.9 | 77.5 | 67.0 | 68.3 | 67.5 | 65.5 | guide |  |
| 91 | Sapphiron's Scale Boots (13070) | 77.1 |  |  |  | 77.1 | 72.9 | 77.1 | 65.8 | 67.1 | 67.6 | 65.1 | guide |  |
| 101 | Savage Gladiator Greaves (11731) | 73.5 |  |  |  | 73.5 | 68.6 | 73.4 | 61.3 | 61.7 | 60.5 | 57.7 | unvalued: set not in the sim |  |
| 104 | Dreadmist Sandals (16704) | 52.1 |  |  | 21.0 | 73.1 | 70.5 | 73.1 | 68.9 | 69.9 | 71.4 | 70.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Defiler's Cloth Boots (20159) | 65.8 |  |  | 3.9 | 69.7 | 66.5 | 69.7 | 64.7 | 65.9 | 68.0 | 67.2 | set partner |  |
| 131 | Imperial Plate Boots (12426) | 51.1 |  |  | 15.1 | 66.2 | 64.1 | 66.1 | 59.9 | 61.6 | 63.4 | 62.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 134 | Deathbone Sabatons (14621) | 57.3 |  |  | 6.8 | 64.1 | 58.0 | 64.2 | 43.5 | 44.3 | 33.9 | 30.3 | guide |  |
| 135 | Magister's Boots (16682) | 42.4 |  |  | 21.0 | 63.4 | 60.6 | 63.4 | 60.7 | 61.1 | 62.6 | 62.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | The Postmaster's Treads (13391) | 50.3 |  |  | 11.7 | 62.0 | 58.8 | 62.0 | 57.9 | 58.6 | 60.2 | 59.6 | set partner |  |
| 153 | Wildheart Boots (16715) | 31.4 |  |  | 26.6 | 58.0 | 55.9 | 57.9 | 54.3 | 55.1 | 56.0 | 55.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Sandals (16691) | 27.5 |  |  | 21.0 | 48.6 | 46.6 | 48.5 | 45.7 | 46.2 | 47.0 | 46.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Stormcloth Boots (10039) | 39.4 |  |  |  | 39.4 | 37.8 | 39.3 | 37.0 | 37.6 | 38.9 | 38.5 | unvalued: set not in the sim |  |
| 211 | Defias Enforcer's Prowlers (287021) | 38.5 |  |  |  | 38.5 | 36.9 | 38.4 | 34.4 | 35.4 | 36.5 | 35.8 | unvalued: set not in the sim |  |

## finger (43 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 74.9 |  |  |  | 74.9 | 125.0 | 75.7 | 71.7 | 72.1 | 74.5 | 73.9 | top |  |
| 2 | Ring of Violet Diamonds (278921) | 117.2 |  |  |  | 117.2 | 114.8 | 117.3 | 118.2 | 118.2 | 122.4 | 122.3 | top, current | yes |
| 3 | Gloomrunner's Ring (278426) | 60.3 |  |  |  | 60.3 | 122.3 | 61.2 | 50.8 | 50.4 | 48.8 | 46.6 | top |  |
| 4 | Warden's Signet of Brilliance (275982) | 105.5 |  |  |  | 105.5 | 100.7 | 105.6 | 103.8 | 104.5 | 107.2 | 106.9 | top, guide |  |
| 5 | Don Julio's Band (19325) | 66.3 |  |  |  | 66.3 | 106.9 | 67.0 | 64.3 | 64.8 | 65.9 | 65.4 | top, guide |  |
| 6 | Rune Band of Wizardry (22339) | 60.8 |  |  |  | 60.8 | 102.6 | 61.5 | 59.2 | 59.3 | 61.3 | 61.0 | top, guide |  |
| 7 | Watcher's Signet of Brilliance (275977) | 96.8 |  |  |  | 96.8 | 92.4 | 96.9 | 95.4 | 96.1 | 98.5 | 98.2 | top |  |
| 8 | Cutthroat's Signet (272408) | 51.8 |  |  |  | 51.8 | 92.0 | 52.4 | 43.0 | 42.4 | 40.4 | 38.4 | top, guide |  |
| 9 | Purified Loop (278927) | 91.8 |  |  |  | 91.8 | 86.3 | 91.9 | 81.2 | 81.2 | 77.1 | 75.4 | top |  |
| 10 | Warden's Signet of Ferocity (275981) | 45.0 |  |  |  | 45.0 | 87.3 | 45.6 | 42.0 | 42.4 | 43.7 | 43.1 | top, guide |  |
| 11 | Don Mauricio's Band of Domination (22433) | 83.8 |  |  |  | 83.8 | 79.7 | 83.8 | 82.3 | 83.0 | 84.9 | 84.5 | top, guide |  |
| 12 | Watcher's Signet of Ferocity (275976) | 41.7 |  |  |  | 41.7 | 84.1 | 42.3 | 38.8 | 39.2 | 40.4 | 39.8 | top |  |
| 13 | Channeler's Ring (272406) | 42.4 |  |  |  | 42.4 | 83.8 | 43.1 | 41.3 | 41.0 | 42.5 | 42.3 | top |  |
| 14 | Tracker's Signet of Brilliance (275973) | 78.3 |  |  |  | 78.3 | 74.5 | 78.4 | 77.2 | 77.8 | 79.5 | 79.3 | top |  |
| 15 | Tracker's Signet of Ferocity (275972) | 36.1 |  |  |  | 36.1 | 78.7 | 36.8 | 33.6 | 33.9 | 34.9 | 34.5 | top |  |
| 16 | Band of the Better Half (284716) | 75.5 |  |  |  | 75.5 | 74.5 | 75.5 | 74.5 | 74.8 | 77.0 | 76.6 | top, current: set not in the sim | yes |
| 17 | Ring of Feral Hunger (279512) | 75.7 |  |  |  | 75.7 | 72.1 | 75.7 | 73.0 | 73.5 | 76.4 | 75.9 | top |  |
| 18 | Dragonslayer's Signet (18403) | 76.1 |  |  |  | 76.1 | 71.4 | 76.1 | 72.6 | 73.8 | 75.3 | 74.6 | top |  |
| 19 | Initiate's Signet of Ferocity (275968) | 32.8 |  |  |  | 32.8 | 75.5 | 33.4 | 30.5 | 30.7 | 31.6 | 31.2 | top |  |
| 20 | Tarnished Elven Ring (18500) | 33.8 |  |  |  | 33.8 | 75.3 | 34.5 | 28.5 | 27.7 | 26.3 | 25.0 | top |  |
| 21 | Blackstone Ring (17713) | 28.4 |  |  |  | 28.4 | 71.4 | 29.1 | 26.9 | 27.0 | 27.8 | 27.5 | top, guide |  |
| 22 | Venomvessel Ring (280015) | 23.8 |  |  |  | 23.8 | 71.2 | 24.4 | 21.2 | 21.4 | 21.9 | 21.4 | guide |  |
| 23 | Initiate's Signet of Brilliance (275969) | 69.6 |  |  |  | 69.6 | 66.1 | 69.7 | 68.8 | 69.4 | 70.8 | 70.6 | top |  |
| 24 | Ring of Last Light (278311) | 69.1 |  |  |  | 69.1 | 65.5 | 69.1 | 67.5 | 68.2 | 69.8 | 69.4 | top |  |
| 25 | Warden's Signet of Vigilance (275984) | 68.8 |  |  |  | 68.8 | 65.5 | 68.9 | 55.6 | 55.6 | 47.3 | 45.0 | top, guide |  |
| 26 | Nighthunt Signet (278547) | 67.7 |  |  |  | 67.7 | 62.5 | 67.7 | 60.7 | 60.5 | 60.9 | 59.3 | top |  |
| 27 | Watcher's Signet of Vigilance (275980) | 66.6 |  |  |  | 66.6 | 63.4 | 66.7 | 53.8 | 53.7 | 45.3 | 43.1 | top |  |
| 28 | Eye of Orgrimmar (12545) | 61.5 |  |  |  | 61.5 | 58.4 | 61.6 | 61.3 | 61.2 | 63.7 | 63.6 | top |  |
| 29 | Tracker's Signet of Vigilance (275975) | 62.4 |  |  |  | 62.4 | 59.6 | 62.4 | 51.2 | 51.1 | 43.9 | 41.9 | top |  |
| 30 | The Postmaster's Seal (13392) | 49.5 |  |  | 11.7 | 61.3 | 59.3 | 61.3 | 60.1 | 60.4 | 62.2 | 62.0 | top |  |
| 31 | Maiden's Circle (13001) | 60.0 |  |  |  | 60.0 | 57.4 | 60.0 | 59.8 | 59.8 | 62.1 | 62.1 | top |  |
| 32 | Loop of Lingering Echoes (278433) | 58.4 |  |  |  | 58.4 | 54.7 | 58.5 | 58.3 | 58.5 | 59.7 | 59.6 | top |  |
| 35 | Advisor's Ring (19518) | 54.3 |  |  |  | 54.3 | 51.6 | 54.3 | 52.5 | 52.9 | 54.8 | 54.6 | top |  |
| 41 | Blood of the Martyr (17045) | 51.8 |  |  |  | 51.8 | 49.1 | 51.8 | 49.4 | 49.8 | 51.6 | 51.3 | guide |  |
| 52 | Signet of the Soulless Rider (284102) | 25.2 |  |  |  | 25.2 | 46.3 | 25.5 | 25.0 | 24.9 | 26.1 | 25.9 | unvalued: set not in the sim |  |
| 57 | Drakeclaw Band of the Tiger (10795, suffix 694) | 44.2 |  |  |  | 44.2 | 40.2 | 44.3 | 34.1 | 33.2 | 27.6 | 25.4 | guide |  |
| 64 | Ring of Awareness (272409) | 41.0 |  |  |  | 41.0 | 37.0 | 41.1 | 27.3 | 26.9 | 17.4 | 15.0 | guide |  |
| 73 | Band of the Steadfast Hero (22331) | 37.6 |  |  |  | 37.6 | 34.2 | 37.7 | 26.1 | 26.0 | 18.7 | 16.8 | guide |  |
| 75 | Ezra's Seal of Authenticity (276396) | 36.9 |  |  |  | 36.9 | 33.2 | 36.9 | 26.7 | 26.6 | 20.8 | 18.9 | guide |  |
| 83 | Band of Flesh (13373) | 34.8 |  |  |  | 34.8 | 32.9 | 34.7 | 29.9 | 30.6 | 30.8 | 29.9 | guide |  |
| 102 | Ouroboros Ring (260216) | 28.8 |  |  |  | 28.8 | 27.6 | 28.8 | 25.4 | 26.3 | 27.2 | 26.5 | guide |  |
| 106 | Naglering (11669) | 24.1 | 4.1 |  |  | 28.3 | 25.9 | 28.3 | 19.2 | 19.4 | 13.9 | 12.4 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 116 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 101.4 |  |  | 101.4 | 101.4 | 101.4 | 101.4 | 101.4 | 101.4 | 101.4 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 36.9 | 39.8 |  |  | 76.6 | 74.4 | 76.7 | 77.0 | 77.2 | 77.5 | 77.5 | top, current | yes |
| 3 | Adaptive Combat Assistant (272437) | 35.7 | 31.9 |  |  | 67.7 | 68.1 | 67.7 | 68.5 | 68.4 | 69.0 | 69.0 | top, guide |  |
| 4 | Prism of Duality (278304) | 12.8 |  |  |  | 12.8 | 65.2 | 13.6 | 12.3 | 12.0 | 12.4 | 12.2 | top |  |
| 5 | Smolderweb's Eye (13213) | 10.6 |  |  |  | 10.6 | 54.3 | 11.3 | 10.2 | 10.0 | 10.3 | 10.1 | top, guide |  |
| 6 | Briarwood Reed (12930) | 49.0 |  |  |  | 49.0 | 47.4 | 49.0 | 49.2 | 49.2 | 51.1 | 51.1 | top, guide |  |
| 7 | Jewel of the Guard Captain (270225) | 44.6 |  |  |  | 44.6 | 42.6 | 44.6 | 44.8 | 45.0 | 46.1 | 46.1 | top |  |
| 8 | Rune of the Guard Captain (19120) | 15.3 |  |  |  | 15.3 | 45.6 | 15.8 | 15.0 | 14.9 | 15.4 | 15.3 | top |  |
| 9 | Heart of Wyrmthalak (22321) | 5.4 | 37.4 |  |  | 42.8 | 42.5 | 42.7 | 40.2 | 41.5 | 41.6 | 40.9 | top, guide |  |
| 10 | Onyxia Blood Talisman (18406) | 42.1 |  |  |  | 42.1 | 35.2 | 42.1 | 15.8 | 17.5 | 4.4 | -0.3 | top |  |
| 11 | Zarla's Snack Pouch (276744) | 35.9 |  |  |  | 35.9 | 34.7 | 36.0 | 36.1 | 36.1 | 37.5 | 37.5 | top |  |
| 12 | Bolt's Charged Eyeball (280032) | 0.0 | 32.8 |  |  | 32.8 | 32.8 | 32.8 | 32.8 | 32.8 | 32.8 | 32.8 | top |  |
| 13 | Second Wind (11819) | 16.3 | 15.1 |  |  | 31.4 | 30.8 | 31.4 | 31.5 | 31.5 | 32.1 | 32.1 | top |  |
| 14 | Seed of Eternity (278208) | 31.7 |  |  |  | 31.7 | 27.8 | 31.8 | 16.7 | 16.2 | 4.9 | 2.4 | top |  |
| 15 | Draconic Infused Emblem (22268) | 6.2 | 25.4 |  |  | 31.6 | 31.3 | 31.6 | 28.7 | 30.2 | 30.3 | 29.4 | top |  |
| 16 | Darkmoon Card: Maelstrom (19289) | 0.0 | 31.3 |  |  | 31.3 | 31.3 | 31.3 | 31.3 | 31.3 | 31.3 | 31.3 | top, guide |  |
| 17 | Hand of Justice (11815) | 6.7 | 20.8 |  |  | 27.5 | 27.3 | 27.5 | 27.5 | 27.5 | 27.8 | 27.8 | top |  |
| 18 | Infernal Lasso (219345) | 26.1 |  |  |  | 26.1 | 25.3 | 26.2 | 26.2 | 26.2 | 27.3 | 27.3 | top, unvalued: unmodelled use |  |
| 19 | Defender's Grip Stabilizer (272440) | 27.0 |  |  |  | 27.0 | 22.6 | 27.2 | 10.0 | 8.8 | -6.1 | -9.0 | top, guide |  |
| 20 | Cannonball Runner (13382) | 5.3 |  |  |  | 5.3 | 27.2 | 5.7 | 5.1 | 5.0 | 5.1 | 5.1 | top, unvalued: unmodelled use |  |
| 21 | Mark of the Chosen (17774) | 0.0 | 20.8 |  |  | 20.8 | 20.8 | 20.8 | 20.8 | 20.8 | 20.8 | 20.8 | top |  |
| 22 | Uther's Strength (11302) | 19.6 |  |  |  | 19.6 | 18.9 | 19.6 | 19.7 | 19.7 | 20.4 | 20.5 | top |  |
| 23 | Scalding Flamehoof (280074) | 20.0 |  |  |  | 20.0 | 18.3 | 20.0 | 17.0 | 17.0 | 16.7 | 16.0 | top |  |
| 24 | Behemoth Bones (280065) | 19.0 |  |  |  | 19.0 | 18.4 | 19.0 | 19.1 | 19.1 | 19.9 | 19.9 | top |  |
| 25 | Frostwolf Insignia Rank 6 (17909) | 18.9 |  |  |  | 18.9 | 12.8 | 19.3 | 3.4 | 1.6 | -11.3 | -14.5 | top, unvalued: unmodelled use |  |
| 26 | Counterattack Lodestone (18537) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | 16.9 | 16.9 | 17.6 | 17.6 | top |  |
| 27 | The Hanging Thread (278939) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | 16.9 | 16.9 | 17.6 | 17.6 | top |  |
| 28 | The Lion Horn of Stormwind (14557) | 16.6 |  |  |  | 16.6 | 13.9 | 16.7 | 6.1 | 5.4 | -3.8 | -5.6 | guide |  |
| 29 | Lucky Shovelnose Tuft (280060) | 15.6 |  |  |  | 15.6 | 15.0 | 15.6 | 15.6 | 15.6 | 16.5 | 16.4 | top |  |
| 31 | Defiler's Talisman (20072) | 13.2 |  |  |  | 13.2 | 12.5 | 13.1 | 10.8 | 11.4 | 11.5 | 11.2 | unvalued: unmodelled use |  |
| 32 | Shen'dralar Relic (277559) | 12.8 |  |  |  | 12.8 | 12.1 | 12.7 | 9.6 | 10.7 | 10.9 | 10.3 | guide |  |
| 37 | Force of Will (11810) | 8.3 | 2.9 |  |  | 11.2 | 9.8 | 11.3 | 6.0 | 5.6 | 1.0 | 0.1 | guide |  |
| 38 | Defiler's Talisman (21115) | 11.0 |  |  |  | 11.0 | 10.4 | 10.9 | 9.0 | 9.5 | 9.6 | 9.3 | unvalued: unmodelled use |  |
| 40 | Guardian Talisman (1490) | 9.9 |  |  |  | 9.9 | 9.4 | 9.8 | 8.1 | 8.5 | 8.7 | 8.4 | guide |  |
| 41 | Smotts' Compass (4130) | 9.4 |  |  |  | 9.4 | 6.4 | 9.6 | 1.7 | 0.8 | -5.7 | -7.2 | guide |  |
| 42 | Mark of Tyranny (13966) | 9.4 |  |  |  | 9.4 | 6.4 | 9.6 | 1.7 | 0.8 | -5.7 | -7.2 | guide |  |
| 43 | Frostwolf Insignia Rank 3 (17906) | 9.4 |  |  |  | 9.4 | 6.4 | 9.6 | 1.7 | 0.8 | -5.7 | -7.2 | unvalued: unmodelled use |  |
| 44 | Frostwolf Insignia Rank 4 (17907) | 9.4 |  |  |  | 9.4 | 6.4 | 9.6 | 1.7 | 0.8 | -5.7 | -7.2 | unvalued: unmodelled use |  |
| 45 | Frostwolf Insignia Rank 5 (17908) | 9.4 |  |  |  | 9.4 | 6.4 | 9.6 | 1.7 | 0.8 | -5.7 | -7.2 | unvalued: unmodelled use |  |
| 46 | Arena Grand Master (19024) | 9.4 |  |  |  | 9.4 | 6.4 | 9.6 | 1.7 | 0.8 | -5.7 | -7.2 | guide: unmodelled use |  |
| 49 | Hyper-Radiant Flame Reflector (18638) | 7.4 |  |  |  | 7.4 | 7.1 | 7.3 | 3.9 | 5.7 | 5.8 | 4.8 | unvalued: unmodelled use |  |
| 53 | Glimmering Mithril Insignia (10418) | 4.6 |  |  |  | 4.6 | 4.5 | 4.7 | 3.7 | 4.1 | 4.2 | 4.0 | unvalued: unmodelled use |  |
| 54 | Smoking Heart of the Mountain (11811) | 2.9 |  |  |  | 2.9 | 2.8 | 2.9 | 1.5 | 2.2 | 2.3 | 1.9 | guide |  |
| 62 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (38 of 661 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 296.1 |  |  |  | 296.1 | 285.1 | 296.4 | 296.5 | 296.5 | 308.2 | 308.2 | top, current | yes |
| 2 | Flurry Axe (871) | 0.0 | 196.4 | 63.9 |  | 260.3 | 260.3 | 260.3 | 260.3 | 260.3 | 260.3 | 260.3 | top, guide |  |
| 3 | Blade of Necromancy (22332) | 235.1 |  | 14.2 |  | 249.3 | 241.5 | 249.6 | 250.2 | 250.3 | 259.6 | 259.6 | top, guide |  |
| 4 | Eventide Blade (278221) | 354.8 |  | -132.1 |  | 222.7 | 209.6 | 223.0 | 222.2 | 223.1 | 235.6 | 235.3 | top |  |
| 5 | Dimensional Blade of the Channeler (15219, suffix 990622) | 178.6 |  | 38.6 |  | 217.2 | 211.1 | 217.3 | 216.3 | 216.7 | 223.5 | 223.3 | top, guide |  |
| 6 | Ironfoe (11684) | 0.0 | 242.5 | -36.4 |  | 206.1 | 206.1 | 206.1 | 206.1 | 206.1 | 206.1 | 206.1 | top |  |
| 7 | Rune Sword of the Channeler (15216, suffix 990606) | 148.1 |  | 6.7 |  | 154.8 | 149.7 | 154.9 | 153.9 | 154.3 | 159.9 | 159.8 | top |  |
| 8 | Holy War Sword of the Channeler (15221, suffix 990630) | 196.0 |  | -51.3 |  | 144.7 | 138.0 | 144.8 | 143.7 | 144.1 | 151.6 | 151.4 | top |  |
| 9 | Felstone Reaver of the Channeler (15239, suffix 990622) | 178.6 |  | -45.2 |  | 133.4 | 127.3 | 133.5 | 132.5 | 132.9 | 139.7 | 139.5 | top |  |
| 10 | Demon's Claw of the Channeler (15240, suffix 990630) | 196.0 |  | -67.4 |  | 128.6 | 121.9 | 128.7 | 127.5 | 128.0 | 135.5 | 135.3 | top |  |
| 11 | Lightcrest Hammer (276419) | 0.0 | 196.0 | -69.1 |  | 126.9 | 126.9 | 126.9 | 126.9 | 126.9 | 126.9 | 126.9 | top |  |
| 12 | Battlefell Sabre of the Channeler (15220, suffix 990622) | 178.6 |  | -62.2 |  | 116.4 | 110.3 | 116.5 | 115.5 | 116.0 | 122.7 | 122.6 | top |  |
| 13 | Mind Carver (18396) | 235.1 |  | -124.6 |  | 110.5 | 102.7 | 110.8 | 111.4 | 111.5 | 120.8 | 120.8 | top |  |
| 14 | The Jaw Breaker (22322) | 40.2 |  | 68.2 |  | 108.4 | 106.0 | 108.5 | 108.8 | 109.0 | 109.4 | 109.4 | top |  |
| 15 | Masterwork Stormhammer (12794) | 0.0 | 30.4 | 78.7 |  | 109.1 | 109.1 | 109.1 | 109.1 | 109.1 | 109.1 | 109.1 | top |  |
| 16 | Grave Scepter (15863) | 151.6 |  | -54.0 |  | 97.6 | 91.9 | 97.8 | 97.7 | 97.7 | 103.7 | 103.7 | top, guide |  |
| 17 | Widow Blade of the Channeler (15217, suffix 990614) | 165.5 |  | -77.5 |  | 88.0 | 82.3 | 88.1 | 87.0 | 87.5 | 93.7 | 93.5 | top |  |
| 18 | Iceblade Hacker (13952) | 0.0 | 252.6 | -159.1 |  | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | top, guide |  |
| 19 | Warlord's Axe of the Channeler (15238, suffix 990622) | 178.6 |  | -94.7 |  | 83.9 | 77.7 | 84.0 | 82.9 | 83.4 | 90.2 | 90.0 | top |  |
| 20 | Elemental Attuned Blade (20698) | 105.4 |  | -22.2 |  | 83.2 | 78.6 | 83.3 | 82.9 | 82.9 | 87.0 | 87.0 | top |  |
| 21 | Hanzo Sword (8190) | 0.0 | 14.6 | 70.4 |  | 85.0 | 85.0 | 85.0 | 85.0 | 85.0 | 85.0 | 85.0 | top |  |
| 23 | Bone Slicing Hatchet (18737) | 35.6 |  | 49.1 |  | 84.7 | 81.6 | 84.7 | 77.4 | 76.9 | 74.7 | 73.1 | top |  |
| 24 | Greenhammer (279261) | 42.3 |  | 0.2 |  | 42.5 | 83.8 | 43.2 | 35.9 | 35.8 | 34.9 | 33.4 | top, guide |  |
| 25 | Mastersmith's Hammer (18048) | 243.7 |  | -196.7 |  | 47.0 | 82.7 | 47.8 | 45.5 | 45.8 | 55.0 | 54.6 | top, guide |  |
| 28 | Silent Fang (13953) | 0.0 |  | 74.5 |  | 74.5 | 74.5 | 74.5 | 74.5 | 74.5 | 74.5 | 74.5 | unvalued: unmodelled chance on hit |  |
| 29 | Hammer of the Fallen Thane (227935) | 229.2 |  | -163.5 |  | 65.7 | 56.7 | 65.9 | 64.7 | 65.0 | 73.9 | 73.7 | guide: unmodelled chance on hit |  |
| 34 | Ironwood Blade (279259) | 35.1 |  | -8.5 |  | 26.7 | 69.3 | 27.3 | 23.9 | 24.3 | 25.3 | 24.8 | guide |  |
| 43 | Elderwild Construction Hammer (281586) | 232.5 |  | -193.0 |  | 39.5 | 30.7 | 39.7 | 38.2 | 38.6 | 47.5 | 47.3 | guide |  |
| 51 | Arbiter's Blade (11784) | 213.0 |  | -214.6 |  | -1.6 | 21.5 | -1.0 | -3.0 | -2.7 | 5.3 | 5.0 | guide |  |
| 68 | Fist of Stone (17733) | 12.1 |  | -15.0 |  | -3.0 | -3.6 | -3.0 | -5.1 | -4.6 | -4.4 | -4.8 | unvalued: unmodelled chance on hit |  |
| 75 | Fist of Stone (17943) | 1.9 |  | -14.2 |  | -12.4 | -12.4 | -12.4 | -12.7 | -12.6 | -12.6 | -12.6 | unvalued: unmodelled chance on hit |  |
| 76 | Fist of the Damned (10804) | 4.2 |  | -22.1 |  | -17.9 | -18.6 | -17.9 | -20.5 | -20.7 | -23.0 | -23.5 | unvalued: unmodelled chance on hit |  |
| 99 | Jang'thraze the Protector (9380) | 0.0 |  | -39.1 |  | -39.1 | -39.1 | -39.1 | -39.1 | -39.1 | -39.1 | -39.1 | unvalued: unmodelled use, chance on hit |  |
| 100 | Jang'thraze the Protector (11086) | 0.0 |  | -39.1 |  | -39.1 | -39.1 | -39.1 | -39.1 | -39.1 | -39.1 | -39.1 | unvalued: unmodelled use, chance on hit |  |
| 109 | Blade of Senseless Slaughter (284101) | 30.3 |  | -79.7 |  | -49.3 | -51.0 | -49.4 | -52.2 | -52.2 | -52.0 | -52.7 | unvalued: set not in the sim |  |
| 114 | Mass of McGowan (13006) | 25.1 |  | -78.6 |  | -53.4 | -54.5 | -53.5 | -55.4 | -54.9 | -54.0 | -54.4 | guide |  |
| 132 | Serenity (12781) | 0.0 |  | -77.1 |  | -77.1 | -77.1 | -77.1 | -77.1 | -77.1 | -77.1 | -77.1 | unvalued: unmodelled chance on hit |  |
| 142 | Demonfork (12621) | 0.0 |  | -94.1 |  | -94.1 | -94.1 | -94.1 | -94.1 | -94.1 | -94.1 | -94.1 | unvalued: unmodelled chance on hit |  |

## offhand (58 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 226.0 |  |  |  | 226.0 | 238.4 | 226.5 | 196.5 | 204.2 | 223.3 | 217.0 | top, top shield, current | yes |
| 2 | Evergreen Shield (279262) | 225.3 |  |  |  | 225.3 | 215.5 | 225.4 | 196.4 | 204.6 | 222.6 | 216.2 | top, top shield, guide |  |
| 3 | Masterwork Shield of Blocking (10271, suffix 1678) | 212.7 |  |  |  | 212.7 | 197.0 | 213.2 | 155.8 | 171.9 | 141.0 | 128.9 | top, top shield |  |
| 3 | Masterwork Shield of Magic (10271, suffix 990400) | 179.2 |  |  |  | 179.2 | 172.4 | 179.3 | 158.3 | 164.1 | 180.5 | 175.8 | top, top shield |  |
| 4 | Hyperion Shield of Blocking (10367, suffix 1677) | 212.7 |  |  |  | 212.7 | 197.0 | 213.2 | 155.8 | 171.9 | 141.0 | 128.9 | top, top shield |  |
| 4 | Hyperion Shield of Magic (10367, suffix 990400) | 179.2 |  |  |  | 179.2 | 172.4 | 179.3 | 158.3 | 164.1 | 180.5 | 175.8 | top, top shield |  |
| 5 | Exalted Shield of Blocking (14982, suffix 1678) | 212.7 |  |  |  | 212.7 | 197.0 | 213.2 | 155.8 | 171.9 | 141.0 | 128.9 | top, top shield |  |
| 5 | Exalted Shield of Magic (14982, suffix 990400) | 179.2 |  |  |  | 179.2 | 172.4 | 179.3 | 158.3 | 164.1 | 180.5 | 175.8 | top, top shield |  |
| 6 | Mercurial Guard of Blocking (10158, suffix 1678) | 210.8 |  |  |  | 210.8 | 195.1 | 211.3 | 154.2 | 170.2 | 139.0 | 127.0 | top, top shield |  |
| 6 | Mercurial Guard of Magic (10158, suffix 990400) | 177.2 |  |  |  | 177.2 | 170.6 | 177.4 | 156.7 | 162.5 | 178.5 | 173.9 | top, top shield |  |
| 7 | Draconian Aegis of the Legion (22336) | 193.5 |  |  |  | 193.5 | 186.1 | 193.6 | 169.4 | 176.1 | 193.2 | 188.0 | top, top shield, guide |  |
| 8 | Demon Guard of Blocking (10366, suffix 1675) | 189.3 |  |  |  | 189.3 | 176.3 | 189.7 | 142.0 | 155.3 | 135.2 | 125.1 | top, top shield |  |
| 8 | Demon Guard of Magic (10366, suffix 990410) | 172.1 |  |  |  | 172.1 | 165.6 | 172.2 | 151.9 | 157.5 | 173.1 | 168.6 | top, top shield |  |
| 9 | Skullflame Shield (1168) | 136.3 | 52.6 |  |  | 189.0 | 183.5 | 189.0 | 163.1 | 170.6 | 185.6 | 179.8 | top, top shield, guide |  |
| 10 | Heroic Guard of Blocking (15887, suffix 1675) | 187.9 |  |  |  | 187.9 | 174.9 | 188.2 | 140.9 | 154.1 | 134.0 | 123.9 | top, top shield |  |
| 10 | Heroic Guard of Magic (15887, suffix 990410) | 170.7 |  |  |  | 170.7 | 164.3 | 170.8 | 150.8 | 156.3 | 171.8 | 167.4 | top |  |
| 11 | Engraved Wall of Blocking (10363, suffix 1674) | 184.1 |  |  |  | 184.1 | 171.3 | 184.4 | 137.7 | 150.7 | 130.0 | 120.1 | top |  |
| 11 | Engraved Wall of Magic (10363, suffix 990410) | 166.9 |  |  |  | 166.9 | 160.6 | 167.0 | 147.6 | 153.0 | 167.9 | 163.5 | top |  |
| 12 | Glorious Shield of Blocking (14973, suffix 1674) | 184.1 |  |  |  | 184.1 | 171.3 | 184.4 | 137.7 | 150.7 | 130.0 | 120.1 | top |  |
| 12 | Glorious Shield of Magic (14973, suffix 990410) | 166.9 |  |  |  | 166.9 | 160.6 | 167.0 | 147.6 | 153.0 | 167.9 | 163.5 | top |  |
| 13 | Barrow Bastion (278992) | 183.1 |  |  |  | 183.1 | 171.4 | 183.4 | 138.3 | 144.8 | 148.1 | 138.9 | top |  |
| 14 | Emerald Shield of Blocking (10365, suffix 1674) | 182.2 |  |  |  | 182.2 | 169.5 | 182.6 | 136.1 | 149.1 | 128.0 | 118.2 | top |  |
| 14 | Emerald Shield of Magic (10365, suffix 990225) | 158.5 |  |  |  | 158.5 | 152.5 | 158.6 | 139.5 | 144.8 | 159.1 | 154.8 | top |  |
| 15 | Observer's Shield (18485) | 143.5 |  |  |  | 143.5 | 180.7 | 144.3 | 118.7 | 124.9 | 139.4 | 134.1 | top, top shield, guide |  |
| 16 | Ornate Shield of Blocking (10362, suffix 1674) | 180.3 |  |  |  | 180.3 | 167.7 | 180.7 | 134.5 | 147.4 | 126.0 | 116.2 | top |  |
| 17 | Templar Shield of Blocking (10364, suffix 1674) | 180.3 |  |  |  | 180.3 | 167.7 | 180.7 | 134.5 | 147.4 | 126.0 | 116.2 | top |  |
| 18 | Triumphant Shield of Magic (15687, suffix 990400) | 179.2 |  |  |  | 179.2 | 172.4 | 179.3 | 158.3 | 164.1 | 180.5 | 175.8 | top, top shield |  |
| 19 | Bloodfur Bulwark (280063) | 178.4 |  |  |  | 178.4 | 167.3 | 178.5 | 136.3 | 147.8 | 143.4 | 134.4 | top, guide |  |
| 20 | Lofty Shield of Blocking (14930, suffix 1673) | 177.0 |  |  |  | 177.0 | 164.5 | 177.4 | 131.6 | 144.4 | 122.5 | 112.8 | top |  |
| 21 | High Chief's Shield of Blocking (14964, suffix 1672) | 175.1 |  |  |  | 175.1 | 162.7 | 175.5 | 130.0 | 142.7 | 120.6 | 110.9 | top |  |
| 22 | Barrier Shield (18499) | 174.7 |  |  |  | 174.7 | 163.9 | 174.9 | 133.7 | 145.0 | 143.0 | 134.1 | guide |  |
| 25 | Plague Defiled Buckler (276456) | 172.5 |  |  |  | 172.5 | 165.8 | 172.5 | 149.2 | 155.6 | 171.4 | 166.3 | top |  |
| 26 | Magnificent Guard of Magic (15675, suffix 990410) | 170.7 |  |  |  | 170.7 | 164.3 | 170.8 | 150.8 | 156.3 | 171.8 | 167.4 | top |  |
| 29 | Impenetrable Wall of Magic (15667, suffix 990410) | 168.8 |  |  |  | 168.8 | 162.4 | 168.9 | 149.2 | 154.6 | 169.8 | 165.4 | top |  |
| 32 | Intricately Runed Shield (18696) | 163.8 |  |  |  | 163.8 | 157.1 | 163.7 | 139.3 | 145.7 | 167.5 | 162.0 | top, guide |  |
| 37 | Rhombeard Protector (13205) | 164.4 |  |  |  | 164.4 | 157.0 | 164.5 | 141.5 | 147.6 | 163.3 | 158.3 | top |  |
| 38 | The Immovable Object (19321) | 161.2 |  |  |  | 161.2 | 154.3 | 161.1 | 133.6 | 140.8 | 163.3 | 157.2 | top, guide |  |
| 41 | Draconian Deflector (12602) | 158.8 |  |  |  | 158.8 | 149.7 | 158.9 | 119.8 | 126.3 | 129.8 | 121.8 | guide |  |
| 52 | Blackskull Shield (1169) | 147.0 |  |  |  | 147.0 | 142.8 | 147.1 | 126.8 | 132.5 | 144.7 | 140.1 | guide |  |
| 53 | Darrowshire Strongguard (14002) | 146.2 |  |  |  | 146.2 | 139.0 | 146.3 | 115.1 | 121.3 | 130.5 | 124.1 | guide |  |
| 59 | Sacred Protector (16998) | 143.1 |  |  |  | 143.1 | 136.3 | 143.1 | 117.0 | 123.8 | 138.5 | 133.1 | guide |  |
| 66 | Garrett Family Crest (13083) | 137.2 |  |  |  | 137.2 | 130.8 | 137.3 | 112.0 | 117.9 | 131.5 | 125.8 | guide |  |
| 67 | Argent Defender (13243) | 137.0 |  |  |  | 137.0 | 131.4 | 137.0 | 112.3 | 119.0 | 133.6 | 128.3 | guide |  |
| 90 | Therazane's Touch (19315) | 94.7 |  |  |  | 94.7 | 91.5 | 94.8 | 95.1 | 95.1 | 98.8 | 98.9 | top held |  |
| 92 | Ancient Cornerstone Grimoire (17067) | 76.4 |  |  |  | 76.4 | 72.5 | 76.5 | 74.3 | 74.6 | 77.4 | 77.1 | top held, unvalued: unmodelled use |  |
| 93 | Spirit of Aquementas (11904) | 68.6 |  |  |  | 68.6 | 66.3 | 68.7 | 68.8 | 68.9 | 71.6 | 71.6 | top held |  |
| 94 | Obsidian Bauble (18316) | 68.9 |  |  |  | 68.9 | 65.4 | 69.0 | 68.8 | 68.8 | 71.0 | 70.9 | top held |  |
| 95 | Tome of the Lost (22253) | 68.7 |  |  |  | 68.7 | 65.7 | 68.7 | 67.0 | 67.3 | 69.8 | 69.6 | top held |  |
| 97 | High Councillor's Scepter of Magic (15941, suffix 990400) | 62.1 |  |  |  | 62.1 | 60.0 | 62.1 | 62.3 | 62.3 | 64.8 | 64.8 | top held |  |
| 98 | Master's Rod of Magic (15942, suffix 990400) | 62.1 |  |  |  | 62.1 | 60.0 | 62.1 | 62.3 | 62.3 | 64.8 | 64.8 | top held |  |
| 99 | Eternal Rod of Magic (15989, suffix 990400) | 62.1 |  |  |  | 62.1 | 60.0 | 62.1 | 62.3 | 62.3 | 64.8 | 64.8 | top held |  |
| 100 | Scepter of Interminable Focus (22329) | 43.5 |  |  |  | 43.5 | 62.4 | 44.0 | 43.2 | 43.3 | 43.8 | 43.6 | top held |  |
| 102 | Bonecaster's Star of Magic (15986, suffix 990410) | 58.8 |  |  |  | 58.8 | 56.8 | 58.8 | 59.0 | 59.0 | 61.3 | 61.4 | top held |  |
| 103 | Astral Orb of Magic (15987, suffix 990410) | 58.8 |  |  |  | 58.8 | 56.8 | 58.8 | 59.0 | 59.0 | 61.3 | 61.4 | top held |  |
| 105 | Skull of Burning Shadows (13524) | 14.8 |  |  |  | 14.8 | 58.3 | 15.4 | 12.4 | 13.2 | 13.5 | 12.8 | top held |  |
| 138 | Book of the Dead (13353) | 11.3 |  |  |  | 11.3 | 9.5 | 11.2 | 8.8 | 9.1 | 9.4 | 9.1 | unvalued: unmodelled use |  |
| 141 | Furbolg Medicine Pouch (16768) | 11.0 |  |  |  | 11.0 | 10.4 | 10.9 | 9.0 | 9.5 | 9.6 | 9.3 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -33.9 |  |  |  | -33.9 | -31.1 | -33.9 | -26.9 | -26.0 | -23.4 | -21.7 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 13.7 |  |  |  | 13.7 | 12.8 | 13.6 | 13.0 | 12.9 | 21.3 | 21.0 | top, guide |  |
| 2 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current | yes |
| 9 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Libram of the Wild Sky (278278) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

