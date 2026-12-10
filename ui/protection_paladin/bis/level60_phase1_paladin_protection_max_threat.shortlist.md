# Shortlist: paladin_protection_max_threat

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `aaf1021fbfeff9dc347d`, in 13m55s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.5% (above 8% hit), Defense 329.0 (below 440 Defense), miss+dodge+parry+block 37.7% (below uncrushable).

Final set: hit 8.5% (above 8% hit), Defense 330.0 (below 440 Defense), miss+dodge+parry+block 37.8% (below uncrushable).

Weights per point (the six largest):

- current: Crit 36.4723, Expertise 31.7151, Block 20.4538, Parry 16.0942, Hit 11.3285, Dodge 10.0480
- below 8% hit: Hit 54.1234, Crit 34.3549, Expertise 32.2964, Block 18.7180, Parry 12.4360, Dodge 7.3264
- above 8% hit: Crit 36.3862, Expertise 31.9121, Block 20.6131, Parry 16.2093, Hit 11.3412, Dodge 10.1869
- below 440 Defense: Crit 37.1490, Expertise 33.4193, Block 11.2053, Hit 10.9166, Parry 4.2664, SpellPower 3.2833
- above 440 Defense: Crit 36.8716, Expertise 32.8060, Block 12.8815, Hit 10.9987, Parry 3.8936, SpellPower 3.2852
- below uncrushable: Crit 37.1641, Expertise 33.3199, Hit 10.7284, Dodge -6.3554, SpellPower 3.4133, SpellDamage 3.4133
- above uncrushable: Crit 37.0635, Expertise 34.3341, Hit 10.9116, Dodge -7.7721, SpellPower 3.4144, SpellDamage 3.4144

## head (50 of 2527 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 192.8 |  |  |  | 192.8 | 272.8 | 192.8 | 187.0 | 188.1 | 194.1 | 193.9 | top, current | yes |
| 2 | Lionheart Helm (12640) | 150.0 |  |  |  | 150.0 | 229.8 | 149.9 | 145.1 | 145.5 | 147.7 | 147.3 | top, guide |  |
| 3 | Justice Greathelm (280937) | 181.9 |  |  | 14.3 | 196.2 | 187.4 | 197.0 | 159.1 | 161.3 | 134.9 | 131.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Judgement Crown (16955) | 186.3 |  |  |  | 186.3 | 180.3 | 186.5 | 176.8 | 177.2 | 184.6 | 184.4 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Soulforge Greathelm (226976) | 153.1 |  |  | 21.1 | 174.1 | 168.5 | 174.2 | 166.6 | 166.9 | 171.8 | 171.6 | top |  |
| 6 | Mask of the Unforgiven (13404) | 91.5 |  |  |  | 91.5 | 173.2 | 91.7 | 80.7 | 79.5 | 72.8 | 72.3 | top |  |
| 7 | Vanguard Greathelm (279490) | 170.8 |  |  |  | 170.8 | 164.9 | 171.3 | 151.7 | 150.8 | 148.4 | 147.6 | top |  |
| 8 | Helm of the Murkwatch (278417) | 130.1 |  |  |  | 130.1 | 169.4 | 130.3 | 122.8 | 122.8 | 127.2 | 127.8 | top |  |
| 9 | Spellweaver's Turban (22267) | 123.1 |  |  |  | 123.1 | 161.9 | 123.0 | 122.3 | 122.5 | 126.6 | 126.7 | top |  |
| 10 | Helm of the Empty Vessel (278432) | 157.0 |  |  |  | 157.0 | 151.0 | 157.4 | 143.1 | 142.3 | 144.9 | 143.6 | top |  |
| 11 | Justice Crown (280930) | 143.0 |  |  | 13.0 | 155.9 | 151.5 | 156.1 | 147.5 | 147.9 | 153.7 | 153.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Helm of the Executioner (22411) | 89.2 |  |  |  | 89.2 | 152.3 | 89.5 | 80.0 | 80.8 | 83.0 | 83.6 | top, guide |  |
| 13 | Mask of Festering Madness (278237) | 105.0 |  |  |  | 105.0 | 151.3 | 105.7 | 89.2 | 86.6 | 81.4 | 79.4 | top |  |
| 14 | Blue Dragonscale Helm (252604) | 112.0 |  |  |  | 112.0 | 151.0 | 112.0 | 108.5 | 108.6 | 112.4 | 112.2 | top |  |
| 15 | Helm of the Unbreakable (278315) | 148.8 |  |  |  | 148.8 | 146.0 | 149.7 | 131.5 | 129.8 | 124.3 | 124.6 | top |  |
| 16 | Blessed Plate Helm (250593) | 121.7 |  |  | 23.2 | 144.9 | 141.2 | 145.0 | 139.7 | 140.4 | 145.0 | 144.8 | top |  |
| 17 | Outlaw's Collar (279253) | 141.9 |  |  |  | 141.9 | 134.9 | 142.5 | 128.6 | 126.1 | 123.2 | 121.8 | top |  |
| 18 | Soulforge Crown (226981) | 120.0 |  |  | 21.1 | 141.0 | 136.4 | 141.1 | 133.5 | 133.5 | 137.0 | 136.8 | top |  |
| 19 | Enriched Thorium Helm (250597) | 140.4 |  |  |  | 140.4 | 135.1 | 140.8 | 122.5 | 121.5 | 116.6 | 115.4 | top, guide |  |
| 20 | Carrion Scorpid Helm (18479) | 98.0 |  |  |  | 98.0 | 138.6 | 98.1 | 93.2 | 93.5 | 96.5 | 96.9 | top |  |
| 21 | Greathelm of the Colossus (278258) | 98.2 |  |  |  | 98.2 | 138.4 | 98.4 | 89.9 | 91.4 | 94.6 | 93.7 | top |  |
| 22 | Soulforge Faceguard (226989) | 115.7 |  |  | 21.1 | 136.7 | 133.2 | 137.2 | 121.2 | 120.6 | 119.9 | 119.7 | top, guide |  |
| 23 | Crown of the Blackmaw (278960) | 136.6 |  |  |  | 136.6 | 129.3 | 137.0 | 116.3 | 116.4 | 116.6 | 115.2 | top |  |
| 24 | Exalted Helmet of Magic (14979, suffix 990558) | 133.0 |  |  |  | 133.0 | 128.7 | 133.0 | 128.7 | 129.4 | 134.4 | 134.0 | top |  |
| 25 | Hyperion Helm of Magic (10388, suffix 990558) | 132.7 |  |  |  | 132.7 | 128.3 | 132.7 | 128.4 | 129.1 | 134.1 | 133.7 | top, guide |  |
| 26 | Starsong Circlet (278457) | 131.6 |  |  |  | 131.6 | 127.0 | 131.7 | 126.7 | 125.9 | 131.1 | 131.8 | top |  |
| 27 | Commander's Helm of Magic (10379, suffix 990568) | 128.7 |  |  |  | 128.7 | 124.5 | 128.7 | 124.5 | 125.2 | 130.0 | 129.7 | top |  |
| 28 | Crown of the Hollow Queen (278615) | 127.6 |  |  |  | 127.6 | 123.2 | 127.6 | 123.6 | 122.9 | 128.0 | 128.6 | top |  |
| 30 | Triumphant Skullcap of Magic (15684, suffix 990558) | 122.1 |  |  |  | 122.1 | 118.0 | 122.1 | 119.8 | 120.3 | 124.9 | 124.7 | top |  |
| 31 | Masterwork Circlet of Magic (10272, suffix 990558) | 121.9 |  |  |  | 121.9 | 117.8 | 121.9 | 119.7 | 120.1 | 124.7 | 124.5 | top |  |
| 42 | Grand Crusader's Helm (18718) | 118.2 |  |  |  | 118.2 | 115.1 | 118.4 | 110.8 | 111.5 | 116.0 | 116.0 | guide |  |
| 68 | Lightforge Helm (16727) | 84.4 |  |  | 22.2 | 106.5 | 103.7 | 106.9 | 95.3 | 95.2 | 96.3 | 95.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Justice Headpiece (280936) | 97.8 |  |  | 7.4 | 105.2 | 102.4 | 105.5 | 95.9 | 96.1 | 99.8 | 99.9 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 77 | Helm of Valor (16731) | 96.1 |  |  | 7.7 | 103.9 | 101.1 | 104.4 | 91.3 | 91.0 | 91.8 | 91.2 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Coif of Elements (16667) | 81.2 |  |  | 22.1 | 103.4 | 100.5 | 103.5 | 98.1 | 98.0 | 101.4 | 101.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Beaststalker's Cap (16677) | 82.6 |  |  | 6.5 | 89.1 | 84.7 | 89.7 | 75.1 | 73.1 | 70.1 | 68.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Dreadmist Mask (16698) | 68.4 |  |  | 20.5 | 88.9 | 86.4 | 89.0 | 85.5 | 85.0 | 87.9 | 88.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Enchanted Thorium Helm (12620) | 87.9 |  |  |  | 87.9 | 84.4 | 88.5 | 68.0 | 66.9 | 58.8 | 57.4 | guide |  |
| 114 | Shadowcraft Cap (16707) | 81.3 |  |  | 6.5 | 87.8 | 83.6 | 88.4 | 75.6 | 73.6 | 70.6 | 69.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | The Black Helm (276071) | 86.0 |  |  |  | 86.0 | 82.8 | 86.6 | 67.6 | 66.6 | 59.8 | 58.6 | guide |  |
| 122 | Imperial Plate Helm (12427) | 66.3 |  |  | 15.3 | 81.6 | 80.3 | 81.9 | 74.7 | 75.3 | 77.8 | 77.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 126 | Savage Gladiator Helm (11729) | 79.1 |  |  |  | 79.1 | 76.4 | 79.6 | 67.9 | 66.9 | 66.2 | 65.5 | unvalued: set not in the sim |  |
| 128 | The Postmaster's Band (13390) | 66.7 |  |  | 11.5 | 78.2 | 75.5 | 78.2 | 75.6 | 75.1 | 78.0 | 78.1 | set partner |  |
| 130 | Defias Enforcer's Mask (287019) | 75.4 |  |  |  | 75.4 | 75.5 | 75.8 | 73.0 | 72.4 | 74.5 | 76.2 | unvalued: set not in the sim |  |
| 134 | Magister's Crown (16686) | 54.3 |  |  | 20.5 | 74.8 | 72.6 | 74.9 | 72.2 | 71.6 | 74.0 | 74.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Wildheart Cowl (16720) | 45.5 |  |  | 26.1 | 71.6 | 69.8 | 71.7 | 68.2 | 67.9 | 70.0 | 70.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 64.9 |  |  |  | 64.9 | 61.9 | 65.4 | 45.8 | 44.6 | 35.5 | 34.1 | guide |  |
| 152 | Devout Crown (16693) | 43.6 |  |  | 20.5 | 64.1 | 62.4 | 64.2 | 60.9 | 60.4 | 62.3 | 62.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Twilight Cultist Cowl (20408) | 3.2 |  |  |  | 3.2 | 3.1 | 3.2 | 2.6 | 2.7 | 2.8 | 2.7 | unvalued: set not in the sim |  |
| 227 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 75.6 |  |  |  | 75.6 | 115.2 | 75.8 | 70.3 | 70.5 | 69.1 | 68.6 | top |  |
| 2 | King's Covenant (278495) | 90.0 |  |  |  | 90.0 | 112.5 | 90.0 | 89.9 | 89.8 | 93.0 | 93.1 | top |  |
| 3 | Skywarden Pendant (278298) | 50.8 |  |  |  | 50.8 | 91.2 | 51.1 | 43.9 | 42.6 | 39.8 | 38.9 | top |  |
| 4 | Nacreous Shell Necklace (22403) | 49.2 |  |  |  | 49.2 | 90.7 | 49.2 | 47.6 | 47.5 | 48.8 | 49.2 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 35.2 |  |  |  | 35.2 | 89.5 | 35.4 | 27.0 | 26.1 | 20.2 | 19.8 | top, guide |  |
| 6 | Orb of the Darkmoon (19426) | 83.4 |  |  |  | 83.4 | 80.9 | 83.4 | 81.9 | 81.9 | 85.1 | 85.5 | top, guide |  |
| 7 | Gorget of Remorse (278475) | 57.7 |  |  |  | 57.7 | 78.6 | 57.9 | 56.4 | 56.1 | 57.8 | 58.7 | top |  |
| 8 | Star of Mystaria (12103) | 23.0 |  |  |  | 23.0 | 78.4 | 23.1 | 21.2 | 21.1 | 21.2 | 21.6 | top |  |
| 9 | Great Bear's Mark (278323) | 74.4 |  |  |  | 74.4 | 73.0 | 74.8 | 67.7 | 66.1 | 62.1 | 62.6 | top, current | yes |
| 10 | Pendant of Celerity (22340) | 33.8 |  |  |  | 33.8 | 74.7 | 34.0 | 29.5 | 28.6 | 26.1 | 25.2 | top |  |
| 11 | Beads of Ogre Might (22150) | 32.0 |  |  |  | 32.0 | 74.4 | 32.0 | 30.6 | 30.6 | 31.1 | 31.6 | top |  |
| 12 | Whisperchain Amulet (278453) | 69.7 |  |  |  | 69.7 | 66.8 | 69.7 | 68.9 | 68.6 | 70.1 | 70.4 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 24.8 |  |  |  | 24.8 | 67.6 | 24.9 | 22.4 | 22.3 | 22.5 | 23.2 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 67.2 |  |  |  | 67.2 | 63.1 | 67.6 | 58.3 | 56.4 | 53.2 | 51.5 | top |  |
| 15 | Emberfury Talisman (12929) | 67.0 |  |  |  | 67.0 | 64.4 | 67.0 | 65.4 | 66.0 | 67.1 | 67.2 | top |  |
| 16 | Riptide Pendant (278933) | 65.2 |  |  |  | 65.2 | 62.5 | 65.2 | 64.5 | 64.2 | 65.7 | 65.9 | top |  |
| 17 | Sentimental Locket (276740) | 21.3 |  |  |  | 21.3 | 63.7 | 21.3 | 20.9 | 21.0 | 21.2 | 21.3 | top |  |
| 18 | Eskhandar's Collar (18205) | 60.9 |  |  |  | 60.9 | 56.2 | 61.1 | 51.3 | 49.6 | 43.5 | 42.5 | top |  |
| 19 | Seed of Unreason (278271) | 56.7 |  |  |  | 56.7 | 53.8 | 56.6 | 57.4 | 57.1 | 58.2 | 58.1 | top |  |
| 20 | Shockseed Amulet (278546) | 53.6 |  |  |  | 53.6 | 50.7 | 53.6 | 52.3 | 51.4 | 52.5 | 52.8 | top |  |
| 21 | Beads of Ogre Mojo (22149) | 51.5 |  |  |  | 51.5 | 49.7 | 51.5 | 50.4 | 50.1 | 52.2 | 52.4 | top, guide |  |
| 22 | Mark of Fordring (15411) | 51.0 |  |  |  | 51.0 | 48.4 | 50.9 | 51.8 | 51.5 | 52.4 | 52.3 | top |  |
| 23 | Conqueror's Pendant (270126) | 50.8 |  |  |  | 50.8 | 49.1 | 50.8 | 49.7 | 49.6 | 51.6 | 51.8 | top |  |
| 24 | Oath of Elune (278538) | 50.1 |  |  |  | 50.1 | 45.7 | 50.6 | 33.0 | 30.7 | 19.1 | 17.3 | top |  |
| 25 | Archlight Talisman (15856) | 49.0 |  |  |  | 49.0 | 47.3 | 49.0 | 47.7 | 47.5 | 49.5 | 49.7 | top, guide |  |
| 26 | Illegible Dogtags (274384) | 48.3 |  |  |  | 48.3 | 46.7 | 48.3 | 47.6 | 47.5 | 49.4 | 49.6 | top |  |
| 27 | Lady Maye's Pendant (14558) | 49.1 |  |  |  | 49.1 | 47.3 | 49.1 | 47.3 | 46.9 | 49.0 | 49.2 | top |  |
| 29 | Museum Keeper's Chain (281636) | 47.8 |  |  |  | 47.8 | 46.2 | 47.8 | 46.2 | 45.9 | 47.9 | 48.2 | top |  |
| 31 | Animated Chain Necklace (18723) | 44.3 |  |  |  | 44.3 | 43.0 | 44.3 | 43.2 | 43.1 | 44.8 | 45.1 | top |  |
| 36 | Talisman of Evasion (13177) | 40.2 |  |  |  | 40.2 | 34.2 | 40.7 | 21.4 | 18.2 | 2.5 | -0.9 | guide |  |
| 52 | Verek's Collar (11755) | 31.9 |  |  |  | 31.9 | 28.0 | 32.2 | 18.9 | 17.0 | 7.3 | 5.5 | guide |  |
| 60 | Medallion of Grand Marshal Morris (13091) | 27.6 |  |  |  | 27.6 | 24.8 | 27.9 | 14.2 | 12.2 | 0.7 | -1.0 | guide |  |
| 77 | Drakefire Amulet (16309) | 16.1 |  |  |  | 16.1 | 16.4 | 16.2 | 12.1 | 13.8 | 13.8 | 14.0 | guide |  |
| 89 | Lei of Lilies (1315) | 10.4 |  |  |  | 10.4 | 10.4 | 10.5 | 8.8 | 8.7 | 9.1 | 9.4 | unvalued: unmodelled use |  |
| 93 | Lady Alizabeth's Pendant (13002) | 8.4 |  |  |  | 8.4 | 8.3 | 8.5 | 7.1 | 6.9 | 7.3 | 7.5 | guide |  |

