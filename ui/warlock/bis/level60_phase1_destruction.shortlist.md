# Shortlist: destruction

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1bfa32f57542d25718da`, in 43s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 17.4% (above 17% spell hit).

Final set: spell hit 17.4% (above 17% spell hit).

Weights per point (the six largest):

- current: Crit 9.0240, SpellHaste 7.9788, SpellPenetration 1.1489, SpellPower 0.8593, SpellDamage 0.8593, ShadowPower 0.7262
- below 17% spell hit: Hit 10.0153, Crit 8.7924, SpellHaste 7.3505, SpellPenetration 1.1150, SpellPower 0.8338, SpellDamage 0.8338
- above 17% spell hit: Crit 9.0240, SpellHaste 7.9788, SpellPenetration 1.1489, SpellPower 0.8593, SpellDamage 0.8593, ShadowPower 0.7262

## head (35 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 27.7 |  |  | 4.1 | 31.8 | 42.5 | 31.8 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Crown of the Hollow Queen (278615) | 32.5 |  |  |  | 32.5 | 42.1 | 32.5 | top, current |  |
| 3 | Spellweaver's Turban (22267) | 29.7 |  |  |  | 29.7 | 38.3 | 29.7 | top, guide |  |
| 4 | Tempestwing Circlet (278280) | 38.1 |  |  |  | 38.1 | 37.5 | 38.1 | top |  |
| 5 | Shawl of the Seventh Vision (279484) | 28.4 |  |  |  | 28.4 | 36.9 | 28.4 | top |  |
| 6 | Deathmist Mask (226909) | 21.0 |  |  | 3.5 | 24.5 | 34.6 | 24.5 | top, guide |  |
| 7 | Hood of Twisted Renewal (278247) | 33.4 |  |  |  | 33.4 | 32.5 | 33.4 | top |  |
| 8 | Nemesis Skullcap (16929) | 31.8 |  |  |  | 31.8 | 31.1 | 31.8 | top |  |
| 9 | Circlet of Preserved Moments (278940) | 30.9 |  |  |  | 30.9 | 30.8 | 30.9 | top |  |
| 10 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 29.8 |  |  |  | 29.8 | 28.8 | 29.8 | top |  |
| 11 | Crimson Felt Hat (18727) | 29.1 |  |  |  | 29.1 | 28.2 | 29.1 | top, guide |  |
| 12 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 13 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top, guide |  |
| 14 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 15 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 16 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 26.9 |  |  |  | 26.9 | 26.0 | 26.9 | top |  |
| 17 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 26.9 |  |  |  | 26.9 | 26.0 | 26.9 | top |  |
| 18 | The Postmaster's Band (13390) | 19.7 |  |  | 6.6 | 26.3 | 26.0 | 26.3 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 19 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 26.1 |  |  |  | 26.1 | 25.3 | 26.1 | top |  |
| 20 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 26.1 |  |  |  | 26.1 | 25.3 | 26.1 | top |  |
| 21 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 26.1 |  |  |  | 26.1 | 25.3 | 26.1 | top |  |
| 22 | Felcloth Hood (14111) | 24.1 |  |  |  | 24.1 | 23.6 | 24.1 | guide |  |
| 24 | Dreadmist Mask (16698) | 18.6 |  |  | 5.2 | 23.8 | 23.4 | 23.8 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Spellpower Goggles Xtreme Plus (15999) | 23.2 |  |  |  | 23.2 | 22.5 | 23.2 | guide |  |
| 26 | Brewmancer Nightcap (276877) | 22.9 |  |  |  | 22.9 | 22.4 | 22.9 | guide |  |
| 30 | Magister's Crown (16686) | 16.4 |  |  | 5.2 | 21.5 | 21.9 | 21.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Cowl of Dark Ambition (280072) | 21.7 |  |  |  | 21.7 | 21.6 | 21.7 | guide |  |
| 32 | Dreamweave Circlet (10041) | 21.6 |  |  |  | 21.6 | 20.8 | 21.6 | guide |  |
| 34 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 18.9 |  |  |  | 18.9 | 18.8 | 18.9 | guide |  |
| 36 | Devout Crown (16693) | 13.1 |  |  | 5.2 | 18.3 | 18.0 | 18.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Ironweave Cowl (22302) | 12.9 |  |  | 5.1 | 18.0 | 18.1 | 18.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Crown of Maldazzar (284065) | 17.4 |  |  |  | 17.4 | 16.9 | 17.4 | guide |  |
| 44 | Mooncloth Circlet (14140) | 16.2 |  |  |  | 16.2 | 15.1 | 16.2 | guide |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 24.6 |  |  |  | 24.6 | 35.1 | 24.6 | top, current |  |
| 2 | Shockseed Amulet (278546) | 25.4 |  |  |  | 25.4 | 24.6 | 25.4 | top |  |
| 3 | Orb of the Darkmoon (19426) | 19.7 |  |  |  | 19.7 | 18.8 | 19.7 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 9.6 |  |  |  | 9.6 | 19.5 | 9.6 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 9.0 |  |  |  | 9.0 | 18.8 | 9.0 | top |  |
| 6 | Dark Advisor's Pendant (18691) | 16.4 |  |  |  | 16.4 | 16.1 | 16.4 | top, guide |  |
| 7 | Hunter's Trophy (278980) | 0.0 |  |  |  | 0.0 | 16.0 | 0.0 | top, conditional |  |
| 8 | Whisperchain Amulet (278453) | 15.9 |  |  |  | 15.9 | 15.5 | 15.9 | top |  |
| 9 | Star of Mystaria (12103) | 2.4 |  |  |  | 2.4 | 15.2 | 2.4 | top, guide |  |
| 10 | Umbrinoth's Heart (278913) | 14.6 |  |  |  | 14.6 | 14.0 | 14.6 | top |  |
| 11 | Skywarden Pendant (278298) | 4.5 |  |  |  | 4.5 | 14.4 | 4.5 | top |  |
| 12 | Emberfury Talisman (12929) | 14.2 |  |  |  | 14.2 | 13.8 | 14.2 | top, guide |  |
| 13 | Lady Maye's Pendant (14558) | 13.8 |  |  |  | 13.8 | 14.0 | 13.8 | top |  |
| 14 | Beads of Ogre Mojo (22149) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | top, guide |  |
| 15 | Locket of Forbidden Love (279498) | 13.5 |  |  |  | 13.5 | 13.2 | 13.5 | top |  |
| 16 | Conqueror's Pendant (270126) | 13.3 |  |  |  | 13.3 | 12.9 | 13.3 | top |  |
| 17 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 13.0 | 0.0 | top |  |
| 18 | Tempest Talisman (18317) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top, guide |  |
| 19 | Archlight Talisman (15856) | 12.6 |  |  |  | 12.6 | 12.5 | 12.6 | top, guide |  |
| 20 | Demon Worshipper's Necklace (287035) | 12.5 |  |  |  | 12.5 | 12.5 | 12.5 | top, guide |  |
| 21 | Illegible Dogtags (274384) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top, guide |  |
| 22 | Museum Keeper's Chain (281636) | 11.8 |  |  |  | 11.8 | 11.7 | 11.8 | top, guide |  |
| 23 | Seed of Unreason (278271) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | top |  |
| 25 | Jeweled Amulet of Cainwyn (1443) | 10.4 |  |  |  | 10.4 | 10.2 | 10.4 | top |  |
| 26 | Frost's Whisper Pendant (281281) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 27 | Anastari Heirloom (18728) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top, guide |  |
| 32 | Courier's Clasp (279833) | 9.9 |  |  |  | 9.9 | 9.6 | 9.9 | conditional |  |
| 66 | Lei of Lilies (1315) | 1.6 |  |  |  | 1.6 | 0.9 | 1.6 | unvalued: unmodelled use |  |
| 67 | Lady Alizabeth's Pendant (13002) | 1.6 |  |  |  | 1.6 | 0.9 | 1.6 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (36 of 352 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 31.4 |  |  |  | 31.4 | 45.5 | 31.4 | top, current |  |
| 2 | Demonheart Spaulders (280882) | 26.0 |  |  | 4.1 | 30.1 | 39.8 | 30.1 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Dreamless Sky Epaulets (278441) | 22.4 |  |  |  | 22.4 | 36.4 | 22.4 | top, guide |  |
| 4 | Rugged Mantle of the Timbermaw (227808) | 35.7 |  |  |  | 35.7 | 35.1 | 35.7 | top |  |
| 5 | Demonheart Spaulders (273942) | 22.7 |  |  | 4.1 | 26.9 | 35.6 | 26.9 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 6 | Mantle of the Timbermaw (19050) | 26.6 |  |  |  | 26.6 | 26.3 | 26.6 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 23.6 |  |  |  | 23.6 | 23.7 | 23.6 | top |  |
| 8 | Argent Shoulders (19059) | 22.2 |  |  |  | 22.2 | 21.3 | 22.2 | top, guide |  |
| 9 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top |  |
| 10 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top, guide |  |
| 11 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top |  |
| 12 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top |  |
| 13 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 14 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 15 | Burial Shawl (18681) | 20.9 |  |  |  | 20.9 | 20.7 | 20.9 | top, guide |  |
| 16 | Deathmist Mantle (226912) | 16.3 |  |  | 3.5 | 19.8 | 19.8 | 19.8 | top, guide |  |
| 17 | Shroud of the Nathrezim (18720) | 19.6 |  |  |  | 19.6 | 19.2 | 19.6 | top, guide |  |
| 18 | Felcloth Shoulders (14112) | 19.4 |  |  |  | 19.4 | 18.6 | 19.4 | top, guide |  |
| 19 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top |  |
| 21 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top |  |
| 23 | Dreadmist Mantle (16701) | 12.9 |  |  | 5.2 | 18.1 | 18.1 | 18.1 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Defiler's Epaulets (20176) | 14.8 |  |  | 3.0 | 17.8 | 17.3 | 17.8 | guide |  |
| 26 | Magister's Mantle (16689) | 12.0 |  |  | 5.2 | 17.1 | 17.4 | 17.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Thuzadin Mantle (22412) | 17.0 |  |  |  | 17.0 | 17.1 | 17.0 | guide |  |
| 28 | Darkspear Shoulderpads (272103) | 16.5 |  |  |  | 16.5 | 16.9 | 16.5 | guide |  |
| 31 | Necropile Mantle (14633) | 11.2 |  |  | 4.5 | 15.7 | 15.4 | 15.7 | guide |  |
| 32 | Kentic Amice (11624) | 15.7 |  |  |  | 15.7 | 15.3 | 15.7 | guide |  |
| 33 | Soulstealer Mantle (13374) | 5.1 |  |  |  | 5.1 | 15.6 | 5.1 | guide |  |
| 34 | Ironweave Mantle (22305) | 10.3 |  |  | 5.1 | 15.4 | 15.4 | 15.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Rotgrip Mantle (17732) | 15.3 |  |  |  | 15.3 | 15.4 | 15.3 | guide |  |
| 36 | Sunderseer Mantle (13185) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | guide |  |
| 38 | Deadwalker Mantle (14538) | 14.9 |  |  |  | 14.9 | 14.7 | 14.9 | guide |  |
| 39 | Devout Mantle (16695) | 9.2 |  |  | 5.2 | 14.4 | 14.4 | 14.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Ghostweave Mantle (254127) | 14.1 |  |  |  | 14.1 | 13.2 | 14.1 | guide |  |
| 42 | Runecloth Shoulders (13867) | 13.8 |  |  |  | 13.8 | 13.8 | 13.8 | guide |  |
| 60 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 947 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 18.6 |  |  |  | 18.6 | 29.4 | 18.6 | top, current |  |
| 2 | Decayer's Drape (278270) | 19.5 |  |  |  | 19.5 | 28.9 | 19.5 | top |  |
| 3 | Arcanoweave Cloak (272411) | 15.6 |  |  |  | 15.6 | 25.4 | 15.6 | top, guide |  |
| 4 | Drape of the Black March (278917) | 22.7 |  |  |  | 22.7 | 22.2 | 22.7 | top |  |
| 5 | Sapphiron Drape (17078) | 22.5 |  |  |  | 22.5 | 22.2 | 22.5 | top |  |
| 6 | Cloak of Wild Majesty (280205) | 20.9 |  |  |  | 20.9 | 19.4 | 20.9 | top |  |
| 7 | Fel Cape (279269) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top, guide |  |
| 8 | Eskhandar's Pelt (18204) | 9.0 |  |  |  | 9.0 | 18.8 | 9.0 | top, conditional |  |
| 9 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 15.8 |  |  |  | 15.8 | 14.7 | 15.8 | top, guide |  |
| 10 | Master's Cloak of Magic (10249, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top, guide |  |
| 11 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 12 | Masterwork Cape of Magic (10267, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 13 | Supreme Cape of Magic (15437, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 14 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 15 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 16 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 17 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 18 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 19 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 20 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 21 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 23 | Amplifying Cloak (18350) | 14.4 |  |  |  | 14.4 | 13.4 | 14.4 | guide |  |
| 24 | Hide of the Wild (18510) | 14.3 |  |  |  | 14.3 | 14.2 | 14.3 | top, guide |  |
| 25 | Spritecaster Cape (11623) | 14.0 |  |  |  | 14.0 | 13.6 | 14.0 | guide |  |
| 37 | Shroud of the Exile (15421) | 13.4 |  |  |  | 13.4 | 13.0 | 13.4 | guide |  |
| 39 | Deep Woodlands Cloak (19121) | 12.4 |  |  |  | 12.4 | 12.3 | 12.4 | guide |  |
| 45 | Frostwolf Advisor's Cloak (19085) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | guide |  |
| 48 | Cloak of Flames (3475) | 0.0 |  |  |  | 0.0 | 10.0 | 0.0 | guide |  |
| 53 | Runecloth Cloak (13860) | 9.6 |  |  |  | 9.6 | 9.5 | 9.6 | guide |  |
| 55 | Cloak of the Cosmos (18389) | 9.2 |  |  |  | 9.2 | 9.4 | 9.2 | guide |  |
| 81 | Mageflame Cloak (13007) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | guide |  |

## chest (34 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 28.6 |  |  |  | 28.6 | 48.1 | 28.6 | top, current |  |
| 2 | Demonheart Robes (280883) | 22.0 |  |  | 4.1 | 26.1 | 47.0 | 26.1 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Robe of the Void (14153) | 41.6 |  |  |  | 41.6 | 40.6 | 41.6 | top, guide: unmodelled use |  |
| 4 | Vest of Unshackled Beasts (278541) | 36.8 |  |  |  | 36.8 | 36.4 | 36.8 | top, conditional |  |
| 5 | Robes of Dark Summons (280057) | 18.0 |  |  |  | 18.0 | 35.5 | 18.0 | top, guide |  |
| 6 | Darlissa's Embrace (278964) | 32.7 |  |  |  | 32.7 | 31.7 | 32.7 | top |  |
| 7 | Robe of Winter Night (14136) | 31.8 |  |  |  | 31.8 | 31.2 | 31.8 | top, guide |  |
| 8 | Alanna's Embrace (13314) | 30.1 |  |  |  | 30.1 | 29.8 | 30.1 | top, guide |  |
| 9 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 29.8 |  |  |  | 29.8 | 28.8 | 29.8 | top |  |
| 10 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 29.8 |  |  |  | 29.8 | 28.8 | 29.8 | top |  |
| 11 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 29.8 |  |  |  | 29.8 | 28.8 | 29.8 | top, guide |  |
| 12 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 29.8 |  |  |  | 29.8 | 28.8 | 29.8 | top |  |
| 13 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 29.8 |  |  |  | 29.8 | 28.8 | 29.8 | top |  |
| 14 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 29.8 |  |  |  | 29.8 | 28.8 | 29.8 | top |  |
| 15 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 16 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 17 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 18 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 19 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 20 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 21 | The Postmaster's Tunic (13388) | 21.1 |  |  | 6.6 | 27.7 | 27.3 | 27.7 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 26 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 26.9 |  |  |  | 26.9 | 26.0 | 26.9 | top |  |
| 28 | Robe of Everlasting Night (18385) | 26.7 |  |  |  | 26.7 | 26.1 | 26.7 | guide |  |
| 31 | Felcloth Robe (14106) | 26.1 |  |  |  | 26.1 | 25.3 | 26.1 | guide |  |
| 36 | Deathmist Robe (226906) | 20.6 |  |  | 3.5 | 24.1 | 23.6 | 24.1 | set partner |  |
| 41 | Magister's Robes (16688) | 17.6 |  |  | 5.2 | 22.8 | 22.7 | 22.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Robes of the Royal Crown (11924) | 21.6 |  |  |  | 21.6 | 20.9 | 21.6 | guide |  |
| 47 | Necropile Robe (14626) | 16.9 |  |  | 4.5 | 21.4 | 20.8 | 21.4 | guide |  |
| 51 | Luxurious Smoking Jacket (276394) | 18.8 |  |  |  | 18.8 | 18.7 | 18.8 | guide |  |
| 52 | Devout Robe (16690) | 13.1 |  |  | 5.2 | 18.3 | 18.0 | 18.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Dreadmist Robe (16700) | 9.3 |  |  | 5.2 | 14.5 | 14.4 | 14.5 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Ironweave Robe (22301) | 6.9 |  |  | 5.1 | 12.0 | 12.3 | 12.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Robes of Fiery Devastation (279266) | 9.0 |  |  |  | 9.0 | 9.5 | 9.0 | guide |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 14.1 |  |  |  | 14.1 | 23.2 | 14.1 | top |  |
| 2 | Bracers of the Unmade King (280208) | 21.7 |  |  |  | 21.7 | 21.4 | 21.7 | top, current |  |
| 3 | Dryad's Wrist Bindings (19595) | 21.5 |  |  |  | 21.5 | 20.8 | 21.5 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19596) | 19.2 |  |  |  | 19.2 | 18.6 | 19.2 | top |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top, guide |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 8 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 9 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 10 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top, guide |  |
| 11 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 12 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 13 | Black Court Bindings (279047) | 4.4 |  |  |  | 4.4 | 14.3 | 4.4 | top, guide |  |
| 14 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 13.8 |  |  |  | 13.8 | 13.4 | 13.8 | top |  |
| 15 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 13.8 |  |  |  | 13.8 | 13.4 | 13.8 | top |  |
| 16 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 13.8 |  |  |  | 13.8 | 13.4 | 13.8 | top |  |
| 17 | Deathmist Bracers (226907) | 9.9 |  |  | 3.5 | 13.4 | 13.5 | 13.4 | top, guide |  |
| 18 | Shackles of Lost Sisters (278505) | 13.4 |  |  |  | 13.4 | 12.5 | 13.4 | top |  |
| 19 | Sublime Wristguards (18497) | 13.3 |  |  |  | 13.3 | 12.9 | 13.3 | top, guide |  |
| 20 | Necropile Cuffs (14629) | 8.1 |  |  | 4.5 | 12.6 | 12.6 | 12.6 | top, guide |  |
| 21 | Dreadmist Bracers (16703) | 7.4 |  |  | 5.2 | 12.5 | 12.4 | 12.5 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Ironweave Bracers (22313) | 1.8 |  |  | 5.1 | 7.0 | 12.2 | 7.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Runecloth Cuffs (254123) | 11.8 |  |  |  | 11.8 | 11.7 | 11.8 | guide |  |
| 26 | Netherpearl Cuffs (254067) | 11.6 |  |  |  | 11.6 | 11.2 | 11.6 | guide |  |
| 27 | Devout Bracers (16697) | 6.3 |  |  | 5.2 | 11.5 | 11.1 | 11.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Cultist's Cuffs (284104) | 11.2 |  |  |  | 11.2 | 10.5 | 11.2 | guide |  |
| 29 | Magister's Bindings (16683) | 5.9 |  |  | 5.2 | 11.1 | 11.0 | 11.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Manacle Cuffs (11962) | 9.5 |  |  |  | 9.5 | 9.6 | 9.5 | guide |  |
| 35 | Funeral Cuffs (12626) | 8.4 |  |  |  | 8.4 | 8.6 | 8.4 | guide |  |
| 36 | Nethergeld Cuffs (254061) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | guide |  |
| 37 | Earthenweave Cuffs (254131) | 7.9 |  |  |  | 7.9 | 7.3 | 7.9 | guide |  |
| 39 | Wyrmthalak's Shackles (13958) | 7.6 |  |  |  | 7.6 | 6.7 | 7.6 | guide |  |
| 41 | Aristocratic Cuffs (12546) | 6.9 |  |  |  | 6.9 | 7.1 | 6.9 | guide |  |
| 42 | Magiskull Cuffs (13107) | 3.9 |  |  |  | 3.9 | 4.3 | 3.9 | guide |  |
| 44 | Netherflame Cuffs (254065) | 3.9 |  |  |  | 3.9 | 3.8 | 3.9 | guide |  |

## hands (30 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 38.7 |  |  |  | 38.7 | 38.1 | 38.7 | top, current |  |
| 2 | Mirewoven Mitts (278413) | 22.9 |  |  |  | 22.9 | 34.1 | 22.9 | top |  |
| 3 | Demonheart Gloves (280888) | 26.5 |  |  | 4.1 | 30.6 | 30.3 | 30.6 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Deathmist Wraps (226911) | 14.2 |  |  | 3.5 | 17.7 | 27.6 | 17.7 | top, guide |  |
| 5 | Demonheart Gloves (273941) | 23.2 |  |  | 4.1 | 27.3 | 27.1 | 27.3 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 6 | Grips of Tortured Worlds (278923) | 26.7 |  |  |  | 26.7 | 27.3 | 26.7 | top |  |
| 7 | Sandworm Skin Gloves (20716) | 24.4 |  |  |  | 24.4 | 23.8 | 24.4 | top |  |
| 8 | Felcloth Gloves (18407) | 24.0 |  |  |  | 24.0 | 23.2 | 24.0 | top, guide |  |
| 9 | Hands of Power (13253) | 22.7 |  |  |  | 22.7 | 21.9 | 22.7 | top, guide |  |
| 10 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top, guide |  |
| 11 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top |  |
| 12 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 13 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 14 | Gloves of Flourishing Grace (278407) | 20.9 |  |  |  | 20.9 | 20.7 | 20.9 | top |  |
| 15 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 19.6 |  |  |  | 19.6 | 19.0 | 19.6 | top |  |
| 16 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 19.6 |  |  |  | 19.6 | 19.0 | 19.6 | top |  |
| 17 | Compound Gloves (287018) | 9.5 |  |  |  | 9.5 | 19.2 | 9.5 | top |  |
| 18 | Earth Warder's Gloves (21318) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top, guide |  |
| 19 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top |  |
| 20 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top |  |
| 21 | Dreadmist Wraps (16705) | 3.5 |  |  | 5.2 | 8.7 | 18.3 | 8.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 17.4 |  |  |  | 17.4 | 16.9 | 17.4 | top |  |
| 23 | Mana Shaping Handwraps (22256) | 17.0 |  |  |  | 17.0 | 16.6 | 17.0 | guide |  |
| 24 | Black Gloves (254101) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | guide |  |
| 30 | Magister's Gloves (16684) | 10.7 |  |  | 5.2 | 15.9 | 15.4 | 15.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Gloves of Shadowy Mist (18306) | 14.4 |  |  |  | 14.4 | 13.3 | 14.4 | guide |  |
| 33 | Devout Gloves (16692) | 8.4 |  |  | 5.2 | 13.5 | 12.9 | 13.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Raider Handwraps (272097) | 13.1 |  |  |  | 13.1 | 13.5 | 13.1 | guide |  |
| 43 | Ironweave Gloves (22304) | 6.0 |  |  | 5.1 | 11.1 | 11.3 | 11.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Inferno Gloves (18408) | 6.5 |  |  |  | 6.5 | 6.6 | 6.5 | guide |  |

## waist (32 of 323 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 26.6 |  |  |  | 26.6 | 36.4 | 26.6 | top, current |  |
| 2 | Belt of the Archmage (18405) | 29.9 |  |  |  | 29.9 | 29.5 | 29.9 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 22.4 |  |  | 3.0 | 25.4 | 25.0 | 25.4 | top, guide |  |
| 4 | Webwoven Sash (278659) | 14.9 |  |  |  | 14.9 | 24.9 | 14.9 | top, guide |  |
| 5 | Defiance Waistcord (278986) | 23.2 |  |  |  | 23.2 | 22.2 | 23.2 | top |  |
| 6 | Ban'thok Sash (11662) | 12.6 |  |  |  | 12.6 | 22.6 | 12.6 | top, guide |  |
| 7 | Cincture of Possession (278428) | 22.3 |  |  |  | 22.3 | 22.1 | 22.3 | top |  |
| 8 | Belt of Restorative Gales (278272) | 22.2 |  |  |  | 22.2 | 21.4 | 22.2 | top |  |
| 9 | Magician's Cord (272393) | 21.9 |  |  |  | 21.9 | 21.9 | 21.9 | top, guide |  |
| 10 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top, guide |  |
| 11 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 12 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 13 | Deathmist Belt (226905) | 16.5 |  |  | 3.5 | 19.9 | 19.5 | 19.9 | top, guide |  |
| 14 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 19.6 |  |  |  | 19.6 | 19.0 | 19.6 | top |  |
| 15 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 19.6 |  |  |  | 19.6 | 19.0 | 19.6 | top |  |
| 16 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top |  |
| 17 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top |  |
| 18 | Dreadmist Belt (16702) | 13.1 |  |  | 5.2 | 18.2 | 17.9 | 18.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Defiler's Cloth Girdle (20165) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | top |  |
| 20 | Frostwolf Cloth Belt (19090) | 17.8 |  |  |  | 17.8 | 17.5 | 17.8 | top, guide |  |
| 21 | Magister's Belt (16685) | 12.0 |  |  | 5.2 | 17.2 | 17.4 | 17.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 17.4 |  |  |  | 17.4 | 16.9 | 17.4 | top |  |
| 23 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 17.4 |  |  |  | 17.4 | 16.9 | 17.4 | top |  |
| 27 | Black Waistcord (254087) | 15.9 |  |  |  | 15.9 | 15.6 | 15.9 | guide |  |
| 28 | Dustfeather Sash (12589) | 15.1 |  |  |  | 15.1 | 15.2 | 15.1 | guide |  |
| 30 | Valconian Sash (12083) | 14.6 |  |  |  | 14.6 | 14.2 | 14.6 | guide |  |
| 31 | Satyrmane Sash (17755) | 14.3 |  |  |  | 14.3 | 14.2 | 14.3 | guide |  |
| 32 | Thuzadin Sash (18740) | 14.2 |  |  |  | 14.2 | 13.7 | 14.2 | guide |  |
| 33 | Devout Belt (16696) | 9.0 |  |  | 5.2 | 14.2 | 14.1 | 14.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Oddly Magical Belt (18475) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | guide |  |
| 36 | Wisdom of the Timbermaw (19047) | 13.6 |  |  |  | 13.6 | 13.3 | 13.6 | guide |  |
| 40 | Ironweave Belt (22306) | 6.0 |  |  | 5.1 | 11.1 | 11.3 | 11.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (32 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 43.4 |  |  |  | 43.4 | 52.6 | 43.4 | top, current |  |
| 2 | Wildweave Pants (278389) | 28.1 |  |  |  | 28.1 | 43.9 | 28.1 | top, guide |  |
| 3 | Dreadspun Legwraps (278934) | 29.4 |  |  |  | 29.4 | 43.9 | 29.4 | top |  |
| 4 | Demonheart Leggings (280886) | 25.0 |  |  | 4.1 | 29.1 | 41.5 | 29.1 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Moonscribe Trousers (278520) | 29.7 |  |  |  | 29.7 | 39.8 | 29.7 | top |  |
| 6 | Demonheart Leggings (273940) | 22.6 |  |  | 4.1 | 26.8 | 37.2 | 26.8 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 7 | Deathmist Leggings (226910) | 17.0 |  |  | 3.5 | 20.5 | 30.6 | 20.5 | top, guide |  |
| 8 | Outrider's Silk Leggings (22747) | 29.5 |  |  |  | 29.5 | 28.8 | 29.5 | top, guide |  |
| 9 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top, guide |  |
| 10 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 11 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 29.0 |  |  |  | 29.0 | 28.1 | 29.0 | top |  |
| 12 | Skyshroud Leggings (13170) | 28.6 |  |  |  | 28.6 | 28.1 | 28.6 | top, guide |  |
| 13 | Leggings of Torment (22342) | 28.4 |  |  |  | 28.4 | 28.0 | 28.4 | top, guide |  |
| 14 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 28.3 |  |  |  | 28.3 | 27.4 | 28.3 | top |  |
| 15 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 26.9 |  |  |  | 26.9 | 26.0 | 26.9 | top |  |
| 16 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 26.9 |  |  |  | 26.9 | 26.0 | 26.9 | top |  |
| 17 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 26.1 |  |  |  | 26.1 | 25.3 | 26.1 | top |  |
| 18 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 26.1 |  |  |  | 26.1 | 25.3 | 26.1 | top |  |
| 19 | Legwraps of Gathering Flame (278970) | 25.8 |  |  |  | 25.8 | 25.6 | 25.8 | top |  |
| 20 | Magister's Leggings (16687) | 11.7 |  |  | 5.2 | 16.8 | 25.1 | 16.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 24.7 |  |  |  | 24.7 | 23.9 | 24.7 | top |  |
| 22 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 24.7 |  |  |  | 24.7 | 23.9 | 24.7 | top |  |
| 23 | Ghostweave Pants (14144) | 24.4 |  |  |  | 24.4 | 22.9 | 24.4 | guide |  |
| 27 | The Postmaster's Trousers (13389) | 17.4 |  |  | 6.6 | 24.0 | 23.4 | 24.0 | guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 29 | Spellshock Leggings (9484) | 22.1 |  |  |  | 22.1 | 21.7 | 22.1 | guide |  |
| 31 | Spiritshroud Leggings (12965) | 21.7 |  |  |  | 21.7 | 20.9 | 21.7 | guide |  |
| 32 | Felcloth Pants (14107) | 21.7 |  |  |  | 21.7 | 21.3 | 21.7 | guide |  |
| 33 | Dreadmist Leggings (16699) | 15.8 |  |  | 5.2 | 20.9 | 20.0 | 20.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Threadbare Trousers (18346) | 19.8 |  |  |  | 19.8 | 19.2 | 19.8 | guide |  |
| 37 | Ironweave Pants (22303) | 3.5 |  |  | 5.1 | 8.6 | 19.0 | 8.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Devout Skirt (16694) | 12.8 |  |  | 5.2 | 17.9 | 17.0 | 17.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Necropile Leggings (14632) | 12.3 |  |  | 4.5 | 16.8 | 16.5 | 16.8 | guide |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 30.5 |  |  |  | 30.5 | 43.2 | 30.5 | top, current |  |
| 2 | Demonheart Boots (280889) | 20.3 |  |  | 4.1 | 24.4 | 24.3 | 24.4 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Footpads of Final Judgment (278976) | 22.4 |  |  |  | 22.4 | 22.3 | 22.4 | top, conditional |  |
| 4 | Demonheart Boots (273943) | 18.1 |  |  | 4.1 | 22.2 | 22.1 | 22.2 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Footwraps of Serenity (278455) | 22.0 |  |  |  | 22.0 | 21.0 | 22.0 | top |  |
| 6 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top |  |
| 7 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top, guide |  |
| 8 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | top |  |
| 9 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 10 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 11 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top |  |
| 12 | Footwraps of the Fallen Watch (278254) | 20.8 |  |  |  | 20.8 | 20.1 | 20.8 | top, conditional |  |
| 13 | Omnicast Boots (11822) | 20.0 |  |  |  | 20.0 | 19.7 | 20.0 | top, guide |  |
| 14 | Venomspew Footpads (275606) | 19.7 |  |  |  | 19.7 | 18.8 | 19.7 | top, guide |  |
| 15 | Dragonrider Boots (18102) | 19.2 |  |  |  | 19.2 | 19.1 | 19.2 | top, guide |  |
| 16 | Necropile Boots (14631) | 14.4 |  |  | 4.5 | 18.9 | 18.4 | 18.9 | top, guide |  |
| 17 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top |  |
| 18 | The Postmaster's Treads (13391) | 11.8 |  |  | 6.6 | 18.4 | 18.3 | 18.4 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 19 | Sayaadstep Sandals (278556) | 18.1 |  |  |  | 18.1 | 17.8 | 18.1 | top |  |
| 20 | Deathmist Sandals (226908) | 14.6 |  |  | 3.5 | 18.1 | 17.7 | 18.1 | top, guide |  |
| 21 | Ironweave Boots (22311) | 2.5 |  |  | 5.1 | 7.7 | 17.9 | 7.7 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Kayser's Boots of Precision (22231) | 7.6 |  |  |  | 7.6 | 17.9 | 7.6 | top, guide |  |
| 23 | Magister's Boots (16682) | 12.4 |  |  | 5.2 | 17.6 | 17.1 | 17.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Black Sandals (254113) | 16.6 |  |  |  | 16.6 | 16.3 | 16.6 | guide |  |
| 30 | Dreadmist Sandals (16704) | 10.4 |  |  | 5.2 | 15.6 | 15.0 | 15.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Defiler's Cloth Boots (20159) | 12.2 |  |  | 3.0 | 15.1 | 15.0 | 15.1 | guide |  |
| 32 | Ghostweave Boots (254129) | 15.1 |  |  |  | 15.1 | 14.1 | 15.1 | guide |  |
| 33 | Maleki's Footwraps (18735) | 14.9 |  |  |  | 14.9 | 14.7 | 14.9 | guide |  |
| 37 | Devout Sandals (16691) | 7.5 |  |  | 5.2 | 12.7 | 12.1 | 12.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ogreseer Tower Boots (13282) | 12.1 |  |  |  | 12.1 | 11.6 | 12.1 | guide |  |
| 52 | Stormcloth Boots (10039) | 6.9 |  |  |  | 6.9 | 6.7 | 6.9 | guide: set not in the sim |  |
| 54 | Fiery Sandals (254111) | 4.7 |  |  |  | 4.7 | 4.9 | 4.7 | guide |  |
| 57 | Fire Striders (13369) | 4.4 |  |  |  | 4.4 | 4.1 | 4.4 | guide |  |

## finger (34 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 19.3 |  |  |  | 19.3 | 31.0 | 19.3 | top, current |  |
| 2 | Band of the Bound Wyrm (278395) | 12.9 |  |  |  | 12.9 | 25.5 | 12.9 | top, guide |  |
| 3 | Warden's Signet of Brilliance (275982) | 24.5 |  |  |  | 24.5 | 23.8 | 24.5 | top, current |  |
| 4 | Watcher's Signet of Brilliance (275977) | 21.9 |  |  |  | 21.9 | 21.3 | 21.9 | top, guide |  |
| 5 | Channeler's Ring (272406) | 11.0 |  |  |  | 11.0 | 21.1 | 11.0 | top, guide |  |
| 6 | Rune Band of Wizardry (22339) | 11.2 |  |  |  | 11.2 | 20.9 | 11.2 | top, guide |  |
| 7 | The Postmaster's Seal (13392) | 13.1 |  |  | 6.6 | 19.7 | 18.9 | 19.7 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 8 | Eye of Orgrimmar (12545) | 19.4 |  |  |  | 19.4 | 19.0 | 19.4 | top, guide |  |
| 9 | Don Julio's Band (19325) | 9.0 |  |  |  | 9.0 | 18.8 | 9.0 | top, guide |  |
| 10 | Ring of Violet Diamonds (278921) | 18.6 |  |  |  | 18.6 | 18.4 | 18.6 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 18.5 |  |  |  | 18.5 | 18.0 | 18.5 | top, guide |  |
| 12 | Maiden's Circle (13001) | 17.7 |  |  |  | 17.7 | 17.1 | 17.7 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 17.6 |  |  |  | 17.6 | 17.1 | 17.6 | top, guide |  |
| 14 | Dragonslayer's Signet (18403) | 17.6 |  |  |  | 17.6 | 17.4 | 17.6 | top |  |
| 15 | Ring of Last Light (278311) | 9.0 |  |  |  | 9.0 | 16.8 | 9.0 | top |  |
| 16 | Jereman's Bauble (275738) | 16.2 |  |  |  | 16.2 | 15.7 | 16.2 | top, guide |  |
| 17 | Band of the Damned (276073) | 16.1 |  |  |  | 16.1 | 15.7 | 16.1 | top, guide |  |
| 18 | Band of Fallen Ambition (280212) | 0.0 |  |  |  | 0.0 | 16.0 | 0.0 | top |  |
| 19 | Initiate's Signet of Brilliance (275969) | 15.9 |  |  |  | 15.9 | 15.5 | 15.9 | top, guide |  |
| 20 | Astraea's Promise (278498) | 15.2 |  |  |  | 15.2 | 14.5 | 15.2 | top |  |
| 21 | Gloomrunner's Ring (278426) | 0.0 |  |  |  | 0.0 | 15.0 | 0.0 | top, guide |  |
| 22 | Don Rodrigo's Band (21563) | 14.8 |  |  |  | 14.8 | 14.4 | 14.8 | top, guide |  |
| 23 | Nighthunt Signet (278547) | 13.9 |  |  |  | 13.9 | 13.7 | 13.9 | top |  |
| 24 | Ring of Feral Hunger (279512) | 13.5 |  |  |  | 13.5 | 13.4 | 13.5 | top |  |
| 25 | Darkened Apotheosis Signet (280213) | 13.2 |  |  |  | 13.2 | 13.1 | 13.2 | top |  |
| 26 | Votive Ring (278519) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top |  |
| 28 | Blood of the Martyr (17045) | 12.6 |  |  |  | 12.6 | 12.5 | 12.6 | guide |  |
| 30 | Advisor's Ring (19518) | 12.6 |  |  |  | 12.6 | 11.6 | 12.6 | guide |  |
| 31 | Ring of Demonic Guile (18314) | 2.9 |  |  |  | 2.9 | 12.5 | 2.9 | guide |  |
| 34 | Loop of Lingering Echoes (278433) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | conditional |  |
| 49 | Blessed Band of Light (272407) | 9.4 |  |  |  | 9.4 | 8.8 | 9.4 | guide |  |
| 50 | Runed Ring of Intellect (862, suffix 214) | 9.2 |  |  |  | 9.2 | 9.4 | 9.2 | guide |  |
| 83 | Flaming Band of Intellect (12926, suffix 176) | 5.5 |  |  |  | 5.5 | 5.7 | 5.5 | guide |  |
| 122 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (71 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.0 | 8.6 |  |  | 8.6 | 20.7 | 8.6 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 15.5 | 0.7 |  |  | 16.2 | 15.7 | 16.2 | top, current | yes |
| 3 | Royal Seal of Eldre'Thalas (18467) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top, guide |  |
| 4 | Blackhand's Breadth (13965) | 9.0 | 4.2 |  |  | 13.3 | 13.0 | 13.3 | top, conditional |  |
| 5 | Briarwood Reed (12930) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top, guide |  |
| 6 | Cannonball Runner (13382) | 0.0 | 7.5 |  |  | 7.5 | 12.5 | 7.5 | top, current |  |
| 7 | Inverted Stopwatch (278975) | 12.4 |  |  |  | 12.4 | 10.6 | 12.4 | top |  |
| 8 | Infernal Lasso (219345) | 6.9 | 4.5 |  |  | 11.4 | 11.2 | 11.4 | top |  |
| 9 | Jewel of the Guard Captain (270225) | 11.4 |  |  |  | 11.4 | 11.1 | 11.4 | top, conditional |  |
| 10 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 11.0 | 0.0 | top, conditional |  |
| 11 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 10.0 | 0.0 | top, guide |  |
| 12 | Zarla's Snack Pouch (276744) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top |  |
| 13 | Draconic Infused Emblem (22268) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | top, guide |  |
| 14 | Eye of the Beast (13968) | 9.0 |  |  |  | 9.0 | 8.8 | 9.0 | top, guide |  |
| 15 | Bolt's Charged Eyeball (280032) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | top, conditional |  |
| 16 | Second Wind (11819) | 4.3 | 3.9 |  |  | 8.2 | 8.1 | 8.2 | top, guide |  |
| 17 | Rune of the Guard Captain (19120) | 0.0 |  |  |  | 0.0 | 7.0 | 0.0 | top, guide |  |
| 18 | Serenity Field (272439) | 6.0 | 0.0 |  |  | 6.0 | 5.8 | 6.0 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top, conditional |  |
| 20 | Barov Peasant Caller (14022) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 21 | Uther's Strength (11302) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | top |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top, guide |  |
| 23 | Everlook Pathcarver (274759) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top |  |
| 24 | Pimgib's Collar (18354) | 3.2 |  |  |  | 3.2 | 1.8 | 3.2 | guide |  |
| 27 | Ankh of Life (1713) | 1.3 |  |  |  | 1.3 | 0.7 | 1.3 | unvalued: unmodelled use |  |
| 35 | Golden Banana (270226) | 0.0 | 0.5 |  |  | 0.5 | 0.5 | 0.5 | conditional |  |
| 37 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Chained Essence of Eranikus (10455) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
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
| 116 | Flamebreak Talisman (280071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 117 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (47 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 106.6 | 4.1 |  |  | 110.7 | 108.2 | 110.7 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 107.2 |  |  |  | 107.2 | 102.2 | 107.2 | top, top two-hand |  |
| 3 | Key to the Kingdom (228166) | 106.2 |  |  |  | 106.2 | 103.0 | 106.2 | top, top two-hand |  |
| 4 | Ironbark Staff (20220) | 97.1 |  |  |  | 97.1 | 94.8 | 97.1 | top, top two-hand, guide |  |
| 5 | Eventide Blade (278221) | 93.2 |  |  |  | 93.2 | 90.5 | 93.2 | top, top one-hand, current | yes |
| 6 | Astralthorn Dagger (278454) | 87.7 |  |  |  | 87.7 | 85.1 | 87.7 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 79.0 |  |  |  | 79.0 | 86.8 | 79.0 | top, top one-hand |  |
| 8 | Mindfang (20214) | 84.6 |  |  |  | 84.6 | 82.2 | 84.6 | top, top one-hand, guide |  |
| 9 | Headmaster's Charge (13937) | 79.4 | 3.7 |  |  | 83.1 | 79.9 | 83.1 | top, top two-hand, guide |  |
| 10 | Rod of the Ogre Magi (18534) | 76.7 |  |  |  | 76.7 | 74.6 | 76.7 | top, top two-hand, guide |  |
| 11 | Lord Valthalak's Staff of Command (22335) | 66.7 |  |  |  | 66.7 | 75.4 | 66.7 | top, top two-hand, guide |  |
| 12 | Felbrand (278985) | 75.3 |  |  |  | 75.3 | 71.8 | 75.3 | top, top one-hand |  |
| 13 | Staff of Sorrow (280082) | 62.4 |  |  |  | 62.4 | 75.1 | 62.4 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 74.7 |  |  |  | 74.7 | 73.2 | 74.7 | top, top two-hand, guide |  |
| 15 | Nanaya's Control Spire (280023) | 74.2 |  |  |  | 74.2 | 71.5 | 74.2 | top, top two-hand |  |
| 16 | Gallowsbough (278664) | 73.3 |  |  |  | 73.3 | 72.2 | 73.3 | top, top two-hand |  |
| 17 | Whiteout Staff (19101) | 69.4 |  |  |  | 69.4 | 68.0 | 69.4 | top, top two-hand, guide |  |
| 18 | Witchblade (13964) | 68.3 |  |  |  | 68.3 | 66.5 | 68.3 | top, top one-hand, guide |  |
| 19 | Trindlehaven Staff (13161) | 66.8 |  |  |  | 66.8 | 64.7 | 66.8 | top, guide |  |
| 20 | Grove Subjugator's Blade (287034) | 66.4 |  |  |  | 66.4 | 64.9 | 66.4 | top, top one-hand, guide |  |
| 21 | Darkspear Insurgent's Spellblade (272083) | 64.9 |  |  |  | 64.9 | 63.1 | 64.9 | top, top one-hand, guide |  |
| 23 | Blade of the New Moon (18372) | 63.9 |  |  |  | 63.9 | 61.9 | 63.9 | top one-hand, guide |  |
| 26 | Mind Carver (18396) | 61.9 |  |  |  | 61.9 | 60.0 | 61.9 | guide |  |
| 27 | Blade of Necromancy (22332) | 61.9 |  |  |  | 61.9 | 60.0 | 61.9 | top one-hand |  |
| 28 | Inventor's Focal Sword (17719) | 60.6 |  |  |  | 60.6 | 58.8 | 60.6 | guide |  |
| 29 | Blade of Eternal Darkness (17780) | 53.3 | 6.9 |  |  | 60.2 | 58.6 | 60.2 | guide |  |
| 30 | Spire of the Stoneshaper (12532) | 58.9 |  |  |  | 58.9 | 57.7 | 58.9 | unvalued: unmodelled use |  |
| 31 | Arbiter's Blade (11784) | 52.7 |  |  |  | 52.7 | 58.3 | 52.7 | guide |  |
| 39 | Holy War Sword of Magic (15221, suffix 990634) | 51.8 |  |  |  | 51.8 | 50.6 | 51.8 | guide |  |
| 42 | Solstice Staff of Magic (15278, suffix 990713) | 50.7 |  |  |  | 50.7 | 50.0 | 50.7 | guide |  |
| 79 | Elemental Mage Staff (944) | 28.5 |  |  |  | 28.5 | 28.6 | 28.5 | guide |  |
| 82 | Secare'alas, Edge of Shattering Skies (278461) | 0.0 |  |  |  | 0.0 | 13.0 | 0.0 | conditional |  |
| 85 | Yjn'raathma, Sword of the Still Wind (278224) | 0.0 |  |  |  | 0.0 | 11.0 | 0.0 | conditional |  |
| 88 | Ironwood Blade (279259) | 0.0 |  |  |  | 0.0 | 10.0 | 0.0 | guide |  |
| 114 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 116 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 120 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 121 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 123 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 124 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 125 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 130 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 141 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 152 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 157 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 173 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 174 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 542 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 22.0 | 13.7 |  |  | 35.7 | 35.2 | 35.7 | top, current |  |
| 2 | Book of the Dead (13353) | 16.1 | 14.0 |  |  | 30.2 | 29.7 | 30.2 | top, guide |  |
| 3 | Therazane's Touch (19315) | 24.9 |  |  |  | 24.9 | 24.2 | 24.9 | top, guide |  |
| 4 | Tome of Shadow Force (19309) | 22.5 |  |  |  | 22.5 | 21.8 | 22.5 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 19.5 |  |  |  | 19.5 | 19.2 | 19.5 | top, guide |  |
| 6 | Spirit of Aquementas (11904) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top, guide |  |
| 7 | Tome of the Lost (22253) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top, guide |  |
| 8 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 16.7 |  |  |  | 16.7 | 16.2 | 16.7 | top, guide |  |
| 9 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 16.7 |  |  |  | 16.7 | 16.2 | 16.7 | top |  |
| 10 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 16.7 |  |  |  | 16.7 | 16.2 | 16.7 | top |  |
| 11 | Scepter of Interminable Focus (22329) | 11.7 |  |  |  | 11.7 | 16.3 | 11.7 | top, guide |  |
| 12 | Elegant Scepter of Magic (15940, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 13 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 14 | Astral Orb of Magic (15987, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 15 | Resplendent Orb of Magic (15988, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | top |  |
| 16 | Drakestone of Shadow Wrath (10796, suffix 1851) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 17 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 18 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 14.5 |  |  |  | 14.5 | 14.1 | 14.5 | top |  |
| 24 | Globe of D'sak (13261) | 12.7 |  |  |  | 12.7 | 12.6 | 12.7 | guide |  |
| 26 | Despair's End (278405) | 12.5 |  |  |  | 12.5 | 12.5 | 12.5 | guide |  |
| 29 | Lei of the Lifegiver (19312) | 11.0 |  |  |  | 11.0 | 10.0 | 11.0 | guide |  |
| 38 | Tome of Sacrifice (18602) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | guide |  |
| 47 | Testament of Hope (13315) | 5.7 |  |  |  | 5.7 | 5.3 | 5.7 | unvalued: unmodelled use |  |
| 49 | Tome of Fiery Arcana (19311) | 4.9 |  |  |  | 4.9 | 4.8 | 4.9 | guide |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 2.8 |  |  |  | 2.8 | 2.2 | 2.8 | guide: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 13.6 |  |  |  | 13.6 | 13.4 | 13.6 | top, current |  |
| 2 | Sorrow's Reflection (278667) | 11.4 |  |  |  | 11.4 | 11.1 | 11.4 | top |  |
| 3 | Bonecreeper Stylus (13938) | 10.6 |  |  |  | 10.6 | 10.4 | 10.6 | top, guide |  |
| 4 | Skul's Ghastly Touch (13396) | 10.2 |  |  |  | 10.2 | 9.8 | 10.2 | top, guide |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, guide |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | top, guide |  |
| 7 | Oblivion's Touch (18761) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 8.0 |  |  |  | 8.0 | 7.7 | 8.0 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 8.0 |  |  |  | 8.0 | 7.7 | 8.0 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 7.3 |  |  |  | 7.3 | 7.0 | 7.3 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 7.3 |  |  |  | 7.3 | 7.0 | 7.3 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.9 |  |  |  | 6.9 | 6.7 | 6.9 | top, guide |  |
| 16 | Wand of Pale Light (278305) | 6.9 |  |  |  | 6.9 | 6.7 | 6.9 | top |  |
| 17 | Torch of Light (279246) | 6.3 |  |  |  | 6.3 | 5.7 | 6.3 | top, guide |  |
| 18 | Tidesong Wand (276735) | 5.4 |  |  |  | 5.4 | 5.4 | 5.4 | top, guide |  |
| 19 | Satyr's Touch (287036) | 0.0 |  |  |  | 0.0 | 5.0 | 0.0 | top, guide |  |
| 20 | Sparklance Wand (280031) | 4.9 |  |  |  | 4.9 | 4.6 | 4.9 | top |  |
| 21 | Noxious Shooter (17745) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | top, guide |  |
| 22 | Wand of Eternal Light (22254) | 4.3 |  |  |  | 4.3 | 4.0 | 4.3 | guide |  |
| 24 | Pyric Caduceus (11748) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | guide |  |

