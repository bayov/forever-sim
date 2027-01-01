# Shortlist: destruction

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ca1c8b7a317d7d12a98c`, in 44s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.2% (below 17% spell hit).

Final set: spell hit 16.7% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 9.2290, SpellHaste 7.1429, Hit 4.3040, SpellPenetration 1.1245, SpellPower 0.8227, SpellDamage 0.8227
- below 17% spell hit: Crit 9.5302, Hit 9.4448, SpellHaste 5.4778, SpellPenetration 1.1822, SpellPower 0.8053, SpellDamage 0.8053
- above 17% spell hit: Crit 9.1407, SpellHaste 6.5848, SpellPenetration 1.1389, MeleeHaste 1.0770, SpellPower 0.8299, SpellDamage 0.8299

## head (35 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 32.4 |  |  | 5.9 | 38.3 | 44.6 | 34.3 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Crown of the Hollow Queen (278615) | 36.6 |  |  |  | 36.6 | 42.2 | 33.1 | top, current | yes |
| 3 | Tempestwing Circlet (278280) | 39.1 |  |  |  | 39.1 | 40.1 | 40.2 | top |  |
| 4 | Spellweaver's Turban (22267) | 32.7 |  |  |  | 32.7 | 36.8 | 29.1 | top, guide |  |
| 5 | Hood of Twisted Renewal (278247) | 34.4 |  |  |  | 34.4 | 35.3 | 35.6 | top |  |
| 6 | Shawl of the Seventh Vision (279484) | 31.3 |  |  |  | 31.3 | 35.4 | 27.8 | top |  |
| 7 | Deathmist Mask (226909) | 25.9 |  |  | 3.2 | 29.1 | 35.0 | 25.6 | top, guide |  |
| 8 | Nemesis Skullcap (16929) | 31.4 |  |  |  | 31.4 | 31.4 | 32.3 | top |  |
| 9 | Circlet of Preserved Moments (278940) | 31.2 |  |  |  | 31.2 | 31.8 | 32.2 | top |  |
| 10 | Crimson Felt Hat (18727) | 28.4 |  |  |  | 28.4 | 28.1 | 29.3 | top, guide |  |
| 11 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.7 | 28.6 | top |  |
| 12 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 13 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top, guide |  |
| 14 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 15 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 16 | The Postmaster's Band (13390) | 20.3 |  |  | 6.3 | 26.7 | 27.2 | 27.9 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 17 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 25.6 |  |  |  | 25.6 | 25.0 | 25.8 | top |  |
| 18 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 25.6 |  |  |  | 25.6 | 25.0 | 25.8 | top |  |
| 19 | Cap of the Scarlet Savant (12752) | 24.1 |  |  |  | 24.1 | 25.6 | 24.5 | top |  |
| 20 | Dreadmist Mask (16698) | 19.1 |  |  | 4.9 | 24.1 | 24.5 | 25.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.3 | 25.1 | top |  |
| 23 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.3 | 25.1 | top |  |
| 24 | Felcloth Hood (14111) | 23.6 |  |  |  | 23.6 | 23.5 | 24.0 | guide |  |
| 25 | Magister's Crown (16686) | 17.5 |  |  | 4.9 | 22.5 | 23.6 | 23.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Brewmancer Nightcap (276877) | 22.3 |  |  |  | 22.3 | 22.2 | 22.7 | guide |  |
| 28 | Spellpower Goggles Xtreme Plus (15999) | 22.2 |  |  |  | 22.2 | 21.7 | 22.4 | guide |  |
| 29 | Cowl of Dark Ambition (280072) | 21.8 |  |  |  | 21.8 | 22.1 | 22.4 | guide |  |
| 30 | Dreamweave Circlet (10041) | 21.2 |  |  |  | 21.2 | 20.9 | 22.1 | guide |  |
| 33 | Devout Crown (16693) | 14.0 |  |  | 4.9 | 18.9 | 19.4 | 20.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 19.0 |  |  |  | 19.0 | 19.4 | 19.6 | guide |  |
| 38 | Ironweave Cowl (22302) | 13.3 |  |  | 4.9 | 18.2 | 18.7 | 18.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Crown of Maldazzar (284065) | 16.6 |  |  |  | 16.6 | 16.2 | 16.7 | guide |  |
| 45 | Mooncloth Circlet (14140) | 15.4 |  |  |  | 15.4 | 14.6 | 16.1 | guide |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 28.6 |  |  |  | 28.6 | 34.1 | 24.3 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 24.9 |  |  |  | 24.9 | 25.2 | 25.0 | top |  |
| 3 | Orb of the Darkmoon (19426) | 18.9 |  |  |  | 18.9 | 18.2 | 19.3 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 14.0 |  |  |  | 14.0 | 19.3 | 10.0 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 13.5 |  |  |  | 13.5 | 19.0 | 9.1 | top |  |
| 6 | Dark Advisor's Pendant (18691) | 16.1 |  |  |  | 16.1 | 16.1 | 16.4 | top, guide |  |
| 7 | Whisperchain Amulet (278453) | 15.8 |  |  |  | 15.8 | 16.0 | 15.8 | top |  |
| 8 | Umbrinoth's Heart (278913) | 14.6 |  |  |  | 14.6 | 14.4 | 15.4 | top |  |
| 9 | Hunter's Trophy (278980) | 6.9 |  |  |  | 6.9 | 15.1 | 0.0 | top, conditional |  |
| 10 | Lady Maye's Pendant (14558) | 14.4 |  |  |  | 14.4 | 15.1 | 15.0 | top |  |
| 11 | Star of Mystaria (12103) | 8.2 |  |  |  | 8.2 | 15.0 | 3.1 | top, guide |  |
| 12 | Beads of Ogre Mojo (22149) | 14.1 |  |  |  | 14.1 | 14.4 | 14.5 | top, guide |  |
| 13 | Emberfury Talisman (12929) | 14.2 |  |  |  | 14.2 | 14.4 | 14.1 | top, guide |  |
| 14 | Locket of Forbidden Love (279498) | 13.8 |  |  |  | 13.8 | 14.3 | 13.7 | top |  |
| 15 | Skywarden Pendant (278298) | 8.9 |  |  |  | 8.9 | 14.2 | 4.6 | top |  |
| 16 | Conqueror's Pendant (270126) | 13.1 |  |  |  | 13.1 | 13.1 | 13.6 | top |  |
| 17 | Tempest Talisman (18317) | 13.1 |  |  |  | 13.1 | 13.5 | 13.5 | top, guide |  |
| 18 | Demon Worshipper's Necklace (287035) | 12.7 |  |  |  | 12.7 | 13.1 | 13.2 | top, guide |  |
| 19 | Archlight Talisman (15856) | 12.7 |  |  |  | 12.7 | 12.9 | 13.1 | top, guide |  |
| 20 | Seed of Unreason (278271) | 11.8 |  |  |  | 11.8 | 12.5 | 11.9 | top |  |
| 22 | Museum Keeper's Chain (281636) | 11.9 |  |  |  | 11.9 | 12.1 | 12.2 | top, guide |  |
| 23 | Illegible Dogtags (274384) | 11.8 |  |  |  | 11.8 | 11.8 | 12.0 | top, guide |  |
| 24 | Jeweled Amulet of Cainwyn (1443) | 11.0 |  |  |  | 11.0 | 11.3 | 11.9 | top |  |
| 25 | Courier's Clasp (279833) | 10.1 |  |  |  | 10.1 | 10.1 | 10.7 | top, conditional |  |
| 26 | Animated Chain Necklace (18723) | 9.7 |  |  |  | 9.7 | 9.3 | 10.1 | top |  |
| 28 | Anastari Heirloom (18728) | 9.9 |  |  |  | 9.9 | 9.8 | 10.0 | guide |  |
| 66 | Lei of Lilies (1315) | 1.4 |  |  |  | 1.4 | 1.0 | 2.0 | unvalued: unmodelled use |  |
| 67 | Lady Alizabeth's Pendant (13002) | 1.4 |  |  |  | 1.4 | 1.0 | 2.0 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (35 of 352 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 37.1 |  |  |  | 37.1 | 44.6 | 30.7 | top, current | yes |
| 2 | Demonheart Spaulders (280882) | 30.7 |  |  | 5.9 | 36.6 | 42.3 | 32.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Spaulders (273942) | 26.9 |  |  | 5.9 | 32.8 | 38.0 | 29.3 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Dreamless Sky Epaulets (278441) | 28.7 |  |  |  | 28.7 | 36.3 | 23.3 | top, guide |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 35.7 |  |  |  | 35.7 | 36.2 | 36.2 | top |  |
| 6 | Mantle of the Timbermaw (19050) | 26.9 |  |  |  | 26.9 | 27.5 | 27.3 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 24.8 |  |  |  | 24.8 | 26.1 | 25.5 | top |  |
| 8 | Argent Shoulders (19059) | 21.2 |  |  |  | 21.2 | 20.6 | 21.7 | top, guide |  |
| 9 | Burial Shawl (18681) | 21.0 |  |  |  | 21.0 | 21.3 | 21.6 | top, guide |  |
| 10 | Shroud of the Nathrezim (18720) | 20.3 |  |  |  | 20.3 | 20.9 | 21.0 | top, guide |  |
| 11 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top |  |
| 12 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top, guide |  |
| 13 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top |  |
| 14 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top |  |
| 15 | Deathmist Mantle (226912) | 16.6 |  |  | 3.2 | 19.9 | 20.5 | 20.4 | top, guide |  |
| 16 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 17 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 18 | Legion Commander Mantle (278922) | 18.5 |  |  |  | 18.5 | 19.1 | 19.2 | top |  |
| 19 | Felcloth Shoulders (14112) | 18.4 |  |  |  | 18.4 | 17.9 | 18.8 | top, guide |  |
| 20 | Defiler's Epaulets (20176) | 14.8 |  |  | 3.1 | 17.8 | 18.7 | 18.8 | top, guide |  |
| 21 | Dreadmist Mantle (16701) | 13.3 |  |  | 4.9 | 18.2 | 18.7 | 18.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Magister's Mantle (16689) | 12.8 |  |  | 4.9 | 17.7 | 18.6 | 18.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Darkspear Shoulderpads (272103) | 17.5 |  |  |  | 17.5 | 18.5 | 18.4 | guide |  |
| 27 | Thuzadin Mantle (22412) | 17.4 |  |  |  | 17.4 | 17.9 | 18.0 | guide |  |
| 28 | Necropile Mantle (14633) | 11.4 |  |  | 5.5 | 16.8 | 16.9 | 17.6 | guide |  |
| 29 | Sunderseer Mantle (13185) | 15.8 |  |  |  | 15.8 | 16.2 | 16.8 | guide |  |
| 31 | Soulstealer Mantle (13374) | 10.5 |  |  |  | 10.5 | 16.6 | 6.8 | guide |  |
| 32 | Kentic Amice (11624) | 15.8 |  |  |  | 15.8 | 15.9 | 16.5 | guide |  |
| 33 | Rotgrip Mantle (17732) | 15.8 |  |  |  | 15.8 | 16.3 | 16.4 | guide |  |
| 37 | Devout Mantle (16695) | 10.1 |  |  | 4.9 | 15.0 | 15.6 | 16.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ironweave Mantle (22305) | 10.5 |  |  | 4.9 | 15.4 | 15.8 | 15.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Deadwalker Mantle (14538) | 14.9 |  |  |  | 14.9 | 15.1 | 15.3 | guide |  |
| 41 | Runecloth Shoulders (13867) | 14.1 |  |  |  | 14.1 | 14.6 | 14.6 | guide |  |
| 42 | Ghostweave Mantle (254127) | 13.5 |  |  |  | 13.5 | 12.8 | 14.1 | guide |  |
| 60 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 947 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 23.2 |  |  |  | 23.2 | 28.9 | 18.9 | top, current | yes |
| 2 | Decayer's Drape (278270) | 23.1 |  |  |  | 23.1 | 28.2 | 19.0 | top |  |
| 3 | Arcanoweave Cloak (272411) | 19.7 |  |  |  | 19.7 | 24.9 | 15.8 | top, guide |  |
| 4 | Drape of the Black March (278917) | 22.9 |  |  |  | 22.9 | 23.5 | 23.0 | top |  |
| 5 | Sapphiron Drape (17078) | 22.5 |  |  |  | 22.5 | 22.8 | 22.9 | top |  |
| 6 | Cloak of Wild Majesty (280205) | 20.6 |  |  |  | 20.6 | 18.8 | 21.0 | top |  |
| 7 | Fel Cape (279269) | 19.6 |  |  |  | 19.6 | 19.7 | 19.6 | top, guide |  |
| 8 | Eskhandar's Pelt (18204) | 13.5 |  |  |  | 13.5 | 19.0 | 9.1 | top, conditional |  |
| 9 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 14.6 |  |  |  | 14.6 | 14.6 | 15.1 | top, guide |  |
| 10 | Master's Cloak of Magic (10249, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top, guide |  |
| 11 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 12 | Masterwork Cape of Magic (10267, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 13 | Supreme Cape of Magic (15437, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 14 | Hide of the Wild (18510) | 14.3 |  |  |  | 14.3 | 14.5 | 14.7 | top, guide |  |
| 15 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top |  |
| 16 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top |  |
| 17 | Amplifying Cloak (18350) | 13.7 |  |  |  | 13.7 | 13.0 | 14.3 | top, guide |  |
| 18 | Spritecaster Cape (11623) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top, guide |  |
| 19 | Shroud of Vitality (278317) | 13.3 |  |  |  | 13.3 | 12.9 | 14.2 | top |  |
| 20 | Shroud of the Exile (15421) | 13.4 |  |  |  | 13.4 | 13.4 | 14.0 | top, guide |  |
| 21 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 22 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 23 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 24 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 26 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 39 | Deep Woodlands Cloak (19121) | 12.4 |  |  |  | 12.4 | 12.6 | 12.8 | guide |  |
| 46 | Frostwolf Advisor's Cloak (19085) | 11.5 |  |  |  | 11.5 | 11.3 | 11.6 | guide |  |
| 47 | Cloak of the Cosmos (18389) | 9.7 |  |  |  | 9.7 | 10.2 | 10.2 | guide |  |
| 49 | Runecloth Cloak (13860) | 9.7 |  |  |  | 9.7 | 9.9 | 10.0 | guide |  |
| 53 | Cloak of Flames (3475) | 4.3 |  |  |  | 4.3 | 9.4 | 0.0 | guide |  |
| 85 | Mageflame Cloak (13007) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | guide |  |

## chest (33 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Robes (280883) | 31.1 |  |  | 5.9 | 37.0 | 48.2 | 28.6 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Robe of Withered Boughs (278236) | 36.7 |  |  |  | 36.7 | 47.0 | 28.6 | top, current | yes |
| 3 | Robe of the Void (14153) | 40.4 |  |  |  | 40.4 | 40.0 | 41.0 | top, guide: unmodelled use |  |
| 4 | Vest of Unshackled Beasts (278541) | 36.8 |  |  |  | 36.8 | 37.6 | 37.7 | top, conditional |  |
| 5 | Robes of Dark Summons (280057) | 25.0 |  |  |  | 25.0 | 33.9 | 17.4 | top, guide |  |
| 6 | Darlissa's Embrace (278964) | 31.4 |  |  |  | 31.4 | 31.3 | 31.7 | top |  |
| 7 | Robe of Winter Night (14136) | 31.0 |  |  |  | 31.0 | 30.9 | 31.6 | top, guide |  |
| 8 | Alanna's Embrace (13314) | 30.2 |  |  |  | 30.2 | 31.0 | 31.0 | top, guide |  |
| 9 | The Postmaster's Tunic (13388) | 21.4 |  |  | 6.3 | 27.7 | 28.0 | 28.8 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.7 | 28.6 | top |  |
| 11 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.7 | 28.6 | top |  |
| 12 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.7 | 28.6 | top, guide |  |
| 13 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.7 | 28.6 | top |  |
| 14 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.7 | 28.6 | top |  |
| 15 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.7 | 28.6 | top |  |
| 16 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 17 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 18 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 19 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 20 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 21 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 22 | Robe of Everlasting Night (18385) | 26.4 |  |  |  | 26.4 | 26.3 | 27.1 | guide |  |
| 29 | Deathmist Robe (226906) | 21.1 |  |  | 3.2 | 24.3 | 24.9 | 25.6 | set partner |  |
| 32 | Felcloth Robe (14106) | 24.9 |  |  |  | 24.9 | 24.3 | 25.1 | guide |  |
| 37 | Magister's Robes (16688) | 18.5 |  |  | 4.9 | 23.5 | 24.2 | 24.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Necropile Robe (14626) | 16.9 |  |  | 5.5 | 22.3 | 22.2 | 23.3 | guide |  |
| 43 | Robes of the Royal Crown (11924) | 21.4 |  |  |  | 21.4 | 21.4 | 22.3 | guide |  |
| 51 | Devout Robe (16690) | 14.0 |  |  | 4.9 | 18.9 | 19.4 | 20.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Luxurious Smoking Jacket (276394) | 19.1 |  |  |  | 19.1 | 19.6 | 19.7 | guide |  |
| 60 | Dreadmist Robe (16700) | 10.2 |  |  | 4.9 | 15.2 | 16.0 | 16.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Ironweave Robe (22301) | 7.6 |  |  | 4.9 | 12.5 | 13.4 | 13.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Robes of Fiery Devastation (279266) | 10.2 |  |  |  | 10.2 | 11.2 | 10.9 | guide |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 17.8 |  |  |  | 17.8 | 22.3 | 14.1 | top |  |
| 2 | Bracers of the Unmade King (280208) | 21.6 |  |  |  | 21.6 | 22.0 | 22.1 | top | yes |
| 3 | Dryad's Wrist Bindings (19595) | 21.0 |  |  |  | 21.0 | 20.8 | 21.7 | top, current |  |
| 4 | Dryad's Wrist Bindings (19596) | 18.7 |  |  |  | 18.7 | 18.4 | 19.3 | top |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top, guide |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 8 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top |  |
| 9 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top |  |
| 10 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top, guide |  |
| 11 | Necropile Cuffs (14629) | 8.4 |  |  | 5.5 | 13.9 | 14.2 | 14.4 | top, guide |  |
| 12 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 13 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 14 | Deathmist Bracers (226907) | 10.3 |  |  | 3.2 | 13.5 | 13.9 | 13.9 | top, guide |  |
| 15 | Sublime Wristguards (18497) | 13.3 |  |  |  | 13.3 | 13.3 | 13.9 | top, guide |  |
| 16 | Black Court Bindings (279047) | 8.6 |  |  |  | 8.6 | 13.7 | 4.4 | top, guide |  |
| 17 | Shackles of Lost Sisters (278505) | 12.7 |  |  |  | 12.7 | 12.1 | 13.4 | top |  |
| 18 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 13.1 |  |  |  | 13.1 | 12.8 | 13.3 | top |  |
| 19 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 13.1 |  |  |  | 13.1 | 12.8 | 13.3 | top |  |
| 20 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 13.1 |  |  |  | 13.1 | 12.8 | 13.3 | top |  |
| 21 | Dreadmist Bracers (16703) | 7.7 |  |  | 4.9 | 12.6 | 12.9 | 13.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Ironweave Bracers (22313) | 4.4 |  |  | 4.9 | 9.3 | 12.3 | 7.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Runecloth Cuffs (254123) | 11.9 |  |  |  | 11.9 | 12.1 | 12.2 | guide |  |
| 24 | Devout Bracers (16697) | 6.5 |  |  | 4.9 | 11.4 | 11.4 | 12.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Magister's Bindings (16683) | 6.5 |  |  | 4.9 | 11.4 | 11.9 | 12.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Netherpearl Cuffs (254067) | 11.4 |  |  |  | 11.4 | 11.4 | 11.9 | guide |  |
| 30 | Cultist's Cuffs (284104) | 10.6 |  |  |  | 10.6 | 10.2 | 11.0 | guide |  |
| 31 | Manacle Cuffs (11962) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | guide |  |
| 34 | Funeral Cuffs (12626) | 8.9 |  |  |  | 8.9 | 9.4 | 9.3 | guide |  |
| 36 | Nethergeld Cuffs (254061) | 8.2 |  |  |  | 8.2 | 8.2 | 8.7 | guide |  |
| 37 | Aristocratic Cuffs (12546) | 7.5 |  |  |  | 7.5 | 8.1 | 8.0 | guide |  |
| 38 | Earthenweave Cuffs (254131) | 7.5 |  |  |  | 7.5 | 7.1 | 8.0 | guide |  |
| 39 | Wyrmthalak's Shackles (13958) | 7.2 |  |  |  | 7.2 | 6.6 | 7.8 | guide |  |
| 42 | Magiskull Cuffs (13107) | 4.8 |  |  |  | 4.8 | 5.5 | 5.3 | guide |  |
| 43 | Netherflame Cuffs (254065) | 4.2 |  |  |  | 4.2 | 4.3 | 4.6 | guide |  |

## hands (29 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 38.9 |  |  |  | 38.9 | 39.6 | 39.4 | top, current | yes |
| 2 | Mirewoven Mitts (278413) | 27.7 |  |  |  | 27.7 | 33.6 | 23.5 | top |  |
| 3 | Demonheart Gloves (280888) | 26.9 |  |  | 5.9 | 32.8 | 33.5 | 33.3 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Demonheart Gloves (273941) | 23.6 |  |  | 5.9 | 29.5 | 30.1 | 29.9 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Grips of Tortured Worlds (278923) | 28.0 |  |  |  | 28.0 | 29.7 | 28.0 | top |  |
| 6 | Deathmist Wraps (226911) | 18.7 |  |  | 3.2 | 21.9 | 27.4 | 18.0 | top, guide |  |
| 7 | Sandworm Skin Gloves (20716) | 23.6 |  |  |  | 23.6 | 23.4 | 24.0 | top |  |
| 8 | Felcloth Gloves (18407) | 22.8 |  |  |  | 22.8 | 22.3 | 23.0 | top, guide |  |
| 9 | Hands of Power (13253) | 22.2 |  |  |  | 22.2 | 22.0 | 23.0 | top, guide |  |
| 10 | Gloves of Flourishing Grace (278407) | 21.4 |  |  |  | 21.4 | 22.1 | 21.8 | top |  |
| 11 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top, guide |  |
| 12 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top |  |
| 13 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 14 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 15 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 18.7 |  |  |  | 18.7 | 18.2 | 18.8 | top |  |
| 16 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 18.7 |  |  |  | 18.7 | 18.2 | 18.8 | top |  |
| 17 | Compound Gloves (287018) | 13.4 |  |  |  | 13.4 | 18.3 | 9.1 | top |  |
| 18 | Earth Warder's Gloves (21318) | 18.1 |  |  |  | 18.1 | 17.7 | 18.3 | top, guide |  |
| 19 | Dreadmist Wraps (16705) | 8.2 |  |  | 4.9 | 13.1 | 18.2 | 9.6 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.6 | 18.1 | top |  |
| 21 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.6 | 18.1 | top |  |
| 22 | Mana Shaping Handwraps (22256) | 16.9 |  |  |  | 16.9 | 16.9 | 17.6 | top, guide |  |
| 23 | Black Gloves (254101) | 16.7 |  |  |  | 16.7 | 16.6 | 17.4 | guide |  |
| 25 | Magister's Gloves (16684) | 11.0 |  |  | 4.9 | 16.0 | 16.0 | 17.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Raider Handwraps (272097) | 14.2 |  |  |  | 14.2 | 15.2 | 15.0 | guide |  |
| 34 | Devout Gloves (16692) | 8.5 |  |  | 4.9 | 13.5 | 13.3 | 14.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Gloves of Shadowy Mist (18306) | 13.2 |  |  |  | 13.2 | 13.2 | 13.7 | guide |  |
| 43 | Ironweave Gloves (22304) | 6.5 |  |  | 4.9 | 11.4 | 12.1 | 11.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Inferno Gloves (18408) | 6.9 |  |  |  | 6.9 | 7.2 | 7.2 | guide |  |

## waist (31 of 323 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 31.1 |  |  |  | 31.1 | 36.7 | 27.6 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 30.2 |  |  |  | 30.2 | 30.9 | 30.7 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 22.4 |  |  | 3.1 | 25.5 | 25.9 | 25.7 | top, guide |  |
| 4 | Webwoven Sash (278659) | 19.5 |  |  |  | 19.5 | 25.1 | 15.8 | top, guide |  |
| 5 | Defiance Waistcord (278986) | 23.5 |  |  |  | 23.5 | 23.5 | 24.6 | top |  |
| 6 | Belt of Restorative Gales (278272) | 22.1 |  |  |  | 22.1 | 21.9 | 23.3 | top |  |
| 7 | Magician's Cord (272393) | 22.4 |  |  |  | 22.4 | 23.1 | 23.2 | top, guide |  |
| 8 | Cincture of Possession (278428) | 22.5 |  |  |  | 22.5 | 23.2 | 23.1 | top |  |
| 9 | Ban'thok Sash (11662) | 17.0 |  |  |  | 17.0 | 22.4 | 13.1 | top, guide |  |
| 10 | Deathmist Belt (226905) | 16.5 |  |  | 3.2 | 19.8 | 20.0 | 20.6 | top, guide |  |
| 11 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top, guide |  |
| 12 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 13 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 14 | Dreadmist Belt (16702) | 13.3 |  |  | 4.9 | 18.3 | 18.5 | 19.1 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 18.7 |  |  |  | 18.7 | 18.2 | 18.8 | top |  |
| 16 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 18.7 |  |  |  | 18.7 | 18.2 | 18.8 | top |  |
| 17 | Magister's Belt (16685) | 12.8 |  |  | 4.9 | 17.8 | 18.6 | 18.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Defiler's Cloth Girdle (20165) | 18.0 |  |  |  | 18.0 | 18.4 | 18.2 | top |  |
| 19 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.6 | 18.1 | top |  |
| 20 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.6 | 18.1 | top |  |
| 21 | Frostwolf Cloth Belt (19090) | 17.6 |  |  |  | 17.6 | 17.8 | 18.0 | top, guide |  |
| 22 | Sash of the Broodmother (278548) | 16.1 |  |  |  | 16.1 | 16.0 | 16.9 | top |  |
| 25 | Dustfeather Sash (12589) | 15.6 |  |  |  | 15.6 | 16.3 | 16.2 | guide |  |
| 26 | Black Waistcord (254087) | 15.7 |  |  |  | 15.7 | 15.8 | 16.1 | guide |  |
| 29 | Devout Belt (16696) | 9.8 |  |  | 4.9 | 14.7 | 15.3 | 15.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Thuzadin Sash (18740) | 14.3 |  |  |  | 14.3 | 14.3 | 15.2 | guide |  |
| 34 | Satyrmane Sash (17755) | 14.3 |  |  |  | 14.3 | 14.5 | 14.7 | guide |  |
| 35 | Wisdom of the Timbermaw (19047) | 13.9 |  |  |  | 13.9 | 14.0 | 14.7 | guide |  |
| 36 | Valconian Sash (12083) | 14.0 |  |  |  | 14.0 | 13.7 | 14.1 | guide |  |
| 37 | Oddly Magical Belt (18475) | 13.2 |  |  |  | 13.2 | 12.9 | 13.3 | guide |  |
| 39 | Ironweave Belt (22306) | 6.5 |  |  | 4.9 | 11.4 | 12.1 | 11.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (31 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 46.7 |  |  |  | 46.7 | 51.8 | 43.3 | top, current | yes |
| 2 | Dreadspun Legwraps (278934) | 35.8 |  |  |  | 35.8 | 43.9 | 29.7 | top |  |
| 3 | Wildweave Pants (278389) | 35.0 |  |  |  | 35.0 | 43.7 | 28.9 | top, guide |  |
| 4 | Demonheart Leggings (280886) | 30.8 |  |  | 5.9 | 36.7 | 43.5 | 32.3 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Moonscribe Trousers (278520) | 34.7 |  |  |  | 34.7 | 40.8 | 31.5 | top |  |
| 6 | Demonheart Leggings (273940) | 27.5 |  |  | 5.9 | 33.4 | 39.2 | 29.8 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 7 | Deathmist Leggings (226910) | 21.7 |  |  | 3.2 | 24.9 | 30.6 | 21.3 | top, guide |  |
| 8 | Outrider's Silk Leggings (22747) | 29.3 |  |  |  | 29.3 | 29.4 | 30.5 | top, guide |  |
| 9 | Leggings of Torment (22342) | 28.0 |  |  |  | 28.0 | 28.2 | 28.7 | top, guide |  |
| 10 | Skyshroud Leggings (13170) | 28.1 |  |  |  | 28.1 | 28.1 | 28.6 | top, guide |  |
| 11 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top, guide |  |
| 12 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 13 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 27.6 |  |  |  | 27.6 | 27.0 | 27.9 | top |  |
| 14 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 27.0 |  |  |  | 27.0 | 26.3 | 27.2 | top |  |
| 15 | Legwraps of Gathering Flame (278970) | 26.4 |  |  |  | 26.4 | 27.2 | 26.9 | top |  |
| 16 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 25.6 |  |  |  | 25.6 | 25.0 | 25.8 | top |  |
| 17 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 25.6 |  |  |  | 25.6 | 25.0 | 25.8 | top |  |
| 18 | Lucid Slumber Leggings (278448) | 24.2 |  |  |  | 24.2 | 24.0 | 25.6 | top |  |
| 19 | The Postmaster's Trousers (13389) | 17.8 |  |  | 6.3 | 24.1 | 24.2 | 25.3 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 20 | Magister's Leggings (16687) | 15.9 |  |  | 4.9 | 20.8 | 25.3 | 18.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.3 | 25.1 | top |  |
| 22 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.3 | 25.1 | top |  |
| 23 | Ghostweave Pants (14144) | 23.3 |  |  |  | 23.3 | 22.2 | 24.3 | guide |  |
| 28 | Spiritshroud Leggings (12965) | 21.7 |  |  |  | 21.7 | 21.5 | 22.9 | guide |  |
| 29 | Spellshock Leggings (9484) | 21.7 |  |  |  | 21.7 | 21.8 | 22.2 | guide |  |
| 30 | Dreadmist Leggings (16699) | 15.8 |  |  | 4.9 | 20.7 | 20.5 | 22.1 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Felcloth Pants (14107) | 21.4 |  |  |  | 21.4 | 21.5 | 21.9 | guide |  |
| 35 | Necropile Leggings (14632) | 12.8 |  |  | 5.5 | 18.3 | 18.6 | 19.3 | guide |  |
| 36 | Devout Skirt (16694) | 13.0 |  |  | 4.9 | 17.9 | 17.7 | 19.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Ironweave Pants (22303) | 8.5 |  |  | 4.9 | 13.5 | 19.3 | 9.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Threadbare Trousers (18346) | 18.9 |  |  |  | 18.9 | 18.5 | 19.1 | guide |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 35.8 |  |  |  | 35.8 | 42.8 | 31.0 | top, current | yes |
| 2 | Demonheart Boots (280889) | 20.4 |  |  | 5.9 | 26.3 | 26.7 | 27.0 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Boots (273943) | 18.2 |  |  | 5.9 | 24.1 | 24.5 | 24.7 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Footpads of Final Judgment (278976) | 22.6 |  |  |  | 22.6 | 23.1 | 23.3 | top, conditional |  |
| 5 | Footwraps of Serenity (278455) | 22.3 |  |  |  | 22.3 | 22.3 | 23.3 | top |  |
| 6 | Footwraps of the Fallen Watch (278254) | 20.7 |  |  |  | 20.7 | 20.6 | 21.7 | top, conditional |  |
| 7 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top |  |
| 8 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top, guide |  |
| 9 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.3 | 20.9 | top |  |
| 10 | Necropile Boots (14631) | 14.4 |  |  | 5.5 | 19.9 | 19.8 | 20.6 | top, guide |  |
| 11 | Omnicast Boots (11822) | 19.8 |  |  |  | 19.8 | 20.0 | 20.3 | top, guide |  |
| 12 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 13 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 14 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.6 | 20.2 | top |  |
| 15 | Sayaadstep Sandals (278556) | 18.8 |  |  |  | 18.8 | 19.3 | 20.0 | top |  |
| 16 | Dragonrider Boots (18102) | 19.3 |  |  |  | 19.3 | 19.7 | 19.9 | top, guide |  |
| 17 | Venomspew Footpads (275606) | 18.9 |  |  |  | 18.9 | 18.2 | 19.3 | top, guide |  |
| 18 | The Postmaster's Treads (13391) | 12.2 |  |  | 6.3 | 18.5 | 18.8 | 19.2 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 19 | Deathmist Sandals (226908) | 14.8 |  |  | 3.2 | 18.0 | 18.1 | 18.9 | top, guide |  |
| 20 | Magister's Boots (16682) | 12.7 |  |  | 4.9 | 17.6 | 17.6 | 18.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Kayser's Boots of Precision (22231) | 12.7 |  |  |  | 12.7 | 18.5 | 8.9 | top, guide |  |
| 22 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.6 | 18.1 | top |  |
| 23 | Ironweave Boots (22311) | 7.4 |  |  | 4.9 | 12.3 | 18.0 | 8.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Black Sandals (254113) | 16.4 |  |  |  | 16.4 | 16.4 | 16.8 | guide |  |
| 30 | Dreadmist Sandals (16704) | 10.3 |  |  | 4.9 | 15.3 | 15.1 | 15.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Defiler's Cloth Boots (20159) | 12.1 |  |  | 3.1 | 15.2 | 15.4 | 15.5 | guide |  |
| 33 | Maleki's Footwraps (18735) | 14.9 |  |  |  | 14.9 | 15.1 | 15.3 | guide |  |
| 35 | Ghostweave Boots (254129) | 14.4 |  |  |  | 14.4 | 13.7 | 15.0 | guide |  |
| 36 | Devout Sandals (16691) | 7.7 |  |  | 4.9 | 12.7 | 12.5 | 13.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ogreseer Tower Boots (13282) | 12.3 |  |  |  | 12.3 | 12.3 | 13.3 | guide |  |
| 52 | Stormcloth Boots (10039) | 6.6 |  |  |  | 6.6 | 6.4 | 6.6 | guide: set not in the sim |  |
| 55 | Fiery Sandals (254111) | 5.2 |  |  |  | 5.2 | 5.5 | 5.4 | guide |  |
| 59 | Fire Striders (13369) | 4.3 |  |  |  | 4.3 | 4.1 | 4.5 | guide |  |

## finger (34 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 24.2 |  |  |  | 24.2 | 30.7 | 19.5 | top, current | yes |
| 2 | Band of the Bound Wyrm (278395) | 17.9 |  |  |  | 17.9 | 24.4 | 12.4 | top, guide |  |
| 3 | Warden's Signet of Brilliance (275982) | 24.0 |  |  |  | 24.0 | 24.0 | 24.1 | top, current | yes |
| 4 | Watcher's Signet of Brilliance (275977) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top, guide |  |
| 5 | Channeler's Ring (272406) | 15.7 |  |  |  | 15.7 | 21.3 | 11.8 | top, guide |  |
| 6 | Rune Band of Wizardry (22339) | 15.0 |  |  |  | 15.0 | 19.9 | 10.8 | top, guide |  |
| 7 | The Postmaster's Seal (13392) | 12.7 |  |  | 6.3 | 19.0 | 18.5 | 19.6 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 8 | Eye of Orgrimmar (12545) | 19.0 |  |  |  | 19.0 | 19.1 | 19.4 | top, guide |  |
| 9 | Don Julio's Band (19325) | 13.5 |  |  |  | 13.5 | 19.0 | 9.1 | top, guide |  |
| 10 | Ring of Violet Diamonds (278921) | 18.5 |  |  |  | 18.5 | 18.6 | 18.9 | top |  |
| 11 | Dragonslayer's Signet (18403) | 18.1 |  |  |  | 18.1 | 18.8 | 18.4 | top |  |
| 12 | Don Mauricio's Band of Domination (22433) | 18.3 |  |  |  | 18.3 | 18.4 | 18.3 | top, guide |  |
| 13 | Maiden's Circle (13001) | 17.4 |  |  |  | 17.4 | 17.2 | 17.9 | top, guide |  |
| 14 | Tracker's Signet of Brilliance (275973) | 17.5 |  |  |  | 17.5 | 17.6 | 17.4 | top, guide |  |
| 15 | Ring of Last Light (278311) | 12.7 |  |  |  | 12.7 | 17.1 | 9.1 | top |  |
| 16 | Jereman's Bauble (275738) | 16.1 |  |  |  | 16.1 | 16.1 | 16.8 | top, guide |  |
| 17 | Band of the Damned (276073) | 16.0 |  |  |  | 16.0 | 16.0 | 16.7 | top, guide |  |
| 18 | Astraea's Promise (278498) | 15.1 |  |  |  | 15.1 | 14.9 | 16.1 | top |  |
| 19 | Initiate's Signet of Brilliance (275969) | 15.8 |  |  |  | 15.8 | 16.0 | 15.8 | top, guide |  |
| 20 | Don Rodrigo's Band (21563) | 14.9 |  |  |  | 14.9 | 15.4 | 14.8 | top, guide |  |
| 21 | Band of Fallen Ambition (280212) | 6.9 |  |  |  | 6.9 | 15.1 | 0.0 | top |  |
| 22 | Gloomrunner's Ring (278426) | 6.5 |  |  |  | 6.5 | 14.2 | 0.0 | guide |  |
| 23 | Nighthunt Signet (278547) | 13.8 |  |  |  | 13.8 | 13.9 | 14.1 | top |  |
| 24 | Ring of Feral Hunger (279512) | 13.5 |  |  |  | 13.5 | 13.7 | 13.9 | top |  |
| 25 | Votive Ring (278519) | 12.9 |  |  |  | 12.9 | 12.8 | 13.7 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 13.2 |  |  |  | 13.2 | 13.4 | 13.6 | top |  |
| 27 | Ring of Demonic Guile (18314) | 7.2 |  |  |  | 7.2 | 13.1 | 3.5 | guide |  |
| 28 | Blood of the Martyr (17045) | 12.7 |  |  |  | 12.7 | 12.9 | 13.1 | top, guide |  |
| 31 | Loop of Lingering Echoes (278433) | 11.8 |  |  |  | 11.8 | 12.5 | 11.9 | conditional |  |
| 32 | Advisor's Ring (19518) | 11.6 |  |  |  | 11.6 | 11.7 | 12.0 | guide |  |
| 40 | Runed Ring of Intellect (862, suffix 214) | 9.7 |  |  |  | 9.7 | 10.2 | 10.2 | guide |  |
| 55 | Blessed Band of Light (272407) | 9.0 |  |  |  | 9.0 | 8.6 | 9.4 | guide |  |
| 82 | Flaming Band of Intellect (12926, suffix 176) | 6.0 |  |  |  | 6.0 | 6.4 | 6.3 | guide |  |
| 122 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cannonball Runner (13382) | 2.2 | 16.3 |  |  | 18.5 | 21.0 | 16.3 | top, conditional | yes |
| 2 | Prism of Duality (278304) | 5.2 | 8.1 |  |  | 13.3 | 19.4 | 8.1 | top, guide |  |
| 3 | Blackhand's Breadth (13965) | 9.2 | 9.2 |  |  | 18.4 | 18.7 | 18.3 | top, conditional |  |
| 4 | Weakness Analyzer (272438) | 14.8 | 3.1 |  |  | 17.9 | 17.6 | 18.0 | top, current | yes |
| 5 | Chained Essence of Eranikus (10455) | 0.0 | 17.7 |  |  | 17.7 | 17.7 | 17.7 | top, current |  |
| 6 | Infernal Lasso (219345) | 6.6 | 10.6 |  |  | 17.2 | 17.0 | 17.2 | top |  |
| 7 | Royal Seal of Eldre'Thalas (18467) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top, guide |  |
| 8 | Eye of the Beast (13968) | 9.2 | 4.7 |  |  | 13.9 | 14.2 | 13.8 | top, guide |  |
| 9 | Second Wind (11819) | 4.1 | 8.9 |  |  | 13.0 | 13.0 | 13.1 | top, guide |  |
| 10 | Briarwood Reed (12930) | 12.3 |  |  |  | 12.3 | 12.1 | 12.4 | top, guide |  |
| 11 | Inverted Stopwatch (278975) | 11.8 |  |  |  | 11.8 | 9.0 | 11.5 | top |  |
| 12 | Jewel of the Guard Captain (270225) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top, conditional |  |
| 13 | Left Tusk of Umbrinoth (278990) | 4.7 |  |  |  | 4.7 | 10.4 | 0.0 | top, conditional |  |
| 14 | Smolderweb's Eye (13213) | 4.3 |  |  |  | 4.3 | 9.4 | 0.0 | top, guide |  |
| 15 | Zarla's Snack Pouch (276744) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | top, conditional |  |
| 17 | Barov Peasant Caller (14022) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | top |  |
| 18 | Everlook Pathcarver (274759) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | top |  |
| 19 | Draconic Infused Emblem (22268) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, guide |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | top, conditional |  |
| 21 | Everlook Delivery Bot (274760) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | top, guide |  |
| 22 | Burst of Knowledge (11832) | 0.2 | 6.1 |  |  | 6.2 | 6.9 | 6.9 | top |  |
| 23 | Rune of the Guard Captain (19120) | 3.0 |  |  |  | 3.0 | 6.6 | 0.0 | guide |  |
| 28 | Pimgib's Collar (18354) | 2.0 |  |  |  | 2.0 | 2.7 | 2.8 | guide |  |
| 32 | Flamebreak Talisman (280071) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | conditional |  |
| 33 | Ankh of Life (1713) | 1.1 |  |  |  | 1.1 | 0.8 | 1.6 | unvalued: unmodelled use |  |
| 36 | Golden Banana (270226) | 0.0 | 0.7 |  |  | 0.7 | 0.7 | 0.7 | conditional |  |
| 40 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 51 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 53 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 73 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 85 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 98 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 103 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 112 | Seed of Eternity (278208) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 113 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 115 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 118 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (47 of 617 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 104.4 | 6.9 |  |  | 111.3 | 111.1 | 112.4 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 103.5 |  |  |  | 103.5 | 99.5 | 104.9 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 95.1 |  |  |  | 95.1 | 94.8 | 96.0 | top, top two-hand, guide |  |
| 4 | Eventide Blade (278221) | 89.9 |  |  |  | 89.9 | 88.4 | 90.5 | top, top one-hand, current | yes |
| 5 | Astralthorn Dagger (278454) | 84.0 |  |  |  | 84.0 | 82.5 | 84.7 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 80.3 |  |  |  | 80.3 | 84.2 | 76.9 | top, top one-hand |  |
| 7 | Mindfang (20214) | 81.6 |  |  |  | 81.6 | 80.4 | 82.2 | top, top one-hand, guide |  |
| 8 | Headmaster's Charge (13937) | 75.9 | 3.7 |  |  | 79.6 | 77.4 | 81.1 | top, top two-hand, guide |  |
| 9 | Rod of the Ogre Magi (18534) | 75.2 |  |  |  | 75.2 | 74.7 | 76.6 | top, top two-hand, guide |  |
| 10 | Stoneflower Staff (18353) | 73.6 |  |  |  | 73.6 | 73.7 | 74.7 | top, top two-hand, guide |  |
| 11 | Gallowsbough (278664) | 73.1 |  |  |  | 73.1 | 73.8 | 74.3 | top, top two-hand |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 69.5 |  |  |  | 69.5 | 74.3 | 66.3 | top, top two-hand, guide |  |
| 13 | Staff of Sorrow (280082) | 67.0 |  |  |  | 67.0 | 73.5 | 62.3 | top, top two-hand, guide |  |
| 14 | Nanaya's Control Spire (280023) | 71.5 |  |  |  | 71.5 | 72.0 | 73.2 | top, top two-hand |  |
| 15 | Felbrand (278985) | 72.7 |  |  |  | 72.7 | 68.9 | 72.2 | top, top one-hand |  |
| 16 | Whiteout Staff (19101) | 67.9 |  |  |  | 67.9 | 67.7 | 69.2 | top, top two-hand, guide |  |
| 17 | Witchblade (13964) | 66.0 |  |  |  | 66.0 | 65.3 | 66.8 | top, top one-hand, guide |  |
| 18 | Trindlehaven Staff (13161) | 64.8 |  |  |  | 64.8 | 65.1 | 66.5 | top, top two-hand, guide |  |
| 19 | Grove Subjugator's Blade (287034) | 64.2 |  |  |  | 64.2 | 63.7 | 64.2 | top, top one-hand, guide |  |
| 20 | Dancing Sliver (15854) | 62.1 |  |  |  | 62.1 | 60.5 | 64.1 | top |  |
| 21 | Darkspear Insurgent's Spellblade (272083) | 62.8 |  |  |  | 62.8 | 61.9 | 63.8 | top, top one-hand, guide |  |
| 24 | Blade of the New Moon (18372) | 60.8 |  |  |  | 60.8 | 59.4 | 61.4 | top one-hand, guide |  |
| 25 | Mind Carver (18396) | 59.2 |  |  |  | 59.2 | 58.0 | 59.8 | guide |  |
| 26 | Blade of Necromancy (22332) | 59.2 |  |  |  | 59.2 | 58.0 | 59.8 | top one-hand |  |
| 27 | Blade of Eternal Darkness (17780) | 51.0 | 8.0 |  |  | 59.0 | 57.9 | 59.4 | guide |  |
| 28 | Inventor's Focal Sword (17719) | 58.6 |  |  |  | 58.6 | 57.8 | 58.9 | guide |  |
| 29 | Spire of the Stoneshaper (12532) | 57.5 |  |  |  | 57.5 | 57.1 | 58.4 | unvalued: unmodelled use |  |
| 31 | Arbiter's Blade (11784) | 53.8 |  |  |  | 53.8 | 56.6 | 51.3 | guide |  |
| 40 | Solstice Staff of Magic (15278, suffix 990713) | 50.1 |  |  |  | 50.1 | 50.4 | 51.2 | guide |  |
| 41 | Holy War Sword of Magic (15221, suffix 990634) | 50.3 |  |  |  | 50.3 | 49.8 | 51.0 | guide |  |
| 75 | Elemental Mage Staff (944) | 29.5 |  |  |  | 29.5 | 30.9 | 30.4 | guide |  |
| 81 | Secare'alas, Edge of Shattering Skies (278461) | 5.6 |  |  |  | 5.6 | 12.3 | 0.0 | conditional |  |
| 86 | Yjn'raathma, Sword of the Still Wind (278224) | 4.7 |  |  |  | 4.7 | 10.4 | 0.0 | conditional |  |
| 94 | Ironwood Blade (279259) | 4.3 |  |  |  | 4.3 | 9.4 | 0.0 | guide |  |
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
| 1 | Ancient Cornerstone Grimoire (17067) | 21.9 | 30.5 |  |  | 52.4 | 52.5 | 53.3 | top | yes |
| 2 | Book of the Dead (13353) | 16.2 | 30.7 |  |  | 47.0 | 47.1 | 47.9 | top, guide |  |
| 3 | Therazane's Touch (19315) | 23.9 |  |  |  | 23.9 | 23.4 | 24.1 | top, current |  |
| 4 | Tome of Shadow Force (19309) | 21.4 |  |  |  | 21.4 | 20.9 | 21.6 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 19.5 |  |  |  | 19.5 | 19.8 | 19.8 | top, guide |  |
| 6 | Spirit of Aquementas (11904) | 17.3 |  |  |  | 17.3 | 16.9 | 17.4 | top, guide |  |
| 7 | Scepter of Interminable Focus (22329) | 14.4 |  |  |  | 14.4 | 17.4 | 12.7 | top, guide |  |
| 8 | Tome of the Lost (22253) | 16.8 |  |  |  | 16.8 | 16.8 | 17.1 | top, guide |  |
| 9 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 15.9 |  |  |  | 15.9 | 15.5 | 16.0 | top, guide |  |
| 10 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 15.9 |  |  |  | 15.9 | 15.5 | 16.0 | top |  |
| 11 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 15.9 |  |  |  | 15.9 | 15.5 | 16.0 | top |  |
| 12 | Elegant Scepter of Magic (15940, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 13 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 14 | Astral Orb of Magic (15987, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 15 | Resplendent Orb of Magic (15988, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.5 | 14.9 | top |  |
| 16 | Drakestone of Shadow Wrath (10796, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top |  |
| 17 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top |  |
| 18 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | top |  |
| 24 | Globe of D'sak (13261) | 12.8 |  |  |  | 12.8 | 13.0 | 13.2 | guide |  |
| 25 | Despair's End (278405) | 12.7 |  |  |  | 12.7 | 13.1 | 13.2 | guide |  |
| 30 | Lei of the Lifegiver (19312) | 10.0 |  |  |  | 10.0 | 10.2 | 10.5 | guide |  |
| 38 | Tome of Sacrifice (18602) | 9.0 |  |  |  | 9.0 | 8.8 | 9.1 | guide |  |
| 48 | Testament of Hope (13315) | 5.4 |  |  |  | 5.4 | 5.1 | 5.7 | unvalued: unmodelled use |  |
| 49 | Tome of Fiery Arcana (19311) | 4.9 |  |  |  | 4.9 | 4.8 | 4.9 | guide |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 2.9 |  |  |  | 2.9 | 2.6 | 3.7 | guide: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 13.5 |  |  |  | 13.5 | 13.6 | 13.8 | top, current | yes |
| 2 | Sorrow's Reflection (278667) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 3 | Bonecreeper Stylus (13938) | 10.5 |  |  |  | 10.5 | 10.5 | 10.7 | top, guide |  |
| 4 | Skul's Ghastly Touch (13396) | 9.7 |  |  |  | 9.7 | 9.5 | 9.8 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 9.4 |  |  |  | 9.4 | 9.5 | 9.6 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.7 |  |  |  | 7.7 | 7.6 | 7.8 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.6 |  |  |  | 7.6 | 7.4 | 7.7 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.6 |  |  |  | 7.6 | 7.4 | 7.7 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.4 |  |  |  | 7.4 | 7.2 | 7.5 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.4 |  |  |  | 7.4 | 7.2 | 7.5 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.9 |  |  |  | 6.9 | 6.8 | 7.0 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.9 |  |  |  | 6.9 | 6.8 | 7.0 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.6 |  |  |  | 6.6 | 6.4 | 6.6 | top, guide |  |
| 16 | Wand of Pale Light (278305) | 6.6 |  |  |  | 6.6 | 6.4 | 6.6 | top |  |
| 17 | Torch of Light (279246) | 6.0 |  |  |  | 6.0 | 5.5 | 6.5 | top, guide |  |
| 18 | Tidesong Wand (276735) | 5.7 |  |  |  | 5.7 | 6.1 | 5.8 | top, guide |  |
| 19 | Sparklance Wand (280031) | 5.0 |  |  |  | 5.0 | 5.0 | 5.1 | top |  |
| 20 | Satyr's Touch (287036) | 2.2 |  |  |  | 2.2 | 4.7 | 0.0 | top, guide |  |
| 21 | Wand of Eternal Light (22254) | 4.2 |  |  |  | 4.2 | 4.6 | 4.6 | top, guide |  |
| 22 | Noxious Shooter (17745) | 4.1 |  |  |  | 4.1 | 4.0 | 4.1 | guide |  |
| 24 | Pyric Caduceus (11748) | 2.0 |  |  |  | 2.0 | 1.9 | 2.1 | guide |  |