## shoulder (51 of 2195 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Spaulders (280929) | 112.4 |  |  | 13.0 | 125.3 | 165.1 | 125.5 | 117.7 | 118.3 | 122.0 | 122.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Thundercrest Pauldrons (278297) | 126.8 |  |  |  | 126.8 | 163.9 | 127.4 | 106.2 | 104.7 | 97.0 | 94.7 | top |  |
| 3 | Pauldrons of the Hollow God (278431) | 90.7 |  |  |  | 90.7 | 152.6 | 90.9 | 84.5 | 84.6 | 87.1 | 87.5 | top |  |
| 4 | Auroral Epaulets (278607) | 107.0 |  |  |  | 107.0 | 145.9 | 107.0 | 105.1 | 105.0 | 108.6 | 108.5 | top |  |
| 5 | Justice Spaulders (273910) | 103.3 |  |  |  | 103.3 | 139.1 | 103.5 | 96.3 | 96.9 | 100.3 | 100.2 | top |  |
| 6 | Dreamless Sky Epaulets (278441) | 96.6 |  |  |  | 96.6 | 136.5 | 96.7 | 93.4 | 93.2 | 96.4 | 96.8 | top |  |
| 7 | Lightforge Spaulders (16729) | 75.1 |  |  | 22.2 | 97.3 | 133.6 | 97.6 | 88.0 | 87.9 | 88.6 | 88.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Pauldrons of Zin-Azshari (278526) | 132.2 |  |  |  | 132.2 | 128.1 | 132.4 | 124.9 | 125.5 | 130.8 | 130.5 | top |  |
| 9 | Soulforge Spaulders (226969) | 110.9 |  |  | 21.1 | 131.9 | 130.3 | 132.3 | 127.0 | 126.8 | 130.4 | 131.2 | top, current | yes |
| 10 | Darkspear Mantle (272107) | 128.6 |  |  |  | 128.6 | 124.8 | 128.9 | 120.5 | 120.8 | 124.3 | 124.7 | top |  |
| 11 | Soulforge Pauldrons (226987) | 106.2 |  |  | 21.1 | 127.3 | 122.3 | 127.8 | 104.1 | 105.1 | 90.6 | 88.3 | top, guide |  |
| 12 | Darkspear Epaulets (272106) | 125.4 |  |  |  | 125.4 | 117.9 | 125.9 | 110.7 | 108.0 | 103.3 | 100.5 | top |  |
| 13 | Defiler's Plate Spaulders (20212) | 112.5 |  |  | 11.0 | 123.5 | 118.9 | 124.1 | 108.6 | 107.6 | 106.6 | 104.9 | top |  |
| 14 | Spaulders of Lost Paths (278421) | 85.8 |  |  |  | 85.8 | 122.5 | 86.4 | 66.3 | 63.4 | 53.1 | 50.4 | top |  |
| 15 | Spaulders of the King's Hunt (278410) | 79.4 |  |  |  | 79.4 | 118.8 | 79.8 | 67.4 | 66.1 | 64.1 | 63.1 | top |  |
| 16 | Darkspear Pauldrons (272105) | 117.0 |  |  |  | 117.0 | 109.7 | 117.5 | 104.0 | 101.1 | 96.1 | 93.4 | top |  |
| 17 | Drake Root Pauldrons (278394) | 115.8 |  |  |  | 115.8 | 108.6 | 116.3 | 92.9 | 91.8 | 88.5 | 85.7 | top |  |
| 18 | Skyhowl Spaulder (278959) | 113.6 |  |  |  | 113.6 | 108.6 | 113.5 | 111.0 | 110.5 | 115.1 | 114.8 | top |  |
| 19 | Justice Epaulets (280935) | 105.8 |  |  | 7.4 | 113.2 | 109.4 | 113.3 | 105.9 | 106.0 | 108.8 | 108.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Justice Pauldrons (280942) | 98.2 |  |  | 14.3 | 112.5 | 108.9 | 112.9 | 97.7 | 97.0 | 94.4 | 93.6 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 21 | Truestrike Shoulders (12927) | 47.3 |  |  |  | 47.3 | 111.0 | 47.4 | 44.0 | 44.2 | 44.9 | 45.5 | top |  |
| 22 | Darkspear Spaulders (272108) | 109.5 |  |  |  | 109.5 | 106.4 | 109.8 | 100.8 | 101.2 | 104.1 | 104.4 | top |  |
| 23 | Defiler's Lamellar Spaulders (20184) | 108.8 |  |  |  | 108.8 | 103.9 | 109.4 | 94.5 | 93.3 | 92.4 | 90.4 | top |  |
| 24 | Blessed Plate Pauldrons (250586) | 82.4 |  |  | 23.2 | 105.6 | 103.3 | 105.7 | 101.2 | 101.7 | 104.8 | 104.7 | top |  |
| 25 | Hyperion Pauldrons of Magic (10390, suffix 990447) | 104.6 |  |  |  | 104.6 | 101.3 | 104.6 | 100.6 | 101.2 | 105.1 | 104.8 | top |  |
| 27 | Stockade Pauldrons (14552) | 104.3 |  |  |  | 104.3 | 99.7 | 104.8 | 84.5 | 83.1 | 74.3 | 72.7 | top, guide |  |
| 28 | Crystalline Pauldrons (279904) | 100.8 |  |  |  | 100.8 | 98.0 | 101.0 | 95.9 | 96.0 | 99.1 | 99.6 | top |  |
| 29 | Mantle of the Timbermaw (19050) | 97.3 |  |  |  | 97.3 | 92.7 | 97.2 | 97.3 | 96.9 | 99.7 | 99.4 | top |  |
| 31 | Savage Gladiator Shoulders (277117) | 56.4 |  |  |  | 56.4 | 98.5 | 56.6 | 51.2 | 51.5 | 53.0 | 53.4 | unvalued: set not in the sim |  |
| 33 | Exalted Epaulets of Magic (14981, suffix 990454) | 97.7 |  |  |  | 97.7 | 94.6 | 97.7 | 93.7 | 94.4 | 98.0 | 97.6 | top |  |
| 35 | Commander's Pauldrons of Magic (10383, suffix 990454) | 97.4 |  |  |  | 97.4 | 94.2 | 97.4 | 93.4 | 94.1 | 97.7 | 97.3 | top |  |
| 36 | Masterwork Pauldrons of Magic (10274, suffix 990447) | 94.7 |  |  |  | 94.7 | 91.5 | 94.7 | 92.5 | 92.9 | 96.5 | 96.3 | top |  |
| 37 | Triumphant Shoulder Pads of Magic (15686, suffix 990447) | 94.7 |  |  |  | 94.7 | 91.5 | 94.7 | 92.5 | 92.9 | 96.5 | 96.3 | top |  |
| 42 | Spaulders of Valor (16733) | 85.4 |  |  | 7.7 | 93.2 | 89.4 | 93.7 | 77.7 | 76.6 | 72.0 | 70.4 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Soulforge Epaulets (226979) | 63.2 |  |  | 21.1 | 84.2 | 82.4 | 84.4 | 77.2 | 77.5 | 79.9 | 79.8 | set partner |  |
| 71 | Slamshot Shoulders (13166) | 62.5 |  |  |  | 62.5 | 83.2 | 62.7 | 54.6 | 55.1 | 56.9 | 57.4 | guide |  |
| 72 | Warder's Pauldrons (250578) | 82.3 |  |  |  | 82.3 | 78.1 | 82.7 | 64.5 | 63.0 | 53.4 | 51.6 | guide |  |
| 82 | Shadowcraft Spaulders (16708) | 67.4 |  |  | 6.5 | 73.9 | 78.2 | 74.4 | 62.7 | 60.6 | 56.2 | 54.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Dreadmist Mantle (16701) | 55.9 |  |  | 20.5 | 76.4 | 74.7 | 76.5 | 73.5 | 73.2 | 75.5 | 75.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Ebonsteel Spaulders (12557) | 75.9 |  |  |  | 75.9 | 73.3 | 76.3 | 64.7 | 64.5 | 64.5 | 63.5 | guide |  |
| 94 | Bile-etched Spaulders (18384) | 74.7 |  |  |  | 74.7 | 71.1 | 75.1 | 59.8 | 58.9 | 53.1 | 51.5 | guide |  |
| 101 | Stormshroud Shoulders (15058) | 65.3 |  |  | 7.6 | 72.9 | 68.1 | 73.1 | 62.3 | 60.8 | 54.9 | 53.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 105 | Defiler's Epaulets (20176) | 68.8 |  |  | 3.8 | 72.6 | 70.6 | 72.7 | 67.7 | 67.8 | 70.5 | 70.8 | set partner |  |
| 122 | Wildheart Spaulders (16718) | 41.4 |  |  | 26.1 | 67.5 | 65.9 | 67.5 | 64.5 | 64.3 | 66.0 | 66.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Beaststalker's Mantle (16679) | 56.9 |  |  | 6.5 | 63.4 | 60.8 | 63.7 | 53.7 | 52.7 | 51.4 | 50.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Imperial Plate Shoulders (12428) | 47.7 |  |  | 15.3 | 63.0 | 62.1 | 63.2 | 57.7 | 58.2 | 60.0 | 60.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 141 | Pauldrons of Elements (16669) | 38.9 |  |  | 22.1 | 61.0 | 59.6 | 61.1 | 56.1 | 55.9 | 57.5 | 57.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Magister's Mantle (16689) | 38.9 |  |  | 20.5 | 59.4 | 57.7 | 59.4 | 57.5 | 57.1 | 58.8 | 58.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Defias Enforcer's Shoulderpads (276741) | 53.2 |  |  |  | 53.2 | 51.6 | 53.3 | 50.5 | 50.4 | 51.9 | 52.2 | unvalued: set not in the sim |  |
| 173 | Devout Mantle (16695) | 23.7 |  |  | 20.5 | 44.2 | 42.9 | 44.2 | 42.5 | 42.1 | 43.2 | 43.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 3.0 |  |  |  | 3.0 | 2.9 | 3.0 | 2.4 | 2.5 | 2.6 | 2.5 | unvalued: set not in the sim |  |

## back (33 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 85.7 |  |  |  | 85.7 | 130.4 | 85.7 | 83.2 | 83.2 | 85.8 | 86.2 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 67.2 |  |  |  | 67.2 | 107.8 | 67.2 | 66.4 | 66.4 | 68.4 | 68.5 | top, guide |  |
| 3 | Eskhandar's Pelt (18204) | 65.8 |  |  |  | 65.8 | 106.6 | 65.9 | 63.3 | 63.1 | 63.7 | 64.3 | top |  |
| 4 | Cloak of the Unerring (278412) | 63.2 |  |  |  | 63.2 | 104.0 | 63.5 | 57.9 | 57.3 | 57.1 | 56.8 | top |  |
| 5 | Sapphiron Drape (17078) | 84.0 |  |  |  | 84.0 | 80.8 | 84.0 | 82.5 | 82.2 | 84.9 | 85.1 | top |  |
| 6 | Omenfur Pelt (278962) | 65.1 |  |  |  | 65.1 | 83.2 | 65.6 | 55.0 | 53.2 | 49.8 | 48.5 | top |  |
| 7 | Howler's Furs (272414) | 37.6 |  |  |  | 37.6 | 79.9 | 37.7 | 35.6 | 35.7 | 36.4 | 36.9 | top |  |
| 8 | Cloak of the Verdant Conclave (278446) | 78.1 |  |  |  | 78.1 | 76.3 | 78.7 | 68.5 | 66.6 | 60.1 | 60.2 | top |  |
| 9 | Stalwart Cloak (272415) | 31.9 |  |  |  | 31.9 | 74.7 | 32.0 | 28.2 | 28.4 | 28.8 | 29.3 | top, guide |  |
| 10 | Decayer's Drape (278270) | 27.4 |  |  |  | 27.4 | 68.9 | 27.3 | 25.8 | 25.1 | 25.5 | 25.9 | top |  |
| 11 | Drape of the Black Thorn (278215) | 65.4 |  |  |  | 65.4 | 63.1 | 65.5 | 62.9 | 62.6 | 63.9 | 64.4 | top |  |
| 12 | Regal Direhorn Drape (280045) | 62.9 |  |  |  | 62.9 | 61.3 | 63.0 | 61.1 | 61.1 | 63.5 | 63.8 | top, guide |  |
| 13 | Master's Cloak of Magic (10249, suffix 990410) | 60.9 |  |  |  | 60.9 | 58.8 | 60.8 | 60.7 | 60.8 | 63.2 | 63.1 | top |  |
| 14 | Adventurer's Cape of Magic (10258, suffix 990410) | 60.9 |  |  |  | 60.9 | 58.8 | 60.8 | 60.7 | 60.8 | 63.2 | 63.1 | top |  |
| 15 | Masterwork Cape of Magic (10267, suffix 990410) | 60.9 |  |  |  | 60.9 | 58.8 | 60.8 | 60.7 | 60.8 | 63.2 | 63.1 | top |  |
| 16 | Supreme Cape of Magic (15437, suffix 990410) | 60.9 |  |  |  | 60.9 | 58.8 | 60.8 | 60.7 | 60.8 | 63.2 | 63.1 | top |  |
| 17 | Frostwolf Advisor's Cloak (19085) | 59.3 |  |  |  | 59.3 | 57.8 | 59.4 | 57.4 | 57.4 | 59.7 | 60.1 | top |  |
| 18 | Cloak of Flames (3475) | 16.6 |  |  |  | 16.6 | 59.4 | 16.6 | 14.5 | 15.5 | 15.2 | 15.2 | top |  |
| 19 | Shifting Cloak (18511) | 58.9 |  |  |  | 58.9 | 53.0 | 59.4 | 42.4 | 39.4 | 29.1 | 26.2 | top, guide |  |
| 20 | Hide of the Wild (18510) | 58.0 |  |  |  | 58.0 | 56.0 | 58.0 | 56.3 | 56.1 | 58.4 | 58.6 | top |  |
| 21 | Phantom Commander Cloak (278259) | 57.5 |  |  |  | 57.5 | 53.1 | 57.9 | 48.5 | 46.4 | 41.8 | 39.5 | top |  |
| 22 | Shroud of Bygone Thrones (278514) | 56.8 |  |  |  | 56.8 | 53.9 | 57.1 | 50.1 | 48.8 | 47.9 | 46.9 | top |  |
| 23 | High Councillor's Cloak of Magic (10138, suffix 990225) | 54.3 |  |  |  | 54.3 | 52.4 | 54.2 | 54.1 | 54.2 | 56.3 | 56.3 | top |  |
| 24 | Mighty Cloak of Magic (10148, suffix 990225) | 54.3 |  |  |  | 54.3 | 52.4 | 54.2 | 54.1 | 54.2 | 56.3 | 56.3 | top |  |
| 25 | Mercurial Cloak of Magic (10159, suffix 990225) | 54.3 |  |  |  | 54.3 | 52.4 | 54.2 | 54.1 | 54.2 | 56.3 | 56.3 | top |  |
| 26 | Eternal Cloak of Magic (14331, suffix 990225) | 54.3 |  |  |  | 54.3 | 52.4 | 54.2 | 54.1 | 54.2 | 56.3 | 56.3 | top |  |
| 27 | Triumphant Cloak of Magic (15681, suffix 990225) | 54.3 |  |  |  | 54.3 | 52.4 | 54.2 | 54.1 | 54.2 | 56.3 | 56.3 | top |  |
| 28 | Elegant Cloak of Magic (10212, suffix 990225) | 54.2 |  |  |  | 54.2 | 52.3 | 54.2 | 54.1 | 54.1 | 56.2 | 56.2 | top |  |
| 31 | Fel Cape (279269) | 55.5 |  |  |  | 55.5 | 53.5 | 55.6 | 53.3 | 53.0 | 53.9 | 54.3 | top, guide |  |
| 59 | Cloak of the Tidemistress (276737) | 23.8 |  |  |  | 23.8 | 45.2 | 23.9 | 20.7 | 20.8 | 21.3 | 21.7 | guide |  |
| 81 | Redoubt Cloak (18495) | 32.0 |  |  |  | 32.0 | 30.1 | 32.3 | 20.7 | 19.3 | 11.6 | 10.8 | guide |  |
| 84 | Horseman's Unyielding Shroud (284100) | 30.7 |  |  |  | 30.7 | 30.3 | 30.9 | 28.5 | 28.4 | 29.5 | 30.0 | unvalued: set not in the sim |  |
| 93 | Bloodmoon Cloak (12967) | 25.9 |  |  |  | 25.9 | 25.2 | 26.2 | 19.2 | 18.6 | 15.7 | 15.7 | guide |  |

