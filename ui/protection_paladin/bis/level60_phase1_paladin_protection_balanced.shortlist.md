# Shortlist: paladin_protection_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5210b36f5979a7f8fc7b`, in 6m36s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.6% (below 8% hit), Defense 404.0 (below 440 Defense), miss+dodge+parry+block 60.7% (below uncrushable).

Final set: hit 7.6% (below 8% hit), Defense 409.0 (below 440 Defense), miss+dodge+parry+block 60.3% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 4.0837, Parry 4.0034, Crit 2.4589, Block 2.4157, Hit 2.3550, MeleeHaste 2.1659
- below 8% hit: Hit 7.7009, Dodge 3.9838, Parry 3.8070, Block 3.4712, Crit 3.1430, MeleeHaste 2.3548
- above 8% hit: Dodge 5.5670, Parry 4.9284, Block 3.0152, Crit 2.7042, Expertise 2.0173, MeleeHaste 1.8190
- below 440 Defense: Dodge 5.4095, Parry 5.4061, Expertise 4.0753, Hit 3.8946, Crit 3.1512, Block 2.2867
- above 440 Defense: Dodge 4.4761, Parry 4.1217, Hit 3.2979, Expertise 2.9069, Crit 2.9015, MeleeHaste 1.8294
- below uncrushable: Crit 2.7404, Hit 2.3410, Dodge 1.7002, Expertise 1.4064, Parry 1.3546, MeleeHaste 0.9171
- above uncrushable: Crit 2.8338, Hit 2.2824, Dodge 1.9721, Parry 1.4205, Expertise 1.1351, MeleeHaste 0.8027

## head (48 of 2530 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 35.8 |  |  | 2.2 | 38.0 | 43.4 | 42.5 | 43.8 | 41.7 | 31.6 | 31.2 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Vanguard Greathelm (279490) | 33.3 |  |  |  | 33.3 | 36.4 | 36.7 | 40.1 | 38.7 | 32.9 | 32.4 | top |  |
| 3 | Stalwart Helm (250599) | 25.6 |  |  |  | 25.6 | 39.6 | 25.5 | 32.0 | 30.8 | 27.1 | 26.9 | top, guide |  |
| 4 | Helm of the Unbreakable (278315) | 29.6 |  |  |  | 29.6 | 32.4 | 33.0 | 39.1 | 35.8 | 28.4 | 27.5 | top |  |
| 5 | Crown of the Crescent Hunt (278302) | 25.7 |  |  |  | 25.7 | 35.4 | 27.5 | 36.5 | 31.2 | 25.1 | 24.8 | top |  |
| 6 | Lionheart Helm (12640) | 22.7 |  |  |  | 22.7 | 36.4 | 22.3 | 29.2 | 27.3 | 24.1 | 24.0 | top, guide |  |
| 7 | Judgement Crown (16955) | 30.0 |  |  |  | 30.0 | 34.9 | 32.7 | 35.1 | 35.2 | 31.0 | 30.6 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 8 | Helm of the Empty Vessel (278432) | 27.0 |  |  |  | 27.0 | 31.1 | 29.5 | 34.5 | 32.5 | 27.9 | 27.0 | top |  |
| 9 | Starsong Circlet (278457) | 21.6 |  |  |  | 21.6 | 33.5 | 21.2 | 27.1 | 25.7 | 22.2 | 22.0 | top |  |
| 10 | Soulforge Faceguard (226989) | 26.6 |  |  | 1.5 | 28.1 | 30.6 | 30.6 | 33.5 | 32.4 | 27.9 | 27.4 | top, guide |  |
| 11 | Hood of Fractured Halls (278972) | 21.1 |  |  |  | 21.1 | 33.0 | 21.6 | 30.3 | 26.4 | 21.2 | 20.9 | top |  |
| 12 | Greathelm of the Colossus (278258) | 24.7 |  |  |  | 24.7 | 32.4 | 25.7 | 30.9 | 29.4 | 27.0 | 26.5 | top |  |
| 13 | Thaloruun, Crown of the Wild King (278488) | 22.0 |  |  |  | 22.0 | 26.2 | 25.1 | 32.0 | 27.5 | 22.9 | 22.6 | top |  |
| 14 | Justice Crown (280930) | 26.3 |  |  | 0.8 | 27.1 | 31.1 | 29.5 | 31.8 | 31.3 | 28.0 | 27.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 15 | Helm of the Executioner (22411) | 22.2 |  |  |  | 22.2 | 31.7 | 22.2 | 28.3 | 26.5 | 24.0 | 23.5 | top, guide |  |
| 16 | Enriched Thorium Helm (250597) | 26.1 |  |  |  | 26.1 | 28.3 | 29.1 | 31.5 | 30.4 | 25.1 | 24.8 | top, guide |  |
| 17 | Helm of the Murkwatch (278417) | 22.2 |  |  |  | 22.2 | 31.1 | 22.4 | 27.7 | 26.0 | 22.9 | 22.5 | top |  |
| 18 | Mask of the Dreadmother (278936) | 22.9 |  |  |  | 22.9 | 25.0 | 26.4 | 30.8 | 27.6 | 20.6 | 20.4 | top |  |
| 19 | Roostkeeper's Visage (278273) | 22.8 |  |  |  | 22.8 | 25.0 | 26.1 | 30.8 | 28.1 | 20.4 | 19.9 | top |  |
| 20 | Soulforge Greathelm (226976) | 24.1 |  |  | 1.5 | 25.7 | 29.7 | 28.0 | 30.3 | 29.9 | 26.9 | 26.5 | top |  |
| 21 | Crown of Vigilance (278451) | 25.6 |  |  |  | 25.6 | 29.3 | 27.6 | 30.1 | 29.4 | 26.0 | 25.5 | top |  |
| 22 | Outlaw's Collar (279253) | 21.8 |  |  |  | 21.8 | 24.1 | 24.5 | 30.0 | 26.1 | 23.1 | 23.0 | top |  |
| 23 | Mask of Festering Madness (278237) | 20.3 |  |  |  | 20.3 | 28.6 | 21.4 | 29.3 | 25.0 | 20.2 | 20.0 | top |  |
| 24 | Enchanted Thorium Helm (12620) | 23.8 |  |  |  | 23.8 | 25.3 | 26.6 | 29.2 | 27.7 | 22.3 | 22.0 | top, guide |  |
| 26 | Helm of Valor (16731) | 22.3 |  |  | 0.7 | 23.0 | 24.9 | 25.3 | 28.9 | 26.8 | 24.7 | 24.4 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Mask of the Unforgiven (13404) | 16.8 |  |  |  | 16.8 | 28.6 | 16.3 | 23.1 | 20.8 | 15.6 | 15.4 | top |  |
| 29 | Justice Headpiece (280936) | 23.8 |  |  | 0.4 | 24.3 | 26.9 | 26.1 | 28.3 | 26.8 | 24.6 | 24.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 30 | Helm of Awareness (18313) | 22.8 |  |  |  | 22.8 | 23.3 | 26.9 | 28.1 | 25.5 | 19.2 | 19.5 | top |  |
| 31 | The Black Helm (276071) | 22.8 |  |  |  | 22.8 | 24.4 | 25.5 | 28.0 | 26.7 | 21.8 | 21.4 | top, guide |  |
| 32 | Crown of the Blackmaw (278960) | 23.0 |  |  |  | 23.0 | 25.5 | 25.1 | 27.9 | 26.8 | 25.3 | 25.0 | top |  |
| 35 | Soulforge Crown (226981) | 21.5 |  |  | 1.5 | 23.1 | 25.9 | 24.6 | 26.9 | 25.4 | 23.6 | 23.3 | top |  |
| 36 | Lightforge Helm (16727) | 20.4 |  |  | 1.5 | 21.9 | 25.0 | 24.5 | 26.9 | 26.0 | 22.7 | 22.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Hyperion Helm of the Defender (10388, suffix 990598) | 22.0 |  |  |  | 22.0 | 23.4 | 24.6 | 26.7 | 25.5 | 20.6 | 20.3 | guide |  |
| 40 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 21.0 |  |  |  | 21.0 | 22.1 | 23.6 | 25.6 | 24.1 | 19.3 | 19.0 | guide |  |
| 41 | Beaststalker's Cap (16677) | 18.2 |  |  | 0.9 | 19.1 | 21.2 | 21.3 | 25.5 | 22.1 | 18.8 | 18.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Grand Crusader's Helm (18718) | 21.4 |  |  |  | 21.4 | 24.1 | 23.4 | 25.3 | 24.9 | 23.0 | 22.9 | guide |  |
| 58 | Blessed Plate Helm (250593) | 17.4 |  |  | 2.1 | 19.6 | 21.9 | 21.2 | 22.6 | 22.3 | 21.0 | 20.8 | set partner |  |
| 64 | Shadowcraft Cap (16707) | 15.0 |  |  | 0.8 | 15.8 | 17.3 | 17.8 | 22.0 | 18.1 | 16.1 | 16.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Imperial Plate Helm (12427) | 15.7 |  |  | 1.5 | 17.3 | 18.7 | 18.7 | 20.5 | 19.8 | 18.8 | 18.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 96 | Coif of Elements (16667) | 14.3 |  |  | 1.5 | 15.9 | 18.3 | 16.9 | 18.4 | 17.6 | 15.7 | 15.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Defias Enforcer's Mask (287019) | 11.3 |  |  |  | 11.3 | 12.3 | 12.1 | 15.7 | 13.9 | 11.9 | 11.4 | unvalued: set not in the sim |  |
| 143 | Dreadmist Mask (16698) | 10.1 |  |  | 1.5 | 11.6 | 13.6 | 12.3 | 13.6 | 12.9 | 11.2 | 11.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | The Postmaster's Band (13390) | 9.0 |  |  | 1.6 | 10.6 | 12.7 | 11.2 | 12.2 | 11.8 | 9.9 | 9.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 156 | Wildheart Cowl (16720) | 8.6 |  |  | 2.0 | 10.5 | 12.2 | 11.0 | 12.1 | 11.0 | 10.0 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Magister's Crown (16686) | 8.5 |  |  | 1.5 | 10.0 | 12.1 | 10.5 | 11.4 | 11.6 | 9.1 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Devout Crown (16693) | 8.1 |  |  | 1.5 | 9.6 | 11.2 | 10.0 | 11.1 | 10.2 | 8.8 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Cowl (20408) | 1.3 |  |  |  | 1.3 | 1.3 | 1.4 | 1.4 | 1.4 | 1.3 | 1.3 | unvalued: set not in the sim |  |
| 230 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 10.4 |  |  |  | 10.4 | 19.6 | 9.8 | 16.2 | 13.4 | 10.5 | 10.4 | top |  |
| 2 | Locket of Forbidden Love (279498) | 11.2 |  |  |  | 11.2 | 13.3 | 12.7 | 17.4 | 14.3 | 11.4 | 11.3 | top, current |  |
| 3 | Oath of Elune (278538) | 12.8 |  |  |  | 12.8 | 13.2 | 15.5 | 16.8 | 15.0 | 9.5 | 9.7 | top |  |
| 4 | King's Covenant (278495) | 8.9 |  |  |  | 8.9 | 16.5 | 8.4 | 11.7 | 11.3 | 9.1 | 9.1 | top |  |
| 5 | Horn of Ve'han (275736) | 8.7 |  |  |  | 8.7 | 15.8 | 8.2 | 12.4 | 11.0 | 7.3 | 7.1 | top, guide |  |
| 6 | Onyxia Tooth Pendant (18404) | 9.1 |  |  |  | 9.1 | 15.6 | 9.0 | 13.5 | 11.5 | 9.6 | 9.6 | top |  |
| 7 | Skywarden Pendant (278298) | 9.1 |  |  |  | 9.1 | 15.4 | 9.2 | 14.1 | 11.5 | 9.1 | 9.1 | top |  |
| 8 | Great Bear's Mark (278323) | 10.3 |  |  |  | 10.3 | 11.6 | 11.8 | 15.2 | 13.4 | 9.1 | 8.7 | top |  |
| 9 | Amulet of the Darkmoon (19491) | 9.4 |  |  |  | 9.4 | 10.9 | 11.1 | 14.4 | 11.7 | 9.5 | 9.5 | top |  |
| 10 | Gorget of Remorse (278475) | 8.8 |  |  |  | 8.8 | 12.9 | 9.2 | 13.9 | 12.2 | 9.5 | 9.0 | top |  |
| 11 | Talisman of Evasion (13177) | 9.8 |  |  |  | 9.8 | 10.3 | 12.7 | 13.7 | 11.5 | 4.9 | 5.3 | top, guide |  |
| 12 | Nacreous Shell Necklace (22403) | 6.8 |  |  |  | 6.8 | 13.0 | 6.1 | 9.3 | 8.6 | 6.9 | 6.7 | top, guide |  |
| 13 | Star of Mystaria (12103) | 5.5 |  |  |  | 5.5 | 12.7 | 4.2 | 8.0 | 6.8 | 5.3 | 5.1 | top |  |
| 14 | Evil Eye Pendant (18381) | 8.3 |  |  |  | 8.3 | 9.3 | 10.3 | 12.5 | 10.2 | 5.3 | 5.3 | top |  |
| 15 | Shockseed Amulet (278546) | 10.0 |  |  |  | 10.0 | 11.4 | 10.9 | 11.9 | 11.4 | 10.9 | 11.0 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 6.0 |  |  |  | 6.0 | 11.4 | 5.2 | 8.7 | 7.4 | 6.5 | 6.4 | top |  |
| 17 | Pendant of Celerity (22340) | 5.3 |  |  |  | 5.3 | 11.1 | 4.9 | 8.8 | 7.0 | 5.0 | 4.9 | top |  |
| 18 | Scout's Medallion (19534) | 7.2 |  |  |  | 7.2 | 8.0 | 8.5 | 11.0 | 8.9 | 7.2 | 7.2 | top |  |
| 19 | Beads of Ogre Might (22150) | 5.5 |  |  |  | 5.5 | 11.0 | 4.4 | 7.7 | 6.9 | 5.7 | 5.6 | top |  |
| 20 | Whisperchain Amulet (278453) | 8.7 |  |  |  | 8.7 | 10.2 | 9.7 | 10.8 | 11.0 | 9.7 | 9.8 | top |  |
| 21 | Verek's Collar (11755) | 8.3 |  |  |  | 8.3 | 8.6 | 10.5 | 11.0 | 9.7 | 5.3 | 5.5 | top, guide |  |
| 22 | Artifact Seeker's Pendant (277202) | 7.2 |  |  |  | 7.2 | 8.1 | 8.2 | 10.3 | 8.9 | 7.8 | 7.7 | top |  |
| 23 | Medallion of Grand Marshal Morris (13091) | 7.5 |  |  |  | 7.5 | 7.8 | 9.1 | 9.9 | 9.1 | 4.2 | 4.2 | top, guide |  |
| 24 | Prismatic Pendant of Eluding (12048, suffix 1773) | 6.7 |  |  |  | 6.7 | 7.1 | 8.8 | 9.8 | 7.8 | 4.1 | 4.4 | top |  |
| 25 | Sentimental Locket (276740) | 3.8 |  |  |  | 3.8 | 9.8 | 3.1 | 5.6 | 5.7 | 3.9 | 3.9 | top |  |
| 26 | Orb of the Darkmoon (19426) | 8.0 |  |  |  | 8.0 | 9.1 | 8.7 | 9.8 | 9.2 | 8.8 | 8.8 | top, guide |  |
| 27 | Jungle Necklace of Eluding (12046, suffix 1769) | 6.4 |  |  |  | 6.4 | 6.7 | 8.5 | 9.3 | 7.4 | 3.8 | 4.1 | top |  |
| 28 | Riptide Pendant (278933) | 7.0 |  |  |  | 7.0 | 8.5 | 7.8 | 9.1 | 8.6 | 8.1 | 8.1 | top |  |
| 33 | Eskhandar's Collar (18205) | 6.9 |  |  |  | 6.9 | 7.8 | 7.3 | 8.6 | 8.1 | 7.7 | 7.7 | top |  |
| 38 | Umbrinoth's Heart (278913) | 6.9 |  |  |  | 6.9 | 8.0 | 7.3 | 8.4 | 7.7 | 7.0 | 6.9 | top |  |
| 46 | Emberfury Talisman (12929) | 6.0 |  |  |  | 6.0 | 7.1 | 6.6 | 7.7 | 7.2 | 6.9 | 6.9 | top |  |
| 49 | Beads of Ogre Mojo (22149) | 5.6 |  |  |  | 5.6 | 6.9 | 6.0 | 6.7 | 6.7 | 5.5 | 5.4 | guide |  |
| 50 | Archlight Talisman (15856) | 5.5 |  |  |  | 5.5 | 6.6 | 6.0 | 6.7 | 6.6 | 5.6 | 5.5 | guide |  |
| 80 | Drakefire Amulet (16309) | 2.8 |  |  |  | 2.8 | 2.9 | 3.0 | 3.8 | 3.4 | 3.4 | 3.3 | guide |  |
| 83 | Lei of Lilies (1315) | 2.8 |  |  |  | 2.8 | 2.8 | 2.9 | 3.7 | 2.6 | 3.1 | 3.0 | unvalued: unmodelled use |  |
| 91 | Lady Alizabeth's Pendant (13002) | 2.3 |  |  |  | 2.3 | 2.3 | 2.3 | 2.9 | 1.9 | 2.4 | 2.4 | guide |  |

