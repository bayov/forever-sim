# Shortlist: destruction

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `3038ef0bed55e9abc1ac`, in 1m57s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.6% (above 16% spell hit).

Final set: spell hit 16.2% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 8.4475, Hit 2.0081, SpellPenetration 1.0561, SpellPower 0.8116, SpellDamage 0.8116, ShadowPower 0.6794
- below 16% spell hit: Hit 8.7656, Crit 8.3431, SpellPenetration 1.0041, SpellPower 0.7836, SpellDamage 0.7836, ShadowPower 0.6544
- above 16% spell hit: Crit 8.5059, SpellPenetration 1.0625, SpellPower 0.8151, SpellDamage 0.8151, ShadowPower 0.6822, Intellect 0.3460

## head (35 of 394 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 29.2 |  |  | 6.0 | 35.2 | 39.1 | 33.2 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Spellweaver's Turban (22267) | 30.5 |  |  |  | 30.5 | 34.7 | 28.5 | top, guide |  |
| 3 | Crown of the Hollow Queen (278615) | 32.8 |  |  |  | 32.8 | 29.0 | 33.1 | top |  |
| 4 | Shawl of the Seventh Vision (279484) | 29.1 |  |  |  | 29.1 | 33.0 | 27.1 | top |  |
| 5 | Nemesis Skullcap (16929) | 32.2 |  |  |  | 32.2 | 28.0 | 32.4 | top |  |
| 6 | Deathmist Mask (226909) | 24.7 |  |  | 3.5 | 28.2 | 30.7 | 26.4 | top, guide |  |
| 7 | Tempestwing Circlet (278280) | 29.1 |  |  |  | 29.1 | 24.5 | 29.4 | top |  |
| 8 | Crimson Felt Hat (18727) | 29.0 |  |  |  | 29.0 | 25.4 | 29.2 | top, guide |  |
| 9 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 27.9 |  |  |  | 27.9 | 26.8 | 28.0 | top |  |
| 10 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 11 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top, guide |  |
| 12 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 13 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 14 | Hood of Twisted Renewal (278247) | 26.8 |  |  |  | 26.8 | 20.6 | 26.9 | top |  |
| 15 | Dreadmist Mask (16698) | 20.7 |  |  | 4.9 | 25.6 | 20.1 | 25.8 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 17 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 18 | The Postmaster's Band (13390) | 21.9 |  |  | 2.4 | 24.4 | 18.8 | 24.6 | top, guide |  |
| 19 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 24.5 |  |  |  | 24.5 | 23.6 | 24.6 | top |  |
| 20 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 24.5 |  |  |  | 24.5 | 23.6 | 24.6 | top |  |
| 21 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 24.5 |  |  |  | 24.5 | 23.6 | 24.6 | top |  |
| 22 | Magister's Crown (16686) | 19.1 |  |  | 4.9 | 23.9 | 18.9 | 24.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Felcloth Hood (14111) | 23.8 |  |  |  | 23.8 | 21.4 | 23.9 | top, guide |  |
| 25 | Cowl of Dark Ambition (280072) | 22.5 |  |  |  | 22.5 | 19.4 | 22.7 | guide |  |
| 26 | Brewmancer Nightcap (276877) | 22.4 |  |  |  | 22.4 | 20.4 | 22.6 | guide |  |
| 27 | Opulent Crown of Shadow Wrath (14281, suffix 1859) | 22.4 |  |  |  | 22.4 | 21.6 | 22.5 | top |  |
| 28 | Dreamweave Circlet (10041) | 22.0 |  |  |  | 22.0 | 18.3 | 22.1 | guide |  |
| 29 | Spellpower Goggles Xtreme Plus (15999) | 21.9 |  |  |  | 21.9 | 21.2 | 22.0 | guide |  |
| 32 | Devout Crown (16693) | 15.8 |  |  | 4.9 | 20.6 | 14.8 | 20.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 19.7 |  |  |  | 19.7 | 16.8 | 19.9 | guide |  |
| 40 | Crown of Maldazzar (284065) | 16.3 |  |  |  | 16.3 | 15.7 | 16.4 | guide |  |
| 42 | Mooncloth Circlet (14140) | 15.8 |  |  |  | 15.8 | 13.4 | 15.8 | guide |  |
| 46 | Ironweave Cowl (22302) | 14.0 |  |  |  | 14.0 | 11.3 | 14.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 66 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (27 of 385 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 24.9 |  |  |  | 24.9 | 26.7 | 23.8 | top, guide | yes |
| 2 | Orb of the Darkmoon (19426) | 18.9 |  |  |  | 18.9 | 17.3 | 18.9 | top, guide |  |
| 3 | Nacreous Shell Necklace (22403) | 12.0 |  |  |  | 12.0 | 17.3 | 10.1 | top, current |  |
| 4 | Onyxia Tooth Pendant (18404) | 10.5 |  |  |  | 10.5 | 17.1 | 8.5 | top |  |
| 5 | Dark Advisor's Pendant (18691) | 16.3 |  |  |  | 16.3 | 14.5 | 16.4 | top, guide |  |
| 6 | Lady Maye's Pendant (14558) | 15.3 |  |  |  | 15.3 | 12.1 | 15.5 | top |  |
| 7 | Shockseed Amulet (278546) | 15.0 |  |  |  | 15.0 | 13.2 | 15.2 | top |  |
| 8 | Beads of Ogre Mojo (22149) | 14.6 |  |  |  | 14.6 | 12.4 | 14.7 | top, guide |  |
| 9 | Whisperchain Amulet (278453) | 14.1 |  |  |  | 14.1 | 13.8 | 14.2 | top |  |
| 10 | Conqueror's Pendant (270126) | 13.6 |  |  |  | 13.6 | 11.5 | 13.7 | top |  |
| 11 | Demon Worshipper's Necklace (287035) | 13.3 |  |  |  | 13.3 | 11.0 | 13.5 | top, guide |  |
| 12 | Emberfury Talisman (12929) | 13.3 |  |  |  | 13.3 | 13.0 | 13.4 | top, guide |  |
| 13 | Archlight Talisman (15856) | 13.1 |  |  |  | 13.1 | 11.2 | 13.2 | top, guide |  |
| 14 | Tempest Talisman (18317) | 12.9 |  |  |  | 12.9 | 11.0 | 13.0 | top, guide |  |
| 15 | Star of Mystaria (12103) | 5.9 |  |  |  | 5.9 | 12.7 | 3.3 | top, guide |  |
| 16 | Museum Keeper's Chain (281636) | 12.3 |  |  |  | 12.3 | 10.4 | 12.4 | top, guide |  |
| 17 | Jeweled Amulet of Cainwyn (1443) | 12.3 |  |  |  | 12.3 | 8.0 | 12.4 | top |  |
| 18 | Illegible Dogtags (274384) | 11.9 |  |  |  | 11.9 | 10.9 | 12.0 | top, guide |  |
| 19 | Horn of Ve'han (275736) | 2.6 |  |  |  | 2.6 | 11.4 | 0.0 | top |  |
| 20 | Courier's Clasp (279833) | 10.8 |  |  |  | 10.8 | 8.1 | 10.9 | top |  |
| 21 | Elder Magus Pendant (18397) | 10.0 |  |  |  | 10.0 | 7.3 | 10.1 | top |  |
| 22 | Prismatic Pendant of the Elder (12048, suffix 990397) | 9.9 |  |  |  | 9.9 | 6.9 | 9.9 | top |  |
| 23 | Animated Chain Necklace (18723) | 9.9 |  |  |  | 9.9 | 8.6 | 9.9 | top |  |
| 24 | Frost's Whisper Pendant (281281) | 9.7 |  |  |  | 9.7 | 9.4 | 9.8 | top |  |
| 26 | Anastari Heirloom (18728) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top, guide |  |
| 64 | Lei of Lilies (1315) | 2.0 |  |  |  | 2.0 | 0.1 | 1.9 | unvalued: unmodelled use |  |
| 65 | Lady Alizabeth's Pendant (13002) | 2.0 |  |  |  | 2.0 | 0.1 | 1.9 | guide |  |

## shoulder (36 of 350 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Spaulders (280882) | 26.2 |  |  | 6.0 | 32.2 | 36.4 | 30.4 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 35.4 |  |  |  | 35.4 | 32.2 | 35.7 | top |  |
| 3 | Demonheart Spaulders (273942) | 24.5 |  |  |  | 24.5 | 28.4 | 22.9 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 24.3 |  |  |  | 24.3 | 27.7 | 22.5 | top, guide |  |
| 5 | Mantle of the Timbermaw (19050) | 26.6 |  |  |  | 26.6 | 24.0 | 26.9 | top, guide |  |
| 6 | Burial Shawl (18681) | 21.6 |  |  |  | 21.6 | 18.6 | 21.8 | top, guide |  |
| 7 | Argent Shoulders (19059) | 21.2 |  |  |  | 21.2 | 19.6 | 21.3 | top, guide |  |
| 8 | Deathmist Mantle (226912) | 17.3 |  |  | 3.5 | 20.7 | 17.8 | 20.9 | top, guide |  |
| 9 | Shroud of the Nathrezim (18720) | 20.6 |  |  |  | 20.6 | 16.8 | 20.8 | top, guide |  |
| 10 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top |  |
| 11 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top, guide |  |
| 12 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top |  |
| 13 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top |  |
| 14 | Spritewing Mantle (278263) | 19.7 |  |  |  | 19.7 | 17.2 | 19.9 | top |  |
| 15 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 16 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 17 | Defiler's Epaulets (20176) | 16.5 |  |  | 2.8 | 19.2 | 15.6 | 19.5 | top, guide |  |
| 18 | Darkspear Shoulderpads (272103) | 18.9 |  |  |  | 18.9 | 14.3 | 19.1 | top, guide |  |
| 19 | Dreadmist Mantle (16701) | 14.0 |  |  | 4.9 | 18.9 | 16.2 | 19.0 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Magister's Mantle (16689) | 13.9 |  |  | 4.9 | 18.8 | 15.1 | 19.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Thuzadin Mantle (22412) | 18.3 |  |  |  | 18.3 | 15.0 | 18.5 | guide |  |
| 22 | Felcloth Shoulders (14112) | 18.3 |  |  |  | 18.3 | 17.0 | 18.4 | top, guide |  |
| 23 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 17.7 |  |  |  | 17.7 | 17.0 | 17.7 | top |  |
| 24 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 17.7 |  |  |  | 17.7 | 17.0 | 17.7 | top |  |
| 25 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 17.7 |  |  |  | 17.7 | 17.0 | 17.7 | top |  |
| 26 | Sunderseer Mantle (13185) | 16.9 |  |  |  | 16.9 | 12.4 | 17.0 | guide |  |
| 27 | Necropile Mantle (14633) | 12.2 |  |  | 4.6 | 16.8 | 13.7 | 16.9 | guide |  |
| 28 | Rotgrip Mantle (17732) | 16.6 |  |  |  | 16.6 | 13.5 | 16.8 | guide |  |
| 29 | Kentic Amice (11624) | 16.5 |  |  |  | 16.5 | 13.3 | 16.7 | guide |  |
| 30 | Devout Mantle (16695) | 11.5 |  |  | 4.9 | 16.4 | 11.8 | 16.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Deadwalker Mantle (14538) | 15.3 |  |  |  | 15.3 | 13.1 | 15.4 | guide |  |
| 36 | Runecloth Shoulders (13867) | 14.8 |  |  |  | 14.8 | 12.1 | 15.0 | guide |  |
| 37 | Ghostweave Mantle (254127) | 13.8 |  |  |  | 13.8 | 11.8 | 13.7 | guide |  |
| 39 | Soulstealer Mantle (13374) | 9.4 |  |  |  | 9.4 | 12.8 | 7.6 | guide |  |
| 45 | Ironweave Mantle (22305) | 11.0 |  |  |  | 11.0 | 9.0 | 11.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 945 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 20.2 |  |  |  | 20.2 | 25.6 | 18.1 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 17.7 |  |  |  | 17.7 | 22.8 | 15.8 | top, guide |  |
| 3 | Sapphiron Drape (17078) | 20.9 |  |  |  | 20.9 | 18.7 | 21.1 | top |  |
| 4 | Fel Cape (279269) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top, guide |  |
| 5 | Eskhandar's Pelt (18204) | 10.5 |  |  |  | 10.5 | 17.1 | 8.5 | top |  |
| 6 | Decayer's Drape (278270) | 9.4 |  |  |  | 9.4 | 15.8 | 7.4 | top |  |
| 7 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 15.2 |  |  |  | 15.2 | 14.1 | 15.4 | top, guide |  |
| 8 | Hide of the Wild (18510) | 14.7 |  |  |  | 14.7 | 12.8 | 14.9 | top, guide |  |
| 9 | Master's Cloak of Magic (10249, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top, guide |  |
| 10 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 11 | Masterwork Cape of Magic (10267, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 12 | Supreme Cape of Magic (15437, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 13 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 14 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 15 | Spritecaster Cape (11623) | 14.2 |  |  |  | 14.2 | 12.1 | 14.2 | top, guide |  |
| 16 | Shroud of the Exile (15421) | 14.0 |  |  |  | 14.0 | 11.2 | 14.1 | top, guide |  |
| 17 | Amplifying Cloak (18350) | 14.0 |  |  |  | 14.0 | 11.8 | 14.0 | top, guide |  |
| 18 | Shroud of Vitality (278317) | 14.0 |  |  |  | 14.0 | 10.7 | 14.0 | top |  |
| 19 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 20 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 21 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 22 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 23 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 24 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 25 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 36 | Deep Woodlands Cloak (19121) | 12.8 |  |  |  | 12.8 | 11.0 | 12.9 | guide |  |
| 43 | Frostwolf Advisor's Cloak (19085) | 11.4 |  |  |  | 11.4 | 11.0 | 11.4 | guide |  |
| 44 | Cloak of the Cosmos (18389) | 10.4 |  |  |  | 10.4 | 8.0 | 10.6 | guide |  |
| 45 | Runecloth Cloak (13860) | 10.0 |  |  |  | 10.0 | 8.5 | 10.1 | guide |  |
| 50 | Cloak of Flames (3475) | 2.0 |  |  |  | 2.0 | 8.8 | 0.0 | guide |  |
| 85 | Mageflame Cloak (13007) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | guide |  |
| 138 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (34 of 836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Robes (280883) | 25.7 |  |  | 6.0 | 31.6 | 42.1 | 27.8 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Robe of the Void (14153) | 40.4 |  |  |  | 40.4 | 37.7 | 40.6 | top, guide: unmodelled use |  |
| 3 | Robes of Dark Summons (280057) | 20.7 |  |  |  | 20.7 | 32.2 | 17.1 | top, guide |  |
| 4 | Robe of Winter Night (14136) | 31.2 |  |  |  | 31.2 | 28.4 | 31.4 | top, guide |  |
| 5 | Alanna's Embrace (13314) | 30.7 |  |  |  | 30.7 | 26.7 | 31.0 | top, guide |  |
| 6 | Robe of Withered Boughs (278236) | 30.1 |  |  |  | 30.1 | 26.6 | 30.3 | top |  |
| 7 | Vest of Unshackled Beasts (278541) | 28.3 |  |  |  | 28.3 | 23.7 | 28.6 | top |  |
| 8 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 27.9 |  |  |  | 27.9 | 26.8 | 28.0 | top |  |
| 9 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 27.9 |  |  |  | 27.9 | 26.8 | 28.0 | top |  |
| 10 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 27.9 |  |  |  | 27.9 | 26.8 | 28.0 | top, guide |  |
| 11 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 27.9 |  |  |  | 27.9 | 26.8 | 28.0 | top |  |
| 12 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 27.9 |  |  |  | 27.9 | 26.8 | 28.0 | top |  |
| 13 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 27.9 |  |  |  | 27.9 | 26.8 | 28.0 | top |  |
| 14 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 15 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 16 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 17 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 18 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 19 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 20 | Robe of Everlasting Night (18385) | 27.0 |  |  |  | 27.0 | 23.5 | 27.1 | top, guide |  |
| 21 | Deathmist Robe (226906) | 22.4 |  |  | 3.5 | 25.9 | 20.1 | 26.1 | top |  |
| 22 | Magister's Robes (16688) | 20.3 |  |  | 4.9 | 25.1 | 19.4 | 25.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | The Postmaster's Tunic (13388) | 22.7 |  |  | 2.4 | 25.1 | 20.2 | 25.3 | guide |  |
| 28 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 29 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 32 | Felcloth Robe (14106) | 24.5 |  |  |  | 24.5 | 23.6 | 24.6 | guide |  |
| 41 | Necropile Robe (14626) | 17.8 |  |  | 4.6 | 22.4 | 18.6 | 22.5 | guide |  |
| 42 | Robes of the Royal Crown (11924) | 22.1 |  |  |  | 22.1 | 18.3 | 22.2 | guide |  |
| 48 | Devout Robe (16690) | 15.8 |  |  | 4.9 | 20.6 | 14.8 | 20.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Luxurious Smoking Jacket (276394) | 19.9 |  |  |  | 19.9 | 16.6 | 20.1 | guide |  |
| 56 | Dreadmist Robe (16700) | 11.6 |  |  | 4.9 | 16.5 | 11.7 | 16.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Robes of Fiery Devastation (279266) | 11.5 |  |  |  | 11.5 | 7.7 | 11.8 | guide |  |
| 77 | Ironweave Robe (22301) | 8.2 |  |  |  | 8.2 | 5.7 | 8.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (36 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 21.5 |  |  |  | 21.5 | 18.7 | 21.6 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 19.1 |  |  |  | 19.1 | 16.8 | 19.1 | top |  |
| 3 | Moonwake Bands (278210) | 17.1 |  |  |  | 17.1 | 13.6 | 17.2 | top |  |
| 4 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top, guide |  |
| 5 | Master's Bracers of Magic (10248, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 6 | Eternal Bindings of Magic (14330, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 7 | Deathmist Bracers (226907) | 10.8 |  |  | 3.5 | 14.3 | 12.1 | 14.4 | top, guide |  |
| 8 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 9 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 10 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top, guide |  |
| 11 | Sublime Wristguards (18497) | 13.9 |  |  |  | 13.9 | 11.2 | 14.0 | top, guide |  |
| 12 | Necropile Cuffs (14629) | 9.1 |  |  | 4.6 | 13.7 | 11.3 | 13.8 | top, guide |  |
| 13 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 14 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 15 | Dreadmist Bracers (16703) | 8.4 |  |  | 4.9 | 13.3 | 10.8 | 13.4 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Shackles of Lost Sisters (278505) | 13.1 |  |  |  | 13.1 | 11.0 | 13.1 | top |  |
| 17 | Black Court Bindings (279047) | 6.4 |  |  |  | 6.4 | 13.0 | 4.4 | top, guide |  |
| 18 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 12.9 |  |  |  | 12.9 | 12.4 | 13.0 | top |  |
| 19 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 12.9 |  |  |  | 12.9 | 12.4 | 13.0 | top |  |
| 20 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 12.9 |  |  |  | 12.9 | 12.4 | 13.0 | top |  |
| 21 | Runecloth Cuffs (254123) | 12.3 |  |  |  | 12.3 | 10.4 | 12.4 | top, guide |  |
| 22 | Magister's Bindings (16683) | 7.3 |  |  | 4.9 | 12.2 | 9.3 | 12.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Devout Bracers (16697) | 7.3 |  |  | 4.9 | 12.1 | 9.5 | 12.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Netherpearl Cuffs (254067) | 11.9 |  |  |  | 11.9 | 9.8 | 11.9 | guide |  |
| 25 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 11.5 |  |  |  | 11.5 | 11.1 | 11.6 | top |  |
| 26 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 11.5 |  |  |  | 11.5 | 11.1 | 11.6 | top |  |
| 27 | Manacle Cuffs (11962) | 10.8 |  |  |  | 10.8 | 8.2 | 10.9 | guide |  |
| 28 | Cultist's Cuffs (284104) | 10.8 |  |  |  | 10.8 | 9.4 | 10.8 | guide |  |
| 30 | Funeral Cuffs (12626) | 9.6 |  |  |  | 9.6 | 7.2 | 9.7 | guide |  |
| 34 | Nethergeld Cuffs (254061) | 8.7 |  |  |  | 8.7 | 6.8 | 8.8 | guide |  |
| 35 | Aristocratic Cuffs (12546) | 8.3 |  |  |  | 8.3 | 5.9 | 8.5 | guide |  |
| 36 | Earthenweave Cuffs (254131) | 7.8 |  |  |  | 7.8 | 6.3 | 7.8 | guide |  |
| 37 | Wyrmthalak's Shackles (13958) | 7.7 |  |  |  | 7.7 | 5.5 | 7.6 | guide |  |
| 40 | Magiskull Cuffs (13107) | 5.7 |  |  |  | 5.7 | 3.1 | 5.9 | guide |  |
| 41 | Ironweave Bracers (22313) | 3.7 |  |  |  | 3.7 | 5.8 | 2.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 42 | Netherflame Cuffs (254065) | 4.7 |  |  |  | 4.7 | 3.0 | 4.8 | guide |  |

## hands (29 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Gloves (280888) | 24.9 |  |  | 6.0 | 30.8 | 28.0 | 31.1 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Deathmist Wraps (226911) | 17.0 |  |  | 3.5 | 20.4 | 24.8 | 18.6 | top, guide |  |
| 3 | Sandworm Skin Gloves (20716) | 23.6 |  |  |  | 23.6 | 22.1 | 23.7 | top |  |
| 4 | Demonheart Gloves (273941) | 23.4 |  |  |  | 23.4 | 20.9 | 23.6 | top |  |
| 5 | Mirewoven Mitts (278413) | 23.3 |  |  |  | 23.3 | 19.2 | 23.4 | top |  |
| 6 | Hands of Power (13253) | 22.8 |  |  |  | 22.8 | 19.7 | 22.9 | top, guide |  |
| 7 | Felcloth Gloves (18407) | 22.4 |  |  |  | 22.4 | 21.6 | 22.5 | top, guide |  |
| 8 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top, guide |  |
| 9 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top |  |
| 10 | Gloves of Flourishing Grace (278407) | 20.1 |  |  |  | 20.1 | 17.8 | 20.3 | top |  |
| 11 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 12 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 13 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 18.3 |  |  |  | 18.3 | 17.7 | 18.4 | top |  |
| 14 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 18.3 |  |  |  | 18.3 | 17.7 | 18.4 | top |  |
| 15 | Earth Warder's Gloves (21318) | 17.9 |  |  |  | 17.9 | 17.2 | 17.9 | top, guide |  |
| 16 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 17.7 |  |  |  | 17.7 | 17.0 | 17.7 | top |  |
| 17 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 17.7 |  |  |  | 17.7 | 17.0 | 17.7 | top |  |
| 18 | Mana Shaping Handwraps (22256) | 17.6 |  |  |  | 17.6 | 14.6 | 17.7 | top, guide |  |
| 19 | Last Seer's Handwraps (278508) | 17.3 |  |  |  | 17.3 | 12.5 | 17.5 | top |  |
| 20 | Black Gloves (254101) | 17.3 |  |  |  | 17.3 | 14.3 | 17.4 | top, guide |  |
| 21 | Compound Gloves (287018) | 10.9 |  |  |  | 10.9 | 17.4 | 9.0 | top |  |
| 22 | Magister's Gloves (16684) | 12.3 |  |  | 4.9 | 17.1 | 12.9 | 17.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 16.3 |  |  |  | 16.3 | 15.7 | 16.4 | top |  |
| 25 | Raider Handwraps (272097) | 15.6 |  |  |  | 15.6 | 11.2 | 15.9 | guide |  |
| 30 | Dreadmist Wraps (16705) | 6.9 |  |  | 4.9 | 11.8 | 15.3 | 9.8 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Devout Gloves (16692) | 9.7 |  |  | 4.9 | 14.6 | 10.7 | 14.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Gloves of Shadowy Mist (18306) | 13.9 |  |  |  | 13.9 | 12.8 | 14.0 | guide |  |
| 51 | Inferno Gloves (18408) | 7.4 |  |  |  | 7.4 | 5.9 | 7.5 | guide |  |
| 53 | Ironweave Gloves (22304) | 6.9 |  |  |  | 6.9 | 5.0 | 7.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (30 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 29.7 |  |  |  | 29.7 | 32.3 | 28.0 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 30.1 |  |  |  | 30.1 | 26.9 | 30.3 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 21.8 |  |  | 2.8 | 24.6 | 23.2 | 24.8 | top, guide |  |
| 4 | Magician's Cord (272393) | 23.5 |  |  |  | 23.5 | 19.2 | 23.8 | top, guide |  |
| 5 | Belt of Restorative Gales (278272) | 22.0 |  |  |  | 22.0 | 17.5 | 22.1 | top |  |
| 6 | Deathmist Belt (226905) | 17.3 |  |  | 3.5 | 20.8 | 17.3 | 20.9 | top, guide |  |
| 7 | Ban'thok Sash (11662) | 15.1 |  |  |  | 15.1 | 20.0 | 13.2 | top, guide |  |
| 8 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top, guide |  |
| 9 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 10 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 11 | Dreadmist Belt (16702) | 14.3 |  |  | 4.9 | 19.2 | 15.5 | 19.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Webwoven Sash (278659) | 15.7 |  |  |  | 15.7 | 19.0 | 13.6 | top, guide |  |
| 13 | Magister's Belt (16685) | 13.8 |  |  | 4.9 | 18.7 | 15.2 | 18.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 18.3 |  |  |  | 18.3 | 17.7 | 18.4 | top |  |
| 15 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 18.3 |  |  |  | 18.3 | 17.7 | 18.4 | top |  |
| 16 | Frostwolf Cloth Belt (19090) | 18.0 |  |  |  | 18.0 | 15.9 | 18.1 | top, guide |  |
| 17 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 17.7 |  |  |  | 17.7 | 17.0 | 17.7 | top |  |
| 18 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 17.7 |  |  |  | 17.7 | 17.0 | 17.7 | top |  |
| 19 | Defiler's Cloth Girdle (20165) | 17.4 |  |  |  | 17.4 | 16.3 | 17.6 | top |  |
| 20 | Dustfeather Sash (12589) | 16.2 |  |  |  | 16.2 | 13.1 | 16.4 | top, guide |  |
| 21 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 16.3 |  |  |  | 16.3 | 15.7 | 16.4 | top |  |
| 22 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 16.3 |  |  |  | 16.3 | 15.7 | 16.4 | top |  |
| 23 | Devout Belt (16696) | 11.2 |  |  | 4.9 | 16.1 | 11.7 | 16.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Black Waistcord (254087) | 16.0 |  |  |  | 16.0 | 14.1 | 16.1 | guide |  |
| 28 | Thuzadin Sash (18740) | 15.2 |  |  |  | 15.2 | 11.6 | 15.3 | guide |  |
| 30 | Wisdom of the Timbermaw (19047) | 14.8 |  |  |  | 14.8 | 11.2 | 15.0 | guide |  |
| 31 | Satyrmane Sash (17755) | 14.7 |  |  |  | 14.7 | 12.8 | 14.9 | guide |  |
| 33 | Valconian Sash (12083) | 13.8 |  |  |  | 13.8 | 13.3 | 13.9 | guide |  |
| 35 | Oddly Magical Belt (18475) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | guide |  |
| 48 | Ironweave Belt (22306) | 6.9 |  |  |  | 6.9 | 5.0 | 7.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (31 of 406 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 42.8 |  |  |  | 42.8 | 38.6 | 43.1 | top, current | yes |
| 2 | Demonheart Leggings (280886) | 27.7 |  |  | 6.0 | 33.6 | 36.6 | 31.4 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Wildweave Pants (278389) | 30.9 |  |  |  | 30.9 | 33.3 | 29.2 | top, guide |  |
| 4 | Moonscribe Trousers (278520) | 32.9 |  |  |  | 32.9 | 26.0 | 33.2 | top |  |
| 5 | Outrider's Silk Leggings (22747) | 30.5 |  |  |  | 30.5 | 25.4 | 30.7 | top, guide |  |
| 6 | Demonheart Leggings (273940) | 26.2 |  |  |  | 26.2 | 28.8 | 24.1 | top |  |
| 7 | Leggings of Torment (22342) | 28.5 |  |  |  | 28.5 | 25.2 | 28.7 | top, guide |  |
| 8 | Skyshroud Leggings (13170) | 28.4 |  |  |  | 28.4 | 25.7 | 28.6 | top, guide |  |
| 9 | Dreadspun Legwraps (278934) | 28.1 |  |  |  | 28.1 | 24.9 | 28.2 | top |  |
| 10 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top, guide |  |
| 11 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 12 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 27.2 |  |  |  | 27.2 | 26.2 | 27.3 | top |  |
| 13 | Deathmist Leggings (226910) | 20.3 |  |  | 3.5 | 23.7 | 27.3 | 21.9 | top, guide |  |
| 14 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 26.5 |  |  |  | 26.5 | 25.5 | 26.6 | top |  |
| 15 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 16 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 17 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 24.5 |  |  |  | 24.5 | 23.6 | 24.6 | top |  |
| 18 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 24.5 |  |  |  | 24.5 | 23.6 | 24.6 | top |  |
| 19 | Ghostweave Pants (14144) | 23.7 |  |  |  | 23.7 | 20.4 | 23.7 | top, guide |  |
| 20 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 23.1 |  |  |  | 23.1 | 22.2 | 23.2 | top |  |
| 21 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 23.1 |  |  |  | 23.1 | 22.2 | 23.2 | top |  |
| 22 | Spiritshroud Leggings (12965) | 22.9 |  |  |  | 22.9 | 17.8 | 23.1 | guide |  |
| 25 | Spellshock Leggings (9484) | 22.0 |  |  |  | 22.0 | 19.8 | 22.2 | guide |  |
| 26 | Dreadmist Leggings (16699) | 17.2 |  |  | 4.9 | 22.1 | 16.9 | 22.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Felcloth Pants (14107) | 21.7 |  |  |  | 21.7 | 19.2 | 21.9 | guide |  |
| 28 | The Postmaster's Trousers (13389) | 19.3 |  |  | 2.4 | 21.7 | 16.3 | 21.9 | guide |  |
| 30 | Magister's Leggings (16687) | 15.3 |  |  | 4.9 | 20.2 | 21.0 | 18.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Devout Skirt (16694) | 14.6 |  |  | 4.9 | 19.5 | 13.9 | 19.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Necropile Leggings (14632) | 14.2 |  |  | 4.6 | 18.8 | 14.2 | 18.9 | guide |  |
| 38 | Threadbare Trousers (18346) | 18.7 |  |  |  | 18.7 | 18.0 | 18.7 | guide |  |
| 54 | Ironweave Pants (22303) | 7.1 |  |  |  | 7.1 | 11.5 | 5.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (35 of 366 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 27.9 |  |  |  | 27.9 | 32.8 | 25.5 | top, current | yes |
| 2 | Demonheart Boots (280889) | 20.0 |  |  | 6.0 | 26.0 | 23.0 | 26.2 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top |  |
| 4 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top, guide |  |
| 5 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 20.4 |  |  |  | 20.4 | 19.6 | 20.5 | top |  |
| 6 | Omnicast Boots (11822) | 20.3 |  |  |  | 20.3 | 17.8 | 20.5 | top, guide |  |
| 7 | Dragonrider Boots (18102) | 20.0 |  |  |  | 20.0 | 17.0 | 20.2 | top, guide |  |
| 8 | Necropile Boots (14631) | 15.1 |  |  | 4.6 | 19.7 | 16.6 | 19.8 | top, guide |  |
| 9 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 10 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 11 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 19.7 |  |  |  | 19.7 | 19.0 | 19.8 | top |  |
| 12 | Deathmist Sandals (226908) | 15.8 |  |  | 3.5 | 19.3 | 15.5 | 19.4 | top, guide |  |
| 13 | Demonheart Boots (273943) | 18.9 |  |  |  | 18.9 | 16.0 | 19.0 | top |  |
| 14 | Venomspew Footpads (275606) | 18.9 |  |  |  | 18.9 | 17.3 | 18.9 | top, guide |  |
| 15 | Magister's Boots (16682) | 13.9 |  |  | 4.9 | 18.8 | 14.5 | 18.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 17.7 |  |  |  | 17.7 | 17.0 | 17.7 | top |  |
| 17 | Footwraps of the Fallen Watch (278254) | 17.3 |  |  |  | 17.3 | 14.9 | 17.3 | top |  |
| 18 | Black Sandals (254113) | 16.6 |  |  |  | 16.6 | 14.7 | 16.8 | top, guide |  |
| 19 | Footwraps of Serenity (278455) | 16.4 |  |  |  | 16.4 | 13.9 | 16.4 | top |  |
| 20 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 16.3 |  |  |  | 16.3 | 15.7 | 16.4 | top |  |
| 21 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 16.3 |  |  |  | 16.3 | 15.7 | 16.4 | top |  |
| 22 | Dreadmist Sandals (16704) | 11.0 |  |  | 4.9 | 15.9 | 13.2 | 15.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | The Postmaster's Treads (13391) | 13.2 |  |  | 2.4 | 15.6 | 12.2 | 15.7 | guide |  |
| 25 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 15.6 |  |  |  | 15.6 | 15.1 | 15.7 | top |  |
| 27 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 15.6 |  |  |  | 15.6 | 15.1 | 15.7 | top |  |
| 28 | Maleki's Footwraps (18735) | 15.3 |  |  |  | 15.3 | 13.1 | 15.4 | guide |  |
| 29 | Defiler's Cloth Boots (20159) | 12.4 |  |  | 2.8 | 15.2 | 13.6 | 15.3 | guide |  |
| 31 | Kayser's Boots of Precision (22231) | 11.3 |  |  |  | 11.3 | 15.2 | 9.5 | top, guide |  |
| 32 | Ghostweave Boots (254129) | 14.7 |  |  |  | 14.7 | 12.6 | 14.7 | guide |  |
| 33 | Devout Sandals (16691) | 8.9 |  |  | 4.9 | 13.7 | 9.9 | 13.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Ogreseer Tower Boots (13282) | 13.4 |  |  |  | 13.4 | 9.5 | 13.5 | guide |  |
| 41 | Ironweave Boots (22311) | 5.7 |  |  |  | 5.7 | 10.8 | 3.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 51 | Stormcloth Boots (10039) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | guide: set not in the sim |  |
| 54 | Fiery Sandals (254111) | 5.7 |  |  |  | 5.7 | 4.2 | 5.8 | guide |  |
| 56 | Fire Striders (13369) | 4.5 |  |  |  | 4.5 | 3.8 | 4.5 | guide |  |

## finger (32 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 22.2 |  |  |  | 22.2 | 21.7 | 22.4 | top, guide |  |
| 2 | Band of the Bound Wyrm (278395) | 13.8 |  |  |  | 13.8 | 21.5 | 11.4 | top, current | yes |
| 3 | Watcher's Signet of Brilliance (275977) | 20.6 |  |  |  | 20.6 | 20.1 | 20.7 | top, guide |  |
| 4 | Eye of Orgrimmar (12545) | 19.1 |  |  |  | 19.1 | 17.4 | 19.2 | top, current | yes |
| 5 | Rune Band of Wizardry (22339) | 12.6 |  |  |  | 12.6 | 19.0 | 10.6 | top, guide |  |
| 6 | Channeler's Ring (272406) | 14.0 |  |  |  | 14.0 | 18.4 | 12.2 | top, guide |  |
| 7 | Dragonslayer's Signet (18403) | 17.8 |  |  |  | 17.8 | 15.8 | 18.0 | top |  |
| 8 | Maiden's Circle (13001) | 17.8 |  |  |  | 17.8 | 15.4 | 17.9 | top, guide |  |
| 9 | Don Mauricio's Band of Domination (22433) | 17.4 |  |  |  | 17.4 | 17.0 | 17.5 | top, guide |  |
| 10 | Don Julio's Band (19325) | 10.5 |  |  |  | 10.5 | 17.1 | 8.5 | top, guide |  |
| 11 | Jereman's Bauble (275738) | 16.8 |  |  |  | 16.8 | 13.8 | 16.9 | top, guide |  |
| 12 | Band of the Damned (276073) | 16.7 |  |  |  | 16.7 | 13.8 | 16.8 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 16.6 |  |  |  | 16.6 | 16.2 | 16.7 | top, guide |  |
| 14 | The Postmaster's Seal (13392) | 13.2 |  |  | 2.4 | 15.6 | 13.2 | 15.6 | top, guide |  |
| 15 | Ring of Violet Diamonds (278921) | 15.4 |  |  |  | 15.4 | 14.9 | 15.5 | top |  |
| 16 | Initiate's Signet of Brilliance (275969) | 14.9 |  |  |  | 14.9 | 14.6 | 15.0 | top, guide |  |
| 17 | Ring of Feral Hunger (279512) | 13.9 |  |  |  | 13.9 | 12.0 | 14.1 | top |  |
| 18 | Votive Ring (278519) | 13.8 |  |  |  | 13.8 | 10.5 | 13.8 | top |  |
| 19 | Don Rodrigo's Band (21563) | 13.7 |  |  |  | 13.7 | 13.4 | 13.8 | top, guide |  |
| 20 | Blood of the Martyr (17045) | 13.1 |  |  |  | 13.1 | 11.2 | 13.2 | top, guide |  |
| 21 | Deep Rooted Ring (19109) | 13.1 |  |  |  | 13.1 | 11.2 | 13.2 | top |  |
| 22 | Gloomrunner's Ring (278426) | 3.0 |  |  |  | 3.0 | 13.1 | 0.0 | top, guide |  |
| 23 | Astraea's Promise (278498) | 13.1 |  |  |  | 13.1 | 10.3 | 13.0 | top |  |
| 24 | Darkened Apotheosis Signet (280213) | 12.4 |  |  |  | 12.4 | 10.9 | 12.5 | top |  |
| 25 | Advisor's Ring (19518) | 12.3 |  |  |  | 12.3 | 11.3 | 12.5 | top, guide |  |
| 33 | Ring of Demonic Guile (18314) | 6.4 |  |  |  | 6.4 | 10.9 | 4.5 | guide |  |
| 36 | Runed Ring of Intellect (862, suffix 214) | 10.4 |  |  |  | 10.4 | 8.0 | 10.6 | guide |  |
| 48 | Blessed Band of Light (272407) | 9.2 |  |  |  | 9.2 | 7.9 | 9.2 | guide |  |
| 77 | Flaming Band of Intellect (12926, suffix 176) | 6.6 |  |  |  | 6.6 | 4.9 | 6.7 | guide |  |
| 90 | Signet of the Soulless Rider (284102) | 2.2 |  |  |  | 2.2 | 4.4 | 1.1 | unvalued: set not in the sim |  |
| 120 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 162 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (60 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 17.2 |  |  | 17.2 | 17.2 | 17.2 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 14.6 | 2.5 |  |  | 17.1 | 16.6 | 17.2 | top, current | yes |
| 3 | Blackhand's Breadth (13965) | 8.4 | 8.5 |  |  | 16.9 | 16.8 | 17.0 | top |  |
| 4 | Royal Seal of Eldre'Thalas (18467) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top, guide |  |
| 5 | Eye of the Beast (13968) | 8.4 | 3.8 |  |  | 12.3 | 12.2 | 12.3 | top, guide |  |
| 6 | Briarwood Reed (12930) | 12.2 |  |  |  | 12.2 | 11.8 | 12.2 | top, guide |  |
| 7 | Jewel of the Guard Captain (270225) | 10.7 |  |  |  | 10.7 | 10.4 | 10.8 | top |  |
| 8 | Second Wind (11819) | 4.1 | 6.4 |  |  | 10.5 | 10.4 | 10.5 | top, guide |  |
| 9 | Prism of Duality (278304) | 2.4 |  |  |  | 2.4 | 10.5 | 0.0 | top, guide |  |
| 10 | Bolt's Charged Eyeball (280032) | 0.0 | 9.8 |  |  | 9.8 | 9.8 | 9.8 | top |  |
| 11 | Zarla's Snack Pouch (276744) | 8.9 |  |  |  | 8.9 | 8.6 | 9.0 | top |  |
| 12 | Smolderweb's Eye (13213) | 2.0 |  |  |  | 2.0 | 8.8 | 0.0 | top, guide |  |
| 13 | Draconic Infused Emblem (22268) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | top, guide |  |
| 14 | Everlook Delivery Bot (274760) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | top, guide |  |
| 15 | Barov Peasant Caller (14022) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 17 | Burst of Knowledge (11832) | 1.9 | 4.5 |  |  | 6.4 | 5.1 | 6.6 | top |  |
| 18 | Infernal Lasso (219345) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | top, unvalued: unmodelled use |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 20 | Rune of the Guard Captain (19120) | 1.4 |  |  |  | 1.4 | 6.1 | 0.0 | top, guide |  |
| 21 | Serenity Field (272439) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | top |  |
| 22 | Uther's Strength (11302) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top |  |
| 23 | Cannonball Runner (13382) | 1.0 |  |  |  | 1.0 | 4.4 | 0.0 | unvalued: unmodelled use |  |
| 24 | Pimgib's Collar (18354) | 4.0 |  |  |  | 4.0 | 2.5 | 4.2 | top, guide |  |
| 32 | Ankh of Life (1713) | 1.6 |  |  |  | 1.6 | 0.0 | 1.5 | unvalued: unmodelled use |  |
| 38 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 71 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 110 | Seed of Eternity (278208) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (41 of 612 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 93.4 |  |  |  | 93.4 | 88.4 | 93.9 | top, top two-hand, guide |  |
| 2 | Soulrip Staff (278229) | 85.5 |  |  |  | 85.5 | 76.5 | 85.7 | top, top two-hand |  |
| 3 | Eventide Blade (278221) | 84.7 |  |  |  | 84.7 | 82.0 | 85.1 | top, top one-hand, guide |  |
| 4 | Astralthorn Dagger (278454) | 81.6 |  |  |  | 81.6 | 78.7 | 81.9 | top, top one-hand |  |
| 5 | Dream's Divide (279513) | 78.2 |  |  |  | 78.2 | 81.3 | 76.6 | top, top one-hand, current | yes |
| 6 | Mindfang (20214) | 79.9 |  |  |  | 79.9 | 77.3 | 80.2 | top, top one-hand, guide |  |
| 7 | Headmaster's Charge (13937) | 75.7 | 3.9 |  |  | 79.5 | 74.4 | 79.7 | top, top two-hand, guide |  |
| 8 | Rod of the Ogre Magi (18534) | 75.1 |  |  |  | 75.1 | 68.4 | 75.5 | top, top two-hand, guide |  |
| 9 | Stoneflower Staff (18353) | 73.4 |  |  |  | 73.4 | 67.5 | 73.9 | top, top two-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 72.9 |  |  |  | 72.9 | 66.4 | 73.5 | top, top two-hand |  |
| 11 | Lord Valthalak's Staff of Command (22335) | 67.5 |  |  |  | 67.5 | 69.0 | 66.0 | top, top two-hand, guide |  |
| 12 | Whiteout Staff (19101) | 68.5 |  |  |  | 68.5 | 62.5 | 69.0 | top, top two-hand, guide |  |
| 13 | Staff of Sorrow (280082) | 64.4 |  |  |  | 64.4 | 67.7 | 61.6 | top, top two-hand, guide |  |
| 14 | Trindlehaven Staff (13161) | 66.7 |  |  |  | 66.7 | 59.9 | 67.3 | top, top two-hand, guide |  |
| 15 | Witchblade (13964) | 65.4 |  |  |  | 65.4 | 61.9 | 65.7 | top, top one-hand, guide |  |
| 16 | Dancing Sliver (15854) | 63.1 |  |  |  | 63.1 | 55.6 | 63.3 | top, top two-hand |  |
| 17 | Darkspear Insurgent's Spellblade (272083) | 62.8 |  |  |  | 62.8 | 58.4 | 63.1 | top, top one-hand, guide |  |
| 18 | Grove Subjugator's Blade (287034) | 62.3 |  |  |  | 62.3 | 61.6 | 62.7 | top, top one-hand, guide |  |
| 19 | Wisepaw Totem (274420) | 61.3 |  |  |  | 61.3 | 55.9 | 61.8 | top |  |
| 20 | Kindling Stave (11750) | 61.2 |  |  |  | 61.2 | 57.5 | 61.6 | top |  |
| 22 | Blade of the New Moon (18372) | 59.8 |  |  |  | 59.8 | 57.6 | 60.0 | top one-hand, top, guide |  |
| 23 | Mind Carver (18396) | 58.4 |  |  |  | 58.4 | 56.4 | 58.7 | top one-hand, guide |  |
| 24 | Blade of Necromancy (22332) | 58.4 |  |  |  | 58.4 | 56.4 | 58.7 | top one-hand, top |  |
| 25 | Spire of the Stoneshaper (12532) | 57.7 |  |  |  | 57.7 | 53.2 | 58.0 | unvalued: unmodelled use |  |
| 27 | Blade of Eternal Darkness (17780) | 50.3 | 7.0 |  |  | 57.3 | 55.6 | 57.6 | guide |  |
| 28 | Inventor's Focal Sword (17719) | 57.1 |  |  |  | 57.1 | 55.4 | 57.4 | guide |  |
| 29 | Arbiter's Blade (11784) | 51.8 |  |  |  | 51.8 | 54.1 | 50.6 | guide |  |
| 37 | Solstice Staff of Magic (15278, suffix 990713) | 51.0 |  |  |  | 51.0 | 45.5 | 51.4 | guide |  |
| 38 | Holy War Sword of Magic (15221, suffix 990634) | 50.3 |  |  |  | 50.3 | 46.8 | 50.6 | guide |  |
| 73 | Elemental Mage Staff (944) | 30.5 |  |  |  | 30.5 | 25.7 | 30.8 | guide |  |
| 85 | Ironwood Blade (279259) | 2.0 |  |  |  | 2.0 | 8.8 | 0.0 | guide |  |
| 109 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 111 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 115 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 116 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 119 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 120 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 125 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 152 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 169 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 201 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (28 of 541 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 23.5 |  |  |  | 23.5 | 22.7 | 23.6 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 21.9 |  |  |  | 21.9 | 18.2 | 22.0 | top, unvalued: unmodelled use |  |
| 3 | Tome of Shadow Force (19309) | 21.1 |  |  |  | 21.1 | 20.3 | 21.1 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 19.4 |  |  |  | 19.4 | 17.6 | 19.6 | top, guide |  |
| 5 | Book of the Dead (13353) | 17.3 |  |  |  | 17.3 | 13.2 | 17.4 | top, guide: unmodelled use |  |
| 6 | Spirit of Aquementas (11904) | 17.0 |  |  |  | 17.0 | 16.5 | 17.1 | top, guide |  |
| 7 | Tome of the Lost (22253) | 17.0 |  |  |  | 17.0 | 15.4 | 17.1 | top, guide |  |
| 8 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 15.6 |  |  |  | 15.6 | 15.1 | 15.7 | top, guide |  |
| 9 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 15.6 |  |  |  | 15.6 | 15.1 | 15.7 | top |  |
| 10 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 15.6 |  |  |  | 15.6 | 15.1 | 15.7 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.1 | 14.7 | top |  |
| 15 | Drakestone of Shadow Wrath (10796, suffix 1851) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 16 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 17 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 14.3 |  |  |  | 14.3 | 13.7 | 14.3 | top |  |
| 18 | Scepter of Interminable Focus (22329) | 13.2 |  |  |  | 13.2 | 14.2 | 12.3 | top, guide |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 22 | Despair's End (278405) | 13.3 |  |  |  | 13.3 | 11.0 | 13.5 | guide |  |
| 23 | Globe of D'sak (13261) | 13.2 |  |  |  | 13.2 | 11.2 | 13.4 | guide |  |
| 29 | Lei of the Lifegiver (19312) | 11.0 |  |  |  | 11.0 | 9.8 | 11.1 | guide |  |
| 38 | Tome of Sacrifice (18602) | 8.8 |  |  |  | 8.8 | 8.5 | 8.9 | guide |  |
| 48 | Tome of Fiery Arcana (19311) | 4.9 |  |  |  | 4.9 | 4.8 | 4.9 | guide |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 3.8 |  |  |  | 3.8 | 1.0 | 3.8 | guide: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.9 |  |  |  | 12.9 | 11.5 | 13.0 | top, current | yes |
| 2 | Bonecreeper Stylus (13938) | 10.6 |  |  |  | 10.6 | 9.5 | 10.7 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 9.9 |  |  |  | 9.9 | 9.7 | 10.0 | top |  |
| 4 | Oblivion's Touch (18761) | 9.7 |  |  |  | 9.7 | 8.3 | 9.8 | top, guide |  |
| 5 | Skul's Ghastly Touch (13396) | 9.5 |  |  |  | 9.5 | 9.2 | 9.6 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 8.9 |  |  |  | 8.9 | 8.6 | 9.0 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.9 |  |  |  | 8.9 | 8.6 | 9.0 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.5 |  |  |  | 7.5 | 7.3 | 7.6 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.3 |  |  |  | 7.3 | 7.1 | 7.3 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.3 |  |  |  | 7.3 | 7.1 | 7.3 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | top, guide |  |
| 16 | Torch of Light (279246) | 6.3 |  |  |  | 6.3 | 4.7 | 6.3 | top, guide |  |
| 17 | Wand of Pale Light (278305) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | top |  |
| 18 | Tidesong Wand (276735) | 5.6 |  |  |  | 5.6 | 4.9 | 5.6 | top, guide |  |
| 19 | Wand of Eternal Light (22254) | 4.9 |  |  |  | 4.9 | 3.6 | 5.1 | top, guide |  |
| 20 | Sparklance Wand (280031) | 4.8 |  |  |  | 4.8 | 4.2 | 4.8 | top |  |
| 21 | Satyr's Touch (287036) | 1.0 |  |  |  | 1.0 | 4.4 | 0.0 | top, guide |  |
| 22 | Noxious Shooter (17745) | 4.1 |  |  |  | 4.1 | 3.9 | 4.1 | guide |  |
| 24 | Pyric Caduceus (11748) | 2.1 |  |  |  | 2.1 | 1.7 | 2.1 | guide |  |

