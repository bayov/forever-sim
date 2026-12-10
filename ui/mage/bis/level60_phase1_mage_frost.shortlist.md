# Shortlist: mage_frost

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `3c32e129175e0cd70c25`, in 52s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 14.0% (below 16% spell hit).

Final set: spell hit 16.3% (above 16% spell hit).

Weights per point (the six largest):

- current: Hit 8.8176, Crit 4.3513, SpellPenetration 1.2726, SpellPower 0.5607, SpellDamage 0.5607, FrostPower 0.4652
- below 16% spell hit: Hit 8.3460, Crit 4.2387, SpellPenetration 1.2578, SpellPower 0.5546, SpellDamage 0.5546, FrostPower 0.4601
- above 16% spell hit: Crit 4.3180, SpellPenetration 1.3187, SpellPower 0.5809, SpellDamage 0.5809, FrostPower 0.4826, ArcanePower 0.0983

## head (29 of 418 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spellweaver's Turban (22267) | 27.3 |  |  |  | 27.3 | 26.6 | 19.2 | top, current | yes |
| 2 | Manaflare Crown (280455) | 21.3 |  |  | 4.3 | 25.7 | 25.4 | 26.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sorcerer's Crown (226935) | 22.1 |  |  | 2.1 | 24.3 | 24.0 | 24.6 | top, guide |  |
| 4 | Crown of the Hollow Queen (278615) | 21.7 |  |  |  | 21.7 | 21.4 | 22.3 | top |  |
| 5 | Netherwind Crown (16914) | 20.2 |  |  |  | 20.2 | 20.0 | 20.7 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 6 | Frost Runed Headdress (19105) | 19.9 |  |  |  | 19.9 | 19.7 | 20.6 | top |  |
| 7 | Eternal Crown of Frozen Wrath (14332, suffix 1979) | 19.1 |  |  |  | 19.1 | 18.9 | 19.8 | top |  |
| 8 | High Councillor's Circlet of Frozen Wrath (10139, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 9 | Master's Hat of Frozen Wrath (10250, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 10 | Celestial Crown of Frozen Wrath (14312, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 11 | Resplendent Circlet of Frozen Wrath (14322, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 12 | Crimson Felt Hat (18727) | 17.7 |  |  |  | 17.7 | 17.5 | 18.2 | top, guide |  |
| 13 | Elegant Circlet of Frozen Wrath (10219, suffix 1976) | 17.2 |  |  |  | 17.2 | 17.0 | 17.9 | top |  |
| 14 | Bonecaster's Crown of Frozen Wrath (14307, suffix 1976) | 17.2 |  |  |  | 17.2 | 17.0 | 17.9 | top |  |
| 15 | Councillor's Circlet of Frozen Wrath (10097, suffix 1975) | 16.7 |  |  |  | 16.7 | 16.6 | 17.4 | top |  |
| 16 | Mystical Headwrap of Frozen Wrath (10175, suffix 1975) | 16.7 |  |  |  | 16.7 | 16.6 | 17.4 | top |  |
| 17 | Arachnidian Circlet of Frozen Wrath (14293, suffix 1975) | 16.7 |  |  |  | 16.7 | 16.6 | 17.4 | top |  |
| 18 | Opulent Crown of Frozen Wrath (14281, suffix 1973) | 15.4 |  |  |  | 15.4 | 15.2 | 15.9 | top |  |
| 19 | Spellpower Goggles Xtreme Plus (15999) | 15.1 |  |  |  | 15.1 | 15.0 | 15.7 | top |  |
| 20 | Duskwoven Turban of Magic (10061, suffix 990496) | 14.6 |  |  |  | 14.6 | 14.4 | 15.1 | top |  |
| 23 | Cowl of Dark Ambition (280072) | 13.2 |  |  |  | 13.2 | 13.0 | 13.5 | guide |  |
| 24 | Dreadmist Mask (16698) | 9.9 |  |  | 3.4 | 13.2 | 13.1 | 13.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | The Postmaster's Band (13390) | 10.6 |  |  | 1.7 | 12.3 | 12.2 | 12.4 | guide |  |
| 29 | Magister's Crown (16686) | 8.8 |  |  | 3.4 | 12.2 | 12.1 | 12.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Mooncloth Circlet (14140) | 9.5 |  |  |  | 9.5 | 9.4 | 9.9 | guide |  |
| 39 | Devout Crown (16693) | 6.0 |  |  | 3.4 | 9.4 | 9.3 | 9.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Ironweave Cowl (22302) | 7.5 |  |  |  | 7.5 | 7.4 | 7.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 63 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 382 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nacreous Shell Necklace (22403) | 14.6 |  |  |  | 14.6 | 14.0 | 5.9 | top, current | yes |
| 2 | Onyxia Tooth Pendant (18404) | 13.2 |  |  |  | 13.2 | 12.6 | 4.3 | top |  |
| 3 | Orb of the Darkmoon (19426) | 12.3 |  |  |  | 12.3 | 12.2 | 12.8 | top, guide |  |
| 4 | Star of Mystaria (12103) | 12.1 |  |  |  | 12.1 | 11.5 | 0.6 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 11.5 |  |  |  | 11.5 | 10.8 | 0.0 | top |  |
| 6 | Shockseed Amulet (278546) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 7 | Everstaring Abomination Eye (284097) | 8.8 |  |  |  | 8.8 | 8.3 | 0.0 | top |  |
| 8 | Beads of Ogre Might (22150) | 8.8 |  |  |  | 8.8 | 8.3 | 0.0 | top |  |
| 9 | Pendant of Celerity (22340) | 8.8 |  |  |  | 8.8 | 8.3 | 0.0 | top |  |
| 10 | Sentimental Locket (276740) | 8.8 |  |  |  | 8.8 | 8.3 | 0.0 | top |  |
| 11 | Skywarden Pendant (278298) | 8.8 |  |  |  | 8.8 | 8.3 | 0.0 | top |  |
| 12 | Beads of Ogre Mojo (22149) | 8.3 |  |  |  | 8.3 | 8.3 | 8.5 | top, guide |  |
| 13 | Whisperchain Amulet (278453) | 8.3 |  |  |  | 8.3 | 8.1 | 8.4 | top |  |
| 14 | Lady Maye's Pendant (14558) | 7.8 |  |  |  | 7.8 | 7.8 | 7.9 | top, guide |  |
| 15 | Illegible Dogtags (274384) | 7.6 |  |  |  | 7.6 | 7.6 | 7.9 | top |  |
| 16 | Emberfury Talisman (12929) | 7.7 |  |  |  | 7.7 | 7.6 | 7.8 | top, guide |  |
| 17 | Archlight Talisman (15856) | 7.6 |  |  |  | 7.6 | 7.5 | 7.8 | top |  |
| 18 | Demon Worshipper's Necklace (287035) | 7.3 |  |  |  | 7.3 | 7.2 | 7.4 | top |  |
| 19 | Museum Keeper's Chain (281636) | 7.0 |  |  |  | 7.0 | 7.0 | 7.2 | top |  |
| 20 | Frost's Whisper Pendant (281281) | 6.7 |  |  |  | 6.7 | 6.7 | 7.0 | top |  |
| 21 | Animated Chain Necklace (18723) | 6.2 |  |  |  | 6.2 | 6.1 | 6.4 | top |  |
| 22 | Tempest Talisman (18317) | 6.0 |  |  |  | 6.0 | 5.9 | 6.0 | top |  |
| 23 | Braided Seer Stones (282019) | 5.6 |  |  |  | 5.6 | 5.5 | 5.8 | top |  |
| 24 | High Order Pendant (281286) | 4.9 |  |  |  | 4.9 | 4.8 | 5.0 | top |  |
| 25 | Jeweled Amulet of Cainwyn (1443) | 4.9 |  |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 26 | Elder Magus Pendant (18397) | 4.8 |  |  |  | 4.8 | 4.8 | 4.9 | top |  |
| 27 | Pebble of Kajaro (19599) | 4.8 |  |  |  | 4.8 | 4.8 | 4.9 | top |  |
| 28 | Pebble of Kajaro (19598) | 4.8 |  |  |  | 4.8 | 4.8 | 4.9 | top |  |
| 67 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | guide |  |

## shoulder (34 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 22.9 |  |  | 4.3 | 27.2 | 26.6 | 18.8 | top, guide: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Dreamless Sky Epaulets (278441) | 21.6 |  |  |  | 21.6 | 21.0 | 13.1 | top |  |
| 3 | Manaflare Mantle (273906) | 21.4 |  |  |  | 21.4 | 20.8 | 13.8 | top |  |
| 4 | Rugged Mantle of the Timbermaw (227808) | 20.8 |  |  |  | 20.8 | 20.5 | 21.2 | top, current |  |
| 5 | Mantle of the Timbermaw (19050) | 15.0 |  |  |  | 15.0 | 14.8 | 15.2 | top, guide |  |
| 6 | Argent Shoulders (19059) | 14.0 |  |  |  | 14.0 | 13.9 | 14.5 | top, guide |  |
| 7 | Master's Mantle of Magic (10253, suffix 990447) | 14.0 |  |  |  | 14.0 | 13.9 | 14.5 | top |  |
| 8 | Eternal Spaulders of Magic (14335, suffix 990447) | 14.0 |  |  |  | 14.0 | 13.9 | 14.5 | top |  |
| 9 | High Councillor's Mantle of Frozen Wrath (10142, suffix 1971) | 14.0 |  |  |  | 14.0 | 13.8 | 14.5 | top |  |
| 10 | Resplendent Epaulets of Frozen Wrath (14325, suffix 1971) | 14.0 |  |  |  | 14.0 | 13.8 | 14.5 | top |  |
| 11 | Elegant Mantle of Frozen Wrath (10210, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 12 | Celestial Pauldrons of Frozen Wrath (14316, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 13 | Boreal Mantle (11782) | 13.3 |  |  |  | 13.3 | 13.1 | 13.7 | top, guide |  |
| 14 | Frozen Shoulderpads (278312) | 13.1 |  |  |  | 13.1 | 13.0 | 13.5 | top |  |
| 15 | Burial Shawl (18681) | 12.6 |  |  |  | 12.6 | 12.5 | 12.9 | top, guide |  |
| 16 | Councillor's Shoulders of Frozen Wrath (10100, suffix 1968) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 17 | Mystical Mantle of Frozen Wrath (10172, suffix 1968) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 18 | Bonecaster's Spaulders of Frozen Wrath (14298, suffix 1968) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 19 | Sorcerer's Mantle (226936) | 9.7 |  |  | 2.1 | 11.8 | 11.7 | 11.8 | top, guide |  |
| 20 | Arachnidian Pauldrons of Magic (14296, suffix 990433) | 11.2 |  |  |  | 11.2 | 11.1 | 11.6 | top |  |
| 23 | Dreadmist Mantle (16701) | 7.5 |  |  | 3.4 | 10.8 | 10.8 | 11.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Soulstealer Mantle (13374) | 10.7 |  |  |  | 10.7 | 10.3 | 1.8 | guide |  |
| 25 | Thuzadin Mantle (22412) | 10.0 |  |  |  | 10.0 | 9.9 | 10.2 | guide |  |
| 27 | Sunderseer Mantle (13185) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | guide |  |
| 28 | Highlander's Epaulets (20061) | 8.2 |  |  | 1.4 | 9.7 | 9.6 | 9.8 | set partner |  |
| 29 | Magister's Mantle (16689) | 6.4 |  |  | 3.4 | 9.8 | 9.7 | 9.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Shroud of the Nathrezim (18720) | 9.7 |  |  |  | 9.7 | 9.5 | 9.7 | guide |  |
| 31 | Necropile Mantle (14633) | 6.0 |  |  | 3.2 | 9.2 | 9.1 | 9.3 | set partner |  |
| 34 | Rotgrip Mantle (17732) | 8.9 |  |  |  | 8.9 | 8.8 | 9.0 | guide |  |
| 36 | Runecloth Shoulders (13867) | 8.0 |  |  |  | 8.0 | 8.0 | 8.2 | guide |  |
| 37 | Elder Wizard's Mantle (13013) | 7.9 |  |  |  | 7.9 | 7.8 | 8.0 | guide |  |
| 39 | Devout Mantle (16695) | 4.1 |  |  | 3.4 | 7.4 | 7.4 | 7.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Ironweave Mantle (22305) | 6.0 |  |  |  | 6.0 | 5.9 | 6.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 56 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 20.7 |  |  |  | 20.7 | 20.0 | 11.3 | top | yes |
| 2 | Arcanoweave Cloak (272411) | 18.5 |  |  |  | 18.5 | 17.9 | 9.9 | top, current |  |
| 3 | Decayer's Drape (278270) | 17.7 |  |  |  | 17.7 | 17.2 | 9.2 | top |  |
| 4 | Eskhandar's Pelt (18204) | 13.2 |  |  |  | 13.2 | 12.6 | 4.3 | top |  |
| 5 | Sapphiron Drape (17078) | 12.1 |  |  |  | 12.1 | 11.9 | 12.3 | top |  |
| 6 | Master's Cloak of Magic (10249, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 7 | Adventurer's Cape of Magic (10258, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 8 | Masterwork Cape of Magic (10267, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 9 | Supreme Cape of Magic (15437, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 10 | Archivist Cape of Frozen Wrath (13386, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 11 | High Councillor's Cloak of Frozen Wrath (10138, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 12 | Eternal Cloak of Frozen Wrath (14331, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 13 | Mighty Cloak of Frozen Wrath (10148, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 14 | Mercurial Cloak of Frozen Wrath (10159, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 15 | Elegant Cloak of Frozen Wrath (10212, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 16 | Nightshade Cloak of Frozen Wrath (10224, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 17 | Resplendent Cloak of Frozen Wrath (14321, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 18 | Magnificent Cloak of Frozen Wrath (15671, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 19 | Triumphant Cloak of Frozen Wrath (15681, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 25 | Bonecaster's Cape of Frozen Wrath (14300, suffix 1963) | 8.8 |  |  |  | 8.8 | 8.7 | 9.2 | top |  |
| 26 | Celestial Cape of Frozen Wrath (14313, suffix 1963) | 8.8 |  |  |  | 8.8 | 8.7 | 9.2 | top |  |
| 30 | Hide of the Wild (18510) | 8.7 |  |  |  | 8.7 | 8.6 | 8.9 | guide |  |
| 35 | Amplifying Cloak (18350) | 8.4 |  |  |  | 8.4 | 8.3 | 8.7 | guide |  |
| 36 | Spritecaster Cape (11623) | 8.4 |  |  |  | 8.4 | 8.3 | 8.6 | guide |  |
| 43 | Shroud of the Exile (15421) | 7.6 |  |  |  | 7.6 | 7.5 | 7.8 | guide |  |
| 45 | Frostweaver Cape (12968) | 7.2 |  |  |  | 7.2 | 7.1 | 7.3 | guide |  |
| 136 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (31 of 899 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Archmage (14152) | 27.8 | 0.0 |  |  | 27.8 | 27.5 | 28.5 | top, current | yes |
| 2 | Robes of Dark Summons (280057) | 27.6 |  |  |  | 27.6 | 26.7 | 12.2 | top, guide |  |
| 3 | Alanna's Embrace (13314) | 21.0 |  |  |  | 21.0 | 20.8 | 21.6 | top, guide |  |
| 4 | Robe of Winter Night (14136) | 19.7 |  |  |  | 19.7 | 19.4 | 20.3 | top, guide |  |
| 5 | Darkwater Robes (21527) | 19.6 |  |  |  | 19.6 | 19.4 | 20.2 | top |  |
| 6 | Sorcerer's Robes (226932) | 17.5 |  |  | 2.1 | 19.7 | 19.5 | 20.1 | top, guide |  |
| 7 | High Councillor's Tunic of Frozen Wrath (10135, suffix 1979) | 19.1 |  |  |  | 19.1 | 18.9 | 19.8 | top |  |
| 8 | High Councillor's Robe of Frozen Wrath (10143, suffix 1979) | 19.1 |  |  |  | 19.1 | 18.9 | 19.8 | top |  |
| 9 | Master's Vest of Frozen Wrath (10246, suffix 1979) | 19.1 |  |  |  | 19.1 | 18.9 | 19.8 | top |  |
| 10 | Master's Robe of Frozen Wrath (10254, suffix 1979) | 19.1 |  |  |  | 19.1 | 18.9 | 19.8 | top |  |
| 11 | Eternal Chestguard of Frozen Wrath (14328, suffix 1979) | 19.1 |  |  |  | 19.1 | 18.9 | 19.8 | top |  |
| 12 | Eternal Wraps of Frozen Wrath (14336, suffix 1979) | 19.1 |  |  |  | 19.1 | 18.9 | 19.8 | top |  |
| 13 | Elegant Robes of Frozen Wrath (10215, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 14 | Elegant Tunic of Frozen Wrath (10218, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 15 | Celestial Tunic of Frozen Wrath (14308, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 16 | Celestial Silk Robes of Frozen Wrath (14317, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 17 | Resplendent Tunic of Frozen Wrath (14318, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 18 | Resplendent Robes of Frozen Wrath (14326, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 19 | Vest of Unshackled Beasts (278541) | 18.6 |  |  |  | 18.6 | 18.4 | 19.1 | top |  |
| 20 | Robe of Withered Boughs (278236) | 18.3 |  |  |  | 18.3 | 18.1 | 18.8 | top |  |
| 26 | Bonecaster's Shroud of Frozen Wrath (14303, suffix 1976) | 17.2 |  |  |  | 17.2 | 17.0 | 17.9 | top |  |
| 34 | Robe of Everlasting Night (18385) | 16.3 |  |  |  | 16.3 | 16.1 | 16.7 | guide |  |
| 43 | Freezing Lich Robes (14340) | 14.0 |  |  |  | 14.0 | 13.8 | 14.5 | guide |  |
| 44 | Robes of the Royal Crown (11924) | 13.7 |  |  |  | 13.7 | 13.5 | 14.1 | guide |  |
| 45 | The Postmaster's Tunic (13388) | 11.8 |  |  | 1.7 | 13.5 | 13.4 | 13.8 | set partner |  |
| 46 | Necropile Robe (14626) | 9.5 |  |  | 3.2 | 12.6 | 12.5 | 12.8 | set partner |  |
| 47 | Magister's Robes (16688) | 9.2 |  |  | 3.4 | 12.5 | 12.5 | 12.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Devout Robe (16690) | 6.0 |  |  | 3.4 | 9.4 | 9.3 | 9.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Dreadmist Robe (16700) | 5.7 |  |  | 3.4 | 9.0 | 9.0 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Ironweave Robe (22301) | 5.1 |  |  |  | 5.1 | 5.1 | 5.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 98 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (29 of 337 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 13.0 |  |  |  | 13.0 | 12.9 | 13.4 | top, current | yes |
| 2 | Sorcerer's Bindings (226929) | 9.9 |  |  | 2.1 | 12.0 | 11.9 | 12.3 | top, guide |  |
| 3 | Dryad's Wrist Bindings (19596) | 11.7 |  |  |  | 11.7 | 11.6 | 12.1 | top |  |
| 4 | High Councillor's Bracers of Magic (10136, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 5 | Master's Bracers of Magic (10248, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 6 | Eternal Bindings of Magic (14330, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 7 | Elegant Bracers of Frozen Wrath (10213, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 8 | Flameweave Cuffs of Frozen Wrath (11766, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 9 | Tearfall Bracers of Frozen Wrath (13409, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 10 | Celestial Bindings of Frozen Wrath (14311, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 11 | Resplendent Bracelets of Frozen Wrath (14320, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 12 | Moonwake Bands (278210) | 9.3 |  |  |  | 9.3 | 9.2 | 9.5 | top |  |
| 13 | Councillor's Cuffs of Frozen Wrath (10096, suffix 1963) | 8.8 |  |  |  | 8.8 | 8.7 | 9.2 | top |  |
| 14 | Mystical Bracers of Frozen Wrath (10173, suffix 1963) | 8.8 |  |  |  | 8.8 | 8.7 | 9.2 | top |  |
| 15 | Bonecaster's Bindings of Frozen Wrath (14301, suffix 1963) | 8.8 |  |  |  | 8.8 | 8.7 | 9.2 | top |  |
| 16 | Manaflow Bracers (278928) | 8.7 |  |  |  | 8.7 | 8.6 | 8.9 | top |  |
| 17 | Black Court Bindings (279047) | 8.8 |  |  |  | 8.8 | 8.3 | 0.0 | top |  |
| 18 | Duskwoven Bracers of Frozen Wrath (10059, suffix 1962) | 7.9 |  |  |  | 7.9 | 7.8 | 8.2 | top |  |
| 19 | Arachnidian Bracelets of Frozen Wrath (14291, suffix 1962) | 7.9 |  |  |  | 7.9 | 7.8 | 8.2 | top |  |
| 20 | Sublime Wristguards (18497) | 7.6 |  |  |  | 7.6 | 7.5 | 7.8 | top, guide |  |
| 21 | Necropile Cuffs (14629) | 4.3 |  |  | 3.2 | 7.5 | 7.4 | 7.5 | top |  |
| 22 | Runecloth Cuffs (254123) | 7.0 |  |  |  | 7.0 | 7.0 | 7.2 | guide |  |
| 23 | Dreadmist Bracers (16703) | 3.8 |  |  | 3.4 | 7.1 | 7.1 | 7.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Magister's Bindings (16683) | 3.7 |  |  | 3.4 | 7.0 | 7.0 | 7.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Netherfroth Cuffs (254063) | 6.7 |  |  |  | 6.7 | 6.6 | 6.8 | guide |  |
| 27 | Shallow Bindings (275390) | 6.2 |  |  |  | 6.2 | 6.1 | 6.4 | guide |  |
| 28 | Devout Bracers (16697) | 2.9 |  |  | 3.4 | 6.3 | 6.3 | 6.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Manacle Cuffs (11962) | 5.2 |  |  |  | 5.2 | 5.2 | 5.3 | guide |  |
| 32 | Ironweave Bracers (22313) | 5.1 |  |  |  | 5.1 | 4.9 | 0.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (28 of 379 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Gauntlets (226930) | 16.8 |  |  | 2.1 | 18.9 | 18.4 | 10.2 | top, current | yes |
| 2 | Manaflare Gloves (273905) | 16.5 |  |  |  | 16.5 | 15.9 | 8.7 | top |  |
| 3 | Sandworm Skin Gloves (20716) | 15.6 |  |  |  | 15.6 | 15.4 | 16.1 | top |  |
| 4 | Compound Gloves (287018) | 15.0 |  |  |  | 15.0 | 14.4 | 6.4 | top, guide |  |
| 5 | Master's Gloves of Magic (10251, suffix 990447) | 14.0 |  |  |  | 14.0 | 13.9 | 14.5 | top |  |
| 6 | Eternal Gloves of Magic (14333, suffix 990447) | 14.0 |  |  |  | 14.0 | 13.9 | 14.5 | top |  |
| 7 | Hands of Power (13253) | 13.7 |  |  |  | 13.7 | 13.5 | 14.1 | top, guide |  |
| 8 | High Councillor's Gloves of Frozen Wrath (10140, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 9 | Resplendent Gauntlets of Frozen Wrath (14323, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 10 | Elegant Gloves of Frozen Wrath (10214, suffix 1969) | 12.6 |  |  |  | 12.6 | 12.4 | 13.0 | top |  |
| 11 | Celestial Handwraps of Frozen Wrath (14314, suffix 1969) | 12.6 |  |  |  | 12.6 | 12.4 | 13.0 | top |  |
| 12 | Dreadmist Wraps (16705) | 9.6 |  |  | 3.4 | 13.0 | 12.5 | 4.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Earth Warder's Gloves (21318) | 12.3 |  |  |  | 12.3 | 12.2 | 12.8 | top |  |
| 14 | Councillor's Gloves of Frozen Wrath (10099, suffix 1968) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 15 | Bonecaster's Gloves of Frozen Wrath (14302, suffix 1968) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 16 | Mystical Gloves of Magic (10176, suffix 990433) | 11.2 |  |  |  | 11.2 | 11.1 | 11.6 | top |  |
| 17 | Duskwoven Gloves of Frozen Wrath (10062, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 18 | Opulent Gloves of Frozen Wrath (14282, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 19 | Arachnidian Gloves of Frozen Wrath (14294, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 20 | Frostweave Gloves (13870) | 10.3 |  |  |  | 10.3 | 10.2 | 10.6 | top |  |
| 21 | Desert Bloom Gloves (20717) | 10.0 |  |  |  | 10.0 | 9.9 | 10.3 | top |  |
| 22 | Mana Shaping Handwraps (22256) | 9.9 |  |  |  | 9.9 | 9.8 | 10.2 | top |  |
| 23 | Frothing Gloves (254097) | 9.7 |  |  |  | 9.7 | 9.6 | 10.0 | top, guide |  |
| 24 | Shivery Handwraps (18693) | 9.0 |  |  |  | 9.0 | 8.9 | 9.2 | guide |  |
| 26 | Magister's Gloves (16684) | 5.2 |  |  | 3.4 | 8.5 | 8.5 | 8.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Runecloth Gloves (13863) | 7.5 |  |  |  | 7.5 | 7.4 | 7.7 | guide |  |
| 33 | Devout Gloves (16692) | 3.7 |  |  | 3.4 | 7.0 | 7.0 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Ironweave Gloves (22304) | 4.8 |  |  |  | 4.8 | 4.7 | 4.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (28 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 24.8 |  |  |  | 24.8 | 24.1 | 16.3 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 17.0 |  |  |  | 17.0 | 16.7 | 17.2 | top, guide |  |
| 3 | Ban'thok Sash (11662) | 16.4 |  |  |  | 16.4 | 15.9 | 7.8 | top, guide |  |
| 4 | Webwoven Sash (278659) | 16.1 |  |  |  | 16.1 | 15.6 | 7.6 | top |  |
| 5 | Highlander's Cloth Girdle (20047) | 12.7 |  |  | 1.4 | 14.2 | 14.0 | 14.4 | top |  |
| 6 | High Councillor's Sash of Frozen Wrath (10144, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 7 | Master's Belt of Frozen Wrath (10255, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 8 | Eternal Cord of Frozen Wrath (14337, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 9 | Sorcerer's Belt (226934) | 11.2 |  |  | 2.1 | 13.4 | 13.2 | 13.6 | top, guide |  |
| 10 | Elegant Belt of Frozen Wrath (10216, suffix 1969) | 12.6 |  |  |  | 12.6 | 12.4 | 13.0 | top |  |
| 11 | Resplendent Belt of Frozen Wrath (14327, suffix 1969) | 12.6 |  |  |  | 12.6 | 12.4 | 13.0 | top |  |
| 12 | Magician's Cord (272393) | 12.8 |  |  |  | 12.8 | 12.6 | 13.0 | top, guide |  |
| 13 | Bonecaster's Belt of Frozen Wrath (14304, suffix 1968) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 14 | Celestial Belt of Frozen Wrath (14309, suffix 1968) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 15 | Belt of Restorative Gales (278272) | 11.9 |  |  |  | 11.9 | 11.8 | 12.2 | top |  |
| 16 | Cincture of Possession (278428) | 11.4 |  |  |  | 11.4 | 11.3 | 11.7 | top |  |
| 17 | Councillor's Sash of Magic (10103, suffix 990433) | 11.2 |  |  |  | 11.2 | 11.1 | 11.6 | top |  |
| 18 | Mystical Belt of Magic (10180, suffix 990433) | 11.2 |  |  |  | 11.2 | 11.1 | 11.6 | top |  |
| 19 | Stormpike Cloth Girdle (19094) | 11.0 |  |  |  | 11.0 | 10.9 | 11.3 | top, guide |  |
| 20 | Opulent Belt of Frozen Wrath (14286, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 21 | Arachnidian Girdle of Frozen Wrath (14289, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 22 | Dreadmist Belt (16702) | 7.5 |  |  | 3.4 | 10.9 | 10.8 | 11.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Magister's Belt (16685) | 7.0 |  |  | 3.4 | 10.4 | 10.3 | 10.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Frothing Waistcord (254083) | 9.6 |  |  |  | 9.6 | 9.5 | 9.9 | guide |  |
| 29 | Oddly Magical Belt (18475) | 9.0 |  |  |  | 9.0 | 8.9 | 9.3 | guide |  |
| 33 | Thuzadin Sash (18740) | 7.8 |  |  |  | 7.8 | 7.7 | 7.9 | guide |  |
| 35 | Devout Belt (16696) | 4.0 |  |  | 3.4 | 7.4 | 7.3 | 7.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Ironweave Belt (22306) | 4.8 |  |  |  | 4.8 | 4.7 | 4.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (31 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 25.4 |  |  |  | 25.4 | 24.8 | 17.0 | top | yes |
| 2 | Sorcerer's Leggings (226933) | 20.9 |  |  | 2.1 | 23.0 | 22.4 | 14.5 | top, current |  |
| 3 | Manaflare Pants (273904) | 19.2 |  |  |  | 19.2 | 19.0 | 19.7 | top |  |
| 4 | High Councillor's Pants of Frozen Wrath (10141, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 5 | Master's Leggings of Frozen Wrath (10252, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 6 | Eternal Sarong of Frozen Wrath (14334, suffix 1978) | 18.6 |  |  |  | 18.6 | 18.4 | 19.3 | top |  |
| 7 | Elegant Leggings of Frozen Wrath (10217, suffix 1977) | 18.1 |  |  |  | 18.1 | 17.9 | 18.8 | top |  |
| 8 | Skyshroud Leggings (13170) | 17.9 |  |  |  | 17.9 | 17.7 | 18.4 | top, guide |  |
| 9 | Celestial Kilt of Frozen Wrath (14315, suffix 1976) | 17.2 |  |  |  | 17.2 | 17.0 | 17.9 | top |  |
| 10 | Resplendent Sarong of Frozen Wrath (14324, suffix 1976) | 17.2 |  |  |  | 17.2 | 17.0 | 17.9 | top |  |
| 11 | Sentinel's Silk Leggings (22752) | 17.4 |  |  |  | 17.4 | 17.2 | 17.8 | top, guide |  |
| 12 | Moonscribe Trousers (278520) | 17.3 |  |  |  | 17.3 | 17.1 | 17.6 | top |  |
| 13 | Councillor's Pants of Frozen Wrath (10101, suffix 1975) | 16.7 |  |  |  | 16.7 | 16.6 | 17.4 | top |  |
| 14 | Bonecaster's Sarong of Frozen Wrath (14305, suffix 1975) | 16.7 |  |  |  | 16.7 | 16.6 | 17.4 | top |  |
| 15 | Magister's Leggings (16687) | 13.2 |  |  | 3.4 | 16.5 | 16.1 | 8.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Dreadspun Legwraps (278934) | 16.1 |  |  |  | 16.1 | 15.9 | 16.5 | top |  |
| 17 | Mystical Leggings of Frozen Wrath (10177, suffix 1974) | 15.8 |  |  |  | 15.8 | 15.6 | 16.4 | top |  |
| 18 | Arachnidian Legguards of Frozen Wrath (14295, suffix 1974) | 15.8 |  |  |  | 15.8 | 15.6 | 16.4 | top |  |
| 19 | Duskwoven Pants of Frozen Wrath (10064, suffix 1973) | 15.4 |  |  |  | 15.4 | 15.2 | 15.9 | top |  |
| 20 | Opulent Leggings of Frozen Wrath (14283, suffix 1973) | 15.4 |  |  |  | 15.4 | 15.2 | 15.9 | top |  |
| 21 | Ghostweave Pants (14144) | 14.6 |  |  |  | 14.6 | 14.4 | 15.1 | top |  |
| 22 | Gaea's Leggings of Magic (14274, suffix 990496) | 14.6 |  |  |  | 14.6 | 14.4 | 15.1 | top |  |
| 26 | Leggings of Curation (280025) | 12.3 |  |  |  | 12.3 | 12.2 | 12.8 | guide |  |
| 28 | Spiritshroud Leggings (12965) | 12.1 |  |  |  | 12.1 | 11.9 | 12.3 | guide |  |
| 30 | Dreadmist Leggings (16699) | 8.0 |  |  | 3.4 | 11.3 | 11.2 | 11.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | The Postmaster's Trousers (13389) | 9.0 |  |  | 1.7 | 10.7 | 10.6 | 10.8 | set partner |  |
| 34 | Ironweave Pants (22303) | 10.1 |  |  |  | 10.1 | 9.6 | 1.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 36 | Necropile Leggings (14632) | 6.1 |  |  | 3.2 | 9.2 | 9.2 | 9.3 | set partner |  |
| 37 | Devout Skirt (16694) | 5.8 |  |  | 3.4 | 9.2 | 9.1 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Incanter's Pantaloons (270127) | 9.0 |  |  |  | 9.0 | 8.9 | 9.2 | guide |  |
| 44 | Runecloth Pants (13865) | 7.9 |  |  |  | 7.9 | 7.8 | 8.1 | guide |  |

## feet (31 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 16.2 |  |  | 4.3 | 20.5 | 20.4 | 21.0 | top, guide: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Sandals (226931) | 13.2 |  |  | 2.1 | 15.3 | 15.2 | 15.6 | top, guide |  |
| 3 | Manaflare Boots (273907) | 15.0 |  |  |  | 15.0 | 14.8 | 15.4 | top |  |
| 4 | Master's Boots of Magic (10247, suffix 990447) | 14.0 |  |  |  | 14.0 | 13.9 | 14.5 | top, current |  |
| 5 | High Councillor's Boots of Frozen Wrath (10137, suffix 1971) | 14.0 |  |  |  | 14.0 | 13.8 | 14.5 | top |  |
| 6 | Eternal Boots of Frozen Wrath (14329, suffix 1971) | 14.0 |  |  |  | 14.0 | 13.8 | 14.5 | top |  |
| 7 | Elegant Boots of Frozen Wrath (10211, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 8 | Celestial Slippers of Frozen Wrath (14310, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 9 | Resplendent Boots of Frozen Wrath (14319, suffix 1970) | 13.5 |  |  |  | 13.5 | 13.3 | 14.0 | top |  |
| 10 | Venomspew Footpads (275606) | 12.3 |  |  |  | 12.3 | 12.2 | 12.8 | top |  |
| 11 | Kayser's Boots of Precision (22231) | 12.6 |  |  |  | 12.6 | 12.1 | 3.8 | top, guide |  |
| 12 | Omnicast Boots (11822) | 12.3 |  |  |  | 12.3 | 12.1 | 12.6 | top, guide |  |
| 13 | Councillor's Boots of Frozen Wrath (10095, suffix 1968) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 14 | Riptide Shoes (18307) | 12.0 |  |  |  | 12.0 | 11.8 | 12.3 | top, guide |  |
| 15 | Dragonrider Boots (18102) | 11.5 |  |  |  | 11.5 | 11.4 | 11.7 | top, guide |  |
| 16 | Mystical Boots of Magic (10179, suffix 990433) | 11.2 |  |  |  | 11.2 | 11.1 | 11.6 | top |  |
| 17 | Bonecaster's Boots of Magic (14299, suffix 990433) | 11.2 |  |  |  | 11.2 | 11.1 | 11.6 | top |  |
| 18 | Necropile Boots (14631) | 8.2 |  |  | 3.2 | 11.3 | 11.2 | 11.5 | top |  |
| 19 | Duskwoven Sandals of Frozen Wrath (10058, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 20 | Opulent Boots of Frozen Wrath (14285, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 21 | Arachnidian Footpads of Frozen Wrath (14290, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 24 | Frothing Sandals (254109) | 10.1 |  |  |  | 10.1 | 10.0 | 10.4 | guide |  |
| 25 | Ironweave Boots (22311) | 9.8 |  |  |  | 9.8 | 9.3 | 0.9 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 26 | Magister's Boots (16682) | 6.3 |  |  | 3.4 | 9.6 | 9.6 | 9.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Rime-encrusted Boots (279268) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | guide |  |
| 28 | Ghostweave Boots (254129) | 9.0 |  |  |  | 9.0 | 8.9 | 9.3 | guide |  |
| 29 | Dreadmist Sandals (16704) | 5.7 |  |  | 3.4 | 9.0 | 9.0 | 9.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Highlander's Cloth Boots (20054) | 7.4 |  |  | 1.4 | 8.9 | 8.8 | 9.1 | set partner |  |
| 34 | The Postmaster's Treads (13391) | 6.4 |  |  | 1.7 | 8.0 | 8.0 | 8.1 | set partner |  |
| 37 | Devout Sandals (16691) | 3.1 |  |  | 3.4 | 6.5 | 6.5 | 6.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Stormcloth Boots (10039) | 4.5 |  |  |  | 4.5 | 4.4 | 4.6 | unvalued: set not in the sim |  |

## finger (30 of 627 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 18.4 |  |  |  | 18.4 | 17.8 | 8.1 | top | yes |
| 2 | Rune Band of Wizardry (22339) | 16.1 |  |  |  | 16.1 | 15.6 | 7.6 | top, current | yes |
| 3 | Channeler's Ring (272406) | 15.1 |  |  |  | 15.1 | 14.6 | 6.4 | top, current |  |
| 4 | Warden's Signet of Brilliance (275982) | 13.9 |  |  |  | 13.9 | 13.7 | 14.2 | top, guide |  |
| 5 | Songstone of Ironforge (12543) | 13.3 |  |  |  | 13.3 | 13.1 | 13.7 | top, guide |  |
| 6 | Gloomrunner's Ring (278426) | 13.2 |  |  |  | 13.2 | 12.5 | 0.0 | top |  |
| 7 | Don Julio's Band (19325) | 13.2 |  |  |  | 13.2 | 12.6 | 4.3 | top |  |
| 8 | Watcher's Signet of Brilliance (275977) | 12.8 |  |  |  | 12.8 | 12.6 | 13.0 | top |  |
| 9 | Ring of Violet Diamonds (278921) | 10.7 |  |  |  | 10.7 | 10.5 | 11.0 | top |  |
| 10 | Maiden's Circle (13001) | 10.7 |  |  |  | 10.7 | 10.6 | 11.0 | top, guide |  |
| 11 | Don Rodrigo's Band (21563) | 10.7 |  |  |  | 10.7 | 10.5 | 10.9 | top |  |
| 12 | Don Mauricio's Band of Domination (22433) | 10.5 |  |  |  | 10.5 | 10.3 | 10.7 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 10.0 |  |  |  | 10.0 | 9.8 | 10.1 | top |  |
| 14 | Venomvessel Ring (280015) | 9.7 |  |  |  | 9.7 | 9.2 | 0.0 | top |  |
| 15 | Ring of Demonic Guile (18314) | 9.7 |  |  |  | 9.7 | 9.2 | 0.8 | top, guide |  |
| 16 | Jereman's Bauble (275738) | 9.4 |  |  |  | 9.4 | 9.3 | 9.6 | top, guide |  |
| 17 | Band of the Damned (276073) | 9.4 |  |  |  | 9.4 | 9.3 | 9.6 | top, guide |  |
| 18 | The Postmaster's Seal (13392) | 7.6 |  |  | 1.7 | 9.2 | 9.2 | 9.5 | top, guide |  |
| 19 | Dragonslayer's Signet (18403) | 9.2 |  |  |  | 9.2 | 9.1 | 9.3 | top |  |
| 20 | Initiate's Signet of Brilliance (275969) | 8.8 |  |  |  | 8.8 | 8.7 | 9.0 | top |  |
| 28 | Ring of Feral Hunger (279512) | 8.2 |  |  |  | 8.2 | 8.1 | 8.4 | top |  |
| 29 | Lorekeeper's Ring (19522) | 7.9 |  |  |  | 7.9 | 7.8 | 8.1 | top |  |
| 30 | Blood of the Martyr (17045) | 7.6 |  |  |  | 7.6 | 7.5 | 7.8 | top |  |
| 31 | Deep Rooted Ring (19109) | 7.6 |  |  |  | 7.6 | 7.5 | 7.8 | top |  |
| 32 | Eternally Frozen Band (284253) | 7.4 |  |  |  | 7.4 | 7.4 | 7.7 | top |  |
| 33 | Frigid Ring (18679) | 7.4 |  |  |  | 7.4 | 7.3 | 7.6 | top |  |
| 42 | Seal of Rivendare (13345) | 6.0 |  |  |  | 6.0 | 5.9 | 6.0 | guide |  |
| 53 | Signet of the Soulless Rider (284102) | 4.4 |  |  |  | 4.4 | 4.2 | 0.0 | unvalued: set not in the sim |  |
| 119 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 158 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (63 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 15.6 |  |  | 15.6 | 15.6 | 15.6 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 10.1 | 1.0 |  |  | 11.1 | 10.9 | 11.4 | top, current | yes |
| 3 | Prism of Duality (278304) | 10.6 |  |  |  | 10.6 | 10.0 | 0.0 | top |  |
| 4 | Eye of the Beast (13968) | 4.4 | 6.1 |  |  | 10.5 | 10.3 | 10.4 | top, guide |  |
| 5 | Blackhand's Breadth (13965) | 4.4 | 4.7 |  |  | 9.0 | 8.9 | 9.0 | top |  |
| 6 | Smolderweb's Eye (13213) | 8.8 |  |  |  | 8.8 | 8.3 | 0.0 | top, guide |  |
| 7 | Briarwood Reed (12930) | 8.4 |  |  |  | 8.4 | 8.3 | 8.7 | top, guide |  |
| 8 | Barov Peasant Caller (14023) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 9 | Draconic Infused Emblem (22268) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top, guide |  |
| 10 | Cleansed Vilebranch Icon (270276) | 6.7 |  |  |  | 6.7 | 6.6 | 6.8 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 6.2 |  |  |  | 6.2 | 6.1 | 6.4 | top, guide |  |
| 12 | Cleansed Vilebranch Medallion (270275) | 6.2 |  |  |  | 6.2 | 5.8 | 0.0 | top, guide |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 14 | Smokey's Lighter (13171) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 15 | Everlook Pathcarver (274759) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 16 | Cannonball Runner (13382) | 4.4 |  |  |  | 4.4 | 4.2 | 0.0 | top, unvalued: unmodelled use |  |
| 17 | Serenity Field (272439) | 3.9 | 0.0 |  |  | 3.9 | 3.9 | 4.1 | top |  |
| 18 | Bolt's Charged Eyeball (280032) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | top |  |
| 19 | Uther's Strength (11302) | 3.4 |  |  |  | 3.4 | 3.3 | 3.5 | top |  |
| 20 | Second Wind (11819) | 2.8 | -0.0 |  |  | 2.8 | 2.7 | 2.9 | top |  |
| 21 | Royal Seal of Eldre'Thalas (18468) | 2.0 |  |  |  | 2.0 | 2.0 | 2.1 | top, guide |  |
| 22 | Adaptive Combat Assistant (272437) | 0.0 | 1.8 |  |  | 1.8 | 1.8 | 1.8 | top |  |
| 23 | Linken's Boomerang (11905) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | top |  |
| 24 | Scalding Flamehoof (280074) | 0.4 |  |  |  | 0.4 | 0.3 | 0.3 | top |  |
| 30 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 32 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 34 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 80 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 95 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 99 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (35 of 621 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20069) | 59.4 |  |  |  | 59.4 | 58.6 | 61.0 | top, top two-hand |  |
| 2 | Elemental Mage Staff (944) | 59.0 |  |  |  | 59.0 | 58.3 | 60.9 | top, top two-hand, guide |  |
| 3 | Dream's Divide (279513) | 60.5 |  |  |  | 60.5 | 59.4 | 53.4 | top, top one-hand |  |
| 4 | Eventide Blade (278221) | 57.1 |  |  |  | 57.1 | 56.4 | 58.9 | top, top one-hand | yes |
| 5 | Soulrip Staff (278229) | 54.0 |  |  |  | 54.0 | 53.4 | 55.8 | top, top two-hand |  |
| 6 | Sageclaw (20070) | 53.7 |  |  |  | 53.7 | 53.0 | 55.4 | top, top one-hand, current |  |
| 7 | Headmaster's Charge (13937) | 50.5 | 1.7 |  |  | 52.1 | 51.6 | 54.0 | top, top two-hand, guide |  |
| 8 | Staff of Sorrow (280082) | 51.5 |  |  |  | 51.5 | 50.4 | 39.6 | top, top two-hand |  |
| 9 | Nanaya's Control Spire (280023) | 49.7 |  |  |  | 49.7 | 49.1 | 51.3 | top, top two-hand, guide |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 51.0 |  |  |  | 51.0 | 50.1 | 43.5 | top, top two-hand, guide |  |
| 11 | Wit's Edge (276632) | 48.2 |  |  |  | 48.2 | 47.7 | 49.9 | top, top one-hand, guide |  |
| 12 | Rod of the Ogre Magi (18534) | 46.5 |  |  |  | 46.5 | 45.9 | 47.8 | top, top two-hand, guide |  |
| 13 | Witchblade (13964) | 46.2 |  |  |  | 46.2 | 45.7 | 47.7 | top, top one-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 45.7 |  |  |  | 45.7 | 45.1 | 46.9 | top, top two-hand |  |
| 15 | Crackling Staff (19102) | 43.7 |  |  |  | 43.7 | 43.2 | 45.0 | top, top two-hand |  |
| 16 | Grove Subjugator's Blade (287034) | 42.5 |  |  |  | 42.5 | 42.0 | 43.8 | top, top one-hand, guide |  |
| 17 | Clever Expeditionary's Spellblade (271928) | 41.3 |  |  |  | 41.3 | 40.9 | 42.7 | top, top one-hand, guide |  |
| 18 | Trindlehaven Staff (13161) | 41.4 |  |  |  | 41.4 | 41.0 | 42.7 | top, top two-hand |  |
| 19 | Mind Carver (18396) | 40.4 |  |  |  | 40.4 | 39.9 | 41.8 | top, top one-hand, guide |  |
| 20 | Blade of Necromancy (22332) | 40.4 |  |  |  | 40.4 | 39.9 | 41.8 | top, top one-hand, guide |  |
| 21 | Dancing Sliver (15854) | 39.2 |  |  |  | 39.2 | 38.8 | 40.5 | top |  |
| 22 | Blade of Eternal Darkness (17780) | 34.8 | 4.4 |  |  | 39.1 | 38.7 | 40.4 | top one-hand |  |
| 23 | Arbiter's Blade (11784) | 40.3 |  |  |  | 40.3 | 39.6 | 35.3 | top one-hand, guide |  |
| 27 | Spire of the Stoneshaper (12532) | 37.4 |  |  |  | 37.4 | 37.0 | 38.5 | unvalued: unmodelled use |  |
| 79 | Ironwood Blade (279259) | 8.8 |  |  |  | 8.8 | 8.3 | 0.0 | guide |  |
| 106 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 108 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 112 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 113 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 116 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 117 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 122 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 150 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 195 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (25 of 569 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 16.3 |  |  |  | 16.3 | 16.1 | 16.8 | top, current | yes |
| 2 | Tome of the Ice Lord (19310) | 15.1 |  |  |  | 15.1 | 15.0 | 15.6 | top, guide |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 12.4 |  |  |  | 12.4 | 12.3 | 12.7 | top, unvalued: unmodelled use |  |
| 4 | Spirit of Aquementas (11904) | 11.8 |  |  |  | 11.8 | 11.6 | 12.2 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 11.4 |  |  |  | 11.4 | 11.2 | 11.6 | top, guide |  |
| 6 | High Councillor's Scepter of Frozen Wrath (15941, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 7 | Master's Rod of Frozen Wrath (15942, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 8 | Eternal Rod of Frozen Wrath (15989, suffix 1966) | 10.7 |  |  |  | 10.7 | 10.6 | 11.1 | top |  |
| 9 | Tome of the Lost (22253) | 10.7 |  |  |  | 10.7 | 10.6 | 11.0 | top, guide |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.0 | 10.5 | top |  |
| 14 | Drakestone of Frozen Wrath (10796, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 15 | Mystical Orb of Frozen Wrath (15938, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 16 | Councillor's Scepter of Frozen Wrath (15939, suffix 1965) | 9.8 |  |  |  | 9.8 | 9.7 | 10.1 | top |  |
| 17 | Duskwoven Branch of Frozen Wrath (15936, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 18 | Opulent Scepter of Frozen Wrath (15984, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 19 | Arachnidian Branch of Frozen Wrath (15985, suffix 1964) | 9.3 |  |  |  | 9.3 | 9.2 | 9.7 | top |  |
| 20 | Scepter of Interminable Focus (22329) | 9.5 |  |  |  | 9.5 | 9.1 | 5.0 | top |  |
| 21 | Abjurer's Crystal of Frozen Wrath (9944, suffix 1963) | 8.8 |  |  |  | 8.8 | 8.7 | 9.2 | top |  |
| 37 | Penelope's Rose (15805) | 4.9 |  |  |  | 4.9 | 4.8 | 5.0 | guide |  |
| 49 | Book of the Dead (13353) | 1.3 |  |  |  | 1.3 | 1.3 | 1.2 | unvalued: unmodelled use |  |
| 58 | Lapidis Tankard of Tidesippe (4696) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 68 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 7.9 |  |  |  | 7.9 | 7.8 | 8.1 | top |  |
| 2 | Wand of Biting Cold (19108) | 7.4 |  |  |  | 7.4 | 7.4 | 7.7 | top, guide |  |
| 3 | Bonecreeper Stylus (13938) | 6.6 |  |  |  | 6.6 | 6.5 | 6.8 | top, guide |  |
| 4 | Lunar Wand of Magic (15283, suffix 990144) | 6.2 |  |  |  | 6.2 | 6.1 | 6.4 | top |  |
| 5 | Ritssyn's Wand of Bad Mojo (22408) | 6.2 |  |  |  | 6.2 | 6.1 | 6.4 | top, current | yes |
| 6 | Sorrow's Reflection (278667) | 6.1 |  |  |  | 6.1 | 6.0 | 6.2 | top |  |
| 7 | Felflick's Fire Flicker (275837) | 5.8 |  |  |  | 5.8 | 5.7 | 6.0 | top, guide |  |
| 8 | Oblivion's Touch (18761) | 5.7 |  |  |  | 5.7 | 5.6 | 5.8 | top, guide |  |
| 9 | Glowstar Rod of Frozen Wrath (15281, suffix 1958) | 5.1 |  |  |  | 5.1 | 5.1 | 5.3 | top |  |
| 10 | Dragon Finger of Frozen Wrath (15282, suffix 1958) | 5.1 |  |  |  | 5.1 | 5.1 | 5.3 | top |  |
| 11 | Lethtendris's Wand (18301) | 5.0 |  |  |  | 5.0 | 5.0 | 5.2 | top |  |
| 12 | Greater Eternal Wand (249237) | 5.0 |  |  |  | 5.0 | 5.0 | 5.2 | top |  |
| 13 | Ivory Wand of Frozen Wrath (15279, suffix 1957) | 4.7 |  |  |  | 4.7 | 4.6 | 4.8 | top |  |
| 14 | Wizard's Hand of Frozen Wrath (15280, suffix 1957) | 4.7 |  |  |  | 4.7 | 4.6 | 4.8 | top |  |
| 15 | Lesser Eternal Wand (249232) | 4.5 |  |  |  | 4.5 | 4.4 | 4.6 | top |  |
| 16 | Satyr's Touch (287036) | 4.4 |  |  |  | 4.4 | 4.2 | 0.0 | top |  |
| 17 | Wand of Pale Light (278305) | 3.9 |  |  |  | 3.9 | 3.9 | 4.1 | top |  |
| 18 | Torch of Light (279246) | 3.4 |  |  |  | 3.4 | 3.3 | 3.5 | top, guide |  |
| 19 | Noxious Shooter (17745) | 2.8 |  |  |  | 2.8 | 2.8 | 2.9 | top |  |
| 20 | Sparklance Wand (280031) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | top |  |
| 21 | Serpentine Skuller (12605) | 2.5 |  |  |  | 2.5 | 2.5 | 2.6 | top |  |

