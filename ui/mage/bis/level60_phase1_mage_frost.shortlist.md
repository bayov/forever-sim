# Shortlist: mage_frost

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `6c083e4b4762a7e9b194`, in 18s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 12.5% (below 17% spell hit).

Final set: spell hit 13.7% (below 17% spell hit).

Weights per point (the six largest):

- current: SpellHaste 7.3394, Crit 4.8721, Hit 1.3369, SpellPenetration 1.2906, SpellPower 0.6363, SpellDamage 0.6363
- below 17% spell hit: SpellHaste 7.2964, Crit 4.8893, Hit 1.5095, SpellPenetration 1.2930, SpellPower 0.6378, SpellDamage 0.6378
- above 17% spell hit: SpellHaste 7.4788, Crit 4.9797, SpellPenetration 1.3035, SpellPower 0.6411, SpellDamage 0.6411, FrostPower 0.5352

## head (29 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 25.2 |  |  | 6.2 | 31.4 | 31.3 | 31.8 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Sorcerer's Crown (226935) | 24.5 |  |  | 2.4 | 27.0 | 26.8 | 27.4 | top, guide |  |
| 3 | Crown of the Hollow Queen (278615) | 25.4 |  |  |  | 25.4 | 25.5 | 24.3 | top |  |
| 4 | Netherwind Crown (16914) | 22.9 |  |  |  | 22.9 | 22.7 | 23.2 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 5 | Tempestwing Circlet (278280) | 22.8 |  |  |  | 22.8 | 22.6 | 23.2 | top |  |
| 6 | Frost Runed Headdress (19105) | 22.9 |  |  |  | 22.9 | 22.8 | 23.0 | top |  |
| 7 | Spellweaver's Turban (22267) | 22.3 |  |  |  | 22.3 | 22.6 | 21.2 | top, guide |  |
| 8 | Eternal Crown of Frozen Wrath (14332, suffix 1979) | 21.9 |  |  |  | 21.9 | 21.9 | 21.9 | top |  |
| 9 | High Councillor's Circlet of Frozen Wrath (10139, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 10 | Master's Hat of Frozen Wrath (10250, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 11 | Celestial Crown of Frozen Wrath (14312, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 12 | Resplendent Circlet of Frozen Wrath (14322, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 13 | Circlet of Preserved Moments (278940) | 21.0 |  |  |  | 21.0 | 20.8 | 21.3 | top |  |
| 14 | Crimson Felt Hat (18727) | 20.1 |  |  |  | 20.1 | 20.0 | 20.3 | top, guide |  |
| 15 | Elegant Circlet of Frozen Wrath (10219, suffix 1976) | 19.8 |  |  |  | 19.8 | 19.8 | 19.8 | top |  |
| 16 | Bonecaster's Crown of Frozen Wrath (14307, suffix 1976) | 19.8 |  |  |  | 19.8 | 19.8 | 19.8 | top |  |
| 17 | Councillor's Circlet of Frozen Wrath (10097, suffix 1975) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | top |  |
| 18 | Mystical Headwrap of Frozen Wrath (10175, suffix 1975) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | top |  |
| 19 | Arachnidian Circlet of Frozen Wrath (14293, suffix 1975) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | top |  |
| 20 | Hood of Twisted Renewal (278247) | 18.2 |  |  |  | 18.2 | 18.1 | 18.6 | top |  |
| 23 | The Postmaster's Band (13390) | 12.0 |  |  | 4.9 | 16.9 | 16.7 | 17.1 | guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 26 | Dreadmist Mask (16698) | 11.1 |  |  | 3.8 | 15.0 | 14.8 | 15.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Cowl of Dark Ambition (280072) | 14.9 |  |  |  | 14.9 | 14.8 | 15.1 | guide |  |
| 29 | Magister's Crown (16686) | 9.9 |  |  | 3.8 | 13.7 | 13.5 | 13.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Ironweave Cowl (22302) | 8.5 |  |  | 4.2 | 12.7 | 12.6 | 12.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Mooncloth Circlet (14140) | 10.8 |  |  |  | 10.8 | 10.8 | 10.9 | guide |  |
| 40 | Devout Crown (16693) | 6.8 |  |  | 3.8 | 10.6 | 10.4 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (26 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 19.2 |  |  |  | 19.2 | 19.4 | 17.9 | top, current |  |
| 2 | Shockseed Amulet (278546) | 18.3 |  |  |  | 18.3 | 18.3 | 18.5 | top |  |
| 3 | Orb of the Darkmoon (19426) | 14.0 |  |  |  | 14.0 | 14.0 | 14.1 | top, guide |  |
| 4 | Whisperchain Amulet (278453) | 10.0 |  |  |  | 10.0 | 10.0 | 10.1 | top |  |
| 5 | Beads of Ogre Mojo (22149) | 9.4 |  |  |  | 9.4 | 9.4 | 9.6 | top, guide |  |
| 6 | Umbrinoth's Heart (278913) | 9.2 |  |  |  | 9.2 | 9.2 | 9.4 | top |  |
| 7 | Lady Maye's Pendant (14558) | 8.8 |  |  |  | 8.8 | 8.7 | 9.0 | top, guide |  |
| 8 | Emberfury Talisman (12929) | 8.7 |  |  |  | 8.7 | 8.7 | 8.8 | top, guide |  |
| 9 | Illegible Dogtags (274384) | 8.7 |  |  |  | 8.7 | 8.7 | 8.7 | top |  |
| 10 | Archlight Talisman (15856) | 8.6 |  |  |  | 8.6 | 8.6 | 8.7 | top |  |
| 11 | Demon Worshipper's Necklace (287035) | 8.3 |  |  |  | 8.3 | 8.2 | 8.4 | top, conditional |  |
| 12 | Museum Keeper's Chain (281636) | 8.0 |  |  |  | 8.0 | 7.9 | 8.1 | top |  |
| 13 | Nacreous Shell Necklace (22403) | 7.8 |  |  |  | 7.8 | 8.0 | 6.6 | top, guide |  |
| 14 | Frost's Whisper Pendant (281281) | 7.6 |  |  |  | 7.6 | 7.7 | 7.7 | top |  |
| 15 | Locket of Forbidden Love (279498) | 7.3 |  |  |  | 7.3 | 7.3 | 7.5 | top |  |
| 16 | Animated Chain Necklace (18723) | 7.0 |  |  |  | 7.0 | 7.0 | 7.1 | top |  |
| 17 | Tempest Talisman (18317) | 6.7 |  |  |  | 6.7 | 6.7 | 6.9 | top |  |
| 18 | Braided Seer Stones (282019) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 19 | Onyxia Tooth Pendant (18404) | 6.2 |  |  |  | 6.2 | 6.4 | 5.0 | top |  |
| 20 | Seed of Unreason (278271) | 5.7 |  |  |  | 5.7 | 5.7 | 5.9 | top |  |
| 21 | Feardred's Cleansed Amulet (259892) | 5.7 |  |  |  | 5.7 | 5.7 | 5.8 | top |  |
| 49 | Star of Mystaria (12103) | 2.4 |  |  |  | 2.4 | 2.6 | 0.7 | guide |  |
| 52 | Hunter's Trophy (278980) | 2.1 |  |  |  | 2.1 | 2.4 | 0.0 | conditional |  |
| 95 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 105 | Lei of Lilies (1315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 106 | Lady Alizabeth's Pendant (13002) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | guide |  |

## shoulder (35 of 370 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 18.0 |  |  | 6.2 | 24.3 | 24.4 | 23.1 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Rugged Mantle of the Timbermaw (227808) | 23.5 |  |  |  | 23.5 | 23.5 | 23.8 | top, guide |  |
| 3 | Deepburn Mantle (278946) | 23.4 |  |  |  | 23.4 | 23.7 | 21.6 | top |  |
| 4 | Manaflare Mantle (273906) | 15.8 |  |  | 6.2 | 22.0 | 22.1 | 21.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Dreamless Sky Epaulets (278441) | 17.1 |  |  |  | 17.1 | 17.2 | 15.4 | top |  |
| 6 | Mantle of the Timbermaw (19050) | 17.0 |  |  |  | 17.0 | 16.9 | 17.2 | top, guide |  |
| 7 | Frozen Shoulderpads (278312) | 16.6 |  |  |  | 16.6 | 16.4 | 16.7 | top |  |
| 8 | High Councillor's Mantle of Frozen Wrath (10142, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 9 | Master's Mantle of Frozen Wrath (10253, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 10 | Resplendent Epaulets of Frozen Wrath (14325, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 11 | Eternal Spaulders of Frozen Wrath (14335, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 12 | Argent Shoulders (19059) | 15.9 |  |  |  | 15.9 | 15.9 | 16.0 | top, guide |  |
| 13 | Elegant Mantle of Frozen Wrath (10210, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 14 | Celestial Pauldrons of Frozen Wrath (14316, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 15 | Boreal Mantle (11782) | 15.2 |  |  |  | 15.2 | 15.2 | 15.3 | top, guide |  |
| 16 | Burial Shawl (18681) | 14.3 |  |  |  | 14.3 | 14.2 | 14.5 | top, guide |  |
| 17 | Spritewing Mantle (278263) | 13.8 |  |  |  | 13.8 | 13.6 | 14.1 | top |  |
| 18 | Councillor's Shoulders of Frozen Wrath (10100, suffix 1968) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 19 | Mystical Mantle of Frozen Wrath (10172, suffix 1968) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 20 | Bonecaster's Spaulders of Frozen Wrath (14298, suffix 1968) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 21 | Sorcerer's Mantle (226936) | 10.9 |  |  | 2.4 | 13.3 | 13.2 | 13.5 | guide |  |
| 23 | Dreadmist Mantle (16701) | 8.5 |  |  | 3.8 | 12.3 | 12.2 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Thuzadin Mantle (22412) | 11.3 |  |  |  | 11.3 | 11.2 | 11.5 | guide |  |
| 28 | Magister's Mantle (16689) | 7.2 |  |  | 3.8 | 11.0 | 10.9 | 11.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Ironweave Mantle (22305) | 6.8 |  |  | 4.2 | 11.0 | 11.0 | 11.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Highlander's Epaulets (20061) | 9.3 |  |  | 1.7 | 11.0 | 10.9 | 11.1 | set partner |  |
| 31 | Shroud of the Nathrezim (18720) | 10.9 |  |  |  | 10.9 | 10.8 | 11.1 | guide |  |
| 32 | Sunderseer Mantle (13185) | 10.6 |  |  |  | 10.6 | 10.5 | 10.8 | guide |  |
| 33 | Necropile Mantle (14633) | 6.8 |  |  | 3.6 | 10.4 | 10.3 | 10.5 | set partner |  |
| 36 | Rotgrip Mantle (17732) | 10.0 |  |  |  | 10.0 | 9.9 | 10.2 | guide |  |
| 38 | Runecloth Shoulders (13867) | 9.1 |  |  |  | 9.1 | 9.0 | 9.2 | guide |  |
| 39 | Elder Wizard's Mantle (13013) | 8.9 |  |  |  | 8.9 | 8.8 | 9.1 | guide |  |
| 41 | Devout Mantle (16695) | 4.6 |  |  | 3.8 | 8.4 | 8.3 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Soulstealer Mantle (13374) | 3.5 |  |  |  | 3.5 | 3.5 | 2.3 | guide |  |
| 54 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (26 of 995 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 18.0 |  |  |  | 18.0 | 18.2 | 16.8 | top, current |  |
| 2 | Cloak of Wild Majesty (280205) | 15.4 |  |  |  | 15.4 | 15.3 | 15.7 | top |  |
| 3 | Sapphiron Drape (17078) | 15.0 |  |  |  | 15.0 | 14.9 | 15.2 | top |  |
| 4 | Astral Veil (278539) | 14.5 |  |  |  | 14.5 | 14.7 | 13.2 | top |  |
| 5 | Drape of the Black March (278917) | 13.6 |  |  |  | 13.6 | 13.6 | 13.9 | top |  |
| 6 | Arcanoweave Cloak (272411) | 12.3 |  |  |  | 12.3 | 12.4 | 11.1 | top, guide |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 11 | High Councillor's Cloak of Frozen Wrath (10138, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 12 | Eternal Cloak of Frozen Wrath (14331, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 13 | Archivist Cape of Frozen Wrath (13386, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 14 | Mighty Cloak of Frozen Wrath (10148, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 15 | Mercurial Cloak of Frozen Wrath (10159, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 16 | Elegant Cloak of Frozen Wrath (10212, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 17 | Nightshade Cloak of Frozen Wrath (10224, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 18 | Resplendent Cloak of Frozen Wrath (14321, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 19 | Magnificent Cloak of Frozen Wrath (15671, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 20 | Triumphant Cloak of Frozen Wrath (15681, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 31 | Hide of the Wild (18510) | 9.9 |  |  |  | 9.9 | 9.8 | 10.0 | guide |  |
| 32 | Amplifying Cloak (18350) | 9.5 |  |  |  | 9.5 | 9.6 | 9.6 | guide |  |
| 33 | Spritecaster Cape (11623) | 9.5 |  |  |  | 9.5 | 9.5 | 9.6 | guide |  |
| 40 | Shroud of the Exile (15421) | 8.6 |  |  |  | 8.6 | 8.6 | 8.7 | guide |  |
| 42 | Frostweaver Cape (12968) | 8.2 |  |  |  | 8.2 | 8.1 | 8.3 | guide |  |
| 46 | Eskhandar's Pelt (18204) | 6.2 |  |  |  | 6.2 | 6.4 | 5.0 | conditional |  |

## chest (32 of 901 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Archmage (14152) | 31.5 | 0.1 |  |  | 31.5 | 31.5 | 31.9 | top, guide |  |
| 2 | Vest of Unshackled Beasts (278541) | 27.8 |  |  |  | 27.8 | 27.7 | 28.1 | top, conditional |  |
| 3 | Manaflare Robes (280450) | 21.7 |  |  | 6.2 | 28.0 | 28.1 | 26.7 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 4 | Darlissa's Embrace (278964) | 26.8 |  |  |  | 26.8 | 26.9 | 27.1 | top |  |
| 5 | Alanna's Embrace (13314) | 23.0 |  |  |  | 23.0 | 22.9 | 23.3 | top, guide |  |
| 6 | Robe of Withered Boughs (278236) | 22.9 |  |  |  | 22.9 | 23.2 | 20.5 | top |  |
| 7 | Robe of Winter Night (14136) | 22.6 |  |  |  | 22.6 | 22.5 | 22.6 | top, guide |  |
| 8 | Darkwater Robes (21527) | 22.5 |  |  |  | 22.5 | 22.4 | 22.6 | top |  |
| 9 | High Councillor's Tunic of Frozen Wrath (10135, suffix 1979) | 21.9 |  |  |  | 21.9 | 21.9 | 21.9 | top |  |
| 10 | High Councillor's Robe of Frozen Wrath (10143, suffix 1979) | 21.9 |  |  |  | 21.9 | 21.9 | 21.9 | top |  |
| 11 | Master's Vest of Frozen Wrath (10246, suffix 1979) | 21.9 |  |  |  | 21.9 | 21.9 | 21.9 | top |  |
| 12 | Master's Robe of Frozen Wrath (10254, suffix 1979) | 21.9 |  |  |  | 21.9 | 21.9 | 21.9 | top |  |
| 13 | Eternal Chestguard of Frozen Wrath (14328, suffix 1979) | 21.9 |  |  |  | 21.9 | 21.9 | 21.9 | top |  |
| 14 | Eternal Wraps of Frozen Wrath (14336, suffix 1979) | 21.9 |  |  |  | 21.9 | 21.9 | 21.9 | top |  |
| 15 | Sorcerer's Robes (226932) | 19.1 |  |  | 2.4 | 21.5 | 21.4 | 21.8 | top, guide |  |
| 16 | Elegant Robes of Frozen Wrath (10215, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 17 | Elegant Tunic of Frozen Wrath (10218, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 18 | Celestial Tunic of Frozen Wrath (14308, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 19 | Celestial Silk Robes of Frozen Wrath (14317, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 20 | Resplendent Tunic of Frozen Wrath (14318, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 21 | Resplendent Robes of Frozen Wrath (14326, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 34 | Robe of Everlasting Night (18385) | 18.4 |  |  |  | 18.4 | 18.4 | 18.6 | guide |  |
| 35 | The Postmaster's Tunic (13388) | 13.4 |  |  | 4.9 | 18.3 | 18.2 | 18.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 44 | Robes of Dark Summons (280057) | 15.8 |  |  |  | 15.8 | 16.1 | 13.5 | guide |  |
| 45 | Freezing Lich Robes (14340) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | guide |  |
| 46 | Robes of the Royal Crown (11924) | 15.2 |  |  |  | 15.2 | 15.1 | 15.4 | guide |  |
| 47 | Necropile Robe (14626) | 10.7 |  |  | 3.6 | 14.3 | 14.2 | 14.4 | set partner |  |
| 48 | Magister's Robes (16688) | 10.4 |  |  | 3.8 | 14.2 | 14.0 | 14.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Devout Robe (16690) | 6.8 |  |  | 3.8 | 10.6 | 10.4 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Robe (16700) | 5.9 |  |  | 3.8 | 9.7 | 9.6 | 9.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Ironweave Robe (22301) | 5.3 |  |  | 4.2 | 9.6 | 9.5 | 9.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (30 of 339 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 16.5 |  |  |  | 16.5 | 16.4 | 16.7 | top, current |  |
| 2 | Dryad's Wrist Bindings (19595) | 14.8 |  |  |  | 14.8 | 14.7 | 14.9 | top, guide |  |
| 3 | Dryad's Wrist Bindings (19596) | 13.3 |  |  |  | 13.3 | 13.3 | 13.4 | top |  |
| 4 | Sorcerer's Bindings (226929) | 10.6 |  |  | 2.4 | 13.0 | 13.0 | 13.2 | top, guide |  |
| 5 | Manaflow Bracers (278928) | 12.1 |  |  |  | 12.1 | 12.0 | 12.2 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 7 | Master's Bracers of Magic (10248, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 9 | Elegant Bracers of Frozen Wrath (10213, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 10 | Flameweave Cuffs of Frozen Wrath (11766, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 11 | Tearfall Bracers of Frozen Wrath (13409, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 12 | Moonwake Bands (278210) | 10.9 |  |  |  | 10.9 | 11.1 | 9.6 | top |  |
| 13 | Celestial Bindings of Frozen Wrath (14311, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 14 | Resplendent Bracelets of Frozen Wrath (14320, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 15 | Councillor's Cuffs of Frozen Wrath (10096, suffix 1963) | 10.2 |  |  |  | 10.2 | 10.2 | 10.2 | top |  |
| 16 | Mystical Bracers of Frozen Wrath (10173, suffix 1963) | 10.2 |  |  |  | 10.2 | 10.2 | 10.2 | top |  |
| 17 | Bonecaster's Bindings of Frozen Wrath (14301, suffix 1963) | 10.2 |  |  |  | 10.2 | 10.2 | 10.2 | top |  |
| 18 | Duskwoven Bracers of Frozen Wrath (10059, suffix 1962) | 9.1 |  |  |  | 9.1 | 9.1 | 9.1 | top |  |
| 19 | Arachnidian Bracelets of Frozen Wrath (14291, suffix 1962) | 9.1 |  |  |  | 9.1 | 9.1 | 9.1 | top |  |
| 20 | Shackles of Lost Sisters (278505) | 8.9 |  |  |  | 8.9 | 8.9 | 9.0 | top |  |
| 21 | Sublime Wristguards (18497) | 8.6 |  |  |  | 8.6 | 8.6 | 8.7 | guide |  |
| 22 | Necropile Cuffs (14629) | 4.9 |  |  | 3.6 | 8.5 | 8.4 | 8.6 | set partner |  |
| 23 | Dreadmist Bracers (16703) | 4.3 |  |  | 3.8 | 8.1 | 8.0 | 8.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Runecloth Cuffs (254123) | 8.0 |  |  |  | 8.0 | 7.9 | 8.1 | guide |  |
| 25 | Magister's Bindings (16683) | 3.8 |  |  | 3.8 | 7.7 | 7.6 | 7.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Netherfroth Cuffs (254063) | 7.6 |  |  |  | 7.6 | 7.6 | 7.7 | guide |  |
| 28 | Devout Bracers (16697) | 3.3 |  |  | 3.8 | 7.1 | 7.1 | 7.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Shallow Bindings (275390) | 7.0 |  |  |  | 7.0 | 7.0 | 7.1 | guide |  |
| 31 | Manacle Cuffs (11962) | 5.9 |  |  |  | 5.9 | 5.8 | 6.0 | guide |  |
| 33 | Ironweave Bracers (22313) | 1.4 |  |  | 4.2 | 5.7 | 5.7 | 5.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (29 of 383 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 24.8 |  |  |  | 24.8 | 24.7 | 25.1 | top, current |  |
| 2 | Manaflare Gloves (280451) | 12.6 |  |  | 6.2 | 18.8 | 18.9 | 17.5 | top, guide: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sandworm Skin Gloves (20716) | 17.7 |  |  |  | 17.7 | 17.7 | 17.8 | top |  |
| 4 | Manaflare Gloves (273905) | 10.8 |  |  | 6.2 | 17.1 | 17.1 | 16.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Grips of Tortured Worlds (278923) | 16.5 |  |  |  | 16.5 | 16.4 | 16.9 | top |  |
| 6 | Master's Gloves of Frozen Wrath (10251, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 7 | Eternal Gloves of Frozen Wrath (14333, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 8 | Hands of Power (13253) | 15.5 |  |  |  | 15.5 | 15.5 | 15.7 | top, guide |  |
| 9 | High Councillor's Gloves of Frozen Wrath (10140, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 10 | Resplendent Gauntlets of Frozen Wrath (14323, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 11 | Elegant Gloves of Frozen Wrath (10214, suffix 1969) | 14.4 |  |  |  | 14.4 | 14.4 | 14.5 | top |  |
| 12 | Celestial Handwraps of Frozen Wrath (14314, suffix 1969) | 14.4 |  |  |  | 14.4 | 14.4 | 14.5 | top |  |
| 13 | Earth Warder's Gloves (21318) | 14.0 |  |  |  | 14.0 | 14.0 | 14.1 | top |  |
| 14 | Councillor's Gloves of Frozen Wrath (10099, suffix 1968) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 15 | Bonecaster's Gloves of Frozen Wrath (14302, suffix 1968) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 16 | Sorcerer's Gauntlets (226930) | 10.3 |  |  | 2.4 | 12.8 | 12.9 | 11.6 | top, guide |  |
| 17 | Mystical Gloves of Frozen Wrath (10176, suffix 1967) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 18 | Gloves of Flourishing Grace (278407) | 12.6 |  |  |  | 12.6 | 12.5 | 12.8 | top |  |
| 19 | Duskwoven Gloves of Frozen Wrath (10062, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 20 | Opulent Gloves of Frozen Wrath (14282, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 21 | Arachnidian Gloves of Frozen Wrath (14294, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 25 | Frothing Gloves (254097) | 11.1 |  |  |  | 11.1 | 11.1 | 11.2 | guide |  |
| 26 | Shivery Handwraps (18693) | 10.3 |  |  |  | 10.3 | 10.2 | 10.3 | guide |  |
| 27 | Magister's Gloves (16684) | 5.8 |  |  | 3.8 | 9.6 | 9.5 | 9.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Ironweave Gloves (22304) | 4.9 |  |  | 4.2 | 9.2 | 9.1 | 9.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Runecloth Gloves (13863) | 8.5 |  |  |  | 8.5 | 8.5 | 8.6 | guide |  |
| 34 | Compound Gloves (287018) | 8.3 |  |  |  | 8.3 | 8.5 | 7.1 | guide |  |
| 36 | Devout Gloves (16692) | 4.2 |  |  | 3.8 | 8.0 | 7.9 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Dreadmist Wraps (16705) | 2.2 |  |  | 3.8 | 6.0 | 6.1 | 4.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (29 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of the Archmage (18405) | 19.2 |  |  |  | 19.2 | 19.1 | 19.4 | top, current |  |
| 2 | Knowledge of the Timbermaw (228190) | 19.4 |  |  |  | 19.4 | 19.4 | 18.3 | top, guide |  |
| 3 | Cincture of Possession (278428) | 17.6 |  |  |  | 17.6 | 17.5 | 17.8 | top |  |
| 4 | Highlander's Cloth Girdle (20047) | 14.4 |  |  | 1.7 | 16.1 | 16.1 | 16.3 | top |  |
| 5 | High Councillor's Sash of Frozen Wrath (10144, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 6 | Master's Belt of Frozen Wrath (10255, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 7 | Eternal Cord of Frozen Wrath (14337, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 8 | Sorcerer's Belt (226934) | 12.2 |  |  | 2.4 | 14.7 | 14.6 | 14.8 | top, guide |  |
| 9 | Magician's Cord (272393) | 14.4 |  |  |  | 14.4 | 14.3 | 14.6 | top, guide |  |
| 10 | Elegant Belt of Frozen Wrath (10216, suffix 1969) | 14.4 |  |  |  | 14.4 | 14.4 | 14.5 | top |  |
| 11 | Resplendent Belt of Frozen Wrath (14327, suffix 1969) | 14.4 |  |  |  | 14.4 | 14.4 | 14.5 | top |  |
| 12 | Belt of Restorative Gales (278272) | 14.2 |  |  |  | 14.2 | 14.1 | 14.4 | top |  |
| 13 | Bonecaster's Belt of Frozen Wrath (14304, suffix 1968) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 14 | Celestial Belt of Frozen Wrath (14309, suffix 1968) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 15 | Defiance Waistcord (278986) | 13.0 |  |  |  | 13.0 | 13.0 | 13.3 | top |  |
| 16 | Councillor's Sash of Frozen Wrath (10103, suffix 1967) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 17 | Mystical Belt of Frozen Wrath (10180, suffix 1967) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 18 | Stormpike Cloth Girdle (19094) | 12.4 |  |  |  | 12.4 | 12.4 | 12.6 | top, guide |  |
| 19 | Dreadmist Belt (16702) | 8.4 |  |  | 3.8 | 12.2 | 12.1 | 12.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Opulent Belt of Frozen Wrath (14286, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 21 | Arachnidian Girdle of Frozen Wrath (14289, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 22 | Magister's Belt (16685) | 7.8 |  |  | 3.8 | 11.6 | 11.5 | 11.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Webwoven Sash (278659) | 11.2 |  |  |  | 11.2 | 11.2 | 10.0 | conditional |  |
| 26 | Frothing Waistcord (254083) | 11.0 |  |  |  | 11.0 | 11.0 | 11.1 | guide |  |
| 29 | Oddly Magical Belt (18475) | 10.2 |  |  |  | 10.2 | 10.2 | 10.3 | guide |  |
| 30 | Ban'thok Sash (11662) | 9.9 |  |  |  | 9.9 | 10.1 | 8.7 | guide |  |
| 32 | Ironweave Belt (22306) | 4.9 |  |  | 4.2 | 9.2 | 9.1 | 9.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Thuzadin Sash (18740) | 8.8 |  |  |  | 8.8 | 8.7 | 8.9 | guide |  |
| 36 | Devout Belt (16696) | 4.5 |  |  | 3.8 | 8.3 | 8.2 | 8.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (31 of 421 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Pants (280453) | 23.2 |  |  | 6.2 | 29.4 | 29.3 | 29.7 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Manaflare Pants (273904) | 21.0 |  |  | 6.2 | 27.2 | 27.1 | 27.5 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Wildweave Pants (278389) | 21.4 |  |  |  | 21.4 | 21.5 | 19.5 | top |  |
| 4 | Dreadspun Legwraps (278934) | 21.2 |  |  |  | 21.2 | 21.4 | 19.5 | top |  |
| 5 | High Councillor's Pants of Frozen Wrath (10141, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 6 | Master's Leggings of Frozen Wrath (10252, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 7 | Eternal Sarong of Frozen Wrath (14334, suffix 1978) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | top |  |
| 8 | Moonscribe Trousers (278520) | 21.0 |  |  |  | 21.0 | 21.0 | 19.9 | top |  |
| 9 | Elegant Leggings of Frozen Wrath (10217, suffix 1977) | 20.9 |  |  |  | 20.9 | 20.9 | 20.9 | top |  |
| 10 | Skyshroud Leggings (13170) | 20.3 |  |  |  | 20.3 | 20.2 | 20.5 | top, guide |  |
| 11 | Sentinel's Silk Leggings (22752) | 19.7 |  |  |  | 19.7 | 19.6 | 19.9 | top, guide |  |
| 12 | Celestial Kilt of Frozen Wrath (14315, suffix 1976) | 19.8 |  |  |  | 19.8 | 19.8 | 19.8 | top |  |
| 13 | Resplendent Sarong of Frozen Wrath (14324, suffix 1976) | 19.8 |  |  |  | 19.8 | 19.8 | 19.8 | top |  |
| 14 | Councillor's Pants of Frozen Wrath (10101, suffix 1975) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | top |  |
| 15 | Bonecaster's Sarong of Frozen Wrath (14305, suffix 1975) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | top |  |
| 16 | Mystical Leggings of Frozen Wrath (10177, suffix 1974) | 18.2 |  |  |  | 18.2 | 18.2 | 18.2 | top |  |
| 17 | Arachnidian Legguards of Frozen Wrath (14295, suffix 1974) | 18.2 |  |  |  | 18.2 | 18.2 | 18.2 | top |  |
| 18 | Duskwoven Pants of Frozen Wrath (10064, suffix 1973) | 17.7 |  |  |  | 17.7 | 17.7 | 17.7 | top |  |
| 19 | Opulent Leggings of Frozen Wrath (14283, suffix 1973) | 17.7 |  |  |  | 17.7 | 17.7 | 17.7 | top |  |
| 20 | Sorcerer's Leggings (226933) | 15.0 |  |  | 2.4 | 17.4 | 17.5 | 16.3 | top, guide |  |
| 21 | Gaea's Leggings of Magic (14274, suffix 990496) | 16.5 |  |  |  | 16.5 | 16.6 | 16.7 | top |  |
| 27 | The Postmaster's Trousers (13389) | 10.2 |  |  | 4.9 | 15.1 | 15.0 | 15.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 29 | Leggings of Curation (280025) | 14.0 |  |  |  | 14.0 | 14.0 | 14.1 | guide |  |
| 31 | Spiritshroud Leggings (12965) | 13.6 |  |  |  | 13.6 | 13.6 | 13.8 | guide |  |
| 33 | Dreadmist Leggings (16699) | 9.0 |  |  | 3.8 | 12.8 | 12.7 | 12.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Magister's Leggings (16687) | 7.1 |  |  | 3.8 | 10.9 | 11.0 | 9.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Necropile Leggings (14632) | 6.8 |  |  | 3.6 | 10.4 | 10.3 | 10.6 | set partner |  |
| 39 | Devout Skirt (16694) | 6.5 |  |  | 3.8 | 10.4 | 10.3 | 10.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Incanter's Pantaloons (270127) | 10.2 |  |  |  | 10.2 | 10.1 | 10.3 | guide |  |
| 45 | Runecloth Pants (13865) | 8.9 |  |  |  | 8.9 | 8.9 | 9.0 | guide |  |
| 50 | Ironweave Pants (22303) | 2.8 |  |  | 4.2 | 7.0 | 7.1 | 5.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 389 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 19.1 |  |  | 6.2 | 25.3 | 25.2 | 25.5 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Manaflare Boots (273907) | 17.0 |  |  | 6.2 | 23.2 | 23.2 | 23.4 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sorcerer's Sandals (226931) | 14.9 |  |  | 2.4 | 17.4 | 17.3 | 17.5 | top, guide |  |
| 4 | High Councillor's Boots of Frozen Wrath (10137, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 5 | Master's Boots of Frozen Wrath (10247, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 6 | Eternal Boots of Frozen Wrath (14329, suffix 1971) | 16.0 |  |  |  | 16.0 | 16.0 | 16.1 | top |  |
| 7 | Elegant Boots of Frozen Wrath (10211, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 8 | Celestial Slippers of Frozen Wrath (14310, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 9 | Resplendent Boots of Frozen Wrath (14319, suffix 1970) | 15.5 |  |  |  | 15.5 | 15.5 | 15.5 | top |  |
| 10 | Footpads of Final Judgment (278976) | 15.2 |  |  |  | 15.2 | 15.1 | 15.4 | top, conditional |  |
| 11 | Venomspew Footpads (275606) | 14.0 |  |  |  | 14.0 | 14.0 | 14.1 | top |  |
| 12 | Omnicast Boots (11822) | 13.9 |  |  |  | 13.9 | 13.8 | 14.1 | top, guide |  |
| 13 | Councillor's Boots of Frozen Wrath (10095, suffix 1968) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top |  |
| 14 | Riptide Shoes (18307) | 13.7 |  |  |  | 13.7 | 13.6 | 13.8 | top, guide |  |
| 15 | Footwraps of the Fallen Watch (278254) | 13.4 |  |  |  | 13.4 | 13.4 | 13.6 | top, conditional |  |
| 16 | Dragonrider Boots (18102) | 13.0 |  |  |  | 13.0 | 12.9 | 13.2 | top, guide |  |
| 17 | Necropile Boots (14631) | 9.2 |  |  | 3.6 | 12.8 | 12.8 | 13.0 | top |  |
| 18 | Mystical Boots of Frozen Wrath (10179, suffix 1967) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 19 | Bonecaster's Boots of Frozen Wrath (14299, suffix 1967) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 20 | Footwraps of Serenity (278455) | 12.3 |  |  |  | 12.3 | 12.3 | 12.5 | top |  |
| 23 | Arachnidian Footpads of Frozen Wrath (14290, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 24 | The Postmaster's Treads (13391) | 7.2 |  |  | 4.9 | 12.1 | 12.0 | 12.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 25 | Frothing Sandals (254109) | 11.6 |  |  |  | 11.6 | 11.5 | 11.6 | guide |  |
| 26 | Magister's Boots (16682) | 7.1 |  |  | 3.8 | 10.9 | 10.8 | 11.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Rime-encrusted Boots (279268) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | guide |  |
| 29 | Dreadmist Sandals (16704) | 6.4 |  |  | 3.8 | 10.2 | 10.2 | 10.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Ghostweave Boots (254129) | 10.2 |  |  |  | 10.2 | 10.2 | 10.3 | guide |  |
| 31 | Highlander's Cloth Boots (20054) | 8.4 |  |  | 1.7 | 10.1 | 10.1 | 10.2 | set partner |  |
| 37 | Devout Sandals (16691) | 3.5 |  |  | 3.8 | 7.3 | 7.3 | 7.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Ironweave Boots (22311) | 2.4 |  |  | 4.2 | 6.7 | 6.7 | 5.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Kayser's Boots of Precision (22231) | 5.6 |  |  |  | 5.6 | 5.7 | 4.4 | guide |  |
| 50 | Stormcloth Boots (10039) | 5.1 |  |  |  | 5.1 | 5.1 | 5.1 | unvalued: set not in the sim |  |

## finger (26 of 633 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 16.5 |  |  |  | 16.5 | 16.7 | 15.1 | top, current |  |
| 2 | Warden's Signet of Brilliance (275982) | 16.3 |  |  |  | 16.3 | 16.4 | 16.5 | top, current |  |
| 3 | Songstone of Ironforge (12543) | 14.7 |  |  |  | 14.7 | 14.7 | 14.9 | top, guide |  |
| 4 | Watcher's Signet of Brilliance (275977) | 14.4 |  |  |  | 14.4 | 14.5 | 14.6 | top |  |
| 5 | The Postmaster's Seal (13392) | 8.6 |  |  | 4.9 | 13.4 | 13.4 | 13.5 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Ring of Violet Diamonds (278921) | 13.1 |  |  |  | 13.1 | 13.0 | 13.2 | top |  |
| 7 | Maiden's Circle (13001) | 12.1 |  |  |  | 12.1 | 12.1 | 12.3 | top, guide |  |
| 8 | Don Mauricio's Band of Domination (22433) | 11.9 |  |  |  | 11.9 | 11.9 | 12.0 | top, guide |  |
| 9 | Band of the Bound Wyrm (278395) | 11.3 |  |  |  | 11.3 | 11.5 | 9.6 | top, conditional |  |
| 10 | Don Rodrigo's Band (21563) | 11.3 |  |  |  | 11.3 | 11.4 | 11.5 | top |  |
| 11 | Tracker's Signet of Brilliance (275973) | 11.2 |  |  |  | 11.2 | 11.3 | 11.4 | top |  |
| 12 | Band of the Damned (276073) | 10.6 |  |  |  | 10.6 | 10.6 | 10.7 | top, guide |  |
| 13 | Jereman's Bauble (275738) | 10.6 |  |  |  | 10.6 | 10.6 | 10.7 | top, guide |  |
| 14 | Dragonslayer's Signet (18403) | 10.4 |  |  |  | 10.4 | 10.3 | 10.6 | top |  |
| 15 | Initiate's Signet of Brilliance (275969) | 10.0 |  |  |  | 10.0 | 10.0 | 10.1 | top |  |
| 16 | Rune Band of Wizardry (22339) | 9.6 |  |  |  | 9.6 | 9.8 | 8.3 | top, guide |  |
| 17 | Nighthunt Signet (278547) | 9.7 |  |  |  | 9.7 | 9.6 | 9.8 | top |  |
| 18 | Astraea's Promise (278498) | 9.3 |  |  |  | 9.3 | 9.3 | 9.5 | top |  |
| 19 | Ring of Feral Hunger (279512) | 9.2 |  |  |  | 9.2 | 9.2 | 9.4 | top |  |
| 20 | Darkened Apotheosis Signet (280213) | 9.1 |  |  |  | 9.1 | 9.1 | 9.3 | top |  |
| 21 | Lorekeeper's Ring (19522) | 8.9 |  |  |  | 8.9 | 8.9 | 9.0 | top |  |
| 26 | Channeler's Ring (272406) | 8.4 |  |  |  | 8.4 | 8.5 | 7.2 | guide |  |
| 34 | Seal of Rivendare (13345) | 6.7 |  |  |  | 6.7 | 6.6 | 6.9 | guide |  |
| 40 | Loop of Lingering Echoes (278433) | 5.7 |  |  |  | 5.7 | 5.7 | 5.9 | conditional |  |
| 79 | Ring of Demonic Guile (18314) | 2.3 |  |  |  | 2.3 | 2.4 | 1.0 | guide |  |
| 112 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (72 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Weakness Analyzer (272438) | 11.5 | 0.4 |  |  | 11.9 | 11.9 | 12.0 | top, current | yes |
| 2 | Prism of Duality (278304) | 1.6 | 10.0 |  |  | 11.6 | 11.9 | 10.0 | top, conditional | yes |
| 3 | Inverted Stopwatch (278975) | 11.0 |  |  |  | 11.0 | 10.9 | 11.2 | top |  |
| 4 | Briarwood Reed (12930) | 9.5 |  |  |  | 9.5 | 9.6 | 9.6 | top, guide |  |
| 5 | Infernal Lasso (219345) | 5.1 | 3.9 |  |  | 9.0 | 9.0 | 9.0 | top, guide |  |
| 6 | Chained Essence of Eranikus (10455) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, current |  |
| 7 | Draconic Infused Emblem (22268) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | top, guide |  |
| 8 | Blackhand's Breadth (13965) | 4.9 | 2.9 |  |  | 7.8 | 7.8 | 7.9 | top, conditional |  |
| 9 | Cleansed Vilebranch Icon (270276) | 7.5 |  |  |  | 7.5 | 7.5 | 7.6 | top, guide |  |
| 10 | Cannonball Runner (13382) | 0.7 | 6.7 |  |  | 7.3 | 7.4 | 6.7 | top, conditional |  |
| 11 | Zarla's Snack Pouch (276744) | 7.0 |  |  |  | 7.0 | 7.0 | 7.1 | top, guide |  |
| 12 | Eye of the Beast (13968) | 4.9 | 0.3 |  |  | 5.1 | 5.2 | 5.3 | top, guide |  |
| 13 | Serenity Field (272439) | 4.5 | 0.0 |  |  | 4.5 | 4.5 | 4.5 | top |  |
| 14 | Uther's Strength (11302) | 3.8 |  |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 15 | Barov Peasant Caller (14023) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | top, conditional |  |
| 17 | Smokey's Lighter (13171) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top, conditional |  |
| 18 | Second Wind (11819) | 3.2 |  |  |  | 3.2 | 3.2 | 3.2 | top, conditional |  |
| 19 | Everlook Delivery Bot (274760) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.8 | top |  |
| 20 | Everlook Pathcarver (274759) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | top |  |
| 21 | Royal Seal of Eldre'Thalas (18468) | 2.1 |  |  |  | 2.1 | 2.2 | 2.2 | guide |  |
| 22 | Left Tusk of Umbrinoth (278990) | 1.5 |  |  |  | 1.5 | 1.7 | 0.0 | conditional |  |
| 23 | Smolderweb's Eye (13213) | 1.3 |  |  |  | 1.3 | 1.5 | 0.0 | guide |  |
| 24 | Cleansed Vilebranch Medallion (270275) | 0.9 |  |  |  | 0.9 | 1.1 | 0.0 | guide |  |
| 28 | Golden Banana (270226) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | conditional |  |
| 29 | Flamebreak Talisman (280071) | 0.0 | 0.0 |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 30 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 32 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 33 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 42 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 44 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 64 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 76 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 84 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 90 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 91 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 95 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 104 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 106 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 109 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 115 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 118 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |

## mainhand (41 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 74.0 | 6.0 |  |  | 79.9 | 80.0 | 80.7 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 79.5 |  |  |  | 79.5 | 79.3 | 80.3 | top, top two-hand |  |
| 3 | Ironbark Staff (20069) | 67.2 |  |  |  | 67.2 | 67.3 | 67.9 | top, top two-hand |  |
| 4 | Eventide Blade (278221) | 67.2 |  |  |  | 67.2 | 67.4 | 67.8 | top, top one-hand, current | yes |
| 5 | Astralthorn Dagger (278454) | 66.2 |  |  |  | 66.2 | 66.4 | 66.7 | top, top one-hand |  |
| 6 | Elemental Mage Staff (944) | 66.4 |  |  |  | 66.4 | 66.2 | 66.6 | top, top two-hand, guide |  |
| 7 | Sageclaw (20070) | 60.9 |  |  |  | 60.9 | 61.0 | 61.4 | top, top one-hand, guide |  |
| 8 | Dream's Divide (279513) | 59.3 |  |  |  | 59.3 | 59.5 | 58.4 | top, top one-hand |  |
| 9 | Headmaster's Charge (13937) | 57.3 | 1.7 |  |  | 59.0 | 59.1 | 59.4 | top, top two-hand, guide |  |
| 10 | Felbrand (278985) | 56.9 |  |  |  | 56.9 | 56.9 | 57.5 | top, top one-hand |  |
| 11 | Nanaya's Control Spire (280023) | 55.4 |  |  |  | 55.4 | 55.4 | 55.9 | top, top two-hand, guide |  |
| 12 | Wit's Edge (276632) | 53.9 |  |  |  | 53.9 | 54.0 | 54.4 | top, top one-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 52.6 |  |  |  | 52.6 | 52.6 | 53.2 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 51.8 |  |  |  | 51.8 | 51.7 | 52.3 | top, top two-hand |  |
| 15 | Witchblade (13964) | 51.8 |  |  |  | 51.8 | 51.8 | 52.2 | top, top one-hand, guide |  |
| 16 | Crackling Staff (19102) | 49.5 |  |  |  | 49.5 | 49.4 | 50.0 | top, top two-hand |  |
| 17 | Gallowsbough (278664) | 49.2 |  |  |  | 49.2 | 49.1 | 49.9 | top, top two-hand |  |
| 18 | Lord Valthalak's Staff of Command (22335) | 49.2 |  |  |  | 49.2 | 49.3 | 48.3 | top, top two-hand, guide |  |
| 19 | Grove Subjugator's Blade (287034) | 48.1 |  |  |  | 48.1 | 48.3 | 48.6 | top, top one-hand, guide |  |
| 20 | Trindlehaven Staff (13161) | 47.0 |  |  |  | 47.0 | 46.9 | 47.4 | top |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 46.9 |  |  |  | 46.9 | 46.9 | 47.3 | top one-hand, top, guide |  |
| 22 | Mind Carver (18396) | 45.8 |  |  |  | 45.8 | 45.9 | 46.2 | guide |  |
| 23 | Blade of Necromancy (22332) | 45.8 |  |  |  | 45.8 | 45.9 | 46.2 | top one-hand, guide |  |
| 30 | Spire of the Stoneshaper (12532) | 42.4 |  |  |  | 42.4 | 42.3 | 42.8 | unvalued: unmodelled use |  |
| 33 | Arbiter's Blade (11784) | 39.6 |  |  |  | 39.6 | 39.8 | 39.0 | guide |  |
| 89 | Secare'alas, Edge of Shattering Skies (278461) | 1.7 |  |  |  | 1.7 | 2.0 | 0.0 | conditional |  |
| 90 | Yjn'raathma, Sword of the Still Wind (278224) | 1.5 |  |  |  | 1.5 | 1.7 | 0.0 | conditional |  |
| 94 | Ironwood Blade (279259) | 1.3 |  |  |  | 1.3 | 1.5 | 0.0 | guide |  |
| 108 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 110 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 114 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 115 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 117 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 118 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 119 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 124 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 136 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 147 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 152 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 168 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 570 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 14.7 | 16.8 |  |  | 31.5 | 31.5 | 31.7 | top, current | yes |
| 2 | Therazane's Touch (19315) | 18.5 |  |  |  | 18.5 | 18.5 | 18.6 | top, guide |  |
| 3 | Book of the Dead (13353) | 1.5 | 16.8 |  |  | 18.2 | 18.1 | 18.3 | top |  |
| 4 | Tome of the Ice Lord (19310) | 17.4 |  |  |  | 17.4 | 17.3 | 17.4 | top, guide |  |
| 5 | Spirit of Aquementas (11904) | 13.4 |  |  |  | 13.4 | 13.4 | 13.5 | top, guide |  |
| 6 | Obsidian Bauble (18316) | 12.9 |  |  |  | 12.9 | 12.8 | 13.0 | top, guide |  |
| 7 | High Councillor's Scepter of Frozen Wrath (15941, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 8 | Master's Rod of Frozen Wrath (15942, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 9 | Eternal Rod of Frozen Wrath (15989, suffix 1966) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 10 | Tome of the Lost (22253) | 12.1 |  |  |  | 12.1 | 12.1 | 12.3 | top, guide |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 15 | Drakestone of Frozen Wrath (10796, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 16 | Mystical Orb of Frozen Wrath (15938, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 17 | Councillor's Scepter of Frozen Wrath (15939, suffix 1965) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 18 | Duskwoven Branch of Frozen Wrath (15936, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 19 | Opulent Scepter of Frozen Wrath (15984, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 20 | Arachnidian Branch of Frozen Wrath (15985, suffix 1964) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 36 | Penelope's Rose (15805) | 5.5 |  |  |  | 5.5 | 5.5 | 5.6 | guide |  |
| 41 | Testament of Hope (13315) | 3.8 |  |  |  | 3.8 | 3.8 | 3.8 | unvalued: unmodelled use |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 0.5 |  |  |  | 0.5 | 0.4 | 0.5 | unvalued: unmodelled use |  |
| 63 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (20 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 9.6 |  |  |  | 9.6 | 9.6 | 9.7 | top |  |
| 2 | Wand of Biting Cold (19108) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 7.5 |  |  |  | 7.5 | 7.5 | 7.6 | top |  |
| 4 | Bonecreeper Stylus (13938) | 7.5 |  |  |  | 7.5 | 7.5 | 7.6 | top, guide |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 7.0 |  |  |  | 7.0 | 7.0 | 7.1 | top |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 7.0 |  |  |  | 7.0 | 7.0 | 7.1 | top, current |  |
| 7 | Oblivion's Touch (18761) | 6.4 |  |  |  | 6.4 | 6.4 | 6.5 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | top, guide |  |
| 9 | Glowstar Rod of Frozen Wrath (15281, suffix 1958) | 5.9 |  |  |  | 5.9 | 5.9 | 5.9 | top |  |
| 10 | Dragon Finger of Frozen Wrath (15282, suffix 1958) | 5.9 |  |  |  | 5.9 | 5.9 | 5.9 | top |  |
| 11 | Lethtendris's Wand (18301) | 5.7 |  |  |  | 5.7 | 5.7 | 5.8 | top |  |
| 12 | Greater Eternal Wand (249237) | 5.7 |  |  |  | 5.7 | 5.7 | 5.8 | top |  |
| 13 | Ivory Wand of Frozen Wrath (15279, suffix 1957) | 5.3 |  |  |  | 5.3 | 5.3 | 5.4 | top |  |
| 14 | Wizard's Hand of Frozen Wrath (15280, suffix 1957) | 5.3 |  |  |  | 5.3 | 5.3 | 5.4 | top |  |
| 15 | Lesser Eternal Wand (249232) | 5.1 |  |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 16 | Wand of Pale Light (278305) | 5.1 |  |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 17 | Torch of Light (279246) | 3.8 |  |  |  | 3.8 | 3.8 | 3.8 | top, guide |  |
| 18 | Sparklance Wand (280031) | 3.1 |  |  |  | 3.1 | 3.2 | 3.2 | top |  |
| 19 | Noxious Shooter (17745) | 3.2 |  |  |  | 3.2 | 3.2 | 3.2 | top |  |
| 20 | Tidesong Wand (276735) | 2.8 |  |  |  | 2.8 | 2.8 | 2.9 | top |  |

