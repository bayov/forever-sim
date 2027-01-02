# Shortlist: paladin_protection_balanced

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `80e236bb765b3ba5153d`, in 7m3s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.6% (below 8% hit), Defense 407.0 (below 440 Defense), miss+dodge+parry+block 60.2% (below uncrushable).

Final set: hit 7.6% (below 8% hit), Defense 393.0 (below 440 Defense), miss+dodge+parry+block 58.5% (below uncrushable).

Weights per point (the six largest):

- current: Crit 4.8615, Expertise 4.2501, Parry 3.3658, Dodge 3.2615, Hit 3.0587, MeleeHaste 2.7295
- below 8% hit: Hit 11.8715, Crit 6.0172, Expertise 4.1703, Dodge 3.9112, MeleeHaste 3.9107, Parry 3.5898
- above 8% hit: Crit 4.7587, Parry 3.9290, Dodge 3.7876, Expertise 3.1102, Hit 2.7874, MeleeHaste 2.5450
- below 440 Defense: Expertise 6.5338, Parry 5.0323, Crit 4.9967, Hit 4.7554, Dodge 4.4505, Block 3.6575
- above 440 Defense: Expertise 6.1504, Hit 5.4663, Crit 4.6437, Parry 4.0543, Dodge 3.8583, MeleeHaste 3.2646
- below uncrushable: Crit 5.0337, Hit 4.2188, Expertise 3.5599, MeleeHaste 1.8531, Parry 1.5689, Dodge 1.5395
- above uncrushable: Crit 5.2293, Expertise 4.1268, Hit 4.0439, Parry 1.6728, MeleeHaste 1.6052, Dodge 1.4720

## head (48 of 2534 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 35.9 |  |  |  | 35.9 | 55.9 | 36.8 | 40.1 | 40.8 | 39.1 | 39.1 | top, guide |  |
| 2 | Lionheart Helm (12640) | 32.0 |  |  |  | 32.0 | 53.3 | 32.8 | 36.5 | 36.5 | 35.5 | 36.1 | top, guide |  |
| 3 | Justice Greathelm (280937) | 38.4 |  |  | 3.4 | 41.8 | 43.5 | 44.3 | 47.2 | 45.5 | 37.5 | 38.4 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 4 | Starsong Circlet (278457) | 26.6 |  |  |  | 26.6 | 45.5 | 28.7 | 30.7 | 33.9 | 31.5 | 30.9 | top |  |
| 5 | Hood of Fractured Halls (278972) | 24.0 |  |  |  | 24.0 | 43.7 | 26.2 | 33.4 | 35.3 | 30.1 | 29.9 | top |  |
| 6 | Premier Warlord's Scaled Faceguard (274239) | 34.7 |  |  | 2.9 | 37.6 | 43.4 | 41.4 | 40.0 | 41.6 | 41.9 | 42.3 | top |  |
| 7 | Judgement Crown (16955) | 38.2 |  |  |  | 38.2 | 42.8 | 41.4 | 39.7 | 40.5 | 40.8 | 40.6 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 8 | Greathelm of the Colossus (278258) | 29.3 |  |  |  | 29.3 | 41.7 | 32.2 | 32.9 | 34.7 | 33.4 | 34.0 | top |  |
| 9 | Crown of the Crescent Hunt (278302) | 24.4 |  |  |  | 24.4 | 41.6 | 28.1 | 36.6 | 38.0 | 32.1 | 31.7 | top |  |
| 10 | Vanguard Greathelm (279490) | 37.3 |  |  |  | 37.3 | 41.4 | 41.4 | 40.1 | 41.3 | 38.6 | 38.6 | top |  |
| 11 | Helm of the Unbreakable (278315) | 34.7 |  |  |  | 34.7 | 37.5 | 37.0 | 41.0 | 41.3 | 34.2 | 35.5 | top |  |
| 12 | Helm of the Murkwatch (278417) | 26.5 |  |  |  | 26.5 | 40.5 | 28.5 | 29.8 | 31.7 | 30.5 | 30.0 | top |  |
| 13 | Helm of the Executioner (22411) | 24.3 |  |  |  | 24.3 | 40.5 | 26.9 | 28.6 | 30.8 | 28.9 | 29.1 | top, guide |  |
| 14 | Helm of the Empty Vessel (278432) | 35.2 |  |  |  | 35.2 | 39.3 | 36.5 | 39.5 | 39.9 | 37.1 | 38.0 | top |  |
| 15 | Thaloruun, Crown of the Wild King (278488) | 30.5 |  |  |  | 30.5 | 36.4 | 31.9 | 39.5 | 39.2 | 34.1 | 35.3 | top |  |
| 16 | Mask of the Unforgiven (13404) | 20.0 |  |  |  | 20.0 | 39.4 | 20.8 | 24.8 | 26.3 | 21.6 | 21.4 | top |  |
| 17 | Soulforge Greathelm (226976) | 31.5 |  |  | 2.7 | 34.2 | 39.3 | 36.0 | 35.7 | 35.8 | 36.6 | 36.8 | top |  |
| 18 | Justice Crown (280930) | 33.3 |  |  | 0.2 | 33.5 | 37.8 | 35.8 | 34.7 | 35.2 | 35.6 | 35.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 19 | Crown of Vigilance (278451) | 30.5 |  |  |  | 30.5 | 35.6 | 32.8 | 32.0 | 32.2 | 33.2 | 33.2 | top |  |
| 20 | Premier Warlord's Lamellar Faceguard (274253) | 26.5 |  |  | 2.9 | 29.4 | 34.7 | 32.4 | 31.6 | 33.3 | 33.5 | 33.3 | top |  |
| 22 | Soulforge Faceguard (226989) | 27.8 |  |  | 2.7 | 30.5 | 34.5 | 34.0 | 32.8 | 34.3 | 32.7 | 32.5 | top, guide |  |
| 24 | Premier Scaled Headguard (274231) | 24.6 |  |  | 4.6 | 29.2 | 33.1 | 32.0 | 30.9 | 32.0 | 32.2 | 32.6 | top |  |
| 25 | Enriched Thorium Helm (250597) | 29.3 |  |  |  | 29.3 | 31.7 | 32.5 | 31.6 | 32.0 | 29.1 | 29.1 | top, guide |  |
| 26 | Soulforge Crown (226981) | 25.9 |  |  | 2.7 | 28.6 | 32.5 | 31.0 | 30.0 | 29.8 | 31.1 | 31.2 | top |  |
| 27 | Roostkeeper's Visage (278273) | 26.8 |  |  |  | 26.8 | 29.1 | 28.7 | 31.3 | 32.4 | 24.9 | 25.6 | top |  |
| 29 | Crown of the Blackmaw (278960) | 27.5 |  |  |  | 27.5 | 31.8 | 30.5 | 29.4 | 30.1 | 30.6 | 31.4 | top |  |
| 32 | Justice Headpiece (280936) | 26.3 |  |  | 0.9 | 27.2 | 30.8 | 30.2 | 28.5 | 29.0 | 29.8 | 29.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 33 | Helm of Valor (16731) | 22.6 |  |  | 1.6 | 24.2 | 28.3 | 28.0 | 28.5 | 29.9 | 28.5 | 29.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Lightforge Helm (16727) | 22.1 |  |  | 2.9 | 25.0 | 29.6 | 27.3 | 28.5 | 29.1 | 28.4 | 28.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Grand Crusader's Helm (18718) | 26.0 |  |  |  | 26.0 | 28.7 | 29.2 | 27.4 | 28.3 | 28.4 | 28.6 | guide |  |
| 37 | Blessed Plate Helm (250593) | 23.0 |  |  | 3.9 | 26.8 | 29.1 | 28.5 | 27.8 | 27.7 | 28.2 | 28.5 | set partner |  |
| 40 | Enchanted Thorium Helm (12620) | 24.5 |  |  |  | 24.5 | 26.7 | 28.0 | 27.1 | 27.7 | 24.2 | 24.4 | guide |  |
| 48 | The Black Helm (276071) | 23.6 |  |  |  | 23.6 | 25.9 | 27.0 | 26.2 | 26.9 | 23.7 | 23.9 | guide |  |
| 53 | Hyperion Helm of Magic (10388, suffix 990558) | 23.1 |  |  |  | 23.1 | 24.8 | 24.4 | 23.7 | 23.1 | 23.9 | 24.0 | guide |  |
| 56 | Beaststalker's Cap (16677) | 16.6 |  |  | 1.6 | 18.2 | 22.6 | 21.6 | 24.9 | 25.5 | 22.9 | 22.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Savage Gladiator Helm (11729) | 16.2 |  |  | 2.0 | 18.3 | 22.0 | 21.6 | 23.0 | 24.5 | 22.5 | 22.7 | set partner |  |
| 68 | Coif of Elements (16667) | 17.9 |  |  | 2.8 | 20.7 | 23.4 | 22.0 | 21.4 | 21.7 | 22.2 | 21.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 20.3 |  |  |  | 20.3 | 21.5 | 23.4 | 22.8 | 22.8 | 19.4 | 19.4 | guide |  |
| 73 | Imperial Plate Helm (12427) | 17.6 |  |  | 2.6 | 20.2 | 22.6 | 22.5 | 21.5 | 22.3 | 22.4 | 22.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 75 | Shadowcraft Cap (16707) | 13.7 |  |  | 1.3 | 15.0 | 18.8 | 18.4 | 21.7 | 22.4 | 19.6 | 19.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Defias Enforcer's Mask (287019) | 14.1 |  |  |  | 14.1 | 15.9 | 14.6 | 17.4 | 18.5 | 15.3 | 16.0 | unvalued: set not in the sim |  |
| 120 | Dreadmist Mask (16698) | 12.7 |  |  | 2.7 | 15.4 | 17.8 | 16.3 | 15.9 | 16.7 | 16.8 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | The Postmaster's Band (13390) | 12.1 |  |  | 3.1 | 15.2 | 17.4 | 15.7 | 15.5 | 15.9 | 16.1 | 15.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 138 | Wildheart Cowl (16720) | 10.7 |  |  | 3.7 | 14.4 | 16.3 | 15.4 | 14.9 | 15.0 | 15.5 | 15.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Magister's Crown (16686) | 11.0 |  |  | 2.7 | 13.7 | 16.1 | 13.9 | 13.9 | 14.4 | 14.5 | 13.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Crown (16693) | 9.6 |  |  | 2.7 | 12.3 | 14.4 | 13.1 | 12.7 | 13.3 | 13.5 | 13.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Cowl (20408) | 1.3 |  |  |  | 1.3 | 1.4 | 1.5 | 1.4 | 1.3 | 1.4 | 1.4 | unvalued: set not in the sim |  |
| 234 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 623 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 10.2 |  |  |  | 10.2 | 26.3 | 11.3 | 16.7 | 18.5 | 14.5 | 14.2 | top |  |
| 2 | King's Covenant (278495) | 14.7 |  |  |  | 14.7 | 25.5 | 14.3 | 16.6 | 17.3 | 16.0 | 15.6 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 11.4 |  |  |  | 11.4 | 22.7 | 12.0 | 15.5 | 16.3 | 14.4 | 14.4 | top |  |
| 4 | Locket of Forbidden Love (279498) | 16.1 |  |  |  | 16.1 | 19.6 | 16.2 | 21.8 | 21.5 | 17.9 | 18.7 | top, current | yes |
| 5 | Skywarden Pendant (278298) | 9.9 |  |  |  | 9.9 | 21.1 | 10.9 | 15.6 | 16.3 | 13.4 | 13.2 | top |  |
| 6 | Horn of Ve'han (275736) | 9.0 |  |  |  | 9.0 | 20.8 | 9.6 | 12.2 | 13.5 | 9.6 | 9.3 | top, guide |  |
| 7 | Gorget of Remorse (278475) | 13.5 |  |  |  | 13.5 | 19.5 | 12.9 | 17.5 | 18.7 | 14.5 | 15.3 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 9.0 |  |  |  | 9.0 | 18.9 | 9.0 | 10.9 | 12.1 | 10.7 | 10.3 | top, guide |  |
| 9 | Star of Mystaria (12103) | 6.3 |  |  |  | 6.3 | 18.4 | 6.4 | 8.7 | 10.0 | 8.4 | 8.0 | top |  |
| 10 | Great Bear's Mark (278323) | 13.7 |  |  |  | 13.7 | 14.8 | 13.8 | 17.2 | 17.7 | 12.5 | 13.1 | top |  |
| 11 | Beads of Ogre Might (22150) | 6.9 |  |  |  | 6.9 | 16.5 | 7.1 | 9.0 | 10.3 | 8.7 | 8.5 | top |  |
| 12 | Shockseed Amulet (278546) | 13.8 |  |  |  | 13.8 | 16.2 | 15.1 | 14.5 | 15.5 | 15.6 | 15.7 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 5.9 |  |  |  | 5.9 | 15.6 | 6.7 | 8.2 | 9.8 | 8.3 | 8.1 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 9.3 |  |  |  | 9.3 | 12.3 | 11.2 | 15.1 | 15.5 | 12.6 | 12.6 | top |  |
| 15 | Pendant of Celerity (22340) | 5.5 |  |  |  | 5.5 | 15.3 | 5.9 | 10.0 | 10.5 | 7.9 | 7.7 | top |  |
| 16 | Oath of Elune (278538) | 12.1 |  |  |  | 12.1 | 13.9 | 14.0 | 14.6 | 15.0 | 10.1 | 10.0 | top |  |
| 17 | Sentimental Locket (276740) | 5.4 |  |  |  | 5.4 | 14.4 | 5.6 | 7.1 | 8.3 | 6.6 | 6.3 | top |  |
| 18 | Riptide Pendant (278933) | 11.4 |  |  |  | 11.4 | 13.8 | 11.9 | 12.0 | 12.5 | 12.4 | 12.8 | top |  |
| 19 | Whisperchain Amulet (278453) | 11.5 |  |  |  | 11.5 | 13.8 | 12.8 | 12.1 | 13.3 | 12.9 | 12.9 | top |  |
| 20 | Talisman of Evasion (13177) | 8.7 |  |  |  | 8.7 | 9.7 | 10.0 | 12.7 | 11.5 | 5.7 | 5.5 | top, guide |  |
| 21 | Orb of the Darkmoon (19426) | 11.2 |  |  |  | 11.2 | 12.6 | 12.1 | 11.7 | 12.4 | 12.3 | 12.2 | top, guide |  |
| 22 | Evil Eye Pendant (18381) | 7.7 |  |  |  | 7.7 | 8.7 | 9.0 | 12.6 | 11.7 | 7.0 | 6.8 | top |  |
| 23 | Eskhandar's Collar (18205) | 9.6 |  |  |  | 9.6 | 11.9 | 10.3 | 10.3 | 10.9 | 10.9 | 11.1 | top |  |
| 24 | Seed of Unreason (278271) | 9.3 |  |  |  | 9.3 | 11.1 | 8.9 | 9.4 | 9.1 | 9.3 | 9.4 | top |  |
| 25 | Artifact Seeker's Pendant (277202) | 7.3 |  |  |  | 7.3 | 9.4 | 8.7 | 10.1 | 11.1 | 9.5 | 9.6 | top |  |
| 26 | Emberfury Talisman (12929) | 9.0 |  |  |  | 9.0 | 11.0 | 9.4 | 9.4 | 9.7 | 9.9 | 10.2 | top |  |
| 27 | Scout's Medallion (19534) | 5.8 |  |  |  | 5.8 | 8.1 | 7.5 | 10.4 | 10.9 | 8.6 | 8.5 | top |  |
| 28 | Umbrinoth's Heart (278913) | 8.9 |  |  |  | 8.9 | 10.4 | 9.7 | 9.3 | 10.0 | 10.0 | 9.7 | top |  |
| 30 | Verek's Collar (11755) | 8.1 |  |  |  | 8.1 | 9.2 | 9.2 | 9.9 | 9.6 | 5.8 | 5.8 | top, guide |  |
| 32 | Beads of Ogre Mojo (22149) | 7.9 |  |  |  | 7.9 | 9.3 | 8.1 | 8.1 | 8.5 | 8.4 | 8.2 | guide |  |
| 35 | Archlight Talisman (15856) | 7.5 |  |  |  | 7.5 | 8.9 | 7.8 | 7.7 | 8.3 | 8.2 | 7.9 | guide |  |
| 40 | Medallion of Grand Marshal Morris (13091) | 7.3 |  |  |  | 7.3 | 7.0 | 8.2 | 8.6 | 8.4 | 4.2 | 4.0 | guide |  |
| 91 | Drakefire Amulet (16309) | 2.2 |  |  |  | 2.2 | 3.0 | 2.8 | 2.6 | 3.4 | 3.2 | 3.3 | guide |  |
| 92 | Lei of Lilies (1315) | 2.3 |  |  |  | 2.3 | 2.9 | 3.3 | 2.7 | 3.3 | 3.3 | 3.3 | unvalued: unmodelled use |  |
| 98 | Lady Alizabeth's Pendant (13002) | 1.9 |  |  |  | 1.9 | 2.3 | 2.7 | 2.2 | 2.6 | 2.7 | 2.7 | guide |  |

