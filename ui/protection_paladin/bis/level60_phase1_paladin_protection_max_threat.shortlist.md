# Shortlist: paladin_protection_max_threat

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7c5dae06f415c606cad6`, in 1s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 316.0 (below 440 Defense), miss+dodge+parry+block 35.6% (below uncrushable).

Final set: hit 9.5% (above 8% hit), Defense 329.0 (below 440 Defense), miss+dodge+parry+block 37.7% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 68.1092, Crit 32.8043, Block 17.5298, Parry 10.9832, Hit 9.5118, Dodge 7.2587
- below 8% hit: Expertise 76.0466, Hit 58.6180, Crit 32.7602, Block 16.9716, Parry 12.5123, Dodge 9.1998
- above 8% hit: Expertise 68.6716, Crit 32.6996, Block 17.5440, Parry 10.8386, Hit 10.1796, Dodge 6.9570
- below 440 Defense: Expertise 70.0782, Crit 33.2732, Block 13.4900, Hit 9.0336, Parry 8.3032, Dodge 4.5533
- above 440 Defense: Expertise 69.9848, Crit 33.9141, Block 13.7692, Hit 9.2931, Parry 4.6460, SpellPower 3.1554
- below uncrushable: Expertise 65.0114, Crit 34.6059, Hit 9.7207, Dodge -5.1629, SpellPower 3.2855, SpellDamage 3.2855
- above uncrushable: Expertise 65.1367, Crit 34.4631, Hit 10.0229, Dodge -6.3860, SpellPower 3.2868, SpellDamage 3.2868

## head (55 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 188.4 |  |  |  | 188.4 | 282.5 | 190.2 | 181.6 | 181.5 | 189.4 | 190.6 | top, current | yes |
| 2 | Lionheart Helm (12640) | 142.4 |  |  |  | 142.4 | 240.6 | 143.7 | 136.1 | 137.1 | 141.9 | 142.7 | top, guide |  |
| 3 | Helm of the Unbreakable (278315) | 209.7 |  |  |  | 209.7 | 222.1 | 210.8 | 195.7 | 191.7 | 176.4 | 175.5 | top |  |
| 4 | Justice Greathelm (280937) | 181.6 |  |  | 22.9 | 204.6 | 202.8 | 204.9 | 180.8 | 178.3 | 147.1 | 143.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Judgement Crown (16955) | 188.7 |  |  |  | 188.7 | 185.5 | 189.1 | 178.2 | 178.4 | 182.5 | 183.1 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 6 | Mask of the Unforgiven (13404) | 86.3 |  |  |  | 86.3 | 185.1 | 87.5 | 78.1 | 76.5 | 71.3 | 70.8 | top |  |
| 7 | Helm of the Murkwatch (278417) | 131.6 |  |  |  | 131.6 | 178.6 | 132.5 | 123.3 | 124.4 | 125.5 | 126.1 | top |  |
| 8 | Vanguard Greathelm (279490) | 176.6 |  |  |  | 176.6 | 174.7 | 176.9 | 159.7 | 156.8 | 151.5 | 150.7 | top |  |
| 9 | Soulforge Greathelm (226976) | 153.0 |  |  | 19.6 | 172.5 | 171.2 | 172.7 | 164.0 | 164.8 | 167.3 | 167.6 | top |  |
| 10 | Helm of the Executioner (22411) | 93.6 |  |  |  | 93.6 | 167.0 | 94.8 | 82.4 | 83.0 | 83.6 | 84.4 | top, guide |  |
| 11 | Mask of Festering Madness (278237) | 105.4 |  |  |  | 105.4 | 164.3 | 106.5 | 88.9 | 87.2 | 84.4 | 82.0 | top |  |
| 12 | Spellweaver's Turban (22267) | 117.6 |  |  |  | 117.6 | 163.0 | 118.5 | 116.7 | 117.0 | 121.9 | 122.3 | top |  |
| 13 | Helm of the Empty Vessel (278432) | 160.1 |  |  |  | 160.1 | 158.5 | 160.4 | 145.2 | 144.4 | 145.3 | 144.5 | top |  |
| 14 | Roostkeeper's Visage (278273) | 152.7 |  |  |  | 152.7 | 159.7 | 153.3 | 140.9 | 136.6 | 121.3 | 119.5 | top |  |
| 15 | Blue Dragonscale Helm (252604) | 109.5 |  |  |  | 109.5 | 156.6 | 110.4 | 106.0 | 106.2 | 109.8 | 110.5 | top |  |
| 16 | Justice Crown (280930) | 145.5 |  |  | 10.1 | 155.6 | 153.5 | 155.9 | 146.3 | 146.5 | 149.2 | 149.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Grovekeeper Cowl (280998) | 105.2 |  |  |  | 105.2 | 152.6 | 106.0 | 99.1 | 100.3 | 100.3 | 100.6 | top, unvalued: set not in the sim |  |
| 18 | Greathelm of the Colossus (278258) | 100.3 |  |  |  | 100.3 | 149.3 | 101.3 | 90.9 | 90.1 | 94.6 | 95.5 | top |  |
| 19 | Carrion Scorpid Helm (18479) | 98.8 |  |  |  | 98.8 | 146.0 | 99.7 | 92.8 | 93.3 | 95.3 | 95.8 | top |  |
| 20 | Enriched Thorium Helm (250597) | 144.6 |  |  |  | 144.6 | 143.3 | 144.9 | 129.8 | 125.9 | 120.3 | 119.3 | top, guide |  |
| 21 | Blessed Plate Helm (250593) | 123.1 |  |  | 21.5 | 144.6 | 142.0 | 144.9 | 138.3 | 138.1 | 142.2 | 142.6 | top |  |
| 22 | Soulforge Faceguard (226989) | 123.4 |  |  | 19.6 | 143.0 | 142.6 | 143.2 | 128.2 | 126.9 | 122.0 | 121.7 | top, guide |  |
| 23 | Soulforge Crown (226981) | 122.4 |  |  | 19.6 | 141.9 | 141.7 | 142.1 | 133.3 | 134.2 | 135.2 | 135.5 | top |  |
| 24 | Outlaw's Collar (279253) | 141.0 |  |  |  | 141.0 | 140.7 | 141.1 | 126.2 | 126.1 | 123.2 | 120.9 | top |  |
| 25 | Crown of the Blackmaw (278960) | 134.7 |  |  |  | 134.7 | 135.8 | 134.7 | 121.4 | 118.5 | 114.1 | 113.0 | top |  |
| 26 | Exalted Helmet of Magic (14979, suffix 990558) | 134.0 |  |  |  | 134.0 | 130.9 | 134.4 | 128.8 | 128.2 | 133.6 | 134.1 | top |  |
| 27 | Hyperion Helm of Magic (10388, suffix 990558) | 133.5 |  |  |  | 133.5 | 130.4 | 133.9 | 128.4 | 127.9 | 133.3 | 133.8 | top, guide |  |
| 28 | Commander's Helm of Magic (10379, suffix 990568) | 129.5 |  |  |  | 129.5 | 126.5 | 129.9 | 124.6 | 124.1 | 129.3 | 129.8 | top |  |
| 29 | Crown of the Hollow Queen (278615) | 127.1 |  |  |  | 127.1 | 124.2 | 127.3 | 122.5 | 123.5 | 124.0 | 124.1 | top |  |
| 33 | Heroic Skullcap of Magic (14935, suffix 990537) | 122.8 |  |  |  | 122.8 | 120.0 | 123.1 | 117.9 | 117.4 | 122.3 | 122.8 | top |  |
| 34 | Triumphant Skullcap of Magic (15684, suffix 990558) | 120.7 |  |  |  | 120.7 | 117.3 | 121.1 | 118.0 | 117.8 | 122.7 | 123.0 | top |  |
| 35 | Masterwork Circlet of Magic (10272, suffix 990558) | 120.5 |  |  |  | 120.5 | 117.1 | 120.8 | 117.8 | 117.6 | 122.5 | 122.8 | top |  |
| 36 | Glorious Headdress of Magic (14969, suffix 990537) | 122.3 |  |  |  | 122.3 | 119.5 | 122.7 | 117.5 | 117.0 | 121.9 | 122.4 | top |  |
| 37 | Grand Crusader's Helm (18718) | 121.9 |  |  |  | 121.9 | 120.1 | 122.2 | 113.1 | 113.1 | 115.9 | 116.3 | guide |  |
| 38 | Defias Enforcer's Mask (287019) | 115.1 |  |  |  | 115.1 | 122.2 | 115.7 | 111.8 | 112.3 | 106.3 | 106.4 | unvalued: set not in the sim |  |
| 52 | Justice Headpiece (280936) | 104.8 |  |  | 7.1 | 111.8 | 111.4 | 112.1 | 101.4 | 101.8 | 101.8 | 102.3 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 59 | Helm of Valor (16731) | 102.9 |  |  | 8.6 | 111.5 | 111.2 | 111.8 | 97.1 | 96.6 | 95.6 | 95.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Lightforge Helm (16727) | 89.7 |  |  | 21.1 | 110.8 | 111.0 | 111.0 | 98.7 | 98.2 | 97.5 | 97.2 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Coif of Elements (16667) | 82.7 |  |  | 21.8 | 104.4 | 103.5 | 104.6 | 99.1 | 99.6 | 100.0 | 100.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Enchanted Thorium Helm (12620) | 93.7 |  |  |  | 93.7 | 94.5 | 93.9 | 77.4 | 73.1 | 64.0 | 62.7 | guide |  |
| 100 | Beaststalker's Cap (16677) | 86.4 |  |  | 7.4 | 93.8 | 94.3 | 94.0 | 79.4 | 78.1 | 75.0 | 73.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Grovekeeper Antlers (280992) | 92.3 |  |  |  | 92.3 | 91.7 | 92.4 | 82.1 | 81.5 | 79.7 | 78.3 | unvalued: set not in the sim |  |
| 107 | The Black Helm (276071) | 91.6 |  |  |  | 91.6 | 92.2 | 91.8 | 76.3 | 72.4 | 64.3 | 63.2 | guide |  |
| 113 | Shadowcraft Cap (16707) | 83.0 |  |  | 7.4 | 90.4 | 90.1 | 90.6 | 77.7 | 76.4 | 74.0 | 72.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Grovekeeper Headdress (280986) | 88.4 |  |  |  | 88.4 | 90.5 | 88.1 | 72.8 | 64.2 | 46.8 | 43.5 | unvalued: set not in the sim |  |
| 116 | Dreadmist Mask (16698) | 68.5 |  |  | 21.1 | 89.5 | 88.3 | 89.6 | 86.3 | 87.2 | 86.7 | 86.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Imperial Plate Helm (12427) | 71.2 |  |  | 13.4 | 84.5 | 84.1 | 84.7 | 76.2 | 76.3 | 76.8 | 77.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 124 | Savage Gladiator Helm (11729) | 83.8 |  |  |  | 83.8 | 83.4 | 84.0 | 71.3 | 70.8 | 68.7 | 67.5 | unvalued: set not in the sim |  |
| 134 | The Postmaster's Band (13390) | 65.8 |  |  | 11.9 | 77.7 | 76.5 | 77.7 | 75.5 | 76.2 | 76.3 | 76.3 | set partner |  |
| 141 | Magister's Crown (16686) | 53.9 |  |  | 21.1 | 74.9 | 74.3 | 74.9 | 72.8 | 73.5 | 72.8 | 72.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 71.5 |  |  |  | 71.5 | 72.9 | 71.7 | 56.3 | 51.7 | 42.3 | 41.1 | guide |  |
| 151 | Wildheart Cowl (16720) | 45.9 |  |  | 26.2 | 72.1 | 71.9 | 72.2 | 69.1 | 69.6 | 69.1 | 69.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Crown (16693) | 44.2 |  |  | 21.1 | 65.3 | 65.0 | 65.3 | 62.4 | 63.2 | 61.9 | 62.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Twilight Cultist Cowl (20408) | 3.9 |  |  |  | 3.9 | 4.0 | 3.9 | 3.2 | 3.1 | 3.2 | 3.3 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 618 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 71.1 |  |  |  | 71.1 | 120.3 | 71.7 | 65.7 | 66.9 | 66.7 | 66.3 | top |  |
| 2 | Great Bear's Mark (278323) | 110.2 |  |  |  | 110.2 | 117.8 | 110.7 | 106.3 | 104.2 | 93.8 | 92.9 | top | yes |
| 3 | Gorget of Remorse (278475) | 74.5 |  |  |  | 74.5 | 102.1 | 75.1 | 72.9 | 73.5 | 71.1 | 71.2 | top |  |
| 4 | Skywarden Pendant (278298) | 49.3 |  |  |  | 49.3 | 98.3 | 50.1 | 42.2 | 41.5 | 40.2 | 39.2 | top |  |
| 5 | Horn of Ve'han (275736) | 33.3 |  |  |  | 33.3 | 97.5 | 34.1 | 27.7 | 25.8 | 20.6 | 20.1 | top, guide |  |
| 6 | Nacreous Shell Necklace (22403) | 46.9 |  |  |  | 46.9 | 95.0 | 47.6 | 45.3 | 46.0 | 46.5 | 46.8 | top, guide |  |
| 7 | Star of Mystaria (12103) | 21.4 |  |  |  | 21.4 | 85.3 | 22.2 | 19.5 | 20.2 | 19.8 | 20.1 | top |  |
| 8 | Orb of the Darkmoon (19426) | 82.1 |  |  |  | 82.1 | 79.3 | 82.2 | 80.2 | 80.8 | 82.5 | 82.5 | top, current |  |
| 9 | Pendant of Celerity (22340) | 31.0 |  |  |  | 31.0 | 80.1 | 31.7 | 26.9 | 26.2 | 26.0 | 25.3 | top |  |
| 10 | Beads of Ogre Might (22150) | 30.3 |  |  |  | 30.3 | 78.7 | 30.9 | 28.5 | 29.0 | 29.3 | 29.5 | top |  |
| 11 | Everstaring Abomination Eye (284097) | 24.9 |  |  |  | 24.9 | 73.8 | 25.6 | 21.9 | 22.7 | 21.8 | 22.1 | top |  |
| 12 | Sentimental Locket (276740) | 18.4 |  |  |  | 18.4 | 67.2 | 19.1 | 18.0 | 18.3 | 19.2 | 19.4 | top |  |
| 13 | Whisperchain Amulet (278453) | 66.6 |  |  |  | 66.6 | 65.6 | 66.6 | 65.2 | 66.3 | 66.9 | 66.7 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 65.4 |  |  |  | 65.4 | 64.8 | 65.5 | 56.6 | 55.2 | 53.8 | 51.8 | top |  |
| 15 | Emberfury Talisman (12929) | 64.1 |  |  |  | 64.1 | 63.4 | 64.1 | 62.2 | 63.6 | 64.2 | 64.2 | top |  |
| 16 | Riptide Pendant (278933) | 61.2 |  |  |  | 61.2 | 60.3 | 61.1 | 59.8 | 60.9 | 61.5 | 61.2 | top |  |
| 17 | Eskhandar's Collar (18205) | 56.7 |  |  |  | 56.7 | 58.3 | 56.3 | 51.7 | 49.3 | 42.5 | 41.0 | top |  |
| 18 | Seed of Unreason (278271) | 51.4 |  |  |  | 51.4 | 50.7 | 51.3 | 52.0 | 52.7 | 54.2 | 54.0 | top |  |
| 19 | Shockseed Amulet (278546) | 51.1 |  |  |  | 51.1 | 51.5 | 51.0 | 49.5 | 50.6 | 49.2 | 49.1 | top |  |
| 20 | Beads of Ogre Mojo (22149) | 50.3 |  |  |  | 50.3 | 49.0 | 50.4 | 49.3 | 49.8 | 50.3 | 50.3 | top, guide |  |
| 21 | Conqueror's Pendant (270126) | 49.8 |  |  |  | 49.8 | 48.3 | 49.9 | 48.7 | 49.2 | 49.9 | 49.8 | top |  |
| 22 | Oath of Elune (278538) | 47.8 |  |  |  | 47.8 | 49.6 | 47.5 | 38.7 | 33.2 | 21.0 | 18.8 | top |  |
| 23 | Mark of Fordring (15411) | 46.3 |  |  |  | 46.3 | 45.7 | 46.2 | 46.8 | 47.5 | 48.7 | 48.6 | top |  |
| 24 | Lady Maye's Pendant (14558) | 48.4 |  |  |  | 48.4 | 47.3 | 48.4 | 46.8 | 47.5 | 47.1 | 47.1 | top |  |
| 25 | Archlight Talisman (15856) | 48.2 |  |  |  | 48.2 | 46.9 | 48.2 | 46.9 | 47.4 | 47.8 | 47.7 | top, guide |  |
| 26 | Illegible Dogtags (274384) | 47.1 |  |  |  | 47.1 | 45.6 | 47.2 | 46.4 | 46.7 | 47.7 | 47.7 | top |  |
| 27 | Museum Keeper's Chain (281636) | 47.4 |  |  |  | 47.4 | 46.2 | 47.5 | 45.8 | 46.3 | 46.3 | 46.3 | top |  |
| 31 | Animated Chain Necklace (18723) | 44.0 |  |  |  | 44.0 | 42.6 | 44.1 | 42.6 | 43.0 | 43.6 | 43.6 | top |  |
| 33 | Tempest Talisman (18317) | 39.7 |  |  |  | 39.7 | 39.6 | 39.6 | 40.3 | 41.0 | 41.7 | 41.6 | top |  |
| 39 | Talisman of Evasion (13177) | 35.3 |  |  |  | 35.3 | 37.9 | 35.0 | 26.1 | 18.6 | 6.2 | 3.2 | guide |  |
| 51 | Verek's Collar (11755) | 28.6 |  |  |  | 28.6 | 30.5 | 28.3 | 22.8 | 17.9 | 8.6 | 6.8 | guide |  |
| 61 | Medallion of Grand Marshal Morris (13091) | 26.4 |  |  |  | 26.4 | 27.4 | 26.4 | 19.0 | 14.1 | 3.8 | 2.0 | guide |  |
| 74 | Drakefire Amulet (16309) | 18.2 |  |  |  | 18.2 | 18.4 | 18.3 | 14.4 | 15.8 | 14.5 | 14.8 | guide |  |
| 88 | Lei of Lilies (1315) | 11.8 |  |  |  | 11.8 | 11.7 | 11.8 | 9.9 | 10.3 | 9.3 | 9.3 | unvalued: unmodelled use |  |
| 93 | Lady Alizabeth's Pendant (13002) | 9.5 |  |  |  | 9.5 | 9.4 | 9.5 | 7.9 | 8.3 | 7.5 | 7.4 | guide |  |

## shoulder (53 of 2197 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Spaulders (226969) | 151.4 |  |  | 19.6 | 171.0 | 178.4 | 171.8 | 165.4 | 165.2 | 161.5 | 162.1 | top, current | yes |
| 2 | Thundercrest Pauldrons (278297) | 127.3 |  |  |  | 127.3 | 176.7 | 128.2 | 109.7 | 105.3 | 99.7 | 98.2 | top |  |
| 3 | Justice Spaulders (280929) | 114.0 |  |  | 10.1 | 124.1 | 172.1 | 125.0 | 115.5 | 115.6 | 118.1 | 118.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Pauldrons of the Hollow God (278431) | 91.2 |  |  |  | 91.2 | 164.2 | 92.3 | 84.4 | 85.3 | 85.8 | 86.5 | top |  |
| 5 | Auroral Epaulets (278607) | 102.4 |  |  |  | 102.4 | 149.2 | 103.2 | 100.9 | 101.4 | 104.6 | 105.1 | top |  |
| 6 | Justice Spaulders (273910) | 104.9 |  |  |  | 104.9 | 148.1 | 105.7 | 96.9 | 97.1 | 99.4 | 100.0 | top |  |
| 7 | Lightforge Spaulders (16729) | 78.6 |  |  | 21.1 | 99.7 | 144.2 | 100.5 | 89.3 | 89.2 | 89.0 | 89.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Dreamless Sky Epaulets (278441) | 94.2 |  |  |  | 94.2 | 141.3 | 95.0 | 90.8 | 91.8 | 93.0 | 93.3 | top |  |
| 9 | Spaulders of Lost Paths (278421) | 83.6 |  |  |  | 83.6 | 134.6 | 84.1 | 69.1 | 64.4 | 56.4 | 53.7 | top |  |
| 10 | Pauldrons of Zin-Azshari (278526) | 134.1 |  |  |  | 134.1 | 131.9 | 134.4 | 125.9 | 125.9 | 129.1 | 129.5 | top |  |
| 11 | Darkspear Mantle (272107) | 133.1 |  |  |  | 133.1 | 132.1 | 133.3 | 122.7 | 123.6 | 124.7 | 125.0 | top |  |
| 12 | Spaulders of the King's Hunt (278410) | 81.7 |  |  |  | 81.7 | 131.4 | 82.5 | 69.2 | 68.6 | 66.5 | 65.6 | top |  |
| 13 | Defiler's Plate Spaulders (20212) | 117.3 |  |  | 11.9 | 129.2 | 128.9 | 129.5 | 113.0 | 111.4 | 110.9 | 109.5 | top |  |
| 14 | Soulforge Pauldrons (226987) | 108.8 |  |  | 19.6 | 128.3 | 128.0 | 128.5 | 112.2 | 110.1 | 92.9 | 91.1 | top, guide |  |
| 15 | Justice Pauldrons (280942) | 104.2 |  |  | 22.9 | 127.2 | 127.3 | 127.4 | 114.1 | 111.8 | 107.0 | 106.5 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 16 | Darkspear Epaulets (272106) | 124.3 |  |  |  | 124.3 | 124.7 | 124.5 | 109.1 | 107.1 | 105.8 | 103.2 | top |  |
| 17 | Spaulders of Containment (287022) | 113.0 |  |  |  | 113.0 | 120.6 | 113.7 | 109.5 | 109.7 | 104.4 | 104.6 | top |  |
| 18 | Truestrike Shoulders (12927) | 46.6 |  |  |  | 46.6 | 119.7 | 47.6 | 42.4 | 43.1 | 43.5 | 44.1 | top |  |
| 19 | Drake Root Pauldrons (278394) | 115.8 |  |  |  | 115.8 | 116.9 | 116.0 | 99.2 | 94.6 | 90.3 | 88.1 | top |  |
| 20 | Justice Epaulets (280935) | 109.0 |  |  | 7.1 | 116.1 | 116.2 | 116.2 | 107.4 | 108.2 | 108.9 | 109.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 21 | Darkspear Spaulders (272108) | 114.2 |  |  |  | 114.2 | 114.0 | 114.4 | 103.2 | 104.2 | 104.3 | 104.5 | top |  |
| 22 | Darkspear Pauldrons (272105) | 114.2 |  |  |  | 114.2 | 114.3 | 114.3 | 100.8 | 99.1 | 97.4 | 94.6 | top |  |
| 23 | Defiler's Lamellar Spaulders (20184) | 112.4 |  |  |  | 112.4 | 112.4 | 112.7 | 97.3 | 95.6 | 95.2 | 93.9 | top |  |
| 24 | Skyhowl Spaulder (278959) | 111.9 |  |  |  | 111.9 | 110.2 | 112.2 | 109.4 | 109.1 | 112.0 | 112.6 | top |  |
| 26 | Stockade Pauldrons (14552) | 108.7 |  |  |  | 108.7 | 108.8 | 108.9 | 93.4 | 88.5 | 79.5 | 78.1 | top, guide |  |
| 27 | Savage Gladiator Shoulders (277117) | 58.1 |  |  |  | 58.1 | 106.9 | 58.9 | 51.7 | 52.3 | 52.5 | 52.9 | unvalued: set not in the sim |  |
| 28 | Blessed Plate Pauldrons (250586) | 84.8 |  |  | 21.5 | 106.3 | 104.8 | 106.5 | 100.9 | 100.7 | 103.2 | 103.5 | top |  |
| 29 | Hyperion Pauldrons of Magic (10390, suffix 990447) | 106.1 |  |  |  | 106.1 | 103.9 | 106.5 | 101.3 | 100.8 | 105.1 | 105.6 | top |  |
| 31 | Crystalline Pauldrons (279904) | 103.0 |  |  |  | 103.0 | 101.3 | 103.1 | 96.5 | 97.3 | 98.3 | 98.4 | top |  |
| 35 | Exalted Epaulets of Magic (14981, suffix 990454) | 99.4 |  |  |  | 99.4 | 97.4 | 99.8 | 94.7 | 94.2 | 98.2 | 98.6 | top |  |
| 37 | Commander's Pauldrons of Magic (10383, suffix 990454) | 99.0 |  |  |  | 99.0 | 97.0 | 99.3 | 94.3 | 93.8 | 97.8 | 98.3 | top |  |
| 38 | Spaulders of Valor (16733) | 89.7 |  |  | 8.6 | 98.3 | 98.7 | 98.6 | 84.0 | 81.1 | 76.9 | 75.6 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Masterwork Pauldrons of Magic (10274, suffix 990447) | 94.1 |  |  |  | 94.1 | 91.6 | 94.3 | 91.5 | 91.3 | 95.1 | 95.4 | top |  |
| 47 | Slamshot Shoulders (13166) | 69.1 |  |  |  | 69.1 | 93.6 | 69.6 | 59.4 | 59.8 | 59.4 | 59.8 | guide |  |
| 52 | Grovekeeper Spaulders (280987) | 89.2 |  |  |  | 89.2 | 89.3 | 89.3 | 74.9 | 70.6 | 61.4 | 59.0 | unvalued: set not in the sim |  |
| 53 | Soulforge Epaulets (226979) | 68.8 |  |  | 19.6 | 88.4 | 88.6 | 88.6 | 80.6 | 80.6 | 80.9 | 81.3 | set partner |  |
| 66 | Warder's Pauldrons (250578) | 84.9 |  |  |  | 84.9 | 85.4 | 85.1 | 72.2 | 67.0 | 58.2 | 56.7 | guide |  |
| 69 | Shadowcraft Spaulders (16708) | 67.7 |  |  | 7.4 | 75.1 | 85.1 | 75.4 | 63.8 | 61.9 | 60.1 | 58.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Ebonsteel Spaulders (12557) | 82.3 |  |  |  | 82.3 | 82.5 | 82.5 | 69.7 | 68.7 | 68.4 | 67.9 | guide |  |
| 88 | Bile-etched Spaulders (18384) | 77.0 |  |  |  | 77.0 | 77.8 | 77.1 | 65.6 | 61.8 | 56.0 | 55.1 | guide |  |
| 89 | Dreadmist Mantle (16701) | 56.6 |  |  | 21.1 | 77.7 | 76.6 | 77.8 | 74.6 | 75.3 | 74.9 | 74.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Grovekeeper Shoulderpads (280999) | 77.0 |  |  |  | 77.0 | 76.4 | 77.1 | 73.1 | 73.5 | 72.6 | 72.9 | unvalued: set not in the sim |  |
| 102 | Defiler's Epaulets (20176) | 71.0 |  |  | 3.6 | 74.7 | 73.8 | 74.8 | 69.6 | 70.3 | 69.8 | 69.9 | set partner |  |
| 107 | Grovekeeper Mantle (280993) | 73.9 |  |  |  | 73.9 | 73.3 | 73.9 | 65.4 | 65.3 | 63.7 | 62.7 | unvalued: set not in the sim |  |
| 109 | Stormshroud Shoulders (15058) | 62.1 |  |  | 8.1 | 70.2 | 72.1 | 69.8 | 64.1 | 61.5 | 55.2 | 53.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 120 | Beaststalker's Mantle (16679) | 61.0 |  |  | 7.4 | 68.4 | 68.7 | 68.5 | 58.1 | 57.5 | 55.4 | 54.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Wildheart Spaulders (16718) | 42.3 |  |  | 26.2 | 68.6 | 68.3 | 68.6 | 65.7 | 66.2 | 65.7 | 65.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Imperial Plate Shoulders (12428) | 51.8 |  |  | 13.4 | 65.1 | 65.0 | 65.3 | 58.7 | 58.7 | 59.3 | 59.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 138 | Pauldrons of Elements (16669) | 42.2 |  |  | 21.8 | 64.0 | 64.6 | 64.0 | 58.6 | 59.0 | 57.6 | 57.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Magister's Mantle (16689) | 38.5 |  |  | 21.1 | 59.5 | 59.1 | 59.5 | 58.0 | 58.5 | 58.2 | 58.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Defias Enforcer's Shoulderpads (276741) | 53.5 |  |  |  | 53.5 | 52.8 | 53.5 | 49.9 | 50.6 | 50.5 | 50.5 | unvalued: set not in the sim |  |
| 178 | Devout Mantle (16695) | 23.4 |  |  | 21.1 | 44.5 | 44.6 | 44.4 | 43.3 | 43.7 | 43.1 | 43.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Twilight Cultist Mantle (20406) | 3.6 |  |  |  | 3.6 | 3.7 | 3.6 | 2.9 | 2.8 | 3.0 | 3.0 | unvalued: set not in the sim |  |

## back (35 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 82.9 |  |  |  | 82.9 | 135.0 | 83.8 | 80.3 | 81.1 | 82.6 | 82.9 | top | yes |
| 2 | Eskhandar's Pelt (18204) | 63.2 |  |  |  | 63.2 | 112.1 | 63.8 | 59.7 | 61.1 | 60.9 | 61.0 | top |  |
| 3 | Arcanoweave Cloak (272411) | 63.4 |  |  |  | 63.4 | 110.9 | 64.1 | 62.7 | 63.1 | 65.4 | 65.7 | top, current |  |
| 4 | Cloak of the Unerring (278412) | 60.9 |  |  |  | 60.9 | 109.2 | 61.7 | 55.1 | 55.1 | 55.1 | 54.6 | top |  |
| 5 | Omenfur Pelt (278962) | 65.5 |  |  |  | 65.5 | 89.9 | 66.0 | 55.0 | 54.0 | 51.7 | 50.0 | top |  |
| 6 | Howler's Furs (272414) | 36.4 |  |  |  | 36.4 | 84.8 | 37.1 | 33.9 | 34.4 | 34.7 | 35.0 | top |  |
| 7 | Stalwart Cloak (272415) | 33.6 |  |  |  | 33.6 | 82.6 | 34.3 | 29.0 | 29.6 | 28.9 | 29.2 | top, guide |  |
| 8 | Sapphiron Drape (17078) | 81.5 |  |  |  | 81.5 | 79.8 | 81.6 | 79.8 | 80.6 | 81.8 | 81.7 | top |  |
| 9 | Decayer's Drape (278270) | 26.5 |  |  |  | 26.5 | 76.5 | 27.3 | 24.5 | 24.7 | 23.4 | 24.0 | top |  |
| 10 | Cloak of Flames (3475) | 15.6 |  |  |  | 15.6 | 64.9 | 16.3 | 13.6 | 14.3 | 14.7 | 15.2 | top |  |
| 11 | Drape of the Black Thorn (278215) | 64.5 |  |  |  | 64.5 | 63.9 | 64.5 | 60.9 | 62.2 | 61.5 | 61.3 | top |  |
| 12 | Regal Direhorn Drape (280045) | 62.8 |  |  |  | 62.8 | 60.9 | 62.9 | 60.4 | 60.8 | 61.7 | 61.7 | top, guide |  |
| 13 | Master's Cloak of Magic (10249, suffix 990410) | 58.9 |  |  |  | 58.9 | 56.8 | 59.0 | 58.7 | 58.7 | 61.1 | 61.2 | top |  |
| 14 | Adventurer's Cape of Magic (10258, suffix 990410) | 58.9 |  |  |  | 58.9 | 56.8 | 59.0 | 58.7 | 58.7 | 61.1 | 61.2 | top |  |
| 15 | Masterwork Cape of Magic (10267, suffix 990410) | 58.9 |  |  |  | 58.9 | 56.8 | 59.0 | 58.7 | 58.7 | 61.1 | 61.2 | top |  |
| 16 | Supreme Cape of Magic (15437, suffix 990410) | 58.9 |  |  |  | 58.9 | 56.8 | 59.0 | 58.7 | 58.7 | 61.1 | 61.2 | top |  |
| 17 | Frostwolf Advisor's Cloak (19085) | 59.7 |  |  |  | 59.7 | 57.9 | 59.8 | 57.2 | 57.6 | 58.4 | 58.4 | top |  |
| 18 | Shifting Cloak (18511) | 56.3 |  |  |  | 56.3 | 58.2 | 56.1 | 45.3 | 40.3 | 32.5 | 29.5 | top, guide |  |
| 19 | Hide of the Wild (18510) | 57.4 |  |  |  | 57.4 | 55.9 | 57.5 | 55.6 | 56.1 | 56.8 | 56.8 | top |  |
| 20 | Shroud of Bygone Thrones (278514) | 56.1 |  |  |  | 56.1 | 55.7 | 56.1 | 49.4 | 48.9 | 47.5 | 46.3 | top |  |
| 21 | Phantom Commander Cloak (278259) | 55.6 |  |  |  | 55.6 | 55.5 | 55.7 | 47.0 | 44.8 | 43.8 | 41.7 | top |  |
| 22 | Fel Cape (279269) | 54.9 |  |  |  | 54.9 | 54.6 | 54.8 | 51.6 | 52.8 | 52.1 | 51.9 | top, guide |  |
| 23 | High Councillor's Cloak of Magic (10138, suffix 990225) | 52.6 |  |  |  | 52.6 | 50.7 | 52.7 | 52.3 | 52.3 | 54.5 | 54.6 | top |  |
| 24 | Mighty Cloak of Magic (10148, suffix 990225) | 52.6 |  |  |  | 52.6 | 50.7 | 52.7 | 52.3 | 52.3 | 54.5 | 54.6 | top |  |
| 25 | Mercurial Cloak of Magic (10159, suffix 990225) | 52.6 |  |  |  | 52.6 | 50.7 | 52.7 | 52.3 | 52.3 | 54.5 | 54.6 | top |  |
| 26 | Eternal Cloak of Magic (14331, suffix 990225) | 52.6 |  |  |  | 52.6 | 50.7 | 52.7 | 52.3 | 52.3 | 54.5 | 54.6 | top |  |
| 27 | Triumphant Cloak of Magic (15681, suffix 990225) | 52.6 |  |  |  | 52.6 | 50.7 | 52.7 | 52.3 | 52.3 | 54.5 | 54.6 | top |  |
| 28 | Elegant Cloak of Magic (10212, suffix 990225) | 52.5 |  |  |  | 52.5 | 50.7 | 52.6 | 52.3 | 52.3 | 54.5 | 54.5 | top |  |
| 29 | Nightshade Cloak of Magic (10224, suffix 990225) | 52.5 |  |  |  | 52.5 | 50.7 | 52.6 | 52.3 | 52.3 | 54.5 | 54.5 | top |  |
| 31 | Spritecaster Cape (11623) | 52.8 |  |  |  | 52.8 | 51.2 | 52.8 | 51.7 | 51.9 | 53.1 | 53.1 | top |  |
| 33 | Chromatic Cloak (18509) | 52.7 |  |  |  | 52.7 | 52.9 | 52.7 | 49.2 | 50.9 | 50.6 | 50.7 | top |  |
| 45 | Cloak of the Tidemistress (276737) | 25.9 |  |  |  | 25.9 | 50.4 | 26.3 | 22.1 | 22.6 | 21.7 | 21.9 | guide |  |
| 78 | Redoubt Cloak (18495) | 33.2 |  |  |  | 33.2 | 33.8 | 33.3 | 25.6 | 22.5 | 14.4 | 13.1 | guide |  |
| 79 | Horseman's Unyielding Shroud (284100) | 32.1 |  |  |  | 32.1 | 31.4 | 32.2 | 29.2 | 29.6 | 29.0 | 29.0 | unvalued: set not in the sim |  |
| 88 | Bloodmoon Cloak (12967) | 28.4 |  |  |  | 28.4 | 28.5 | 28.4 | 22.7 | 21.8 | 17.3 | 16.7 | guide |  |

## chest (56 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Breastplate (280928) | 238.7 |  |  | 10.1 | 248.7 | 259.4 | 249.9 | 240.0 | 239.9 | 234.4 | 235.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled | yes |
| 2 | Soulforge Chestguards (226992) | 213.3 |  |  | 19.6 | 232.8 | 242.3 | 233.8 | 219.1 | 216.9 | 205.9 | 205.7 | top, current |  |
| 3 | Convergence Plate (278500) | 210.1 |  |  |  | 210.1 | 207.8 | 210.6 | 192.3 | 191.3 | 194.2 | 193.7 | top |  |
| 4 | Scarletfang Vest (278935) | 105.9 |  |  |  | 105.9 | 205.4 | 107.5 | 91.2 | 88.0 | 86.4 | 84.2 | top |  |
| 5 | Justice Chestguard (280941) | 174.4 |  |  | 22.9 | 197.4 | 196.4 | 197.7 | 171.9 | 169.2 | 137.8 | 134.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Soulforge Breastplate (226973) | 173.8 |  |  | 19.6 | 193.4 | 191.6 | 193.6 | 183.3 | 184.0 | 187.3 | 187.7 | top |  |
| 7 | Robes of Dark Summons (280057) | 104.8 |  |  |  | 104.8 | 190.6 | 106.2 | 100.5 | 101.5 | 103.8 | 104.4 | top |  |
| 8 | Dawn Armor (252483) | 133.4 |  |  |  | 133.4 | 182.9 | 134.2 | 117.8 | 114.8 | 114.2 | 110.8 | top |  |
| 9 | Breastplate of Bloodthirst (12757) | 128.9 |  |  |  | 128.9 | 177.2 | 129.8 | 112.0 | 109.9 | 108.3 | 105.7 | top |  |
| 10 | Furbolg Rib Protector (280084) | 95.9 |  |  |  | 95.9 | 169.9 | 97.2 | 81.1 | 79.7 | 78.5 | 77.2 | top |  |
| 11 | Grovekeeper Vest (281000) | 105.5 |  |  |  | 105.5 | 162.8 | 106.5 | 99.4 | 100.5 | 101.1 | 101.5 | top, unvalued: set not in the sim |  |
| 12 | Chain of the Dark Elder (278314) | 162.2 |  |  |  | 162.2 | 159.8 | 162.5 | 151.3 | 149.2 | 152.6 | 151.1 | top |  |
| 13 | Tunic of the Restless (278449) | 112.3 |  |  |  | 112.3 | 161.4 | 113.2 | 94.3 | 92.3 | 89.2 | 86.6 | top |  |
| 14 | Wildfang Chainmail (278544) | 110.7 |  |  |  | 110.7 | 160.7 | 111.6 | 93.4 | 92.0 | 89.1 | 87.4 | top |  |
| 15 | Warplate of Burden (278452) | 159.4 |  |  |  | 159.4 | 159.3 | 159.7 | 144.5 | 142.3 | 145.5 | 144.0 | top |  |
| 16 | Dynastic Breastplate (279486) | 157.3 |  |  |  | 157.3 | 156.8 | 157.5 | 144.5 | 145.6 | 147.3 | 147.5 | top |  |
| 17 | Breastplate of the Drowned Moon (278931) | 156.5 |  |  |  | 156.5 | 154.1 | 156.7 | 148.2 | 149.3 | 150.8 | 151.0 | top |  |
| 18 | Justice Tunic (280934) | 142.0 |  |  | 7.1 | 149.0 | 148.9 | 149.2 | 137.7 | 138.4 | 139.4 | 139.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Breastplate of the Chromatic Flight (12895) | 148.4 |  |  |  | 148.4 | 149.0 | 148.8 | 124.9 | 121.1 | 114.6 | 112.7 | top, guide |  |
| 20 | Cuirass of the Broken Oath (278275) | 144.5 |  |  |  | 144.5 | 145.2 | 144.7 | 126.3 | 125.0 | 122.1 | 119.6 | top |  |
| 21 | Hyperion Armor of Magic (10384, suffix 990589) | 144.7 |  |  |  | 144.7 | 141.7 | 145.2 | 138.1 | 137.4 | 143.2 | 143.9 | top |  |
| 22 | Exalted Harness of Magic (14975, suffix 990589) | 144.7 |  |  |  | 144.7 | 141.7 | 145.2 | 138.1 | 137.4 | 143.2 | 143.9 | top |  |
| 23 | Savage Gladiator Chain (11726) | 143.8 |  |  |  | 143.8 | 143.2 | 143.8 | 131.8 | 131.6 | 132.0 | 130.6 | top, unvalued: set not in the sim |  |
| 24 | Scales of the Devourer (282027) | 143.2 |  |  |  | 143.2 | 141.0 | 143.6 | 130.8 | 129.8 | 131.1 | 129.9 | top |  |
| 25 | Commander's Armor of Magic (10378, suffix 990558) | 140.5 |  |  |  | 140.5 | 137.6 | 140.9 | 134.1 | 133.4 | 139.0 | 139.6 | top |  |
| 26 | Onyxia Scale Breastplate (15141) | 140.3 |  |  |  | 140.3 | 140.8 | 140.5 | 125.5 | 125.4 | 125.2 | 124.1 | top |  |
| 27 | Vest of the Lightless Sky (278509) | 140.1 |  |  |  | 140.1 | 139.0 | 140.2 | 127.6 | 127.1 | 126.5 | 124.5 | top |  |
| 28 | Blightbark Hauberk (278251) | 138.9 |  |  |  | 138.9 | 136.0 | 139.2 | 129.8 | 130.3 | 132.4 | 132.7 | top |  |
| 30 | Heroic Armor of Magic (14931, suffix 990568) | 136.8 |  |  |  | 136.8 | 134.0 | 137.2 | 130.4 | 129.8 | 135.2 | 135.9 | top |  |
| 31 | Shadowcraft Tunic (16721) | 89.8 |  |  | 7.4 | 97.2 | 136.7 | 97.9 | 82.8 | 80.8 | 78.7 | 76.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Glorious Breastplate of Magic (14966, suffix 990568) | 136.2 |  |  |  | 136.2 | 133.4 | 136.6 | 130.0 | 129.3 | 134.8 | 135.4 | top |  |
| 33 | Vest of Elements (16666) | 113.8 |  |  | 21.8 | 135.6 | 134.0 | 135.8 | 129.6 | 129.9 | 131.2 | 131.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Blessed Plate Chest (250594) | 111.4 |  |  | 21.5 | 133.0 | 131.3 | 133.3 | 125.2 | 124.8 | 128.3 | 128.8 | set partner |  |
| 35 | Enriched Thorium Breastplate (250595) | 129.9 |  |  |  | 129.9 | 129.8 | 130.2 | 112.3 | 107.8 | 100.0 | 98.9 | guide |  |
| 37 | Masterwork Breastplate of Magic (10266, suffix 990589) | 128.1 |  |  |  | 128.1 | 124.7 | 128.5 | 124.6 | 124.3 | 129.5 | 129.9 | top |  |
| 42 | Soulforge Embrace (226984) | 108.8 |  |  | 19.6 | 128.4 | 128.1 | 128.7 | 116.5 | 116.8 | 116.9 | 117.4 | set partner |  |
| 43 | Energized Chestplate (18312) | 126.7 |  |  |  | 126.7 | 125.2 | 127.0 | 116.2 | 116.4 | 118.1 | 118.6 | guide |  |
| 52 | Lightforge Breastplate (16726) | 100.0 |  |  | 21.1 | 121.1 | 121.6 | 121.3 | 110.1 | 110.6 | 110.5 | 111.0 | guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Breastplate of Valor (16730) | 109.6 |  |  | 8.6 | 118.1 | 118.2 | 118.5 | 102.5 | 101.6 | 101.1 | 100.6 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Ornate Adamantium Breastplate (15413) | 104.8 |  |  |  | 104.8 | 106.4 | 105.1 | 85.5 | 80.1 | 70.7 | 69.6 | guide |  |
| 95 | Beaststalker's Tunic (16674) | 98.5 |  |  | 7.4 | 105.9 | 106.2 | 106.1 | 91.2 | 89.4 | 87.4 | 85.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Grovekeeper Leathers (280994) | 105.6 |  |  |  | 105.6 | 105.0 | 105.8 | 92.5 | 91.3 | 89.2 | 87.2 | unvalued: set not in the sim |  |
| 101 | Grovekeeper Armor (280988) | 103.9 |  |  |  | 103.9 | 103.8 | 104.0 | 87.8 | 83.4 | 74.0 | 71.4 | unvalued: set not in the sim |  |
| 102 | Enchanted Thorium Breastplate (12618) | 103.0 |  |  |  | 103.0 | 104.0 | 103.2 | 85.0 | 80.5 | 71.6 | 70.5 | guide |  |
| 123 | Deathbone Chestplate (14624) | 90.2 |  |  | 4.9 | 95.2 | 98.0 | 95.3 | 74.6 | 65.7 | 48.8 | 46.4 | guide |  |
| 141 | Stormshroud Armor (15056) | 82.9 |  |  | 8.1 | 91.0 | 93.2 | 90.6 | 87.4 | 84.9 | 80.5 | 79.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 146 | Imperial Plate Chest (12422) | 78.2 |  |  | 13.4 | 91.6 | 91.4 | 91.8 | 81.9 | 81.8 | 82.7 | 83.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 148 | The Postmaster's Tunic (13388) | 79.3 |  |  | 11.9 | 91.2 | 89.5 | 91.3 | 88.2 | 89.0 | 89.3 | 89.4 | set partner |  |
| 160 | Defias Enforcer's Chest (287020) | 87.7 |  |  |  | 87.7 | 87.2 | 87.9 | 76.0 | 74.0 | 73.0 | 70.8 | unvalued: set not in the sim |  |
| 173 | Magister's Robes (16688) | 56.7 |  |  | 21.1 | 77.8 | 77.0 | 77.8 | 75.6 | 76.3 | 75.9 | 76.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Bloodmail Hauberk (14611) | 62.1 |  |  | 13.4 | 75.5 | 77.7 | 75.3 | 66.2 | 62.8 | 56.2 | 55.3 | set partner |  |
| 196 | Wildheart Vest (16706) | 40.9 |  |  | 26.2 | 67.1 | 67.3 | 67.2 | 63.0 | 63.6 | 62.3 | 62.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Devout Robe (16690) | 45.3 |  |  | 21.1 | 66.4 | 66.1 | 66.4 | 63.3 | 64.1 | 62.9 | 62.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Dreadmist Robe (16700) | 33.3 |  |  | 21.1 | 54.3 | 55.1 | 54.3 | 50.0 | 50.8 | 47.7 | 47.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 255 | Dragonscale Breastplate (8367) | 36.3 |  |  |  | 36.3 | 36.9 | 36.5 | 29.3 | 30.1 | 29.6 | 30.1 | unvalued: unmodelled use |  |
| 296 | Twilight Cultist Robe (20407) | 4.8 |  |  |  | 4.8 | 4.9 | 4.8 | 3.9 | 3.8 | 3.9 | 4.0 | unvalued: set not in the sim |  |

## wrist (49 of 1963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 123.4 |  |  |  | 123.4 | 166.1 | 124.3 | 112.7 | 110.5 | 107.9 | 107.6 | top | yes |
| 2 | Astral Bindings (278300) | 109.2 |  |  |  | 109.2 | 116.4 | 109.7 | 102.9 | 100.3 | 88.9 | 88.0 | top |  |
| 3 | Vambraces of Echoing Stone (279494) | 110.2 |  |  |  | 110.2 | 108.7 | 110.2 | 106.5 | 107.5 | 109.1 | 109.2 | top |  |
| 4 | Dreamsap Wristguards (278542) | 61.8 |  |  |  | 61.8 | 109.8 | 62.5 | 59.3 | 59.9 | 61.0 | 61.3 | top |  |
| 5 | Battleborn Armbraces (12936) | 60.0 |  |  |  | 60.0 | 109.6 | 60.7 | 56.7 | 57.3 | 59.0 | 59.5 | top |  |
| 6 | Spike Crested Bracers (280061) | 47.7 |  |  |  | 47.7 | 91.8 | 48.4 | 42.2 | 42.5 | 43.0 | 43.4 | top, guide |  |
| 7 | Slashclaw Bracers (13211) | 42.4 |  |  |  | 42.4 | 91.7 | 43.2 | 36.3 | 35.9 | 35.6 | 35.3 | top |  |
| 8 | Soulforge Bracers (226970) | 70.7 |  |  | 19.6 | 90.3 | 89.3 | 90.5 | 85.3 | 85.5 | 86.6 | 86.8 | top, guide |  |
| 9 | Stormroot Bindings (278213) | 89.0 |  |  |  | 89.0 | 86.7 | 89.2 | 85.3 | 85.5 | 87.7 | 87.8 | top |  |
| 10 | Gargantuan Wristguards (280010) | 48.8 |  |  |  | 48.8 | 87.9 | 49.4 | 43.0 | 43.3 | 43.6 | 44.0 | top, guide |  |
| 11 | Bearclaw Bracers (278322) | 85.9 |  |  |  | 85.9 | 85.5 | 85.9 | 80.0 | 80.8 | 81.7 | 81.8 | top |  |
| 12 | Blackmist Armguards (12966) | 36.0 |  |  |  | 36.0 | 84.8 | 36.8 | 32.2 | 32.9 | 32.5 | 32.8 | top, guide |  |
| 13 | Time-Forgotten Bindings (287041) | 34.5 |  |  |  | 34.5 | 83.7 | 35.3 | 29.7 | 30.3 | 29.8 | 30.1 | top |  |
| 14 | Dryad's Wrist Bindings (19595) | 82.1 |  |  |  | 82.1 | 79.6 | 82.2 | 80.4 | 80.9 | 82.7 | 82.7 | top, current |  |
| 15 | Soulforge Wristguards (226985) | 62.4 |  |  | 19.6 | 81.9 | 81.9 | 82.1 | 73.8 | 72.6 | 69.2 | 68.9 | top, guide |  |
| 16 | Black Court Bindings (279047) | 31.6 |  |  |  | 31.6 | 80.1 | 32.4 | 28.7 | 29.2 | 29.0 | 29.4 | top |  |
| 17 | Dryad's Wrist Bindings (19596) | 74.0 |  |  |  | 74.0 | 71.7 | 74.1 | 72.5 | 72.9 | 74.7 | 74.7 | top |  |
| 18 | Berserker Bracers (19578) | 74.3 |  |  |  | 74.3 | 73.8 | 74.5 | 65.8 | 65.0 | 65.5 | 64.9 | top |  |
| 19 | Bindings of Elements (16671) | 36.8 |  |  | 21.8 | 58.6 | 73.1 | 58.9 | 55.6 | 55.9 | 55.9 | 56.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Hyperion Vambraces of Magic (10391, suffix 990410) | 71.9 |  |  |  | 71.9 | 70.2 | 72.1 | 69.3 | 69.0 | 71.9 | 72.2 | top |  |
| 21 | Blackmaw Bindings (287030) | 70.9 |  |  |  | 70.9 | 70.1 | 71.1 | 64.2 | 62.7 | 63.5 | 62.3 | top |  |
| 22 | Lightforge Bracers (16722) | 49.6 |  |  | 21.1 | 70.7 | 70.7 | 70.8 | 64.1 | 63.8 | 63.3 | 63.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Vigorsteel Vambraces (13951) | 55.6 |  |  |  | 55.6 | 70.5 | 55.9 | 46.3 | 46.0 | 44.7 | 44.2 | guide |  |
| 24 | Vambraces of Bound Spirit (278445) | 68.8 |  |  |  | 68.8 | 70.2 | 68.8 | 57.1 | 52.4 | 43.6 | 42.0 | top |  |
| 25 | Kindred Bands (278499) | 69.6 |  |  |  | 69.6 | 70.1 | 69.7 | 58.2 | 56.7 | 54.2 | 52.5 | top |  |
| 26 | Blessed Plate Bracers (250590) | 48.3 |  |  | 21.5 | 69.8 | 69.1 | 69.9 | 66.1 | 66.0 | 67.2 | 67.4 | top, guide |  |
| 27 | Forest Stalker's Bracers (19587) | 69.6 |  |  |  | 69.6 | 69.1 | 69.7 | 60.3 | 58.6 | 57.7 | 55.8 | top |  |
| 28 | Justicar's Wristguards (250585) | 69.0 |  |  |  | 69.0 | 67.6 | 69.2 | 65.1 | 65.1 | 66.8 | 67.0 | top |  |
| 29 | Snowdrift Bindings (278321) | 69.1 |  |  |  | 69.1 | 68.6 | 69.1 | 64.0 | 64.9 | 64.2 | 64.2 | top |  |
| 30 | Vambraces of the Sadist (13400) | 68.1 |  |  |  | 68.1 | 68.0 | 68.1 | 63.9 | 64.5 | 65.5 | 65.6 | top |  |
| 31 | Soulforge Bindings (226977) | 47.5 |  |  | 19.6 | 67.1 | 67.0 | 67.2 | 62.4 | 62.4 | 62.7 | 62.9 | set partner |  |
| 32 | Masterwork Bracers of Magic (10265, suffix 990410) | 65.5 |  |  |  | 65.5 | 63.6 | 65.6 | 64.0 | 63.9 | 66.6 | 66.7 | top |  |
| 33 | Triumphant Bracers of Magic (15679, suffix 990410) | 65.3 |  |  |  | 65.3 | 63.4 | 65.5 | 63.9 | 63.8 | 66.5 | 66.6 | top |  |
| 34 | Mercurial Bracers of Magic (10156, suffix 990410) | 65.2 |  |  |  | 65.2 | 63.3 | 65.4 | 63.8 | 63.7 | 66.4 | 66.5 | top |  |
| 35 | Commander's Vambraces of Magic (10377, suffix 990225) | 65.4 |  |  |  | 65.4 | 63.9 | 65.5 | 62.8 | 62.5 | 65.1 | 65.4 | top |  |
| 36 | Exalted Armsplints of Magic (14983, suffix 990225) | 65.4 |  |  |  | 65.4 | 63.9 | 65.5 | 62.8 | 62.5 | 65.1 | 65.4 | top |  |
| 37 | Emerald Vambraces of Magic (10282, suffix 990225) | 64.7 |  |  |  | 64.7 | 63.2 | 64.9 | 62.2 | 62.0 | 64.6 | 64.8 | top |  |
| 41 | Warder's Wristguards (250583) | 63.8 |  |  |  | 63.8 | 64.0 | 63.9 | 54.2 | 50.2 | 42.9 | 41.7 | guide |  |
| 55 | Bracers of Valor (16735) | 51.7 |  |  | 8.6 | 60.3 | 60.3 | 60.4 | 52.3 | 51.2 | 48.8 | 48.3 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Beaststalker's Bindings (16681) | 50.9 |  |  | 7.4 | 58.3 | 58.4 | 58.4 | 49.6 | 48.2 | 46.9 | 45.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Black Steel Bindings (22205) | 55.7 |  |  |  | 55.7 | 55.5 | 55.9 | 48.3 | 47.7 | 47.6 | 47.0 | guide |  |
| 81 | Shadowcraft Bracers (16710) | 44.9 |  |  | 7.4 | 52.3 | 52.4 | 52.5 | 44.7 | 43.4 | 42.0 | 40.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Bracers (16703) | 30.8 |  |  | 21.1 | 51.9 | 51.5 | 51.9 | 49.8 | 50.3 | 49.6 | 49.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Imperial Plate Bracers (12425) | 34.8 |  |  | 13.4 | 48.2 | 48.0 | 48.3 | 44.1 | 44.1 | 44.5 | 44.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 103 | Wildheart Bracers (16714) | 21.7 |  |  | 26.2 | 47.9 | 47.8 | 47.9 | 47.4 | 47.6 | 47.8 | 47.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Gordok Bracers of Power (18533) | 47.6 |  |  |  | 47.6 | 47.1 | 47.7 | 43.1 | 43.0 | 44.2 | 44.3 | guide |  |
| 117 | Devout Bracers (16697) | 23.8 |  |  | 21.1 | 44.9 | 44.6 | 44.9 | 43.3 | 43.7 | 43.2 | 43.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Iron-Wrought Cuffs (287023) | 39.0 |  |  |  | 39.0 | 40.2 | 39.1 | 29.9 | 25.7 | 17.8 | 16.6 | guide |  |
| 151 | Magister's Bindings (16683) | 11.9 |  |  | 21.1 | 32.9 | 33.5 | 32.9 | 31.7 | 32.0 | 30.6 | 30.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (50 of 2326 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 87.8 | 119.2 |  |  | 206.9 | 254.2 | 207.8 | 202.8 | 203.1 | 205.7 | 206.2 | top, current | yes |
| 2 | Justice Gauntlets (280925) | 118.7 |  |  | 10.1 | 128.7 | 176.3 | 129.6 | 120.4 | 120.9 | 123.0 | 123.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Force Imbued Gauntlets (18383) | 58.5 | 112.2 |  |  | 170.7 | 172.0 | 170.8 | 158.3 | 154.6 | 147.5 | 146.7 | top, guide |  |
| 4 | Thunderwake Handguards (278510) | 111.2 |  |  |  | 111.2 | 158.3 | 112.0 | 104.6 | 105.5 | 106.8 | 107.2 | top |  |
| 5 | Justice Gauntlets (273909) | 108.7 |  |  |  | 108.7 | 151.5 | 109.5 | 101.2 | 101.6 | 103.6 | 104.1 | top |  |
| 6 | Fiery Plate Gauntlets (12631) | 27.7 | 120.9 |  |  | 148.6 | 149.4 | 148.8 | 143.0 | 143.2 | 143.8 | 144.4 | top |  |
| 7 | Justice Handguards (280938) | 124.3 |  |  | 22.9 | 147.2 | 146.2 | 147.5 | 135.8 | 133.5 | 129.9 | 129.4 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Grovekeeper Gauntlets (280991) | 134.2 |  |  |  | 134.2 | 142.1 | 134.8 | 126.3 | 122.6 | 109.4 | 108.0 | top, unvalued: set not in the sim |  |
| 9 | Voone's Vice Grips (13963) | 65.1 |  |  |  | 65.1 | 138.8 | 66.2 | 55.6 | 55.4 | 54.5 | 54.2 | top |  |
| 10 | Great-Horn Gauntlets (278537) | 89.6 |  |  |  | 89.6 | 138.0 | 90.4 | 79.9 | 80.4 | 81.2 | 81.8 | top |  |
| 11 | Huntmaster's Gauntlets (278277) | 134.5 |  |  |  | 134.5 | 132.8 | 134.8 | 123.2 | 122.4 | 124.0 | 123.3 | top |  |
| 12 | Soulforge Gauntlets (226975) | 109.6 |  |  | 19.6 | 129.2 | 128.4 | 129.3 | 123.6 | 124.3 | 126.2 | 126.4 | top, guide |  |
| 13 | Suffocating Gauntlets (278418) | 125.0 |  |  |  | 125.0 | 124.2 | 125.2 | 102.9 | 100.1 | 68.4 | 64.7 | top |  |
| 14 | Gloves of Bitter Service (278464) | 72.8 |  |  |  | 72.8 | 122.0 | 73.5 | 63.0 | 59.0 | 50.9 | 49.6 | top |  |
| 15 | Soulforge Handguards (226990) | 98.7 |  |  | 19.6 | 118.3 | 119.3 | 118.3 | 106.0 | 100.7 | 91.9 | 90.3 | top, guide |  |
| 16 | Justice Handguards (273917) | 114.6 |  |  |  | 114.6 | 113.7 | 114.9 | 103.7 | 101.5 | 97.6 | 97.1 | top |  |
| 17 | Venomclasp Gauntlets (278938) | 114.0 |  |  |  | 114.0 | 113.2 | 114.2 | 105.8 | 106.6 | 107.8 | 108.1 | top |  |
| 18 | Gauntlets of Elements (16672) | 46.6 |  |  | 21.8 | 68.4 | 112.5 | 69.1 | 64.9 | 65.2 | 66.0 | 66.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Compound Gloves (287018) | 64.7 |  |  |  | 64.7 | 112.4 | 65.5 | 60.9 | 61.8 | 62.2 | 62.5 | top |  |
| 20 | Heartflame Gauntlets (280028) | 112.2 |  |  |  | 112.2 | 111.3 | 112.2 | 108.3 | 108.7 | 111.9 | 112.2 | top |  |
| 21 | Longwatch Handguards (278205) | 108.2 |  |  |  | 108.2 | 109.0 | 108.3 | 96.1 | 93.9 | 93.1 | 90.5 | top |  |
| 22 | Justicar's Gloves (250555) | 106.4 |  |  |  | 106.4 | 104.1 | 106.7 | 100.5 | 100.5 | 103.3 | 103.6 | top |  |
| 23 | Stormshroud Gloves (21278) | 49.1 |  |  | 8.1 | 57.1 | 106.4 | 57.7 | 55.9 | 56.6 | 58.0 | 58.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 25 | Raider Gauntlets (272095) | 104.2 |  |  |  | 104.2 | 103.4 | 104.4 | 92.3 | 91.2 | 92.0 | 91.1 | top |  |
| 26 | Starbreaker Gauntlets (278496) | 102.9 |  |  |  | 102.9 | 101.9 | 103.0 | 96.5 | 97.5 | 98.6 | 98.6 | top |  |
| 27 | Sandworm Skin Gloves (20716) | 98.2 |  |  |  | 98.2 | 95.1 | 98.4 | 96.4 | 96.8 | 99.5 | 99.5 | top |  |
| 28 | Dreadmist Wraps (16705) | 29.0 |  |  | 21.1 | 50.1 | 99.3 | 50.8 | 46.7 | 47.5 | 46.4 | 46.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Grovekeeper Grips (281003) | 97.3 |  |  |  | 97.3 | 95.0 | 97.4 | 93.3 | 94.1 | 94.9 | 95.0 | top, unvalued: set not in the sim |  |
| 32 | Warder's Gloves (250553) | 95.7 |  |  |  | 95.7 | 95.9 | 95.9 | 82.0 | 76.4 | 66.5 | 64.9 | guide |  |
| 34 | Hyperion Gauntlets of Magic (10386, suffix 990454) | 94.9 |  |  |  | 94.9 | 92.8 | 95.2 | 91.0 | 90.6 | 94.4 | 94.8 | top |  |
| 36 | Exalted Gauntlets of Magic (14976, suffix 990454) | 94.6 |  |  |  | 94.6 | 92.4 | 94.8 | 90.7 | 90.3 | 94.1 | 94.5 | top |  |
| 37 | Commander's Gauntlets of Magic (10380, suffix 990454) | 94.2 |  |  |  | 94.2 | 92.1 | 94.5 | 90.4 | 90.0 | 93.8 | 94.2 | top |  |
| 38 | Stronghold Gauntlets (12639) | 92.4 |  |  |  | 92.4 | 94.3 | 92.4 | 81.6 | 78.7 | 73.0 | 71.9 | guide |  |
| 39 | Heavy Thorium Gauntlets (279264) | 93.4 |  |  |  | 93.4 | 94.3 | 93.6 | 78.4 | 72.1 | 61.7 | 59.9 | guide |  |
| 48 | Blessed Plate Gauntlet (250588) | 66.8 |  |  | 21.5 | 88.3 | 87.4 | 88.5 | 82.2 | 82.3 | 83.2 | 83.4 | set partner |  |
| 54 | Bloodmail Gauntlets (14615) | 73.6 |  |  | 13.4 | 87.0 | 86.8 | 86.9 | 83.2 | 84.0 | 84.6 | 84.6 | set partner |  |
| 60 | Justice Gloves (280931) | 78.1 |  |  | 7.1 | 85.2 | 85.1 | 85.3 | 77.3 | 77.6 | 77.2 | 77.6 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 70 | Soulforge Fists (226982) | 62.3 |  |  | 19.6 | 81.9 | 81.8 | 82.1 | 75.8 | 75.8 | 76.3 | 76.6 | set partner |  |
| 78 | Gauntlets of Valor (16737) | 70.9 |  |  | 8.6 | 79.5 | 79.6 | 79.7 | 69.8 | 67.4 | 64.4 | 63.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Lightforge Gauntlets (16724) | 52.8 |  |  | 21.1 | 73.8 | 73.8 | 74.0 | 67.9 | 67.9 | 68.6 | 68.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Sentinel's Gloves (250552) | 72.6 |  |  |  | 72.6 | 73.7 | 72.7 | 58.8 | 53.2 | 42.6 | 40.9 | guide |  |
| 107 | Stonegrip Gauntlets (13072) | 70.3 |  |  |  | 70.3 | 71.4 | 70.5 | 57.2 | 52.0 | 42.5 | 41.1 | guide |  |
| 122 | Shadowcraft Gloves (16712) | 59.8 |  |  | 7.4 | 67.2 | 66.9 | 67.4 | 59.1 | 58.0 | 57.1 | 55.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Deathbone Gauntlets (14622) | 60.4 |  |  | 4.9 | 65.3 | 67.1 | 65.4 | 52.2 | 47.1 | 36.6 | 35.2 | guide |  |
| 134 | Beaststalker's Gloves (16676) | 56.4 |  |  | 7.4 | 63.8 | 64.3 | 64.0 | 54.5 | 53.4 | 51.6 | 50.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Imperial Plate Gauntlets (250589) | 50.4 |  |  | 13.4 | 63.8 | 63.5 | 63.9 | 57.7 | 57.7 | 58.1 | 58.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 151 | Magister's Gloves (16684) | 36.1 |  |  | 21.1 | 57.1 | 56.7 | 57.2 | 55.3 | 55.8 | 55.4 | 55.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Savage Gladiator Grips (11730) | 56.6 |  |  |  | 56.6 | 56.7 | 56.7 | 48.4 | 47.9 | 46.3 | 45.5 | unvalued: set not in the sim |  |
| 168 | Devout Gloves (16692) | 29.4 |  |  | 21.1 | 50.5 | 50.1 | 50.5 | 48.5 | 49.0 | 48.5 | 48.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Wildheart Gloves (16717) | 19.9 |  |  | 26.2 | 46.2 | 46.2 | 46.2 | 45.2 | 45.2 | 45.6 | 45.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (46 of 2160 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 136.8 |  |  |  | 136.8 | 184.4 | 137.8 | 124.1 | 121.6 | 117.9 | 117.5 | top | yes |
| 2 | Girdle of the Drowned (278424) | 117.3 |  |  |  | 117.3 | 164.8 | 118.2 | 109.9 | 110.4 | 112.8 | 113.4 | top |  |
| 3 | Waistband of Ala'ro (278320) | 109.5 |  |  |  | 109.5 | 156.7 | 110.4 | 103.3 | 104.3 | 105.4 | 105.9 | top |  |
| 4 | Soulforge Belt (226971) | 85.0 |  |  | 19.6 | 104.5 | 152.9 | 105.4 | 97.9 | 98.3 | 99.8 | 100.3 | top, guide |  |
| 5 | Winterhide Cinch (278616) | 131.8 |  |  |  | 131.8 | 138.6 | 132.4 | 125.2 | 124.4 | 118.5 | 117.3 | top |  |
| 6 | Shattering Star Girdle (278303) | 112.0 |  |  |  | 112.0 | 136.0 | 112.4 | 102.9 | 104.1 | 104.7 | 104.9 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 125.8 |  |  |  | 125.8 | 123.8 | 126.0 | 115.3 | 114.7 | 115.4 | 114.3 | top |  |
| 8 | Webwoven Sash (278659) | 72.7 |  |  |  | 72.7 | 120.2 | 73.5 | 68.7 | 69.6 | 70.2 | 70.5 | top |  |
| 9 | Brigam Girdle (13142) | 71.4 |  |  |  | 71.4 | 120.2 | 72.3 | 63.3 | 63.8 | 64.3 | 64.8 | top, guide |  |
| 10 | Lightforge Belt (16723) | 72.7 |  |  | 21.1 | 93.8 | 117.8 | 94.2 | 88.3 | 88.6 | 89.6 | 90.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Vindicator's Belt (272404) | 117.5 |  |  |  | 117.5 | 114.9 | 117.8 | 111.4 | 111.4 | 114.9 | 115.2 | top, guide |  |
| 12 | Wildkeeper's Cord (278204) | 43.1 |  |  |  | 43.1 | 117.1 | 44.1 | 37.9 | 38.9 | 37.5 | 38.0 | top |  |
| 13 | Marksman's Girdle (22232) | 66.8 |  |  |  | 66.8 | 116.4 | 67.6 | 56.4 | 54.3 | 54.0 | 52.4 | top |  |
| 14 | Belt of the Archmage (18405) | 112.4 |  |  |  | 112.4 | 110.3 | 112.4 | 110.8 | 112.1 | 113.8 | 113.7 | top |  |
| 15 | Ban'thok Sash (11662) | 62.7 |  |  |  | 62.7 | 110.5 | 63.5 | 60.1 | 60.9 | 61.5 | 61.9 | top |  |
| 16 | Redeemer's Waistcord (272405) | 110.2 |  |  |  | 110.2 | 109.4 | 110.3 | 101.6 | 102.7 | 103.0 | 103.1 | top |  |
| 17 | Soulforge Waistguard (226986) | 89.3 |  |  | 19.6 | 108.8 | 108.4 | 109.0 | 99.5 | 98.4 | 95.6 | 95.3 | top, current |  |
| 18 | Cord of Ancient Burden (278497) | 101.4 |  |  |  | 101.4 | 102.2 | 101.5 | 82.3 | 75.4 | 61.3 | 57.6 | top |  |
| 19 | Warder's Waistguard (250573) | 101.8 |  |  |  | 101.8 | 101.4 | 102.0 | 89.5 | 84.5 | 76.2 | 74.7 | top, guide |  |
| 20 | Grovemender's Cinch (278392) | 101.8 |  |  |  | 101.8 | 100.8 | 101.8 | 98.1 | 99.1 | 100.2 | 100.3 | top |  |
| 21 | Defiler's Plate Girdle (20204) | 89.0 |  |  | 11.9 | 101.0 | 100.5 | 101.0 | 95.4 | 96.0 | 97.7 | 97.8 | top |  |
| 22 | Rainbow Girdle (13384) | 100.5 |  |  |  | 100.5 | 99.0 | 100.7 | 92.0 | 91.2 | 92.7 | 92.2 | top |  |
| 23 | Defiler's Cloth Girdle (20163) | 94.5 |  |  | 3.6 | 98.1 | 96.7 | 98.1 | 95.9 | 96.7 | 98.6 | 98.5 | top |  |
| 24 | Justicar's Waistguard (250575) | 98.3 |  |  |  | 98.3 | 96.3 | 98.6 | 92.4 | 92.6 | 94.8 | 95.0 | top, guide |  |
| 25 | Moonsplitter Cord (278308) | 95.0 |  |  |  | 95.0 | 96.1 | 95.1 | 86.0 | 83.9 | 82.5 | 80.4 | top |  |
| 26 | Starcaller Cord (279489) | 95.1 |  |  |  | 95.1 | 93.9 | 95.3 | 89.9 | 90.4 | 90.3 | 90.6 | top |  |
| 27 | Barrage Girdle (18721) | 95.0 |  |  |  | 95.0 | 92.7 | 95.2 | 91.5 | 91.8 | 94.1 | 94.3 | top |  |
| 28 | Blessed Plate Belt (250592) | 72.7 |  |  | 21.5 | 94.2 | 92.8 | 94.4 | 89.9 | 89.7 | 92.1 | 92.4 | top |  |
| 29 | Soulforge Cord (226978) | 74.3 |  |  | 19.6 | 93.8 | 93.9 | 93.9 | 87.7 | 88.2 | 88.4 | 88.6 | set partner |  |
| 31 | Hyperion Girdle of Magic (10387, suffix 990454) | 92.3 |  |  |  | 92.3 | 90.2 | 92.6 | 88.9 | 88.6 | 92.3 | 92.6 | top |  |
| 32 | Exalted Girdle of Magic (14977, suffix 990454) | 92.0 |  |  |  | 92.0 | 89.8 | 92.2 | 88.6 | 88.3 | 92.0 | 92.3 | top |  |
| 36 | Belt of Valor (16736) | 79.0 |  |  | 8.6 | 87.5 | 87.9 | 87.7 | 75.3 | 71.5 | 65.9 | 64.4 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Bloodmail Belt (14614) | 67.5 |  |  | 13.4 | 80.9 | 80.7 | 81.0 | 72.3 | 71.4 | 70.5 | 69.4 | set partner |  |
| 74 | Officer's Waistguard (250571) | 74.7 |  |  |  | 74.7 | 74.4 | 74.9 | 65.0 | 64.1 | 63.9 | 63.1 | guide |  |
| 85 | Sentinel's Waistguard (250572) | 71.2 |  |  |  | 71.2 | 72.0 | 71.3 | 58.9 | 53.8 | 44.5 | 42.9 | guide |  |
| 106 | Shadowcraft Belt (16713) | 59.1 |  |  | 7.4 | 66.5 | 66.1 | 66.6 | 58.5 | 57.4 | 56.5 | 55.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Dreadmist Belt (16702) | 45.0 |  |  | 21.1 | 66.1 | 65.4 | 66.1 | 64.0 | 64.5 | 64.1 | 64.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Deathbone Girdle (14620) | 57.3 |  |  | 4.9 | 62.3 | 63.8 | 62.3 | 49.9 | 45.5 | 35.7 | 34.4 | guide |  |
| 126 | Imperial Plate Belt (12424) | 45.9 |  |  | 13.4 | 59.2 | 58.9 | 59.4 | 54.0 | 54.0 | 54.4 | 54.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 128 | Goregasher Support (275623) | 59.0 |  |  |  | 59.0 | 58.6 | 59.2 | 52.0 | 52.2 | 52.2 | 52.4 | guide |  |
| 129 | Beaststalker's Belt (16680) | 51.6 |  |  | 7.4 | 59.0 | 59.1 | 59.1 | 52.2 | 51.4 | 50.8 | 49.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Wildheart Belt (16716) | 30.7 |  |  | 26.2 | 57.0 | 56.9 | 57.0 | 54.5 | 55.0 | 54.0 | 54.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Magister's Belt (16685) | 34.7 |  |  | 21.1 | 55.8 | 55.6 | 55.8 | 54.6 | 55.0 | 54.4 | 54.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Cord of Elements (16673) | 33.5 |  |  | 21.8 | 55.2 | 55.7 | 55.3 | 52.4 | 52.5 | 51.9 | 52.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Clutchlord's Support (275626) | 54.9 |  |  |  | 54.9 | 54.7 | 55.0 | 47.0 | 47.3 | 46.5 | 46.7 | guide |  |
| 172 | Devout Belt (16696) | 22.2 |  |  | 21.1 | 43.2 | 43.3 | 43.2 | 42.3 | 42.7 | 42.1 | 42.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (57 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 126.8 |  |  |  | 126.8 | 224.5 | 128.3 | 119.8 | 120.2 | 125.2 | 126.1 | top |  |
| 2 | Justice Legguards (280940) | 134.6 |  |  | 22.9 | 157.5 | 221.8 | 158.6 | 140.9 | 138.1 | 131.5 | 131.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Outrider's Chain Leggings (22673) | 157.8 |  |  |  | 157.8 | 207.3 | 158.7 | 138.0 | 135.6 | 134.0 | 130.9 | top |  |
| 4 | Undertow Legplates (278932) | 200.6 |  |  |  | 200.6 | 197.9 | 200.7 | 194.6 | 195.0 | 202.0 | 202.4 | top | yes |
| 5 | Pristine Scorpid Leggings (252606) | 196.1 |  |  |  | 196.1 | 191.3 | 196.4 | 193.4 | 193.7 | 201.4 | 201.6 | top, current |  |
| 6 | Outrider's Plate Legguards (22651) | 149.8 |  |  |  | 149.8 | 198.1 | 150.6 | 137.4 | 138.5 | 140.4 | 140.9 | top |  |
| 7 | Overgrowth Leggings (279516) | 147.4 |  |  |  | 147.4 | 194.0 | 148.3 | 138.7 | 139.8 | 141.3 | 141.9 | top |  |
| 8 | Greatbear Legguards (278958) | 183.1 |  |  |  | 183.1 | 191.1 | 183.8 | 166.9 | 161.1 | 144.8 | 141.7 | top |  |
| 9 | Justice Legguards (273916) | 125.0 |  |  |  | 125.0 | 184.5 | 126.0 | 109.4 | 106.5 | 99.9 | 99.5 | top |  |
| 10 | Wildweave Pants (278389) | 124.5 |  |  |  | 124.5 | 171.2 | 125.4 | 119.0 | 120.9 | 121.9 | 122.5 | top |  |
| 11 | Ironfeather Leggings (252486) | 164.1 |  |  |  | 164.1 | 160.2 | 164.2 | 163.4 | 164.2 | 169.4 | 169.5 | top |  |
| 12 | Miststalker Leggings (278414) | 159.2 |  |  |  | 159.2 | 155.8 | 159.2 | 158.5 | 159.4 | 164.0 | 164.1 | top |  |
| 13 | Justice Leggings (280927) | 150.8 |  |  | 10.1 | 160.8 | 160.0 | 161.0 | 150.7 | 151.5 | 153.4 | 153.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 14 | Soulforge Legguards (226988) | 139.7 |  |  | 19.6 | 159.2 | 159.2 | 159.5 | 143.2 | 138.5 | 134.3 | 133.3 | top, guide |  |
| 15 | Legguards of the Last Stand (278267) | 158.4 |  |  |  | 158.4 | 158.3 | 158.7 | 135.4 | 131.2 | 108.5 | 105.8 | top |  |
| 16 | Handcrafted Mastersmith Leggings (13498) | 147.9 |  |  |  | 147.9 | 155.3 | 148.7 | 141.5 | 141.2 | 138.0 | 138.5 | top |  |
| 17 | Legplates of Vigilance (22328) | 98.3 |  |  |  | 98.3 | 149.6 | 99.1 | 77.8 | 70.4 | 55.6 | 53.7 | top, guide |  |
| 18 | Plaguehound Leggings (18736) | 94.1 |  |  |  | 94.1 | 143.3 | 95.0 | 79.2 | 76.7 | 74.8 | 72.2 | top |  |
| 19 | Talusguard Legplates (278920) | 142.1 |  |  |  | 142.1 | 142.0 | 142.4 | 119.3 | 115.1 | 94.7 | 92.2 | top |  |
| 20 | Justice Leggings (273908) | 142.0 |  |  |  | 142.0 | 141.2 | 142.1 | 132.5 | 133.4 | 135.1 | 135.3 | top |  |
| 21 | Azerothium Legplates (279265) | 141.1 |  |  |  | 141.1 | 140.6 | 141.5 | 122.1 | 120.6 | 120.0 | 118.6 | top, guide |  |
| 22 | Justice Legplates (280933) | 132.7 |  |  | 7.1 | 139.8 | 139.6 | 139.9 | 129.4 | 130.3 | 131.1 | 131.4 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Outrider's Leather Pants (22740) | 139.2 |  |  |  | 139.2 | 139.1 | 139.3 | 121.5 | 120.2 | 117.1 | 114.2 | top |  |
| 24 | Hyperion Legplates of Magic (10389, suffix 990558) | 136.3 |  |  |  | 136.3 | 133.3 | 136.7 | 130.7 | 130.1 | 135.6 | 136.1 | top |  |
| 25 | Exalted Legplates of Magic (14980, suffix 990558) | 135.8 |  |  |  | 135.8 | 132.8 | 136.2 | 130.3 | 129.7 | 135.2 | 135.7 | top |  |
| 26 | Soulforge Legplates (226972) | 115.4 |  |  | 19.6 | 134.9 | 133.9 | 135.2 | 125.3 | 125.5 | 127.0 | 127.4 | top |  |
| 27 | Commander's Leggings of Magic (10382, suffix 990568) | 132.3 |  |  |  | 132.3 | 129.3 | 132.7 | 126.8 | 126.2 | 131.5 | 132.1 | top |  |
| 28 | Heroic Legplates of Magic (14936, suffix 990568) | 131.8 |  |  |  | 131.8 | 128.8 | 132.2 | 126.4 | 125.8 | 131.1 | 131.6 | top |  |
| 32 | Dreadspun Legwraps (278934) | 127.8 |  |  |  | 127.8 | 125.2 | 127.9 | 123.7 | 125.1 | 126.7 | 126.6 | top |  |
| 33 | Magically Fortified Legguards (284261) | 127.5 |  |  |  | 127.5 | 126.7 | 127.9 | 112.4 | 109.7 | 104.6 | 104.0 | guide |  |
| 34 | Enriched Thorium Leggings (250596) | 126.6 |  |  |  | 126.6 | 126.4 | 126.9 | 109.7 | 105.3 | 97.2 | 96.1 | guide |  |
| 35 | Blessed Plate Leggings (250591) | 103.8 |  |  | 21.5 | 125.3 | 123.9 | 125.6 | 116.0 | 116.2 | 117.5 | 117.8 | set partner |  |
| 44 | Legplates of Valor (16732) | 112.2 |  |  | 8.6 | 120.8 | 120.3 | 121.1 | 108.4 | 106.6 | 112.3 | 111.7 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Lightforge Legplates (16728) | 96.5 |  |  | 21.1 | 117.5 | 117.6 | 117.8 | 105.6 | 104.7 | 104.9 | 104.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defias Enforcer's Legguards (276746) | 67.8 |  |  |  | 67.8 | 117.6 | 68.7 | 56.5 | 55.7 | 55.0 | 53.7 | unvalued: set not in the sim |  |
| 58 | Magister's Leggings (16687) | 51.0 |  |  | 21.1 | 72.0 | 115.7 | 72.7 | 68.7 | 69.6 | 69.2 | 69.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Grovekeeper Leggings (280989) | 113.4 |  |  |  | 113.4 | 113.2 | 113.5 | 96.4 | 91.4 | 82.2 | 79.1 | unvalued: set not in the sim |  |
| 82 | Soulforge Leggings (226980) | 87.9 |  |  | 19.6 | 107.5 | 107.5 | 107.7 | 98.1 | 98.2 | 98.6 | 99.1 | set partner |  |
| 83 | Grovekeeper Trousers (281001) | 106.7 |  |  |  | 106.7 | 104.5 | 106.8 | 101.3 | 102.3 | 102.5 | 102.6 | unvalued: set not in the sim |  |
| 88 | Legplates of the Eternal Guardian (11927) | 103.6 |  |  |  | 103.6 | 105.3 | 103.8 | 78.8 | 70.7 | 33.0 | 28.3 | guide |  |
| 96 | Enchanted Thorium Leggings (12619) | 100.3 |  |  |  | 100.3 | 100.8 | 100.5 | 85.0 | 80.9 | 73.8 | 72.8 | guide |  |
| 99 | Beaststalker's Pants (16678) | 91.1 |  |  | 7.4 | 98.5 | 99.0 | 98.7 | 84.5 | 81.9 | 80.5 | 78.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Bloodmail Legguards (14612) | 84.8 |  |  | 13.4 | 98.2 | 98.1 | 98.4 | 87.5 | 86.8 | 85.6 | 84.5 | set partner |  |
| 110 | Kilt of Elements (16668) | 74.5 |  |  | 21.8 | 96.2 | 95.7 | 96.4 | 91.9 | 92.0 | 92.8 | 93.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Grovekeeper Kilt (280995) | 96.2 |  |  |  | 96.2 | 95.5 | 96.3 | 85.0 | 84.4 | 82.4 | 80.8 | unvalued: set not in the sim |  |
| 119 | Savage Gladiator Leggings (11728) | 94.7 |  |  |  | 94.7 | 94.4 | 95.0 | 81.2 | 79.8 | 78.4 | 76.7 | unvalued: set not in the sim |  |
| 122 | Warmaster Legguards (12935) | 89.9 |  |  |  | 89.9 | 94.4 | 89.5 | 73.8 | 65.1 | 51.2 | 48.6 | guide |  |
| 123 | Wildheart Kilt (16719) | 67.6 |  |  | 26.2 | 93.9 | 92.7 | 93.9 | 89.9 | 90.5 | 90.7 | 90.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Stormshroud Pants (15057) | 81.4 |  |  | 8.1 | 89.5 | 91.6 | 89.0 | 86.1 | 83.6 | 79.2 | 77.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 128 | Deathbone Legguards (14623) | 83.1 |  |  | 4.9 | 88.0 | 90.3 | 88.1 | 70.1 | 63.6 | 49.8 | 47.9 | guide |  |
| 132 | Imperial Plate Leggings (12429) | 75.5 |  |  | 13.4 | 88.9 | 88.5 | 89.1 | 79.7 | 79.8 | 80.4 | 80.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 141 | Shadowcraft Pants (16709) | 79.6 |  |  | 7.4 | 87.0 | 87.1 | 87.2 | 73.5 | 71.4 | 68.9 | 66.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Wraithplate Leggings (18690) | 82.2 |  |  |  | 82.2 | 84.9 | 82.4 | 66.7 | 62.1 | 55.1 | 54.0 | guide |  |
| 149 | Dreadmist Leggings (16699) | 61.5 |  |  | 21.1 | 82.6 | 81.5 | 82.7 | 79.2 | 80.0 | 79.6 | 79.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Krol'dok Warplate Legplates (287013) | 73.7 |  |  |  | 73.7 | 74.5 | 73.8 | 60.3 | 56.3 | 48.3 | 47.2 | guide: set not in the sim |  |
| 168 | The Postmaster's Trousers (13389) | 61.8 |  |  | 11.9 | 73.6 | 72.5 | 73.7 | 70.9 | 71.6 | 71.4 | 71.5 | set partner |  |
| 180 | Devout Skirt (16694) | 45.5 |  |  | 21.1 | 66.6 | 66.0 | 66.6 | 63.8 | 64.4 | 63.8 | 63.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (53 of 2202 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 155.9 |  |  | 22.9 | 178.8 | 185.2 | 179.5 | 167.9 | 165.6 | 156.6 | 156.2 | top, guide: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Earthshaker Sabatons (278961) | 148.2 |  |  |  | 148.2 | 156.0 | 149.0 | 139.9 | 140.4 | 135.8 | 136.4 | top |  |
| 3 | Justice Sabatons (273919) | 144.2 |  |  |  | 144.2 | 149.7 | 144.8 | 133.8 | 131.5 | 123.3 | 122.8 | top |  |
| 4 | Justice Greaves (280926) | 139.3 |  |  | 10.1 | 149.4 | 147.9 | 149.5 | 142.5 | 143.0 | 146.1 | 146.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Summitrider Footpads (278274) | 53.1 |  |  |  | 53.1 | 141.6 | 54.3 | 46.5 | 47.9 | 46.2 | 46.8 | top |  |
| 6 | Boots of Emerald Lightning (278444) | 91.7 |  |  |  | 91.7 | 141.4 | 92.5 | 77.6 | 76.2 | 73.9 | 72.3 | top |  |
| 7 | Depleted Thorium Sabatons (279263) | 139.9 |  |  |  | 139.9 | 137.2 | 140.3 | 130.4 | 130.7 | 133.4 | 133.8 | top, guide |  |
| 8 | Grovekeeper Stompers (281002) | 82.2 |  |  |  | 82.2 | 129.9 | 82.9 | 77.5 | 78.4 | 78.8 | 79.1 | top, unvalued: set not in the sim |  |
| 9 | Bloodmail Boots (14616) | 66.3 |  |  | 13.4 | 79.7 | 128.8 | 80.5 | 71.8 | 71.4 | 71.2 | 70.8 | top |  |
| 10 | Justice Greaves (273911) | 126.9 |  |  |  | 126.9 | 125.7 | 127.0 | 120.5 | 121.1 | 123.8 | 124.1 | top |  |
| 11 | Broodweaver's Sabatons (279496) | 124.2 |  |  |  | 124.2 | 122.6 | 124.5 | 115.1 | 115.2 | 117.2 | 117.8 | top |  |
| 12 | Furbolg Berserker's Boots (287033) | 116.7 |  |  |  | 116.7 | 124.5 | 117.4 | 114.1 | 113.5 | 110.7 | 111.1 | top |  |
| 13 | Pulsewalker Boots (278919) | 121.0 |  |  |  | 121.0 | 121.3 | 121.2 | 106.4 | 104.9 | 103.3 | 100.9 | top |  |
| 14 | Soulforge Warboots (226974) | 101.0 |  |  | 19.6 | 120.6 | 119.5 | 120.8 | 113.3 | 113.3 | 115.1 | 115.5 | top, current |  |
| 15 | Greaves of Withering Despair (22240) | 70.4 |  |  |  | 70.4 | 118.6 | 71.2 | 65.8 | 66.3 | 67.2 | 67.7 | top |  |
| 16 | Windreaver Greaves (13967) | 68.2 |  |  |  | 68.2 | 117.8 | 69.0 | 57.7 | 55.7 | 55.3 | 53.9 | top |  |
| 17 | Grovekeeper Treads (280990) | 74.5 |  |  |  | 74.5 | 113.8 | 75.1 | 64.1 | 60.7 | 52.8 | 51.6 | top, unvalued: set not in the sim |  |
| 18 | Justice Treads (280932) | 105.5 |  |  | 7.1 | 112.5 | 112.6 | 112.6 | 104.5 | 105.2 | 105.9 | 106.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Stillwater Striders (278930) | 111.8 |  |  |  | 111.8 | 111.7 | 111.9 | 98.8 | 97.6 | 95.6 | 93.1 | top |  |
| 20 | Soulforge Sabatons (226991) | 91.7 |  |  | 19.6 | 111.2 | 111.2 | 111.4 | 99.2 | 98.3 | 94.4 | 94.2 | top, guide |  |
| 21 | Phasewalkers (278301) | 110.4 |  |  |  | 110.4 | 108.7 | 110.7 | 108.2 | 107.9 | 110.7 | 111.3 | top |  |
| 22 | Snowrunners (278656) | 103.9 |  |  |  | 103.9 | 101.9 | 104.1 | 98.0 | 98.5 | 99.7 | 99.9 | top |  |
| 23 | Exalted Sabatons of Magic (14978, suffix 990447) | 103.8 |  |  |  | 103.8 | 101.5 | 104.1 | 99.4 | 99.0 | 103.1 | 103.6 | top |  |
| 24 | Foreststalker Treads (278480) | 103.6 |  |  |  | 103.6 | 103.5 | 103.7 | 92.1 | 91.6 | 89.5 | 87.6 | top |  |
| 25 | Boots of Elements (16670) | 78.1 |  |  | 21.8 | 99.8 | 98.7 | 100.1 | 94.1 | 92.9 | 94.7 | 94.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Warder's Sabatons (250563) | 98.9 |  |  |  | 98.9 | 98.6 | 99.1 | 86.8 | 82.2 | 74.9 | 73.7 | top, guide |  |
| 27 | Rootbreaker Boots (278214) | 98.7 |  |  |  | 98.7 | 98.5 | 99.0 | 85.8 | 84.3 | 84.6 | 83.6 | top |  |
| 28 | Defiler's Plate Greaves (20208) | 85.7 |  |  | 11.9 | 97.6 | 97.5 | 97.9 | 85.9 | 84.6 | 84.7 | 83.8 | set partner |  |
| 29 | Hyperion Greaves of Magic (10385, suffix 990454) | 97.1 |  |  |  | 97.1 | 95.1 | 97.4 | 92.8 | 92.4 | 96.3 | 96.7 | top |  |
| 30 | Commander's Boots of Magic (10376, suffix 990454) | 96.4 |  |  |  | 96.4 | 94.3 | 96.7 | 92.2 | 91.8 | 95.6 | 96.1 | top |  |
| 34 | Masterwork Boots of Magic (10270, suffix 990447) | 92.7 |  |  |  | 92.7 | 90.2 | 93.0 | 90.4 | 90.2 | 94.0 | 94.2 | top |  |
| 35 | Triumphant Sabatons of Magic (15678, suffix 990447) | 92.7 |  |  |  | 92.7 | 90.2 | 93.0 | 90.4 | 90.2 | 94.0 | 94.2 | top |  |
| 43 | Shadowcraft Boots (16711) | 65.8 |  |  | 7.4 | 73.2 | 88.0 | 73.6 | 62.3 | 60.6 | 58.8 | 56.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Grovekeeper Sandals (280996) | 86.4 |  |  |  | 86.4 | 86.0 | 86.6 | 74.8 | 73.4 | 71.4 | 69.4 | unvalued: set not in the sim |  |
| 51 | Blessed Plate Boots (250587) | 64.8 |  |  | 21.5 | 86.3 | 85.4 | 86.5 | 81.2 | 81.1 | 82.8 | 83.1 | set partner |  |
| 53 | Soulforge Treads (226983) | 65.0 |  |  | 19.6 | 84.6 | 84.8 | 84.8 | 77.4 | 77.4 | 77.7 | 78.2 | set partner |  |
| 55 | Boots of Valor (16734) | 75.7 |  |  | 8.6 | 84.3 | 84.4 | 84.5 | 72.6 | 71.3 | 68.7 | 68.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Lightforge Boots (16725) | 61.5 |  |  | 21.1 | 82.6 | 82.4 | 82.7 | 74.3 | 74.5 | 74.4 | 74.7 | guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Master Cannoneer Boots (13381) | 82.2 |  |  |  | 82.2 | 81.5 | 82.4 | 69.1 | 69.7 | 56.9 | 55.8 | guide |  |
| 76 | Sapphiron's Scale Boots (13070) | 79.5 |  |  |  | 79.5 | 79.3 | 79.7 | 68.8 | 68.0 | 68.0 | 67.3 | guide |  |
| 78 | Entrenching Boots (22270) | 78.8 |  |  |  | 78.8 | 78.5 | 78.9 | 70.8 | 69.3 | 67.6 | 67.4 | guide |  |
| 79 | Beaststalker's Boots (16675) | 71.0 |  |  | 7.4 | 78.4 | 78.7 | 78.6 | 66.3 | 64.3 | 62.6 | 60.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Sandals (16704) | 52.7 |  |  | 21.1 | 73.8 | 72.7 | 73.8 | 70.0 | 70.8 | 70.1 | 70.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Savage Gladiator Greaves (11731) | 73.5 |  |  |  | 73.5 | 73.2 | 73.7 | 62.9 | 61.7 | 60.6 | 59.3 | unvalued: set not in the sim |  |
| 114 | Defiler's Cloth Boots (20159) | 67.0 |  |  | 3.6 | 70.6 | 69.4 | 70.7 | 66.0 | 66.6 | 66.6 | 66.6 | set partner |  |
| 125 | Imperial Plate Boots (12426) | 54.6 |  |  | 13.4 | 67.9 | 67.7 | 68.1 | 61.3 | 61.3 | 61.8 | 62.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 130 | Deathbone Sabatons (14621) | 59.7 |  |  | 4.9 | 64.6 | 66.5 | 64.6 | 51.6 | 46.4 | 36.1 | 34.7 | guide |  |
| 140 | Magister's Boots (16682) | 41.5 |  |  | 21.1 | 62.6 | 61.9 | 62.6 | 60.9 | 61.4 | 61.4 | 61.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | The Postmaster's Treads (13391) | 50.1 |  |  | 11.9 | 62.0 | 61.1 | 62.0 | 58.9 | 59.6 | 58.9 | 58.9 | set partner |  |
| 151 | Wildheart Boots (16715) | 32.4 |  |  | 26.2 | 58.7 | 58.5 | 58.7 | 55.6 | 56.0 | 55.4 | 55.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Devout Sandals (16691) | 27.8 |  |  | 21.1 | 48.9 | 48.6 | 48.9 | 46.7 | 47.1 | 46.5 | 46.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Defias Enforcer's Prowlers (287021) | 40.0 |  |  |  | 40.0 | 39.3 | 40.1 | 35.7 | 36.2 | 35.5 | 35.5 | unvalued: set not in the sim |  |
| 211 | Stormcloth Boots (10039) | 39.8 |  |  |  | 39.8 | 38.7 | 39.8 | 37.4 | 37.7 | 37.9 | 37.9 | unvalued: set not in the sim |  |

## finger (42 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ring of Violet Diamonds (278921) | 148.0 |  |  |  | 148.0 | 153.0 | 148.7 | 150.5 | 150.4 | 149.0 | 149.1 | top | yes |
| 2 | Gloomrunner's Ring (278426) | 57.6 |  |  |  | 57.6 | 131.1 | 58.7 | 49.6 | 49.3 | 47.9 | 46.9 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 73.2 |  |  |  | 73.2 | 130.2 | 74.1 | 69.8 | 70.8 | 71.6 | 71.9 | top |  |
| 4 | Band of the Better Half (284716) | 116.4 |  |  |  | 116.4 | 124.9 | 117.1 | 117.0 | 117.3 | 111.6 | 111.7 | top, unvalued: set not in the sim | yes |
| 5 | Warden's Signet of Vigilance (275984) | 103.9 |  |  |  | 103.9 | 112.4 | 104.5 | 97.6 | 94.0 | 79.6 | 78.2 | top, guide |  |
| 6 | Watcher's Signet of Vigilance (275980) | 101.6 |  |  |  | 101.6 | 110.1 | 102.1 | 95.6 | 92.0 | 77.7 | 76.4 | top |  |
| 7 | Don Julio's Band (19325) | 61.4 |  |  |  | 61.4 | 110.0 | 62.0 | 59.5 | 60.8 | 61.2 | 61.3 | top, current |  |
| 8 | Rune Band of Wizardry (22339) | 58.6 |  |  |  | 58.6 | 106.1 | 59.4 | 56.9 | 57.5 | 59.0 | 59.2 | top, guide |  |
| 9 | Tracker's Signet of Vigilance (275975) | 97.4 |  |  |  | 97.4 | 105.8 | 97.9 | 92.4 | 89.2 | 76.2 | 75.0 | top |  |
| 10 | Warden's Signet of Brilliance (275982) | 100.4 |  |  |  | 100.4 | 98.1 | 100.4 | 98.7 | 99.9 | 101.6 | 101.4 | top, guide |  |
| 11 | Initiate's Signet of Vigilance (275971) | 90.8 |  |  |  | 90.8 | 99.3 | 91.4 | 87.2 | 84.4 | 72.7 | 71.7 | top |  |
| 12 | Cutthroat's Signet (272408) | 49.1 |  |  |  | 49.1 | 98.1 | 49.9 | 42.0 | 41.2 | 40.0 | 38.8 | top, guide |  |
| 13 | Watcher's Signet of Brilliance (275977) | 91.7 |  |  |  | 91.7 | 89.8 | 91.8 | 90.5 | 91.5 | 93.2 | 93.0 | top |  |
| 14 | Warden's Signet of Ferocity (275981) | 43.8 |  |  |  | 43.8 | 91.9 | 44.4 | 40.6 | 41.5 | 41.2 | 41.4 | top, guide |  |
| 15 | Watcher's Signet of Ferocity (275976) | 40.5 |  |  |  | 40.5 | 88.7 | 41.2 | 37.5 | 38.4 | 38.1 | 38.4 | top |  |
| 16 | Purified Loop (278927) | 88.5 |  |  |  | 88.5 | 87.0 | 88.5 | 82.7 | 80.2 | 75.4 | 74.3 | top |  |
| 17 | Channeler's Ring (272406) | 39.2 |  |  |  | 39.2 | 87.6 | 39.9 | 39.1 | 39.5 | 40.5 | 40.9 | top |  |
| 18 | Tracker's Signet of Ferocity (275972) | 35.0 |  |  |  | 35.0 | 83.4 | 35.7 | 32.4 | 33.2 | 33.0 | 33.2 | top |  |
| 19 | Initiate's Signet of Ferocity (275968) | 31.7 |  |  |  | 31.7 | 80.3 | 32.4 | 29.4 | 30.0 | 29.9 | 30.1 | top |  |
| 20 | Tarnished Elven Ring (18500) | 31.0 |  |  |  | 31.0 | 80.1 | 31.7 | 26.9 | 26.2 | 26.0 | 25.3 | top |  |
| 21 | Don Mauricio's Band of Domination (22433) | 79.2 |  |  |  | 79.2 | 77.7 | 79.2 | 77.9 | 78.9 | 80.1 | 79.9 | top, current |  |
| 22 | Venomvessel Ring (280015) | 23.5 |  |  |  | 23.5 | 77.4 | 24.2 | 20.8 | 21.6 | 20.9 | 21.2 | guide |  |
| 23 | Blackstone Ring (17713) | 27.0 |  |  |  | 27.0 | 75.6 | 27.7 | 25.4 | 25.9 | 26.2 | 26.4 | guide |  |
| 24 | Tracker's Signet of Brilliance (275973) | 73.7 |  |  |  | 73.7 | 72.3 | 73.7 | 72.7 | 73.7 | 74.9 | 74.7 | top |  |
| 25 | Ring of Feral Hunger (279512) | 72.6 |  |  |  | 72.6 | 70.4 | 72.6 | 70.7 | 71.3 | 72.3 | 72.2 | top |  |
| 26 | Dragonslayer's Signet (18403) | 71.5 |  |  |  | 71.5 | 70.8 | 71.4 | 69.3 | 71.0 | 70.9 | 70.9 | top |  |
| 27 | Initiate's Signet of Brilliance (275969) | 65.0 |  |  |  | 65.0 | 63.9 | 65.0 | 64.4 | 65.3 | 66.5 | 66.3 | top |  |
| 28 | Ring of Last Light (278311) | 63.7 |  |  |  | 63.7 | 62.8 | 63.6 | 62.4 | 63.4 | 64.2 | 63.9 | top |  |
| 29 | Nighthunt Signet (278547) | 63.9 |  |  |  | 63.9 | 63.2 | 64.0 | 59.3 | 58.9 | 57.9 | 57.1 | top |  |
| 30 | Eye of Orgrimmar (12545) | 58.5 |  |  |  | 58.5 | 56.8 | 58.6 | 59.0 | 59.1 | 60.8 | 60.9 | top |  |
| 31 | The Postmaster's Seal (13392) | 48.2 |  |  | 11.9 | 60.1 | 58.6 | 60.1 | 59.1 | 59.5 | 60.4 | 60.4 | top |  |
| 32 | Maiden's Circle (13001) | 57.2 |  |  |  | 57.2 | 55.3 | 57.3 | 57.6 | 57.7 | 59.8 | 59.8 | top |  |
| 38 | Blood of the Martyr (17045) | 50.6 |  |  |  | 50.6 | 49.2 | 50.6 | 48.9 | 49.5 | 49.6 | 49.6 | guide |  |
| 48 | Signet of the Soulless Rider (284102) | 22.5 |  |  |  | 22.5 | 46.4 | 22.8 | 22.4 | 22.6 | 23.8 | 23.9 | unvalued: set not in the sim |  |
| 60 | Drakeclaw Band of the Tiger (10795, suffix 694) | 40.1 |  |  |  | 40.1 | 40.2 | 40.2 | 34.2 | 31.1 | 27.4 | 25.6 | guide |  |
| 68 | Ring of Awareness (272409) | 38.3 |  |  |  | 38.3 | 38.7 | 38.3 | 31.0 | 26.7 | 17.7 | 16.0 | guide |  |
| 71 | Band of the Steadfast Hero (22331) | 35.8 |  |  |  | 35.8 | 36.0 | 35.8 | 29.3 | 26.1 | 18.7 | 17.4 | guide |  |
| 72 | Band of Flesh (13373) | 35.3 |  |  |  | 35.3 | 34.8 | 35.4 | 30.8 | 31.1 | 29.8 | 29.4 | guide |  |
| 73 | Ezra's Seal of Authenticity (276396) | 34.7 |  |  |  | 34.7 | 35.4 | 34.6 | 29.3 | 26.4 | 19.9 | 18.7 | guide |  |
| 92 | Naglering (11669) | 24.4 | 6.6 |  |  | 31.0 | 31.5 | 31.0 | 25.4 | 23.1 | 17.5 | 16.6 | guide |  |
| 94 | Ouroboros Ring (260216) | 30.1 |  |  |  | 30.1 | 29.6 | 30.1 | 26.5 | 26.9 | 26.3 | 26.3 | guide |  |
| 158 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 186.9 |  |  | 186.9 | 186.9 | 186.9 | 186.9 | 186.9 | 186.9 | 186.9 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 32.8 | 120.2 |  |  | 153.0 | 152.9 | 152.9 | 153.5 | 154.1 | 154.8 | 154.6 | top | yes |
| 3 | Adaptive Combat Assistant (272437) | 74.9 | 32.4 |  |  | 107.3 | 116.0 | 107.9 | 109.5 | 109.4 | 103.9 | 104.0 | top, current |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 83.3 |  |  | 83.3 | 83.3 | 83.3 | 83.3 | 83.3 | 83.3 | 83.3 | top |  |
| 5 | Prism of Duality (278304) | 11.4 |  |  |  | 11.4 | 70.3 | 12.2 | 10.8 | 11.2 | 11.7 | 12.0 | top |  |
| 6 | Everlook Pathcarver (274759) | 0.0 | 66.3 |  |  | 66.3 | 66.3 | 66.3 | 66.5 | 66.5 | 66.4 | 66.3 | top |  |
| 7 | Weakness Analyzer (272438) | 56.5 | 2.6 |  |  | 59.1 | 57.0 | 59.2 | 59.4 | 59.4 | 61.8 | 61.8 | top |  |
| 8 | Smolderweb's Eye (13213) | 9.5 |  |  |  | 9.5 | 58.6 | 10.2 | 9.1 | 9.3 | 9.8 | 10.0 | top, guide |  |
| 9 | Flamebreak Talisman (280071) | 7.2 | 44.1 |  |  | 51.3 | 51.7 | 51.3 | 49.2 | 50.3 | 50.0 | 50.4 | top |  |
| 10 | Briarwood Reed (12930) | 47.1 |  |  |  | 47.1 | 45.3 | 47.2 | 47.3 | 47.3 | 49.3 | 49.3 | top, guide |  |
| 11 | Rune of the Guard Captain (19120) | 13.9 |  |  |  | 13.9 | 48.0 | 14.4 | 13.6 | 13.8 | 14.4 | 14.6 | top |  |
| 12 | Jewel of the Guard Captain (270225) | 41.5 |  |  |  | 41.5 | 40.5 | 41.5 | 41.9 | 42.2 | 43.6 | 43.5 | top |  |
| 13 | Onyxia Blood Talisman (18406) | 36.1 |  |  |  | 36.1 | 39.1 | 35.9 | 25.4 | 19.3 | 5.6 | 3.4 | top |  |
| 14 | Heart of Wyrmthalak (22321) | 5.5 | 31.4 |  |  | 36.9 | 37.2 | 37.0 | 35.3 | 36.2 | 36.0 | 36.2 | top, guide |  |
| 15 | Smokey's Lighter (13171) | 0.0 | 37.2 |  |  | 37.2 | 37.2 | 37.2 | 37.2 | 37.2 | 37.2 | 37.2 | top |  |
| 16 | Zarla's Snack Pouch (276744) | 34.5 |  |  |  | 34.5 | 33.2 | 34.6 | 34.8 | 34.8 | 36.2 | 36.2 | top |  |
| 17 | Golden Banana (270226) | 0.0 | 35.1 |  |  | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | 35.1 | top |  |
| 18 | Second Wind (11819) | 15.7 | 14.6 |  |  | 30.3 | 29.7 | 30.4 | 30.4 | 30.4 | 31.1 | 31.1 | top |  |
| 19 | Seed of Eternity (278208) | 30.0 |  |  |  | 30.0 | 30.9 | 29.9 | 22.0 | 17.2 | 6.6 | 4.8 | top |  |
| 20 | Draconic Infused Emblem (22268) | 6.4 | 23.4 |  |  | 29.8 | 30.1 | 29.8 | 27.9 | 28.9 | 28.7 | 29.0 | top |  |
| 21 | Darkmoon Card: Maelstrom (19289) | 0.0 | 30.0 |  |  | 30.0 | 30.0 | 30.0 | 30.0 | 30.0 | 30.0 | 30.0 | top, guide |  |
| 22 | Cannonball Runner (13382) | 4.8 |  |  |  | 4.8 | 29.3 | 5.1 | 4.5 | 4.6 | 4.9 | 5.0 | unvalued: unmodelled use |  |
| 23 | Bolt's Charged Eyeball (280032) | 0.0 | 27.1 |  |  | 27.1 | 27.1 | 27.1 | 27.1 | 27.1 | 27.1 | 27.1 | top |  |
| 24 | Defender's Grip Stabilizer (272440) | 23.5 |  |  |  | 23.5 | 25.0 | 23.4 | 15.7 | 8.9 | -3.5 | -5.8 | top, guide |  |
| 25 | Hand of Justice (11815) | 6.2 | 16.6 |  |  | 22.8 | 22.6 | 22.8 | 22.8 | 22.9 | 23.1 | 23.1 | top |  |
| 26 | Serenity Field (272439) | 22.0 | -0.0 |  |  | 22.0 | 21.1 | 22.0 | 22.1 | 22.1 | 23.0 | 23.0 | top |  |
| 27 | Mark of the Chosen (17774) | 0.0 | 22.3 |  |  | 22.3 | 22.3 | 22.3 | 22.3 | 22.3 | 22.3 | 22.3 | top |  |
| 31 | Frostwolf Insignia Rank 6 (17909) | 14.5 |  |  |  | 14.5 | 18.4 | 13.9 | 9.1 | 1.9 | -10.3 | -12.8 | unvalued: unmodelled use |  |
| 34 | The Lion Horn of Stormwind (14557) | 14.5 |  |  |  | 14.5 | 15.4 | 14.4 | 9.7 | 5.5 | -2.2 | -3.6 | guide |  |
| 37 | Defiler's Talisman (20072) | 14.2 |  |  |  | 14.2 | 14.0 | 14.3 | 11.9 | 12.4 | 11.2 | 11.1 | unvalued: unmodelled use |  |
| 39 | Shen'dralar Relic (277559) | 13.7 |  |  |  | 13.7 | 13.7 | 13.7 | 11.1 | 11.9 | 10.9 | 10.9 | guide |  |
| 43 | Defiler's Talisman (21115) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | 9.9 | 10.3 | 9.3 | 9.3 | unvalued: unmodelled use |  |
| 46 | Guardian Talisman (1490) | 10.7 |  |  |  | 10.7 | 10.5 | 10.7 | 8.9 | 9.3 | 8.4 | 8.3 | guide |  |
| 47 | Force of Will (11810) | 7.2 | 1.9 |  |  | 9.2 | 9.6 | 9.1 | 6.7 | 4.7 | 0.8 | 0.1 | guide |  |
| 48 | Smotts' Compass (4130) | 7.3 |  |  |  | 7.3 | 9.2 | 7.0 | 4.6 | 1.0 | -5.2 | -6.4 | guide |  |
| 49 | Mark of Tyranny (13966) | 7.3 |  |  |  | 7.3 | 9.2 | 7.0 | 4.6 | 1.0 | -5.2 | -6.4 | guide |  |
| 50 | Frostwolf Insignia Rank 3 (17906) | 7.3 |  |  |  | 7.3 | 9.2 | 7.0 | 4.6 | 1.0 | -5.2 | -6.4 | unvalued: unmodelled use |  |
| 51 | Frostwolf Insignia Rank 4 (17907) | 7.3 |  |  |  | 7.3 | 9.2 | 7.0 | 4.6 | 1.0 | -5.2 | -6.4 | unvalued: unmodelled use |  |
| 52 | Frostwolf Insignia Rank 5 (17908) | 7.3 |  |  |  | 7.3 | 9.2 | 7.0 | 4.6 | 1.0 | -5.2 | -6.4 | unvalued: unmodelled use |  |
| 53 | Arena Grand Master (19024) | 7.3 |  |  |  | 7.3 | 9.2 | 7.0 | 4.6 | 1.0 | -5.2 | -6.4 | guide: unmodelled use |  |
| 55 | Hyper-Radiant Flame Reflector (18638) | 7.7 |  |  |  | 7.7 | 8.1 | 7.7 | 5.4 | 6.6 | 6.3 | 6.6 | unvalued: unmodelled use |  |
| 58 | Glimmering Mithril Insignia (10418) | 5.7 |  |  |  | 5.7 | 5.9 | 5.8 | 4.7 | 4.6 | 4.8 | 4.8 | unvalued: unmodelled use |  |
| 59 | Smoking Heart of the Mountain (11811) | 3.0 |  |  |  | 3.0 | 3.1 | 3.0 | 2.2 | 2.6 | 2.5 | 2.6 | guide |  |
| 64 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.1 | 0.1 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 66 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (37 of 658 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 283.8 | 0.0 |  |  | 283.8 | 273.5 | 284.3 | 285.2 | 285.7 | 296.8 | 297.0 | top, current | yes |
| 2 | Blade of Necromancy (22332) | 226.0 |  | 8.7 |  | 234.6 | 226.1 | 235.1 | 235.6 | 235.8 | 245.2 | 245.3 | top, guide |  |
| 3 | Eventide Blade (278221) | 339.7 |  | -127.6 |  | 212.1 | 200.8 | 212.6 | 211.9 | 213.2 | 225.2 | 225.1 | top |  |
| 4 | Flurry Axe (871) | 0.0 | 163.2 | 55.0 |  | 218.2 | 218.2 | 218.2 | 218.2 | 218.2 | 218.2 | 218.2 | top, guide |  |
| 5 | Dimensional Blade of the Channeler (15219, suffix 990622) | 172.7 |  | 29.5 |  | 202.2 | 196.0 | 202.6 | 201.4 | 201.9 | 207.8 | 207.9 | top, guide |  |
| 6 | Ironfoe (11684) | 0.0 | 202.4 | -43.0 |  | 159.4 | 159.4 | 159.4 | 159.4 | 159.4 | 159.4 | 159.4 | top |  |
| 7 | Rune Sword of the Channeler (15216, suffix 990606) | 143.2 |  | -0.3 |  | 142.9 | 137.8 | 143.2 | 142.2 | 142.6 | 147.5 | 147.5 | top |  |
| 8 | Holy War Sword of the Channeler (15221, suffix 990630) | 189.6 |  | -59.8 |  | 129.8 | 122.9 | 130.1 | 128.8 | 129.4 | 135.9 | 135.9 | top |  |
| 9 | Felstone Reaver of the Channeler (15239, suffix 990622) | 172.7 |  | -46.1 |  | 126.6 | 120.4 | 127.0 | 125.8 | 126.3 | 132.2 | 132.2 | top |  |
| 10 | Demon's Claw of the Channeler (15240, suffix 990630) | 189.6 |  | -73.1 |  | 116.5 | 109.6 | 116.8 | 115.5 | 116.0 | 122.6 | 122.6 | top |  |
| 11 | Mind Carver (18396) | 226.0 |  | -122.2 |  | 103.7 | 95.2 | 104.2 | 104.7 | 104.9 | 114.3 | 114.4 | top |  |
| 12 | Battlefell Sabre of the Channeler (15220, suffix 990622) | 172.7 |  | -67.9 |  | 104.8 | 98.6 | 105.1 | 104.0 | 104.5 | 110.4 | 110.4 | top |  |
| 13 | Lightcrest Hammer (276419) | 0.0 | 180.6 | -73.4 |  | 107.2 | 107.2 | 107.2 | 107.2 | 107.2 | 107.2 | 107.2 | top |  |
| 14 | The Jaw Breaker (22322) | 35.9 |  | 64.8 |  | 100.7 | 100.5 | 100.6 | 101.2 | 101.9 | 102.7 | 102.5 | top |  |
| 15 | Grave Scepter (15863) | 145.2 |  | -51.8 |  | 93.3 | 88.1 | 93.6 | 94.1 | 94.4 | 100.0 | 100.1 | top, guide |  |
| 16 | Masterwork Stormhammer (12794) | 0.0 | 26.1 | 70.7 |  | 96.7 | 96.7 | 96.7 | 96.7 | 96.7 | 96.7 | 96.7 | top |  |
| 17 | Widow Blade of the Channeler (15217, suffix 990614) | 160.1 |  | -75.0 |  | 85.1 | 79.3 | 85.4 | 84.2 | 84.7 | 90.1 | 90.2 | top |  |
| 18 | Mastersmith's Hammer (18048) | 234.8 |  | -190.0 |  | 44.8 | 85.7 | 45.9 | 43.2 | 44.1 | 52.4 | 52.7 | top, guide |  |
| 19 | Greenhammer (279261) | 40.9 |  | -7.2 |  | 33.7 | 82.6 | 34.4 | 28.0 | 27.9 | 26.7 | 26.1 | top, guide |  |
| 20 | Blesswind Hammer of the Channeler (15229, suffix 990614) | 160.1 |  | -83.4 |  | 76.7 | 70.9 | 77.0 | 75.8 | 76.3 | 81.7 | 81.7 | top |  |
| 21 | Warlord's Axe of the Channeler (15238, suffix 990622) | 172.7 |  | -97.3 |  | 75.4 | 69.1 | 75.7 | 74.5 | 75.0 | 81.0 | 81.0 | top |  |
| 22 | Elemental Attuned Blade (20698) | 100.5 |  | -26.0 |  | 74.5 | 71.0 | 74.7 | 75.2 | 75.3 | 79.2 | 79.3 | top |  |
| 23 | Hanzo Sword (8190) | 0.0 | 17.5 | 61.0 |  | 78.5 | 78.5 | 78.5 | 78.5 | 78.5 | 78.5 | 78.5 | top |  |
| 24 | Iceblade Hacker (13952) | 0.0 | 228.6 | -154.3 |  | 74.3 | 74.3 | 74.3 | 74.3 | 74.3 | 74.3 | 74.3 | guide |  |
| 28 | Silent Fang (13953) | 0.0 |  | 66.8 |  | 66.8 | 66.8 | 66.8 | 66.8 | 66.8 | 66.8 | 66.8 | unvalued: unmodelled chance on hit |  |
| 29 | Ironwood Blade (279259) | 33.9 |  | -15.8 |  | 18.1 | 66.6 | 18.7 | 15.3 | 16.1 | 15.9 | 16.1 | guide |  |
| 36 | Elderwild Construction Hammer (281586) | 223.9 |  | -188.2 |  | 35.7 | 27.8 | 36.1 | 35.3 | 35.9 | 43.6 | 43.6 | guide |  |
| 45 | Arbiter's Blade (11784) | 205.0 |  | -208.0 |  | -3.0 | 24.3 | -2.2 | -4.0 | -3.3 | 3.8 | 4.1 | guide |  |
| 61 | Fist of Stone (17733) | 13.0 |  | -22.1 |  | -9.1 | -9.2 | -9.1 | -11.2 | -10.8 | -11.9 | -11.9 | unvalued: unmodelled chance on hit |  |
| 72 | Fist of Stone (17943) | 2.3 |  | -23.2 |  | -20.9 | -20.9 | -20.9 | -21.4 | -21.4 | -21.3 | -21.3 | unvalued: unmodelled chance on hit |  |
| 82 | Fist of the Damned (10804) | 3.6 |  | -37.2 |  | -33.6 | -33.3 | -33.6 | -34.8 | -35.8 | -37.7 | -38.1 | unvalued: unmodelled chance on hit |  |
| 98 | Jang'thraze the Protector (9380) | 0.0 |  | -49.0 |  | -49.0 | -49.0 | -49.0 | -49.0 | -49.0 | -49.0 | -49.0 | unvalued: unmodelled use, chance on hit |  |
| 99 | Jang'thraze the Protector (11086) | 0.0 |  | -49.0 |  | -49.0 | -49.0 | -49.0 | -49.0 | -49.0 | -49.0 | -49.0 | unvalued: unmodelled use, chance on hit |  |
| 117 | Blade of Senseless Slaughter (284101) | 28.5 |  | -98.4 |  | -69.9 | -70.5 | -69.9 | -72.2 | -72.4 | -72.4 | -72.8 | unvalued: set not in the sim |  |
| 120 | Mass of McGowan (13006) | 24.6 |  | -96.7 |  | -72.1 | -72.8 | -72.1 | -74.0 | -73.6 | -73.8 | -73.9 | guide |  |
| 128 | Serenity (12781) | 0.0 |  | -83.0 |  | -83.0 | -83.0 | -83.0 | -83.0 | -83.0 | -83.0 | -83.0 | unvalued: unmodelled chance on hit |  |
| 141 | Demonfork (12621) | 0.0 |  | -110.6 |  | -110.6 | -110.6 | -110.6 | -110.6 | -110.6 | -110.6 | -110.6 | unvalued: unmodelled chance on hit |  |

## offhand (54 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 250.1 |  |  |  | 250.1 | 276.4 | 251.5 | 221.0 | 217.0 | 236.1 | 238.9 | top, top shield | yes |
| 2 | Evergreen Shield (279262) | 248.0 |  |  |  | 248.0 | 250.6 | 249.0 | 218.9 | 215.3 | 233.9 | 236.3 | top, top shield, current |  |
| 3 | Skullflame Shield (1168) | 160.5 | 61.9 |  |  | 222.5 | 226.3 | 223.4 | 196.9 | 193.2 | 209.8 | 212.4 | top, top shield, guide |  |
| 4 | Masterwork Shield of Blocking (10271, suffix 1678) | 223.4 |  |  |  | 223.4 | 223.8 | 224.3 | 186.3 | 183.4 | 150.2 | 146.8 | top, top shield |  |
| 4 | Masterwork Shield of Magic (10271, suffix 990400) | 197.7 |  |  |  | 197.7 | 198.6 | 198.7 | 176.9 | 172.9 | 191.0 | 193.1 | top, top shield |  |
| 5 | Hyperion Shield of Blocking (10367, suffix 1677) | 223.4 |  |  |  | 223.4 | 223.8 | 224.3 | 186.3 | 183.4 | 150.2 | 146.8 | top, top shield |  |
| 5 | Hyperion Shield of Magic (10367, suffix 990400) | 197.7 |  |  |  | 197.7 | 198.6 | 198.7 | 176.9 | 172.9 | 191.0 | 193.1 | top, top shield |  |
| 6 | Exalted Shield of Blocking (14982, suffix 1678) | 223.4 |  |  |  | 223.4 | 223.8 | 224.3 | 186.3 | 183.4 | 150.2 | 146.8 | top, top shield |  |
| 6 | Exalted Shield of Magic (14982, suffix 990400) | 197.7 |  |  |  | 197.7 | 198.6 | 198.7 | 176.9 | 172.9 | 191.0 | 193.1 | top, top shield |  |
| 7 | Mercurial Guard of Blocking (10158, suffix 1678) | 221.2 |  |  |  | 221.2 | 221.5 | 222.1 | 184.4 | 181.6 | 148.0 | 144.6 | top, top shield |  |
| 7 | Mercurial Guard of Magic (10158, suffix 990400) | 195.5 |  |  |  | 195.5 | 196.4 | 196.4 | 174.9 | 171.1 | 188.8 | 190.9 | top, top shield |  |
| 8 | Observer's Shield (18485) | 164.4 |  |  |  | 164.4 | 217.0 | 165.9 | 140.3 | 136.9 | 151.9 | 154.4 | top, top shield, guide |  |
| 9 | Draconian Aegis of the Legion (22336) | 214.7 |  |  |  | 214.7 | 215.9 | 215.8 | 190.5 | 186.6 | 204.8 | 207.0 | top, top shield, guide |  |
| 10 | Blackskull Shield (1169) | 203.4 |  |  |  | 203.4 | 214.2 | 204.7 | 183.9 | 180.5 | 188.0 | 190.1 | top, top shield, guide |  |
| 11 | Barrow Bastion (278992) | 207.0 |  |  |  | 207.0 | 213.3 | 207.7 | 171.3 | 160.3 | 165.4 | 165.6 | top, top shield |  |
| 12 | Demon Guard of Blocking (10366, suffix 1675) | 201.5 |  |  |  | 201.5 | 202.3 | 202.4 | 169.0 | 166.0 | 144.5 | 142.4 | top |  |
| 12 | Demon Guard of Magic (10366, suffix 990410) | 190.2 |  |  |  | 190.2 | 191.1 | 191.1 | 169.9 | 166.1 | 183.3 | 185.4 | top |  |
| 13 | Heroic Guard of Blocking (15887, suffix 1675) | 199.8 |  |  |  | 199.8 | 200.5 | 200.6 | 167.6 | 164.6 | 143.0 | 140.9 | top |  |
| 13 | Heroic Guard of Magic (15887, suffix 990410) | 188.5 |  |  |  | 188.5 | 189.4 | 189.4 | 168.5 | 164.8 | 181.9 | 183.9 | top |  |
| 14 | Triumphant Shield of Magic (15687, suffix 990400) | 197.7 |  |  |  | 197.7 | 198.6 | 198.7 | 176.9 | 172.9 | 191.0 | 193.1 | top, top shield |  |
| 15 | Bloodfur Bulwark (280063) | 196.4 |  |  |  | 196.4 | 198.3 | 197.3 | 164.9 | 161.2 | 155.6 | 155.1 | top, guide |  |
| 16 | Bulwark of Lost Seasons (278216) | 192.8 |  |  |  | 192.8 | 198.0 | 193.8 | 159.0 | 147.9 | 154.9 | 155.4 | top |  |
| 17 | Engraved Wall of Blocking (10363, suffix 1674) | 195.4 |  |  |  | 195.4 | 196.1 | 196.2 | 163.8 | 161.0 | 138.7 | 136.5 | top |  |
| 17 | Engraved Wall of Magic (10363, suffix 990410) | 184.1 |  |  |  | 184.1 | 184.9 | 185.0 | 164.7 | 161.1 | 177.5 | 179.5 | top |  |
| 18 | Glorious Shield of Blocking (14973, suffix 1674) | 195.4 |  |  |  | 195.4 | 196.1 | 196.2 | 163.8 | 161.0 | 138.7 | 136.5 | top |  |
| 18 | Glorious Shield of Magic (14973, suffix 990410) | 184.1 |  |  |  | 184.1 | 184.9 | 185.0 | 164.7 | 161.1 | 177.5 | 179.5 | top |  |
| 19 | Plague Defiled Buckler (276456) | 193.5 |  |  |  | 193.5 | 195.0 | 194.4 | 170.1 | 166.3 | 183.0 | 185.1 | top |  |
| 20 | Barrier Shield (18499) | 192.3 |  |  |  | 192.3 | 194.5 | 193.2 | 162.4 | 157.9 | 156.1 | 155.7 | top, guide |  |
| 21 | Emerald Shield of Blocking (10365, suffix 1674) | 193.3 |  |  |  | 193.3 | 193.9 | 194.1 | 161.9 | 159.2 | 136.5 | 134.3 | top |  |
| 24 | Magnificent Guard of Magic (15675, suffix 990410) | 188.5 |  |  |  | 188.5 | 189.4 | 189.4 | 168.5 | 164.8 | 181.9 | 183.9 | top |  |
| 25 | The Immovable Object (19321) | 186.1 |  |  |  | 186.1 | 189.4 | 187.1 | 159.7 | 154.8 | 178.0 | 180.4 | top, guide |  |
| 27 | Intricately Runed Shield (18696) | 185.6 |  |  |  | 185.6 | 188.0 | 186.5 | 162.3 | 157.5 | 180.5 | 182.8 | top, guide |  |
| 28 | Impenetrable Wall of Magic (15667, suffix 990410) | 186.3 |  |  |  | 186.3 | 187.1 | 187.2 | 166.6 | 162.9 | 179.7 | 181.7 | top |  |
| 29 | Rhombeard Protector (13205) | 184.2 |  |  |  | 184.2 | 186.5 | 185.1 | 162.2 | 158.3 | 175.1 | 177.3 | top |  |
| 31 | Draconian Deflector (12602) | 179.7 |  |  |  | 179.7 | 184.3 | 180.6 | 148.2 | 139.6 | 145.7 | 146.4 | guide |  |
| 46 | Darrowshire Strongguard (14002) | 168.5 |  |  |  | 168.5 | 172.3 | 169.4 | 140.9 | 134.3 | 145.3 | 146.6 | guide |  |
| 54 | Sacred Protector (16998) | 166.4 |  |  |  | 166.4 | 169.7 | 167.2 | 140.8 | 137.3 | 151.6 | 153.8 | guide |  |
| 62 | Argent Defender (13243) | 160.6 |  |  |  | 160.6 | 163.8 | 161.5 | 135.7 | 131.9 | 147.0 | 149.2 | guide |  |
| 63 | Garrett Family Crest (13083) | 158.6 |  |  |  | 158.6 | 162.2 | 159.5 | 134.2 | 129.6 | 145.3 | 147.0 | guide |  |
| 91 | Therazane's Touch (19315) | 91.0 |  |  |  | 91.0 | 87.6 | 91.2 | 91.4 | 91.5 | 95.3 | 95.3 | top held |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 73.7 |  |  |  | 73.7 | 71.5 | 73.8 | 72.6 | 73.2 | 74.4 | 74.4 | top held, unvalued: unmodelled use |  |
| 94 | Spirit of Aquementas (11904) | 65.9 |  |  |  | 65.9 | 63.4 | 66.0 | 66.2 | 66.3 | 69.0 | 69.0 | top held |  |
| 95 | Obsidian Bauble (18316) | 64.4 |  |  |  | 64.4 | 62.8 | 64.4 | 65.0 | 65.5 | 67.4 | 67.3 | top held |  |
| 96 | Tome of the Lost (22253) | 66.7 |  |  |  | 66.7 | 64.6 | 66.8 | 65.5 | 66.0 | 67.2 | 67.2 | top held |  |
| 97 | Scepter of Interminable Focus (22329) | 38.4 |  |  |  | 38.4 | 63.1 | 38.6 | 38.7 | 39.6 | 40.2 | 40.2 | top held |  |
| 98 | Skull of Burning Shadows (13524) | 13.8 |  |  |  | 13.8 | 63.1 | 14.4 | 12.0 | 12.9 | 13.2 | 13.7 | top held |  |
| 99 | High Councillor's Scepter of Magic (15941, suffix 990400) | 59.6 |  |  |  | 59.6 | 57.4 | 59.7 | 59.9 | 60.0 | 62.4 | 62.4 | top held |  |
| 100 | Master's Rod of Magic (15942, suffix 990400) | 59.6 |  |  |  | 59.6 | 57.4 | 59.7 | 59.9 | 60.0 | 62.4 | 62.4 | top held |  |
| 101 | Eternal Rod of Magic (15989, suffix 990400) | 59.6 |  |  |  | 59.6 | 57.4 | 59.7 | 59.9 | 60.0 | 62.4 | 62.4 | top held |  |
| 103 | Bonecaster's Star of Magic (15986, suffix 990410) | 56.5 |  |  |  | 56.5 | 54.4 | 56.6 | 56.7 | 56.8 | 59.1 | 59.2 | top held |  |
| 104 | Astral Orb of Magic (15987, suffix 990410) | 56.5 |  |  |  | 56.5 | 54.4 | 56.6 | 56.7 | 56.8 | 59.1 | 59.2 | top held |  |
| 138 | Furbolg Medicine Pouch (16768) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | 9.9 | 10.3 | 9.3 | 9.3 | unvalued: unmodelled use |  |
| 139 | Book of the Dead (13353) | 11.0 |  |  |  | 11.0 | 11.3 | 11.0 | 9.7 | 10.2 | 8.8 | 8.7 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -31.8 |  |  |  | -31.8 | -31.6 | -31.9 | -26.2 | -24.6 | -24.0 | -22.5 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 12.7 |  |  |  | 12.7 | 12.6 | 12.7 | 13.9 | 12.8 | 21.6 | 21.8 | top, guide |  |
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

