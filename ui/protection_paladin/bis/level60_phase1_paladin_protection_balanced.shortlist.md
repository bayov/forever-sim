# Shortlist: paladin_protection_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `884d94e9f880e7740841`, in 13m6s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.6% (below 8% hit), Defense 407.0 (below 440 Defense), miss+dodge+parry+block 60.2% (below uncrushable).

Final set: hit 7.6% (below 8% hit), Defense 407.0 (below 440 Defense), miss+dodge+parry+block 60.2% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 3.7024, Hit 3.3849, Crit 2.6957, MeleeHaste 2.3150, Parry 2.1222, Expertise 1.8133
- below 8% hit: Hit 7.6722, Dodge 3.3746, Crit 3.1726, Parry 2.9644, Expertise 2.8038, MeleeHaste 2.5855
- above 8% hit: Crit 2.9536, Hit 1.8225, Dodge 1.4975, SpellHaste -1.0333, Parry 0.9968, Expertise 0.8361
- below 440 Defense: Parry 5.7659, Dodge 5.6395, Hit 3.1942, Block 2.7803, Expertise 2.6960, Crit 2.0684
- above 440 Defense: Parry 3.7951, Dodge 3.4551, Hit 2.8009, Crit 2.3544, Expertise 1.8051, SpellHaste -1.7718
- below uncrushable: Crit 2.5628, Expertise 2.3250, Hit 1.9380, Parry 1.1865, Dodge 0.8289, SpellHaste -0.7036
- above uncrushable: Expertise 2.6412, Crit 2.4900, Hit 1.8785, Parry 1.3429, SpellHaste -0.9748, Dodge 0.9134

