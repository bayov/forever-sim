# Shortlist: mage_frost

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a60516e5304f3d1273bc`, in 11s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 11.0% (below 16% spell hit).

Final set: spell hit 14.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Hit 8.0033, Crit 5.0192, SpellPenetration 1.1459, SpellPower 0.5468, SpellDamage 0.5468, FrostPower 0.4522
- below 16% spell hit: Hit 8.4127, Crit 5.0528, SpellPenetration 1.1671, SpellPower 0.5590, SpellDamage 0.5590, FrostPower 0.4623
- above 16% spell hit: Crit 5.0867, SpellPenetration 1.2161, SpellPower 0.5783, SpellDamage 0.5783, FrostPower 0.4787, ArcanePower 0.0996

## head (27 of 411 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spellweaver's Turban (22267) | 26.0 |  |  |  | 26.0 | 26.9 | 19.1 | top, guide | yes |
| 2 | Sorcerer's Crown (226935) | 22.2 |  |  | 2.1 | 24.3 | 24.8 | 25.3 | top, current |  |
| 3 | Frost Runed Headdress (19105) | 19.5 |  |  |  | 19.5 | 19.9 | 20.6 | top |  |
| 4 | Eternal Crown of Frozen Wrath (14332, suffix 1979) | 18.5 |  |  |  | 18.5 | 19.0 | 19.6 | top |  |
| 5 | High Councillor's Circlet of Frozen Wrath (10139, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 6 | Master's Hat of Frozen Wrath (10250, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 7 | Celestial Crown of Frozen Wrath (14312, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 8 | Resplendent Circlet of Frozen Wrath (14322, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 9 | Crimson Felt Hat (18727) | 17.3 |  |  |  | 17.3 | 17.7 | 18.3 | top, guide |  |
| 10 | Elegant Circlet of Frozen Wrath (10219, suffix 1976) | 16.7 |  |  |  | 16.7 | 17.1 | 17.7 | top |  |
| 11 | Bonecaster's Crown of Frozen Wrath (14307, suffix 1976) | 16.7 |  |  |  | 16.7 | 17.1 | 17.7 | top |  |
| 12 | Councillor's Circlet of Frozen Wrath (10097, suffix 1975) | 16.3 |  |  |  | 16.3 | 16.6 | 17.2 | top |  |
| 13 | Mystical Headwrap of Frozen Wrath (10175, suffix 1975) | 16.3 |  |  |  | 16.3 | 16.6 | 17.2 | top |  |
| 14 | Arachnidian Circlet of Frozen Wrath (14293, suffix 1975) | 16.3 |  |  |  | 16.3 | 16.6 | 17.2 | top |  |
| 15 | Opulent Crown of Frozen Wrath (14281, suffix 1973) | 14.9 |  |  |  | 14.9 | 15.3 | 15.8 | top |  |
| 16 | Spellpower Goggles Xtreme Plus (15999) | 14.8 |  |  |  | 14.8 | 15.1 | 15.6 | top |  |
| 17 | Duskwoven Turban of Magic (10061, suffix 990496) | 14.2 |  |  |  | 14.2 | 14.5 | 15.0 | top |  |
| 18 | Abjurer's Hood of Frozen Wrath (9940, suffix 1972) | 14.0 |  |  |  | 14.0 | 14.3 | 14.8 | top |  |
| 19 | Cowl of Dark Ambition (280072) | 13.0 |  |  |  | 13.0 | 13.3 | 13.6 | top, guide |  |
| 20 | Dreadmist Mask (16698) | 9.8 |  |  | 3.3 | 13.1 | 13.3 | 13.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | The Postmaster's Band (13390) | 10.5 |  |  | 1.6 | 12.1 | 12.4 | 12.6 | guide |  |
| 23 | Magister's Crown (16686) | 8.8 |  |  | 3.3 | 12.1 | 12.3 | 12.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Mooncloth Circlet (14140) | 9.3 |  |  |  | 9.3 | 9.5 | 9.8 | guide |  |
| 33 | Devout Crown (16693) | 6.0 |  |  | 3.3 | 9.3 | 9.5 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Ironweave Cowl (22302) | 7.4 |  |  |  | 7.4 | 7.6 | 7.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 53 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nacreous Shell Necklace (22403) | 13.7 |  |  |  | 13.7 | 14.2 | 5.9 | top, guide | yes |
| 2 | Orb of the Darkmoon (19426) | 12.0 |  |  |  | 12.0 | 12.3 | 12.7 | top, current |  |
| 3 | Star of Mystaria (12103) | 11.0 |  |  |  | 11.0 | 11.6 | 0.7 | top, guide |  |
| 4 | Horn of Ve'han (275736) | 10.4 |  |  |  | 10.4 | 10.9 | 0.0 | top |  |
| 5 | Beads of Ogre Mojo (22149) | 8.2 |  |  |  | 8.2 | 8.4 | 8.6 | top, guide |  |
| 6 | Emberfury Talisman (12929) | 8.3 |  |  |  | 8.3 | 8.4 | 8.6 | top, guide |  |
| 7 | Beads of Ogre Might (22150) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | top |  |
| 8 | Pendant of Celerity (22340) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | top |  |
| 9 | Sentimental Locket (276740) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | top |  |
| 10 | Everstaring Abomination Eye (284097) | 8.0 |  |  |  | 8.0 | 8.4 | -0.0 | top |  |
| 11 | Lady Maye's Pendant (14558) | 7.8 |  |  |  | 7.8 | 8.0 | 8.1 | top, guide |  |
| 12 | Illegible Dogtags (274384) | 7.5 |  |  |  | 7.5 | 7.7 | 7.9 | top |  |
| 13 | Archlight Talisman (15856) | 7.5 |  |  |  | 7.5 | 7.7 | 7.9 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 7.2 |  |  |  | 7.2 | 7.4 | 7.6 | top |  |
| 15 | Museum Keeper's Chain (281636) | 6.9 |  |  |  | 6.9 | 7.1 | 7.3 | top |  |
| 16 | Frost's Whisper Pendant (281281) | 6.6 |  |  |  | 6.6 | 6.7 | 6.9 | top |  |
| 17 | Tempest Talisman (18317) | 6.7 |  |  |  | 6.7 | 6.7 | 6.8 | top |  |
| 18 | Animated Chain Necklace (18723) | 6.0 |  |  |  | 6.0 | 6.1 | 6.4 | top |  |
| 19 | Braided Seer Stones (282019) | 5.5 |  |  |  | 5.5 | 5.6 | 5.8 | top |  |
| 20 | Jeweled Amulet of Cainwyn (1443) | 4.9 |  |  |  | 4.9 | 5.1 | 5.1 | top |  |
| 21 | Mark of Fordring (15411) | 5.0 |  |  |  | 5.0 | 5.1 | 5.1 | top |  |
| 22 | High Order Pendant (281286) | 4.8 |  |  |  | 4.8 | 5.0 | 5.1 | top |  |
| 23 | Pebble of Kajaro (19598) | 4.7 |  |  |  | 4.7 | 4.9 | 5.0 | top |  |
| 24 | Pebble of Kajaro (19599) | 4.7 |  |  |  | 4.7 | 4.9 | 5.0 | top |  |
| 25 | Elder Magus Pendant (18397) | 4.7 |  |  |  | 4.7 | 4.9 | 5.0 | top |  |
| 26 | Prismatic Pendant of the Sorcerer (12048, suffix 990403) | 4.4 |  |  |  | 4.4 | 4.5 | 4.6 | top |  |
| 89 | Lei of Lilies (1315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 90 | Lady Alizabeth's Pendant (13002) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | guide |  |

## shoulder (32 of 362 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 21.2 |  |  |  | 21.2 | 21.6 | 22.1 | top, guide | yes |
| 2 | Mantle of the Timbermaw (19050) | 15.5 |  |  |  | 15.5 | 15.8 | 16.1 | top, guide |  |
| 3 | Master's Mantle of Magic (10253, suffix 990447) | 13.7 |  |  |  | 13.7 | 14.0 | 14.5 | top |  |
| 4 | Eternal Spaulders of Magic (14335, suffix 990447) | 13.7 |  |  |  | 13.7 | 14.0 | 14.5 | top |  |
| 5 | Argent Shoulders (19059) | 13.7 |  |  |  | 13.7 | 14.0 | 14.5 | top, guide |  |
| 6 | High Councillor's Mantle of Frozen Wrath (10142, suffix 1971) | 13.6 |  |  |  | 13.6 | 13.9 | 14.4 | top |  |
| 7 | Resplendent Epaulets of Frozen Wrath (14325, suffix 1971) | 13.6 |  |  |  | 13.6 | 13.9 | 14.4 | top |  |
| 8 | Elegant Mantle of Frozen Wrath (10210, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 9 | Celestial Pauldrons of Frozen Wrath (14316, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 10 | Boreal Mantle (11782) | 12.9 |  |  |  | 12.9 | 13.3 | 13.7 | top, guide |  |
| 11 | Burial Shawl (18681) | 12.4 |  |  |  | 12.4 | 12.7 | 13.1 | top, guide |  |
| 12 | Sorcerer's Mantle (226936) | 10.3 |  |  | 2.1 | 12.4 | 12.6 | 12.7 | top, current |  |
| 13 | Councillor's Shoulders of Frozen Wrath (10100, suffix 1968) | 11.8 |  |  |  | 11.8 | 12.0 | 12.4 | top |  |
| 14 | Mystical Mantle of Frozen Wrath (10172, suffix 1968) | 11.8 |  |  |  | 11.8 | 12.0 | 12.4 | top |  |
| 15 | Bonecaster's Spaulders of Frozen Wrath (14298, suffix 1968) | 11.8 |  |  |  | 11.8 | 12.0 | 12.4 | top |  |
| 16 | Arachnidian Pauldrons of Magic (14296, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.2 | 11.6 | top |  |
| 17 | Dreadmist Mantle (16701) | 7.4 |  |  | 3.3 | 10.7 | 10.9 | 11.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Duskwoven Amice of Frozen Wrath (10063, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 19 | Opulent Mantle of Frozen Wrath (14278, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 20 | Shroud of the Nathrezim (18720) | 10.3 |  |  |  | 10.3 | 10.5 | 10.6 | top, guide |  |
| 21 | Soulstealer Mantle (13374) | 10.0 |  |  |  | 10.0 | 10.5 | 2.0 | top, guide |  |
| 22 | Thuzadin Mantle (22412) | 9.9 |  |  |  | 9.9 | 10.1 | 10.4 | guide |  |
| 23 | Highlander's Epaulets (20061) | 8.1 |  |  | 1.6 | 9.8 | 10.0 | 10.2 | set partner |  |
| 24 | Magister's Mantle (16689) | 6.4 |  |  | 3.3 | 9.7 | 9.9 | 10.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Sunderseer Mantle (13185) | 9.4 |  |  |  | 9.4 | 9.6 | 9.9 | guide |  |
| 28 | Necropile Mantle (14633) | 5.9 |  |  | 3.1 | 9.0 | 9.2 | 9.3 | set partner |  |
| 29 | Rotgrip Mantle (17732) | 8.8 |  |  |  | 8.8 | 9.0 | 9.2 | guide |  |
| 31 | Runecloth Shoulders (13867) | 7.9 |  |  |  | 7.9 | 8.2 | 8.3 | guide |  |
| 32 | Elder Wizard's Mantle (13013) | 7.9 |  |  |  | 7.9 | 8.1 | 8.2 | guide |  |
| 33 | Devout Mantle (16695) | 4.1 |  |  | 3.3 | 7.4 | 7.5 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Ironweave Mantle (22305) | 5.9 |  |  |  | 5.9 | 6.1 | 6.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 46 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (26 of 980 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 17.5 |  |  |  | 17.5 | 18.1 | 10.0 | top, current | yes |
| 2 | Master's Cloak of Magic (10249, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 3 | Adventurer's Cape of Magic (10258, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 4 | Masterwork Cape of Magic (10267, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 5 | Supreme Cape of Magic (15437, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 6 | High Councillor's Cloak of Frozen Wrath (10138, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 7 | Eternal Cloak of Frozen Wrath (14331, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 8 | Archivist Cape of Frozen Wrath (13386, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 9 | Mighty Cloak of Frozen Wrath (10148, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 10 | Mercurial Cloak of Frozen Wrath (10159, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 11 | Elegant Cloak of Frozen Wrath (10212, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 12 | Nightshade Cloak of Frozen Wrath (10224, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 13 | Resplendent Cloak of Frozen Wrath (14321, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 14 | Magnificent Cloak of Frozen Wrath (15671, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 15 | Triumphant Cloak of Frozen Wrath (15681, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 16 | Councillor's Cloak of Frozen Wrath (10098, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 20 | Engraved Cape of Frozen Wrath (10231, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 21 | Bonecaster's Cape of Frozen Wrath (14300, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 22 | Celestial Cape of Frozen Wrath (14313, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 23 | Grand Cloak of Frozen Wrath (15190, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 26 | Hide of the Wild (18510) | 8.6 |  |  |  | 8.6 | 8.8 | 9.0 | top, guide |  |
| 27 | Amplifying Cloak (18350) | 8.2 |  |  |  | 8.2 | 8.4 | 8.7 | guide |  |
| 28 | Spritecaster Cape (11623) | 8.2 |  |  |  | 8.2 | 8.4 | 8.7 | guide |  |
| 38 | Shroud of the Exile (15421) | 7.5 |  |  |  | 7.5 | 7.7 | 7.9 | guide |  |
| 39 | Frostweaver Cape (12968) | 7.1 |  |  |  | 7.1 | 7.3 | 7.4 | guide |  |
| 111 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (32 of 893 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Archmage (14152) | 28.0 | 0.0 |  |  | 28.0 | 28.6 | 29.4 | top, current | yes |
| 2 | Robes of Dark Summons (280057) | 25.9 |  |  |  | 25.9 | 26.9 | 12.1 | top, guide |  |
| 3 | Alanna's Embrace (13314) | 20.1 |  |  |  | 20.1 | 20.6 | 21.2 | top, guide |  |
| 4 | Robe of Winter Night (14136) | 19.2 |  |  |  | 19.2 | 19.6 | 20.3 | top, guide |  |
| 5 | Darkwater Robes (21527) | 19.2 |  |  |  | 19.2 | 19.7 | 20.3 | top |  |
| 6 | Sorcerer's Robes (226932) | 16.8 |  |  | 2.1 | 18.9 | 19.3 | 19.8 | top, guide |  |
| 7 | Master's Vest of Magic (10246, suffix 990589) | 18.6 |  |  |  | 18.6 | 19.0 | 19.7 | top |  |
| 8 | Master's Robe of Magic (10254, suffix 990589) | 18.6 |  |  |  | 18.6 | 19.0 | 19.7 | top |  |
| 9 | Eternal Chestguard of Magic (14328, suffix 990589) | 18.6 |  |  |  | 18.6 | 19.0 | 19.7 | top |  |
| 10 | Eternal Wraps of Magic (14336, suffix 990589) | 18.6 |  |  |  | 18.6 | 19.0 | 19.7 | top |  |
| 11 | High Councillor's Tunic of Frozen Wrath (10135, suffix 1979) | 18.5 |  |  |  | 18.5 | 19.0 | 19.6 | top |  |
| 12 | High Councillor's Robe of Frozen Wrath (10143, suffix 1979) | 18.5 |  |  |  | 18.5 | 19.0 | 19.6 | top |  |
| 13 | Elegant Robes of Frozen Wrath (10215, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 14 | Elegant Tunic of Frozen Wrath (10218, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 15 | Celestial Tunic of Frozen Wrath (14308, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 16 | Celestial Silk Robes of Frozen Wrath (14317, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 17 | Resplendent Tunic of Frozen Wrath (14318, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 18 | Resplendent Robes of Frozen Wrath (14326, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 19 | Councillor's Robes of Frozen Wrath (10102, suffix 1976) | 16.7 |  |  |  | 16.7 | 17.1 | 17.7 | top |  |
| 23 | Bonecaster's Shroud of Frozen Wrath (14303, suffix 1976) | 16.7 |  |  |  | 16.7 | 17.1 | 17.7 | top |  |
| 24 | Bonecaster's Vest of Frozen Wrath (14306, suffix 1976) | 16.7 |  |  |  | 16.7 | 17.1 | 17.7 | top |  |
| 25 | Coldtouch Phantom Wraps (13535) | 17.0 |  |  |  | 17.0 | 17.7 | 9.6 | top |  |
| 32 | Robe of Everlasting Night (18385) | 16.0 |  |  |  | 16.0 | 16.3 | 16.8 | guide |  |
| 41 | Freezing Lich Robes (14340) | 13.6 |  |  |  | 13.6 | 13.9 | 14.4 | guide |  |
| 42 | Robes of the Royal Crown (11924) | 13.2 |  |  |  | 13.2 | 13.6 | 14.0 | guide |  |
| 43 | The Postmaster's Tunic (13388) | 11.7 |  |  | 1.6 | 13.3 | 13.6 | 13.9 | set partner |  |
| 44 | Necropile Robe (14626) | 9.3 |  |  | 3.1 | 12.4 | 12.6 | 12.9 | set partner |  |
| 45 | Magister's Robes (16688) | 9.1 |  |  | 3.3 | 12.4 | 12.7 | 12.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Devout Robe (16690) | 6.0 |  |  | 3.3 | 9.3 | 9.5 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Dreadmist Robe (16700) | 5.4 |  |  | 3.3 | 8.7 | 8.8 | 8.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Ironweave Robe (22301) | 4.8 |  |  |  | 4.8 | 4.9 | 5.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 81 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (26 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 12.8 |  |  |  | 12.8 | 13.1 | 13.5 | top, guide | yes |
| 2 | Dryad's Wrist Bindings (19596) | 11.5 |  |  |  | 11.5 | 11.8 | 12.1 | top |  |
| 3 | Sorcerer's Bindings (226929) | 9.3 |  |  | 2.1 | 11.4 | 11.6 | 11.9 | top, current |  |
| 4 | High Councillor's Bracers of Magic (10136, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 5 | Master's Bracers of Magic (10248, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 6 | Eternal Bindings of Magic (14330, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 7 | Elegant Bracers of Frozen Wrath (10213, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 8 | Flameweave Cuffs of Frozen Wrath (11766, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 9 | Tearfall Bracers of Frozen Wrath (13409, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 10 | Celestial Bindings of Frozen Wrath (14311, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 11 | Resplendent Bracelets of Frozen Wrath (14320, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 12 | Councillor's Cuffs of Frozen Wrath (10096, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 13 | Mystical Bracers of Frozen Wrath (10173, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 14 | Bonecaster's Bindings of Frozen Wrath (14301, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 15 | Duskwoven Bracers of Frozen Wrath (10059, suffix 1962) | 7.7 |  |  |  | 7.7 | 7.9 | 8.1 | top |  |
| 16 | Arachnidian Bracelets of Frozen Wrath (14291, suffix 1962) | 7.7 |  |  |  | 7.7 | 7.9 | 8.1 | top |  |
| 17 | Sublime Wristguards (18497) | 7.5 |  |  |  | 7.5 | 7.7 | 7.9 | top, guide |  |
| 18 | Necropile Cuffs (14629) | 4.3 |  |  | 3.1 | 7.4 | 7.5 | 7.6 | top |  |
| 19 | Runecloth Cuffs (254123) | 6.9 |  |  |  | 6.9 | 7.1 | 7.3 | top, guide |  |
| 20 | Dreadmist Bracers (16703) | 3.7 |  |  | 3.3 | 7.0 | 7.1 | 7.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Magister's Bindings (16683) | 3.5 |  |  | 3.3 | 6.8 | 6.9 | 6.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Netherfroth Cuffs (254063) | 6.5 |  |  |  | 6.5 | 6.7 | 6.9 | guide |  |
| 24 | Shallow Bindings (275390) | 6.0 |  |  |  | 6.0 | 6.1 | 6.4 | guide |  |
| 25 | Devout Bracers (16697) | 2.9 |  |  | 3.3 | 6.2 | 6.3 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Manacle Cuffs (11962) | 5.2 |  |  |  | 5.2 | 5.4 | 5.4 | guide |  |
| 29 | Ironweave Bracers (22313) | 4.7 |  |  |  | 4.7 | 5.0 | 0.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (27 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Gauntlets (226930) | 15.9 |  |  | 2.1 | 17.9 | 18.6 | 10.3 | top, current | yes |
| 2 | Sandworm Skin Gloves (20716) | 15.2 |  |  |  | 15.2 | 15.6 | 16.1 | top |  |
| 3 | Compound Gloves (287018) | 14.0 |  |  |  | 14.0 | 14.6 | 6.4 | top, guide |  |
| 4 | Master's Gloves of Magic (10251, suffix 990447) | 13.7 |  |  |  | 13.7 | 14.0 | 14.5 | top |  |
| 5 | Eternal Gloves of Magic (14333, suffix 990447) | 13.7 |  |  |  | 13.7 | 14.0 | 14.5 | top |  |
| 6 | Hands of Power (13253) | 13.4 |  |  |  | 13.4 | 13.7 | 14.1 | top, guide |  |
| 7 | High Councillor's Gloves of Frozen Wrath (10140, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 8 | Resplendent Gauntlets of Frozen Wrath (14323, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 9 | Elegant Gloves of Frozen Wrath (10214, suffix 1969) | 12.2 |  |  |  | 12.2 | 12.5 | 12.9 | top |  |
| 10 | Celestial Handwraps of Frozen Wrath (14314, suffix 1969) | 12.2 |  |  |  | 12.2 | 12.5 | 12.9 | top |  |
| 11 | Earth Warder's Gloves (21318) | 12.0 |  |  |  | 12.0 | 12.3 | 12.7 | top |  |
| 12 | Dreadmist Wraps (16705) | 8.8 |  |  | 3.3 | 12.1 | 12.6 | 4.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Councillor's Gloves of Frozen Wrath (10099, suffix 1968) | 11.8 |  |  |  | 11.8 | 12.0 | 12.4 | top |  |
| 14 | Bonecaster's Gloves of Frozen Wrath (14302, suffix 1968) | 11.8 |  |  |  | 11.8 | 12.0 | 12.4 | top |  |
| 15 | Mystical Gloves of Magic (10176, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.2 | 11.6 | top |  |
| 16 | Duskwoven Gloves of Frozen Wrath (10062, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 17 | Opulent Gloves of Frozen Wrath (14282, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 18 | Arachnidian Gloves of Frozen Wrath (14294, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 19 | Frostweave Gloves (13870) | 10.0 |  |  |  | 10.0 | 10.3 | 10.6 | top |  |
| 20 | Desert Bloom Gloves (20717) | 9.8 |  |  |  | 9.8 | 10.0 | 10.3 | top |  |
| 21 | Mana Shaping Handwraps (22256) | 9.8 |  |  |  | 9.8 | 10.0 | 10.3 | top |  |
| 22 | Frothing Gloves (254097) | 9.5 |  |  |  | 9.5 | 9.7 | 10.0 | top, guide |  |
| 23 | Shivery Handwraps (18693) | 8.8 |  |  |  | 8.8 | 9.0 | 9.3 | guide |  |
| 25 | Magister's Gloves (16684) | 5.1 |  |  | 3.3 | 8.4 | 8.5 | 8.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Runecloth Gloves (13863) | 7.4 |  |  |  | 7.4 | 7.6 | 7.8 | guide |  |
| 32 | Devout Gloves (16692) | 3.7 |  |  | 3.3 | 6.9 | 7.0 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Ironweave Gloves (22304) | 4.5 |  |  |  | 4.5 | 4.6 | 4.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (26 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 23.7 |  |  |  | 23.7 | 24.5 | 16.5 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 17.4 |  |  |  | 17.4 | 17.8 | 18.1 | top, current |  |
| 3 | Ban'thok Sash (11662) | 15.5 |  |  |  | 15.5 | 16.1 | 7.9 | top, guide |  |
| 4 | Highlander's Cloth Girdle (20047) | 13.2 |  |  | 1.6 | 14.9 | 15.1 | 15.4 | top |  |
| 5 | High Councillor's Sash of Frozen Wrath (10144, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 6 | Master's Belt of Frozen Wrath (10255, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 7 | Eternal Cord of Frozen Wrath (14337, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 8 | Sorcerer's Belt (226934) | 10.7 |  |  | 2.1 | 12.8 | 13.1 | 13.4 | top, guide |  |
| 9 | Magician's Cord (272393) | 12.6 |  |  |  | 12.6 | 12.9 | 13.2 | top, guide |  |
| 10 | Elegant Belt of Frozen Wrath (10216, suffix 1969) | 12.2 |  |  |  | 12.2 | 12.5 | 12.9 | top |  |
| 11 | Resplendent Belt of Frozen Wrath (14327, suffix 1969) | 12.2 |  |  |  | 12.2 | 12.5 | 12.9 | top |  |
| 12 | Bonecaster's Belt of Frozen Wrath (14304, suffix 1968) | 11.8 |  |  |  | 11.8 | 12.0 | 12.4 | top |  |
| 13 | Celestial Belt of Frozen Wrath (14309, suffix 1968) | 11.8 |  |  |  | 11.8 | 12.0 | 12.4 | top |  |
| 14 | Councillor's Sash of Magic (10103, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.2 | 11.6 | top |  |
| 15 | Mystical Belt of Magic (10180, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.2 | 11.6 | top |  |
| 16 | Stormpike Cloth Girdle (19094) | 10.8 |  |  |  | 10.8 | 11.0 | 11.3 | top, guide |  |
| 17 | Opulent Belt of Frozen Wrath (14286, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 18 | Arachnidian Girdle of Frozen Wrath (14289, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 19 | Dreadmist Belt (16702) | 7.4 |  |  | 3.3 | 10.6 | 10.8 | 11.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Highlander's Cloth Girdle (20097) | 10.4 |  |  |  | 10.4 | 10.6 | 10.8 | top |  |
| 21 | Magister's Belt (16685) | 6.9 |  |  | 3.3 | 10.2 | 10.4 | 10.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Frothing Waistcord (254083) | 9.4 |  |  |  | 9.4 | 9.7 | 9.9 | guide |  |
| 26 | Oddly Magical Belt (18475) | 8.7 |  |  |  | 8.7 | 8.9 | 9.3 | guide |  |
| 29 | Thuzadin Sash (18740) | 7.7 |  |  |  | 7.7 | 7.9 | 8.1 | guide |  |
| 31 | Devout Belt (16696) | 4.0 |  |  | 3.3 | 7.3 | 7.4 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironweave Belt (22306) | 4.5 |  |  |  | 4.5 | 4.6 | 4.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (30 of 412 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Leggings (226933) | 19.9 |  |  | 2.1 | 22.0 | 22.7 | 14.6 | top, current | yes |
| 2 | High Councillor's Pants of Frozen Wrath (10141, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 3 | Master's Leggings of Frozen Wrath (10252, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 4 | Eternal Sarong of Frozen Wrath (14334, suffix 1978) | 18.1 |  |  |  | 18.1 | 18.5 | 19.1 | top |  |
| 5 | Elegant Leggings of Frozen Wrath (10217, suffix 1977) | 17.6 |  |  |  | 17.6 | 18.0 | 18.7 | top |  |
| 6 | Skyshroud Leggings (13170) | 17.5 |  |  |  | 17.5 | 17.9 | 18.5 | top, guide |  |
| 7 | Sentinel's Silk Leggings (22752) | 17.1 |  |  |  | 17.1 | 17.5 | 18.0 | top, guide |  |
| 8 | Celestial Kilt of Frozen Wrath (14315, suffix 1976) | 16.7 |  |  |  | 16.7 | 17.1 | 17.7 | top |  |
| 9 | Resplendent Sarong of Frozen Wrath (14324, suffix 1976) | 16.7 |  |  |  | 16.7 | 17.1 | 17.7 | top |  |
| 10 | Councillor's Pants of Frozen Wrath (10101, suffix 1975) | 16.3 |  |  |  | 16.3 | 16.6 | 17.2 | top |  |
| 11 | Bonecaster's Sarong of Frozen Wrath (14305, suffix 1975) | 16.3 |  |  |  | 16.3 | 16.6 | 17.2 | top |  |
| 12 | Mystical Leggings of Frozen Wrath (10177, suffix 1974) | 15.4 |  |  |  | 15.4 | 15.7 | 16.3 | top |  |
| 13 | Arachnidian Legguards of Frozen Wrath (14295, suffix 1974) | 15.4 |  |  |  | 15.4 | 15.7 | 16.3 | top |  |
| 14 | Magister's Leggings (16687) | 12.4 |  |  | 3.3 | 15.7 | 16.2 | 8.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Duskwoven Pants of Frozen Wrath (10064, suffix 1973) | 14.9 |  |  |  | 14.9 | 15.3 | 15.8 | top |  |
| 16 | Opulent Leggings of Frozen Wrath (14283, suffix 1973) | 14.9 |  |  |  | 14.9 | 15.3 | 15.8 | top |  |
| 17 | Gaea's Leggings of Magic (14274, suffix 990496) | 14.2 |  |  |  | 14.2 | 14.5 | 15.0 | top |  |
| 18 | Ghostweave Pants (14144) | 14.2 |  |  |  | 14.2 | 14.5 | 15.0 | top |  |
| 19 | Abjurer's Pants of Magic (9942, suffix 990447) | 13.7 |  |  |  | 13.7 | 14.0 | 14.5 | top |  |
| 20 | Spellshock Leggings (9484) | 13.5 |  |  |  | 13.5 | 13.8 | 14.2 | top |  |
| 21 | Threadbare Trousers (18346) | 12.6 |  |  |  | 12.6 | 12.9 | 13.3 | top |  |
| 22 | Leggings of Curation (280025) | 12.0 |  |  |  | 12.0 | 12.3 | 12.7 | guide |  |
| 23 | Spiritshroud Leggings (12965) | 11.9 |  |  |  | 11.9 | 12.2 | 12.5 | guide |  |
| 26 | Dreadmist Leggings (16699) | 7.8 |  |  | 3.3 | 11.1 | 11.3 | 11.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | The Postmaster's Trousers (13389) | 8.9 |  |  | 1.6 | 10.6 | 10.8 | 11.0 | set partner |  |
| 31 | Ironweave Pants (22303) | 9.4 |  |  |  | 9.4 | 9.9 | 1.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 32 | Necropile Leggings (14632) | 6.0 |  |  | 3.1 | 9.1 | 9.3 | 9.4 | set partner |  |
| 33 | Incanter's Pantaloons (270127) | 8.9 |  |  |  | 8.9 | 9.1 | 9.3 | guide |  |
| 34 | Devout Skirt (16694) | 5.8 |  |  | 3.3 | 9.0 | 9.2 | 9.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Runecloth Pants (13865) | 7.7 |  |  |  | 7.7 | 7.8 | 8.1 | guide |  |

## feet (28 of 378 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Sandals (226931) | 13.0 |  |  | 2.1 | 15.1 | 15.4 | 15.7 | top, current |  |
| 2 | Master's Boots of Magic (10247, suffix 990447) | 13.7 |  |  |  | 13.7 | 14.0 | 14.5 | top | yes |
| 3 | High Councillor's Boots of Frozen Wrath (10137, suffix 1971) | 13.6 |  |  |  | 13.6 | 13.9 | 14.4 | top |  |
| 4 | Eternal Boots of Frozen Wrath (14329, suffix 1971) | 13.6 |  |  |  | 13.6 | 13.9 | 14.4 | top |  |
| 5 | Elegant Boots of Frozen Wrath (10211, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 6 | Celestial Slippers of Frozen Wrath (14310, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 7 | Resplendent Boots of Frozen Wrath (14319, suffix 1970) | 13.1 |  |  |  | 13.1 | 13.4 | 13.9 | top |  |
| 8 | Venomspew Footpads (275606) | 12.0 |  |  |  | 12.0 | 12.3 | 12.7 | top |  |
| 9 | Omnicast Boots (11822) | 12.0 |  |  |  | 12.0 | 12.3 | 12.7 | top, guide |  |
| 10 | Councillor's Boots of Frozen Wrath (10095, suffix 1968) | 11.8 |  |  |  | 11.8 | 12.0 | 12.4 | top |  |
| 11 | Kayser's Boots of Precision (22231) | 11.8 |  |  |  | 11.8 | 12.4 | 4.0 | top, guide |  |
| 12 | Riptide Shoes (18307) | 11.7 |  |  |  | 11.7 | 12.0 | 12.3 | top, guide |  |
| 13 | Dragonrider Boots (18102) | 11.3 |  |  |  | 11.3 | 11.6 | 11.9 | top, guide |  |
| 14 | Mystical Boots of Magic (10179, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.2 | 11.6 | top |  |
| 15 | Bonecaster's Boots of Magic (14299, suffix 990433) | 10.9 |  |  |  | 10.9 | 11.2 | 11.6 | top |  |
| 16 | Necropile Boots (14631) | 8.0 |  |  | 3.1 | 11.1 | 11.3 | 11.5 | top |  |
| 17 | Duskwoven Sandals of Frozen Wrath (10058, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 18 | Opulent Boots of Frozen Wrath (14285, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 19 | Arachnidian Footpads of Frozen Wrath (14290, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 20 | Frothing Sandals (254109) | 9.9 |  |  |  | 9.9 | 10.1 | 10.4 | top, guide |  |
| 21 | Magister's Boots (16682) | 6.2 |  |  | 3.3 | 9.5 | 9.7 | 9.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Ironweave Boots (22311) | 9.0 |  |  |  | 9.0 | 9.5 | 1.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 23 | Highlander's Cloth Boots (20054) | 7.3 |  |  | 1.6 | 8.9 | 9.1 | 9.3 | set partner |  |
| 24 | Ghostweave Boots (254129) | 8.7 |  |  |  | 8.7 | 8.9 | 9.3 | guide |  |
| 25 | Dreadmist Sandals (16704) | 5.6 |  |  | 3.3 | 8.8 | 9.0 | 9.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | The Postmaster's Treads (13391) | 6.3 |  |  | 1.6 | 7.9 | 8.1 | 8.2 | set partner |  |
| 31 | Devout Sandals (16691) | 3.1 |  |  | 3.3 | 6.4 | 6.5 | 6.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Stormcloth Boots (10039) | 4.4 |  |  |  | 4.4 | 4.5 | 4.6 | unvalued: set not in the sim |  |

## finger (31 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rune Band of Wizardry (22339) | 15.1 |  |  |  | 15.1 | 15.7 | 7.5 | top, guide | yes |
| 2 | Warden's Signet of Brilliance (275982) | 14.3 |  |  |  | 14.3 | 14.6 | 14.9 | top, guide |  |
| 3 | Channeler's Ring (272406) | 14.2 |  |  |  | 14.2 | 14.8 | 6.5 | top, current | yes |
| 4 | Watcher's Signet of Brilliance (275977) | 13.2 |  |  |  | 13.2 | 13.4 | 13.8 | top, current |  |
| 5 | Songstone of Ironforge (12543) | 12.8 |  |  |  | 12.8 | 13.1 | 13.5 | top, guide |  |
| 6 | Don Julio's Band (19325) | 13.0 |  |  |  | 13.0 | 13.5 | 5.1 | top |  |
| 7 | Don Mauricio's Band of Domination (22433) | 11.0 |  |  |  | 11.0 | 11.2 | 11.4 | top, guide |  |
| 8 | Don Rodrigo's Band (21563) | 10.7 |  |  |  | 10.7 | 10.9 | 11.2 | top |  |
| 9 | Maiden's Circle (13001) | 10.5 |  |  |  | 10.5 | 10.7 | 11.1 | top, guide |  |
| 10 | Tracker's Signet of Brilliance (275973) | 10.5 |  |  |  | 10.5 | 10.6 | 10.9 | top |  |
| 11 | Initiate's Signet of Brilliance (275969) | 9.4 |  |  |  | 9.4 | 9.5 | 9.7 | top |  |
| 12 | Band of the Damned (276073) | 9.2 |  |  |  | 9.2 | 9.4 | 9.7 | top, guide |  |
| 13 | Jereman's Bauble (275738) | 9.2 |  |  |  | 9.2 | 9.4 | 9.7 | top, guide |  |
| 14 | The Postmaster's Seal (13392) | 7.4 |  |  | 1.6 | 9.0 | 9.2 | 9.4 | top, guide |  |
| 15 | Ring of Demonic Guile (18314) | 8.9 |  |  |  | 8.9 | 9.4 | 0.9 | top, guide |  |
| 16 | Venomvessel Ring (280015) | 8.8 |  |  |  | 8.8 | 9.3 | -0.0 | top |  |
| 17 | Blackstone Ring (17713) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | top |  |
| 18 | Tarnished Elven Ring (18500) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | top |  |
| 19 | Cutthroat's Signet (272408) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | top |  |
| 20 | Initiate's Signet of Ferocity (275968) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | top |  |
| 24 | Lorekeeper's Ring (19522) | 7.7 |  |  |  | 7.7 | 7.8 | 8.1 | top |  |
| 25 | Blood of the Martyr (17045) | 7.5 |  |  |  | 7.5 | 7.7 | 7.9 | top |  |
| 26 | Deep Rooted Ring (19109) | 7.5 |  |  |  | 7.5 | 7.7 | 7.9 | top |  |
| 27 | Eternally Frozen Band (284253) | 7.2 |  |  |  | 7.2 | 7.4 | 7.7 | top |  |
| 28 | Frigid Ring (18679) | 7.3 |  |  |  | 7.3 | 7.4 | 7.6 | top |  |
| 29 | Fordring's Seal (16058) | 7.1 |  |  |  | 7.1 | 7.3 | 7.5 | top |  |
| 30 | Warden's Signet of Resolve (275983) | 6.6 |  |  |  | 6.6 | 6.7 | 6.9 | top |  |
| 31 | Lorekeeper's Ring (19523) | 6.6 |  |  |  | 6.6 | 6.7 | 6.9 | top |  |
| 35 | Seal of Rivendare (13345) | 5.9 |  |  |  | 5.9 | 6.1 | 6.2 | guide |  |
| 53 | Signet of the Soulless Rider (284102) | 4.0 |  |  |  | 4.0 | 4.2 | -0.0 | unvalued: set not in the sim |  |
| 95 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 105 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 15.0 |  |  | 15.0 | 15.0 | 15.0 | top, current | yes |
| 2 | Eye of the Beast (13968) | 5.0 | 8.3 |  |  | 13.3 | 13.3 | 13.4 | top, current |  |
| 3 | Weakness Analyzer (272438) | 9.8 | 0.9 |  |  | 10.7 | 10.9 | 11.3 | top, guide | yes |
| 4 | Blackhand's Breadth (13965) | 5.0 | 5.1 |  |  | 10.1 | 10.1 | 10.2 | top |  |
| 5 | Briarwood Reed (12930) | 8.2 |  |  |  | 8.2 | 8.4 | 8.7 | top, guide |  |
| 6 | Smolderweb's Eye (13213) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | top, guide |  |
| 7 | Barov Peasant Caller (14023) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | top |  |
| 8 | Cleansed Vilebranch Icon (270276) | 6.9 |  |  |  | 6.9 | 7.0 | 7.2 | top, guide |  |
| 9 | Draconic Infused Emblem (22268) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | top, guide |  |
| 10 | Zarla's Snack Pouch (276744) | 6.0 |  |  |  | 6.0 | 6.1 | 6.4 | top, guide |  |
| 11 | Cleansed Vilebranch Medallion (270275) | 5.6 |  |  |  | 5.6 | 5.9 | 0.0 | top, guide |  |
| 12 | Cannonball Runner (13382) | 4.0 |  |  |  | 4.0 | 4.2 | 0.0 | top, unvalued: unmodelled use |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | top |  |
| 14 | Uther's Strength (11302) | 3.3 |  |  |  | 3.3 | 3.4 | 3.5 | top |  |
| 15 | Serenity Field (272439) | 3.8 | -0.8 |  |  | 3.0 | 3.1 | 3.2 | top |  |
| 16 | Second Wind (11819) | 2.7 | -0.0 |  |  | 2.7 | 2.8 | 2.9 | top |  |
| 17 | Smokey's Lighter (13171) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | top |  |
| 18 | Bolt's Charged Eyeball (280032) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | top |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 2.2 |  |  | 2.2 | 2.2 | 2.2 | top |  |
| 20 | Royal Seal of Eldre'Thalas (18468) | 2.0 |  |  |  | 2.0 | 2.0 | 2.1 | top, guide |  |
| 21 | Linken's Boomerang (11905) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | top |  |
| 22 | Adaptive Combat Assistant (272437) | 0.0 | 0.5 |  |  | 0.5 | 0.5 | 0.5 | top |  |
| 23 | Scalding Flamehoof (280074) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | top |  |
| 25 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 27 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 28 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 30 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 68 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 82 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 83 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (35 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20069) | 59.5 |  |  |  | 59.5 | 60.7 | 62.5 | top, top two-hand |  |
| 2 | Elemental Mage Staff (944) | 56.8 |  |  |  | 56.8 | 58.1 | 60.0 | top, top two-hand, current |  |
| 3 | Sageclaw (20070) | 53.1 |  |  |  | 53.1 | 54.2 | 56.0 | top, top one-hand, guide | yes |
| 4 | Headmaster's Charge (13937) | 49.2 | 1.9 |  |  | 51.1 | 52.2 | 54.0 | top, top two-hand, guide |  |
| 5 | Staff of Sorrow (280082) | 49.5 |  |  |  | 49.5 | 51.0 | 39.6 | top, top two-hand |  |
| 6 | Nanaya's Control Spire (280023) | 48.0 |  |  |  | 48.0 | 49.1 | 50.7 | top, top two-hand, guide |  |
| 7 | Lord Valthalak's Staff of Command (22335) | 49.3 |  |  |  | 49.3 | 50.7 | 43.6 | top, top two-hand, guide |  |
| 8 | Wit's Edge (276632) | 46.6 |  |  |  | 46.6 | 47.6 | 49.2 | top, top one-hand, guide |  |
| 9 | Rod of the Ogre Magi (18534) | 46.2 |  |  |  | 46.2 | 47.2 | 48.6 | top, top two-hand, guide |  |
| 10 | Stoneflower Staff (18353) | 45.5 |  |  |  | 45.5 | 46.5 | 47.8 | top, top two-hand |  |
| 11 | Witchblade (13964) | 44.7 |  |  |  | 44.7 | 45.7 | 47.2 | top, top one-hand, guide |  |
| 12 | Crackling Staff (19102) | 42.8 |  |  |  | 42.8 | 43.8 | 45.1 | top, top two-hand |  |
| 13 | Grove Subjugator's Blade (287034) | 42.2 |  |  |  | 42.2 | 43.1 | 44.4 | top, top one-hand, guide |  |
| 14 | Trindlehaven Staff (13161) | 40.6 |  |  |  | 40.6 | 41.5 | 42.8 | top, top two-hand |  |
| 15 | Clever Expeditionary's Spellblade (271928) | 40.4 |  |  |  | 40.4 | 41.3 | 42.7 | top, top one-hand, guide |  |
| 16 | Mind Carver (18396) | 39.4 |  |  |  | 39.4 | 40.2 | 41.6 | top, top one-hand, guide |  |
| 17 | Blade of Necromancy (22332) | 39.4 |  |  |  | 39.4 | 40.2 | 41.6 | top, top one-hand, guide |  |
| 18 | Kindling Stave (11750) | 38.9 |  |  |  | 38.9 | 39.8 | 40.9 | top, top two-hand |  |
| 19 | Blade of Eternal Darkness (17780) | 33.9 | 4.7 |  |  | 38.6 | 39.4 | 40.6 | top, top one-hand |  |
| 20 | Dancing Sliver (15854) | 38.3 |  |  |  | 38.3 | 39.2 | 40.4 | top |  |
| 21 | Wisepaw Totem (274420) | 38.2 |  |  |  | 38.2 | 39.1 | 40.3 | top |  |
| 22 | Arbiter's Blade (11784) | 38.9 |  |  |  | 38.9 | 39.9 | 35.2 | top, top one-hand, guide |  |
| 23 | Inventor's Focal Sword (17719) | 37.8 |  |  |  | 37.8 | 38.6 | 39.8 | top one-hand |  |
| 24 | Spire of the Stoneshaper (12532) | 36.6 |  |  |  | 36.6 | 37.4 | 38.6 | unvalued: unmodelled use |  |
| 25 | Blood-Etched Blade (11922) | 36.1 |  |  |  | 36.1 | 36.9 | 38.2 | top one-hand |  |
| 72 | Ironwood Blade (279259) | 8.0 |  |  |  | 8.0 | 8.4 | 0.0 | guide |  |
| 94 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 96 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 100 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 103 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 137 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 152 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 179 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (25 of 567 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 15.9 |  |  |  | 15.9 | 16.2 | 16.8 | top, guide | yes |
| 2 | Tome of the Ice Lord (19310) | 14.8 |  |  |  | 14.8 | 15.1 | 15.6 | top, guide |  |
| 3 | Spirit of Aquementas (11904) | 11.5 |  |  |  | 11.5 | 11.7 | 12.1 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 11.5 |  |  |  | 11.5 | 11.8 | 12.1 | top, guide |  |
| 5 | Tome of the Lost (22253) | 10.5 |  |  |  | 10.5 | 10.7 | 11.1 | top, guide |  |
| 6 | High Councillor's Scepter of Frozen Wrath (15941, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 7 | Master's Rod of Frozen Wrath (15942, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 8 | Eternal Rod of Frozen Wrath (15989, suffix 1966) | 10.4 |  |  |  | 10.4 | 10.6 | 11.0 | top |  |
| 9 | Elegant Scepter of Magic (15940, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 10 | Bonecaster's Star of Magic (15986, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 11 | Astral Orb of Magic (15987, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 12 | Resplendent Orb of Magic (15988, suffix 990410) | 9.8 |  |  |  | 9.8 | 10.1 | 10.4 | top |  |
| 13 | Drakestone of Frozen Wrath (10796, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 14 | Mystical Orb of Frozen Wrath (15938, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 15 | Councillor's Scepter of Frozen Wrath (15939, suffix 1965) | 9.5 |  |  |  | 9.5 | 9.7 | 10.1 | top |  |
| 16 | Scepter of Interminable Focus (22329) | 9.8 |  |  |  | 9.8 | 10.0 | 5.8 | top |  |
| 17 | Duskwoven Branch of Frozen Wrath (15936, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 18 | Opulent Scepter of Frozen Wrath (15984, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 19 | Arachnidian Branch of Frozen Wrath (15985, suffix 1964) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top |  |
| 20 | Abjurer's Crystal of Frozen Wrath (9944, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 21 | Gaea's Scepter of Frozen Wrath (15983, suffix 1963) | 8.6 |  |  |  | 8.6 | 8.8 | 9.1 | top |  |
| 35 | Penelope's Rose (15805) | 4.8 |  |  |  | 4.8 | 5.0 | 5.1 | guide |  |
| 47 | Book of the Dead (13353) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | unvalued: unmodelled use |  |
| 56 | Lapidis Tankard of Tidesippe (4696) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 60 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 183 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Biting Cold (19108) | 7.2 |  |  |  | 7.2 | 7.4 | 7.7 | top, guide |  |
| 2 | Bonecreeper Stylus (13938) | 6.5 |  |  |  | 6.5 | 6.6 | 6.8 | top, guide |  |
| 3 | Lunar Wand of Magic (15283, suffix 990144) | 6.0 |  |  |  | 6.0 | 6.1 | 6.4 | top |  |
| 4 | Ritssyn's Wand of Bad Mojo (22408) | 6.0 |  |  |  | 6.0 | 6.1 | 6.4 | top, current | yes |
| 5 | Oblivion's Touch (18761) | 5.6 |  |  |  | 5.6 | 5.7 | 5.9 | top, guide |  |
| 6 | Felflick's Fire Flicker (275837) | 5.5 |  |  |  | 5.5 | 5.6 | 5.8 | top, guide |  |
| 7 | Glowstar Rod of Frozen Wrath (15281, suffix 1958) | 5.0 |  |  |  | 5.0 | 5.1 | 5.3 | top |  |
| 8 | Dragon Finger of Frozen Wrath (15282, suffix 1958) | 5.0 |  |  |  | 5.0 | 5.1 | 5.3 | top, current |  |
| 9 | Lethtendris's Wand (18301) | 4.9 |  |  |  | 4.9 | 5.0 | 5.2 | top |  |
| 10 | Greater Eternal Wand (249237) | 4.9 |  |  |  | 4.9 | 5.0 | 5.2 | top |  |
| 11 | Ivory Wand of Frozen Wrath (15279, suffix 1957) | 4.5 |  |  |  | 4.5 | 4.6 | 4.8 | top |  |
| 12 | Wizard's Hand of Frozen Wrath (15280, suffix 1957) | 4.5 |  |  |  | 4.5 | 4.6 | 4.8 | top |  |
| 13 | Lesser Eternal Wand (249232) | 4.4 |  |  |  | 4.4 | 4.5 | 4.6 | top |  |
| 14 | Satyr's Touch (287036) | 4.0 |  |  |  | 4.0 | 4.2 | 0.0 | top |  |
| 15 | Torch of Light (279246) | 3.3 |  |  |  | 3.3 | 3.4 | 3.5 | top, guide |  |
| 16 | Sparklance Wand (280031) | 3.2 |  |  |  | 3.2 | 3.2 | 3.2 | top |  |
| 17 | Tidesong Wand (276735) | 2.9 |  |  |  | 2.9 | 2.9 | 2.9 | top |  |
| 18 | Noxious Shooter (17745) | 2.7 |  |  |  | 2.7 | 2.8 | 2.9 | top |  |
| 19 | Serpentine Skuller (12605) | 2.3 |  |  |  | 2.3 | 2.3 | 2.4 | top |  |
| 20 | Wand of Eternal Light (22254) | 2.2 |  |  |  | 2.2 | 2.3 | 2.3 | top |  |
| 21 | Wand of Arcane Potency (18338) | 1.5 |  |  |  | 1.5 | 1.5 | 1.6 | top |  |

