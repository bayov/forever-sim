# Shortlist: paladin_protection_max_threat

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5315102944e82d95ecd7`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 346.0 (below 440 Defense), miss+dodge+parry+block 41.9% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 349.0 (below 440 Defense), miss+dodge+parry+block 42.9% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 2.1629, Dodge 1.7909, Parry 1.6822, Crit 1.5934, MeleeHaste 1.5048, Block 1.1202
- below 8% hit: Hit 4.1547, Expertise 2.0827, Crit 1.8187, Parry 1.7858, Dodge 1.7471, Block 1.4275
- above 8% hit: Expertise 2.5617, Dodge 1.7068, Parry 1.5263, MeleeHaste 1.4936, Crit 1.4184, Block 1.1277
- below 440 Defense: Expertise 1.6953, Crit 1.1790, Parry 1.1255, Dodge 0.9977, SpellHaste -0.4901, Hit 0.4669
- above 440 Defense: Expertise 2.7110, Dodge 2.2637, Parry 2.0985, Crit 1.7199, MeleeHaste 1.5053, Block 1.1166
- below uncrushable: Expertise 2.8310, Crit 1.3633, Parry 0.7467, Dodge 0.6378, MeleeHaste 0.6286, Hit 0.6045
- above uncrushable: Expertise 2.8313, Crit 1.4040, Parry 0.7457, MeleeHaste 0.7454, Dodge 0.6368, Hit 0.6352

## head (46 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 13.8 |  |  |  | 13.8 | 21.3 | 14.3 | 12.3 | 13.9 | 11.8 | 11.9 | top, current | yes |
| 2 | Justice Greathelm (280937) | 18.1 |  |  | 1.1 | 19.1 | 19.1 | 19.1 | 14.3 | 20.2 | 12.5 | 12.8 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Helm of the Unbreakable (278315) | 17.3 |  |  |  | 17.3 | 16.4 | 17.8 | 13.4 | 19.4 | 14.1 | 14.2 | top |  |
| 4 | Lionheart Helm (12640) | 11.6 |  |  |  | 11.6 | 18.9 | 11.8 | 9.5 | 12.3 | 10.0 | 10.2 | top, guide |  |
| 5 | Vanguard Greathelm (279490) | 17.8 |  |  |  | 17.8 | 17.2 | 17.7 | 14.6 | 18.9 | 13.0 | 13.2 | top |  |
| 6 | Crown of the Crescent Hunt (278302) | 12.3 |  |  |  | 12.3 | 18.1 | 13.2 | 9.8 | 15.2 | 9.2 | 9.6 | top |  |
| 7 | Helm of the Empty Vessel (278432) | 15.9 |  |  |  | 15.9 | 15.4 | 16.4 | 13.7 | 17.2 | 14.1 | 14.2 | top |  |
| 8 | Judgement Crown (16955) | 16.6 |  |  |  | 16.6 | 16.3 | 16.6 | 14.8 | 17.1 | 13.3 | 13.5 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 9 | Starsong Circlet (278457) | 10.1 |  |  |  | 10.1 | 16.9 | 10.6 | 8.9 | 11.1 | 8.4 | 8.6 | top |  |
| 10 | Thaloruun, Crown of the Wild King (278488) | 13.8 |  |  |  | 13.8 | 15.2 | 14.3 | 11.2 | 16.4 | 11.8 | 12.1 | top |  |
| 11 | Greathelm of the Colossus (278258) | 12.8 |  |  |  | 12.8 | 16.1 | 13.1 | 11.1 | 13.7 | 10.4 | 10.6 | top |  |
| 12 | Helm of the Executioner (22411) | 10.8 |  |  |  | 10.8 | 15.7 | 11.2 | 9.2 | 11.7 | 8.8 | 9.0 | top, guide |  |
| 13 | Soulforge Faceguard (226989) | 13.5 |  |  | 1.1 | 14.6 | 13.8 | 14.6 | 12.2 | 15.7 | 11.1 | 11.2 | top, guide |  |
| 14 | Mask of Festering Madness (278237) | 10.1 |  |  |  | 10.1 | 15.6 | 10.8 | 8.2 | 12.6 | 7.5 | 7.7 | top |  |
| 15 | Justice Crown (280930) | 14.1 |  |  | 0.7 | 14.8 | 14.6 | 14.9 | 13.1 | 15.3 | 12.1 | 12.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 16 | Helm of the Murkwatch (278417) | 10.9 |  |  |  | 10.9 | 15.1 | 11.3 | 9.7 | 11.7 | 8.9 | 9.1 | top |  |
| 17 | Enriched Thorium Helm (250597) | 14.2 |  |  |  | 14.2 | 13.8 | 14.1 | 11.2 | 15.0 | 10.0 | 10.2 | top, guide |  |
| 18 | Soulforge Greathelm (226976) | 13.2 |  |  | 1.1 | 14.2 | 14.1 | 14.2 | 12.3 | 14.9 | 11.8 | 11.9 | top |  |
| 19 | Roostkeeper's Visage (278273) | 12.6 |  |  |  | 12.6 | 12.3 | 12.8 | 9.4 | 14.7 | 9.1 | 9.2 | top |  |
| 20 | Mask of the Unforgiven (13404) | 7.3 |  |  |  | 7.3 | 14.5 | 7.7 | 5.3 | 8.6 | 5.2 | 5.4 | top |  |
| 21 | Outlaw's Collar (279253) | 11.9 |  |  |  | 11.9 | 12.8 | 11.9 | 9.4 | 14.2 | 8.8 | 9.1 | top |  |
| 22 | Mask of the Dreadmother (278936) | 11.8 |  |  |  | 11.8 | 12.2 | 11.9 | 8.7 | 14.1 | 7.3 | 7.5 | top |  |
| 23 | Crown of Vigilance (278451) | 13.2 |  |  |  | 13.2 | 12.7 | 13.2 | 11.2 | 13.9 | 10.6 | 10.8 | top |  |
| 24 | Helm of Valor (16731) | 12.0 |  |  | 0.5 | 12.6 | 12.3 | 12.7 | 10.5 | 13.8 | 9.7 | 9.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Crown of the Blackmaw (278960) | 12.8 |  |  |  | 12.8 | 12.4 | 12.6 | 10.7 | 13.5 | 10.2 | 10.4 | top |  |
| 26 | Enchanted Thorium Helm (12620) | 12.2 |  |  |  | 12.2 | 11.5 | 12.2 | 9.2 | 13.4 | 8.2 | 8.3 | top, guide |  |
| 28 | Soulforge Crown (226981) | 11.4 |  |  | 1.1 | 12.6 | 12.2 | 12.4 | 10.7 | 13.1 | 10.3 | 10.5 | top |  |
| 29 | Justice Headpiece (280936) | 12.2 |  |  | 0.3 | 12.6 | 11.8 | 12.6 | 10.8 | 13.1 | 10.0 | 10.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 31 | The Black Helm (276071) | 11.8 |  |  |  | 11.8 | 11.1 | 11.7 | 9.0 | 12.9 | 8.0 | 8.2 | guide |  |
| 32 | Lightforge Helm (16727) | 10.6 |  |  | 1.1 | 11.7 | 11.3 | 11.9 | 10.0 | 12.8 | 9.3 | 9.6 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Grand Crusader's Helm (18718) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | 10.7 | 12.6 | 9.6 | 9.7 | top, guide |  |
| 37 | Hyperion Helm of the Defender (10388, suffix 990598) | 11.5 |  |  |  | 11.5 | 10.9 | 11.4 | 8.8 | 12.4 | 7.8 | 8.0 | guide |  |
| 45 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 10.6 |  |  |  | 10.6 | 9.7 | 10.6 | 7.8 | 11.6 | 6.8 | 7.0 | guide |  |
| 46 | Beaststalker's Cap (16677) | 9.2 |  |  | 0.5 | 9.7 | 10.2 | 10.1 | 7.8 | 11.6 | 7.2 | 7.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Blessed Plate Helm (250593) | 10.3 |  |  | 1.2 | 11.5 | 11.5 | 11.4 | 10.3 | 11.6 | 9.6 | 9.7 | top |  |
| 52 | Savage Gladiator Helm (11729) | 9.2 |  |  | 0.7 | 9.8 | 10.0 | 9.9 | 8.2 | 11.2 | 7.5 | 7.6 | set partner |  |
| 64 | Shadowcraft Cap (16707) | 8.0 |  |  | 0.5 | 8.5 | 9.2 | 8.8 | 6.9 | 10.3 | 6.2 | 6.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Imperial Plate Helm (12427) | 8.6 |  |  | 1.1 | 9.7 | 9.2 | 9.6 | 8.3 | 10.1 | 7.8 | 8.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 97 | Coif of Elements (16667) | 7.2 |  |  | 1.1 | 8.3 | 8.2 | 8.4 | 7.5 | 8.8 | 7.0 | 7.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defias Enforcer's Mask (287019) | 7.2 |  |  |  | 7.2 | 7.0 | 7.5 | 6.0 | 8.2 | 6.6 | 6.7 | unvalued: set not in the sim |  |
| 140 | Dreadmist Mask (16698) | 4.9 |  |  | 1.1 | 6.0 | 6.0 | 6.1 | 5.6 | 6.5 | 5.0 | 5.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Wildheart Cowl (16720) | 4.0 |  |  | 1.4 | 5.4 | 5.3 | 5.5 | 5.0 | 5.8 | 4.6 | 4.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Magister's Crown (16686) | 3.7 |  |  | 1.1 | 4.8 | 4.8 | 5.0 | 4.5 | 5.2 | 4.1 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Devout Crown (16693) | 3.5 |  |  | 1.1 | 4.7 | 4.5 | 4.8 | 4.3 | 5.2 | 3.9 | 4.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Twilight Cultist Cowl (20408) | 0.7 |  |  |  | 0.7 | 0.6 | 0.7 | 0.6 | 0.7 | 0.6 | 0.6 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (38 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 4.3 |  |  |  | 4.3 | 10.7 | 5.0 | 3.5 | 5.7 | 3.4 | 3.5 | top |  |
| 2 | Locket of Forbidden Love (279498) | 7.6 |  |  |  | 7.6 | 8.2 | 7.9 | 5.8 | 9.2 | 7.0 | 7.1 | top | yes |
| 3 | King's Covenant (278495) | 4.7 |  |  |  | 4.7 | 9.2 | 5.0 | 4.5 | 4.8 | 4.1 | 4.2 | top |  |
| 4 | Skywarden Pendant (278298) | 4.2 |  |  |  | 4.2 | 8.7 | 4.7 | 3.4 | 5.5 | 3.3 | 3.5 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 4.3 |  |  |  | 4.3 | 8.6 | 4.6 | 3.5 | 5.3 | 3.5 | 3.6 | top |  |
| 6 | Horn of Ve'han (275736) | 3.2 |  |  |  | 3.2 | 7.9 | 3.6 | 2.2 | 4.1 | 2.0 | 2.0 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 6.5 |  |  |  | 6.5 | 6.3 | 6.8 | 4.8 | 7.8 | 5.3 | 5.4 | top, current |  |
| 8 | Gorget of Remorse (278475) | 5.8 |  |  |  | 5.8 | 7.7 | 6.3 | 5.0 | 6.9 | 5.8 | 5.9 | top |  |
| 9 | Oath of Elune (278538) | 6.0 |  |  |  | 6.0 | 6.0 | 6.0 | 4.2 | 7.3 | 3.1 | 3.1 | top |  |
| 10 | Amulet of the Darkmoon (19491) | 5.2 |  |  |  | 5.2 | 6.2 | 5.5 | 4.2 | 6.8 | 3.7 | 3.9 | top |  |
| 11 | Nacreous Shell Necklace (22403) | 2.8 |  |  |  | 2.8 | 6.5 | 3.1 | 2.6 | 3.2 | 2.5 | 2.5 | top, guide |  |
| 12 | Pendant of Celerity (22340) | 2.1 |  |  |  | 2.1 | 6.3 | 2.6 | 1.6 | 3.0 | 1.7 | 1.8 | top |  |
| 13 | Star of Mystaria (12103) | 1.6 |  |  |  | 1.6 | 6.3 | 2.0 | 1.4 | 2.1 | 1.5 | 1.6 | top |  |
| 14 | Shockseed Amulet (278546) | 5.8 |  |  |  | 5.8 | 6.2 | 5.5 | 4.8 | 6.2 | 4.6 | 4.7 | top |  |
| 15 | Talisman of Evasion (13177) | 4.5 |  |  |  | 4.5 | 4.8 | 4.5 | 2.5 | 6.0 | 1.8 | 1.8 | top, guide |  |
| 16 | Beads of Ogre Might (22150) | 2.1 |  |  |  | 2.1 | 5.9 | 2.5 | 1.9 | 2.5 | 1.9 | 1.9 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 2.4 |  |  |  | 2.4 | 5.8 | 2.6 | 2.0 | 2.9 | 1.9 | 1.9 | top |  |
| 18 | Whisperchain Amulet (278453) | 5.2 |  |  |  | 5.2 | 5.3 | 5.0 | 4.5 | 5.7 | 4.0 | 4.0 | top |  |
| 19 | Evil Eye Pendant (18381) | 4.2 |  |  |  | 4.2 | 4.8 | 4.3 | 2.4 | 5.6 | 1.9 | 2.0 | top |  |
| 20 | Orb of the Darkmoon (19426) | 4.9 |  |  |  | 4.9 | 5.2 | 4.8 | 4.5 | 5.0 | 3.9 | 3.9 | top, guide |  |
| 21 | Sentimental Locket (276740) | 1.5 |  |  |  | 1.5 | 5.2 | 1.8 | 1.6 | 1.9 | 1.3 | 1.4 | top |  |
| 22 | Scout's Medallion (19534) | 3.9 |  |  |  | 3.9 | 4.5 | 4.1 | 3.0 | 5.0 | 2.6 | 2.8 | top |  |
| 23 | Artifact Seeker's Pendant (277202) | 3.9 |  |  |  | 3.9 | 4.3 | 4.0 | 3.2 | 4.8 | 2.8 | 2.9 | top |  |
| 24 | Verek's Collar (11755) | 3.9 |  |  |  | 3.9 | 3.9 | 3.8 | 2.5 | 4.8 | 1.9 | 1.9 | top, guide |  |
| 25 | Riptide Pendant (278933) | 4.2 |  |  |  | 4.2 | 4.5 | 4.0 | 3.5 | 4.6 | 3.4 | 3.5 | top |  |
| 26 | Prismatic Pendant of Eluding (12048, suffix 1773) | 3.2 |  |  |  | 3.2 | 3.7 | 3.4 | 2.0 | 4.3 | 1.6 | 1.7 | top |  |
| 27 | Eskhandar's Collar (18205) | 3.9 |  |  |  | 3.9 | 4.2 | 3.7 | 3.2 | 4.3 | 3.0 | 3.1 | top |  |
| 28 | Medallion of Grand Marshal Morris (13091) | 3.4 |  |  |  | 3.4 | 3.2 | 3.4 | 1.7 | 4.2 | 1.1 | 1.1 | guide |  |
| 29 | Woven Ivy Necklace (19159) | 3.3 |  |  |  | 3.3 | 3.8 | 3.5 | 2.7 | 4.2 | 2.4 | 2.4 | top |  |
| 34 | Emberfury Talisman (12929) | 3.6 |  |  |  | 3.6 | 3.9 | 3.4 | 3.0 | 3.9 | 2.9 | 3.0 | top |  |
| 35 | Umbrinoth's Heart (278913) | 3.6 |  |  |  | 3.6 | 3.8 | 3.6 | 3.4 | 3.9 | 2.9 | 2.9 | top |  |
| 46 | Lady Maye's Pendant (14558) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | 2.8 | 3.4 | 2.4 | 2.4 | top |  |
| 47 | Museum Keeper's Chain (281636) | 3.0 |  |  |  | 3.0 | 3.1 | 3.0 | 2.8 | 3.3 | 2.4 | 2.4 | top |  |
| 49 | Archlight Talisman (15856) | 2.9 |  |  |  | 2.9 | 3.0 | 2.9 | 2.7 | 3.1 | 2.4 | 2.4 | guide |  |
| 51 | Beads of Ogre Mojo (22149) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | 2.8 | 3.1 | 2.4 | 2.4 | guide |  |
| 83 | Drakefire Amulet (16309) | 1.4 |  |  |  | 1.4 | 1.3 | 1.4 | 1.2 | 1.6 | 1.0 | 1.0 | guide |  |
| 84 | Lei of Lilies (1315) | 1.4 |  |  |  | 1.4 | 1.3 | 1.4 | 1.2 | 1.6 | 1.0 | 1.0 | unvalued: unmodelled use |  |
| 90 | Lady Alizabeth's Pendant (13002) | 1.1 |  |  |  | 1.1 | 1.1 | 1.1 | 0.9 | 1.3 | 0.8 | 0.8 | guide |  |

## shoulder (46 of 2199 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 16.6 |  |  |  | 16.6 | 16.6 | 17.2 | 12.8 | 19.1 | 13.1 | 13.3 | top, current | yes |
| 2 | Justice Spaulders (280929) | 11.9 |  |  | 0.7 | 12.6 | 16.2 | 12.9 | 11.1 | 13.2 | 10.5 | 10.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Justice Pauldrons (280942) | 13.7 |  |  | 1.1 | 14.8 | 13.8 | 14.8 | 11.9 | 15.6 | 11.6 | 11.8 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Defiler's Plate Spaulders (20212) | 12.8 |  |  | 0.6 | 13.4 | 13.8 | 13.7 | 11.2 | 15.1 | 10.3 | 10.7 | top |  |
| 5 | Pauldrons of Zin-Azshari (278526) | 14.1 |  |  |  | 14.1 | 13.8 | 14.6 | 12.2 | 15.0 | 12.5 | 12.7 | top |  |
| 6 | Deepburn Mantle (278946) | 8.8 |  |  |  | 8.8 | 14.8 | 8.9 | 7.8 | 9.2 | 7.4 | 7.5 | top |  |
| 7 | Auroral Epaulets (278607) | 6.6 |  |  |  | 6.6 | 14.6 | 7.2 | 6.1 | 7.0 | 5.9 | 6.0 | top |  |
| 8 | Drake Root Pauldrons (278394) | 12.8 |  |  |  | 12.8 | 13.1 | 13.1 | 10.6 | 14.3 | 9.8 | 10.1 | top |  |
| 9 | Justice Spaulders (273910) | 10.2 |  |  | 0.7 | 10.9 | 13.8 | 11.2 | 9.6 | 11.3 | 9.1 | 9.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Spaulders of the King's Hunt (278410) | 9.3 |  |  |  | 9.3 | 13.8 | 10.1 | 7.5 | 11.3 | 7.2 | 7.4 | top |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 12.1 |  |  |  | 12.1 | 12.4 | 12.4 | 9.9 | 13.7 | 9.3 | 9.6 | top |  |
| 12 | Justice Pauldrons (273918) | 11.9 |  |  | 1.1 | 12.9 | 12.2 | 12.9 | 10.6 | 13.7 | 10.3 | 10.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 13 | Pauldrons of the Hollow God (278431) | 8.3 |  |  |  | 8.3 | 13.7 | 8.8 | 7.4 | 8.9 | 7.0 | 7.2 | top |  |
| 14 | Soulforge Pauldrons (226987) | 11.7 |  |  | 1.1 | 12.8 | 12.4 | 12.8 | 9.7 | 13.6 | 8.7 | 8.8 | top, guide |  |
| 15 | Darkspear Mantle (272107) | 12.8 |  |  |  | 12.8 | 12.4 | 12.6 | 10.7 | 13.3 | 10.1 | 10.3 | top |  |
| 16 | Darkspear Epaulets (272106) | 11.1 |  |  |  | 11.1 | 12.2 | 11.3 | 8.6 | 13.2 | 8.2 | 8.6 | top |  |
| 17 | Stockade Pauldrons (14552) | 12.2 |  |  |  | 12.2 | 11.6 | 12.1 | 9.2 | 13.2 | 8.1 | 8.2 | top, guide |  |
| 18 | Mantle of Desire (278968) | 12.4 |  |  |  | 12.4 | 11.5 | 12.4 | 8.5 | 13.2 | 9.6 | 9.9 | top |  |
| 19 | Lightforge Spaulders (16729) | 9.1 |  |  | 1.1 | 10.2 | 13.2 | 10.6 | 8.8 | 11.2 | 8.4 | 8.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Soulforge Spaulders (226969) | 11.1 |  |  | 1.1 | 12.2 | 11.7 | 12.6 | 10.4 | 13.1 | 11.1 | 11.2 | top, guide |  |
| 21 | Darkspear Spaulders (272108) | 12.2 |  |  |  | 12.2 | 11.8 | 12.0 | 10.2 | 13.0 | 9.6 | 9.8 | top |  |
| 22 | Justice Epaulets (280935) | 12.0 |  |  | 0.3 | 12.3 | 11.9 | 12.2 | 10.3 | 12.8 | 9.9 | 10.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Spaulders of Valor (16733) | 10.7 |  |  | 0.5 | 11.2 | 11.1 | 11.3 | 8.9 | 12.5 | 8.2 | 8.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Mantle of the Greatstag (278212) | 10.2 |  |  |  | 10.2 | 10.4 | 10.3 | 7.2 | 12.2 | 6.0 | 6.2 | top |  |
| 25 | Patient Terror Pauldrons (278425) | 11.4 |  |  |  | 11.4 | 10.9 | 11.2 | 9.5 | 12.1 | 9.1 | 9.3 | top |  |
| 26 | Skyhowl Spaulder (278959) | 8.2 |  |  |  | 8.2 | 12.0 | 8.4 | 7.1 | 8.4 | 7.0 | 7.1 | top |  |
| 28 | Defiler's Chain Pauldrons (20158) | 9.1 |  |  | 0.6 | 9.7 | 10.2 | 10.1 | 7.9 | 11.6 | 7.3 | 7.5 | top |  |
| 31 | Ebonsteel Spaulders (12557) | 10.2 |  |  |  | 10.2 | 10.0 | 10.3 | 8.3 | 11.2 | 7.8 | 8.1 | guide |  |
| 33 | Justice Epaulets (273914) | 10.1 |  |  | 0.3 | 10.4 | 10.1 | 10.2 | 8.7 | 10.8 | 8.4 | 8.6 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 36 | Warder's Pauldrons (250578) | 9.7 |  |  |  | 9.7 | 9.2 | 9.6 | 7.0 | 10.6 | 6.2 | 6.2 | guide |  |
| 37 | Bile-etched Spaulders (18384) | 9.5 |  |  |  | 9.5 | 9.0 | 9.5 | 7.2 | 10.3 | 6.5 | 6.7 | guide |  |
| 40 | Savage Gladiator Shoulders (277117) | 6.3 |  |  | 0.7 | 7.0 | 10.3 | 7.2 | 6.0 | 7.5 | 5.8 | 5.8 | set partner |  |
| 43 | Slamshot Shoulders (13166) | 8.8 |  |  |  | 8.8 | 10.1 | 8.9 | 7.5 | 9.4 | 7.0 | 7.1 | guide |  |
| 50 | Soulforge Epaulets (226979) | 8.2 |  |  | 1.1 | 9.2 | 8.7 | 9.3 | 8.0 | 9.6 | 7.6 | 7.8 | set partner |  |
| 62 | Blessed Plate Pauldrons (250586) | 7.7 |  |  | 1.2 | 8.9 | 8.8 | 8.8 | 7.9 | 8.9 | 7.4 | 7.5 | set partner |  |
| 67 | Beaststalker's Mantle (16679) | 7.0 |  |  | 0.5 | 7.5 | 7.6 | 7.7 | 6.2 | 8.7 | 5.7 | 5.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Shadowcraft Spaulders (16708) | 6.3 |  |  | 0.5 | 6.8 | 8.4 | 7.2 | 5.4 | 8.5 | 5.0 | 5.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Imperial Plate Shoulders (12428) | 6.5 |  |  | 1.1 | 7.5 | 7.2 | 7.5 | 6.5 | 7.8 | 6.2 | 6.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 91 | Stormshroud Shoulders (15058) | 6.5 |  |  | 0.4 | 6.8 | 6.8 | 6.5 | 5.1 | 7.7 | 4.7 | 4.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 113 | Pauldrons of Elements (16669) | 5.2 |  |  | 1.1 | 6.2 | 5.9 | 6.3 | 5.4 | 6.8 | 5.2 | 5.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Dreadmist Mantle (16701) | 4.2 |  |  | 1.1 | 5.3 | 5.3 | 5.4 | 5.0 | 5.8 | 4.5 | 4.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Wildheart Spaulders (16718) | 3.6 |  |  | 1.4 | 5.0 | 4.9 | 5.0 | 4.6 | 5.3 | 4.2 | 4.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Defias Enforcer's Shoulderpads (276741) | 4.7 |  |  |  | 4.7 | 4.7 | 4.5 | 4.0 | 5.0 | 3.6 | 3.7 | unvalued: set not in the sim |  |
| 180 | Magister's Mantle (16689) | 2.6 |  |  | 1.1 | 3.8 | 3.8 | 3.9 | 3.5 | 4.0 | 3.3 | 3.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Devout Mantle (16695) | 1.8 |  |  | 1.1 | 2.9 | 2.8 | 3.0 | 2.8 | 3.1 | 2.5 | 2.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Mantle (20406) | 0.7 |  |  |  | 0.7 | 0.6 | 0.7 | 0.5 | 0.7 | 0.5 | 0.5 | unvalued: set not in the sim |  |

## back (30 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 5.5 |  |  |  | 5.5 | 11.1 | 6.2 | 4.4 | 7.2 | 4.2 | 4.3 | top |  |
| 2 | Astral Veil (278539) | 5.3 |  |  |  | 5.3 | 9.6 | 5.7 | 5.0 | 5.8 | 4.5 | 4.6 | top, current | yes |
| 3 | Cloak of the Verdant Conclave (278446) | 7.8 |  |  |  | 7.8 | 7.7 | 8.4 | 5.7 | 9.4 | 6.9 | 7.0 | top |  |
| 4 | Cloak of the Unerring (278412) | 5.0 |  |  |  | 5.0 | 9.1 | 5.5 | 4.3 | 6.0 | 4.0 | 4.2 | top |  |
| 5 | Regent's Veil (278550) | 5.5 |  |  |  | 5.5 | 8.9 | 5.7 | 4.2 | 6.5 | 3.8 | 3.8 | top |  |
| 6 | Decayer's Drape (278270) | 4.7 |  |  |  | 4.7 | 8.6 | 4.9 | 4.0 | 5.1 | 4.0 | 4.0 | top |  |
| 7 | Eskhandar's Pelt (18204) | 4.5 |  |  |  | 4.5 | 8.3 | 4.6 | 3.7 | 5.1 | 3.8 | 3.9 | top |  |
| 8 | Shifting Cloak (18511) | 6.2 |  |  |  | 6.2 | 6.9 | 6.4 | 4.4 | 8.0 | 3.7 | 3.9 | top, guide |  |
| 9 | Arcanoweave Cloak (272411) | 3.4 |  |  |  | 3.4 | 7.3 | 3.7 | 3.2 | 3.6 | 3.0 | 3.1 | top, guide |  |
| 10 | Stalwart Cloak (272415) | 3.8 |  |  |  | 3.8 | 7.2 | 4.0 | 3.2 | 4.3 | 3.0 | 3.1 | top, guide |  |
| 11 | Howler's Furs (272414) | 2.9 |  |  |  | 2.9 | 6.6 | 3.2 | 2.6 | 3.4 | 2.5 | 2.5 | top |  |
| 12 | Cloak of Wild Majesty (280205) | 5.7 |  |  |  | 5.7 | 4.8 | 5.7 | 2.6 | 6.6 | 3.8 | 4.0 | top |  |
| 13 | Phantom Commander Cloak (278259) | 4.6 |  |  |  | 4.6 | 5.8 | 5.0 | 3.5 | 6.2 | 3.2 | 3.4 | top |  |
| 14 | Shroud of Bygone Thrones (278514) | 4.8 |  |  |  | 4.8 | 5.3 | 5.0 | 4.0 | 5.9 | 3.5 | 3.6 | top |  |
| 15 | Shadow Prowler's Cloak (22269) | 4.3 |  |  |  | 4.3 | 5.0 | 4.6 | 3.4 | 5.7 | 3.0 | 3.1 | top |  |
| 16 | Stoneskin Gargoyle Cape (13397) | 4.8 |  |  |  | 4.8 | 5.0 | 4.8 | 3.9 | 5.6 | 3.5 | 3.6 | top |  |
| 17 | Sapphiron Drape (17078) | 5.3 |  |  |  | 5.3 | 5.6 | 5.3 | 4.8 | 5.6 | 4.3 | 4.4 | top |  |
| 18 | Drape of the Black Thorn (278215) | 4.9 |  |  |  | 4.9 | 5.1 | 4.7 | 4.0 | 5.3 | 3.9 | 3.9 | top |  |
| 19 | Predator's Shroud (287044) | 4.2 |  |  |  | 4.2 | 4.5 | 4.3 | 3.5 | 5.2 | 3.0 | 3.1 | top |  |
| 20 | Redoubt Cloak (18495) | 4.2 |  |  |  | 4.2 | 4.0 | 4.2 | 2.8 | 5.1 | 2.1 | 2.2 | top, guide |  |
| 21 | The Emperor's New Cape (11930) | 4.0 |  |  |  | 4.0 | 4.2 | 4.1 | 3.2 | 4.9 | 2.9 | 2.9 | top |  |
| 22 | Fel Cape (279269) | 4.4 |  |  |  | 4.4 | 4.4 | 4.2 | 3.5 | 4.8 | 3.4 | 3.5 | top, guide |  |
| 23 | Blisterbane Wrap (12552) | 3.6 |  |  |  | 3.6 | 4.2 | 3.9 | 2.9 | 4.8 | 2.5 | 2.6 | top |  |
| 24 | Cloak of the Tidemistress (276737) | 3.1 |  |  |  | 3.1 | 4.7 | 3.2 | 2.6 | 3.5 | 2.4 | 2.5 | top, guide |  |
| 25 | Chromatic Cloak (18509) | 4.2 |  |  |  | 4.2 | 4.2 | 4.0 | 3.6 | 4.7 | 3.1 | 3.2 | top |  |
| 26 | Cloak of Flames (3475) | 1.1 |  |  |  | 1.1 | 4.7 | 1.4 | 0.9 | 1.2 | 1.1 | 1.1 | top |  |
| 27 | Regal Direhorn Drape (280045) | 4.3 |  |  |  | 4.3 | 4.5 | 4.3 | 4.0 | 4.5 | 3.5 | 3.5 | top, guide |  |
| 36 | Frostwolf Advisor's Cloak (19085) | 4.2 |  |  |  | 4.2 | 4.2 | 4.1 | 3.8 | 4.3 | 3.2 | 3.3 | top |  |
| 37 | Bloodmoon Cloak (12967) | 3.6 |  |  |  | 3.6 | 3.4 | 3.6 | 2.8 | 4.2 | 2.2 | 2.2 | guide |  |
| 53 | Hide of the Wild (18510) | 3.7 |  |  |  | 3.7 | 3.9 | 3.8 | 3.5 | 3.9 | 3.0 | 3.0 | top |  |

## chest (48 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 19.8 |  |  | 1.1 | 20.8 | 20.5 | 20.9 | 15.3 | 22.1 | 13.5 | 13.8 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Convergence Plate (278500) | 20.1 |  |  |  | 20.1 | 19.6 | 20.6 | 17.2 | 21.4 | 17.5 | 17.8 | top |  |
| 3 | Justice Breastplate (280928) | 19.0 |  |  | 0.7 | 19.8 | 19.0 | 20.4 | 16.9 | 21.2 | 17.7 | 17.9 | top, current: Justice Battlegear: 3 piece bonus not modelled | yes |
| 4 | Scarletfang Vest (278935) | 11.8 |  |  |  | 11.8 | 20.8 | 13.5 | 9.2 | 15.3 | 10.3 | 10.7 | top |  |
| 5 | Soulforge Chestguards (226992) | 17.3 |  |  | 1.1 | 18.4 | 17.5 | 18.9 | 15.1 | 20.1 | 15.3 | 15.6 | top, guide |  |
| 6 | Dynastic Breastplate (279486) | 15.7 |  |  |  | 15.7 | 20.1 | 15.8 | 13.1 | 16.7 | 12.8 | 13.2 | top |  |
| 7 | Warden's Resolve (278979) | 18.9 |  |  |  | 18.9 | 17.4 | 18.7 | 14.4 | 19.9 | 14.9 | 15.2 | top |  |
| 8 | Breastplate of the Chromatic Flight (12895) | 16.8 |  |  |  | 16.8 | 16.7 | 16.9 | 13.2 | 18.8 | 12.0 | 12.3 | top, guide |  |
| 9 | Warplate of Burden (278452) | 16.8 |  |  |  | 16.8 | 17.7 | 17.0 | 13.7 | 18.4 | 13.3 | 13.7 | top |  |
| 10 | Ironoak Breastplate (278207) | 16.6 |  |  |  | 16.6 | 15.4 | 16.4 | 12.6 | 18.1 | 11.2 | 11.4 | top |  |
| 11 | Blightbark Hauberk (278251) | 11.6 |  |  |  | 11.6 | 17.3 | 12.1 | 10.3 | 12.2 | 9.7 | 9.8 | top |  |
| 12 | Tunic of the Restless (278449) | 11.3 |  |  |  | 11.3 | 17.2 | 12.2 | 9.2 | 14.2 | 8.3 | 8.7 | top |  |
| 13 | Cuirass of the Broken Oath (278275) | 14.5 |  |  |  | 14.5 | 15.5 | 14.8 | 11.4 | 17.1 | 11.0 | 11.3 | top |  |
| 14 | Ritualforged Breastplate (280210) | 13.3 |  |  |  | 13.3 | 16.9 | 13.6 | 11.8 | 14.1 | 10.9 | 11.1 | top |  |
| 15 | Soulforge Breastplate (226973) | 15.2 |  |  | 1.1 | 16.2 | 16.1 | 16.1 | 14.1 | 16.9 | 13.4 | 13.7 | top |  |
| 16 | Vest of the Lightless Sky (278509) | 11.7 |  |  |  | 11.7 | 16.6 | 12.0 | 9.6 | 13.7 | 9.2 | 9.6 | top |  |
| 17 | Justice Tunic (280934) | 15.3 |  |  | 0.3 | 15.7 | 15.1 | 15.6 | 13.2 | 16.4 | 12.7 | 12.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 18 | Breastplate of Bloodthirst (12757) | 11.3 |  |  |  | 11.3 | 16.3 | 12.1 | 9.2 | 13.9 | 8.5 | 8.8 | top |  |
| 19 | Ornate Adamantium Breastplate (15413) | 14.8 |  |  |  | 14.8 | 13.7 | 14.7 | 11.1 | 15.9 | 10.1 | 10.3 | top, guide |  |
| 20 | Enriched Thorium Breastplate (250595) | 14.8 |  |  |  | 14.8 | 14.1 | 14.7 | 11.5 | 15.9 | 10.3 | 10.5 | top, guide |  |
| 21 | Deathbone Chestplate (14624) | 13.2 |  |  | 1.0 | 14.2 | 13.2 | 14.2 | 9.9 | 15.8 | 8.8 | 9.1 | top, guide |  |
| 22 | Robe of Withered Boughs (278236) | 8.2 |  |  |  | 8.2 | 15.8 | 8.7 | 7.5 | 8.8 | 7.0 | 7.1 | top |  |
| 23 | Furbolg Rib Protector (280084) | 9.8 |  |  |  | 9.8 | 15.8 | 10.6 | 7.8 | 11.8 | 7.5 | 7.8 | top |  |
| 24 | Dawn Armor (252483) | 10.2 |  |  |  | 10.2 | 15.7 | 10.9 | 7.7 | 12.9 | 7.7 | 8.0 | top |  |
| 25 | Warrior's Embrace (10845) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | 9.6 | 15.7 | 8.3 | 8.5 | top |  |
| 27 | Kromcrush's Chestplate (18503) | 14.1 |  |  |  | 14.1 | 13.2 | 14.0 | 10.6 | 15.2 | 9.7 | 9.9 | top |  |
| 28 | Enchanted Thorium Breastplate (12618) | 13.8 |  |  |  | 13.8 | 12.9 | 13.7 | 10.5 | 15.0 | 9.4 | 9.7 | top, guide |  |
| 29 | Breastplate of Valor (16730) | 13.2 |  |  | 0.5 | 13.7 | 13.4 | 13.8 | 11.4 | 14.9 | 10.7 | 10.9 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Savage Gladiator Chain (11726) | 12.3 |  |  | 0.7 | 12.9 | 13.7 | 12.9 | 10.6 | 14.6 | 10.2 | 10.5 | top |  |
| 35 | Aerieguard Breastplate (278296) | 13.6 |  |  |  | 13.6 | 12.8 | 13.7 | 11.7 | 14.1 | 10.8 | 11.1 | top |  |
| 36 | Soulforge Embrace (226984) | 12.4 |  |  | 1.1 | 13.5 | 12.7 | 13.5 | 11.7 | 14.1 | 10.8 | 11.1 | top |  |
| 41 | Lightforge Breastplate (16726) | 11.7 |  |  | 1.1 | 12.8 | 12.2 | 12.8 | 10.9 | 13.6 | 10.4 | 10.7 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Breastplate of the Drowned Moon (278931) | 12.8 |  |  |  | 12.8 | 13.0 | 12.6 | 11.0 | 13.2 | 10.5 | 10.7 | top |  |
| 49 | Energized Chestplate (18312) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | 10.9 | 13.2 | 10.1 | 10.2 | guide |  |
| 55 | Shadowcraft Tunic (16721) | 8.4 |  |  | 0.5 | 8.8 | 12.8 | 9.5 | 7.0 | 11.0 | 6.7 | 6.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Beaststalker's Tunic (16674) | 10.2 |  |  | 0.5 | 10.7 | 11.2 | 11.1 | 8.7 | 12.6 | 8.1 | 8.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Blessed Plate Chest (250594) | 10.8 |  |  | 1.2 | 12.0 | 11.8 | 12.0 | 10.6 | 12.2 | 10.0 | 10.2 | set partner |  |
| 69 | Imperial Plate Chest (12422) | 9.8 |  |  | 1.1 | 10.8 | 10.3 | 10.8 | 9.3 | 11.3 | 8.8 | 8.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 79 | Vest of Elements (16666) | 9.2 |  |  | 1.1 | 10.4 | 10.2 | 10.4 | 9.2 | 10.8 | 8.6 | 8.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Bloodmail Hauberk (14611) | 8.5 |  |  | 0.7 | 9.2 | 8.7 | 9.2 | 7.5 | 10.2 | 6.7 | 6.8 | set partner |  |
| 101 | Defias Enforcer's Chest (287020) | 7.8 |  |  |  | 7.8 | 8.8 | 8.2 | 6.3 | 9.6 | 5.8 | 6.0 | unvalued: set not in the sim |  |
| 146 | Stormshroud Armor (15056) | 6.8 |  |  | 0.4 | 7.2 | 7.3 | 6.7 | 5.2 | 7.8 | 5.2 | 5.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 197 | Wildheart Vest (16706) | 4.2 |  |  | 1.4 | 5.6 | 5.3 | 5.7 | 5.1 | 6.1 | 4.7 | 4.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Dragonscale Breastplate (8367) | 5.7 |  |  |  | 5.7 | 5.0 | 5.7 | 5.0 | 6.0 | 4.2 | 4.4 | unvalued: unmodelled use |  |
| 212 | Dreadmist Robe (16700) | 3.7 |  |  | 1.1 | 4.8 | 4.5 | 4.9 | 4.2 | 5.5 | 3.9 | 4.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Magister's Robes (16688) | 3.9 |  |  | 1.1 | 5.0 | 5.0 | 5.2 | 4.8 | 5.4 | 4.3 | 4.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Robe (16690) | 3.7 |  |  | 1.1 | 4.8 | 4.7 | 5.0 | 4.5 | 5.3 | 4.0 | 4.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 296 | Twilight Cultist Robe (20407) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | 0.7 | 0.8 | 0.7 | 0.7 | unvalued: set not in the sim |  |

## wrist (46 of 1970 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 11.1 |  |  |  | 11.1 | 14.2 | 11.2 | 9.1 | 11.8 | 8.2 | 8.3 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 6.3 |  |  |  | 6.3 | 12.6 | 7.0 | 5.0 | 8.1 | 4.8 | 5.0 | top |  |
| 3 | Kindred Bands (278499) | 7.5 |  |  |  | 7.5 | 11.8 | 8.2 | 6.0 | 9.3 | 5.7 | 5.9 | top |  |
| 4 | Bracers of Borrowed Power (280211) | 9.9 |  |  |  | 9.9 | 10.3 | 10.1 | 8.5 | 10.9 | 7.8 | 8.0 | top |  |
| 5 | Vambraces of Bound Spirit (278445) | 9.3 |  |  |  | 9.3 | 8.9 | 9.2 | 7.2 | 10.4 | 6.2 | 6.3 | top |  |
| 6 | Stillwind's Bindings (278502) | 5.5 |  |  |  | 5.5 | 9.8 | 6.1 | 4.5 | 7.0 | 4.2 | 4.3 | top |  |
| 7 | Deepwell Armguards (278657) | 8.6 |  |  |  | 8.6 | 7.3 | 8.5 | 5.0 | 9.5 | 6.1 | 6.3 | top |  |
| 8 | Bracers of Unending Watch (278978) | 7.8 |  |  |  | 7.8 | 6.5 | 7.8 | 3.6 | 8.9 | 5.3 | 5.6 | top |  |
| 9 | Astral Bindings (278300) | 7.5 |  |  |  | 7.5 | 7.3 | 7.8 | 5.7 | 8.9 | 6.0 | 6.0 | top |  |
| 10 | Bearclaw Bracers (278322) | 8.3 |  |  |  | 8.3 | 8.2 | 8.2 | 6.9 | 8.8 | 6.7 | 6.8 | top |  |
| 11 | Vambraces of Echoing Stone (279494) | 8.4 |  |  |  | 8.4 | 8.8 | 8.2 | 7.3 | 8.7 | 6.9 | 7.0 | top |  |
| 12 | Battleborn Armbraces (12936) | 5.2 |  |  |  | 5.2 | 8.8 | 5.3 | 4.2 | 5.5 | 4.5 | 4.6 | top |  |
| 13 | Soulforge Wristguards (226985) | 7.0 |  |  | 1.1 | 8.2 | 7.8 | 8.2 | 6.8 | 8.8 | 6.2 | 6.2 | top, guide |  |
| 14 | Bracers of Royal Authority (278549) | 6.9 |  |  |  | 6.9 | 8.6 | 7.0 | 6.0 | 7.3 | 5.7 | 5.8 | top |  |
| 15 | Berserker Bracers (19578) | 7.7 |  |  |  | 7.7 | 7.9 | 7.8 | 6.5 | 8.6 | 6.0 | 6.1 | top |  |
| 16 | Moonwake Bands (278210) | 4.7 |  |  |  | 4.7 | 8.4 | 4.9 | 4.2 | 5.0 | 3.9 | 4.0 | top |  |
| 17 | Spike Crested Bracers (280061) | 5.4 |  |  |  | 5.4 | 8.4 | 5.7 | 4.6 | 5.8 | 4.4 | 4.5 | top, guide |  |
| 18 | Gargantuan Wristguards (280010) | 5.7 |  |  |  | 5.7 | 8.2 | 5.8 | 4.8 | 6.0 | 4.5 | 4.7 | top, guide |  |
| 19 | Slashclaw Bracers (13211) | 4.3 |  |  |  | 4.3 | 8.1 | 4.7 | 3.5 | 5.2 | 3.4 | 3.5 | top |  |
| 20 | Soulforge Bracers (226970) | 6.5 |  |  | 1.1 | 7.7 | 7.5 | 7.7 | 6.8 | 8.0 | 6.3 | 6.5 | top, guide |  |
| 21 | Dreamsap Wristguards (278542) | 4.2 |  |  |  | 4.2 | 8.0 | 4.5 | 3.9 | 4.6 | 3.6 | 3.7 | top |  |
| 22 | Warder's Wristguards (250583) | 7.0 |  |  |  | 7.0 | 6.8 | 7.0 | 5.0 | 7.8 | 4.3 | 4.4 | top, guide |  |
| 23 | Vigorsteel Vambraces (13951) | 6.8 |  |  |  | 6.8 | 7.8 | 7.0 | 5.5 | 7.7 | 5.1 | 5.2 | top, guide |  |
| 24 | Scarlet Forgemaster's Bindings (284091) | 6.5 |  |  |  | 6.5 | 6.7 | 6.7 | 5.2 | 7.5 | 4.8 | 5.0 | top |  |
| 25 | Bracers of Valor (16735) | 6.2 |  |  | 0.5 | 6.8 | 6.6 | 6.8 | 5.5 | 7.5 | 5.0 | 5.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Forest Stalker's Bracers (19587) | 5.9 |  |  |  | 5.9 | 6.9 | 6.2 | 4.8 | 7.4 | 4.3 | 4.5 | top |  |
| 27 | Lightforge Bracers (16722) | 5.5 |  |  | 1.1 | 6.7 | 6.7 | 6.8 | 5.8 | 7.4 | 5.5 | 5.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Time-Forgotten Bindings (287041) | 4.0 |  |  |  | 4.0 | 7.3 | 4.2 | 3.4 | 4.5 | 3.2 | 3.4 | top |  |
| 29 | Blackmist Armguards (12966) | 3.9 |  |  |  | 3.9 | 7.3 | 4.2 | 3.5 | 4.5 | 3.1 | 3.1 | guide |  |
| 30 | Berserker Bracers (19580) | 6.5 |  |  |  | 6.5 | 6.8 | 6.7 | 5.5 | 7.3 | 5.1 | 5.2 | top |  |
| 33 | Beaststalker's Bindings (16681) | 5.2 |  |  | 0.5 | 5.7 | 6.2 | 5.9 | 4.5 | 6.8 | 4.2 | 4.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Black Steel Bindings (22205) | 6.0 |  |  |  | 6.0 | 6.2 | 6.2 | 5.0 | 6.8 | 4.7 | 4.8 | guide |  |
| 35 | Stormroot Bindings (278213) | 6.6 |  |  |  | 6.6 | 6.7 | 6.6 | 6.0 | 6.8 | 5.3 | 5.4 | top |  |
| 38 | Bracers of Natural Order (278458) | 6.2 |  |  |  | 6.2 | 6.3 | 6.2 | 5.6 | 6.6 | 5.0 | 5.1 | top |  |
| 40 | Dawnbloom Bracers (278545) | 6.2 |  |  |  | 6.2 | 5.8 | 6.2 | 5.3 | 6.5 | 4.9 | 5.0 | top |  |
| 42 | Soulforge Bindings (226977) | 5.2 |  |  | 1.1 | 6.3 | 6.0 | 6.3 | 5.5 | 6.5 | 5.2 | 5.3 | top |  |
| 46 | Iron-Wrought Cuffs (287023) | 5.7 |  |  |  | 5.7 | 5.3 | 5.7 | 3.8 | 6.4 | 3.2 | 3.4 | guide |  |
| 51 | Blessed Plate Bracers (250590) | 4.8 |  |  | 1.2 | 6.0 | 6.0 | 6.0 | 5.4 | 6.2 | 5.1 | 5.2 | top, guide |  |
| 60 | Shadowcraft Bracers (16710) | 4.2 |  |  | 0.5 | 4.7 | 5.3 | 4.9 | 3.7 | 5.8 | 3.5 | 3.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Bindings of Elements (16671) | 3.5 |  |  | 1.1 | 4.6 | 5.5 | 4.7 | 4.2 | 4.8 | 4.0 | 4.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Gordok Bracers of Power (18533) | 5.3 |  |  |  | 5.3 | 5.2 | 5.3 | 4.5 | 5.5 | 4.2 | 4.3 | guide |  |
| 70 | Imperial Plate Bracers (12425) | 4.2 |  |  | 1.1 | 5.2 | 5.0 | 5.2 | 4.6 | 5.5 | 4.3 | 4.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 136 | Dreadmist Bracers (16703) | 2.5 |  |  | 1.1 | 3.6 | 3.5 | 3.6 | 3.4 | 3.9 | 3.0 | 3.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Bracers (16697) | 1.9 |  |  | 1.1 | 3.0 | 3.0 | 3.0 | 2.9 | 3.2 | 2.6 | 2.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Wildheart Bracers (16714) | 1.5 |  |  | 1.4 | 2.9 | 2.9 | 3.0 | 2.8 | 3.0 | 2.7 | 2.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Bindings (16683) | 1.1 |  |  | 1.1 | 2.3 | 2.2 | 2.4 | 2.0 | 2.6 | 2.0 | 2.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 2331 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Gauntlets (280925) | 11.4 |  |  | 0.7 | 12.2 | 15.9 | 12.5 | 10.8 | 12.8 | 10.1 | 10.3 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Legionmaster's Handgrips (278988) | 10.6 |  |  |  | 10.6 | 15.2 | 10.7 | 8.9 | 11.2 | 8.8 | 8.9 | top |  |
| 3 | Great-Horn Gauntlets (278537) | 11.2 |  |  |  | 11.2 | 15.0 | 11.3 | 9.4 | 11.9 | 9.2 | 9.4 | top |  |
| 4 | Songwood Grasps (278941) | 8.8 |  |  |  | 8.8 | 14.9 | 9.3 | 5.5 | 10.1 | 6.8 | 7.0 | top |  |
| 5 | Talons of the Iron Raven (279503) | 12.2 |  |  |  | 12.2 | 12.6 | 13.2 | 9.2 | 14.8 | 10.7 | 10.8 | top |  |
| 6 | Justice Handguards (280938) | 12.8 |  |  | 1.1 | 13.9 | 13.5 | 13.9 | 11.5 | 14.8 | 10.3 | 10.6 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Huntmaster's Gauntlets (278277) | 13.5 |  |  |  | 13.5 | 13.2 | 14.0 | 11.7 | 14.6 | 12.1 | 12.2 | top |  |
| 8 | Suffocating Gauntlets (278418) | 13.4 |  |  |  | 13.4 | 13.4 | 13.3 | 9.1 | 14.5 | 7.7 | 7.8 | top |  |
| 9 | Storm Gauntlets (12632) | 6.6 | 4.0 |  |  | 10.7 | 14.3 | 10.9 | 9.9 | 10.9 | 9.6 | 9.7 | top |  |
| 10 | Thunderwake Handguards (278510) | 9.1 |  |  |  | 9.1 | 14.1 | 9.4 | 8.1 | 9.7 | 7.5 | 7.6 | top |  |
| 11 | Justice Gauntlets (273909) | 9.9 |  |  | 0.7 | 10.6 | 13.7 | 10.9 | 9.4 | 11.2 | 8.8 | 9.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Force Imbued Gauntlets (18383) | 8.8 | 4.1 |  |  | 12.8 | 12.2 | 12.8 | 10.6 | 13.7 | 9.9 | 10.1 | top, current | yes |
| 13 | Gloves of Bitter Service (278464) | 9.6 |  |  |  | 9.6 | 13.4 | 10.2 | 7.0 | 11.3 | 7.2 | 7.3 | top |  |
| 14 | Justice Handguards (273917) | 11.1 |  |  | 1.1 | 12.2 | 11.8 | 12.2 | 10.2 | 12.9 | 9.2 | 9.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 15 | Soulforge Handguards (226990) | 10.7 |  |  | 1.1 | 11.8 | 11.4 | 11.7 | 9.4 | 12.8 | 8.3 | 8.4 | top, guide |  |
| 16 | Heavy Thorium Gauntlets (279264) | 11.3 |  |  |  | 11.3 | 10.8 | 11.2 | 8.2 | 12.6 | 7.2 | 7.3 | top, guide |  |
| 17 | Voone's Vice Grips (13963) | 6.8 |  |  |  | 6.8 | 12.3 | 7.3 | 5.5 | 8.0 | 5.3 | 5.5 | top |  |
| 18 | Raider Gauntlets (272095) | 10.8 |  |  |  | 10.8 | 11.1 | 10.9 | 9.1 | 11.9 | 8.4 | 8.6 | top |  |
| 19 | Venomclasp Gauntlets (278938) | 11.2 |  |  |  | 11.2 | 10.9 | 10.9 | 9.3 | 11.6 | 8.8 | 9.1 | top |  |
| 20 | Warder's Gloves (250553) | 10.4 |  |  |  | 10.4 | 10.1 | 10.4 | 7.7 | 11.5 | 6.6 | 6.7 | top, guide |  |
| 21 | Stronghold Gauntlets (12639) | 10.6 |  |  |  | 10.6 | 10.2 | 10.2 | 8.3 | 11.5 | 7.8 | 7.9 | top, guide |  |
| 22 | Chillhowl's Dominion (279493) | 10.6 |  |  |  | 10.6 | 10.1 | 10.5 | 8.3 | 11.3 | 7.5 | 7.7 | top |  |
| 23 | Gloves of Stolen Divinity (280209) | 9.2 |  |  |  | 9.2 | 10.5 | 9.4 | 7.3 | 11.2 | 7.0 | 7.2 | top |  |
| 24 | Godhunter Grips (278390) | 8.2 |  |  |  | 8.2 | 10.9 | 8.6 | 6.7 | 9.9 | 6.2 | 6.3 | top |  |
| 28 | Deathbone Gauntlets (14622) | 8.6 |  |  | 1.0 | 9.6 | 8.9 | 9.6 | 7.0 | 10.7 | 6.2 | 6.4 | top, guide |  |
| 29 | Soulforge Gauntlets (226975) | 9.2 |  |  | 1.1 | 10.3 | 10.2 | 10.2 | 8.9 | 10.7 | 8.6 | 8.8 | top, guide |  |
| 31 | Sentinel's Gloves (250552) | 9.4 |  |  |  | 9.4 | 8.9 | 9.3 | 6.7 | 10.6 | 5.8 | 5.9 | guide |  |
| 32 | Stonegrip Gauntlets (13072) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | 6.6 | 10.3 | 5.8 | 5.9 | guide |  |
| 35 | Justice Gloves (280931) | 9.1 |  |  | 0.3 | 9.4 | 8.9 | 9.6 | 8.2 | 9.9 | 7.6 | 7.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 39 | Gauntlets of Valor (16737) | 8.2 |  |  | 0.5 | 8.8 | 8.6 | 8.8 | 7.0 | 9.5 | 6.5 | 6.5 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Fiery Plate Gauntlets (12631) | 4.1 | 5.0 |  |  | 9.1 | 8.7 | 9.1 | 8.3 | 9.1 | 8.3 | 8.4 | top |  |
| 56 | Justice Gloves (273913) | 7.8 |  |  | 0.3 | 8.2 | 7.7 | 8.2 | 7.0 | 8.6 | 6.5 | 6.7 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 60 | Gauntlets of Elements (16672) | 4.2 |  |  | 1.1 | 5.3 | 8.4 | 5.7 | 4.8 | 5.7 | 4.8 | 4.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Blessed Plate Gauntlet (250588) | 6.9 |  |  | 1.2 | 8.1 | 7.8 | 8.1 | 7.2 | 8.3 | 6.7 | 6.8 | set partner |  |
| 68 | Soulforge Fists (226982) | 6.8 |  |  | 1.1 | 7.9 | 7.5 | 8.0 | 6.9 | 8.2 | 6.5 | 6.7 | set partner |  |
| 81 | Lightforge Gauntlets (16724) | 6.4 |  |  | 1.1 | 7.5 | 7.2 | 7.6 | 6.6 | 7.8 | 6.3 | 6.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Beaststalker's Gloves (16676) | 6.0 |  |  | 0.5 | 6.5 | 6.8 | 6.8 | 5.2 | 7.7 | 4.9 | 5.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Savage Gladiator Grips (11730) | 6.0 |  |  | 0.7 | 6.7 | 6.8 | 6.8 | 5.6 | 7.7 | 5.2 | 5.3 | set partner |  |
| 90 | Imperial Plate Gauntlets (250589) | 6.2 |  |  | 1.1 | 7.2 | 6.9 | 7.2 | 6.3 | 7.5 | 5.9 | 6.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 93 | Stormshroud Gloves (21278) | 3.3 |  |  | 0.4 | 3.7 | 7.4 | 3.8 | 3.0 | 4.0 | 3.3 | 3.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 94 | Dreadmist Wraps (16705) | 2.9 |  |  | 1.1 | 4.0 | 7.4 | 4.2 | 3.6 | 4.5 | 3.5 | 3.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Bloodmail Gauntlets (14615) | 6.2 |  |  | 0.7 | 6.8 | 6.9 | 6.8 | 5.8 | 7.3 | 5.7 | 5.8 | set partner |  |
| 107 | Shadowcraft Gloves (16712) | 5.5 |  |  | 0.5 | 5.9 | 6.5 | 6.2 | 4.9 | 7.1 | 4.5 | 4.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Magister's Gloves (16684) | 2.7 |  |  | 1.1 | 3.8 | 3.8 | 3.9 | 3.5 | 4.0 | 3.2 | 3.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Devout Gloves (16692) | 2.4 |  |  | 1.1 | 3.5 | 3.5 | 3.5 | 3.2 | 3.8 | 3.0 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Wildheart Gloves (16717) | 1.7 |  |  | 1.4 | 3.1 | 3.0 | 3.1 | 2.9 | 3.1 | 2.8 | 2.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (49 of 2164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 12.6 |  |  |  | 12.6 | 15.9 | 12.8 | 10.2 | 13.6 | 9.2 | 9.4 | top |  |
| 2 | Primeval Beast Girdle (278393) | 14.2 |  |  |  | 14.2 | 14.2 | 14.2 | 11.6 | 15.2 | 10.2 | 10.4 | top, current | yes |
| 3 | Cord of Ancient Burden (278497) | 11.1 |  |  |  | 11.1 | 12.2 | 11.4 | 7.5 | 14.0 | 6.4 | 6.6 | top |  |
| 4 | Lover's Guile (278965) | 8.4 |  |  |  | 8.4 | 13.8 | 9.1 | 6.8 | 10.4 | 6.4 | 6.6 | top |  |
| 5 | Girdle of the Drowned (278424) | 10.2 |  |  |  | 10.2 | 13.7 | 10.5 | 8.9 | 10.8 | 8.4 | 8.6 | top |  |
| 6 | Belt of Fallen Kingdoms (278513) | 11.8 |  |  |  | 11.8 | 11.4 | 11.6 | 8.8 | 13.2 | 7.6 | 7.8 | top |  |
| 7 | Soulforge Belt (226971) | 8.1 |  |  | 1.1 | 9.1 | 12.5 | 9.4 | 8.1 | 9.7 | 7.8 | 7.9 | top, guide |  |
| 8 | Shattering Star Girdle (278303) | 10.8 |  |  |  | 10.8 | 12.4 | 10.8 | 9.1 | 11.7 | 8.7 | 8.8 | top |  |
| 9 | Waistband of Ala'ro (278320) | 8.8 |  |  |  | 8.8 | 12.3 | 9.1 | 7.8 | 9.4 | 7.2 | 7.3 | top |  |
| 10 | Moonsplitter Cord (278308) | 7.2 |  |  |  | 7.2 | 12.1 | 7.8 | 5.5 | 9.2 | 5.6 | 5.8 | top |  |
| 11 | Warbelt of the Wildlord (279497) | 8.9 |  |  |  | 8.9 | 11.9 | 9.2 | 8.1 | 9.7 | 7.3 | 7.5 | top |  |
| 12 | Girdle of Living Granite (278268) | 10.3 |  |  |  | 10.3 | 8.3 | 10.4 | 4.2 | 11.8 | 7.2 | 7.5 | top |  |
| 13 | Wildkeeper's Cord (278204) | 6.2 |  |  |  | 6.2 | 11.6 | 6.6 | 5.5 | 6.8 | 5.2 | 5.3 | top |  |
| 14 | Brigam Girdle (13142) | 8.0 |  |  |  | 8.0 | 11.3 | 8.2 | 6.8 | 8.7 | 6.5 | 6.6 | top, guide |  |
| 15 | Warder's Waistguard (250573) | 10.2 |  |  |  | 10.2 | 9.8 | 10.1 | 7.5 | 11.1 | 6.5 | 6.7 | top, guide |  |
| 16 | Redeemer's Waistcord (272405) | 10.3 |  |  |  | 10.3 | 10.1 | 10.1 | 8.6 | 10.9 | 8.1 | 8.3 | top |  |
| 17 | Waistguard of Hidden Splendor (278916) | 10.4 |  |  |  | 10.4 | 10.5 | 10.2 | 8.6 | 10.9 | 8.6 | 8.8 | top |  |
| 18 | Soulforge Waistguard (226986) | 9.1 |  |  | 1.1 | 10.2 | 9.8 | 10.2 | 8.6 | 10.8 | 7.8 | 8.0 | top, guide |  |
| 19 | Belt of Valor (16736) | 8.9 |  |  | 0.5 | 9.4 | 9.5 | 9.6 | 7.3 | 10.7 | 6.6 | 6.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Marksman's Girdle (22232) | 6.2 |  |  |  | 6.2 | 10.6 | 6.8 | 4.8 | 7.7 | 4.7 | 4.9 | top |  |
| 21 | Blackmaw Chain Belt (280067) | 8.4 |  |  |  | 8.4 | 8.9 | 8.7 | 6.2 | 10.3 | 5.5 | 5.6 | top |  |
| 22 | Handcrafted Mastersmith Girdle (13502) | 9.3 |  |  |  | 9.3 | 9.3 | 9.4 | 7.6 | 10.2 | 7.2 | 7.5 | top |  |
| 23 | Belt of Endless Marches (278256) | 8.1 |  |  |  | 8.1 | 9.1 | 8.7 | 6.3 | 10.2 | 5.9 | 6.2 | top |  |
| 24 | Deathbone Girdle (14620) | 8.1 |  |  | 1.0 | 9.1 | 8.4 | 9.1 | 6.7 | 10.2 | 6.0 | 6.1 | top, guide |  |
| 25 | Vindicator's Belt (272404) | 9.8 |  |  |  | 9.8 | 9.9 | 9.8 | 8.8 | 10.1 | 8.0 | 8.1 | top, guide |  |
| 26 | Sentinel's Waistguard (250572) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | 6.3 | 9.8 | 5.5 | 5.5 | top, guide |  |
| 27 | Frost Giant Belt (279517) | 9.3 |  |  |  | 9.3 | 9.3 | 9.2 | 7.8 | 9.8 | 7.5 | 7.7 | top |  |
| 28 | Lightforge Belt (16723) | 6.9 |  |  | 1.1 | 8.1 | 9.7 | 8.2 | 7.2 | 8.5 | 6.8 | 7.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Rainbow Girdle (13384) | 8.9 |  |  |  | 8.9 | 9.2 | 9.1 | 7.6 | 9.7 | 7.0 | 7.2 | top |  |
| 30 | Starcaller Cord (279489) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | 7.7 | 9.2 | 7.0 | 7.2 | top |  |
| 31 | Defiler's Plate Girdle (20204) | 8.2 |  |  | 0.6 | 8.8 | 8.7 | 8.6 | 7.4 | 9.2 | 7.2 | 7.3 | top |  |
| 32 | Waistguard of the Inexorable (278944) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | 7.4 | 9.2 | 6.8 | 7.0 | top |  |
| 34 | Officer's Waistguard (250571) | 8.0 |  |  |  | 8.0 | 8.2 | 8.1 | 6.6 | 8.9 | 6.1 | 6.2 | guide |  |
| 35 | Soulforge Cord (226978) | 7.5 |  |  | 1.1 | 8.6 | 8.2 | 8.5 | 7.3 | 8.9 | 7.0 | 7.2 | top |  |
| 39 | Justicar's Waistguard (250575) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | 7.5 | 8.7 | 6.8 | 6.9 | top, guide |  |
| 40 | Winterhide Cinch (278616) | 7.5 |  |  |  | 7.5 | 7.6 | 7.8 | 6.2 | 8.7 | 7.0 | 7.2 | top |  |
| 44 | Bloodmail Belt (14614) | 6.5 |  |  | 0.7 | 7.2 | 7.7 | 7.5 | 6.1 | 8.4 | 5.7 | 5.8 | set partner |  |
| 57 | Blessed Plate Belt (250592) | 6.5 |  |  | 1.2 | 7.8 | 7.8 | 7.8 | 7.0 | 7.8 | 6.5 | 6.7 | set partner |  |
| 63 | Clutchlord's Support (275626) | 7.2 |  |  |  | 7.2 | 6.7 | 7.2 | 6.0 | 7.7 | 5.5 | 5.7 | guide |  |
| 67 | Goregasher Support (275623) | 7.2 |  |  |  | 7.2 | 6.8 | 7.1 | 6.1 | 7.5 | 5.5 | 5.7 | guide |  |
| 73 | Defiler's Chain Girdle (20150) | 6.2 |  |  | 0.6 | 6.8 | 6.9 | 6.6 | 5.7 | 7.2 | 5.5 | 5.7 | set partner |  |
| 85 | Shadowcraft Belt (16713) | 5.3 |  |  | 0.5 | 5.8 | 6.5 | 6.0 | 4.8 | 7.0 | 4.3 | 4.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Imperial Plate Belt (12424) | 5.5 |  |  | 1.1 | 6.5 | 6.2 | 6.5 | 5.7 | 6.8 | 5.3 | 5.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 103 | Beaststalker's Belt (16680) | 5.1 |  |  | 0.5 | 5.5 | 5.9 | 5.8 | 4.7 | 6.5 | 4.3 | 4.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Cord of Elements (16673) | 3.5 |  |  | 1.1 | 4.6 | 4.5 | 4.7 | 4.1 | 5.0 | 4.0 | 4.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Dreadmist Belt (16702) | 3.2 |  |  | 1.1 | 4.3 | 4.3 | 4.3 | 4.0 | 4.7 | 3.6 | 3.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Wildheart Belt (16716) | 2.8 |  |  | 1.4 | 4.2 | 4.0 | 4.2 | 3.9 | 4.5 | 3.6 | 3.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Magister's Belt (16685) | 2.3 |  |  | 1.1 | 3.4 | 3.5 | 3.5 | 3.2 | 3.8 | 3.0 | 3.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Belt (16696) | 1.6 |  |  | 1.1 | 2.6 | 2.6 | 2.8 | 2.6 | 3.0 | 2.4 | 2.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (53 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mortal King Legguards (278486) | 19.2 |  |  |  | 19.2 | 19.6 | 19.8 | 15.7 | 21.6 | 16.5 | 16.9 | top, current | yes |
| 2 | Justice Legguards (280940) | 16.1 |  |  | 1.1 | 17.2 | 21.4 | 17.6 | 13.9 | 18.8 | 12.8 | 13.2 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Legguards of the Last Stand (278267) | 19.1 |  |  |  | 19.1 | 18.7 | 19.0 | 14.5 | 20.4 | 12.7 | 12.9 | top |  |
| 4 | Legplates of Predatory Instinct (278411) | 14.9 |  |  |  | 14.9 | 20.0 | 15.4 | 13.1 | 15.9 | 12.3 | 12.6 | top |  |
| 5 | Outrider's Chain Leggings (22673) | 13.9 |  |  |  | 13.9 | 19.0 | 14.6 | 10.8 | 16.9 | 10.5 | 10.8 | top |  |
| 6 | Titanic Leggings (22385) | 11.2 |  |  |  | 11.2 | 18.4 | 11.6 | 9.4 | 11.8 | 9.7 | 9.9 | top |  |
| 7 | Justice Legguards (273916) | 13.7 |  |  | 1.1 | 14.8 | 18.4 | 15.2 | 11.9 | 16.1 | 11.1 | 11.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Outrider's Plate Legguards (22651) | 14.8 |  |  |  | 14.8 | 18.1 | 14.9 | 12.6 | 15.9 | 12.0 | 12.3 | top |  |
| 9 | Talusguard Legplates (278920) | 17.0 |  |  |  | 17.0 | 16.1 | 16.9 | 12.3 | 17.9 | 12.8 | 13.1 | top |  |
| 10 | Soulforge Legguards (226988) | 15.4 |  |  | 1.1 | 16.5 | 15.6 | 16.4 | 13.1 | 17.6 | 12.7 | 12.8 | top, guide |  |
| 11 | Dusksong Dungarees (278294) | 14.1 |  |  |  | 14.1 | 15.2 | 14.8 | 11.4 | 17.4 | 11.6 | 11.9 | top |  |
| 12 | Azerothium Legplates (279265) | 15.4 |  |  |  | 15.4 | 15.7 | 15.7 | 12.8 | 17.3 | 11.8 | 12.1 | top, guide |  |
| 13 | Justice Leggings (280927) | 15.7 |  |  | 0.7 | 16.4 | 16.1 | 16.2 | 14.1 | 17.1 | 13.3 | 13.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 14 | Greatbear Legguards (278958) | 13.8 |  |  |  | 13.8 | 14.2 | 14.4 | 10.3 | 16.7 | 10.2 | 10.3 | top |  |
| 15 | Legplates of Vigilance (22328) | 13.4 |  |  |  | 13.4 | 16.1 | 13.6 | 9.4 | 15.2 | 8.4 | 8.7 | top, guide |  |
| 16 | Prestor's Stride (278553) | 11.6 |  |  |  | 11.6 | 15.9 | 12.4 | 9.3 | 14.1 | 8.8 | 9.1 | top |  |
| 17 | Nightsaber Leggings (279488) | 11.2 |  |  |  | 11.2 | 15.8 | 11.8 | 8.9 | 13.8 | 8.2 | 8.4 | top |  |
| 18 | Dreadspun Legwraps (278934) | 9.9 |  |  |  | 9.9 | 15.7 | 10.2 | 8.9 | 10.9 | 8.1 | 8.2 | top |  |
| 19 | Undertow Legplates (278932) | 15.2 |  |  |  | 15.2 | 15.7 | 15.1 | 13.2 | 15.6 | 12.8 | 13.0 | top |  |
| 20 | Overgrowth Leggings (279516) | 11.8 |  |  |  | 11.8 | 15.3 | 12.2 | 10.5 | 12.6 | 9.6 | 9.8 | top |  |
| 21 | Enriched Thorium Leggings (250596) | 14.2 |  |  |  | 14.2 | 13.5 | 14.1 | 11.0 | 15.3 | 9.8 | 9.9 | top, guide |  |
| 22 | Justice Legplates (280933) | 14.2 |  |  | 0.3 | 14.6 | 14.0 | 14.5 | 12.3 | 15.2 | 11.7 | 12.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Warmaster Legguards (12935) | 13.7 |  |  |  | 13.7 | 13.0 | 13.4 | 10.3 | 15.2 | 9.0 | 9.2 | top, guide |  |
| 24 | Outrider's Leather Pants (22740) | 12.4 |  |  |  | 12.4 | 13.6 | 12.7 | 9.8 | 15.0 | 9.1 | 9.4 | top |  |
| 25 | Justice Leggings (273908) | 13.2 |  |  | 0.7 | 13.9 | 13.7 | 13.8 | 11.9 | 14.7 | 11.3 | 11.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 26 | Magically Fortified Legguards (284261) | 13.7 |  |  |  | 13.7 | 13.1 | 13.6 | 11.0 | 14.6 | 9.8 | 10.0 | top, guide |  |
| 27 | Wildweave Pants (278389) | 8.5 |  |  |  | 8.5 | 14.6 | 9.0 | 7.8 | 9.3 | 7.1 | 7.2 | top |  |
| 30 | Deathbone Legguards (14623) | 11.9 |  |  | 1.0 | 12.8 | 11.9 | 12.9 | 9.4 | 14.3 | 8.4 | 8.6 | guide |  |
| 31 | Leggings of Ancient Council (278443) | 13.8 |  |  |  | 13.8 | 14.1 | 13.5 | 11.9 | 14.3 | 11.2 | 11.3 | top |  |
| 32 | Legplates of Valor (16732) | 12.8 |  |  | 0.5 | 13.3 | 13.2 | 13.4 | 11.0 | 14.2 | 11.3 | 11.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Legplates of the Eternal Guardian (11927) | 13.1 |  |  |  | 13.1 | 12.8 | 13.1 | 7.5 | 14.1 | 6.5 | 6.7 | guide |  |
| 34 | Wraithplate Leggings (18690) | 12.8 |  |  |  | 12.8 | 11.9 | 12.6 | 10.2 | 13.7 | 9.2 | 9.5 | guide |  |
| 35 | Enchanted Thorium Leggings (12619) | 12.5 |  |  |  | 12.5 | 11.9 | 12.4 | 9.7 | 13.6 | 8.7 | 8.8 | guide |  |
| 38 | Soulforge Legplates (226972) | 11.7 |  |  | 1.1 | 12.8 | 12.3 | 12.8 | 11.2 | 13.3 | 10.4 | 10.7 | top |  |
| 43 | Justice Legplates (273912) | 12.3 |  |  | 0.3 | 12.7 | 12.2 | 12.5 | 10.7 | 13.2 | 10.2 | 10.4 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 45 | Pristine Scorpid Leggings (252606) | 12.3 |  |  |  | 12.3 | 13.2 | 12.2 | 11.1 | 12.3 | 10.3 | 10.4 | top |  |
| 46 | Lightforge Legplates (16728) | 10.8 |  |  | 1.1 | 11.9 | 11.8 | 12.2 | 10.2 | 13.1 | 9.6 | 9.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Handcrafted Mastersmith Leggings (13498) | 11.6 |  |  |  | 11.6 | 11.1 | 11.9 | 9.7 | 12.4 | 10.3 | 10.5 | top |  |
| 53 | Blessed Plate Leggings (250591) | 10.6 |  |  | 1.2 | 11.8 | 11.4 | 11.8 | 10.3 | 12.2 | 9.6 | 9.8 | set partner |  |
| 56 | Savage Gladiator Leggings (11728) | 9.7 |  |  | 0.7 | 10.3 | 10.9 | 10.6 | 8.6 | 11.9 | 7.8 | 8.1 | set partner |  |
| 63 | Soulforge Leggings (226980) | 10.1 |  |  | 1.1 | 11.2 | 10.5 | 11.2 | 9.7 | 11.6 | 9.1 | 9.2 | set partner |  |
| 68 | Beaststalker's Pants (16678) | 8.8 |  |  | 0.5 | 9.3 | 10.3 | 9.8 | 7.5 | 11.3 | 7.0 | 7.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Krol'dok Warplate Legplates (287013) | 9.8 |  |  |  | 9.8 | 9.2 | 9.8 | 7.3 | 10.8 | 6.5 | 6.6 | guide: set not in the sim |  |
| 75 | Imperial Plate Leggings (12429) | 9.3 |  |  | 1.1 | 10.3 | 9.8 | 10.3 | 8.9 | 10.8 | 8.3 | 8.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 77 | Bloodmail Legguards (14612) | 8.6 |  |  | 0.7 | 9.3 | 9.6 | 9.6 | 7.9 | 10.7 | 7.3 | 7.5 | set partner |  |
| 89 | Shadowcraft Pants (16709) | 7.7 |  |  | 0.5 | 8.2 | 9.2 | 8.6 | 6.5 | 10.1 | 5.9 | 6.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Defias Enforcer's Legguards (276746) | 5.3 |  |  |  | 5.3 | 9.8 | 5.9 | 4.0 | 6.8 | 4.0 | 4.2 | unvalued: set not in the sim |  |
| 122 | Magister's Leggings (16687) | 4.0 |  |  | 1.1 | 5.0 | 8.2 | 5.3 | 4.7 | 5.6 | 4.4 | 4.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Kilt of Elements (16668) | 6.5 |  |  | 1.1 | 7.6 | 7.5 | 7.7 | 6.7 | 7.8 | 6.4 | 6.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Stormshroud Pants (15057) | 6.5 |  |  | 0.4 | 6.8 | 7.1 | 6.5 | 5.0 | 7.6 | 5.0 | 5.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 149 | Wildheart Kilt (16719) | 5.5 |  |  | 1.4 | 7.0 | 7.0 | 7.0 | 6.4 | 7.4 | 5.8 | 5.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Dreadmist Leggings (16699) | 4.7 |  |  | 1.1 | 5.8 | 5.8 | 5.8 | 5.3 | 6.2 | 4.8 | 4.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Skirt (16694) | 3.6 |  |  | 1.1 | 4.8 | 4.7 | 4.8 | 4.4 | 5.1 | 4.0 | 4.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (50 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 13.8 |  |  | 1.1 | 14.8 | 14.1 | 15.2 | 12.2 | 16.1 | 12.1 | 12.2 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Monolith Sabatons (278439) | 12.5 |  |  |  | 12.5 | 15.5 | 12.7 | 9.6 | 13.9 | 8.5 | 8.7 | top |  |
| 3 | Justice Sabatons (273919) | 12.2 |  |  | 1.1 | 13.2 | 12.7 | 13.5 | 10.8 | 14.4 | 10.7 | 10.8 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Boots of Emerald Lightning (278444) | 9.1 |  |  |  | 9.1 | 14.1 | 9.9 | 7.3 | 11.2 | 7.0 | 7.2 | top |  |
| 5 | Summitrider Footpads (278274) | 7.1 |  |  |  | 7.1 | 13.9 | 7.7 | 6.3 | 8.0 | 6.0 | 6.1 | top |  |
| 6 | Justice Greaves (280926) | 12.8 |  |  | 0.7 | 13.5 | 13.5 | 13.3 | 11.7 | 13.9 | 11.1 | 11.3 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Earthshaker Sabatons (278961) | 12.3 |  |  |  | 12.3 | 11.8 | 12.8 | 10.3 | 13.5 | 11.2 | 11.3 | top |  |
| 8 | Ashleaf Treads (278409) | 8.8 |  |  |  | 8.8 | 13.0 | 9.1 | 6.8 | 10.3 | 5.9 | 6.0 | top |  |
| 9 | Depleted Thorium Sabatons (279263) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | 11.1 | 13.0 | 10.1 | 10.2 | top, guide |  |
| 10 | Direclaw Greaves (278459) | 12.4 |  |  |  | 12.4 | 12.8 | 12.3 | 10.8 | 12.7 | 10.4 | 10.6 | top |  |
| 11 | Soulforge Sabatons (226991) | 10.6 |  |  | 1.1 | 11.7 | 11.1 | 11.7 | 9.8 | 12.6 | 8.9 | 9.1 | top, guide |  |
| 12 | Rootbreaker Boots (278214) | 11.2 |  |  |  | 11.2 | 11.4 | 11.3 | 9.2 | 12.4 | 8.6 | 8.8 | top |  |
| 13 | Pulsewalker Boots (278919) | 10.3 |  |  |  | 10.3 | 11.3 | 10.5 | 8.0 | 12.2 | 7.7 | 8.0 | top |  |
| 14 | Justice Treads (280932) | 11.3 |  |  | 0.3 | 11.6 | 11.2 | 11.5 | 9.8 | 12.2 | 9.3 | 9.6 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 15 | Broodweaver's Sabatons (279496) | 11.7 |  |  |  | 11.7 | 11.3 | 11.7 | 10.2 | 12.0 | 9.3 | 9.6 | top |  |
| 16 | Stillwater Striders (278930) | 9.6 |  |  |  | 9.6 | 10.8 | 9.8 | 7.5 | 11.8 | 7.0 | 7.3 | top |  |
| 17 | Justice Greaves (273911) | 10.7 |  |  | 0.7 | 11.4 | 11.4 | 11.2 | 9.8 | 11.8 | 9.4 | 9.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 18 | Defiler's Plate Greaves (20208) | 9.5 |  |  | 0.6 | 10.1 | 10.3 | 10.3 | 8.4 | 11.2 | 7.9 | 8.1 | top |  |
| 19 | Foreststalker Treads (278480) | 9.2 |  |  |  | 9.2 | 10.2 | 9.3 | 7.2 | 11.2 | 6.8 | 7.0 | top |  |
| 20 | Soulforge Warboots (226974) | 9.7 |  |  | 1.1 | 10.8 | 10.4 | 10.8 | 9.5 | 11.1 | 8.8 | 9.0 | top, guide |  |
| 21 | Warder's Sabatons (250563) | 10.2 |  |  |  | 10.2 | 9.8 | 10.1 | 7.7 | 11.0 | 6.8 | 6.8 | top, guide |  |
| 22 | Bloodmail Boots (14616) | 6.5 |  |  | 0.7 | 7.2 | 11.0 | 7.7 | 6.2 | 8.3 | 5.9 | 6.0 | top |  |
| 23 | Ribsteel Footguards (13259) | 9.8 |  |  |  | 9.8 | 9.8 | 9.9 | 8.1 | 10.8 | 7.4 | 7.6 | top |  |
| 24 | Windreaver Greaves (13967) | 6.5 |  |  |  | 6.5 | 10.8 | 7.1 | 5.0 | 8.0 | 5.0 | 5.2 | top |  |
| 25 | Boots of Valor (16734) | 9.3 |  |  | 0.5 | 9.8 | 9.6 | 9.9 | 8.1 | 10.8 | 7.4 | 7.5 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Deathbone Sabatons (14621) | 8.6 |  |  | 1.0 | 9.6 | 8.9 | 9.7 | 7.0 | 10.7 | 6.3 | 6.5 | guide |  |
| 27 | Grovewalker Treads (278211) | 6.0 |  |  |  | 6.0 | 10.6 | 6.6 | 4.8 | 7.5 | 4.6 | 4.8 | top |  |
| 28 | Grimy Metal Boots (18521) | 9.8 |  |  |  | 9.8 | 9.3 | 9.8 | 7.8 | 10.6 | 7.2 | 7.3 | top |  |
| 31 | Justice Treads (273915) | 9.4 |  |  | 0.3 | 9.8 | 9.3 | 9.7 | 8.2 | 10.2 | 7.9 | 8.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 33 | Master Cannoneer Boots (13381) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | 7.3 | 10.0 | 6.5 | 6.7 | guide |  |
| 36 | Sapphiron's Scale Boots (13070) | 8.9 |  |  |  | 8.9 | 9.0 | 9.1 | 7.4 | 9.9 | 6.9 | 7.0 | guide |  |
| 38 | Froststride Sabatons (278316) | 9.2 |  |  |  | 9.2 | 8.7 | 9.3 | 8.0 | 9.8 | 7.4 | 7.5 | top |  |
| 41 | Fallen Grove Sabatons (278253) | 9.2 |  |  |  | 9.2 | 8.7 | 9.2 | 7.8 | 9.6 | 7.3 | 7.5 | top |  |
| 43 | Lightforge Boots (16725) | 7.9 |  |  | 1.1 | 9.1 | 8.6 | 9.0 | 7.8 | 9.5 | 7.3 | 7.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Defiler's Chain Greaves (20154) | 7.4 |  |  | 0.6 | 8.0 | 8.3 | 8.3 | 6.5 | 9.4 | 6.0 | 6.2 | set partner |  |
| 47 | Savage Gladiator Greaves (11731) | 7.5 |  |  | 0.7 | 8.1 | 8.6 | 8.3 | 6.7 | 9.4 | 6.2 | 6.3 | set partner |  |
| 48 | Beaststalker's Boots (16675) | 7.3 |  |  | 0.5 | 7.8 | 8.4 | 8.1 | 6.2 | 9.3 | 5.8 | 6.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Soulforge Treads (226983) | 7.7 |  |  | 1.1 | 8.7 | 8.2 | 8.8 | 7.5 | 9.1 | 7.2 | 7.3 | set partner |  |
| 58 | Entrenching Boots (22270) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | 6.8 | 8.8 | 6.2 | 6.2 | guide |  |
| 63 | Furbolg Berserker's Boots (287033) | 8.0 |  |  |  | 8.0 | 7.7 | 8.3 | 6.6 | 8.6 | 7.6 | 7.7 | top |  |
| 64 | Shadowcraft Boots (16711) | 6.1 |  |  | 0.5 | 6.5 | 8.5 | 7.0 | 5.2 | 8.2 | 4.8 | 5.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Imperial Plate Boots (12426) | 6.8 |  |  | 1.1 | 7.8 | 7.5 | 7.8 | 6.8 | 8.2 | 6.4 | 6.5 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 77 | Blessed Plate Boots (250587) | 6.5 |  |  | 1.2 | 7.8 | 7.6 | 7.8 | 6.8 | 7.9 | 6.5 | 6.5 | set partner |  |
| 82 | Boots of Elements (16670) | 6.2 |  |  | 1.1 | 7.3 | 7.8 | 7.5 | 6.3 | 7.8 | 6.0 | 6.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Dreadmist Sandals (16704) | 4.3 |  |  | 1.1 | 5.5 | 5.4 | 5.5 | 5.0 | 5.8 | 4.5 | 4.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Wildheart Boots (16715) | 3.2 |  |  | 1.4 | 4.6 | 4.5 | 4.6 | 4.2 | 4.9 | 3.9 | 4.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Defias Enforcer's Prowlers (287021) | 4.2 |  |  |  | 4.2 | 4.1 | 4.2 | 3.6 | 4.5 | 3.1 | 3.2 | unvalued: set not in the sim |  |
| 211 | Magister's Boots (16682) | 2.9 |  |  | 1.1 | 4.0 | 4.0 | 4.0 | 3.8 | 4.2 | 3.5 | 3.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Devout Sandals (16691) | 2.5 |  |  | 1.1 | 3.5 | 3.5 | 3.6 | 3.3 | 3.9 | 3.0 | 3.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 234 | Stormcloth Boots (10039) | 3.1 |  |  |  | 3.1 | 3.1 | 3.0 | 2.8 | 3.3 | 2.4 | 2.5 | unvalued: set not in the sim |  |

## finger (42 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 4.2 |  |  |  | 4.2 | 11.0 | 5.0 | 3.5 | 5.5 | 3.5 | 3.6 | top |  |
| 2 | Gloomrunner's Ring (278426) | 4.7 |  |  |  | 4.7 | 10.8 | 5.3 | 3.8 | 6.2 | 3.6 | 3.8 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 4.0 |  |  |  | 4.0 | 9.0 | 4.4 | 3.8 | 4.4 | 3.5 | 3.5 | top |  |
| 4 | The Uncertain Circle (278945) | 6.9 |  |  |  | 6.9 | 7.8 | 7.6 | 5.3 | 9.0 | 6.0 | 6.0 | top |  |
| 5 | Signet of Darkhallow (278981) | 4.3 |  |  |  | 4.3 | 8.9 | 4.7 | 3.9 | 4.8 | 3.7 | 3.8 | top |  |
| 6 | Cutthroat's Signet (272408) | 3.9 |  |  |  | 3.9 | 8.2 | 4.5 | 3.1 | 5.2 | 3.0 | 3.0 | top, guide |  |
| 7 | Warden's Signet of Vigilance (275984) | 6.6 |  |  |  | 6.6 | 6.3 | 7.0 | 4.5 | 8.2 | 5.0 | 5.0 | top, current | yes |
| 8 | Watcher's Signet of Vigilance (275980) | 6.3 |  |  |  | 6.3 | 6.0 | 6.7 | 4.3 | 7.8 | 4.8 | 4.8 | top |  |
| 9 | Don Julio's Band (19325) | 3.9 |  |  |  | 3.9 | 7.8 | 4.0 | 3.2 | 4.5 | 3.3 | 3.4 | top, guide |  |
| 10 | Ring of Last Light (278311) | 4.2 |  |  |  | 4.2 | 7.5 | 4.3 | 3.6 | 4.8 | 3.5 | 3.6 | top |  |
| 11 | Rune Band of Wizardry (22339) | 3.5 |  |  |  | 3.5 | 7.3 | 3.8 | 3.3 | 3.8 | 3.0 | 3.0 | top, guide |  |
| 12 | Purified Loop (278927) | 6.5 |  |  |  | 6.5 | 6.7 | 6.5 | 5.2 | 7.2 | 4.2 | 4.3 | top |  |
| 13 | Ring of Root and Star (278506) | 6.0 |  |  |  | 6.0 | 5.8 | 6.3 | 4.5 | 7.2 | 5.2 | 5.2 | top |  |
| 14 | Tracker's Signet of Vigilance (275975) | 5.8 |  |  |  | 5.8 | 5.5 | 6.2 | 4.0 | 7.2 | 4.5 | 4.5 | top |  |
| 15 | Warden's Signet of Ferocity (275981) | 3.5 |  |  |  | 3.5 | 7.2 | 3.7 | 3.1 | 4.0 | 2.8 | 2.9 | top, guide |  |
| 16 | Watcher's Signet of Ferocity (275976) | 3.2 |  |  |  | 3.2 | 6.9 | 3.5 | 2.9 | 3.7 | 2.6 | 2.6 | top |  |
| 17 | Nordrassil's Ward (279518) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | 4.0 | 6.8 | 3.2 | 3.4 | top |  |
| 18 | Nighthunt Signet (278547) | 5.6 |  |  |  | 5.6 | 6.3 | 5.8 | 5.0 | 6.5 | 4.3 | 4.4 | top |  |
| 19 | Tracker's Signet of Ferocity (275972) | 2.8 |  |  |  | 2.8 | 6.4 | 3.0 | 2.5 | 3.2 | 2.2 | 2.3 | top |  |
| 20 | Basaltus' Seal (278269) | 5.8 |  |  |  | 5.8 | 5.4 | 5.8 | 4.1 | 6.4 | 4.8 | 4.8 | top |  |
| 21 | Ring of Violet Diamonds (278921) | 5.8 |  |  |  | 5.8 | 6.2 | 6.2 | 5.2 | 6.3 | 6.0 | 6.0 | top, current | yes |
| 22 | Warden's Signet of Brilliance (275982) | 5.8 |  |  |  | 5.8 | 6.3 | 5.7 | 5.1 | 6.2 | 4.7 | 4.8 | top, guide |  |
| 23 | Tarnished Elven Ring (18500) | 2.2 |  |  |  | 2.2 | 6.3 | 2.7 | 1.8 | 3.0 | 1.8 | 1.9 | top |  |
| 24 | Band of the Better Half (284716) | 5.2 |  |  |  | 5.2 | 5.3 | 5.7 | 4.5 | 6.2 | 5.5 | 5.5 | top |  |
| 25 | Initiate's Signet of Vigilance (275971) | 5.0 |  |  |  | 5.0 | 4.8 | 5.3 | 3.4 | 6.2 | 4.0 | 4.1 | top |  |
| 26 | Initiate's Signet of Ferocity (275968) | 2.5 |  |  |  | 2.5 | 6.2 | 2.8 | 2.2 | 3.0 | 2.0 | 2.1 | top |  |
| 27 | Venomvessel Ring (280015) | 2.1 |  |  |  | 2.1 | 6.0 | 2.4 | 1.9 | 2.6 | 1.8 | 1.8 | guide |  |
| 28 | Watcher's Signet of Brilliance (275977) | 5.3 |  |  |  | 5.3 | 5.7 | 5.0 | 4.6 | 5.5 | 4.2 | 4.3 | top |  |
| 29 | Blackstone Ring (17713) | 1.9 |  |  |  | 1.9 | 5.7 | 2.2 | 1.8 | 2.3 | 1.6 | 1.7 | guide |  |
| 31 | Drakeclaw Band of Eluding (10795, suffix 1769) | 4.0 |  |  |  | 4.0 | 4.4 | 4.1 | 2.3 | 5.3 | 1.7 | 1.8 | top, guide |  |
| 32 | Myrmidon's Signet (2246) | 4.3 |  |  |  | 4.3 | 4.7 | 4.4 | 3.6 | 5.2 | 3.1 | 3.2 | top |  |
| 33 | Ring of Awareness (272409) | 4.1 |  |  |  | 4.1 | 4.1 | 4.0 | 2.5 | 5.0 | 1.9 | 1.9 | top, guide |  |
| 34 | Don Mauricio's Band of Domination (22433) | 4.7 |  |  |  | 4.7 | 5.0 | 4.5 | 4.0 | 5.0 | 3.8 | 3.8 | top, guide |  |
| 36 | Ring of Feral Hunger (279512) | 4.5 |  |  |  | 4.5 | 4.8 | 4.5 | 4.2 | 4.8 | 3.6 | 3.7 | top |  |
| 38 | Ezra's Seal of Authenticity (276396) | 3.9 |  |  |  | 3.9 | 3.9 | 3.9 | 2.8 | 4.7 | 2.2 | 2.2 | guide |  |
| 39 | Band of the Steadfast Hero (22331) | 3.9 |  |  |  | 3.9 | 3.8 | 3.8 | 2.5 | 4.7 | 1.9 | 1.9 | guide |  |
| 41 | Tracker's Signet of Brilliance (275973) | 4.2 |  |  |  | 4.2 | 4.6 | 4.0 | 3.6 | 4.5 | 3.5 | 3.5 | top |  |
| 45 | Band of Flesh (13373) | 3.5 |  |  |  | 3.5 | 3.6 | 3.5 | 3.0 | 4.2 | 2.6 | 2.6 | guide |  |
| 47 | Naglering (11669) | 3.2 | 0.2 |  |  | 3.4 | 3.2 | 3.4 | 2.3 | 4.0 | 1.9 | 1.9 | guide |  |
| 60 | Ouroboros Ring (260216) | 3.3 |  |  |  | 3.3 | 3.2 | 3.3 | 2.9 | 3.6 | 2.5 | 2.6 | guide |  |
| 73 | Blood of the Martyr (17045) | 3.1 |  |  |  | 3.1 | 3.3 | 3.2 | 3.0 | 3.5 | 2.5 | 2.5 | guide |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.6 | 0.3 |  |  | 0.9 | 5.3 | 1.2 | 0.9 | 1.1 | 1.1 | 1.1 | top |  |
| 2 | Seed of Eternity (278208) | 3.8 |  |  |  | 3.8 | 3.6 | 3.8 | 2.0 | 4.8 | 1.4 | 1.4 | top |  |
| 3 | Onyxia Blood Talisman (18406) | 3.6 |  |  |  | 3.6 | 3.6 | 3.4 | 1.8 | 4.6 | 1.1 | 1.1 | top |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 3.6 |  |  |  | 3.6 | 3.5 | 3.4 | 2.0 | 4.5 | 1.3 | 1.2 | top, unvalued: unmodelled use |  |
| 5 | Smolderweb's Eye (13213) | 0.6 |  |  |  | 0.6 | 4.2 | 0.8 | 0.6 | 0.8 | 0.7 | 0.7 | top, guide |  |
| 6 | Infernal Lasso (219345) | 1.2 | 2.8 |  |  | 4.0 | 4.2 | 4.0 | 4.0 | 4.0 | 3.8 | 3.8 | top |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top, current | yes |
| 8 | Defender's Grip Stabilizer (272440) | 3.1 |  |  |  | 3.1 | 3.0 | 3.0 | 1.1 | 4.0 | 0.6 | 0.6 | top, guide |  |
| 9 | Inverted Stopwatch (278975) | 2.9 |  |  |  | 2.9 | 1.4 | 2.8 | -1.2 | 3.8 | 1.2 | 1.5 | top |  |
| 10 | The Hanging Thread (278939) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.5 | 2.1 | 2.2 | top |  |
| 11 | Rune of the Guard Captain (19120) | 0.8 |  |  |  | 0.8 | 3.4 | 0.9 | 0.7 | 0.9 | 0.8 | 0.8 | top |  |
| 12 | Blackhand's Breadth (13965) | 1.6 | 1.5 |  |  | 3.1 | 3.4 | 3.0 | 2.7 | 3.2 | 2.9 | 2.9 | top, current | yes |
| 13 | Hand of Justice (11815) | 0.3 | 2.9 |  |  | 3.2 | 3.3 | 3.2 | 3.2 | 3.2 | 3.2 | 3.2 | top |  |
| 14 | Adaptive Combat Assistant (272437) | 2.4 | 0.1 |  |  | 2.5 | 2.5 | 3.0 | 2.0 | 3.1 | 3.2 | 3.2 | top, guide |  |
| 15 | Weakness Analyzer (272438) | 2.8 | -0.3 |  |  | 2.5 | 2.8 | 2.4 | 2.3 | 2.3 | 2.0 | 2.0 | top |  |
| 16 | Briarwood Reed (12930) | 2.3 |  |  |  | 2.3 | 2.5 | 2.2 | 2.2 | 2.2 | 1.9 | 1.9 | top, guide |  |
| 17 | The Lion Horn of Stormwind (14557) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | 0.7 | 2.5 | 0.3 | 0.3 | top, guide |  |
| 18 | Jewel of the Guard Captain (270225) | 2.0 |  |  |  | 2.0 | 2.3 | 1.9 | 1.8 | 2.0 | 1.7 | 1.8 | top |  |
| 19 | Smotts' Compass (4130) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | 1.0 | 2.2 | 0.7 | 0.7 | top, guide |  |
| 20 | Mark of Tyranny (13966) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | 1.0 | 2.2 | 0.7 | 0.7 | top, guide |  |
| 21 | Frostwolf Insignia Rank 3 (17906) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | 1.0 | 2.2 | 0.7 | 0.7 | top, unvalued: unmodelled use |  |
| 22 | Frostwolf Insignia Rank 4 (17907) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | 1.0 | 2.2 | 0.7 | 0.7 | top, unvalued: unmodelled use |  |
| 23 | Frostwolf Insignia Rank 5 (17908) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | 1.0 | 2.2 | 0.7 | 0.7 | top, unvalued: unmodelled use |  |
| 24 | Arena Grand Master (19024) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | 1.0 | 2.2 | 0.7 | 0.7 | top, guide: unmodelled use |  |
| 25 | Demon's Blood (10779) | 1.8 |  |  |  | 1.8 | 1.6 | 1.7 | 1.3 | 2.2 | 0.7 | 0.7 | top |  |
| 26 | Darkmoon Card: Heroism (19287) | 0.0 | 2.1 |  |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | top |  |
| 27 | Cannonball Runner (13382) | 0.2 |  |  |  | 0.2 | 2.1 | 0.4 | 0.2 | 0.3 | 0.3 | 0.3 | top, unvalued: unmodelled use |  |
| 28 | Zarla's Snack Pouch (276744) | 1.9 |  |  |  | 1.9 | 2.0 | 1.8 | 1.8 | 1.7 | 1.5 | 1.6 | top |  |
| 29 | Shen'dralar Relic (277559) | 1.8 |  |  |  | 1.8 | 1.6 | 1.8 | 1.7 | 2.0 | 1.2 | 1.2 | top, guide |  |
| 30 | Darkmoon Card: Maelstrom (19289) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | 2.0 | top, guide |  |
| 31 | Defiler's Talisman (20072) | 1.7 |  |  |  | 1.7 | 1.6 | 1.6 | 1.4 | 1.9 | 1.2 | 1.2 | top, unvalued: unmodelled use |  |
| 32 | Relentless Raider's Seal (272060) | 1.7 |  |  |  | 1.7 | 1.6 | 1.7 | 1.6 | 1.9 | 1.1 | 1.2 | top |  |
| 35 | Mark of the Chosen (17774) | 0.0 | 1.8 |  |  | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | 1.8 | top |  |
| 36 | Defiler's Talisman (21115) | 1.4 |  |  |  | 1.4 | 1.3 | 1.4 | 1.2 | 1.6 | 1.0 | 1.0 | unvalued: unmodelled use |  |
| 38 | Force of Will (11810) | 0.9 | 0.3 |  |  | 1.2 | 1.2 | 1.2 | 0.6 | 1.5 | 0.5 | 0.5 | guide |  |
| 39 | Everlook Pathcarver (274759) | 0.2 | 1.2 |  |  | 1.5 | 1.5 | 1.5 | 1.5 | 1.4 | 1.4 | 1.4 | top |  |
| 40 | Guardian Talisman (1490) | 1.2 |  |  |  | 1.2 | 1.2 | 1.2 | 1.1 | 1.4 | 0.9 | 0.9 | guide |  |
| 41 | Ultra-Flash Shadow Reflector (18639) | 1.1 |  |  |  | 1.1 | 0.9 | 1.1 | 1.3 | 1.4 | 0.7 | 0.7 | unvalued: unmodelled use |  |
| 44 | Heart of Wyrmthalak (22321) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | top, guide |  |
| 45 | Bolt's Charged Eyeball (280032) | 0.0 | 1.3 |  |  | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | 1.3 | top |  |
| 46 | Everlook Delivery Bot (274760) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | top |  |
| 52 | Glimmering Mithril Insignia (10418) | 1.0 |  |  |  | 1.0 | 0.9 | 1.0 | 0.8 | 1.0 | 0.8 | 0.8 | unvalued: unmodelled use |  |
| 58 | Smoking Heart of the Mountain (11811) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | 0.6 | 0.6 | 0.2 | 0.3 | guide |  |
| 66 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 68 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | -0.0 | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 70 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 107 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (36 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blade of Necromancy (22332) | 10.9 |  | 3.8 |  | 14.7 | 16.1 | 14.6 | 14.3 | 14.2 | 12.9 | 12.9 | top, guide |  |
| 2 | Hand of Edward the Odd (2243) | 13.7 |  |  |  | 13.7 | 15.3 | 13.6 | 13.2 | 13.2 | 11.6 | 11.5 | top, current | yes |
| 3 | Flurry Axe (871) | 0.0 | 8.1 | 6.0 |  | 14.1 | 14.1 | 14.1 | 14.1 | 14.1 | 14.1 | 14.1 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 9.1 |  | 0.2 |  | 9.2 | 10.1 | 9.1 | 8.8 | 9.1 | 7.7 | 7.7 | top, guide |  |
| 5 | Hanzo Sword (8190) | 0.0 | 0.1 | 6.3 |  | 6.4 | 6.4 | 6.4 | 6.4 | 6.4 | 6.4 | 6.4 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 7.5 |  | -2.0 |  | 5.5 | 6.2 | 5.4 | 5.1 | 5.3 | 4.2 | 4.2 | top |  |
| 7 | Eluvi'tor (284042) | 0.0 |  | 5.2 |  | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | 5.2 | top |  |
| 8 | The Jaw Breaker (22322) | 1.8 |  | 2.7 |  | 4.5 | 4.8 | 4.3 | 4.0 | 4.6 | 4.2 | 4.2 | top |  |
| 9 | Grave Scepter (15863) | 7.0 |  | -3.4 |  | 3.6 | 4.4 | 3.5 | 3.4 | 3.4 | 2.5 | 2.5 | top, guide |  |
| 10 | Masterwork Stormhammer (12794) | 0.0 | 1.1 | 3.0 |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top |  |
| 11 | Bone Slicing Hatchet (18737) | 2.8 |  | -0.2 |  | 2.6 | 3.2 | 2.8 | 1.9 | 3.5 | 1.7 | 1.8 | top |  |
| 12 | Swiftstrike Cudgel (11964) | 1.2 |  | -0.8 |  | 0.4 | 3.5 | 0.7 | 0.1 | 0.9 | 0.2 | 0.2 | top |  |
| 13 | Soul Breaker (13408) | 0.0 | 2.0 | 1.4 |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | top |  |
| 14 | Silent Fang (13953) | 0.0 |  | 2.8 |  | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | 2.8 | top, unvalued: unmodelled chance on hit |  |
| 15 | Eventide Blade (278221) | 16.5 |  | -15.8 |  | 0.7 | 2.7 | 0.3 | -0.3 | 0.1 | -1.9 | -1.9 | top |  |
| 16 | Riftbite (278665) | 0.0 |  | 1.1 |  | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top |  |
| 17 | Amalgamation Splitter (280207) | 3.5 |  | -4.5 |  | -1.0 | -0.3 | -0.8 | -1.8 | 0.1 | -2.1 | -2.0 | top |  |
| 18 | Beastbreaker (278222) | 1.5 |  | -2.4 |  | -0.9 | -0.8 | -0.9 | -1.1 | -0.7 | -1.2 | -1.2 | top |  |
| 19 | Talon of Tor'Rel (280012) | 1.1 |  | -2.9 |  | -1.8 | -1.7 | -1.8 | -1.9 | -1.6 | -2.0 | -2.0 | top |  |
| 20 | Mirah's Song (15806) | 2.1 |  | -4.3 |  | -2.2 | -1.7 | -2.1 | -2.6 | -1.6 | -2.8 | -2.8 | top |  |
| 23 | Linken's Sword of Mastery (11902) | 0.0 | 3.5 | -6.2 |  | -2.6 | -2.6 | -2.6 | -2.6 | -2.6 | -2.6 | -2.6 | top |  |
| 26 | Iceblade Hacker (13952) | 0.0 | 19.7 | -23.1 |  | -3.4 | -3.4 | -3.4 | -3.4 | -3.4 | -3.4 | -3.4 | guide |  |
| 31 | Fist of Stone (17733) | 1.6 |  | -6.8 |  | -5.2 | -5.3 | -5.3 | -5.5 | -5.0 | -5.8 | -5.7 | unvalued: unmodelled chance on hit |  |
| 38 | Fist of Stone (17943) | 0.4 |  | -7.0 |  | -6.5 | -6.6 | -6.5 | -6.7 | -6.5 | -6.7 | -6.6 | unvalued: unmodelled chance on hit |  |
| 47 | Hammer of the Fallen Thane (227935) | 11.0 |  | -21.4 |  | -10.4 | -9.2 | -10.5 | -10.8 | -10.7 | -12.2 | -12.2 | guide: unmodelled chance on hit |  |
| 48 | Greenhammer (279261) | 3.5 |  | -16.8 |  | -13.3 | -9.3 | -12.9 | -13.9 | -12.2 | -14.1 | -14.0 | guide |  |
| 49 | Mastersmith's Hammer (18048) | 12.2 |  | -26.6 |  | -14.4 | -9.6 | -14.2 | -15.1 | -14.4 | -16.4 | -16.3 | guide |  |
| 51 | Fist of the Damned (10804) | 0.5 |  | -10.3 |  | -9.9 | -9.9 | -9.9 | -10.2 | -9.8 | -10.3 | -10.2 | unvalued: unmodelled chance on hit |  |
| 56 | Ironwood Blade (279259) | 2.8 |  | -17.1 |  | -14.3 | -10.7 | -14.1 | -14.6 | -13.8 | -14.8 | -14.7 | guide |  |
| 61 | Jang'thraze the Protector (9380) | 0.0 |  | -11.7 |  | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | unvalued: unmodelled use, chance on hit |  |
| 62 | Jang'thraze the Protector (11086) | 0.0 |  | -11.7 |  | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | -11.7 | unvalued: unmodelled use, chance on hit |  |
| 71 | Elderwild Construction Hammer (281586) | 11.4 |  | -25.8 |  | -14.3 | -13.2 | -14.4 | -14.8 | -14.5 | -16.2 | -16.2 | guide |  |
| 79 | Arbiter's Blade (11784) | 10.6 |  | -28.4 |  | -17.8 | -14.2 | -17.7 | -18.3 | -17.8 | -19.4 | -19.4 | guide |  |
| 123 | Serenity (12781) | 0.0 |  | -24.3 |  | -24.3 | -24.3 | -24.3 | -24.3 | -24.3 | -24.3 | -24.3 | unvalued: unmodelled chance on hit |  |
| 135 | Mass of McGowan (13006) | 2.1 |  | -29.4 |  | -27.3 | -27.2 | -27.3 | -27.5 | -27.1 | -27.8 | -27.8 | guide |  |
| 154 | Demonfork (12621) | 0.0 |  | -31.4 |  | -31.4 | -31.4 | -31.4 | -31.4 | -31.4 | -31.4 | -31.4 | unvalued: unmodelled chance on hit |  |

## offhand (55 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 37.0 |  |  |  | 37.0 | 37.0 | 37.2 | 30.3 | 36.9 | 32.5 | 33.1 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 35.9 |  |  |  | 35.9 | 31.9 | 35.8 | 27.9 | 36.1 | 30.0 | 30.6 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 35.4 |  |  |  | 35.4 | 31.6 | 35.2 | 27.4 | 36.0 | 28.8 | 29.4 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 35.0 |  |  |  | 35.0 | 31.6 | 34.7 | 28.2 | 34.9 | 30.4 | 31.0 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 31.6 |  |  |  | 31.6 | 27.7 | 31.4 | 25.2 | 31.1 | 28.6 | 29.2 | top, top shield, guide |  |
| 6 | Draconian Deflector (12602) | 29.6 |  |  |  | 29.6 | 26.3 | 29.5 | 22.6 | 29.9 | 24.3 | 24.8 | top, top shield, guide |  |
| 7 | Draconian Aegis of the Legion (22336) | 29.9 |  |  |  | 29.9 | 27.1 | 29.9 | 24.4 | 29.5 | 26.2 | 26.7 | top, top shield, guide |  |
| 8 | Bloodfur Bulwark (280063) | 29.8 |  |  |  | 29.8 | 27.1 | 29.7 | 22.4 | 29.4 | 24.8 | 25.2 | top, top shield, guide |  |
| 9 | Barrier Shield (18499) | 29.7 |  |  |  | 29.7 | 26.9 | 29.6 | 22.2 | 28.9 | 25.3 | 25.8 | top, top shield, guide |  |
| 10 | Intricately Runed Shield (18696) | 29.5 |  |  |  | 29.5 | 26.1 | 29.4 | 23.6 | 28.9 | 26.9 | 27.4 | top, top shield, guide |  |
| 11 | Masterwork Shield of Blocking (10271, suffix 1678) | 29.5 |  |  |  | 29.5 | 27.9 | 29.4 | 20.9 | 29.1 | 22.1 | 22.6 | top, top shield |  |
| 12 | Hyperion Shield of Blocking (10367, suffix 1678) | 29.5 |  |  |  | 29.5 | 27.9 | 29.4 | 20.9 | 29.1 | 22.1 | 22.6 | top, top shield |  |
| 12 | Hyperion Shield of Magic (10367, suffix 990400) | 27.1 |  |  |  | 27.1 | 24.5 | 26.9 | 22.1 | 26.4 | 23.9 | 24.3 | top |  |
| 13 | Exalted Shield of Blocking (14982, suffix 1678) | 29.5 |  |  |  | 29.5 | 27.9 | 29.4 | 20.9 | 29.1 | 22.1 | 22.6 | top, top shield |  |
| 13 | Exalted Shield of Magic (14982, suffix 990400) | 27.1 |  |  |  | 27.1 | 24.5 | 26.9 | 22.1 | 26.4 | 23.9 | 24.3 | top |  |
| 14 | Skullflame Shield (1168) | 27.9 | 1.3 |  |  | 29.2 | 25.9 | 29.1 | 23.9 | 28.8 | 25.8 | 26.2 | top, top shield, guide |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1678) | 29.1 |  |  |  | 29.1 | 27.6 | 29.1 | 20.6 | 28.6 | 21.8 | 22.2 | top, top shield |  |
| 16 | Darrowshire Strongguard (14002) | 28.7 |  |  |  | 28.7 | 25.4 | 28.6 | 22.5 | 28.6 | 24.2 | 24.8 | top, guide |  |
| 17 | Antique Bulwark (281637) | 27.9 |  |  |  | 27.9 | 24.9 | 27.9 | 21.6 | 28.4 | 23.0 | 23.5 | top |  |
| 18 | Plague Defiled Buckler (276456) | 28.2 |  |  |  | 28.2 | 25.4 | 28.1 | 23.0 | 27.9 | 24.6 | 25.2 | top, top shield |  |
| 19 | Raptorscale Bulwark (280014) | 28.2 |  |  |  | 28.2 | 25.2 | 28.1 | 22.6 | 27.9 | 24.4 | 25.0 | top |  |
| 20 | Avalanchion's Stony Hide (18673) | 28.1 |  |  |  | 28.1 | 24.8 | 28.1 | 22.6 | 27.9 | 25.0 | 25.6 | top |  |
| 21 | Triumphant Shield of the Monkey (15687, suffix 614) | 27.5 |  |  |  | 27.5 | 25.1 | 27.6 | 21.9 | 28.0 | 23.7 | 24.2 | top |  |
| 22 | Rattlecage Buckler (14528) | 27.9 |  |  |  | 27.9 | 24.8 | 27.9 | 22.7 | 27.7 | 24.4 | 24.9 | top, top shield |  |
| 23 | Sacred Protector (16998) | 27.9 |  |  |  | 27.9 | 24.6 | 27.9 | 22.4 | 27.8 | 24.3 | 24.8 | top, guide |  |
| 24 | Dreadguard's Protector (18756) | 27.8 |  |  |  | 27.8 | 24.9 | 27.7 | 22.5 | 27.4 | 24.4 | 24.9 | top |  |
| 25 | Demon Guard of Blocking (10366, suffix 1675) | 27.6 |  |  |  | 27.6 | 25.9 | 27.6 | 20.1 | 27.1 | 21.4 | 21.9 | top |  |
| 29 | Argent Defender (13243) | 27.4 |  |  |  | 27.4 | 24.1 | 27.3 | 21.9 | 27.1 | 23.9 | 24.4 | guide |  |
| 30 | Observer's Shield (18485) | 26.8 |  |  |  | 26.8 | 27.4 | 27.1 | 21.6 | 26.9 | 23.7 | 24.2 | top, top shield, guide |  |
| 31 | Heroic Guard of Blocking (15887, suffix 1675) | 27.3 |  |  |  | 27.3 | 25.6 | 27.2 | 19.9 | 26.9 | 21.2 | 21.6 | top |  |
| 33 | Petrified Bark Shield (18352) | 27.2 |  |  |  | 27.2 | 23.8 | 27.1 | 21.6 | 26.4 | 25.1 | 25.6 | top, top shield |  |
| 34 | Rhombeard Protector (13205) | 27.1 |  |  |  | 27.1 | 24.3 | 27.1 | 22.1 | 26.7 | 23.9 | 24.4 | top |  |
| 37 | Garrett Family Crest (13083) | 26.6 |  |  |  | 26.6 | 23.8 | 26.6 | 21.2 | 26.5 | 23.4 | 23.9 | guide |  |
| 48 | Blackskull Shield (1169) | 25.5 |  |  |  | 25.5 | 22.7 | 25.9 | 20.4 | 25.8 | 23.1 | 23.6 | guide |  |
| 92 | Therazane's Touch (19315) | 4.4 |  |  |  | 4.4 | 5.0 | 4.3 | 4.2 | 4.2 | 3.7 | 3.7 | top held |  |
| 93 | Skull of Burning Shadows (13524) | 1.1 |  |  |  | 1.1 | 4.6 | 1.3 | 1.1 | 1.4 | 0.9 | 0.9 | top held |  |
| 94 | Ancient Cornerstone Grimoire (17067) | 4.2 |  |  |  | 4.2 | 4.5 | 4.3 | 4.0 | 4.5 | 3.5 | 3.5 | top held, unvalued: unmodelled use |  |
| 95 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 3.4 |  |  |  | 3.4 | 3.8 | 3.5 | 2.6 | 4.3 | 2.3 | 2.4 | top held |  |
| 96 | Master's Rod of the Monkey (15942, suffix 614) | 3.4 |  |  |  | 3.4 | 3.8 | 3.5 | 2.6 | 4.3 | 2.3 | 2.4 | top held |  |
| 97 | Eternal Rod of the Monkey (15989, suffix 614) | 3.4 |  |  |  | 3.4 | 3.8 | 3.5 | 2.6 | 4.3 | 2.3 | 2.4 | top held |  |
| 98 | Despair's End (278405) | 3.7 |  |  |  | 3.7 | 3.8 | 3.8 | 3.4 | 4.1 | 2.9 | 2.9 | top held |  |
| 99 | Tome of the Lost (22253) | 3.8 |  |  |  | 3.8 | 4.1 | 3.8 | 3.6 | 4.0 | 3.1 | 3.1 | top held |  |
| 100 | Tome of the Darkspear Prophecy (272087) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | 3.2 | 4.0 | 2.7 | 2.8 | top held |  |
| 102 | Bonecaster's Star of the Monkey (15986, suffix 611) | 3.0 |  |  |  | 3.0 | 3.5 | 3.2 | 2.4 | 4.0 | 2.1 | 2.1 | top held |  |
| 103 | Astral Orb of the Monkey (15987, suffix 611) | 3.0 |  |  |  | 3.0 | 3.5 | 3.2 | 2.4 | 4.0 | 2.1 | 2.1 | top held |  |
| 105 | Scepter of Interminable Focus (22329) | 1.8 |  |  |  | 1.8 | 3.9 | 1.9 | 1.4 | 2.1 | 1.6 | 1.7 | top held |  |
| 107 | Brightly Glowing Stone (18523) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | 3.1 | 3.8 | 2.6 | 2.7 | top held |  |
| 108 | Faintly Glowing Orb (279912) | 3.5 |  |  |  | 3.5 | 3.6 | 3.5 | 3.1 | 3.7 | 2.7 | 2.7 | top held |  |
| 109 | Spirit of Aquementas (11904) | 3.2 |  |  |  | 3.2 | 3.6 | 3.1 | 3.0 | 3.0 | 2.7 | 2.7 | top held |  |
| 110 | Lei of the Lifegiver (19312) | 3.4 |  |  |  | 3.4 | 3.4 | 3.3 | 3.0 | 3.5 | 2.6 | 2.6 | top held |  |
| 117 | Obsidian Bauble (18316) | 3.0 |  |  |  | 3.0 | 3.4 | 3.0 | 2.8 | 3.1 | 2.6 | 2.6 | top held |  |
| 133 | Furbolg Medicine Pouch (16768) | 1.4 |  |  |  | 1.4 | 1.3 | 1.4 | 1.2 | 1.6 | 1.0 | 1.0 | unvalued: unmodelled use |  |
| 137 | Book of the Dead (13353) | 1.1 |  |  |  | 1.1 | 0.9 | 1.1 | 0.9 | 1.4 | 0.8 | 0.8 | unvalued: unmodelled use |  |
| 143 | Testament of Hope (13315) | 0.9 |  |  |  | 0.9 | 1.1 | 0.9 | 0.9 | 0.8 | 0.8 | 0.8 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -2.5 |  |  |  | -2.5 | -3.2 | -2.7 | -1.8 | -3.4 | -1.6 | -1.8 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 2.1 |  |  |  | 2.1 | 1.6 | 2.1 | 1.5 | 1.9 | 3.3 | 3.3 | top, guide | yes |
| 2 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 9 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Libram of the Wild Sky (278278) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |

