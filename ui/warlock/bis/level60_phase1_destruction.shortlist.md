# Shortlist: destruction

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `66c37a211b86130137f1`, in 1m54s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 15.6% (below 16% spell hit).

Final set: spell hit 16.6% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 9.0771, Hit 7.4966, SpellPenetration 1.2668, SpellPower 0.7925, SpellDamage 0.7925, ShadowPower 0.6622
- below 16% spell hit: Hit 9.3704, Crit 8.6749, SpellPenetration 1.2187, SpellPower 0.7731, SpellDamage 0.7731, ShadowPower 0.6454
- above 16% spell hit: Crit 9.2501, SpellPenetration 1.2929, SpellPower 0.8057, SpellDamage 0.8057, ShadowPower 0.6745, Intellect 0.2240

## head (35 of 394 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 35.0 |  |  | 5.6 | 40.6 | 41.1 | 31.5 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Spellweaver's Turban (22267) | 34.9 |  |  |  | 34.9 | 35.7 | 27.7 | top, guide |  |
| 3 | Shawl of the Seventh Vision (279484) | 33.5 |  |  |  | 33.5 | 34.2 | 26.2 | top |  |
| 4 | Deathmist Mask (226909) | 28.9 |  |  | 3.6 | 32.5 | 32.8 | 23.5 | top, guide |  |
| 5 | Crown of the Hollow Queen (278615) | 32.1 |  |  |  | 32.1 | 30.5 | 31.3 | top |  |
| 6 | Nemesis Skullcap (16929) | 30.7 |  |  |  | 30.7 | 29.1 | 29.9 | top |  |
| 7 | Tempestwing Circlet (278280) | 28.8 |  |  |  | 28.8 | 26.6 | 27.2 | top |  |
| 8 | Crimson Felt Hat (18727) | 27.7 |  |  |  | 27.7 | 26.3 | 27.2 | top, guide |  |
| 9 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 27.1 |  |  |  | 27.1 | 26.5 | 27.7 | top |  |
| 10 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 11 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top, guide |  |
| 12 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 13 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 14 | Hood of Twisted Renewal (278247) | 26.5 |  |  |  | 26.5 | 23.9 | 24.9 | top |  |
| 15 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 24.5 |  |  |  | 24.5 | 23.9 | 25.0 | top |  |
| 16 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 24.5 |  |  |  | 24.5 | 23.9 | 25.0 | top |  |
| 17 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 23.8 |  |  |  | 23.8 | 23.2 | 24.3 | top |  |
| 18 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 23.8 |  |  |  | 23.8 | 23.2 | 24.3 | top |  |
| 19 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 23.8 |  |  |  | 23.8 | 23.2 | 24.3 | top |  |
| 20 | Cap of the Scarlet Savant (12752) | 24.1 |  |  |  | 24.1 | 22.2 | 23.0 | top |  |
| 21 | Dreadmist Mask (16698) | 19.1 |  |  | 4.8 | 23.9 | 22.0 | 22.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | The Postmaster's Band (13390) | 20.3 |  |  | 2.8 | 23.1 | 21.1 | 21.3 | guide |  |
| 23 | Felcloth Hood (14111) | 22.8 |  |  |  | 22.8 | 21.8 | 22.5 | guide |  |
| 24 | Magister's Crown (16686) | 17.7 |  |  | 4.8 | 22.4 | 20.6 | 20.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Spellpower Goggles Xtreme Plus (15999) | 21.4 |  |  |  | 21.4 | 20.9 | 21.8 | guide |  |
| 27 | Brewmancer Nightcap (276877) | 21.6 |  |  |  | 21.6 | 20.7 | 21.4 | guide |  |
| 28 | Cowl of Dark Ambition (280072) | 21.4 |  |  |  | 21.4 | 20.1 | 20.5 | guide |  |
| 31 | Dreamweave Circlet (10041) | 20.8 |  |  |  | 20.8 | 19.5 | 20.2 | guide |  |
| 33 | Devout Crown (16693) | 14.2 |  |  | 4.8 | 18.9 | 17.0 | 17.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 18.7 |  |  |  | 18.7 | 17.6 | 17.9 | guide |  |
| 39 | Crown of Maldazzar (284065) | 15.9 |  |  |  | 15.9 | 15.5 | 16.2 | guide |  |
| 44 | Mooncloth Circlet (14140) | 15.0 |  |  |  | 15.0 | 14.1 | 14.9 | guide |  |
| 48 | Ironweave Cowl (22302) | 13.2 |  |  |  | 13.2 | 12.2 | 12.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 66 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (27 of 384 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Orb of the Darkmoon (19426) | 18.2 |  |  |  | 18.2 | 17.5 | 18.4 | top, guide |  |
| 2 | Nacreous Shell Necklace (22403) | 17.0 |  |  |  | 17.0 | 18.3 | 9.0 | top, current | yes |
| 3 | Onyxia Tooth Pendant (18404) | 16.6 |  |  |  | 16.6 | 18.0 | 9.3 | top |  |
| 4 | Shockseed Amulet (278546) | 15.9 |  |  |  | 15.9 | 14.8 | 15.4 | top |  |
| 5 | Dark Advisor's Pendant (18691) | 15.6 |  |  |  | 15.6 | 14.9 | 15.3 | top, guide |  |
| 6 | Whisperchain Amulet (278453) | 14.6 |  |  |  | 14.6 | 14.1 | 14.9 | top |  |
| 7 | Lady Maye's Pendant (14558) | 14.4 |  |  |  | 14.4 | 13.2 | 13.1 | top |  |
| 8 | Star of Mystaria (12103) | 12.5 |  |  |  | 12.5 | 14.4 | 2.1 | top, guide |  |
| 9 | Emberfury Talisman (12929) | 13.8 |  |  |  | 13.8 | 13.3 | 14.1 | top, guide |  |
| 10 | Beads of Ogre Mojo (22149) | 13.9 |  |  |  | 13.9 | 13.0 | 13.2 | top, guide |  |
| 11 | Tempest Talisman (18317) | 13.0 |  |  |  | 13.0 | 12.1 | 12.7 | top, guide |  |
| 12 | Conqueror's Pendant (270126) | 12.9 |  |  |  | 12.9 | 12.1 | 12.5 | top |  |
| 13 | Demon Worshipper's Necklace (287035) | 12.6 |  |  |  | 12.6 | 11.7 | 11.8 | top, guide |  |
| 14 | Archlight Talisman (15856) | 12.5 |  |  |  | 12.5 | 11.7 | 11.9 | top, guide |  |
| 15 | Horn of Ve'han (275736) | 9.7 |  |  |  | 9.7 | 12.2 | 0.0 | top |  |
| 16 | Museum Keeper's Chain (281636) | 11.7 |  |  |  | 11.7 | 11.0 | 11.1 | top, guide |  |
| 17 | Illegible Dogtags (274384) | 11.5 |  |  |  | 11.5 | 11.0 | 11.4 | top, guide |  |
| 18 | Jeweled Amulet of Cainwyn (1443) | 11.1 |  |  |  | 11.1 | 9.7 | 9.7 | top |  |
| 19 | Courier's Clasp (279833) | 10.0 |  |  |  | 10.0 | 9.1 | 9.3 | top |  |
| 20 | Anastari Heirloom (18728) | 9.8 |  |  |  | 9.8 | 9.5 | 10.0 | top, guide |  |
| 21 | Seed of Unreason (278271) | 10.0 |  |  |  | 10.0 | 9.3 | 10.0 | top |  |
| 22 | Everstaring Abomination Eye (284097) | 8.1 |  |  |  | 8.1 | 9.8 | 0.5 | top |  |
| 23 | Frost's Whisper Pendant (281281) | 9.5 |  |  |  | 9.5 | 9.3 | 9.7 | top |  |
| 24 | Animated Chain Necklace (18723) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top |  |
| 30 | Eskhandar's Collar (18205) | 9.1 |  |  |  | 9.1 | 8.7 | 9.3 | top |  |
| 65 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 1.0 | 1.2 | unvalued: unmodelled use |  |
| 66 | Lady Alizabeth's Pendant (13002) | 1.5 |  |  |  | 1.5 | 1.0 | 1.2 | guide |  |

## shoulder (36 of 350 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Spaulders (280882) | 31.5 |  |  | 5.6 | 37.1 | 37.6 | 29.0 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 34.9 |  |  |  | 34.9 | 33.2 | 34.4 | top |  |
| 3 | Demonheart Spaulders (273942) | 29.4 |  |  |  | 29.4 | 29.8 | 22.2 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 28.7 |  |  |  | 28.7 | 29.2 | 20.1 | top, guide |  |
| 5 | Mantle of the Timbermaw (19050) | 26.4 |  |  |  | 26.4 | 25.0 | 25.9 | top, guide |  |
| 6 | Argent Shoulders (19059) | 20.5 |  |  |  | 20.5 | 19.8 | 20.7 | top, guide |  |
| 7 | Burial Shawl (18681) | 20.6 |  |  |  | 20.6 | 19.4 | 19.7 | top, guide |  |
| 8 | Deathmist Mantle (226912) | 16.8 |  |  | 3.6 | 20.4 | 19.2 | 19.5 | top, guide |  |
| 9 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top |  |
| 10 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top, guide |  |
| 11 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top |  |
| 12 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top |  |
| 13 | Shroud of the Nathrezim (18720) | 20.2 |  |  |  | 20.2 | 18.5 | 19.1 | top, guide |  |
| 14 | Spritewing Mantle (278263) | 19.6 |  |  |  | 19.6 | 18.3 | 18.8 | top |  |
| 15 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 16 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 17 | Defiler's Epaulets (20176) | 15.8 |  |  | 3.0 | 18.8 | 17.5 | 17.2 | top, guide |  |
| 18 | Felcloth Shoulders (14112) | 17.7 |  |  |  | 17.7 | 17.1 | 17.9 | top, guide |  |
| 19 | Dreadmist Mantle (16701) | 13.2 |  |  | 4.8 | 17.9 | 16.9 | 17.0 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Magister's Mantle (16689) | 12.9 |  |  | 4.8 | 17.7 | 16.3 | 16.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Darkspear Shoulderpads (272103) | 17.6 |  |  |  | 17.6 | 15.9 | 15.7 | guide |  |
| 22 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 17.2 |  |  |  | 17.2 | 16.8 | 17.5 | top |  |
| 23 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 17.2 |  |  |  | 17.2 | 16.8 | 17.5 | top |  |
| 24 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 17.2 |  |  |  | 17.2 | 16.8 | 17.5 | top |  |
| 25 | Thuzadin Mantle (22412) | 17.3 |  |  |  | 17.3 | 16.0 | 16.1 | guide |  |
| 26 | Sunderseer Mantle (13185) | 16.3 |  |  |  | 16.3 | 14.7 | 15.0 | guide |  |
| 28 | Necropile Mantle (14633) | 11.3 |  |  | 4.7 | 16.0 | 14.9 | 15.2 | guide |  |
| 29 | Rotgrip Mantle (17732) | 15.7 |  |  |  | 15.7 | 14.5 | 14.5 | guide |  |
| 30 | Kentic Amice (11624) | 15.6 |  |  |  | 15.6 | 14.4 | 14.7 | guide |  |
| 33 | Devout Mantle (16695) | 10.3 |  |  | 4.8 | 15.1 | 13.6 | 13.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Soulstealer Mantle (13374) | 14.1 |  |  |  | 14.1 | 14.8 | 4.9 | guide |  |
| 36 | Deadwalker Mantle (14538) | 14.5 |  |  |  | 14.5 | 13.7 | 13.9 | guide |  |
| 37 | Runecloth Shoulders (13867) | 14.0 |  |  |  | 14.0 | 12.9 | 13.0 | guide |  |
| 38 | Ghostweave Mantle (254127) | 13.1 |  |  |  | 13.1 | 12.4 | 13.1 | guide |  |
| 44 | Ironweave Mantle (22305) | 10.4 |  |  |  | 10.4 | 9.6 | 9.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 944 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 25.5 |  |  |  | 25.5 | 26.7 | 16.7 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 22.6 |  |  |  | 22.6 | 23.7 | 14.7 | top, guide |  |
| 3 | Sapphiron Drape (17078) | 20.5 |  |  |  | 20.5 | 19.4 | 20.0 | top |  |
| 4 | Fel Cape (279269) | 19.0 |  |  |  | 19.0 | 18.4 | 19.4 | top, guide |  |
| 5 | Eskhandar's Pelt (18204) | 16.6 |  |  |  | 16.6 | 18.0 | 9.3 | top |  |
| 6 | Decayer's Drape (278270) | 16.4 |  |  |  | 16.4 | 17.9 | 9.1 | top |  |
| 7 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 15.1 |  |  |  | 15.1 | 14.6 | 14.9 | top, guide |  |
| 8 | Master's Cloak of Magic (10249, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top, guide |  |
| 9 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 10 | Masterwork Cape of Magic (10267, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 11 | Supreme Cape of Magic (15437, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 12 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 13.9 |  |  |  | 13.9 | 13.6 | 14.2 | top |  |
| 13 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 13.9 |  |  |  | 13.9 | 13.6 | 14.2 | top |  |
| 14 | Hide of the Wild (18510) | 14.1 |  |  |  | 14.1 | 13.3 | 13.5 | top, guide |  |
| 15 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 16 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 17 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 18 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 19 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 20 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 21 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 22 | Spritecaster Cape (11623) | 13.5 |  |  |  | 13.5 | 12.7 | 13.1 | top, guide |  |
| 23 | Amplifying Cloak (18350) | 13.3 |  |  |  | 13.3 | 12.5 | 13.2 | top, guide |  |
| 24 | Shroud of the Exile (15421) | 13.2 |  |  |  | 13.2 | 12.2 | 12.5 | guide |  |
| 36 | Deep Woodlands Cloak (19121) | 12.2 |  |  |  | 12.2 | 11.5 | 11.7 | guide |  |
| 43 | Frostwolf Advisor's Cloak (19085) | 11.1 |  |  |  | 11.1 | 10.8 | 11.3 | guide |  |
| 44 | Cloak of the Cosmos (18389) | 9.7 |  |  |  | 9.7 | 8.8 | 8.8 | guide |  |
| 46 | Runecloth Cloak (13860) | 9.5 |  |  |  | 9.5 | 8.9 | 9.0 | guide |  |
| 47 | Cloak of Flames (3475) | 7.5 |  |  |  | 7.5 | 9.4 | 0.0 | guide |  |
| 82 | Mageflame Cloak (13007) | 2.7 |  |  |  | 2.7 | 2.7 | 2.8 | guide |  |
| 137 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (33 of 836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Robes (280883) | 35.6 |  |  | 5.6 | 41.2 | 43.7 | 25.3 | top, guide: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Robe of the Void (14153) | 39.1 |  |  |  | 39.1 | 37.8 | 39.1 | top, current: unmodelled use |  |
| 3 | Robes of Dark Summons (280057) | 30.1 |  |  |  | 30.1 | 33.1 | 16.9 | top, guide |  |
| 4 | Alanna's Embrace (13314) | 30.5 |  |  |  | 30.5 | 28.8 | 29.5 | top, guide |  |
| 5 | Robe of Winter Night (14136) | 30.1 |  |  |  | 30.1 | 28.7 | 29.7 | top, guide |  |
| 6 | Robe of Withered Boughs (278236) | 28.8 |  |  |  | 28.8 | 27.4 | 28.0 | top |  |
| 7 | Vest of Unshackled Beasts (278541) | 28.0 |  |  |  | 28.0 | 26.1 | 26.6 | top |  |
| 8 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 27.1 |  |  |  | 27.1 | 26.5 | 27.7 | top |  |
| 9 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 27.1 |  |  |  | 27.1 | 26.5 | 27.7 | top |  |
| 10 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 27.1 |  |  |  | 27.1 | 26.5 | 27.7 | top, guide |  |
| 11 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 27.1 |  |  |  | 27.1 | 26.5 | 27.7 | top |  |
| 12 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 27.1 |  |  |  | 27.1 | 26.5 | 27.7 | top |  |
| 13 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 27.1 |  |  |  | 27.1 | 26.5 | 27.7 | top |  |
| 14 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 15 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 16 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 17 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 18 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 19 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 20 | Robe of Everlasting Night (18385) | 25.8 |  |  |  | 25.8 | 24.4 | 25.1 | top, guide |  |
| 21 | Deathmist Robe (226906) | 21.7 |  |  | 3.6 | 25.3 | 23.3 | 23.7 | set partner |  |
| 26 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 24.5 |  |  |  | 24.5 | 23.9 | 25.0 | top |  |
| 30 | Felcloth Robe (14106) | 23.8 |  |  |  | 23.8 | 23.2 | 24.3 | guide |  |
| 35 | The Postmaster's Tunic (13388) | 21.2 |  |  | 2.8 | 24.0 | 22.2 | 22.6 | guide |  |
| 36 | Magister's Robes (16688) | 18.6 |  |  | 4.8 | 23.4 | 21.4 | 21.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Robes of the Royal Crown (11924) | 21.4 |  |  |  | 21.4 | 19.9 | 20.6 | guide |  |
| 42 | Necropile Robe (14626) | 16.7 |  |  | 4.7 | 21.4 | 20.0 | 20.5 | guide |  |
| 48 | Devout Robe (16690) | 14.2 |  |  | 4.8 | 18.9 | 17.0 | 17.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Luxurious Smoking Jacket (276394) | 18.8 |  |  |  | 18.8 | 17.5 | 17.7 | guide |  |
| 56 | Dreadmist Robe (16700) | 11.1 |  |  | 4.8 | 15.8 | 14.2 | 14.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Robes of Fiery Devastation (279266) | 10.5 |  |  |  | 10.5 | 9.2 | 8.8 | guide |  |
| 75 | Ironweave Robe (22301) | 8.3 |  |  |  | 8.3 | 7.3 | 7.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 316 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 20.5 |  |  |  | 20.5 | 19.4 | 20.1 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 18.2 |  |  |  | 18.2 | 17.3 | 18.0 | top |  |
| 3 | Moonwake Bands (278210) | 16.1 |  |  |  | 16.1 | 14.8 | 15.3 | top |  |
| 4 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top, guide |  |
| 5 | Master's Bracers of Magic (10248, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 6 | Eternal Bindings of Magic (14330, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 7 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 13.9 |  |  |  | 13.9 | 13.6 | 14.2 | top |  |
| 8 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 13.9 |  |  |  | 13.9 | 13.6 | 14.2 | top |  |
| 9 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 13.9 |  |  |  | 13.9 | 13.6 | 14.2 | top, guide |  |
| 10 | Deathmist Bracers (226907) | 10.4 |  |  | 3.6 | 14.0 | 13.2 | 13.2 | top, guide |  |
| 11 | Black Court Bindings (279047) | 11.8 |  |  |  | 11.8 | 13.6 | 4.3 | top, guide |  |
| 12 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 13 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 14 | Necropile Cuffs (14629) | 8.4 |  |  | 4.7 | 13.1 | 12.3 | 12.3 | top, guide |  |
| 15 | Sublime Wristguards (18497) | 13.1 |  |  |  | 13.1 | 12.1 | 12.4 | top, guide |  |
| 16 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 12.6 |  |  |  | 12.6 | 12.3 | 12.8 | top |  |
| 17 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 12.6 |  |  |  | 12.6 | 12.3 | 12.8 | top |  |
| 18 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 12.6 |  |  |  | 12.6 | 12.3 | 12.8 | top |  |
| 19 | Dreadmist Bracers (16703) | 7.7 |  |  | 4.8 | 12.5 | 11.6 | 11.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Magister's Bindings (16683) | 7.0 |  |  | 4.8 | 11.8 | 10.8 | 10.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Runecloth Cuffs (254123) | 11.7 |  |  |  | 11.7 | 11.0 | 11.1 | guide |  |
| 22 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 11.3 |  |  |  | 11.3 | 11.0 | 11.5 | top |  |
| 23 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 11.3 |  |  |  | 11.3 | 11.0 | 11.5 | top |  |
| 24 | Devout Bracers (16697) | 6.5 |  |  | 4.8 | 11.3 | 10.5 | 10.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Netherpearl Cuffs (254067) | 11.2 |  |  |  | 11.2 | 10.4 | 10.7 | guide |  |
| 26 | Cultist's Cuffs (284104) | 10.3 |  |  |  | 10.3 | 9.8 | 10.3 | guide |  |
| 27 | Manacle Cuffs (11962) | 10.0 |  |  |  | 10.0 | 9.1 | 9.0 | guide |  |
| 30 | Funeral Cuffs (12626) | 8.9 |  |  |  | 8.9 | 8.1 | 8.0 | guide |  |
| 33 | Nethergeld Cuffs (254061) | 8.1 |  |  |  | 8.1 | 7.5 | 7.6 | guide |  |
| 34 | Aristocratic Cuffs (12546) | 7.6 |  |  |  | 7.6 | 6.8 | 6.6 | guide |  |
| 35 | Earthenweave Cuffs (254131) | 7.3 |  |  |  | 7.3 | 6.8 | 7.3 | guide |  |
| 37 | Wyrmthalak's Shackles (13958) | 7.0 |  |  |  | 7.0 | 6.4 | 6.9 | guide |  |
| 39 | Ironweave Bracers (22313) | 6.1 |  |  |  | 6.1 | 6.6 | 1.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 40 | Magiskull Cuffs (13107) | 5.1 |  |  |  | 5.1 | 4.2 | 3.8 | guide |  |
| 41 | Netherflame Cuffs (254065) | 4.3 |  |  |  | 4.3 | 3.7 | 3.7 | guide |  |

## hands (28 of 370 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Gloves (280888) | 24.6 |  |  | 5.6 | 30.2 | 28.7 | 29.5 | top, guide: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Deathmist Wraps (226911) | 21.7 |  |  | 3.6 | 25.3 | 26.2 | 17.0 | top, current |  |
| 3 | Demonheart Gloves (273941) | 23.3 |  |  |  | 23.3 | 21.9 | 22.6 | top |  |
| 4 | Sandworm Skin Gloves (20716) | 22.9 |  |  |  | 22.9 | 22.1 | 22.9 | top |  |
| 5 | Felcloth Gloves (18407) | 21.9 |  |  |  | 21.9 | 21.3 | 22.3 | top, guide |  |
| 6 | Mirewoven Mitts (278413) | 22.0 |  |  |  | 22.0 | 20.5 | 21.2 | top |  |
| 7 | Hands of Power (13253) | 21.7 |  |  |  | 21.7 | 20.5 | 21.2 | top, guide |  |
| 8 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top, guide |  |
| 9 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top |  |
| 10 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 11 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 12 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 17.9 |  |  |  | 17.9 | 17.4 | 18.2 | top |  |
| 13 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 17.9 |  |  |  | 17.9 | 17.4 | 18.2 | top |  |
| 14 | Compound Gloves (287018) | 16.2 |  |  |  | 16.2 | 17.9 | 8.9 | top |  |
| 15 | Earth Warder's Gloves (21318) | 17.4 |  |  |  | 17.4 | 17.0 | 17.7 | top, guide |  |
| 16 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 17.2 |  |  |  | 17.2 | 16.8 | 17.5 | top |  |
| 17 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 17.2 |  |  |  | 17.2 | 16.8 | 17.5 | top |  |
| 18 | Dreadmist Wraps (16705) | 11.6 |  |  | 4.8 | 16.3 | 17.3 | 7.9 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Mana Shaping Handwraps (22256) | 16.7 |  |  |  | 16.7 | 15.5 | 15.9 | top, guide |  |
| 20 | Black Gloves (254101) | 16.4 |  |  |  | 16.4 | 15.2 | 15.7 | top, guide |  |
| 21 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 15.9 |  |  |  | 15.9 | 15.5 | 16.2 | top |  |
| 23 | Magister's Gloves (16684) | 11.1 |  |  | 4.8 | 15.9 | 14.5 | 14.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Gordok's Handwraps (18369) | 15.6 |  |  |  | 15.6 | 14.7 | 15.7 | top |  |
| 29 | Raider Handwraps (272097) | 14.4 |  |  |  | 14.4 | 12.8 | 12.5 | guide |  |
| 32 | Gloves of Shadowy Mist (18306) | 13.8 |  |  |  | 13.8 | 13.3 | 13.5 | guide |  |
| 34 | Devout Gloves (16692) | 8.6 |  |  | 4.8 | 13.4 | 12.2 | 12.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Ironweave Gloves (22304) | 7.1 |  |  |  | 7.1 | 6.3 | 6.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 51 | Inferno Gloves (18408) | 7.0 |  |  |  | 7.0 | 6.4 | 6.3 | guide |  |

## waist (31 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 33.9 |  |  |  | 33.9 | 34.1 | 25.1 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 29.7 |  |  |  | 29.7 | 28.1 | 28.9 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 22.0 |  |  | 3.0 | 25.0 | 24.0 | 24.9 | top, guide |  |
| 4 | Magician's Cord (272393) | 22.2 |  |  |  | 22.2 | 20.6 | 20.7 | top, guide |  |
| 5 | Ban'thok Sash (11662) | 20.0 |  |  |  | 20.0 | 21.1 | 11.9 | top, guide |  |
| 6 | Webwoven Sash (278659) | 20.2 |  |  |  | 20.2 | 21.0 | 12.5 | top, guide |  |
| 7 | Belt of Restorative Gales (278272) | 20.6 |  |  |  | 20.6 | 19.0 | 19.6 | top |  |
| 8 | Deathmist Belt (226905) | 16.7 |  |  | 3.6 | 20.3 | 19.0 | 19.4 | top, guide |  |
| 9 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top, guide |  |
| 10 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 11 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 12 | Dreadmist Belt (16702) | 13.5 |  |  | 4.8 | 18.2 | 17.0 | 17.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 17.9 |  |  |  | 17.9 | 17.4 | 18.2 | top |  |
| 14 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 17.9 |  |  |  | 17.9 | 17.4 | 18.2 | top |  |
| 15 | Magister's Belt (16685) | 13.1 |  |  | 4.8 | 17.8 | 16.5 | 16.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Defiler's Cloth Girdle (20165) | 17.7 |  |  |  | 17.7 | 16.9 | 17.6 | top |  |
| 17 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 17.2 |  |  |  | 17.2 | 16.8 | 17.5 | top |  |
| 18 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 17.2 |  |  |  | 17.2 | 16.8 | 17.5 | top |  |
| 19 | Frostwolf Cloth Belt (19090) | 17.2 |  |  |  | 17.2 | 16.4 | 16.7 | top, guide |  |
| 20 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 15.9 |  |  |  | 15.9 | 15.5 | 16.2 | top |  |
| 21 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 15.9 |  |  |  | 15.9 | 15.5 | 16.2 | top |  |
| 22 | Dustfeather Sash (12589) | 16.0 |  |  |  | 16.0 | 14.8 | 14.9 | top, guide |  |
| 25 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 15.2 |  |  |  | 15.2 | 14.8 | 15.5 | top |  |
| 26 | Black Waistcord (254087) | 15.3 |  |  |  | 15.3 | 14.5 | 14.8 | guide |  |
| 27 | Devout Belt (16696) | 10.0 |  |  | 4.8 | 14.8 | 13.3 | 13.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Thuzadin Sash (18740) | 14.2 |  |  |  | 14.2 | 12.9 | 13.3 | guide |  |
| 29 | Satyrmane Sash (17755) | 14.1 |  |  |  | 14.1 | 13.3 | 13.5 | guide |  |
| 32 | Wisdom of the Timbermaw (19047) | 13.8 |  |  |  | 13.8 | 12.5 | 12.7 | guide |  |
| 33 | Valconian Sash (12083) | 13.5 |  |  |  | 13.5 | 13.1 | 13.7 | guide |  |
| 35 | Oddly Magical Belt (18475) | 12.7 |  |  |  | 12.7 | 12.4 | 12.9 | guide |  |
| 47 | Ironweave Belt (22306) | 7.1 |  |  |  | 7.1 | 6.3 | 6.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (32 of 406 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 41.1 |  |  |  | 41.1 | 39.3 | 40.5 | top, current | yes |
| 2 | Demonheart Leggings (280886) | 32.7 |  |  | 5.6 | 38.3 | 38.7 | 27.9 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Wildweave Pants (278389) | 35.0 |  |  |  | 35.0 | 35.1 | 26.1 | top, guide |  |
| 4 | Demonheart Leggings (273940) | 30.8 |  |  |  | 30.8 | 31.1 | 21.2 | top |  |
| 5 | Moonscribe Trousers (278520) | 30.8 |  |  |  | 30.8 | 28.3 | 28.7 | top |  |
| 6 | Deathmist Leggings (226910) | 24.7 |  |  | 3.6 | 28.4 | 29.0 | 19.7 | top, guide |  |
| 7 | Outrider's Silk Leggings (22747) | 28.8 |  |  |  | 28.8 | 27.0 | 27.6 | top, guide |  |
| 8 | Dreadspun Legwraps (278934) | 27.7 |  |  |  | 27.7 | 26.2 | 27.8 | top |  |
| 9 | Skyshroud Leggings (13170) | 27.4 |  |  |  | 27.4 | 26.1 | 26.9 | top, guide |  |
| 10 | Leggings of Torment (22342) | 27.3 |  |  |  | 27.3 | 25.9 | 26.5 | top, guide |  |
| 11 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top, guide |  |
| 12 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 13 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 26.5 |  |  |  | 26.5 | 25.8 | 27.0 | top |  |
| 14 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 25.8 |  |  |  | 25.8 | 25.2 | 26.3 | top |  |
| 15 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 24.5 |  |  |  | 24.5 | 23.9 | 25.0 | top |  |
| 16 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 24.5 |  |  |  | 24.5 | 23.9 | 25.0 | top |  |
| 17 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 23.8 |  |  |  | 23.8 | 23.2 | 24.3 | top |  |
| 18 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 23.8 |  |  |  | 23.8 | 23.2 | 24.3 | top |  |
| 19 | Magister's Leggings (16687) | 18.9 |  |  | 4.8 | 23.6 | 23.7 | 15.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 22.5 |  |  |  | 22.5 | 21.9 | 22.9 | top |  |
| 21 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 22.5 |  |  |  | 22.5 | 21.9 | 22.9 | top |  |
| 22 | Ghostweave Pants (14144) | 22.6 |  |  |  | 22.6 | 21.4 | 22.6 | top, guide |  |
| 23 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 21.9 |  |  |  | 21.9 | 21.3 | 22.3 | top |  |
| 25 | Spiritshroud Leggings (12965) | 21.4 |  |  |  | 21.4 | 19.7 | 20.2 | guide |  |
| 26 | Spellshock Leggings (9484) | 21.2 |  |  |  | 21.2 | 20.2 | 20.8 | guide |  |
| 28 | Felcloth Pants (14107) | 20.8 |  |  |  | 20.8 | 19.7 | 20.2 | guide |  |
| 29 | Dreadmist Leggings (16699) | 15.8 |  |  | 4.8 | 20.5 | 18.8 | 19.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | The Postmaster's Trousers (13389) | 17.8 |  |  | 2.8 | 20.5 | 18.7 | 19.0 | guide |  |
| 33 | Threadbare Trousers (18346) | 18.2 |  |  |  | 18.2 | 17.8 | 18.5 | guide |  |
| 36 | Devout Skirt (16694) | 13.1 |  |  | 4.8 | 17.8 | 16.1 | 16.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Necropile Leggings (14632) | 12.9 |  |  | 4.7 | 17.6 | 16.1 | 16.2 | guide |  |
| 49 | Ironweave Pants (22303) | 12.0 |  |  |  | 12.0 | 13.0 | 3.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (33 of 366 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 33.3 |  |  |  | 33.3 | 34.4 | 24.4 | top, current | yes |
| 2 | Demonheart Boots (280889) | 19.0 |  |  | 5.6 | 24.6 | 23.4 | 23.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top |  |
| 4 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top, guide |  |
| 5 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 19.9 |  |  |  | 19.9 | 19.4 | 20.2 | top |  |
| 6 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 7 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 8 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 19.2 |  |  |  | 19.2 | 18.7 | 19.6 | top |  |
| 9 | Omnicast Boots (11822) | 19.4 |  |  |  | 19.4 | 18.4 | 18.8 | top, guide |  |
| 10 | Dragonrider Boots (18102) | 19.0 |  |  |  | 19.0 | 17.8 | 18.1 | top, guide |  |
| 11 | Necropile Boots (14631) | 14.2 |  |  | 4.7 | 18.9 | 17.8 | 18.2 | top, guide |  |
| 12 | Venomspew Footpads (275606) | 18.2 |  |  |  | 18.2 | 17.5 | 18.4 | top, guide |  |
| 13 | Deathmist Sandals (226908) | 14.7 |  |  | 3.6 | 18.3 | 17.0 | 17.2 | top, guide |  |
| 14 | Demonheart Boots (273943) | 17.9 |  |  |  | 17.9 | 16.8 | 17.1 | top |  |
| 15 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 17.2 |  |  |  | 17.2 | 16.8 | 17.5 | top |  |
| 16 | Magister's Boots (16682) | 12.7 |  |  | 4.8 | 17.4 | 16.1 | 16.3 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Kayser's Boots of Precision (22231) | 16.0 |  |  |  | 16.0 | 16.9 | 7.3 | top, guide |  |
| 18 | Footwraps of the Fallen Watch (278254) | 16.4 |  |  |  | 16.4 | 15.6 | 16.5 | top |  |
| 19 | Footwraps of Serenity (278455) | 16.3 |  |  |  | 16.3 | 15.2 | 16.3 | top |  |
| 20 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 15.9 |  |  |  | 15.9 | 15.5 | 16.2 | top |  |
| 21 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 15.9 |  |  |  | 15.9 | 15.5 | 16.2 | top |  |
| 22 | Black Sandals (254113) | 15.9 |  |  |  | 15.9 | 15.1 | 15.5 | top, guide |  |
| 26 | Dreadmist Sandals (16704) | 10.2 |  |  | 4.8 | 15.0 | 14.1 | 14.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | The Postmaster's Treads (13391) | 12.2 |  |  | 2.8 | 15.0 | 13.8 | 13.9 | guide |  |
| 28 | Defiler's Cloth Boots (20159) | 11.9 |  |  | 3.0 | 14.9 | 14.2 | 14.5 | guide |  |
| 30 | Maleki's Footwraps (18735) | 14.5 |  |  |  | 14.5 | 13.7 | 13.9 | guide |  |
| 32 | Ghostweave Boots (254129) | 14.0 |  |  |  | 14.0 | 13.2 | 14.0 | guide |  |
| 33 | Devout Sandals (16691) | 7.8 |  |  | 4.8 | 12.6 | 11.4 | 11.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Ogreseer Tower Boots (13282) | 12.3 |  |  |  | 12.3 | 11.0 | 11.2 | guide |  |
| 35 | Ironweave Boots (22311) | 10.8 |  |  |  | 10.8 | 12.1 | 2.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 50 | Stormcloth Boots (10039) | 6.3 |  |  |  | 6.3 | 6.2 | 6.4 | guide: set not in the sim |  |
| 54 | Fiery Sandals (254111) | 5.3 |  |  |  | 5.3 | 4.8 | 4.6 | guide |  |
| 56 | Fire Striders (13369) | 4.3 |  |  |  | 4.3 | 4.0 | 4.2 | guide |  |

## finger (31 of 629 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 22.5 |  |  |  | 22.5 | 21.8 | 22.9 | top, current |  |
| 2 | Band of the Bound Wyrm (278395) | 20.1 |  |  |  | 20.1 | 22.1 | 11.3 | top, current | yes |
| 3 | Watcher's Signet of Brilliance (275977) | 21.0 |  |  |  | 21.0 | 20.3 | 21.3 | top, guide |  |
| 4 | Channeler's Ring (272406) | 18.8 |  |  |  | 18.8 | 19.8 | 10.4 | top, guide |  |
| 5 | Rune Band of Wizardry (22339) | 17.8 |  |  |  | 17.8 | 19.4 | 10.5 | top, guide |  |
| 6 | Eye of Orgrimmar (12545) | 18.9 |  |  |  | 18.9 | 18.1 | 18.7 | top, guide | yes |
| 7 | Don Mauricio's Band of Domination (22433) | 17.8 |  |  |  | 17.8 | 17.2 | 18.1 | top, guide |  |
| 8 | Don Julio's Band (19325) | 16.6 |  |  |  | 16.6 | 18.0 | 9.3 | top, guide |  |
| 9 | Dragonslayer's Signet (18403) | 17.9 |  |  |  | 17.9 | 16.8 | 17.4 | top |  |
| 10 | Tracker's Signet of Brilliance (275973) | 17.0 |  |  |  | 17.0 | 16.4 | 17.3 | top, guide |  |
| 11 | Maiden's Circle (13001) | 16.9 |  |  |  | 16.9 | 16.0 | 16.6 | top, guide |  |
| 12 | Jereman's Bauble (275738) | 15.9 |  |  |  | 15.9 | 14.8 | 15.1 | top, guide |  |
| 13 | Band of the Damned (276073) | 15.8 |  |  |  | 15.8 | 14.7 | 15.0 | top, guide |  |
| 14 | Don Rodrigo's Band (21563) | 15.4 |  |  |  | 15.4 | 14.8 | 15.7 | top, guide |  |
| 15 | Initiate's Signet of Brilliance (275969) | 15.4 |  |  |  | 15.4 | 14.9 | 15.7 | top, guide |  |
| 16 | Ring of Violet Diamonds (278921) | 15.1 |  |  |  | 15.1 | 14.7 | 15.3 | top |  |
| 17 | The Postmaster's Seal (13392) | 12.4 |  |  | 2.8 | 15.2 | 14.3 | 14.9 | top, guide |  |
| 18 | Gloomrunner's Ring (278426) | 11.2 |  |  |  | 11.2 | 14.1 | 0.0 | top, guide |  |
| 19 | Ring of Feral Hunger (279512) | 13.3 |  |  |  | 13.3 | 12.5 | 12.7 | top |  |
| 20 | Ring of Demonic Guile (18314) | 11.7 |  |  |  | 11.7 | 12.8 | 2.9 | top, guide |  |
| 21 | Votive Ring (278519) | 12.8 |  |  |  | 12.8 | 11.7 | 12.0 | top |  |
| 22 | Blood of the Martyr (17045) | 12.5 |  |  |  | 12.5 | 11.7 | 11.9 | top, guide |  |
| 23 | Deep Rooted Ring (19109) | 12.5 |  |  |  | 12.5 | 11.7 | 11.9 | top |  |
| 24 | Advisor's Ring (19518) | 12.3 |  |  |  | 12.3 | 11.8 | 12.0 | top, guide |  |
| 25 | Amalgam's Band (22326) | 11.8 |  |  |  | 11.8 | 10.9 | 11.1 | top |  |
| 36 | Runed Ring of Intellect (862, suffix 214) | 9.7 |  |  |  | 9.7 | 8.8 | 8.8 | guide |  |
| 51 | Blessed Band of Light (272407) | 8.7 |  |  |  | 8.7 | 8.3 | 8.7 | guide |  |
| 76 | Flaming Band of Intellect (12926, suffix 176) | 6.1 |  |  |  | 6.1 | 5.5 | 5.4 | guide |  |
| 82 | Signet of the Soulless Rider (284102) | 4.6 |  |  |  | 4.6 | 5.3 | 0.7 | unvalued: set not in the sim |  |
| 118 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (60 of 115 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 9.1 | 9.0 |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 2 | Weakness Analyzer (272438) | 14.3 | 2.8 |  |  | 17.0 | 16.7 | 17.3 | top, current | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | top, current | yes |
| 4 | Eye of the Beast (13968) | 9.1 | 6.4 |  |  | 15.5 | 15.1 | 15.7 | top, guide |  |
| 5 | Royal Seal of Eldre'Thalas (18467) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top, guide |  |
| 6 | Briarwood Reed (12930) | 11.9 |  |  |  | 11.9 | 11.6 | 12.1 | top, guide |  |
| 7 | Second Wind (11819) | 4.0 | 7.5 |  |  | 11.5 | 11.4 | 11.6 | top, guide |  |
| 8 | Prism of Duality (278304) | 9.0 |  |  |  | 9.0 | 11.2 | 0.0 | top, guide |  |
| 9 | Jewel of the Guard Captain (270225) | 10.9 |  |  |  | 10.9 | 10.5 | 11.1 | top |  |
| 10 | Bolt's Charged Eyeball (280032) | 0.0 | 10.7 |  |  | 10.7 | 10.7 | 10.7 | top |  |
| 11 | Smolderweb's Eye (13213) | 7.5 |  |  |  | 7.5 | 9.4 | 0.0 | top, guide |  |
| 12 | Zarla's Snack Pouch (276744) | 8.7 |  |  |  | 8.7 | 8.5 | 8.9 | top |  |
| 13 | Burst of Knowledge (11832) | 2.4 | 5.6 |  |  | 8.0 | 7.7 | 7.0 | top |  |
| 14 | Everlook Delivery Bot (274760) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top, guide |  |
| 15 | Draconic Infused Emblem (22268) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top, guide |  |
| 16 | Rune of the Guard Captain (19120) | 5.2 |  |  |  | 5.2 | 6.6 | 0.0 | top, guide |  |
| 17 | Barov Peasant Caller (14022) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 18 | Serenity Field (272439) | 5.5 |  |  |  | 5.5 | 5.4 | 5.6 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 20 | Uther's Strength (11302) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 21 | Cannonball Runner (13382) | 3.7 |  |  |  | 3.7 | 4.7 | 0.0 | top, unvalued: unmodelled use |  |
| 22 | Pimgib's Collar (18354) | 4.5 |  |  |  | 4.5 | 4.1 | 3.4 | top, guide |  |
| 23 | Everlook Pathcarver (274759) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | top |  |
| 25 | Linken's Boomerang (11905) | 0.0 | 2.2 |  |  | 2.2 | 2.2 | 2.2 | top |  |
| 33 | Ankh of Life (1713) | 1.2 |  |  |  | 1.2 | 0.8 | 1.0 | unvalued: unmodelled use |  |
| 37 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 100 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 109 | Seed of Eternity (278208) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (40 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 92.4 |  |  |  | 92.4 | 89.1 | 92.8 | top, top two-hand, guide |  |
| 2 | Eventide Blade (278221) | 83.6 |  |  |  | 83.6 | 81.3 | 85.0 | top, top one-hand, guide |  |
| 3 | Soulrip Staff (278229) | 82.0 |  |  |  | 82.0 | 78.4 | 81.7 | top, top two-hand |  |
| 4 | Dream's Divide (279513) | 81.7 |  |  |  | 81.7 | 81.4 | 74.9 | top, top one-hand, current | yes |
| 5 | Mindfang (20214) | 78.8 |  |  |  | 78.8 | 76.7 | 80.2 | top, top one-hand, guide |  |
| 6 | Headmaster's Charge (13937) | 73.3 | 3.0 |  |  | 76.3 | 73.9 | 77.1 | top, top two-hand, guide |  |
| 7 | Rod of the Ogre Magi (18534) | 73.2 |  |  |  | 73.2 | 70.0 | 72.7 | top, top two-hand, guide |  |
| 8 | Nanaya's Control Spire (280023) | 72.4 |  |  |  | 72.4 | 69.4 | 71.2 | top, top two-hand |  |
| 9 | Stoneflower Staff (18353) | 71.7 |  |  |  | 71.7 | 68.7 | 71.0 | top, top two-hand, guide |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 70.8 |  |  |  | 70.8 | 70.2 | 62.7 | top, top two-hand, guide |  |
| 11 | Staff of Sorrow (280082) | 70.1 |  |  |  | 70.1 | 70.1 | 58.3 | top, top two-hand, guide |  |
| 12 | Whiteout Staff (19101) | 66.1 |  |  |  | 66.1 | 63.3 | 65.2 | top, top two-hand, guide |  |
| 13 | Witchblade (13964) | 64.5 |  |  |  | 64.5 | 62.5 | 65.0 | top, top one-hand, guide |  |
| 14 | Trindlehaven Staff (13161) | 64.7 |  |  |  | 64.7 | 61.8 | 63.0 | top, top two-hand, guide |  |
| 15 | Grove Subjugator's Blade (287034) | 62.0 |  |  |  | 62.0 | 60.6 | 63.2 | top, top one-hand, guide |  |
| 16 | Darkspear Insurgent's Spellblade (272083) | 60.8 |  |  |  | 60.8 | 58.7 | 60.9 | top, top one-hand, guide |  |
| 17 | Dancing Sliver (15854) | 60.3 |  |  |  | 60.3 | 57.4 | 59.9 | top |  |
| 18 | Kindling Stave (11750) | 60.2 |  |  |  | 60.2 | 58.0 | 60.3 | top, top two-hand |  |
| 19 | Blade of the New Moon (18372) | 58.3 |  |  |  | 58.3 | 56.8 | 59.4 | top, top one-hand, guide |  |
| 20 | Wisepaw Totem (274420) | 59.2 |  |  |  | 59.2 | 56.7 | 58.3 | top |  |
| 21 | Mind Carver (18396) | 57.1 |  |  |  | 57.1 | 55.7 | 58.0 | top one-hand, guide |  |
| 22 | Blade of Necromancy (22332) | 57.1 |  |  |  | 57.1 | 55.7 | 58.0 | top one-hand |  |
| 23 | Inventor's Focal Sword (17719) | 56.6 |  |  |  | 56.6 | 55.1 | 57.6 | top one-hand, guide |  |
| 25 | Blade of Eternal Darkness (17780) | 49.1 | 6.9 |  |  | 56.0 | 54.8 | 56.9 | guide |  |
| 26 | Spire of the Stoneshaper (12532) | 55.8 |  |  |  | 55.8 | 53.6 | 55.4 | unvalued: unmodelled use |  |
| 28 | Arbiter's Blade (11784) | 54.3 |  |  |  | 54.3 | 54.2 | 49.5 | guide |  |
| 36 | Solstice Staff of Magic (15278, suffix 990713) | 49.0 |  |  |  | 49.0 | 46.6 | 47.7 | guide |  |
| 37 | Holy War Sword of Magic (15221, suffix 990634) | 48.7 |  |  |  | 48.7 | 47.0 | 48.6 | guide |  |
| 70 | Elemental Mage Staff (944) | 30.9 |  |  |  | 30.9 | 28.9 | 29.3 | guide |  |
| 84 | Ironwood Blade (279259) | 7.5 |  |  |  | 7.5 | 9.4 | 0.0 | guide |  |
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
| 1 | Therazane's Touch (19315) | 23.0 |  |  |  | 23.0 | 22.4 | 23.4 | top, current | yes |
| 2 | Tome of Shadow Force (19309) | 20.5 |  |  |  | 20.5 | 20.0 | 20.9 | top, guide |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 20.7 |  |  |  | 20.7 | 19.3 | 19.8 | top, unvalued: unmodelled use |  |
| 4 | Obsidian Bauble (18316) | 19.1 |  |  |  | 19.1 | 18.1 | 18.7 | top, guide |  |
| 5 | Spirit of Aquementas (11904) | 16.6 |  |  |  | 16.6 | 16.2 | 16.9 | top, guide |  |
| 6 | Tome of the Lost (22253) | 16.4 |  |  |  | 16.4 | 15.6 | 16.1 | top, guide |  |
| 7 | Book of the Dead (13353) | 16.1 |  |  |  | 16.1 | 14.7 | 15.0 | top, guide: unmodelled use |  |
| 8 | Scepter of Interminable Focus (22329) | 16.0 |  |  |  | 16.0 | 15.8 | 11.7 | top, guide |  |
| 9 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 15.2 |  |  |  | 15.2 | 14.8 | 15.5 | top, guide |  |
| 10 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 15.2 |  |  |  | 15.2 | 14.8 | 15.5 | top |  |
| 11 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 15.2 |  |  |  | 15.2 | 14.8 | 15.5 | top |  |
| 12 | Elegant Scepter of Magic (15940, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 13 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 14 | Astral Orb of Magic (15987, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 15 | Resplendent Orb of Magic (15988, suffix 990410) | 14.3 |  |  |  | 14.3 | 13.9 | 14.5 | top |  |
| 16 | Drakestone of Shadow Wrath (10796, suffix 1851) | 13.9 |  |  |  | 13.9 | 13.6 | 14.2 | top |  |
| 17 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 13.9 |  |  |  | 13.9 | 13.6 | 14.2 | top |  |
| 18 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 13.9 |  |  |  | 13.9 | 13.6 | 14.2 | top |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 13.2 |  |  |  | 13.2 | 12.9 | 13.5 | top |  |
| 24 | Despair's End (278405) | 12.6 |  |  |  | 12.6 | 11.7 | 11.8 | guide |  |
| 25 | Globe of D'sak (13261) | 12.5 |  |  |  | 12.5 | 11.7 | 11.9 | guide |  |
| 29 | Lei of the Lifegiver (19312) | 11.0 |  |  |  | 11.0 | 10.6 | 10.5 | guide |  |
| 38 | Tome of Sacrifice (18602) | 8.6 |  |  |  | 8.6 | 8.4 | 8.8 | guide |  |
| 48 | Tome of Fiery Arcana (19311) | 4.8 |  |  |  | 4.8 | 4.7 | 4.9 | guide |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 3.1 |  |  |  | 3.1 | 2.3 | 2.4 | guide: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.4 |  |  |  | 12.4 | 11.8 | 12.0 | top, current | yes |
| 2 | Sorrow's Reflection (278667) | 10.1 |  |  |  | 10.1 | 9.7 | 10.3 | top |  |
| 3 | Bonecreeper Stylus (13938) | 10.2 |  |  |  | 10.2 | 9.7 | 10.0 | top, guide |  |
| 4 | Skul's Ghastly Touch (13396) | 9.3 |  |  |  | 9.3 | 9.0 | 9.4 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 9.2 |  |  |  | 9.2 | 8.7 | 8.8 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 8.7 |  |  |  | 8.7 | 8.5 | 8.9 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.7 |  |  |  | 8.7 | 8.5 | 8.9 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.6 |  |  |  | 7.6 | 7.4 | 7.7 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.3 |  |  |  | 7.3 | 7.1 | 7.4 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.3 |  |  |  | 7.3 | 7.1 | 7.4 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.1 |  |  |  | 7.1 | 7.0 | 7.3 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.1 |  |  |  | 7.1 | 7.0 | 7.3 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.6 |  |  |  | 6.6 | 6.5 | 6.7 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.6 |  |  |  | 6.6 | 6.5 | 6.7 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.3 |  |  |  | 6.3 | 6.2 | 6.4 | top, guide |  |
| 16 | Torch of Light (279246) | 5.8 |  |  |  | 5.8 | 5.4 | 5.7 | top, guide |  |
| 17 | Tidesong Wand (276735) | 5.7 |  |  |  | 5.7 | 5.3 | 5.5 | top, guide |  |
| 18 | Wand of Pale Light (278305) | 5.5 |  |  |  | 5.5 | 5.4 | 5.6 | top |  |
| 19 | Sparklance Wand (280031) | 4.9 |  |  |  | 4.9 | 4.6 | 5.0 | top |  |
| 20 | Wand of Eternal Light (22254) | 4.8 |  |  |  | 4.8 | 4.3 | 4.1 | top, guide |  |
| 21 | Satyr's Touch (287036) | 3.7 |  |  |  | 3.7 | 4.7 | 0.0 | top, guide |  |
| 22 | Noxious Shooter (17745) | 4.0 |  |  |  | 4.0 | 3.9 | 4.0 | guide |  |
| 24 | Pyric Caduceus (11748) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | guide |  |