## shoulder (45 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 28.8 |  |  |  | 28.8 | 32.2 | 32.7 | 38.7 | 34.9 | 27.0 | 26.4 | top, current |  |
| 2 | Justice Pauldrons (280942) | 27.4 |  |  | 2.2 | 29.7 | 32.3 | 32.8 | 35.1 | 34.6 | 29.4 | 29.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Pit Lord Pauldrons (278613) | 26.2 |  |  |  | 26.2 | 29.2 | 29.4 | 34.9 | 31.9 | 24.4 | 23.6 | top |  |
| 4 | Justice Spaulders (280929) | 23.6 |  |  | 0.8 | 24.5 | 33.2 | 25.2 | 29.8 | 28.7 | 25.3 | 24.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Defiler's Plate Spaulders (20212) | 23.5 |  |  | 0.9 | 24.4 | 26.8 | 27.2 | 31.4 | 28.5 | 25.6 | 25.3 | top |  |
| 6 | Justice Pauldrons (273918) | 23.9 |  |  | 2.2 | 26.1 | 28.4 | 28.8 | 30.8 | 30.4 | 26.0 | 25.7 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Drake Root Pauldrons (278394) | 23.3 |  |  |  | 23.3 | 25.8 | 26.0 | 30.0 | 27.3 | 24.5 | 24.2 | top |  |
| 8 | Pauldrons of Zin-Azshari (278526) | 23.5 |  |  |  | 23.5 | 27.2 | 25.6 | 29.6 | 28.1 | 24.2 | 23.6 | top |  |
| 9 | Pauldrons of Shattered Summits (278915) | 20.8 |  |  |  | 20.8 | 29.6 | 21.3 | 25.8 | 24.6 | 22.2 | 22.0 | top |  |
| 10 | Defiler's Lamellar Spaulders (20184) | 22.7 |  |  |  | 22.7 | 25.6 | 25.4 | 29.3 | 26.7 | 23.1 | 22.8 | top |  |
| 11 | Pauldrons of the Hollow God (278431) | 18.2 |  |  |  | 18.2 | 28.6 | 17.7 | 22.8 | 21.9 | 18.0 | 17.7 | top |  |
| 12 | Soulforge Pauldrons (226987) | 23.1 |  |  | 1.5 | 24.6 | 27.6 | 27.3 | 28.5 | 27.2 | 21.2 | 20.8 | top, guide |  |
| 13 | Stockade Pauldrons (14552) | 23.3 |  |  |  | 23.3 | 24.9 | 26.2 | 28.4 | 27.1 | 21.2 | 20.9 | top, guide |  |
| 14 | Justice Spaulders (273910) | 20.2 |  |  | 0.8 | 21.0 | 28.3 | 21.7 | 25.5 | 24.6 | 21.7 | 21.4 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 15 | Spaulders of the King's Hunt (278410) | 20.0 |  |  |  | 20.0 | 28.0 | 21.0 | 27.5 | 24.1 | 19.5 | 19.2 | top |  |
| 16 | Darkspear Epaulets (272106) | 20.0 |  |  |  | 20.0 | 22.5 | 22.9 | 27.8 | 23.7 | 20.2 | 20.2 | top |  |
| 17 | Auroral Epaulets (278607) | 14.3 |  |  |  | 14.3 | 27.5 | 12.9 | 18.9 | 17.8 | 14.3 | 14.2 | top |  |
| 18 | Darkspear Mantle (272107) | 22.9 |  |  |  | 22.9 | 25.0 | 24.9 | 27.5 | 26.4 | 25.0 | 24.8 | top |  |
| 19 | Darkspear Spaulders (272108) | 22.3 |  |  |  | 22.3 | 24.3 | 24.2 | 27.1 | 25.9 | 24.6 | 24.2 | top |  |
| 20 | Mantle of the Greatstag (278212) | 20.2 |  |  |  | 20.2 | 21.8 | 23.5 | 27.1 | 24.3 | 17.3 | 17.1 | top |  |
| 21 | Justice Epaulets (280935) | 22.4 |  |  | 0.4 | 22.8 | 25.4 | 24.6 | 26.8 | 25.4 | 23.7 | 23.3 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 22 | Lightforge Spaulders (16729) | 18.7 |  |  | 1.5 | 20.2 | 26.8 | 20.8 | 25.3 | 23.7 | 20.8 | 20.4 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Deepburn Mantle (278946) | 16.5 |  |  |  | 16.5 | 26.7 | 16.2 | 21.7 | 20.3 | 17.9 | 17.9 | top |  |
| 24 | Spaulders of Valor (16733) | 20.2 |  |  | 0.7 | 20.9 | 22.6 | 23.4 | 26.4 | 24.3 | 20.6 | 20.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Doomwarden Spaulders (278987) | 18.8 |  |  |  | 18.8 | 20.8 | 21.5 | 26.2 | 23.6 | 16.7 | 16.2 | top |  |
| 26 | Patient Terror Pauldrons (278425) | 21.6 |  |  |  | 21.6 | 24.2 | 23.3 | 25.6 | 24.8 | 22.5 | 22.1 | top |  |
| 28 | Soulforge Spaulders (226969) | 18.4 |  |  | 1.5 | 20.0 | 22.7 | 21.6 | 25.1 | 23.6 | 20.3 | 19.7 | top, guide |  |
| 33 | Ebonsteel Spaulders (12557) | 18.9 |  |  |  | 18.9 | 20.4 | 20.9 | 23.6 | 21.9 | 20.0 | 19.7 | guide |  |
| 37 | Warder's Pauldrons (250578) | 18.7 |  |  |  | 18.7 | 20.0 | 21.2 | 22.8 | 21.8 | 16.2 | 16.0 | guide |  |
| 38 | Justice Epaulets (273914) | 18.9 |  |  | 0.4 | 19.3 | 21.5 | 20.8 | 22.7 | 21.4 | 20.0 | 19.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 39 | Bile-etched Spaulders (18384) | 18.6 |  |  |  | 18.6 | 20.8 | 20.9 | 22.5 | 21.8 | 16.8 | 16.5 | guide |  |
| 48 | Slamshot Shoulders (13166) | 17.4 |  |  |  | 17.4 | 20.9 | 18.0 | 21.2 | 20.1 | 18.8 | 18.3 | guide |  |
| 55 | Soulforge Epaulets (226979) | 15.8 |  |  | 1.5 | 17.4 | 19.1 | 18.5 | 19.9 | 18.9 | 17.6 | 17.3 | set partner |  |
| 66 | Beaststalker's Mantle (16679) | 13.8 |  |  | 0.9 | 14.6 | 15.9 | 16.1 | 18.9 | 16.6 | 14.8 | 14.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Shadowcraft Spaulders (16708) | 12.0 |  |  | 0.8 | 12.9 | 15.2 | 14.5 | 18.6 | 15.4 | 12.7 | 12.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Blessed Plate Pauldrons (250586) | 13.2 |  |  | 2.1 | 15.4 | 16.9 | 16.6 | 17.7 | 17.4 | 16.4 | 16.3 | set partner |  |
| 89 | Stormshroud Shoulders (15058) | 12.4 |  |  | 1.0 | 13.4 | 14.2 | 15.6 | 16.8 | 15.2 | 12.0 | 12.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 97 | Imperial Plate Shoulders (12428) | 11.9 |  |  | 1.5 | 13.4 | 14.5 | 14.5 | 15.7 | 15.3 | 14.5 | 14.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 119 | Pauldrons of Elements (16669) | 11.0 |  |  | 1.5 | 12.5 | 13.8 | 13.3 | 14.3 | 13.6 | 12.4 | 12.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Dreadmist Mantle (16701) | 8.6 |  |  | 1.5 | 10.1 | 11.5 | 10.7 | 11.8 | 11.7 | 10.2 | 10.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Wildheart Spaulders (16718) | 7.7 |  |  | 2.0 | 9.7 | 11.1 | 10.2 | 11.0 | 10.5 | 9.2 | 9.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Defias Enforcer's Shoulderpads (276741) | 8.6 |  |  |  | 8.6 | 9.2 | 9.0 | 10.3 | 9.8 | 9.3 | 9.2 | unvalued: set not in the sim |  |
| 174 | Magister's Mantle (16689) | 6.1 |  |  | 1.5 | 7.6 | 9.2 | 8.0 | 8.5 | 8.7 | 6.8 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Devout Mantle (16695) | 4.6 |  |  | 1.5 | 6.1 | 7.4 | 6.2 | 6.7 | 6.4 | 5.1 | 4.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Mantle (20406) | 1.2 |  |  |  | 1.2 | 1.2 | 1.2 | 1.3 | 1.3 | 1.2 | 1.2 | unvalued: set not in the sim |  |

## back (27 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 12.2 |  |  |  | 12.2 | 20.1 | 12.3 | 18.7 | 15.4 | 12.1 | 12.0 | top, current |  |
| 2 | Astral Veil (278539) | 11.3 |  |  |  | 11.3 | 18.7 | 10.8 | 14.7 | 13.9 | 11.6 | 11.4 | top |  |
| 3 | Regent's Veil (278550) | 12.3 |  |  |  | 12.3 | 18.1 | 12.4 | 16.6 | 15.2 | 11.9 | 11.7 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 11.6 |  |  |  | 11.6 | 13.3 | 13.5 | 17.9 | 15.3 | 9.2 | 8.7 | top |  |
| 5 | Shifting Cloak (18511) | 12.3 |  |  |  | 12.3 | 13.1 | 15.2 | 17.8 | 14.5 | 9.8 | 10.0 | top, guide |  |
| 6 | Cloak of the Unerring (278412) | 10.5 |  |  |  | 10.5 | 17.0 | 10.5 | 15.1 | 13.3 | 11.2 | 11.1 | top |  |
| 7 | Decayer's Drape (278270) | 10.0 |  |  |  | 10.0 | 16.1 | 9.7 | 12.3 | 11.6 | 10.4 | 10.4 | top |  |
| 8 | Eskhandar's Pelt (18204) | 9.4 |  |  |  | 9.4 | 15.6 | 8.8 | 12.6 | 11.5 | 10.1 | 10.0 | top |  |
| 9 | Stalwart Cloak (272415) | 8.7 |  |  |  | 8.7 | 14.2 | 8.2 | 11.7 | 10.8 | 9.5 | 9.3 | top, guide |  |
| 10 | Arcanoweave Cloak (272411) | 7.3 |  |  |  | 7.3 | 13.9 | 6.7 | 9.6 | 9.2 | 7.2 | 7.1 | top, guide |  |
| 11 | Shroud of Bygone Thrones (278514) | 9.4 |  |  |  | 9.4 | 11.1 | 10.7 | 13.1 | 11.5 | 9.3 | 9.1 | top |  |
| 12 | Phantom Commander Cloak (278259) | 8.3 |  |  |  | 8.3 | 9.6 | 9.9 | 13.0 | 10.1 | 7.6 | 7.6 | top |  |
| 13 | Howler's Furs (272414) | 6.9 |  |  |  | 6.9 | 12.5 | 5.9 | 9.3 | 8.5 | 7.2 | 7.0 | top |  |
| 14 | Shadow Prowler's Cloak (22269) | 8.1 |  |  |  | 8.1 | 9.0 | 9.5 | 12.2 | 9.9 | 8.1 | 8.1 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 8.8 |  |  |  | 8.8 | 9.7 | 9.9 | 12.0 | 10.7 | 9.5 | 9.4 | top |  |
| 16 | Redoubt Cloak (18495) | 9.0 |  |  |  | 9.0 | 9.3 | 10.4 | 11.6 | 10.8 | 7.2 | 7.1 | top, guide |  |
| 17 | Drape of the Black March (278917) | 9.4 |  |  |  | 9.4 | 11.3 | 10.2 | 11.6 | 11.1 | 10.1 | 10.1 | top |  |
| 18 | Sapphiron Drape (17078) | 9.6 |  |  |  | 9.6 | 11.5 | 10.4 | 11.5 | 11.3 | 10.0 | 10.0 | top |  |
| 19 | Predator's Shroud (287044) | 8.0 |  |  |  | 8.0 | 8.6 | 8.9 | 11.1 | 9.5 | 8.3 | 8.2 | top |  |
| 20 | Drape of the Black Thorn (278215) | 8.8 |  |  |  | 8.8 | 9.7 | 9.2 | 10.8 | 10.2 | 9.6 | 9.6 | top |  |
| 21 | The Emperor's New Cape (11930) | 7.7 |  |  |  | 7.7 | 8.2 | 8.7 | 10.8 | 9.3 | 8.2 | 8.1 | top |  |
| 22 | Cloak of Wild Majesty (280205) | 8.5 |  |  |  | 8.5 | 10.7 | 9.0 | 10.4 | 9.1 | 7.6 | 7.5 | top |  |
| 23 | Fel Cape (279269) | 8.0 |  |  |  | 8.0 | 8.7 | 8.7 | 10.1 | 9.4 | 9.0 | 9.0 | top, guide |  |
| 25 | Bloodmoon Cloak (12967) | 7.4 |  |  |  | 7.4 | 7.7 | 8.3 | 9.5 | 8.8 | 7.3 | 7.1 | guide |  |
| 26 | Cloak of the Tidemistress (276737) | 6.7 |  |  |  | 6.7 | 9.5 | 6.6 | 8.8 | 8.1 | 7.4 | 7.2 | top, guide |  |
| 33 | Chromatic Cloak (18509) | 7.2 |  |  |  | 7.2 | 8.5 | 8.1 | 9.0 | 9.2 | 8.0 | 8.0 | top |  |
| 35 | Regal Direhorn Drape (280045) | 7.5 |  |  |  | 7.5 | 8.4 | 8.0 | 9.1 | 8.8 | 8.3 | 8.2 | top, guide |  |