## shoulder (51 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Spaulders (280929) | 29.2 |  |  | 0.2 | 29.4 | 42.3 | 31.2 | 32.3 | 33.3 | 32.4 | 32.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Thundercrest Pauldrons (278297) | 34.2 |  |  |  | 34.2 | 37.5 | 36.7 | 42.2 | 41.5 | 34.2 | 35.3 | top, current | yes |
| 3 | Pauldrons of Shattered Summits (278915) | 29.0 |  |  |  | 29.0 | 42.0 | 30.2 | 32.0 | 31.5 | 31.4 | 32.1 | top |  |
| 4 | Auroral Epaulets (278607) | 20.8 |  |  |  | 20.8 | 40.7 | 20.4 | 24.5 | 25.7 | 23.4 | 22.9 | top |  |
| 5 | Deepburn Mantle (278946) | 23.9 |  |  |  | 23.9 | 40.0 | 24.3 | 27.1 | 28.6 | 27.0 | 26.9 | top |  |
| 6 | Pit Lord Pauldrons (278613) | 33.0 |  |  |  | 33.0 | 34.9 | 34.2 | 39.0 | 38.3 | 31.3 | 32.6 | top |  |
| 7 | Pauldrons of the Hollow God (278431) | 22.8 |  |  |  | 22.8 | 38.6 | 23.4 | 25.9 | 27.2 | 25.8 | 25.2 | top |  |
| 8 | Justice Pauldrons (280942) | 29.5 |  |  | 3.4 | 32.9 | 35.9 | 36.2 | 34.8 | 35.4 | 34.3 | 34.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 9 | Justice Spaulders (273910) | 24.9 |  |  | 0.2 | 25.2 | 35.8 | 26.7 | 27.6 | 28.4 | 27.7 | 27.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Pauldrons of Zin-Azshari (278526) | 31.7 |  |  |  | 31.7 | 35.0 | 32.7 | 35.2 | 35.1 | 32.9 | 33.7 | top |  |
| 11 | Premier General's Scaled Pauldrons (274241) | 27.1 |  |  | 2.9 | 30.0 | 34.0 | 33.2 | 31.9 | 33.2 | 33.3 | 33.6 | top |  |
| 12 | Lightforge Spaulders (16729) | 20.1 |  |  | 2.9 | 23.0 | 33.9 | 25.1 | 27.1 | 28.2 | 26.7 | 26.7 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Spaulders of the King's Hunt (278410) | 19.6 |  |  |  | 19.6 | 33.4 | 22.1 | 27.6 | 28.7 | 25.0 | 24.6 | top |  |
| 14 | Dreamless Sky Epaulets (278441) | 18.6 |  |  |  | 18.6 | 33.3 | 18.7 | 21.4 | 23.0 | 21.2 | 20.6 | top |  |
| 15 | Defiler's Plate Spaulders (20212) | 24.4 |  |  | 2.0 | 26.4 | 30.9 | 30.3 | 32.7 | 33.3 | 31.1 | 31.6 | top |  |
| 16 | Mantle of Desire (278968) | 26.6 |  |  |  | 26.6 | 32.3 | 28.5 | 28.0 | 29.1 | 28.0 | 28.0 | top |  |
| 17 | Skyhowl Spaulder (278959) | 21.9 |  |  |  | 21.9 | 32.2 | 23.2 | 24.0 | 24.8 | 24.2 | 23.9 | top |  |
| 18 | Justice Pauldrons (273918) | 25.7 |  |  | 3.4 | 29.2 | 31.8 | 32.1 | 30.8 | 31.3 | 30.5 | 30.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 19 | Justice Epaulets (280935) | 26.4 |  |  | 0.9 | 27.4 | 31.2 | 29.9 | 28.6 | 28.6 | 29.7 | 30.1 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Drake Root Pauldrons (278394) | 24.7 |  |  |  | 24.7 | 28.9 | 28.5 | 30.7 | 30.9 | 29.0 | 29.5 | top |  |
| 21 | Defiler's Lamellar Spaulders (20184) | 24.3 |  |  |  | 24.3 | 28.9 | 27.7 | 30.3 | 30.4 | 28.5 | 28.7 | top |  |
| 22 | Darkspear Mantle (272107) | 26.2 |  |  |  | 26.2 | 30.2 | 29.2 | 28.0 | 28.8 | 29.4 | 29.8 | top |  |
| 23 | Soulforge Pauldrons (226987) | 24.0 |  |  | 2.7 | 26.7 | 28.0 | 28.8 | 30.0 | 29.2 | 24.7 | 25.2 | top, guide |  |
| 24 | Soulforge Spaulders (226969) | 23.8 |  |  | 2.7 | 26.5 | 28.9 | 27.2 | 29.8 | 29.6 | 27.5 | 28.2 | top, guide |  |
| 25 | Premier General's Lamellar Pauldrons (274255) | 22.5 |  |  | 2.9 | 25.5 | 29.7 | 28.0 | 27.3 | 28.5 | 28.8 | 28.6 | top |  |
| 26 | Darkspear Spaulders (272108) | 25.1 |  |  |  | 25.1 | 29.4 | 28.3 | 27.1 | 28.2 | 28.5 | 29.2 | top |  |
| 27 | Patient Terror Pauldrons (278425) | 25.1 |  |  |  | 25.1 | 29.3 | 27.4 | 26.5 | 26.9 | 27.7 | 27.9 | top |  |
| 28 | Darkspear Epaulets (272106) | 20.4 |  |  |  | 20.4 | 25.6 | 23.8 | 28.9 | 28.6 | 25.5 | 25.8 | top |  |
| 29 | Doomwarden Spaulders (278987) | 23.2 |  |  |  | 23.2 | 24.9 | 24.2 | 28.1 | 28.6 | 21.4 | 22.1 | top |  |
| 30 | Stockade Pauldrons (14552) | 24.6 |  |  |  | 24.6 | 26.3 | 27.7 | 27.0 | 27.2 | 23.4 | 23.4 | top, guide |  |
| 31 | Savage Gladiator Shoulders (277117) | 14.5 |  |  | 2.0 | 16.6 | 27.3 | 18.1 | 19.3 | 21.0 | 19.6 | 19.6 | set partner |  |
| 32 | Premier Scaled Shoulders (274233) | 19.8 |  |  | 4.6 | 24.4 | 27.2 | 26.9 | 25.8 | 26.7 | 26.8 | 27.1 | top |  |
| 34 | Spaulders of Valor (16733) | 20.6 |  |  | 1.6 | 22.2 | 25.0 | 25.4 | 26.4 | 26.7 | 24.0 | 24.3 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Justice Epaulets (273914) | 22.3 |  |  | 0.9 | 23.2 | 26.5 | 25.3 | 24.3 | 24.1 | 25.2 | 25.5 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 43 | Slamshot Shoulders (13166) | 17.7 |  |  |  | 17.7 | 24.4 | 20.2 | 20.0 | 21.5 | 20.9 | 21.0 | guide |  |
| 47 | Bile-etched Spaulders (18384) | 21.4 |  |  |  | 21.4 | 23.1 | 23.4 | 23.1 | 22.7 | 20.3 | 20.5 | guide |  |
| 48 | Ebonsteel Spaulders (12557) | 18.9 |  |  |  | 18.9 | 22.1 | 22.0 | 22.8 | 23.2 | 22.2 | 22.5 | guide |  |
| 52 | Warder's Pauldrons (250578) | 19.9 |  |  |  | 19.9 | 20.8 | 22.2 | 21.9 | 21.7 | 17.9 | 17.9 | guide |  |
| 53 | Soulforge Epaulets (226979) | 17.2 |  |  | 2.7 | 19.8 | 22.0 | 22.0 | 20.9 | 20.9 | 21.7 | 21.7 | set partner |  |
| 54 | Blessed Plate Pauldrons (250586) | 16.4 |  |  | 3.9 | 20.3 | 21.9 | 21.7 | 21.1 | 21.1 | 21.5 | 21.7 | set partner |  |
| 79 | Shadowcraft Spaulders (16708) | 10.5 |  |  | 1.3 | 11.8 | 16.7 | 14.2 | 18.8 | 19.1 | 15.8 | 15.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Beaststalker's Mantle (16679) | 12.6 |  |  | 1.6 | 14.2 | 17.1 | 16.8 | 18.2 | 18.9 | 17.5 | 17.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Imperial Plate Shoulders (12428) | 13.2 |  |  | 2.6 | 15.8 | 17.5 | 17.5 | 16.8 | 17.2 | 17.3 | 17.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 96 | Stormshroud Shoulders (15058) | 13.3 |  |  | 1.4 | 14.7 | 17.6 | 16.3 | 16.7 | 16.5 | 14.4 | 14.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 112 | Pauldrons of Elements (16669) | 11.4 |  |  | 2.8 | 14.2 | 16.2 | 16.0 | 15.0 | 15.8 | 16.1 | 16.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Dreadmist Mantle (16701) | 10.2 |  |  | 2.7 | 13.0 | 15.0 | 13.7 | 13.5 | 14.4 | 14.2 | 13.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Wildheart Spaulders (16718) | 9.2 |  |  | 3.7 | 12.9 | 14.6 | 13.6 | 13.3 | 13.6 | 13.8 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Magister's Mantle (16689) | 8.0 |  |  | 2.7 | 10.7 | 12.4 | 10.8 | 10.8 | 11.1 | 11.2 | 10.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Defias Enforcer's Shoulderpads (276741) | 10.4 |  |  |  | 10.4 | 12.3 | 11.4 | 11.2 | 11.9 | 11.8 | 11.9 | unvalued: set not in the sim |  |
| 189 | Devout Mantle (16695) | 5.9 |  |  | 2.7 | 8.7 | 9.9 | 8.8 | 8.7 | 8.7 | 9.0 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 237 | Twilight Cultist Mantle (20406) | 1.2 |  |  |  | 1.2 | 1.3 | 1.3 | 1.3 | 1.2 | 1.3 | 1.3 | unvalued: set not in the sim |  |

## back (29 of 1466 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 15.2 |  |  |  | 15.2 | 26.7 | 15.4 | 17.4 | 18.8 | 17.3 | 16.9 | top |  |
| 2 | Omenfur Pelt (278962) | 11.5 |  |  |  | 11.5 | 25.7 | 13.2 | 19.2 | 20.5 | 16.3 | 16.0 | top, current | yes |
| 3 | Eskhandar's Pelt (18204) | 12.7 |  |  |  | 12.7 | 23.6 | 13.1 | 15.0 | 16.1 | 15.0 | 15.0 | top |  |
| 4 | Cloak of the Unerring (278412) | 12.5 |  |  |  | 12.5 | 23.5 | 13.6 | 16.8 | 18.3 | 15.7 | 15.7 | top |  |
| 5 | Regent's Veil (278550) | 12.8 |  |  |  | 12.8 | 23.1 | 14.2 | 15.8 | 17.8 | 14.4 | 14.3 | top |  |
| 6 | Decayer's Drape (278270) | 12.4 |  |  |  | 12.4 | 22.2 | 13.8 | 14.6 | 16.4 | 15.1 | 14.8 | top |  |
| 7 | Cloak of the Verdant Conclave (278446) | 16.7 |  |  |  | 16.7 | 17.1 | 16.0 | 21.6 | 21.1 | 13.9 | 14.8 | top |  |
| 8 | Arcanoweave Cloak (272411) | 11.2 |  |  |  | 11.2 | 20.9 | 10.8 | 12.9 | 13.4 | 12.3 | 12.0 | top, guide |  |
| 9 | Stalwart Cloak (272415) | 8.6 |  |  |  | 8.6 | 18.6 | 9.6 | 11.0 | 12.7 | 11.1 | 10.9 | top, guide |  |
| 10 | Howler's Furs (272414) | 8.5 |  |  |  | 8.5 | 18.2 | 8.8 | 10.6 | 12.0 | 10.4 | 10.3 | top |  |
| 11 | Drape of the Black March (278917) | 14.3 |  |  |  | 14.3 | 17.3 | 14.7 | 14.9 | 14.9 | 15.4 | 15.5 | top |  |
| 12 | Shifting Cloak (18511) | 10.1 |  |  |  | 10.1 | 13.2 | 12.4 | 16.4 | 16.1 | 11.3 | 11.2 | top, guide |  |
| 13 | Sapphiron Drape (17078) | 13.9 |  |  |  | 13.9 | 16.1 | 14.2 | 14.3 | 14.6 | 14.7 | 14.5 | top |  |
| 14 | Shroud of Bygone Thrones (278514) | 10.2 |  |  |  | 10.2 | 13.1 | 11.6 | 13.7 | 14.4 | 12.6 | 12.5 | top |  |
| 15 | Drape of the Black Thorn (278215) | 11.7 |  |  |  | 11.7 | 14.2 | 12.6 | 12.5 | 13.2 | 13.1 | 13.4 | top |  |
| 16 | Phantom Commander Cloak (278259) | 7.6 |  |  |  | 7.6 | 10.2 | 9.3 | 14.1 | 13.6 | 10.6 | 10.5 | top |  |
| 17 | Cloak of Wild Majesty (280205) | 9.4 |  |  |  | 9.4 | 13.9 | 10.7 | 10.4 | 12.9 | 11.0 | 10.4 | top |  |
| 18 | Cloak of Flames (3475) | 4.1 |  |  |  | 4.1 | 13.0 | 3.9 | 5.8 | 6.5 | 5.4 | 5.3 | top |  |
| 19 | Stoneskin Gargoyle Cape (13397) | 8.6 |  |  |  | 8.6 | 10.9 | 10.3 | 11.6 | 12.4 | 11.0 | 11.0 | top |  |
| 20 | Shadow Prowler's Cloak (22269) | 6.8 |  |  |  | 6.8 | 9.1 | 8.6 | 11.6 | 12.0 | 9.6 | 9.6 | top |  |
| 21 | Cloak of the Tidemistress (276737) | 6.3 |  |  |  | 6.3 | 11.8 | 7.2 | 7.8 | 9.0 | 8.1 | 8.0 | top, guide |  |
| 22 | Fel Cape (279269) | 9.4 |  |  |  | 9.4 | 11.8 | 10.5 | 10.2 | 11.1 | 11.1 | 11.3 | top, guide |  |
| 23 | Regal Direhorn Drape (280045) | 9.9 |  |  |  | 9.9 | 11.3 | 10.7 | 10.4 | 11.2 | 10.9 | 10.9 | top, guide |  |
| 26 | Cape of the Black Baron (13340) | 6.5 |  |  |  | 6.5 | 8.3 | 7.6 | 10.8 | 10.5 | 8.4 | 8.4 | top |  |
| 27 | Hide of the Wild (18510) | 9.3 |  |  |  | 9.3 | 10.8 | 9.7 | 9.6 | 10.1 | 10.0 | 9.8 | top |  |
| 29 | Chromatic Cloak (18509) | 8.9 |  |  |  | 8.9 | 10.7 | 10.1 | 9.3 | 10.3 | 10.1 | 10.2 | top |  |
| 33 | Redoubt Cloak (18495) | 8.2 |  |  |  | 8.2 | 8.8 | 9.7 | 9.6 | 10.2 | 7.1 | 6.9 | guide |  |
| 34 | Frostwolf Advisor's Cloak (19085) | 8.8 |  |  |  | 8.8 | 10.2 | 9.7 | 9.4 | 10.2 | 9.9 | 9.9 | top |  |
| 55 | Bloodmoon Cloak (12967) | 6.5 |  |  |  | 6.5 | 7.4 | 7.8 | 7.6 | 8.5 | 6.9 | 6.8 | guide |  |

