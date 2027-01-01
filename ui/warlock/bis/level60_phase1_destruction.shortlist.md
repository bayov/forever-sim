# Shortlist: destruction

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `5731fb5b33af54528098`, in 42s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.7% (below 17% spell hit).

Final set: spell hit 16.7% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 8.8807, SpellHaste 7.6256, Hit 2.1814, SpellPenetration 1.1309, SpellPower 0.8543, SpellDamage 0.8543
- below 17% spell hit: Crit 9.7427, Hit 8.8454, SpellHaste 5.8981, SpellPenetration 1.1496, SpellPower 0.8328, SpellDamage 0.8328
- above 17% spell hit: Crit 8.9364, SpellHaste 8.0231, SpellPenetration 1.1378, SpellPower 0.8581, SpellDamage 0.8581, ShadowPower 0.7253

## head (35 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 32.0 |  |  | 5.1 | 37.1 | 42.8 | 33.4 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Tempestwing Circlet (278280) | 41.6 |  |  |  | 41.6 | 39.5 | 38.8 | top |  |
| 3 | Crown of the Hollow Queen (278615) | 36.7 |  |  |  | 36.7 | 41.5 | 33.1 | top, current |  |
| 4 | Spellweaver's Turban (22267) | 32.4 |  |  |  | 32.4 | 36.9 | 29.4 | top, guide |  |
| 5 | Hood of Twisted Renewal (278247) | 36.5 |  |  |  | 36.5 | 34.7 | 33.7 | top |  |
| 6 | Shawl of the Seventh Vision (279484) | 31.2 |  |  |  | 31.2 | 35.5 | 28.1 | top |  |
| 7 | Deathmist Mask (226909) | 26.0 |  |  | 3.6 | 29.6 | 34.1 | 25.5 | top, guide |  |
| 8 | Circlet of Preserved Moments (278940) | 33.9 |  |  |  | 33.9 | 31.4 | 31.9 | top |  |
| 9 | Nemesis Skullcap (16929) | 33.9 |  |  |  | 33.9 | 31.4 | 32.3 | top |  |
| 10 | Crimson Felt Hat (18727) | 30.7 |  |  |  | 30.7 | 28.2 | 29.3 | top, guide |  |
| 11 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 29.6 |  |  |  | 29.6 | 28.8 | 29.7 | top |  |
| 12 | The Postmaster's Band (13390) | 23.1 |  |  | 6.5 | 29.7 | 26.5 | 27.0 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 13 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 14 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top, guide |  |
| 15 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 16 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 17 | Dreadmist Mask (16698) | 21.9 |  |  | 5.1 | 27.0 | 23.7 | 24.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 26.7 |  |  |  | 26.7 | 26.0 | 26.8 | top |  |
| 19 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 26.7 |  |  |  | 26.7 | 26.0 | 26.8 | top |  |
| 20 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 26.0 |  |  |  | 26.0 | 25.3 | 26.1 | top |  |
| 21 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 26.0 |  |  |  | 26.0 | 25.3 | 26.1 | top |  |
| 22 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 26.0 |  |  |  | 26.0 | 25.3 | 26.1 | top |  |
| 23 | Felcloth Hood (14111) | 25.1 |  |  |  | 25.1 | 23.9 | 24.4 | guide |  |
| 25 | Magister's Crown (16686) | 19.9 |  |  | 5.1 | 25.0 | 22.6 | 22.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Brewmancer Nightcap (276877) | 23.7 |  |  |  | 23.7 | 22.6 | 23.2 | guide |  |
| 28 | Cowl of Dark Ambition (280072) | 23.5 |  |  |  | 23.5 | 21.9 | 22.3 | guide |  |
| 29 | Dreamweave Circlet (10041) | 23.3 |  |  |  | 23.3 | 20.8 | 21.7 | guide |  |
| 30 | Spellpower Goggles Xtreme Plus (15999) | 23.1 |  |  |  | 23.1 | 22.5 | 23.2 | guide |  |
| 33 | Devout Crown (16693) | 16.7 |  |  | 5.1 | 21.8 | 18.3 | 18.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 20.6 |  |  |  | 20.6 | 19.2 | 19.5 | guide |  |
| 39 | Ironweave Cowl (22302) | 14.7 |  |  | 5.1 | 19.7 | 18.4 | 18.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Crown of Maldazzar (284065) | 17.3 |  |  |  | 17.3 | 16.9 | 17.4 | guide |  |
| 44 | Mooncloth Circlet (14140) | 16.9 |  |  |  | 16.9 | 14.8 | 15.8 | guide |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 27.6 |  |  |  | 27.6 | 33.9 | 24.8 | top, current |  |
| 2 | Shockseed Amulet (278546) | 25.1 |  |  |  | 25.1 | 25.7 | 25.2 | top |  |
| 3 | Orb of the Darkmoon (19426) | 20.0 |  |  |  | 20.0 | 18.7 | 19.5 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 11.1 |  |  |  | 11.1 | 18.6 | 8.9 | top |  |
| 5 | Nacreous Shell Necklace (22403) | 12.7 |  |  |  | 12.7 | 18.6 | 9.9 | top, guide |  |
| 6 | Dark Advisor's Pendant (18691) | 17.2 |  |  |  | 17.2 | 16.3 | 16.7 | top, guide |  |
| 7 | Whisperchain Amulet (278453) | 15.7 |  |  |  | 15.7 | 16.4 | 15.8 | top |  |
| 8 | Umbrinoth's Heart (278913) | 16.3 |  |  |  | 16.3 | 14.1 | 14.8 | top |  |
| 9 | Lady Maye's Pendant (14558) | 16.1 |  |  |  | 16.1 | 14.5 | 14.5 | top |  |
| 10 | Beads of Ogre Mojo (22149) | 15.3 |  |  |  | 15.3 | 14.2 | 14.4 | top, guide |  |
| 11 | Emberfury Talisman (12929) | 14.0 |  |  |  | 14.0 | 14.7 | 14.1 | top, guide |  |
| 12 | Locket of Forbidden Love (279498) | 13.3 |  |  |  | 13.3 | 14.6 | 13.4 | top |  |
| 13 | Conqueror's Pendant (270126) | 14.3 |  |  |  | 14.3 | 13.0 | 13.5 | top |  |
| 14 | Hunter's Trophy (278980) | 3.5 |  |  |  | 3.5 | 14.2 | 0.0 | top, conditional |  |
| 15 | Demon Worshipper's Necklace (287035) | 14.0 |  |  |  | 14.0 | 12.8 | 12.9 | top, guide |  |
| 16 | Star of Mystaria (12103) | 6.4 |  |  |  | 6.4 | 13.8 | 2.5 | top, guide |  |
| 17 | Archlight Talisman (15856) | 13.8 |  |  |  | 13.8 | 12.8 | 13.0 | top, guide |  |
| 18 | Skywarden Pendant (278298) | 6.6 |  |  |  | 6.6 | 13.7 | 4.5 | top |  |
| 19 | Tempest Talisman (18317) | 13.6 |  |  |  | 13.6 | 13.4 | 12.8 | top, guide |  |
| 20 | Jeweled Amulet of Cainwyn (1443) | 13.0 |  |  |  | 13.0 | 10.5 | 10.8 | top |  |
| 21 | Museum Keeper's Chain (281636) | 12.9 |  |  |  | 12.9 | 11.9 | 12.1 | top, guide |  |
| 22 | Illegible Dogtags (274384) | 12.5 |  |  |  | 12.5 | 11.9 | 12.2 | top, guide |  |
| 23 | Seed of Unreason (278271) | 12.0 |  |  |  | 12.0 | 12.3 | 11.4 | top |  |
| 25 | Courier's Clasp (279833) | 11.4 |  |  |  | 11.4 | 9.8 | 10.1 | top, conditional |  |
| 29 | Frost's Whisper Pendant (281281) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 30 | Anastari Heirloom (18728) | 10.2 |  |  |  | 10.2 | 10.0 | 10.3 | top, guide |  |
| 66 | Lei of Lilies (1315) | 2.3 |  |  |  | 2.3 | 0.7 | 1.3 | unvalued: unmodelled use |  |
| 67 | Lady Alizabeth's Pendant (13002) | 2.3 |  |  |  | 2.3 | 0.7 | 1.3 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (37 of 352 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 34.4 |  |  |  | 34.4 | 44.7 | 31.2 | top, current |  |
| 2 | Demonheart Spaulders (280882) | 29.6 |  |  | 5.1 | 34.7 | 40.9 | 31.5 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Rugged Mantle of the Timbermaw (227808) | 37.2 |  |  |  | 37.2 | 36.4 | 36.1 | top |  |
| 4 | Demonheart Spaulders (273942) | 25.8 |  |  | 5.1 | 30.9 | 36.7 | 28.2 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Dreamless Sky Epaulets (278441) | 27.6 |  |  |  | 27.6 | 35.2 | 23.1 | top, guide |  |
| 6 | Mantle of the Timbermaw (19050) | 28.0 |  |  |  | 28.0 | 27.5 | 27.0 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 26.5 |  |  |  | 26.5 | 25.3 | 24.5 | top |  |
| 8 | Burial Shawl (18681) | 22.7 |  |  |  | 22.7 | 21.1 | 21.5 | top, guide |  |
| 9 | Argent Shoulders (19059) | 22.4 |  |  |  | 22.4 | 21.1 | 22.0 | top, guide |  |
| 10 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top |  |
| 11 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top, guide |  |
| 12 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top |  |
| 13 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top |  |
| 14 | Deathmist Mantle (226912) | 18.1 |  |  | 3.6 | 21.7 | 20.3 | 20.5 | top, guide |  |
| 15 | Shroud of the Nathrezim (18720) | 21.7 |  |  |  | 21.7 | 20.4 | 19.9 | top, guide |  |
| 16 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 17 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 18 | Defiler's Epaulets (20176) | 17.5 |  |  | 3.1 | 20.6 | 18.2 | 18.5 | top, guide |  |
| 19 | Legion Commander Mantle (278922) | 20.3 |  |  |  | 20.3 | 18.6 | 18.8 | top |  |
| 20 | Dreadmist Mantle (16701) | 14.7 |  |  | 5.1 | 19.8 | 18.5 | 18.6 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Darkspear Shoulderpads (272103) | 19.7 |  |  |  | 19.7 | 17.5 | 17.5 | guide |  |
| 22 | Magister's Mantle (16689) | 14.5 |  |  | 5.1 | 19.7 | 17.9 | 17.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Felcloth Shoulders (14112) | 19.5 |  |  |  | 19.5 | 18.5 | 19.3 | top, guide |  |
| 24 | Thuzadin Mantle (22412) | 19.1 |  |  |  | 19.1 | 17.5 | 17.7 | guide |  |
| 25 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 18.8 |  |  |  | 18.8 | 18.3 | 18.9 | top |  |
| 27 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 18.8 |  |  |  | 18.8 | 18.3 | 18.9 | top |  |
| 28 | Necropile Mantle (14633) | 12.9 |  |  | 5.3 | 18.3 | 16.3 | 16.8 | guide |  |
| 29 | Sunderseer Mantle (13185) | 17.9 |  |  |  | 17.9 | 15.3 | 15.8 | guide |  |
| 31 | Kentic Amice (11624) | 17.4 |  |  |  | 17.4 | 15.6 | 16.0 | guide |  |
| 32 | Rotgrip Mantle (17732) | 17.4 |  |  |  | 17.4 | 15.8 | 16.0 | guide |  |
| 34 | Devout Mantle (16695) | 12.2 |  |  | 5.1 | 17.3 | 14.7 | 14.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Ironweave Mantle (22305) | 11.5 |  |  | 5.1 | 16.6 | 15.7 | 15.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Deadwalker Mantle (14538) | 16.1 |  |  |  | 16.1 | 15.0 | 15.3 | guide |  |
| 40 | Runecloth Shoulders (13867) | 15.5 |  |  |  | 15.5 | 14.2 | 14.3 | guide |  |
| 41 | Soulstealer Mantle (13374) | 9.9 |  |  |  | 9.9 | 15.0 | 5.9 | guide |  |
| 42 | Ghostweave Mantle (254127) | 14.7 |  |  |  | 14.7 | 13.0 | 13.9 | guide |  |
| 60 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 947 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 22.1 |  |  |  | 22.1 | 28.3 | 19.0 | top, current |  |
| 2 | Decayer's Drape (278270) | 21.5 |  |  |  | 21.5 | 27.9 | 19.4 | top |  |
| 3 | Arcanoweave Cloak (272411) | 18.7 |  |  |  | 18.7 | 24.4 | 15.9 | top, guide |  |
| 4 | Drape of the Black March (278917) | 23.1 |  |  |  | 23.1 | 23.8 | 22.7 | top |  |
| 5 | Sapphiron Drape (17078) | 23.7 |  |  |  | 23.7 | 22.9 | 22.9 | top |  |
| 6 | Cloak of Wild Majesty (280205) | 22.4 |  |  |  | 22.4 | 18.7 | 21.5 | top |  |
| 7 | Fel Cape (279269) | 19.7 |  |  |  | 19.7 | 20.3 | 19.8 | top, guide |  |
| 8 | Eskhandar's Pelt (18204) | 11.1 |  |  |  | 11.1 | 18.6 | 8.9 | top, conditional |  |
| 9 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 16.4 |  |  |  | 16.4 | 15.1 | 15.8 | top, guide |  |
| 10 | Hide of the Wild (18510) | 15.5 |  |  |  | 15.5 | 14.4 | 14.7 | top, guide |  |
| 11 | Master's Cloak of Magic (10249, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 12 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 13 | Masterwork Cape of Magic (10267, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 14 | Supreme Cape of Magic (15437, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 15 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 16 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 17 | Shroud of Vitality (278317) | 15.0 |  |  |  | 15.0 | 12.6 | 13.4 | top |  |
| 18 | Spritecaster Cape (11623) | 15.0 |  |  |  | 15.0 | 13.6 | 14.1 | top, guide |  |
| 19 | Amplifying Cloak (18350) | 15.0 |  |  |  | 15.0 | 13.1 | 14.0 | top, guide |  |
| 20 | Shroud of the Exile (15421) | 14.8 |  |  |  | 14.8 | 13.1 | 13.6 | top, guide |  |
| 21 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 22 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 23 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 24 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 26 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 38 | Deep Woodlands Cloak (19121) | 13.4 |  |  |  | 13.4 | 12.5 | 12.7 | guide |  |
| 45 | Frostwolf Advisor's Cloak (19085) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | guide |  |
| 47 | Cloak of the Cosmos (18389) | 10.9 |  |  |  | 10.9 | 9.7 | 9.8 | guide |  |
| 48 | Runecloth Cloak (13860) | 10.5 |  |  |  | 10.5 | 9.7 | 9.9 | guide |  |
| 56 | Cloak of Flames (3475) | 2.2 |  |  |  | 2.2 | 8.8 | 0.0 | guide |  |
| 87 | Mageflame Cloak (13007) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | guide |  |

## chest (33 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 34.2 |  |  |  | 34.2 | 46.0 | 29.0 | top, current |  |
| 2 | Demonheart Robes (280883) | 28.5 |  |  | 5.1 | 33.6 | 45.9 | 27.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Robe of the Void (14153) | 42.4 |  |  |  | 42.4 | 40.8 | 41.9 | top, guide: unmodelled use |  |
| 4 | Vest of Unshackled Beasts (278541) | 39.3 |  |  |  | 39.3 | 37.1 | 37.6 | top, conditional |  |
| 5 | Robes of Dark Summons (280057) | 21.9 |  |  |  | 21.9 | 33.4 | 18.0 | top, guide |  |
| 6 | Robe of Winter Night (14136) | 33.1 |  |  |  | 33.1 | 31.4 | 32.2 | top, guide |  |
| 7 | Darlissa's Embrace (278964) | 32.4 |  |  |  | 32.4 | 31.9 | 32.6 | top |  |
| 8 | Alanna's Embrace (13314) | 32.3 |  |  |  | 32.3 | 30.5 | 30.8 | top, guide |  |
| 9 | The Postmaster's Tunic (13388) | 23.9 |  |  | 6.5 | 30.5 | 27.6 | 28.2 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 29.6 |  |  |  | 29.6 | 28.8 | 29.7 | top |  |
| 11 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 29.6 |  |  |  | 29.6 | 28.8 | 29.7 | top |  |
| 12 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 29.6 |  |  |  | 29.6 | 28.8 | 29.7 | top, guide |  |
| 13 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 29.6 |  |  |  | 29.6 | 28.8 | 29.7 | top |  |
| 14 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 29.6 |  |  |  | 29.6 | 28.8 | 29.7 | top |  |
| 15 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 29.6 |  |  |  | 29.6 | 28.8 | 29.7 | top |  |
| 16 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 17 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 18 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 19 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 20 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 21 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 22 | Robe of Everlasting Night (18385) | 28.4 |  |  |  | 28.4 | 26.3 | 27.1 | guide |  |
| 23 | Deathmist Robe (226906) | 23.8 |  |  | 3.6 | 27.4 | 24.1 | 24.7 | set partner |  |
| 30 | Magister's Robes (16688) | 21.3 |  |  | 5.1 | 26.4 | 23.3 | 23.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Felcloth Robe (14106) | 26.0 |  |  |  | 26.0 | 25.3 | 26.1 | guide |  |
| 38 | Necropile Robe (14626) | 18.9 |  |  | 5.3 | 24.2 | 21.7 | 22.4 | guide |  |
| 44 | Robes of the Royal Crown (11924) | 23.4 |  |  |  | 23.4 | 21.1 | 21.8 | guide |  |
| 50 | Devout Robe (16690) | 16.7 |  |  | 5.1 | 21.8 | 18.3 | 18.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Luxurious Smoking Jacket (276394) | 20.8 |  |  |  | 20.8 | 19.2 | 19.4 | guide |  |
| 59 | Dreadmist Robe (16700) | 12.3 |  |  | 5.1 | 17.4 | 14.9 | 15.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Ironweave Robe (22301) | 8.6 |  |  | 5.1 | 13.7 | 12.7 | 12.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Robes of Fiery Devastation (279266) | 11.9 |  |  |  | 11.9 | 10.1 | 9.9 | guide |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 23.0 |  |  |  | 23.0 | 21.8 | 22.1 | top, current |  |
| 2 | Dryad's Wrist Bindings (19595) | 22.7 |  |  |  | 22.7 | 20.9 | 21.6 | top, guide |  |
| 3 | Moonwake Bands (278210) | 16.9 |  |  |  | 16.9 | 21.9 | 13.9 | top |  |
| 4 | Dryad's Wrist Bindings (19596) | 20.1 |  |  |  | 20.1 | 18.6 | 19.3 | top |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 8 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 9 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 10 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top, guide |  |
| 11 | Necropile Cuffs (14629) | 9.6 |  |  | 5.3 | 14.9 | 13.6 | 13.8 | top, guide |  |
| 12 | Deathmist Bracers (226907) | 11.3 |  |  | 3.6 | 14.9 | 13.9 | 14.0 | top, guide |  |
| 13 | Sublime Wristguards (18497) | 14.7 |  |  |  | 14.7 | 13.1 | 13.5 | top, guide |  |
| 14 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 15 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 16 | Dreadmist Bracers (16703) | 8.9 |  |  | 5.1 | 14.0 | 12.6 | 12.8 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Shackles of Lost Sisters (278505) | 14.0 |  |  |  | 14.0 | 12.2 | 13.1 | top |  |
| 18 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 13.7 |  |  |  | 13.7 | 13.3 | 13.8 | top |  |
| 19 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 13.7 |  |  |  | 13.7 | 13.3 | 13.8 | top |  |
| 20 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 13.7 |  |  |  | 13.7 | 13.3 | 13.8 | top |  |
| 21 | Black Court Bindings (279047) | 6.6 |  |  |  | 6.6 | 13.2 | 4.4 | top, guide |  |
| 22 | Runecloth Cuffs (254123) | 12.9 |  |  |  | 12.9 | 11.9 | 12.1 | guide |  |
| 23 | Devout Bracers (16697) | 7.8 |  |  | 5.1 | 12.9 | 11.1 | 11.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Magister's Bindings (16683) | 7.7 |  |  | 5.1 | 12.9 | 11.3 | 11.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Netherpearl Cuffs (254067) | 12.6 |  |  |  | 12.6 | 11.3 | 11.7 | guide |  |
| 29 | Ironweave Bracers (22313) | 3.9 |  |  | 5.1 | 9.0 | 11.7 | 7.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Cultist's Cuffs (284104) | 11.5 |  |  |  | 11.5 | 10.4 | 11.0 | guide |  |
| 31 | Manacle Cuffs (11962) | 11.2 |  |  |  | 11.2 | 10.0 | 10.0 | guide |  |
| 33 | Funeral Cuffs (12626) | 10.0 |  |  |  | 10.0 | 8.9 | 8.9 | guide |  |
| 36 | Nethergeld Cuffs (254061) | 9.2 |  |  |  | 9.2 | 8.0 | 8.3 | guide |  |
| 37 | Aristocratic Cuffs (12546) | 8.7 |  |  |  | 8.7 | 7.5 | 7.5 | guide |  |
| 38 | Earthenweave Cuffs (254131) | 8.4 |  |  |  | 8.4 | 7.1 | 7.7 | guide |  |
| 39 | Wyrmthalak's Shackles (13958) | 8.3 |  |  |  | 8.3 | 6.5 | 7.3 | guide |  |
| 42 | Magiskull Cuffs (13107) | 6.0 |  |  |  | 6.0 | 4.7 | 4.6 | guide |  |
| 43 | Netherflame Cuffs (254065) | 5.0 |  |  |  | 5.0 | 3.9 | 4.0 | guide |  |

