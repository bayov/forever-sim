# Shortlist: paladin_protection_balanced

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ad17cdfc1f43b9b90aeb`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.4% (above 8% hit), Defense 369.0 (below 440 Defense), miss+dodge+parry+block 46.7% (below uncrushable).

Final set: hit 8.4% (above 8% hit), Defense 398.0 (below 440 Defense), miss+dodge+parry+block 54.9% (below uncrushable).

Weights per point (the six largest):

- current: Parry 7.4321, Dodge 7.4207, Expertise 6.9950, SpellHaste -5.3984, Crit 3.6903, MeleeHaste 2.5166
- below 8% hit: Hit 11.9164, Expertise 9.6702, Parry 7.3624, MeleeHaste 6.0488, Dodge 5.6940, Crit 4.0250
- above 8% hit: Dodge 8.2031, Parry 7.6811, Expertise 7.4342, Crit 4.1824, SpellHaste -4.0996, MeleeHaste 2.9601
- below 440 Defense: SpellHaste -5.5799, Crit 3.9255, MeleeHaste -2.1873, Dodge 2.0828, Parry 1.6284, Block -1.2606
- above 440 Defense: Dodge 14.6278, Parry 14.1165, Expertise 10.3974, Block 8.0578, Crit 3.7521, SpellHaste -3.6635
- below uncrushable: Parry 8.9016, Dodge 7.6084, Expertise 4.7387, MeleeHaste 4.1042, Crit 4.0553, Hit 1.3520
- above uncrushable: Expertise 8.8329, Parry 8.2619, Dodge 6.8532, MeleeHaste 4.3898, Crit 3.9243, Hit 1.3982

## head (47 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Greathelm (280937) | 77.0 |  |  | 4.5 | 81.5 | 77.5 | 83.1 | 51.0 | 102.1 | 81.0 | 80.4 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Helm of the Unbreakable (278315) | 78.1 |  |  |  | 78.1 | 76.1 | 79.2 | 47.8 | 90.2 | 75.5 | 81.6 | top |  |
| 3 | Vanguard Greathelm (279490) | 79.6 |  |  |  | 79.6 | 73.9 | 80.1 | 57.4 | 85.7 | 80.1 | 80.1 | top |  |
| 4 | Judgement Crown (16955) | 71.9 |  |  |  | 71.9 | 69.2 | 72.3 | 54.2 | 74.1 | 75.9 | 75.6 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 5 | Helm of the Empty Vessel (278432) | 70.9 |  |  |  | 70.9 | 68.3 | 71.6 | 43.3 | 74.0 | 69.5 | 74.9 | top |  |
| 6 | Crown of the Crescent Hunt (278302) | 60.7 |  |  |  | 60.7 | 68.2 | 62.4 | 35.7 | 73.3 | 69.0 | 68.5 | top |  |
| 7 | Stalwart Helm (250599) | 53.2 |  |  |  | 53.2 | 73.1 | 54.0 | 46.4 | 52.1 | 52.8 | 53.1 | top, guide |  |
| 8 | Soulforge Faceguard (226989) | 66.1 |  |  | 3.4 | 69.5 | 62.2 | 70.0 | 46.9 | 72.1 | 70.3 | 70.6 | top, guide |  |
| 9 | Enriched Thorium Helm (250597) | 61.6 |  |  |  | 61.6 | 58.6 | 62.1 | 47.0 | 70.1 | 62.6 | 62.4 | top, guide |  |
| 10 | Mask of the Dreadmother (278936) | 52.4 |  |  |  | 52.4 | 49.4 | 53.4 | 33.3 | 68.4 | 55.7 | 54.9 | top |  |
| 11 | Helm of Awareness (18313) | 56.2 |  |  |  | 56.2 | 47.2 | 57.8 | 36.0 | 68.1 | 56.4 | 55.2 | top |  |
| 12 | Justice Crown (280930) | 63.8 |  |  | 1.7 | 65.4 | 60.8 | 65.7 | 47.8 | 65.3 | 67.2 | 67.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Enchanted Thorium Helm (12620) | 58.4 |  |  |  | 58.4 | 53.6 | 58.9 | 42.1 | 67.5 | 59.6 | 59.4 | top, guide |  |
| 14 | Roostkeeper's Visage (278273) | 54.3 |  |  |  | 54.3 | 53.1 | 55.3 | 29.9 | 66.8 | 50.9 | 54.4 | top |  |
| 15 | Howling Peak Helm (279515) | 53.7 |  |  |  | 53.7 | 48.5 | 54.9 | 30.1 | 66.4 | 62.8 | 62.4 | top |  |
| 16 | Crown of Vigilance (278451) | 61.7 |  |  |  | 61.7 | 55.7 | 62.6 | 41.1 | 63.0 | 65.6 | 65.9 | top |  |
| 17 | Greathelm of the Colossus (278258) | 62.0 |  |  |  | 62.0 | 65.5 | 62.4 | 48.3 | 57.2 | 60.3 | 60.8 | top |  |
| 18 | Lionheart Helm (12640) | 46.9 |  |  |  | 46.9 | 65.1 | 48.7 | 40.7 | 46.0 | 48.4 | 48.5 | top, guide |  |
| 19 | Thaloruun, Crown of the Wild King (278488) | 53.9 |  |  |  | 53.9 | 54.6 | 55.7 | 33.7 | 64.2 | 56.2 | 59.7 | top |  |
| 20 | The Black Helm (276071) | 56.5 |  |  |  | 56.5 | 51.6 | 56.9 | 40.8 | 64.0 | 57.3 | 57.1 | top, guide |  |
| 21 | Soulforge Greathelm (226976) | 58.0 |  |  | 3.4 | 61.4 | 57.1 | 62.1 | 45.5 | 61.4 | 63.6 | 63.9 | top |  |
| 22 | Helm of Valor (16731) | 60.3 |  |  | 2.2 | 62.6 | 55.5 | 62.8 | 46.7 | 62.3 | 63.4 | 63.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Justice Headpiece (280936) | 59.3 |  |  | 0.7 | 60.0 | 54.8 | 60.4 | 39.5 | 60.5 | 63.1 | 63.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Helm of the Executioner (22411) | 54.5 |  |  |  | 54.5 | 62.7 | 55.1 | 40.8 | 49.2 | 52.2 | 52.7 | top, guide |  |
| 25 | Exalted Helmet of the Monkey (14979, suffix 638) | 56.3 |  |  |  | 56.3 | 50.6 | 56.9 | 40.3 | 62.5 | 61.1 | 60.9 | top |  |
| 26 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 52.1 |  |  |  | 52.1 | 47.5 | 52.6 | 37.7 | 62.1 | 53.6 | 53.4 | top, guide |  |
| 27 | Hyperion Helm of the Monkey (10388, suffix 635) | 54.4 |  |  |  | 54.4 | 48.9 | 55.0 | 39.1 | 60.3 | 59.0 | 58.8 | top, guide |  |
| 28 | Lightforge Helm (16727) | 54.5 |  |  | 3.3 | 57.8 | 51.9 | 58.2 | 39.0 | 60.1 | 61.1 | 61.5 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Crown of the Blackmaw (278960) | 59.8 |  |  |  | 59.8 | 53.6 | 60.2 | 47.7 | 56.1 | 59.3 | 59.6 | top |  |
| 30 | Helm of Narv (2245) | 57.2 |  |  |  | 57.2 | 50.1 | 57.7 | 38.5 | 59.8 | 58.7 | 58.6 | top |  |
| 33 | Soulforge Crown (226981) | 51.2 |  |  | 3.4 | 54.6 | 51.3 | 55.5 | 38.4 | 56.2 | 58.7 | 58.3 | set partner |  |
| 37 | Beaststalker's Cap (16677) | 46.6 |  |  | 2.0 | 48.6 | 44.0 | 49.5 | 28.9 | 57.0 | 54.9 | 54.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Helm of the Murkwatch (278417) | 48.5 |  |  |  | 48.5 | 56.5 | 49.4 | 30.5 | 46.3 | 48.3 | 48.3 | top |  |
| 41 | Starsong Circlet (278457) | 42.8 |  |  |  | 42.8 | 56.5 | 43.9 | 26.0 | 38.9 | 40.3 | 40.1 | top |  |
| 43 | Mask of Festering Madness (278237) | 47.0 |  |  |  | 47.0 | 55.8 | 48.4 | 31.0 | 56.0 | 52.1 | 51.4 | top |  |
| 46 | Grand Crusader's Helm (18718) | 53.8 |  |  |  | 53.8 | 51.7 | 53.9 | 44.6 | 53.4 | 55.4 | 54.8 | top, guide |  |
| 67 | Blessed Plate Helm (250593) | 42.7 |  |  | 3.9 | 46.5 | 45.0 | 46.6 | 40.6 | 45.9 | 46.8 | 47.0 | top |  |
| 69 | Shadowcraft Cap (16707) | 38.0 |  |  | 1.7 | 39.7 | 36.9 | 40.5 | 24.6 | 46.6 | 44.3 | 43.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Imperial Plate Helm (12427) | 42.6 |  |  | 1.8 | 44.4 | 39.6 | 44.4 | 35.2 | 41.7 | 43.8 | 44.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 104 | Coif of Elements (16667) | 32.7 |  |  | 3.3 | 36.0 | 33.9 | 36.4 | 21.2 | 38.0 | 39.2 | 39.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Defias Enforcer's Mask (287019) | 32.0 |  |  |  | 32.0 | 30.7 | 32.5 | 16.1 | 31.4 | 27.2 | 31.4 | unvalued: set not in the sim |  |
| 148 | Dreadmist Mask (16698) | 21.0 |  |  | 3.3 | 24.3 | 22.8 | 24.7 | 10.6 | 25.5 | 26.2 | 26.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Wildheart Cowl (16720) | 17.8 |  |  | 4.0 | 21.8 | 21.3 | 22.3 | 9.4 | 24.5 | 25.4 | 24.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 169 | Magister's Crown (16686) | 17.0 |  |  | 3.3 | 20.3 | 18.4 | 20.7 | 7.3 | 22.5 | 22.7 | 22.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Devout Crown (16693) | 16.5 |  |  | 3.3 | 19.8 | 18.4 | 20.2 | 6.1 | 21.8 | 22.6 | 22.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 228 | Twilight Cultist Cowl (20408) | 3.6 |  |  |  | 3.6 | 3.3 | 3.6 | 3.1 | 3.7 | 3.8 | 3.9 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (49 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Oath of Elune (278538) | 26.9 |  |  |  | 26.9 | 23.2 | 28.0 | 13.4 | 37.7 | 25.8 | 24.9 | top |  |
| 2 | Talisman of Evasion (13177) | 17.4 |  |  |  | 17.4 | 17.2 | 18.8 | 7.1 | 37.4 | 21.5 | 20.2 | top, guide |  |
| 3 | Hunter's Trophy (278980) | 20.7 |  |  |  | 20.7 | 34.3 | 21.7 | 11.3 | 22.5 | 21.1 | 21.0 | top |  |
| 4 | Locket of Forbidden Love (279498) | 27.5 |  |  |  | 27.5 | 28.9 | 29.0 | 13.2 | 33.8 | 27.2 | 30.9 | top | yes |
| 5 | Evil Eye Pendant (18381) | 15.6 |  |  |  | 15.6 | 17.4 | 16.5 | 8.1 | 33.3 | 21.8 | 21.0 | top |  |
| 6 | Great Bear's Mark (278323) | 25.6 |  |  |  | 25.6 | 26.8 | 26.3 | 9.9 | 33.0 | 22.4 | 26.2 | top, current |  |
| 7 | Amulet of the Darkmoon (19491) | 23.2 |  |  |  | 23.2 | 21.9 | 23.8 | 14.1 | 30.3 | 27.0 | 26.5 | top |  |
| 8 | Gorget of Remorse (278475) | 23.5 |  |  |  | 23.5 | 28.8 | 24.1 | 9.7 | 23.3 | 17.9 | 22.7 | top |  |
| 9 | Skywarden Pendant (278298) | 17.9 |  |  |  | 17.9 | 26.9 | 19.0 | 10.8 | 22.0 | 20.1 | 19.7 | top |  |
| 10 | Verek's Collar (11755) | 16.3 |  |  |  | 16.3 | 14.1 | 17.2 | 7.4 | 26.5 | 16.3 | 15.4 | top, guide |  |
| 11 | Horn of Ve'han (275736) | 14.4 |  |  |  | 14.4 | 26.3 | 15.3 | 7.3 | 18.4 | 13.3 | 13.2 | top, guide |  |
| 12 | Medallion of Grand Marshal Morris (13091) | 12.9 |  |  |  | 12.9 | 13.8 | 13.4 | 6.3 | 26.2 | 14.7 | 14.1 | top, guide |  |
| 13 | Onyxia Tooth Pendant (18404) | 17.1 |  |  |  | 17.1 | 25.8 | 18.3 | 11.3 | 17.9 | 17.5 | 17.3 | top |  |
| 14 | King's Covenant (278495) | 13.0 |  |  |  | 13.0 | 25.6 | 13.6 | 9.8 | 12.6 | 12.1 | 12.1 | top |  |
| 15 | Prismatic Pendant of Eluding (12048, suffix 1773) | 13.7 |  |  |  | 13.7 | 12.1 | 14.8 | 5.7 | 25.3 | 16.4 | 15.4 | top |  |
| 15 | Prismatic Pendant of the Beast (12048, suffix 990309) | 15.4 |  |  |  | 15.4 | 13.4 | 15.7 | 9.3 | 16.3 | 15.6 | 15.5 | top |  |
| 15 | Prismatic Pendant of the Monkey (12048, suffix 613) | 15.8 |  |  |  | 15.8 | 13.8 | 16.1 | 9.1 | 18.4 | 17.0 | 16.8 | top |  |
| 15 | Prismatic Pendant of the Monkey (12048, suffix 612) | 15.7 |  |  |  | 15.7 | 13.9 | 16.1 | 9.0 | 19.0 | 17.3 | 17.1 | top |  |
| 16 | Jungle Necklace of Eluding (12046, suffix 1769) | 13.0 |  |  |  | 13.0 | 11.4 | 14.1 | 5.3 | 24.1 | 15.5 | 14.5 | top |  |
| 17 | Scout's Medallion (19534) | 18.5 |  |  |  | 18.5 | 16.8 | 19.0 | 10.6 | 23.7 | 21.3 | 20.9 | top |  |
| 18 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 12.3 |  |  |  | 12.3 | 10.7 | 13.3 | 4.9 | 22.9 | 14.5 | 13.5 | top |  |
| 19 | Swamp Pendant of Eluding (12045, suffix 1766) | 12.3 |  |  |  | 12.3 | 10.7 | 13.3 | 4.9 | 22.9 | 14.5 | 13.5 | top |  |
| 20 | Arctic Pendant of Eluding (12044, suffix 1764) | 11.6 |  |  |  | 11.6 | 10.0 | 12.6 | 4.5 | 21.8 | 13.5 | 12.6 | top |  |
| 21 | Shockseed Amulet (278546) | 20.5 |  |  |  | 20.5 | 18.8 | 21.0 | 15.0 | 17.9 | 18.7 | 18.4 | top |  |
| 22 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 10.9 |  |  |  | 10.9 | 9.3 | 11.9 | 4.1 | 20.6 | 12.5 | 11.6 | top |  |
| 23 | Vermilion Necklace of the Monkey (12027, suffix 611) | 15.0 |  |  |  | 15.0 | 13.2 | 15.3 | 8.6 | 17.8 | 16.4 | 16.2 | top |  |
| 24 | Obsidian Pendant of Eluding (12035, suffix 1760) | 10.9 |  |  |  | 10.9 | 9.3 | 11.9 | 4.1 | 20.6 | 12.5 | 11.6 | top |  |
| 25 | Granite Necklace of Eluding (12036, suffix 1760) | 10.9 |  |  |  | 10.9 | 9.3 | 11.9 | 4.1 | 20.6 | 12.5 | 11.6 | top |  |
| 25 | Granite Necklace of the Defender (12036, suffix 990424) | 14.0 |  |  |  | 14.0 | 13.3 | 14.2 | 8.6 | 17.6 | 13.4 | 13.2 | top |  |
| 25 | Granite Necklace of the Monkey (12036, suffix 611) | 15.0 |  |  |  | 15.0 | 13.2 | 15.3 | 8.6 | 17.8 | 16.4 | 16.2 | top |  |
| 26 | Nacreous Shell Necklace (22403) | 11.4 |  |  |  | 11.4 | 20.4 | 12.0 | 5.4 | 10.0 | 10.4 | 10.5 | top, guide |  |
| 27 | Whisperchain Amulet (278453) | 19.8 |  |  |  | 19.8 | 19.1 | 20.3 | 16.8 | 18.1 | 19.1 | 18.5 | top |  |
| 28 | Star of Mystaria (12103) | 8.0 |  |  |  | 8.0 | 19.9 | 8.7 | 1.2 | 6.7 | 7.6 | 7.4 | top |  |
| 29 | Everstaring Abomination Eye (284097) | 12.0 |  |  |  | 12.0 | 19.8 | 12.5 | 5.9 | 8.8 | 10.0 | 9.9 | top |  |
| 33 | Artifact Seeker's Pendant (277202) | 18.5 |  |  |  | 18.5 | 16.2 | 18.7 | 11.4 | 19.4 | 18.6 | 18.5 | top |  |
| 34 | Pendant of Celerity (22340) | 9.2 |  |  |  | 9.2 | 19.1 | 9.9 | 4.9 | 13.0 | 11.2 | 10.9 | top |  |
| 35 | Scout's Medallion (19535) | 14.8 |  |  |  | 14.8 | 13.4 | 15.2 | 8.5 | 19.0 | 17.0 | 16.7 | top |  |
| 37 | Sunprism Pendant (20649) | 14.0 |  |  |  | 14.0 | 12.8 | 14.4 | 8.0 | 18.4 | 16.4 | 16.1 | top |  |
| 38 | Beads of Ogre Might (22150) | 9.4 |  |  |  | 9.4 | 18.2 | 9.8 | 5.8 | 6.8 | 7.4 | 7.4 | top |  |
| 39 | Woven Ivy Necklace (19159) | 15.4 |  |  |  | 15.4 | 13.8 | 15.7 | 9.4 | 17.7 | 16.4 | 16.2 | top |  |
| 40 | Orb of the Darkmoon (19426) | 16.7 |  |  |  | 16.7 | 16.8 | 16.8 | 12.2 | 15.0 | 15.2 | 14.9 | top, guide |  |
| 42 | Riptide Pendant (278933) | 14.8 |  |  |  | 14.8 | 13.8 | 15.3 | 11.8 | 12.7 | 13.6 | 13.5 | top |  |
| 43 | Eskhandar's Collar (18205) | 14.8 |  |  |  | 14.8 | 13.1 | 15.3 | 11.0 | 12.3 | 13.2 | 13.2 | top |  |
| 49 | Emberfury Talisman (12929) | 12.4 |  |  |  | 12.4 | 11.6 | 12.9 | 9.9 | 10.8 | 11.4 | 11.3 | top |  |
| 56 | Archlight Talisman (15856) | 11.3 |  |  |  | 11.3 | 10.5 | 11.4 | 5.5 | 11.0 | 11.1 | 11.1 | guide |  |
| 58 | Beads of Ogre Mojo (22149) | 10.9 |  |  |  | 10.9 | 10.3 | 11.1 | 4.9 | 11.1 | 11.1 | 11.1 | guide |  |
| 75 | Drakefire Amulet (16309) | 8.0 |  |  |  | 8.0 | 6.1 | 8.0 | 4.6 | 5.9 | 6.5 | 6.6 | guide |  |
| 80 | Lei of Lilies (1315) | 6.7 |  |  |  | 6.7 | 6.2 | 6.9 | 2.0 | 5.9 | 6.8 | 6.4 | unvalued: unmodelled use |  |
| 88 | Lady Alizabeth's Pendant (13002) | 5.1 |  |  |  | 5.1 | 5.0 | 5.3 | 1.0 | 4.8 | 5.5 | 5.0 | guide |  |

## shoulder (44 of 2199 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 73.0 |  |  |  | 73.0 | 72.7 | 74.2 | 47.0 | 91.4 | 75.8 | 79.9 | top, current | yes |
| 2 | Justice Pauldrons (280942) | 66.3 |  |  | 4.5 | 70.8 | 65.3 | 71.4 | 50.7 | 77.8 | 75.7 | 76.2 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Defiler's Plate Spaulders (20212) | 62.5 |  |  | 2.3 | 64.8 | 59.2 | 65.3 | 48.7 | 69.9 | 69.0 | 68.9 | top |  |
| 4 | Soulforge Pauldrons (226987) | 52.3 |  |  | 3.4 | 55.7 | 52.3 | 56.7 | 36.8 | 68.2 | 56.7 | 56.2 | top, guide |  |
| 5 | Justice Pauldrons (273918) | 57.7 |  |  | 4.5 | 62.2 | 57.4 | 62.6 | 44.8 | 67.9 | 66.5 | 66.9 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Drake Root Pauldrons (278394) | 62.0 |  |  |  | 62.0 | 56.9 | 62.5 | 47.1 | 67.5 | 66.7 | 66.6 | top |  |
| 7 | Defiler's Lamellar Spaulders (20184) | 58.7 |  |  |  | 58.7 | 53.9 | 59.4 | 41.3 | 66.2 | 64.9 | 64.8 | top |  |
| 8 | Stockade Pauldrons (14552) | 54.5 |  |  |  | 54.5 | 51.6 | 55.1 | 39.8 | 66.1 | 56.3 | 55.9 | top, guide |  |
| 9 | Pauldrons of Zin-Azshari (278526) | 60.5 |  |  |  | 60.5 | 59.6 | 61.0 | 39.5 | 64.0 | 59.9 | 64.3 | top |  |
| 10 | Justice Spaulders (280929) | 55.0 |  |  | 1.7 | 56.7 | 63.4 | 57.3 | 42.2 | 55.4 | 57.4 | 58.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Mantle of the Greatstag (278212) | 45.3 |  |  |  | 45.3 | 43.0 | 46.2 | 28.1 | 62.1 | 48.6 | 47.8 | top |  |
| 12 | Spaulders of Valor (16733) | 51.4 |  |  | 2.2 | 53.6 | 49.5 | 54.1 | 39.8 | 61.2 | 56.8 | 56.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Darkspear Epaulets (272106) | 49.8 |  |  |  | 49.8 | 46.8 | 51.2 | 35.4 | 61.1 | 57.4 | 56.8 | top |  |
| 14 | Darkspear Mantle (272107) | 58.7 |  |  |  | 58.7 | 52.7 | 59.2 | 46.5 | 54.9 | 57.7 | 58.0 | top |  |
| 15 | Darkspear Spaulders (272108) | 58.7 |  |  |  | 58.7 | 51.7 | 59.2 | 45.6 | 54.2 | 57.5 | 57.8 | top |  |
| 16 | Justice Epaulets (280935) | 54.6 |  |  | 0.7 | 55.3 | 51.1 | 56.1 | 40.3 | 55.3 | 57.9 | 58.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Defiler's Chain Pauldrons (20158) | 46.4 |  |  | 2.3 | 48.8 | 43.9 | 49.6 | 29.0 | 57.7 | 55.4 | 55.1 | top |  |
| 18 | Soulforge Spaulders (226969) | 49.6 |  |  | 3.4 | 53.0 | 52.0 | 53.6 | 33.8 | 56.6 | 52.6 | 56.9 | top, guide |  |
| 19 | Skullforged Pauldrons (278925) | 44.1 |  |  |  | 44.1 | 40.4 | 45.1 | 25.0 | 56.0 | 52.8 | 52.5 | top |  |
| 20 | Patient Terror Pauldrons (278425) | 53.6 |  |  |  | 53.6 | 48.0 | 54.3 | 38.2 | 53.0 | 55.5 | 55.8 | top |  |
| 21 | Bleak Eye Shoulderplates (280075) | 48.7 |  |  |  | 48.7 | 43.7 | 49.3 | 32.3 | 55.2 | 54.3 | 54.3 | top |  |
| 22 | Warder's Pauldrons (250578) | 42.3 |  |  |  | 42.3 | 41.0 | 42.9 | 30.7 | 55.1 | 44.7 | 44.3 | top, guide |  |
| 23 | Spaulders of the King's Hunt (278410) | 47.0 |  |  |  | 47.0 | 53.3 | 48.2 | 27.6 | 54.7 | 52.7 | 52.5 | top |  |
| 24 | Bile-etched Spaulders (18384) | 43.8 |  |  |  | 43.8 | 41.7 | 44.3 | 31.1 | 54.2 | 47.6 | 47.4 | guide |  |
| 25 | Justice Spaulders (273910) | 47.1 |  |  | 1.7 | 48.8 | 54.1 | 49.3 | 36.5 | 47.8 | 49.5 | 50.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 26 | Ebonsteel Spaulders (12557) | 51.3 |  |  |  | 51.3 | 46.1 | 51.6 | 39.0 | 53.5 | 54.0 | 54.1 | top, guide |  |
| 28 | Lightforge Spaulders (16729) | 45.9 |  |  | 3.3 | 49.2 | 53.1 | 49.8 | 34.9 | 49.8 | 51.0 | 51.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Mantle of Desire (278968) | 41.8 |  |  |  | 41.8 | 48.7 | 43.6 | 28.8 | 44.8 | 51.1 | 52.6 | top |  |
| 38 | Pauldrons of the Hollow God (278431) | 37.1 |  |  |  | 37.1 | 49.3 | 38.1 | 22.7 | 37.2 | 38.3 | 38.6 | top |  |
| 39 | Justice Epaulets (273914) | 46.2 |  |  | 0.7 | 46.8 | 43.2 | 47.5 | 34.3 | 46.9 | 49.2 | 49.3 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 44 | Soulforge Epaulets (226979) | 40.2 |  |  | 3.4 | 43.6 | 40.4 | 43.9 | 30.6 | 45.0 | 46.9 | 46.8 | set partner |  |
| 45 | Slamshot Shoulders (13166) | 45.7 |  |  |  | 45.7 | 44.7 | 46.0 | 34.4 | 41.7 | 44.2 | 44.6 | top, guide |  |
| 59 | Beaststalker's Mantle (16679) | 35.9 |  |  | 2.0 | 37.9 | 34.1 | 38.4 | 24.0 | 41.8 | 41.3 | 41.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Shadowcraft Spaulders (16708) | 30.2 |  |  | 1.7 | 31.9 | 31.9 | 32.7 | 21.0 | 40.8 | 37.2 | 36.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Blessed Plate Pauldrons (250586) | 33.4 |  |  | 3.9 | 37.3 | 35.4 | 37.3 | 32.0 | 36.5 | 37.4 | 37.6 | set partner |  |
| 95 | Stormshroud Shoulders (15058) | 27.8 |  |  | 1.7 | 29.5 | 25.2 | 30.8 | 19.4 | 34.5 | 28.9 | 28.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 96 | Imperial Plate Shoulders (12428) | 32.5 |  |  | 1.8 | 34.2 | 30.7 | 34.2 | 27.6 | 32.6 | 34.2 | 34.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 107 | Pauldrons of Elements (16669) | 27.4 |  |  | 3.3 | 30.7 | 26.9 | 31.0 | 17.9 | 31.0 | 32.5 | 32.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Wildheart Spaulders (16718) | 16.9 |  |  | 4.0 | 20.8 | 19.5 | 21.1 | 10.6 | 22.4 | 23.0 | 22.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Dreadmist Mantle (16701) | 19.4 |  |  | 3.3 | 22.7 | 20.3 | 22.9 | 12.9 | 22.0 | 22.6 | 22.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Defias Enforcer's Shoulderpads (276741) | 20.7 |  |  |  | 20.7 | 18.2 | 20.9 | 15.5 | 18.1 | 19.2 | 19.3 | unvalued: set not in the sim |  |
| 180 | Magister's Mantle (16689) | 12.1 |  |  | 3.3 | 15.4 | 14.1 | 15.6 | 6.1 | 17.3 | 17.4 | 17.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Devout Mantle (16695) | 8.1 |  |  | 3.3 | 11.4 | 11.2 | 11.8 | 2.4 | 14.4 | 14.7 | 14.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Mantle (20406) | 3.3 |  |  |  | 3.3 | 3.0 | 3.3 | 2.8 | 3.4 | 3.5 | 3.6 | unvalued: set not in the sim |  |

## back (40 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 29.2 |  |  |  | 29.2 | 33.2 | 30.2 | 9.3 | 42.9 | 26.2 | 32.4 | top |  |
| 2 | Shifting Cloak (18511) | 28.5 |  |  |  | 28.5 | 25.2 | 29.8 | 14.9 | 42.3 | 32.5 | 31.3 | top, guide |  |
| 3 | Omenfur Pelt (278962) | 26.2 |  |  |  | 26.2 | 37.0 | 27.4 | 15.4 | 31.6 | 29.0 | 28.7 | top |  |
| 4 | Regent's Veil (278550) | 26.1 |  |  |  | 26.1 | 32.7 | 26.7 | 15.7 | 26.6 | 23.5 | 23.5 | top |  |
| 5 | Phantom Commander Cloak (278259) | 19.8 |  |  |  | 19.8 | 20.0 | 20.5 | 12.4 | 31.0 | 26.4 | 25.7 | top |  |
| 6 | Astral Veil (278539) | 20.9 |  |  |  | 20.9 | 30.7 | 21.5 | 12.7 | 19.1 | 19.5 | 19.6 | top, current | yes |
| 7 | Cloak of the Unerring (278412) | 22.7 |  |  |  | 22.7 | 30.5 | 23.3 | 15.0 | 22.5 | 22.2 | 22.1 | top |  |
| 8 | Shadow Prowler's Cloak (22269) | 21.0 |  |  |  | 21.0 | 19.2 | 21.5 | 12.7 | 26.9 | 24.3 | 24.0 | top |  |
| 9 | Redoubt Cloak (18495) | 19.6 |  |  |  | 19.6 | 18.1 | 20.0 | 11.2 | 26.9 | 19.6 | 19.3 | top, guide |  |
| 10 | Shroud of Bygone Thrones (278514) | 22.4 |  |  |  | 22.4 | 20.3 | 22.9 | 11.4 | 26.8 | 25.3 | 25.2 | top |  |
| 11 | Decayer's Drape (278270) | 18.5 |  |  |  | 18.5 | 26.7 | 19.1 | 12.0 | 16.2 | 16.7 | 16.4 | top |  |
| 12 | Stalwart Cloak (272415) | 20.0 |  |  |  | 20.0 | 26.5 | 20.5 | 13.2 | 16.4 | 17.8 | 18.0 | top, guide |  |
| 13 | Eskhandar's Pelt (18204) | 17.8 |  |  |  | 17.8 | 25.9 | 18.7 | 13.0 | 14.7 | 15.9 | 15.9 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 23.2 |  |  |  | 23.2 | 20.4 | 23.4 | 15.4 | 24.3 | 23.7 | 23.6 | top |  |
| 15 | Blisterbane Wrap (12552) | 16.7 |  |  |  | 16.7 | 16.7 | 17.2 | 11.6 | 24.0 | 21.3 | 20.6 | top |  |
| 16 | Cloak of Warding (18413) | 14.9 |  |  |  | 14.9 | 15.0 | 15.2 | 11.2 | 22.8 | 17.3 | 17.0 | top |  |
| 17 | Predator's Shroud (287044) | 20.7 |  |  |  | 20.7 | 18.1 | 21.0 | 12.9 | 22.2 | 21.3 | 21.1 | top |  |
| 18 | Cape of the Black Baron (13340) | 14.5 |  |  |  | 14.5 | 14.7 | 14.9 | 9.6 | 21.8 | 18.7 | 18.3 | top |  |
| 19 | Arcanoweave Cloak (272411) | 11.1 |  |  |  | 11.1 | 21.7 | 11.7 | 7.1 | 11.3 | 11.1 | 11.2 | top, guide |  |
| 20 | Howler's Furs (272414) | 13.1 |  |  |  | 13.1 | 21.5 | 13.5 | 8.8 | 10.4 | 11.1 | 11.2 | top |  |
| 21 | The Emperor's New Cape (11930) | 20.8 |  |  |  | 20.8 | 17.7 | 21.1 | 12.7 | 21.4 | 20.9 | 20.8 | top |  |
| 22 | Cloak of Wild Majesty (280205) | 13.0 |  |  |  | 13.0 | 19.8 | 15.0 | 0.1 | 13.2 | 19.3 | 20.4 | top |  |
| 23 | Dark Phantom Cape (13122) | 12.2 |  |  |  | 12.2 | 12.8 | 12.8 | 6.8 | 20.1 | 17.2 | 16.6 | top |  |
| 24 | Drape of the Black Thorn (278215) | 19.6 |  |  |  | 19.6 | 17.4 | 20.1 | 14.8 | 16.8 | 17.9 | 17.9 | top |  |
| 25 | Master's Cloak of Agility (10249, suffix 267) | 12.7 |  |  |  | 12.7 | 12.8 | 13.2 | 7.9 | 20.1 | 17.1 | 16.7 | top |  |
| 25 | Master's Cloak of the Monkey (10249, suffix 611) | 17.2 |  |  |  | 17.2 | 15.2 | 17.5 | 10.5 | 20.1 | 18.7 | 18.5 | top |  |
| 26 | Adventurer's Cape of Agility (10258, suffix 267) | 12.7 |  |  |  | 12.7 | 12.8 | 13.2 | 7.9 | 20.1 | 17.1 | 16.7 | top |  |
| 27 | Masterwork Cape of Agility (10267, suffix 267) | 12.7 |  |  |  | 12.7 | 12.8 | 13.2 | 7.9 | 20.1 | 17.1 | 16.7 | top |  |
| 27 | Masterwork Cape of the Monkey (10267, suffix 611) | 17.2 |  |  |  | 17.2 | 15.2 | 17.5 | 10.5 | 20.1 | 18.7 | 18.5 | top |  |
| 28 | Supreme Cape of Agility (15437, suffix 267) | 12.7 |  |  |  | 12.7 | 12.8 | 13.2 | 7.9 | 20.1 | 17.1 | 16.7 | top |  |
| 28 | Supreme Cape of the Monkey (15437, suffix 611) | 17.2 |  |  |  | 17.2 | 15.2 | 17.5 | 10.5 | 20.1 | 18.7 | 18.5 | top |  |
| 32 | Sapphiron Drape (17078) | 19.6 |  |  |  | 19.6 | 18.7 | 20.0 | 13.0 | 19.2 | 19.4 | 19.4 | top |  |
| 34 | Fel Cape (279269) | 19.3 |  |  |  | 19.3 | 16.3 | 19.8 | 13.7 | 16.1 | 17.6 | 17.6 | top, guide |  |
| 35 | Bloodmoon Cloak (12967) | 18.6 |  |  |  | 18.6 | 15.7 | 18.8 | 11.3 | 19.5 | 17.0 | 17.0 | top, guide |  |
| 44 | Pale Moon Cloak (18734) | 17.0 |  |  |  | 17.0 | 18.7 | 17.1 | 13.5 | 15.2 | 16.2 | 15.8 | top |  |
| 45 | Cloak of the Tidemistress (276737) | 16.6 |  |  |  | 16.6 | 18.6 | 16.9 | 10.9 | 13.6 | 14.8 | 14.9 | top, guide |  |
| 53 | Chromatic Cloak (18509) | 17.5 |  |  |  | 17.5 | 16.8 | 18.0 | 15.5 | 16.8 | 17.9 | 17.3 | top |  |
| 56 | Regal Direhorn Drape (280045) | 17.2 |  |  |  | 17.2 | 16.0 | 17.2 | 13.2 | 14.9 | 15.3 | 15.4 | top, guide |  |
| 57 | Phantasmal Cloak (18689) | 17.1 |  |  |  | 17.1 | 14.9 | 17.1 | 12.6 | 15.0 | 15.9 | 16.0 | top |  |
| 59 | Frostwolf Advisor's Cloak (19085) | 16.6 |  |  |  | 16.6 | 15.3 | 16.7 | 12.6 | 14.4 | 14.8 | 14.9 | top |  |

## chest (49 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 86.6 |  |  | 4.5 | 91.1 | 86.2 | 92.9 | 58.2 | 114.4 | 91.3 | 90.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Warden's Resolve (278979) | 93.3 |  |  |  | 93.3 | 85.5 | 93.8 | 71.2 | 102.8 | 101.6 | 102.0 | top | yes |
| 3 | Convergence Plate (278500) | 88.4 |  |  |  | 88.4 | 85.3 | 89.1 | 59.5 | 91.6 | 87.4 | 92.8 | top |  |
| 4 | Soulforge Chestguards (226992) | 79.7 |  |  | 3.4 | 83.1 | 79.4 | 84.1 | 50.4 | 92.3 | 82.6 | 87.7 | top, guide |  |
| 5 | Justice Breastplate (280928) | 85.2 |  |  | 1.7 | 86.9 | 84.6 | 87.8 | 54.6 | 91.2 | 84.9 | 92.1 | top, current: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Breastplate of the Chromatic Flight (12895) | 80.0 |  |  |  | 80.0 | 73.8 | 80.8 | 58.4 | 91.9 | 85.0 | 84.7 | top, guide |  |
| 7 | Ironoak Breastplate (278207) | 81.0 |  |  |  | 81.0 | 73.4 | 81.6 | 58.2 | 91.0 | 82.1 | 81.9 | top |  |
| 8 | Deathbone Chestplate (14624) | 61.4 |  |  | 3.3 | 64.7 | 62.4 | 65.7 | 43.7 | 89.3 | 71.5 | 70.8 | top, guide |  |
| 9 | Warrior's Embrace (10845) | 64.3 |  |  |  | 64.3 | 58.3 | 66.1 | 42.0 | 88.1 | 69.1 | 67.6 | top |  |
| 10 | Warplate of Burden (278452) | 72.3 |  |  |  | 72.3 | 70.5 | 73.5 | 59.8 | 84.5 | 82.1 | 81.7 | top |  |
| 11 | Ornate Adamantium Breastplate (15413) | 71.3 |  |  |  | 71.3 | 65.9 | 71.8 | 53.5 | 83.2 | 74.6 | 74.4 | top, guide |  |
| 12 | Kromcrush's Chestplate (18503) | 66.2 |  |  |  | 66.2 | 62.4 | 66.8 | 50.7 | 79.2 | 70.2 | 69.9 | top |  |
| 13 | Cuirass of the Broken Oath (278275) | 66.9 |  |  |  | 66.9 | 61.4 | 68.7 | 43.0 | 79.1 | 76.3 | 75.7 | top |  |
| 14 | Enriched Thorium Breastplate (250595) | 68.4 |  |  |  | 68.4 | 63.7 | 69.0 | 51.1 | 77.8 | 69.9 | 69.7 | top, guide |  |
| 15 | Dynastic Breastplate (279486) | 71.2 |  |  |  | 71.2 | 77.7 | 72.5 | 57.3 | 66.9 | 70.8 | 71.1 | top |  |
| 16 | Justice Tunic (280934) | 72.7 |  |  | 0.7 | 73.4 | 66.4 | 74.2 | 53.2 | 73.3 | 76.4 | 77.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 17 | Enchanted Thorium Breastplate (12618) | 66.6 |  |  |  | 66.6 | 61.0 | 67.1 | 49.0 | 75.8 | 68.3 | 68.1 | top, guide |  |
| 18 | Ursa's Embrace (21322) | 50.4 |  |  |  | 50.4 | 50.3 | 51.5 | 36.7 | 74.5 | 60.5 | 59.6 | top |  |
| 19 | Dreambound Husk (278429) | 52.9 |  |  |  | 52.9 | 51.9 | 53.9 | 35.3 | 72.8 | 57.5 | 56.6 | top |  |
| 20 | Soulforge Breastplate (226973) | 66.2 |  |  | 3.4 | 69.6 | 65.1 | 70.3 | 53.7 | 69.8 | 72.1 | 72.4 | top |  |
| 21 | Scarletfang Vest (278935) | 50.3 |  |  |  | 50.3 | 72.3 | 52.8 | 25.6 | 70.8 | 57.7 | 61.4 | top |  |
| 22 | Aerieguard Breastplate (278296) | 65.6 |  |  |  | 65.6 | 60.1 | 66.1 | 42.7 | 68.7 | 71.3 | 71.4 | top |  |
| 23 | Breastplate of Valor (16730) | 65.1 |  |  | 2.2 | 67.3 | 61.3 | 67.7 | 50.0 | 69.4 | 70.7 | 70.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Hyperion Armor of the Monkey (10384, suffix 638) | 63.2 |  |  |  | 63.2 | 56.9 | 63.8 | 46.3 | 69.7 | 68.6 | 68.4 | top |  |
| 25 | Exalted Harness of Agility (14975, suffix 371) | 55.1 |  |  |  | 55.1 | 52.6 | 56.0 | 41.5 | 70.4 | 66.0 | 65.4 | top |  |
| 25 | Exalted Harness of the Defender (14975, suffix 990600) | 61.6 |  |  |  | 61.6 | 57.3 | 62.0 | 46.3 | 70.2 | 63.2 | 63.1 | top |  |
| 25 | Exalted Harness of the Monkey (14975, suffix 638) | 63.2 |  |  |  | 63.2 | 56.9 | 63.8 | 46.3 | 69.7 | 68.6 | 68.4 | top |  |
| 26 | General's Ceremonial Plate (12970) | 68.2 |  |  |  | 68.2 | 58.8 | 68.3 | 52.0 | 63.7 | 67.6 | 68.0 | top |  |
| 28 | Soulforge Embrace (226984) | 60.8 |  |  | 3.4 | 64.2 | 58.5 | 64.5 | 44.8 | 64.2 | 67.2 | 67.1 | set partner |  |
| 33 | Tunic of the Restless (278449) | 55.0 |  |  |  | 55.0 | 64.2 | 56.6 | 36.8 | 65.9 | 61.7 | 60.7 | top |  |
| 36 | Lightforge Breastplate (16726) | 57.8 |  |  | 3.3 | 61.1 | 55.1 | 61.7 | 43.5 | 60.9 | 64.0 | 64.1 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Carapace of Anub'shiah (11678) | 61.2 |  |  |  | 61.2 | 55.3 | 61.6 | 46.6 | 63.5 | 64.1 | 64.0 | top |  |
| 38 | Ritualforged Breastplate (280210) | 58.0 |  |  |  | 58.0 | 63.7 | 58.6 | 41.6 | 55.4 | 57.2 | 57.6 | top |  |
| 40 | Blightbark Hauberk (278251) | 49.3 |  |  |  | 49.3 | 62.9 | 50.4 | 33.2 | 48.3 | 50.1 | 49.9 | top |  |
| 42 | Beaststalker's Tunic (16674) | 49.7 |  |  | 2.0 | 51.7 | 47.8 | 52.6 | 32.6 | 61.6 | 59.1 | 58.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Energized Chestplate (18312) | 59.3 |  |  |  | 59.3 | 53.9 | 59.5 | 44.2 | 58.0 | 60.2 | 60.6 | guide |  |
| 47 | Silithid Queen's Husk (286590) | 59.7 |  |  |  | 59.7 | 52.9 | 60.1 | 47.2 | 56.1 | 59.4 | 59.6 | top |  |
| 72 | Blessed Plate Chest (250594) | 47.8 |  |  | 3.9 | 51.7 | 49.0 | 51.7 | 44.6 | 51.1 | 52.6 | 52.8 | set partner |  |
| 78 | Shadowcraft Tunic (16721) | 39.3 |  |  | 1.7 | 41.0 | 46.9 | 42.3 | 25.2 | 51.5 | 47.8 | 46.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Imperial Plate Chest (12422) | 49.1 |  |  | 1.8 | 50.8 | 45.5 | 50.8 | 40.8 | 48.4 | 50.8 | 51.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 99 | Vest of Elements (16666) | 41.1 |  |  | 3.3 | 44.4 | 41.1 | 44.7 | 30.1 | 45.2 | 46.2 | 46.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Defias Enforcer's Chest (287020) | 35.6 |  |  |  | 35.6 | 33.6 | 36.3 | 24.1 | 44.3 | 40.8 | 40.3 | unvalued: set not in the sim |  |
| 157 | Stormshroud Armor (15056) | 24.0 |  |  | 1.7 | 25.7 | 23.9 | 27.5 | 19.6 | 33.4 | 27.4 | 26.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 169 | Dragonscale Breastplate (8367) | 30.4 |  |  |  | 30.4 | 27.9 | 30.4 | 26.0 | 29.5 | 30.7 | 30.6 | unvalued: unmodelled use |  |
| 183 | Wildheart Vest (16706) | 20.7 |  |  | 4.0 | 24.7 | 23.2 | 25.1 | 11.0 | 26.8 | 28.1 | 27.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 201 | Dreadmist Robe (16700) | 21.3 |  |  | 3.3 | 24.6 | 20.3 | 25.0 | 8.5 | 24.5 | 26.0 | 25.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 224 | Devout Robe (16690) | 17.5 |  |  | 3.3 | 20.8 | 19.4 | 21.2 | 7.0 | 22.8 | 23.7 | 23.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 226 | Magister's Robes (16688) | 16.9 |  |  | 3.3 | 20.2 | 19.2 | 20.6 | 7.2 | 23.0 | 23.4 | 23.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 297 | Twilight Cultist Robe (20407) | 4.3 |  |  |  | 4.3 | 4.0 | 4.3 | 3.7 | 4.5 | 4.7 | 4.7 | unvalued: set not in the sim |  |

## wrist (44 of 1970 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 47.8 |  |  |  | 47.8 | 54.2 | 48.5 | 35.9 | 51.4 | 47.1 | 47.0 | top, current | yes |
| 2 | Vambraces of Bound Spirit (278445) | 45.2 |  |  |  | 45.2 | 41.1 | 45.6 | 29.8 | 53.2 | 46.3 | 45.8 | top |  |
| 3 | Bracers of Borrowed Power (280211) | 43.9 |  |  |  | 43.9 | 41.2 | 44.3 | 31.7 | 47.7 | 46.9 | 46.9 | top |  |
| 4 | Kindred Bands (278499) | 37.1 |  |  |  | 37.1 | 43.7 | 38.3 | 21.1 | 44.7 | 42.2 | 42.0 | top |  |
| 5 | Nightwarden Bindings (278977) | 29.9 |  |  |  | 29.9 | 42.4 | 31.1 | 18.2 | 35.6 | 33.0 | 32.6 | top |  |
| 6 | Soulforge Wristguards (226985) | 34.2 |  |  | 3.4 | 37.6 | 34.1 | 37.9 | 26.2 | 40.4 | 38.3 | 38.4 | top, guide |  |
| 7 | Warder's Wristguards (250583) | 30.4 |  |  |  | 30.4 | 29.5 | 30.8 | 21.4 | 40.4 | 31.9 | 31.5 | top, guide |  |
| 8 | Astral Bindings (278300) | 31.7 |  |  |  | 31.7 | 32.0 | 32.5 | 15.1 | 40.0 | 29.1 | 32.6 | top |  |
| 9 | Sentinel's Wristguards (250582) | 28.8 |  |  |  | 28.8 | 27.6 | 29.2 | 19.9 | 38.7 | 30.4 | 30.1 | top |  |
| 10 | Berserker Bracers (19578) | 36.2 |  |  |  | 36.2 | 33.3 | 36.4 | 27.6 | 38.3 | 38.1 | 38.1 | top |  |
| 11 | Bearclaw Bracers (278322) | 37.3 |  |  |  | 37.3 | 33.6 | 37.8 | 29.9 | 34.8 | 36.9 | 37.0 | top |  |
| 12 | Deepwell Armguards (278657) | 29.5 |  |  |  | 29.5 | 33.9 | 31.3 | 14.6 | 29.1 | 35.9 | 37.4 | top |  |
| 13 | Iron-Wrought Cuffs (287023) | 25.4 |  |  |  | 25.4 | 25.2 | 25.9 | 16.7 | 36.7 | 28.3 | 27.7 | top, guide |  |
| 14 | Scarlet Forgemaster's Bindings (284091) | 33.0 |  |  |  | 33.0 | 29.7 | 33.4 | 23.7 | 36.6 | 35.8 | 35.7 | top |  |
| 15 | Vigorsteel Vambraces (13951) | 35.1 |  |  |  | 35.1 | 33.5 | 35.5 | 24.7 | 35.2 | 35.6 | 35.7 | top, guide |  |
| 16 | Bracers of Valor (16735) | 30.6 |  |  | 2.2 | 32.8 | 29.8 | 33.0 | 24.2 | 35.0 | 33.5 | 33.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Sky-Shorn Bracers (278473) | 26.2 |  |  |  | 26.2 | 24.3 | 26.8 | 14.4 | 34.6 | 32.3 | 32.0 | top |  |
| 18 | Bracers of Royal Authority (278549) | 32.4 |  |  |  | 32.4 | 34.5 | 32.5 | 25.9 | 30.3 | 31.8 | 32.0 | top |  |
| 19 | Soulforge Bracers (226970) | 30.1 |  |  | 3.4 | 33.5 | 31.0 | 33.6 | 25.1 | 33.2 | 34.2 | 34.4 | top, guide |  |
| 20 | Stillwind's Bindings (278502) | 26.9 |  |  |  | 26.9 | 34.3 | 27.9 | 16.7 | 31.1 | 29.2 | 28.9 | top |  |
| 21 | Forest Stalker's Bracers (19587) | 26.6 |  |  |  | 26.6 | 25.3 | 27.2 | 17.6 | 34.3 | 31.1 | 30.6 | top |  |
| 22 | Dawnbloom Bracers (278545) | 31.3 |  |  |  | 31.3 | 27.6 | 31.6 | 19.5 | 31.9 | 33.1 | 33.4 | top |  |
| 23 | Lightforge Bracers (16722) | 27.9 |  |  | 3.3 | 31.2 | 28.3 | 31.4 | 22.2 | 33.0 | 33.1 | 33.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Beaststalker's Bindings (16681) | 25.3 |  |  | 2.0 | 27.3 | 25.2 | 27.7 | 18.9 | 33.2 | 31.0 | 30.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Emberplate Armguards of the Monkey (11767, suffix 611) | 29.7 |  |  |  | 29.7 | 26.7 | 30.1 | 21.3 | 33.0 | 32.3 | 32.2 | top |  |
| 26 | Berserker Bracers (19580) | 30.8 |  |  |  | 30.8 | 28.4 | 31.0 | 23.6 | 32.8 | 32.5 | 32.5 | top |  |
| 27 | Gargantuan Wristguards (280010) | 27.7 |  |  |  | 27.7 | 32.8 | 28.1 | 20.3 | 25.5 | 27.1 | 27.1 | top, guide |  |
| 28 | Spike Crested Bracers (280061) | 26.8 |  |  |  | 26.8 | 32.6 | 27.1 | 20.2 | 24.2 | 25.6 | 25.9 | top, guide |  |
| 29 | Fel Hardened Bracers (18754) | 30.0 |  |  |  | 30.0 | 27.4 | 30.1 | 22.5 | 32.4 | 30.2 | 30.2 | top |  |
| 34 | Vambraces of Echoing Stone (279494) | 30.9 |  |  |  | 30.9 | 30.3 | 31.5 | 24.7 | 30.7 | 31.3 | 31.2 | top |  |
| 35 | Black Steel Bindings (22205) | 29.5 |  |  |  | 29.5 | 26.8 | 29.7 | 22.0 | 31.3 | 31.1 | 31.1 | top, guide |  |
| 37 | Battleborn Armbraces (12936) | 21.5 |  |  |  | 21.5 | 30.9 | 22.5 | 17.6 | 21.7 | 23.1 | 22.8 | top |  |
| 39 | Soulforge Bindings (226977) | 24.7 |  |  | 3.4 | 28.1 | 26.5 | 28.4 | 19.4 | 29.3 | 30.4 | 30.2 | set partner |  |
| 51 | Shadowcraft Bracers (16710) | 20.1 |  |  | 1.7 | 21.8 | 20.3 | 22.3 | 14.4 | 27.8 | 25.3 | 25.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Blackmist Armguards (12966) | 19.6 |  |  |  | 19.6 | 27.4 | 20.1 | 14.3 | 16.7 | 18.0 | 17.8 | guide |  |
| 55 | Vambraces of the Sadist (13400) | 26.8 |  |  |  | 26.8 | 24.6 | 27.3 | 22.3 | 25.8 | 27.2 | 27.3 | top |  |
| 72 | Blessed Plate Bracers (250590) | 21.8 |  |  | 3.9 | 25.6 | 24.0 | 25.6 | 21.8 | 24.8 | 25.6 | 25.7 | top, guide |  |
| 73 | Gordok Bracers of Power (18533) | 24.9 |  |  |  | 24.9 | 22.8 | 24.9 | 20.5 | 24.0 | 25.1 | 25.2 | guide |  |
| 94 | Imperial Plate Bracers (12425) | 20.8 |  |  | 1.8 | 22.5 | 20.2 | 22.5 | 18.1 | 21.3 | 22.3 | 22.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 110 | Bindings of Elements (16671) | 15.9 |  |  | 3.3 | 19.2 | 21.2 | 19.5 | 11.9 | 19.7 | 20.5 | 20.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Dreadmist Bracers (16703) | 11.8 |  |  | 3.3 | 15.1 | 13.6 | 15.3 | 7.6 | 15.0 | 15.6 | 15.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 174 | Devout Bracers (16697) | 8.5 |  |  | 3.3 | 11.8 | 11.4 | 12.0 | 5.8 | 12.4 | 12.9 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Wildheart Bracers (16714) | 6.5 |  |  | 4.0 | 10.5 | 10.3 | 10.6 | 5.4 | 12.6 | 12.6 | 12.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Magister's Bindings (16683) | 7.0 |  |  | 3.3 | 10.3 | 8.9 | 10.6 | 2.6 | 11.5 | 12.0 | 11.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 2331 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Suffocating Gauntlets (278418) | 57.1 |  |  |  | 57.1 | 54.1 | 58.5 | 36.2 | 75.5 | 54.6 | 53.6 | top |  |
| 2 | Justice Handguards (280938) | 57.4 |  |  | 4.5 | 61.9 | 58.4 | 62.4 | 43.9 | 69.3 | 63.9 | 64.0 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 3 | Talons of the Iron Raven (279503) | 47.3 |  |  |  | 47.3 | 52.1 | 48.8 | 19.7 | 66.9 | 46.2 | 53.8 | top |  |
| 4 | Heavy Thorium Gauntlets (279264) | 49.8 |  |  |  | 49.8 | 48.5 | 50.4 | 36.5 | 65.5 | 53.1 | 52.6 | top, guide |  |
| 5 | Soulforge Handguards (226990) | 48.7 |  |  | 3.4 | 52.1 | 49.1 | 52.7 | 33.8 | 64.0 | 55.3 | 54.8 | top, guide |  |
| 6 | Force Imbued Gauntlets (18383) | 42.9 | 10.6 |  |  | 53.4 | 50.1 | 53.8 | 42.1 | 61.9 | 55.6 | 55.4 | top, guide |  |
| 7 | Huntmaster's Gauntlets (278277) | 58.0 |  |  |  | 58.0 | 57.1 | 58.6 | 36.2 | 60.9 | 56.4 | 61.2 | top |  |
| 8 | Justice Gauntlets (280925) | 52.4 |  |  | 1.7 | 54.1 | 60.8 | 54.7 | 39.4 | 52.0 | 53.8 | 54.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 9 | Justice Handguards (273917) | 49.9 |  |  | 4.5 | 54.4 | 51.2 | 54.9 | 38.7 | 60.4 | 56.0 | 56.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 10 | Warder's Gloves (250553) | 45.4 |  |  |  | 45.4 | 44.0 | 46.0 | 32.5 | 59.1 | 47.5 | 47.1 | top, guide |  |
| 11 | Deathbone Gauntlets (14622) | 41.2 |  |  | 3.3 | 44.5 | 42.1 | 45.2 | 29.1 | 58.7 | 48.5 | 48.2 | top, guide |  |
| 12 | Great-Horn Gauntlets (278537) | 50.0 |  |  |  | 50.0 | 56.7 | 51.0 | 40.2 | 46.7 | 49.4 | 49.6 | top |  |
| 13 | Sentinel's Gloves (250552) | 42.8 |  |  |  | 42.8 | 40.9 | 43.4 | 30.0 | 56.4 | 45.2 | 44.7 | top, guide |  |
| 14 | Chillhowl's Dominion (279493) | 48.3 |  |  |  | 48.3 | 45.7 | 48.5 | 37.7 | 55.6 | 50.4 | 50.3 | top |  |
| 15 | Stonegrip Gauntlets (13072) | 42.3 |  |  |  | 42.3 | 40.3 | 42.8 | 30.3 | 54.9 | 44.7 | 44.4 | top, guide |  |
| 16 | Stronghold Gauntlets (12639) | 50.4 |  |  |  | 50.4 | 45.1 | 51.1 | 35.3 | 54.3 | 51.6 | 51.1 | top, guide |  |
| 17 | Raider Gauntlets (272095) | 50.7 |  |  |  | 50.7 | 46.8 | 51.1 | 38.9 | 53.7 | 53.5 | 53.4 | top |  |
| 18 | Longwatch Handguards (278205) | 37.7 |  |  |  | 37.7 | 36.9 | 39.2 | 23.7 | 53.1 | 48.4 | 47.7 | top |  |
| 19 | Mourning Handguards (279257) | 44.1 |  |  |  | 44.1 | 39.5 | 45.0 | 25.4 | 53.0 | 50.4 | 50.1 | top |  |
| 20 | Justice Gauntlets (273909) | 45.3 |  |  | 1.7 | 46.9 | 52.2 | 47.5 | 34.3 | 45.1 | 46.7 | 47.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 21 | Gloves of Bitter Service (278464) | 38.3 |  |  |  | 38.3 | 50.6 | 39.6 | 20.1 | 51.7 | 36.7 | 39.5 | top |  |
| 22 | Legionmaster's Handgrips (278988) | 41.7 |  |  |  | 41.7 | 51.0 | 42.8 | 32.4 | 38.8 | 40.2 | 40.0 | top |  |
| 23 | Venomclasp Gauntlets (278938) | 50.3 |  |  |  | 50.3 | 45.5 | 50.8 | 40.4 | 47.4 | 49.8 | 50.0 | top |  |
| 24 | Boneclenched Gauntlets (14525) | 42.8 |  |  |  | 42.8 | 40.2 | 43.2 | 31.8 | 50.8 | 44.3 | 44.1 | top |  |
| 25 | Songwood Grasps (278941) | 25.8 |  |  |  | 25.8 | 50.6 | 28.6 | 9.9 | 23.6 | 30.0 | 31.4 | top |  |
| 26 | Thunderwake Handguards (278510) | 40.1 |  |  |  | 40.1 | 50.3 | 40.8 | 27.2 | 36.7 | 38.2 | 38.5 | top |  |
| 29 | Justice Gloves (280931) | 45.8 |  |  | 0.7 | 46.4 | 41.4 | 46.7 | 29.7 | 47.1 | 48.8 | 49.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 30 | Storm Gauntlets (12632) | 27.0 | 11.7 |  |  | 38.7 | 47.4 | 39.2 | 33.4 | 36.6 | 37.4 | 37.5 | top |  |
| 34 | Octofinger Gauntlets (280086) | 43.0 |  |  |  | 43.0 | 44.2 | 44.1 | 28.3 | 46.8 | 41.9 | 41.4 | top |  |
| 35 | Gauntlets of Valor (16737) | 37.3 |  |  | 2.2 | 39.5 | 38.0 | 39.9 | 29.9 | 46.2 | 42.4 | 42.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Raider Gauntlets (272096) | 43.1 |  |  |  | 43.1 | 39.8 | 43.4 | 33.1 | 46.1 | 45.7 | 45.6 | top |  |
| 42 | Soulforge Gauntlets (226975) | 39.3 |  |  | 3.4 | 42.7 | 40.0 | 43.3 | 33.5 | 42.8 | 44.3 | 44.4 | top, guide |  |
| 46 | Justice Gloves (273913) | 39.4 |  |  | 0.7 | 40.1 | 35.7 | 40.3 | 25.5 | 40.6 | 42.1 | 42.6 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 54 | Reiver Claws (13162) | 40.2 |  |  |  | 40.2 | 36.1 | 40.6 | 32.3 | 37.8 | 40.1 | 40.2 | top |  |
| 62 | Beaststalker's Gloves (16676) | 29.5 |  |  | 2.0 | 31.5 | 29.5 | 32.2 | 18.2 | 38.9 | 37.3 | 36.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Soulforge Fists (226982) | 32.0 |  |  | 3.4 | 35.5 | 33.7 | 35.8 | 24.0 | 37.2 | 38.8 | 38.4 | set partner |  |
| 75 | Blessed Plate Gauntlet (250588) | 32.6 |  |  | 3.9 | 36.4 | 33.2 | 36.5 | 29.6 | 34.4 | 35.7 | 35.9 | set partner |  |
| 78 | Lightforge Gauntlets (16724) | 30.5 |  |  | 3.3 | 33.8 | 32.0 | 34.0 | 25.1 | 34.6 | 36.2 | 36.0 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Imperial Plate Gauntlets (250589) | 30.9 |  |  | 1.8 | 32.7 | 29.2 | 32.7 | 26.1 | 30.8 | 32.4 | 32.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 102 | Shadowcraft Gloves (16712) | 24.5 |  |  | 1.7 | 26.2 | 25.3 | 26.8 | 16.8 | 32.0 | 30.2 | 29.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Gauntlets of Elements (16672) | 18.7 |  |  | 3.3 | 22.0 | 30.7 | 22.7 | 13.3 | 23.4 | 24.4 | 24.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Dreadmist Wraps (16705) | 14.5 |  |  | 3.3 | 17.8 | 26.0 | 18.5 | 7.8 | 16.6 | 18.0 | 17.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Stormshroud Gloves (21278) | 12.0 |  |  | 1.7 | 13.7 | 23.3 | 14.6 | 11.9 | 13.0 | 13.8 | 13.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 204 | Magister's Gloves (16684) | 11.2 |  |  | 3.3 | 14.5 | 14.3 | 14.9 | 5.9 | 16.1 | 16.6 | 16.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 209 | Devout Gloves (16692) | 10.1 |  |  | 3.3 | 13.4 | 13.4 | 13.7 | 5.7 | 14.7 | 15.4 | 14.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Wildheart Gloves (16717) | 6.0 |  |  | 4.0 | 10.0 | 11.5 | 10.3 | 4.4 | 13.2 | 13.6 | 12.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 2164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 47.3 |  |  |  | 47.3 | 47.2 | 48.8 | 28.4 | 74.8 | 56.3 | 55.0 | top |  |
| 2 | Primeval Beast Girdle (278393) | 58.5 |  |  |  | 58.5 | 56.9 | 59.2 | 42.3 | 69.2 | 60.8 | 60.5 | top |  |
| 3 | Belt of Fallen Kingdoms (278513) | 55.3 |  |  |  | 55.3 | 51.4 | 55.9 | 36.3 | 68.7 | 57.5 | 56.7 | top |  |
| 4 | Rootbound Girdle (278240) | 54.8 |  |  |  | 54.8 | 61.5 | 55.6 | 40.7 | 59.1 | 54.0 | 53.9 | top, current | yes |
| 5 | Warder's Waistguard (250573) | 42.6 |  |  |  | 42.6 | 41.7 | 43.1 | 31.0 | 55.1 | 44.4 | 43.9 | top, guide |  |
| 6 | Deathbone Girdle (14620) | 39.0 |  |  | 3.3 | 42.3 | 39.7 | 42.9 | 27.3 | 54.7 | 45.7 | 45.4 | top, guide |  |
| 7 | Blackmaw Chain Belt (280067) | 40.3 |  |  |  | 40.3 | 35.6 | 41.7 | 24.2 | 53.7 | 44.5 | 43.4 | top |  |
| 8 | Belt of Endless Marches (278256) | 38.8 |  |  |  | 38.8 | 37.0 | 40.0 | 20.7 | 53.5 | 49.1 | 48.3 | top |  |
| 9 | Belt of Valor (16736) | 40.4 |  |  | 2.2 | 42.6 | 41.0 | 43.2 | 30.9 | 53.3 | 46.3 | 45.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Girdle of the Drowned (278424) | 45.5 |  |  |  | 45.5 | 51.9 | 46.1 | 32.4 | 44.0 | 45.6 | 45.9 | top |  |
| 11 | Sentinel's Waistguard (250572) | 39.2 |  |  |  | 39.2 | 37.7 | 39.7 | 27.7 | 51.6 | 41.3 | 40.9 | top, guide |  |
| 12 | Shattering Star Girdle (278303) | 50.3 |  |  |  | 50.3 | 49.5 | 51.0 | 38.7 | 45.6 | 48.5 | 48.8 | top |  |
| 13 | Soulforge Waistguard (226986) | 43.0 |  |  | 3.4 | 46.4 | 42.5 | 46.7 | 32.1 | 49.6 | 47.7 | 47.8 | top, guide |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 45.6 |  |  |  | 45.6 | 41.8 | 45.9 | 35.3 | 49.4 | 49.2 | 49.2 | top |  |
| 15 | Redeemer's Waistcord (272405) | 47.7 |  |  |  | 47.7 | 42.2 | 48.2 | 36.8 | 43.5 | 46.1 | 46.2 | top |  |
| 16 | Lover's Guile (278965) | 39.0 |  |  |  | 39.0 | 47.8 | 40.2 | 24.9 | 44.8 | 42.0 | 41.6 | top |  |
| 17 | Soulforge Belt (226971) | 37.6 |  |  | 3.4 | 41.0 | 47.6 | 41.6 | 29.8 | 39.9 | 41.4 | 41.7 | top, guide |  |
| 18 | Waistband of Ala'ro (278320) | 39.2 |  |  |  | 39.2 | 45.4 | 39.8 | 25.4 | 36.6 | 37.9 | 38.2 | top |  |
| 19 | Brigam Girdle (13142) | 39.9 |  |  |  | 39.9 | 45.0 | 40.4 | 29.9 | 35.8 | 38.1 | 38.4 | top, guide |  |
| 20 | Waistguard of Hidden Splendor (278916) | 42.2 |  |  |  | 42.2 | 40.0 | 43.3 | 34.1 | 43.0 | 44.8 | 44.7 | top |  |
| 21 | Stonewall Girdle (11703) | 40.1 |  |  |  | 40.1 | 36.7 | 40.3 | 30.8 | 44.6 | 41.7 | 41.7 | top |  |
| 22 | Warbelt of the Wildlord (279497) | 39.8 |  |  |  | 39.8 | 44.3 | 40.3 | 27.2 | 37.3 | 38.8 | 39.1 | top |  |
| 23 | Hyperion Girdle of the Monkey (10387, suffix 621) | 38.6 |  |  |  | 38.6 | 34.8 | 39.1 | 27.4 | 43.4 | 42.1 | 42.0 | top |  |
| 24 | Waistguard of the Inexorable (278944) | 42.9 |  |  |  | 42.9 | 38.2 | 42.9 | 33.8 | 40.2 | 42.4 | 42.7 | top |  |
| 25 | Veilpiercer Girdle (280070) | 27.4 |  |  |  | 27.4 | 27.3 | 28.2 | 15.2 | 42.7 | 31.5 | 30.6 | top |  |
| 28 | Girdle of Living Granite (278268) | 24.1 |  |  |  | 24.1 | 38.7 | 27.8 | 6.4 | 27.7 | 39.3 | 41.9 | top |  |
| 29 | Rainbow Girdle (13384) | 38.7 |  |  |  | 38.7 | 37.2 | 39.0 | 29.5 | 41.8 | 41.4 | 41.1 | top |  |
| 31 | Vindicator's Belt (272404) | 41.2 |  |  |  | 41.2 | 39.2 | 41.2 | 34.6 | 39.5 | 40.6 | 40.8 | top, guide |  |
| 32 | Officer's Waistguard (250571) | 38.3 |  |  |  | 38.3 | 34.9 | 38.6 | 28.4 | 41.0 | 40.5 | 40.5 | guide |  |
| 33 | Frost Giant Belt (279517) | 40.4 |  |  |  | 40.4 | 37.4 | 40.8 | 33.8 | 38.8 | 40.8 | 40.9 | top |  |
| 34 | Soulforge Cord (226978) | 34.5 |  |  | 3.4 | 37.9 | 35.3 | 38.5 | 26.0 | 39.0 | 40.8 | 40.6 | set partner |  |
| 37 | Wildkeeper's Cord (278204) | 27.6 |  |  |  | 27.6 | 40.2 | 28.5 | 14.8 | 25.4 | 26.3 | 26.8 | top |  |
| 43 | Defiler's Plate Girdle (20204) | 35.7 |  |  | 2.3 | 38.0 | 35.2 | 38.4 | 32.1 | 36.6 | 38.4 | 38.5 | top |  |
| 46 | Lightforge Belt (16723) | 32.4 |  |  | 3.3 | 35.8 | 37.9 | 36.1 | 25.0 | 36.1 | 37.2 | 37.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Clutchlord's Support (275626) | 37.6 |  |  |  | 37.6 | 32.2 | 37.6 | 27.8 | 33.7 | 35.9 | 36.2 | guide |  |
| 57 | Justicar's Waistguard (250575) | 36.7 |  |  |  | 36.7 | 34.2 | 36.7 | 29.9 | 34.6 | 35.7 | 35.9 | top, guide |  |
| 61 | Goregasher Support (275623) | 35.9 |  |  |  | 35.9 | 31.5 | 35.8 | 27.4 | 32.7 | 34.5 | 34.9 | guide |  |
| 78 | Blessed Plate Belt (250592) | 28.0 |  |  | 3.9 | 31.9 | 30.6 | 31.9 | 27.9 | 31.4 | 32.2 | 32.3 | set partner |  |
| 83 | Beaststalker's Belt (16680) | 23.5 |  |  | 2.0 | 25.5 | 24.7 | 26.0 | 15.2 | 31.6 | 30.5 | 30.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Shadowcraft Belt (16713) | 23.8 |  |  | 1.7 | 25.5 | 24.7 | 26.1 | 16.2 | 31.3 | 29.5 | 28.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Imperial Plate Belt (12424) | 27.1 |  |  | 1.8 | 28.8 | 25.8 | 28.8 | 23.0 | 27.1 | 28.4 | 28.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 105 | Defiler's Chain Girdle (20150) | 25.8 |  |  | 2.3 | 28.1 | 26.0 | 28.6 | 23.4 | 26.4 | 27.6 | 27.6 | set partner |  |
| 140 | Cord of Elements (16673) | 17.6 |  |  | 3.3 | 20.9 | 19.1 | 21.2 | 10.7 | 23.0 | 23.9 | 23.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Wildheart Belt (16716) | 13.6 |  |  | 4.0 | 17.6 | 16.3 | 17.9 | 7.7 | 19.1 | 19.8 | 19.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Dreadmist Belt (16702) | 13.9 |  |  | 3.3 | 17.2 | 16.1 | 17.5 | 7.9 | 17.9 | 18.5 | 18.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Magister's Belt (16685) | 10.8 |  |  | 3.3 | 14.1 | 12.7 | 14.4 | 4.9 | 15.9 | 16.0 | 16.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Belt (16696) | 7.1 |  |  | 3.3 | 10.4 | 10.2 | 10.7 | 1.8 | 13.2 | 13.4 | 13.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legguards of the Last Stand (278267) | 82.8 |  |  |  | 82.8 | 78.2 | 84.0 | 55.6 | 100.0 | 83.4 | 82.7 | top |  |
| 2 | Talusguard Legplates (278920) | 78.7 |  |  |  | 78.7 | 74.3 | 79.7 | 58.2 | 94.4 | 85.8 | 85.6 | top |  |
| 3 | Mortal King Legguards (278486) | 84.2 |  |  |  | 84.2 | 82.1 | 85.8 | 57.1 | 93.8 | 86.3 | 91.5 | top |  |
| 4 | Justice Legguards (280940) | 76.9 |  |  | 4.5 | 81.4 | 89.0 | 82.7 | 54.4 | 90.4 | 84.0 | 84.3 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 5 | Legplates of the Eternal Guardian (11927) | 52.5 |  |  |  | 52.5 | 54.4 | 54.3 | 34.5 | 88.4 | 57.0 | 55.3 | top, guide |  |
| 6 | Soulforge Legguards (226988) | 72.4 |  |  | 3.4 | 75.8 | 70.7 | 76.5 | 53.4 | 87.1 | 82.1 | 82.1 | top, guide |  |
| 7 | Legplates of Vigilance (22328) | 63.1 |  |  |  | 63.1 | 69.4 | 64.3 | 43.6 | 80.8 | 66.0 | 65.4 | top, guide |  |
| 8 | Warmaster Legguards (12935) | 65.4 |  |  |  | 65.4 | 56.6 | 67.1 | 42.7 | 80.3 | 66.6 | 65.2 | top, guide |  |
| 9 | Azerothium Legplates (279265) | 75.1 |  |  |  | 75.1 | 68.0 | 75.7 | 55.7 | 79.4 | 78.9 | 78.9 | top, guide |  |
| 10 | Deathbone Legguards (14623) | 57.2 |  |  | 3.3 | 60.5 | 56.8 | 61.4 | 39.6 | 78.6 | 65.6 | 65.2 | top, guide |  |
| 11 | Greatbear Legguards (278958) | 59.0 |  |  |  | 59.0 | 58.8 | 60.4 | 31.9 | 78.5 | 60.1 | 63.5 | top |  |
| 12 | Legplates of Predatory Instinct (278411) | 69.8 |  |  |  | 69.8 | 78.5 | 70.6 | 50.4 | 67.1 | 70.0 | 70.5 | top |  |
| 13 | Justice Legguards (273916) | 65.2 |  |  | 4.5 | 69.7 | 76.3 | 70.9 | 46.2 | 77.8 | 72.1 | 72.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 14 | Outrider's Chain Leggings (22673) | 62.9 |  |  |  | 62.9 | 68.9 | 65.0 | 43.4 | 76.6 | 71.8 | 71.0 | top |  |
| 15 | Dusksong Dungarees (278294) | 61.4 |  |  |  | 61.4 | 61.6 | 63.3 | 37.7 | 75.8 | 66.2 | 69.3 | top |  |
| 16 | Justice Leggings (280927) | 70.6 |  |  | 1.7 | 72.3 | 66.6 | 73.0 | 53.7 | 71.7 | 74.4 | 75.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Enriched Thorium Leggings (250596) | 65.2 |  |  |  | 65.2 | 60.6 | 65.7 | 48.1 | 74.2 | 66.2 | 66.0 | top, guide |  |
| 18 | Cloudkeeper Legplates (14554) | 68.6 | -1.4 |  |  | 67.1 | 61.3 | 67.7 | 49.6 | 73.8 | 72.4 | 72.3 | top |  |
| 19 | Legplates of Valor (16732) | 62.6 |  |  | 2.2 | 64.8 | 59.8 | 65.1 | 50.7 | 67.9 | 71.9 | 72.0 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Outrider's Plate Legguards (22651) | 69.0 |  |  |  | 69.0 | 71.9 | 69.9 | 54.1 | 63.6 | 67.4 | 67.7 | top |  |
| 21 | Wraithplate Leggings (18690) | 66.1 |  |  |  | 66.1 | 58.7 | 66.4 | 46.7 | 71.5 | 68.4 | 68.0 | top, guide |  |
| 22 | Legguards of the Chromatic Defier (12903) | 57.3 |  |  |  | 57.3 | 53.7 | 58.4 | 38.5 | 71.0 | 66.3 | 65.6 | top |  |
| 23 | Justice Legplates (280933) | 66.0 |  |  | 0.7 | 66.6 | 61.4 | 67.5 | 46.3 | 67.2 | 70.3 | 70.3 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 24 | Prestor's Stride (278553) | 58.2 |  |  |  | 58.2 | 62.5 | 59.7 | 34.8 | 68.4 | 65.4 | 65.1 | top |  |
| 25 | Magically Fortified Legguards (284261) | 63.6 |  |  |  | 63.6 | 58.3 | 63.9 | 47.5 | 67.9 | 63.4 | 63.4 | top, guide |  |
| 27 | Enchanted Thorium Leggings (12619) | 58.8 |  |  |  | 58.8 | 54.5 | 59.2 | 43.9 | 67.3 | 60.4 | 60.3 | top, guide |  |
| 30 | Titanic Leggings (22385) | 47.3 |  |  |  | 47.3 | 65.4 | 48.6 | 40.6 | 46.4 | 48.5 | 48.7 | top |  |
| 34 | Justice Leggings (273908) | 60.1 |  |  | 1.7 | 61.8 | 56.6 | 62.5 | 45.7 | 61.0 | 63.5 | 64.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 37 | Undertow Legplates (278932) | 58.4 |  |  |  | 58.4 | 58.2 | 59.3 | 50.1 | 61.6 | 62.7 | 62.7 | top |  |
| 38 | Nightsaber Leggings (279488) | 55.4 |  |  |  | 55.4 | 59.1 | 56.7 | 34.4 | 62.2 | 59.0 | 58.6 | top |  |
| 40 | Lightforge Legplates (16728) | 53.7 |  |  | 3.3 | 57.0 | 52.3 | 57.4 | 40.3 | 61.4 | 61.6 | 61.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Soulforge Legplates (226972) | 55.4 |  |  | 3.4 | 58.8 | 53.8 | 59.0 | 42.7 | 59.0 | 61.0 | 61.4 | set partner |  |
| 44 | Justice Legplates (273912) | 56.5 |  |  | 0.7 | 57.1 | 52.7 | 58.0 | 40.0 | 57.4 | 60.2 | 60.2 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 48 | Beaststalker's Pants (16678) | 41.2 |  |  | 2.0 | 43.2 | 42.0 | 44.3 | 26.7 | 57.6 | 53.5 | 52.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Legplates of Reinforced Crystal (280024) | 57.0 |  |  |  | 57.0 | 51.1 | 57.5 | 45.5 | 53.6 | 56.6 | 56.9 | top |  |
| 51 | Soulforge Leggings (226980) | 48.7 |  |  | 3.4 | 52.1 | 48.5 | 52.5 | 35.8 | 53.9 | 56.3 | 56.0 | set partner |  |
| 55 | Krol'dok Warplate Legplates (287013) | 46.7 |  |  |  | 46.7 | 43.1 | 47.1 | 33.6 | 55.4 | 48.1 | 47.9 | guide: set not in the sim |  |
| 61 | Blessed Plate Leggings (250591) | 50.0 |  |  | 3.9 | 53.9 | 48.9 | 53.9 | 43.3 | 50.7 | 52.8 | 53.1 | set partner |  |
| 85 | Shadowcraft Pants (16709) | 36.1 |  |  | 1.7 | 37.7 | 36.0 | 38.7 | 22.9 | 48.5 | 44.8 | 43.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Imperial Plate Leggings (12429) | 46.3 |  |  | 1.8 | 48.1 | 42.9 | 48.1 | 38.2 | 45.3 | 47.6 | 47.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 139 | Kilt of Elements (16668) | 27.9 |  |  | 3.3 | 31.2 | 30.6 | 31.7 | 19.1 | 34.3 | 35.3 | 34.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Defias Enforcer's Legguards (276746) | 24.0 |  |  |  | 24.0 | 33.4 | 25.1 | 15.6 | 32.9 | 29.4 | 29.0 | unvalued: set not in the sim |  |
| 166 | Stormshroud Pants (15057) | 22.6 |  |  | 1.7 | 24.3 | 22.6 | 26.1 | 18.4 | 31.9 | 25.8 | 24.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 181 | Wildheart Kilt (16719) | 24.2 |  |  | 4.0 | 28.2 | 26.8 | 28.5 | 16.8 | 28.6 | 29.7 | 29.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Magister's Leggings (16687) | 17.2 |  |  | 3.3 | 20.5 | 28.8 | 21.3 | 8.2 | 21.0 | 22.2 | 21.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Dreadmist Leggings (16699) | 19.5 |  |  | 3.3 | 22.8 | 22.2 | 23.2 | 10.9 | 23.6 | 24.6 | 24.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Devout Skirt (16694) | 15.4 |  |  | 3.3 | 18.8 | 18.5 | 19.2 | 7.4 | 20.4 | 21.4 | 20.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 63.1 |  |  | 4.5 | 67.6 | 64.8 | 68.4 | 42.4 | 76.0 | 67.7 | 71.3 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Monolith Sabatons (278439) | 57.1 |  |  |  | 57.1 | 65.3 | 58.0 | 43.7 | 69.7 | 60.2 | 59.5 | top |  |
| 3 | Justice Sabatons (273919) | 55.3 |  |  | 4.5 | 59.8 | 57.6 | 60.6 | 37.7 | 68.1 | 60.1 | 63.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Deathbone Sabatons (14621) | 41.1 |  |  | 3.3 | 44.4 | 42.4 | 45.1 | 28.8 | 59.7 | 49.5 | 49.1 | top, guide |  |
| 5 | Earthshaker Sabatons (278961) | 56.9 |  |  |  | 56.9 | 55.0 | 57.5 | 35.7 | 58.0 | 52.9 | 58.8 | top |  |
| 6 | Rootbreaker Boots (278214) | 53.7 |  |  |  | 53.7 | 49.4 | 54.1 | 40.6 | 58.1 | 57.3 | 57.4 | top |  |
| 7 | Soulforge Sabatons (226991) | 52.9 |  |  | 3.4 | 56.3 | 50.2 | 56.6 | 38.9 | 57.9 | 56.8 | 57.0 | top, guide |  |
| 8 | Shalehusk Boots (11787) | 47.8 |  |  |  | 47.8 | 40.9 | 49.0 | 32.5 | 57.6 | 49.0 | 48.1 | top |  |
| 9 | Justice Greaves (280926) | 54.0 |  |  | 1.7 | 55.7 | 52.7 | 56.3 | 44.2 | 55.4 | 57.2 | 57.5 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Justice Treads (280932) | 53.2 |  |  | 0.7 | 53.8 | 49.1 | 54.6 | 37.9 | 53.6 | 55.8 | 56.5 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 11 | Depleted Thorium Sabatons (279263) | 56.1 |  |  |  | 56.1 | 51.7 | 56.1 | 45.2 | 52.7 | 54.6 | 54.9 | top, guide |  |
| 12 | Pulsewalker Boots (278919) | 46.3 |  |  |  | 46.3 | 43.3 | 47.6 | 32.9 | 56.1 | 52.9 | 52.3 | top |  |
| 13 | Broodweaver's Sabatons (279496) | 53.6 |  |  |  | 53.6 | 49.4 | 53.8 | 39.8 | 53.6 | 55.2 | 55.6 | top |  |
| 14 | Boots of Emerald Lightning (278444) | 45.1 |  |  |  | 45.1 | 53.2 | 46.5 | 25.0 | 55.5 | 52.5 | 52.3 | top |  |
| 15 | Warder's Sabatons (250563) | 43.6 |  |  |  | 43.6 | 42.4 | 44.1 | 32.4 | 54.9 | 45.5 | 45.2 | top, guide |  |
| 16 | Grimy Metal Boots (18521) | 46.8 |  |  |  | 46.8 | 41.7 | 47.6 | 35.0 | 53.7 | 48.4 | 47.8 | top |  |
| 17 | Defiler's Plate Greaves (20208) | 46.1 |  |  | 2.3 | 48.4 | 44.6 | 48.8 | 37.3 | 52.6 | 52.0 | 51.9 | top |  |
| 18 | Stillwater Striders (278930) | 42.7 |  |  |  | 42.7 | 39.6 | 44.0 | 28.5 | 52.3 | 48.6 | 48.0 | top |  |
| 19 | Sentinel's Sabatons (250562) | 40.4 |  |  |  | 40.4 | 38.6 | 40.8 | 29.3 | 51.7 | 42.6 | 42.3 | top |  |
| 20 | Boots of Hidden Tracks (278503) | 39.3 |  |  |  | 39.3 | 36.7 | 40.3 | 24.9 | 51.7 | 46.6 | 46.0 | top |  |
| 22 | Soulforge Warboots (226974) | 45.5 |  |  | 3.4 | 48.9 | 45.4 | 49.1 | 35.3 | 49.0 | 50.5 | 51.0 | top, guide |  |
| 23 | Boots of Valor (16734) | 46.5 |  |  | 2.2 | 48.7 | 43.8 | 49.0 | 36.4 | 50.8 | 49.6 | 49.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Ribsteel Footguards (13259) | 48.8 |  |  |  | 48.8 | 43.5 | 49.1 | 36.0 | 50.5 | 50.7 | 50.7 | top |  |
| 25 | Direclaw Greaves (278459) | 47.5 |  |  |  | 47.5 | 47.5 | 48.1 | 41.3 | 49.8 | 50.6 | 50.6 | top |  |
| 26 | Froststride Sabatons (278316) | 46.3 |  |  |  | 46.3 | 41.3 | 46.6 | 30.4 | 47.3 | 49.1 | 49.4 | top |  |
| 29 | Justice Greaves (273911) | 45.3 |  |  | 1.7 | 47.0 | 44.3 | 47.5 | 37.5 | 47.0 | 48.7 | 48.8 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 30 | Ashleaf Treads (278409) | 40.3 |  |  |  | 40.3 | 48.7 | 41.2 | 25.6 | 45.6 | 38.3 | 38.1 | top |  |
| 31 | Justice Treads (273915) | 44.9 |  |  | 0.7 | 45.6 | 41.6 | 46.3 | 31.9 | 45.6 | 47.6 | 48.2 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 34 | Master Cannoneer Boots (13381) | 45.3 |  |  |  | 45.3 | 40.3 | 45.8 | 31.6 | 47.8 | 42.7 | 42.5 | guide |  |
| 35 | Summitrider Footpads (278274) | 31.5 |  |  |  | 31.5 | 47.7 | 32.6 | 16.4 | 29.0 | 30.6 | 30.5 | top |  |
| 37 | Beaststalker's Boots (16675) | 35.6 |  |  | 2.0 | 37.5 | 34.9 | 38.3 | 25.3 | 46.7 | 43.6 | 43.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Sapphiron's Scale Boots (13070) | 43.6 |  |  |  | 43.6 | 39.6 | 43.9 | 33.0 | 45.8 | 45.9 | 45.9 | top, guide |  |
| 41 | Defiler's Chain Greaves (20154) | 37.9 |  |  | 2.3 | 40.2 | 36.0 | 40.8 | 25.9 | 45.8 | 44.3 | 44.1 | set partner |  |
| 44 | Soulforge Treads (226983) | 37.2 |  |  | 3.4 | 40.6 | 38.4 | 41.0 | 26.4 | 42.9 | 44.8 | 44.5 | set partner |  |
| 45 | Corpselight Greaves (14537) | 44.7 |  |  |  | 44.7 | 39.9 | 44.7 | 35.7 | 42.3 | 44.7 | 44.5 | top |  |
| 49 | Lightforge Boots (16725) | 39.6 |  |  | 3.3 | 42.9 | 38.7 | 43.0 | 32.7 | 40.7 | 43.0 | 43.0 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Entrenching Boots (22270) | 37.6 |  |  |  | 37.6 | 35.2 | 37.9 | 26.9 | 42.0 | 39.7 | 39.8 | guide |  |
| 69 | Shadowcraft Boots (16711) | 29.1 |  |  | 1.7 | 30.8 | 31.7 | 31.6 | 20.1 | 39.0 | 35.6 | 35.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Imperial Plate Boots (12426) | 33.8 |  |  | 1.8 | 35.5 | 31.9 | 35.5 | 28.6 | 33.7 | 35.4 | 35.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 104 | Blessed Plate Boots (250587) | 29.6 |  |  | 3.9 | 33.5 | 31.4 | 33.5 | 28.5 | 32.7 | 33.7 | 33.9 | set partner |  |
| 108 | Boots of Elements (16670) | 23.9 |  |  | 3.3 | 27.2 | 28.7 | 27.7 | 21.0 | 33.5 | 32.1 | 31.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Dreadmist Sandals (16704) | 19.7 |  |  | 3.3 | 23.0 | 20.9 | 23.2 | 13.7 | 21.4 | 22.5 | 22.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 193 | Wildheart Boots (16715) | 14.8 |  |  | 4.0 | 18.8 | 18.1 | 19.1 | 10.2 | 19.7 | 20.7 | 20.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 194 | Defias Enforcer's Prowlers (287021) | 20.6 |  |  |  | 20.6 | 17.5 | 20.6 | 14.4 | 17.4 | 18.5 | 18.7 | unvalued: set not in the sim |  |
| 221 | Magister's Boots (16682) | 11.5 |  |  | 3.3 | 14.9 | 14.9 | 15.2 | 6.5 | 16.6 | 17.1 | 16.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Devout Sandals (16691) | 10.9 |  |  | 3.3 | 14.2 | 13.8 | 14.5 | 6.0 | 15.2 | 16.0 | 15.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Stormcloth Boots (10039) | 13.6 |  |  |  | 13.6 | 12.1 | 13.6 | 9.9 | 11.6 | 12.1 | 12.2 | unvalued: set not in the sim |  |

## finger (52 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Uncertain Circle (278945) | 29.9 |  |  |  | 29.9 | 30.3 | 31.0 | 12.4 | 40.2 | 31.8 | 35.0 | top |  |
| 2 | Warden's Signet of Vigilance (275984) | 27.2 |  |  |  | 27.2 | 28.3 | 28.1 | 9.5 | 38.7 | 24.6 | 28.3 | top, guide |  |
| 3 | Watcher's Signet of Vigilance (275980) | 25.6 |  |  |  | 25.6 | 27.0 | 26.5 | 8.5 | 37.5 | 23.3 | 27.0 | top |  |
| 4 | Gloomrunner's Ring (278426) | 22.7 |  |  |  | 22.7 | 35.1 | 23.8 | 12.6 | 24.8 | 23.3 | 23.1 | top |  |
| 5 | Tracker's Signet of Vigilance (275975) | 23.3 |  |  |  | 23.3 | 24.9 | 24.1 | 7.3 | 34.1 | 21.0 | 24.7 | top |  |
| 6 | Nordrassil's Ward (279518) | 25.8 |  |  |  | 25.8 | 24.1 | 26.2 | 15.8 | 34.0 | 25.8 | 25.4 | top | yes |
| 7 | Basaltus' Seal (278269) | 28.1 |  |  |  | 28.1 | 25.9 | 28.4 | 19.1 | 33.2 | 32.3 | 32.4 | top |  |
| 8 | Drakeclaw Band of Eluding (10795, suffix 1769) | 16.0 |  |  |  | 16.0 | 15.3 | 17.2 | 6.5 | 33.0 | 19.5 | 18.3 | top |  |
| 8 | Drakeclaw Band of the Monkey (10795, suffix 610) | 17.2 |  |  |  | 17.2 | 16.3 | 17.7 | 9.4 | 25.4 | 19.4 | 19.0 | top, guide |  |
| 8 | Drakeclaw Band of the Monkey (10795, suffix 609) | 17.1 |  |  |  | 17.1 | 16.4 | 17.7 | 9.4 | 26.0 | 19.7 | 19.3 | top |  |
| 9 | Band of Fallen Ambition (280212) | 16.3 |  |  |  | 16.3 | 32.6 | 17.4 | 10.2 | 21.3 | 18.7 | 18.4 | top |  |
| 10 | Purified Loop (278927) | 23.2 |  |  |  | 23.2 | 23.4 | 23.7 | 13.9 | 30.6 | 23.5 | 23.2 | top |  |
| 11 | Ring of Root and Star (278506) | 23.9 |  |  |  | 23.9 | 25.1 | 24.6 | 8.1 | 30.4 | 20.3 | 24.6 | top |  |
| 12 | Initiate's Signet of Vigilance (275971) | 19.3 |  |  |  | 19.3 | 21.5 | 20.1 | 5.2 | 29.5 | 17.3 | 21.1 | top |  |
| 13 | Band of the Bound Wyrm (278395) | 15.0 |  |  |  | 15.0 | 27.2 | 15.6 | 10.7 | 12.0 | 12.3 | 12.4 | top |  |
| 14 | Ring of Awareness (272409) | 16.0 |  |  |  | 16.0 | 16.4 | 16.5 | 8.9 | 27.2 | 17.0 | 16.5 | top, guide |  |
| 15 | Signet of Darkhallow (278981) | 16.8 |  |  |  | 16.8 | 27.2 | 17.5 | 8.2 | 15.0 | 15.4 | 15.3 | top |  |
| 16 | Cutthroat's Signet (272408) | 18.4 |  |  |  | 18.4 | 26.8 | 19.3 | 10.2 | 22.5 | 20.3 | 20.0 | top, guide |  |
| 17 | Prismatic Band of Eluding (12017, suffix 1772) | 13.7 |  |  |  | 13.7 | 12.1 | 14.8 | 5.7 | 25.3 | 16.4 | 15.4 | top |  |
| 18 | Nighthunt Signet (278547) | 21.6 |  |  |  | 21.6 | 21.0 | 22.0 | 13.1 | 24.9 | 23.2 | 23.0 | top |  |
| 19 | Jungle Ring of Eluding (12016, suffix 1771) | 13.0 |  |  |  | 13.0 | 11.4 | 14.1 | 5.3 | 24.1 | 15.5 | 14.5 | top |  |
| 20 | Band of the Steadfast Hero (22331) | 16.0 |  |  |  | 16.0 | 15.5 | 16.3 | 9.0 | 23.8 | 16.1 | 15.8 | top, guide |  |
| 21 | Warden's Signet of Ferocity (275981) | 15.7 |  |  |  | 15.7 | 23.2 | 16.1 | 9.8 | 11.6 | 12.5 | 12.7 | top, guide |  |
| 22 | Don Julio's Band (19325) | 14.8 |  |  |  | 14.8 | 23.2 | 15.7 | 10.4 | 11.7 | 12.8 | 12.8 | top, guide |  |
| 23 | Innervating Band (18701) | 17.7 |  |  |  | 17.7 | 16.2 | 18.2 | 10.1 | 23.1 | 20.6 | 20.3 | top |  |
| 24 | Dark Iron Ring of Eluding (11945, suffix 1766) | 12.3 |  |  |  | 12.3 | 10.7 | 13.3 | 4.9 | 22.9 | 14.5 | 13.5 | top |  |
| 25 | Arctic Ring of Eluding (12014, suffix 1766) | 12.3 |  |  |  | 12.3 | 10.7 | 13.3 | 4.9 | 22.9 | 14.5 | 13.5 | top |  |
| 26 | Swamp Ring of Eluding (12015, suffix 1766) | 12.3 |  |  |  | 12.3 | 10.7 | 13.3 | 4.9 | 22.9 | 14.5 | 13.5 | top |  |
| 27 | Ezra's Seal of Authenticity (276396) | 17.1 |  |  |  | 17.1 | 15.0 | 17.7 | 9.2 | 22.6 | 16.3 | 15.8 | top, guide |  |
| 28 | Rune Band of Wizardry (22339) | 13.2 |  |  |  | 13.2 | 22.3 | 13.7 | 9.7 | 10.6 | 10.8 | 10.8 | top, guide |  |
| 29 | Watcher's Signet of Ferocity (275976) | 14.6 |  |  |  | 14.6 | 22.3 | 15.0 | 9.0 | 10.8 | 11.6 | 11.8 | top |  |
| 30 | Ring of Last Light (278311) | 15.6 |  |  |  | 15.6 | 22.3 | 16.4 | 11.6 | 12.7 | 13.8 | 13.8 | top |  |
| 31 | Band of the Better Half (284716) | 19.7 |  |  |  | 19.7 | 21.6 | 20.2 | 6.6 | 21.6 | 15.4 | 20.4 | top, current |  |
| 32 | Ring of Violet Diamonds (278921) | 16.7 |  |  |  | 16.7 | 20.9 | 17.2 | 5.4 | 21.3 | 15.0 | 19.1 | top, current | yes |
| 34 | Myrmidon's Signet (2246) | 20.5 |  |  |  | 20.5 | 17.7 | 20.8 | 12.7 | 20.3 | 19.9 | 19.8 | top |  |
| 39 | Opal Ring of the Monkey (11980, suffix 614) | 16.5 |  |  |  | 16.5 | 14.5 | 16.9 | 9.5 | 19.5 | 18.0 | 17.8 | top |  |
| 44 | Warden's Signet of Brilliance (275982) | 19.9 |  |  |  | 19.9 | 19.1 | 20.4 | 16.0 | 17.4 | 18.0 | 17.9 | top, guide |  |
| 45 | Legionnaire's Band (19510) | 16.3 |  |  |  | 16.3 | 15.4 | 16.7 | 10.4 | 19.9 | 18.1 | 17.9 | top |  |
| 46 | Venomvessel Ring (280015) | 10.4 |  |  |  | 10.4 | 19.9 | 11.0 | 4.5 | 7.7 | 8.9 | 8.7 | guide |  |
| 48 | Magma Forged Band (22255) | 15.3 |  |  |  | 15.3 | 14.4 | 15.7 | 9.4 | 19.6 | 17.6 | 17.3 | top |  |
| 57 | Band of Flesh (13373) | 18.1 |  |  |  | 18.1 | 15.0 | 18.2 | 11.5 | 16.2 | 16.7 | 16.7 | top, guide |  |
| 58 | Watcher's Signet of Brilliance (275977) | 17.5 |  |  |  | 17.5 | 17.0 | 18.0 | 14.3 | 15.4 | 16.0 | 15.9 | top |  |
| 60 | Naglering (11669) | 14.7 | -2.2 |  |  | 12.5 | 11.4 | 12.8 | 6.6 | 17.9 | 12.8 | 12.5 | guide |  |
| 61 | Ring of Feral Hunger (279512) | 17.3 |  |  |  | 17.3 | 16.2 | 17.4 | 10.3 | 16.1 | 16.3 | 16.4 | top |  |
| 62 | Blackstone Ring (17713) | 8.3 |  |  |  | 8.3 | 17.2 | 8.7 | 5.1 | 6.0 | 6.5 | 6.5 | guide |  |
| 63 | Ouroboros Ring (260216) | 16.8 |  |  |  | 16.8 | 14.1 | 16.8 | 11.8 | 14.3 | 15.4 | 15.4 | top, guide |  |
| 64 | Don Mauricio's Band of Domination (22433) | 15.9 |  |  |  | 15.9 | 15.1 | 16.4 | 12.8 | 13.9 | 14.5 | 14.4 | top, guide |  |
| 71 | Ring of Protection (15855) | 14.9 |  |  |  | 14.9 | 12.5 | 14.9 | 10.8 | 13.4 | 14.3 | 14.4 | top |  |
| 73 | Tracker's Signet of Brilliance (275973) | 14.0 |  |  |  | 14.0 | 13.5 | 14.5 | 11.5 | 12.3 | 12.9 | 12.8 | top |  |
| 74 | Thrall's Resolve (12544) | 14.4 |  |  |  | 14.4 | 12.6 | 14.4 | 11.1 | 13.3 | 14.1 | 14.1 | top |  |
| 82 | Blood of the Martyr (17045) | 12.9 |  |  |  | 12.9 | 11.7 | 13.0 | 6.5 | 12.2 | 12.4 | 12.4 | guide |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (72 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 13.3 |  |  |  | 13.3 | 15.0 | 13.9 | 4.1 | 31.8 | 17.0 | 15.8 | top | yes |
| 2 | Frostwolf Insignia Rank 6 (17909) | 14.8 |  |  |  | 14.8 | 11.4 | 16.4 | 4.2 | 29.3 | 15.2 | 13.7 | top, unvalued: unmodelled use | yes |
| 3 | Defender's Grip Stabilizer (272440) | 9.5 |  |  |  | 9.5 | 12.5 | 10.2 | 3.9 | 28.7 | 13.1 | 12.3 | top, guide |  |
| 4 | Seed of Eternity (278208) | 15.3 |  |  |  | 15.3 | 15.6 | 15.8 | 7.6 | 28.0 | 16.6 | 16.1 | top |  |
| 5 | The Lion Horn of Stormwind (14557) | 5.8 |  |  |  | 5.8 | 7.7 | 6.3 | 2.4 | 17.7 | 8.1 | 7.6 | top, guide |  |
| 6 | Darkmoon Card: Heroism (19287) | 0.0 | 15.6 |  |  | 15.6 | 15.6 | 15.6 | 15.6 | 15.6 | 15.6 | 15.6 | top |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 15.3 |  |  | 15.3 | 15.3 | 15.3 | 15.3 | 15.3 | 15.3 | 15.3 | top, current |  |
| 8 | Prism of Duality (278304) | 2.6 | 0.8 |  |  | 3.4 | 15.1 | 3.9 | 1.9 | 2.2 | 2.4 | 2.5 | top |  |
| 9 | Smotts' Compass (4130) | 7.4 |  |  |  | 7.4 | 5.7 | 8.2 | 2.1 | 14.6 | 7.6 | 6.9 | top, guide |  |
| 10 | Mark of Tyranny (13966) | 7.4 |  |  |  | 7.4 | 5.7 | 8.2 | 2.1 | 14.6 | 7.6 | 6.9 | top, guide |  |
| 11 | Frostwolf Insignia Rank 3 (17906) | 7.4 |  |  |  | 7.4 | 5.7 | 8.2 | 2.1 | 14.6 | 7.6 | 6.9 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 4 (17907) | 7.4 |  |  |  | 7.4 | 5.7 | 8.2 | 2.1 | 14.6 | 7.6 | 6.9 | top, unvalued: unmodelled use |  |
| 13 | Frostwolf Insignia Rank 5 (17908) | 7.4 |  |  |  | 7.4 | 5.7 | 8.2 | 2.1 | 14.6 | 7.6 | 6.9 | top, unvalued: unmodelled use |  |
| 14 | Arena Grand Master (19024) | 7.4 |  |  |  | 7.4 | 5.7 | 8.2 | 2.1 | 14.6 | 7.6 | 6.9 | top, guide: unmodelled use |  |
| 15 | Demon's Blood (10779) | 6.9 |  |  |  | 6.9 | 9.2 | 7.1 | 6.9 | 14.2 | 9.5 | 8.5 | top |  |
| 16 | The Hanging Thread (278939) | 14.0 |  |  |  | 14.0 | 13.9 | 14.0 | 12.5 | 13.3 | 13.8 | 13.1 | top |  |
| 17 | Fingerbreaker Stamp (276743) | 4.4 |  |  |  | 4.4 | 5.7 | 4.7 | 1.8 | 13.2 | 6.1 | 5.7 | top |  |
| 18 | Blackhand's Breadth (13965) | 3.7 | 8.2 |  |  | 11.9 | 12.2 | 12.4 | 12.1 | 11.9 | 12.2 | 12.1 | top |  |
| 19 | Smolderweb's Eye (13213) | 2.5 |  |  |  | 2.5 | 12.3 | 2.9 | 1.2 | 1.3 | 1.5 | 1.7 | top, guide |  |
| 20 | Adaptive Combat Assistant (272437) | 7.7 | 0.6 |  |  | 8.3 | 11.3 | 8.8 | -0.7 | 12.1 | 5.9 | 10.4 | top, current |  |
| 21 | Shen'dralar Relic (277559) | 10.0 |  |  |  | 10.0 | 8.7 | 10.0 | 7.6 | 8.4 | 8.8 | 8.7 | top, guide |  |
| 22 | Force of Will (11810) | 2.9 | 0.9 |  |  | 3.8 | 4.7 | 4.0 | 2.1 | 9.7 | 4.9 | 4.6 | top, guide |  |
| 23 | Defiler's Talisman (20072) | 9.6 |  |  |  | 9.6 | 7.3 | 9.6 | 5.5 | 7.1 | 7.8 | 7.9 | top, unvalued: unmodelled use |  |
| 24 | Relentless Raider's Seal (272060) | 9.6 |  |  |  | 9.6 | 7.9 | 9.6 | 6.6 | 7.7 | 8.2 | 8.2 | top |  |
| 25 | Infernal Lasso (219345) | 3.1 | 5.9 |  |  | 9.0 | 9.5 | 9.0 | 9.0 | 9.0 | 8.7 | 8.7 | top |  |
| 26 | Rune of the Guard Captain (19120) | 2.5 |  |  |  | 2.5 | 9.5 | 2.8 | 1.6 | 1.7 | 1.8 | 1.8 | top |  |
| 27 | Darkspear Voodoo Seal (272061) | 9.2 |  |  |  | 9.2 | 7.3 | 9.3 | 3.5 | 7.5 | 8.2 | 8.5 | top |  |
| 28 | Scalding Flamehoof (280074) | 6.5 |  |  |  | 6.5 | 6.2 | 6.7 | 2.4 | 8.5 | 7.9 | 7.7 | top |  |
| 29 | Weakness Analyzer (272438) | 7.0 | 0.0 |  |  | 7.0 | 8.3 | 7.0 | 7.0 | 7.0 | 6.5 | 6.4 | top |  |
| 30 | Defiler's Talisman (21115) | 8.0 |  |  |  | 8.0 | 6.1 | 8.0 | 4.6 | 5.9 | 6.5 | 6.6 | top, unvalued: unmodelled use |  |
| 31 | Everlook Delivery Bot (274760) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | 7.9 | top |  |
| 32 | Ultra-Flash Shadow Reflector (18639) | 5.3 |  |  |  | 5.3 | 7.1 | 5.3 | 7.7 | 7.2 | 7.3 | 6.3 | top, unvalued: unmodelled use |  |
| 33 | Parachute-Priest Pager (274761) | 5.3 |  |  |  | 5.3 | 7.1 | 5.3 | 7.7 | 7.2 | 7.3 | 6.3 | top |  |
| 34 | Sayaad Charm (284231) | 5.3 |  |  |  | 5.3 | 7.1 | 5.3 | 7.7 | 7.2 | 7.3 | 6.3 | top |  |
| 35 | Inverted Stopwatch (278975) | -4.3 |  |  |  | -4.3 | 7.6 | -1.7 | -11.7 | -3.8 | 4.4 | 6.3 | top |  |
| 36 | Guardian Talisman (1490) | 7.2 |  |  |  | 7.2 | 5.5 | 7.2 | 4.1 | 5.3 | 5.9 | 5.9 | guide |  |
| 37 | Briarwood Reed (12930) | 5.8 |  |  |  | 5.8 | 6.9 | 5.8 | 5.8 | 5.8 | 5.4 | 5.3 | top, guide |  |
| 38 | Heart of Wyrmthalak (22321) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | 6.6 | top, guide |  |
| 40 | Mark of the Chosen (17774) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | 6.0 | top |  |
| 41 | Cannonball Runner (13382) | 1.1 |  |  |  | 1.1 | 6.0 | 1.3 | 0.5 | 0.6 | 0.7 | 0.7 | unvalued: unmodelled use |  |
| 42 | Flamebreak Talisman (280071) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | 5.8 | 5.8 | 5.8 | 5.8 | top |  |
| 43 | Mushgog's Crown of Thorns (277558) | 3.9 |  |  |  | 3.9 | 5.3 | 3.9 | 5.7 | 5.4 | 5.5 | 4.7 | top |  |
| 45 | Glimmering Mithril Insignia (10418) | 5.2 |  |  |  | 5.2 | 4.7 | 5.2 | 4.5 | 5.4 | 5.6 | 5.6 | unvalued: unmodelled use |  |
| 49 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | guide |  |
| 55 | Smoking Heart of the Mountain (11811) | 2.4 |  |  |  | 2.4 | 3.0 | 2.4 | 3.0 | 2.8 | 2.8 | 2.6 | guide |  |
| 75 | Heart of Noxxion (17744) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | 0.5 | 0.4 | 0.3 | 0.6 | unvalued: unmodelled use |  |
| 77 | Ankh of Life (1713) | -1.0 |  |  |  | -1.0 | 0.1 | -0.9 | -2.1 | 0.0 | 0.2 | -0.2 | unvalued: unmodelled use |  |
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
| 1 | Blade of Necromancy (22332) | 27.9 |  | 10.2 |  | 38.1 | 43.3 | 38.2 | 38.1 | 38.0 | 36.0 | 35.8 | top, guide | yes |
| 2 | Hand of Edward the Odd (2243) | 34.4 |  |  |  | 34.4 | 41.5 | 34.7 | 29.4 | 36.9 | 34.4 | 33.8 | top, current |  |
| 3 | Flurry Axe (871) | 0.0 | 23.8 | 13.2 |  | 37.0 | 37.0 | 37.0 | 37.0 | 37.0 | 37.0 | 37.0 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 26.1 |  | -2.0 |  | 24.1 | 26.8 | 24.2 | 20.8 | 22.9 | 22.0 | 21.7 | top, guide |  |
| 4 | Dimensional Blade of the Sorcerer (15219, suffix 990629) | 25.2 |  | -2.0 |  | 23.2 | 25.6 | 23.3 | 18.7 | 23.0 | 21.8 | 21.7 | top |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 21.9 |  | -3.7 |  | 18.2 | 20.3 | 18.3 | 15.3 | 17.1 | 16.4 | 16.1 | top |  |
| 6 | Hanzo Sword (8190) | 0.0 | -0.5 | 14.2 |  | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | top |  |
| 7 | Eluvi'tor (284042) | -0.7 |  | 11.8 |  | 11.2 | 11.9 | 11.3 | 10.4 | 11.9 | 12.0 | 11.7 | top |  |
| 8 | The Jaw Breaker (22322) | 4.1 |  | 6.2 |  | 10.3 | 10.8 | 10.8 | 10.6 | 10.4 | 10.6 | 10.5 | top |  |
| 9 | Grave Scepter (15863) | 17.6 |  | -11.5 |  | 6.1 | 9.7 | 6.3 | 3.2 | 7.6 | 6.3 | 6.0 | top, guide |  |
| 10 | Masterwork Stormhammer (12794) | 0.0 | 3.6 | 5.5 |  | 9.1 | 9.1 | 9.1 | 9.1 | 9.1 | 9.1 | 9.1 | top |  |
| 11 | Swiftstrike Cudgel (11964) | 5.2 |  | -5.3 |  | -0.1 | 7.8 | 0.4 | -2.6 | 1.5 | 0.7 | 0.6 | top |  |
| 12 | Silent Fang (13953) | 0.0 |  | 4.9 |  | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | top, unvalued: unmodelled chance on hit |  |
| 13 | Soul Breaker (13408) | 0.0 | 3.1 | 1.7 |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top |  |
| 14 | Bone Slicing Hatchet (18737) | 13.1 |  | -13.7 |  | -0.6 | -1.3 | -0.1 | -6.2 | 4.7 | 2.4 | 2.0 | top |  |
| 15 | Riftbite (278665) | 0.0 |  | -6.6 |  | -6.6 | -6.6 | -6.6 | -6.6 | -6.6 | -6.6 | -6.6 | top |  |
| 16 | Mirah's Song (15806) | 8.0 |  | -21.2 |  | -13.2 | -12.8 | -12.9 | -15.9 | -8.9 | -10.8 | -11.0 | top |  |
| 17 | Talon of Tor'Rel (280012) | 5.1 |  | -17.0 |  | -11.9 | -12.6 | -11.9 | -13.5 | -13.0 | -12.7 | -12.7 | top |  |
| 18 | Eventide Blade (278221) | 41.7 |  | -61.1 |  | -19.4 | -12.0 | -18.8 | -19.2 | -19.4 | -22.0 | -22.3 | top |  |
| 19 | Quel'Serrar (18348) | 8.8 | 17.0 | -39.9 |  | -14.1 | -16.3 | -14.1 | -17.9 | -16.4 | -15.7 | -15.7 | top |  |
| 20 | Amalgamation Splitter (280207) | 17.0 |  | -36.2 |  | -19.2 | -20.7 | -18.7 | -26.5 | -14.3 | -16.6 | -16.9 | top |  |
| 21 | Beastbreaker (278222) | 6.8 |  | -22.3 |  | -15.5 | -16.6 | -15.5 | -17.8 | -17.0 | -16.7 | -16.6 | top |  |
| 22 | Linken's Sword of Mastery (11902) | 0.0 | 7.0 | -24.7 |  | -17.7 | -17.7 | -17.7 | -17.7 | -17.7 | -17.7 | -17.7 | top |  |
| 30 | Fist of Stone (17943) | 2.1 |  | -26.0 |  | -23.9 | -24.1 | -23.9 | -24.2 | -23.8 | -23.7 | -23.8 | unvalued: unmodelled chance on hit |  |
| 31 | Fist of Stone (17733) | 8.4 |  | -32.6 |  | -24.2 | -25.8 | -24.1 | -28.4 | -26.1 | -25.3 | -25.4 | unvalued: unmodelled chance on hit |  |
| 35 | Iceblade Hacker (13952) | 0.0 | 47.0 | -78.5 |  | -31.5 | -31.5 | -31.5 | -31.5 | -31.5 | -31.5 | -31.5 | guide |  |
| 38 | Fist of the Damned (10804) | 1.5 |  | -40.1 |  | -38.6 | -38.2 | -38.5 | -39.5 | -35.7 | -38.1 | -38.2 | unvalued: unmodelled chance on hit |  |
| 48 | Hammer of the Fallen Thane (227935) | 31.1 |  | -79.7 |  | -48.6 | -44.8 | -48.4 | -54.3 | -48.2 | -49.9 | -49.9 | guide: unmodelled chance on hit |  |
| 49 | Jang'thraze the Protector (9380) | 0.0 |  | -45.2 |  | -45.2 | -45.2 | -45.2 | -45.2 | -45.2 | -45.2 | -45.2 | unvalued: unmodelled use, chance on hit |  |
| 50 | Jang'thraze the Protector (11086) | 0.0 |  | -45.2 |  | -45.2 | -45.2 | -45.2 | -45.2 | -45.2 | -45.2 | -45.2 | unvalued: unmodelled use, chance on hit |  |
| 59 | Greenhammer (279261) | 17.3 |  | -77.4 |  | -60.1 | -52.5 | -59.4 | -67.8 | -59.7 | -60.4 | -60.5 | guide |  |
| 73 | Mastersmith's Hammer (18048) | 36.5 |  | -111.8 |  | -75.3 | -62.6 | -74.8 | -80.0 | -78.5 | -79.6 | -79.7 | guide |  |
| 74 | Ironwood Blade (279259) | 13.2 |  | -85.7 |  | -72.4 | -64.7 | -72.0 | -77.7 | -76.0 | -75.1 | -74.9 | guide |  |
| 86 | Elderwild Construction Hammer (281586) | 32.7 |  | -108.7 |  | -76.0 | -72.5 | -75.8 | -82.2 | -76.1 | -77.6 | -77.8 | guide |  |
| 87 | Arbiter's Blade (11784) | 31.3 |  | -116.1 |  | -84.8 | -75.3 | -84.4 | -89.9 | -86.6 | -87.7 | -87.7 | guide |  |
| 130 | Serenity (12781) | 0.0 |  | -113.7 |  | -113.7 | -113.7 | -113.7 | -113.7 | -113.7 | -113.7 | -113.7 | unvalued: unmodelled chance on hit |  |
| 144 | Mass of McGowan (13006) | 9.8 |  | -134.0 |  | -124.2 | -125.7 | -124.2 | -127.5 | -126.3 | -125.7 | -125.6 | guide |  |
| 158 | Demonfork (12621) | 0.0 |  | -141.2 |  | -141.2 | -141.2 | -141.2 | -141.2 | -141.2 | -141.2 | -141.2 | unvalued: unmodelled chance on hit |  |

## offhand (62 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 188.9 |  |  |  | 188.9 | 183.2 | 189.5 | 157.1 | 191.3 | 209.3 | 211.3 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 186.5 |  |  |  | 186.5 | 171.4 | 187.0 | 155.2 | 199.9 | 208.9 | 210.3 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 183.1 |  |  |  | 183.1 | 166.3 | 184.2 | 147.9 | 199.6 | 202.7 | 203.6 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 178.2 |  |  |  | 178.2 | 162.5 | 178.7 | 151.1 | 178.8 | 196.3 | 198.0 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 169.4 |  |  |  | 169.4 | 153.1 | 169.5 | 142.8 | 169.5 | 191.5 | 193.6 | top, top shield, guide |  |
| 6 | Intricately Runed Shield (18696) | 155.6 |  |  |  | 155.6 | 141.8 | 155.6 | 132.6 | 156.7 | 176.8 | 178.7 | top, top shield, guide |  |
| 7 | Skullflame Shield (1168) | 147.5 | 9.0 |  |  | 156.5 | 145.0 | 156.5 | 137.6 | 161.0 | 176.0 | 177.1 | top, top shield, guide |  |
| 8 | Draconian Deflector (12602) | 151.9 |  |  |  | 151.9 | 141.0 | 152.5 | 126.1 | 168.7 | 171.8 | 172.7 | top, top shield, guide |  |
| 9 | Barrier Shield (18499) | 150.8 |  |  |  | 150.8 | 139.7 | 151.8 | 124.1 | 165.8 | 170.4 | 171.2 | top, top shield, guide |  |
| 10 | Avalanchion's Stony Hide (18673) | 150.8 |  |  |  | 150.8 | 135.9 | 150.8 | 126.3 | 150.4 | 168.2 | 169.9 | top, top shield |  |
| 11 | Petrified Bark Shield (18352) | 145.9 |  |  |  | 145.9 | 133.3 | 145.9 | 125.5 | 148.2 | 167.7 | 169.8 | top |  |
| 12 | Draconian Aegis of the Legion (22336) | 151.6 |  |  |  | 151.6 | 139.7 | 151.7 | 130.0 | 153.5 | 168.2 | 169.7 | top, top shield, guide |  |
| 13 | Darrowshire Strongguard (14002) | 149.8 |  |  |  | 149.8 | 137.6 | 150.1 | 125.5 | 158.6 | 167.7 | 169.2 | top, guide |  |
| 14 | Bloodfur Bulwark (280063) | 151.2 |  |  |  | 151.2 | 138.9 | 152.2 | 122.2 | 164.2 | 167.2 | 168.0 | top, top shield, guide |  |
| 15 | Sacred Protector (16998) | 149.0 |  |  |  | 149.0 | 134.3 | 149.2 | 122.0 | 150.6 | 165.9 | 167.5 | top, guide |  |
| 16 | Rattlecage Buckler (14528) | 146.5 |  |  |  | 146.5 | 134.3 | 146.6 | 122.4 | 150.7 | 165.3 | 166.5 | top |  |
| 17 | Raptorscale Bulwark (280014) | 146.5 |  |  |  | 146.5 | 135.0 | 146.6 | 123.6 | 153.5 | 164.9 | 166.2 | top |  |
| 18 | Masterwork Shield of Blocking (10271, suffix 1678) | 138.1 |  |  |  | 138.1 | 130.8 | 140.1 | 107.7 | 165.6 | 149.0 | 148.5 | top, top shield |  |
| 19 | Hyperion Shield of Blocking (10367, suffix 1678) | 138.1 |  |  |  | 138.1 | 130.8 | 140.1 | 107.7 | 165.6 | 149.0 | 148.5 | top, top shield |  |
| 19 | Hyperion Shield of the Monkey (10367, suffix 612) | 143.9 |  |  |  | 143.9 | 131.1 | 144.2 | 119.4 | 150.2 | 162.3 | 163.5 | top |  |
| 20 | Exalted Shield of Blocking (14982, suffix 1678) | 138.1 |  |  |  | 138.1 | 130.8 | 140.1 | 107.7 | 165.6 | 149.0 | 148.5 | top, top shield |  |
| 20 | Exalted Shield of the Monkey (14982, suffix 612) | 143.9 |  |  |  | 143.9 | 131.1 | 144.2 | 119.4 | 150.2 | 162.3 | 163.5 | top |  |
| 21 | Triumphant Shield of the Monkey (15687, suffix 614) | 144.7 |  |  |  | 144.7 | 131.7 | 145.0 | 119.9 | 150.8 | 163.0 | 164.2 | top |  |
| 22 | Mercurial Guard of Blocking (10158, suffix 1678) | 136.0 |  |  |  | 136.0 | 128.9 | 138.0 | 105.9 | 163.5 | 146.6 | 146.1 | top |  |
| 23 | Argent Defender (13243) | 145.6 |  |  |  | 145.6 | 131.8 | 145.6 | 123.0 | 146.7 | 161.7 | 163.3 | top, guide |  |
| 24 | Husk of Nerub'enkan (13529) | 145.1 |  |  |  | 145.1 | 132.2 | 145.2 | 121.9 | 148.7 | 160.9 | 162.7 | top |  |
| 25 | Dreadguard's Protector (18756) | 144.2 |  |  |  | 144.2 | 132.1 | 144.1 | 123.7 | 146.4 | 161.0 | 162.5 | top |  |
| 26 | Antique Bulwark (281637) | 144.5 |  |  |  | 144.5 | 132.9 | 145.0 | 119.0 | 156.8 | 161.4 | 162.4 | top |  |
| 27 | Plague Defiled Buckler (276456) | 144.9 |  |  |  | 144.9 | 133.0 | 144.9 | 123.6 | 146.1 | 160.2 | 161.8 | top |  |
| 28 | Observer's Shield (18485) | 142.7 |  |  |  | 142.7 | 139.4 | 143.3 | 116.2 | 145.4 | 160.0 | 161.6 | top, guide |  |
| 29 | Garrett Family Crest (13083) | 139.0 |  |  |  | 139.0 | 128.9 | 139.4 | 115.8 | 146.8 | 160.4 | 161.1 | guide |  |
| 34 | Crest of Supremacy (10835) | 139.0 |  |  |  | 139.0 | 128.4 | 139.6 | 113.4 | 151.9 | 158.0 | 158.9 | top |  |
| 35 | Demon Guard of Blocking (10366, suffix 1675) | 132.1 |  |  |  | 132.1 | 124.3 | 133.5 | 105.4 | 153.4 | 143.7 | 143.7 | top |  |
| 49 | Blackskull Shield (1169) | 130.6 |  |  |  | 130.6 | 122.1 | 131.1 | 104.1 | 136.1 | 142.5 | 147.8 | guide |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 16.5 |  |  |  | 16.5 | 14.5 | 16.9 | 9.5 | 19.5 | 18.0 | 17.8 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 16.5 |  |  |  | 16.5 | 14.5 | 16.9 | 9.5 | 19.5 | 18.0 | 17.8 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 16.5 |  |  |  | 16.5 | 14.5 | 16.9 | 9.5 | 19.5 | 18.0 | 17.8 | top held |  |
| 95 | Elegant Scepter of Agility (15940, suffix 267) | 10.5 |  |  |  | 10.5 | 10.7 | 11.0 | 6.0 | 17.8 | 14.7 | 14.3 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 15.0 |  |  |  | 15.0 | 13.2 | 15.3 | 8.6 | 17.8 | 16.4 | 16.2 | top held |  |
| 96 | Bonecaster's Star of Agility (15986, suffix 267) | 10.5 |  |  |  | 10.5 | 10.7 | 11.0 | 6.0 | 17.8 | 14.7 | 14.3 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 15.0 |  |  |  | 15.0 | 13.2 | 15.3 | 8.6 | 17.8 | 16.4 | 16.2 | top held |  |
| 97 | Astral Orb of Agility (15987, suffix 267) | 10.5 |  |  |  | 10.5 | 10.7 | 11.0 | 6.0 | 17.8 | 14.7 | 14.3 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 15.0 |  |  |  | 15.0 | 13.2 | 15.3 | 8.6 | 17.8 | 16.4 | 16.2 | top held |  |
| 98 | Resplendent Orb of Agility (15988, suffix 267) | 10.5 |  |  |  | 10.5 | 10.7 | 11.0 | 6.0 | 17.8 | 14.7 | 14.3 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 15.0 |  |  |  | 15.0 | 13.2 | 15.3 | 8.6 | 17.8 | 16.4 | 16.2 | top held |  |
| 99 | Tome of Knowledge (13385) | 13.7 |  |  |  | 13.7 | 12.4 | 14.0 | 6.2 | 17.0 | 15.7 | 15.6 | top held |  |
| 100 | Tome of the Darkspear Prophecy (272087) | 16.8 |  |  |  | 16.8 | 14.1 | 16.9 | 9.0 | 14.2 | 15.0 | 15.2 | top held |  |
| 101 | Despair's End (278405) | 16.6 |  |  |  | 16.6 | 14.3 | 16.7 | 7.5 | 15.2 | 15.7 | 15.9 | top held |  |
| 103 | Councillor's Scepter of Agility (15939, suffix 212) | 9.8 |  |  |  | 9.8 | 10.0 | 10.3 | 5.6 | 16.6 | 13.8 | 13.4 | top held |  |
| 105 | Arachnidian Branch of Agility (15985, suffix 212) | 9.8 |  |  |  | 9.8 | 10.0 | 10.3 | 5.6 | 16.6 | 13.8 | 13.4 | top held |  |
| 108 | Skull of Burning Shadows (13524) | 4.8 |  |  |  | 4.8 | 15.5 | 5.2 | 4.8 | 4.7 | 5.0 | 4.6 | top held |  |
| 109 | Ancient Cornerstone Grimoire (17067) | 14.3 |  |  |  | 14.3 | 14.7 | 14.6 | 6.7 | 15.1 | 15.0 | 14.8 | top held, unvalued: unmodelled use |  |
| 110 | Brightly Glowing Stone (18523) | 15.1 |  |  |  | 15.1 | 13.1 | 15.1 | 10.3 | 12.1 | 12.7 | 12.8 | top held |  |
| 111 | Lei of the Lifegiver (19312) | 14.7 |  |  |  | 14.7 | 13.5 | 14.8 | 8.6 | 12.8 | 13.1 | 13.5 | top held |  |
| 115 | Faintly Glowing Orb (279912) | 14.0 |  |  |  | 14.0 | 13.0 | 14.1 | 8.8 | 11.9 | 12.6 | 12.4 | top held |  |
| 116 | Tome of the Lost (22253) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | 8.7 | 12.8 | 12.7 | 12.8 | top held |  |
| 119 | Therazane's Touch (19315) | 11.2 |  |  |  | 11.2 | 13.3 | 11.3 | 11.2 | 11.2 | 10.4 | 10.3 | top held |  |
| 127 | Kreeg's Mug (18425) | 7.0 |  |  |  | 7.0 | 5.9 | 6.8 | 9.1 | 2.7 | 3.6 | 3.4 | top held |  |
| 131 | Furbolg Medicine Pouch (16768) | 8.0 |  |  |  | 8.0 | 6.1 | 8.0 | 4.6 | 5.9 | 6.5 | 6.6 | unvalued: unmodelled use |  |
| 132 | Book of the Dead (13353) | 5.9 |  |  |  | 5.9 | 5.1 | 6.2 | -2.3 | 7.2 | 7.7 | 7.5 | unvalued: unmodelled use |  |
| 150 | Testament of Hope (13315) | 1.9 |  |  |  | 1.9 | 2.8 | 2.0 | 1.4 | 2.3 | 2.2 | 2.1 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -11.7 |  |  |  | -11.7 | -10.6 | -12.0 | -10.2 | -17.0 | -13.6 | -13.8 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 13.2 |  |  |  | 13.2 | 11.8 | 13.2 | 11.3 | 12.4 | 19.4 | 19.9 | top, current | yes |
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

