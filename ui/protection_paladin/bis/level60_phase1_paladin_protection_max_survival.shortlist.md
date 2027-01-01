# Shortlist: paladin_protection_max_survival

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a4c0b72651829f4f7960`, in 6m28s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.3% (below 8% hit), Defense 434.0 (below 440 Defense), miss+dodge+parry+block 69.1% (below uncrushable).

Final set: hit 7.3% (below 8% hit), Defense 440.0 (at 440 Defense), miss+dodge+parry+block 68.9% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 8.0652, SpellHaste -7.6250, Hit 7.3665, Parry 6.9685, Crit 6.0271, Block 4.1610
- below 8% hit: Hit 12.2445, SpellHaste -10.1021, Dodge 8.7784, Parry 7.9208, Block 5.5797, Expertise 5.5101
- above 8% hit: SpellHaste -9.7815, Parry 7.2255, Dodge 6.9187, Crit 5.0261, Hit 2.7666, Block 1.7653
- below 440 Defense: Dodge 11.6137, Parry 11.3538, Expertise 7.9213, Crit 6.7122, SpellHaste -6.2000, Block 5.4827
- above 440 Defense: Dodge 14.1489, Parry 13.1704, Expertise 7.9303, Hit 6.7422, Crit 4.8592, Block 4.1288
- below uncrushable: Hit 5.3286, SpellHaste -5.1448, Expertise 4.6223, Crit 4.4465, Dodge 3.5393, Parry 3.5388
- above uncrushable: SpellHaste -5.9794, Crit 5.2967, Hit 5.2794, Dodge 2.9379, Parry 2.8798, Expertise 2.2412

## head (50 of 2530 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 85.5 |  |  | 10.2 | 95.7 | 90.5 | 63.2 | 85.8 | 92.5 | 75.3 | 75.2 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Vanguard Greathelm (279490) | 83.7 |  |  |  | 83.7 | 74.9 | 52.5 | 68.7 | 79.8 | 70.5 | 70.0 | top |  |
| 3 | Helm of the Unbreakable (278315) | 75.7 |  |  |  | 75.7 | 71.5 | 43.6 | 71.4 | 80.7 | 65.9 | 61.4 | top |  |
| 4 | Crown of the Crescent Hunt (278302) | 63.6 |  |  |  | 63.6 | 73.7 | 42.5 | 52.4 | 79.9 | 52.9 | 52.8 | top |  |
| 5 | Judgement Crown (16955) | 73.2 |  |  |  | 73.2 | 65.0 | 47.9 | 56.1 | 66.1 | 66.4 | 65.7 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 6 | Soulforge Faceguard (226989) | 68.5 |  |  | 2.8 | 71.2 | 63.6 | 43.8 | 56.5 | 65.9 | 60.4 | 61.4 | top, guide |  |
| 7 | Stalwart Helm (250599) | 65.7 |  |  |  | 65.7 | 69.8 | 41.8 | 50.1 | 60.2 | 58.8 | 56.9 | top, guide |  |
| 8 | Greathelm of the Colossus (278258) | 67.8 |  |  |  | 67.8 | 66.2 | 37.6 | 49.9 | 60.2 | 60.5 | 59.4 | top |  |
| 9 | Helm of the Empty Vessel (278432) | 67.8 |  |  |  | 67.8 | 63.4 | 39.9 | 57.6 | 66.2 | 63.2 | 60.6 | top |  |
| 10 | Mask of the Dreadmother (278936) | 54.5 |  |  |  | 54.5 | 54.6 | 34.2 | 52.4 | 66.6 | 43.0 | 40.7 | top |  |
| 11 | Justice Crown (280930) | 65.7 |  |  | 0.6 | 66.3 | 59.5 | 42.4 | 51.4 | 59.4 | 61.1 | 60.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Enriched Thorium Helm (250597) | 65.6 |  |  |  | 65.6 | 58.7 | 42.5 | 56.4 | 64.8 | 54.3 | 53.2 | top, guide |  |
| 13 | Thaloruun, Crown of the Wild King (278488) | 51.7 |  |  |  | 51.7 | 52.7 | 34.3 | 51.8 | 65.3 | 47.1 | 43.8 | top |  |
| 14 | Crown of Vigilance (278451) | 65.2 |  |  |  | 65.2 | 54.9 | 42.5 | 50.7 | 56.9 | 56.4 | 59.4 | top |  |
| 15 | Howling Peak Helm (279515) | 50.6 |  |  |  | 50.6 | 53.1 | 36.1 | 42.7 | 64.4 | 43.1 | 43.7 | top |  |
| 16 | Helm of Awareness (18313) | 57.5 |  |  |  | 57.5 | 53.5 | 38.5 | 53.0 | 64.3 | 43.1 | 42.5 | top |  |
| 17 | Mask of Festering Madness (278237) | 49.3 |  |  |  | 49.3 | 59.4 | 33.0 | 40.9 | 64.0 | 40.5 | 39.3 | top |  |
| 18 | Helm of the Executioner (22411) | 62.6 |  |  |  | 62.6 | 64.0 | 33.7 | 44.9 | 55.3 | 53.9 | 53.7 | top, guide |  |
| 19 | Soulforge Greathelm (226976) | 61.0 |  |  | 2.8 | 63.8 | 54.6 | 42.3 | 51.1 | 56.5 | 57.1 | 58.2 | top |  |
| 20 | Hood of Fractured Halls (278972) | 52.4 |  |  |  | 52.4 | 63.4 | 31.2 | 42.4 | 61.7 | 44.7 | 43.4 | top |  |
| 21 | Justice Headpiece (280936) | 61.8 |  |  | 1.0 | 62.8 | 55.6 | 40.0 | 47.4 | 55.5 | 55.8 | 56.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 22 | Outlaw's Collar (279253) | 54.9 |  |  |  | 54.9 | 52.7 | 35.6 | 46.6 | 62.5 | 45.1 | 45.8 | top |  |
| 23 | Crown of the Blackmaw (278960) | 62.5 |  |  |  | 62.5 | 53.3 | 37.7 | 48.2 | 54.5 | 55.2 | 55.6 | top |  |
| 24 | Roostkeeper's Visage (278273) | 55.5 |  |  |  | 55.5 | 54.1 | 30.2 | 56.6 | 62.4 | 45.8 | 41.1 | top |  |
| 25 | Lionheart Helm (12640) | 62.3 |  |  |  | 62.3 | 61.9 | 39.6 | 50.6 | 55.2 | 52.8 | 54.0 | top, guide |  |
| 26 | Enchanted Thorium Helm (12620) | 61.8 |  |  |  | 61.8 | 55.3 | 37.7 | 53.8 | 61.7 | 50.2 | 49.4 | top, guide |  |
| 27 | Helm of Valor (16731) | 59.5 |  |  | 2.0 | 61.5 | 57.6 | 37.7 | 47.2 | 60.8 | 54.5 | 53.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Exalted Helmet of the Monkey (14979, suffix 638) | 53.8 |  |  |  | 53.8 | 53.1 | 36.3 | 43.0 | 61.3 | 46.5 | 46.2 | top |  |
| 29 | Helm of Narv (2245) | 55.1 |  |  |  | 55.1 | 55.0 | 34.2 | 43.1 | 61.3 | 46.8 | 46.6 | top |  |
| 30 | Hyperion Helm of the Defender (10388, suffix 990598) | 56.3 |  |  |  | 56.3 | 50.2 | 35.9 | 49.0 | 56.2 | 45.6 | 45.0 | guide |  |
| 31 | The Black Helm (276071) | 59.5 |  |  |  | 59.5 | 53.3 | 35.9 | 51.2 | 58.8 | 48.7 | 47.9 | top, guide |  |
| 32 | Soulforge Crown (226981) | 55.7 |  |  | 2.8 | 58.5 | 49.4 | 39.3 | 46.4 | 51.4 | 51.0 | 53.1 | top |  |
| 34 | Helm of the Murkwatch (278417) | 57.1 |  |  |  | 57.1 | 57.8 | 32.4 | 41.7 | 50.6 | 48.9 | 49.3 | top |  |
| 36 | Starsong Circlet (278457) | 52.2 |  |  |  | 52.2 | 56.9 | 27.4 | 37.8 | 46.9 | 45.2 | 45.0 | top |  |
| 37 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 54.4 |  |  |  | 54.4 | 49.5 | 33.6 | 46.5 | 56.0 | 43.7 | 43.3 | guide |  |
| 39 | Lightforge Helm (16727) | 53.0 |  |  | 2.8 | 55.7 | 51.1 | 36.2 | 43.4 | 54.4 | 49.8 | 50.3 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Beaststalker's Cap (16677) | 44.8 |  |  | 1.1 | 45.8 | 46.9 | 31.3 | 37.6 | 55.0 | 39.1 | 39.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Grand Crusader's Helm (18718) | 54.8 |  |  |  | 54.8 | 48.6 | 34.5 | 41.3 | 49.3 | 49.5 | 47.9 | guide |  |
| 56 | Imperial Plate Helm (12427) | 43.0 |  |  | 6.8 | 49.8 | 44.9 | 31.7 | 38.5 | 44.7 | 45.6 | 45.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Blessed Plate Helm (250593) | 44.1 |  |  | 5.6 | 49.6 | 44.7 | 34.8 | 39.5 | 45.3 | 46.3 | 45.2 | set partner |  |
| 66 | Shadowcraft Cap (16707) | 36.7 |  |  | 1.1 | 37.7 | 40.4 | 25.0 | 31.6 | 48.0 | 32.5 | 31.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Coif of Elements (16667) | 34.8 |  |  | 2.9 | 37.7 | 33.9 | 24.6 | 29.3 | 33.7 | 34.0 | 34.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Defias Enforcer's Mask (287019) | 28.7 |  |  |  | 28.7 | 28.7 | 14.1 | 25.9 | 29.8 | 26.1 | 24.1 | unvalued: set not in the sim |  |
| 158 | Dreadmist Mask (16698) | 23.1 |  |  | 2.5 | 25.6 | 23.5 | 15.9 | 19.8 | 22.8 | 22.5 | 23.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | The Postmaster's Band (13390) | 19.5 |  |  | 4.3 | 23.9 | 22.1 | 16.6 | 19.4 | 21.7 | 21.5 | 22.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 164 | Wildheart Cowl (16720) | 20.2 |  |  | 3.3 | 23.5 | 21.4 | 15.3 | 18.7 | 21.1 | 21.2 | 22.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Devout Crown (16693) | 18.4 |  |  | 2.5 | 20.9 | 19.2 | 13.0 | 16.2 | 18.6 | 18.2 | 19.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Crown (16686) | 18.0 |  |  | 2.5 | 20.5 | 18.8 | 13.7 | 16.4 | 18.4 | 18.2 | 19.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Cowl (20408) | 3.5 |  |  |  | 3.5 | 3.0 | 2.5 | 2.7 | 3.2 | 3.2 | 3.3 | unvalued: set not in the sim |  |
| 230 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (38 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 27.5 |  |  |  | 27.5 | 37.6 | 14.8 | 21.3 | 33.3 | 21.5 | 20.9 | top |  |
| 2 | Oath of Elune (278538) | 29.5 |  |  |  | 29.5 | 28.9 | 17.7 | 31.6 | 36.8 | 19.7 | 18.2 | top, current |  |
| 3 | Talisman of Evasion (13177) | 19.1 |  |  |  | 19.1 | 21.6 | 17.0 | 27.5 | 35.0 | 10.2 | 8.7 | top, guide |  |
| 4 | Locket of Forbidden Love (279498) | 26.1 |  |  |  | 26.1 | 26.0 | 17.2 | 29.7 | 34.5 | 22.7 | 21.1 | top |  |
| 5 | Amulet of the Darkmoon (19491) | 21.0 |  |  |  | 21.0 | 25.3 | 15.1 | 19.4 | 32.7 | 18.3 | 16.9 | top |  |
| 6 | Evil Eye Pendant (18381) | 16.2 |  |  |  | 16.2 | 19.6 | 15.1 | 22.2 | 31.5 | 10.5 | 9.2 | top |  |
| 7 | Great Bear's Mark (278323) | 23.9 |  |  |  | 23.9 | 25.1 | 11.3 | 27.6 | 30.1 | 20.5 | 17.0 | top |  |
| 8 | Skywarden Pendant (278298) | 22.7 |  |  |  | 22.7 | 29.1 | 14.7 | 19.7 | 29.6 | 17.8 | 17.6 | top |  |
| 9 | Horn of Ve'han (275736) | 23.0 |  |  |  | 23.0 | 28.4 | 11.2 | 20.6 | 24.4 | 15.8 | 15.3 | top, guide |  |
| 10 | Onyxia Tooth Pendant (18404) | 23.8 |  |  |  | 23.8 | 27.2 | 14.3 | 20.3 | 25.8 | 18.5 | 19.0 | top |  |
| 11 | Gorget of Remorse (278475) | 22.0 |  |  |  | 22.0 | 26.2 | 8.1 | 21.8 | 24.9 | 21.3 | 17.7 | top |  |
| 12 | Scout's Medallion (19534) | 16.6 |  |  |  | 16.6 | 19.8 | 11.8 | 14.9 | 25.6 | 13.8 | 13.1 | top |  |
| 13 | Prismatic Pendant of Eluding (12048, suffix 1773) | 13.2 |  |  |  | 13.2 | 16.2 | 12.2 | 17.4 | 25.5 | 7.9 | 6.9 | top |  |
| 14 | Verek's Collar (11755) | 18.1 |  |  |  | 18.1 | 18.3 | 12.3 | 21.8 | 25.5 | 11.0 | 9.9 | top, guide |  |
| 15 | King's Covenant (278495) | 20.2 |  |  |  | 20.2 | 24.9 | 12.5 | 15.7 | 19.0 | 17.7 | 16.8 | top |  |
| 16 | Jungle Necklace of Eluding (12046, suffix 1769) | 12.7 |  |  |  | 12.7 | 15.4 | 11.6 | 16.7 | 24.2 | 7.4 | 6.4 | top |  |
| 17 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 12.1 |  |  |  | 12.1 | 14.6 | 11.0 | 16.1 | 23.0 | 6.9 | 6.0 | top |  |
| 18 | Swamp Pendant of Eluding (12045, suffix 1766) | 12.1 |  |  |  | 12.1 | 14.6 | 11.0 | 16.1 | 23.0 | 6.9 | 6.0 | top |  |
| 19 | Medallion of Grand Marshal Morris (13091) | 16.4 |  |  |  | 16.4 | 15.5 | 11.2 | 21.6 | 22.7 | 9.2 | 8.3 | top, guide |  |
| 20 | Shockseed Amulet (278546) | 22.6 |  |  |  | 22.6 | 18.3 | 13.3 | 18.7 | 19.5 | 19.7 | 19.9 | top |  |
| 21 | Everstaring Abomination Eye (284097) | 17.8 |  |  |  | 17.8 | 21.8 | 6.7 | 11.8 | 15.4 | 13.8 | 13.8 | top |  |
| 22 | Arctic Pendant of Eluding (12044, suffix 1764) | 11.5 |  |  |  | 11.5 | 13.7 | 10.4 | 15.5 | 21.7 | 6.4 | 5.6 | top |  |
| 23 | Nacreous Shell Necklace (22403) | 17.2 |  |  |  | 17.2 | 21.4 | 8.4 | 12.3 | 15.5 | 14.0 | 14.1 | top, guide |  |
| 24 | Artifact Seeker's Pendant (277202) | 17.6 |  |  |  | 17.6 | 18.9 | 9.8 | 14.3 | 21.3 | 15.3 | 14.5 | top |  |
| 25 | Star of Mystaria (12103) | 15.5 |  |  |  | 15.5 | 21.3 | 6.1 | 10.4 | 13.7 | 11.7 | 12.1 | top |  |
| 26 | Whisperchain Amulet (278453) | 21.1 |  |  |  | 21.1 | 16.9 | 12.9 | 17.3 | 18.3 | 17.0 | 16.9 | top |  |
| 27 | Pendant of Celerity (22340) | 13.1 |  |  |  | 13.1 | 20.5 | 8.6 | 11.3 | 19.4 | 10.2 | 9.7 | top |  |
| 34 | Beads of Ogre Might (22150) | 14.9 |  |  |  | 14.9 | 19.4 | 6.8 | 10.4 | 13.3 | 11.6 | 11.7 | top |  |
| 39 | Orb of the Darkmoon (19426) | 18.5 |  |  |  | 18.5 | 17.3 | 10.8 | 14.0 | 16.6 | 16.7 | 15.7 | top, guide |  |
| 40 | Mark of Captivity (287024) | 15.4 |  |  |  | 15.4 | 14.5 | 9.1 | 15.9 | 17.5 | 10.6 | 10.2 | top |  |
| 41 | Riptide Pendant (278933) | 17.5 |  |  |  | 17.5 | 14.4 | 9.7 | 15.3 | 15.0 | 15.4 | 15.3 | top |  |
| 42 | Eskhandar's Collar (18205) | 17.4 |  |  |  | 17.4 | 14.0 | 10.4 | 14.7 | 14.6 | 13.9 | 14.9 | top |  |
| 44 | Umbrinoth's Heart (278913) | 15.7 |  |  |  | 15.7 | 14.6 | 8.6 | 11.7 | 13.8 | 13.7 | 13.8 | top |  |
| 53 | Archlight Talisman (15856) | 12.1 |  |  |  | 12.1 | 11.2 | 7.0 | 9.2 | 10.7 | 10.7 | 10.8 | guide |  |
| 56 | Beads of Ogre Mojo (22149) | 11.8 |  |  |  | 11.8 | 11.0 | 7.2 | 9.1 | 10.6 | 10.5 | 10.7 | guide |  |
| 78 | Lei of Lilies (1315) | 8.0 |  |  |  | 8.0 | 7.3 | 3.1 | 5.3 | 6.7 | 6.5 | 6.6 | unvalued: unmodelled use |  |
| 79 | Drakefire Amulet (16309) | 8.0 |  |  |  | 8.0 | 7.4 | 3.1 | 5.3 | 6.7 | 6.7 | 6.7 | guide |  |
| 86 | Lady Alizabeth's Pendant (13002) | 6.4 |  |  |  | 6.4 | 5.9 | 2.5 | 4.3 | 5.3 | 5.2 | 5.3 | guide |  |

## shoulder (46 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Pauldrons (280942) | 73.1 |  |  | 10.2 | 83.4 | 75.4 | 59.3 | 70.8 | 80.9 | 73.2 | 73.5 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Thundercrest Pauldrons (278297) | 70.8 |  |  |  | 70.8 | 69.7 | 45.5 | 69.1 | 83.2 | 61.7 | 57.2 | top, current | yes |
| 3 | Justice Pauldrons (273918) | 63.7 |  |  | 10.2 | 74.0 | 67.0 | 53.1 | 62.8 | 71.7 | 65.3 | 65.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Pit Lord Pauldrons (278613) | 65.6 |  |  |  | 65.6 | 62.7 | 39.5 | 65.5 | 72.8 | 58.1 | 53.0 | top |  |
| 5 | Defiler's Plate Spaulders (20212) | 60.6 |  |  | 2.6 | 63.3 | 61.7 | 42.2 | 50.9 | 68.8 | 56.5 | 55.4 | top |  |
| 6 | Drake Root Pauldrons (278394) | 60.3 |  |  |  | 60.3 | 58.2 | 40.1 | 48.2 | 65.3 | 54.0 | 52.9 | top |  |
| 7 | Defiler's Lamellar Spaulders (20184) | 57.0 |  |  |  | 57.0 | 55.7 | 38.6 | 46.2 | 63.2 | 50.9 | 50.4 | top |  |
| 8 | Justice Spaulders (280929) | 62.0 |  |  | 0.6 | 62.6 | 62.0 | 38.2 | 47.5 | 56.2 | 56.0 | 55.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 9 | Darkspear Epaulets (272106) | 48.7 |  |  |  | 48.7 | 49.3 | 36.8 | 43.5 | 62.6 | 41.1 | 41.1 | top |  |
| 10 | Darkspear Mantle (272107) | 61.7 |  |  |  | 61.7 | 52.2 | 38.2 | 47.1 | 53.6 | 53.2 | 54.3 | top |  |
| 11 | Darkspear Spaulders (272108) | 61.2 |  |  |  | 61.2 | 52.0 | 36.2 | 46.6 | 53.0 | 53.1 | 54.1 | top |  |
| 12 | Stockade Pauldrons (14552) | 58.6 |  |  |  | 58.6 | 52.5 | 37.8 | 52.8 | 60.0 | 46.7 | 45.9 | top, guide |  |
| 13 | Soulforge Pauldrons (226987) | 56.9 |  |  | 2.8 | 59.7 | 55.0 | 38.3 | 52.1 | 57.5 | 46.7 | 47.2 | top, guide |  |
| 14 | Justice Epaulets (280935) | 58.7 |  |  | 1.0 | 59.7 | 50.6 | 39.5 | 47.2 | 52.3 | 52.3 | 53.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 15 | Mantle of the Greatstag (278212) | 48.0 |  |  |  | 48.0 | 47.5 | 30.6 | 47.8 | 59.4 | 36.4 | 34.5 | top |  |
| 16 | Spaulders of the King's Hunt (278410) | 50.5 |  |  |  | 50.5 | 56.7 | 32.8 | 40.4 | 58.7 | 42.2 | 42.7 | top |  |
| 17 | Pauldrons of Zin-Azshari (278526) | 58.2 |  |  |  | 58.2 | 54.2 | 35.9 | 49.9 | 57.1 | 54.9 | 52.2 | top |  |
| 18 | Spaulders of Valor (16733) | 51.8 |  |  | 2.0 | 53.8 | 50.9 | 35.7 | 45.9 | 57.7 | 45.9 | 45.1 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Patient Terror Pauldrons (278425) | 56.5 |  |  |  | 56.5 | 47.4 | 36.2 | 43.8 | 49.1 | 48.7 | 50.9 | top |  |
| 20 | Pauldrons of Shattered Summits (278915) | 56.2 |  |  |  | 56.2 | 52.4 | 36.8 | 45.8 | 50.0 | 49.3 | 49.9 | top |  |
| 21 | Defiler's Chain Pauldrons (20158) | 44.2 |  |  | 2.6 | 46.8 | 47.8 | 33.1 | 39.0 | 56.1 | 40.3 | 40.9 | top |  |
| 22 | Darkspear Pauldrons (272105) | 39.5 |  |  |  | 39.5 | 41.5 | 30.3 | 36.6 | 54.4 | 32.8 | 32.7 | top |  |
| 23 | Lightforge Spaulders (16729) | 50.2 |  |  | 2.8 | 53.0 | 53.6 | 32.7 | 40.4 | 50.9 | 46.1 | 46.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Justice Spaulders (273910) | 52.9 |  |  | 0.6 | 53.5 | 52.8 | 32.7 | 40.6 | 48.0 | 47.9 | 47.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 25 | Doomwarden Spaulders (278987) | 45.4 |  |  |  | 45.4 | 44.9 | 24.3 | 48.4 | 53.3 | 37.9 | 33.5 | top |  |
| 26 | Skullforged Pauldrons (278925) | 41.6 |  |  |  | 41.6 | 43.3 | 30.9 | 35.4 | 53.0 | 35.7 | 36.5 | top |  |
| 29 | Ebonsteel Spaulders (12557) | 50.4 |  |  |  | 50.4 | 47.4 | 32.8 | 38.5 | 51.7 | 44.9 | 44.5 | guide |  |
| 30 | Justice Epaulets (273914) | 49.8 |  |  | 1.0 | 50.8 | 42.7 | 33.8 | 40.5 | 44.4 | 44.3 | 45.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 31 | Pauldrons of the Hollow God (278431) | 46.2 |  |  |  | 46.2 | 49.4 | 27.4 | 34.2 | 41.4 | 39.4 | 40.3 | top |  |
| 32 | Soulforge Spaulders (226969) | 46.7 |  |  | 2.8 | 49.4 | 46.4 | 31.2 | 43.4 | 49.2 | 46.6 | 44.6 | top, guide |  |
| 33 | Warder's Pauldrons (250578) | 46.3 |  |  |  | 46.3 | 41.4 | 30.9 | 43.9 | 49.2 | 36.0 | 35.1 | top, guide |  |
| 35 | Slamshot Shoulders (13166) | 48.6 |  |  |  | 48.6 | 45.6 | 27.9 | 34.8 | 42.5 | 41.6 | 42.3 | guide |  |
| 39 | Bile-etched Spaulders (18384) | 46.7 |  |  |  | 46.7 | 41.7 | 30.6 | 42.1 | 47.4 | 38.9 | 38.5 | guide |  |
| 48 | Soulforge Epaulets (226979) | 41.8 |  |  | 2.8 | 44.6 | 39.1 | 29.6 | 33.8 | 39.6 | 39.6 | 40.8 | set partner |  |
| 58 | Shadowcraft Spaulders (16708) | 28.5 |  |  | 1.1 | 29.5 | 34.4 | 22.3 | 26.2 | 42.5 | 25.1 | 24.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Beaststalker's Mantle (16679) | 35.2 |  |  | 1.1 | 36.3 | 35.5 | 23.6 | 28.7 | 39.9 | 31.1 | 31.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Blessed Plate Pauldrons (250586) | 34.2 |  |  | 5.6 | 39.8 | 35.8 | 28.0 | 31.5 | 36.2 | 36.8 | 36.2 | set partner |  |
| 73 | Imperial Plate Shoulders (12428) | 32.7 |  |  | 6.8 | 39.5 | 35.6 | 26.3 | 31.0 | 35.6 | 36.3 | 36.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 94 | Stormshroud Shoulders (15058) | 30.8 |  |  | 2.2 | 32.9 | 29.0 | 22.7 | 32.1 | 35.5 | 24.3 | 24.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 127 | Pauldrons of Elements (16669) | 27.5 |  |  | 2.9 | 30.4 | 26.9 | 18.5 | 23.0 | 26.9 | 27.3 | 28.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Dreadmist Mantle (16701) | 20.2 |  |  | 2.5 | 22.8 | 20.9 | 13.9 | 17.4 | 20.2 | 20.0 | 20.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Defias Enforcer's Shoulderpads (276741) | 22.1 |  |  |  | 22.1 | 19.1 | 13.2 | 17.2 | 19.1 | 18.6 | 19.3 | unvalued: set not in the sim |  |
| 158 | Wildheart Spaulders (16718) | 18.1 |  |  | 3.3 | 21.4 | 19.5 | 14.4 | 16.9 | 19.2 | 19.1 | 20.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Magister's Mantle (16689) | 12.8 |  |  | 2.5 | 15.3 | 14.0 | 10.8 | 12.5 | 13.9 | 13.7 | 14.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | Devout Mantle (16695) | 9.4 |  |  | 2.5 | 11.9 | 10.9 | 8.8 | 9.9 | 10.8 | 10.6 | 11.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Mantle (20406) | 3.3 |  |  |  | 3.3 | 2.8 | 2.3 | 2.5 | 2.9 | 2.9 | 3.0 | unvalued: set not in the sim |  |

## back (35 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 27.0 |  |  |  | 27.0 | 31.0 | 21.2 | 28.7 | 43.4 | 19.4 | 18.1 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 30.7 |  |  |  | 30.7 | 40.6 | 19.2 | 25.3 | 40.7 | 24.7 | 23.9 | top |  |
| 3 | Cloak of the Verdant Conclave (278446) | 25.9 |  |  |  | 25.9 | 28.1 | 13.6 | 34.7 | 36.7 | 22.5 | 17.6 | top |  |
| 4 | Regent's Veil (278550) | 32.8 |  |  |  | 32.8 | 35.8 | 15.5 | 26.7 | 32.0 | 25.3 | 24.7 | top |  |
| 5 | Cloak of the Unerring (278412) | 27.3 |  |  |  | 27.3 | 32.9 | 14.2 | 21.1 | 29.6 | 23.4 | 22.3 | top |  |
| 6 | Phantom Commander Cloak (278259) | 17.0 |  |  |  | 17.0 | 22.4 | 16.3 | 17.7 | 32.4 | 14.5 | 13.5 | top |  |
| 7 | Astral Veil (278539) | 27.8 |  |  |  | 27.8 | 31.5 | 15.1 | 20.4 | 25.0 | 23.5 | 23.3 | top |  |
| 8 | Stalwart Cloak (272415) | 25.4 |  |  |  | 25.4 | 28.6 | 12.1 | 17.0 | 22.7 | 20.9 | 20.8 | top, guide |  |
| 9 | Shadow Prowler's Cloak (22269) | 18.9 |  |  |  | 18.9 | 22.0 | 13.9 | 16.9 | 28.5 | 15.9 | 15.3 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 21.4 |  |  |  | 21.4 | 23.1 | 13.7 | 18.2 | 27.1 | 18.8 | 18.5 | top |  |
| 11 | Eskhandar's Pelt (18204) | 25.5 |  |  |  | 25.5 | 26.6 | 14.1 | 20.2 | 22.0 | 20.0 | 21.0 | top |  |
| 12 | Decayer's Drape (278270) | 22.9 |  |  |  | 22.9 | 25.9 | 11.3 | 16.5 | 20.8 | 20.4 | 19.8 | top |  |
| 13 | Stoneskin Gargoyle Cape (13397) | 22.3 |  |  |  | 22.3 | 23.0 | 13.4 | 17.5 | 25.8 | 19.6 | 18.9 | top |  |
| 14 | Redoubt Cloak (18495) | 22.1 |  |  |  | 22.1 | 20.4 | 12.7 | 22.3 | 24.9 | 15.3 | 14.8 | top, guide |  |
| 15 | Blisterbane Wrap (12552) | 13.9 |  |  |  | 13.9 | 17.0 | 12.0 | 13.3 | 23.8 | 11.5 | 10.6 | top |  |
| 16 | Predator's Shroud (287044) | 19.7 |  |  |  | 19.7 | 20.7 | 12.1 | 15.8 | 23.7 | 16.5 | 16.2 | top |  |
| 17 | The Emperor's New Cape (11930) | 19.8 |  |  |  | 19.8 | 20.4 | 11.3 | 15.4 | 22.9 | 16.5 | 16.2 | top |  |
| 18 | Cape of the Black Baron (13340) | 12.8 |  |  |  | 12.8 | 16.3 | 12.1 | 13.0 | 22.8 | 11.0 | 10.4 | top |  |
| 19 | Drape of the Black March (278917) | 22.7 |  |  |  | 22.7 | 17.3 | 15.5 | 20.2 | 19.4 | 18.7 | 20.1 | top |  |
| 20 | Howler's Furs (272414) | 18.6 |  |  |  | 18.6 | 22.7 | 9.2 | 13.2 | 16.6 | 14.9 | 15.1 | top |  |
| 21 | Drape of the Black Thorn (278215) | 22.3 |  |  |  | 22.3 | 18.3 | 13.5 | 18.3 | 18.9 | 18.1 | 19.2 | top |  |
| 22 | Fel Cape (279269) | 21.6 |  |  |  | 21.6 | 17.4 | 11.9 | 17.2 | 18.0 | 17.4 | 18.4 | top, guide |  |
| 23 | Sapphiron Drape (17078) | 21.5 |  |  |  | 21.5 | 19.2 | 13.7 | 16.8 | 19.4 | 19.1 | 19.4 | top |  |
| 24 | Arcanoweave Cloak (272411) | 17.3 |  |  |  | 17.3 | 21.4 | 10.4 | 13.2 | 16.1 | 14.8 | 14.6 | top, guide |  |
| 25 | Master's Cloak of the Defender (10249, suffix 990424) | 17.9 |  |  |  | 17.9 | 16.6 | 10.5 | 16.8 | 19.0 | 13.6 | 13.0 | top |  |
| 25 | Master's Cloak of the Monkey (10249, suffix 611) | 15.9 |  |  |  | 15.9 | 17.5 | 10.4 | 13.3 | 21.3 | 13.3 | 13.0 | top |  |
| 26 | Masterwork Cape of the Defender (10267, suffix 990424) | 17.9 |  |  |  | 17.9 | 16.6 | 10.5 | 16.8 | 19.0 | 13.6 | 13.0 | top |  |
| 26 | Masterwork Cape of the Monkey (10267, suffix 611) | 15.9 |  |  |  | 15.9 | 17.5 | 10.4 | 13.3 | 21.3 | 13.3 | 13.0 | top |  |
| 27 | Supreme Cape of the Monkey (15437, suffix 611) | 15.9 |  |  |  | 15.9 | 17.5 | 10.4 | 13.3 | 21.3 | 13.3 | 13.0 | top |  |
| 29 | Adventurer's Cape of the Defender (10258, suffix 990424) | 17.9 |  |  |  | 17.9 | 16.6 | 10.5 | 16.8 | 19.0 | 13.6 | 13.0 | top |  |
| 35 | Cloak of the Tidemistress (276737) | 19.3 |  |  |  | 19.3 | 20.4 | 9.2 | 12.9 | 17.1 | 16.1 | 16.1 | top, guide |  |
| 36 | Cloak of Warding (18413) | 16.8 |  |  |  | 16.8 | 15.5 | 13.0 | 16.8 | 20.3 | 13.3 | 12.6 | top |  |
| 44 | Bloodmoon Cloak (12967) | 19.4 |  |  |  | 19.4 | 18.2 | 9.4 | 15.6 | 19.4 | 15.0 | 14.8 | top, guide |  |
| 54 | Regal Direhorn Drape (280045) | 18.1 |  |  |  | 18.1 | 16.8 | 10.6 | 13.5 | 16.1 | 15.9 | 15.6 | top, guide |  |
| 56 | Phantasmal Cloak (18689) | 17.4 |  |  |  | 17.4 | 16.2 | 9.0 | 12.5 | 15.8 | 16.1 | 15.4 | top |  |

## chest (47 of 3261 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Resolve (278979) | 106.3 |  |  |  | 106.3 | 94.7 | 71.5 | 88.6 | 105.1 | 92.8 | 92.2 | top |  |
| 2 | Justice Chestguard (280941) | 95.6 |  |  | 10.2 | 105.8 | 99.4 | 69.8 | 94.6 | 102.2 | 82.8 | 83.1 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Breastplate of the Chromatic Flight (12895) | 80.6 |  |  |  | 80.6 | 76.4 | 52.2 | 68.3 | 87.2 | 68.6 | 67.2 | top, guide |  |
| 4 | Convergence Plate (278500) | 86.5 |  |  |  | 86.5 | 80.0 | 52.8 | 72.2 | 83.2 | 80.9 | 77.5 | top |  |
| 5 | Ironoak Breastplate (278207) | 85.1 |  |  |  | 85.1 | 75.8 | 51.3 | 72.3 | 83.5 | 69.1 | 68.6 | top |  |
| 6 | Dynastic Breastplate (279486) | 81.9 |  |  |  | 81.9 | 76.6 | 48.9 | 63.4 | 71.9 | 70.8 | 71.6 | top |  |
| 7 | Justice Breastplate (280928) | 80.8 |  |  | 0.6 | 81.4 | 76.5 | 49.4 | 70.8 | 80.5 | 76.7 | 72.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Soulforge Chestguards (226992) | 77.9 |  |  | 2.8 | 80.7 | 74.8 | 49.8 | 71.5 | 81.4 | 70.7 | 68.8 | top, guide |  |
| 9 | Warplate of Burden (278452) | 72.6 |  |  |  | 72.6 | 68.8 | 53.7 | 62.9 | 81.4 | 66.4 | 64.9 | top |  |
| 10 | Warrior's Embrace (10845) | 67.3 |  |  |  | 67.3 | 63.6 | 47.8 | 66.9 | 80.9 | 49.7 | 48.5 | top |  |
| 11 | Scarletfang Vest (278935) | 51.8 |  |  |  | 51.8 | 71.8 | 36.7 | 51.5 | 80.4 | 44.5 | 40.3 | top |  |
| 12 | Cuirass of the Broken Oath (278275) | 67.2 |  |  |  | 67.2 | 64.5 | 48.3 | 58.2 | 78.3 | 56.5 | 58.3 | top |  |
| 13 | Justice Tunic (280934) | 76.2 |  |  | 1.0 | 77.2 | 65.7 | 51.1 | 60.6 | 67.7 | 67.8 | 69.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 14 | Deathbone Chestplate (14624) | 67.4 |  |  | 3.3 | 70.7 | 63.2 | 49.3 | 69.6 | 76.8 | 54.1 | 54.0 | top, guide |  |
| 15 | Ornate Adamantium Breastplate (15413) | 75.1 |  |  |  | 75.1 | 67.0 | 48.5 | 64.3 | 75.4 | 62.2 | 61.4 | top, guide |  |
| 16 | Warhide Vest (278973) | 59.4 |  |  |  | 59.4 | 61.2 | 42.4 | 49.6 | 73.6 | 50.8 | 51.5 | top |  |
| 17 | Tunic of the Restless (278449) | 56.4 |  |  |  | 56.4 | 67.1 | 37.4 | 46.4 | 73.2 | 46.2 | 44.5 | top |  |
| 18 | Soulforge Breastplate (226973) | 70.0 |  |  | 2.8 | 72.8 | 62.7 | 48.5 | 58.0 | 64.7 | 65.3 | 66.4 | top |  |
| 19 | Enriched Thorium Breastplate (250595) | 72.3 |  |  |  | 72.3 | 64.3 | 46.0 | 61.8 | 71.1 | 59.2 | 58.6 | top, guide |  |
| 20 | Kromcrush's Chestplate (18503) | 70.1 |  |  |  | 70.1 | 62.7 | 46.2 | 61.4 | 71.3 | 58.6 | 57.4 | top |  |
| 21 | Doomseer Breastplate (278956) | 71.1 |  |  |  | 71.1 | 59.9 | 47.9 | 55.5 | 62.7 | 62.7 | 63.6 | top |  |
| 22 | Enchanted Thorium Breastplate (12618) | 70.0 |  |  |  | 70.0 | 62.3 | 43.1 | 59.9 | 68.9 | 57.4 | 56.8 | top, guide |  |
| 23 | Breastplate of Bloodthirst (12757) | 54.2 |  |  |  | 54.2 | 63.7 | 35.0 | 45.4 | 69.7 | 46.4 | 44.4 | top |  |
| 24 | Dreambound Husk (278429) | 56.1 |  |  |  | 56.1 | 56.1 | 36.5 | 56.5 | 69.6 | 45.0 | 41.7 | top |  |
| 25 | Wildfang Chainmail (278544) | 58.7 |  |  |  | 58.7 | 64.4 | 39.4 | 47.5 | 68.9 | 49.4 | 50.3 | top |  |
| 26 | General's Ceremonial Plate (12970) | 68.4 |  |  |  | 68.4 | 60.1 | 40.7 | 48.4 | 60.4 | 60.0 | 60.7 | top |  |
| 27 | Aerieguard Breastplate (278296) | 67.8 |  |  |  | 67.8 | 59.0 | 44.3 | 50.9 | 59.9 | 60.0 | 62.2 | top |  |
| 31 | Breastplate of Valor (16730) | 65.0 |  |  | 2.0 | 67.1 | 62.5 | 42.6 | 51.8 | 66.6 | 59.6 | 59.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Soulforge Embrace (226984) | 62.8 |  |  | 2.8 | 65.6 | 57.8 | 41.8 | 49.1 | 58.0 | 58.0 | 59.4 | top |  |
| 36 | Ritualforged Breastplate (280210) | 65.0 |  |  |  | 65.0 | 64.2 | 37.8 | 48.7 | 58.2 | 58.0 | 57.3 | top |  |
| 39 | Lightforge Breastplate (16726) | 60.1 |  |  | 2.8 | 62.9 | 54.5 | 39.7 | 48.3 | 55.3 | 55.7 | 57.3 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Energized Chestplate (18312) | 60.5 |  |  |  | 60.5 | 53.5 | 37.4 | 45.3 | 53.6 | 54.4 | 54.6 | guide |  |
| 53 | Beaststalker's Tunic (16674) | 47.9 |  |  | 1.1 | 48.9 | 50.0 | 34.3 | 40.8 | 58.9 | 42.8 | 42.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Shadowcraft Tunic (16721) | 41.2 |  |  | 1.1 | 42.2 | 50.3 | 29.4 | 36.0 | 56.8 | 35.3 | 34.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Imperial Plate Chest (12422) | 49.4 |  |  | 6.8 | 56.2 | 50.4 | 36.2 | 43.4 | 50.4 | 51.4 | 51.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Blessed Plate Chest (250594) | 48.8 |  |  | 5.6 | 54.4 | 48.8 | 37.1 | 43.0 | 49.5 | 50.9 | 49.8 | set partner |  |
| 100 | Defias Enforcer's Chest (287020) | 33.1 |  |  |  | 33.1 | 36.8 | 23.7 | 29.2 | 45.8 | 29.3 | 27.8 | unvalued: set not in the sim |  |
| 110 | Vest of Elements (16666) | 41.8 |  |  | 2.9 | 44.7 | 39.8 | 29.8 | 34.6 | 40.3 | 40.7 | 41.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Stormshroud Armor (15056) | 29.3 |  |  | 2.2 | 31.5 | 25.2 | 25.6 | 34.1 | 34.2 | 22.8 | 24.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 171 | Cadaverous Armor (14637) | 26.6 |  |  | 3.2 | 29.8 | 28.3 | 21.2 | 26.1 | 30.3 | 24.6 | 24.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 181 | The Postmaster's Tunic (13388) | 24.0 |  |  | 4.3 | 28.4 | 26.2 | 18.9 | 22.6 | 25.7 | 25.5 | 26.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 187 | Dragonscale Breastplate (8367) | 28.0 |  |  |  | 28.0 | 25.9 | 17.3 | 19.5 | 26.1 | 25.4 | 24.0 | unvalued: unmodelled use |  |
| 202 | Wildheart Vest (16706) | 22.9 |  |  | 3.3 | 26.2 | 23.5 | 16.7 | 20.2 | 23.2 | 22.9 | 24.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Dreadmist Robe (16700) | 21.4 |  |  | 2.5 | 23.9 | 21.4 | 12.5 | 17.5 | 20.8 | 20.8 | 22.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Devout Robe (16690) | 19.4 |  |  | 2.5 | 22.0 | 20.0 | 13.7 | 17.0 | 19.5 | 19.1 | 20.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Magister's Robes (16688) | 18.6 |  |  | 2.5 | 21.1 | 19.3 | 14.4 | 16.9 | 19.0 | 18.8 | 20.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 298 | Twilight Cultist Robe (20407) | 4.3 |  |  |  | 4.3 | 3.7 | 3.0 | 3.3 | 3.9 | 3.9 | 4.0 | unvalued: set not in the sim |  |

## wrist (44 of 1972 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 55.3 |  |  |  | 55.3 | 54.6 | 33.6 | 45.3 | 53.3 | 45.6 | 44.6 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 46.4 |  |  |  | 46.4 | 42.9 | 29.7 | 42.6 | 49.6 | 36.9 | 36.0 | top |  |
| 3 | Kindred Bands (278499) | 40.1 |  |  |  | 40.1 | 47.1 | 26.4 | 32.7 | 49.5 | 33.2 | 33.2 | top |  |
| 4 | Bracers of Borrowed Power (280211) | 44.2 |  |  |  | 44.2 | 42.4 | 29.4 | 35.6 | 46.3 | 40.2 | 39.3 | top |  |
| 5 | Nightwarden Bindings (278977) | 35.3 |  |  |  | 35.3 | 45.9 | 22.0 | 28.8 | 45.5 | 28.5 | 27.7 | top |  |
| 6 | Bearclaw Bracers (278322) | 39.9 |  |  |  | 39.9 | 33.4 | 24.2 | 31.6 | 34.6 | 34.9 | 35.4 | top |  |
| 7 | Armplates of Dominion (278685) | 37.2 |  |  |  | 37.2 | 36.1 | 20.6 | 34.1 | 38.7 | 36.3 | 32.8 | top |  |
| 8 | Soulforge Wristguards (226985) | 35.7 |  |  | 2.8 | 38.5 | 34.5 | 24.5 | 31.7 | 36.5 | 32.4 | 32.8 | top, guide |  |
| 9 | Stillwind's Bindings (278502) | 30.3 |  |  |  | 30.3 | 37.4 | 18.7 | 24.4 | 37.9 | 24.7 | 24.1 | top |  |
| 10 | Berserker Bracers (19578) | 35.5 |  |  |  | 35.5 | 34.3 | 22.6 | 28.3 | 37.5 | 32.3 | 31.3 | top |  |
| 11 | Destructive Bindings (278948) | 26.4 |  |  |  | 26.4 | 25.3 | 8.0 | 17.3 | 36.7 | 19.9 | 17.2 | top |  |
| 12 | Vigorsteel Vambraces (13951) | 35.8 |  |  |  | 35.8 | 35.4 | 21.3 | 26.8 | 36.4 | 30.4 | 30.5 | top, guide |  |
| 13 | Astral Bindings (278300) | 30.7 |  |  |  | 30.7 | 30.7 | 15.9 | 32.9 | 36.3 | 25.6 | 22.5 | top |  |
| 14 | Warder's Wristguards (250583) | 33.5 |  |  |  | 33.5 | 30.2 | 22.1 | 32.5 | 36.2 | 25.6 | 24.8 | top, guide |  |
| 15 | Forest Stalker's Bracers (19587) | 24.4 |  |  |  | 24.4 | 28.1 | 18.0 | 22.2 | 35.9 | 21.6 | 20.3 | top |  |
| 16 | Scarlet Forgemaster's Bindings (284091) | 31.6 |  |  |  | 31.6 | 31.1 | 21.3 | 25.2 | 35.8 | 27.3 | 27.1 | top |  |
| 17 | Bracers of Royal Authority (278549) | 35.4 |  |  |  | 35.4 | 34.6 | 19.9 | 26.5 | 31.7 | 32.2 | 31.3 | top |  |
| 18 | Sentinel's Wristguards (250582) | 31.7 |  |  |  | 31.7 | 28.6 | 20.3 | 31.0 | 34.5 | 24.1 | 23.3 | top |  |
| 19 | Vambraces of Echoing Stone (279494) | 34.5 |  |  |  | 34.5 | 28.9 | 23.8 | 28.6 | 30.5 | 30.3 | 30.8 | top |  |
| 20 | Soulforge Bracers (226970) | 30.8 |  |  | 2.8 | 33.6 | 30.2 | 21.9 | 26.1 | 30.2 | 30.7 | 30.8 | top, guide |  |
| 21 | Bracers of Valor (16735) | 31.2 |  |  | 2.0 | 33.2 | 30.8 | 20.8 | 27.3 | 33.3 | 28.5 | 28.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Gargantuan Wristguards (280010) | 32.5 |  |  |  | 32.5 | 33.2 | 18.5 | 23.4 | 28.7 | 27.4 | 27.8 | top, guide |  |
| 23 | Spike Crested Bracers (280061) | 31.7 |  |  |  | 31.7 | 33.1 | 17.9 | 22.7 | 28.0 | 26.6 | 27.0 | top, guide |  |
| 24 | Sky-Shorn Bracers (278473) | 24.5 |  |  |  | 24.5 | 26.1 | 18.9 | 21.4 | 32.8 | 21.0 | 21.4 | top |  |
| 25 | Beaststalker's Bindings (16681) | 23.4 |  |  | 1.1 | 24.4 | 26.4 | 18.1 | 21.1 | 32.7 | 21.0 | 20.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Berserker Bracers (19580) | 30.2 |  |  |  | 30.2 | 29.2 | 19.3 | 24.2 | 32.1 | 27.6 | 26.6 | top |  |
| 29 | Iron-Wrought Cuffs (287023) | 28.8 |  |  |  | 28.8 | 25.7 | 19.3 | 28.9 | 31.9 | 21.3 | 20.8 | top, guide |  |
| 30 | Dawnbloom Bracers (278545) | 31.9 |  |  |  | 31.9 | 27.9 | 19.9 | 23.6 | 28.0 | 27.9 | 29.2 | top |  |
| 32 | Hyperion Vambraces of the Defender (10391, suffix 990424) | 29.8 |  |  |  | 29.8 | 26.5 | 18.8 | 25.7 | 29.5 | 24.2 | 23.9 | top |  |
| 33 | Fel Hardened Bracers (18754) | 31.2 |  |  |  | 31.2 | 28.0 | 18.7 | 26.0 | 30.0 | 26.6 | 26.1 | top |  |
| 36 | Lightforge Bracers (16722) | 27.5 |  |  | 2.8 | 30.3 | 28.7 | 20.2 | 24.2 | 30.7 | 27.2 | 27.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Black Steel Bindings (22205) | 28.8 |  |  |  | 28.8 | 27.8 | 18.4 | 22.7 | 30.6 | 25.7 | 25.2 | guide |  |
| 38 | Slashclaw Bracers (13211) | 25.7 |  |  |  | 25.7 | 30.6 | 15.1 | 19.7 | 28.0 | 21.1 | 21.0 | top |  |
| 47 | Soulforge Bindings (226977) | 26.1 |  |  | 2.8 | 28.9 | 25.5 | 19.5 | 22.2 | 25.8 | 25.8 | 26.5 | top |  |
| 51 | Shadowcraft Bracers (16710) | 18.2 |  |  | 1.1 | 19.3 | 22.0 | 14.8 | 17.4 | 28.2 | 16.5 | 15.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Imperial Plate Bracers (12425) | 20.9 |  |  | 6.8 | 27.7 | 25.4 | 19.0 | 22.3 | 25.3 | 25.7 | 25.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 55 | Blessed Plate Bracers (250590) | 22.2 |  |  | 5.6 | 27.7 | 25.3 | 19.1 | 22.4 | 25.4 | 26.0 | 25.5 | guide |  |
| 57 | Blackmist Armguards (12966) | 23.9 |  |  |  | 23.9 | 27.1 | 11.1 | 16.5 | 21.3 | 19.4 | 18.8 | guide |  |
| 75 | Gordok Bracers of Power (18533) | 25.3 |  |  |  | 25.3 | 22.5 | 15.1 | 19.2 | 22.5 | 23.5 | 22.9 | guide |  |
| 106 | Bindings of Elements (16671) | 18.7 |  |  | 2.9 | 21.6 | 21.1 | 13.9 | 16.6 | 19.4 | 18.9 | 19.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Dreadmist Bracers (16703) | 12.6 |  |  | 2.5 | 15.1 | 14.0 | 9.3 | 11.7 | 13.4 | 13.3 | 13.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 177 | Devout Bracers (16697) | 9.6 |  |  | 2.5 | 12.2 | 11.3 | 7.8 | 9.6 | 10.9 | 10.8 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Wildheart Bracers (16714) | 6.9 |  |  | 3.3 | 10.2 | 9.5 | 8.4 | 9.2 | 9.7 | 9.9 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Magister's Bindings (16683) | 7.0 |  |  | 2.5 | 9.5 | 8.5 | 5.9 | 7.6 | 8.5 | 8.7 | 9.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 2334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Handguards (280938) | 60.9 |  |  | 10.2 | 71.2 | 64.9 | 50.0 | 62.0 | 69.3 | 61.6 | 61.2 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Suffocating Gauntlets (278418) | 64.3 |  |  |  | 64.3 | 61.5 | 36.9 | 58.7 | 63.2 | 46.4 | 45.4 | top |  |
| 3 | Justice Handguards (273917) | 52.9 |  |  | 10.2 | 63.2 | 57.7 | 44.6 | 55.0 | 61.3 | 54.9 | 54.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Talons of the Iron Raven (279503) | 41.4 |  |  |  | 41.4 | 46.3 | 24.7 | 50.9 | 60.2 | 37.4 | 30.6 | top |  |
| 5 | Justice Gauntlets (280925) | 59.5 |  |  | 0.6 | 60.1 | 60.1 | 35.9 | 45.4 | 53.9 | 53.5 | 52.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Great-Horn Gauntlets (278537) | 58.5 |  |  |  | 58.5 | 56.1 | 34.3 | 45.2 | 51.6 | 50.8 | 51.0 | top |  |
| 7 | Heavy Thorium Gauntlets (279264) | 54.4 |  |  |  | 54.4 | 49.2 | 35.3 | 52.5 | 58.3 | 43.4 | 41.7 | top, guide |  |
| 8 | Soulforge Handguards (226990) | 50.8 |  |  | 2.8 | 53.6 | 49.4 | 37.8 | 50.3 | 57.4 | 43.1 | 42.8 | top, guide |  |
| 9 | Huntmaster's Gauntlets (278277) | 55.2 |  |  |  | 55.2 | 52.2 | 32.5 | 48.0 | 54.8 | 52.4 | 49.3 | top |  |
| 10 | Venomclasp Gauntlets (278938) | 53.2 |  |  |  | 53.2 | 44.7 | 33.6 | 41.1 | 46.3 | 46.0 | 46.9 | top |  |
| 11 | Warder's Gloves (250553) | 49.8 |  |  |  | 49.8 | 44.9 | 32.8 | 47.4 | 53.2 | 38.5 | 37.5 | top, guide |  |
| 12 | Felclaw Gauntlets (278655) | 41.3 |  |  |  | 41.3 | 43.3 | 29.5 | 34.8 | 52.6 | 35.3 | 35.6 | top |  |
| 13 | Raider Gauntlets (272095) | 49.8 |  |  |  | 49.8 | 48.0 | 31.8 | 39.7 | 52.5 | 45.4 | 44.0 | top |  |
| 14 | Raider Gloves (272099) | 36.7 |  |  |  | 36.7 | 41.7 | 26.3 | 32.6 | 52.5 | 31.9 | 30.3 | top |  |
| 15 | Longwatch Handguards (278205) | 36.7 |  |  |  | 36.7 | 38.4 | 31.8 | 35.7 | 52.4 | 31.0 | 31.8 | top |  |
| 16 | Gloves of Bitter Service (278464) | 44.9 |  |  |  | 44.9 | 49.8 | 24.3 | 46.9 | 52.4 | 35.7 | 31.9 | top |  |
| 17 | Stronghold Gauntlets (12639) | 52.2 |  |  |  | 52.2 | 45.4 | 35.2 | 46.1 | 52.1 | 42.0 | 42.8 | top, guide |  |
| 18 | Mourning Handguards (279257) | 41.7 |  |  |  | 41.7 | 43.5 | 28.8 | 34.6 | 52.0 | 35.4 | 35.7 | top |  |
| 19 | Justice Gauntlets (273909) | 51.2 |  |  | 0.6 | 51.8 | 51.5 | 31.0 | 39.1 | 46.4 | 46.1 | 45.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 20 | Thunderwake Handguards (278510) | 48.5 |  |  |  | 48.5 | 51.4 | 26.9 | 35.2 | 43.2 | 41.3 | 41.3 | top |  |
| 21 | Mooncrusher Handguards (278924) | 44.0 |  |  |  | 44.0 | 43.5 | 24.1 | 45.7 | 51.2 | 37.4 | 33.2 | top |  |
| 22 | Deathbone Gauntlets (14622) | 44.8 |  |  | 3.3 | 48.1 | 43.2 | 32.9 | 45.9 | 50.9 | 37.4 | 37.7 | top, guide |  |
| 23 | Chillhowl's Dominion (279493) | 50.8 |  |  |  | 50.8 | 45.4 | 32.2 | 44.1 | 50.2 | 43.6 | 42.3 | top |  |
| 24 | Sentinel's Gloves (250552) | 46.8 |  |  |  | 46.8 | 42.2 | 29.9 | 45.1 | 50.4 | 36.1 | 35.1 | top, guide |  |
| 25 | Legionmaster's Handgrips (278988) | 50.1 |  |  |  | 50.1 | 49.0 | 30.1 | 39.0 | 44.5 | 43.4 | 43.5 | top |  |
| 27 | Force Imbued Gauntlets (18383) | 45.4 | 3.4 |  |  | 48.8 | 43.7 | 32.9 | 42.9 | 49.6 | 40.0 | 39.8 | top, guide |  |
| 28 | Octofinger Gauntlets (280086) | 47.8 |  |  |  | 47.8 | 48.1 | 28.7 | 39.7 | 48.9 | 37.1 | 37.0 | top |  |
| 29 | Stonegrip Gauntlets (13072) | 45.9 |  |  |  | 45.9 | 41.2 | 29.6 | 43.6 | 48.8 | 35.9 | 35.0 | top, guide |  |
| 30 | Justice Gloves (280931) | 46.8 |  |  | 1.0 | 47.8 | 42.3 | 30.9 | 36.4 | 42.3 | 42.5 | 43.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 32 | Voone's Vice Grips (13963) | 40.7 |  |  |  | 40.7 | 47.4 | 22.7 | 30.3 | 42.5 | 33.3 | 33.1 | top |  |
| 34 | Boneclenched Gauntlets (14525) | 45.6 |  |  |  | 45.6 | 41.0 | 28.4 | 40.6 | 46.1 | 37.6 | 36.6 | top |  |
| 35 | Soulforge Gauntlets (226975) | 42.4 |  |  | 2.8 | 45.2 | 38.2 | 30.8 | 37.0 | 40.0 | 40.1 | 41.2 | top, guide |  |
| 39 | Gauntlets of Lunar Resolve (278310) | 44.5 |  |  |  | 44.5 | 39.0 | 27.8 | 33.0 | 39.2 | 39.2 | 40.0 | top |  |
| 44 | Reiver Claws (13162) | 42.7 |  |  |  | 42.7 | 35.6 | 26.4 | 33.6 | 37.1 | 37.2 | 38.0 | top |  |
| 45 | Gauntlets of Valor (16737) | 39.3 |  |  | 2.0 | 41.3 | 38.1 | 27.3 | 36.1 | 42.5 | 35.8 | 34.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Justice Gloves (273913) | 40.3 |  |  | 1.0 | 41.3 | 36.5 | 26.6 | 31.4 | 36.5 | 36.7 | 37.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 61 | Blessed Plate Gauntlet (250588) | 33.1 |  |  | 5.6 | 38.6 | 34.9 | 25.4 | 29.9 | 34.7 | 35.1 | 34.8 | set partner |  |
| 67 | Imperial Plate Gauntlets (250589) | 31.2 |  |  | 6.8 | 38.0 | 34.4 | 25.0 | 29.8 | 34.2 | 34.9 | 34.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 77 | Soulforge Fists (226982) | 34.1 |  |  | 2.8 | 36.9 | 32.5 | 24.7 | 28.3 | 32.9 | 32.9 | 33.8 | set partner |  |
| 78 | Beaststalker's Gloves (16676) | 28.7 |  |  | 1.1 | 29.8 | 30.7 | 21.5 | 25.1 | 36.7 | 25.6 | 25.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Lightforge Gauntlets (16724) | 32.0 |  |  | 2.8 | 34.8 | 31.0 | 22.4 | 26.9 | 31.2 | 31.9 | 31.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Shadowcraft Gloves (16712) | 23.8 |  |  | 1.1 | 24.9 | 27.0 | 17.3 | 21.6 | 32.5 | 22.0 | 21.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Gauntlets of Elements (16672) | 25.1 |  |  | 2.9 | 28.0 | 30.1 | 17.8 | 21.4 | 25.4 | 24.2 | 24.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Dreadmist Wraps (16705) | 21.0 |  |  | 2.5 | 23.6 | 27.1 | 11.8 | 17.0 | 20.9 | 19.2 | 19.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Stormshroud Gloves (21278) | 19.5 |  |  | 2.2 | 21.7 | 22.9 | 14.3 | 18.4 | 19.2 | 17.5 | 18.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 183 | Cadaverous Gloves (14640) | 18.3 |  |  | 3.2 | 21.6 | 20.1 | 14.8 | 16.8 | 19.6 | 19.2 | 19.5 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 210 | Magister's Gloves (16684) | 13.0 |  |  | 2.5 | 15.5 | 14.3 | 10.2 | 12.3 | 13.9 | 13.8 | 14.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Gloves (16692) | 11.9 |  |  | 2.5 | 14.4 | 13.3 | 9.3 | 11.4 | 12.9 | 12.8 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 231 | Wildheart Gloves (16717) | 8.0 |  |  | 3.3 | 11.3 | 10.3 | 9.3 | 9.8 | 10.6 | 10.6 | 11.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (48 of 2168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 74.2 |  |  |  | 74.2 | 66.3 | 51.0 | 63.5 | 75.2 | 63.2 | 62.8 | top | yes |
| 2 | Cord of Ancient Burden (278497) | 48.4 |  |  |  | 48.4 | 52.4 | 36.2 | 52.7 | 72.1 | 36.0 | 33.6 | top |  |
| 3 | Primeval Beast Girdle (278393) | 64.4 |  |  |  | 64.4 | 58.0 | 43.1 | 56.5 | 64.2 | 53.8 | 52.7 | top |  |
| 4 | Belt of Fallen Kingdoms (278513) | 57.6 |  |  |  | 57.6 | 53.4 | 37.7 | 55.2 | 63.4 | 45.1 | 43.6 | top, current |  |
| 5 | Rootbound Girdle (278240) | 63.2 |  |  |  | 63.2 | 62.4 | 38.1 | 52.0 | 61.2 | 51.9 | 50.9 | top |  |
| 6 | Darklash Girdle (278951) | 45.8 |  |  |  | 45.8 | 45.3 | 33.5 | 40.4 | 56.1 | 38.3 | 39.5 | top |  |
| 7 | Shattering Star Girdle (278303) | 55.6 |  |  |  | 55.6 | 50.3 | 31.6 | 42.5 | 48.3 | 47.9 | 48.4 | top |  |
| 8 | Blackmaw Chain Belt (280067) | 38.8 |  |  |  | 38.8 | 41.3 | 28.5 | 37.4 | 53.7 | 29.8 | 28.7 | top |  |
| 9 | Lover's Guile (278965) | 42.8 |  |  |  | 42.8 | 52.1 | 26.3 | 35.1 | 53.7 | 36.1 | 34.6 | top |  |
| 10 | Belt of Endless Marches (278256) | 36.3 |  |  |  | 36.3 | 40.3 | 28.7 | 32.6 | 52.2 | 31.0 | 31.1 | top |  |
| 11 | Girdle of the Drowned (278424) | 51.9 |  |  |  | 51.9 | 52.1 | 30.4 | 38.8 | 46.5 | 46.0 | 45.8 | top |  |
| 12 | Redeemer's Waistcord (272405) | 50.4 |  |  |  | 50.4 | 42.5 | 30.3 | 38.5 | 43.5 | 43.0 | 44.1 | top |  |
| 13 | Warder's Waistguard (250573) | 46.8 |  |  |  | 46.8 | 42.3 | 31.2 | 44.5 | 49.9 | 36.6 | 35.4 | top, guide |  |
| 14 | Belt of Valor (16736) | 42.2 |  |  | 2.0 | 44.2 | 42.1 | 30.0 | 40.7 | 49.6 | 36.9 | 35.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Handcrafted Mastersmith Girdle (13502) | 44.7 |  |  |  | 44.7 | 42.9 | 30.5 | 34.7 | 48.1 | 40.6 | 39.7 | top |  |
| 16 | Moonsplitter Cord (278308) | 34.0 |  |  |  | 34.0 | 41.1 | 26.9 | 32.4 | 47.9 | 27.3 | 28.0 | top |  |
| 17 | Deathbone Girdle (14620) | 42.3 |  |  | 3.3 | 45.6 | 41.0 | 30.7 | 43.0 | 47.8 | 35.6 | 36.0 | top, guide |  |
| 18 | Soulforge Waistguard (226986) | 44.8 |  |  | 2.8 | 47.6 | 42.6 | 30.8 | 38.8 | 44.7 | 40.7 | 41.2 | top, guide |  |
| 19 | Waistguard of Hidden Splendor (278916) | 47.5 |  |  |  | 47.5 | 37.3 | 33.6 | 40.1 | 41.2 | 40.5 | 42.9 | top |  |
| 20 | Soulforge Belt (226971) | 43.6 |  |  | 2.8 | 46.4 | 47.1 | 28.2 | 35.0 | 41.7 | 40.8 | 41.1 | top, guide |  |
| 21 | Worldbreaker Belt (278989) | 46.8 |  |  |  | 46.8 | 40.9 | 30.4 | 37.5 | 42.0 | 43.4 | 42.8 | top |  |
| 22 | Waistband of Ala'ro (278320) | 45.7 |  |  |  | 45.7 | 46.6 | 25.7 | 33.3 | 40.5 | 39.1 | 39.4 | top |  |
| 23 | Sentinel's Waistguard (250572) | 42.9 |  |  |  | 42.9 | 38.9 | 27.3 | 41.5 | 46.2 | 33.5 | 32.3 | top, guide |  |
| 24 | Brigam Girdle (13142) | 45.4 |  |  |  | 45.4 | 46.1 | 24.2 | 32.7 | 40.1 | 39.4 | 39.0 | top, guide |  |
| 25 | Warbelt of the Wildlord (279497) | 45.2 |  |  |  | 45.2 | 45.6 | 24.4 | 33.8 | 40.4 | 40.5 | 39.7 | top |  |
| 26 | Waistguard of the Inexorable (278944) | 43.3 |  |  |  | 43.3 | 38.5 | 25.1 | 32.0 | 38.2 | 39.2 | 38.7 | top |  |
| 27 | Marksman's Girdle (22232) | 30.8 |  |  |  | 30.8 | 38.9 | 23.2 | 26.9 | 43.3 | 25.7 | 25.0 | top |  |
| 28 | Frost Giant Belt (279517) | 43.1 |  |  |  | 43.1 | 36.4 | 27.0 | 34.8 | 37.9 | 38.8 | 38.8 | top |  |
| 30 | Vindicator's Belt (272404) | 42.4 |  |  |  | 42.4 | 38.3 | 26.2 | 32.7 | 38.3 | 39.8 | 38.2 | top, guide |  |
| 34 | Defiler's Plate Girdle (20204) | 38.3 |  |  | 2.6 | 40.9 | 34.5 | 26.9 | 33.5 | 36.1 | 36.7 | 37.0 | top |  |
| 36 | Officer's Waistguard (250571) | 37.3 |  |  |  | 37.3 | 36.3 | 23.9 | 29.7 | 40.4 | 33.3 | 32.5 | guide |  |
| 37 | Soulforge Cord (226978) | 37.2 |  |  | 2.8 | 40.0 | 34.2 | 26.7 | 31.4 | 35.2 | 35.0 | 36.5 | set partner |  |
| 44 | Lightforge Belt (16723) | 35.8 |  |  | 2.8 | 38.6 | 37.3 | 24.5 | 29.7 | 34.7 | 34.6 | 35.0 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Vosh'gajin's Strand (13962) | 30.7 |  |  |  | 30.7 | 27.2 | 23.0 | 36.2 | 38.6 | 19.5 | 19.3 | top |  |
| 50 | Clutchlord's Support (275626) | 37.8 |  |  |  | 37.8 | 33.7 | 20.9 | 27.4 | 32.9 | 33.3 | 33.1 | guide |  |
| 51 | Justicar's Waistguard (250575) | 37.7 |  |  |  | 37.7 | 33.8 | 23.1 | 28.4 | 33.7 | 34.4 | 33.5 | guide |  |
| 61 | Goregasher Support (275623) | 36.3 |  |  |  | 36.3 | 32.6 | 20.5 | 26.9 | 31.9 | 32.8 | 32.1 | guide |  |
| 70 | Blessed Plate Belt (250592) | 28.8 |  |  | 5.6 | 34.3 | 31.3 | 24.0 | 27.8 | 31.5 | 32.5 | 31.6 | set partner |  |
| 74 | Imperial Plate Belt (12424) | 27.3 |  |  | 6.8 | 34.1 | 31.1 | 22.5 | 27.0 | 30.9 | 31.5 | 31.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 85 | Shadowcraft Belt (16713) | 23.1 |  |  | 1.1 | 24.2 | 26.4 | 16.9 | 21.1 | 31.9 | 21.4 | 20.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Defiler's Chain Girdle (20150) | 28.5 |  |  | 2.6 | 31.1 | 26.0 | 21.6 | 25.9 | 27.2 | 26.6 | 27.9 | set partner |  |
| 108 | Beaststalker's Belt (16680) | 23.4 |  |  | 1.1 | 24.5 | 25.0 | 17.6 | 20.9 | 29.3 | 21.9 | 21.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Cadaverous Belt (14636) | 22.3 |  |  | 3.2 | 25.5 | 24.5 | 17.3 | 22.5 | 26.3 | 20.6 | 20.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 166 | Cord of Elements (16673) | 17.9 |  |  | 2.9 | 20.8 | 18.5 | 13.6 | 16.6 | 18.8 | 19.5 | 20.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Wildheart Belt (16716) | 14.9 |  |  | 3.3 | 18.2 | 16.6 | 12.0 | 14.4 | 16.2 | 16.0 | 17.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Dreadmist Belt (16702) | 15.0 |  |  | 2.5 | 17.5 | 16.0 | 11.0 | 13.7 | 15.7 | 15.7 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Magister's Belt (16685) | 11.2 |  |  | 2.5 | 13.7 | 12.5 | 9.4 | 11.2 | 12.4 | 12.4 | 13.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 210 | Devout Belt (16696) | 8.3 |  |  | 2.5 | 10.9 | 10.0 | 8.0 | 9.1 | 9.9 | 9.7 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (49 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Legguards (280940) | 88.2 |  |  | 10.2 | 98.5 | 96.8 | 64.3 | 83.0 | 94.9 | 82.6 | 83.0 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Talusguard Legplates (278920) | 93.8 |  |  |  | 93.8 | 85.8 | 63.5 | 81.5 | 94.1 | 79.3 | 78.2 | top |  |
| 3 | Legguards of the Last Stand (278267) | 90.0 |  |  |  | 90.0 | 82.3 | 56.3 | 78.6 | 88.2 | 70.7 | 70.3 | top |  |
| 4 | Mortal King Legguards (278486) | 80.1 |  |  |  | 80.1 | 77.2 | 51.7 | 72.5 | 89.0 | 73.3 | 69.8 | top |  |
| 5 | Justice Legguards (273916) | 75.0 |  |  | 10.2 | 85.2 | 83.9 | 56.2 | 72.4 | 82.4 | 71.6 | 72.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Outrider's Chain Leggings (22673) | 66.0 |  |  |  | 66.0 | 72.8 | 47.2 | 57.3 | 84.0 | 54.9 | 54.6 | top |  |
| 7 | Soulforge Legguards (226988) | 80.9 |  |  | 2.8 | 83.7 | 74.8 | 57.4 | 71.7 | 83.1 | 71.0 | 71.5 | top, guide |  |
| 8 | Legplates of Predatory Instinct (278411) | 79.0 |  |  |  | 79.0 | 78.7 | 45.8 | 58.5 | 70.5 | 69.6 | 69.5 | top |  |
| 9 | Cloudkeeper Legplates (14554) | 66.4 | 4.6 |  |  | 71.0 | 69.6 | 48.7 | 58.0 | 78.2 | 63.7 | 62.5 | top |  |
| 10 | Azerothium Legplates (279265) | 73.3 |  |  |  | 73.3 | 70.8 | 46.5 | 57.8 | 78.0 | 65.2 | 63.9 | top, guide |  |
| 11 | Legplates of Vigilance (22328) | 73.5 |  |  |  | 73.5 | 71.2 | 45.7 | 67.6 | 77.2 | 55.7 | 55.0 | top, guide |  |
| 12 | Outrider's Plate Legguards (22651) | 77.1 |  |  |  | 77.1 | 72.2 | 44.2 | 58.6 | 67.7 | 67.3 | 67.4 | top |  |
| 13 | Warmaster Legguards (12935) | 66.8 |  |  |  | 66.8 | 62.7 | 45.5 | 63.0 | 75.7 | 51.4 | 49.9 | top, guide |  |
| 14 | Justice Leggings (280927) | 74.5 |  |  | 0.6 | 75.1 | 64.9 | 48.4 | 59.6 | 66.3 | 67.4 | 68.1 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 15 | Greatbear Legguards (278958) | 57.4 |  |  |  | 57.4 | 59.7 | 34.8 | 60.0 | 74.2 | 47.3 | 42.6 | top |  |
| 16 | Dusksong Dungarees (278294) | 54.0 |  |  |  | 54.0 | 57.1 | 37.1 | 52.7 | 73.1 | 46.5 | 42.9 | top |  |
| 17 | Prestor's Stride (278553) | 60.3 |  |  |  | 60.3 | 67.1 | 39.9 | 48.9 | 72.5 | 50.7 | 50.9 | top |  |
| 18 | Justice Legplates (280933) | 70.7 |  |  | 1.0 | 71.7 | 61.2 | 46.9 | 56.2 | 62.9 | 62.9 | 64.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Legplates of Valor (16732) | 67.1 |  |  | 2.0 | 69.1 | 65.1 | 48.3 | 54.8 | 71.5 | 64.3 | 63.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Nightsaber Leggings (279488) | 57.0 |  |  |  | 57.0 | 65.5 | 35.3 | 45.9 | 70.7 | 47.1 | 46.1 | top |  |
| 21 | Legguards of the Chromatic Defier (12903) | 52.7 |  |  |  | 52.7 | 57.0 | 38.6 | 45.1 | 70.3 | 46.3 | 44.6 | top |  |
| 22 | Outrider's Leather Pants (22740) | 56.6 |  |  |  | 56.6 | 57.5 | 38.9 | 48.3 | 70.1 | 47.4 | 47.2 | top |  |
| 23 | Legplates of the Eternal Guardian (11927) | 62.3 |  |  |  | 62.3 | 59.2 | 44.1 | 65.5 | 69.9 | 41.6 | 40.5 | top, guide |  |
| 24 | Enriched Thorium Leggings (250596) | 69.0 |  |  |  | 69.0 | 61.6 | 43.5 | 59.3 | 68.2 | 56.2 | 55.5 | top, guide |  |
| 25 | Deathbone Legguards (14623) | 61.9 |  |  | 3.3 | 65.2 | 58.3 | 43.9 | 61.3 | 68.4 | 50.8 | 51.3 | top, guide |  |
| 26 | Wraithplate Leggings (18690) | 65.7 |  |  |  | 65.7 | 59.9 | 44.3 | 54.4 | 67.1 | 55.1 | 54.8 | top, guide |  |
| 27 | Magically Fortified Legguards (284261) | 66.5 |  |  |  | 66.5 | 59.2 | 41.1 | 54.4 | 63.4 | 55.5 | 54.9 | top, guide |  |
| 29 | Undertow Legplates (278932) | 64.7 |  |  |  | 64.7 | 54.3 | 46.2 | 54.3 | 58.1 | 59.6 | 59.6 | top |  |
| 30 | Justice Leggings (273908) | 63.7 |  |  | 0.6 | 64.2 | 55.3 | 41.2 | 51.2 | 56.6 | 57.5 | 58.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 32 | Titanic Leggings (22385) | 60.6 |  |  |  | 60.6 | 62.8 | 37.0 | 47.7 | 54.4 | 53.1 | 52.8 | top |  |
| 33 | Enchanted Thorium Leggings (12619) | 61.9 |  |  |  | 61.9 | 55.4 | 38.2 | 53.6 | 61.3 | 51.6 | 50.5 | guide |  |
| 34 | Justice Legplates (273912) | 60.8 |  |  | 1.0 | 61.8 | 52.5 | 40.6 | 48.8 | 54.1 | 54.1 | 55.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 43 | Soulforge Legplates (226972) | 56.5 |  |  | 2.8 | 59.3 | 52.8 | 38.1 | 45.5 | 53.0 | 53.9 | 54.4 | set partner |  |
| 51 | Blessed Plate Leggings (250591) | 50.8 |  |  | 5.6 | 56.4 | 50.6 | 36.1 | 43.0 | 50.4 | 50.9 | 50.5 | set partner |  |
| 52 | Lightforge Legplates (16728) | 52.3 |  |  | 2.8 | 55.0 | 51.3 | 37.2 | 44.0 | 55.7 | 49.9 | 49.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Beaststalker's Pants (16678) | 39.1 |  |  | 1.1 | 40.2 | 43.6 | 31.7 | 36.0 | 55.2 | 35.3 | 34.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Soulforge Leggings (226980) | 50.9 |  |  | 2.8 | 53.7 | 47.1 | 35.4 | 40.7 | 47.7 | 47.7 | 49.0 | set partner |  |
| 59 | Imperial Plate Leggings (12429) | 46.7 |  |  | 6.8 | 53.5 | 48.1 | 34.0 | 41.2 | 47.9 | 48.8 | 48.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 71 | Krol'dok Warplate Legplates (287013) | 49.6 |  |  |  | 49.6 | 44.4 | 30.7 | 44.0 | 50.2 | 39.9 | 39.2 | guide: set not in the sim |  |
| 77 | Shadowcraft Pants (16709) | 34.0 |  |  | 1.1 | 35.1 | 39.2 | 25.9 | 30.9 | 49.5 | 29.9 | 29.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Defias Enforcer's Legguards (276746) | 26.7 |  |  |  | 26.7 | 35.4 | 19.9 | 23.6 | 38.9 | 22.2 | 21.4 | unvalued: set not in the sim |  |
| 155 | Cadaverous Leggings (14638) | 31.1 |  |  | 3.2 | 34.3 | 32.4 | 22.2 | 28.7 | 33.9 | 28.1 | 28.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 162 | Stormshroud Pants (15057) | 27.9 |  |  | 2.2 | 30.1 | 24.0 | 24.6 | 33.0 | 32.9 | 21.6 | 22.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 163 | Kilt of Elements (16668) | 29.8 |  |  | 2.9 | 32.7 | 28.9 | 22.5 | 25.7 | 29.6 | 30.0 | 30.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Wildheart Kilt (16719) | 26.2 |  |  | 3.3 | 29.5 | 27.2 | 18.1 | 23.1 | 26.5 | 26.9 | 27.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Leggings (16687) | 24.2 |  |  | 2.5 | 26.7 | 29.4 | 14.9 | 19.9 | 23.9 | 22.4 | 23.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 206 | The Postmaster's Trousers (13389) | 20.4 |  |  | 4.3 | 24.7 | 22.9 | 16.5 | 19.8 | 22.3 | 22.1 | 23.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 207 | Dreadmist Leggings (16699) | 22.1 |  |  | 2.5 | 24.6 | 22.6 | 15.0 | 18.9 | 21.9 | 21.7 | 22.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Skirt (16694) | 18.0 |  |  | 2.5 | 20.5 | 18.8 | 12.7 | 15.9 | 18.2 | 18.0 | 18.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (52 of 2208 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 62.9 |  |  | 10.2 | 73.1 | 68.3 | 49.2 | 66.4 | 73.8 | 64.8 | 63.0 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Justice Sabatons (273919) | 55.4 |  |  | 10.2 | 65.6 | 61.5 | 44.7 | 60.3 | 66.7 | 58.0 | 56.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Monolith Sabatons (278439) | 64.6 |  |  |  | 64.6 | 63.3 | 40.1 | 57.2 | 66.2 | 51.5 | 49.7 | top, current | yes |
| 4 | Dreadbound Sabatons (278974) | 66.0 |  |  |  | 66.0 | 59.0 | 44.5 | 56.6 | 64.9 | 56.0 | 54.5 | top |  |
| 5 | Boots of Emerald Lightning (278444) | 48.8 |  |  |  | 48.8 | 56.6 | 33.0 | 40.0 | 59.6 | 40.6 | 41.2 | top |  |
| 6 | Justice Greaves (280926) | 57.8 |  |  | 0.6 | 58.4 | 50.1 | 39.0 | 47.3 | 51.9 | 52.8 | 52.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Pulsewalker Boots (278919) | 45.6 |  |  |  | 45.6 | 45.6 | 34.0 | 40.5 | 57.5 | 38.4 | 38.5 | top |  |
| 8 | Depleted Thorium Sabatons (279263) | 57.5 |  |  |  | 57.5 | 51.4 | 34.9 | 43.0 | 51.1 | 52.0 | 51.0 | top, guide |  |
| 9 | Soulforge Sabatons (226991) | 54.5 |  |  | 2.8 | 57.3 | 51.1 | 35.4 | 45.3 | 52.9 | 48.7 | 49.5 | top, guide |  |
| 10 | Rootbreaker Boots (278214) | 52.5 |  |  |  | 52.5 | 51.2 | 35.1 | 42.7 | 57.1 | 47.6 | 45.9 | top |  |
| 11 | Justice Treads (280932) | 55.0 |  |  | 1.0 | 56.0 | 46.7 | 37.8 | 44.5 | 48.9 | 49.2 | 50.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 12 | Stillwater Striders (278930) | 41.7 |  |  |  | 41.7 | 43.3 | 30.7 | 37.8 | 55.4 | 34.6 | 34.5 | top |  |
| 13 | Broodweaver's Sabatons (279496) | 55.0 |  |  |  | 55.0 | 48.3 | 35.7 | 41.3 | 48.8 | 49.0 | 49.7 | top |  |
| 14 | Shalehusk Boots (11787) | 48.8 |  |  |  | 48.8 | 45.2 | 33.9 | 43.8 | 54.1 | 38.0 | 37.5 | top |  |
| 15 | Boots of Hidden Tracks (278503) | 35.5 |  |  |  | 35.5 | 41.0 | 27.3 | 32.0 | 53.5 | 30.1 | 28.9 | top |  |
| 16 | Earthshaker Sabatons (278961) | 52.7 |  |  |  | 52.7 | 50.5 | 29.4 | 46.6 | 53.0 | 50.1 | 46.0 | top |  |
| 17 | Ashleaf Treads (278409) | 49.6 |  |  |  | 49.6 | 52.4 | 25.7 | 43.1 | 50.4 | 38.5 | 37.1 | top |  |
| 18 | Direclaw Greaves (278459) | 52.2 |  |  |  | 52.2 | 44.5 | 37.1 | 43.6 | 47.2 | 48.6 | 48.1 | top |  |
| 19 | Defiler's Plate Greaves (20208) | 44.8 |  |  | 2.6 | 47.5 | 46.0 | 32.5 | 38.5 | 51.3 | 42.7 | 42.0 | top |  |
| 20 | Foreststalker Treads (278480) | 41.3 |  |  |  | 41.3 | 41.3 | 28.7 | 36.1 | 51.1 | 34.1 | 34.3 | top |  |
| 21 | Deathbone Sabatons (14621) | 44.8 |  |  | 3.3 | 48.1 | 43.0 | 33.7 | 46.2 | 51.0 | 37.6 | 38.1 | top, guide |  |
| 22 | Ash Covered Boots (18716) | 35.8 |  |  |  | 35.8 | 37.8 | 25.9 | 37.1 | 50.5 | 25.7 | 24.4 | top |  |
| 23 | Grimy Metal Boots (18521) | 47.9 |  |  |  | 47.9 | 44.0 | 32.5 | 41.2 | 50.3 | 40.5 | 39.3 | top |  |
| 24 | Summitrider Footpads (278274) | 43.3 |  |  |  | 43.3 | 49.7 | 22.0 | 30.8 | 38.5 | 35.6 | 36.1 | top |  |
| 25 | Warder's Sabatons (250563) | 47.4 |  |  |  | 47.4 | 42.5 | 31.7 | 44.0 | 49.6 | 37.7 | 36.7 | top, guide |  |
| 26 | Ribsteel Footguards (13259) | 47.7 |  |  |  | 47.7 | 45.3 | 29.9 | 36.9 | 49.3 | 42.0 | 41.5 | top |  |
| 27 | Justice Greaves (273911) | 48.6 |  |  | 0.6 | 49.2 | 41.5 | 32.7 | 39.7 | 43.5 | 43.9 | 44.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 28 | Boots of Valor (16734) | 46.8 |  |  | 2.0 | 48.8 | 45.1 | 30.5 | 39.0 | 48.4 | 42.2 | 41.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Soulforge Warboots (226974) | 45.4 |  |  | 2.8 | 48.2 | 42.5 | 31.9 | 37.2 | 43.1 | 44.1 | 44.2 | top, guide |  |
| 30 | Master Cannoneer Boots (13381) | 47.7 |  |  |  | 47.7 | 44.0 | 26.4 | 37.0 | 42.1 | 38.4 | 38.5 | guide |  |
| 31 | Justice Treads (273915) | 46.5 |  |  | 1.0 | 47.5 | 39.1 | 32.4 | 38.1 | 41.4 | 41.5 | 43.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 33 | Froststride Sabatons (278316) | 47.1 |  |  |  | 47.1 | 41.1 | 30.1 | 35.1 | 41.5 | 41.5 | 43.1 | top |  |
| 37 | Fallen Grove Sabatons (278253) | 46.2 |  |  |  | 46.2 | 40.4 | 29.0 | 34.2 | 40.7 | 40.7 | 41.7 | top |  |
| 38 | Sentinel's Sabatons (250562) | 43.7 |  |  |  | 43.7 | 39.4 | 28.1 | 41.2 | 46.2 | 34.8 | 33.7 | top |  |
| 39 | Beaststalker's Boots (16675) | 32.9 |  |  | 1.1 | 34.0 | 36.6 | 25.7 | 29.6 | 45.7 | 29.3 | 28.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Defiler's Chain Greaves (20154) | 36.1 |  |  | 2.6 | 38.7 | 39.2 | 26.8 | 31.8 | 45.3 | 33.4 | 33.6 | set partner |  |
| 45 | Sapphiron's Scale Boots (13070) | 42.7 |  |  |  | 42.7 | 40.7 | 27.3 | 33.5 | 44.5 | 38.2 | 37.5 | guide |  |
| 49 | Lightforge Boots (16725) | 40.5 |  |  | 2.8 | 43.3 | 38.6 | 26.1 | 32.3 | 38.3 | 38.8 | 38.7 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Soulforge Treads (226983) | 38.8 |  |  | 2.8 | 41.6 | 36.2 | 28.0 | 31.8 | 37.0 | 37.1 | 38.2 | set partner |  |
| 56 | Shadowcraft Boots (16711) | 28.0 |  |  | 1.1 | 29.0 | 34.2 | 21.5 | 25.6 | 41.4 | 24.5 | 23.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Imperial Plate Boots (12426) | 34.0 |  |  | 6.8 | 40.8 | 36.8 | 26.9 | 32.0 | 36.8 | 37.5 | 37.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Entrenching Boots (22270) | 39.3 |  |  |  | 39.3 | 35.0 | 25.4 | 32.7 | 37.5 | 34.1 | 34.0 | guide |  |
| 90 | Blessed Plate Boots (250587) | 30.2 |  |  | 5.6 | 35.7 | 32.3 | 24.5 | 28.5 | 32.5 | 33.4 | 32.8 | set partner |  |
| 116 | Boots of Elements (16670) | 24.9 |  |  | 2.9 | 27.8 | 27.6 | 22.4 | 24.1 | 32.2 | 25.5 | 24.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Cadaverous Walkers (14641) | 26.7 |  |  | 3.2 | 29.9 | 27.5 | 17.5 | 21.9 | 26.5 | 26.0 | 26.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 179 | Dreadmist Sandals (16704) | 21.1 |  |  | 2.5 | 23.6 | 21.8 | 13.4 | 17.6 | 20.8 | 20.6 | 20.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | The Postmaster's Treads (13391) | 19.1 |  |  | 4.3 | 23.5 | 21.7 | 14.9 | 18.4 | 21.0 | 20.8 | 21.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 189 | Defias Enforcer's Prowlers (287021) | 21.0 |  |  |  | 21.0 | 19.1 | 11.2 | 15.0 | 18.1 | 17.8 | 18.1 | unvalued: set not in the sim |  |
| 202 | Wildheart Boots (16715) | 16.6 |  |  | 3.3 | 19.9 | 18.1 | 12.8 | 15.4 | 17.7 | 17.6 | 18.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Magister's Boots (16682) | 13.4 |  |  | 2.5 | 15.9 | 14.6 | 10.8 | 12.8 | 14.4 | 14.3 | 14.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 231 | Devout Sandals (16691) | 12.6 |  |  | 2.5 | 15.1 | 13.9 | 9.5 | 11.8 | 13.5 | 13.3 | 13.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 234 | Stormcloth Boots (10039) | 14.0 |  |  |  | 14.0 | 12.8 | 7.5 | 10.1 | 12.3 | 12.3 | 12.0 | unvalued: set not in the sim |  |

## finger (47 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Uncertain Circle (278945) | 24.1 |  |  |  | 24.1 | 30.3 | 16.0 | 26.3 | 40.4 | 21.7 | 18.7 | top |  |
| 2 | Basaltus' Seal (278269) | 37.5 |  |  |  | 37.5 | 34.5 | 25.9 | 33.6 | 40.3 | 32.5 | 31.7 | top, current |  |
| 3 | Gloomrunner's Ring (278426) | 28.9 |  |  |  | 28.9 | 38.7 | 15.7 | 22.5 | 35.2 | 22.8 | 22.2 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 27.1 |  |  |  | 27.1 | 27.7 | 13.8 | 32.2 | 35.0 | 20.7 | 17.7 | top, guide |  |
| 5 | Band of Fallen Ambition (280212) | 23.1 |  |  |  | 23.1 | 34.7 | 14.1 | 20.0 | 31.8 | 19.4 | 17.8 | top |  |
| 6 | Watcher's Signet of Vigilance (275980) | 24.7 |  |  |  | 24.7 | 25.5 | 12.9 | 30.7 | 33.0 | 18.7 | 15.7 | top |  |
| 7 | Nordrassil's Ward (279518) | 28.9 |  |  |  | 28.9 | 27.1 | 16.7 | 28.2 | 32.3 | 21.6 | 20.4 | top, current |  |
| 8 | Drakeclaw Band of Eluding (10795, suffix 1769) | 17.0 |  |  |  | 17.0 | 19.5 | 15.2 | 23.9 | 31.4 | 9.3 | 7.9 | top |  |
| 8 | Drakeclaw Band of the Monkey (10795, suffix 610) | 17.5 |  |  |  | 17.5 | 18.9 | 11.9 | 18.2 | 25.2 | 12.7 | 12.0 | guide |  |
| 9 | Tracker's Signet of Vigilance (275975) | 22.0 |  |  |  | 22.0 | 23.0 | 11.3 | 27.8 | 29.9 | 17.0 | 14.0 | top |  |
| 10 | Cutthroat's Signet (272408) | 21.8 |  |  |  | 21.8 | 29.7 | 13.4 | 18.1 | 29.8 | 17.3 | 16.7 | top, guide |  |
| 11 | Purified Loop (278927) | 27.3 |  |  |  | 27.3 | 25.6 | 17.6 | 26.5 | 29.4 | 21.4 | 20.4 | top |  |
| 12 | Band of the Bound Wyrm (278395) | 22.6 |  |  |  | 22.6 | 28.1 | 11.1 | 16.1 | 20.4 | 18.6 | 17.9 | top |  |
| 13 | Signet of Darkhallow (278981) | 23.0 |  |  |  | 23.0 | 27.5 | 11.2 | 16.6 | 20.8 | 19.7 | 19.5 | top |  |
| 14 | Ring of Root and Star (278506) | 21.4 |  |  |  | 21.4 | 22.7 | 9.7 | 25.1 | 27.4 | 18.5 | 15.2 | top |  |
| 15 | Warden's Signet of Ferocity (275981) | 22.2 |  |  |  | 22.2 | 26.3 | 10.1 | 15.4 | 19.5 | 17.7 | 17.8 | top, guide |  |
| 16 | Nighthunt Signet (278547) | 21.5 |  |  |  | 21.5 | 22.9 | 14.3 | 18.4 | 26.1 | 19.5 | 18.5 | top |  |
| 17 | Prismatic Band of Eluding (12017, suffix 1772) | 13.2 |  |  |  | 13.2 | 16.2 | 12.2 | 17.4 | 25.5 | 7.9 | 6.9 | top |  |
| 18 | Initiate's Signet of Vigilance (275971) | 17.7 |  |  |  | 17.7 | 19.0 | 9.2 | 23.9 | 25.4 | 13.9 | 11.0 | top |  |
| 19 | Innervating Band (18701) | 15.8 |  |  |  | 15.8 | 19.0 | 11.5 | 14.3 | 24.9 | 13.1 | 12.5 | top |  |
| 20 | Ring of Awareness (272409) | 19.3 |  |  |  | 19.3 | 18.4 | 11.9 | 22.9 | 24.5 | 12.7 | 11.5 | top, guide |  |
| 21 | Watcher's Signet of Ferocity (275976) | 20.2 |  |  |  | 20.2 | 24.4 | 9.1 | 14.0 | 17.8 | 16.0 | 16.1 | top |  |
| 22 | Warden's Signet of Brilliance (275982) | 24.3 |  |  |  | 24.3 | 20.3 | 15.1 | 20.2 | 21.1 | 20.7 | 20.8 | top, guide |  |
| 23 | Jungle Ring of Eluding (12016, suffix 1771) | 12.7 |  |  |  | 12.7 | 15.4 | 11.6 | 16.7 | 24.2 | 7.4 | 6.4 | top |  |
| 24 | Don Julio's Band (19325) | 22.5 |  |  |  | 22.5 | 24.1 | 11.9 | 17.9 | 19.4 | 17.3 | 18.2 | top, guide |  |
| 25 | Rune Band of Wizardry (22339) | 18.7 |  |  |  | 18.7 | 23.5 | 9.0 | 12.6 | 17.4 | 15.9 | 15.2 | top, guide |  |
| 26 | Ring of Last Light (278311) | 22.4 |  |  |  | 22.4 | 23.1 | 11.4 | 18.2 | 19.4 | 18.3 | 18.5 | top |  |
| 27 | Dark Iron Ring of Eluding (11945, suffix 1766) | 12.1 |  |  |  | 12.1 | 14.6 | 11.0 | 16.1 | 23.0 | 6.9 | 6.0 | top |  |
| 28 | Arctic Ring of Eluding (12014, suffix 1766) | 12.1 |  |  |  | 12.1 | 14.6 | 11.0 | 16.1 | 23.0 | 6.9 | 6.0 | top |  |
| 30 | Myrmidon's Signet (2246) | 19.9 |  |  |  | 19.9 | 20.7 | 10.3 | 15.6 | 22.5 | 17.3 | 16.5 | top |  |
| 31 | Tracker's Signet of Ferocity (275972) | 18.1 |  |  |  | 18.1 | 22.4 | 8.0 | 12.5 | 16.0 | 14.2 | 14.4 | top |  |
| 32 | Ezra's Seal of Authenticity (276396) | 18.7 |  |  |  | 18.7 | 18.3 | 10.7 | 19.3 | 22.3 | 13.3 | 12.3 | top, guide |  |
| 33 | Band of the Steadfast Hero (22331) | 18.6 |  |  |  | 18.6 | 17.6 | 10.7 | 20.2 | 22.1 | 12.9 | 11.9 | top, guide |  |
| 35 | Venomvessel Ring (280015) | 16.9 |  |  |  | 16.9 | 21.6 | 6.4 | 11.2 | 14.8 | 13.0 | 13.0 | guide |  |
| 40 | Watcher's Signet of Brilliance (275977) | 20.6 |  |  |  | 20.6 | 16.9 | 13.2 | 17.5 | 17.8 | 17.5 | 17.7 | top |  |
| 47 | Band of the Better Half (284716) | 15.6 |  |  |  | 15.6 | 17.9 | 5.6 | 18.3 | 19.9 | 16.7 | 12.9 | top |  |
| 57 | Don Mauricio's Band of Domination (22433) | 18.9 |  |  |  | 18.9 | 15.2 | 11.8 | 16.0 | 16.2 | 15.7 | 16.1 | top, guide |  |
| 59 | Ring of Feral Hunger (279512) | 18.4 |  |  |  | 18.4 | 17.4 | 9.8 | 14.2 | 16.5 | 17.1 | 16.4 | top |  |
| 60 | Blackstone Ring (17713) | 13.8 |  |  |  | 13.8 | 18.4 | 6.2 | 9.6 | 12.3 | 10.7 | 10.8 | guide |  |
| 61 | Dragonslayer's Signet (18403) | 18.3 |  |  |  | 18.3 | 14.6 | 11.4 | 15.6 | 15.5 | 15.0 | 16.3 | top |  |
| 63 | Band of Flesh (13373) | 17.8 |  |  |  | 17.8 | 17.5 | 8.8 | 12.9 | 17.9 | 15.5 | 15.0 | guide |  |
| 64 | Sawyer Family Seal (276333) | 17.7 |  |  |  | 17.7 | 16.0 | 11.9 | 12.7 | 16.7 | 16.6 | 16.8 | top |  |
| 66 | Ouroboros Ring (260216) | 17.1 |  |  |  | 17.1 | 16.0 | 8.6 | 11.7 | 15.5 | 15.4 | 14.9 | guide |  |
| 73 | The Postmaster's Seal (13392) | 10.6 |  |  | 4.3 | 15.0 | 14.3 | 10.8 | 12.5 | 13.9 | 14.0 | 13.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 75 | Naglering (11669) | 16.5 | -4.5 |  |  | 12.0 | 10.9 | 5.5 | 11.8 | 14.4 | 7.4 | 6.9 | guide |  |
| 83 | Blood of the Martyr (17045) | 13.7 |  |  |  | 13.7 | 12.7 | 7.7 | 10.2 | 12.1 | 12.0 | 12.1 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (68 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Frostwolf Insignia Rank 6 (17909) | 16.1 |  |  |  | 16.1 | 17.6 | 13.8 | 23.2 | 28.3 | 7.1 | 5.9 | top, current: unmodelled use |  |
| 2 | Onyxia Blood Talisman (18406) | 15.6 |  |  |  | 15.6 | 16.2 | 14.5 | 25.7 | 27.6 | 7.5 | 6.1 | top, current |  |
| 3 | Seed of Eternity (278208) | 18.8 |  |  |  | 18.8 | 17.7 | 12.1 | 23.2 | 24.7 | 11.1 | 10.3 | top |  |
| 4 | The Lion Horn of Stormwind (14557) | 8.6 | 10.0 |  |  | 18.7 | 18.3 | 17.3 | 24.4 | 24.4 | 13.7 | 13.0 | top, guide |  |
| 5 | Defender's Grip Stabilizer (272440) | 14.0 |  |  |  | 14.0 | 13.4 | 11.8 | 23.3 | 23.4 | 6.0 | 4.8 | top, guide |  |
| 6 | Cannonball Runner (13382) | 3.7 | 15.0 |  |  | 18.7 | 21.2 | 16.4 | 17.5 | 18.4 | 17.7 | 17.7 | top |  |
| 7 | Vigilance Charm (18370) | 2.1 | 14.3 |  |  | 16.3 | 16.5 | 15.2 | 16.2 | 16.3 | 16.8 | 16.3 | top |  |
| 8 | Prism of Duality (278304) | 8.8 | 1.2 |  |  | 10.0 | 15.9 | 4.5 | 7.1 | 9.3 | 7.6 | 7.5 | top |  |
| 9 | Chained Essence of Eranikus (10455) | 0.0 | 15.4 |  |  | 15.4 | 15.4 | 15.4 | 15.4 | 15.4 | 15.4 | 15.4 | top |  |
| 10 | Smotts' Compass (4130) | 8.1 |  |  |  | 8.1 | 8.8 | 6.9 | 11.6 | 14.1 | 3.5 | 2.9 | top, guide |  |
| 11 | Mark of Tyranny (13966) | 8.1 |  |  |  | 8.1 | 8.8 | 6.9 | 11.6 | 14.1 | 3.5 | 2.9 | top, guide |  |
| 12 | Frostwolf Insignia Rank 3 (17906) | 8.1 |  |  |  | 8.1 | 8.8 | 6.9 | 11.6 | 14.1 | 3.5 | 2.9 | top, unvalued: unmodelled use |  |
| 13 | Frostwolf Insignia Rank 4 (17907) | 8.1 |  |  |  | 8.1 | 8.8 | 6.9 | 11.6 | 14.1 | 3.5 | 2.9 | top, unvalued: unmodelled use |  |
| 14 | Frostwolf Insignia Rank 5 (17908) | 8.1 |  |  |  | 8.1 | 8.8 | 6.9 | 11.6 | 14.1 | 3.5 | 2.9 | top, unvalued: unmodelled use |  |
| 15 | Arena Grand Master (19024) | 8.1 |  |  |  | 8.1 | 8.8 | 6.9 | 11.6 | 14.1 | 3.5 | 2.9 | top, guide: unmodelled use |  |
| 16 | Left Tusk of Umbrinoth (278990) | 8.1 |  |  |  | 8.1 | 13.5 | 3.0 | 5.4 | 7.4 | 5.9 | 5.8 | top |  |
| 17 | Blackhand's Breadth (13965) | 6.0 | 6.4 |  |  | 12.5 | 9.7 | 11.5 | 13.1 | 11.3 | 10.9 | 11.7 | top |  |
| 18 | Smolderweb's Eye (13213) | 7.8 |  |  |  | 7.8 | 12.9 | 3.2 | 5.6 | 7.2 | 6.0 | 5.6 | top, guide |  |
| 19 | The Hanging Thread (278939) | 12.1 |  |  |  | 12.1 | 11.1 | 7.2 | 8.7 | 11.2 | 9.6 | 8.9 | top |  |
| 20 | Adaptive Combat Assistant (272437) | 3.6 | 2.5 |  |  | 6.1 | 8.5 | 3.3 | 11.2 | 11.2 | 7.6 | 4.9 | top, guide |  |
| 21 | Fingerbreaker Stamp (276743) | 6.5 |  |  |  | 6.5 | 6.2 | 5.4 | 10.7 | 10.8 | 2.8 | 2.2 | top |  |
| 22 | Weakness Analyzer (272438) | 7.9 | 2.8 |  |  | 10.7 | 10.3 | 8.9 | 9.5 | 10.4 | 10.6 | 9.8 | top |  |
| 23 | Rune of the Guard Captain (19120) | 6.3 |  |  |  | 6.3 | 9.8 | 3.0 | 4.5 | 5.8 | 4.8 | 4.8 | top |  |
| 24 | Defiler's Talisman (20072) | 9.6 |  |  |  | 9.6 | 8.8 | 3.7 | 6.3 | 8.0 | 7.8 | 7.9 | top, unvalued: unmodelled use |  |
| 25 | Demon's Blood (10779) | 6.0 |  |  |  | 6.0 | 5.3 | 5.4 | 8.3 | 9.4 | 2.7 | 1.5 | top |  |
| 26 | Darkmoon Card: Heroism (19287) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | 9.2 | top |  |
| 27 | Relentless Raider's Seal (272060) | 8.8 |  |  |  | 8.8 | 8.6 | 3.7 | 5.6 | 7.9 | 7.6 | 7.1 | top |  |
| 28 | Shen'dralar Relic (277559) | 8.7 |  |  |  | 8.7 | 8.8 | 3.9 | 5.4 | 8.2 | 7.7 | 6.8 | top, guide |  |
| 29 | Right Tusk of Umbrinoth (280573) | 3.6 |  |  |  | 3.6 | 6.1 | 0.8 | 8.7 | 8.7 | 5.1 | 2.5 | top |  |
| 31 | Defiler's Talisman (21115) | 8.0 |  |  |  | 8.0 | 7.3 | 3.1 | 5.3 | 6.7 | 6.5 | 6.6 | top, unvalued: unmodelled use |  |
| 32 | Darkspear Voodoo Seal (272061) | 7.9 |  |  |  | 7.9 | 6.5 | 3.6 | 5.2 | 6.4 | 6.5 | 6.7 | top |  |
| 33 | Force of Will (11810) | 4.3 | 0.7 |  |  | 5.0 | 4.8 | 4.3 | 7.8 | 7.9 | 2.5 | 2.2 | guide |  |
| 34 | Guardian Talisman (1490) | 7.2 |  |  |  | 7.2 | 6.6 | 2.7 | 4.7 | 6.0 | 5.9 | 5.9 | top, guide |  |
| 35 | Hand of Justice (11815) | 1.0 | 5.7 |  |  | 6.7 | 6.8 | 6.7 | 6.6 | 6.7 | 6.6 | 6.7 | top |  |
| 36 | Briarwood Reed (12930) | 6.6 |  |  |  | 6.6 | 6.3 | 5.1 | 5.6 | 6.3 | 6.5 | 5.8 | guide |  |
| 37 | Zarla's Snack Pouch (276744) | 6.1 |  |  |  | 6.1 | 6.3 | 5.0 | 5.9 | 5.9 | 6.5 | 5.2 | top |  |
| 40 | Glimmering Mithril Insignia (10418) | 5.2 |  |  |  | 5.2 | 4.9 | 4.0 | 3.5 | 5.4 | 5.1 | 5.0 | unvalued: unmodelled use |  |
| 41 | Heart of Wyrmthalak (22321) | 0.0 | 4.7 |  |  | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.9 | 4.9 | guide |  |
| 46 | Ultra-Flash Shadow Reflector (18639) | 2.3 |  |  |  | 2.3 | 1.6 | 2.4 | 1.6 | 2.9 | 1.2 | 0.0 | unvalued: unmodelled use |  |
| 62 | Smoking Heart of the Mountain (11811) | 1.5 |  |  |  | 1.5 | 1.5 | 1.5 | 1.5 | 1.7 | 1.5 | 0.6 | guide |  |
| 63 | Heart of Noxxion (17744) | 1.1 |  |  |  | 1.1 | 1.5 | 1.1 | 1.7 | 1.2 | 1.6 | 0.9 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.2 | 0.2 | unvalued: unmodelled use |  |
| 74 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 112 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 117 | Darkmoon Card: Maelstrom (19289) | 0.0 | -1.3 |  |  | -1.3 | -1.3 | -1.3 | -1.3 | -1.3 | -1.3 | -1.3 | guide |  |

## mainhand (38 of 666 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blade of Necromancy (22332) | 31.6 |  |  |  | 31.6 | 30.0 | 24.4 | 26.7 | 30.3 | 31.1 | 27.8 | top, current | yes |
| 2 | Hand of Edward the Odd (2243) | 40.1 |  | -11.2 |  | 28.9 | 26.8 | 20.0 | 22.9 | 27.1 | 28.1 | 24.7 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 24.3 | 3.4 |  | 27.7 | 27.7 | 27.7 | 27.7 | 27.7 | 27.7 | 27.7 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 29.3 |  | -4.8 |  | 24.5 | 22.8 | 15.3 | 18.7 | 22.4 | 22.9 | 20.6 | top, guide |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 24.5 |  | -10.4 |  | 14.1 | 12.7 | 6.3 | 9.3 | 12.4 | 12.8 | 10.8 | top |  |
| 6 | Amalgamation Splitter (280207) | 15.3 | 15.7 | -26.7 |  | 4.2 | 7.2 | -0.1 | 2.7 | 12.6 | 1.6 | 1.0 | top |  |
| 7 | Hanzo Sword (8190) | 0.0 | 7.4 | 4.5 |  | 12.0 | 12.0 | 12.0 | 12.0 | 12.0 | 12.0 | 12.0 | top |  |
| 8 | Swiftstrike Cudgel (11964) | 8.8 |  | -5.4 |  | 3.4 | 8.5 | -0.3 | 1.7 | 6.3 | 1.3 | 1.0 | top |  |
| 9 | Bone Slicing Hatchet (18737) | 11.5 |  | -11.6 |  | -0.2 | 2.8 | -2.5 | -0.7 | 8.1 | -2.1 | -2.7 | top |  |
| 10 | The Jaw Breaker (22322) | 6.5 |  | -0.6 |  | 5.9 | 3.2 | 4.9 | 6.6 | 4.7 | 4.3 | 5.2 | top |  |
| 11 | Quel'Serrar (18348) | 10.4 | 31.3 | -38.5 |  | 3.1 | 2.3 | -3.3 | -0.4 | 1.4 | 1.2 | 1.3 | top |  |
| 12 | Eluvi'tor (284042) | 0.0 |  | 1.2 |  | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | top |  |
| 13 | Grave Scepter (15863) | 20.5 |  | -20.4 |  | 0.1 | -1.0 | -4.4 | -3.0 | -0.8 | -0.3 | -2.0 | top, guide |  |
| 14 | Masterwork Stormhammer (12794) | 0.0 | 0.6 | -1.1 |  | -0.5 | -0.5 | -0.5 | -0.5 | -0.5 | -0.5 | -0.5 | top |  |
| 15 | Soul Breaker (13408) | 0.0 | 4.3 | -5.6 |  | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | -1.4 | top |  |
| 16 | Silent Fang (13953) | 0.0 |  | -1.9 |  | -1.9 | -1.9 | -1.9 | -1.9 | -1.9 | -1.9 | -1.9 | top, unvalued: unmodelled chance on hit |  |
| 17 | Riftbite (278665) | 0.0 |  | -12.1 |  | -12.1 | -12.1 | -12.1 | -12.1 | -12.1 | -12.1 | -12.1 | top |  |
| 18 | Mirah's Song (15806) | 7.0 |  | -28.2 |  | -21.2 | -18.8 | -22.1 | -20.7 | -15.0 | -21.5 | -22.4 | top |  |
| 19 | Felstone Reaver of the Channeler (15239, suffix 990622) | 29.3 |  | -45.2 |  | -16.0 | -17.7 | -25.2 | -21.7 | -18.0 | -17.5 | -19.9 | top |  |
| 20 | Eventide Blade (278221) | 49.1 |  | -66.0 |  | -16.9 | -21.9 | -27.8 | -22.9 | -19.9 | -19.2 | -22.9 | top |  |
| 21 | Linken's Sword of Mastery (11902) | 0.0 | 12.4 | -30.3 |  | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | top |  |
| 22 | Beastbreaker (278222) | 7.0 |  | -25.7 |  | -18.6 | -19.0 | -22.1 | -20.6 | -19.6 | -19.8 | -19.7 | top |  |
| 24 | Sang'thraze the Deflector (9379) | 0.0 |  | -20.1 |  | -20.1 | -20.1 | -20.1 | -20.1 | -20.1 | -20.1 | -20.1 | top |  |
| 27 | Fist of Stone (17733) | 8.8 |  | -30.4 |  | -21.6 | -22.3 | -27.0 | -24.6 | -23.0 | -23.2 | -23.1 | unvalued: unmodelled chance on hit |  |
| 31 | Iceblade Hacker (13952) | 0.0 | 56.4 | -81.2 |  | -24.8 | -24.8 | -24.8 | -24.8 | -24.8 | -24.8 | -24.8 | guide |  |
| 35 | Greenhammer (279261) | 21.6 |  | -57.7 |  | -36.1 | -30.0 | -46.6 | -41.4 | -32.8 | -40.7 | -41.0 | guide |  |
| 36 | Fist of Stone (17943) | 2.1 |  | -32.2 |  | -30.1 | -30.2 | -30.6 | -30.8 | -30.0 | -30.1 | -30.2 | unvalued: unmodelled chance on hit |  |
| 46 | Fist of the Damned (10804) | 2.2 |  | -43.0 |  | -40.9 | -41.0 | -41.2 | -39.5 | -39.4 | -42.1 | -42.3 | unvalued: unmodelled chance on hit |  |
| 48 | Ironwood Blade (279259) | 18.6 |  | -62.6 |  | -44.0 | -39.8 | -55.4 | -49.8 | -46.2 | -47.4 | -47.8 | guide |  |
| 53 | Jang'thraze the Protector (9380) | 0.0 |  | -43.1 |  | -43.1 | -43.1 | -43.1 | -43.1 | -43.1 | -43.1 | -43.1 | unvalued: unmodelled use, chance on hit |  |
| 54 | Jang'thraze the Protector (11086) | 0.0 |  | -43.1 |  | -43.1 | -43.1 | -43.1 | -43.1 | -43.1 | -43.1 | -43.1 | unvalued: unmodelled use, chance on hit |  |
| 55 | Mastersmith's Hammer (18048) | 45.2 |  | -91.5 |  | -46.2 | -43.5 | -62.6 | -56.1 | -49.4 | -50.2 | -53.3 | guide |  |
| 56 | Hammer of the Fallen Thane (227935) | 34.2 |  | -77.8 |  | -43.6 | -45.8 | -52.5 | -49.5 | -45.6 | -44.9 | -47.3 | guide: unmodelled chance on hit |  |
| 77 | Arbiter's Blade (11784) | 38.1 |  | -97.1 |  | -58.9 | -57.4 | -72.1 | -66.9 | -61.6 | -62.0 | -64.5 | guide |  |
| 79 | Elderwild Construction Hammer (281586) | 36.7 |  | -95.1 |  | -58.5 | -60.6 | -69.1 | -65.2 | -60.8 | -60.3 | -62.7 | guide |  |
| 128 | Serenity (12781) | 0.0 |  | -84.5 |  | -84.5 | -84.5 | -84.5 | -84.5 | -84.5 | -84.5 | -84.5 | unvalued: unmodelled chance on hit |  |
| 133 | Mass of McGowan (13006) | 10.0 |  | -96.1 |  | -86.1 | -86.6 | -92.1 | -88.9 | -87.4 | -87.0 | -87.5 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -102.3 |  | -102.3 | -102.3 | -102.3 | -102.3 | -102.3 | -102.3 | -102.3 | unvalued: unmodelled chance on hit |  |

## offhand (55 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 209.8 |  |  |  | 209.8 | 186.4 | 148.9 | 157.5 | 191.5 | 191.5 | 194.8 | top, top shield, current |  |
| 2 | Bulwark of Lost Seasons (278216) | 203.9 |  |  |  | 203.9 | 175.6 | 146.9 | 160.4 | 192.1 | 182.7 | 185.5 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 199.4 |  |  |  | 199.4 | 174.0 | 144.0 | 161.1 | 193.0 | 176.0 | 177.5 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 194.3 |  |  |  | 194.3 | 165.1 | 138.8 | 147.5 | 176.0 | 176.8 | 180.6 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 189.6 |  |  |  | 189.6 | 163.3 | 137.8 | 141.9 | 174.4 | 175.5 | 178.8 | top, top shield, guide |  |
| 6 | Intricately Runed Shield (18696) | 174.9 |  |  |  | 174.9 | 150.6 | 128.7 | 131.5 | 161.4 | 162.5 | 165.3 | top, top shield, guide |  |
| 7 | Barrier Shield (18499) | 174.1 |  |  |  | 174.1 | 153.4 | 127.7 | 136.1 | 161.7 | 154.7 | 157.8 | top, top shield, guide |  |
| 8 | Bloodfur Bulwark (280063) | 171.8 |  |  |  | 171.8 | 151.7 | 122.4 | 133.5 | 158.3 | 151.1 | 154.0 | top, top shield, guide |  |
| 9 | Draconian Deflector (12602) | 167.6 |  |  |  | 167.6 | 144.5 | 122.3 | 135.4 | 160.9 | 148.8 | 150.7 | top, top shield, guide |  |
| 10 | Avalanchion's Stony Hide (18673) | 166.0 |  |  |  | 166.0 | 142.9 | 118.7 | 123.9 | 151.8 | 152.7 | 155.6 | top, top shield |  |
| 11 | Petrified Bark Shield (18352) | 165.0 |  |  |  | 165.0 | 142.0 | 123.9 | 125.1 | 152.8 | 154.5 | 156.8 | top, top shield |  |
| 12 | Draconian Aegis of the Legion (22336) | 164.7 |  |  |  | 164.7 | 141.7 | 119.3 | 124.2 | 150.5 | 151.8 | 153.9 | top, top shield, guide |  |
| 13 | Skullflame Shield (1168) | 158.1 | 6.1 |  |  | 164.2 | 140.8 | 122.4 | 125.0 | 150.9 | 151.5 | 153.9 | top, top shield, guide |  |
| 14 | Darrowshire Strongguard (14002) | 163.9 |  |  |  | 163.9 | 141.4 | 119.0 | 128.4 | 153.6 | 148.4 | 150.2 | top, top shield, guide |  |
| 15 | Sacred Protector (16998) | 161.0 |  |  |  | 161.0 | 138.2 | 114.3 | 120.3 | 146.3 | 147.1 | 150.7 | top, guide |  |
| 16 | Observer's Shield (18485) | 159.6 |  |  |  | 159.6 | 142.5 | 112.9 | 119.3 | 145.5 | 145.0 | 148.6 | top, guide |  |
| 17 | Raptorscale Bulwark (280014) | 158.8 |  |  |  | 158.8 | 137.7 | 117.5 | 124.4 | 149.6 | 146.1 | 147.2 | top |  |
| 18 | Masterwork Shield of Blocking (10271, suffix 1678) | 158.8 |  |  |  | 158.8 | 144.2 | 110.9 | 129.5 | 146.8 | 132.1 | 134.0 | top |  |
| 18 | Masterwork Shield of the Monkey (10271, suffix 612) | 154.0 |  |  |  | 154.0 | 135.7 | 112.3 | 117.5 | 148.4 | 140.8 | 143.0 | top |  |
| 19 | Hyperion Shield of Blocking (10367, suffix 1678) | 158.8 |  |  |  | 158.8 | 144.2 | 110.9 | 129.5 | 146.8 | 132.1 | 134.0 | top |  |
| 19 | Hyperion Shield of the Monkey (10367, suffix 612) | 154.0 |  |  |  | 154.0 | 135.7 | 112.3 | 117.5 | 148.4 | 140.8 | 143.0 | top |  |
| 20 | Exalted Shield of Blocking (14982, suffix 1678) | 158.8 |  |  |  | 158.8 | 144.2 | 110.9 | 129.5 | 146.8 | 132.1 | 134.0 | top, top shield |  |
| 20 | Exalted Shield of the Monkey (14982, suffix 612) | 154.0 |  |  |  | 154.0 | 135.7 | 112.3 | 117.5 | 148.4 | 140.8 | 143.0 | top |  |
| 21 | Antique Bulwark (281637) | 158.3 |  |  |  | 158.3 | 136.6 | 113.4 | 126.0 | 150.3 | 140.6 | 142.5 | top |  |
| 22 | Rattlecage Buckler (14528) | 157.7 |  |  |  | 157.7 | 135.1 | 114.5 | 118.6 | 144.1 | 144.6 | 147.5 | top |  |
| 23 | Husk of Nerub'enkan (13529) | 157.7 |  |  |  | 157.7 | 136.0 | 113.5 | 120.9 | 145.3 | 144.2 | 145.9 | top |  |
| 24 | Argent Defender (13243) | 157.4 |  |  |  | 157.4 | 135.0 | 112.5 | 117.7 | 143.3 | 144.3 | 147.1 | top, guide |  |
| 25 | Plague Defiled Buckler (276456) | 157.4 |  |  |  | 157.4 | 135.8 | 113.8 | 119.1 | 143.7 | 145.3 | 146.8 | top |  |
| 26 | Mercurial Guard of Blocking (10158, suffix 1678) | 156.4 |  |  |  | 156.4 | 142.2 | 109.2 | 127.7 | 144.6 | 129.9 | 131.7 | top |  |
| 27 | Dreadguard's Protector (18756) | 156.3 |  |  |  | 156.3 | 134.5 | 112.4 | 118.1 | 143.0 | 145.0 | 146.8 | top |  |
| 28 | Triumphant Shield of the Monkey (15687, suffix 614) | 154.8 |  |  |  | 154.8 | 136.5 | 112.6 | 118.0 | 149.1 | 141.5 | 143.6 | top |  |
| 34 | Garrett Family Crest (13083) | 151.7 |  |  |  | 151.7 | 131.2 | 112.3 | 115.4 | 142.4 | 139.6 | 142.5 | guide |  |
| 60 | Blackskull Shield (1169) | 136.1 |  |  |  | 136.1 | 119.4 | 96.7 | 107.1 | 129.3 | 126.8 | 126.6 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 15.1 |  |  |  | 15.1 | 17.2 | 9.8 | 12.8 | 21.2 | 12.5 | 12.0 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 15.1 |  |  |  | 15.1 | 17.2 | 9.8 | 12.8 | 21.2 | 12.5 | 12.0 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 15.1 |  |  |  | 15.1 | 17.2 | 9.8 | 12.8 | 21.2 | 12.5 | 12.0 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 13.8 |  |  |  | 13.8 | 15.6 | 8.9 | 11.7 | 19.3 | 11.4 | 11.0 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 13.8 |  |  |  | 13.8 | 15.6 | 8.9 | 11.7 | 19.3 | 11.4 | 11.0 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 13.8 |  |  |  | 13.8 | 15.6 | 8.9 | 11.7 | 19.3 | 11.4 | 11.0 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 13.8 |  |  |  | 13.8 | 15.6 | 8.9 | 11.7 | 19.3 | 11.4 | 11.0 | top held |  |
| 99 | Mystical Orb of Agility (15938, suffix 212) | 8.1 |  |  |  | 8.1 | 11.6 | 8.2 | 9.0 | 17.7 | 6.8 | 6.1 | top held |  |
| 100 | Councillor's Scepter of Agility (15939, suffix 212) | 8.1 |  |  |  | 8.1 | 11.6 | 8.2 | 9.0 | 17.7 | 6.8 | 6.1 | top held |  |
| 102 | Arachnidian Branch of Agility (15985, suffix 212) | 8.1 |  |  |  | 8.1 | 11.6 | 8.2 | 9.0 | 17.7 | 6.8 | 6.1 | top held |  |
| 103 | Tome of the Darkspear Prophecy (272087) | 17.4 |  |  |  | 17.4 | 16.1 | 8.3 | 12.3 | 15.0 | 14.7 | 14.9 | top held |  |
| 104 | Tome of Knowledge (13385) | 13.0 |  |  |  | 13.0 | 14.5 | 8.3 | 11.3 | 17.4 | 11.4 | 11.1 | top held |  |
| 107 | Despair's End (278405) | 17.3 |  |  |  | 17.3 | 16.0 | 9.0 | 12.6 | 15.1 | 14.9 | 15.3 | top held |  |
| 108 | Brightly Glowing Stone (18523) | 15.6 |  |  |  | 15.6 | 14.5 | 7.7 | 11.1 | 13.6 | 13.5 | 13.1 | top held |  |
| 112 | Faintly Glowing Orb (279912) | 15.2 |  |  |  | 15.2 | 14.1 | 7.7 | 10.9 | 13.3 | 13.2 | 12.8 | top held |  |
| 113 | Tome of the Lost (22253) | 14.6 |  |  |  | 14.6 | 13.6 | 8.9 | 11.2 | 13.2 | 13.2 | 12.8 | top held |  |
| 114 | Lei of the Lifegiver (19312) | 13.9 |  |  |  | 13.9 | 12.2 | 7.9 | 10.2 | 12.1 | 12.4 | 11.9 | top held |  |
| 115 | Tome of the Darkspear Prophecy (272088) | 13.6 |  |  |  | 13.6 | 12.6 | 6.3 | 9.5 | 11.7 | 11.4 | 11.7 | top held |  |
| 118 | Therazane's Touch (19315) | 12.7 |  |  |  | 12.7 | 12.1 | 9.8 | 10.8 | 12.2 | 12.5 | 11.2 | top held |  |
| 130 | Furbolg Medicine Pouch (16768) | 8.0 |  |  |  | 8.0 | 7.3 | 3.1 | 5.3 | 6.7 | 6.5 | 6.6 | unvalued: unmodelled use |  |
| 149 | Testament of Hope (13315) | 2.6 |  |  |  | 2.6 | 2.5 | 2.0 | 2.2 | 2.5 | 2.6 | 2.3 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -8.4 |  |  |  | -8.4 | -12.3 | -8.5 | -9.3 | -18.8 | -7.1 | -6.1 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 22.4 |  |  |  | 22.4 | 20.0 | 19.6 | 17.2 | 22.9 | 23.0 | 23.3 | top, current |  |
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

