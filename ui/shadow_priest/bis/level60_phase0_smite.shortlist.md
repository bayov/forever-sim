# Shortlist: smite

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c239c83d675c4110f992`, in 44s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 2.0% (below 16% spell hit).

Final set: spell hit 2.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 2.6259, Hit 1.5427, SpellPower 0.5455, SpellDamage 0.5455, HolyPower 0.4425, MP5 0.1925
- below 16% spell hit: Crit 2.8000, SpellPower 0.5535, SpellDamage 0.5535, HolyPower 0.4459, MP5 0.1956, Intellect 0.1618
- above 16% spell hit: Crit 2.8262, SpellPower 0.5535, SpellDamage 0.5535, HolyPower 0.4460, MP5 0.1907, Intellect 0.1621

## head (27 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 21.7 |  |  | 3.3 | 25.0 | 25.6 | 25.6 | top, current | yes |
| 2 | Spellweaver's Turban (22267) | 21.1 |  |  |  | 21.1 | 20.0 | 19.9 | top |  |
| 3 | Crimson Felt Hat (18727) | 19.4 |  |  |  | 19.4 | 19.8 | 19.8 | top |  |
| 4 | Master's Hat of Magic (10250, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 5 | Eternal Crown of Magic (14332, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 6 | High Councillor's Circlet of Magic (10139, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 7 | Celestial Crown of Magic (14312, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 8 | Resplendent Circlet of Magic (14322, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 9 | Virtuous Crown (226947) | 13.8 |  |  | 3.3 | 17.2 | 17.6 | 17.7 | top |  |
| 10 | Dreadmist Mask (16698) | 13.3 |  |  | 3.3 | 16.5 | 16.9 | 16.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Elegant Circlet of Holy Wrath (10219, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 11 | Elegant Circlet of Magic (10219, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 12 | Bonecaster's Crown of Holy Wrath (14307, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 12 | Bonecaster's Crown of Magic (14307, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 13 | Councillor's Circlet of Holy Wrath (10097, suffix 1937) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 14 | The Postmaster's Band (13390) | 13.7 |  |  | 1.6 | 15.3 | 15.7 | 15.7 | top |  |
| 15 | Mystical Headwrap of Magic (10175, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.5 | 15.5 | top |  |
| 16 | Arachnidian Circlet of Magic (14293, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.5 | 15.5 | top |  |
| 17 | Cowl of Dark Ambition (280072) | 14.7 |  |  |  | 14.7 | 15.0 | 15.0 | top |  |
| 18 | Opulent Crown of Magic (14281, suffix 990481) | 14.7 |  |  |  | 14.7 | 14.9 | 14.9 | top |  |
| 19 | Spellpower Goggles Xtreme Plus (15999) | 14.7 |  |  |  | 14.7 | 14.9 | 14.9 | top |  |
| 20 | Dreamweave Circlet (10041) | 14.5 |  |  |  | 14.5 | 14.7 | 14.7 | top |  |
| 21 | Magister's Crown (16686) | 11.1 |  |  | 3.3 | 14.4 | 14.6 | 14.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Devout Crown (16693) | 9.9 |  |  | 3.3 | 13.2 | 13.5 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Ironweave Cowl (22302) | 9.3 |  |  |  | 9.3 | 9.5 | 9.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 60 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (21 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Orb of the Darkmoon (19426) | 13.4 |  |  |  | 13.4 | 13.6 | 13.7 | top, current | yes |
| 2 | Lady Maye's Pendant (14558) | 9.4 |  |  |  | 9.4 | 9.6 | 9.6 | top |  |
| 3 | Beads of Ogre Mojo (22149) | 9.2 |  |  |  | 9.2 | 9.4 | 9.5 | top |  |
| 4 | Conqueror's Pendant (270126) | 9.1 |  |  |  | 9.1 | 9.2 | 9.3 | top |  |
| 5 | Archlight Talisman (15856) | 8.4 |  |  |  | 8.4 | 8.6 | 8.6 | top |  |
| 6 | Demon Worshipper's Necklace (287035) | 8.0 |  |  |  | 8.0 | 8.2 | 8.2 | top |  |
| 7 | Museum Keeper's Chain (281636) | 8.0 |  |  |  | 8.0 | 8.1 | 8.2 | top |  |
| 8 | Illegible Dogtags (274384) | 7.9 |  |  |  | 7.9 | 8.1 | 8.1 | top |  |
| 9 | Nacreous Shell Necklace (22403) | 8.0 |  |  |  | 8.0 | 6.7 | 6.6 | top |  |
| 10 | Jeweled Amulet of Cainwyn (1443) | 7.3 |  |  |  | 7.3 | 7.5 | 7.5 | top |  |
| 11 | Animated Chain Necklace (18723) | 7.1 |  |  |  | 7.1 | 7.3 | 7.3 | top |  |
| 12 | Courier's Clasp (279833) | 6.8 |  |  |  | 6.8 | 6.9 | 6.9 | top |  |
| 13 | Braided Seer Stones (282019) | 6.7 |  |  |  | 6.7 | 6.8 | 6.8 | top |  |
| 14 | Frost's Whisper Pendant (281281) | 6.5 |  |  |  | 6.5 | 6.6 | 6.6 | top |  |
| 15 | Emberfury Talisman (12929) | 6.2 |  |  |  | 6.2 | 6.5 | 6.5 | top |  |
| 16 | Elder Magus Pendant (18397) | 6.2 |  |  |  | 6.2 | 6.4 | 6.4 | top |  |
| 17 | Prismatic Pendant of the Elder (12048, suffix 990397) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 18 | Feardred's Cleansed Amulet (259892) | 5.9 |  |  |  | 5.9 | 6.0 | 6.0 | top |  |
| 20 | Granite Necklace of the Elder (12036, suffix 990406) | 5.7 |  |  |  | 5.7 | 5.8 | 5.8 | top |  |
| 21 | Jungle Necklace of the Elder (12046, suffix 990406) | 5.7 |  |  |  | 5.7 | 5.8 | 5.8 | top |  |
| 49 | Lei of Lilies (1315) | 2.2 |  |  |  | 2.2 | 2.3 | 2.3 | unvalued: unmodelled use |  |

## shoulder (27 of 345 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 19.7 |  |  |  | 19.7 | 20.2 | 20.2 | top, current | yes |
| 2 | Virtuous Epaulets (226955) | 14.2 |  |  | 3.3 | 17.5 | 16.4 | 16.3 | top |  |
| 3 | Argent Shoulders (19059) | 14.5 |  |  |  | 14.5 | 14.7 | 14.7 | top |  |
| 4 | Mantle of the Timbermaw (19050) | 13.9 |  |  |  | 13.9 | 14.3 | 14.3 | top |  |
| 5 | Burial Shawl (18681) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 6 | Master's Mantle of Magic (10253, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 7 | Eternal Spaulders of Magic (14335, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 8 | High Councillor's Mantle of Holy Wrath (10142, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 9 | Elegant Mantle of Holy Wrath (10210, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 10 | Resplendent Epaulets of Holy Wrath (14325, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 11 | Dreadmist Mantle (16701) | 8.9 |  |  | 3.3 | 12.2 | 12.4 | 12.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Celestial Pauldrons of Magic (14316, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 13 | Defiler's Epaulets (20176) | 10.7 |  |  | 0.9 | 11.6 | 11.9 | 11.9 | top |  |
| 14 | Necropile Mantle (14633) | 8.4 |  |  | 3.1 | 11.5 | 11.8 | 11.8 | top |  |
| 15 | Thuzadin Mantle (22412) | 11.4 |  |  |  | 11.4 | 11.7 | 11.7 | top |  |
| 16 | Darkspear Shoulderpads (272103) | 11.4 |  |  |  | 11.4 | 11.7 | 11.7 | top |  |
| 17 | Councillor's Shoulders of Holy Wrath (10100, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 17 | Councillor's Shoulders of Magic (10100, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 18 | Mystical Mantle of Holy Wrath (10172, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 18 | Mystical Mantle of Magic (10172, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 19 | Bonecaster's Spaulders of Holy Wrath (14298, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 19 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 20 | Magister's Mantle (16689) | 8.1 |  |  | 3.3 | 11.3 | 11.5 | 11.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Virtuous Mantle (226951) | 7.8 |  |  | 3.3 | 11.1 | 11.3 | 11.3 | set partner |  |
| 27 | Devout Mantle (16695) | 6.7 |  |  | 3.3 | 10.0 | 10.2 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Ironweave Mantle (22305) | 7.3 |  |  |  | 7.3 | 7.5 | 7.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 53 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (21 of 924 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 11.5 |  |  |  | 11.5 | 10.3 | 10.2 | top, current | yes |
| 2 | Amplifying Cloak (18350) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 3 | Master's Cloak of Magic (10249, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 4 | Adventurer's Cape of Magic (10258, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 5 | Masterwork Cape of Magic (10267, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 6 | Supreme Cape of Magic (15437, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 7 | Hide of the Wild (18510) | 9.5 |  |  |  | 9.5 | 9.7 | 9.7 | top |  |
| 8 | Spritecaster Cape (11623) | 9.5 |  |  |  | 9.5 | 9.7 | 9.7 | top |  |
| 9 | Shroud of the Exile (15421) | 9.2 |  |  |  | 9.2 | 9.4 | 9.4 | top |  |
| 10 | High Councillor's Cloak of Holy Wrath (10138, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 11 | Mighty Cloak of Holy Wrath (10148, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 12 | Mercurial Cloak of Holy Wrath (10159, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 13 | Elegant Cloak of Holy Wrath (10212, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 14 | Nightshade Cloak of Holy Wrath (10224, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 15 | Eternal Cloak of Holy Wrath (14331, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 16 | Magnificent Cloak of Holy Wrath (15671, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 17 | Triumphant Cloak of Holy Wrath (15681, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 18 | Councillor's Cloak of Holy Wrath (10098, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 21 | Engraved Cape of Holy Wrath (10231, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 22 | Celestial Cape of Holy Wrath (14313, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 95 | Horseman's Unyielding Shroud (284100) | 0.5 |  |  |  | 0.5 | 0.6 | 0.6 | unvalued: set not in the sim |  |

## chest (30 of 828 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Master's Vest of Magic (10246, suffix 990589) | 18.5 |  |  |  | 18.5 | 18.8 | 18.8 | top |  |
| 2 | Master's Robe of Magic (10254, suffix 990589) | 18.5 |  |  |  | 18.5 | 18.8 | 18.8 | top |  |
| 3 | Eternal Chestguard of Magic (14328, suffix 990589) | 18.5 |  |  |  | 18.5 | 18.8 | 18.8 | top, current | yes |
| 4 | Eternal Wraps of Magic (14336, suffix 990589) | 18.5 |  |  |  | 18.5 | 18.8 | 18.8 | top |  |
| 5 | High Councillor's Tunic of Magic (10135, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 6 | High Councillor's Robe of Magic (10143, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 7 | Resplendent Tunic of Magic (14318, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 8 | Resplendent Robes of Magic (14326, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 9 | Robe of Everlasting Night (18385) | 17.8 |  |  |  | 17.8 | 18.1 | 18.2 | top |  |
| 10 | Elegant Robes of Magic (10215, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 11 | Elegant Tunic of Magic (10218, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 12 | Celestial Tunic of Magic (14308, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 13 | Celestial Silk Robes of Magic (14317, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 14 | Alanna's Embrace (13314) | 17.1 |  |  |  | 17.1 | 17.5 | 17.6 | top |  |
| 15 | The Postmaster's Tunic (13388) | 14.7 |  |  | 1.6 | 16.3 | 16.6 | 16.7 | top |  |
| 16 | Councillor's Robes of Holy Wrath (10102, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 16 | Councillor's Robes of Magic (10102, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 17 | Councillor's Tunic of Holy Wrath (10104, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 17 | Councillor's Tunic of Magic (10104, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 18 | Bonecaster's Shroud of Holy Wrath (14303, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 18 | Bonecaster's Shroud of Magic (14303, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 19 | Bonecaster's Vest of Holy Wrath (14306, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 19 | Bonecaster's Vest of Magic (14306, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 20 | Truefaith Vestments (14154) | 16.1 |  |  |  | 16.1 | 16.4 | 16.4 | top |  |
| 25 | Necropile Robe (14626) | 12.3 |  |  | 3.1 | 15.5 | 15.8 | 15.9 | set partner |  |
| 26 | Magister's Robes (16688) | 12.3 |  |  | 3.3 | 15.5 | 15.8 | 15.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Devout Robe (16690) | 9.9 |  |  | 3.3 | 13.2 | 13.5 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Dreadmist Robe (16700) | 5.6 |  |  | 3.3 | 8.9 | 9.2 | 9.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Ironweave Robe (22301) | 3.6 |  |  |  | 3.6 | 3.9 | 3.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 91 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (22 of 303 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 14.4 |  |  |  | 14.4 | 14.7 | 14.7 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 12.8 |  |  |  | 12.8 | 13.1 | 13.1 | top |  |
| 3 | Virtuous Wraps (226953) | 7.6 |  |  | 3.3 | 10.9 | 11.1 | 11.1 | top |  |
| 4 | High Councillor's Bracers of Magic (10136, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 5 | Master's Bracers of Magic (10248, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 6 | Eternal Bindings of Magic (14330, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 7 | Virtuous Bracers (226949) | 6.3 |  |  | 3.3 | 9.6 | 9.8 | 9.8 | top |  |
| 8 | Necropile Cuffs (14629) | 5.9 |  |  | 3.1 | 9.1 | 9.3 | 9.3 | top |  |
| 9 | Sublime Wristguards (18497) | 9.1 |  |  |  | 9.1 | 9.3 | 9.3 | top |  |
| 10 | Elegant Bracers of Holy Wrath (10213, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 11 | Resplendent Bracelets of Holy Wrath (14320, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 12 | Dreadmist Bracers (16703) | 5.4 |  |  | 3.3 | 8.7 | 8.9 | 8.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Mardenholde Armbands (278570) | 8.6 |  |  |  | 8.6 | 8.7 | 8.8 | top |  |
| 14 | Councillor's Cuffs of Holy Wrath (10096, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 15 | Mystical Bracers of Holy Wrath (10173, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 16 | Bonecaster's Bindings of Holy Wrath (14301, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 17 | Celestial Bindings of Holy Wrath (14311, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 18 | Devout Bracers (16697) | 4.9 |  |  | 3.3 | 8.2 | 8.3 | 8.3 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Netherlight Cuffs (254071) | 7.7 |  |  |  | 7.7 | 7.9 | 7.9 | top |  |
| 21 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 7.6 |  |  |  | 7.6 | 7.7 | 7.7 | top |  |
| 24 | Magister's Bindings (16683) | 3.2 |  |  | 3.3 | 6.5 | 6.7 | 6.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Ironweave Bracers (22313) | 2.6 |  |  |  | 2.6 | 2.0 | 1.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (25 of 357 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Hands (226958) | 14.3 |  |  | 3.3 | 17.6 | 17.9 | 17.9 | top, current | yes |
| 2 | Sandworm Skin Gloves (20716) | 15.8 |  |  |  | 15.8 | 16.1 | 16.1 | top |  |
| 3 | Hands of Power (13253) | 14.9 |  |  |  | 14.9 | 15.2 | 15.2 | top |  |
| 4 | Master's Gloves of Magic (10251, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 5 | Eternal Gloves of Magic (14333, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 6 | High Councillor's Gloves of Holy Wrath (10140, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 7 | Resplendent Gauntlets of Holy Wrath (14323, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 8 | Virtuous Mitts (226950) | 8.6 |  |  | 3.3 | 12.0 | 12.2 | 12.2 | top |  |
| 9 | Elegant Gloves of Magic (10214, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 10 | Celestial Handwraps of Magic (14314, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 11 | Earth Warder's Gloves (21318) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 12 | Mana Shaping Handwraps (22256) | 11.6 |  |  |  | 11.6 | 11.9 | 11.9 | top |  |
| 13 | Councillor's Gloves of Holy Wrath (10099, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 13 | Councillor's Gloves of Magic (10099, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 14 | Bonecaster's Gloves of Holy Wrath (14302, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 14 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 15 | Magister's Gloves (16684) | 8.0 |  |  | 3.3 | 11.3 | 11.5 | 11.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Radiant Gloves (254105) | 11.3 |  |  |  | 11.3 | 11.5 | 11.5 | top |  |
| 17 | Mystical Gloves of Magic (10176, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.1 | 11.1 | top |  |
| 18 | Desert Bloom Gloves (20717) | 10.8 |  |  |  | 10.8 | 11.1 | 11.1 | top |  |
| 19 | Duskwoven Gloves of Magic (10062, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 21 | Arachnidian Gloves of Magic (14294, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 22 | Devout Gloves (16692) | 6.6 |  |  | 3.3 | 9.9 | 10.1 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Dreadmist Wraps (16705) | 5.1 |  |  | 3.3 | 8.4 | 7.2 | 7.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Ironweave Gloves (22304) | 2.7 |  |  |  | 2.7 | 2.9 | 3.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (24 of 312 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 18.6 |  |  |  | 18.6 | 17.5 | 17.4 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 16.4 |  |  |  | 16.4 | 16.9 | 16.9 | top |  |
| 3 | Magician's Cord (272393) | 14.6 |  |  |  | 14.6 | 14.9 | 14.9 | top |  |
| 4 | Virtuous Cord (226954) | 10.3 |  |  | 3.3 | 13.6 | 13.9 | 13.9 | top |  |
| 5 | High Councillor's Sash of Holy Wrath (10144, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 6 | Master's Belt of Holy Wrath (10255, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 7 | Eternal Cord of Holy Wrath (14337, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 8 | Defiler's Cloth Girdle (20163) | 11.5 |  |  | 0.9 | 12.4 | 12.8 | 12.8 | top |  |
| 9 | Dreadmist Belt (16702) | 8.7 |  |  | 3.3 | 12.0 | 12.2 | 12.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Elegant Belt of Magic (10216, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 11 | Resplendent Belt of Magic (14327, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 12 | Frostwolf Cloth Belt (19090) | 11.8 |  |  |  | 11.8 | 12.1 | 12.1 | top |  |
| 13 | Virtuous Belt (226948) | 8.1 |  |  | 3.3 | 11.5 | 11.7 | 11.7 | top |  |
| 14 | Bonecaster's Belt of Holy Wrath (14304, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 14 | Bonecaster's Belt of Magic (14304, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 15 | Celestial Belt of Holy Wrath (14309, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 15 | Celestial Belt of Magic (14309, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 16 | Councillor's Sash of Magic (10103, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.1 | 11.1 | top |  |
| 17 | Mystical Belt of Magic (10180, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.1 | 11.1 | top |  |
| 18 | Magister's Belt (16685) | 7.5 |  |  | 3.3 | 10.7 | 10.9 | 11.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Opulent Belt of Magic (14286, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 20 | Arachnidian Girdle of Magic (14289, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 24 | Devout Belt (16696) | 6.6 |  |  | 3.3 | 9.8 | 10.0 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Ironweave Belt (22306) | 2.7 |  |  |  | 2.7 | 2.9 | 3.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (29 of 385 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Leggings (226956) | 18.0 |  |  | 3.3 | 21.3 | 21.7 | 21.7 | top, current | yes |
| 2 | Outrider's Silk Leggings (22747) | 20.3 |  |  |  | 20.3 | 20.8 | 20.8 | top |  |
| 3 | Skyshroud Leggings (13170) | 18.7 |  |  |  | 18.7 | 19.0 | 19.0 | top |  |
| 4 | High Councillor's Pants of Magic (10141, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 5 | Master's Leggings of Magic (10252, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 6 | Eternal Sarong of Magic (14334, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 7 | Elegant Leggings of Magic (10217, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 8 | Ghostweave Pants (14144) | 16.6 |  |  |  | 16.6 | 16.9 | 16.9 | top |  |
| 9 | Celestial Kilt of Holy Wrath (14315, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 9 | Celestial Kilt of Magic (14315, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 10 | Resplendent Sarong of Holy Wrath (14324, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 10 | Resplendent Sarong of Magic (14324, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 11 | Councillor's Pants of Holy Wrath (10101, suffix 1937) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 12 | Bonecaster's Sarong of Holy Wrath (14305, suffix 1937) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 13 | Spiritshroud Leggings (12965) | 15.3 |  |  |  | 15.3 | 15.7 | 15.7 | top |  |
| 14 | Mystical Leggings of Magic (10177, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.5 | 15.5 | top |  |
| 15 | Arachnidian Legguards of Magic (14295, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.5 | 15.5 | top |  |
| 16 | Dreadmist Leggings (16699) | 11.8 |  |  | 3.3 | 15.1 | 15.4 | 15.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Duskwoven Pants of Magic (10064, suffix 990481) | 14.7 |  |  |  | 14.7 | 14.9 | 14.9 | top |  |
| 18 | Opulent Leggings of Magic (14283, suffix 990481) | 14.7 |  |  |  | 14.7 | 14.9 | 14.9 | top |  |
| 19 | Spellshock Leggings (9484) | 14.5 |  |  |  | 14.5 | 14.7 | 14.8 | top |  |
| 20 | Trousers of the Ebon Giant (280066) | 14.1 |  |  |  | 14.1 | 14.5 | 14.5 | top |  |
| 21 | The Postmaster's Trousers (13389) | 12.5 |  |  | 1.6 | 14.1 | 14.4 | 14.5 | set partner |  |
| 22 | Gaea's Leggings of Magic (14274, suffix 990496) | 14.2 |  |  |  | 14.2 | 14.4 | 14.4 | top |  |
| 24 | Virtuous Skirt (226946) | 10.7 |  |  | 3.3 | 14.0 | 14.3 | 14.3 | set partner |  |
| 26 | Magister's Leggings (16687) | 10.5 |  |  | 3.3 | 13.8 | 12.8 | 12.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Devout Skirt (16694) | 9.9 |  |  | 3.3 | 13.2 | 13.5 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Necropile Leggings (14632) | 9.4 |  |  | 3.1 | 12.6 | 12.9 | 12.9 | set partner |  |
| 51 | Ironweave Pants (22303) | 4.8 |  |  |  | 4.8 | 3.6 | 3.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (26 of 359 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Slippers (226959) | 16.1 |  |  | 3.3 | 19.5 | 19.8 | 19.8 | top, current | yes |
| 2 | Master's Boots of Magic (10247, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 3 | Necropile Boots (14631) | 10.3 |  |  | 3.1 | 13.5 | 13.7 | 13.7 | top |  |
| 4 | Omnicast Boots (11822) | 13.1 |  |  |  | 13.1 | 13.4 | 13.4 | top |  |
| 5 | Venomspew Footpads (275606) | 13.0 |  |  |  | 13.0 | 13.2 | 13.2 | top |  |
| 6 | High Councillor's Boots of Holy Wrath (10137, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 7 | Eternal Boots of Holy Wrath (14329, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 8 | Dragonrider Boots (18102) | 12.5 |  |  |  | 12.5 | 12.8 | 12.8 | top |  |
| 9 | Virtuous Sandals (226952) | 9.1 |  |  | 3.3 | 12.4 | 12.7 | 12.7 | top |  |
| 10 | Magister's Boots (16682) | 9.1 |  |  | 3.3 | 12.3 | 12.6 | 12.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Elegant Boots of Magic (10211, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 12 | Celestial Slippers of Magic (14310, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 13 | Resplendent Boots of Magic (14319, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 14 | Councillor's Boots of Holy Wrath (10095, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 14 | Councillor's Boots of Magic (10095, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 15 | Dreadmist Sandals (16704) | 7.9 |  |  | 3.3 | 11.1 | 11.4 | 11.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mystical Boots of Magic (10179, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.1 | 11.1 | top |  |
| 17 | Bonecaster's Boots of Magic (14299, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.1 | 11.1 | top |  |
| 18 | Radiant Sandals (254117) | 10.8 |  |  |  | 10.8 | 10.9 | 11.0 | top |  |
| 19 | Wolfrunner Shoes (13101) | 10.6 |  |  |  | 10.6 | 10.8 | 10.8 | top |  |
| 22 | Arachnidian Footpads of Magic (14290, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 24 | The Postmaster's Treads (13391) | 8.5 |  |  | 1.6 | 10.2 | 10.4 | 10.4 | set partner |  |
| 25 | Devout Sandals (16691) | 6.1 |  |  | 3.3 | 9.4 | 9.6 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Defiler's Cloth Boots (20159) | 8.4 |  |  | 0.9 | 9.4 | 9.6 | 9.6 | set partner |  |
| 43 | Stormcloth Boots (10039) | 4.7 |  |  |  | 4.7 | 4.9 | 4.9 | unvalued: set not in the sim |  |
| 47 | Ironweave Boots (22311) | 3.9 |  |  |  | 3.9 | 2.7 | 2.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## finger (22 of 598 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Maiden's Circle (13001) | 11.6 |  |  |  | 11.6 | 11.8 | 11.8 | top, current | yes |
| 2 | Eye of Orgrimmar (12545) | 11.2 |  |  |  | 11.2 | 11.4 | 11.4 | top |  |
| 3 | The Postmaster's Seal (13392) | 9.2 |  |  | 1.6 | 10.9 | 11.1 | 11.1 | top |  |
| 4 | Jereman's Bauble (275738) | 10.8 |  |  |  | 10.8 | 11.0 | 10.9 | top, current | yes |
| 5 | Band of the Damned (276073) | 10.6 |  |  |  | 10.6 | 10.8 | 10.8 | top |  |
| 6 | Don Mauricio's Band of Domination (22433) | 9.0 |  |  |  | 9.0 | 9.3 | 9.4 | top |  |
| 7 | Rune Band of Wizardry (22339) | 8.9 |  |  |  | 8.9 | 7.6 | 7.5 | top |  |
| 8 | Advisor's Ring (19518) | 8.7 |  |  |  | 8.7 | 8.9 | 8.9 | top |  |
| 9 | Blood of the Martyr (17045) | 8.5 |  |  |  | 8.5 | 8.7 | 8.7 | top |  |
| 10 | Deep Rooted Ring (19109) | 8.5 |  |  |  | 8.5 | 8.7 | 8.7 | top |  |
| 11 | Channeler's Ring (272406) | 8.7 |  |  |  | 8.7 | 7.4 | 7.3 | top |  |
| 12 | Fordring's Seal (16058) | 7.7 |  |  |  | 7.7 | 7.8 | 7.8 | top |  |
| 13 | Band of Mending (22334) | 7.5 |  |  |  | 7.5 | 7.7 | 7.7 | top |  |
| 14 | Advisor's Ring (19519) | 7.5 |  |  |  | 7.5 | 7.7 | 7.7 | top |  |
| 15 | Seal of Rivendare (13345) | 7.0 |  |  |  | 7.0 | 7.2 | 7.2 | top |  |
| 16 | Blessed Band of Light (272407) | 6.8 |  |  |  | 6.8 | 7.0 | 7.0 | top |  |
| 17 | Cyclopean Band (11824) | 6.8 |  |  |  | 6.8 | 7.0 | 7.0 | top |  |
| 18 | Runed Ring of the Owl (862, suffix 778) | 6.3 |  |  |  | 6.3 | 6.4 | 6.4 | top |  |
| 19 | Lagrave's Seal (12038) | 6.3 |  |  |  | 6.3 | 6.4 | 6.4 | top |  |
| 20 | Opal Ring of the Elder (11980, suffix 990397) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 68 | Signet of the Soulless Rider (284102) | 1.8 |  |  |  | 1.8 | 1.2 | 1.1 | unvalued: set not in the sim |  |
| 124 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (55 of 107 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 9.8 | 0.9 |  |  | 10.7 | 10.8 | 10.8 | top, current | yes |
| 3 | Briarwood Reed (12930) | 8.2 |  |  |  | 8.2 | 8.3 | 8.3 | top |  |
| 4 | Zarla's Snack Pouch (276744) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 5 | Eye of the Beast (13968) | 2.6 | 3.1 |  |  | 5.7 | 5.9 | 5.9 | top |  |
| 6 | Blackhand's Breadth (13965) | 2.6 | 3.1 |  |  | 5.7 | 5.9 | 5.9 | top |  |
| 7 | Jewel of the Guard Captain (270225) | 5.7 |  |  |  | 5.7 | 5.8 | 5.8 | top |  |
| 8 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 9 | Draconic Infused Emblem (22268) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 10 | Smokey's Lighter (13171) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 12 | Serenity Field (272439) | 3.8 | 0.6 |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 13 | Royal Seal of Eldre'Thalas (18469) | 3.8 |  |  |  | 3.8 | 3.9 | 3.9 | top |  |
| 14 | Bolt's Charged Eyeball (280032) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 15 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 16 | Second Wind (11819) | 2.7 | 0.8 |  |  | 3.5 | 3.6 | 3.6 | top |  |
| 17 | Uther's Strength (11302) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | top |  |
| 18 | Burst of Knowledge (11832) | 1.5 | 0.6 |  |  | 2.1 | 2.1 | 2.1 | top |  |
| 19 | Smolderweb's Eye (13213) | 1.5 |  |  |  | 1.5 | 0.2 | 0.0 | top |  |
| 20 | Ankh of Life (1713) | 1.4 |  |  |  | 1.4 | 1.5 | 1.5 | top, unvalued: unmodelled use |  |
| 21 | Linken's Boomerang (11905) | 0.0 | 1.5 |  |  | 1.5 | 1.5 | 1.5 | top |  |
| 29 | Cannonball Runner (13382) | 0.8 |  |  |  | 0.8 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 30 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 32 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 38 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (36 of 538 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 56.3 |  |  |  | 56.3 | 57.5 | 57.6 | top, top two-hand |  |
| 2 | Headmaster's Charge (13937) | 52.6 | 1.3 |  |  | 53.9 | 54.8 | 54.9 | top, top two-hand |  |
| 3 | Hand of Edward the Odd (2243) | 52.3 |  |  |  | 52.3 | 53.2 | 53.2 | top, top one-hand, current | yes |
| 4 | Mindfang (20214) | 50.9 |  |  |  | 50.9 | 51.9 | 51.9 | top, top one-hand |  |
| 5 | Rod of the Ogre Magi (18534) | 46.9 |  |  |  | 46.9 | 47.9 | 47.9 | top, top two-hand |  |
| 6 | Whiteout Staff (19101) | 45.3 |  |  |  | 45.3 | 46.1 | 46.1 | top, top two-hand |  |
| 7 | Stoneflower Staff (18353) | 44.6 |  |  |  | 44.6 | 45.4 | 45.5 | top, top two-hand |  |
| 8 | Nanaya's Control Spire (280023) | 44.3 |  |  |  | 44.3 | 45.1 | 45.1 | top, top two-hand |  |
| 9 | Lord Valthalak's Staff of Command (22335) | 44.9 |  |  |  | 44.9 | 44.3 | 44.2 | top, top two-hand |  |
| 10 | Trindlehaven Staff (13161) | 43.7 |  |  |  | 43.7 | 44.5 | 44.5 | top, top two-hand |  |
| 11 | Hand of the Zealous (276397) | 43.1 |  |  |  | 43.1 | 44.0 | 44.0 | top, top two-hand |  |
| 12 | Staff of Sorrow (280082) | 43.2 |  |  |  | 43.2 | 41.8 | 41.6 | top, top two-hand |  |
| 13 | Dancing Sliver (15854) | 42.5 |  |  |  | 42.5 | 43.2 | 43.2 | top, top two-hand |  |
| 14 | Darkspear Insurgent's Spellblade (272083) | 41.9 |  |  |  | 41.9 | 42.6 | 42.6 | top, top one-hand |  |
| 15 | Witchblade (13964) | 41.0 |  |  |  | 41.0 | 41.7 | 41.7 | top, top one-hand |  |
| 16 | Blade of Eternal Darkness (17780) | 33.8 | 6.8 |  |  | 40.7 | 41.2 | 41.2 | top, top one-hand |  |
| 17 | Wisepaw Totem (274420) | 40.3 |  |  |  | 40.3 | 41.1 | 41.1 | top |  |
| 18 | Elderwild Construction Hammer (281586) | 39.5 |  |  |  | 39.5 | 40.1 | 40.1 | top, top one-hand |  |
| 19 | Grove Subjugator's Blade (287034) | 38.7 |  |  |  | 38.7 | 39.5 | 39.5 | top, top one-hand |  |
| 20 | Spire of the Stoneshaper (12532) | 38.3 |  |  |  | 38.3 | 39.0 | 39.1 | top, unvalued: unmodelled use |  |
| 21 | Mastersmith's Hammer (18048) | 39.0 |  |  |  | 39.0 | 38.2 | 38.1 | top, top one-hand |  |
| 23 | Energetic Rod (18321) | 37.9 |  |  |  | 37.9 | 38.4 | 38.5 | top one-hand |  |
| 25 | Blood-Etched Blade (11922) | 36.5 |  |  |  | 36.5 | 37.0 | 37.1 | top one-hand |  |
| 77 | The Unstoppable Force (19323) | 5.9 |  |  |  | 5.9 | 6.3 | 6.4 | unvalued: unmodelled chance on hit |  |
| 107 | Fist of Stone (17733) | 1.0 |  |  |  | 1.0 | 1.1 | 1.1 | unvalued: unmodelled chance on hit |  |
| 134 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 141 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 142 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 143 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 145 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 151 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 157 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 161 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 167 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 177 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 178 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (23 of 527 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 15.8 |  |  |  | 15.8 | 16.1 | 16.1 | top, current | yes |
| 2 | Spirit of Aquementas (11904) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 3 | Tome of the Lost (22253) | 11.2 |  |  |  | 11.2 | 11.4 | 11.5 | top |  |
| 4 | Obsidian Bauble (18316) | 10.9 |  |  |  | 10.9 | 11.2 | 11.2 | top |  |
| 5 | High Councillor's Scepter of Magic (15941, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 6 | Master's Rod of Magic (15942, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 7 | Eternal Rod of Magic (15989, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 8 | Elegant Scepter of Magic (15940, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 9 | Bonecaster's Star of Magic (15986, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 10 | Astral Orb of Magic (15987, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 11 | Resplendent Orb of Magic (15988, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 12 | Mystical Orb of Holy Wrath (15938, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 13 | Councillor's Scepter of Holy Wrath (15939, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 14 | Opulent Scepter of Holy Wrath (15984, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 15 | Arachnidian Branch of Holy Wrath (15985, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 16 | Abjurer's Crystal of Holy Wrath (9944, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 17 | Duskwoven Branch of Holy Wrath (15936, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 18 | Glowing Black Orb (20694) | 8.1 |  |  |  | 8.1 | 8.3 | 8.3 | top |  |
| 19 | Lei of the Lifegiver (19312) | 7.9 |  |  |  | 7.9 | 8.1 | 8.1 | top |  |
| 21 | Bloodwoven Rod of Magic (15982, suffix 990205) | 7.6 |  |  |  | 7.6 | 7.7 | 7.7 | top |  |
| 32 | Book of the Dead (13353) | 5.5 |  |  |  | 5.5 | 5.7 | 5.7 | unvalued: unmodelled use |  |
| 44 | Lapidis Tankard of Tidesippe (4696) | 2.7 |  |  |  | 2.7 | 2.8 | 2.8 | unvalued: unmodelled use |  |
| 61 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (21 of 174 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bonecreeper Stylus (13938) | 6.8 |  |  |  | 6.8 | 6.9 | 6.9 | top |  |
| 2 | Ritssyn's Wand of Bad Mojo (22408) | 6.2 |  |  |  | 6.2 | 6.3 | 6.3 | top, current |  |
| 3 | Oblivion's Touch (18761) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 4 | Lunar Wand of Magic (15283, suffix 990144) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 5 | Glowstar Rod of Magic (15281, suffix 990148) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 6 | Dragon Finger of Magic (15282, suffix 990148) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 7 | Lethtendris's Wand (18301) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 8 | Greater Eternal Wand (249237) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 9 | Torch of Light (279246) | 4.6 |  |  |  | 4.6 | 4.7 | 4.7 | top |  |
| 10 | Felflick's Fire Flicker (275837) | 4.5 |  |  |  | 4.5 | 4.6 | 4.6 | top |  |
| 11 | Ivory Wand of Holy Wrath (15279, suffix 1919) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | top |  |
| 12 | Wizard's Hand of Holy Wrath (15280, suffix 1919) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | top |  |
| 13 | Lesser Eternal Wand (249232) | 4.4 |  |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 14 | Wand of Eternal Light (22254) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | top |  |
| 15 | Noxious Shooter (17745) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | top |  |
| 16 | Tidesong Wand (276735) | 2.1 |  |  |  | 2.1 | 2.2 | 2.2 | top |  |
| 17 | Sparklance Wand (280031) | 1.8 |  |  |  | 1.8 | 1.9 | 1.9 | top |  |
| 18 | Skul's Ghastly Touch (13396) | 1.4 |  |  |  | 1.4 | 1.5 | 1.5 | top |  |
| 19 | Stormrager (16997) | 1.1 |  |  |  | 1.1 | 1.2 | 1.2 | top |  |
| 20 | Satyr's Touch (287036) | 1.1 |  |  |  | 1.1 | 0.5 | 0.4 | top |  |
| 21 | Nature's Breath (19118) | 1.1 |  |  |  | 1.1 | 1.1 | 1.1 | top |  |