## hands (30 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 40.3 |  |  |  | 40.3 | 39.9 | 39.2 | top, current |  |
| 2 | Demonheart Gloves (280888) | 28.2 |  |  | 5.1 | 33.3 | 32.6 | 32.1 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Mirewoven Mitts (278413) | 27.4 |  |  |  | 27.4 | 32.8 | 23.1 | top |  |
| 4 | Demonheart Gloves (273941) | 24.5 |  |  | 5.1 | 29.7 | 29.3 | 28.7 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Grips of Tortured Worlds (278923) | 28.4 |  |  |  | 28.4 | 29.5 | 27.8 | top |  |
| 6 | Deathmist Wraps (226911) | 17.8 |  |  | 3.6 | 21.4 | 26.9 | 18.2 | top, guide |  |
| 7 | Sandworm Skin Gloves (20716) | 24.8 |  |  |  | 24.8 | 23.9 | 24.5 | top |  |
| 8 | Hands of Power (13253) | 24.0 |  |  |  | 24.0 | 22.0 | 22.8 | top, guide |  |
| 9 | Felcloth Gloves (18407) | 23.8 |  |  |  | 23.8 | 23.2 | 23.9 | top, guide |  |
| 10 | Gloves of Flourishing Grace (278407) | 22.3 |  |  |  | 22.3 | 22.0 | 21.3 | top |  |
| 11 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top, guide |  |
| 12 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top |  |
| 13 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 14 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 15 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 19.5 |  |  |  | 19.5 | 19.0 | 19.6 | top |  |
| 16 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 19.5 |  |  |  | 19.5 | 19.0 | 19.6 | top |  |
| 17 | Earth Warder's Gloves (21318) | 18.8 |  |  |  | 18.8 | 18.3 | 18.9 | top, guide |  |
| 18 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 18.8 |  |  |  | 18.8 | 18.3 | 18.9 | top |  |
| 19 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 18.8 |  |  |  | 18.8 | 18.3 | 18.9 | top |  |
| 20 | Mana Shaping Handwraps (22256) | 18.6 |  |  |  | 18.6 | 16.7 | 17.3 | top, guide |  |
| 21 | Black Gloves (254101) | 18.5 |  |  |  | 18.5 | 16.5 | 17.1 | guide |  |
| 23 | Magister's Gloves (16684) | 13.1 |  |  | 5.1 | 18.2 | 15.5 | 16.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Compound Gloves (287018) | 11.6 |  |  |  | 11.6 | 18.0 | 9.4 | top |  |
| 25 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 17.3 |  |  |  | 17.3 | 16.9 | 17.4 | top |  |
| 26 | Dreadmist Wraps (16705) | 7.5 |  |  | 5.1 | 12.6 | 17.1 | 8.7 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Raider Handwraps (272097) | 16.3 |  |  |  | 16.3 | 14.2 | 14.1 | guide |  |
| 34 | Devout Gloves (16692) | 10.4 |  |  | 5.1 | 15.5 | 12.8 | 13.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Gloves of Shadowy Mist (18306) | 15.0 |  |  |  | 15.0 | 13.7 | 14.3 | guide |  |
| 43 | Ironweave Gloves (22304) | 7.2 |  |  | 5.1 | 12.3 | 11.6 | 11.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Inferno Gloves (18408) | 7.5 |  |  |  | 7.5 | 6.8 | 6.8 | guide |  |

