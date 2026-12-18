# Shortlist: paladin_protection_max_threat

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5315102944e82d95ecd7`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 346.0 (below 440 Defense), miss+dodge+parry+block 41.9% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 349.0 (below 440 Defense), miss+dodge+parry+block 42.9% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 4.3259, Dodge 3.5817, Parry 3.3644, Crit 3.1868, MeleeHaste 3.0096, Block 2.2404
- below 8% hit: Hit 8.3095, Expertise 4.1653, Crit 3.6374, Parry 3.5716, Dodge 3.4943, Block 2.8550
- above 8% hit: Expertise 5.1235, Dodge 3.4137, Parry 3.0526, MeleeHaste 2.9872, Crit 2.8368, Block 2.2553
- below 440 Defense: Expertise 3.3907, Crit 2.3580, Parry 2.2510, Dodge 1.9954, SpellHaste -0.9802, Hit 0.9338
- above 440 Defense: Expertise 5.4220, Dodge 4.5274, Parry 4.1971, Crit 3.4397, MeleeHaste 3.0107, Block 2.2332
- below uncrushable: Expertise 5.6621, Crit 2.7266, Parry 1.4934, Dodge 1.2756, MeleeHaste 1.2572, Hit 1.2089
- above uncrushable: Expertise 5.6626, Crit 2.8080, Parry 1.4913, MeleeHaste 1.4909, Dodge 1.2735, Hit 1.2704

## head (46 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 27.6 |  |  |  | 27.6 | 42.6 | 28.6 | 24.6 | 27.9 | 23.5 | 23.9 | top, current | yes |
| 2 | Justice Greathelm (280937) | 36.1 |  |  | 2.1 | 38.2 | 38.1 | 38.2 | 28.6 | 40.5 | 25.0 | 25.5 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Helm of the Unbreakable (278315) | 34.6 |  |  |  | 34.6 | 32.8 | 35.6 | 26.9 | 38.7 | 28.1 | 28.5 | top |  |
| 4 | Lionheart Helm (12640) | 23.2 |  |  |  | 23.2 | 37.9 | 23.7 | 19.0 | 24.6 | 20.0 | 20.5 | top, guide |  |
| 5 | Vanguard Greathelm (279490) | 35.6 |  |  |  | 35.6 | 34.5 | 35.4 | 29.2 | 37.8 | 26.0 | 26.4 | top |  |
| 6 | Crown of the Crescent Hunt (278302) | 24.6 |  |  |  | 24.6 | 36.2 | 26.5 | 19.6 | 30.5 | 18.5 | 19.2 | top |  |
| 7 | Helm of the Empty Vessel (278432) | 31.8 |  |  |  | 31.8 | 30.8 | 32.9 | 27.3 | 34.4 | 28.1 | 28.5 | top |  |
| 8 | Judgement Crown (16955) | 33.1 |  |  |  | 33.1 | 32.6 | 33.2 | 29.6 | 34.3 | 26.7 | 27.0 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 9 | Starsong Circlet (278457) | 20.2 |  |  |  | 20.2 | 33.8 | 21.2 | 17.8 | 22.1 | 16.9 | 17.2 | top |  |
| 10 | Thaloruun, Crown of the Wild King (278488) | 27.6 |  |  |  | 27.6 | 30.3 | 28.6 | 22.4 | 32.7 | 23.7 | 24.2 | top |  |
| 11 | Greathelm of the Colossus (278258) | 25.7 |  |  |  | 25.7 | 32.1 | 26.2 | 22.1 | 27.3 | 20.8 | 21.2 | top |  |
| 12 | Helm of the Executioner (22411) | 21.7 |  |  |  | 21.7 | 31.4 | 22.4 | 18.4 | 23.4 | 17.5 | 18.0 | top, guide |  |
| 13 | Soulforge Faceguard (226989) | 27.0 |  |  | 2.2 | 29.2 | 27.7 | 29.2 | 24.4 | 31.4 | 22.1 | 22.4 | top, guide |  |
| 14 | Mask of Festering Madness (278237) | 20.1 |  |  |  | 20.1 | 31.1 | 21.6 | 16.3 | 25.1 | 14.9 | 15.4 | top |  |
| 15 | Justice Crown (280930) | 28.2 |  |  | 1.4 | 29.6 | 29.1 | 29.8 | 26.2 | 30.6 | 24.2 | 24.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 16 | Helm of the Murkwatch (278417) | 21.8 |  |  |  | 21.8 | 30.2 | 22.6 | 19.3 | 23.4 | 17.8 | 18.1 | top |  |
| 17 | Enriched Thorium Helm (250597) | 28.3 |  |  |  | 28.3 | 27.5 | 28.1 | 22.5 | 30.0 | 20.0 | 20.4 | top, guide |  |
| 18 | Soulforge Greathelm (226976) | 26.3 |  |  | 2.2 | 28.5 | 28.2 | 28.3 | 24.7 | 29.8 | 23.5 | 23.9 | top |  |
| 19 | Roostkeeper's Visage (278273) | 25.2 |  |  |  | 25.2 | 24.6 | 25.7 | 18.9 | 29.3 | 18.2 | 18.5 | top |  |
| 20 | Mask of the Unforgiven (13404) | 14.6 |  |  |  | 14.6 | 29.0 | 15.3 | 10.7 | 17.1 | 10.5 | 10.8 | top |  |
| 21 | Outlaw's Collar (279253) | 23.8 |  |  |  | 23.8 | 25.7 | 23.9 | 18.8 | 28.4 | 17.6 | 18.2 | top |  |
| 22 | Mask of the Dreadmother (278936) | 23.5 |  |  |  | 23.5 | 24.5 | 23.8 | 17.3 | 28.2 | 14.7 | 15.1 | top |  |
| 23 | Crown of Vigilance (278451) | 26.4 |  |  |  | 26.4 | 25.4 | 26.3 | 22.3 | 27.9 | 21.2 | 21.7 | top |  |
| 24 | Helm of Valor (16731) | 24.0 |  |  | 1.0 | 25.1 | 24.7 | 25.3 | 21.0 | 27.6 | 19.4 | 19.9 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Crown of the Blackmaw (278960) | 25.6 |  |  |  | 25.6 | 24.8 | 25.2 | 21.4 | 27.0 | 20.3 | 20.8 | top |  |
| 26 | Enchanted Thorium Helm (12620) | 24.4 |  |  |  | 24.4 | 23.0 | 24.3 | 18.5 | 26.9 | 16.4 | 16.7 | top, guide |  |
| 28 | Soulforge Crown (226981) | 22.9 |  |  | 2.2 | 25.1 | 24.3 | 24.9 | 21.4 | 26.2 | 20.6 | 21.0 | top |  |
| 29 | Justice Headpiece (280936) | 24.4 |  |  | 0.7 | 25.1 | 23.7 | 25.2 | 21.6 | 26.2 | 20.0 | 20.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 31 | The Black Helm (276071) | 23.5 |  |  |  | 23.5 | 22.2 | 23.4 | 18.0 | 25.9 | 16.0 | 16.3 | guide |  |
| 32 | Lightforge Helm (16727) | 21.1 |  |  | 2.3 | 23.4 | 22.7 | 23.8 | 20.0 | 25.6 | 18.7 | 19.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Grand Crusader's Helm (18718) | 24.2 |  |  |  | 24.2 | 23.5 | 24.1 | 21.3 | 25.2 | 19.1 | 19.4 | top, guide |  |
| 37 | Hyperion Helm of the Defender (10388, suffix 990598) | 23.0 |  |  |  | 23.0 | 21.8 | 22.8 | 17.6 | 24.9 | 15.7 | 16.0 | guide |  |
| 45 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 21.2 |  |  |  | 21.2 | 19.3 | 21.1 | 15.6 | 23.2 | 13.7 | 14.1 | guide |  |
| 46 | Beaststalker's Cap (16677) | 18.4 |  |  | 0.9 | 19.4 | 20.4 | 20.2 | 15.7 | 23.2 | 14.5 | 14.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Blessed Plate Helm (250593) | 20.6 |  |  | 2.5 | 23.0 | 23.0 | 22.9 | 20.6 | 23.1 | 19.2 | 19.4 | top |  |
| 52 | Savage Gladiator Helm (11729) | 18.3 |  |  | 1.3 | 19.6 | 20.0 | 19.9 | 16.4 | 22.4 | 14.9 | 15.2 | set partner |  |
| 64 | Shadowcraft Cap (16707) | 16.0 |  |  | 0.9 | 17.0 | 18.5 | 17.6 | 13.8 | 20.6 | 12.5 | 12.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Imperial Plate Helm (12427) | 17.2 |  |  | 2.1 | 19.3 | 18.4 | 19.2 | 16.7 | 20.1 | 15.6 | 15.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 97 | Coif of Elements (16667) | 14.5 |  |  | 2.2 | 16.7 | 16.4 | 16.9 | 15.1 | 17.7 | 13.9 | 14.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defias Enforcer's Mask (287019) | 14.3 |  |  |  | 14.3 | 13.9 | 15.0 | 12.0 | 16.4 | 13.2 | 13.3 | unvalued: set not in the sim |  |
| 140 | Dreadmist Mask (16698) | 9.8 |  |  | 2.2 | 12.0 | 12.0 | 12.2 | 11.2 | 12.9 | 10.0 | 10.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Wildheart Cowl (16720) | 8.0 |  |  | 2.8 | 10.8 | 10.6 | 11.0 | 10.0 | 11.6 | 9.2 | 9.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Magister's Crown (16686) | 7.4 |  |  | 2.2 | 9.6 | 9.6 | 9.9 | 9.1 | 10.5 | 8.2 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Devout Crown (16693) | 7.1 |  |  | 2.2 | 9.3 | 9.1 | 9.5 | 8.6 | 10.3 | 7.8 | 7.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 227 | Twilight Cultist Cowl (20408) | 1.4 |  |  |  | 1.4 | 1.2 | 1.4 | 1.1 | 1.4 | 1.1 | 1.1 | unvalued: set not in the sim |  |
| 229 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (38 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 8.6 |  |  |  | 8.6 | 21.3 | 9.9 | 7.0 | 11.4 | 6.8 | 7.0 | top |  |
| 2 | Locket of Forbidden Love (279498) | 15.2 |  |  |  | 15.2 | 16.5 | 15.8 | 11.7 | 18.4 | 13.9 | 14.2 | top | yes |
| 3 | King's Covenant (278495) | 9.3 |  |  |  | 9.3 | 18.3 | 9.9 | 8.9 | 9.5 | 8.2 | 8.3 | top |  |
| 4 | Skywarden Pendant (278298) | 8.5 |  |  |  | 8.5 | 17.3 | 9.4 | 6.7 | 11.1 | 6.6 | 6.9 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 8.7 |  |  |  | 8.7 | 17.1 | 9.2 | 6.9 | 10.7 | 7.1 | 7.3 | top |  |
| 6 | Horn of Ve'han (275736) | 6.5 |  |  |  | 6.5 | 15.8 | 7.2 | 4.5 | 8.2 | 4.0 | 4.1 | top, guide |  |
| 7 | Great Bear's Mark (278323) | 12.9 |  |  |  | 12.9 | 12.7 | 13.6 | 9.7 | 15.5 | 10.7 | 10.8 | top, current |  |
| 8 | Gorget of Remorse (278475) | 11.6 |  |  |  | 11.6 | 15.3 | 12.7 | 9.9 | 13.8 | 11.7 | 11.8 | top |  |
| 9 | Oath of Elune (278538) | 12.1 |  |  |  | 12.1 | 11.9 | 11.9 | 8.3 | 14.7 | 6.2 | 6.3 | top |  |
| 10 | Amulet of the Darkmoon (19491) | 10.4 |  |  |  | 10.4 | 12.5 | 11.0 | 8.3 | 13.5 | 7.4 | 7.7 | top |  |
| 11 | Nacreous Shell Necklace (22403) | 5.6 |  |  |  | 5.6 | 13.1 | 6.2 | 5.3 | 6.4 | 4.9 | 5.0 | top, guide |  |
| 12 | Pendant of Celerity (22340) | 4.3 |  |  |  | 4.3 | 12.6 | 5.2 | 3.3 | 6.0 | 3.4 | 3.6 | top |  |
| 13 | Star of Mystaria (12103) | 3.2 |  |  |  | 3.2 | 12.6 | 4.0 | 2.9 | 4.2 | 3.0 | 3.1 | top |  |
| 14 | Shockseed Amulet (278546) | 11.5 |  |  |  | 11.5 | 12.3 | 11.0 | 9.6 | 12.3 | 9.2 | 9.4 | top |  |
| 15 | Talisman of Evasion (13177) | 9.1 |  |  |  | 9.1 | 9.7 | 9.1 | 4.9 | 11.9 | 3.6 | 3.6 | top, guide |  |
| 16 | Beads of Ogre Might (22150) | 4.3 |  |  |  | 4.3 | 11.8 | 4.9 | 3.9 | 5.1 | 3.7 | 3.8 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 4.7 |  |  |  | 4.7 | 11.7 | 5.2 | 4.1 | 5.7 | 3.8 | 3.9 | top |  |
| 18 | Whisperchain Amulet (278453) | 10.3 |  |  |  | 10.3 | 10.7 | 9.9 | 9.1 | 11.4 | 8.0 | 8.1 | top |  |
| 19 | Evil Eye Pendant (18381) | 8.3 |  |  |  | 8.3 | 9.7 | 8.7 | 4.8 | 11.2 | 3.9 | 4.1 | top |  |
| 20 | Orb of the Darkmoon (19426) | 9.8 |  |  |  | 9.8 | 10.4 | 9.6 | 9.1 | 10.0 | 7.8 | 7.8 | top, guide |  |
| 21 | Sentimental Locket (276740) | 3.0 |  |  |  | 3.0 | 10.3 | 3.5 | 3.1 | 3.7 | 2.6 | 2.7 | top |  |
| 22 | Scout's Medallion (19534) | 7.7 |  |  |  | 7.7 | 9.1 | 8.2 | 6.0 | 10.1 | 5.3 | 5.5 | top |  |
| 23 | Artifact Seeker's Pendant (277202) | 7.8 |  |  |  | 7.8 | 8.6 | 8.0 | 6.5 | 9.6 | 5.6 | 5.8 | top |  |
| 24 | Verek's Collar (11755) | 7.8 |  |  |  | 7.8 | 7.7 | 7.6 | 5.0 | 9.6 | 3.7 | 3.7 | top, guide |  |
| 25 | Riptide Pendant (278933) | 8.4 |  |  |  | 8.4 | 9.1 | 8.0 | 7.1 | 9.2 | 6.8 | 6.9 | top |  |
| 26 | Prismatic Pendant of Eluding (12048, suffix 1773) | 6.5 |  |  |  | 6.5 | 7.4 | 6.7 | 4.1 | 8.7 | 3.3 | 3.4 | top |  |
| 27 | Eskhandar's Collar (18205) | 7.8 |  |  |  | 7.8 | 8.3 | 7.4 | 6.4 | 8.6 | 6.1 | 6.2 | top |  |
| 28 | Medallion of Grand Marshal Morris (13091) | 6.8 |  |  |  | 6.8 | 6.5 | 6.7 | 3.4 | 8.5 | 2.2 | 2.3 | guide |  |
| 29 | Woven Ivy Necklace (19159) | 6.6 |  |  |  | 6.6 | 7.5 | 6.9 | 5.4 | 8.3 | 4.7 | 4.8 | top |  |
| 34 | Emberfury Talisman (12929) | 7.3 |  |  |  | 7.3 | 7.8 | 6.8 | 6.0 | 7.8 | 5.8 | 5.9 | top |  |
| 35 | Umbrinoth's Heart (278913) | 7.2 |  |  |  | 7.2 | 7.5 | 7.2 | 6.7 | 7.8 | 5.7 | 5.7 | top |  |
| 46 | Lady Maye's Pendant (14558) | 5.9 |  |  |  | 5.9 | 6.1 | 6.1 | 5.6 | 6.7 | 4.8 | 4.8 | top |  |
| 47 | Museum Keeper's Chain (281636) | 6.0 |  |  |  | 6.0 | 6.3 | 6.1 | 5.6 | 6.6 | 4.8 | 4.8 | top |  |
| 49 | Archlight Talisman (15856) | 5.8 |  |  |  | 5.8 | 6.1 | 5.8 | 5.4 | 6.2 | 4.7 | 4.7 | guide |  |
| 51 | Beads of Ogre Mojo (22149) | 5.8 |  |  |  | 5.8 | 6.1 | 5.9 | 5.5 | 6.2 | 4.7 | 4.7 | guide |  |
| 83 | Drakefire Amulet (16309) | 2.8 |  |  |  | 2.8 | 2.6 | 2.8 | 2.4 | 3.3 | 2.0 | 2.0 | guide |  |
| 84 | Lei of Lilies (1315) | 2.8 |  |  |  | 2.8 | 2.6 | 2.8 | 2.4 | 3.3 | 2.0 | 2.0 | unvalued: unmodelled use |  |
| 90 | Lady Alizabeth's Pendant (13002) | 2.2 |  |  |  | 2.2 | 2.1 | 2.2 | 1.9 | 2.6 | 1.6 | 1.6 | guide |  |

## shoulder (46 of 2199 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thundercrest Pauldrons (278297) | 33.3 |  |  |  | 33.3 | 33.2 | 34.5 | 25.7 | 38.1 | 26.2 | 26.6 | top, current | yes |
| 2 | Justice Spaulders (280929) | 23.8 |  |  | 1.4 | 25.2 | 32.5 | 25.9 | 22.1 | 26.3 | 21.0 | 21.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 3 | Justice Pauldrons (280942) | 27.3 |  |  | 2.1 | 29.5 | 27.7 | 29.5 | 23.8 | 31.1 | 23.2 | 23.6 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Defiler's Plate Spaulders (20212) | 25.7 |  |  | 1.2 | 26.8 | 27.5 | 27.4 | 22.3 | 30.1 | 20.7 | 21.3 | top |  |
| 5 | Pauldrons of Zin-Azshari (278526) | 28.2 |  |  |  | 28.2 | 27.6 | 29.1 | 24.3 | 30.0 | 25.0 | 25.4 | top |  |
| 6 | Deepburn Mantle (278946) | 17.5 |  |  |  | 17.5 | 29.5 | 17.9 | 15.5 | 18.5 | 14.8 | 15.1 | top |  |
| 7 | Auroral Epaulets (278607) | 13.2 |  |  |  | 13.2 | 29.1 | 14.4 | 12.2 | 13.9 | 11.8 | 12.0 | top |  |
| 8 | Drake Root Pauldrons (278394) | 25.6 |  |  |  | 25.6 | 26.1 | 26.1 | 21.1 | 28.6 | 19.7 | 20.2 | top |  |
| 9 | Justice Spaulders (273910) | 20.3 |  |  | 1.4 | 21.8 | 27.7 | 22.3 | 19.1 | 22.7 | 18.1 | 18.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Spaulders of the King's Hunt (278410) | 18.7 |  |  |  | 18.7 | 27.5 | 20.1 | 15.1 | 22.6 | 14.3 | 14.8 | top |  |
| 11 | Defiler's Lamellar Spaulders (20184) | 24.2 |  |  |  | 24.2 | 24.9 | 24.9 | 19.9 | 27.4 | 18.6 | 19.1 | top |  |
| 12 | Justice Pauldrons (273918) | 23.8 |  |  | 2.1 | 25.9 | 24.4 | 25.9 | 21.1 | 27.3 | 20.6 | 21.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 13 | Pauldrons of the Hollow God (278431) | 16.7 |  |  |  | 16.7 | 27.3 | 17.7 | 14.8 | 17.9 | 14.1 | 14.4 | top |  |
| 14 | Soulforge Pauldrons (226987) | 23.3 |  |  | 2.2 | 25.5 | 24.8 | 25.5 | 19.3 | 27.1 | 17.3 | 17.6 | top, guide |  |
| 15 | Darkspear Mantle (272107) | 25.6 |  |  |  | 25.6 | 24.8 | 25.1 | 21.4 | 26.7 | 20.2 | 20.6 | top |  |
| 16 | Darkspear Epaulets (272106) | 22.1 |  |  |  | 22.1 | 24.4 | 22.7 | 17.2 | 26.5 | 16.5 | 17.1 | top |  |
| 17 | Stockade Pauldrons (14552) | 24.3 |  |  |  | 24.3 | 23.2 | 24.1 | 18.3 | 26.4 | 16.1 | 16.4 | top, guide |  |
| 18 | Mantle of Desire (278968) | 24.8 |  |  |  | 24.8 | 23.0 | 24.9 | 17.0 | 26.4 | 19.2 | 19.8 | top |  |
| 19 | Lightforge Spaulders (16729) | 18.1 |  |  | 2.3 | 20.4 | 26.4 | 21.2 | 17.5 | 22.4 | 16.8 | 17.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Soulforge Spaulders (226969) | 22.1 |  |  | 2.2 | 24.3 | 23.3 | 25.2 | 20.9 | 26.1 | 22.2 | 22.4 | top, guide |  |
| 21 | Darkspear Spaulders (272108) | 24.4 |  |  |  | 24.4 | 23.5 | 24.0 | 20.3 | 26.0 | 19.2 | 19.6 | top |  |
| 22 | Justice Epaulets (280935) | 24.0 |  |  | 0.7 | 24.6 | 23.8 | 24.3 | 20.7 | 25.7 | 19.8 | 20.3 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Spaulders of Valor (16733) | 21.4 |  |  | 1.0 | 22.4 | 22.2 | 22.6 | 17.8 | 25.0 | 16.3 | 16.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Mantle of the Greatstag (278212) | 20.3 |  |  |  | 20.3 | 20.9 | 20.6 | 14.4 | 24.5 | 12.0 | 12.3 | top |  |
| 25 | Patient Terror Pauldrons (278425) | 22.8 |  |  |  | 22.8 | 21.9 | 22.5 | 19.0 | 24.1 | 18.2 | 18.6 | top |  |
| 26 | Skyhowl Spaulder (278959) | 16.3 |  |  |  | 16.3 | 24.0 | 16.9 | 14.2 | 16.9 | 14.0 | 14.2 | top |  |
| 28 | Defiler's Chain Pauldrons (20158) | 18.2 |  |  | 1.2 | 19.3 | 20.3 | 20.2 | 15.8 | 23.1 | 14.6 | 15.0 | top |  |
| 31 | Ebonsteel Spaulders (12557) | 20.4 |  |  |  | 20.4 | 20.0 | 20.6 | 16.7 | 22.3 | 15.7 | 16.1 | guide |  |
| 33 | Justice Epaulets (273914) | 20.1 |  |  | 0.7 | 20.8 | 20.1 | 20.5 | 17.4 | 21.7 | 16.8 | 17.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 36 | Warder's Pauldrons (250578) | 19.3 |  |  |  | 19.3 | 18.4 | 19.2 | 14.0 | 21.2 | 12.3 | 12.5 | guide |  |
| 37 | Bile-etched Spaulders (18384) | 19.0 |  |  |  | 19.0 | 18.0 | 19.0 | 14.5 | 20.7 | 13.1 | 13.4 | guide |  |
| 40 | Savage Gladiator Shoulders (277117) | 12.6 |  |  | 1.3 | 13.9 | 20.6 | 14.4 | 12.1 | 15.1 | 11.5 | 11.7 | set partner |  |
| 43 | Slamshot Shoulders (13166) | 17.7 |  |  |  | 17.7 | 20.2 | 17.9 | 14.9 | 18.9 | 13.9 | 14.2 | guide |  |
| 50 | Soulforge Epaulets (226979) | 16.4 |  |  | 2.2 | 18.5 | 17.4 | 18.6 | 16.0 | 19.2 | 15.2 | 15.5 | set partner |  |
| 62 | Blessed Plate Pauldrons (250586) | 15.3 |  |  | 2.5 | 17.8 | 17.5 | 17.7 | 15.8 | 17.9 | 14.8 | 15.0 | set partner |  |
| 67 | Beaststalker's Mantle (16679) | 14.1 |  |  | 0.9 | 15.0 | 15.2 | 15.4 | 12.3 | 17.3 | 11.4 | 11.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Shadowcraft Spaulders (16708) | 12.7 |  |  | 0.9 | 13.6 | 16.9 | 14.4 | 10.8 | 17.0 | 10.0 | 10.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Imperial Plate Shoulders (12428) | 13.0 |  |  | 2.1 | 15.1 | 14.4 | 15.1 | 13.1 | 15.6 | 12.4 | 12.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 91 | Stormshroud Shoulders (15058) | 12.9 |  |  | 0.8 | 13.6 | 13.5 | 13.1 | 10.2 | 15.4 | 9.4 | 9.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 113 | Pauldrons of Elements (16669) | 10.3 |  |  | 2.2 | 12.5 | 11.8 | 12.7 | 10.8 | 13.6 | 10.3 | 10.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Dreadmist Mantle (16701) | 8.5 |  |  | 2.2 | 10.7 | 10.7 | 10.8 | 9.9 | 11.5 | 8.9 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Wildheart Spaulders (16718) | 7.2 |  |  | 2.8 | 10.0 | 9.8 | 10.1 | 9.2 | 10.6 | 8.5 | 8.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Defias Enforcer's Shoulderpads (276741) | 9.3 |  |  |  | 9.3 | 9.4 | 9.1 | 7.9 | 10.1 | 7.2 | 7.4 | unvalued: set not in the sim |  |
| 180 | Magister's Mantle (16689) | 5.3 |  |  | 2.2 | 7.5 | 7.5 | 7.7 | 7.1 | 8.1 | 6.6 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 198 | Devout Mantle (16695) | 3.5 |  |  | 2.2 | 5.7 | 5.6 | 6.0 | 5.5 | 6.3 | 5.1 | 5.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Mantle (20406) | 1.3 |  |  |  | 1.3 | 1.1 | 1.3 | 1.0 | 1.3 | 1.0 | 1.0 | unvalued: set not in the sim |  |

## back (30 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 11.1 |  |  |  | 11.1 | 22.1 | 12.4 | 8.8 | 14.5 | 8.4 | 8.7 | top |  |
| 2 | Astral Veil (278539) | 10.7 |  |  |  | 10.7 | 19.1 | 11.4 | 9.9 | 11.6 | 9.1 | 9.2 | top, current | yes |
| 3 | Cloak of the Verdant Conclave (278446) | 15.6 |  |  |  | 15.6 | 15.3 | 16.8 | 11.3 | 18.9 | 13.8 | 13.9 | top |  |
| 4 | Cloak of the Unerring (278412) | 10.1 |  |  |  | 10.1 | 18.2 | 10.9 | 8.7 | 12.1 | 8.0 | 8.3 | top |  |
| 5 | Regent's Veil (278550) | 10.9 |  |  |  | 10.9 | 17.9 | 11.4 | 8.5 | 12.9 | 7.5 | 7.6 | top |  |
| 6 | Decayer's Drape (278270) | 9.3 |  |  |  | 9.3 | 17.1 | 9.8 | 8.0 | 10.2 | 7.9 | 8.0 | top |  |
| 7 | Eskhandar's Pelt (18204) | 9.0 |  |  |  | 9.0 | 16.6 | 9.2 | 7.4 | 10.2 | 7.5 | 7.7 | top |  |
| 8 | Shifting Cloak (18511) | 12.4 |  |  |  | 12.4 | 13.8 | 12.8 | 8.8 | 16.0 | 7.4 | 7.7 | top, guide |  |
| 9 | Arcanoweave Cloak (272411) | 6.8 |  |  |  | 6.8 | 14.6 | 7.4 | 6.4 | 7.2 | 6.1 | 6.2 | top, guide |  |
| 10 | Stalwart Cloak (272415) | 7.5 |  |  |  | 7.5 | 14.3 | 8.1 | 6.4 | 8.6 | 6.1 | 6.3 | top, guide |  |
| 11 | Howler's Furs (272414) | 5.8 |  |  |  | 5.8 | 13.2 | 6.4 | 5.2 | 6.7 | 4.9 | 5.0 | top |  |
| 12 | Cloak of Wild Majesty (280205) | 11.3 |  |  |  | 11.3 | 9.5 | 11.3 | 5.2 | 13.2 | 7.6 | 8.0 | top |  |
| 13 | Phantom Commander Cloak (278259) | 9.2 |  |  |  | 9.2 | 11.6 | 10.0 | 7.0 | 12.3 | 6.5 | 6.7 | top |  |
| 14 | Shroud of Bygone Thrones (278514) | 9.5 |  |  |  | 9.5 | 10.6 | 10.0 | 7.9 | 11.8 | 7.0 | 7.2 | top |  |
| 15 | Shadow Prowler's Cloak (22269) | 8.7 |  |  |  | 8.7 | 10.1 | 9.2 | 6.8 | 11.3 | 6.1 | 6.3 | top |  |
| 16 | Stoneskin Gargoyle Cape (13397) | 9.5 |  |  |  | 9.5 | 10.0 | 9.7 | 7.8 | 11.2 | 7.0 | 7.2 | top |  |
| 17 | Sapphiron Drape (17078) | 10.7 |  |  |  | 10.7 | 11.2 | 10.6 | 9.7 | 11.2 | 8.7 | 8.8 | top |  |
| 18 | Drape of the Black Thorn (278215) | 9.8 |  |  |  | 9.8 | 10.2 | 9.4 | 8.1 | 10.7 | 7.7 | 7.8 | top |  |
| 19 | Predator's Shroud (287044) | 8.4 |  |  |  | 8.4 | 9.1 | 8.7 | 6.9 | 10.3 | 6.0 | 6.2 | top |  |
| 20 | Redoubt Cloak (18495) | 8.5 |  |  |  | 8.5 | 8.1 | 8.4 | 5.6 | 10.2 | 4.3 | 4.4 | top, guide |  |
| 21 | The Emperor's New Cape (11930) | 8.0 |  |  |  | 8.0 | 8.5 | 8.2 | 6.5 | 9.8 | 5.7 | 5.8 | top |  |
| 22 | Fel Cape (279269) | 8.8 |  |  |  | 8.8 | 8.8 | 8.3 | 7.1 | 9.7 | 6.8 | 6.9 | top, guide |  |
| 23 | Blisterbane Wrap (12552) | 7.2 |  |  |  | 7.2 | 8.5 | 7.7 | 5.8 | 9.5 | 5.0 | 5.2 | top |  |
| 24 | Cloak of the Tidemistress (276737) | 6.2 |  |  |  | 6.2 | 9.4 | 6.4 | 5.2 | 6.9 | 4.8 | 4.9 | top, guide |  |
| 25 | Chromatic Cloak (18509) | 8.3 |  |  |  | 8.3 | 8.3 | 7.9 | 7.2 | 9.4 | 6.3 | 6.4 | top |  |
| 26 | Cloak of Flames (3475) | 2.1 |  |  |  | 2.1 | 9.3 | 2.7 | 1.8 | 2.5 | 2.1 | 2.2 | top |  |
| 27 | Regal Direhorn Drape (280045) | 8.7 |  |  |  | 8.7 | 9.1 | 8.6 | 7.9 | 9.1 | 6.9 | 6.9 | top, guide |  |
| 36 | Frostwolf Advisor's Cloak (19085) | 8.3 |  |  |  | 8.3 | 8.5 | 8.2 | 7.5 | 8.6 | 6.5 | 6.6 | top |  |
| 37 | Bloodmoon Cloak (12967) | 7.3 |  |  |  | 7.3 | 6.8 | 7.2 | 5.5 | 8.4 | 4.4 | 4.5 | guide |  |
| 53 | Hide of the Wild (18510) | 7.4 |  |  |  | 7.4 | 7.7 | 7.5 | 6.9 | 7.8 | 6.0 | 6.1 | top |  |

## chest (48 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Chestguard (280941) | 39.5 |  |  | 2.1 | 41.6 | 41.0 | 41.7 | 30.6 | 44.1 | 27.0 | 27.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 2 | Convergence Plate (278500) | 40.2 |  |  |  | 40.2 | 39.2 | 41.3 | 34.5 | 42.9 | 35.0 | 35.5 | top |  |
| 3 | Justice Breastplate (280928) | 38.0 |  |  | 1.4 | 39.5 | 38.0 | 40.8 | 33.8 | 42.4 | 35.4 | 35.9 | top, current: Justice Battlegear: 3 piece bonus not modelled | yes |
| 4 | Scarletfang Vest (278935) | 23.7 |  |  |  | 23.7 | 41.5 | 27.0 | 18.3 | 30.7 | 20.6 | 21.3 | top |  |
| 5 | Soulforge Chestguards (226992) | 34.6 |  |  | 2.2 | 36.8 | 35.0 | 37.8 | 30.2 | 40.3 | 30.7 | 31.1 | top, guide |  |
| 6 | Dynastic Breastplate (279486) | 31.4 |  |  |  | 31.4 | 40.1 | 31.5 | 26.1 | 33.4 | 25.7 | 26.3 | top |  |
| 7 | Warden's Resolve (278979) | 37.7 |  |  |  | 37.7 | 34.7 | 37.4 | 28.8 | 39.9 | 29.8 | 30.3 | top |  |
| 8 | Breastplate of the Chromatic Flight (12895) | 33.5 |  |  |  | 33.5 | 33.4 | 33.9 | 26.3 | 37.6 | 24.0 | 24.6 | top, guide |  |
| 9 | Warplate of Burden (278452) | 33.5 |  |  |  | 33.5 | 35.4 | 34.0 | 27.4 | 36.9 | 26.6 | 27.4 | top |  |
| 10 | Ironoak Breastplate (278207) | 33.1 |  |  |  | 33.1 | 30.9 | 32.9 | 25.1 | 36.3 | 22.4 | 22.8 | top |  |
| 11 | Blightbark Hauberk (278251) | 23.2 |  |  |  | 23.2 | 34.6 | 24.1 | 20.6 | 24.5 | 19.3 | 19.6 | top |  |
| 12 | Tunic of the Restless (278449) | 22.7 |  |  |  | 22.7 | 34.4 | 24.4 | 18.4 | 28.5 | 16.7 | 17.3 | top |  |
| 13 | Cuirass of the Broken Oath (278275) | 29.0 |  |  |  | 29.0 | 31.0 | 29.5 | 22.9 | 34.2 | 22.0 | 22.7 | top |  |
| 14 | Ritualforged Breastplate (280210) | 26.6 |  |  |  | 26.6 | 33.9 | 27.2 | 23.7 | 28.1 | 21.8 | 22.2 | top |  |
| 15 | Soulforge Breastplate (226973) | 30.3 |  |  | 2.2 | 32.5 | 32.2 | 32.3 | 28.2 | 33.7 | 26.8 | 27.3 | top |  |
| 16 | Vest of the Lightless Sky (278509) | 23.4 |  |  |  | 23.4 | 33.1 | 24.0 | 19.1 | 27.4 | 18.5 | 19.1 | top |  |
| 17 | Justice Tunic (280934) | 30.7 |  |  | 0.7 | 31.4 | 30.1 | 31.2 | 26.4 | 32.8 | 25.3 | 25.9 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 18 | Breastplate of Bloodthirst (12757) | 22.6 |  |  |  | 22.6 | 32.6 | 24.1 | 18.4 | 27.9 | 17.0 | 17.5 | top |  |
| 19 | Ornate Adamantium Breastplate (15413) | 29.5 |  |  |  | 29.5 | 27.4 | 29.3 | 22.2 | 31.9 | 20.2 | 20.7 | top, guide |  |
| 20 | Enriched Thorium Breastplate (250595) | 29.6 |  |  |  | 29.6 | 28.1 | 29.4 | 23.0 | 31.8 | 20.6 | 21.0 | top, guide |  |
| 21 | Deathbone Chestplate (14624) | 26.3 |  |  | 2.0 | 28.3 | 26.3 | 28.3 | 19.9 | 31.6 | 17.7 | 18.1 | top, guide |  |
| 22 | Robe of Withered Boughs (278236) | 16.3 |  |  |  | 16.3 | 31.6 | 17.4 | 15.1 | 17.5 | 14.0 | 14.2 | top |  |
| 23 | Furbolg Rib Protector (280084) | 19.6 |  |  |  | 19.6 | 31.6 | 21.1 | 15.7 | 23.5 | 15.1 | 15.6 | top |  |
| 24 | Dawn Armor (252483) | 20.4 |  |  |  | 20.4 | 31.4 | 21.9 | 15.4 | 25.9 | 15.4 | 16.0 | top |  |
| 25 | Warrior's Embrace (10845) | 27.4 |  |  |  | 27.4 | 26.2 | 27.3 | 19.1 | 31.3 | 16.6 | 17.0 | top |  |
| 27 | Kromcrush's Chestplate (18503) | 28.1 |  |  |  | 28.1 | 26.4 | 28.0 | 21.2 | 30.4 | 19.4 | 19.9 | top |  |
| 28 | Enchanted Thorium Breastplate (12618) | 27.5 |  |  |  | 27.5 | 25.8 | 27.4 | 21.0 | 30.0 | 18.9 | 19.3 | top, guide |  |
| 29 | Breastplate of Valor (16730) | 26.3 |  |  | 1.0 | 27.4 | 26.9 | 27.7 | 22.9 | 29.9 | 21.3 | 21.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Savage Gladiator Chain (11726) | 24.6 |  |  | 1.3 | 25.9 | 27.4 | 25.9 | 21.2 | 29.1 | 20.5 | 21.0 | top |  |
| 35 | Aerieguard Breastplate (278296) | 27.1 |  |  |  | 27.1 | 25.5 | 27.4 | 23.3 | 28.2 | 21.7 | 22.2 | top |  |
| 36 | Soulforge Embrace (226984) | 24.8 |  |  | 2.2 | 27.0 | 25.4 | 27.0 | 23.3 | 28.1 | 21.7 | 22.1 | top |  |
| 41 | Lightforge Breastplate (16726) | 23.4 |  |  | 2.3 | 25.7 | 24.4 | 25.7 | 21.9 | 27.1 | 20.9 | 21.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Breastplate of the Drowned Moon (278931) | 25.5 |  |  |  | 25.5 | 26.0 | 25.2 | 22.0 | 26.5 | 21.0 | 21.3 | top |  |
| 49 | Energized Chestplate (18312) | 25.3 |  |  |  | 25.3 | 24.4 | 25.3 | 21.9 | 26.3 | 20.2 | 20.5 | guide |  |
| 55 | Shadowcraft Tunic (16721) | 16.8 |  |  | 0.9 | 17.7 | 25.6 | 19.0 | 14.1 | 22.0 | 13.3 | 13.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Beaststalker's Tunic (16674) | 20.3 |  |  | 0.9 | 21.3 | 22.5 | 22.1 | 17.4 | 25.1 | 16.2 | 16.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Blessed Plate Chest (250594) | 21.6 |  |  | 2.5 | 24.0 | 23.6 | 24.0 | 21.2 | 24.3 | 20.0 | 20.3 | set partner |  |
| 69 | Imperial Plate Chest (12422) | 19.7 |  |  | 2.1 | 21.7 | 20.6 | 21.7 | 18.7 | 22.6 | 17.6 | 17.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 79 | Vest of Elements (16666) | 18.5 |  |  | 2.2 | 20.8 | 20.5 | 20.9 | 18.4 | 21.5 | 17.2 | 17.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Bloodmail Hauberk (14611) | 17.0 |  |  | 1.4 | 18.4 | 17.3 | 18.4 | 14.9 | 20.4 | 13.3 | 13.5 | set partner |  |
| 101 | Defias Enforcer's Chest (287020) | 15.6 |  |  |  | 15.6 | 17.7 | 16.3 | 12.6 | 19.1 | 11.5 | 11.9 | unvalued: set not in the sim |  |
| 146 | Stormshroud Armor (15056) | 13.5 |  |  | 0.8 | 14.3 | 14.7 | 13.4 | 10.4 | 15.7 | 10.4 | 10.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 197 | Wildheart Vest (16706) | 8.5 |  |  | 2.8 | 11.2 | 10.7 | 11.4 | 10.2 | 12.2 | 9.4 | 9.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Dragonscale Breastplate (8367) | 11.4 |  |  |  | 11.4 | 10.1 | 11.3 | 10.1 | 11.9 | 8.4 | 8.8 | unvalued: unmodelled use |  |
| 212 | Dreadmist Robe (16700) | 7.4 |  |  | 2.2 | 9.6 | 9.1 | 9.8 | 8.3 | 11.1 | 7.8 | 7.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Magister's Robes (16688) | 7.8 |  |  | 2.2 | 10.0 | 10.0 | 10.3 | 9.5 | 10.8 | 8.6 | 8.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Devout Robe (16690) | 7.4 |  |  | 2.2 | 9.7 | 9.4 | 9.9 | 9.0 | 10.6 | 8.1 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 296 | Twilight Cultist Robe (20407) | 1.7 |  |  |  | 1.7 | 1.5 | 1.7 | 1.4 | 1.7 | 1.3 | 1.4 | unvalued: set not in the sim |  |

## wrist (46 of 1970 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 22.2 |  |  |  | 22.2 | 28.3 | 22.5 | 18.1 | 23.7 | 16.5 | 16.7 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 12.6 |  |  |  | 12.6 | 25.1 | 14.1 | 10.0 | 16.2 | 9.6 | 10.0 | top |  |
| 3 | Kindred Bands (278499) | 15.0 |  |  |  | 15.0 | 23.5 | 16.3 | 12.0 | 18.7 | 11.4 | 11.8 | top |  |
| 4 | Bracers of Borrowed Power (280211) | 19.8 |  |  |  | 19.8 | 20.6 | 20.2 | 17.0 | 21.8 | 15.6 | 16.0 | top |  |
| 5 | Vambraces of Bound Spirit (278445) | 18.7 |  |  |  | 18.7 | 17.9 | 18.4 | 14.4 | 20.8 | 12.4 | 12.7 | top |  |
| 6 | Stillwind's Bindings (278502) | 11.1 |  |  |  | 11.1 | 19.5 | 12.2 | 8.9 | 14.0 | 8.4 | 8.7 | top |  |
| 7 | Deepwell Armguards (278657) | 17.1 |  |  |  | 17.1 | 14.6 | 17.0 | 9.9 | 19.0 | 12.2 | 12.7 | top |  |
| 8 | Bracers of Unending Watch (278978) | 15.6 |  |  |  | 15.6 | 12.9 | 15.5 | 7.3 | 17.9 | 10.6 | 11.2 | top |  |
| 9 | Astral Bindings (278300) | 15.1 |  |  |  | 15.1 | 14.6 | 15.7 | 11.3 | 17.8 | 11.9 | 12.0 | top |  |
| 10 | Bearclaw Bracers (278322) | 16.7 |  |  |  | 16.7 | 16.5 | 16.3 | 13.8 | 17.7 | 13.3 | 13.6 | top |  |
| 11 | Vambraces of Echoing Stone (279494) | 16.9 |  |  |  | 16.9 | 17.5 | 16.5 | 14.7 | 17.3 | 13.8 | 14.0 | top |  |
| 12 | Battleborn Armbraces (12936) | 10.4 |  |  |  | 10.4 | 17.5 | 10.7 | 8.3 | 11.1 | 9.0 | 9.2 | top |  |
| 13 | Soulforge Wristguards (226985) | 14.1 |  |  | 2.2 | 16.3 | 15.5 | 16.3 | 13.5 | 17.5 | 12.3 | 12.5 | top, guide |  |
| 14 | Bracers of Royal Authority (278549) | 13.8 |  |  |  | 13.8 | 17.2 | 14.1 | 12.0 | 14.7 | 11.3 | 11.5 | top |  |
| 15 | Berserker Bracers (19578) | 15.4 |  |  |  | 15.4 | 15.8 | 15.6 | 12.9 | 17.1 | 11.9 | 12.2 | top |  |
| 16 | Moonwake Bands (278210) | 9.4 |  |  |  | 9.4 | 16.9 | 9.8 | 8.5 | 10.0 | 7.8 | 7.9 | top |  |
| 17 | Spike Crested Bracers (280061) | 10.8 |  |  |  | 10.8 | 16.8 | 11.3 | 9.2 | 11.6 | 8.8 | 9.0 | top, guide |  |
| 18 | Gargantuan Wristguards (280010) | 11.3 |  |  |  | 11.3 | 16.5 | 11.7 | 9.5 | 12.1 | 9.1 | 9.3 | top, guide |  |
| 19 | Slashclaw Bracers (13211) | 8.6 |  |  |  | 8.6 | 16.2 | 9.4 | 7.0 | 10.3 | 6.8 | 7.1 | top |  |
| 20 | Soulforge Bracers (226970) | 13.1 |  |  | 2.2 | 15.3 | 15.0 | 15.4 | 13.7 | 15.9 | 12.7 | 12.9 | top, guide |  |
| 21 | Dreamsap Wristguards (278542) | 8.5 |  |  |  | 8.5 | 15.9 | 9.1 | 7.7 | 9.2 | 7.2 | 7.4 | top |  |
| 22 | Warder's Wristguards (250583) | 14.1 |  |  |  | 14.1 | 13.5 | 13.9 | 10.1 | 15.6 | 8.7 | 8.8 | top, guide |  |
| 23 | Vigorsteel Vambraces (13951) | 13.5 |  |  |  | 13.5 | 15.5 | 13.9 | 11.0 | 15.3 | 10.2 | 10.5 | top, guide |  |
| 24 | Scarlet Forgemaster's Bindings (284091) | 13.0 |  |  |  | 13.0 | 13.3 | 13.4 | 10.4 | 14.9 | 9.7 | 10.0 | top |  |
| 25 | Bracers of Valor (16735) | 12.5 |  |  | 1.0 | 13.6 | 13.2 | 13.6 | 11.0 | 14.9 | 10.1 | 10.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Forest Stalker's Bracers (19587) | 11.8 |  |  |  | 11.8 | 13.8 | 12.5 | 9.5 | 14.8 | 8.6 | 8.9 | top |  |
| 27 | Lightforge Bracers (16722) | 11.1 |  |  | 2.3 | 13.4 | 13.4 | 13.7 | 11.6 | 14.8 | 10.9 | 11.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Time-Forgotten Bindings (287041) | 8.0 |  |  |  | 8.0 | 14.7 | 8.5 | 6.8 | 9.0 | 6.5 | 6.7 | top |  |
| 29 | Blackmist Armguards (12966) | 7.8 |  |  |  | 7.8 | 14.7 | 8.3 | 7.0 | 9.0 | 6.2 | 6.3 | guide |  |
| 30 | Berserker Bracers (19580) | 13.1 |  |  |  | 13.1 | 13.6 | 13.4 | 11.0 | 14.6 | 10.2 | 10.5 | top |  |
| 33 | Beaststalker's Bindings (16681) | 10.4 |  |  | 0.9 | 11.3 | 12.3 | 11.8 | 9.0 | 13.6 | 8.4 | 8.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Black Steel Bindings (22205) | 12.1 |  |  |  | 12.1 | 12.4 | 12.4 | 10.1 | 13.6 | 9.3 | 9.6 | guide |  |
| 35 | Stormroot Bindings (278213) | 13.2 |  |  |  | 13.2 | 13.4 | 13.2 | 11.9 | 13.5 | 10.6 | 10.8 | top |  |
| 38 | Bracers of Natural Order (278458) | 12.4 |  |  |  | 12.4 | 12.6 | 12.5 | 11.2 | 13.2 | 10.1 | 10.2 | top |  |
| 40 | Dawnbloom Bracers (278545) | 12.3 |  |  |  | 12.3 | 11.5 | 12.5 | 10.6 | 13.1 | 9.8 | 10.0 | top |  |
| 42 | Soulforge Bindings (226977) | 10.4 |  |  | 2.2 | 12.6 | 12.0 | 12.6 | 11.1 | 13.0 | 10.5 | 10.6 | top |  |
| 46 | Iron-Wrought Cuffs (287023) | 11.4 |  |  |  | 11.4 | 10.6 | 11.3 | 7.6 | 12.8 | 6.5 | 6.7 | guide |  |
| 51 | Blessed Plate Bracers (250590) | 9.6 |  |  | 2.5 | 12.0 | 11.9 | 12.0 | 10.8 | 12.3 | 10.2 | 10.3 | top, guide |  |
| 60 | Shadowcraft Bracers (16710) | 8.4 |  |  | 0.9 | 9.3 | 10.6 | 9.8 | 7.4 | 11.6 | 6.9 | 7.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Bindings of Elements (16671) | 6.9 |  |  | 2.2 | 9.2 | 11.1 | 9.4 | 8.3 | 9.7 | 7.9 | 8.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Gordok Bracers of Power (18533) | 10.6 |  |  |  | 10.6 | 10.3 | 10.6 | 9.1 | 11.0 | 8.5 | 8.7 | guide |  |
| 70 | Imperial Plate Bracers (12425) | 8.4 |  |  | 2.1 | 10.5 | 10.1 | 10.4 | 9.2 | 10.9 | 8.7 | 8.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 136 | Dreadmist Bracers (16703) | 5.0 |  |  | 2.2 | 7.2 | 7.1 | 7.3 | 6.7 | 7.8 | 6.1 | 6.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Bracers (16697) | 3.9 |  |  | 2.2 | 6.1 | 6.0 | 6.1 | 5.7 | 6.5 | 5.2 | 5.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 170 | Wildheart Bracers (16714) | 3.0 |  |  | 2.8 | 5.7 | 5.8 | 5.9 | 5.6 | 6.1 | 5.4 | 5.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Magister's Bindings (16683) | 2.3 |  |  | 2.2 | 4.6 | 4.4 | 4.7 | 4.1 | 5.2 | 4.1 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 2331 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Gauntlets (280925) | 22.9 |  |  | 1.4 | 24.4 | 31.9 | 25.0 | 21.5 | 25.6 | 20.2 | 20.7 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Legionmaster's Handgrips (278988) | 21.1 |  |  |  | 21.1 | 30.4 | 21.3 | 17.8 | 22.3 | 17.6 | 17.9 | top |  |
| 3 | Great-Horn Gauntlets (278537) | 22.3 |  |  |  | 22.3 | 30.0 | 22.6 | 18.8 | 23.9 | 18.4 | 18.8 | top |  |
| 4 | Songwood Grasps (278941) | 17.6 |  |  |  | 17.6 | 29.8 | 18.6 | 10.9 | 20.2 | 13.5 | 14.0 | top |  |
| 5 | Talons of the Iron Raven (279503) | 24.4 |  |  |  | 24.4 | 25.1 | 26.3 | 18.5 | 29.7 | 21.4 | 21.6 | top |  |
| 6 | Justice Handguards (280938) | 25.7 |  |  | 2.1 | 27.8 | 27.0 | 27.8 | 23.0 | 29.5 | 20.7 | 21.1 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 7 | Huntmaster's Gauntlets (278277) | 27.0 |  |  |  | 27.0 | 26.5 | 28.0 | 23.3 | 29.2 | 24.2 | 24.5 | top |  |
| 8 | Suffocating Gauntlets (278418) | 26.8 |  |  |  | 26.8 | 26.9 | 26.7 | 18.1 | 29.0 | 15.4 | 15.7 | top |  |
| 9 | Storm Gauntlets (12632) | 13.2 | 8.1 |  |  | 21.3 | 28.6 | 21.8 | 19.8 | 21.8 | 19.1 | 19.3 | top |  |
| 10 | Thunderwake Handguards (278510) | 18.1 |  |  |  | 18.1 | 28.1 | 18.9 | 16.1 | 19.4 | 14.9 | 15.2 | top |  |
| 11 | Justice Gauntlets (273909) | 19.8 |  |  | 1.4 | 21.2 | 27.4 | 21.8 | 18.8 | 22.3 | 17.6 | 18.0 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Force Imbued Gauntlets (18383) | 17.5 | 8.2 |  |  | 25.7 | 24.3 | 25.6 | 21.1 | 27.3 | 19.8 | 20.1 | top, current | yes |
| 13 | Gloves of Bitter Service (278464) | 19.1 |  |  |  | 19.1 | 26.9 | 20.3 | 14.0 | 22.7 | 14.4 | 14.6 | top |  |
| 14 | Justice Handguards (273917) | 22.2 |  |  | 2.1 | 24.4 | 23.6 | 24.3 | 20.3 | 25.8 | 18.3 | 18.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 15 | Soulforge Handguards (226990) | 21.4 |  |  | 2.2 | 23.5 | 22.9 | 23.3 | 18.9 | 25.6 | 16.7 | 16.9 | top, guide |  |
| 16 | Heavy Thorium Gauntlets (279264) | 22.6 |  |  |  | 22.6 | 21.7 | 22.5 | 16.4 | 25.1 | 14.4 | 14.7 | top, guide |  |
| 17 | Voone's Vice Grips (13963) | 13.5 |  |  |  | 13.5 | 24.6 | 14.6 | 11.0 | 15.9 | 10.6 | 11.0 | top |  |
| 18 | Raider Gauntlets (272095) | 21.6 |  |  |  | 21.6 | 22.1 | 21.9 | 18.1 | 23.9 | 16.8 | 17.2 | top |  |
| 19 | Venomclasp Gauntlets (278938) | 22.3 |  |  |  | 22.3 | 21.8 | 21.9 | 18.6 | 23.2 | 17.7 | 18.1 | top |  |
| 20 | Warder's Gloves (250553) | 20.9 |  |  |  | 20.9 | 20.1 | 20.8 | 15.3 | 23.0 | 13.2 | 13.4 | top, guide |  |
| 21 | Stronghold Gauntlets (12639) | 21.2 |  |  |  | 21.2 | 20.5 | 20.4 | 16.7 | 23.0 | 15.5 | 15.8 | top, guide |  |
| 22 | Chillhowl's Dominion (279493) | 21.1 |  |  |  | 21.1 | 20.2 | 21.0 | 16.6 | 22.6 | 15.1 | 15.4 | top |  |
| 23 | Gloves of Stolen Divinity (280209) | 18.5 |  |  |  | 18.5 | 21.0 | 18.8 | 14.7 | 22.3 | 13.9 | 14.3 | top |  |
| 24 | Godhunter Grips (278390) | 16.3 |  |  |  | 16.3 | 21.8 | 17.2 | 13.4 | 19.8 | 12.3 | 12.6 | top |  |
| 28 | Deathbone Gauntlets (14622) | 17.2 |  |  | 2.0 | 19.2 | 17.9 | 19.2 | 14.0 | 21.4 | 12.5 | 12.8 | top, guide |  |
| 29 | Soulforge Gauntlets (226975) | 18.4 |  |  | 2.2 | 20.6 | 20.5 | 20.3 | 17.8 | 21.4 | 17.2 | 17.5 | top, guide |  |
| 31 | Sentinel's Gloves (250552) | 18.9 |  |  |  | 18.9 | 17.8 | 18.7 | 13.3 | 21.2 | 11.5 | 11.8 | guide |  |
| 32 | Stonegrip Gauntlets (13072) | 18.5 |  |  |  | 18.5 | 17.5 | 18.4 | 13.2 | 20.6 | 11.6 | 11.8 | guide |  |
| 35 | Justice Gloves (280931) | 18.2 |  |  | 0.7 | 18.9 | 17.8 | 19.1 | 16.4 | 19.9 | 15.2 | 15.5 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 39 | Gauntlets of Valor (16737) | 16.5 |  |  | 1.0 | 17.5 | 17.2 | 17.6 | 14.0 | 19.0 | 12.9 | 13.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Fiery Plate Gauntlets (12631) | 8.2 | 10.0 |  |  | 18.2 | 17.3 | 18.2 | 16.7 | 18.2 | 16.6 | 16.8 | top |  |
| 56 | Justice Gloves (273913) | 15.6 |  |  | 0.7 | 16.3 | 15.3 | 16.4 | 14.1 | 17.1 | 13.1 | 13.4 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 60 | Gauntlets of Elements (16672) | 8.5 |  |  | 2.2 | 10.7 | 16.9 | 11.3 | 9.6 | 11.4 | 9.5 | 9.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Blessed Plate Gauntlet (250588) | 13.8 |  |  | 2.5 | 16.2 | 15.7 | 16.2 | 14.3 | 16.7 | 13.3 | 13.5 | set partner |  |
| 68 | Soulforge Fists (226982) | 13.7 |  |  | 2.2 | 15.8 | 15.0 | 15.9 | 13.8 | 16.4 | 13.1 | 13.3 | set partner |  |
| 81 | Lightforge Gauntlets (16724) | 12.8 |  |  | 2.3 | 15.1 | 14.5 | 15.2 | 13.2 | 15.7 | 12.6 | 12.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Beaststalker's Gloves (16676) | 12.0 |  |  | 0.9 | 12.9 | 13.7 | 13.5 | 10.5 | 15.4 | 9.8 | 10.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Savage Gladiator Grips (11730) | 12.0 |  |  | 1.3 | 13.3 | 13.6 | 13.7 | 11.2 | 15.4 | 10.4 | 10.6 | set partner |  |
| 90 | Imperial Plate Gauntlets (250589) | 12.4 |  |  | 2.1 | 14.5 | 13.8 | 14.4 | 12.6 | 15.1 | 11.8 | 12.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 93 | Stormshroud Gloves (21278) | 6.6 |  |  | 0.8 | 7.4 | 14.8 | 7.6 | 6.0 | 8.0 | 6.6 | 6.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 94 | Dreadmist Wraps (16705) | 5.7 |  |  | 2.2 | 7.9 | 14.8 | 8.5 | 7.2 | 9.1 | 6.9 | 7.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Bloodmail Gauntlets (14615) | 12.3 |  |  | 1.4 | 13.7 | 13.8 | 13.5 | 11.7 | 14.7 | 11.4 | 11.7 | set partner |  |
| 107 | Shadowcraft Gloves (16712) | 10.9 |  |  | 0.9 | 11.8 | 13.1 | 12.3 | 9.8 | 14.2 | 8.9 | 9.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Magister's Gloves (16684) | 5.4 |  |  | 2.2 | 7.6 | 7.5 | 7.7 | 7.1 | 8.1 | 6.5 | 6.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Devout Gloves (16692) | 4.8 |  |  | 2.2 | 7.0 | 6.9 | 7.1 | 6.5 | 7.5 | 6.0 | 6.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 219 | Wildheart Gloves (16717) | 3.4 |  |  | 2.8 | 6.2 | 6.0 | 6.3 | 5.8 | 6.3 | 5.6 | 5.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (49 of 2164 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 25.2 |  |  |  | 25.2 | 31.9 | 25.5 | 20.4 | 27.1 | 18.5 | 18.8 | top |  |
| 2 | Primeval Beast Girdle (278393) | 28.5 |  |  |  | 28.5 | 28.3 | 28.5 | 23.1 | 30.5 | 20.5 | 20.8 | top, current | yes |
| 3 | Cord of Ancient Burden (278497) | 22.1 |  |  |  | 22.1 | 24.3 | 22.9 | 15.0 | 28.0 | 12.8 | 13.2 | top |  |
| 4 | Lover's Guile (278965) | 16.8 |  |  |  | 16.8 | 27.5 | 18.2 | 13.7 | 20.9 | 12.8 | 13.2 | top |  |
| 5 | Girdle of the Drowned (278424) | 20.3 |  |  |  | 20.3 | 27.3 | 21.0 | 17.9 | 21.5 | 16.8 | 17.1 | top |  |
| 6 | Belt of Fallen Kingdoms (278513) | 23.6 |  |  |  | 23.6 | 22.8 | 23.1 | 17.7 | 26.4 | 15.2 | 15.5 | top |  |
| 7 | Soulforge Belt (226971) | 16.1 |  |  | 2.2 | 18.2 | 25.0 | 18.9 | 16.2 | 19.3 | 15.5 | 15.8 | top, guide |  |
| 8 | Shattering Star Girdle (278303) | 21.7 |  |  |  | 21.7 | 24.9 | 21.5 | 18.1 | 23.3 | 17.3 | 17.7 | top |  |
| 9 | Waistband of Ala'ro (278320) | 17.6 |  |  |  | 17.6 | 24.7 | 18.2 | 15.7 | 18.9 | 14.3 | 14.6 | top |  |
| 10 | Moonsplitter Cord (278308) | 14.3 |  |  |  | 14.3 | 24.2 | 15.5 | 11.0 | 18.4 | 11.2 | 11.6 | top |  |
| 11 | Warbelt of the Wildlord (279497) | 17.9 |  |  |  | 17.9 | 23.9 | 18.5 | 16.1 | 19.4 | 14.7 | 15.0 | top |  |
| 12 | Girdle of Living Granite (278268) | 20.7 |  |  |  | 20.7 | 16.6 | 20.8 | 8.3 | 23.5 | 14.3 | 15.1 | top |  |
| 13 | Wildkeeper's Cord (278204) | 12.3 |  |  |  | 12.3 | 23.1 | 13.2 | 11.1 | 13.5 | 10.4 | 10.6 | top |  |
| 14 | Brigam Girdle (13142) | 16.0 |  |  |  | 16.0 | 22.6 | 16.5 | 13.7 | 17.3 | 12.9 | 13.2 | top, guide |  |
| 15 | Warder's Waistguard (250573) | 20.3 |  |  |  | 20.3 | 19.7 | 20.1 | 15.1 | 22.1 | 13.1 | 13.3 | top, guide |  |
| 16 | Redeemer's Waistcord (272405) | 20.7 |  |  |  | 20.7 | 20.2 | 20.2 | 17.2 | 21.9 | 16.2 | 16.6 | top |  |
| 17 | Waistguard of Hidden Splendor (278916) | 20.9 |  |  |  | 20.9 | 21.0 | 20.3 | 17.2 | 21.8 | 17.2 | 17.6 | top |  |
| 18 | Soulforge Waistguard (226986) | 18.2 |  |  | 2.2 | 20.4 | 19.6 | 20.5 | 17.2 | 21.7 | 15.7 | 15.9 | top, guide |  |
| 19 | Belt of Valor (16736) | 17.9 |  |  | 1.0 | 18.9 | 19.0 | 19.1 | 14.6 | 21.3 | 13.2 | 13.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Marksman's Girdle (22232) | 12.3 |  |  |  | 12.3 | 21.1 | 13.6 | 9.5 | 15.4 | 9.4 | 9.8 | top |  |
| 21 | Blackmaw Chain Belt (280067) | 16.9 |  |  |  | 16.9 | 17.9 | 17.3 | 12.5 | 20.6 | 10.9 | 11.2 | top |  |
| 22 | Handcrafted Mastersmith Girdle (13502) | 18.6 |  |  |  | 18.6 | 18.6 | 18.9 | 15.2 | 20.4 | 14.4 | 14.9 | top |  |
| 23 | Belt of Endless Marches (278256) | 16.2 |  |  |  | 16.2 | 18.2 | 17.3 | 12.7 | 20.4 | 11.8 | 12.3 | top |  |
| 24 | Deathbone Girdle (14620) | 16.2 |  |  | 2.0 | 18.1 | 16.9 | 18.2 | 13.4 | 20.3 | 11.9 | 12.2 | top, guide |  |
| 25 | Vindicator's Belt (272404) | 19.7 |  |  |  | 19.7 | 19.9 | 19.6 | 17.5 | 20.1 | 16.0 | 16.2 | top, guide |  |
| 26 | Sentinel's Waistguard (250572) | 17.6 |  |  |  | 17.6 | 16.8 | 17.5 | 12.6 | 19.7 | 10.9 | 11.1 | top, guide |  |
| 27 | Frost Giant Belt (279517) | 18.6 |  |  |  | 18.6 | 18.6 | 18.3 | 15.7 | 19.6 | 15.1 | 15.4 | top |  |
| 28 | Lightforge Belt (16723) | 13.8 |  |  | 2.3 | 16.1 | 19.3 | 16.5 | 14.4 | 17.0 | 13.7 | 13.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Rainbow Girdle (13384) | 17.9 |  |  |  | 17.9 | 18.5 | 18.1 | 15.2 | 19.3 | 14.0 | 14.3 | top |  |
| 30 | Starcaller Cord (279489) | 17.6 |  |  |  | 17.6 | 17.7 | 17.6 | 15.4 | 18.5 | 14.1 | 14.3 | top |  |
| 31 | Defiler's Plate Girdle (20204) | 16.4 |  |  | 1.2 | 17.5 | 17.4 | 17.2 | 14.8 | 18.3 | 14.4 | 14.7 | top |  |
| 32 | Waistguard of the Inexorable (278944) | 17.4 |  |  |  | 17.4 | 16.6 | 17.3 | 14.8 | 18.3 | 13.7 | 14.0 | top |  |
| 34 | Officer's Waistguard (250571) | 15.9 |  |  |  | 15.9 | 16.4 | 16.2 | 13.2 | 17.9 | 12.2 | 12.5 | guide |  |
| 35 | Soulforge Cord (226978) | 14.9 |  |  | 2.2 | 17.1 | 16.4 | 17.0 | 14.7 | 17.9 | 14.1 | 14.3 | top |  |
| 39 | Justicar's Waistguard (250575) | 16.9 |  |  |  | 16.9 | 16.9 | 16.8 | 14.9 | 17.4 | 13.6 | 13.8 | top, guide |  |
| 40 | Winterhide Cinch (278616) | 15.1 |  |  |  | 15.1 | 15.2 | 15.6 | 12.5 | 17.3 | 14.1 | 14.3 | top |  |
| 44 | Bloodmail Belt (14614) | 13.0 |  |  | 1.4 | 14.4 | 15.3 | 14.9 | 12.2 | 16.8 | 11.3 | 11.5 | set partner |  |
| 57 | Blessed Plate Belt (250592) | 13.1 |  |  | 2.5 | 15.5 | 15.5 | 15.5 | 13.9 | 15.7 | 13.1 | 13.3 | set partner |  |
| 63 | Clutchlord's Support (275626) | 14.4 |  |  |  | 14.4 | 13.4 | 14.3 | 12.1 | 15.3 | 11.0 | 11.3 | guide |  |
| 67 | Goregasher Support (275623) | 14.3 |  |  |  | 14.3 | 13.6 | 14.2 | 12.2 | 15.1 | 11.1 | 11.4 | guide |  |
| 73 | Defiler's Chain Girdle (20150) | 12.4 |  |  | 1.2 | 13.6 | 13.8 | 13.2 | 11.4 | 14.3 | 11.1 | 11.3 | set partner |  |
| 85 | Shadowcraft Belt (16713) | 10.6 |  |  | 0.9 | 11.6 | 12.9 | 12.0 | 9.6 | 14.0 | 8.7 | 9.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Imperial Plate Belt (12424) | 10.9 |  |  | 2.1 | 13.0 | 12.5 | 13.0 | 11.4 | 13.6 | 10.7 | 10.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 103 | Beaststalker's Belt (16680) | 10.2 |  |  | 0.9 | 11.1 | 11.8 | 11.5 | 9.3 | 12.9 | 8.7 | 8.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Cord of Elements (16673) | 7.0 |  |  | 2.2 | 9.2 | 9.0 | 9.4 | 8.2 | 10.0 | 8.0 | 8.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Dreadmist Belt (16702) | 6.4 |  |  | 2.2 | 8.6 | 8.7 | 8.7 | 8.0 | 9.3 | 7.3 | 7.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Wildheart Belt (16716) | 5.6 |  |  | 2.8 | 8.3 | 8.1 | 8.5 | 7.7 | 9.0 | 7.2 | 7.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 189 | Magister's Belt (16685) | 4.6 |  |  | 2.2 | 6.8 | 6.9 | 7.0 | 6.4 | 7.5 | 6.0 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 203 | Devout Belt (16696) | 3.1 |  |  | 2.2 | 5.3 | 5.3 | 5.6 | 5.2 | 5.9 | 4.8 | 4.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (53 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mortal King Legguards (278486) | 38.4 |  |  |  | 38.4 | 39.1 | 39.6 | 31.3 | 43.3 | 33.0 | 33.7 | top, current | yes |
| 2 | Justice Legguards (280940) | 32.3 |  |  | 2.1 | 34.4 | 42.8 | 35.3 | 27.9 | 37.5 | 25.7 | 26.3 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Legguards of the Last Stand (278267) | 38.1 |  |  |  | 38.1 | 37.4 | 38.0 | 29.0 | 40.8 | 25.4 | 25.8 | top |  |
| 4 | Legplates of Predatory Instinct (278411) | 29.9 |  |  |  | 29.9 | 40.0 | 30.8 | 26.1 | 31.8 | 24.6 | 25.1 | top |  |
| 5 | Outrider's Chain Leggings (22673) | 27.8 |  |  |  | 27.8 | 38.0 | 29.1 | 21.7 | 33.7 | 21.0 | 21.7 | top |  |
| 6 | Titanic Leggings (22385) | 22.4 |  |  |  | 22.4 | 36.9 | 23.2 | 18.9 | 23.7 | 19.3 | 19.8 | top |  |
| 7 | Justice Legguards (273916) | 27.4 |  |  | 2.1 | 29.5 | 36.7 | 30.3 | 23.9 | 32.2 | 22.1 | 22.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Outrider's Plate Legguards (22651) | 29.7 |  |  |  | 29.7 | 36.3 | 29.9 | 25.1 | 31.8 | 24.0 | 24.6 | top |  |
| 9 | Talusguard Legplates (278920) | 34.0 |  |  |  | 34.0 | 32.3 | 33.8 | 24.6 | 35.7 | 25.6 | 26.1 | top |  |
| 10 | Soulforge Legguards (226988) | 30.8 |  |  | 2.2 | 33.0 | 31.1 | 32.9 | 26.1 | 35.1 | 25.3 | 25.7 | top, guide |  |
| 11 | Dusksong Dungarees (278294) | 28.2 |  |  |  | 28.2 | 30.3 | 29.6 | 22.8 | 34.7 | 23.2 | 23.8 | top |  |
| 12 | Azerothium Legplates (279265) | 30.8 |  |  |  | 30.8 | 31.4 | 31.4 | 25.5 | 34.6 | 23.6 | 24.2 | top, guide |  |
| 13 | Justice Leggings (280927) | 31.3 |  |  | 1.4 | 32.7 | 32.2 | 32.5 | 28.2 | 34.2 | 26.7 | 27.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 14 | Greatbear Legguards (278958) | 27.7 |  |  |  | 27.7 | 28.5 | 28.8 | 20.6 | 33.4 | 20.3 | 20.7 | top |  |
| 15 | Legplates of Vigilance (22328) | 26.9 |  |  |  | 26.9 | 32.2 | 27.2 | 18.9 | 30.3 | 16.9 | 17.3 | top, guide |  |
| 16 | Prestor's Stride (278553) | 23.2 |  |  |  | 23.2 | 31.9 | 24.8 | 18.7 | 28.2 | 17.5 | 18.1 | top |  |
| 17 | Nightsaber Leggings (279488) | 22.3 |  |  |  | 22.3 | 31.5 | 23.7 | 17.8 | 27.7 | 16.3 | 16.9 | top |  |
| 18 | Dreadspun Legwraps (278934) | 19.9 |  |  |  | 19.9 | 31.3 | 20.3 | 17.9 | 21.9 | 16.2 | 16.5 | top |  |
| 19 | Undertow Legplates (278932) | 30.5 |  |  |  | 30.5 | 31.3 | 30.1 | 26.3 | 31.2 | 25.5 | 26.0 | top |  |
| 20 | Overgrowth Leggings (279516) | 23.7 |  |  |  | 23.7 | 30.6 | 24.3 | 21.0 | 25.2 | 19.2 | 19.5 | top |  |
| 21 | Enriched Thorium Leggings (250596) | 28.4 |  |  |  | 28.4 | 27.0 | 28.1 | 22.0 | 30.6 | 19.5 | 19.9 | top, guide |  |
| 22 | Justice Legplates (280933) | 28.5 |  |  | 0.7 | 29.2 | 28.0 | 29.0 | 24.6 | 30.5 | 23.4 | 24.0 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Warmaster Legguards (12935) | 27.3 |  |  |  | 27.3 | 26.0 | 26.8 | 20.7 | 30.3 | 18.0 | 18.3 | top, guide |  |
| 24 | Outrider's Leather Pants (22740) | 24.8 |  |  |  | 24.8 | 27.2 | 25.4 | 19.5 | 30.0 | 18.2 | 18.8 | top |  |
| 25 | Justice Leggings (273908) | 26.5 |  |  | 1.4 | 27.9 | 27.4 | 27.7 | 23.9 | 29.3 | 22.7 | 23.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 26 | Magically Fortified Legguards (284261) | 27.4 |  |  |  | 27.4 | 26.2 | 27.2 | 22.0 | 29.2 | 19.7 | 20.0 | top, guide |  |
| 27 | Wildweave Pants (278389) | 17.0 |  |  |  | 17.0 | 29.1 | 18.0 | 15.6 | 18.6 | 14.2 | 14.4 | top |  |
| 30 | Deathbone Legguards (14623) | 23.8 |  |  | 2.0 | 25.7 | 23.9 | 25.8 | 18.8 | 28.7 | 16.8 | 17.1 | guide |  |
| 31 | Leggings of Ancient Council (278443) | 27.5 |  |  |  | 27.5 | 28.1 | 27.0 | 23.8 | 28.7 | 22.3 | 22.7 | top |  |
| 32 | Legplates of Valor (16732) | 25.5 |  |  | 1.0 | 26.6 | 26.3 | 26.9 | 22.0 | 28.5 | 22.7 | 23.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Legplates of the Eternal Guardian (11927) | 26.2 |  |  |  | 26.2 | 25.7 | 26.1 | 15.1 | 28.2 | 13.0 | 13.4 | guide |  |
| 34 | Wraithplate Leggings (18690) | 25.5 |  |  |  | 25.5 | 23.8 | 25.1 | 20.4 | 27.4 | 18.5 | 19.0 | guide |  |
| 35 | Enchanted Thorium Leggings (12619) | 25.0 |  |  |  | 25.0 | 23.8 | 24.9 | 19.3 | 27.2 | 17.3 | 17.7 | guide |  |
| 38 | Soulforge Legplates (226972) | 23.3 |  |  | 2.2 | 25.5 | 24.7 | 25.7 | 22.4 | 26.6 | 20.9 | 21.3 | top |  |
| 43 | Justice Legplates (273912) | 24.6 |  |  | 0.7 | 25.3 | 24.4 | 25.0 | 21.3 | 26.5 | 20.3 | 20.8 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 45 | Pristine Scorpid Leggings (252606) | 24.7 |  |  |  | 24.7 | 26.3 | 24.3 | 22.1 | 24.6 | 20.7 | 20.9 | top |  |
| 46 | Lightforge Legplates (16728) | 21.6 |  |  | 2.3 | 23.9 | 23.7 | 24.4 | 20.4 | 26.1 | 19.2 | 19.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Handcrafted Mastersmith Leggings (13498) | 23.1 |  |  |  | 23.1 | 22.2 | 23.9 | 19.4 | 24.9 | 20.7 | 21.0 | top |  |
| 53 | Blessed Plate Leggings (250591) | 21.2 |  |  | 2.5 | 23.7 | 22.9 | 23.5 | 20.7 | 24.4 | 19.2 | 19.5 | set partner |  |
| 56 | Savage Gladiator Leggings (11728) | 19.3 |  |  | 1.3 | 20.6 | 21.8 | 21.2 | 17.1 | 23.9 | 15.7 | 16.1 | set partner |  |
| 63 | Soulforge Leggings (226980) | 20.1 |  |  | 2.2 | 22.3 | 21.0 | 22.4 | 19.3 | 23.1 | 18.2 | 18.5 | set partner |  |
| 68 | Beaststalker's Pants (16678) | 17.7 |  |  | 0.9 | 18.7 | 20.6 | 19.7 | 15.0 | 22.6 | 14.1 | 14.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Krol'dok Warplate Legplates (287013) | 19.6 |  |  |  | 19.6 | 18.4 | 19.5 | 14.6 | 21.6 | 12.9 | 13.2 | guide: set not in the sim |  |
| 75 | Imperial Plate Leggings (12429) | 18.6 |  |  | 2.1 | 20.6 | 19.7 | 20.6 | 17.8 | 21.6 | 16.7 | 17.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 77 | Bloodmail Legguards (14612) | 17.2 |  |  | 1.4 | 18.6 | 19.2 | 19.2 | 15.8 | 21.3 | 14.6 | 15.0 | set partner |  |
| 89 | Shadowcraft Pants (16709) | 15.3 |  |  | 0.9 | 16.3 | 18.3 | 17.1 | 12.9 | 20.2 | 11.8 | 12.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Defias Enforcer's Legguards (276746) | 10.6 |  |  |  | 10.6 | 19.6 | 11.8 | 8.1 | 13.6 | 8.0 | 8.4 | unvalued: set not in the sim |  |
| 122 | Magister's Leggings (16687) | 7.9 |  |  | 2.2 | 10.1 | 16.5 | 10.7 | 9.3 | 11.2 | 8.8 | 8.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Kilt of Elements (16668) | 12.9 |  |  | 2.2 | 15.2 | 14.9 | 15.3 | 13.4 | 15.7 | 12.8 | 13.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Stormshroud Pants (15057) | 13.0 |  |  | 0.8 | 13.7 | 14.2 | 12.9 | 9.9 | 15.2 | 9.9 | 10.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 149 | Wildheart Kilt (16719) | 11.1 |  |  | 2.8 | 13.9 | 13.9 | 14.0 | 12.8 | 14.8 | 11.7 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 196 | Dreadmist Leggings (16699) | 9.4 |  |  | 2.2 | 11.6 | 11.6 | 11.6 | 10.7 | 12.4 | 9.6 | 9.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 216 | Devout Skirt (16694) | 7.3 |  |  | 2.2 | 9.5 | 9.4 | 9.6 | 8.8 | 10.2 | 8.0 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (50 of 2207 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Sabatons (280939) | 27.5 |  |  | 2.1 | 29.7 | 28.2 | 30.3 | 24.3 | 32.3 | 24.1 | 24.5 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 2 | Monolith Sabatons (278439) | 25.0 |  |  |  | 25.0 | 31.0 | 25.4 | 19.2 | 27.9 | 17.0 | 17.4 | top |  |
| 3 | Justice Sabatons (273919) | 24.3 |  |  | 2.1 | 26.5 | 25.3 | 27.0 | 21.6 | 28.8 | 21.4 | 21.7 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 4 | Boots of Emerald Lightning (278444) | 18.1 |  |  |  | 18.1 | 28.2 | 19.8 | 14.6 | 22.4 | 14.0 | 14.5 | top |  |
| 5 | Summitrider Footpads (278274) | 14.2 |  |  |  | 14.2 | 27.9 | 15.4 | 12.7 | 15.9 | 12.0 | 12.2 | top |  |
| 6 | Justice Greaves (280926) | 25.5 |  |  | 1.4 | 27.0 | 27.0 | 26.7 | 23.4 | 27.8 | 22.2 | 22.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 7 | Earthshaker Sabatons (278961) | 24.7 |  |  |  | 24.7 | 23.5 | 25.7 | 20.6 | 27.0 | 22.3 | 22.7 | top |  |
| 8 | Ashleaf Treads (278409) | 17.7 |  |  |  | 17.7 | 26.0 | 18.2 | 13.5 | 20.6 | 11.8 | 12.0 | top |  |
| 9 | Depleted Thorium Sabatons (279263) | 25.2 |  |  |  | 25.2 | 24.9 | 25.1 | 22.1 | 26.0 | 20.1 | 20.4 | top, guide |  |
| 10 | Direclaw Greaves (278459) | 24.9 |  |  |  | 24.9 | 25.6 | 24.6 | 21.6 | 25.3 | 20.8 | 21.1 | top |  |
| 11 | Soulforge Sabatons (226991) | 21.2 |  |  | 2.2 | 23.4 | 22.1 | 23.4 | 19.5 | 25.1 | 17.8 | 18.1 | top, guide |  |
| 12 | Rootbreaker Boots (278214) | 22.3 |  |  |  | 22.3 | 22.8 | 22.7 | 18.4 | 24.8 | 17.1 | 17.6 | top |  |
| 13 | Pulsewalker Boots (278919) | 20.6 |  |  |  | 20.6 | 22.6 | 21.0 | 16.0 | 24.5 | 15.4 | 15.9 | top |  |
| 14 | Justice Treads (280932) | 22.6 |  |  | 0.7 | 23.2 | 22.3 | 23.0 | 19.6 | 24.3 | 18.7 | 19.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 15 | Broodweaver's Sabatons (279496) | 23.4 |  |  |  | 23.4 | 22.6 | 23.4 | 20.3 | 24.0 | 18.7 | 19.1 | top |  |
| 16 | Stillwater Striders (278930) | 19.2 |  |  |  | 19.2 | 21.7 | 19.7 | 14.9 | 23.6 | 14.1 | 14.6 | top |  |
| 17 | Justice Greaves (273911) | 21.4 |  |  | 1.4 | 22.8 | 22.8 | 22.5 | 19.6 | 23.6 | 18.9 | 19.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 18 | Defiler's Plate Greaves (20208) | 19.0 |  |  | 1.2 | 20.2 | 20.6 | 20.6 | 16.8 | 22.4 | 15.8 | 16.2 | top |  |
| 19 | Foreststalker Treads (278480) | 18.4 |  |  |  | 18.4 | 20.4 | 18.7 | 14.4 | 22.3 | 13.6 | 14.0 | top |  |
| 20 | Soulforge Warboots (226974) | 19.3 |  |  | 2.2 | 21.5 | 20.8 | 21.6 | 19.0 | 22.2 | 17.7 | 18.0 | top, guide |  |
| 21 | Warder's Sabatons (250563) | 20.4 |  |  |  | 20.4 | 19.7 | 20.2 | 15.4 | 22.0 | 13.5 | 13.7 | top, guide |  |
| 22 | Bloodmail Boots (14616) | 13.0 |  |  | 1.4 | 14.4 | 22.0 | 15.3 | 12.3 | 16.6 | 11.8 | 12.1 | top |  |
| 23 | Ribsteel Footguards (13259) | 19.5 |  |  |  | 19.5 | 19.5 | 19.8 | 16.1 | 21.7 | 14.8 | 15.2 | top |  |
| 24 | Windreaver Greaves (13967) | 12.9 |  |  |  | 12.9 | 21.6 | 14.2 | 10.1 | 16.0 | 9.9 | 10.3 | top |  |
| 25 | Boots of Valor (16734) | 18.7 |  |  | 1.0 | 19.7 | 19.1 | 19.8 | 16.1 | 21.6 | 14.8 | 15.1 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Deathbone Sabatons (14621) | 17.2 |  |  | 2.0 | 19.2 | 17.8 | 19.3 | 14.0 | 21.4 | 12.6 | 12.9 | guide |  |
| 27 | Grovewalker Treads (278211) | 11.9 |  |  |  | 11.9 | 21.2 | 13.2 | 9.5 | 15.0 | 9.2 | 9.6 | top |  |
| 28 | Grimy Metal Boots (18521) | 19.7 |  |  |  | 19.7 | 18.7 | 19.5 | 15.6 | 21.1 | 14.3 | 14.6 | top |  |
| 31 | Justice Treads (273915) | 18.9 |  |  | 0.7 | 19.6 | 18.7 | 19.3 | 16.4 | 20.5 | 15.8 | 16.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 33 | Master Cannoneer Boots (13381) | 19.0 |  |  |  | 19.0 | 18.6 | 19.0 | 14.6 | 20.0 | 13.0 | 13.3 | guide |  |
| 36 | Sapphiron's Scale Boots (13070) | 17.9 |  |  |  | 17.9 | 18.0 | 18.1 | 14.8 | 19.8 | 13.8 | 14.1 | guide |  |
| 38 | Froststride Sabatons (278316) | 18.5 |  |  |  | 18.5 | 17.4 | 18.7 | 15.9 | 19.5 | 14.8 | 15.1 | top |  |
| 41 | Fallen Grove Sabatons (278253) | 18.4 |  |  |  | 18.4 | 17.3 | 18.5 | 15.7 | 19.2 | 14.6 | 14.9 | top |  |
| 43 | Lightforge Boots (16725) | 15.8 |  |  | 2.3 | 18.1 | 17.1 | 18.0 | 15.6 | 19.0 | 14.6 | 14.9 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Defiler's Chain Greaves (20154) | 14.8 |  |  | 1.2 | 16.0 | 16.6 | 16.6 | 13.1 | 18.8 | 12.1 | 12.4 | set partner |  |
| 47 | Savage Gladiator Greaves (11731) | 14.9 |  |  | 1.3 | 16.2 | 17.2 | 16.6 | 13.4 | 18.8 | 12.4 | 12.7 | set partner |  |
| 48 | Beaststalker's Boots (16675) | 14.6 |  |  | 0.9 | 15.5 | 16.9 | 16.2 | 12.3 | 18.7 | 11.5 | 11.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Soulforge Treads (226983) | 15.3 |  |  | 2.2 | 17.4 | 16.3 | 17.5 | 15.1 | 18.1 | 14.3 | 14.6 | set partner |  |
| 58 | Entrenching Boots (22270) | 16.4 |  |  |  | 16.4 | 15.8 | 16.5 | 13.5 | 17.5 | 12.3 | 12.5 | guide |  |
| 63 | Furbolg Berserker's Boots (287033) | 15.9 |  |  |  | 15.9 | 15.3 | 16.7 | 13.2 | 17.1 | 15.2 | 15.4 | top |  |
| 64 | Shadowcraft Boots (16711) | 12.2 |  |  | 0.9 | 13.1 | 17.0 | 14.0 | 10.4 | 16.4 | 9.7 | 10.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Imperial Plate Boots (12426) | 13.6 |  |  | 2.1 | 15.6 | 14.9 | 15.6 | 13.6 | 16.3 | 12.8 | 13.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 77 | Blessed Plate Boots (250587) | 13.0 |  |  | 2.5 | 15.5 | 15.2 | 15.5 | 13.7 | 15.8 | 13.0 | 13.1 | set partner |  |
| 82 | Boots of Elements (16670) | 12.4 |  |  | 2.2 | 14.7 | 15.5 | 14.9 | 12.7 | 15.6 | 12.0 | 12.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Dreadmist Sandals (16704) | 8.7 |  |  | 2.2 | 10.9 | 10.8 | 10.9 | 10.0 | 11.7 | 8.9 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Wildheart Boots (16715) | 6.4 |  |  | 2.8 | 9.2 | 8.9 | 9.2 | 8.4 | 9.8 | 7.8 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 197 | Defias Enforcer's Prowlers (287021) | 8.3 |  |  |  | 8.3 | 8.2 | 8.3 | 7.2 | 9.1 | 6.3 | 6.4 | unvalued: set not in the sim |  |
| 211 | Magister's Boots (16682) | 5.8 |  |  | 2.2 | 8.0 | 8.1 | 8.1 | 7.6 | 8.5 | 6.9 | 7.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 220 | Devout Sandals (16691) | 4.9 |  |  | 2.2 | 7.1 | 6.9 | 7.2 | 6.6 | 7.7 | 6.0 | 6.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 234 | Stormcloth Boots (10039) | 6.2 |  |  |  | 6.2 | 6.2 | 6.1 | 5.5 | 6.6 | 4.8 | 4.9 | unvalued: set not in the sim |  |

## finger (42 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 8.4 |  |  |  | 8.4 | 22.0 | 9.9 | 7.1 | 11.1 | 7.0 | 7.3 | top |  |
| 2 | Gloomrunner's Ring (278426) | 9.4 |  |  |  | 9.4 | 21.5 | 10.7 | 7.6 | 12.4 | 7.2 | 7.5 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 8.1 |  |  |  | 8.1 | 18.0 | 8.8 | 7.5 | 8.8 | 7.0 | 7.1 | top |  |
| 4 | The Uncertain Circle (278945) | 13.8 |  |  |  | 13.8 | 15.5 | 15.2 | 10.7 | 18.0 | 11.9 | 12.1 | top |  |
| 5 | Signet of Darkhallow (278981) | 8.6 |  |  |  | 8.6 | 17.9 | 9.3 | 7.7 | 9.7 | 7.4 | 7.5 | top |  |
| 6 | Cutthroat's Signet (272408) | 7.8 |  |  |  | 7.8 | 16.4 | 8.9 | 6.2 | 10.5 | 5.9 | 6.1 | top, guide |  |
| 7 | Warden's Signet of Vigilance (275984) | 13.2 |  |  |  | 13.2 | 12.6 | 13.9 | 9.1 | 16.3 | 9.9 | 10.0 | top, current | yes |
| 8 | Watcher's Signet of Vigilance (275980) | 12.6 |  |  |  | 12.6 | 12.1 | 13.3 | 8.6 | 15.6 | 9.5 | 9.6 | top |  |
| 9 | Don Julio's Band (19325) | 7.8 |  |  |  | 7.8 | 15.5 | 8.0 | 6.5 | 9.0 | 6.6 | 6.7 | top, guide |  |
| 10 | Ring of Last Light (278311) | 8.5 |  |  |  | 8.5 | 14.9 | 8.6 | 7.2 | 9.6 | 7.1 | 7.3 | top |  |
| 11 | Rune Band of Wizardry (22339) | 7.1 |  |  |  | 7.1 | 14.6 | 7.6 | 6.6 | 7.5 | 6.0 | 6.1 | top, guide |  |
| 12 | Purified Loop (278927) | 12.9 |  |  |  | 12.9 | 13.4 | 12.9 | 10.3 | 14.4 | 8.5 | 8.6 | top |  |
| 13 | Ring of Root and Star (278506) | 11.9 |  |  |  | 11.9 | 11.6 | 12.7 | 9.0 | 14.4 | 10.4 | 10.5 | top |  |
| 14 | Tracker's Signet of Vigilance (275975) | 11.6 |  |  |  | 11.6 | 11.1 | 12.3 | 7.9 | 14.3 | 9.0 | 9.1 | top |  |
| 15 | Warden's Signet of Ferocity (275981) | 6.9 |  |  |  | 6.9 | 14.3 | 7.4 | 6.2 | 8.0 | 5.6 | 5.7 | top, guide |  |
| 16 | Watcher's Signet of Ferocity (275976) | 6.4 |  |  |  | 6.4 | 13.8 | 6.9 | 5.7 | 7.4 | 5.2 | 5.3 | top |  |
| 17 | Nordrassil's Ward (279518) | 11.6 |  |  |  | 11.6 | 11.2 | 11.5 | 8.1 | 13.6 | 6.5 | 6.7 | top |  |
| 18 | Nighthunt Signet (278547) | 11.2 |  |  |  | 11.2 | 12.7 | 11.5 | 9.9 | 12.9 | 8.7 | 8.8 | top |  |
| 19 | Tracker's Signet of Ferocity (275972) | 5.5 |  |  |  | 5.5 | 12.8 | 6.0 | 4.9 | 6.4 | 4.5 | 4.6 | top |  |
| 20 | Basaltus' Seal (278269) | 11.6 |  |  |  | 11.6 | 10.8 | 11.5 | 8.2 | 12.8 | 9.6 | 9.7 | top |  |
| 21 | Ring of Violet Diamonds (278921) | 11.5 |  |  |  | 11.5 | 12.4 | 12.4 | 10.5 | 12.7 | 11.9 | 11.9 | top, current | yes |
| 22 | Warden's Signet of Brilliance (275982) | 11.7 |  |  |  | 11.7 | 12.6 | 11.3 | 10.2 | 12.3 | 9.4 | 9.6 | top, guide |  |
| 23 | Tarnished Elven Ring (18500) | 4.5 |  |  |  | 4.5 | 12.6 | 5.4 | 3.5 | 6.1 | 3.5 | 3.7 | top |  |
| 24 | Band of the Better Half (284716) | 10.5 |  |  |  | 10.5 | 10.7 | 11.4 | 9.0 | 12.4 | 11.0 | 11.0 | top |  |
| 25 | Initiate's Signet of Vigilance (275971) | 10.0 |  |  |  | 10.0 | 9.6 | 10.7 | 6.8 | 12.4 | 8.1 | 8.2 | top |  |
| 26 | Initiate's Signet of Ferocity (275968) | 5.0 |  |  |  | 5.0 | 12.3 | 5.5 | 4.4 | 5.9 | 4.1 | 4.2 | top |  |
| 27 | Venomvessel Ring (280015) | 4.2 |  |  |  | 4.2 | 12.0 | 4.8 | 3.7 | 5.2 | 3.5 | 3.6 | guide |  |
| 28 | Watcher's Signet of Brilliance (275977) | 10.6 |  |  |  | 10.6 | 11.4 | 10.1 | 9.2 | 11.1 | 8.5 | 8.7 | top |  |
| 29 | Blackstone Ring (17713) | 3.8 |  |  |  | 3.8 | 11.3 | 4.4 | 3.5 | 4.6 | 3.3 | 3.4 | guide |  |
| 31 | Drakeclaw Band of Eluding (10795, suffix 1769) | 8.1 |  |  |  | 8.1 | 8.8 | 8.2 | 4.6 | 10.7 | 3.4 | 3.5 | top, guide |  |
| 32 | Myrmidon's Signet (2246) | 8.6 |  |  |  | 8.6 | 9.3 | 8.8 | 7.3 | 10.4 | 6.3 | 6.4 | top |  |
| 33 | Ring of Awareness (272409) | 8.2 |  |  |  | 8.2 | 8.2 | 8.1 | 5.0 | 10.0 | 3.7 | 3.8 | top, guide |  |
| 34 | Don Mauricio's Band of Domination (22433) | 9.3 |  |  |  | 9.3 | 10.0 | 8.9 | 8.0 | 9.9 | 7.5 | 7.6 | top, guide |  |
| 36 | Ring of Feral Hunger (279512) | 9.0 |  |  |  | 9.0 | 9.7 | 9.1 | 8.5 | 9.7 | 7.3 | 7.4 | top |  |
| 38 | Ezra's Seal of Authenticity (276396) | 7.8 |  |  |  | 7.8 | 7.8 | 7.7 | 5.6 | 9.4 | 4.4 | 4.4 | guide |  |
| 39 | Band of the Steadfast Hero (22331) | 7.7 |  |  |  | 7.7 | 7.6 | 7.6 | 5.0 | 9.3 | 3.8 | 3.9 | guide |  |
| 41 | Tracker's Signet of Brilliance (275973) | 8.5 |  |  |  | 8.5 | 9.2 | 8.1 | 7.2 | 9.0 | 6.9 | 7.0 | top |  |
| 45 | Band of Flesh (13373) | 7.1 |  |  |  | 7.1 | 7.2 | 7.1 | 6.0 | 8.3 | 5.2 | 5.3 | guide |  |
| 47 | Naglering (11669) | 6.4 | 0.4 |  |  | 6.8 | 6.5 | 6.8 | 4.6 | 8.0 | 3.8 | 3.9 | guide |  |
| 60 | Ouroboros Ring (260216) | 6.6 |  |  |  | 6.6 | 6.4 | 6.6 | 5.7 | 7.3 | 5.0 | 5.2 | guide |  |
| 73 | Blood of the Martyr (17045) | 6.3 |  |  |  | 6.3 | 6.6 | 6.4 | 5.9 | 6.9 | 5.0 | 5.1 | guide |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 1.2 | 0.6 |  |  | 1.9 | 10.6 | 2.5 | 1.8 | 2.3 | 2.1 | 2.2 | top |  |
| 2 | Seed of Eternity (278208) | 7.6 |  |  |  | 7.6 | 7.3 | 7.5 | 4.1 | 9.5 | 2.8 | 2.9 | top |  |
| 3 | Onyxia Blood Talisman (18406) | 7.2 |  |  |  | 7.2 | 7.3 | 6.8 | 3.6 | 9.2 | 2.2 | 2.2 | top |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 7.2 |  |  |  | 7.2 | 7.0 | 6.8 | 4.0 | 9.1 | 2.6 | 2.5 | top, unvalued: unmodelled use |  |
| 5 | Smolderweb's Eye (13213) | 1.1 |  |  |  | 1.1 | 8.4 | 1.7 | 1.1 | 1.5 | 1.3 | 1.4 | top, guide |  |
| 6 | Infernal Lasso (219345) | 2.4 | 5.6 |  |  | 8.0 | 8.3 | 8.0 | 7.9 | 7.9 | 7.6 | 7.6 | top |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top, current | yes |
| 8 | Defender's Grip Stabilizer (272440) | 6.2 |  |  |  | 6.2 | 6.0 | 6.1 | 2.2 | 8.1 | 1.1 | 1.1 | top, guide |  |
| 9 | Inverted Stopwatch (278975) | 5.7 |  |  |  | 5.7 | 2.9 | 5.6 | -2.4 | 7.6 | 2.5 | 3.0 | top |  |
| 10 | The Hanging Thread (278939) | 6.1 |  |  |  | 6.1 | 6.0 | 6.0 | 6.0 | 7.1 | 4.3 | 4.4 | top |  |
| 11 | Rune of the Guard Captain (19120) | 1.5 |  |  |  | 1.5 | 6.8 | 1.9 | 1.4 | 1.8 | 1.5 | 1.5 | top |  |
| 12 | Blackhand's Breadth (13965) | 3.2 | 3.0 |  |  | 6.2 | 6.7 | 5.9 | 5.4 | 6.5 | 5.8 | 5.8 | top, current | yes |
| 13 | Hand of Justice (11815) | 0.7 | 5.8 |  |  | 6.5 | 6.6 | 6.5 | 6.5 | 6.5 | 6.4 | 6.4 | top |  |
| 14 | Adaptive Combat Assistant (272437) | 4.8 | 0.3 |  |  | 5.1 | 4.9 | 5.9 | 4.0 | 6.3 | 6.5 | 6.5 | top, guide |  |
| 15 | Weakness Analyzer (272438) | 5.5 | -0.6 |  |  | 4.9 | 5.5 | 4.8 | 4.6 | 4.6 | 4.0 | 4.0 | top |  |
| 16 | Briarwood Reed (12930) | 4.6 |  |  |  | 4.6 | 5.1 | 4.5 | 4.4 | 4.4 | 3.8 | 3.8 | top, guide |  |
| 17 | The Lion Horn of Stormwind (14557) | 3.8 |  |  |  | 3.8 | 3.7 | 3.8 | 1.3 | 5.0 | 0.7 | 0.7 | top, guide |  |
| 18 | Jewel of the Guard Captain (270225) | 4.0 |  |  |  | 4.0 | 4.6 | 3.8 | 3.5 | 4.0 | 3.4 | 3.5 | top |  |
| 19 | Smotts' Compass (4130) | 3.6 |  |  |  | 3.6 | 3.5 | 3.4 | 2.0 | 4.5 | 1.3 | 1.3 | top, guide |  |
| 20 | Mark of Tyranny (13966) | 3.6 |  |  |  | 3.6 | 3.5 | 3.4 | 2.0 | 4.5 | 1.3 | 1.3 | top, guide |  |
| 21 | Frostwolf Insignia Rank 3 (17906) | 3.6 |  |  |  | 3.6 | 3.5 | 3.4 | 2.0 | 4.5 | 1.3 | 1.3 | top, unvalued: unmodelled use |  |
| 22 | Frostwolf Insignia Rank 4 (17907) | 3.6 |  |  |  | 3.6 | 3.5 | 3.4 | 2.0 | 4.5 | 1.3 | 1.3 | top, unvalued: unmodelled use |  |
| 23 | Frostwolf Insignia Rank 5 (17908) | 3.6 |  |  |  | 3.6 | 3.5 | 3.4 | 2.0 | 4.5 | 1.3 | 1.3 | top, unvalued: unmodelled use |  |
| 24 | Arena Grand Master (19024) | 3.6 |  |  |  | 3.6 | 3.5 | 3.4 | 2.0 | 4.5 | 1.3 | 1.3 | top, guide: unmodelled use |  |
| 25 | Demon's Blood (10779) | 3.5 |  |  |  | 3.5 | 3.2 | 3.4 | 2.6 | 4.5 | 1.3 | 1.3 | top |  |
| 26 | Darkmoon Card: Heroism (19287) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | 4.3 | top |  |
| 27 | Cannonball Runner (13382) | 0.5 |  |  |  | 0.5 | 4.2 | 0.8 | 0.5 | 0.7 | 0.6 | 0.6 | top, unvalued: unmodelled use |  |
| 28 | Zarla's Snack Pouch (276744) | 3.7 |  |  |  | 3.7 | 4.1 | 3.6 | 3.5 | 3.4 | 3.0 | 3.1 | top |  |
| 29 | Shen'dralar Relic (277559) | 3.6 |  |  |  | 3.6 | 3.2 | 3.5 | 3.4 | 4.0 | 2.4 | 2.5 | top, guide |  |
| 30 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top, guide |  |
| 31 | Defiler's Talisman (20072) | 3.4 |  |  |  | 3.4 | 3.2 | 3.3 | 2.9 | 3.9 | 2.4 | 2.4 | top, unvalued: unmodelled use |  |
| 32 | Relentless Raider's Seal (272060) | 3.4 |  |  |  | 3.4 | 3.1 | 3.4 | 3.1 | 3.9 | 2.3 | 2.4 | top |  |
| 35 | Mark of the Chosen (17774) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | top |  |
| 36 | Defiler's Talisman (21115) | 2.8 |  |  |  | 2.8 | 2.6 | 2.8 | 2.4 | 3.3 | 2.0 | 2.0 | unvalued: unmodelled use |  |
| 38 | Force of Will (11810) | 1.9 | 0.6 |  |  | 2.5 | 2.4 | 2.5 | 1.2 | 3.0 | 0.9 | 0.9 | guide |  |
| 39 | Everlook Pathcarver (274759) | 0.5 | 2.5 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 2.8 | 2.8 | 2.9 | top |  |
| 40 | Guardian Talisman (1490) | 2.5 |  |  |  | 2.5 | 2.4 | 2.5 | 2.2 | 2.9 | 1.8 | 1.8 | guide |  |
| 41 | Ultra-Flash Shadow Reflector (18639) | 2.1 |  |  |  | 2.1 | 1.8 | 2.1 | 2.6 | 2.7 | 1.3 | 1.3 | unvalued: unmodelled use |  |
| 44 | Heart of Wyrmthalak (22321) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | top, guide |  |
| 45 | Bolt's Charged Eyeball (280032) | 0.0 | 2.6 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | top |  |
| 46 | Everlook Delivery Bot (274760) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | 2.4 | top |  |
| 52 | Glimmering Mithril Insignia (10418) | 2.0 |  |  |  | 2.0 | 1.8 | 2.0 | 1.6 | 2.0 | 1.6 | 1.7 | unvalued: unmodelled use |  |
| 58 | Smoking Heart of the Mountain (11811) | 0.9 |  |  |  | 0.9 | 0.8 | 0.9 | 1.1 | 1.1 | 0.5 | 0.6 | guide |  |
| 66 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | 0.3 | 0.2 | 0.2 | 0.3 | unvalued: unmodelled use |  |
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
| 1 | Blade of Necromancy (22332) | 21.9 |  | 7.5 |  | 29.4 | 32.1 | 29.1 | 28.6 | 28.4 | 25.9 | 25.9 | top, guide |  |
| 2 | Hand of Edward the Odd (2243) | 27.3 |  |  |  | 27.3 | 30.6 | 27.1 | 26.4 | 26.3 | 23.1 | 23.0 | top, current | yes |
| 3 | Flurry Axe (871) | 0.0 | 16.2 | 11.9 |  | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | 28.1 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 18.1 |  | 0.4 |  | 18.4 | 20.2 | 18.2 | 17.5 | 18.1 | 15.3 | 15.3 | top, guide |  |
| 5 | Hanzo Sword (8190) | 0.0 | 0.1 | 12.7 |  | 12.8 | 12.8 | 12.8 | 12.8 | 12.8 | 12.8 | 12.8 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 15.1 |  | -4.1 |  | 11.0 | 12.5 | 10.8 | 10.2 | 10.7 | 8.3 | 8.3 | top |  |
| 7 | Eluvi'tor (284042) | 0.0 |  | 10.3 |  | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | top |  |
| 8 | The Jaw Breaker (22322) | 3.5 |  | 5.4 |  | 9.0 | 9.5 | 8.6 | 8.1 | 9.2 | 8.5 | 8.5 | top |  |
| 9 | Grave Scepter (15863) | 13.9 |  | -6.8 |  | 7.2 | 8.8 | 7.1 | 6.7 | 6.7 | 5.0 | 5.0 | top, guide |  |
| 10 | Masterwork Stormhammer (12794) | 0.0 | 2.3 | 6.0 |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 11 | Bone Slicing Hatchet (18737) | 5.6 |  | -0.5 |  | 5.2 | 6.4 | 5.6 | 3.8 | 7.1 | 3.4 | 3.6 | top |  |
| 12 | Swiftstrike Cudgel (11964) | 2.5 |  | -1.7 |  | 0.8 | 7.1 | 1.4 | 0.3 | 1.8 | 0.4 | 0.5 | top |  |
| 13 | Soul Breaker (13408) | 0.0 | 4.1 | 2.8 |  | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | 6.9 | top |  |
| 14 | Silent Fang (13953) | 0.0 |  | 5.5 |  | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | top, unvalued: unmodelled chance on hit |  |
| 15 | Eventide Blade (278221) | 33.0 |  | -31.7 |  | 1.3 | 5.4 | 0.6 | -0.6 | 0.3 | -3.9 | -3.8 | top |  |
| 16 | Riftbite (278665) | 0.0 |  | 2.1 |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | top |  |
| 17 | Amalgamation Splitter (280207) | 7.1 |  | -9.0 |  | -2.0 | -0.7 | -1.5 | -3.5 | 0.3 | -4.2 | -4.0 | top |  |
| 18 | Beastbreaker (278222) | 3.0 |  | -4.7 |  | -1.8 | -1.7 | -1.8 | -2.1 | -1.4 | -2.5 | -2.5 | top |  |
| 19 | Talon of Tor'Rel (280012) | 2.3 |  | -5.8 |  | -3.5 | -3.4 | -3.5 | -3.7 | -3.3 | -4.1 | -4.1 | top |  |
| 20 | Mirah's Song (15806) | 4.2 |  | -8.7 |  | -4.5 | -3.4 | -4.2 | -5.3 | -3.3 | -5.6 | -5.5 | top |  |
| 23 | Linken's Sword of Mastery (11902) | 0.0 | 7.1 | -12.3 |  | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | -5.2 | top |  |
| 26 | Iceblade Hacker (13952) | 0.0 | 39.4 | -46.1 |  | -6.7 | -6.7 | -6.7 | -6.7 | -6.7 | -6.7 | -6.7 | guide |  |
| 31 | Fist of Stone (17733) | 3.1 |  | -13.6 |  | -10.5 | -10.7 | -10.6 | -11.0 | -10.0 | -11.5 | -11.4 | unvalued: unmodelled chance on hit |  |
| 38 | Fist of Stone (17943) | 0.8 |  | -13.9 |  | -13.1 | -13.2 | -13.1 | -13.3 | -13.1 | -13.3 | -13.2 | unvalued: unmodelled chance on hit |  |
| 47 | Hammer of the Fallen Thane (227935) | 22.0 |  | -42.8 |  | -20.8 | -18.5 | -21.0 | -21.7 | -21.3 | -24.4 | -24.4 | guide: unmodelled chance on hit |  |
| 48 | Greenhammer (279261) | 7.0 |  | -33.6 |  | -26.6 | -18.7 | -25.8 | -27.8 | -24.5 | -28.2 | -28.0 | guide |  |
| 49 | Mastersmith's Hammer (18048) | 24.5 |  | -53.3 |  | -28.8 | -19.1 | -28.5 | -30.1 | -28.8 | -32.7 | -32.6 | guide |  |
| 51 | Fist of the Damned (10804) | 1.0 |  | -20.7 |  | -19.8 | -19.8 | -19.8 | -20.4 | -19.5 | -20.6 | -20.5 | unvalued: unmodelled chance on hit |  |
| 56 | Ironwood Blade (279259) | 5.5 |  | -34.1 |  | -28.6 | -21.3 | -28.1 | -29.2 | -27.6 | -29.5 | -29.4 | guide |  |
| 61 | Jang'thraze the Protector (9380) | 0.0 |  | -23.4 |  | -23.4 | -23.4 | -23.4 | -23.4 | -23.4 | -23.4 | -23.4 | unvalued: unmodelled use, chance on hit |  |
| 62 | Jang'thraze the Protector (11086) | 0.0 |  | -23.4 |  | -23.4 | -23.4 | -23.4 | -23.4 | -23.4 | -23.4 | -23.4 | unvalued: unmodelled use, chance on hit |  |
| 71 | Elderwild Construction Hammer (281586) | 22.8 |  | -51.5 |  | -28.6 | -26.3 | -28.8 | -29.6 | -29.0 | -32.5 | -32.5 | guide |  |
| 79 | Arbiter's Blade (11784) | 21.2 |  | -56.7 |  | -35.6 | -28.4 | -35.4 | -36.6 | -35.6 | -38.9 | -38.9 | guide |  |
| 123 | Serenity (12781) | 0.0 |  | -48.6 |  | -48.6 | -48.6 | -48.6 | -48.6 | -48.6 | -48.6 | -48.6 | unvalued: unmodelled chance on hit |  |
| 135 | Mass of McGowan (13006) | 4.2 |  | -58.8 |  | -54.6 | -54.5 | -54.6 | -55.0 | -54.1 | -55.6 | -55.6 | guide |  |
| 154 | Demonfork (12621) | 0.0 |  | -62.8 |  | -62.8 | -62.8 | -62.8 | -62.8 | -62.8 | -62.8 | -62.8 | unvalued: unmodelled chance on hit |  |

## offhand (55 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 74.1 |  |  |  | 74.1 | 74.1 | 74.5 | 60.6 | 73.7 | 65.0 | 66.3 | top, top shield, current | yes |
| 2 | Bulwark of Lost Seasons (278216) | 71.8 |  |  |  | 71.8 | 63.7 | 71.5 | 55.9 | 72.3 | 60.0 | 61.3 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 70.8 |  |  |  | 70.8 | 63.2 | 70.4 | 54.7 | 72.0 | 57.6 | 58.9 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 70.0 |  |  |  | 70.0 | 63.3 | 69.4 | 56.5 | 69.7 | 60.7 | 62.0 | top, top shield, guide |  |
| 5 | The Immovable Object (19321) | 63.1 |  |  |  | 63.1 | 55.4 | 62.9 | 50.4 | 62.2 | 57.2 | 58.4 | top, top shield, guide |  |
| 6 | Draconian Deflector (12602) | 59.2 |  |  |  | 59.2 | 52.6 | 59.0 | 45.3 | 59.9 | 48.6 | 49.6 | top, top shield, guide |  |
| 7 | Draconian Aegis of the Legion (22336) | 59.9 |  |  |  | 59.9 | 54.1 | 59.7 | 48.9 | 59.0 | 52.4 | 53.4 | top, top shield, guide |  |
| 8 | Bloodfur Bulwark (280063) | 59.5 |  |  |  | 59.5 | 54.1 | 59.4 | 44.8 | 58.7 | 49.5 | 50.5 | top, top shield, guide |  |
| 9 | Barrier Shield (18499) | 59.4 |  |  |  | 59.4 | 53.7 | 59.2 | 44.4 | 57.9 | 50.6 | 51.6 | top, top shield, guide |  |
| 10 | Intricately Runed Shield (18696) | 59.0 |  |  |  | 59.0 | 52.1 | 58.8 | 47.3 | 57.8 | 53.7 | 54.8 | top, top shield, guide |  |
| 11 | Masterwork Shield of Blocking (10271, suffix 1678) | 59.0 |  |  |  | 59.0 | 55.9 | 58.9 | 41.9 | 58.1 | 44.3 | 45.2 | top, top shield |  |
| 12 | Hyperion Shield of Blocking (10367, suffix 1678) | 59.0 |  |  |  | 59.0 | 55.9 | 58.9 | 41.9 | 58.1 | 44.3 | 45.2 | top, top shield |  |
| 12 | Hyperion Shield of Magic (10367, suffix 990400) | 54.1 |  |  |  | 54.1 | 49.0 | 53.9 | 44.2 | 52.9 | 47.7 | 48.6 | top |  |
| 13 | Exalted Shield of Blocking (14982, suffix 1678) | 59.0 |  |  |  | 59.0 | 55.9 | 58.9 | 41.9 | 58.1 | 44.3 | 45.2 | top, top shield |  |
| 13 | Exalted Shield of Magic (14982, suffix 990400) | 54.1 |  |  |  | 54.1 | 49.0 | 53.9 | 44.2 | 52.9 | 47.7 | 48.6 | top |  |
| 14 | Skullflame Shield (1168) | 55.8 | 2.6 |  |  | 58.4 | 51.7 | 58.3 | 47.7 | 57.6 | 51.5 | 52.5 | top, top shield, guide |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1678) | 58.2 |  |  |  | 58.2 | 55.2 | 58.1 | 41.3 | 57.3 | 43.6 | 44.5 | top, top shield |  |
| 16 | Darrowshire Strongguard (14002) | 57.4 |  |  |  | 57.4 | 50.8 | 57.2 | 45.0 | 57.3 | 48.5 | 49.6 | top, guide |  |
| 17 | Antique Bulwark (281637) | 55.9 |  |  |  | 55.9 | 49.8 | 55.7 | 43.2 | 56.7 | 46.0 | 47.0 | top |  |
| 18 | Plague Defiled Buckler (276456) | 56.5 |  |  |  | 56.5 | 50.9 | 56.3 | 46.0 | 55.7 | 49.3 | 50.4 | top, top shield |  |
| 19 | Raptorscale Bulwark (280014) | 56.4 |  |  |  | 56.4 | 50.5 | 56.1 | 45.2 | 55.9 | 48.9 | 50.0 | top |  |
| 20 | Avalanchion's Stony Hide (18673) | 56.3 |  |  |  | 56.3 | 49.6 | 56.1 | 45.1 | 55.8 | 50.0 | 51.1 | top |  |
| 21 | Triumphant Shield of the Monkey (15687, suffix 614) | 55.0 |  |  |  | 55.0 | 50.1 | 55.2 | 43.9 | 56.0 | 47.4 | 48.5 | top |  |
| 22 | Rattlecage Buckler (14528) | 55.7 |  |  |  | 55.7 | 49.5 | 55.7 | 45.4 | 55.4 | 48.7 | 49.7 | top, top shield |  |
| 23 | Sacred Protector (16998) | 55.7 |  |  |  | 55.7 | 49.2 | 55.7 | 44.9 | 55.6 | 48.6 | 49.6 | top, guide |  |
| 24 | Dreadguard's Protector (18756) | 55.5 |  |  |  | 55.5 | 49.8 | 55.4 | 45.0 | 54.9 | 48.8 | 49.8 | top |  |
| 25 | Demon Guard of Blocking (10366, suffix 1675) | 55.2 |  |  |  | 55.2 | 51.7 | 55.1 | 40.3 | 54.3 | 42.9 | 43.8 | top |  |
| 29 | Argent Defender (13243) | 54.7 |  |  |  | 54.7 | 48.3 | 54.6 | 43.9 | 54.2 | 47.8 | 48.8 | guide |  |
| 30 | Observer's Shield (18485) | 53.6 |  |  |  | 53.6 | 54.7 | 54.2 | 43.3 | 53.7 | 47.4 | 48.5 | top, top shield, guide |  |
| 31 | Heroic Guard of Blocking (15887, suffix 1675) | 54.6 |  |  |  | 54.6 | 51.2 | 54.5 | 39.8 | 53.7 | 42.4 | 43.3 | top |  |
| 33 | Petrified Bark Shield (18352) | 54.5 |  |  |  | 54.5 | 47.6 | 54.3 | 43.3 | 52.9 | 50.2 | 51.3 | top, top shield |  |
| 34 | Rhombeard Protector (13205) | 54.3 |  |  |  | 54.3 | 48.6 | 54.3 | 44.2 | 53.4 | 47.9 | 48.9 | top |  |
| 37 | Garrett Family Crest (13083) | 53.2 |  |  |  | 53.2 | 47.5 | 53.3 | 42.5 | 53.0 | 46.7 | 47.8 | guide |  |
| 48 | Blackskull Shield (1169) | 51.0 |  |  |  | 51.0 | 45.4 | 51.7 | 40.8 | 51.5 | 46.2 | 47.1 | guide |  |
| 92 | Therazane's Touch (19315) | 8.8 |  |  |  | 8.8 | 9.9 | 8.7 | 8.5 | 8.4 | 7.4 | 7.4 | top held |  |
| 93 | Skull of Burning Shadows (13524) | 2.1 |  |  |  | 2.1 | 9.2 | 2.6 | 2.2 | 2.8 | 1.8 | 1.9 | top held |  |
| 94 | Ancient Cornerstone Grimoire (17067) | 8.5 |  |  |  | 8.5 | 9.1 | 8.6 | 8.1 | 8.9 | 7.0 | 7.0 | top held, unvalued: unmodelled use |  |
| 95 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 6.7 |  |  |  | 6.7 | 7.6 | 7.0 | 5.3 | 8.6 | 4.6 | 4.8 | top held |  |
| 96 | Master's Rod of the Monkey (15942, suffix 614) | 6.7 |  |  |  | 6.7 | 7.6 | 7.0 | 5.3 | 8.6 | 4.6 | 4.8 | top held |  |
| 97 | Eternal Rod of the Monkey (15989, suffix 614) | 6.7 |  |  |  | 6.7 | 7.6 | 7.0 | 5.3 | 8.6 | 4.6 | 4.8 | top held |  |
| 98 | Despair's End (278405) | 7.4 |  |  |  | 7.4 | 7.5 | 7.5 | 6.8 | 8.2 | 5.8 | 5.8 | top held |  |
| 99 | Tome of the Lost (22253) | 7.6 |  |  |  | 7.6 | 8.2 | 7.6 | 7.2 | 7.9 | 6.2 | 6.2 | top held |  |
| 100 | Tome of the Darkspear Prophecy (272087) | 7.1 |  |  |  | 7.1 | 7.1 | 7.1 | 6.4 | 7.9 | 5.4 | 5.5 | top held |  |
| 102 | Bonecaster's Star of the Monkey (15986, suffix 611) | 6.1 |  |  |  | 6.1 | 6.9 | 6.4 | 4.8 | 7.9 | 4.2 | 4.3 | top held |  |
| 103 | Astral Orb of the Monkey (15987, suffix 611) | 6.1 |  |  |  | 6.1 | 6.9 | 6.4 | 4.8 | 7.9 | 4.2 | 4.3 | top held |  |
| 105 | Scepter of Interminable Focus (22329) | 3.6 |  |  |  | 3.6 | 7.7 | 3.7 | 2.8 | 4.2 | 3.3 | 3.4 | top held |  |
| 107 | Brightly Glowing Stone (18523) | 7.0 |  |  |  | 7.0 | 7.1 | 6.9 | 6.3 | 7.5 | 5.3 | 5.4 | top held |  |
| 108 | Faintly Glowing Orb (279912) | 7.0 |  |  |  | 7.0 | 7.2 | 6.9 | 6.3 | 7.4 | 5.4 | 5.4 | top held |  |
| 109 | Spirit of Aquementas (11904) | 6.4 |  |  |  | 6.4 | 7.2 | 6.3 | 6.1 | 6.1 | 5.4 | 5.4 | top held |  |
| 110 | Lei of the Lifegiver (19312) | 6.7 |  |  |  | 6.7 | 6.7 | 6.6 | 6.1 | 7.1 | 5.2 | 5.3 | top held |  |
| 117 | Obsidian Bauble (18316) | 6.1 |  |  |  | 6.1 | 6.8 | 5.9 | 5.6 | 6.2 | 5.2 | 5.2 | top held |  |
| 133 | Furbolg Medicine Pouch (16768) | 2.8 |  |  |  | 2.8 | 2.6 | 2.8 | 2.4 | 3.3 | 2.0 | 2.0 | unvalued: unmodelled use |  |
| 137 | Book of the Dead (13353) | 2.1 |  |  |  | 2.1 | 1.9 | 2.2 | 1.9 | 2.8 | 1.6 | 1.6 | unvalued: unmodelled use |  |
| 143 | Testament of Hope (13315) | 1.8 |  |  |  | 1.8 | 2.1 | 1.8 | 1.8 | 1.7 | 1.5 | 1.5 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -5.0 |  |  |  | -5.0 | -6.5 | -5.4 | -3.6 | -6.8 | -3.3 | -3.5 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 4.3 |  |  |  | 4.3 | 3.3 | 4.2 | 3.0 | 3.7 | 6.6 | 6.6 | top, guide | yes |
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

