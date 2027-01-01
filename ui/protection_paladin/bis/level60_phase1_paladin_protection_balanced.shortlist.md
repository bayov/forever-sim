# Shortlist: paladin_protection_balanced

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ad17cdfc1f43b9b90aeb`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.4% (above 8% hit), Defense 369.0 (below 440 Defense), miss+dodge+parry+block 46.7% (below uncrushable).

Final set: hit 8.4% (above 8% hit), Defense 398.0 (below 440 Defense), miss+dodge+parry+block 54.9% (below uncrushable).

Weights per point (the six largest):

- current: Parry 3.7161, Dodge 3.7104, Expertise 3.4975, SpellHaste -2.6992, Crit 1.8452, MeleeHaste 1.2583
- below 8% hit: Hit 5.9582, Expertise 4.8351, Parry 3.6812, MeleeHaste 3.0244, Dodge 2.8470, Crit 2.0125
- above 8% hit: Dodge 4.1015, Parry 3.8405, Expertise 3.7171, Crit 2.0912, SpellHaste -2.0498, MeleeHaste 1.4801
- below 440 Defense: SpellHaste -2.7900, Crit 1.9627, MeleeHaste -1.0937, Dodge 1.0414, Parry 0.8142, Block -0.6303
- above 440 Defense: Dodge 7.3139, Parry 7.0583, Expertise 5.1987, Block 4.0289, Crit 1.8760, SpellHaste -1.8317
- below uncrushable: Parry 4.4508, Dodge 3.8042, Expertise 2.3693, MeleeHaste 2.0521, Crit 2.0276, Hit 0.6760
- above uncrushable: Expertise 4.4165, Parry 4.1310, Dodge 3.4266, MeleeHaste 2.1949, Crit 1.9622, Hit 0.6991

## head (47 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 38.5 |  |  | 2.2 | 40.8 | 38.8 | 41.5 | 25.5 | 51.0 | 40.5 | 40.2 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Helm of the Unbreakable (278315) | 39.0 |  |  |  | 39.0 | 38.0 | 39.6 | 23.9 | 45.1 | 37.8 | 40.8 | top |  |
| 3 | Vanguard Greathelm (279490) | 39.8 |  |  |  | 39.8 | 37.0 | 40.0 | 28.7 | 42.9 | 40.0 | 40.0 | top |  |
| 4 | Judgement Crown (16955) | 36.0 |  |  |  | 36.0 | 34.6 | 36.1 | 27.1 | 37.0 | 38.0 | 37.8 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Helm of the Empty Vessel (278432) | 35.5 |  |  |  | 35.5 | 34.1 | 35.8 | 21.6 | 37.0 | 34.8 | 37.5 | top |  |
| 6 | Crown of the Crescent Hunt (278302) | 30.4 |  |  |  | 30.4 | 34.1 | 31.2 | 17.9 | 36.6 | 34.5 | 34.2 | top |  |
| 7 | Stalwart Helm (250599) | 26.6 |  |  |  | 26.6 | 36.5 | 27.0 | 23.2 | 26.1 | 26.4 | 26.6 | top, guide |  |
| 8 | Soulforge Faceguard (226989) | 33.0 |  |  | 1.7 | 34.8 | 31.1 | 35.0 | 23.4 | 36.0 | 35.1 | 35.3 | top, guide |  |
| 9 | Enriched Thorium Helm (250597) | 30.8 |  |  |  | 30.8 | 29.3 | 31.1 | 23.5 | 35.0 | 31.3 | 31.2 | top, guide |  |
| 10 | Mask of the Dreadmother (278936) | 26.2 |  |  |  | 26.2 | 24.7 | 26.7 | 16.6 | 34.2 | 27.9 | 27.4 | top |  |
| 11 | Helm of Awareness (18313) | 28.1 |  |  |  | 28.1 | 23.6 | 28.9 | 18.0 | 34.0 | 28.2 | 27.6 | top |  |
| 12 | Justice Crown (280930) | 31.9 |  |  | 0.8 | 32.7 | 30.4 | 32.9 | 23.9 | 32.6 | 33.6 | 33.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Enchanted Thorium Helm (12620) | 29.2 |  |  |  | 29.2 | 26.8 | 29.4 | 21.1 | 33.8 | 29.8 | 29.7 | top, guide |  |
| 14 | Roostkeeper's Visage (278273) | 27.1 |  |  |  | 27.1 | 26.6 | 27.6 | 14.9 | 33.4 | 25.4 | 27.2 | top |  |
| 15 | Howling Peak Helm (279515) | 26.9 |  |  |  | 26.9 | 24.2 | 27.4 | 15.1 | 33.2 | 31.4 | 31.2 | top |  |
| 16 | Crown of Vigilance (278451) | 30.9 |  |  |  | 30.9 | 27.9 | 31.3 | 20.6 | 31.5 | 32.8 | 33.0 | top |  |
| 17 | Greathelm of the Colossus (278258) | 31.0 |  |  |  | 31.0 | 32.8 | 31.2 | 24.1 | 28.6 | 30.1 | 30.4 | top |  |
| 18 | Lionheart Helm (12640) | 23.4 |  |  |  | 23.4 | 32.5 | 24.4 | 20.4 | 23.0 | 24.2 | 24.2 | top, guide |  |
| 19 | Thaloruun, Crown of the Wild King (278488) | 26.9 |  |  |  | 26.9 | 27.3 | 27.9 | 16.9 | 32.1 | 28.1 | 29.9 | top |  |
| 20 | The Black Helm (276071) | 28.2 |  |  |  | 28.2 | 25.8 | 28.4 | 20.4 | 32.0 | 28.6 | 28.6 | top, guide |  |
| 21 | Soulforge Greathelm (226976) | 29.0 |  |  | 1.7 | 30.7 | 28.6 | 31.1 | 22.8 | 30.7 | 31.8 | 31.9 | top |  |
| 22 | Helm of Valor (16731) | 30.1 |  |  | 1.1 | 31.3 | 27.8 | 31.4 | 23.4 | 31.1 | 31.7 | 31.8 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Justice Headpiece (280936) | 29.6 |  |  | 0.3 | 30.0 | 27.4 | 30.2 | 19.8 | 30.2 | 31.6 | 31.6 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Helm of the Executioner (22411) | 27.2 |  |  |  | 27.2 | 31.4 | 27.6 | 20.4 | 24.6 | 26.1 | 26.4 | top, guide |  |
| 25 | Exalted Helmet of the Monkey (14979, suffix 638) | 28.1 |  |  |  | 28.1 | 25.3 | 28.4 | 20.1 | 31.2 | 30.6 | 30.4 | top |  |
| 26 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 26.1 |  |  |  | 26.1 | 23.8 | 26.3 | 18.9 | 31.1 | 26.8 | 26.7 | top, guide |  |
| 27 | Hyperion Helm of the Monkey (10388, suffix 635) | 27.2 |  |  |  | 27.2 | 24.4 | 27.5 | 19.6 | 30.1 | 29.5 | 29.4 | top, guide |  |
| 28 | Lightforge Helm (16727) | 27.2 |  |  | 1.6 | 28.9 | 25.9 | 29.1 | 19.5 | 30.1 | 30.6 | 30.8 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Crown of the Blackmaw (278960) | 29.9 |  |  |  | 29.9 | 26.8 | 30.1 | 23.9 | 28.1 | 29.6 | 29.8 | top |  |
| 30 | Helm of Narv (2245) | 28.6 |  |  |  | 28.6 | 25.1 | 28.9 | 19.2 | 29.9 | 29.4 | 29.3 | top |  |
| 33 | Soulforge Crown (226981) | 25.6 |  |  | 1.7 | 27.3 | 25.6 | 27.8 | 19.2 | 28.1 | 29.4 | 29.1 | set partner |  |
| 37 | Beaststalker's Cap (16677) | 23.3 |  |  | 1.0 | 24.3 | 22.0 | 24.8 | 14.4 | 28.5 | 27.4 | 27.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Helm of the Murkwatch (278417) | 24.2 |  |  |  | 24.2 | 28.2 | 24.7 | 15.2 | 23.1 | 24.1 | 24.1 | top |  |
| 41 | Starsong Circlet (278457) | 21.4 |  |  |  | 21.4 | 28.2 | 21.9 | 13.0 | 19.4 | 20.1 | 20.1 | top |  |
| 43 | Mask of Festering Madness (278237) | 23.5 |  |  |  | 23.5 | 27.9 | 24.2 | 15.5 | 28.0 | 26.1 | 25.7 | top |  |
| 46 | Grand Crusader's Helm (18718) | 26.9 |  |  |  | 26.9 | 25.9 | 26.9 | 22.3 | 26.7 | 27.7 | 27.4 | top, guide |  |
| 67 | Blessed Plate Helm (250593) | 21.4 |  |  | 1.9 | 23.2 | 22.5 | 23.3 | 20.3 | 22.9 | 23.4 | 23.5 | top |  |
| 69 | Shadowcraft Cap (16707) | 19.0 |  |  | 0.8 | 19.9 | 18.4 | 20.2 | 12.3 | 23.3 | 22.1 | 21.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Imperial Plate Helm (12427) | 21.3 |  |  | 0.9 | 22.2 | 19.8 | 22.2 | 17.6 | 20.9 | 21.9 | 22.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 104 | Coif of Elements (16667) | 16.4 |  |  | 1.6 | 18.0 | 16.9 | 18.2 | 10.6 | 19.0 | 19.6 | 19.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Defias Enforcer's Mask (287019) | 16.0 |  |  |  | 16.0 | 15.3 | 16.2 | 8.1 | 15.7 | 13.6 | 15.7 | unvalued: set not in the sim |  |
| 148 | Dreadmist Mask (16698) | 10.5 |  |  | 1.6 | 12.2 | 11.4 | 12.3 | 5.3 | 12.8 | 13.1 | 13.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Cowl (16720) | 8.9 |  |  | 2.0 | 10.9 | 10.7 | 11.2 | 4.7 | 12.2 | 12.7 | 12.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Magister's Crown (16686) | 8.5 |  |  | 1.6 | 10.2 | 9.2 | 10.3 | 3.6 | 11.2 | 11.3 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Devout Crown (16693) | 8.2 |  |  | 1.6 | 9.9 | 9.2 | 10.1 | 3.0 | 10.9 | 11.3 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Twilight Cultist Cowl (20408) | 1.8 |  |  |  | 1.8 | 1.6 | 1.8 | 1.6 | 1.9 | 1.9 | 1.9 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (49 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 13.4 |  |  |  | 13.4 | 11.6 | 14.0 | 6.7 | 18.9 | 12.9 | 12.4 | top |  |
| 2 | Talisman of Evasion (13177) | 8.7 |  |  |  | 8.7 | 8.6 | 9.4 | 3.5 | 18.7 | 10.8 | 10.1 | top, guide |  |
| 3 | Hunter's Trophy (278980) | 10.3 |  |  |  | 10.3 | 17.1 | 10.8 | 5.7 | 11.2 | 10.6 | 10.5 | top |  |
| 4 | Locket of Forbidden Love (279498) | 13.8 |  |  |  | 13.8 | 14.4 | 14.5 | 6.6 | 16.9 | 13.6 | 15.4 | top | yes |
| 5 | Evil Eye Pendant (18381) | 7.8 |  |  |  | 7.8 | 8.7 | 8.2 | 4.0 | 16.6 | 10.9 | 10.5 | top |  |
| 6 | Great Bear's Mark (278323) | 12.8 |  |  |  | 12.8 | 13.4 | 13.2 | 5.0 | 16.5 | 11.2 | 13.1 | top, current |  |
| 7 | Amulet of the Darkmoon (19491) | 11.6 |  |  |  | 11.6 | 10.9 | 11.9 | 7.0 | 15.2 | 13.5 | 13.2 | top |  |
| 8 | Gorget of Remorse (278475) | 11.8 |  |  |  | 11.8 | 14.4 | 12.1 | 4.8 | 11.7 | 8.9 | 11.3 | top |  |
| 9 | Skywarden Pendant (278298) | 8.9 |  |  |  | 8.9 | 13.4 | 9.5 | 5.4 | 11.0 | 10.1 | 9.8 | top |  |
| 10 | Verek's Collar (11755) | 8.2 |  |  |  | 8.2 | 7.0 | 8.6 | 3.7 | 13.2 | 8.2 | 7.7 | top, guide |  |
| 11 | Horn of Ve'han (275736) | 7.2 |  |  |  | 7.2 | 13.2 | 7.7 | 3.6 | 9.2 | 6.7 | 6.6 | top, guide |  |
| 12 | Medallion of Grand Marshal Morris (13091) | 6.5 |  |  |  | 6.5 | 6.9 | 6.7 | 3.1 | 13.1 | 7.3 | 7.0 | top, guide |  |
| 13 | Onyxia Tooth Pendant (18404) | 8.6 |  |  |  | 8.6 | 12.9 | 9.2 | 5.7 | 8.9 | 8.8 | 8.7 | top |  |
| 14 | King's Covenant (278495) | 6.5 |  |  |  | 6.5 | 12.8 | 6.8 | 4.9 | 6.3 | 6.0 | 6.0 | top |  |
| 15 | Prismatic Pendant of Eluding (12048, suffix 1773) | 6.8 |  |  |  | 6.8 | 6.0 | 7.4 | 2.9 | 12.7 | 8.2 | 7.7 | top |  |
| 15 | Prismatic Pendant of the Beast (12048, suffix 990309) | 7.7 |  |  |  | 7.7 | 6.7 | 7.8 | 4.7 | 8.2 | 7.8 | 7.8 | top |  |
| 15 | Prismatic Pendant of the Monkey (12048, suffix 613) | 7.9 |  |  |  | 7.9 | 6.9 | 8.1 | 4.5 | 9.2 | 8.5 | 8.4 | top |  |
| 15 | Prismatic Pendant of the Monkey (12048, suffix 612) | 7.8 |  |  |  | 7.8 | 7.0 | 8.1 | 4.5 | 9.5 | 8.7 | 8.6 | top |  |
| 16 | Jungle Necklace of Eluding (12046, suffix 1769) | 6.5 |  |  |  | 6.5 | 5.7 | 7.0 | 2.6 | 12.1 | 7.8 | 7.2 | top |  |
| 17 | Scout's Medallion (19534) | 9.2 |  |  |  | 9.2 | 8.4 | 9.5 | 5.3 | 11.8 | 10.7 | 10.4 | top |  |
| 18 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 6.2 |  |  |  | 6.2 | 5.3 | 6.7 | 2.5 | 11.4 | 7.2 | 6.8 | top |  |
| 19 | Swamp Pendant of Eluding (12045, suffix 1766) | 6.2 |  |  |  | 6.2 | 5.3 | 6.7 | 2.5 | 11.4 | 7.2 | 6.8 | top |  |
| 20 | Arctic Pendant of Eluding (12044, suffix 1764) | 5.8 |  |  |  | 5.8 | 5.0 | 6.3 | 2.2 | 10.9 | 6.8 | 6.3 | top |  |
| 21 | Shockseed Amulet (278546) | 10.2 |  |  |  | 10.2 | 9.4 | 10.5 | 7.5 | 8.9 | 9.3 | 9.2 | top |  |
| 22 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 5.5 |  |  |  | 5.5 | 4.7 | 6.0 | 2.0 | 10.3 | 6.2 | 5.8 | top |  |
| 23 | Vermilion Necklace of the Monkey (12027, suffix 611) | 7.5 |  |  |  | 7.5 | 6.6 | 7.7 | 4.3 | 8.9 | 8.2 | 8.1 | top |  |
| 24 | Obsidian Pendant of Eluding (12035, suffix 1760) | 5.5 |  |  |  | 5.5 | 4.7 | 6.0 | 2.0 | 10.3 | 6.2 | 5.8 | top |  |
| 25 | Granite Necklace of Eluding (12036, suffix 1760) | 5.5 |  |  |  | 5.5 | 4.7 | 6.0 | 2.0 | 10.3 | 6.2 | 5.8 | top |  |
| 25 | Granite Necklace of the Defender (12036, suffix 990424) | 7.0 |  |  |  | 7.0 | 6.7 | 7.1 | 4.3 | 8.8 | 6.7 | 6.6 | top |  |
| 25 | Granite Necklace of the Monkey (12036, suffix 611) | 7.5 |  |  |  | 7.5 | 6.6 | 7.7 | 4.3 | 8.9 | 8.2 | 8.1 | top |  |
| 26 | Nacreous Shell Necklace (22403) | 5.7 |  |  |  | 5.7 | 10.2 | 6.0 | 2.7 | 5.0 | 5.2 | 5.2 | top, guide |  |
| 27 | Whisperchain Amulet (278453) | 9.9 |  |  |  | 9.9 | 9.6 | 10.2 | 8.4 | 9.1 | 9.6 | 9.2 | top |  |
| 28 | Star of Mystaria (12103) | 4.0 |  |  |  | 4.0 | 9.9 | 4.3 | 0.6 | 3.4 | 3.8 | 3.7 | top |  |
| 29 | Everstaring Abomination Eye (284097) | 6.0 |  |  |  | 6.0 | 9.9 | 6.2 | 3.0 | 4.4 | 5.0 | 5.0 | top |  |
| 33 | Artifact Seeker's Pendant (277202) | 9.2 |  |  |  | 9.2 | 8.1 | 9.3 | 5.7 | 9.7 | 9.3 | 9.2 | top |  |
| 34 | Pendant of Celerity (22340) | 4.6 |  |  |  | 4.6 | 9.6 | 5.0 | 2.5 | 6.5 | 5.6 | 5.5 | top |  |
| 35 | Scout's Medallion (19535) | 7.4 |  |  |  | 7.4 | 6.7 | 7.6 | 4.2 | 9.5 | 8.5 | 8.3 | top |  |
| 37 | Sunprism Pendant (20649) | 7.0 |  |  |  | 7.0 | 6.4 | 7.2 | 4.0 | 9.2 | 8.2 | 8.1 | top |  |
| 38 | Beads of Ogre Might (22150) | 4.7 |  |  |  | 4.7 | 9.1 | 4.9 | 2.9 | 3.4 | 3.7 | 3.7 | top |  |
| 39 | Woven Ivy Necklace (19159) | 7.7 |  |  |  | 7.7 | 6.9 | 7.8 | 4.7 | 8.8 | 8.2 | 8.1 | top |  |
| 40 | Orb of the Darkmoon (19426) | 8.3 |  |  |  | 8.3 | 8.4 | 8.4 | 6.1 | 7.5 | 7.6 | 7.5 | top, guide |  |
| 42 | Riptide Pendant (278933) | 7.4 |  |  |  | 7.4 | 6.9 | 7.7 | 5.9 | 6.3 | 6.8 | 6.8 | top |  |
| 43 | Eskhandar's Collar (18205) | 7.4 |  |  |  | 7.4 | 6.5 | 7.7 | 5.5 | 6.2 | 6.6 | 6.6 | top |  |
| 49 | Emberfury Talisman (12929) | 6.2 |  |  |  | 6.2 | 5.8 | 6.5 | 5.0 | 5.4 | 5.7 | 5.7 | top |  |
| 56 | Archlight Talisman (15856) | 5.7 |  |  |  | 5.7 | 5.2 | 5.7 | 2.8 | 5.5 | 5.5 | 5.5 | guide |  |
| 58 | Beads of Ogre Mojo (22149) | 5.5 |  |  |  | 5.5 | 5.2 | 5.5 | 2.5 | 5.5 | 5.5 | 5.5 | guide |  |
| 75 | Drakefire Amulet (16309) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 2.3 | 3.0 | 3.2 | 3.3 | guide |  |
| 80 | Lei of Lilies (1315) | 3.4 |  |  |  | 3.4 | 3.1 | 3.5 | 1.0 | 3.0 | 3.4 | 3.2 | unvalued: unmodelled use |  |
| 88 | Lady Alizabeth's Pendant (13002) | 2.5 |  |  |  | 2.5 | 2.5 | 2.6 | 0.5 | 2.4 | 2.8 | 2.5 | guide |  |

## shoulder (44 of 2199 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 36.5 |  |  |  | 36.5 | 36.4 | 37.1 | 23.5 | 45.7 | 37.9 | 40.0 | top, current | yes |
| 2 | Justice Pauldrons (280942) | 33.1 |  |  | 2.2 | 35.4 | 32.6 | 35.7 | 25.4 | 38.9 | 37.9 | 38.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Defiler's Plate Spaulders (20212) | 31.2 |  |  | 1.1 | 32.4 | 29.6 | 32.6 | 24.4 | 35.0 | 34.5 | 34.5 | top |  |
| 4 | Soulforge Pauldrons (226987) | 26.1 |  |  | 1.7 | 27.9 | 26.1 | 28.4 | 18.4 | 34.1 | 28.4 | 28.1 | top, guide |  |
| 5 | Justice Pauldrons (273918) | 28.9 |  |  | 2.2 | 31.1 | 28.7 | 31.3 | 22.4 | 34.0 | 33.2 | 33.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Drake Root Pauldrons (278394) | 31.0 |  |  |  | 31.0 | 28.4 | 31.2 | 23.6 | 33.8 | 33.4 | 33.3 | top |  |
| 7 | Defiler's Lamellar Spaulders (20184) | 29.4 |  |  |  | 29.4 | 26.9 | 29.7 | 20.6 | 33.1 | 32.5 | 32.4 | top |  |
| 8 | Stockade Pauldrons (14552) | 27.2 |  |  |  | 27.2 | 25.8 | 27.6 | 19.9 | 33.0 | 28.1 | 27.9 | top, guide |  |
| 9 | Pauldrons of Zin-Azshari (278526) | 30.2 |  |  |  | 30.2 | 29.8 | 30.5 | 19.8 | 32.0 | 29.9 | 32.1 | top |  |
| 10 | Justice Spaulders (280929) | 27.5 |  |  | 0.8 | 28.4 | 31.7 | 28.6 | 21.1 | 27.7 | 28.7 | 29.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Mantle of the Greatstag (278212) | 22.6 |  |  |  | 22.6 | 21.5 | 23.1 | 14.1 | 31.1 | 24.3 | 23.9 | top |  |
| 12 | Spaulders of Valor (16733) | 25.7 |  |  | 1.1 | 26.8 | 24.8 | 27.1 | 19.9 | 30.6 | 28.4 | 28.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Darkspear Epaulets (272106) | 24.9 |  |  |  | 24.9 | 23.4 | 25.6 | 17.7 | 30.6 | 28.7 | 28.4 | top |  |
| 14 | Darkspear Mantle (272107) | 29.4 |  |  |  | 29.4 | 26.4 | 29.6 | 23.2 | 27.4 | 28.9 | 29.0 | top |  |
| 15 | Darkspear Spaulders (272108) | 29.4 |  |  |  | 29.4 | 25.9 | 29.6 | 22.8 | 27.1 | 28.8 | 28.9 | top |  |
| 16 | Justice Epaulets (280935) | 27.3 |  |  | 0.3 | 27.6 | 25.6 | 28.1 | 20.1 | 27.6 | 28.9 | 29.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Defiler's Chain Pauldrons (20158) | 23.2 |  |  | 1.1 | 24.4 | 21.9 | 24.8 | 14.5 | 28.9 | 27.7 | 27.6 | top |  |
| 18 | Soulforge Spaulders (226969) | 24.8 |  |  | 1.7 | 26.5 | 26.0 | 26.8 | 16.9 | 28.3 | 26.3 | 28.4 | top, guide |  |
| 19 | Skullforged Pauldrons (278925) | 22.1 |  |  |  | 22.1 | 20.2 | 22.6 | 12.5 | 28.0 | 26.4 | 26.2 | top |  |
| 20 | Patient Terror Pauldrons (278425) | 26.8 |  |  |  | 26.8 | 24.0 | 27.1 | 19.1 | 26.5 | 27.8 | 27.9 | top |  |
| 21 | Bleak Eye Shoulderplates (280075) | 24.4 |  |  |  | 24.4 | 21.9 | 24.6 | 16.1 | 27.6 | 27.1 | 27.1 | top |  |
| 22 | Warder's Pauldrons (250578) | 21.1 |  |  |  | 21.1 | 20.5 | 21.4 | 15.3 | 27.6 | 22.4 | 22.1 | top, guide |  |
| 23 | Spaulders of the King's Hunt (278410) | 23.5 |  |  |  | 23.5 | 26.6 | 24.1 | 13.8 | 27.4 | 26.4 | 26.2 | top |  |
| 24 | Bile-etched Spaulders (18384) | 21.9 |  |  |  | 21.9 | 20.9 | 22.1 | 15.6 | 27.1 | 23.8 | 23.7 | guide |  |
| 25 | Justice Spaulders (273910) | 23.6 |  |  | 0.8 | 24.4 | 27.1 | 24.6 | 18.2 | 23.9 | 24.8 | 25.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 26 | Ebonsteel Spaulders (12557) | 25.6 |  |  |  | 25.6 | 23.1 | 25.8 | 19.5 | 26.8 | 27.0 | 27.1 | top, guide |  |
| 28 | Lightforge Spaulders (16729) | 22.9 |  |  | 1.6 | 24.6 | 26.6 | 24.9 | 17.4 | 24.9 | 25.5 | 25.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Mantle of Desire (278968) | 20.9 |  |  |  | 20.9 | 24.4 | 21.8 | 14.4 | 22.4 | 25.6 | 26.3 | top |  |
| 38 | Pauldrons of the Hollow God (278431) | 18.6 |  |  |  | 18.6 | 24.6 | 19.1 | 11.3 | 18.6 | 19.1 | 19.3 | top |  |
| 39 | Justice Epaulets (273914) | 23.1 |  |  | 0.3 | 23.4 | 21.6 | 23.8 | 17.1 | 23.4 | 24.6 | 24.6 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 44 | Soulforge Epaulets (226979) | 20.1 |  |  | 1.7 | 21.8 | 20.2 | 21.9 | 15.3 | 22.5 | 23.4 | 23.4 | set partner |  |
| 45 | Slamshot Shoulders (13166) | 22.9 |  |  |  | 22.9 | 22.4 | 23.0 | 17.2 | 20.9 | 22.1 | 22.3 | top, guide |  |
| 59 | Beaststalker's Mantle (16679) | 17.9 |  |  | 1.0 | 18.9 | 17.1 | 19.2 | 12.0 | 20.9 | 20.6 | 20.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Shadowcraft Spaulders (16708) | 15.1 |  |  | 0.8 | 15.9 | 15.9 | 16.4 | 10.5 | 20.4 | 18.6 | 18.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Blessed Plate Pauldrons (250586) | 16.7 |  |  | 1.9 | 18.6 | 17.7 | 18.6 | 16.0 | 18.2 | 18.7 | 18.8 | set partner |  |
| 95 | Stormshroud Shoulders (15058) | 13.9 |  |  | 0.8 | 14.8 | 12.6 | 15.4 | 9.7 | 17.2 | 14.4 | 14.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 96 | Imperial Plate Shoulders (12428) | 16.2 |  |  | 0.9 | 17.1 | 15.3 | 17.1 | 13.8 | 16.3 | 17.1 | 17.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 107 | Pauldrons of Elements (16669) | 13.7 |  |  | 1.6 | 15.3 | 13.4 | 15.5 | 8.9 | 15.5 | 16.2 | 16.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Spaulders (16718) | 8.4 |  |  | 2.0 | 10.4 | 9.8 | 10.6 | 5.3 | 11.2 | 11.5 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Dreadmist Mantle (16701) | 9.7 |  |  | 1.6 | 11.3 | 10.2 | 11.4 | 6.5 | 11.0 | 11.3 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Defias Enforcer's Shoulderpads (276741) | 10.3 |  |  |  | 10.3 | 9.1 | 10.4 | 7.8 | 9.1 | 9.6 | 9.7 | unvalued: set not in the sim |  |
| 180 | Magister's Mantle (16689) | 6.0 |  |  | 1.6 | 7.7 | 7.0 | 7.8 | 3.0 | 8.7 | 8.7 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Devout Mantle (16695) | 4.0 |  |  | 1.6 | 5.7 | 5.6 | 5.9 | 1.2 | 7.2 | 7.3 | 7.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Mantle (20406) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | 1.4 | 1.7 | 1.8 | 1.8 | unvalued: set not in the sim |  |

## back (40 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 14.6 |  |  |  | 14.6 | 16.6 | 15.1 | 4.7 | 21.4 | 13.1 | 16.2 | top |  |
| 2 | Shifting Cloak (18511) | 14.2 |  |  |  | 14.2 | 12.6 | 14.9 | 7.5 | 21.1 | 16.2 | 15.7 | top, guide |  |
| 3 | Omenfur Pelt (278962) | 13.1 |  |  |  | 13.1 | 18.5 | 13.7 | 7.7 | 15.8 | 14.5 | 14.3 | top |  |
| 4 | Regent's Veil (278550) | 13.1 |  |  |  | 13.1 | 16.4 | 13.3 | 7.8 | 13.3 | 11.8 | 11.8 | top |  |
| 5 | Phantom Commander Cloak (278259) | 9.9 |  |  |  | 9.9 | 10.0 | 10.2 | 6.2 | 15.5 | 13.2 | 12.8 | top |  |
| 6 | Astral Veil (278539) | 10.4 |  |  |  | 10.4 | 15.3 | 10.8 | 6.3 | 9.6 | 9.8 | 9.8 | top, current | yes |
| 7 | Cloak of the Unerring (278412) | 11.3 |  |  |  | 11.3 | 15.2 | 11.7 | 7.5 | 11.2 | 11.1 | 11.1 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 10.5 |  |  |  | 10.5 | 9.6 | 10.8 | 6.3 | 13.4 | 12.2 | 12.0 | top |  |
| 9 | Redoubt Cloak (18495) | 9.8 |  |  |  | 9.8 | 9.1 | 10.0 | 5.6 | 13.4 | 9.8 | 9.7 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 11.2 |  |  |  | 11.2 | 10.2 | 11.4 | 5.7 | 13.4 | 12.7 | 12.6 | top |  |
| 11 | Decayer's Drape (278270) | 9.2 |  |  |  | 9.2 | 13.3 | 9.6 | 6.0 | 8.1 | 8.3 | 8.2 | top |  |
| 12 | Stalwart Cloak (272415) | 10.0 |  |  |  | 10.0 | 13.2 | 10.2 | 6.6 | 8.2 | 8.9 | 9.0 | top, guide |  |
| 13 | Eskhandar's Pelt (18204) | 8.9 |  |  |  | 8.9 | 12.9 | 9.3 | 6.5 | 7.3 | 8.0 | 8.0 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 11.6 |  |  |  | 11.6 | 10.2 | 11.7 | 7.7 | 12.2 | 11.8 | 11.8 | top |  |
| 15 | Blisterbane Wrap (12552) | 8.3 |  |  |  | 8.3 | 8.3 | 8.6 | 5.8 | 12.0 | 10.7 | 10.3 | top |  |
| 16 | Cloak of Warding (18413) | 7.5 |  |  |  | 7.5 | 7.5 | 7.6 | 5.6 | 11.4 | 8.7 | 8.5 | top |  |
| 17 | Predator's Shroud (287044) | 10.3 |  |  |  | 10.3 | 9.1 | 10.5 | 6.5 | 11.1 | 10.7 | 10.6 | top |  |
| 18 | Cape of the Black Baron (13340) | 7.2 |  |  |  | 7.2 | 7.3 | 7.5 | 4.8 | 10.9 | 9.3 | 9.2 | top |  |
| 19 | Arcanoweave Cloak (272411) | 5.5 |  |  |  | 5.5 | 10.8 | 5.8 | 3.5 | 5.7 | 5.5 | 5.6 | top, guide |  |
| 20 | Howler's Furs (272414) | 6.5 |  |  |  | 6.5 | 10.8 | 6.8 | 4.4 | 5.2 | 5.5 | 5.6 | top |  |
| 21 | The Emperor's New Cape (11930) | 10.4 |  |  |  | 10.4 | 8.8 | 10.6 | 6.3 | 10.7 | 10.4 | 10.4 | top |  |
| 22 | Cloak of Wild Majesty (280205) | 6.5 |  |  |  | 6.5 | 9.9 | 7.5 | 0.1 | 6.6 | 9.7 | 10.2 | top |  |
| 23 | Dark Phantom Cape (13122) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | 3.4 | 10.1 | 8.6 | 8.3 | top |  |
| 24 | Drape of the Black Thorn (278215) | 9.8 |  |  |  | 9.8 | 8.7 | 10.1 | 7.4 | 8.4 | 8.9 | 8.9 | top |  |
| 25 | Master's Cloak of Agility (10249, suffix 267) | 6.3 |  |  |  | 6.3 | 6.4 | 6.6 | 4.0 | 10.1 | 8.6 | 8.3 | top |  |
| 25 | Master's Cloak of the Monkey (10249, suffix 611) | 8.6 |  |  |  | 8.6 | 7.6 | 8.8 | 5.2 | 10.1 | 9.3 | 9.2 | top |  |
| 26 | Adventurer's Cape of Agility (10258, suffix 267) | 6.3 |  |  |  | 6.3 | 6.4 | 6.6 | 4.0 | 10.1 | 8.6 | 8.3 | top |  |
| 27 | Masterwork Cape of Agility (10267, suffix 267) | 6.3 |  |  |  | 6.3 | 6.4 | 6.6 | 4.0 | 10.1 | 8.6 | 8.3 | top |  |
| 27 | Masterwork Cape of the Monkey (10267, suffix 611) | 8.6 |  |  |  | 8.6 | 7.6 | 8.8 | 5.2 | 10.1 | 9.3 | 9.2 | top |  |
| 28 | Supreme Cape of Agility (15437, suffix 267) | 6.3 |  |  |  | 6.3 | 6.4 | 6.6 | 4.0 | 10.1 | 8.6 | 8.3 | top |  |
| 28 | Supreme Cape of the Monkey (15437, suffix 611) | 8.6 |  |  |  | 8.6 | 7.6 | 8.8 | 5.2 | 10.1 | 9.3 | 9.2 | top |  |
| 32 | Sapphiron Drape (17078) | 9.8 |  |  |  | 9.8 | 9.3 | 10.0 | 6.5 | 9.6 | 9.7 | 9.7 | top |  |
| 34 | Fel Cape (279269) | 9.7 |  |  |  | 9.7 | 8.2 | 9.9 | 6.8 | 8.1 | 8.8 | 8.8 | top, guide |  |
| 35 | Bloodmoon Cloak (12967) | 9.3 |  |  |  | 9.3 | 7.8 | 9.4 | 5.7 | 9.8 | 8.5 | 8.5 | top, guide |  |
| 44 | Pale Moon Cloak (18734) | 8.5 |  |  |  | 8.5 | 9.3 | 8.6 | 6.8 | 7.6 | 8.1 | 7.9 | top |  |
| 45 | Cloak of the Tidemistress (276737) | 8.3 |  |  |  | 8.3 | 9.3 | 8.4 | 5.5 | 6.8 | 7.4 | 7.5 | top, guide |  |
| 53 | Chromatic Cloak (18509) | 8.8 |  |  |  | 8.8 | 8.4 | 9.0 | 7.8 | 8.4 | 8.9 | 8.7 | top |  |
| 56 | Regal Direhorn Drape (280045) | 8.6 |  |  |  | 8.6 | 8.0 | 8.6 | 6.6 | 7.5 | 7.7 | 7.7 | top, guide |  |
| 57 | Phantasmal Cloak (18689) | 8.6 |  |  |  | 8.6 | 7.5 | 8.6 | 6.3 | 7.5 | 8.0 | 8.0 | top |  |
| 59 | Frostwolf Advisor's Cloak (19085) | 8.3 |  |  |  | 8.3 | 7.7 | 8.3 | 6.3 | 7.2 | 7.4 | 7.5 | top |  |

## chest (49 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 43.3 |  |  | 2.2 | 45.5 | 43.1 | 46.5 | 29.1 | 57.2 | 45.6 | 45.2 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Warden's Resolve (278979) | 46.6 |  |  |  | 46.6 | 42.8 | 46.9 | 35.6 | 51.4 | 50.8 | 51.0 | top | yes |
| 3 | Convergence Plate (278500) | 44.2 |  |  |  | 44.2 | 42.6 | 44.5 | 29.8 | 45.8 | 43.7 | 46.4 | top |  |
| 4 | Soulforge Chestguards (226992) | 39.9 |  |  | 1.7 | 41.5 | 39.7 | 42.0 | 25.2 | 46.1 | 41.3 | 43.9 | top, guide |  |
| 5 | Justice Breastplate (280928) | 42.6 |  |  | 0.8 | 43.5 | 42.3 | 43.9 | 27.3 | 45.6 | 42.5 | 46.0 | top, current: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 40.0 |  |  |  | 40.0 | 36.9 | 40.4 | 29.2 | 46.0 | 42.5 | 42.4 | top, guide |  |
| 7 | Ironoak Breastplate (278207) | 40.5 |  |  |  | 40.5 | 36.7 | 40.8 | 29.1 | 45.5 | 41.0 | 41.0 | top |  |
| 8 | Deathbone Chestplate (14624) | 30.7 |  |  | 1.6 | 32.4 | 31.2 | 32.9 | 21.9 | 44.6 | 35.8 | 35.4 | top, guide |  |
| 9 | Warrior's Embrace (10845) | 32.1 |  |  |  | 32.1 | 29.1 | 33.0 | 21.0 | 44.0 | 34.5 | 33.8 | top |  |
| 10 | Warplate of Burden (278452) | 36.1 |  |  |  | 36.1 | 35.2 | 36.8 | 29.9 | 42.2 | 41.0 | 40.9 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 35.6 |  |  |  | 35.6 | 33.0 | 35.9 | 26.8 | 41.6 | 37.3 | 37.2 | top, guide |  |
| 12 | Kromcrush's Chestplate (18503) | 33.1 |  |  |  | 33.1 | 31.2 | 33.4 | 25.4 | 39.6 | 35.1 | 35.0 | top |  |
| 13 | Cuirass of the Broken Oath (278275) | 33.5 |  |  |  | 33.5 | 30.7 | 34.4 | 21.5 | 39.5 | 38.1 | 37.9 | top |  |
| 14 | Enriched Thorium Breastplate (250595) | 34.2 |  |  |  | 34.2 | 31.9 | 34.5 | 25.6 | 38.9 | 35.0 | 34.9 | top, guide |  |
| 15 | Dynastic Breastplate (279486) | 35.6 |  |  |  | 35.6 | 38.9 | 36.2 | 28.6 | 33.5 | 35.4 | 35.5 | top |  |
| 16 | Justice Tunic (280934) | 36.4 |  |  | 0.3 | 36.7 | 33.2 | 37.1 | 26.6 | 36.6 | 38.2 | 38.5 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Enchanted Thorium Breastplate (12618) | 33.3 |  |  |  | 33.3 | 30.5 | 33.5 | 24.5 | 37.9 | 34.1 | 34.0 | top, guide |  |
| 18 | Ursa's Embrace (21322) | 25.2 |  |  |  | 25.2 | 25.1 | 25.8 | 18.4 | 37.2 | 30.2 | 29.8 | top |  |
| 19 | Dreambound Husk (278429) | 26.4 |  |  |  | 26.4 | 25.9 | 26.9 | 17.6 | 36.4 | 28.8 | 28.3 | top |  |
| 20 | Soulforge Breastplate (226973) | 33.1 |  |  | 1.7 | 34.8 | 32.5 | 35.1 | 26.9 | 34.9 | 36.0 | 36.2 | top |  |
| 21 | Scarletfang Vest (278935) | 25.1 |  |  |  | 25.1 | 36.1 | 26.4 | 12.8 | 35.4 | 28.9 | 30.7 | top |  |
| 22 | Aerieguard Breastplate (278296) | 32.8 |  |  |  | 32.8 | 30.1 | 33.0 | 21.4 | 34.4 | 35.6 | 35.7 | top |  |
| 23 | Breastplate of Valor (16730) | 32.5 |  |  | 1.1 | 33.6 | 30.6 | 33.9 | 25.0 | 34.7 | 35.4 | 35.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Hyperion Armor of the Monkey (10384, suffix 638) | 31.6 |  |  |  | 31.6 | 28.4 | 31.9 | 23.1 | 34.9 | 34.3 | 34.2 | top |  |
| 25 | Exalted Harness of Agility (14975, suffix 371) | 27.6 |  |  |  | 27.6 | 26.3 | 28.0 | 20.8 | 35.2 | 33.0 | 32.7 | top |  |
| 25 | Exalted Harness of the Defender (14975, suffix 990600) | 30.8 |  |  |  | 30.8 | 28.6 | 31.0 | 23.1 | 35.1 | 31.6 | 31.6 | top |  |
| 25 | Exalted Harness of the Monkey (14975, suffix 638) | 31.6 |  |  |  | 31.6 | 28.4 | 31.9 | 23.1 | 34.9 | 34.3 | 34.2 | top |  |
| 26 | General's Ceremonial Plate (12970) | 34.1 |  |  |  | 34.1 | 29.4 | 34.1 | 26.0 | 31.9 | 33.8 | 34.0 | top |  |
| 28 | Soulforge Embrace (226984) | 30.4 |  |  | 1.7 | 32.1 | 29.2 | 32.2 | 22.4 | 32.1 | 33.6 | 33.5 | set partner |  |
| 33 | Tunic of the Restless (278449) | 27.5 |  |  |  | 27.5 | 32.1 | 28.3 | 18.4 | 33.0 | 30.9 | 30.4 | top |  |
| 36 | Lightforge Breastplate (16726) | 28.9 |  |  | 1.6 | 30.6 | 27.6 | 30.9 | 21.8 | 30.4 | 32.0 | 32.0 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Carapace of Anub'shiah (11678) | 30.6 |  |  |  | 30.6 | 27.6 | 30.8 | 23.3 | 31.8 | 32.0 | 32.0 | top |  |
| 38 | Ritualforged Breastplate (280210) | 29.0 |  |  |  | 29.0 | 31.9 | 29.3 | 20.8 | 27.7 | 28.6 | 28.8 | top |  |
| 40 | Blightbark Hauberk (278251) | 24.6 |  |  |  | 24.6 | 31.4 | 25.2 | 16.6 | 24.1 | 25.1 | 24.9 | top |  |
| 42 | Beaststalker's Tunic (16674) | 24.9 |  |  | 1.0 | 25.9 | 23.9 | 26.3 | 16.3 | 30.8 | 29.6 | 29.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Energized Chestplate (18312) | 29.6 |  |  |  | 29.6 | 26.9 | 29.8 | 22.1 | 29.0 | 30.1 | 30.3 | guide |  |
| 47 | Silithid Queen's Husk (286590) | 29.9 |  |  |  | 29.9 | 26.4 | 30.1 | 23.6 | 28.1 | 29.7 | 29.8 | top |  |
| 72 | Blessed Plate Chest (250594) | 23.9 |  |  | 1.9 | 25.9 | 24.5 | 25.9 | 22.3 | 25.6 | 26.3 | 26.4 | set partner |  |
| 78 | Shadowcraft Tunic (16721) | 19.6 |  |  | 0.8 | 20.5 | 23.4 | 21.1 | 12.6 | 25.8 | 23.9 | 23.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Imperial Plate Chest (12422) | 24.6 |  |  | 0.9 | 25.4 | 22.8 | 25.4 | 20.4 | 24.2 | 25.4 | 25.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 99 | Vest of Elements (16666) | 20.6 |  |  | 1.6 | 22.2 | 20.6 | 22.4 | 15.1 | 22.6 | 23.1 | 23.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Defias Enforcer's Chest (287020) | 17.8 |  |  |  | 17.8 | 16.8 | 18.1 | 12.1 | 22.1 | 20.4 | 20.1 | unvalued: set not in the sim |  |
| 157 | Stormshroud Armor (15056) | 12.0 |  |  | 0.8 | 12.8 | 11.9 | 13.8 | 9.8 | 16.7 | 13.7 | 13.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 169 | Dragonscale Breastplate (8367) | 15.2 |  |  |  | 15.2 | 13.9 | 15.2 | 13.0 | 14.8 | 15.3 | 15.3 | unvalued: unmodelled use |  |
| 183 | Wildheart Vest (16706) | 10.3 |  |  | 2.0 | 12.3 | 11.6 | 12.6 | 5.5 | 13.4 | 14.1 | 13.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Dreadmist Robe (16700) | 10.7 |  |  | 1.6 | 12.3 | 10.2 | 12.5 | 4.2 | 12.2 | 13.0 | 12.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Robe (16690) | 8.8 |  |  | 1.6 | 10.4 | 9.7 | 10.6 | 3.5 | 11.4 | 11.8 | 11.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Magister's Robes (16688) | 8.4 |  |  | 1.6 | 10.1 | 9.6 | 10.3 | 3.6 | 11.5 | 11.7 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 297 | Twilight Cultist Robe (20407) | 2.1 |  |  |  | 2.1 | 2.0 | 2.1 | 1.9 | 2.2 | 2.4 | 2.4 | unvalued: set not in the sim |  |

## wrist (44 of 1970 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 23.9 |  |  |  | 23.9 | 27.1 | 24.2 | 17.9 | 25.7 | 23.6 | 23.5 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 22.6 |  |  |  | 22.6 | 20.6 | 22.8 | 14.9 | 26.6 | 23.1 | 22.9 | top |  |
| 3 | Bracers of Borrowed Power (280211) | 21.9 |  |  |  | 21.9 | 20.6 | 22.1 | 15.8 | 23.9 | 23.4 | 23.4 | top |  |
| 4 | Kindred Bands (278499) | 18.6 |  |  |  | 18.6 | 21.9 | 19.1 | 10.6 | 22.4 | 21.1 | 21.0 | top |  |
| 5 | Nightwarden Bindings (278977) | 14.9 |  |  |  | 14.9 | 21.2 | 15.6 | 9.1 | 17.8 | 16.5 | 16.3 | top |  |
| 6 | Soulforge Wristguards (226985) | 17.1 |  |  | 1.7 | 18.8 | 17.1 | 18.9 | 13.1 | 20.2 | 19.1 | 19.2 | top, guide |  |
| 7 | Warder's Wristguards (250583) | 15.2 |  |  |  | 15.2 | 14.8 | 15.4 | 10.7 | 20.2 | 15.9 | 15.8 | top, guide |  |
| 8 | Astral Bindings (278300) | 15.8 |  |  |  | 15.8 | 16.0 | 16.2 | 7.5 | 20.0 | 14.6 | 16.3 | top |  |
| 9 | Sentinel's Wristguards (250582) | 14.4 |  |  |  | 14.4 | 13.8 | 14.6 | 9.9 | 19.4 | 15.2 | 15.1 | top |  |
| 10 | Berserker Bracers (19578) | 18.1 |  |  |  | 18.1 | 16.6 | 18.2 | 13.8 | 19.1 | 19.1 | 19.1 | top |  |
| 11 | Bearclaw Bracers (278322) | 18.6 |  |  |  | 18.6 | 16.8 | 18.9 | 14.9 | 17.4 | 18.4 | 18.5 | top |  |
| 12 | Deepwell Armguards (278657) | 14.8 |  |  |  | 14.8 | 16.9 | 15.7 | 7.3 | 14.6 | 17.9 | 18.7 | top |  |
| 13 | Iron-Wrought Cuffs (287023) | 12.7 |  |  |  | 12.7 | 12.6 | 12.9 | 8.3 | 18.4 | 14.2 | 13.8 | top, guide |  |
| 14 | Scarlet Forgemaster's Bindings (284091) | 16.5 |  |  |  | 16.5 | 14.8 | 16.7 | 11.8 | 18.3 | 17.9 | 17.9 | top |  |
| 15 | Vigorsteel Vambraces (13951) | 17.6 |  |  |  | 17.6 | 16.8 | 17.8 | 12.3 | 17.6 | 17.8 | 17.9 | top, guide |  |
| 16 | Bracers of Valor (16735) | 15.3 |  |  | 1.1 | 16.4 | 14.9 | 16.5 | 12.1 | 17.5 | 16.8 | 16.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Sky-Shorn Bracers (278473) | 13.1 |  |  |  | 13.1 | 12.2 | 13.4 | 7.2 | 17.3 | 16.1 | 16.0 | top |  |
| 18 | Bracers of Royal Authority (278549) | 16.2 |  |  |  | 16.2 | 17.2 | 16.2 | 12.9 | 15.2 | 15.9 | 16.0 | top |  |
| 19 | Soulforge Bracers (226970) | 15.1 |  |  | 1.7 | 16.8 | 15.5 | 16.8 | 12.6 | 16.6 | 17.1 | 17.2 | top, guide |  |
| 20 | Stillwind's Bindings (278502) | 13.4 |  |  |  | 13.4 | 17.1 | 13.9 | 8.3 | 15.6 | 14.6 | 14.4 | top |  |
| 21 | Forest Stalker's Bracers (19587) | 13.3 |  |  |  | 13.3 | 12.7 | 13.6 | 8.8 | 17.1 | 15.6 | 15.3 | top |  |
| 22 | Dawnbloom Bracers (278545) | 15.7 |  |  |  | 15.7 | 13.8 | 15.8 | 9.8 | 15.9 | 16.6 | 16.7 | top |  |
| 23 | Lightforge Bracers (16722) | 13.9 |  |  | 1.6 | 15.6 | 14.2 | 15.7 | 11.1 | 16.5 | 16.6 | 16.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Beaststalker's Bindings (16681) | 12.7 |  |  | 1.0 | 13.7 | 12.6 | 13.8 | 9.4 | 16.6 | 15.5 | 15.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Emberplate Armguards of the Monkey (11767, suffix 611) | 14.8 |  |  |  | 14.8 | 13.3 | 15.1 | 10.7 | 16.5 | 16.1 | 16.1 | top |  |
| 26 | Berserker Bracers (19580) | 15.4 |  |  |  | 15.4 | 14.2 | 15.5 | 11.8 | 16.4 | 16.2 | 16.2 | top |  |
| 27 | Gargantuan Wristguards (280010) | 13.8 |  |  |  | 13.8 | 16.4 | 14.1 | 10.2 | 12.8 | 13.6 | 13.6 | top, guide |  |
| 28 | Spike Crested Bracers (280061) | 13.4 |  |  |  | 13.4 | 16.3 | 13.6 | 10.1 | 12.1 | 12.8 | 12.9 | top, guide |  |
| 29 | Fel Hardened Bracers (18754) | 15.0 |  |  |  | 15.0 | 13.7 | 15.1 | 11.2 | 16.2 | 15.1 | 15.1 | top |  |
| 34 | Vambraces of Echoing Stone (279494) | 15.4 |  |  |  | 15.4 | 15.2 | 15.8 | 12.3 | 15.3 | 15.7 | 15.6 | top |  |
| 35 | Black Steel Bindings (22205) | 14.8 |  |  |  | 14.8 | 13.4 | 14.8 | 11.0 | 15.7 | 15.6 | 15.6 | top, guide |  |
| 37 | Battleborn Armbraces (12936) | 10.8 |  |  |  | 10.8 | 15.4 | 11.2 | 8.8 | 10.8 | 11.6 | 11.4 | top |  |
| 39 | Soulforge Bindings (226977) | 12.3 |  |  | 1.7 | 14.1 | 13.2 | 14.2 | 9.7 | 14.7 | 15.2 | 15.1 | set partner |  |
| 51 | Shadowcraft Bracers (16710) | 10.1 |  |  | 0.8 | 10.9 | 10.2 | 11.2 | 7.2 | 13.9 | 12.7 | 12.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Blackmist Armguards (12966) | 9.8 |  |  |  | 9.8 | 13.7 | 10.1 | 7.2 | 8.3 | 9.0 | 8.9 | guide |  |
| 55 | Vambraces of the Sadist (13400) | 13.4 |  |  |  | 13.4 | 12.3 | 13.7 | 11.2 | 12.9 | 13.6 | 13.7 | top |  |
| 72 | Blessed Plate Bracers (250590) | 10.9 |  |  | 1.9 | 12.8 | 12.0 | 12.8 | 10.9 | 12.4 | 12.8 | 12.8 | top, guide |  |
| 73 | Gordok Bracers of Power (18533) | 12.4 |  |  |  | 12.4 | 11.4 | 12.4 | 10.2 | 12.0 | 12.6 | 12.6 | guide |  |
| 94 | Imperial Plate Bracers (12425) | 10.4 |  |  | 0.9 | 11.2 | 10.1 | 11.2 | 9.1 | 10.7 | 11.2 | 11.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 110 | Bindings of Elements (16671) | 8.0 |  |  | 1.6 | 9.6 | 10.6 | 9.8 | 6.0 | 9.8 | 10.2 | 10.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Dreadmist Bracers (16703) | 5.9 |  |  | 1.6 | 7.5 | 6.8 | 7.7 | 3.8 | 7.5 | 7.8 | 7.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Devout Bracers (16697) | 4.2 |  |  | 1.6 | 5.9 | 5.7 | 6.0 | 2.9 | 6.2 | 6.5 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Wildheart Bracers (16714) | 3.2 |  |  | 2.0 | 5.2 | 5.2 | 5.3 | 2.7 | 6.3 | 6.3 | 6.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Magister's Bindings (16683) | 3.5 |  |  | 1.6 | 5.2 | 4.5 | 5.3 | 1.3 | 5.8 | 6.0 | 5.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 2331 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Suffocating Gauntlets (278418) | 28.6 |  |  |  | 28.6 | 27.1 | 29.2 | 18.1 | 37.8 | 27.3 | 26.8 | top |  |
| 2 | Justice Handguards (280938) | 28.7 |  |  | 2.2 | 30.9 | 29.2 | 31.2 | 21.9 | 34.6 | 31.9 | 32.0 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Talons of the Iron Raven (279503) | 23.6 |  |  |  | 23.6 | 26.1 | 24.4 | 9.8 | 33.5 | 23.1 | 26.9 | top |  |
| 4 | Heavy Thorium Gauntlets (279264) | 24.9 |  |  |  | 24.9 | 24.2 | 25.2 | 18.2 | 32.8 | 26.6 | 26.3 | top, guide |  |
| 5 | Soulforge Handguards (226990) | 24.4 |  |  | 1.7 | 26.1 | 24.6 | 26.4 | 16.9 | 32.0 | 27.6 | 27.4 | top, guide |  |
| 6 | Force Imbued Gauntlets (18383) | 21.4 | 5.3 |  |  | 26.7 | 25.1 | 26.9 | 21.1 | 30.9 | 27.8 | 27.7 | top, guide |  |
| 7 | Huntmaster's Gauntlets (278277) | 29.0 |  |  |  | 29.0 | 28.6 | 29.3 | 18.1 | 30.4 | 28.2 | 30.6 | top |  |
| 8 | Justice Gauntlets (280925) | 26.2 |  |  | 0.8 | 27.1 | 30.4 | 27.4 | 19.7 | 26.0 | 26.9 | 27.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 9 | Justice Handguards (273917) | 24.9 |  |  | 2.2 | 27.2 | 25.6 | 27.4 | 19.4 | 30.2 | 28.0 | 28.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 10 | Warder's Gloves (250553) | 22.7 |  |  |  | 22.7 | 22.0 | 23.0 | 16.2 | 29.6 | 23.8 | 23.6 | top, guide |  |
| 11 | Deathbone Gauntlets (14622) | 20.6 |  |  | 1.6 | 22.2 | 21.1 | 22.6 | 14.6 | 29.4 | 24.2 | 24.1 | top, guide |  |
| 12 | Great-Horn Gauntlets (278537) | 25.0 |  |  |  | 25.0 | 28.4 | 25.5 | 20.1 | 23.4 | 24.7 | 24.8 | top |  |
| 13 | Sentinel's Gloves (250552) | 21.4 |  |  |  | 21.4 | 20.4 | 21.7 | 15.0 | 28.2 | 22.6 | 22.4 | top, guide |  |
| 14 | Chillhowl's Dominion (279493) | 24.1 |  |  |  | 24.1 | 22.9 | 24.2 | 18.9 | 27.8 | 25.2 | 25.1 | top |  |
| 15 | Stonegrip Gauntlets (13072) | 21.1 |  |  |  | 21.1 | 20.1 | 21.4 | 15.2 | 27.4 | 22.4 | 22.2 | top, guide |  |
| 16 | Stronghold Gauntlets (12639) | 25.2 |  |  |  | 25.2 | 22.6 | 25.6 | 17.6 | 27.1 | 25.8 | 25.6 | top, guide |  |
| 17 | Raider Gauntlets (272095) | 25.4 |  |  |  | 25.4 | 23.4 | 25.6 | 19.4 | 26.9 | 26.8 | 26.7 | top |  |
| 18 | Longwatch Handguards (278205) | 18.9 |  |  |  | 18.9 | 18.4 | 19.6 | 11.8 | 26.6 | 24.2 | 23.9 | top |  |
| 19 | Mourning Handguards (279257) | 22.1 |  |  |  | 22.1 | 19.8 | 22.5 | 12.7 | 26.5 | 25.2 | 25.1 | top |  |
| 20 | Justice Gauntlets (273909) | 22.6 |  |  | 0.8 | 23.4 | 26.1 | 23.8 | 17.1 | 22.6 | 23.4 | 23.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 21 | Gloves of Bitter Service (278464) | 19.1 |  |  |  | 19.1 | 25.3 | 19.8 | 10.1 | 25.9 | 18.4 | 19.8 | top |  |
| 22 | Legionmaster's Handgrips (278988) | 20.9 |  |  |  | 20.9 | 25.5 | 21.4 | 16.2 | 19.4 | 20.1 | 20.0 | top |  |
| 23 | Venomclasp Gauntlets (278938) | 25.1 |  |  |  | 25.1 | 22.8 | 25.4 | 20.2 | 23.7 | 24.9 | 25.0 | top |  |
| 24 | Boneclenched Gauntlets (14525) | 21.4 |  |  |  | 21.4 | 20.1 | 21.6 | 15.9 | 25.4 | 22.1 | 22.1 | top |  |
| 25 | Songwood Grasps (278941) | 12.9 |  |  |  | 12.9 | 25.3 | 14.3 | 5.0 | 11.8 | 15.0 | 15.7 | top |  |
| 26 | Thunderwake Handguards (278510) | 20.1 |  |  |  | 20.1 | 25.1 | 20.4 | 13.6 | 18.4 | 19.1 | 19.2 | top |  |
| 29 | Justice Gloves (280931) | 22.9 |  |  | 0.3 | 23.2 | 20.7 | 23.4 | 14.8 | 23.6 | 24.4 | 24.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 30 | Storm Gauntlets (12632) | 13.5 | 5.8 |  |  | 19.4 | 23.7 | 19.6 | 16.7 | 18.3 | 18.7 | 18.8 | top |  |
| 34 | Octofinger Gauntlets (280086) | 21.5 |  |  |  | 21.5 | 22.1 | 22.1 | 14.2 | 23.4 | 20.9 | 20.7 | top |  |
| 35 | Gauntlets of Valor (16737) | 18.6 |  |  | 1.1 | 19.8 | 19.0 | 19.9 | 14.9 | 23.1 | 21.2 | 21.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Raider Gauntlets (272096) | 21.6 |  |  |  | 21.6 | 19.9 | 21.7 | 16.6 | 23.1 | 22.9 | 22.8 | top |  |
| 42 | Soulforge Gauntlets (226975) | 19.6 |  |  | 1.7 | 21.4 | 20.0 | 21.6 | 16.8 | 21.4 | 22.1 | 22.2 | top, guide |  |
| 46 | Justice Gloves (273913) | 19.7 |  |  | 0.3 | 20.1 | 17.9 | 20.1 | 12.8 | 20.3 | 21.1 | 21.3 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 54 | Reiver Claws (13162) | 20.1 |  |  |  | 20.1 | 18.1 | 20.3 | 16.1 | 18.9 | 20.1 | 20.1 | top |  |
| 62 | Beaststalker's Gloves (16676) | 14.8 |  |  | 1.0 | 15.8 | 14.8 | 16.1 | 9.1 | 19.4 | 18.6 | 18.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Soulforge Fists (226982) | 16.0 |  |  | 1.7 | 17.8 | 16.9 | 17.9 | 12.0 | 18.6 | 19.4 | 19.2 | set partner |  |
| 75 | Blessed Plate Gauntlet (250588) | 16.3 |  |  | 1.9 | 18.2 | 16.6 | 18.2 | 14.8 | 17.2 | 17.9 | 17.9 | set partner |  |
| 78 | Lightforge Gauntlets (16724) | 15.2 |  |  | 1.6 | 16.9 | 16.0 | 17.0 | 12.6 | 17.3 | 18.1 | 18.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Imperial Plate Gauntlets (250589) | 15.4 |  |  | 0.9 | 16.4 | 14.6 | 16.4 | 13.1 | 15.4 | 16.2 | 16.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 102 | Shadowcraft Gloves (16712) | 12.2 |  |  | 0.8 | 13.1 | 12.7 | 13.4 | 8.4 | 16.0 | 15.1 | 14.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Gauntlets of Elements (16672) | 9.3 |  |  | 1.6 | 11.0 | 15.3 | 11.3 | 6.7 | 11.7 | 12.2 | 12.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Wraps (16705) | 7.2 |  |  | 1.6 | 8.9 | 13.0 | 9.2 | 3.9 | 8.3 | 9.0 | 8.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Stormshroud Gloves (21278) | 6.0 |  |  | 0.8 | 6.8 | 11.7 | 7.3 | 6.0 | 6.5 | 6.9 | 6.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 204 | Magister's Gloves (16684) | 5.6 |  |  | 1.6 | 7.2 | 7.2 | 7.5 | 3.0 | 8.1 | 8.3 | 8.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Devout Gloves (16692) | 5.0 |  |  | 1.6 | 6.7 | 6.7 | 6.8 | 2.9 | 7.3 | 7.7 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Wildheart Gloves (16717) | 3.0 |  |  | 2.0 | 5.0 | 5.8 | 5.2 | 2.2 | 6.6 | 6.8 | 6.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 2164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 23.6 |  |  |  | 23.6 | 23.6 | 24.4 | 14.2 | 37.4 | 28.1 | 27.5 | top |  |
| 2 | Primeval Beast Girdle (278393) | 29.2 |  |  |  | 29.2 | 28.4 | 29.6 | 21.1 | 34.6 | 30.4 | 30.2 | top |  |
| 3 | Belt of Fallen Kingdoms (278513) | 27.6 |  |  |  | 27.6 | 25.7 | 27.9 | 18.1 | 34.4 | 28.8 | 28.4 | top |  |
| 4 | Rootbound Girdle (278240) | 27.4 |  |  |  | 27.4 | 30.8 | 27.8 | 20.4 | 29.6 | 27.0 | 26.9 | top, current | yes |
| 5 | Warder's Waistguard (250573) | 21.3 |  |  |  | 21.3 | 20.9 | 21.6 | 15.5 | 27.6 | 22.2 | 21.9 | top, guide |  |
| 6 | Deathbone Girdle (14620) | 19.5 |  |  | 1.6 | 21.1 | 19.9 | 21.4 | 13.7 | 27.4 | 22.9 | 22.7 | top, guide |  |
| 7 | Blackmaw Chain Belt (280067) | 20.1 |  |  |  | 20.1 | 17.8 | 20.9 | 12.1 | 26.9 | 22.2 | 21.7 | top |  |
| 8 | Belt of Endless Marches (278256) | 19.4 |  |  |  | 19.4 | 18.5 | 20.0 | 10.3 | 26.8 | 24.6 | 24.1 | top |  |
| 9 | Belt of Valor (16736) | 20.2 |  |  | 1.1 | 21.3 | 20.5 | 21.6 | 15.4 | 26.6 | 23.1 | 22.9 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Girdle of the Drowned (278424) | 22.8 |  |  |  | 22.8 | 25.9 | 23.1 | 16.2 | 22.0 | 22.8 | 22.9 | top |  |
| 11 | Sentinel's Waistguard (250572) | 19.6 |  |  |  | 19.6 | 18.9 | 19.9 | 13.8 | 25.8 | 20.6 | 20.4 | top, guide |  |
| 12 | Shattering Star Girdle (278303) | 25.1 |  |  |  | 25.1 | 24.8 | 25.5 | 19.4 | 22.8 | 24.2 | 24.4 | top |  |
| 13 | Soulforge Waistguard (226986) | 21.5 |  |  | 1.7 | 23.2 | 21.2 | 23.4 | 16.1 | 24.8 | 23.9 | 23.9 | top, guide |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 22.8 |  |  |  | 22.8 | 20.9 | 22.9 | 17.6 | 24.7 | 24.6 | 24.6 | top |  |
| 15 | Redeemer's Waistcord (272405) | 23.9 |  |  |  | 23.9 | 21.1 | 24.1 | 18.4 | 21.8 | 23.1 | 23.1 | top |  |
| 16 | Lover's Guile (278965) | 19.5 |  |  |  | 19.5 | 23.9 | 20.1 | 12.4 | 22.4 | 21.0 | 20.8 | top |  |
| 17 | Soulforge Belt (226971) | 18.8 |  |  | 1.7 | 20.5 | 23.8 | 20.8 | 14.9 | 19.9 | 20.7 | 20.9 | top, guide |  |
| 18 | Waistband of Ala'ro (278320) | 19.6 |  |  |  | 19.6 | 22.7 | 19.9 | 12.7 | 18.3 | 18.9 | 19.1 | top |  |
| 19 | Brigam Girdle (13142) | 19.9 |  |  |  | 19.9 | 22.5 | 20.2 | 14.9 | 17.9 | 19.1 | 19.2 | top, guide |  |
| 20 | Waistguard of Hidden Splendor (278916) | 21.1 |  |  |  | 21.1 | 20.0 | 21.6 | 17.1 | 21.5 | 22.4 | 22.4 | top |  |
| 21 | Stonewall Girdle (11703) | 20.1 |  |  |  | 20.1 | 18.4 | 20.1 | 15.4 | 22.3 | 20.9 | 20.9 | top |  |
| 22 | Warbelt of the Wildlord (279497) | 19.9 |  |  |  | 19.9 | 22.1 | 20.1 | 13.6 | 18.6 | 19.4 | 19.6 | top |  |
| 23 | Hyperion Girdle of the Monkey (10387, suffix 621) | 19.3 |  |  |  | 19.3 | 17.4 | 19.6 | 13.7 | 21.7 | 21.1 | 21.0 | top |  |
| 24 | Waistguard of the Inexorable (278944) | 21.4 |  |  |  | 21.4 | 19.1 | 21.4 | 16.9 | 20.1 | 21.2 | 21.4 | top |  |
| 25 | Veilpiercer Girdle (280070) | 13.7 |  |  |  | 13.7 | 13.7 | 14.1 | 7.6 | 21.4 | 15.8 | 15.3 | top |  |
| 28 | Girdle of Living Granite (278268) | 12.1 |  |  |  | 12.1 | 19.4 | 13.9 | 3.2 | 13.8 | 19.6 | 20.9 | top |  |
| 29 | Rainbow Girdle (13384) | 19.4 |  |  |  | 19.4 | 18.6 | 19.5 | 14.8 | 20.9 | 20.7 | 20.6 | top |  |
| 31 | Vindicator's Belt (272404) | 20.6 |  |  |  | 20.6 | 19.6 | 20.6 | 17.3 | 19.8 | 20.3 | 20.4 | top, guide |  |
| 32 | Officer's Waistguard (250571) | 19.1 |  |  |  | 19.1 | 17.4 | 19.3 | 14.2 | 20.5 | 20.2 | 20.2 | guide |  |
| 33 | Frost Giant Belt (279517) | 20.2 |  |  |  | 20.2 | 18.7 | 20.4 | 16.9 | 19.4 | 20.4 | 20.4 | top |  |
| 34 | Soulforge Cord (226978) | 17.2 |  |  | 1.7 | 18.9 | 17.6 | 19.2 | 13.0 | 19.5 | 20.4 | 20.3 | set partner |  |
| 37 | Wildkeeper's Cord (278204) | 13.8 |  |  |  | 13.8 | 20.1 | 14.2 | 7.4 | 12.7 | 13.2 | 13.4 | top |  |
| 43 | Defiler's Plate Girdle (20204) | 17.9 |  |  | 1.1 | 19.0 | 17.6 | 19.2 | 16.1 | 18.3 | 19.2 | 19.2 | top |  |
| 46 | Lightforge Belt (16723) | 16.2 |  |  | 1.6 | 17.9 | 18.9 | 18.1 | 12.5 | 18.1 | 18.6 | 18.8 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Clutchlord's Support (275626) | 18.8 |  |  |  | 18.8 | 16.1 | 18.8 | 13.9 | 16.9 | 17.9 | 18.1 | guide |  |
| 57 | Justicar's Waistguard (250575) | 18.4 |  |  |  | 18.4 | 17.1 | 18.4 | 14.9 | 17.3 | 17.9 | 17.9 | top, guide |  |
| 61 | Goregasher Support (275623) | 17.9 |  |  |  | 17.9 | 15.8 | 17.9 | 13.7 | 16.4 | 17.2 | 17.4 | guide |  |
| 78 | Blessed Plate Belt (250592) | 14.0 |  |  | 1.9 | 15.9 | 15.3 | 15.9 | 13.9 | 15.7 | 16.1 | 16.1 | set partner |  |
| 83 | Beaststalker's Belt (16680) | 11.8 |  |  | 1.0 | 12.8 | 12.3 | 13.0 | 7.6 | 15.8 | 15.2 | 15.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Shadowcraft Belt (16713) | 11.9 |  |  | 0.8 | 12.8 | 12.3 | 13.1 | 8.1 | 15.7 | 14.8 | 14.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Imperial Plate Belt (12424) | 13.6 |  |  | 0.9 | 14.4 | 12.9 | 14.4 | 11.5 | 13.6 | 14.2 | 14.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 105 | Defiler's Chain Girdle (20150) | 12.9 |  |  | 1.1 | 14.1 | 13.0 | 14.3 | 11.7 | 13.2 | 13.8 | 13.8 | set partner |  |
| 140 | Cord of Elements (16673) | 8.8 |  |  | 1.6 | 10.4 | 9.6 | 10.6 | 5.3 | 11.5 | 11.9 | 11.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Wildheart Belt (16716) | 6.8 |  |  | 2.0 | 8.8 | 8.2 | 8.9 | 3.9 | 9.6 | 9.9 | 9.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Dreadmist Belt (16702) | 7.0 |  |  | 1.6 | 8.6 | 8.1 | 8.8 | 4.0 | 8.9 | 9.2 | 9.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Magister's Belt (16685) | 5.4 |  |  | 1.6 | 7.0 | 6.3 | 7.2 | 2.5 | 8.0 | 8.0 | 8.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Belt (16696) | 3.5 |  |  | 1.6 | 5.2 | 5.1 | 5.3 | 0.9 | 6.6 | 6.7 | 6.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legguards of the Last Stand (278267) | 41.4 |  |  |  | 41.4 | 39.1 | 42.0 | 27.8 | 50.0 | 41.7 | 41.4 | top |  |
| 2 | Talusguard Legplates (278920) | 39.4 |  |  |  | 39.4 | 37.1 | 39.9 | 29.1 | 47.2 | 42.9 | 42.8 | top |  |
| 3 | Mortal King Legguards (278486) | 42.1 |  |  |  | 42.1 | 41.0 | 42.9 | 28.6 | 46.9 | 43.1 | 45.8 | top |  |
| 4 | Justice Legguards (280940) | 38.5 |  |  | 2.2 | 40.7 | 44.5 | 41.4 | 27.2 | 45.2 | 42.0 | 42.1 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 5 | Legplates of the Eternal Guardian (11927) | 26.2 |  |  |  | 26.2 | 27.2 | 27.1 | 17.2 | 44.2 | 28.5 | 27.6 | top, guide |  |
| 6 | Soulforge Legguards (226988) | 36.2 |  |  | 1.7 | 37.9 | 35.4 | 38.2 | 26.7 | 43.5 | 41.0 | 41.0 | top, guide |  |
| 7 | Legplates of Vigilance (22328) | 31.6 |  |  |  | 31.6 | 34.7 | 32.1 | 21.8 | 40.4 | 33.0 | 32.7 | top, guide |  |
| 8 | Warmaster Legguards (12935) | 32.7 |  |  |  | 32.7 | 28.3 | 33.5 | 21.4 | 40.1 | 33.3 | 32.6 | top, guide |  |
| 9 | Azerothium Legplates (279265) | 37.5 |  |  |  | 37.5 | 34.0 | 37.9 | 27.9 | 39.7 | 39.5 | 39.5 | top, guide |  |
| 10 | Deathbone Legguards (14623) | 28.6 |  |  | 1.6 | 30.2 | 28.4 | 30.7 | 19.8 | 39.3 | 32.8 | 32.6 | top, guide |  |
| 11 | Greatbear Legguards (278958) | 29.5 |  |  |  | 29.5 | 29.4 | 30.2 | 15.9 | 39.2 | 30.1 | 31.8 | top |  |
| 12 | Legplates of Predatory Instinct (278411) | 34.9 |  |  |  | 34.9 | 39.2 | 35.3 | 25.2 | 33.5 | 35.0 | 35.2 | top |  |
| 13 | Justice Legguards (273916) | 32.6 |  |  | 2.2 | 34.9 | 38.1 | 35.5 | 23.1 | 38.9 | 36.0 | 36.2 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 14 | Outrider's Chain Leggings (22673) | 31.4 |  |  |  | 31.4 | 34.5 | 32.5 | 21.7 | 38.3 | 35.9 | 35.5 | top |  |
| 15 | Dusksong Dungarees (278294) | 30.7 |  |  |  | 30.7 | 30.8 | 31.6 | 18.9 | 37.9 | 33.1 | 34.6 | top |  |
| 16 | Justice Leggings (280927) | 35.3 |  |  | 0.8 | 36.1 | 33.3 | 36.5 | 26.9 | 35.9 | 37.2 | 37.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Enriched Thorium Leggings (250596) | 32.6 |  |  |  | 32.6 | 30.3 | 32.9 | 24.1 | 37.1 | 33.1 | 33.0 | top, guide |  |
| 18 | Cloudkeeper Legplates (14554) | 34.3 | -0.7 |  |  | 33.5 | 30.6 | 33.9 | 24.8 | 36.9 | 36.2 | 36.1 | top |  |
| 19 | Legplates of Valor (16732) | 31.3 |  |  | 1.1 | 32.4 | 29.9 | 32.5 | 25.4 | 34.0 | 36.0 | 36.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Outrider's Plate Legguards (22651) | 34.5 |  |  |  | 34.5 | 36.0 | 35.0 | 27.1 | 31.8 | 33.7 | 33.9 | top |  |
| 21 | Wraithplate Leggings (18690) | 33.0 |  |  |  | 33.0 | 29.4 | 33.2 | 23.4 | 35.8 | 34.2 | 34.0 | top, guide |  |
| 22 | Legguards of the Chromatic Defier (12903) | 28.6 |  |  |  | 28.6 | 26.9 | 29.2 | 19.2 | 35.5 | 33.1 | 32.8 | top |  |
| 23 | Justice Legplates (280933) | 33.0 |  |  | 0.3 | 33.3 | 30.7 | 33.8 | 23.1 | 33.6 | 35.1 | 35.1 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Prestor's Stride (278553) | 29.1 |  |  |  | 29.1 | 31.2 | 29.9 | 17.4 | 34.2 | 32.7 | 32.5 | top |  |
| 25 | Magically Fortified Legguards (284261) | 31.8 |  |  |  | 31.8 | 29.1 | 31.9 | 23.8 | 34.0 | 31.7 | 31.7 | top, guide |  |
| 27 | Enchanted Thorium Leggings (12619) | 29.4 |  |  |  | 29.4 | 27.2 | 29.6 | 21.9 | 33.6 | 30.2 | 30.1 | top, guide |  |
| 30 | Titanic Leggings (22385) | 23.6 |  |  |  | 23.6 | 32.7 | 24.3 | 20.3 | 23.2 | 24.2 | 24.4 | top |  |
| 34 | Justice Leggings (273908) | 30.1 |  |  | 0.8 | 30.9 | 28.3 | 31.2 | 22.9 | 30.5 | 31.8 | 32.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 37 | Undertow Legplates (278932) | 29.2 |  |  |  | 29.2 | 29.1 | 29.6 | 25.1 | 30.8 | 31.4 | 31.4 | top |  |
| 38 | Nightsaber Leggings (279488) | 27.7 |  |  |  | 27.7 | 29.6 | 28.4 | 17.2 | 31.1 | 29.5 | 29.3 | top |  |
| 40 | Lightforge Legplates (16728) | 26.9 |  |  | 1.6 | 28.5 | 26.1 | 28.7 | 20.1 | 30.7 | 30.8 | 30.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Soulforge Legplates (226972) | 27.7 |  |  | 1.7 | 29.4 | 26.9 | 29.5 | 21.4 | 29.5 | 30.5 | 30.7 | set partner |  |
| 44 | Justice Legplates (273912) | 28.2 |  |  | 0.3 | 28.6 | 26.4 | 29.0 | 20.0 | 28.7 | 30.1 | 30.1 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 48 | Beaststalker's Pants (16678) | 20.6 |  |  | 1.0 | 21.6 | 21.0 | 22.1 | 13.3 | 28.8 | 26.8 | 26.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Legplates of Reinforced Crystal (280024) | 28.5 |  |  |  | 28.5 | 25.6 | 28.8 | 22.8 | 26.8 | 28.3 | 28.4 | top |  |
| 51 | Soulforge Leggings (226980) | 24.4 |  |  | 1.7 | 26.1 | 24.2 | 26.2 | 17.9 | 26.9 | 28.1 | 28.0 | set partner |  |
| 55 | Krol'dok Warplate Legplates (287013) | 23.4 |  |  |  | 23.4 | 21.6 | 23.6 | 16.8 | 27.7 | 24.1 | 23.9 | guide: set not in the sim |  |
| 61 | Blessed Plate Leggings (250591) | 25.0 |  |  | 1.9 | 26.9 | 24.4 | 26.9 | 21.6 | 25.4 | 26.4 | 26.6 | set partner |  |
| 85 | Shadowcraft Pants (16709) | 18.1 |  |  | 0.8 | 18.9 | 18.0 | 19.4 | 11.4 | 24.2 | 22.4 | 21.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Imperial Plate Leggings (12429) | 23.1 |  |  | 0.9 | 24.1 | 21.4 | 24.1 | 19.1 | 22.6 | 23.8 | 23.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 139 | Kilt of Elements (16668) | 13.9 |  |  | 1.6 | 15.6 | 15.3 | 15.8 | 9.6 | 17.1 | 17.6 | 17.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Defias Enforcer's Legguards (276746) | 12.0 |  |  |  | 12.0 | 16.7 | 12.6 | 7.8 | 16.4 | 14.7 | 14.5 | unvalued: set not in the sim |  |
| 166 | Stormshroud Pants (15057) | 11.3 |  |  | 0.8 | 12.2 | 11.3 | 13.1 | 9.2 | 15.9 | 12.9 | 12.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 181 | Wildheart Kilt (16719) | 12.1 |  |  | 2.0 | 14.1 | 13.4 | 14.2 | 8.4 | 14.3 | 14.8 | 14.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Leggings (16687) | 8.6 |  |  | 1.6 | 10.2 | 14.4 | 10.7 | 4.1 | 10.5 | 11.1 | 10.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Dreadmist Leggings (16699) | 9.8 |  |  | 1.6 | 11.4 | 11.1 | 11.6 | 5.5 | 11.8 | 12.3 | 12.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Devout Skirt (16694) | 7.7 |  |  | 1.6 | 9.4 | 9.2 | 9.6 | 3.7 | 10.2 | 10.7 | 10.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 31.6 |  |  | 2.2 | 33.8 | 32.4 | 34.2 | 21.2 | 38.0 | 33.9 | 35.6 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Monolith Sabatons (278439) | 28.6 |  |  |  | 28.6 | 32.6 | 29.0 | 21.9 | 34.9 | 30.1 | 29.8 | top |  |
| 3 | Justice Sabatons (273919) | 27.6 |  |  | 2.2 | 29.9 | 28.8 | 30.3 | 18.9 | 34.0 | 30.1 | 31.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Deathbone Sabatons (14621) | 20.6 |  |  | 1.6 | 22.2 | 21.2 | 22.6 | 14.4 | 29.9 | 24.8 | 24.6 | top, guide |  |
| 5 | Earthshaker Sabatons (278961) | 28.4 |  |  |  | 28.4 | 27.5 | 28.8 | 17.9 | 29.0 | 26.4 | 29.4 | top |  |
| 6 | Rootbreaker Boots (278214) | 26.9 |  |  |  | 26.9 | 24.7 | 27.1 | 20.3 | 29.1 | 28.6 | 28.7 | top |  |
| 7 | Soulforge Sabatons (226991) | 26.4 |  |  | 1.7 | 28.1 | 25.1 | 28.3 | 19.4 | 28.9 | 28.4 | 28.5 | top, guide |  |
| 8 | Shalehusk Boots (11787) | 23.9 |  |  |  | 23.9 | 20.4 | 24.5 | 16.2 | 28.8 | 24.5 | 24.1 | top |  |
| 9 | Justice Greaves (280926) | 27.0 |  |  | 0.8 | 27.9 | 26.4 | 28.1 | 22.1 | 27.7 | 28.6 | 28.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Justice Treads (280932) | 26.6 |  |  | 0.3 | 26.9 | 24.6 | 27.3 | 18.9 | 26.8 | 27.9 | 28.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 11 | Depleted Thorium Sabatons (279263) | 28.1 |  |  |  | 28.1 | 25.9 | 28.1 | 22.6 | 26.4 | 27.3 | 27.4 | top, guide |  |
| 12 | Pulsewalker Boots (278919) | 23.1 |  |  |  | 23.1 | 21.6 | 23.8 | 16.4 | 28.1 | 26.4 | 26.1 | top |  |
| 13 | Broodweaver's Sabatons (279496) | 26.8 |  |  |  | 26.8 | 24.7 | 26.9 | 19.9 | 26.8 | 27.6 | 27.8 | top |  |
| 14 | Boots of Emerald Lightning (278444) | 22.6 |  |  |  | 22.6 | 26.6 | 23.2 | 12.5 | 27.8 | 26.2 | 26.1 | top |  |
| 15 | Warder's Sabatons (250563) | 21.8 |  |  |  | 21.8 | 21.2 | 22.1 | 16.2 | 27.4 | 22.8 | 22.6 | top, guide |  |
| 16 | Grimy Metal Boots (18521) | 23.4 |  |  |  | 23.4 | 20.9 | 23.8 | 17.5 | 26.9 | 24.2 | 23.9 | top |  |
| 17 | Defiler's Plate Greaves (20208) | 23.1 |  |  | 1.1 | 24.2 | 22.3 | 24.4 | 18.6 | 26.3 | 26.0 | 25.9 | top |  |
| 18 | Stillwater Striders (278930) | 21.4 |  |  |  | 21.4 | 19.8 | 22.0 | 14.2 | 26.1 | 24.3 | 24.0 | top |  |
| 19 | Sentinel's Sabatons (250562) | 20.2 |  |  |  | 20.2 | 19.3 | 20.4 | 14.7 | 25.9 | 21.3 | 21.1 | top |  |
| 20 | Boots of Hidden Tracks (278503) | 19.6 |  |  |  | 19.6 | 18.4 | 20.1 | 12.4 | 25.9 | 23.3 | 23.0 | top |  |
| 22 | Soulforge Warboots (226974) | 22.8 |  |  | 1.7 | 24.4 | 22.7 | 24.6 | 17.6 | 24.5 | 25.2 | 25.5 | top, guide |  |
| 23 | Boots of Valor (16734) | 23.2 |  |  | 1.1 | 24.4 | 21.9 | 24.5 | 18.2 | 25.4 | 24.8 | 24.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Ribsteel Footguards (13259) | 24.4 |  |  |  | 24.4 | 21.8 | 24.6 | 18.0 | 25.2 | 25.4 | 25.4 | top |  |
| 25 | Direclaw Greaves (278459) | 23.8 |  |  |  | 23.8 | 23.8 | 24.1 | 20.6 | 24.9 | 25.3 | 25.3 | top |  |
| 26 | Froststride Sabatons (278316) | 23.1 |  |  |  | 23.1 | 20.6 | 23.3 | 15.2 | 23.6 | 24.6 | 24.7 | top |  |
| 29 | Justice Greaves (273911) | 22.6 |  |  | 0.8 | 23.5 | 22.1 | 23.8 | 18.8 | 23.5 | 24.4 | 24.4 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 30 | Ashleaf Treads (278409) | 20.1 |  |  |  | 20.1 | 24.4 | 20.6 | 12.8 | 22.8 | 19.1 | 19.1 | top |  |
| 31 | Justice Treads (273915) | 22.4 |  |  | 0.3 | 22.8 | 20.8 | 23.1 | 15.9 | 22.8 | 23.8 | 24.1 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 34 | Master Cannoneer Boots (13381) | 22.6 |  |  |  | 22.6 | 20.1 | 22.9 | 15.8 | 23.9 | 21.4 | 21.2 | guide |  |
| 35 | Summitrider Footpads (278274) | 15.8 |  |  |  | 15.8 | 23.9 | 16.3 | 8.2 | 14.5 | 15.3 | 15.2 | top |  |
| 37 | Beaststalker's Boots (16675) | 17.8 |  |  | 1.0 | 18.8 | 17.4 | 19.1 | 12.7 | 23.4 | 21.8 | 21.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Sapphiron's Scale Boots (13070) | 21.8 |  |  |  | 21.8 | 19.8 | 21.9 | 16.5 | 22.9 | 22.9 | 22.9 | top, guide |  |
| 41 | Defiler's Chain Greaves (20154) | 18.9 |  |  | 1.1 | 20.1 | 18.0 | 20.4 | 12.9 | 22.9 | 22.1 | 22.1 | set partner |  |
| 44 | Soulforge Treads (226983) | 18.6 |  |  | 1.7 | 20.3 | 19.2 | 20.5 | 13.2 | 21.4 | 22.4 | 22.2 | set partner |  |
| 45 | Corpselight Greaves (14537) | 22.4 |  |  |  | 22.4 | 19.9 | 22.4 | 17.9 | 21.1 | 22.4 | 22.2 | top |  |
| 49 | Lightforge Boots (16725) | 19.8 |  |  | 1.6 | 21.4 | 19.4 | 21.5 | 16.4 | 20.4 | 21.5 | 21.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Entrenching Boots (22270) | 18.8 |  |  |  | 18.8 | 17.6 | 18.9 | 13.4 | 21.0 | 19.9 | 19.9 | guide |  |
| 69 | Shadowcraft Boots (16711) | 14.6 |  |  | 0.8 | 15.4 | 15.8 | 15.8 | 10.1 | 19.5 | 17.8 | 17.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Imperial Plate Boots (12426) | 16.9 |  |  | 0.9 | 17.8 | 15.9 | 17.8 | 14.3 | 16.9 | 17.7 | 17.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 104 | Blessed Plate Boots (250587) | 14.8 |  |  | 1.9 | 16.8 | 15.7 | 16.8 | 14.2 | 16.4 | 16.9 | 16.9 | set partner |  |
| 108 | Boots of Elements (16670) | 11.9 |  |  | 1.6 | 13.6 | 14.3 | 13.8 | 10.5 | 16.8 | 16.1 | 15.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Dreadmist Sandals (16704) | 9.8 |  |  | 1.6 | 11.5 | 10.4 | 11.6 | 6.8 | 10.7 | 11.2 | 11.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Wildheart Boots (16715) | 7.4 |  |  | 2.0 | 9.4 | 9.1 | 9.6 | 5.1 | 9.8 | 10.3 | 10.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Defias Enforcer's Prowlers (287021) | 10.3 |  |  |  | 10.3 | 8.8 | 10.3 | 7.2 | 8.7 | 9.2 | 9.3 | unvalued: set not in the sim |  |
| 221 | Magister's Boots (16682) | 5.8 |  |  | 1.6 | 7.5 | 7.5 | 7.6 | 3.2 | 8.3 | 8.6 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Devout Sandals (16691) | 5.5 |  |  | 1.6 | 7.1 | 6.9 | 7.2 | 3.0 | 7.6 | 8.0 | 7.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Stormcloth Boots (10039) | 6.8 |  |  |  | 6.8 | 6.0 | 6.8 | 5.0 | 5.8 | 6.0 | 6.1 | unvalued: set not in the sim |  |

## finger (52 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Uncertain Circle (278945) | 14.9 |  |  |  | 14.9 | 15.2 | 15.5 | 6.2 | 20.1 | 15.9 | 17.5 | top |  |
| 2 | Warden's Signet of Vigilance (275984) | 13.6 |  |  |  | 13.6 | 14.2 | 14.1 | 4.8 | 19.4 | 12.3 | 14.2 | top, guide |  |
| 3 | Watcher's Signet of Vigilance (275980) | 12.8 |  |  |  | 12.8 | 13.5 | 13.2 | 4.2 | 18.8 | 11.7 | 13.5 | top |  |
| 4 | Gloomrunner's Ring (278426) | 11.3 |  |  |  | 11.3 | 17.6 | 11.9 | 6.3 | 12.4 | 11.7 | 11.6 | top |  |
| 5 | Tracker's Signet of Vigilance (275975) | 11.7 |  |  |  | 11.7 | 12.4 | 12.1 | 3.6 | 17.1 | 10.5 | 12.3 | top |  |
| 6 | Nordrassil's Ward (279518) | 12.9 |  |  |  | 12.9 | 12.1 | 13.1 | 7.9 | 17.0 | 12.9 | 12.7 | top | yes |
| 7 | Basaltus' Seal (278269) | 14.1 |  |  |  | 14.1 | 12.9 | 14.2 | 9.6 | 16.6 | 16.1 | 16.2 | top |  |
| 8 | Drakeclaw Band of Eluding (10795, suffix 1769) | 8.0 |  |  |  | 8.0 | 7.7 | 8.6 | 3.2 | 16.5 | 9.8 | 9.2 | top |  |
| 8 | Drakeclaw Band of the Monkey (10795, suffix 610) | 8.6 |  |  |  | 8.6 | 8.2 | 8.8 | 4.7 | 12.7 | 9.7 | 9.5 | top, guide |  |
| 8 | Drakeclaw Band of the Monkey (10795, suffix 609) | 8.6 |  |  |  | 8.6 | 8.2 | 8.8 | 4.7 | 13.0 | 9.8 | 9.7 | top |  |
| 9 | Band of Fallen Ambition (280212) | 8.2 |  |  |  | 8.2 | 16.3 | 8.7 | 5.1 | 10.7 | 9.3 | 9.2 | top |  |
| 10 | Purified Loop (278927) | 11.6 |  |  |  | 11.6 | 11.7 | 11.8 | 7.0 | 15.3 | 11.8 | 11.6 | top |  |
| 11 | Ring of Root and Star (278506) | 11.9 |  |  |  | 11.9 | 12.6 | 12.3 | 4.0 | 15.2 | 10.2 | 12.3 | top |  |
| 12 | Initiate's Signet of Vigilance (275971) | 9.7 |  |  |  | 9.7 | 10.8 | 10.1 | 2.6 | 14.8 | 8.7 | 10.6 | top |  |
| 13 | Band of the Bound Wyrm (278395) | 7.5 |  |  |  | 7.5 | 13.6 | 7.8 | 5.3 | 6.0 | 6.2 | 6.2 | top |  |
| 14 | Ring of Awareness (272409) | 8.0 |  |  |  | 8.0 | 8.2 | 8.2 | 4.5 | 13.6 | 8.5 | 8.2 | top, guide |  |
| 15 | Signet of Darkhallow (278981) | 8.4 |  |  |  | 8.4 | 13.6 | 8.8 | 4.1 | 7.5 | 7.7 | 7.7 | top |  |
| 16 | Cutthroat's Signet (272408) | 9.2 |  |  |  | 9.2 | 13.4 | 9.7 | 5.1 | 11.2 | 10.2 | 10.0 | top, guide |  |
| 17 | Prismatic Band of Eluding (12017, suffix 1772) | 6.8 |  |  |  | 6.8 | 6.0 | 7.4 | 2.9 | 12.7 | 8.2 | 7.7 | top |  |
| 18 | Nighthunt Signet (278547) | 10.8 |  |  |  | 10.8 | 10.5 | 11.0 | 6.5 | 12.4 | 11.6 | 11.5 | top |  |
| 19 | Jungle Ring of Eluding (12016, suffix 1771) | 6.5 |  |  |  | 6.5 | 5.7 | 7.0 | 2.6 | 12.1 | 7.8 | 7.2 | top |  |
| 20 | Band of the Steadfast Hero (22331) | 8.0 |  |  |  | 8.0 | 7.8 | 8.2 | 4.5 | 11.9 | 8.1 | 7.9 | top, guide |  |
| 21 | Warden's Signet of Ferocity (275981) | 7.8 |  |  |  | 7.8 | 11.6 | 8.1 | 4.9 | 5.8 | 6.2 | 6.3 | top, guide |  |
| 22 | Don Julio's Band (19325) | 7.4 |  |  |  | 7.4 | 11.6 | 7.8 | 5.2 | 5.8 | 6.4 | 6.4 | top, guide |  |
| 23 | Innervating Band (18701) | 8.8 |  |  |  | 8.8 | 8.1 | 9.1 | 5.0 | 11.6 | 10.3 | 10.2 | top |  |
| 24 | Dark Iron Ring of Eluding (11945, suffix 1766) | 6.2 |  |  |  | 6.2 | 5.3 | 6.7 | 2.5 | 11.4 | 7.2 | 6.8 | top |  |
| 25 | Arctic Ring of Eluding (12014, suffix 1766) | 6.2 |  |  |  | 6.2 | 5.3 | 6.7 | 2.5 | 11.4 | 7.2 | 6.8 | top |  |
| 26 | Swamp Ring of Eluding (12015, suffix 1766) | 6.2 |  |  |  | 6.2 | 5.3 | 6.7 | 2.5 | 11.4 | 7.2 | 6.8 | top |  |
| 27 | Ezra's Seal of Authenticity (276396) | 8.6 |  |  |  | 8.6 | 7.5 | 8.8 | 4.6 | 11.3 | 8.2 | 7.9 | top, guide |  |
| 28 | Rune Band of Wizardry (22339) | 6.6 |  |  |  | 6.6 | 11.2 | 6.8 | 4.8 | 5.3 | 5.4 | 5.4 | top, guide |  |
| 29 | Watcher's Signet of Ferocity (275976) | 7.3 |  |  |  | 7.3 | 11.2 | 7.5 | 4.5 | 5.4 | 5.8 | 5.9 | top |  |
| 30 | Ring of Last Light (278311) | 7.8 |  |  |  | 7.8 | 11.2 | 8.2 | 5.8 | 6.3 | 6.9 | 6.9 | top |  |
| 31 | Band of the Better Half (284716) | 9.8 |  |  |  | 9.8 | 10.8 | 10.1 | 3.3 | 10.8 | 7.7 | 10.2 | top, current |  |
| 32 | Ring of Violet Diamonds (278921) | 8.3 |  |  |  | 8.3 | 10.4 | 8.6 | 2.7 | 10.7 | 7.5 | 9.6 | top, current | yes |
| 34 | Myrmidon's Signet (2246) | 10.2 |  |  |  | 10.2 | 8.8 | 10.4 | 6.3 | 10.2 | 9.9 | 9.9 | top |  |
| 39 | Opal Ring of the Monkey (11980, suffix 614) | 8.2 |  |  |  | 8.2 | 7.2 | 8.4 | 4.8 | 9.8 | 9.0 | 8.9 | top |  |
| 44 | Warden's Signet of Brilliance (275982) | 9.9 |  |  |  | 9.9 | 9.6 | 10.2 | 8.0 | 8.7 | 9.0 | 8.9 | top, guide |  |
| 45 | Legionnaire's Band (19510) | 8.2 |  |  |  | 8.2 | 7.7 | 8.3 | 5.2 | 9.9 | 9.1 | 8.9 | top |  |
| 46 | Venomvessel Ring (280015) | 5.2 |  |  |  | 5.2 | 9.9 | 5.5 | 2.2 | 3.9 | 4.5 | 4.3 | guide |  |
| 48 | Magma Forged Band (22255) | 7.7 |  |  |  | 7.7 | 7.2 | 7.8 | 4.7 | 9.8 | 8.8 | 8.7 | top |  |
| 57 | Band of Flesh (13373) | 9.1 |  |  |  | 9.1 | 7.5 | 9.1 | 5.8 | 8.1 | 8.3 | 8.3 | top, guide |  |
| 58 | Watcher's Signet of Brilliance (275977) | 8.8 |  |  |  | 8.8 | 8.5 | 9.0 | 7.2 | 7.7 | 8.0 | 8.0 | top |  |
| 60 | Naglering (11669) | 7.3 | -1.1 |  |  | 6.2 | 5.7 | 6.4 | 3.3 | 8.9 | 6.4 | 6.2 | guide |  |
| 61 | Ring of Feral Hunger (279512) | 8.7 |  |  |  | 8.7 | 8.1 | 8.7 | 5.2 | 8.1 | 8.2 | 8.2 | top |  |
| 62 | Blackstone Ring (17713) | 4.2 |  |  |  | 4.2 | 8.6 | 4.3 | 2.5 | 3.0 | 3.2 | 3.2 | guide |  |
| 63 | Ouroboros Ring (260216) | 8.4 |  |  |  | 8.4 | 7.0 | 8.4 | 5.9 | 7.2 | 7.7 | 7.7 | top, guide |  |
| 64 | Don Mauricio's Band of Domination (22433) | 8.0 |  |  |  | 8.0 | 7.5 | 8.2 | 6.4 | 7.0 | 7.2 | 7.2 | top, guide |  |
| 71 | Ring of Protection (15855) | 7.5 |  |  |  | 7.5 | 6.2 | 7.5 | 5.4 | 6.7 | 7.2 | 7.2 | top |  |
| 73 | Tracker's Signet of Brilliance (275973) | 7.0 |  |  |  | 7.0 | 6.8 | 7.2 | 5.8 | 6.2 | 6.5 | 6.4 | top |  |
| 74 | Thrall's Resolve (12544) | 7.2 |  |  |  | 7.2 | 6.3 | 7.2 | 5.5 | 6.7 | 7.0 | 7.0 | top |  |
| 82 | Blood of the Martyr (17045) | 6.5 |  |  |  | 6.5 | 5.8 | 6.5 | 3.2 | 6.1 | 6.2 | 6.2 | guide |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (72 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 6.7 |  |  |  | 6.7 | 7.5 | 7.0 | 2.0 | 15.9 | 8.5 | 7.9 | top | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 7.4 |  |  |  | 7.4 | 5.7 | 8.2 | 2.1 | 14.7 | 7.6 | 6.8 | top, unvalued: unmodelled use | yes |
| 3 | Defender's Grip Stabilizer (272440) | 4.8 |  |  |  | 4.8 | 6.2 | 5.1 | 1.9 | 14.3 | 6.5 | 6.2 | top, guide |  |
| 4 | Seed of Eternity (278208) | 7.7 |  |  |  | 7.7 | 7.8 | 7.9 | 3.8 | 14.0 | 8.3 | 8.1 | top |  |
| 5 | The Lion Horn of Stormwind (14557) | 2.9 |  |  |  | 2.9 | 3.9 | 3.1 | 1.2 | 8.8 | 4.0 | 3.8 | top, guide |  |
| 6 | Darkmoon Card: Heroism (19287) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | top |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | top, current |  |
| 8 | Prism of Duality (278304) | 1.3 | 0.4 |  |  | 1.7 | 7.5 | 1.9 | 0.9 | 1.1 | 1.2 | 1.2 | top |  |
| 9 | Smotts' Compass (4130) | 3.7 |  |  |  | 3.7 | 2.9 | 4.1 | 1.1 | 7.3 | 3.8 | 3.5 | top, guide |  |
| 10 | Mark of Tyranny (13966) | 3.7 |  |  |  | 3.7 | 2.9 | 4.1 | 1.1 | 7.3 | 3.8 | 3.5 | top, guide |  |
| 11 | Frostwolf Insignia Rank 3 (17906) | 3.7 |  |  |  | 3.7 | 2.9 | 4.1 | 1.1 | 7.3 | 3.8 | 3.5 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 4 (17907) | 3.7 |  |  |  | 3.7 | 2.9 | 4.1 | 1.1 | 7.3 | 3.8 | 3.5 | top, unvalued: unmodelled use |  |
| 13 | Frostwolf Insignia Rank 5 (17908) | 3.7 |  |  |  | 3.7 | 2.9 | 4.1 | 1.1 | 7.3 | 3.8 | 3.5 | top, unvalued: unmodelled use |  |
| 14 | Arena Grand Master (19024) | 3.7 |  |  |  | 3.7 | 2.9 | 4.1 | 1.1 | 7.3 | 3.8 | 3.5 | top, guide: unmodelled use |  |
| 15 | Demon's Blood (10779) | 3.5 |  |  |  | 3.5 | 4.6 | 3.5 | 3.5 | 7.1 | 4.8 | 4.2 | top |  |
| 16 | The Hanging Thread (278939) | 7.0 |  |  |  | 7.0 | 7.0 | 7.0 | 6.2 | 6.7 | 6.9 | 6.5 | top |  |
| 17 | Fingerbreaker Stamp (276743) | 2.2 |  |  |  | 2.2 | 2.9 | 2.4 | 0.9 | 6.6 | 3.0 | 2.9 | top |  |
| 18 | Blackhand's Breadth (13965) | 1.9 | 4.1 |  |  | 6.0 | 6.1 | 6.2 | 6.0 | 6.0 | 6.1 | 6.0 | top |  |
| 19 | Smolderweb's Eye (13213) | 1.2 |  |  |  | 1.2 | 6.2 | 1.4 | 0.6 | 0.7 | 0.8 | 0.8 | top, guide |  |
| 20 | Adaptive Combat Assistant (272437) | 3.9 | 0.3 |  |  | 4.2 | 5.7 | 4.4 | -0.3 | 6.0 | 3.0 | 5.2 | top, current |  |
| 21 | Shen'dralar Relic (277559) | 5.0 |  |  |  | 5.0 | 4.3 | 5.0 | 3.8 | 4.2 | 4.4 | 4.3 | top, guide |  |
| 22 | Force of Will (11810) | 1.4 | 0.5 |  |  | 1.9 | 2.4 | 2.0 | 1.1 | 4.8 | 2.5 | 2.3 | top, guide |  |
| 23 | Defiler's Talisman (20072) | 4.8 |  |  |  | 4.8 | 3.6 | 4.8 | 2.8 | 3.5 | 3.9 | 4.0 | top, unvalued: unmodelled use |  |
| 24 | Relentless Raider's Seal (272060) | 4.8 |  |  |  | 4.8 | 4.0 | 4.8 | 3.3 | 3.9 | 4.1 | 4.1 | top |  |
| 25 | Infernal Lasso (219345) | 1.6 | 3.0 |  |  | 4.5 | 4.8 | 4.5 | 4.5 | 4.5 | 4.3 | 4.3 | top |  |
| 26 | Rune of the Guard Captain (19120) | 1.2 |  |  |  | 1.2 | 4.8 | 1.4 | 0.8 | 0.8 | 0.9 | 0.9 | top |  |
| 27 | Darkspear Voodoo Seal (272061) | 4.6 |  |  |  | 4.6 | 3.6 | 4.7 | 1.8 | 3.8 | 4.1 | 4.2 | top |  |
| 28 | Scalding Flamehoof (280074) | 3.2 |  |  |  | 3.2 | 3.1 | 3.4 | 1.2 | 4.2 | 4.0 | 3.9 | top |  |
| 29 | Weakness Analyzer (272438) | 3.5 | 0.0 |  |  | 3.5 | 4.2 | 3.5 | 3.5 | 3.5 | 3.2 | 3.2 | top |  |
| 30 | Defiler's Talisman (21115) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 2.3 | 3.0 | 3.2 | 3.3 | top, unvalued: unmodelled use |  |
| 31 | Everlook Delivery Bot (274760) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 32 | Ultra-Flash Shadow Reflector (18639) | 2.6 |  |  |  | 2.6 | 3.5 | 2.6 | 3.9 | 3.6 | 3.6 | 3.1 | top, unvalued: unmodelled use |  |
| 33 | Parachute-Priest Pager (274761) | 2.6 |  |  |  | 2.6 | 3.5 | 2.6 | 3.9 | 3.6 | 3.6 | 3.1 | top |  |
| 34 | Sayaad Charm (284231) | 2.6 |  |  |  | 2.6 | 3.5 | 2.6 | 3.9 | 3.6 | 3.6 | 3.1 | top |  |
| 35 | Inverted Stopwatch (278975) | -2.1 |  |  |  | -2.1 | 3.8 | -0.8 | -5.8 | -1.9 | 2.2 | 3.1 | top |  |
| 36 | Guardian Talisman (1490) | 3.6 |  |  |  | 3.6 | 2.8 | 3.6 | 2.0 | 2.6 | 3.0 | 3.0 | guide |  |
| 37 | Briarwood Reed (12930) | 2.9 |  |  |  | 2.9 | 3.5 | 2.9 | 2.9 | 2.9 | 2.7 | 2.6 | top, guide |  |
| 38 | Heart of Wyrmthalak (22321) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | top, guide |  |
| 40 | Mark of the Chosen (17774) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | top |  |
| 41 | Cannonball Runner (13382) | 0.6 |  |  |  | 0.6 | 3.0 | 0.7 | 0.2 | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 42 | Flamebreak Talisman (280071) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | top |  |
| 43 | Mushgog's Crown of Thorns (277558) | 1.9 |  |  |  | 1.9 | 2.6 | 1.9 | 2.9 | 2.7 | 2.8 | 2.4 | top |  |
| 45 | Glimmering Mithril Insignia (10418) | 2.6 |  |  |  | 2.6 | 2.4 | 2.6 | 2.2 | 2.7 | 2.8 | 2.8 | unvalued: unmodelled use |  |
| 49 | Darkmoon Card: Maelstrom (19289) | 0.0 | 2.1 |  |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | guide |  |
| 55 | Smoking Heart of the Mountain (11811) | 1.2 |  |  |  | 1.2 | 1.5 | 1.2 | 1.5 | 1.4 | 1.4 | 1.3 | guide |  |
| 75 | Heart of Noxxion (17744) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | 0.2 | 0.2 | 0.1 | 0.3 | unvalued: unmodelled use |  |
| 77 | Ankh of Life (1713) | -0.5 |  |  |  | -0.5 | 0.1 | -0.5 | -1.1 | 0.0 | 0.1 | -0.1 | unvalued: unmodelled use |  |
| 79 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 115 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (38 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blade of Necromancy (22332) | 13.9 |  | 5.1 |  | 19.1 | 21.6 | 19.1 | 19.1 | 19.0 | 18.0 | 17.9 | top, guide | yes |
| 2 | Hand of Edward the Odd (2243) | 17.2 |  |  |  | 17.2 | 20.8 | 17.4 | 14.7 | 18.4 | 17.2 | 16.9 | top, current |  |
| 3 | Flurry Axe (871) | 0.0 | 11.9 | 6.6 |  | 18.5 | 18.5 | 18.5 | 18.5 | 18.5 | 18.5 | 18.5 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 13.1 |  | -1.0 |  | 12.1 | 13.4 | 12.1 | 10.4 | 11.4 | 11.0 | 10.8 | top, guide |  |
| 4 | Dimensional Blade of the Sorcerer (15219, suffix 990629) | 12.6 |  | -1.0 |  | 11.6 | 12.8 | 11.7 | 9.3 | 11.5 | 10.9 | 10.8 | top |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 10.9 |  | -1.9 |  | 9.1 | 10.2 | 9.2 | 7.7 | 8.6 | 8.2 | 8.1 | top |  |
| 6 | Hanzo Sword (8190) | 0.0 | -0.2 | 7.1 |  | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | top |  |
| 7 | Eluvi'tor (284042) | -0.3 |  | 5.9 |  | 5.6 | 6.0 | 5.7 | 5.2 | 6.0 | 6.0 | 5.8 | top |  |
| 8 | The Jaw Breaker (22322) | 2.0 |  | 3.1 |  | 5.2 | 5.4 | 5.4 | 5.3 | 5.2 | 5.3 | 5.2 | top |  |
| 9 | Grave Scepter (15863) | 8.8 |  | -5.8 |  | 3.0 | 4.8 | 3.1 | 1.6 | 3.8 | 3.1 | 3.0 | top, guide |  |
| 10 | Masterwork Stormhammer (12794) | 0.0 | 1.8 | 2.8 |  | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | top |  |
| 11 | Swiftstrike Cudgel (11964) | 2.6 |  | -2.6 |  | -0.1 | 3.9 | 0.2 | -1.3 | 0.8 | 0.3 | 0.3 | top |  |
| 12 | Silent Fang (13953) | 0.0 |  | 2.5 |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | top, unvalued: unmodelled chance on hit |  |
| 13 | Soul Breaker (13408) | 0.0 | 1.6 | 0.8 |  | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | top |  |
| 14 | Bone Slicing Hatchet (18737) | 6.5 |  | -6.8 |  | -0.3 | -0.7 | -0.1 | -3.1 | 2.4 | 1.2 | 1.0 | top |  |
| 15 | Riftbite (278665) | 0.0 |  | -3.3 |  | -3.3 | -3.3 | -3.3 | -3.3 | -3.3 | -3.3 | -3.3 | top |  |
| 16 | Mirah's Song (15806) | 4.0 |  | -10.6 |  | -6.6 | -6.4 | -6.5 | -8.0 | -4.5 | -5.4 | -5.5 | top |  |
| 17 | Talon of Tor'Rel (280012) | 2.5 |  | -8.5 |  | -6.0 | -6.3 | -6.0 | -6.8 | -6.5 | -6.3 | -6.3 | top |  |
| 18 | Eventide Blade (278221) | 20.9 |  | -30.6 |  | -9.7 | -6.0 | -9.4 | -9.6 | -9.7 | -11.0 | -11.2 | top |  |
| 19 | Quel'Serrar (18348) | 4.4 | 8.5 | -19.9 |  | -7.0 | -8.2 | -7.0 | -8.9 | -8.2 | -7.8 | -7.8 | top |  |
| 20 | Amalgamation Splitter (280207) | 8.5 |  | -18.1 |  | -9.6 | -10.3 | -9.3 | -13.2 | -7.2 | -8.3 | -8.4 | top |  |
| 21 | Beastbreaker (278222) | 3.4 |  | -11.2 |  | -7.8 | -8.3 | -7.8 | -8.9 | -8.5 | -8.3 | -8.3 | top |  |
| 22 | Linken's Sword of Mastery (11902) | 0.0 | 3.5 | -12.3 |  | -8.8 | -8.8 | -8.8 | -8.8 | -8.8 | -8.8 | -8.8 | top |  |
| 30 | Fist of Stone (17943) | 1.1 |  | -13.0 |  | -11.9 | -12.1 | -11.9 | -12.1 | -11.9 | -11.8 | -11.9 | unvalued: unmodelled chance on hit |  |
| 31 | Fist of Stone (17733) | 4.2 |  | -16.3 |  | -12.1 | -12.9 | -12.1 | -14.2 | -13.1 | -12.7 | -12.7 | unvalued: unmodelled chance on hit |  |
| 35 | Iceblade Hacker (13952) | 0.0 | 23.5 | -39.2 |  | -15.8 | -15.8 | -15.8 | -15.8 | -15.8 | -15.8 | -15.8 | guide |  |
| 38 | Fist of the Damned (10804) | 0.8 |  | -20.1 |  | -19.3 | -19.1 | -19.2 | -19.8 | -17.9 | -19.1 | -19.1 | unvalued: unmodelled chance on hit |  |
| 48 | Hammer of the Fallen Thane (227935) | 15.6 |  | -39.9 |  | -24.3 | -22.4 | -24.2 | -27.1 | -24.1 | -24.9 | -24.9 | guide: unmodelled chance on hit |  |
| 49 | Jang'thraze the Protector (9380) | 0.0 |  | -22.6 |  | -22.6 | -22.6 | -22.6 | -22.6 | -22.6 | -22.6 | -22.6 | unvalued: unmodelled use, chance on hit |  |
| 50 | Jang'thraze the Protector (11086) | 0.0 |  | -22.6 |  | -22.6 | -22.6 | -22.6 | -22.6 | -22.6 | -22.6 | -22.6 | unvalued: unmodelled use, chance on hit |  |
| 59 | Greenhammer (279261) | 8.7 |  | -38.7 |  | -30.1 | -26.2 | -29.7 | -33.9 | -29.9 | -30.2 | -30.2 | guide |  |
| 73 | Mastersmith's Hammer (18048) | 18.2 |  | -55.9 |  | -37.6 | -31.3 | -37.4 | -40.0 | -39.2 | -39.8 | -39.9 | guide |  |
| 74 | Ironwood Blade (279259) | 6.6 |  | -42.9 |  | -36.2 | -32.4 | -36.0 | -38.9 | -38.0 | -37.5 | -37.5 | guide |  |
| 86 | Elderwild Construction Hammer (281586) | 16.4 |  | -54.4 |  | -38.0 | -36.2 | -37.9 | -41.1 | -38.0 | -38.8 | -38.9 | guide |  |
| 87 | Arbiter's Blade (11784) | 15.7 |  | -58.0 |  | -42.4 | -37.6 | -42.2 | -45.0 | -43.3 | -43.9 | -43.9 | guide |  |
| 130 | Serenity (12781) | 0.0 |  | -56.9 |  | -56.9 | -56.9 | -56.9 | -56.9 | -56.9 | -56.9 | -56.9 | unvalued: unmodelled chance on hit |  |
| 144 | Mass of McGowan (13006) | 4.9 |  | -67.0 |  | -62.1 | -62.9 | -62.1 | -63.8 | -63.1 | -62.9 | -62.8 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -70.6 |  | -70.6 | -70.6 | -70.6 | -70.6 | -70.6 | -70.6 | -70.6 | unvalued: unmodelled chance on hit |  |

## offhand (62 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 94.5 |  |  |  | 94.5 | 91.6 | 94.8 | 78.5 | 95.7 | 104.7 | 105.7 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 93.2 |  |  |  | 93.2 | 85.7 | 93.5 | 77.6 | 100.0 | 104.5 | 105.2 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 91.5 |  |  |  | 91.5 | 83.2 | 92.1 | 74.0 | 99.8 | 101.3 | 101.8 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 89.1 |  |  |  | 89.1 | 81.2 | 89.3 | 75.5 | 89.4 | 98.2 | 99.0 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 84.7 |  |  |  | 84.7 | 76.5 | 84.8 | 71.4 | 84.8 | 95.8 | 96.8 | top, top shield, guide |  |
| 6 | Intricately Runed Shield (18696) | 77.8 |  |  |  | 77.8 | 70.9 | 77.8 | 66.3 | 78.3 | 88.4 | 89.3 | top, top shield, guide |  |
| 7 | Skullflame Shield (1168) | 73.8 | 4.5 |  |  | 78.2 | 72.5 | 78.2 | 68.8 | 80.5 | 88.0 | 88.5 | top, top shield, guide |  |
| 8 | Draconian Deflector (12602) | 76.0 |  |  |  | 76.0 | 70.5 | 76.2 | 63.0 | 84.3 | 85.9 | 86.3 | top, top shield, guide |  |
| 9 | Barrier Shield (18499) | 75.4 |  |  |  | 75.4 | 69.8 | 75.9 | 62.0 | 82.9 | 85.2 | 85.6 | top, top shield, guide |  |
| 10 | Avalanchion's Stony Hide (18673) | 75.4 |  |  |  | 75.4 | 68.0 | 75.4 | 63.1 | 75.2 | 84.1 | 85.0 | top, top shield |  |
| 11 | Petrified Bark Shield (18352) | 73.0 |  |  |  | 73.0 | 66.7 | 73.0 | 62.8 | 74.1 | 83.8 | 84.9 | top |  |
| 12 | Draconian Aegis of the Legion (22336) | 75.8 |  |  |  | 75.8 | 69.8 | 75.8 | 65.0 | 76.8 | 84.1 | 84.8 | top, top shield, guide |  |
| 13 | Darrowshire Strongguard (14002) | 74.9 |  |  |  | 74.9 | 68.8 | 75.0 | 62.8 | 79.3 | 83.8 | 84.6 | top, guide |  |
| 14 | Bloodfur Bulwark (280063) | 75.6 |  |  |  | 75.6 | 69.5 | 76.1 | 61.1 | 82.1 | 83.6 | 84.0 | top, top shield, guide |  |
| 15 | Sacred Protector (16998) | 74.5 |  |  |  | 74.5 | 67.2 | 74.6 | 61.0 | 75.3 | 83.0 | 83.8 | top, guide |  |
| 16 | Rattlecage Buckler (14528) | 73.2 |  |  |  | 73.2 | 67.2 | 73.3 | 61.2 | 75.3 | 82.7 | 83.2 | top |  |
| 17 | Raptorscale Bulwark (280014) | 73.2 |  |  |  | 73.2 | 67.5 | 73.3 | 61.8 | 76.8 | 82.5 | 83.1 | top |  |
| 18 | Masterwork Shield of Blocking (10271, suffix 1678) | 69.0 |  |  |  | 69.0 | 65.4 | 70.0 | 53.9 | 82.8 | 74.5 | 74.2 | top, top shield |  |
| 19 | Hyperion Shield of Blocking (10367, suffix 1678) | 69.0 |  |  |  | 69.0 | 65.4 | 70.0 | 53.9 | 82.8 | 74.5 | 74.2 | top, top shield |  |
| 19 | Hyperion Shield of the Monkey (10367, suffix 612) | 72.0 |  |  |  | 72.0 | 65.5 | 72.1 | 59.7 | 75.1 | 81.2 | 81.8 | top |  |
| 20 | Exalted Shield of Blocking (14982, suffix 1678) | 69.0 |  |  |  | 69.0 | 65.4 | 70.0 | 53.9 | 82.8 | 74.5 | 74.2 | top, top shield |  |
| 20 | Exalted Shield of the Monkey (14982, suffix 612) | 72.0 |  |  |  | 72.0 | 65.5 | 72.1 | 59.7 | 75.1 | 81.2 | 81.8 | top |  |
| 21 | Triumphant Shield of the Monkey (15687, suffix 614) | 72.3 |  |  |  | 72.3 | 65.8 | 72.5 | 60.0 | 75.4 | 81.5 | 82.1 | top |  |
| 22 | Mercurial Guard of Blocking (10158, suffix 1678) | 68.0 |  |  |  | 68.0 | 64.5 | 69.0 | 53.0 | 81.8 | 73.3 | 73.0 | top |  |
| 23 | Argent Defender (13243) | 72.8 |  |  |  | 72.8 | 65.9 | 72.8 | 61.5 | 73.3 | 80.8 | 81.7 | top, guide |  |
| 24 | Husk of Nerub'enkan (13529) | 72.5 |  |  |  | 72.5 | 66.1 | 72.6 | 61.0 | 74.3 | 80.5 | 81.3 | top |  |
| 25 | Dreadguard's Protector (18756) | 72.1 |  |  |  | 72.1 | 66.0 | 72.0 | 61.9 | 73.2 | 80.5 | 81.2 | top |  |
| 26 | Antique Bulwark (281637) | 72.2 |  |  |  | 72.2 | 66.5 | 72.5 | 59.5 | 78.4 | 80.7 | 81.2 | top |  |
| 27 | Plague Defiled Buckler (276456) | 72.5 |  |  |  | 72.5 | 66.5 | 72.5 | 61.8 | 73.0 | 80.1 | 80.9 | top |  |
| 28 | Observer's Shield (18485) | 71.3 |  |  |  | 71.3 | 69.7 | 71.7 | 58.1 | 72.7 | 80.0 | 80.8 | top, guide |  |
| 29 | Garrett Family Crest (13083) | 69.5 |  |  |  | 69.5 | 64.5 | 69.7 | 57.9 | 73.4 | 80.2 | 80.5 | guide |  |
| 34 | Crest of Supremacy (10835) | 69.5 |  |  |  | 69.5 | 64.2 | 69.8 | 56.7 | 76.0 | 79.0 | 79.5 | top |  |
| 35 | Demon Guard of Blocking (10366, suffix 1675) | 66.0 |  |  |  | 66.0 | 62.1 | 66.8 | 52.7 | 76.7 | 71.8 | 71.8 | top |  |
| 49 | Blackskull Shield (1169) | 65.3 |  |  |  | 65.3 | 61.0 | 65.5 | 52.0 | 68.0 | 71.2 | 73.9 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 8.2 |  |  |  | 8.2 | 7.2 | 8.4 | 4.8 | 9.8 | 9.0 | 8.9 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 8.2 |  |  |  | 8.2 | 7.2 | 8.4 | 4.8 | 9.8 | 9.0 | 8.9 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 8.2 |  |  |  | 8.2 | 7.2 | 8.4 | 4.8 | 9.8 | 9.0 | 8.9 | top held |  |
| 95 | Elegant Scepter of Agility (15940, suffix 267) | 5.2 |  |  |  | 5.2 | 5.3 | 5.5 | 3.0 | 8.9 | 7.3 | 7.2 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 7.5 |  |  |  | 7.5 | 6.6 | 7.7 | 4.3 | 8.9 | 8.2 | 8.1 | top held |  |
| 96 | Bonecaster's Star of Agility (15986, suffix 267) | 5.2 |  |  |  | 5.2 | 5.3 | 5.5 | 3.0 | 8.9 | 7.3 | 7.2 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 7.5 |  |  |  | 7.5 | 6.6 | 7.7 | 4.3 | 8.9 | 8.2 | 8.1 | top held |  |
| 97 | Astral Orb of Agility (15987, suffix 267) | 5.2 |  |  |  | 5.2 | 5.3 | 5.5 | 3.0 | 8.9 | 7.3 | 7.2 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 7.5 |  |  |  | 7.5 | 6.6 | 7.7 | 4.3 | 8.9 | 8.2 | 8.1 | top held |  |
| 98 | Resplendent Orb of Agility (15988, suffix 267) | 5.2 |  |  |  | 5.2 | 5.3 | 5.5 | 3.0 | 8.9 | 7.3 | 7.2 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 7.5 |  |  |  | 7.5 | 6.6 | 7.7 | 4.3 | 8.9 | 8.2 | 8.1 | top held |  |
| 99 | Tome of Knowledge (13385) | 6.8 |  |  |  | 6.8 | 6.2 | 7.0 | 3.1 | 8.5 | 7.8 | 7.8 | top held |  |
| 100 | Tome of the Darkspear Prophecy (272087) | 8.4 |  |  |  | 8.4 | 7.0 | 8.4 | 4.5 | 7.1 | 7.5 | 7.6 | top held |  |
| 101 | Despair's End (278405) | 8.3 |  |  |  | 8.3 | 7.2 | 8.3 | 3.8 | 7.6 | 7.8 | 8.0 | top held |  |
| 103 | Councillor's Scepter of Agility (15939, suffix 212) | 4.9 |  |  |  | 4.9 | 5.0 | 5.2 | 2.8 | 8.3 | 6.9 | 6.7 | top held |  |
| 105 | Arachnidian Branch of Agility (15985, suffix 212) | 4.9 |  |  |  | 4.9 | 5.0 | 5.2 | 2.8 | 8.3 | 6.9 | 6.7 | top held |  |
| 108 | Skull of Burning Shadows (13524) | 2.4 |  |  |  | 2.4 | 7.8 | 2.6 | 2.4 | 2.4 | 2.5 | 2.3 | top held |  |
| 109 | Ancient Cornerstone Grimoire (17067) | 7.2 |  |  |  | 7.2 | 7.3 | 7.3 | 3.4 | 7.5 | 7.5 | 7.4 | top held, unvalued: unmodelled use |  |
| 110 | Brightly Glowing Stone (18523) | 7.5 |  |  |  | 7.5 | 6.5 | 7.5 | 5.2 | 6.0 | 6.3 | 6.4 | top held |  |
| 111 | Lei of the Lifegiver (19312) | 7.3 |  |  |  | 7.3 | 6.8 | 7.4 | 4.3 | 6.4 | 6.5 | 6.8 | top held |  |
| 115 | Faintly Glowing Orb (279912) | 7.0 |  |  |  | 7.0 | 6.5 | 7.0 | 4.4 | 6.0 | 6.3 | 6.2 | top held |  |
| 116 | Tome of the Lost (22253) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | 4.3 | 6.4 | 6.3 | 6.4 | top held |  |
| 119 | Therazane's Touch (19315) | 5.6 |  |  |  | 5.6 | 6.7 | 5.7 | 5.6 | 5.6 | 5.2 | 5.2 | top held |  |
| 127 | Kreeg's Mug (18425) | 3.5 |  |  |  | 3.5 | 3.0 | 3.4 | 4.5 | 1.4 | 1.8 | 1.7 | top held |  |
| 131 | Furbolg Medicine Pouch (16768) | 4.0 |  |  |  | 4.0 | 3.0 | 4.0 | 2.3 | 3.0 | 3.2 | 3.3 | unvalued: unmodelled use |  |
| 132 | Book of the Dead (13353) | 3.0 |  |  |  | 3.0 | 2.5 | 3.1 | -1.1 | 3.6 | 3.9 | 3.8 | unvalued: unmodelled use |  |
| 150 | Testament of Hope (13315) | 0.9 |  |  |  | 0.9 | 1.4 | 1.0 | 0.7 | 1.1 | 1.1 | 1.1 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -5.8 |  |  |  | -5.8 | -5.3 | -6.0 | -5.1 | -8.5 | -6.8 | -6.9 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 6.6 |  |  |  | 6.6 | 5.9 | 6.6 | 5.7 | 6.2 | 9.7 | 9.9 | top, current | yes |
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

