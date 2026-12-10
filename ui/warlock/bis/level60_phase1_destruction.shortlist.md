# Shortlist: destruction

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `469f412ffc71c749ee94`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 12.0% (below 16% spell hit).

Final set: spell hit 15.6% (below 16% spell hit).

Weights per point (the six largest):

- current: Hit 10.4863, Crit 8.0229, SpellPenetration 1.0001, SpellPower 0.7681, SpellDamage 0.7681, ShadowPower 0.6405
- below 16% spell hit: Hit 9.8606, Crit 8.3576, SpellPenetration 1.0216, SpellPower 0.7770, SpellDamage 0.7770, ShadowPower 0.6484
- above 16% spell hit: Crit 8.5660, SpellPenetration 1.0776, SpellPower 0.8107, SpellDamage 0.8107, ShadowPower 0.6789, MP5 0.3203

## head (35 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 36.1 |  |  | 5.1 | 41.2 | 42.7 | 30.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Spellweaver's Turban (22267) | 37.1 |  |  |  | 37.1 | 37.3 | 28.1 | top, current |  |
| 3 | Deathmist Mask (226909) | 30.6 |  |  | 3.4 | 34.0 | 36.2 | 23.9 | top, guide |  |
| 4 | Shawl of the Seventh Vision (279484) | 35.6 |  |  |  | 35.6 | 35.9 | 26.7 | top |  |
| 5 | Crown of the Hollow Queen (278615) | 30.0 |  |  |  | 30.0 | 32.3 | 31.2 | top |  |
| 6 | Nemesis Skullcap (16929) | 29.4 |  |  |  | 29.4 | 31.6 | 30.6 | top |  |
| 7 | Tempestwing Circlet (278280) | 26.0 |  |  |  | 26.0 | 29.6 | 26.9 | top |  |
| 8 | Crimson Felt Hat (18727) | 26.6 |  |  |  | 26.6 | 28.4 | 27.9 | top, guide |  |
| 9 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.8 | top |  |
| 10 | Hood of Twisted Renewal (278247) | 23.6 |  |  |  | 23.6 | 27.4 | 24.6 | top |  |
| 11 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 12 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top, guide |  |
| 13 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 14 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 15 | Dreadmist Mask (16698) | 18.0 |  |  | 4.6 | 22.6 | 25.7 | 22.9 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 25.1 | top |  |
| 17 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 25.1 | top |  |
| 18 | The Postmaster's Band (13390) | 19.1 |  |  | 2.5 | 21.5 | 24.8 | 21.9 | top, guide |  |
| 19 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.3 | 24.4 | top |  |
| 20 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.3 | 24.4 | top |  |
| 21 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.3 | 24.4 | top |  |
| 22 | Magister's Crown (16686) | 16.3 |  |  | 4.6 | 20.9 | 24.3 | 21.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Cap of the Scarlet Savant (12752) | 21.3 |  |  |  | 21.3 | 24.2 | 22.1 | top |  |
| 24 | Felcloth Hood (14111) | 21.8 |  |  |  | 21.8 | 23.2 | 22.9 | guide |  |
| 26 | Cowl of Dark Ambition (280072) | 20.3 |  |  |  | 20.3 | 22.3 | 21.0 | guide |  |
| 27 | Spellpower Goggles Xtreme Plus (15999) | 20.7 |  |  |  | 20.7 | 21.0 | 21.9 | guide |  |
| 28 | Brewmancer Nightcap (276877) | 20.7 |  |  |  | 20.7 | 21.8 | 21.7 | guide |  |
| 29 | Dreamweave Circlet (10041) | 19.9 |  |  |  | 19.9 | 21.7 | 20.8 | guide |  |
| 32 | Devout Crown (16693) | 13.1 |  |  | 4.6 | 17.7 | 21.0 | 17.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 17.8 |  |  |  | 17.8 | 19.6 | 18.3 | guide |  |
| 42 | Crown of Maldazzar (284065) | 15.4 |  |  |  | 15.4 | 15.6 | 16.3 | guide |  |
| 44 | Mooncloth Circlet (14140) | 14.5 |  |  |  | 14.5 | 15.2 | 15.4 | guide |  |
| 47 | Ironweave Cowl (22302) | 12.4 |  |  |  | 12.4 | 14.1 | 12.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 66 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 384 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nacreous Shell Necklace (22403) | 19.5 |  |  |  | 19.5 | 19.8 | 9.3 | top, current | yes |
| 2 | Orb of the Darkmoon (19426) | 17.7 |  |  |  | 17.7 | 18.2 | 18.7 | top, guide |  |
| 3 | Onyxia Tooth Pendant (18404) | 18.5 |  |  |  | 18.5 | 18.2 | 8.6 | top |  |
| 4 | Star of Mystaria (12103) | 16.1 |  |  |  | 16.1 | 16.4 | 2.5 | top, guide |  |
| 5 | Dark Advisor's Pendant (18691) | 14.9 |  |  |  | 14.9 | 15.9 | 15.6 | top, guide |  |
| 6 | Lady Maye's Pendant (14558) | 13.4 |  |  |  | 13.4 | 15.6 | 13.6 | top |  |
| 7 | Shockseed Amulet (278546) | 13.6 |  |  |  | 13.6 | 15.1 | 14.3 | top |  |
| 8 | Beads of Ogre Mojo (22149) | 13.1 |  |  |  | 13.1 | 14.6 | 13.5 | top, guide |  |
| 9 | Whisperchain Amulet (278453) | 13.4 |  |  |  | 13.4 | 13.8 | 14.2 | top |  |
| 10 | Horn of Ve'han (275736) | 13.6 |  |  |  | 13.6 | 12.8 | 0.0 | top |  |
| 11 | Emberfury Talisman (12929) | 12.6 |  |  |  | 12.6 | 13.0 | 13.4 | top, guide |  |
| 12 | Demon Worshipper's Necklace (287035) | 11.9 |  |  |  | 11.9 | 13.4 | 12.2 | top, guide |  |
| 13 | Conqueror's Pendant (270126) | 12.3 |  |  |  | 12.3 | 13.4 | 12.8 | top |  |
| 14 | Archlight Talisman (15856) | 11.8 |  |  |  | 11.8 | 13.0 | 12.2 | top, guide |  |
| 15 | Tempest Talisman (18317) | 11.7 |  |  |  | 11.7 | 13.0 | 12.3 | top, guide |  |
| 16 | Jeweled Amulet of Cainwyn (1443) | 10.3 |  |  |  | 10.3 | 12.7 | 10.4 | top |  |
| 17 | Museum Keeper's Chain (281636) | 11.1 |  |  |  | 11.1 | 12.3 | 11.4 | top, guide |  |
| 18 | Illegible Dogtags (274384) | 11.0 |  |  |  | 11.0 | 11.6 | 11.5 | top, guide |  |
| 19 | Everstaring Abomination Eye (284097) | 11.1 |  |  |  | 11.1 | 10.7 | 0.6 | top |  |
| 20 | Courier's Clasp (279833) | 9.4 |  |  |  | 9.4 | 10.9 | 9.7 | top |  |
| 21 | Beads of Ogre Might (22150) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top |  |
| 22 | Pendant of Celerity (22340) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top |  |
| 27 | Frost's Whisper Pendant (281281) | 9.2 |  |  |  | 9.2 | 9.3 | 9.7 | top |  |
| 28 | Animated Chain Necklace (18723) | 9.1 |  |  |  | 9.1 | 9.5 | 9.7 | top |  |
| 29 | Anastari Heirloom (18728) | 9.0 |  |  |  | 9.0 | 9.2 | 9.6 | top, guide |  |
| 30 | Seed of Unreason (278271) | 8.9 |  |  |  | 8.9 | 9.6 | 9.5 | top |  |
| 63 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 2.0 | 1.6 | unvalued: unmodelled use |  |
| 64 | Lady Alizabeth's Pendant (13002) | 1.5 |  |  |  | 1.5 | 2.0 | 1.6 | guide |  |