## chest (48 of 3261 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 39.3 |  |  | 2.2 | 41.6 | 47.1 | 46.5 | 47.9 | 45.4 | 34.5 | 34.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Warden's Resolve (278979) | 37.4 |  |  |  | 37.4 | 40.4 | 42.3 | 45.6 | 45.2 | 38.8 | 38.7 | top, current |  |
| 3 | Convergence Plate (278500) | 34.4 |  |  |  | 34.4 | 39.5 | 37.5 | 43.1 | 41.0 | 35.9 | 35.1 | top |  |
| 4 | Justice Breastplate (280928) | 32.0 |  |  | 0.8 | 32.8 | 37.3 | 35.8 | 41.7 | 39.1 | 33.6 | 32.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Soulforge Chestguards (226992) | 30.9 |  |  | 1.5 | 32.4 | 35.8 | 35.5 | 40.8 | 38.3 | 31.4 | 30.5 | top, guide |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 31.5 |  |  |  | 31.5 | 34.4 | 35.4 | 40.3 | 37.0 | 31.1 | 30.7 | top, guide |  |
| 7 | Dynastic Breastplate (279486) | 29.8 |  |  |  | 29.8 | 39.9 | 30.9 | 37.3 | 35.3 | 32.3 | 32.0 | top |  |
| 8 | Ironoak Breastplate (278207) | 32.3 |  |  |  | 32.3 | 34.1 | 36.0 | 39.5 | 37.5 | 30.8 | 30.3 | top |  |
| 9 | Warplate of Burden (278452) | 29.2 |  |  |  | 29.2 | 33.8 | 32.8 | 37.5 | 34.2 | 30.2 | 30.1 | top |  |
| 10 | Cuirass of the Broken Oath (278275) | 27.5 |  |  |  | 27.5 | 31.4 | 30.9 | 36.8 | 32.5 | 27.4 | 27.2 | top |  |
| 11 | Scarletfang Vest (278935) | 21.9 |  |  |  | 21.9 | 35.4 | 23.0 | 35.5 | 28.2 | 20.4 | 20.1 | top |  |
| 12 | Warrior's Embrace (10845) | 27.6 |  |  |  | 27.6 | 28.8 | 32.6 | 34.8 | 31.5 | 22.0 | 22.2 | top |  |
| 13 | Justice Tunic (280934) | 29.2 |  |  | 0.4 | 29.6 | 33.2 | 32.0 | 34.7 | 33.7 | 30.5 | 30.0 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 14 | Blightbark Hauberk (278251) | 23.4 |  |  |  | 23.4 | 34.6 | 23.2 | 29.3 | 27.3 | 24.0 | 23.7 | top |  |
| 15 | Ritualforged Breastplate (280210) | 25.6 |  |  |  | 25.6 | 34.5 | 26.6 | 31.6 | 30.6 | 27.0 | 26.6 | top |  |
| 16 | Ornate Adamantium Breastplate (15413) | 28.5 |  |  |  | 28.5 | 30.3 | 31.9 | 34.4 | 33.1 | 26.9 | 26.4 | top, guide |  |
| 17 | Deathbone Chestplate (14624) | 27.3 |  |  | 1.1 | 28.4 | 30.4 | 32.2 | 34.4 | 32.8 | 22.9 | 22.5 | top, guide |  |
| 18 | Soulforge Breastplate (226973) | 27.5 |  |  | 1.5 | 29.1 | 33.2 | 31.5 | 34.2 | 33.5 | 30.5 | 30.1 | top |  |
| 19 | Enriched Thorium Breastplate (250595) | 28.0 |  |  |  | 28.0 | 30.0 | 31.2 | 33.9 | 32.5 | 26.8 | 26.4 | top, guide |  |
| 20 | Warhide Vest (278973) | 24.6 |  |  |  | 24.6 | 27.8 | 27.7 | 33.2 | 29.0 | 23.8 | 23.4 | top |  |
| 21 | Tunic of the Restless (278449) | 22.8 |  |  |  | 22.8 | 32.0 | 24.6 | 33.1 | 28.6 | 22.8 | 22.7 | top |  |
| 22 | Kromcrush's Chestplate (18503) | 27.0 |  |  |  | 27.0 | 29.1 | 30.3 | 32.6 | 31.4 | 25.2 | 24.8 | top |  |
| 23 | Enchanted Thorium Breastplate (12618) | 26.6 |  |  |  | 26.6 | 28.4 | 29.8 | 32.5 | 31.0 | 25.4 | 25.0 | top, guide |  |
| 25 | Wildfang Chainmail (278544) | 23.6 |  |  |  | 23.6 | 31.8 | 25.1 | 32.1 | 28.3 | 22.7 | 22.3 | top |  |
| 27 | Doomseer Breastplate (278956) | 26.8 |  |  |  | 26.8 | 29.6 | 28.8 | 31.4 | 28.9 | 28.4 | 28.1 | top |  |
| 28 | Breastplate of Valor (16730) | 24.3 |  |  | 0.7 | 25.1 | 27.2 | 27.5 | 31.2 | 28.4 | 26.6 | 26.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Aerieguard Breastplate (278296) | 26.5 |  |  |  | 26.5 | 30.1 | 28.5 | 30.7 | 29.8 | 26.5 | 25.9 | top |  |
| 31 | Vest of the Lightless Sky (278509) | 21.9 |  |  |  | 21.9 | 30.5 | 23.4 | 30.5 | 26.8 | 23.0 | 23.0 | top |  |
| 37 | Soulforge Embrace (226984) | 23.7 |  |  | 1.5 | 25.3 | 27.6 | 27.0 | 29.4 | 27.9 | 26.1 | 25.6 | top |  |
| 41 | General's Ceremonial Plate (12970) | 24.1 |  |  |  | 24.1 | 25.2 | 26.1 | 28.6 | 27.6 | 26.3 | 25.8 | top |  |
| 46 | Lightforge Breastplate (16726) | 22.5 |  |  | 1.5 | 24.0 | 26.7 | 25.8 | 28.3 | 27.0 | 25.0 | 24.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Energized Chestplate (18312) | 23.3 |  |  |  | 23.3 | 26.1 | 25.3 | 27.6 | 27.0 | 24.7 | 24.3 | guide |  |
| 54 | Beaststalker's Tunic (16674) | 19.7 |  |  | 0.9 | 20.6 | 23.1 | 23.0 | 27.2 | 23.8 | 20.3 | 20.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Shadowcraft Tunic (16721) | 16.7 |  |  | 0.8 | 17.6 | 23.4 | 18.9 | 25.4 | 20.6 | 17.3 | 17.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Blessed Plate Chest (250594) | 18.7 |  |  | 2.1 | 20.9 | 23.3 | 22.6 | 24.2 | 23.8 | 22.4 | 22.2 | set partner |  |
| 78 | Bloodmail Hauberk (14611) | 17.5 |  |  | 1.9 | 19.4 | 21.7 | 22.5 | 23.4 | 22.6 | 17.4 | 17.2 | set partner |  |
| 81 | Imperial Plate Chest (12422) | 18.0 |  |  | 1.5 | 19.5 | 21.2 | 21.1 | 23.0 | 22.3 | 21.2 | 20.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 89 | Vest of Elements (16666) | 17.7 |  |  | 1.5 | 19.2 | 21.8 | 20.6 | 21.8 | 21.7 | 19.3 | 19.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Defias Enforcer's Chest (287020) | 14.1 |  |  |  | 14.1 | 16.1 | 16.3 | 20.2 | 17.1 | 14.3 | 14.3 | unvalued: set not in the sim |  |
| 148 | Stormshroud Armor (15056) | 12.2 |  |  | 1.0 | 13.3 | 14.7 | 15.5 | 16.4 | 14.9 | 11.6 | 12.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 171 | Cadaverous Armor (14637) | 11.2 |  |  | 1.2 | 12.5 | 13.0 | 13.3 | 14.5 | 13.7 | 11.7 | 11.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 175 | The Postmaster's Tunic (13388) | 10.6 |  |  | 1.6 | 12.2 | 14.2 | 12.9 | 14.2 | 13.6 | 12.0 | 11.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 185 | Wildheart Vest (16706) | 9.3 |  |  | 2.0 | 11.2 | 12.7 | 11.7 | 12.9 | 11.7 | 10.7 | 10.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dragonscale Breastplate (8367) | 10.8 |  |  |  | 10.8 | 11.9 | 12.0 | 12.5 | 12.7 | 11.5 | 11.4 | unvalued: unmodelled use |  |
| 199 | Magister's Robes (16688) | 8.7 |  |  | 1.5 | 10.2 | 12.3 | 10.7 | 11.6 | 11.3 | 9.2 | 9.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Dreadmist Robe (16700) | 9.2 |  |  | 1.5 | 10.7 | 11.8 | 11.2 | 12.2 | 11.3 | 10.2 | 9.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Devout Robe (16690) | 8.4 |  |  | 1.5 | 9.9 | 11.6 | 10.4 | 11.5 | 10.6 | 9.2 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 299 | Twilight Cultist Robe (20407) | 1.5 |  |  |  | 1.5 | 1.6 | 1.7 | 1.7 | 1.7 | 1.6 | 1.6 | unvalued: set not in the sim |  |

