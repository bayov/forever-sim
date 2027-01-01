# Shortlist: shadow

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c61db339d3fdbfbdfb67`, in 23s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 12.1% (below 17% spell hit).

Final set: spell hit 8.2% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 8.2441, SpellPenetration 1.4837, SpellHaste -0.7454, SpellPower 0.5830, ShadowPower 0.5830, SpellDamage 0.5830
- below 17% spell hit: Crit 8.1878, SpellPenetration 1.4748, SpellPower 0.5830, ShadowPower 0.5830, SpellDamage 0.5830, SpellHaste -0.5270
- above 17% spell hit: Crit 8.3085, SpellPenetration 1.4768, SpellPower 0.5828, ShadowPower 0.5828, SpellDamage 0.5828, Intellect 0.1526

## head (36 of 384 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 26.7 |  |  | 2.3 | 28.9 | 28.9 | 29.0 | top, guide |  |
| 2 | Tempestwing Circlet (278280) | 28.8 |  |  |  | 28.8 | 28.7 | 28.9 | top |  |
| 3 | Hood of Twisted Renewal (278247) | 25.7 |  |  |  | 25.7 | 25.6 | 25.8 | top |  |
| 4 | Crown of the Hollow Queen (278615) | 24.9 |  |  |  | 24.9 | 24.5 | 24.7 | top, current | yes |
| 5 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 23.9 |  |  |  | 23.9 | 23.9 | 23.9 | top |  |
| 6 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 7 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top, guide |  |
| 8 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 9 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 10 | Crown of Conviction (280924) | 20.0 |  |  | 2.7 | 22.7 | 22.3 | 22.5 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 11 | Shawl of the Seventh Vision (279484) | 22.6 |  |  |  | 22.6 | 22.3 | 22.5 | top |  |
| 12 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top |  |
| 13 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top |  |
| 14 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.0 | 21.0 | top |  |
| 15 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.0 | 21.0 | top |  |
| 16 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.0 | 21.0 | top |  |
| 17 | Circlet of Preserved Moments (278940) | 20.9 |  |  |  | 20.9 | 20.9 | 20.9 | top |  |
| 18 | Cap of the Scarlet Savant (12752) | 20.2 |  |  |  | 20.2 | 20.1 | 20.4 | top |  |
| 19 | Virtuous Crown (226947) | 17.8 |  |  | 2.3 | 20.1 | 20.0 | 20.2 | top |  |
| 20 | Spellweaver's Turban (22267) | 19.4 |  |  |  | 19.4 | 19.1 | 19.3 | top, guide |  |
| 21 | Crimson Felt Hat (18727) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | top, guide |  |
| 23 | Felcloth Hood (14111) | 19.0 |  |  |  | 19.0 | 19.0 | 19.0 | guide |  |
| 24 | Brewmancer Nightcap (276877) | 18.5 |  |  |  | 18.5 | 18.5 | 18.5 | guide |  |
| 27 | The Postmaster's Band (13390) | 12.9 |  |  | 4.5 | 17.4 | 17.4 | 17.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 30 | Dreadmist Mask (16698) | 12.2 |  |  | 3.5 | 15.7 | 15.7 | 15.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Cowl of Dark Ambition (280072) | 15.3 |  |  |  | 15.3 | 15.3 | 15.3 | guide |  |
| 32 | Magister's Crown (16686) | 11.3 |  |  | 3.5 | 14.8 | 14.8 | 14.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Ironweave Cowl (22302) | 9.5 |  |  | 4.2 | 13.7 | 13.7 | 13.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Halo of Conviction (280918) | 12.1 |  |  | 1.3 | 13.5 | 13.5 | 13.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 42 | Devout Crown (16693) | 8.2 |  |  | 3.5 | 11.7 | 11.7 | 11.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Sylvan Crown (22757) | 10.8 |  |  |  | 10.8 | 10.8 | 10.8 | guide |  |
| 46 | Mooncloth Circlet (14140) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | guide |  |
| 52 | Crown of Caer Darrow (13986) | 5.5 |  |  |  | 5.5 | 5.5 | 5.5 | guide |  |
| 55 | Halo of Transcendence (16921) | 4.7 |  |  |  | 4.7 | 4.8 | 4.8 | unvalued: Vestments of Transcendence: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 391 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shockseed Amulet (278546) | 21.9 |  |  |  | 21.9 | 21.8 | 21.9 | top | yes |
| 2 | King's Covenant (278495) | 16.8 |  |  |  | 16.8 | 16.5 | 16.6 | top, current |  |
| 3 | Whisperchain Amulet (278453) | 13.3 |  |  |  | 13.3 | 13.3 | 13.4 | top |  |
| 4 | Orb of the Darkmoon (19426) | 13.2 |  |  |  | 13.2 | 13.2 | 13.2 | top, guide |  |
| 5 | Dark Advisor's Pendant (18691) | 13.2 |  |  |  | 13.2 | 13.2 | 13.2 | top, guide |  |
| 6 | Locket of Forbidden Love (279498) | 12.7 |  |  |  | 12.7 | 12.6 | 12.8 | top |  |
| 7 | Emberfury Talisman (12929) | 12.0 |  |  |  | 12.0 | 12.0 | 12.1 | top |  |
| 8 | Tempest Talisman (18317) | 10.3 |  |  |  | 10.3 | 10.3 | 10.4 | top |  |
| 9 | Anastari Heirloom (18728) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 10 | Seed of Unreason (278271) | 9.6 |  |  |  | 9.6 | 9.6 | 9.7 | top |  |
| 11 | Lady Maye's Pendant (14558) | 9.6 |  |  |  | 9.6 | 9.6 | 9.7 | top, guide |  |
| 12 | Beads of Ogre Mojo (22149) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | top |  |
| 13 | Umbrinoth's Heart (278913) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | top |  |
| 14 | Conqueror's Pendant (270126) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | top |  |
| 15 | Archlight Talisman (15856) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | top |  |
| 16 | Eskhandar's Collar (18205) | 8.6 |  |  |  | 8.6 | 8.6 | 8.7 | top |  |
| 17 | Onyxia Tooth Pendant (18404) | 8.7 |  |  |  | 8.7 | 8.3 | 8.6 | top |  |
| 18 | Riptide Pendant (278933) | 8.6 |  |  |  | 8.6 | 8.5 | 8.7 | top |  |
| 19 | Demon Worshipper's Necklace (287035) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | top, conditional |  |
| 20 | Illegible Dogtags (274384) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | top |  |
| 24 | Nacreous Shell Necklace (22403) | 6.9 |  |  |  | 6.9 | 6.5 | 6.7 | guide |  |
| 27 | Courier's Clasp (279833) | 6.2 |  |  |  | 6.2 | 6.2 | 6.2 | conditional |  |
| 57 | Star of Mystaria (12103) | 1.5 |  |  |  | 1.5 | 1.1 | 1.3 | guide |  |
| 66 | Hunter's Trophy (278980) | 0.6 |  |  |  | 0.6 | 0.1 | 0.4 | conditional |  |
| 81 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 84 | Drakefire Amulet (16309) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |
| 89 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |
| 110 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (31 of 355 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 26.3 |  |  |  | 26.3 | 26.2 | 26.3 | top, guide |  |
| 2 | Deepburn Mantle (278946) | 24.0 |  |  |  | 24.0 | 23.5 | 23.8 | top, current | yes |
| 3 | Mantle of the Timbermaw (19050) | 20.1 |  |  |  | 20.1 | 20.1 | 20.2 | top, guide |  |
| 4 | Spritewing Mantle (278263) | 18.4 |  |  |  | 18.4 | 18.3 | 18.5 | top |  |
| 5 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top |  |
| 6 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top, guide |  |
| 7 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top |  |
| 8 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top |  |
| 9 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 10 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 11 | Dreamless Sky Epaulets (278441) | 15.7 |  |  |  | 15.7 | 15.3 | 15.5 | top |  |
| 12 | Virtuous Epaulets (226955) | 13.4 |  |  | 2.3 | 15.7 | 15.4 | 15.5 | top, guide |  |
| 13 | Felcloth Shoulders (14112) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top, guide |  |
| 14 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 15 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 16 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 17 | Mantle of Conviction (280923) | 12.3 |  |  | 2.7 | 15.1 | 14.7 | 14.9 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 18 | Shroud of the Nathrezim (18720) | 14.8 |  |  |  | 14.8 | 14.7 | 14.8 | top, guide |  |
| 19 | Argent Shoulders (19059) | 14.6 |  |  |  | 14.6 | 14.6 | 14.6 | top, guide |  |
| 20 | Burial Shawl (18681) | 14.2 |  |  |  | 14.2 | 14.2 | 14.2 | top, guide |  |
| 22 | Mantle of Conviction (273922) | 10.8 |  |  | 2.7 | 13.5 | 13.2 | 13.4 | unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 25 | Defiler's Epaulets (20176) | 10.2 |  |  | 2.8 | 13.0 | 13.0 | 13.0 | set partner |  |
| 27 | Dreadmist Mantle (16701) | 9.2 |  |  | 3.5 | 12.7 | 12.7 | 12.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Ironweave Mantle (22305) | 7.5 |  |  | 4.2 | 11.7 | 11.7 | 11.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Magister's Mantle (16689) | 8.2 |  |  | 3.5 | 11.7 | 11.7 | 11.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Pauldrons of Conviction (280917) | 9.6 |  |  | 1.3 | 10.9 | 10.9 | 10.9 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 35 | Necropile Mantle (14633) | 7.5 |  |  | 3.3 | 10.8 | 10.8 | 10.8 | set partner |  |
| 38 | Pauldrons of Conviction (273926) | 8.6 |  |  | 1.3 | 9.9 | 10.0 | 10.0 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 41 | Devout Mantle (16695) | 5.7 |  |  | 3.5 | 9.2 | 9.2 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Virtuous Mantle (226951) | 6.5 |  |  | 2.3 | 8.8 | 8.8 | 8.8 | guide |  |
| 63 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 938 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Drape of the Black March (278917) | 18.8 |  |  |  | 18.8 | 18.7 | 18.9 | top |  |
| 2 | Fel Cape (279269) | 17.5 |  |  |  | 17.5 | 17.5 | 17.6 | top, guide |  |
| 3 | Decayer's Drape (278270) | 17.2 |  |  |  | 17.2 | 16.8 | 17.0 | top, current | yes |
| 4 | Sapphiron Drape (17078) | 16.6 |  |  |  | 16.6 | 16.6 | 16.6 | top |  |
| 5 | Astral Veil (278539) | 13.1 |  |  |  | 13.1 | 12.8 | 12.9 | top |  |
| 6 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top, guide |  |
| 7 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 8 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top, guide |  |
| 9 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 10 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 11 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 12 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 13 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 14 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 15 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 16 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 17 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 18 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 19 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 25 | Bonecaster's Cape of Shadow Wrath (14300, suffix 1849) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | top |  |
| 30 | Arcanoweave Cloak (272411) | 10.7 |  |  |  | 10.7 | 10.4 | 10.5 | guide |  |
| 31 | Hide of the Wild (18510) | 10.0 |  |  |  | 10.0 | 10.0 | 10.0 | guide |  |
| 37 | Heliotrope Cloak (18496) | 9.8 |  |  |  | 9.8 | 9.7 | 9.8 | guide |  |
| 38 | Spritecaster Cape (11623) | 9.3 |  |  |  | 9.3 | 9.3 | 9.3 | guide |  |
| 40 | Amplifying Cloak (18350) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | guide |  |
| 41 | Shroud of the Exile (15421) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | guide |  |
| 42 | Eskhandar's Pelt (18204) | 8.7 |  |  |  | 8.7 | 8.4 | 8.7 | conditional |  |
| 43 | Chromatic Cloak (18509) | 8.6 |  |  |  | 8.6 | 8.5 | 8.7 | guide |  |

## chest (36 of 839 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vest of Unshackled Beasts (278541) | 28.8 |  |  |  | 28.8 | 28.8 | 28.8 | top, conditional | yes |
| 2 | Darlissa's Embrace (278964) | 27.0 |  |  |  | 27.0 | 27.0 | 27.0 | top |  |
| 3 | Robe of Winter Night (14136) | 25.1 |  |  |  | 25.1 | 25.1 | 25.1 | top, guide |  |
| 4 | Alanna's Embrace (13314) | 24.5 |  |  |  | 24.5 | 24.5 | 24.5 | top, guide |  |
| 5 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 23.9 |  |  |  | 23.9 | 23.9 | 23.9 | top |  |
| 6 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 23.9 |  |  |  | 23.9 | 23.9 | 23.9 | top |  |
| 7 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 23.9 |  |  |  | 23.9 | 23.9 | 23.9 | top, guide |  |
| 8 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 23.9 |  |  |  | 23.9 | 23.9 | 23.9 | top |  |
| 9 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 23.9 |  |  |  | 23.9 | 23.9 | 23.9 | top |  |
| 10 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 23.9 |  |  |  | 23.9 | 23.9 | 23.9 | top |  |
| 11 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 12 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 13 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 14 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 15 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 16 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 17 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top |  |
| 18 | Councillor's Tunic of Shadow Wrath (10104, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top |  |
| 21 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top |  |
| 22 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top |  |
| 23 | Felcloth Robe (14106) | 21.2 |  |  |  | 21.2 | 21.2 | 21.2 | guide |  |
| 24 | Robes of Conviction (280912) | 19.6 |  |  | 1.3 | 21.0 | 20.9 | 21.0 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 31 | Virtuous Gown (226960) | 18.5 |  |  | 2.3 | 20.8 | 20.8 | 20.8 | guide |  |
| 32 | Virtuous Robe (226945) | 18.3 |  |  | 2.3 | 20.5 | 20.5 | 20.6 | set partner |  |
| 33 | Garb of Conviction (280919) | 17.6 |  |  | 2.7 | 20.4 | 19.8 | 20.1 | unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 34 | Robe of Withered Boughs (278236) | 20.0 |  |  |  | 20.0 | 19.4 | 19.7 | current |  |
| 39 | The Postmaster's Tunic (13388) | 14.0 |  |  | 4.5 | 18.5 | 18.5 | 18.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 40 | Robe of Everlasting Night (18385) | 18.1 |  |  |  | 18.1 | 18.1 | 18.1 | guide |  |
| 47 | Truefaith Vestments (14154) | 15.1 |  |  |  | 15.1 | 15.1 | 15.1 | guide |  |
| 48 | Magister's Robes (16688) | 11.6 |  |  | 3.5 | 15.1 | 15.1 | 15.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Necropile Robe (14626) | 11.3 |  |  | 3.3 | 14.6 | 14.6 | 14.6 | set partner |  |
| 51 | Robes of Dark Summons (280057) | 13.0 |  |  |  | 13.0 | 12.4 | 12.7 | guide |  |
| 55 | Dreadmist Robe (16700) | 8.3 |  |  | 3.5 | 11.8 | 11.8 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Ironweave Robe (22301) | 7.5 |  |  | 4.2 | 11.8 | 11.7 | 11.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Devout Robe (16690) | 8.2 |  |  | 3.5 | 11.7 | 11.7 | 11.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (29 of 310 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 17.2 |  |  |  | 17.2 | 17.2 | 17.2 | top | yes |
| 2 | Dryad's Wrist Bindings (19595) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top |  |
| 3 | Dryad's Wrist Bindings (19596) | 12.8 |  |  |  | 12.8 | 12.8 | 12.8 | top, guide |  |
| 4 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 5 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 6 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top, guide |  |
| 7 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 8 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top, guide |  |
| 9 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 10 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 11 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 12 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | top |  |
| 13 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | top |  |
| 14 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | top |  |
| 15 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 16 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 17 | Moonwake Bands (278210) | 9.3 |  |  |  | 9.3 | 9.0 | 9.1 | top, current |  |
| 18 | Virtuous Wraps (226953) | 6.6 |  |  | 2.3 | 8.9 | 8.9 | 8.9 | top, guide |  |
| 19 | Netherpearl Cuffs (254067) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | top, guide |  |
| 20 | Necropile Cuffs (14629) | 5.6 |  |  | 3.3 | 8.8 | 8.8 | 8.9 | top |  |
| 21 | Sublime Wristguards (18497) | 8.7 |  |  |  | 8.7 | 8.7 | 8.7 | guide |  |
| 23 | Magister's Bindings (16683) | 5.2 |  |  | 3.5 | 8.7 | 8.6 | 8.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Dreadmist Bracers (16703) | 4.9 |  |  | 3.5 | 8.4 | 8.4 | 8.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Runecloth Cuffs (254123) | 7.9 |  |  |  | 7.9 | 7.9 | 7.9 | guide |  |
| 27 | Virtuous Bracers (226949) | 5.2 |  |  | 2.3 | 7.4 | 7.4 | 7.4 | guide |  |
| 28 | Devout Bracers (16697) | 3.8 |  |  | 3.5 | 7.3 | 7.3 | 7.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Shallow Bindings (275390) | 6.7 |  |  |  | 6.7 | 6.7 | 6.7 | guide |  |
| 32 | Manacle Cuffs (11962) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | guide |  |
| 34 | Ironweave Bracers (22313) | 1.8 |  |  | 4.2 | 6.0 | 5.8 | 5.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (29 of 365 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 29.4 |  |  |  | 29.4 | 29.3 | 29.5 | top, current | yes |
| 2 | Gloves of Conviction (280920) | 20.2 |  |  | 2.7 | 22.9 | 22.9 | 22.9 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Grips of Tortured Worlds (278923) | 22.7 |  |  |  | 22.7 | 22.7 | 22.9 | top |  |
| 4 | Felcloth Gloves (18407) | 19.5 |  |  |  | 19.5 | 19.5 | 19.5 | top, guide |  |
| 5 | Gloves of Conviction (273921) | 16.0 |  |  | 2.7 | 18.8 | 18.7 | 18.7 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Mirewoven Mitts (278413) | 17.6 |  |  |  | 17.6 | 17.2 | 17.4 | top |  |
| 7 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top, guide |  |
| 8 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top |  |
| 9 | Gloves of Flourishing Grace (278407) | 17.0 |  |  |  | 17.0 | 17.0 | 17.1 | top |  |
| 10 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 11 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 12 | Sandworm Skin Gloves (20716) | 16.8 |  |  |  | 16.8 | 16.8 | 16.8 | top |  |
| 13 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 15.7 |  |  |  | 15.7 | 15.7 | 15.7 | top |  |
| 14 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 15.7 |  |  |  | 15.7 | 15.7 | 15.7 | top |  |
| 15 | Virtuous Hands (226958) | 13.5 |  |  | 2.3 | 15.7 | 15.7 | 15.7 | top, guide |  |
| 16 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 17 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 18 | Hands of Power (13253) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | top, guide |  |
| 19 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.0 | 14.0 | top |  |
| 22 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 23 | Black Gloves (254101) | 12.9 |  |  |  | 12.9 | 12.9 | 12.9 | guide |  |
| 27 | Mana Shaping Handwraps (22256) | 11.3 |  |  |  | 11.3 | 11.3 | 11.3 | guide |  |
| 29 | Ironweave Gloves (22304) | 6.7 |  |  | 4.2 | 10.9 | 10.9 | 10.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Magister's Gloves (16684) | 6.5 |  |  | 3.5 | 10.0 | 10.0 | 10.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Handguards of Conviction (280913) | 8.0 |  |  | 1.3 | 9.3 | 9.3 | 9.3 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 37 | Virtuous Mitts (226950) | 6.7 |  |  | 2.3 | 9.0 | 9.0 | 9.0 | set partner |  |
| 40 | Devout Gloves (16692) | 4.8 |  |  | 3.5 | 8.3 | 8.3 | 8.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Handguards of Conviction (273925) | 5.9 |  |  | 1.3 | 7.2 | 7.2 | 7.2 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 49 | Dreadmist Wraps (16705) | 2.0 |  |  | 3.5 | 5.5 | 5.2 | 5.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (30 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of the Archmage (18405) | 22.7 |  |  |  | 22.7 | 22.6 | 22.8 | top, guide | yes |
| 2 | Defiler's Cloth Girdle (20163) | 17.6 |  |  | 2.8 | 20.3 | 20.3 | 20.4 | top |  |
| 3 | Cincture of Possession (278428) | 18.8 |  |  |  | 18.8 | 18.8 | 18.8 | top |  |
| 4 | Knowledge of the Timbermaw (228190) | 18.1 |  |  |  | 18.1 | 17.7 | 17.9 | top, current |  |
| 5 | Defiance Waistcord (278986) | 16.9 |  |  |  | 16.9 | 16.9 | 17.0 | top |  |
| 6 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 7 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top, guide |  |
| 8 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 9 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 15.7 |  |  |  | 15.7 | 15.7 | 15.7 | top |  |
| 10 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 15.7 |  |  |  | 15.7 | 15.7 | 15.7 | top |  |
| 11 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 12 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 13 | Magician's Cord (272393) | 15.1 |  |  |  | 15.1 | 15.1 | 15.1 | top, guide |  |
| 14 | Defiler's Cloth Girdle (20165) | 14.5 |  |  |  | 14.5 | 14.4 | 14.5 | top |  |
| 15 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.0 | 14.0 | top |  |
| 16 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.0 | 14.0 | top |  |
| 17 | Belt of Restorative Gales (278272) | 14.0 |  |  |  | 14.0 | 14.0 | 14.0 | top |  |
| 18 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 19 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 20 | Black Waistcord (254087) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top, guide |  |
| 21 | Dreadmist Belt (16702) | 9.2 |  |  | 3.5 | 12.7 | 12.7 | 12.7 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Magister's Belt (16685) | 9.0 |  |  | 3.5 | 12.5 | 12.4 | 12.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Virtuous Cord (226954) | 8.9 |  |  | 2.3 | 11.2 | 11.2 | 11.2 | guide |  |
| 26 | Ironweave Belt (22306) | 6.7 |  |  | 4.2 | 10.9 | 10.9 | 10.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Webwoven Sash (278659) | 10.7 |  |  |  | 10.7 | 10.4 | 10.6 | conditional |  |
| 33 | Thuzadin Sash (18740) | 9.2 |  |  |  | 9.2 | 9.2 | 9.2 | guide |  |
| 34 | Devout Belt (16696) | 5.5 |  |  | 3.5 | 9.0 | 9.0 | 9.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Ban'thok Sash (11662) | 9.0 |  |  |  | 9.0 | 8.7 | 8.9 | guide |  |
| 36 | Virtuous Belt (226948) | 6.5 |  |  | 2.3 | 8.8 | 8.8 | 8.8 | set partner |  |
| 37 | Wisdom of the Timbermaw (19047) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | guide |  |

## legs (30 of 396 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 34.7 |  |  |  | 34.7 | 34.4 | 34.6 | top, current | yes |
| 2 | Pants of Conviction (280922) | 23.5 |  |  | 2.7 | 26.2 | 26.2 | 26.3 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 4 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top, guide |  |
| 5 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 23.3 |  |  |  | 23.3 | 23.3 | 23.3 | top |  |
| 6 | Pants of Conviction (273920) | 20.4 |  |  | 2.7 | 23.2 | 23.1 | 23.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 7 | Dreadspun Legwraps (278934) | 22.9 |  |  |  | 22.9 | 22.4 | 22.8 | top |  |
| 8 | Leggings of Torment (22342) | 22.8 |  |  |  | 22.8 | 22.8 | 22.8 | top, guide |  |
| 9 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 22.7 |  |  |  | 22.7 | 22.7 | 22.7 | top |  |
| 10 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top |  |
| 11 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.6 | 21.6 | top |  |
| 12 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.0 | 21.0 | top |  |
| 13 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.0 | 21.0 | top |  |
| 14 | Moonscribe Trousers (278520) | 20.7 |  |  |  | 20.7 | 20.4 | 20.6 | top |  |
| 15 | Legwraps of Gathering Flame (278970) | 20.4 |  |  |  | 20.4 | 20.4 | 20.5 | top |  |
| 16 | Outrider's Silk Leggings (22747) | 20.0 |  |  |  | 20.0 | 20.0 | 20.0 | top |  |
| 17 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 19.8 |  |  |  | 19.8 | 19.8 | 19.8 | top |  |
| 18 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 19.8 |  |  |  | 19.8 | 19.8 | 19.8 | top |  |
| 19 | Wildweave Pants (278389) | 19.8 |  |  |  | 19.8 | 19.3 | 19.6 | top |  |
| 20 | Virtuous Leggings (226956) | 17.5 |  |  | 2.3 | 19.7 | 19.7 | 19.7 | top, guide |  |
| 21 | Skyshroud Leggings (13170) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | top, guide |  |
| 28 | The Postmaster's Trousers (13389) | 11.1 |  |  | 4.5 | 15.5 | 15.5 | 15.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 34 | Dreadmist Leggings (16699) | 9.7 |  |  | 3.5 | 13.2 | 13.2 | 13.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Leggings of Conviction (280915) | 10.5 |  |  | 1.3 | 11.8 | 11.8 | 11.8 | guide: Vestments of Conviction: 3 piece bonus not modelled |  |
| 38 | Necropile Leggings (14632) | 8.1 |  |  | 3.3 | 11.4 | 11.4 | 11.4 | set partner |  |
| 40 | Virtuous Skirt (226946) | 8.8 |  |  | 2.3 | 11.1 | 11.1 | 11.1 | set partner |  |
| 43 | Devout Skirt (16694) | 7.4 |  |  | 3.5 | 10.9 | 10.9 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Leggings of Conviction (273924) | 9.5 |  |  | 1.3 | 10.9 | 10.9 | 10.9 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 46 | Magister's Leggings (16687) | 7.0 |  |  | 3.5 | 10.5 | 10.2 | 10.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Ironweave Pants (22303) | 3.2 |  |  | 4.2 | 7.5 | 7.2 | 7.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (35 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 24.1 |  |  |  | 24.1 | 23.7 | 23.9 | top, current | yes |
| 2 | Virtuous Slippers (226959) | 15.7 |  |  | 2.3 | 17.9 | 17.9 | 17.9 | top, guide |  |
| 3 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top |  |
| 4 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top, guide |  |
| 5 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top |  |
| 6 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 7 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 8 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 9 | Footwraps of Serenity (278455) | 16.4 |  |  |  | 16.4 | 16.4 | 16.5 | top |  |
| 10 | Footpads of Final Judgment (278976) | 15.4 |  |  |  | 15.4 | 15.4 | 15.4 | top, conditional |  |
| 11 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 12 | Treads of Conviction (280921) | 11.6 |  |  | 2.7 | 14.4 | 14.0 | 14.2 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 13 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.0 | 14.0 | top |  |
| 14 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.0 | 14.0 | top |  |
| 15 | Omnicast Boots (11822) | 13.8 |  |  |  | 13.8 | 13.8 | 13.8 | top, guide |  |
| 16 | Footwraps of the Fallen Watch (278254) | 13.7 |  |  |  | 13.7 | 13.7 | 13.7 | top, conditional |  |
| 17 | Black Sandals (254113) | 13.5 |  |  |  | 13.5 | 13.5 | 13.5 | top, guide |  |
| 18 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 19 | Opulent Boots of Shadow Wrath (14285, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 20 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 21 | Dragonrider Boots (18102) | 13.1 |  |  |  | 13.1 | 13.1 | 13.1 | guide |  |
| 22 | Necropile Boots (14631) | 9.6 |  |  | 3.3 | 12.9 | 12.9 | 12.9 | set partner |  |
| 23 | Venomspew Footpads (275606) | 12.8 |  |  |  | 12.8 | 12.9 | 12.8 | guide |  |
| 24 | Treads of Conviction (273923) | 10.0 |  |  | 2.7 | 12.8 | 12.5 | 12.7 | unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 25 | The Postmaster's Treads (13391) | 8.0 |  |  | 4.5 | 12.5 | 12.5 | 12.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 28 | Defiler's Cloth Boots (20159) | 8.8 |  |  | 2.8 | 11.5 | 11.5 | 11.5 | set partner |  |
| 29 | Boots of Conviction (280914) | 10.0 |  |  | 1.3 | 11.3 | 11.3 | 11.4 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 30 | Magister's Boots (16682) | 7.7 |  |  | 3.5 | 11.1 | 11.2 | 11.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Dreadmist Sandals (16704) | 6.9 |  |  | 3.5 | 10.4 | 10.4 | 10.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Boots of Conviction (273927) | 8.3 |  |  | 1.3 | 9.6 | 9.7 | 9.7 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 36 | Virtuous Sandals (226952) | 6.5 |  |  | 2.3 | 8.8 | 8.8 | 8.8 | guide |  |
| 40 | Devout Sandals (16691) | 4.2 |  |  | 3.5 | 7.7 | 7.7 | 7.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Ironweave Boots (22311) | 2.4 |  |  | 4.2 | 6.6 | 6.3 | 6.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Kayser's Boots of Precision (22231) | 5.6 |  |  |  | 5.6 | 5.3 | 5.5 | guide |  |
| 54 | Stormcloth Boots (10039) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | unvalued: set not in the sim |  |

## finger (28 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 19.2 |  |  |  | 19.2 | 19.1 | 19.2 | top, current | yes |
| 2 | Watcher's Signet of Brilliance (275977) | 17.3 |  |  |  | 17.3 | 17.3 | 17.4 | top |  |
| 3 | Don Rodrigo's Band (21563) | 15.9 |  |  |  | 15.9 | 15.8 | 15.9 | top |  |
| 4 | Signet of Darkhallow (278981) | 15.6 |  |  |  | 15.6 | 15.2 | 15.4 | top, current | yes |
| 5 | Don Mauricio's Band of Domination (22433) | 15.0 |  |  |  | 15.0 | 14.9 | 15.1 | top, guide |  |
| 6 | Eye of Orgrimmar (12545) | 14.5 |  |  |  | 14.5 | 14.5 | 14.5 | top, guide |  |
| 7 | Dragonslayer's Signet (18403) | 14.4 |  |  |  | 14.4 | 14.3 | 14.4 | top |  |
| 8 | Tracker's Signet of Brilliance (275973) | 14.3 |  |  |  | 14.3 | 14.3 | 14.4 | top |  |
| 9 | Initiate's Signet of Brilliance (275969) | 13.1 |  |  |  | 13.1 | 13.1 | 13.2 | top |  |
| 10 | The Postmaster's Seal (13392) | 8.3 |  |  | 4.5 | 12.7 | 12.7 | 12.7 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 11 | Ring of Violet Diamonds (278921) | 12.6 |  |  |  | 12.6 | 12.6 | 12.6 | top |  |
| 12 | Maiden's Circle (13001) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top, guide |  |
| 13 | Jereman's Bauble (275738) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top, guide |  |
| 14 | Band of the Damned (276073) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | top, guide |  |
| 15 | Nighthunt Signet (278547) | 9.7 |  |  |  | 9.7 | 9.7 | 9.7 | top |  |
| 16 | Loop of Lingering Echoes (278433) | 9.6 |  |  |  | 9.6 | 9.6 | 9.7 | top, conditional |  |
| 17 | Astraea's Promise (278498) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | top |  |
| 18 | Ring of Feral Hunger (279512) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | top |  |
| 19 | Amalgam's Band (22326) | 9.3 |  |  |  | 9.3 | 9.3 | 9.4 | top |  |
| 20 | Darkened Apotheosis Signet (280213) | 9.3 |  |  |  | 9.3 | 9.3 | 9.3 | top |  |
| 21 | Band of the Bound Wyrm (278395) | 9.2 |  |  |  | 9.2 | 8.8 | 9.0 | conditional |  |
| 32 | Rune Band of Wizardry (22339) | 8.0 |  |  |  | 8.0 | 7.7 | 7.8 | guide |  |
| 34 | Channeler's Ring (272406) | 7.5 |  |  |  | 7.5 | 7.2 | 7.4 | guide |  |
| 75 | Emperor's Seal of Intellect (11934, suffix 384) | 2.4 |  |  |  | 2.4 | 2.4 | 2.4 | guide |  |
| 83 | Ring of Demonic Guile (18314) | 1.7 |  |  |  | 1.7 | 1.4 | 1.5 | guide |  |
| 95 | Warden's Signet of Ferocity (275981) | 0.7 |  |  |  | 0.7 | 0.3 | 0.5 | guide |  |
| 154 | Tarnished Elven Ring (18500) | 0.2 |  |  |  | 0.2 | -0.2 | 0.0 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.2 | 4.6 |  |  | 12.9 | 12.8 | 12.9 | top, conditional |  |
| 2 | Weakness Analyzer (272438) | 10.5 | 1.3 |  |  | 11.8 | 11.8 | 11.8 | top, current | yes |
| 3 | Bolt's Charged Eyeball (280032) | 0.0 | 10.0 |  |  | 10.0 | 10.0 | 10.0 | top, current |  |
| 4 | Jewel of the Guard Captain (270225) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | top, guide |  |
| 5 | Briarwood Reed (12930) | 8.7 |  |  |  | 8.7 | 8.7 | 8.7 | top, guide |  |
| 6 | Chained Essence of Eranikus (10455) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, current |  |
| 7 | Infernal Lasso (219345) | 4.7 | 3.4 |  |  | 8.0 | 8.0 | 8.0 | top, guide |  |
| 8 | Eye of the Beast (13968) | 8.2 | -0.4 |  |  | 7.8 | 7.8 | 7.9 | top, guide |  |
| 9 | Zarla's Snack Pouch (276744) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | top, guide |  |
| 10 | Cannonball Runner (13382) | 0.1 | 6.2 |  |  | 6.3 | 6.1 | 6.2 | top, conditional |  |
| 11 | Prism of Duality (278304) | 0.2 | 5.7 |  |  | 5.9 | 5.5 | 5.7 | top, conditional | yes |
| 12 | Draconic Infused Emblem (22268) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | top, guide |  |
| 13 | Serenity Field (272439) | 4.1 | 0.1 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 15 | Royal Seal of Eldre'Thalas (18469) | 4.1 |  |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 16 | Smokey's Lighter (13171) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top, conditional |  |
| 17 | Uther's Strength (11302) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | top |  |
| 18 | Everlook Delivery Bot (274760) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | top |  |
| 19 | Second Wind (11819) | 2.9 | 0.1 |  |  | 3.0 | 3.0 | 3.0 | top, conditional |  |
| 20 | Everlook Pathcarver (274759) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.8 | top |  |
| 23 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 25 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 32 | Left Tusk of Umbrinoth (278990) | 0.2 |  |  |  | 0.2 | -0.2 | 0.0 | conditional |  |
| 33 | Smolderweb's Eye (13213) | 0.2 |  |  |  | 0.2 | -0.2 | 0.0 | guide |  |
| 34 | Golden Banana (270226) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | conditional |  |
| 35 | Rune of the Guard Captain (19120) | 0.1 |  |  |  | 0.1 | -0.1 | 0.0 | guide |  |
| 39 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 52 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 54 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 74 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 86 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 109 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 111 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 113 | Flamebreak Talisman (280071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 114 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 119 | Burst of Knowledge (11832) | 0.1 | -0.1 |  |  | -0.0 | -0.0 | -0.0 | guide |  |
| 121 | Mindtap Talisman (18371) | 0.0 | -6.4 |  |  | -6.3 | -6.3 | -6.4 | guide |  |

## mainhand (45 of 557 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 77.5 | 3.1 |  |  | 80.6 | 80.5 | 80.7 | top, top two-hand, conditional |  |
| 2 | Key to the Kingdom (228166) | 77.1 |  |  |  | 77.1 | 77.0 | 77.1 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 70.7 |  |  |  | 70.7 | 70.6 | 70.8 | top, top two-hand, guide |  |
| 4 | Astralthorn Dagger (278454) | 61.8 |  |  |  | 61.8 | 61.8 | 61.7 | top, top one-hand, current | yes |
| 5 | Parallax (278671) | 60.4 |  |  |  | 60.4 | 60.8 | 61.6 | top, top two-hand |  |
| 6 | Mindfang (20214) | 59.8 |  |  |  | 59.8 | 59.8 | 59.9 | top, top one-hand, guide |  |
| 7 | Headmaster's Charge (13937) | 53.5 | 3.1 |  |  | 56.6 | 56.6 | 56.6 | top, top two-hand, guide |  |
| 8 | Hand of Edward the Odd (2243) | 54.5 |  |  |  | 54.5 | 54.5 | 54.5 | top, top one-hand |  |
| 9 | Dream's Divide (279513) | 54.1 |  |  |  | 54.1 | 53.7 | 53.9 | top, top one-hand |  |
| 10 | Rod of the Ogre Magi (18534) | 53.8 |  |  |  | 53.8 | 53.7 | 53.8 | top, top two-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 53.8 |  |  |  | 53.8 | 53.8 | 53.8 | top, top two-hand, guide |  |
| 12 | Gallowsbough (278664) | 53.6 |  |  |  | 53.6 | 53.5 | 53.7 | top, top two-hand |  |
| 13 | Stoneflower Staff (18353) | 52.7 |  |  |  | 52.7 | 52.6 | 52.8 | top, top two-hand, guide |  |
| 14 | Blade of the New Moon (18372) | 51.8 |  |  |  | 51.8 | 51.8 | 51.8 | top, top one-hand, guide |  |
| 15 | Scepter of the Unholy (13349) | 51.5 |  |  |  | 51.5 | 51.5 | 51.5 | top, top one-hand, guide |  |
| 16 | Hand of the Zealous (276397) | 51.1 |  |  |  | 51.1 | 51.0 | 51.1 | top, top two-hand |  |
| 17 | Witchblade (13964) | 49.1 |  |  |  | 49.1 | 49.1 | 49.1 | top, top one-hand, guide |  |
| 18 | Grove Subjugator's Blade (287034) | 48.1 |  |  |  | 48.1 | 48.0 | 48.1 | top, top one-hand, guide |  |
| 19 | Whiteout Staff (19101) | 47.8 |  |  |  | 47.8 | 47.8 | 47.8 | top |  |
| 20 | Lord Valthalak's Staff of Command (22335) | 46.0 |  |  |  | 46.0 | 45.7 | 45.9 | top, guide |  |
| 23 | Darkspear Insurgent's Spellblade (272083) | 43.9 |  |  |  | 43.9 | 43.9 | 43.9 | top one-hand |  |
| 27 | Elderwild Construction Hammer (281586) | 41.4 |  |  |  | 41.4 | 41.4 | 41.4 | top one-hand |  |
| 29 | Spire of the Stoneshaper (12532) | 40.6 |  |  |  | 40.6 | 40.6 | 40.6 | unvalued: unmodelled use |  |
| 31 | Mastersmith's Hammer (18048) | 40.1 |  |  |  | 40.1 | 39.8 | 40.0 | guide |  |
| 85 | The Unstoppable Force (19323) | 17.1 |  |  |  | 17.1 | 17.0 | 17.2 | unvalued: unmodelled chance on hit |  |
| 92 | Heartseeker (12783) | 8.2 |  |  |  | 8.2 | 8.2 | 8.3 | guide |  |
| 93 | Bonecrusher (18420) | 8.2 |  |  |  | 8.2 | 8.2 | 8.3 | conditional |  |
| 96 | Deepscar Knucklebreaker (278555) | 4.3 |  |  |  | 4.3 | 4.3 | 4.3 | conditional |  |
| 109 | Abysswalker Greathammer (280206) | 0.8 |  |  |  | 0.8 | 0.9 | 0.9 | conditional |  |
| 114 | Greenhammer (279261) | 0.6 |  |  |  | 0.6 | 0.2 | 0.4 | guide |  |
| 118 | Secare'alas, Edge of Shattering Skies (278461) | 0.5 |  |  |  | 0.5 | 0.1 | 0.3 | conditional |  |
| 126 | Fist of Stone (17733) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled chance on hit |  |
| 140 | Beastbreaker (278222) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | conditional |  |
| 153 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 159 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 161 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 163 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 169 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 173 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 175 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 179 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 195 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 196 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 206 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## offhand (25 of 530 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 14.7 | 16.4 |  |  | 31.1 | 31.1 | 31.1 | top | yes |
| 2 | Book of the Dead (13353) | 11.9 | 16.4 |  |  | 28.3 | 28.3 | 28.3 | top, guide |  |
| 3 | Tome of Shadow Force (19309) | 18.3 |  |  |  | 18.3 | 18.3 | 18.3 | top, current |  |
| 4 | Therazane's Touch (19315) | 16.9 |  |  |  | 16.9 | 16.9 | 16.9 | top |  |
| 5 | Obsidian Bauble (18316) | 14.2 |  |  |  | 14.2 | 14.2 | 14.3 | top, guide |  |
| 6 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 7 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top, guide |  |
| 8 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | top |  |
| 9 | Drakestone of Shadow Wrath (10796, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 10 | Spirit of Aquementas (11904) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top, guide |  |
| 11 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 12 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 13 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 14 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 15 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 16 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 17 | Tome of the Lost (22253) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | top, guide |  |
| 18 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 19 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 20 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 26 | Scepter of Interminable Focus (22329) | 9.6 |  |  |  | 9.6 | 9.3 | 9.5 | guide |  |
| 38 | Penelope's Rose (15805) | 5.8 |  |  |  | 5.8 | 5.8 | 5.8 | guide |  |
| 44 | Testament of Hope (13315) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | unvalued: unmodelled use |  |
| 55 | Lapidis Tankard of Tidesippe (4696) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | guide: unmodelled use |  |
| 57 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |

## ranged (20 of 177 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 2 | Sorrow's Reflection (278667) | 8.9 |  |  |  | 8.9 | 8.9 | 9.0 | top |  |
| 3 | Skul's Ghastly Touch (13396) | 8.2 |  |  |  | 8.2 | 8.2 | 8.2 | top, guide |  |
| 4 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 7.6 |  |  |  | 7.6 | 7.6 | 7.6 | top, guide |  |
| 5 | Bonecreeper Stylus (13938) | 7.2 |  |  |  | 7.2 | 7.2 | 7.2 | top, guide |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 6.6 |  |  |  | 6.6 | 6.6 | 6.6 | top, current | yes |
| 7 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 8 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 9 | Oblivion's Touch (18761) | 6.3 |  |  |  | 6.3 | 6.3 | 6.3 | top, guide |  |
| 10 | Felflick's Fire Flicker (275837) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top, guide |  |
| 11 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 5.8 |  |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 12 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 5.8 |  |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 13 | Lethtendris's Wand (18301) | 5.2 |  |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 14 | Greater Eternal Wand (249237) | 5.2 |  |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 15 | Wand of Pale Light (278305) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 16 | Tidesong Wand (276735) | 4.8 |  |  |  | 4.8 | 4.8 | 4.9 | top |  |
| 17 | Lesser Eternal Wand (249232) | 4.7 |  |  |  | 4.7 | 4.7 | 4.7 | top |  |
| 18 | Sparklance Wand (280031) | 4.1 |  |  |  | 4.1 | 4.1 | 4.2 | top |  |
| 19 | Torch of Light (279246) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | top, guide |  |
| 20 | Noxious Shooter (17745) | 3.1 |  |  |  | 3.1 | 3.1 | 3.1 | top |  |