## chest (55 of 3256 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Convergence Plate (278500) | 206.0 |  |  |  | 206.0 | 198.7 | 206.5 | 189.7 | 189.3 | 193.8 | 192.3 | top |  |
| 2 | Soulforge Breastplate (226973) | 173.0 |  |  | 21.1 | 194.0 | 187.8 | 194.2 | 185.4 | 185.7 | 191.4 | 191.1 | top |  |
| 3 | Justice Breastplate (280928) | 178.1 |  |  | 13.0 | 191.1 | 188.3 | 191.6 | 183.4 | 183.1 | 189.0 | 190.3 | top, current: Justice Battlegear: 3 piece bonus not modelled | yes |
| 4 | Scarletfang Vest (278935) | 111.3 |  |  |  | 111.3 | 189.3 | 111.8 | 96.2 | 92.6 | 85.4 | 82.1 | top |  |
| 5 | Justice Chestguard (280941) | 172.5 |  |  | 14.3 | 186.8 | 178.4 | 187.6 | 148.3 | 150.7 | 123.8 | 119.9 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Ritualforged Breastplate (280210) | 184.8 |  |  |  | 184.8 | 177.4 | 185.3 | 170.8 | 169.4 | 170.8 | 169.0 | top |  |
| 7 | Soulforge Chestguards (226992) | 161.4 |  |  | 21.1 | 182.5 | 179.1 | 183.2 | 167.2 | 165.8 | 164.8 | 165.4 | top, guide |  |
| 8 | Robes of Dark Summons (280057) | 107.8 |  |  |  | 107.8 | 182.4 | 107.9 | 104.4 | 104.6 | 107.4 | 108.2 | top |  |
| 9 | Dawn Armor (252483) | 140.4 |  |  |  | 140.4 | 173.8 | 141.0 | 124.5 | 120.8 | 113.0 | 109.0 | top |  |
| 10 | Breastplate of Bloodthirst (12757) | 130.9 |  |  |  | 130.9 | 167.2 | 131.6 | 114.4 | 111.8 | 107.3 | 104.8 | top |  |
| 11 | Chain of the Dark Elder (278314) | 166.9 |  |  |  | 166.9 | 158.6 | 167.2 | 155.4 | 153.9 | 155.0 | 152.3 | top |  |
| 12 | Warplate of Burden (278452) | 161.7 |  |  |  | 161.7 | 153.3 | 162.1 | 147.5 | 146.3 | 145.4 | 142.3 | top |  |
| 13 | Breastplate of the Drowned Moon (278931) | 154.9 |  |  |  | 154.9 | 149.7 | 155.0 | 147.6 | 147.4 | 152.9 | 153.1 | top |  |
| 14 | Furbolg Rib Protector (280084) | 94.6 |  |  |  | 94.6 | 154.8 | 95.1 | 80.7 | 79.1 | 75.4 | 73.8 | top |  |
| 15 | Dynastic Breastplate (279486) | 154.2 |  |  |  | 154.2 | 149.2 | 154.5 | 144.1 | 144.6 | 148.8 | 148.8 | top |  |
| 16 | Tunic of the Restless (278449) | 111.4 |  |  |  | 111.4 | 148.5 | 112.1 | 94.1 | 91.3 | 85.5 | 83.1 | top |  |
| 17 | Savage Gladiator Chain (11726) | 146.2 |  |  |  | 146.2 | 139.3 | 146.6 | 135.6 | 134.2 | 133.9 | 132.4 | top, unvalued: set not in the sim |  |
| 18 | Wildfang Chainmail (278544) | 108.0 |  |  |  | 108.0 | 145.4 | 108.6 | 91.2 | 88.9 | 85.3 | 83.3 | top |  |
| 19 | Justice Tunic (280934) | 137.1 |  |  | 7.4 | 144.5 | 139.7 | 144.7 | 134.7 | 134.9 | 138.9 | 138.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Cuirass of the Broken Oath (278275) | 143.1 |  |  |  | 143.1 | 135.3 | 143.8 | 125.8 | 122.9 | 119.3 | 116.8 | top |  |
| 21 | Vest of the Lightless Sky (278509) | 143.3 |  |  |  | 143.3 | 136.5 | 143.7 | 131.7 | 129.8 | 128.9 | 127.3 | top |  |
| 22 | Hyperion Armor of Magic (10384, suffix 990589) | 142.6 |  |  |  | 142.6 | 138.0 | 142.6 | 137.0 | 137.9 | 143.2 | 142.7 | top |  |
| 23 | Exalted Harness of Magic (14975, suffix 990589) | 142.6 |  |  |  | 142.6 | 138.0 | 142.6 | 137.0 | 137.9 | 143.2 | 142.7 | top |  |
| 24 | Breastplate of the Chromatic Flight (12895) | 141.9 |  |  |  | 141.9 | 135.9 | 142.8 | 116.3 | 115.6 | 108.5 | 105.8 | top, guide |  |
| 25 | Scales of the Devourer (282027) | 142.2 |  |  |  | 142.2 | 136.7 | 142.6 | 130.8 | 129.9 | 131.1 | 129.8 | top |  |
| 26 | Onyxia Scale Breastplate (15141) | 139.9 |  |  |  | 139.9 | 133.2 | 140.4 | 125.4 | 125.2 | 124.6 | 122.6 | top |  |
| 27 | Commander's Armor of Magic (10378, suffix 990558) | 138.4 |  |  |  | 138.4 | 133.9 | 138.4 | 133.0 | 133.9 | 139.0 | 138.5 | top |  |
| 28 | Heroic Armor of Magic (14931, suffix 990568) | 134.7 |  |  |  | 134.7 | 130.3 | 134.7 | 129.4 | 130.2 | 135.2 | 134.7 | top |  |
| 29 | Glorious Breastplate of Magic (14966, suffix 990568) | 134.2 |  |  |  | 134.2 | 129.9 | 134.2 | 129.0 | 129.8 | 134.8 | 134.3 | top |  |
| 30 | Blightbark Hauberk (278251) | 134.4 |  |  |  | 134.4 | 130.9 | 134.7 | 127.0 | 127.3 | 132.3 | 132.9 | top |  |
| 31 | Vest of Elements (16666) | 111.9 |  |  | 22.1 | 134.1 | 130.1 | 134.1 | 128.6 | 128.4 | 132.8 | 132.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Blessed Plate Chest (250594) | 108.7 |  |  | 23.2 | 131.9 | 128.8 | 132.1 | 125.3 | 126.2 | 130.4 | 130.1 | set partner |  |
| 35 | Masterwork Breastplate of Magic (10266, suffix 990589) | 128.9 |  |  |  | 128.9 | 124.6 | 128.9 | 126.0 | 126.5 | 131.4 | 131.1 | top |  |
| 36 | Triumphant Chestpiece of Magic (15680, suffix 990589) | 128.9 |  |  |  | 128.9 | 124.6 | 128.9 | 126.0 | 126.5 | 131.4 | 131.1 | top |  |
| 42 | Shadowcraft Tunic (16721) | 89.9 |  |  | 6.5 | 96.4 | 125.5 | 97.0 | 82.2 | 79.7 | 74.6 | 72.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Enriched Thorium Breastplate (250595) | 122.8 |  |  |  | 122.8 | 118.2 | 123.4 | 101.9 | 100.9 | 93.9 | 92.6 | guide |  |
| 51 | Soulforge Embrace (226984) | 100.3 |  |  | 21.1 | 121.4 | 118.8 | 121.7 | 111.0 | 111.4 | 115.1 | 115.2 | set partner |  |
| 52 | Energized Chestplate (18312) | 121.4 |  |  |  | 121.4 | 118.1 | 121.6 | 112.4 | 112.9 | 117.6 | 117.6 | guide |  |
| 62 | Lightforge Breastplate (16726) | 94.3 |  |  | 22.2 | 116.4 | 113.5 | 116.7 | 106.9 | 107.2 | 110.3 | 110.2 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Breastplate of Valor (16730) | 102.1 |  |  | 7.7 | 109.8 | 106.5 | 110.3 | 95.9 | 95.7 | 96.4 | 95.5 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Beaststalker's Tunic (16674) | 95.8 |  |  | 6.5 | 102.3 | 97.1 | 102.9 | 87.9 | 85.9 | 83.2 | 81.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Stormshroud Armor (15056) | 91.3 |  |  | 7.6 | 98.9 | 91.8 | 98.9 | 90.4 | 88.8 | 82.8 | 81.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 127 | Ornate Adamantium Breastplate (15413) | 96.4 |  |  |  | 96.4 | 92.4 | 97.0 | 73.0 | 72.1 | 63.0 | 61.0 | guide |  |
| 128 | Enchanted Thorium Breastplate (12618) | 95.6 |  |  |  | 95.6 | 92.0 | 96.3 | 74.3 | 73.3 | 65.5 | 64.0 | guide |  |
| 139 | Deathbone Chestplate (14624) | 85.2 |  |  | 6.6 | 91.8 | 86.0 | 92.5 | 62.0 | 59.2 | 41.0 | 37.6 | guide |  |
| 145 | The Postmaster's Tunic (13388) | 79.8 |  |  | 11.5 | 91.2 | 88.4 | 91.3 | 88.2 | 87.8 | 91.1 | 91.3 | set partner |  |
| 148 | Defias Enforcer's Chest (287020) | 88.5 |  |  |  | 88.5 | 83.6 | 89.0 | 76.9 | 74.9 | 71.6 | 69.5 | unvalued: set not in the sim |  |
| 156 | Imperial Plate Chest (12422) | 72.1 |  |  | 15.3 | 87.4 | 86.0 | 87.7 | 79.4 | 80.2 | 82.9 | 82.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 170 | Magister's Robes (16688) | 57.3 |  |  | 20.5 | 77.8 | 75.3 | 77.8 | 75.1 | 74.5 | 77.1 | 77.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Bloodmail Hauberk (14611) | 61.1 |  |  | 14.7 | 75.8 | 71.8 | 76.2 | 61.4 | 60.4 | 55.6 | 54.2 | set partner |  |
| 195 | Devout Robe (16690) | 44.5 |  |  | 20.5 | 65.0 | 63.3 | 65.1 | 61.7 | 61.2 | 63.1 | 63.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Wildheart Vest (16706) | 38.6 |  |  | 26.1 | 64.7 | 63.3 | 64.8 | 60.5 | 60.2 | 61.8 | 62.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Dreadmist Robe (16700) | 30.6 |  |  | 20.5 | 51.1 | 49.8 | 51.2 | 46.9 | 46.1 | 47.5 | 48.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 256 | Dragonscale Breastplate (8367) | 30.9 |  |  |  | 30.9 | 30.9 | 31.1 | 24.3 | 26.2 | 26.7 | 26.6 | unvalued: unmodelled use |  |
| 295 | Twilight Cultist Robe (20407) | 3.9 |  |  |  | 3.9 | 3.8 | 3.9 | 3.2 | 3.3 | 3.4 | 3.3 | unvalued: set not in the sim |  |

