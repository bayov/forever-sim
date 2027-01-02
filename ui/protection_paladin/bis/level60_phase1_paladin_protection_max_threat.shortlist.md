# Shortlist: paladin_protection_max_threat

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `cef646b10e0e536877e6`, in 10m28s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.6% (above 8% hit), Defense 364.0 (below 440 Defense), miss+dodge+parry+block 51.1% (below uncrushable).

Final set: hit 8.6% (above 8% hit), Defense 364.0 (below 440 Defense), miss+dodge+parry+block 51.1% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 3.6331, Crit 2.7368, SpellHaste -1.5338, Hit 1.4667, MeleeHaste 1.1479, Parry 0.9987
- below 8% hit: Hit 6.6445, Crit 2.9494, Expertise 2.5123, SpellHaste -1.5082, MeleeHaste 1.2325, Parry 0.6205
- above 8% hit: Expertise 3.5887, Crit 2.5561, SpellHaste -1.4779, Hit 1.3570, MeleeHaste 1.1939, Parry 0.9443
- below 440 Defense: Crit 2.6493, Expertise 2.0125, SpellHaste -1.4818, Parry 1.4638, Hit 1.0754, Block 0.9920
- above 440 Defense: Expertise 2.9084, Crit 2.6545, MeleeHaste 1.8979, Dodge 1.7540, Hit 1.4364, Parry 1.3233
- below uncrushable: Expertise 2.5652, Crit 2.3276, MeleeHaste 1.6924, Hit 0.7006, SpellHaste -0.6504, Parry 0.4406
- above uncrushable: Expertise 2.6564, Crit 2.3688, MeleeHaste 1.6774, Hit 0.7573, Parry 0.6815, Dodge 0.5676

