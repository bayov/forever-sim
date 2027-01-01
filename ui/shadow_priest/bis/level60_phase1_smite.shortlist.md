# Shortlist: smite

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `176f81d0470610257045`, in 19s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 7.4% (below 17% spell hit).

Final set: spell hit 8.6% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 2.7909, SpellHaste 1.8823, Hit 1.1298, SpellPower 0.5528, SpellDamage 0.5528, HolyPower 0.4499
- below 17% spell hit: Crit 2.8282, SpellHaste 2.0099, SpellPower 0.5559, SpellDamage 0.5559, HolyPower 0.4512, MP5 0.2371
- above 17% spell hit: Crit 2.8282, SpellHaste 2.0033, SpellPower 0.5559, SpellDamage 0.5559, HolyPower 0.4512, MP5 0.2372

## head (27 of 384 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 22.1 |  |  | 3.3 | 25.4 | 25.5 | 25.6 | top, current |  |
| 2 | Crown of Conviction (280924) | 20.4 |  |  | 2.3 | 22.7 | 21.5 | 21.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Tempestwing Circlet (278280) | 21.3 |  |  |  | 21.3 | 21.4 | 21.4 | top |  |
| 4 | Spellweaver's Turban (22267) | 21.1 |  |  |  | 21.1 | 20.3 | 20.1 | top |  |
| 5 | Crown of the Hollow Queen (278615) | 21.0 |  |  |  | 21.0 | 20.1 | 19.9 | top |  |
| 6 | Circlet of Preserved Moments (278940) | 20.1 |  |  |  | 20.1 | 20.1 | 20.1 | top |  |
| 7 | Crimson Felt Hat (18727) | 19.8 |  |  |  | 19.8 | 19.9 | 19.9 | top |  |
| 8 | Master's Hat of Magic (10250, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 9 | Eternal Crown of Magic (14332, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 10 | The Postmaster's Band (13390) | 13.9 |  |  | 4.2 | 18.1 | 18.1 | 18.1 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 11 | High Councillor's Circlet of Magic (10139, suffix 990568) | 17.7 |  |  |  | 17.7 | 17.8 | 17.8 | top |  |
| 12 | Celestial Crown of Magic (14312, suffix 990568) | 17.7 |  |  |  | 17.7 | 17.8 | 17.8 | top |  |
| 13 | Resplendent Circlet of Magic (14322, suffix 990568) | 17.7 |  |  |  | 17.7 | 17.8 | 17.8 | top |  |
| 14 | Virtuous Crown (226947) | 14.2 |  |  | 3.3 | 17.6 | 17.6 | 17.6 | top |  |
| 15 | Dreadmist Mask (16698) | 13.4 |  |  | 3.3 | 16.8 | 16.8 | 16.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Hood of Twisted Renewal (278247) | 16.7 |  |  |  | 16.7 | 16.8 | 16.8 | top |  |
| 17 | Elegant Circlet of Holy Wrath (10219, suffix 1938) | 16.6 |  |  |  | 16.6 | 16.7 | 16.7 | top |  |
| 18 | Bonecaster's Crown of Holy Wrath (14307, suffix 1938) | 16.6 |  |  |  | 16.6 | 16.7 | 16.7 | top |  |
| 19 | Councillor's Circlet of Holy Wrath (10097, suffix 1937) | 16.2 |  |  |  | 16.2 | 16.2 | 16.2 | top |  |
| 21 | Arachnidian Circlet of Magic (14293, suffix 990298) | 15.5 |  |  |  | 15.5 | 15.6 | 15.6 | top |  |
| 22 | Halo of Conviction (280918) | 13.8 |  |  | 1.6 | 15.4 | 15.4 | 15.4 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 28 | Magister's Crown (16686) | 11.1 |  |  | 3.3 | 14.4 | 14.4 | 14.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Devout Crown (16693) | 10.1 |  |  | 3.3 | 13.4 | 13.4 | 13.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Ironweave Cowl (22302) | 9.2 |  |  | 2.7 | 11.9 | 11.9 | 12.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Halo of Transcendence (16921) | 7.7 |  |  |  | 7.7 | 7.7 | 7.7 | unvalued: Vestments of Transcendence: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (23 of 391 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 17.1 |  |  |  | 17.1 | 16.1 | 15.9 | top, current |  |
| 2 | Orb of the Darkmoon (19426) | 13.6 |  |  |  | 13.6 | 13.7 | 13.7 | top |  |
| 3 | Shockseed Amulet (278546) | 11.9 |  |  |  | 11.9 | 12.0 | 12.0 | top |  |
| 4 | Umbrinoth's Heart (278913) | 10.6 |  |  |  | 10.6 | 10.7 | 10.7 | top |  |
| 5 | Lady Maye's Pendant (14558) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 6 | Beads of Ogre Mojo (22149) | 9.3 |  |  |  | 9.3 | 9.3 | 9.3 | top |  |
| 7 | Conqueror's Pendant (270126) | 9.2 |  |  |  | 9.2 | 9.2 | 9.2 | top |  |
| 8 | Archlight Talisman (15856) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 9 | Demon Worshipper's Necklace (287035) | 8.1 |  |  |  | 8.1 | 8.1 | 8.1 | top, conditional |  |
| 10 | Illegible Dogtags (274384) | 8.0 |  |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 11 | Museum Keeper's Chain (281636) | 8.0 |  |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 12 | Whisperchain Amulet (278453) | 7.6 |  |  |  | 7.6 | 7.7 | 7.7 | top |  |
| 13 | Nacreous Shell Necklace (22403) | 7.6 |  |  |  | 7.6 | 6.6 | 6.5 | top |  |
| 14 | Jeweled Amulet of Cainwyn (1443) | 7.5 |  |  |  | 7.5 | 7.5 | 7.5 | top |  |
| 15 | Animated Chain Necklace (18723) | 7.3 |  |  |  | 7.3 | 7.4 | 7.4 | top |  |
| 16 | Courier's Clasp (279833) | 6.9 |  |  |  | 6.9 | 6.9 | 6.9 | top, conditional |  |
| 17 | Braided Seer Stones (282019) | 6.9 |  |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 18 | Frost's Whisper Pendant (281281) | 6.6 |  |  |  | 6.6 | 6.7 | 6.7 | top |  |
| 19 | Emberfury Talisman (12929) | 6.4 |  |  |  | 6.4 | 6.4 | 6.5 | top |  |
| 20 | Elder Magus Pendant (18397) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 57 | Lei of Lilies (1315) | 2.4 |  |  |  | 2.4 | 2.4 | 2.4 | unvalued: unmodelled use |  |
| 61 | Hunter's Trophy (278980) | 2.2 |  |  |  | 2.2 | 0.6 | 0.4 | conditional |  |
| 110 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (28 of 355 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 20.0 |  |  |  | 20.0 | 20.1 | 20.1 | top, current |  |
| 2 | Deepburn Mantle (278946) | 19.2 |  |  |  | 19.2 | 17.9 | 17.7 | top |  |
| 3 | Virtuous Epaulets (226955) | 13.9 |  |  | 3.3 | 17.2 | 16.3 | 16.1 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 16.5 |  |  |  | 16.5 | 15.2 | 15.0 | top |  |
| 5 | Mantle of Conviction (280923) | 13.0 |  |  | 2.3 | 15.3 | 14.2 | 14.1 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Argent Shoulders (19059) | 14.8 |  |  |  | 14.8 | 14.9 | 14.9 | top |  |
| 7 | Mantle of the Timbermaw (19050) | 14.2 |  |  |  | 14.2 | 14.3 | 14.3 | top |  |
| 8 | Master's Mantle of Magic (10253, suffix 990447) | 13.8 |  |  |  | 13.8 | 13.9 | 13.9 | top |  |
| 9 | Eternal Spaulders of Magic (14335, suffix 990447) | 13.8 |  |  |  | 13.8 | 13.9 | 13.9 | top |  |
| 10 | Burial Shawl (18681) | 13.7 |  |  |  | 13.7 | 13.7 | 13.7 | top |  |
| 11 | Mantle of Conviction (273922) | 11.3 |  |  | 2.3 | 13.6 | 12.7 | 12.6 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 12 | High Councillor's Mantle of Holy Wrath (10142, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 13 | Elegant Mantle of Holy Wrath (10210, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 14 | Resplendent Epaulets of Holy Wrath (14325, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 15 | Pauldrons of Conviction (280917) | 11.3 |  |  | 1.6 | 12.8 | 12.9 | 12.9 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 16 | Spritewing Mantle (278263) | 12.7 |  |  |  | 12.7 | 12.8 | 12.8 | top |  |
| 17 | Legion Commander Mantle (278922) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 18 | Dreadmist Mantle (16701) | 8.9 |  |  | 3.3 | 12.2 | 12.2 | 12.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Celestial Pauldrons of Magic (14316, suffix 990392) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 20 | Shoulders of the First Priestess (279487) | 11.8 |  |  |  | 11.8 | 11.9 | 11.9 | top |  |
| 21 | Defiler's Epaulets (20176) | 10.8 |  |  | 1.0 | 11.8 | 11.9 | 11.9 | set partner |  |
| 25 | Pauldrons of Conviction (273926) | 10.0 |  |  | 1.6 | 11.6 | 11.7 | 11.7 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 26 | Necropile Mantle (14633) | 8.5 |  |  | 3.1 | 11.6 | 11.6 | 11.7 | set partner |  |
| 28 | Magister's Mantle (16689) | 8.0 |  |  | 3.3 | 11.4 | 11.3 | 11.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Virtuous Mantle (226951) | 7.9 |  |  | 3.3 | 11.3 | 11.3 | 11.3 | set partner |  |
| 36 | Devout Mantle (16695) | 6.8 |  |  | 3.3 | 10.1 | 10.1 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ironweave Mantle (22305) | 7.2 |  |  | 2.7 | 9.9 | 10.0 | 10.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (21 of 938 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 13.6 |  |  |  | 13.6 | 12.6 | 12.5 | top, current |  |
| 2 | Sapphiron Drape (17078) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 3 | Arcanoweave Cloak (272411) | 11.2 |  |  |  | 11.2 | 10.3 | 10.1 | top |  |
| 4 | Cloak of Wild Majesty (280205) | 10.9 |  |  |  | 10.9 | 11.0 | 11.0 | top |  |
| 5 | Decayer's Drape (278270) | 10.9 |  |  |  | 10.9 | 10.0 | 9.8 | top |  |
| 6 | Drape of the Black March (278917) | 10.4 |  |  |  | 10.4 | 10.4 | 10.5 | top |  |
| 7 | Amplifying Cloak (18350) | 10.2 |  |  |  | 10.2 | 10.2 | 10.2 | top |  |
| 8 | Shroud of Vitality (278317) | 10.0 |  |  |  | 10.0 | 10.1 | 10.1 | top |  |
| 9 | Master's Cloak of Magic (10249, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 10 | Adventurer's Cape of Magic (10258, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 11 | Masterwork Cape of Magic (10267, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 12 | Supreme Cape of Magic (15437, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 13 | Spritecaster Cape (11623) | 9.7 |  |  |  | 9.7 | 9.7 | 9.7 | top |  |
| 14 | Hide of the Wild (18510) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | top |  |
| 15 | Shroud of the Exile (15421) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 16 | High Councillor's Cloak of Holy Wrath (10138, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 18 | Mercurial Cloak of Holy Wrath (10159, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 19 | Elegant Cloak of Holy Wrath (10212, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 21 | Eternal Cloak of Holy Wrath (14331, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 22 | Magnificent Cloak of Holy Wrath (15671, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 56 | Eskhandar's Pelt (18204) | 4.2 |  |  |  | 4.2 | 3.3 | 3.2 | conditional |  |

## chest (26 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vest of Unshackled Beasts (278541) | 21.3 |  |  |  | 21.3 | 21.3 | 21.3 | top, conditional |  |
| 2 | Robe of Withered Boughs (278236) | 21.1 |  |  |  | 21.1 | 19.2 | 18.9 | top, current |  |
| 3 | Garb of Conviction (280919) | 18.8 |  |  | 2.3 | 21.1 | 19.3 | 19.0 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 4 | The Postmaster's Tunic (13388) | 14.8 |  |  | 4.2 | 19.1 | 19.1 | 19.1 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 5 | Master's Vest of Magic (10246, suffix 990589) | 18.8 |  |  |  | 18.8 | 18.9 | 18.9 | top |  |
| 6 | Master's Robe of Magic (10254, suffix 990589) | 18.8 |  |  |  | 18.8 | 18.9 | 18.9 | top |  |
| 7 | Eternal Chestguard of Magic (14328, suffix 990589) | 18.8 |  |  |  | 18.8 | 18.9 | 18.9 | top |  |
| 8 | Eternal Wraps of Magic (14336, suffix 990589) | 18.8 |  |  |  | 18.8 | 18.9 | 18.9 | top |  |
| 9 | High Councillor's Tunic of Magic (10135, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 10 | High Councillor's Robe of Magic (10143, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 11 | Resplendent Tunic of Magic (14318, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 12 | Resplendent Robes of Magic (14326, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 13 | Darlissa's Embrace (278964) | 18.0 |  |  |  | 18.0 | 18.1 | 18.1 | top |  |
| 14 | Robe of Everlasting Night (18385) | 18.0 |  |  |  | 18.0 | 18.1 | 18.1 | top |  |
| 15 | Elegant Robes of Magic (10215, suffix 990568) | 17.7 |  |  |  | 17.7 | 17.8 | 17.8 | top |  |
| 16 | Elegant Tunic of Magic (10218, suffix 990568) | 17.7 |  |  |  | 17.7 | 17.8 | 17.8 | top |  |
| 17 | Celestial Tunic of Magic (14308, suffix 990568) | 17.7 |  |  |  | 17.7 | 17.8 | 17.8 | top |  |
| 18 | Celestial Silk Robes of Magic (14317, suffix 990568) | 17.7 |  |  |  | 17.7 | 17.8 | 17.8 | top |  |
| 19 | Robes of Conviction (280912) | 15.6 |  |  | 1.6 | 17.1 | 17.3 | 17.3 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 20 | Alanna's Embrace (13314) | 17.2 |  |  |  | 17.2 | 17.2 | 17.2 | top |  |
| 30 | Necropile Robe (14626) | 12.5 |  |  | 3.1 | 15.6 | 15.7 | 15.7 | set partner |  |
| 31 | Magister's Robes (16688) | 12.4 |  |  | 3.3 | 15.7 | 15.7 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Devout Robe (16690) | 10.1 |  |  | 3.3 | 13.4 | 13.4 | 13.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Dreadmist Robe (16700) | 5.7 |  |  | 3.3 | 9.0 | 9.0 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Ironweave Robe (22301) | 3.5 |  |  | 2.7 | 6.2 | 6.2 | 6.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (23 of 310 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 14.6 |  |  |  | 14.6 | 14.7 | 14.7 | top, current |  |
| 2 | Dryad's Wrist Bindings (19596) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 3 | Bracers of the Unmade King (280208) | 12.7 |  |  |  | 12.7 | 12.7 | 12.7 | top |  |
| 4 | Moonwake Bands (278210) | 11.4 |  |  |  | 11.4 | 10.5 | 10.3 | top |  |
| 5 | Virtuous Wraps (226953) | 7.8 |  |  | 3.3 | 11.1 | 11.1 | 11.1 | top |  |
| 6 | Shackles of Lost Sisters (278505) | 10.0 |  |  |  | 10.0 | 10.1 | 10.1 | top |  |
| 7 | High Councillor's Bracers of Magic (10136, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 9 | Eternal Bindings of Magic (14330, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 10 | Virtuous Bracers (226949) | 6.5 |  |  | 3.3 | 9.8 | 9.8 | 9.8 | top |  |
| 11 | Sublime Wristguards (18497) | 9.2 |  |  |  | 9.2 | 9.2 | 9.2 | top |  |
| 12 | Necropile Cuffs (14629) | 6.0 |  |  | 3.1 | 9.1 | 9.1 | 9.1 | top |  |
| 13 | Elegant Bracers of Holy Wrath (10213, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 14 | Resplendent Bracelets of Holy Wrath (14320, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 15 | Dreadmist Bracers (16703) | 5.5 |  |  | 3.3 | 8.8 | 8.8 | 8.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Mardenholde Armbands (278570) | 8.6 |  |  |  | 8.6 | 8.7 | 8.7 | top |  |
| 17 | Councillor's Cuffs of Holy Wrath (10096, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.6 | 8.6 | top |  |
| 18 | Mystical Bracers of Holy Wrath (10173, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.6 | 8.6 | top |  |
| 19 | Bonecaster's Bindings of Holy Wrath (14301, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.6 | 8.6 | top |  |
| 20 | Celestial Bindings of Holy Wrath (14311, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.6 | 8.6 | top |  |
| 21 | Devout Bracers (16697) | 5.0 |  |  | 3.3 | 8.4 | 8.4 | 8.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Magister's Bindings (16683) | 3.3 |  |  | 3.3 | 6.6 | 6.6 | 6.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ironweave Bracers (22313) | 2.3 |  |  | 2.7 | 5.0 | 4.5 | 4.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (25 of 365 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 20.5 |  |  |  | 20.5 | 20.6 | 20.6 | top, current |  |
| 2 | Virtuous Hands (226958) | 14.5 |  |  | 3.3 | 17.9 | 17.9 | 17.9 | top |  |
| 3 | Sandworm Skin Gloves (20716) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top |  |
| 4 | Hands of Power (13253) | 15.2 |  |  |  | 15.2 | 15.3 | 15.3 | top |  |
| 5 | Gloves of Conviction (280920) | 11.7 |  |  | 2.3 | 14.0 | 14.0 | 13.9 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Master's Gloves of Magic (10251, suffix 990447) | 13.8 |  |  |  | 13.8 | 13.9 | 13.9 | top |  |
| 7 | Eternal Gloves of Magic (14333, suffix 990447) | 13.8 |  |  |  | 13.8 | 13.9 | 13.9 | top |  |
| 8 | High Councillor's Gloves of Holy Wrath (10140, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 9 | Resplendent Gauntlets of Holy Wrath (14323, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 10 | Grips of Tortured Worlds (278923) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 11 | Virtuous Mitts (226950) | 8.9 |  |  | 3.3 | 12.2 | 12.3 | 12.3 | top |  |
| 12 | Handguards of Conviction (280913) | 10.6 |  |  | 1.6 | 12.2 | 12.3 | 12.3 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 13 | Elegant Gloves of Magic (10214, suffix 990392) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 14 | Celestial Handwraps of Magic (14314, suffix 990392) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 15 | Earth Warder's Gloves (21318) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 16 | Mana Shaping Handwraps (22256) | 11.8 |  |  |  | 11.8 | 11.9 | 11.9 | top |  |
| 17 | Councillor's Gloves of Holy Wrath (10099, suffix 1930) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 18 | Bonecaster's Gloves of Holy Wrath (14302, suffix 1930) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 19 | Magister's Gloves (16684) | 8.2 |  |  | 3.3 | 11.5 | 11.5 | 11.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Radiant Gloves (254105) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 22 | Gloves of Conviction (273921) | 9.0 |  |  | 2.3 | 11.2 | 11.3 | 11.2 | unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 29 | Devout Gloves (16692) | 6.9 |  |  | 3.3 | 10.2 | 10.2 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Handguards of Conviction (273925) | 8.3 |  |  | 1.6 | 9.9 | 9.9 | 10.0 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 38 | Dreadmist Wraps (16705) | 4.9 |  |  | 3.3 | 8.2 | 7.2 | 7.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Ironweave Gloves (22304) | 2.7 |  |  | 2.7 | 5.4 | 5.4 | 5.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (24 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 18.4 |  |  |  | 18.4 | 17.4 | 17.3 | top, current |  |
| 2 | Belt of the Archmage (18405) | 16.7 |  |  |  | 16.7 | 16.7 | 16.8 | top |  |
| 3 | Belt of Restorative Gales (278272) | 15.4 |  |  |  | 15.4 | 15.5 | 15.5 | top |  |
| 4 | Magician's Cord (272393) | 14.6 |  |  |  | 14.6 | 14.7 | 14.7 | top |  |
| 5 | Virtuous Cord (226954) | 10.5 |  |  | 3.3 | 13.8 | 13.9 | 13.9 | top |  |
| 6 | Defiance Waistcord (278986) | 13.7 |  |  |  | 13.7 | 13.8 | 13.8 | top |  |
| 7 | High Councillor's Sash of Holy Wrath (10144, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 8 | Master's Belt of Holy Wrath (10255, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 9 | Eternal Cord of Holy Wrath (14337, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 10 | Defiler's Cloth Girdle (20163) | 11.7 |  |  | 1.0 | 12.7 | 12.8 | 12.8 | top |  |
| 11 | Elegant Belt of Magic (10216, suffix 990392) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 12 | Resplendent Belt of Magic (14327, suffix 990392) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 13 | Dreadmist Belt (16702) | 8.8 |  |  | 3.3 | 12.2 | 12.2 | 12.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Frostwolf Cloth Belt (19090) | 11.9 |  |  |  | 11.9 | 11.9 | 11.9 | top |  |
| 15 | Sash of the Broodmother (278548) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 16 | Virtuous Belt (226948) | 8.4 |  |  | 3.3 | 11.7 | 11.8 | 11.8 | top |  |
| 17 | Bonecaster's Belt of Holy Wrath (14304, suffix 1930) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 18 | Celestial Belt of Holy Wrath (14309, suffix 1930) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 19 | Cincture of Possession (278428) | 11.7 |  |  |  | 11.7 | 11.7 | 11.6 | top |  |
| 20 | Webwoven Sash (278659) | 11.3 |  |  |  | 11.3 | 10.4 | 10.3 | top, conditional |  |
| 21 | Councillor's Sash of Magic (10103, suffix 990433) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | top |  |
| 24 | Magister's Belt (16685) | 7.5 |  |  | 3.3 | 10.8 | 10.8 | 10.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Devout Belt (16696) | 6.7 |  |  | 3.3 | 10.0 | 10.0 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Ironweave Belt (22306) | 2.7 |  |  | 2.7 | 5.4 | 5.4 | 5.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (28 of 396 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Leggings (226956) | 18.2 |  |  | 3.3 | 21.6 | 21.6 | 21.7 | top |  |
| 2 | Pants of Conviction (280922) | 19.1 |  |  | 2.3 | 21.4 | 21.5 | 21.5 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Moonscribe Trousers (278520) | 21.0 |  |  |  | 21.0 | 20.1 | 20.0 | top, current |  |
| 4 | Outrider's Silk Leggings (22747) | 20.5 |  |  |  | 20.5 | 20.6 | 20.7 | top |  |
| 5 | Wildweave Pants (278389) | 20.6 |  |  |  | 20.6 | 19.1 | 18.9 | top |  |
| 6 | Skyshroud Leggings (13170) | 18.8 |  |  |  | 18.8 | 18.9 | 18.9 | top |  |
| 7 | High Councillor's Pants of Magic (10141, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 8 | Master's Leggings of Magic (10252, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 9 | Eternal Sarong of Magic (14334, suffix 990558) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top |  |
| 10 | Dreadspun Legwraps (278934) | 18.3 |  |  |  | 18.3 | 16.9 | 16.8 | top |  |
| 11 | Pants of Conviction (273920) | 15.9 |  |  | 2.3 | 18.2 | 18.2 | 18.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 12 | Elegant Leggings of Magic (10217, suffix 990568) | 17.7 |  |  |  | 17.7 | 17.8 | 17.8 | top |  |
| 13 | Lucid Slumber Leggings (278448) | 17.5 |  |  |  | 17.5 | 17.6 | 17.6 | top |  |
| 14 | Ghostweave Pants (14144) | 17.1 |  |  |  | 17.1 | 17.2 | 17.2 | top |  |
| 15 | The Postmaster's Trousers (13389) | 12.7 |  |  | 4.2 | 17.0 | 17.0 | 17.0 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 16 | Celestial Kilt of Holy Wrath (14315, suffix 1938) | 16.6 |  |  |  | 16.6 | 16.7 | 16.7 | top |  |
| 17 | Resplendent Sarong of Holy Wrath (14324, suffix 1938) | 16.6 |  |  |  | 16.6 | 16.7 | 16.7 | top |  |
| 18 | Councillor's Pants of Holy Wrath (10101, suffix 1937) | 16.2 |  |  |  | 16.2 | 16.2 | 16.2 | top |  |
| 19 | Bonecaster's Sarong of Holy Wrath (14305, suffix 1937) | 16.2 |  |  |  | 16.2 | 16.2 | 16.2 | top |  |
| 20 | Spiritshroud Leggings (12965) | 15.6 |  |  |  | 15.6 | 15.7 | 15.7 | top |  |
| 23 | Dreadmist Leggings (16699) | 12.2 |  |  | 3.3 | 15.5 | 15.5 | 15.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Leggings of Conviction (280915) | 13.1 |  |  | 1.6 | 14.7 | 14.8 | 14.8 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 32 | Virtuous Skirt (226946) | 11.0 |  |  | 3.3 | 14.3 | 14.3 | 14.3 | set partner |  |
| 34 | Magister's Leggings (16687) | 10.5 |  |  | 3.3 | 13.8 | 12.9 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Devout Skirt (16694) | 10.3 |  |  | 3.3 | 13.6 | 13.6 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Leggings of Conviction (273924) | 11.9 |  |  | 1.6 | 13.5 | 13.6 | 13.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 39 | Necropile Leggings (14632) | 9.5 |  |  | 3.1 | 12.7 | 12.7 | 12.7 | set partner |  |
| 57 | Ironweave Pants (22303) | 4.3 |  |  | 2.7 | 6.9 | 6.0 | 5.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (27 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Slippers (226959) | 16.4 |  |  | 3.3 | 19.7 | 19.8 | 19.8 | top, current |  |
| 2 | Treads of Conviction (280921) | 13.9 |  |  | 2.3 | 16.1 | 15.2 | 15.1 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Footpads of Final Judgment (278976) | 14.8 |  |  |  | 14.8 | 14.9 | 14.9 | top, conditional |  |
| 4 | Footwraps of the Fallen Watch (278254) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top, conditional |  |
| 5 | Treads of Conviction (273923) | 12.0 |  |  | 2.3 | 14.3 | 13.4 | 13.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Master's Boots of Magic (10247, suffix 990447) | 13.8 |  |  |  | 13.8 | 13.9 | 13.9 | top |  |
| 7 | Necropile Boots (14631) | 10.5 |  |  | 3.1 | 13.6 | 13.6 | 13.7 | top |  |
| 8 | Venomspew Footpads (275606) | 13.2 |  |  |  | 13.2 | 13.3 | 13.3 | top |  |
| 9 | Omnicast Boots (11822) | 13.2 |  |  |  | 13.2 | 13.2 | 13.2 | top |  |
| 10 | Footwraps of Serenity (278455) | 13.1 |  |  |  | 13.1 | 13.2 | 13.2 | top |  |
| 11 | High Councillor's Boots of Holy Wrath (10137, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 12 | Eternal Boots of Holy Wrath (14329, suffix 1932) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 13 | Sayaadstep Sandals (278556) | 13.0 |  |  |  | 13.0 | 13.0 | 13.0 | top |  |
| 14 | The Postmaster's Treads (13391) | 8.6 |  |  | 4.2 | 12.8 | 12.8 | 12.9 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 15 | Virtuous Sandals (226952) | 9.4 |  |  | 3.3 | 12.8 | 12.8 | 12.8 | top |  |
| 16 | Dragonrider Boots (18102) | 12.6 |  |  |  | 12.6 | 12.6 | 12.6 | top |  |
| 17 | Magister's Boots (16682) | 9.3 |  |  | 3.3 | 12.6 | 12.6 | 12.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Elegant Boots of Magic (10211, suffix 990392) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 19 | Celestial Slippers of Magic (14310, suffix 990392) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 20 | Resplendent Boots of Magic (14319, suffix 990392) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 22 | Boots of Conviction (280914) | 9.8 |  |  | 1.6 | 11.4 | 11.4 | 11.4 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 23 | Dreadmist Sandals (16704) | 8.0 |  |  | 3.3 | 11.3 | 11.4 | 11.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Boots of Conviction (273927) | 8.1 |  |  | 1.6 | 9.7 | 9.7 | 9.8 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 35 | Devout Sandals (16691) | 6.4 |  |  | 3.3 | 9.7 | 9.7 | 9.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Defiler's Cloth Boots (20159) | 8.4 |  |  | 1.0 | 9.4 | 9.5 | 9.5 | set partner |  |
| 51 | Ironweave Boots (22311) | 3.4 |  |  | 2.7 | 6.1 | 5.1 | 5.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Stormcloth Boots (10039) | 4.8 |  |  |  | 4.8 | 4.8 | 4.8 | unvalued: set not in the sim |  |

## finger (23 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | The Postmaster's Seal (13392) | 9.5 |  |  | 4.2 | 13.7 | 13.8 | 13.8 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 2 | Warden's Signet of Brilliance (275982) | 13.2 |  |  |  | 13.2 | 13.3 | 13.3 | top, current |  |
| 3 | Signet of Darkhallow (278981) | 12.3 |  |  |  | 12.3 | 11.2 | 11.0 | top, current |  |
| 4 | Ring of Violet Diamonds (278921) | 12.1 |  |  |  | 12.1 | 12.1 | 12.1 | top |  |
| 5 | Purified Loop (278927) | 12.0 |  |  |  | 12.0 | 12.1 | 12.1 | top |  |
| 6 | Maiden's Circle (13001) | 11.9 |  |  |  | 11.9 | 11.9 | 11.9 | top |  |
| 7 | Watcher's Signet of Brilliance (275977) | 11.4 |  |  |  | 11.4 | 11.5 | 11.5 | top |  |
| 8 | Eye of Orgrimmar (12545) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | top |  |
| 9 | Astraea's Promise (278498) | 11.1 |  |  |  | 11.1 | 11.2 | 11.2 | top |  |
| 10 | Jereman's Bauble (275738) | 11.0 |  |  |  | 11.0 | 11.0 | 11.0 | top |  |
| 11 | Band of the Damned (276073) | 10.8 |  |  |  | 10.8 | 10.8 | 10.8 | top |  |
| 12 | Band of the Bound Wyrm (278395) | 10.0 |  |  |  | 10.0 | 8.8 | 8.6 | top, conditional |  |
| 13 | Warden's Signet of Resolve (275983) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | top |  |
| 14 | Votive Ring (278519) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | top |  |
| 15 | Nighthunt Signet (278547) | 9.3 |  |  |  | 9.3 | 9.4 | 9.4 | top |  |
| 16 | Don Mauricio's Band of Domination (22433) | 9.2 |  |  |  | 9.2 | 9.3 | 9.3 | top |  |
| 17 | Ring of Feral Hunger (279512) | 9.1 |  |  |  | 9.1 | 9.2 | 9.2 | top |  |
| 18 | Advisor's Ring (19518) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 19 | Darkened Apotheosis Signet (280213) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 20 | Dragonslayer's Signet (18403) | 8.7 |  |  |  | 8.7 | 8.8 | 8.8 | top |  |
| 21 | Tracker's Signet of Brilliance (275973) | 8.6 |  |  |  | 8.6 | 8.7 | 8.7 | top |  |
| 66 | Loop of Lingering Echoes (278433) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | conditional |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Weakness Analyzer (272438) | 9.9 | 0.4 |  |  | 10.4 | 10.4 | 10.4 | top, current | yes |
| 2 | Briarwood Reed (12930) | 8.3 |  |  |  | 8.3 | 8.3 | 8.3 | top, conditional |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, current |  |
| 4 | Prism of Duality (278304) | 1.4 | 6.8 |  |  | 8.1 | 6.9 | 6.8 | top, conditional | yes |
| 5 | Infernal Lasso (219345) | 4.4 | 2.9 |  |  | 7.3 | 7.4 | 7.4 | top |  |
| 6 | Cannonball Runner (13382) | 0.6 | 5.6 |  |  | 6.2 | 5.7 | 5.6 | top, conditional |  |
| 7 | Zarla's Snack Pouch (276744) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 8 | Jewel of the Guard Captain (270225) | 5.8 |  |  |  | 5.8 | 5.9 | 5.9 | top, conditional |  |
| 9 | Draconic Infused Emblem (22268) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top, conditional |  |
| 10 | Second Wind (11819) | 2.8 | 2.3 |  |  | 5.1 | 5.1 | 5.1 | top, conditional |  |
| 11 | Serenity Field (272439) | 3.9 | 0.5 |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 12 | Blackhand's Breadth (13965) | 2.8 | 1.5 |  |  | 4.2 | 4.3 | 4.3 | top, conditional |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 14 | Royal Seal of Eldre'Thalas (18469) | 3.9 |  |  |  | 3.9 | 3.9 | 3.9 | top |  |
| 15 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | top |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top, conditional |  |
| 17 | Smokey's Lighter (13171) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | top, conditional |  |
| 18 | Eye of the Beast (13968) | 2.8 | 0.6 |  |  | 3.4 | 3.4 | 3.4 | top |  |
| 19 | Uther's Strength (11302) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | top |  |
| 20 | Burst of Knowledge (11832) | 1.8 | 1.4 |  |  | 3.2 | 3.3 | 3.3 | top |  |
| 25 | Ankh of Life (1713) | 1.6 |  |  |  | 1.6 | 1.6 | 1.6 | unvalued: unmodelled use |  |
| 30 | Left Tusk of Umbrinoth (278990) | 1.2 |  |  |  | 1.2 | 0.1 | 0.0 | conditional |  |
| 32 | Rune of the Guard Captain (19120) | 0.8 |  |  |  | 0.8 | 0.1 | 0.0 | conditional |  |
| 35 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 36 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 42 | Golden Banana (270226) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | conditional |  |
| 43 | Flamebreak Talisman (280071) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | conditional |  |
| 45 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 55 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 57 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 77 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 100 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 112 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 114 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (46 of 555 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 63.6 | 3.2 |  |  | 66.8 | 67.2 | 67.2 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 63.6 |  |  |  | 63.6 | 64.2 | 64.2 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 57.2 |  |  |  | 57.2 | 57.5 | 57.5 | top, top two-hand |  |
| 4 | Headmaster's Charge (13937) | 53.5 | 1.8 |  |  | 55.3 | 55.6 | 55.6 | top, top two-hand |  |
| 5 | Astralthorn Dagger (278454) | 54.8 |  |  |  | 54.8 | 55.1 | 55.1 | top, top one-hand, current | yes |
| 6 | Hand of Edward the Odd (2243) | 53.1 |  |  |  | 53.1 | 53.4 | 53.4 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 52.3 |  |  |  | 52.3 | 51.6 | 51.5 | top, top one-hand |  |
| 8 | Mindfang (20214) | 51.7 |  |  |  | 51.7 | 52.0 | 52.0 | top, top one-hand |  |
| 9 | Rod of the Ogre Magi (18534) | 47.7 |  |  |  | 47.7 | 47.9 | 47.9 | top, top two-hand |  |
| 10 | Whiteout Staff (19101) | 45.6 |  |  |  | 45.6 | 45.8 | 45.9 | top, top two-hand |  |
| 11 | Stoneflower Staff (18353) | 45.2 |  |  |  | 45.2 | 45.4 | 45.4 | top, top two-hand |  |
| 12 | Nanaya's Control Spire (280023) | 45.2 |  |  |  | 45.2 | 45.4 | 45.3 | top, top two-hand |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 44.9 |  |  |  | 44.9 | 44.1 | 44.0 | top, top two-hand |  |
| 14 | Trindlehaven Staff (13161) | 44.3 |  |  |  | 44.3 | 44.6 | 44.6 | top, top two-hand |  |
| 15 | Gallowsbough (278664) | 43.7 |  |  |  | 43.7 | 43.9 | 43.9 | top |  |
| 16 | Hand of the Zealous (276397) | 43.6 |  |  |  | 43.6 | 43.9 | 43.9 | top |  |
| 17 | Dancing Sliver (15854) | 43.4 |  |  |  | 43.4 | 43.6 | 43.6 | top |  |
| 18 | Staff of Sorrow (280082) | 43.4 |  |  |  | 43.4 | 42.1 | 41.9 | top |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 42.5 |  |  |  | 42.5 | 42.7 | 42.7 | top, top one-hand |  |
| 20 | Bough of the World Tree (266152) | 42.3 |  |  |  | 42.3 | 42.5 | 42.5 | top |  |
| 21 | Witchblade (13964) | 41.6 |  |  |  | 41.6 | 41.8 | 41.7 | top one-hand |  |
| 22 | Blade of Eternal Darkness (17780) | 34.3 | 7.0 |  |  | 41.2 | 41.4 | 41.4 | top one-hand |  |
| 25 | Elderwild Construction Hammer (281586) | 40.0 |  |  |  | 40.0 | 40.2 | 40.2 | top one-hand |  |
| 26 | Grove Subjugator's Blade (287034) | 39.2 |  |  |  | 39.2 | 39.5 | 39.5 | top one-hand |  |
| 27 | Mastersmith's Hammer (18048) | 39.0 |  |  |  | 39.0 | 38.3 | 38.2 | top one-hand |  |
| 28 | Spire of the Stoneshaper (12532) | 38.7 |  |  |  | 38.7 | 38.9 | 38.9 | unvalued: unmodelled use |  |
| 29 | Energetic Rod (18321) | 38.4 |  |  |  | 38.4 | 38.6 | 38.6 | top one-hand |  |
| 86 | The Unstoppable Force (19323) | 6.1 |  |  |  | 6.1 | 6.3 | 6.3 | unvalued: unmodelled chance on hit |  |
| 98 | Bonecrusher (18420) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | conditional |  |
| 111 | Secare'alas, Edge of Shattering Skies (278461) | 1.7 |  |  |  | 1.7 | 0.5 | 0.3 | conditional |  |
| 112 | Deepscar Knucklebreaker (278555) | 1.6 |  |  |  | 1.6 | 1.6 | 1.6 | conditional |  |
| 120 | Fist of Stone (17733) | 1.0 |  |  |  | 1.0 | 1.1 | 1.1 | unvalued: unmodelled chance on hit |  |
| 123 | Abysswalker Greathammer (280206) | 0.8 |  |  |  | 0.8 | 0.9 | 0.9 | conditional |  |
| 145 | Beastbreaker (278222) | 0.2 |  |  |  | 0.2 | 0.2 | 0.3 | conditional |  |
| 151 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 158 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 159 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 162 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 168 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 172 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 174 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 178 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 194 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 195 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 205 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## offhand (23 of 530 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 15.0 | 16.4 |  |  | 31.4 | 31.5 | 31.5 | top |  |
| 2 | Book of the Dead (13353) | 5.6 | 16.5 |  |  | 22.1 | 22.1 | 22.1 | top |  |
| 3 | Therazane's Touch (19315) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top, current |  |
| 4 | Spirit of Aquementas (11904) | 11.6 |  |  |  | 11.6 | 11.7 | 11.7 | top |  |
| 5 | Tome of the Lost (22253) | 11.3 |  |  |  | 11.3 | 11.4 | 11.4 | top |  |
| 6 | Obsidian Bauble (18316) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | top |  |
| 7 | High Councillor's Scepter of Magic (15941, suffix 990400) | 10.5 |  |  |  | 10.5 | 10.6 | 10.6 | top |  |
| 8 | Master's Rod of Magic (15942, suffix 990400) | 10.5 |  |  |  | 10.5 | 10.6 | 10.6 | top |  |
| 9 | Eternal Rod of Magic (15989, suffix 990400) | 10.5 |  |  |  | 10.5 | 10.6 | 10.6 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 14 | Mystical Orb of Holy Wrath (15938, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 15 | Councillor's Scepter of Holy Wrath (15939, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 16 | Opulent Scepter of Holy Wrath (15984, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 17 | Arachnidian Branch of Holy Wrath (15985, suffix 1926) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 18 | Despair's End (278405) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | top |  |
| 19 | Abjurer's Crystal of Holy Wrath (9944, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.6 | 8.6 | top |  |
| 20 | Duskwoven Branch of Holy Wrath (15936, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.6 | 8.6 | top |  |
| 40 | Testament of Hope (13315) | 4.0 |  |  |  | 4.0 | 4.0 | 4.0 | unvalued: unmodelled use |  |
| 46 | Lapidis Tankard of Tidesippe (4696) | 2.9 |  |  |  | 2.9 | 2.9 | 2.9 | unvalued: unmodelled use |  |
| 64 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (20 of 177 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 2 | Bonecreeper Stylus (13938) | 6.9 |  |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 3 | Ritssyn's Wand of Bad Mojo (22408) | 6.2 |  |  |  | 6.2 | 6.3 | 6.3 | top, current |  |
| 4 | Lunar Wand of Magic (15283, suffix 990144) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 5 | Oblivion's Touch (18761) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 6 | Sorrow's Reflection (278667) | 5.9 |  |  |  | 5.9 | 6.0 | 6.0 | top |  |
| 7 | Glowstar Rod of Magic (15281, suffix 990148) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 8 | Dragon Finger of Magic (15282, suffix 990148) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 9 | Lethtendris's Wand (18301) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 10 | Greater Eternal Wand (249237) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 11 | Wand of Pale Light (278305) | 4.8 |  |  |  | 4.8 | 4.8 | 4.8 | top |  |
| 12 | Torch of Light (279246) | 4.8 |  |  |  | 4.8 | 4.8 | 4.8 | top |  |
| 13 | Felflick's Fire Flicker (275837) | 4.6 |  |  |  | 4.6 | 4.6 | 4.6 | top |  |
| 14 | Ivory Wand of Holy Wrath (15279, suffix 1919) | 4.5 |  |  |  | 4.5 | 4.5 | 4.5 | top |  |
| 15 | Wizard's Hand of Holy Wrath (15280, suffix 1919) | 4.5 |  |  |  | 4.5 | 4.5 | 4.5 | top |  |
| 16 | Lesser Eternal Wand (249232) | 4.4 |  |  |  | 4.4 | 4.4 | 4.4 | top |  |
| 17 | Wand of Eternal Light (22254) | 3.0 |  |  |  | 3.0 | 3.1 | 3.1 | top |  |
| 18 | Noxious Shooter (17745) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | top |  |
| 19 | Tidesong Wand (276735) | 2.1 |  |  |  | 2.1 | 2.1 | 2.1 | top |  |
| 20 | Sparklance Wand (280031) | 1.9 |  |  |  | 1.9 | 2.0 | 2.0 | top |  |

