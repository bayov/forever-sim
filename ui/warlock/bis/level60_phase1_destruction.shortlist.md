# Shortlist: destruction

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `97a8b437a7342ec7f66d`, in 58s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.4% (below 17% spell hit).

Final set: spell hit 16.4% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 9.1485, SpellHaste 8.0205, Hit 2.1432, SpellPenetration 1.1652, SpellPower 0.8666, SpellDamage 0.8666
- below 17% spell hit: Hit 11.5184, Crit 9.0528, SpellHaste 7.8742, SpellPenetration 1.2336, MeleeHaste 1.0373, SpellPower 0.8444
- above 17% spell hit: Crit 9.4199, SpellHaste 9.4067, SpellPenetration 1.1694, SpellPower 0.8703, SpellDamage 0.8703, ShadowPower 0.7360

## head (35 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 31.7 |  |  | 5.1 | 36.9 | 47.6 | 36.1 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Crown of the Hollow Queen (278615) | 36.4 |  |  |  | 36.4 | 46.0 | 35.9 | top |  |
| 3 | Tempestwing Circlet (278280) | 40.3 |  |  |  | 40.3 | 40.8 | 43.1 | top, current |  |
| 4 | Spellweaver's Turban (22267) | 31.3 |  |  |  | 31.3 | 40.2 | 29.5 | top, guide |  |
| 5 | Shawl of the Seventh Vision (279484) | 29.9 |  |  |  | 29.9 | 38.8 | 28.1 | top |  |
| 6 | Deathmist Mask (226909) | 25.3 |  |  | 3.4 | 28.7 | 38.5 | 28.6 | top, guide |  |
| 7 | Hood of Twisted Renewal (278247) | 34.6 |  |  |  | 34.6 | 35.2 | 37.2 | top |  |
| 8 | Circlet of Preserved Moments (278940) | 33.3 |  |  |  | 33.3 | 33.6 | 35.5 | top |  |
| 9 | Nemesis Skullcap (16929) | 33.0 |  |  |  | 33.0 | 33.0 | 34.5 | top |  |
| 10 | Crimson Felt Hat (18727) | 29.6 |  |  |  | 29.6 | 29.4 | 30.6 | top, guide |  |
| 11 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 30.0 |  |  |  | 30.0 | 29.2 | 30.2 | top |  |
| 12 | The Postmaster's Band (13390) | 21.3 |  |  | 6.6 | 27.9 | 28.7 | 30.2 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 13 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 14 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top, guide |  |
| 15 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 16 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 17 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 18 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 19 | Dreadmist Mask (16698) | 19.9 |  |  | 5.2 | 25.1 | 25.8 | 27.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Cap of the Scarlet Savant (12752) | 24.6 |  |  |  | 24.6 | 25.1 | 26.8 | top |  |
| 21 | Magister's Crown (16686) | 18.9 |  |  | 5.2 | 24.1 | 25.0 | 26.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 26.4 |  |  |  | 26.4 | 25.6 | 26.5 | top |  |
| 24 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 26.4 |  |  |  | 26.4 | 25.6 | 26.5 | top |  |
| 25 | Felcloth Hood (14111) | 25.1 |  |  |  | 25.1 | 24.9 | 26.0 | guide |  |
| 26 | Cowl of Dark Ambition (280072) | 23.2 |  |  |  | 23.2 | 23.3 | 24.6 | guide |  |
| 27 | Brewmancer Nightcap (276877) | 23.8 |  |  |  | 23.8 | 23.5 | 24.5 | guide |  |
| 29 | Spellpower Goggles Xtreme Plus (15999) | 23.4 |  |  |  | 23.4 | 22.8 | 23.5 | guide |  |
| 30 | Dreamweave Circlet (10041) | 21.9 |  |  |  | 21.9 | 22.0 | 22.9 | guide |  |
| 33 | Devout Crown (16693) | 14.3 |  |  | 5.2 | 19.5 | 20.4 | 21.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 20.3 |  |  |  | 20.3 | 20.4 | 21.6 | guide |  |
| 37 | Ironweave Cowl (22302) | 14.2 |  |  | 5.2 | 19.4 | 19.7 | 20.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Crown of Maldazzar (284065) | 17.6 |  |  |  | 17.6 | 17.1 | 17.7 | guide |  |
| 48 | Mooncloth Circlet (14140) | 15.4 |  |  |  | 15.4 | 15.3 | 15.7 | guide |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 27.6 |  |  |  | 27.6 | 37.6 | 25.9 | top, current |  |
| 2 | Shockseed Amulet (278546) | 25.6 |  |  |  | 25.6 | 25.4 | 26.0 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 12.5 |  |  |  | 12.5 | 21.9 | 11.0 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 11.3 |  |  |  | 11.3 | 20.6 | 9.4 | top |  |
| 5 | Orb of the Darkmoon (19426) | 19.4 |  |  |  | 19.4 | 19.1 | 19.6 | top, guide |  |
| 6 | Hunter's Trophy (278980) | 3.4 |  |  |  | 3.4 | 18.4 | 0.0 | top, conditional |  |
| 7 | Dark Advisor's Pendant (18691) | 17.2 |  |  |  | 17.2 | 17.0 | 17.9 | top, guide |  |
| 8 | Star of Mystaria (12103) | 5.3 |  |  |  | 5.3 | 17.9 | 3.2 | top, guide |  |
| 9 | Lady Maye's Pendant (14558) | 15.5 |  |  |  | 15.5 | 15.9 | 17.1 | top |  |
| 10 | Whisperchain Amulet (278453) | 16.1 |  |  |  | 16.1 | 15.8 | 16.4 | top |  |
| 11 | Beads of Ogre Mojo (22149) | 15.0 |  |  |  | 15.0 | 15.2 | 16.1 | top, guide |  |
| 12 | Skywarden Pendant (278298) | 6.7 |  |  |  | 6.7 | 16.0 | 4.7 | top |  |
| 13 | Umbrinoth's Heart (278913) | 14.9 |  |  |  | 14.9 | 15.1 | 15.9 | top |  |
| 14 | Horn of Ve'han (275736) | 2.8 |  |  |  | 2.8 | 15.0 | 0.0 | top |  |
| 15 | Demon Worshipper's Necklace (287035) | 13.6 |  |  |  | 13.6 | 13.8 | 14.7 | top, guide |  |
| 16 | Emberfury Talisman (12929) | 14.3 |  |  |  | 14.3 | 14.1 | 14.6 | top, guide |  |
| 17 | Archlight Talisman (15856) | 13.5 |  |  |  | 13.5 | 13.6 | 14.4 | top, guide |  |
| 18 | Conqueror's Pendant (270126) | 13.7 |  |  |  | 13.7 | 13.7 | 14.4 | top |  |
| 19 | Locket of Forbidden Love (279498) | 13.7 |  |  |  | 13.7 | 13.6 | 14.1 | top |  |
| 20 | Tempest Talisman (18317) | 13.0 |  |  |  | 13.0 | 13.2 | 13.9 | top, guide |  |
| 21 | Museum Keeper's Chain (281636) | 12.7 |  |  |  | 12.7 | 12.8 | 13.5 | top, guide |  |
| 22 | Seed of Unreason (278271) | 12.0 |  |  |  | 12.0 | 12.2 | 13.0 | top |  |
| 23 | Jeweled Amulet of Cainwyn (1443) | 11.3 |  |  |  | 11.3 | 12.0 | 12.9 | top |  |
| 24 | Illegible Dogtags (274384) | 12.5 |  |  |  | 12.5 | 12.4 | 12.9 | top, guide |  |
| 29 | Courier's Clasp (279833) | 10.4 |  |  |  | 10.4 | 10.7 | 11.3 | top, conditional |  |
| 32 | Anastari Heirloom (18728) | 10.4 |  |  |  | 10.4 | 10.3 | 10.4 | guide |  |
| 69 | Lei of Lilies (1315) | 0.7 |  |  |  | 0.7 | 0.9 | 0.9 | unvalued: unmodelled use |  |
| 70 | Lady Alizabeth's Pendant (13002) | 0.7 |  |  |  | 0.7 | 0.9 | 0.9 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (35 of 352 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 34.9 |  |  |  | 34.9 | 48.3 | 32.0 | top, current |  |
| 2 | Demonheart Spaulders (280882) | 29.5 |  |  | 5.1 | 34.7 | 44.1 | 34.0 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Dreamless Sky Epaulets (278441) | 27.2 |  |  |  | 27.2 | 40.5 | 25.8 | top, guide |  |
| 4 | Demonheart Spaulders (273942) | 25.8 |  |  | 5.1 | 30.9 | 39.4 | 30.2 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 37.3 |  |  |  | 37.3 | 37.1 | 38.9 | top |  |
| 6 | Mantle of the Timbermaw (19050) | 28.0 |  |  |  | 28.0 | 28.0 | 29.4 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 26.0 |  |  |  | 26.0 | 26.6 | 28.4 | top |  |
| 8 | Burial Shawl (18681) | 22.4 |  |  |  | 22.4 | 22.5 | 23.7 | top, guide |  |
| 9 | Deathmist Mantle (226912) | 17.7 |  |  | 3.4 | 21.2 | 21.6 | 22.5 | top, guide |  |
| 10 | Shroud of the Nathrezim (18720) | 20.6 |  |  |  | 20.6 | 21.1 | 22.3 | top, guide |  |
| 11 | Argent Shoulders (19059) | 22.0 |  |  |  | 22.0 | 21.5 | 22.2 | top, guide |  |
| 12 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top |  |
| 13 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top, guide |  |
| 14 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top |  |
| 15 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top |  |
| 16 | Defiler's Epaulets (20176) | 16.2 |  |  | 3.1 | 19.3 | 20.0 | 21.5 | top, guide |  |
| 17 | Legion Commander Mantle (278922) | 19.8 |  |  |  | 19.8 | 20.2 | 21.4 | top |  |
| 18 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 19 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 20 | Darkspear Shoulderpads (272103) | 18.9 |  |  |  | 18.9 | 19.6 | 21.1 | top, guide |  |
| 21 | Magister's Mantle (16689) | 13.8 |  |  | 5.2 | 19.0 | 19.7 | 20.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Dreadmist Mantle (16701) | 14.2 |  |  | 5.2 | 19.4 | 19.7 | 20.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Thuzadin Mantle (22412) | 18.6 |  |  |  | 18.6 | 19.0 | 20.2 | guide |  |
| 24 | Felcloth Shoulders (14112) | 19.3 |  |  |  | 19.3 | 18.8 | 19.4 | guide |  |
| 25 | Soulstealer Mantle (13374) | 9.0 |  |  |  | 9.0 | 19.2 | 8.7 | guide |  |
| 29 | Rotgrip Mantle (17732) | 16.9 |  |  |  | 16.9 | 17.3 | 18.4 | guide |  |
| 30 | Necropile Mantle (14633) | 11.7 |  |  | 5.2 | 16.9 | 17.2 | 17.9 | guide |  |
| 31 | Sunderseer Mantle (13185) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | guide |  |
| 32 | Kentic Amice (11624) | 16.5 |  |  |  | 16.5 | 16.7 | 17.7 | guide |  |
| 34 | Devout Mantle (16695) | 10.5 |  |  | 5.2 | 15.7 | 16.5 | 17.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Ironweave Mantle (22305) | 11.2 |  |  | 5.2 | 16.4 | 16.6 | 17.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Deadwalker Mantle (14538) | 15.9 |  |  |  | 15.9 | 16.0 | 16.9 | guide |  |
| 40 | Runecloth Shoulders (13867) | 15.1 |  |  |  | 15.1 | 15.4 | 16.4 | guide |  |
| 43 | Ghostweave Mantle (254127) | 13.6 |  |  |  | 13.6 | 13.4 | 13.7 | guide |  |
| 60 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 947 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 22.0 |  |  |  | 22.0 | 32.2 | 20.5 | top, current | yes |
| 2 | Decayer's Drape (278270) | 21.8 |  |  |  | 21.8 | 31.2 | 19.8 | top |  |
| 3 | Arcanoweave Cloak (272411) | 18.5 |  |  |  | 18.5 | 27.8 | 17.1 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 23.6 |  |  |  | 23.6 | 23.6 | 24.7 | top |  |
| 5 | Drape of the Black March (278917) | 23.4 |  |  |  | 23.4 | 23.3 | 24.3 | top |  |
| 6 | Cloak of Wild Majesty (280205) | 21.3 |  |  |  | 21.3 | 22.4 | 24.3 | top |  |
| 7 | Eskhandar's Pelt (18204) | 11.3 |  |  |  | 11.3 | 20.6 | 9.4 | top, conditional |  |
| 8 | Fel Cape (279269) | 20.1 |  |  |  | 20.1 | 19.7 | 20.5 | top, guide |  |
| 9 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 15.8 |  |  |  | 15.8 | 15.7 | 16.6 | top, guide |  |
| 10 | Hide of the Wild (18510) | 15.3 |  |  |  | 15.3 | 15.3 | 16.1 | top, guide |  |
| 11 | Master's Cloak of Magic (10249, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top, guide |  |
| 12 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 13 | Masterwork Cape of Magic (10267, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 14 | Supreme Cape of Magic (15437, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 15 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 15.4 |  |  |  | 15.4 | 15.0 | 15.5 | top |  |
| 16 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 15.4 |  |  |  | 15.4 | 15.0 | 15.5 | top |  |
| 17 | Omenfur Pelt (278962) | 2.8 |  |  |  | 2.8 | 15.0 | 0.0 | top |  |
| 18 | Spritecaster Cape (11623) | 14.3 |  |  |  | 14.3 | 14.3 | 14.9 | top, guide |  |
| 19 | Shroud of the Exile (15421) | 13.9 |  |  |  | 13.9 | 14.1 | 14.8 | top, guide |  |
| 20 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 21 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 22 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 23 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 25 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 28 | Deep Woodlands Cloak (19121) | 13.2 |  |  |  | 13.2 | 13.3 | 14.0 | guide |  |
| 39 | Amplifying Cloak (18350) | 13.6 |  |  |  | 13.6 | 13.5 | 13.9 | guide |  |
| 46 | Frostwolf Advisor's Cloak (19085) | 12.1 |  |  |  | 12.1 | 11.8 | 12.2 | guide |  |
| 47 | Cloak of the Cosmos (18389) | 10.5 |  |  |  | 10.5 | 10.8 | 11.6 | guide |  |
| 48 | Cloak of Flames (3475) | 2.1 |  |  |  | 2.1 | 11.5 | 0.0 | guide |  |
| 53 | Runecloth Cloak (13860) | 10.3 |  |  |  | 10.3 | 10.4 | 11.0 | guide |  |
| 85 | Mageflame Cloak (13007) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | guide |  |

## chest (33 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Robes (280883) | 28.0 |  |  | 5.1 | 33.2 | 53.0 | 30.1 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Robe of Withered Boughs (278236) | 34.0 |  |  |  | 34.0 | 52.6 | 30.9 | top, current |  |
| 3 | Robe of the Void (14153) | 42.7 |  |  |  | 42.7 | 42.0 | 43.6 | top, guide: unmodelled use |  |
| 4 | Vest of Unshackled Beasts (278541) | 39.0 |  |  |  | 39.0 | 39.5 | 41.1 | top, conditional |  |
| 5 | Robes of Dark Summons (280057) | 22.1 |  |  |  | 22.1 | 38.5 | 18.3 | top, guide |  |
| 6 | Robe of Winter Night (14136) | 33.1 |  |  |  | 33.1 | 32.7 | 34.2 | top, guide |  |
| 7 | Alanna's Embrace (13314) | 32.0 |  |  |  | 32.0 | 32.6 | 33.8 | top, guide |  |
| 8 | Darlissa's Embrace (278964) | 33.0 |  |  |  | 33.0 | 32.7 | 33.1 | top |  |
| 9 | The Postmaster's Tunic (13388) | 22.3 |  |  | 6.6 | 29.0 | 29.5 | 30.8 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 30.0 |  |  |  | 30.0 | 29.2 | 30.2 | top |  |
| 11 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 30.0 |  |  |  | 30.0 | 29.2 | 30.2 | top |  |
| 12 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 30.0 |  |  |  | 30.0 | 29.2 | 30.2 | top, guide |  |
| 13 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 30.0 |  |  |  | 30.0 | 29.2 | 30.2 | top |  |
| 14 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 30.0 |  |  |  | 30.0 | 29.2 | 30.2 | top |  |
| 15 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 30.0 |  |  |  | 30.0 | 29.2 | 30.2 | top |  |
| 16 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 17 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 18 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 19 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 20 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 21 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 22 | Robe of Everlasting Night (18385) | 27.7 |  |  |  | 27.7 | 27.7 | 28.9 | guide |  |
| 29 | Magister's Robes (16688) | 19.6 |  |  | 5.2 | 24.8 | 25.6 | 27.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Deathmist Robe (226906) | 21.7 |  |  | 3.4 | 25.1 | 26.2 | 27.2 | set partner |  |
| 33 | Felcloth Robe (14106) | 26.4 |  |  |  | 26.4 | 25.6 | 26.5 | guide |  |
| 42 | Necropile Robe (14626) | 17.3 |  |  | 5.2 | 22.6 | 22.8 | 23.7 | guide |  |
| 43 | Robes of the Royal Crown (11924) | 22.2 |  |  |  | 22.2 | 22.5 | 23.3 | guide |  |
| 51 | Luxurious Smoking Jacket (276394) | 20.4 |  |  |  | 20.4 | 20.7 | 21.9 | guide |  |
| 52 | Devout Robe (16690) | 14.3 |  |  | 5.2 | 19.5 | 20.4 | 21.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Dreadmist Robe (16700) | 10.5 |  |  | 5.2 | 15.7 | 16.9 | 17.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Ironweave Robe (22301) | 8.2 |  |  | 5.2 | 13.4 | 14.1 | 14.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Robes of Fiery Devastation (279266) | 11.0 |  |  |  | 11.0 | 11.8 | 13.0 | guide |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 15.7 |  |  |  | 15.7 | 24.9 | 13.7 | top |  |
| 2 | Bracers of the Unmade King (280208) | 22.9 |  |  |  | 22.9 | 23.1 | 23.9 | top, current | yes |
| 3 | Dryad's Wrist Bindings (19595) | 21.9 |  |  |  | 21.9 | 21.8 | 22.7 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19596) | 19.5 |  |  |  | 19.5 | 19.4 | 20.1 | top |  |
| 5 | Black Court Bindings (279047) | 6.6 |  |  |  | 6.6 | 15.9 | 4.4 | top, guide |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top, guide |  |
| 7 | Master's Bracers of Magic (10248, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 9 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 15.4 |  |  |  | 15.4 | 15.0 | 15.5 | top |  |
| 10 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 15.4 |  |  |  | 15.4 | 15.0 | 15.5 | top |  |
| 11 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 15.4 |  |  |  | 15.4 | 15.0 | 15.5 | top, guide |  |
| 12 | Deathmist Bracers (226907) | 11.0 |  |  | 3.4 | 14.4 | 14.7 | 15.4 | top, guide |  |
| 13 | Necropile Cuffs (14629) | 8.8 |  |  | 5.2 | 14.1 | 14.4 | 15.0 | top, guide |  |
| 14 | Sublime Wristguards (18497) | 13.8 |  |  |  | 13.8 | 14.0 | 14.7 | top, guide |  |
| 15 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 16 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 17 | Dreadmist Bracers (16703) | 8.0 |  |  | 5.2 | 13.2 | 13.6 | 14.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 13.9 |  |  |  | 13.9 | 13.5 | 14.0 | top |  |
| 19 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 13.9 |  |  |  | 13.9 | 13.5 | 14.0 | top |  |
| 20 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 13.9 |  |  |  | 13.9 | 13.5 | 14.0 | top |  |
| 21 | Ironweave Bracers (22313) | 3.6 |  |  | 5.2 | 8.7 | 13.7 | 8.3 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Runecloth Cuffs (254123) | 12.7 |  |  |  | 12.7 | 12.8 | 13.5 | top, guide |  |
| 23 | Magister's Bindings (16683) | 6.7 |  |  | 5.2 | 11.9 | 12.6 | 13.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Shackles of Lost Sisters (278505) | 12.7 |  |  |  | 12.7 | 12.6 | 12.9 | top |  |
| 25 | Netherpearl Cuffs (254067) | 12.0 |  |  |  | 12.0 | 12.0 | 12.6 | guide |  |
| 28 | Devout Bracers (16697) | 6.4 |  |  | 5.2 | 11.6 | 12.0 | 12.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Manacle Cuffs (11962) | 10.8 |  |  |  | 10.8 | 11.2 | 12.0 | guide |  |
| 31 | Cultist's Cuffs (284104) | 10.8 |  |  |  | 10.8 | 10.6 | 10.9 | guide |  |
| 33 | Funeral Cuffs (12626) | 9.6 |  |  |  | 9.6 | 10.0 | 10.8 | guide |  |
| 36 | Aristocratic Cuffs (12546) | 8.2 |  |  |  | 8.2 | 8.6 | 9.4 | guide |  |
| 37 | Nethergeld Cuffs (254061) | 8.5 |  |  |  | 8.5 | 8.7 | 9.1 | guide |  |
| 39 | Earthenweave Cuffs (254131) | 7.4 |  |  |  | 7.4 | 7.4 | 7.5 | guide |  |
| 40 | Wyrmthalak's Shackles (13958) | 6.8 |  |  |  | 6.8 | 6.8 | 6.9 | guide |  |
| 42 | Magiskull Cuffs (13107) | 5.3 |  |  |  | 5.3 | 5.9 | 6.7 | guide |  |
| 44 | Netherflame Cuffs (254065) | 4.2 |  |  |  | 4.2 | 4.5 | 4.8 | guide |  |

## hands (29 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 40.4 |  |  |  | 40.4 | 40.3 | 42.2 | top, current |  |
| 2 | Mirewoven Mitts (278413) | 25.9 |  |  |  | 25.9 | 37.3 | 24.6 | top |  |
| 3 | Demonheart Gloves (280888) | 28.0 |  |  | 5.1 | 33.2 | 33.3 | 34.8 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Grips of Tortured Worlds (278923) | 29.8 |  |  |  | 29.8 | 30.0 | 32.0 | top |  |
| 5 | Demonheart Gloves (273941) | 24.5 |  |  | 5.1 | 29.6 | 29.7 | 31.0 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 6 | Deathmist Wraps (226911) | 17.5 |  |  | 3.4 | 20.9 | 30.4 | 19.9 | top, guide |  |
| 7 | Sandworm Skin Gloves (20716) | 25.0 |  |  |  | 25.0 | 24.5 | 25.5 | top |  |
| 8 | Felcloth Gloves (18407) | 24.2 |  |  |  | 24.2 | 23.5 | 24.3 | top, guide |  |
| 9 | Hands of Power (13253) | 23.1 |  |  |  | 23.1 | 23.1 | 24.0 | top, guide |  |
| 10 | Gloves of Flourishing Grace (278407) | 22.2 |  |  |  | 22.2 | 22.4 | 23.7 | top |  |
| 11 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top, guide |  |
| 12 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top |  |
| 13 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 14 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 15 | Compound Gloves (287018) | 11.7 |  |  |  | 11.7 | 20.8 | 9.6 | top |  |
| 16 | Dreadmist Wraps (16705) | 5.6 |  |  | 5.2 | 10.8 | 20.7 | 9.6 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 19.8 |  |  |  | 19.8 | 19.2 | 19.9 | top |  |
| 18 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 19.8 |  |  |  | 19.8 | 19.2 | 19.9 | top |  |
| 19 | Earth Warder's Gloves (21318) | 19.1 |  |  |  | 19.1 | 18.6 | 19.1 | top, guide |  |
| 20 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 19.0 |  |  |  | 19.0 | 18.5 | 19.1 | top |  |
| 21 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 19.0 |  |  |  | 19.0 | 18.5 | 19.1 | top |  |
| 22 | Mana Shaping Handwraps (22256) | 17.6 |  |  |  | 17.6 | 17.8 | 18.7 | top, guide |  |
| 24 | Black Gloves (254101) | 17.4 |  |  |  | 17.4 | 17.5 | 18.4 | guide |  |
| 26 | Raider Handwraps (272097) | 15.4 |  |  |  | 15.4 | 16.2 | 17.7 | guide |  |
| 27 | Magister's Gloves (16684) | 11.1 |  |  | 5.2 | 16.3 | 16.9 | 17.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Gloves of Shadowy Mist (18306) | 14.3 |  |  |  | 14.3 | 14.3 | 15.1 | guide |  |
| 40 | Devout Gloves (16692) | 8.3 |  |  | 5.2 | 13.5 | 14.0 | 14.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Ironweave Gloves (22304) | 6.9 |  |  | 5.2 | 12.1 | 12.7 | 13.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Inferno Gloves (18408) | 7.2 |  |  |  | 7.2 | 7.5 | 8.0 | guide |  |

## waist (30 of 323 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 30.7 |  |  |  | 30.7 | 40.3 | 30.5 | top, current |  |
| 2 | Belt of the Archmage (18405) | 31.5 |  |  |  | 31.5 | 31.5 | 33.2 | top, guide |  |
| 3 | Webwoven Sash (278659) | 18.4 |  |  |  | 18.4 | 28.1 | 17.6 | top, guide |  |
| 4 | Defiler's Cloth Girdle (20163) | 23.2 |  |  | 3.1 | 26.3 | 26.1 | 27.1 | top, guide |  |
| 5 | Magician's Cord (272393) | 24.0 |  |  |  | 24.0 | 24.4 | 26.0 | top, guide |  |
| 6 | Cincture of Possession (278428) | 23.8 |  |  |  | 23.8 | 24.4 | 25.2 | top |  |
| 7 | Ban'thok Sash (11662) | 15.7 |  |  |  | 15.7 | 25.1 | 14.4 | top, guide |  |
| 8 | Defiance Waistcord (278986) | 23.3 |  |  |  | 23.3 | 23.7 | 24.8 | top |  |
| 9 | Belt of Restorative Gales (278272) | 22.7 |  |  |  | 22.7 | 23.1 | 24.2 | top |  |
| 10 | Deathmist Belt (226905) | 17.2 |  |  | 3.4 | 20.6 | 21.0 | 21.8 | top, guide |  |
| 11 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top, guide |  |
| 12 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 13 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 14 | Magister's Belt (16685) | 13.8 |  |  | 5.2 | 19.0 | 19.7 | 20.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Dreadmist Belt (16702) | 13.8 |  |  | 5.2 | 19.0 | 19.5 | 20.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 19.8 |  |  |  | 19.8 | 19.2 | 19.9 | top |  |
| 17 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 19.8 |  |  |  | 19.8 | 19.2 | 19.9 | top |  |
| 18 | Frostwolf Cloth Belt (19090) | 18.7 |  |  |  | 18.7 | 18.7 | 19.6 | top, guide |  |
| 19 | Defiler's Cloth Girdle (20165) | 18.5 |  |  |  | 18.5 | 18.4 | 19.2 | top |  |
| 20 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 19.0 |  |  |  | 19.0 | 18.5 | 19.1 | top |  |
| 21 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 19.0 |  |  |  | 19.0 | 18.5 | 19.1 | top |  |
| 23 | Dustfeather Sash (12589) | 16.6 |  |  |  | 16.6 | 17.2 | 18.1 | top, guide |  |
| 27 | Black Waistcord (254087) | 16.7 |  |  |  | 16.7 | 16.7 | 17.5 | guide |  |
| 28 | Devout Belt (16696) | 10.2 |  |  | 5.2 | 15.4 | 16.1 | 17.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Satyrmane Sash (17755) | 15.3 |  |  |  | 15.3 | 15.3 | 16.1 | guide |  |
| 32 | Thuzadin Sash (18740) | 14.7 |  |  |  | 14.7 | 15.0 | 15.8 | guide |  |
| 33 | Wisdom of the Timbermaw (19047) | 14.3 |  |  |  | 14.3 | 14.7 | 15.6 | guide |  |
| 35 | Valconian Sash (12083) | 14.7 |  |  |  | 14.7 | 14.4 | 14.8 | guide |  |
| 38 | Oddly Magical Belt (18475) | 13.9 |  |  |  | 13.9 | 13.5 | 13.9 | guide |  |
| 39 | Ironweave Belt (22306) | 6.9 |  |  | 5.2 | 12.1 | 12.7 | 13.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (33 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 47.3 |  |  |  | 47.3 | 56.3 | 46.9 | top, current |  |
| 2 | Wildweave Pants (278389) | 33.4 |  |  |  | 33.4 | 48.6 | 31.8 | top, guide |  |
| 3 | Dreadspun Legwraps (278934) | 33.7 |  |  |  | 33.7 | 47.6 | 31.7 | top |  |
| 4 | Demonheart Leggings (280886) | 29.0 |  |  | 5.1 | 34.1 | 46.8 | 33.3 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Moonscribe Trousers (278520) | 34.7 |  |  |  | 34.7 | 44.7 | 35.3 | top |  |
| 6 | Demonheart Leggings (273940) | 26.1 |  |  | 5.1 | 31.2 | 42.0 | 30.6 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 7 | Deathmist Leggings (226910) | 20.8 |  |  | 3.4 | 24.2 | 33.9 | 23.6 | top, guide |  |
| 8 | Outrider's Silk Leggings (22747) | 30.7 |  |  |  | 30.7 | 30.9 | 32.5 | top, guide |  |
| 9 | Leggings of Torment (22342) | 29.9 |  |  |  | 29.9 | 29.8 | 31.4 | top, guide |  |
| 10 | Skyshroud Leggings (13170) | 29.8 |  |  |  | 29.8 | 29.5 | 30.9 | top, guide |  |
| 11 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top, guide |  |
| 12 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 13 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 29.3 |  |  |  | 29.3 | 28.5 | 29.4 | top |  |
| 14 | Legwraps of Gathering Flame (278970) | 27.5 |  |  |  | 27.5 | 27.7 | 29.2 | top |  |
| 15 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 28.6 |  |  |  | 28.6 | 27.8 | 28.7 | top |  |
| 16 | Magister's Leggings (16687) | 13.7 |  |  | 5.2 | 18.9 | 28.0 | 18.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 18 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 19 | The Postmaster's Trousers (13389) | 18.2 |  |  | 6.6 | 24.9 | 25.5 | 26.7 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 20 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 26.4 |  |  |  | 26.4 | 25.6 | 26.5 | top |  |
| 21 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 26.4 |  |  |  | 26.4 | 25.6 | 26.5 | top |  |
| 22 | Lucid Slumber Leggings (278448) | 24.7 |  |  |  | 24.7 | 25.2 | 26.5 | top |  |
| 23 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 24.9 |  |  |  | 24.9 | 24.2 | 25.0 | top |  |
| 24 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 24.9 |  |  |  | 24.9 | 24.2 | 25.0 | top |  |
| 27 | Spellshock Leggings (9484) | 23.1 |  |  |  | 23.1 | 22.9 | 24.0 | guide |  |
| 28 | Felcloth Pants (14107) | 22.8 |  |  |  | 22.8 | 22.7 | 23.9 | guide |  |
| 29 | Spiritshroud Leggings (12965) | 22.2 |  |  |  | 22.2 | 22.6 | 23.8 | guide |  |
| 30 | Ghostweave Pants (14144) | 23.5 |  |  |  | 23.5 | 23.2 | 23.8 | guide |  |
| 32 | Dreadmist Leggings (16699) | 15.8 |  |  | 5.2 | 21.0 | 21.5 | 22.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Ironweave Pants (22303) | 6.8 |  |  | 5.2 | 12.0 | 21.9 | 11.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Threadbare Trousers (18346) | 19.9 |  |  |  | 19.9 | 19.4 | 20.0 | guide |  |
| 39 | Necropile Leggings (14632) | 13.1 |  |  | 5.2 | 18.4 | 19.0 | 20.0 | guide |  |
| 40 | Devout Skirt (16694) | 12.7 |  |  | 5.2 | 17.9 | 18.6 | 19.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 35.1 |  |  |  | 35.1 | 47.3 | 34.0 | top, current |  |
| 2 | Demonheart Boots (280889) | 21.8 |  |  | 5.1 | 26.9 | 27.1 | 28.4 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Boots (273943) | 19.4 |  |  | 5.1 | 24.6 | 24.7 | 25.9 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Footpads of Final Judgment (278976) | 24.2 |  |  |  | 24.2 | 24.4 | 25.8 | top, conditional |  |
| 5 | Footwraps of Serenity (278455) | 22.1 |  |  |  | 22.1 | 22.4 | 23.5 | top |  |
| 6 | Footwraps of the Fallen Watch (278254) | 21.4 |  |  |  | 21.4 | 21.7 | 22.8 | top, conditional |  |
| 7 | Omnicast Boots (11822) | 21.1 |  |  |  | 21.1 | 21.1 | 22.2 | top, guide |  |
| 8 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top |  |
| 9 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top, guide |  |
| 10 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 22.0 |  |  |  | 22.0 | 21.4 | 22.1 | top |  |
| 11 | Dragonrider Boots (18102) | 20.6 |  |  |  | 20.6 | 20.8 | 22.0 | top, guide |  |
| 12 | Sayaadstep Sandals (278556) | 19.6 |  |  |  | 19.6 | 20.4 | 21.8 | top |  |
| 13 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 14 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 15 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top |  |
| 16 | Kayser's Boots of Precision (22231) | 11.3 |  |  |  | 11.3 | 21.2 | 10.6 | top, guide |  |
| 17 | Necropile Boots (14631) | 14.8 |  |  | 5.2 | 20.1 | 20.3 | 21.0 | top, guide |  |
| 18 | The Postmaster's Treads (13391) | 12.8 |  |  | 6.6 | 19.4 | 19.9 | 20.8 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 19 | Ironweave Boots (22311) | 5.6 |  |  | 5.2 | 10.8 | 20.5 | 9.5 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Deathmist Sandals (226908) | 15.3 |  |  | 3.4 | 18.7 | 19.0 | 20.0 | top, guide |  |
| 21 | Venomspew Footpads (275606) | 19.4 |  |  |  | 19.4 | 19.1 | 19.6 | top, guide |  |
| 22 | Magister's Boots (16682) | 12.8 |  |  | 5.2 | 18.0 | 18.6 | 19.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 19.0 |  |  |  | 19.0 | 18.5 | 19.1 | top |  |
| 24 | Black Sandals (254113) | 17.5 |  |  |  | 17.5 | 17.4 | 18.3 | guide |  |
| 30 | Maleki's Footwraps (18735) | 15.9 |  |  |  | 15.9 | 16.0 | 16.9 | guide |  |
| 31 | Defiler's Cloth Boots (20159) | 12.9 |  |  | 3.1 | 16.0 | 16.1 | 16.7 | guide |  |
| 32 | Dreadmist Sandals (16704) | 10.5 |  |  | 5.2 | 15.7 | 15.9 | 16.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Ghostweave Boots (254129) | 14.5 |  |  |  | 14.5 | 14.3 | 14.7 | guide |  |
| 37 | Ogreseer Tower Boots (13282) | 12.5 |  |  |  | 12.5 | 12.9 | 13.7 | guide |  |
| 38 | Devout Sandals (16691) | 7.4 |  |  | 5.2 | 12.6 | 13.1 | 13.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Stormcloth Boots (10039) | 6.9 |  |  |  | 6.9 | 6.8 | 7.0 | guide: set not in the sim |  |
| 56 | Fiery Sandals (254111) | 5.5 |  |  |  | 5.5 | 5.8 | 6.2 | guide |  |
| 60 | Fire Striders (13369) | 4.1 |  |  |  | 4.1 | 4.1 | 4.2 | guide |  |

## finger (34 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 22.8 |  |  |  | 22.8 | 34.2 | 21.0 | top, current |  |
| 2 | Band of the Bound Wyrm (278395) | 15.8 |  |  |  | 15.8 | 27.6 | 13.1 | top, guide |  |
| 3 | Warden's Signet of Brilliance (275982) | 24.7 |  |  |  | 24.7 | 24.3 | 25.1 | top, current |  |
| 4 | Channeler's Ring (272406) | 14.3 |  |  |  | 14.3 | 24.0 | 13.4 | top, guide |  |
| 5 | Rune Band of Wizardry (22339) | 13.4 |  |  |  | 13.4 | 22.5 | 11.3 | top, guide |  |
| 6 | Watcher's Signet of Brilliance (275977) | 22.1 |  |  |  | 22.1 | 21.7 | 22.5 | top, guide |  |
| 7 | Eye of Orgrimmar (12545) | 20.1 |  |  |  | 20.1 | 20.1 | 20.8 | top, guide |  |
| 8 | Don Julio's Band (19325) | 11.3 |  |  |  | 11.3 | 20.6 | 9.4 | top, guide |  |
| 9 | Ring of Violet Diamonds (278921) | 19.6 |  |  |  | 19.6 | 19.5 | 20.5 | top |  |
| 10 | Dragonslayer's Signet (18403) | 18.7 |  |  |  | 18.7 | 18.8 | 19.9 | top |  |
| 11 | The Postmaster's Seal (13392) | 12.8 |  |  | 6.6 | 19.4 | 19.4 | 19.8 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 12 | Don Mauricio's Band of Domination (22433) | 18.7 |  |  |  | 18.7 | 18.3 | 19.0 | top, guide |  |
| 13 | Maiden's Circle (13001) | 18.1 |  |  |  | 18.1 | 18.0 | 18.8 | top, guide |  |
| 14 | Band of Fallen Ambition (280212) | 3.4 |  |  |  | 3.4 | 18.4 | 0.0 | top |  |
| 15 | Ring of Last Light (278311) | 10.9 |  |  |  | 10.9 | 18.3 | 9.4 | top |  |
| 16 | Tracker's Signet of Brilliance (275973) | 17.8 |  |  |  | 17.8 | 17.5 | 18.1 | top, guide |  |
| 17 | Jereman's Bauble (275738) | 16.8 |  |  |  | 16.8 | 16.9 | 17.8 | top, guide |  |
| 18 | Band of the Damned (276073) | 16.7 |  |  |  | 16.7 | 16.9 | 17.8 | top, guide |  |
| 19 | Gloomrunner's Ring (278426) | 3.2 |  |  |  | 3.2 | 17.3 | 0.0 | top, guide |  |
| 20 | Astraea's Promise (278498) | 15.4 |  |  |  | 15.4 | 15.7 | 16.5 | top |  |
| 21 | Initiate's Signet of Brilliance (275969) | 16.1 |  |  |  | 16.1 | 15.8 | 16.4 | top, guide |  |
| 22 | Ring of Demonic Guile (18314) | 5.7 |  |  |  | 5.7 | 15.8 | 5.1 | guide |  |
| 23 | Nighthunt Signet (278547) | 14.6 |  |  |  | 14.6 | 14.6 | 15.4 | top |  |
| 24 | Ring of Feral Hunger (279512) | 14.4 |  |  |  | 14.4 | 14.5 | 15.3 | top |  |
| 25 | Don Rodrigo's Band (21563) | 15.0 |  |  |  | 15.0 | 15.2 | 15.3 | top, guide |  |
| 26 | Darkened Apotheosis Signet (280213) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 27 | Blood of the Martyr (17045) | 13.5 |  |  |  | 13.5 | 13.6 | 14.4 | top, guide |  |
| 28 | Deep Rooted Ring (19109) | 13.5 |  |  |  | 13.5 | 13.6 | 14.4 | top |  |
| 31 | Advisor's Ring (19518) | 12.6 |  |  |  | 12.6 | 12.6 | 13.3 | guide |  |
| 33 | Loop of Lingering Echoes (278433) | 12.0 |  |  |  | 12.0 | 12.2 | 13.0 | conditional |  |
| 38 | Runed Ring of Intellect (862, suffix 214) | 10.5 |  |  |  | 10.5 | 10.8 | 11.6 | guide |  |
| 61 | Blessed Band of Light (272407) | 9.0 |  |  |  | 9.0 | 8.9 | 9.2 | guide |  |
| 77 | Flaming Band of Intellect (12926, suffix 176) | 6.4 |  |  |  | 6.4 | 6.7 | 7.2 | guide |  |
| 122 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 2.6 | 8.9 |  |  | 11.4 | 22.7 | 8.9 | top, current |  |
| 2 | Weakness Analyzer (272438) | 15.6 | 3.0 |  |  | 18.6 | 18.2 | 18.7 | top, current |  |
| 3 | Royal Seal of Eldre'Thalas (18467) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top, guide |  |
| 4 | Inverted Stopwatch (278975) | 12.0 |  |  |  | 12.0 | 13.4 | 15.0 | top |  |
| 5 | Cannonball Runner (13382) | 1.1 | 8.0 |  |  | 9.0 | 13.7 | 8.0 | top, conditional |  |
| 6 | Blackhand's Breadth (13965) | 9.1 | 4.2 |  |  | 13.4 | 13.3 | 13.6 | top, conditional |  |
| 7 | Briarwood Reed (12930) | 13.0 |  |  |  | 13.0 | 12.7 | 13.1 | top, guide |  |
| 8 | Left Tusk of Umbrinoth (278990) | 2.4 |  |  |  | 2.4 | 12.7 | 0.0 | top, conditional |  |
| 9 | Jewel of the Guard Captain (270225) | 11.5 |  |  |  | 11.5 | 11.3 | 11.7 | top, conditional |  |
| 10 | Smolderweb's Eye (13213) | 2.1 |  |  |  | 2.1 | 11.5 | 0.0 | top, guide |  |
| 11 | Infernal Lasso (219345) | 6.9 | 4.1 |  |  | 11.0 | 10.8 | 11.0 | top |  |
| 12 | Zarla's Snack Pouch (276744) | 9.5 |  |  |  | 9.5 | 9.3 | 9.6 | top |  |
| 13 | Draconic Infused Emblem (22268) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | top, guide |  |
| 14 | Eye of the Beast (13968) | 9.1 | -0.2 |  |  | 8.9 | 8.8 | 9.2 | top, guide |  |
| 15 | Rune of the Guard Captain (19120) | 1.5 |  |  |  | 1.5 | 8.1 | 0.0 | top, guide |  |
| 16 | Second Wind (11819) | 4.3 | 3.0 |  |  | 7.4 | 7.2 | 7.4 | top, guide |  |
| 17 | Bolt's Charged Eyeball (280032) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top, conditional |  |
| 18 | Serenity Field (272439) | 6.1 | -0.0 |  |  | 6.1 | 5.9 | 6.1 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top, conditional |  |
| 20 | Burst of Knowledge (11832) | 0.9 | 3.0 |  |  | 3.9 | 4.6 | 5.3 | top |  |
| 21 | Uther's Strength (11302) | 5.2 |  |  |  | 5.2 | 5.1 | 5.2 | top |  |
| 22 | Pimgib's Collar (18354) | 2.8 |  |  |  | 2.8 | 3.6 | 4.5 | top, guide |  |
| 23 | Everlook Pathcarver (274759) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | top |  |
| 24 | Barov Peasant Caller (14022) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | top |  |
| 25 | Everlook Delivery Bot (274760) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | guide |  |
| 37 | Golden Banana (270226) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | conditional |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Chained Essence of Eranikus (10455) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 49 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 51 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 52 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 72 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 1 | Soulrip Staff (278229) | 109.2 | 4.8 |  |  | 113.9 | 112.3 | 116.4 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 109.2 |  |  |  | 109.2 | 110.1 | 116.3 | top, top two-hand |  |
| 3 | Key to the Kingdom (228166) | 108.0 |  |  |  | 108.0 | 107.1 | 110.7 | top, top two-hand |  |
| 4 | Ironbark Staff (20220) | 99.3 |  |  |  | 99.3 | 97.7 | 101.4 | top, top two-hand, guide |  |
| 5 | Eventide Blade (278221) | 94.1 |  |  |  | 94.1 | 91.8 | 94.7 | top, top one-hand, current |  |
| 6 | Dream's Divide (279513) | 82.3 |  |  |  | 82.3 | 90.0 | 81.1 | top, top one-hand |  |
| 7 | Astralthorn Dagger (278454) | 88.4 |  |  |  | 88.4 | 86.5 | 88.8 | top, top one-hand |  |
| 8 | Mindfang (20214) | 85.4 |  |  |  | 85.4 | 83.4 | 86.0 | top, top one-hand, guide |  |
| 9 | Headmaster's Charge (13937) | 78.9 | 4.8 |  |  | 83.8 | 82.1 | 84.3 | top, top two-hand, guide |  |
| 10 | Rod of the Ogre Magi (18534) | 78.3 |  |  |  | 78.3 | 77.5 | 80.6 | top, top two-hand, guide |  |
| 11 | Felbrand (278985) | 76.0 |  |  |  | 76.0 | 76.0 | 79.9 | top, top one-hand |  |
| 12 | Gallowsbough (278664) | 76.6 |  |  |  | 76.6 | 76.3 | 79.9 | top, top two-hand |  |
| 13 | Stoneflower Staff (18353) | 77.3 |  |  |  | 77.3 | 76.6 | 79.8 | top, top two-hand, guide |  |
| 14 | Lord Valthalak's Staff of Command (22335) | 71.1 |  |  |  | 71.1 | 79.7 | 71.0 | top, top two-hand, guide |  |
| 15 | Staff of Sorrow (280082) | 66.1 |  |  |  | 66.1 | 79.5 | 64.6 | top, top two-hand, guide |  |
| 16 | Nanaya's Control Spire (280023) | 76.1 |  |  |  | 76.1 | 76.2 | 79.2 | top, top two-hand |  |
| 17 | Whiteout Staff (19101) | 72.0 |  |  |  | 72.0 | 71.2 | 74.3 | top, top two-hand, guide |  |
| 18 | Trindlehaven Staff (13161) | 69.2 |  |  |  | 69.2 | 69.0 | 72.5 | top, guide |  |
| 19 | Witchblade (13964) | 69.6 |  |  |  | 69.6 | 68.5 | 70.5 | top, top one-hand, guide |  |
| 20 | Grove Subjugator's Blade (287034) | 67.6 |  |  |  | 67.6 | 65.9 | 68.0 | top, top one-hand, guide |  |
| 21 | Darkspear Insurgent's Spellblade (272083) | 66.1 |  |  |  | 66.1 | 65.0 | 67.3 | top one-hand, top, guide |  |
| 25 | Blade of the New Moon (18372) | 64.5 |  |  |  | 64.5 | 62.7 | 64.8 | top one-hand, guide |  |
| 26 | Mind Carver (18396) | 62.4 |  |  |  | 62.4 | 60.8 | 62.7 | guide |  |
| 27 | Blade of Necromancy (22332) | 62.4 |  |  |  | 62.4 | 60.8 | 62.7 | top one-hand |  |
| 28 | Spire of the Stoneshaper (12532) | 60.8 |  |  |  | 60.8 | 60.0 | 62.4 | unvalued: unmodelled use |  |
| 30 | Inventor's Focal Sword (17719) | 61.1 |  |  |  | 61.1 | 59.7 | 61.6 | guide |  |
| 31 | Blade of Eternal Darkness (17780) | 53.7 | 7.4 |  |  | 61.1 | 59.7 | 61.3 | guide |  |
| 32 | Arbiter's Blade (11784) | 55.1 |  |  |  | 55.1 | 60.5 | 54.2 | guide |  |
| 38 | Solstice Staff of Magic (15278, suffix 990713) | 53.2 |  |  |  | 53.2 | 53.0 | 55.5 | guide |  |
| 41 | Holy War Sword of Magic (15221, suffix 990634) | 53.2 |  |  |  | 53.2 | 52.3 | 54.4 | guide |  |
| 76 | Elemental Mage Staff (944) | 30.9 |  |  |  | 30.9 | 32.2 | 33.1 | guide |  |
| 82 | Secare'alas, Edge of Shattering Skies (278461) | 2.8 |  |  |  | 2.8 | 15.0 | 0.0 | conditional |  |
| 84 | Yjn'raathma, Sword of the Still Wind (278224) | 2.4 |  |  |  | 2.4 | 12.7 | 0.0 | conditional |  |
| 88 | Ironwood Blade (279259) | 2.1 |  |  |  | 2.1 | 11.5 | 0.0 | guide |  |
| 115 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 117 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 121 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 122 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 124 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 125 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 126 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 131 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 142 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 153 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 158 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 174 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 175 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 542 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 22.9 | 15.6 |  |  | 38.5 | 38.7 | 39.8 | top, current |  |
| 2 | Book of the Dead (13353) | 16.9 | 16.1 |  |  | 33.0 | 33.4 | 34.4 | top, guide |  |
| 3 | Therazane's Touch (19315) | 25.1 |  |  |  | 25.1 | 24.5 | 25.2 | top, guide |  |
| 4 | Tome of Shadow Force (19309) | 22.7 |  |  |  | 22.7 | 22.1 | 22.8 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 20.4 |  |  |  | 20.4 | 20.3 | 21.3 | top, guide |  |
| 6 | Tome of the Lost (22253) | 17.8 |  |  |  | 17.8 | 17.6 | 18.4 | top, guide |  |
| 7 | Spirit of Aquementas (11904) | 18.2 |  |  |  | 18.2 | 17.7 | 18.3 | top, guide |  |
| 8 | Scepter of Interminable Focus (22329) | 13.1 |  |  |  | 13.1 | 18.1 | 13.0 | top, guide |  |
| 9 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 16.8 |  |  |  | 16.8 | 16.4 | 16.9 | top, guide |  |
| 10 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 16.8 |  |  |  | 16.8 | 16.4 | 16.9 | top |  |
| 11 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 16.8 |  |  |  | 16.8 | 16.4 | 16.9 | top |  |
| 12 | Elegant Scepter of Magic (15940, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 13 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 14 | Astral Orb of Magic (15987, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 15 | Resplendent Orb of Magic (15988, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.7 | top |  |
| 16 | Drakestone of Shadow Wrath (10796, suffix 1851) | 15.4 |  |  |  | 15.4 | 15.0 | 15.5 | top |  |
| 17 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 15.4 |  |  |  | 15.4 | 15.0 | 15.5 | top |  |
| 18 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 15.4 |  |  |  | 15.4 | 15.0 | 15.5 | top |  |
| 19 | Despair's End (278405) | 13.6 |  |  |  | 13.6 | 13.8 | 14.7 | top, guide |  |
| 20 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 21 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 22 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 14.7 |  |  |  | 14.7 | 14.2 | 14.7 | top |  |
| 23 | Globe of D'sak (13261) | 13.7 |  |  |  | 13.7 | 13.8 | 14.7 | guide |  |
| 30 | Lei of the Lifegiver (19312) | 10.9 |  |  |  | 10.9 | 11.1 | 11.9 | guide |  |
| 40 | Tome of Sacrifice (18602) | 9.5 |  |  |  | 9.5 | 9.3 | 9.6 | guide |  |
| 48 | Testament of Hope (13315) | 5.4 |  |  |  | 5.4 | 5.4 | 5.5 | unvalued: unmodelled use |  |
| 50 | Tome of Fiery Arcana (19311) | 5.0 |  |  |  | 5.0 | 4.9 | 5.0 | guide |  |
| 57 | Lapidis Tankard of Tidesippe (4696) | 2.3 |  |  |  | 2.3 | 2.7 | 2.9 | guide: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 14.3 |  |  |  | 14.3 | 14.3 | 15.0 | top, current | yes |
| 2 | Sorrow's Reflection (278667) | 11.5 |  |  |  | 11.5 | 11.3 | 11.7 | top |  |
| 3 | Bonecreeper Stylus (13938) | 11.1 |  |  |  | 11.1 | 11.0 | 11.6 | top, guide |  |
| 4 | Oblivion's Touch (18761) | 10.0 |  |  |  | 10.0 | 10.0 | 10.6 | top, guide |  |
| 5 | Skul's Ghastly Touch (13396) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 9.5 |  |  |  | 9.5 | 9.3 | 9.6 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 9.5 |  |  |  | 9.5 | 9.3 | 9.6 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 8.1 |  |  |  | 8.1 | 8.0 | 8.1 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 7.3 |  |  |  | 7.3 | 7.1 | 7.4 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 7.3 |  |  |  | 7.3 | 7.1 | 7.4 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.9 |  |  |  | 6.9 | 6.8 | 7.0 | top, guide |  |
| 16 | Wand of Pale Light (278305) | 6.9 |  |  |  | 6.9 | 6.8 | 7.0 | top |  |
| 17 | Tidesong Wand (276735) | 5.8 |  |  |  | 5.8 | 5.9 | 6.3 | top, guide |  |
| 18 | Torch of Light (279246) | 5.7 |  |  |  | 5.7 | 5.7 | 5.9 | top, guide |  |
| 19 | Satyr's Touch (287036) | 1.1 |  |  |  | 1.1 | 5.8 | 0.0 | top, guide |  |
| 20 | Wand of Eternal Light (22254) | 4.7 |  |  |  | 4.7 | 5.0 | 5.6 | top, guide |  |
| 21 | Sparklance Wand (280031) | 4.8 |  |  |  | 4.8 | 4.8 | 4.9 | top |  |
| 22 | Noxious Shooter (17745) | 4.3 |  |  |  | 4.3 | 4.2 | 4.4 | guide |  |
| 26 | Pyric Caduceus (11748) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | guide |  |