## chest (53 of 3265 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dynastic Breastplate (279486) | 37.1 |  |  |  | 37.1 | 53.6 | 39.9 | 41.4 | 42.5 | 41.8 | 42.6 | top |  |
| 2 | Justice Chestguard (280941) | 41.0 |  |  | 3.4 | 44.4 | 45.9 | 47.5 | 50.5 | 48.4 | 39.6 | 40.7 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Convergence Plate (278500) | 45.2 |  |  |  | 45.2 | 50.2 | 47.2 | 49.9 | 50.1 | 47.6 | 48.6 | top | yes |
| 4 | Justice Breastplate (280928) | 41.3 |  |  | 0.2 | 41.5 | 45.8 | 42.9 | 46.8 | 46.8 | 43.2 | 44.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Blightbark Hauberk (278251) | 29.1 |  |  |  | 29.1 | 46.2 | 30.9 | 33.0 | 34.5 | 33.1 | 32.7 | top |  |
| 6 | Ritualforged Breastplate (280210) | 33.0 |  |  |  | 33.0 | 46.0 | 35.0 | 36.1 | 37.8 | 36.6 | 36.6 | top |  |
| 7 | Scarletfang Vest (278935) | 24.2 |  |  |  | 24.2 | 45.9 | 25.5 | 41.0 | 40.9 | 30.8 | 31.1 | top |  |
| 8 | Warden's Resolve (278979) | 39.7 |  |  |  | 39.7 | 43.2 | 45.3 | 43.2 | 44.0 | 42.5 | 42.6 | top, current |  |
| 9 | Warplate of Burden (278452) | 36.8 |  |  |  | 36.8 | 42.6 | 40.3 | 44.3 | 42.5 | 40.9 | 41.9 | top |  |
| 10 | Soulforge Chestguards (226992) | 35.7 |  |  | 2.7 | 38.3 | 42.1 | 40.6 | 43.4 | 43.9 | 39.2 | 39.7 | top, guide |  |
| 11 | Robe of Withered Boughs (278236) | 23.7 |  |  |  | 23.7 | 43.7 | 23.9 | 27.6 | 29.6 | 27.1 | 26.5 | top |  |
| 12 | Soulforge Breastplate (226973) | 35.5 |  |  | 2.7 | 38.2 | 43.3 | 40.6 | 39.8 | 39.8 | 40.8 | 41.1 | top |  |
| 13 | Premier Warlord's Scaled Chestplate (274238) | 34.4 |  |  | 2.9 | 37.3 | 43.2 | 41.4 | 39.8 | 41.2 | 41.7 | 42.3 | top |  |
| 14 | Vest of the Lightless Sky (278509) | 27.9 |  |  |  | 27.9 | 42.4 | 30.1 | 35.8 | 36.5 | 33.1 | 33.6 | top |  |
| 15 | Premier Warlord's Lamellar Chestplate (274252) | 32.4 |  |  | 2.9 | 35.3 | 41.3 | 38.6 | 37.8 | 39.0 | 39.7 | 39.6 | top |  |
| 16 | Justice Tunic (280934) | 34.0 |  |  | 0.9 | 34.9 | 40.0 | 37.8 | 36.4 | 36.5 | 37.7 | 38.0 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Breastplate of the Chromatic Flight (12895) | 32.6 |  |  |  | 32.6 | 37.2 | 37.5 | 39.4 | 39.9 | 35.7 | 36.3 | top, guide |  |
| 18 | Cuirass of the Broken Oath (278275) | 29.3 |  |  |  | 29.3 | 36.7 | 33.2 | 38.3 | 38.2 | 35.4 | 35.5 | top |  |
| 19 | Tunic of the Restless (278449) | 20.8 |  |  |  | 20.8 | 37.1 | 24.9 | 32.6 | 34.8 | 28.4 | 27.9 | top |  |
| 20 | Ironoak Breastplate (278207) | 32.1 |  |  |  | 32.1 | 35.2 | 37.1 | 35.7 | 36.8 | 32.4 | 32.7 | top |  |
| 21 | Wildfang Chainmail (278544) | 23.2 |  |  |  | 23.2 | 37.0 | 26.2 | 32.2 | 33.1 | 29.1 | 28.7 | top |  |
| 22 | Breastplate of the Drowned Moon (278931) | 31.8 |  |  |  | 31.8 | 36.8 | 33.1 | 32.8 | 32.6 | 33.7 | 33.7 | top |  |
| 23 | Breastplate of Bloodthirst (12757) | 22.7 |  |  |  | 22.7 | 36.7 | 26.1 | 33.6 | 35.1 | 29.5 | 29.5 | top |  |
| 26 | Doomseer Breastplate (278956) | 32.6 |  |  |  | 32.6 | 36.1 | 36.2 | 34.4 | 33.5 | 35.4 | 36.0 | top |  |
| 27 | Chain of the Dark Elder (278314) | 29.9 |  |  |  | 29.9 | 34.6 | 31.8 | 35.7 | 34.7 | 32.7 | 32.8 | top |  |
| 30 | Aerieguard Breastplate (278296) | 30.2 |  |  |  | 30.2 | 34.2 | 33.0 | 31.6 | 31.7 | 32.8 | 32.6 | top |  |
| 31 | Savage Gladiator Chain (11726) | 26.2 |  |  | 2.0 | 28.3 | 33.8 | 31.2 | 33.7 | 33.8 | 32.4 | 33.1 | top |  |
| 33 | Onyxia Scale Breastplate (15141) | 28.2 |  |  |  | 28.2 | 33.6 | 31.4 | 33.8 | 33.2 | 32.3 | 32.5 | top |  |
| 34 | Enriched Thorium Breastplate (250595) | 29.5 |  |  |  | 29.5 | 31.9 | 33.3 | 32.2 | 32.7 | 29.4 | 29.5 | top, guide |  |
| 35 | Deathbone Chestplate (14624) | 27.5 |  |  | 2.5 | 30.0 | 31.1 | 33.3 | 33.1 | 32.1 | 26.0 | 25.8 | top, guide |  |
| 36 | Ornate Adamantium Breastplate (15413) | 29.2 |  |  |  | 29.2 | 31.5 | 33.2 | 32.2 | 32.1 | 28.6 | 28.7 | top, guide |  |
| 37 | Premier Scaled Breastplate (274230) | 24.6 |  |  | 4.6 | 29.2 | 33.2 | 32.3 | 31.0 | 32.0 | 32.4 | 32.7 | set partner |  |
| 41 | Lightforge Breastplate (16726) | 25.4 |  |  | 2.9 | 28.3 | 32.3 | 31.2 | 30.0 | 30.4 | 31.2 | 31.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Breastplate of Valor (16730) | 25.0 |  |  | 1.6 | 26.6 | 30.6 | 30.9 | 31.3 | 31.9 | 31.1 | 31.6 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Soulforge Embrace (226984) | 25.5 |  |  | 2.7 | 28.2 | 31.6 | 31.5 | 29.8 | 30.4 | 31.3 | 31.3 | set partner |  |
| 44 | Enchanted Thorium Breastplate (12618) | 27.4 |  |  |  | 27.4 | 29.8 | 31.3 | 30.2 | 30.8 | 27.4 | 27.7 | guide |  |
| 47 | Energized Chestplate (18312) | 27.4 |  |  |  | 27.4 | 31.1 | 30.2 | 29.0 | 29.7 | 30.1 | 30.3 | guide |  |
| 49 | Blessed Plate Chest (250594) | 23.9 |  |  | 3.9 | 27.7 | 30.2 | 29.8 | 28.9 | 28.8 | 29.3 | 29.8 | set partner |  |
| 57 | Beaststalker's Tunic (16674) | 19.5 |  |  | 1.6 | 21.2 | 25.7 | 24.4 | 28.0 | 28.2 | 25.7 | 25.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Shadowcraft Tunic (16721) | 15.3 |  |  | 1.3 | 16.6 | 27.4 | 19.7 | 26.0 | 26.6 | 22.3 | 22.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Vest of Elements (16666) | 21.6 |  |  | 2.8 | 24.4 | 27.3 | 26.2 | 25.3 | 25.9 | 26.3 | 26.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Bloodmail Hauberk (14611) | 18.6 |  |  | 2.9 | 21.6 | 25.5 | 23.1 | 23.8 | 23.7 | 21.7 | 21.4 | set partner |  |
| 77 | Imperial Plate Chest (12422) | 19.9 |  |  | 2.6 | 22.5 | 25.1 | 25.2 | 24.0 | 24.7 | 24.9 | 25.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 108 | Defias Enforcer's Chest (287020) | 14.5 |  |  |  | 14.5 | 18.2 | 17.1 | 21.3 | 21.6 | 18.4 | 18.6 | unvalued: set not in the sim |  |
| 111 | Stormshroud Armor (15056) | 16.3 |  |  | 1.4 | 17.7 | 20.9 | 18.5 | 19.4 | 17.9 | 16.6 | 17.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 134 | The Postmaster's Tunic (13388) | 13.8 |  |  | 3.1 | 16.9 | 19.2 | 17.8 | 17.4 | 18.0 | 18.1 | 17.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Cadaverous Armor (14637) | 13.2 |  |  | 1.5 | 14.8 | 16.6 | 16.0 | 16.1 | 16.5 | 15.0 | 15.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 174 | Magister's Robes (16688) | 11.4 |  |  | 2.7 | 14.1 | 16.3 | 14.5 | 14.4 | 14.6 | 14.9 | 14.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Wildheart Vest (16706) | 10.2 |  |  | 3.7 | 13.9 | 15.7 | 15.2 | 14.5 | 14.8 | 15.3 | 15.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Devout Robe (16690) | 9.9 |  |  | 2.7 | 12.7 | 14.7 | 13.5 | 13.1 | 13.6 | 13.9 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Dreadmist Robe (16700) | 8.5 |  |  | 2.7 | 11.2 | 13.4 | 13.1 | 12.0 | 13.5 | 13.5 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 240 | Dragonscale Breastplate (8367) | 10.4 |  |  |  | 10.4 | 11.0 | 12.2 | 10.8 | 11.6 | 11.4 | 11.3 | unvalued: unmodelled use |  |
| 305 | Twilight Cultist Robe (20407) | 1.6 |  |  |  | 1.6 | 1.7 | 1.8 | 1.7 | 1.6 | 1.7 | 1.7 | unvalued: set not in the sim |  |