## head (48 of 2530 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 33.4 |  |  | 2.2 | 35.6 | 36.5 | 29.8 | 46.6 | 33.7 | 29.4 | 28.8 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Vanguard Greathelm (279490) | 33.4 |  |  |  | 33.4 | 33.3 | 29.4 | 41.3 | 32.5 | 29.7 | 29.0 | top |  |
| 3 | Stalwart Helm (250599) | 28.5 |  |  |  | 28.5 | 38.2 | 25.0 | 31.3 | 27.9 | 25.4 | 25.1 | top, guide |  |
| 4 | Judgement Crown (16955) | 30.6 |  |  |  | 30.6 | 32.3 | 27.2 | 38.0 | 30.3 | 30.4 | 29.6 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Helm of the Unbreakable (278315) | 30.6 |  |  |  | 30.6 | 30.5 | 24.8 | 37.8 | 28.7 | 25.9 | 25.7 | top |  |
| 6 | Crown of the Crescent Hunt (278302) | 23.5 |  |  |  | 23.5 | 32.5 | 18.4 | 36.0 | 27.3 | 22.6 | 21.6 | top |  |
| 7 | Lionheart Helm (12640) | 26.3 |  |  |  | 26.3 | 35.3 | 22.3 | 26.6 | 23.8 | 21.8 | 21.1 | top, guide |  |
| 8 | Soulforge Faceguard (226989) | 26.3 |  |  | 1.5 | 27.8 | 27.8 | 23.6 | 35.2 | 26.7 | 25.7 | 24.8 | top, guide |  |
| 9 | Helm of the Empty Vessel (278432) | 27.4 |  |  |  | 27.4 | 29.6 | 23.1 | 34.9 | 26.7 | 27.8 | 27.3 | top |  |
| 10 | Justice Crown (280930) | 26.7 |  |  | 0.1 | 26.8 | 28.2 | 23.9 | 33.3 | 26.2 | 26.6 | 25.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Enriched Thorium Helm (250597) | 26.7 |  |  |  | 26.7 | 25.9 | 23.6 | 31.9 | 25.8 | 22.1 | 21.6 | top, guide |  |
| 12 | Crown of Vigilance (278451) | 25.7 |  |  |  | 25.7 | 27.0 | 22.3 | 31.8 | 24.4 | 25.6 | 24.4 | top |  |
| 13 | Greathelm of the Colossus (278258) | 26.4 |  |  |  | 26.4 | 30.5 | 22.1 | 31.4 | 25.1 | 23.8 | 23.2 | top |  |
| 14 | Starsong Circlet (278457) | 21.9 |  |  |  | 21.9 | 31.3 | 17.9 | 27.0 | 21.7 | 21.0 | 20.4 | top |  |
| 15 | Hood of Fractured Halls (278972) | 21.1 |  |  |  | 21.1 | 31.2 | 16.2 | 29.4 | 22.9 | 19.3 | 18.6 | top |  |
| 16 | Soulforge Greathelm (226976) | 24.8 |  |  | 1.5 | 26.3 | 28.0 | 24.0 | 31.1 | 25.2 | 26.1 | 25.2 | top |  |
| 17 | Justice Headpiece (280936) | 23.5 |  |  | 0.6 | 24.0 | 24.9 | 21.0 | 31.1 | 23.2 | 23.7 | 22.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 18 | Mask of the Dreadmother (278936) | 22.3 |  |  |  | 22.3 | 22.7 | 18.5 | 30.1 | 23.0 | 17.2 | 16.7 | top |  |
| 19 | Helm of Valor (16731) | 21.3 |  |  | 1.0 | 22.3 | 22.8 | 19.6 | 30.0 | 23.3 | 21.9 | 21.3 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Howling Peak Helm (279515) | 18.3 |  |  |  | 18.3 | 21.5 | 15.0 | 29.9 | 21.8 | 19.3 | 18.2 | top |  |
| 21 | Helm of the Executioner (22411) | 23.8 |  |  |  | 23.8 | 29.8 | 19.0 | 28.4 | 22.4 | 20.8 | 20.2 | top, guide |  |
| 22 | Enchanted Thorium Helm (12620) | 24.7 |  |  |  | 24.7 | 23.0 | 20.6 | 29.7 | 22.8 | 18.9 | 18.3 | top, guide |  |
| 23 | Helm of Awareness (18313) | 21.8 |  |  |  | 21.8 | 20.4 | 15.4 | 29.6 | 20.9 | 15.3 | 15.0 | top |  |
| 24 | Helm of the Murkwatch (278417) | 22.9 |  |  |  | 22.9 | 29.5 | 19.0 | 28.6 | 22.1 | 21.8 | 21.1 | top |  |
| 25 | Roostkeeper's Visage (278273) | 23.5 |  |  |  | 23.5 | 23.4 | 18.8 | 29.3 | 21.8 | 17.9 | 17.9 | top |  |
| 27 | Thaloruun, Crown of the Wild King (278488) | 20.9 |  |  |  | 20.9 | 25.1 | 18.7 | 28.7 | 23.4 | 21.6 | 21.4 | top |  |
| 28 | Lightforge Helm (16727) | 20.1 |  |  | 1.7 | 21.7 | 23.2 | 19.1 | 28.6 | 21.8 | 21.9 | 20.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | The Black Helm (276071) | 23.6 |  |  |  | 23.6 | 22.1 | 19.8 | 28.6 | 21.9 | 18.4 | 17.9 | top, guide |  |
| 31 | Mask of Festering Madness (278237) | 18.4 |  |  |  | 18.4 | 26.3 | 14.5 | 28.1 | 22.0 | 17.3 | 16.8 | top |  |
| 32 | Crown of the Blackmaw (278960) | 23.5 |  |  |  | 23.5 | 23.6 | 21.2 | 28.0 | 22.6 | 22.4 | 21.8 | top |  |
| 33 | Soulforge Crown (226981) | 21.7 |  |  | 1.5 | 23.2 | 24.4 | 21.0 | 28.0 | 22.1 | 22.7 | 21.9 | top |  |
| 35 | Mask of the Unforgiven (13404) | 19.4 |  |  |  | 19.4 | 27.5 | 14.6 | 20.5 | 16.9 | 13.0 | 12.6 | top |  |
| 36 | Hyperion Helm of the Defender (10388, suffix 990598) | 22.6 |  |  |  | 22.6 | 21.2 | 19.3 | 27.1 | 21.2 | 17.7 | 17.2 | guide |  |
| 37 | Grand Crusader's Helm (18718) | 21.8 |  |  |  | 21.8 | 22.2 | 19.8 | 26.9 | 21.8 | 21.1 | 20.7 | top, guide |  |
| 38 | Beaststalker's Cap (16677) | 15.8 |  |  | 1.2 | 17.0 | 19.3 | 14.4 | 26.5 | 19.6 | 17.6 | 16.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 21.9 |  |  |  | 21.9 | 19.7 | 18.0 | 26.3 | 19.6 | 16.1 | 15.5 | guide |  |
| 53 | Blessed Plate Helm (250593) | 17.9 |  |  | 2.6 | 20.5 | 21.1 | 19.7 | 23.8 | 20.8 | 20.2 | 20.0 | top |  |
| 66 | Shadowcraft Cap (16707) | 12.6 |  |  | 0.9 | 13.5 | 15.8 | 11.9 | 22.0 | 16.5 | 14.1 | 13.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Imperial Plate Helm (12427) | 16.0 |  |  | 1.6 | 17.6 | 17.3 | 15.6 | 21.4 | 17.1 | 16.8 | 16.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 76 | Coif of Elements (16667) | 14.4 |  |  | 1.8 | 16.2 | 17.7 | 14.1 | 20.6 | 15.5 | 16.5 | 15.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Dreadmist Mask (16698) | 9.7 |  |  | 1.7 | 11.4 | 13.2 | 9.9 | 15.4 | 11.1 | 12.3 | 11.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Defias Enforcer's Mask (287019) | 10.8 |  |  |  | 10.8 | 11.9 | 8.5 | 14.7 | 10.7 | 11.3 | 11.4 | unvalued: set not in the sim |  |
| 142 | Wildheart Cowl (16720) | 8.6 |  |  | 2.2 | 10.8 | 12.2 | 9.3 | 14.1 | 10.1 | 11.0 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | The Postmaster's Band (13390) | 8.8 |  |  | 1.7 | 10.5 | 12.3 | 9.1 | 13.9 | 10.2 | 11.4 | 10.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 154 | Magister's Crown (16686) | 8.2 |  |  | 1.7 | 9.9 | 11.6 | 8.0 | 13.3 | 9.4 | 10.9 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Crown (16693) | 7.8 |  |  | 1.7 | 9.5 | 11.0 | 7.8 | 13.0 | 8.8 | 10.1 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Cowl (20408) | 1.3 |  |  |  | 1.3 | 1.2 | 1.2 | 1.5 | 1.2 | 1.2 | 1.1 | unvalued: set not in the sim |  |
| 230 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (39 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 10.5 |  |  |  | 10.5 | 18.6 | 7.2 | 14.7 | 11.5 | 8.7 | 8.5 | top |  |
| 2 | Oath of Elune (278538) | 12.5 |  |  |  | 12.5 | 11.8 | 8.6 | 16.8 | 11.6 | 7.1 | 7.1 | top |  |
| 3 | King's Covenant (278495) | 10.1 |  |  |  | 10.1 | 16.3 | 8.8 | 11.0 | 10.2 | 9.4 | 9.3 | top |  |
| 4 | Horn of Ve'han (275736) | 10.2 |  |  |  | 10.2 | 15.1 | 6.8 | 11.2 | 8.7 | 5.7 | 5.5 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 9.4 |  |  |  | 9.4 | 14.9 | 7.6 | 11.5 | 9.7 | 8.2 | 8.0 | top |  |
| 6 | Skywarden Pendant (278298) | 8.8 |  |  |  | 8.8 | 14.7 | 6.8 | 12.4 | 10.2 | 7.8 | 7.5 | top |  |
| 7 | Locket of Forbidden Love (279498) | 10.3 |  |  |  | 10.3 | 13.0 | 9.0 | 14.1 | 11.4 | 11.1 | 11.1 | top, current | yes |
| 8 | Amulet of the Darkmoon (19491) | 7.5 |  |  |  | 7.5 | 9.8 | 6.6 | 13.8 | 10.6 | 8.2 | 8.0 | top |  |
| 9 | Great Bear's Mark (278323) | 10.7 |  |  |  | 10.7 | 11.3 | 8.0 | 13.6 | 9.9 | 8.6 | 8.8 | top |  |
| 10 | Talisman of Evasion (13177) | 9.3 |  |  |  | 9.3 | 9.0 | 5.9 | 13.3 | 9.4 | 3.3 | 3.3 | top, guide |  |
| 11 | Gorget of Remorse (278475) | 9.3 |  |  |  | 9.3 | 12.9 | 6.7 | 12.0 | 9.1 | 9.4 | 9.6 | top |  |
| 12 | Nacreous Shell Necklace (22403) | 7.6 |  |  |  | 7.6 | 12.6 | 5.5 | 9.0 | 7.1 | 6.7 | 6.5 | top, guide |  |
| 13 | Star of Mystaria (12103) | 6.6 |  |  |  | 6.6 | 12.6 | 3.9 | 7.7 | 5.6 | 4.9 | 4.7 | top |  |
| 14 | Evil Eye Pendant (18381) | 7.7 |  |  |  | 7.7 | 8.3 | 6.1 | 11.5 | 9.0 | 4.2 | 4.0 | top |  |
| 15 | Verek's Collar (11755) | 8.2 |  |  |  | 8.2 | 7.7 | 5.1 | 11.1 | 7.5 | 3.7 | 3.8 | top, guide |  |
| 16 | Everstaring Abomination Eye (284097) | 6.6 |  |  |  | 6.6 | 11.0 | 4.5 | 8.2 | 6.0 | 5.3 | 5.2 | top |  |
| 17 | Shockseed Amulet (278546) | 9.1 |  |  |  | 9.1 | 10.4 | 9.2 | 11.0 | 9.5 | 10.0 | 9.8 | top |  |
| 18 | Beads of Ogre Might (22150) | 6.3 |  |  |  | 6.3 | 10.8 | 4.4 | 7.0 | 5.7 | 4.9 | 4.8 | top |  |
| 19 | Pendant of Celerity (22340) | 5.4 |  |  |  | 5.4 | 10.7 | 3.6 | 7.7 | 6.4 | 4.2 | 4.1 | top |  |
| 20 | Scout's Medallion (19534) | 5.4 |  |  |  | 5.4 | 7.0 | 4.6 | 10.6 | 7.9 | 6.1 | 5.9 | top |  |
| 21 | Whisperchain Amulet (278453) | 8.5 |  |  |  | 8.5 | 9.3 | 7.9 | 10.3 | 8.6 | 8.7 | 8.6 | top |  |
| 22 | Artifact Seeker's Pendant (277202) | 6.2 |  |  |  | 6.2 | 7.3 | 5.3 | 10.1 | 7.5 | 6.6 | 6.5 | top |  |
| 23 | Orb of the Darkmoon (19426) | 7.6 |  |  |  | 7.6 | 8.8 | 7.8 | 9.9 | 8.3 | 8.3 | 8.4 | top, guide |  |
| 24 | Prismatic Pendant of Eluding (12048, suffix 1773) | 5.5 |  |  |  | 5.5 | 6.1 | 3.1 | 9.7 | 6.7 | 2.9 | 2.9 | top |  |
| 24 | Prismatic Pendant of the Defender (12048, suffix 990423) | 6.9 |  |  |  | 6.9 | 6.7 | 5.8 | 8.7 | 6.6 | 5.1 | 5.0 | top |  |
| 25 | Sentimental Locket (276740) | 5.1 |  |  |  | 5.1 | 9.5 | 3.1 | 5.3 | 4.6 | 3.4 | 3.4 | top |  |
| 26 | Jungle Necklace of Eluding (12046, suffix 1769) | 5.3 |  |  |  | 5.3 | 5.8 | 2.9 | 9.3 | 6.3 | 2.7 | 2.7 | top |  |
| 27 | Medallion of Grand Marshal Morris (13091) | 8.4 |  |  |  | 8.4 | 7.1 | 6.4 | 9.3 | 6.9 | 2.9 | 2.9 | top, guide |  |
| 28 | Umbrinoth's Heart (278913) | 6.5 |  |  |  | 6.5 | 7.7 | 5.9 | 9.1 | 6.6 | 7.2 | 7.0 | top |  |
| 31 | Lady Maye's Pendant (14558) | 6.1 |  |  |  | 6.1 | 7.4 | 4.9 | 8.7 | 6.0 | 7.0 | 6.6 | top |  |
| 35 | Riptide Pendant (278933) | 7.4 |  |  |  | 7.4 | 8.3 | 7.1 | 8.1 | 7.0 | 7.3 | 7.2 | top |  |
| 43 | Eskhandar's Collar (18205) | 6.7 |  |  |  | 6.7 | 7.4 | 6.4 | 7.7 | 6.4 | 6.7 | 6.6 | top |  |
| 44 | Museum Keeper's Chain (281636) | 5.5 |  |  |  | 5.5 | 6.5 | 4.8 | 7.7 | 5.6 | 6.2 | 6.0 | top |  |
| 48 | Beads of Ogre Mojo (22149) | 5.3 |  |  |  | 5.3 | 6.5 | 4.7 | 7.3 | 5.5 | 6.1 | 5.9 | guide |  |
| 49 | Archlight Talisman (15856) | 5.2 |  |  |  | 5.2 | 6.2 | 4.7 | 7.2 | 5.4 | 5.9 | 5.8 | guide |  |
| 51 | Emberfury Talisman (12929) | 6.0 |  |  |  | 6.0 | 6.7 | 6.0 | 6.6 | 5.9 | 6.2 | 6.1 | top |  |
| 80 | Lei of Lilies (1315) | 2.5 |  |  |  | 2.5 | 2.8 | 2.2 | 4.1 | 2.4 | 2.6 | 2.5 | unvalued: unmodelled use |  |
| 82 | Drakefire Amulet (16309) | 2.4 |  |  |  | 2.4 | 2.5 | 2.0 | 3.8 | 2.6 | 2.6 | 2.6 | guide |  |
| 89 | Lady Alizabeth's Pendant (13002) | 2.0 |  |  |  | 2.0 | 2.3 | 1.8 | 3.3 | 1.9 | 2.0 | 2.0 | guide |  |

## shoulder (46 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 29.4 |  |  |  | 29.4 | 30.2 | 24.3 | 37.4 | 29.3 | 24.7 | 24.3 | top, current | yes |
| 2 | Justice Pauldrons (280942) | 28.3 |  |  | 2.2 | 30.5 | 29.5 | 26.1 | 36.6 | 28.8 | 26.9 | 26.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Pit Lord Pauldrons (278613) | 27.8 |  |  |  | 27.8 | 27.9 | 22.5 | 33.4 | 25.9 | 23.0 | 22.9 | top |  |
| 4 | Justice Pauldrons (273918) | 24.6 |  |  | 2.2 | 26.8 | 26.0 | 23.0 | 32.1 | 25.3 | 23.8 | 23.2 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Defiler's Plate Spaulders (20212) | 22.1 |  |  | 0.5 | 22.6 | 24.0 | 20.0 | 31.6 | 24.8 | 22.3 | 21.6 | top |  |
| 6 | Justice Spaulders (280929) | 25.2 |  |  | 0.1 | 25.3 | 30.6 | 21.2 | 30.1 | 24.1 | 23.2 | 22.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Drake Root Pauldrons (278394) | 22.3 |  |  |  | 22.3 | 23.4 | 19.7 | 30.6 | 24.2 | 21.7 | 20.9 | top |  |
| 8 | Defiler's Lamellar Spaulders (20184) | 21.5 |  |  |  | 21.5 | 23.3 | 18.6 | 30.3 | 23.4 | 21.3 | 20.4 | top |  |
| 9 | Soulforge Pauldrons (226987) | 22.2 |  |  | 1.5 | 23.7 | 23.6 | 19.7 | 30.2 | 22.1 | 19.4 | 18.8 | top, guide |  |
| 10 | Pauldrons of Zin-Azshari (278526) | 24.1 |  |  |  | 24.1 | 25.9 | 20.8 | 29.9 | 23.7 | 24.2 | 23.9 | top |  |
| 11 | Stockade Pauldrons (14552) | 24.1 |  |  |  | 24.1 | 22.6 | 20.6 | 28.6 | 22.5 | 18.1 | 17.7 | top, guide |  |
| 12 | Pauldrons of Shattered Summits (278915) | 23.5 |  |  |  | 23.5 | 28.5 | 20.6 | 24.5 | 21.6 | 20.3 | 19.6 | top |  |
| 13 | Justice Epaulets (280935) | 22.4 |  |  | 0.6 | 23.0 | 23.8 | 20.8 | 27.9 | 22.0 | 22.3 | 21.6 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 14 | Spaulders of the King's Hunt (278410) | 19.0 |  |  |  | 19.0 | 25.9 | 14.7 | 27.6 | 20.8 | 17.9 | 17.1 | top |  |
| 15 | Darkspear Mantle (272107) | 22.7 |  |  |  | 22.7 | 22.9 | 20.8 | 27.5 | 22.3 | 22.2 | 21.6 | top |  |
| 16 | Pauldrons of the Hollow God (278431) | 19.7 |  |  |  | 19.7 | 27.3 | 15.4 | 23.4 | 18.5 | 17.9 | 17.2 | top |  |
| 17 | Darkspear Spaulders (272108) | 22.4 |  |  |  | 22.4 | 22.3 | 20.0 | 27.2 | 21.5 | 21.5 | 20.8 | top |  |
| 18 | Spaulders of Valor (16733) | 19.8 |  |  | 1.0 | 20.9 | 20.8 | 18.0 | 27.0 | 21.3 | 18.2 | 17.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Auroral Epaulets (278607) | 16.6 |  |  |  | 16.6 | 26.9 | 13.1 | 18.0 | 15.8 | 14.1 | 13.9 | top |  |
| 20 | Darkspear Epaulets (272106) | 17.4 |  |  |  | 17.4 | 20.2 | 15.8 | 26.4 | 21.2 | 17.7 | 17.1 | top |  |
| 21 | Patient Terror Pauldrons (278425) | 21.6 |  |  |  | 21.6 | 22.3 | 19.0 | 26.4 | 20.6 | 21.2 | 20.3 | top |  |
| 22 | Mantle of the Greatstag (278212) | 20.0 |  |  |  | 20.0 | 19.7 | 16.3 | 26.4 | 20.0 | 14.2 | 13.8 | top |  |
| 23 | Lightforge Spaulders (16729) | 19.3 |  |  | 1.7 | 21.0 | 25.3 | 17.1 | 26.2 | 20.5 | 19.3 | 18.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Justice Spaulders (273910) | 21.5 |  |  | 0.1 | 21.6 | 26.0 | 18.1 | 25.7 | 20.6 | 19.8 | 19.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 25 | Deepburn Mantle (278946) | 17.9 |  |  |  | 17.9 | 25.9 | 15.8 | 19.6 | 17.6 | 16.4 | 16.3 | top |  |
| 27 | Soulforge Spaulders (226969) | 18.8 |  |  | 1.5 | 20.3 | 21.6 | 17.2 | 25.2 | 19.7 | 20.3 | 20.0 | top, guide |  |
| 30 | Mantle of Desire (278968) | 21.4 |  |  |  | 21.4 | 21.9 | 18.0 | 24.4 | 17.7 | 18.8 | 18.0 | top |  |
| 31 | Ebonsteel Spaulders (12557) | 18.1 |  |  |  | 18.1 | 18.4 | 15.8 | 24.4 | 19.0 | 17.5 | 16.9 | guide |  |
| 33 | Justice Epaulets (273914) | 19.0 |  |  | 0.6 | 19.5 | 20.1 | 17.7 | 23.5 | 18.5 | 18.8 | 18.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 34 | Bile-etched Spaulders (18384) | 20.1 |  |  |  | 20.1 | 19.2 | 16.7 | 23.4 | 18.2 | 15.3 | 14.7 | guide |  |
| 36 | Warder's Pauldrons (250578) | 19.7 |  |  |  | 19.7 | 18.2 | 16.7 | 22.9 | 18.1 | 13.7 | 13.4 | guide |  |
| 38 | Dreamless Sky Epaulets (278441) | 15.0 |  |  |  | 15.0 | 22.6 | 11.7 | 18.0 | 14.3 | 14.0 | 13.5 | top |  |
| 44 | Slamshot Shoulders (13166) | 17.6 |  |  |  | 17.6 | 19.2 | 14.7 | 21.8 | 16.8 | 16.2 | 15.7 | guide |  |
| 46 | Soulforge Epaulets (226979) | 15.9 |  |  | 1.5 | 17.4 | 17.7 | 15.2 | 21.7 | 16.6 | 16.9 | 16.2 | set partner |  |
| 59 | Beaststalker's Mantle (16679) | 12.3 |  |  | 1.2 | 13.5 | 14.7 | 11.6 | 19.9 | 14.8 | 13.7 | 13.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Blessed Plate Pauldrons (250586) | 13.4 |  |  | 2.6 | 16.1 | 16.3 | 15.3 | 18.8 | 16.2 | 15.8 | 15.6 | set partner |  |
| 77 | Shadowcraft Spaulders (16708) | 9.8 |  |  | 0.9 | 10.7 | 13.7 | 9.3 | 18.0 | 14.1 | 11.1 | 10.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Imperial Plate Shoulders (12428) | 12.2 |  |  | 1.6 | 13.7 | 13.4 | 12.3 | 16.5 | 13.3 | 13.1 | 12.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 98 | Pauldrons of Elements (16669) | 10.5 |  |  | 1.8 | 12.3 | 12.8 | 10.3 | 16.1 | 11.7 | 12.5 | 11.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Stormshroud Shoulders (15058) | 11.9 |  |  | 0.1 | 12.0 | 12.0 | 9.2 | 15.3 | 11.4 | 9.0 | 8.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 138 | Dreadmist Mantle (16701) | 8.1 |  |  | 1.7 | 9.8 | 10.9 | 8.5 | 12.9 | 9.8 | 10.5 | 10.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Wildheart Spaulders (16718) | 7.6 |  |  | 2.2 | 9.7 | 10.8 | 8.4 | 12.6 | 9.3 | 10.1 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Defias Enforcer's Shoulderpads (276741) | 8.3 |  |  |  | 8.3 | 8.7 | 7.5 | 10.1 | 8.0 | 8.1 | 7.9 | unvalued: set not in the sim |  |
| 172 | Magister's Mantle (16689) | 5.9 |  |  | 1.7 | 7.6 | 8.8 | 6.3 | 10.0 | 7.2 | 8.3 | 7.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Devout Mantle (16695) | 4.6 |  |  | 1.7 | 6.2 | 7.4 | 5.0 | 8.3 | 5.6 | 6.6 | 6.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Mantle (20406) | 1.2 |  |  |  | 1.2 | 1.1 | 1.1 | 1.4 | 1.1 | 1.1 | 1.0 | unvalued: set not in the sim |  |

## back (31 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 11.4 |  |  |  | 11.4 | 18.8 | 8.5 | 17.3 | 13.6 | 10.2 | 9.9 | top, current | yes |
| 2 | Astral Veil (278539) | 12.1 |  |  |  | 12.1 | 18.0 | 9.8 | 14.5 | 11.8 | 11.3 | 11.1 | top |  |
| 3 | Shifting Cloak (18511) | 10.0 |  |  |  | 10.0 | 11.4 | 7.0 | 17.5 | 12.5 | 7.7 | 7.6 | top, guide |  |
| 4 | Regent's Veil (278550) | 13.2 |  |  |  | 13.2 | 17.1 | 9.8 | 15.9 | 12.0 | 9.7 | 9.5 | top |  |
| 5 | Cloak of the Unerring (278412) | 10.9 |  |  |  | 10.9 | 16.3 | 8.5 | 14.4 | 11.4 | 9.7 | 9.5 | top |  |
| 6 | Cloak of the Verdant Conclave (278446) | 12.5 |  |  |  | 12.5 | 13.3 | 9.1 | 15.4 | 11.4 | 9.4 | 9.8 | top |  |
| 7 | Eskhandar's Pelt (18204) | 10.4 |  |  |  | 10.4 | 15.2 | 8.4 | 11.0 | 9.4 | 8.8 | 8.6 | top |  |
| 8 | Decayer's Drape (278270) | 9.8 |  |  |  | 9.8 | 14.8 | 8.2 | 11.9 | 10.0 | 9.4 | 9.2 | top |  |
| 9 | Arcanoweave Cloak (272411) | 8.4 |  |  |  | 8.4 | 13.7 | 6.7 | 9.3 | 8.1 | 7.4 | 7.3 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 8.3 |  |  |  | 8.3 | 10.1 | 6.8 | 13.4 | 9.7 | 8.9 | 8.5 | top |  |
| 11 | Stalwart Cloak (272415) | 9.3 |  |  |  | 9.3 | 13.4 | 6.8 | 11.3 | 8.6 | 7.9 | 7.7 | top, guide |  |
| 12 | Phantom Commander Cloak (278259) | 6.1 |  |  |  | 6.1 | 8.5 | 5.5 | 12.2 | 9.8 | 6.7 | 6.4 | top |  |
| 13 | Howler's Furs (272414) | 7.7 |  |  |  | 7.7 | 12.2 | 5.6 | 8.7 | 7.0 | 6.2 | 6.1 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 7.8 |  |  |  | 7.8 | 8.7 | 6.7 | 12.0 | 9.0 | 8.1 | 7.9 | top |  |
| 15 | Shadow Prowler's Cloak (22269) | 6.3 |  |  |  | 6.3 | 7.9 | 5.4 | 11.7 | 8.9 | 6.9 | 6.6 | top |  |
| 16 | Sapphiron Drape (17078) | 9.5 |  |  |  | 9.5 | 10.8 | 8.9 | 11.7 | 9.4 | 10.2 | 9.9 | top |  |
| 17 | Redoubt Cloak (18495) | 9.3 |  |  |  | 9.3 | 8.3 | 7.3 | 11.3 | 8.3 | 5.5 | 5.4 | top, guide |  |
| 18 | Predator's Shroud (287044) | 6.6 |  |  |  | 6.6 | 7.6 | 5.7 | 10.9 | 8.1 | 7.1 | 6.9 | top |  |
| 19 | Cloak of Wild Majesty (280205) | 8.3 |  |  |  | 8.3 | 9.0 | 5.9 | 10.8 | 5.3 | 7.1 | 6.6 | top |  |
| 20 | Drape of the Black March (278917) | 9.5 |  |  |  | 9.5 | 10.8 | 9.3 | 10.4 | 9.1 | 9.7 | 9.5 | top |  |
| 21 | The Emperor's New Cape (11930) | 6.4 |  |  |  | 6.4 | 7.2 | 5.4 | 10.7 | 7.7 | 6.8 | 6.6 | top |  |
| 22 | Drape of the Black Thorn (278215) | 8.5 |  |  |  | 8.5 | 9.3 | 8.0 | 9.9 | 8.2 | 8.5 | 8.3 | top |  |
| 24 | Bloodmoon Cloak (12967) | 7.2 |  |  |  | 7.2 | 6.7 | 5.7 | 9.6 | 6.7 | 5.8 | 5.6 | guide |  |
| 26 | Fel Cape (279269) | 7.6 |  |  |  | 7.6 | 8.1 | 7.0 | 9.3 | 7.3 | 7.7 | 7.5 | top, guide |  |
| 30 | Adventurer's Cape of the Defender (10258, suffix 990424) | 7.5 |  |  |  | 7.5 | 7.2 | 6.4 | 9.2 | 7.1 | 5.5 | 5.5 | top |  |
| 31 | Regal Direhorn Drape (280045) | 7.2 |  |  |  | 7.2 | 7.8 | 6.8 | 9.1 | 7.5 | 7.5 | 7.5 | top, guide |  |
| 37 | Hide of the Wild (18510) | 6.7 |  |  |  | 6.7 | 7.7 | 6.0 | 8.8 | 6.9 | 7.3 | 7.1 | top |  |
| 38 | Cloak of the Tidemistress (276737) | 6.8 |  |  |  | 6.8 | 8.8 | 5.2 | 8.7 | 6.4 | 6.1 | 6.0 | top, guide |  |
| 39 | Frostwolf Advisor's Cloak (19085) | 6.7 |  |  |  | 6.7 | 7.3 | 6.4 | 8.7 | 7.2 | 7.2 | 7.2 | top |  |
| 40 | Cloak of Flames (3475) | 4.4 |  |  |  | 4.4 | 8.6 | 2.7 | 4.4 | 3.8 | 2.9 | 2.8 | top |  |
| 58 | Cloak of Warding (18413) | 7.5 |  |  |  | 7.5 | 6.5 | 6.1 | 8.2 | 6.5 | 4.4 | 4.2 | top |  |

## chest (50 of 3261 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 36.9 |  |  | 2.2 | 39.1 | 39.4 | 32.5 | 51.0 | 36.7 | 31.7 | 30.9 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Warden's Resolve (278979) | 40.2 |  |  |  | 40.2 | 36.9 | 33.7 | 46.7 | 37.1 | 33.4 | 32.5 | top, current | yes |
| 3 | Convergence Plate (278500) | 35.1 |  |  |  | 35.1 | 37.4 | 30.6 | 43.7 | 34.6 | 35.2 | 34.7 | top |  |
| 4 | Justice Breastplate (280928) | 32.3 |  |  | 0.1 | 32.5 | 34.7 | 27.5 | 41.2 | 31.7 | 32.6 | 32.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Soulforge Chestguards (226992) | 31.1 |  |  | 1.5 | 32.5 | 33.4 | 26.9 | 41.0 | 31.1 | 30.2 | 29.6 | top, guide |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 30.9 |  |  |  | 30.9 | 31.1 | 26.5 | 40.7 | 31.8 | 26.9 | 26.0 | top, guide |  |
| 7 | Ironoak Breastplate (278207) | 33.1 |  |  |  | 33.1 | 30.8 | 27.6 | 40.4 | 30.8 | 26.0 | 25.1 | top |  |
| 8 | Dynastic Breastplate (279486) | 32.1 |  |  |  | 32.1 | 37.8 | 27.6 | 36.2 | 30.0 | 28.7 | 27.8 | top |  |
| 9 | Warplate of Burden (278452) | 29.2 |  |  |  | 29.2 | 31.5 | 26.8 | 37.1 | 31.3 | 27.7 | 26.8 | top |  |
| 10 | Justice Tunic (280934) | 29.2 |  |  | 0.6 | 29.8 | 30.6 | 26.4 | 36.3 | 28.5 | 29.1 | 28.0 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 11 | Cuirass of the Broken Oath (278275) | 24.9 |  |  |  | 24.9 | 28.5 | 21.8 | 36.1 | 27.9 | 25.4 | 24.2 | top |  |
| 12 | Warrior's Embrace (10845) | 27.3 |  |  |  | 27.3 | 25.5 | 20.5 | 35.5 | 26.2 | 17.8 | 17.3 | top |  |
| 13 | Ornate Adamantium Breastplate (15413) | 29.8 |  |  |  | 29.8 | 27.5 | 25.1 | 35.3 | 27.4 | 22.9 | 22.1 | top, guide |  |
| 14 | Deathbone Chestplate (14624) | 29.3 |  |  | 1.3 | 30.6 | 27.7 | 24.7 | 35.2 | 27.0 | 20.1 | 19.3 | top, guide |  |
| 15 | Soulforge Breastplate (226973) | 28.2 |  |  | 1.5 | 29.7 | 31.1 | 27.1 | 35.1 | 28.8 | 29.2 | 28.3 | top |  |
| 16 | Enriched Thorium Breastplate (250595) | 28.7 |  |  |  | 28.7 | 27.2 | 24.8 | 34.5 | 27.2 | 23.1 | 22.5 | top, guide |  |
| 17 | Warhide Vest (278973) | 21.5 |  |  |  | 21.5 | 24.8 | 17.8 | 34.2 | 25.2 | 22.3 | 21.1 | top |  |
| 18 | Aerieguard Breastplate (278296) | 26.7 |  |  |  | 26.7 | 27.8 | 22.9 | 34.0 | 25.5 | 26.4 | 25.2 | top |  |
| 19 | Scarletfang Vest (278935) | 20.5 |  |  |  | 20.5 | 33.8 | 15.1 | 31.6 | 25.3 | 19.0 | 18.7 | top |  |
| 20 | Kromcrush's Chestplate (18503) | 28.7 |  |  |  | 28.7 | 26.5 | 24.3 | 33.4 | 26.3 | 21.7 | 21.0 | top |  |
| 21 | Enchanted Thorium Breastplate (12618) | 27.7 |  |  |  | 27.7 | 25.7 | 23.2 | 33.2 | 25.6 | 21.6 | 20.9 | top, guide |  |
| 22 | Blightbark Hauberk (278251) | 24.9 |  |  |  | 24.9 | 33.2 | 20.8 | 29.9 | 23.9 | 22.9 | 22.3 | top |  |
| 23 | Breastplate of Valor (16730) | 23.5 |  |  | 1.0 | 24.6 | 25.2 | 21.7 | 32.8 | 25.4 | 23.7 | 23.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Ritualforged Breastplate (280210) | 26.8 |  |  |  | 26.8 | 32.6 | 23.0 | 32.5 | 26.1 | 25.6 | 25.0 | top |  |
| 25 | Wildfang Chainmail (278544) | 22.2 |  |  |  | 22.2 | 29.2 | 17.3 | 32.6 | 24.4 | 21.4 | 20.2 | top |  |
| 26 | Doomseer Breastplate (278956) | 27.4 |  |  |  | 27.4 | 28.0 | 25.9 | 32.3 | 26.5 | 26.0 | 25.3 | top |  |
| 27 | Tunic of the Restless (278449) | 20.7 |  |  |  | 20.7 | 29.0 | 16.1 | 32.1 | 24.9 | 19.5 | 18.9 | top |  |
| 28 | Soulforge Embrace (226984) | 23.6 |  |  | 1.5 | 25.0 | 25.5 | 22.0 | 31.8 | 24.2 | 24.6 | 23.7 | top |  |
| 32 | Exalted Harness of the Defender (14975, suffix 990600) | 25.7 |  |  |  | 25.7 | 24.2 | 22.2 | 30.8 | 24.3 | 20.6 | 20.0 | top |  |
| 35 | Lightforge Breastplate (16726) | 22.9 |  |  | 1.7 | 24.6 | 25.0 | 21.4 | 30.2 | 23.2 | 23.7 | 22.7 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Energized Chestplate (18312) | 23.5 |  |  |  | 23.5 | 24.1 | 20.8 | 29.3 | 23.0 | 23.2 | 22.4 | top, guide |  |
| 40 | Robe of Withered Boughs (278236) | 18.9 |  |  |  | 18.9 | 29.2 | 15.2 | 21.9 | 18.4 | 17.1 | 16.8 | top |  |
| 44 | Vest of the Lightless Sky (278509) | 21.8 |  |  |  | 21.8 | 28.9 | 19.0 | 28.0 | 23.4 | 20.4 | 19.9 | top |  |
| 47 | Beaststalker's Tunic (16674) | 17.6 |  |  | 1.2 | 18.8 | 21.3 | 16.1 | 28.3 | 21.4 | 19.2 | 18.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Breastplate of the Drowned Moon (278931) | 23.4 |  |  |  | 23.4 | 25.7 | 21.7 | 27.5 | 22.7 | 23.7 | 23.0 | top |  |
| 62 | Blessed Plate Chest (250594) | 19.5 |  |  | 2.6 | 22.2 | 22.3 | 20.7 | 25.7 | 21.9 | 21.3 | 20.9 | set partner |  |
| 68 | Bloodmail Hauberk (14611) | 17.4 |  |  | 1.6 | 19.0 | 19.7 | 14.8 | 24.9 | 17.8 | 16.3 | 15.5 | set partner |  |
| 71 | Shadowcraft Tunic (16721) | 14.7 |  |  | 0.9 | 15.6 | 21.7 | 12.9 | 24.7 | 19.1 | 15.0 | 14.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Imperial Plate Chest (12422) | 18.4 |  |  | 1.6 | 19.9 | 19.5 | 17.7 | 24.2 | 19.3 | 18.9 | 18.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 82 | Vest of Elements (16666) | 17.2 |  |  | 1.8 | 18.9 | 20.3 | 17.0 | 23.8 | 18.9 | 19.7 | 19.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defias Enforcer's Chest (287020) | 12.1 |  |  |  | 12.1 | 14.5 | 10.7 | 19.8 | 15.5 | 12.6 | 12.2 | unvalued: set not in the sim |  |
| 163 | The Postmaster's Tunic (13388) | 10.3 |  |  | 1.7 | 11.9 | 13.7 | 10.7 | 15.6 | 11.8 | 12.8 | 12.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 168 | Cadaverous Armor (14637) | 10.9 |  |  | 1.7 | 12.5 | 12.7 | 10.4 | 15.4 | 12.1 | 10.7 | 10.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 172 | Wildheart Vest (16706) | 9.1 |  |  | 2.2 | 11.2 | 12.4 | 9.5 | 15.0 | 10.5 | 11.4 | 10.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Dreadmist Robe (16700) | 8.0 |  |  | 1.7 | 9.7 | 10.7 | 7.6 | 14.1 | 9.2 | 10.6 | 9.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Dragonscale Breastplate (8367) | 10.7 |  |  |  | 10.7 | 9.9 | 8.8 | 14.0 | 10.3 | 9.9 | 9.7 | unvalued: unmodelled use |  |
| 186 | Stormshroud Armor (15056) | 12.5 |  |  | 0.1 | 12.6 | 12.9 | 10.5 | 13.8 | 11.5 | 9.1 | 8.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 190 | Magister's Robes (16688) | 8.5 |  |  | 1.7 | 10.2 | 11.9 | 8.5 | 13.5 | 9.7 | 11.0 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Devout Robe (16690) | 8.2 |  |  | 1.7 | 9.8 | 11.3 | 8.1 | 13.5 | 9.2 | 10.4 | 9.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 300 | Twilight Cultist Robe (20407) | 1.6 |  |  |  | 1.6 | 1.5 | 1.4 | 1.9 | 1.5 | 1.4 | 1.4 | unvalued: set not in the sim |  |

## wrist (49 of 1972 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 22.7 |  |  |  | 22.7 | 26.2 | 19.2 | 26.6 | 21.7 | 18.6 | 18.3 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 17.4 |  |  |  | 17.4 | 17.3 | 14.1 | 24.0 | 17.8 | 14.0 | 13.7 | top |  |
| 3 | Bracers of Borrowed Power (280211) | 17.7 |  |  |  | 17.7 | 19.4 | 15.9 | 23.7 | 18.9 | 17.9 | 17.4 | top |  |
| 4 | Kindred Bands (278499) | 15.1 |  |  |  | 15.1 | 21.5 | 11.5 | 22.6 | 17.1 | 14.3 | 13.6 | top |  |
| 5 | Nightwarden Bindings (278977) | 13.2 |  |  |  | 13.2 | 21.5 | 9.8 | 19.5 | 15.4 | 11.7 | 11.2 | top |  |
| 6 | Destructive Bindings (278948) | 13.6 |  |  |  | 13.6 | 19.2 | 9.1 | 17.9 | 11.3 | 10.3 | 9.7 | top |  |
| 7 | Soulforge Wristguards (226985) | 13.9 |  |  | 1.5 | 15.4 | 15.2 | 13.2 | 19.0 | 14.7 | 13.7 | 13.3 | top, guide |  |
| 8 | Armplates of Dominion (278685) | 15.2 |  |  |  | 15.2 | 16.3 | 12.6 | 18.8 | 14.7 | 15.0 | 15.0 | top |  |
| 9 | Berserker Bracers (19578) | 13.5 |  |  |  | 13.5 | 14.3 | 12.0 | 18.2 | 14.4 | 13.2 | 12.8 | top |  |
| 10 | Bearclaw Bracers (278322) | 15.2 |  |  |  | 15.2 | 15.5 | 13.9 | 17.7 | 14.5 | 14.6 | 14.2 | top |  |
| 11 | Vigorsteel Vambraces (13951) | 12.4 |  |  |  | 12.4 | 14.0 | 10.3 | 17.4 | 13.2 | 11.9 | 11.5 | top, guide |  |
| 12 | Deepwell Armguards (278657) | 13.9 |  |  |  | 13.9 | 13.8 | 10.6 | 17.3 | 10.5 | 12.0 | 11.4 | top |  |
| 13 | Soulforge Bracers (226970) | 12.3 |  |  | 1.5 | 13.8 | 14.4 | 12.4 | 16.9 | 13.6 | 13.8 | 13.4 | top, guide |  |
| 14 | Warder's Wristguards (250583) | 14.4 |  |  |  | 14.4 | 13.3 | 12.1 | 16.8 | 13.2 | 9.8 | 9.6 | top, guide |  |
| 15 | Stillwind's Bindings (278502) | 11.0 |  |  |  | 11.0 | 16.8 | 8.4 | 16.5 | 12.9 | 10.1 | 9.7 | top |  |
| 16 | Vambraces of Echoing Stone (279494) | 14.5 |  |  |  | 14.5 | 16.0 | 14.1 | 16.7 | 14.5 | 14.9 | 14.6 | top |  |
| 17 | Bracers of Royal Authority (278549) | 14.2 |  |  |  | 14.2 | 16.4 | 12.0 | 16.6 | 13.5 | 12.8 | 12.5 | top |  |
| 18 | Astral Bindings (278300) | 13.2 |  |  |  | 13.2 | 13.4 | 10.2 | 16.6 | 12.2 | 10.3 | 10.5 | top |  |
| 19 | Battleborn Armbraces (12936) | 12.1 |  |  |  | 12.1 | 16.5 | 10.2 | 12.4 | 10.8 | 9.8 | 9.5 | top |  |
| 20 | Bracers of Valor (16735) | 11.7 |  |  | 1.0 | 12.7 | 12.6 | 11.0 | 16.3 | 12.7 | 11.4 | 11.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Scarlet Forgemaster's Bindings (284091) | 10.9 |  |  |  | 10.9 | 11.6 | 9.5 | 16.2 | 12.5 | 10.9 | 10.5 | top |  |
| 22 | Dawnbloom Bracers (278545) | 12.3 |  |  |  | 12.3 | 12.8 | 10.2 | 16.1 | 11.7 | 12.4 | 11.8 | top |  |
| 23 | Lightforge Bracers (16722) | 10.4 |  |  | 1.7 | 12.0 | 12.6 | 10.4 | 15.9 | 12.4 | 11.9 | 11.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Sentinel's Wristguards (250582) | 13.7 |  |  |  | 13.7 | 12.4 | 11.2 | 15.8 | 12.2 | 8.8 | 8.6 | top |  |
| 25 | Spike Crested Bracers (280061) | 12.2 |  |  |  | 12.2 | 15.8 | 9.6 | 14.2 | 11.4 | 10.4 | 10.1 | top, guide |  |
| 26 | Gargantuan Wristguards (280010) | 12.4 |  |  |  | 12.4 | 15.7 | 9.9 | 14.7 | 11.6 | 10.7 | 10.4 | top, guide |  |
| 27 | Dreamsap Wristguards (278542) | 10.3 |  |  |  | 10.3 | 15.6 | 8.1 | 12.4 | 9.7 | 9.2 | 9.0 | top |  |
| 28 | Berserker Bracers (19580) | 11.5 |  |  |  | 11.5 | 12.3 | 10.3 | 15.5 | 12.4 | 11.2 | 10.9 | top |  |
| 29 | Moonwake Bands (278210) | 10.1 |  |  |  | 10.1 | 15.3 | 8.5 | 12.1 | 9.9 | 9.1 | 9.0 | top |  |
| 32 | Fel Hardened Bracers (18754) | 12.4 |  |  |  | 12.4 | 11.9 | 10.6 | 15.0 | 11.7 | 10.3 | 10.0 | top |  |
| 33 | Bracers of Natural Order (278458) | 11.8 |  |  |  | 11.8 | 12.8 | 10.4 | 14.9 | 11.6 | 12.0 | 11.6 | top |  |
| 34 | Stormroot Bindings (278213) | 11.5 |  |  |  | 11.5 | 12.7 | 10.9 | 14.7 | 11.8 | 12.0 | 11.8 | top |  |
| 35 | Slashclaw Bracers (13211) | 9.7 |  |  |  | 9.7 | 14.7 | 7.4 | 12.9 | 10.1 | 8.2 | 7.9 | top |  |
| 37 | Black Steel Bindings (22205) | 10.6 |  |  |  | 10.6 | 11.1 | 9.3 | 14.6 | 11.4 | 10.4 | 10.0 | guide |  |
| 39 | Beaststalker's Bindings (16681) | 8.0 |  |  | 1.2 | 9.1 | 10.5 | 8.1 | 14.6 | 11.5 | 9.5 | 9.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Soulforge Bindings (226977) | 10.1 |  |  | 1.5 | 11.5 | 11.9 | 10.3 | 14.4 | 11.1 | 11.3 | 10.9 | set partner |  |
| 41 | Iron-Wrought Cuffs (287023) | 12.5 |  |  |  | 12.5 | 11.1 | 10.2 | 14.4 | 10.9 | 7.5 | 7.2 | top, guide |  |
| 44 | Bracers of Elsewhere (278943) | 10.5 |  |  |  | 10.5 | 11.3 | 9.5 | 13.9 | 10.9 | 11.4 | 10.9 | top |  |
| 49 | Blackmist Armguards (12966) | 9.5 |  |  |  | 9.5 | 13.7 | 6.7 | 11.5 | 8.9 | 7.9 | 7.8 | guide |  |
| 53 | Blessed Plate Bracers (250590) | 8.7 |  |  | 2.6 | 11.4 | 11.5 | 10.6 | 13.1 | 11.3 | 11.0 | 10.8 | top, guide |  |
| 60 | Vambraces of the Sadist (13400) | 11.3 |  |  |  | 11.3 | 11.5 | 10.5 | 12.6 | 10.6 | 10.7 | 10.3 | top |  |
| 64 | Shadowcraft Bracers (16710) | 6.1 |  |  | 0.9 | 7.0 | 8.5 | 6.2 | 12.0 | 9.4 | 7.5 | 7.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Gordok Bracers of Power (18533) | 9.9 |  |  |  | 9.9 | 9.9 | 8.8 | 11.9 | 9.6 | 9.3 | 9.1 | guide |  |
| 80 | Bindings of Elements (16671) | 7.5 |  |  | 1.8 | 9.2 | 11.0 | 7.9 | 11.3 | 8.7 | 8.8 | 8.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Imperial Plate Bracers (12425) | 7.8 |  |  | 1.6 | 9.4 | 9.3 | 8.4 | 11.2 | 9.1 | 9.0 | 8.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 136 | Dreadmist Bracers (16703) | 5.0 |  |  | 1.7 | 6.7 | 7.4 | 5.7 | 8.9 | 6.5 | 7.1 | 6.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Bracers (16697) | 3.9 |  |  | 1.7 | 5.5 | 6.2 | 4.9 | 7.3 | 5.3 | 5.8 | 5.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Wildheart Bracers (16714) | 3.8 |  |  | 2.2 | 5.9 | 6.7 | 5.0 | 7.0 | 5.5 | 6.1 | 5.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Magister's Bindings (16683) | 3.0 |  |  | 1.7 | 4.7 | 5.3 | 3.7 | 6.5 | 4.4 | 5.2 | 4.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (47 of 2334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Handguards (280938) | 25.0 |  |  | 2.2 | 27.2 | 27.3 | 23.9 | 33.1 | 26.2 | 24.0 | 23.4 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Suffocating Gauntlets (278418) | 24.5 |  |  |  | 24.5 | 24.2 | 19.7 | 32.5 | 22.5 | 17.6 | 17.3 | top |  |
| 3 | Justice Gauntlets (280925) | 24.1 |  |  | 0.1 | 24.2 | 29.8 | 20.3 | 29.2 | 23.3 | 22.5 | 21.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Justice Handguards (273917) | 21.6 |  |  | 2.2 | 23.8 | 23.9 | 20.9 | 29.0 | 22.9 | 21.2 | 20.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Soulforge Handguards (226990) | 20.2 |  |  | 1.5 | 21.7 | 22.1 | 18.1 | 28.8 | 22.0 | 18.2 | 17.7 | top, guide |  |
| 6 | Huntmaster's Gauntlets (278277) | 22.9 |  |  |  | 22.9 | 24.9 | 19.5 | 28.7 | 22.4 | 23.1 | 22.9 | top |  |
| 7 | Great-Horn Gauntlets (278537) | 23.3 |  |  |  | 23.3 | 28.3 | 19.8 | 26.2 | 21.8 | 20.7 | 20.1 | top |  |
| 8 | Songwood Grasps (278941) | 18.4 |  |  |  | 18.4 | 27.4 | 12.8 | 21.1 | 14.4 | 14.5 | 13.9 | top |  |
| 9 | Heavy Thorium Gauntlets (279264) | 23.9 |  |  |  | 23.9 | 22.1 | 19.9 | 27.2 | 21.5 | 16.2 | 15.8 | top, guide |  |
| 10 | Legionmaster's Handgrips (278988) | 20.6 |  |  |  | 20.6 | 26.9 | 18.4 | 23.5 | 20.3 | 19.5 | 19.0 | top |  |
| 11 | Thunderwake Handguards (278510) | 19.6 |  |  |  | 19.6 | 26.5 | 16.0 | 23.7 | 19.0 | 18.1 | 17.7 | top |  |
| 12 | Raider Gauntlets (272095) | 19.0 |  |  |  | 19.0 | 20.1 | 16.9 | 25.4 | 20.3 | 18.5 | 18.0 | top |  |
| 13 | Justice Gauntlets (273909) | 20.7 |  |  | 0.1 | 20.8 | 25.4 | 17.5 | 25.1 | 20.0 | 19.3 | 18.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 14 | Gloves of Bitter Service (278464) | 20.9 |  |  |  | 20.9 | 25.3 | 15.5 | 23.7 | 18.6 | 13.9 | 13.9 | top |  |
| 15 | Stronghold Gauntlets (12639) | 18.4 |  |  |  | 18.4 | 19.0 | 15.6 | 25.2 | 19.3 | 16.7 | 16.3 | top, guide |  |
| 16 | Talons of the Iron Raven (279503) | 18.8 |  |  |  | 18.8 | 21.2 | 14.4 | 25.2 | 19.2 | 16.0 | 16.3 | top |  |
| 17 | Warder's Gloves (250553) | 21.2 |  |  |  | 21.2 | 19.7 | 18.0 | 24.8 | 19.6 | 14.9 | 14.5 | top, guide |  |
| 18 | Chillhowl's Dominion (279493) | 21.2 |  |  |  | 21.2 | 20.1 | 18.2 | 24.5 | 19.6 | 16.7 | 16.2 | top |  |
| 19 | Mourning Handguards (279257) | 14.8 |  |  |  | 14.8 | 17.2 | 12.2 | 24.2 | 17.7 | 15.6 | 14.8 | top |  |
| 20 | Justice Gloves (280931) | 18.1 |  |  | 0.6 | 18.7 | 19.4 | 15.8 | 24.1 | 17.9 | 18.7 | 17.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 21 | Felclaw Gauntlets (278655) | 14.8 |  |  |  | 14.8 | 17.3 | 12.3 | 24.1 | 17.8 | 15.5 | 14.7 | top |  |
| 22 | Deathbone Gauntlets (14622) | 19.1 |  |  | 1.3 | 20.4 | 18.9 | 16.4 | 24.0 | 18.2 | 14.4 | 13.7 | top, guide |  |
| 23 | Venomclasp Gauntlets (278938) | 19.8 |  |  |  | 19.8 | 20.0 | 18.3 | 23.6 | 19.4 | 19.3 | 18.8 | top |  |
| 25 | Sentinel's Gloves (250552) | 20.0 |  |  |  | 20.0 | 18.2 | 16.4 | 23.2 | 18.0 | 13.3 | 12.9 | top, guide |  |
| 26 | Octofinger Gauntlets (280086) | 18.1 |  |  |  | 18.1 | 20.6 | 13.0 | 23.2 | 17.0 | 13.6 | 13.2 | top |  |
| 27 | Force Imbued Gauntlets (18383) | 17.9 | 1.5 |  |  | 19.5 | 17.8 | 16.4 | 22.8 | 17.9 | 14.8 | 14.3 | top, guide |  |
| 28 | Stonegrip Gauntlets (13072) | 19.5 |  |  |  | 19.5 | 17.8 | 16.1 | 22.6 | 17.6 | 13.2 | 12.8 | top, guide |  |
| 31 | Voone's Vice Grips (13963) | 15.1 |  |  |  | 15.1 | 22.2 | 11.4 | 19.9 | 15.5 | 13.0 | 12.6 | top |  |
| 34 | Gauntlets of Lunar Resolve (278310) | 16.9 |  |  |  | 16.9 | 17.5 | 15.0 | 21.7 | 16.4 | 16.7 | 16.1 | top |  |
| 38 | Soulforge Gauntlets (226975) | 17.1 |  |  | 1.5 | 18.6 | 19.5 | 17.1 | 21.4 | 17.9 | 18.2 | 17.7 | top, guide |  |
| 39 | Justice Gloves (273913) | 15.6 |  |  | 0.6 | 16.1 | 16.8 | 13.6 | 20.9 | 15.4 | 16.1 | 15.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 40 | Gauntlets of Valor (16737) | 16.1 |  |  | 1.0 | 17.1 | 16.8 | 14.9 | 20.6 | 16.4 | 14.1 | 13.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Raider Handguards (272101) | 15.8 |  |  |  | 15.8 | 16.9 | 13.6 | 20.6 | 15.4 | 16.3 | 15.7 | top |  |
| 55 | Soulforge Fists (226982) | 13.2 |  |  | 1.5 | 14.6 | 15.2 | 13.1 | 18.4 | 14.0 | 14.3 | 13.7 | set partner |  |
| 61 | Blessed Plate Gauntlet (250588) | 12.3 |  |  | 2.6 | 14.9 | 14.9 | 13.8 | 18.0 | 14.9 | 14.7 | 14.4 | set partner |  |
| 64 | Beaststalker's Gloves (16676) | 10.4 |  |  | 1.2 | 11.6 | 13.3 | 9.9 | 17.9 | 13.3 | 11.9 | 11.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Lightforge Gauntlets (16724) | 12.5 |  |  | 1.7 | 14.1 | 14.4 | 12.6 | 17.1 | 13.4 | 13.4 | 12.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Gauntlets of Elements (16672) | 10.6 |  |  | 1.8 | 12.4 | 16.9 | 10.1 | 14.4 | 11.3 | 10.9 | 10.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Imperial Plate Gauntlets (250589) | 11.6 |  |  | 1.6 | 13.1 | 12.9 | 11.7 | 15.9 | 12.8 | 12.6 | 12.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 100 | Bloodmail Gauntlets (14615) | 11.9 |  |  | 1.6 | 13.5 | 14.3 | 12.1 | 15.4 | 12.6 | 13.2 | 12.7 | set partner |  |
| 109 | Shadowcraft Gloves (16712) | 8.6 |  |  | 0.9 | 9.5 | 11.3 | 8.6 | 15.0 | 11.6 | 9.8 | 9.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Dreadmist Wraps (16705) | 8.3 |  |  | 1.7 | 9.9 | 14.8 | 7.4 | 12.3 | 9.0 | 8.7 | 8.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Stormshroud Gloves (21278) | 8.4 |  |  | 0.1 | 8.4 | 13.0 | 6.9 | 8.0 | 7.4 | 6.6 | 6.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 181 | Cadaverous Gloves (14640) | 7.2 |  |  | 1.7 | 8.8 | 9.1 | 8.0 | 10.5 | 8.6 | 8.6 | 8.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 196 | Magister's Gloves (16684) | 5.5 |  |  | 1.7 | 7.2 | 8.3 | 6.3 | 9.6 | 6.9 | 7.6 | 7.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | Devout Gloves (16692) | 4.8 |  |  | 1.7 | 6.5 | 7.5 | 5.8 | 8.7 | 6.2 | 6.8 | 6.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Wildheart Gloves (16717) | 3.7 |  |  | 2.2 | 5.9 | 6.7 | 5.5 | 7.2 | 5.4 | 5.8 | 5.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (48 of 2168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Primeval Beast Girdle (278393) | 27.7 |  |  |  | 27.7 | 28.0 | 24.8 | 33.2 | 27.0 | 23.8 | 23.3 | top, current | yes |
| 2 | Fallen World Girdle (278926) | 28.2 |  |  |  | 28.2 | 25.8 | 23.7 | 32.8 | 26.2 | 22.9 | 22.3 | top |  |
| 3 | Rootbound Girdle (278240) | 25.8 |  |  |  | 25.8 | 29.6 | 21.8 | 30.4 | 24.7 | 21.1 | 20.7 | top |  |
| 4 | Belt of Fallen Kingdoms (278513) | 22.4 |  |  |  | 22.4 | 22.1 | 18.0 | 30.2 | 22.6 | 17.0 | 16.7 | top |  |
| 5 | Cord of Ancient Burden (278497) | 20.4 |  |  |  | 20.4 | 21.5 | 16.7 | 29.4 | 22.7 | 14.4 | 13.9 | top |  |
| 6 | Girdle of the Drowned (278424) | 21.5 |  |  |  | 21.5 | 26.7 | 17.9 | 25.7 | 20.5 | 20.0 | 19.4 | top |  |
| 7 | Darklash Girdle (278951) | 17.0 |  |  |  | 17.0 | 20.0 | 14.7 | 25.6 | 19.6 | 17.6 | 16.8 | top |  |
| 8 | Shattering Star Girdle (278303) | 21.0 |  |  |  | 21.0 | 23.4 | 18.3 | 24.9 | 20.0 | 19.6 | 19.1 | top |  |
| 9 | Soulforge Belt (226971) | 17.8 |  |  | 1.5 | 19.2 | 24.0 | 15.9 | 22.6 | 18.2 | 17.6 | 17.0 | top, guide |  |
| 10 | Soulforge Waistguard (226986) | 17.8 |  |  | 1.5 | 19.3 | 19.4 | 16.6 | 23.9 | 18.5 | 17.7 | 17.1 | top, guide |  |
| 11 | Lover's Guile (278965) | 16.1 |  |  |  | 16.1 | 23.6 | 12.8 | 23.9 | 18.8 | 15.1 | 14.6 | top |  |
| 12 | Waistband of Ala'ro (278320) | 18.4 |  |  |  | 18.4 | 23.8 | 15.2 | 22.8 | 17.9 | 17.6 | 17.1 | top |  |
| 13 | Warder's Waistguard (250573) | 20.2 |  |  |  | 20.2 | 19.1 | 17.4 | 23.5 | 18.9 | 14.5 | 14.3 | top, guide |  |
| 14 | Warbelt of the Wildlord (279497) | 18.9 |  |  |  | 18.9 | 23.5 | 15.6 | 22.9 | 18.1 | 17.8 | 17.3 | top |  |
| 15 | Wildkeeper's Cord (278204) | 15.0 |  |  |  | 15.0 | 23.3 | 12.2 | 17.8 | 14.1 | 14.1 | 13.4 | top |  |
| 16 | Belt of Endless Marches (278256) | 13.3 |  |  |  | 13.3 | 16.6 | 11.2 | 23.0 | 17.0 | 14.1 | 13.3 | top |  |
| 17 | Worldbreaker Belt (278989) | 19.8 |  |  |  | 19.8 | 20.9 | 18.3 | 23.0 | 19.3 | 19.2 | 18.8 | top |  |
| 18 | Belt of Valor (16736) | 17.3 |  |  | 1.0 | 18.3 | 18.2 | 15.8 | 22.9 | 18.2 | 14.6 | 14.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blackmaw Chain Belt (280067) | 14.2 |  |  |  | 14.2 | 15.3 | 10.6 | 22.8 | 16.5 | 11.7 | 11.3 | top |  |
| 20 | Deathbone Girdle (14620) | 17.9 |  |  | 1.3 | 19.1 | 17.8 | 15.4 | 22.7 | 17.1 | 13.8 | 13.2 | top, guide |  |
| 21 | Redeemer's Waistcord (272405) | 18.3 |  |  |  | 18.3 | 18.6 | 16.8 | 22.4 | 18.0 | 18.1 | 17.6 | top |  |
| 22 | Handcrafted Mastersmith Girdle (13502) | 16.4 |  |  |  | 16.4 | 16.9 | 14.5 | 22.1 | 17.4 | 15.9 | 15.3 | top |  |
| 23 | Moonsplitter Cord (278308) | 13.9 |  |  |  | 13.9 | 21.6 | 11.2 | 20.3 | 16.4 | 13.2 | 12.5 | top |  |
| 24 | Sentinel's Waistguard (250572) | 18.6 |  |  |  | 18.6 | 17.1 | 15.4 | 21.5 | 16.7 | 12.4 | 12.1 | top, guide |  |
| 25 | Brigam Girdle (13142) | 17.3 |  |  |  | 17.3 | 21.4 | 14.0 | 20.8 | 16.4 | 15.3 | 14.9 | top, guide |  |
| 26 | Waistguard of Hidden Splendor (278916) | 19.1 |  |  |  | 19.1 | 20.2 | 18.1 | 21.1 | 18.1 | 18.5 | 17.9 | top |  |
| 27 | Vindicator's Belt (272404) | 17.4 |  |  |  | 17.4 | 18.1 | 16.3 | 20.8 | 17.5 | 17.1 | 16.8 | top, guide |  |
| 28 | Starcaller Cord (279489) | 15.6 |  |  |  | 15.6 | 17.1 | 14.2 | 20.5 | 16.0 | 16.8 | 16.3 | top |  |
| 31 | Lightforge Belt (16723) | 14.8 |  |  | 1.7 | 16.5 | 19.3 | 13.8 | 19.7 | 15.6 | 15.6 | 15.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Girdle of Soothing Winds (278295) | 15.8 |  |  |  | 15.8 | 17.3 | 13.9 | 19.5 | 15.1 | 16.2 | 15.5 | top |  |
| 33 | Frost Giant Belt (279517) | 17.2 |  |  |  | 17.2 | 17.6 | 15.8 | 19.5 | 16.4 | 16.2 | 15.8 | top |  |
| 34 | Soulforge Cord (226978) | 14.4 |  |  | 1.5 | 15.9 | 16.6 | 14.1 | 19.4 | 15.0 | 15.5 | 14.9 | set partner |  |
| 36 | Officer's Waistguard (250571) | 13.7 |  |  |  | 13.7 | 14.6 | 12.1 | 19.2 | 15.0 | 13.5 | 13.1 | guide |  |
| 38 | Bloodmail Belt (14614) | 11.4 |  |  | 1.6 | 13.0 | 14.6 | 11.2 | 18.7 | 14.5 | 13.2 | 12.8 | set partner |  |
| 45 | Justicar's Waistguard (250575) | 14.8 |  |  |  | 14.8 | 15.3 | 13.8 | 18.1 | 15.0 | 14.7 | 14.5 | guide |  |
| 49 | Defiler's Plate Girdle (20204) | 15.1 |  |  | 0.5 | 15.6 | 15.9 | 14.4 | 17.6 | 14.8 | 14.7 | 14.3 | set partner |  |
| 51 | Clutchlord's Support (275626) | 13.2 |  |  |  | 13.2 | 12.9 | 11.4 | 17.3 | 13.0 | 12.9 | 12.5 | guide |  |
| 60 | Goregasher Support (275623) | 13.2 |  |  |  | 13.2 | 13.1 | 11.6 | 16.8 | 13.0 | 12.7 | 12.4 | guide |  |
| 63 | Blessed Plate Belt (250592) | 11.7 |  |  | 2.6 | 14.4 | 14.7 | 13.6 | 16.5 | 14.3 | 14.0 | 13.8 | set partner |  |
| 87 | Beaststalker's Belt (16680) | 9.1 |  |  | 1.2 | 10.3 | 11.8 | 9.0 | 15.0 | 11.3 | 10.3 | 9.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Shadowcraft Belt (16713) | 8.4 |  |  | 0.9 | 9.3 | 11.0 | 8.4 | 14.7 | 11.3 | 9.5 | 9.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Imperial Plate Belt (12424) | 10.2 |  |  | 1.6 | 11.8 | 11.6 | 10.5 | 14.2 | 11.5 | 11.3 | 11.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 116 | Cadaverous Belt (14636) | 8.8 |  |  | 1.7 | 10.4 | 10.5 | 8.5 | 13.3 | 10.2 | 8.9 | 8.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 136 | Cord of Elements (16673) | 7.7 |  |  | 1.8 | 9.5 | 10.3 | 7.9 | 12.1 | 8.8 | 9.7 | 9.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Belt (16716) | 6.1 |  |  | 2.2 | 8.3 | 9.3 | 7.0 | 10.9 | 7.8 | 8.6 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Dreadmist Belt (16702) | 6.3 |  |  | 1.7 | 8.0 | 9.1 | 7.0 | 10.7 | 7.8 | 8.6 | 8.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Magister's Belt (16685) | 5.3 |  |  | 1.7 | 7.0 | 8.1 | 5.7 | 9.2 | 6.6 | 7.7 | 7.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Devout Belt (16696) | 4.1 |  |  | 1.7 | 5.8 | 6.9 | 4.7 | 7.7 | 5.2 | 6.2 | 5.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (51 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 36.1 |  |  | 2.2 | 38.3 | 43.8 | 31.0 | 45.7 | 35.5 | 31.6 | 30.5 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Legguards of the Last Stand (278267) | 36.0 |  |  |  | 36.0 | 35.7 | 30.5 | 45.4 | 34.1 | 29.3 | 28.6 | top |  |
| 3 | Talusguard Legplates (278920) | 35.7 |  |  |  | 35.7 | 33.3 | 29.5 | 42.1 | 32.6 | 28.4 | 27.7 | top |  |
| 4 | Mortal King Legguards (278486) | 31.1 |  |  |  | 31.1 | 34.0 | 27.1 | 40.7 | 32.6 | 30.8 | 30.4 | top |  |
| 5 | Soulforge Legguards (226988) | 32.2 |  |  | 1.5 | 33.6 | 32.4 | 28.5 | 40.0 | 31.4 | 28.5 | 27.7 | top, guide |  |
| 6 | Justice Legguards (273916) | 30.8 |  |  | 2.2 | 33.0 | 37.8 | 26.7 | 39.3 | 30.5 | 27.2 | 26.2 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Legplates of Predatory Instinct (278411) | 31.9 |  |  |  | 31.9 | 39.1 | 26.3 | 38.1 | 30.3 | 29.2 | 28.3 | top |  |
| 8 | Azerothium Legplates (279265) | 26.7 |  |  |  | 26.7 | 28.2 | 23.5 | 37.2 | 29.0 | 26.3 | 25.5 | top, guide |  |
| 9 | Justice Leggings (280927) | 29.7 |  |  | 0.1 | 29.8 | 31.2 | 26.7 | 36.0 | 28.6 | 29.2 | 28.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Cloudkeeper Legplates (14554) | 24.3 | 1.7 |  |  | 26.0 | 27.6 | 23.1 | 36.0 | 28.6 | 25.6 | 24.8 | top |  |
| 11 | Outrider's Chain Leggings (22673) | 24.2 |  |  |  | 24.2 | 32.1 | 20.6 | 35.6 | 28.7 | 23.3 | 22.4 | top |  |
| 12 | Legplates of Vigilance (22328) | 30.8 |  |  |  | 30.8 | 32.2 | 24.2 | 35.3 | 27.4 | 20.1 | 19.4 | top, guide |  |
| 13 | Warmaster Legguards (12935) | 25.8 |  |  |  | 25.8 | 24.9 | 18.8 | 35.3 | 25.4 | 18.7 | 18.4 | top, guide |  |
| 14 | Outrider's Plate Legguards (22651) | 29.8 |  |  |  | 29.8 | 34.3 | 25.6 | 34.8 | 28.2 | 27.2 | 26.4 | top |  |
| 15 | Titanic Leggings (22385) | 25.9 |  |  |  | 25.9 | 34.7 | 21.4 | 27.0 | 23.6 | 21.4 | 20.8 | top |  |
| 16 | Justice Legplates (280933) | 27.0 |  |  | 0.6 | 27.6 | 28.7 | 24.7 | 34.1 | 26.3 | 26.9 | 26.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Prestor's Stride (278553) | 22.2 |  |  |  | 22.2 | 29.3 | 17.5 | 33.4 | 25.2 | 21.5 | 20.5 | top |  |
| 18 | Enriched Thorium Leggings (250596) | 27.4 |  |  |  | 27.4 | 26.0 | 23.7 | 33.2 | 26.0 | 22.0 | 21.5 | top, guide |  |
| 19 | Greatbear Legguards (278958) | 24.0 |  |  |  | 24.0 | 25.4 | 19.2 | 32.6 | 24.6 | 19.3 | 19.2 | top |  |
| 20 | Deathbone Legguards (14623) | 26.1 |  |  | 1.3 | 27.4 | 25.4 | 22.1 | 32.4 | 24.5 | 19.5 | 18.6 | top, guide |  |
| 21 | Legplates of Valor (16732) | 24.4 |  |  | 1.0 | 25.4 | 25.6 | 22.3 | 32.2 | 26.1 | 24.7 | 24.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Wraithplate Leggings (18690) | 22.6 |  |  |  | 22.6 | 22.5 | 18.6 | 32.1 | 23.9 | 20.4 | 19.9 | guide |  |
| 23 | Legplates of the Eternal Guardian (11927) | 26.3 |  |  |  | 26.3 | 24.1 | 20.7 | 31.7 | 22.7 | 14.1 | 13.7 | top, guide |  |
| 24 | Magically Fortified Legguards (284261) | 25.7 |  |  |  | 25.7 | 24.8 | 22.5 | 31.6 | 24.9 | 22.1 | 21.6 | top, guide |  |
| 28 | Undertow Legplates (278932) | 28.3 |  |  |  | 28.3 | 30.3 | 27.0 | 31.2 | 27.4 | 27.4 | 26.8 | top |  |
| 29 | Justice Leggings (273908) | 25.2 |  |  | 0.1 | 25.3 | 26.5 | 22.6 | 30.6 | 24.2 | 24.7 | 23.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 31 | Overgrowth Leggings (279516) | 24.1 |  |  |  | 24.1 | 30.0 | 20.2 | 30.2 | 23.6 | 23.5 | 22.8 | top |  |
| 32 | Enchanted Thorium Leggings (12619) | 25.1 |  |  |  | 25.1 | 23.7 | 21.3 | 29.8 | 23.3 | 19.6 | 19.1 | guide |  |
| 34 | Soulforge Legplates (226972) | 22.5 |  |  | 1.5 | 24.0 | 24.8 | 21.0 | 29.6 | 23.2 | 23.6 | 22.8 | top |  |
| 35 | Justice Legplates (273912) | 23.3 |  |  | 0.6 | 23.8 | 24.8 | 21.4 | 29.3 | 22.7 | 23.2 | 22.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 37 | Dreadspun Legwraps (278934) | 20.9 |  |  |  | 20.9 | 29.0 | 17.1 | 24.6 | 20.2 | 19.3 | 19.0 | top |  |
| 38 | Leggings of Ancient Council (278443) | 24.3 |  |  |  | 24.3 | 26.5 | 23.0 | 28.9 | 24.1 | 24.8 | 24.2 | top |  |
| 39 | Legplates of Mourning (278474) | 23.0 |  |  |  | 23.0 | 24.9 | 20.4 | 28.9 | 21.6 | 23.6 | 22.0 | top |  |
| 40 | Lightforge Legplates (16728) | 20.3 |  |  | 1.7 | 22.0 | 23.6 | 19.4 | 28.7 | 22.4 | 21.8 | 20.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Wildweave Pants (278389) | 19.3 |  |  |  | 19.3 | 28.2 | 15.3 | 23.7 | 18.7 | 18.3 | 17.8 | top |  |
| 53 | Soulforge Leggings (226980) | 19.5 |  |  | 1.5 | 20.9 | 21.5 | 18.4 | 26.3 | 20.0 | 20.4 | 19.6 | set partner |  |
| 55 | Blessed Plate Leggings (250591) | 18.9 |  |  | 2.6 | 21.5 | 21.6 | 19.7 | 26.3 | 21.5 | 21.2 | 20.8 | set partner |  |
| 62 | Beaststalker's Pants (16678) | 14.6 |  |  | 1.2 | 15.8 | 18.8 | 13.8 | 25.1 | 19.3 | 16.1 | 15.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Bloodmail Legguards (14612) | 15.8 |  |  | 1.6 | 17.3 | 19.1 | 14.7 | 24.3 | 18.5 | 17.5 | 16.8 | set partner |  |
| 69 | Krol'dok Warplate Legplates (287013) | 20.0 |  |  |  | 20.0 | 18.5 | 16.6 | 23.9 | 18.4 | 14.9 | 14.4 | guide: set not in the sim |  |
| 77 | Imperial Plate Leggings (12429) | 17.3 |  |  | 1.6 | 18.9 | 18.5 | 16.7 | 23.0 | 18.4 | 18.0 | 17.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 93 | Shadowcraft Pants (16709) | 11.5 |  |  | 0.9 | 12.4 | 15.1 | 11.1 | 21.4 | 16.2 | 13.0 | 12.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Kilt of Elements (16668) | 12.4 |  |  | 1.8 | 14.1 | 15.3 | 12.9 | 17.8 | 13.7 | 14.3 | 13.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Cadaverous Leggings (14638) | 11.9 |  |  | 1.7 | 13.6 | 13.8 | 11.2 | 17.4 | 13.3 | 12.0 | 11.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 136 | Magister's Leggings (16687) | 10.1 |  |  | 1.7 | 11.8 | 17.0 | 9.3 | 14.8 | 10.9 | 10.9 | 10.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Wildheart Kilt (16719) | 10.8 |  |  | 2.2 | 13.0 | 14.3 | 11.6 | 16.6 | 12.6 | 13.3 | 12.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Defias Enforcer's Legguards (276746) | 10.2 |  |  |  | 10.2 | 16.3 | 7.9 | 15.7 | 12.8 | 9.1 | 8.7 | unvalued: set not in the sim |  |
| 189 | Dreadmist Leggings (16699) | 8.9 |  |  | 1.7 | 10.5 | 12.0 | 9.5 | 14.2 | 10.3 | 11.1 | 10.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | The Postmaster's Trousers (13389) | 8.7 |  |  | 1.7 | 10.4 | 12.0 | 9.1 | 13.8 | 10.1 | 11.1 | 10.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 205 | Stormshroud Pants (15057) | 12.0 |  |  | 0.1 | 12.0 | 12.4 | 10.0 | 13.2 | 11.0 | 8.6 | 8.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 213 | Devout Skirt (16694) | 7.3 |  |  | 1.7 | 9.0 | 10.4 | 8.0 | 12.2 | 8.6 | 9.4 | 9.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (49 of 2208 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 25.3 |  |  | 2.2 | 27.5 | 28.0 | 23.1 | 34.2 | 26.3 | 25.0 | 24.5 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Dreadbound Sabatons (278974) | 27.5 |  |  |  | 27.5 | 27.3 | 25.2 | 32.4 | 27.0 | 23.6 | 23.2 | top |  |
| 3 | Monolith Sabatons (278439) | 28.0 |  |  |  | 28.0 | 30.4 | 22.1 | 31.9 | 25.4 | 19.7 | 19.2 | top |  |
| 4 | Justice Sabatons (273919) | 22.5 |  |  | 2.2 | 24.7 | 25.1 | 20.8 | 30.5 | 23.5 | 22.1 | 21.7 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Soulforge Sabatons (226991) | 20.7 |  |  | 1.5 | 22.1 | 21.9 | 18.9 | 27.9 | 21.2 | 20.4 | 19.7 | top, guide |  |
| 6 | Justice Greaves (280926) | 23.5 |  |  | 0.1 | 23.6 | 24.9 | 21.9 | 27.7 | 22.9 | 23.1 | 22.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Boots of Emerald Lightning (278444) | 18.8 |  |  |  | 18.8 | 26.6 | 14.3 | 27.7 | 20.9 | 17.7 | 16.8 | top |  |
| 8 | Depleted Thorium Sabatons (279263) | 22.1 |  |  |  | 22.1 | 22.7 | 20.5 | 27.4 | 22.4 | 22.0 | 21.6 | top, guide |  |
| 9 | Summitrider Footpads (278274) | 17.9 |  |  |  | 17.9 | 27.4 | 13.5 | 21.8 | 16.7 | 15.8 | 15.3 | top |  |
| 10 | Rootbreaker Boots (278214) | 19.3 |  |  |  | 19.3 | 20.5 | 17.2 | 26.8 | 21.2 | 18.9 | 18.3 | top |  |
| 11 | Broodweaver's Sabatons (279496) | 21.5 |  |  |  | 21.5 | 22.2 | 19.3 | 26.8 | 21.3 | 21.4 | 20.8 | top |  |
| 12 | Justice Treads (280932) | 21.4 |  |  | 0.6 | 21.9 | 23.5 | 20.3 | 26.4 | 20.9 | 22.0 | 21.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 13 | Earthshaker Sabatons (278961) | 20.2 |  |  |  | 20.2 | 21.2 | 16.8 | 25.8 | 19.7 | 20.0 | 20.0 | top |  |
| 14 | Direclaw Greaves (278459) | 22.9 |  |  |  | 22.9 | 24.5 | 22.0 | 25.4 | 22.4 | 22.3 | 21.8 | top |  |
| 15 | Ashleaf Treads (278409) | 20.9 |  |  |  | 20.9 | 25.2 | 16.0 | 24.5 | 18.9 | 14.7 | 14.4 | top |  |
| 16 | Shalehusk Boots (11787) | 18.6 |  |  |  | 18.6 | 17.3 | 13.6 | 24.5 | 17.6 | 13.4 | 13.1 | top |  |
| 17 | Pulsewalker Boots (278919) | 16.3 |  |  |  | 16.3 | 18.8 | 14.8 | 24.4 | 19.6 | 16.6 | 15.9 | top |  |
| 18 | Deathbone Sabatons (14621) | 19.4 |  |  | 1.3 | 20.7 | 19.2 | 16.6 | 24.2 | 18.3 | 14.6 | 13.9 | top, guide |  |
| 19 | Soulforge Warboots (226974) | 18.4 |  |  | 1.5 | 19.8 | 21.2 | 18.2 | 24.2 | 19.3 | 20.1 | 19.2 | top, guide |  |
| 20 | Grimy Metal Boots (18521) | 19.0 |  |  |  | 19.0 | 18.2 | 15.1 | 23.7 | 18.1 | 15.0 | 14.6 | top |  |
| 21 | Ribsteel Footguards (13259) | 17.0 |  |  |  | 17.0 | 17.7 | 14.9 | 23.6 | 18.3 | 16.7 | 16.2 | top |  |
| 22 | Boots of Valor (16734) | 17.2 |  |  | 1.0 | 18.2 | 18.1 | 15.8 | 23.6 | 18.4 | 16.7 | 16.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Warder's Sabatons (250563) | 20.1 |  |  |  | 20.1 | 19.0 | 17.4 | 23.5 | 18.9 | 14.9 | 14.6 | top, guide |  |
| 24 | Froststride Sabatons (278316) | 18.3 |  |  |  | 18.3 | 18.8 | 15.4 | 23.4 | 17.5 | 18.2 | 17.3 | top |  |
| 25 | Defiler's Plate Greaves (20208) | 16.5 |  |  | 0.5 | 17.1 | 18.0 | 15.1 | 23.3 | 18.5 | 16.6 | 16.1 | top |  |
| 26 | Stillwater Striders (278930) | 14.6 |  |  |  | 14.6 | 17.7 | 13.3 | 23.3 | 18.5 | 15.4 | 14.8 | top |  |
| 27 | Justice Greaves (273911) | 19.8 |  |  | 0.1 | 19.9 | 20.8 | 18.3 | 23.0 | 19.1 | 19.3 | 18.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 28 | Master Cannoneer Boots (13381) | 16.7 |  |  |  | 16.7 | 16.7 | 14.0 | 22.6 | 16.0 | 14.9 | 14.6 | guide |  |
| 29 | Fallen Grove Sabatons (278253) | 17.5 |  |  |  | 17.5 | 17.9 | 15.3 | 22.4 | 16.9 | 17.1 | 16.4 | top |  |
| 31 | Justice Treads (273915) | 18.1 |  |  | 0.6 | 18.6 | 20.0 | 17.3 | 22.2 | 17.6 | 18.7 | 17.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 35 | Sentinel's Sabatons (250562) | 18.6 |  |  |  | 18.6 | 17.2 | 15.5 | 21.6 | 16.9 | 12.9 | 12.5 | top |  |
| 37 | Sapphiron's Scale Boots (13070) | 15.7 |  |  |  | 15.7 | 16.4 | 13.8 | 21.3 | 16.7 | 15.3 | 14.8 | guide |  |
| 38 | Bloodmail Boots (14616) | 14.4 |  |  | 1.6 | 15.9 | 21.3 | 12.6 | 20.5 | 16.1 | 14.5 | 14.0 | top |  |
| 41 | Soulforge Treads (226983) | 15.0 |  |  | 1.5 | 16.5 | 17.4 | 14.8 | 20.7 | 15.6 | 16.2 | 15.4 | set partner |  |
| 45 | Lightforge Boots (16725) | 14.7 |  |  | 1.7 | 16.4 | 16.2 | 14.6 | 20.4 | 15.9 | 15.7 | 15.2 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Beaststalker's Boots (16675) | 11.5 |  |  | 1.2 | 12.7 | 14.6 | 11.1 | 20.2 | 15.8 | 13.1 | 12.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Entrenching Boots (22270) | 16.4 |  |  |  | 16.4 | 16.3 | 14.0 | 19.7 | 15.4 | 14.3 | 13.8 | guide |  |
| 72 | Shadowcraft Boots (16711) | 9.7 |  |  | 0.9 | 10.6 | 13.9 | 9.0 | 17.6 | 13.8 | 10.8 | 10.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Imperial Plate Boots (12426) | 12.7 |  |  | 1.6 | 14.2 | 14.0 | 12.7 | 17.2 | 13.8 | 13.6 | 13.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 81 | Blessed Plate Boots (250587) | 11.9 |  |  | 2.6 | 14.5 | 14.6 | 13.5 | 16.8 | 14.3 | 14.0 | 13.7 | set partner |  |
| 102 | Boots of Elements (16670) | 9.9 |  |  | 1.8 | 11.7 | 13.2 | 11.5 | 15.6 | 13.2 | 11.7 | 11.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Cadaverous Walkers (14641) | 9.3 |  |  | 1.7 | 10.9 | 11.0 | 9.6 | 14.1 | 10.8 | 10.9 | 10.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 159 | Dreadmist Sandals (16704) | 7.8 |  |  | 1.7 | 9.5 | 10.4 | 8.6 | 12.7 | 9.5 | 10.0 | 9.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | The Postmaster's Treads (13391) | 7.6 |  |  | 1.7 | 9.3 | 10.4 | 8.0 | 12.4 | 9.1 | 9.9 | 9.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 180 | Wildheart Boots (16715) | 6.4 |  |  | 2.2 | 8.5 | 9.3 | 7.6 | 11.1 | 8.2 | 8.6 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Defias Enforcer's Prowlers (287021) | 7.5 |  |  |  | 7.5 | 7.6 | 6.4 | 9.9 | 7.4 | 7.5 | 7.3 | unvalued: set not in the sim |  |
| 204 | Magister's Boots (16682) | 5.9 |  |  | 1.7 | 7.5 | 8.7 | 6.7 | 9.8 | 7.3 | 7.9 | 7.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Sandals (16691) | 5.0 |  |  | 1.7 | 6.7 | 7.5 | 5.9 | 8.9 | 6.3 | 6.9 | 6.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 237 | Stormcloth Boots (10039) | 5.1 |  |  |  | 5.1 | 5.5 | 4.8 | 6.9 | 5.4 | 5.5 | 5.4 | unvalued: set not in the sim |  |

## finger (43 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 10.3 |  |  |  | 10.3 | 19.0 | 7.5 | 13.7 | 11.6 | 8.3 | 8.1 | top |  |
| 2 | Gloomrunner's Ring (278426) | 10.8 |  |  |  | 10.8 | 18.6 | 7.6 | 15.6 | 12.1 | 9.3 | 9.0 | top |  |
| 3 | Signet of Darkhallow (278981) | 10.3 |  |  |  | 10.3 | 16.6 | 8.0 | 12.5 | 10.1 | 9.7 | 9.4 | top |  |
| 4 | Basaltus' Seal (278269) | 14.1 |  |  |  | 14.1 | 12.7 | 11.3 | 16.0 | 12.7 | 11.1 | 10.9 | top |  |
| 5 | The Uncertain Circle (278945) | 8.5 |  |  |  | 8.5 | 11.5 | 6.7 | 16.0 | 11.8 | 9.8 | 9.9 | top, current |  |
| 6 | Band of the Bound Wyrm (278395) | 9.7 |  |  |  | 9.7 | 15.9 | 7.7 | 11.0 | 9.5 | 8.4 | 8.3 | top |  |
| 7 | Purified Loop (278927) | 12.8 |  |  |  | 12.8 | 13.4 | 11.3 | 15.6 | 12.5 | 10.5 | 10.4 | top, current |  |
| 8 | Warden's Signet of Vigilance (275984) | 11.8 |  |  |  | 11.8 | 11.8 | 8.6 | 15.1 | 10.7 | 8.2 | 8.4 | top, guide |  |
| 9 | Nordrassil's Ward (279518) | 12.4 |  |  |  | 12.4 | 11.4 | 9.9 | 14.9 | 11.1 | 8.0 | 7.8 | top |  |
| 10 | Don Julio's Band (19325) | 9.2 |  |  |  | 9.2 | 14.1 | 7.4 | 9.7 | 8.3 | 7.8 | 7.6 | top, guide |  |
| 11 | Watcher's Signet of Vigilance (275980) | 11.1 |  |  |  | 11.1 | 11.1 | 8.0 | 14.0 | 10.0 | 7.4 | 7.6 | top |  |
| 12 | Cutthroat's Signet (272408) | 8.1 |  |  |  | 8.1 | 13.9 | 5.9 | 12.6 | 9.8 | 7.3 | 7.0 | top, guide |  |
| 13 | Ring of Last Light (278311) | 9.4 |  |  |  | 9.4 | 13.7 | 7.9 | 10.0 | 8.6 | 8.2 | 8.1 | top |  |
| 14 | Nighthunt Signet (278547) | 9.0 |  |  |  | 9.0 | 11.2 | 8.3 | 13.5 | 10.7 | 10.0 | 9.8 | top |  |
| 15 | Warden's Signet of Ferocity (275981) | 8.8 |  |  |  | 8.8 | 13.5 | 6.5 | 10.5 | 8.2 | 7.5 | 7.4 | top, guide |  |
| 16 | Rune Band of Wizardry (22339) | 8.2 |  |  |  | 8.2 | 12.9 | 6.5 | 9.4 | 7.8 | 7.2 | 7.2 | top, guide |  |
| 17 | Watcher's Signet of Ferocity (275976) | 8.0 |  |  |  | 8.0 | 12.7 | 5.8 | 9.5 | 7.5 | 6.7 | 6.6 | top |  |
| 18 | Tracker's Signet of Vigilance (275975) | 9.9 |  |  |  | 9.9 | 10.0 | 7.1 | 12.6 | 8.9 | 6.8 | 7.0 | top |  |
| 19 | Ring of Root and Star (278506) | 9.3 |  |  |  | 9.3 | 10.0 | 6.8 | 12.2 | 8.7 | 7.8 | 8.1 | top |  |
| 20 | Drakeclaw Band of Eluding (10795, suffix 1769) | 8.0 |  |  |  | 8.0 | 7.9 | 4.9 | 11.9 | 8.4 | 3.1 | 3.1 | top, guide |  |
| 21 | Tracker's Signet of Ferocity (275972) | 7.3 |  |  |  | 7.3 | 11.8 | 5.1 | 8.5 | 6.7 | 5.9 | 5.8 | top |  |
| 22 | Channeler's Ring (272406) | 6.3 |  |  |  | 6.3 | 11.5 | 4.2 | 7.0 | 5.6 | 5.3 | 5.1 | top |  |
| 23 | Warden's Signet of Brilliance (275982) | 9.8 |  |  |  | 9.8 | 11.2 | 10.0 | 11.5 | 10.2 | 10.5 | 10.4 | top, guide |  |
| 24 | Venomvessel Ring (280015) | 6.4 |  |  |  | 6.4 | 11.4 | 4.3 | 7.8 | 5.8 | 5.0 | 4.9 | top, guide |  |
| 25 | Initiate's Signet of Ferocity (275968) | 6.8 |  |  |  | 6.8 | 11.3 | 4.8 | 7.9 | 6.2 | 5.5 | 5.4 | top |  |
| 26 | Myrmidon's Signet (2246) | 7.0 |  |  |  | 7.0 | 8.0 | 6.0 | 11.0 | 8.2 | 7.5 | 7.3 | top |  |
| 28 | Ring of Awareness (272409) | 9.6 |  |  |  | 9.6 | 8.6 | 7.5 | 10.8 | 8.2 | 4.6 | 4.5 | top, guide |  |
| 29 | Ring of Feral Hunger (279512) | 8.1 |  |  |  | 8.1 | 9.5 | 7.4 | 10.7 | 8.3 | 8.9 | 8.7 | top |  |
| 30 | Ring of Violet Diamonds (278921) | 8.1 |  |  |  | 8.1 | 10.6 | 7.1 | 10.1 | 8.4 | 9.3 | 9.5 | top |  |
| 31 | Ezra's Seal of Authenticity (276396) | 8.0 |  |  |  | 8.0 | 7.7 | 5.8 | 10.5 | 7.4 | 5.0 | 5.0 | guide |  |
| 33 | Blackstone Ring (17713) | 5.8 |  |  |  | 5.8 | 10.3 | 4.0 | 6.4 | 5.3 | 4.4 | 4.3 | guide |  |
| 35 | Band of the Steadfast Hero (22331) | 8.6 |  |  |  | 8.6 | 7.8 | 6.7 | 10.1 | 7.5 | 4.8 | 4.7 | top, guide |  |
| 37 | Watcher's Signet of Brilliance (275977) | 8.4 |  |  |  | 8.4 | 9.6 | 8.6 | 9.6 | 8.7 | 8.9 | 8.9 | top |  |
| 40 | Band of the Better Half (284716) | 7.0 |  |  |  | 7.0 | 8.7 | 5.3 | 9.4 | 7.0 | 7.7 | 8.0 | top |  |
| 42 | Dragonslayer's Signet (18403) | 7.6 |  |  |  | 7.6 | 8.9 | 7.0 | 9.2 | 7.3 | 8.1 | 7.8 | top |  |
| 44 | Band of Flesh (13373) | 6.0 |  |  |  | 6.0 | 6.5 | 5.1 | 9.1 | 6.6 | 6.4 | 6.2 | guide |  |
| 46 | Naglering (11669) | 7.0 | 0.6 |  |  | 7.5 | 6.8 | 6.1 | 9.0 | 6.7 | 4.8 | 4.7 | guide |  |
| 50 | Don Mauricio's Band of Domination (22433) | 7.6 |  |  |  | 7.6 | 8.6 | 7.7 | 8.6 | 7.7 | 7.9 | 7.9 | top, guide |  |
| 57 | Ouroboros Ring (260216) | 6.0 |  |  |  | 6.0 | 6.1 | 5.1 | 8.1 | 5.9 | 6.1 | 5.9 | guide |  |
| 63 | Blood of the Martyr (17045) | 5.7 |  |  |  | 5.7 | 6.7 | 5.1 | 7.9 | 5.9 | 6.4 | 6.3 | guide |  |
| 66 | Tracker's Signet of Brilliance (275973) | 6.8 |  |  |  | 6.8 | 7.8 | 7.0 | 7.6 | 6.9 | 7.2 | 7.1 | top |  |
| 67 | The Postmaster's Seal (13392) | 4.6 |  |  | 1.7 | 6.2 | 7.2 | 6.3 | 7.8 | 6.5 | 6.7 | 6.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arena Grand Master (19024) | 3.7 | 8.3 |  |  | 12.0 | 11.6 | 9.8 | 13.9 | 11.7 | 9.1 | 9.2 | top, current |  |
| 2 | Defender's Grip Stabilizer (272440) | 8.8 | 4.2 |  |  | 12.9 | 11.2 | 10.6 | 12.8 | 10.9 | 5.6 | 5.5 | top, current |  |
| 3 | Vigilance Charm (18370) | 1.3 | 11.2 |  |  | 12.5 | 12.8 | 12.5 | 12.6 | 12.5 | 12.5 | 12.5 | top |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 7.4 |  |  |  | 7.4 | 6.7 | 3.0 | 11.3 | 6.9 | 1.7 | 1.8 | top, unvalued: unmodelled use |  |
| 5 | Onyxia Blood Talisman (18406) | 7.5 |  |  |  | 7.5 | 7.3 | 5.0 | 11.1 | 8.1 | 2.0 | 2.2 | top |  |
| 6 | Cannonball Runner (13382) | 1.7 | 6.8 |  |  | 8.5 | 10.7 | 7.7 | 8.4 | 8.2 | 7.8 | 7.8 | top |  |
| 7 | Seed of Eternity (278208) | 9.2 |  |  |  | 9.2 | 7.9 | 6.9 | 10.4 | 7.7 | 3.7 | 3.6 | top |  |
| 8 | Defiler's Talisman (20072) | 2.9 | 5.5 |  |  | 8.4 | 8.4 | 7.8 | 10.0 | 8.5 | 8.6 | 8.6 | top |  |
| 9 | The Lion Horn of Stormwind (14557) | 5.4 | 3.2 |  |  | 8.6 | 7.5 | 7.1 | 8.5 | 7.3 | 4.0 | 4.0 | top, guide |  |
| 10 | Left Tusk of Umbrinoth (278990) | 3.7 |  |  |  | 3.7 | 8.4 | 2.0 | 3.5 | 3.1 | 2.1 | 2.1 | top |  |
| 11 | Ankh of Life (1713) | 0.1 | 8.1 |  |  | 8.1 | 8.4 | 8.3 | 8.3 | 8.0 | 8.0 | 8.0 | top |  |
| 12 | Prism of Duality (278304) | 4.1 | -0.9 |  |  | 3.2 | 8.3 | 1.3 | 3.0 | 2.5 | 1.4 | 1.4 | top |  |
| 13 | Smolderweb's Eye (13213) | 3.5 |  |  |  | 3.5 | 7.8 | 2.0 | 3.5 | 3.0 | 2.0 | 2.0 | top, guide |  |
| 14 | Major Recombobulator (18637) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | top |  |
| 15 | Chained Essence of Eranikus (10455) | 0.0 | 7.3 |  |  | 7.3 | 7.3 | 7.3 | 7.3 | 7.3 | 7.3 | 7.3 | top |  |
| 16 | The Hanging Thread (278939) | 5.3 |  |  |  | 5.3 | 5.4 | 4.0 | 7.2 | 5.4 | 5.1 | 5.1 | top |  |
| 17 | Lifestone (833) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | top |  |
| 18 | Defiler's Talisman (21115) | 2.4 | 3.3 |  |  | 5.7 | 5.7 | 5.2 | 7.0 | 5.8 | 5.9 | 5.8 | top |  |
| 19 | Blackhand's Breadth (13965) | 2.7 | 3.5 |  |  | 6.2 | 6.7 | 6.5 | 5.6 | 5.9 | 6.1 | 6.0 | top |  |
| 20 | Mark of Tyranny (13966) | 3.7 | 1.0 |  |  | 4.7 | 4.3 | 2.5 | 6.6 | 4.4 | 1.8 | 1.9 | top, guide |  |
| 21 | Mark of Resolution (17759) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | top |  |
| 22 | Rune of the Guard Captain (19120) | 3.1 |  |  |  | 3.1 | 6.2 | 1.9 | 2.9 | 2.6 | 2.0 | 2.0 | top |  |
| 23 | Darkmoon Card: Heroism (19287) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | top |  |
| 24 | Lucky Shovelnose Tuft (280060) | 1.5 | 4.1 |  |  | 5.6 | 6.1 | 5.7 | 5.8 | 5.4 | 5.4 | 5.4 | top |  |
| 25 | Behemoth Bones (280065) | 1.7 | 3.8 |  |  | 5.5 | 5.8 | 5.4 | 5.4 | 5.4 | 5.3 | 5.3 | top |  |
| 26 | Weakness Analyzer (272438) | 4.0 | 0.9 |  |  | 4.9 | 5.7 | 5.4 | 5.5 | 5.5 | 5.4 | 5.5 | top |  |
| 27 | Smotts' Compass (4130) | 3.7 |  |  |  | 3.7 | 3.4 | 1.5 | 5.6 | 3.5 | 0.8 | 0.9 | guide |  |
| 28 | Frostwolf Insignia Rank 3 (17906) | 3.7 |  |  |  | 3.7 | 3.4 | 1.5 | 5.6 | 3.5 | 0.8 | 0.9 | top, unvalued: unmodelled use |  |
| 29 | Frostwolf Insignia Rank 4 (17907) | 3.7 |  |  |  | 3.7 | 3.4 | 1.5 | 5.6 | 3.5 | 0.8 | 0.9 | unvalued: unmodelled use |  |
| 30 | Frostwolf Insignia Rank 5 (17908) | 3.7 |  |  |  | 3.7 | 3.4 | 1.5 | 5.6 | 3.5 | 0.8 | 0.9 | unvalued: unmodelled use |  |
| 31 | Infernal Lasso (219345) | 1.8 | 3.1 |  |  | 4.8 | 5.2 | 5.0 | 5.1 | 5.1 | 5.0 | 5.1 | top |  |
| 32 | Shen'dralar Relic (277559) | 3.2 |  |  |  | 3.2 | 3.1 | 2.4 | 4.9 | 3.2 | 3.2 | 3.2 | guide |  |
| 33 | Adaptive Combat Assistant (272437) | 2.0 | 1.8 |  |  | 3.8 | 4.9 | 2.7 | 4.8 | 3.8 | 4.3 | 4.7 | top, guide |  |
| 40 | Briarwood Reed (12930) | 3.3 |  |  |  | 3.3 | 4.0 | 3.7 | 3.8 | 3.8 | 3.7 | 3.8 | guide |  |
| 42 | Force of Will (11810) | 2.7 | 1.1 |  |  | 3.8 | 3.3 | 3.1 | 3.8 | 3.2 | 1.6 | 1.5 | guide |  |
| 45 | Guardian Talisman (1490) | 2.2 |  |  |  | 2.2 | 2.2 | 1.8 | 3.4 | 2.2 | 2.4 | 2.3 | guide |  |
| 47 | Smoking Heart of the Mountain (11811) | 0.8 | 1.8 |  |  | 2.6 | 2.6 | 2.4 | 3.1 | 2.8 | 2.5 | 2.6 | guide |  |
| 49 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | guide |  |
| 50 | Heart of Wyrmthalak (22321) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | 2.8 | 2.7 | 2.7 | guide |  |
| 52 | Ultra-Flash Shadow Reflector (18639) | 1.8 |  |  |  | 1.8 | 1.5 | 0.8 | 2.6 | 2.0 | 1.4 | 1.5 | unvalued: unmodelled use |  |
| 83 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.4 | 0.4 | 0.6 | 0.4 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 86 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (37 of 666 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blade of Necromancy (22332) | 15.9 |  |  |  | 15.9 | 19.2 | 17.9 | 18.3 | 18.3 | 17.9 | 18.4 | top, current | yes |
| 2 | Hand of Edward the Odd (2243) | 20.7 |  | -8.6 |  | 12.2 | 17.1 | 14.1 | 15.9 | 14.7 | 14.9 | 15.2 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 16.2 | 0.4 |  | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 13.4 |  | -10.8 |  | 2.7 | 5.2 | 3.8 | 5.5 | 4.4 | 4.2 | 4.5 | top, guide |  |
| 4 | Dimensional Blade of the Sorcerer (15219, suffix 990629) | 13.4 |  | -10.8 |  | 2.7 | 5.4 | 3.4 | 5.6 | 4.2 | 4.4 | 4.6 | top |  |
| 5 | Hanzo Sword (8190) | 0.0 | 1.2 | 1.1 |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 11.2 |  | -13.9 |  | -2.6 | -0.5 | -1.7 | -0.2 | -1.2 | -1.3 | -1.1 | top |  |
| 6 | Rune Sword of the Sorcerer (15216, suffix 990613) | 11.1 |  | -13.9 |  | -2.7 | -0.4 | -2.1 | -0.3 | -1.4 | -1.3 | -1.1 | top |  |
| 7 | Eluvi'tor (284042) | 0.0 |  | -1.0 |  | -0.9 | -0.8 | -0.9 | -0.8 | -1.0 | -1.0 | -1.0 | top |  |
| 8 | Swiftstrike Cudgel (11964) | 3.7 |  | -9.7 |  | -6.0 | -2.0 | -7.3 | -4.8 | -5.6 | -7.0 | -7.1 | top |  |
| 9 | The Jaw Breaker (22322) | 3.0 |  | -7.3 |  | -4.3 | -3.8 | -4.0 | -4.9 | -4.6 | -4.4 | -4.5 | top |  |
| 10 | Masterwork Stormhammer (12794) | 0.0 | 4.0 | -8.1 |  | -4.1 | -4.1 | -4.1 | -4.1 | -4.1 | -4.1 | -4.1 | top |  |
| 11 | Bone Slicing Hatchet (18737) | 3.8 |  | -12.2 |  | -8.4 | -7.0 | -8.9 | -4.4 | -6.3 | -7.9 | -8.1 | top |  |
| 12 | Amalgamation Splitter (280207) | 4.9 | 9.7 | -23.9 |  | -9.3 | -7.8 | -10.0 | -4.5 | -6.9 | -8.6 | -8.8 | top |  |
| 13 | Grave Scepter (15863) | 10.7 |  | -18.6 |  | -7.9 | -5.4 | -7.0 | -5.9 | -6.7 | -6.5 | -6.4 | top, guide |  |
| 14 | Soul Breaker (13408) | 0.0 | 4.8 | -10.8 |  | -6.0 | -6.0 | -6.0 | -6.0 | -6.0 | -6.0 | -6.0 | top |  |
| 15 | Silent Fang (13953) | 0.0 |  | -8.5 |  | -8.5 | -8.5 | -8.5 | -8.5 | -8.5 | -8.5 | -8.5 | top, unvalued: unmodelled chance on hit |  |
| 16 | Riftbite (278665) | 0.0 |  | -11.6 |  | -11.6 | -11.6 | -11.6 | -11.6 | -11.6 | -11.6 | -11.6 | top |  |
| 17 | Mirah's Song (15806) | 3.0 |  | -17.9 |  | -15.0 | -13.8 | -15.2 | -12.6 | -13.5 | -14.7 | -14.8 | top |  |
| 18 | Quel'Serrar (18348) | 3.2 | 6.7 | -24.8 |  | -15.0 | -15.0 | -15.6 | -13.3 | -14.9 | -14.8 | -14.8 | top |  |
| 19 | Talon of Tor'Rel (280012) | 2.0 |  | -17.8 |  | -15.8 | -15.6 | -16.0 | -15.1 | -15.8 | -15.7 | -15.8 | top |  |
| 20 | Beastbreaker (278222) | 2.6 |  | -18.8 |  | -16.2 | -16.0 | -16.5 | -15.3 | -16.2 | -16.1 | -16.2 | top |  |
| 24 | Fist of Stone (17733) | 2.7 |  | -23.7 |  | -21.0 | -20.8 | -21.4 | -19.4 | -20.9 | -20.8 | -20.8 | unvalued: unmodelled chance on hit |  |
| 31 | Fist of Stone (17943) | 0.8 |  | -24.9 |  | -24.1 | -24.2 | -24.2 | -24.0 | -24.2 | -24.2 | -24.2 | unvalued: unmodelled chance on hit |  |
| 34 | Iceblade Hacker (13952) | 0.0 | 32.2 | -58.1 |  | -25.8 | -25.8 | -25.8 | -25.8 | -25.8 | -25.8 | -25.8 | guide |  |
| 42 | Greenhammer (279261) | 7.9 |  | -44.7 |  | -36.8 | -31.7 | -39.1 | -33.4 | -36.0 | -37.8 | -38.0 | guide |  |
| 44 | Fist of the Damned (10804) | 1.3 |  | -33.2 |  | -31.8 | -32.1 | -32.2 | -31.8 | -32.1 | -33.0 | -33.0 | unvalued: unmodelled chance on hit |  |
| 47 | Hammer of the Fallen Thane (227935) | 16.9 |  | -55.6 |  | -38.7 | -34.8 | -37.4 | -35.3 | -36.7 | -36.2 | -36.2 | guide: unmodelled chance on hit |  |
| 49 | Jang'thraze the Protector (9380) | 0.0 |  | -35.4 |  | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | unvalued: unmodelled use, chance on hit |  |
| 50 | Jang'thraze the Protector (11086) | 0.0 |  | -35.4 |  | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | -35.4 | unvalued: unmodelled use, chance on hit |  |
| 62 | Mastersmith's Hammer (18048) | 20.8 |  | -67.4 |  | -46.6 | -39.1 | -46.7 | -43.2 | -44.8 | -45.9 | -45.6 | guide |  |
| 63 | Ironwood Blade (279259) | 7.4 |  | -51.3 |  | -43.9 | -39.4 | -46.1 | -42.5 | -44.5 | -45.2 | -45.3 | guide |  |
| 81 | Elderwild Construction Hammer (281586) | 17.6 |  | -68.6 |  | -51.0 | -47.3 | -49.9 | -47.1 | -48.9 | -48.7 | -48.5 | guide |  |
| 83 | Arbiter's Blade (11784) | 17.9 |  | -72.4 |  | -54.5 | -48.5 | -54.6 | -51.4 | -53.0 | -53.6 | -53.4 | guide |  |
| 135 | Serenity (12781) | 0.0 |  | -73.5 |  | -73.5 | -73.5 | -73.5 | -73.5 | -73.5 | -73.5 | -73.5 | unvalued: unmodelled chance on hit |  |
| 147 | Mass of McGowan (13006) | 3.8 |  | -82.8 |  | -79.0 | -78.7 | -79.5 | -77.7 | -79.0 | -78.9 | -78.9 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -86.2 |  | -86.2 | -86.2 | -86.2 | -86.2 | -86.2 | -86.2 | -86.2 | unvalued: unmodelled chance on hit |  |

## offhand (54 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 77.0 |  |  |  | 77.0 | 76.3 | 66.3 | 88.2 | 72.6 | 71.0 | 68.5 | top, top shield, current | yes |
| 2 | Barrow Bastion (278992) | 73.1 |  |  |  | 73.1 | 66.2 | 61.2 | 85.4 | 68.2 | 62.0 | 59.8 | top, top shield |  |
| 3 | Bulwark of Lost Seasons (278216) | 74.6 |  |  |  | 74.6 | 67.2 | 64.0 | 85.0 | 69.2 | 64.8 | 62.4 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 69.8 |  |  |  | 69.8 | 64.8 | 61.5 | 79.8 | 65.9 | 65.1 | 62.8 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 66.2 |  |  |  | 66.2 | 59.8 | 57.0 | 75.6 | 62.0 | 61.8 | 59.6 | top, top shield, guide |  |
| 6 | Bloodfur Bulwark (280063) | 59.6 |  |  |  | 59.6 | 55.0 | 50.5 | 71.1 | 55.6 | 53.3 | 51.5 | top, top shield, guide |  |
| 7 | Barrier Shield (18499) | 60.6 |  |  |  | 60.6 | 55.5 | 51.3 | 70.9 | 56.2 | 53.9 | 52.2 | top, top shield, guide |  |
| 8 | Draconian Deflector (12602) | 62.4 |  |  |  | 62.4 | 55.9 | 53.3 | 70.4 | 57.5 | 52.4 | 50.4 | top, top shield, guide |  |
| 9 | Intricately Runed Shield (18696) | 61.6 |  |  |  | 61.6 | 55.9 | 53.4 | 69.9 | 57.9 | 57.6 | 55.6 | top, top shield, guide |  |
| 10 | Masterwork Shield of Blocking (10271, suffix 1678) | 56.0 |  |  |  | 56.0 | 53.2 | 46.7 | 69.1 | 51.7 | 47.1 | 45.7 | top |  |
| 11 | Hyperion Shield of Blocking (10367, suffix 1678) | 56.0 |  |  |  | 56.0 | 53.2 | 46.7 | 69.1 | 51.7 | 47.1 | 45.7 | top |  |
| 12 | Exalted Shield of Blocking (14982, suffix 1678) | 56.0 |  |  |  | 56.0 | 53.2 | 46.7 | 69.1 | 51.7 | 47.1 | 45.7 | top, top shield |  |
| 12 | Exalted Shield of the Defender (14982, suffix 990423) | 56.7 |  |  |  | 56.7 | 51.7 | 49.1 | 65.1 | 53.2 | 50.8 | 49.0 | top |  |
| 13 | Draconian Aegis of the Legion (22336) | 59.6 |  |  |  | 59.6 | 55.3 | 52.8 | 68.3 | 56.9 | 55.8 | 54.0 | top, top shield, guide |  |
| 14 | Mercurial Guard of Blocking (10158, suffix 1678) | 55.1 |  |  |  | 55.1 | 52.4 | 46.0 | 68.2 | 51.0 | 46.3 | 45.0 | top |  |
| 15 | Darrowshire Strongguard (14002) | 59.5 |  |  |  | 59.5 | 53.8 | 51.3 | 68.0 | 55.4 | 52.4 | 50.5 | top, top shield, guide |  |
| 16 | Skullflame Shield (1168) | 57.0 | 2.6 |  |  | 59.6 | 54.1 | 51.8 | 67.5 | 56.2 | 54.7 | 52.7 | top, top shield, guide |  |
| 17 | Avalanchion's Stony Hide (18673) | 58.1 |  |  |  | 58.1 | 52.8 | 50.1 | 67.1 | 54.7 | 54.2 | 52.3 | top, top shield |  |
| 18 | Sacred Protector (16998) | 57.4 |  |  |  | 57.4 | 52.7 | 49.2 | 66.9 | 53.8 | 53.5 | 51.3 | top, guide |  |
| 19 | Raptorscale Bulwark (280014) | 57.1 |  |  |  | 57.1 | 52.8 | 49.4 | 66.8 | 54.7 | 52.0 | 50.2 | top |  |
| 20 | Antique Bulwark (281637) | 58.3 |  |  |  | 58.3 | 52.5 | 49.8 | 66.6 | 54.0 | 49.9 | 48.0 | top |  |
| 21 | Observer's Shield (18485) | 58.2 |  |  |  | 58.2 | 58.0 | 48.7 | 66.5 | 53.9 | 52.8 | 50.6 | top, top shield, guide |  |
| 22 | Rattlecage Buckler (14528) | 57.3 |  |  |  | 57.3 | 52.8 | 49.2 | 66.3 | 53.8 | 53.3 | 51.2 | top |  |
| 24 | Plague Defiled Buckler (276456) | 56.6 |  |  |  | 56.6 | 52.3 | 49.9 | 65.2 | 53.9 | 52.8 | 51.1 | top |  |
| 25 | Petrified Bark Shield (18352) | 57.9 |  |  |  | 57.9 | 52.0 | 50.1 | 65.1 | 54.1 | 53.6 | 51.8 | top |  |
| 29 | Dreadguard's Protector (18756) | 56.7 |  |  |  | 56.7 | 52.0 | 49.4 | 64.5 | 53.3 | 52.3 | 50.4 | top |  |
| 30 | Argent Defender (13243) | 55.7 |  |  |  | 55.7 | 50.7 | 48.3 | 64.3 | 52.4 | 51.6 | 49.6 | guide |  |
| 31 | Rhombeard Protector (13205) | 55.8 |  |  |  | 55.8 | 52.0 | 48.6 | 63.9 | 52.4 | 52.0 | 49.9 | top |  |
| 36 | Garrett Family Crest (13083) | 54.4 |  |  |  | 54.4 | 50.3 | 47.4 | 63.2 | 51.5 | 50.1 | 48.0 | guide |  |
| 60 | Blackskull Shield (1169) | 49.2 |  |  |  | 49.2 | 45.8 | 42.0 | 57.0 | 46.3 | 45.9 | 44.5 | guide |  |
| 92 | Despair's End (278405) | 6.9 |  |  |  | 6.9 | 8.0 | 5.8 | 9.9 | 7.0 | 7.8 | 7.5 | top held |  |
| 93 | Tome of the Darkspear Prophecy (272087) | 6.3 |  |  |  | 6.3 | 7.1 | 5.4 | 9.2 | 6.5 | 7.0 | 6.9 | top held |  |
| 94 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 4.8 |  |  |  | 4.8 | 6.0 | 4.1 | 9.1 | 6.7 | 5.4 | 5.2 | top held |  |
| 95 | Master's Rod of the Monkey (15942, suffix 614) | 4.8 |  |  |  | 4.8 | 6.0 | 4.1 | 9.1 | 6.7 | 5.4 | 5.2 | top held |  |
| 96 | Eternal Rod of Magic (15989, suffix 990400) | 4.2 |  |  |  | 4.2 | 5.1 | 4.7 | 4.8 | 4.8 | 4.7 | 4.8 | top held |  |
| 96 | Eternal Rod of the Monkey (15989, suffix 614) | 4.8 |  |  |  | 4.8 | 6.0 | 4.1 | 9.1 | 6.7 | 5.4 | 5.2 | top held |  |
| 97 | Tome of Knowledge (13385) | 5.1 |  |  |  | 5.1 | 6.5 | 4.1 | 8.6 | 6.2 | 5.6 | 5.4 | top held |  |
| 98 | Skull of Burning Shadows (13524) | 4.3 |  |  |  | 4.3 | 8.4 | 2.2 | 4.5 | 3.9 | 2.6 | 2.6 | top held |  |
| 99 | Tome of the Lost (22253) | 6.4 |  |  |  | 6.4 | 7.5 | 6.1 | 8.3 | 6.8 | 7.2 | 7.1 | top held |  |
| 100 | Elegant Scepter of the Monkey (15940, suffix 611) | 4.4 |  |  |  | 4.4 | 5.5 | 3.7 | 8.3 | 6.1 | 4.9 | 4.8 | top held |  |
| 101 | Bonecaster's Star of the Monkey (15986, suffix 611) | 4.4 |  |  |  | 4.4 | 5.5 | 3.7 | 8.3 | 6.1 | 4.9 | 4.8 | top held |  |
| 102 | Astral Orb of the Monkey (15987, suffix 611) | 4.4 |  |  |  | 4.4 | 5.5 | 3.7 | 8.3 | 6.1 | 4.9 | 4.8 | top held |  |
| 104 | Scepter of Interminable Focus (22329) | 4.9 |  |  |  | 4.9 | 8.0 | 4.1 | 4.7 | 4.0 | 4.2 | 3.9 | top held |  |
| 105 | Faintly Glowing Orb (279912) | 5.6 |  |  |  | 5.6 | 6.3 | 5.4 | 7.8 | 6.0 | 6.1 | 6.1 | top held |  |
| 106 | Brightly Glowing Stone (18523) | 5.6 |  |  |  | 5.6 | 6.1 | 5.2 | 7.8 | 6.0 | 6.2 | 6.2 | top held |  |
| 107 | Therazane's Touch (19315) | 6.4 |  |  |  | 6.4 | 7.7 | 7.2 | 7.4 | 7.4 | 7.2 | 7.4 | top held |  |
| 114 | Lei of the Lifegiver (19312) | 5.6 |  |  |  | 5.6 | 7.0 | 5.9 | 7.4 | 5.8 | 6.7 | 6.4 | top held |  |
| 115 | Tome of the Darkspear Prophecy (272088) | 4.9 |  |  |  | 4.9 | 5.4 | 4.1 | 7.2 | 5.0 | 5.4 | 5.3 | top held |  |
| 116 | Cloud Stone (17737) | 3.5 |  |  |  | 3.5 | 7.1 | 1.7 | 3.8 | 2.5 | 2.5 | 2.2 | top held |  |
| 120 | Obsidian Bauble (18316) | 5.2 |  |  |  | 5.2 | 6.5 | 5.3 | 5.8 | 5.3 | 5.8 | 5.7 | top held |  |
| 123 | Spirit of Aquementas (11904) | 4.6 |  |  |  | 4.6 | 5.6 | 5.2 | 5.3 | 5.3 | 5.2 | 5.4 | top held |  |
| 134 | Furbolg Medicine Pouch (16768) | 2.4 |  |  |  | 2.4 | 2.5 | 2.0 | 3.7 | 2.5 | 2.6 | 2.6 | unvalued: unmodelled use |  |
| 147 | Testament of Hope (13315) | 1.3 |  |  |  | 1.3 | 1.7 | 1.6 | 1.6 | 1.5 | 1.5 | 1.5 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -2.6 |  |  |  | -2.6 | -3.6 | -2.3 | -5.9 | -5.3 | -3.1 | -3.0 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 6.9 |  |  |  | 6.9 | 5.6 | 5.5 | 6.8 | 6.1 | 7.0 | 6.9 | top, current | yes |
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