## wrist (44 of 1972 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 21.5 |  |  |  | 21.5 | 28.0 | 22.7 | 26.9 | 25.6 | 21.2 | 20.9 | top, current |  |
| 2 | Kindred Bands (278499) | 16.1 |  |  |  | 16.1 | 23.3 | 17.0 | 22.9 | 19.7 | 15.6 | 15.4 | top |  |
| 3 | Vambraces of Bound Spirit (278445) | 18.6 |  |  |  | 18.6 | 19.5 | 21.0 | 23.2 | 21.3 | 16.4 | 16.2 | top |  |
| 4 | Nightwarden Bindings (278977) | 13.8 |  |  |  | 13.8 | 22.9 | 13.9 | 21.0 | 17.4 | 13.7 | 13.6 | top |  |
| 5 | Bracers of Borrowed Power (280211) | 18.2 |  |  |  | 18.2 | 21.0 | 20.2 | 22.9 | 21.5 | 18.8 | 18.6 | top |  |
| 6 | Destructive Bindings (278948) | 13.3 |  |  |  | 13.3 | 21.5 | 13.5 | 19.2 | 16.0 | 12.8 | 12.6 | top |  |
| 7 | Armplates of Dominion (278685) | 14.5 |  |  |  | 14.5 | 16.7 | 16.0 | 19.6 | 17.9 | 15.3 | 14.8 | top |  |
| 8 | Soulforge Wristguards (226985) | 13.9 |  |  | 1.5 | 15.4 | 16.6 | 16.8 | 18.3 | 17.7 | 15.0 | 14.7 | top, guide |  |
| 9 | Bearclaw Bracers (278322) | 14.8 |  |  |  | 14.8 | 16.6 | 16.2 | 18.1 | 17.3 | 16.4 | 16.2 | top |  |
| 10 | Stillwind's Bindings (278502) | 11.8 |  |  |  | 11.8 | 18.0 | 12.2 | 17.5 | 14.6 | 11.9 | 11.8 | top |  |
| 11 | Astral Bindings (278300) | 12.7 |  |  |  | 12.7 | 14.0 | 14.5 | 18.0 | 16.0 | 11.3 | 10.9 | top |  |
| 12 | Berserker Bracers (19578) | 13.8 |  |  |  | 13.8 | 15.6 | 15.5 | 17.8 | 16.4 | 14.8 | 14.6 | top |  |
| 13 | Bracers of Royal Authority (278549) | 13.1 |  |  |  | 13.1 | 17.3 | 13.7 | 16.3 | 15.6 | 14.3 | 14.1 | top |  |
| 14 | Vigorsteel Vambraces (13951) | 13.2 |  |  |  | 13.2 | 15.6 | 14.2 | 17.2 | 15.5 | 14.0 | 13.8 | top, guide |  |
| 15 | Vambraces of Echoing Stone (279494) | 14.4 |  |  |  | 14.4 | 16.9 | 15.7 | 17.2 | 16.8 | 15.3 | 15.3 | top |  |
| 16 | Battleborn Armbraces (12936) | 10.5 |  |  |  | 10.5 | 16.9 | 10.1 | 13.5 | 12.1 | 11.0 | 10.9 | top |  |
| 17 | Warder's Wristguards (250583) | 13.7 |  |  |  | 13.7 | 14.6 | 15.6 | 16.9 | 16.1 | 11.6 | 11.5 | top, guide |  |
| 18 | Spike Crested Bracers (280061) | 11.4 |  |  |  | 11.4 | 16.7 | 11.0 | 14.3 | 13.4 | 12.0 | 11.7 | top, guide |  |
| 19 | Deepwell Armguards (278657) | 13.8 |  |  |  | 13.8 | 16.3 | 14.9 | 16.5 | 15.4 | 13.5 | 13.2 | top |  |
| 20 | Gargantuan Wristguards (280010) | 11.7 |  |  |  | 11.7 | 16.5 | 11.4 | 14.6 | 13.4 | 12.3 | 12.0 | top, guide |  |
| 21 | Scarlet Forgemaster's Bindings (284091) | 12.2 |  |  |  | 12.2 | 13.1 | 13.6 | 16.0 | 14.2 | 12.6 | 12.4 | top |  |
| 22 | Soulforge Bracers (226970) | 12.2 |  |  | 1.5 | 13.7 | 15.5 | 14.8 | 16.0 | 15.7 | 14.3 | 14.1 | top, guide |  |
| 23 | Dreamsap Wristguards (278542) | 9.4 |  |  |  | 9.4 | 16.0 | 8.8 | 12.2 | 11.0 | 9.3 | 9.1 | top |  |
| 24 | Sentinel's Wristguards (250582) | 12.8 |  |  |  | 12.8 | 13.6 | 14.6 | 15.9 | 15.0 | 10.7 | 10.5 | top |  |
| 26 | Bracers of Valor (16735) | 11.9 |  |  | 0.7 | 12.6 | 13.5 | 13.9 | 15.6 | 14.5 | 12.8 | 12.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Moonwake Bands (278210) | 9.4 |  |  |  | 9.4 | 15.6 | 8.9 | 12.5 | 11.0 | 10.0 | 9.9 | top |  |
| 29 | Berserker Bracers (19580) | 11.8 |  |  |  | 11.8 | 13.3 | 13.2 | 15.2 | 14.0 | 12.6 | 12.5 | top |  |
| 30 | Lightforge Bracers (16722) | 10.7 |  |  | 1.5 | 12.2 | 13.6 | 13.3 | 15.0 | 14.1 | 12.5 | 12.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Blackmist Armguards (12966) | 8.6 |  |  |  | 8.6 | 14.6 | 8.3 | 11.6 | 11.2 | 9.3 | 9.2 | guide |  |
| 34 | Dawnbloom Bracers (278545) | 12.4 |  |  |  | 12.4 | 14.1 | 13.4 | 14.5 | 14.3 | 12.5 | 12.2 | top |  |
| 36 | Beaststalker's Bindings (16681) | 9.6 |  |  | 0.9 | 10.5 | 11.5 | 11.9 | 14.5 | 12.3 | 10.5 | 10.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Black Steel Bindings (22205) | 11.1 |  |  |  | 11.1 | 12.3 | 12.4 | 14.3 | 13.1 | 11.8 | 11.6 | guide |  |
| 40 | Iron-Wrought Cuffs (287023) | 11.6 |  |  |  | 11.6 | 12.1 | 13.2 | 14.3 | 13.1 | 9.1 | 9.0 | guide |  |
| 43 | Stormroot Bindings (278213) | 11.8 |  |  |  | 11.8 | 13.5 | 12.9 | 14.0 | 13.4 | 12.3 | 12.2 | top |  |
| 48 | Soulforge Bindings (226977) | 10.0 |  |  | 1.5 | 11.6 | 12.7 | 12.3 | 13.2 | 12.4 | 11.7 | 11.4 | set partner |  |
| 60 | Shadowcraft Bracers (16710) | 7.8 |  |  | 0.8 | 8.6 | 9.5 | 9.9 | 12.4 | 10.3 | 8.5 | 8.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Blessed Plate Bracers (250590) | 8.4 |  |  | 2.1 | 10.6 | 11.6 | 11.4 | 12.2 | 12.0 | 11.4 | 11.2 | guide |  |
| 77 | Gordok Bracers of Power (18533) | 9.4 |  |  |  | 9.4 | 10.6 | 10.3 | 11.3 | 11.0 | 10.4 | 10.2 | guide |  |
| 79 | Bindings of Elements (16671) | 7.2 |  |  | 1.5 | 8.7 | 11.2 | 8.8 | 10.3 | 9.5 | 8.7 | 8.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Imperial Plate Bracers (12425) | 7.7 |  |  | 1.5 | 9.2 | 9.9 | 9.9 | 10.8 | 10.4 | 9.9 | 9.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 148 | Dreadmist Bracers (16703) | 5.3 |  |  | 1.5 | 6.8 | 7.6 | 7.1 | 7.9 | 7.5 | 6.7 | 6.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Wildheart Bracers (16714) | 3.5 |  |  | 2.0 | 5.5 | 6.7 | 5.7 | 5.9 | 6.1 | 4.9 | 4.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Devout Bracers (16697) | 4.0 |  |  | 1.5 | 5.6 | 6.2 | 5.8 | 6.4 | 5.7 | 5.4 | 5.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Magister's Bindings (16683) | 3.5 |  |  | 1.5 | 5.0 | 5.7 | 5.2 | 5.3 | 5.0 | 4.4 | 4.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (47 of 2334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Gauntlets (280925) | 22.9 |  |  | 0.8 | 23.7 | 32.3 | 24.3 | 29.1 | 27.9 | 24.6 | 24.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Justice Handguards (280938) | 24.8 |  |  | 2.2 | 27.0 | 29.7 | 29.7 | 31.8 | 30.9 | 25.6 | 25.3 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Suffocating Gauntlets (278418) | 26.3 |  |  |  | 26.3 | 30.0 | 30.0 | 31.0 | 28.8 | 20.8 | 20.5 | top |  |
| 4 | Great-Horn Gauntlets (278537) | 21.4 |  |  |  | 21.4 | 29.7 | 22.0 | 27.0 | 25.5 | 23.2 | 23.0 | top |  |
| 5 | Songwood Grasps (278941) | 16.6 |  |  |  | 16.6 | 29.5 | 15.5 | 22.0 | 19.9 | 16.0 | 15.7 | top |  |
| 6 | Legionmaster's Handgrips (278988) | 20.2 |  |  |  | 20.2 | 28.7 | 20.5 | 24.8 | 23.5 | 21.4 | 21.4 | top |  |
| 7 | Huntmaster's Gauntlets (278277) | 22.3 |  |  |  | 22.3 | 25.9 | 24.4 | 28.7 | 27.0 | 23.1 | 22.5 | top |  |
| 8 | Talons of the Iron Raven (279503) | 18.6 |  |  |  | 18.6 | 21.5 | 21.6 | 28.4 | 24.1 | 16.0 | 15.4 | top |  |
| 9 | Thunderwake Handguards (278510) | 18.6 |  |  |  | 18.6 | 28.0 | 18.4 | 23.7 | 22.5 | 19.5 | 19.2 | top |  |
| 10 | Justice Handguards (273917) | 21.4 |  |  | 2.2 | 23.7 | 26.0 | 26.0 | 27.9 | 27.1 | 22.6 | 22.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 11 | Justice Gauntlets (273909) | 19.7 |  |  | 0.8 | 20.5 | 27.7 | 21.1 | 25.1 | 24.1 | 21.3 | 20.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Soulforge Handguards (226990) | 21.4 |  |  | 1.5 | 22.9 | 24.6 | 25.6 | 27.6 | 25.9 | 19.6 | 19.4 | top, guide |  |
| 13 | Heavy Thorium Gauntlets (279264) | 21.9 |  |  |  | 21.9 | 23.9 | 25.0 | 27.1 | 25.9 | 19.1 | 18.8 | top, guide |  |
| 14 | Gloves of Bitter Service (278464) | 18.4 |  |  |  | 18.4 | 26.1 | 19.7 | 26.0 | 23.3 | 15.7 | 15.2 | top |  |
| 15 | Stronghold Gauntlets (12639) | 20.3 |  |  |  | 20.3 | 21.4 | 22.6 | 25.1 | 22.8 | 19.2 | 19.0 | top, guide |  |
| 16 | Mooncrusher Handguards (278924) | 18.1 |  |  |  | 18.1 | 20.0 | 20.6 | 25.0 | 22.6 | 16.4 | 15.8 | top |  |
| 17 | Raider Gauntlets (272095) | 19.4 |  |  |  | 19.4 | 21.9 | 21.7 | 24.9 | 23.0 | 20.7 | 20.5 | top |  |
| 18 | Warder's Gloves (250553) | 20.3 |  |  |  | 20.3 | 21.7 | 23.0 | 24.9 | 23.7 | 17.5 | 17.3 | top, guide |  |
| 19 | Chillhowl's Dominion (279493) | 19.7 |  |  |  | 19.7 | 21.7 | 22.1 | 23.9 | 23.0 | 19.0 | 18.8 | top |  |
| 20 | Venomclasp Gauntlets (278938) | 19.9 |  |  |  | 19.9 | 21.8 | 21.6 | 23.8 | 22.9 | 21.7 | 21.5 | top |  |
| 21 | Voone's Vice Grips (13963) | 14.8 |  |  |  | 14.8 | 23.6 | 14.5 | 20.7 | 18.2 | 15.4 | 15.1 | top |  |
| 22 | Mourning Handguards (279257) | 17.3 |  |  |  | 17.3 | 19.4 | 19.5 | 23.6 | 20.5 | 16.9 | 16.6 | top |  |
| 24 | Sentinel's Gloves (250552) | 18.7 |  |  |  | 18.7 | 20.0 | 21.4 | 23.2 | 22.0 | 16.0 | 15.7 | top, guide |  |
| 25 | Deathbone Gauntlets (14622) | 18.1 |  |  | 1.1 | 19.2 | 20.6 | 21.6 | 23.2 | 22.1 | 16.0 | 15.6 | top, guide |  |
| 29 | Octofinger Gauntlets (280086) | 17.9 |  |  |  | 17.9 | 22.6 | 19.5 | 22.8 | 20.7 | 16.6 | 16.5 | top |  |
| 30 | Stonegrip Gauntlets (13072) | 18.2 |  |  |  | 18.2 | 19.5 | 20.7 | 22.5 | 21.3 | 15.8 | 15.5 | top, guide |  |
| 33 | Justice Gloves (280931) | 18.4 |  |  | 0.4 | 18.8 | 21.2 | 20.3 | 21.8 | 21.4 | 18.7 | 18.3 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 34 | Force Imbued Gauntlets (18383) | 17.2 | 0.8 |  |  | 18.1 | 18.9 | 20.1 | 21.7 | 20.7 | 16.6 | 16.4 | guide |  |
| 35 | Soulforge Gauntlets (226975) | 16.6 |  |  | 1.5 | 18.2 | 20.8 | 19.6 | 21.4 | 20.8 | 19.1 | 18.9 | top, guide |  |
| 36 | Raider Gauntlets (272096) | 16.5 |  |  |  | 16.5 | 18.6 | 18.5 | 21.3 | 19.5 | 17.6 | 17.4 | top |  |
| 39 | Gauntlets of Lunar Resolve (278310) | 17.0 |  |  |  | 17.0 | 18.8 | 18.3 | 20.0 | 18.7 | 17.6 | 17.2 | top |  |
| 42 | Gauntlets of Valor (16737) | 15.4 |  |  | 0.7 | 16.1 | 17.7 | 17.9 | 19.8 | 18.3 | 15.6 | 15.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Justice Gloves (273913) | 15.8 |  |  | 0.4 | 16.2 | 18.3 | 17.5 | 18.8 | 18.5 | 16.1 | 15.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 72 | Gauntlets of Elements (16672) | 9.5 |  |  | 1.5 | 11.0 | 16.9 | 10.5 | 13.5 | 12.1 | 10.7 | 10.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Blessed Plate Gauntlet (250588) | 12.4 |  |  | 2.1 | 14.5 | 15.6 | 15.6 | 16.9 | 16.4 | 15.7 | 15.5 | set partner |  |
| 74 | Beaststalker's Gloves (16676) | 11.9 |  |  | 0.9 | 12.8 | 14.3 | 14.2 | 16.9 | 14.4 | 12.3 | 12.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Soulforge Fists (226982) | 13.1 |  |  | 1.5 | 14.6 | 16.1 | 15.5 | 16.8 | 15.5 | 14.7 | 14.5 | set partner |  |
| 90 | Bloodmail Gauntlets (14615) | 11.5 |  |  | 1.9 | 13.3 | 15.3 | 14.3 | 15.8 | 15.3 | 14.0 | 13.8 | set partner |  |
| 94 | Lightforge Gauntlets (16724) | 12.0 |  |  | 1.5 | 13.5 | 14.9 | 14.4 | 15.7 | 14.6 | 14.0 | 13.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Imperial Plate Gauntlets (250589) | 11.4 |  |  | 1.5 | 12.9 | 13.9 | 13.9 | 15.2 | 14.7 | 14.0 | 13.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 106 | Dreadmist Wraps (16705) | 7.6 |  |  | 1.5 | 9.1 | 15.0 | 8.3 | 11.9 | 10.2 | 9.0 | 8.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Shadowcraft Gloves (16712) | 10.0 |  |  | 0.8 | 10.8 | 12.0 | 12.2 | 15.0 | 12.3 | 10.9 | 10.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Stormshroud Gloves (21278) | 7.0 |  |  | 1.0 | 8.0 | 14.2 | 7.4 | 10.5 | 9.6 | 8.4 | 8.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 187 | Cadaverous Gloves (14640) | 7.4 |  |  | 1.2 | 8.6 | 9.1 | 8.8 | 9.7 | 9.5 | 9.0 | 8.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 207 | Magister's Gloves (16684) | 5.7 |  |  | 1.5 | 7.2 | 8.3 | 7.5 | 8.3 | 7.5 | 6.8 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 213 | Devout Gloves (16692) | 5.0 |  |  | 1.5 | 6.5 | 7.3 | 6.7 | 7.5 | 6.5 | 6.2 | 6.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Wildheart Gloves (16717) | 3.5 |  |  | 2.0 | 5.5 | 6.3 | 5.6 | 5.9 | 4.9 | 4.9 | 4.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (46 of 2168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Primeval Beast Girdle (278393) | 27.0 |  |  |  | 27.0 | 30.3 | 30.1 | 32.5 | 31.7 | 25.5 | 25.2 | top, current |  |
| 2 | Fallen World Girdle (278926) | 26.5 |  |  |  | 26.5 | 28.4 | 30.1 | 32.4 | 32.1 | 26.8 | 26.8 | top |  |
| 3 | Rootbound Girdle (278240) | 24.5 |  |  |  | 24.5 | 31.7 | 26.0 | 30.8 | 29.2 | 24.1 | 23.8 | top |  |
| 4 | Cord of Ancient Burden (278497) | 21.8 |  |  |  | 21.8 | 23.9 | 25.9 | 30.8 | 26.4 | 17.5 | 17.5 | top |  |
| 5 | Belt of Fallen Kingdoms (278513) | 23.5 |  |  |  | 23.5 | 24.8 | 26.8 | 29.5 | 27.0 | 19.9 | 19.7 | top |  |
| 6 | Girdle of the Drowned (278424) | 20.1 |  |  |  | 20.1 | 28.1 | 20.6 | 25.0 | 24.0 | 21.0 | 20.6 | top |  |
| 7 | Darklash Girdle (278951) | 19.2 |  |  |  | 19.2 | 22.1 | 21.7 | 26.1 | 22.8 | 18.9 | 18.7 | top |  |
| 8 | Shattering Star Girdle (278303) | 20.3 |  |  |  | 20.3 | 25.0 | 21.5 | 25.4 | 24.0 | 22.4 | 22.1 | top |  |
| 9 | Soulforge Belt (226971) | 16.5 |  |  | 1.5 | 18.0 | 25.3 | 18.2 | 22.1 | 21.2 | 18.6 | 18.3 | top, guide |  |
| 10 | Lover's Guile (278965) | 17.1 |  |  |  | 17.1 | 25.3 | 18.0 | 25.1 | 21.3 | 17.5 | 17.3 | top |  |
| 11 | Waistband of Ala'ro (278320) | 17.9 |  |  |  | 17.9 | 25.3 | 18.1 | 22.4 | 21.4 | 18.6 | 18.2 | top |  |
| 12 | Warbelt of the Wildlord (279497) | 17.7 |  |  |  | 17.7 | 24.6 | 18.3 | 22.3 | 21.5 | 18.8 | 18.4 | top |  |
| 13 | Wildkeeper's Cord (278204) | 13.7 |  |  |  | 13.7 | 24.0 | 13.6 | 18.1 | 17.7 | 14.1 | 13.7 | top |  |
| 14 | Warder's Waistguard (250573) | 19.3 |  |  |  | 19.3 | 20.8 | 21.9 | 23.6 | 22.6 | 16.9 | 16.7 | top, guide |  |
| 15 | Moonsplitter Cord (278308) | 14.9 |  |  |  | 14.9 | 22.9 | 15.8 | 22.1 | 18.4 | 13.7 | 13.7 | top |  |
| 16 | Soulforge Waistguard (226986) | 17.8 |  |  | 1.5 | 19.3 | 21.2 | 21.0 | 22.8 | 22.2 | 18.9 | 18.6 | top, guide |  |
| 17 | Brigam Girdle (13142) | 16.2 |  |  |  | 16.2 | 22.7 | 16.4 | 20.7 | 19.4 | 17.6 | 17.3 | top, guide |  |
| 18 | Blackmaw Chain Belt (280067) | 16.5 |  |  |  | 16.5 | 17.5 | 19.7 | 22.7 | 19.2 | 14.3 | 14.5 | top |  |
| 19 | Redeemer's Waistcord (272405) | 18.7 |  |  |  | 18.7 | 20.3 | 20.3 | 22.7 | 21.6 | 20.6 | 20.4 | top |  |
| 20 | Belt of Endless Marches (278256) | 16.0 |  |  |  | 16.0 | 18.4 | 18.3 | 22.6 | 18.6 | 14.7 | 14.6 | top |  |
| 21 | Belt of Valor (16736) | 17.0 |  |  | 0.7 | 17.7 | 19.4 | 20.1 | 22.5 | 20.6 | 16.4 | 16.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Worldbreaker Belt (278989) | 18.7 |  |  |  | 18.7 | 22.0 | 20.5 | 22.3 | 22.0 | 20.0 | 19.8 | top |  |
| 23 | Waistguard of Hidden Splendor (278916) | 18.5 |  |  |  | 18.5 | 21.5 | 20.1 | 22.0 | 21.3 | 19.5 | 19.4 | top |  |
| 24 | Deathbone Girdle (14620) | 17.0 |  |  | 1.1 | 18.1 | 19.5 | 20.3 | 21.9 | 20.9 | 15.3 | 14.9 | top, guide |  |
| 25 | Sentinel's Waistguard (250572) | 17.3 |  |  |  | 17.3 | 18.7 | 19.8 | 21.5 | 20.4 | 14.8 | 14.6 | top, guide |  |
| 26 | Handcrafted Mastersmith Girdle (13502) | 17.0 |  |  |  | 17.0 | 18.7 | 18.9 | 21.5 | 19.9 | 17.9 | 17.7 | top |  |
| 27 | Lightforge Belt (16723) | 14.0 |  |  | 1.5 | 15.5 | 20.2 | 16.0 | 18.5 | 18.0 | 15.7 | 15.4 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Vindicator's Belt (272404) | 16.8 |  |  |  | 16.8 | 19.3 | 18.4 | 20.1 | 19.8 | 18.4 | 18.3 | top, guide |  |
| 29 | Frost Giant Belt (279517) | 16.3 |  |  |  | 16.3 | 18.7 | 17.8 | 19.8 | 19.1 | 17.9 | 17.8 | top |  |
| 36 | Officer's Waistguard (250571) | 14.5 |  |  |  | 14.5 | 16.1 | 16.2 | 18.9 | 17.1 | 15.3 | 15.2 | guide |  |
| 41 | Bloodmail Belt (14614) | 12.4 |  |  | 1.9 | 14.3 | 16.2 | 15.9 | 18.5 | 16.7 | 14.3 | 14.1 | set partner |  |
| 42 | Soulforge Cord (226978) | 14.3 |  |  | 1.5 | 15.8 | 17.6 | 16.9 | 18.4 | 17.3 | 16.1 | 15.8 | set partner |  |
| 44 | Defiler's Plate Girdle (20204) | 14.4 |  |  | 0.9 | 15.2 | 17.2 | 16.6 | 18.3 | 17.6 | 16.7 | 16.5 | set partner |  |
| 49 | Justicar's Waistguard (250575) | 14.7 |  |  |  | 14.7 | 16.4 | 16.0 | 17.6 | 17.2 | 16.1 | 15.9 | guide |  |
| 61 | Clutchlord's Support (275626) | 13.6 |  |  |  | 13.6 | 14.4 | 14.8 | 16.5 | 15.7 | 15.0 | 14.7 | guide |  |
| 69 | Goregasher Support (275623) | 13.3 |  |  |  | 13.3 | 14.4 | 14.5 | 16.1 | 15.4 | 14.6 | 14.3 | guide |  |
| 76 | Blessed Plate Belt (250592) | 11.2 |  |  | 2.1 | 13.4 | 15.0 | 14.4 | 15.4 | 15.2 | 14.4 | 14.2 | set partner |  |
| 87 | Shadowcraft Belt (16713) | 9.7 |  |  | 0.8 | 10.6 | 11.8 | 11.9 | 14.7 | 12.0 | 10.7 | 10.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Beaststalker's Belt (16680) | 9.8 |  |  | 0.9 | 10.7 | 12.3 | 11.9 | 13.9 | 12.0 | 10.4 | 10.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Imperial Plate Belt (12424) | 10.0 |  |  | 1.5 | 11.5 | 12.5 | 12.4 | 13.6 | 13.2 | 12.6 | 12.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 127 | Cadaverous Belt (14636) | 9.3 |  |  | 1.2 | 10.6 | 10.9 | 11.5 | 12.5 | 11.7 | 9.9 | 9.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 155 | Cord of Elements (16673) | 7.8 |  |  | 1.5 | 9.3 | 10.8 | 9.9 | 10.3 | 9.9 | 8.8 | 8.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dreadmist Belt (16702) | 6.7 |  |  | 1.5 | 8.3 | 9.4 | 8.7 | 9.4 | 8.9 | 8.0 | 7.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Wildheart Belt (16716) | 6.3 |  |  | 2.0 | 8.3 | 9.4 | 8.6 | 9.4 | 8.8 | 7.8 | 7.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 191 | Magister's Belt (16685) | 5.6 |  |  | 1.5 | 7.1 | 8.5 | 7.5 | 7.8 | 8.0 | 6.3 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Devout Belt (16696) | 4.1 |  |  | 1.5 | 5.6 | 6.9 | 5.8 | 6.2 | 5.9 | 4.7 | 4.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (51 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 34.2 |  |  | 2.2 | 36.5 | 47.0 | 38.3 | 44.6 | 42.6 | 34.3 | 33.6 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Legguards of the Last Stand (278267) | 36.7 |  |  |  | 36.7 | 40.9 | 41.1 | 43.7 | 41.7 | 32.6 | 32.1 | top |  |
| 3 | Mortal King Legguards (278486) | 31.7 |  |  |  | 31.7 | 36.1 | 35.3 | 42.8 | 38.2 | 33.0 | 32.4 | top |  |
| 4 | Legplates of Predatory Instinct (278411) | 29.8 |  |  |  | 29.8 | 41.4 | 30.5 | 37.1 | 35.6 | 31.3 | 30.7 | top |  |
| 5 | Talusguard Legplates (278920) | 33.9 |  |  |  | 33.9 | 38.0 | 38.8 | 40.8 | 40.3 | 32.8 | 32.9 | top |  |
| 6 | Justice Legguards (273916) | 29.2 |  |  | 2.2 | 31.5 | 40.5 | 33.0 | 38.4 | 36.7 | 29.4 | 28.8 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Soulforge Legguards (226988) | 30.8 |  |  | 1.5 | 32.3 | 35.4 | 36.0 | 38.7 | 38.1 | 31.3 | 31.1 | top, guide |  |
| 8 | Outrider's Chain Leggings (22673) | 26.6 |  |  |  | 26.6 | 34.9 | 29.1 | 37.9 | 32.1 | 26.7 | 26.7 | top |  |
| 9 | Azerothium Legplates (279265) | 28.2 |  |  |  | 28.2 | 31.2 | 31.5 | 36.5 | 33.2 | 30.0 | 29.6 | top, guide |  |
| 10 | Outrider's Plate Legguards (22651) | 28.2 |  |  |  | 28.2 | 36.4 | 29.4 | 35.3 | 33.4 | 30.8 | 30.4 | top |  |
| 11 | Legplates of Vigilance (22328) | 28.3 |  |  |  | 28.3 | 35.0 | 30.8 | 35.8 | 33.5 | 24.4 | 24.0 | top, guide |  |
| 12 | Titanic Leggings (22385) | 22.2 |  |  |  | 22.2 | 35.7 | 21.7 | 28.4 | 26.8 | 23.5 | 23.3 | top |  |
| 13 | Cloudkeeper Legplates (14554) | 25.9 | 1.7 |  |  | 27.6 | 30.4 | 30.7 | 35.5 | 32.1 | 28.8 | 28.5 | top |  |
| 14 | Justice Leggings (280927) | 29.1 |  |  | 0.8 | 30.0 | 34.2 | 32.6 | 35.4 | 34.6 | 31.3 | 30.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 15 | Greatbear Legguards (278958) | 24.5 |  |  |  | 24.5 | 27.2 | 28.3 | 34.6 | 30.3 | 21.8 | 21.3 | top |  |
| 16 | Dusksong Dungarees (278294) | 23.2 |  |  |  | 23.2 | 26.7 | 26.7 | 33.9 | 29.5 | 23.2 | 23.0 | top |  |
| 17 | Warmaster Legguards (12935) | 27.1 |  |  |  | 27.1 | 28.2 | 31.9 | 33.5 | 30.4 | 22.8 | 23.0 | top, guide |  |
| 18 | Prestor's Stride (278553) | 24.1 |  |  |  | 24.1 | 32.1 | 25.9 | 33.5 | 29.0 | 23.7 | 23.4 | top |  |
| 19 | Enriched Thorium Leggings (250596) | 26.9 |  |  |  | 26.9 | 28.7 | 30.0 | 32.7 | 31.2 | 25.6 | 25.2 | top, guide |  |
| 20 | Nightsaber Leggings (279488) | 22.5 |  |  |  | 22.5 | 29.5 | 24.2 | 32.4 | 27.4 | 23.0 | 22.8 | top |  |
| 21 | Justice Legplates (280933) | 27.1 |  |  | 0.4 | 27.5 | 30.7 | 29.6 | 32.3 | 30.5 | 28.3 | 27.8 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Overgrowth Leggings (279516) | 23.6 |  |  |  | 23.6 | 31.9 | 24.3 | 29.2 | 28.1 | 24.4 | 24.0 | top |  |
| 24 | Undertow Legplates (278932) | 26.5 |  |  |  | 26.5 | 31.7 | 29.0 | 31.2 | 30.8 | 27.9 | 27.8 | top |  |
| 25 | Deathbone Legguards (14623) | 24.8 |  |  | 1.1 | 25.9 | 27.8 | 29.1 | 31.3 | 29.9 | 21.8 | 21.4 | top, guide |  |
| 26 | Legplates of Valor (16732) | 24.0 |  |  | 0.7 | 24.7 | 27.5 | 27.7 | 31.1 | 29.6 | 27.4 | 27.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Magically Fortified Legguards (284261) | 25.6 |  |  |  | 25.6 | 27.4 | 28.3 | 31.0 | 29.7 | 25.5 | 25.1 | top, guide |  |
| 29 | Legplates of the Eternal Guardian (11927) | 26.5 |  |  |  | 26.5 | 30.0 | 30.9 | 30.5 | 28.6 | 16.9 | 16.8 | top, guide |  |
| 30 | Dreadspun Legwraps (278934) | 19.7 |  |  |  | 19.7 | 30.6 | 19.8 | 25.4 | 24.8 | 20.8 | 20.7 | top |  |
| 31 | Justice Leggings (273908) | 24.8 |  |  | 0.8 | 25.6 | 29.2 | 27.8 | 30.3 | 29.5 | 26.7 | 26.4 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 32 | Wraithplate Leggings (18690) | 25.0 |  |  |  | 25.0 | 25.8 | 27.8 | 30.2 | 28.0 | 23.6 | 23.2 | guide |  |
| 34 | Enchanted Thorium Leggings (12619) | 23.9 |  |  |  | 23.9 | 25.8 | 26.7 | 29.2 | 27.9 | 22.8 | 22.5 | guide |  |
| 35 | Leggings of Ancient Council (278443) | 24.4 |  |  |  | 24.4 | 28.2 | 26.5 | 29.2 | 28.4 | 25.8 | 25.6 | top |  |
| 42 | Justice Legplates (273912) | 23.3 |  |  | 0.4 | 23.7 | 26.5 | 25.6 | 27.9 | 26.4 | 24.4 | 24.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 43 | Soulforge Legplates (226972) | 22.1 |  |  | 1.5 | 23.6 | 26.8 | 25.5 | 27.6 | 27.2 | 24.5 | 24.0 | top |  |
| 45 | Lightforge Legplates (16728) | 20.5 |  |  | 1.5 | 22.0 | 25.2 | 24.5 | 27.1 | 25.9 | 22.6 | 22.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Blessed Plate Leggings (250591) | 19.0 |  |  | 2.1 | 21.2 | 22.9 | 22.8 | 24.9 | 24.1 | 22.9 | 22.6 | set partner |  |
| 62 | Beaststalker's Pants (16678) | 16.8 |  |  | 0.9 | 17.7 | 20.2 | 20.1 | 24.3 | 20.3 | 16.8 | 16.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Soulforge Leggings (226980) | 19.4 |  |  | 1.5 | 20.9 | 23.0 | 22.3 | 24.1 | 22.7 | 21.2 | 20.8 | set partner |  |
| 68 | Bloodmail Legguards (14612) | 16.8 |  |  | 1.9 | 18.6 | 21.1 | 20.5 | 23.6 | 21.7 | 18.7 | 18.4 | set partner |  |
| 70 | Krol'dok Warplate Legplates (287013) | 19.2 |  |  |  | 19.2 | 20.4 | 21.5 | 23.5 | 22.4 | 17.7 | 17.4 | guide: set not in the sim |  |
| 83 | Imperial Plate Leggings (12429) | 17.0 |  |  | 1.5 | 18.6 | 20.1 | 20.1 | 22.0 | 21.3 | 20.2 | 19.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 87 | Shadowcraft Pants (16709) | 14.3 |  |  | 0.8 | 15.1 | 16.6 | 17.3 | 21.6 | 17.3 | 14.9 | 14.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Defias Enforcer's Legguards (276746) | 11.0 |  |  |  | 11.0 | 17.6 | 11.5 | 17.0 | 13.7 | 10.5 | 10.5 | unvalued: set not in the sim |  |
| 135 | Magister's Leggings (16687) | 9.5 |  |  | 1.5 | 11.0 | 17.0 | 10.4 | 13.8 | 12.0 | 10.6 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Cadaverous Leggings (14638) | 12.7 |  |  | 1.2 | 13.9 | 14.4 | 15.0 | 16.5 | 15.5 | 13.5 | 13.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 148 | Kilt of Elements (16668) | 12.6 |  |  | 1.5 | 14.1 | 15.9 | 14.9 | 15.7 | 14.6 | 13.7 | 13.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Stormshroud Pants (15057) | 11.7 |  |  | 1.0 | 12.8 | 14.2 | 15.0 | 15.8 | 14.3 | 11.1 | 11.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 167 | Wildheart Kilt (16719) | 10.8 |  |  | 2.0 | 12.8 | 14.6 | 13.6 | 15.0 | 14.1 | 13.0 | 12.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Dreadmist Leggings (16699) | 9.3 |  |  | 1.5 | 10.8 | 12.2 | 11.3 | 12.7 | 11.3 | 10.7 | 10.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | The Postmaster's Trousers (13389) | 9.0 |  |  | 1.6 | 10.6 | 12.3 | 11.1 | 12.3 | 11.4 | 10.1 | 9.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 218 | Devout Skirt (16694) | 7.6 |  |  | 1.5 | 9.1 | 10.3 | 9.4 | 10.6 | 9.2 | 8.7 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 2208 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 25.1 |  |  | 2.2 | 27.4 | 30.1 | 30.0 | 33.8 | 31.9 | 26.1 | 25.4 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Monolith Sabatons (278439) | 25.3 |  |  |  | 25.3 | 32.8 | 27.3 | 31.7 | 30.7 | 23.0 | 22.7 | top |  |
| 3 | Dreadbound Sabatons (278974) | 26.8 |  |  |  | 26.8 | 29.6 | 29.8 | 32.0 | 31.2 | 26.1 | 25.9 | top |  |
| 4 | Justice Sabatons (273919) | 22.3 |  |  | 2.2 | 24.5 | 26.9 | 26.9 | 30.2 | 28.6 | 23.1 | 22.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Boots of Emerald Lightning (278444) | 19.8 |  |  |  | 19.8 | 28.7 | 20.8 | 27.7 | 24.0 | 18.8 | 18.5 | top |  |
| 6 | Summitrider Footpads (278274) | 16.4 |  |  |  | 16.4 | 28.3 | 15.3 | 21.8 | 19.7 | 16.7 | 16.3 | top |  |
| 7 | Justice Greaves (280926) | 22.9 |  |  | 0.8 | 23.7 | 27.3 | 25.8 | 28.0 | 27.3 | 24.9 | 24.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Ashleaf Treads (278409) | 19.1 |  |  |  | 19.1 | 26.7 | 20.0 | 25.5 | 23.5 | 17.8 | 17.5 | top |  |
| 9 | Soulforge Sabatons (226991) | 20.9 |  |  | 1.5 | 22.4 | 24.2 | 24.3 | 26.6 | 25.7 | 22.4 | 22.0 | top, guide |  |
| 10 | Earthshaker Sabatons (278961) | 20.0 |  |  |  | 20.0 | 22.3 | 22.0 | 26.6 | 24.2 | 21.1 | 20.4 | top |  |
| 11 | Depleted Thorium Sabatons (279263) | 22.1 |  |  |  | 22.1 | 24.6 | 24.1 | 26.5 | 25.8 | 24.2 | 24.0 | top, guide |  |
| 12 | Rootbreaker Boots (278214) | 20.5 |  |  |  | 20.5 | 22.7 | 22.9 | 26.3 | 23.9 | 21.3 | 21.1 | top |  |
| 13 | Pulsewalker Boots (278919) | 18.6 |  |  |  | 18.6 | 20.9 | 21.2 | 25.8 | 22.0 | 18.9 | 18.9 | top |  |
| 14 | Direclaw Greaves (278459) | 21.4 |  |  |  | 21.4 | 25.6 | 23.5 | 25.2 | 25.0 | 22.7 | 22.6 | top |  |
| 15 | Justice Treads (280932) | 21.2 |  |  | 0.4 | 21.6 | 25.0 | 24.1 | 25.6 | 25.5 | 22.5 | 22.1 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 16 | Broodweaver's Sabatons (279496) | 21.5 |  |  |  | 21.5 | 24.2 | 23.3 | 25.1 | 24.7 | 22.4 | 22.0 | top |  |
| 17 | Stillwater Striders (278930) | 17.4 |  |  |  | 17.4 | 19.6 | 20.0 | 25.0 | 20.9 | 17.7 | 17.8 | top |  |
| 18 | Foreststalker Treads (278480) | 16.8 |  |  |  | 16.8 | 18.7 | 19.1 | 23.6 | 20.1 | 17.4 | 17.4 | top |  |
| 19 | Justice Greaves (273911) | 19.1 |  |  | 0.8 | 19.9 | 22.9 | 21.6 | 23.5 | 23.0 | 21.1 | 20.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 20 | Warder's Sabatons (250563) | 19.3 |  |  |  | 19.3 | 20.8 | 21.8 | 23.4 | 22.5 | 17.2 | 17.0 | top, guide |  |
| 21 | Defiler's Plate Greaves (20208) | 17.4 |  |  | 0.9 | 18.2 | 20.1 | 20.3 | 23.2 | 21.2 | 19.1 | 18.9 | top |  |
| 22 | Shalehusk Boots (11787) | 19.1 |  |  |  | 19.1 | 19.6 | 22.4 | 23.2 | 21.4 | 16.5 | 16.6 | top |  |
| 23 | Deathbone Sabatons (14621) | 18.2 |  |  | 1.1 | 19.3 | 20.9 | 21.7 | 23.1 | 22.2 | 15.8 | 15.5 | top, guide |  |
| 24 | Ribsteel Footguards (13259) | 18.1 |  |  |  | 18.1 | 19.6 | 20.0 | 23.1 | 21.1 | 19.2 | 18.9 | top |  |
| 25 | Soulforge Warboots (226974) | 17.9 |  |  | 1.5 | 19.4 | 22.6 | 21.5 | 22.7 | 23.0 | 20.3 | 19.9 | top, guide |  |
| 26 | Bloodmail Boots (14616) | 14.0 |  |  | 1.9 | 15.8 | 22.8 | 16.1 | 20.7 | 18.9 | 15.9 | 15.6 | top |  |
| 27 | Boots of Valor (16734) | 17.6 |  |  | 0.7 | 18.3 | 19.6 | 20.2 | 22.7 | 21.2 | 18.9 | 18.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Grimy Metal Boots (18521) | 18.6 |  |  |  | 18.6 | 20.1 | 21.5 | 22.5 | 21.3 | 17.5 | 17.5 | top |  |
| 31 | Justice Treads (273915) | 17.8 |  |  | 0.4 | 18.2 | 21.3 | 20.4 | 21.6 | 21.6 | 19.0 | 18.6 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 36 | Master Cannoneer Boots (13381) | 18.1 |  |  |  | 18.1 | 20.2 | 20.0 | 21.2 | 19.9 | 17.2 | 16.9 | guide |  |
| 38 | Sapphiron's Scale Boots (13070) | 16.3 |  |  |  | 16.3 | 18.0 | 18.2 | 20.8 | 19.1 | 17.3 | 17.1 | guide |  |
| 45 | Beaststalker's Boots (16675) | 13.7 |  |  | 0.9 | 14.6 | 16.1 | 16.6 | 20.1 | 17.1 | 14.3 | 14.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Lightforge Boots (16725) | 14.7 |  |  | 1.5 | 16.2 | 17.2 | 17.3 | 19.1 | 17.9 | 17.5 | 17.2 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Soulforge Treads (226983) | 14.8 |  |  | 1.5 | 16.4 | 18.3 | 17.6 | 18.8 | 17.6 | 16.4 | 16.0 | set partner |  |
| 56 | Entrenching Boots (22270) | 15.7 |  |  |  | 15.7 | 17.7 | 17.3 | 18.7 | 18.2 | 15.2 | 14.9 | guide |  |
| 64 | Shadowcraft Boots (16711) | 11.7 |  |  | 0.8 | 12.6 | 15.4 | 14.0 | 18.2 | 15.1 | 12.4 | 12.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Imperial Plate Boots (12426) | 12.4 |  |  | 1.5 | 13.9 | 15.1 | 15.0 | 16.4 | 15.9 | 15.1 | 14.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 99 | Blessed Plate Boots (250587) | 11.5 |  |  | 2.1 | 13.6 | 15.0 | 14.7 | 15.7 | 15.4 | 14.6 | 14.4 | set partner |  |
| 107 | Boots of Elements (16670) | 10.6 |  |  | 1.5 | 12.1 | 13.5 | 13.2 | 15.0 | 12.9 | 12.0 | 12.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Cadaverous Walkers (14641) | 9.9 |  |  | 1.2 | 11.1 | 11.5 | 11.7 | 13.3 | 12.7 | 12.2 | 11.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 170 | Dreadmist Sandals (16704) | 8.4 |  |  | 1.5 | 9.9 | 10.8 | 10.5 | 11.8 | 10.9 | 10.4 | 10.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 176 | The Postmaster's Treads (13391) | 8.0 |  |  | 1.6 | 9.6 | 10.9 | 10.2 | 11.3 | 10.8 | 9.6 | 9.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 193 | Wildheart Boots (16715) | 6.5 |  |  | 2.0 | 8.5 | 9.3 | 8.9 | 9.8 | 8.7 | 8.4 | 8.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Defias Enforcer's Prowlers (287021) | 8.0 |  |  |  | 8.0 | 8.3 | 8.3 | 9.6 | 9.2 | 8.7 | 8.5 | unvalued: set not in the sim |  |
| 213 | Magister's Boots (16682) | 6.0 |  |  | 1.5 | 7.5 | 8.7 | 7.8 | 8.6 | 7.8 | 7.1 | 6.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Devout Sandals (16691) | 5.2 |  |  | 1.5 | 6.7 | 7.5 | 6.9 | 7.7 | 6.7 | 6.4 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Stormcloth Boots (10039) | 5.5 |  |  |  | 5.5 | 6.0 | 6.0 | 6.8 | 6.5 | 6.2 | 6.1 | unvalued: set not in the sim |  |

## finger (42 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 11.0 |  |  |  | 11.0 | 19.7 | 10.6 | 17.0 | 14.1 | 11.2 | 11.1 | top |  |
| 2 | Band of Fallen Ambition (280212) | 9.5 |  |  |  | 9.5 | 19.5 | 9.0 | 15.3 | 12.6 | 9.4 | 9.3 | top |  |
| 3 | The Uncertain Circle (278945) | 10.9 |  |  |  | 10.9 | 12.4 | 12.7 | 17.9 | 14.0 | 10.4 | 10.2 | top |  |
| 4 | Signet of Darkhallow (278981) | 10.0 |  |  |  | 10.0 | 17.6 | 9.3 | 12.8 | 12.0 | 10.0 | 9.9 | top |  |
| 5 | Warden's Signet of Vigilance (275984) | 11.6 |  |  |  | 11.6 | 12.4 | 13.4 | 16.9 | 14.7 | 9.2 | 8.8 | top, guide |  |
| 6 | Basaltus' Seal (278269) | 12.6 |  |  |  | 12.6 | 13.8 | 14.9 | 16.3 | 16.5 | 13.3 | 13.5 | top |  |
| 7 | Band of the Bound Wyrm (278395) | 8.7 |  |  |  | 8.7 | 16.4 | 7.8 | 11.9 | 11.0 | 9.3 | 9.2 | top |  |
| 8 | Watcher's Signet of Vigilance (275980) | 10.7 |  |  |  | 10.7 | 11.6 | 12.5 | 15.8 | 13.7 | 8.2 | 7.8 | top |  |
| 9 | Purified Loop (278927) | 12.6 |  |  |  | 12.6 | 14.4 | 14.3 | 15.6 | 15.2 | 11.0 | 11.0 | top |  |
| 10 | Nordrassil's Ward (279518) | 11.8 |  |  |  | 11.8 | 12.5 | 13.6 | 15.2 | 14.3 | 10.0 | 9.9 | top, current |  |
| 11 | Cutthroat's Signet (272408) | 8.7 |  |  |  | 8.7 | 14.8 | 8.8 | 13.7 | 11.1 | 8.6 | 8.6 | top, guide |  |
| 12 | Don Julio's Band (19325) | 8.3 |  |  |  | 8.3 | 14.4 | 7.6 | 11.4 | 10.3 | 9.0 | 8.9 | top, guide |  |
| 13 | Tracker's Signet of Vigilance (275975) | 9.6 |  |  |  | 9.6 | 10.4 | 11.2 | 14.3 | 12.4 | 7.3 | 7.0 | top |  |
| 14 | Ring of Last Light (278311) | 8.4 |  |  |  | 8.4 | 13.9 | 8.2 | 11.6 | 10.6 | 9.4 | 9.3 | top |  |
| 15 | Warden's Signet of Ferocity (275981) | 8.3 |  |  |  | 8.3 | 13.9 | 7.4 | 11.1 | 10.2 | 8.8 | 8.6 | top, guide |  |
| 16 | Ring of Root and Star (278506) | 9.1 |  |  |  | 9.1 | 10.2 | 10.4 | 13.9 | 11.9 | 8.1 | 7.7 | top |  |
| 17 | Nighthunt Signet (278547) | 10.0 |  |  |  | 10.0 | 12.0 | 11.3 | 13.4 | 12.2 | 10.2 | 10.1 | top |  |
| 18 | Rune Band of Wizardry (22339) | 7.3 |  |  |  | 7.3 | 13.4 | 6.7 | 10.0 | 9.2 | 8.0 | 8.0 | top, guide |  |
| 19 | Watcher's Signet of Ferocity (275976) | 7.5 |  |  |  | 7.5 | 13.0 | 6.5 | 10.2 | 9.2 | 8.0 | 7.8 | top |  |
| 20 | Warden's Signet of Brilliance (275982) | 10.1 |  |  |  | 10.1 | 11.8 | 11.1 | 12.6 | 12.1 | 11.4 | 11.4 | top, guide |  |
| 21 | Drakeclaw Band of Eluding (10795, suffix 1769) | 8.7 |  |  |  | 8.7 | 9.1 | 11.3 | 12.3 | 10.1 | 4.6 | 4.9 | top, guide |  |
| 22 | Tracker's Signet of Ferocity (275972) | 6.6 |  |  |  | 6.6 | 12.1 | 5.7 | 9.1 | 8.3 | 7.0 | 6.9 | top |  |
| 23 | Initiate's Signet of Vigilance (275971) | 7.9 |  |  |  | 7.9 | 8.7 | 9.2 | 12.1 | 10.3 | 5.8 | 5.5 | top |  |
| 24 | Channeler's Ring (272406) | 5.2 |  |  |  | 5.2 | 11.7 | 4.3 | 7.1 | 6.7 | 4.6 | 4.5 | top |  |
| 25 | Initiate's Signet of Ferocity (275968) | 6.2 |  |  |  | 6.2 | 11.6 | 5.2 | 8.6 | 7.7 | 6.5 | 6.4 | top |  |
| 26 | Venomvessel Ring (280015) | 5.7 |  |  |  | 5.7 | 11.6 | 4.7 | 8.3 | 6.9 | 6.1 | 5.9 | guide |  |
| 28 | Ring of Awareness (272409) | 8.6 |  |  |  | 8.6 | 9.3 | 10.3 | 11.3 | 10.6 | 6.0 | 5.9 | top, guide |  |
| 29 | Myrmidon's Signet (2246) | 8.0 |  |  |  | 8.0 | 8.9 | 9.0 | 11.2 | 9.8 | 8.8 | 8.7 | top |  |
| 30 | Ring of Violet Diamonds (278921) | 7.7 |  |  |  | 7.7 | 10.3 | 8.6 | 11.1 | 10.2 | 7.4 | 7.1 | current |  |
| 32 | Watcher's Signet of Brilliance (275977) | 8.6 |  |  |  | 8.6 | 10.1 | 9.4 | 10.7 | 10.3 | 9.6 | 9.7 | top |  |
| 34 | Ezra's Seal of Authenticity (276396) | 8.0 |  |  |  | 8.0 | 8.5 | 9.6 | 10.5 | 9.6 | 6.5 | 6.5 | top, guide |  |
| 35 | Blackstone Ring (17713) | 5.0 |  |  |  | 5.0 | 10.5 | 4.0 | 7.1 | 6.4 | 5.2 | 5.1 | guide |  |
| 36 | Band of the Steadfast Hero (22331) | 8.0 |  |  |  | 8.0 | 8.5 | 9.4 | 10.5 | 9.7 | 6.1 | 6.1 | top, guide |  |
| 37 | Ring of Feral Hunger (279512) | 8.2 |  |  |  | 8.2 | 10.0 | 9.0 | 10.2 | 10.1 | 8.7 | 8.6 | top |  |
| 40 | Dragonslayer's Signet (18403) | 7.8 |  |  |  | 7.8 | 9.4 | 8.4 | 9.7 | 9.3 | 8.1 | 8.1 | top |  |
| 41 | Don Mauricio's Band of Domination (22433) | 7.7 |  |  |  | 7.7 | 9.0 | 8.4 | 9.7 | 9.2 | 8.7 | 8.7 | top, guide |  |
| 46 | Naglering (11669) | 6.7 | 0.7 |  |  | 7.4 | 7.6 | 8.4 | 9.3 | 8.7 | 6.1 | 6.1 | guide |  |
| 47 | Band of Flesh (13373) | 6.7 |  |  |  | 6.7 | 7.2 | 7.5 | 9.0 | 8.2 | 7.6 | 7.4 | guide |  |
| 62 | Ouroboros Ring (260216) | 6.2 |  |  |  | 6.2 | 6.7 | 6.8 | 7.8 | 7.5 | 7.1 | 7.0 | guide |  |
| 71 | Blood of the Martyr (17045) | 6.1 |  |  |  | 6.1 | 7.2 | 6.6 | 7.4 | 7.3 | 6.2 | 6.1 | guide |  |
| 76 | The Postmaster's Seal (13392) | 4.8 |  |  | 1.6 | 6.4 | 7.2 | 6.7 | 7.4 | 6.6 | 6.5 | 6.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Defender's Grip Stabilizer (272440) | 7.2 | 2.8 |  |  | 10.0 | 10.4 | 11.8 | 12.3 | 11.5 | 5.3 | 5.3 | top, guide | yes |
| 2 | Arena Grand Master (19024) | 4.1 | 6.6 |  |  | 10.7 | 10.6 | 12.1 | 12.0 | 11.0 | 8.3 | 8.5 | top, guide |  |
| 3 | Onyxia Blood Talisman (18406) | 8.4 |  |  |  | 8.4 | 8.6 | 10.5 | 11.5 | 9.5 | 3.0 | 3.0 | top, current |  |
| 4 | Vigilance Charm (18370) | 1.0 | 10.0 |  |  | 11.0 | 11.5 | 11.2 | 11.3 | 11.4 | 11.2 | 11.2 | top |  |
| 5 | Frostwolf Insignia Rank 6 (17909) | 8.2 |  |  |  | 8.2 | 8.0 | 11.1 | 10.8 | 9.0 | 3.4 | 3.9 | top, current: unmodelled use | yes |
| 6 | Seed of Eternity (278208) | 8.4 |  |  |  | 8.4 | 8.7 | 10.0 | 11.0 | 10.1 | 5.2 | 5.1 | top |  |
| 7 | The Lion Horn of Stormwind (14557) | 4.4 | 5.0 |  |  | 9.4 | 9.7 | 10.6 | 10.8 | 10.4 | 6.5 | 6.5 | top, guide |  |
| 8 | Cannonball Runner (13382) | 1.2 | 6.5 |  |  | 7.7 | 10.4 | 7.2 | 8.5 | 8.2 | 7.7 | 7.7 | top |  |
| 9 | Defiler's Talisman (20072) | 3.4 | 5.6 |  |  | 9.0 | 9.0 | 9.2 | 10.0 | 9.6 | 9.5 | 9.4 | top |  |
| 10 | Prism of Duality (278304) | 2.8 | 0.1 |  |  | 2.9 | 9.3 | 1.6 | 4.7 | 4.0 | 2.9 | 2.8 | top |  |
| 11 | Ankh of Life (1713) | 0.0 | 8.7 |  |  | 8.8 | 8.7 | 8.6 | 8.7 | 8.1 | 8.6 | 8.6 | top |  |
| 12 | Left Tusk of Umbrinoth (278990) | 2.6 |  |  |  | 2.6 | 8.5 | 1.4 | 4.3 | 3.6 | 2.6 | 2.5 | top |  |
| 13 | Adaptive Combat Assistant (272437) | 1.9 | 3.7 |  |  | 5.7 | 6.3 | 6.0 | 8.2 | 6.9 | 5.3 | 5.0 | top, guide |  |
| 14 | Major Recombobulator (18637) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top |  |
| 15 | Defiler's Talisman (21115) | 2.8 | 4.4 |  |  | 7.2 | 7.2 | 7.4 | 8.0 | 7.7 | 7.6 | 7.6 | top |  |
| 16 | Smolderweb's Eye (13213) | 2.6 |  |  |  | 2.6 | 7.9 | 1.6 | 4.1 | 3.5 | 2.5 | 2.4 | top, guide |  |
| 17 | Lifestone (833) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | top |  |
| 18 | The Hanging Thread (278939) | 5.5 |  |  |  | 5.5 | 6.3 | 6.0 | 6.4 | 7.3 | 5.8 | 5.8 | top |  |
| 19 | Darkmoon Card: Heroism (19287) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | top |  |
| 20 | Blackhand's Breadth (13965) | 2.5 | 3.7 |  |  | 6.2 | 6.9 | 6.4 | 6.9 | 6.6 | 6.5 | 6.6 | top |  |
| 21 | Chained Essence of Eranikus (10455) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | top |  |
| 22 | Behemoth Bones (280065) | 1.7 | 4.8 |  |  | 6.5 | 6.7 | 6.3 | 6.5 | 6.6 | 6.4 | 6.3 | top |  |
| 24 | Mark of Tyranny (13966) | 4.1 | 0.1 |  |  | 4.1 | 4.0 | 5.6 | 5.5 | 4.5 | 1.8 | 2.0 | top, guide |  |
| 25 | Smotts' Compass (4130) | 4.1 |  |  |  | 4.1 | 4.0 | 5.6 | 5.4 | 4.5 | 1.7 | 2.0 | guide |  |
| 26 | Frostwolf Insignia Rank 3 (17906) | 4.1 |  |  |  | 4.1 | 4.0 | 5.6 | 5.4 | 4.5 | 1.7 | 2.0 | unvalued: unmodelled use |  |
| 27 | Frostwolf Insignia Rank 4 (17907) | 4.1 |  |  |  | 4.1 | 4.0 | 5.6 | 5.4 | 4.5 | 1.7 | 2.0 | unvalued: unmodelled use |  |
| 28 | Frostwolf Insignia Rank 5 (17908) | 4.1 |  |  |  | 4.1 | 4.0 | 5.6 | 5.4 | 4.5 | 1.7 | 2.0 | unvalued: unmodelled use |  |
| 29 | Weakness Analyzer (272438) | 4.0 | 0.5 |  |  | 4.5 | 5.5 | 4.9 | 5.2 | 5.3 | 4.9 | 5.0 | top |  |
| 32 | Mark of Resolution (17759) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | top |  |
| 34 | Shen'dralar Relic (277559) | 3.5 |  |  |  | 3.5 | 3.9 | 4.0 | 4.4 | 4.4 | 3.9 | 3.9 | guide |  |
| 36 | Flamebreak Talisman (280071) | 0.0 | 4.2 |  |  | 4.2 | 4.3 | 4.2 | 4.3 | 4.2 | 4.3 | 4.2 | top |  |
| 40 | Briarwood Reed (12930) | 3.3 |  |  |  | 3.3 | 4.1 | 3.7 | 3.9 | 4.0 | 3.6 | 3.7 | guide |  |
| 45 | Guardian Talisman (1490) | 2.5 |  |  |  | 2.5 | 2.5 | 2.7 | 3.3 | 3.0 | 3.0 | 2.9 | guide |  |
| 47 | Ultra-Flash Shadow Reflector (18639) | 1.6 |  |  |  | 1.6 | 2.4 | 2.2 | 1.6 | 3.1 | 1.5 | 1.6 | unvalued: unmodelled use |  |
| 50 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | guide |  |
| 51 | Force of Will (11810) | 2.2 | 0.1 |  |  | 2.3 | 2.4 | 2.9 | 3.0 | 2.8 | 0.8 | 0.8 | guide |  |
| 58 | Smoking Heart of the Mountain (11811) | 0.9 | 0.7 |  |  | 1.6 | 1.9 | 1.9 | 1.7 | 2.1 | 1.5 | 1.5 | guide |  |
| 63 | Heart of Wyrmthalak (22321) | 0.0 | 1.7 |  |  | 1.7 | 1.7 | 1.7 | 1.8 | 1.7 | 1.7 | 1.7 | guide |  |
| 82 | Heart of Noxxion (17744) | 0.5 |  |  |  | 0.5 | 0.5 | 0.7 | 0.6 | 0.5 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 86 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.2 | 0.0 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 90 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 116 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 118 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (38 of 666 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 20.8 |  | -6.2 |  | 14.5 | 19.8 | 16.5 | 18.0 | 18.2 | 15.4 | 15.7 | top, guide |  |
| 2 | Blade of Necromancy (22332) | 16.0 |  |  |  | 16.0 | 19.7 | 17.7 | 18.8 | 19.2 | 17.4 | 17.7 | top, current |  |
| 3 | Flurry Axe (871) | 0.0 | 13.9 | 0.5 |  | 14.4 | 14.4 | 14.4 | 14.4 | 14.4 | 14.4 | 14.4 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 13.8 |  | -8.9 |  | 4.9 | 7.6 | 6.2 | 7.6 | 7.3 | 6.2 | 6.4 | top, guide |  |
| 4 | Dimensional Blade of the Sorcerer (15219, suffix 990629) | 13.7 |  | -8.9 |  | 4.8 | 7.9 | 6.1 | 7.3 | 7.6 | 5.7 | 5.8 | top |  |
| 5 | Hanzo Sword (8190) | 0.0 | 3.4 | 1.2 |  | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 11.5 |  | -13.3 |  | -1.8 | 0.5 | -0.7 | 0.5 | 0.3 | -0.7 | -0.6 | top |  |
| 6 | Rune Sword of the Sorcerer (15216, suffix 990613) | 11.4 |  | -13.3 |  | -1.9 | 0.7 | -0.8 | 0.2 | 0.4 | -1.2 | -1.1 | top |  |
| 7 | Swiftstrike Cudgel (11964) | 3.4 |  | -8.0 |  | -4.7 | -0.1 | -5.2 | -2.4 | -3.5 | -4.8 | -4.9 | top |  |
| 8 | Eluvi'tor (284042) | 0.0 |  | -1.1 |  | -1.1 | -1.1 | -1.1 | -1.1 | -1.5 | -1.2 | -1.2 | top |  |
| 9 | The Jaw Breaker (22322) | 2.8 |  | -4.7 |  | -1.9 | -1.2 | -1.7 | -1.2 | -1.5 | -1.7 | -1.6 | top |  |
| 10 | Masterwork Stormhammer (12794) | 0.0 | 3.8 | -5.4 |  | -1.6 | -1.6 | -1.6 | -1.6 | -1.6 | -1.6 | -1.6 | top |  |
| 11 | Grave Scepter (15863) | 10.7 |  | -15.2 |  | -4.5 | -1.7 | -3.4 | -2.7 | -2.6 | -4.1 | -3.9 | top, guide |  |
| 12 | Bone Slicing Hatchet (18737) | 5.2 |  | -12.7 |  | -7.5 | -6.8 | -6.5 | -4.5 | -6.3 | -7.7 | -7.7 | top |  |
| 13 | Soul Breaker (13408) | 0.0 | 3.4 | -8.3 |  | -4.9 | -4.9 | -4.9 | -4.9 | -4.9 | -4.9 | -4.9 | top |  |
| 14 | Silent Fang (13953) | 0.0 |  | -5.9 |  | -5.9 | -5.9 | -5.9 | -5.9 | -5.9 | -5.9 | -5.9 | top, unvalued: unmodelled chance on hit |  |
| 15 | Amalgamation Splitter (280207) | 6.7 | 10.4 | -27.5 |  | -10.5 | -9.8 | -9.3 | -7.0 | -9.0 | -10.5 | -10.5 | top |  |
| 16 | Riftbite (278665) | 0.0 |  | -11.4 |  | -11.4 | -11.4 | -11.4 | -11.4 | -11.4 | -11.4 | -11.4 | top |  |
| 17 | Quel'Serrar (18348) | 3.7 | 10.4 | -27.6 |  | -13.5 | -13.5 | -13.3 | -12.4 | -12.8 | -12.9 | -13.0 | top |  |
| 18 | Mirah's Song (15806) | 3.6 |  | -20.7 |  | -17.1 | -16.3 | -16.4 | -15.0 | -16.1 | -17.2 | -17.2 | top |  |
| 19 | Talon of Tor'Rel (280012) | 2.2 |  | -18.6 |  | -16.4 | -16.3 | -16.4 | -15.9 | -16.0 | -16.2 | -16.2 | top |  |
| 20 | Eventide Blade (278221) | 24.2 |  | -47.1 |  | -22.8 | -17.1 | -20.3 | -18.4 | -18.0 | -20.7 | -20.1 | top |  |
| 21 | Beastbreaker (278222) | 2.9 |  | -21.5 |  | -18.7 | -18.6 | -18.6 | -18.1 | -18.2 | -18.4 | -18.5 | top |  |
| 24 | Fist of Stone (17733) | 3.1 |  | -24.8 |  | -21.7 | -21.7 | -21.5 | -20.8 | -21.3 | -21.3 | -21.3 | unvalued: unmodelled chance on hit |  |
| 31 | Fist of Stone (17943) | 0.7 |  | -25.0 |  | -24.3 | -24.3 | -24.2 | -24.2 | -24.2 | -24.2 | -24.3 | unvalued: unmodelled chance on hit |  |
| 34 | Iceblade Hacker (13952) | 0.0 | 31.8 | -59.2 |  | -27.5 | -27.5 | -27.5 | -27.5 | -27.5 | -27.5 | -27.5 | guide |  |
| 37 | Greenhammer (279261) | 8.1 |  | -42.9 |  | -34.8 | -29.1 | -35.1 | -30.7 | -32.6 | -34.6 | -34.7 | guide |  |
| 48 | Fist of the Damned (10804) | 1.1 |  | -37.8 |  | -36.7 | -36.6 | -36.4 | -36.3 | -36.4 | -37.4 | -37.4 | unvalued: unmodelled chance on hit |  |
| 51 | Hammer of the Fallen Thane (227935) | 17.1 |  | -58.6 |  | -41.5 | -37.1 | -39.5 | -38.4 | -37.7 | -40.5 | -40.3 | guide: unmodelled chance on hit |  |
| 56 | Jang'thraze the Protector (9380) | 0.0 |  | -38.0 |  | -38.0 | -38.0 | -38.0 | -38.0 | -38.0 | -38.0 | -38.0 | unvalued: unmodelled use, chance on hit |  |
| 57 | Jang'thraze the Protector (11086) | 0.0 |  | -38.0 |  | -38.0 | -38.0 | -38.0 | -38.0 | -38.0 | -38.0 | -38.0 | unvalued: unmodelled use, chance on hit |  |
| 63 | Ironwood Blade (279259) | 6.6 |  | -52.3 |  | -45.8 | -40.1 | -46.5 | -43.0 | -43.9 | -45.1 | -45.2 | guide |  |
| 64 | Mastersmith's Hammer (18048) | 20.3 |  | -69.8 |  | -49.5 | -40.7 | -48.8 | -44.5 | -45.0 | -47.8 | -47.6 | guide |  |
| 81 | Elderwild Construction Hammer (281586) | 18.0 |  | -69.3 |  | -51.4 | -47.4 | -49.7 | -48.1 | -48.0 | -50.3 | -50.1 | guide |  |
| 84 | Arbiter's Blade (11784) | 17.5 |  | -73.1 |  | -55.6 | -48.5 | -54.8 | -51.5 | -51.7 | -54.3 | -54.2 | guide |  |
| 133 | Serenity (12781) | 0.0 |  | -72.7 |  | -72.7 | -72.7 | -72.7 | -72.7 | -72.7 | -72.7 | -72.7 | unvalued: unmodelled chance on hit |  |
| 145 | Mass of McGowan (13006) | 3.8 |  | -81.4 |  | -77.5 | -77.0 | -77.1 | -76.3 | -76.6 | -76.9 | -76.9 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -84.2 |  | -84.2 | -84.2 | -84.2 | -84.2 | -84.2 | -84.2 | -84.2 | unvalued: unmodelled chance on hit |  |

## offhand (51 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 71.6 |  |  |  | 71.6 | 83.2 | 77.4 | 83.6 | 83.8 | 78.4 | 77.9 | top, top shield, current |  |
| 2 | Barrow Bastion (278992) | 69.2 |  |  |  | 69.2 | 73.6 | 77.6 | 81.0 | 79.9 | 71.1 | 71.0 | top, top shield |  |
| 3 | Bulwark of Lost Seasons (278216) | 69.4 |  |  |  | 69.4 | 74.4 | 77.0 | 80.7 | 80.7 | 73.6 | 73.2 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 65.8 |  |  |  | 65.8 | 71.3 | 72.3 | 76.3 | 76.4 | 73.0 | 72.6 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 61.4 |  |  |  | 61.4 | 66.1 | 68.0 | 71.3 | 72.7 | 69.8 | 69.8 | top, top shield, guide |  |
| 6 | Intricately Runed Shield (18696) | 57.0 |  |  |  | 57.0 | 61.6 | 63.1 | 65.9 | 67.4 | 64.7 | 64.7 | top, top shield, guide |  |
| 7 | Draconian Deflector (12602) | 57.6 |  |  |  | 57.6 | 61.8 | 64.2 | 67.2 | 67.1 | 59.7 | 59.4 | top, top shield, guide |  |
| 8 | Barrier Shield (18499) | 58.2 |  |  |  | 58.2 | 64.6 | 65.3 | 66.0 | 66.7 | 60.7 | 60.8 | top, top shield, guide |  |
| 9 | Bloodfur Bulwark (280063) | 58.2 |  |  |  | 58.2 | 64.3 | 65.0 | 66.2 | 66.3 | 60.2 | 60.1 | top, top shield, guide |  |
| 10 | Masterwork Shield of Blocking (10271, suffix 1678) | 57.1 |  |  |  | 57.1 | 65.4 | 64.3 | 63.6 | 62.4 | 52.7 | 52.6 | top, top shield |  |
| 11 | Hyperion Shield of Blocking (10367, suffix 1678) | 57.1 |  |  |  | 57.1 | 65.4 | 64.3 | 63.6 | 62.4 | 52.7 | 52.6 | top, top shield |  |
| 12 | Exalted Shield of Blocking (14982, suffix 1678) | 57.1 |  |  |  | 57.1 | 65.4 | 64.3 | 63.6 | 62.4 | 52.7 | 52.6 | top, top shield |  |
| 13 | Draconian Aegis of the Legion (22336) | 56.0 |  |  |  | 56.0 | 60.8 | 61.6 | 64.5 | 65.1 | 62.1 | 61.8 | top, top shield, guide |  |
| 14 | Skullflame Shield (1168) | 52.9 | 3.1 |  |  | 56.1 | 60.5 | 61.5 | 63.6 | 64.9 | 61.5 | 61.2 | top, top shield, guide |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1678) | 56.3 |  |  |  | 56.3 | 64.6 | 63.5 | 62.7 | 61.4 | 51.9 | 51.7 | top, top shield |  |
| 16 | Darrowshire Strongguard (14002) | 55.5 |  |  |  | 55.5 | 59.5 | 61.6 | 64.3 | 64.4 | 59.3 | 59.0 | top, guide |  |
| 17 | Avalanchion's Stony Hide (18673) | 54.5 |  |  |  | 54.5 | 58.4 | 60.1 | 63.2 | 63.9 | 61.4 | 61.1 | top, top shield |  |
| 18 | Antique Bulwark (281637) | 54.3 |  |  |  | 54.3 | 58.1 | 60.3 | 63.4 | 63.2 | 56.9 | 56.5 | top |  |
| 19 | Observer's Shield (18485) | 53.6 |  |  |  | 53.6 | 63.3 | 57.5 | 62.6 | 62.7 | 58.3 | 57.8 | top, guide |  |
| 20 | Petrified Bark Shield (18352) | 53.2 |  |  |  | 53.2 | 57.4 | 59.1 | 61.2 | 62.8 | 60.3 | 60.3 | top |  |
| 21 | Sacred Protector (16998) | 54.1 |  |  |  | 54.1 | 58.3 | 59.3 | 62.4 | 62.8 | 59.5 | 59.0 | top, guide |  |
| 22 | Rattlecage Buckler (14528) | 53.6 |  |  |  | 53.6 | 58.5 | 59.0 | 61.4 | 62.7 | 58.6 | 58.2 | top |  |
| 23 | Raptorscale Bulwark (280014) | 54.2 |  |  |  | 54.2 | 58.4 | 60.0 | 62.6 | 62.5 | 58.0 | 57.8 | top |  |
| 25 | Plague Defiled Buckler (276456) | 53.4 |  |  |  | 53.4 | 57.7 | 58.8 | 61.4 | 61.9 | 59.0 | 58.7 | top |  |
| 28 | Dreadguard's Protector (18756) | 52.5 |  |  |  | 52.5 | 57.1 | 57.8 | 60.6 | 61.2 | 58.4 | 58.0 | top |  |
| 29 | Argent Defender (13243) | 52.4 |  |  |  | 52.4 | 56.1 | 57.5 | 60.3 | 60.7 | 58.1 | 57.8 | top, guide |  |
| 30 | Demon Guard of Blocking (10366, suffix 1675) | 53.1 |  |  |  | 53.1 | 60.3 | 59.6 | 59.6 | 58.8 | 51.0 | 50.8 | top |  |
| 36 | Heroic Guard of Blocking (15887, suffix 1675) | 52.6 |  |  |  | 52.6 | 59.7 | 59.0 | 58.9 | 58.2 | 50.4 | 50.3 | top |  |
| 39 | Garrett Family Crest (13083) | 51.0 |  |  |  | 51.0 | 55.2 | 56.1 | 59.0 | 58.2 | 55.6 | 55.3 | guide |  |
| 55 | Blackskull Shield (1169) | 46.1 |  |  |  | 46.1 | 49.9 | 50.8 | 54.9 | 54.2 | 50.4 | 49.7 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 6.3 |  |  |  | 6.3 | 6.9 | 7.3 | 9.4 | 7.8 | 6.5 | 6.5 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 6.3 |  |  |  | 6.3 | 6.9 | 7.3 | 9.4 | 7.8 | 6.5 | 6.5 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 6.3 |  |  |  | 6.3 | 6.9 | 7.3 | 9.4 | 7.8 | 6.5 | 6.5 | top held |  |
| 95 | Despair's End (278405) | 7.5 |  |  |  | 7.5 | 8.7 | 8.0 | 9.1 | 9.0 | 7.6 | 7.5 | top held |  |
| 96 | Skull of Burning Shadows (13524) | 3.2 |  |  |  | 3.2 | 9.0 | 2.4 | 4.8 | 4.9 | 3.1 | 3.1 | top held |  |
| 97 | Tome of the Darkspear Prophecy (272087) | 7.0 |  |  |  | 7.0 | 7.8 | 7.6 | 8.7 | 8.4 | 7.6 | 7.4 | top held |  |
| 98 | Elegant Scepter of the Monkey (15940, suffix 611) | 5.8 |  |  |  | 5.8 | 6.3 | 6.7 | 8.6 | 7.0 | 5.9 | 5.9 | top held |  |
| 99 | Bonecaster's Star of the Monkey (15986, suffix 611) | 5.8 |  |  |  | 5.8 | 6.3 | 6.7 | 8.6 | 7.0 | 5.9 | 5.9 | top held |  |
| 100 | Astral Orb of the Monkey (15987, suffix 611) | 5.8 |  |  |  | 5.8 | 6.3 | 6.7 | 8.6 | 7.0 | 5.9 | 5.9 | top held |  |
| 101 | Resplendent Orb of the Monkey (15988, suffix 611) | 5.8 |  |  |  | 5.8 | 6.3 | 6.7 | 8.6 | 7.0 | 5.9 | 5.9 | top held |  |
| 102 | Tome of Knowledge (13385) | 5.9 |  |  |  | 5.9 | 7.1 | 6.8 | 8.4 | 7.3 | 5.7 | 5.7 | top held |  |
| 103 | Tome of the Lost (22253) | 6.7 |  |  |  | 6.7 | 8.0 | 7.3 | 8.0 | 8.0 | 7.0 | 7.0 | top held |  |
| 104 | Therazane's Touch (19315) | 6.4 |  |  |  | 6.4 | 7.9 | 7.1 | 7.6 | 7.7 | 7.0 | 7.1 | top held |  |
| 105 | Scepter of Interminable Focus (22329) | 4.1 |  |  |  | 4.1 | 7.9 | 3.8 | 5.6 | 4.7 | 3.8 | 3.8 | top held |  |
| 106 | Lei of the Lifegiver (19312) | 5.8 |  |  |  | 5.8 | 7.3 | 7.0 | 7.4 | 7.8 | 6.6 | 6.4 | top held |  |
| 107 | Brightly Glowing Stone (18523) | 6.2 |  |  |  | 6.2 | 6.7 | 6.7 | 7.8 | 7.4 | 7.0 | 6.9 | top held |  |
| 114 | Faintly Glowing Orb (279912) | 6.1 |  |  |  | 6.1 | 6.7 | 6.6 | 7.6 | 6.9 | 6.8 | 6.8 | top held |  |
| 115 | Cloud Stone (17737) | 2.5 |  |  |  | 2.5 | 7.3 | 1.7 | 3.8 | 3.3 | 2.2 | 2.1 | top held |  |
| 133 | Furbolg Medicine Pouch (16768) | 2.8 |  |  |  | 2.8 | 2.8 | 3.0 | 3.7 | 3.4 | 3.3 | 3.2 | unvalued: unmodelled use |  |
| 146 | Testament of Hope (13315) | 1.3 |  |  |  | 1.3 | 1.6 | 1.4 | 1.6 | 1.3 | 1.4 | 1.4 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -4.1 |  |  |  | -4.1 | -4.6 | -5.3 | -7.1 | -6.0 | -4.1 | -4.2 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 5.4 |  |  |  | 5.4 | 6.1 | 6.6 | 6.7 | 8.0 | 8.0 | 8.4 | top, current |  |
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

