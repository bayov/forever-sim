# Shortlist: shadow

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a2f2b1ad13a6a23b39bd`, in 1m23s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 7.5% (below 16% spell hit).

Final set: spell hit 10.2% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 7.9992, Hit 6.0460, SpellPenetration 1.4936, SpellPower 0.5621, ShadowPower 0.5621, SpellDamage 0.5621
- below 16% spell hit: Crit 8.1709, SpellPenetration 1.5608, SpellPower 0.5789, ShadowPower 0.5789, SpellDamage 0.5789, Intellect 0.1556
- above 16% spell hit: Crit 8.1460, SpellPenetration 1.5616, SpellPower 0.5789, ShadowPower 0.5789, SpellDamage 0.5789, Intellect 0.1541

## head (35 of 383 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of Conviction (280924) | 25.6 |  |  | 3.6 | 29.2 | 22.7 | 22.5 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 2 | Virtuous Cowl (226957) | 25.8 |  |  | 2.2 | 27.9 | 28.7 | 28.7 | top, guide |  |
| 3 | Shawl of the Seventh Vision (279484) | 27.7 |  |  |  | 27.7 | 22.5 | 22.4 | top, current | yes |
| 4 | Crown of the Hollow Queen (278615) | 24.2 |  |  |  | 24.2 | 25.1 | 25.1 | top |  |
| 5 | Spellweaver's Turban (22267) | 24.6 |  |  |  | 24.6 | 19.3 | 19.2 | top, guide |  |
| 6 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 23.0 |  |  |  | 23.0 | 23.7 | 23.7 | top |  |
| 7 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 8 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top, guide |  |
| 9 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 10 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 11 | Tempestwing Circlet (278280) | 21.7 |  |  |  | 21.7 | 22.3 | 22.3 | top |  |
| 12 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 13 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 14 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 20.2 |  |  |  | 20.2 | 20.8 | 20.8 | top |  |
| 15 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 20.2 |  |  |  | 20.2 | 20.8 | 20.8 | top |  |
| 16 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 20.2 |  |  |  | 20.2 | 20.8 | 20.8 | top |  |
| 17 | Cap of the Scarlet Savant (12752) | 19.6 |  |  |  | 19.6 | 20.2 | 20.1 | top |  |
| 18 | Virtuous Crown (226947) | 17.2 |  |  | 2.2 | 19.4 | 20.0 | 19.9 | top |  |
| 19 | Hood of Twisted Renewal (278247) | 19.1 |  |  |  | 19.1 | 19.7 | 19.6 | top |  |
| 20 | Crimson Felt Hat (18727) | 18.6 |  |  |  | 18.6 | 19.2 | 19.2 | top, guide |  |
| 22 | Felcloth Hood (14111) | 18.3 |  |  |  | 18.3 | 18.9 | 18.9 | guide |  |
| 23 | Brewmancer Nightcap (276877) | 17.9 |  |  |  | 17.9 | 18.4 | 18.4 | guide |  |
| 28 | Dreadmist Mask (16698) | 11.8 |  |  | 3.4 | 15.1 | 15.6 | 15.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Cowl of Dark Ambition (280072) | 14.8 |  |  |  | 14.8 | 15.3 | 15.3 | guide |  |
| 30 | Magister's Crown (16686) | 10.9 |  |  | 3.4 | 14.3 | 14.7 | 14.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | The Postmaster's Band (13390) | 12.5 |  |  | 1.7 | 14.2 | 14.6 | 14.6 | set partner |  |
| 36 | Halo of Conviction (280918) | 11.0 |  |  | 1.3 | 12.2 | 12.7 | 12.7 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 40 | Devout Crown (16693) | 7.9 |  |  | 3.4 | 11.3 | 11.7 | 11.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Sylvan Crown (22757) | 10.4 |  |  |  | 10.4 | 10.8 | 10.8 | guide |  |
| 44 | Mooncloth Circlet (14140) | 10.0 |  |  |  | 10.0 | 10.3 | 10.4 | guide |  |
| 47 | Ironweave Cowl (22302) | 9.2 |  |  |  | 9.2 | 9.5 | 9.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 52 | Crown of Caer Darrow (13986) | 5.3 |  |  |  | 5.3 | 5.6 | 5.6 | guide |  |
| 55 | Halo of Transcendence (16921) | 4.6 |  |  |  | 4.6 | 4.9 | 4.8 | unvalued: Vestments of Transcendence: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (26 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shockseed Amulet (278546) | 14.4 |  |  |  | 14.4 | 14.8 | 14.8 | top |  |
| 2 | Onyxia Tooth Pendant (18404) | 14.3 |  |  |  | 14.3 | 8.6 | 8.4 | top, current | yes |
| 3 | Orb of the Darkmoon (19426) | 12.7 |  |  |  | 12.7 | 13.1 | 13.2 | top, guide |  |
| 4 | Dark Advisor's Pendant (18691) | 12.7 |  |  |  | 12.7 | 13.1 | 13.1 | top, guide |  |
| 5 | Whisperchain Amulet (278453) | 12.3 |  |  |  | 12.3 | 12.6 | 12.6 | top |  |
| 6 | Nacreous Shell Necklace (22403) | 12.5 |  |  |  | 12.5 | 6.8 | 6.7 | top, guide |  |
| 7 | Emberfury Talisman (12929) | 11.6 |  |  |  | 11.6 | 11.9 | 11.9 | top |  |
| 8 | Tempest Talisman (18317) | 10.0 |  |  |  | 10.0 | 10.3 | 10.3 | top |  |
| 9 | Anastari Heirloom (18728) | 9.6 |  |  |  | 9.6 | 10.0 | 10.0 | top |  |
| 10 | Lady Maye's Pendant (14558) | 9.3 |  |  |  | 9.3 | 9.7 | 9.7 | top, guide |  |
| 11 | Beads of Ogre Mojo (22149) | 9.3 |  |  |  | 9.3 | 9.6 | 9.6 | top |  |
| 12 | Star of Mystaria (12103) | 9.1 |  |  |  | 9.1 | 1.5 | 1.4 | top, guide |  |
| 13 | Conqueror's Pendant (270126) | 8.6 |  |  |  | 8.6 | 8.9 | 8.9 | top |  |
| 14 | Archlight Talisman (15856) | 8.5 |  |  |  | 8.5 | 8.8 | 8.8 | top |  |
| 15 | Eskhandar's Collar (18205) | 8.4 |  |  |  | 8.4 | 8.6 | 8.6 | top |  |
| 16 | Riptide Pendant (278933) | 8.3 |  |  |  | 8.3 | 8.5 | 8.5 | top |  |
| 17 | Demon Worshipper's Necklace (287035) | 8.1 |  |  |  | 8.1 | 8.4 | 8.4 | top |  |
| 18 | Illegible Dogtags (274384) | 8.1 |  |  |  | 8.1 | 8.3 | 8.3 | top |  |
| 19 | Museum Keeper's Chain (281636) | 8.0 |  |  |  | 8.0 | 8.3 | 8.3 | top |  |
| 20 | Seed of Unreason (278271) | 8.0 |  |  |  | 8.0 | 8.2 | 8.2 | top |  |
| 21 | Horn of Ve'han (275736) | 8.2 |  |  |  | 8.2 | 0.5 | 0.4 | top |  |
| 22 | Mark of Fordring (15411) | 8.0 |  |  |  | 8.0 | 8.2 | 8.1 | top |  |
| 23 | Frost's Whisper Pendant (281281) | 6.7 |  |  |  | 6.7 | 6.9 | 6.9 | top |  |
| 78 | Lei of Lilies (1315) | 0.3 |  |  |  | 0.3 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 82 | Drakefire Amulet (16309) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | guide |  |
| 87 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (30 of 353 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 25.4 |  |  |  | 25.4 | 26.1 | 26.1 | top, current | yes |
| 2 | Virtuous Epaulets (226955) | 18.9 |  |  | 2.2 | 21.0 | 15.5 | 15.4 | top, guide |  |
| 3 | Mantle of Conviction (280923) | 17.1 |  |  | 3.6 | 20.7 | 15.1 | 15.0 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 4 | Dreamless Sky Epaulets (278441) | 20.4 |  |  |  | 20.4 | 14.9 | 14.8 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 19.5 |  |  |  | 19.5 | 20.0 | 20.0 | top, guide |  |
| 6 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top |  |
| 7 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top, guide |  |
| 8 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top |  |
| 9 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top |  |
| 10 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 11 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 12 | Spritewing Mantle (278263) | 15.4 |  |  |  | 15.4 | 15.8 | 15.8 | top |  |
| 13 | Mantle of Conviction (273922) | 15.7 |  |  |  | 15.7 | 10.8 | 10.6 | top |  |
| 14 | Felcloth Shoulders (14112) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top, guide |  |
| 15 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top |  |
| 16 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top |  |
| 17 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top |  |
| 18 | Shroud of the Nathrezim (18720) | 14.3 |  |  |  | 14.3 | 14.7 | 14.7 | top, guide |  |
| 19 | Argent Shoulders (19059) | 14.1 |  |  |  | 14.1 | 14.5 | 14.5 | top, guide |  |
| 20 | Burial Shawl (18681) | 13.7 |  |  |  | 13.7 | 14.2 | 14.2 | top, guide |  |
| 21 | Arachnidian Pauldrons of Shadow Wrath (14296, suffix 1853) | 13.5 |  |  |  | 13.5 | 13.9 | 13.9 | top |  |
| 24 | Defiler's Epaulets (20176) | 9.9 |  |  | 2.7 | 12.5 | 12.9 | 12.9 | set partner |  |
| 25 | Dreadmist Mantle (16701) | 8.9 |  |  | 3.4 | 12.2 | 12.5 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Magister's Mantle (16689) | 7.9 |  |  | 3.4 | 11.3 | 11.6 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Necropile Mantle (14633) | 7.2 |  |  | 3.3 | 10.5 | 10.8 | 10.8 | set partner |  |
| 32 | Pauldrons of Conviction (280917) | 9.0 |  |  | 1.3 | 10.3 | 10.7 | 10.7 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 38 | Devout Mantle (16695) | 5.5 |  |  | 3.4 | 8.9 | 9.1 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Virtuous Mantle (226951) | 6.3 |  |  | 2.2 | 8.4 | 8.7 | 8.7 | guide |  |
| 45 | Ironweave Mantle (22305) | 7.2 |  |  |  | 7.2 | 7.5 | 7.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 61 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (29 of 935 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 18.6 |  |  |  | 18.6 | 12.5 | 12.3 | top, current | yes |
| 2 | Fel Cape (279269) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top, guide |  |
| 3 | Decayer's Drape (278270) | 16.8 |  |  |  | 16.8 | 11.3 | 11.2 | top |  |
| 4 | Arcanoweave Cloak (272411) | 16.2 |  |  |  | 16.2 | 10.6 | 10.5 | top, guide |  |
| 5 | Sapphiron Drape (17078) | 14.9 |  |  |  | 14.9 | 15.4 | 15.3 | top |  |
| 6 | Eskhandar's Pelt (18204) | 14.5 |  |  |  | 14.5 | 8.8 | 8.7 | top |  |
| 7 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top, guide |  |
| 8 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 9 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top, guide |  |
| 10 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 11 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 12 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 13 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 14 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 15 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 16 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 17 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 18 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 19 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 20 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 26 | Bonecaster's Cape of Shadow Wrath (14300, suffix 1849) | 10.7 |  |  |  | 10.7 | 11.0 | 11.0 | top |  |
| 27 | Celestial Cape of Shadow Wrath (14313, suffix 1849) | 10.7 |  |  |  | 10.7 | 11.0 | 11.0 | top |  |
| 31 | Hide of the Wild (18510) | 9.6 |  |  |  | 9.6 | 9.9 | 9.9 | guide |  |
| 37 | Heliotrope Cloak (18496) | 9.5 |  |  |  | 9.5 | 9.7 | 9.7 | guide |  |
| 38 | Spritecaster Cape (11623) | 8.9 |  |  |  | 8.9 | 9.2 | 9.2 | guide |  |
| 40 | Shroud of the Exile (15421) | 8.5 |  |  |  | 8.5 | 8.8 | 8.8 | guide |  |
| 41 | Amplifying Cloak (18350) | 8.4 |  |  |  | 8.4 | 8.7 | 8.7 | guide |  |
| 43 | Chromatic Cloak (18509) | 8.3 |  |  |  | 8.3 | 8.5 | 8.5 | guide |  |
| 95 | Horseman's Unyielding Shroud (284100) | 0.4 |  |  |  | 0.4 | 0.4 | 0.5 | unvalued: set not in the sim |  |

## chest (33 of 836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Garb of Conviction (280919) | 26.2 |  |  | 3.6 | 29.8 | 20.3 | 20.1 | top, guide: Raiments of Conviction: 3 piece bonus not modelled | yes |
| 2 | Robe of Winter Night (14136) | 24.3 |  |  |  | 24.3 | 25.0 | 25.0 | top, current |  |
| 3 | Alanna's Embrace (13314) | 24.0 |  |  |  | 24.0 | 24.9 | 24.9 | top, guide |  |
| 4 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 23.0 |  |  |  | 23.0 | 23.7 | 23.7 | top |  |
| 5 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 23.0 |  |  |  | 23.0 | 23.7 | 23.7 | top |  |
| 6 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 23.0 |  |  |  | 23.0 | 23.7 | 23.7 | top, guide |  |
| 7 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 23.0 |  |  |  | 23.0 | 23.7 | 23.7 | top |  |
| 8 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 23.0 |  |  |  | 23.0 | 23.7 | 23.7 | top |  |
| 9 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 23.0 |  |  |  | 23.0 | 23.7 | 23.7 | top |  |
| 10 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 11 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 12 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 13 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 14 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 15 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 16 | Robes of Dark Summons (280057) | 23.1 |  |  |  | 23.1 | 12.9 | 12.7 | top, guide |  |
| 17 | Vest of Unshackled Beasts (278541) | 22.0 |  |  |  | 22.0 | 22.9 | 22.9 | top |  |
| 18 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 19 | Councillor's Tunic of Shadow Wrath (10104, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 21 | Mystical Armor of Shadow Wrath (10181, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 22 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 23 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 24 | Felcloth Robe (14106) | 20.5 |  |  |  | 20.5 | 21.1 | 21.1 | guide |  |
| 32 | Robes of Conviction (280912) | 17.6 |  |  | 1.3 | 18.9 | 19.5 | 19.4 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 37 | Robe of Everlasting Night (18385) | 17.5 |  |  |  | 17.5 | 18.0 | 18.0 | guide |  |
| 43 | The Postmaster's Tunic (13388) | 13.5 |  |  | 1.7 | 15.2 | 15.7 | 15.7 | set partner |  |
| 44 | Truefaith Vestments (14154) | 14.5 |  |  |  | 14.5 | 15.0 | 15.0 | guide |  |
| 45 | Magister's Robes (16688) | 11.2 |  |  | 3.4 | 14.6 | 15.0 | 15.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Necropile Robe (14626) | 10.9 |  |  | 3.3 | 14.2 | 14.6 | 14.6 | set partner |  |
| 51 | Dreadmist Robe (16700) | 8.2 |  |  | 3.4 | 11.6 | 12.0 | 12.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Devout Robe (16690) | 7.9 |  |  | 3.4 | 11.3 | 11.7 | 11.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Ironweave Robe (22301) | 7.5 |  |  |  | 7.5 | 7.8 | 7.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (28 of 308 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 13.8 |  |  |  | 13.8 | 14.3 | 14.3 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 12.4 |  |  |  | 12.4 | 12.8 | 12.8 | top, guide |  |
| 3 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 4 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 5 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top, guide |  |
| 6 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 7 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top, guide |  |
| 8 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 9 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 10 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 11 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 10.7 |  |  |  | 10.7 | 11.0 | 11.0 | top |  |
| 12 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 10.7 |  |  |  | 10.7 | 11.0 | 11.0 | top |  |
| 13 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 10.7 |  |  |  | 10.7 | 11.0 | 11.0 | top |  |
| 14 | Moonwake Bands (278210) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 15 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 9.6 |  |  |  | 9.6 | 9.8 | 9.8 | top |  |
| 16 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 9.6 |  |  |  | 9.6 | 9.8 | 9.8 | top |  |
| 17 | Necropile Cuffs (14629) | 5.4 |  |  | 3.3 | 8.7 | 8.9 | 8.9 | top |  |
| 18 | Netherpearl Cuffs (254067) | 8.6 |  |  |  | 8.6 | 8.9 | 8.9 | top, guide |  |
| 19 | Virtuous Wraps (226953) | 6.4 |  |  | 2.2 | 8.6 | 8.8 | 8.8 | top, guide |  |
| 20 | Magister's Bindings (16683) | 5.1 |  |  | 3.4 | 8.5 | 8.7 | 8.7 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Sublime Wristguards (18497) | 8.4 |  |  |  | 8.4 | 8.7 | 8.7 | guide |  |
| 22 | Dreadmist Bracers (16703) | 4.8 |  |  | 3.4 | 8.1 | 8.3 | 8.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Runecloth Cuffs (254123) | 7.7 |  |  |  | 7.7 | 7.9 | 7.9 | guide |  |
| 25 | Virtuous Bracers (226949) | 5.0 |  |  | 2.2 | 7.1 | 7.4 | 7.4 | guide |  |
| 26 | Devout Bracers (16697) | 3.7 |  |  | 3.4 | 7.0 | 7.2 | 7.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Shallow Bindings (275390) | 6.5 |  |  |  | 6.5 | 6.7 | 6.7 | guide |  |
| 29 | Manacle Cuffs (11962) | 6.2 |  |  |  | 6.2 | 6.4 | 6.4 | guide |  |
| 37 | Ironweave Bracers (22313) | 4.7 |  |  |  | 4.7 | 1.8 | 1.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (28 of 362 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Conviction (280920) | 18.0 |  |  | 3.6 | 21.6 | 22.3 | 22.3 | top, guide: Raiments of Conviction: 3 piece bonus not modelled | yes |
| 2 | Felcloth Gloves (18407) | 18.8 |  |  |  | 18.8 | 19.4 | 19.4 | top, current |  |
| 3 | Mirewoven Mitts (278413) | 17.0 |  |  |  | 17.0 | 17.6 | 17.6 | top |  |
| 4 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top, guide |  |
| 5 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top |  |
| 6 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 7 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 8 | Sandworm Skin Gloves (20716) | 16.2 |  |  |  | 16.2 | 16.7 | 16.7 | top |  |
| 9 | Gloves of Conviction (273921) | 15.8 |  |  |  | 15.8 | 16.4 | 16.4 | top |  |
| 10 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 15.2 |  |  |  | 15.2 | 15.6 | 15.6 | top |  |
| 11 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 15.2 |  |  |  | 15.2 | 15.6 | 15.6 | top |  |
| 12 | Virtuous Hands (226958) | 13.0 |  |  | 2.2 | 15.1 | 15.6 | 15.6 | top, guide |  |
| 13 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top |  |
| 14 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top |  |
| 15 | Hands of Power (13253) | 14.3 |  |  |  | 14.3 | 14.7 | 14.7 | top, guide |  |
| 16 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 13.5 |  |  |  | 13.5 | 13.9 | 13.9 | top |  |
| 17 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 18 | Opulent Gloves of Shadow Wrath (14282, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 19 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 20 | Black Gloves (254101) | 12.5 |  |  |  | 12.5 | 12.9 | 12.9 | top, guide |  |
| 22 | Compound Gloves (287018) | 12.7 |  |  |  | 12.7 | 7.0 | 6.9 | top |  |
| 25 | Mana Shaping Handwraps (22256) | 10.9 |  |  |  | 10.9 | 11.3 | 11.3 | guide |  |
| 26 | Dreadmist Wraps (16705) | 7.8 |  |  | 3.4 | 11.2 | 5.4 | 5.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Magister's Gloves (16684) | 6.3 |  |  | 3.4 | 9.7 | 9.9 | 9.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Virtuous Mitts (226950) | 6.5 |  |  | 2.2 | 8.6 | 8.9 | 8.9 | set partner |  |
| 37 | Devout Gloves (16692) | 4.6 |  |  | 3.4 | 7.9 | 8.2 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Handguards of Conviction (280913) | 6.4 |  |  | 1.3 | 7.7 | 8.0 | 8.0 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 43 | Ironweave Gloves (22304) | 6.7 |  |  |  | 6.7 | 7.0 | 7.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (30 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 23.4 |  |  |  | 23.4 | 18.0 | 17.9 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 21.9 |  |  |  | 21.9 | 22.6 | 22.5 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 17.0 |  |  | 2.7 | 19.7 | 20.1 | 20.1 | top |  |
| 4 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 5 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top, guide |  |
| 6 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 7 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 15.2 |  |  |  | 15.2 | 15.6 | 15.6 | top |  |
| 8 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 15.2 |  |  |  | 15.2 | 15.6 | 15.6 | top |  |
| 9 | Magician's Cord (272393) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top, guide |  |
| 10 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top |  |
| 11 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top |  |
| 12 | Ban'thok Sash (11662) | 14.6 |  |  |  | 14.6 | 9.0 | 8.8 | top, guide |  |
| 13 | Cincture of Possession (278428) | 13.8 |  |  |  | 13.8 | 14.4 | 14.4 | top |  |
| 14 | Defiler's Cloth Girdle (20165) | 14.0 |  |  |  | 14.0 | 14.4 | 14.3 | top |  |
| 15 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 13.5 |  |  |  | 13.5 | 13.9 | 13.9 | top |  |
| 16 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 13.5 |  |  |  | 13.5 | 13.9 | 13.9 | top |  |
| 17 | Webwoven Sash (278659) | 13.9 |  |  |  | 13.9 | 8.3 | 8.2 | top |  |
| 18 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 19 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 20 | Belt of Restorative Gales (278272) | 12.8 |  |  |  | 12.8 | 13.2 | 13.2 | top |  |
| 21 | Dustfeather Sash (12589) | 12.4 |  |  |  | 12.4 | 12.9 | 12.9 | top |  |
| 22 | Black Waistcord (254087) | 12.4 |  |  |  | 12.4 | 12.8 | 12.8 | top, guide |  |
| 23 | Dreadmist Belt (16702) | 9.0 |  |  | 3.4 | 12.3 | 12.7 | 12.7 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Magister's Belt (16685) | 8.7 |  |  | 3.4 | 12.1 | 12.5 | 12.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Virtuous Cord (226954) | 8.6 |  |  | 2.2 | 10.8 | 11.1 | 11.1 | guide |  |
| 31 | Thuzadin Sash (18740) | 8.9 |  |  |  | 8.9 | 9.2 | 9.2 | guide |  |
| 33 | Devout Belt (16696) | 5.3 |  |  | 3.4 | 8.7 | 9.0 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Virtuous Belt (226948) | 6.3 |  |  | 2.2 | 8.4 | 8.7 | 8.7 | set partner |  |
| 36 | Wisdom of the Timbermaw (19047) | 8.3 |  |  |  | 8.3 | 8.6 | 8.6 | guide |  |
| 42 | Ironweave Belt (22306) | 6.7 |  |  |  | 6.7 | 7.0 | 7.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (28 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 33.5 |  |  |  | 33.5 | 34.6 | 34.6 | top, current | yes |
| 2 | Pants of Conviction (280922) | 20.6 |  |  | 3.6 | 24.2 | 24.9 | 24.8 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Wildweave Pants (278389) | 24.6 |  |  |  | 24.6 | 19.4 | 19.2 | top |  |
| 4 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 5 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top, guide |  |
| 6 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 22.5 |  |  |  | 22.5 | 23.2 | 23.2 | top |  |
| 7 | Leggings of Torment (22342) | 22.0 |  |  |  | 22.0 | 22.7 | 22.7 | top, guide |  |
| 8 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 21.9 |  |  |  | 21.9 | 22.6 | 22.6 | top |  |
| 9 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 10 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 20.8 |  |  |  | 20.8 | 21.4 | 21.4 | top |  |
| 11 | Dreadspun Legwraps (278934) | 20.5 |  |  |  | 20.5 | 21.1 | 21.1 | top |  |
| 12 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 20.2 |  |  |  | 20.2 | 20.8 | 20.8 | top |  |
| 13 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 20.2 |  |  |  | 20.2 | 20.8 | 20.8 | top |  |
| 14 | Moonscribe Trousers (278520) | 19.8 |  |  |  | 19.8 | 20.5 | 20.5 | top |  |
| 15 | Pants of Conviction (273920) | 19.7 |  |  |  | 19.7 | 20.4 | 20.4 | top |  |
| 16 | Outrider's Silk Leggings (22747) | 19.3 |  |  |  | 19.3 | 20.0 | 20.0 | top |  |
| 17 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 19.1 |  |  |  | 19.1 | 19.7 | 19.7 | top |  |
| 18 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 19.1 |  |  |  | 19.1 | 19.7 | 19.7 | top |  |
| 19 | Virtuous Leggings (226956) | 16.8 |  |  | 2.2 | 19.0 | 19.6 | 19.6 | top, guide |  |
| 20 | Skyshroud Leggings (13170) | 19.0 |  |  |  | 19.0 | 19.6 | 19.6 | top, guide |  |
| 26 | Magister's Leggings (16687) | 12.0 |  |  | 3.4 | 15.4 | 10.4 | 10.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Dreadmist Leggings (16699) | 9.3 |  |  | 3.4 | 12.7 | 13.1 | 13.1 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | The Postmaster's Trousers (13389) | 10.7 |  |  | 1.7 | 12.4 | 12.8 | 12.8 | set partner |  |
| 35 | Leggings of Conviction (280915) | 9.9 |  |  | 1.3 | 11.2 | 11.6 | 11.6 | guide: Vestments of Conviction: 3 piece bonus not modelled |  |
| 37 | Necropile Leggings (14632) | 7.8 |  |  | 3.3 | 11.1 | 11.5 | 11.5 | set partner |  |
| 40 | Virtuous Skirt (226946) | 8.5 |  |  | 2.2 | 10.7 | 11.0 | 11.0 | set partner |  |
| 43 | Devout Skirt (16694) | 7.1 |  |  | 3.4 | 10.5 | 10.8 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Ironweave Pants (22303) | 9.0 |  |  |  | 9.0 | 3.3 | 3.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (32 of 369 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 26.4 |  |  |  | 26.4 | 19.9 | 19.8 | top, current | yes |
| 2 | Treads of Conviction (280921) | 16.4 |  |  | 3.6 | 19.9 | 14.4 | 14.3 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Virtuous Slippers (226959) | 15.1 |  |  | 2.2 | 17.3 | 17.8 | 17.8 | top, guide |  |
| 4 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top |  |
| 5 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top, guide |  |
| 6 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 16.9 |  |  |  | 16.9 | 17.4 | 17.4 | top |  |
| 7 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 8 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 9 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 10 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | top |  |
| 11 | Treads of Conviction (273923) | 15.0 |  |  |  | 15.0 | 10.0 | 9.9 | top |  |
| 12 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 13.5 |  |  |  | 13.5 | 13.9 | 13.9 | top |  |
| 13 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 13.5 |  |  |  | 13.5 | 13.9 | 13.9 | top |  |
| 14 | Omnicast Boots (11822) | 13.3 |  |  |  | 13.3 | 13.7 | 13.7 | top, guide |  |
| 15 | Black Sandals (254113) | 13.0 |  |  |  | 13.0 | 13.4 | 13.4 | top, guide |  |
| 16 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 17 | Opulent Boots of Shadow Wrath (14285, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 18 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 19 | Dragonrider Boots (18102) | 12.6 |  |  |  | 12.6 | 13.1 | 13.1 | top, guide |  |
| 20 | Footwraps of Serenity (278455) | 12.6 |  |  |  | 12.6 | 13.0 | 13.0 | top |  |
| 21 | Necropile Boots (14631) | 9.3 |  |  | 3.3 | 12.6 | 12.9 | 12.9 | top |  |
| 22 | Venomspew Footpads (275606) | 12.4 |  |  |  | 12.4 | 12.8 | 12.8 | guide |  |
| 25 | Defiler's Cloth Boots (20159) | 8.4 |  |  | 2.7 | 11.1 | 11.4 | 11.4 | set partner |  |
| 26 | Kayser's Boots of Precision (22231) | 11.3 |  |  |  | 11.3 | 5.6 | 5.5 | guide |  |
| 27 | Magister's Boots (16682) | 7.4 |  |  | 3.4 | 10.7 | 11.1 | 11.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Boots of Conviction (280914) | 9.0 |  |  | 1.3 | 10.2 | 10.6 | 10.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 29 | Dreadmist Sandals (16704) | 6.6 |  |  | 3.4 | 10.0 | 10.3 | 10.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | The Postmaster's Treads (13391) | 7.7 |  |  | 1.7 | 9.4 | 9.7 | 9.7 | set partner |  |
| 34 | Virtuous Sandals (226952) | 6.2 |  |  | 2.2 | 8.4 | 8.7 | 8.7 | guide |  |
| 37 | Ironweave Boots (22311) | 8.2 |  |  |  | 8.2 | 2.4 | 2.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 39 | Devout Sandals (16691) | 4.0 |  |  | 3.4 | 7.4 | 7.6 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Stormcloth Boots (10039) | 4.8 |  |  |  | 4.8 | 5.0 | 5.0 | unvalued: set not in the sim |  |

## finger (31 of 629 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 17.9 |  |  |  | 17.9 | 18.4 | 18.4 | top, current | yes |
| 2 | Watcher's Signet of Brilliance (275977) | 16.7 |  |  |  | 16.7 | 17.2 | 17.2 | top |  |
| 3 | Don Rodrigo's Band (21563) | 15.7 |  |  |  | 15.7 | 16.2 | 16.2 | top |  |
| 4 | Band of the Bound Wyrm (278395) | 15.6 |  |  |  | 15.6 | 8.8 | 8.6 | top, current | yes |
| 5 | Don Mauricio's Band of Domination (22433) | 14.5 |  |  |  | 14.5 | 14.9 | 14.9 | top, guide |  |
| 6 | Eye of Orgrimmar (12545) | 14.1 |  |  |  | 14.1 | 14.6 | 14.6 | top, guide |  |
| 7 | Don Julio's Band (19325) | 14.4 |  |  |  | 14.4 | 8.6 | 8.5 | top |  |
| 8 | Dragonslayer's Signet (18403) | 13.9 |  |  |  | 13.9 | 14.3 | 14.3 | top |  |
| 9 | Tracker's Signet of Brilliance (275973) | 13.9 |  |  |  | 13.9 | 14.2 | 14.2 | top |  |
| 10 | Rune Band of Wizardry (22339) | 13.6 |  |  |  | 13.6 | 7.9 | 7.8 | top, guide |  |
| 11 | Channeler's Ring (272406) | 13.2 |  |  |  | 13.2 | 7.5 | 7.4 | top, guide |  |
| 12 | Initiate's Signet of Brilliance (275969) | 12.7 |  |  |  | 12.7 | 13.0 | 13.0 | top |  |
| 13 | Maiden's Circle (13001) | 11.2 |  |  |  | 11.2 | 11.5 | 11.5 | top, guide |  |
| 14 | Ring of Violet Diamonds (278921) | 10.7 |  |  |  | 10.7 | 11.0 | 11.0 | top |  |
| 15 | Jereman's Bauble (275738) | 10.1 |  |  |  | 10.1 | 10.4 | 10.4 | top, guide |  |
| 16 | Band of the Damned (276073) | 10.1 |  |  |  | 10.1 | 10.4 | 10.4 | top, guide |  |
| 17 | The Postmaster's Seal (13392) | 8.0 |  |  | 1.7 | 9.6 | 9.9 | 9.9 | top, guide |  |
| 18 | Ring of Feral Hunger (279512) | 9.2 |  |  |  | 9.2 | 9.5 | 9.5 | top |  |
| 19 | Gloomrunner's Ring (278426) | 9.5 |  |  |  | 9.5 | 0.6 | 0.5 | top |  |
| 20 | Loop of Lingering Echoes (278433) | 9.2 |  |  |  | 9.2 | 9.4 | 9.4 | top |  |
| 21 | Amalgam's Band (22326) | 9.1 |  |  |  | 9.1 | 9.3 | 9.3 | top |  |
| 22 | Blood of the Martyr (17045) | 8.5 |  |  |  | 8.5 | 8.8 | 8.8 | top |  |
| 23 | Deep Rooted Ring (19109) | 8.5 |  |  |  | 8.5 | 8.8 | 8.8 | top |  |
| 24 | Nighthunt Signet (278547) | 8.5 |  |  |  | 8.5 | 8.8 | 8.8 | top |  |
| 32 | Ring of Demonic Guile (18314) | 7.5 |  |  |  | 7.5 | 1.7 | 1.6 | guide |  |
| 40 | Warden's Signet of Ferocity (275981) | 6.5 |  |  |  | 6.5 | 0.6 | 0.5 | guide |  |
| 48 | Tarnished Elven Ring (18500) | 6.0 |  |  |  | 6.0 | 0.1 | 0.0 | guide |  |
| 82 | Signet of the Soulless Rider (284102) | 3.0 |  |  |  | 3.0 | 0.1 | 0.0 | unvalued: set not in the sim |  |
| 84 | Emperor's Seal of Intellect (11934, suffix 384) | 2.4 |  |  |  | 2.4 | 2.5 | 2.5 | guide |  |
| 134 | Band of the Better Half (284716) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: set not in the sim |  |
| 154 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 114 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.0 | 9.2 |  |  | 17.2 | 17.4 | 17.4 | top |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.4 |  |  | 16.4 | 16.4 | 16.4 | top, current | yes |
| 3 | Eye of the Beast (13968) | 8.0 | 6.9 |  |  | 14.9 | 15.0 | 15.0 | top, current |  |
| 4 | Weakness Analyzer (272438) | 10.1 | 3.6 |  |  | 13.7 | 14.0 | 14.0 | top, guide | yes |
| 5 | Jewel of the Guard Captain (270225) | 8.5 |  |  |  | 8.5 | 8.7 | 8.7 | top, guide |  |
| 6 | Briarwood Reed (12930) | 8.4 |  |  |  | 8.4 | 8.7 | 8.7 | top, guide |  |
| 7 | Bolt's Charged Eyeball (280032) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 8 | Prism of Duality (278304) | 7.3 |  |  |  | 7.3 | 0.1 | 0.0 | top |  |
| 9 | Zarla's Snack Pouch (276744) | 6.2 |  |  |  | 6.2 | 6.4 | 6.4 | top, guide |  |
| 10 | Smolderweb's Eye (13213) | 6.0 |  |  |  | 6.0 | 0.1 | 0.0 | top, guide |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | top |  |
| 12 | Draconic Infused Emblem (22268) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top, guide |  |
| 13 | Everlook Pathcarver (274759) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 14 | Rune of the Guard Captain (19120) | 4.2 |  |  |  | 4.2 | 0.1 | 0.0 | top, guide |  |
| 15 | Serenity Field (272439) | 3.9 | 0.0 |  |  | 4.0 | 4.1 | 4.1 | top |  |
| 16 | Royal Seal of Eldre'Thalas (18469) | 3.9 |  |  |  | 3.9 | 4.1 | 4.1 | top |  |
| 17 | Uther's Strength (11302) | 3.4 |  |  |  | 3.4 | 3.5 | 3.5 | top |  |
| 18 | Cannonball Runner (13382) | 3.0 |  |  |  | 3.0 | 0.1 | 0.0 | top, unvalued: unmodelled use |  |
| 19 | Second Wind (11819) | 2.8 | 0.0 |  |  | 2.8 | 2.9 | 2.9 | top |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | top |  |
| 21 | Scalding Flamehoof (280074) | 0.7 |  |  |  | 0.7 | 0.8 | 0.8 | top |  |
| 22 | Linken's Boomerang (11905) | 0.0 | 0.6 |  |  | 0.6 | 0.6 | 0.6 | top |  |
| 23 | Golden Banana (270226) | 0.0 | 0.4 |  |  | 0.4 | 0.4 | 0.4 | top |  |
| 24 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | top, unvalued: unmodelled use |  |
| 26 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 33 | Mindtap Talisman (18371) | 0.0 |  |  |  | 0.0 | 0.1 | 0.1 | guide |  |
| 34 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Burst of Knowledge (11832) | 0.0 | -0.1 |  |  | -0.0 | 0.0 | 0.0 | guide |  |
| 39 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 99 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (40 of 548 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 68.3 |  |  |  | 68.3 | 70.2 | 70.2 | top, top two-hand, guide |  |
| 2 | Mindfang (20214) | 57.7 |  |  |  | 57.7 | 59.4 | 59.4 | top, top one-hand, guide |  |
| 3 | Dream's Divide (279513) | 58.6 |  |  |  | 58.6 | 54.3 | 54.2 | top, top one-hand, current | yes |
| 4 | Soulrip Staff (278229) | 55.8 |  |  |  | 55.8 | 57.6 | 57.6 | top, top two-hand |  |
| 5 | Headmaster's Charge (13937) | 51.6 | 2.9 |  |  | 54.5 | 56.1 | 56.2 | top, top two-hand, guide |  |
| 6 | Hand of Edward the Odd (2243) | 52.5 |  |  |  | 52.5 | 54.2 | 54.1 | top, top one-hand |  |
| 7 | Nanaya's Control Spire (280023) | 52.3 |  |  |  | 52.3 | 54.1 | 54.1 | top, top two-hand, guide |  |
| 8 | Rod of the Ogre Magi (18534) | 51.9 |  |  |  | 51.9 | 53.5 | 53.5 | top, top two-hand, guide |  |
| 9 | Stoneflower Staff (18353) | 50.9 |  |  |  | 50.9 | 52.4 | 52.4 | top, top two-hand, guide |  |
| 10 | Blade of the New Moon (18372) | 49.9 |  |  |  | 49.9 | 51.5 | 51.5 | top, top one-hand, guide |  |
| 11 | Scepter of the Unholy (13349) | 49.6 |  |  |  | 49.6 | 51.1 | 51.1 | top, top one-hand, guide |  |
| 12 | Hand of the Zealous (276397) | 49.3 |  |  |  | 49.3 | 50.8 | 50.8 | top, top two-hand |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 50.3 |  |  |  | 50.3 | 45.8 | 45.7 | top, top two-hand, guide |  |
| 14 | Witchblade (13964) | 47.6 |  |  |  | 47.6 | 49.2 | 49.2 | top, top one-hand, guide |  |
| 15 | Staff of Sorrow (280082) | 48.4 |  |  |  | 48.4 | 40.8 | 40.6 | top, top two-hand |  |
| 16 | Grove Subjugator's Blade (287034) | 46.4 |  |  |  | 46.4 | 47.7 | 47.7 | top, top one-hand, guide |  |
| 17 | Whiteout Staff (19101) | 46.1 |  |  |  | 46.1 | 47.6 | 47.6 | top, top two-hand |  |
| 18 | Kindling Stave (11750) | 43.8 |  |  |  | 43.8 | 45.1 | 45.1 | top, top two-hand |  |
| 19 | Trindlehaven Staff (13161) | 43.5 |  |  |  | 43.5 | 44.9 | 44.9 | top |  |
| 20 | Mastersmith's Hammer (18048) | 44.6 |  |  |  | 44.6 | 39.8 | 39.7 | top, top one-hand, guide |  |
| 21 | Darkspear Insurgent's Spellblade (272083) | 42.4 |  |  |  | 42.4 | 43.7 | 43.7 | top one-hand, top |  |
| 22 | Wisepaw Totem (274420) | 41.1 |  |  |  | 41.1 | 42.4 | 42.4 | top |  |
| 24 | Elderwild Construction Hammer (281586) | 40.0 |  |  |  | 40.0 | 41.2 | 41.2 | top one-hand |  |
| 25 | Spire of the Stoneshaper (12532) | 39.1 |  |  |  | 39.1 | 40.4 | 40.4 | unvalued: unmodelled use |  |
| 26 | Energetic Rod (18321) | 39.0 |  |  |  | 39.0 | 40.1 | 40.1 | top one-hand |  |
| 80 | The Unstoppable Force (19323) | 16.5 |  |  |  | 16.5 | 16.9 | 16.9 | unvalued: unmodelled chance on hit |  |
| 87 | Heartseeker (12783) | 8.0 |  |  |  | 8.0 | 8.2 | 8.1 | guide |  |
| 91 | Greenhammer (279261) | 6.4 |  |  |  | 6.4 | 0.5 | 0.4 | guide |  |
| 123 | Fist of Stone (17733) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled chance on hit |  |
| 144 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 151 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 152 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 153 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 155 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 161 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 167 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 177 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 187 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 188 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Shadow Force (19309) | 17.6 |  |  |  | 17.6 | 18.2 | 18.2 | top, current | yes |
| 2 | Therazane's Touch (19315) | 16.3 |  |  |  | 16.3 | 16.8 | 16.8 | top |  |
| 3 | Obsidian Bauble (18316) | 13.8 |  |  |  | 13.8 | 14.2 | 14.1 | top, guide |  |
| 4 | Ancient Cornerstone Grimoire (17067) | 13.6 |  |  |  | 13.6 | 14.1 | 14.0 | top, unvalued: unmodelled use |  |
| 5 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 6 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top, guide |  |
| 7 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 12.9 |  |  |  | 12.9 | 13.3 | 13.3 | top |  |
| 8 | Scepter of Interminable Focus (22329) | 12.2 |  |  |  | 12.2 | 9.5 | 9.4 | top, guide |  |
| 9 | Drakestone of Shadow Wrath (10796, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 10 | Spirit of Aquementas (11904) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top, guide |  |
| 11 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 12 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 13 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 14 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 15 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 16 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 11.8 |  |  |  | 11.8 | 12.2 | 12.2 | top |  |
| 17 | Book of the Dead (13353) | 11.5 |  |  |  | 11.5 | 11.9 | 11.9 | top, guide: unmodelled use |  |
| 18 | Tome of the Lost (22253) | 11.4 |  |  |  | 11.4 | 11.8 | 11.8 | top, guide |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 11.2 |  |  |  | 11.2 | 11.6 | 11.6 | top |  |
| 40 | Penelope's Rose (15805) | 5.6 |  |  |  | 5.6 | 5.8 | 5.8 | guide |  |
| 55 | Lapidis Tankard of Tidesippe (4696) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | guide: unmodelled use |  |
| 57 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |

## ranged (21 of 177 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 8.5 |  |  |  | 8.5 | 8.8 | 8.8 | top |  |
| 2 | Sorrow's Reflection (278667) | 8.1 |  |  |  | 8.1 | 8.3 | 8.3 | top |  |
| 3 | Skul's Ghastly Touch (13396) | 7.9 |  |  |  | 7.9 | 8.1 | 8.1 | top, guide |  |
| 4 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 7.3 |  |  |  | 7.3 | 7.5 | 7.5 | top, guide |  |
| 5 | Bonecreeper Stylus (13938) | 6.9 |  |  |  | 6.9 | 7.1 | 7.1 | top, guide |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 6.3 |  |  |  | 6.3 | 6.5 | 6.5 | top, current | yes |
| 7 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 6.2 |  |  |  | 6.2 | 6.4 | 6.4 | top |  |
| 8 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 6.2 |  |  |  | 6.2 | 6.4 | 6.4 | top |  |
| 9 | Oblivion's Touch (18761) | 6.1 |  |  |  | 6.1 | 6.3 | 6.3 | top, guide |  |
| 10 | Felflick's Fire Flicker (275837) | 6.0 |  |  |  | 6.0 | 6.2 | 6.2 | top, guide |  |
| 11 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 5.6 |  |  |  | 5.6 | 5.8 | 5.8 | top |  |
| 12 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 5.6 |  |  |  | 5.6 | 5.8 | 5.8 | top |  |
| 13 | Lethtendris's Wand (18301) | 5.1 |  |  |  | 5.1 | 5.2 | 5.2 | top |  |
| 14 | Greater Eternal Wand (249237) | 5.1 |  |  |  | 5.1 | 5.2 | 5.2 | top |  |
| 15 | Tidesong Wand (276735) | 4.7 |  |  |  | 4.7 | 4.8 | 4.8 | top |  |
| 16 | Lesser Eternal Wand (249232) | 4.5 |  |  |  | 4.5 | 4.6 | 4.6 | top |  |
| 17 | Wand of Pale Light (278305) | 4.3 |  |  |  | 4.3 | 4.4 | 4.4 | top |  |
| 18 | Sparklance Wand (280031) | 4.0 |  |  |  | 4.0 | 4.1 | 4.1 | top |  |
| 19 | Torch of Light (279246) | 3.4 |  |  |  | 3.4 | 3.5 | 3.5 | top, guide |  |
| 20 | Satyr's Touch (287036) | 3.3 |  |  |  | 3.3 | 0.4 | 0.3 | top |  |
| 21 | Serpentine Skuller (12605) | 3.0 |  |  |  | 3.0 | 3.1 | 3.1 | top |  |