## wrist (46 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 24.9 |  |  |  | 24.9 | 34.8 | 27.0 | 28.1 | 29.2 | 26.2 | 26.1 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 13.3 |  |  |  | 13.3 | 29.3 | 15.1 | 21.6 | 23.0 | 18.5 | 18.2 | top |  |
| 3 | Destructive Bindings (278948) | 13.8 |  |  |  | 13.8 | 29.2 | 15.8 | 20.0 | 23.4 | 18.2 | 17.7 | top |  |
| 4 | Kindred Bands (278499) | 15.6 |  |  |  | 15.6 | 28.0 | 17.7 | 23.2 | 24.2 | 20.5 | 20.1 | top |  |
| 5 | Bracers of Borrowed Power (280211) | 22.2 |  |  |  | 22.2 | 25.8 | 24.3 | 25.7 | 25.9 | 24.9 | 25.0 | top |  |
| 6 | Battleborn Armbraces (12936) | 13.9 |  |  |  | 13.9 | 24.1 | 14.4 | 16.1 | 15.9 | 15.7 | 15.9 | top |  |
| 7 | Armplates of Dominion (278685) | 20.3 |  |  |  | 20.3 | 22.2 | 20.7 | 23.8 | 23.7 | 20.9 | 22.0 | top |  |
| 8 | Vambraces of Echoing Stone (279494) | 20.7 |  |  |  | 20.7 | 23.8 | 21.5 | 21.4 | 21.3 | 21.9 | 22.0 | top |  |
| 9 | Bracers of Royal Authority (278549) | 16.5 |  |  |  | 16.5 | 22.8 | 17.9 | 18.3 | 19.0 | 18.4 | 18.8 | top |  |
| 10 | Dreamsap Wristguards (278542) | 12.3 |  |  |  | 12.3 | 22.4 | 12.7 | 14.3 | 15.2 | 14.2 | 13.9 | top |  |
| 11 | Stillwind's Bindings (278502) | 11.1 |  |  |  | 11.1 | 22.4 | 12.8 | 17.5 | 18.7 | 15.2 | 15.1 | top |  |
| 12 | Moonwake Bands (278210) | 12.2 |  |  |  | 12.2 | 22.2 | 13.0 | 14.4 | 15.6 | 14.5 | 14.3 | top |  |
| 13 | Bearclaw Bracers (278322) | 18.6 |  |  |  | 18.6 | 21.7 | 20.4 | 19.8 | 20.3 | 20.6 | 21.1 | top |  |
| 14 | Spike Crested Bracers (280061) | 12.5 |  |  |  | 12.5 | 21.7 | 13.6 | 14.8 | 15.9 | 14.8 | 14.9 | top, guide |  |
| 15 | Vambraces of Bound Spirit (278445) | 18.5 |  |  |  | 18.5 | 20.5 | 21.3 | 21.5 | 21.5 | 17.8 | 18.1 | top |  |
| 16 | Gargantuan Wristguards (280010) | 12.7 |  |  |  | 12.7 | 21.1 | 14.1 | 15.0 | 16.0 | 15.1 | 15.1 | top, guide |  |
| 17 | Soulforge Bracers (226970) | 15.0 |  |  | 2.7 | 17.7 | 19.7 | 18.9 | 18.4 | 18.8 | 18.9 | 19.0 | top, guide |  |
| 18 | Slashclaw Bracers (13211) | 9.5 |  |  |  | 9.5 | 19.7 | 10.8 | 13.7 | 14.4 | 12.5 | 12.4 | top |  |
| 19 | Astral Bindings (278300) | 15.5 |  |  |  | 15.5 | 16.7 | 16.2 | 19.1 | 19.6 | 14.4 | 15.0 | top |  |
| 20 | Deepwell Armguards (278657) | 14.3 |  |  |  | 14.3 | 19.4 | 16.5 | 15.8 | 18.2 | 16.6 | 16.1 | top |  |
| 21 | Berserker Bracers (19578) | 15.8 |  |  |  | 15.8 | 18.5 | 17.9 | 19.0 | 19.3 | 18.2 | 18.6 | top |  |
| 22 | Blackmist Armguards (12966) | 9.2 |  |  |  | 9.2 | 19.1 | 10.3 | 11.5 | 13.5 | 11.7 | 11.4 | top, guide |  |
| 24 | Soulforge Wristguards (226985) | 14.5 |  |  | 2.7 | 17.1 | 19.0 | 19.0 | 18.4 | 19.0 | 17.8 | 17.8 | top, guide |  |
| 25 | Premier Legionnaire's Scaled Armguards (274234) | 15.2 |  |  |  | 15.2 | 17.9 | 17.4 | 16.5 | 17.7 | 17.5 | 17.7 | top |  |
| 27 | Bracers of Natural Order (278458) | 15.4 |  |  |  | 15.4 | 17.7 | 16.4 | 16.1 | 16.7 | 16.6 | 16.7 | top |  |
| 28 | Premier Legionnaire's Lamellar Armguards (274248) | 15.0 |  |  |  | 15.0 | 17.7 | 17.1 | 16.2 | 17.4 | 17.4 | 17.3 | top |  |
| 29 | Stormroot Bindings (278213) | 15.4 |  |  |  | 15.4 | 17.2 | 16.4 | 15.8 | 16.2 | 16.4 | 16.3 | top |  |
| 30 | Vigorsteel Vambraces (13951) | 12.1 |  |  |  | 12.1 | 17.1 | 14.4 | 15.6 | 16.7 | 15.3 | 15.4 | guide |  |
| 31 | Forest Stalker's Bracers (19587) | 10.9 |  |  |  | 10.9 | 13.9 | 12.9 | 16.7 | 16.8 | 14.1 | 14.2 | top |  |
| 32 | Lightforge Bracers (16722) | 11.5 |  |  | 2.9 | 14.3 | 16.5 | 15.9 | 16.4 | 16.8 | 16.2 | 16.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Berserker Bracers (19580) | 13.6 |  |  |  | 13.6 | 15.9 | 15.4 | 16.4 | 16.6 | 15.7 | 16.0 | top |  |
| 35 | Warder's Wristguards (250583) | 14.5 |  |  |  | 14.5 | 15.3 | 16.3 | 16.1 | 16.0 | 12.9 | 12.9 | top, guide |  |
| 36 | Bracers of Valor (16735) | 12.1 |  |  | 1.6 | 13.6 | 15.4 | 15.6 | 15.6 | 16.1 | 14.9 | 15.1 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Blessed Plate Bracers (250590) | 10.6 |  |  | 3.9 | 14.4 | 15.6 | 15.4 | 15.0 | 15.2 | 15.3 | 15.5 | top, guide |  |
| 42 | Soulforge Bindings (226977) | 11.2 |  |  | 2.7 | 13.8 | 15.2 | 15.2 | 14.5 | 14.5 | 15.0 | 15.0 | set partner |  |
| 46 | Beaststalker's Bindings (16681) | 8.4 |  |  | 1.6 | 10.0 | 12.4 | 12.0 | 14.7 | 14.9 | 12.9 | 12.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Bindings of Elements (16671) | 8.3 |  |  | 2.8 | 11.1 | 14.9 | 12.0 | 12.1 | 12.4 | 12.4 | 12.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Black Steel Bindings (22205) | 11.8 |  |  |  | 11.8 | 13.9 | 13.6 | 14.5 | 14.8 | 13.9 | 14.2 | guide |  |
| 62 | Gordok Bracers of Power (18533) | 11.7 |  |  |  | 11.7 | 13.2 | 12.9 | 12.5 | 12.7 | 12.8 | 13.1 | guide |  |
| 63 | Iron-Wrought Cuffs (287023) | 11.4 |  |  |  | 11.4 | 11.6 | 13.1 | 12.9 | 12.5 | 9.6 | 9.6 | guide |  |
| 69 | Shadowcraft Bracers (16710) | 6.6 |  |  | 1.3 | 7.9 | 10.1 | 9.6 | 12.5 | 12.6 | 10.5 | 10.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Imperial Plate Bracers (12425) | 8.6 |  |  | 2.6 | 11.2 | 12.4 | 12.3 | 11.9 | 12.2 | 12.2 | 12.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 111 | Dreadmist Bracers (16703) | 6.0 |  |  | 2.7 | 8.7 | 10.1 | 9.4 | 9.1 | 9.7 | 9.6 | 9.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Wildheart Bracers (16714) | 5.4 |  |  | 3.7 | 9.1 | 10.1 | 8.9 | 9.1 | 8.9 | 9.1 | 8.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Bracers (16697) | 4.7 |  |  | 2.7 | 7.4 | 8.3 | 8.0 | 7.7 | 8.0 | 8.1 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | Magister's Bindings (16683) | 3.4 |  |  | 2.7 | 6.2 | 7.0 | 6.9 | 6.4 | 6.9 | 7.0 | 6.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (51 of 2338 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 20.2 |  |  |  | 20.2 | 42.0 | 21.1 | 24.5 | 28.5 | 24.2 | 23.2 | top |  |
| 2 | Justice Gauntlets (280925) | 28.3 |  |  | 0.2 | 28.5 | 41.4 | 30.2 | 31.4 | 32.7 | 31.6 | 31.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Great-Horn Gauntlets (278537) | 27.2 |  |  |  | 27.2 | 40.5 | 29.1 | 30.6 | 31.6 | 30.7 | 31.3 | top |  |
| 4 | Legionmaster's Handgrips (278988) | 26.3 |  |  |  | 26.3 | 39.9 | 28.3 | 29.4 | 31.0 | 30.0 | 30.0 | top |  |
| 5 | Thunderwake Handguards (278510) | 22.5 |  |  |  | 22.5 | 37.5 | 23.8 | 25.8 | 27.8 | 26.1 | 25.7 | top |  |
| 6 | Justice Gauntlets (273909) | 24.3 |  |  | 0.2 | 24.5 | 35.2 | 26.0 | 26.9 | 28.0 | 27.1 | 27.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Justice Handguards (280938) | 28.2 |  |  | 3.4 | 31.7 | 34.6 | 34.2 | 33.4 | 33.7 | 31.7 | 31.5 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 8 | Huntmaster's Gauntlets (278277) | 30.5 |  |  |  | 30.5 | 33.9 | 31.3 | 34.3 | 34.5 | 31.8 | 32.7 | top |  |
| 9 | Talons of the Iron Raven (279503) | 25.5 |  |  |  | 25.5 | 27.6 | 25.4 | 34.4 | 33.6 | 24.0 | 25.3 | top |  |
| 10 | Gloves of Bitter Service (278464) | 23.4 |  |  |  | 23.4 | 34.1 | 24.0 | 29.0 | 29.7 | 21.9 | 22.3 | top |  |
| 11 | Suffocating Gauntlets (278418) | 26.9 |  |  |  | 26.9 | 27.1 | 29.2 | 32.4 | 30.8 | 22.3 | 23.7 | top |  |
| 12 | Premier Champion's Scaled Gloves (274236) | 25.0 |  |  | 2.9 | 27.9 | 32.0 | 30.8 | 29.7 | 31.0 | 31.1 | 31.4 | top |  |
| 13 | Justice Handguards (273917) | 24.4 |  |  | 3.4 | 27.8 | 30.4 | 30.0 | 29.3 | 29.7 | 27.9 | 27.8 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 14 | Voone's Vice Grips (13963) | 14.5 |  |  |  | 14.5 | 30.1 | 16.4 | 20.5 | 22.3 | 19.1 | 18.9 | top |  |
| 15 | Soulforge Handguards (226990) | 22.8 |  |  | 2.7 | 25.4 | 27.7 | 27.9 | 28.3 | 27.7 | 24.0 | 24.0 | top, guide |  |
| 16 | Soulforge Gauntlets (226975) | 21.9 |  |  | 2.7 | 24.6 | 28.0 | 26.0 | 25.6 | 25.5 | 26.2 | 26.5 | top, guide |  |
| 17 | Storm Gauntlets (12632) | 16.2 | 1.6 |  |  | 17.8 | 28.0 | 18.6 | 20.1 | 21.0 | 19.9 | 19.8 | top |  |
| 18 | Heavy Thorium Gauntlets (279264) | 24.8 |  |  |  | 24.8 | 26.2 | 27.5 | 27.3 | 26.9 | 22.2 | 22.5 | top, guide |  |
| 19 | Mooncrusher Handguards (278924) | 22.3 |  |  |  | 22.3 | 24.0 | 23.4 | 26.9 | 27.3 | 20.8 | 21.5 | top |  |
| 20 | Raider Gauntlets (272095) | 22.2 |  |  |  | 22.2 | 26.0 | 25.2 | 26.7 | 27.1 | 25.6 | 26.1 | top |  |
| 21 | Premier Champion's Lamellar Gloves (274250) | 20.5 |  |  | 2.9 | 23.5 | 27.0 | 26.5 | 25.1 | 26.8 | 26.7 | 26.7 | top |  |
| 22 | Venomclasp Gauntlets (278938) | 23.2 |  |  |  | 23.2 | 26.8 | 25.7 | 24.8 | 25.3 | 25.9 | 26.3 | top |  |
| 23 | Octofinger Gauntlets (280086) | 16.8 |  |  |  | 16.8 | 26.2 | 19.2 | 20.5 | 21.3 | 18.1 | 18.0 | top |  |
| 24 | Longwatch Handguards (278205) | 18.0 |  |  |  | 18.0 | 22.8 | 20.1 | 25.9 | 24.6 | 21.9 | 21.8 | top |  |
| 25 | Gloves of Stolen Divinity (280209) | 18.9 |  |  |  | 18.9 | 23.8 | 21.4 | 25.8 | 25.8 | 23.0 | 23.4 | top |  |
| 26 | Premier Scaled Gauntlets (274227) | 18.2 |  |  | 4.6 | 22.8 | 25.5 | 25.0 | 24.1 | 25.1 | 25.1 | 25.3 | top |  |
| 27 | Chillhowl's Dominion (279493) | 23.0 |  |  |  | 23.0 | 24.9 | 25.5 | 24.9 | 24.7 | 22.6 | 23.1 | top |  |
| 30 | Stronghold Gauntlets (12639) | 21.2 |  |  |  | 21.2 | 24.5 | 24.1 | 24.2 | 23.8 | 21.9 | 22.4 | top, guide |  |
| 31 | Justice Gloves (280931) | 20.4 |  |  | 0.9 | 21.3 | 24.4 | 23.1 | 22.2 | 22.7 | 23.1 | 23.0 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 32 | Warder's Gloves (250553) | 21.6 |  |  |  | 21.6 | 22.8 | 24.2 | 23.9 | 23.8 | 19.5 | 19.5 | top, guide |  |
| 36 | Gauntlets of Elements (16672) | 11.6 |  |  | 2.8 | 14.4 | 23.3 | 15.1 | 16.3 | 16.7 | 16.2 | 16.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Deathbone Gauntlets (14622) | 18.1 |  |  | 2.5 | 20.6 | 21.8 | 22.8 | 22.6 | 22.3 | 18.7 | 18.5 | guide |  |
| 46 | Sentinel's Gloves (250552) | 19.5 |  |  |  | 19.5 | 20.6 | 22.1 | 21.8 | 21.8 | 17.4 | 17.5 | guide |  |
| 52 | Stormshroud Gloves (21278) | 10.2 |  |  | 1.4 | 11.5 | 21.7 | 11.5 | 13.5 | 13.7 | 13.0 | 13.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 53 | Stonegrip Gauntlets (13072) | 19.2 |  |  |  | 19.2 | 20.2 | 21.6 | 21.3 | 21.1 | 17.3 | 17.4 | guide |  |
| 55 | Gauntlets of Valor (16737) | 17.5 |  |  | 1.6 | 19.1 | 20.8 | 21.3 | 21.3 | 21.1 | 19.5 | 19.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Bloodmail Gauntlets (14615) | 15.4 |  |  | 2.9 | 18.4 | 21.3 | 19.3 | 19.1 | 19.3 | 19.7 | 19.9 | set partner |  |
| 60 | Justice Gloves (273913) | 17.4 |  |  | 0.9 | 18.4 | 21.0 | 19.9 | 19.1 | 19.5 | 19.9 | 19.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 63 | Dreadmist Wraps (16705) | 8.0 |  |  | 2.7 | 10.7 | 20.7 | 11.5 | 12.9 | 14.3 | 13.1 | 12.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Force Imbued Gauntlets (18383) | 16.8 | 1.2 |  |  | 17.9 | 19.1 | 20.5 | 19.9 | 19.8 | 17.3 | 17.3 | guide |  |
| 73 | Blessed Plate Gauntlet (250588) | 13.9 |  |  | 3.9 | 17.7 | 19.5 | 19.5 | 18.7 | 19.3 | 19.4 | 19.6 | set partner |  |
| 74 | Soulforge Fists (226982) | 14.6 |  |  | 2.7 | 17.3 | 19.1 | 19.2 | 18.2 | 18.1 | 18.9 | 18.9 | set partner |  |
| 78 | Lightforge Gauntlets (16724) | 14.0 |  |  | 2.9 | 16.9 | 18.6 | 18.7 | 17.9 | 17.8 | 18.4 | 18.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Savage Gladiator Grips (11730) | 12.0 |  |  | 2.0 | 14.1 | 16.9 | 15.9 | 17.3 | 17.9 | 16.6 | 16.6 | set partner |  |
| 95 | Beaststalker's Gloves (16676) | 11.1 |  |  | 1.6 | 12.7 | 15.5 | 14.9 | 17.2 | 17.2 | 15.7 | 15.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Imperial Plate Gauntlets (250589) | 12.6 |  |  | 2.6 | 15.2 | 16.9 | 16.9 | 16.1 | 16.7 | 16.7 | 17.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 112 | Shadowcraft Gloves (16712) | 10.1 |  |  | 1.3 | 11.4 | 13.9 | 13.5 | 15.9 | 16.1 | 14.3 | 14.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Cadaverous Gloves (14640) | 9.1 |  |  | 1.5 | 10.6 | 11.8 | 11.5 | 11.2 | 11.8 | 11.5 | 11.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 186 | Magister's Gloves (16684) | 7.1 |  |  | 2.7 | 9.8 | 11.1 | 10.5 | 10.1 | 10.4 | 10.6 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Devout Gloves (16692) | 5.9 |  |  | 2.7 | 8.7 | 9.7 | 9.5 | 9.0 | 9.2 | 9.5 | 9.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Wildheart Gloves (16717) | 4.8 |  |  | 3.7 | 8.5 | 8.9 | 9.0 | 8.6 | 8.1 | 8.8 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (49 of 2172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 27.9 |  |  |  | 27.9 | 39.1 | 30.5 | 31.7 | 33.0 | 29.4 | 29.3 | top |  |
| 2 | Girdle of the Drowned (278424) | 25.5 |  |  |  | 25.5 | 37.4 | 27.0 | 28.3 | 29.5 | 28.5 | 28.4 | top |  |
| 3 | Primeval Beast Girdle (278393) | 33.1 |  |  |  | 33.1 | 36.0 | 35.6 | 35.1 | 35.2 | 32.4 | 32.1 | top, current | yes |
| 4 | Wildkeeper's Cord (278204) | 17.7 |  |  |  | 17.7 | 33.9 | 17.5 | 21.0 | 22.7 | 20.8 | 20.1 | top |  |
| 5 | Soulforge Belt (226971) | 20.1 |  |  | 2.7 | 22.7 | 33.9 | 23.9 | 25.3 | 26.3 | 25.3 | 25.3 | top, guide |  |
| 6 | Warbelt of the Wildlord (279497) | 23.2 |  |  |  | 23.2 | 33.6 | 24.6 | 25.7 | 27.3 | 26.0 | 26.1 | top |  |
| 7 | Waistband of Ala'ro (278320) | 21.5 |  |  |  | 21.5 | 33.3 | 22.9 | 24.2 | 26.0 | 24.7 | 24.3 | top |  |
| 8 | Shattering Star Girdle (278303) | 24.2 |  |  |  | 24.2 | 32.6 | 26.6 | 26.7 | 28.1 | 27.7 | 28.2 | top |  |
| 9 | Lover's Guile (278965) | 17.7 |  |  |  | 17.7 | 32.2 | 20.1 | 26.5 | 28.0 | 23.3 | 23.2 | top |  |
| 10 | Fallen World Girdle (278926) | 27.5 |  |  |  | 27.5 | 29.6 | 31.4 | 29.9 | 30.6 | 28.8 | 28.6 | top |  |
| 11 | Moonsplitter Cord (278308) | 17.3 |  |  |  | 17.3 | 30.4 | 18.5 | 25.8 | 25.5 | 21.7 | 21.4 | top |  |
| 12 | Cord of Ancient Burden (278497) | 20.9 |  |  |  | 20.9 | 24.1 | 24.5 | 30.1 | 29.7 | 21.2 | 21.0 | top |  |
| 13 | Worldbreaker Belt (278989) | 26.4 |  |  |  | 26.4 | 29.8 | 27.9 | 27.5 | 27.3 | 27.8 | 28.3 | top |  |
| 14 | Waistguard of Hidden Splendor (278916) | 25.2 |  |  |  | 25.2 | 29.3 | 26.5 | 26.3 | 25.5 | 26.8 | 27.3 | top |  |
| 15 | Brigam Girdle (13142) | 18.1 |  |  |  | 18.1 | 29.2 | 20.0 | 21.1 | 22.7 | 21.4 | 21.6 | top, guide |  |
| 16 | Belt of Fallen Kingdoms (278513) | 24.0 |  |  |  | 24.0 | 26.3 | 27.4 | 27.9 | 27.5 | 22.2 | 22.5 | top |  |
| 17 | Darklash Girdle (278951) | 20.2 |  |  |  | 20.2 | 25.7 | 22.9 | 27.3 | 27.3 | 24.8 | 24.7 | top |  |
| 18 | Lightforge Belt (16723) | 17.3 |  |  | 2.9 | 20.2 | 26.8 | 21.2 | 21.7 | 22.3 | 21.9 | 21.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Webwoven Sash (278659) | 14.5 |  |  |  | 14.5 | 25.6 | 15.1 | 16.8 | 18.6 | 17.1 | 16.6 | top |  |
| 20 | Vindicator's Belt (272404) | 22.8 |  |  |  | 22.8 | 25.4 | 24.5 | 23.8 | 24.2 | 24.3 | 24.7 | top, guide |  |
| 21 | Frost Giant Belt (279517) | 21.9 |  |  |  | 21.9 | 25.2 | 23.6 | 23.1 | 23.1 | 23.6 | 24.3 | top |  |
| 22 | Redeemer's Waistcord (272405) | 21.1 |  |  |  | 21.1 | 24.8 | 23.7 | 22.7 | 23.8 | 24.1 | 24.5 | top |  |
| 23 | Soulforge Waistguard (226986) | 19.5 |  |  | 2.7 | 22.2 | 24.7 | 24.2 | 23.5 | 24.2 | 23.2 | 23.0 | top, guide |  |
| 24 | Girdle of Soothing Winds (278295) | 20.3 |  |  |  | 20.3 | 24.2 | 21.5 | 21.2 | 21.7 | 22.2 | 22.1 | top |  |
| 26 | Defiler's Plate Girdle (20204) | 18.9 |  |  | 2.0 | 20.9 | 23.8 | 22.4 | 22.0 | 22.0 | 22.5 | 23.1 | top |  |
| 27 | Grovemender's Cinch (278392) | 20.2 |  |  |  | 20.2 | 23.8 | 21.1 | 21.0 | 21.0 | 21.6 | 21.6 | top |  |
| 28 | Warder's Waistguard (250573) | 21.4 |  |  |  | 21.4 | 22.6 | 23.7 | 23.5 | 23.3 | 19.5 | 19.4 | top, guide |  |
| 30 | Premier Legionnaire's Scaled Belt (274235) | 20.1 |  |  |  | 20.1 | 23.6 | 22.8 | 21.7 | 23.2 | 23.0 | 23.3 | top |  |
| 31 | Belt of Valor (16736) | 18.4 |  |  | 1.6 | 19.9 | 21.9 | 22.4 | 23.5 | 23.3 | 20.2 | 20.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Premier Legionnaire's Lamellar Belt (274249) | 19.5 |  |  |  | 19.5 | 23.5 | 21.6 | 21.1 | 22.5 | 22.6 | 22.4 | top |  |
| 33 | Starcaller Cord (279489) | 20.2 |  |  |  | 20.2 | 23.1 | 22.3 | 21.2 | 22.5 | 22.5 | 22.2 | top |  |
| 37 | Soulforge Cord (226978) | 16.6 |  |  | 2.7 | 19.3 | 21.8 | 21.0 | 20.2 | 20.2 | 21.0 | 21.1 | set partner |  |
| 41 | Deathbone Girdle (14620) | 16.9 |  |  | 2.5 | 19.4 | 20.7 | 21.6 | 21.3 | 21.3 | 17.9 | 17.7 | guide |  |
| 43 | Sentinel's Waistguard (250572) | 18.8 |  |  |  | 18.8 | 19.9 | 21.0 | 20.8 | 20.8 | 16.8 | 16.9 | guide |  |
| 46 | Bloodmail Belt (14614) | 13.4 |  |  | 2.9 | 16.3 | 19.4 | 18.2 | 20.3 | 20.7 | 19.0 | 19.0 | set partner |  |
| 47 | Justicar's Waistguard (250575) | 18.4 |  |  |  | 18.4 | 20.6 | 20.1 | 19.4 | 20.0 | 20.0 | 20.3 | guide |  |
| 49 | Blessed Plate Belt (250592) | 14.9 |  |  | 3.9 | 18.8 | 20.4 | 20.0 | 19.5 | 19.5 | 19.7 | 20.0 | set partner |  |
| 51 | Officer's Waistguard (250571) | 15.5 |  |  |  | 15.5 | 18.3 | 17.8 | 19.2 | 19.7 | 18.3 | 18.6 | guide |  |
| 79 | Goregasher Support (275623) | 14.6 |  |  |  | 14.6 | 16.7 | 16.6 | 15.6 | 16.5 | 16.4 | 16.8 | guide |  |
| 84 | Clutchlord's Support (275626) | 13.5 |  |  |  | 13.5 | 15.8 | 15.8 | 14.7 | 16.0 | 15.8 | 16.1 | guide |  |
| 89 | Shadowcraft Belt (16713) | 9.9 |  |  | 1.3 | 11.2 | 13.6 | 13.2 | 15.7 | 15.9 | 14.0 | 14.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Beaststalker's Belt (16680) | 10.7 |  |  | 1.6 | 12.3 | 14.5 | 13.9 | 15.6 | 15.4 | 14.4 | 14.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Imperial Plate Belt (12424) | 11.3 |  |  | 2.6 | 13.8 | 15.4 | 15.3 | 14.7 | 15.2 | 15.2 | 15.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 123 | Cord of Elements (16673) | 9.4 |  |  | 2.8 | 12.2 | 13.7 | 13.2 | 12.6 | 12.8 | 13.2 | 13.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Cadaverous Belt (14636) | 10.2 |  |  | 1.5 | 11.7 | 13.4 | 12.9 | 13.0 | 13.6 | 12.0 | 12.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 144 | Dreadmist Belt (16702) | 8.2 |  |  | 2.7 | 10.9 | 12.4 | 11.8 | 11.3 | 11.9 | 12.0 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Wildheart Belt (16716) | 7.2 |  |  | 3.7 | 10.9 | 12.4 | 11.6 | 11.3 | 11.6 | 11.8 | 11.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Magister's Belt (16685) | 7.2 |  |  | 2.7 | 9.9 | 11.4 | 10.1 | 10.0 | 10.4 | 10.5 | 10.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Devout Belt (16696) | 5.5 |  |  | 2.7 | 8.2 | 9.4 | 8.3 | 8.3 | 8.2 | 8.5 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (57 of 2638 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 37.4 |  |  | 3.4 | 40.8 | 56.7 | 43.9 | 45.5 | 46.9 | 42.5 | 42.1 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Legplates of Predatory Instinct (278411) | 36.4 |  |  |  | 36.4 | 54.0 | 39.0 | 40.7 | 42.6 | 41.0 | 41.1 | top |  |
| 3 | Titanic Leggings (22385) | 30.9 |  |  |  | 30.9 | 51.4 | 31.8 | 35.3 | 35.6 | 34.2 | 34.7 | top |  |
| 4 | Justice Legguards (273916) | 31.9 |  |  | 3.4 | 35.4 | 49.0 | 37.9 | 39.3 | 40.6 | 36.7 | 36.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Mortal King Legguards (278486) | 39.6 |  |  |  | 39.6 | 45.5 | 42.2 | 49.0 | 48.4 | 43.6 | 45.2 | top |  |
| 6 | Outrider's Plate Legguards (22651) | 34.1 |  |  |  | 34.1 | 47.9 | 37.3 | 38.0 | 39.7 | 38.9 | 39.5 | top |  |
| 7 | Premier General's Scaled Legplates (274240) | 37.0 |  |  | 2.9 | 40.0 | 45.7 | 44.1 | 42.5 | 44.0 | 44.4 | 45.1 | top |  |
| 8 | Undertow Legplates (278932) | 39.8 |  |  |  | 39.8 | 44.6 | 41.1 | 40.9 | 39.4 | 40.9 | 41.6 | top |  |
| 9 | Legguards of the Last Stand (278267) | 39.7 |  |  |  | 39.7 | 42.4 | 43.5 | 44.4 | 44.0 | 37.5 | 37.9 | top |  |
| 10 | Dreadspun Legwraps (278934) | 25.8 |  |  |  | 25.8 | 42.7 | 27.2 | 29.3 | 32.0 | 29.7 | 29.1 | top |  |
| 11 | Justice Leggings (280927) | 36.8 |  |  | 0.2 | 37.1 | 42.5 | 39.7 | 38.6 | 38.9 | 39.7 | 40.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Outrider's Chain Leggings (22673) | 27.1 |  |  |  | 27.1 | 42.3 | 31.1 | 39.8 | 40.2 | 34.7 | 34.8 | top |  |
| 13 | Talusguard Legplates (278920) | 37.1 |  |  |  | 37.1 | 38.8 | 41.1 | 41.5 | 40.7 | 36.7 | 37.3 | top |  |
| 14 | Overgrowth Leggings (279516) | 28.6 |  |  |  | 28.6 | 41.3 | 30.4 | 31.5 | 33.5 | 32.3 | 31.8 | top |  |
| 15 | Wildweave Pants (278389) | 23.8 |  |  |  | 23.8 | 41.2 | 24.4 | 27.2 | 29.6 | 27.4 | 26.8 | top |  |
| 16 | Champion's Legplates (250598) | 37.0 |  |  |  | 37.0 | 40.8 | 38.5 | 38.1 | 36.9 | 38.2 | 38.8 | top |  |
| 17 | Soulforge Legguards (226988) | 33.4 |  |  | 2.7 | 36.1 | 39.3 | 39.9 | 38.6 | 39.1 | 37.0 | 36.6 | top, guide |  |
| 18 | Leggings of the White Summit (278319) | 24.2 |  |  |  | 24.2 | 39.8 | 26.0 | 28.0 | 30.6 | 28.6 | 28.9 | top |  |
| 19 | Premier General's Lamellar Legplates (274254) | 30.5 |  |  | 2.9 | 33.4 | 38.6 | 37.2 | 35.6 | 37.2 | 37.6 | 37.7 | top |  |
| 20 | Legplates of Vigilance (22328) | 28.3 |  |  |  | 28.3 | 38.3 | 31.8 | 33.1 | 33.7 | 26.8 | 26.6 | top, guide |  |
| 21 | Leggings of Ancient Council (278443) | 32.8 |  |  |  | 32.8 | 38.1 | 34.7 | 34.2 | 34.5 | 35.3 | 35.4 | top |  |
| 22 | Azerothium Legplates (279265) | 29.6 |  |  |  | 29.6 | 35.1 | 34.3 | 36.6 | 37.6 | 35.2 | 35.8 | top, guide |  |
| 23 | Dusksong Dungarees (278294) | 25.4 |  |  |  | 25.4 | 30.9 | 28.5 | 36.6 | 37.4 | 30.4 | 30.9 | top |  |
| 24 | Cloudkeeper Legplates (14554) | 26.9 | 2.7 |  |  | 29.6 | 34.6 | 34.0 | 36.9 | 37.3 | 34.9 | 35.3 | top |  |
| 25 | Justice Legplates (280933) | 31.6 |  |  | 0.9 | 32.5 | 37.1 | 35.6 | 34.0 | 34.1 | 35.4 | 35.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 27 | Greatbear Legguards (278958) | 27.7 |  |  |  | 27.7 | 31.1 | 30.2 | 36.3 | 36.8 | 27.7 | 28.3 | top |  |
| 28 | Justice Leggings (273908) | 31.2 |  |  | 0.2 | 31.4 | 36.3 | 33.7 | 32.8 | 33.1 | 33.8 | 34.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 29 | Pristine Scorpid Leggings (252606) | 31.6 |  |  |  | 31.6 | 35.1 | 32.4 | 32.4 | 31.5 | 32.3 | 32.8 | top |  |
| 32 | Premier Scaled Leggings (274232) | 25.2 |  |  | 4.6 | 29.8 | 33.6 | 32.9 | 31.6 | 32.7 | 32.9 | 33.5 | top |  |
| 33 | Legplates of Valor (16732) | 26.6 |  |  | 1.6 | 28.1 | 32.0 | 32.0 | 32.7 | 33.1 | 33.2 | 33.5 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Soulforge Legplates (226972) | 26.6 |  |  | 2.7 | 29.3 | 33.0 | 31.6 | 30.6 | 31.1 | 31.5 | 31.7 | set partner |  |
| 37 | Justice Legplates (273912) | 27.4 |  |  | 0.9 | 28.3 | 32.5 | 31.0 | 29.6 | 29.7 | 30.9 | 31.1 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 38 | Legplates of the Eternal Guardian (11927) | 26.5 |  |  |  | 26.5 | 24.2 | 28.2 | 32.2 | 27.7 | 17.1 | 18.0 | guide |  |
| 39 | Enriched Thorium Leggings (250596) | 28.2 |  |  |  | 28.2 | 30.6 | 31.9 | 30.9 | 31.5 | 28.1 | 28.2 | guide |  |
| 44 | Warmaster Legguards (12935) | 26.4 |  |  |  | 26.4 | 30.2 | 30.3 | 30.9 | 29.9 | 24.6 | 24.9 | guide |  |
| 45 | Magically Fortified Legguards (284261) | 27.1 |  |  |  | 27.1 | 29.9 | 30.7 | 29.5 | 30.5 | 28.2 | 28.3 | guide |  |
| 46 | Lightforge Legplates (16728) | 23.3 |  |  | 2.9 | 26.2 | 30.5 | 28.4 | 30.0 | 30.0 | 29.3 | 29.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Deathbone Legguards (14623) | 24.7 |  |  | 2.5 | 27.2 | 28.9 | 30.3 | 29.9 | 29.7 | 24.9 | 24.7 | guide |  |
| 53 | Enchanted Thorium Leggings (12619) | 26.1 |  |  |  | 26.1 | 28.4 | 29.4 | 28.6 | 28.9 | 25.8 | 26.2 | guide |  |
| 61 | Blessed Plate Leggings (250591) | 21.3 |  |  | 3.9 | 25.2 | 28.0 | 27.9 | 26.7 | 27.7 | 27.8 | 28.1 | set partner |  |
| 63 | Wraithplate Leggings (18690) | 23.4 |  |  |  | 23.4 | 26.3 | 27.4 | 27.2 | 26.6 | 24.1 | 24.4 | guide |  |
| 68 | Savage Gladiator Leggings (11728) | 17.6 |  |  | 2.0 | 19.7 | 23.7 | 22.9 | 25.9 | 26.7 | 24.0 | 24.3 | set partner |  |
| 69 | Soulforge Leggings (226980) | 21.3 |  |  | 2.7 | 24.0 | 26.6 | 26.6 | 25.2 | 25.2 | 26.3 | 26.3 | set partner |  |
| 71 | Beaststalker's Pants (16678) | 16.7 |  |  | 1.6 | 18.3 | 22.3 | 21.3 | 26.2 | 25.4 | 22.6 | 22.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Bloodmail Legguards (14612) | 18.1 |  |  | 2.9 | 21.1 | 25.0 | 23.4 | 25.4 | 25.9 | 24.3 | 24.3 | set partner |  |
| 80 | Imperial Plate Leggings (12429) | 18.9 |  |  | 2.6 | 21.4 | 24.0 | 24.0 | 22.9 | 23.7 | 23.8 | 24.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 85 | Magister's Leggings (16687) | 11.4 |  |  | 2.7 | 14.1 | 23.6 | 15.0 | 16.1 | 17.2 | 16.4 | 16.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Krol'dok Warplate Legplates (287013) | 19.6 |  |  |  | 19.6 | 21.2 | 22.4 | 21.7 | 22.1 | 19.0 | 19.1 | guide: set not in the sim |  |
| 95 | Defias Enforcer's Legguards (276746) | 10.8 |  |  |  | 10.8 | 21.9 | 12.2 | 18.2 | 18.3 | 14.7 | 14.7 | unvalued: set not in the sim |  |
| 100 | Shadowcraft Pants (16709) | 12.3 |  |  | 1.3 | 13.6 | 17.2 | 16.9 | 21.4 | 21.5 | 18.3 | 18.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Stormshroud Pants (15057) | 15.8 |  |  | 1.4 | 17.2 | 20.3 | 17.9 | 18.8 | 17.4 | 16.0 | 16.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 117 | Kilt of Elements (16668) | 15.3 |  |  | 2.8 | 18.1 | 19.7 | 19.9 | 18.7 | 18.7 | 19.5 | 19.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Wildheart Kilt (16719) | 13.9 |  |  | 3.7 | 17.6 | 19.8 | 18.8 | 18.3 | 18.9 | 19.0 | 19.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Cadaverous Leggings (14638) | 13.7 |  |  | 1.5 | 15.3 | 17.6 | 17.0 | 16.9 | 17.9 | 16.2 | 16.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 175 | The Postmaster's Trousers (13389) | 11.5 |  |  | 3.1 | 14.5 | 16.5 | 15.4 | 15.0 | 15.4 | 15.7 | 15.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 186 | Dreadmist Leggings (16699) | 11.2 |  |  | 2.7 | 13.9 | 15.8 | 15.2 | 14.5 | 15.1 | 15.4 | 15.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Devout Skirt (16694) | 9.0 |  |  | 2.7 | 11.8 | 13.3 | 12.9 | 12.3 | 12.6 | 13.0 | 12.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 2212 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 19.8 |  |  |  | 19.8 | 39.0 | 20.8 | 23.9 | 26.2 | 23.8 | 23.3 | top |  |
| 2 | Monolith Sabatons (278439) | 28.0 |  |  |  | 28.0 | 38.2 | 31.0 | 32.0 | 32.9 | 27.6 | 27.5 | top |  |
| 3 | Justice Sabatons (280939) | 28.9 |  |  | 3.4 | 32.3 | 35.2 | 34.2 | 35.9 | 36.1 | 32.4 | 32.8 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 4 | Direclaw Greaves (278459) | 32.3 |  |  |  | 32.3 | 36.1 | 33.4 | 33.2 | 32.1 | 33.2 | 33.8 | top |  |
| 5 | Dreadbound Sabatons (278974) | 32.3 |  |  |  | 32.3 | 34.7 | 35.2 | 34.4 | 34.2 | 32.0 | 32.0 | top |  |
| 6 | Justice Greaves (280926) | 30.6 |  |  | 0.2 | 30.8 | 35.0 | 32.6 | 31.9 | 31.7 | 32.6 | 33.1 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Boots of Emerald Lightning (278444) | 19.7 |  |  |  | 19.7 | 34.6 | 22.0 | 28.5 | 29.3 | 25.2 | 24.7 | top |  |
| 8 | Ashleaf Treads (278409) | 21.0 |  |  |  | 21.0 | 33.5 | 23.1 | 25.1 | 27.3 | 21.9 | 21.8 | top |  |
| 9 | Premier Centurion's Scaled Boots (274237) | 26.1 |  |  | 2.9 | 29.1 | 32.9 | 32.1 | 30.8 | 32.3 | 32.2 | 32.5 | top |  |
| 10 | Justice Sabatons (273919) | 25.7 |  |  | 3.4 | 29.1 | 31.5 | 30.7 | 32.3 | 32.4 | 28.9 | 29.2 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 11 | Justice Treads (280932) | 25.8 |  |  | 0.9 | 26.7 | 31.5 | 28.0 | 28.0 | 27.9 | 28.9 | 28.9 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 12 | Depleted Thorium Sabatons (279263) | 26.9 |  |  |  | 26.9 | 30.2 | 29.6 | 28.5 | 29.5 | 29.5 | 29.9 | top, guide |  |
| 13 | Bloodmail Boots (14616) | 15.5 |  |  | 2.9 | 18.4 | 29.8 | 19.8 | 23.0 | 24.0 | 21.8 | 21.6 | top |  |
| 14 | Earthshaker Sabatons (278961) | 25.2 |  |  |  | 25.2 | 27.7 | 26.2 | 29.4 | 29.7 | 26.4 | 27.8 | top |  |
| 15 | Justice Greaves (273911) | 25.5 |  |  | 0.2 | 25.7 | 29.4 | 27.3 | 26.9 | 26.7 | 27.4 | 27.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 16 | Soulforge Warboots (226974) | 22.3 |  |  | 2.7 | 25.0 | 28.6 | 26.2 | 26.2 | 26.4 | 26.8 | 26.8 | top, guide |  |
| 17 | Premier Centurion's Lamellar Boots (274251) | 21.4 |  |  | 2.9 | 24.4 | 28.5 | 26.8 | 26.1 | 27.4 | 27.6 | 27.5 | top |  |
| 18 | Broodweaver's Sabatons (279496) | 25.3 |  |  |  | 25.3 | 28.5 | 27.6 | 26.5 | 26.9 | 27.5 | 27.4 | top |  |
| 19 | Soulforge Sabatons (226991) | 21.4 |  |  | 2.7 | 24.0 | 27.1 | 26.9 | 25.9 | 27.0 | 25.9 | 25.9 | top, guide |  |
| 20 | Rootbreaker Boots (278214) | 22.0 |  |  |  | 22.0 | 25.6 | 25.1 | 26.9 | 27.1 | 25.4 | 25.9 | top |  |
| 21 | Justice Treads (273915) | 21.8 |  |  | 0.9 | 22.7 | 26.9 | 23.7 | 23.8 | 23.6 | 24.5 | 24.6 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 22 | Pulsewalker Boots (278919) | 19.1 |  |  |  | 19.1 | 24.0 | 22.2 | 26.8 | 26.6 | 23.8 | 24.1 | top |  |
| 23 | Premier Scaled Sabatons (274226) | 19.0 |  |  | 4.6 | 23.6 | 26.4 | 25.8 | 24.9 | 25.8 | 25.9 | 26.1 | top |  |
| 24 | Stillwater Striders (278930) | 17.5 |  |  |  | 17.5 | 22.7 | 20.6 | 25.7 | 26.0 | 22.6 | 22.8 | top |  |
| 26 | Defiler's Plate Greaves (20208) | 18.3 |  |  | 2.0 | 20.3 | 23.5 | 23.1 | 24.8 | 25.0 | 23.6 | 23.9 | top |  |
| 30 | Warder's Sabatons (250563) | 21.3 |  |  |  | 21.3 | 22.5 | 23.6 | 23.2 | 23.1 | 19.7 | 19.7 | top, guide |  |
| 32 | Deathbone Sabatons (14621) | 18.5 |  |  | 2.5 | 21.1 | 22.2 | 23.1 | 22.9 | 22.4 | 18.9 | 18.7 | top, guide |  |
| 33 | Boots of Valor (16734) | 17.7 |  |  | 1.6 | 19.2 | 21.9 | 22.2 | 22.2 | 23.0 | 21.6 | 21.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Soulforge Treads (226983) | 16.5 |  |  | 2.7 | 19.2 | 21.5 | 21.0 | 20.2 | 19.9 | 21.0 | 20.9 | set partner |  |
| 45 | Sapphiron's Scale Boots (13070) | 17.3 |  |  |  | 17.3 | 20.3 | 20.0 | 21.0 | 21.4 | 20.3 | 20.7 | guide |  |
| 46 | Master Cannoneer Boots (13381) | 18.1 |  |  |  | 18.1 | 19.5 | 20.3 | 21.2 | 21.1 | 18.3 | 19.1 | guide |  |
| 49 | Savage Gladiator Greaves (11731) | 13.5 |  |  | 2.0 | 15.6 | 18.7 | 18.1 | 20.6 | 21.1 | 19.0 | 19.1 | set partner |  |
| 50 | Lightforge Boots (16725) | 15.5 |  |  | 2.9 | 18.4 | 20.5 | 20.9 | 19.7 | 20.4 | 20.7 | 21.0 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Entrenching Boots (22270) | 18.6 |  |  |  | 18.6 | 20.6 | 20.2 | 19.8 | 19.8 | 18.9 | 19.0 | guide |  |
| 60 | Beaststalker's Boots (16675) | 12.3 |  |  | 1.6 | 13.9 | 17.2 | 16.5 | 20.4 | 20.3 | 17.7 | 17.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Blessed Plate Boots (250587) | 14.2 |  |  | 3.9 | 18.1 | 19.7 | 19.5 | 18.9 | 19.0 | 19.2 | 19.5 | set partner |  |
| 71 | Shadowcraft Boots (16711) | 10.3 |  |  | 1.3 | 11.6 | 17.3 | 13.9 | 18.5 | 18.9 | 15.6 | 15.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Boots of Elements (16670) | 12.8 |  |  | 2.8 | 15.6 | 17.1 | 17.2 | 18.5 | 17.7 | 17.3 | 17.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Imperial Plate Boots (12426) | 13.8 |  |  | 2.6 | 16.4 | 18.2 | 18.2 | 17.4 | 17.9 | 18.0 | 18.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 132 | The Postmaster's Treads (13391) | 9.4 |  |  | 3.1 | 12.5 | 14.4 | 13.3 | 13.0 | 13.8 | 13.7 | 13.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 144 | Cadaverous Walkers (14641) | 9.9 |  |  | 1.5 | 11.4 | 13.3 | 13.1 | 12.5 | 13.9 | 13.4 | 13.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 148 | Dreadmist Sandals (16704) | 9.2 |  |  | 2.7 | 12.0 | 13.8 | 13.3 | 12.7 | 13.8 | 13.6 | 13.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Wildheart Boots (16715) | 7.2 |  |  | 3.7 | 10.9 | 12.0 | 12.0 | 11.4 | 11.7 | 12.0 | 11.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Boots (16682) | 7.8 |  |  | 2.7 | 10.5 | 11.8 | 11.1 | 10.8 | 10.9 | 11.3 | 11.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Defias Enforcer's Prowlers (287021) | 8.4 |  |  |  | 8.4 | 9.9 | 9.7 | 9.2 | 10.4 | 9.9 | 10.0 | unvalued: set not in the sim |  |
| 217 | Devout Sandals (16691) | 5.9 |  |  | 2.7 | 8.6 | 9.7 | 9.5 | 9.0 | 9.3 | 9.6 | 9.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 240 | Stormcloth Boots (10039) | 6.3 |  |  |  | 6.3 | 7.3 | 7.1 | 6.7 | 7.5 | 7.3 | 7.3 | unvalued: set not in the sim |  |

## finger (42 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 12.4 |  |  |  | 12.4 | 28.4 | 12.8 | 19.1 | 19.9 | 15.9 | 15.8 | top |  |
| 2 | Gloomrunner's Ring (278426) | 10.6 |  |  |  | 10.6 | 26.1 | 11.9 | 17.2 | 19.1 | 15.1 | 14.8 | top |  |
| 3 | Signet of Darkhallow (278981) | 13.0 |  |  |  | 13.0 | 25.0 | 13.7 | 15.4 | 17.2 | 15.6 | 15.1 | top |  |
| 4 | Band of the Bound Wyrm (278395) | 11.7 |  |  |  | 11.7 | 24.2 | 11.9 | 14.2 | 15.8 | 13.9 | 13.7 | top |  |
| 5 | Don Julio's Band (19325) | 11.5 |  |  |  | 11.5 | 22.3 | 11.7 | 13.7 | 14.9 | 13.7 | 13.7 | top, guide |  |
| 6 | Ring of Last Light (278311) | 12.5 |  |  |  | 12.5 | 21.9 | 12.9 | 14.5 | 15.5 | 14.5 | 14.7 | top |  |
| 7 | Warden's Signet of Ferocity (275981) | 9.8 |  |  |  | 9.8 | 20.0 | 10.4 | 12.1 | 14.1 | 12.2 | 12.1 | top, guide |  |
| 8 | The Uncertain Circle (278945) | 11.3 |  |  |  | 11.3 | 14.2 | 12.4 | 19.4 | 19.6 | 14.2 | 14.7 | top, current | yes |
| 9 | Rune Band of Wizardry (22339) | 9.9 |  |  |  | 9.9 | 19.5 | 10.1 | 12.0 | 13.1 | 11.7 | 11.4 | top, guide |  |
| 10 | Cutthroat's Signet (272408) | 8.2 |  |  |  | 8.2 | 19.0 | 9.4 | 14.1 | 15.2 | 11.8 | 11.6 | top, guide |  |
| 11 | Watcher's Signet of Ferocity (275976) | 8.8 |  |  |  | 8.8 | 18.9 | 9.4 | 11.1 | 12.9 | 11.1 | 11.0 | top |  |
| 12 | Ring of Violet Diamonds (278921) | 15.6 |  |  |  | 15.6 | 16.9 | 14.2 | 17.9 | 17.4 | 14.8 | 15.3 | top |  |
| 13 | Purified Loop (278927) | 16.3 |  |  |  | 16.3 | 17.8 | 17.2 | 17.3 | 17.8 | 15.1 | 14.8 | top, current | yes |
| 14 | Channeler's Ring (272406) | 8.0 |  |  |  | 8.0 | 17.7 | 7.4 | 9.6 | 10.2 | 9.1 | 8.6 | top |  |
| 15 | Tracker's Signet of Ferocity (275972) | 7.8 |  |  |  | 7.8 | 17.6 | 8.2 | 10.0 | 11.6 | 9.9 | 9.8 | top |  |
| 16 | Warden's Signet of Brilliance (275982) | 14.8 |  |  |  | 14.8 | 17.6 | 15.6 | 15.5 | 16.2 | 16.2 | 16.4 | top, guide |  |
| 17 | Warden's Signet of Vigilance (275984) | 13.0 |  |  |  | 13.0 | 13.7 | 13.5 | 16.9 | 17.4 | 11.1 | 11.5 | top, guide |  |
| 18 | Initiate's Signet of Ferocity (275968) | 7.2 |  |  |  | 7.2 | 16.9 | 7.6 | 9.3 | 10.9 | 9.2 | 9.1 | top |  |
| 19 | Nighthunt Signet (278547) | 13.0 |  |  |  | 13.0 | 15.7 | 14.1 | 15.9 | 16.5 | 15.0 | 14.8 | top |  |
| 20 | Watcher's Signet of Vigilance (275980) | 12.4 |  |  |  | 12.4 | 12.8 | 12.7 | 16.1 | 16.4 | 10.1 | 10.5 | top |  |
| 21 | Venomvessel Ring (280015) | 5.8 |  |  |  | 5.8 | 16.2 | 6.5 | 8.2 | 9.7 | 8.2 | 8.0 | top, guide |  |
| 22 | Ring of Root and Star (278506) | 12.0 |  |  |  | 12.0 | 13.0 | 11.9 | 15.6 | 16.1 | 11.1 | 11.7 | top |  |
| 23 | Basaltus' Seal (278269) | 13.5 |  |  |  | 13.5 | 14.7 | 15.6 | 14.9 | 15.8 | 14.7 | 14.3 | top |  |
| 24 | Blackstone Ring (17713) | 6.3 |  |  |  | 6.3 | 15.8 | 6.4 | 8.3 | 9.5 | 8.0 | 7.8 | top, guide |  |
| 25 | Band of the Better Half (284716) | 11.9 |  |  |  | 11.9 | 13.1 | 11.1 | 15.1 | 15.4 | 11.9 | 12.8 | top |  |
| 26 | Watcher's Signet of Brilliance (275977) | 13.0 |  |  |  | 13.0 | 15.4 | 13.6 | 13.6 | 14.0 | 14.1 | 14.2 | top |  |
| 28 | Tracker's Signet of Vigilance (275975) | 11.3 |  |  |  | 11.3 | 11.7 | 11.5 | 14.9 | 15.1 | 9.3 | 9.7 | top |  |
| 29 | Nordrassil's Ward (279518) | 12.1 |  |  |  | 12.1 | 13.2 | 13.8 | 13.8 | 14.5 | 10.8 | 10.7 | top |  |
| 31 | Ring of Feral Hunger (279512) | 12.1 |  |  |  | 12.1 | 14.2 | 12.6 | 12.6 | 13.4 | 13.1 | 13.0 | top |  |
| 32 | Dragonslayer's Signet (18403) | 11.2 |  |  |  | 11.2 | 13.8 | 11.5 | 11.6 | 12.1 | 12.2 | 12.3 | top |  |
| 33 | Don Mauricio's Band of Domination (22433) | 11.4 |  |  |  | 11.4 | 13.7 | 12.0 | 12.0 | 12.4 | 12.5 | 12.7 | top, guide |  |
| 35 | Tracker's Signet of Brilliance (275973) | 10.6 |  |  |  | 10.6 | 12.7 | 11.0 | 11.0 | 11.3 | 11.5 | 11.6 | top |  |
| 37 | Drakeclaw Band of Eluding (10795, suffix 1769) | 7.5 |  |  |  | 7.5 | 8.7 | 8.8 | 11.3 | 10.3 | 5.3 | 5.1 | guide |  |
| 42 | Ring of Awareness (272409) | 9.4 |  |  |  | 9.4 | 9.7 | 10.5 | 10.8 | 10.9 | 7.0 | 6.9 | guide |  |
| 43 | The Postmaster's Seal (13392) | 6.9 |  |  | 3.1 | 9.9 | 10.8 | 10.5 | 10.2 | 10.4 | 10.6 | 10.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 46 | Ezra's Seal of Authenticity (276396) | 8.3 |  |  |  | 8.3 | 9.5 | 9.4 | 9.7 | 10.1 | 7.4 | 7.4 | guide |  |
| 47 | Band of the Steadfast Hero (22331) | 8.4 |  |  |  | 8.4 | 9.0 | 9.5 | 9.7 | 10.1 | 6.9 | 6.8 | guide |  |
| 53 | Blood of the Martyr (17045) | 7.9 |  |  |  | 7.9 | 9.5 | 8.4 | 8.3 | 9.0 | 8.8 | 8.5 | guide |  |
| 55 | Band of Flesh (13373) | 6.5 |  |  |  | 6.5 | 8.3 | 7.8 | 8.1 | 9.2 | 8.3 | 8.3 | guide |  |
| 73 | Ouroboros Ring (260216) | 6.5 |  |  |  | 6.5 | 7.9 | 7.6 | 7.2 | 8.1 | 7.8 | 7.7 | guide |  |
| 102 | Naglering (11669) | 6.2 | -0.8 |  |  | 5.4 | 5.9 | 6.4 | 6.4 | 6.7 | 4.5 | 4.4 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cannonball Runner (13382) | 1.5 | 9.1 |  |  | 10.6 | 15.0 | 10.4 | 11.4 | 11.8 | 11.2 | 11.1 | top |  |
| 2 | Prism of Duality (278304) | 3.7 | 0.5 |  |  | 4.2 | 14.7 | 3.8 | 6.2 | 7.1 | 5.6 | 5.3 | top |  |
| 3 | Defender's Grip Stabilizer (272440) | 7.5 | 5.5 |  |  | 13.1 | 12.0 | 13.6 | 14.4 | 13.3 | 8.2 | 8.0 | top, current | yes |
| 4 | Left Tusk of Umbrinoth (278990) | 3.4 |  |  |  | 3.4 | 13.1 | 3.1 | 5.2 | 6.0 | 4.6 | 4.4 | top |  |
| 5 | Vigilance Charm (18370) | 2.6 | 9.7 |  |  | 12.3 | 12.6 | 12.2 | 12.3 | 12.3 | 12.2 | 12.4 | top |  |
| 6 | Arena Grand Master (19024) | 3.3 | 7.7 |  |  | 10.9 | 11.6 | 11.5 | 12.1 | 11.5 | 9.2 | 9.2 | top, current | yes |
| 7 | Smolderweb's Eye (13213) | 3.3 |  |  |  | 3.3 | 12.1 | 3.0 | 4.9 | 5.6 | 4.3 | 4.2 | top, guide |  |
| 8 | Chained Essence of Eranikus (10455) | 0.0 | 11.7 |  |  | 11.7 | 11.7 | 11.7 | 11.7 | 11.7 | 11.7 | 11.7 | top |  |
| 9 | Onyxia Blood Talisman (18406) | 8.1 |  |  |  | 8.1 | 7.7 | 8.9 | 10.5 | 8.9 | 3.4 | 3.6 | top |  |
| 10 | Blackhand's Breadth (13965) | 4.9 | 4.5 |  |  | 9.3 | 10.5 | 9.2 | 9.5 | 9.1 | 9.5 | 9.7 | top |  |
| 11 | Defiler's Talisman (20072) | 2.6 | 6.3 |  |  | 8.9 | 9.8 | 9.7 | 9.4 | 10.4 | 10.0 | 10.0 | top |  |
| 12 | Rune of the Guard Captain (19120) | 3.5 |  |  |  | 3.5 | 9.8 | 3.3 | 4.7 | 5.3 | 4.3 | 4.2 | top |  |
| 13 | Seed of Eternity (278208) | 8.0 |  |  |  | 8.0 | 7.9 | 9.1 | 9.4 | 9.4 | 5.1 | 5.0 | top |  |
| 14 | Frostwolf Insignia Rank 6 (17909) | 6.5 |  |  |  | 6.5 | 7.8 | 7.6 | 8.9 | 7.7 | 3.1 | 2.9 | top, unvalued: unmodelled use |  |
| 15 | Adaptive Combat Assistant (272437) | 4.7 | 1.2 |  |  | 5.9 | 5.8 | 4.6 | 8.4 | 8.0 | 5.1 | 5.7 | top, guide |  |
| 16 | Weakness Analyzer (272438) | 7.2 | 0.5 |  |  | 7.7 | 8.3 | 7.7 | 7.7 | 7.7 | 7.7 | 7.6 | top |  |
| 17 | The Lion Horn of Stormwind (14557) | 4.6 | 2.7 |  |  | 7.4 | 6.7 | 7.7 | 8.2 | 7.6 | 4.4 | 4.2 | top, guide |  |
| 18 | The Hanging Thread (278939) | 6.1 |  |  |  | 6.1 | 6.9 | 7.4 | 6.5 | 8.1 | 7.0 | 6.7 | top |  |
| 19 | Behemoth Bones (280065) | 3.4 | 4.2 |  |  | 7.6 | 7.9 | 7.5 | 7.7 | 7.7 | 7.5 | 7.6 | top |  |
| 20 | Major Recombobulator (18637) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | top |  |
| 21 | Ankh of Life (1713) | 0.1 | 7.2 |  |  | 7.3 | 7.1 | 7.5 | 7.3 | 7.1 | 7.4 | 7.4 | top |  |
| 22 | Defiler's Talisman (21115) | 2.2 | 4.0 |  |  | 6.2 | 6.9 | 6.8 | 6.6 | 7.4 | 7.1 | 7.1 | top |  |
| 23 | Right Tusk of Umbrinoth (280573) | 4.7 |  |  |  | 4.7 | 4.6 | 3.4 | 7.2 | 6.8 | 3.9 | 4.5 | top |  |
| 24 | Lifestone (833) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | top |  |
| 25 | Briarwood Reed (12930) | 6.0 |  |  |  | 6.0 | 6.5 | 6.0 | 6.0 | 6.0 | 6.0 | 5.9 | top, guide |  |
| 26 | Jewel of the Guard Captain (270225) | 5.6 |  |  |  | 5.6 | 6.5 | 5.6 | 5.7 | 5.5 | 5.7 | 5.8 | top |  |
| 27 | Darkmoon Card: Heroism (19287) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | 5.8 | 5.8 | 5.8 | 5.8 | top |  |
| 28 | Infernal Lasso (219345) | 3.2 | 2.2 |  |  | 5.3 | 5.6 | 5.3 | 5.4 | 5.3 | 5.4 | 5.3 | top |  |
| 29 | Heart of Wyrmthalak (22321) | 0.1 | 5.2 |  |  | 5.3 | 5.3 | 5.2 | 5.2 | 5.2 | 5.3 | 5.4 | top, guide |  |
| 34 | Mark of Tyranny (13966) | 3.3 | 0.1 |  |  | 3.3 | 4.0 | 3.9 | 4.5 | 3.9 | 1.6 | 1.6 | guide |  |
| 35 | Smotts' Compass (4130) | 3.3 |  |  |  | 3.3 | 3.9 | 3.8 | 4.5 | 3.9 | 1.5 | 1.5 | guide |  |
| 36 | Frostwolf Insignia Rank 3 (17906) | 3.3 |  |  |  | 3.3 | 3.9 | 3.8 | 4.5 | 3.9 | 1.5 | 1.5 | unvalued: unmodelled use |  |
| 37 | Frostwolf Insignia Rank 4 (17907) | 3.3 |  |  |  | 3.3 | 3.9 | 3.8 | 4.5 | 3.9 | 1.5 | 1.5 | unvalued: unmodelled use |  |
| 38 | Frostwolf Insignia Rank 5 (17908) | 3.3 |  |  |  | 3.3 | 3.9 | 3.8 | 4.5 | 3.9 | 1.5 | 1.5 | unvalued: unmodelled use |  |
| 41 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | guide |  |
| 44 | Shen'dralar Relic (277559) | 3.0 |  |  |  | 3.0 | 3.4 | 3.8 | 3.2 | 4.1 | 3.6 | 3.5 | guide |  |
| 52 | Force of Will (11810) | 2.3 | 0.4 |  |  | 2.7 | 2.4 | 2.9 | 3.1 | 2.8 | 1.2 | 1.1 | guide |  |
| 53 | Guardian Talisman (1490) | 2.0 |  |  |  | 2.0 | 2.6 | 2.6 | 2.3 | 3.0 | 2.8 | 2.8 | guide |  |
| 56 | Smoking Heart of the Mountain (11811) | 0.9 | 1.5 |  |  | 2.4 | 2.3 | 2.6 | 2.1 | 2.5 | 2.2 | 2.2 | guide |  |
| 62 | Ultra-Flash Shadow Reflector (18639) | 1.3 |  |  |  | 1.3 | 1.1 | 2.3 | 1.2 | 2.2 | 1.4 | 1.0 | unvalued: unmodelled use |  |
| 83 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.6 | 0.5 | 0.3 | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 86 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.1 | 0.0 | 0.0 | 0.0 | 0.1 | 0.3 | unvalued: unmodelled use |  |
| 89 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 117 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (37 of 671 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Flurry Axe (871) | 0.0 | 24.5 | 10.3 |  | 34.8 | 34.8 | 34.8 | 34.8 | 34.8 | 34.8 | 34.8 | top, guide | yes |
| 2 | Blade of Necromancy (22332) | 28.7 |  |  |  | 28.7 | 31.0 | 28.6 | 28.8 | 28.6 | 28.8 | 28.5 | top, current |  |
| 3 | Hand of Edward the Odd (2243) | 37.2 | 0.0 | -12.5 |  | 24.7 | 28.0 | 24.5 | 24.7 | 24.3 | 24.7 | 24.2 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 22.5 |  | -5.5 |  | 17.0 | 19.2 | 17.6 | 17.4 | 17.8 | 17.8 | 17.7 | top |  |
| 4 | Dimensional Blade of the Sorcerer (15219, suffix 990629) | 22.8 |  | -5.5 |  | 17.3 | 19.8 | 17.5 | 17.5 | 17.9 | 17.8 | 17.5 | top, guide |  |
| 5 | Amalgamation Splitter (280207) | 5.3 | 19.7 | -19.2 |  | 5.8 | 7.9 | 7.4 | 10.1 | 10.5 | 8.4 | 8.3 | top |  |
| 6 | Hanzo Sword (8190) | 0.0 | -2.3 | 11.7 |  | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | top |  |
| 7 | Rune Sword of the Channeler (15216, suffix 990606) | 18.7 |  | -12.8 |  | 5.9 | 7.8 | 6.5 | 6.3 | 6.7 | 6.6 | 6.5 | top |  |
| 7 | Rune Sword of the Sorcerer (15216, suffix 990613) | 18.9 |  | -12.8 |  | 6.1 | 8.2 | 6.3 | 6.3 | 6.6 | 6.6 | 6.3 | top |  |
| 8 | Eluvi'tor (284042) | 0.1 |  | 7.5 |  | 7.6 | 7.5 | 7.8 | 7.6 | 7.5 | 7.7 | 7.7 | top |  |
| 9 | Premier High Warlord's Quickblade (272684) | 7.5 |  | -2.3 |  | 5.2 | 7.0 | 6.0 | 5.9 | 6.8 | 6.5 | 6.6 | top |  |
| 10 | Masterwork Stormhammer (12794) | 0.0 | 5.4 | 0.9 |  | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top |  |
| 11 | The Jaw Breaker (22322) | 5.5 |  | -0.6 |  | 4.9 | 6.1 | 4.8 | 5.0 | 4.7 | 5.1 | 5.3 | top |  |
| 12 | Bone Slicing Hatchet (18737) | 4.2 |  | -4.6 |  | -0.4 | 1.3 | 0.8 | 3.4 | 3.6 | 1.7 | 1.6 | top |  |
| 13 | Swiftstrike Cudgel (11964) | 3.7 |  | -7.8 |  | -4.1 | 3.5 | -4.0 | -1.4 | -0.9 | -2.6 | -2.7 | top |  |
| 14 | Soul Breaker (13408) | 0.0 | 5.7 | -4.4 |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | top |  |
| 15 | Silent Fang (13953) | 0.0 |  | 0.0 |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled chance on hit |  |
| 16 | Riftbite (278665) | 0.0 |  | -1.7 |  | -1.7 | -1.7 | -1.7 | -1.7 | -1.7 | -1.7 | -1.7 | top |  |
| 17 | Grave Scepter (15863) | 19.1 |  | -24.6 |  | -5.4 | -3.7 | -5.5 | -5.4 | -5.7 | -5.4 | -5.7 | top, guide |  |
| 18 | Quel'Serrar (18348) | 2.8 | 6.2 | -19.6 |  | -10.6 | -9.6 | -9.7 | -10.0 | -9.0 | -9.4 | -9.4 | top |  |
| 19 | Beastbreaker (278222) | 3.3 |  | -13.4 |  | -10.1 | -9.5 | -9.7 | -9.8 | -9.2 | -9.5 | -9.5 | top |  |
| 20 | Mirah's Song (15806) | 4.5 |  | -16.8 |  | -12.3 | -11.1 | -11.8 | -9.8 | -10.0 | -11.2 | -11.2 | top |  |
| 24 | Iceblade Hacker (13952) | 0.0 | 56.9 | -72.4 |  | -15.5 | -15.5 | -15.5 | -15.5 | -15.5 | -15.5 | -15.5 | guide |  |
| 30 | Fist of Stone (17733) | 2.4 |  | -25.4 |  | -22.9 | -22.2 | -22.1 | -22.5 | -21.7 | -21.9 | -21.9 | unvalued: unmodelled chance on hit |  |
| 35 | Fist of Stone (17943) | 0.8 |  | -26.3 |  | -25.5 | -25.4 | -25.4 | -25.5 | -25.5 | -25.5 | -25.5 | unvalued: unmodelled chance on hit |  |
| 42 | Greenhammer (279261) | 7.6 |  | -47.7 |  | -40.1 | -29.6 | -39.0 | -35.7 | -34.2 | -36.8 | -37.1 | guide |  |
| 46 | Ironwood Blade (279259) | 7.7 |  | -52.7 |  | -45.0 | -35.1 | -44.5 | -42.8 | -41.1 | -42.8 | -42.9 | guide |  |
| 54 | Fist of the Damned (10804) | 1.2 |  | -41.4 |  | -40.2 | -40.4 | -40.1 | -40.0 | -40.2 | -41.0 | -41.0 | unvalued: unmodelled chance on hit |  |
| 58 | Hammer of the Fallen Thane (227935) | 29.4 |  | -75.7 |  | -46.3 | -43.0 | -46.5 | -46.1 | -45.9 | -45.8 | -46.3 | guide: unmodelled chance on hit |  |
| 62 | Jang'thraze the Protector (9380) | 0.0 |  | -43.6 |  | -43.6 | -43.6 | -43.6 | -43.6 | -43.6 | -43.6 | -43.6 | unvalued: unmodelled use, chance on hit |  |
| 63 | Jang'thraze the Protector (11086) | 0.0 |  | -43.6 |  | -43.6 | -43.6 | -43.6 | -43.6 | -43.6 | -43.6 | -43.6 | unvalued: unmodelled use, chance on hit |  |
| 65 | Mastersmith's Hammer (18048) | 32.3 |  | -88.4 |  | -56.1 | -44.3 | -55.7 | -53.9 | -52.5 | -54.0 | -54.4 | guide |  |
| 90 | Elderwild Construction Hammer (281586) | 29.8 |  | -92.1 |  | -62.3 | -59.1 | -61.9 | -62.0 | -61.6 | -61.5 | -61.9 | guide |  |
| 92 | Arbiter's Blade (11784) | 28.3 |  | -97.2 |  | -68.9 | -60.0 | -68.7 | -67.4 | -66.4 | -67.4 | -67.8 | guide |  |
| 138 | Serenity (12781) | 0.0 |  | -86.2 |  | -86.2 | -86.2 | -86.2 | -86.2 | -86.2 | -86.2 | -86.2 | unvalued: unmodelled chance on hit |  |
| 145 | Mass of McGowan (13006) | 4.7 |  | -95.5 |  | -90.7 | -89.7 | -90.1 | -90.3 | -89.5 | -89.9 | -89.8 | guide |  |
| 161 | Demonfork (12621) | 0.0 |  | -101.7 |  | -101.7 | -101.7 | -101.7 | -101.7 | -101.7 | -101.7 | -101.7 | unvalued: unmodelled chance on hit |  |

## offhand (54 of 2055 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 77.7 |  |  |  | 77.7 | 92.5 | 86.8 | 83.2 | 81.9 | 88.1 | 88.5 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 71.0 |  |  |  | 71.0 | 75.5 | 81.2 | 75.9 | 73.4 | 77.6 | 78.3 | top, top shield |  |
| 3 | Evergreen Shield (279262) | 70.7 |  |  |  | 70.7 | 77.1 | 80.0 | 74.7 | 73.0 | 80.0 | 81.0 | top, top shield, guide |  |
| 4 | Premier High Warlord's Barricade (278469) | 69.6 |  |  |  | 69.6 | 75.8 | 79.3 | 73.7 | 72.4 | 79.4 | 80.0 | top, top shield |  |
| 5 | Barrow Bastion (278992) | 69.7 |  |  |  | 69.7 | 74.8 | 79.7 | 75.1 | 72.6 | 74.5 | 75.3 | top, top shield |  |
| 6 | Premier High Warlord's Shield Wall (272591) | 68.9 |  |  |  | 68.9 | 74.7 | 78.8 | 73.1 | 71.9 | 78.7 | 79.7 | top, top shield |  |
| 7 | The Immovable Object (19321) | 62.9 |  |  |  | 62.9 | 67.8 | 72.4 | 66.6 | 65.5 | 73.5 | 74.0 | top, top shield, guide |  |
| 8 | Intricately Runed Shield (18696) | 59.7 |  |  |  | 59.7 | 64.1 | 68.2 | 62.9 | 61.6 | 69.2 | 69.6 | top, top shield, guide |  |
| 9 | Observer's Shield (18485) | 56.2 |  |  |  | 56.2 | 69.4 | 63.1 | 60.8 | 59.8 | 64.4 | 64.7 | top, top shield, guide |  |
| 10 | Draconian Aegis of the Legion (22336) | 60.6 |  |  |  | 60.6 | 65.1 | 68.4 | 63.8 | 62.0 | 68.1 | 68.8 | top, top shield, guide |  |
| 11 | Masterwork Shield of Blocking (10271, suffix 1678) | 59.1 |  |  |  | 59.1 | 58.4 | 64.2 | 68.3 | 61.4 | 56.0 | 58.8 | top, top shield |  |
| 12 | Hyperion Shield of Blocking (10367, suffix 1677) | 59.1 |  |  |  | 59.1 | 58.4 | 64.2 | 68.3 | 61.4 | 56.0 | 58.8 | top, top shield |  |
| 13 | Exalted Shield of Blocking (14982, suffix 1677) | 59.1 |  |  |  | 59.1 | 58.4 | 64.2 | 68.3 | 61.4 | 56.0 | 58.8 | top, top shield |  |
| 14 | Draconian Deflector (12602) | 59.3 |  |  |  | 59.3 | 62.4 | 67.5 | 63.4 | 60.9 | 63.1 | 63.7 | top, top shield, guide |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1677) | 58.3 |  |  |  | 58.3 | 57.5 | 63.3 | 67.4 | 60.6 | 55.0 | 57.8 | top, top shield |  |
| 16 | Skullflame Shield (1168) | 54.7 | 4.5 |  |  | 59.3 | 62.7 | 67.3 | 62.1 | 60.2 | 66.4 | 67.0 | top, top shield, guide |  |
| 17 | Barrier Shield (18499) | 59.7 |  |  |  | 59.7 | 61.2 | 66.8 | 65.8 | 61.4 | 63.6 | 65.1 | top, top shield, guide |  |
| 18 | Bloodfur Bulwark (280063) | 58.8 |  |  |  | 58.8 | 60.8 | 66.1 | 65.2 | 61.5 | 62.8 | 64.3 | top, top shield, guide |  |
| 19 | Darrowshire Strongguard (14002) | 57.1 |  |  |  | 57.1 | 60.7 | 65.1 | 60.5 | 58.5 | 62.5 | 63.2 | top, guide |  |
| 20 | Raptorscale Bulwark (280014) | 57.6 |  |  |  | 57.6 | 61.4 | 65.0 | 61.2 | 58.3 | 63.0 | 64.0 | top |  |
| 21 | Avalanchion's Stony Hide (18673) | 55.4 |  |  |  | 55.4 | 60.0 | 63.8 | 58.8 | 58.0 | 64.4 | 65.0 | top |  |
| 22 | Dreadguard's Protector (18756) | 56.7 |  |  |  | 56.7 | 61.0 | 64.2 | 59.9 | 58.0 | 63.9 | 64.8 | top |  |
| 23 | Plague Defiled Buckler (276456) | 57.0 |  |  |  | 57.0 | 61.2 | 64.4 | 59.8 | 58.2 | 64.0 | 64.7 | top |  |
| 24 | Petrified Bark Shield (18352) | 55.5 |  |  |  | 55.5 | 59.0 | 63.2 | 58.1 | 56.1 | 63.9 | 64.4 | top |  |
| 25 | Rattlecage Buckler (14528) | 56.2 |  |  |  | 56.2 | 60.6 | 63.9 | 59.2 | 57.7 | 63.5 | 63.8 | top |  |
| 26 | Sacred Protector (16998) | 55.3 |  |  |  | 55.3 | 60.2 | 63.3 | 58.6 | 57.5 | 63.3 | 63.8 | top, guide |  |
| 27 | Rhombeard Protector (13205) | 56.4 |  |  |  | 56.4 | 60.6 | 63.3 | 59.1 | 56.7 | 63.0 | 63.4 | top |  |
| 29 | Demon Guard of Blocking (10366, suffix 1675) | 55.5 |  |  |  | 55.5 | 55.7 | 60.8 | 63.0 | 57.3 | 54.5 | 56.8 | top |  |
| 31 | Heroic Guard of Blocking (15887, suffix 1675) | 54.9 |  |  |  | 54.9 | 55.1 | 60.1 | 62.4 | 56.8 | 53.9 | 56.1 | top |  |
| 36 | Argent Defender (13243) | 53.5 |  |  |  | 53.5 | 57.6 | 61.4 | 56.7 | 55.3 | 61.2 | 61.9 | guide |  |
| 39 | Garrett Family Crest (13083) | 52.8 |  |  |  | 52.8 | 56.6 | 60.6 | 57.1 | 54.4 | 60.3 | 60.9 | guide |  |
| 61 | Blackskull Shield (1169) | 49.9 |  |  |  | 49.9 | 53.1 | 55.3 | 54.9 | 52.8 | 55.2 | 56.3 | guide |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 11.5 | 13.6 |  |  | 25.1 | 26.9 | 25.5 | 25.4 | 25.8 | 25.8 | 25.5 | top held |  |
| 95 | Book of the Dead (13353) | 3.3 | 13.9 |  |  | 17.2 | 18.3 | 17.6 | 17.4 | 17.8 | 17.9 | 17.6 | top held |  |
| 96 | Premier High Warlord's Tome of Destruction (272685) | 11.3 |  |  |  | 11.3 | 13.7 | 12.3 | 11.9 | 13.4 | 12.9 | 12.6 | top held |  |
| 97 | Scepter of Interminable Focus (22329) | 7.3 |  |  |  | 7.3 | 13.0 | 7.0 | 8.2 | 8.0 | 8.0 | 8.0 | top held |  |
| 98 | Therazane's Touch (19315) | 11.5 |  |  |  | 11.5 | 12.5 | 11.5 | 11.6 | 11.5 | 11.6 | 11.5 | top held |  |
| 99 | Skull of Burning Shadows (13524) | 3.8 |  |  |  | 3.8 | 12.5 | 3.9 | 5.4 | 6.6 | 5.0 | 4.7 | top held |  |
| 100 | Tome of the Lost (22253) | 9.6 |  |  |  | 9.6 | 11.1 | 10.0 | 9.9 | 10.4 | 10.3 | 10.1 | top held |  |
| 101 | Despair's End (278405) | 8.9 |  |  |  | 8.9 | 10.9 | 9.6 | 9.4 | 10.5 | 10.2 | 9.9 | top held |  |
| 102 | Obsidian Bauble (18316) | 9.3 |  |  |  | 9.3 | 10.7 | 9.0 | 9.3 | 9.0 | 9.3 | 9.2 | top held |  |
| 103 | Cloud Stone (17737) | 3.5 |  |  |  | 3.5 | 10.6 | 3.0 | 4.9 | 5.2 | 4.3 | 3.8 | top held |  |
| 104 | Lei of the Lifegiver (19312) | 7.7 |  |  |  | 7.7 | 9.9 | 7.7 | 8.3 | 9.0 | 8.8 | 8.5 | top held |  |
| 105 | Tome of the Darkspear Prophecy (272087) | 7.6 |  |  |  | 7.6 | 9.4 | 8.5 | 8.2 | 9.5 | 9.0 | 8.9 | top held |  |
| 106 | Tome of Knowledge (13385) | 6.5 |  |  |  | 6.5 | 8.5 | 7.4 | 9.0 | 9.5 | 8.1 | 8.0 | top held |  |
| 107 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 5.1 |  |  |  | 5.1 | 7.0 | 6.5 | 8.6 | 9.2 | 7.4 | 7.4 | top held |  |
| 107 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 5.5 |  |  |  | 5.5 | 7.0 | 6.2 | 8.6 | 8.4 | 6.8 | 6.9 | top held |  |
| 109 | Eternal Rod of the Monkey (15989, suffix 614) | 5.1 |  |  |  | 5.1 | 7.0 | 6.5 | 8.6 | 9.2 | 7.4 | 7.4 | top held |  |
| 109 | Eternal Rod of the Tiger (15989, suffix 699) | 5.5 |  |  |  | 5.5 | 7.0 | 6.2 | 8.6 | 8.4 | 6.8 | 6.9 | top held |  |
| 110 | Spirit of Aquementas (11904) | 8.4 |  |  |  | 8.4 | 9.0 | 8.4 | 8.4 | 8.4 | 8.4 | 8.3 | top held |  |
| 111 | Faintly Glowing Orb (279912) | 7.3 |  |  |  | 7.3 | 8.5 | 8.3 | 7.8 | 8.7 | 8.5 | 8.5 | top held |  |
| 145 | Furbolg Medicine Pouch (16768) | 2.2 |  |  |  | 2.2 | 2.9 | 2.8 | 2.6 | 3.4 | 3.1 | 3.1 | unvalued: unmodelled use |  |
| 148 | Testament of Hope (13315) | 2.4 |  |  |  | 2.4 | 2.6 | 2.5 | 2.5 | 2.4 | 2.5 | 2.5 | unvalued: unmodelled use |  |
| 164 | Lapidis Tankard of Tidesippe (4696) | -3.0 |  |  |  | -3.0 | -4.6 | -3.8 | -7.2 | -7.2 | -4.8 | -4.8 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 5.9 |  |  |  | 5.9 | 6.3 | 6.9 | 6.0 | 6.3 | 8.5 | 8.1 | top, current | yes |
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

