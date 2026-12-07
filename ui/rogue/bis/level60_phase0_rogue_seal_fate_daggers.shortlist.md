# Shortlist: rogue_seal_fate_daggers

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `713100e4d6f04f6b5fe4`, in 4m14s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.3% (above 8% hit).

Final set: hit 10.3% (above 8% hit).

Weights per point (the six largest):

- current: Crit 8.6120, Hit 6.8810, Expertise 6.5888, Agility 0.6369, Strength 0.3243, AttackPower 0.3003
- below 8% hit: Crit 8.4065, Hit 8.3101, Expertise 7.0865, Agility 0.6061, Strength 0.3107, AttackPower 0.2876
- above 8% hit: Crit 8.2662, Hit 6.6218, Expertise 5.9720, Agility 0.6124, Strength 0.3213, AttackPower 0.2975

## head (27 of 905 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outlaw's Collar (279253) | 27.7 |  |  |  | 27.7 | 26.7 | 26.7 | top, current | yes |
| 2 | Mask of the Unforgiven (13404) | 23.0 |  |  |  | 23.0 | 25.6 | 22.1 | top, guide |  |
| 3 | Eye of Rend (12587) | 22.0 |  |  |  | 22.0 | 22.2 | 21.3 | top, guide |  |
| 4 | Shadowcraft Cap (16707) | 15.6 |  |  | 6.3 | 21.9 | 21.2 | 21.4 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Scarlet Executioner's Guise (284086) | 18.1 |  |  |  | 18.1 | 19.9 | 17.6 | top |  |
| 6 | Ragefury Eyepatch (11735) | 19.6 |  |  |  | 19.6 | 19.1 | 18.9 | top |  |
| 7 | Deathmaw's Guise (282049) | 19.1 |  |  |  | 19.1 | 18.4 | 18.3 | top |  |
| 8 | Supreme Crown of the Tiger (15439, suffix 723) | 18.3 |  |  |  | 18.3 | 17.4 | 17.7 | top |  |
| 9 | Adventurer's Bandana of Agility (10261, suffix 370) | 17.8 |  |  |  | 17.8 | 17.0 | 17.1 | top |  |
| 10 | Mighty Helmet of the Tiger (10150, suffix 720) | 17.3 |  |  |  | 17.3 | 16.5 | 16.8 | top |  |
| 11 | Nightshade Helmet of the Tiger (10226, suffix 720) | 17.3 |  |  |  | 17.3 | 16.5 | 16.8 | top |  |
| 12 | Grand Crown of the Tiger (15193, suffix 720) | 17.3 |  |  |  | 17.3 | 16.5 | 16.8 | top |  |
| 13 | Helm of Fire (8348) | 11.3 | 5.6 |  |  | 16.9 | 16.3 | 16.5 | top |  |
| 14 | Defias Enforcer's Mask (287019) | 16.5 |  |  |  | 16.5 | 16.6 | 15.8 | top, unvalued: set not in the sim |  |
| 15 | Peerless Headband of Agility (15430, suffix 368) | 16.6 |  |  |  | 16.6 | 15.8 | 15.9 | top |  |
| 16 | Warbear Helm (252485) | 16.3 |  |  |  | 16.3 | 15.5 | 15.9 | top |  |
| 17 | Ghostshroud (11925) | 16.2 |  |  |  | 16.2 | 15.4 | 15.7 | top |  |
| 18 | Blue Suede Hat (252482) | 16.0 |  |  |  | 16.0 | 15.3 | 15.6 | top |  |
| 19 | Wanderer's Hat of Agility (10111, suffix 367) | 15.9 |  |  |  | 15.9 | 15.2 | 15.3 | top |  |
| 20 | Praetorian Coif of Agility (15185, suffix 367) | 15.9 |  |  |  | 15.9 | 15.2 | 15.3 | top |  |
| 21 | Tattered Leather Hood (18698) | 14.4 |  |  |  | 14.4 | 15.5 | 13.9 | top |  |
| 46 | Wildheart Cowl (16720) | 2.7 |  |  | 7.3 | 10.0 | 9.8 | 10.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Mask (16698) | 1.5 |  |  | 0.3 | 1.8 | 1.7 | 1.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Magister's Crown (16686) | 1.1 |  |  | 0.3 | 1.4 | 1.3 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Devout Crown (16693) | 1.0 |  |  | 0.3 | 1.3 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (26 of 516 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mark of Fordring (15411) | 16.4 |  |  |  | 16.4 | 15.9 | 16.0 | top, current | yes |
| 2 | Amulet of the Darkmoon (19491) | 15.8 |  |  |  | 15.8 | 15.1 | 15.3 | top |  |
| 3 | Beads of Ogre Might (22150) | 14.4 |  |  |  | 14.4 | 15.5 | 14.1 | top, guide |  |
| 4 | Pendant of Celerity (22340) | 13.3 |  |  |  | 13.3 | 14.4 | 12.7 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 9.4 |  |  |  | 9.4 | 11.2 | 9.1 | top, guide |  |
| 6 | Star of Mystaria (12103) | 9.3 |  |  |  | 9.3 | 11.1 | 8.9 | top |  |
| 7 | Sentimental Locket (276740) | 9.2 |  |  |  | 9.2 | 10.5 | 8.9 | top, guide |  |
| 8 | Prismatic Pendant of the Tiger (12048, suffix 697) | 10.2 |  |  |  | 10.2 | 9.8 | 9.9 | top |  |
| 9 | Scout's Medallion (19534) | 10.0 |  |  |  | 10.0 | 9.5 | 9.6 | top |  |
| 10 | Imperial Jewel (11933) | 10.0 |  |  |  | 10.0 | 9.6 | 9.9 | top, guide |  |
| 11 | Vermilion Necklace of the Tiger (12027, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 12 | Granite Necklace of the Tiger (12036, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 13 | Jungle Necklace of Agility (12046, suffix 267) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 14 | Evil Eye Pendant (18381) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 15 | Will of the Martyr (17044) | 9.5 |  |  |  | 9.5 | 9.1 | 9.4 | top |  |
| 16 | Emberfury Talisman (12929) | 9.3 |  |  |  | 9.3 | 9.1 | 9.0 | top |  |
| 17 | Nacreous Shell Necklace (22403) | 7.7 |  |  |  | 7.7 | 9.1 | 7.4 | top |  |
| 18 | Quicksilver Pendant of Agility (12026, suffix 212) | 8.9 |  |  |  | 8.9 | 8.5 | 8.6 | top |  |
| 19 | Obsidian Pendant of Agility (12035, suffix 212) | 8.9 |  |  |  | 8.9 | 8.5 | 8.6 | top |  |
| 20 | Swamp Pendant of Agility (12045, suffix 212) | 8.9 |  |  |  | 8.9 | 8.5 | 8.6 | top |  |
| 21 | Everstaring Abomination Eye (284097) | 7.5 |  |  |  | 7.5 | 8.9 | 7.2 | top |  |
| 22 | Tempest Talisman (18317) | 8.7 |  |  |  | 8.7 | 8.5 | 8.4 | top |  |
| 23 | Artifact Seeker's Pendant (277202) | 8.7 |  |  |  | 8.7 | 8.3 | 8.4 | top |  |
| 68 | Lei of Lilies (1315) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 69 | Drakefire Amulet (16309) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | guide |  |
| 77 | Lady Alizabeth's Pendant (13002) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |

## shoulder (25 of 799 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkspear Pauldrons (272105) | 26.4 |  |  |  | 26.4 | 25.3 | 25.4 | top |  |
| 2 | Darkmantle Spaulders (226826) | 19.2 |  |  | 5.6 | 24.9 | 25.0 | 24.1 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 3 | Defiler's Leather Shoulders (20194) | 21.3 |  |  | 2.7 | 24.0 | 23.0 | 23.4 | top |  |
| 4 | Stormshroud Shoulders (15058) | 9.2 |  |  | 13.3 | 22.5 | 22.2 | 22.1 | top, guide |  |
| 5 | Shadowcraft Spaulders (16708) | 15.8 |  |  | 6.3 | 22.1 | 21.7 | 21.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Truestrike Shoulders (12927) | 18.0 |  |  |  | 18.0 | 19.8 | 17.5 | top, guide |  |
| 7 | Defiler's Lizardhide Shoulders (20175) | 17.4 |  |  | 0.4 | 17.8 | 17.0 | 17.4 | top |  |
| 8 | Wyrmhide Spaulders (12082) | 13.9 |  |  |  | 13.9 | 15.9 | 13.5 | top, guide |  |
| 9 | Wyrmtongue Shoulders (13358) | 15.1 |  |  |  | 15.1 | 14.4 | 14.5 | top |  |
| 10 | Dark Warder's Pauldrons (22241) | 14.7 |  |  |  | 14.7 | 14.0 | 14.3 | top |  |
| 11 | Death's Clutch (14503) | 14.2 |  |  |  | 14.2 | 14.6 | 13.8 | top, guide |  |
| 12 | Spaulders of the Unseen (13116) | 14.3 |  |  |  | 14.3 | 13.6 | 13.8 | top |  |
| 13 | Adventurer's Shoulders of the Tiger (10263, suffix 708) | 13.5 |  |  |  | 13.5 | 12.8 | 13.1 | top |  |
| 14 | Supreme Shoulders of the Tiger (15441, suffix 708) | 13.5 |  |  |  | 13.5 | 12.8 | 13.1 | top |  |
| 15 | Mighty Spaulders of Agility (10153, suffix 363) | 13.4 |  |  |  | 13.4 | 12.7 | 12.9 | top |  |
| 16 | Defias Enforcer's Shoulderpads (276741) | 13.3 |  |  |  | 13.3 | 12.8 | 13.1 | top, unvalued: set not in the sim |  |
| 17 | Nightshade Spaulders of Agility (10228, suffix 362) | 12.7 |  |  |  | 12.7 | 12.1 | 12.2 | top |  |
| 18 | Atal'ai Spaulders of Agility (10783, suffix 362) | 12.7 |  |  |  | 12.7 | 12.1 | 12.2 | top |  |
| 19 | Peerless Shoulders of Agility (15432, suffix 362) | 12.7 |  |  |  | 12.7 | 12.1 | 12.2 | top |  |
| 20 | Grand Shoulders of Agility (15693, suffix 362) | 12.7 |  |  |  | 12.7 | 12.1 | 12.2 | top |  |
| 43 | Wildheart Spaulders (16718) | 0.8 |  |  | 7.3 | 8.1 | 8.0 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Dreadmist Mantle (16701) | 1.3 |  |  | 0.3 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Magister's Mantle (16689) | 0.7 |  |  | 0.3 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Mantle (16695) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (23 of 1100 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Howler's Furs (272414) | 15.7 |  |  |  | 15.7 | 16.7 | 15.3 | top, current | yes |
| 2 | Cape of the Black Baron (13340) | 15.6 |  |  |  | 15.6 | 14.8 | 15.1 | top, guide |  |
| 3 | Deathguard's Cloak (20068) | 13.9 |  |  |  | 13.9 | 13.3 | 13.7 | top |  |
| 4 | Shifting Cloak (18511) | 11.2 |  |  |  | 11.2 | 10.7 | 10.8 | top, guide |  |
| 5 | Blackveil Cape (11626) | 10.9 |  |  |  | 10.9 | 10.4 | 10.5 | top, guide |  |
| 6 | Shadow Prowler's Cloak (22269) | 10.6 |  |  |  | 10.6 | 10.1 | 10.2 | top, guide |  |
| 7 | Windserpent Scaled Cloak (284866) | 9.8 |  |  |  | 9.8 | 10.2 | 9.4 | top |  |
| 8 | Blisterbane Wrap (12552) | 9.7 |  |  |  | 9.7 | 9.2 | 9.3 | top |  |
| 9 | Predator's Shroud (287044) | 9.7 |  |  |  | 9.7 | 9.2 | 9.4 | top |  |
| 10 | Master's Cloak of the Tiger (10249, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 11 | Adventurer's Cape of the Tiger (10258, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 12 | Masterwork Cape of the Tiger (10267, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 13 | Supreme Cape of the Tiger (15437, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 14 | Mighty Cloak of Agility (10148, suffix 267) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 15 | Mercurial Cloak of Agility (10159, suffix 267) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 16 | Dark Phantom Cape (13122) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 17 | Triumphant Cloak of Agility (15681, suffix 267) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 18 | Fel Cape (279269) | 9.4 |  |  |  | 9.4 | 9.1 | 9.0 | top |  |
| 19 | Arcanoweave Cloak (272411) | 7.8 |  |  |  | 7.8 | 9.1 | 7.5 | top |  |
| 20 | Chromatic Cloak (18509) | 9.1 |  |  |  | 9.1 | 8.8 | 8.7 | top |  |
| 21 | Stalwart Cloak (272415) | 7.5 |  |  |  | 7.5 | 8.9 | 7.3 | top |  |
| 23 | Elegant Cloak of Agility (10212, suffix 212) | 8.9 |  |  |  | 8.9 | 8.5 | 8.6 | top |  |
| 29 | Horseman's Unyielding Shroud (284100) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top, unvalued: set not in the sim |  |

## chest (27 of 1190 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 39.1 |  |  |  | 39.1 | 39.1 | 37.5 | top, current | yes |
| 2 | Timbermaw Tunic (252484) | 30.8 |  |  |  | 30.8 | 29.6 | 29.9 | top, guide |  |
| 3 | Stormshroud Armor (15056) | 17.2 |  |  | 13.3 | 30.5 | 30.1 | 29.8 | top, guide |  |
| 4 | Shadowcraft Tunic (16721) | 22.7 |  |  | 6.3 | 29.0 | 29.3 | 28.1 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Breastplate of Bloodthirst (12757) | 22.4 |  |  |  | 22.4 | 21.7 | 21.6 | top |  |
| 6 | Tombstone Breastplate (13944) | 21.7 |  |  |  | 21.7 | 21.1 | 20.9 | top, guide |  |
| 7 | Cadaverous Armor (14637) | 18.5 |  |  | 2.8 | 21.3 | 20.5 | 21.2 | top |  |
| 8 | Nightbrace Tunic (12603) | 19.3 |  |  |  | 19.3 | 18.5 | 19.0 | top |  |
| 9 | Defias Enforcer's Chest (287020) | 19.1 |  |  |  | 19.1 | 18.2 | 18.5 | top, unvalued: set not in the sim |  |
| 10 | Mighty Tunic of Agility (10151, suffix 371) | 18.5 |  |  |  | 18.5 | 17.6 | 17.8 | top |  |
| 11 | Adventurer's Tunic of Agility (10264, suffix 371) | 18.5 |  |  |  | 18.5 | 17.6 | 17.8 | top |  |
| 12 | Supreme Breastplate of Agility (15442, suffix 371) | 18.5 |  |  |  | 18.5 | 17.6 | 17.8 | top |  |
| 13 | Nightshade Tunic of the Tiger (10220, suffix 723) | 18.3 |  |  |  | 18.3 | 17.4 | 17.7 | top |  |
| 14 | Grand Breastplate of Agility (15195, suffix 370) | 17.8 |  |  |  | 17.8 | 17.0 | 17.1 | top |  |
| 15 | Peerless Armor of Agility (15433, suffix 370) | 17.8 |  |  |  | 17.8 | 17.0 | 17.1 | top |  |
| 16 | Ghansurok Hide Tunic (275708) | 17.1 |  |  |  | 17.1 | 16.2 | 16.4 | top |  |
| 17 | Robes of Dark Summons (280057) | 14.2 |  |  |  | 14.2 | 16.6 | 13.7 | top |  |
| 18 | Wanderer's Armor of Agility (10105, suffix 368) | 16.6 |  |  |  | 16.6 | 15.8 | 15.9 | top |  |
| 19 | Swashbuckler's Breastplate of Agility (10182, suffix 368) | 16.6 |  |  |  | 16.6 | 15.8 | 15.9 | top |  |
| 20 | Fungus Shroud Armor (17742) | 16.4 |  |  |  | 16.4 | 15.6 | 15.8 | top |  |
| 21 | Praetorian Padded Armor of the Tiger (15179, suffix 717) | 16.3 |  |  |  | 16.3 | 15.6 | 15.9 | top |  |
| 26 | Dire Warbear Harness (227803) | 14.6 |  |  |  | 14.6 | 15.7 | 14.1 | top |  |
| 44 | Wildheart Vest (16706) | 0.8 |  |  | 7.3 | 8.1 | 8.1 | 8.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Dreadmist Robe (16700) | 1.6 |  |  | 0.3 | 1.9 | 1.8 | 1.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Robes (16688) | 1.1 |  |  | 0.3 | 1.4 | 1.3 | 1.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Devout Robe (16690) | 1.0 |  |  | 0.3 | 1.3 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (23 of 664 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shadowcraft Bracers (16710) | 9.9 |  |  | 6.3 | 16.2 | 15.7 | 15.8 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 2 | Forest Stalker's Bracers (19587) | 16.0 |  |  |  | 16.0 | 15.3 | 15.5 | top |  |
| 3 | Darkmantle Bracers (226830) | 10.0 |  |  | 5.6 | 15.7 | 15.2 | 15.3 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 4 | Forest Stalker's Bracers (19589) | 14.1 |  |  |  | 14.1 | 13.4 | 13.6 | top |  |
| 5 | Bracers of the Eclipse (18375) | 14.0 |  |  |  | 14.0 | 13.4 | 13.7 | top, guide |  |
| 6 | Deepfury Bracers (13120) | 11.0 |  |  |  | 11.0 | 10.5 | 10.7 | top, guide |  |
| 7 | Blackmist Armguards (12966) | 9.1 |  |  |  | 9.1 | 10.4 | 8.8 | top, guide |  |
| 8 | Wristguards of Renown (22204) | 9.8 |  |  |  | 9.8 | 9.3 | 9.5 | top, guide |  |
| 9 | Mighty Armsplints of the Tiger (10147, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 10 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 11 | Supreme Bracers of the Tiger (15436, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 12 | Warpwood Bracers (270124) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 13 | Nightshade Armguards of Agility (10223, suffix 267) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 14 | Darkwater Bracers of Agility (10800, suffix 267) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 15 | Cinderhide Armsplints of Agility (11764, suffix 267) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 16 | Wildheart Bracers (16714) | 1.8 |  |  | 7.3 | 9.1 | 9.0 | 9.1 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Grand Armguards of Agility (15188, suffix 212) | 8.9 |  |  |  | 8.9 | 8.5 | 8.6 | top |  |
| 18 | Peerless Bracers of Agility (15425, suffix 212) | 8.9 |  |  |  | 8.9 | 8.5 | 8.6 | top |  |
| 19 | Wanderer's Bracers of the Tiger (10107, suffix 693) | 8.7 |  |  |  | 8.7 | 8.3 | 8.4 | top |  |
| 20 | Arena Wristguards (18709) | 8.6 |  |  |  | 8.6 | 8.4 | 8.3 | top |  |
| 44 | Dreadmist Bracers (16703) | 0.7 |  |  | 0.3 | 1.1 | 1.0 | 1.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Magister's Bindings (16683) | 0.7 |  |  | 0.3 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Devout Bracers (16697) | 0.6 |  |  | 0.3 | 0.9 | 0.8 | 0.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (24 of 889 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Gloves (21278) | 15.5 |  |  | 13.3 | 28.8 | 30.0 | 28.2 | top, guide |  |
| 2 | Devilsaur Gauntlets (15063) | 17.4 |  |  | 7.0 | 24.4 | 23.9 | 24.0 | top, current |  |
| 3 | Darkmantle Grips (226828) | 17.4 |  |  | 5.6 | 23.0 | 22.2 | 22.4 | top, guide: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 4 | Raider Gloves (272099) | 21.5 |  |  |  | 21.5 | 20.4 | 20.8 | top |  |
| 5 | Shadowcraft Gloves (16712) | 12.3 |  |  | 6.3 | 18.6 | 18.0 | 18.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Raider Gloves (272100) | 18.5 |  |  |  | 18.5 | 17.6 | 17.9 | top |  |
| 7 | Cadaverous Gloves (14640) | 13.6 |  |  | 2.8 | 16.5 | 15.9 | 16.3 | top |  |
| 8 | Timbermaw Brawlers (19049) | 16.1 |  |  |  | 16.1 | 15.4 | 15.7 | top, guide |  |
| 9 | Gordok's Gloves (18368) | 14.8 |  |  |  | 14.8 | 14.3 | 14.2 | top |  |
| 10 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 14.1 |  |  |  | 14.1 | 13.4 | 13.7 | top |  |
| 11 | Studded Timbermaw Brawlers (227809) | 13.5 |  |  |  | 13.5 | 12.9 | 13.2 | top |  |
| 12 | Adventurer's Gloves of Agility (10260, suffix 363) | 13.4 |  |  |  | 13.4 | 12.7 | 12.9 | top |  |
| 13 | Supreme Gloves of Agility (15438, suffix 363) | 13.4 |  |  |  | 13.4 | 12.7 | 12.9 | top |  |
| 14 | Mighty Gauntlets of the Tiger (10149, suffix 706) | 13.1 |  |  |  | 13.1 | 12.5 | 12.8 | top |  |
| 15 | Panic Hands (260211) | 13.1 |  |  |  | 13.1 | 12.5 | 12.7 | top |  |
| 16 | Skul's Fingerbone Claws (13395) | 13.1 |  |  |  | 13.1 | 12.5 | 13.0 | top |  |
| 17 | Grand Gauntlets of Agility (15192, suffix 362) | 12.7 |  |  |  | 12.7 | 12.1 | 12.2 | top |  |
| 18 | Nightshade Gloves of the Tiger (10225, suffix 705) | 12.5 |  |  |  | 12.5 | 11.9 | 12.1 | top |  |
| 19 | Peerless Gloves of the Tiger (15429, suffix 705) | 12.5 |  |  |  | 12.5 | 11.9 | 12.1 | top |  |
| 20 | Gargoyle Slashers (13957) | 12.4 |  |  |  | 12.4 | 12.0 | 12.0 | top |  |
| 41 | Dreadmist Wraps (16705) | 7.5 |  |  | 0.3 | 7.8 | 9.2 | 7.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Wildheart Gloves (16717) | 0.2 |  |  | 7.3 | 7.5 | 7.5 | 7.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Gloves (16684) | 0.8 |  |  | 0.3 | 1.1 | 1.0 | 1.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Devout Gloves (16692) | 0.7 |  |  | 0.3 | 1.0 | 0.9 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (25 of 743 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Assassin's Waistguard (272395) | 27.7 |  |  |  | 27.7 | 29.8 | 26.6 | top, guide | yes |
| 2 | Defiler's Leather Girdle (20190) | 19.1 |  |  | 2.7 | 21.8 | 21.2 | 21.4 | top |  |
| 3 | Darkmantle Belt (226832) | 14.7 |  |  | 5.6 | 20.3 | 19.6 | 19.9 | top, current: Darkmantle Armor: 3 piece bonus not modelled |  |
| 4 | Ferocity of the Timbermaw (227805) | 19.7 |  |  |  | 19.7 | 18.8 | 19.2 | top |  |
| 5 | Shadowcraft Belt (16713) | 12.3 |  |  | 6.3 | 18.6 | 18.0 | 18.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Might of the Timbermaw (19044) | 16.1 |  |  |  | 16.1 | 15.4 | 15.7 | top, guide |  |
| 7 | Cadaverous Belt (14636) | 12.6 |  |  | 2.8 | 15.4 | 14.9 | 15.3 | top |  |
| 8 | Defiler's Leather Girdle (20193) | 14.9 |  |  |  | 14.9 | 14.4 | 14.5 | top |  |
| 9 | Belt of the Trickster (22325) | 14.4 |  |  |  | 14.4 | 13.7 | 13.9 | top, guide |  |
| 10 | Skulker's Leather Waistguard (252474) | 13.3 |  |  |  | 13.3 | 12.7 | 12.9 | top, guide |  |
| 11 | Adventurer's Belt of the Tiger (10259, suffix 706) | 13.1 |  |  |  | 13.1 | 12.5 | 12.8 | top |  |
| 12 | Cloudrunner Girdle (13252) | 13.1 |  |  |  | 13.1 | 12.5 | 12.8 | top, guide |  |
| 13 | Supreme Sash of the Tiger (15434, suffix 706) | 13.1 |  |  |  | 13.1 | 12.5 | 12.8 | top |  |
| 14 | Belt of Shadows (260196) | 12.8 |  |  |  | 12.8 | 12.2 | 12.4 | top |  |
| 15 | Prowler's Leather Waistguard (252473) | 12.6 |  |  |  | 12.6 | 12.1 | 12.3 | top |  |
| 16 | Mighty Girdle of the Tiger (10145, suffix 705) | 12.5 |  |  |  | 12.5 | 11.9 | 12.1 | top |  |
| 17 | Nightshade Girdle of the Tiger (10221, suffix 705) | 12.5 |  |  |  | 12.5 | 11.9 | 12.1 | top |  |
| 18 | Serpentine Sash (13118) | 12.5 |  |  |  | 12.5 | 11.9 | 12.1 | top |  |
| 19 | Girdle of Beastial Fury (11686) | 12.1 |  |  |  | 12.1 | 11.6 | 12.0 | top |  |
| 20 | Grand Belt of the Tiger (15191, suffix 702) | 11.5 |  |  |  | 11.5 | 11.0 | 11.2 | top |  |
| 35 | Defiler's Lizardhide Girdle (20171) | 8.9 |  |  | 0.4 | 9.3 | 9.1 | 9.0 | set partner |  |
| 49 | Wildheart Belt (16716) | 0.6 |  |  | 7.3 | 7.9 | 7.9 | 7.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Belt (16702) | 1.2 |  |  | 0.3 | 1.5 | 1.4 | 1.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Magister's Belt (16685) | 0.9 |  |  | 0.3 | 1.2 | 1.2 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Belt (16696) | 0.4 |  |  | 0.3 | 0.7 | 0.7 | 0.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (25 of 975 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormshroud Pants (15057) | 17.2 |  |  | 13.3 | 30.5 | 30.1 | 29.8 | top |  |
| 2 | Devilsaur Leggings (15062) | 23.0 |  |  | 7.0 | 30.0 | 29.2 | 29.5 | top, current |  |
| 3 | Outrider's Leather Pants (22740) | 27.7 |  |  |  | 27.7 | 26.6 | 26.7 | top | yes |
| 4 | Plaguehound Leggings (18736) | 26.4 |  |  |  | 26.4 | 26.9 | 25.4 | top, guide |  |
| 5 | Darkmantle Pants (226827) | 20.7 |  |  | 5.6 | 26.3 | 26.2 | 25.5 | top, guide: Darkmantle Armor: 3 piece bonus not modelled |  |
| 6 | Blademaster Leggings (12963) | 22.7 |  |  |  | 22.7 | 23.6 | 22.0 | top, guide |  |
| 7 | Shadowcraft Pants (16709) | 16.6 |  |  | 6.3 | 22.9 | 22.1 | 22.2 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Warbear Woolies (15065) | 21.1 |  |  |  | 21.1 | 20.1 | 20.6 | top |  |
| 9 | Defias Enforcer's Legguards (276746) | 19.6 |  |  |  | 19.6 | 20.4 | 18.9 | top, guide: set not in the sim |  |
| 10 | Cadaverous Leggings (14638) | 16.5 |  |  | 2.8 | 19.3 | 18.6 | 19.1 | top |  |
| 11 | Adventurer's Legguards of Agility (10262, suffix 371) | 18.5 |  |  |  | 18.5 | 17.6 | 17.8 | top |  |
| 12 | Mighty Leggings of the Tiger (10152, suffix 723) | 18.3 |  |  |  | 18.3 | 17.4 | 17.7 | top |  |
| 13 | Supreme Leggings of the Tiger (15440, suffix 723) | 18.3 |  |  |  | 18.3 | 17.4 | 17.7 | top |  |
| 14 | Nightshade Leggings of Agility (10227, suffix 370) | 17.8 |  |  |  | 17.8 | 17.0 | 17.1 | top |  |
| 15 | Grand Legguards of Agility (15194, suffix 370) | 17.8 |  |  |  | 17.8 | 17.0 | 17.1 | top |  |
| 16 | Wanderer's Leggings of Agility (10112, suffix 368) | 16.6 |  |  |  | 16.6 | 15.8 | 15.9 | top |  |
| 17 | Peerless Leggings of Agility (15431, suffix 368) | 16.6 |  |  |  | 16.6 | 15.8 | 15.9 | top |  |
| 18 | Traveler's Leggings (8300) | 16.3 |  |  |  | 16.3 | 15.6 | 15.9 | top |  |
| 19 | Blademaster Hakama (276340) | 16.3 |  |  |  | 16.3 | 15.5 | 15.7 | top |  |
| 21 | Praetorian Leggings of Agility (15186, suffix 367) | 15.9 |  |  |  | 15.9 | 15.2 | 15.3 | top |  |
| 22 | Dire Warbear Woolies (227804) | 14.8 |  |  |  | 14.8 | 15.8 | 14.3 | top |  |
| 39 | Wildheart Kilt (16719) | 5.0 |  |  | 7.3 | 12.3 | 12.0 | 12.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Magister's Leggings (16687) | 7.1 |  |  | 0.3 | 7.5 | 8.7 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Leggings (16699) | 1.4 |  |  | 0.3 | 1.7 | 1.6 | 1.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Devout Skirt (16694) | 1.0 |  |  | 0.3 | 1.3 | 1.3 | 1.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (28 of 805 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Darkmantle Footpads (226831) | 20.8 |  |  | 5.6 | 26.4 | 26.7 | 25.7 | top, current: Darkmantle Armor: 3 piece bonus not modelled | yes |
| 2 | Shadowcraft Boots (16711) | 15.9 |  |  | 6.3 | 22.1 | 21.9 | 21.5 | top, guide: Shadowcraft Armor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 3 | Apprentice's Protective Treads (280078) | 16.2 |  |  |  | 16.2 | 15.6 | 15.6 | top |  |
| 4 | Drudge Boots (21532) | 16.0 |  |  |  | 16.0 | 15.2 | 15.5 | top |  |
| 5 | Defiler's Leather Boots (20186) | 13.2 |  |  | 2.7 | 15.9 | 15.3 | 15.5 | top |  |
| 6 | Dunestalker's Boots (20715) | 15.5 |  |  |  | 15.5 | 14.8 | 15.0 | top |  |
| 7 | Swiftwalker Boots (12553) | 15.4 |  |  |  | 15.4 | 14.6 | 14.8 | top, guide |  |
| 8 | Mongoose Boots (18506) | 15.1 |  |  |  | 15.1 | 14.3 | 14.5 | top, guide |  |
| 9 | Supreme Shoes of the Tiger (15435, suffix 708) | 13.5 |  |  |  | 13.5 | 12.8 | 13.1 | top |  |
| 10 | Mighty Boots of Agility (10146, suffix 363) | 13.4 |  |  |  | 13.4 | 12.7 | 12.9 | top |  |
| 11 | Adventurer's Boots of Agility (10257, suffix 363) | 13.4 |  |  |  | 13.4 | 12.7 | 12.9 | top |  |
| 12 | Albino Crocscale Boots (17728) | 13.0 |  |  |  | 13.0 | 12.3 | 12.5 | top |  |
| 13 | Nightshade Boots of Agility (10222, suffix 362) | 12.7 |  |  |  | 12.7 | 12.1 | 12.2 | top |  |
| 14 | Grand Boots of Agility (15189, suffix 362) | 12.7 |  |  |  | 12.7 | 12.1 | 12.2 | top |  |
| 15 | Peerless Boots of Agility (15426, suffix 362) | 12.7 |  |  |  | 12.7 | 12.1 | 12.2 | top |  |
| 16 | Dawn Treaders (19052) | 12.7 |  |  |  | 12.7 | 12.1 | 12.3 | top |  |
| 17 | Pads of the Dread Wolf (13210) | 12.7 |  |  |  | 12.7 | 12.1 | 12.5 | top, guide |  |
| 18 | Hivethrasher's Boots (275615) | 12.6 |  |  |  | 12.6 | 12.0 | 12.1 | top |  |
| 19 | Skulker's Leather Boots (252469) | 12.3 |  |  |  | 12.3 | 11.7 | 11.9 | top |  |
| 20 | Prowler's Leather Boots (252468) | 11.6 |  |  |  | 11.6 | 11.1 | 11.3 | top |  |
| 24 | Defiler's Lizardhide Boots (20167) | 10.6 |  |  | 0.4 | 11.0 | 10.5 | 10.8 | set partner |  |
| 25 | Cadaverous Walkers (14641) | 8.1 |  |  | 2.8 | 11.0 | 10.6 | 10.9 | set partner |  |
| 37 | Defias Enforcer's Prowlers (287021) | 9.2 |  |  |  | 9.2 | 8.8 | 9.1 | unvalued: set not in the sim |  |
| 50 | Wildheart Boots (16715) | 0.7 |  |  | 7.3 | 8.0 | 7.9 | 8.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Dreadmist Sandals (16704) | 1.3 |  |  | 0.3 | 1.6 | 1.5 | 1.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Magister's Boots (16682) | 0.8 |  |  | 0.3 | 1.2 | 1.1 | 1.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Devout Sandals (16691) | 0.6 |  |  | 0.3 | 1.0 | 0.9 | 1.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Stormcloth Boots (10039) | 0.9 |  |  |  | 0.9 | 0.8 | 0.9 | unvalued: set not in the sim |  |

## finger (26 of 797 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 20.2 |  |  |  | 20.2 | 21.2 | 19.5 | top, guide | yes |
| 2 | Cutthroat's Signet (272408) | 16.2 |  |  |  | 16.2 | 17.1 | 15.6 | top, current | yes |
| 3 | Tarnished Elven Ring (18500) | 13.3 |  |  |  | 13.3 | 14.4 | 12.7 | top, guide |  |
| 4 | Blackstone Ring (17713) | 13.2 |  |  |  | 13.2 | 14.3 | 12.8 | top, guide |  |
| 5 | Painweaver Band (13098) | 12.6 |  |  |  | 12.6 | 12.3 | 12.3 | top, guide |  |
| 6 | Legionnaire's Band (19510) | 11.3 |  |  |  | 11.3 | 10.7 | 11.0 | top |  |
| 7 | Opal Ring of the Tiger (11980, suffix 699) | 10.6 |  |  |  | 10.6 | 10.1 | 10.3 | top |  |
| 8 | Prismatic Band of the Tiger (12017, suffix 697) | 10.2 |  |  |  | 10.2 | 9.8 | 9.9 | top |  |
| 9 | Magma Forged Band (22255) | 10.2 |  |  |  | 10.2 | 9.8 | 9.9 | top |  |
| 10 | Don Rodrigo's Band (21563) | 10.0 |  |  |  | 10.0 | 9.7 | 9.6 | top |  |
| 11 | Innervating Band (18701) | 10.0 |  |  |  | 10.0 | 9.5 | 9.6 | top |  |
| 12 | Don Mauricio's Band of Domination (22433) | 9.7 |  |  |  | 9.7 | 9.4 | 9.3 | top, guide |  |
| 13 | Venomvessel Ring (280015) | 8.1 |  |  |  | 8.1 | 9.6 | 7.8 | top, guide |  |
| 14 | Peridot Circle of the Tiger (11979, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 15 | Vermilion Band of the Tiger (11992, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 16 | Granite Ring of the Tiger (12005, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 17 | Jungle Ring of the Tiger (12016, suffix 696) | 9.6 |  |  |  | 9.6 | 9.2 | 9.3 | top |  |
| 18 | Drakeclaw Band of Agility (10795, suffix 267) | 9.6 |  |  |  | 9.6 | 9.1 | 9.2 | top |  |
| 19 | Rune Band of Wizardry (22339) | 7.9 |  |  |  | 7.9 | 9.3 | 7.7 | top, guide |  |
| 20 | Legionnaire's Band (19511) | 9.3 |  |  |  | 9.3 | 8.8 | 9.0 | top |  |
| 21 | Queen Guard's Royal Seal (284282) | 8.9 |  |  |  | 8.9 | 8.5 | 8.7 | top |  |
| 26 | Eagle's Head Signet (260217) | 8.9 |  |  |  | 8.9 | 8.5 | 8.6 | top |  |
| 27 | Engraved Band (260219) | 8.8 |  |  |  | 8.8 | 8.6 | 8.6 | top |  |
| 37 | Signet of the Soulless Rider (284102) | 8.0 |  |  |  | 8.0 | 8.5 | 7.8 | unvalued: set not in the sim |  |
| 40 | Ring of Demonic Guile (18314) | 6.9 |  |  |  | 6.9 | 8.3 | 6.6 | guide |  |
| 121 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.6 | 11.2 |  |  | 19.8 | 19.6 | 19.4 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top |  |
| 3 | Heart of Wyrmthalak (22321) | 0.0 | 15.7 |  |  | 15.7 | 15.7 | 15.7 | top, guide | yes |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.2 |  |  | 14.2 | 14.2 | 14.2 | top, current |  |
| 5 | Behemoth Bones (280065) | 10.2 |  |  |  | 10.2 | 9.8 | 10.1 | top, guide |  |
| 6 | Hand of Justice (11815) | 3.6 | 6.6 |  |  | 10.2 | 10.0 | 10.1 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 9.0 |  |  |  | 9.0 | 9.8 | 8.8 | top |  |
| 8 | Counterattack Lodestone (18537) | 9.0 |  |  |  | 9.0 | 8.6 | 8.9 | top, guide |  |
| 9 | Smolderweb's Eye (13213) | 6.9 |  |  |  | 6.9 | 8.3 | 6.6 | top, guide |  |
| 10 | Royal Seal of Eldre'Thalas (18465) | 6.9 |  |  |  | 6.9 | 8.3 | 6.6 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 7.2 | 0.4 |  |  | 7.6 | 8.2 | 7.0 | top, guide |  |
| 12 | Barov Peasant Caller (14022) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 13 | Flamebreak Talisman (280071) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 14 | Everlook Pathcarver (274759) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 15 | Bolt's Charged Eyeball (280032) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 16 | Everlook Delivery Bot (274760) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 17 | Thaelemaches' Talisman (276337) | 5.4 |  |  |  | 5.4 | 5.2 | 5.4 | top, guide |  |
| 18 | Winds of Tanaris (286556) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 19 | Jewel of the Guard Captain (270225) | 4.8 |  |  |  | 4.8 | 4.6 | 4.6 | top |  |
| 20 | Cannonball Runner (13382) | 3.4 |  |  |  | 3.4 | 4.2 | 3.3 | top, guide: unmodelled use |  |
| 21 | Scalding Flamehoof (280074) | 4.0 |  |  |  | 4.0 | 3.8 | 3.9 | top |  |
| 30 | Defiler's Talisman (20072) | 0.6 |  |  |  | 0.6 | 0.5 | 0.6 | unvalued: unmodelled use |  |
| 31 | Defiler's Talisman (21115) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 39 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (22 of 165 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felstriker (12590) | 0.0 | 17.4 | 5.6 |  | 23.0 | 23.0 | 23.0 | top, guide | yes |
| 2 | Alcor's Sunrazor (14555) | 0.0 | 6.6 | 5.9 |  | 12.5 | 12.5 | 12.5 | top, guide |  |
| 3 | Heartseeker (12783) | 11.2 |  | -2.2 |  | 9.0 | 8.7 | 8.6 | top, guide |  |
| 4 | Glacial Blade (19099) | 6.4 | 1.9 |  |  | 8.2 | 7.9 | 8.0 | top, current |  |
| 5 | Shadowblade (2163) | 10.1 | 4.5 | -7.9 |  | 6.7 | 8.0 | 6.3 | top |  |
| 6 | Tooth of the Matriarch (280021) | 10.7 |  | -3.4 |  | 7.3 | 6.9 | 6.9 | top, guide |  |
| 7 | The Lobotomizer (19324) | 0.0 | 4.7 | 1.9 |  | 6.6 | 6.6 | 6.6 | top, guide |  |
| 8 | King Mosh's Tooth (286613) | 10.9 |  | -5.5 |  | 5.4 | 4.9 | 5.1 | top, guide |  |
| 9 | Scout's Blade (19542) | 8.5 |  | -3.5 |  | 5.0 | 4.6 | 4.7 | top |  |
| 10 | Bonescraper (13368) | 9.0 |  | -4.8 |  | 4.2 | 3.8 | 4.1 | top, guide |  |
| 11 | Pip's Skinner (12709) | 6.0 |  | -2.4 |  | 3.6 | 3.3 | 3.5 | top, guide |  |
| 12 | Specter's Blade (18758) | 7.2 |  | -3.7 |  | 3.5 | 3.2 | 3.5 | top |  |
| 13 | Scarlet Kris (5267) | 6.8 |  | -4.3 |  | 2.6 | 2.2 | 2.3 | top, guide |  |
| 14 | Darrowspike (13984) | 0.0 | 6.1 | -3.9 |  | 2.2 | 2.2 | 2.2 | top |  |
| 15 | Frightalon (14024) | 6.0 |  | -6.2 |  | -0.2 | -0.5 | -0.3 | top, guide |  |
| 16 | Dark Whisper Blade (20720) | 1.3 |  | -2.5 |  | -1.2 | -1.3 | -1.2 | top |  |
| 17 | Bloodstrike Dagger of the Tiger (15247, suffix 690) | 7.7 |  | -10.4 |  | -2.7 | -3.0 | -2.9 | top |  |
| 18 | Tunnelweb Pincer (280085) | 8.5 |  | -12.0 |  | -3.5 | -3.8 | -3.8 | top |  |
| 19 | Demon Blade of Agility (15246, suffix 173) | 7.6 |  | -12.5 |  | -4.8 | -5.2 | -5.1 | top |  |
| 20 | Keris of Zul'Serak (12582) | 0.0 | 1.6 | -6.7 |  | -5.2 | -5.2 | -5.2 | top |  |
| 29 | Enchanted Azsharite Felbane Dagger (10697) | 5.4 |  | -15.6 |  | -10.2 | -10.5 | -10.3 | unvalued: unmodelled use |  |
| 32 | Julie's Dagger (6660) | 0.0 |  | -11.4 |  | -11.4 | -11.4 | -11.4 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 590 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Distracting Dagger (18392) | 5.2 |  |  |  | 5.2 | 5.4 | 4.8 | top, current | yes |
| 2 | Felstriker (12590) | 0.0 | 11.7 | -6.6 |  | 5.1 | 5.1 | 5.1 | top, guide |  |
| 3 | Ironwood Blade (279259) | 10.0 |  | -8.1 |  | 1.9 | 3.2 | 1.6 | top, guide |  |
| 4 | Greenhammer (279261) | 12.5 |  | -11.1 |  | 1.5 | 2.6 | 1.0 | top, guide |  |
| 5 | Alcor's Sunrazor (14555) | 0.0 | 4.5 | -2.3 |  | 2.2 | 2.2 | 2.2 | top, guide |  |
| 6 | Talon of Tor'Rel (280012) | 5.0 |  | -3.6 |  | 1.4 | 1.2 | 1.4 | top |  |
| 7 | Bonescraper (13368) | 9.0 |  | -9.0 |  | -0.0 | -0.4 | -0.1 | top, guide |  |
| 8 | Bone Slicing Hatchet (18737) | 8.5 |  | -9.3 |  | -0.7 | -1.2 | -1.1 | top |  |
| 9 | Flurry Axe (871) | 0.0 | 11.7 | -12.5 |  | -0.7 | -0.7 | -0.7 | top |  |
| 10 | Shadowblade (2163) | 10.1 | 3.1 | -15.3 |  | -2.1 | -0.9 | -2.5 | top |  |
| 11 | King Mosh's Tooth (286613) | 10.9 |  | -12.0 |  | -1.1 | -1.6 | -1.4 | top, guide |  |
| 12 | Tooth of the Matriarch (280021) | 10.7 |  | -12.0 |  | -1.3 | -1.7 | -1.7 | top, guide |  |
| 13 | Mirah's Song (15806) | 8.7 |  | -10.6 |  | -1.9 | -2.3 | -2.2 | top |  |
| 14 | Heartseeker (12783) | 11.2 |  | -13.7 |  | -2.5 | -2.9 | -3.0 | top, guide |  |
| 15 | Scarlet Kris (5267) | 6.8 |  | -9.5 |  | -2.7 | -3.0 | -2.9 | top, guide |  |
| 16 | Lefty's Brass Knuckle (22317) | 10.2 |  | -13.3 |  | -3.1 | -3.5 | -3.4 | top |  |
| 17 | Scout's Blade (19542) | 8.5 |  | -12.1 |  | -3.5 | -4.0 | -3.9 | top |  |
| 18 | Well Balanced Axe (18347) | 7.4 |  | -11.1 |  | -3.6 | -4.0 | -3.9 | top |  |
| 19 | Frightalon (14024) | 6.0 |  | -9.8 |  | -3.8 | -4.0 | -3.8 | top, guide |  |
| 20 | The Jaw Breaker (22322) | 10.4 |  | -14.2 |  | -3.8 | -4.1 | -4.1 | top |  |
| 21 | Glacial Blade (19099) | 6.4 | 3.0 | -13.4 |  | -4.0 | -4.3 | -4.2 | current |  |
| 27 | The Lobotomizer (19324) | 0.0 | 3.2 | -10.5 |  | -7.4 | -7.4 | -7.4 | guide |  |
| 43 | Enchanted Azsharite Felbane Dagger (10697) | 5.4 |  | -16.0 |  | -10.6 | -10.8 | -10.6 | unvalued: unmodelled use |  |
| 54 | Julie's Dagger (6660) | 0.0 |  | -12.4 |  | -12.4 | -12.4 | -12.4 | unvalued: unmodelled chance on hit |  |
| 85 | Hurd Smasher (13198) | 0.0 |  | -16.5 |  | -16.5 | -16.5 | -16.5 | unvalued: unmodelled chance on hit |  |
| 101 | Jang'thraze the Protector (9380) | 0.0 |  | -18.7 |  | -18.7 | -18.7 | -18.7 | unvalued: unmodelled use, chance on hit |  |
| 113 | Fist of the Damned (10804) | 0.0 |  | -20.9 |  | -20.9 | -20.9 | -20.9 | unvalued: unmodelled chance on hit |  |
| 126 | Serenity (12781) | 0.0 |  | -25.4 |  | -25.4 | -25.4 | -25.4 | unvalued: unmodelled chance on hit |  |

## ranged (20 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Satyr's Bow (18323) | 8.1 |  |  |  | 8.1 | 9.5 | 7.8 | top, guide |  |
| 2 | Blackcrow (12651) | 8.1 |  |  |  | 8.1 | 9.3 | 7.8 | top, guide |  |
| 3 | Precisely Calibrated Boomstick (2100) | 8.8 |  |  |  | 8.8 | 8.4 | 8.4 | top, guide | yes |
| 4 | Deep Jungle Rifle (280020) | 7.9 |  |  |  | 7.9 | 8.4 | 7.7 | top, guide |  |
| 5 | Bloodseeker (19107) | 7.1 |  |  |  | 7.1 | 6.7 | 6.9 | top, current |  |
| 6 | Ancient Bone Bow (18680) | 7.0 |  |  |  | 7.0 | 6.7 | 6.7 | top |  |
| 7 | Assassin's Throwing Axe (21135) | 7.0 |  |  |  | 7.0 | 6.7 | 6.7 | top |  |
| 8 | Escape Plan (287026) | 7.0 |  |  |  | 7.0 | 6.7 | 6.7 | top |  |
| 9 | Truesight Rifle (280083) | 6.9 |  |  |  | 6.9 | 6.7 | 6.7 | top |  |
| 10 | Riphook (12653) | 6.6 |  |  |  | 6.6 | 6.3 | 6.5 | top |  |
| 11 | Eaglehorn Long Bow (13023) | 6.6 |  |  |  | 6.6 | 6.2 | 6.3 | top |  |
| 12 | Crystal Slugthrower (20722) | 6.2 |  |  |  | 6.2 | 5.9 | 6.1 | top |  |
| 13 | Guttbuster (13139) | 6.1 |  |  |  | 6.1 | 5.8 | 5.9 | top |  |
| 14 | Heartseeking Crossbow (13040) | 5.9 |  |  |  | 5.9 | 5.6 | 5.7 | top |  |
| 15 | Archstrike Bow of the Tiger (15289, suffix 684) | 5.8 |  |  |  | 5.8 | 5.5 | 5.6 | top |  |
| 16 | Hawkeye Bow of Agility (15296, suffix 168) | 5.7 |  |  |  | 5.7 | 5.5 | 5.5 | top |  |
| 17 | Houndmaster's Rifle (11629) | 5.5 |  |  |  | 5.5 | 5.3 | 5.4 | top |  |
| 18 | Gryphonwing Long Bow (13022) | 5.3 |  |  |  | 5.3 | 5.0 | 5.1 | top |  |
| 19 | Noggle's Razorblade (287076) | 5.1 |  |  |  | 5.1 | 4.9 | 4.9 | top |  |
| 20 | Blasthorn Bow of Agility (15288, suffix 167) | 5.1 |  |  |  | 5.1 | 4.8 | 4.9 | top |  |

