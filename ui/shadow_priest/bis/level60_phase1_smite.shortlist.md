# Shortlist: smite

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a01774d69042e0d04cd0`, in 59s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 2.1% (below 16% spell hit).

Final set: spell hit 2.1% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 2.7602, Hit 1.6122, SpellPower 0.5479, SpellDamage 0.5479, HolyPower 0.4443, MP5 0.2028
- below 16% spell hit: Crit 2.8680, SpellPower 0.5560, SpellDamage 0.5560, HolyPower 0.4479, MP5 0.1800, Hit 0.1616
- above 16% spell hit: Crit 2.8981, SpellPower 0.5561, SpellDamage 0.5561, HolyPower 0.4479, MP5 0.1858, Intellect 0.1602

## head (31 of 383 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 22.1 |  |  | 3.3 | 25.4 | 25.4 | 25.5 | top, current | yes |
| 2 | Crown of Conviction (280924) | 20.3 |  |  | 2.3 | 22.6 | 20.9 | 20.8 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Spellweaver's Turban (22267) | 21.3 |  |  |  | 21.3 | 20.0 | 19.9 | top |  |
| 4 | Crown of the Hollow Queen (278615) | 20.1 |  |  |  | 20.1 | 20.2 | 20.2 | top |  |
| 5 | Crimson Felt Hat (18727) | 19.7 |  |  |  | 19.7 | 19.7 | 19.8 | top |  |
| 6 | Master's Hat of Magic (10250, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 7 | Eternal Crown of Magic (14332, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 8 | High Councillor's Circlet of Magic (10139, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 9 | Celestial Crown of Magic (14312, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 10 | Resplendent Circlet of Magic (14322, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 11 | Virtuous Crown (226947) | 14.2 |  |  | 3.3 | 17.5 | 17.4 | 17.5 | top |  |
| 12 | Dreadmist Mask (16698) | 13.6 |  |  | 3.3 | 16.9 | 16.6 | 16.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Elegant Circlet of Holy Wrath (10219, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 13 | Elegant Circlet of Magic (10219, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | top |  |
| 14 | Bonecaster's Crown of Holy Wrath (14307, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 14 | Bonecaster's Crown of Magic (14307, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | top |  |
| 15 | Councillor's Circlet of Holy Wrath (10097, suffix 1937) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top |  |
| 15 | Councillor's Circlet of Magic (10097, suffix 990527) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 16 | The Postmaster's Band (13390) | 14.1 |  |  | 1.7 | 15.8 | 15.5 | 15.6 | top |  |
| 17 | Mystical Headwrap of Magic (10175, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.6 | 15.6 | top |  |
| 18 | Arachnidian Circlet of Magic (14293, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.6 | 15.6 | top |  |
| 19 | Opulent Crown of Magic (14281, suffix 990481) | 14.8 |  |  |  | 14.8 | 15.0 | 15.0 | top |  |
| 20 | Spellpower Goggles Xtreme Plus (15999) | 14.8 |  |  |  | 14.8 | 15.0 | 15.0 | top |  |
| 21 | Cowl of Dark Ambition (280072) | 14.8 |  |  |  | 14.8 | 14.8 | 14.9 | top |  |
| 22 | Magister's Crown (16686) | 11.5 |  |  | 3.3 | 14.8 | 14.5 | 14.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Halo of Conviction (280918) | 13.0 |  |  | 1.6 | 14.6 | 14.4 | 14.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 29 | Devout Crown (16693) | 10.3 |  |  | 3.3 | 13.6 | 13.2 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Ironweave Cowl (22302) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 45 | Halo of Transcendence (16921) | 8.0 |  |  |  | 8.0 | 7.5 | 7.6 | unvalued: Vestments of Transcendence: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (22 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Orb of the Darkmoon (19426) | 13.4 |  |  |  | 13.4 | 13.6 | 13.6 | top, current | yes |
| 2 | Lady Maye's Pendant (14558) | 9.6 |  |  |  | 9.6 | 9.5 | 9.5 | top |  |
| 3 | Beads of Ogre Mojo (22149) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 4 | Conqueror's Pendant (270126) | 9.2 |  |  |  | 9.2 | 9.2 | 9.2 | top |  |
| 5 | Archlight Talisman (15856) | 8.5 |  |  |  | 8.5 | 8.5 | 8.6 | top |  |
| 6 | Demon Worshipper's Necklace (287035) | 8.3 |  |  |  | 8.3 | 8.2 | 8.2 | top |  |
| 7 | Nacreous Shell Necklace (22403) | 8.1 |  |  |  | 8.1 | 6.7 | 6.5 | top |  |
| 8 | Museum Keeper's Chain (281636) | 8.1 |  |  |  | 8.1 | 8.0 | 8.1 | top |  |
| 9 | Illegible Dogtags (274384) | 8.0 |  |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 10 | Jeweled Amulet of Cainwyn (1443) | 7.7 |  |  |  | 7.7 | 7.4 | 7.4 | top |  |
| 11 | Animated Chain Necklace (18723) | 7.2 |  |  |  | 7.2 | 7.2 | 7.2 | top |  |
| 12 | Whisperchain Amulet (278453) | 6.9 |  |  |  | 6.9 | 7.1 | 7.1 | top |  |
| 13 | Courier's Clasp (279833) | 7.0 |  |  |  | 7.0 | 6.9 | 6.9 | top |  |
| 14 | Braided Seer Stones (282019) | 6.7 |  |  |  | 6.7 | 6.7 | 6.8 | top |  |
| 15 | Frost's Whisper Pendant (281281) | 6.6 |  |  |  | 6.6 | 6.7 | 6.7 | top |  |
| 16 | Emberfury Talisman (12929) | 6.3 |  |  |  | 6.3 | 6.5 | 6.5 | top |  |
| 17 | Elder Magus Pendant (18397) | 6.4 |  |  |  | 6.4 | 6.3 | 6.3 | top |  |
| 18 | Prismatic Pendant of the Elder (12048, suffix 990397) | 6.2 |  |  |  | 6.2 | 6.1 | 6.1 | top |  |
| 19 | Feardred's Cleansed Amulet (259892) | 5.9 |  |  |  | 5.9 | 5.9 | 6.0 | top |  |
| 21 | Granite Necklace of the Elder (12036, suffix 990406) | 5.9 |  |  |  | 5.9 | 5.8 | 5.8 | top |  |
| 22 | Jungle Necklace of the Elder (12046, suffix 990406) | 5.9 |  |  |  | 5.9 | 5.8 | 5.8 | top |  |
| 57 | Lei of Lilies (1315) | 2.2 |  |  |  | 2.2 | 2.1 | 2.2 | unvalued: unmodelled use |  |

## shoulder (28 of 353 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 20.1 |  |  |  | 20.1 | 20.3 | 20.3 | top, current | yes |
| 2 | Virtuous Epaulets (226955) | 14.4 |  |  | 3.3 | 17.7 | 16.3 | 16.2 | top |  |
| 3 | Dreamless Sky Epaulets (278441) | 16.1 |  |  |  | 16.1 | 14.6 | 14.5 | top |  |
| 4 | Mantle of Conviction (280923) | 12.9 |  |  | 2.3 | 15.2 | 13.7 | 13.6 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 5 | Argent Shoulders (19059) | 14.6 |  |  |  | 14.6 | 14.7 | 14.7 | top |  |
| 6 | Mantle of the Timbermaw (19050) | 14.3 |  |  |  | 14.3 | 14.4 | 14.4 | top |  |
| 7 | Master's Mantle of Magic (10253, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 8 | Eternal Spaulders of Magic (14335, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 9 | Burial Shawl (18681) | 13.8 |  |  |  | 13.8 | 13.8 | 13.8 | top |  |
| 10 | High Councillor's Mantle of Holy Wrath (10142, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 11 | Elegant Mantle of Holy Wrath (10210, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 12 | Resplendent Epaulets of Holy Wrath (14325, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 13 | Pauldrons of Conviction (280917) | 10.9 |  |  | 1.6 | 12.5 | 12.4 | 12.5 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 14 | Dreadmist Mantle (16701) | 9.0 |  |  | 3.3 | 12.3 | 12.3 | 12.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Celestial Pauldrons of Magic (14316, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 16 | Mantle of Conviction (273922) | 11.9 |  |  |  | 11.9 | 10.5 | 10.5 | top |  |
| 17 | Defiler's Epaulets (20176) | 10.9 |  |  | 1.0 | 11.8 | 11.7 | 11.7 | top |  |
| 18 | Darkspear Shoulderpads (272103) | 11.7 |  |  |  | 11.7 | 11.5 | 11.5 | top |  |
| 19 | Necropile Mantle (14633) | 8.5 |  |  | 3.2 | 11.7 | 11.6 | 11.7 | top |  |
| 20 | Councillor's Shoulders of Magic (10100, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 21 | Mystical Mantle of Magic (10172, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 22 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 23 | Thuzadin Mantle (22412) | 11.7 |  |  |  | 11.7 | 11.6 | 11.6 | top |  |
| 24 | Magister's Mantle (16689) | 8.4 |  |  | 3.3 | 11.7 | 11.4 | 11.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Virtuous Mantle (226951) | 8.0 |  |  | 3.3 | 11.2 | 11.1 | 11.1 | set partner |  |
| 32 | Devout Mantle (16695) | 7.1 |  |  | 3.3 | 10.4 | 10.0 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Ironweave Mantle (22305) | 7.4 |  |  |  | 7.4 | 7.3 | 7.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 61 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (21 of 935 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 13.7 |  |  |  | 13.7 | 12.1 | 12.0 | top, current | yes |
| 2 | Sapphiron Drape (17078) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 3 | Arcanoweave Cloak (272411) | 11.8 |  |  |  | 11.8 | 10.3 | 10.2 | top |  |
| 4 | Amplifying Cloak (18350) | 10.0 |  |  |  | 10.0 | 10.0 | 10.0 | top |  |
| 5 | Master's Cloak of Magic (10249, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 6 | Adventurer's Cape of Magic (10258, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 7 | Masterwork Cape of Magic (10267, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 8 | Supreme Cape of Magic (15437, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 9 | Shroud of Vitality (278317) | 9.8 |  |  |  | 9.8 | 9.7 | 9.8 | top |  |
| 10 | Hide of the Wild (18510) | 9.6 |  |  |  | 9.6 | 9.6 | 9.7 | top |  |
| 11 | Spritecaster Cape (11623) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | top |  |
| 12 | Shroud of the Exile (15421) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | top |  |
| 13 | High Councillor's Cloak of Holy Wrath (10138, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 14 | Mighty Cloak of Holy Wrath (10148, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 15 | Mercurial Cloak of Holy Wrath (10159, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 16 | Elegant Cloak of Holy Wrath (10212, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 17 | Nightshade Cloak of Holy Wrath (10224, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 18 | Eternal Cloak of Holy Wrath (14331, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 19 | Magnificent Cloak of Holy Wrath (15671, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 20 | Triumphant Cloak of Holy Wrath (15681, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 106 | Horseman's Unyielding Shroud (284100) | 0.4 |  |  |  | 0.4 | 0.4 | 0.5 | unvalued: set not in the sim |  |

## chest (31 of 836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Garb of Conviction (280919) | 18.7 |  |  | 2.3 | 21.1 | 18.7 | 18.4 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 2 | Robe of Withered Boughs (278236) | 20.0 |  |  |  | 20.0 | 20.1 | 20.1 | top, current | yes |
| 3 | Master's Vest of Magic (10246, suffix 990589) | 18.6 |  |  |  | 18.6 | 18.9 | 18.9 | top |  |
| 4 | Master's Robe of Magic (10254, suffix 990589) | 18.6 |  |  |  | 18.6 | 18.9 | 18.9 | top |  |
| 5 | Eternal Chestguard of Magic (14328, suffix 990589) | 18.6 |  |  |  | 18.6 | 18.9 | 18.9 | top |  |
| 6 | Eternal Wraps of Magic (14336, suffix 990589) | 18.6 |  |  |  | 18.6 | 18.9 | 18.9 | top |  |
| 7 | High Councillor's Tunic of Magic (10135, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 8 | High Councillor's Robe of Magic (10143, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 9 | Resplendent Tunic of Magic (14318, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 10 | Resplendent Robes of Magic (14326, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 11 | Robe of Everlasting Night (18385) | 18.0 |  |  |  | 18.0 | 18.0 | 18.1 | top |  |
| 12 | Elegant Robes of Magic (10215, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 13 | Elegant Tunic of Magic (10218, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 14 | Celestial Tunic of Magic (14308, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 15 | Celestial Silk Robes of Magic (14317, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 16 | Alanna's Embrace (13314) | 17.3 |  |  |  | 17.3 | 17.3 | 17.4 | top |  |
| 17 | Councillor's Robes of Holy Wrath (10102, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 17 | Councillor's Robes of Magic (10102, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | top |  |
| 18 | Councillor's Tunic of Magic (10104, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | top |  |
| 19 | Bonecaster's Shroud of Holy Wrath (14303, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 19 | Bonecaster's Shroud of Magic (14303, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | top |  |
| 20 | Bonecaster's Vest of Holy Wrath (14306, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 20 | Bonecaster's Vest of Magic (14306, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | top |  |
| 21 | The Postmaster's Tunic (13388) | 15.0 |  |  | 1.7 | 16.6 | 16.5 | 16.5 | top |  |
| 27 | Robes of Conviction (280912) | 14.4 |  |  | 1.6 | 16.0 | 16.0 | 16.1 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 28 | Magister's Robes (16688) | 12.7 |  |  | 3.3 | 16.0 | 15.7 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Necropile Robe (14626) | 12.5 |  |  | 3.2 | 15.7 | 15.6 | 15.7 | set partner |  |
| 47 | Devout Robe (16690) | 10.3 |  |  | 3.3 | 13.6 | 13.2 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Dreadmist Robe (16700) | 5.9 |  |  | 3.3 | 9.2 | 8.9 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Ironweave Robe (22301) | 3.7 |  |  |  | 3.7 | 3.6 | 3.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (23 of 308 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 14.6 |  |  |  | 14.6 | 14.6 | 14.6 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 13.0 |  |  |  | 13.0 | 13.0 | 13.1 | top |  |
| 3 | Moonwake Bands (278210) | 11.8 |  |  |  | 11.8 | 11.7 | 11.7 | top |  |
| 4 | Virtuous Wraps (226953) | 7.8 |  |  | 3.3 | 11.1 | 10.9 | 11.0 | top |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 8 | Virtuous Bracers (226949) | 6.5 |  |  | 3.3 | 9.7 | 9.6 | 9.7 | top |  |
| 9 | Necropile Cuffs (14629) | 6.1 |  |  | 3.2 | 9.3 | 9.2 | 9.2 | top |  |
| 10 | Sublime Wristguards (18497) | 9.2 |  |  |  | 9.2 | 9.2 | 9.2 | top |  |
| 11 | Elegant Bracers of Holy Wrath (10213, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 12 | Resplendent Bracelets of Holy Wrath (14320, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 13 | Dreadmist Bracers (16703) | 5.6 |  |  | 3.3 | 8.9 | 8.7 | 8.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Mardenholde Armbands (278570) | 8.7 |  |  |  | 8.7 | 8.6 | 8.7 | top |  |
| 15 | Councillor's Cuffs of Holy Wrath (10096, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 16 | Mystical Bracers of Holy Wrath (10173, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 17 | Bonecaster's Bindings of Holy Wrath (14301, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 18 | Celestial Bindings of Holy Wrath (14311, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 19 | Devout Bracers (16697) | 5.1 |  |  | 3.3 | 8.3 | 8.2 | 8.3 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Netherlight Cuffs (254071) | 7.8 |  |  |  | 7.8 | 7.8 | 7.8 | top |  |
| 22 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 7.7 |  |  |  | 7.7 | 7.8 | 7.8 | top |  |
| 26 | Magister's Bindings (16683) | 3.4 |  |  | 3.3 | 6.7 | 6.5 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Ironweave Bracers (22313) | 2.6 |  |  |  | 2.6 | 1.8 | 1.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (26 of 362 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Hands (226958) | 14.5 |  |  | 3.3 | 17.8 | 17.7 | 17.8 | top, current | yes |
| 2 | Sandworm Skin Gloves (20716) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 3 | Hands of Power (13253) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 4 | Master's Gloves of Magic (10251, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 5 | Eternal Gloves of Magic (14333, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 6 | High Councillor's Gloves of Holy Wrath (10140, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 7 | Resplendent Gauntlets of Holy Wrath (14323, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 8 | Gloves of Conviction (280920) | 9.9 |  |  | 2.3 | 12.2 | 12.3 | 12.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 9 | Elegant Gloves of Magic (10214, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 10 | Celestial Handwraps of Magic (14314, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 11 | Earth Warder's Gloves (21318) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 12 | Virtuous Mitts (226950) | 8.9 |  |  | 3.3 | 12.1 | 11.9 | 12.0 | top |  |
| 13 | Mana Shaping Handwraps (22256) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | top |  |
| 14 | Councillor's Gloves of Holy Wrath (10099, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top |  |
| 14 | Councillor's Gloves of Magic (10099, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 15 | Bonecaster's Gloves of Holy Wrath (14302, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top |  |
| 15 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 16 | Magister's Gloves (16684) | 8.3 |  |  | 3.3 | 11.6 | 11.3 | 11.4 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Radiant Gloves (254105) | 11.5 |  |  |  | 11.5 | 11.3 | 11.4 | top |  |
| 18 | Last Seer's Handwraps (278508) | 11.4 |  |  |  | 11.4 | 11.1 | 11.2 | top |  |
| 19 | Mystical Gloves of Magic (10176, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 20 | Desert Bloom Gloves (20717) | 11.0 |  |  |  | 11.0 | 11.0 | 11.0 | top |  |
| 21 | Handguards of Conviction (280913) | 9.1 |  |  | 1.6 | 10.7 | 10.4 | 10.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 25 | Devout Gloves (16692) | 6.9 |  |  | 3.3 | 10.1 | 9.9 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Dreadmist Wraps (16705) | 5.3 |  |  | 3.3 | 8.6 | 7.0 | 6.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Ironweave Gloves (22304) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (24 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 19.1 |  |  |  | 19.1 | 17.5 | 17.4 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 16.8 |  |  |  | 16.8 | 16.9 | 16.9 | top |  |
| 3 | Magician's Cord (272393) | 14.9 |  |  |  | 14.9 | 14.8 | 14.8 | top |  |
| 4 | Belt of Restorative Gales (278272) | 14.6 |  |  |  | 14.6 | 14.4 | 14.5 | top |  |
| 5 | Virtuous Cord (226954) | 10.5 |  |  | 3.3 | 13.8 | 13.6 | 13.7 | top |  |
| 6 | High Councillor's Sash of Holy Wrath (10144, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 7 | Master's Belt of Holy Wrath (10255, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 8 | Eternal Cord of Holy Wrath (14337, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 9 | Defiler's Cloth Girdle (20163) | 11.7 |  |  | 1.0 | 12.6 | 12.8 | 12.9 | top |  |
| 10 | Webwoven Sash (278659) | 12.3 |  |  |  | 12.3 | 10.8 | 10.7 | top |  |
| 11 | Elegant Belt of Magic (10216, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 12 | Resplendent Belt of Magic (14327, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 13 | Dreadmist Belt (16702) | 8.9 |  |  | 3.3 | 12.2 | 12.1 | 12.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Frostwolf Cloth Belt (19090) | 11.9 |  |  |  | 11.9 | 12.0 | 12.0 | top |  |
| 15 | Bonecaster's Belt of Holy Wrath (14304, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top |  |
| 15 | Bonecaster's Belt of Magic (14304, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 16 | Celestial Belt of Holy Wrath (14309, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top |  |
| 16 | Celestial Belt of Magic (14309, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 17 | Virtuous Belt (226948) | 8.4 |  |  | 3.3 | 11.6 | 11.4 | 11.5 | top |  |
| 18 | Councillor's Sash of Magic (10103, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 19 | Mystical Belt of Magic (10180, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 20 | Magister's Belt (16685) | 7.8 |  |  | 3.3 | 11.1 | 10.8 | 10.9 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Devout Belt (16696) | 6.9 |  |  | 3.3 | 10.2 | 9.9 | 9.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Ironweave Belt (22306) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (32 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Leggings (226956) | 18.3 |  |  | 3.3 | 21.5 | 21.5 | 21.5 | top, current | yes |
| 2 | Moonscribe Trousers (278520) | 21.4 |  |  |  | 21.4 | 21.1 | 21.2 | top |  |
| 3 | Outrider's Silk Leggings (22747) | 20.6 |  |  |  | 20.6 | 20.5 | 20.6 | top |  |
| 4 | Wildweave Pants (278389) | 20.4 |  |  |  | 20.4 | 18.9 | 18.8 | top |  |
| 5 | Pants of Conviction (280922) | 17.0 |  |  | 2.3 | 19.3 | 19.3 | 19.4 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Skyshroud Leggings (13170) | 18.8 |  |  |  | 18.8 | 19.0 | 19.0 | top |  |
| 7 | High Councillor's Pants of Magic (10141, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 8 | Master's Leggings of Magic (10252, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 9 | Eternal Sarong of Magic (14334, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.3 | 18.4 | top |  |
| 10 | Elegant Leggings of Magic (10217, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 11 | Dreadspun Legwraps (278934) | 17.4 |  |  |  | 17.4 | 17.6 | 17.7 | top |  |
| 12 | Ghostweave Pants (14144) | 16.8 |  |  |  | 16.8 | 16.8 | 16.9 | top |  |
| 13 | Celestial Kilt of Holy Wrath (14315, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 13 | Celestial Kilt of Magic (14315, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | top |  |
| 14 | Resplendent Sarong of Holy Wrath (14324, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 14 | Resplendent Sarong of Magic (14324, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.7 | 16.7 | top |  |
| 15 | Councillor's Pants of Holy Wrath (10101, suffix 1937) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top |  |
| 15 | Councillor's Pants of Magic (10101, suffix 990527) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 16 | Bonecaster's Sarong of Holy Wrath (14305, suffix 1937) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top |  |
| 16 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 17 | Pants of Conviction (273920) | 16.0 |  |  |  | 16.0 | 15.9 | 16.0 | top |  |
| 18 | Spiritshroud Leggings (12965) | 15.6 |  |  |  | 15.6 | 15.4 | 15.5 | top |  |
| 19 | Mystical Leggings of Magic (10177, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.6 | 15.6 | top |  |
| 20 | Arachnidian Legguards of Magic (14295, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.6 | 15.6 | top |  |
| 21 | Dreadmist Leggings (16699) | 12.1 |  |  | 3.3 | 15.4 | 15.2 | 15.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | The Postmaster's Trousers (13389) | 12.8 |  |  | 1.7 | 14.5 | 14.2 | 14.3 | set partner |  |
| 27 | Leggings of Conviction (280915) | 12.8 |  |  | 1.6 | 14.4 | 14.1 | 14.3 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 29 | Virtuous Skirt (226946) | 11.0 |  |  | 3.3 | 14.2 | 14.0 | 14.1 | set partner |  |
| 31 | Magister's Leggings (16687) | 10.9 |  |  | 3.3 | 14.2 | 12.6 | 12.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Devout Skirt (16694) | 10.2 |  |  | 3.3 | 13.5 | 13.2 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Necropile Leggings (14632) | 9.7 |  |  | 3.2 | 12.8 | 12.6 | 12.7 | set partner |  |
| 61 | Ironweave Pants (22303) | 4.9 |  |  |  | 4.9 | 3.4 | 3.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (27 of 369 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Slippers (226959) | 16.4 |  |  | 3.3 | 19.7 | 19.6 | 19.7 | top, current | yes |
| 2 | Treads of Conviction (280921) | 13.5 |  |  | 2.3 | 15.9 | 14.3 | 14.2 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Master's Boots of Magic (10247, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 4 | Necropile Boots (14631) | 10.4 |  |  | 3.2 | 13.6 | 13.6 | 13.6 | top |  |
| 5 | Omnicast Boots (11822) | 13.3 |  |  |  | 13.3 | 13.3 | 13.3 | top |  |
| 6 | Venomspew Footpads (275606) | 13.1 |  |  |  | 13.1 | 13.2 | 13.2 | top |  |
| 7 | High Councillor's Boots of Holy Wrath (10137, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 8 | Eternal Boots of Holy Wrath (14329, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 9 | Footwraps of the Fallen Watch (278254) | 12.8 |  |  |  | 12.8 | 12.9 | 13.0 | top |  |
| 10 | Dragonrider Boots (18102) | 12.8 |  |  |  | 12.8 | 12.7 | 12.8 | top |  |
| 11 | Virtuous Sandals (226952) | 9.4 |  |  | 3.3 | 12.6 | 12.3 | 12.4 | top |  |
| 12 | Magister's Boots (16682) | 9.3 |  |  | 3.3 | 12.6 | 12.4 | 12.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Treads of Conviction (273923) | 12.5 |  |  |  | 12.5 | 11.1 | 11.0 | top |  |
| 14 | Elegant Boots of Magic (10211, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 15 | Celestial Slippers of Magic (14310, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 16 | Resplendent Boots of Magic (14319, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 17 | Councillor's Boots of Holy Wrath (10095, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top |  |
| 17 | Councillor's Boots of Magic (10095, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 18 | Dreadmist Sandals (16704) | 7.9 |  |  | 3.3 | 11.2 | 11.2 | 11.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Mystical Boots of Magic (10179, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 20 | Bonecaster's Boots of Magic (14299, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 21 | Boots of Conviction (280914) | 9.4 |  |  | 1.6 | 11.0 | 10.8 | 10.9 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 29 | The Postmaster's Treads (13391) | 8.7 |  |  | 1.7 | 10.4 | 10.2 | 10.3 | set partner |  |
| 30 | Devout Sandals (16691) | 6.3 |  |  | 3.3 | 9.6 | 9.4 | 9.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Defiler's Cloth Boots (20159) | 8.4 |  |  | 1.0 | 9.4 | 9.4 | 9.5 | set partner |  |
| 52 | Stormcloth Boots (10039) | 4.7 |  |  |  | 4.7 | 4.8 | 4.8 | unvalued: set not in the sim |  |
| 56 | Ironweave Boots (22311) | 4.0 |  |  |  | 4.0 | 2.5 | 2.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## finger (25 of 629 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 12.4 |  |  |  | 12.4 | 12.7 | 12.8 | top, current | yes |
| 2 | Maiden's Circle (13001) | 11.8 |  |  |  | 11.8 | 11.8 | 11.9 | top, current | yes |
| 3 | Watcher's Signet of Brilliance (275977) | 11.3 |  |  |  | 11.3 | 11.6 | 11.6 | top |  |
| 4 | Eye of Orgrimmar (12545) | 11.3 |  |  |  | 11.3 | 11.4 | 11.4 | top |  |
| 5 | Purified Loop (278927) | 11.1 |  |  |  | 11.1 | 11.1 | 11.2 | top |  |
| 6 | The Postmaster's Seal (13392) | 9.3 |  |  | 1.7 | 11.0 | 11.0 | 11.0 | top |  |
| 7 | Jereman's Bauble (275738) | 11.0 |  |  |  | 11.0 | 10.9 | 10.9 | top |  |
| 8 | Band of the Damned (276073) | 10.9 |  |  |  | 10.9 | 10.8 | 10.8 | top |  |
| 9 | Ring of Violet Diamonds (278921) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 10 | Band of the Bound Wyrm (278395) | 10.1 |  |  |  | 10.1 | 8.5 | 8.3 | top |  |
| 11 | Votive Ring (278519) | 9.5 |  |  |  | 9.5 | 9.3 | 9.4 | top |  |
| 12 | Don Mauricio's Band of Domination (22433) | 9.1 |  |  |  | 9.1 | 9.3 | 9.4 | top |  |
| 13 | Ring of Feral Hunger (279512) | 9.2 |  |  |  | 9.2 | 9.2 | 9.3 | top |  |
| 14 | Channeler's Ring (272406) | 9.0 |  |  |  | 9.0 | 7.4 | 7.2 | top |  |
| 15 | Rune Band of Wizardry (22339) | 8.9 |  |  |  | 8.9 | 7.6 | 7.5 | top |  |
| 16 | Dragonslayer's Signet (18403) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 17 | Advisor's Ring (19518) | 8.7 |  |  |  | 8.7 | 8.8 | 8.8 | top |  |
| 18 | Tracker's Signet of Brilliance (275973) | 8.5 |  |  |  | 8.5 | 8.7 | 8.7 | top |  |
| 19 | Warden's Signet of Resolve (275983) | 8.6 |  |  |  | 8.6 | 8.7 | 8.7 | top |  |
| 20 | Blood of the Martyr (17045) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | top |  |
| 21 | Deep Rooted Ring (19109) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | top |  |
| 22 | Watcher's Signet of Resolve (275979) | 8.0 |  |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 89 | Signet of the Soulless Rider (284102) | 1.9 |  |  |  | 1.9 | 1.1 | 1.1 | unvalued: set not in the sim |  |
| 136 | Band of the Better Half (284716) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: set not in the sim |  |
| 154 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 114 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 9.9 | 0.8 |  |  | 10.7 | 10.8 | 10.8 | top, current | yes |
| 3 | Briarwood Reed (12930) | 8.2 |  |  |  | 8.2 | 8.3 | 8.3 | top |  |
| 4 | Zarla's Snack Pouch (276744) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 5 | Eye of the Beast (13968) | 2.8 | 3.0 |  |  | 5.8 | 5.9 | 5.9 | top |  |
| 6 | Jewel of the Guard Captain (270225) | 5.8 |  |  |  | 5.8 | 5.9 | 5.9 | top |  |
| 7 | Blackhand's Breadth (13965) | 2.8 | 3.0 |  |  | 5.7 | 5.8 | 5.9 | top |  |
| 8 | Draconic Infused Emblem (22268) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 9 | Everlook Pathcarver (274759) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 10 | Smokey's Lighter (13171) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 12 | Serenity Field (272439) | 3.8 | 0.4 |  |  | 4.3 | 4.3 | 4.3 | top |  |
| 13 | Bolt's Charged Eyeball (280032) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 14 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | top |  |
| 15 | Royal Seal of Eldre'Thalas (18469) | 3.8 |  |  |  | 3.8 | 3.9 | 3.9 | top |  |
| 16 | Second Wind (11819) | 2.7 | 0.8 |  |  | 3.6 | 3.6 | 3.6 | top |  |
| 17 | Uther's Strength (11302) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | top |  |
| 18 | Burst of Knowledge (11832) | 1.6 | 0.8 |  |  | 2.5 | 2.3 | 2.3 | top |  |
| 19 | Shard of the Scale (17064) | 2.0 |  |  |  | 2.0 | 1.8 | 1.9 | top |  |
| 20 | Prism of Duality (278304) | 1.9 |  |  |  | 1.9 | 0.2 | 0.0 | top |  |
| 22 | Ankh of Life (1713) | 1.5 |  |  |  | 1.5 | 1.4 | 1.4 | top, unvalued: unmodelled use |  |
| 23 | Linken's Boomerang (11905) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | top |  |
| 31 | Cannonball Runner (13382) | 0.8 |  |  |  | 0.8 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 33 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 35 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 41 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (38 of 548 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 58.6 |  |  |  | 58.6 | 59.0 | 59.2 | top, top two-hand |  |
| 2 | Ironbark Staff (20220) | 56.9 |  |  |  | 56.9 | 57.7 | 57.8 | top, top two-hand |  |
| 3 | Headmaster's Charge (13937) | 52.7 | 1.1 |  |  | 53.8 | 54.5 | 54.6 | top, top two-hand |  |
| 4 | Hand of Edward the Odd (2243) | 52.8 |  |  |  | 52.8 | 53.3 | 53.3 | top, top one-hand, current | yes |
| 5 | Dream's Divide (279513) | 53.0 |  |  |  | 53.0 | 52.2 | 52.1 | top, top one-hand |  |
| 6 | Mindfang (20214) | 51.2 |  |  |  | 51.2 | 52.1 | 52.1 | top, top one-hand |  |
| 7 | Rod of the Ogre Magi (18534) | 47.5 |  |  |  | 47.5 | 47.8 | 48.0 | top, top two-hand |  |
| 8 | Whiteout Staff (19101) | 45.6 |  |  |  | 45.6 | 46.0 | 46.0 | top, top two-hand |  |
| 9 | Stoneflower Staff (18353) | 45.3 |  |  |  | 45.3 | 45.6 | 45.7 | top, top two-hand |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 45.3 |  |  |  | 45.3 | 44.2 | 44.2 | top, top two-hand |  |
| 11 | Nanaya's Control Spire (280023) | 44.9 |  |  |  | 44.9 | 45.1 | 45.2 | top, top two-hand |  |
| 12 | Trindlehaven Staff (13161) | 44.3 |  |  |  | 44.3 | 44.4 | 44.5 | top, top two-hand |  |
| 13 | Hand of the Zealous (276397) | 43.5 |  |  |  | 43.5 | 44.0 | 44.1 | top, top two-hand |  |
| 14 | Staff of Sorrow (280082) | 43.8 |  |  |  | 43.8 | 41.8 | 41.6 | top, top two-hand |  |
| 15 | Dancing Sliver (15854) | 43.0 |  |  |  | 43.0 | 43.1 | 43.2 | top |  |
| 16 | Darkspear Insurgent's Spellblade (272083) | 42.2 |  |  |  | 42.2 | 42.6 | 42.7 | top, top one-hand |  |
| 17 | Witchblade (13964) | 41.3 |  |  |  | 41.3 | 41.8 | 41.9 | top, top one-hand |  |
| 18 | Blade of Eternal Darkness (17780) | 34.0 | 6.6 |  |  | 40.6 | 41.1 | 41.1 | top, top one-hand |  |
| 19 | Wisepaw Totem (274420) | 40.7 |  |  |  | 40.7 | 41.0 | 41.1 | top |  |
| 20 | Gallowsbough (278664) | 40.5 |  |  |  | 40.5 | 40.4 | 40.5 | top |  |
| 21 | Elderwild Construction Hammer (281586) | 39.7 |  |  |  | 39.7 | 40.1 | 40.2 | top one-hand |  |
| 22 | Grove Subjugator's Blade (287034) | 38.9 |  |  |  | 38.9 | 39.7 | 39.7 | top one-hand |  |
| 23 | Mastersmith's Hammer (18048) | 39.2 |  |  |  | 39.2 | 38.3 | 38.2 | top one-hand |  |
| 24 | Spire of the Stoneshaper (12532) | 38.6 |  |  |  | 38.6 | 39.0 | 39.0 | unvalued: unmodelled use |  |
| 25 | Energetic Rod (18321) | 38.1 |  |  |  | 38.1 | 38.6 | 38.6 | top one-hand |  |
| 81 | The Unstoppable Force (19323) | 6.0 |  |  |  | 6.0 | 6.3 | 6.4 | unvalued: unmodelled chance on hit |  |
| 115 | Fist of Stone (17733) | 1.0 |  |  |  | 1.0 | 1.0 | 1.0 | unvalued: unmodelled chance on hit |  |
| 144 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 151 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 152 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 153 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 155 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 161 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 167 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 177 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 187 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 188 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (23 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 14.5 |  |  |  | 14.5 | 14.4 | 14.5 | top, unvalued: unmodelled use |  |
| 3 | Spirit of Aquementas (11904) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 4 | Tome of the Lost (22253) | 11.3 |  |  |  | 11.3 | 11.4 | 11.4 | top |  |
| 5 | Obsidian Bauble (18316) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 6 | High Councillor's Scepter of Magic (15941, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 7 | Master's Rod of Magic (15942, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 8 | Eternal Rod of Magic (15989, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 9 | Elegant Scepter of Magic (15940, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 10 | Bonecaster's Star of Magic (15986, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 11 | Astral Orb of Magic (15987, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 12 | Resplendent Orb of Magic (15988, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 13 | Mystical Orb of Holy Wrath (15938, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 14 | Councillor's Scepter of Holy Wrath (15939, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 15 | Opulent Scepter of Holy Wrath (15984, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 16 | Arachnidian Branch of Holy Wrath (15985, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 17 | Despair's End (278405) | 8.7 |  |  |  | 8.7 | 8.7 | 8.7 | top |  |
| 18 | Abjurer's Crystal of Holy Wrath (9944, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 19 | Duskwoven Branch of Holy Wrath (15936, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 20 | Glowing Black Orb (20694) | 8.3 |  |  |  | 8.3 | 8.3 | 8.3 | top |  |
| 35 | Book of the Dead (13353) | 5.8 |  |  |  | 5.8 | 5.6 | 5.6 | unvalued: unmodelled use |  |
| 46 | Lapidis Tankard of Tidesippe (4696) | 2.9 |  |  |  | 2.9 | 2.7 | 2.7 | unvalued: unmodelled use |  |
| 63 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |

## ranged (20 of 177 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 2 | Bonecreeper Stylus (13938) | 6.9 |  |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 3 | Ritssyn's Wand of Bad Mojo (22408) | 6.2 |  |  |  | 6.2 | 6.3 | 6.3 | top, current | yes |
| 4 | Oblivion's Touch (18761) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 6 | Sorrow's Reflection (278667) | 5.3 |  |  |  | 5.3 | 5.5 | 5.5 | top |  |
| 7 | Glowstar Rod of Magic (15281, suffix 990148) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 8 | Dragon Finger of Magic (15282, suffix 990148) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 9 | Lethtendris's Wand (18301) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 10 | Greater Eternal Wand (249237) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 11 | Torch of Light (279246) | 4.7 |  |  |  | 4.7 | 4.6 | 4.7 | top |  |
| 12 | Felflick's Fire Flicker (275837) | 4.5 |  |  |  | 4.5 | 4.6 | 4.6 | top |  |
| 13 | Ivory Wand of Holy Wrath (15279, suffix 1919) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | top |  |
| 14 | Wizard's Hand of Holy Wrath (15280, suffix 1919) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | top |  |
| 15 | Lesser Eternal Wand (249232) | 4.4 |  |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 16 | Wand of Pale Light (278305) | 4.1 |  |  |  | 4.1 | 4.2 | 4.3 | top |  |
| 17 | Wand of Eternal Light (22254) | 3.1 |  |  |  | 3.1 | 3.0 | 3.0 | top |  |
| 18 | Noxious Shooter (17745) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | top |  |
| 19 | Tidesong Wand (276735) | 2.2 |  |  |  | 2.2 | 2.2 | 2.2 | top |  |
| 20 | Sparklance Wand (280031) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | top |  |

