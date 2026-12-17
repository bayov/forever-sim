# Shortlist: smite

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5e39a6d3a0e004bde469`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 2.0% (below 16% spell hit).

Final set: spell hit 6.4% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 2.6259, SpellHaste 2.0815, Hit 1.5147, SpellPower 0.5455, SpellDamage 0.5455, HolyPower 0.4425
- below 16% spell hit: Crit 2.8000, SpellHaste 2.2001, SpellPower 0.5535, SpellDamage 0.5535, HolyPower 0.4459, MP5 0.1954
- above 16% spell hit: Crit 2.8262, SpellHaste 2.1673, SpellPower 0.5535, SpellDamage 0.5535, HolyPower 0.4460, MP5 0.1906

## head (30 of 384 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 21.5 |  |  | 3.3 | 24.9 | 25.4 | 25.5 | top, current | yes |
| 2 | Crown of Conviction (280924) | 20.7 |  |  | 2.3 | 23.0 | 21.6 | 21.5 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Tempestwing Circlet (278280) | 20.8 |  |  |  | 20.8 | 21.4 | 21.5 | top |  |
| 4 | Crown of the Hollow Queen (278615) | 21.1 |  |  |  | 21.1 | 20.1 | 20.1 | top |  |
| 5 | Spellweaver's Turban (22267) | 21.1 |  |  |  | 21.1 | 20.0 | 19.9 | top |  |
| 6 | Circlet of Preserved Moments (278940) | 19.9 |  |  |  | 19.9 | 20.3 | 20.3 | top |  |
| 7 | Crimson Felt Hat (18727) | 19.4 |  |  |  | 19.4 | 19.7 | 19.7 | top |  |
| 8 | Master's Hat of Magic (10250, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 9 | Eternal Crown of Magic (14332, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 10 | High Councillor's Circlet of Magic (10139, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 11 | Celestial Crown of Magic (14312, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 12 | Resplendent Circlet of Magic (14322, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 13 | Virtuous Crown (226947) | 13.7 |  |  | 3.3 | 17.0 | 17.5 | 17.5 | top |  |
| 14 | Dreadmist Mask (16698) | 13.2 |  |  | 3.3 | 16.4 | 16.7 | 16.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Hood of Twisted Renewal (278247) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top |  |
| 16 | Elegant Circlet of Holy Wrath (10219, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 16 | Elegant Circlet of Magic (10219, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 17 | Bonecaster's Crown of Holy Wrath (14307, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 17 | Bonecaster's Crown of Magic (14307, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 18 | Councillor's Circlet of Holy Wrath (10097, suffix 1937) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 19 | The Postmaster's Band (13390) | 13.6 |  |  | 1.6 | 15.3 | 15.6 | 15.6 | top |  |
| 20 | Mystical Headwrap of Magic (10175, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.5 | 15.5 | top |  |
| 21 | Arachnidian Circlet of Magic (14293, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.5 | 15.5 | top |  |
| 22 | Halo of Conviction (280918) | 13.4 |  |  | 1.5 | 15.0 | 15.3 | 15.3 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 27 | Magister's Crown (16686) | 11.0 |  |  | 3.3 | 14.3 | 14.6 | 14.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Devout Crown (16693) | 9.8 |  |  | 3.3 | 13.1 | 13.3 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Ironweave Cowl (22302) | 9.1 |  |  |  | 9.1 | 9.3 | 9.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 47 | Halo of Transcendence (16921) | 7.4 |  |  |  | 7.4 | 7.7 | 7.7 | unvalued: Vestments of Transcendence: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (21 of 391 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 17.3 |  |  |  | 17.3 | 16.0 | 15.9 | top | yes |
| 2 | Orb of the Darkmoon (19426) | 13.3 |  |  |  | 13.3 | 13.5 | 13.6 | top, current |  |
| 3 | Shockseed Amulet (278546) | 11.6 |  |  |  | 11.6 | 11.9 | 12.0 | top |  |
| 4 | Umbrinoth's Heart (278913) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 5 | Lady Maye's Pendant (14558) | 9.3 |  |  |  | 9.3 | 9.5 | 9.5 | top |  |
| 6 | Beads of Ogre Mojo (22149) | 9.2 |  |  |  | 9.2 | 9.4 | 9.4 | top |  |
| 7 | Conqueror's Pendant (270126) | 9.0 |  |  |  | 9.0 | 9.2 | 9.2 | top |  |
| 8 | Archlight Talisman (15856) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 9 | Demon Worshipper's Necklace (287035) | 8.1 |  |  |  | 8.1 | 8.2 | 8.2 | top |  |
| 10 | Museum Keeper's Chain (281636) | 7.9 |  |  |  | 7.9 | 8.0 | 8.1 | top |  |
| 11 | Illegible Dogtags (274384) | 7.9 |  |  |  | 7.9 | 8.0 | 8.0 | top |  |
| 12 | Nacreous Shell Necklace (22403) | 7.9 |  |  |  | 7.9 | 6.6 | 6.5 | top |  |
| 13 | Whisperchain Amulet (278453) | 7.4 |  |  |  | 7.4 | 7.7 | 7.7 | top |  |
| 14 | Jeweled Amulet of Cainwyn (1443) | 7.3 |  |  |  | 7.3 | 7.5 | 7.5 | top |  |
| 15 | Animated Chain Necklace (18723) | 7.1 |  |  |  | 7.1 | 7.2 | 7.2 | top |  |
| 16 | Courier's Clasp (279833) | 6.8 |  |  |  | 6.8 | 6.9 | 6.9 | top |  |
| 17 | Braided Seer Stones (282019) | 6.7 |  |  |  | 6.7 | 6.8 | 6.8 | top |  |
| 18 | Frost's Whisper Pendant (281281) | 6.5 |  |  |  | 6.5 | 6.6 | 6.6 | top |  |
| 19 | Emberfury Talisman (12929) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | top |  |
| 20 | Elder Magus Pendant (18397) | 6.2 |  |  |  | 6.2 | 6.4 | 6.4 | top |  |
| 60 | Lei of Lilies (1315) | 2.1 |  |  |  | 2.1 | 2.2 | 2.2 | unvalued: unmodelled use |  |

## shoulder (29 of 354 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 19.7 |  |  |  | 19.7 | 20.2 | 20.2 | top, current | yes |
| 2 | Deepburn Mantle (278946) | 19.4 |  |  |  | 19.4 | 17.8 | 17.6 | top |  |
| 3 | Virtuous Epaulets (226955) | 14.1 |  |  | 3.3 | 17.4 | 16.3 | 16.2 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 16.9 |  |  |  | 16.9 | 15.2 | 15.1 | top |  |
| 5 | Mantle of Conviction (280923) | 13.3 |  |  | 2.3 | 15.6 | 14.3 | 14.2 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Argent Shoulders (19059) | 14.5 |  |  |  | 14.5 | 14.7 | 14.7 | top |  |
| 7 | Mantle of the Timbermaw (19050) | 13.9 |  |  |  | 13.9 | 14.3 | 14.3 | top |  |
| 8 | Mantle of Conviction (273922) | 11.6 |  |  | 2.3 | 13.9 | 12.8 | 12.7 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 9 | Master's Mantle of Magic (10253, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 10 | Eternal Spaulders of Magic (14335, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 11 | Burial Shawl (18681) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 12 | Spritewing Mantle (278263) | 12.5 |  |  |  | 12.5 | 12.9 | 13.0 | top |  |
| 13 | High Councillor's Mantle of Holy Wrath (10142, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 14 | Elegant Mantle of Holy Wrath (10210, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 15 | Resplendent Epaulets of Holy Wrath (14325, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 16 | Pauldrons of Conviction (280917) | 10.9 |  |  | 1.5 | 12.5 | 12.7 | 12.7 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 17 | Dreadmist Mantle (16701) | 8.8 |  |  | 3.3 | 12.1 | 12.3 | 12.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Celestial Pauldrons of Magic (14316, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 19 | Defiler's Epaulets (20176) | 10.5 |  |  | 0.9 | 11.5 | 11.7 | 11.7 | top |  |
| 20 | Councillor's Shoulders of Holy Wrath (10100, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 22 | Bonecaster's Spaulders of Holy Wrath (14298, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 22 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 23 | Necropile Mantle (14633) | 8.2 |  |  | 3.1 | 11.4 | 11.6 | 11.6 | set partner |  |
| 27 | Pauldrons of Conviction (273926) | 9.8 |  |  | 1.5 | 11.3 | 11.5 | 11.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 28 | Magister's Mantle (16689) | 8.0 |  |  | 3.3 | 11.3 | 11.5 | 11.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Virtuous Mantle (226951) | 7.7 |  |  | 3.3 | 11.0 | 11.2 | 11.2 | set partner |  |
| 35 | Devout Mantle (16695) | 6.7 |  |  | 3.3 | 10.0 | 10.1 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Ironweave Mantle (22305) | 7.2 |  |  |  | 7.2 | 7.3 | 7.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 62 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (20 of 937 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 13.9 |  |  |  | 13.9 | 12.6 | 12.5 | top | yes |
| 2 | Sapphiron Drape (17078) | 13.1 |  |  |  | 13.1 | 13.5 | 13.5 | top |  |
| 3 | Arcanoweave Cloak (272411) | 11.5 |  |  |  | 11.5 | 10.3 | 10.2 | top, current |  |
| 4 | Cloak of Wild Majesty (280205) | 10.9 |  |  |  | 10.9 | 11.2 | 11.2 | top |  |
| 5 | Decayer's Drape (278270) | 11.1 |  |  |  | 11.1 | 9.9 | 9.8 | top |  |
| 6 | Amplifying Cloak (18350) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 11 | Shroud of Vitality (278317) | 9.7 |  |  |  | 9.7 | 9.9 | 9.9 | top |  |
| 12 | Hide of the Wild (18510) | 9.5 |  |  |  | 9.5 | 9.6 | 9.7 | top |  |
| 13 | Spritecaster Cape (11623) | 9.5 |  |  |  | 9.5 | 9.6 | 9.6 | top |  |
| 14 | Shroud of the Exile (15421) | 9.2 |  |  |  | 9.2 | 9.4 | 9.4 | top |  |
| 15 | High Councillor's Cloak of Holy Wrath (10138, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 16 | Mighty Cloak of Holy Wrath (10148, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 17 | Mercurial Cloak of Holy Wrath (10159, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 18 | Elegant Cloak of Holy Wrath (10212, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 20 | Eternal Cloak of Holy Wrath (14331, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 21 | Magnificent Cloak of Holy Wrath (15671, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |

## chest (28 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Garb of Conviction (280919) | 19.4 |  |  | 2.3 | 21.6 | 19.3 | 19.2 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 2 | Robe of Withered Boughs (278236) | 21.6 |  |  |  | 21.6 | 19.2 | 18.9 | top | yes |
| 3 | Vest of Unshackled Beasts (278541) | 21.0 |  |  |  | 21.0 | 21.4 | 21.5 | top |  |
| 4 | Master's Vest of Magic (10246, suffix 990589) | 18.5 |  |  |  | 18.5 | 18.8 | 18.8 | top |  |
| 5 | Master's Robe of Magic (10254, suffix 990589) | 18.5 |  |  |  | 18.5 | 18.8 | 18.8 | top |  |
| 6 | Eternal Chestguard of Magic (14328, suffix 990589) | 18.5 |  |  |  | 18.5 | 18.8 | 18.8 | top, current |  |
| 7 | Eternal Wraps of Magic (14336, suffix 990589) | 18.5 |  |  |  | 18.5 | 18.8 | 18.8 | top |  |
| 8 | High Councillor's Tunic of Magic (10135, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 9 | High Councillor's Robe of Magic (10143, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 10 | Resplendent Tunic of Magic (14318, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 11 | Resplendent Robes of Magic (14326, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 12 | Darlissa's Embrace (278964) | 17.6 |  |  |  | 17.6 | 18.1 | 18.1 | top |  |
| 13 | Robe of Everlasting Night (18385) | 17.7 |  |  |  | 17.7 | 18.0 | 18.1 | top |  |
| 14 | Elegant Robes of Magic (10215, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 15 | Elegant Tunic of Magic (10218, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 16 | Celestial Tunic of Magic (14308, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 17 | Celestial Silk Robes of Magic (14317, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 18 | Alanna's Embrace (13314) | 16.9 |  |  |  | 16.9 | 17.3 | 17.4 | top |  |
| 19 | Robes of Conviction (280912) | 15.1 |  |  | 1.5 | 16.6 | 17.1 | 17.2 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 22 | Bonecaster's Shroud of Holy Wrath (14303, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 22 | Bonecaster's Shroud of Magic (14303, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 24 | The Postmaster's Tunic (13388) | 14.6 |  |  | 1.6 | 16.2 | 16.5 | 16.5 | set partner |  |
| 30 | Magister's Robes (16688) | 12.2 |  |  | 3.3 | 15.5 | 15.7 | 15.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Necropile Robe (14626) | 12.2 |  |  | 3.1 | 15.3 | 15.6 | 15.7 | set partner |  |
| 49 | Devout Robe (16690) | 9.8 |  |  | 3.3 | 13.1 | 13.3 | 13.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Robe (16700) | 5.5 |  |  | 3.3 | 8.7 | 9.0 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Ironweave Robe (22301) | 3.4 |  |  |  | 3.4 | 3.7 | 3.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (23 of 310 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 14.3 |  |  |  | 14.3 | 14.6 | 14.6 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 12.8 |  |  |  | 12.8 | 13.0 | 13.0 | top |  |
| 3 | Moonwake Bands (278210) | 11.4 |  |  |  | 11.4 | 10.3 | 10.1 | top |  |
| 4 | Virtuous Wraps (226953) | 7.5 |  |  | 3.3 | 10.9 | 11.1 | 11.1 | top |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 8 | Shackles of Lost Sisters (278505) | 9.7 |  |  |  | 9.7 | 9.9 | 9.9 | top |  |
| 9 | Bracers of the Unmade King (280208) | 9.6 |  |  |  | 9.6 | 9.9 | 9.9 | top |  |
| 10 | Virtuous Bracers (226949) | 6.3 |  |  | 3.3 | 9.6 | 9.7 | 9.8 | top |  |
| 11 | Sublime Wristguards (18497) | 9.0 |  |  |  | 9.0 | 9.2 | 9.2 | top |  |
| 12 | Necropile Cuffs (14629) | 5.9 |  |  | 3.1 | 9.0 | 9.1 | 9.2 | top |  |
| 13 | Elegant Bracers of Holy Wrath (10213, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 14 | Resplendent Bracelets of Holy Wrath (14320, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 15 | Dreadmist Bracers (16703) | 5.4 |  |  | 3.3 | 8.6 | 8.8 | 8.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mardenholde Armbands (278570) | 8.5 |  |  |  | 8.5 | 8.7 | 8.7 | top |  |
| 17 | Councillor's Cuffs of Holy Wrath (10096, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 18 | Mystical Bracers of Holy Wrath (10173, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 19 | Bonecaster's Bindings of Holy Wrath (14301, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 20 | Celestial Bindings of Holy Wrath (14311, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 21 | Devout Bracers (16697) | 4.9 |  |  | 3.3 | 8.1 | 8.3 | 8.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Magister's Bindings (16683) | 3.2 |  |  | 3.3 | 6.5 | 6.6 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Ironweave Bracers (22313) | 2.4 |  |  |  | 2.4 | 1.8 | 1.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (27 of 364 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 20.1 |  |  |  | 20.1 | 20.6 | 20.7 | top |  |
| 2 | Virtuous Hands (226958) | 14.2 |  |  | 3.3 | 17.5 | 17.8 | 17.8 | top, current | yes |
| 3 | Sandworm Skin Gloves (20716) | 15.8 |  |  |  | 15.8 | 16.0 | 16.0 | top |  |
| 4 | Hands of Power (13253) | 14.9 |  |  |  | 14.9 | 15.2 | 15.2 | top |  |
| 5 | Gloves of Conviction (280920) | 11.4 |  |  | 2.3 | 13.7 | 14.1 | 14.1 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Master's Gloves of Magic (10251, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 7 | Eternal Gloves of Magic (14333, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 8 | High Councillor's Gloves of Holy Wrath (10140, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 9 | Resplendent Gauntlets of Holy Wrath (14323, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 10 | Elegant Gloves of Magic (10214, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 11 | Celestial Handwraps of Magic (14314, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 12 | Earth Warder's Gloves (21318) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 13 | Virtuous Mitts (226950) | 8.6 |  |  | 3.3 | 11.9 | 12.1 | 12.1 | top |  |
| 14 | Handguards of Conviction (280913) | 10.1 |  |  | 1.5 | 11.7 | 11.9 | 11.9 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 15 | Mana Shaping Handwraps (22256) | 11.6 |  |  |  | 11.6 | 11.8 | 11.8 | top |  |
| 16 | Councillor's Gloves of Holy Wrath (10099, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 16 | Councillor's Gloves of Magic (10099, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 17 | Bonecaster's Gloves of Holy Wrath (14302, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 17 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 18 | Gloves of Flourishing Grace (278407) | 11.0 |  |  |  | 11.0 | 11.4 | 11.5 | top |  |
| 19 | Magister's Gloves (16684) | 7.9 |  |  | 3.3 | 11.2 | 11.4 | 11.4 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Radiant Gloves (254105) | 11.2 |  |  |  | 11.2 | 11.4 | 11.4 | top |  |
| 21 | Gloves of Conviction (273921) | 8.8 |  |  | 2.3 | 11.1 | 11.3 | 11.4 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 28 | Devout Gloves (16692) | 6.6 |  |  | 3.3 | 9.9 | 10.0 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Handguards of Conviction (273925) | 7.9 |  |  | 1.5 | 9.4 | 9.6 | 9.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 37 | Dreadmist Wraps (16705) | 5.0 |  |  | 3.3 | 8.3 | 7.0 | 6.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Ironweave Gloves (22304) | 2.6 |  |  |  | 2.6 | 2.8 | 2.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (26 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 18.6 |  |  |  | 18.6 | 17.5 | 17.4 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 16.4 |  |  |  | 16.4 | 16.8 | 16.8 | top |  |
| 3 | Belt of Restorative Gales (278272) | 15.1 |  |  |  | 15.1 | 15.4 | 15.3 | top |  |
| 4 | Magician's Cord (272393) | 14.5 |  |  |  | 14.5 | 14.8 | 14.8 | top |  |
| 5 | Virtuous Cord (226954) | 10.2 |  |  | 3.3 | 13.5 | 13.8 | 13.8 | top |  |
| 6 | High Councillor's Sash of Holy Wrath (10144, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 7 | Master's Belt of Holy Wrath (10255, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 8 | Eternal Cord of Holy Wrath (14337, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 9 | Defiler's Cloth Girdle (20163) | 11.4 |  |  | 0.9 | 12.3 | 12.7 | 12.7 | top |  |
| 10 | Elegant Belt of Magic (10216, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 11 | Resplendent Belt of Magic (14327, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 12 | Dreadmist Belt (16702) | 8.6 |  |  | 3.3 | 11.9 | 12.1 | 12.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Frostwolf Cloth Belt (19090) | 11.7 |  |  |  | 11.7 | 12.0 | 12.0 | top |  |
| 14 | Cincture of Possession (278428) | 11.5 |  |  |  | 11.5 | 11.8 | 11.8 | top |  |
| 15 | Sash of the Broodmother (278548) | 11.4 |  |  |  | 11.4 | 11.7 | 11.7 | top |  |
| 16 | Bonecaster's Belt of Holy Wrath (14304, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 16 | Bonecaster's Belt of Magic (14304, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 17 | Celestial Belt of Holy Wrath (14309, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 17 | Celestial Belt of Magic (14309, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 18 | Webwoven Sash (278659) | 11.6 |  |  |  | 11.6 | 10.5 | 10.4 | top |  |
| 19 | Virtuous Belt (226948) | 8.1 |  |  | 3.3 | 11.4 | 11.6 | 11.6 | top |  |
| 20 | Councillor's Sash of Magic (10103, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.1 | 11.1 | top |  |
| 21 | Mystical Belt of Magic (10180, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.1 | 11.1 | top |  |
| 22 | Magister's Belt (16685) | 7.4 |  |  | 3.3 | 10.7 | 10.9 | 10.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Devout Belt (16696) | 6.5 |  |  | 3.3 | 9.8 | 10.0 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Ironweave Belt (22306) | 2.6 |  |  |  | 2.6 | 2.8 | 2.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (32 of 396 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Leggings (226956) | 17.9 |  |  | 3.3 | 21.2 | 21.6 | 21.6 | top, current | yes |
| 2 | Pants of Conviction (280922) | 18.6 |  |  | 2.3 | 20.9 | 21.4 | 21.5 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Moonscribe Trousers (278520) | 21.3 |  |  |  | 21.3 | 20.3 | 20.2 | top |  |
| 4 | Wildweave Pants (278389) | 21.0 |  |  |  | 21.0 | 19.2 | 19.0 | top |  |
| 5 | Outrider's Silk Leggings (22747) | 20.2 |  |  |  | 20.2 | 20.6 | 20.6 | top |  |
| 6 | Skyshroud Leggings (13170) | 18.6 |  |  |  | 18.6 | 18.9 | 18.9 | top |  |
| 7 | Dreadspun Legwraps (278934) | 18.5 |  |  |  | 18.5 | 16.9 | 16.8 | top |  |
| 8 | Pants of Conviction (273920) | 15.5 |  |  | 2.3 | 17.7 | 18.2 | 18.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 9 | High Councillor's Pants of Magic (10141, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 10 | Master's Leggings of Magic (10252, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 11 | Eternal Sarong of Magic (14334, suffix 990558) | 18.0 |  |  |  | 18.0 | 18.3 | 18.3 | top |  |
| 12 | Elegant Leggings of Magic (10217, suffix 990568) | 17.5 |  |  |  | 17.5 | 17.7 | 17.7 | top |  |
| 13 | Lucid Slumber Leggings (278448) | 17.1 |  |  |  | 17.1 | 17.5 | 17.5 | top |  |
| 14 | Ghostweave Pants (14144) | 16.6 |  |  |  | 16.6 | 16.9 | 16.9 | top |  |
| 15 | Celestial Kilt of Holy Wrath (14315, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 15 | Celestial Kilt of Magic (14315, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 16 | Resplendent Sarong of Holy Wrath (14324, suffix 1938) | 16.4 |  |  |  | 16.4 | 16.5 | 16.5 | top |  |
| 16 | Resplendent Sarong of Magic (14324, suffix 990537) | 16.4 |  |  |  | 16.4 | 16.6 | 16.6 | top |  |
| 17 | Councillor's Pants of Holy Wrath (10101, suffix 1937) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 18 | Bonecaster's Sarong of Holy Wrath (14305, suffix 1937) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 19 | Spiritshroud Leggings (12965) | 15.2 |  |  |  | 15.2 | 15.5 | 15.5 | top |  |
| 20 | Mystical Leggings of Magic (10177, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.5 | 15.5 | top |  |
| 21 | Arachnidian Legguards of Magic (14295, suffix 990298) | 15.3 |  |  |  | 15.3 | 15.5 | 15.5 | top |  |
| 22 | Dreadmist Leggings (16699) | 11.7 |  |  | 3.3 | 15.0 | 15.3 | 15.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Leggings of Conviction (280915) | 12.7 |  |  | 1.5 | 14.2 | 14.5 | 14.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 29 | The Postmaster's Trousers (13389) | 12.4 |  |  | 1.6 | 14.0 | 14.3 | 14.3 | set partner |  |
| 31 | Virtuous Skirt (226946) | 10.6 |  |  | 3.3 | 13.9 | 14.2 | 14.2 | set partner |  |
| 34 | Magister's Leggings (16687) | 10.4 |  |  | 3.3 | 13.7 | 12.7 | 12.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Devout Skirt (16694) | 9.9 |  |  | 3.3 | 13.1 | 13.4 | 13.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Leggings of Conviction (273924) | 11.5 |  |  | 1.5 | 13.0 | 13.4 | 13.4 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 39 | Necropile Leggings (14632) | 9.3 |  |  | 3.1 | 12.4 | 12.7 | 12.7 | set partner |  |
| 64 | Ironweave Pants (22303) | 4.6 |  |  |  | 4.6 | 3.4 | 3.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (29 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Slippers (226959) | 16.1 |  |  | 3.3 | 19.4 | 19.7 | 19.7 | top, current | yes |
| 2 | Treads of Conviction (280921) | 14.0 |  |  | 2.3 | 16.2 | 15.1 | 15.0 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Footpads of Final Judgment (278976) | 14.7 |  |  |  | 14.7 | 15.0 | 15.0 | top |  |
| 4 | Footwraps of the Fallen Watch (278254) | 14.4 |  |  |  | 14.4 | 14.8 | 14.8 | top |  |
| 5 | Treads of Conviction (273923) | 12.1 |  |  | 2.3 | 14.4 | 13.4 | 13.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Master's Boots of Magic (10247, suffix 990447) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top |  |
| 7 | Necropile Boots (14631) | 10.2 |  |  | 3.1 | 13.3 | 13.6 | 13.6 | top |  |
| 8 | Omnicast Boots (11822) | 13.0 |  |  |  | 13.0 | 13.3 | 13.3 | top |  |
| 9 | Venomspew Footpads (275606) | 13.0 |  |  |  | 13.0 | 13.2 | 13.2 | top |  |
| 10 | Sayaadstep Sandals (278556) | 12.7 |  |  |  | 12.7 | 13.0 | 13.0 | top |  |
| 11 | Footwraps of Serenity (278455) | 12.5 |  |  |  | 12.5 | 13.0 | 13.0 | top |  |
| 12 | High Councillor's Boots of Holy Wrath (10137, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 13 | Eternal Boots of Holy Wrath (14329, suffix 1932) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 14 | Dragonrider Boots (18102) | 12.5 |  |  |  | 12.5 | 12.7 | 12.7 | top |  |
| 15 | Virtuous Sandals (226952) | 9.0 |  |  | 3.3 | 12.3 | 12.6 | 12.5 | top |  |
| 16 | Magister's Boots (16682) | 9.0 |  |  | 3.3 | 12.3 | 12.5 | 12.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Elegant Boots of Magic (10211, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 18 | Celestial Slippers of Magic (14310, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 19 | Resplendent Boots of Magic (14319, suffix 990392) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 20 | Councillor's Boots of Holy Wrath (10095, suffix 1930) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 20 | Councillor's Boots of Magic (10095, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 21 | Boots of Conviction (280914) | 9.7 |  |  | 1.5 | 11.3 | 11.5 | 11.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 22 | Dreadmist Sandals (16704) | 7.7 |  |  | 3.3 | 11.0 | 11.2 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | The Postmaster's Treads (13391) | 8.4 |  |  | 1.6 | 10.1 | 10.3 | 10.3 | set partner |  |
| 33 | Boots of Conviction (273927) | 8.1 |  |  | 1.5 | 9.6 | 9.8 | 9.9 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 35 | Devout Sandals (16691) | 6.1 |  |  | 3.3 | 9.3 | 9.5 | 9.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defiler's Cloth Boots (20159) | 8.3 |  |  | 0.9 | 9.2 | 9.4 | 9.4 | set partner |  |
| 54 | Stormcloth Boots (10039) | 4.7 |  |  |  | 4.7 | 4.8 | 4.8 | unvalued: set not in the sim |  |
| 58 | Ironweave Boots (22311) | 3.8 |  |  |  | 3.8 | 2.5 | 2.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## finger (24 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 12.3 |  |  |  | 12.3 | 12.6 | 12.7 | top | yes |
| 2 | Signet of Darkhallow (278981) | 12.6 |  |  |  | 12.6 | 11.2 | 11.0 | top | yes |
| 3 | Ring of Violet Diamonds (278921) | 11.9 |  |  |  | 11.9 | 12.1 | 12.1 | top |  |
| 4 | Purified Loop (278927) | 11.8 |  |  |  | 11.8 | 12.0 | 12.0 | top |  |
| 5 | Maiden's Circle (13001) | 11.6 |  |  |  | 11.6 | 11.8 | 11.8 | top, current |  |
| 6 | Watcher's Signet of Brilliance (275977) | 11.1 |  |  |  | 11.1 | 11.4 | 11.5 | top |  |
| 7 | Eye of Orgrimmar (12545) | 11.2 |  |  |  | 11.2 | 11.4 | 11.4 | top |  |
| 8 | Astraea's Promise (278498) | 10.8 |  |  |  | 10.8 | 11.1 | 11.1 | top |  |
| 9 | The Postmaster's Seal (13392) | 9.2 |  |  | 1.6 | 10.8 | 11.0 | 11.0 | top |  |
| 10 | Jereman's Bauble (275738) | 10.8 |  |  |  | 10.8 | 11.0 | 10.9 | top, current |  |
| 11 | Band of the Damned (276073) | 10.6 |  |  |  | 10.6 | 10.8 | 10.8 | top |  |
| 12 | Band of the Bound Wyrm (278395) | 10.4 |  |  |  | 10.4 | 8.7 | 8.6 | top |  |
| 13 | Votive Ring (278519) | 9.2 |  |  |  | 9.2 | 9.4 | 9.4 | top |  |
| 14 | Nighthunt Signet (278547) | 9.2 |  |  |  | 9.2 | 9.4 | 9.4 | top |  |
| 15 | Don Mauricio's Band of Domination (22433) | 8.9 |  |  |  | 8.9 | 9.2 | 9.3 | top |  |
| 16 | Ring of Feral Hunger (279512) | 9.0 |  |  |  | 9.0 | 9.2 | 9.2 | top |  |
| 17 | Darkened Apotheosis Signet (280213) | 8.8 |  |  |  | 8.8 | 9.0 | 9.0 | top |  |
| 18 | Dragonslayer's Signet (18403) | 8.5 |  |  |  | 8.5 | 8.8 | 8.9 | top |  |
| 19 | Rune Band of Wizardry (22339) | 8.8 |  |  |  | 8.8 | 7.6 | 7.4 | top |  |
| 20 | Advisor's Ring (19518) | 8.7 |  |  |  | 8.7 | 8.8 | 8.8 | top |  |
| 21 | Warden's Signet of Resolve (275983) | 8.5 |  |  |  | 8.5 | 8.7 | 8.7 | top |  |
| 22 | Tracker's Signet of Brilliance (275973) | 8.3 |  |  |  | 8.3 | 8.6 | 8.6 | top |  |
| 23 | Channeler's Ring (272406) | 8.6 |  |  |  | 8.6 | 7.4 | 7.3 | top |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (55 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 9.8 | 0.9 |  |  | 10.7 | 10.8 | 10.8 | top, current | yes |
| 3 | Infernal Lasso (219345) | 4.4 | 6.1 |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 4 | Briarwood Reed (12930) | 8.2 |  |  |  | 8.2 | 8.3 | 8.3 | top |  |
| 5 | Zarla's Snack Pouch (276744) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 6 | Eye of the Beast (13968) | 2.6 | 3.1 |  |  | 5.7 | 5.9 | 5.9 | top |  |
| 7 | Blackhand's Breadth (13965) | 2.6 | 3.1 |  |  | 5.7 | 5.9 | 5.9 | top |  |
| 8 | Jewel of the Guard Captain (270225) | 5.7 |  |  |  | 5.7 | 5.8 | 5.8 | top |  |
| 9 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 11 | Smokey's Lighter (13171) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 12 | Everlook Delivery Bot (274760) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 13 | Prism of Duality (278304) | 1.8 | 2.8 |  |  | 4.6 | 2.9 | 2.8 | top |  |
| 14 | Serenity Field (272439) | 3.8 | 0.6 |  |  | 4.4 | 4.5 | 4.5 | top |  |
| 15 | Royal Seal of Eldre'Thalas (18469) | 3.8 |  |  |  | 3.8 | 3.9 | 3.9 | top |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 17 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 18 | Second Wind (11819) | 2.7 | 0.8 |  |  | 3.5 | 3.6 | 3.6 | top |  |
| 19 | Uther's Strength (11302) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | top |  |
| 20 | Inverted Stopwatch (278975) | 3.1 |  |  |  | 3.1 | 3.3 | 3.3 | top |  |
| 24 | Ankh of Life (1713) | 1.4 |  |  |  | 1.4 | 1.5 | 1.5 | unvalued: unmodelled use |  |
| 32 | Cannonball Runner (13382) | 0.8 |  |  |  | 0.8 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 34 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 37 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 43 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (38 of 555 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 62.6 | 1.0 |  |  | 63.5 | 64.8 | 64.9 | top, top two-hand |  |
| 2 | Parallax (278671) | 63.2 |  |  |  | 63.2 | 64.4 | 64.4 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 56.2 |  |  |  | 56.2 | 57.4 | 57.4 | top, top two-hand |  |
| 4 | Astralthorn Dagger (278454) | 54.0 |  |  |  | 54.0 | 54.8 | 54.9 | top, top one-hand | yes |
| 5 | Headmaster's Charge (13937) | 52.4 | 1.3 |  |  | 53.7 | 54.6 | 54.6 | top, top two-hand |  |
| 6 | Hand of Edward the Odd (2243) | 52.3 |  |  |  | 52.3 | 53.2 | 53.2 | top, top one-hand, current |  |
| 7 | Dream's Divide (279513) | 52.0 |  |  |  | 52.0 | 51.4 | 51.3 | top, top one-hand |  |
| 8 | Mindfang (20214) | 50.9 |  |  |  | 50.9 | 51.8 | 51.8 | top, top one-hand |  |
| 9 | Rod of the Ogre Magi (18534) | 46.8 |  |  |  | 46.8 | 47.7 | 47.8 | top, top two-hand |  |
| 10 | Whiteout Staff (19101) | 45.1 |  |  |  | 45.1 | 45.9 | 45.9 | top, top two-hand |  |
| 11 | Stoneflower Staff (18353) | 44.6 |  |  |  | 44.6 | 45.4 | 45.5 | top, top two-hand |  |
| 12 | Nanaya's Control Spire (280023) | 44.3 |  |  |  | 44.3 | 45.1 | 45.1 | top, top two-hand |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 44.7 |  |  |  | 44.7 | 44.1 | 44.0 | top, top two-hand |  |
| 14 | Trindlehaven Staff (13161) | 43.7 |  |  |  | 43.7 | 44.4 | 44.4 | top, top two-hand |  |
| 15 | Gallowsbough (278664) | 43.0 |  |  |  | 43.0 | 44.0 | 44.1 | top, top two-hand |  |
| 16 | Hand of the Zealous (276397) | 42.9 |  |  |  | 42.9 | 43.8 | 43.8 | top |  |
| 17 | Dancing Sliver (15854) | 42.5 |  |  |  | 42.5 | 43.2 | 43.2 | top |  |
| 18 | Staff of Sorrow (280082) | 43.2 |  |  |  | 43.2 | 41.7 | 41.5 | top |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 41.9 |  |  |  | 41.9 | 42.5 | 42.5 | top, top one-hand |  |
| 20 | Witchblade (13964) | 41.0 |  |  |  | 41.0 | 41.7 | 41.7 | top, top one-hand |  |
| 21 | Blade of Eternal Darkness (17780) | 33.8 | 6.8 |  |  | 40.6 | 41.1 | 41.1 | top one-hand |  |
| 24 | Elderwild Construction Hammer (281586) | 39.4 |  |  |  | 39.4 | 40.0 | 40.0 | top one-hand |  |
| 25 | Grove Subjugator's Blade (287034) | 38.7 |  |  |  | 38.7 | 39.4 | 39.5 | top one-hand |  |
| 27 | Mastersmith's Hammer (18048) | 38.9 |  |  |  | 38.9 | 38.1 | 38.0 | top one-hand |  |
| 28 | Spire of the Stoneshaper (12532) | 38.2 |  |  |  | 38.2 | 38.9 | 38.9 | unvalued: unmodelled use |  |
| 30 | Energetic Rod (18321) | 37.9 |  |  |  | 37.9 | 38.4 | 38.5 | top one-hand |  |
| 87 | The Unstoppable Force (19323) | 5.8 |  |  |  | 5.8 | 6.2 | 6.3 | unvalued: unmodelled chance on hit |  |
| 121 | Fist of Stone (17733) | 0.9 |  |  |  | 0.9 | 1.0 | 1.0 | unvalued: unmodelled chance on hit |  |
| 151 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 158 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 159 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 162 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 168 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 174 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 178 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 194 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 195 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 530 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 15.8 |  |  |  | 15.8 | 16.1 | 16.1 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 14.7 |  |  |  | 14.7 | 15.0 | 15.0 | top, unvalued: unmodelled use |  |
| 3 | Spirit of Aquementas (11904) | 11.5 |  |  |  | 11.5 | 11.6 | 11.6 | top |  |
| 4 | Tome of the Lost (22253) | 11.2 |  |  |  | 11.2 | 11.4 | 11.4 | top |  |
| 5 | Obsidian Bauble (18316) | 10.9 |  |  |  | 10.9 | 11.2 | 11.2 | top |  |
| 6 | High Councillor's Scepter of Magic (15941, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 7 | Master's Rod of Magic (15942, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 8 | Eternal Rod of Magic (15989, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.5 | 10.5 | top |  |
| 9 | Elegant Scepter of Magic (15940, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 10 | Bonecaster's Star of Magic (15986, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 11 | Astral Orb of Magic (15987, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 12 | Resplendent Orb of Magic (15988, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 13 | Mystical Orb of Holy Wrath (15938, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 14 | Councillor's Scepter of Holy Wrath (15939, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 15 | Opulent Scepter of Holy Wrath (15984, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 16 | Arachnidian Branch of Holy Wrath (15985, suffix 1926) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top |  |
| 17 | Despair's End (278405) | 8.5 |  |  |  | 8.5 | 8.7 | 8.7 | top |  |
| 18 | Abjurer's Crystal of Holy Wrath (9944, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 19 | Duskwoven Branch of Holy Wrath (15936, suffix 1925) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 20 | Glowing Black Orb (20694) | 8.1 |  |  |  | 8.1 | 8.3 | 8.3 | top |  |
| 34 | Book of the Dead (13353) | 5.5 |  |  |  | 5.5 | 5.7 | 5.7 | unvalued: unmodelled use |  |
| 40 | Testament of Hope (13315) | 3.9 |  |  |  | 3.9 | 3.9 | 3.9 | unvalued: unmodelled use |  |
| 46 | Lapidis Tankard of Tidesippe (4696) | 2.7 |  |  |  | 2.7 | 2.8 | 2.8 | unvalued: unmodelled use |  |
| 64 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |

## ranged (20 of 177 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 8.9 |  |  |  | 8.9 | 9.1 | 9.1 | top |  |
| 2 | Bonecreeper Stylus (13938) | 6.8 |  |  |  | 6.8 | 6.9 | 6.9 | top |  |
| 3 | Ritssyn's Wand of Bad Mojo (22408) | 6.2 |  |  |  | 6.2 | 6.3 | 6.3 | top, current | yes |
| 4 | Oblivion's Touch (18761) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 6 | Sorrow's Reflection (278667) | 5.8 |  |  |  | 5.8 | 6.0 | 6.0 | top |  |
| 7 | Glowstar Rod of Magic (15281, suffix 990148) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 8 | Dragon Finger of Magic (15282, suffix 990148) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 9 | Lethtendris's Wand (18301) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 10 | Greater Eternal Wand (249237) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 11 | Wand of Pale Light (278305) | 4.7 |  |  |  | 4.7 | 4.8 | 4.8 | top |  |
| 12 | Torch of Light (279246) | 4.6 |  |  |  | 4.6 | 4.7 | 4.7 | top |  |
| 13 | Felflick's Fire Flicker (275837) | 4.5 |  |  |  | 4.5 | 4.6 | 4.6 | top |  |
| 14 | Ivory Wand of Holy Wrath (15279, suffix 1919) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | top |  |
| 15 | Wizard's Hand of Holy Wrath (15280, suffix 1919) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | top |  |
| 16 | Lesser Eternal Wand (249232) | 4.4 |  |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 17 | Wand of Eternal Light (22254) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | top |  |
| 18 | Noxious Shooter (17745) | 2.9 |  |  |  | 2.9 | 2.9 | 2.9 | top |  |
| 19 | Tidesong Wand (276735) | 2.0 |  |  |  | 2.0 | 2.2 | 2.2 | top |  |
| 20 | Sparklance Wand (280031) | 1.8 |  |  |  | 1.8 | 1.9 | 1.9 | top |  |

