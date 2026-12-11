# Shortlist: affliction_shadow_bolt

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `1a90ae1835592139cb1d`, in 43s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 8.8% (below 16% spell hit).

Final set: spell hit 14.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 9.4774, Hit 8.6083, SpellPenetration 0.9365, SpellPower 0.7048, SpellDamage 0.7048, ShadowPower 0.6365
- below 16% spell hit: Crit 9.8274, Hit 7.8348, SpellPenetration 1.0041, SpellPower 0.7374, SpellDamage 0.7374, ShadowPower 0.6683
- above 16% spell hit: Crit 10.5609, SpellPenetration 1.0606, SpellPower 0.7635, SpellDamage 0.7635, ShadowPower 0.6938, Intellect 0.3282

## head (36 of 394 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 32.4 |  |  | 5.7 | 38.1 | 37.6 | 31.5 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Shawl of the Seventh Vision (279484) | 34.6 |  |  |  | 34.6 | 33.3 | 27.3 | top, current |  |
| 3 | Spellweaver's Turban (22267) | 34.0 |  |  |  | 34.0 | 32.8 | 26.6 | top, guide |  |
| 4 | Tempestwing Circlet (278280) | 27.6 |  |  |  | 27.6 | 27.5 | 31.6 | top |  |
| 5 | Crown of the Hollow Queen (278615) | 27.9 |  |  |  | 27.9 | 28.5 | 31.2 | top |  |
| 6 | Deathmist Mask (226909) | 27.5 |  |  | 3.2 | 30.7 | 29.7 | 24.8 | top, guide |  |
| 7 | Nemesis Skullcap (16929) | 27.7 |  |  |  | 27.7 | 27.5 | 30.3 | top |  |
| 8 | Hood of Twisted Renewal (278247) | 27.8 |  |  |  | 27.8 | 25.4 | 30.3 | top |  |
| 9 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 26.1 |  |  |  | 26.1 | 27.4 | 28.4 | top |  |
| 10 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 11 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top, guide |  |
| 12 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 13 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 14 | Cap of the Scarlet Savant (12752) | 24.1 |  |  |  | 24.1 | 24.2 | 27.7 | top |  |
| 15 | Crimson Felt Hat (18727) | 25.4 |  |  |  | 25.4 | 24.9 | 27.3 | top, guide |  |
| 16 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 23.5 |  |  |  | 23.5 | 24.7 | 25.7 | top |  |
| 17 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 23.5 |  |  |  | 23.5 | 24.7 | 25.7 | top |  |
| 18 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 22.9 |  |  |  | 22.9 | 24.1 | 25.0 | top |  |
| 19 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 22.9 |  |  |  | 22.9 | 24.1 | 25.0 | top |  |
| 20 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 22.9 |  |  |  | 22.9 | 24.1 | 25.0 | top |  |
| 21 | Felcloth Hood (14111) | 21.7 |  |  |  | 21.7 | 22.3 | 24.1 | guide |  |
| 22 | Dreadmist Mask (16698) | 17.8 |  |  | 4.2 | 22.0 | 20.3 | 23.8 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | The Postmaster's Band (13390) | 18.7 |  |  | 2.4 | 21.1 | 19.6 | 23.2 | guide |  |
| 25 | Brewmancer Nightcap (276877) | 20.5 |  |  |  | 20.5 | 21.2 | 22.7 | guide |  |
| 26 | Magister's Crown (16686) | 15.5 |  |  | 4.2 | 19.8 | 19.1 | 22.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Cowl of Dark Ambition (280072) | 18.9 |  |  |  | 18.9 | 19.1 | 21.3 | guide |  |
| 31 | Dreamweave Circlet (10041) | 19.4 |  |  |  | 19.4 | 18.3 | 20.6 | guide |  |
| 32 | Spellpower Goggles Xtreme Plus (15999) | 19.0 |  |  |  | 19.0 | 19.9 | 20.6 | guide |  |
| 33 | Devout Crown (16693) | 13.6 |  |  | 4.2 | 17.8 | 15.5 | 19.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 16.6 |  |  |  | 16.6 | 16.7 | 18.7 | guide |  |
| 38 | Crown of Maldazzar (284065) | 15.3 |  |  |  | 15.3 | 16.0 | 16.7 | guide |  |
| 41 | Headdress of the Damned (260195) | 14.6 |  |  |  | 14.6 | 15.4 | 16.0 | guide |  |
| 44 | Mooncloth Circlet (14140) | 14.4 |  |  |  | 14.4 | 13.2 | 14.6 | guide |  |
| 47 | Ironweave Cowl (22302) | 11.6 |  |  |  | 11.6 | 11.5 | 13.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 66 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (26 of 385 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 25.4 |  |  |  | 25.4 | 25.4 | 22.4 | top, current | yes |
| 2 | Onyxia Tooth Pendant (18404) | 18.1 |  |  |  | 18.1 | 17.7 | 10.6 | top |  |
| 3 | Orb of the Darkmoon (19426) | 16.8 |  |  |  | 16.8 | 16.6 | 17.7 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 17.0 |  |  |  | 17.0 | 16.3 | 9.5 | top, guide |  |
| 5 | Shockseed Amulet (278546) | 14.9 |  |  |  | 14.9 | 15.1 | 17.0 | top |  |
| 6 | Dark Advisor's Pendant (18691) | 14.8 |  |  |  | 14.8 | 15.2 | 16.5 | top, guide |  |
| 7 | Whisperchain Amulet (278453) | 14.4 |  |  |  | 14.4 | 15.0 | 15.9 | top |  |
| 8 | Emberfury Talisman (12929) | 13.7 |  |  |  | 13.7 | 14.3 | 15.1 | top, guide |  |
| 9 | Tempest Talisman (18317) | 13.4 |  |  |  | 13.4 | 12.9 | 14.7 | top, guide |  |
| 10 | Lady Maye's Pendant (14558) | 12.7 |  |  |  | 12.7 | 12.4 | 14.6 | top |  |
| 11 | Star of Mystaria (12103) | 14.1 |  |  |  | 14.1 | 12.1 | 3.1 | top, guide |  |
| 12 | Beads of Ogre Mojo (22149) | 12.3 |  |  |  | 12.3 | 12.3 | 13.9 | top, guide |  |
| 13 | Conqueror's Pendant (270126) | 11.8 |  |  |  | 11.8 | 11.4 | 12.8 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 11.1 |  |  |  | 11.1 | 11.1 | 12.7 | top, guide |  |
| 15 | Archlight Talisman (15856) | 11.0 |  |  |  | 11.0 | 11.1 | 12.4 | top, guide |  |
| 16 | Museum Keeper's Chain (281636) | 10.3 |  |  |  | 10.3 | 10.4 | 11.7 | top, guide |  |
| 17 | Jeweled Amulet of Cainwyn (1443) | 10.5 |  |  |  | 10.5 | 9.0 | 11.6 | top |  |
| 18 | Seed of Unreason (278271) | 10.9 |  |  |  | 10.9 | 10.3 | 11.5 | top |  |
| 19 | Illegible Dogtags (274384) | 10.2 |  |  |  | 10.2 | 10.5 | 11.2 | top, guide |  |
| 20 | Horn of Ve'han (275736) | 11.2 |  |  |  | 11.2 | 10.2 | 0.0 | top |  |
| 21 | Mark of Fordring (15411) | 9.5 |  |  |  | 9.5 | 9.8 | 10.6 | top |  |
| 22 | Eskhandar's Collar (18205) | 9.5 |  |  |  | 9.5 | 9.8 | 10.6 | top |  |
| 23 | Riptide Pendant (278933) | 9.5 |  |  |  | 9.5 | 9.8 | 10.6 | top |  |
| 25 | Anastari Heirloom (18728) | 8.9 |  |  |  | 8.9 | 9.4 | 9.8 | guide |  |
| 63 | Lei of Lilies (1315) | 2.4 |  |  |  | 2.4 | 0.7 | 1.6 | unvalued: unmodelled use |  |
| 64 | Lady Alizabeth's Pendant (13002) | 2.4 |  |  |  | 2.4 | 0.7 | 1.6 | guide |  |

## shoulder (30 of 350 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Spaulders (280882) | 31.3 |  |  | 5.7 | 37.0 | 36.6 | 31.2 | top, guide: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 32.4 |  |  |  | 32.4 | 33.1 | 36.1 | top, current |  |
| 3 | Demonheart Spaulders (273942) | 29.2 |  |  |  | 29.2 | 29.0 | 24.1 | top |  |
| 4 | Mantle of the Timbermaw (19050) | 24.8 |  |  |  | 24.8 | 25.3 | 27.8 | top, guide |  |
| 5 | Dreamless Sky Epaulets (278441) | 27.4 |  |  |  | 27.4 | 26.7 | 21.2 | top, guide |  |
| 6 | Shroud of the Nathrezim (18720) | 19.9 |  |  |  | 19.9 | 19.0 | 22.0 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 18.7 |  |  |  | 18.7 | 18.9 | 21.3 | top |  |
| 8 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top |  |
| 9 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top, guide |  |
| 10 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top |  |
| 11 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top |  |
| 12 | Burial Shawl (18681) | 18.2 |  |  |  | 18.2 | 18.4 | 20.5 | top, guide |  |
| 13 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 14 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 15 | Argent Shoulders (19059) | 18.8 |  |  |  | 18.8 | 18.8 | 19.8 | top, guide |  |
| 16 | Deathmist Mantle (226912) | 14.5 |  |  | 3.2 | 17.7 | 17.7 | 19.7 | top, guide |  |
| 17 | Defiler's Epaulets (20176) | 14.4 |  |  | 3.2 | 17.6 | 15.9 | 18.9 | top, guide |  |
| 18 | Felcloth Shoulders (14112) | 17.4 |  |  |  | 17.4 | 17.6 | 18.6 | top, guide |  |
| 19 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 16.5 |  |  |  | 16.5 | 17.4 | 18.0 | top |  |
| 20 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 16.5 |  |  |  | 16.5 | 17.4 | 18.0 | top |  |
| 21 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 16.5 |  |  |  | 16.5 | 17.4 | 18.0 | top |  |
| 22 | Darkspear Shoulderpads (272103) | 15.5 |  |  |  | 15.5 | 15.0 | 18.0 | guide |  |
| 23 | Magister's Mantle (16689) | 11.3 |  |  | 4.2 | 15.6 | 15.1 | 17.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Dreadmist Mantle (16701) | 11.6 |  |  | 4.2 | 15.9 | 15.7 | 17.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Thuzadin Mantle (22412) | 15.2 |  |  |  | 15.2 | 15.1 | 17.4 | guide |  |
| 31 | Necropile Mantle (14633) | 10.7 |  |  | 4.2 | 14.9 | 13.8 | 15.7 | guide |  |
| 33 | Deadwalker Mantle (14538) | 13.7 |  |  |  | 13.7 | 13.9 | 15.4 | guide |  |
| 34 | Devout Mantle (16695) | 9.7 |  |  | 4.2 | 14.0 | 12.4 | 15.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Ironweave Mantle (22305) | 9.2 |  |  |  | 9.2 | 9.1 | 10.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (30 of 945 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 24.7 |  |  |  | 24.7 | 24.2 | 17.0 | top, guide | yes |
| 2 | Arcanoweave Cloak (272411) | 22.0 |  |  |  | 22.0 | 21.4 | 14.8 | top, guide |  |
| 3 | Sapphiron Drape (17078) | 18.9 |  |  |  | 18.9 | 19.2 | 21.1 | top |  |
| 4 | Fel Cape (279269) | 19.0 |  |  |  | 19.0 | 19.9 | 21.0 | top, current |  |
| 5 | Eskhandar's Pelt (18204) | 18.1 |  |  |  | 18.1 | 17.7 | 10.6 | top |  |
| 6 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 14.9 |  |  |  | 14.9 | 14.0 | 15.5 | top, guide |  |
| 7 | Decayer's Drape (278270) | 15.2 |  |  |  | 15.2 | 14.9 | 7.4 | top |  |
| 8 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 9 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top, guide |  |
| 10 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 11 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 12 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 13 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 14 | Hide of the Wild (18510) | 12.5 |  |  |  | 12.5 | 12.6 | 14.0 | top, guide |  |
| 15 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 16 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 17 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 18 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 19 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 20 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 21 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 22 | Heliotrope Cloak (18496) | 12.1 |  |  |  | 12.1 | 12.1 | 13.8 | top |  |
| 23 | Spritecaster Cape (11623) | 12.4 |  |  |  | 12.4 | 12.0 | 13.3 | guide |  |
| 24 | Shroud of the Exile (15421) | 12.2 |  |  |  | 12.2 | 11.4 | 13.2 | guide |  |
| 36 | Amplifying Cloak (18350) | 12.9 |  |  |  | 12.9 | 11.7 | 13.0 | top, guide |  |
| 37 | Deep Woodlands Cloak (19121) | 10.8 |  |  |  | 10.8 | 10.9 | 12.1 | guide |  |
| 43 | Frostwolf Advisor's Cloak (19085) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | guide |  |
| 46 | Cloak of the Cosmos (18389) | 8.6 |  |  |  | 8.6 | 8.3 | 9.9 | guide |  |
| 48 | Runecloth Cloak (13860) | 8.4 |  |  |  | 8.4 | 8.5 | 9.5 | guide |  |
| 138 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (33 of 836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Robes (280883) | 35.5 |  |  | 5.7 | 41.1 | 39.7 | 26.2 | top, guide: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Robe of the Void (14153) | 34.8 |  |  |  | 34.8 | 36.0 | 38.1 | top, current: unmodelled use |  |
| 3 | Robe of Winter Night (14136) | 28.6 |  |  |  | 28.6 | 29.5 | 31.7 | top, guide |  |
| 4 | Robes of Dark Summons (280057) | 30.3 |  |  |  | 30.3 | 29.6 | 16.0 | top, guide |  |
| 5 | Alanna's Embrace (13314) | 26.1 |  |  |  | 26.1 | 26.5 | 29.4 | top, guide |  |
| 6 | Robe of Withered Boughs (278236) | 25.6 |  |  |  | 25.6 | 26.0 | 28.5 | top |  |
| 7 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 26.1 |  |  |  | 26.1 | 27.4 | 28.4 | top |  |
| 8 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 26.1 |  |  |  | 26.1 | 27.4 | 28.4 | top |  |
| 9 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 26.1 |  |  |  | 26.1 | 27.4 | 28.4 | top, guide |  |
| 10 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 26.1 |  |  |  | 26.1 | 27.4 | 28.4 | top |  |
| 11 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 26.1 |  |  |  | 26.1 | 27.4 | 28.4 | top |  |
| 12 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 26.1 |  |  |  | 26.1 | 27.4 | 28.4 | top |  |
| 13 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 14 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 15 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 16 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 17 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 18 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 19 | Vest of Unshackled Beasts (278541) | 23.8 |  |  |  | 23.8 | 24.0 | 27.3 | top |  |
| 24 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 23.5 |  |  |  | 23.5 | 24.7 | 25.7 | top |  |
| 25 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 23.5 |  |  |  | 23.5 | 24.7 | 25.7 | top |  |
| 26 | Robe of Everlasting Night (18385) | 23.2 |  |  |  | 23.2 | 23.1 | 25.4 | guide |  |
| 29 | Felcloth Robe (14106) | 22.9 |  |  |  | 22.9 | 24.1 | 25.0 | guide |  |
| 34 | Deathmist Robe (226906) | 19.5 |  |  | 3.2 | 22.7 | 21.0 | 24.6 | guide |  |
| 35 | The Postmaster's Tunic (13388) | 19.5 |  |  | 2.4 | 21.9 | 20.7 | 23.8 | guide |  |
| 36 | Magister's Robes (16688) | 17.0 |  |  | 4.2 | 21.2 | 19.8 | 23.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Necropile Robe (14626) | 15.6 |  |  | 4.2 | 19.9 | 18.6 | 20.9 | guide |  |
| 46 | Robes of the Royal Crown (11924) | 19.3 |  |  |  | 19.3 | 18.5 | 20.9 | guide |  |
| 49 | Devout Robe (16690) | 13.6 |  |  | 4.2 | 17.8 | 15.5 | 19.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Luxurious Smoking Jacket (276394) | 16.6 |  |  |  | 16.6 | 16.6 | 18.9 | guide |  |
| 56 | Dreadmist Robe (16700) | 9.9 |  |  | 4.2 | 14.1 | 12.5 | 15.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Ironweave Robe (22301) | 6.7 |  |  |  | 6.7 | 6.4 | 8.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (30 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 18.7 |  |  |  | 18.7 | 18.4 | 20.2 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 16.6 |  |  |  | 16.6 | 16.4 | 17.9 | top |  |
| 3 | Moonwake Bands (278210) | 15.1 |  |  |  | 15.1 | 13.9 | 16.0 | top, guide |  |
| 4 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top, guide |  |
| 5 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 6 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 7 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 8 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top, guide |  |
| 9 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 10 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 11 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 12 | Deathmist Bracers (226907) | 9.0 |  |  | 3.2 | 12.2 | 12.1 | 13.5 | top, guide |  |
| 13 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 12.1 |  |  |  | 12.1 | 12.7 | 13.2 | top |  |
| 14 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 12.1 |  |  |  | 12.1 | 12.7 | 13.2 | top |  |
| 15 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 12.1 |  |  |  | 12.1 | 12.7 | 13.2 | top |  |
| 16 | Sublime Wristguards (18497) | 12.0 |  |  |  | 12.0 | 11.4 | 13.1 | top, guide |  |
| 17 | Necropile Cuffs (14629) | 7.7 |  |  | 4.2 | 12.0 | 11.4 | 12.9 | top, guide |  |
| 18 | Dreadmist Bracers (16703) | 7.2 |  |  | 4.2 | 11.4 | 10.6 | 12.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Shackles of Lost Sisters (278505) | 12.0 |  |  |  | 12.0 | 10.9 | 12.1 | top |  |
| 20 | Netherpearl Cuffs (254067) | 10.9 |  |  |  | 10.9 | 10.5 | 11.9 | top, guide |  |
| 21 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 10.8 |  |  |  | 10.8 | 11.4 | 11.8 | top |  |
| 22 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 10.8 |  |  |  | 10.8 | 11.4 | 11.8 | top |  |
| 23 | Runecloth Cuffs (254123) | 10.3 |  |  |  | 10.3 | 10.4 | 11.7 | guide |  |
| 24 | Magister's Bindings (16683) | 6.2 |  |  | 4.2 | 10.5 | 9.5 | 11.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Devout Bracers (16697) | 6.5 |  |  | 4.2 | 10.8 | 9.5 | 11.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Manacle Cuffs (11962) | 8.8 |  |  |  | 8.8 | 8.6 | 10.3 | guide |  |
| 29 | Cultist's Cuffs (284104) | 9.8 |  |  |  | 9.8 | 9.2 | 10.0 | guide |  |
| 31 | Funeral Cuffs (12626) | 7.9 |  |  |  | 7.9 | 7.6 | 9.2 | guide |  |
| 40 | Ironweave Bracers (22313) | 6.4 |  |  |  | 6.4 | 5.7 | 2.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 41 | Magiskull Cuffs (13107) | 4.4 |  |  |  | 4.4 | 3.9 | 5.6 | guide |  |

## hands (28 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Gloves (280888) | 23.2 |  |  | 5.7 | 28.9 | 29.2 | 31.8 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Demonheart Gloves (273941) | 22.0 |  |  |  | 22.0 | 22.4 | 24.8 | top |  |
| 3 | Deathmist Wraps (226911) | 21.1 |  |  | 3.2 | 24.3 | 23.6 | 17.4 | top, guide |  |
| 4 | Mirewoven Mitts (278413) | 21.6 |  |  |  | 21.6 | 20.7 | 23.3 | top, guide |  |
| 5 | Felcloth Gloves (18407) | 21.0 |  |  |  | 21.0 | 22.1 | 22.9 | top, current |  |
| 6 | Sandworm Skin Gloves (20716) | 20.3 |  |  |  | 20.3 | 21.0 | 22.3 | top |  |
| 7 | Gloves of Flourishing Grace (278407) | 19.2 |  |  |  | 19.2 | 19.4 | 21.7 | top |  |
| 8 | Hands of Power (13253) | 19.8 |  |  |  | 19.8 | 19.4 | 21.4 | top, guide |  |
| 9 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top, guide |  |
| 10 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top |  |
| 11 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 12 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 13 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 17.2 |  |  |  | 17.2 | 18.0 | 18.7 | top |  |
| 14 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 17.2 |  |  |  | 17.2 | 18.0 | 18.7 | top |  |
| 15 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 16.5 |  |  |  | 16.5 | 17.4 | 18.0 | top |  |
| 16 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 16.5 |  |  |  | 16.5 | 17.4 | 18.0 | top |  |
| 17 | Dreadmist Wraps (16705) | 13.2 |  |  | 4.2 | 17.5 | 14.8 | 8.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Black Gloves (254101) | 16.0 |  |  |  | 16.0 | 15.3 | 17.3 | top, guide |  |
| 19 | Gordok's Handwraps (18369) | 16.0 |  |  |  | 16.0 | 15.5 | 17.0 | top |  |
| 20 | Earth Warder's Gloves (21318) | 15.5 |  |  |  | 15.5 | 16.2 | 16.8 | top, guide |  |
| 21 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 15.3 |  |  |  | 15.3 | 16.0 | 16.7 | top |  |
| 22 | Mana Shaping Handwraps (22256) | 15.3 |  |  |  | 15.3 | 14.6 | 16.6 | guide |  |
| 24 | Compound Gloves (287018) | 16.4 |  |  |  | 16.4 | 15.9 | 8.4 | top |  |
| 29 | Magister's Gloves (16684) | 10.8 |  |  | 4.2 | 15.1 | 13.2 | 15.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Raider Handwraps (272097) | 12.6 |  |  |  | 12.6 | 12.0 | 15.0 | guide |  |
| 32 | Gloves of Shadowy Mist (18306) | 13.6 |  |  |  | 13.6 | 12.7 | 14.1 | guide |  |
| 37 | Devout Gloves (16692) | 8.9 |  |  | 4.2 | 13.1 | 11.0 | 13.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Ironweave Gloves (22304) | 5.7 |  |  |  | 5.7 | 5.5 | 6.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (29 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 31.9 |  |  |  | 31.9 | 31.3 | 26.3 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 27.7 |  |  |  | 27.7 | 28.2 | 31.1 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 20.9 |  |  | 3.2 | 24.1 | 24.7 | 26.4 | top, guide |  |
| 4 | Magician's Cord (272393) | 19.6 |  |  |  | 19.6 | 19.5 | 22.4 | top, guide |  |
| 5 | Webwoven Sash (278659) | 21.7 |  |  |  | 21.7 | 18.6 | 12.5 | top, guide |  |
| 6 | Belt of Restorative Gales (278272) | 19.3 |  |  |  | 19.3 | 17.8 | 20.6 | top |  |
| 7 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 8 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top, guide |  |
| 9 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 10 | Ban'thok Sash (11662) | 19.7 |  |  |  | 19.7 | 19.0 | 12.4 | top, guide |  |
| 11 | Deathmist Belt (226905) | 15.0 |  |  | 3.2 | 18.2 | 17.4 | 19.6 | top, guide |  |
| 12 | Defiler's Cloth Girdle (20165) | 17.1 |  |  |  | 17.1 | 17.6 | 19.1 | top |  |
| 13 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 17.2 |  |  |  | 17.2 | 18.0 | 18.7 | top |  |
| 14 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 17.2 |  |  |  | 17.2 | 18.0 | 18.7 | top |  |
| 15 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 16.5 |  |  |  | 16.5 | 17.4 | 18.0 | top |  |
| 16 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 16.5 |  |  |  | 16.5 | 17.4 | 18.0 | top |  |
| 17 | Dreadmist Belt (16702) | 12.4 |  |  | 4.2 | 16.6 | 15.5 | 17.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Magister's Belt (16685) | 11.3 |  |  | 4.2 | 15.5 | 15.2 | 17.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Frostwolf Cloth Belt (19090) | 15.3 |  |  |  | 15.3 | 15.5 | 17.0 | top, guide |  |
| 20 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 15.3 |  |  |  | 15.3 | 16.0 | 16.7 | top |  |
| 21 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 15.3 |  |  |  | 15.3 | 16.0 | 16.7 | top |  |
| 22 | Black Waistcord (254087) | 14.4 |  |  |  | 14.4 | 14.7 | 16.1 | top, guide |  |
| 26 | Dustfeather Sash (12589) | 13.6 |  |  |  | 13.6 | 13.5 | 15.6 | guide |  |
| 28 | Devout Belt (16696) | 9.5 |  |  | 4.2 | 13.7 | 12.1 | 14.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Satyrmane Sash (17755) | 12.5 |  |  |  | 12.5 | 12.6 | 14.0 | guide |  |
| 33 | Clutch of Andros (13956) | 13.5 |  |  |  | 13.5 | 12.1 | 6.2 | guide |  |
| 34 | Valconian Sash (12083) | 12.0 |  |  |  | 12.0 | 12.5 | 13.0 | guide |  |
| 36 | Oddly Magical Belt (18475) | 11.3 |  |  |  | 11.3 | 11.8 | 12.2 | guide |  |
| 48 | Ironweave Belt (22306) | 5.7 |  |  |  | 5.7 | 5.5 | 6.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (33 of 406 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 39.0 |  |  |  | 39.0 | 40.2 | 43.4 | top, current | yes |
| 2 | Demonheart Leggings (280886) | 32.1 |  |  | 5.7 | 37.8 | 35.6 | 29.4 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Wildweave Pants (278389) | 32.9 |  |  |  | 32.9 | 32.2 | 27.4 | top |  |
| 4 | Moonscribe Trousers (278520) | 28.0 |  |  |  | 28.0 | 26.7 | 31.1 | top |  |
| 5 | Demonheart Leggings (273940) | 30.1 |  |  |  | 30.1 | 28.1 | 22.6 | top |  |
| 6 | Leggings of Torment (22342) | 25.8 |  |  |  | 25.8 | 26.4 | 28.8 | top, guide |  |
| 7 | Dreadspun Legwraps (278934) | 27.5 |  |  |  | 27.5 | 26.3 | 28.8 | top |  |
| 8 | Outrider's Silk Leggings (22747) | 26.3 |  |  |  | 26.3 | 25.4 | 28.7 | top, guide |  |
| 9 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top, guide |  |
| 10 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 11 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 25.5 |  |  |  | 25.5 | 26.7 | 27.8 | top |  |
| 12 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 13 | Deathmist Leggings (226910) | 23.8 |  |  | 3.2 | 27.0 | 26.2 | 20.6 | top, guide |  |
| 14 | Skyshroud Leggings (13170) | 24.3 |  |  |  | 24.3 | 24.8 | 26.8 | top, guide |  |
| 15 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 23.5 |  |  |  | 23.5 | 24.7 | 25.7 | top |  |
| 16 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 23.5 |  |  |  | 23.5 | 24.7 | 25.7 | top |  |
| 17 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 22.9 |  |  |  | 22.9 | 24.1 | 25.0 | top |  |
| 18 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 22.9 |  |  |  | 22.9 | 24.1 | 25.0 | top |  |
| 19 | Magister's Leggings (16687) | 20.0 |  |  | 4.2 | 24.2 | 20.8 | 16.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 21.6 |  |  |  | 21.6 | 22.7 | 23.6 | top |  |
| 21 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 21.6 |  |  |  | 21.6 | 22.7 | 23.6 | top |  |
| 22 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 21.0 |  |  |  | 21.0 | 22.1 | 22.9 | top |  |
| 23 | Opulent Leggings of Shadow Wrath (14283, suffix 1859) | 21.0 |  |  |  | 21.0 | 22.1 | 22.9 | top |  |
| 24 | Ghostweave Pants (14144) | 21.6 |  |  |  | 21.6 | 20.1 | 22.0 | guide |  |
| 25 | Felcloth Pants (14107) | 19.7 |  |  |  | 19.7 | 20.1 | 22.0 | guide |  |
| 27 | Spiritshroud Leggings (12965) | 20.1 |  |  |  | 20.1 | 18.4 | 21.5 | guide |  |
| 28 | Spellshock Leggings (9484) | 18.8 |  |  |  | 18.8 | 19.2 | 20.8 | guide |  |
| 30 | The Postmaster's Trousers (13389) | 16.8 |  |  | 2.4 | 19.2 | 17.3 | 20.6 | guide |  |
| 31 | Dreadmist Leggings (16699) | 15.5 |  |  | 4.2 | 19.7 | 17.2 | 20.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Devout Skirt (16694) | 13.3 |  |  | 4.2 | 17.5 | 14.6 | 17.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Threadbare Trousers (18346) | 16.2 |  |  |  | 16.2 | 17.0 | 17.6 | guide |  |
| 38 | Necropile Leggings (14632) | 12.3 |  |  | 4.2 | 16.5 | 14.8 | 17.6 | guide |  |
| 49 | Ironweave Pants (22303) | 12.5 |  |  |  | 12.5 | 11.2 | 4.9 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (34 of 366 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 34.9 |  |  |  | 34.9 | 33.0 | 25.5 | top, current | yes |
| 2 | Demonheart Boots (280889) | 16.8 |  |  | 5.7 | 22.5 | 22.6 | 24.6 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top |  |
| 4 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top, guide |  |
| 5 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 19.1 |  |  |  | 19.1 | 20.0 | 20.8 | top |  |
| 6 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 7 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 8 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 18.5 |  |  |  | 18.5 | 19.4 | 20.1 | top |  |
| 9 | Omnicast Boots (11822) | 17.2 |  |  |  | 17.2 | 17.5 | 19.2 | top, guide |  |
| 10 | Dragonrider Boots (18102) | 16.8 |  |  |  | 16.8 | 16.9 | 19.0 | top, guide |  |
| 11 | Necropile Boots (14631) | 13.2 |  |  | 4.2 | 17.5 | 16.5 | 18.4 | top, guide |  |
| 12 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 16.5 |  |  |  | 16.5 | 17.4 | 18.0 | top |  |
| 13 | Deathmist Sandals (226908) | 13.7 |  |  | 3.2 | 16.9 | 15.7 | 18.0 | top, guide |  |
| 14 | Demonheart Boots (273943) | 15.9 |  |  |  | 15.9 | 15.9 | 17.9 | top |  |
| 15 | Footwraps of Serenity (278455) | 17.2 |  |  |  | 17.2 | 15.8 | 17.7 | top |  |
| 16 | Venomspew Footpads (275606) | 16.8 |  |  |  | 16.8 | 16.6 | 17.7 | top, guide |  |
| 17 | Magister's Boots (16682) | 12.3 |  |  | 4.2 | 16.5 | 14.7 | 17.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Black Sandals (254113) | 15.1 |  |  |  | 15.1 | 15.4 | 16.8 | top, guide |  |
| 19 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 15.3 |  |  |  | 15.3 | 16.0 | 16.7 | top |  |
| 20 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 15.3 |  |  |  | 15.3 | 16.0 | 16.7 | top |  |
| 21 | Kayser's Boots of Precision (22231) | 16.1 |  |  |  | 16.1 | 14.9 | 9.0 | top, guide |  |
| 22 | Footwraps of the Fallen Watch (278254) | 15.7 |  |  |  | 15.7 | 14.7 | 16.0 | top |  |
| 25 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 14.6 |  |  |  | 14.6 | 15.4 | 16.0 | top |  |
| 26 | Maleki's Footwraps (18735) | 13.7 |  |  |  | 13.7 | 13.9 | 15.4 | guide |  |
| 27 | Defiler's Cloth Boots (20159) | 10.5 |  |  | 3.2 | 13.7 | 13.9 | 15.0 | guide |  |
| 28 | The Postmaster's Treads (13391) | 11.2 |  |  | 2.4 | 13.7 | 12.8 | 14.9 | guide |  |
| 29 | Wolfrunner Shoes (13101) | 13.8 |  |  |  | 13.8 | 12.6 | 14.7 | guide |  |
| 30 | Dreadmist Sandals (16704) | 9.8 |  |  | 4.2 | 14.0 | 12.9 | 14.5 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Ghostweave Boots (254129) | 13.4 |  |  |  | 13.4 | 12.4 | 13.6 | guide |  |
| 34 | Devout Sandals (16691) | 8.2 |  |  | 4.2 | 12.4 | 10.3 | 12.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Ironweave Boots (22311) | 11.5 |  |  |  | 11.5 | 10.3 | 3.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 51 | Stormcloth Boots (10039) | 5.6 |  |  |  | 5.6 | 5.9 | 6.1 | guide: set not in the sim |  |
| 56 | Fiery Sandals (254111) | 3.7 |  |  |  | 3.7 | 3.4 | 4.3 | guide |  |
| 68 | Fire Striders (13369) | 2.8 |  |  |  | 2.8 | 2.2 | 2.6 | guide |  |

## finger (31 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 21.5 |  |  |  | 21.5 | 22.4 | 23.5 | top, current | yes |
| 2 | Watcher's Signet of Brilliance (275977) | 20.0 |  |  |  | 20.0 | 20.9 | 22.0 | top |  |
| 3 | Band of the Bound Wyrm (278395) | 20.2 |  |  |  | 20.2 | 19.7 | 10.7 | top, guide |  |
| 4 | Dragonslayer's Signet (18403) | 17.3 |  |  |  | 17.3 | 17.5 | 19.5 | top |  |
| 5 | Don Mauricio's Band of Domination (22433) | 17.2 |  |  |  | 17.2 | 17.9 | 19.0 | top, current |  |
| 6 | Channeler's Ring (272406) | 18.6 |  |  |  | 18.6 | 17.6 | 11.5 | top, guide |  |
| 7 | Tracker's Signet of Brilliance (275973) | 16.5 |  |  |  | 16.5 | 17.2 | 18.2 | top |  |
| 8 | Eye of Orgrimmar (12545) | 16.4 |  |  |  | 16.4 | 16.9 | 18.2 | top, guide | yes |
| 9 | Don Julio's Band (19325) | 18.1 |  |  |  | 18.1 | 17.7 | 10.6 | top, guide |  |
| 10 | Rune Band of Wizardry (22339) | 17.8 |  |  |  | 17.8 | 17.4 | 9.9 | top, guide |  |
| 11 | Maiden's Circle (13001) | 15.5 |  |  |  | 15.5 | 15.1 | 16.7 | top, guide |  |
| 12 | Initiate's Signet of Brilliance (275969) | 15.1 |  |  |  | 15.1 | 15.7 | 16.7 | top |  |
| 13 | Don Rodrigo's Band (21563) | 14.2 |  |  |  | 14.2 | 14.8 | 15.9 | top, guide |  |
| 14 | Jereman's Bauble (275738) | 14.6 |  |  |  | 14.6 | 13.9 | 15.8 | top, guide |  |
| 15 | Band of the Damned (276073) | 14.4 |  |  |  | 14.4 | 13.8 | 15.7 | top, guide |  |
| 16 | The Postmaster's Seal (13392) | 11.9 |  |  | 2.4 | 14.3 | 13.3 | 14.7 | top, guide |  |
| 17 | Ring of Violet Diamonds (278921) | 13.4 |  |  |  | 13.4 | 14.0 | 14.5 | top |  |
| 18 | Amalgam's Band (22326) | 12.2 |  |  |  | 12.2 | 11.2 | 13.2 | top |  |
| 19 | Ring of Feral Hunger (279512) | 11.8 |  |  |  | 11.8 | 11.9 | 13.2 | top |  |
| 20 | Loop of Lingering Echoes (278433) | 11.6 |  |  |  | 11.6 | 11.6 | 13.2 | top |  |
| 21 | Gloomrunner's Ring (278426) | 12.9 |  |  |  | 12.9 | 11.8 | 0.0 | top, guide |  |
| 22 | Votive Ring (278519) | 12.1 |  |  |  | 12.1 | 10.9 | 12.9 | top |  |
| 23 | Ring of Demonic Guile (18314) | 12.7 |  |  |  | 12.7 | 10.1 | 4.2 | top, guide |  |
| 24 | Blood of the Martyr (17045) | 11.0 |  |  |  | 11.0 | 11.1 | 12.4 | top, guide |  |
| 25 | Deep Rooted Ring (19109) | 11.0 |  |  |  | 11.0 | 11.1 | 12.4 | top |  |
| 26 | Astraea's Promise (278498) | 12.3 |  |  |  | 12.3 | 10.5 | 12.0 | top |  |
| 30 | Advisor's Ring (19518) | 11.4 |  |  |  | 11.4 | 10.3 | 11.6 | guide |  |
| 82 | Signet of the Soulless Rider (284102) | 5.8 |  |  |  | 5.8 | 4.3 | 1.0 | unvalued: set not in the sim |  |
| 85 | Emperor's Seal of the Owl (11934, suffix 782) | 4.5 |  |  |  | 4.5 | 3.0 | 4.7 | guide |  |
| 120 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 162 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (60 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 9.5 | 16.8 |  |  | 26.3 | 26.6 | 27.3 | top, guide |  |
| 2 | Blackhand's Breadth (13965) | 9.5 | 8.0 |  |  | 17.5 | 17.9 | 18.6 | top |  |
| 3 | Weakness Analyzer (272438) | 12.7 | 3.8 |  |  | 16.4 | 17.0 | 17.5 | top, current | yes |
| 4 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 5 | Royal Seal of Eldre'Thalas (18467) | 12.7 |  |  |  | 12.7 | 13.3 | 13.7 | top, guide |  |
| 6 | Briarwood Reed (12930) | 10.6 |  |  |  | 10.6 | 11.1 | 11.5 | top, guide |  |
| 7 | Jewel of the Guard Captain (270225) | 10.4 |  |  |  | 10.4 | 10.8 | 11.4 | top |  |
| 8 | Prism of Duality (278304) | 10.3 |  |  |  | 10.3 | 9.4 | 0.0 | top, guide |  |
| 9 | Second Wind (11819) | 3.5 | 6.1 |  |  | 9.6 | 9.8 | 9.9 | top, guide |  |
| 10 | Everlook Pathcarver (274759) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | top |  |
| 11 | Smolderweb's Eye (13213) | 8.6 |  |  |  | 8.6 | 7.8 | 0.0 | top, guide |  |
| 12 | Zarla's Snack Pouch (276744) | 7.8 |  |  |  | 7.8 | 8.1 | 8.4 | top |  |
| 13 | Burst of Knowledge (11832) | 3.1 | 4.8 |  |  | 7.8 | 4.7 | 6.6 | top |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 15 | Smokey's Lighter (13171) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 16 | Draconic Infused Emblem (22268) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top, guide |  |
| 17 | Infernal Lasso (219345) | 5.6 |  |  |  | 5.6 | 5.9 | 6.1 | top, unvalued: unmodelled use |  |
| 18 | Rune of the Guard Captain (19120) | 6.0 |  |  |  | 6.0 | 5.5 | 0.0 | top, guide |  |
| 19 | Serenity Field (272439) | 4.9 | 0.1 |  |  | 5.0 | 5.2 | 5.4 | top |  |
| 20 | Everlook Delivery Bot (274760) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top, guide |  |
| 21 | Uther's Strength (11302) | 4.2 |  |  |  | 4.2 | 4.4 | 4.6 | top |  |
| 22 | Pimgib's Collar (18354) | 4.4 |  |  |  | 4.4 | 0.9 | 3.1 | top |  |
| 23 | Cannonball Runner (13382) | 4.3 |  |  |  | 4.3 | 3.9 | 0.0 | unvalued: unmodelled use |  |
| 24 | Bolt's Charged Eyeball (280032) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 29 | Ankh of Life (1713) | 2.0 |  |  |  | 2.0 | 0.6 | 1.3 | unvalued: unmodelled use |  |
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

## mainhand (40 of 612 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 84.9 |  |  |  | 84.9 | 87.9 | 93.2 | top, top two-hand, guide |  |
| 2 | Eventide Blade (278221) | 75.7 |  |  |  | 75.7 | 79.1 | 82.3 | top, top one-hand, current | yes |
| 3 | Soulrip Staff (278229) | 75.2 |  |  |  | 75.2 | 74.2 | 80.1 | top, top two-hand |  |
| 4 | Mindfang (20214) | 71.5 |  |  |  | 71.5 | 74.7 | 77.7 | top, top one-hand, guide |  |
| 5 | Astralthorn Dagger (278454) | 70.9 |  |  |  | 70.9 | 74.3 | 77.1 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 74.6 |  |  |  | 74.6 | 76.5 | 71.8 | top, top one-hand |  |
| 7 | Headmaster's Charge (13937) | 66.7 | 3.4 |  |  | 70.1 | 70.7 | 74.3 | top, top two-hand, guide |  |
| 8 | Rod of the Ogre Magi (18534) | 67.2 |  |  |  | 67.2 | 68.0 | 73.3 | top, top two-hand, guide |  |
| 9 | Stoneflower Staff (18353) | 65.0 |  |  |  | 65.0 | 66.9 | 71.9 | top, top two-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 64.0 |  |  |  | 64.0 | 63.4 | 69.2 | top, top two-hand |  |
| 11 | Staff of Sorrow (280082) | 66.7 |  |  |  | 66.7 | 64.8 | 57.6 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 64.8 |  |  |  | 64.8 | 65.7 | 61.9 | top, top two-hand, guide |  |
| 13 | Whiteout Staff (19101) | 58.6 |  |  |  | 58.6 | 60.2 | 64.7 | top, top two-hand, guide |  |
| 14 | Trindlehaven Staff (13161) | 58.1 |  |  |  | 58.1 | 57.2 | 63.0 | top, top two-hand, guide |  |
| 15 | Witchblade (13964) | 56.6 |  |  |  | 56.6 | 58.9 | 61.8 | top, top one-hand, guide |  |
| 16 | Grove Subjugator's Blade (287034) | 55.8 |  |  |  | 55.8 | 59.5 | 61.4 | top, top one-hand, guide |  |
| 17 | Blade of the New Moon (18372) | 56.0 |  |  |  | 56.0 | 58.8 | 61.1 | top, top one-hand, guide |  |
| 18 | Kindling Stave (11750) | 54.9 |  |  |  | 54.9 | 56.8 | 60.3 | top, top two-hand |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 54.4 |  |  |  | 54.4 | 55.8 | 59.1 | top, top one-hand, guide |  |
| 20 | Dancing Sliver (15854) | 55.8 |  |  |  | 55.8 | 54.2 | 59.0 | top |  |
| 21 | Wisepaw Totem (274420) | 52.5 |  |  |  | 52.5 | 53.9 | 57.9 | top |  |
| 23 | Inventor's Focal Sword (17719) | 51.8 |  |  |  | 51.8 | 54.1 | 56.4 | top one-hand, guide |  |
| 24 | Mind Carver (18396) | 50.7 |  |  |  | 50.7 | 53.1 | 55.0 | guide |  |
| 25 | Blade of Necromancy (22332) | 50.7 |  |  |  | 50.7 | 53.1 | 55.0 | top one-hand |  |
| 26 | Spire of the Stoneshaper (12532) | 49.5 |  |  |  | 49.5 | 51.0 | 54.4 | unvalued: unmodelled use |  |
| 28 | Blade of Eternal Darkness (17780) | 43.7 | 5.1 |  |  | 48.8 | 50.8 | 52.5 | guide |  |
| 31 | Arbiter's Blade (11784) | 49.6 |  |  |  | 49.6 | 50.9 | 47.4 | guide |  |
| 37 | Solstice Staff of the Elder (15278, suffix 990712) | 44.0 |  |  |  | 44.0 | 43.5 | 47.7 | guide |  |
| 38 | Holy War Sword of the Elder (15221, suffix 990631) | 43.5 |  |  |  | 43.5 | 44.4 | 47.1 | guide |  |
| 89 | Ironwood Blade (279259) | 8.6 |  |  |  | 8.6 | 7.8 | 0.0 | guide |  |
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

## offhand (26 of 541 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 20.4 |  |  |  | 20.4 | 21.4 | 22.1 | top, guide | yes |
| 2 | Tome of Shadow Force (19309) | 19.7 |  |  |  | 19.7 | 20.7 | 21.5 | top, current |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 18.9 |  |  |  | 18.9 | 18.3 | 20.6 | top, unvalued: unmodelled use |  |
| 4 | Obsidian Bauble (18316) | 17.6 |  |  |  | 17.6 | 18.0 | 19.7 | top, guide |  |
| 5 | Scepter of Interminable Focus (22329) | 17.2 |  |  |  | 17.2 | 15.9 | 14.1 | top |  |
| 6 | Book of the Dead (13353) | 15.7 |  |  |  | 15.7 | 14.6 | 17.1 | top, guide: unmodelled use |  |
| 7 | Tome of the Lost (22253) | 14.5 |  |  |  | 14.5 | 14.9 | 16.0 | top, guide |  |
| 8 | Spirit of Aquementas (11904) | 14.8 |  |  |  | 14.8 | 15.5 | 16.0 | top, guide |  |
| 9 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 14.6 |  |  |  | 14.6 | 15.4 | 16.0 | top, guide |  |
| 10 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 14.6 |  |  |  | 14.6 | 15.4 | 16.0 | top |  |
| 11 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 14.6 |  |  |  | 14.6 | 15.4 | 16.0 | top |  |
| 12 | Drakestone of Shadow Wrath (10796, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 13 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 14 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 15 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 16 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 17 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 18 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 13.4 |  |  |  | 13.4 | 14.0 | 14.6 | top |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 12.7 |  |  |  | 12.7 | 13.4 | 13.9 | top |  |
| 22 | Globe of D'sak (13261) | 11.8 |  |  |  | 11.8 | 11.9 | 13.3 | guide |  |
| 25 | Despair's End (278405) | 11.1 |  |  |  | 11.1 | 11.1 | 12.7 | guide |  |
| 37 | Tome of Sacrifice (18602) | 8.3 |  |  |  | 8.3 | 8.7 | 9.0 | guide |  |
| 51 | Lapidis Tankard of Tidesippe (4696) | 3.9 |  |  |  | 3.9 | 1.9 | 3.4 | guide: unmodelled use |  |
| 56 | Tome of Fiery Arcana (19311) | 2.5 |  |  |  | 2.5 | 2.6 | 2.6 | guide |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 11.0 |  |  |  | 11.0 | 11.2 | 12.2 | top, current | yes |
| 2 | Sorrow's Reflection (278667) | 9.7 |  |  |  | 9.7 | 10.1 | 10.6 | top |  |
| 3 | Bonecreeper Stylus (13938) | 9.0 |  |  |  | 9.0 | 9.2 | 10.0 | top, guide |  |
| 4 | Skul's Ghastly Touch (13396) | 8.9 |  |  |  | 8.9 | 9.4 | 9.7 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 8.2 |  |  |  | 8.2 | 8.2 | 9.2 | top, guide |  |
| 6 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 8.3 |  |  |  | 8.3 | 8.7 | 9.0 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 7.8 |  |  |  | 7.8 | 8.1 | 8.4 | top, guide |  |
| 8 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.0 |  |  |  | 7.0 | 7.4 | 7.6 | top |  |
| 9 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.0 |  |  |  | 7.0 | 7.4 | 7.6 | top |  |
| 10 | Felflick's Fire Flicker (275837) | 6.6 |  |  |  | 6.6 | 6.9 | 7.2 | top, guide |  |
| 11 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.4 |  |  |  | 6.4 | 6.7 | 6.9 | top |  |
| 12 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.4 |  |  |  | 6.4 | 6.7 | 6.9 | top |  |
| 13 | Lethtendris's Wand (18301) | 6.3 |  |  |  | 6.3 | 6.6 | 6.9 | top, guide |  |
| 14 | Greater Eternal Wand (249237) | 6.3 |  |  |  | 6.3 | 6.6 | 6.9 | top, guide |  |
| 15 | Tidesong Wand (276735) | 5.8 |  |  |  | 5.8 | 5.8 | 6.6 | top, guide |  |
| 16 | Lesser Eternal Wand (249232) | 5.6 |  |  |  | 5.6 | 5.9 | 6.1 | top, guide |  |
| 17 | Torch of Light (279246) | 6.0 |  |  |  | 6.0 | 4.9 | 5.8 | top, guide |  |
| 18 | Sparklance Wand (280031) | 5.4 |  |  |  | 5.4 | 5.1 | 5.7 | top |  |
| 19 | Wand of Pale Light (278305) | 4.9 |  |  |  | 4.9 | 5.2 | 5.3 | top |  |
| 20 | Wand of Eternal Light (22254) | 4.4 |  |  |  | 4.4 | 3.6 | 4.7 | top |  |
| 21 | Satyr's Touch (287036) | 4.3 |  |  |  | 4.3 | 3.9 | 0.0 | top, guide |  |

