# Shortlist: paladin_protection_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `62893476be4bcb6d31b1`, in 6m56s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.4% (above 8% hit), Defense 398.0 (below 440 Defense), miss+dodge+parry+block 58.0% (below uncrushable).

Final set: hit 7.6% (below 8% hit), Defense 404.0 (below 440 Defense), miss+dodge+parry+block 60.7% (below uncrushable).

Weights per point (the six largest):

- current: Dodge 6.7891, Parry 6.4043, Block 4.6434, Expertise 3.5396, Crit 3.2393, MeleeHaste 3.1580
- below 8% hit: Hit 6.7181, Parry 4.3566, Dodge 4.2990, Block 3.5826, Crit 3.3314, Expertise 1.8190
- above 8% hit: Parry 5.8350, Dodge 5.4932, Block 4.0307, Crit 3.1706, MeleeHaste 2.3534, Expertise 2.3122
- below 440 Defense: Dodge 3.6753, Parry 3.1087, Crit 2.7813, Block 1.9249, MeleeHaste 1.6727, Hit 1.4784
- above 440 Defense: Parry 6.6869, Dodge 6.3006, Block 3.3924, Expertise 3.3528, Crit 2.7367, Hit 1.9284
- below uncrushable: Expertise 4.3951, Crit 2.9711, Parry 2.9479, Dodge 2.8558, MeleeHaste 2.0942, Hit 1.5795
- above uncrushable: Expertise 4.2159, Parry 3.0219, Crit 2.8310, Dodge 2.6837, MeleeHaste 2.3023, Hit 1.6142

