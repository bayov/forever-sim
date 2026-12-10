# Shortlist: ret

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `e200c8f9451a1a19f9b9`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit).

Final set: hit 8.1% (above 8% hit).

Weights per point (the six largest):

- current: Expertise 10.9344, Crit 7.4176, Hit 1.6232, Strength 0.4827, SpellPower 0.4119, SpellDamage 0.4119
- below 8% hit: Hit 14.5691, Expertise 10.8605, Crit 7.2503, Strength 0.4591, SpellPower 0.3945, SpellDamage 0.3945
- above 8% hit: Expertise 10.9196, Crit 7.4315, Hit 1.8164, Strength 0.4827, SpellPower 0.4131, SpellDamage 0.4131

## head (46 of 2529 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lionheart Helm (12640) | 26.8 |  |  |  | 26.8 | 51.9 | 27.2 | top, current | yes |
| 2 | Stalwart Helm (250599) | 24.7 |  |  |  | 24.7 | 49.6 | 25.1 | top, guide |  |
| 3 | Mask of the Unforgiven (13404) | 11.1 |  |  |  | 11.1 | 36.8 | 11.5 | top, guide |  |
| 4 | Scarlet Executioner's Guise (284086) | 14.0 |  |  |  | 14.0 | 32.9 | 14.3 | top, guide |  |
| 5 | Blue Dragonscale Helm (252604) | 17.7 |  |  |  | 17.7 | 30.0 | 18.0 | top, guide |  |
| 6 | Helm of the Murkwatch (278417) | 17.3 |  |  |  | 17.3 | 29.6 | 17.5 | top |  |
| 7 | Soulforge Greathelm (226976) | 26.9 |  |  | 2.5 | 29.4 | 28.3 | 29.4 | top, guide |  |
| 8 | Judgement Crown (16955) | 29.4 |  |  |  | 29.4 | 28.1 | 29.4 | top, unvalued: Judgement Armor: 3 piece bonus not modelled |  |
| 9 | Helm of the Executioner (22411) | 10.4 |  |  |  | 10.4 | 29.4 | 10.7 | top, guide |  |
| 10 | Greathelm of the Colossus (278258) | 17.1 |  |  |  | 17.1 | 29.3 | 17.3 | top |  |
| 11 | Grovekeeper Cowl (280998) | 16.2 |  |  |  | 16.2 | 28.5 | 16.4 | top, unvalued: set not in the sim |  |
| 12 | Justice Crown (280930) | 24.9 |  |  | 3.5 | 28.4 | 27.3 | 28.5 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 13 | Mask of Festering Madness (278237) | 13.1 |  |  |  | 13.1 | 28.2 | 13.3 | top |  |
| 14 | Black Dragonscale Helm (252605) | 27.8 |  |  |  | 27.8 | 26.8 | 27.8 | top, guide |  |
| 15 | Spellweaver's Turban (22267) | 15.2 |  |  |  | 15.2 | 27.6 | 15.4 | top, guide |  |
| 16 | Helm of the Empty Vessel (278432) | 26.5 |  |  |  | 26.5 | 25.4 | 26.6 | top |  |
| 17 | Helm of the Unbreakable (278315) | 26.0 |  |  |  | 26.0 | 25.4 | 26.0 | top |  |
| 18 | Eye of Rend (12587) | 19.7 |  |  |  | 19.7 | 25.6 | 19.8 | top, guide |  |
| 19 | Tempestwing Circlet (278280) | 24.2 |  |  |  | 24.2 | 23.4 | 24.2 | top |  |
| 20 | Moon Guard Warhelm (278524) | 23.4 |  |  |  | 23.4 | 22.6 | 23.4 | top |  |
| 21 | Grovekeeper Antlers (280992) | 22.3 |  |  |  | 22.3 | 21.3 | 22.3 | top, unvalued: set not in the sim |  |
| 24 | Hood of Twisted Renewal (278247) | 21.6 |  |  |  | 21.6 | 21.0 | 21.7 | top |  |
| 25 | Roostkeeper's Visage (278273) | 20.9 |  |  |  | 20.9 | 20.3 | 20.9 | top |  |
| 27 | Soulforge Crown (226981) | 17.9 |  |  | 2.5 | 20.4 | 19.8 | 20.5 | top |  |
| 28 | Outlaw's Collar (279253) | 20.2 |  |  |  | 20.2 | 19.6 | 20.2 | top, guide |  |
| 30 | Crown of the Hollow Queen (278615) | 18.9 |  |  |  | 18.9 | 18.1 | 19.0 | top |  |
| 31 | Blessed Plate Helm (250593) | 15.0 |  |  | 3.8 | 18.8 | 18.1 | 18.8 | top |  |
| 32 | Justice Greathelm (280937) | 15.5 |  |  | 3.2 | 18.7 | 18.1 | 18.8 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 33 | Coif of Elements (16667) | 16.1 |  |  | 2.6 | 18.7 | 18.0 | 18.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Defias Enforcer's Mask (287019) | 17.6 |  |  |  | 17.6 | 17.2 | 17.6 | unvalued: set not in the sim |  |
| 41 | Magister's Crown (16686) | 14.5 |  |  | 2.5 | 17.0 | 16.4 | 17.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Lightforge Helm (16727) | 14.3 |  |  | 2.5 | 16.7 | 16.1 | 16.8 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Wildheart Cowl (16720) | 11.7 |  |  | 4.5 | 16.2 | 15.7 | 16.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Dreadmist Mask (16698) | 13.7 |  |  | 2.5 | 16.1 | 15.5 | 16.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Soulforge Faceguard (226989) | 12.2 |  |  | 2.5 | 14.7 | 14.1 | 14.7 | set partner |  |
| 79 | Beaststalker's Cap (16677) | 12.5 |  |  | 2.0 | 14.5 | 14.1 | 14.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Helm of Valor (16731) | 11.6 |  |  | 2.4 | 14.0 | 13.5 | 14.0 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Devout Crown (16693) | 11.0 |  |  | 2.5 | 13.5 | 13.0 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Justice Headpiece (280936) | 12.5 |  |  | 0.9 | 13.4 | 12.9 | 13.4 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 102 | Shadowcraft Cap (16707) | 11.2 |  |  | 2.0 | 13.2 | 12.8 | 13.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Imperial Plate Helm (12427) | 9.2 |  |  | 3.1 | 12.4 | 11.9 | 12.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 155 | Grovekeeper Headdress (280986) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | unvalued: set not in the sim |  |
| 156 | Savage Gladiator Helm (11729) | 9.3 |  |  |  | 9.3 | 8.9 | 9.3 | unvalued: set not in the sim |  |
| 182 | Enchanted Thorium Helm (12620) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | guide |  |
| 227 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 228 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (31 of 618 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 12.0 |  |  |  | 12.0 | 24.7 | 12.2 | top |  |
| 2 | Star of Mystaria (12103) | 4.6 |  |  |  | 4.6 | 21.3 | 4.8 | top, guide |  |
| 3 | Nacreous Shell Necklace (22403) | 8.1 |  |  |  | 8.1 | 20.8 | 8.3 | top, guide |  |
| 4 | Gorget of Remorse (278475) | 14.4 |  |  |  | 14.4 | 20.4 | 14.5 | top |  |
| 5 | Skywarden Pendant (278298) | 7.0 |  |  |  | 7.0 | 19.7 | 7.1 | top |  |
| 6 | Beads of Ogre Might (22150) | 6.7 |  |  |  | 6.7 | 19.4 | 6.9 | top, guide |  |
| 7 | Horn of Ve'han (275736) | 2.4 |  |  |  | 2.4 | 19.2 | 2.7 | top, guide |  |
| 8 | Pendant of Celerity (22340) | 5.5 |  |  |  | 5.5 | 18.3 | 5.7 | top |  |
| 9 | Sentimental Locket (276740) | 5.0 |  |  |  | 5.0 | 17.8 | 5.2 | top, guide |  |
| 10 | Great Bear's Mark (278323) | 17.2 |  |  |  | 17.2 | 16.8 | 17.2 | top | yes |
| 11 | Everstaring Abomination Eye (284097) | 2.0 |  |  |  | 2.0 | 15.0 | 2.2 | top |  |
| 12 | Seed of Unreason (278271) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 13 | Riptide Pendant (278933) | 14.0 |  |  |  | 14.0 | 13.5 | 14.0 | top |  |
| 14 | Mark of Fordring (15411) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top, current |  |
| 15 | Amulet of the Darkmoon (19491) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | top, guide |  |
| 16 | Shockseed Amulet (278546) | 11.5 |  |  |  | 11.5 | 11.2 | 11.5 | top |  |
| 17 | Lady Maye's Pendant (14558) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | top, guide |  |
| 18 | Whisperchain Amulet (278453) | 10.6 |  |  |  | 10.6 | 10.3 | 10.6 | top |  |
| 19 | Tempest Talisman (18317) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | top, guide |  |
| 20 | Emberfury Talisman (12929) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top, guide |  |
| 21 | Beads of Ogre Mojo (22149) | 9.4 |  |  |  | 9.4 | 9.0 | 9.5 | top |  |
| 22 | Orb of the Darkmoon (19426) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 23 | Prismatic Pendant of the Tiger (12048, suffix 698) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top |  |
| 24 | Demon Worshipper's Necklace (287035) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 25 | Vermilion Necklace of the Tiger (12027, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 26 | Granite Necklace of the Tiger (12036, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 27 | Archlight Talisman (15856) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 28 | Jungle Necklace of the Tiger (12046, suffix 695) | 8.3 |  |  |  | 8.3 | 7.9 | 8.3 | top |  |
| 92 | Lei of Lilies (1315) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 93 | Drakefire Amulet (16309) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |
| 96 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | guide |  |

## shoulder (51 of 2197 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Spaulders (280929) | 18.1 |  |  | 3.5 | 21.6 | 33.8 | 21.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Pauldrons of the Hollow God (278431) | 14.6 |  |  |  | 14.6 | 33.5 | 14.9 | top |  |
| 3 | Auroral Epaulets (278607) | 19.1 |  |  |  | 19.1 | 31.3 | 19.3 | top | yes |
| 4 | Thundercrest Pauldrons (278297) | 17.6 |  |  |  | 17.6 | 29.8 | 17.8 | top |  |
| 5 | Dreamless Sky Epaulets (278441) | 16.1 |  |  |  | 16.1 | 28.4 | 16.3 | top |  |
| 6 | Justice Spaulders (273910) | 16.7 |  |  |  | 16.7 | 27.7 | 16.9 | top |  |
| 7 | Truestrike Shoulders (12927) | 7.6 |  |  |  | 7.6 | 26.7 | 7.9 | top, guide |  |
| 8 | Soulforge Spaulders (226969) | 22.9 |  |  | 2.5 | 25.4 | 24.8 | 25.4 | top, current |  |
| 9 | Lightforge Spaulders (16729) | 11.4 |  |  | 2.5 | 13.9 | 25.1 | 14.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Spaulders of the King's Hunt (278410) | 12.1 |  |  |  | 12.1 | 24.6 | 12.3 | top |  |
| 11 | Wyrmhide Spaulders (12082) | 4.8 |  |  |  | 4.8 | 24.1 | 5.1 | top, guide |  |
| 12 | Hermit's Pauldron (275737) | 7.3 |  |  |  | 7.3 | 23.9 | 7.6 | top, guide |  |
| 13 | Twin Fang Mantle (278660) | 18.0 |  |  |  | 18.0 | 23.8 | 18.2 | top |  |
| 14 | Pauldrons of Zin-Azshari (278526) | 22.2 |  |  |  | 22.2 | 21.1 | 22.2 | top |  |
| 15 | Spaulders of Lost Paths (278421) | 9.1 |  |  |  | 9.1 | 21.8 | 9.3 | top |  |
| 16 | Soulstealer Mantle (13374) | 8.7 |  |  |  | 8.7 | 21.4 | 8.9 | top, guide |  |
| 17 | Death's Clutch (14503) | 13.2 |  |  |  | 13.2 | 20.4 | 13.3 | top, guide |  |
| 18 | Savage Gladiator Shoulders (277117) | 7.4 |  |  |  | 7.4 | 20.1 | 7.6 | top, guide: set not in the sim |  |
| 19 | Defiler's Lamellar Spaulders (20184) | 18.9 |  |  |  | 18.9 | 18.1 | 19.0 | top, guide |  |
| 20 | Mantle of the Timbermaw (19050) | 18.6 |  |  |  | 18.6 | 18.0 | 18.7 | top, guide |  |
| 21 | Darkspear Pauldrons (272105) | 18.2 |  |  |  | 18.2 | 17.7 | 18.2 | top |  |
| 22 | Darkspear Epaulets (272106) | 18.2 |  |  |  | 18.2 | 17.7 | 18.2 | top |  |
| 23 | Defiler's Plate Spaulders (20212) | 15.9 |  |  | 2.3 | 18.2 | 17.5 | 18.2 | top |  |
| 24 | Defiler's Mail Pauldrons (20203) | 15.2 |  |  | 2.3 | 17.6 | 16.9 | 17.6 | top |  |
| 25 | Skyhowl Spaulder (278959) | 17.4 |  |  |  | 17.4 | 16.7 | 17.5 | top |  |
| 26 | Ironfeather Shoulders (15067) | 12.6 |  |  | 4.1 | 16.7 | 16.2 | 16.8 | top |  |
| 27 | Spaulders of Containment (287022) | 16.2 |  |  |  | 16.2 | 15.9 | 16.2 | top, guide |  |
| 28 | Defiler's Chain Pauldrons (20158) | 13.8 |  |  | 2.3 | 16.1 | 15.6 | 16.1 | top |  |
| 29 | Spritewing Mantle (278263) | 16.0 |  |  |  | 16.0 | 15.5 | 16.1 | top |  |
| 30 | Grovekeeper Mantle (280993) | 16.0 |  |  |  | 16.0 | 15.3 | 16.0 | top, unvalued: set not in the sim |  |
| 31 | Defiler's Leather Shoulders (20194) | 13.5 |  |  | 2.3 | 15.9 | 15.3 | 15.9 | set partner |  |
| 35 | Justice Epaulets (280935) | 14.3 |  |  | 0.9 | 15.3 | 14.8 | 15.3 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 43 | Wildheart Spaulders (16718) | 9.0 |  |  | 4.5 | 13.5 | 13.1 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Shadowcraft Spaulders (16708) | 9.1 |  |  | 2.0 | 11.1 | 13.4 | 11.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Justice Pauldrons (280942) | 10.0 |  |  | 3.2 | 13.2 | 12.8 | 13.3 | unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 48 | Magister's Mantle (16689) | 10.6 |  |  | 2.5 | 13.1 | 12.6 | 13.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Blessed Plate Pauldrons (250586) | 8.8 |  |  | 3.8 | 12.6 | 12.2 | 12.6 | set partner |  |
| 52 | Grovekeeper Shoulderpads (280999) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | unvalued: set not in the sim |  |
| 55 | Dreadmist Mantle (16701) | 9.8 |  |  | 2.5 | 12.3 | 11.9 | 12.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Spaulders of Valor (16733) | 9.3 |  |  | 2.4 | 11.7 | 11.3 | 11.7 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Defiler's Epaulets (20176) | 11.0 |  |  | 0.3 | 11.3 | 10.8 | 11.3 | set partner |  |
| 84 | Devout Mantle (16695) | 8.5 |  |  | 2.5 | 11.0 | 10.6 | 11.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Grovekeeper Spaulders (280987) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | unvalued: set not in the sim |  |
| 91 | Soulforge Pauldrons (226987) | 8.1 |  |  | 2.5 | 10.6 | 10.3 | 10.6 | set partner |  |
| 92 | Pauldrons of Elements (16669) | 8.0 |  |  | 2.6 | 10.6 | 10.2 | 10.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Soulforge Epaulets (226979) | 7.5 |  |  | 2.5 | 9.9 | 9.6 | 9.9 | set partner |  |
| 114 | Defias Enforcer's Shoulderpads (276741) | 9.7 |  |  |  | 9.7 | 9.4 | 9.8 | unvalued: set not in the sim |  |
| 131 | Imperial Plate Shoulders (12428) | 6.1 |  |  | 3.1 | 9.3 | 9.0 | 9.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 137 | Beaststalker's Mantle (16679) | 7.0 |  |  | 2.0 | 9.0 | 8.8 | 9.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Stormshroud Shoulders (15058) | 7.8 |  |  | 1.0 | 8.8 | 8.6 | 8.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 227 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 1458 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 12.7 |  |  |  | 12.7 | 26.5 | 13.0 | top | yes |
| 2 | Cloak of the Unerring (278412) | 11.9 |  |  |  | 11.9 | 24.4 | 12.1 | top |  |
| 3 | Arcanoweave Cloak (272411) | 10.8 |  |  |  | 10.8 | 23.3 | 11.0 | top, current |  |
| 4 | Eskhandar's Pelt (18204) | 9.5 |  |  |  | 9.5 | 22.3 | 9.7 | top |  |
| 5 | Howler's Furs (272414) | 7.5 |  |  |  | 7.5 | 20.2 | 7.7 | top, guide |  |
| 6 | Decayer's Drape (278270) | 2.9 |  |  |  | 2.9 | 15.8 | 3.1 | top |  |
| 7 | Stalwart Cloak (272415) | 2.1 |  |  |  | 2.1 | 15.0 | 2.3 | top, guide |  |
| 8 | Cloak of Flames (3475) | 1.6 |  |  |  | 1.6 | 14.6 | 1.8 | top |  |
| 9 | Omenfur Pelt (278962) | 8.3 |  |  |  | 8.3 | 14.5 | 8.4 | top |  |
| 10 | Sapphiron Drape (17078) | 14.1 |  |  |  | 14.1 | 13.6 | 14.2 | top |  |
| 11 | Shroud of Bygone Thrones (278514) | 13.5 |  |  |  | 13.5 | 12.9 | 13.5 | top |  |
| 12 | Windserpent Scaled Cloak (284866) | 4.7 |  |  |  | 4.7 | 11.0 | 4.8 | top, guide |  |
| 13 | Drape of the Black Thorn (278215) | 10.8 |  |  |  | 10.8 | 10.5 | 10.8 | top |  |
| 14 | Heliotrope Cloak (18496) | 10.6 |  |  |  | 10.6 | 10.3 | 10.7 | top, guide |  |
| 15 | Phantom Commander Cloak (278259) | 10.5 |  |  |  | 10.5 | 10.1 | 10.5 | top |  |
| 16 | Cape of the Black Baron (13340) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | top, guide |  |
| 17 | Tattered Kirin Tor Cloak (286994) | 3.4 |  |  |  | 3.4 | 9.8 | 3.5 | top, guide |  |
| 18 | Hide of the Wild (18510) | 9.2 |  |  |  | 9.2 | 8.8 | 9.3 | top |  |
| 19 | Deathguard's Cloak (20068) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | top, guide |  |
| 20 | Regal Direhorn Drape (280045) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top, guide |  |
| 21 | Pale Moon Cloak (18734) | 5.2 |  |  |  | 5.2 | 8.9 | 5.3 | top, guide |  |
| 22 | Master's Cloak of the Tiger (10249, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 23 | Adventurer's Cape of the Tiger (10258, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 24 | Masterwork Cape of the Tiger (10267, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 25 | Supreme Cape of the Tiger (15437, suffix 696) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | top |  |
| 26 | Fel Cape (279269) | 8.5 |  |  |  | 8.5 | 8.3 | 8.5 | top, guide |  |
| 27 | Shroud of Domination (22337) | 8.5 |  |  |  | 8.5 | 8.0 | 8.5 | top, guide |  |
| 28 | Shroud of the Exile (15421) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | top |  |
| 49 | Chromatic Cloak (18509) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | guide |  |
| 65 | Shifting Cloak (18511) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | guide |  |
| 74 | Horseman's Unyielding Shroud (284100) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | unvalued: set not in the sim |  |
| 76 | Dark Phantom Cape (13122) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | guide |  |

## chest (50 of 3258 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 16.9 |  |  |  | 16.9 | 42.3 | 17.3 | top |  |
| 2 | Justice Breastplate (280928) | 36.2 |  |  | 3.5 | 39.7 | 38.7 | 39.7 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled | yes |
| 3 | Dawn Armor (252483) | 23.3 |  |  |  | 23.3 | 35.6 | 23.5 | top, guide |  |
| 4 | Robes of Dark Summons (280057) | 12.0 |  |  |  | 12.0 | 34.9 | 12.4 | top, guide |  |
| 5 | Breastplate of Bloodthirst (12757) | 21.6 |  |  |  | 21.6 | 33.8 | 21.8 | top |  |
| 6 | Chain of the Dark Elder (278314) | 33.7 |  |  |  | 33.7 | 32.2 | 33.7 | top |  |
| 7 | Convergence Plate (278500) | 31.1 |  |  |  | 31.1 | 29.8 | 31.2 | top |  |
| 8 | Soulforge Breastplate (226973) | 28.6 |  |  | 2.5 | 31.0 | 29.9 | 31.1 | top, guide |  |
| 9 | Wildfang Chainmail (278544) | 18.2 |  |  |  | 18.2 | 30.5 | 18.4 | top |  |
| 10 | Grovekeeper Vest (281000) | 15.5 |  |  |  | 15.5 | 30.4 | 15.7 | top, unvalued: set not in the sim |  |
| 11 | Timbermaw Tunic (252484) | 30.3 |  |  |  | 30.3 | 29.1 | 30.3 | top, current |  |
| 12 | Furbolg Rib Protector (280084) | 10.6 |  |  |  | 10.6 | 29.8 | 10.9 | top, guide |  |
| 13 | Warplate of Burden (278452) | 29.6 |  |  |  | 29.6 | 28.5 | 29.6 | top |  |
| 14 | Soulforge Chestguards (226992) | 25.6 |  |  | 2.5 | 28.1 | 27.5 | 28.1 | top |  |
| 15 | Tunic of the Restless (278449) | 13.9 |  |  |  | 13.9 | 26.4 | 14.1 | top |  |
| 16 | Vest of the Lightless Sky (278509) | 26.2 |  |  |  | 26.2 | 25.2 | 26.2 | top |  |
| 17 | Starshaper Vestments (278307) | 25.5 |  |  |  | 25.5 | 24.5 | 25.6 | top |  |
| 18 | Onyxia Scale Breastplate (15141) | 25.4 |  |  |  | 25.4 | 24.5 | 25.5 | top |  |
| 19 | Savage Gladiator Chain (11726) | 24.8 |  |  |  | 24.8 | 24.0 | 24.8 | top, guide: set not in the sim |  |
| 20 | Shadowcraft Tunic (16721) | 11.7 |  |  | 2.0 | 13.7 | 23.7 | 13.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dynastic Breastplate (279486) | 23.6 |  |  |  | 23.6 | 22.7 | 23.6 | top |  |
| 22 | Cuirass of the Broken Oath (278275) | 23.4 |  |  |  | 23.4 | 22.6 | 23.4 | top |  |
| 23 | Breastplate of the Drowned Moon (278931) | 23.0 |  |  |  | 23.0 | 22.1 | 23.0 | top |  |
| 24 | Burnished Pridescales (280073) | 9.8 |  |  |  | 9.8 | 22.4 | 10.0 | guide |  |
| 25 | Grovekeeper Leathers (280994) | 22.1 |  |  |  | 22.1 | 21.1 | 22.1 | top, unvalued: set not in the sim |  |
| 26 | Ogre Forged Hauberk (18530) | 22.0 |  |  |  | 22.0 | 21.2 | 22.0 | top, guide |  |
| 28 | Tombstone Breastplate (13944) | 21.0 |  |  |  | 21.0 | 20.4 | 21.0 | top, guide |  |
| 29 | Justice Tunic (280934) | 19.8 |  |  | 0.9 | 20.7 | 20.0 | 20.7 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 30 | Scales of the Devourer (282027) | 19.8 |  |  |  | 19.8 | 19.0 | 19.8 | guide |  |
| 31 | Vest of Elements (16666) | 16.6 |  |  | 2.6 | 19.2 | 18.5 | 19.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Blessed Plate Chest (250594) | 15.3 |  |  | 3.8 | 19.0 | 18.3 | 19.1 | set partner |  |
| 34 | Beaststalker's Tunic (16674) | 16.7 |  |  | 2.0 | 18.7 | 18.0 | 18.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Lightforge Breastplate (16726) | 15.8 |  |  | 2.5 | 18.3 | 17.6 | 18.3 | guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Plate of the Shaman King (13168) | 18.2 |  |  |  | 18.2 | 17.4 | 18.2 | guide |  |
| 46 | Magister's Robes (16688) | 14.3 |  |  | 2.5 | 16.7 | 16.1 | 16.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Ironfeather Breastplate (15066) | 12.5 |  |  | 4.1 | 16.6 | 16.1 | 16.7 | set partner |  |
| 58 | Justice Chestguard (280941) | 13.2 |  |  | 3.2 | 16.4 | 15.8 | 16.4 | unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 64 | Stormshroud Armor (15056) | 14.8 |  |  | 1.0 | 15.8 | 15.5 | 15.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 75 | Defias Enforcer's Chest (287020) | 15.6 |  |  |  | 15.6 | 15.0 | 15.6 | unvalued: set not in the sim |  |
| 87 | Breastplate of Valor (16730) | 11.9 |  |  | 2.4 | 14.3 | 13.7 | 14.3 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Bloodmail Hauberk (14611) | 10.6 |  |  | 3.6 | 14.2 | 13.7 | 14.3 | set partner |  |
| 105 | Devout Robe (16690) | 11.0 |  |  | 2.5 | 13.5 | 13.0 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Soulforge Embrace (226984) | 10.8 |  |  | 2.5 | 13.3 | 12.8 | 13.3 | set partner |  |
| 110 | Grovekeeper Armor (280988) | 13.3 |  |  |  | 13.3 | 12.7 | 13.3 | unvalued: set not in the sim |  |
| 127 | Wildheart Vest (16706) | 8.5 |  |  | 4.5 | 13.0 | 12.6 | 13.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Imperial Plate Chest (12422) | 9.2 |  |  | 3.1 | 12.4 | 11.9 | 12.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 175 | Dreadmist Robe (16700) | 7.9 |  |  | 2.5 | 10.3 | 10.0 | 10.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 223 | Enchanted Thorium Breastplate (12618) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | guide |  |
| 289 | Dragonscale Breastplate (8367) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 298 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (41 of 1963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreamsap Wristguards (278542) | 10.0 |  |  |  | 10.0 | 22.6 | 10.2 | top |  |
| 2 | Battleborn Armbraces (12936) | 9.0 |  |  |  | 9.0 | 21.8 | 9.2 | top, guide |  |
| 3 | Dream Prison Shackles (278507) | 10.2 |  |  |  | 10.2 | 21.5 | 10.4 | top |  |
| 4 | Vambraces of Echoing Stone (279494) | 18.2 |  |  |  | 18.2 | 17.6 | 18.3 | top | yes |
| 5 | Slashclaw Bracers (13211) | 4.5 |  |  |  | 4.5 | 17.4 | 4.7 | top, guide |  |
| 6 | Blackmist Armguards (12966) | 4.4 |  |  |  | 4.4 | 17.3 | 4.6 | top, guide |  |
| 7 | Spike Crested Bracers (280061) | 5.8 |  |  |  | 5.8 | 17.2 | 6.0 | top, guide |  |
| 8 | Black Court Bindings (279047) | 3.1 |  |  |  | 3.1 | 16.0 | 3.3 | top |  |
| 9 | Gargantuan Wristguards (280010) | 5.7 |  |  |  | 5.7 | 15.8 | 5.8 | top, guide |  |
| 10 | Time-Forgotten Bindings (287041) | 2.0 |  |  |  | 2.0 | 15.0 | 2.2 | top |  |
| 11 | Astral Bindings (278300) | 14.4 |  |  |  | 14.4 | 14.1 | 14.4 | top |  |
| 12 | Bracers of Natural Order (278458) | 14.3 |  |  |  | 14.3 | 13.6 | 14.3 | top |  |
| 13 | Bearclaw Bracers (278322) | 14.1 |  |  |  | 14.1 | 13.6 | 14.2 | top |  |
| 14 | Soulforge Bracers (226970) | 11.3 |  |  | 2.5 | 13.7 | 13.2 | 13.8 | top, current |  |
| 15 | Wildheart Bracers (16714) | 8.5 |  |  | 4.5 | 13.0 | 12.6 | 13.0 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Forest Stalker's Bracers (19587) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top, guide |  |
| 17 | Kindred Bands (278499) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top |  |
| 18 | Berserker Bracers (19578) | 12.6 |  |  |  | 12.6 | 12.0 | 12.6 | top, guide |  |
| 19 | Dryad's Wrist Bindings (19595) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 20 | Bindings of Elements (16671) | 5.3 |  |  | 2.6 | 7.9 | 11.6 | 8.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Tranquil Wristguards (279256) | 11.4 |  |  |  | 11.4 | 10.8 | 11.4 | top |  |
| 22 | Berserker Bracers (19580) | 11.2 |  |  |  | 11.2 | 10.7 | 11.2 | top |  |
| 23 | Forest Stalker's Bracers (19589) | 11.1 |  |  |  | 11.1 | 10.7 | 11.1 | top |  |
| 24 | Vambraces of the Sadist (13400) | 11.0 |  |  |  | 11.0 | 10.7 | 11.1 | top, guide |  |
| 25 | Bracers of Royal Authority (278549) | 10.9 |  |  |  | 10.9 | 10.4 | 10.9 | top |  |
| 26 | Blessed Plate Bracers (250590) | 7.1 |  |  | 3.8 | 10.9 | 10.6 | 10.9 | top |  |
| 27 | Lightforge Bracers (16722) | 8.4 |  |  | 2.5 | 10.8 | 10.5 | 10.8 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Snowdrift Bindings (278321) | 10.6 |  |  |  | 10.6 | 10.2 | 10.6 | top |  |
| 29 | Windtalker's Wristguards (19582) | 10.5 |  |  |  | 10.5 | 10.0 | 10.5 | top |  |
| 30 | Dryad's Wrist Bindings (19596) | 10.4 |  |  |  | 10.4 | 9.9 | 10.4 | top |  |
| 51 | Gordok Bracers of Power (18533) | 8.4 |  |  |  | 8.4 | 8.0 | 8.4 | guide |  |
| 52 | Dreadmist Bracers (16703) | 5.9 |  |  | 2.5 | 8.4 | 8.1 | 8.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Soulforge Bindings (226977) | 5.6 |  |  | 2.5 | 8.1 | 7.9 | 8.1 | set partner |  |
| 61 | Beaststalker's Bindings (16681) | 6.0 |  |  | 2.0 | 8.0 | 7.8 | 8.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Soulforge Wristguards (226985) | 5.6 |  |  | 2.5 | 8.0 | 7.8 | 8.0 | set partner |  |
| 64 | Shadowcraft Bracers (16710) | 6.0 |  |  | 2.0 | 8.0 | 7.8 | 8.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Black Steel Bindings (22205) | 7.8 |  |  |  | 7.8 | 7.5 | 7.8 | guide |  |
| 83 | Imperial Plate Bracers (12425) | 4.6 |  |  | 3.1 | 7.7 | 7.5 | 7.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 91 | Bracers of Valor (16735) | 5.0 |  |  | 2.4 | 7.4 | 7.2 | 7.4 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Bindings (16683) | 4.7 |  |  | 2.5 | 7.2 | 7.0 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Devout Bracers (16697) | 4.4 |  |  | 2.5 | 6.9 | 6.7 | 6.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (49 of 2326 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Justice Gauntlets (280925) | 18.0 |  |  | 3.5 | 21.5 | 33.7 | 21.8 | top, guide: Justice Battlegear: 3 piece bonus not modelled |  |
| 2 | Justice Gauntlets (273909) | 16.6 |  |  |  | 16.6 | 27.6 | 16.8 | top |  |
| 3 | Thunderwake Handguards (278510) | 14.9 |  |  |  | 14.9 | 27.3 | 15.2 | top |  |
| 4 | Storm Gauntlets (12632) | 9.3 | 4.5 |  |  | 13.7 | 26.4 | 13.9 | top, guide |  |
| 5 | Voone's Vice Grips (13963) | 6.4 |  |  |  | 6.4 | 25.7 | 6.7 | top, guide |  |
| 6 | Great-Horn Gauntlets (278537) | 12.4 |  |  |  | 12.4 | 24.8 | 12.6 | top |  |
| 7 | Huntmaster's Gauntlets (278277) | 23.4 |  |  |  | 23.4 | 22.4 | 23.5 | top | yes |
| 8 | Gloves of Bitter Service (278464) | 10.8 |  |  |  | 10.8 | 23.3 | 10.9 | top |  |
| 9 | Grips of Fading Life (278239) | 23.1 |  |  |  | 23.1 | 22.2 | 23.1 | top |  |
| 10 | Stormshroud Gloves (21278) | 9.0 |  |  | 1.0 | 10.0 | 22.8 | 10.2 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 11 | Longwatch Handguards (278205) | 22.0 |  |  |  | 22.0 | 21.3 | 22.0 | top |  |
| 12 | Soulforge Gauntlets (226975) | 19.0 |  |  | 2.5 | 21.5 | 20.8 | 21.5 | top, current |  |
| 13 | Gauntlets of Elements (16672) | 7.3 |  |  | 2.6 | 9.9 | 21.3 | 10.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Dreadmist Wraps (16705) | 4.9 |  |  | 2.5 | 7.4 | 20.2 | 7.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Gauntlets of Accuracy (18349) | 7.4 |  |  |  | 7.4 | 20.2 | 7.6 | top |  |
| 16 | Bloodmail Gauntlets (14615) | 16.3 |  |  | 3.6 | 19.9 | 19.3 | 19.9 | top, guide |  |
| 17 | Compound Gloves (287018) | 6.6 |  |  |  | 6.6 | 19.4 | 6.8 | top |  |
| 18 | Grovekeeper Gauntlets (280991) | 19.3 |  |  |  | 19.3 | 18.8 | 19.3 | top, unvalued: set not in the sim |  |
| 19 | Starbreaker Gauntlets (278496) | 19.1 |  |  |  | 19.1 | 18.4 | 19.1 | top |  |
| 20 | Heartflame Gauntlets (280028) | 18.0 |  |  |  | 18.0 | 17.4 | 18.0 | top, guide |  |
| 21 | Raider Gauntlets (272095) | 17.7 |  |  |  | 17.7 | 16.9 | 17.8 | top |  |
| 22 | Gloves of Unbound Thought (279485) | 17.5 |  |  |  | 17.5 | 16.8 | 17.5 | top |  |
| 23 | Death Grips (18722) | 11.4 |  |  |  | 11.4 | 17.4 | 11.5 | guide |  |
| 24 | Godhunter Grips (278390) | 16.8 |  |  |  | 16.8 | 16.0 | 16.8 | top |  |
| 25 | Justice Handguards (280938) | 13.3 |  |  | 3.2 | 16.6 | 16.0 | 16.6 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 26 | Raider Gloves (272099) | 16.2 |  |  |  | 16.2 | 15.6 | 16.2 | top |  |
| 27 | Stonerender Gauntlets (17007) | 16.0 |  |  |  | 16.0 | 15.2 | 16.0 | top |  |
| 28 | Timbermaw Brawlers (19049) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | top |  |
| 29 | Gordok's Gauntlets (18367) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top, guide |  |
| 30 | Raider Gauntlets (272096) | 15.3 |  |  |  | 15.3 | 14.6 | 15.3 | top |  |
| 32 | Devilsaur Gauntlets (15063) | 13.3 |  |  | 1.6 | 15.0 | 14.5 | 15.0 | top, guide |  |
| 34 | Grovekeeper Grips (281003) | 14.7 |  |  |  | 14.7 | 14.1 | 14.8 | unvalued: set not in the sim |  |
| 48 | Justice Gloves (280931) | 11.6 |  |  | 0.9 | 12.6 | 12.1 | 12.6 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 49 | Gordok's Handguards (18366) | 12.6 |  |  |  | 12.6 | 12.1 | 12.6 | guide |  |
| 57 | Gauntlets of Valor (16737) | 9.7 |  |  | 2.4 | 12.1 | 11.6 | 12.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Shadowcraft Gloves (16712) | 10.1 |  |  | 2.0 | 12.1 | 11.7 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Officer's Gloves (250551) | 11.5 |  |  |  | 11.5 | 11.0 | 11.5 | guide |  |
| 72 | Soulforge Handguards (226990) | 9.0 |  |  | 2.5 | 11.4 | 11.1 | 11.5 | set partner |  |
| 82 | Lightforge Gauntlets (16724) | 8.7 |  |  | 2.5 | 11.1 | 10.7 | 11.1 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Beaststalker's Gloves (16676) | 8.9 |  |  | 2.0 | 11.0 | 10.6 | 11.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Heavy Thorium Gauntlets (279264) | 10.6 |  |  |  | 10.6 | 10.1 | 10.6 | guide |  |
| 95 | Gloves of the Dawn (19057) | 10.4 |  |  |  | 10.4 | 9.9 | 10.4 | guide |  |
| 105 | Savage Gladiator Grips (11730) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | unvalued: set not in the sim |  |
| 107 | Magister's Gloves (16684) | 7.6 |  |  | 2.5 | 10.1 | 9.8 | 10.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Blessed Plate Gauntlet (250588) | 6.1 |  |  | 3.8 | 9.9 | 9.6 | 9.9 | set partner |  |
| 125 | Soulforge Fists (226982) | 7.2 |  |  | 2.5 | 9.6 | 9.3 | 9.7 | set partner |  |
| 134 | Imperial Plate Gauntlets (250589) | 6.2 |  |  | 3.1 | 9.3 | 9.0 | 9.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 145 | Wildheart Gloves (16717) | 4.6 |  |  | 4.5 | 9.0 | 8.8 | 9.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 163 | Devout Gloves (16692) | 5.5 |  |  | 2.5 | 8.0 | 7.8 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (46 of 2160 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of the Drowned (278424) | 19.7 |  |  |  | 19.7 | 31.9 | 20.0 | top |  |
| 2 | Soulforge Belt (226971) | 13.6 |  |  | 2.5 | 16.1 | 28.5 | 16.3 | top, guide |  |
| 3 | Waistband of Ala'ro (278320) | 14.9 |  |  |  | 14.9 | 27.3 | 15.2 | top |  |
| 4 | Wildkeeper's Cord (278204) | 7.5 |  |  |  | 7.5 | 26.7 | 7.8 | top |  |
| 5 | Winterhide Cinch (278616) | 26.2 |  |  |  | 26.2 | 25.5 | 26.2 | top | yes |
| 6 | Warbelt of the Wildlord (279497) | 24.0 |  |  |  | 24.0 | 23.0 | 24.1 | top |  |
| 7 | Rootbound Girdle (278240) | 10.9 |  |  |  | 10.9 | 23.5 | 11.2 | top |  |
| 8 | Ban'thok Sash (11662) | 10.1 |  |  |  | 10.1 | 22.7 | 10.3 | top |  |
| 9 | Shattering Star Girdle (278303) | 16.7 |  |  |  | 16.7 | 22.6 | 16.8 | top |  |
| 10 | Marksman's Girdle (22232) | 9.7 |  |  |  | 9.7 | 22.4 | 9.9 | top, guide |  |
| 11 | Lightforge Belt (16723) | 13.6 |  |  | 2.5 | 16.1 | 22.0 | 16.2 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Brigam Girdle (13142) | 8.9 |  |  |  | 8.9 | 21.5 | 9.1 | top, guide |  |
| 13 | Belt of the Archmage (18405) | 21.1 |  |  |  | 21.1 | 20.4 | 21.2 | top, current |  |
| 14 | Clutch of Andros (13956) | 8.1 |  |  |  | 8.1 | 20.7 | 8.3 | top |  |
| 15 | Webwoven Sash (278659) | 7.5 |  |  |  | 7.5 | 20.2 | 7.7 | top |  |
| 16 | Belt of Faded Steps (278416) | 19.3 |  |  |  | 19.3 | 18.5 | 19.3 | top |  |
| 17 | Grovemender's Cinch (278392) | 18.9 |  |  |  | 18.9 | 18.2 | 18.9 | top |  |
| 18 | Vindicator's Belt (272404) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top, guide |  |
| 19 | Defiler's Plate Girdle (20204) | 15.9 |  |  | 2.3 | 18.3 | 17.7 | 18.3 | top |  |
| 20 | Defiler's Lamellar Girdle (20177) | 18.1 |  |  |  | 18.1 | 17.4 | 18.1 | top |  |
| 21 | Girdle of Soothing Winds (278295) | 17.7 |  |  |  | 17.7 | 17.1 | 17.7 | top |  |
| 22 | Moonsplitter Cord (278308) | 17.6 |  |  |  | 17.6 | 17.1 | 17.6 | top |  |
| 23 | Bloodmail Belt (14614) | 13.7 |  |  | 3.6 | 17.3 | 16.7 | 17.3 | top |  |
| 24 | Defiler's Chain Girdle (20150) | 14.6 |  |  | 2.3 | 16.9 | 16.4 | 16.9 | top |  |
| 25 | Defiler's Leather Girdle (20190) | 14.5 |  |  | 2.3 | 16.8 | 16.3 | 16.8 | top |  |
| 26 | Might of the Timbermaw (19044) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | top, guide |  |
| 27 | Defiler's Cloth Girdle (20163) | 15.3 |  |  | 0.3 | 15.6 | 15.1 | 15.7 | top |  |
| 28 | Defiler's Mail Girdle (20195) | 13.2 |  |  | 2.3 | 15.6 | 15.1 | 15.6 | top |  |
| 31 | Blessed Plate Belt (250592) | 11.1 |  |  | 3.8 | 14.9 | 14.4 | 14.9 | set partner |  |
| 32 | Warpwood Binding (18393) | 14.6 |  |  |  | 14.6 | 14.2 | 14.7 | guide |  |
| 33 | Omokk's Girth Restrainer (13959) | 14.5 |  |  |  | 14.5 | 13.9 | 14.5 | guide |  |
| 36 | Den Champion's Binding (287032) | 13.5 |  |  |  | 13.5 | 12.9 | 13.5 | guide |  |
| 38 | Soulforge Cord (226978) | 10.7 |  |  | 2.5 | 13.2 | 12.8 | 13.3 | set partner |  |
| 42 | Cord of Elements (16673) | 10.3 |  |  | 2.6 | 12.9 | 12.4 | 12.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Beaststalker's Belt (16680) | 10.8 |  |  | 2.0 | 12.8 | 12.4 | 12.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Magister's Belt (16685) | 10.0 |  |  | 2.5 | 12.5 | 12.0 | 12.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Belt of Valor (16736) | 9.8 |  |  | 2.4 | 12.2 | 11.8 | 12.3 | guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Soulforge Waistguard (226986) | 9.7 |  |  | 2.5 | 12.2 | 11.8 | 12.2 | set partner |  |
| 52 | Shadowcraft Belt (16713) | 10.1 |  |  | 2.0 | 12.1 | 11.7 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Wildheart Belt (16716) | 7.4 |  |  | 4.5 | 11.9 | 11.6 | 11.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Belt (16702) | 8.7 |  |  | 2.5 | 11.2 | 10.8 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Officer's Waistguard (250571) | 11.0 |  |  |  | 11.0 | 10.5 | 11.0 | guide |  |
| 84 | Devout Belt (16696) | 8.2 |  |  | 2.5 | 10.7 | 10.3 | 10.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Girdle of the Dawn (19051) | 10.4 |  |  |  | 10.4 | 9.9 | 10.4 | guide |  |
| 118 | Imperial Plate Belt (12424) | 6.1 |  |  | 3.1 | 9.3 | 9.0 | 9.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 138 | Elemental Plate Girdle of Arcane Resistance (18529, suffix 1316) | 8.5 |  |  |  | 8.5 | 8.1 | 8.5 | guide |  |

## legs (50 of 2630 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Titanic Leggings (22385) | 25.1 |  |  |  | 25.1 | 50.2 | 25.5 | top, guide |  |
| 2 | Undertow Legplates (278932) | 36.8 |  |  |  | 36.8 | 35.4 | 36.8 | top | yes |
| 3 | Outrider's Plate Legguards (22651) | 23.4 |  |  |  | 23.4 | 35.5 | 23.6 | top, guide |  |
| 4 | Outrider's Chain Leggings (22673) | 23.0 |  |  |  | 23.0 | 35.3 | 23.2 | top |  |
| 5 | Justice Legguards (280940) | 14.9 |  |  | 3.2 | 18.1 | 34.4 | 18.4 | top, guide: Justice Battleplate: 3 piece bonus not modelled |  |
| 6 | Wildweave Pants (278389) | 20.3 |  |  |  | 20.3 | 32.5 | 20.6 | top |  |
| 7 | Overgrowth Leggings (279516) | 20.3 |  |  |  | 20.3 | 32.4 | 20.5 | top |  |
| 8 | Pristine Scorpid Leggings (252606) | 31.8 |  |  |  | 31.8 | 30.5 | 31.8 | top, current |  |
| 9 | Miststalker Leggings (278414) | 30.6 |  |  |  | 30.6 | 29.5 | 30.7 | top |  |
| 10 | Justice Leggings (280927) | 27.1 |  |  | 3.5 | 30.6 | 29.5 | 30.6 | top, unvalued: Justice Battlegear: 3 piece bonus not modelled |  |
| 11 | Justice Legguards (273916) | 14.0 |  |  |  | 14.0 | 29.0 | 14.2 | top |  |
| 12 | Ironfeather Leggings (252486) | 28.9 |  |  |  | 28.9 | 27.8 | 28.9 | top, guide |  |
| 13 | Outrider's Lizardhide Pants (22741) | 26.8 |  |  |  | 26.8 | 25.6 | 26.8 | top |  |
| 14 | Blademaster Leggings (12963) | 13.9 |  |  |  | 13.9 | 26.4 | 14.1 | top, guide |  |
| 15 | Greatbear Legguards (278958) | 26.4 |  |  |  | 26.4 | 25.6 | 26.3 | top |  |
| 16 | Leggings of Borrowed Flesh (278436) | 26.1 |  |  |  | 26.1 | 25.3 | 26.2 | top |  |
| 17 | Legguards of Bitter Cold (278611) | 26.0 |  |  |  | 26.0 | 25.0 | 26.0 | top |  |
| 18 | Plaguehound Leggings (18736) | 13.5 |  |  |  | 13.5 | 26.0 | 13.7 | top, guide |  |
| 19 | Cloudkeeper Legplates (14554) | 18.0 | 7.6 |  |  | 25.6 | 24.8 | 25.6 | top, guide |  |
| 20 | Justice Leggings (273908) | 25.5 |  |  |  | 25.5 | 24.5 | 25.5 | top |  |
| 21 | Handcrafted Mastersmith Leggings (13498) | 23.4 |  |  |  | 23.4 | 22.7 | 23.4 | top, guide |  |
| 22 | Magister's Leggings (16687) | 9.6 |  |  | 2.5 | 12.0 | 23.3 | 12.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Cabochon-Stitched Leggings (278663) | 22.1 |  |  |  | 22.1 | 21.3 | 22.1 | top |  |
| 24 | Defias Enforcer's Legguards (276746) | 9.3 |  |  |  | 9.3 | 22.0 | 9.5 | unvalued: set not in the sim |  |
| 25 | Outrider's Mail Leggings (22676) | 22.0 |  |  |  | 22.0 | 21.1 | 22.0 | top |  |
| 26 | Soulforge Legplates (226972) | 19.4 |  |  | 2.5 | 21.9 | 21.0 | 21.9 | top |  |
| 27 | Kaldorei Resistance Leggings (278511) | 21.6 |  |  |  | 21.6 | 20.7 | 21.7 | top |  |
| 28 | Grovekeeper Kilt (280995) | 21.6 |  |  |  | 21.6 | 20.7 | 21.6 | top, unvalued: set not in the sim |  |
| 30 | Bloodmail Legguards (14612) | 17.2 |  |  | 3.6 | 20.8 | 20.1 | 20.8 | set partner |  |
| 31 | Warbear Woolies (15065) | 20.8 |  |  |  | 20.8 | 19.9 | 20.8 | guide |  |
| 32 | Lightforge Legplates (16728) | 17.4 |  |  | 2.5 | 19.9 | 19.1 | 19.9 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Azerothium Legplates (279265) | 19.4 |  |  |  | 19.4 | 18.5 | 19.4 | guide |  |
| 36 | Justice Legplates (280933) | 18.1 |  |  | 0.9 | 19.0 | 18.4 | 19.0 | unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 38 | Devilsaur Leggings (15062) | 17.0 |  |  | 1.6 | 18.7 | 18.0 | 18.7 | guide |  |
| 40 | Wildheart Kilt (16719) | 14.0 |  |  | 4.5 | 18.5 | 17.9 | 18.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Beaststalker's Pants (16678) | 16.3 |  |  | 2.0 | 18.3 | 17.7 | 18.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Legplates of Valor (16732) | 15.8 |  |  | 2.4 | 18.2 | 17.5 | 18.2 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Grovekeeper Leggings (280989) | 16.6 |  |  |  | 16.6 | 15.9 | 16.6 | unvalued: set not in the sim |  |
| 62 | Grovekeeper Trousers (281001) | 16.2 |  |  |  | 16.2 | 15.5 | 16.2 | unvalued: set not in the sim |  |
| 63 | Stormshroud Pants (15057) | 14.8 |  |  | 1.0 | 15.8 | 15.5 | 15.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 76 | Soulforge Legguards (226988) | 12.5 |  |  | 2.5 | 15.0 | 14.4 | 15.0 | set partner |  |
| 94 | Kilt of Elements (16668) | 11.1 |  |  | 2.6 | 13.7 | 13.2 | 13.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Savage Gladiator Leggings (11728) | 13.3 |  |  |  | 13.3 | 12.8 | 13.3 | unvalued: set not in the sim |  |
| 104 | Blessed Plate Leggings (250591) | 9.4 |  |  | 3.8 | 13.1 | 12.7 | 13.2 | set partner |  |
| 123 | Dreadmist Leggings (16699) | 9.9 |  |  | 2.5 | 12.4 | 12.0 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Imperial Plate Leggings (12429) | 9.3 |  |  | 3.1 | 12.4 | 11.9 | 12.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 129 | Soulforge Leggings (226980) | 9.7 |  |  | 2.5 | 12.2 | 11.8 | 12.3 | set partner |  |
| 136 | Shadowcraft Pants (16709) | 10.1 |  |  | 2.0 | 12.1 | 11.7 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Devout Skirt (16694) | 8.5 |  |  | 2.5 | 11.0 | 10.6 | 11.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 236 | Krol'dok Warplate Legplates (287013) | 4.5 |  |  |  | 4.5 | 4.2 | 4.5 | unvalued: set not in the sim |  |

## feet (52 of 2202 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 8.1 |  |  |  | 8.1 | 31.2 | 8.5 | top |  |
| 2 | Bloodmail Boots (14616) | 12.6 |  |  | 3.6 | 16.2 | 28.7 | 16.4 | top, guide |  |
| 3 | Justice Greaves (280926) | 24.1 |  |  | 3.5 | 27.6 | 26.6 | 27.6 | top, guide: Justice Battlegear: 3 piece bonus not modelled | yes |
| 4 | Boots of Emerald Lightning (278444) | 15.0 |  |  |  | 15.0 | 27.5 | 15.2 | top |  |
| 5 | Grovekeeper Stompers (281002) | 12.1 |  |  |  | 12.1 | 24.6 | 12.3 | top, unvalued: set not in the sim |  |
| 6 | Windreaver Greaves (13967) | 10.6 |  |  |  | 10.6 | 23.3 | 10.8 | top, guide |  |
| 7 | Greaves of Withering Despair (22240) | 9.7 |  |  |  | 9.7 | 22.3 | 9.9 | top, guide |  |
| 8 | Kayser's Boots of Precision (22231) | 9.4 |  |  |  | 9.4 | 22.0 | 9.6 | top, guide |  |
| 9 | Justice Sabatons (280939) | 18.8 |  |  | 3.2 | 22.0 | 21.5 | 22.0 | top, unvalued: Justice Battleplate: 3 piece bonus not modelled |  |
| 10 | Justice Greaves (273911) | 21.9 |  |  |  | 21.9 | 21.1 | 22.0 | top |  |
| 11 | Earthshaker Sabatons (278961) | 20.2 |  |  |  | 20.2 | 19.7 | 20.2 | top |  |
| 12 | Furbolg Berserker's Boots (287033) | 19.6 |  |  |  | 19.6 | 19.1 | 19.6 | top, guide |  |
| 13 | Grovekeeper Treads (280990) | 9.6 |  |  |  | 9.6 | 19.6 | 9.8 | top, unvalued: set not in the sim |  |
| 14 | Shriekstep Slippers (278463) | 3.3 |  |  |  | 3.3 | 18.8 | 3.5 | top |  |
| 15 | Soulforge Warboots (226974) | 15.4 |  |  | 2.5 | 17.9 | 17.2 | 17.9 | top, current |  |
| 16 | Phasewalkers (278301) | 17.8 |  |  |  | 17.8 | 17.0 | 17.8 | top |  |
| 17 | Pulsewalker Boots (278919) | 17.2 |  |  |  | 17.2 | 16.7 | 17.2 | top |  |
| 18 | Stillwater Striders (278930) | 17.2 |  |  |  | 17.2 | 16.7 | 17.2 | top |  |
| 19 | Justice Sabatons (273919) | 17.0 |  |  |  | 17.0 | 16.5 | 17.0 | top |  |
| 20 | Grovekeeper Sandals (280996) | 16.6 |  |  |  | 16.6 | 15.9 | 16.6 | top, unvalued: set not in the sim |  |
| 21 | Depleted Thorium Sabatons (279263) | 16.1 |  |  |  | 16.1 | 15.3 | 16.1 | top, guide |  |
| 22 | Justice Treads (280932) | 14.7 |  |  | 0.9 | 15.6 | 15.1 | 15.6 | top, unvalued: Justice Armor: 3 piece bonus not modelled |  |
| 23 | Foreststalker Treads (278480) | 15.0 |  |  |  | 15.0 | 14.6 | 15.0 | top |  |
| 24 | Grovewalker Treads (278211) | 15.0 |  |  |  | 15.0 | 14.3 | 15.0 | top |  |
| 25 | Shadowcraft Boots (16711) | 8.9 |  |  | 2.0 | 10.9 | 14.5 | 10.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Defiler's Lamellar Greaves (20181) | 14.2 |  |  |  | 14.2 | 13.6 | 14.2 | top |  |
| 27 | Rootbreaker Boots (278214) | 14.1 |  |  |  | 14.1 | 13.5 | 14.1 | top |  |
| 28 | Defiler's Plate Greaves (20208) | 11.8 |  |  | 2.3 | 14.1 | 13.6 | 14.1 | top |  |
| 31 | Death Knight Sabatons (18692) | 13.7 |  |  |  | 13.7 | 13.1 | 13.8 | guide |  |
| 36 | Blessed Plate Boots (250587) | 9.0 |  |  | 3.8 | 12.7 | 12.3 | 12.8 | set partner |  |
| 38 | Hippogryph Hide Boots (260185) | 12.2 |  |  |  | 12.2 | 11.6 | 12.2 | guide |  |
| 45 | Boots of Elements (16670) | 9.2 |  |  | 2.6 | 11.8 | 11.5 | 11.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Beaststalker's Boots (16675) | 9.3 |  |  | 2.0 | 11.4 | 11.0 | 11.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Defiler's Chain Greaves (20154) | 8.9 |  |  | 2.3 | 11.2 | 10.9 | 11.2 | set partner |  |
| 65 | Defiler's Mail Greaves (20199) | 8.9 |  |  | 2.3 | 11.2 | 10.9 | 11.2 | set partner |  |
| 67 | Magister's Boots (16682) | 8.4 |  |  | 2.5 | 10.9 | 10.6 | 10.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Defiler's Leather Boots (20186) | 8.3 |  |  | 2.3 | 10.7 | 10.4 | 10.7 | set partner |  |
| 72 | Sapphiron's Scale Boots (13070) | 10.7 |  |  |  | 10.7 | 10.2 | 10.7 | guide |  |
| 75 | Savage Gladiator Greaves (11731) | 10.5 |  |  |  | 10.5 | 10.1 | 10.5 | unvalued: set not in the sim |  |
| 77 | Soulforge Sabatons (226991) | 8.0 |  |  | 2.5 | 10.5 | 10.1 | 10.5 | set partner |  |
| 95 | Soulforge Treads (226983) | 7.4 |  |  | 2.5 | 9.9 | 9.6 | 9.9 | set partner |  |
| 97 | Imperial Plate Boots (12426) | 6.7 |  |  | 3.1 | 9.8 | 9.5 | 9.8 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 111 | Clutchlord's Stompers (275627) | 9.5 |  |  |  | 9.5 | 9.0 | 9.5 | guide |  |
| 116 | Wildheart Boots (16715) | 4.9 |  |  | 4.5 | 9.3 | 9.1 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Boots of Valor (16734) | 6.9 |  |  | 2.4 | 9.3 | 9.0 | 9.3 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Dreadmist Sandals (16704) | 6.5 |  |  | 2.5 | 9.0 | 8.7 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Defiler's Cloth Boots (20159) | 8.0 |  |  | 0.3 | 8.3 | 8.0 | 8.4 | set partner |  |
| 141 | Lightforge Boots (16725) | 5.9 |  |  | 2.5 | 8.3 | 8.1 | 8.4 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 151 | Goregasher Stompers (275624) | 7.9 |  |  |  | 7.9 | 7.5 | 7.9 | guide |  |
| 160 | Devout Sandals (16691) | 5.2 |  |  | 2.5 | 7.6 | 7.4 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 187 | Defias Enforcer's Prowlers (287021) | 6.1 |  |  |  | 6.1 | 5.8 | 6.1 | unvalued: set not in the sim |  |
| 217 | Stormcloth Boots (10039) | 3.6 |  |  |  | 3.6 | 3.5 | 3.6 | unvalued: set not in the sim |  |

## finger (35 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 7.9 |  |  |  | 7.9 | 27.1 | 8.2 | top |  |
| 2 | Ring of Violet Diamonds (278921) | 26.5 |  |  |  | 26.5 | 25.7 | 26.5 | top | yes |
| 3 | Don Julio's Band (19325) | 12.2 |  |  |  | 12.2 | 24.8 | 12.4 | top, current | yes |
| 4 | Band of the Bound Wyrm (278395) | 8.2 |  |  |  | 8.2 | 23.5 | 8.4 | top |  |
| 5 | Channeler's Ring (272406) | 9.8 |  |  |  | 9.8 | 22.4 | 10.1 | top, current |  |
| 6 | Band of the Better Half (284716) | 22.1 |  |  |  | 22.1 | 21.6 | 22.1 | top, unvalued: set not in the sim |  |
| 7 | Warden's Signet of Ferocity (275981) | 8.9 |  |  |  | 8.9 | 21.5 | 9.1 | top, guide |  |
| 8 | Watcher's Signet of Ferocity (275976) | 8.1 |  |  |  | 8.1 | 20.7 | 8.3 | top |  |
| 9 | Cutthroat's Signet (272408) | 7.3 |  |  |  | 7.3 | 20.0 | 7.5 | top, guide |  |
| 10 | Rune Band of Wizardry (22339) | 7.2 |  |  |  | 7.2 | 19.9 | 7.4 | top, guide |  |
| 11 | Tracker's Signet of Ferocity (275972) | 6.8 |  |  |  | 6.8 | 19.5 | 7.0 | top |  |
| 12 | Initiate's Signet of Ferocity (275968) | 6.0 |  |  |  | 6.0 | 18.7 | 6.2 | top |  |
| 13 | Blackstone Ring (17713) | 5.8 |  |  |  | 5.8 | 18.6 | 6.0 | top, guide |  |
| 14 | Tarnished Elven Ring (18500) | 5.5 |  |  |  | 5.5 | 18.3 | 5.7 | top, guide |  |
| 15 | Ring of Demonic Guile (18314) | 4.8 |  |  |  | 4.8 | 17.7 | 5.0 | top, guide |  |
| 16 | Loop of Lingering Echoes (278433) | 17.2 |  |  |  | 17.2 | 16.6 | 17.3 | top |  |
| 17 | Venomvessel Ring (280015) | 2.1 |  |  |  | 2.1 | 16.4 | 2.3 | top, guide |  |
| 18 | Ring of Feral Hunger (279512) | 15.2 |  |  |  | 15.2 | 14.5 | 15.3 | top |  |
| 19 | Ring of Last Light (278311) | 15.0 |  |  |  | 15.0 | 14.4 | 15.0 | top |  |
| 20 | Warden's Signet of Brilliance (275982) | 14.8 |  |  |  | 14.8 | 14.3 | 14.8 | top |  |
| 21 | Nighthunt Signet (278547) | 14.8 |  |  |  | 14.8 | 14.1 | 14.8 | top |  |
| 22 | Dragonslayer's Signet (18403) | 14.2 |  |  |  | 14.2 | 13.7 | 14.2 | top |  |
| 23 | Watcher's Signet of Brilliance (275977) | 13.9 |  |  |  | 13.9 | 13.5 | 13.9 | top |  |
| 24 | Signet of the Soulless Rider (284102) | 7.6 |  |  |  | 7.6 | 13.7 | 7.7 | unvalued: set not in the sim |  |
| 25 | Don Mauricio's Band of Domination (22433) | 12.3 |  |  |  | 12.3 | 11.9 | 12.3 | top, guide |  |
| 26 | Tracker's Signet of Brilliance (275973) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 27 | Warden's Signet of Vigilance (275984) | 11.5 |  |  |  | 11.5 | 11.4 | 11.5 | top |  |
| 28 | Watcher's Signet of Vigilance (275980) | 11.4 |  |  |  | 11.4 | 11.3 | 11.4 | top |  |
| 29 | Tracker's Signet of Vigilance (275975) | 11.4 |  |  |  | 11.4 | 11.3 | 11.4 | top |  |
| 30 | Initiate's Signet of Vigilance (275971) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 32 | Initiate's Signet of Brilliance (275969) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 33 | Engraved Band (260219) | 10.5 |  |  |  | 10.5 | 10.1 | 10.5 | top, guide |  |
| 34 | Legionnaire's Band (19510) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | top |  |
| 35 | Painweaver Band (13098) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | top, guide |  |
| 155 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 113 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 1.9 |  |  |  | 1.9 | 17.5 | 2.2 | top |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.3 |  |  | 16.3 | 16.3 | 16.3 | top, current | yes |
| 3 | Blackhand's Breadth (13965) | 7.4 | 7.8 |  |  | 15.2 | 15.1 | 15.2 | top, current | yes |
| 4 | Smolderweb's Eye (13213) | 1.6 |  |  |  | 1.6 | 14.6 | 1.8 | top, guide |  |
| 5 | Hand of Justice (11815) | 2.4 | 11.6 |  |  | 14.0 | 13.9 | 14.0 | top, guide |  |
| 6 | Heart of Wyrmthalak (22321) | 0.0 | 13.8 |  |  | 13.8 | 13.8 | 13.8 | top, guide |  |
| 7 | Rune of the Guard Captain (19120) | 4.0 |  |  |  | 4.0 | 12.9 | 4.1 | top, guide |  |
| 8 | Adaptive Combat Assistant (272437) | 12.0 | 0.6 |  |  | 12.6 | 12.6 | 12.6 | top, guide |  |
| 9 | Darkmoon Card: Maelstrom (19289) | 0.0 | 12.5 |  |  | 12.5 | 12.5 | 12.5 | top, guide |  |
| 10 | Weakness Analyzer (272438) | 7.4 | 2.6 |  |  | 10.0 | 9.7 | 10.0 | top |  |
| 11 | Barov Peasant Caller (14022) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top |  |
| 12 | Everlook Pathcarver (274759) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | top |  |
| 13 | Cannonball Runner (13382) | 0.8 |  |  |  | 0.8 | 7.3 | 0.9 | top, guide: unmodelled use |  |
| 14 | Jewel of the Guard Captain (270225) | 7.0 |  |  |  | 7.0 | 6.8 | 7.0 | top, guide |  |
| 15 | Behemoth Bones (280065) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 16 | Everlook Delivery Bot (274760) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | top |  |
| 17 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | top |  |
| 18 | Counterattack Lodestone (18537) | 6.0 |  |  |  | 6.0 | 5.7 | 6.0 | top, guide |  |
| 19 | The Hanging Thread (278939) | 6.0 |  |  |  | 6.0 | 5.7 | 6.0 | top |  |
| 20 | Lucky Shovelnose Tuft (280060) | 5.3 |  |  |  | 5.3 | 5.1 | 5.3 | top, guide |  |
| 21 | Bolt's Charged Eyeball (280032) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 22 | Scalding Flamehoof (280074) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top |  |
| 23 | Smokey's Lighter (13171) | 0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | top |  |
| 24 | Vigilance Charm (18370) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top, guide |  |
| 34 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 42 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Glimmering Mithril Insignia (10418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 104 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (60 of 1455 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destiny (647) | 4.8 | 46.9 |  |  | 51.7 | 51.5 | 51.7 | top, top two-hand, current | yes |
| 2 | Strataspike (278614) | 24.6 |  | 20.5 |  | 45.1 | 44.2 | 45.1 | top, top two-hand |  |
| 3 | Blackmaw Chopper (278669) | 19.4 |  | 0.3 |  | 19.7 | 37.2 | 20.0 | top, top two-hand |  |
| 4 | Blackblade of Shahram (12592) | 0.0 | 22.3 | 13.9 |  | 36.2 | 36.2 | 36.2 | top, top two-hand, guide |  |
| 5 | Arcanite Champion (12790) | 0.0 | 43.4 | -7.5 |  | 35.9 | 35.9 | 35.9 | top, top two-hand, guide |  |
| 6 | The Blackrock Slicer (13285) | 0.0 | 28.7 | 6.9 |  | 35.6 | 35.6 | 35.6 | top, top two-hand, guide |  |
| 7 | Abysswalker Greathammer (280206) | 13.3 |  | 21.4 |  | 34.7 | 34.1 | 34.8 | top, top two-hand |  |
| 8 | Brain Hacker (1263) | 7.9 | 17.6 | 5.8 |  | 31.3 | 31.1 | 31.4 | top, top two-hand, guide |  |
| 9 | The Unstoppable Force (19323) | 24.1 |  | 7.0 |  | 31.1 | 30.3 | 31.1 | top, top two-hand, guide: unmodelled chance on hit |  |
| 10 | Flameslash Crescent (280056) | 21.6 |  | -9.6 |  | 12.0 | 30.7 | 12.3 | top, top two-hand, guide |  |
| 11 | Blackhand Doomsaw (12583) | 0.0 | 29.2 | -1.2 |  | 28.0 | 28.0 | 28.0 | top, top two-hand, guide |  |
| 12 | Wyr'raendor, the Rotcleaver (278217) | 13.8 |  | 13.6 |  | 27.4 | 26.7 | 27.4 | top, top two-hand |  |
| 13 | Forest Defender's Axe (279260) | 21.1 |  | 6.0 |  | 27.1 | 26.1 | 27.1 | top, guide |  |
| 14 | Demonshear (13348) | 0.0 | 16.2 | 7.9 |  | 24.1 | 24.1 | 24.1 | top, guide |  |
| 15 | Taran Icebreaker (2915) | 0.4 | 22.3 | -0.3 |  | 22.4 | 22.4 | 22.4 | top, guide |  |
| 16 | Arcanite Reaper (12784) | 12.9 |  | 8.2 |  | 21.1 | 20.4 | 21.1 | top, guide |  |
| 17 | Stormcarver (250617) | 20.8 |  | 0.0 |  | 20.8 | 19.9 | 20.8 | top, guide |  |
| 18 | Hexcalibur (278661) | 19.8 |  | 1.0 |  | 20.8 | 19.9 | 20.8 | top |  |
| 19 | Seeping Willow (12969) | 0.0 | 18.6 | 0.0 |  | 18.6 | 18.6 | 18.6 | top |  |
| 20 | Tuskblade Halberd (280059) | 27.8 |  | -9.8 |  | 18.1 | 17.7 | 18.1 | top |  |
| 21 | Warblade of Caer Darrow (13982) | 0.0 | 30.7 | -14.4 |  | 16.3 | 16.3 | 16.3 | top |  |
| 25 | Hammer of the Titans (12796) | 7.2 |  | 8.1 |  | 15.3 | 14.9 | 15.3 | guide: unmodelled chance on hit |  |
| 28 | Legionite Glaive (250619) | 18.7 |  | -19.4 |  | -0.8 | 11.5 | -0.6 | guide |  |
| 34 | Treant's Bane (18538) | 19.9 | 9.8 | -23.0 |  | 6.8 | 6.2 | 6.8 | guide |  |
| 44 | Malown's Slam (13393) | 0.0 |  | 3.0 |  | 3.0 | 3.0 | 3.0 | guide: unmodelled chance on hit |  |
| 59 | Bonecrusher (18420) | 20.0 |  | -26.5 |  | -6.6 | -7.4 | -6.6 | guide |  |
| 70 | Dark Iron Pulverizer (11608) | 0.0 |  | -13.9 |  | -13.9 | -13.9 | -13.9 | unvalued: unmodelled chance on hit |  |
| 80 | Stoneslayer (9418) | 0.0 |  | -20.6 |  | -20.6 | -20.6 | -20.6 | guide: unmodelled chance on hit |  |
| 85 | Blade of Hanna (2801) | 0.0 | 19.4 | -42.5 |  | -23.1 | -23.1 | -23.1 | guide |  |
| 94 | Blight (7959) | 0.0 |  | -25.5 |  | -25.5 | -25.5 | -25.5 | unvalued: unmodelled chance on hit |  |
| 95 | Darkspear (12802) | 0.0 |  | -25.6 |  | -25.6 | -25.6 | -25.6 | unvalued: unmodelled chance on hit |  |
| 101 | Princess Theradras' Scepter (17766) | 0.0 |  | -27.7 |  | -27.7 | -27.7 | -27.7 | unvalued: unmodelled chance on hit |  |
| 103 | Manual Crowd Pummeler (9449) | 9.7 | 75.4 | -113.2 |  | -28.2 | -28.6 | -28.2 | guide |  |
| 107 | Truesilver Champion (7960) | 0.0 |  | -31.8 |  | -31.8 | -31.8 | -31.8 | unvalued: unmodelled chance on hit |  |
| 108 | The Judge's Gavel (12528) | 0.0 |  | -31.8 |  | -31.8 | -31.8 | -31.8 | unvalued: unmodelled chance on hit |  |
| 125 | Dark Iron Sunderer (11607) | 0.0 |  | -48.1 |  | -48.1 | -48.1 | -48.1 | unvalued: unmodelled chance on hit |  |
| 126 | Bleakwood Hew (12769) | 5.5 |  | -53.7 |  | -48.3 | -48.5 | -48.3 | unvalued: unmodelled chance on hit |  |
| 127 | Smoldering Claw (12243) | 0.0 |  | -49.0 |  | -49.0 | -49.0 | -49.0 | unvalued: unmodelled chance on hit |  |
| 130 | Sprinter's Sword (18410) | 0.0 |  | -56.1 |  | -56.1 | -56.1 | -56.1 | unvalued: unmodelled chance on hit |  |
| 136 | Ironfoe (11684) | 0.0 | 57.7 | -139.5 |  | -81.8 | -81.8 | -81.8 | top one-hand |  |
| 137 | Thrash Blade (17705) | 0.0 | 45.0 | -142.4 |  | -97.4 | -97.4 | -97.4 | top one-hand |  |
| 138 | Teebu's Blazing Longsword (1728) | 0.0 | 7.7 | -110.7 |  | -103.0 | -103.0 | -103.0 | top one-hand |  |
| 139 | Deathbringer (17068) | 0.0 | 6.9 | -110.7 |  | -103.8 | -103.8 | -103.8 | top one-hand |  |
| 140 | Vis'kag the Bloodletter (17075) | 0.0 | 8.7 | -115.0 |  | -106.3 | -106.3 | -106.3 | top one-hand |  |
| 141 | Deepscar Knucklebreaker (278555) | 7.7 |  | -115.8 |  | -108.1 | -108.3 | -108.1 | top one-hand |  |
| 142 | Dreadmire Hatchet (278227) | 5.7 |  | -115.6 |  | -109.8 | -110.1 | -109.8 | top one-hand |  |
| 143 | Greenhammer (279261) | 5.1 |  | -129.2 |  | -124.2 | -111.3 | -124.0 | top one-hand |  |
| 144 | Yjn'raathma, Sword of the Still Wind (278224) | 4.1 |  | -115.9 |  | -111.8 | -111.9 | -111.8 | top one-hand |  |
| 145 | Ironwood Blade (279259) | 5.9 |  | -131.7 |  | -125.9 | -113.1 | -125.7 | top one-hand |  |
| 146 | Axe of the Deep Woods (811) | 0.0 | 13.0 | -127.8 |  | -114.9 | -114.9 | -114.9 | top one-hand |  |
| 147 | Eventide Blade (278221) | 46.4 |  | -163.4 |  | -116.9 | -118.7 | -116.8 | top one-hand |  |
| 161 | Blade of Senseless Slaughter (284101) | 7.0 |  | -131.0 |  | -124.0 | -124.3 | -124.0 | unvalued: set not in the sim |  |
| 179 | Demonfork (12621) | 0.0 |  | -131.5 |  | -131.5 | -131.5 | -131.5 | unvalued: unmodelled chance on hit |  |
| 220 | Serenity (12781) | 0.0 |  | -143.6 |  | -143.6 | -143.6 | -143.6 | unvalued: unmodelled chance on hit |  |
| 262 | Silent Fang (13953) | 0.0 |  | -154.0 |  | -154.0 | -154.0 | -154.0 | unvalued: unmodelled chance on hit |  |
| 280 | Fist of the Damned (10804) | 0.0 |  | -162.6 |  | -162.6 | -162.6 | -162.6 | unvalued: unmodelled chance on hit |  |
| 282 | Fist of Stone (17733) | 0.3 |  | -165.4 |  | -165.0 | -165.0 | -165.0 | unvalued: unmodelled chance on hit |  |
| 284 | Fist of Stone (17943) | 0.0 |  | -165.4 |  | -165.4 | -165.4 | -165.4 | unvalued: unmodelled chance on hit |  |
| 287 | Jang'thraze the Protector (9380) | 0.0 |  | -167.4 |  | -167.4 | -167.4 | -167.4 | unvalued: unmodelled use, chance on hit |  |
| 288 | Jang'thraze the Protector (11086) | 0.0 |  | -167.4 |  | -167.4 | -167.4 | -167.4 | unvalued: unmodelled use, chance on hit |  |

## offhand (26 of 2050 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 6.4 |  |  |  | 6.4 | 19.1 | 6.6 | top, top shield |  |
| 2 | Crystalline Rampart (278658) | 12.2 |  |  |  | 12.2 | 18.2 | 12.3 | top, top shield |  |
| 3 | Scepter of Interminable Focus (22329) | 10.8 |  |  |  | 10.8 | 17.0 | 10.9 | top, top held |  |
| 4 | Skull of Burning Shadows (13524) | 1.6 |  |  |  | 1.6 | 14.6 | 1.8 | top, top held |  |
| 5 | Cloud Stone (17737) | 3.9 |  |  |  | 3.9 | 14.1 | 4.0 | top, top held |  |
| 6 | Ancient Cornerstone Grimoire (17067) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top, top held, unvalued: unmodelled use |  |
| 7 | Obsidian Bauble (18316) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top, top held |  |
| 8 | Therazane's Touch (19315) | 11.9 |  |  |  | 11.9 | 11.4 | 12.0 | top, top held |  |
| 9 | Evergreen Shield (279262) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top, top shield |  |
| 10 | Blackskull Shield (1169) | 11.1 |  |  |  | 11.1 | 11.0 | 11.1 | top, top shield |  |
| 11 | Tome of the Lost (22253) | 9.9 |  |  |  | 9.9 | 9.5 | 10.0 | top, top held |  |
| 12 | Tome of Knowledge (13385) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | top, top held |  |
| 13 | Triumphant Shield of the Tiger (15687, suffix 699) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top, top shield |  |
| 14 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top, top held |  |
| 15 | Master's Rod of the Tiger (15942, suffix 699) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top, top held |  |
| 16 | Eternal Rod of the Tiger (15989, suffix 699) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top, top held |  |
| 17 | Rhombeard Protector (13205) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | top, top shield |  |
| 18 | Despair's End (278405) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top, top held |  |
| 19 | Mercurial Guard of the Tiger (10158, suffix 698) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top, top shield |  |
| 20 | Masterwork Shield of the Tiger (10271, suffix 698) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top, top shield |  |
| 21 | Hyperion Shield of the Tiger (10367, suffix 698) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top, top shield |  |
| 22 | Exalted Shield of the Tiger (14982, suffix 698) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | top, top shield |  |
| 23 | Dreadguard's Protector (18756) | 8.8 |  |  |  | 8.8 | 8.4 | 8.8 | top, top shield |  |
| 78 | Book of the Dead (13353) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | unvalued: unmodelled use |  |
| 137 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 158 | Lapidis Tankard of Tidesippe (4696) | -4.2 |  |  |  | -4.2 | -4.0 | -4.2 | unvalued: unmodelled use |  |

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