## shoulder (35 of 350 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Spaulders (280882) | 32.7 |  |  | 5.1 | 37.8 | 39.0 | 28.2 | top, guide: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 32.7 |  |  |  | 32.7 | 34.9 | 34.2 | top, current |  |
| 3 | Dreamless Sky Epaulets (278441) | 30.6 |  |  |  | 30.6 | 32.1 | 20.7 | top, guide |  |
| 4 | Demonheart Spaulders (273942) | 30.3 |  |  |  | 30.3 | 31.4 | 21.8 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 24.5 |  |  |  | 24.5 | 26.4 | 25.6 | top, guide |  |
| 6 | Burial Shawl (18681) | 19.6 |  |  |  | 19.6 | 21.5 | 20.2 | top, guide |  |
| 7 | Argent Shoulders (19059) | 19.9 |  |  |  | 19.9 | 20.4 | 21.0 | top, guide |  |
| 8 | Shroud of the Nathrezim (18720) | 18.4 |  |  |  | 18.4 | 20.8 | 19.1 | top, guide |  |
| 9 | Deathmist Mantle (226912) | 15.4 |  |  | 3.4 | 18.8 | 20.7 | 19.2 | top, guide |  |
| 10 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top |  |
| 11 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top, guide |  |
| 12 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top |  |
| 13 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top |  |
| 14 | Spritewing Mantle (278263) | 17.8 |  |  |  | 17.8 | 19.8 | 18.5 | top |  |
| 15 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 16 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 17 | Defiler's Epaulets (20176) | 14.7 |  |  | 2.8 | 17.4 | 19.7 | 18.0 | top, guide |  |
| 18 | Darkspear Shoulderpads (272103) | 16.3 |  |  |  | 16.3 | 19.4 | 16.5 | top, guide |  |
| 19 | Magister's Mantle (16689) | 11.9 |  |  | 4.6 | 16.5 | 19.0 | 16.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Dreadmist Mantle (16701) | 12.4 |  |  | 4.6 | 17.0 | 18.7 | 17.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Thuzadin Mantle (22412) | 16.2 |  |  |  | 16.2 | 18.4 | 16.6 | guide |  |
| 22 | Felcloth Shoulders (14112) | 17.1 |  |  |  | 17.1 | 17.5 | 18.2 | top, guide |  |
| 23 | Soulstealer Mantle (13374) | 16.3 |  |  |  | 16.3 | 18.0 | 5.5 | guide |  |
| 24 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.7 | top |  |
| 26 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.7 | top |  |
| 27 | Sunderseer Mantle (13185) | 14.7 |  |  |  | 14.7 | 17.1 | 15.1 | guide |  |
| 28 | Rotgrip Mantle (17732) | 14.7 |  |  |  | 14.7 | 16.8 | 15.0 | guide |  |
| 29 | Devout Mantle (16695) | 9.5 |  |  | 4.6 | 14.1 | 16.8 | 14.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Kentic Amice (11624) | 14.7 |  |  |  | 14.7 | 16.5 | 15.2 | guide |  |
| 31 | Necropile Mantle (14633) | 10.7 |  |  | 4.1 | 14.8 | 16.4 | 15.1 | guide |  |
| 36 | Deadwalker Mantle (14538) | 13.8 |  |  |  | 13.8 | 15.1 | 14.3 | guide |  |
| 37 | Runecloth Shoulders (13867) | 13.2 |  |  |  | 13.2 | 14.9 | 13.5 | guide |  |
| 38 | Ghostweave Mantle (254127) | 12.7 |  |  |  | 12.7 | 13.3 | 13.4 | guide |  |
| 45 | Ironweave Mantle (22305) | 9.8 |  |  |  | 9.8 | 11.1 | 10.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 944 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 28.0 |  |  |  | 28.0 | 28.6 | 17.1 | top, guide | yes |
| 2 | Arcanoweave Cloak (272411) | 24.9 |  |  |  | 24.9 | 25.3 | 15.0 | top, current |  |
| 3 | Sapphiron Drape (17078) | 19.2 |  |  |  | 19.2 | 20.7 | 20.0 | top |  |
| 4 | Fel Cape (279269) | 17.6 |  |  |  | 17.6 | 18.1 | 18.7 | top, guide |  |
| 5 | Eskhandar's Pelt (18204) | 18.5 |  |  |  | 18.5 | 18.2 | 8.6 | top |  |
| 6 | Decayer's Drape (278270) | 17.5 |  |  |  | 17.5 | 17.0 | 7.5 | top |  |
| 7 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 14.4 |  |  |  | 14.4 | 14.9 | 15.5 | top, guide |  |
| 8 | Hide of the Wild (18510) | 13.4 |  |  |  | 13.4 | 14.6 | 13.8 | top, guide |  |
| 9 | Master's Cloak of Magic (10249, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top, guide |  |
| 10 | Adventurer's Cape of Magic (10258, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 11 | Masterwork Cape of Magic (10267, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 12 | Supreme Cape of Magic (15437, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 13 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 14 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 15 | Shroud of the Exile (15421) | 12.5 |  |  |  | 12.5 | 14.0 | 13.0 | top, guide |  |
| 16 | Spritecaster Cape (11623) | 12.9 |  |  |  | 12.9 | 13.9 | 13.5 | top, guide |  |
| 17 | Shroud of Vitality (278317) | 12.4 |  |  |  | 12.4 | 13.8 | 12.9 | top |  |
| 18 | Amplifying Cloak (18350) | 12.9 |  |  |  | 12.9 | 13.6 | 13.6 | top, guide |  |
| 19 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 20 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 21 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 22 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 23 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 24 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 25 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 36 | Deep Woodlands Cloak (19121) | 11.6 |  |  |  | 11.6 | 12.7 | 12.0 | guide |  |
| 43 | Frostwolf Advisor's Cloak (19085) | 10.8 |  |  |  | 10.8 | 10.9 | 11.3 | guide |  |
| 44 | Cloak of the Cosmos (18389) | 9.1 |  |  |  | 9.1 | 10.7 | 9.2 | guide |  |
| 45 | Cloak of Flames (3475) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | guide |  |
| 49 | Runecloth Cloak (13860) | 9.0 |  |  |  | 9.0 | 10.0 | 9.3 | guide |  |
| 85 | Mageflame Cloak (13007) | 2.7 |  |  |  | 2.7 | 2.7 | 2.8 | guide |  |
| 136 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (33 of 835 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Void (14153) | 37.7 |  |  |  | 37.7 | 39.1 | 39.5 | top, current: unmodelled use | yes |
| 2 | Robes of Dark Summons (280057) | 35.0 |  |  |  | 35.0 | 34.1 | 17.0 | top, guide |  |
| 3 | Alanna's Embrace (13314) | 27.9 |  |  |  | 27.9 | 30.4 | 29.0 | top, guide |  |
| 4 | Robe of Winter Night (14136) | 28.8 |  |  |  | 28.8 | 30.4 | 30.1 | top, guide |  |
| 5 | Robe of Withered Boughs (278236) | 27.5 |  |  |  | 27.5 | 29.6 | 28.6 | top |  |
| 6 | Vest of Unshackled Beasts (278541) | 25.4 |  |  |  | 25.4 | 28.4 | 26.2 | top |  |
| 7 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.8 | top |  |
| 8 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.8 | top |  |
| 9 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.8 | top, guide |  |
| 10 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.8 | top |  |
| 11 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.8 | top |  |
| 12 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.8 | top |  |
| 13 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 14 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 15 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 16 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 17 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 18 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 19 | Robe of Everlasting Night (18385) | 24.6 |  |  |  | 24.6 | 26.5 | 25.7 | top, guide |  |
| 20 | Deathmist Robe (226906) | 19.6 |  |  | 3.4 | 23.0 | 26.1 | 23.6 | top |  |
| 21 | Magister's Robes (16688) | 17.3 |  |  | 4.6 | 22.0 | 25.4 | 22.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | The Postmaster's Tunic (13388) | 20.0 |  |  | 2.5 | 22.5 | 25.3 | 23.1 | guide |  |
| 27 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 25.1 | top |  |
| 28 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 25.1 | top |  |
| 31 | Felcloth Robe (14106) | 23.1 |  |  |  | 23.1 | 23.3 | 24.4 | guide |  |
| 40 | Necropile Robe (14626) | 15.8 |  |  | 4.1 | 19.9 | 21.9 | 20.5 | guide |  |
| 41 | Robes of the Royal Crown (11924) | 19.9 |  |  |  | 19.9 | 21.9 | 20.8 | guide |  |
| 47 | Devout Robe (16690) | 13.1 |  |  | 4.6 | 17.7 | 21.0 | 17.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Luxurious Smoking Jacket (276394) | 17.8 |  |  |  | 17.8 | 19.9 | 18.3 | guide |  |
| 54 | Dreadmist Robe (16700) | 9.5 |  |  | 4.6 | 14.1 | 16.8 | 14.1 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Robes of Fiery Devastation (279266) | 9.6 |  |  |  | 9.6 | 12.3 | 9.4 | guide |  |
| 76 | Ironweave Robe (22301) | 6.9 |  |  |  | 6.9 | 8.6 | 7.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 98 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 316 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 19.7 |  |  |  | 19.7 | 21.0 | 20.6 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 17.5 |  |  |  | 17.5 | 18.6 | 18.3 | top |  |
| 3 | Moonwake Bands (278210) | 15.3 |  |  |  | 15.3 | 17.0 | 15.9 | top |  |
| 4 | Black Court Bindings (279047) | 14.7 |  |  |  | 14.7 | 14.1 | 4.3 | top, guide |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top, guide |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 8 | Deathmist Bracers (226907) | 9.5 |  |  | 3.4 | 12.9 | 14.3 | 13.1 | top, guide |  |
| 9 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 10 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 11 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top, guide |  |
| 12 | Sublime Wristguards (18497) | 12.4 |  |  |  | 12.4 | 13.9 | 12.8 | top, guide |  |
| 13 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 14 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 15 | Necropile Cuffs (14629) | 7.9 |  |  | 4.1 | 12.0 | 13.4 | 12.1 | top, guide |  |
| 16 | Dreadmist Bracers (16703) | 7.2 |  |  | 4.6 | 11.8 | 13.3 | 11.9 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 12.2 |  |  |  | 12.2 | 12.3 | 12.9 | top |  |
| 18 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 12.2 |  |  |  | 12.2 | 12.3 | 12.9 | top |  |
| 19 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 12.2 |  |  |  | 12.2 | 12.3 | 12.9 | top |  |
| 20 | Magister's Bindings (16683) | 6.0 |  |  | 4.6 | 10.6 | 12.3 | 10.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Runecloth Cuffs (254123) | 11.1 |  |  |  | 11.1 | 12.3 | 11.4 | top, guide |  |
| 22 | Devout Bracers (16697) | 6.1 |  |  | 4.6 | 10.8 | 12.0 | 10.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Netherpearl Cuffs (254067) | 10.6 |  |  |  | 10.6 | 11.7 | 11.1 | guide |  |
| 24 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 10.9 |  |  |  | 10.9 | 11.0 | 11.5 | top |  |
| 25 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 10.9 |  |  |  | 10.9 | 11.0 | 11.5 | top |  |
| 26 | Manacle Cuffs (11962) | 9.3 |  |  |  | 9.3 | 11.0 | 9.4 | guide |  |
| 27 | Cultist's Cuffs (284104) | 10.0 |  |  |  | 10.0 | 10.4 | 10.6 | guide |  |
| 29 | Funeral Cuffs (12626) | 8.3 |  |  |  | 8.3 | 9.9 | 8.4 | guide |  |
| 33 | Nethergeld Cuffs (254061) | 7.7 |  |  |  | 7.7 | 8.7 | 7.9 | guide |  |
| 34 | Aristocratic Cuffs (12546) | 7.0 |  |  |  | 7.0 | 8.7 | 7.0 | guide |  |
| 35 | Ironweave Bracers (22313) | 7.3 |  |  |  | 7.3 | 7.9 | 2.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 36 | Earthenweave Cuffs (254131) | 7.1 |  |  |  | 7.1 | 7.6 | 7.5 | guide |  |
| 37 | Wyrmthalak's Shackles (13958) | 6.8 |  |  |  | 6.8 | 7.5 | 7.2 | guide |  |
| 40 | Magiskull Cuffs (13107) | 4.5 |  |  |  | 4.5 | 6.3 | 4.2 | guide |  |
| 41 | Netherflame Cuffs (254065) | 4.0 |  |  |  | 4.0 | 5.0 | 4.0 | guide |  |

## hands (29 of 369 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deathmist Wraps (226911) | 23.9 |  |  | 3.4 | 27.3 | 28.2 | 17.2 | top, current | yes |
| 2 | Demonheart Gloves (273941) | 21.4 |  |  |  | 21.4 | 23.3 | 22.3 | top |  |
| 3 | Sandworm Skin Gloves (20716) | 22.1 |  |  |  | 22.1 | 22.8 | 23.1 | top |  |
| 4 | Mirewoven Mitts (278413) | 21.0 |  |  |  | 21.0 | 23.0 | 21.9 | top |  |
| 5 | Felcloth Gloves (18407) | 21.1 |  |  |  | 21.1 | 21.4 | 22.4 | top, guide |  |
| 6 | Hands of Power (13253) | 20.8 |  |  |  | 20.8 | 22.3 | 21.7 | top, guide |  |
| 7 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top, guide |  |
| 8 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top |  |
| 9 | Dreadmist Wraps (16705) | 14.2 |  |  | 4.6 | 18.8 | 19.7 | 8.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 11 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 12 | Compound Gloves (287018) | 18.9 |  |  |  | 18.9 | 18.4 | 8.9 | top |  |
| 13 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 17.3 |  |  |  | 17.3 | 17.5 | 18.3 | top |  |
| 14 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 17.3 |  |  |  | 17.3 | 17.5 | 18.3 | top |  |
| 15 | Earth Warder's Gloves (21318) | 16.9 |  |  |  | 16.9 | 17.1 | 17.8 | top, guide |  |
| 16 | Last Seer's Handwraps (278508) | 14.9 |  |  |  | 14.9 | 17.7 | 15.2 | top |  |
| 17 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.7 | top |  |
| 18 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.7 | top |  |
| 19 | Mana Shaping Handwraps (22256) | 15.9 |  |  |  | 15.9 | 17.5 | 16.4 | top, guide |  |
| 20 | Magister's Gloves (16684) | 10.4 |  |  | 4.6 | 15.0 | 17.2 | 15.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Black Gloves (254101) | 15.6 |  |  |  | 15.6 | 17.1 | 16.2 | top, guide |  |
| 22 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.3 | top |  |
| 23 | Raider Handwraps (272097) | 13.2 |  |  |  | 13.2 | 16.3 | 13.2 | guide |  |
| 25 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.6 | top |  |
| 27 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.6 | top |  |
| 30 | Devout Gloves (16692) | 8.1 |  |  | 4.6 | 12.7 | 14.5 | 12.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Gloves of Shadowy Mist (18306) | 13.2 |  |  |  | 13.2 | 13.6 | 14.2 | guide |  |
| 49 | Inferno Gloves (18408) | 6.6 |  |  |  | 6.6 | 7.6 | 6.6 | guide |  |
| 51 | Ironweave Gloves (22304) | 5.9 |  |  |  | 5.9 | 7.2 | 6.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (32 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 35.5 |  |  |  | 35.5 | 37.5 | 25.7 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 27.6 |  |  |  | 27.6 | 29.9 | 28.8 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 20.4 |  |  | 2.8 | 23.1 | 24.2 | 24.2 | top, guide |  |
| 4 | Magician's Cord (272393) | 20.9 |  |  |  | 20.9 | 23.7 | 21.4 | top, guide |  |
| 5 | Webwoven Sash (278659) | 22.8 |  |  |  | 22.8 | 23.2 | 13.1 | top, guide |  |
| 6 | Ban'thok Sash (11662) | 22.3 |  |  |  | 22.3 | 22.9 | 12.2 | top, guide |  |
| 7 | Belt of Restorative Gales (278272) | 19.6 |  |  |  | 19.6 | 21.9 | 20.4 | top |  |
| 8 | Deathmist Belt (226905) | 15.4 |  |  | 3.4 | 18.8 | 20.7 | 19.3 | top, guide |  |
| 9 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top, guide |  |
| 10 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 11 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 12 | Dreadmist Belt (16702) | 12.5 |  |  | 4.6 | 17.1 | 19.1 | 17.4 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Magister's Belt (16685) | 11.9 |  |  | 4.6 | 16.5 | 18.9 | 16.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 17.3 |  |  |  | 17.3 | 17.5 | 18.3 | top |  |
| 15 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 17.3 |  |  |  | 17.3 | 17.5 | 18.3 | top |  |
| 16 | Frostwolf Cloth Belt (19090) | 16.5 |  |  |  | 16.5 | 17.7 | 17.1 | top, guide |  |
| 17 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.7 | top |  |
| 18 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.7 | top |  |
| 19 | Defiler's Cloth Girdle (20165) | 16.2 |  |  |  | 16.2 | 17.2 | 17.1 | top |  |
| 20 | Clutch of Andros (13956) | 15.5 |  |  |  | 15.5 | 16.9 | 4.7 | top |  |
| 21 | Dustfeather Sash (12589) | 14.4 |  |  |  | 14.4 | 16.4 | 14.8 | guide |  |
| 22 | Devout Belt (16696) | 9.2 |  |  | 4.6 | 13.8 | 16.4 | 13.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.3 | top |  |
| 24 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.3 | top |  |
| 25 | Black Waistcord (254087) | 14.5 |  |  |  | 14.5 | 15.7 | 15.1 | guide |  |
| 27 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.6 | top |  |
| 29 | Thuzadin Sash (18740) | 13.4 |  |  |  | 13.4 | 15.3 | 13.9 | guide |  |
| 31 | Wisdom of the Timbermaw (19047) | 13.0 |  |  |  | 13.0 | 15.0 | 13.3 | guide |  |
| 33 | Satyrmane Sash (17755) | 13.4 |  |  |  | 13.4 | 14.6 | 13.8 | guide |  |
| 34 | Valconian Sash (12083) | 13.1 |  |  |  | 13.1 | 13.2 | 13.8 | guide |  |
| 36 | Oddly Magical Belt (18475) | 12.3 |  |  |  | 12.3 | 12.4 | 13.0 | guide |  |
| 48 | Ironweave Belt (22306) | 5.9 |  |  |  | 5.9 | 7.2 | 6.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (32 of 405 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 39.3 |  |  |  | 39.3 | 41.7 | 41.1 | top | yes |
| 2 | Wildweave Pants (278389) | 36.5 |  |  |  | 36.5 | 38.6 | 26.8 | top, guide |  |
| 3 | Demonheart Leggings (273940) | 32.9 |  |  |  | 32.9 | 34.8 | 22.0 | top |  |
| 4 | Moonscribe Trousers (278520) | 29.1 |  |  |  | 29.1 | 33.1 | 29.8 | top |  |
| 5 | Deathmist Leggings (226910) | 26.7 |  |  | 3.4 | 30.1 | 31.6 | 20.0 | top, guide |  |
| 6 | Outrider's Silk Leggings (22747) | 27.5 |  |  |  | 27.5 | 30.2 | 28.5 | top, current |  |
| 7 | Leggings of Torment (22342) | 26.0 |  |  |  | 26.0 | 28.0 | 27.1 | top, guide |  |
| 8 | Skyshroud Leggings (13170) | 26.2 |  |  |  | 26.2 | 27.8 | 27.3 | top, guide |  |
| 9 | Dreadspun Legwraps (278934) | 26.1 |  |  |  | 26.1 | 27.4 | 27.7 | top |  |
| 10 | Magister's Leggings (16687) | 20.8 |  |  | 4.6 | 25.4 | 27.4 | 16.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top, guide |  |
| 12 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 13 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 25.6 |  |  |  | 25.6 | 25.9 | 27.2 | top |  |
| 14 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 25.0 |  |  |  | 25.0 | 25.3 | 26.5 | top |  |
| 15 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 25.1 | top |  |
| 16 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 25.1 | top |  |
| 17 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.3 | 24.4 | top |  |
| 18 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.3 | 24.4 | top |  |
| 19 | Ghostweave Pants (14144) | 21.9 |  |  |  | 21.9 | 22.9 | 23.2 | top, guide |  |
| 20 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 21.8 |  |  |  | 21.8 | 22.0 | 23.1 | top |  |
| 21 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 21.8 |  |  |  | 21.8 | 22.0 | 23.1 | top |  |
| 22 | Spiritshroud Leggings (12965) | 20.3 |  |  |  | 20.3 | 22.9 | 21.1 | top, guide |  |
| 23 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 21.1 |  |  |  | 21.1 | 21.4 | 22.4 | top |  |
| 24 | Opulent Leggings of Shadow Wrath (14283, suffix 1859) | 21.1 |  |  |  | 21.1 | 21.4 | 22.4 | top |  |
| 25 | The Postmaster's Trousers (13389) | 16.7 |  |  | 2.5 | 19.2 | 22.1 | 19.6 | guide |  |
| 26 | Dreadmist Leggings (16699) | 14.9 |  |  | 4.6 | 19.5 | 22.0 | 20.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Spellshock Leggings (9484) | 20.3 |  |  |  | 20.3 | 21.6 | 21.1 | guide |  |
| 28 | Felcloth Pants (14107) | 19.8 |  |  |  | 19.8 | 21.3 | 20.6 | guide |  |
| 33 | Devout Skirt (16694) | 12.3 |  |  | 4.6 | 16.9 | 19.5 | 17.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Necropile Leggings (14632) | 12.0 |  |  | 4.1 | 16.1 | 18.7 | 16.3 | guide |  |
| 38 | Threadbare Trousers (18346) | 17.7 |  |  |  | 17.7 | 17.9 | 18.6 | guide |  |
| 40 | Ironweave Pants (22303) | 14.4 |  |  |  | 14.4 | 15.4 | 3.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (34 of 366 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 36.1 |  |  |  | 36.1 | 36.3 | 25.0 | top, guide | yes |
| 2 | Demonheart Boots (280889) | 18.0 |  |  | 5.1 | 23.1 | 25.0 | 23.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top |  |
| 4 | Master's Boots of Magic (10247, suffix 990447) | 19.2 |  |  |  | 19.2 | 19.4 | 20.3 | current |  |
| 4 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top, guide |  |
| 5 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.4 | top |  |
| 6 | Omnicast Boots (11822) | 18.5 |  |  |  | 18.5 | 20.0 | 19.2 | top, guide |  |
| 7 | Dragonrider Boots (18102) | 18.0 |  |  |  | 18.0 | 19.9 | 18.6 | top, guide |  |
| 8 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 9 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 10 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 11 | Kayser's Boots of Precision (22231) | 18.3 |  |  |  | 18.3 | 19.7 | 7.7 | top, guide |  |
| 12 | Deathmist Sandals (226908) | 13.9 |  |  | 3.4 | 17.2 | 19.3 | 17.6 | top, guide |  |
| 13 | Necropile Boots (14631) | 13.5 |  |  | 4.1 | 17.6 | 19.2 | 18.1 | top, guide |  |
| 14 | Demonheart Boots (273943) | 17.0 |  |  |  | 17.0 | 18.8 | 17.5 | top |  |
| 15 | Magister's Boots (16682) | 11.9 |  |  | 4.6 | 16.6 | 18.7 | 16.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Venomspew Footpads (275606) | 17.7 |  |  |  | 17.7 | 18.2 | 18.7 | top, guide |  |
| 17 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.7 | top |  |
| 18 | Footwraps of the Fallen Watch (278254) | 16.0 |  |  |  | 16.0 | 16.7 | 16.9 | top |  |
| 19 | Black Sandals (254113) | 15.2 |  |  |  | 15.2 | 16.3 | 15.8 | top, guide |  |
| 20 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.3 | top |  |
| 21 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.3 | top |  |
| 22 | Footwraps of Serenity (278455) | 15.1 |  |  |  | 15.1 | 16.1 | 16.0 | top |  |
| 23 | The Postmaster's Treads (13391) | 11.4 |  |  | 2.5 | 13.9 | 15.9 | 14.1 | guide |  |
| 28 | Dreadmist Sandals (16704) | 9.7 |  |  | 4.6 | 14.3 | 15.6 | 14.7 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Maleki's Footwraps (18735) | 13.8 |  |  |  | 13.8 | 15.1 | 14.3 | guide |  |
| 31 | Defiler's Cloth Boots (20159) | 11.3 |  |  | 2.8 | 14.1 | 15.1 | 14.5 | guide |  |
| 32 | Ghostweave Boots (254129) | 13.6 |  |  |  | 13.6 | 14.2 | 14.3 | guide |  |
| 33 | Ironweave Boots (22311) | 13.4 |  |  |  | 13.4 | 14.0 | 2.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 34 | Devout Sandals (16691) | 7.3 |  |  | 4.6 | 12.0 | 13.7 | 12.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Ogreseer Tower Boots (13282) | 11.6 |  |  |  | 11.6 | 13.6 | 11.9 | guide |  |
| 52 | Stormcloth Boots (10039) | 6.1 |  |  |  | 6.1 | 6.2 | 6.5 | guide: set not in the sim |  |
| 54 | Fiery Sandals (254111) | 4.9 |  |  |  | 4.9 | 5.9 | 4.9 | guide |  |
| 58 | Fire Striders (13369) | 4.2 |  |  |  | 4.2 | 4.4 | 4.3 | guide |  |

## finger (31 of 629 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 23.3 |  |  |  | 23.3 | 22.7 | 11.3 | top, guide | yes |
| 2 | Warden's Signet of Brilliance (275982) | 21.1 |  |  |  | 21.1 | 21.6 | 22.3 | top, guide | yes |
| 3 | Channeler's Ring (272406) | 21.1 |  |  |  | 21.1 | 22.1 | 10.8 | top, current |  |
| 4 | Watcher's Signet of Brilliance (275977) | 19.5 |  |  |  | 19.5 | 20.0 | 20.7 | top, guide |  |
| 5 | Rune Band of Wizardry (22339) | 20.5 |  |  |  | 20.5 | 20.0 | 10.5 | top, current |  |
| 6 | Eye of Orgrimmar (12545) | 17.7 |  |  |  | 17.7 | 18.6 | 18.5 | top, guide |  |
| 7 | Don Julio's Band (19325) | 18.5 |  |  |  | 18.5 | 18.2 | 8.6 | top, guide |  |
| 8 | Dragonslayer's Signet (18403) | 16.3 |  |  |  | 16.3 | 17.9 | 17.0 | top |  |
| 9 | Don Mauricio's Band of Domination (22433) | 16.5 |  |  |  | 16.5 | 16.9 | 17.5 | top, guide |  |
| 10 | Maiden's Circle (13001) | 16.2 |  |  |  | 16.2 | 17.4 | 17.0 | top, guide |  |
| 11 | Jereman's Bauble (275738) | 15.1 |  |  |  | 15.1 | 16.7 | 15.6 | top, guide |  |
| 12 | Tracker's Signet of Brilliance (275973) | 15.7 |  |  |  | 15.7 | 16.1 | 16.7 | top, guide |  |
| 13 | Band of the Damned (276073) | 15.0 |  |  |  | 15.0 | 16.6 | 15.5 | top, guide |  |
| 14 | Gloomrunner's Ring (278426) | 15.7 |  |  |  | 15.7 | 14.8 | 0.0 | top, guide |  |
| 15 | Ring of Violet Diamonds (278921) | 14.6 |  |  |  | 14.6 | 14.8 | 15.4 | top |  |
| 16 | The Postmaster's Seal (13392) | 11.9 |  |  | 2.5 | 14.4 | 15.3 | 15.0 | top, guide |  |
| 17 | Initiate's Signet of Brilliance (275969) | 14.2 |  |  |  | 14.2 | 14.6 | 15.1 | top, guide |  |
| 18 | Ring of Demonic Guile (18314) | 14.1 |  |  |  | 14.1 | 14.9 | 3.8 | top, guide |  |
| 19 | Don Rodrigo's Band (21563) | 13.0 |  |  |  | 13.0 | 13.5 | 14.0 | top, guide |  |
| 20 | Ring of Feral Hunger (279512) | 12.6 |  |  |  | 12.6 | 13.8 | 13.0 | top |  |
| 21 | Votive Ring (278519) | 12.1 |  |  |  | 12.1 | 13.8 | 12.6 | top |  |
| 22 | Blood of the Martyr (17045) | 11.8 |  |  |  | 11.8 | 13.0 | 12.2 | top, guide |  |
| 23 | Deep Rooted Ring (19109) | 11.8 |  |  |  | 11.8 | 13.0 | 12.2 | top |  |
| 24 | Advisor's Ring (19518) | 11.7 |  |  |  | 11.7 | 12.2 | 12.6 | top, guide |  |
| 27 | Fordring's Seal (16058) | 10.8 |  |  |  | 10.8 | 11.6 | 11.2 | top |  |
| 34 | Runed Ring of Intellect (862, suffix 214) | 9.1 |  |  |  | 9.1 | 10.7 | 9.2 | guide |  |
| 54 | Blessed Band of Light (272407) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | guide |  |
| 74 | Flaming Band of Intellect (12926, suffix 176) | 5.7 |  |  |  | 5.7 | 6.8 | 5.7 | guide |  |
| 80 | Signet of the Soulless Rider (284102) | 6.1 |  |  |  | 6.1 | 6.1 | 0.9 | unvalued: set not in the sim |  |
| 118 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (60 of 115 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 8.0 | 16.4 |  |  | 24.4 | 24.7 | 25.0 | top, current |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.8 |  |  | 16.8 | 16.8 | 16.8 | top | yes |
| 3 | Blackhand's Breadth (13965) | 8.0 | 8.2 |  |  | 16.2 | 16.6 | 16.8 | top |  |
| 4 | Weakness Analyzer (272438) | 13.8 | 2.1 |  |  | 16.0 | 16.1 | 16.7 | top, current | yes |
| 5 | Royal Seal of Eldre'Thalas (18467) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top, guide |  |
| 6 | Prism of Duality (278304) | 12.6 |  |  |  | 12.6 | 11.8 | 0.0 | top, guide |  |
| 7 | Second Wind (11819) | 3.8 | 8.2 |  |  | 12.1 | 12.1 | 12.3 | top, guide |  |
| 8 | Briarwood Reed (12930) | 11.5 |  |  |  | 11.5 | 11.7 | 12.2 | top, guide |  |
| 9 | Jewel of the Guard Captain (270225) | 10.2 |  |  |  | 10.2 | 10.4 | 10.8 | top |  |
| 10 | Everlook Delivery Bot (274760) | 0.0 | 10.6 |  |  | 10.6 | 10.6 | 10.6 | top, guide |  |
| 11 | Smolderweb's Eye (13213) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top, guide |  |
| 12 | Smokey's Lighter (13171) | 0.0 | 10.0 |  |  | 10.0 | 10.0 | 10.0 | top |  |
| 13 | Bolt's Charged Eyeball (280032) | 0.0 | 8.9 |  |  | 8.9 | 8.9 | 8.9 | top |  |
| 14 | Zarla's Snack Pouch (276744) | 8.4 |  |  |  | 8.4 | 8.5 | 8.9 | top |  |
| 15 | Burst of Knowledge (11832) | 2.0 | 6.2 |  |  | 8.2 | 8.8 | 8.8 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 17 | Barov Peasant Caller (14022) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | top |  |
| 18 | Draconic Infused Emblem (22268) | 0.0 | 7.4 |  |  | 7.4 | 7.4 | 7.4 | top, guide |  |
| 19 | Rune of the Guard Captain (19120) | 7.3 |  |  |  | 7.3 | 6.9 | 0.0 | top, guide |  |
| 20 | Serenity Field (272439) | 5.4 | 0.0 |  |  | 5.4 | 5.4 | 5.7 | top |  |
| 21 | Cannonball Runner (13382) | 5.2 |  |  |  | 5.2 | 4.9 | 0.0 | unvalued: unmodelled use |  |
| 22 | Uther's Strength (11302) | 4.6 |  |  |  | 4.6 | 4.7 | 4.9 | top |  |
| 23 | Pimgib's Collar (18354) | 4.0 |  |  |  | 4.0 | 4.7 | 4.7 | top, guide |  |
| 24 | Shard of the Scale (17064) | 2.5 |  |  |  | 2.5 | 3.2 | 3.2 | top |  |
| 30 | Ankh of Life (1713) | 1.2 |  |  |  | 1.2 | 1.6 | 1.3 | unvalued: unmodelled use |  |
| 36 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 99 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 108 | Seed of Eternity (278208) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (41 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 87.6 |  |  |  | 87.6 | 90.7 | 92.2 | top, top two-hand, guide |  |
| 2 | Eventide Blade (278221) | 80.2 |  |  |  | 80.2 | 81.4 | 84.8 | top, top one-hand, guide |  |
| 3 | Soulrip Staff (278229) | 79.1 |  |  |  | 79.1 | 82.8 | 83.2 | top, top two-hand |  |
| 4 | Dream's Divide (279513) | 82.2 |  |  |  | 82.2 | 83.2 | 75.5 | top, top one-hand | yes |
| 5 | Mindfang (20214) | 75.6 |  |  |  | 75.6 | 76.7 | 79.9 | top, top one-hand, current |  |
| 6 | Headmaster's Charge (13937) | 71.1 | 2.9 |  |  | 73.9 | 75.5 | 77.9 | top, top two-hand, guide |  |
| 7 | Staff of Sorrow (280082) | 72.4 |  |  |  | 72.4 | 74.5 | 59.4 | top, top two-hand, guide |  |
| 8 | Lord Valthalak's Staff of Command (22335) | 71.3 |  |  |  | 71.3 | 73.6 | 63.6 | top, top two-hand, guide |  |
| 9 | Rod of the Ogre Magi (18534) | 69.6 |  |  |  | 69.6 | 73.2 | 73.1 | top, top two-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 68.0 |  |  |  | 68.0 | 71.4 | 71.8 | top, top two-hand |  |
| 11 | Stoneflower Staff (18353) | 68.1 |  |  |  | 68.1 | 71.7 | 71.3 | top, top two-hand, guide |  |
| 12 | Whiteout Staff (19101) | 63.4 |  |  |  | 63.4 | 66.8 | 66.2 | top, top two-hand, guide |  |
| 13 | Trindlehaven Staff (13161) | 61.8 |  |  |  | 61.8 | 65.6 | 64.9 | top, top two-hand, guide |  |
| 14 | Witchblade (13964) | 61.4 |  |  |  | 61.4 | 63.0 | 64.7 | top, top one-hand, guide |  |
| 15 | Grove Subjugator's Blade (287034) | 59.3 |  |  |  | 59.3 | 59.8 | 62.6 | top, top one-hand, guide |  |
| 16 | Darkspear Insurgent's Spellblade (272083) | 58.7 |  |  |  | 58.7 | 60.7 | 61.6 | top, top one-hand, guide |  |
| 17 | Dancing Sliver (15854) | 58.2 |  |  |  | 58.2 | 61.2 | 61.2 | top, top two-hand |  |
| 18 | Kindling Stave (11750) | 57.3 |  |  |  | 57.3 | 59.4 | 60.2 | top |  |
| 19 | Wisepaw Totem (274420) | 56.7 |  |  |  | 56.7 | 59.8 | 59.2 | top |  |
| 20 | Blade of the New Moon (18372) | 56.4 |  |  |  | 56.4 | 57.1 | 59.7 | top, top one-hand, guide |  |
| 21 | Gallowsbough (278664) | 54.7 |  |  |  | 54.7 | 59.4 | 56.9 | top |  |
| 22 | Mind Carver (18396) | 55.3 |  |  |  | 55.3 | 55.9 | 58.4 | top one-hand, guide |  |
| 23 | Blade of Necromancy (22332) | 55.3 |  |  |  | 55.3 | 55.9 | 58.4 | top one-hand |  |
| 24 | Blade of Eternal Darkness (17780) | 47.6 | 7.5 |  |  | 55.1 | 55.6 | 57.7 | top one-hand, guide |  |
| 25 | Inventor's Focal Sword (17719) | 54.1 |  |  |  | 54.1 | 55.0 | 57.2 | guide |  |
| 26 | Spire of the Stoneshaper (12532) | 53.6 |  |  |  | 53.6 | 56.1 | 56.1 | unvalued: unmodelled use |  |
| 28 | Arbiter's Blade (11784) | 54.7 |  |  |  | 54.7 | 55.4 | 49.9 | guide |  |
| 36 | Solstice Staff of Magic (15278, suffix 990713) | 46.8 |  |  |  | 46.8 | 50.1 | 48.6 | guide |  |
| 37 | Holy War Sword of Magic (15221, suffix 990634) | 46.9 |  |  |  | 46.9 | 48.8 | 49.2 | guide |  |
| 72 | Elemental Mage Staff (944) | 27.6 |  |  |  | 27.6 | 30.7 | 28.3 | guide |  |
| 84 | Ironwood Blade (279259) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | guide |  |
| 106 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 108 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 112 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 113 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 116 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 117 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 122 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 149 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 196 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (28 of 541 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 22.3 |  |  |  | 22.3 | 22.5 | 23.5 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 19.7 |  |  |  | 19.7 | 21.7 | 20.4 | top, unvalued: unmodelled use |  |
| 3 | Tome of Shadow Force (19309) | 19.9 |  |  |  | 19.9 | 20.1 | 21.0 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 17.9 |  |  |  | 17.9 | 19.2 | 18.7 | top, guide |  |
| 5 | Scepter of Interminable Focus (22329) | 16.1 |  |  |  | 16.1 | 17.3 | 11.4 | top, guide |  |
| 6 | Book of the Dead (13353) | 15.2 |  |  |  | 15.2 | 17.3 | 15.6 | top, guide: unmodelled use |  |
| 7 | Spirit of Aquementas (11904) | 16.1 |  |  |  | 16.1 | 16.3 | 17.0 | top, guide |  |
| 8 | Tome of the Lost (22253) | 15.7 |  |  |  | 15.7 | 16.6 | 16.3 | top, guide |  |
| 9 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.6 | top, guide |  |
| 10 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.6 | top |  |
| 11 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.6 | top |  |
| 12 | Elegant Scepter of Magic (15940, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 13 | Bonecaster's Star of Magic (15986, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 14 | Astral Orb of Magic (15987, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 15 | Resplendent Orb of Magic (15988, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.6 | top |  |
| 16 | Drakestone of Shadow Wrath (10796, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 17 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 18 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.6 | top |  |
| 22 | Despair's End (278405) | 11.9 |  |  |  | 11.9 | 13.4 | 12.2 | top, guide |  |
| 23 | Globe of D'sak (13261) | 11.9 |  |  |  | 11.9 | 13.2 | 12.2 | top, guide |  |
| 29 | Lei of the Lifegiver (19312) | 10.5 |  |  |  | 10.5 | 10.9 | 11.3 | guide |  |
| 40 | Tome of Sacrifice (18602) | 8.3 |  |  |  | 8.3 | 8.4 | 8.8 | guide |  |
| 49 | Tome of Fiery Arcana (19311) | 4.7 |  |  |  | 4.7 | 4.8 | 4.9 | guide |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 2.9 |  |  |  | 2.9 | 4.0 | 2.9 | guide: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 11.8 |  |  |  | 11.8 | 12.7 | 12.3 | top, guide | yes |
| 2 | Bonecreeper Stylus (13938) | 9.8 |  |  |  | 9.8 | 10.4 | 10.2 | top, current |  |
| 3 | Sorrow's Reflection (278667) | 9.4 |  |  |  | 9.4 | 9.6 | 10.0 | top |  |
| 4 | Oblivion's Touch (18761) | 8.7 |  |  |  | 8.7 | 9.6 | 9.0 | top, guide |  |
| 5 | Skul's Ghastly Touch (13396) | 9.0 |  |  |  | 9.0 | 9.1 | 9.5 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 8.4 |  |  |  | 8.4 | 8.5 | 8.9 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.4 |  |  |  | 8.4 | 8.5 | 8.9 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.1 |  |  |  | 7.1 | 7.2 | 7.6 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.0 |  |  |  | 7.0 | 7.1 | 7.5 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.0 |  |  |  | 7.0 | 7.1 | 7.5 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 6.9 |  |  |  | 6.9 | 7.0 | 7.3 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 6.9 |  |  |  | 6.9 | 7.0 | 7.3 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.4 |  |  |  | 6.4 | 6.5 | 6.8 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.4 |  |  |  | 6.4 | 6.5 | 6.8 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.1 |  |  |  | 6.1 | 6.2 | 6.5 | top, guide |  |
| 16 | Torch of Light (279246) | 5.7 |  |  |  | 5.7 | 6.2 | 6.0 | top, guide |  |
| 17 | Wand of Pale Light (278305) | 5.4 |  |  |  | 5.4 | 5.4 | 5.7 | top |  |
| 18 | Tidesong Wand (276735) | 5.1 |  |  |  | 5.1 | 5.7 | 5.3 | top, guide |  |
| 19 | Satyr's Touch (287036) | 5.2 |  |  |  | 5.2 | 4.9 | 0.0 | top, guide |  |
| 20 | Wand of Eternal Light (22254) | 4.4 |  |  |  | 4.4 | 5.2 | 4.6 | top, guide |  |
| 21 | Sparklance Wand (280031) | 4.4 |  |  |  | 4.4 | 4.7 | 4.7 | top |  |
| 22 | Noxious Shooter (17745) | 3.8 |  |  |  | 3.8 | 3.9 | 4.1 | guide |  |
| 25 | Pyric Caduceus (11748) | 1.9 |  |  |  | 1.9 | 2.1 | 2.0 | guide |  |