## head (50 of 2530 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 47.5 |  |  | 1.4 | 49.0 | 43.2 | 45.0 | 39.2 | 44.9 | 31.0 | 32.2 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Vanguard Greathelm (279490) | 40.7 |  |  |  | 40.7 | 37.1 | 37.7 | 36.8 | 39.6 | 31.9 | 32.9 | top |  |
| 3 | Helm of the Unbreakable (278315) | 39.5 |  |  |  | 39.5 | 32.9 | 34.9 | 32.2 | 38.2 | 32.1 | 32.7 | top |  |
| 4 | Stalwart Helm (250599) | 29.8 |  |  |  | 29.8 | 37.5 | 26.9 | 25.2 | 26.7 | 23.9 | 23.6 | top, guide |  |
| 5 | Crown of the Crescent Hunt (278302) | 35.7 |  |  |  | 35.7 | 36.1 | 32.1 | 24.5 | 33.6 | 26.5 | 27.5 | top |  |
| 6 | Lionheart Helm (12640) | 27.9 |  |  |  | 27.9 | 35.1 | 24.9 | 22.9 | 23.8 | 22.4 | 22.1 | top, guide |  |
| 7 | Judgement Crown (16955) | 34.8 |  |  |  | 34.8 | 34.0 | 32.5 | 31.8 | 32.6 | 29.9 | 30.4 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 8 | Soulforge Faceguard (226989) | 32.1 |  |  | 2.2 | 34.3 | 31.4 | 31.7 | 31.5 | 33.2 | 27.9 | 29.3 | top, guide |  |
| 9 | Helm of the Empty Vessel (278432) | 33.2 |  |  |  | 33.2 | 30.3 | 29.6 | 28.1 | 31.6 | 30.0 | 30.4 | top |  |
| 10 | Enriched Thorium Helm (250597) | 32.9 |  |  |  | 32.9 | 29.3 | 30.6 | 29.2 | 32.0 | 24.7 | 25.3 | top, guide |  |
| 11 | Hood of Fractured Halls (278972) | 28.1 |  |  |  | 28.1 | 32.5 | 25.0 | 19.6 | 26.1 | 20.6 | 20.9 | top |  |
| 12 | Mask of the Dreadmother (278936) | 32.2 |  |  |  | 32.2 | 27.3 | 29.8 | 24.9 | 32.1 | 21.7 | 22.0 | top |  |
| 13 | Greathelm of the Colossus (278258) | 29.0 |  |  |  | 29.0 | 31.8 | 26.1 | 26.6 | 26.8 | 23.7 | 24.3 | top |  |
| 14 | Roostkeeper's Visage (278273) | 31.4 |  |  |  | 31.4 | 26.0 | 28.1 | 25.2 | 31.0 | 22.8 | 23.2 | top |  |
| 15 | Starsong Circlet (278457) | 25.2 |  |  |  | 25.2 | 31.3 | 22.1 | 21.0 | 22.5 | 19.4 | 20.2 | top |  |
| 16 | Justice Crown (280930) | 30.5 |  |  | 0.6 | 31.1 | 30.5 | 29.1 | 28.7 | 29.4 | 26.5 | 27.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Thaloruun, Crown of the Wild King (278488) | 31.1 |  |  |  | 31.1 | 27.4 | 28.2 | 22.1 | 29.7 | 26.2 | 25.8 | top |  |
| 18 | Soulforge Greathelm (226976) | 28.9 |  |  | 2.2 | 31.1 | 30.3 | 29.1 | 28.3 | 28.8 | 26.9 | 27.3 | top |  |
| 19 | Helm of Awareness (18313) | 30.8 |  |  |  | 30.8 | 24.1 | 26.7 | 24.2 | 28.8 | 20.4 | 21.1 | top |  |
| 20 | Enchanted Thorium Helm (12620) | 30.8 |  |  |  | 30.8 | 26.7 | 28.4 | 27.1 | 30.0 | 22.3 | 23.0 | top, guide |  |
| 21 | Helm of the Executioner (22411) | 26.2 |  |  |  | 26.2 | 30.4 | 23.0 | 23.5 | 23.7 | 20.9 | 21.9 | top, guide |  |
| 22 | Crown of Vigilance (278451) | 30.2 |  |  |  | 30.2 | 29.0 | 28.1 | 27.4 | 28.2 | 26.1 | 27.1 | top |  |
| 23 | Howling Peak Helm (279515) | 29.5 |  |  |  | 29.5 | 25.6 | 27.3 | 21.2 | 28.7 | 22.8 | 23.7 | top |  |
| 24 | Outlaw's Collar (279253) | 29.4 |  |  |  | 29.4 | 25.8 | 27.2 | 23.6 | 28.4 | 23.5 | 24.5 | top |  |
| 25 | Helm of the Murkwatch (278417) | 25.5 |  |  |  | 25.5 | 29.4 | 22.9 | 22.4 | 23.6 | 21.0 | 22.1 | top |  |
| 26 | The Black Helm (276071) | 29.3 |  |  |  | 29.3 | 25.6 | 27.0 | 26.0 | 28.6 | 21.4 | 22.1 | top, guide |  |
| 27 | Mask of Festering Madness (278237) | 28.2 |  |  |  | 28.2 | 29.0 | 25.3 | 19.5 | 26.5 | 20.7 | 21.5 | top |  |
| 28 | Helm of Valor (16731) | 27.6 |  |  | 1.3 | 28.9 | 26.3 | 26.6 | 26.0 | 27.8 | 24.0 | 25.0 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Exalted Helmet of the Defender (14979, suffix 990598) | 28.4 |  |  |  | 28.4 | 24.7 | 26.3 | 25.0 | 27.7 | 20.8 | 21.5 | top |  |
| 30 | Hyperion Helm of the Defender (10388, suffix 990598) | 28.3 |  |  |  | 28.3 | 24.5 | 26.1 | 24.9 | 27.5 | 20.7 | 21.3 | guide |  |
| 31 | Justice Headpiece (280936) | 27.7 |  |  | 0.5 | 28.2 | 26.4 | 26.2 | 26.2 | 26.4 | 24.2 | 25.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 32 | Lightforge Helm (16727) | 26.2 |  |  | 2.0 | 28.1 | 25.8 | 25.9 | 24.2 | 26.0 | 23.3 | 24.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 27.7 |  |  |  | 27.7 | 23.5 | 25.3 | 24.1 | 27.1 | 18.9 | 19.7 | guide |  |
| 35 | Mask of the Unforgiven (13404) | 22.2 |  |  |  | 22.2 | 27.6 | 19.3 | 16.9 | 19.7 | 14.7 | 15.0 | top |  |
| 36 | Soulforge Crown (226981) | 25.4 |  |  | 2.2 | 27.6 | 26.3 | 25.8 | 25.3 | 25.7 | 24.3 | 25.4 | top |  |
| 37 | Crown of the Blackmaw (278960) | 27.4 |  |  |  | 27.4 | 26.0 | 25.3 | 26.1 | 25.6 | 23.4 | 24.1 | top |  |
| 43 | Beaststalker's Cap (16677) | 24.7 |  |  | 1.4 | 26.1 | 22.8 | 24.2 | 20.0 | 25.4 | 20.8 | 21.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Grand Crusader's Helm (18718) | 25.0 |  |  |  | 25.0 | 23.7 | 23.2 | 23.6 | 23.3 | 21.4 | 22.0 | guide |  |
| 59 | Blessed Plate Helm (250593) | 20.1 |  |  | 2.7 | 22.8 | 22.4 | 21.6 | 21.6 | 21.9 | 20.0 | 20.0 | set partner |  |
| 60 | Imperial Plate Helm (12427) | 18.4 |  |  | 4.4 | 22.8 | 21.8 | 21.3 | 22.2 | 21.9 | 20.0 | 20.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Shadowcraft Cap (16707) | 20.7 |  |  | 0.9 | 21.6 | 18.6 | 20.0 | 16.2 | 21.2 | 16.8 | 17.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Coif of Elements (16667) | 16.5 |  |  | 1.9 | 18.4 | 18.2 | 17.3 | 16.5 | 17.5 | 16.1 | 16.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Mask (287019) | 14.2 |  |  |  | 14.2 | 11.9 | 12.0 | 12.0 | 13.8 | 13.7 | 14.3 | unvalued: set not in the sim |  |
| 143 | Dreadmist Mask (16698) | 11.4 |  |  | 1.9 | 13.2 | 13.3 | 12.5 | 11.9 | 12.9 | 11.8 | 12.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | The Postmaster's Band (13390) | 10.1 |  |  | 1.8 | 12.0 | 12.3 | 11.4 | 10.4 | 11.6 | 10.7 | 11.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 153 | Wildheart Cowl (16720) | 9.7 |  |  | 2.3 | 12.1 | 12.0 | 11.4 | 10.6 | 11.5 | 10.8 | 11.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Magister's Crown (16686) | 9.6 |  |  | 1.9 | 11.5 | 11.8 | 10.8 | 9.8 | 11.1 | 10.2 | 10.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Devout Crown (16693) | 9.1 |  |  | 1.9 | 11.0 | 11.0 | 10.3 | 9.6 | 10.6 | 9.8 | 10.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Cowl (20408) | 1.5 |  |  |  | 1.5 | 1.4 | 1.4 | 1.4 | 1.4 | 1.3 | 1.3 | unvalued: set not in the sim |  |
| 230 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (37 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 14.3 |  |  |  | 14.3 | 18.8 | 12.1 | 9.1 | 12.8 | 9.7 | 10.2 | top |  |
| 2 | Oath of Elune (278538) | 18.3 |  |  |  | 18.3 | 14.2 | 16.1 | 13.7 | 18.1 | 10.4 | 10.6 | top |  |
| 3 | Talisman of Evasion (13177) | 16.8 |  |  |  | 16.8 | 11.9 | 14.9 | 9.4 | 16.5 | 8.1 | 7.7 | top, guide |  |
| 4 | Locket of Forbidden Love (279498) | 16.7 |  |  |  | 16.7 | 13.7 | 14.7 | 11.1 | 15.8 | 15.1 | 15.0 | top, current |  |
| 5 | Skywarden Pendant (278298) | 13.1 |  |  |  | 13.1 | 15.4 | 11.6 | 8.2 | 11.9 | 9.3 | 9.4 | top |  |
| 6 | Onyxia Tooth Pendant (18404) | 12.3 |  |  |  | 12.3 | 15.2 | 10.8 | 8.7 | 10.8 | 9.2 | 9.4 | top |  |
| 7 | Horn of Ve'han (275736) | 11.8 |  |  |  | 11.8 | 15.1 | 10.0 | 8.4 | 10.8 | 6.7 | 7.0 | top, guide |  |
| 8 | King's Covenant (278495) | 10.0 |  |  |  | 10.0 | 15.1 | 9.0 | 7.7 | 9.0 | 7.8 | 7.5 | top |  |
| 9 | Great Bear's Mark (278323) | 14.9 |  |  |  | 14.9 | 11.7 | 12.8 | 10.8 | 14.9 | 11.8 | 11.8 | top |  |
| 10 | Evil Eye Pendant (18381) | 14.6 |  |  |  | 14.6 | 11.2 | 13.7 | 8.1 | 14.8 | 8.1 | 7.8 | top |  |
| 11 | Amulet of the Darkmoon (19491) | 14.1 |  |  |  | 14.1 | 12.1 | 13.2 | 9.1 | 14.1 | 10.3 | 10.4 | top |  |
| 12 | Verek's Collar (11755) | 12.7 |  |  |  | 12.7 | 9.3 | 10.9 | 8.5 | 12.3 | 6.5 | 6.4 | top, guide |  |
| 13 | Medallion of Grand Marshal Morris (13091) | 12.1 |  |  |  | 12.1 | 9.2 | 11.2 | 8.6 | 12.3 | 5.9 | 5.8 | top, guide |  |
| 14 | Gorget of Remorse (278475) | 11.8 |  |  |  | 11.8 | 11.9 | 9.5 | 8.4 | 11.2 | 11.0 | 10.8 | top |  |
| 15 | Nacreous Shell Necklace (22403) | 7.8 |  |  |  | 7.8 | 11.8 | 6.7 | 6.0 | 6.8 | 5.9 | 6.1 | top, guide |  |
| 16 | Shockseed Amulet (278546) | 11.8 |  |  |  | 11.8 | 11.4 | 11.0 | 10.9 | 11.0 | 9.9 | 10.2 | top |  |
| 17 | Prismatic Pendant of Eluding (12048, suffix 1773) | 11.4 |  |  |  | 11.4 | 8.0 | 9.8 | 5.9 | 10.9 | 6.0 | 5.8 | top |  |
| 17 | Prismatic Pendant of the Defender (12048, suffix 990423) | 9.2 |  |  |  | 9.2 | 7.8 | 8.5 | 7.9 | 9.3 | 6.1 | 6.3 | top |  |
| 18 | Star of Mystaria (12103) | 6.4 |  |  |  | 6.4 | 11.3 | 5.1 | 4.3 | 5.1 | 4.4 | 4.9 | top |  |
| 19 | Scout's Medallion (19534) | 10.9 |  |  |  | 10.9 | 9.0 | 10.1 | 7.2 | 10.9 | 8.0 | 8.3 | top |  |
| 20 | Jungle Necklace of Eluding (12046, suffix 1769) | 10.9 |  |  |  | 10.9 | 7.6 | 9.4 | 5.7 | 10.4 | 5.7 | 5.5 | top |  |
| 21 | Pendant of Celerity (22340) | 8.0 |  |  |  | 8.0 | 10.8 | 6.9 | 4.0 | 7.1 | 5.1 | 5.1 | top |  |
| 22 | Whisperchain Amulet (278453) | 10.5 |  |  |  | 10.5 | 9.9 | 9.8 | 10.0 | 9.5 | 9.1 | 9.4 | top |  |
| 23 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 10.4 |  |  |  | 10.4 | 7.2 | 8.9 | 5.4 | 9.9 | 5.3 | 5.1 | top |  |
| 24 | Swamp Pendant of Eluding (12045, suffix 1766) | 10.4 |  |  |  | 10.4 | 7.2 | 8.9 | 5.4 | 9.9 | 5.3 | 5.1 | top |  |
| 25 | Everstaring Abomination Eye (284097) | 7.0 |  |  |  | 7.0 | 10.3 | 5.7 | 5.8 | 6.0 | 5.1 | 5.8 | top |  |
| 26 | Beads of Ogre Might (22150) | 6.2 |  |  |  | 6.2 | 10.1 | 5.0 | 5.0 | 5.3 | 4.5 | 4.8 | top |  |
| 28 | Artifact Seeker's Pendant (277202) | 9.6 |  |  |  | 9.6 | 8.6 | 8.9 | 7.7 | 9.7 | 7.4 | 7.7 | top |  |
| 37 | Orb of the Darkmoon (19426) | 8.7 |  |  |  | 8.7 | 8.8 | 8.3 | 8.5 | 8.8 | 7.7 | 8.0 | top, guide |  |
| 39 | Riptide Pendant (278933) | 8.4 |  |  |  | 8.4 | 8.7 | 8.0 | 7.9 | 7.9 | 7.2 | 7.1 | top |  |
| 43 | Eskhandar's Collar (18205) | 8.1 |  |  |  | 8.1 | 8.0 | 7.5 | 7.9 | 7.6 | 7.2 | 7.5 | top |  |
| 44 | Umbrinoth's Heart (278913) | 7.6 |  |  |  | 7.6 | 7.6 | 7.1 | 7.0 | 7.5 | 6.6 | 7.2 | top |  |
| 49 | Beads of Ogre Mojo (22149) | 6.2 |  |  |  | 6.2 | 6.5 | 5.8 | 5.5 | 6.1 | 5.4 | 5.5 | guide |  |
| 50 | Archlight Talisman (15856) | 6.1 |  |  |  | 6.1 | 6.3 | 5.8 | 5.6 | 6.1 | 5.3 | 5.5 | guide |  |
| 80 | Lei of Lilies (1315) | 3.1 |  |  |  | 3.1 | 2.7 | 2.8 | 3.1 | 3.1 | 2.8 | 3.6 | unvalued: unmodelled use |  |
| 81 | Drakefire Amulet (16309) | 3.2 |  |  |  | 3.2 | 2.8 | 2.8 | 3.4 | 3.2 | 2.7 | 3.1 | guide |  |
| 89 | Lady Alizabeth's Pendant (13002) | 2.5 |  |  |  | 2.5 | 2.1 | 2.3 | 2.5 | 2.4 | 2.2 | 2.9 | guide |  |

## shoulder (46 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 40.0 |  |  |  | 40.0 | 33.7 | 36.0 | 30.4 | 38.7 | 31.0 | 31.0 | top, current | yes |
| 2 | Justice Pauldrons (280942) | 34.4 |  |  | 1.4 | 35.8 | 31.7 | 33.2 | 32.0 | 34.4 | 28.8 | 29.8 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Pit Lord Pauldrons (278613) | 35.8 |  |  |  | 35.8 | 29.7 | 31.6 | 27.9 | 34.4 | 29.1 | 29.1 | top |  |
| 4 | Soulforge Pauldrons (226987) | 30.4 |  |  | 2.2 | 32.6 | 28.8 | 30.0 | 26.9 | 30.4 | 22.0 | 22.8 | top, guide |  |
| 5 | Defiler's Plate Spaulders (20212) | 30.5 |  |  | 1.5 | 31.9 | 28.8 | 29.6 | 26.7 | 30.8 | 25.9 | 26.5 | top |  |
| 6 | Justice Spaulders (280929) | 27.7 |  |  | 0.6 | 28.4 | 31.8 | 25.8 | 25.0 | 25.8 | 23.2 | 23.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Justice Pauldrons (273918) | 29.8 |  |  | 1.4 | 31.3 | 27.8 | 29.0 | 28.0 | 30.1 | 25.3 | 26.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Stockade Pauldrons (14552) | 30.4 |  |  |  | 30.4 | 26.2 | 28.1 | 26.3 | 29.7 | 21.6 | 22.2 | top, guide |  |
| 9 | Drake Root Pauldrons (278394) | 30.2 |  |  |  | 30.2 | 27.2 | 27.9 | 25.0 | 28.9 | 24.2 | 24.8 | top |  |
| 10 | Defiler's Lamellar Spaulders (20184) | 29.6 |  |  |  | 29.6 | 26.8 | 27.4 | 23.7 | 28.3 | 23.7 | 24.2 | top |  |
| 11 | Pauldrons of Shattered Summits (278915) | 25.3 |  |  |  | 25.3 | 29.1 | 23.1 | 21.7 | 22.2 | 20.9 | 20.6 | top |  |
| 12 | Mantle of the Greatstag (278212) | 28.9 |  |  |  | 28.9 | 24.1 | 26.8 | 22.2 | 29.0 | 18.8 | 19.1 | top |  |
| 13 | Pauldrons of Zin-Azshari (278526) | 28.7 |  |  |  | 28.7 | 26.5 | 25.8 | 24.3 | 27.3 | 25.9 | 26.0 | top |  |
| 14 | Darkspear Epaulets (272106) | 28.5 |  |  |  | 28.5 | 24.5 | 26.5 | 20.6 | 27.3 | 22.1 | 22.6 | top |  |
| 15 | Spaulders of the King's Hunt (278410) | 26.8 |  |  |  | 26.8 | 28.0 | 24.0 | 19.2 | 24.9 | 20.2 | 21.1 | top |  |
| 16 | Spaulders of Valor (16733) | 26.5 |  |  | 1.3 | 27.8 | 24.5 | 25.8 | 23.4 | 27.0 | 21.3 | 21.9 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Justice Spaulders (273910) | 23.7 |  |  | 0.6 | 24.3 | 27.0 | 22.1 | 21.5 | 22.1 | 19.9 | 20.4 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 18 | Justice Epaulets (280935) | 26.5 |  |  | 0.5 | 27.0 | 25.4 | 25.2 | 25.1 | 24.9 | 23.4 | 24.6 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 19 | Darkspear Mantle (272107) | 27.0 |  |  |  | 27.0 | 25.2 | 25.0 | 26.0 | 25.4 | 23.4 | 24.3 | top |  |
| 20 | Lightforge Spaulders (16729) | 22.9 |  |  | 2.0 | 24.9 | 26.7 | 22.5 | 21.2 | 23.0 | 20.3 | 21.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Pauldrons of the Hollow God (278431) | 21.1 |  |  |  | 21.1 | 26.7 | 18.8 | 17.3 | 18.9 | 16.9 | 17.3 | top |  |
| 22 | Doomwarden Spaulders (278987) | 26.6 |  |  |  | 26.6 | 21.5 | 23.4 | 20.3 | 26.3 | 20.2 | 20.3 | top |  |
| 23 | Darkspear Spaulders (272108) | 26.5 |  |  |  | 26.5 | 24.7 | 24.4 | 25.6 | 24.9 | 22.7 | 23.7 | top |  |
| 24 | Defiler's Chain Pauldrons (20158) | 24.7 |  |  | 1.5 | 26.2 | 23.0 | 24.2 | 19.9 | 25.4 | 20.8 | 21.6 | top |  |
| 25 | Patient Terror Pauldrons (278425) | 25.6 |  |  |  | 25.6 | 24.2 | 23.7 | 23.7 | 23.8 | 22.1 | 23.0 | top |  |
| 27 | Soulforge Spaulders (226969) | 23.0 |  |  | 2.2 | 25.2 | 22.7 | 22.5 | 21.2 | 23.9 | 23.2 | 23.5 | top, guide |  |
| 28 | Deepburn Mantle (278946) | 19.3 |  |  |  | 19.3 | 25.2 | 17.3 | 16.4 | 17.2 | 15.5 | 15.6 | top |  |
| 29 | Warder's Pauldrons (250578) | 25.1 |  |  |  | 25.1 | 21.3 | 23.3 | 21.0 | 24.6 | 17.1 | 17.4 | guide |  |
| 30 | Auroral Epaulets (278607) | 16.5 |  |  |  | 16.5 | 25.1 | 14.3 | 12.4 | 14.2 | 12.5 | 12.3 | top |  |
| 33 | Bile-etched Spaulders (18384) | 24.3 |  |  |  | 24.3 | 21.7 | 22.5 | 20.5 | 23.4 | 17.6 | 17.7 | guide |  |
| 36 | Ebonsteel Spaulders (12557) | 23.8 |  |  |  | 23.8 | 21.2 | 21.8 | 20.8 | 22.5 | 19.4 | 20.2 | guide |  |
| 41 | Justice Epaulets (273914) | 22.5 |  |  | 0.5 | 23.0 | 21.5 | 21.4 | 21.3 | 21.1 | 19.9 | 20.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 54 | Soulforge Epaulets (226979) | 18.5 |  |  | 2.2 | 20.7 | 19.4 | 19.3 | 19.2 | 19.4 | 18.1 | 19.2 | set partner |  |
| 55 | Slamshot Shoulders (13166) | 20.3 |  |  |  | 20.3 | 20.6 | 18.2 | 19.4 | 18.9 | 17.0 | 18.1 | guide |  |
| 63 | Beaststalker's Mantle (16679) | 17.9 |  |  | 1.4 | 19.3 | 17.1 | 17.9 | 15.9 | 18.7 | 15.8 | 16.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Stormshroud Shoulders (15058) | 16.9 |  |  | 2.0 | 18.9 | 15.8 | 16.8 | 15.4 | 17.6 | 13.7 | 13.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 71 | Shadowcraft Spaulders (16708) | 17.8 |  |  | 0.9 | 18.7 | 16.5 | 17.3 | 12.6 | 18.2 | 14.0 | 14.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Imperial Plate Shoulders (12428) | 14.0 |  |  | 4.4 | 18.4 | 17.5 | 17.3 | 17.8 | 17.6 | 16.3 | 16.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 76 | Blessed Plate Pauldrons (250586) | 15.3 |  |  | 2.7 | 18.0 | 17.5 | 17.0 | 17.3 | 17.3 | 15.9 | 16.1 | set partner |  |
| 111 | Pauldrons of Elements (16669) | 13.0 |  |  | 1.9 | 14.9 | 14.0 | 13.7 | 13.5 | 14.0 | 12.7 | 13.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Mantle (16701) | 9.7 |  |  | 1.9 | 11.5 | 11.5 | 10.8 | 10.8 | 11.3 | 10.2 | 10.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Wildheart Spaulders (16718) | 8.8 |  |  | 2.3 | 11.1 | 11.0 | 10.5 | 9.9 | 10.7 | 9.9 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Defias Enforcer's Shoulderpads (276741) | 9.8 |  |  |  | 9.8 | 9.4 | 9.0 | 9.7 | 9.3 | 8.6 | 9.1 | unvalued: set not in the sim |  |
| 172 | Magister's Mantle (16689) | 6.9 |  |  | 1.9 | 8.8 | 9.0 | 8.3 | 7.5 | 8.5 | 7.8 | 8.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Devout Mantle (16695) | 5.2 |  |  | 1.9 | 7.0 | 7.3 | 6.7 | 5.8 | 6.7 | 6.4 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Mantle (20406) | 1.4 |  |  |  | 1.4 | 1.3 | 1.3 | 1.3 | 1.3 | 1.2 | 1.2 | unvalued: set not in the sim |  |

## back (31 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 17.4 |  |  |  | 17.4 | 20.0 | 15.3 | 10.9 | 16.1 | 12.1 | 12.5 | top | yes |
| 2 | Shifting Cloak (18511) | 19.3 |  |  |  | 19.3 | 14.6 | 17.0 | 11.7 | 18.7 | 12.0 | 12.1 | top, guide |  |
| 3 | Cloak of the Verdant Conclave (278446) | 18.2 |  |  |  | 18.2 | 13.4 | 15.3 | 11.6 | 18.0 | 14.6 | 14.2 | top |  |
| 4 | Regent's Veil (278550) | 15.5 |  |  |  | 15.5 | 17.7 | 13.6 | 13.0 | 14.7 | 10.6 | 11.1 | top |  |
| 5 | Astral Veil (278539) | 12.8 |  |  |  | 12.8 | 17.2 | 11.4 | 10.6 | 11.7 | 10.1 | 10.3 | top, current |  |
| 6 | Cloak of the Unerring (278412) | 13.4 |  |  |  | 13.4 | 16.6 | 11.8 | 10.1 | 12.4 | 9.9 | 10.0 | top |  |
| 7 | Decayer's Drape (278270) | 11.8 |  |  |  | 11.8 | 15.0 | 10.2 | 9.5 | 10.3 | 8.6 | 9.0 | top |  |
| 8 | Eskhandar's Pelt (18204) | 11.2 |  |  |  | 11.2 | 14.9 | 9.8 | 9.6 | 9.7 | 9.0 | 9.3 | top |  |
| 9 | Phantom Commander Cloak (278259) | 13.6 |  |  |  | 13.6 | 11.1 | 12.7 | 7.4 | 13.4 | 9.6 | 9.6 | top |  |
| 10 | Stalwart Cloak (272415) | 10.2 |  |  |  | 10.2 | 13.2 | 8.6 | 9.1 | 9.0 | 7.8 | 8.4 | top, guide |  |
| 11 | Redoubt Cloak (18495) | 12.7 |  |  |  | 12.7 | 10.2 | 11.7 | 10.5 | 12.9 | 7.8 | 8.1 | top, guide |  |
| 12 | Shroud of Bygone Thrones (278514) | 12.7 |  |  |  | 12.7 | 11.6 | 11.8 | 9.2 | 12.5 | 9.8 | 10.0 | top |  |
| 13 | Arcanoweave Cloak (272411) | 8.4 |  |  |  | 8.4 | 12.7 | 7.4 | 6.2 | 7.3 | 6.4 | 6.3 | top, guide |  |
| 14 | Shadow Prowler's Cloak (22269) | 12.2 |  |  |  | 12.2 | 10.1 | 11.3 | 8.1 | 12.1 | 9.0 | 9.3 | top |  |
| 15 | Cloak of Wild Majesty (280205) | 11.7 |  |  |  | 11.7 | 8.1 | 9.7 | 8.2 | 9.8 | 9.3 | 10.1 | top |  |
| 16 | Howler's Furs (272414) | 7.8 |  |  |  | 7.8 | 11.6 | 6.5 | 6.6 | 6.8 | 5.9 | 6.3 | top |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 11.6 |  |  |  | 11.6 | 10.2 | 10.6 | 9.6 | 11.3 | 9.1 | 9.5 | top |  |
| 18 | Drape of the Black March (278917) | 11.3 |  |  |  | 11.3 | 11.4 | 10.8 | 10.2 | 10.4 | 10.0 | 10.0 | top |  |
| 19 | Sapphiron Drape (17078) | 10.9 |  |  |  | 10.9 | 11.2 | 10.3 | 9.9 | 10.6 | 9.2 | 9.3 | top |  |
| 20 | Predator's Shroud (287044) | 10.6 |  |  |  | 10.6 | 9.2 | 9.7 | 8.5 | 10.6 | 8.3 | 8.9 | top |  |
| 21 | Blisterbane Wrap (12552) | 10.4 |  |  |  | 10.4 | 8.3 | 9.6 | 6.3 | 9.9 | 7.5 | 7.6 | top |  |
| 22 | The Emperor's New Cape (11930) | 10.2 |  |  |  | 10.2 | 8.7 | 9.3 | 8.4 | 10.2 | 8.0 | 8.6 | top |  |
| 23 | Drape of the Black Thorn (278215) | 10.2 |  |  |  | 10.2 | 10.0 | 9.4 | 10.0 | 9.6 | 9.0 | 9.5 | top |  |
| 24 | Master's Cloak of the Defender (10249, suffix 990424) | 9.8 |  |  |  | 9.8 | 8.4 | 9.1 | 8.4 | 9.9 | 6.6 | 6.9 | top |  |
| 25 | Adventurer's Cape of the Defender (10258, suffix 990424) | 9.8 |  |  |  | 9.8 | 8.4 | 9.1 | 8.4 | 9.9 | 6.6 | 6.9 | top |  |
| 26 | Masterwork Cape of the Defender (10267, suffix 990424) | 9.8 |  |  |  | 9.8 | 8.4 | 9.1 | 8.4 | 9.9 | 6.6 | 6.9 | top |  |
| 30 | Bloodmoon Cloak (12967) | 9.5 |  |  |  | 9.5 | 8.1 | 8.6 | 8.8 | 9.7 | 6.5 | 7.1 | top, guide |  |
| 31 | Fel Cape (279269) | 9.5 |  |  |  | 9.5 | 8.9 | 8.8 | 9.4 | 9.0 | 8.3 | 8.8 | top, guide |  |
| 40 | Chromatic Cloak (18509) | 9.0 |  |  |  | 9.0 | 8.1 | 8.3 | 8.5 | 7.7 | 7.8 | 8.1 | top |  |
| 41 | Cloak of the Tidemistress (276737) | 7.8 |  |  |  | 7.8 | 9.0 | 6.7 | 7.3 | 7.1 | 6.2 | 6.7 | guide |  |
| 57 | Regal Direhorn Drape (280045) | 8.3 |  |  |  | 8.3 | 8.3 | 7.7 | 8.3 | 8.2 | 7.2 | 7.5 | guide |  |

## chest (48 of 3261 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 52.6 |  |  | 1.4 | 54.0 | 47.2 | 49.5 | 43.2 | 49.4 | 34.0 | 35.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Warden's Resolve (278979) | 48.1 |  |  |  | 48.1 | 41.4 | 44.2 | 43.0 | 46.7 | 38.2 | 39.1 | top, current | yes |
| 3 | Convergence Plate (278500) | 41.7 |  |  |  | 41.7 | 38.7 | 37.7 | 36.2 | 39.7 | 37.3 | 37.7 | top |  |
| 4 | Soulforge Chestguards (226992) | 39.4 |  |  | 2.2 | 41.5 | 36.2 | 37.3 | 35.1 | 40.0 | 35.3 | 36.4 | top, guide |  |
| 5 | Breastplate of the Chromatic Flight (12895) | 41.5 |  |  |  | 41.5 | 36.4 | 38.3 | 34.5 | 40.2 | 31.3 | 32.1 | top, guide |  |
| 6 | Ironoak Breastplate (278207) | 41.4 |  |  |  | 41.4 | 35.8 | 38.0 | 37.0 | 40.3 | 30.5 | 31.8 | top |  |
| 7 | Deathbone Chestplate (14624) | 37.9 |  |  | 3.3 | 41.2 | 34.8 | 38.3 | 33.8 | 40.2 | 28.2 | 28.7 | top, guide |  |
| 8 | Justice Breastplate (280928) | 39.7 |  |  | 0.6 | 40.4 | 36.1 | 36.0 | 34.0 | 38.0 | 36.6 | 37.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 9 | Dynastic Breastplate (279486) | 35.8 |  |  |  | 35.8 | 39.3 | 32.4 | 32.1 | 32.3 | 29.6 | 30.1 | top |  |
| 10 | Warrior's Embrace (10845) | 39.2 |  |  |  | 39.2 | 30.9 | 35.0 | 29.5 | 37.5 | 25.0 | 25.4 | top |  |
| 11 | Warplate of Burden (278452) | 38.7 |  |  |  | 38.7 | 35.9 | 36.3 | 30.3 | 36.3 | 31.0 | 30.5 | top |  |
| 12 | Cuirass of the Broken Oath (278275) | 37.4 |  |  |  | 37.4 | 33.3 | 34.8 | 28.4 | 35.6 | 29.9 | 30.7 | top |  |
| 13 | Ornate Adamantium Breastplate (15413) | 37.0 |  |  |  | 37.0 | 31.9 | 34.0 | 32.6 | 35.5 | 27.0 | 27.9 | top, guide |  |
| 14 | Enriched Thorium Breastplate (250595) | 35.7 |  |  |  | 35.7 | 31.2 | 33.0 | 31.7 | 34.6 | 26.6 | 27.5 | top, guide |  |
| 15 | Scarletfang Vest (278935) | 34.2 |  |  |  | 34.2 | 35.5 | 29.5 | 18.1 | 31.6 | 25.6 | 25.5 | top |  |
| 16 | Kromcrush's Chestplate (18503) | 35.2 |  |  |  | 35.2 | 30.7 | 32.5 | 30.6 | 33.7 | 25.5 | 25.9 | top |  |
| 17 | Justice Tunic (280934) | 34.6 |  |  | 0.5 | 35.1 | 33.1 | 32.7 | 32.5 | 32.5 | 30.2 | 31.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 18 | Soulforge Breastplate (226973) | 32.4 |  |  | 2.2 | 34.6 | 33.8 | 32.5 | 31.9 | 32.5 | 30.1 | 30.5 | top |  |
| 19 | Enchanted Thorium Breastplate (12618) | 34.3 |  |  |  | 34.3 | 29.8 | 31.5 | 30.4 | 33.2 | 25.2 | 26.1 | top, guide |  |
| 20 | Dreambound Husk (278429) | 34.2 |  |  |  | 34.2 | 29.5 | 31.8 | 25.9 | 34.1 | 22.5 | 22.2 | top |  |
| 21 | Warhide Vest (278973) | 33.8 |  |  |  | 33.8 | 29.4 | 31.2 | 24.7 | 32.7 | 26.3 | 27.4 | top |  |
| 22 | Ritualforged Breastplate (280210) | 29.5 |  |  |  | 29.5 | 33.2 | 26.9 | 26.3 | 27.6 | 24.4 | 24.8 | top |  |
| 23 | Blightbark Hauberk (278251) | 27.0 |  |  |  | 27.0 | 32.5 | 24.3 | 23.1 | 24.5 | 22.0 | 23.0 | top |  |
| 24 | Tunic of the Restless (278449) | 32.4 |  |  |  | 32.4 | 32.4 | 28.9 | 22.2 | 30.1 | 23.6 | 24.5 | top |  |
| 25 | Wildfang Chainmail (278544) | 31.8 |  |  |  | 31.8 | 32.0 | 28.7 | 22.8 | 29.7 | 24.2 | 25.1 | top |  |
| 27 | Exalted Harness of the Defender (14975, suffix 990600) | 31.9 |  |  |  | 31.9 | 27.9 | 29.5 | 28.3 | 30.9 | 23.8 | 24.6 | top |  |
| 29 | Doomseer Breastplate (278956) | 31.6 |  |  |  | 31.6 | 29.6 | 29.6 | 29.4 | 29.2 | 27.5 | 29.0 | top |  |
| 30 | Breastplate of Valor (16730) | 30.2 |  |  | 1.3 | 31.5 | 28.6 | 29.2 | 28.0 | 30.1 | 26.2 | 27.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Aerieguard Breastplate (278296) | 31.0 |  |  |  | 31.0 | 29.5 | 28.7 | 28.0 | 29.0 | 26.7 | 28.0 | top |  |
| 38 | Soulforge Embrace (226984) | 27.6 |  |  | 2.2 | 29.8 | 27.9 | 27.7 | 28.0 | 28.2 | 26.0 | 27.6 | top |  |
| 45 | Lightforge Breastplate (16726) | 26.6 |  |  | 2.0 | 28.6 | 27.1 | 26.5 | 26.6 | 26.8 | 24.8 | 25.9 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Beaststalker's Tunic (16674) | 26.6 |  |  | 1.4 | 28.0 | 24.9 | 26.1 | 21.3 | 27.1 | 22.3 | 23.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Energized Chestplate (18312) | 27.1 |  |  |  | 27.1 | 26.0 | 25.1 | 25.5 | 25.8 | 23.2 | 23.9 | guide |  |
| 62 | Bloodmail Hauberk (14611) | 23.6 |  |  | 2.1 | 25.6 | 22.1 | 22.8 | 20.5 | 23.4 | 18.9 | 19.3 | set partner |  |
| 65 | Imperial Plate Chest (12422) | 21.2 |  |  | 4.4 | 25.6 | 24.2 | 23.8 | 24.7 | 24.4 | 22.4 | 23.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Shadowcraft Tunic (16721) | 24.0 |  |  | 0.9 | 24.9 | 24.3 | 22.6 | 16.7 | 23.7 | 18.5 | 19.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Blessed Plate Chest (250594) | 21.9 |  |  | 2.7 | 24.6 | 23.9 | 23.1 | 23.2 | 23.4 | 21.4 | 21.4 | set partner |  |
| 89 | Vest of Elements (16666) | 20.4 |  |  | 1.9 | 22.3 | 21.7 | 20.9 | 20.3 | 21.2 | 19.3 | 19.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Defias Enforcer's Chest (287020) | 20.2 |  |  |  | 20.2 | 17.6 | 18.8 | 14.1 | 19.9 | 15.2 | 15.4 | unvalued: set not in the sim |  |
| 117 | Stormshroud Armor (15056) | 17.2 |  |  | 2.0 | 19.2 | 16.5 | 17.4 | 14.9 | 17.3 | 14.2 | 13.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 167 | Cadaverous Armor (14637) | 13.4 |  |  | 1.3 | 14.7 | 13.4 | 13.2 | 13.2 | 14.1 | 11.6 | 12.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 176 | The Postmaster's Tunic (13388) | 11.9 |  |  | 1.8 | 13.7 | 13.9 | 13.0 | 12.4 | 13.4 | 12.2 | 12.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 183 | Dragonscale Breastplate (8367) | 13.1 |  |  |  | 13.1 | 11.3 | 11.8 | 12.7 | 11.5 | 10.1 | 10.9 | unvalued: unmodelled use |  |
| 185 | Wildheart Vest (16706) | 10.6 |  |  | 2.3 | 12.9 | 12.5 | 12.1 | 11.6 | 12.3 | 11.6 | 12.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 190 | Dreadmist Robe (16700) | 10.7 |  |  | 1.9 | 12.6 | 11.7 | 11.5 | 11.3 | 11.9 | 10.7 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 195 | Magister's Robes (16688) | 9.8 |  |  | 1.9 | 11.6 | 12.0 | 11.1 | 9.9 | 11.2 | 10.4 | 10.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Robe (16690) | 9.5 |  |  | 1.9 | 11.4 | 11.3 | 10.7 | 10.0 | 11.0 | 10.2 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 299 | Twilight Cultist Robe (20407) | 1.8 |  |  |  | 1.8 | 1.7 | 1.7 | 1.7 | 1.7 | 1.6 | 1.6 | unvalued: set not in the sim |  |

## wrist (43 of 1972 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 26.6 |  |  |  | 26.6 | 27.7 | 24.1 | 23.0 | 25.1 | 19.8 | 20.3 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 24.4 |  |  |  | 24.4 | 20.6 | 22.4 | 20.1 | 24.1 | 17.0 | 17.7 | top |  |
| 3 | Kindred Bands (278499) | 22.3 |  |  |  | 22.3 | 23.4 | 19.9 | 15.2 | 20.8 | 16.4 | 17.0 | top |  |
| 4 | Nightwarden Bindings (278977) | 19.6 |  |  |  | 19.6 | 22.7 | 17.1 | 12.5 | 17.9 | 13.7 | 14.1 | top |  |
| 5 | Bracers of Borrowed Power (280211) | 22.6 |  |  |  | 22.6 | 21.4 | 21.1 | 18.9 | 21.8 | 18.5 | 18.6 | top |  |
| 6 | Destructive Bindings (278948) | 19.8 |  |  |  | 19.8 | 18.8 | 16.4 | 12.2 | 16.7 | 14.0 | 14.6 | top |  |
| 7 | Soulforge Wristguards (226985) | 17.1 |  |  | 2.2 | 19.3 | 17.5 | 17.9 | 17.6 | 18.7 | 15.5 | 16.1 | top, guide |  |
| 8 | Armplates of Dominion (278685) | 18.6 |  |  |  | 18.6 | 16.3 | 16.2 | 15.1 | 17.6 | 17.3 | 17.2 | top |  |
| 9 | Warder's Wristguards (250583) | 18.6 |  |  |  | 18.6 | 15.7 | 17.2 | 15.4 | 18.3 | 12.4 | 12.6 | top, guide |  |
| 10 | Deepwell Armguards (278657) | 18.2 |  |  |  | 18.2 | 13.9 | 15.6 | 14.5 | 15.8 | 14.8 | 15.8 | top |  |
| 11 | Stillwind's Bindings (278502) | 16.4 |  |  |  | 16.4 | 18.1 | 14.5 | 11.1 | 15.3 | 11.8 | 12.3 | top |  |
| 12 | Astral Bindings (278300) | 18.0 |  |  |  | 18.0 | 14.4 | 15.7 | 13.7 | 17.9 | 13.9 | 14.0 | top |  |
| 13 | Bearclaw Bracers (278322) | 17.7 |  |  |  | 17.7 | 17.0 | 16.5 | 16.8 | 16.5 | 15.2 | 15.6 | top |  |
| 14 | Sentinel's Wristguards (250582) | 17.6 |  |  |  | 17.6 | 14.8 | 16.3 | 14.5 | 17.3 | 11.5 | 11.6 | top |  |
| 15 | Berserker Bracers (19578) | 17.6 |  |  |  | 17.6 | 16.3 | 16.3 | 14.9 | 16.9 | 14.2 | 14.4 | top |  |
| 16 | Bracers of Royal Authority (278549) | 15.4 |  |  |  | 15.4 | 17.0 | 13.9 | 14.0 | 14.2 | 12.5 | 12.6 | top |  |
| 17 | Vambraces of Echoing Stone (279494) | 16.8 |  |  |  | 16.8 | 16.8 | 15.9 | 15.4 | 15.8 | 14.7 | 14.7 | top |  |
| 18 | Vigorsteel Vambraces (13951) | 16.7 |  |  |  | 16.7 | 15.8 | 15.0 | 14.3 | 15.8 | 13.3 | 14.2 | top, guide |  |
| 19 | Bracers of Valor (16735) | 15.0 |  |  | 1.3 | 16.3 | 14.6 | 15.1 | 14.6 | 15.9 | 13.0 | 13.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Soulforge Bracers (226970) | 14.1 |  |  | 2.2 | 16.3 | 15.9 | 15.3 | 15.2 | 15.6 | 14.2 | 14.5 | top, guide |  |
| 21 | Bracers of Unending Watch (278978) | 16.2 |  |  |  | 16.2 | 11.2 | 13.5 | 11.9 | 13.6 | 12.9 | 13.8 | top |  |
| 22 | Iron-Wrought Cuffs (287023) | 16.2 |  |  |  | 16.2 | 13.2 | 15.0 | 13.0 | 15.9 | 10.4 | 10.8 | top, guide |  |
| 23 | Battleborn Armbraces (12936) | 13.0 |  |  |  | 13.0 | 16.2 | 11.5 | 10.6 | 10.9 | 10.5 | 10.8 | top |  |
| 24 | Scarlet Forgemaster's Bindings (284091) | 16.2 |  |  |  | 16.2 | 13.9 | 14.9 | 13.0 | 15.6 | 12.8 | 13.4 | top |  |
| 25 | Spike Crested Bracers (280061) | 13.3 |  |  |  | 13.3 | 15.9 | 11.6 | 11.8 | 11.8 | 10.6 | 11.2 | top, guide |  |
| 26 | Gargantuan Wristguards (280010) | 13.6 |  |  |  | 13.6 | 15.8 | 11.9 | 12.2 | 12.2 | 11.0 | 11.8 | top, guide |  |
| 28 | Lightforge Bracers (16722) | 13.4 |  |  | 2.0 | 15.4 | 14.3 | 14.3 | 13.4 | 14.8 | 12.9 | 13.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Beaststalker's Bindings (16681) | 13.8 |  |  | 1.4 | 15.3 | 13.0 | 14.2 | 11.2 | 14.9 | 11.9 | 12.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Fel Hardened Bracers (18754) | 14.9 |  |  |  | 14.9 | 13.5 | 13.8 | 13.5 | 14.5 | 11.4 | 11.6 | top |  |
| 33 | Slashclaw Bracers (13211) | 12.4 |  |  |  | 12.4 | 14.8 | 10.8 | 8.9 | 11.1 | 9.1 | 9.8 | top |  |
| 37 | Dawnbloom Bracers (278545) | 14.5 |  |  |  | 14.5 | 13.8 | 13.4 | 13.3 | 13.7 | 12.4 | 13.1 | top |  |
| 39 | Black Steel Bindings (22205) | 14.2 |  |  |  | 14.2 | 12.9 | 13.1 | 12.0 | 13.7 | 11.4 | 11.8 | guide |  |
| 46 | Soulforge Bindings (226977) | 11.7 |  |  | 2.2 | 13.8 | 13.1 | 13.0 | 12.8 | 13.1 | 12.2 | 13.0 | set partner |  |
| 55 | Imperial Plate Bracers (12425) | 9.0 |  |  | 4.4 | 13.4 | 12.9 | 12.7 | 13.0 | 12.9 | 12.0 | 12.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 56 | Blackmist Armguards (12966) | 10.3 |  |  |  | 10.3 | 13.4 | 8.7 | 8.9 | 8.8 | 7.8 | 8.3 | guide |  |
| 61 | Shadowcraft Bracers (16710) | 11.7 |  |  | 0.9 | 12.6 | 10.6 | 11.7 | 8.6 | 12.4 | 9.5 | 9.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Blessed Plate Bracers (250590) | 9.8 |  |  | 2.7 | 12.5 | 12.2 | 11.8 | 12.0 | 12.0 | 11.1 | 11.1 | guide |  |
| 82 | Gordok Bracers of Power (18533) | 11.1 |  |  |  | 11.1 | 10.8 | 10.3 | 10.5 | 10.5 | 9.4 | 9.4 | guide |  |
| 84 | Bindings of Elements (16671) | 8.3 |  |  | 1.9 | 10.2 | 11.0 | 9.5 | 9.1 | 9.5 | 8.9 | 9.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Dreadmist Bracers (16703) | 5.9 |  |  | 1.9 | 7.8 | 7.7 | 7.4 | 7.3 | 7.7 | 7.0 | 7.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Wildheart Bracers (16714) | 4.0 |  |  | 2.3 | 6.4 | 6.7 | 6.2 | 5.3 | 6.1 | 5.8 | 5.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Devout Bracers (16697) | 4.5 |  |  | 1.9 | 6.4 | 6.3 | 6.1 | 5.9 | 6.2 | 5.8 | 6.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Magister's Bindings (16683) | 4.2 |  |  | 1.9 | 6.0 | 5.7 | 5.6 | 5.1 | 5.6 | 5.2 | 5.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (47 of 2334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Suffocating Gauntlets (278418) | 36.7 |  |  |  | 36.7 | 31.4 | 33.3 | 28.3 | 33.5 | 20.2 | 20.9 | top |  |
| 2 | Justice Handguards (280938) | 30.6 |  |  | 1.4 | 32.1 | 29.3 | 29.9 | 28.4 | 30.9 | 25.0 | 25.7 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Justice Gauntlets (280925) | 26.7 |  |  | 0.6 | 27.3 | 30.8 | 24.8 | 24.2 | 25.0 | 22.3 | 22.9 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Soulforge Handguards (226990) | 27.9 |  |  | 2.2 | 30.0 | 26.1 | 27.9 | 24.5 | 29.5 | 21.8 | 22.4 | top, guide |  |
| 5 | Heavy Thorium Gauntlets (279264) | 29.7 |  |  |  | 29.7 | 25.7 | 27.6 | 24.6 | 29.1 | 20.0 | 19.9 | top, guide |  |
| 6 | Great-Horn Gauntlets (278537) | 25.6 |  |  |  | 25.6 | 29.0 | 23.1 | 22.8 | 23.0 | 21.0 | 21.3 | top |  |
| 7 | Talons of the Iron Raven (279503) | 28.6 |  |  |  | 28.6 | 22.2 | 24.7 | 18.0 | 28.1 | 23.0 | 22.5 | top |  |
| 8 | Deathbone Gauntlets (14622) | 24.6 |  |  | 3.3 | 27.9 | 24.1 | 26.0 | 23.4 | 27.3 | 19.9 | 20.4 | top, guide |  |
| 9 | Justice Handguards (273917) | 26.5 |  |  | 1.4 | 27.9 | 25.5 | 26.1 | 24.8 | 26.9 | 21.8 | 22.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 10 | Legionmaster's Handgrips (278988) | 24.0 |  |  |  | 24.0 | 27.7 | 21.6 | 20.7 | 21.3 | 19.2 | 19.6 | top |  |
| 11 | Huntmaster's Gauntlets (278277) | 27.5 |  |  |  | 27.5 | 25.2 | 24.5 | 23.0 | 26.2 | 24.9 | 25.0 | top |  |
| 12 | Warder's Gloves (250553) | 27.2 |  |  |  | 27.2 | 23.1 | 25.2 | 22.8 | 26.8 | 18.5 | 18.8 | top, guide |  |
| 13 | Justice Gauntlets (273909) | 22.9 |  |  | 0.6 | 23.6 | 26.4 | 21.4 | 21.0 | 21.6 | 19.3 | 19.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 14 | Thunderwake Handguards (278510) | 21.5 |  |  |  | 21.5 | 26.3 | 19.0 | 18.6 | 19.6 | 17.2 | 17.9 | top |  |
| 15 | Gloves of Bitter Service (278464) | 26.0 |  |  |  | 26.0 | 26.0 | 22.7 | 18.6 | 24.8 | 17.8 | 17.6 | top |  |
| 16 | Stronghold Gauntlets (12639) | 25.9 |  |  |  | 25.9 | 22.3 | 23.8 | 21.9 | 24.8 | 19.8 | 20.8 | top, guide |  |
| 17 | Sentinel's Gloves (250552) | 25.6 |  |  |  | 25.6 | 21.6 | 23.7 | 21.3 | 25.2 | 17.0 | 17.2 | top, guide |  |
| 18 | Mooncrusher Handguards (278924) | 25.3 |  |  |  | 25.3 | 20.6 | 22.3 | 19.6 | 24.9 | 19.4 | 19.5 | top |  |
| 19 | Chillhowl's Dominion (279493) | 25.2 |  |  |  | 25.2 | 22.8 | 23.4 | 22.0 | 24.2 | 18.7 | 18.8 | top |  |
| 20 | Songwood Grasps (278941) | 21.3 |  |  |  | 21.3 | 25.0 | 17.5 | 14.9 | 17.5 | 15.8 | 16.5 | top |  |
| 21 | Stonegrip Gauntlets (13072) | 24.7 |  |  |  | 24.7 | 21.0 | 22.9 | 20.7 | 24.2 | 16.7 | 16.9 | top, guide |  |
| 22 | Raider Gauntlets (272095) | 24.6 |  |  |  | 24.6 | 22.8 | 22.9 | 20.8 | 23.7 | 19.9 | 20.1 | top |  |
| 23 | Longwatch Handguards (278205) | 24.3 |  |  |  | 24.3 | 21.2 | 22.8 | 15.6 | 23.1 | 18.6 | 18.6 | top |  |
| 24 | Felclaw Gauntlets (278655) | 24.0 |  |  |  | 24.0 | 20.7 | 22.1 | 17.3 | 23.2 | 18.5 | 19.2 | top |  |
| 25 | Force Imbued Gauntlets (18383) | 22.7 | 1.3 |  |  | 23.9 | 20.4 | 22.1 | 21.1 | 23.1 | 17.5 | 18.1 | top, guide |  |
| 26 | Mourning Handguards (279257) | 23.8 |  |  |  | 23.8 | 20.6 | 21.9 | 17.4 | 23.1 | 18.4 | 19.3 | top |  |
| 27 | Venomclasp Gauntlets (278938) | 23.5 |  |  |  | 23.5 | 22.0 | 21.8 | 22.5 | 22.0 | 20.3 | 21.1 | top |  |
| 30 | Octofinger Gauntlets (280086) | 23.1 |  |  |  | 23.1 | 22.3 | 19.9 | 18.7 | 21.1 | 16.1 | 16.8 | top |  |
| 32 | Voone's Vice Grips (13963) | 19.0 |  |  |  | 19.0 | 22.8 | 16.5 | 14.5 | 17.2 | 14.1 | 14.9 | top |  |
| 34 | Justice Gloves (280931) | 21.5 |  |  | 0.5 | 22.0 | 20.8 | 20.3 | 20.1 | 20.6 | 18.8 | 19.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 35 | Soulforge Gauntlets (226975) | 19.7 |  |  | 2.2 | 21.9 | 21.5 | 20.7 | 20.2 | 20.5 | 19.2 | 19.4 | top, guide |  |
| 38 | Gauntlets of Valor (16737) | 19.9 |  |  | 1.3 | 21.2 | 19.1 | 19.8 | 18.1 | 20.4 | 16.2 | 16.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Justice Gloves (273913) | 18.5 |  |  | 0.5 | 19.0 | 17.9 | 17.6 | 17.4 | 17.7 | 16.2 | 17.0 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 64 | Imperial Plate Gauntlets (250589) | 13.3 |  |  | 4.4 | 17.7 | 16.9 | 16.6 | 17.3 | 17.0 | 15.7 | 16.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 65 | Beaststalker's Gloves (16676) | 16.3 |  |  | 1.4 | 17.7 | 15.5 | 16.5 | 13.2 | 17.1 | 14.2 | 15.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Soulforge Fists (226982) | 15.2 |  |  | 2.2 | 17.4 | 16.4 | 16.3 | 16.0 | 16.4 | 15.3 | 16.4 | set partner |  |
| 73 | Blessed Plate Gauntlet (250588) | 14.4 |  |  | 2.7 | 17.0 | 16.2 | 16.0 | 16.6 | 16.4 | 15.0 | 15.5 | set partner |  |
| 86 | Gauntlets of Elements (16672) | 11.1 |  |  | 1.9 | 13.0 | 16.1 | 11.7 | 10.7 | 11.6 | 10.8 | 11.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Lightforge Gauntlets (16724) | 14.0 |  |  | 2.0 | 16.0 | 15.3 | 15.0 | 14.9 | 15.1 | 14.0 | 14.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Bloodmail Gauntlets (14615) | 13.8 |  |  | 2.1 | 15.8 | 15.7 | 15.0 | 14.6 | 14.8 | 14.0 | 14.1 | set partner |  |
| 105 | Shadowcraft Gloves (16712) | 13.9 |  |  | 0.9 | 14.8 | 13.0 | 13.8 | 10.8 | 14.5 | 11.5 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Stormshroud Gloves (21278) | 8.7 |  |  | 2.0 | 10.7 | 14.4 | 9.6 | 8.7 | 9.1 | 8.8 | 8.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 118 | Dreadmist Wraps (16705) | 8.8 |  |  | 1.9 | 10.7 | 14.1 | 9.3 | 8.9 | 9.5 | 8.6 | 9.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Cadaverous Gloves (14640) | 8.1 |  |  | 1.3 | 9.4 | 9.2 | 8.7 | 9.5 | 9.1 | 8.4 | 8.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 205 | Magister's Gloves (16684) | 6.4 |  |  | 1.9 | 8.2 | 8.2 | 7.9 | 7.3 | 8.0 | 7.5 | 8.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 211 | Devout Gloves (16692) | 5.6 |  |  | 1.9 | 7.5 | 7.3 | 7.1 | 6.7 | 7.2 | 6.8 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 222 | Wildheart Gloves (16717) | 4.0 |  |  | 2.3 | 6.3 | 6.3 | 6.2 | 5.3 | 5.9 | 5.9 | 6.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (48 of 2168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fallen World Girdle (278926) | 34.5 |  |  |  | 34.5 | 29.1 | 31.7 | 30.5 | 33.8 | 26.8 | 27.6 | top |  |
| 2 | Cord of Ancient Burden (278497) | 33.8 |  |  |  | 33.8 | 27.3 | 31.4 | 22.6 | 33.8 | 21.2 | 21.2 | top |  |
| 3 | Primeval Beast Girdle (278393) | 33.6 |  |  |  | 33.6 | 30.9 | 31.5 | 29.2 | 32.9 | 25.5 | 25.7 | top | yes |
| 4 | Belt of Fallen Kingdoms (278513) | 31.5 |  |  |  | 31.5 | 26.4 | 29.0 | 25.3 | 31.2 | 21.2 | 21.8 | top |  |
| 5 | Rootbound Girdle (278240) | 30.4 |  |  |  | 30.4 | 31.5 | 27.6 | 26.3 | 28.9 | 22.6 | 23.2 | top, current |  |
| 6 | Girdle of the Drowned (278424) | 23.4 |  |  |  | 23.4 | 26.9 | 21.2 | 20.5 | 21.5 | 19.1 | 19.4 | top |  |
| 7 | Darklash Girdle (278951) | 26.6 |  |  |  | 26.6 | 23.5 | 24.7 | 19.4 | 25.4 | 20.9 | 21.5 | top |  |
| 8 | Deathbone Girdle (14620) | 23.0 |  |  | 3.3 | 26.3 | 22.8 | 24.5 | 22.3 | 25.7 | 19.0 | 19.5 | top, guide |  |
| 9 | Warder's Waistguard (250573) | 25.7 |  |  |  | 25.7 | 22.1 | 23.9 | 21.6 | 25.3 | 17.6 | 17.8 | top, guide |  |
| 10 | Lover's Guile (278965) | 23.6 |  |  |  | 23.6 | 25.6 | 21.1 | 16.3 | 22.2 | 17.1 | 17.5 | top |  |
| 11 | Shattering Star Girdle (278303) | 24.1 |  |  |  | 24.1 | 24.9 | 22.0 | 22.6 | 22.3 | 20.2 | 21.0 | top |  |
| 12 | Soulforge Belt (226971) | 19.3 |  |  | 2.2 | 21.5 | 24.8 | 19.4 | 18.8 | 19.7 | 17.8 | 18.2 | top, guide |  |
| 13 | Belt of Valor (16736) | 23.1 |  |  | 1.3 | 24.4 | 21.3 | 22.8 | 19.8 | 23.8 | 17.7 | 18.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Blackmaw Chain Belt (280067) | 24.2 |  |  |  | 24.2 | 19.0 | 21.6 | 16.5 | 23.3 | 16.2 | 16.6 | top |  |
| 15 | Waistband of Ala'ro (278320) | 20.5 |  |  |  | 20.5 | 23.9 | 18.4 | 18.1 | 19.0 | 16.8 | 17.5 | top |  |
| 16 | Soulforge Waistguard (226986) | 21.6 |  |  | 2.2 | 23.7 | 21.9 | 22.1 | 21.6 | 23.0 | 19.3 | 20.0 | top, guide |  |
| 17 | Warbelt of the Wildlord (279497) | 20.4 |  |  |  | 20.4 | 23.6 | 18.5 | 18.1 | 19.1 | 16.7 | 16.9 | top |  |
| 18 | Sentinel's Waistguard (250572) | 23.6 |  |  |  | 23.6 | 20.1 | 21.8 | 19.5 | 23.2 | 15.6 | 15.7 | top, guide |  |
| 19 | Moonsplitter Cord (278308) | 22.1 |  |  |  | 22.1 | 23.5 | 20.1 | 13.0 | 20.2 | 16.0 | 16.0 | top |  |
| 20 | Belt of Endless Marches (278256) | 23.3 |  |  |  | 23.3 | 19.9 | 21.7 | 15.0 | 22.6 | 17.6 | 18.2 | top |  |
| 21 | Waistguard of Hidden Splendor (278916) | 22.4 |  |  |  | 22.4 | 21.7 | 21.1 | 20.3 | 20.4 | 19.6 | 19.8 | top |  |
| 22 | Wildkeeper's Cord (278204) | 17.0 |  |  |  | 17.0 | 22.2 | 14.6 | 13.2 | 14.2 | 13.0 | 13.4 | top |  |
| 23 | Worldbreaker Belt (278989) | 22.0 |  |  |  | 22.0 | 22.1 | 20.7 | 20.1 | 20.7 | 18.8 | 18.6 | top |  |
| 24 | Redeemer's Waistcord (272405) | 22.0 |  |  |  | 22.0 | 20.5 | 20.3 | 21.4 | 20.8 | 19.1 | 20.0 | top |  |
| 25 | Brigam Girdle (13142) | 19.1 |  |  |  | 19.1 | 21.9 | 16.9 | 17.3 | 17.4 | 15.3 | 16.0 | top, guide |  |
| 26 | Handcrafted Mastersmith Girdle (13502) | 21.8 |  |  |  | 21.8 | 19.5 | 20.1 | 18.6 | 20.6 | 17.6 | 18.0 | top |  |
| 27 | Girdle of Living Granite (278268) | 21.5 |  |  |  | 21.5 | 14.1 | 17.7 | 14.2 | 17.1 | 16.8 | 17.7 | top |  |
| 30 | Lightforge Belt (16723) | 16.4 |  |  | 2.0 | 18.3 | 19.9 | 16.8 | 16.2 | 17.0 | 15.5 | 15.8 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Frost Giant Belt (279517) | 19.5 |  |  |  | 19.5 | 19.1 | 18.2 | 18.2 | 18.1 | 16.7 | 16.7 | top |  |
| 35 | Vindicator's Belt (272404) | 19.3 |  |  |  | 19.3 | 19.3 | 18.2 | 18.3 | 18.6 | 16.5 | 16.4 | top, guide |  |
| 39 | Soulforge Cord (226978) | 16.8 |  |  | 2.2 | 19.0 | 18.1 | 17.8 | 17.5 | 17.8 | 16.8 | 17.7 | top |  |
| 40 | Officer's Waistguard (250571) | 18.7 |  |  |  | 18.7 | 16.9 | 17.3 | 15.6 | 18.0 | 15.0 | 15.3 | guide |  |
| 41 | Defiler's Plate Girdle (20204) | 17.2 |  |  | 1.5 | 18.7 | 18.2 | 17.6 | 17.6 | 17.4 | 16.3 | 16.4 | set partner |  |
| 43 | Bloodmail Belt (14614) | 16.6 |  |  | 2.1 | 18.6 | 17.1 | 17.4 | 14.7 | 18.1 | 15.1 | 15.3 | set partner |  |
| 56 | Justicar's Waistguard (250575) | 16.9 |  |  |  | 16.9 | 16.4 | 15.8 | 16.2 | 16.3 | 14.5 | 14.7 | guide |  |
| 68 | Imperial Plate Belt (12424) | 11.7 |  |  | 4.4 | 16.1 | 15.5 | 15.2 | 15.7 | 15.5 | 14.3 | 14.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 71 | Clutchlord's Support (275626) | 15.9 |  |  |  | 15.9 | 14.5 | 14.5 | 15.7 | 15.1 | 13.4 | 14.4 | guide |  |
| 76 | Blessed Plate Belt (250592) | 13.0 |  |  | 2.7 | 15.7 | 15.6 | 14.9 | 14.9 | 15.1 | 13.8 | 13.8 | set partner |  |
| 80 | Goregasher Support (275623) | 15.5 |  |  |  | 15.5 | 14.5 | 14.3 | 15.2 | 14.7 | 13.1 | 13.7 | guide |  |
| 88 | Beaststalker's Belt (16680) | 13.2 |  |  | 1.4 | 14.6 | 13.3 | 13.7 | 11.0 | 14.1 | 11.8 | 12.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Shadowcraft Belt (16713) | 13.6 |  |  | 0.9 | 14.5 | 12.7 | 13.6 | 10.6 | 14.3 | 11.3 | 11.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Defiler's Chain Girdle (20150) | 13.0 |  |  | 1.5 | 14.4 | 14.0 | 13.5 | 13.9 | 13.5 | 12.9 | 13.3 | set partner |  |
| 121 | Cadaverous Belt (14636) | 11.4 |  |  | 1.3 | 12.6 | 11.2 | 11.3 | 11.3 | 12.2 | 9.7 | 10.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 148 | Cord of Elements (16673) | 9.3 |  |  | 1.9 | 11.2 | 10.9 | 10.4 | 9.6 | 10.4 | 9.5 | 10.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Dreadmist Belt (16702) | 7.6 |  |  | 1.9 | 9.5 | 9.4 | 9.0 | 8.5 | 9.2 | 8.4 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Wildheart Belt (16716) | 7.2 |  |  | 2.3 | 9.5 | 9.4 | 9.0 | 8.5 | 9.1 | 8.6 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Magister's Belt (16685) | 6.4 |  |  | 1.9 | 8.3 | 8.5 | 7.8 | 7.0 | 7.9 | 7.3 | 7.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 204 | Devout Belt (16696) | 4.7 |  |  | 1.9 | 6.5 | 6.8 | 6.3 | 5.3 | 6.3 | 6.0 | 6.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (48 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legguards of the Last Stand (278267) | 47.6 |  |  |  | 47.6 | 42.1 | 43.9 | 39.9 | 45.2 | 32.5 | 33.5 | top |  |
| 2 | Justice Legguards (280940) | 42.8 |  |  | 1.4 | 44.2 | 45.5 | 40.1 | 37.5 | 41.2 | 33.2 | 34.4 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Talusguard Legplates (278920) | 45.5 |  |  |  | 45.5 | 38.8 | 41.6 | 37.9 | 43.1 | 32.4 | 32.8 | top |  |
| 4 | Mortal King Legguards (278486) | 42.2 |  |  |  | 42.2 | 37.0 | 38.0 | 33.1 | 40.0 | 36.5 | 36.7 | top |  |
| 5 | Soulforge Legguards (226988) | 39.2 |  |  | 2.2 | 41.4 | 36.6 | 38.4 | 36.3 | 40.3 | 32.6 | 33.4 | top, guide |  |
| 6 | Legplates of the Eternal Guardian (11927) | 40.1 |  |  |  | 40.1 | 32.4 | 36.7 | 28.4 | 36.4 | 19.6 | 19.7 | top, guide |  |
| 7 | Legplates of Predatory Instinct (278411) | 34.9 |  |  |  | 34.9 | 39.8 | 31.4 | 30.8 | 32.0 | 28.5 | 29.1 | top |  |
| 8 | Justice Legguards (273916) | 36.6 |  |  | 1.4 | 38.0 | 39.1 | 34.5 | 32.1 | 35.4 | 28.4 | 29.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 9 | Legplates of Vigilance (22328) | 38.4 |  |  |  | 38.4 | 36.1 | 34.7 | 31.2 | 36.7 | 25.3 | 26.0 | top, guide |  |
| 10 | Outrider's Chain Leggings (22673) | 37.7 |  |  |  | 37.7 | 36.5 | 34.4 | 26.3 | 35.4 | 28.4 | 29.0 | top |  |
| 11 | Deathbone Legguards (14623) | 33.5 |  |  | 3.3 | 36.8 | 31.6 | 34.2 | 31.0 | 35.9 | 26.2 | 26.9 | top, guide |  |
| 12 | Warmaster Legguards (12935) | 36.5 |  |  |  | 36.5 | 29.3 | 32.0 | 28.2 | 34.5 | 24.2 | 24.6 | top, guide |  |
| 13 | Azerothium Legplates (279265) | 36.2 |  |  |  | 36.2 | 32.6 | 33.4 | 30.5 | 34.8 | 29.1 | 30.0 | top, guide |  |
| 14 | Outrider's Plate Legguards (22651) | 33.4 |  |  |  | 33.4 | 35.9 | 30.3 | 30.7 | 30.7 | 27.7 | 28.4 | top |  |
| 15 | Cloudkeeper Legplates (14554) | 33.8 | 2.0 |  |  | 35.8 | 32.3 | 33.3 | 29.6 | 34.5 | 29.0 | 29.7 | top |  |
| 16 | Greatbear Legguards (278958) | 35.5 |  |  |  | 35.5 | 29.0 | 31.9 | 25.7 | 35.3 | 25.9 | 26.1 | top |  |
| 17 | Justice Leggings (280927) | 34.4 |  |  | 0.6 | 35.0 | 33.9 | 32.7 | 32.3 | 32.6 | 30.0 | 30.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 18 | Enriched Thorium Leggings (250596) | 34.3 |  |  |  | 34.3 | 29.9 | 31.7 | 30.4 | 33.4 | 25.4 | 26.3 | top, guide |  |
| 19 | Titanic Leggings (22385) | 26.8 |  |  |  | 26.8 | 34.3 | 23.9 | 22.1 | 23.1 | 21.2 | 20.8 | top |  |
| 20 | Dusksong Dungarees (278294) | 34.0 |  |  |  | 34.0 | 27.5 | 30.3 | 23.5 | 32.0 | 28.2 | 28.7 | top |  |
| 21 | Prestor's Stride (278553) | 32.8 |  |  |  | 32.8 | 32.6 | 29.6 | 23.6 | 30.9 | 24.8 | 25.8 | top |  |
| 22 | Justice Legplates (280933) | 32.0 |  |  | 0.5 | 32.5 | 30.5 | 30.3 | 30.0 | 30.0 | 28.1 | 29.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Legplates of Valor (16732) | 30.5 |  |  | 1.3 | 31.9 | 28.6 | 29.5 | 27.6 | 30.7 | 27.3 | 27.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Undertow Legplates (278932) | 31.3 |  |  |  | 31.3 | 31.8 | 29.8 | 28.0 | 29.1 | 27.1 | 26.4 | top |  |
| 27 | Magically Fortified Legguards (284261) | 31.7 |  |  |  | 31.7 | 28.2 | 29.2 | 29.0 | 30.8 | 24.5 | 25.5 | top, guide |  |
| 28 | Wraithplate Leggings (18690) | 31.6 |  |  |  | 31.6 | 26.7 | 28.8 | 27.2 | 30.3 | 23.8 | 25.2 | guide |  |
| 30 | Enchanted Thorium Leggings (12619) | 30.7 |  |  |  | 30.7 | 27.1 | 28.3 | 27.0 | 29.7 | 22.5 | 23.0 | guide |  |
| 32 | Overgrowth Leggings (279516) | 27.1 |  |  |  | 27.1 | 30.4 | 24.6 | 24.2 | 25.4 | 22.5 | 23.4 | top |  |
| 35 | Justice Leggings (273908) | 29.3 |  |  | 0.6 | 29.9 | 29.0 | 28.0 | 27.6 | 27.8 | 25.7 | 26.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 42 | Lightforge Legplates (16728) | 26.4 |  |  | 2.0 | 28.4 | 26.3 | 26.2 | 23.8 | 26.4 | 23.4 | 23.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Justice Legplates (273912) | 27.6 |  |  | 0.5 | 28.1 | 26.4 | 26.2 | 25.9 | 25.9 | 24.3 | 25.6 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 46 | Soulforge Legplates (226972) | 25.7 |  |  | 2.2 | 27.9 | 27.1 | 26.0 | 25.9 | 26.5 | 24.1 | 24.7 | set partner |  |
| 57 | Beaststalker's Pants (16678) | 24.2 |  |  | 1.4 | 25.7 | 22.3 | 24.0 | 17.6 | 24.8 | 19.9 | 20.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Krol'dok Warplate Legplates (287013) | 25.1 |  |  |  | 25.1 | 21.6 | 23.1 | 21.8 | 24.5 | 17.9 | 18.4 | guide: set not in the sim |  |
| 64 | Soulforge Leggings (226980) | 22.6 |  |  | 2.2 | 24.8 | 23.3 | 23.1 | 22.9 | 23.3 | 21.7 | 23.1 | set partner |  |
| 65 | Blessed Plate Leggings (250591) | 22.1 |  |  | 2.7 | 24.8 | 23.5 | 23.1 | 24.1 | 23.8 | 21.6 | 22.3 | set partner |  |
| 68 | Imperial Plate Leggings (12429) | 20.0 |  |  | 4.4 | 24.4 | 23.2 | 22.7 | 23.7 | 23.3 | 21.3 | 21.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 73 | Bloodmail Legguards (14612) | 21.6 |  |  | 2.1 | 23.7 | 21.9 | 22.1 | 19.3 | 22.9 | 19.4 | 19.8 | set partner |  |
| 90 | Shadowcraft Pants (16709) | 20.9 |  |  | 0.9 | 21.8 | 18.2 | 20.3 | 15.0 | 21.4 | 16.6 | 17.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Stormshroud Pants (15057) | 16.6 |  |  | 2.0 | 18.6 | 16.0 | 16.9 | 14.3 | 16.8 | 13.6 | 13.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 124 | Defias Enforcer's Legguards (276746) | 16.5 |  |  |  | 16.5 | 17.9 | 14.7 | 9.6 | 15.2 | 11.4 | 11.5 | unvalued: set not in the sim |  |
| 138 | Kilt of Elements (16668) | 14.6 |  |  | 1.9 | 16.5 | 15.9 | 15.5 | 14.6 | 15.4 | 14.4 | 15.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Cadaverous Leggings (14638) | 15.1 |  |  | 1.3 | 16.3 | 14.7 | 14.7 | 15.1 | 15.8 | 12.9 | 13.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 146 | Magister's Leggings (16687) | 10.8 |  |  | 1.9 | 12.7 | 16.0 | 11.4 | 10.4 | 11.5 | 10.5 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Wildheart Kilt (16719) | 12.3 |  |  | 2.3 | 14.6 | 14.6 | 13.8 | 13.4 | 14.1 | 12.9 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Dreadmist Leggings (16699) | 10.3 |  |  | 1.9 | 12.2 | 12.0 | 11.6 | 11.2 | 11.9 | 10.9 | 12.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 208 | The Postmaster's Trousers (13389) | 10.1 |  |  | 1.8 | 11.9 | 12.0 | 11.3 | 10.6 | 11.6 | 10.6 | 11.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 219 | Devout Skirt (16694) | 8.5 |  |  | 1.9 | 10.4 | 10.2 | 9.8 | 9.3 | 10.0 | 9.3 | 10.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 2208 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 32.2 |  |  | 1.4 | 33.6 | 29.3 | 30.4 | 28.4 | 32.1 | 27.7 | 28.6 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Monolith Sabatons (278439) | 33.4 |  |  |  | 33.4 | 33.0 | 30.2 | 27.4 | 31.0 | 23.0 | 23.3 | top |  |
| 3 | Dreadbound Sabatons (278974) | 33.2 |  |  |  | 33.2 | 30.3 | 31.1 | 29.5 | 32.3 | 25.5 | 25.8 | top |  |
| 4 | Justice Sabatons (273919) | 28.6 |  |  | 1.4 | 30.1 | 26.1 | 27.2 | 25.3 | 28.8 | 24.6 | 25.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Boots of Emerald Lightning (278444) | 27.2 |  |  |  | 27.2 | 28.7 | 24.4 | 18.4 | 25.2 | 20.2 | 20.9 | top |  |
| 6 | Deathbone Sabatons (14621) | 24.8 |  |  | 3.3 | 28.2 | 24.4 | 26.3 | 23.4 | 27.4 | 20.1 | 20.5 | top, guide |  |
| 7 | Justice Greaves (280926) | 27.0 |  |  | 0.6 | 27.6 | 27.1 | 26.0 | 25.5 | 25.7 | 23.8 | 24.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Soulforge Sabatons (226991) | 25.2 |  |  | 2.2 | 27.4 | 25.0 | 25.3 | 25.4 | 26.5 | 22.4 | 23.6 | top, guide |  |
| 9 | Justice Treads (280932) | 26.4 |  |  | 0.5 | 26.9 | 25.1 | 24.8 | 24.2 | 23.8 | 22.8 | 23.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 10 | Ashleaf Treads (278409) | 24.9 |  |  |  | 24.9 | 26.7 | 22.2 | 20.4 | 23.7 | 16.5 | 17.0 | top |  |
| 11 | Rootbreaker Boots (278214) | 26.5 |  |  |  | 26.5 | 23.8 | 24.6 | 22.0 | 25.1 | 21.1 | 21.6 | top |  |
| 12 | Pulsewalker Boots (278919) | 26.3 |  |  |  | 26.3 | 22.8 | 24.5 | 19.3 | 25.2 | 20.5 | 21.0 | top |  |
| 13 | Summitrider Footpads (278274) | 19.0 |  |  |  | 19.0 | 25.9 | 16.4 | 15.3 | 16.8 | 14.7 | 15.7 | top |  |
| 14 | Direclaw Greaves (278459) | 25.3 |  |  |  | 25.3 | 25.7 | 24.1 | 22.7 | 23.5 | 21.8 | 21.2 | top |  |
| 15 | Shalehusk Boots (11787) | 25.6 |  |  |  | 25.6 | 20.3 | 22.3 | 20.5 | 23.7 | 17.4 | 17.9 | top |  |
| 16 | Depleted Thorium Sabatons (279263) | 25.5 |  |  |  | 25.5 | 24.6 | 23.7 | 24.6 | 24.5 | 21.8 | 22.4 | top, guide |  |
| 17 | Earthshaker Sabatons (278961) | 25.4 |  |  |  | 25.4 | 21.8 | 22.2 | 21.5 | 23.9 | 23.2 | 23.8 | top |  |
| 18 | Warder's Sabatons (250563) | 25.4 |  |  |  | 25.4 | 22.0 | 23.6 | 21.6 | 24.8 | 17.8 | 18.0 | top, guide |  |
| 19 | Stillwater Striders (278930) | 25.1 |  |  |  | 25.1 | 21.6 | 23.4 | 17.9 | 24.3 | 19.3 | 19.8 | top |  |
| 20 | Broodweaver's Sabatons (279496) | 24.9 |  |  |  | 24.9 | 23.9 | 23.2 | 23.2 | 23.7 | 21.5 | 22.2 | top |  |
| 21 | Grimy Metal Boots (18521) | 24.1 |  |  |  | 24.1 | 20.6 | 21.4 | 20.1 | 22.3 | 17.4 | 17.5 | top |  |
| 22 | Soulforge Warboots (226974) | 21.8 |  |  | 2.2 | 24.0 | 23.0 | 22.2 | 21.7 | 22.0 | 20.5 | 20.9 | top, guide |  |
| 23 | Defiler's Plate Greaves (20208) | 22.5 |  |  | 1.5 | 23.9 | 21.7 | 22.2 | 20.0 | 23.0 | 19.5 | 19.9 | top |  |
| 25 | Boots of Valor (16734) | 22.1 |  |  | 1.3 | 23.4 | 21.0 | 21.6 | 21.0 | 22.6 | 18.8 | 19.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Justice Greaves (273911) | 22.6 |  |  | 0.6 | 23.2 | 22.8 | 21.8 | 21.3 | 21.7 | 20.1 | 20.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 29 | Justice Treads (273915) | 22.6 |  |  | 0.5 | 23.1 | 21.4 | 21.2 | 20.5 | 20.2 | 19.5 | 20.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 31 | Master Cannoneer Boots (13381) | 23.0 |  |  |  | 23.0 | 20.5 | 20.8 | 19.9 | 20.9 | 15.6 | 16.5 | guide |  |
| 33 | Bloodmail Boots (14616) | 17.8 |  |  | 2.1 | 19.9 | 22.5 | 17.9 | 15.5 | 18.4 | 15.7 | 16.0 | top |  |
| 38 | Beaststalker's Boots (16675) | 19.7 |  |  | 1.4 | 21.1 | 18.0 | 19.6 | 15.2 | 20.5 | 16.3 | 16.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Defiler's Chain Greaves (20154) | 19.5 |  |  | 1.5 | 21.0 | 18.4 | 19.4 | 16.5 | 20.4 | 16.8 | 17.5 | set partner |  |
| 43 | Sapphiron's Scale Boots (13070) | 20.7 |  |  |  | 20.7 | 18.8 | 19.1 | 17.7 | 19.9 | 16.8 | 17.3 | guide |  |
| 49 | Soulforge Treads (226983) | 17.8 |  |  | 2.2 | 19.9 | 18.6 | 18.5 | 18.0 | 18.3 | 17.4 | 18.6 | set partner |  |
| 55 | Entrenching Boots (22270) | 19.3 |  |  |  | 19.3 | 18.0 | 17.9 | 17.0 | 18.5 | 15.2 | 15.4 | guide |  |
| 56 | Lightforge Boots (16725) | 17.1 |  |  | 2.0 | 19.1 | 17.8 | 17.7 | 18.5 | 18.2 | 16.6 | 17.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Imperial Plate Boots (12426) | 14.6 |  |  | 4.4 | 19.0 | 18.1 | 17.8 | 18.4 | 18.2 | 16.8 | 17.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 69 | Shadowcraft Boots (16711) | 17.3 |  |  | 0.9 | 18.2 | 16.5 | 16.7 | 12.2 | 17.7 | 13.5 | 13.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Blessed Plate Boots (250587) | 13.4 |  |  | 2.7 | 16.1 | 15.6 | 15.2 | 15.4 | 15.4 | 14.1 | 14.2 | set partner |  |
| 102 | Boots of Elements (16670) | 13.7 |  |  | 1.9 | 15.6 | 14.3 | 14.9 | 12.3 | 15.0 | 13.0 | 13.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Cadaverous Walkers (14641) | 11.2 |  |  | 1.3 | 12.4 | 11.6 | 11.4 | 12.7 | 12.1 | 10.9 | 11.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 174 | Dreadmist Sandals (16704) | 9.4 |  |  | 1.9 | 11.3 | 10.8 | 10.5 | 10.9 | 11.1 | 10.0 | 10.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 179 | The Postmaster's Treads (13391) | 9.0 |  |  | 1.8 | 10.9 | 10.8 | 10.2 | 10.1 | 10.7 | 9.7 | 10.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 192 | Wildheart Boots (16715) | 7.4 |  |  | 2.3 | 9.7 | 9.3 | 9.2 | 9.0 | 9.4 | 8.8 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Defias Enforcer's Prowlers (287021) | 8.9 |  |  |  | 8.9 | 8.4 | 8.1 | 9.1 | 8.7 | 7.7 | 8.4 | unvalued: set not in the sim |  |
| 212 | Magister's Boots (16682) | 6.7 |  |  | 1.9 | 8.5 | 8.6 | 8.2 | 7.5 | 8.3 | 7.7 | 8.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Sandals (16691) | 5.8 |  |  | 1.9 | 7.7 | 7.5 | 7.3 | 7.0 | 7.4 | 7.0 | 7.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Stormcloth Boots (10039) | 6.2 |  |  |  | 6.2 | 5.9 | 5.7 | 6.2 | 6.1 | 5.3 | 5.6 | unvalued: set not in the sim |  |

## finger (44 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 15.2 |  |  |  | 15.2 | 19.1 | 13.0 | 9.9 | 13.8 | 10.4 | 11.0 | top |  |
| 2 | Band of Fallen Ambition (280212) | 13.7 |  |  |  | 13.7 | 18.9 | 11.8 | 7.4 | 12.1 | 8.9 | 8.6 | top |  |
| 3 | Warden's Signet of Vigilance (275984) | 17.4 |  |  |  | 17.4 | 12.9 | 15.0 | 12.5 | 17.5 | 12.7 | 13.0 | top, guide |  |
| 4 | Basaltus' Seal (278269) | 17.2 |  |  |  | 17.2 | 14.0 | 15.8 | 14.9 | 17.4 | 13.3 | 13.5 | top |  |
| 5 | The Uncertain Circle (278945) | 17.3 |  |  |  | 17.3 | 13.2 | 15.1 | 10.0 | 17.2 | 14.2 | 14.5 | top |  |
| 6 | Watcher's Signet of Vigilance (275980) | 16.5 |  |  |  | 16.5 | 12.1 | 14.2 | 11.4 | 16.6 | 11.9 | 12.1 | top |  |
| 7 | Nordrassil's Ward (279518) | 16.3 |  |  |  | 16.3 | 13.6 | 15.0 | 13.7 | 16.3 | 10.2 | 10.6 | top, current |  |
| 8 | Purified Loop (278927) | 16.1 |  |  |  | 16.1 | 14.8 | 15.2 | 13.4 | 16.3 | 11.3 | 11.2 | top |  |
| 9 | Signet of Darkhallow (278981) | 11.6 |  |  |  | 11.6 | 16.1 | 10.0 | 8.9 | 10.1 | 8.5 | 8.8 | top |  |
| 10 | Band of the Bound Wyrm (278395) | 9.9 |  |  |  | 9.9 | 14.9 | 8.4 | 8.0 | 8.7 | 7.4 | 7.5 | top |  |
| 11 | Tracker's Signet of Vigilance (275975) | 14.9 |  |  |  | 14.9 | 10.8 | 12.7 | 10.1 | 14.9 | 11.0 | 11.1 | top |  |
| 12 | Drakeclaw Band of Eluding (10795, suffix 1769) | 14.9 |  |  |  | 14.9 | 10.5 | 13.1 | 8.2 | 14.5 | 7.3 | 6.9 | top, guide |  |
| 13 | Cutthroat's Signet (272408) | 12.6 |  |  |  | 12.6 | 14.7 | 11.0 | 7.7 | 11.7 | 8.7 | 9.0 | top, guide |  |
| 14 | Don Julio's Band (19325) | 9.9 |  |  |  | 9.9 | 13.7 | 8.6 | 8.3 | 8.5 | 7.9 | 8.2 | top, guide |  |
| 15 | Ring of Root and Star (278506) | 13.4 |  |  |  | 13.4 | 10.2 | 11.3 | 9.4 | 13.4 | 11.1 | 11.2 | top |  |
| 16 | Ring of Last Light (278311) | 10.1 |  |  |  | 10.1 | 13.3 | 9.0 | 8.6 | 8.9 | 8.0 | 8.0 | top |  |
| 17 | Ring of Awareness (272409) | 13.0 |  |  |  | 13.0 | 10.5 | 12.0 | 9.8 | 13.2 | 7.0 | 6.9 | top, guide |  |
| 18 | Warden's Signet of Ferocity (275981) | 9.2 |  |  |  | 9.2 | 12.9 | 7.8 | 8.3 | 8.3 | 7.2 | 7.8 | top, guide |  |
| 19 | Nighthunt Signet (278547) | 12.8 |  |  |  | 12.8 | 12.3 | 12.1 | 9.8 | 12.7 | 10.1 | 10.1 | top |  |
| 20 | Initiate's Signet of Vigilance (275971) | 12.6 |  |  |  | 12.6 | 8.9 | 10.7 | 8.1 | 12.6 | 9.5 | 9.5 | top |  |
| 21 | Rune Band of Wizardry (22339) | 8.4 |  |  |  | 8.4 | 12.3 | 7.1 | 6.9 | 7.6 | 6.0 | 6.1 | top, guide |  |
| 22 | Watcher's Signet of Ferocity (275976) | 8.4 |  |  |  | 8.4 | 12.1 | 7.0 | 7.3 | 7.5 | 6.4 | 7.0 | top |  |
| 23 | Warden's Signet of Brilliance (275982) | 11.7 |  |  |  | 11.7 | 11.8 | 11.1 | 11.2 | 11.3 | 10.3 | 10.4 | top, guide |  |
| 24 | Band of the Steadfast Hero (22331) | 11.5 |  |  |  | 11.5 | 9.5 | 10.6 | 9.1 | 11.7 | 6.7 | 6.7 | top, guide |  |
| 25 | Prismatic Band of Eluding (12017, suffix 1772) | 11.4 |  |  |  | 11.4 | 8.0 | 9.8 | 5.9 | 10.9 | 6.0 | 5.8 | top |  |
| 26 | Ezra's Seal of Authenticity (276396) | 11.2 |  |  |  | 11.2 | 9.1 | 9.9 | 8.7 | 11.1 | 6.7 | 6.8 | top, guide |  |
| 27 | Tracker's Signet of Ferocity (275972) | 7.5 |  |  |  | 7.5 | 11.2 | 6.2 | 6.4 | 6.6 | 5.6 | 6.1 | top |  |
| 28 | Tarnished Elven Ring (18500) | 8.3 |  |  |  | 8.3 | 11.1 | 6.9 | 4.2 | 7.4 | 4.7 | 4.7 | top |  |
| 31 | Innervating Band (18701) | 10.6 |  |  |  | 10.6 | 8.7 | 9.8 | 6.8 | 10.6 | 7.7 | 8.0 | top |  |
| 32 | Venomvessel Ring (280015) | 6.6 |  |  |  | 6.6 | 10.4 | 5.3 | 5.2 | 5.6 | 4.7 | 5.4 | guide |  |
| 37 | Myrmidon's Signet (2246) | 10.3 |  |  |  | 10.3 | 9.3 | 9.5 | 8.6 | 10.3 | 8.1 | 8.4 | top |  |
| 40 | Watcher's Signet of Brilliance (275977) | 10.0 |  |  |  | 10.0 | 10.1 | 9.6 | 9.5 | 9.6 | 8.8 | 8.9 | top |  |
| 41 | Ring of Violet Diamonds (278921) | 10.1 |  |  |  | 10.1 | 9.4 | 8.7 | 6.5 | 9.8 | 10.0 | 9.4 | top, current |  |
| 42 | Ring of Feral Hunger (279512) | 9.1 |  |  |  | 9.1 | 9.7 | 8.6 | 8.4 | 9.1 | 7.8 | 7.8 | top |  |
| 43 | Band of the Better Half (284716) | 9.5 |  |  |  | 9.5 | 7.7 | 7.7 | 6.4 | 9.3 | 9.6 | 9.4 | top |  |
| 45 | Blackstone Ring (17713) | 5.7 |  |  |  | 5.7 | 9.5 | 4.6 | 4.5 | 4.8 | 4.1 | 4.4 | guide |  |
| 53 | Dragonslayer's Signet (18403) | 9.2 |  |  |  | 9.2 | 9.3 | 8.7 | 8.3 | 8.6 | 8.1 | 8.3 | top |  |
| 55 | Don Mauricio's Band of Domination (22433) | 9.0 |  |  |  | 9.0 | 9.1 | 8.6 | 8.6 | 8.6 | 8.0 | 8.1 | top, guide |  |
| 63 | Naglering (11669) | 9.4 | -1.1 |  |  | 8.4 | 6.5 | 7.6 | 6.8 | 8.4 | 4.7 | 5.0 | guide |  |
| 66 | Band of Flesh (13373) | 8.2 |  |  |  | 8.2 | 7.4 | 7.5 | 7.7 | 8.2 | 6.7 | 7.2 | guide |  |
| 69 | Ouroboros Ring (260216) | 7.2 |  |  |  | 7.2 | 6.7 | 6.5 | 7.3 | 6.9 | 6.0 | 6.4 | guide |  |
| 73 | The Postmaster's Seal (13392) | 5.2 |  |  | 1.8 | 7.0 | 7.1 | 6.8 | 6.6 | 7.0 | 6.4 | 6.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 78 | Blood of the Martyr (17045) | 6.7 |  |  |  | 6.7 | 6.9 | 6.3 | 6.2 | 6.7 | 5.8 | 6.1 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 14.3 |  |  |  | 14.3 | 10.1 | 13.2 | 8.1 | 14.8 | 6.1 | 5.9 | top, current |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 13.6 |  |  |  | 13.6 | 8.6 | 11.0 | 7.4 | 12.6 | 5.7 | 5.4 | top, current: unmodelled use |  |
| 3 | Seed of Eternity (278208) | 13.0 |  |  |  | 13.0 | 10.0 | 12.0 | 9.6 | 13.3 | 6.7 | 6.7 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 12.8 |  |  |  | 12.8 | 9.3 | 12.0 | 8.1 | 13.1 | 5.2 | 4.7 | top, guide |  |
| 5 | The Lion Horn of Stormwind (14557) | 7.9 | 4.4 |  |  | 12.3 | 10.2 | 11.8 | 9.4 | 12.5 | 7.6 | 7.3 | top, guide |  |
| 6 | Cannonball Runner (13382) | 1.4 | 6.9 |  |  | 8.4 | 10.3 | 7.9 | 7.7 | 7.9 | 7.7 | 7.7 | top |  |
| 7 | Prism of Duality (278304) | 3.4 | 0.7 |  |  | 4.2 | 8.8 | 3.2 | 2.5 | 3.0 | 2.6 | 2.7 | top |  |
| 8 | Adaptive Combat Assistant (272437) | 3.9 | 3.0 |  |  | 6.8 | 5.0 | 5.5 | 4.1 | 6.6 | 7.8 | 7.6 | top, guide |  |
| 9 | Left Tusk of Umbrinoth (278990) | 3.2 |  |  |  | 3.2 | 7.4 | 2.2 | 1.6 | 2.1 | 1.7 | 1.8 | top |  |
| 10 | Darkmoon Card: Heroism (19287) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | top |  |
| 11 | Smolderweb's Eye (13213) | 3.2 |  |  |  | 3.2 | 6.9 | 2.3 | 1.8 | 2.1 | 1.7 | 1.8 | top, guide |  |
| 12 | Chained Essence of Eranikus (10455) | 0.0 | 6.9 |  |  | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | top |  |
| 13 | Blackhand's Breadth (13965) | 3.2 | 3.5 |  |  | 6.8 | 6.8 | 6.7 | 6.3 | 6.3 | 6.5 | 6.3 | top |  |
| 14 | Smotts' Compass (4130) | 6.8 |  |  |  | 6.8 | 4.3 | 5.5 | 3.7 | 6.3 | 2.9 | 2.7 | top, guide |  |
| 15 | Mark of Tyranny (13966) | 6.8 |  |  |  | 6.8 | 4.3 | 5.5 | 3.7 | 6.3 | 2.9 | 2.7 | top, guide |  |
| 16 | Frostwolf Insignia Rank 3 (17906) | 6.8 |  |  |  | 6.8 | 4.3 | 5.5 | 3.7 | 6.3 | 2.9 | 2.7 | top, unvalued: unmodelled use |  |
| 17 | Frostwolf Insignia Rank 4 (17907) | 6.8 |  |  |  | 6.8 | 4.3 | 5.5 | 3.7 | 6.3 | 2.9 | 2.7 | top, unvalued: unmodelled use |  |
| 18 | Frostwolf Insignia Rank 5 (17908) | 6.8 |  |  |  | 6.8 | 4.3 | 5.5 | 3.7 | 6.3 | 2.9 | 2.7 | top, unvalued: unmodelled use |  |
| 19 | Arena Grand Master (19024) | 6.8 |  |  |  | 6.8 | 4.3 | 5.5 | 3.7 | 6.3 | 2.9 | 2.7 | top, guide: unmodelled use |  |
| 20 | The Hanging Thread (278939) | 6.4 |  |  |  | 6.4 | 5.7 | 5.7 | 6.4 | 5.5 | 5.5 | 5.8 | top |  |
| 21 | Fingerbreaker Stamp (276743) | 5.9 |  |  |  | 5.9 | 4.3 | 5.5 | 3.7 | 6.1 | 2.4 | 2.2 | top |  |
| 22 | Demon's Blood (10779) | 5.8 |  |  |  | 5.8 | 4.0 | 5.2 | 4.1 | 5.0 | 3.0 | 2.9 | top |  |
| 23 | Rune of the Guard Captain (19120) | 2.7 |  |  |  | 2.7 | 5.5 | 2.0 | 1.7 | 2.0 | 1.7 | 1.8 | top |  |
| 24 | Inverted Stopwatch (278975) | 5.2 |  |  |  | 5.2 | -0.0 | 3.1 | 1.0 | 2.7 | 3.2 | 3.7 | top |  |
| 25 | Weakness Analyzer (272438) | 4.3 | 0.2 |  |  | 4.5 | 4.9 | 4.5 | 4.2 | 4.5 | 4.0 | 3.8 | top |  |
| 26 | Right Tusk of Umbrinoth (280573) | 3.9 |  |  |  | 3.9 | 2.0 | 2.5 | 1.1 | 3.7 | 4.8 | 4.6 | top |  |
| 27 | Force of Will (11810) | 3.9 | 0.6 |  |  | 4.5 | 3.5 | 4.3 | 3.1 | 4.6 | 2.2 | 2.1 | top, guide |  |
| 28 | Darkspear Voodoo Seal (272061) | 4.5 |  |  |  | 4.5 | 3.7 | 3.8 | 3.8 | 3.4 | 3.4 | 3.9 | top |  |
| 29 | Infernal Lasso (219345) | 1.9 | 2.3 |  |  | 4.3 | 4.4 | 4.2 | 4.1 | 4.3 | 4.0 | 3.9 | top |  |
| 30 | Shen'dralar Relic (277559) | 4.3 |  |  |  | 4.3 | 3.5 | 3.7 | 4.4 | 3.8 | 3.0 | 3.5 | top, guide |  |
| 31 | Relentless Raider's Seal (272060) | 4.0 |  |  |  | 4.0 | 3.4 | 3.5 | 4.2 | 3.7 | 3.0 | 3.5 | top |  |
| 32 | Defiler's Talisman (20072) | 3.8 |  |  |  | 3.8 | 3.4 | 3.4 | 4.1 | 3.9 | 3.2 | 3.7 | top, unvalued: unmodelled use |  |
| 34 | Briarwood Reed (12930) | 3.6 |  |  |  | 3.6 | 4.0 | 3.6 | 3.3 | 3.6 | 3.2 | 3.0 | guide |  |
| 35 | Everlook Pathcarver (274759) | 1.1 | 2.8 |  |  | 3.9 | 3.5 | 3.9 | 3.9 | 3.3 | 3.3 | 3.6 | top |  |
| 36 | Jewel of the Guard Captain (270225) | 3.5 |  |  |  | 3.5 | 3.8 | 3.5 | 3.2 | 3.3 | 3.2 | 3.0 | top |  |
| 37 | Hand of Justice (11815) | 0.5 | 2.8 |  |  | 3.3 | 3.5 | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | top |  |
| 38 | Defiler's Talisman (21115) | 3.2 |  |  |  | 3.2 | 2.8 | 2.8 | 3.4 | 3.2 | 2.7 | 3.1 | unvalued: unmodelled use |  |
| 40 | Guardian Talisman (1490) | 2.9 |  |  |  | 2.9 | 2.5 | 2.5 | 3.1 | 2.9 | 2.4 | 2.8 | guide |  |
| 42 | Heart of Wyrmthalak (22321) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | guide |  |
| 43 | Ultra-Flash Shadow Reflector (18639) | 2.4 |  |  |  | 2.4 | 1.6 | 2.0 | 2.1 | 1.2 | 1.9 | 1.9 | unvalued: unmodelled use |  |
| 48 | Glimmering Mithril Insignia (10418) | 2.2 |  |  |  | 2.2 | 2.0 | 2.0 | 2.2 | 1.9 | 1.8 | 1.9 | unvalued: unmodelled use |  |
| 51 | Darkmoon Card: Maelstrom (19289) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | guide |  |
| 67 | Smoking Heart of the Mountain (11811) | 1.2 |  |  |  | 1.2 | 0.8 | 1.1 | 1.1 | 0.6 | 0.9 | 1.0 | guide |  |
| 76 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.4 | 0.7 | 0.7 | 0.3 | 0.3 | 0.5 | unvalued: unmodelled use |  |
| 79 | Ankh of Life (1713) | -0.1 |  |  |  | -0.1 | -0.1 | 0.0 | -0.2 | -0.1 | 0.0 | 0.4 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 118 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (38 of 666 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 22.4 |  | -3.2 |  | 19.2 | 21.6 | 19.0 | 16.8 | 19.2 | 16.7 | 15.8 | top, guide |  |
| 2 | Flurry Axe (871) | 0.0 | 16.3 | 4.4 |  | 20.7 | 20.7 | 20.7 | 20.7 | 20.7 | 20.7 | 20.7 | top, guide |  |
| 3 | Blade of Necromancy (22332) | 17.2 |  |  |  | 17.2 | 19.0 | 17.1 | 16.0 | 17.4 | 15.3 | 14.3 | top, current | yes |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 15.0 |  | -3.3 |  | 11.6 | 12.6 | 11.3 | 10.8 | 11.7 | 9.9 | 9.6 | top, guide |  |
| 4 | Dimensional Blade of the Sorcerer (15219, suffix 990629) | 14.9 |  | -3.3 |  | 11.6 | 12.8 | 11.2 | 10.4 | 11.6 | 9.8 | 9.3 | top |  |
| 5 | Hanzo Sword (8190) | 0.0 | 4.2 | 5.0 |  | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | 9.3 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 12.5 |  | -6.0 |  | 6.5 | 7.2 | 6.1 | 5.8 | 6.5 | 5.0 | 4.8 | top |  |
| 6 | Rune Sword of the Sorcerer (15216, suffix 990613) | 12.4 |  | -6.0 |  | 6.3 | 7.4 | 6.0 | 5.3 | 6.4 | 4.9 | 4.5 | top |  |
| 7 | Masterwork Stormhammer (12794) | 0.0 | 2.1 | 2.7 |  | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | top |  |
| 8 | The Jaw Breaker (22322) | 3.5 |  | 0.8 |  | 4.4 | 4.5 | 4.3 | 3.9 | 3.9 | 4.1 | 3.9 | top |  |
| 9 | Eluvi'tor (284042) | -0.0 |  | 3.0 |  | 3.0 | 3.0 | 3.0 | 2.9 | 3.0 | 3.1 | 3.3 | top |  |
| 10 | Grave Scepter (15863) | 11.5 |  | -9.5 |  | 2.0 | 3.3 | 1.9 | 0.7 | 2.0 | 0.7 | 0.2 | top, guide |  |
| 11 | Swiftstrike Cudgel (11964) | 4.9 |  | -5.1 |  | -0.2 | 2.3 | -1.1 | -2.7 | -1.0 | -2.1 | -2.1 | top |  |
| 12 | Silent Fang (13953) | 0.0 |  | 2.3 |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top, unvalued: unmodelled chance on hit |  |
| 13 | Bone Slicing Hatchet (18737) | 8.3 |  | -6.3 |  | 2.0 | 0.4 | 1.4 | -1.4 | 2.0 | -0.4 | -0.3 | top |  |
| 14 | Soul Breaker (13408) | 0.0 | 0.9 | 0.1 |  | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | top |  |
| 15 | Amalgamation Splitter (280207) | 10.1 | 8.7 | -18.9 |  | -0.1 | -1.9 | -0.8 | -3.6 | -0.1 | -2.8 | -2.5 | top |  |
| 16 | Quel'Serrar (18348) | 4.1 | 7.6 | -20.2 |  | -8.5 | -9.0 | -9.0 | -8.2 | -8.5 | -9.1 | -8.6 | top |  |
| 17 | Eventide Blade (278221) | 26.7 |  | -38.1 |  | -11.4 | -8.9 | -11.7 | -13.6 | -11.7 | -14.3 | -15.8 | top |  |
| 18 | Mirah's Song (15806) | 5.7 |  | -15.3 |  | -9.6 | -10.2 | -9.9 | -12.1 | -9.6 | -11.3 | -11.5 | top |  |
| 19 | Riftbite (278665) | 0.0 |  | -10.0 |  | -10.0 | -10.0 | -10.0 | -10.0 | -10.0 | -10.0 | -10.0 | top |  |
| 20 | Beastbreaker (278222) | 3.0 |  | -13.5 |  | -10.4 | -10.5 | -10.7 | -10.2 | -10.4 | -10.8 | -10.5 | top |  |
| 21 | Sang'thraze the Deflector (9379) | 0.0 |  | -10.4 |  | -10.4 | -10.4 | -10.4 | -10.4 | -10.4 | -10.4 | -10.4 | top |  |
| 27 | Fist of Stone (17733) | 3.5 |  | -20.9 |  | -17.5 | -17.9 | -17.8 | -17.3 | -17.5 | -18.0 | -17.4 | unvalued: unmodelled chance on hit |  |
| 29 | Iceblade Hacker (13952) | 0.0 | 33.8 | -51.6 |  | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | -17.9 | guide |  |
| 37 | Fist of Stone (17943) | 0.9 |  | -22.8 |  | -21.9 | -22.0 | -22.0 | -21.9 | -22.0 | -22.0 | -22.0 | unvalued: unmodelled chance on hit |  |
| 43 | Fist of the Damned (10804) | 2.0 |  | -27.0 |  | -25.0 | -25.5 | -25.1 | -25.7 | -25.0 | -26.2 | -26.3 | unvalued: unmodelled chance on hit |  |
| 45 | Hammer of the Fallen Thane (227935) | 19.1 |  | -46.9 |  | -27.8 | -26.3 | -28.3 | -29.8 | -28.2 | -30.2 | -30.9 | guide: unmodelled chance on hit |  |
| 47 | Greenhammer (279261) | 10.8 |  | -40.6 |  | -29.7 | -27.2 | -31.3 | -33.0 | -30.7 | -32.9 | -32.5 | guide |  |
| 54 | Jang'thraze the Protector (9380) | 0.0 |  | -30.1 |  | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | unvalued: unmodelled use, chance on hit |  |
| 55 | Jang'thraze the Protector (11086) | 0.0 |  | -30.1 |  | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | -30.1 | unvalued: unmodelled use, chance on hit |  |
| 65 | Ironwood Blade (279259) | 7.6 |  | -45.0 |  | -37.4 | -33.7 | -38.7 | -38.6 | -38.3 | -39.4 | -39.1 | guide |  |
| 74 | Mastersmith's Hammer (18048) | 22.3 |  | -63.6 |  | -41.3 | -36.1 | -42.6 | -43.6 | -42.1 | -44.9 | -45.4 | guide |  |
| 83 | Elderwild Construction Hammer (281586) | 19.5 |  | -61.1 |  | -41.6 | -40.0 | -42.0 | -43.2 | -41.6 | -43.9 | -44.4 | guide |  |
| 89 | Arbiter's Blade (11784) | 19.3 |  | -66.6 |  | -47.3 | -43.4 | -48.4 | -49.5 | -47.9 | -50.3 | -50.8 | guide |  |
| 133 | Serenity (12781) | 0.0 |  | -64.1 |  | -64.1 | -64.1 | -64.1 | -64.1 | -64.1 | -64.1 | -64.1 | unvalued: unmodelled chance on hit |  |
| 143 | Mass of McGowan (13006) | 4.3 |  | -71.4 |  | -67.0 | -67.0 | -67.4 | -67.0 | -67.0 | -67.7 | -67.6 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -74.5 |  | -74.5 | -74.5 | -74.5 | -74.5 | -74.5 | -74.5 | -74.5 | unvalued: unmodelled chance on hit |  |

## offhand (52 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Barrow Bastion (278992) | 87.8 |  |  |  | 87.8 | 74.5 | 79.8 | 78.2 | 81.9 | 71.8 | 73.8 | top, top shield |  |
| 2 | Bulwark of Lost Seasons (278216) | 87.0 |  |  |  | 87.0 | 75.2 | 79.8 | 79.3 | 81.5 | 73.6 | 75.6 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 86.7 |  |  |  | 86.7 | 81.7 | 79.2 | 79.6 | 80.0 | 76.1 | 78.2 | top, top shield, current |  |
| 4 | Evergreen Shield (279262) | 80.1 |  |  |  | 80.1 | 71.2 | 73.6 | 75.1 | 74.3 | 71.2 | 73.3 | top, top shield, guide |  |
| 5 | Masterwork Shield of Blocking (10271, suffix 1678) | 76.5 |  |  |  | 76.5 | 65.7 | 69.3 | 61.6 | 67.2 | 51.6 | 52.9 | top, top shield |  |
| 6 | Hyperion Shield of Blocking (10367, suffix 1678) | 76.5 |  |  |  | 76.5 | 65.7 | 69.3 | 61.6 | 67.2 | 51.6 | 52.9 | top, top shield |  |
| 7 | Exalted Shield of Blocking (14982, suffix 1678) | 76.5 |  |  |  | 76.5 | 65.7 | 69.3 | 61.6 | 67.2 | 51.6 | 52.9 | top, top shield |  |
| 8 | Mercurial Guard of Blocking (10158, suffix 1678) | 75.6 |  |  |  | 75.6 | 64.9 | 68.5 | 60.7 | 66.3 | 50.8 | 52.0 | top, top shield |  |
| 9 | The Immovable Object (19321) | 75.3 |  |  |  | 75.3 | 65.3 | 68.8 | 70.8 | 70.4 | 68.1 | 70.3 | top, top shield, guide |  |
| 10 | Barrier Shield (18499) | 75.1 |  |  |  | 75.1 | 64.2 | 68.3 | 65.1 | 68.0 | 59.8 | 61.4 | top, top shield, guide |  |
| 11 | Bloodfur Bulwark (280063) | 74.6 |  |  |  | 74.6 | 64.0 | 67.8 | 65.1 | 67.7 | 58.8 | 60.7 | top, top shield, guide |  |
| 12 | Draconian Deflector (12602) | 73.4 |  |  |  | 73.4 | 62.9 | 67.4 | 65.7 | 69.0 | 60.6 | 62.0 | top, top shield, guide |  |
| 13 | Demon Guard of Blocking (10366, suffix 1675) | 70.0 |  |  |  | 70.0 | 60.5 | 63.6 | 57.9 | 62.1 | 49.9 | 51.1 | top |  |
| 14 | Intricately Runed Shield (18696) | 69.8 |  |  |  | 69.8 | 60.8 | 63.9 | 65.4 | 65.2 | 63.2 | 64.9 | top, top shield, guide |  |
| 15 | Heroic Guard of Blocking (15887, suffix 1675) | 69.3 |  |  |  | 69.3 | 59.9 | 63.0 | 57.3 | 61.5 | 49.3 | 50.5 | top |  |
| 16 | Darrowshire Strongguard (14002) | 69.3 |  |  |  | 69.3 | 60.0 | 63.6 | 63.5 | 64.5 | 59.1 | 60.9 | top, guide |  |
| 17 | Skullflame Shield (1168) | 65.0 | 3.9 |  |  | 68.9 | 60.6 | 63.4 | 64.4 | 63.4 | 61.6 | 63.2 | top, top shield, guide |  |
| 18 | Antique Bulwark (281637) | 68.5 |  |  |  | 68.5 | 59.0 | 62.9 | 62.1 | 64.4 | 57.1 | 58.7 | top |  |
| 19 | Draconian Aegis of the Legion (22336) | 67.8 |  |  |  | 67.8 | 60.5 | 62.5 | 63.5 | 63.2 | 60.4 | 61.9 | top, top shield, guide |  |
| 20 | Engraved Wall of Blocking (10363, suffix 1674) | 67.5 |  |  |  | 67.5 | 58.3 | 61.3 | 55.6 | 59.8 | 47.6 | 48.8 | top |  |
| 22 | Raptorscale Bulwark (280014) | 67.1 |  |  |  | 67.1 | 58.5 | 61.7 | 60.7 | 62.3 | 57.8 | 59.3 | top |  |
| 24 | Avalanchion's Stony Hide (18673) | 66.5 |  |  |  | 66.5 | 58.0 | 60.8 | 62.7 | 62.1 | 59.6 | 61.7 | top, top shield |  |
| 26 | Sacred Protector (16998) | 65.7 |  |  |  | 65.7 | 58.0 | 60.2 | 61.5 | 61.1 | 58.4 | 60.5 | top, guide |  |
| 27 | Triumphant Shield of the Monkey (15687, suffix 614) | 65.7 |  |  |  | 65.7 | 57.2 | 60.3 | 59.2 | 61.5 | 57.3 | 59.1 | top |  |
| 31 | Petrified Bark Shield (18352) | 65.6 |  |  |  | 65.6 | 56.7 | 60.1 | 61.2 | 60.8 | 59.4 | 61.0 | top |  |
| 32 | Rattlecage Buckler (14528) | 65.4 |  |  |  | 65.4 | 57.8 | 59.9 | 60.6 | 60.3 | 58.1 | 59.8 | top |  |
| 33 | Observer's Shield (18485) | 65.4 |  |  |  | 65.4 | 62.0 | 59.3 | 59.3 | 59.8 | 57.1 | 58.9 | top, guide |  |
| 34 | Husk of Nerub'enkan (13529) | 65.3 |  |  |  | 65.3 | 56.8 | 59.9 | 60.8 | 60.4 | 56.8 | 58.7 | top |  |
| 35 | Plague Defiled Buckler (276456) | 64.7 |  |  |  | 64.7 | 57.4 | 59.6 | 60.7 | 60.0 | 57.4 | 59.1 | top |  |
| 40 | Argent Defender (13243) | 63.8 |  |  |  | 63.8 | 56.0 | 58.4 | 59.9 | 59.2 | 56.7 | 58.6 | guide |  |
| 44 | Garrett Family Crest (13083) | 63.1 |  |  |  | 63.1 | 55.1 | 58.0 | 57.2 | 58.3 | 55.8 | 57.8 | guide |  |
| 66 | Blackskull Shield (1169) | 57.7 |  |  |  | 57.7 | 49.4 | 51.9 | 51.8 | 53.3 | 52.3 | 53.6 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 9.2 |  |  |  | 9.2 | 7.6 | 8.4 | 6.5 | 9.2 | 6.8 | 7.2 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 9.2 |  |  |  | 9.2 | 7.6 | 8.4 | 6.5 | 9.2 | 6.8 | 7.2 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 9.2 |  |  |  | 9.2 | 7.6 | 8.4 | 6.5 | 9.2 | 6.8 | 7.2 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 8.3 |  |  |  | 8.3 | 6.9 | 7.7 | 5.9 | 8.4 | 6.2 | 6.6 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 8.3 |  |  |  | 8.3 | 6.9 | 7.7 | 5.9 | 8.4 | 6.2 | 6.6 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 8.3 |  |  |  | 8.3 | 6.9 | 7.7 | 5.9 | 8.4 | 6.2 | 6.6 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 8.3 |  |  |  | 8.3 | 6.9 | 7.7 | 5.9 | 8.4 | 6.2 | 6.6 | top held |  |
| 99 | Despair's End (278405) | 8.3 |  |  |  | 8.3 | 8.3 | 7.7 | 7.8 | 8.3 | 7.2 | 7.6 | top held |  |
| 100 | Tome of Knowledge (13385) | 8.2 |  |  |  | 8.2 | 7.5 | 7.6 | 5.7 | 8.1 | 6.2 | 6.3 | top held |  |
| 101 | Tome of the Darkspear Prophecy (272087) | 7.8 |  |  |  | 7.8 | 7.5 | 7.2 | 7.7 | 7.8 | 6.7 | 7.3 | top held |  |
| 102 | Ancient Cornerstone Grimoire (17067) | 8.5 | -1.2 |  |  | 7.3 | 7.8 | 7.0 | 6.3 | 7.2 | 6.3 | 6.5 | top held |  |
| 103 | Lei of the Lifegiver (19312) | 7.7 |  |  |  | 7.7 | 7.1 | 6.9 | 6.8 | 6.6 | 6.3 | 6.5 | top held |  |
| 104 | Therazane's Touch (19315) | 6.9 |  |  |  | 6.9 | 7.7 | 6.9 | 6.4 | 7.0 | 6.1 | 5.8 | top held |  |
| 105 | Tome of the Lost (22253) | 7.3 |  |  |  | 7.3 | 7.6 | 7.0 | 6.8 | 7.3 | 6.4 | 6.5 | top held |  |
| 112 | Skull of Burning Shadows (13524) | 4.1 |  |  |  | 4.1 | 7.5 | 3.0 | 2.5 | 2.5 | 2.5 | 2.6 | top held |  |
| 114 | Brightly Glowing Stone (18523) | 6.8 |  |  |  | 6.8 | 6.6 | 6.3 | 7.0 | 6.9 | 5.9 | 6.3 | top held |  |
| 115 | Faintly Glowing Orb (279912) | 6.7 |  |  |  | 6.7 | 6.5 | 6.3 | 6.7 | 6.7 | 5.9 | 6.4 | top held |  |
| 133 | Furbolg Medicine Pouch (16768) | 3.2 |  |  |  | 3.2 | 2.8 | 2.8 | 3.4 | 3.2 | 2.7 | 3.1 | unvalued: unmodelled use |  |
| 148 | Testament of Hope (13315) | 1.4 |  |  |  | 1.4 | 1.5 | 1.4 | 1.2 | 1.4 | 1.3 | 1.3 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -7.5 |  |  |  | -7.5 | -5.8 | -6.9 | -3.9 | -7.6 | -4.9 | -4.4 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 7.2 |  |  |  | 7.2 | 5.4 | 6.5 | 6.7 | 7.2 | 7.8 | 7.9 | top, current |  |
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

