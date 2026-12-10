# Shortlist: ret

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2e06c41b84bc4c80ee38`, in 5m38s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.1% (above 8% hit).

Final set: hit 8.1% (above 8% hit).

Weights per point (the six largest):

- current: Expertise 12.6848, Crit 7.8106, Hit 1.7233, Strength 0.5148, SpellPower 0.4215, SpellDamage 0.4215
- below 8% hit: Hit 15.3238, Expertise 11.1459, Crit 7.8104, Strength 0.4906, SpellPower 0.4031, SpellDamage 0.4031
- above 8% hit: Expertise 12.6984, Crit 7.8049, Hit 1.7713, Strength 0.5148, SpellPower 0.4229, SpellDamage 0.4229

## head (45 of 2527 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 28.3 |  |  |  | 28.3 | 55.1 | 28.4 | top, current | yes |
| 2 | Stalwart Helm (250599) | 25.6 |  |  |  | 25.6 | 51.9 | 25.8 | top, guide |  |
| 3 | Mask of the Unforgiven (13404) | 11.7 |  |  |  | 11.7 | 38.8 | 11.7 | top, guide |  |
| 4 | Scarlet Executioner's Guise (284086) | 14.9 |  |  |  | 14.9 | 34.8 | 15.0 | top, guide |  |
| 5 | Greathelm of the Colossus (278258) | 18.2 |  |  |  | 18.2 | 31.0 | 18.2 | top |  |
| 6 | Helm of the Executioner (22411) | 11.0 |  |  |  | 11.0 | 31.0 | 11.1 | top, guide |  |
| 7 | Blue Dragonscale Helm (252604) | 18.0 |  |  |  | 18.0 | 30.9 | 18.1 | top, guide |  |
| 8 | Soulforge Greathelm (226976) | 27.9 |  |  | 2.6 | 30.5 | 29.6 | 30.5 | top, guide |  |
| 9 | Helm of the Murkwatch (278417) | 17.6 |  |  |  | 17.6 | 30.5 | 17.7 | top |  |
| 10 | Judgement Crown (16955) | 30.1 |  |  |  | 30.1 | 28.8 | 30.2 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 11 | Justice Crown (280930) | 25.7 |  |  | 3.5 | 29.3 | 28.1 | 29.3 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 12 | Mask of Festering Madness (278237) | 13.1 |  |  |  | 13.1 | 29.2 | 13.1 | top |  |
| 13 | Helm of the Unbreakable (278315) | 29.1 |  |  |  | 29.1 | 26.4 | 29.2 | top |  |
| 14 | Spellweaver's Turban (22267) | 15.6 |  |  |  | 15.6 | 28.6 | 15.7 | top, guide |  |
| 15 | Black Dragonscale Helm (252605) | 28.0 |  |  |  | 28.0 | 27.4 | 28.0 | top, guide |  |
| 16 | Helm of the Empty Vessel (278432) | 27.2 |  |  |  | 27.2 | 26.1 | 27.3 | top |  |
| 17 | Eye of Rend (12587) | 20.8 |  |  |  | 20.8 | 27.2 | 20.8 | top, guide |  |
| 18 | Tempestwing Circlet (278280) | 24.7 |  |  |  | 24.7 | 24.2 | 24.8 | top |  |
| 19 | Moon Guard Warhelm (278524) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 20 | Roostkeeper's Visage (278273) | 23.2 |  |  |  | 23.2 | 21.2 | 23.2 | top |  |
| 21 | Carrion Scorpid Helm (18479) | 9.7 |  |  |  | 9.7 | 23.0 | 9.8 | top |  |
| 23 | Hood of Twisted Renewal (278247) | 22.3 |  |  |  | 22.3 | 22.1 | 22.3 | top |  |
| 25 | Soulforge Crown (226981) | 18.4 |  |  | 2.6 | 21.0 | 20.5 | 21.0 | top |  |
| 26 | Outlaw's Collar (279253) | 20.7 |  |  |  | 20.7 | 20.5 | 20.7 | top, guide |  |
| 28 | Defias Enforcer's Mask (287019) | 19.7 |  |  |  | 19.7 | 17.9 | 19.7 | top, unvalued: set not in the sim |  |
| 29 | Blessed Plate Helm (250593) | 15.6 |  |  | 3.9 | 19.5 | 18.8 | 19.6 | top |  |
| 30 | Justice Greathelm (280937) | 15.6 |  |  | 3.7 | 19.4 | 18.7 | 19.4 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 31 | Crown of the Blackmaw (278960) | 19.3 |  |  |  | 19.3 | 18.8 | 19.3 | top |  |
| 32 | Crown of the Hollow Queen (278615) | 19.1 |  |  |  | 19.1 | 18.3 | 19.2 | top |  |
| 33 | Coif of Elements (16667) | 16.4 |  |  | 2.7 | 19.1 | 18.4 | 19.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Lightforge Helm (16727) | 14.6 |  |  | 2.7 | 17.3 | 16.8 | 17.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Magister's Crown (16686) | 14.5 |  |  | 2.5 | 17.1 | 16.5 | 17.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Wildheart Cowl (16720) | 11.9 |  |  | 4.7 | 16.6 | 16.1 | 16.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Dreadmist Mask (16698) | 13.7 |  |  | 2.5 | 16.2 | 15.7 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Soulforge Faceguard (226989) | 12.2 |  |  | 2.6 | 14.8 | 14.3 | 14.9 | set partner |  |
| 79 | Beaststalker's Cap (16677) | 12.4 |  |  | 2.1 | 14.6 | 14.3 | 14.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Helm of Valor (16731) | 12.0 |  |  | 2.6 | 14.6 | 14.1 | 14.6 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Crown (16693) | 11.0 |  |  | 2.5 | 13.5 | 13.1 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Justice Headpiece (280936) | 12.5 |  |  | 0.9 | 13.5 | 12.9 | 13.5 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 104 | Shadowcraft Cap (16707) | 11.3 |  |  | 2.1 | 13.5 | 13.2 | 13.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Imperial Plate Helm (12427) | 9.8 |  |  | 3.3 | 13.1 | 12.6 | 13.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 156 | Savage Gladiator Helm (11729) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | unvalued: set not in the sim |  |
| 176 | Enchanted Thorium Helm (12620) | 6.9 |  |  |  | 6.9 | 6.6 | 6.9 | guide |  |
| 225 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 226 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (31 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 12.5 |  |  |  | 12.5 | 26.0 | 12.5 | top |  |
| 2 | King's Covenant (278495) | 14.8 |  |  |  | 14.8 | 22.3 | 14.8 | top |  |
| 3 | Star of Mystaria (12103) | 4.7 |  |  |  | 4.7 | 22.3 | 4.8 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 8.3 |  |  |  | 8.3 | 21.6 | 8.4 | top, guide |  |
| 5 | Gorget of Remorse (278475) | 15.8 |  |  |  | 15.8 | 21.5 | 15.9 | top |  |
| 6 | Skywarden Pendant (278298) | 7.0 |  |  |  | 7.0 | 20.5 | 7.0 | top |  |
| 7 | Beads of Ogre Might (22150) | 7.1 |  |  |  | 7.1 | 20.4 | 7.1 | top, guide |  |
| 8 | Horn of Ve'han (275736) | 2.5 |  |  |  | 2.5 | 20.2 | 2.6 | top, guide |  |
| 9 | Great Bear's Mark (278323) | 19.3 |  |  |  | 19.3 | 17.5 | 19.3 | top, current | yes |
| 10 | Pendant of Celerity (22340) | 5.5 |  |  |  | 5.5 | 19.1 | 5.6 | top |  |
| 11 | Sentimental Locket (276740) | 5.3 |  |  |  | 5.3 | 18.8 | 5.4 | top, guide |  |
| 12 | Everstaring Abomination Eye (284097) | 2.1 |  |  |  | 2.1 | 15.7 | 2.2 | top |  |
| 13 | Seed of Unreason (278271) | 15.5 |  |  |  | 15.5 | 15.2 | 15.5 | top |  |
| 14 | Riptide Pendant (278933) | 14.8 |  |  |  | 14.8 | 14.5 | 14.8 | top |  |
| 15 | Mark of Fordring (15411) | 13.4 |  |  |  | 13.4 | 13.1 | 13.4 | top, guide |  |
| 16 | Amulet of the Darkmoon (19491) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top, guide |  |
| 17 | Shockseed Amulet (278546) | 11.9 |  |  |  | 11.9 | 11.7 | 11.9 | top |  |
| 18 | Whisperchain Amulet (278453) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 19 | Lady Maye's Pendant (14558) | 11.0 |  |  |  | 11.0 | 10.6 | 11.1 | top, guide |  |
| 20 | Emberfury Talisman (12929) | 10.6 |  |  |  | 10.6 | 10.5 | 10.6 | top, guide |  |
| 21 | Tempest Talisman (18317) | 10.6 |  |  |  | 10.6 | 10.5 | 10.6 | top, guide |  |
| 22 | Orb of the Darkmoon (19426) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top |  |
| 23 | Beads of Ogre Mojo (22149) | 9.5 |  |  |  | 9.5 | 9.1 | 9.6 | top |  |
| 24 | Prismatic Pendant of the Tiger (12048, suffix 698) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top |  |
| 25 | Vermilion Necklace of the Tiger (12027, suffix 696) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top |  |
| 26 | Granite Necklace of the Tiger (12036, suffix 696) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top |  |
| 27 | Demon Worshipper's Necklace (287035) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top |  |
| 28 | Jungle Necklace of the Tiger (12046, suffix 695) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | top |  |
| 93 | Lei of Lilies (1315) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 94 | Drakefire Amulet (16309) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |
| 97 | Lady Alizabeth's Pendant (13002) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | guide |  |

## shoulder (48 of 2195 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Spaulders (280929) | 18.8 |  |  | 3.5 | 22.3 | 35.2 | 22.4 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Pauldrons of the Hollow God (278431) | 14.8 |  |  |  | 14.8 | 34.7 | 14.9 | top |  |
| 3 | Auroral Epaulets (278607) | 19.4 |  |  |  | 19.4 | 32.2 | 19.5 | top, current | yes |
| 4 | Thundercrest Pauldrons (278297) | 18.4 |  |  |  | 18.4 | 31.3 | 18.4 | top |  |
| 5 | Dreamless Sky Epaulets (278441) | 16.3 |  |  |  | 16.3 | 29.3 | 16.4 | top |  |
| 6 | Justice Spaulders (273910) | 17.3 |  |  |  | 17.3 | 28.9 | 17.4 | top |  |
| 7 | Truestrike Shoulders (12927) | 8.0 |  |  |  | 8.0 | 28.2 | 8.1 | top, guide |  |
| 8 | Soulforge Spaulders (226969) | 25.1 |  |  | 2.6 | 27.7 | 25.6 | 27.7 | top, guide |  |
| 9 | Lightforge Spaulders (16729) | 11.7 |  |  | 2.7 | 14.4 | 26.3 | 14.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Wyrmhide Spaulders (12082) | 5.2 |  |  |  | 5.2 | 25.4 | 5.2 | top, guide |  |
| 11 | Spaulders of the King's Hunt (278410) | 12.1 |  |  |  | 12.1 | 25.4 | 12.2 | top |  |
| 12 | Hermit's Pauldron (275737) | 7.8 |  |  |  | 7.8 | 25.2 | 7.9 | top, guide |  |
| 13 | Twin Fang Mantle (278660) | 18.5 |  |  |  | 18.5 | 24.7 | 18.6 | top |  |
| 14 | Pauldrons of Zin-Azshari (278526) | 22.9 |  |  |  | 22.9 | 21.9 | 23.0 | top |  |
| 15 | Spaulders of Lost Paths (278421) | 9.1 |  |  |  | 9.1 | 22.6 | 9.1 | top |  |
| 16 | Soulstealer Mantle (13374) | 8.8 |  |  |  | 8.8 | 22.1 | 8.8 | top, guide |  |
| 17 | Death's Clutch (14503) | 13.5 |  |  |  | 13.5 | 21.2 | 13.5 | top, guide |  |
| 18 | Savage Gladiator Shoulders (277117) | 7.9 |  |  |  | 7.9 | 21.2 | 7.9 | top, guide: set not in the sim |  |
| 19 | Defiler's Lamellar Spaulders (20184) | 19.4 |  |  |  | 19.4 | 18.7 | 19.4 | top, guide |  |
| 20 | Mantle of the Timbermaw (19050) | 19.1 |  |  |  | 19.1 | 18.6 | 19.2 | top, guide |  |
| 21 | Defiler's Plate Spaulders (20212) | 16.4 |  |  | 2.4 | 18.8 | 18.2 | 18.8 | top |  |
| 22 | Darkspear Pauldrons (272105) | 18.5 |  |  |  | 18.5 | 18.3 | 18.5 | top |  |
| 23 | Darkspear Epaulets (272106) | 18.5 |  |  |  | 18.5 | 18.3 | 18.5 | top |  |
| 24 | Spaulders of Containment (287022) | 18.3 |  |  |  | 18.3 | 16.5 | 18.3 | top, guide |  |
| 25 | Defiler's Mail Pauldrons (20203) | 15.5 |  |  | 2.4 | 17.9 | 17.3 | 17.9 | top |  |
| 26 | Skyhowl Spaulder (278959) | 17.7 |  |  |  | 17.7 | 16.9 | 17.8 | top |  |
| 27 | Ironfeather Shoulders (15067) | 12.7 |  |  | 4.2 | 16.9 | 16.4 | 17.0 | top |  |
| 28 | Spritewing Mantle (278263) | 16.4 |  |  |  | 16.4 | 16.1 | 16.4 | top |  |
| 29 | Defiler's Leather Shoulders (20194) | 13.8 |  |  | 2.4 | 16.2 | 15.8 | 16.2 | top |  |
| 30 | Defiler's Chain Pauldrons (20158) | 13.6 |  |  | 2.4 | 16.0 | 15.7 | 16.0 | top |  |
| 33 | Justice Epaulets (280935) | 14.8 |  |  | 0.9 | 15.7 | 15.4 | 15.7 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 41 | Justice Pauldrons (280942) | 10.1 |  |  | 3.7 | 13.8 | 13.4 | 13.8 | unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 42 | Shadowcraft Spaulders (16708) | 9.0 |  |  | 2.1 | 11.2 | 13.8 | 11.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Wildheart Spaulders (16718) | 9.0 |  |  | 4.7 | 13.7 | 13.3 | 13.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Magister's Mantle (16689) | 10.6 |  |  | 2.5 | 13.1 | 12.7 | 13.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Blessed Plate Pauldrons (250586) | 9.1 |  |  | 3.9 | 13.1 | 12.7 | 13.1 | set partner |  |
| 58 | Dreadmist Mantle (16701) | 9.9 |  |  | 2.5 | 12.4 | 12.0 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Spaulders of Valor (16733) | 9.6 |  |  | 2.6 | 12.2 | 11.9 | 12.2 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Defiler's Epaulets (20176) | 11.0 |  |  | 0.3 | 11.3 | 10.9 | 11.4 | set partner |  |
| 83 | Devout Mantle (16695) | 8.5 |  |  | 2.5 | 11.0 | 10.7 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Pauldrons of Elements (16669) | 8.1 |  |  | 2.7 | 10.8 | 10.5 | 10.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Soulforge Pauldrons (226987) | 8.2 |  |  | 2.6 | 10.8 | 10.4 | 10.8 | set partner |  |
| 105 | Defias Enforcer's Shoulderpads (276741) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | unvalued: set not in the sim |  |
| 108 | Soulforge Epaulets (226979) | 7.5 |  |  | 2.6 | 10.1 | 9.8 | 10.1 | set partner |  |
| 120 | Imperial Plate Shoulders (12428) | 6.5 |  |  | 3.3 | 9.8 | 9.5 | 9.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 133 | Stormshroud Shoulders (15058) | 8.2 |  |  | 1.1 | 9.3 | 9.3 | 9.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 134 | Beaststalker's Mantle (16679) | 7.0 |  |  | 2.1 | 9.1 | 8.9 | 9.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 225 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 1459 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 13.0 |  |  |  | 13.0 | 27.5 | 13.1 | top, current | yes |
| 2 | Cloak of the Unerring (278412) | 12.5 |  |  |  | 12.5 | 25.7 | 12.5 | top |  |
| 3 | Arcanoweave Cloak (272411) | 11.0 |  |  |  | 11.0 | 24.2 | 11.1 | top, guide |  |
| 4 | Eskhandar's Pelt (18204) | 10.0 |  |  |  | 10.0 | 23.6 | 10.0 | top |  |
| 5 | Howler's Furs (272414) | 8.0 |  |  |  | 8.0 | 21.3 | 8.0 | top, guide |  |
| 6 | Cloak of the Verdant Conclave (278446) | 18.3 |  |  |  | 18.3 | 16.5 | 18.3 | top |  |
| 7 | Decayer's Drape (278270) | 3.1 |  |  |  | 3.1 | 16.6 | 3.1 | top |  |
| 8 | Stalwart Cloak (272415) | 2.2 |  |  |  | 2.2 | 15.7 | 2.2 | top, guide |  |
| 9 | Cloak of Flames (3475) | 1.7 |  |  |  | 1.7 | 15.3 | 1.8 | top |  |
| 10 | Omenfur Pelt (278962) | 8.2 |  |  |  | 8.2 | 14.9 | 8.3 | top |  |
| 11 | Sapphiron Drape (17078) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 13.7 |  |  |  | 13.7 | 13.3 | 13.8 | top |  |
| 13 | Windserpent Scaled Cloak (284866) | 4.7 |  |  |  | 4.7 | 11.4 | 4.7 | top, guide |  |
| 14 | Drape of the Black Thorn (278215) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | top |  |
| 15 | Heliotrope Cloak (18496) | 11.0 |  |  |  | 11.0 | 10.9 | 11.0 | top, guide |  |
| 16 | Phantom Commander Cloak (278259) | 10.6 |  |  |  | 10.6 | 10.3 | 10.6 | top |  |
| 17 | Tattered Kirin Tor Cloak (286994) | 3.4 |  |  |  | 3.4 | 10.1 | 3.5 | top, guide |  |
| 18 | Cape of the Black Baron (13340) | 10.0 |  |  |  | 10.0 | 9.7 | 10.0 | top, guide |  |
| 19 | Deathguard's Cloak (20068) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, guide |  |
| 20 | Hide of the Wild (18510) | 9.3 |  |  |  | 9.3 | 8.9 | 9.4 | top |  |
| 21 | Pale Moon Cloak (18734) | 5.5 |  |  |  | 5.5 | 9.4 | 5.5 | top, guide |  |
| 22 | Regal Direhorn Drape (280045) | 9.3 |  |  |  | 9.3 | 8.8 | 9.3 | top, guide |  |
| 23 | Shroud of Domination (22337) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top, guide |  |
| 24 | Master's Cloak of the Tiger (10249, suffix 696) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top |  |
| 25 | Adventurer's Cape of the Tiger (10258, suffix 696) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top |  |
| 26 | Masterwork Cape of the Tiger (10267, suffix 696) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top |  |
| 27 | Supreme Cape of the Tiger (15437, suffix 696) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top |  |
| 28 | Fel Cape (279269) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | top, guide |  |
| 32 | Chromatic Cloak (18509) | 8.1 |  |  |  | 8.1 | 8.1 | 8.1 | guide |  |
| 67 | Shifting Cloak (18511) | 6.7 |  |  |  | 6.7 | 6.6 | 6.7 | guide |  |
| 74 | Horseman's Unyielding Shroud (284100) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | unvalued: set not in the sim |  |
| 79 | Dark Phantom Cape (13122) | 5.7 |  |  |  | 5.7 | 5.7 | 5.7 | guide |  |

## chest (48 of 3256 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 17.0 |  |  |  | 17.0 | 44.0 | 17.1 | top |  |
| 2 | Justice Breastplate (280928) | 39.4 |  |  | 3.5 | 42.9 | 39.7 | 43.0 | top, current: Justice Battlegear: 3 piece bonus not modelled | yes |
| 3 | Dawn Armor (252483) | 23.7 |  |  |  | 23.7 | 37.1 | 23.7 | top, guide |  |
| 4 | Robes of Dark Summons (280057) | 12.4 |  |  |  | 12.4 | 36.5 | 12.5 | top, guide |  |
| 5 | Breastplate of Bloodthirst (12757) | 22.2 |  |  |  | 22.2 | 35.2 | 22.2 | top |  |
| 6 | Chain of the Dark Elder (278314) | 34.6 |  |  |  | 34.6 | 33.3 | 34.6 | top |  |
| 7 | Soulforge Breastplate (226973) | 29.6 |  |  | 2.6 | 32.2 | 31.2 | 32.2 | top, guide |  |
| 8 | Convergence Plate (278500) | 32.0 |  |  |  | 32.0 | 30.8 | 32.0 | top |  |
| 9 | Timbermaw Tunic (252484) | 31.7 |  |  |  | 31.7 | 30.8 | 31.7 | top, guide |  |
| 10 | Wildfang Chainmail (278544) | 18.2 |  |  |  | 18.2 | 31.3 | 18.2 | top |  |
| 11 | Furbolg Rib Protector (280084) | 10.7 |  |  |  | 10.7 | 31.0 | 10.8 | top, guide |  |
| 12 | Warplate of Burden (278452) | 30.9 |  |  |  | 30.9 | 30.1 | 30.9 | top |  |
| 13 | Soulforge Chestguards (226992) | 27.8 |  |  | 2.6 | 30.4 | 28.0 | 30.4 | top |  |
| 14 | Ritualforged Breastplate (280210) | 27.4 |  |  |  | 27.4 | 26.4 | 27.5 | top |  |
| 15 | Tunic of the Restless (278449) | 13.9 |  |  |  | 13.9 | 27.3 | 13.9 | top |  |
| 16 | Vest of the Lightless Sky (278509) | 27.2 |  |  |  | 27.2 | 26.6 | 27.2 | top |  |
| 17 | Onyxia Scale Breastplate (15141) | 26.2 |  |  |  | 26.2 | 25.6 | 26.2 | top |  |
| 18 | Starshaper Vestments (278307) | 25.9 |  |  |  | 25.9 | 25.2 | 26.0 | top |  |
| 19 | Savage Gladiator Chain (11726) | 25.9 |  |  |  | 25.9 | 25.4 | 25.8 | top, guide: set not in the sim |  |
| 20 | Dynastic Breastplate (279486) | 24.9 |  |  |  | 24.9 | 24.3 | 24.9 | top |  |
| 21 | Shadowcraft Tunic (16721) | 11.7 |  |  | 2.1 | 13.9 | 24.6 | 13.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Burnished Pridescales (280073) | 10.4 |  |  |  | 10.4 | 23.6 | 10.5 | guide |  |
| 23 | Cuirass of the Broken Oath (278275) | 23.6 |  |  |  | 23.6 | 23.2 | 23.6 | top |  |
| 24 | Breastplate of the Drowned Moon (278931) | 23.3 |  |  |  | 23.3 | 22.5 | 23.4 | top |  |
| 25 | Ogre Forged Hauberk (18530) | 22.5 |  |  |  | 22.5 | 22.1 | 22.5 | top, guide |  |
| 27 | Tombstone Breastplate (13944) | 22.2 |  |  |  | 22.2 | 21.9 | 22.2 | top, guide |  |
| 28 | Justice Tunic (280934) | 20.2 |  |  | 0.9 | 21.1 | 20.6 | 21.2 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 29 | Scales of the Devourer (282027) | 20.4 |  |  |  | 20.4 | 19.6 | 20.4 | guide |  |
| 30 | Blessed Plate Chest (250594) | 16.0 |  |  | 3.9 | 20.0 | 19.2 | 20.0 | set partner |  |
| 32 | Vest of Elements (16666) | 16.8 |  |  | 2.7 | 19.5 | 18.8 | 19.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Lightforge Breastplate (16726) | 16.4 |  |  | 2.7 | 19.1 | 18.5 | 19.1 | guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Beaststalker's Tunic (16674) | 16.8 |  |  | 2.1 | 18.9 | 18.4 | 19.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Plate of the Shaman King (13168) | 18.7 |  |  |  | 18.7 | 17.9 | 18.7 | guide |  |
| 54 | Justice Chestguard (280941) | 13.2 |  |  | 3.7 | 16.9 | 16.4 | 17.0 | unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 55 | Ironfeather Breastplate (15066) | 12.7 |  |  | 4.2 | 16.9 | 16.4 | 16.9 | set partner |  |
| 56 | Magister's Robes (16688) | 14.3 |  |  | 2.5 | 16.8 | 16.2 | 16.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Stormshroud Armor (15056) | 15.6 |  |  | 1.1 | 16.7 | 16.7 | 16.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 73 | Defias Enforcer's Chest (287020) | 16.0 |  |  |  | 16.0 | 15.5 | 16.0 | unvalued: set not in the sim |  |
| 86 | Breastplate of Valor (16730) | 12.3 |  |  | 2.6 | 14.9 | 14.4 | 14.9 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Bloodmail Hauberk (14611) | 10.9 |  |  | 3.4 | 14.4 | 13.9 | 14.4 | set partner |  |
| 110 | Devout Robe (16690) | 11.0 |  |  | 2.5 | 13.5 | 13.1 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Soulforge Embrace (226984) | 10.9 |  |  | 2.6 | 13.5 | 13.0 | 13.5 | set partner |  |
| 129 | Wildheart Vest (16706) | 8.5 |  |  | 4.7 | 13.1 | 12.8 | 13.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Imperial Plate Chest (12422) | 9.8 |  |  | 3.3 | 13.1 | 12.6 | 13.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 179 | Dreadmist Robe (16700) | 7.8 |  |  | 2.5 | 10.3 | 10.0 | 10.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 218 | Enchanted Thorium Breastplate (12618) | 7.0 |  |  |  | 7.0 | 6.6 | 7.0 | guide |  |
| 287 | Dragonscale Breastplate (8367) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 296 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (41 of 1964 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreamsap Wristguards (278542) | 10.2 |  |  |  | 10.2 | 23.4 | 10.3 | top |  |
| 2 | Battleborn Armbraces (12936) | 9.5 |  |  |  | 9.5 | 23.1 | 9.6 | top, guide |  |
| 3 | Dream Prison Shackles (278507) | 10.5 |  |  |  | 10.5 | 22.4 | 10.6 | top |  |
| 4 | Vambraces of Echoing Stone (279494) | 18.7 |  |  |  | 18.7 | 18.3 | 18.8 | top, current | yes |
| 5 | Spike Crested Bracers (280061) | 6.1 |  |  |  | 6.1 | 18.2 | 6.2 | top, guide |  |
| 6 | Slashclaw Bracers (13211) | 4.6 |  |  |  | 4.6 | 18.2 | 4.7 | top, guide |  |
| 7 | Blackmist Armguards (12966) | 4.7 |  |  |  | 4.7 | 18.2 | 4.7 | top, guide |  |
| 8 | Black Court Bindings (279047) | 3.3 |  |  |  | 3.3 | 16.8 | 3.4 | top |  |
| 9 | Gargantuan Wristguards (280010) | 6.0 |  |  |  | 6.0 | 16.7 | 6.0 | top, guide |  |
| 10 | Astral Bindings (278300) | 16.3 |  |  |  | 16.3 | 14.6 | 16.3 | top |  |
| 11 | Time-Forgotten Bindings (287041) | 2.1 |  |  |  | 2.1 | 15.7 | 2.2 | top |  |
| 12 | Bearclaw Bracers (278322) | 14.9 |  |  |  | 14.9 | 14.6 | 14.9 | top |  |
| 13 | Bracers of Natural Order (278458) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 14 | Soulforge Bracers (226970) | 11.6 |  |  | 2.6 | 14.2 | 13.7 | 14.2 | top, guide |  |
| 15 | Wildheart Bracers (16714) | 8.6 |  |  | 4.7 | 13.3 | 12.9 | 13.3 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Berserker Bracers (19578) | 13.2 |  |  |  | 13.2 | 12.7 | 13.2 | top, guide |  |
| 17 | Forest Stalker's Bracers (19587) | 13.2 |  |  |  | 13.2 | 12.8 | 13.2 | top, guide |  |
| 18 | Kindred Bands (278499) | 12.7 |  |  |  | 12.7 | 12.4 | 12.8 | top |  |
| 19 | Dryad's Wrist Bindings (19595) | 12.1 |  |  |  | 12.1 | 11.6 | 12.1 | top |  |
| 20 | Bindings of Elements (16671) | 5.4 |  |  | 2.7 | 8.1 | 12.0 | 8.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Tranquil Wristguards (279256) | 11.9 |  |  |  | 11.9 | 11.3 | 11.9 | top |  |
| 22 | Berserker Bracers (19580) | 11.7 |  |  |  | 11.7 | 11.2 | 11.7 | top |  |
| 23 | Vambraces of the Sadist (13400) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | top, guide |  |
| 24 | Bracers of Royal Authority (278549) | 11.6 |  |  |  | 11.6 | 11.1 | 11.6 | top |  |
| 25 | Blessed Plate Bracers (250590) | 7.5 |  |  | 3.9 | 11.5 | 11.1 | 11.5 | top |  |
| 26 | Forest Stalker's Bracers (19589) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | top |  |
| 27 | Lightforge Bracers (16722) | 8.6 |  |  | 2.7 | 11.3 | 11.0 | 11.3 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Windtalker's Wristguards (19582) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | top |  |
| 29 | Snowdrift Bindings (278321) | 10.8 |  |  |  | 10.8 | 10.5 | 10.8 | top |  |
| 30 | Dryad's Wrist Bindings (19596) | 10.6 |  |  |  | 10.6 | 10.1 | 10.6 | top |  |
| 47 | Gordok Bracers of Power (18533) | 9.0 |  |  |  | 9.0 | 8.5 | 9.0 | guide |  |
| 55 | Dreadmist Bracers (16703) | 5.9 |  |  | 2.5 | 8.5 | 8.2 | 8.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Soulforge Bindings (226977) | 5.6 |  |  | 2.6 | 8.3 | 8.0 | 8.3 | set partner |  |
| 62 | Soulforge Wristguards (226985) | 5.6 |  |  | 2.6 | 8.2 | 7.9 | 8.2 | set partner |  |
| 63 | Imperial Plate Bracers (12425) | 4.9 |  |  | 3.3 | 8.2 | 8.0 | 8.2 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 64 | Black Steel Bindings (22205) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | guide |  |
| 65 | Beaststalker's Bindings (16681) | 6.0 |  |  | 2.1 | 8.1 | 8.0 | 8.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Shadowcraft Bracers (16710) | 5.9 |  |  | 2.1 | 8.1 | 8.0 | 8.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Bracers of Valor (16735) | 5.2 |  |  | 2.6 | 7.8 | 7.6 | 7.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Magister's Bindings (16683) | 4.7 |  |  | 2.5 | 7.2 | 7.0 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Bracers (16697) | 4.5 |  |  | 2.5 | 7.0 | 6.8 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (50 of 2327 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Gauntlets (280925) | 18.6 |  |  | 3.5 | 22.2 | 35.0 | 22.3 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Justice Gauntlets (273909) | 17.2 |  |  |  | 17.2 | 28.7 | 17.2 | top |  |
| 3 | Thunderwake Handguards (278510) | 15.2 |  |  |  | 15.2 | 28.2 | 15.3 | top |  |
| 4 | Storm Gauntlets (12632) | 9.5 | 4.6 |  |  | 14.1 | 27.4 | 14.2 | top, guide |  |
| 5 | Voone's Vice Grips (13963) | 6.5 |  |  |  | 6.5 | 26.8 | 6.6 | top, guide |  |
| 6 | Great-Horn Gauntlets (278537) | 13.2 |  |  |  | 13.2 | 26.2 | 13.2 | top |  |
| 7 | Gloves of Bitter Service (278464) | 11.4 |  |  |  | 11.4 | 24.6 | 11.5 | top |  |
| 8 | Grips of Fading Life (278239) | 24.5 |  |  |  | 24.5 | 23.9 | 24.5 | top | yes |
| 9 | Stormshroud Gloves (21278) | 9.5 |  |  | 1.1 | 10.6 | 24.2 | 10.7 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 10 | Huntmaster's Gauntlets (278277) | 24.2 |  |  |  | 24.2 | 23.2 | 24.2 | top, current |  |
| 11 | Soulforge Gauntlets (226975) | 19.7 |  |  | 2.6 | 22.3 | 21.8 | 22.4 | top, guide |  |
| 12 | Longwatch Handguards (278205) | 22.3 |  |  |  | 22.3 | 22.0 | 22.3 | top |  |
| 13 | Gauntlets of Elements (16672) | 7.4 |  |  | 2.7 | 10.1 | 22.1 | 10.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Gloves of Stolen Divinity (280209) | 21.8 |  |  |  | 21.8 | 21.4 | 21.8 | top |  |
| 15 | Dreadmist Wraps (16705) | 5.0 |  |  | 2.5 | 7.5 | 21.0 | 7.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Gauntlets of Accuracy (18349) | 7.5 |  |  |  | 7.5 | 21.0 | 7.5 | top |  |
| 17 | Bloodmail Gauntlets (14615) | 17.0 |  |  | 3.4 | 20.4 | 20.0 | 20.4 | top, guide |  |
| 18 | Starbreaker Gauntlets (278496) | 20.2 |  |  |  | 20.2 | 19.7 | 20.2 | top |  |
| 19 | Compound Gloves (287018) | 6.8 |  |  |  | 6.8 | 20.2 | 6.9 | top |  |
| 20 | Gemcutter's Grips (278918) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 21 | Raider Gauntlets (272095) | 18.6 |  |  |  | 18.6 | 17.8 | 18.6 | top |  |
| 22 | Heartflame Gauntlets (280028) | 18.5 |  |  |  | 18.5 | 18.0 | 18.5 | top, guide |  |
| 23 | Death Grips (18722) | 12.2 |  |  |  | 12.2 | 18.5 | 12.2 | guide |  |
| 24 | Gloves of Unbound Thought (279485) | 17.7 |  |  |  | 17.7 | 17.1 | 17.7 | top |  |
| 25 | Justice Handguards (280938) | 13.5 |  |  | 3.7 | 17.2 | 16.6 | 17.3 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 26 | Godhunter Grips (278390) | 17.2 |  |  |  | 17.2 | 16.6 | 17.2 | top |  |
| 27 | Stonerender Gauntlets (17007) | 16.7 |  |  |  | 16.7 | 15.9 | 16.7 | top |  |
| 28 | Gloves of Flourishing Grace (278407) | 16.5 |  |  |  | 16.5 | 16.1 | 16.5 | top |  |
| 29 | Raider Gloves (272099) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top |  |
| 30 | Timbermaw Brawlers (19049) | 16.4 |  |  |  | 16.4 | 15.8 | 16.4 | top |  |
| 31 | Raider Gauntlets (272096) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 32 | Gordok's Gauntlets (18367) | 15.9 |  |  |  | 15.9 | 15.6 | 16.0 | guide |  |
| 34 | Devilsaur Gauntlets (15063) | 14.1 |  |  | 1.7 | 15.8 | 15.5 | 15.8 | guide |  |
| 44 | Gordok's Handguards (18366) | 13.3 |  |  |  | 13.3 | 13.0 | 13.3 | guide |  |
| 50 | Gauntlets of Valor (16737) | 10.2 |  |  | 2.6 | 12.8 | 12.3 | 12.8 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Justice Gloves (280931) | 11.6 |  |  | 0.9 | 12.6 | 12.1 | 12.6 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 59 | Shadowcraft Gloves (16712) | 10.3 |  |  | 2.1 | 12.4 | 12.1 | 12.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Officer's Gloves (250551) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | guide |  |
| 74 | Lightforge Gauntlets (16724) | 9.1 |  |  | 2.7 | 11.8 | 11.4 | 11.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Soulforge Handguards (226990) | 9.0 |  |  | 2.6 | 11.6 | 11.3 | 11.7 | set partner |  |
| 88 | Heavy Thorium Gauntlets (279264) | 11.2 |  |  |  | 11.2 | 10.7 | 11.2 | guide |  |
| 90 | Gloves of the Dawn (19057) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | guide |  |
| 93 | Beaststalker's Gloves (16676) | 8.9 |  |  | 2.1 | 11.0 | 10.8 | 11.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Blessed Plate Gauntlet (250588) | 6.3 |  |  | 3.9 | 10.3 | 10.0 | 10.3 | set partner |  |
| 120 | Savage Gladiator Grips (11730) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | unvalued: set not in the sim |  |
| 121 | Magister's Gloves (16684) | 7.7 |  |  | 2.5 | 10.2 | 9.9 | 10.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Imperial Plate Gauntlets (250589) | 6.5 |  |  | 3.3 | 9.9 | 9.6 | 9.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 132 | Soulforge Fists (226982) | 7.2 |  |  | 2.6 | 9.8 | 9.5 | 9.8 | set partner |  |
| 146 | Wildheart Gloves (16717) | 4.6 |  |  | 4.7 | 9.2 | 9.0 | 9.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 166 | Devout Gloves (16692) | 5.5 |  |  | 2.5 | 8.1 | 7.8 | 8.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (47 of 2161 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of the Drowned (278424) | 20.4 |  |  |  | 20.4 | 33.2 | 20.5 | top |  |
| 2 | Soulforge Belt (226971) | 14.1 |  |  | 2.6 | 16.7 | 29.8 | 16.8 | top, guide |  |
| 3 | Waistband of Ala'ro (278320) | 15.2 |  |  |  | 15.2 | 28.2 | 15.3 | top |  |
| 4 | Winterhide Cinch (278616) | 28.2 |  |  |  | 28.2 | 26.2 | 28.2 | top, current | yes |
| 5 | Wildkeeper's Cord (278204) | 7.6 |  |  |  | 7.6 | 27.8 | 7.7 | top |  |
| 6 | Warbelt of the Wildlord (279497) | 24.9 |  |  |  | 24.9 | 23.9 | 24.9 | top |  |
| 7 | Rootbound Girdle (278240) | 11.2 |  |  |  | 11.2 | 24.4 | 11.3 | top |  |
| 8 | Shattering Star Girdle (278303) | 17.6 |  |  |  | 17.6 | 24.0 | 17.7 | top |  |
| 9 | Ban'thok Sash (11662) | 10.3 |  |  |  | 10.3 | 23.5 | 10.4 | top |  |
| 10 | Marksman's Girdle (22232) | 9.7 |  |  |  | 9.7 | 23.2 | 9.8 | top, guide |  |
| 11 | Lightforge Belt (16723) | 14.0 |  |  | 2.7 | 16.7 | 23.0 | 16.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Brigam Girdle (13142) | 9.5 |  |  |  | 9.5 | 22.7 | 9.5 | top, guide |  |
| 13 | Belt of the Archmage (18405) | 21.7 |  |  |  | 21.7 | 21.1 | 21.7 | top, guide |  |
| 14 | Clutch of Andros (13956) | 8.1 |  |  |  | 8.1 | 21.4 | 8.2 | top |  |
| 15 | Webwoven Sash (278659) | 7.7 |  |  |  | 7.7 | 21.0 | 7.8 | top |  |
| 16 | Belt of Faded Steps (278416) | 20.0 |  |  |  | 20.0 | 19.5 | 20.1 | top |  |
| 17 | Vindicator's Belt (272404) | 19.4 |  |  |  | 19.4 | 18.5 | 19.5 | top, guide |  |
| 18 | Grovemender's Cinch (278392) | 19.3 |  |  |  | 19.3 | 18.9 | 19.4 | top |  |
| 19 | Defiler's Plate Girdle (20204) | 16.9 |  |  | 2.4 | 19.3 | 18.8 | 19.2 | top |  |
| 20 | Defiler's Lamellar Girdle (20177) | 18.9 |  |  |  | 18.9 | 18.4 | 18.9 | top |  |
| 21 | Girdle of Soothing Winds (278295) | 18.0 |  |  |  | 18.0 | 17.6 | 18.1 | top |  |
| 22 | Moonsplitter Cord (278308) | 17.9 |  |  |  | 17.9 | 17.8 | 17.9 | top |  |
| 23 | Defiler's Chain Girdle (20150) | 15.4 |  |  | 2.4 | 17.8 | 17.4 | 17.8 | top |  |
| 24 | Defiler's Leather Girdle (20190) | 15.3 |  |  | 2.4 | 17.7 | 17.3 | 17.7 | top |  |
| 25 | Bloodmail Belt (14614) | 14.0 |  |  | 3.4 | 17.4 | 16.9 | 17.4 | top |  |
| 26 | Might of the Timbermaw (19044) | 16.4 |  |  |  | 16.4 | 15.8 | 16.4 | top, guide |  |
| 27 | Defiler's Cloth Girdle (20163) | 15.8 |  |  | 0.3 | 16.1 | 15.8 | 16.2 | top |  |
| 28 | Defiler's Lamellar Girdle (20179) | 16.2 |  |  |  | 16.2 | 15.8 | 16.2 | top |  |
| 29 | Defiler's Mail Girdle (20195) | 13.5 |  |  | 2.4 | 15.9 | 15.7 | 15.9 | set partner |  |
| 30 | Blessed Plate Belt (250592) | 11.7 |  |  | 3.9 | 15.6 | 15.1 | 15.6 | set partner |  |
| 32 | Omokk's Girth Restrainer (13959) | 15.3 |  |  |  | 15.3 | 14.9 | 15.3 | guide |  |
| 34 | Warpwood Binding (18393) | 15.0 |  |  |  | 15.0 | 14.8 | 15.0 | guide |  |
| 36 | Den Champion's Binding (287032) | 14.1 |  |  |  | 14.1 | 13.5 | 14.2 | guide |  |
| 40 | Soulforge Cord (226978) | 11.0 |  |  | 2.6 | 13.6 | 13.3 | 13.6 | set partner |  |
| 42 | Cord of Elements (16673) | 10.6 |  |  | 2.7 | 13.3 | 12.8 | 13.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Beaststalker's Belt (16680) | 11.0 |  |  | 2.1 | 13.1 | 12.8 | 13.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Belt of Valor (16736) | 10.2 |  |  | 2.6 | 12.8 | 12.4 | 12.8 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Magister's Belt (16685) | 10.0 |  |  | 2.5 | 12.5 | 12.1 | 12.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Shadowcraft Belt (16713) | 10.3 |  |  | 2.1 | 12.4 | 12.1 | 12.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Soulforge Waistguard (226986) | 9.8 |  |  | 2.6 | 12.4 | 12.0 | 12.4 | set partner |  |
| 65 | Wildheart Belt (16716) | 7.4 |  |  | 4.7 | 12.1 | 11.8 | 12.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Officer's Waistguard (250571) | 11.4 |  |  |  | 11.4 | 11.0 | 11.4 | guide |  |
| 80 | Dreadmist Belt (16702) | 8.7 |  |  | 2.5 | 11.3 | 10.9 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Girdle of the Dawn (19051) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | guide |  |
| 95 | Devout Belt (16696) | 8.2 |  |  | 2.5 | 10.7 | 10.4 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Imperial Plate Belt (12424) | 6.5 |  |  | 3.3 | 9.8 | 9.5 | 9.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 134 | Elemental Plate Girdle of Arcane Resistance (18529, suffix 1316) | 9.1 |  |  |  | 9.1 | 8.6 | 9.1 | guide |  |

## legs (49 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 26.7 |  |  |  | 26.7 | 53.2 | 26.8 | top, guide |  |
| 2 | Undertow Legplates (278932) | 38.4 |  |  |  | 38.4 | 37.2 | 38.4 | top, current | yes |
| 3 | Outrider's Plate Legguards (22651) | 24.8 |  |  |  | 24.8 | 37.7 | 24.8 | top, guide |  |
| 4 | Outrider's Chain Leggings (22673) | 23.4 |  |  |  | 23.4 | 36.8 | 23.4 | top |  |
| 5 | Justice Legguards (280940) | 15.1 |  |  | 3.7 | 18.8 | 36.0 | 18.9 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Wildweave Pants (278389) | 20.6 |  |  |  | 20.6 | 33.4 | 20.7 | top |  |
| 7 | Overgrowth Leggings (279516) | 20.5 |  |  |  | 20.5 | 33.3 | 20.7 | top |  |
| 8 | Pristine Scorpid Leggings (252606) | 33.1 |  |  |  | 33.1 | 32.0 | 33.1 | top, guide |  |
| 9 | Justice Leggings (280927) | 28.1 |  |  | 3.5 | 31.6 | 30.7 | 31.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 10 | Miststalker Leggings (278414) | 31.3 |  |  |  | 31.3 | 30.3 | 31.4 | top |  |
| 11 | Justice Legguards (273916) | 14.1 |  |  |  | 14.1 | 29.9 | 14.2 | top |  |
| 12 | Ironfeather Leggings (252486) | 29.6 |  |  |  | 29.6 | 28.6 | 29.6 | top, guide |  |
| 13 | Greatbear Legguards (278958) | 28.6 |  |  |  | 28.6 | 26.5 | 28.7 | top |  |
| 14 | Blademaster Leggings (12963) | 14.7 |  |  |  | 14.7 | 28.0 | 14.7 | top, guide |  |
| 15 | Outrider's Lizardhide Pants (22741) | 27.5 |  |  |  | 27.5 | 26.4 | 27.5 | top |  |
| 16 | Legguards of Bitter Cold (278611) | 27.2 |  |  |  | 27.2 | 26.3 | 27.2 | top |  |
| 17 | Plaguehound Leggings (18736) | 13.5 |  |  |  | 13.5 | 26.9 | 13.5 | top, guide |  |
| 18 | Mortal King Legguards (278486) | 26.8 |  |  |  | 26.8 | 26.1 | 26.8 | top |  |
| 19 | Cloudkeeper Legplates (14554) | 18.5 | 8.2 |  |  | 26.7 | 26.1 | 26.7 | top, guide |  |
| 20 | Leggings of Ancient Council (278443) | 26.6 |  |  |  | 26.6 | 26.0 | 26.7 | top |  |
| 21 | Justice Leggings (273908) | 26.5 |  |  |  | 26.5 | 25.6 | 26.5 | top |  |
| 22 | Leggings of Borrowed Flesh (278436) | 26.4 |  |  |  | 26.4 | 25.9 | 26.4 | top |  |
| 23 | Nightsaber Leggings (279488) | 12.9 |  |  |  | 12.9 | 26.3 | 13.0 | top |  |
| 24 | Handcrafted Mastersmith Leggings (13498) | 25.9 |  |  |  | 25.9 | 23.8 | 25.9 | top, guide |  |
| 25 | Magister's Leggings (16687) | 9.7 |  |  | 2.5 | 12.2 | 24.1 | 12.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Defias Enforcer's Legguards (276746) | 9.4 |  |  |  | 9.4 | 22.9 | 9.4 | unvalued: set not in the sim |  |
| 27 | Outrider's Mail Leggings (22676) | 22.7 |  |  |  | 22.7 | 22.1 | 22.7 | top |  |
| 28 | Soulforge Legplates (226972) | 20.0 |  |  | 2.6 | 22.6 | 21.7 | 22.6 | top |  |
| 29 | Cabochon-Stitched Leggings (278663) | 22.5 |  |  |  | 22.5 | 21.9 | 22.6 | top |  |
| 31 | Warbear Woolies (15065) | 21.7 |  |  |  | 21.7 | 20.9 | 21.7 | guide |  |
| 33 | Bloodmail Legguards (14612) | 17.6 |  |  | 3.4 | 21.0 | 20.4 | 21.0 | set partner |  |
| 34 | Lightforge Legplates (16728) | 18.0 |  |  | 2.7 | 20.7 | 20.0 | 20.7 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Azerothium Legplates (279265) | 20.1 |  |  |  | 20.1 | 19.4 | 20.1 | guide |  |
| 37 | Devilsaur Leggings (15062) | 18.0 |  |  | 1.7 | 19.8 | 19.3 | 19.8 | guide |  |
| 38 | Justice Legplates (280933) | 18.5 |  |  | 0.9 | 19.4 | 19.0 | 19.5 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 41 | Wildheart Kilt (16719) | 14.5 |  |  | 4.7 | 19.1 | 18.5 | 19.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Legplates of Valor (16732) | 16.5 |  |  | 2.6 | 19.1 | 18.4 | 19.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Beaststalker's Pants (16678) | 16.4 |  |  | 2.1 | 18.5 | 18.1 | 18.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Stormshroud Pants (15057) | 15.6 |  |  | 1.1 | 16.7 | 16.7 | 16.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 83 | Soulforge Legguards (226988) | 12.6 |  |  | 2.6 | 15.2 | 14.7 | 15.2 | set partner |  |
| 94 | Kilt of Elements (16668) | 11.2 |  |  | 2.7 | 13.9 | 13.4 | 14.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Blessed Plate Leggings (250591) | 9.7 |  |  | 3.9 | 13.6 | 13.2 | 13.7 | set partner |  |
| 102 | Savage Gladiator Leggings (11728) | 13.6 |  |  |  | 13.6 | 13.2 | 13.6 | unvalued: set not in the sim |  |
| 117 | Imperial Plate Leggings (12429) | 9.8 |  |  | 3.3 | 13.1 | 12.7 | 13.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 131 | Dreadmist Leggings (16699) | 10.0 |  |  | 2.5 | 12.5 | 12.1 | 12.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Soulforge Leggings (226980) | 9.8 |  |  | 2.6 | 12.4 | 12.0 | 12.4 | set partner |  |
| 142 | Shadowcraft Pants (16709) | 10.0 |  |  | 2.1 | 12.1 | 12.0 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Skirt (16694) | 8.5 |  |  | 2.5 | 11.1 | 10.7 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 233 | Krol'dok Warplate Legplates (287013) | 4.7 |  |  |  | 4.7 | 4.5 | 4.7 | unvalued: set not in the sim |  |

## feet (51 of 2202 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 8.2 |  |  |  | 8.2 | 32.5 | 8.4 | top |  |
| 2 | Bloodmail Boots (14616) | 12.9 |  |  | 3.4 | 16.4 | 29.6 | 16.4 | top, guide |  |
| 3 | Justice Greaves (280926) | 25.1 |  |  | 3.5 | 28.6 | 27.8 | 28.6 | top, current: Justice Battlegear: 3 piece bonus not modelled | yes |
| 4 | Boots of Emerald Lightning (278444) | 15.0 |  |  |  | 15.0 | 28.3 | 15.1 | top |  |
| 5 | Ashleaf Treads (278409) | 10.4 |  |  |  | 10.4 | 24.9 | 10.4 | top |  |
| 6 | Windreaver Greaves (13967) | 10.6 |  |  |  | 10.6 | 24.1 | 10.7 | top, guide |  |
| 7 | Justice Sabatons (280939) | 20.2 |  |  | 3.7 | 23.9 | 22.3 | 24.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 8 | Greaves of Withering Despair (22240) | 9.9 |  |  |  | 9.9 | 23.1 | 9.9 | top, guide |  |
| 9 | Justice Greaves (273911) | 22.8 |  |  |  | 22.8 | 22.2 | 22.9 | top |  |
| 10 | Kayser's Boots of Precision (22231) | 9.5 |  |  |  | 9.5 | 22.8 | 9.6 | top, guide |  |
| 11 | Earthshaker Sabatons (278961) | 22.5 |  |  |  | 22.5 | 20.5 | 22.6 | top |  |
| 12 | Furbolg Berserker's Boots (287033) | 22.0 |  |  |  | 22.0 | 20.0 | 22.0 | top, guide |  |
| 13 | Shriekstep Slippers (278463) | 3.4 |  |  |  | 3.4 | 19.7 | 3.5 | top |  |
| 14 | Soulforge Warboots (226974) | 15.9 |  |  | 2.6 | 18.5 | 17.8 | 18.5 | top, guide |  |
| 15 | Justice Sabatons (273919) | 18.2 |  |  |  | 18.2 | 16.8 | 18.3 | top |  |
| 16 | Phasewalkers (278301) | 18.0 |  |  |  | 18.0 | 17.3 | 18.1 | top |  |
| 17 | Pulsewalker Boots (278919) | 17.5 |  |  |  | 17.5 | 17.3 | 17.5 | top |  |
| 18 | Stillwater Striders (278930) | 17.5 |  |  |  | 17.5 | 17.3 | 17.5 | top |  |
| 19 | Depleted Thorium Sabatons (279263) | 16.7 |  |  |  | 16.7 | 15.9 | 16.7 | top, guide |  |
| 20 | Justice Treads (280932) | 15.1 |  |  | 0.9 | 16.0 | 15.7 | 16.1 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 21 | Grovewalker Treads (278211) | 15.4 |  |  |  | 15.4 | 14.9 | 15.4 | top |  |
| 22 | Foreststalker Treads (278480) | 15.3 |  |  |  | 15.3 | 15.2 | 15.3 | top |  |
| 23 | Shadowcraft Boots (16711) | 8.8 |  |  | 2.1 | 11.0 | 14.9 | 11.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Rootbreaker Boots (278214) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 25 | Defiler's Lamellar Greaves (20181) | 14.6 |  |  |  | 14.6 | 14.1 | 14.6 | top |  |
| 26 | Defiler's Plate Greaves (20208) | 12.2 |  |  | 2.4 | 14.5 | 14.1 | 14.5 | top |  |
| 27 | Justice Treads (273915) | 14.3 |  |  |  | 14.3 | 14.0 | 14.3 | top |  |
| 29 | Death Knight Sabatons (18692) | 14.2 |  |  |  | 14.2 | 13.5 | 14.2 | guide |  |
| 33 | Blessed Plate Boots (250587) | 9.4 |  |  | 3.9 | 13.4 | 12.9 | 13.4 | set partner |  |
| 35 | Hippogryph Hide Boots (260185) | 12.8 |  |  |  | 12.8 | 12.2 | 12.8 | guide |  |
| 46 | Boots of Elements (16670) | 9.3 |  |  | 2.7 | 12.0 | 11.7 | 12.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Beaststalker's Boots (16675) | 9.3 |  |  | 2.1 | 11.4 | 11.2 | 11.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Defiler's Chain Greaves (20154) | 8.8 |  |  | 2.4 | 11.2 | 11.0 | 11.2 | set partner |  |
| 67 | Defiler's Mail Greaves (20199) | 8.8 |  |  | 2.4 | 11.2 | 11.0 | 11.2 | set partner |  |
| 68 | Sapphiron's Scale Boots (13070) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | guide |  |
| 69 | Magister's Boots (16682) | 8.5 |  |  | 2.5 | 11.0 | 10.7 | 11.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Defiler's Leather Boots (20186) | 8.5 |  |  | 2.4 | 10.9 | 10.6 | 10.9 | set partner |  |
| 73 | Savage Gladiator Greaves (11731) | 10.8 |  |  |  | 10.8 | 10.5 | 10.8 | unvalued: set not in the sim |  |
| 82 | Soulforge Sabatons (226991) | 8.0 |  |  | 2.6 | 10.6 | 10.3 | 10.6 | set partner |  |
| 90 | Imperial Plate Boots (12426) | 7.1 |  |  | 3.3 | 10.4 | 10.0 | 10.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 94 | Clutchlord's Stompers (275627) | 10.1 |  |  |  | 10.1 | 9.6 | 10.1 | guide |  |
| 95 | Soulforge Treads (226983) | 7.4 |  |  | 2.6 | 10.0 | 9.7 | 10.1 | set partner |  |
| 109 | Boots of Valor (16734) | 7.2 |  |  | 2.6 | 9.7 | 9.5 | 9.7 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Wildheart Boots (16715) | 4.9 |  |  | 4.7 | 9.5 | 9.3 | 9.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Dreadmist Sandals (16704) | 6.5 |  |  | 2.5 | 9.1 | 8.8 | 9.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Lightforge Boots (16725) | 6.2 |  |  | 2.7 | 8.9 | 8.6 | 8.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Defiler's Cloth Boots (20159) | 8.1 |  |  | 0.3 | 8.4 | 8.1 | 8.4 | set partner |  |
| 144 | Goregasher Stompers (275624) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | guide |  |
| 160 | Devout Sandals (16691) | 5.2 |  |  | 2.5 | 7.7 | 7.5 | 7.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Defias Enforcer's Prowlers (287021) | 6.5 |  |  |  | 6.5 | 6.2 | 6.5 | unvalued: set not in the sim |  |
| 217 | Stormcloth Boots (10039) | 3.7 |  |  |  | 3.7 | 3.5 | 3.7 | unvalued: set not in the sim |  |

## finger (35 of 996 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ring of Violet Diamonds (278921) | 28.9 |  |  |  | 28.9 | 26.7 | 29.0 | top, current | yes |
| 2 | Gloomrunner's Ring (278426) | 7.9 |  |  |  | 7.9 | 28.3 | 8.0 | top |  |
| 3 | Don Julio's Band (19325) | 12.8 |  |  |  | 12.8 | 26.3 | 12.9 | top, current | yes |
| 4 | Band of the Better Half (284716) | 24.8 |  |  |  | 24.8 | 22.5 | 24.8 | top, unvalued: set not in the sim |  |
| 5 | Band of the Bound Wyrm (278395) | 8.4 |  |  |  | 8.4 | 24.5 | 8.5 | top |  |
| 6 | Channeler's Ring (272406) | 10.0 |  |  |  | 10.0 | 23.2 | 10.1 | top, guide |  |
| 7 | Warden's Signet of Ferocity (275981) | 9.4 |  |  |  | 9.4 | 22.7 | 9.5 | top, guide |  |
| 8 | Watcher's Signet of Ferocity (275976) | 8.6 |  |  |  | 8.6 | 21.8 | 8.6 | top |  |
| 9 | Cutthroat's Signet (272408) | 7.3 |  |  |  | 7.3 | 20.8 | 7.4 | top, guide |  |
| 10 | Rune Band of Wizardry (22339) | 7.4 |  |  |  | 7.4 | 20.8 | 7.5 | top, guide |  |
| 11 | Tracker's Signet of Ferocity (275972) | 7.2 |  |  |  | 7.2 | 20.6 | 7.3 | top |  |
| 12 | Initiate's Signet of Ferocity (275968) | 6.3 |  |  |  | 6.3 | 19.7 | 6.4 | top |  |
| 13 | Blackstone Ring (17713) | 6.2 |  |  |  | 6.2 | 19.6 | 6.2 | top, guide |  |
| 14 | Tarnished Elven Ring (18500) | 5.5 |  |  |  | 5.5 | 19.1 | 5.6 | top, guide |  |
| 15 | Ring of Demonic Guile (18314) | 4.9 |  |  |  | 4.9 | 18.4 | 5.0 | top, guide |  |
| 16 | Loop of Lingering Echoes (278433) | 18.1 |  |  |  | 18.1 | 17.6 | 18.1 | top |  |
| 17 | Venomvessel Ring (280015) | 2.2 |  |  |  | 2.2 | 17.2 | 2.3 | top, guide |  |
| 18 | Ring of Last Light (278311) | 15.8 |  |  |  | 15.8 | 15.5 | 15.8 | top |  |
| 19 | Ring of Feral Hunger (279512) | 15.7 |  |  |  | 15.7 | 15.0 | 15.8 | top |  |
| 20 | Warden's Signet of Brilliance (275982) | 15.3 |  |  |  | 15.3 | 15.0 | 15.4 | top |  |
| 21 | Nighthunt Signet (278547) | 15.1 |  |  |  | 15.1 | 14.5 | 15.1 | top |  |
| 22 | Dragonslayer's Signet (18403) | 14.6 |  |  |  | 14.6 | 14.3 | 14.6 | top |  |
| 23 | Signet of the Soulless Rider (284102) | 8.1 |  |  |  | 8.1 | 14.5 | 8.1 | unvalued: set not in the sim |  |
| 24 | Watcher's Signet of Brilliance (275977) | 14.4 |  |  |  | 14.4 | 14.1 | 14.5 | top |  |
| 25 | Warden's Signet of Vigilance (275984) | 13.2 |  |  |  | 13.2 | 11.7 | 13.3 | top |  |
| 26 | Watcher's Signet of Vigilance (275980) | 13.2 |  |  |  | 13.2 | 11.6 | 13.2 | top |  |
| 27 | Tracker's Signet of Vigilance (275975) | 13.1 |  |  |  | 13.1 | 11.6 | 13.1 | top |  |
| 28 | Initiate's Signet of Vigilance (275971) | 13.0 |  |  |  | 13.0 | 11.4 | 13.0 | top |  |
| 29 | Don Mauricio's Band of Domination (22433) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top, guide |  |
| 30 | Tracker's Signet of Brilliance (275973) | 12.3 |  |  |  | 12.3 | 12.1 | 12.3 | top |  |
| 32 | Initiate's Signet of Brilliance (275969) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | top |  |
| 33 | Engraved Band (260219) | 11.1 |  |  |  | 11.1 | 10.8 | 11.1 | top, guide |  |
| 34 | Painweaver Band (13098) | 10.7 |  |  |  | 10.7 | 10.5 | 10.7 | top, guide |  |
| 35 | Legionnaire's Band (19510) | 10.6 |  |  |  | 10.6 | 10.3 | 10.6 | top |  |
| 157 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 115 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 2.1 |  |  |  | 2.1 | 18.4 | 2.1 | top |  |
| 2 | Blackhand's Breadth (13965) | 7.8 | 8.4 |  |  | 16.2 | 16.2 | 16.2 | top, current | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 15.4 |  |  | 15.4 | 15.4 | 15.4 | top, current | yes |
| 4 | Smolderweb's Eye (13213) | 1.7 |  |  |  | 1.7 | 15.3 | 1.8 | top, guide |  |
| 5 | Hand of Justice (11815) | 2.6 | 12.7 |  |  | 15.3 | 15.1 | 15.3 | top, guide |  |
| 6 | Heart of Wyrmthalak (22321) | 0.0 | 14.8 |  |  | 14.8 | 14.8 | 14.8 | top, guide |  |
| 7 | Adaptive Combat Assistant (272437) | 14.0 | 0.5 |  |  | 14.4 | 12.7 | 14.5 | top, guide |  |
| 8 | Rune of the Guard Captain (19120) | 4.2 |  |  |  | 4.2 | 13.6 | 4.2 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 13.5 |  |  | 13.5 | 13.5 | 13.5 | top, guide |  |
| 10 | Barov Peasant Caller (14022) | 0.0 | 10.1 |  |  | 10.1 | 10.1 | 10.1 | top |  |
| 11 | Weakness Analyzer (272438) | 7.6 | 1.8 |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 12 | Cannonball Runner (13382) | 0.9 |  |  |  | 0.9 | 7.7 | 0.9 | top, guide: unmodelled use |  |
| 13 | Behemoth Bones (280065) | 7.3 |  |  |  | 7.3 | 7.0 | 7.3 | top |  |
| 14 | Jewel of the Guard Captain (270225) | 7.3 |  |  |  | 7.3 | 7.1 | 7.3 | top, guide |  |
| 15 | Counterattack Lodestone (18537) | 6.4 |  |  |  | 6.4 | 6.1 | 6.4 | top, guide |  |
| 16 | The Hanging Thread (278939) | 6.4 |  |  |  | 6.4 | 6.1 | 6.4 | top |  |
| 17 | Briarwood Reed (12930) | 6.3 |  |  |  | 6.3 | 6.0 | 6.3 | top |  |
| 18 | Everlook Pathcarver (274759) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | top |  |
| 19 | Lucky Shovelnose Tuft (280060) | 5.7 |  |  |  | 5.7 | 5.4 | 5.7 | top, guide |  |
| 20 | Everlook Delivery Bot (274760) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 21 | Vigilance Charm (18370) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | top, guide |  |
| 22 | Scalding Flamehoof (280074) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | top |  |
| 23 | Bolt's Charged Eyeball (280032) | 0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | top |  |
| 24 | Zarla's Snack Pouch (276744) | 4.6 |  |  |  | 4.6 | 4.4 | 4.7 | top |  |
| 28 | Infernal Lasso (219345) | 3.4 |  |  |  | 3.4 | 3.2 | 3.4 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 36 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 43 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Glimmering Mithril Insignia (10418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 105 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (62 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destiny (647) | 5.1 | 51.9 |  |  | 57.0 | 56.8 | 57.0 | top, top two-hand, current | yes |
| 2 | Worldspine Maul (278427) | 26.7 |  | 21.5 |  | 48.2 | 47.3 | 48.2 | top, top two-hand |  |
| 3 | Strataspike (278614) | 24.8 |  | 22.3 |  | 47.1 | 46.7 | 47.1 | top, top two-hand |  |
| 4 | Blackblade of Shahram (12592) | 0.0 | 24.2 | 15.5 |  | 39.7 | 39.7 | 39.7 | top, top two-hand, guide |  |
| 5 | Blackmaw Chopper (278669) | 19.4 |  | -1.0 |  | 18.4 | 37.1 | 18.5 | top, top two-hand |  |
| 6 | Abysswalker Greathammer (280206) | 14.1 |  | 22.9 |  | 37.0 | 36.3 | 37.0 | top, top two-hand |  |
| 7 | The Blackrock Slicer (13285) | 0.0 | 30.2 | 4.0 |  | 34.1 | 34.1 | 34.1 | top, top two-hand, guide |  |
| 8 | Brain Hacker (1263) | 8.3 | 18.4 | 6.8 |  | 33.5 | 33.5 | 33.5 | top, top two-hand, guide |  |
| 9 | The Unstoppable Force (19323) | 25.4 |  | 7.5 |  | 32.9 | 32.4 | 32.9 | top, top two-hand, guide: unmodelled chance on hit |  |
| 10 | Flameslash Crescent (280056) | 22.7 |  | -10.6 |  | 12.2 | 32.0 | 12.2 | top, top two-hand, guide |  |
| 11 | Blackhand Doomsaw (12583) | 0.0 | 32.4 | -0.6 |  | 31.8 | 31.8 | 31.8 | top, top two-hand, guide |  |
| 12 | Arcanite Champion (12790) | 0.0 | 46.6 | -15.0 |  | 31.6 | 31.6 | 31.6 | top, top two-hand, guide |  |
| 13 | Wyr'raendor, the Rotcleaver (278217) | 14.6 | 8.0 | 6.7 |  | 29.4 | 28.7 | 29.4 | top |  |
| 14 | Temerabor, Greatsword of Reckoning (278478) | 23.3 |  | 5.8 |  | 29.1 | 28.2 | 29.1 | top |  |
| 15 | Forest Defender's Axe (279260) | 21.9 |  | 6.6 |  | 28.5 | 27.5 | 28.5 | top, guide |  |
| 16 | Demonshear (13348) | 0.0 | 17.1 | 7.1 |  | 24.2 | 24.2 | 24.2 | top, guide |  |
| 17 | Taran Icebreaker (2915) | 0.4 | 23.5 | -2.2 |  | 21.7 | 21.7 | 21.7 | top, guide |  |
| 18 | Stormcarver (250617) | 21.5 |  | 0.0 |  | 21.5 | 20.6 | 21.6 | top, guide |  |
| 19 | Arcanite Reaper (12784) | 13.7 |  | 7.4 |  | 21.1 | 20.4 | 21.1 | top, guide |  |
| 20 | Tuskblade Halberd (280059) | 31.3 |  | -10.6 |  | 20.6 | 17.5 | 20.7 | top |  |
| 21 | Hexcalibur (278661) | 20.6 |  | -1.3 |  | 19.2 | 18.3 | 19.2 | top |  |
| 22 | Seeping Willow (12969) | 0.0 | 19.1 | -0.0 |  | 19.1 | 19.1 | 19.1 | top |  |
| 27 | Hammer of the Titans (12796) | 7.7 |  | 7.3 |  | 15.0 | 14.6 | 15.0 | guide: unmodelled chance on hit |  |
| 29 | Legionite Glaive (250619) | 19.4 |  | -22.7 |  | -3.2 | 9.7 | -3.2 | guide |  |
| 39 | Treant's Bane (18538) | 21.0 | 10.3 | -27.2 |  | 4.2 | 3.9 | 4.2 | guide |  |
| 45 | Malown's Slam (13393) | 0.0 |  | 1.8 |  | 1.8 | 1.8 | 1.8 | guide: unmodelled chance on hit |  |
| 64 | Bonecrusher (18420) | 21.2 |  | -33.4 |  | -12.2 | -12.8 | -12.2 | guide |  |
| 72 | Dark Iron Pulverizer (11608) | 0.0 |  | -18.1 |  | -18.1 | -18.1 | -18.1 | unvalued: unmodelled chance on hit |  |
| 76 | Stoneslayer (9418) | 0.0 |  | -22.9 |  | -22.9 | -22.9 | -22.9 | guide: unmodelled chance on hit |  |
| 89 | Darkspear (12802) | 0.0 |  | -29.3 |  | -29.3 | -29.3 | -29.3 | unvalued: unmodelled chance on hit |  |
| 95 | Blight (7959) | 0.0 |  | -30.4 |  | -30.4 | -30.4 | -30.4 | unvalued: unmodelled chance on hit |  |
| 98 | Blade of Hanna (2801) | 0.0 | 20.8 | -51.7 |  | -30.9 | -30.9 | -30.9 | guide |  |
| 105 | Manual Crowd Pummeler (9449) | 10.1 | 80.2 | -125.8 |  | -35.5 | -35.9 | -35.5 | guide |  |
| 107 | Princess Theradras' Scepter (17766) | 0.0 |  | -36.4 |  | -36.4 | -36.4 | -36.4 | unvalued: unmodelled chance on hit |  |
| 113 | Truesilver Champion (7960) | 0.0 |  | -40.7 |  | -40.7 | -40.7 | -40.7 | unvalued: unmodelled chance on hit |  |
| 114 | The Judge's Gavel (12528) | 0.0 |  | -40.7 |  | -40.7 | -40.7 | -40.7 | unvalued: unmodelled chance on hit |  |
| 127 | Bleakwood Hew (12769) | 5.8 |  | -59.7 |  | -53.9 | -54.1 | -53.9 | unvalued: unmodelled chance on hit |  |
| 129 | Smoldering Claw (12243) | 0.0 |  | -56.6 |  | -56.6 | -56.6 | -56.6 | unvalued: unmodelled chance on hit |  |
| 131 | Dark Iron Sunderer (11607) | 0.0 |  | -60.1 |  | -60.1 | -60.1 | -60.1 | unvalued: unmodelled chance on hit |  |
| 132 | Sprinter's Sword (18410) | 0.0 |  | -61.2 |  | -61.2 | -61.2 | -61.2 | unvalued: unmodelled chance on hit |  |
| 138 | Ironfoe (11684) | 0.0 | 62.2 | -149.1 |  | -86.9 | -86.9 | -86.9 | top one-hand |  |
| 139 | Thrash Blade (17705) | 0.0 | 49.9 | -153.7 |  | -103.8 | -103.8 | -103.8 | top one-hand |  |
| 140 | Teebu's Blazing Longsword (1728) | 0.0 | 8.3 | -121.6 |  | -113.3 | -113.3 | -113.3 | top one-hand |  |
| 141 | Deathbringer (17068) | 0.0 | 7.6 | -121.6 |  | -114.0 | -114.0 | -114.0 | top one-hand |  |
| 142 | Deepscar Knucklebreaker (278555) | 8.2 |  | -125.5 |  | -117.4 | -117.6 | -117.4 | top one-hand |  |
| 143 | Dreadmire Hatchet (278227) | 6.1 |  | -125.3 |  | -119.3 | -119.5 | -119.3 | top one-hand |  |
| 144 | Vis'kag the Bloodletter (17075) | 0.0 | 9.0 | -130.6 |  | -121.6 | -121.6 | -121.6 | top one-hand |  |
| 145 | Ironwood Blade (279259) | 6.2 |  | -141.5 |  | -135.3 | -121.9 | -135.2 | top one-hand |  |
| 146 | Greenhammer (279261) | 5.1 |  | -142.0 |  | -136.8 | -123.3 | -136.8 | top one-hand |  |
| 147 | Axe of the Deep Woods (811) | 0.0 | 14.1 | -138.3 |  | -124.2 | -124.2 | -124.2 | top one-hand |  |
| 148 | Eventide Blade (278221) | 47.7 |  | -174.0 |  | -126.3 | -128.0 | -126.2 | top one-hand |  |
| 149 | Dal'Rend's Sacred Charge (12940) | 9.9 |  | -136.6 |  | -126.8 | -126.9 | -126.8 | top one-hand |  |
| 162 | Blade of Senseless Slaughter (284101) | 7.3 |  | -141.6 |  | -134.3 | -134.6 | -134.3 | unvalued: set not in the sim |  |
| 173 | Demonfork (12621) | 0.0 |  | -141.0 |  | -141.0 | -141.0 | -141.0 | unvalued: unmodelled chance on hit |  |
| 214 | Hammer of the Fallen Thane (227935) | 32.0 |  | -185.5 |  | -153.5 | -154.9 | -153.4 | unvalued: unmodelled chance on hit |  |
| 228 | Serenity (12781) | 0.0 |  | -156.8 |  | -156.8 | -156.8 | -156.8 | unvalued: unmodelled chance on hit |  |
| 268 | Silent Fang (13953) | 0.0 |  | -170.8 |  | -170.8 | -170.8 | -170.8 | unvalued: unmodelled chance on hit |  |
| 285 | Fist of the Damned (10804) | 0.0 |  | -178.7 |  | -178.7 | -178.7 | -178.7 | unvalued: unmodelled chance on hit |  |
| 288 | Fist of Stone (17733) | 0.3 |  | -181.8 |  | -181.4 | -181.5 | -181.4 | unvalued: unmodelled chance on hit |  |
| 290 | Fist of Stone (17943) | 0.0 |  | -181.8 |  | -181.8 | -181.8 | -181.8 | unvalued: unmodelled chance on hit |  |
| 293 | Jang'thraze the Protector (9380) | 0.0 |  | -183.7 |  | -183.7 | -183.7 | -183.7 | unvalued: unmodelled use, chance on hit |  |
| 294 | Jang'thraze the Protector (11086) | 0.0 |  | -183.7 |  | -183.7 | -183.7 | -183.7 | unvalued: unmodelled use, chance on hit |  |

## offhand (26 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 6.4 |  |  |  | 6.4 | 19.8 | 6.5 | top, top shield |  |
| 2 | Crystalline Rampart (278658) | 12.4 |  |  |  | 12.4 | 18.7 | 12.5 | top, top shield |  |
| 3 | Scepter of Interminable Focus (22329) | 11.2 |  |  |  | 11.2 | 17.9 | 11.3 | top, top held |  |
| 4 | Skull of Burning Shadows (13524) | 1.7 |  |  |  | 1.7 | 15.3 | 1.8 | top, top held |  |
| 5 | Cloud Stone (17737) | 3.9 |  |  |  | 3.9 | 14.7 | 4.0 | top, top held |  |
| 6 | Ancient Cornerstone Grimoire (17067) | 13.1 |  |  |  | 13.1 | 12.6 | 13.2 | top, top held, unvalued: unmodelled use |  |
| 7 | Obsidian Bauble (18316) | 13.1 |  |  |  | 13.1 | 12.7 | 13.1 | top, top held |  |
| 8 | Blackskull Shield (1169) | 12.8 |  |  |  | 12.8 | 11.3 | 12.9 | top, top shield |  |
| 9 | Therazane's Touch (19315) | 12.2 |  |  |  | 12.2 | 11.7 | 12.3 | top, top held |  |
| 10 | Evergreen Shield (279262) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | top, top shield |  |
| 11 | Tome of the Lost (22253) | 10.1 |  |  |  | 10.1 | 9.6 | 10.1 | top, top held |  |
| 12 | Tome of Knowledge (13385) | 10.0 |  |  |  | 10.0 | 9.6 | 10.0 | top, top held |  |
| 13 | Triumphant Shield of the Tiger (15687, suffix 699) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top, top shield |  |
| 14 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top, top held |  |
| 15 | Master's Rod of the Tiger (15942, suffix 699) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top, top held |  |
| 16 | Eternal Rod of the Tiger (15989, suffix 699) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top, top held |  |
| 17 | Rhombeard Protector (13205) | 9.5 |  |  |  | 9.5 | 9.1 | 9.6 | top, top shield |  |
| 18 | Mercurial Guard of the Tiger (10158, suffix 698) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, top shield |  |
| 19 | Masterwork Shield of the Tiger (10271, suffix 698) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, top shield |  |
| 20 | Hyperion Shield of the Tiger (10367, suffix 698) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, top shield |  |
| 21 | Exalted Shield of the Tiger (14982, suffix 698) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, top shield |  |
| 22 | Dreadguard's Protector (18756) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top, top shield |  |
| 23 | Despair's End (278405) | 9.2 |  |  |  | 9.2 | 8.8 | 9.3 | top, top held |  |
| 79 | Book of the Dead (13353) | 5.7 |  |  |  | 5.7 | 5.4 | 5.7 | unvalued: unmodelled use |  |
| 137 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 158 | Lapidis Tankard of Tidesippe (4696) | -4.1 |  |  |  | -4.1 | -4.1 | -4.1 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 2 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, guide |  |
| 6 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, current | yes |
| 8 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Libram of the Wild Sky (278278) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Steadfast Libram (279247) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |

