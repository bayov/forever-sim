# Shortlist: shadow

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `e57f929e976c2e867e75`, in 33s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 8.2% (below 17% spell hit).

Final set: spell hit 8.2% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 8.2144, Hit 3.7172, SpellPenetration 1.3920, SpellPower 0.5843, ShadowPower 0.5843, SpellDamage 0.5843
- below 17% spell hit: Crit 8.4011, SpellPenetration 1.3903, SpellPower 0.5917, ShadowPower 0.5917, SpellDamage 0.5917, SpellHaste -0.3982
- above 17% spell hit: Crit 8.3914, SpellPenetration 1.3905, SpellPower 0.5918, ShadowPower 0.5918, SpellDamage 0.5918, SpellHaste -0.4455

## head (38 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tempestwing Circlet (278280) | 29.0 |  |  |  | 29.0 | 29.6 | 29.6 | top |  |
| 2 | Virtuous Cowl (226957) | 26.8 |  |  | 2.3 | 29.1 | 29.6 | 29.6 | top, guide |  |
| 3 | Crown of the Hollow Queen (278615) | 28.4 |  |  |  | 28.4 | 25.1 | 25.0 | top, current |  |
| 4 | Crown of Conviction (280924) | 24.8 |  |  | 3.4 | 28.2 | 23.8 | 23.8 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 5 | Hood of Twisted Renewal (278247) | 25.8 |  |  |  | 25.8 | 26.4 | 26.4 | top |  |
| 6 | Shawl of the Seventh Vision (279484) | 26.3 |  |  |  | 26.3 | 23.0 | 22.9 | top |  |
| 7 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 24.0 |  |  |  | 24.0 | 24.3 | 24.3 | top |  |
| 8 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 9 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top, guide |  |
| 10 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 11 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 12 | Spellweaver's Turban (22267) | 23.0 |  |  |  | 23.0 | 19.7 | 19.6 | top, guide |  |
| 13 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top |  |
| 14 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top |  |
| 15 | Premier Warlord's Satin Cowl (272575) | 19.1 |  |  | 2.4 | 21.5 | 21.9 | 21.9 | top, unvalued: Warlord's Raiment: 3 piece bonus not modelled |  |
| 16 | Circlet of Preserved Moments (278940) | 21.1 |  |  |  | 21.1 | 21.4 | 21.5 | top |  |
| 17 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.3 | 21.3 | top |  |
| 18 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.3 | 21.3 | top |  |
| 19 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.3 | 21.3 | top |  |
| 20 | Cap of the Scarlet Savant (12752) | 20.4 |  |  |  | 20.4 | 20.8 | 20.9 | top |  |
| 21 | Virtuous Crown (226947) | 18.0 |  |  | 2.3 | 20.2 | 20.6 | 20.6 | top |  |
| 22 | Crimson Felt Hat (18727) | 19.4 |  |  |  | 19.4 | 19.7 | 19.7 | guide |  |
| 24 | Felcloth Hood (14111) | 19.1 |  |  |  | 19.1 | 19.4 | 19.4 | guide |  |
| 25 | Brewmancer Nightcap (276877) | 18.6 |  |  |  | 18.6 | 18.9 | 18.9 | guide |  |
| 28 | The Postmaster's Band (13390) | 13.1 |  |  | 4.5 | 17.6 | 17.8 | 17.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 30 | Premier Satin Cowl (272562) | 9.7 |  |  | 6.7 | 16.4 | 16.6 | 16.6 | set partner |  |
| 31 | Dreadmist Mask (16698) | 12.4 |  |  | 3.5 | 15.9 | 16.1 | 16.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Cowl of Dark Ambition (280072) | 15.5 |  |  |  | 15.5 | 15.7 | 15.7 | guide |  |
| 34 | Magister's Crown (16686) | 11.6 |  |  | 3.5 | 15.1 | 15.3 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ironweave Cowl (22302) | 9.7 |  |  | 4.1 | 13.8 | 14.0 | 14.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Halo of Conviction (280918) | 12.3 |  |  | 1.3 | 13.7 | 13.9 | 13.9 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 44 | Devout Crown (16693) | 8.4 |  |  | 3.5 | 11.9 | 12.1 | 12.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Sylvan Crown (22757) | 10.9 |  |  |  | 10.9 | 11.0 | 11.0 | guide |  |
| 50 | Mooncloth Circlet (14140) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | guide |  |
| 57 | Crown of Caer Darrow (13986) | 5.7 |  |  |  | 5.7 | 5.8 | 5.8 | guide |  |
| 59 | Halo of Transcendence (16921) | 5.0 |  |  |  | 5.0 | 5.1 | 5.2 | unvalued: Vestments of Transcendence: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 392 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shockseed Amulet (278546) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top, current |  |
| 2 | King's Covenant (278495) | 20.8 |  |  |  | 20.8 | 17.1 | 17.0 | top |  |
| 3 | Whisperchain Amulet (278453) | 13.3 |  |  |  | 13.3 | 13.6 | 13.6 | top |  |
| 4 | Dark Advisor's Pendant (18691) | 13.3 |  |  |  | 13.3 | 13.5 | 13.5 | top, guide |  |
| 5 | Orb of the Darkmoon (19426) | 13.3 |  |  |  | 13.3 | 13.4 | 13.4 | top, guide |  |
| 6 | Locket of Forbidden Love (279498) | 12.7 |  |  |  | 12.7 | 13.0 | 13.0 | top |  |
| 7 | Emberfury Talisman (12929) | 12.0 |  |  |  | 12.0 | 12.2 | 12.2 | top |  |
| 8 | Onyxia Tooth Pendant (18404) | 12.2 |  |  |  | 12.2 | 8.8 | 8.7 | top |  |
| 9 | Tempest Talisman (18317) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 10 | Nacreous Shell Necklace (22403) | 10.5 |  |  |  | 10.5 | 7.0 | 6.9 | top, guide |  |
| 11 | Lady Maye's Pendant (14558) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top, guide |  |
| 12 | Beads of Ogre Mojo (22149) | 9.8 |  |  |  | 9.8 | 9.9 | 9.9 | top |  |
| 13 | Seed of Unreason (278271) | 9.7 |  |  |  | 9.7 | 9.9 | 9.9 | top |  |
| 14 | Anastari Heirloom (18728) | 9.7 |  |  |  | 9.7 | 9.8 | 9.8 | top |  |
| 15 | Umbrinoth's Heart (278913) | 9.6 |  |  |  | 9.6 | 9.8 | 9.8 | top |  |
| 16 | Conqueror's Pendant (270126) | 9.0 |  |  |  | 9.0 | 9.1 | 9.1 | top |  |
| 17 | Archlight Talisman (15856) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 18 | Eskhandar's Collar (18205) | 8.6 |  |  |  | 8.6 | 8.8 | 8.8 | top |  |
| 19 | Riptide Pendant (278933) | 8.6 |  |  |  | 8.6 | 8.8 | 8.8 | top |  |
| 20 | Demon Worshipper's Necklace (287035) | 8.5 |  |  |  | 8.5 | 8.6 | 8.7 | top, conditional |  |
| 21 | Illegible Dogtags (274384) | 8.4 |  |  |  | 8.4 | 8.5 | 8.5 | top |  |
| 28 | Courier's Clasp (279833) | 6.3 |  |  |  | 6.3 | 6.4 | 6.4 | conditional |  |
| 29 | Hunter's Trophy (278980) | 6.3 |  |  |  | 6.3 | 0.5 | 0.4 | conditional |  |
| 30 | Star of Mystaria (12103) | 6.2 |  |  |  | 6.2 | 1.5 | 1.4 | guide |  |
| 84 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 87 | Drakefire Amulet (16309) | 0.3 |  |  |  | 0.3 | 0.4 | 0.4 | guide |  |
| 92 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |
| 111 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (33 of 359 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 29.4 |  |  |  | 29.4 | 24.3 | 24.2 | top, current |  |
| 2 | Rugged Mantle of the Timbermaw (227808) | 26.4 |  |  |  | 26.4 | 26.8 | 26.8 | top, guide |  |
| 3 | Dreamless Sky Epaulets (278441) | 20.9 |  |  |  | 20.9 | 16.1 | 16.0 | top |  |
| 4 | Mantle of the Timbermaw (19050) | 20.2 |  |  |  | 20.2 | 20.6 | 20.6 | top, guide |  |
| 5 | Mantle of Conviction (280923) | 16.4 |  |  | 3.4 | 19.9 | 16.1 | 16.1 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Virtuous Epaulets (226955) | 17.1 |  |  | 2.3 | 19.4 | 16.0 | 15.9 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 18.6 |  |  |  | 18.6 | 19.0 | 19.0 | top |  |
| 8 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 9 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top, guide |  |
| 10 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 11 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 12 | Mantle of Conviction (273922) | 14.1 |  |  | 3.4 | 17.6 | 14.5 | 14.5 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 13 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 14 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 15 | Premier Satin Shoulderpads (272565) | 9.0 |  |  | 6.7 | 15.7 | 15.9 | 15.9 | top |  |
| 16 | Felcloth Shoulders (14112) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top, guide |  |
| 17 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top |  |
| 18 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top |  |
| 19 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top |  |
| 20 | Shroud of the Nathrezim (18720) | 14.9 |  |  |  | 14.9 | 15.2 | 15.2 | top, guide |  |
| 21 | Premier General's Satin Mantle (272574) | 12.5 |  |  | 2.4 | 14.9 | 15.1 | 15.1 | top, unvalued: Warlord's Raiment: 3 piece bonus not modelled |  |
| 22 | Argent Shoulders (19059) | 14.6 |  |  |  | 14.6 | 14.8 | 14.8 | guide |  |
| 23 | Burial Shawl (18681) | 14.4 |  |  |  | 14.4 | 14.6 | 14.6 | guide |  |
| 27 | Defiler's Epaulets (20176) | 10.4 |  |  | 2.9 | 13.3 | 13.4 | 13.5 | set partner |  |
| 29 | Dreadmist Mantle (16701) | 9.3 |  |  | 3.5 | 12.8 | 13.0 | 13.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Magister's Mantle (16689) | 8.4 |  |  | 3.5 | 11.9 | 12.1 | 12.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Ironweave Mantle (22305) | 7.6 |  |  | 4.1 | 11.7 | 11.9 | 11.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Necropile Mantle (14633) | 7.6 |  |  | 3.6 | 11.3 | 11.4 | 11.4 | set partner |  |
| 37 | Pauldrons of Conviction (280917) | 9.7 |  |  | 1.3 | 11.1 | 11.2 | 11.2 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 40 | Pauldrons of Conviction (273926) | 8.7 |  |  | 1.3 | 10.1 | 10.2 | 10.2 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 44 | Devout Mantle (16695) | 5.9 |  |  | 3.5 | 9.4 | 9.5 | 9.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Virtuous Mantle (226951) | 6.6 |  |  | 2.3 | 8.9 | 9.0 | 9.0 | guide |  |
| 67 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 943 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 20.3 |  |  |  | 20.3 | 16.8 | 16.7 | top, current |  |
| 2 | Drape of the Black March (278917) | 18.8 |  |  |  | 18.8 | 19.2 | 19.2 | top |  |
| 3 | Fel Cape (279269) | 17.5 |  |  |  | 17.5 | 17.9 | 17.9 | top, guide |  |
| 4 | Astral Veil (278539) | 17.1 |  |  |  | 17.1 | 13.3 | 13.3 | top |  |
| 5 | Sapphiron Drape (17078) | 16.7 |  |  |  | 16.7 | 17.0 | 17.0 | top |  |
| 6 | Arcanoweave Cloak (272411) | 14.3 |  |  |  | 14.3 | 10.9 | 10.8 | top, guide |  |
| 7 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.5 | 12.5 | top, guide |  |
| 8 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 9 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top, guide |  |
| 10 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 11 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 12 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 13 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 14 | Eskhandar's Pelt (18204) | 12.3 |  |  |  | 12.3 | 8.9 | 8.8 | top, conditional |  |
| 15 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 16 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 17 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 18 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 19 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 20 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 21 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 27 | Bonecaster's Cape of Shadow Wrath (14300, suffix 1849) | 11.1 |  |  |  | 11.1 | 11.2 | 11.2 | top |  |
| 32 | Hide of the Wild (18510) | 10.1 |  |  |  | 10.1 | 10.2 | 10.2 | guide |  |
| 38 | Heliotrope Cloak (18496) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | guide |  |
| 39 | Spritecaster Cape (11623) | 9.3 |  |  |  | 9.3 | 9.5 | 9.5 | guide |  |
| 40 | Shroud of the Exile (15421) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | guide |  |
| 41 | Amplifying Cloak (18350) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | guide |  |
| 44 | Chromatic Cloak (18509) | 8.6 |  |  |  | 8.6 | 8.8 | 8.8 | guide |  |

## chest (38 of 843 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vest of Unshackled Beasts (278541) | 28.6 |  |  |  | 28.6 | 28.9 | 29.0 | top, current |  |
| 2 | Garb of Conviction (280919) | 24.6 |  |  | 3.4 | 28.0 | 21.4 | 21.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Robe of Withered Boughs (278236) | 27.3 |  |  |  | 27.3 | 20.3 | 20.1 | top |  |
| 4 | Darlissa's Embrace (278964) | 26.5 |  |  |  | 26.5 | 26.8 | 26.8 | top |  |
| 5 | Robe of Winter Night (14136) | 25.3 |  |  |  | 25.3 | 25.6 | 25.7 | top, guide |  |
| 6 | Alanna's Embrace (13314) | 24.3 |  |  |  | 24.3 | 24.6 | 24.6 | top, guide |  |
| 7 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 24.0 |  |  |  | 24.0 | 24.3 | 24.3 | top |  |
| 8 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 24.0 |  |  |  | 24.0 | 24.3 | 24.3 | top |  |
| 9 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 24.0 |  |  |  | 24.0 | 24.3 | 24.3 | top, guide |  |
| 10 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 24.0 |  |  |  | 24.0 | 24.3 | 24.3 | top |  |
| 11 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 24.0 |  |  |  | 24.0 | 24.3 | 24.3 | top |  |
| 12 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 24.0 |  |  |  | 24.0 | 24.3 | 24.3 | top |  |
| 13 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 14 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 15 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 16 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 17 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 18 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 19 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top |  |
| 20 | Councillor's Tunic of Shadow Wrath (10104, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top |  |
| 23 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top |  |
| 24 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top |  |
| 25 | Felcloth Robe (14106) | 21.3 |  |  |  | 21.3 | 21.6 | 21.6 | guide |  |
| 26 | Robes of Conviction (280912) | 19.8 |  |  | 1.3 | 21.1 | 21.5 | 21.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 27 | Virtuous Gown (226960) | 18.7 |  |  | 2.3 | 21.0 | 21.3 | 21.3 | guide |  |
| 34 | Virtuous Robe (226945) | 18.4 |  |  | 2.3 | 20.6 | 21.0 | 21.0 | set partner |  |
| 39 | Premier Warlord's Satin Robes (272576) | 16.8 |  |  | 2.4 | 19.1 | 19.4 | 19.5 | unvalued: Warlord's Raiment: 3 piece bonus not modelled |  |
| 40 | Robes of Dark Summons (280057) | 19.4 |  |  |  | 19.4 | 13.1 | 12.9 | guide |  |
| 41 | The Postmaster's Tunic (13388) | 14.2 |  |  | 4.5 | 18.7 | 18.9 | 18.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 42 | Robe of Everlasting Night (18385) | 18.3 |  |  |  | 18.3 | 18.5 | 18.5 | guide |  |
| 47 | Premier Satin Vestments (272564) | 10.8 |  |  | 6.7 | 17.6 | 17.8 | 17.8 | set partner |  |
| 50 | Magister's Robes (16688) | 11.8 |  |  | 3.5 | 15.3 | 15.5 | 15.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Truefaith Vestments (14154) | 15.1 |  |  |  | 15.1 | 15.4 | 15.4 | guide |  |
| 52 | Necropile Robe (14626) | 11.5 |  |  | 3.6 | 15.1 | 15.3 | 15.3 | set partner |  |
| 58 | Devout Robe (16690) | 8.4 |  |  | 3.5 | 11.9 | 12.1 | 12.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Dreadmist Robe (16700) | 8.3 |  |  | 3.5 | 11.8 | 11.9 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Ironweave Robe (22301) | 7.4 |  |  | 4.1 | 11.5 | 11.6 | 11.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (30 of 314 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 17.1 |  |  |  | 17.1 | 17.3 | 17.3 | top, current |  |
| 2 | Dryad's Wrist Bindings (19595) | 14.4 |  |  |  | 14.4 | 14.6 | 14.7 | top |  |
| 3 | Dryad's Wrist Bindings (19596) | 12.9 |  |  |  | 12.9 | 13.1 | 13.1 | top, guide |  |
| 4 | Moonwake Bands (278210) | 12.9 |  |  |  | 12.9 | 9.4 | 9.3 | top |  |
| 5 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 6 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 7 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top, guide |  |
| 8 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 9 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top, guide |  |
| 10 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 11 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 12 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 13 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 11.1 |  |  |  | 11.1 | 11.2 | 11.2 | top |  |
| 14 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 11.1 |  |  |  | 11.1 | 11.2 | 11.2 | top |  |
| 15 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 11.1 |  |  |  | 11.1 | 11.2 | 11.2 | top |  |
| 16 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 9.9 |  |  |  | 9.9 | 10.1 | 10.1 | top |  |
| 17 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 9.9 |  |  |  | 9.9 | 10.1 | 10.1 | top |  |
| 18 | Premier Legionnaire's Satin Bracers (272571) | 9.3 |  |  |  | 9.3 | 9.5 | 9.5 | top |  |
| 19 | Necropile Cuffs (14629) | 5.7 |  |  | 3.6 | 9.3 | 9.4 | 9.4 | top |  |
| 20 | Virtuous Wraps (226953) | 6.7 |  |  | 2.3 | 9.0 | 9.1 | 9.1 | top, guide |  |
| 21 | Netherpearl Cuffs (254067) | 9.0 |  |  |  | 9.0 | 9.1 | 9.1 | guide |  |
| 22 | Sublime Wristguards (18497) | 8.8 |  |  |  | 8.8 | 9.0 | 9.0 | guide |  |
| 24 | Magister's Bindings (16683) | 5.1 |  |  | 3.5 | 8.6 | 8.7 | 8.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Dreadmist Bracers (16703) | 5.0 |  |  | 3.5 | 8.5 | 8.6 | 8.7 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Runecloth Cuffs (254123) | 8.0 |  |  |  | 8.0 | 8.1 | 8.2 | guide |  |
| 28 | Ironweave Bracers (22313) | 3.6 |  |  | 4.1 | 7.8 | 6.0 | 6.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Virtuous Bracers (226949) | 5.3 |  |  | 2.3 | 7.5 | 7.6 | 7.6 | guide |  |
| 30 | Devout Bracers (16697) | 3.9 |  |  | 3.5 | 7.4 | 7.5 | 7.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Shallow Bindings (275390) | 6.7 |  |  |  | 6.7 | 6.8 | 6.8 | guide |  |
| 34 | Manacle Cuffs (11962) | 6.5 |  |  |  | 6.5 | 6.6 | 6.6 | guide |  |

## hands (30 of 369 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 29.5 |  |  |  | 29.5 | 30.0 | 30.0 | top, current |  |
| 2 | Gloves of Conviction (280920) | 19.8 |  |  | 3.4 | 23.2 | 23.4 | 23.4 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Grips of Tortured Worlds (278923) | 22.9 |  |  |  | 22.9 | 23.4 | 23.4 | top |  |
| 4 | Mirewoven Mitts (278413) | 22.0 |  |  |  | 22.0 | 17.9 | 17.9 | top |  |
| 5 | Felcloth Gloves (18407) | 19.6 |  |  |  | 19.6 | 19.9 | 19.9 | top, guide |  |
| 6 | Gloves of Conviction (273921) | 15.7 |  |  | 3.4 | 19.1 | 19.3 | 19.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 7 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top, guide |  |
| 8 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 9 | Gloves of Flourishing Grace (278407) | 17.1 |  |  |  | 17.1 | 17.5 | 17.5 | top |  |
| 10 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 11 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 12 | Sandworm Skin Gloves (20716) | 16.9 |  |  |  | 16.9 | 17.1 | 17.1 | top |  |
| 13 | Virtuous Hands (226958) | 13.6 |  |  | 2.3 | 15.9 | 16.1 | 16.1 | top, guide |  |
| 14 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 15.8 |  |  |  | 15.8 | 16.0 | 16.0 | top |  |
| 15 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 15.8 |  |  |  | 15.8 | 16.0 | 16.0 | top |  |
| 16 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top |  |
| 17 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top |  |
| 18 | Hands of Power (13253) | 14.9 |  |  |  | 14.9 | 15.1 | 15.1 | top, guide |  |
| 19 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.2 | 14.2 | top |  |
| 20 | Premier Satin Gloves (272569) | 7.3 |  |  | 6.7 | 14.0 | 14.1 | 14.1 | top |  |
| 21 | Premier Champion's Satin Gloves (272572) | 11.5 |  |  | 2.4 | 13.9 | 14.1 | 14.1 | unvalued: Warlord's Raiment: 3 piece bonus not modelled |  |
| 25 | Black Gloves (254101) | 13.0 |  |  |  | 13.0 | 13.2 | 13.3 | guide |  |
| 29 | Mana Shaping Handwraps (22256) | 11.4 |  |  |  | 11.4 | 11.6 | 11.6 | guide |  |
| 32 | Ironweave Gloves (22304) | 6.5 |  |  | 4.1 | 10.7 | 10.7 | 10.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Magister's Gloves (16684) | 6.7 |  |  | 3.5 | 10.2 | 10.3 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Handguards of Conviction (280913) | 8.1 |  |  | 1.3 | 9.5 | 9.6 | 9.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 42 | Virtuous Mitts (226950) | 6.8 |  |  | 2.3 | 9.1 | 9.2 | 9.2 | set partner |  |
| 43 | Dreadmist Wraps (16705) | 5.7 |  |  | 3.5 | 9.2 | 5.6 | 5.5 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Devout Gloves (16692) | 4.9 |  |  | 3.5 | 8.4 | 8.4 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Handguards of Conviction (273925) | 6.0 |  |  | 1.3 | 7.3 | 7.4 | 7.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |

## waist (30 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of the Archmage (18405) | 22.8 |  |  |  | 22.8 | 23.2 | 23.2 | top, current |  |
| 2 | Knowledge of the Timbermaw (228190) | 21.8 |  |  |  | 21.8 | 18.5 | 18.4 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 17.6 |  |  | 2.9 | 20.5 | 20.8 | 20.8 | top |  |
| 4 | Cincture of Possession (278428) | 18.5 |  |  |  | 18.5 | 18.7 | 18.7 | top |  |
| 5 | Defiance Waistcord (278986) | 17.0 |  |  |  | 17.0 | 17.3 | 17.4 | top |  |
| 6 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 7 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top, guide |  |
| 8 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 9 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 15.8 |  |  |  | 15.8 | 16.0 | 16.0 | top |  |
| 10 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 15.8 |  |  |  | 15.8 | 16.0 | 16.0 | top |  |
| 11 | Magician's Cord (272393) | 15.4 |  |  |  | 15.4 | 15.6 | 15.7 | top, guide |  |
| 12 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top |  |
| 13 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top |  |
| 14 | Defiler's Cloth Girdle (20165) | 14.5 |  |  |  | 14.5 | 14.8 | 14.8 | top |  |
| 15 | Webwoven Sash (278659) | 14.4 |  |  |  | 14.4 | 11.0 | 10.9 | top, conditional |  |
| 16 | Belt of Restorative Gales (278272) | 14.1 |  |  |  | 14.1 | 14.3 | 14.4 | top |  |
| 17 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.2 | 14.2 | top |  |
| 18 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.2 | 14.2 | top |  |
| 19 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.6 | 13.6 | top |  |
| 20 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.6 | 13.6 | top |  |
| 21 | Black Waistcord (254087) | 13.0 |  |  |  | 13.0 | 13.2 | 13.2 | top, guide |  |
| 22 | Dreadmist Belt (16702) | 9.3 |  |  | 3.5 | 12.8 | 12.9 | 12.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Magister's Belt (16685) | 9.0 |  |  | 3.5 | 12.5 | 12.7 | 12.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Ban'thok Sash (11662) | 12.7 |  |  |  | 12.7 | 9.2 | 9.1 | guide |  |
| 27 | Virtuous Cord (226954) | 9.1 |  |  | 2.3 | 11.3 | 11.5 | 11.5 | guide |  |
| 29 | Ironweave Belt (22306) | 6.5 |  |  | 4.1 | 10.7 | 10.7 | 10.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Thuzadin Sash (18740) | 9.3 |  |  |  | 9.3 | 9.5 | 9.5 | guide |  |
| 36 | Devout Belt (16696) | 5.7 |  |  | 3.5 | 9.2 | 9.3 | 9.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Virtuous Belt (226948) | 6.6 |  |  | 2.3 | 8.9 | 9.0 | 9.1 | set partner |  |
| 38 | Wisdom of the Timbermaw (19047) | 8.7 |  |  |  | 8.7 | 8.8 | 8.9 | guide |  |

## legs (31 of 400 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 38.5 |  |  |  | 38.5 | 35.4 | 35.3 | top, current |  |
| 2 | Dreadspun Legwraps (278934) | 28.4 |  |  |  | 28.4 | 23.3 | 23.2 | top |  |
| 3 | Pants of Conviction (280922) | 23.7 |  |  | 3.4 | 27.1 | 27.6 | 27.6 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 4 | Wildweave Pants (278389) | 25.7 |  |  |  | 25.7 | 20.3 | 20.1 | top |  |
| 5 | Moonscribe Trousers (278520) | 24.6 |  |  |  | 24.6 | 21.3 | 21.3 | top |  |
| 6 | Pants of Conviction (273920) | 20.6 |  |  | 3.4 | 24.0 | 24.4 | 24.5 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 7 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 8 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top, guide |  |
| 9 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 23.4 |  |  |  | 23.4 | 23.7 | 23.7 | top |  |
| 10 | Leggings of Torment (22342) | 23.0 |  |  |  | 23.0 | 23.3 | 23.4 | top, guide |  |
| 11 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 22.8 |  |  |  | 22.8 | 23.1 | 23.1 | top |  |
| 12 | Premier General's Satin Leggings (272577) | 19.5 |  |  | 2.4 | 21.8 | 22.2 | 22.2 | top, unvalued: Warlord's Raiment: 3 piece bonus not modelled |  |
| 13 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top |  |
| 14 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 21.6 |  |  |  | 21.6 | 21.9 | 21.9 | top |  |
| 15 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.3 | 21.3 | top |  |
| 16 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 21.0 |  |  |  | 21.0 | 21.3 | 21.3 | top |  |
| 17 | Legwraps of Gathering Flame (278970) | 20.6 |  |  |  | 20.6 | 21.0 | 21.0 | top |  |
| 18 | Outrider's Silk Leggings (22747) | 20.2 |  |  |  | 20.2 | 20.5 | 20.6 | top |  |
| 19 | Virtuous Leggings (226956) | 17.7 |  |  | 2.3 | 19.9 | 20.2 | 20.2 | top, guide |  |
| 20 | Skyshroud Leggings (13170) | 19.8 |  |  |  | 19.8 | 20.1 | 20.1 | top, guide |  |
| 22 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 19.9 |  |  |  | 19.9 | 20.1 | 20.1 | top |  |
| 26 | Premier Satin Trousers (272563) | 11.1 |  |  | 6.7 | 17.8 | 18.0 | 18.1 | set partner |  |
| 30 | The Postmaster's Trousers (13389) | 11.3 |  |  | 4.5 | 15.7 | 15.9 | 16.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 35 | Magister's Leggings (16687) | 10.3 |  |  | 3.5 | 13.8 | 10.7 | 10.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Dreadmist Leggings (16699) | 9.8 |  |  | 3.5 | 13.3 | 13.5 | 13.5 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Leggings of Conviction (280915) | 10.7 |  |  | 1.3 | 12.0 | 12.2 | 12.2 | guide: Vestments of Conviction: 3 piece bonus not modelled |  |
| 42 | Necropile Leggings (14632) | 8.3 |  |  | 3.6 | 11.9 | 12.1 | 12.1 | set partner |  |
| 45 | Virtuous Skirt (226946) | 9.0 |  |  | 2.3 | 11.2 | 11.4 | 11.4 | set partner |  |
| 48 | Leggings of Conviction (273924) | 9.7 |  |  | 1.3 | 11.0 | 11.2 | 11.2 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 49 | Devout Skirt (16694) | 7.6 |  |  | 3.5 | 11.1 | 11.2 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Ironweave Pants (22303) | 6.9 |  |  | 4.1 | 11.1 | 7.6 | 7.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (34 of 375 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 28.9 |  |  |  | 28.9 | 24.5 | 24.4 | top, current |  |
| 2 | Treads of Conviction (280921) | 15.3 |  |  | 3.4 | 18.8 | 15.3 | 15.3 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Virtuous Slippers (226959) | 15.8 |  |  | 2.3 | 18.1 | 18.3 | 18.4 | top, guide |  |
| 4 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 5 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top, guide |  |
| 6 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 17.5 |  |  |  | 17.5 | 17.8 | 17.8 | top |  |
| 7 | Premier Satin Boots (272568) | 10.6 |  |  | 6.7 | 17.3 | 17.5 | 17.5 | top |  |
| 8 | Premier Centurion's Satin Boots (272570) | 14.7 |  |  | 2.4 | 17.1 | 17.3 | 17.3 | top, unvalued: Warlord's Raiment: 3 piece bonus not modelled |  |
| 9 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 10 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 11 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 12 | Footwraps of Serenity (278455) | 16.5 |  |  |  | 16.5 | 16.8 | 16.8 | top |  |
| 13 | Treads of Conviction (273923) | 13.4 |  |  | 3.4 | 16.8 | 13.7 | 13.7 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 14 | Footpads of Final Judgment (278976) | 15.6 |  |  |  | 15.6 | 15.8 | 15.9 | top, conditional |  |
| 15 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 15.2 |  |  |  | 15.2 | 15.4 | 15.4 | top |  |
| 16 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.2 | 14.2 | top |  |
| 17 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 14.0 |  |  |  | 14.0 | 14.2 | 14.2 | top |  |
| 18 | Footwraps of the Fallen Watch (278254) | 13.9 |  |  |  | 13.9 | 14.1 | 14.1 | top, conditional |  |
| 19 | Omnicast Boots (11822) | 13.9 |  |  |  | 13.9 | 14.1 | 14.1 | top, guide |  |
| 20 | Black Sandals (254113) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top, guide |  |
| 24 | Necropile Boots (14631) | 9.7 |  |  | 3.6 | 13.4 | 13.5 | 13.5 | set partner |  |
| 25 | Dragonrider Boots (18102) | 13.2 |  |  |  | 13.2 | 13.4 | 13.5 | guide |  |
| 26 | Venomspew Footpads (275606) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | guide |  |
| 27 | The Postmaster's Treads (13391) | 8.2 |  |  | 4.5 | 12.6 | 12.8 | 12.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 30 | Defiler's Cloth Boots (20159) | 8.8 |  |  | 2.9 | 11.7 | 11.9 | 11.9 | set partner |  |
| 31 | Boots of Conviction (280914) | 10.2 |  |  | 1.3 | 11.6 | 11.7 | 11.8 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 32 | Magister's Boots (16682) | 7.8 |  |  | 3.5 | 11.3 | 11.4 | 11.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Dreadmist Sandals (16704) | 7.0 |  |  | 3.5 | 10.5 | 10.6 | 10.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Ironweave Boots (22311) | 6.1 |  |  | 4.1 | 10.2 | 6.7 | 6.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Boots of Conviction (273927) | 8.5 |  |  | 1.3 | 9.8 | 10.0 | 10.0 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 40 | Kayser's Boots of Precision (22231) | 9.3 |  |  |  | 9.3 | 5.8 | 5.7 | guide |  |
| 41 | Virtuous Sandals (226952) | 6.6 |  |  | 2.3 | 8.9 | 9.0 | 9.0 | guide |  |
| 46 | Devout Sandals (16691) | 4.3 |  |  | 3.5 | 7.8 | 7.9 | 7.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Stormcloth Boots (10039) | 5.0 |  |  |  | 5.0 | 5.1 | 5.1 | unvalued: set not in the sim |  |

## finger (30 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 19.7 |  |  |  | 19.7 | 15.5 | 15.5 | top, current |  |
| 2 | Warden's Signet of Brilliance (275982) | 19.2 |  |  |  | 19.2 | 19.5 | 19.5 | top, current |  |
| 3 | Watcher's Signet of Brilliance (275977) | 17.3 |  |  |  | 17.3 | 17.6 | 17.6 | top |  |
| 4 | Don Rodrigo's Band (21563) | 15.4 |  |  |  | 15.4 | 15.6 | 15.6 | top |  |
| 5 | Don Mauricio's Band of Domination (22433) | 15.0 |  |  |  | 15.0 | 15.3 | 15.3 | top, guide |  |
| 6 | Dragonslayer's Signet (18403) | 14.4 |  |  |  | 14.4 | 14.7 | 14.8 | top |  |
| 7 | Tracker's Signet of Brilliance (275973) | 14.3 |  |  |  | 14.3 | 14.6 | 14.6 | top |  |
| 8 | Eye of Orgrimmar (12545) | 14.4 |  |  |  | 14.4 | 14.6 | 14.6 | top, guide |  |
| 9 | Band of the Bound Wyrm (278395) | 13.9 |  |  |  | 13.9 | 9.3 | 9.2 | top, conditional |  |
| 10 | Initiate's Signet of Brilliance (275969) | 13.1 |  |  |  | 13.1 | 13.4 | 13.3 | top |  |
| 11 | The Postmaster's Seal (13392) | 8.3 |  |  | 4.5 | 12.8 | 12.9 | 12.9 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 12 | Ring of Violet Diamonds (278921) | 12.7 |  |  |  | 12.7 | 12.9 | 12.9 | top |  |
| 13 | Don Julio's Band (19325) | 12.3 |  |  |  | 12.3 | 8.9 | 8.8 | top |  |
| 14 | Maiden's Circle (13001) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top, guide |  |
| 15 | Rune Band of Wizardry (22339) | 11.6 |  |  |  | 11.6 | 8.0 | 7.9 | top, guide |  |
| 16 | Ring of Last Light (278311) | 11.5 |  |  |  | 11.5 | 8.8 | 8.8 | top |  |
| 17 | Channeler's Ring (272406) | 11.2 |  |  |  | 11.2 | 7.7 | 7.6 | top, guide |  |
| 18 | Jereman's Bauble (275738) | 10.5 |  |  |  | 10.5 | 10.7 | 10.7 | top, guide |  |
| 19 | Band of the Damned (276073) | 10.5 |  |  |  | 10.5 | 10.7 | 10.7 | top, guide |  |
| 20 | Nighthunt Signet (278547) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 21 | Astraea's Promise (278498) | 9.7 |  |  |  | 9.7 | 9.9 | 9.9 | top |  |
| 22 | Loop of Lingering Echoes (278433) | 9.7 |  |  |  | 9.7 | 9.9 | 9.9 | top, conditional |  |
| 23 | Ring of Feral Hunger (279512) | 9.6 |  |  |  | 9.6 | 9.8 | 9.8 | top |  |
| 24 | Amalgam's Band (22326) | 9.4 |  |  |  | 9.4 | 9.6 | 9.6 | top |  |
| 25 | Darkened Apotheosis Signet (280213) | 9.4 |  |  |  | 9.4 | 9.5 | 9.5 | top |  |
| 52 | Ring of Demonic Guile (18314) | 5.3 |  |  |  | 5.3 | 1.8 | 1.7 | guide |  |
| 70 | Warden's Signet of Ferocity (275981) | 4.2 |  |  |  | 4.2 | 0.6 | 0.5 | guide |  |
| 83 | Tarnished Elven Ring (18500) | 3.7 |  |  |  | 3.7 | 0.1 | 0.0 | guide |  |
| 87 | Emperor's Seal of Intellect (11934, suffix 384) | 2.6 |  |  |  | 2.6 | 2.6 | 2.6 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 8.2 | 4.7 |  |  | 13.0 | 13.1 | 13.1 | top, conditional |  |
| 2 | Weakness Analyzer (272438) | 10.5 | 1.5 |  |  | 12.0 | 12.1 | 12.1 | top, current |  |
| 3 | Eye of the Beast (13968) | 8.2 | 2.2 |  |  | 10.4 | 10.6 | 10.6 | top, guide |  |
| 4 | Prism of Duality (278304) | 4.5 | 5.0 |  |  | 9.5 | 5.1 | 5.0 | top, current |  |
| 5 | Jewel of the Guard Captain (270225) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top, guide |  |
| 6 | Briarwood Reed (12930) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top, guide |  |
| 7 | Infernal Lasso (219345) | 4.7 | 4.1 |  |  | 8.7 | 8.8 | 8.8 | top, guide |  |
| 8 | Cannonball Runner (13382) | 1.9 | 6.3 |  |  | 8.2 | 6.4 | 6.3 | top, conditional |  |
| 9 | Bolt's Charged Eyeball (280032) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top, conditional |  |
| 10 | Zarla's Snack Pouch (276744) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top, guide |  |
| 11 | Draconic Infused Emblem (22268) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top, guide |  |
| 12 | Serenity Field (272439) | 4.1 | 0.0 |  |  | 4.1 | 4.2 | 4.2 | top |  |
| 13 | Royal Seal of Eldre'Thalas (18469) | 4.1 |  |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 14 | Left Tusk of Umbrinoth (278990) | 4.1 |  |  |  | 4.1 | 0.1 | 0.0 | top, conditional |  |
| 15 | Barov Peasant Caller (14022) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | top |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 18 | Smolderweb's Eye (13213) | 3.7 |  |  |  | 3.7 | 0.1 | 0.0 | top, guide |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | top, conditional |  |
| 20 | Uther's Strength (11302) | 3.5 |  |  |  | 3.5 | 3.6 | 3.6 | top |  |
| 21 | Second Wind (11819) | 2.9 | 0.1 |  |  | 3.0 | 3.1 | 3.1 | top, conditional |  |
| 22 | Rune of the Guard Captain (19120) | 2.6 |  |  |  | 2.6 | 0.1 | 0.0 | guide |  |
| 23 | Scalding Flamehoof (280074) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | top |  |
| 34 | Golden Banana (270226) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | conditional |  |
| 35 | Burst of Knowledge (11832) | 0.1 | 0.0 |  |  | 0.1 | 0.1 | 0.1 | guide |  |
| 43 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Chained Essence of Eranikus (10455) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 52 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 54 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 55 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 75 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 87 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 109 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 111 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 113 | Flamebreak Talisman (280071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 114 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 121 | Mindtap Talisman (18371) | 0.1 | -6.6 |  |  | -6.6 | -6.6 | -6.6 | guide |  |

## mainhand (46 of 564 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 77.7 | 3.9 |  |  | 81.6 | 82.9 | 82.9 | top, top two-hand, conditional |  |
| 2 | Key to the Kingdom (228166) | 76.9 |  |  |  | 76.9 | 78.0 | 78.0 | top, top two-hand |  |
| 3 | Premier High Warlord's War Staff (272603) | 74.2 |  |  |  | 74.2 | 75.0 | 75.0 | top, top two-hand |  |
| 4 | Ironbark Staff (20220) | 70.9 |  |  |  | 70.9 | 72.0 | 72.0 | top, top two-hand, guide |  |
| 5 | Premier High Warlord's Spellblade (272683) | 62.4 |  |  |  | 62.4 | 63.3 | 63.3 | top, top one-hand |  |
| 6 | Astralthorn Dagger (278454) | 61.6 |  |  |  | 61.6 | 62.4 | 62.4 | top, top one-hand, current | yes |
| 7 | Parallax (278671) | 61.8 |  |  |  | 61.8 | 62.3 | 62.3 | top, top two-hand |  |
| 8 | Mindfang (20214) | 59.9 |  |  |  | 59.9 | 60.8 | 60.8 | top, top one-hand, guide |  |
| 9 | Dream's Divide (279513) | 57.8 |  |  |  | 57.8 | 54.9 | 54.8 | top, top one-hand |  |
| 10 | Headmaster's Charge (13937) | 53.7 | 2.9 |  |  | 56.6 | 57.4 | 57.4 | top, top two-hand, guide |  |
| 11 | Hand of Edward the Odd (2243) | 54.7 |  |  |  | 54.7 | 55.4 | 55.4 | top, top one-hand |  |
| 12 | Rod of the Ogre Magi (18534) | 54.0 |  |  |  | 54.0 | 54.8 | 54.9 | top, top two-hand, guide |  |
| 13 | Gallowsbough (278664) | 53.9 |  |  |  | 53.9 | 54.8 | 54.9 | top, top two-hand |  |
| 14 | Nanaya's Control Spire (280023) | 53.5 |  |  |  | 53.5 | 54.1 | 54.2 | top, top two-hand, guide |  |
| 15 | Stoneflower Staff (18353) | 52.9 |  |  |  | 52.9 | 53.7 | 53.8 | top, top two-hand, guide |  |
| 16 | Blade of the New Moon (18372) | 51.9 |  |  |  | 51.9 | 52.6 | 52.6 | top, top one-hand, guide |  |
| 17 | Scepter of the Unholy (13349) | 51.6 |  |  |  | 51.6 | 52.3 | 52.3 | top, top one-hand, guide |  |
| 18 | Hand of the Zealous (276397) | 51.3 |  |  |  | 51.3 | 52.1 | 52.1 | top |  |
| 19 | Lord Valthalak's Staff of Command (22335) | 49.9 |  |  |  | 49.9 | 46.9 | 46.8 | top, guide |  |
| 20 | Witchblade (13964) | 48.9 |  |  |  | 48.9 | 49.5 | 49.5 | top, top one-hand, guide |  |
| 21 | Whiteout Staff (19101) | 48.1 |  |  |  | 48.1 | 48.8 | 48.8 | top |  |
| 22 | Grove Subjugator's Blade (287034) | 48.1 |  |  |  | 48.1 | 48.8 | 48.8 | top one-hand, top, guide |  |
| 26 | Darkspear Insurgent's Spellblade (272083) | 44.1 |  |  |  | 44.1 | 44.7 | 44.7 | top one-hand |  |
| 27 | Mastersmith's Hammer (18048) | 43.8 |  |  |  | 43.8 | 40.7 | 40.6 | guide |  |
| 32 | Spire of the Stoneshaper (12532) | 40.8 |  |  |  | 40.8 | 41.4 | 41.4 | unvalued: unmodelled use |  |
| 89 | The Unstoppable Force (19323) | 17.0 |  |  |  | 17.0 | 17.4 | 17.4 | unvalued: unmodelled chance on hit |  |
| 97 | Heartseeker (12783) | 8.2 |  |  |  | 8.2 | 8.4 | 8.4 | guide |  |
| 98 | Bonecrusher (18420) | 8.2 |  |  |  | 8.2 | 8.4 | 8.4 | conditional |  |
| 102 | Secare'alas, Edge of Shattering Skies (278461) | 5.1 |  |  |  | 5.1 | 0.4 | 0.3 | conditional |  |
| 105 | Deepscar Knucklebreaker (278555) | 4.3 |  |  |  | 4.3 | 4.4 | 4.4 | conditional |  |
| 108 | Greenhammer (279261) | 4.1 |  |  |  | 4.1 | 0.5 | 0.4 | guide |  |
| 123 | Abysswalker Greathammer (280206) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | conditional |  |
| 137 | Fist of Stone (17733) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled chance on hit |  |
| 150 | Beastbreaker (278222) | 0.2 |  |  |  | 0.2 | 0.3 | 0.3 | conditional |  |
| 160 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 167 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 168 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 170 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 176 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 180 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 182 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 186 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 202 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 203 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 213 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## offhand (25 of 532 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 14.8 | 16.4 |  |  | 31.2 | 31.4 | 31.5 | top, current | yes |
| 2 | Book of the Dead (13353) | 12.1 | 16.4 |  |  | 28.5 | 28.7 | 28.7 | top, guide |  |
| 3 | Tome of Shadow Force (19309) | 18.4 |  |  |  | 18.4 | 18.6 | 18.6 | top, guide |  |
| 4 | Therazane's Touch (19315) | 16.9 |  |  |  | 16.9 | 17.2 | 17.2 | top |  |
| 5 | Obsidian Bauble (18316) | 14.3 |  |  |  | 14.3 | 14.5 | 14.6 | top, guide |  |
| 6 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.6 | 13.6 | top |  |
| 7 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.6 | 13.6 | top, guide |  |
| 8 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 13.4 |  |  |  | 13.4 | 13.6 | 13.6 | top |  |
| 9 | Drakestone of Shadow Wrath (10796, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 10 | Spirit of Aquementas (11904) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top, guide |  |
| 11 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 12 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 13 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 14 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 15 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 16 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 17 | Tome of the Lost (22253) | 11.9 |  |  |  | 11.9 | 12.1 | 12.1 | top, guide |  |
| 18 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 19 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 20 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 11.7 |  |  |  | 11.7 | 11.8 | 11.8 | top |  |
| 22 | Scepter of Interminable Focus (22329) | 11.4 |  |  |  | 11.4 | 9.8 | 9.7 | guide |  |
| 39 | Penelope's Rose (15805) | 5.9 |  |  |  | 5.9 | 6.0 | 6.0 | guide |  |
| 48 | Testament of Hope (13315) | 3.5 |  |  |  | 3.5 | 3.6 | 3.6 | unvalued: unmodelled use |  |
| 58 | Lapidis Tankard of Tidesippe (4696) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | guide: unmodelled use |  |
| 60 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (20 of 177 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 9.5 |  |  |  | 9.5 | 9.6 | 9.6 | top |  |
| 2 | Sorrow's Reflection (278667) | 8.9 |  |  |  | 8.9 | 9.1 | 9.1 | top |  |
| 3 | Skul's Ghastly Touch (13396) | 8.2 |  |  |  | 8.2 | 8.3 | 8.3 | top, guide |  |
| 4 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 7.6 |  |  |  | 7.6 | 7.7 | 7.7 | top, guide |  |
| 5 | Bonecreeper Stylus (13938) | 7.2 |  |  |  | 7.2 | 7.3 | 7.3 | top, guide |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 6.6 |  |  |  | 6.6 | 6.7 | 6.7 | top, current |  |
| 7 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top |  |
| 8 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top |  |
| 9 | Oblivion's Touch (18761) | 6.4 |  |  |  | 6.4 | 6.5 | 6.5 | top, guide |  |
| 10 | Felflick's Fire Flicker (275837) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top, guide |  |
| 11 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 5.8 |  |  |  | 5.8 | 5.9 | 5.9 | top |  |
| 12 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 5.8 |  |  |  | 5.8 | 5.9 | 5.9 | top |  |
| 13 | Lethtendris's Wand (18301) | 5.3 |  |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 14 | Greater Eternal Wand (249237) | 5.3 |  |  |  | 5.3 | 5.3 | 5.3 | top |  |
| 15 | Wand of Pale Light (278305) | 5.1 |  |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 16 | Tidesong Wand (276735) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 17 | Lesser Eternal Wand (249232) | 4.7 |  |  |  | 4.7 | 4.7 | 4.7 | top |  |
| 18 | Sparklance Wand (280031) | 4.1 |  |  |  | 4.1 | 4.2 | 4.2 | top |  |
| 19 | Torch of Light (279246) | 3.5 |  |  |  | 3.5 | 3.6 | 3.6 | top, guide |  |
| 20 | Noxious Shooter (17745) | 3.1 |  |  |  | 3.1 | 3.1 | 3.1 | top |  |

