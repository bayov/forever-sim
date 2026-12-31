# Shortlist: mage_frost

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a716fea2df3a097f7f33`, in 27s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.9% (below 17% spell hit).

Final set: spell hit 12.5% (below 17% spell hit).

Weights per point (the six largest):

- current: SpellHaste 7.1166, Crit 5.8289, SpellPenetration 1.2837, SpellPower 0.5940, SpellDamage 0.5940, FrostPower 0.4929
- below 17% spell hit: SpellHaste 7.1233, Crit 5.7246, Hit 1.3892, SpellPenetration 1.2772, SpellPower 0.5913, SpellDamage 0.5913
- above 17% spell hit: SpellHaste 7.1332, Crit 5.8594, SpellPenetration 1.2839, SpellPower 0.5941, SpellDamage 0.5941, FrostPower 0.4929

## head (29 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 25.1 |  |  | 6.7 | 31.8 | 31.7 | 31.9 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Crown (226935) | 24.7 |  |  | 2.3 | 27.0 | 26.9 | 27.1 | top, guide |  |
| 3 | Crown of the Hollow Queen (278615) | 23.0 |  |  |  | 23.0 | 24.3 | 23.0 | top, current |  |
| 4 | Tempestwing Circlet (278280) | 23.5 |  |  |  | 23.5 | 23.4 | 23.6 | top |  |
| 5 | Netherwind Crown (16914) | 21.7 |  |  |  | 21.7 | 21.7 | 21.7 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 6 | Frost Runed Headdress (19105) | 21.2 |  |  |  | 21.2 | 21.3 | 21.3 | top |  |
| 7 | Spellweaver's Turban (22267) | 19.7 |  |  |  | 19.7 | 20.9 | 19.6 | top, guide |  |
| 8 | Eternal Crown of Frozen Wrath (14332, suffix 1979) | 20.2 |  |  |  | 20.2 | 20.2 | 20.2 | top |  |
| 9 | Hood of Twisted Renewal (278247) | 19.9 |  |  |  | 19.9 | 19.7 | 20.0 | top |  |
| 10 | Circlet of Preserved Moments (278940) | 19.9 |  |  |  | 19.9 | 19.9 | 19.9 | top |  |
| 11 | High Councillor's Circlet of Frozen Wrath (10139, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 12 | Master's Hat of Frozen Wrath (10250, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 13 | Celestial Crown of Frozen Wrath (14312, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 14 | Resplendent Circlet of Frozen Wrath (14322, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 15 | Crimson Felt Hat (18727) | 18.8 |  |  |  | 18.8 | 18.8 | 18.9 | top, guide |  |
| 16 | Elegant Circlet of Frozen Wrath (10219, suffix 1976) | 18.2 |  |  |  | 18.2 | 18.2 | 18.2 | top |  |
| 17 | Bonecaster's Crown of Frozen Wrath (14307, suffix 1976) | 18.2 |  |  |  | 18.2 | 18.2 | 18.2 | top |  |
| 18 | Councillor's Circlet of Frozen Wrath (10097, suffix 1975) | 17.7 |  |  |  | 17.7 | 17.7 | 17.7 | top |  |
| 19 | Mystical Headwrap of Frozen Wrath (10175, suffix 1975) | 17.7 |  |  |  | 17.7 | 17.7 | 17.7 | top |  |
| 20 | Arachnidian Circlet of Frozen Wrath (14293, suffix 1975) | 17.7 |  |  |  | 17.7 | 17.7 | 17.7 | top |  |
| 22 | The Postmaster's Band (13390) | 11.5 |  |  | 4.6 | 16.0 | 16.1 | 16.1 | guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 26 | Dreadmist Mask (16698) | 10.7 |  |  | 3.6 | 14.2 | 14.3 | 14.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Cowl of Dark Ambition (280072) | 14.1 |  |  |  | 14.1 | 14.1 | 14.1 | guide |  |
| 30 | Magister's Crown (16686) | 9.6 |  |  | 3.6 | 13.2 | 13.3 | 13.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Ironweave Cowl (22302) | 8.1 |  |  | 4.0 | 12.1 | 12.1 | 12.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Devout Crown (16693) | 6.6 |  |  | 3.6 | 10.2 | 10.3 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Mooncloth Circlet (14140) | 10.1 |  |  |  | 10.1 | 10.1 | 10.1 | guide |  |
| 64 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (26 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shockseed Amulet (278546) | 18.6 |  |  |  | 18.6 | 18.4 | 18.6 | top |  |
| 2 | King's Covenant (278495) | 16.8 |  |  |  | 16.8 | 18.1 | 16.7 | top, current | yes |
| 3 | Orb of the Darkmoon (19426) | 13.1 |  |  |  | 13.1 | 13.0 | 13.1 | top, guide |  |
| 4 | Whisperchain Amulet (278453) | 10.6 |  |  |  | 10.6 | 10.5 | 10.6 | top |  |
| 5 | Emberfury Talisman (12929) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | top, guide |  |
| 6 | Beads of Ogre Mojo (22149) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top, guide |  |
| 7 | Locket of Forbidden Love (279498) | 8.7 |  |  |  | 8.7 | 8.6 | 8.8 | top |  |
| 8 | Umbrinoth's Heart (278913) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | top |  |
| 9 | Lady Maye's Pendant (14558) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top, guide |  |
| 10 | Archlight Talisman (15856) | 8.2 |  |  |  | 8.2 | 8.2 | 8.2 | top |  |
| 11 | Illegible Dogtags (274384) | 8.1 |  |  |  | 8.1 | 8.1 | 8.1 | top |  |
| 12 | Demon Worshipper's Necklace (287035) | 7.9 |  |  |  | 7.9 | 7.9 | 7.9 | top, conditional |  |
| 13 | Tempest Talisman (18317) | 7.6 |  |  |  | 7.6 | 7.5 | 7.7 | top |  |
| 14 | Museum Keeper's Chain (281636) | 7.6 |  |  |  | 7.6 | 7.6 | 7.6 | top |  |
| 15 | Nacreous Shell Necklace (22403) | 6.3 |  |  |  | 6.3 | 7.6 | 6.2 | top, guide |  |
| 16 | Frost's Whisper Pendant (281281) | 7.1 |  |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 17 | Onyxia Tooth Pendant (18404) | 5.9 |  |  |  | 5.9 | 7.1 | 5.9 | top |  |
| 18 | Seed of Unreason (278271) | 6.8 |  |  |  | 6.8 | 6.7 | 6.8 | top |  |
| 19 | Animated Chain Necklace (18723) | 6.5 |  |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 20 | Braided Seer Stones (282019) | 5.9 |  |  |  | 5.9 | 5.9 | 5.9 | top |  |
| 22 | Eskhandar's Collar (18205) | 5.8 |  |  |  | 5.8 | 5.7 | 5.9 | top |  |
| 50 | Star of Mystaria (12103) | 0.9 |  |  |  | 0.9 | 2.6 | 0.7 | guide |  |
| 52 | Hunter's Trophy (278980) | 0.2 |  |  |  | 0.2 | 2.2 | 0.0 | conditional |  |
| 72 | Lei of Lilies (1315) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | unvalued: unmodelled use |  |
| 73 | Lady Alizabeth's Pendant (13002) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (36 of 370 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 16.2 |  |  | 6.7 | 22.9 | 24.1 | 22.8 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 23.4 |  |  |  | 23.4 | 23.3 | 23.5 | top, guide |  |
| 3 | Deepburn Mantle (278946) | 21.4 |  |  |  | 21.4 | 23.2 | 21.3 | top |  |
| 4 | Manaflare Mantle (273906) | 14.2 |  |  | 6.7 | 20.9 | 22.0 | 20.8 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Mantle of the Timbermaw (19050) | 17.3 |  |  |  | 17.3 | 17.2 | 17.3 | top, guide |  |
| 6 | Dreamless Sky Epaulets (278441) | 14.6 |  |  |  | 14.6 | 16.4 | 14.5 | top |  |
| 7 | Frozen Shoulderpads (278312) | 15.6 |  |  |  | 15.6 | 15.7 | 15.6 | top |  |
| 8 | Master's Mantle of Frozen Wrath (10253, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 8 | Master's Mantle of Magic (10253, suffix 990447) | 14.8 |  |  |  | 14.8 | 14.8 | 14.9 | top |  |
| 9 | Eternal Spaulders of Frozen Wrath (14335, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 9 | Eternal Spaulders of Magic (14335, suffix 990447) | 14.8 |  |  |  | 14.8 | 14.8 | 14.9 | top |  |
| 10 | Argent Shoulders (19059) | 14.8 |  |  |  | 14.8 | 14.8 | 14.9 | top, guide |  |
| 11 | High Councillor's Mantle of Frozen Wrath (10142, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 12 | Resplendent Epaulets of Frozen Wrath (14325, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 13 | Spritewing Mantle (278263) | 14.4 |  |  |  | 14.4 | 14.4 | 14.5 | top |  |
| 14 | Elegant Mantle of Frozen Wrath (10210, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 15 | Celestial Pauldrons of Frozen Wrath (14316, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 16 | Boreal Mantle (11782) | 14.1 |  |  |  | 14.1 | 14.2 | 14.1 | top, guide |  |
| 17 | Sorcerer's Mantle (226936) | 11.6 |  |  | 2.3 | 13.9 | 13.8 | 14.0 | top, guide |  |
| 18 | Burial Shawl (18681) | 13.5 |  |  |  | 13.5 | 13.5 | 13.6 | top, guide |  |
| 19 | Councillor's Shoulders of Frozen Wrath (10100, suffix 1968) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 21 | Bonecaster's Spaulders of Frozen Wrath (14298, suffix 1968) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 23 | Shroud of the Nathrezim (18720) | 11.6 |  |  |  | 11.6 | 11.6 | 11.7 | guide |  |
| 24 | Dreadmist Mantle (16701) | 8.1 |  |  | 3.6 | 11.6 | 11.7 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Highlander's Epaulets (20061) | 8.9 |  |  | 2.0 | 10.8 | 10.9 | 10.9 | set partner |  |
| 29 | Thuzadin Mantle (22412) | 10.8 |  |  |  | 10.8 | 10.8 | 10.8 | guide |  |
| 30 | Magister's Mantle (16689) | 7.0 |  |  | 3.6 | 10.6 | 10.6 | 10.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Ironweave Mantle (22305) | 6.5 |  |  | 4.0 | 10.5 | 10.5 | 10.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Sunderseer Mantle (13185) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | guide |  |
| 34 | Necropile Mantle (14633) | 6.5 |  |  | 3.3 | 9.8 | 9.8 | 9.8 | set partner |  |
| 36 | Rotgrip Mantle (17732) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | guide |  |
| 38 | Runecloth Shoulders (13867) | 8.7 |  |  |  | 8.7 | 8.7 | 8.7 | guide |  |
| 39 | Elder Wizard's Mantle (13013) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | guide |  |
| 41 | Devout Mantle (16695) | 4.5 |  |  | 3.6 | 8.1 | 8.2 | 8.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Soulstealer Mantle (13374) | 2.4 |  |  |  | 2.4 | 3.7 | 2.3 | guide |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (26 of 995 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 16.0 |  |  |  | 16.0 | 17.2 | 15.9 | top, current | yes |
| 2 | Cloak of Wild Majesty (280205) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 3 | Sapphiron Drape (17078) | 14.7 |  |  |  | 14.7 | 14.7 | 14.8 | top |  |
| 4 | Drape of the Black March (278917) | 14.7 |  |  |  | 14.7 | 14.5 | 14.8 | top |  |
| 5 | Astral Veil (278539) | 12.4 |  |  |  | 12.4 | 13.8 | 12.3 | top |  |
| 6 | Arcanoweave Cloak (272411) | 10.4 |  |  |  | 10.4 | 11.7 | 10.3 | top, guide |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 11 | Archivist Cape of Frozen Wrath (13386, suffix 1965) | 10.3 |  |  |  | 10.3 | 10.4 | 10.4 | top |  |
| 12 | High Councillor's Cloak of Frozen Wrath (10138, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top |  |
| 13 | Eternal Cloak of Frozen Wrath (14331, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top |  |
| 14 | Mighty Cloak of Frozen Wrath (10148, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 15 | Mercurial Cloak of Frozen Wrath (10159, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 16 | Elegant Cloak of Frozen Wrath (10212, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 17 | Nightshade Cloak of Frozen Wrath (10224, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 18 | Resplendent Cloak of Frozen Wrath (14321, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 19 | Magnificent Cloak of Frozen Wrath (15671, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 20 | Triumphant Cloak of Frozen Wrath (15681, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 31 | Hide of the Wild (18510) | 9.3 |  |  |  | 9.3 | 9.3 | 9.4 | guide |  |
| 32 | Spritecaster Cape (11623) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | guide |  |
| 33 | Amplifying Cloak (18350) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | guide |  |
| 40 | Shroud of the Exile (15421) | 8.2 |  |  |  | 8.2 | 8.2 | 8.2 | guide |  |
| 42 | Frostweaver Cape (12968) | 7.7 |  |  |  | 7.7 | 7.8 | 7.8 | guide |  |
| 44 | Eskhandar's Pelt (18204) | 5.9 |  |  |  | 5.9 | 7.1 | 5.9 | conditional |  |

## chest (32 of 901 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Archmage (14152) | 30.8 | -0.0 |  |  | 30.8 | 30.6 | 30.9 | top, guide |  |
| 2 | Manaflare Robes (280450) | 20.5 |  |  | 6.7 | 27.2 | 28.6 | 27.1 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 3 | Vest of Unshackled Beasts (278541) | 26.6 |  |  |  | 26.6 | 26.6 | 26.6 | top, conditional |  |
| 4 | Darlissa's Embrace (278964) | 25.5 |  |  |  | 25.5 | 25.4 | 25.5 | top |  |
| 5 | Alanna's Embrace (13314) | 22.1 |  |  |  | 22.1 | 22.1 | 22.2 | top, guide |  |
| 6 | Robe of Withered Boughs (278236) | 19.3 |  |  |  | 19.3 | 21.8 | 19.1 | top |  |
| 7 | Darkwater Robes (21527) | 21.0 |  |  |  | 21.0 | 21.0 | 21.0 | top |  |
| 8 | Robe of Winter Night (14136) | 20.9 |  |  |  | 20.9 | 21.0 | 21.0 | top, guide |  |
| 9 | Sorcerer's Robes (226932) | 18.5 |  |  | 2.3 | 20.8 | 20.8 | 20.8 | top, guide |  |
| 10 | High Councillor's Tunic of Frozen Wrath (10135, suffix 1979) | 20.2 |  |  |  | 20.2 | 20.2 | 20.2 | top |  |
| 11 | High Councillor's Robe of Frozen Wrath (10143, suffix 1979) | 20.2 |  |  |  | 20.2 | 20.2 | 20.2 | top |  |
| 12 | Master's Vest of Frozen Wrath (10246, suffix 1979) | 20.2 |  |  |  | 20.2 | 20.2 | 20.2 | top |  |
| 13 | Master's Robe of Frozen Wrath (10254, suffix 1979) | 20.2 |  |  |  | 20.2 | 20.2 | 20.2 | top |  |
| 14 | Eternal Chestguard of Frozen Wrath (14328, suffix 1979) | 20.2 |  |  |  | 20.2 | 20.2 | 20.2 | top |  |
| 15 | Eternal Wraps of Frozen Wrath (14336, suffix 1979) | 20.2 |  |  |  | 20.2 | 20.2 | 20.2 | top |  |
| 16 | Elegant Robes of Frozen Wrath (10215, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 17 | Elegant Tunic of Frozen Wrath (10218, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 18 | Celestial Tunic of Frozen Wrath (14308, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 19 | Celestial Silk Robes of Frozen Wrath (14317, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 20 | Resplendent Tunic of Frozen Wrath (14318, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 21 | Resplendent Robes of Frozen Wrath (14326, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 34 | Robe of Everlasting Night (18385) | 17.4 |  |  |  | 17.4 | 17.3 | 17.4 | guide |  |
| 35 | The Postmaster's Tunic (13388) | 12.8 |  |  | 4.6 | 17.3 | 17.3 | 17.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 44 | Robes of Dark Summons (280057) | 12.7 |  |  |  | 12.7 | 14.9 | 12.5 | guide |  |
| 45 | Freezing Lich Robes (14340) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | guide |  |
| 46 | Robes of the Royal Crown (11924) | 14.5 |  |  |  | 14.5 | 14.5 | 14.5 | guide |  |
| 47 | Magister's Robes (16688) | 10.0 |  |  | 3.6 | 13.6 | 13.6 | 13.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Necropile Robe (14626) | 10.1 |  |  | 3.3 | 13.5 | 13.5 | 13.5 | set partner |  |
| 61 | Devout Robe (16690) | 6.6 |  |  | 3.6 | 10.2 | 10.3 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Dreadmist Robe (16700) | 6.0 |  |  | 3.6 | 9.6 | 9.6 | 9.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Ironweave Robe (22301) | 5.4 |  |  | 4.0 | 9.4 | 9.5 | 9.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (30 of 339 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 15.8 |  |  |  | 15.8 | 15.8 | 15.8 | top | yes |
| 2 | Dryad's Wrist Bindings (19595) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top, current |  |
| 3 | Sorcerer's Bindings (226929) | 10.3 |  |  | 2.3 | 12.6 | 12.6 | 12.6 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19596) | 12.5 |  |  |  | 12.5 | 12.5 | 12.5 | top |  |
| 5 | Manaflow Bracers (278928) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 7 | Master's Bracers of Magic (10248, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 9 | Elegant Bracers of Frozen Wrath (10213, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top |  |
| 10 | Flameweave Cuffs of Frozen Wrath (11766, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top |  |
| 11 | Tearfall Bracers of Frozen Wrath (13409, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top |  |
| 12 | Moonwake Bands (278210) | 9.0 |  |  |  | 9.0 | 10.3 | 8.9 | top |  |
| 13 | Celestial Bindings of Frozen Wrath (14311, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 14 | Resplendent Bracelets of Frozen Wrath (14320, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 15 | Councillor's Cuffs of Frozen Wrath (10096, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 16 | Mystical Bracers of Frozen Wrath (10173, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 17 | Bonecaster's Bindings of Frozen Wrath (14301, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 18 | Duskwoven Bracers of Frozen Wrath (10059, suffix 1962) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | top |  |
| 19 | Arachnidian Bracelets of Frozen Wrath (14291, suffix 1962) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | top |  |
| 20 | Shackles of Lost Sisters (278505) | 8.3 |  |  |  | 8.3 | 8.3 | 8.3 | top |  |
| 21 | Sublime Wristguards (18497) | 8.2 |  |  |  | 8.2 | 8.2 | 8.2 | guide |  |
| 22 | Necropile Cuffs (14629) | 4.7 |  |  | 3.3 | 8.0 | 8.1 | 8.0 | set partner |  |
| 23 | Dreadmist Bracers (16703) | 4.1 |  |  | 3.6 | 7.7 | 7.7 | 7.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Runecloth Cuffs (254123) | 7.6 |  |  |  | 7.6 | 7.6 | 7.6 | guide |  |
| 25 | Magister's Bindings (16683) | 3.9 |  |  | 3.6 | 7.5 | 7.5 | 7.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Netherfroth Cuffs (254063) | 7.1 |  |  |  | 7.1 | 7.2 | 7.1 | guide |  |
| 28 | Devout Bracers (16697) | 3.2 |  |  | 3.6 | 6.8 | 6.8 | 6.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Shallow Bindings (275390) | 6.5 |  |  |  | 6.5 | 6.5 | 6.5 | guide |  |
| 32 | Manacle Cuffs (11962) | 5.7 |  |  |  | 5.7 | 5.7 | 5.7 | guide |  |
| 33 | Ironweave Bracers (22313) | 0.9 |  |  | 4.0 | 4.9 | 5.6 | 4.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (32 of 383 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 25.2 |  |  |  | 25.2 | 25.1 | 25.3 | top | yes |
| 2 | Manaflare Gloves (280451) | 10.7 |  |  | 6.7 | 17.3 | 18.8 | 17.3 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Grips of Tortured Worlds (278923) | 17.6 |  |  |  | 17.6 | 17.5 | 17.7 | top |  |
| 4 | Manaflare Gloves (273905) | 9.3 |  |  | 6.7 | 15.9 | 17.1 | 15.9 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Sandworm Skin Gloves (20716) | 16.6 |  |  |  | 16.6 | 16.5 | 16.6 | top |  |
| 6 | Master's Gloves of Frozen Wrath (10251, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 6 | Master's Gloves of Magic (10251, suffix 990447) | 14.8 |  |  |  | 14.8 | 14.8 | 14.9 | top |  |
| 7 | Eternal Gloves of Frozen Wrath (14333, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 7 | Eternal Gloves of Magic (14333, suffix 990447) | 14.8 |  |  |  | 14.8 | 14.8 | 14.9 | top |  |
| 8 | Hands of Power (13253) | 14.6 |  |  |  | 14.6 | 14.6 | 14.6 | top, guide |  |
| 9 | High Councillor's Gloves of Frozen Wrath (10140, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 10 | Resplendent Gauntlets of Frozen Wrath (14323, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 11 | Elegant Gloves of Frozen Wrath (10214, suffix 1969) | 13.3 |  |  |  | 13.3 | 13.3 | 13.3 | top |  |
| 12 | Celestial Handwraps of Frozen Wrath (14314, suffix 1969) | 13.3 |  |  |  | 13.3 | 13.3 | 13.3 | top |  |
| 13 | Gloves of Flourishing Grace (278407) | 13.2 |  |  |  | 13.2 | 13.1 | 13.3 | top |  |
| 14 | Earth Warder's Gloves (21318) | 13.1 |  |  |  | 13.1 | 13.0 | 13.1 | top |  |
| 15 | Councillor's Gloves of Frozen Wrath (10099, suffix 1968) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 16 | Bonecaster's Gloves of Frozen Wrath (14302, suffix 1968) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 17 | Sorcerer's Gauntlets (226930) | 8.7 |  |  | 2.3 | 11.0 | 12.3 | 10.9 | top, guide |  |
| 18 | Mystical Gloves of Frozen Wrath (10176, suffix 1967) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | top |  |
| 18 | Mystical Gloves of Magic (10176, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.8 | 11.9 | top |  |
| 19 | Duskwoven Gloves of Frozen Wrath (10062, suffix 1966) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | top |  |
| 20 | Opulent Gloves of Frozen Wrath (14282, suffix 1966) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | top |  |
| 21 | Arachnidian Gloves of Frozen Wrath (14294, suffix 1966) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | top |  |
| 25 | Frothing Gloves (254097) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | guide |  |
| 27 | Shivery Handwraps (18693) | 9.6 |  |  |  | 9.6 | 9.7 | 9.6 | guide |  |
| 28 | Magister's Gloves (16684) | 5.6 |  |  | 3.6 | 9.2 | 9.2 | 9.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Ironweave Gloves (22304) | 5.0 |  |  | 4.0 | 9.0 | 9.1 | 9.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Runecloth Gloves (13863) | 8.1 |  |  |  | 8.1 | 8.1 | 8.1 | guide |  |
| 34 | Compound Gloves (287018) | 6.6 |  |  |  | 6.6 | 7.9 | 6.5 | guide |  |
| 37 | Devout Gloves (16692) | 4.0 |  |  | 3.6 | 7.6 | 7.6 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Dreadmist Wraps (16705) | 1.0 |  |  | 3.6 | 4.6 | 5.9 | 4.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of the Archmage (18405) | 19.4 |  |  |  | 19.4 | 19.3 | 19.4 | top, guide | yes |
| 2 | Knowledge of the Timbermaw (228190) | 17.2 |  |  |  | 17.2 | 18.5 | 17.1 | top, current |  |
| 3 | Cincture of Possession (278428) | 17.0 |  |  |  | 17.0 | 17.0 | 17.0 | top |  |
| 4 | Highlander's Cloth Girdle (20047) | 14.8 |  |  | 2.0 | 16.7 | 16.6 | 16.8 | top |  |
| 5 | High Councillor's Sash of Frozen Wrath (10144, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 6 | Master's Belt of Frozen Wrath (10255, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 7 | Eternal Cord of Frozen Wrath (14337, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 8 | Sorcerer's Belt (226934) | 11.8 |  |  | 2.3 | 14.1 | 14.1 | 14.1 | top, guide |  |
| 9 | Magician's Cord (272393) | 13.8 |  |  |  | 13.8 | 13.8 | 13.8 | top, guide |  |
| 10 | Defiance Waistcord (278986) | 13.6 |  |  |  | 13.6 | 13.5 | 13.6 | top |  |
| 11 | Belt of Restorative Gales (278272) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 12 | Elegant Belt of Frozen Wrath (10216, suffix 1969) | 13.3 |  |  |  | 13.3 | 13.3 | 13.3 | top |  |
| 13 | Resplendent Belt of Frozen Wrath (14327, suffix 1969) | 13.3 |  |  |  | 13.3 | 13.3 | 13.3 | top |  |
| 14 | Bonecaster's Belt of Frozen Wrath (14304, suffix 1968) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 15 | Celestial Belt of Frozen Wrath (14309, suffix 1968) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 16 | Councillor's Sash of Frozen Wrath (10103, suffix 1967) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | top |  |
| 16 | Councillor's Sash of Magic (10103, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.8 | 11.9 | top |  |
| 17 | Mystical Belt of Frozen Wrath (10180, suffix 1967) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | top |  |
| 17 | Mystical Belt of Magic (10180, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.8 | 11.9 | top |  |
| 18 | Stormpike Cloth Girdle (19094) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top, guide |  |
| 19 | Highlander's Cloth Girdle (20097) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 20 | Dreadmist Belt (16702) | 8.1 |  |  | 3.6 | 11.6 | 11.7 | 11.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Magister's Belt (16685) | 7.6 |  |  | 3.6 | 11.2 | 11.2 | 11.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Webwoven Sash (278659) | 9.5 |  |  |  | 9.5 | 10.8 | 9.4 | conditional |  |
| 26 | Frothing Waistcord (254083) | 10.3 |  |  |  | 10.3 | 10.3 | 10.3 | guide |  |
| 29 | Ban'thok Sash (11662) | 8.3 |  |  |  | 8.3 | 9.6 | 8.2 | guide |  |
| 30 | Oddly Magical Belt (18475) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | guide |  |
| 32 | Ironweave Belt (22306) | 5.0 |  |  | 4.0 | 9.0 | 9.1 | 9.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Thuzadin Sash (18740) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | guide |  |
| 35 | Devout Belt (16696) | 4.4 |  |  | 3.6 | 8.0 | 8.1 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (31 of 421 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Pants (280453) | 22.3 |  |  | 6.7 | 29.0 | 29.0 | 29.0 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Manaflare Pants (273904) | 20.3 |  |  | 6.7 | 26.9 | 26.9 | 27.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Dreadspun Legwraps (278934) | 19.5 |  |  |  | 19.5 | 21.3 | 19.4 | top |  |
| 4 | Wildweave Pants (278389) | 18.4 |  |  |  | 18.4 | 20.4 | 18.2 | top |  |
| 5 | Moonscribe Trousers (278520) | 18.8 |  |  |  | 18.8 | 20.2 | 18.8 | top |  |
| 6 | High Councillor's Pants of Frozen Wrath (10141, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 7 | Master's Leggings of Frozen Wrath (10252, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 8 | Eternal Sarong of Frozen Wrath (14334, suffix 1978) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top |  |
| 9 | Elegant Leggings of Frozen Wrath (10217, suffix 1977) | 19.2 |  |  |  | 19.2 | 19.2 | 19.2 | top |  |
| 10 | Skyshroud Leggings (13170) | 19.1 |  |  |  | 19.1 | 19.0 | 19.1 | top, guide |  |
| 11 | Sentinel's Silk Leggings (22752) | 18.6 |  |  |  | 18.6 | 18.6 | 18.6 | top, guide |  |
| 12 | Celestial Kilt of Frozen Wrath (14315, suffix 1976) | 18.2 |  |  |  | 18.2 | 18.2 | 18.2 | top |  |
| 13 | Resplendent Sarong of Frozen Wrath (14324, suffix 1976) | 18.2 |  |  |  | 18.2 | 18.2 | 18.2 | top |  |
| 14 | Councillor's Pants of Frozen Wrath (10101, suffix 1975) | 17.7 |  |  |  | 17.7 | 17.7 | 17.7 | top |  |
| 15 | Bonecaster's Sarong of Frozen Wrath (14305, suffix 1975) | 17.7 |  |  |  | 17.7 | 17.7 | 17.7 | top |  |
| 16 | Mystical Leggings of Frozen Wrath (10177, suffix 1974) | 16.8 |  |  |  | 16.8 | 16.8 | 16.8 | top |  |
| 17 | Arachnidian Legguards of Frozen Wrath (14295, suffix 1974) | 16.8 |  |  |  | 16.8 | 16.8 | 16.8 | top |  |
| 18 | Sorcerer's Leggings (226933) | 13.0 |  |  | 2.3 | 15.3 | 16.6 | 15.2 | top, guide |  |
| 19 | Legwraps of Gathering Flame (278970) | 16.5 |  |  |  | 16.5 | 16.4 | 16.5 | top |  |
| 20 | Duskwoven Pants of Frozen Wrath (10064, suffix 1973) | 16.3 |  |  |  | 16.3 | 16.3 | 16.3 | top |  |
| 21 | Opulent Leggings of Frozen Wrath (14283, suffix 1973) | 16.3 |  |  |  | 16.3 | 16.3 | 16.3 | top |  |
| 26 | The Postmaster's Trousers (13389) | 9.8 |  |  | 4.6 | 14.3 | 14.4 | 14.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 29 | Leggings of Curation (280025) | 13.1 |  |  |  | 13.1 | 13.0 | 13.1 | guide |  |
| 30 | Spiritshroud Leggings (12965) | 12.9 |  |  |  | 12.9 | 12.9 | 13.0 | guide |  |
| 33 | Dreadmist Leggings (16699) | 8.6 |  |  | 3.6 | 12.1 | 12.2 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Magister's Leggings (16687) | 5.8 |  |  | 3.6 | 9.4 | 10.6 | 9.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Necropile Leggings (14632) | 6.6 |  |  | 3.3 | 9.9 | 10.0 | 10.0 | set partner |  |
| 39 | Devout Skirt (16694) | 6.3 |  |  | 3.6 | 9.9 | 9.9 | 9.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Incanter's Pantaloons (270127) | 9.7 |  |  |  | 9.7 | 9.7 | 9.7 | guide |  |
| 45 | Runecloth Pants (13865) | 8.3 |  |  |  | 8.3 | 8.3 | 8.3 | guide |  |
| 51 | Ironweave Pants (22303) | 1.7 |  |  | 4.0 | 5.7 | 7.0 | 5.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (34 of 389 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 18.0 |  |  | 6.7 | 24.6 | 24.6 | 24.7 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Manaflare Boots (273907) | 16.0 |  |  | 6.7 | 22.7 | 22.6 | 22.7 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sorcerer's Sandals (226931) | 14.1 |  |  | 2.3 | 16.4 | 16.4 | 16.4 | top, guide |  |
| 4 | Master's Boots of Frozen Wrath (10247, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 4 | Master's Boots of Magic (10247, suffix 990447) | 14.8 |  |  |  | 14.8 | 14.8 | 14.9 | top |  |
| 5 | High Councillor's Boots of Frozen Wrath (10137, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 6 | Eternal Boots of Frozen Wrath (14329, suffix 1971) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top |  |
| 7 | Footpads of Final Judgment (278976) | 14.4 |  |  |  | 14.4 | 14.4 | 14.5 | top, conditional |  |
| 8 | Elegant Boots of Frozen Wrath (10211, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 9 | Celestial Slippers of Frozen Wrath (14310, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 10 | Resplendent Boots of Frozen Wrath (14319, suffix 1970) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 11 | Omnicast Boots (11822) | 13.1 |  |  |  | 13.1 | 13.1 | 13.1 | top, guide |  |
| 12 | Venomspew Footpads (275606) | 13.1 |  |  |  | 13.1 | 13.0 | 13.1 | top |  |
| 13 | Footwraps of Serenity (278455) | 12.9 |  |  |  | 12.9 | 12.8 | 12.9 | top |  |
| 14 | Councillor's Boots of Frozen Wrath (10095, suffix 1968) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top |  |
| 15 | Riptide Shoes (18307) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top, guide |  |
| 16 | Footwraps of the Fallen Watch (278254) | 12.7 |  |  |  | 12.7 | 12.7 | 12.7 | top, conditional |  |
| 17 | Dragonrider Boots (18102) | 12.3 |  |  |  | 12.3 | 12.3 | 12.4 | top, guide |  |
| 18 | Necropile Boots (14631) | 8.8 |  |  | 3.3 | 12.1 | 12.1 | 12.1 | top |  |
| 19 | Mystical Boots of Frozen Wrath (10179, suffix 1967) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | top |  |
| 19 | Mystical Boots of Magic (10179, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.8 | 11.9 | top |  |
| 20 | Bonecaster's Boots of Frozen Wrath (14299, suffix 1967) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | top |  |
| 20 | Bonecaster's Boots of Magic (14299, suffix 990433) | 11.9 |  |  |  | 11.9 | 11.8 | 11.9 | top |  |
| 21 | The Postmaster's Treads (13391) | 6.9 |  |  | 4.6 | 11.4 | 11.5 | 11.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 25 | Frothing Sandals (254109) | 10.8 |  |  |  | 10.8 | 10.8 | 10.8 | guide |  |
| 26 | Magister's Boots (16682) | 6.8 |  |  | 3.6 | 10.4 | 10.4 | 10.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Highlander's Cloth Boots (20054) | 8.0 |  |  | 2.0 | 9.9 | 9.9 | 9.9 | set partner |  |
| 29 | Rime-encrusted Boots (279268) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | guide |  |
| 30 | Dreadmist Sandals (16704) | 6.1 |  |  | 3.6 | 9.6 | 9.6 | 9.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Ghostweave Boots (254129) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | guide |  |
| 37 | Devout Sandals (16691) | 3.4 |  |  | 3.6 | 7.0 | 7.0 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Ironweave Boots (22311) | 1.2 |  |  | 4.0 | 5.3 | 6.6 | 5.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Kayser's Boots of Precision (22231) | 4.3 |  |  |  | 4.3 | 5.7 | 4.3 | guide |  |
| 50 | Stormcloth Boots (10039) | 4.8 |  |  |  | 4.8 | 4.7 | 4.8 | unvalued: set not in the sim |  |

## finger (26 of 633 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 16.5 |  |  |  | 16.5 | 16.4 | 16.6 | top, guide | yes |
| 2 | Signet of Darkhallow (278981) | 14.4 |  |  |  | 14.4 | 15.9 | 14.3 | top, current | yes |
| 3 | Watcher's Signet of Brilliance (275977) | 14.7 |  |  |  | 14.7 | 14.6 | 14.8 | top |  |
| 4 | Songstone of Ironforge (12543) | 14.0 |  |  |  | 14.0 | 13.9 | 14.0 | top, guide |  |
| 5 | The Postmaster's Seal (13392) | 8.0 |  |  | 4.6 | 12.6 | 12.6 | 12.6 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Don Mauricio's Band of Domination (22433) | 12.4 |  |  |  | 12.4 | 12.2 | 12.4 | top, guide |  |
| 7 | Ring of Violet Diamonds (278921) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top |  |
| 8 | Don Rodrigo's Band (21563) | 12.2 |  |  |  | 12.2 | 12.1 | 12.3 | top |  |
| 9 | Tracker's Signet of Brilliance (275973) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | top |  |
| 10 | Maiden's Circle (13001) | 11.4 |  |  |  | 11.4 | 11.4 | 11.4 | top, guide |  |
| 11 | Dragonslayer's Signet (18403) | 11.1 |  |  |  | 11.1 | 11.0 | 11.2 | top |  |
| 12 | Band of the Bound Wyrm (278395) | 9.1 |  |  |  | 9.1 | 10.7 | 8.9 | top, current |  |
| 13 | Initiate's Signet of Brilliance (275969) | 10.6 |  |  |  | 10.6 | 10.5 | 10.6 | top |  |
| 14 | Band of the Damned (276073) | 10.0 |  |  |  | 10.0 | 10.0 | 10.1 | top, guide |  |
| 15 | Jereman's Bauble (275738) | 10.0 |  |  |  | 10.0 | 10.0 | 10.1 | top, guide |  |
| 16 | Nighthunt Signet (278547) | 9.1 |  |  |  | 9.1 | 9.1 | 9.2 | top |  |
| 17 | Rune Band of Wizardry (22339) | 7.8 |  |  |  | 7.8 | 9.1 | 7.7 | top, guide |  |
| 18 | Astraea's Promise (278498) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | top |  |
| 19 | Ring of Feral Hunger (279512) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | top |  |
| 20 | Darkened Apotheosis Signet (280213) | 8.6 |  |  |  | 8.6 | 8.6 | 8.7 | top |  |
| 21 | Lorekeeper's Ring (19522) | 8.3 |  |  |  | 8.3 | 8.3 | 8.3 | top |  |
| 22 | Channeler's Ring (272406) | 6.9 |  |  |  | 6.9 | 8.2 | 6.8 | guide |  |
| 33 | Loop of Lingering Echoes (278433) | 6.8 |  |  |  | 6.8 | 6.7 | 6.8 | conditional |  |
| 35 | Seal of Rivendare (13345) | 6.5 |  |  |  | 6.5 | 6.5 | 6.5 | guide |  |
| 77 | Ring of Demonic Guile (18314) | 1.1 |  |  |  | 1.1 | 2.5 | 1.0 | guide |  |
| 124 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (72 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 15.7 |  |  | 15.7 | 15.7 | 15.7 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 10.7 | 1.5 |  |  | 12.2 | 12.2 | 12.2 | top, current | yes |
| 3 | Blackhand's Breadth (13965) | 5.8 | 6.2 |  |  | 12.0 | 11.9 | 12.1 | top, conditional |  |
| 4 | Infernal Lasso (219345) | 4.8 | 7.3 |  |  | 12.0 | 12.0 | 12.0 | top, guide |  |
| 5 | Prism of Duality (278304) | 0.1 | 9.1 |  |  | 9.2 | 10.8 | 9.1 | top, conditional |  |
| 6 | Inverted Stopwatch (278975) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 7 | Cannonball Runner (13382) | 0.1 | 8.4 |  |  | 8.4 | 9.1 | 8.4 | top, conditional |  |
| 8 | Briarwood Reed (12930) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | top, guide |  |
| 9 | Barov Peasant Caller (14023) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top, guide |  |
| 11 | Cleansed Vilebranch Icon (270276) | 7.7 |  |  |  | 7.7 | 7.6 | 7.7 | top, guide |  |
| 12 | Zarla's Snack Pouch (276744) | 6.5 |  |  |  | 6.5 | 6.5 | 6.5 | top, guide |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 14 | Eye of the Beast (13968) | 5.8 | -0.4 |  |  | 5.4 | 5.3 | 5.5 | top, guide |  |
| 15 | Serenity Field (272439) | 4.2 | -0.0 |  |  | 4.2 | 4.1 | 4.2 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 17 | Uther's Strength (11302) | 3.6 |  |  |  | 3.6 | 3.5 | 3.6 | top |  |
| 18 | Smokey's Lighter (13171) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top, conditional |  |
| 19 | Second Wind (11819) | 3.0 | -0.0 |  |  | 3.0 | 2.9 | 3.0 | top, conditional |  |
| 20 | Bolt's Charged Eyeball (280032) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | top, conditional |  |
| 21 | Royal Seal of Eldre'Thalas (18468) | 2.1 |  |  |  | 2.1 | 2.1 | 2.1 | guide |  |
| 22 | Left Tusk of Umbrinoth (278990) | 0.1 |  |  |  | 0.1 | 1.5 | 0.0 | conditional |  |
| 23 | Smolderweb's Eye (13213) | 0.1 |  |  |  | 0.1 | 1.4 | 0.0 | guide |  |
| 25 | Cleansed Vilebranch Medallion (270275) | 0.1 |  |  |  | 0.1 | 1.0 | 0.0 | guide |  |
| 28 | Golden Banana (270226) | 0.0 | 0.0 |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 32 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | unvalued: unmodelled use |  |
| 34 | Thunderbrew's Boot Flask (744) | -0.0 |  |  |  | -0.0 | 0.0 | -0.0 | unvalued: unmodelled use |  |
| 36 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 48 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 50 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 70 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 82 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 90 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 97 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 110 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 112 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 115 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 122 | Flamebreak Talisman (280071) | 0.0 | -0.5 |  |  | -0.5 | -0.5 | -0.5 | conditional |  |

## mainhand (41 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 71.8 | 4.7 |  |  | 76.5 | 76.1 | 76.6 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 75.0 |  |  |  | 75.0 | 74.9 | 75.1 | top, top two-hand, current |  |
| 3 | Ironbark Staff (20069) | 65.5 |  |  |  | 65.5 | 65.1 | 65.6 | top, top two-hand |  |
| 4 | Eventide Blade (278221) | 64.0 |  |  |  | 64.0 | 63.7 | 64.1 | top, top one-hand, conditional | yes |
| 5 | Elemental Mage Staff (944) | 62.2 |  |  |  | 62.2 | 62.3 | 62.3 | top, top two-hand, guide |  |
| 6 | Astralthorn Dagger (278454) | 62.1 |  |  |  | 62.1 | 61.8 | 62.1 | top, top one-hand |  |
| 7 | Sageclaw (20070) | 58.1 |  |  |  | 58.1 | 57.8 | 58.1 | top, top one-hand, guide |  |
| 8 | Headmaster's Charge (13937) | 53.5 | 2.1 |  |  | 55.5 | 55.3 | 55.5 | top, top two-hand, guide |  |
| 9 | Dream's Divide (279513) | 54.3 |  |  |  | 54.3 | 55.3 | 54.2 | top, top one-hand |  |
| 10 | Felbrand (278985) | 54.9 |  |  |  | 54.9 | 54.6 | 54.9 | top, top one-hand |  |
| 11 | Nanaya's Control Spire (280023) | 52.4 |  |  |  | 52.4 | 52.3 | 52.5 | top, top two-hand, guide |  |
| 12 | Wit's Edge (276632) | 50.8 |  |  |  | 50.8 | 50.6 | 50.8 | top, top one-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 50.7 |  |  |  | 50.7 | 50.4 | 50.7 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 49.9 |  |  |  | 49.9 | 49.7 | 50.0 | top, top two-hand |  |
| 15 | Witchblade (13964) | 48.7 |  |  |  | 48.7 | 48.5 | 48.7 | top, top one-hand, guide |  |
| 16 | Gallowsbough (278664) | 48.3 |  |  |  | 48.3 | 48.1 | 48.4 | top, top two-hand |  |
| 17 | Crackling Staff (19102) | 46.5 |  |  |  | 46.5 | 46.4 | 46.6 | top, top two-hand |  |
| 18 | Grove Subjugator's Blade (287034) | 46.2 |  |  |  | 46.2 | 45.9 | 46.3 | top, top one-hand, guide |  |
| 19 | Lord Valthalak's Staff of Command (22335) | 45.0 |  |  |  | 45.0 | 46.2 | 45.0 | top, guide |  |
| 20 | Trindlehaven Staff (13161) | 44.2 |  |  |  | 44.2 | 44.1 | 44.2 | top |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 43.9 |  |  |  | 43.9 | 43.7 | 43.9 | top one-hand, guide |  |
| 22 | Mind Carver (18396) | 42.8 |  |  |  | 42.8 | 42.6 | 42.8 | guide |  |
| 23 | Blade of Necromancy (22332) | 42.8 |  |  |  | 42.8 | 42.6 | 42.8 | top one-hand, guide |  |
| 30 | Spire of the Stoneshaper (12532) | 39.8 |  |  |  | 39.8 | 39.7 | 39.8 | unvalued: unmodelled use |  |
| 33 | Arbiter's Blade (11784) | 36.2 |  |  |  | 36.2 | 37.0 | 36.2 | guide |  |
| 89 | Secare'alas, Edge of Shattering Skies (278461) | 0.1 |  |  |  | 0.1 | 1.8 | 0.0 | conditional |  |
| 92 | Yjn'raathma, Sword of the Still Wind (278224) | 0.1 |  |  |  | 0.1 | 1.5 | 0.0 | conditional |  |
| 95 | Ironwood Blade (279259) | 0.1 |  |  |  | 0.1 | 1.4 | 0.0 | guide |  |
| 112 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 114 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 118 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 119 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 121 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 122 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 123 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 128 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 140 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 151 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 156 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 170 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 172 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 570 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 17.2 |  |  |  | 17.2 | 17.1 | 17.2 | top, guide |  |
| 2 | Tome of the Ice Lord (19310) | 16.1 |  |  |  | 16.1 | 16.1 | 16.1 | top, guide |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top | yes |
| 4 | Obsidian Bauble (18316) | 12.8 |  |  |  | 12.8 | 12.7 | 12.8 | top, guide |  |
| 5 | Spirit of Aquementas (11904) | 12.5 |  |  |  | 12.5 | 12.4 | 12.5 | top, guide |  |
| 6 | Tome of the Lost (22253) | 11.4 |  |  |  | 11.4 | 11.4 | 11.4 | top, guide |  |
| 7 | High Councillor's Scepter of Frozen Wrath (15941, suffix 1966) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | top |  |
| 8 | Master's Rod of Frozen Wrath (15942, suffix 1966) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | top |  |
| 9 | Eternal Rod of Frozen Wrath (15989, suffix 1966) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 10.7 |  |  |  | 10.7 | 10.6 | 10.7 | top |  |
| 14 | Drakestone of Frozen Wrath (10796, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top |  |
| 15 | Mystical Orb of Frozen Wrath (15938, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top |  |
| 16 | Councillor's Scepter of Frozen Wrath (15939, suffix 1965) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top |  |
| 17 | Duskwoven Branch of Frozen Wrath (15936, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 18 | Opulent Scepter of Frozen Wrath (15984, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 19 | Arachnidian Branch of Frozen Wrath (15985, suffix 1964) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 20 | Abjurer's Crystal of Frozen Wrath (9944, suffix 1963) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 35 | Penelope's Rose (15805) | 5.3 |  |  |  | 5.3 | 5.3 | 5.3 | guide |  |
| 42 | Testament of Hope (13315) | 3.6 |  |  |  | 3.6 | 3.5 | 3.6 | unvalued: unmodelled use |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (20 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 9.0 |  |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 2 | Wand of Biting Cold (19108) | 7.9 |  |  |  | 7.9 | 7.9 | 7.9 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 7.7 |  |  |  | 7.7 | 7.6 | 7.7 | top |  |
| 4 | Bonecreeper Stylus (13938) | 7.0 |  |  |  | 7.0 | 7.0 | 7.1 | top, guide |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 6.5 |  |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 6.5 |  |  |  | 6.5 | 6.5 | 6.5 | top, current | yes |
| 7 | Oblivion's Touch (18761) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 6.0 |  |  |  | 6.0 | 6.0 | 6.0 | top, guide |  |
| 9 | Glowstar Rod of Frozen Wrath (15281, suffix 1958) | 5.4 |  |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 10 | Dragon Finger of Frozen Wrath (15282, suffix 1958) | 5.4 |  |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 11 | Lethtendris's Wand (18301) | 5.3 |  |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 12 | Greater Eternal Wand (249237) | 5.3 |  |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 13 | Ivory Wand of Frozen Wrath (15279, suffix 1957) | 4.9 |  |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 14 | Wizard's Hand of Frozen Wrath (15280, suffix 1957) | 4.9 |  |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 15 | Lesser Eternal Wand (249232) | 4.8 |  |  |  | 4.8 | 4.7 | 4.8 | top |  |
| 16 | Wand of Pale Light (278305) | 4.8 |  |  |  | 4.8 | 4.7 | 4.8 | top |  |
| 17 | Sparklance Wand (280031) | 3.6 |  |  |  | 3.6 | 3.6 | 3.6 | top |  |
| 18 | Torch of Light (279246) | 3.6 |  |  |  | 3.6 | 3.5 | 3.6 | top, guide |  |
| 19 | Tidesong Wand (276735) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | top |  |
| 20 | Noxious Shooter (17745) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | top |  |