## wrist (50 of 1964 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 122.2 |  |  |  | 122.2 | 156.7 | 122.5 | 109.7 | 109.3 | 106.9 | 106.4 | top, current | yes |
| 2 | Vambraces of Echoing Stone (279494) | 112.5 |  |  |  | 112.5 | 108.0 | 112.5 | 109.5 | 109.2 | 112.4 | 112.5 | top |  |
| 3 | Dreamsap Wristguards (278542) | 63.8 |  |  |  | 63.8 | 104.7 | 63.8 | 61.3 | 61.2 | 63.1 | 63.4 | top |  |
| 4 | Battleborn Armbraces (12936) | 62.5 |  |  |  | 62.5 | 102.8 | 62.5 | 59.9 | 60.1 | 60.6 | 60.4 | top |  |
| 5 | Soulforge Bracers (226970) | 68.9 |  |  | 21.1 | 90.0 | 87.9 | 90.1 | 85.6 | 85.8 | 88.5 | 88.5 | top, guide |  |
| 6 | Stormroot Bindings (278213) | 88.4 |  |  |  | 88.4 | 85.8 | 88.4 | 85.3 | 85.5 | 88.8 | 89.0 | top |  |
| 7 | Bearclaw Bracers (278322) | 85.8 |  |  |  | 85.8 | 82.8 | 85.9 | 81.3 | 81.4 | 83.6 | 83.6 | top |  |
| 8 | Dryad's Wrist Bindings (19595) | 83.7 |  |  |  | 83.7 | 80.8 | 83.7 | 82.1 | 82.0 | 85.3 | 85.5 | top |  |
| 9 | Spike Crested Bracers (280061) | 45.7 |  |  |  | 45.7 | 83.6 | 45.8 | 41.2 | 41.6 | 42.5 | 42.8 | top, guide |  |
| 10 | Slashclaw Bracers (13211) | 42.2 |  |  |  | 42.2 | 83.5 | 42.5 | 36.5 | 36.0 | 34.7 | 34.2 | top |  |
| 11 | Gargantuan Wristguards (280010) | 46.3 |  |  |  | 46.3 | 79.9 | 46.4 | 41.5 | 41.9 | 42.9 | 43.3 | top, guide |  |
| 12 | Soulforge Wristguards (226985) | 58.5 |  |  | 21.1 | 79.5 | 77.6 | 79.8 | 70.5 | 70.0 | 68.4 | 68.1 | top, guide |  |
| 13 | Blackmist Armguards (12966) | 35.7 |  |  |  | 35.7 | 78.3 | 35.9 | 32.7 | 32.8 | 33.4 | 34.0 | top, guide |  |
| 14 | Dryad's Wrist Bindings (19596) | 75.5 |  |  |  | 75.5 | 72.9 | 75.5 | 74.1 | 74.0 | 77.0 | 77.2 | top |  |
| 15 | Astral Bindings (278300) | 74.9 |  |  |  | 74.9 | 73.4 | 75.4 | 65.5 | 63.8 | 58.4 | 58.8 | top |  |
| 16 | Time-Forgotten Bindings (287041) | 32.7 |  |  |  | 32.7 | 75.4 | 32.8 | 28.8 | 28.9 | 29.4 | 29.9 | top |  |
| 17 | Black Court Bindings (279047) | 31.8 |  |  |  | 31.8 | 74.1 | 31.9 | 29.5 | 29.6 | 29.9 | 30.5 | top |  |
| 18 | Berserker Bracers (19578) | 72.7 |  |  |  | 72.7 | 70.0 | 73.0 | 64.9 | 64.6 | 65.0 | 64.1 | top |  |
| 19 | Hyperion Vambraces of Magic (10391, suffix 990410) | 71.6 |  |  |  | 71.6 | 69.2 | 71.6 | 69.4 | 69.7 | 72.4 | 72.2 | top |  |
| 20 | Blackmaw Bindings (287030) | 72.0 |  |  |  | 72.0 | 68.0 | 72.2 | 65.1 | 63.9 | 62.4 | 60.8 | top |  |
| 21 | Forest Stalker's Bracers (19587) | 70.9 |  |  |  | 70.9 | 66.7 | 71.3 | 61.5 | 59.7 | 56.7 | 54.8 | top |  |
| 22 | Blessed Plate Bracers (250590) | 47.0 |  |  | 23.2 | 70.2 | 69.0 | 70.3 | 67.1 | 67.4 | 69.3 | 69.2 | top, guide |  |
| 23 | Bindings of Elements (16671) | 35.8 |  |  | 22.1 | 57.9 | 69.7 | 58.0 | 55.1 | 55.1 | 56.3 | 56.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Lightforge Bracers (16722) | 47.2 |  |  | 22.2 | 69.4 | 67.6 | 69.6 | 63.3 | 63.0 | 63.3 | 62.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Vambraces of Bound Spirit (278445) | 68.8 |  |  |  | 68.8 | 64.1 | 69.2 | 48.6 | 47.9 | 42.3 | 40.7 | top |  |
| 26 | Vambraces of the Sadist (13400) | 68.6 |  |  |  | 68.6 | 65.9 | 68.7 | 65.5 | 65.5 | 67.0 | 66.9 | top |  |
| 27 | Kindred Bands (278499) | 68.0 |  |  |  | 68.0 | 63.7 | 68.4 | 56.5 | 54.4 | 51.3 | 49.4 | top |  |
| 28 | Justicar's Wristguards (250585) | 67.8 |  |  |  | 67.8 | 65.9 | 67.9 | 64.5 | 64.8 | 67.4 | 67.5 | top |  |
| 29 | Masterwork Bracers of Magic (10265, suffix 990410) | 66.3 |  |  |  | 66.3 | 64.0 | 66.2 | 65.1 | 65.3 | 67.8 | 67.7 | top |  |
| 30 | Triumphant Bracers of Magic (15679, suffix 990410) | 66.2 |  |  |  | 66.2 | 63.9 | 66.1 | 65.0 | 65.2 | 67.8 | 67.7 | top |  |
| 31 | Mercurial Bracers of Magic (10156, suffix 990410) | 66.1 |  |  |  | 66.1 | 63.8 | 66.0 | 64.9 | 65.1 | 67.7 | 67.6 | top |  |
| 32 | Snowdrift Bindings (278321) | 67.5 |  |  |  | 67.5 | 65.3 | 67.6 | 63.2 | 62.9 | 64.9 | 65.3 | top |  |
| 33 | Soulforge Bindings (226977) | 44.4 |  |  | 21.1 | 65.5 | 64.1 | 65.6 | 61.2 | 61.3 | 63.0 | 63.0 | set partner |  |
| 34 | Commander's Vambraces of Magic (10377, suffix 990225) | 64.8 |  |  |  | 64.8 | 62.7 | 64.8 | 62.7 | 63.0 | 65.4 | 65.2 | top |  |
| 35 | Exalted Armsplints of Magic (14983, suffix 990225) | 64.8 |  |  |  | 64.8 | 62.7 | 64.8 | 62.7 | 63.0 | 65.4 | 65.2 | top |  |
| 36 | Emerald Vambraces of Magic (10282, suffix 990225) | 64.3 |  |  |  | 64.3 | 62.2 | 64.3 | 62.2 | 62.5 | 64.9 | 64.8 | top |  |
| 37 | Heroic Bracers of Magic (14938, suffix 990225) | 64.3 |  |  |  | 64.3 | 62.2 | 64.3 | 62.2 | 62.5 | 64.9 | 64.8 | top |  |
| 49 | Warder's Wristguards (250583) | 62.3 |  |  |  | 62.3 | 59.0 | 62.6 | 48.6 | 47.3 | 39.5 | 38.2 | guide |  |
| 50 | Vigorsteel Vambraces (13951) | 51.1 |  |  |  | 51.1 | 62.4 | 51.4 | 42.9 | 42.5 | 41.9 | 41.6 | guide |  |
| 67 | Bracers of Valor (16735) | 48.5 |  |  | 7.7 | 56.2 | 54.5 | 56.5 | 48.0 | 47.6 | 45.9 | 45.5 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Beaststalker's Bindings (16681) | 49.5 |  |  | 6.5 | 55.9 | 53.0 | 56.3 | 47.5 | 46.1 | 43.3 | 41.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Black Steel Bindings (22205) | 53.5 |  |  |  | 53.5 | 51.5 | 53.8 | 46.8 | 46.4 | 46.3 | 45.7 | guide |  |
| 86 | Shadowcraft Bracers (16710) | 44.5 |  |  | 6.5 | 51.0 | 48.1 | 51.3 | 43.4 | 42.0 | 39.0 | 37.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Bracers (16703) | 30.1 |  |  | 20.5 | 50.6 | 49.7 | 50.7 | 48.6 | 48.3 | 49.6 | 49.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Bracers (16714) | 22.7 |  |  | 26.1 | 48.9 | 47.6 | 48.8 | 47.9 | 47.7 | 48.8 | 48.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Imperial Plate Bracers (12425) | 32.5 |  |  | 15.3 | 47.8 | 47.1 | 47.9 | 44.4 | 44.7 | 46.0 | 46.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 112 | Gordok Bracers of Power (18533) | 46.0 |  |  |  | 46.0 | 44.8 | 46.1 | 42.2 | 42.6 | 44.5 | 44.4 | guide |  |
| 118 | Devout Bracers (16697) | 23.4 |  |  | 20.5 | 43.9 | 43.1 | 43.9 | 42.3 | 42.1 | 43.1 | 43.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Iron-Wrought Cuffs (287023) | 37.0 |  |  |  | 37.0 | 34.5 | 37.4 | 23.5 | 22.2 | 13.5 | 12.0 | guide |  |
| 154 | Magister's Bindings (16683) | 11.4 |  |  | 20.5 | 32.0 | 31.1 | 32.0 | 30.5 | 30.0 | 30.6 | 30.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (50 of 2327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 88.5 | 128.5 |  |  | 217.0 | 257.6 | 217.1 | 213.7 | 214.0 | 216.6 | 216.9 | top, current | yes |
| 2 | Force Imbued Gauntlets (18383) | 52.7 | 124.4 |  |  | 177.1 | 174.8 | 177.6 | 161.8 | 161.0 | 154.0 | 152.7 | top, guide |  |
| 3 | Justice Gauntlets (280925) | 117.3 |  |  | 13.0 | 130.3 | 170.0 | 130.5 | 123.0 | 123.5 | 127.3 | 127.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Fiery Plate Gauntlets (12631) | 23.2 | 132.9 |  |  | 156.1 | 155.8 | 156.2 | 150.8 | 152.5 | 152.8 | 152.4 | top |  |
| 5 | Thunderwake Handguards (278510) | 110.6 |  |  |  | 110.6 | 150.5 | 110.8 | 104.9 | 105.0 | 108.6 | 109.1 | top |  |
| 6 | Justice Gauntlets (273909) | 107.6 |  |  |  | 107.6 | 143.3 | 107.7 | 100.9 | 101.4 | 105.0 | 105.1 | top |  |
| 7 | Justice Handguards (280938) | 120.7 |  |  | 14.3 | 135.1 | 130.5 | 135.4 | 121.5 | 120.8 | 119.1 | 118.3 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Huntmaster's Gauntlets (278277) | 133.5 |  |  |  | 133.5 | 128.3 | 133.9 | 122.9 | 122.3 | 124.6 | 123.5 | top |  |
| 9 | Soulforge Gauntlets (226975) | 110.5 |  |  | 21.1 | 131.6 | 127.3 | 131.6 | 126.9 | 126.9 | 130.1 | 129.9 | top, guide |  |
| 10 | Great-Horn Gauntlets (278537) | 86.3 |  |  |  | 86.3 | 127.7 | 86.6 | 78.3 | 79.0 | 81.6 | 82.0 | top |  |
| 11 | Suffocating Gauntlets (278418) | 126.1 |  |  |  | 126.1 | 119.5 | 126.9 | 91.0 | 93.5 | 65.0 | 61.1 | top |  |
| 12 | Voone's Vice Grips (13963) | 63.9 |  |  |  | 63.9 | 126.3 | 64.3 | 55.4 | 54.8 | 53.3 | 53.0 | top |  |
| 13 | Soulforge Handguards (226990) | 99.4 |  |  | 21.1 | 120.5 | 114.1 | 120.9 | 98.7 | 97.7 | 92.0 | 90.0 | top, guide |  |
| 14 | Gloves of Stolen Divinity (280209) | 116.8 |  |  |  | 116.8 | 110.1 | 117.2 | 106.6 | 104.3 | 101.3 | 99.2 | top |  |
| 15 | Gloves of Bitter Service (278464) | 76.0 |  |  |  | 76.0 | 115.1 | 76.4 | 61.2 | 59.6 | 50.7 | 49.4 | top |  |
| 16 | Heartflame Gauntlets (280028) | 114.2 |  |  |  | 114.2 | 109.3 | 114.1 | 110.8 | 110.8 | 114.1 | 113.6 | top |  |
| 17 | Longwatch Handguards (278205) | 112.3 |  |  |  | 112.3 | 104.3 | 112.7 | 99.7 | 96.7 | 91.7 | 88.4 | top |  |
| 18 | Justice Handguards (273917) | 111.3 |  |  |  | 111.3 | 107.0 | 111.6 | 98.2 | 97.5 | 95.4 | 94.7 | top |  |
| 19 | Venomclasp Gauntlets (278938) | 111.2 |  |  |  | 111.2 | 107.6 | 111.4 | 104.9 | 105.1 | 108.0 | 108.2 | top |  |
| 20 | Compound Gloves (287018) | 65.2 |  |  |  | 65.2 | 106.8 | 65.3 | 62.2 | 62.2 | 64.0 | 64.7 | top |  |
| 21 | Gauntlets of Elements (16672) | 46.7 |  |  | 22.1 | 68.8 | 106.0 | 68.9 | 65.5 | 65.6 | 66.8 | 66.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Justicar's Gloves (250555) | 104.7 |  |  |  | 104.7 | 101.7 | 104.8 | 99.8 | 100.3 | 104.3 | 104.3 | top |  |
| 23 | Starbreaker Gauntlets (278496) | 103.9 |  |  |  | 103.9 | 100.4 | 104.0 | 98.9 | 99.0 | 102.0 | 102.2 | top |  |
| 24 | Sandworm Skin Gloves (20716) | 100.1 |  |  |  | 100.1 | 96.9 | 100.1 | 98.6 | 98.6 | 102.5 | 102.8 | top |  |
| 25 | Raider Gauntlets (272095) | 102.0 |  |  |  | 102.0 | 98.1 | 102.4 | 91.1 | 90.6 | 91.3 | 90.1 | top |  |
| 26 | Stormshroud Gloves (21278) | 53.4 |  |  | 7.6 | 61.0 | 101.5 | 60.9 | 60.2 | 60.1 | 60.3 | 60.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 28 | Grips of Fading Life (278239) | 94.5 |  |  |  | 94.5 | 89.3 | 94.3 | 94.2 | 94.6 | 96.9 | 95.4 | top |  |
| 30 | Gordok's Gauntlets (18367) | 95.5 |  |  |  | 95.5 | 91.6 | 95.5 | 92.5 | 92.2 | 94.8 | 94.8 | top |  |
| 32 | Hyperion Gauntlets of Magic (10386, suffix 990454) | 94.0 |  |  |  | 94.0 | 91.0 | 94.0 | 90.7 | 91.2 | 94.8 | 94.5 | top |  |
| 34 | Masterwork Gauntlets of Magic (10268, suffix 990447) | 92.5 |  |  |  | 92.5 | 89.4 | 92.5 | 90.8 | 91.1 | 94.6 | 94.5 | top |  |
| 39 | Stronghold Gauntlets (12639) | 93.6 |  |  |  | 93.6 | 87.5 | 93.9 | 75.5 | 75.3 | 73.6 | 72.4 | guide |  |
| 40 | Warder's Gloves (250553) | 93.3 |  |  |  | 93.3 | 88.6 | 93.7 | 73.9 | 72.2 | 61.8 | 59.9 | guide |  |
| 41 | Heavy Thorium Gauntlets (279264) | 92.2 |  |  |  | 92.2 | 87.2 | 92.7 | 70.9 | 69.2 | 57.7 | 55.3 | guide |  |
| 42 | Dreadmist Wraps (16705) | 28.8 |  |  | 20.5 | 49.3 | 91.8 | 49.5 | 46.2 | 46.0 | 46.5 | 47.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Bloodmail Gauntlets (14615) | 75.3 |  |  | 14.7 | 90.1 | 86.9 | 90.1 | 86.9 | 86.7 | 88.6 | 88.5 | set partner |  |
| 55 | Blessed Plate Gauntlet (250588) | 63.1 |  |  | 23.2 | 86.3 | 84.9 | 86.5 | 81.4 | 81.7 | 84.1 | 84.2 | set partner |  |
| 78 | Justice Gloves (280931) | 72.8 |  |  | 7.4 | 80.2 | 78.1 | 80.4 | 73.0 | 73.1 | 75.9 | 75.9 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 81 | Soulforge Fists (226982) | 58.3 |  |  | 21.1 | 79.4 | 77.6 | 79.5 | 73.8 | 73.9 | 76.2 | 76.1 | set partner |  |
| 91 | Gauntlets of Valor (16737) | 69.1 |  |  | 7.7 | 76.8 | 73.8 | 77.1 | 65.5 | 64.9 | 61.7 | 60.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Lightforge Gauntlets (16724) | 49.7 |  |  | 22.2 | 71.9 | 70.5 | 72.0 | 66.6 | 67.0 | 69.0 | 68.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Sentinel's Gloves (250552) | 70.0 |  |  |  | 70.0 | 66.2 | 70.6 | 50.6 | 48.9 | 37.7 | 35.8 | guide |  |
| 121 | Stonegrip Gauntlets (13072) | 67.5 |  |  |  | 67.5 | 63.9 | 68.0 | 49.3 | 47.9 | 37.8 | 36.0 | guide |  |
| 123 | Shadowcraft Gloves (16712) | 60.0 |  |  | 6.5 | 66.4 | 63.2 | 66.8 | 58.4 | 57.1 | 55.2 | 53.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Deathbone Gauntlets (14622) | 56.7 |  |  | 6.6 | 63.3 | 59.8 | 63.8 | 44.8 | 43.0 | 32.6 | 30.7 | guide |  |
| 138 | Imperial Plate Gauntlets (250589) | 46.7 |  |  | 15.3 | 62.0 | 61.1 | 62.2 | 56.9 | 57.4 | 59.1 | 59.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 140 | Beaststalker's Gloves (16676) | 54.4 |  |  | 6.5 | 60.9 | 57.7 | 61.3 | 51.5 | 50.1 | 47.9 | 46.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Magister's Gloves (16684) | 36.0 |  |  | 20.5 | 56.5 | 55.1 | 56.5 | 54.5 | 54.2 | 55.7 | 55.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Savage Gladiator Grips (11730) | 54.3 |  |  |  | 54.3 | 51.8 | 54.6 | 46.4 | 45.4 | 44.8 | 44.1 | unvalued: set not in the sim |  |
| 172 | Devout Gloves (16692) | 28.9 |  |  | 20.5 | 49.4 | 48.3 | 49.5 | 47.4 | 47.2 | 48.4 | 48.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Wildheart Gloves (16717) | 20.0 |  |  | 26.1 | 46.1 | 45.0 | 46.1 | 44.7 | 44.6 | 45.5 | 45.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 2161 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 135.0 |  |  |  | 135.0 | 173.4 | 135.4 | 120.3 | 119.7 | 116.4 | 115.9 | top, current |  |
| 2 | Primeval Beast Girdle (278393) | 157.7 |  |  |  | 157.7 | 151.7 | 158.1 | 142.7 | 141.6 | 138.9 | 137.8 | top | yes |
| 3 | Girdle of the Drowned (278424) | 117.3 |  |  |  | 117.3 | 156.9 | 117.5 | 110.8 | 111.2 | 115.1 | 115.3 | top |  |
| 4 | Waistband of Ala'ro (278320) | 109.3 |  |  |  | 109.3 | 149.2 | 109.4 | 103.9 | 103.9 | 107.4 | 108.0 | top |  |
| 5 | Soulforge Belt (226971) | 84.0 |  |  | 21.1 | 105.1 | 145.7 | 105.2 | 99.2 | 99.6 | 102.2 | 102.3 | top, guide |  |
| 6 | Shattering Star Girdle (278303) | 110.7 |  |  |  | 110.7 | 129.0 | 111.0 | 103.7 | 103.9 | 106.6 | 107.0 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 126.7 |  |  |  | 126.7 | 121.6 | 127.1 | 116.8 | 115.8 | 117.3 | 116.2 | top |  |
| 8 | Belt of the Archmage (18405) | 117.3 |  |  |  | 117.3 | 112.4 | 117.2 | 115.9 | 115.3 | 118.9 | 119.0 | top |  |
| 9 | Vindicator's Belt (272404) | 117.4 |  |  |  | 117.4 | 113.9 | 117.5 | 112.3 | 112.9 | 117.6 | 117.5 | top, guide |  |
| 10 | Webwoven Sash (278659) | 73.4 |  |  |  | 73.4 | 114.6 | 73.6 | 70.0 | 70.0 | 72.1 | 72.8 | top |  |
| 11 | Lightforge Belt (16723) | 71.6 |  |  | 22.2 | 93.8 | 113.1 | 93.9 | 88.7 | 88.9 | 91.5 | 91.4 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Brigam Girdle (13142) | 68.6 |  |  |  | 68.6 | 110.4 | 68.8 | 61.9 | 62.5 | 64.4 | 64.8 | top, guide |  |
| 13 | Redeemer's Waistcord (272405) | 107.0 |  |  |  | 107.0 | 103.8 | 107.2 | 100.5 | 100.5 | 103.3 | 103.7 | top |  |
| 14 | Marksman's Girdle (22232) | 68.5 |  |  |  | 68.5 | 107.1 | 68.9 | 57.9 | 56.2 | 51.6 | 49.4 | top |  |
| 15 | Soulforge Waistguard (226986) | 85.2 |  |  | 21.1 | 106.3 | 103.3 | 106.5 | 96.0 | 95.6 | 95.1 | 94.7 | top, guide |  |
| 16 | Wildkeeper's Cord (278204) | 42.6 |  |  |  | 42.6 | 106.3 | 42.7 | 37.6 | 37.8 | 38.3 | 39.0 | top |  |
| 17 | Ban'thok Sash (11662) | 64.5 |  |  |  | 64.5 | 105.7 | 64.6 | 62.2 | 62.1 | 63.9 | 64.4 | top |  |
| 18 | Grovemender's Cinch (278392) | 103.9 |  |  |  | 103.9 | 99.5 | 103.9 | 100.6 | 100.2 | 103.2 | 103.1 | top |  |
| 19 | Defiler's Cloth Girdle (20163) | 97.6 |  |  | 3.8 | 101.4 | 97.4 | 101.4 | 99.7 | 99.5 | 102.2 | 102.1 | top |  |
| 20 | Cord of Ancient Burden (278497) | 101.2 |  |  |  | 101.2 | 94.6 | 102.0 | 75.5 | 71.7 | 55.8 | 52.7 | top |  |
| 21 | Warder's Waistguard (250573) | 100.4 |  |  |  | 100.4 | 95.5 | 100.8 | 83.0 | 81.4 | 72.5 | 70.9 | top, guide |  |
| 22 | Defiler's Plate Girdle (20204) | 89.7 |  |  | 11.0 | 100.7 | 97.4 | 100.8 | 96.3 | 96.6 | 99.0 | 98.8 | top |  |
| 23 | Moonsplitter Cord (278308) | 100.5 |  |  |  | 100.5 | 92.6 | 100.7 | 91.3 | 88.0 | 83.5 | 80.7 | top |  |
| 24 | Winterhide Cinch (278616) | 99.6 |  |  |  | 99.6 | 96.5 | 100.1 | 92.7 | 90.7 | 90.2 | 89.9 | top |  |
| 25 | Rainbow Girdle (13384) | 99.2 |  |  |  | 99.2 | 95.4 | 99.4 | 91.4 | 91.0 | 92.4 | 91.5 | top |  |
| 26 | Justicar's Waistguard (250575) | 96.4 |  |  |  | 96.4 | 93.8 | 96.6 | 91.6 | 92.0 | 95.7 | 95.8 | top, guide |  |
| 27 | Barrage Girdle (18721) | 95.0 |  |  |  | 95.0 | 91.9 | 95.0 | 91.9 | 92.0 | 95.7 | 95.8 | top |  |
| 28 | Blessed Plate Belt (250592) | 71.9 |  |  | 23.2 | 95.2 | 93.1 | 95.3 | 91.5 | 92.0 | 94.9 | 94.7 | top |  |
| 30 | Starcaller Cord (279489) | 93.5 |  |  |  | 93.5 | 90.1 | 93.6 | 88.7 | 88.2 | 92.0 | 92.3 | top |  |
| 31 | Hyperion Girdle of Magic (10387, suffix 990454) | 91.9 |  |  |  | 91.9 | 88.9 | 91.9 | 89.0 | 89.5 | 92.9 | 92.7 | top |  |
| 32 | Soulforge Cord (226978) | 71.6 |  |  | 21.1 | 92.7 | 90.1 | 92.8 | 87.2 | 87.2 | 89.4 | 89.4 | set partner |  |
| 33 | Exalted Girdle of Magic (14977, suffix 990454) | 91.6 |  |  |  | 91.6 | 88.6 | 91.5 | 88.7 | 89.2 | 92.6 | 92.4 | top |  |
| 45 | Belt of Valor (16736) | 77.6 |  |  | 7.7 | 85.3 | 81.2 | 85.8 | 70.1 | 68.7 | 62.0 | 60.1 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Bloodmail Belt (14614) | 66.9 |  |  | 14.7 | 81.7 | 78.3 | 82.0 | 73.2 | 72.1 | 71.2 | 69.9 | set partner |  |
| 86 | Officer's Waistguard (250571) | 72.2 |  |  |  | 72.2 | 69.4 | 72.6 | 63.3 | 62.7 | 62.5 | 61.5 | guide |  |
| 95 | Sentinel's Waistguard (250572) | 69.7 |  |  |  | 69.7 | 66.0 | 70.2 | 52.2 | 50.7 | 40.8 | 39.0 | guide |  |
| 111 | Shadowcraft Belt (16713) | 59.4 |  |  | 6.5 | 65.8 | 62.6 | 66.2 | 57.9 | 56.6 | 54.7 | 53.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Belt (16702) | 45.0 |  |  | 20.5 | 65.5 | 63.8 | 65.5 | 63.4 | 62.9 | 64.8 | 65.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Deathbone Girdle (14620) | 53.6 |  |  | 6.6 | 60.3 | 57.1 | 60.7 | 43.2 | 41.6 | 32.3 | 30.7 | guide |  |
| 129 | Imperial Plate Belt (12424) | 42.9 |  |  | 15.3 | 58.2 | 57.3 | 58.3 | 53.8 | 54.2 | 55.8 | 55.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 130 | Beaststalker's Belt (16680) | 51.3 |  |  | 6.5 | 57.7 | 54.8 | 58.0 | 50.8 | 49.9 | 48.9 | 47.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Wildheart Belt (16716) | 29.7 |  |  | 26.1 | 55.8 | 54.7 | 55.9 | 53.2 | 52.8 | 54.2 | 54.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Magister's Belt (16685) | 35.3 |  |  | 20.5 | 55.8 | 54.1 | 55.8 | 54.2 | 53.6 | 55.3 | 55.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Cord of Elements (16673) | 32.9 |  |  | 22.1 | 55.0 | 53.4 | 55.1 | 52.0 | 51.7 | 53.2 | 53.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Goregasher Support (275623) | 54.8 |  |  |  | 54.8 | 53.8 | 55.0 | 49.0 | 49.4 | 51.5 | 51.7 | guide |  |
| 160 | Clutchlord's Support (275626) | 49.0 |  |  |  | 49.0 | 48.4 | 49.2 | 42.5 | 42.9 | 44.6 | 45.0 | guide |  |
| 171 | Devout Belt (16696) | 22.6 |  |  | 20.5 | 43.1 | 41.8 | 43.1 | 41.6 | 41.2 | 42.3 | 42.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (56 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 132.2 |  |  |  | 132.2 | 213.4 | 132.3 | 126.4 | 127.2 | 130.0 | 129.5 | top |  |
| 2 | Pristine Scorpid Leggings (252606) | 203.9 |  |  |  | 203.9 | 196.0 | 203.7 | 201.7 | 202.1 | 209.0 | 208.5 | top |  |
| 3 | Undertow Legplates (278932) | 206.8 |  |  |  | 206.8 | 198.5 | 206.7 | 201.7 | 202.0 | 208.7 | 207.7 | top, current | yes |
| 4 | Justice Legguards (280940) | 130.2 |  |  | 14.3 | 144.5 | 195.5 | 145.0 | 125.0 | 124.0 | 119.2 | 118.3 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Outrider's Chain Leggings (22673) | 160.4 |  |  |  | 160.4 | 194.2 | 161.1 | 141.3 | 137.9 | 131.3 | 127.9 | top |  |
| 6 | Outrider's Plate Legguards (22651) | 148.3 |  |  |  | 148.3 | 187.1 | 148.6 | 138.4 | 139.0 | 142.9 | 143.2 | top |  |
| 7 | Overgrowth Leggings (279516) | 146.0 |  |  |  | 146.0 | 184.8 | 146.2 | 138.4 | 138.4 | 143.4 | 144.0 | top |  |
| 8 | Ironfeather Leggings (252486) | 171.8 |  |  |  | 171.8 | 164.5 | 171.6 | 171.0 | 170.6 | 176.4 | 176.0 | top |  |
| 9 | Leggings of Ancient Council (278443) | 175.3 |  |  |  | 175.3 | 168.8 | 175.4 | 169.2 | 168.8 | 173.9 | 174.2 | top |  |
| 10 | Miststalker Leggings (278414) | 166.9 |  |  |  | 166.9 | 159.5 | 166.7 | 165.8 | 165.3 | 170.9 | 170.5 | top |  |
| 11 | Justice Legguards (273916) | 121.1 |  |  |  | 121.1 | 168.0 | 121.6 | 102.4 | 101.4 | 96.4 | 95.4 | top |  |
| 12 | Wildweave Pants (278389) | 126.6 |  |  |  | 126.6 | 165.9 | 126.8 | 120.9 | 121.7 | 125.7 | 126.2 | top |  |
| 13 | Justice Leggings (280927) | 149.2 |  |  | 13.0 | 162.2 | 156.9 | 162.4 | 153.4 | 153.6 | 158.4 | 158.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 14 | Mortal King Legguards (278486) | 161.0 |  |  |  | 161.0 | 154.5 | 161.6 | 146.5 | 145.7 | 146.5 | 145.0 | top |  |
| 15 | Soulforge Legguards (226988) | 134.6 |  |  | 21.1 | 155.7 | 150.1 | 156.2 | 134.8 | 133.1 | 130.7 | 129.4 | top, guide |  |
| 16 | Legguards of the Last Stand (278267) | 154.6 |  |  |  | 154.6 | 147.2 | 155.3 | 121.8 | 121.8 | 102.8 | 99.9 | top |  |
| 17 | Greatbear Legguards (278958) | 147.1 |  |  |  | 147.1 | 141.2 | 148.1 | 125.4 | 121.6 | 109.8 | 108.0 | top |  |
| 18 | Nightsaber Leggings (279488) | 109.6 |  |  |  | 109.6 | 147.4 | 110.3 | 92.8 | 90.2 | 85.3 | 83.4 | top |  |
| 19 | Justice Leggings (273908) | 140.8 |  |  |  | 140.8 | 135.7 | 140.9 | 132.6 | 132.8 | 137.2 | 137.0 | top |  |
| 20 | Talusguard Legplates (278920) | 138.8 |  |  |  | 138.8 | 132.6 | 139.6 | 107.5 | 108.4 | 90.1 | 87.1 | top |  |
| 21 | Outrider's Leather Pants (22740) | 138.8 |  |  |  | 138.8 | 131.4 | 139.5 | 122.3 | 119.4 | 114.8 | 112.5 | top |  |
| 22 | Justice Legplates (280933) | 128.7 |  |  | 7.4 | 136.1 | 131.5 | 136.2 | 127.1 | 127.2 | 130.9 | 130.9 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Hyperion Legplates of Magic (10389, suffix 990558) | 135.0 |  |  |  | 135.0 | 130.6 | 135.0 | 130.2 | 131.0 | 136.0 | 135.6 | top |  |
| 24 | Azerothium Legplates (279265) | 135.2 |  |  |  | 135.2 | 130.1 | 135.9 | 118.0 | 117.0 | 116.7 | 115.0 | top, guide |  |
| 25 | Exalted Legplates of Magic (14980, suffix 990558) | 134.6 |  |  |  | 134.6 | 130.2 | 134.6 | 129.9 | 130.7 | 135.7 | 135.3 | top |  |
| 26 | Plaguehound Leggings (18736) | 95.7 |  |  |  | 95.7 | 132.7 | 96.3 | 80.8 | 78.0 | 71.7 | 68.9 | top |  |
| 27 | Soulforge Legplates (226972) | 111.1 |  |  | 21.1 | 132.1 | 128.8 | 132.4 | 123.6 | 124.0 | 128.4 | 128.3 | top |  |
| 28 | Commander's Leggings of Magic (10382, suffix 990568) | 130.9 |  |  |  | 130.9 | 126.7 | 130.9 | 126.3 | 127.1 | 132.0 | 131.6 | top |  |
| 29 | Legplates of Vigilance (22328) | 93.8 |  |  |  | 93.8 | 131.9 | 94.6 | 66.1 | 63.8 | 47.6 | 45.2 | guide |  |
| 30 | Heroic Legplates of Magic (14936, suffix 990568) | 130.5 |  |  |  | 130.5 | 126.3 | 130.5 | 126.0 | 126.7 | 131.6 | 131.2 | top |  |
| 31 | Dreadspun Legwraps (278934) | 130.4 |  |  |  | 130.4 | 125.8 | 130.5 | 127.4 | 127.0 | 130.9 | 131.5 | top |  |
| 44 | Blessed Plate Leggings (250591) | 98.1 |  |  | 23.2 | 121.3 | 119.1 | 121.6 | 113.8 | 114.3 | 117.9 | 118.2 | set partner |  |
| 45 | Magically Fortified Legguards (284261) | 120.8 |  |  |  | 120.8 | 116.9 | 121.2 | 104.1 | 103.5 | 100.3 | 99.7 | guide |  |
| 46 | Enriched Thorium Leggings (250596) | 120.2 |  |  |  | 120.2 | 115.7 | 120.8 | 99.8 | 98.7 | 91.7 | 90.4 | guide |  |
| 54 | Legplates of Valor (16732) | 108.8 |  |  | 7.7 | 116.6 | 112.5 | 117.0 | 104.4 | 103.7 | 109.2 | 108.2 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Lightforge Legplates (16728) | 92.8 |  |  | 22.2 | 114.9 | 111.3 | 115.3 | 103.6 | 103.4 | 104.3 | 103.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Leggings (16687) | 51.7 |  |  | 20.5 | 72.3 | 109.3 | 72.4 | 68.9 | 68.7 | 70.2 | 70.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Defias Enforcer's Legguards (276746) | 69.4 |  |  |  | 69.4 | 108.5 | 69.9 | 57.3 | 57.4 | 52.6 | 50.3 | unvalued: set not in the sim |  |
| 84 | Legplates of the Eternal Guardian (11927) | 105.6 |  |  |  | 105.6 | 97.1 | 106.5 | 62.0 | 63.5 | 23.9 | 17.6 | guide |  |
| 93 | Soulforge Leggings (226980) | 81.3 |  |  | 21.1 | 102.4 | 100.0 | 102.6 | 94.0 | 94.3 | 97.3 | 97.3 | set partner |  |
| 107 | Bloodmail Legguards (14612) | 83.0 |  |  | 14.7 | 97.7 | 93.9 | 98.1 | 87.3 | 86.2 | 85.9 | 84.7 | set partner |  |
| 108 | Beaststalker's Pants (16678) | 90.7 |  |  | 6.5 | 97.2 | 91.2 | 97.7 | 82.9 | 80.4 | 76.0 | 73.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Stormshroud Pants (15057) | 90.0 |  |  | 7.6 | 97.6 | 90.5 | 97.6 | 89.4 | 87.7 | 81.7 | 79.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 114 | Enchanted Thorium Leggings (12619) | 95.6 |  |  |  | 95.6 | 91.8 | 96.2 | 77.1 | 76.3 | 69.9 | 68.4 | guide |  |
| 117 | Kilt of Elements (16668) | 73.0 |  |  | 22.1 | 95.1 | 92.1 | 95.2 | 90.8 | 90.6 | 93.6 | 93.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Wildheart Kilt (16719) | 67.5 |  |  | 26.1 | 93.6 | 91.4 | 93.7 | 89.7 | 89.6 | 92.5 | 92.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Savage Gladiator Leggings (11728) | 92.1 |  |  |  | 92.1 | 87.9 | 92.6 | 79.5 | 78.0 | 76.0 | 74.4 | unvalued: set not in the sim |  |
| 128 | Warmaster Legguards (12935) | 90.8 |  |  |  | 90.8 | 82.7 | 91.4 | 61.6 | 59.6 | 46.9 | 43.5 | guide |  |
| 139 | Imperial Plate Leggings (12429) | 69.9 |  |  | 15.3 | 85.2 | 83.9 | 85.5 | 77.7 | 78.3 | 81.0 | 81.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 140 | Shadowcraft Pants (16709) | 78.3 |  |  | 6.5 | 84.8 | 79.9 | 85.4 | 71.4 | 68.9 | 64.2 | 61.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Deathbone Legguards (14623) | 77.5 |  |  | 6.6 | 84.1 | 79.5 | 84.8 | 59.4 | 57.2 | 43.7 | 41.4 | guide |  |
| 149 | Dreadmist Leggings (16699) | 60.8 |  |  | 20.5 | 81.4 | 79.4 | 81.5 | 78.0 | 77.7 | 80.2 | 80.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Wraithplate Leggings (18690) | 77.3 |  |  |  | 77.3 | 72.3 | 77.7 | 52.9 | 53.4 | 51.3 | 49.6 | guide |  |
| 164 | The Postmaster's Trousers (13389) | 61.9 |  |  | 11.5 | 73.3 | 71.0 | 73.4 | 70.4 | 70.0 | 72.6 | 72.8 | set partner |  |
| 171 | Krol'dok Warplate Legplates (287013) | 69.1 |  |  |  | 69.1 | 66.1 | 69.6 | 52.2 | 51.2 | 43.6 | 42.4 | guide: set not in the sim |  |
| 185 | Devout Skirt (16694) | 44.8 |  |  | 20.5 | 65.4 | 63.7 | 65.4 | 62.4 | 62.0 | 63.9 | 64.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (50 of 2202 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greaves (280926) | 140.4 |  |  | 13.0 | 153.3 | 148.1 | 153.4 | 147.5 | 147.7 | 152.1 | 151.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Depleted Thorium Sabatons (279263) | 136.0 |  |  |  | 136.0 | 132.5 | 136.3 | 128.3 | 129.0 | 134.1 | 134.4 | top, guide |  |
| 3 | Justice Sabatons (280939) | 121.2 |  |  | 14.3 | 135.6 | 132.5 | 136.1 | 122.5 | 121.3 | 119.0 | 119.1 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 4 | Boots of Emerald Lightning (278444) | 90.7 |  |  |  | 90.7 | 128.8 | 91.3 | 76.8 | 74.7 | 71.1 | 69.2 | top |  |
| 5 | Summitrider Footpads (278274) | 52.2 |  |  |  | 52.2 | 128.7 | 52.4 | 46.4 | 46.3 | 47.0 | 47.9 | top |  |
| 6 | Justice Greaves (273911) | 127.9 |  |  |  | 127.9 | 123.1 | 128.0 | 122.5 | 122.7 | 126.6 | 126.3 | top |  |
| 7 | Ashleaf Treads (278409) | 80.7 |  |  |  | 80.7 | 125.1 | 81.2 | 66.6 | 65.4 | 59.0 | 58.5 | top |  |
| 8 | Pulsewalker Boots (278919) | 121.4 |  |  |  | 121.4 | 114.6 | 121.9 | 107.6 | 105.2 | 101.2 | 98.9 | top |  |
| 9 | Bloodmail Boots (14616) | 66.4 |  |  | 14.7 | 81.2 | 121.4 | 81.4 | 73.6 | 72.9 | 72.5 | 71.8 | top |  |
| 10 | Soulforge Warboots (226974) | 98.1 |  |  | 21.1 | 119.2 | 116.3 | 119.3 | 112.4 | 113.0 | 116.8 | 116.7 | top, guide |  |
| 11 | Broodweaver's Sabatons (279496) | 119.1 |  |  |  | 119.1 | 115.6 | 119.3 | 111.2 | 111.6 | 116.1 | 116.1 | top |  |
| 12 | Justice Sabatons (273919) | 113.8 |  |  |  | 113.8 | 110.7 | 114.3 | 101.3 | 100.2 | 97.7 | 97.6 | top |  |
| 13 | Stillwater Striders (278930) | 113.8 |  |  |  | 113.8 | 107.1 | 114.2 | 101.4 | 98.8 | 94.6 | 92.4 | top |  |
| 14 | Phasewalkers (278301) | 112.4 |  |  |  | 112.4 | 107.4 | 112.3 | 110.0 | 109.5 | 114.1 | 113.8 | top |  |
| 15 | Greaves of Withering Despair (22240) | 70.2 |  |  |  | 70.2 | 111.2 | 70.3 | 66.1 | 66.2 | 68.2 | 68.5 | top |  |
| 16 | Justice Treads (280932) | 102.8 |  |  | 7.4 | 110.2 | 106.5 | 110.3 | 103.1 | 103.5 | 106.1 | 106.1 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Windreaver Greaves (13967) | 69.4 |  |  |  | 69.4 | 108.0 | 69.8 | 58.8 | 57.1 | 52.9 | 50.7 | top |  |
| 18 | Earthshaker Sabatons (278961) | 105.8 |  |  |  | 105.8 | 105.1 | 106.3 | 98.5 | 99.5 | 102.5 | 103.5 | top |  |
| 19 | Soulforge Sabatons (226991) | 84.8 |  |  | 21.1 | 105.8 | 103.4 | 106.2 | 93.6 | 93.2 | 92.5 | 92.4 | top, guide |  |
| 20 | Foreststalker Treads (278480) | 104.4 |  |  |  | 104.4 | 98.9 | 104.8 | 93.8 | 91.7 | 89.0 | 87.6 | top |  |
| 21 | Exalted Sabatons of Magic (14978, suffix 990447) | 102.7 |  |  |  | 102.7 | 99.4 | 102.7 | 99.0 | 99.6 | 103.4 | 103.1 | top |  |
| 22 | Snowrunners (278656) | 101.7 |  |  |  | 101.7 | 98.7 | 101.8 | 96.5 | 96.5 | 100.5 | 100.7 | top |  |
| 23 | Boots of Elements (16670) | 78.4 |  |  | 22.1 | 100.5 | 96.8 | 100.7 | 94.7 | 94.1 | 94.3 | 93.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Warder's Sabatons (250563) | 96.7 |  |  |  | 96.7 | 92.2 | 97.1 | 80.2 | 78.8 | 71.1 | 69.5 | top, guide |  |
| 25 | Hyperion Greaves of Magic (10385, suffix 990454) | 95.8 |  |  |  | 95.8 | 92.7 | 95.8 | 92.2 | 92.8 | 96.3 | 96.0 | top |  |
| 26 | Commander's Boots of Magic (10376, suffix 990454) | 95.2 |  |  |  | 95.2 | 92.1 | 95.2 | 91.7 | 92.3 | 95.8 | 95.5 | top |  |
| 27 | Masterwork Boots of Magic (10270, suffix 990447) | 93.6 |  |  |  | 93.6 | 90.4 | 93.5 | 91.6 | 92.0 | 95.5 | 95.4 | top |  |
| 28 | Triumphant Sabatons of Magic (15678, suffix 990447) | 93.6 |  |  |  | 93.6 | 90.4 | 93.5 | 91.6 | 92.0 | 95.5 | 95.4 | top |  |
| 29 | Rootbreaker Boots (278214) | 95.0 |  |  |  | 95.0 | 91.2 | 95.5 | 83.0 | 82.4 | 82.0 | 80.6 | top |  |
| 31 | Defiler's Plate Greaves (20208) | 82.2 |  |  | 11.0 | 93.2 | 89.8 | 93.6 | 82.4 | 81.8 | 81.2 | 79.9 | set partner |  |
| 44 | Blessed Plate Boots (250587) | 62.7 |  |  | 23.2 | 86.0 | 84.3 | 86.1 | 81.7 | 82.2 | 84.7 | 84.5 | set partner |  |
| 57 | Soulforge Treads (226983) | 60.0 |  |  | 21.1 | 81.1 | 79.2 | 81.2 | 74.4 | 74.7 | 77.0 | 76.9 | set partner |  |
| 60 | Shadowcraft Boots (16711) | 65.7 |  |  | 6.5 | 72.2 | 81.0 | 72.6 | 61.4 | 59.4 | 55.2 | 53.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Master Cannoneer Boots (13381) | 78.6 |  |  |  | 78.6 | 76.1 | 79.1 | 62.0 | 64.2 | 54.8 | 53.7 | guide |  |
| 76 | Boots of Valor (16734) | 70.3 |  |  | 7.7 | 78.0 | 75.8 | 78.4 | 66.6 | 66.1 | 64.7 | 64.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Lightforge Boots (16725) | 55.9 |  |  | 22.2 | 78.0 | 77.1 | 78.3 | 71.2 | 71.7 | 73.7 | 73.9 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Entrenching Boots (22270) | 76.6 |  |  |  | 76.6 | 73.7 | 76.9 | 67.5 | 67.3 | 66.5 | 65.8 | guide |  |
| 89 | Sapphiron's Scale Boots (13070) | 75.8 |  |  |  | 75.8 | 73.0 | 76.1 | 66.2 | 65.8 | 65.9 | 65.0 | guide |  |
| 92 | Beaststalker's Boots (16675) | 69.1 |  |  | 6.5 | 75.6 | 71.3 | 76.0 | 63.7 | 61.8 | 57.9 | 55.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Savage Gladiator Greaves (11731) | 71.7 |  |  |  | 71.7 | 68.3 | 72.1 | 61.7 | 60.5 | 58.6 | 57.2 | unvalued: set not in the sim |  |
| 106 | Dreadmist Sandals (16704) | 51.0 |  |  | 20.5 | 71.5 | 70.3 | 71.7 | 68.3 | 68.1 | 70.1 | 70.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Defiler's Cloth Boots (20159) | 64.7 |  |  | 3.8 | 68.6 | 66.9 | 68.7 | 64.6 | 64.6 | 67.1 | 67.5 | set partner |  |
| 129 | Imperial Plate Boots (12426) | 50.5 |  |  | 15.3 | 65.8 | 64.8 | 66.0 | 60.3 | 60.8 | 62.7 | 62.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 133 | Deathbone Sabatons (14621) | 56.1 |  |  | 6.6 | 62.7 | 59.0 | 63.1 | 44.2 | 42.4 | 32.0 | 30.0 | guide |  |
| 135 | Magister's Boots (16682) | 41.8 |  |  | 20.5 | 62.3 | 60.7 | 62.3 | 60.4 | 60.1 | 61.9 | 62.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | The Postmaster's Treads (13391) | 49.2 |  |  | 11.5 | 60.7 | 59.1 | 60.8 | 57.7 | 57.4 | 59.4 | 59.8 | set partner |  |
| 152 | Wildheart Boots (16715) | 30.7 |  |  | 26.1 | 56.8 | 55.9 | 56.9 | 53.9 | 53.8 | 55.0 | 55.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Devout Sandals (16691) | 27.0 |  |  | 20.5 | 47.5 | 46.5 | 47.5 | 45.2 | 45.0 | 46.1 | 46.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Stormcloth Boots (10039) | 38.8 |  |  |  | 38.8 | 37.9 | 38.8 | 36.9 | 36.9 | 38.4 | 38.7 | unvalued: set not in the sim |  |
| 211 | Defias Enforcer's Prowlers (287021) | 37.5 |  |  |  | 37.5 | 37.0 | 37.7 | 34.2 | 34.2 | 35.6 | 36.1 | unvalued: set not in the sim |  |

## finger (43 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 74.8 |  |  |  | 74.8 | 124.7 | 74.9 | 72.3 | 72.3 | 74.3 | 75.1 | top |  |
| 2 | Ring of Violet Diamonds (278921) | 116.6 |  |  |  | 116.6 | 114.1 | 116.7 | 118.6 | 118.1 | 122.1 | 123.0 | top, current | yes |
| 3 | Gloomrunner's Ring (278426) | 59.6 |  |  |  | 59.6 | 121.4 | 59.9 | 52.0 | 50.7 | 47.9 | 47.2 | top |  |
| 4 | Don Julio's Band (19325) | 65.9 |  |  |  | 65.9 | 106.4 | 66.0 | 64.7 | 64.5 | 65.2 | 65.6 | top, guide |  |
| 5 | Warden's Signet of Brilliance (275982) | 104.4 |  |  |  | 104.4 | 100.5 | 104.4 | 103.5 | 103.2 | 106.1 | 106.4 | top, guide |  |
| 6 | Rune Band of Wizardry (22339) | 61.1 |  |  |  | 61.1 | 102.4 | 61.1 | 59.8 | 59.8 | 61.5 | 61.9 | top, guide |  |
| 7 | Watcher's Signet of Brilliance (275977) | 95.8 |  |  |  | 95.8 | 92.1 | 95.8 | 95.2 | 94.9 | 97.4 | 97.7 | top |  |
| 8 | Cutthroat's Signet (272408) | 51.0 |  |  |  | 51.0 | 91.2 | 51.3 | 44.0 | 42.6 | 39.5 | 38.5 | top, guide |  |
| 9 | Purified Loop (278927) | 90.6 |  |  |  | 90.6 | 86.7 | 90.9 | 81.3 | 79.9 | 76.0 | 75.3 | top |  |
| 10 | Warden's Signet of Ferocity (275981) | 44.8 |  |  |  | 44.8 | 87.1 | 44.9 | 42.4 | 42.4 | 43.3 | 44.0 | top, guide |  |
| 11 | Channeler's Ring (272406) | 42.8 |  |  |  | 42.8 | 84.1 | 42.8 | 42.2 | 42.1 | 43.2 | 43.3 | top |  |
| 12 | Don Mauricio's Band of Domination (22433) | 82.7 |  |  |  | 82.7 | 79.5 | 82.7 | 82.1 | 81.7 | 83.8 | 84.1 | top, guide |  |
| 13 | Watcher's Signet of Ferocity (275976) | 41.5 |  |  |  | 41.5 | 83.9 | 41.6 | 39.2 | 39.2 | 40.1 | 40.8 | top |  |
| 14 | Tracker's Signet of Brilliance (275973) | 77.4 |  |  |  | 77.4 | 74.2 | 77.4 | 77.0 | 76.7 | 78.6 | 78.8 | top |  |
| 15 | Tracker's Signet of Ferocity (275972) | 36.1 |  |  |  | 36.1 | 78.5 | 36.2 | 34.1 | 34.1 | 34.8 | 35.3 | top |  |
| 16 | Band of the Better Half (284716) | 73.9 |  |  |  | 73.9 | 73.8 | 74.2 | 74.5 | 73.8 | 76.0 | 77.5 | top, current: set not in the sim | yes |
| 17 | Ring of Feral Hunger (279512) | 74.8 |  |  |  | 74.8 | 72.4 | 74.9 | 73.0 | 72.8 | 76.0 | 76.3 | top |  |
| 18 | Initiate's Signet of Ferocity (275968) | 32.8 |  |  |  | 32.8 | 75.3 | 32.9 | 31.0 | 31.0 | 31.5 | 32.1 | top |  |
| 19 | Tarnished Elven Ring (18500) | 33.8 |  |  |  | 33.8 | 74.7 | 34.0 | 29.5 | 28.6 | 26.1 | 25.2 | top |  |
| 20 | Dragonslayer's Signet (18403) | 74.6 |  |  |  | 74.6 | 71.5 | 74.6 | 72.5 | 72.7 | 74.3 | 74.4 | top |  |
| 21 | Blackstone Ring (17713) | 28.7 |  |  |  | 28.7 | 71.2 | 28.8 | 27.5 | 27.5 | 27.9 | 28.3 | guide |  |
| 22 | Venomvessel Ring (280015) | 23.9 |  |  |  | 23.9 | 71.0 | 24.0 | 21.7 | 21.7 | 21.8 | 22.4 | guide |  |
| 23 | Initiate's Signet of Brilliance (275969) | 68.8 |  |  |  | 68.8 | 65.8 | 68.8 | 68.7 | 68.4 | 69.9 | 70.0 | top |  |
| 24 | Ring of Last Light (278311) | 68.1 |  |  |  | 68.1 | 65.3 | 68.1 | 67.3 | 67.0 | 68.7 | 68.9 | top |  |
| 25 | Warden's Signet of Vigilance (275984) | 66.5 |  |  |  | 66.5 | 65.0 | 67.1 | 55.7 | 53.4 | 45.1 | 45.2 | top, guide |  |
| 26 | Nighthunt Signet (278547) | 66.2 |  |  |  | 66.2 | 62.6 | 66.4 | 61.2 | 59.8 | 59.9 | 59.1 | top |  |
| 27 | Watcher's Signet of Vigilance (275980) | 64.5 |  |  |  | 64.5 | 62.9 | 65.0 | 53.9 | 51.6 | 43.3 | 43.3 | top |  |
| 28 | Eye of Orgrimmar (12545) | 61.4 |  |  |  | 61.4 | 58.7 | 61.3 | 61.6 | 61.3 | 63.8 | 63.8 | top |  |
| 29 | Maiden's Circle (13001) | 60.0 |  |  |  | 60.0 | 57.6 | 59.9 | 60.0 | 59.9 | 62.3 | 62.3 | top |  |
| 30 | The Postmaster's Seal (13392) | 49.3 |  |  | 11.5 | 60.7 | 59.1 | 60.8 | 59.8 | 59.7 | 61.7 | 61.9 | top |  |
| 31 | Tracker's Signet of Vigilance (275975) | 60.4 |  |  |  | 60.4 | 59.1 | 60.9 | 51.4 | 49.3 | 42.1 | 42.2 | top |  |
| 32 | Loop of Lingering Echoes (278433) | 57.8 |  |  |  | 57.8 | 54.7 | 57.7 | 58.4 | 58.0 | 59.2 | 59.1 | top |  |
| 34 | Advisor's Ring (19518) | 53.5 |  |  |  | 53.5 | 52.0 | 53.5 | 52.2 | 52.4 | 54.4 | 54.7 | top |  |
| 41 | Blood of the Martyr (17045) | 51.0 |  |  |  | 51.0 | 49.4 | 51.1 | 49.5 | 49.2 | 51.3 | 51.6 | guide |  |
| 52 | Signet of the Soulless Rider (284102) | 25.6 |  |  |  | 25.6 | 46.2 | 25.6 | 25.4 | 25.5 | 26.3 | 26.3 | unvalued: set not in the sim |  |
| 56 | Drakeclaw Band of the Tiger (10795, suffix 694) | 43.4 |  |  |  | 43.4 | 39.8 | 43.6 | 34.6 | 32.8 | 26.6 | 24.7 | guide |  |
| 64 | Ring of Awareness (272409) | 40.0 |  |  |  | 40.0 | 37.1 | 40.3 | 27.4 | 25.6 | 15.9 | 14.5 | guide |  |
| 73 | Band of the Steadfast Hero (22331) | 36.5 |  |  |  | 36.5 | 34.3 | 36.8 | 26.1 | 24.7 | 17.4 | 16.4 | guide |  |
| 75 | Ezra's Seal of Authenticity (276396) | 36.3 |  |  |  | 36.3 | 33.7 | 36.5 | 26.7 | 25.4 | 19.5 | 18.6 | guide |  |
| 88 | Band of Flesh (13373) | 33.6 |  |  |  | 33.6 | 32.8 | 33.8 | 29.7 | 29.4 | 29.8 | 29.9 | guide |  |
| 102 | Ouroboros Ring (260216) | 28.0 |  |  |  | 28.0 | 27.7 | 28.2 | 25.2 | 25.3 | 26.4 | 26.7 | guide |  |
| 107 | Naglering (11669) | 23.3 | 3.3 |  |  | 26.6 | 25.2 | 26.9 | 18.4 | 17.5 | 12.0 | 11.3 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 102.5 |  |  | 102.5 | 102.5 | 102.5 | 102.5 | 102.5 | 102.5 | 102.5 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 36.5 | 39.6 |  |  | 76.1 | 74.0 | 76.0 | 76.8 | 76.5 | 76.8 | 76.7 | top, current | yes |
| 3 | Adaptive Combat Assistant (272437) | 34.9 | 32.5 |  |  | 67.4 | 68.1 | 67.6 | 69.3 | 68.6 | 69.2 | 70.3 | top, guide |  |
| 4 | Prism of Duality (278304) | 13.6 |  |  |  | 13.6 | 64.9 | 13.6 | 13.1 | 13.2 | 12.9 | 13.1 | top |  |
| 5 | Smolderweb's Eye (13213) | 11.3 |  |  |  | 11.3 | 54.1 | 11.3 | 10.9 | 11.0 | 10.7 | 10.9 | top, guide |  |
| 6 | Briarwood Reed (12930) | 49.1 |  |  |  | 49.1 | 47.3 | 49.0 | 49.2 | 49.3 | 51.2 | 51.2 | top, guide |  |
| 7 | Jewel of the Guard Captain (270225) | 44.4 |  |  |  | 44.4 | 42.4 | 44.3 | 44.8 | 44.7 | 45.9 | 45.8 | top |  |
| 8 | Rune of the Guard Captain (19120) | 15.8 |  |  |  | 15.8 | 45.5 | 15.8 | 15.5 | 15.6 | 15.7 | 15.8 | top |  |
| 9 | Heart of Wyrmthalak (22321) | 5.0 | 37.5 |  |  | 42.5 | 42.6 | 42.5 | 40.3 | 41.9 | 41.6 | 41.4 | top, guide |  |
| 10 | Onyxia Blood Talisman (18406) | 42.0 |  |  |  | 42.0 | 36.4 | 42.4 | 16.2 | 17.3 | 4.0 | 0.7 | top |  |
| 11 | Zarla's Snack Pouch (276744) | 36.0 |  |  |  | 36.0 | 34.7 | 35.9 | 36.1 | 36.2 | 37.5 | 37.6 | top |  |
| 12 | Bolt's Charged Eyeball (280032) | 0.0 | 31.5 |  |  | 31.5 | 31.5 | 31.5 | 31.5 | 31.5 | 31.5 | 31.5 | top |  |
| 13 | Draconic Infused Emblem (22268) | 5.8 | 25.4 |  |  | 31.2 | 31.4 | 31.3 | 28.8 | 30.5 | 30.2 | 30.0 | top |  |
| 14 | Second Wind (11819) | 16.4 | 14.0 |  |  | 30.4 | 29.8 | 30.4 | 30.4 | 30.5 | 31.1 | 31.1 | top |  |
| 15 | Seed of Eternity (278208) | 30.6 |  |  |  | 30.6 | 27.9 | 31.0 | 16.8 | 14.8 | 3.4 | 1.8 | top |  |
| 16 | Darkmoon Card: Maelstrom (19289) | 0.0 | 29.8 |  |  | 29.8 | 29.8 | 29.8 | 29.8 | 29.8 | 29.8 | 29.8 | top, guide |  |
| 17 | Infernal Lasso (219345) | 26.2 |  |  |  | 26.2 | 25.2 | 26.1 | 26.3 | 26.3 | 27.3 | 27.3 | top, unvalued: unmodelled use |  |
| 18 | Cannonball Runner (13382) | 5.7 |  |  |  | 5.7 | 27.1 | 5.7 | 5.5 | 5.5 | 5.4 | 5.5 | top, unvalued: unmodelled use |  |
| 19 | Hand of Justice (11815) | 6.7 | 19.8 |  |  | 26.5 | 26.3 | 26.5 | 26.6 | 26.6 | 26.8 | 26.9 | top |  |
| 20 | Defender's Grip Stabilizer (272440) | 26.5 |  |  |  | 26.5 | 22.7 | 26.8 | 10.4 | 7.9 | -7.4 | -9.9 | top, guide |  |
| 21 | Uther's Strength (11302) | 19.6 |  |  |  | 19.6 | 18.9 | 19.6 | 19.7 | 19.7 | 20.5 | 20.5 | top |  |
| 22 | Frostwolf Insignia Rank 6 (17909) | 20.1 |  |  |  | 20.1 | 14.7 | 20.4 | 3.6 | 1.0 | -12.7 | -15.5 | top, unvalued: unmodelled use |  |
| 23 | Behemoth Bones (280065) | 19.0 |  |  |  | 19.0 | 18.4 | 19.0 | 19.1 | 19.1 | 19.9 | 19.9 | top |  |
| 24 | Mark of the Chosen (17774) | 0.0 | 19.6 |  |  | 19.6 | 19.6 | 19.6 | 19.6 | 19.6 | 19.6 | 19.6 | top |  |
| 25 | Scalding Flamehoof (280074) | 19.4 |  |  |  | 19.4 | 18.3 | 19.5 | 17.1 | 16.6 | 16.3 | 15.9 | top |  |
| 26 | Counterattack Lodestone (18537) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | 16.9 | 16.9 | 17.6 | 17.6 | top |  |
| 27 | The Hanging Thread (278939) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | 16.9 | 16.9 | 17.6 | 17.6 | top |  |
| 28 | The Lion Horn of Stormwind (14557) | 16.3 |  |  |  | 16.3 | 14.0 | 16.5 | 6.4 | 4.9 | -4.6 | -6.1 | guide |  |
| 29 | Lucky Shovelnose Tuft (280060) | 15.7 |  |  |  | 15.7 | 15.0 | 15.7 | 15.7 | 15.7 | 16.5 | 16.4 | top |  |
| 31 | Defiler's Talisman (20072) | 12.4 |  |  |  | 12.4 | 12.5 | 12.5 | 10.6 | 10.5 | 10.9 | 11.3 | unvalued: unmodelled use |  |
| 34 | Shen'dralar Relic (277559) | 12.0 |  |  |  | 12.0 | 12.1 | 12.1 | 9.5 | 10.3 | 10.4 | 10.6 | guide |  |
| 37 | Force of Will (11810) | 8.1 | 2.6 |  |  | 10.7 | 9.6 | 10.8 | 5.8 | 5.0 | 0.3 | -0.5 | guide |  |
| 38 | Defiler's Talisman (21115) | 10.3 |  |  |  | 10.3 | 10.4 | 10.4 | 8.8 | 8.7 | 9.1 | 9.4 | unvalued: unmodelled use |  |
| 39 | Smotts' Compass (4130) | 10.0 |  |  |  | 10.0 | 7.3 | 10.2 | 1.8 | 0.5 | -6.4 | -7.8 | guide |  |
| 40 | Mark of Tyranny (13966) | 10.0 |  |  |  | 10.0 | 7.3 | 10.2 | 1.8 | 0.5 | -6.4 | -7.8 | guide |  |
| 41 | Frostwolf Insignia Rank 3 (17906) | 10.0 |  |  |  | 10.0 | 7.3 | 10.2 | 1.8 | 0.5 | -6.4 | -7.8 | unvalued: unmodelled use |  |
| 42 | Frostwolf Insignia Rank 4 (17907) | 10.0 |  |  |  | 10.0 | 7.3 | 10.2 | 1.8 | 0.5 | -6.4 | -7.8 | unvalued: unmodelled use |  |
| 43 | Frostwolf Insignia Rank 5 (17908) | 10.0 |  |  |  | 10.0 | 7.3 | 10.2 | 1.8 | 0.5 | -6.4 | -7.8 | unvalued: unmodelled use |  |
| 44 | Arena Grand Master (19024) | 10.0 |  |  |  | 10.0 | 7.3 | 10.2 | 1.8 | 0.5 | -6.4 | -7.8 | guide: unmodelled use |  |
| 47 | Guardian Talisman (1490) | 9.3 |  |  |  | 9.3 | 9.4 | 9.4 | 7.9 | 7.9 | 8.2 | 8.5 | guide |  |
| 49 | Hyper-Radiant Flame Reflector (18638) | 6.9 |  |  |  | 6.9 | 7.2 | 7.0 | 4.0 | 6.1 | 5.7 | 5.4 | unvalued: unmodelled use |  |
| 53 | Glimmering Mithril Insignia (10418) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | 3.8 | 4.0 | 4.1 | 4.0 | unvalued: unmodelled use |  |
| 54 | Smoking Heart of the Mountain (11811) | 2.7 |  |  |  | 2.7 | 2.8 | 2.7 | 1.5 | 2.4 | 2.2 | 2.1 | guide |  |
| 57 | Ankh of Life (1713) | 0.1 |  |  |  | 0.1 | -0.0 | 0.1 | 0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 62 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (37 of 661 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 296.4 |  |  |  | 296.4 | 285.5 | 296.1 | 297.1 | 297.0 | 308.8 | 308.8 | top, current | yes |
| 2 | Flurry Axe (871) | 0.0 | 196.5 | 63.0 |  | 259.5 | 259.5 | 259.5 | 259.5 | 259.5 | 259.5 | 259.5 | top, guide |  |
| 3 | Blade of Necromancy (22332) | 235.5 |  | 13.3 |  | 248.8 | 240.5 | 248.6 | 249.7 | 249.9 | 259.1 | 259.2 | top, guide |  |
| 4 | Eventide Blade (278221) | 354.2 |  | -132.1 |  | 222.1 | 209.3 | 221.8 | 222.5 | 222.3 | 235.0 | 235.3 | top |  |
| 5 | Dimensional Blade of the Channeler (15219, suffix 990622) | 178.4 |  | 33.0 |  | 211.3 | 205.4 | 211.3 | 210.7 | 210.8 | 217.7 | 218.1 | top, guide |  |
| 6 | Ironfoe (11684) | 0.0 | 241.0 | -34.6 |  | 206.5 | 206.5 | 206.5 | 206.5 | 206.5 | 206.5 | 206.5 | top |  |
| 7 | Rune Sword of the Channeler (15216, suffix 990606) | 147.9 |  | 3.1 |  | 151.0 | 146.0 | 150.9 | 150.4 | 150.4 | 156.2 | 156.5 | top |  |
| 8 | Holy War Sword of the Channeler (15221, suffix 990630) | 195.8 |  | -51.9 |  | 143.9 | 137.3 | 143.8 | 143.2 | 143.2 | 150.8 | 151.2 | top |  |
| 9 | Demon's Claw of the Channeler (15240, suffix 990630) | 195.8 |  | -65.5 |  | 130.2 | 123.7 | 130.2 | 129.6 | 129.6 | 137.2 | 137.6 | top |  |
| 10 | Felstone Reaver of the Channeler (15239, suffix 990622) | 178.4 |  | -48.2 |  | 130.2 | 124.2 | 130.1 | 129.6 | 129.6 | 136.6 | 136.9 | top |  |
| 11 | Lightcrest Hammer (276419) | 0.0 | 197.5 | -67.2 |  | 130.3 | 130.3 | 130.3 | 130.3 | 130.3 | 130.3 | 130.3 | top |  |
| 12 | Mind Carver (18396) | 235.5 |  | -124.5 |  | 111.0 | 102.7 | 110.8 | 111.9 | 112.0 | 121.2 | 121.3 | top |  |
| 13 | Battlefell Sabre of the Channeler (15220, suffix 990622) | 178.4 |  | -64.7 |  | 113.7 | 107.7 | 113.6 | 113.1 | 113.1 | 120.1 | 120.4 | top |  |
| 14 | Masterwork Stormhammer (12794) | 0.0 | 30.5 | 77.8 |  | 108.3 | 108.3 | 108.3 | 108.3 | 108.3 | 108.3 | 108.3 | top |  |
| 15 | The Jaw Breaker (22322) | 39.8 |  | 67.2 |  | 107.1 | 104.8 | 107.0 | 107.8 | 107.5 | 107.9 | 107.8 | top |  |
| 16 | Grave Scepter (15863) | 151.7 |  | -54.2 |  | 97.5 | 91.9 | 97.4 | 97.9 | 97.8 | 103.8 | 103.8 | top, guide |  |
| 17 | Iceblade Hacker (13952) | 0.0 | 252.4 | -158.9 |  | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | 93.5 | top, guide |  |
| 18 | Widow Blade of the Channeler (15217, suffix 990614) | 165.3 |  | -78.8 |  | 86.5 | 81.0 | 86.4 | 85.8 | 85.9 | 92.3 | 92.6 | top |  |
| 19 | Warlord's Axe of the Channeler (15238, suffix 990622) | 178.4 |  | -95.0 |  | 83.3 | 77.4 | 83.3 | 82.7 | 82.8 | 89.7 | 90.0 | top |  |
| 20 | Elemental Attuned Blade (20698) | 105.1 |  | -20.9 |  | 84.2 | 80.3 | 84.1 | 84.3 | 84.4 | 88.6 | 88.6 | top |  |
| 21 | Greenhammer (279261) | 41.6 |  | 3.6 |  | 45.2 | 86.6 | 45.5 | 39.9 | 39.1 | 37.5 | 37.2 | top, guide |  |
| 22 | Mastersmith's Hammer (18048) | 244.0 |  | -192.8 |  | 51.2 | 86.3 | 51.1 | 50.2 | 50.3 | 59.1 | 59.7 | top, guide |  |
| 24 | Hanzo Sword (8190) | 0.0 | 13.7 | 69.5 |  | 83.2 | 83.2 | 83.2 | 83.2 | 83.2 | 83.2 | 83.2 | top |  |
| 29 | Silent Fang (13953) | 0.0 |  | 73.6 |  | 73.6 | 73.6 | 73.6 | 73.6 | 73.6 | 73.6 | 73.6 | unvalued: unmodelled chance on hit |  |
| 30 | Hammer of the Fallen Thane (227935) | 228.8 |  | -165.3 |  | 63.5 | 55.3 | 63.3 | 63.2 | 63.2 | 72.3 | 72.4 | guide: unmodelled chance on hit |  |
| 32 | Ironwood Blade (279259) | 35.0 |  | -5.4 |  | 29.6 | 72.1 | 29.8 | 27.5 | 27.5 | 28.2 | 28.8 | guide |  |
| 42 | Elderwild Construction Hammer (281586) | 232.2 |  | -192.4 |  | 39.8 | 31.6 | 39.6 | 39.2 | 39.0 | 48.2 | 48.5 | guide |  |
| 51 | Arbiter's Blade (11784) | 213.2 |  | -212.8 |  | 0.4 | 23.3 | 0.3 | -0.5 | -0.5 | 7.4 | 7.9 | guide |  |
| 67 | Fist of Stone (17733) | 11.4 |  | -13.1 |  | -1.7 | -1.6 | -1.6 | -3.4 | -3.5 | -3.1 | -2.7 | unvalued: unmodelled chance on hit |  |
| 75 | Fist of Stone (17943) | 1.9 |  | -12.9 |  | -11.1 | -11.1 | -11.0 | -11.4 | -11.3 | -11.3 | -11.3 | unvalued: unmodelled chance on hit |  |
| 77 | Fist of the Damned (10804) | 4.1 |  | -23.5 |  | -19.5 | -20.0 | -19.4 | -21.9 | -22.3 | -24.7 | -25.1 | unvalued: unmodelled chance on hit |  |
| 98 | Jang'thraze the Protector (9380) | 0.0 |  | -38.5 |  | -38.5 | -38.5 | -38.5 | -38.5 | -38.5 | -38.5 | -38.5 | unvalued: unmodelled use, chance on hit |  |
| 99 | Jang'thraze the Protector (11086) | 0.0 |  | -38.5 |  | -38.5 | -38.5 | -38.5 | -38.5 | -38.5 | -38.5 | -38.5 | unvalued: unmodelled use, chance on hit |  |
| 112 | Blade of Senseless Slaughter (284101) | 29.7 |  | -81.6 |  | -51.8 | -53.1 | -51.7 | -54.1 | -54.5 | -54.4 | -54.7 | unvalued: set not in the sim |  |
| 114 | Mass of McGowan (13006) | 24.5 |  | -77.3 |  | -52.8 | -53.2 | -52.7 | -54.3 | -54.3 | -53.2 | -53.0 | guide |  |
| 133 | Serenity (12781) | 0.0 |  | -77.0 |  | -77.0 | -77.0 | -77.0 | -77.0 | -77.0 | -77.0 | -77.0 | unvalued: unmodelled chance on hit |  |
| 141 | Demonfork (12621) | 0.0 |  | -93.0 |  | -93.0 | -93.0 | -93.0 | -93.0 | -93.0 | -93.0 | -93.0 | unvalued: unmodelled chance on hit |  |

## offhand (58 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 226.1 |  |  |  | 226.1 | 241.9 | 226.7 | 199.1 | 201.3 | 220.8 | 219.9 | top, top shield, current | yes |
| 2 | Evergreen Shield (279262) | 224.6 |  |  |  | 224.6 | 218.5 | 225.2 | 198.4 | 200.4 | 218.9 | 218.0 | top, top shield, guide |  |
| 3 | Masterwork Shield of Blocking (10271, suffix 1678) | 216.5 |  |  |  | 216.5 | 206.3 | 217.6 | 159.8 | 168.5 | 137.5 | 130.7 | top, top shield |  |
| 3 | Masterwork Shield of Magic (10271, suffix 990400) | 179.8 |  |  |  | 179.8 | 175.0 | 180.2 | 160.3 | 162.2 | 178.7 | 177.7 | top, top shield |  |
| 4 | Hyperion Shield of Blocking (10367, suffix 1677) | 216.5 |  |  |  | 216.5 | 206.3 | 217.6 | 159.8 | 168.5 | 137.5 | 130.7 | top, top shield |  |
| 4 | Hyperion Shield of Magic (10367, suffix 990400) | 179.8 |  |  |  | 179.8 | 175.0 | 180.2 | 160.3 | 162.2 | 178.7 | 177.7 | top, top shield |  |
| 5 | Exalted Shield of Blocking (14982, suffix 1678) | 216.5 |  |  |  | 216.5 | 206.3 | 217.6 | 159.8 | 168.5 | 137.5 | 130.7 | top, top shield |  |
| 5 | Exalted Shield of Magic (14982, suffix 990400) | 179.8 |  |  |  | 179.8 | 175.0 | 180.2 | 160.3 | 162.2 | 178.7 | 177.7 | top, top shield |  |
| 6 | Mercurial Guard of Blocking (10158, suffix 1678) | 214.6 |  |  |  | 214.6 | 204.4 | 215.7 | 158.2 | 166.8 | 135.5 | 128.7 | top, top shield |  |
| 6 | Mercurial Guard of Magic (10158, suffix 990400) | 177.9 |  |  |  | 177.9 | 173.1 | 178.3 | 158.7 | 160.6 | 176.7 | 175.7 | top, top shield |  |
| 7 | Draconian Aegis of the Legion (22336) | 193.8 |  |  |  | 193.8 | 188.9 | 194.2 | 171.4 | 173.5 | 190.9 | 190.0 | top, top shield, guide |  |
| 8 | Demon Guard of Blocking (10366, suffix 1675) | 192.3 |  |  |  | 192.3 | 183.9 | 193.2 | 145.4 | 152.4 | 132.2 | 126.8 | top, top shield |  |
| 8 | Demon Guard of Magic (10366, suffix 990410) | 172.8 |  |  |  | 172.8 | 168.1 | 173.1 | 153.8 | 155.7 | 171.4 | 170.4 | top, top shield |  |
| 9 | Skullflame Shield (1168) | 136.8 | 55.8 |  |  | 192.6 | 189.7 | 193.1 | 168.4 | 171.8 | 186.7 | 185.2 | top, top shield, guide |  |
| 10 | Heroic Guard of Blocking (15887, suffix 1675) | 190.9 |  |  |  | 190.9 | 182.5 | 191.8 | 144.2 | 151.2 | 130.9 | 125.6 | top, top shield |  |
| 10 | Heroic Guard of Magic (15887, suffix 990410) | 171.3 |  |  |  | 171.3 | 166.7 | 171.7 | 152.6 | 154.5 | 170.2 | 169.2 | top |  |
| 11 | Engraved Wall of Blocking (10363, suffix 1674) | 187.1 |  |  |  | 187.1 | 178.7 | 188.0 | 141.0 | 147.9 | 127.0 | 121.7 | top |  |
| 11 | Engraved Wall of Magic (10363, suffix 990410) | 167.5 |  |  |  | 167.5 | 163.0 | 167.9 | 149.4 | 151.2 | 166.2 | 165.2 | top |  |
| 12 | Glorious Shield of Blocking (14973, suffix 1674) | 187.1 |  |  |  | 187.1 | 178.7 | 188.0 | 141.0 | 147.9 | 127.0 | 121.7 | top |  |
| 12 | Glorious Shield of Magic (14973, suffix 990410) | 167.5 |  |  |  | 167.5 | 163.0 | 167.9 | 149.4 | 151.2 | 166.2 | 165.2 | top |  |
| 13 | Emerald Shield of Blocking (10365, suffix 1674) | 185.2 |  |  |  | 185.2 | 176.9 | 186.1 | 139.4 | 146.3 | 125.1 | 119.7 | top |  |
| 13 | Emerald Shield of Magic (10365, suffix 990225) | 159.1 |  |  |  | 159.1 | 154.9 | 159.5 | 141.3 | 143.1 | 157.5 | 156.5 | top |  |
| 14 | Barrow Bastion (278992) | 183.2 |  |  |  | 183.2 | 175.6 | 184.2 | 140.7 | 140.6 | 143.7 | 140.3 | top |  |
| 15 | Ornate Shield of Blocking (10362, suffix 1674) | 183.3 |  |  |  | 183.3 | 175.0 | 184.1 | 137.8 | 144.7 | 123.1 | 117.8 | top |  |
| 16 | Templar Shield of Blocking (10364, suffix 1674) | 183.3 |  |  |  | 183.3 | 175.0 | 184.1 | 137.8 | 144.7 | 123.1 | 117.8 | top |  |
| 17 | Observer's Shield (18485) | 144.1 |  |  |  | 144.1 | 183.7 | 144.6 | 121.5 | 123.3 | 137.7 | 136.9 | top, top shield, guide |  |
| 18 | Lofty Shield of Blocking (14930, suffix 1673) | 180.0 |  |  |  | 180.0 | 171.8 | 180.8 | 134.8 | 141.6 | 119.7 | 114.3 | top |  |
| 19 | Bloodfur Bulwark (280063) | 179.8 |  |  |  | 179.8 | 173.4 | 180.7 | 139.0 | 144.0 | 139.9 | 136.6 | top, guide |  |
| 20 | Triumphant Shield of Magic (15687, suffix 990400) | 179.8 |  |  |  | 179.8 | 175.0 | 180.2 | 160.3 | 162.2 | 178.7 | 177.7 | top, top shield |  |
| 21 | High Chief's Shield of Blocking (14964, suffix 1672) | 178.1 |  |  |  | 178.1 | 170.0 | 179.0 | 133.2 | 140.0 | 117.7 | 112.4 | top |  |
| 22 | Barrier Shield (18499) | 176.8 |  |  |  | 176.8 | 170.1 | 177.6 | 136.7 | 141.7 | 140.0 | 136.3 | guide |  |
| 26 | Plague Defiled Buckler (276456) | 172.6 |  |  |  | 172.6 | 168.5 | 173.1 | 151.0 | 153.0 | 169.1 | 168.3 | top |  |
| 29 | Magnificent Guard of Magic (15675, suffix 990410) | 171.3 |  |  |  | 171.3 | 166.7 | 171.7 | 152.6 | 154.5 | 170.2 | 169.2 | top |  |
| 32 | Impenetrable Wall of Magic (15667, suffix 990410) | 169.4 |  |  |  | 169.4 | 164.8 | 169.8 | 151.0 | 152.9 | 168.2 | 167.2 | top |  |
| 38 | Rhombeard Protector (13205) | 164.9 |  |  |  | 164.9 | 160.2 | 165.3 | 143.8 | 145.6 | 161.6 | 160.3 | top |  |
| 39 | Intricately Runed Shield (18696) | 163.7 |  |  |  | 163.7 | 159.9 | 164.3 | 141.0 | 142.6 | 164.9 | 164.4 | top, guide |  |
| 40 | The Immovable Object (19321) | 160.7 |  |  |  | 160.7 | 157.5 | 161.4 | 135.3 | 137.0 | 160.2 | 159.8 | top, guide |  |
| 41 | Draconian Deflector (12602) | 158.3 |  |  |  | 158.3 | 152.7 | 159.2 | 122.1 | 123.1 | 126.3 | 123.4 | guide |  |
| 52 | Blackskull Shield (1169) | 146.5 |  |  |  | 146.5 | 144.7 | 147.2 | 128.6 | 130.0 | 142.3 | 142.3 | guide |  |
| 53 | Darrowshire Strongguard (14002) | 146.1 |  |  |  | 146.1 | 141.8 | 146.8 | 117.2 | 118.3 | 127.6 | 125.7 | guide |  |
| 59 | Sacred Protector (16998) | 142.5 |  |  |  | 142.5 | 139.5 | 143.1 | 118.9 | 120.6 | 135.9 | 135.2 | guide |  |
| 63 | Garrett Family Crest (13083) | 137.6 |  |  |  | 137.6 | 133.5 | 138.1 | 114.2 | 115.6 | 129.2 | 127.5 | guide |  |
| 67 | Argent Defender (13243) | 136.9 |  |  |  | 136.9 | 134.2 | 137.5 | 114.1 | 116.1 | 131.0 | 130.2 | guide |  |
| 90 | Therazane's Touch (19315) | 94.9 |  |  |  | 94.9 | 91.5 | 94.8 | 95.2 | 95.3 | 99.0 | 99.0 | top held |  |
| 92 | Ancient Cornerstone Grimoire (17067) | 75.8 |  |  |  | 75.8 | 73.0 | 75.8 | 74.5 | 74.2 | 77.3 | 77.5 | top held, unvalued: unmodelled use |  |
| 93 | Spirit of Aquementas (11904) | 68.7 |  |  |  | 68.7 | 66.3 | 68.6 | 68.9 | 69.0 | 71.7 | 71.7 | top held |  |
| 94 | Obsidian Bauble (18316) | 68.6 |  |  |  | 68.6 | 65.5 | 68.5 | 69.0 | 68.7 | 70.9 | 70.8 | top held |  |
| 95 | Tome of the Lost (22253) | 68.1 |  |  |  | 68.1 | 65.9 | 68.2 | 67.0 | 66.9 | 69.6 | 69.8 | top held |  |
| 97 | High Councillor's Scepter of Magic (15941, suffix 990400) | 62.1 |  |  |  | 62.1 | 60.0 | 62.1 | 62.4 | 62.4 | 64.9 | 64.9 | top held |  |
| 98 | Master's Rod of Magic (15942, suffix 990400) | 62.1 |  |  |  | 62.1 | 60.0 | 62.1 | 62.4 | 62.4 | 64.9 | 64.9 | top held |  |
| 99 | Eternal Rod of Magic (15989, suffix 990400) | 62.1 |  |  |  | 62.1 | 60.0 | 62.1 | 62.4 | 62.4 | 64.9 | 64.9 | top held |  |
| 100 | Scepter of Interminable Focus (22329) | 43.4 |  |  |  | 43.4 | 62.3 | 43.3 | 43.6 | 43.2 | 43.5 | 43.4 | top held |  |
| 102 | Bonecaster's Star of Magic (15986, suffix 990410) | 58.9 |  |  |  | 58.9 | 56.8 | 58.8 | 59.1 | 59.1 | 61.4 | 61.5 | top held |  |
| 103 | Astral Orb of Magic (15987, suffix 990410) | 58.9 |  |  |  | 58.9 | 56.8 | 58.8 | 59.1 | 59.1 | 61.4 | 61.5 | top held |  |
| 105 | Skull of Burning Shadows (13524) | 15.2 |  |  |  | 15.2 | 58.1 | 15.2 | 13.1 | 14.4 | 13.9 | 13.9 | top held |  |
| 139 | Book of the Dead (13353) | 10.6 |  |  |  | 10.6 | 10.0 | 10.6 | 8.9 | 8.6 | 9.1 | 9.3 | unvalued: unmodelled use |  |
| 141 | Furbolg Medicine Pouch (16768) | 10.3 |  |  |  | 10.3 | 10.4 | 10.4 | 8.8 | 8.7 | 9.1 | 9.4 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -32.8 |  |  |  | -32.8 | -30.3 | -33.0 | -27.2 | -25.8 | -22.4 | -20.9 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 13.4 |  |  |  | 13.4 | 13.0 | 13.4 | 12.9 | 12.3 | 21.0 | 21.5 | top, guide |  |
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