## head (51 of 2534 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 17.8 |  |  |  | 17.8 | 28.8 | 17.3 | 16.4 | 16.9 | 14.8 | 14.5 | top, guide |  |
| 2 | Lionheart Helm (12640) | 16.0 |  |  |  | 16.0 | 26.5 | 15.3 | 14.2 | 14.7 | 12.9 | 12.6 | top, guide |  |
| 3 | Starsong Circlet (278457) | 13.9 |  |  |  | 13.9 | 23.6 | 13.4 | 12.4 | 13.5 | 10.8 | 10.5 | top |  |
| 4 | Hood of Fractured Halls (278972) | 14.0 |  |  |  | 14.0 | 22.8 | 13.8 | 13.1 | 13.9 | 10.0 | 10.4 | top |  |
| 5 | Crown of the Crescent Hunt (278302) | 15.2 |  |  |  | 15.2 | 21.1 | 15.2 | 14.4 | 15.0 | 10.4 | 11.0 | top |  |
| 6 | Greathelm of the Colossus (278258) | 14.8 |  |  |  | 14.8 | 19.8 | 14.5 | 13.1 | 13.4 | 12.4 | 11.7 | top |  |
| 7 | Mask of the Unforgiven (13404) | 9.9 |  |  |  | 9.9 | 19.8 | 9.5 | 8.6 | 9.4 | 6.5 | 6.6 | top |  |
| 8 | Thaloruun, Crown of the Wild King (278488) | 19.7 |  |  |  | 19.7 | 19.0 | 19.4 | 17.8 | 18.8 | 15.4 | 15.9 | top |  |
| 9 | Helm of the Executioner (22411) | 12.4 |  |  |  | 12.4 | 19.7 | 12.0 | 10.6 | 11.1 | 9.8 | 9.2 | top, guide |  |
| 10 | Premier Warlord's Scaled Faceguard (274239) | 18.1 |  |  | 1.4 | 19.6 | 19.4 | 19.1 | 17.9 | 18.0 | 17.0 | 16.1 | top |  |
| 11 | Helm of the Murkwatch (278417) | 13.2 |  |  |  | 13.2 | 19.4 | 12.9 | 11.8 | 12.5 | 10.7 | 10.2 | top |  |
| 12 | Helm of the Unbreakable (278315) | 19.3 |  |  |  | 19.3 | 16.4 | 19.0 | 15.4 | 16.8 | 14.7 | 14.2 | top |  |
| 13 | Helm of the Empty Vessel (278432) | 19.0 |  |  |  | 19.0 | 17.5 | 18.7 | 15.7 | 16.9 | 15.9 | 15.2 | top |  |
| 14 | Mask of Festering Madness (278237) | 13.1 |  |  |  | 13.1 | 18.9 | 13.0 | 12.6 | 13.1 | 9.1 | 9.7 | top |  |
| 15 | Judgement Crown (16955) | 18.5 |  |  |  | 18.5 | 18.7 | 18.1 | 17.1 | 17.4 | 16.4 | 15.6 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 16 | Vanguard Greathelm (279490) | 18.5 |  |  |  | 18.5 | 17.7 | 18.2 | 17.0 | 17.2 | 15.1 | 14.3 | top |  |
| 17 | Justice Greathelm (280937) | 17.4 |  |  | 0.7 | 18.2 | 17.0 | 17.9 | 17.4 | 18.0 | 13.6 | 13.1 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 18 | Crown of the Hollow Queen (278615) | 11.5 |  |  |  | 11.5 | 17.2 | 11.1 | 10.5 | 11.3 | 9.2 | 9.0 | top |  |
| 19 | Soulforge Greathelm (226976) | 15.5 |  |  | 1.5 | 17.0 | 17.1 | 16.6 | 15.8 | 15.9 | 15.0 | 14.4 | top |  |
| 20 | Justice Crown (280930) | 15.9 |  |  | 0.7 | 16.6 | 16.7 | 16.3 | 15.3 | 15.5 | 14.7 | 14.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 22 | Premier Scaled Headguard (274231) | 12.6 |  |  | 2.6 | 15.2 | 14.9 | 14.9 | 13.9 | 14.0 | 13.4 | 12.7 | top |  |
| 24 | Soulforge Faceguard (226989) | 13.5 |  |  | 1.5 | 15.1 | 14.2 | 14.9 | 13.6 | 13.9 | 12.5 | 11.8 | top, guide |  |
| 26 | Outlaw's Collar (279253) | 14.8 |  |  |  | 14.8 | 14.5 | 14.5 | 14.2 | 14.4 | 11.2 | 11.4 | top |  |
| 28 | Roostkeeper's Visage (278273) | 14.6 |  |  |  | 14.6 | 12.8 | 14.4 | 12.2 | 13.5 | 10.6 | 10.4 | top |  |
| 29 | Crown of Vigilance (278451) | 14.5 |  |  |  | 14.5 | 14.1 | 14.1 | 13.1 | 13.2 | 12.4 | 11.7 | top |  |
| 30 | Premier Warlord's Lamellar Faceguard (274253) | 13.0 |  |  | 1.4 | 14.4 | 13.7 | 14.2 | 12.8 | 13.0 | 12.5 | 11.5 | top |  |
| 31 | Enriched Thorium Helm (250597) | 14.4 |  |  |  | 14.4 | 13.6 | 14.2 | 13.3 | 13.3 | 11.5 | 11.0 | top, guide |  |
| 32 | Crown of the Blackmaw (278960) | 14.3 |  |  |  | 14.3 | 14.1 | 13.9 | 12.9 | 12.9 | 12.4 | 11.6 | top |  |
| 33 | Soulforge Crown (226981) | 12.6 |  |  | 1.5 | 14.2 | 13.9 | 13.8 | 13.0 | 13.0 | 12.4 | 11.8 | top |  |
| 34 | Blessed Plate Helm (250593) | 11.6 |  |  | 2.1 | 13.7 | 13.9 | 13.4 | 12.9 | 12.8 | 12.4 | 12.0 | top |  |
| 35 | Helm of Valor (16731) | 12.7 |  |  | 0.9 | 13.6 | 13.0 | 13.4 | 12.4 | 12.4 | 11.3 | 10.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Grand Crusader's Helm (18718) | 13.2 |  |  |  | 13.2 | 13.3 | 12.9 | 12.1 | 12.2 | 11.7 | 11.1 | top, guide |  |
| 40 | Justice Headpiece (280936) | 12.4 |  |  | 0.5 | 12.9 | 12.3 | 12.6 | 11.5 | 11.6 | 11.1 | 10.3 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 41 | Lightforge Helm (16727) | 11.2 |  |  | 1.6 | 12.8 | 12.3 | 12.7 | 11.8 | 11.9 | 10.9 | 10.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Hyperion Helm of Magic (10388, suffix 990558) | 11.5 |  |  |  | 11.5 | 11.8 | 11.3 | 10.9 | 10.7 | 10.3 | 9.9 | guide |  |
| 49 | Enchanted Thorium Helm (12620) | 11.7 |  |  |  | 11.7 | 10.5 | 11.6 | 10.5 | 10.6 | 8.9 | 8.4 | guide |  |
| 54 | The Black Helm (276071) | 11.4 |  |  |  | 11.4 | 10.3 | 11.3 | 10.3 | 10.3 | 8.8 | 8.3 | guide |  |
| 56 | Savage Gladiator Helm (11729) | 10.0 |  |  | 1.2 | 11.2 | 10.8 | 11.2 | 10.6 | 10.7 | 9.1 | 8.9 | set partner |  |
| 58 | Beaststalker's Cap (16677) | 10.2 |  |  | 0.7 | 10.9 | 10.3 | 11.0 | 10.5 | 10.6 | 8.2 | 8.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Imperial Plate Helm (12427) | 9.0 |  |  | 1.3 | 10.3 | 10.0 | 10.1 | 9.3 | 9.3 | 9.1 | 8.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 72 | Shadowcraft Cap (16707) | 9.4 |  |  | 0.7 | 10.2 | 9.9 | 10.2 | 10.0 | 10.1 | 7.6 | 7.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Coif of Elements (16667) | 8.2 |  |  | 1.6 | 9.8 | 9.8 | 9.7 | 9.1 | 9.3 | 8.7 | 8.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 9.4 |  |  |  | 9.4 | 7.9 | 9.4 | 8.3 | 8.2 | 6.8 | 6.4 | guide |  |
| 93 | Defias Enforcer's Mask (287019) | 9.2 |  |  |  | 9.2 | 8.1 | 9.1 | 7.0 | 8.0 | 7.3 | 7.1 | unvalued: set not in the sim |  |
| 140 | Dreadmist Mask (16698) | 5.9 |  |  | 1.6 | 7.5 | 7.7 | 7.4 | 7.0 | 7.4 | 6.6 | 6.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | The Postmaster's Band (13390) | 5.4 |  |  | 1.7 | 7.2 | 7.4 | 7.1 | 6.8 | 7.1 | 6.4 | 6.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Wildheart Cowl (16720) | 4.7 |  |  | 2.1 | 6.8 | 6.8 | 6.7 | 6.3 | 6.6 | 6.1 | 5.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Magister's Crown (16686) | 4.6 |  |  | 1.6 | 6.2 | 6.3 | 6.1 | 5.8 | 6.2 | 5.5 | 5.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Devout Crown (16693) | 4.2 |  |  | 1.6 | 5.7 | 5.7 | 5.7 | 5.3 | 5.6 | 5.0 | 4.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Cowl (20408) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | 0.5 | 0.5 | 0.5 | 0.5 | unvalued: set not in the sim |  |
| 234 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (37 of 623 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 6.6 |  |  |  | 6.6 | 14.7 | 6.5 | 6.0 | 6.7 | 4.0 | 4.4 | top |  |
| 2 | King's Covenant (278495) | 7.4 |  |  |  | 7.4 | 13.8 | 7.2 | 7.0 | 7.5 | 6.0 | 6.1 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 7.0 |  |  |  | 7.0 | 12.2 | 6.7 | 6.4 | 6.9 | 4.9 | 5.1 | top |  |
| 4 | Skywarden Pendant (278298) | 6.6 |  |  |  | 6.6 | 11.8 | 6.5 | 6.3 | 6.7 | 4.3 | 4.8 | top |  |
| 5 | Locket of Forbidden Love (279498) | 11.4 |  |  |  | 11.4 | 10.5 | 11.1 | 9.7 | 10.6 | 8.6 | 8.9 | top, current | yes |
| 6 | Horn of Ve'han (275736) | 4.3 |  |  |  | 4.3 | 10.6 | 4.2 | 3.6 | 4.2 | 2.2 | 2.3 | top, guide |  |
| 7 | Gorget of Remorse (278475) | 8.9 |  |  |  | 8.9 | 10.6 | 8.8 | 6.6 | 8.0 | 6.8 | 6.8 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 4.4 |  |  |  | 4.4 | 9.8 | 4.3 | 3.9 | 4.4 | 3.3 | 3.2 | top, guide |  |
| 9 | Star of Mystaria (12103) | 3.0 |  |  |  | 3.0 | 9.6 | 2.8 | 2.3 | 2.9 | 1.7 | 1.7 | top |  |
| 10 | Beads of Ogre Might (22150) | 3.7 |  |  |  | 3.7 | 9.1 | 3.6 | 3.2 | 3.6 | 2.7 | 2.6 | top |  |
| 11 | Pendant of Celerity (22340) | 3.7 |  |  |  | 3.7 | 8.8 | 3.7 | 3.5 | 3.9 | 2.1 | 2.5 | top |  |
| 12 | Shockseed Amulet (278546) | 8.0 |  |  |  | 8.0 | 8.5 | 7.7 | 7.6 | 7.9 | 6.7 | 6.6 | top |  |
| 13 | Great Bear's Mark (278323) | 8.4 |  |  |  | 8.4 | 7.1 | 8.4 | 6.5 | 7.6 | 6.0 | 6.1 | top |  |
| 14 | Everstaring Abomination Eye (284097) | 3.3 |  |  |  | 3.3 | 8.4 | 3.2 | 2.6 | 3.2 | 2.2 | 2.1 | top |  |
| 15 | Sentimental Locket (276740) | 2.6 |  |  |  | 2.6 | 8.0 | 2.5 | 2.2 | 2.7 | 1.8 | 1.9 | top |  |
| 16 | Amulet of the Darkmoon (19491) | 7.0 |  |  |  | 7.0 | 7.0 | 7.1 | 7.2 | 7.3 | 5.0 | 5.5 | top |  |
| 17 | Whisperchain Amulet (278453) | 6.6 |  |  |  | 6.6 | 6.9 | 6.3 | 6.2 | 6.5 | 5.7 | 5.6 | top |  |
| 18 | Riptide Pendant (278933) | 6.4 |  |  |  | 6.4 | 6.9 | 6.1 | 6.1 | 6.2 | 5.5 | 5.5 | top |  |
| 19 | Orb of the Darkmoon (19426) | 6.3 |  |  |  | 6.3 | 6.8 | 6.1 | 6.1 | 6.2 | 5.5 | 5.4 | top, guide |  |
| 20 | Oath of Elune (278538) | 5.5 |  |  |  | 5.5 | 4.6 | 5.4 | 5.2 | 6.2 | 3.6 | 3.7 | top |  |
| 21 | Eskhandar's Collar (18205) | 5.6 |  |  |  | 5.6 | 5.9 | 5.4 | 5.3 | 5.4 | 4.8 | 4.7 | top |  |
| 22 | Emberfury Talisman (12929) | 5.2 |  |  |  | 5.2 | 5.5 | 5.0 | 4.9 | 5.0 | 4.4 | 4.3 | top |  |
| 23 | Seed of Unreason (278271) | 4.7 |  |  |  | 4.7 | 5.2 | 4.5 | 4.6 | 4.7 | 4.1 | 4.2 | top |  |
| 24 | Evil Eye Pendant (18381) | 4.7 |  |  |  | 4.7 | 4.1 | 4.9 | 5.1 | 5.1 | 2.4 | 3.0 | top |  |
| 25 | Artifact Seeker's Pendant (277202) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | 4.8 | 5.0 | 3.8 | 3.9 | top |  |
| 26 | Scout's Medallion (19534) | 4.8 |  |  |  | 4.8 | 4.6 | 4.9 | 4.9 | 5.0 | 3.2 | 3.6 | top |  |
| 27 | Talisman of Evasion (13177) | 3.8 |  |  |  | 3.8 | 2.8 | 3.9 | 4.1 | 4.9 | 1.7 | 2.3 | top, guide |  |
| 28 | Umbrinoth's Heart (278913) | 4.6 |  |  |  | 4.6 | 4.8 | 4.5 | 4.3 | 4.5 | 3.9 | 3.8 | top |  |
| 29 | Mark of Fordring (15411) | 4.1 |  |  |  | 4.1 | 4.5 | 3.9 | 4.0 | 4.0 | 3.6 | 3.7 | top |  |
| 31 | Beads of Ogre Mojo (22149) | 3.9 |  |  |  | 3.9 | 4.1 | 3.8 | 3.7 | 3.9 | 3.3 | 3.3 | guide |  |
| 32 | Prismatic Pendant of the Knight (12048, suffix 990418) | 3.9 |  |  |  | 3.9 | 4.1 | 3.8 | 3.7 | 3.8 | 3.4 | 3.2 | top |  |
| 36 | Verek's Collar (11755) | 3.2 |  |  |  | 3.2 | 2.6 | 3.2 | 3.2 | 4.1 | 2.0 | 2.2 | guide |  |
| 38 | Archlight Talisman (15856) | 3.8 |  |  |  | 3.8 | 4.0 | 3.7 | 3.6 | 3.8 | 3.3 | 3.2 | guide |  |
| 61 | Medallion of Grand Marshal Morris (13091) | 2.9 |  |  |  | 2.9 | 2.1 | 3.0 | 2.8 | 3.0 | 1.2 | 1.4 | guide |  |
| 88 | Drakefire Amulet (16309) | 1.5 |  |  |  | 1.5 | 1.4 | 1.5 | 1.2 | 1.3 | 1.1 | 1.0 | guide |  |
| 92 | Lei of Lilies (1315) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 1.2 | 1.3 | 1.1 | 1.0 | unvalued: unmodelled use |  |
| 97 | Lady Alizabeth's Pendant (13002) | 1.1 |  |  |  | 1.1 | 1.1 | 1.1 | 1.0 | 1.1 | 0.9 | 0.8 | guide |  |

## shoulder (54 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 10.1 |  |  |  | 10.1 | 21.4 | 9.7 | 9.1 | 9.9 | 7.7 | 7.7 | top |  |
| 2 | Deepburn Mantle (278946) | 12.8 |  |  |  | 12.8 | 21.3 | 12.3 | 11.9 | 12.5 | 10.3 | 10.3 | top |  |
| 3 | Justice Spaulders (280929) | 13.9 |  |  | 0.7 | 14.6 | 20.2 | 14.3 | 13.1 | 13.5 | 12.3 | 11.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Pauldrons of Shattered Summits (278915) | 14.3 |  |  |  | 14.3 | 20.1 | 13.8 | 13.0 | 13.1 | 12.0 | 11.7 | top |  |
| 5 | Thundercrest Pauldrons (278297) | 19.2 |  |  |  | 19.2 | 17.0 | 19.1 | 16.5 | 17.4 | 14.5 | 14.5 | top, current | yes |
| 6 | Pauldrons of the Hollow God (278431) | 10.6 |  |  |  | 10.6 | 18.4 | 10.3 | 9.4 | 10.1 | 8.4 | 8.1 | top |  |
| 7 | Pit Lord Pauldrons (278613) | 18.1 |  |  |  | 18.1 | 15.4 | 17.9 | 14.4 | 15.8 | 13.9 | 13.6 | top |  |
| 8 | Justice Spaulders (273910) | 11.9 |  |  | 0.7 | 12.6 | 17.1 | 12.3 | 11.3 | 11.6 | 10.6 | 10.1 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 9 | Pauldrons of Zin-Azshari (278526) | 17.0 |  |  |  | 17.0 | 15.9 | 16.7 | 14.3 | 15.2 | 14.3 | 13.8 | top |  |
| 10 | Dreamless Sky Epaulets (278441) | 9.0 |  |  |  | 9.0 | 16.6 | 8.7 | 8.1 | 8.9 | 7.0 | 6.9 | top |  |
| 11 | Skyhowl Spaulder (278959) | 10.7 |  |  |  | 10.7 | 16.3 | 10.4 | 9.9 | 10.3 | 8.8 | 8.6 | top |  |
| 12 | Spaulders of the King's Hunt (278410) | 11.2 |  |  |  | 11.2 | 16.3 | 11.2 | 10.4 | 10.8 | 7.9 | 8.1 | top |  |
| 13 | Lightforge Spaulders (16729) | 10.2 |  |  | 1.6 | 11.8 | 16.0 | 11.6 | 10.6 | 10.9 | 9.6 | 9.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Premier General's Scaled Pauldrons (274241) | 13.8 |  |  | 1.4 | 15.2 | 15.0 | 15.0 | 13.9 | 14.0 | 13.4 | 12.6 | top |  |
| 15 | Defiler's Plate Spaulders (20212) | 14.1 |  |  | 1.1 | 15.2 | 14.7 | 15.1 | 14.4 | 14.3 | 12.4 | 12.2 | top |  |
| 16 | Soulforge Spaulders (226969) | 13.0 |  |  | 1.5 | 14.5 | 13.1 | 14.3 | 12.0 | 12.8 | 12.3 | 11.8 | top, guide |  |
| 17 | Justice Pauldrons (280942) | 13.6 |  |  | 0.7 | 14.4 | 13.3 | 14.2 | 13.2 | 13.1 | 12.3 | 11.6 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 18 | Spaulders of Lost Paths (278421) | 9.3 |  |  |  | 9.3 | 14.0 | 9.2 | 8.7 | 9.1 | 6.3 | 6.6 | top |  |
| 19 | Drake Root Pauldrons (278394) | 14.0 |  |  |  | 14.0 | 13.5 | 13.9 | 13.2 | 13.0 | 11.3 | 11.1 | top |  |
| 20 | Darkspear Mantle (272107) | 13.8 |  |  |  | 13.8 | 13.5 | 13.4 | 12.5 | 12.5 | 11.9 | 11.2 | top |  |
| 21 | Truestrike Shoulders (12927) | 6.1 |  |  |  | 6.1 | 13.8 | 5.9 | 5.1 | 5.7 | 4.4 | 4.3 | top |  |
| 22 | Savage Gladiator Shoulders (277117) | 7.5 |  |  | 1.2 | 8.8 | 13.8 | 8.6 | 7.7 | 8.1 | 7.2 | 6.8 | top |  |
| 23 | Justice Epaulets (280935) | 13.0 |  |  | 0.5 | 13.5 | 13.1 | 13.1 | 12.2 | 12.2 | 11.6 | 11.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Defiler's Lamellar Spaulders (20184) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | 12.7 | 12.7 | 10.8 | 10.7 | top |  |
| 25 | Darkspear Epaulets (272106) | 13.4 |  |  |  | 13.4 | 13.0 | 13.3 | 13.2 | 13.1 | 10.0 | 10.5 | top |  |
| 26 | Darkspear Spaulders (272108) | 13.3 |  |  |  | 13.3 | 12.9 | 12.9 | 11.8 | 11.9 | 11.3 | 10.6 | top |  |
| 27 | Mantle of Desire (278968) | 11.9 |  |  |  | 11.9 | 12.3 | 11.8 | 10.8 | 13.3 | 12.2 | 11.9 | top |  |
| 28 | Doomwarden Spaulders (278987) | 13.2 |  |  |  | 13.2 | 11.2 | 13.1 | 10.6 | 11.9 | 9.5 | 9.5 | top |  |
| 30 | Justice Pauldrons (273918) | 11.9 |  |  | 0.7 | 12.7 | 11.7 | 12.5 | 11.7 | 11.6 | 10.9 | 10.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 31 | Premier Scaled Shoulders (274233) | 10.0 |  |  | 2.6 | 12.6 | 12.3 | 12.4 | 11.5 | 11.6 | 11.2 | 10.6 | top |  |
| 33 | Soulforge Pauldrons (226987) | 10.9 |  |  | 1.5 | 12.4 | 11.5 | 12.3 | 11.7 | 12.0 | 9.7 | 9.2 | top, guide |  |
| 34 | Premier General's Lamellar Pauldrons (274255) | 11.0 |  |  | 1.4 | 12.4 | 11.7 | 12.2 | 11.0 | 11.1 | 10.8 | 10.0 | top |  |
| 36 | Patient Terror Pauldrons (278425) | 12.4 |  |  |  | 12.4 | 12.0 | 12.0 | 11.1 | 11.2 | 10.6 | 9.9 | top |  |
| 37 | Darkspear Pauldrons (272105) | 11.9 |  |  |  | 11.9 | 11.6 | 11.8 | 11.9 | 11.9 | 8.6 | 9.3 | top |  |
| 38 | Spaulders of Valor (16733) | 11.0 |  |  | 0.9 | 11.9 | 11.0 | 11.8 | 11.1 | 11.0 | 9.4 | 9.2 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Stockade Pauldrons (14552) | 11.7 |  |  |  | 11.7 | 10.6 | 11.6 | 10.7 | 10.8 | 8.8 | 8.5 | guide |  |
| 42 | Justice Epaulets (273914) | 10.9 |  |  | 0.5 | 11.4 | 11.1 | 11.1 | 10.3 | 10.3 | 9.8 | 9.3 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 44 | Slamshot Shoulders (13166) | 9.1 |  |  |  | 9.1 | 11.2 | 8.9 | 7.8 | 8.0 | 7.5 | 6.9 | guide |  |
| 46 | Ebonsteel Spaulders (12557) | 10.4 |  |  |  | 10.4 | 9.7 | 10.3 | 9.6 | 9.4 | 8.5 | 8.1 | guide |  |
| 47 | Blessed Plate Pauldrons (250586) | 8.3 |  |  | 2.1 | 10.4 | 10.4 | 10.2 | 9.7 | 9.6 | 9.4 | 9.0 | set partner |  |
| 57 | Bile-etched Spaulders (18384) | 9.5 |  |  |  | 9.5 | 8.7 | 9.4 | 8.7 | 8.7 | 7.5 | 7.1 | guide |  |
| 58 | Soulforge Epaulets (226979) | 8.0 |  |  | 1.5 | 9.5 | 9.0 | 9.4 | 8.6 | 8.5 | 8.4 | 7.9 | set partner |  |
| 61 | Warder's Pauldrons (250578) | 9.2 |  |  |  | 9.2 | 8.1 | 9.1 | 8.5 | 8.5 | 6.7 | 6.5 | guide |  |
| 62 | Shadowcraft Spaulders (16708) | 7.7 |  |  | 0.7 | 8.4 | 9.1 | 8.5 | 8.5 | 8.5 | 6.0 | 6.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Beaststalker's Mantle (16679) | 7.4 |  |  | 0.7 | 8.1 | 7.6 | 8.1 | 7.6 | 7.7 | 6.4 | 6.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Imperial Plate Shoulders (12428) | 6.6 |  |  | 1.3 | 8.0 | 7.7 | 7.8 | 7.2 | 7.1 | 7.1 | 6.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 98 | Stormshroud Shoulders (15058) | 6.5 |  |  | 0.6 | 7.1 | 6.6 | 6.8 | 6.7 | 7.5 | 5.7 | 5.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 115 | Pauldrons of Elements (16669) | 5.4 |  |  | 1.6 | 6.9 | 6.6 | 6.8 | 6.2 | 6.4 | 6.0 | 5.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Dreadmist Mantle (16701) | 5.0 |  |  | 1.6 | 6.6 | 6.7 | 6.5 | 6.2 | 6.5 | 5.8 | 5.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Wildheart Spaulders (16718) | 4.1 |  |  | 2.1 | 6.1 | 6.1 | 6.1 | 5.7 | 6.0 | 5.5 | 5.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Defias Enforcer's Shoulderpads (276741) | 5.8 |  |  |  | 5.8 | 5.9 | 5.6 | 5.3 | 5.4 | 4.9 | 4.7 | unvalued: set not in the sim |  |
| 185 | Magister's Mantle (16689) | 3.3 |  |  | 1.6 | 4.9 | 4.9 | 4.8 | 4.6 | 4.9 | 4.4 | 4.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Devout Mantle (16695) | 2.2 |  |  | 1.6 | 3.7 | 3.7 | 3.7 | 3.5 | 3.7 | 3.4 | 3.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 237 | Twilight Cultist Mantle (20406) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | 0.5 | 0.4 | 0.5 | 0.4 | unvalued: set not in the sim |  |

## back (32 of 1466 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 7.9 |  |  |  | 7.9 | 14.3 | 7.8 | 7.4 | 7.9 | 4.9 | 5.4 | top |  |
| 2 | Astral Veil (278539) | 7.6 |  |  |  | 7.6 | 13.7 | 7.4 | 6.9 | 7.6 | 6.0 | 5.9 | top, current | yes |
| 3 | Cloak of the Unerring (278412) | 7.3 |  |  |  | 7.3 | 12.7 | 7.2 | 6.8 | 7.3 | 5.4 | 5.5 | top |  |
| 4 | Decayer's Drape (278270) | 6.8 |  |  |  | 6.8 | 12.4 | 6.5 | 6.1 | 6.7 | 5.2 | 5.1 | top |  |
| 5 | Eskhandar's Pelt (18204) | 6.9 |  |  |  | 6.9 | 12.3 | 6.6 | 6.2 | 6.6 | 5.3 | 5.3 | top |  |
| 6 | Regent's Veil (278550) | 6.6 |  |  |  | 6.6 | 11.4 | 6.5 | 5.7 | 6.3 | 4.5 | 4.4 | top |  |
| 7 | Arcanoweave Cloak (272411) | 5.4 |  |  |  | 5.4 | 10.9 | 5.2 | 4.9 | 5.4 | 4.2 | 4.2 | top, guide |  |
| 8 | Cloak of the Verdant Conclave (278446) | 10.4 |  |  |  | 10.4 | 8.1 | 10.3 | 7.6 | 9.1 | 7.2 | 7.4 | top |  |
| 9 | Howler's Furs (272414) | 4.5 |  |  |  | 4.5 | 9.8 | 4.4 | 3.9 | 4.3 | 3.3 | 3.3 | top |  |
| 10 | Stalwart Cloak (272415) | 4.6 |  |  |  | 4.6 | 9.5 | 4.4 | 3.8 | 4.2 | 3.2 | 3.0 | top, guide |  |
| 11 | Drape of the Black March (278917) | 7.7 |  |  |  | 7.7 | 8.1 | 7.4 | 7.3 | 7.5 | 6.6 | 6.5 | top |  |
| 12 | Sapphiron Drape (17078) | 7.1 |  |  |  | 7.1 | 7.5 | 6.9 | 6.8 | 7.0 | 6.1 | 6.0 | top |  |
| 13 | Shifting Cloak (18511) | 6.3 |  |  |  | 6.3 | 5.6 | 6.4 | 6.5 | 7.3 | 4.0 | 4.6 | top, guide |  |
| 14 | Cloak of Flames (3475) | 2.0 |  |  |  | 2.0 | 7.1 | 1.8 | 1.5 | 1.8 | 1.1 | 1.1 | top |  |
| 15 | Drape of the Black Thorn (278215) | 6.7 |  |  |  | 6.7 | 7.0 | 6.4 | 6.2 | 6.3 | 5.7 | 5.5 | top |  |
| 16 | Phantom Commander Cloak (278259) | 6.2 |  |  |  | 6.2 | 6.0 | 6.3 | 6.6 | 6.5 | 4.1 | 4.8 | top |  |
| 17 | Shroud of Bygone Thrones (278514) | 6.2 |  |  |  | 6.2 | 6.2 | 6.2 | 6.0 | 6.2 | 4.7 | 4.8 | top |  |
| 18 | Cloak of Wild Majesty (280205) | 4.1 |  |  |  | 4.1 | 4.4 | 4.1 | 3.5 | 6.2 | 4.9 | 4.9 | top |  |
| 19 | Regal Direhorn Drape (280045) | 5.5 |  |  |  | 5.5 | 5.8 | 5.4 | 5.2 | 5.3 | 4.8 | 4.7 | top, guide |  |
| 20 | Cloak of the Tidemistress (276737) | 3.4 |  |  |  | 3.4 | 5.8 | 3.3 | 2.9 | 3.1 | 2.5 | 2.3 | top, guide |  |
| 21 | Windserpent Scaled Cloak (284866) | 3.3 |  |  |  | 3.3 | 5.8 | 3.3 | 3.3 | 3.4 | 2.0 | 2.3 | top |  |
| 22 | Pale Moon Cloak (18734) | 4.0 |  |  |  | 4.0 | 5.6 | 3.9 | 3.5 | 3.9 | 3.3 | 3.2 | top |  |
| 23 | Stoneskin Gargoyle Cape (13397) | 5.5 |  |  |  | 5.5 | 5.4 | 5.5 | 5.3 | 5.4 | 4.3 | 4.3 | top |  |
| 24 | Fel Cape (279269) | 5.5 |  |  |  | 5.5 | 5.5 | 5.3 | 5.0 | 5.1 | 4.5 | 4.3 | top, guide |  |
| 25 | Shadow Prowler's Cloak (22269) | 5.3 |  |  |  | 5.3 | 5.1 | 5.4 | 5.4 | 5.4 | 3.6 | 4.0 | top |  |
| 26 | Frostwolf Advisor's Cloak (19085) | 5.0 |  |  |  | 5.0 | 5.2 | 4.9 | 4.7 | 4.8 | 4.3 | 4.1 | top |  |
| 27 | Cape of the Black Baron (13340) | 4.8 |  |  |  | 4.8 | 4.9 | 4.9 | 5.1 | 5.0 | 3.4 | 3.9 | top |  |
| 28 | Deathguard's Cloak (20068) | 5.0 |  |  |  | 5.0 | 5.1 | 4.9 | 4.8 | 4.8 | 4.0 | 4.0 | top |  |
| 29 | Chromatic Cloak (18509) | 5.0 |  |  |  | 5.0 | 5.0 | 4.8 | 4.5 | 4.8 | 4.3 | 4.2 | top |  |
| 30 | Predator's Shroud (287044) | 5.0 |  |  |  | 5.0 | 4.9 | 5.0 | 4.8 | 4.9 | 3.7 | 3.8 | top |  |
| 60 | Redoubt Cloak (18495) | 3.9 |  |  |  | 3.9 | 3.2 | 3.9 | 3.6 | 3.7 | 2.3 | 2.3 | guide |  |
| 83 | Bloodmoon Cloak (12967) | 3.5 |  |  |  | 3.5 | 3.0 | 3.5 | 3.0 | 3.2 | 2.4 | 2.2 | guide |  |

## chest (54 of 3265 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 17.4 |  |  |  | 17.4 | 26.0 | 17.3 | 15.4 | 16.8 | 11.2 | 12.4 | top |  |
| 2 | Dynastic Breastplate (279486) | 18.9 |  |  |  | 18.9 | 25.5 | 18.3 | 16.9 | 17.2 | 15.7 | 15.0 | top |  |
| 3 | Convergence Plate (278500) | 24.1 |  |  |  | 24.1 | 22.8 | 23.7 | 20.5 | 21.6 | 20.4 | 19.6 | top, current | yes |
| 4 | Justice Breastplate (280928) | 22.4 |  |  | 0.7 | 23.1 | 21.0 | 22.7 | 18.9 | 20.4 | 19.3 | 18.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Robe of Withered Boughs (278236) | 11.9 |  |  |  | 11.9 | 22.9 | 11.5 | 10.8 | 11.8 | 9.3 | 9.2 | top |  |
| 6 | Blightbark Hauberk (278251) | 14.3 |  |  |  | 14.3 | 22.7 | 13.9 | 12.8 | 13.5 | 11.6 | 11.1 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 16.6 |  |  |  | 16.6 | 22.1 | 16.2 | 15.8 | 16.3 | 12.8 | 13.2 | top |  |
| 8 | Ritualforged Breastplate (280210) | 16.4 |  |  |  | 16.4 | 22.0 | 16.1 | 15.0 | 15.6 | 13.9 | 13.3 | top |  |
| 9 | Soulforge Chestguards (226992) | 18.9 |  |  | 1.5 | 20.4 | 18.0 | 20.2 | 17.0 | 18.2 | 16.4 | 15.8 | top, guide |  |
| 10 | Warplate of Burden (278452) | 20.2 |  |  |  | 20.2 | 20.2 | 20.0 | 19.6 | 19.2 | 16.8 | 16.9 | top |  |
| 11 | Tunic of the Restless (278449) | 14.0 |  |  |  | 14.0 | 20.1 | 13.9 | 13.4 | 14.0 | 9.5 | 10.2 | top |  |
| 12 | Breastplate of Bloodthirst (12757) | 14.8 |  |  |  | 14.8 | 19.8 | 14.8 | 14.4 | 14.8 | 10.6 | 11.2 | top |  |
| 13 | Robes of Dark Summons (280057) | 9.9 |  |  |  | 9.9 | 19.6 | 9.5 | 8.8 | 9.6 | 7.6 | 7.5 | top |  |
| 14 | Dawn Armor (252483) | 14.2 |  |  |  | 14.2 | 19.2 | 14.2 | 14.3 | 14.5 | 9.7 | 10.8 | top |  |
| 15 | Soulforge Breastplate (226973) | 17.5 |  |  | 1.5 | 19.1 | 19.2 | 18.6 | 17.7 | 17.7 | 16.9 | 16.1 | top |  |
| 16 | Justice Chestguard (280941) | 18.4 |  |  | 0.7 | 19.1 | 17.5 | 18.9 | 18.1 | 18.8 | 14.2 | 13.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 17 | Furbolg Rib Protector (280084) | 12.0 |  |  |  | 12.0 | 19.1 | 11.8 | 11.0 | 11.5 | 8.3 | 8.5 | top |  |
| 18 | Premier Warlord's Scaled Chestplate (274238) | 17.4 |  |  | 1.4 | 18.9 | 18.2 | 18.4 | 16.9 | 17.0 | 16.3 | 15.3 | top |  |
| 19 | Warden's Resolve (278979) | 18.8 |  |  |  | 18.8 | 17.1 | 18.6 | 17.4 | 16.9 | 16.5 | 15.6 | top |  |
| 20 | Breastplate of the Chromatic Flight (12895) | 17.6 |  |  |  | 17.6 | 16.4 | 17.5 | 16.3 | 16.3 | 13.6 | 13.3 | top, guide |  |
| 21 | Wildfang Chainmail (278544) | 13.1 |  |  |  | 13.1 | 17.4 | 13.1 | 12.2 | 12.6 | 9.3 | 9.5 | top |  |
| 22 | Cuirass of the Broken Oath (278275) | 17.4 |  |  |  | 17.4 | 16.8 | 17.2 | 16.8 | 16.8 | 13.3 | 13.6 | top |  |
| 23 | Premier Warlord's Lamellar Chestplate (274252) | 16.0 |  |  | 1.4 | 17.4 | 16.6 | 17.1 | 15.5 | 15.6 | 15.1 | 14.0 | top |  |
| 24 | Justice Tunic (280934) | 16.3 |  |  | 0.5 | 16.8 | 16.2 | 16.4 | 15.1 | 15.1 | 14.5 | 13.6 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 25 | Savage Gladiator Chain (11726) | 15.3 |  |  | 1.2 | 16.6 | 16.6 | 16.2 | 15.8 | 15.8 | 13.7 | 13.7 | top |  |
| 26 | Chain of the Dark Elder (278314) | 16.1 |  |  |  | 16.1 | 16.5 | 16.0 | 15.9 | 15.9 | 13.3 | 13.6 | top |  |
| 27 | Doomseer Breastplate (278956) | 16.4 |  |  |  | 16.4 | 16.1 | 15.9 | 15.0 | 14.7 | 14.3 | 13.5 | top |  |
| 29 | Breastplate of the Drowned Moon (278931) | 15.7 |  |  |  | 15.7 | 16.2 | 15.3 | 14.8 | 14.9 | 13.7 | 13.2 | top |  |
| 30 | Ironoak Breastplate (278207) | 15.5 |  |  |  | 15.5 | 13.8 | 15.3 | 13.8 | 13.9 | 11.9 | 11.1 | top |  |
| 33 | Shadowcraft Tunic (16721) | 10.5 |  |  | 0.7 | 11.2 | 14.9 | 11.3 | 11.0 | 11.2 | 7.8 | 8.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Premier Scaled Breastplate (274230) | 12.2 |  |  | 2.6 | 14.8 | 14.2 | 14.5 | 13.3 | 13.4 | 13.0 | 12.2 | top |  |
| 35 | Breastplate of Valor (16730) | 13.7 |  |  | 0.9 | 14.6 | 13.9 | 14.4 | 13.4 | 13.3 | 12.1 | 11.6 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Enriched Thorium Breastplate (250595) | 14.3 |  |  |  | 14.3 | 13.0 | 14.1 | 13.0 | 12.9 | 11.2 | 10.6 | guide |  |
| 39 | Blessed Plate Chest (250594) | 11.9 |  |  | 2.1 | 13.9 | 14.0 | 13.7 | 13.0 | 12.8 | 12.6 | 12.1 | set partner |  |
| 41 | Lightforge Breastplate (16726) | 12.2 |  |  | 1.6 | 13.9 | 13.3 | 13.6 | 12.4 | 12.5 | 12.2 | 11.4 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Soulforge Embrace (226984) | 12.3 |  |  | 1.5 | 13.8 | 13.1 | 13.6 | 12.4 | 12.4 | 12.1 | 11.2 | set partner |  |
| 45 | Ornate Adamantium Breastplate (15413) | 13.6 |  |  |  | 13.6 | 11.9 | 13.4 | 12.2 | 12.0 | 10.4 | 9.8 | guide |  |
| 47 | Energized Chestplate (18312) | 13.5 |  |  |  | 13.5 | 13.3 | 13.3 | 12.3 | 12.3 | 11.8 | 11.1 | guide |  |
| 51 | Deathbone Chestplate (14624) | 11.5 |  |  | 1.7 | 13.3 | 11.1 | 13.2 | 12.1 | 12.1 | 9.5 | 9.2 | guide |  |
| 55 | Enchanted Thorium Breastplate (12618) | 13.1 |  |  |  | 13.1 | 11.7 | 12.9 | 11.7 | 11.7 | 10.1 | 9.5 | guide |  |
| 62 | Beaststalker's Tunic (16674) | 11.6 |  |  | 0.7 | 12.3 | 11.7 | 12.3 | 11.9 | 11.9 | 9.5 | 9.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Vest of Elements (16666) | 10.5 |  |  | 1.6 | 12.0 | 12.1 | 11.8 | 11.2 | 11.4 | 10.6 | 10.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Imperial Plate Chest (12422) | 10.0 |  |  | 1.3 | 11.3 | 10.9 | 11.2 | 10.2 | 10.1 | 10.1 | 9.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 101 | Defias Enforcer's Chest (287020) | 9.8 |  |  |  | 9.8 | 9.7 | 9.9 | 9.8 | 9.8 | 7.3 | 7.7 | unvalued: set not in the sim |  |
| 112 | Bloodmail Hauberk (14611) | 7.8 |  |  | 1.4 | 9.3 | 8.5 | 9.2 | 8.5 | 9.5 | 7.8 | 7.5 | set partner |  |
| 129 | Stormshroud Armor (15056) | 7.9 |  |  | 0.6 | 8.5 | 8.2 | 8.0 | 8.1 | 8.8 | 7.0 | 7.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 140 | The Postmaster's Tunic (13388) | 6.6 |  |  | 1.7 | 8.3 | 8.6 | 8.2 | 7.9 | 8.3 | 7.4 | 7.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 187 | Cadaverous Armor (14637) | 6.6 |  |  | 0.8 | 7.4 | 7.4 | 7.3 | 7.0 | 7.4 | 6.5 | 6.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 216 | Wildheart Vest (16706) | 4.5 |  |  | 2.1 | 6.5 | 6.3 | 6.5 | 6.0 | 6.2 | 5.8 | 5.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Magister's Robes (16688) | 4.9 |  |  | 1.6 | 6.4 | 6.5 | 6.4 | 6.0 | 6.4 | 5.7 | 5.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Devout Robe (16690) | 4.3 |  |  | 1.6 | 5.9 | 5.9 | 5.8 | 5.4 | 5.8 | 5.2 | 5.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Dreadmist Robe (16700) | 4.0 |  |  | 1.6 | 5.6 | 5.3 | 5.5 | 4.9 | 5.4 | 4.7 | 4.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 243 | Dragonscale Breastplate (8367) | 5.0 |  |  |  | 5.0 | 4.4 | 5.0 | 4.2 | 4.3 | 4.2 | 3.9 | unvalued: unmodelled use |  |
| 302 | Twilight Cultist Robe (20407) | 0.7 |  |  |  | 0.7 | 0.6 | 0.7 | 0.6 | 0.6 | 0.6 | 0.6 | unvalued: set not in the sim |  |

## wrist (48 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 12.4 |  |  |  | 12.4 | 16.7 | 12.1 | 11.3 | 11.6 | 9.6 | 9.3 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 8.8 |  |  |  | 8.8 | 16.2 | 8.7 | 8.3 | 8.8 | 5.6 | 6.1 | top |  |
| 3 | Kindred Bands (278499) | 9.5 |  |  |  | 9.5 | 14.1 | 9.4 | 8.9 | 9.3 | 6.4 | 6.8 | top |  |
| 4 | Destructive Bindings (278948) | 7.7 |  |  |  | 7.7 | 13.5 | 7.7 | 6.8 | 10.0 | 6.9 | 7.3 | top |  |
| 5 | Stillwind's Bindings (278502) | 7.3 |  |  |  | 7.3 | 12.2 | 7.3 | 6.9 | 7.3 | 4.8 | 5.1 | top |  |
| 6 | Bracers of Borrowed Power (280211) | 11.9 |  |  |  | 11.9 | 12.1 | 11.8 | 11.4 | 11.5 | 10.0 | 9.9 | top |  |
| 7 | Moonwake Bands (278210) | 6.5 |  |  |  | 6.5 | 12.0 | 6.3 | 5.9 | 6.3 | 5.1 | 5.0 | top |  |
| 8 | Battleborn Armbraces (12936) | 6.9 |  |  |  | 6.9 | 11.9 | 6.5 | 6.0 | 6.2 | 5.4 | 5.2 | top |  |
| 9 | Armplates of Dominion (278685) | 11.8 |  |  |  | 11.8 | 10.6 | 11.7 | 9.3 | 10.3 | 9.8 | 9.4 | top |  |
| 10 | Vambraces of Echoing Stone (279494) | 10.8 |  |  |  | 10.8 | 11.3 | 10.4 | 10.2 | 10.3 | 9.4 | 9.2 | top |  |
| 11 | Dreamsap Wristguards (278542) | 5.9 |  |  |  | 5.9 | 11.3 | 5.7 | 5.3 | 5.8 | 4.6 | 4.5 | top |  |
| 12 | Bracers of Royal Authority (278549) | 8.3 |  |  |  | 8.3 | 10.9 | 8.1 | 7.4 | 7.6 | 7.0 | 6.7 | top |  |
| 13 | Spike Crested Bracers (280061) | 6.3 |  |  |  | 6.3 | 10.8 | 6.1 | 5.4 | 5.7 | 5.0 | 4.7 | top, guide |  |
| 14 | Slashclaw Bracers (13211) | 5.5 |  |  |  | 5.5 | 10.4 | 5.4 | 4.9 | 5.2 | 3.7 | 3.8 | top |  |
| 15 | Gargantuan Wristguards (280010) | 6.5 |  |  |  | 6.5 | 10.3 | 6.3 | 5.5 | 5.7 | 5.1 | 4.8 | top, guide |  |
| 16 | Blackmist Armguards (12966) | 4.9 |  |  |  | 4.9 | 10.0 | 4.7 | 4.1 | 4.7 | 3.6 | 3.5 | top, guide |  |
| 17 | Bearclaw Bracers (278322) | 9.8 |  |  |  | 9.8 | 9.8 | 9.5 | 8.9 | 9.0 | 8.5 | 8.1 | top |  |
| 18 | Time-Forgotten Bindings (287041) | 4.8 |  |  |  | 4.8 | 9.7 | 4.6 | 3.9 | 4.3 | 3.4 | 3.2 | top |  |
| 19 | Astral Bindings (278300) | 9.1 |  |  |  | 9.1 | 7.6 | 9.0 | 7.2 | 8.2 | 6.5 | 6.5 | top |  |
| 20 | Soulforge Bracers (226970) | 7.3 |  |  | 1.5 | 8.9 | 8.9 | 8.7 | 8.2 | 8.3 | 8.0 | 7.6 | top, guide |  |
| 21 | Berserker Bracers (19578) | 8.8 |  |  |  | 8.8 | 8.7 | 8.8 | 8.3 | 8.3 | 7.3 | 7.2 | top |  |
| 22 | Vambraces of Bound Spirit (278445) | 8.7 |  |  |  | 8.7 | 7.7 | 8.5 | 8.2 | 8.1 | 6.6 | 6.4 | top |  |
| 23 | Soulforge Wristguards (226985) | 6.9 |  |  | 1.5 | 8.5 | 7.9 | 8.4 | 7.7 | 7.8 | 7.1 | 6.7 | top, guide |  |
| 25 | Vigorsteel Vambraces (13951) | 7.1 |  |  |  | 7.1 | 8.1 | 7.0 | 6.3 | 6.4 | 5.4 | 5.2 | guide |  |
| 26 | Deepwell Armguards (278657) | 6.4 |  |  |  | 6.4 | 6.3 | 6.4 | 5.4 | 8.0 | 6.9 | 6.7 | top |  |
| 27 | Stormroot Bindings (278213) | 7.7 |  |  |  | 7.7 | 8.0 | 7.6 | 7.3 | 7.4 | 6.8 | 6.5 | top |  |
| 28 | Bracers of Natural Order (278458) | 7.6 |  |  |  | 7.6 | 7.9 | 7.5 | 7.0 | 7.3 | 6.7 | 6.4 | top |  |
| 29 | Forest Stalker's Bracers (19587) | 7.6 |  |  |  | 7.6 | 7.6 | 7.7 | 7.8 | 7.8 | 5.6 | 6.0 | top |  |
| 30 | Bracers of Unending Watch (278978) | 5.3 |  |  |  | 5.3 | 5.3 | 5.3 | 4.4 | 7.8 | 6.3 | 6.2 | top |  |
| 31 | Premier Legionnaire's Scaled Armguards (274234) | 7.7 |  |  |  | 7.7 | 7.4 | 7.6 | 6.8 | 6.9 | 6.6 | 6.1 | top |  |
| 32 | Lightforge Bracers (16722) | 6.1 |  |  | 1.6 | 7.7 | 7.4 | 7.7 | 7.2 | 7.2 | 6.6 | 6.4 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Berserker Bracers (19580) | 7.6 |  |  |  | 7.6 | 7.5 | 7.6 | 7.2 | 7.2 | 6.3 | 6.2 | top |  |
| 35 | Blessed Plate Bracers (250590) | 5.3 |  |  | 2.1 | 7.4 | 7.4 | 7.3 | 6.9 | 6.9 | 6.8 | 6.5 | top, guide |  |
| 36 | Vambraces of the Sadist (13400) | 7.3 |  |  |  | 7.3 | 7.3 | 7.1 | 6.7 | 6.6 | 6.3 | 6.0 | top |  |
| 37 | Bracers of Valor (16735) | 6.4 |  |  | 0.9 | 7.2 | 6.8 | 7.2 | 6.7 | 6.7 | 5.9 | 5.7 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Bindings of Elements (16671) | 3.9 |  |  | 1.6 | 5.5 | 7.0 | 5.4 | 5.0 | 5.2 | 4.8 | 4.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Soulforge Bindings (226977) | 5.2 |  |  | 1.5 | 6.8 | 6.5 | 6.7 | 6.2 | 6.2 | 6.0 | 5.7 | set partner |  |
| 45 | Warder's Wristguards (250583) | 6.8 |  |  |  | 6.8 | 6.0 | 6.7 | 6.3 | 6.3 | 4.8 | 4.7 | guide |  |
| 49 | Black Steel Bindings (22205) | 6.7 |  |  |  | 6.7 | 6.5 | 6.7 | 6.3 | 6.3 | 5.4 | 5.3 | guide |  |
| 50 | Beaststalker's Bindings (16681) | 5.9 |  |  | 0.7 | 6.6 | 6.3 | 6.7 | 6.6 | 6.5 | 4.9 | 5.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Gordok Bracers of Power (18533) | 5.9 |  |  |  | 5.9 | 5.8 | 5.8 | 5.3 | 5.3 | 5.2 | 4.9 | guide |  |
| 62 | Shadowcraft Bracers (16710) | 5.0 |  |  | 0.7 | 5.8 | 5.5 | 5.8 | 5.8 | 5.8 | 4.2 | 4.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Imperial Plate Bracers (12425) | 4.4 |  |  | 1.3 | 5.7 | 5.6 | 5.6 | 5.2 | 5.2 | 5.1 | 4.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 91 | Iron-Wrought Cuffs (287023) | 4.9 |  |  |  | 4.9 | 4.0 | 4.9 | 4.5 | 4.5 | 3.2 | 3.1 | guide |  |
| 115 | Dreadmist Bracers (16703) | 2.9 |  |  | 1.6 | 4.5 | 4.5 | 4.4 | 4.2 | 4.4 | 4.0 | 3.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Wildheart Bracers (16714) | 2.0 |  |  | 2.1 | 4.1 | 4.2 | 4.1 | 4.0 | 4.1 | 3.9 | 3.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Devout Bracers (16697) | 2.2 |  |  | 1.6 | 3.8 | 3.8 | 3.8 | 3.6 | 3.7 | 3.4 | 3.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Magister's Bindings (16683) | 1.4 |  |  | 1.6 | 3.0 | 2.9 | 2.9 | 2.7 | 2.9 | 2.6 | 2.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (56 of 2338 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legionmaster's Handgrips (278988) | 14.1 |  |  |  | 14.1 | 20.7 | 13.5 | 12.8 | 13.4 | 11.4 | 11.1 | top |  |
| 2 | Justice Gauntlets (280925) | 13.7 |  |  | 0.7 | 14.4 | 20.1 | 14.1 | 12.9 | 13.4 | 12.0 | 11.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Songwood Grasps (278941) | 9.5 |  |  |  | 9.5 | 19.7 | 9.2 | 8.0 | 11.4 | 8.5 | 8.5 | top |  |
| 4 | Great-Horn Gauntlets (278537) | 13.9 |  |  |  | 13.9 | 19.6 | 13.5 | 12.4 | 12.8 | 11.5 | 11.0 | top |  |
| 5 | Thunderwake Handguards (278510) | 11.4 |  |  |  | 11.4 | 18.7 | 11.0 | 10.1 | 10.8 | 9.0 | 8.7 | top |  |
| 6 | Justice Gauntlets (273909) | 11.8 |  |  | 0.7 | 12.5 | 17.1 | 12.2 | 11.2 | 11.6 | 10.5 | 10.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Huntmaster's Gauntlets (278277) | 16.7 |  |  |  | 16.7 | 15.6 | 16.4 | 13.9 | 15.0 | 14.0 | 13.5 | top |  |
| 8 | Gloves of Bitter Service (278464) | 12.3 |  |  |  | 12.3 | 16.5 | 12.1 | 10.1 | 11.5 | 8.3 | 8.5 | top |  |
| 9 | Talons of the Iron Raven (279503) | 16.5 |  |  |  | 16.5 | 13.8 | 16.4 | 13.0 | 15.0 | 11.7 | 12.2 | top |  |
| 10 | Voone's Vice Grips (13963) | 8.4 |  |  |  | 8.4 | 15.7 | 8.2 | 7.4 | 7.9 | 5.8 | 5.8 | top |  |
| 11 | Premier Champion's Scaled Gloves (274236) | 12.9 |  |  | 1.4 | 14.4 | 14.2 | 14.1 | 13.1 | 13.2 | 12.5 | 11.8 | top |  |
| 12 | Justice Handguards (280938) | 13.3 |  |  | 0.7 | 14.0 | 13.4 | 13.8 | 13.0 | 13.1 | 11.5 | 11.0 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 13 | Storm Gauntlets (12632) | 8.3 | 0.1 |  |  | 8.4 | 13.8 | 8.2 | 7.6 | 8.0 | 6.8 | 6.6 | top |  |
| 14 | Godhunter Grips (278390) | 10.7 |  |  |  | 10.7 | 13.3 | 10.7 | 10.4 | 10.7 | 7.9 | 8.3 | top |  |
| 15 | Mooncrusher Handguards (278924) | 12.6 |  |  |  | 12.6 | 10.8 | 12.5 | 10.2 | 11.4 | 9.2 | 9.1 | top |  |
| 16 | Soulforge Gauntlets (226975) | 11.0 |  |  | 1.5 | 12.5 | 12.6 | 12.2 | 11.6 | 11.7 | 11.1 | 10.7 | top, guide |  |
| 17 | Suffocating Gauntlets (278418) | 12.5 |  |  |  | 12.5 | 11.4 | 12.3 | 12.0 | 12.5 | 8.7 | 8.3 | top |  |
| 18 | Gloves of Stolen Divinity (280209) | 12.3 |  |  |  | 12.3 | 12.4 | 12.2 | 12.3 | 12.3 | 9.4 | 9.9 | top |  |
| 19 | Raider Gauntlets (272095) | 12.4 |  |  |  | 12.4 | 12.2 | 12.3 | 11.7 | 11.6 | 10.3 | 10.1 | top |  |
| 20 | Venomclasp Gauntlets (278938) | 12.3 |  |  |  | 12.3 | 12.1 | 11.9 | 11.1 | 11.1 | 10.5 | 9.9 | top |  |
| 21 | Justice Handguards (273917) | 11.5 |  |  | 0.7 | 12.3 | 11.7 | 12.1 | 11.3 | 11.5 | 10.1 | 9.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 22 | Premier Scaled Gauntlets (274227) | 9.3 |  |  | 2.6 | 11.9 | 11.7 | 11.7 | 10.9 | 11.0 | 10.6 | 10.1 | top |  |
| 23 | Premier Champion's Lamellar Gloves (274250) | 10.4 |  |  | 1.4 | 11.8 | 11.2 | 11.6 | 10.5 | 10.7 | 10.2 | 9.5 | top |  |
| 24 | Gauntlets of Accuracy (18349) | 6.9 |  |  |  | 6.9 | 11.7 | 6.9 | 6.6 | 6.7 | 4.6 | 5.0 | top |  |
| 25 | Soulforge Handguards (226990) | 10.2 |  |  | 1.5 | 11.7 | 10.8 | 11.5 | 11.3 | 11.2 | 9.4 | 9.2 | top, guide |  |
| 26 | Compound Gloves (287018) | 6.4 |  |  |  | 6.4 | 11.7 | 6.2 | 5.6 | 6.2 | 4.9 | 4.7 | top |  |
| 27 | Longwatch Handguards (278205) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | 11.4 | 11.3 | 8.3 | 8.9 | top |  |
| 28 | Gauntlets of Elements (16672) | 5.3 |  |  | 1.6 | 6.8 | 11.4 | 6.7 | 6.1 | 6.4 | 5.6 | 5.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Heavy Thorium Gauntlets (279264) | 11.3 |  |  |  | 11.3 | 10.2 | 11.2 | 10.5 | 10.5 | 8.4 | 8.2 | top, guide |  |
| 31 | Stormshroud Gloves (21278) | 5.2 |  |  | 0.6 | 5.8 | 11.1 | 5.5 | 5.2 | 5.5 | 4.5 | 4.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 32 | Gloves of Distant Self (278971) | 10.2 |  |  |  | 10.2 | 11.1 | 9.8 | 9.9 | 10.1 | 8.9 | 8.9 | top |  |
| 33 | Raider Gloves (272099) | 10.8 |  |  |  | 10.8 | 10.6 | 10.9 | 10.9 | 10.9 | 7.8 | 8.4 | top |  |
| 36 | Heartflame Gauntlets (280028) | 10.5 |  |  |  | 10.5 | 10.7 | 10.1 | 9.8 | 9.8 | 9.2 | 8.9 | top |  |
| 38 | Dreadmist Wraps (16705) | 3.9 |  |  | 1.6 | 5.4 | 10.4 | 5.3 | 4.7 | 5.2 | 4.2 | 4.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Stronghold Gauntlets (12639) | 10.4 |  |  |  | 10.4 | 9.6 | 10.0 | 9.8 | 9.6 | 8.4 | 8.1 | guide |  |
| 40 | Justicar's Gloves (250555) | 10.1 |  |  |  | 10.1 | 10.3 | 9.9 | 9.4 | 9.4 | 9.0 | 8.5 | top |  |
| 44 | Warder's Gloves (250553) | 10.1 |  |  |  | 10.1 | 9.0 | 10.0 | 9.4 | 9.4 | 7.3 | 7.1 | guide |  |
| 52 | Justice Gloves (280931) | 9.3 |  |  | 0.5 | 9.8 | 9.3 | 9.6 | 8.7 | 8.9 | 8.4 | 7.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 56 | Gauntlets of Valor (16737) | 8.6 |  |  | 0.9 | 9.5 | 9.0 | 9.4 | 8.9 | 8.8 | 7.8 | 7.6 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Deathbone Gauntlets (14622) | 7.7 |  |  | 1.7 | 9.4 | 8.0 | 9.4 | 8.6 | 8.7 | 7.0 | 6.8 | guide |  |
| 61 | Bloodmail Gauntlets (14615) | 7.7 |  |  | 1.4 | 9.2 | 9.3 | 8.9 | 8.5 | 8.6 | 8.1 | 7.8 | set partner |  |
| 62 | Blessed Plate Gauntlet (250588) | 7.2 |  |  | 2.1 | 9.3 | 9.1 | 9.1 | 8.5 | 8.5 | 8.3 | 7.9 | set partner |  |
| 68 | Sentinel's Gloves (250552) | 8.9 |  |  |  | 8.9 | 7.7 | 8.9 | 8.2 | 8.2 | 6.3 | 6.1 | guide |  |
| 70 | Stonegrip Gauntlets (13072) | 8.7 |  |  |  | 8.7 | 7.6 | 8.7 | 8.0 | 8.0 | 6.3 | 6.1 | guide |  |
| 76 | Justice Gloves (273913) | 7.9 |  |  | 0.5 | 8.4 | 8.0 | 8.3 | 7.5 | 7.6 | 7.2 | 6.7 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 77 | Soulforge Fists (226982) | 6.8 |  |  | 1.5 | 8.4 | 8.0 | 8.3 | 7.6 | 7.6 | 7.5 | 7.0 | set partner |  |
| 79 | Lightforge Gauntlets (16724) | 6.7 |  |  | 1.6 | 8.3 | 8.1 | 8.2 | 7.6 | 7.6 | 7.5 | 7.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Savage Gladiator Grips (11730) | 6.7 |  |  | 1.2 | 7.9 | 7.6 | 7.9 | 7.5 | 7.6 | 6.4 | 6.4 | set partner |  |
| 92 | Imperial Plate Gauntlets (250589) | 6.4 |  |  | 1.3 | 7.7 | 7.5 | 7.6 | 7.0 | 7.0 | 6.9 | 6.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 97 | Force Imbued Gauntlets (18383) | 7.7 | -0.1 |  |  | 7.6 | 6.4 | 7.5 | 6.7 | 6.6 | 5.6 | 5.2 | guide |  |
| 99 | Shadowcraft Gloves (16712) | 6.7 |  |  | 0.7 | 7.5 | 7.4 | 7.5 | 7.4 | 7.4 | 5.8 | 6.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Beaststalker's Gloves (16676) | 6.7 |  |  | 0.7 | 7.4 | 6.9 | 7.4 | 7.2 | 7.2 | 5.6 | 5.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Cadaverous Gloves (14640) | 4.8 |  |  | 0.8 | 5.7 | 5.8 | 5.6 | 5.3 | 5.3 | 5.1 | 4.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 192 | Magister's Gloves (16684) | 3.2 |  |  | 1.6 | 4.8 | 4.8 | 4.7 | 4.5 | 4.7 | 4.3 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Devout Gloves (16692) | 2.8 |  |  | 1.6 | 4.3 | 4.3 | 4.3 | 4.1 | 4.2 | 3.9 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Wildheart Gloves (16717) | 1.9 |  |  | 2.1 | 3.9 | 3.9 | 3.9 | 3.8 | 3.8 | 3.7 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (49 of 2172 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 14.0 |  |  |  | 14.0 | 18.6 | 13.6 | 12.6 | 13.0 | 10.8 | 10.4 | top |  |
| 2 | Girdle of the Drowned (278424) | 12.5 |  |  |  | 12.5 | 17.8 | 12.2 | 11.2 | 11.7 | 10.4 | 9.9 | top |  |
| 3 | Lover's Guile (278965) | 11.4 |  |  |  | 11.4 | 17.5 | 11.4 | 10.9 | 11.4 | 8.0 | 8.4 | top |  |
| 4 | Wildkeeper's Cord (278204) | 8.5 |  |  |  | 8.5 | 16.5 | 8.3 | 7.5 | 8.3 | 6.5 | 6.4 | top |  |
| 5 | Soulforge Belt (226971) | 9.6 |  |  | 1.5 | 11.2 | 16.2 | 10.9 | 10.0 | 10.4 | 9.4 | 9.0 | top, guide |  |
| 6 | Warbelt of the Wildlord (279497) | 11.6 |  |  |  | 11.6 | 16.1 | 11.4 | 10.5 | 11.1 | 9.7 | 9.3 | top |  |
| 7 | Waistband of Ala'ro (278320) | 10.8 |  |  |  | 10.8 | 16.1 | 10.5 | 9.7 | 10.3 | 8.7 | 8.4 | top |  |
| 8 | Primeval Beast Girdle (278393) | 16.0 |  |  |  | 16.0 | 15.7 | 15.7 | 15.1 | 15.3 | 13.0 | 12.6 | top, current | yes |
| 9 | Moonsplitter Cord (278308) | 10.7 |  |  |  | 10.7 | 15.8 | 10.6 | 10.6 | 10.9 | 7.3 | 8.1 | top |  |
| 10 | Shattering Star Girdle (278303) | 12.8 |  |  |  | 12.8 | 15.3 | 12.4 | 11.4 | 11.7 | 10.7 | 10.2 | top |  |
| 11 | Brigam Girdle (13142) | 9.3 |  |  |  | 9.3 | 14.2 | 9.0 | 8.0 | 8.4 | 7.4 | 7.0 | top, guide |  |
| 12 | Worldbreaker Belt (278989) | 13.1 |  |  |  | 13.1 | 13.5 | 12.8 | 12.2 | 12.3 | 11.6 | 11.2 | top |  |
| 13 | Fallen World Girdle (278926) | 13.1 |  |  |  | 13.1 | 11.8 | 12.9 | 12.2 | 11.9 | 11.2 | 10.7 | top |  |
| 14 | Waistguard of Hidden Splendor (278916) | 12.8 |  |  |  | 12.8 | 12.9 | 12.3 | 11.8 | 11.8 | 11.0 | 10.7 | top |  |
| 15 | Marksman's Girdle (22232) | 8.0 |  |  |  | 8.0 | 12.8 | 8.1 | 7.8 | 8.0 | 5.3 | 5.8 | top |  |
| 16 | Cord of Ancient Burden (278497) | 12.4 |  |  |  | 12.4 | 11.2 | 12.5 | 12.5 | 12.6 | 7.7 | 8.5 | top |  |
| 17 | Webwoven Sash (278659) | 7.2 |  |  |  | 7.2 | 12.5 | 7.0 | 6.3 | 7.0 | 5.6 | 5.4 | top |  |
| 18 | Darklash Girdle (278951) | 12.3 |  |  |  | 12.3 | 11.9 | 12.2 | 12.0 | 12.1 | 9.2 | 9.6 | top |  |
| 19 | Lightforge Belt (16723) | 8.1 |  |  | 1.6 | 9.7 | 12.2 | 9.5 | 8.8 | 9.1 | 8.4 | 8.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Vindicator's Belt (272404) | 11.7 |  |  |  | 11.7 | 12.1 | 11.4 | 10.9 | 10.9 | 10.4 | 10.0 | top, guide |  |
| 21 | Redeemer's Waistcord (272405) | 11.4 |  |  |  | 11.4 | 11.2 | 11.1 | 10.3 | 10.4 | 9.7 | 9.1 | top |  |
| 22 | Frost Giant Belt (279517) | 11.3 |  |  |  | 11.3 | 11.4 | 10.9 | 10.4 | 10.3 | 9.9 | 9.4 | top |  |
| 24 | Belt of Fallen Kingdoms (278513) | 11.0 |  |  |  | 11.0 | 9.8 | 10.8 | 10.5 | 10.4 | 8.2 | 8.0 | top |  |
| 25 | Defiler's Plate Girdle (20204) | 9.8 |  |  | 1.1 | 10.8 | 10.9 | 10.5 | 10.0 | 10.0 | 9.6 | 9.2 | top |  |
| 26 | Soulforge Waistguard (226986) | 9.3 |  |  | 1.5 | 10.9 | 10.3 | 10.7 | 10.0 | 10.1 | 9.2 | 8.7 | top, guide |  |
| 27 | Winterhide Cinch (278616) | 10.8 |  |  |  | 10.8 | 10.0 | 10.5 | 8.8 | 9.8 | 8.8 | 8.6 | top |  |
| 28 | Starcaller Cord (279489) | 10.3 |  |  |  | 10.3 | 10.6 | 10.1 | 9.6 | 9.9 | 8.8 | 8.4 | top |  |
| 29 | Belt of Valor (16736) | 9.4 |  |  | 0.9 | 10.3 | 9.6 | 10.2 | 9.7 | 9.7 | 7.9 | 7.9 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Rainbow Girdle (13384) | 10.2 |  |  |  | 10.2 | 10.2 | 10.1 | 9.8 | 9.7 | 8.6 | 8.4 | top |  |
| 32 | Premier Legionnaire's Scaled Belt (274235) | 10.1 |  |  |  | 10.1 | 9.8 | 10.0 | 8.9 | 9.1 | 8.7 | 8.0 | top |  |
| 34 | Warder's Waistguard (250573) | 10.1 |  |  |  | 10.1 | 9.3 | 10.0 | 9.5 | 9.5 | 7.5 | 7.4 | guide |  |
| 37 | Justicar's Waistguard (250575) | 9.6 |  |  |  | 9.6 | 9.7 | 9.4 | 8.9 | 8.9 | 8.4 | 8.0 | guide |  |
| 39 | Blessed Plate Belt (250592) | 7.5 |  |  | 2.1 | 9.5 | 9.7 | 9.4 | 9.0 | 9.0 | 8.8 | 8.4 | top |  |
| 43 | Soulforge Cord (226978) | 8.0 |  |  | 1.5 | 9.5 | 9.2 | 9.3 | 8.7 | 8.7 | 8.4 | 7.9 | set partner |  |
| 44 | Bloodmail Belt (14614) | 7.8 |  |  | 1.4 | 9.2 | 9.0 | 9.2 | 8.9 | 9.0 | 7.5 | 7.6 | set partner |  |
| 49 | Deathbone Girdle (14620) | 7.3 |  |  | 1.7 | 9.0 | 7.7 | 8.9 | 8.2 | 8.3 | 6.8 | 6.5 | guide |  |
| 52 | Officer's Waistguard (250571) | 8.9 |  |  |  | 8.9 | 8.7 | 8.9 | 8.4 | 8.4 | 7.2 | 7.1 | guide |  |
| 54 | Sentinel's Waistguard (250572) | 8.6 |  |  |  | 8.6 | 7.6 | 8.6 | 7.9 | 8.0 | 6.2 | 6.1 | guide |  |
| 74 | Goregasher Support (275623) | 7.5 |  |  |  | 7.5 | 7.3 | 7.4 | 6.7 | 6.7 | 6.5 | 6.0 | guide |  |
| 78 | Shadowcraft Belt (16713) | 6.6 |  |  | 0.7 | 7.3 | 7.3 | 7.4 | 7.3 | 7.3 | 5.7 | 5.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Clutchlord's Support (275626) | 7.1 |  |  |  | 7.1 | 6.7 | 7.0 | 6.2 | 6.3 | 6.0 | 5.5 | guide |  |
| 89 | Imperial Plate Belt (12424) | 5.8 |  |  | 1.3 | 7.1 | 6.9 | 7.0 | 6.5 | 6.4 | 6.3 | 6.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 106 | Beaststalker's Belt (16680) | 6.0 |  |  | 0.7 | 6.7 | 6.5 | 6.7 | 6.5 | 6.6 | 5.4 | 5.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Cadaverous Belt (14636) | 5.2 |  |  | 0.8 | 6.0 | 5.9 | 5.9 | 5.6 | 6.1 | 5.1 | 5.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 149 | Cord of Elements (16673) | 4.1 |  |  | 1.6 | 5.6 | 5.6 | 5.6 | 5.2 | 5.4 | 5.0 | 4.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Dreadmist Belt (16702) | 3.9 |  |  | 1.6 | 5.5 | 5.6 | 5.4 | 5.2 | 5.4 | 4.9 | 4.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Wildheart Belt (16716) | 3.1 |  |  | 2.1 | 5.2 | 5.1 | 5.1 | 4.8 | 5.0 | 4.7 | 4.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Belt (16685) | 3.0 |  |  | 1.6 | 4.5 | 4.6 | 4.5 | 4.3 | 4.6 | 4.1 | 3.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Devout Belt (16696) | 2.0 |  |  | 1.6 | 3.5 | 3.5 | 3.5 | 3.3 | 3.6 | 3.2 | 3.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (60 of 2638 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 15.1 |  |  |  | 15.1 | 25.6 | 14.5 | 13.4 | 13.9 | 12.3 | 11.9 | top |  |
| 2 | Legplates of Predatory Instinct (278411) | 17.7 |  |  |  | 17.7 | 25.4 | 17.3 | 15.7 | 16.4 | 14.7 | 13.9 | top |  |
| 3 | Justice Legguards (280940) | 17.1 |  |  | 0.7 | 17.9 | 23.8 | 17.5 | 15.8 | 16.5 | 13.6 | 13.0 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 4 | Mortal King Legguards (278486) | 23.7 |  |  |  | 23.7 | 22.0 | 23.4 | 20.5 | 21.5 | 19.0 | 18.9 | top |  |
| 5 | Outrider's Plate Legguards (22651) | 17.7 |  |  |  | 17.7 | 22.7 | 17.2 | 15.7 | 16.1 | 14.7 | 14.0 | top |  |
| 6 | Outrider's Chain Leggings (22673) | 17.6 |  |  |  | 17.6 | 22.2 | 17.4 | 17.1 | 17.3 | 12.6 | 13.3 | top |  |
| 7 | Dreadspun Legwraps (278934) | 13.5 |  |  |  | 13.5 | 21.8 | 13.0 | 12.2 | 13.3 | 10.9 | 10.7 | top |  |
| 8 | Premier General's Scaled Legplates (274240) | 19.6 |  |  | 1.4 | 21.1 | 21.0 | 20.6 | 19.3 | 19.4 | 18.4 | 17.4 | top |  |
| 9 | Wildweave Pants (278389) | 11.9 |  |  |  | 11.9 | 20.6 | 11.5 | 10.7 | 11.7 | 9.3 | 9.1 | top |  |
| 10 | Undertow Legplates (278932) | 19.6 |  |  |  | 19.6 | 20.4 | 19.0 | 18.6 | 18.5 | 17.5 | 17.0 | top |  |
| 11 | Justice Legguards (273916) | 14.6 |  |  | 0.7 | 15.3 | 20.4 | 15.0 | 13.5 | 14.1 | 11.6 | 11.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 12 | Leggings of the White Summit (278319) | 13.2 |  |  |  | 13.2 | 20.2 | 12.7 | 11.7 | 12.5 | 10.5 | 10.2 | top |  |
| 13 | Champion's Legplates (250598) | 18.8 |  |  |  | 18.8 | 19.7 | 18.3 | 18.0 | 17.8 | 16.8 | 16.4 | top |  |
| 14 | Overgrowth Leggings (279516) | 14.2 |  |  |  | 14.2 | 19.4 | 13.8 | 12.8 | 13.4 | 11.7 | 11.1 | top |  |
| 15 | Legguards of the Last Stand (278267) | 18.8 |  |  |  | 18.8 | 17.6 | 18.6 | 17.6 | 18.0 | 14.4 | 13.8 | top |  |
| 16 | Justice Leggings (280927) | 18.0 |  |  | 0.7 | 18.6 | 18.6 | 18.2 | 17.1 | 17.2 | 16.3 | 15.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Prestor's Stride (278553) | 13.8 |  |  |  | 13.8 | 18.2 | 13.8 | 13.0 | 13.4 | 9.7 | 10.1 | top |  |
| 18 | Nightsaber Leggings (279488) | 13.6 |  |  |  | 13.6 | 18.2 | 13.6 | 12.9 | 13.4 | 9.4 | 9.8 | top |  |
| 19 | Dusksong Dungarees (278294) | 18.0 |  |  |  | 18.0 | 16.4 | 17.8 | 15.9 | 17.2 | 13.3 | 13.9 | top |  |
| 20 | Pristine Scorpid Leggings (252606) | 16.4 |  |  |  | 16.4 | 17.6 | 15.9 | 15.9 | 15.8 | 14.7 | 14.5 | top |  |
| 21 | Leggings of Ancient Council (278443) | 16.9 |  |  |  | 16.9 | 17.4 | 16.4 | 15.9 | 16.1 | 14.7 | 14.2 | top |  |
| 22 | Talusguard Legplates (278920) | 17.1 |  |  |  | 17.1 | 15.8 | 16.9 | 16.4 | 16.1 | 14.7 | 14.1 | top |  |
| 23 | Soulforge Legguards (226988) | 15.5 |  |  | 1.5 | 17.0 | 15.8 | 16.8 | 15.8 | 15.8 | 14.4 | 13.8 | top, guide |  |
| 24 | Azerothium Legplates (279265) | 17.0 |  |  |  | 17.0 | 16.4 | 16.9 | 15.9 | 15.9 | 13.7 | 13.5 | top, guide |  |
| 25 | Premier General's Lamellar Legplates (274254) | 15.3 |  |  | 1.4 | 16.7 | 16.0 | 16.4 | 14.9 | 15.1 | 14.4 | 13.4 | top |  |
| 26 | Greatbear Legguards (278958) | 16.6 |  |  |  | 16.6 | 14.7 | 16.6 | 14.6 | 15.7 | 11.7 | 12.0 | top |  |
| 28 | Miststalker Leggings (278414) | 14.8 |  |  |  | 14.8 | 16.0 | 14.3 | 14.5 | 14.6 | 13.1 | 13.0 | top |  |
| 29 | Legplates of Vigilance (22328) | 12.8 |  |  |  | 12.8 | 16.0 | 12.6 | 11.3 | 11.6 | 8.5 | 8.2 | guide |  |
| 30 | Justice Leggings (273908) | 15.3 |  |  | 0.7 | 15.9 | 15.9 | 15.6 | 14.6 | 14.7 | 13.9 | 13.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 31 | Justice Legplates (280933) | 15.3 |  |  | 0.5 | 15.8 | 15.3 | 15.4 | 14.2 | 14.3 | 13.6 | 12.8 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 32 | Premier Scaled Leggings (274232) | 13.2 |  |  | 2.6 | 15.8 | 15.5 | 15.4 | 14.4 | 14.4 | 13.9 | 13.2 | top |  |
| 34 | Legplates of Valor (16732) | 14.2 |  |  | 0.9 | 15.1 | 14.7 | 15.0 | 14.4 | 14.0 | 13.5 | 13.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Outrider's Leather Pants (22740) | 15.0 |  |  |  | 15.0 | 14.6 | 14.9 | 14.7 | 14.7 | 11.1 | 11.5 | top |  |
| 38 | Soulforge Legplates (226972) | 12.7 |  |  | 1.5 | 14.2 | 14.0 | 14.0 | 13.0 | 13.1 | 12.6 | 11.9 | set partner |  |
| 40 | Justice Legplates (273912) | 13.4 |  |  | 0.5 | 13.8 | 13.5 | 13.5 | 12.5 | 12.6 | 11.9 | 11.2 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 41 | Enriched Thorium Leggings (250596) | 13.8 |  |  |  | 13.8 | 12.6 | 13.6 | 12.5 | 12.5 | 10.7 | 10.2 | guide |  |
| 44 | Magically Fortified Legguards (284261) | 13.6 |  |  |  | 13.6 | 12.7 | 13.4 | 12.3 | 12.3 | 10.9 | 10.3 | guide |  |
| 47 | Lightforge Legplates (16728) | 11.8 |  |  | 1.6 | 13.5 | 13.1 | 13.4 | 12.6 | 12.6 | 11.5 | 11.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Blessed Plate Leggings (250591) | 11.1 |  |  | 2.1 | 13.1 | 12.9 | 12.9 | 12.1 | 12.0 | 11.7 | 11.0 | set partner |  |
| 54 | Enchanted Thorium Leggings (12619) | 12.5 |  |  |  | 12.5 | 11.4 | 12.3 | 11.3 | 11.3 | 9.8 | 9.3 | guide |  |
| 56 | Deathbone Legguards (14623) | 10.6 |  |  | 1.7 | 12.3 | 10.5 | 12.3 | 11.2 | 11.3 | 9.1 | 8.8 | guide |  |
| 57 | Savage Gladiator Leggings (11728) | 11.1 |  |  | 1.2 | 12.3 | 11.9 | 12.3 | 11.9 | 11.9 | 9.8 | 9.9 | set partner |  |
| 61 | Defias Enforcer's Legguards (276746) | 7.3 |  |  |  | 7.3 | 12.1 | 7.3 | 7.1 | 7.3 | 4.6 | 5.2 | unvalued: set not in the sim |  |
| 62 | Warmaster Legguards (12935) | 11.5 |  |  |  | 11.5 | 9.8 | 11.2 | 10.7 | 12.1 | 9.0 | 8.8 | guide |  |
| 69 | Magister's Leggings (16687) | 5.3 |  |  | 1.6 | 6.9 | 11.5 | 6.7 | 6.1 | 6.7 | 5.6 | 5.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Soulforge Leggings (226980) | 9.9 |  |  | 1.5 | 11.5 | 10.9 | 11.3 | 10.3 | 10.3 | 10.1 | 9.4 | set partner |  |
| 73 | Bloodmail Legguards (14612) | 9.9 |  |  | 1.4 | 11.4 | 11.1 | 11.4 | 10.8 | 11.0 | 9.4 | 9.3 | set partner |  |
| 74 | Beaststalker's Pants (16678) | 10.5 |  |  | 0.7 | 11.2 | 10.7 | 11.3 | 11.2 | 11.1 | 8.4 | 8.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Imperial Plate Leggings (12429) | 9.6 |  |  | 1.3 | 10.9 | 10.6 | 10.7 | 9.8 | 9.8 | 9.7 | 9.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 83 | Wraithplate Leggings (18690) | 10.8 |  |  |  | 10.8 | 9.4 | 10.5 | 10.1 | 9.6 | 8.7 | 8.1 | guide |  |
| 87 | Legplates of the Eternal Guardian (11927) | 10.4 |  |  |  | 10.4 | 8.3 | 10.4 | 10.4 | 10.4 | 6.0 | 6.0 | guide |  |
| 97 | Shadowcraft Pants (16709) | 9.0 |  |  | 0.7 | 9.7 | 9.3 | 9.9 | 9.8 | 9.8 | 7.0 | 7.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Krol'dok Warplate Legplates (287013) | 9.3 |  |  |  | 9.3 | 8.2 | 9.2 | 8.3 | 8.3 | 6.9 | 6.6 | guide: set not in the sim |  |
| 116 | Wildheart Kilt (16719) | 6.7 |  |  | 2.1 | 8.8 | 9.0 | 8.7 | 8.3 | 8.5 | 7.9 | 7.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Kilt of Elements (16668) | 7.1 |  |  | 1.6 | 8.7 | 8.7 | 8.6 | 8.1 | 8.2 | 7.7 | 7.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Stormshroud Pants (15057) | 7.6 |  |  | 0.6 | 8.2 | 8.0 | 7.8 | 7.9 | 8.7 | 6.8 | 6.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 151 | Cadaverous Leggings (14638) | 7.1 |  |  | 0.8 | 8.0 | 7.8 | 7.8 | 7.4 | 7.9 | 6.8 | 6.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 183 | The Postmaster's Trousers (13389) | 5.3 |  |  | 1.7 | 7.0 | 7.2 | 7.0 | 6.6 | 6.9 | 6.3 | 6.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 184 | Dreadmist Leggings (16699) | 5.5 |  |  | 1.6 | 7.1 | 7.2 | 7.0 | 6.6 | 6.9 | 6.2 | 6.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 214 | Devout Skirt (16694) | 4.2 |  |  | 1.6 | 5.8 | 5.8 | 5.7 | 5.4 | 5.6 | 5.1 | 4.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (51 of 2212 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 9.8 |  |  |  | 9.8 | 19.7 | 9.5 | 8.4 | 9.4 | 7.3 | 7.1 | top |  |
| 2 | Monolith Sabatons (278439) | 12.9 |  |  |  | 12.9 | 17.0 | 12.7 | 11.5 | 12.0 | 9.5 | 9.3 | top |  |
| 3 | Boots of Emerald Lightning (278444) | 11.3 |  |  |  | 11.3 | 16.9 | 11.3 | 10.6 | 11.1 | 7.8 | 8.1 | top |  |
| 4 | Direclaw Greaves (278459) | 16.0 |  |  |  | 16.0 | 16.7 | 15.5 | 15.2 | 15.1 | 14.3 | 13.9 | top |  |
| 5 | Justice Greaves (280926) | 15.2 |  |  | 0.7 | 15.8 | 16.1 | 15.4 | 14.8 | 14.8 | 14.0 | 13.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Ashleaf Treads (278409) | 10.4 |  |  |  | 10.4 | 16.0 | 10.2 | 9.2 | 10.0 | 7.2 | 7.1 | top |  |
| 7 | Dreadbound Sabatons (278974) | 15.9 |  |  |  | 15.9 | 15.5 | 15.6 | 15.0 | 14.9 | 13.1 | 12.7 | top |  |
| 8 | Justice Sabatons (280939) | 14.8 |  |  | 0.7 | 15.6 | 13.8 | 15.4 | 13.1 | 13.9 | 12.4 | 11.9 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 9 | Premier Centurion's Scaled Boots (274237) | 13.4 |  |  | 1.4 | 14.8 | 14.6 | 14.6 | 13.5 | 13.6 | 13.0 | 12.2 | top |  |
| 10 | Earthshaker Sabatons (278961) | 14.6 |  |  |  | 14.6 | 12.8 | 14.4 | 11.4 | 12.6 | 11.9 | 11.4 | top |  |
| 11 | Bloodmail Boots (14616) | 8.2 |  |  | 1.4 | 9.6 | 14.6 | 9.5 | 8.8 | 9.3 | 7.5 | 7.5 | top |  |
| 12 | Depleted Thorium Sabatons (279263) | 14.0 |  |  |  | 14.0 | 14.1 | 13.7 | 12.9 | 12.9 | 12.3 | 11.6 | top, guide |  |
| 13 | Justice Sabatons (273919) | 13.1 |  |  | 0.7 | 13.9 | 12.3 | 13.7 | 11.7 | 12.4 | 11.0 | 10.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 14 | Grovewalker Treads (278211) | 8.5 |  |  |  | 8.5 | 13.6 | 8.5 | 8.4 | 8.6 | 5.8 | 6.4 | top |  |
| 15 | Justice Greaves (273911) | 12.7 |  |  | 0.7 | 13.4 | 13.6 | 13.1 | 12.5 | 12.5 | 11.8 | 11.4 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 16 | Windreaver Greaves (13967) | 8.3 |  |  |  | 8.3 | 13.0 | 8.3 | 8.0 | 8.2 | 5.5 | 6.0 | top |  |
| 17 | Justice Treads (280932) | 12.4 |  |  | 0.5 | 12.8 | 12.5 | 12.5 | 11.7 | 11.7 | 11.1 | 10.5 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 18 | Pulsewalker Boots (278919) | 12.5 |  |  |  | 12.5 | 12.1 | 12.4 | 12.3 | 12.2 | 9.4 | 9.8 | top |  |
| 19 | Greaves of Withering Despair (22240) | 7.3 |  |  |  | 7.3 | 12.5 | 7.1 | 6.4 | 6.9 | 5.8 | 5.5 | top |  |
| 20 | Rootbreaker Boots (278214) | 12.3 |  |  |  | 12.3 | 11.9 | 12.3 | 11.6 | 11.5 | 10.0 | 9.8 | top |  |
| 21 | Broodweaver's Sabatons (279496) | 12.3 |  |  |  | 12.3 | 12.1 | 12.1 | 11.2 | 11.2 | 10.7 | 10.1 | top |  |
| 22 | Stillwater Striders (278930) | 12.2 |  |  |  | 12.2 | 11.9 | 12.1 | 12.1 | 12.1 | 8.9 | 9.5 | top |  |
| 23 | Soulforge Warboots (226974) | 10.6 |  |  | 1.5 | 12.1 | 12.1 | 12.0 | 11.2 | 11.3 | 10.9 | 10.3 | top, guide |  |
| 24 | Premier Scaled Sabatons (274226) | 9.5 |  |  | 2.6 | 12.1 | 11.9 | 11.9 | 11.1 | 11.2 | 10.8 | 10.2 | top |  |
| 25 | Soulforge Sabatons (226991) | 10.4 |  |  | 1.5 | 12.0 | 11.2 | 11.8 | 10.8 | 10.9 | 10.0 | 9.4 | top, guide |  |
| 26 | Premier Centurion's Lamellar Boots (274251) | 10.5 |  |  | 1.4 | 12.0 | 11.3 | 11.8 | 10.6 | 10.8 | 10.4 | 9.6 | top |  |
| 27 | Foreststalker Treads (278480) | 11.5 |  |  |  | 11.5 | 11.2 | 11.4 | 11.2 | 11.3 | 8.5 | 8.9 | top |  |
| 28 | Defiler's Plate Greaves (20208) | 10.4 |  |  | 1.1 | 11.5 | 11.1 | 11.4 | 10.9 | 10.7 | 9.5 | 9.3 | top |  |
| 29 | Justice Treads (273915) | 10.4 |  |  | 0.5 | 10.9 | 10.6 | 10.6 | 9.8 | 9.9 | 9.4 | 8.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 30 | Boots of Valor (16734) | 9.5 |  |  | 0.9 | 10.3 | 9.7 | 10.2 | 9.4 | 9.4 | 8.4 | 8.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Warder's Sabatons (250563) | 10.1 |  |  |  | 10.1 | 9.2 | 9.9 | 9.4 | 9.4 | 7.6 | 7.4 | guide |  |
| 39 | Savage Gladiator Greaves (11731) | 8.6 |  |  | 1.2 | 9.8 | 9.5 | 9.8 | 9.5 | 9.5 | 7.8 | 7.9 | set partner |  |
| 40 | Sapphiron's Scale Boots (13070) | 9.7 |  |  |  | 9.7 | 9.3 | 9.6 | 9.0 | 9.0 | 7.9 | 7.7 | guide |  |
| 44 | Lightforge Boots (16725) | 7.9 |  |  | 1.6 | 9.6 | 9.2 | 9.4 | 8.6 | 8.6 | 8.5 | 7.9 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Shadowcraft Boots (16711) | 7.5 |  |  | 0.7 | 8.2 | 9.4 | 8.3 | 8.2 | 8.3 | 5.8 | 6.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Deathbone Sabatons (14621) | 7.6 |  |  | 1.7 | 9.4 | 8.0 | 9.3 | 8.6 | 8.6 | 7.0 | 6.8 | guide |  |
| 54 | Blessed Plate Boots (250587) | 7.1 |  |  | 2.1 | 9.2 | 9.2 | 9.1 | 8.6 | 8.5 | 8.4 | 8.0 | set partner |  |
| 58 | Beaststalker's Boots (16675) | 8.2 |  |  | 0.7 | 9.0 | 8.5 | 9.1 | 8.9 | 8.8 | 6.6 | 7.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Master Cannoneer Boots (13381) | 9.0 |  |  |  | 9.0 | 8.5 | 8.9 | 8.3 | 8.5 | 7.1 | 6.6 | guide |  |
| 60 | Soulforge Treads (226983) | 7.5 |  |  | 1.5 | 9.0 | 8.6 | 8.9 | 8.1 | 8.1 | 8.0 | 7.5 | set partner |  |
| 62 | Boots of Elements (16670) | 7.2 |  |  | 1.6 | 8.8 | 8.8 | 8.8 | 8.7 | 8.6 | 7.5 | 7.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Entrenching Boots (22270) | 8.7 |  |  |  | 8.7 | 8.3 | 8.5 | 7.9 | 8.0 | 7.2 | 6.9 | guide |  |
| 73 | Imperial Plate Boots (12426) | 7.0 |  |  | 1.3 | 8.3 | 8.0 | 8.2 | 7.5 | 7.4 | 7.4 | 6.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 125 | Dreadmist Sandals (16704) | 4.9 |  |  | 1.6 | 6.5 | 6.5 | 6.4 | 6.0 | 6.3 | 5.7 | 5.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Cadaverous Walkers (14641) | 5.6 |  |  | 0.8 | 6.4 | 6.2 | 6.3 | 5.7 | 5.8 | 5.5 | 5.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 142 | The Postmaster's Treads (13391) | 4.6 |  |  | 1.7 | 6.3 | 6.3 | 6.2 | 5.9 | 6.2 | 5.6 | 5.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 183 | Wildheart Boots (16715) | 3.4 |  |  | 2.1 | 5.5 | 5.4 | 5.4 | 5.1 | 5.2 | 4.9 | 4.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Boots (16682) | 3.6 |  |  | 1.6 | 5.1 | 5.2 | 5.1 | 4.9 | 5.1 | 4.6 | 4.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 215 | Defias Enforcer's Prowlers (287021) | 4.7 |  |  |  | 4.7 | 4.7 | 4.7 | 4.2 | 4.3 | 4.0 | 3.8 | unvalued: set not in the sim |  |
| 218 | Devout Sandals (16691) | 2.7 |  |  | 1.6 | 4.3 | 4.3 | 4.3 | 4.0 | 4.2 | 3.9 | 3.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 234 | Stormcloth Boots (10039) | 3.6 |  |  |  | 3.6 | 3.6 | 3.5 | 3.3 | 3.4 | 3.0 | 2.9 | unvalued: set not in the sim |  |

## finger (43 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 7.6 |  |  |  | 7.6 | 16.1 | 7.5 | 7.2 | 7.8 | 5.0 | 5.6 | top |  |
| 2 | Gloomrunner's Ring (278426) | 7.0 |  |  |  | 7.0 | 14.6 | 6.9 | 6.4 | 7.0 | 4.3 | 4.7 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 6.3 |  |  |  | 6.3 | 13.3 | 6.0 | 5.6 | 6.2 | 4.7 | 4.7 | top |  |
| 4 | Signet of Darkhallow (278981) | 6.7 |  |  |  | 6.7 | 13.3 | 6.5 | 6.0 | 6.7 | 5.0 | 5.0 | top |  |
| 5 | Don Julio's Band (19325) | 6.4 |  |  |  | 6.4 | 11.8 | 6.0 | 5.7 | 6.1 | 4.8 | 4.8 | top, guide |  |
| 6 | Ring of Last Light (278311) | 6.9 |  |  |  | 6.9 | 11.4 | 6.6 | 6.3 | 6.7 | 5.5 | 5.4 | top |  |
| 7 | Warden's Signet of Ferocity (275981) | 5.5 |  |  |  | 5.5 | 10.8 | 5.3 | 4.7 | 5.3 | 4.1 | 4.0 | top, guide |  |
| 8 | Cutthroat's Signet (272408) | 5.8 |  |  |  | 5.8 | 10.8 | 5.7 | 5.5 | 5.9 | 3.5 | 4.0 | top, guide |  |
| 9 | Rune Band of Wizardry (22339) | 5.3 |  |  |  | 5.3 | 10.7 | 5.2 | 4.8 | 5.2 | 4.0 | 4.0 | top, guide |  |
| 10 | Watcher's Signet of Ferocity (275976) | 4.9 |  |  |  | 4.9 | 10.2 | 4.7 | 4.2 | 4.7 | 3.6 | 3.5 | top |  |
| 11 | Tracker's Signet of Ferocity (275972) | 4.3 |  |  |  | 4.3 | 9.6 | 4.2 | 3.7 | 4.1 | 3.1 | 3.1 | top |  |
| 12 | The Uncertain Circle (278945) | 9.5 |  |  |  | 9.5 | 8.2 | 9.6 | 8.2 | 9.1 | 6.4 | 7.0 | top |  |
| 13 | Initiate's Signet of Ferocity (275968) | 4.0 |  |  |  | 4.0 | 9.2 | 3.8 | 3.3 | 3.8 | 2.8 | 2.8 | top |  |
| 14 | Ring of Violet Diamonds (278921) | 9.2 |  |  |  | 9.2 | 8.8 | 9.0 | 7.6 | 8.7 | 7.6 | 7.7 | top, current | yes |
| 15 | Warden's Signet of Brilliance (275982) | 8.4 |  |  |  | 8.4 | 9.0 | 8.1 | 8.1 | 8.3 | 7.3 | 7.2 | top, guide |  |
| 16 | Channeler's Ring (272406) | 3.5 |  |  |  | 3.5 | 8.9 | 3.3 | 3.1 | 3.6 | 2.5 | 2.5 | top |  |
| 17 | Tarnished Elven Ring (18500) | 3.8 |  |  |  | 3.8 | 8.8 | 3.8 | 3.6 | 3.9 | 2.1 | 2.5 | top |  |
| 18 | Venomvessel Ring (280015) | 3.2 |  |  |  | 3.2 | 8.8 | 3.0 | 2.5 | 3.0 | 2.0 | 1.9 | top, guide |  |
| 19 | Blackstone Ring (17713) | 3.4 |  |  |  | 3.4 | 8.7 | 3.2 | 2.9 | 3.3 | 2.4 | 2.3 | top, guide |  |
| 20 | Band of the Better Half (284716) | 8.1 |  |  |  | 8.1 | 7.1 | 8.0 | 6.0 | 7.2 | 6.4 | 6.4 | top |  |
| 21 | Nighthunt Signet (278547) | 7.7 |  |  |  | 7.7 | 8.1 | 7.6 | 7.6 | 7.9 | 6.2 | 6.4 | top |  |
| 22 | Purified Loop (278927) | 8.0 |  |  |  | 8.0 | 8.0 | 7.9 | 7.8 | 8.1 | 6.2 | 6.2 | top, current | yes |
| 23 | Watcher's Signet of Brilliance (275977) | 7.4 |  |  |  | 7.4 | 7.9 | 7.1 | 7.1 | 7.2 | 6.3 | 6.3 | top |  |
| 24 | Warden's Signet of Vigilance (275984) | 7.9 |  |  |  | 7.9 | 6.0 | 7.8 | 5.9 | 7.1 | 5.0 | 5.1 | top, guide |  |
| 25 | Ring of Root and Star (278506) | 7.8 |  |  |  | 7.8 | 6.3 | 7.7 | 5.7 | 6.9 | 5.5 | 5.6 | top |  |
| 26 | Watcher's Signet of Vigilance (275980) | 7.5 |  |  |  | 7.5 | 5.6 | 7.4 | 5.6 | 6.7 | 4.7 | 4.8 | top |  |
| 27 | Tracker's Signet of Vigilance (275975) | 7.0 |  |  |  | 7.0 | 5.2 | 6.9 | 5.1 | 6.2 | 4.4 | 4.5 | top |  |
| 28 | Don Mauricio's Band of Domination (22433) | 6.5 |  |  |  | 6.5 | 7.0 | 6.3 | 6.2 | 6.4 | 5.6 | 5.5 | top, guide |  |
| 29 | Ring of Feral Hunger (279512) | 6.2 |  |  |  | 6.2 | 6.8 | 6.1 | 6.0 | 6.3 | 5.5 | 5.3 | top |  |
| 31 | Basaltus' Seal (278269) | 6.5 |  |  |  | 6.5 | 6.0 | 6.4 | 6.4 | 6.2 | 5.9 | 5.8 | top |  |
| 32 | Tracker's Signet of Brilliance (275973) | 6.0 |  |  |  | 6.0 | 6.4 | 5.8 | 5.8 | 5.9 | 5.2 | 5.1 | top |  |
| 33 | Initiate's Signet of Vigilance (275971) | 6.2 |  |  |  | 6.2 | 4.6 | 6.2 | 4.4 | 5.5 | 3.9 | 4.1 | top |  |
| 35 | Dragonslayer's Signet (18403) | 5.9 |  |  |  | 5.9 | 6.2 | 5.7 | 5.5 | 5.8 | 5.0 | 4.9 | top |  |
| 38 | The Postmaster's Seal (13392) | 3.7 |  |  | 1.7 | 5.4 | 5.7 | 5.3 | 5.2 | 5.4 | 4.9 | 4.8 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 47 | Drakeclaw Band of the Monkey (10795, suffix 609) | 4.3 |  |  |  | 4.3 | 3.9 | 4.4 | 4.4 | 4.4 | 2.6 | 2.9 | guide |  |
| 54 | Blood of the Martyr (17045) | 4.1 |  |  |  | 4.1 | 4.3 | 4.0 | 3.8 | 4.1 | 3.5 | 3.4 | guide |  |
| 56 | Ezra's Seal of Authenticity (276396) | 3.9 |  |  |  | 3.9 | 3.5 | 3.9 | 3.7 | 4.3 | 2.8 | 2.8 | guide |  |
| 57 | Ring of Awareness (272409) | 4.2 |  |  |  | 4.2 | 3.6 | 4.2 | 4.0 | 4.2 | 2.5 | 2.6 | guide |  |
| 62 | Band of Flesh (13373) | 4.1 |  |  |  | 4.1 | 4.0 | 4.0 | 3.8 | 3.9 | 3.2 | 3.1 | guide |  |
| 65 | Band of the Steadfast Hero (22331) | 4.0 |  |  |  | 4.0 | 3.5 | 4.0 | 3.8 | 4.0 | 2.5 | 2.5 | guide |  |
| 75 | Naglering (11669) | 2.9 | 0.8 |  |  | 3.7 | 3.2 | 3.7 | 3.5 | 3.6 | 2.6 | 2.6 | guide |  |
| 81 | Ouroboros Ring (260216) | 3.6 |  |  |  | 3.6 | 3.6 | 3.5 | 3.3 | 3.3 | 3.0 | 2.8 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cannonball Runner (13382) | 0.7 | 6.4 |  |  | 7.1 | 9.7 | 7.1 | 6.9 | 7.1 | 6.7 | 6.8 | top |  |
| 2 | Prism of Duality (278304) | 1.8 | 0.9 |  |  | 2.6 | 8.8 | 2.5 | 2.1 | 2.6 | 1.7 | 1.8 | top, current | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 7.5 |  |  | 7.5 | 7.5 | 7.5 | 7.5 | 7.5 | 7.5 | 7.5 | top |  |
| 4 | Left Tusk of Umbrinoth (278990) | 1.6 |  |  |  | 1.6 | 7.3 | 1.5 | 1.2 | 1.6 | 0.8 | 0.8 | top |  |
| 5 | Smolderweb's Eye (13213) | 1.5 |  |  |  | 1.5 | 6.7 | 1.4 | 1.2 | 1.5 | 0.8 | 0.8 | top, guide |  |
| 6 | Blackhand's Breadth (13965) | 2.7 | 3.7 |  |  | 6.5 | 6.7 | 6.3 | 6.4 | 6.4 | 6.1 | 6.1 | top, current | yes |
| 7 | Infernal Lasso (219345) | 1.7 | 4.1 |  |  | 5.9 | 6.1 | 5.8 | 5.9 | 5.9 | 5.7 | 5.7 | top |  |
| 8 | Rune of the Guard Captain (19120) | 1.8 |  |  |  | 1.8 | 5.5 | 1.7 | 1.5 | 1.7 | 1.2 | 1.2 | top |  |
| 9 | Weakness Analyzer (272438) | 3.8 | 0.8 |  |  | 4.6 | 5.1 | 4.6 | 4.7 | 4.7 | 4.3 | 4.3 | top |  |
| 10 | Adaptive Combat Assistant (272437) | 4.0 | 0.8 |  |  | 4.8 | 3.5 | 4.7 | 3.0 | 4.0 | 3.6 | 3.7 | top, guide |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top |  |
| 12 | Arena Grand Master (19024) | 0.9 | 2.4 |  |  | 3.2 | 2.8 | 3.2 | 3.3 | 4.1 | 2.7 | 2.9 | top, guide |  |
| 13 | Right Tusk of Umbrinoth (280573) | 4.0 |  |  |  | 4.0 | 2.8 | 3.9 | 2.2 | 3.2 | 2.8 | 2.9 | top |  |
| 14 | Behemoth Bones (280065) | 1.8 | 1.9 |  |  | 3.7 | 4.0 | 3.7 | 3.7 | 3.7 | 3.6 | 3.6 | top |  |
| 15 | Vigilance Charm (18370) | 1.3 | 2.4 |  |  | 3.7 | 4.0 | 3.7 | 3.7 | 3.8 | 3.7 | 3.7 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.3 | 3.5 |  |  | 3.7 | 3.7 | 3.7 | 3.8 | 3.8 | 3.7 | 3.7 | top |  |
| 17 | Defender's Grip Stabilizer (272440) | 2.5 | 1.0 |  |  | 3.5 | 2.5 | 3.5 | 3.6 | 3.6 | 1.5 | 1.8 | top, guide |  |
| 18 | The Hanging Thread (278939) | 3.4 |  |  |  | 3.4 | 3.6 | 3.4 | 3.1 | 3.5 | 3.1 | 3.0 | top |  |
| 19 | Briarwood Reed (12930) | 3.2 |  |  |  | 3.2 | 3.6 | 3.1 | 3.2 | 3.3 | 2.9 | 2.9 | top, guide |  |
| 20 | Heart of Wyrmthalak (22321) | 0.1 | 3.5 |  |  | 3.6 | 3.5 | 3.6 | 3.5 | 3.5 | 3.5 | 3.5 | top, guide |  |
| 21 | Frostwolf Insignia Rank 6 (17909) | 1.8 |  |  |  | 1.8 | 0.8 | 1.7 | 1.9 | 3.5 | 0.8 | 1.1 | top, unvalued: unmodelled use |  |
| 22 | Jewel of the Guard Captain (270225) | 3.1 |  |  |  | 3.1 | 3.4 | 2.9 | 3.0 | 3.1 | 2.7 | 2.7 | top |  |
| 23 | Seed of Eternity (278208) | 3.4 |  |  |  | 3.4 | 2.5 | 3.4 | 3.2 | 3.4 | 1.5 | 1.7 | top |  |
| 24 | Bolt's Charged Eyeball (280032) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top |  |
| 25 | Darkmoon Card: Heroism (19287) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top |  |
| 26 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top, guide |  |
| 27 | Onyxia Blood Talisman (18406) | 2.7 |  |  |  | 2.7 | 1.6 | 2.7 | 3.1 | 3.0 | 0.8 | 1.3 | top |  |
| 28 | The Lion Horn of Stormwind (14557) | 1.5 | 1.4 |  |  | 2.9 | 2.3 | 3.0 | 3.0 | 3.1 | 1.7 | 2.0 | guide |  |
| 30 | Hand of Justice (11815) | 0.6 | 2.3 |  |  | 2.9 | 3.0 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | top |  |
| 36 | Mark of Tyranny (13966) | 0.9 | 0.7 |  |  | 1.5 | 1.1 | 1.5 | 1.6 | 2.4 | 1.0 | 1.2 | guide |  |
| 44 | Smotts' Compass (4130) | 0.9 |  |  |  | 0.9 | 0.4 | 0.9 | 1.0 | 1.8 | 0.4 | 0.6 | guide |  |
| 45 | Frostwolf Insignia Rank 3 (17906) | 0.9 |  |  |  | 0.9 | 0.4 | 0.9 | 1.0 | 1.8 | 0.4 | 0.6 | unvalued: unmodelled use |  |
| 46 | Frostwolf Insignia Rank 4 (17907) | 0.9 |  |  |  | 0.9 | 0.4 | 0.9 | 1.0 | 1.8 | 0.4 | 0.6 | unvalued: unmodelled use |  |
| 47 | Frostwolf Insignia Rank 5 (17908) | 0.9 |  |  |  | 0.9 | 0.4 | 0.9 | 1.0 | 1.8 | 0.4 | 0.6 | unvalued: unmodelled use |  |
| 50 | Shen'dralar Relic (277559) | 1.7 |  |  |  | 1.7 | 1.5 | 1.7 | 1.4 | 1.6 | 1.3 | 1.3 | guide |  |
| 58 | Guardian Talisman (1490) | 1.3 |  |  |  | 1.3 | 1.2 | 1.3 | 1.1 | 1.2 | 1.0 | 0.9 | guide |  |
| 60 | Smoking Heart of the Mountain (11811) | 0.3 | 0.9 |  |  | 1.2 | 1.2 | 1.2 | 1.1 | 1.3 | 1.2 | 1.2 | guide |  |
| 64 | Force of Will (11810) | 0.8 | 0.1 |  |  | 0.9 | 0.6 | 0.9 | 0.9 | 1.0 | 0.3 | 0.4 | guide |  |
| 68 | Ultra-Flash Shadow Reflector (18639) | 0.6 |  |  |  | 0.6 | 0.6 | 0.5 | 0.5 | 0.8 | 0.7 | 0.7 | unvalued: unmodelled use |  |
| 80 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 82 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 114 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (35 of 671 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Flurry Axe (871) | 0.0 | 14.5 |  |  | 14.5 | 14.5 | 14.5 | 14.5 | 14.5 | 14.5 | 14.5 | top, current | yes |
| 2 | Hand of Edward the Odd (2243) | 19.3 |  | -8.6 |  | 10.7 | 13.2 | 10.3 | 10.9 | 11.2 | 8.9 | 8.9 | top, guide |  |
| 3 | Blade of Necromancy (22332) | 15.4 |  | -4.6 |  | 10.8 | 12.7 | 10.4 | 10.9 | 11.1 | 9.3 | 9.4 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 12.2 |  | -6.8 |  | 5.4 | 6.8 | 5.1 | 5.3 | 5.5 | 4.1 | 4.1 | top, guide |  |
| 5 | Hanzo Sword (8190) | 0.0 | 2.9 | 0.7 |  | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | top |  |
| 6 | Amalgamation Splitter (280207) | 4.4 | 8.8 | -12.1 |  | 1.1 | 1.0 | 1.2 | 1.2 | 1.3 | -0.3 | -0.0 | top |  |
| 7 | The Jaw Breaker (22322) | 3.1 |  | -2.5 |  | 0.6 | 0.8 | 0.4 | 0.5 | 0.5 | 0.1 | 0.2 | top |  |
| 8 | Rune Sword of the Channeler (15216, suffix 990606) | 10.2 |  | -10.5 |  | -0.3 | 0.8 | -0.5 | -0.4 | -0.2 | -1.4 | -1.5 | top |  |
| 9 | Masterwork Stormhammer (12794) | 0.0 | 2.4 | -1.8 |  | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | top |  |
| 10 | Premier High Warlord's Quickblade (272684) | 4.5 |  | -5.6 |  | -1.1 | -0.9 | -1.2 | -1.5 | -1.3 | -1.8 | -2.0 | top |  |
| 11 | Eluvi'tor (284042) | 0.0 |  | -1.4 |  | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | top |  |
| 12 | Soul Breaker (13408) | 0.0 | 3.1 | -4.5 |  | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | top |  |
| 13 | Silent Fang (13953) | 0.0 |  | -2.2 |  | -2.2 | -2.2 | -2.2 | -2.2 | -2.2 | -2.2 | -2.2 | top, unvalued: unmodelled chance on hit |  |
| 14 | Swiftstrike Cudgel (11964) | 2.3 |  | -8.9 |  | -6.6 | -2.5 | -6.7 | -6.8 | -6.5 | -7.7 | -7.5 | top |  |
| 15 | Bone Slicing Hatchet (18737) | 3.6 |  | -6.4 |  | -2.8 | -2.9 | -2.7 | -2.6 | -2.6 | -4.0 | -3.7 | top |  |
| 16 | Eventide Blade (278221) | 23.6 |  | -30.0 |  | -6.3 | -3.5 | -7.0 | -6.2 | -6.0 | -8.7 | -8.6 | top |  |
| 17 | Grave Scepter (15863) | 9.9 |  | -14.6 |  | -4.7 | -3.5 | -5.0 | -4.7 | -4.5 | -5.7 | -5.7 | top, guide |  |
| 18 | Riftbite (278665) | 0.0 |  | -4.3 |  | -4.3 | -4.3 | -4.3 | -4.3 | -4.3 | -4.3 | -4.3 | top |  |
| 19 | Beastbreaker (278222) | 2.0 |  | -9.0 |  | -7.1 | -7.0 | -7.1 | -7.2 | -7.2 | -7.4 | -7.4 | top |  |
| 20 | Quel'Serrar (18348) | 1.9 | 1.9 | -13.0 |  | -9.2 | -9.3 | -9.3 | -9.5 | -9.4 | -9.6 | -9.8 | top |  |
| 21 | Iceblade Hacker (13952) | 0.0 | 30.7 | -40.2 |  | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | -9.5 | top, guide |  |
| 36 | Greenhammer (279261) | 5.0 |  | -25.6 |  | -20.6 | -15.6 | -20.7 | -21.1 | -20.6 | -22.4 | -22.2 | guide |  |
| 37 | Fist of Stone (17733) | 1.6 |  | -17.3 |  | -15.7 | -15.8 | -15.8 | -16.0 | -15.9 | -16.1 | -16.2 | unvalued: unmodelled chance on hit |  |
| 43 | Fist of Stone (17943) | 0.3 |  | -17.2 |  | -16.9 | -16.9 | -16.9 | -16.9 | -17.0 | -17.0 | -17.0 | unvalued: unmodelled chance on hit |  |
| 44 | Ironwood Blade (279259) | 4.2 |  | -27.5 |  | -23.3 | -18.0 | -23.4 | -23.9 | -23.4 | -24.5 | -24.6 | guide |  |
| 53 | Mastersmith's Hammer (18048) | 17.4 |  | -45.0 |  | -27.6 | -20.6 | -28.0 | -28.0 | -27.4 | -30.0 | -30.0 | guide |  |
| 55 | Hammer of the Fallen Thane (227935) | 15.3 |  | -38.4 |  | -23.1 | -21.3 | -23.4 | -23.1 | -22.8 | -24.6 | -24.6 | guide: unmodelled chance on hit |  |
| 56 | Fist of the Damned (10804) | 0.4 |  | -22.0 |  | -21.6 | -21.7 | -21.6 | -21.6 | -21.6 | -21.9 | -21.8 | unvalued: unmodelled chance on hit |  |
| 64 | Jang'thraze the Protector (9380) | 0.0 |  | -24.0 |  | -24.0 | -24.0 | -24.0 | -24.0 | -24.0 | -24.0 | -24.0 | unvalued: unmodelled use, chance on hit |  |
| 65 | Jang'thraze the Protector (11086) | 0.0 |  | -24.0 |  | -24.0 | -24.0 | -24.0 | -24.0 | -24.0 | -24.0 | -24.0 | unvalued: unmodelled use, chance on hit |  |
| 85 | Elderwild Construction Hammer (281586) | 15.7 |  | -45.3 |  | -29.6 | -27.8 | -30.0 | -29.7 | -29.3 | -31.3 | -31.3 | guide |  |
| 87 | Arbiter's Blade (11784) | 15.0 |  | -48.4 |  | -33.4 | -28.2 | -33.8 | -33.8 | -33.2 | -35.4 | -35.5 | guide |  |
| 137 | Serenity (12781) | 0.0 |  | -40.4 |  | -40.4 | -40.4 | -40.4 | -40.4 | -40.4 | -40.4 | -40.4 | unvalued: unmodelled chance on hit |  |
| 140 | Mass of McGowan (13006) | 2.7 |  | -44.7 |  | -42.0 | -41.9 | -42.0 | -42.2 | -42.1 | -42.4 | -42.5 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -47.7 |  | -47.7 | -47.7 | -47.7 | -47.7 | -47.7 | -47.7 | -47.7 | unvalued: unmodelled chance on hit |  |

## offhand (61 of 2055 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 35.8 |  |  |  | 35.8 | 38.0 | 35.0 | 32.0 | 30.3 | 33.2 | 30.7 | top, top shield, current | yes |
| 2 | Evergreen Shield (279262) | 33.4 |  |  |  | 33.4 | 30.5 | 32.6 | 30.0 | 28.0 | 31.3 | 28.9 | top, top shield, guide |  |
| 3 | Premier High Warlord's Shield Wall (272591) | 32.1 |  |  |  | 32.1 | 28.8 | 31.4 | 28.5 | 26.5 | 30.3 | 27.8 | top, top shield |  |
| 4 | Bulwark of Lost Seasons (278216) | 32.0 |  |  |  | 32.0 | 27.9 | 31.5 | 28.6 | 26.5 | 29.3 | 27.0 | top, top shield |  |
| 5 | Premier High Warlord's Barricade (278469) | 32.0 |  |  |  | 32.0 | 28.7 | 31.3 | 28.4 | 26.5 | 30.2 | 27.6 | top, top shield |  |
| 6 | Barrow Bastion (278992) | 31.0 |  |  |  | 31.0 | 26.7 | 30.4 | 27.8 | 26.6 | 28.0 | 26.0 | top, top shield |  |
| 7 | The Immovable Object (19321) | 29.0 |  |  |  | 29.0 | 25.7 | 28.3 | 26.1 | 23.8 | 28.5 | 26.1 | top, top shield, guide |  |
| 8 | Draconian Aegis of the Legion (22336) | 28.2 |  |  |  | 28.2 | 25.9 | 27.6 | 25.5 | 23.7 | 26.8 | 24.8 | top, top shield, guide |  |
| 9 | Observer's Shield (18485) | 25.2 |  |  |  | 25.2 | 27.6 | 24.6 | 22.1 | 20.8 | 23.3 | 21.4 | top, top shield, guide |  |
| 10 | Intricately Runed Shield (18696) | 27.5 |  |  |  | 27.5 | 24.7 | 26.9 | 24.9 | 22.8 | 27.1 | 25.0 | top, top shield, guide |  |
| 11 | Skullflame Shield (1168) | 24.7 | 2.3 |  |  | 27.0 | 24.1 | 26.5 | 24.2 | 22.4 | 26.1 | 24.1 | top, top shield, guide |  |
| 12 | Bloodfur Bulwark (280063) | 26.4 |  |  |  | 26.4 | 23.4 | 25.9 | 24.5 | 23.0 | 24.4 | 22.5 | top, guide |  |
| 13 | Plague Defiled Buckler (276456) | 26.4 |  |  |  | 26.4 | 24.0 | 25.8 | 23.8 | 22.1 | 25.0 | 23.1 | top |  |
| 14 | Barrier Shield (18499) | 26.4 |  |  |  | 26.4 | 23.3 | 25.8 | 24.6 | 22.8 | 25.0 | 23.1 | top, guide |  |
| 15 | Draconian Deflector (12602) | 26.4 |  |  |  | 26.4 | 22.7 | 25.9 | 23.6 | 21.9 | 23.8 | 22.0 | top, guide |  |
| 16 | Dreadguard's Protector (18756) | 26.1 |  |  |  | 26.1 | 23.7 | 25.5 | 23.4 | 21.6 | 24.9 | 22.9 | top |  |
| 17 | Masterwork Shield of Blocking (10271, suffix 1678) | 25.8 |  |  |  | 25.8 | 23.1 | 25.4 | 24.7 | 23.9 | 22.2 | 20.7 | top, top shield |  |
| 17 | Masterwork Shield of Magic (10271, suffix 990400) | 25.6 |  |  |  | 25.6 | 23.6 | 25.1 | 23.3 | 21.6 | 24.5 | 22.7 | top |  |
| 18 | Hyperion Shield of Blocking (10367, suffix 1677) | 25.8 |  |  |  | 25.8 | 23.1 | 25.4 | 24.7 | 23.9 | 22.2 | 20.7 | top, top shield |  |
| 18 | Hyperion Shield of Magic (10367, suffix 990400) | 25.6 |  |  |  | 25.6 | 23.6 | 25.1 | 23.3 | 21.6 | 24.5 | 22.7 | top |  |
| 19 | Exalted Shield of Blocking (14982, suffix 1677) | 25.8 |  |  |  | 25.8 | 23.1 | 25.4 | 24.7 | 23.9 | 22.2 | 20.7 | top, top shield |  |
| 19 | Exalted Shield of Magic (14982, suffix 990400) | 25.6 |  |  |  | 25.6 | 23.6 | 25.1 | 23.3 | 21.6 | 24.5 | 22.7 | top |  |
| 20 | Raptorscale Bulwark (280014) | 25.7 |  |  |  | 25.7 | 22.9 | 25.2 | 23.4 | 21.5 | 24.4 | 22.6 | top |  |
| 21 | Avalanchion's Stony Hide (18673) | 25.7 |  |  |  | 25.7 | 22.8 | 25.1 | 22.9 | 21.1 | 24.8 | 22.7 | top |  |
| 22 | Darrowshire Strongguard (14002) | 25.7 |  |  |  | 25.7 | 22.4 | 25.2 | 22.9 | 21.1 | 23.7 | 21.8 | top, guide |  |
| 23 | Triumphant Shield of Magic (15687, suffix 990400) | 25.6 |  |  |  | 25.6 | 23.6 | 25.1 | 23.3 | 21.6 | 24.5 | 22.7 | top |  |
| 23 | Triumphant Shield of the Monkey (15687, suffix 614) | 25.6 |  |  |  | 25.6 | 22.9 | 25.2 | 23.3 | 21.6 | 23.6 | 22.0 | top |  |
| 24 | Mercurial Guard of Blocking (10158, suffix 1677) | 25.5 |  |  |  | 25.5 | 22.8 | 25.0 | 24.4 | 23.6 | 21.8 | 20.4 | top |  |
| 24 | Mercurial Guard of Magic (10158, suffix 990400) | 25.3 |  |  |  | 25.3 | 23.3 | 24.7 | 23.0 | 21.3 | 24.1 | 22.4 | top |  |
| 27 | Sacred Protector (16998) | 25.2 |  |  |  | 25.2 | 22.3 | 24.7 | 22.3 | 20.7 | 23.9 | 21.8 | guide |  |
| 32 | Petrified Bark Shield (18352) | 24.9 |  |  |  | 24.9 | 22.0 | 24.3 | 22.5 | 20.3 | 24.8 | 22.9 | top |  |
| 34 | Demon Guard of Blocking (10366, suffix 1675) | 24.4 |  |  |  | 24.4 | 21.9 | 24.0 | 23.1 | 22.1 | 21.5 | 20.0 | top |  |
| 36 | Argent Defender (13243) | 24.6 |  |  |  | 24.6 | 21.8 | 24.1 | 21.8 | 20.0 | 23.4 | 21.3 | guide |  |
| 38 | Heroic Guard of Blocking (15887, suffix 1675) | 24.2 |  |  |  | 24.2 | 21.7 | 23.8 | 22.9 | 21.9 | 21.3 | 19.8 | top |  |
| 41 | Blackskull Shield (1169) | 24.4 |  |  |  | 24.4 | 20.8 | 23.9 | 20.4 | 19.7 | 22.2 | 20.6 | guide |  |
| 43 | Garrett Family Crest (13083) | 24.2 |  |  |  | 24.2 | 21.4 | 23.7 | 21.7 | 19.9 | 22.9 | 21.1 | guide |  |
| 94 | Ancient Cornerstone Grimoire (17067) | 5.7 | 2.7 |  |  | 8.4 | 8.9 | 8.3 | 8.2 | 8.5 | 7.7 | 7.6 | top held |  |
| 95 | Therazane's Touch (19315) | 6.2 |  |  |  | 6.2 | 7.0 | 6.0 | 6.2 | 6.3 | 5.6 | 5.6 | top held |  |
| 96 | Skull of Burning Shadows (13524) | 1.8 |  |  |  | 1.8 | 6.9 | 1.7 | 1.3 | 1.8 | 1.0 | 1.1 | top held |  |
| 97 | Scepter of Interminable Focus (22329) | 3.5 |  |  |  | 3.5 | 6.3 | 3.3 | 3.2 | 3.5 | 2.7 | 2.8 | top held |  |
| 98 | Premier High Warlord's Tome of Destruction (272685) | 6.0 |  |  |  | 6.0 | 6.2 | 5.9 | 5.6 | 5.9 | 5.1 | 4.9 | top held |  |
| 99 | Tome of the Lost (22253) | 5.0 |  |  |  | 5.0 | 5.5 | 4.9 | 4.9 | 5.1 | 4.4 | 4.3 | top held |  |
| 100 | Cloud Stone (17737) | 1.3 |  |  |  | 1.3 | 5.4 | 1.3 | 1.0 | 1.3 | 0.6 | 0.6 | top held |  |
| 101 | Obsidian Bauble (18316) | 4.6 |  |  |  | 4.6 | 5.1 | 4.5 | 4.6 | 4.7 | 4.1 | 4.1 | top held |  |
| 102 | Spirit of Aquementas (11904) | 4.5 |  |  |  | 4.5 | 5.0 | 4.4 | 4.5 | 4.6 | 4.1 | 4.1 | top held |  |
| 103 | Despair's End (278405) | 4.6 |  |  |  | 4.6 | 4.7 | 4.5 | 4.2 | 4.6 | 3.9 | 3.7 | top held |  |
| 104 | High Councillor's Scepter of Magic (15941, suffix 990400) | 4.1 |  |  |  | 4.1 | 4.6 | 4.0 | 4.1 | 4.1 | 3.7 | 3.7 | top held |  |
| 104 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 3.9 |  |  |  | 3.9 | 4.1 | 4.0 | 4.1 | 4.1 | 2.9 | 3.2 | top held |  |
| 105 | Master's Rod of Magic (15942, suffix 990400) | 4.1 |  |  |  | 4.1 | 4.6 | 4.0 | 4.1 | 4.1 | 3.7 | 3.7 | top held |  |
| 105 | Master's Rod of the Tiger (15942, suffix 699) | 3.9 |  |  |  | 3.9 | 4.1 | 4.0 | 4.1 | 4.1 | 2.9 | 3.2 | top held |  |
| 106 | Eternal Rod of Magic (15989, suffix 990400) | 4.1 |  |  |  | 4.1 | 4.6 | 4.0 | 4.1 | 4.1 | 3.7 | 3.7 | top held |  |
| 106 | Eternal Rod of the Monkey (15989, suffix 614) | 4.1 |  |  |  | 4.1 | 3.9 | 4.1 | 4.0 | 4.1 | 2.8 | 3.0 | top held |  |
| 106 | Eternal Rod of the Tiger (15989, suffix 699) | 3.9 |  |  |  | 3.9 | 4.1 | 4.0 | 4.1 | 4.1 | 2.9 | 3.2 | top held |  |
| 107 | Faintly Glowing Orb (279912) | 4.2 |  |  |  | 4.2 | 4.4 | 4.1 | 3.9 | 4.1 | 3.6 | 3.4 | top held |  |
| 113 | Brightly Glowing Stone (18523) | 4.1 |  |  |  | 4.1 | 4.3 | 4.1 | 3.9 | 4.0 | 3.5 | 3.3 | top held |  |
| 114 | Tome of the Darkspear Prophecy (272087) | 4.2 |  |  |  | 4.2 | 4.3 | 4.1 | 3.8 | 4.1 | 3.5 | 3.3 | top held |  |
| 115 | Tome of Knowledge (13385) | 4.0 |  |  |  | 4.0 | 4.1 | 4.1 | 4.0 | 4.2 | 3.0 | 3.2 | top held |  |
| 116 | Book of the Dead (13353) | 1.2 | 2.8 |  |  | 4.0 | 3.9 | 4.0 | 3.8 | 4.0 | 3.7 | 3.6 | top held |  |
| 142 | Testament of Hope (13315) | 1.3 |  |  |  | 1.3 | 1.4 | 1.3 | 1.3 | 1.3 | 1.2 | 1.2 | unvalued: unmodelled use |  |
| 143 | Furbolg Medicine Pouch (16768) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 1.2 | 1.3 | 1.1 | 1.0 | unvalued: unmodelled use |  |
| 164 | Lapidis Tankard of Tidesippe (4696) | -3.3 |  |  |  | -3.3 | -3.2 | -3.4 | -3.7 | -3.6 | -2.1 | -2.5 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 2.6 |  |  |  | 2.6 | 2.5 | 2.6 | 2.8 | 2.4 | 3.7 | 3.6 | top, current | yes |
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

