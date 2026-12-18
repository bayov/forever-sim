# Shortlist: mage_frost

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `e45821a9cba9b220f02e`, in 58s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 17.8% (above 16% spell hit).

Final set: spell hit 16.9% (above 16% spell hit).

Weights per point (the six largest):

- current: SpellHaste 6.6006, Crit 4.9774, SpellPenetration 1.3132, SpellPower 0.5958, SpellDamage 0.5958, FrostPower 0.4963
- below 16% spell hit: Hit 8.6612, SpellHaste 6.1717, Crit 4.2161, SpellPenetration 1.2540, SpellPower 0.5699, SpellDamage 0.5699
- above 16% spell hit: SpellHaste 6.6006, Crit 4.9774, SpellPenetration 1.3132, SpellPower 0.5958, SpellDamage 0.5958, FrostPower 0.4963

## head (30 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 24.4 |  |  | 5.8 | 30.3 | 27.8 | 30.3 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Crown of the Hollow Queen (278615) | 23.1 |  |  |  | 23.1 | 30.1 | 23.1 | top | yes |
| 3 | Spellweaver's Turban (22267) | 19.7 |  |  |  | 19.7 | 27.5 | 19.7 | top, current |  |
| 4 | Sorcerer's Crown (226935) | 24.0 |  |  | 2.3 | 26.3 | 23.8 | 26.3 | top, guide |  |
| 5 | Tempestwing Circlet (278280) | 22.3 |  |  |  | 22.3 | 19.4 | 22.3 | top |  |
| 6 | Netherwind Crown (16914) | 21.8 |  |  |  | 21.8 | 19.8 | 21.8 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 7 | Frost Runed Headdress (19105) | 21.4 |  |  |  | 21.4 | 20.1 | 21.4 | top |  |
| 8 | Eternal Crown of Frozen Wrath (14332, suffix 1979) | 20.3 |  |  |  | 20.3 | 19.5 | 20.3 | top |  |
| 9 | Circlet of Preserved Moments (278940) | 20.0 |  |  |  | 20.0 | 18.1 | 20.0 | top |  |
| 10 | High Councillor's Circlet of Frozen Wrath (10139, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 11 | Master's Hat of Frozen Wrath (10250, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 12 | Celestial Crown of Frozen Wrath (14312, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 13 | Resplendent Circlet of Frozen Wrath (14322, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 14 | Crimson Felt Hat (18727) | 18.9 |  |  |  | 18.9 | 17.7 | 18.9 | top, guide |  |
| 15 | Elegant Circlet of Frozen Wrath (10219, suffix 1976) | 18.4 |  |  |  | 18.4 | 17.6 | 18.4 | top |  |
| 16 | Bonecaster's Crown of Frozen Wrath (14307, suffix 1976) | 18.4 |  |  |  | 18.4 | 17.6 | 18.4 | top |  |
| 17 | Hood of Twisted Renewal (278247) | 18.2 |  |  |  | 18.2 | 15.5 | 18.2 | top |  |
| 18 | Councillor's Circlet of Frozen Wrath (10097, suffix 1975) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 19 | Mystical Headwrap of Frozen Wrath (10175, suffix 1975) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 20 | Arachnidian Circlet of Frozen Wrath (14293, suffix 1975) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 21 | Opulent Crown of Frozen Wrath (14281, suffix 1973) | 16.4 |  |  |  | 16.4 | 15.7 | 16.4 | top |  |
| 25 | Dreadmist Mask (16698) | 10.7 |  |  | 3.6 | 14.3 | 13.0 | 14.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cowl of Dark Ambition (280072) | 14.2 |  |  |  | 14.2 | 13.0 | 14.2 | guide |  |
| 28 | The Postmaster's Band (13390) | 11.5 |  |  | 1.8 | 13.3 | 11.9 | 13.3 | guide |  |
| 29 | Magister's Crown (16686) | 9.7 |  |  | 3.6 | 13.2 | 11.7 | 13.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Devout Crown (16693) | 6.7 |  |  | 3.6 | 10.2 | 9.0 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Mooncloth Circlet (14140) | 10.1 |  |  |  | 10.1 | 9.7 | 10.1 | guide |  |
| 45 | Ironweave Cowl (22302) | 8.1 |  |  |  | 8.1 | 7.2 | 8.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 64 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (31 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 16.7 |  |  |  | 16.7 | 25.3 | 16.7 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 17.9 |  |  |  | 17.9 | 16.5 | 17.9 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 6.2 |  |  |  | 6.2 | 14.3 | 6.2 | top, guide |  |
| 4 | Hunter's Trophy (278980) | 0.0 |  |  |  | 0.0 | 13.9 | 0.0 | top |  |
| 5 | Orb of the Darkmoon (19426) | 13.1 |  |  |  | 13.1 | 12.5 | 13.1 | top, guide |  |
| 6 | Onyxia Tooth Pendant (18404) | 5.0 |  |  |  | 5.0 | 12.9 | 5.0 | top |  |
| 7 | Star of Mystaria (12103) | 0.7 |  |  |  | 0.7 | 11.7 | 0.7 | top, guide |  |
| 8 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 11.3 | 0.0 | top |  |
| 9 | Skywarden Pendant (278298) | 2.5 |  |  |  | 2.5 | 10.8 | 2.5 | top |  |
| 10 | Whisperchain Amulet (278453) | 9.7 |  |  |  | 9.7 | 8.8 | 9.7 | top |  |
| 11 | Beads of Ogre Mojo (22149) | 9.0 |  |  |  | 9.0 | 8.1 | 9.0 | top, guide |  |
| 12 | Umbrinoth's Heart (278913) | 8.8 |  |  |  | 8.8 | 8.0 | 8.8 | top |  |
| 13 | Beads of Ogre Might (22150) | 0.0 |  |  |  | 0.0 | 8.7 | 0.0 | top |  |
| 14 | Pendant of Celerity (22340) | 0.0 |  |  |  | 0.0 | 8.7 | 0.0 | top |  |
| 15 | Sentimental Locket (276740) | 0.0 |  |  |  | 0.0 | 8.7 | 0.0 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 0.0 |  |  |  | 0.0 | 8.7 | 0.0 | top |  |
| 17 | Emberfury Talisman (12929) | 8.6 |  |  |  | 8.6 | 7.6 | 8.6 | top, guide |  |
| 18 | Lady Maye's Pendant (14558) | 8.5 |  |  |  | 8.5 | 7.4 | 8.5 | top, guide |  |
| 19 | Archlight Talisman (15856) | 8.2 |  |  |  | 8.2 | 7.5 | 8.2 | top |  |
| 20 | Illegible Dogtags (274384) | 8.2 |  |  |  | 8.2 | 7.7 | 8.2 | top |  |
| 21 | Demon Worshipper's Necklace (287035) | 7.9 |  |  |  | 7.9 | 7.1 | 7.9 | top |  |
| 22 | Museum Keeper's Chain (281636) | 7.6 |  |  |  | 7.6 | 6.9 | 7.6 | top |  |
| 23 | Locket of Forbidden Love (279498) | 7.5 |  |  |  | 7.5 | 6.3 | 7.5 | top |  |
| 24 | Frost's Whisper Pendant (281281) | 7.1 |  |  |  | 7.1 | 6.8 | 7.1 | top |  |
| 25 | Tempest Talisman (18317) | 6.8 |  |  |  | 6.8 | 5.7 | 6.8 | top |  |
| 26 | Animated Chain Necklace (18723) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top |  |
| 27 | Braided Seer Stones (282019) | 6.0 |  |  |  | 6.0 | 5.7 | 6.0 | top |  |
| 28 | Seed of Unreason (278271) | 5.9 |  |  |  | 5.9 | 4.8 | 5.9 | top |  |
| 29 | Jeweled Amulet of Cainwyn (1443) | 5.4 |  |  |  | 5.4 | 4.5 | 5.4 | top |  |
| 72 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | guide |  |

## shoulder (35 of 369 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 20.5 |  |  |  | 20.5 | 32.0 | 20.5 | top |  |
| 2 | Manaflare Mantle (280454) | 16.2 |  |  | 5.8 | 22.1 | 29.5 | 22.1 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 3 | Manaflare Mantle (273906) | 14.2 |  |  | 5.8 | 20.1 | 26.8 | 20.1 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 4 | Dreamless Sky Epaulets (278441) | 14.5 |  |  |  | 14.5 | 25.3 | 14.5 | top |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 22.6 |  |  |  | 22.6 | 20.5 | 22.6 | top, guide |  |
| 6 | Mantle of the Timbermaw (19050) | 16.5 |  |  |  | 16.5 | 14.7 | 16.5 | top, guide |  |
| 7 | Argent Shoulders (19059) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top, guide |  |
| 8 | Master's Mantle of Magic (10253, suffix 990447) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 9 | Eternal Spaulders of Magic (14335, suffix 990447) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 10 | High Councillor's Mantle of Frozen Wrath (10142, suffix 1971) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 11 | Resplendent Epaulets of Frozen Wrath (14325, suffix 1971) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 12 | Frozen Shoulderpads (278312) | 14.4 |  |  |  | 14.4 | 13.4 | 14.4 | top |  |
| 13 | Elegant Mantle of Frozen Wrath (10210, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 14 | Celestial Pauldrons of Frozen Wrath (14316, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 15 | Boreal Mantle (11782) | 14.2 |  |  |  | 14.2 | 13.3 | 14.2 | top, guide |  |
| 16 | Spritewing Mantle (278263) | 13.6 |  |  |  | 13.6 | 11.5 | 13.6 | top |  |
| 17 | Burial Shawl (18681) | 13.6 |  |  |  | 13.6 | 12.4 | 13.6 | top, guide |  |
| 18 | Sorcerer's Mantle (226936) | 10.8 |  |  | 2.3 | 13.1 | 11.5 | 13.1 | top, guide |  |
| 19 | Councillor's Shoulders of Frozen Wrath (10100, suffix 1968) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 20 | Mystical Mantle of Frozen Wrath (10172, suffix 1968) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 21 | Bonecaster's Spaulders of Frozen Wrath (14298, suffix 1968) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 23 | Dreadmist Mantle (16701) | 8.1 |  |  | 3.6 | 11.7 | 10.8 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Shroud of the Nathrezim (18720) | 10.8 |  |  |  | 10.8 | 9.2 | 10.8 | guide |  |
| 27 | Thuzadin Mantle (22412) | 10.8 |  |  |  | 10.8 | 9.7 | 10.8 | guide |  |
| 28 | Magister's Mantle (16689) | 7.1 |  |  | 3.6 | 10.6 | 9.5 | 10.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Highlander's Epaulets (20061) | 8.9 |  |  | 1.7 | 10.6 | 9.5 | 10.6 | set partner |  |
| 30 | Sunderseer Mantle (13185) | 10.5 |  |  |  | 10.5 | 9.4 | 10.5 | guide |  |
| 31 | Soulstealer Mantle (13374) | 2.3 |  |  |  | 2.3 | 10.0 | 2.3 | guide |  |
| 33 | Necropile Mantle (14633) | 6.5 |  |  | 3.4 | 9.9 | 9.2 | 9.9 | set partner |  |
| 35 | Rotgrip Mantle (17732) | 9.6 |  |  |  | 9.6 | 8.5 | 9.6 | guide |  |
| 37 | Runecloth Shoulders (13867) | 8.7 |  |  |  | 8.7 | 7.8 | 8.7 | guide |  |
| 38 | Elder Wizard's Mantle (13013) | 8.6 |  |  |  | 8.6 | 7.5 | 8.6 | guide |  |
| 40 | Devout Mantle (16695) | 4.6 |  |  | 3.6 | 8.1 | 7.1 | 8.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Ironweave Mantle (22305) | 6.5 |  |  |  | 6.5 | 5.8 | 6.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 57 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 16.1 |  |  |  | 16.1 | 24.1 | 16.1 | top | yes |
| 2 | Astral Veil (278539) | 12.4 |  |  |  | 12.4 | 21.0 | 12.4 | top, current |  |
| 3 | Arcanoweave Cloak (272411) | 10.4 |  |  |  | 10.4 | 18.3 | 10.4 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 14.4 |  |  |  | 14.4 | 13.0 | 14.4 | top |  |
| 5 | Cloak of Wild Majesty (280205) | 14.3 |  |  |  | 14.3 | 13.1 | 14.3 | top |  |
| 6 | Eskhandar's Pelt (18204) | 5.0 |  |  |  | 5.0 | 12.9 | 5.0 | top |  |
| 7 | Omenfur Pelt (278962) | 0.0 |  |  |  | 0.0 | 11.3 | 0.0 | top |  |
| 8 | Master's Cloak of Magic (10249, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 9 | Adventurer's Cape of Magic (10258, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 10 | Masterwork Cape of Magic (10267, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 11 | Supreme Cape of Magic (15437, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 12 | Archivist Cape of Frozen Wrath (13386, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 13 | High Councillor's Cloak of Frozen Wrath (10138, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 14 | Eternal Cloak of Frozen Wrath (14331, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 15 | Mighty Cloak of Frozen Wrath (10148, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 16 | Mercurial Cloak of Frozen Wrath (10159, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 17 | Elegant Cloak of Frozen Wrath (10212, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 18 | Nightshade Cloak of Frozen Wrath (10224, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 19 | Resplendent Cloak of Frozen Wrath (14321, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 20 | Magnificent Cloak of Frozen Wrath (15671, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 21 | Triumphant Cloak of Frozen Wrath (15681, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 27 | Bonecaster's Cape of Frozen Wrath (14300, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 32 | Hide of the Wild (18510) | 9.4 |  |  |  | 9.4 | 8.6 | 9.4 | guide |  |
| 33 | Spritecaster Cape (11623) | 9.0 |  |  |  | 9.0 | 8.3 | 9.0 | guide |  |
| 34 | Amplifying Cloak (18350) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | guide |  |
| 46 | Shroud of the Exile (15421) | 8.2 |  |  |  | 8.2 | 7.5 | 8.2 | guide |  |
| 48 | Frostweaver Cape (12968) | 7.8 |  |  |  | 7.8 | 7.0 | 7.8 | guide |  |

## chest (32 of 901 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 19.1 |  |  |  | 19.1 | 35.2 | 19.1 | top |  |
| 2 | Manaflare Robes (280450) | 19.7 |  |  | 5.8 | 25.5 | 33.8 | 25.5 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 3 | Robe of the Archmage (14152) | 30.1 | -0.0 |  |  | 30.1 | 27.8 | 30.1 | top, guide |  |
| 4 | Robes of Dark Summons (280057) | 12.5 |  |  |  | 12.5 | 27.6 | 12.5 | top, guide |  |
| 5 | Vest of Unshackled Beasts (278541) | 26.8 |  |  |  | 26.8 | 24.8 | 26.8 | top |  |
| 6 | Darlissa's Embrace (278964) | 25.8 |  |  |  | 25.8 | 24.6 | 25.8 | top |  |
| 7 | Alanna's Embrace (13314) | 22.3 |  |  |  | 22.3 | 20.6 | 22.3 | top, guide |  |
| 8 | Darkwater Robes (21527) | 21.1 |  |  |  | 21.1 | 19.6 | 21.1 | top |  |
| 9 | Robe of Winter Night (14136) | 21.1 |  |  |  | 21.1 | 19.7 | 21.1 | top, guide |  |
| 10 | Sorcerer's Robes (226932) | 18.7 |  |  | 2.3 | 21.0 | 19.2 | 21.0 | top, guide |  |
| 11 | High Councillor's Tunic of Frozen Wrath (10135, suffix 1979) | 20.3 |  |  |  | 20.3 | 19.5 | 20.3 | top |  |
| 12 | High Councillor's Robe of Frozen Wrath (10143, suffix 1979) | 20.3 |  |  |  | 20.3 | 19.5 | 20.3 | top |  |
| 13 | Master's Vest of Frozen Wrath (10246, suffix 1979) | 20.3 |  |  |  | 20.3 | 19.5 | 20.3 | top |  |
| 14 | Master's Robe of Frozen Wrath (10254, suffix 1979) | 20.3 |  |  |  | 20.3 | 19.5 | 20.3 | top |  |
| 15 | Eternal Chestguard of Frozen Wrath (14328, suffix 1979) | 20.3 |  |  |  | 20.3 | 19.5 | 20.3 | top |  |
| 16 | Eternal Wraps of Frozen Wrath (14336, suffix 1979) | 20.3 |  |  |  | 20.3 | 19.5 | 20.3 | top |  |
| 17 | Elegant Robes of Frozen Wrath (10215, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 18 | Elegant Tunic of Frozen Wrath (10218, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 19 | Celestial Tunic of Frozen Wrath (14308, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 20 | Celestial Silk Robes of Frozen Wrath (14317, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 21 | Resplendent Tunic of Frozen Wrath (14318, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 22 | Resplendent Robes of Frozen Wrath (14326, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 36 | Robe of Everlasting Night (18385) | 17.4 |  |  |  | 17.4 | 16.2 | 17.4 | guide |  |
| 45 | Freezing Lich Robes (14340) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | guide |  |
| 46 | Robes of the Royal Crown (11924) | 14.6 |  |  |  | 14.6 | 13.5 | 14.6 | guide |  |
| 47 | The Postmaster's Tunic (13388) | 12.8 |  |  | 1.8 | 14.6 | 13.3 | 14.6 | set partner |  |
| 48 | Magister's Robes (16688) | 10.1 |  |  | 3.6 | 13.6 | 12.1 | 13.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Necropile Robe (14626) | 10.2 |  |  | 3.4 | 13.5 | 12.6 | 13.5 | set partner |  |
| 61 | Devout Robe (16690) | 6.7 |  |  | 3.6 | 10.2 | 9.0 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Robe (16700) | 6.1 |  |  | 3.6 | 9.7 | 8.6 | 9.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Ironweave Robe (22301) | 5.5 |  |  |  | 5.5 | 4.7 | 5.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (31 of 339 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 8.9 |  |  |  | 8.9 | 17.2 | 8.9 | top |  |
| 2 | Dryad's Wrist Bindings (19595) | 13.9 |  |  |  | 13.9 | 13.0 | 13.9 | top, current | yes |
| 3 | Bracers of the Unmade King (280208) | 12.8 |  |  |  | 12.8 | 11.8 | 12.8 | top |  |
| 4 | Sorcerer's Bindings (226929) | 10.5 |  |  | 2.3 | 12.7 | 11.9 | 12.7 | top, guide |  |
| 5 | Dryad's Wrist Bindings (19596) | 12.5 |  |  |  | 12.5 | 11.8 | 12.5 | top |  |
| 6 | Manaflow Bracers (278928) | 11.4 |  |  |  | 11.4 | 10.5 | 11.4 | top |  |
| 7 | High Councillor's Bracers of Magic (10136, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 9 | Eternal Bindings of Magic (14330, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 10 | Elegant Bracers of Frozen Wrath (10213, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 11 | Flameweave Cuffs of Frozen Wrath (11766, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 12 | Tearfall Bracers of Frozen Wrath (13409, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 13 | Celestial Bindings of Frozen Wrath (14311, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 14 | Resplendent Bracelets of Frozen Wrath (14320, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 15 | Councillor's Cuffs of Frozen Wrath (10096, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 16 | Mystical Bracers of Frozen Wrath (10173, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 17 | Bonecaster's Bindings of Frozen Wrath (14301, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 18 | Black Court Bindings (279047) | 0.0 |  |  |  | 0.0 | 8.7 | 0.0 | top |  |
| 19 | Duskwoven Bracers of Frozen Wrath (10059, suffix 1962) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 20 | Arachnidian Bracelets of Frozen Wrath (14291, suffix 1962) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top |  |
| 21 | Shackles of Lost Sisters (278505) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 22 | Sublime Wristguards (18497) | 8.2 |  |  |  | 8.2 | 7.5 | 8.2 | guide |  |
| 23 | Necropile Cuffs (14629) | 4.7 |  |  | 3.4 | 8.1 | 7.5 | 8.1 | set partner |  |
| 24 | Dreadmist Bracers (16703) | 4.1 |  |  | 3.6 | 7.7 | 7.1 | 7.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Runecloth Cuffs (254123) | 7.6 |  |  |  | 7.6 | 6.9 | 7.6 | guide |  |
| 26 | Magister's Bindings (16683) | 4.0 |  |  | 3.6 | 7.6 | 6.9 | 7.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Netherfroth Cuffs (254063) | 7.2 |  |  |  | 7.2 | 6.6 | 7.2 | guide |  |
| 29 | Devout Bracers (16697) | 3.2 |  |  | 3.6 | 6.8 | 6.3 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Shallow Bindings (275390) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | guide |  |
| 32 | Manacle Cuffs (11962) | 5.7 |  |  |  | 5.7 | 4.9 | 5.7 | guide |  |
| 38 | Ironweave Bracers (22313) | 0.8 |  |  |  | 0.8 | 4.8 | 0.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (30 of 382 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Gloves (280451) | 10.6 |  |  | 5.8 | 16.4 | 24.9 | 16.4 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Gloves of Distant Self (278971) | 24.0 |  |  |  | 24.0 | 21.6 | 24.0 | top |  |
| 3 | Manaflare Gloves (273905) | 9.2 |  |  | 5.8 | 15.0 | 21.9 | 15.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 4 | Sorcerer's Gauntlets (226930) | 8.6 |  |  | 2.3 | 10.9 | 18.6 | 10.9 | top, guide |  |
| 5 | Sandworm Skin Gloves (20716) | 16.6 |  |  |  | 16.6 | 15.7 | 16.6 | top |  |
| 6 | Compound Gloves (287018) | 6.6 |  |  |  | 6.6 | 14.9 | 6.6 | top, guide |  |
| 7 | Master's Gloves of Magic (10251, suffix 990447) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 8 | Eternal Gloves of Magic (14333, suffix 990447) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 9 | Hands of Power (13253) | 14.6 |  |  |  | 14.6 | 13.7 | 14.6 | top, guide |  |
| 10 | High Councillor's Gloves of Frozen Wrath (10140, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 11 | Resplendent Gauntlets of Frozen Wrath (14323, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 12 | Elegant Gloves of Frozen Wrath (10214, suffix 1969) | 13.4 |  |  |  | 13.4 | 12.8 | 13.4 | top |  |
| 13 | Celestial Handwraps of Frozen Wrath (14314, suffix 1969) | 13.4 |  |  |  | 13.4 | 12.8 | 13.4 | top |  |
| 14 | Earth Warder's Gloves (21318) | 13.1 |  |  |  | 13.1 | 12.5 | 13.1 | top |  |
| 15 | Councillor's Gloves of Frozen Wrath (10099, suffix 1968) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 16 | Bonecaster's Gloves of Frozen Wrath (14302, suffix 1968) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 17 | Dreadmist Wraps (16705) | 0.9 |  |  | 3.6 | 4.5 | 12.8 | 4.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Gloves of Flourishing Grace (278407) | 12.4 |  |  |  | 12.4 | 10.8 | 12.4 | top |  |
| 19 | Mystical Gloves of Magic (10176, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 20 | Duskwoven Gloves of Frozen Wrath (10062, suffix 1966) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | top |  |
| 21 | Opulent Gloves of Frozen Wrath (14282, suffix 1966) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | top |  |
| 22 | Arachnidian Gloves of Frozen Wrath (14294, suffix 1966) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | top |  |
| 23 | Mirewoven Mitts (278413) | 1.2 |  |  |  | 1.2 | 11.1 | 1.2 | top |  |
| 24 | Frostweave Gloves (13870) | 11.0 |  |  |  | 11.0 | 10.3 | 11.0 | top |  |
| 27 | Frothing Gloves (254097) | 10.5 |  |  |  | 10.5 | 9.6 | 10.5 | guide |  |
| 28 | Shivery Handwraps (18693) | 9.7 |  |  |  | 9.7 | 8.8 | 9.7 | guide |  |
| 29 | Magister's Gloves (16684) | 5.6 |  |  | 3.6 | 9.2 | 8.4 | 9.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Runecloth Gloves (13863) | 8.1 |  |  |  | 8.1 | 7.4 | 8.1 | guide |  |
| 37 | Devout Gloves (16692) | 4.0 |  |  | 3.6 | 7.6 | 7.0 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Ironweave Gloves (22304) | 5.1 |  |  |  | 5.1 | 4.4 | 5.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (28 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 17.2 |  |  |  | 17.2 | 24.3 | 17.2 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 18.6 |  |  |  | 18.6 | 16.6 | 18.6 | top, guide |  |
| 3 | Cincture of Possession (278428) | 17.2 |  |  |  | 17.2 | 15.8 | 17.2 | top |  |
| 4 | Webwoven Sash (278659) | 9.4 |  |  |  | 9.4 | 17.1 | 9.4 | top |  |
| 5 | Ban'thok Sash (11662) | 8.2 |  |  |  | 8.2 | 16.1 | 8.2 | top, guide |  |
| 6 | Highlander's Cloth Girdle (20047) | 13.9 |  |  | 1.7 | 15.6 | 14.2 | 15.6 | top |  |
| 7 | High Councillor's Sash of Frozen Wrath (10144, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 8 | Master's Belt of Frozen Wrath (10255, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 9 | Eternal Cord of Frozen Wrath (14337, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 10 | Sorcerer's Belt (226934) | 11.9 |  |  | 2.3 | 14.2 | 13.2 | 14.2 | top, guide |  |
| 11 | Magician's Cord (272393) | 13.8 |  |  |  | 13.8 | 12.3 | 13.8 | top, guide |  |
| 12 | Belt of Restorative Gales (278272) | 13.5 |  |  |  | 13.5 | 12.3 | 13.5 | top |  |
| 13 | Elegant Belt of Frozen Wrath (10216, suffix 1969) | 13.4 |  |  |  | 13.4 | 12.8 | 13.4 | top |  |
| 14 | Resplendent Belt of Frozen Wrath (14327, suffix 1969) | 13.4 |  |  |  | 13.4 | 12.8 | 13.4 | top |  |
| 15 | Bonecaster's Belt of Frozen Wrath (14304, suffix 1968) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 16 | Celestial Belt of Frozen Wrath (14309, suffix 1968) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 17 | Councillor's Sash of Magic (10103, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 18 | Mystical Belt of Magic (10180, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 19 | Stormpike Cloth Girdle (19094) | 11.8 |  |  |  | 11.8 | 10.9 | 11.8 | top, guide |  |
| 20 | Dreadmist Belt (16702) | 8.1 |  |  | 3.6 | 11.7 | 10.8 | 11.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Opulent Belt of Frozen Wrath (14286, suffix 1966) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | top |  |
| 22 | Arachnidian Girdle of Frozen Wrath (14289, suffix 1966) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | top |  |
| 23 | Magister's Belt (16685) | 7.7 |  |  | 3.6 | 11.2 | 10.1 | 11.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Frothing Waistcord (254083) | 10.4 |  |  |  | 10.4 | 9.6 | 10.4 | guide |  |
| 30 | Oddly Magical Belt (18475) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | guide |  |
| 32 | Thuzadin Sash (18740) | 8.4 |  |  |  | 8.4 | 7.6 | 8.4 | guide |  |
| 34 | Devout Belt (16696) | 4.5 |  |  | 3.6 | 8.0 | 7.1 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Ironweave Belt (22306) | 5.1 |  |  |  | 5.1 | 4.4 | 5.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (31 of 421 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 18.3 |  |  |  | 18.3 | 30.5 | 18.3 | top |  |
| 2 | Dreadspun Legwraps (278934) | 18.5 |  |  |  | 18.5 | 29.8 | 18.5 | top |  |
| 3 | Manaflare Pants (280453) | 22.6 |  |  | 5.8 | 28.4 | 26.5 | 28.4 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 4 | Manaflare Pants (273904) | 20.5 |  |  | 5.8 | 26.3 | 24.6 | 26.3 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Moonscribe Trousers (278520) | 18.8 |  |  |  | 18.8 | 25.5 | 18.8 | top |  |
| 6 | Sorcerer's Leggings (226933) | 13.0 |  |  | 2.3 | 15.3 | 22.8 | 15.3 | top, guide |  |
| 7 | High Councillor's Pants of Frozen Wrath (10141, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 8 | Master's Leggings of Frozen Wrath (10252, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 9 | Eternal Sarong of Frozen Wrath (14334, suffix 1978) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 10 | Elegant Leggings of Frozen Wrath (10217, suffix 1977) | 19.4 |  |  |  | 19.4 | 18.5 | 19.4 | top |  |
| 11 | Skyshroud Leggings (13170) | 19.1 |  |  |  | 19.1 | 17.8 | 19.1 | top, guide |  |
| 12 | Sentinel's Silk Leggings (22752) | 18.7 |  |  |  | 18.7 | 17.1 | 18.7 | top, guide |  |
| 13 | Celestial Kilt of Frozen Wrath (14315, suffix 1976) | 18.4 |  |  |  | 18.4 | 17.6 | 18.4 | top |  |
| 14 | Resplendent Sarong of Frozen Wrath (14324, suffix 1976) | 18.4 |  |  |  | 18.4 | 17.6 | 18.4 | top |  |
| 15 | Councillor's Pants of Frozen Wrath (10101, suffix 1975) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 16 | Bonecaster's Sarong of Frozen Wrath (14305, suffix 1975) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 17 | Mystical Leggings of Frozen Wrath (10177, suffix 1974) | 16.9 |  |  |  | 16.9 | 16.1 | 16.9 | top |  |
| 18 | Arachnidian Legguards of Frozen Wrath (14295, suffix 1974) | 16.9 |  |  |  | 16.9 | 16.1 | 16.9 | top |  |
| 19 | Duskwoven Pants of Frozen Wrath (10064, suffix 1973) | 16.4 |  |  |  | 16.4 | 15.7 | 16.4 | top |  |
| 20 | Opulent Leggings of Frozen Wrath (14283, suffix 1973) | 16.4 |  |  |  | 16.4 | 15.7 | 16.4 | top |  |
| 21 | Magister's Leggings (16687) | 5.7 |  |  | 3.6 | 9.3 | 16.3 | 9.3 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Legwraps of Gathering Flame (278970) | 15.7 |  |  |  | 15.7 | 13.8 | 15.7 | top |  |
| 29 | Leggings of Curation (280025) | 13.1 |  |  |  | 13.1 | 12.5 | 13.1 | guide |  |
| 30 | Spiritshroud Leggings (12965) | 13.0 |  |  |  | 13.0 | 11.8 | 13.0 | guide |  |
| 33 | Dreadmist Leggings (16699) | 8.6 |  |  | 3.6 | 12.2 | 11.3 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | The Postmaster's Trousers (13389) | 9.8 |  |  | 1.8 | 11.6 | 10.4 | 11.6 | set partner |  |
| 38 | Necropile Leggings (14632) | 6.6 |  |  | 3.4 | 10.0 | 9.0 | 10.0 | set partner |  |
| 39 | Devout Skirt (16694) | 6.3 |  |  | 3.6 | 9.9 | 9.1 | 9.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Incanter's Pantaloons (270127) | 9.7 |  |  |  | 9.7 | 8.8 | 9.7 | guide |  |
| 42 | Ironweave Pants (22303) | 1.6 |  |  |  | 1.6 | 9.6 | 1.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 47 | Runecloth Pants (13865) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | guide |  |

## feet (32 of 389 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 18.0 |  |  | 5.8 | 23.8 | 22.6 | 23.8 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Manaflare Boots (273907) | 16.0 |  |  | 5.8 | 21.8 | 20.7 | 21.8 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sorcerer's Sandals (226931) | 14.2 |  |  | 2.3 | 16.5 | 15.2 | 16.5 | top, guide |  |
| 4 | Master's Boots of Magic (10247, suffix 990447) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 5 | High Councillor's Boots of Frozen Wrath (10137, suffix 1971) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 6 | Eternal Boots of Frozen Wrath (14329, suffix 1971) | 14.9 |  |  |  | 14.9 | 14.2 | 14.9 | top |  |
| 7 | Footpads of Final Judgment (278976) | 14.5 |  |  |  | 14.5 | 13.1 | 14.5 | top |  |
| 8 | Elegant Boots of Frozen Wrath (10211, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 9 | Celestial Slippers of Frozen Wrath (14310, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 10 | Resplendent Boots of Frozen Wrath (14319, suffix 1970) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 11 | Omnicast Boots (11822) | 13.2 |  |  |  | 13.2 | 12.1 | 13.2 | top, guide |  |
| 12 | Venomspew Footpads (275606) | 13.1 |  |  |  | 13.1 | 12.5 | 13.1 | top |  |
| 13 | Councillor's Boots of Frozen Wrath (10095, suffix 1968) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 14 | Riptide Shoes (18307) | 12.8 |  |  |  | 12.8 | 11.9 | 12.8 | top, guide |  |
| 15 | Footwraps of the Fallen Watch (278254) | 12.8 |  |  |  | 12.8 | 11.7 | 12.8 | top |  |
| 16 | Shriekstep Slippers (278463) | 2.0 |  |  |  | 2.0 | 12.4 | 2.0 | top |  |
| 17 | Dragonrider Boots (18102) | 12.4 |  |  |  | 12.4 | 11.2 | 12.4 | top, guide |  |
| 18 | Necropile Boots (14631) | 8.8 |  |  | 3.4 | 12.1 | 11.4 | 12.1 | top |  |
| 19 | Footwraps of Serenity (278455) | 12.1 |  |  |  | 12.1 | 10.6 | 12.1 | top |  |
| 20 | Kayser's Boots of Precision (22231) | 4.3 |  |  |  | 4.3 | 12.1 | 4.3 | top, guide |  |
| 21 | Mystical Boots of Magic (10179, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 22 | Bonecaster's Boots of Magic (14299, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 26 | Frothing Sandals (254109) | 10.9 |  |  |  | 10.9 | 10.0 | 10.9 | guide |  |
| 27 | Magister's Boots (16682) | 6.8 |  |  | 3.6 | 10.4 | 9.6 | 10.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Rime-encrusted Boots (279268) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | guide |  |
| 30 | Dreadmist Sandals (16704) | 6.1 |  |  | 3.6 | 9.7 | 9.1 | 9.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Highlander's Cloth Boots (20054) | 8.0 |  |  | 1.7 | 9.6 | 9.0 | 9.6 | set partner |  |
| 32 | Ghostweave Boots (254129) | 9.5 |  |  |  | 9.5 | 9.1 | 9.5 | guide |  |
| 33 | Ironweave Boots (22311) | 1.1 |  |  |  | 1.1 | 9.3 | 1.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 35 | The Postmaster's Treads (13391) | 6.9 |  |  | 1.8 | 8.7 | 7.8 | 8.7 | set partner |  |
| 40 | Devout Sandals (16691) | 3.4 |  |  | 3.6 | 7.0 | 6.5 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Stormcloth Boots (10039) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | unvalued: set not in the sim |  |

## finger (30 of 633 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 14.4 |  |  |  | 14.4 | 23.8 | 14.4 | top | yes |
| 2 | Band of the Bound Wyrm (278395) | 8.9 |  |  |  | 8.9 | 19.8 | 8.9 | top, current | yes |
| 3 | Rune Band of Wizardry (22339) | 7.7 |  |  |  | 7.7 | 16.1 | 7.7 | top, current |  |
| 4 | Warden's Signet of Brilliance (275982) | 15.1 |  |  |  | 15.1 | 13.9 | 15.1 | top, guide |  |
| 5 | Channeler's Ring (272406) | 6.8 |  |  |  | 6.8 | 14.7 | 6.8 | top, guide |  |
| 6 | Songstone of Ironforge (12543) | 14.1 |  |  |  | 14.1 | 13.2 | 14.1 | top, guide |  |
| 7 | Watcher's Signet of Brilliance (275977) | 13.9 |  |  |  | 13.9 | 12.8 | 13.9 | top |  |
| 8 | Band of Fallen Ambition (280212) | 0.0 |  |  |  | 0.0 | 13.9 | 0.0 | top |  |
| 9 | Gloomrunner's Ring (278426) | 0.0 |  |  |  | 0.0 | 13.0 | 0.0 | top |  |
| 10 | Don Julio's Band (19325) | 5.0 |  |  |  | 5.0 | 12.9 | 5.0 | top |  |
| 11 | Ring of Violet Diamonds (278921) | 12.4 |  |  |  | 12.4 | 11.4 | 12.4 | top |  |
| 12 | Don Rodrigo's Band (21563) | 11.5 |  |  |  | 11.5 | 10.5 | 11.5 | top |  |
| 13 | Don Mauricio's Band of Domination (22433) | 11.5 |  |  |  | 11.5 | 10.5 | 11.5 | top, guide |  |
| 14 | Maiden's Circle (13001) | 11.5 |  |  |  | 11.5 | 10.7 | 11.5 | top, guide |  |
| 15 | Ring of Last Light (278311) | 5.0 |  |  |  | 5.0 | 11.1 | 5.0 | top |  |
| 16 | Tracker's Signet of Brilliance (275973) | 10.9 |  |  |  | 10.9 | 9.9 | 10.9 | top |  |
| 17 | Dragonslayer's Signet (18403) | 10.3 |  |  |  | 10.3 | 8.9 | 10.3 | top |  |
| 18 | Jereman's Bauble (275738) | 10.1 |  |  |  | 10.1 | 9.2 | 10.1 | top, guide |  |
| 19 | Band of the Damned (276073) | 10.1 |  |  |  | 10.1 | 9.2 | 10.1 | top, guide |  |
| 20 | The Postmaster's Seal (13392) | 8.1 |  |  | 1.8 | 9.8 | 9.4 | 9.8 | top, guide |  |
| 21 | Initiate's Signet of Brilliance (275969) | 9.7 |  |  |  | 9.7 | 8.8 | 9.7 | top |  |
| 22 | Venomvessel Ring (280015) | 0.0 |  |  |  | 0.0 | 9.5 | 0.0 | top |  |
| 23 | Ring of Demonic Guile (18314) | 1.0 |  |  |  | 1.0 | 9.3 | 1.0 | top, guide |  |
| 24 | Nighthunt Signet (278547) | 9.2 |  |  |  | 9.2 | 8.5 | 9.2 | top |  |
| 25 | Astraea's Promise (278498) | 8.9 |  |  |  | 8.9 | 8.1 | 8.9 | top |  |
| 26 | Ring of Feral Hunger (279512) | 8.8 |  |  |  | 8.8 | 8.0 | 8.8 | top |  |
| 27 | Darkened Apotheosis Signet (280213) | 8.7 |  |  |  | 8.7 | 8.0 | 8.7 | top |  |
| 35 | Lorekeeper's Ring (19522) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | top |  |
| 46 | Seal of Rivendare (13345) | 6.5 |  |  |  | 6.5 | 5.6 | 6.5 | guide |  |
| 124 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 15.8 |  |  | 15.8 | 15.8 | 15.8 | top, current | yes |
| 2 | Infernal Lasso (219345) | 4.8 | 9.0 |  |  | 13.8 | 13.6 | 13.8 | top, guide |  |
| 3 | Prism of Duality (278304) | 0.0 | 2.7 |  |  | 2.7 | 13.1 | 2.7 | top |  |
| 4 | Weakness Analyzer (272438) | 10.7 | 1.1 |  |  | 11.8 | 11.4 | 11.8 | top, current | yes |
| 5 | Blackhand's Breadth (13965) | 5.0 | 5.3 |  |  | 10.3 | 9.5 | 10.3 | top |  |
| 6 | Inverted Stopwatch (278975) | 9.9 |  |  |  | 9.9 | 9.3 | 9.9 | top |  |
| 7 | Briarwood Reed (12930) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top, guide |  |
| 8 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 8.7 | 0.0 | top, guide |  |
| 9 | Barov Peasant Caller (14023) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | top, guide |  |
| 11 | Cleansed Vilebranch Icon (270276) | 7.3 |  |  |  | 7.3 | 6.7 | 7.3 | top, guide |  |
| 12 | Everlook Delivery Bot (274760) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 13 | Zarla's Snack Pouch (276744) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top, guide |  |
| 14 | Cleansed Vilebranch Medallion (270275) | 0.0 |  |  |  | 0.0 | 6.1 | 0.0 | top, guide |  |
| 15 | Everlook Pathcarver (274759) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 16 | Smokey's Lighter (13171) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 17 | Eye of the Beast (13968) | 5.0 | -0.4 |  |  | 4.6 | 3.8 | 4.6 | top, guide |  |
| 18 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 4.3 | 0.0 | top, unvalued: unmodelled use |  |
| 19 | Bolt's Charged Eyeball (280032) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 20 | Serenity Field (272439) | 4.2 | -0.0 |  |  | 4.2 | 4.0 | 4.2 | top |  |
| 21 | Uther's Strength (11302) | 3.6 |  |  |  | 3.6 | 3.4 | 3.6 | top |  |
| 22 | Second Wind (11819) | 3.0 | -0.0 |  |  | 3.0 | 2.8 | 3.0 | top |  |
| 23 | Royal Seal of Eldre'Thalas (18468) | 2.1 |  |  |  | 2.1 | 2.0 | 2.1 | top, guide |  |
| 27 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 30 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | -0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 96 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 100 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (35 of 629 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Parallax (278671) | 74.2 |  |  |  | 74.2 | 69.7 | 74.2 | top, top two-hand | yes |
| 2 | Soulrip Staff (278229) | 70.3 | 0.6 |  |  | 70.9 | 66.1 | 70.9 | top, top two-hand |  |
| 3 | Ironbark Staff (20069) | 63.9 |  |  |  | 63.9 | 59.5 | 63.9 | top, top two-hand |  |
| 4 | Eventide Blade (278221) | 63.4 |  |  |  | 63.4 | 60.1 | 63.4 | top, top one-hand |  |
| 5 | Elemental Mage Staff (944) | 62.8 |  |  |  | 62.8 | 59.1 | 62.8 | top, top two-hand, guide |  |
| 6 | Astralthorn Dagger (278454) | 62.3 |  |  |  | 62.3 | 59.6 | 62.3 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 54.3 |  |  |  | 54.3 | 60.4 | 54.3 | top, top one-hand, current |  |
| 8 | Sageclaw (20070) | 57.4 |  |  |  | 57.4 | 54.4 | 57.4 | top, top one-hand, guide |  |
| 9 | Headmaster's Charge (13937) | 53.6 | 1.6 |  |  | 55.2 | 52.9 | 55.2 | top, top two-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 52.8 |  |  |  | 52.8 | 49.7 | 52.8 | top, top two-hand, guide |  |
| 11 | Staff of Sorrow (280082) | 40.9 |  |  |  | 40.9 | 51.5 | 40.9 | top, top two-hand |  |
| 12 | Wit's Edge (276632) | 51.1 |  |  |  | 51.1 | 48.7 | 51.1 | top, top one-hand, guide |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 45.1 |  |  |  | 45.1 | 51.0 | 45.1 | top, top two-hand, guide |  |
| 14 | Rod of the Ogre Magi (18534) | 50.0 |  |  |  | 50.0 | 46.5 | 50.0 | top, top two-hand, guide |  |
| 15 | Stoneflower Staff (18353) | 49.2 |  |  |  | 49.2 | 45.6 | 49.2 | top, top two-hand |  |
| 16 | Witchblade (13964) | 49.0 |  |  |  | 49.0 | 46.5 | 49.0 | top, top one-hand, guide |  |
| 17 | Gallowsbough (278664) | 47.1 |  |  |  | 47.1 | 43.1 | 47.1 | top, top two-hand |  |
| 18 | Crackling Staff (19102) | 46.7 |  |  |  | 46.7 | 43.7 | 46.7 | top, top two-hand |  |
| 19 | Grove Subjugator's Blade (287034) | 45.5 |  |  |  | 45.5 | 43.0 | 45.5 | top, top one-hand, guide |  |
| 20 | Trindlehaven Staff (13161) | 44.3 |  |  |  | 44.3 | 41.4 | 44.3 | top |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 44.0 |  |  |  | 44.0 | 41.7 | 44.0 | top, top one-hand, guide |  |
| 22 | Mind Carver (18396) | 42.9 |  |  |  | 42.9 | 41.0 | 42.9 | top one-hand, guide |  |
| 23 | Blade of Necromancy (22332) | 42.9 |  |  |  | 42.9 | 41.0 | 42.9 | top one-hand, guide |  |
| 29 | Arbiter's Blade (11784) | 36.3 |  |  |  | 36.3 | 40.6 | 36.3 | guide |  |
| 30 | Spire of the Stoneshaper (12532) | 39.9 |  |  |  | 39.9 | 37.5 | 39.9 | unvalued: unmodelled use |  |
| 81 | Ironwood Blade (279259) | 0.0 |  |  |  | 0.0 | 8.7 | 0.0 | guide |  |
| 110 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 112 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 116 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 117 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 120 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 126 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 154 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 170 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 570 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 17.3 |  |  |  | 17.3 | 16.5 | 17.3 | top, current |  |
| 2 | Tome of the Ice Lord (19310) | 16.2 |  |  |  | 16.2 | 15.2 | 16.2 | top, guide |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 14.0 |  |  |  | 14.0 | 12.8 | 14.0 | top, unvalued: unmodelled use |  |
| 4 | Spirit of Aquementas (11904) | 12.5 |  |  |  | 12.5 | 12.0 | 12.5 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 12.4 |  |  |  | 12.4 | 11.2 | 12.4 | top, guide |  |
| 6 | Tome of the Lost (22253) | 11.5 |  |  |  | 11.5 | 10.7 | 11.5 | top, guide |  |
| 7 | High Councillor's Scepter of Frozen Wrath (15941, suffix 1966) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | top |  |
| 8 | Master's Rod of Frozen Wrath (15942, suffix 1966) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | top |  |
| 9 | Eternal Rod of Frozen Wrath (15989, suffix 1966) | 11.4 |  |  |  | 11.4 | 10.9 | 11.4 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top |  |
| 14 | Drakestone of Frozen Wrath (10796, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 15 | Mystical Orb of Frozen Wrath (15938, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 16 | Councillor's Scepter of Frozen Wrath (15939, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.0 | 10.4 | top |  |
| 17 | Duskwoven Branch of Frozen Wrath (15936, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 18 | Opulent Scepter of Frozen Wrath (15984, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 19 | Arachnidian Branch of Frozen Wrath (15985, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.5 | 9.9 | top |  |
| 20 | Abjurer's Crystal of Frozen Wrath (9944, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 22 | Scepter of Interminable Focus (22329) | 5.8 |  |  |  | 5.8 | 9.0 | 5.8 | top |  |
| 37 | Penelope's Rose (15805) | 5.3 |  |  |  | 5.3 | 4.7 | 5.3 | guide |  |
| 45 | Testament of Hope (13315) | 3.6 |  |  |  | 3.6 | 3.4 | 3.6 | unvalued: unmodelled use |  |
| 50 | Book of the Dead (13353) | 1.6 |  |  |  | 1.6 | 0.9 | 1.6 | unvalued: unmodelled use |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 0.5 |  |  |  | 0.5 | 0.3 | 0.5 | unvalued: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 9.1 |  |  |  | 9.1 | 8.4 | 9.1 | top |  |
| 2 | Wand of Biting Cold (19108) | 7.9 |  |  |  | 7.9 | 7.6 | 7.9 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 7.3 |  |  |  | 7.3 | 6.7 | 7.3 | top |  |
| 4 | Bonecreeper Stylus (13938) | 7.1 |  |  |  | 7.1 | 6.6 | 7.1 | top, guide |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top, current | yes |
| 7 | Oblivion's Touch (18761) | 6.1 |  |  |  | 6.1 | 5.6 | 6.1 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 6.1 |  |  |  | 6.1 | 5.8 | 6.1 | top, guide |  |
| 9 | Glowstar Rod of Frozen Wrath (15281, suffix 1958) | 5.5 |  |  |  | 5.5 | 5.2 | 5.5 | top |  |
| 10 | Dragon Finger of Frozen Wrath (15282, suffix 1958) | 5.5 |  |  |  | 5.5 | 5.2 | 5.5 | top |  |
| 11 | Lethtendris's Wand (18301) | 5.4 |  |  |  | 5.4 | 5.1 | 5.4 | top |  |
| 12 | Greater Eternal Wand (249237) | 5.4 |  |  |  | 5.4 | 5.1 | 5.4 | top |  |
| 13 | Ivory Wand of Frozen Wrath (15279, suffix 1957) | 5.0 |  |  |  | 5.0 | 4.7 | 5.0 | top |  |
| 14 | Wizard's Hand of Frozen Wrath (15280, suffix 1957) | 5.0 |  |  |  | 5.0 | 4.7 | 5.0 | top |  |
| 15 | Lesser Eternal Wand (249232) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 16 | Wand of Pale Light (278305) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 17 | Satyr's Touch (287036) | 0.0 |  |  |  | 0.0 | 4.3 | 0.0 | top |  |
| 18 | Torch of Light (279246) | 3.6 |  |  |  | 3.6 | 3.4 | 3.6 | top, guide |  |
| 19 | Sparklance Wand (280031) | 3.2 |  |  |  | 3.2 | 2.8 | 3.2 | top |  |
| 20 | Noxious Shooter (17745) | 3.0 |  |  |  | 3.0 | 2.8 | 3.0 | top |  |
| 21 | Tidesong Wand (276735) | 2.9 |  |  |  | 2.9 | 2.4 | 2.9 | top |  |