## waist (31 of 323 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 31.2 |  |  |  | 31.2 | 35.8 | 27.4 | top, current |  |
| 2 | Belt of the Archmage (18405) | 31.6 |  |  |  | 31.6 | 30.9 | 30.4 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 22.9 |  |  | 3.1 | 26.0 | 26.2 | 25.7 | top, guide |  |
| 4 | Defiance Waistcord (278986) | 25.4 |  |  |  | 25.4 | 23.1 | 23.2 | top |  |
| 5 | Belt of Restorative Gales (278272) | 24.7 |  |  |  | 24.7 | 21.5 | 22.4 | top |  |
| 6 | Magician's Cord (272393) | 24.6 |  |  |  | 24.6 | 22.5 | 22.7 | top, guide |  |
| 7 | Webwoven Sash (278659) | 18.9 |  |  |  | 18.9 | 24.1 | 15.5 | top, guide |  |
| 8 | Cincture of Possession (278428) | 24.1 |  |  |  | 24.1 | 22.7 | 22.9 | top |  |
| 9 | Deathmist Belt (226905) | 18.3 |  |  | 3.6 | 21.9 | 19.9 | 20.3 | top, guide |  |
| 10 | Ban'thok Sash (11662) | 15.9 |  |  |  | 15.9 | 21.6 | 13.0 | top, guide |  |
| 11 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top, guide |  |
| 12 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 13 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 14 | Dreadmist Belt (16702) | 15.1 |  |  | 5.1 | 20.2 | 18.1 | 18.5 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Magister's Belt (16685) | 14.5 |  |  | 5.1 | 19.6 | 18.0 | 17.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 19.5 |  |  |  | 19.5 | 19.0 | 19.6 | top |  |
| 17 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 19.5 |  |  |  | 19.5 | 19.0 | 19.6 | top |  |
| 18 | Frostwolf Cloth Belt (19090) | 18.9 |  |  |  | 18.9 | 17.8 | 18.1 | top, guide |  |
| 19 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 18.8 |  |  |  | 18.8 | 18.3 | 18.9 | top |  |
| 20 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 18.8 |  |  |  | 18.8 | 18.3 | 18.9 | top |  |
| 21 | Defiler's Cloth Girdle (20165) | 18.3 |  |  |  | 18.3 | 18.6 | 18.0 | top |  |
| 23 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 17.3 |  |  |  | 17.3 | 16.9 | 17.4 | top |  |
| 25 | Dustfeather Sash (12589) | 17.0 |  |  |  | 17.0 | 15.7 | 15.7 | guide |  |
| 26 | Devout Belt (16696) | 11.8 |  |  | 5.1 | 16.9 | 14.4 | 14.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Black Waistcord (254087) | 16.9 |  |  |  | 16.9 | 15.9 | 16.2 | guide |  |
| 31 | Thuzadin Sash (18740) | 16.2 |  |  |  | 16.2 | 13.8 | 14.4 | guide |  |
| 32 | Wisdom of the Timbermaw (19047) | 15.7 |  |  |  | 15.7 | 13.5 | 14.0 | guide |  |
| 33 | Satyrmane Sash (17755) | 15.5 |  |  |  | 15.5 | 14.4 | 14.7 | guide |  |
| 35 | Valconian Sash (12083) | 14.5 |  |  |  | 14.5 | 14.2 | 14.6 | guide |  |
| 37 | Oddly Magical Belt (18475) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | guide |  |
| 40 | Ironweave Belt (22306) | 7.2 |  |  | 5.1 | 12.3 | 11.6 | 11.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (33 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 47.4 |  |  |  | 47.4 | 51.8 | 44.0 | top, current |  |
| 2 | Dreadspun Legwraps (278934) | 33.6 |  |  |  | 33.6 | 43.3 | 29.6 | top |  |
| 3 | Wildweave Pants (278389) | 33.9 |  |  |  | 33.9 | 42.5 | 28.8 | top, guide |  |
| 4 | Demonheart Leggings (280886) | 30.9 |  |  | 5.1 | 36.0 | 41.3 | 30.6 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Moonscribe Trousers (278520) | 35.6 |  |  |  | 35.6 | 39.4 | 30.9 | top |  |
| 6 | Demonheart Leggings (273940) | 27.7 |  |  | 5.1 | 32.8 | 37.2 | 28.2 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 7 | Outrider's Silk Leggings (22747) | 32.1 |  |  |  | 32.1 | 29.1 | 30.0 | top, guide |  |
| 8 | Leggings of Torment (22342) | 30.1 |  |  |  | 30.1 | 28.3 | 29.0 | top, guide |  |
| 9 | Deathmist Leggings (226910) | 21.3 |  |  | 3.6 | 24.9 | 29.9 | 21.3 | top, guide |  |
| 10 | Skyshroud Leggings (13170) | 29.8 |  |  |  | 29.8 | 28.3 | 29.0 | top, guide |  |
| 11 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top, guide |  |
| 12 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 13 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 28.9 |  |  |  | 28.9 | 28.1 | 29.0 | top |  |
| 14 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 28.1 |  |  |  | 28.1 | 27.4 | 28.3 | top |  |
| 15 | Legwraps of Gathering Flame (278970) | 27.6 |  |  |  | 27.6 | 27.0 | 26.4 | top |  |
| 16 | Lucid Slumber Leggings (278448) | 27.2 |  |  |  | 27.2 | 23.4 | 24.4 | top |  |
| 17 | The Postmaster's Trousers (13389) | 20.4 |  |  | 6.5 | 27.0 | 23.6 | 24.3 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 18 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 26.7 |  |  |  | 26.7 | 26.0 | 26.8 | top |  |
| 19 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 26.7 |  |  |  | 26.7 | 26.0 | 26.8 | top |  |
| 20 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 26.0 |  |  |  | 26.0 | 25.3 | 26.1 | top |  |
| 21 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 26.0 |  |  |  | 26.0 | 25.3 | 26.1 | top |  |
| 22 | Ghostweave Pants (14144) | 25.3 |  |  |  | 25.3 | 22.6 | 24.0 | guide |  |
| 23 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 24.5 |  |  |  | 24.5 | 23.9 | 24.7 | top |  |
| 24 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 24.5 |  |  |  | 24.5 | 23.9 | 24.7 | top |  |
| 25 | Spiritshroud Leggings (12965) | 24.3 |  |  |  | 24.3 | 21.0 | 21.9 | guide |  |
| 26 | Magister's Leggings (16687) | 16.5 |  |  | 5.1 | 21.6 | 24.0 | 16.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Dreadmist Leggings (16699) | 18.4 |  |  | 5.1 | 23.5 | 20.0 | 20.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Spellshock Leggings (9484) | 23.2 |  |  |  | 23.2 | 21.9 | 22.4 | guide |  |
| 31 | Felcloth Pants (14107) | 23.0 |  |  |  | 23.0 | 21.6 | 22.1 | guide |  |
| 35 | Devout Skirt (16694) | 15.7 |  |  | 5.1 | 20.8 | 17.0 | 17.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Necropile Leggings (14632) | 15.0 |  |  | 5.3 | 20.3 | 17.5 | 18.0 | guide |  |
| 39 | Threadbare Trousers (18346) | 19.6 |  |  |  | 19.6 | 19.2 | 19.7 | guide |  |
| 42 | Ironweave Pants (22303) | 7.4 |  |  | 5.1 | 12.5 | 18.1 | 9.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 35.5 |  |  |  | 35.5 | 42.1 | 31.2 | top, current |  |
| 2 | Demonheart Boots (280889) | 22.2 |  |  | 5.1 | 27.3 | 25.7 | 26.0 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Boots (273943) | 19.8 |  |  | 5.1 | 24.9 | 23.4 | 23.7 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Footpads of Final Judgment (278976) | 24.6 |  |  |  | 24.6 | 22.8 | 23.1 | top, conditional |  |
| 5 | Footwraps of Serenity (278455) | 24.1 |  |  |  | 24.1 | 21.9 | 22.0 | top |  |
| 6 | Footwraps of the Fallen Watch (278254) | 23.0 |  |  |  | 23.0 | 20.3 | 21.1 | top, conditional |  |
| 7 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top |  |
| 8 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top, guide |  |
| 9 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 21.6 |  |  |  | 21.6 | 21.1 | 21.8 | top |  |
| 10 | Sayaadstep Sandals (278556) | 21.6 |  |  |  | 21.6 | 18.3 | 18.8 | top |  |
| 11 | Necropile Boots (14631) | 16.0 |  |  | 5.3 | 21.3 | 19.3 | 19.9 | top, guide |  |
| 12 | Omnicast Boots (11822) | 21.3 |  |  |  | 21.3 | 20.0 | 20.4 | top, guide |  |
| 13 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 14 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 15 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 16 | Dragonrider Boots (18102) | 21.0 |  |  |  | 21.0 | 19.4 | 19.7 | top, guide |  |
| 17 | The Postmaster's Treads (13391) | 13.9 |  |  | 6.5 | 20.4 | 18.5 | 18.8 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 18 | Deathmist Sandals (226908) | 16.7 |  |  | 3.6 | 20.3 | 17.9 | 18.5 | top, guide |  |
| 19 | Venomspew Footpads (275606) | 20.0 |  |  |  | 20.0 | 18.7 | 19.5 | top, guide |  |
| 20 | Magister's Boots (16682) | 14.8 |  |  | 5.1 | 19.9 | 17.2 | 17.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 18.8 |  |  |  | 18.8 | 18.3 | 18.9 | top |  |
| 22 | Black Sandals (254113) | 17.6 |  |  |  | 17.6 | 16.6 | 16.9 | guide |  |
| 25 | Kayser's Boots of Precision (22231) | 11.9 |  |  |  | 11.9 | 17.2 | 8.3 | guide |  |
| 26 | Ironweave Boots (22311) | 6.0 |  |  | 5.1 | 11.1 | 17.0 | 8.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Dreadmist Sandals (16704) | 11.7 |  |  | 5.1 | 16.8 | 15.0 | 15.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Defiler's Cloth Boots (20159) | 13.1 |  |  | 3.1 | 16.1 | 15.3 | 15.5 | guide |  |
| 34 | Maleki's Footwraps (18735) | 16.1 |  |  |  | 16.1 | 15.0 | 15.3 | guide |  |
| 36 | Ghostweave Boots (254129) | 15.7 |  |  |  | 15.7 | 13.9 | 14.8 | guide |  |
| 37 | Devout Sandals (16691) | 9.6 |  |  | 5.1 | 14.7 | 12.0 | 12.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ogreseer Tower Boots (13282) | 14.3 |  |  |  | 14.3 | 11.7 | 12.3 | guide |  |
| 53 | Stormcloth Boots (10039) | 6.8 |  |  |  | 6.8 | 6.7 | 6.9 | guide: set not in the sim |  |
| 56 | Fiery Sandals (254111) | 5.8 |  |  |  | 5.8 | 5.1 | 5.1 | guide |  |
| 60 | Fire Striders (13369) | 4.6 |  |  |  | 4.6 | 4.0 | 4.3 | guide |  |

## finger (33 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 22.8 |  |  |  | 22.8 | 29.9 | 19.6 | top, current |  |
| 2 | Warden's Signet of Brilliance (275982) | 24.3 |  |  |  | 24.3 | 24.7 | 24.4 | top, current |  |
| 3 | Band of the Bound Wyrm (278395) | 15.7 |  |  |  | 15.7 | 24.0 | 12.9 | top, guide |  |
| 4 | Watcher's Signet of Brilliance (275977) | 21.7 |  |  |  | 21.7 | 22.2 | 21.8 | top, guide |  |
| 5 | The Postmaster's Seal (13392) | 14.0 |  |  | 6.5 | 20.6 | 18.8 | 19.5 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Channeler's Ring (272406) | 14.8 |  |  |  | 14.8 | 20.2 | 11.5 | top, guide |  |
| 7 | Eye of Orgrimmar (12545) | 20.1 |  |  |  | 20.1 | 19.2 | 19.6 | top, guide |  |
| 8 | Ring of Violet Diamonds (278921) | 19.7 |  |  |  | 19.7 | 18.6 | 19.0 | top |  |
| 9 | Rune Band of Wizardry (22339) | 13.3 |  |  |  | 13.3 | 19.7 | 11.2 | top, guide |  |
| 10 | Don Mauricio's Band of Domination (22433) | 18.3 |  |  |  | 18.3 | 18.9 | 18.4 | top, guide |  |
| 11 | Maiden's Circle (13001) | 18.8 |  |  |  | 18.8 | 17.2 | 17.8 | top, guide |  |
| 12 | Dragonslayer's Signet (18403) | 18.7 |  |  |  | 18.7 | 18.6 | 17.9 | top |  |
| 13 | Don Julio's Band (19325) | 11.1 |  |  |  | 11.1 | 18.6 | 8.9 | top, guide |  |
| 14 | Tracker's Signet of Brilliance (275973) | 17.4 |  |  |  | 17.4 | 18.1 | 17.5 | top, guide |  |
| 15 | Jereman's Bauble (275738) | 17.8 |  |  |  | 17.8 | 15.9 | 16.4 | top, guide |  |
| 16 | Band of the Damned (276073) | 17.6 |  |  |  | 17.6 | 15.8 | 16.3 | top, guide |  |
| 17 | Astraea's Promise (278498) | 17.1 |  |  |  | 17.1 | 14.5 | 15.3 | top |  |
| 18 | Ring of Last Light (278311) | 10.6 |  |  |  | 10.6 | 16.8 | 8.9 | top |  |
| 19 | Initiate's Signet of Brilliance (275969) | 15.7 |  |  |  | 15.7 | 16.4 | 15.8 | top, guide |  |
| 20 | Don Rodrigo's Band (21563) | 14.5 |  |  |  | 14.5 | 15.5 | 14.6 | top, guide |  |
| 21 | Nighthunt Signet (278547) | 14.8 |  |  |  | 14.8 | 13.9 | 14.2 | top |  |
| 22 | Votive Ring (278519) | 14.6 |  |  |  | 14.6 | 12.4 | 13.0 | top |  |
| 23 | Ring of Feral Hunger (279512) | 14.6 |  |  |  | 14.6 | 13.6 | 13.8 | top |  |
| 24 | Darkened Apotheosis Signet (280213) | 14.3 |  |  |  | 14.3 | 13.3 | 13.6 | top |  |
| 26 | Blood of the Martyr (17045) | 13.8 |  |  |  | 13.8 | 12.8 | 13.0 | top, guide |  |
| 29 | Gloomrunner's Ring (278426) | 3.3 |  |  |  | 3.3 | 13.3 | 0.0 | guide |  |
| 30 | Advisor's Ring (19518) | 13.3 |  |  |  | 13.3 | 12.0 | 12.6 | guide |  |
| 33 | Loop of Lingering Echoes (278433) | 12.0 |  |  |  | 12.0 | 12.3 | 11.4 | conditional |  |
| 34 | Ring of Demonic Guile (18314) | 7.0 |  |  |  | 7.0 | 12.0 | 3.2 | guide |  |
| 39 | Runed Ring of Intellect (862, suffix 214) | 10.9 |  |  |  | 10.9 | 9.7 | 9.8 | guide |  |
| 50 | Blessed Band of Light (272407) | 9.8 |  |  |  | 9.8 | 8.7 | 9.3 | guide |  |
| 82 | Flaming Band of Intellect (12926, suffix 176) | 6.7 |  |  |  | 6.7 | 5.9 | 5.9 | guide |  |
| 122 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (71 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 2.6 | 8.6 |  |  | 11.2 | 19.2 | 8.6 | top, guide |  |
| 2 | Weakness Analyzer (272438) | 15.4 | 1.6 |  |  | 17.0 | 16.6 | 17.1 | top, current | yes |
| 3 | Royal Seal of Eldre'Thalas (18467) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 4 | Blackhand's Breadth (13965) | 8.9 | 4.6 |  |  | 13.5 | 14.3 | 13.5 | top, conditional |  |
| 5 | Infernal Lasso (219345) | 6.8 | 6.6 |  |  | 13.4 | 13.3 | 13.5 | top |  |
| 6 | Cannonball Runner (13382) | 1.1 | 8.5 |  |  | 9.6 | 13.0 | 8.5 | top, current | yes |
| 7 | Inverted Stopwatch (278975) | 12.3 |  |  |  | 12.3 | 9.4 | 12.9 | top |  |
| 8 | Briarwood Reed (12930) | 12.8 |  |  |  | 12.8 | 12.5 | 12.9 | top, guide |  |
| 9 | Jewel of the Guard Captain (270225) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top, conditional |  |
| 10 | Eye of the Beast (13968) | 8.9 | 1.6 |  |  | 10.5 | 11.4 | 10.6 | top, guide |  |
| 11 | Left Tusk of Umbrinoth (278990) | 2.4 |  |  |  | 2.4 | 9.7 | 0.0 | top, conditional |  |
| 12 | Zarla's Snack Pouch (276744) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top |  |
| 13 | Chained Essence of Eranikus (10455) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | top, conditional |  |
| 14 | Draconic Infused Emblem (22268) | 0.0 | 9.1 |  |  | 9.1 | 9.1 | 9.1 | top, guide |  |
| 15 | Smolderweb's Eye (13213) | 2.2 |  |  |  | 2.2 | 8.8 | 0.0 | top, guide |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, conditional |  |
| 17 | Second Wind (11819) | 4.3 | 3.6 |  |  | 7.9 | 7.8 | 7.9 | top, guide |  |
| 18 | Smokey's Lighter (13171) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top, conditional |  |
| 19 | Serenity Field (272439) | 6.0 | 0.7 |  |  | 6.7 | 6.5 | 6.7 | top |  |
| 20 | Rune of the Guard Captain (19120) | 1.5 |  |  |  | 1.5 | 6.2 | 0.0 | top, guide |  |
| 21 | Everlook Pathcarver (274759) | 0.0 | 6.2 |  |  | 6.2 | 6.2 | 6.2 | top |  |
| 22 | Barov Peasant Caller (14022) | 0.0 | 5.3 |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 23 | Uther's Strength (11302) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | top |  |
| 25 | Pimgib's Collar (18354) | 4.8 |  |  |  | 4.8 | 2.6 | 3.1 | guide |  |
| 26 | Everlook Delivery Bot (274760) | 0.0 | 4.8 |  |  | 4.8 | 4.8 | 4.8 | guide |  |
| 31 | Ankh of Life (1713) | 1.9 |  |  |  | 1.9 | 0.5 | 1.0 | unvalued: unmodelled use |  |
| 34 | Golden Banana (270226) | 0.0 | 1.5 |  |  | 1.5 | 1.5 | 1.5 | conditional |  |
| 38 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 70 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 71 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 110 | Seed of Eternity (278208) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 111 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 113 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 121 | Flamebreak Talisman (280071) | 0.0 | -0.5 |  |  | -0.5 | -0.5 | -0.5 | conditional |  |

## mainhand (47 of 617 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 108.1 | 4.4 |  |  | 112.6 | 110.8 | 111.5 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 110.2 |  |  |  | 110.2 | 101.4 | 108.6 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 98.2 |  |  |  | 98.2 | 97.0 | 97.4 | top, top two-hand, guide |  |
| 4 | Eventide Blade (278221) | 92.6 |  |  |  | 92.6 | 91.4 | 93.0 | top, top one-hand, current | yes |
| 5 | Astralthorn Dagger (278454) | 87.1 |  |  |  | 87.1 | 85.1 | 87.5 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 81.5 |  |  |  | 81.5 | 85.8 | 79.1 | top, top one-hand |  |
| 7 | Mindfang (20214) | 84.1 |  |  |  | 84.1 | 83.0 | 84.5 | top, top one-hand, guide |  |
| 8 | Headmaster's Charge (13937) | 80.0 | 3.4 |  |  | 83.4 | 79.3 | 82.3 | top, top two-hand, guide |  |
| 9 | Rod of the Ogre Magi (18534) | 79.1 |  |  |  | 79.1 | 75.8 | 77.0 | top, top two-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 77.2 |  |  |  | 77.2 | 72.8 | 74.7 | top, top two-hand |  |
| 11 | Stoneflower Staff (18353) | 77.1 |  |  |  | 77.1 | 74.7 | 75.4 | top, top two-hand, guide |  |
| 12 | Gallowsbough (278664) | 76.6 |  |  |  | 76.6 | 74.3 | 74.3 | top, top two-hand |  |
| 13 | Felbrand (278985) | 74.2 |  |  |  | 74.2 | 71.3 | 75.9 | top, top one-hand |  |
| 14 | Lord Valthalak's Staff of Command (22335) | 71.0 |  |  |  | 71.0 | 74.7 | 67.4 | top, top two-hand, guide |  |
| 15 | Staff of Sorrow (280082) | 68.2 |  |  |  | 68.2 | 73.4 | 62.4 | top, top two-hand, guide |  |
| 16 | Whiteout Staff (19101) | 72.0 |  |  |  | 72.0 | 68.6 | 70.2 | top, top two-hand, guide |  |
| 17 | Trindlehaven Staff (13161) | 70.5 |  |  |  | 70.5 | 65.8 | 67.6 | top, top two-hand, guide |  |
| 18 | Witchblade (13964) | 68.8 |  |  |  | 68.8 | 66.8 | 68.5 | top, top one-hand, guide |  |
| 19 | Dancing Sliver (15854) | 66.8 |  |  |  | 66.8 | 61.3 | 64.0 | top |  |
| 20 | Grove Subjugator's Blade (287034) | 65.4 |  |  |  | 65.4 | 65.9 | 66.5 | top one-hand, top, guide |  |
| 21 | Darkspear Insurgent's Spellblade (272083) | 66.1 |  |  |  | 66.1 | 63.3 | 65.2 | top, top one-hand, guide |  |
| 24 | Blade of the New Moon (18372) | 63.5 |  |  |  | 63.5 | 61.8 | 63.8 | top one-hand, guide |  |
| 25 | Mind Carver (18396) | 61.5 |  |  |  | 61.5 | 60.0 | 61.8 | guide |  |
| 26 | Blade of Necromancy (22332) | 61.5 |  |  |  | 61.5 | 60.0 | 61.8 | top one-hand |  |
| 27 | Spire of the Stoneshaper (12532) | 60.6 |  |  |  | 60.6 | 58.0 | 59.5 | unvalued: unmodelled use |  |
| 28 | Inventor's Focal Sword (17719) | 60.1 |  |  |  | 60.1 | 59.7 | 60.4 | guide |  |
| 30 | Blade of Eternal Darkness (17780) | 53.0 | 7.0 |  |  | 60.0 | 58.7 | 60.2 | guide |  |
| 31 | Arbiter's Blade (11784) | 54.5 |  |  |  | 54.5 | 57.6 | 52.8 | guide |  |
| 40 | Solstice Staff of Magic (15278, suffix 990713) | 53.5 |  |  |  | 53.5 | 50.6 | 51.6 | guide |  |
| 41 | Holy War Sword of Magic (15221, suffix 990634) | 52.9 |  |  |  | 52.9 | 50.8 | 52.1 | guide |  |
| 76 | Elemental Mage Staff (944) | 31.4 |  |  |  | 31.4 | 29.5 | 29.4 | guide |  |
| 84 | Secare'alas, Edge of Shattering Skies (278461) | 2.8 |  |  |  | 2.8 | 11.5 | 0.0 | conditional |  |
| 91 | Yjn'raathma, Sword of the Still Wind (278224) | 2.4 |  |  |  | 2.4 | 9.7 | 0.0 | conditional |  |
| 94 | Ironwood Blade (279259) | 2.2 |  |  |  | 2.2 | 8.8 | 0.0 | guide |  |
| 113 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 115 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 119 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 120 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 122 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 123 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 124 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 129 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 140 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 151 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 156 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 172 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 173 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 542 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 23.9 | 15.2 |  |  | 39.2 | 36.9 | 37.6 | top, current | yes |
| 2 | Book of the Dead (13353) | 18.4 | 15.6 |  |  | 34.0 | 31.5 | 32.1 | top, guide |  |
| 3 | Therazane's Touch (19315) | 24.8 |  |  |  | 24.8 | 24.2 | 24.9 | top, guide |  |
| 4 | Tome of Shadow Force (19309) | 22.4 |  |  |  | 22.4 | 21.8 | 22.5 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 20.4 |  |  |  | 20.4 | 19.9 | 19.8 | top, guide |  |
| 6 | Spirit of Aquementas (11904) | 17.9 |  |  |  | 17.9 | 17.5 | 18.0 | top, guide |  |
| 7 | Tome of the Lost (22253) | 17.8 |  |  |  | 17.8 | 16.9 | 17.3 | top, guide |  |
| 8 | Scepter of Interminable Focus (22329) | 14.0 |  |  |  | 14.0 | 16.8 | 11.8 | top, guide |  |
| 9 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 16.6 |  |  |  | 16.6 | 16.2 | 16.7 | top, guide |  |
| 10 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 16.6 |  |  |  | 16.6 | 16.2 | 16.7 | top |  |
| 11 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 16.6 |  |  |  | 16.6 | 16.2 | 16.7 | top |  |
| 12 | Elegant Scepter of Magic (15940, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 13 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 14 | Astral Orb of Magic (15987, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 15 | Resplendent Orb of Magic (15988, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 16 | Drakestone of Shadow Wrath (10796, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 17 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 18 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.7 | 15.2 | top |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top |  |
| 22 | Globe of D'sak (13261) | 14.0 |  |  |  | 14.0 | 12.9 | 13.1 | guide |  |
| 23 | Despair's End (278405) | 14.0 |  |  |  | 14.0 | 12.8 | 12.9 | guide |  |
| 29 | Lei of the Lifegiver (19312) | 11.9 |  |  |  | 11.9 | 10.4 | 11.0 | guide |  |
| 37 | Tome of Sacrifice (18602) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | guide |  |
| 48 | Testament of Hope (13315) | 5.9 |  |  |  | 5.9 | 5.2 | 5.6 | unvalued: unmodelled use |  |
| 49 | Tome of Fiery Arcana (19311) | 4.9 |  |  |  | 4.9 | 4.8 | 4.9 | guide |  |
| 53 | Lapidis Tankard of Tidesippe (4696) | 4.2 |  |  |  | 4.2 | 2.1 | 2.7 | guide: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 14.4 |  |  |  | 14.4 | 13.6 | 13.9 | top, current |  |
| 2 | Sorrow's Reflection (278667) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | top |  |
| 3 | Bonecreeper Stylus (13938) | 11.1 |  |  |  | 11.1 | 10.6 | 10.8 | top, guide |  |
| 4 | Skul's Ghastly Touch (13396) | 10.1 |  |  |  | 10.1 | 9.8 | 10.2 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 10.1 |  |  |  | 10.1 | 9.4 | 9.6 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.9 |  |  |  | 7.9 | 7.7 | 8.0 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.9 |  |  |  | 7.9 | 7.7 | 8.0 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 7.2 |  |  |  | 7.2 | 7.0 | 7.3 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 7.2 |  |  |  | 7.2 | 7.0 | 7.3 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.8 |  |  |  | 6.8 | 6.7 | 6.9 | top, guide |  |
| 16 | Wand of Pale Light (278305) | 6.8 |  |  |  | 6.8 | 6.7 | 6.9 | top |  |
| 17 | Torch of Light (279246) | 6.8 |  |  |  | 6.8 | 5.5 | 6.1 | top, guide |  |
| 18 | Tidesong Wand (276735) | 5.8 |  |  |  | 5.8 | 6.0 | 5.5 | top, guide |  |
| 19 | Wand of Eternal Light (22254) | 5.3 |  |  |  | 5.3 | 4.3 | 4.5 | top, guide |  |
| 20 | Sparklance Wand (280031) | 5.1 |  |  |  | 5.1 | 5.1 | 4.8 | top |  |
| 21 | Satyr's Touch (287036) | 1.1 |  |  |  | 1.1 | 4.4 | 0.0 | top, guide |  |
| 22 | Noxious Shooter (17745) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | guide |  |
| 24 | Pyric Caduceus (11748) | 2.2 |  |  |  | 2.2 | 1.8 | 2.0 | guide |  |

