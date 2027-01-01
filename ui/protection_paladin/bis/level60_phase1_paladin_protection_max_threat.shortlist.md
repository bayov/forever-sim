# Shortlist: paladin_protection_max_threat

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1106ea3c5dbf132e95f2`, in 6m56s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.1% (above 8% hit), Defense 366.0 (below 440 Defense), miss+dodge+parry+block 51.3% (below uncrushable).

Final set: hit 8.6% (above 8% hit), Defense 366.0 (below 440 Defense), miss+dodge+parry+block 51.3% (below uncrushable).

Weights per point (the six largest):

- current: Crit 2.5133, Expertise 2.3518, Hit 1.2557, MeleeHaste 1.1048, Parry 0.4384, Dodge 0.3184
- below 8% hit: Hit 5.6084, Expertise 2.4552, Crit 1.9138, MeleeHaste 1.7665, Parry 0.6613, Dodge 0.4619
- above 8% hit: Expertise 2.7869, Crit 2.5134, Hit 1.2819, MeleeHaste 1.2684, Parry 0.6628, Dodge 0.5949
- below 440 Defense: Expertise 2.3285, Crit 1.8686, Parry 1.4323, SpellHaste -1.2656, Dodge 1.0156, Hit 0.9660
- above 440 Defense: Expertise 3.0204, MeleeHaste 1.8286, Crit 1.7852, Parry 1.7818, Dodge 1.5035, Block 1.3981
- below uncrushable: Crit 1.7665, SpellHaste -1.1909, Hit 0.9372, Expertise 0.6836, Dodge 0.5408, Parry 0.5344
- above uncrushable: Crit 1.7404, SpellHaste -1.2112, Hit 0.9458, Parry 0.7711, Expertise 0.6400, Dodge 0.6126

## head (50 of 2530 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 15.1 |  |  |  | 15.1 | 24.4 | 15.0 | 13.7 | 15.1 | 12.3 | 12.0 | top, guide |  |
| 2 | Lionheart Helm (12640) | 14.4 |  |  |  | 14.4 | 21.4 | 14.5 | 11.8 | 12.4 | 10.9 | 10.6 | top, guide |  |
| 3 | Starsong Circlet (278457) | 11.8 |  |  |  | 11.8 | 20.0 | 11.7 | 10.6 | 12.7 | 9.3 | 8.8 | top |  |
| 4 | Hood of Fractured Halls (278972) | 11.5 |  |  |  | 11.5 | 19.6 | 11.8 | 10.7 | 12.3 | 8.6 | 8.2 | top |  |
| 5 | Crown of the Crescent Hunt (278302) | 13.1 |  |  |  | 13.1 | 19.3 | 13.6 | 12.5 | 14.1 | 9.5 | 9.0 | top |  |
| 6 | Justice Greathelm (280937) | 14.4 |  |  | 0.9 | 15.3 | 15.4 | 15.5 | 16.0 | 19.2 | 12.2 | 11.4 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 7 | Helm of the Unbreakable (278315) | 15.9 |  |  |  | 15.9 | 15.2 | 16.6 | 15.1 | 17.9 | 10.4 | 9.6 | top |  |
| 8 | Vanguard Greathelm (279490) | 16.4 |  |  |  | 16.4 | 16.1 | 16.3 | 15.4 | 17.6 | 12.8 | 11.9 | top |  |
| 9 | Helm of the Executioner (22411) | 11.4 |  |  |  | 11.4 | 17.1 | 11.3 | 9.9 | 11.3 | 8.8 | 8.2 | top, guide |  |
| 10 | Helm of the Murkwatch (278417) | 11.7 |  |  |  | 11.7 | 16.9 | 11.5 | 10.5 | 12.1 | 9.3 | 8.7 | top |  |
| 11 | Mask of Festering Madness (278237) | 11.0 |  |  |  | 11.0 | 16.9 | 11.4 | 10.4 | 12.0 | 8.0 | 7.6 | top |  |
| 12 | Greathelm of the Colossus (278258) | 13.2 |  |  |  | 13.2 | 16.9 | 13.0 | 11.7 | 13.1 | 10.4 | 9.6 | top |  |
| 13 | Helm of the Empty Vessel (278432) | 15.9 |  |  |  | 15.9 | 15.7 | 16.2 | 14.5 | 16.7 | 11.2 | 10.4 | top |  |
| 14 | Mask of the Unforgiven (13404) | 8.8 |  |  |  | 8.8 | 16.6 | 8.9 | 7.5 | 8.8 | 6.3 | 6.0 | top |  |
| 15 | Judgement Crown (16955) | 16.4 |  |  |  | 16.4 | 16.4 | 16.1 | 14.6 | 16.6 | 13.1 | 12.4 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 16 | Thaloruun, Crown of the Wild King (278488) | 15.7 |  |  |  | 15.7 | 15.7 | 16.4 | 14.5 | 16.2 | 10.6 | 10.1 | top |  |
| 17 | Soulforge Greathelm (226976) | 13.9 |  |  | 1.2 | 15.1 | 14.2 | 14.9 | 13.3 | 14.3 | 12.0 | 11.3 | top |  |
| 18 | Crown of the Hollow Queen (278615) | 9.6 |  |  |  | 9.6 | 14.5 | 9.5 | 8.7 | 10.5 | 7.7 | 7.2 | top |  |
| 19 | Soulforge Faceguard (226989) | 12.5 |  |  | 1.2 | 13.7 | 13.0 | 13.6 | 12.6 | 14.4 | 10.7 | 9.9 | top, guide |  |
| 20 | Justice Crown (280930) | 14.0 |  |  | 0.2 | 14.1 | 14.0 | 13.9 | 12.8 | 14.3 | 11.4 | 10.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 21 | Roostkeeper's Visage (278273) | 11.4 |  |  |  | 11.4 | 11.4 | 12.0 | 11.3 | 14.0 | 7.5 | 6.8 | top |  |
| 22 | Enriched Thorium Helm (250597) | 12.6 |  |  |  | 12.6 | 12.4 | 12.7 | 12.1 | 13.8 | 9.8 | 9.2 | top, guide |  |
| 23 | Crown of Vigilance (278451) | 13.7 |  |  |  | 13.7 | 12.3 | 13.5 | 11.7 | 12.7 | 10.4 | 9.7 | top |  |
| 24 | Outlaw's Collar (279253) | 13.1 |  |  |  | 13.1 | 12.4 | 13.3 | 11.9 | 13.2 | 9.5 | 8.8 | top |  |
| 25 | Blue Dragonscale Helm (252604) | 8.5 |  |  |  | 8.5 | 13.2 | 8.4 | 7.6 | 8.4 | 6.8 | 6.7 | top |  |
| 26 | Crown of the Blackmaw (278960) | 13.1 |  |  |  | 13.1 | 11.8 | 13.0 | 11.4 | 12.4 | 10.1 | 9.4 | top |  |
| 27 | Soulforge Crown (226981) | 11.9 |  |  | 1.2 | 13.1 | 11.8 | 12.9 | 11.4 | 12.2 | 10.3 | 9.7 | top |  |
| 29 | Mask of the Dreadmother (278936) | 10.6 |  |  |  | 10.6 | 11.0 | 11.0 | 10.8 | 12.7 | 7.6 | 7.1 | top |  |
| 31 | Helm of Valor (16731) | 11.5 |  |  | 0.6 | 12.1 | 11.6 | 12.1 | 11.2 | 12.5 | 9.4 | 8.7 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Justice Headpiece (280936) | 11.7 |  |  | 0.4 | 12.0 | 11.3 | 11.8 | 10.8 | 12.1 | 9.6 | 8.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 33 | Grand Crusader's Helm (18718) | 11.8 |  |  |  | 11.8 | 11.7 | 11.7 | 10.6 | 12.1 | 9.5 | 8.9 | top, guide |  |
| 37 | Blessed Plate Helm (250593) | 10.0 |  |  | 1.6 | 11.6 | 11.8 | 11.5 | 10.9 | 11.7 | 9.8 | 9.4 | top |  |
| 39 | Lightforge Helm (16727) | 10.2 |  |  | 1.3 | 11.5 | 10.9 | 11.5 | 10.5 | 11.6 | 9.0 | 8.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Enchanted Thorium Helm (12620) | 10.5 |  |  |  | 10.5 | 9.8 | 10.6 | 10.0 | 11.5 | 7.8 | 7.2 | guide |  |
| 42 | The Black Helm (276071) | 10.2 |  |  |  | 10.2 | 9.5 | 10.3 | 9.7 | 11.2 | 7.6 | 7.0 | guide |  |
| 45 | Hyperion Helm of the Monkey (10388, suffix 635) | 10.1 |  |  |  | 10.1 | 9.9 | 10.3 | 9.6 | 10.6 | 7.5 | 7.0 | guide |  |
| 48 | Savage Gladiator Helm (11729) | 8.9 |  |  | 1.0 | 9.9 | 9.8 | 10.0 | 9.4 | 10.6 | 7.7 | 7.1 | set partner |  |
| 53 | Beaststalker's Cap (16677) | 9.1 |  |  | 0.5 | 9.6 | 9.7 | 9.8 | 9.2 | 10.3 | 7.1 | 6.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 8.6 |  |  |  | 8.6 | 7.8 | 8.8 | 8.3 | 9.6 | 6.4 | 5.9 | guide |  |
| 69 | Shadowcraft Cap (16707) | 8.0 |  |  | 0.5 | 8.5 | 8.9 | 8.8 | 8.4 | 9.5 | 6.4 | 5.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Imperial Plate Helm (12427) | 8.2 |  |  | 1.2 | 9.4 | 8.8 | 9.3 | 8.6 | 9.4 | 7.7 | 7.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 83 | Coif of Elements (16667) | 7.3 |  |  | 1.3 | 8.6 | 8.5 | 8.4 | 7.8 | 8.6 | 7.0 | 6.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Defias Enforcer's Mask (287019) | 7.3 |  |  |  | 7.3 | 7.3 | 7.6 | 6.8 | 8.2 | 4.6 | 4.1 | unvalued: set not in the sim |  |
| 139 | Dreadmist Mask (16698) | 5.2 |  |  | 1.2 | 6.3 | 6.5 | 6.2 | 5.8 | 6.7 | 5.2 | 4.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | The Postmaster's Band (13390) | 4.7 |  |  | 1.3 | 5.9 | 6.2 | 5.8 | 5.4 | 6.2 | 4.9 | 4.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Wildheart Cowl (16720) | 4.2 |  |  | 1.5 | 5.7 | 5.6 | 5.6 | 5.1 | 5.7 | 4.7 | 4.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Magister's Crown (16686) | 4.1 |  |  | 1.2 | 5.2 | 5.4 | 5.1 | 4.7 | 5.4 | 4.3 | 4.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Devout Crown (16693) | 3.8 |  |  | 1.2 | 4.9 | 4.9 | 4.8 | 4.4 | 5.1 | 4.0 | 3.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 229 | Twilight Cultist Cowl (20408) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | 0.5 | 0.5 | 0.5 | 0.4 | unvalued: set not in the sim |  |
| 230 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (35 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 5.6 |  |  |  | 5.6 | 12.9 | 5.8 | 5.2 | 6.1 | 4.0 | 3.8 | top |  |
| 2 | King's Covenant (278495) | 5.8 |  |  |  | 5.8 | 11.5 | 5.8 | 5.4 | 6.2 | 4.9 | 4.8 | top |  |
| 3 | Skywarden Pendant (278298) | 5.6 |  |  |  | 5.6 | 10.0 | 5.8 | 5.1 | 5.7 | 3.9 | 3.8 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 6.1 |  |  |  | 6.1 | 10.0 | 6.2 | 5.2 | 5.7 | 4.4 | 4.2 | top |  |
| 5 | Locket of Forbidden Love (279498) | 9.2 |  |  |  | 9.2 | 8.7 | 9.8 | 8.2 | 9.3 | 5.5 | 5.3 | top, current |  |
| 6 | Horn of Ve'han (275736) | 3.6 |  |  |  | 3.6 | 9.2 | 3.7 | 3.4 | 4.3 | 2.5 | 2.4 | top, guide |  |
| 7 | Gorget of Remorse (278475) | 6.6 |  |  |  | 6.6 | 9.0 | 7.0 | 6.2 | 7.7 | 3.9 | 3.6 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 3.7 |  |  |  | 3.7 | 8.3 | 3.7 | 3.3 | 4.0 | 2.9 | 2.8 | top, guide |  |
| 9 | Star of Mystaria (12103) | 2.6 |  |  |  | 2.6 | 8.2 | 2.6 | 2.1 | 2.7 | 1.9 | 1.8 | top |  |
| 10 | Great Bear's Mark (278323) | 6.2 |  |  |  | 6.2 | 6.4 | 6.7 | 6.2 | 7.8 | 3.5 | 3.2 | top |  |
| 11 | Pendant of Celerity (22340) | 3.0 |  |  |  | 3.0 | 7.7 | 3.2 | 2.8 | 3.3 | 2.1 | 2.1 | top |  |
| 12 | Beads of Ogre Might (22150) | 3.0 |  |  |  | 3.0 | 7.5 | 3.0 | 2.6 | 3.1 | 2.4 | 2.3 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 3.0 |  |  |  | 3.0 | 7.3 | 3.0 | 2.6 | 3.3 | 2.3 | 2.1 | top |  |
| 14 | Shockseed Amulet (278546) | 6.9 |  |  |  | 6.9 | 6.6 | 6.8 | 6.0 | 6.9 | 5.3 | 5.0 | top |  |
| 15 | Sentimental Locket (276740) | 2.3 |  |  |  | 2.3 | 6.7 | 2.3 | 1.7 | 2.3 | 1.8 | 1.7 | top |  |
| 16 | Amulet of the Darkmoon (19491) | 5.5 |  |  |  | 5.5 | 6.2 | 5.8 | 5.6 | 6.4 | 4.0 | 3.8 | top |  |
| 17 | Oath of Elune (278538) | 4.1 |  |  |  | 4.1 | 4.2 | 4.4 | 4.8 | 6.2 | 3.2 | 3.0 | top |  |
| 18 | Whisperchain Amulet (278453) | 6.1 |  |  |  | 6.1 | 5.6 | 6.0 | 4.9 | 5.8 | 4.6 | 4.3 | top |  |
| 19 | Orb of the Darkmoon (19426) | 5.1 |  |  |  | 5.1 | 5.7 | 5.0 | 4.9 | 5.7 | 4.3 | 4.0 | top, guide |  |
| 20 | Riptide Pendant (278933) | 5.3 |  |  |  | 5.3 | 4.9 | 5.3 | 4.5 | 4.9 | 4.0 | 3.8 | top |  |
| 21 | Eskhandar's Collar (18205) | 4.9 |  |  |  | 4.9 | 4.4 | 4.8 | 4.1 | 4.4 | 3.7 | 3.4 | top |  |
| 22 | Artifact Seeker's Pendant (277202) | 4.1 |  |  |  | 4.1 | 4.4 | 4.1 | 4.0 | 4.7 | 3.0 | 2.8 | top |  |
| 23 | Evil Eye Pendant (18381) | 3.4 |  |  |  | 3.4 | 4.0 | 3.9 | 4.1 | 4.6 | 2.1 | 2.1 | top |  |
| 24 | Scout's Medallion (19534) | 3.9 |  |  |  | 3.9 | 4.4 | 4.1 | 4.1 | 4.6 | 2.8 | 2.6 | top |  |
| 25 | Emberfury Talisman (12929) | 4.6 |  |  |  | 4.6 | 4.1 | 4.5 | 3.9 | 4.1 | 3.5 | 3.3 | top |  |
| 26 | Talisman of Evasion (13177) | 2.4 |  |  |  | 2.4 | 2.9 | 3.0 | 3.6 | 4.5 | 1.8 | 1.9 | top, guide |  |
| 27 | Umbrinoth's Heart (278913) | 3.8 |  |  |  | 3.8 | 4.1 | 3.7 | 3.5 | 4.2 | 3.1 | 2.9 | top |  |
| 30 | Verek's Collar (11755) | 2.2 |  |  |  | 2.2 | 2.4 | 2.5 | 2.9 | 3.8 | 1.9 | 1.8 | guide |  |
| 31 | Seed of Unreason (278271) | 3.8 |  |  |  | 3.8 | 3.5 | 3.8 | 3.0 | 3.0 | 2.8 | 2.8 | top |  |
| 40 | Beads of Ogre Mojo (22149) | 3.2 |  |  |  | 3.2 | 3.5 | 3.1 | 2.9 | 3.5 | 2.6 | 2.4 | guide |  |
| 42 | Archlight Talisman (15856) | 3.1 |  |  |  | 3.1 | 3.4 | 3.0 | 2.9 | 3.4 | 2.5 | 2.4 | guide |  |
| 47 | Medallion of Grand Marshal Morris (13091) | 2.2 |  |  |  | 2.2 | 2.2 | 2.4 | 2.6 | 3.4 | 1.2 | 1.2 | guide |  |
| 85 | Lei of Lilies (1315) | 1.4 |  |  |  | 1.4 | 1.3 | 1.3 | 1.2 | 1.6 | 1.0 | 0.9 | unvalued: unmodelled use |  |
| 86 | Drakefire Amulet (16309) | 1.4 |  |  |  | 1.4 | 1.3 | 1.3 | 1.3 | 1.6 | 1.1 | 0.9 | guide |  |
| 93 | Lady Alizabeth's Pendant (13002) | 1.1 |  |  |  | 1.1 | 1.0 | 1.0 | 1.0 | 1.3 | 0.8 | 0.7 | guide |  |

## shoulder (49 of 2203 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 8.3 |  |  |  | 8.3 | 18.1 | 8.3 | 7.4 | 8.5 | 6.8 | 6.7 | top |  |
| 2 | Deepburn Mantle (278946) | 10.9 |  |  |  | 10.9 | 17.4 | 10.8 | 9.5 | 10.7 | 8.6 | 8.3 | top |  |
| 3 | Thundercrest Pauldrons (278297) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | 15.1 | 17.3 | 10.4 | 9.8 | top, current | yes |
| 4 | Justice Spaulders (280929) | 12.4 |  |  | 0.2 | 12.6 | 17.0 | 12.5 | 11.2 | 12.5 | 10.0 | 9.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 5 | Pit Lord Pauldrons (278613) | 14.6 |  |  |  | 14.6 | 14.1 | 15.4 | 14.0 | 16.3 | 9.3 | 8.7 | top |  |
| 6 | Pauldrons of Shattered Summits (278915) | 12.9 |  |  |  | 12.9 | 16.3 | 12.9 | 10.8 | 11.2 | 9.9 | 9.5 | top |  |
| 7 | Pauldrons of the Hollow God (278431) | 9.4 |  |  |  | 9.4 | 16.0 | 9.3 | 8.2 | 9.4 | 7.4 | 7.1 | top |  |
| 8 | Spaulders of the King's Hunt (278410) | 10.0 |  |  |  | 10.0 | 14.8 | 10.2 | 9.2 | 10.4 | 7.2 | 6.8 | top |  |
| 9 | Pauldrons of Zin-Azshari (278526) | 14.1 |  |  |  | 14.1 | 14.1 | 14.4 | 13.0 | 14.7 | 10.1 | 9.5 | top |  |
| 10 | Justice Pauldrons (280942) | 12.7 |  |  | 0.9 | 13.7 | 12.7 | 13.7 | 12.7 | 14.5 | 11.2 | 10.5 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 11 | Justice Spaulders (273910) | 10.6 |  |  | 0.2 | 10.7 | 14.4 | 10.7 | 9.6 | 10.7 | 8.6 | 8.1 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Dreamless Sky Epaulets (278441) | 7.6 |  |  |  | 7.6 | 14.1 | 7.5 | 6.7 | 7.9 | 6.0 | 5.8 | top |  |
| 13 | Lightforge Spaulders (16729) | 9.3 |  |  | 1.3 | 10.6 | 14.0 | 10.6 | 9.5 | 10.5 | 8.4 | 7.9 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Defiler's Plate Spaulders (20212) | 12.4 |  |  | 0.9 | 13.3 | 13.3 | 13.5 | 12.6 | 13.8 | 10.4 | 9.7 | top |  |
| 15 | Skyhowl Spaulder (278959) | 9.1 |  |  |  | 9.1 | 13.8 | 9.1 | 8.2 | 9.4 | 7.3 | 7.1 | top |  |
| 16 | Darkspear Mantle (272107) | 13.0 |  |  |  | 13.0 | 11.7 | 12.8 | 11.3 | 12.4 | 10.0 | 9.3 | top |  |
| 17 | Justice Pauldrons (273918) | 11.2 |  |  | 0.9 | 12.1 | 11.3 | 12.1 | 11.3 | 12.8 | 10.0 | 9.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 18 | Spaulders of Lost Paths (278421) | 8.0 |  |  |  | 8.0 | 12.7 | 8.3 | 7.7 | 8.9 | 5.9 | 5.5 | top |  |
| 19 | Justice Epaulets (280935) | 12.3 |  |  | 0.4 | 12.7 | 11.3 | 12.5 | 11.0 | 11.9 | 9.8 | 9.2 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 20 | Drake Root Pauldrons (278394) | 12.3 |  |  |  | 12.3 | 12.2 | 12.5 | 11.6 | 12.7 | 9.4 | 8.8 | top |  |
| 21 | Soulforge Spaulders (226969) | 10.9 |  |  | 1.2 | 12.1 | 11.8 | 12.4 | 11.2 | 12.6 | 8.6 | 8.1 | top, guide |  |
| 22 | Soulforge Pauldrons (226987) | 9.4 |  |  | 1.2 | 10.6 | 10.3 | 10.7 | 10.7 | 12.5 | 8.4 | 7.9 | top, guide |  |
| 23 | Darkspear Spaulders (272108) | 12.5 |  |  |  | 12.5 | 11.0 | 12.3 | 10.8 | 11.8 | 9.5 | 8.8 | top |  |
| 24 | Doomwarden Spaulders (278987) | 10.2 |  |  |  | 10.2 | 10.2 | 10.8 | 10.1 | 12.4 | 6.2 | 5.7 | top |  |
| 25 | Darkspear Epaulets (272106) | 11.7 |  |  |  | 11.7 | 11.5 | 12.2 | 11.0 | 11.8 | 8.4 | 8.0 | top |  |
| 26 | Defiler's Lamellar Spaulders (20184) | 11.8 |  |  |  | 11.8 | 11.8 | 12.0 | 11.1 | 12.1 | 8.9 | 8.4 | top |  |
| 27 | Mantle of Desire (278968) | 11.4 |  |  |  | 11.4 | 12.1 | 11.7 | 9.0 | 11.5 | 7.8 | 7.3 | top |  |
| 28 | Savage Gladiator Shoulders (277117) | 6.8 |  |  | 1.0 | 7.8 | 11.8 | 7.7 | 7.0 | 7.9 | 6.3 | 5.9 | top |  |
| 29 | Patient Terror Pauldrons (278425) | 11.8 |  |  |  | 11.8 | 10.4 | 11.6 | 10.0 | 10.9 | 8.9 | 8.3 | top |  |
| 31 | Stockade Pauldrons (14552) | 10.3 |  |  |  | 10.3 | 9.9 | 10.5 | 10.1 | 11.6 | 7.8 | 7.3 | top, guide |  |
| 33 | Spaulders of Valor (16733) | 9.7 |  |  | 0.6 | 10.3 | 10.0 | 10.5 | 9.9 | 11.0 | 7.9 | 7.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Justice Epaulets (273914) | 10.4 |  |  | 0.4 | 10.8 | 9.5 | 10.7 | 9.3 | 10.0 | 8.4 | 7.8 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 41 | Slamshot Shoulders (13166) | 8.6 |  |  |  | 8.6 | 10.1 | 8.5 | 7.6 | 8.5 | 6.7 | 6.1 | guide |  |
| 43 | Ebonsteel Spaulders (12557) | 9.6 |  |  |  | 9.6 | 9.1 | 9.7 | 8.9 | 9.7 | 7.3 | 6.7 | guide |  |
| 47 | Warder's Pauldrons (250578) | 8.0 |  |  |  | 8.0 | 7.7 | 8.2 | 7.9 | 9.1 | 5.9 | 5.6 | guide |  |
| 48 | Blessed Plate Pauldrons (250586) | 7.4 |  |  | 1.6 | 8.9 | 8.9 | 8.9 | 8.4 | 9.0 | 7.6 | 7.2 | set partner |  |
| 51 | Soulforge Epaulets (226979) | 7.7 |  |  | 1.2 | 8.9 | 8.2 | 8.8 | 8.0 | 8.6 | 7.2 | 6.7 | set partner |  |
| 54 | Bile-etched Spaulders (18384) | 8.3 |  |  |  | 8.3 | 7.9 | 8.5 | 7.9 | 8.8 | 6.2 | 5.9 | guide |  |
| 59 | Shadowcraft Spaulders (16708) | 6.4 |  |  | 0.5 | 7.0 | 8.4 | 7.3 | 7.0 | 7.7 | 5.1 | 4.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Beaststalker's Mantle (16679) | 6.8 |  |  | 0.5 | 7.3 | 7.1 | 7.4 | 6.9 | 7.7 | 5.5 | 5.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Imperial Plate Shoulders (12428) | 6.1 |  |  | 1.2 | 7.3 | 6.9 | 7.3 | 6.7 | 7.2 | 6.0 | 5.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 103 | Stormshroud Shoulders (15058) | 5.7 |  |  | 0.3 | 6.0 | 5.2 | 6.2 | 5.7 | 6.6 | 4.8 | 4.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 108 | Pauldrons of Elements (16669) | 5.1 |  |  | 1.3 | 6.3 | 5.8 | 6.2 | 5.6 | 6.4 | 5.1 | 4.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Dreadmist Mantle (16701) | 4.4 |  |  | 1.2 | 5.6 | 5.7 | 5.5 | 5.2 | 5.9 | 4.6 | 4.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Wildheart Spaulders (16718) | 3.7 |  |  | 1.5 | 5.2 | 5.1 | 5.1 | 4.7 | 5.3 | 4.3 | 4.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | Defias Enforcer's Shoulderpads (276741) | 5.1 |  |  |  | 5.1 | 4.7 | 5.0 | 4.4 | 4.8 | 3.9 | 3.6 | unvalued: set not in the sim |  |
| 180 | Magister's Mantle (16689) | 2.9 |  |  | 1.2 | 4.1 | 4.2 | 4.0 | 3.7 | 4.1 | 3.4 | 3.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Mantle (16695) | 2.0 |  |  | 1.2 | 3.1 | 3.1 | 3.1 | 2.8 | 3.1 | 2.6 | 2.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Twilight Cultist Mantle (20406) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | 0.5 | 0.5 | 0.4 | 0.4 | unvalued: set not in the sim |  |

## back (30 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 6.6 |  |  |  | 6.6 | 12.7 | 6.9 | 6.3 | 7.3 | 4.7 | 4.5 | top |  |
| 2 | Astral Veil (278539) | 6.4 |  |  |  | 6.4 | 11.6 | 6.3 | 5.8 | 6.8 | 5.1 | 4.9 | top, current | yes |
| 3 | Cloak of the Unerring (278412) | 6.0 |  |  |  | 6.0 | 10.7 | 6.1 | 5.5 | 6.5 | 4.6 | 4.3 | top |  |
| 4 | Decayer's Drape (278270) | 5.7 |  |  |  | 5.7 | 10.3 | 5.7 | 5.1 | 6.3 | 4.5 | 4.3 | top |  |
| 5 | Regent's Veil (278550) | 5.7 |  |  |  | 5.7 | 9.9 | 5.7 | 5.3 | 6.5 | 4.2 | 3.9 | top |  |
| 6 | Eskhandar's Pelt (18204) | 6.2 |  |  |  | 6.2 | 9.9 | 6.1 | 5.0 | 5.5 | 4.6 | 4.4 | top |  |
| 7 | Cloak of the Verdant Conclave (278446) | 7.3 |  |  |  | 7.3 | 7.6 | 8.2 | 7.5 | 9.4 | 3.6 | 3.4 | top |  |
| 8 | Arcanoweave Cloak (272411) | 4.4 |  |  |  | 4.4 | 9.1 | 4.3 | 3.9 | 4.5 | 3.5 | 3.5 | top, guide |  |
| 9 | Stalwart Cloak (272415) | 4.3 |  |  |  | 4.3 | 8.4 | 4.3 | 3.7 | 4.5 | 3.3 | 3.0 | top, guide |  |
| 10 | Howler's Furs (272414) | 3.7 |  |  |  | 3.7 | 8.2 | 3.7 | 3.3 | 3.8 | 2.9 | 2.8 | top |  |
| 11 | Drape of the Black March (278917) | 6.9 |  |  |  | 6.9 | 6.1 | 6.8 | 5.7 | 6.0 | 5.2 | 4.9 | top |  |
| 12 | Shifting Cloak (18511) | 4.8 |  |  |  | 4.8 | 5.4 | 5.3 | 5.6 | 6.6 | 3.7 | 3.6 | top, guide |  |
| 13 | Sapphiron Drape (17078) | 6.0 |  |  |  | 6.0 | 6.1 | 5.9 | 5.4 | 6.1 | 4.8 | 4.6 | top |  |
| 14 | Cloak of Flames (3475) | 1.7 |  |  |  | 1.7 | 6.0 | 1.8 | 1.4 | 1.6 | 1.3 | 1.3 | top |  |
| 15 | Drape of the Black Thorn (278215) | 5.9 |  |  |  | 5.9 | 5.3 | 5.8 | 4.9 | 5.3 | 4.4 | 4.1 | top |  |
| 16 | Phantom Commander Cloak (278259) | 4.8 |  |  |  | 4.8 | 5.6 | 5.2 | 5.1 | 5.4 | 3.3 | 3.3 | top |  |
| 17 | Cloak of Wild Majesty (280205) | 4.8 |  |  |  | 4.8 | 5.6 | 5.1 | 3.0 | 5.6 | 2.4 | 2.0 | top |  |
| 18 | Shroud of Bygone Thrones (278514) | 5.0 |  |  |  | 5.0 | 5.4 | 5.1 | 4.8 | 5.6 | 3.7 | 3.4 | top |  |
| 19 | Stoneskin Gargoyle Cape (13397) | 4.8 |  |  |  | 4.8 | 4.9 | 4.8 | 4.6 | 5.3 | 3.6 | 3.2 | top |  |
| 20 | Cloak of the Tidemistress (276737) | 3.3 |  |  |  | 3.3 | 5.2 | 3.2 | 2.9 | 3.5 | 2.5 | 2.2 | top, guide |  |
| 21 | Fel Cape (279269) | 5.2 |  |  |  | 5.2 | 4.3 | 5.1 | 4.2 | 4.7 | 3.8 | 3.5 | top, guide |  |
| 22 | Windserpent Scaled Cloak (284866) | 2.7 |  |  |  | 2.7 | 5.1 | 2.8 | 2.6 | 2.9 | 1.9 | 1.8 | top |  |
| 23 | Shadow Prowler's Cloak (22269) | 4.4 |  |  |  | 4.4 | 4.8 | 4.6 | 4.5 | 5.1 | 3.1 | 2.9 | top |  |
| 24 | Chromatic Cloak (18509) | 4.9 |  |  |  | 4.9 | 4.1 | 4.9 | 3.7 | 4.4 | 3.6 | 3.4 | top |  |
| 26 | Regal Direhorn Drape (280045) | 4.5 |  |  |  | 4.5 | 4.9 | 4.4 | 4.2 | 4.9 | 3.7 | 3.5 | top, guide |  |
| 27 | Predator's Shroud (287044) | 4.2 |  |  |  | 4.2 | 4.5 | 4.3 | 4.1 | 4.8 | 3.1 | 2.9 | top |  |
| 28 | Frostwolf Advisor's Cloak (19085) | 4.2 |  |  |  | 4.2 | 4.5 | 4.1 | 4.0 | 4.6 | 3.4 | 3.2 | top |  |
| 30 | Redoubt Cloak (18495) | 3.3 |  |  |  | 3.3 | 3.2 | 3.4 | 3.4 | 4.4 | 2.2 | 2.0 | guide |  |
| 33 | Hide of the Wild (18510) | 3.9 |  |  |  | 3.9 | 4.2 | 3.8 | 3.6 | 4.2 | 3.2 | 3.0 | top |  |
| 42 | Bloodmoon Cloak (12967) | 3.1 |  |  |  | 3.1 | 2.9 | 3.1 | 3.0 | 3.8 | 2.3 | 2.0 | guide |  |

## chest (53 of 3261 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 13.5 |  |  |  | 13.5 | 23.5 | 14.8 | 13.4 | 15.2 | 8.5 | 8.4 | top |  |
| 2 | Dynastic Breastplate (279486) | 17.3 |  |  |  | 17.3 | 21.2 | 17.2 | 14.7 | 16.0 | 13.3 | 12.5 | top |  |
| 3 | Convergence Plate (278500) | 20.2 |  |  |  | 20.2 | 20.1 | 20.5 | 18.6 | 21.1 | 14.8 | 13.8 | top, current | yes |
| 4 | Justice Chestguard (280941) | 15.4 |  |  | 0.9 | 16.3 | 16.1 | 16.6 | 17.1 | 20.4 | 12.9 | 12.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 5 | Justice Breastplate (280928) | 18.8 |  |  | 0.2 | 19.0 | 18.5 | 19.5 | 17.4 | 20.0 | 13.2 | 12.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 6 | Blightbark Hauberk (278251) | 12.6 |  |  |  | 12.6 | 19.7 | 12.5 | 11.3 | 12.9 | 10.1 | 9.6 | top |  |
| 7 | Robe of Withered Boughs (278236) | 9.9 |  |  |  | 9.9 | 19.3 | 9.8 | 8.9 | 10.4 | 8.0 | 7.7 | top |  |
| 8 | Warden's Resolve (278979) | 17.7 |  |  |  | 17.7 | 16.0 | 17.8 | 16.5 | 19.0 | 14.8 | 13.7 | top |  |
| 9 | Soulforge Chestguards (226992) | 16.3 |  |  | 1.2 | 17.5 | 16.8 | 17.9 | 16.3 | 18.8 | 12.3 | 11.4 | top, guide |  |
| 10 | Ritualforged Breastplate (280210) | 14.1 |  |  |  | 14.1 | 18.7 | 13.9 | 12.7 | 14.5 | 11.3 | 10.7 | top |  |
| 11 | Tunic of the Restless (278449) | 12.1 |  |  |  | 12.1 | 18.4 | 12.6 | 11.4 | 13.4 | 8.8 | 8.3 | top |  |
| 12 | Vest of the Lightless Sky (278509) | 14.0 |  |  |  | 14.0 | 18.1 | 14.3 | 12.5 | 13.7 | 10.4 | 9.9 | top |  |
| 13 | Warplate of Burden (278452) | 17.3 |  |  |  | 17.3 | 17.0 | 17.7 | 16.0 | 16.6 | 13.2 | 12.7 | top |  |
| 14 | Breastplate of Bloodthirst (12757) | 12.2 |  |  |  | 12.2 | 17.4 | 12.6 | 11.9 | 13.4 | 9.0 | 8.5 | top |  |
| 15 | Furbolg Rib Protector (280084) | 10.6 |  |  |  | 10.6 | 17.2 | 10.9 | 9.9 | 11.1 | 7.8 | 7.3 | top |  |
| 16 | Soulforge Breastplate (226973) | 15.7 |  |  | 1.2 | 16.9 | 16.0 | 16.8 | 15.0 | 16.1 | 13.5 | 12.8 | top |  |
| 17 | Dawn Armor (252483) | 11.9 |  |  |  | 11.9 | 16.7 | 12.6 | 11.4 | 12.1 | 8.4 | 8.2 | top |  |
| 18 | Robes of Dark Summons (280057) | 8.4 |  |  |  | 8.4 | 16.6 | 8.3 | 7.5 | 8.9 | 6.7 | 6.4 | top |  |
| 19 | Breastplate of the Chromatic Flight (12895) | 15.4 |  |  |  | 15.4 | 15.0 | 15.7 | 14.7 | 16.5 | 11.5 | 10.7 | top, guide |  |
| 20 | Wildfang Chainmail (278544) | 11.7 |  |  |  | 11.7 | 16.1 | 12.0 | 10.8 | 12.1 | 8.4 | 8.0 | top |  |
| 21 | Cuirass of the Broken Oath (278275) | 15.6 |  |  |  | 15.6 | 14.8 | 16.0 | 14.1 | 15.3 | 11.2 | 10.6 | top |  |
| 22 | Justice Tunic (280934) | 15.5 |  |  | 0.4 | 15.9 | 14.2 | 15.7 | 13.7 | 14.9 | 12.3 | 11.5 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Ironoak Breastplate (278207) | 14.2 |  |  |  | 14.2 | 13.0 | 14.3 | 13.4 | 15.5 | 10.6 | 9.7 | top |  |
| 24 | Doomseer Breastplate (278956) | 15.2 |  |  |  | 15.2 | 14.0 | 15.1 | 13.4 | 14.3 | 12.0 | 11.3 | top |  |
| 25 | Savage Gladiator Chain (11726) | 13.5 |  |  | 1.0 | 14.5 | 13.7 | 14.7 | 13.0 | 14.0 | 11.1 | 10.5 | top |  |
| 27 | Chain of the Dark Elder (278314) | 13.0 |  |  |  | 13.0 | 14.1 | 13.3 | 12.5 | 13.5 | 10.2 | 9.9 | top |  |
| 28 | Breastplate of the Drowned Moon (278931) | 14.1 |  |  |  | 14.1 | 13.3 | 13.9 | 12.2 | 13.1 | 10.9 | 10.4 | top |  |
| 29 | Enriched Thorium Breastplate (250595) | 12.9 |  |  |  | 12.9 | 12.2 | 13.0 | 12.3 | 14.0 | 9.8 | 9.1 | top, guide |  |
| 30 | Onyxia Scale Breastplate (15141) | 13.7 |  |  |  | 13.7 | 12.9 | 13.9 | 12.3 | 13.2 | 10.2 | 9.5 | top |  |
| 31 | Dreambound Husk (278429) | 11.4 |  |  |  | 11.4 | 12.0 | 11.9 | 11.6 | 13.5 | 8.3 | 7.9 | top |  |
| 32 | Shadowcraft Tunic (16721) | 8.9 |  |  | 0.5 | 9.4 | 13.5 | 9.8 | 9.2 | 10.3 | 6.9 | 6.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Ornate Adamantium Breastplate (15413) | 12.6 |  |  |  | 12.6 | 11.4 | 12.8 | 11.8 | 13.3 | 9.3 | 8.6 | guide |  |
| 34 | Breastplate of Valor (16730) | 12.5 |  |  | 0.6 | 13.1 | 12.5 | 13.1 | 12.1 | 13.3 | 10.2 | 9.4 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Deathbone Chestplate (14624) | 10.3 |  |  | 1.2 | 11.6 | 10.6 | 12.0 | 11.4 | 13.0 | 8.4 | 8.0 | guide |  |
| 39 | Soulforge Embrace (226984) | 11.7 |  |  | 1.2 | 12.9 | 12.0 | 12.7 | 11.6 | 12.8 | 10.3 | 9.6 | top |  |
| 40 | Lightforge Breastplate (16726) | 11.6 |  |  | 1.3 | 12.9 | 11.6 | 12.7 | 11.3 | 12.2 | 10.1 | 9.4 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Enchanted Thorium Breastplate (12618) | 11.9 |  |  |  | 11.9 | 11.0 | 12.0 | 11.2 | 12.8 | 8.9 | 8.2 | guide |  |
| 48 | Energized Chestplate (18312) | 12.2 |  |  |  | 12.2 | 11.8 | 12.0 | 11.0 | 12.2 | 9.7 | 9.0 | guide |  |
| 52 | Blessed Plate Chest (250594) | 10.4 |  |  | 1.6 | 12.0 | 11.8 | 11.9 | 11.1 | 11.9 | 10.0 | 9.6 | top |  |
| 60 | Beaststalker's Tunic (16674) | 10.1 |  |  | 0.5 | 10.6 | 10.8 | 10.9 | 10.1 | 11.2 | 7.9 | 7.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Vest of Elements (16666) | 9.3 |  |  | 1.3 | 10.5 | 10.5 | 10.4 | 9.7 | 10.8 | 8.6 | 8.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Imperial Plate Chest (12422) | 9.3 |  |  | 1.2 | 10.5 | 9.8 | 10.3 | 9.5 | 10.3 | 8.5 | 7.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 97 | Bloodmail Hauberk (14611) | 6.8 |  |  | 1.3 | 8.1 | 7.7 | 8.3 | 7.9 | 9.2 | 6.8 | 6.4 | set partner |  |
| 103 | Defias Enforcer's Chest (287020) | 8.0 |  |  |  | 8.0 | 8.7 | 8.3 | 7.9 | 8.8 | 5.9 | 5.6 | unvalued: set not in the sim |  |
| 138 | Stormshroud Armor (15056) | 6.9 |  |  | 0.3 | 7.2 | 5.9 | 7.5 | 6.4 | 6.8 | 5.6 | 5.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 147 | The Postmaster's Tunic (13388) | 5.7 |  |  | 1.3 | 7.0 | 7.3 | 6.8 | 6.4 | 7.3 | 5.8 | 5.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 184 | Cadaverous Armor (14637) | 5.2 |  |  | 0.6 | 5.8 | 6.1 | 5.9 | 5.8 | 6.4 | 5.0 | 4.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 215 | Wildheart Vest (16706) | 4.2 |  |  | 1.5 | 5.7 | 5.5 | 5.6 | 5.2 | 5.8 | 4.7 | 4.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 221 | Magister's Robes (16688) | 4.2 |  |  | 1.2 | 5.4 | 5.6 | 5.3 | 4.9 | 5.5 | 4.4 | 4.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Dreadmist Robe (16700) | 3.9 |  |  | 1.2 | 5.1 | 4.7 | 4.9 | 4.4 | 5.4 | 3.9 | 3.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 230 | Dragonscale Breastplate (8367) | 5.1 |  |  |  | 5.1 | 4.5 | 5.0 | 4.2 | 5.3 | 4.1 | 3.6 | unvalued: unmodelled use |  |
| 232 | Devout Robe (16690) | 3.9 |  |  | 1.2 | 5.1 | 5.1 | 5.0 | 4.6 | 5.3 | 4.1 | 3.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 298 | Twilight Cultist Robe (20407) | 0.7 |  |  |  | 0.7 | 0.6 | 0.7 | 0.6 | 0.6 | 0.6 | 0.5 | unvalued: set not in the sim |  |

## wrist (47 of 1972 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dream Prison Shackles (278507) | 10.8 |  |  |  | 10.8 | 14.7 | 10.8 | 10.1 | 11.6 | 8.4 | 8.0 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 7.4 |  |  |  | 7.4 | 14.4 | 7.7 | 7.0 | 8.1 | 5.3 | 5.1 | top |  |
| 3 | Destructive Bindings (278948) | 7.7 |  |  |  | 7.7 | 13.5 | 8.3 | 5.7 | 8.7 | 4.3 | 3.9 | top |  |
| 4 | Kindred Bands (278499) | 8.2 |  |  |  | 8.2 | 12.8 | 8.5 | 7.7 | 8.7 | 5.9 | 5.6 | top |  |
| 5 | Stillwind's Bindings (278502) | 6.2 |  |  |  | 6.2 | 10.9 | 6.5 | 5.9 | 6.8 | 4.5 | 4.3 | top |  |
| 6 | Bracers of Borrowed Power (280211) | 10.1 |  |  |  | 10.1 | 10.5 | 10.1 | 9.5 | 10.5 | 7.9 | 7.5 | top |  |
| 7 | Moonwake Bands (278210) | 5.5 |  |  |  | 5.5 | 10.1 | 5.4 | 5.0 | 5.9 | 4.4 | 4.2 | top |  |
| 8 | Armplates of Dominion (278685) | 9.4 |  |  |  | 9.4 | 9.3 | 9.8 | 8.8 | 10.1 | 6.2 | 5.8 | top |  |
| 9 | Battleborn Armbraces (12936) | 6.5 |  |  |  | 6.5 | 9.8 | 6.5 | 5.2 | 5.4 | 4.8 | 4.7 | top |  |
| 10 | Dreamsap Wristguards (278542) | 5.1 |  |  |  | 5.1 | 9.6 | 5.0 | 4.5 | 5.3 | 4.0 | 3.9 | top |  |
| 11 | Vambraces of Echoing Stone (279494) | 9.4 |  |  |  | 9.4 | 9.1 | 9.2 | 8.3 | 8.9 | 7.4 | 7.1 | top |  |
| 12 | Spike Crested Bracers (280061) | 5.8 |  |  |  | 5.8 | 9.4 | 5.7 | 5.0 | 5.6 | 4.5 | 4.2 | top, guide |  |
| 13 | Slashclaw Bracers (13211) | 4.9 |  |  |  | 4.9 | 9.2 | 5.0 | 4.4 | 5.1 | 3.6 | 3.4 | top |  |
| 14 | Bracers of Royal Authority (278549) | 7.2 |  |  |  | 7.2 | 9.1 | 7.1 | 6.4 | 7.1 | 5.7 | 5.3 | top |  |
| 15 | Vambraces of Bound Spirit (278445) | 7.5 |  |  |  | 7.5 | 7.1 | 7.7 | 7.8 | 9.1 | 5.8 | 5.5 | top |  |
| 16 | Gargantuan Wristguards (280010) | 5.9 |  |  |  | 5.9 | 9.0 | 5.9 | 5.2 | 5.8 | 4.6 | 4.3 | top, guide |  |
| 17 | Bearclaw Bracers (278322) | 9.0 |  |  |  | 9.0 | 7.9 | 8.9 | 7.7 | 8.3 | 6.8 | 6.4 | top |  |
| 18 | Blackmist Armguards (12966) | 4.5 |  |  |  | 4.5 | 8.7 | 4.5 | 3.7 | 4.8 | 3.5 | 3.2 | top, guide |  |
| 19 | Astral Bindings (278300) | 7.0 |  |  |  | 7.0 | 7.0 | 7.4 | 6.9 | 8.6 | 4.1 | 3.8 | top |  |
| 20 | Time-Forgotten Bindings (287041) | 4.5 |  |  |  | 4.5 | 8.5 | 4.4 | 3.8 | 4.6 | 3.4 | 3.1 | top |  |
| 21 | Soulforge Wristguards (226985) | 6.4 |  |  | 1.2 | 7.6 | 7.2 | 7.5 | 7.1 | 8.0 | 6.0 | 5.6 | top, guide |  |
| 22 | Berserker Bracers (19578) | 7.6 |  |  |  | 7.6 | 7.6 | 7.6 | 7.1 | 7.8 | 5.8 | 5.5 | top |  |
| 23 | Deepwell Armguards (278657) | 7.3 |  |  |  | 7.3 | 7.6 | 7.5 | 5.2 | 7.8 | 4.3 | 3.8 | top |  |
| 24 | Soulforge Bracers (226970) | 6.5 |  |  | 1.2 | 7.7 | 7.6 | 7.6 | 7.0 | 7.7 | 6.3 | 6.0 | top, guide |  |
| 25 | Vigorsteel Vambraces (13951) | 6.6 |  |  |  | 6.6 | 7.6 | 6.6 | 6.0 | 6.9 | 4.9 | 4.5 | top, guide |  |
| 27 | Bracers of Unending Watch (278978) | 6.4 |  |  |  | 6.4 | 7.2 | 6.8 | 4.1 | 7.2 | 3.3 | 2.8 | top |  |
| 28 | Stormroot Bindings (278213) | 6.6 |  |  |  | 6.6 | 6.9 | 6.5 | 6.2 | 7.1 | 5.5 | 5.1 | top |  |
| 29 | Forest Stalker's Bracers (19587) | 6.1 |  |  |  | 6.1 | 6.8 | 6.4 | 6.2 | 6.9 | 4.5 | 4.3 | top |  |
| 30 | Vambraces of the Sadist (13400) | 6.8 |  |  |  | 6.8 | 5.8 | 6.7 | 5.7 | 6.0 | 5.1 | 4.8 | top |  |
| 31 | Lightforge Bracers (16722) | 5.4 |  |  | 1.3 | 6.7 | 6.5 | 6.7 | 6.2 | 6.8 | 5.4 | 5.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Warder's Wristguards (250583) | 5.8 |  |  |  | 5.8 | 5.6 | 6.0 | 5.8 | 6.8 | 4.2 | 4.0 | guide |  |
| 33 | Bracers of Valor (16735) | 5.7 |  |  | 0.6 | 6.3 | 6.1 | 6.4 | 6.0 | 6.7 | 4.9 | 4.6 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Berserker Bracers (19580) | 6.5 |  |  |  | 6.5 | 6.5 | 6.6 | 6.1 | 6.7 | 5.0 | 4.7 | top |  |
| 35 | Bracers of Natural Order (278458) | 6.4 |  |  |  | 6.4 | 6.6 | 6.3 | 5.8 | 6.6 | 5.1 | 4.8 | top |  |
| 38 | Blessed Plate Bracers (250590) | 4.7 |  |  | 1.6 | 6.3 | 6.2 | 6.2 | 5.8 | 6.3 | 5.3 | 5.1 | top, guide |  |
| 39 | Soulforge Bindings (226977) | 4.9 |  |  | 1.2 | 6.1 | 5.8 | 6.1 | 5.6 | 6.0 | 5.1 | 4.8 | top |  |
| 40 | Black Steel Bindings (22205) | 5.9 |  |  |  | 5.9 | 5.8 | 6.0 | 5.5 | 6.1 | 4.5 | 4.2 | guide |  |
| 42 | Beaststalker's Bindings (16681) | 5.1 |  |  | 0.5 | 5.6 | 5.8 | 5.8 | 5.5 | 6.1 | 4.2 | 3.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Bindings of Elements (16671) | 3.6 |  |  | 1.3 | 4.9 | 6.0 | 4.8 | 4.4 | 4.9 | 4.1 | 3.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Shadowcraft Bracers (16710) | 4.2 |  |  | 0.5 | 4.7 | 5.1 | 4.9 | 4.8 | 5.3 | 3.5 | 3.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Imperial Plate Bracers (12425) | 4.0 |  |  | 1.2 | 5.2 | 4.9 | 5.1 | 4.8 | 5.2 | 4.4 | 4.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 67 | Iron-Wrought Cuffs (287023) | 4.4 |  |  |  | 4.4 | 4.0 | 4.6 | 4.4 | 5.1 | 3.0 | 2.9 | guide |  |
| 68 | Gordok Bracers of Power (18533) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | 4.6 | 5.1 | 4.1 | 3.8 | guide |  |
| 123 | Dreadmist Bracers (16703) | 2.6 |  |  | 1.2 | 3.8 | 3.8 | 3.7 | 3.5 | 4.0 | 3.2 | 3.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Devout Bracers (16697) | 2.0 |  |  | 1.2 | 3.2 | 3.2 | 3.1 | 2.9 | 3.3 | 2.7 | 2.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Wildheart Bracers (16714) | 1.7 |  |  | 1.5 | 3.2 | 3.3 | 3.2 | 2.9 | 3.1 | 2.8 | 2.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Magister's Bindings (16683) | 1.4 |  |  | 1.2 | 2.5 | 2.4 | 2.5 | 2.2 | 2.6 | 2.1 | 1.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (53 of 2334 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 9.3 |  |  |  | 9.3 | 18.6 | 9.6 | 6.9 | 10.1 | 6.0 | 5.6 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 12.3 |  |  |  | 12.3 | 17.0 | 12.2 | 10.7 | 12.1 | 9.6 | 9.2 | top |  |
| 3 | Justice Gauntlets (280925) | 12.1 |  |  | 0.2 | 12.3 | 16.9 | 12.1 | 10.9 | 12.4 | 9.8 | 9.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 4 | Great-Horn Gauntlets (278537) | 12.5 |  |  |  | 12.5 | 16.2 | 12.4 | 10.7 | 11.7 | 9.6 | 9.1 | top |  |
| 5 | Thunderwake Handguards (278510) | 10.0 |  |  |  | 10.0 | 16.2 | 9.9 | 8.9 | 10.4 | 7.9 | 7.5 | top |  |
| 6 | Talons of the Iron Raven (279503) | 11.9 |  |  |  | 11.9 | 12.6 | 13.1 | 12.0 | 14.6 | 6.6 | 6.3 | top |  |
| 7 | Huntmaster's Gauntlets (278277) | 13.6 |  |  |  | 13.6 | 13.7 | 14.0 | 12.6 | 14.5 | 9.6 | 9.0 | top |  |
| 8 | Gloves of Bitter Service (278464) | 9.4 |  |  |  | 9.4 | 14.4 | 10.0 | 9.2 | 11.3 | 6.0 | 5.7 | top |  |
| 9 | Justice Gauntlets (273909) | 10.4 |  |  | 0.2 | 10.6 | 14.3 | 10.5 | 9.4 | 10.7 | 8.5 | 7.9 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Voone's Vice Grips (13963) | 7.6 |  |  |  | 7.6 | 14.0 | 7.7 | 6.8 | 7.9 | 5.6 | 5.3 | top |  |
| 11 | Justice Handguards (280938) | 11.8 |  |  | 0.9 | 12.7 | 12.5 | 12.7 | 12.0 | 13.6 | 10.0 | 9.4 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 12 | Suffocating Gauntlets (278418) | 9.8 |  |  |  | 9.8 | 9.8 | 10.1 | 10.9 | 13.5 | 7.5 | 7.0 | top |  |
| 13 | Storm Gauntlets (12632) | 7.2 | 0.9 |  |  | 8.1 | 12.6 | 8.0 | 7.4 | 8.3 | 6.7 | 6.5 | top |  |
| 14 | Justice Handguards (273917) | 10.2 |  |  | 0.9 | 11.1 | 10.9 | 11.1 | 10.5 | 11.9 | 8.8 | 8.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 15 | Mooncrusher Handguards (278924) | 9.8 |  |  |  | 9.8 | 9.8 | 10.4 | 9.7 | 11.8 | 6.1 | 5.6 | top |  |
| 16 | Soulforge Handguards (226990) | 8.8 |  |  | 1.2 | 9.9 | 9.8 | 10.1 | 10.2 | 11.6 | 8.0 | 7.8 | top, guide |  |
| 17 | Godhunter Grips (278390) | 8.7 |  |  |  | 8.7 | 11.5 | 9.0 | 8.5 | 9.6 | 6.5 | 6.1 | top |  |
| 18 | Venomclasp Gauntlets (278938) | 11.5 |  |  |  | 11.5 | 10.3 | 11.3 | 10.0 | 10.8 | 8.9 | 8.3 | top |  |
| 19 | Soulforge Gauntlets (226975) | 9.9 |  |  | 1.2 | 11.1 | 10.3 | 11.0 | 9.7 | 10.3 | 8.8 | 8.4 | top, guide |  |
| 20 | Raider Gauntlets (272095) | 10.6 |  |  |  | 10.6 | 10.6 | 10.7 | 10.0 | 10.9 | 8.2 | 7.7 | top |  |
| 21 | Heavy Thorium Gauntlets (279264) | 9.5 |  |  |  | 9.5 | 9.2 | 9.8 | 9.4 | 10.7 | 7.0 | 6.6 | top, guide |  |
| 22 | Gloves of Stolen Divinity (280209) | 10.3 |  |  |  | 10.3 | 10.4 | 10.6 | 9.7 | 10.5 | 7.5 | 7.2 | top |  |
| 23 | Gauntlets of Accuracy (18349) | 6.0 |  |  |  | 6.0 | 10.5 | 6.3 | 5.7 | 6.2 | 4.3 | 4.2 | top |  |
| 24 | Longwatch Handguards (278205) | 9.7 |  |  |  | 9.7 | 9.7 | 10.2 | 9.1 | 9.5 | 6.8 | 6.6 | top |  |
| 25 | Stronghold Gauntlets (12639) | 9.6 |  |  |  | 9.6 | 8.4 | 9.7 | 9.2 | 10.1 | 7.4 | 7.1 | top, guide |  |
| 26 | Warder's Gloves (250553) | 8.7 |  |  |  | 8.7 | 8.5 | 8.9 | 8.7 | 10.1 | 6.4 | 6.1 | guide |  |
| 27 | Compound Gloves (287018) | 5.5 |  |  |  | 5.5 | 10.0 | 5.4 | 5.0 | 6.0 | 4.4 | 4.1 | top |  |
| 31 | Chillhowl's Dominion (279493) | 9.4 |  |  |  | 9.4 | 9.0 | 9.5 | 8.9 | 9.9 | 7.2 | 6.8 | top |  |
| 32 | Gauntlets of Elements (16672) | 4.8 |  |  | 1.3 | 6.0 | 9.8 | 6.0 | 5.4 | 5.9 | 5.0 | 4.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Heartflame Gauntlets (280028) | 9.4 |  |  |  | 9.4 | 8.8 | 9.4 | 8.1 | 8.5 | 7.4 | 7.1 | top |  |
| 36 | Reiver Claws (13162) | 9.3 |  |  |  | 9.3 | 8.1 | 9.2 | 7.9 | 8.5 | 7.1 | 6.6 | top |  |
| 38 | Justice Gloves (280931) | 8.8 |  |  | 0.4 | 9.2 | 8.6 | 9.0 | 8.1 | 9.1 | 7.2 | 6.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 39 | Deathbone Gauntlets (14622) | 7.0 |  |  | 1.2 | 8.2 | 7.6 | 8.4 | 8.0 | 9.1 | 6.1 | 5.8 | guide |  |
| 41 | Justicar's Gloves (250555) | 8.8 |  |  |  | 8.8 | 8.9 | 8.7 | 8.1 | 9.0 | 7.2 | 6.8 | top |  |
| 42 | Dreadmist Wraps (16705) | 3.6 |  |  | 1.2 | 4.8 | 8.9 | 4.7 | 4.1 | 4.9 | 3.8 | 3.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Sentinel's Gloves (250552) | 7.7 |  |  |  | 7.7 | 7.3 | 7.9 | 7.6 | 8.9 | 5.5 | 5.2 | guide |  |
| 48 | Stormshroud Gloves (21278) | 4.8 |  |  | 0.3 | 5.1 | 8.7 | 5.2 | 4.1 | 4.3 | 3.9 | 3.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 49 | Stonegrip Gauntlets (13072) | 7.6 |  |  |  | 7.6 | 7.1 | 7.8 | 7.5 | 8.6 | 5.5 | 5.2 | guide |  |
| 54 | Gauntlets of Valor (16737) | 7.5 |  |  | 0.6 | 8.1 | 7.8 | 8.2 | 7.7 | 8.5 | 6.3 | 5.9 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Force Imbued Gauntlets (18383) | 7.3 | 0.7 |  |  | 7.9 | 7.2 | 8.1 | 7.6 | 8.5 | 6.0 | 5.5 | guide |  |
| 60 | Bloodmail Gauntlets (14615) | 7.0 |  |  | 1.3 | 8.3 | 7.5 | 8.2 | 7.1 | 7.5 | 6.5 | 6.2 | set partner |  |
| 63 | Blessed Plate Gauntlet (250588) | 6.6 |  |  | 1.6 | 8.1 | 7.9 | 8.0 | 7.6 | 8.3 | 6.8 | 6.4 | set partner |  |
| 70 | Justice Gloves (273913) | 7.5 |  |  | 0.4 | 7.9 | 7.4 | 7.8 | 7.0 | 7.8 | 6.2 | 5.7 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 74 | Soulforge Fists (226982) | 6.5 |  |  | 1.2 | 7.7 | 7.2 | 7.6 | 6.9 | 7.5 | 6.3 | 5.9 | set partner |  |
| 78 | Lightforge Gauntlets (16724) | 6.1 |  |  | 1.3 | 7.4 | 7.0 | 7.3 | 6.7 | 7.2 | 6.1 | 5.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Savage Gladiator Grips (11730) | 6.0 |  |  | 1.0 | 7.0 | 7.0 | 7.1 | 6.6 | 7.3 | 5.4 | 5.1 | set partner |  |
| 90 | Imperial Plate Gauntlets (250589) | 5.9 |  |  | 1.2 | 7.1 | 6.7 | 7.0 | 6.5 | 7.0 | 5.8 | 5.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 102 | Beaststalker's Gloves (16676) | 5.9 |  |  | 0.5 | 6.4 | 6.5 | 6.6 | 6.2 | 6.8 | 4.8 | 4.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Shadowcraft Gloves (16712) | 5.5 |  |  | 0.5 | 6.0 | 6.4 | 6.2 | 6.0 | 6.6 | 4.6 | 4.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Cadaverous Gloves (14640) | 4.0 |  |  | 0.6 | 4.7 | 4.8 | 4.6 | 4.3 | 4.6 | 3.9 | 3.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 192 | Magister's Gloves (16684) | 2.8 |  |  | 1.2 | 4.0 | 4.1 | 3.9 | 3.7 | 4.1 | 3.4 | 3.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Devout Gloves (16692) | 2.5 |  |  | 1.2 | 3.6 | 3.6 | 3.6 | 3.4 | 3.8 | 3.1 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 217 | Wildheart Gloves (16717) | 1.7 |  |  | 1.5 | 3.2 | 3.2 | 3.2 | 3.0 | 3.1 | 2.8 | 2.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 2168 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rootbound Girdle (278240) | 12.2 |  |  |  | 12.2 | 16.4 | 12.2 | 11.4 | 13.2 | 9.5 | 8.9 | top |  |
| 2 | Lover's Guile (278965) | 9.4 |  |  |  | 9.4 | 15.3 | 9.8 | 9.0 | 10.4 | 7.0 | 6.6 | top |  |
| 3 | Girdle of the Drowned (278424) | 10.8 |  |  |  | 10.8 | 15.2 | 10.7 | 9.7 | 10.9 | 8.6 | 8.1 | top |  |
| 4 | Primeval Beast Girdle (278393) | 13.6 |  |  |  | 13.6 | 14.0 | 13.6 | 13.1 | 14.9 | 10.7 | 10.2 | top, current | yes |
| 5 | Wildkeeper's Cord (278204) | 7.4 |  |  |  | 7.4 | 14.1 | 7.3 | 6.4 | 7.7 | 5.8 | 5.5 | top |  |
| 6 | Waistband of Ala'ro (278320) | 9.5 |  |  |  | 9.5 | 14.0 | 9.4 | 8.5 | 9.9 | 7.5 | 7.1 | top |  |
| 7 | Soulforge Belt (226971) | 8.6 |  |  | 1.2 | 9.8 | 13.9 | 9.7 | 8.7 | 9.7 | 7.9 | 7.6 | top, guide |  |
| 8 | Fallen World Girdle (278926) | 12.3 |  |  |  | 12.3 | 11.2 | 12.4 | 11.7 | 13.7 | 10.3 | 9.6 | top |  |
| 9 | Moonsplitter Cord (278308) | 9.0 |  |  |  | 9.0 | 13.5 | 9.5 | 8.2 | 8.8 | 6.3 | 6.2 | top |  |
| 10 | Warbelt of the Wildlord (279497) | 9.8 |  |  |  | 9.8 | 13.4 | 9.7 | 8.8 | 10.1 | 7.8 | 7.3 | top |  |
| 11 | Shattering Star Girdle (278303) | 11.7 |  |  |  | 11.7 | 12.7 | 11.6 | 10.1 | 11.1 | 9.0 | 8.3 | top |  |
| 12 | Brigam Girdle (13142) | 8.4 |  |  |  | 8.4 | 12.3 | 8.3 | 7.4 | 8.4 | 6.6 | 6.1 | top, guide |  |
| 13 | Cord of Ancient Burden (278497) | 9.7 |  |  |  | 9.7 | 10.6 | 10.5 | 10.5 | 12.1 | 6.6 | 6.4 | top |  |
| 14 | Waistguard of Hidden Splendor (278916) | 11.9 |  |  |  | 11.9 | 10.3 | 11.8 | 9.9 | 10.2 | 9.0 | 8.6 | top |  |
| 15 | Marksman's Girdle (22232) | 6.8 |  |  |  | 6.8 | 11.6 | 7.2 | 6.6 | 7.2 | 4.8 | 4.7 | top |  |
| 16 | Belt of Fallen Kingdoms (278513) | 9.3 |  |  |  | 9.3 | 9.0 | 9.6 | 9.8 | 11.5 | 7.1 | 6.9 | top |  |
| 17 | Darklash Girdle (278951) | 10.9 |  |  |  | 10.9 | 10.6 | 11.2 | 10.0 | 10.8 | 7.8 | 7.3 | top |  |
| 18 | Worldbreaker Belt (278989) | 11.2 |  |  |  | 11.2 | 11.0 | 11.1 | 10.0 | 10.8 | 8.9 | 8.5 | top |  |
| 19 | Webwoven Sash (278659) | 6.2 |  |  |  | 6.2 | 10.8 | 6.1 | 5.5 | 6.6 | 4.9 | 4.5 | top |  |
| 20 | Redeemer's Waistcord (272405) | 10.7 |  |  |  | 10.7 | 9.6 | 10.6 | 9.3 | 10.3 | 8.2 | 7.6 | top |  |
| 21 | Lightforge Belt (16723) | 7.2 |  |  | 1.3 | 8.5 | 10.4 | 8.4 | 7.6 | 8.3 | 6.9 | 6.6 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Soulforge Waistguard (226986) | 8.5 |  |  | 1.2 | 9.7 | 9.3 | 9.6 | 9.0 | 10.1 | 7.7 | 7.2 | top, guide |  |
| 23 | Vindicator's Belt (272404) | 9.8 |  |  |  | 9.8 | 10.0 | 9.7 | 9.1 | 10.0 | 8.0 | 7.6 | top, guide |  |
| 24 | Frost Giant Belt (279517) | 10.0 |  |  |  | 10.0 | 9.1 | 9.9 | 8.6 | 9.2 | 7.7 | 7.3 | top |  |
| 25 | Warder's Waistguard (250573) | 8.6 |  |  |  | 8.6 | 8.6 | 8.8 | 8.6 | 9.9 | 6.5 | 6.2 | top, guide |  |
| 26 | Defiler's Plate Girdle (20204) | 8.8 |  |  | 0.9 | 9.8 | 8.8 | 9.7 | 8.5 | 8.9 | 7.7 | 7.3 | top |  |
| 28 | Starcaller Cord (279489) | 9.0 |  |  |  | 9.0 | 9.2 | 8.8 | 8.2 | 9.6 | 7.2 | 6.7 | top |  |
| 29 | Belt of Valor (16736) | 8.0 |  |  | 0.6 | 8.6 | 8.5 | 8.8 | 8.4 | 9.4 | 6.5 | 6.2 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Girdle of Soothing Winds (278295) | 9.2 |  |  |  | 9.2 | 8.4 | 9.0 | 7.8 | 8.6 | 7.0 | 6.5 | top |  |
| 37 | Soulforge Cord (226978) | 7.6 |  |  | 1.2 | 8.8 | 8.0 | 8.7 | 7.7 | 8.3 | 7.0 | 6.6 | top |  |
| 38 | Deathbone Girdle (14620) | 6.6 |  |  | 1.2 | 7.8 | 7.2 | 8.0 | 7.6 | 8.7 | 5.9 | 5.5 | guide |  |
| 39 | Justicar's Waistguard (250575) | 8.3 |  |  |  | 8.3 | 8.4 | 8.2 | 7.7 | 8.6 | 6.7 | 6.3 | guide |  |
| 41 | Sentinel's Waistguard (250572) | 7.3 |  |  |  | 7.3 | 7.0 | 7.5 | 7.2 | 8.4 | 5.3 | 5.0 | guide |  |
| 45 | Bloodmail Belt (14614) | 6.6 |  |  | 1.3 | 7.8 | 8.1 | 8.0 | 7.5 | 8.3 | 6.2 | 5.9 | set partner |  |
| 48 | Officer's Waistguard (250571) | 7.8 |  |  |  | 7.8 | 7.8 | 7.9 | 7.3 | 8.1 | 5.9 | 5.5 | guide |  |
| 49 | Blessed Plate Belt (250592) | 6.4 |  |  | 1.6 | 8.0 | 8.0 | 7.9 | 7.5 | 8.0 | 6.8 | 6.5 | set partner |  |
| 68 | Goregasher Support (275623) | 6.8 |  |  |  | 6.8 | 6.4 | 6.7 | 6.1 | 7.0 | 5.4 | 4.9 | guide |  |
| 72 | Clutchlord's Support (275626) | 6.8 |  |  |  | 6.8 | 6.2 | 6.6 | 6.0 | 6.9 | 5.3 | 4.7 | guide |  |
| 87 | Shadowcraft Belt (16713) | 5.4 |  |  | 0.5 | 5.9 | 6.4 | 6.1 | 5.9 | 6.5 | 4.5 | 4.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Imperial Plate Belt (12424) | 5.2 |  |  | 1.2 | 6.4 | 6.1 | 6.4 | 5.9 | 6.4 | 5.3 | 5.0 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 111 | Beaststalker's Belt (16680) | 5.1 |  |  | 0.5 | 5.6 | 5.8 | 5.8 | 5.4 | 5.9 | 4.3 | 4.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Cadaverous Belt (14636) | 4.1 |  |  | 0.6 | 4.7 | 4.9 | 4.8 | 4.7 | 5.4 | 4.0 | 3.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 152 | Cord of Elements (16673) | 3.7 |  |  | 1.3 | 4.9 | 4.7 | 4.9 | 4.4 | 4.9 | 4.0 | 3.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 153 | Dreadmist Belt (16702) | 3.4 |  |  | 1.2 | 4.6 | 4.7 | 4.5 | 4.2 | 4.9 | 3.8 | 3.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Wildheart Belt (16716) | 2.9 |  |  | 1.5 | 4.4 | 4.3 | 4.3 | 4.0 | 4.4 | 3.7 | 3.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 186 | Magister's Belt (16685) | 2.6 |  |  | 1.2 | 3.8 | 3.8 | 3.7 | 3.4 | 3.9 | 3.1 | 3.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 202 | Devout Belt (16696) | 1.8 |  |  | 1.2 | 3.0 | 3.0 | 2.9 | 2.6 | 2.9 | 2.5 | 2.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (57 of 2633 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Legplates of Predatory Instinct (278411) | 15.8 |  |  |  | 15.8 | 21.9 | 15.6 | 13.9 | 15.7 | 12.4 | 11.7 | top |  |
| 2 | Justice Legguards (280940) | 15.6 |  |  | 0.9 | 16.5 | 21.8 | 16.5 | 15.1 | 17.3 | 12.7 | 11.9 | top, current: Justice Battleplate: 3 piece bonus not modelled |  |
| 3 | Titanic Leggings (22385) | 13.3 |  |  |  | 13.3 | 21.0 | 13.3 | 11.2 | 12.0 | 10.3 | 9.9 | top |  |
| 4 | Mortal King Legguards (278486) | 19.9 |  |  |  | 19.9 | 19.2 | 20.6 | 18.3 | 20.3 | 13.7 | 12.8 | top |  |
| 5 | Outrider's Chain Leggings (22673) | 15.3 |  |  |  | 15.3 | 19.6 | 15.8 | 14.3 | 15.6 | 11.0 | 10.5 | top |  |
| 6 | Outrider's Plate Legguards (22651) | 16.0 |  |  |  | 16.0 | 19.0 | 15.8 | 13.8 | 15.3 | 12.3 | 11.5 | top |  |
| 7 | Legguards of the Last Stand (278267) | 16.1 |  |  |  | 16.1 | 16.0 | 16.2 | 16.1 | 18.9 | 12.4 | 11.6 | top |  |
| 8 | Justice Legguards (273916) | 13.2 |  |  | 0.9 | 14.1 | 18.7 | 14.2 | 12.9 | 14.9 | 10.9 | 10.2 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 9 | Dreadspun Legwraps (278934) | 12.0 |  |  |  | 12.0 | 18.3 | 11.9 | 10.0 | 12.0 | 9.3 | 8.9 | top |  |
| 10 | Talusguard Legplates (278920) | 15.1 |  |  |  | 15.1 | 14.1 | 15.4 | 15.1 | 17.8 | 13.0 | 12.2 | top |  |
| 11 | Wildweave Pants (278389) | 10.1 |  |  |  | 10.1 | 17.5 | 9.9 | 9.0 | 10.6 | 8.0 | 7.6 | top |  |
| 12 | Overgrowth Leggings (279516) | 12.5 |  |  |  | 12.5 | 17.0 | 12.3 | 11.2 | 13.0 | 9.9 | 9.3 | top |  |
| 13 | Undertow Legplates (278932) | 16.9 |  |  |  | 16.9 | 16.3 | 16.8 | 14.9 | 15.6 | 13.4 | 12.9 | top |  |
| 14 | Prestor's Stride (278553) | 12.2 |  |  |  | 12.2 | 16.7 | 12.5 | 11.5 | 12.9 | 8.8 | 8.3 | top |  |
| 15 | Soulforge Legguards (226988) | 14.2 |  |  | 1.2 | 15.4 | 14.6 | 15.5 | 14.6 | 16.6 | 12.6 | 11.9 | top, guide |  |
| 16 | Nightsaber Leggings (279488) | 11.8 |  |  |  | 11.8 | 16.6 | 12.1 | 11.3 | 13.1 | 8.5 | 7.9 | top |  |
| 17 | Leggings of the White Summit (278319) | 11.6 |  |  |  | 11.6 | 16.4 | 11.4 | 9.9 | 11.3 | 8.8 | 8.2 | top |  |
| 18 | Justice Leggings (280927) | 16.2 |  |  | 0.2 | 16.4 | 15.3 | 16.2 | 14.3 | 15.7 | 12.8 | 12.0 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 19 | Dusksong Dungarees (278294) | 15.0 |  |  |  | 15.0 | 15.0 | 15.9 | 13.8 | 16.3 | 9.7 | 9.1 | top |  |
| 20 | Greatbear Legguards (278958) | 12.9 |  |  |  | 12.9 | 13.4 | 13.7 | 13.0 | 15.6 | 8.3 | 7.7 | top |  |
| 21 | Azerothium Legplates (279265) | 15.0 |  |  |  | 15.0 | 14.8 | 15.1 | 14.0 | 15.6 | 11.4 | 10.6 | top, guide |  |
| 22 | Leggings of Ancient Council (278443) | 15.0 |  |  |  | 15.0 | 14.3 | 14.8 | 13.2 | 14.4 | 11.8 | 11.1 | top |  |
| 23 | Legplates of Vigilance (22328) | 11.5 |  |  |  | 11.5 | 14.9 | 11.9 | 11.1 | 13.0 | 8.2 | 7.7 | top, guide |  |
| 24 | Justice Legplates (280933) | 14.5 |  |  | 0.4 | 14.9 | 13.4 | 14.7 | 12.9 | 14.1 | 11.5 | 10.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 26 | Justice Leggings (273908) | 13.9 |  |  | 0.2 | 14.0 | 12.9 | 13.9 | 12.2 | 13.3 | 10.9 | 10.2 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 27 | Legplates of Valor (16732) | 12.9 |  |  | 0.6 | 13.5 | 13.0 | 13.6 | 12.6 | 14.0 | 11.4 | 10.7 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Pristine Scorpid Leggings (252606) | 13.5 |  |  |  | 13.5 | 13.9 | 13.4 | 12.3 | 13.1 | 11.0 | 10.8 | top |  |
| 30 | Outrider's Leather Pants (22740) | 13.2 |  |  |  | 13.2 | 13.0 | 13.5 | 12.4 | 13.7 | 9.5 | 8.8 | top |  |
| 31 | Enriched Thorium Leggings (250596) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | 11.8 | 13.5 | 9.4 | 8.7 | top, guide |  |
| 32 | Cloudkeeper Legplates (14554) | 13.7 | -0.8 |  |  | 12.9 | 12.9 | 13.2 | 12.2 | 13.5 | 9.6 | 8.9 | top |  |
| 33 | Magically Fortified Legguards (284261) | 12.3 |  |  |  | 12.3 | 11.8 | 12.3 | 11.6 | 13.2 | 9.5 | 8.8 | guide |  |
| 34 | Justice Legplates (273912) | 12.6 |  |  | 0.4 | 13.0 | 11.7 | 12.9 | 11.2 | 12.3 | 10.1 | 9.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 36 | Miststalker Leggings (278414) | 12.6 |  |  |  | 12.6 | 12.3 | 12.5 | 10.9 | 11.5 | 9.9 | 9.7 | top |  |
| 37 | Soulforge Legplates (226972) | 11.4 |  |  | 1.2 | 12.6 | 12.2 | 12.4 | 11.4 | 12.5 | 10.2 | 9.6 | top |  |
| 40 | Warmaster Legguards (12935) | 9.6 |  |  |  | 9.6 | 9.2 | 10.1 | 10.4 | 12.3 | 8.2 | 7.8 | guide |  |
| 42 | Deathbone Legguards (14623) | 9.7 |  |  | 1.2 | 10.9 | 10.0 | 11.2 | 10.5 | 12.0 | 8.0 | 7.6 | guide |  |
| 45 | Legplates of the Eternal Guardian (11927) | 8.2 |  |  |  | 8.2 | 7.9 | 8.9 | 9.9 | 11.9 | 5.9 | 5.7 | guide |  |
| 46 | Blessed Plate Leggings (250591) | 10.1 |  |  | 1.6 | 11.7 | 11.3 | 11.5 | 10.8 | 11.9 | 9.7 | 9.0 | set partner |  |
| 47 | Lightforge Legplates (16728) | 10.5 |  |  | 1.3 | 11.8 | 11.5 | 11.9 | 10.9 | 11.8 | 9.3 | 8.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Enchanted Thorium Leggings (12619) | 11.0 |  |  |  | 11.0 | 10.4 | 11.1 | 10.4 | 11.8 | 8.3 | 7.7 | guide |  |
| 53 | Wraithplate Leggings (18690) | 10.3 |  |  |  | 10.3 | 9.3 | 10.4 | 10.3 | 11.5 | 8.2 | 7.7 | guide |  |
| 55 | Savage Gladiator Leggings (11728) | 9.5 |  |  | 1.0 | 10.5 | 10.8 | 10.7 | 10.2 | 11.3 | 8.1 | 7.6 | set partner |  |
| 61 | Defias Enforcer's Legguards (276746) | 6.0 |  |  |  | 6.0 | 10.9 | 6.4 | 6.0 | 6.5 | 4.3 | 4.2 | unvalued: set not in the sim |  |
| 67 | Soulforge Leggings (226980) | 9.5 |  |  | 1.2 | 10.7 | 10.0 | 10.5 | 9.6 | 10.4 | 8.6 | 8.0 | set partner |  |
| 70 | Bloodmail Legguards (14612) | 8.6 |  |  | 1.3 | 9.9 | 10.0 | 10.0 | 9.3 | 10.3 | 7.7 | 7.3 | set partner |  |
| 74 | Imperial Plate Leggings (12429) | 8.8 |  |  | 1.2 | 10.0 | 9.4 | 9.9 | 9.1 | 10.0 | 8.1 | 7.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 75 | Beaststalker's Pants (16678) | 8.8 |  |  | 0.5 | 9.4 | 9.9 | 9.8 | 9.2 | 10.0 | 6.9 | 6.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Leggings (16687) | 4.7 |  |  | 1.2 | 5.9 | 9.8 | 5.8 | 5.2 | 6.1 | 4.8 | 4.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Krol'dok Warplate Legplates (287013) | 8.3 |  |  |  | 8.3 | 7.7 | 8.4 | 8.0 | 9.2 | 6.1 | 5.7 | guide: set not in the sim |  |
| 91 | Shadowcraft Pants (16709) | 7.6 |  |  | 0.5 | 8.1 | 8.7 | 8.5 | 8.2 | 9.1 | 6.0 | 5.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Kilt of Elements (16668) | 6.4 |  |  | 1.3 | 7.7 | 7.5 | 7.6 | 7.0 | 7.7 | 6.3 | 6.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Wildheart Kilt (16719) | 5.8 |  |  | 1.5 | 7.3 | 7.4 | 7.1 | 6.7 | 7.5 | 6.1 | 5.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Stormshroud Pants (15057) | 6.7 |  |  | 0.3 | 7.0 | 5.7 | 7.3 | 6.2 | 6.6 | 5.4 | 5.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 148 | Cadaverous Leggings (14638) | 5.8 |  |  | 0.6 | 6.5 | 6.6 | 6.5 | 6.3 | 7.2 | 5.4 | 5.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 177 | Dreadmist Leggings (16699) | 4.8 |  |  | 1.2 | 6.0 | 6.1 | 5.9 | 5.5 | 6.4 | 5.0 | 4.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | The Postmaster's Trousers (13389) | 4.6 |  |  | 1.3 | 5.9 | 6.1 | 5.8 | 5.4 | 6.2 | 4.9 | 4.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 215 | Devout Skirt (16694) | 3.8 |  |  | 1.2 | 4.9 | 5.0 | 4.8 | 4.5 | 5.2 | 4.1 | 3.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (48 of 2208 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 8.6 |  |  |  | 8.6 | 16.9 | 8.5 | 7.5 | 8.9 | 6.7 | 6.3 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 9.9 |  |  |  | 9.9 | 15.4 | 10.3 | 9.2 | 10.4 | 7.1 | 6.8 | top |  |
| 3 | Monolith Sabatons (278439) | 11.4 |  |  |  | 11.4 | 15.2 | 11.7 | 10.5 | 12.4 | 8.5 | 8.1 | top |  |
| 4 | Justice Sabatons (280939) | 12.8 |  |  | 0.9 | 13.7 | 13.2 | 14.0 | 12.9 | 14.9 | 9.8 | 9.1 | top, current: Justice Battleplate: 3 piece bonus not modelled | yes |
| 5 | Dreadbound Sabatons (278974) | 13.7 |  |  |  | 13.7 | 13.9 | 13.7 | 13.2 | 14.8 | 10.9 | 10.4 | top |  |
| 6 | Ashleaf Treads (278409) | 8.8 |  |  |  | 8.8 | 13.9 | 8.9 | 8.3 | 10.1 | 6.4 | 6.0 | top |  |
| 7 | Justice Greaves (280926) | 13.5 |  |  | 0.2 | 13.6 | 12.9 | 13.5 | 12.0 | 13.0 | 10.8 | 10.2 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 8 | Direclaw Greaves (278459) | 13.6 |  |  |  | 13.6 | 13.4 | 13.5 | 12.1 | 12.8 | 10.9 | 10.5 | top |  |
| 9 | Justice Sabatons (273919) | 11.3 |  |  | 0.9 | 12.2 | 11.8 | 12.5 | 11.5 | 13.3 | 8.7 | 8.1 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 10 | Earthshaker Sabatons (278961) | 12.1 |  |  |  | 12.1 | 11.6 | 12.6 | 11.2 | 13.1 | 8.1 | 7.4 | top |  |
| 11 | Bloodmail Boots (14616) | 7.2 |  |  | 1.3 | 8.4 | 12.8 | 8.5 | 7.7 | 8.6 | 6.6 | 6.3 | top |  |
| 12 | Depleted Thorium Sabatons (279263) | 12.3 |  |  |  | 12.3 | 12.2 | 12.1 | 11.3 | 12.6 | 9.9 | 9.3 | top, guide |  |
| 13 | Justice Treads (280932) | 11.7 |  |  | 0.4 | 12.1 | 10.8 | 11.9 | 10.3 | 11.3 | 9.3 | 8.7 | top, guide: Justice Armor: 3 piece bonus not modelled |  |
| 14 | Grovewalker Treads (278211) | 6.8 |  |  |  | 6.8 | 11.9 | 7.2 | 6.7 | 7.3 | 5.0 | 4.9 | top |  |
| 15 | Windreaver Greaves (13967) | 7.0 |  |  |  | 7.0 | 11.8 | 7.4 | 6.8 | 7.4 | 5.1 | 4.9 | top |  |
| 16 | Justice Greaves (273911) | 11.4 |  |  | 0.2 | 11.6 | 10.8 | 11.4 | 10.1 | 10.7 | 9.0 | 8.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 17 | Soulforge Sabatons (226991) | 9.8 |  |  | 1.2 | 10.9 | 10.3 | 10.8 | 10.1 | 11.4 | 8.6 | 8.0 | top, guide |  |
| 18 | Pulsewalker Boots (278919) | 11.0 |  |  |  | 11.0 | 10.7 | 11.3 | 10.2 | 11.0 | 7.9 | 7.5 | top |  |
| 19 | Rootbreaker Boots (278214) | 10.8 |  |  |  | 10.8 | 10.7 | 10.9 | 10.2 | 11.2 | 8.3 | 7.7 | top |  |
| 20 | Broodweaver's Sabatons (279496) | 11.2 |  |  |  | 11.2 | 10.9 | 11.1 | 10.2 | 11.2 | 9.0 | 8.4 | top |  |
| 21 | Stillwater Striders (278930) | 10.5 |  |  |  | 10.5 | 10.5 | 10.9 | 9.9 | 10.8 | 7.5 | 7.1 | top |  |
| 22 | Greaves of Withering Despair (22240) | 6.6 |  |  |  | 6.6 | 10.8 | 6.5 | 5.8 | 6.6 | 5.1 | 4.9 | top |  |
| 23 | Soulforge Warboots (226974) | 9.5 |  |  | 1.2 | 10.7 | 10.4 | 10.5 | 9.7 | 10.6 | 8.7 | 8.2 | top, guide |  |
| 24 | Defiler's Plate Greaves (20208) | 9.2 |  |  | 0.9 | 10.1 | 10.0 | 10.2 | 9.6 | 10.3 | 7.9 | 7.5 | top |  |
| 25 | Foreststalker Treads (278480) | 10.0 |  |  |  | 10.0 | 9.8 | 10.3 | 9.3 | 10.3 | 7.2 | 6.8 | top |  |
| 26 | Justice Treads (273915) | 9.9 |  |  | 0.4 | 10.3 | 9.0 | 10.2 | 8.7 | 9.4 | 7.9 | 7.4 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 27 | Warder's Sabatons (250563) | 8.7 |  |  |  | 8.7 | 8.5 | 8.9 | 8.5 | 9.8 | 6.6 | 6.2 | guide |  |
| 30 | Boots of Valor (16734) | 8.6 |  |  | 0.6 | 9.2 | 8.7 | 9.2 | 8.6 | 9.6 | 7.1 | 6.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Master Cannoneer Boots (13381) | 7.8 |  |  |  | 7.8 | 7.5 | 7.8 | 7.8 | 9.3 | 6.2 | 5.6 | guide |  |
| 33 | Deathbone Sabatons (14621) | 7.0 |  |  | 1.2 | 8.2 | 7.5 | 8.4 | 7.9 | 8.9 | 6.1 | 5.8 | guide |  |
| 34 | Savage Gladiator Greaves (11731) | 7.3 |  |  | 1.0 | 8.3 | 8.6 | 8.5 | 8.1 | 8.9 | 6.5 | 6.1 | set partner |  |
| 37 | Sapphiron's Scale Boots (13070) | 8.6 |  |  |  | 8.6 | 8.4 | 8.7 | 8.0 | 8.8 | 6.6 | 6.1 | guide |  |
| 41 | Lightforge Boots (16725) | 7.4 |  |  | 1.3 | 8.7 | 8.1 | 8.6 | 7.9 | 8.7 | 7.1 | 6.5 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Shadowcraft Boots (16711) | 6.3 |  |  | 0.5 | 6.8 | 8.6 | 7.1 | 6.8 | 7.5 | 5.0 | 4.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Soulforge Treads (226983) | 7.2 |  |  | 1.2 | 8.4 | 7.8 | 8.3 | 7.5 | 8.1 | 6.8 | 6.4 | set partner |  |
| 55 | Beaststalker's Boots (16675) | 7.1 |  |  | 0.5 | 7.6 | 8.0 | 8.0 | 7.6 | 8.2 | 5.6 | 5.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Blessed Plate Boots (250587) | 6.3 |  |  | 1.6 | 7.9 | 7.7 | 7.8 | 7.3 | 7.8 | 6.7 | 6.3 | set partner |  |
| 67 | Entrenching Boots (22270) | 7.6 |  |  |  | 7.6 | 7.4 | 7.6 | 7.1 | 7.9 | 5.9 | 5.6 | guide |  |
| 69 | Boots of Elements (16670) | 6.1 |  |  | 1.3 | 7.3 | 7.8 | 7.5 | 7.2 | 7.6 | 6.1 | 5.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Imperial Plate Boots (12426) | 6.4 |  |  | 1.2 | 7.6 | 7.1 | 7.5 | 6.9 | 7.5 | 6.3 | 5.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 126 | Dreadmist Sandals (16704) | 4.4 |  |  | 1.2 | 5.6 | 5.6 | 5.4 | 5.2 | 6.0 | 4.6 | 4.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Cadaverous Walkers (14641) | 5.0 |  |  | 0.6 | 5.7 | 5.5 | 5.5 | 5.2 | 5.9 | 4.6 | 4.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 146 | The Postmaster's Treads (13391) | 4.1 |  |  | 1.3 | 5.3 | 5.4 | 5.2 | 4.9 | 5.6 | 4.4 | 4.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 187 | Wildheart Boots (16715) | 3.2 |  |  | 1.5 | 4.7 | 4.5 | 4.6 | 4.3 | 4.8 | 3.9 | 3.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 205 | Magister's Boots (16682) | 3.1 |  |  | 1.2 | 4.2 | 4.4 | 4.2 | 3.9 | 4.4 | 3.6 | 3.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 207 | Defias Enforcer's Prowlers (287021) | 4.1 |  |  |  | 4.1 | 4.1 | 4.0 | 3.8 | 4.3 | 3.3 | 2.9 | unvalued: set not in the sim |  |
| 221 | Devout Sandals (16691) | 2.5 |  |  | 1.2 | 3.7 | 3.6 | 3.6 | 3.4 | 3.8 | 3.1 | 2.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 232 | Stormcloth Boots (10039) | 3.1 |  |  |  | 3.1 | 3.2 | 3.0 | 2.9 | 3.4 | 2.5 | 2.3 | unvalued: set not in the sim |  |

## finger (45 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 5.8 |  |  |  | 5.8 | 13.5 | 6.1 | 5.5 | 6.3 | 4.3 | 4.3 | top |  |
| 2 | Gloomrunner's Ring (278426) | 5.9 |  |  |  | 5.9 | 12.8 | 6.1 | 5.5 | 6.5 | 4.2 | 4.0 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 5.2 |  |  |  | 5.2 | 11.2 | 5.1 | 4.6 | 5.6 | 4.2 | 4.0 | top |  |
| 4 | Signet of Darkhallow (278981) | 5.6 |  |  |  | 5.6 | 11.1 | 5.5 | 4.9 | 6.1 | 4.4 | 4.2 | top |  |
| 5 | Cutthroat's Signet (272408) | 4.7 |  |  |  | 4.7 | 9.5 | 5.0 | 4.6 | 5.3 | 3.4 | 3.2 | top, guide |  |
| 6 | Don Julio's Band (19325) | 5.6 |  |  |  | 5.6 | 9.4 | 5.6 | 4.5 | 5.0 | 4.1 | 4.0 | top, guide |  |
| 7 | Rune Band of Wizardry (22339) | 4.3 |  |  |  | 4.3 | 9.0 | 4.3 | 3.9 | 4.7 | 3.5 | 3.4 | top, guide |  |
| 8 | Warden's Signet of Ferocity (275981) | 4.5 |  |  |  | 4.5 | 9.0 | 4.4 | 4.0 | 4.7 | 3.5 | 3.3 | top, guide |  |
| 9 | Ring of Last Light (278311) | 5.9 |  |  |  | 5.9 | 8.9 | 5.9 | 4.9 | 5.4 | 4.4 | 4.2 | top |  |
| 10 | The Uncertain Circle (278945) | 7.2 |  |  |  | 7.2 | 7.9 | 7.9 | 7.3 | 8.7 | 4.2 | 3.9 | top |  |
| 11 | Watcher's Signet of Ferocity (275976) | 4.1 |  |  |  | 4.1 | 8.5 | 4.0 | 3.6 | 4.3 | 3.2 | 3.0 | top |  |
| 12 | Tracker's Signet of Ferocity (275972) | 3.6 |  |  |  | 3.6 | 8.0 | 3.5 | 3.1 | 3.7 | 2.8 | 2.6 | top |  |
| 13 | Warden's Signet of Vigilance (275984) | 5.9 |  |  |  | 5.9 | 5.9 | 6.5 | 6.1 | 7.9 | 3.0 | 2.7 | top, current |  |
| 14 | Initiate's Signet of Ferocity (275968) | 3.3 |  |  |  | 3.3 | 7.7 | 3.3 | 2.9 | 3.5 | 2.6 | 2.4 | top |  |
| 15 | Tarnished Elven Ring (18500) | 3.0 |  |  |  | 3.0 | 7.7 | 3.2 | 2.9 | 3.3 | 2.2 | 2.2 | top |  |
| 16 | Purified Loop (278927) | 6.3 |  |  |  | 6.3 | 7.0 | 6.3 | 6.3 | 7.6 | 4.9 | 4.7 | top |  |
| 17 | Venomvessel Ring (280015) | 2.9 |  |  |  | 2.9 | 7.6 | 2.8 | 2.4 | 3.1 | 2.2 | 2.0 | top, guide |  |
| 18 | Channeler's Ring (272406) | 2.8 |  |  |  | 2.8 | 7.5 | 2.8 | 2.4 | 2.8 | 2.2 | 2.2 | top |  |
| 19 | Ring of Violet Diamonds (278921) | 6.5 |  |  |  | 6.5 | 7.4 | 6.8 | 6.3 | 7.4 | 4.2 | 4.1 | top, current |  |
| 20 | Watcher's Signet of Vigilance (275980) | 5.5 |  |  |  | 5.5 | 5.5 | 6.1 | 5.7 | 7.4 | 2.7 | 2.5 | top |  |
| 21 | Ring of Root and Star (278506) | 5.7 |  |  |  | 5.7 | 5.8 | 6.2 | 5.7 | 7.2 | 3.0 | 2.7 | top |  |
| 22 | Blackstone Ring (17713) | 2.8 |  |  |  | 2.8 | 7.2 | 2.7 | 2.4 | 2.8 | 2.1 | 2.1 | top, guide |  |
| 23 | Warden's Signet of Brilliance (275982) | 7.2 |  |  |  | 7.2 | 7.1 | 7.1 | 6.4 | 7.1 | 5.7 | 5.4 | top, guide |  |
| 24 | Basaltus' Seal (278269) | 5.9 |  |  |  | 5.9 | 5.5 | 6.0 | 5.8 | 7.2 | 5.4 | 5.0 | top |  |
| 25 | Band of the Better Half (284716) | 5.7 |  |  |  | 5.7 | 6.1 | 6.2 | 5.5 | 6.8 | 3.2 | 2.9 | top |  |
| 26 | Nighthunt Signet (278547) | 6.0 |  |  |  | 6.0 | 6.8 | 6.1 | 5.9 | 6.8 | 4.7 | 4.5 | top |  |
| 27 | Tracker's Signet of Vigilance (275975) | 5.1 |  |  |  | 5.1 | 5.1 | 5.7 | 5.3 | 6.8 | 2.5 | 2.3 | top |  |
| 28 | Watcher's Signet of Brilliance (275977) | 6.3 |  |  |  | 6.3 | 6.1 | 6.2 | 5.5 | 6.1 | 4.9 | 4.7 | top |  |
| 29 | Nordrassil's Ward (279518) | 4.9 |  |  |  | 4.9 | 4.8 | 5.0 | 4.9 | 6.1 | 3.4 | 3.1 | top |  |
| 30 | Initiate's Signet of Vigilance (275971) | 4.4 |  |  |  | 4.4 | 4.5 | 5.0 | 4.6 | 6.0 | 2.0 | 1.9 | top |  |
| 31 | Don Mauricio's Band of Domination (22433) | 5.7 |  |  |  | 5.7 | 5.3 | 5.6 | 4.9 | 5.3 | 4.4 | 4.1 | top, guide |  |
| 33 | Ring of Feral Hunger (279512) | 5.0 |  |  |  | 5.0 | 5.5 | 4.8 | 4.6 | 5.4 | 4.0 | 3.8 | top |  |
| 34 | Dragonslayer's Signet (18403) | 5.3 |  |  |  | 5.3 | 4.7 | 5.2 | 4.4 | 4.8 | 3.9 | 3.7 | top |  |
| 35 | Tracker's Signet of Brilliance (275973) | 5.2 |  |  |  | 5.2 | 4.9 | 5.2 | 4.5 | 4.9 | 4.0 | 3.8 | top |  |
| 37 | Initiate's Signet of Brilliance (275969) | 4.6 |  |  |  | 4.6 | 4.2 | 4.6 | 3.9 | 4.2 | 3.5 | 3.4 | top |  |
| 39 | The Postmaster's Seal (13392) | 3.0 |  |  | 1.3 | 4.2 | 4.6 | 4.2 | 4.1 | 4.6 | 3.7 | 3.6 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 42 | Drakeclaw Band of the Monkey (10795, suffix 609) | 3.4 |  |  |  | 3.4 | 3.7 | 3.7 | 3.7 | 4.4 | 2.3 | 2.2 | guide |  |
| 43 | Ring of Awareness (272409) | 3.1 |  |  |  | 3.1 | 3.3 | 3.4 | 3.5 | 4.4 | 2.1 | 2.0 | guide |  |
| 46 | Ezra's Seal of Authenticity (276396) | 2.9 |  |  |  | 2.9 | 3.1 | 3.1 | 3.2 | 4.2 | 2.3 | 2.2 | guide |  |
| 47 | Band of the Steadfast Hero (22331) | 3.1 |  |  |  | 3.1 | 3.1 | 3.2 | 3.3 | 4.1 | 2.1 | 2.0 | guide |  |
| 48 | Band of Flesh (13373) | 3.6 |  |  |  | 3.6 | 3.6 | 3.5 | 3.3 | 4.0 | 2.7 | 2.4 | guide |  |
| 58 | Blood of the Martyr (17045) | 3.4 |  |  |  | 3.4 | 3.7 | 3.3 | 3.1 | 3.8 | 2.7 | 2.5 | guide |  |
| 72 | Ouroboros Ring (260216) | 3.3 |  |  |  | 3.3 | 3.1 | 3.2 | 3.0 | 3.5 | 2.6 | 2.2 | guide |  |
| 116 | Naglering (11669) | 2.5 | -0.8 |  |  | 1.7 | 1.6 | 1.8 | 1.8 | 2.4 | 0.9 | 0.7 | guide |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cannonball Runner (13382) | 0.6 | 6.2 |  |  | 6.8 | 9.0 | 6.8 | 6.6 | 6.8 | 6.6 | 6.6 | top |  |
| 2 | Prism of Duality (278304) | 1.5 | 0.7 |  |  | 2.2 | 7.4 | 2.2 | 1.8 | 2.1 | 1.8 | 1.8 | top | yes |
| 3 | Left Tusk of Umbrinoth (278990) | 1.4 |  |  |  | 1.4 | 6.2 | 1.4 | 1.1 | 1.3 | 1.0 | 1.0 | top |  |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | 6.1 | top, current |  |
| 5 | Smolderweb's Eye (13213) | 1.3 |  |  |  | 1.3 | 5.7 | 1.3 | 1.0 | 1.4 | 1.0 | 1.0 | top, guide |  |
| 6 | Blackhand's Breadth (13965) | 2.5 | 2.9 |  |  | 5.4 | 4.8 | 5.4 | 4.8 | 4.7 | 4.7 | 4.6 | top, current | yes |
| 7 | Adaptive Combat Assistant (272437) | 2.6 | 1.4 |  |  | 4.0 | 4.1 | 4.5 | 4.0 | 4.8 | 2.2 | 2.1 | top, guide |  |
| 8 | Rune of the Guard Captain (19120) | 1.4 |  |  |  | 1.4 | 4.5 | 1.4 | 1.1 | 1.3 | 1.1 | 1.1 | top, current |  |
| 9 | Weakness Analyzer (272438) | 2.9 | 0.9 |  |  | 3.8 | 4.4 | 3.8 | 3.8 | 4.2 | 3.5 | 3.4 | top |  |
| 10 | Infernal Lasso (219345) | 1.3 | 2.5 |  |  | 3.8 | 4.1 | 3.8 | 3.8 | 3.9 | 3.6 | 3.6 | top |  |
| 11 | Defender's Grip Stabilizer (272440) | 1.6 | 1.1 |  |  | 2.6 | 2.8 | 3.1 | 3.4 | 4.0 | 1.7 | 1.9 | top, guide |  |
| 12 | Seed of Eternity (278208) | 2.6 |  |  |  | 2.6 | 2.6 | 2.8 | 3.0 | 3.9 | 1.5 | 1.5 | top |  |
| 13 | Vigilance Charm (18370) | 0.9 | 2.7 |  |  | 3.5 | 3.7 | 3.5 | 3.5 | 3.6 | 3.4 | 3.4 | top |  |
| 14 | Arena Grand Master (19024) | 0.3 | 2.2 |  |  | 2.5 | 2.6 | 2.7 | 3.2 | 3.7 | 2.7 | 2.8 | top, guide |  |
| 15 | Onyxia Blood Talisman (18406) | 1.5 |  |  |  | 1.5 | 1.7 | 1.9 | 3.0 | 3.6 | 1.0 | 1.3 | top |  |
| 16 | Behemoth Bones (280065) | 1.2 | 1.9 |  |  | 3.1 | 3.4 | 3.1 | 3.0 | 3.0 | 2.9 | 2.9 | top |  |
| 17 | The Hanging Thread (278939) | 3.1 |  |  |  | 3.1 | 3.2 | 3.0 | 2.4 | 3.4 | 2.4 | 2.3 | top |  |
| 18 | Right Tusk of Umbrinoth (280573) | 2.6 |  |  |  | 2.6 | 2.7 | 3.1 | 2.6 | 3.3 | 0.8 | 0.7 | top |  |
| 19 | Defiler's Talisman (20072) | 1.6 | 1.4 |  |  | 3.0 | 2.9 | 2.9 | 2.8 | 3.3 | 2.6 | 2.4 | top |  |
| 20 | Frostwolf Insignia Rank 6 (17909) | 0.6 |  |  |  | 0.6 | 0.9 | 1.2 | 2.0 | 3.0 | 1.1 | 1.2 | top, unvalued: unmodelled use |  |
| 21 | Briarwood Reed (12930) | 2.4 |  |  |  | 2.4 | 2.9 | 2.4 | 2.4 | 2.7 | 2.1 | 2.1 | top, guide |  |
| 22 | The Lion Horn of Stormwind (14557) | 1.0 | 1.0 |  |  | 2.0 | 2.1 | 2.2 | 2.4 | 2.9 | 1.4 | 1.5 | top, guide |  |
| 23 | Defiler's Talisman (21115) | 1.4 | 1.2 |  |  | 2.6 | 2.5 | 2.5 | 2.5 | 2.8 | 2.3 | 2.1 | top |  |
| 24 | Everlook Delivery Bot (274760) | 0.0 | 2.6 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | 2.6 | top |  |
| 25 | Jewel of the Guard Captain (270225) | 2.6 |  |  |  | 2.6 | 2.5 | 2.5 | 2.2 | 2.3 | 2.0 | 2.0 | top |  |
| 26 | Hand of Justice (11815) | 0.4 | 2.0 |  |  | 2.4 | 2.5 | 2.4 | 2.4 | 2.4 | 2.3 | 2.3 | top |  |
| 27 | Ankh of Life (1713) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | 2.5 | top |  |
| 28 | Everlook Pathcarver (274759) | 0.2 | 1.9 |  |  | 2.1 | 2.2 | 2.1 | 2.2 | 2.4 | 2.2 | 2.1 | top |  |
| 31 | Darkmoon Card: Maelstrom (19289) | 0.0 | 2.3 |  |  | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top, guide |  |
| 32 | Darkmoon Card: Heroism (19287) | 0.0 | 2.1 |  |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | top |  |
| 33 | Major Recombobulator (18637) | 0.0 | 2.1 |  |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | top |  |
| 34 | Shen'dralar Relic (277559) | 1.7 |  |  |  | 1.7 | 1.5 | 1.6 | 1.3 | 2.1 | 1.3 | 1.1 | guide |  |
| 39 | Mark of Tyranny (13966) | 0.3 | 0.3 |  |  | 0.6 | 0.8 | 0.9 | 1.3 | 1.8 | 0.8 | 0.9 | guide |  |
| 45 | Heart of Wyrmthalak (22321) | 0.0 | 1.4 |  |  | 1.5 | 1.4 | 1.5 | 1.5 | 1.4 | 1.5 | 1.5 | guide |  |
| 46 | Smotts' Compass (4130) | 0.3 |  |  |  | 0.3 | 0.5 | 0.6 | 1.0 | 1.5 | 0.5 | 0.6 | guide |  |
| 47 | Frostwolf Insignia Rank 3 (17906) | 0.3 |  |  |  | 0.3 | 0.5 | 0.6 | 1.0 | 1.5 | 0.5 | 0.6 | unvalued: unmodelled use |  |
| 48 | Frostwolf Insignia Rank 4 (17907) | 0.3 |  |  |  | 0.3 | 0.5 | 0.6 | 1.0 | 1.5 | 0.5 | 0.6 | unvalued: unmodelled use |  |
| 49 | Frostwolf Insignia Rank 5 (17908) | 0.3 |  |  |  | 0.3 | 0.5 | 0.6 | 1.0 | 1.5 | 0.5 | 0.6 | unvalued: unmodelled use |  |
| 50 | Guardian Talisman (1490) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | 1.1 | 1.4 | 0.9 | 0.8 | guide |  |
| 56 | Smoking Heart of the Mountain (11811) | 0.4 | 0.7 |  |  | 1.1 | 1.1 | 1.1 | 0.9 | 1.3 | 1.1 | 1.0 | guide |  |
| 59 | Ultra-Flash Shadow Reflector (18639) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | 0.2 | 1.1 | 0.7 | 0.7 | unvalued: unmodelled use |  |
| 63 | Force of Will (11810) | 0.5 | 0.1 |  |  | 0.6 | 0.7 | 0.7 | 0.8 | 1.0 | 0.3 | 0.4 | guide |  |
| 79 | Heart of Noxxion (17744) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | 0.2 | 0.3 | 0.2 | 0.1 | unvalued: unmodelled use |  |
| 83 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 117 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (36 of 666 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blade of Necromancy (22332) | 11.7 |  | 3.8 |  | 15.5 | 17.8 | 15.3 | 15.4 | 16.7 | 14.0 | 13.9 | top, guide |  |
| 2 | Hand of Edward the Odd (2243) | 14.7 |  |  |  | 14.7 | 17.6 | 14.5 | 14.4 | 16.2 | 12.8 | 12.6 | top, current |  |
| 3 | Flurry Axe (871) | 0.0 | 11.2 | 5.8 |  | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | top, guide | yes |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 9.5 |  | 1.4 |  | 11.0 | 12.5 | 10.8 | 10.7 | 12.0 | 9.6 | 9.4 | top, guide |  |
| 5 | Hanzo Sword (8190) | 0.0 | 1.4 | 6.3 |  | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | top |  |
| 6 | Rune Sword of the Channeler (15216, suffix 990606) | 7.9 |  | -1.6 |  | 6.4 | 7.6 | 6.2 | 6.2 | 7.2 | 5.2 | 5.0 | top |  |
| 7 | The Jaw Breaker (22322) | 2.7 |  | 3.8 |  | 6.5 | 5.9 | 6.5 | 5.8 | 5.8 | 5.7 | 5.7 | top |  |
| 8 | Masterwork Stormhammer (12794) | 0.0 | 2.0 | 3.5 |  | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | 5.5 | top |  |
| 9 | Swiftstrike Cudgel (11964) | 1.9 |  | -0.6 |  | 1.3 | 4.9 | 1.4 | 1.1 | 1.4 | 0.7 | 0.7 | top |  |
| 10 | Eluvi'tor (284042) | 0.0 |  | 4.8 |  | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | 4.8 | top |  |
| 11 | Amalgamation Splitter (280207) | 3.6 | 5.2 | -5.2 |  | 3.6 | 4.0 | 3.8 | 3.7 | 4.2 | 2.5 | 2.3 | top |  |
| 12 | Grave Scepter (15863) | 7.5 |  | -4.9 |  | 2.6 | 4.1 | 2.5 | 2.5 | 3.4 | 1.6 | 1.6 | top, guide |  |
| 13 | Soul Breaker (13408) | 0.0 | 2.4 | 1.6 |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 14 | Silent Fang (13953) | 0.0 |  | 3.2 |  | 3.2 | 3.2 | 3.2 | 3.2 | 3.2 | 3.2 | 3.2 | top, unvalued: unmodelled chance on hit |  |
| 15 | Bone Slicing Hatchet (18737) | 2.9 |  | -0.5 |  | 2.4 | 2.9 | 2.6 | 2.6 | 3.0 | 1.5 | 1.4 | top |  |
| 16 | Eventide Blade (278221) | 18.4 |  | -19.5 |  | -1.0 | 1.5 | -1.3 | -1.8 | -0.1 | -3.8 | -4.0 | top |  |
| 17 | Riftbite (278665) | 0.0 |  | -1.0 |  | -1.0 | -1.0 | -1.0 | -1.0 | -1.0 | -1.0 | -1.0 | top |  |
| 18 | Beastbreaker (278222) | 1.6 |  | -3.0 |  | -1.4 | -1.3 | -1.4 | -1.5 | -1.3 | -1.7 | -1.8 | top |  |
| 19 | Quel'Serrar (18348) | 1.8 | 2.6 | -7.1 |  | -2.7 | -2.9 | -2.8 | -2.9 | -2.4 | -3.2 | -3.4 | top |  |
| 20 | Felstone Reaver of the Channeler (15239, suffix 990622) | 9.5 |  | -15.2 |  | -5.7 | -4.1 | -5.9 | -5.9 | -4.6 | -7.0 | -7.2 | top |  |
| 21 | Linken's Sword of Mastery (11902) | 0.0 | 4.9 | -9.5 |  | -4.6 | -4.6 | -4.6 | -4.6 | -4.6 | -4.6 | -4.6 | top |  |
| 26 | Iceblade Hacker (13952) | 0.0 | 22.4 | -28.1 |  | -5.8 | -5.8 | -5.8 | -5.8 | -5.8 | -5.8 | -5.8 | guide |  |
| 31 | Greenhammer (279261) | 4.3 |  | -16.0 |  | -11.7 | -7.2 | -11.6 | -12.1 | -11.3 | -12.9 | -13.1 | guide |  |
| 36 | Fist of Stone (17733) | 1.5 |  | -10.3 |  | -8.7 | -8.9 | -8.8 | -8.9 | -8.5 | -9.1 | -9.3 | unvalued: unmodelled chance on hit |  |
| 42 | Fist of Stone (17943) | 0.4 |  | -10.3 |  | -10.0 | -10.0 | -10.0 | -10.0 | -10.0 | -10.0 | -10.1 | unvalued: unmodelled chance on hit |  |
| 47 | Fist of the Damned (10804) | 0.2 |  | -12.1 |  | -11.9 | -11.8 | -11.8 | -11.7 | -11.6 | -12.0 | -12.0 | unvalued: unmodelled chance on hit |  |
| 49 | Mastersmith's Hammer (18048) | 13.7 |  | -32.0 |  | -18.4 | -12.0 | -18.6 | -18.9 | -17.0 | -20.4 | -20.7 | guide |  |
| 52 | Ironwood Blade (279259) | 3.6 |  | -20.2 |  | -16.6 | -12.3 | -16.7 | -17.1 | -16.4 | -17.4 | -17.7 | guide |  |
| 53 | Hammer of the Fallen Thane (227935) | 11.8 |  | -26.3 |  | -14.4 | -12.4 | -14.7 | -14.8 | -13.2 | -16.1 | -16.3 | guide: unmodelled chance on hit |  |
| 58 | Jang'thraze the Protector (9380) | 0.0 |  | -13.8 |  | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | unvalued: unmodelled use, chance on hit |  |
| 59 | Jang'thraze the Protector (11086) | 0.0 |  | -13.8 |  | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | -13.8 | unvalued: unmodelled use, chance on hit |  |
| 80 | Elderwild Construction Hammer (281586) | 12.2 |  | -32.6 |  | -20.4 | -18.3 | -20.6 | -20.7 | -19.1 | -22.1 | -22.4 | guide |  |
| 83 | Arbiter's Blade (11784) | 11.8 |  | -35.3 |  | -23.6 | -18.7 | -23.8 | -24.0 | -22.4 | -25.3 | -25.6 | guide |  |
| 130 | Serenity (12781) | 0.0 |  | -30.0 |  | -30.0 | -30.0 | -30.0 | -30.0 | -30.0 | -30.0 | -30.0 | unvalued: unmodelled chance on hit |  |
| 136 | Mass of McGowan (13006) | 2.2 |  | -33.9 |  | -31.7 | -31.6 | -31.8 | -31.9 | -31.4 | -32.2 | -32.3 | guide |  |
| 152 | Demonfork (12621) | 0.0 |  | -35.8 |  | -35.8 | -35.8 | -35.8 | -35.8 | -35.8 | -35.8 | -35.8 | unvalued: unmodelled chance on hit |  |

## offhand (56 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 35.9 |  |  |  | 35.9 | 35.8 | 35.8 | 31.8 | 34.2 | 30.4 | 28.6 | top, top shield, current |  |
| 2 | Evergreen Shield (279262) | 33.9 |  |  |  | 33.9 | 28.8 | 33.8 | 29.8 | 31.6 | 28.4 | 26.6 | top, top shield, guide |  |
| 3 | Bulwark of Lost Seasons (278216) | 32.7 |  |  |  | 32.7 | 27.7 | 32.9 | 29.5 | 31.7 | 27.4 | 25.6 | top, top shield |  |
| 4 | Barrow Bastion (278992) | 31.1 |  |  |  | 31.1 | 26.6 | 31.5 | 28.7 | 31.4 | 26.4 | 24.7 | top, top shield |  |
| 5 | The Immovable Object (19321) | 30.4 |  |  |  | 30.4 | 25.4 | 30.3 | 27.0 | 29.1 | 26.7 | 24.9 | top, top shield, guide |  |
| 6 | Intricately Runed Shield (18696) | 28.5 |  |  |  | 28.5 | 24.2 | 28.5 | 25.4 | 27.4 | 25.2 | 23.6 | top, top shield, guide |  |
| 7 | Draconian Aegis of the Legion (22336) | 28.4 |  |  |  | 28.4 | 24.8 | 28.3 | 25.4 | 27.1 | 24.3 | 22.8 | top, top shield, guide |  |
| 8 | Bloodfur Bulwark (280063) | 26.2 |  |  |  | 26.2 | 22.5 | 26.4 | 24.9 | 27.8 | 23.1 | 21.6 | top, top shield, guide |  |
| 9 | Barrier Shield (18499) | 26.4 |  |  |  | 26.4 | 22.5 | 26.7 | 25.1 | 27.8 | 23.6 | 22.2 | top, top shield, guide |  |
| 10 | Masterwork Shield of Blocking (10271, suffix 1678) | 23.5 |  |  |  | 23.5 | 21.2 | 24.0 | 24.2 | 27.7 | 20.5 | 19.4 | top, top shield |  |
| 10 | Masterwork Shield of Magic (10271, suffix 990400) | 25.7 |  |  |  | 25.7 | 22.6 | 25.7 | 23.0 | 24.4 | 22.1 | 20.9 | top |  |
| 11 | Hyperion Shield of Blocking (10367, suffix 1678) | 23.5 |  |  |  | 23.5 | 21.2 | 24.0 | 24.2 | 27.7 | 20.5 | 19.4 | top, top shield |  |
| 11 | Hyperion Shield of Magic (10367, suffix 990400) | 25.7 |  |  |  | 25.7 | 22.6 | 25.7 | 23.0 | 24.4 | 22.1 | 20.9 | top |  |
| 12 | Exalted Shield of Blocking (14982, suffix 1678) | 23.5 |  |  |  | 23.5 | 21.2 | 24.0 | 24.2 | 27.7 | 20.5 | 19.4 | top, top shield |  |
| 12 | Exalted Shield of Magic (14982, suffix 990400) | 25.7 |  |  |  | 25.7 | 22.6 | 25.7 | 23.0 | 24.4 | 22.1 | 20.9 | top |  |
| 13 | Mercurial Guard of Blocking (10158, suffix 1678) | 23.1 |  |  |  | 23.1 | 20.9 | 23.6 | 23.9 | 27.3 | 20.2 | 19.0 | top |  |
| 14 | Skullflame Shield (1168) | 26.0 | 1.3 |  |  | 27.3 | 23.1 | 27.3 | 24.0 | 25.5 | 23.4 | 22.1 | top, top shield, guide |  |
| 15 | Draconian Deflector (12602) | 26.7 |  |  |  | 26.7 | 22.6 | 27.0 | 24.3 | 26.1 | 22.2 | 20.9 | top, top shield, guide |  |
| 16 | Avalanchion's Stony Hide (18673) | 26.8 |  |  |  | 26.8 | 22.5 | 26.7 | 23.8 | 25.6 | 23.2 | 21.6 | top, top shield |  |
| 17 | Plague Defiled Buckler (276456) | 26.7 |  |  |  | 26.7 | 23.2 | 26.6 | 23.9 | 25.6 | 22.9 | 21.4 | top, top shield |  |
| 18 | Darrowshire Strongguard (14002) | 26.3 |  |  |  | 26.3 | 22.3 | 26.4 | 23.6 | 25.4 | 22.2 | 20.8 | top, guide |  |
| 19 | Observer's Shield (18485) | 26.0 |  |  |  | 26.0 | 26.4 | 26.0 | 22.7 | 24.3 | 21.9 | 20.5 | top, top shield, guide |  |
| 20 | Dreadguard's Protector (18756) | 26.3 |  |  |  | 26.3 | 22.6 | 26.3 | 23.4 | 24.8 | 22.5 | 21.1 | top |  |
| 21 | Petrified Bark Shield (18352) | 26.3 |  |  |  | 26.3 | 21.9 | 26.3 | 23.3 | 25.0 | 23.4 | 21.9 | top, top shield |  |
| 22 | Rattlecage Buckler (14528) | 26.3 |  |  |  | 26.3 | 22.4 | 26.2 | 23.0 | 24.7 | 22.3 | 20.9 | top |  |
| 23 | Sacred Protector (16998) | 26.2 |  |  |  | 26.2 | 22.1 | 26.1 | 23.1 | 24.7 | 22.2 | 20.6 | top, guide |  |
| 24 | Triumphant Shield of Magic (15687, suffix 990400) | 25.7 |  |  |  | 25.7 | 22.6 | 25.7 | 23.0 | 24.4 | 22.1 | 20.9 | top |  |
| 24 | Triumphant Shield of the Monkey (15687, suffix 614) | 26.0 |  |  |  | 26.0 | 22.6 | 26.1 | 23.4 | 25.0 | 21.8 | 20.4 | top |  |
| 25 | Raptorscale Bulwark (280014) | 25.9 |  |  |  | 25.9 | 22.2 | 26.1 | 23.6 | 25.2 | 22.4 | 21.1 | top |  |
| 27 | Argent Defender (13243) | 25.6 |  |  |  | 25.6 | 21.5 | 25.5 | 22.6 | 24.1 | 21.8 | 20.3 | guide |  |
| 29 | Demon Guard of Blocking (10366, suffix 1675) | 22.8 |  |  |  | 22.8 | 20.3 | 23.2 | 22.7 | 25.6 | 19.8 | 18.7 | top |  |
| 34 | Heroic Guard of Blocking (15887, suffix 1675) | 22.5 |  |  |  | 22.5 | 20.1 | 22.9 | 22.5 | 25.3 | 19.6 | 18.5 | top |  |
| 36 | Garrett Family Crest (13083) | 25.0 |  |  |  | 25.0 | 21.2 | 25.1 | 22.2 | 23.4 | 21.2 | 19.9 | guide |  |
| 45 | Blackskull Shield (1169) | 24.0 |  |  |  | 24.0 | 20.7 | 24.5 | 21.5 | 23.2 | 19.0 | 17.7 | guide |  |
| 92 | Skull of Burning Shadows (13524) | 1.7 |  |  |  | 1.7 | 6.1 | 1.8 | 1.1 | 1.8 | 1.3 | 1.3 | top held |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 4.6 | 0.6 |  |  | 5.2 | 5.8 | 5.1 | 4.9 | 5.6 | 4.4 | 4.2 | top held |  |
| 94 | Therazane's Touch (19315) | 4.7 |  |  |  | 4.7 | 5.6 | 4.6 | 4.7 | 5.2 | 4.1 | 4.1 | top held |  |
| 95 | Scepter of Interminable Focus (22329) | 3.2 |  |  |  | 3.2 | 4.8 | 3.2 | 2.3 | 2.4 | 2.2 | 2.2 | top held |  |
| 96 | Tome of the Lost (22253) | 4.1 |  |  |  | 4.1 | 4.6 | 4.0 | 3.9 | 4.5 | 3.4 | 3.2 | top held |  |
| 97 | Cloud Stone (17737) | 1.1 |  |  |  | 1.1 | 4.6 | 1.1 | 0.8 | 1.1 | 0.8 | 0.8 | top held |  |
| 98 | Despair's End (278405) | 3.9 |  |  |  | 3.9 | 4.1 | 3.8 | 3.6 | 4.4 | 3.1 | 2.8 | top held |  |
| 99 | Tome of the Darkspear Prophecy (272087) | 3.7 |  |  |  | 3.7 | 3.8 | 3.5 | 3.4 | 4.1 | 2.9 | 2.6 | top held |  |
| 100 | Spirit of Aquementas (11904) | 3.4 |  |  |  | 3.4 | 4.1 | 3.4 | 3.4 | 3.8 | 3.0 | 2.9 | top held |  |
| 101 | Faintly Glowing Orb (279912) | 3.6 |  |  |  | 3.6 | 3.8 | 3.5 | 3.4 | 4.0 | 2.9 | 2.7 | top held |  |
| 102 | Brightly Glowing Stone (18523) | 3.5 |  |  |  | 3.5 | 3.7 | 3.4 | 3.3 | 4.0 | 2.9 | 2.6 | top held |  |
| 103 | High Councillor's Scepter of Magic (15941, suffix 990400) | 3.1 |  |  |  | 3.1 | 3.7 | 3.0 | 3.1 | 3.4 | 2.7 | 2.7 | top held |  |
| 103 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 3.4 |  |  |  | 3.4 | 3.7 | 3.5 | 3.4 | 4.0 | 2.4 | 2.2 | top held |  |
| 104 | Master's Rod of Magic (15942, suffix 990400) | 3.1 |  |  |  | 3.1 | 3.7 | 3.0 | 3.1 | 3.4 | 2.7 | 2.7 | top held |  |
| 104 | Master's Rod of the Monkey (15942, suffix 614) | 3.4 |  |  |  | 3.4 | 3.7 | 3.5 | 3.4 | 4.0 | 2.4 | 2.2 | top held |  |
| 105 | Eternal Rod of Magic (15989, suffix 990400) | 3.1 |  |  |  | 3.1 | 3.7 | 3.0 | 3.1 | 3.4 | 2.7 | 2.7 | top held |  |
| 105 | Eternal Rod of the Monkey (15989, suffix 614) | 3.4 |  |  |  | 3.4 | 3.7 | 3.5 | 3.4 | 4.0 | 2.4 | 2.2 | top held |  |
| 106 | Obsidian Bauble (18316) | 3.8 |  |  |  | 3.8 | 3.9 | 3.7 | 3.3 | 3.6 | 3.0 | 3.0 | top held |  |
| 107 | Lei of the Lifegiver (19312) | 3.5 |  |  |  | 3.5 | 3.6 | 3.4 | 3.2 | 3.9 | 2.8 | 2.6 | top held |  |
| 135 | Furbolg Medicine Pouch (16768) | 1.4 |  |  |  | 1.4 | 1.3 | 1.3 | 1.2 | 1.6 | 1.0 | 0.9 | unvalued: unmodelled use |  |
| 141 | Testament of Hope (13315) | 1.0 |  |  |  | 1.0 | 1.2 | 1.0 | 1.0 | 1.1 | 0.9 | 0.8 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -2.5 |  |  |  | -2.5 | -3.1 | -2.8 | -2.8 | -3.0 | -1.7 | -1.7 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 3.1 |  |  |  | 3.1 | 2.4 | 3.1 | 2.8 | 3.5 | 3.8 | 3.6 | top, current |  |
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

