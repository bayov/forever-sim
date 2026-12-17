# Shortlist: shadow

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `cf1b0589dccf29da3ddd`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 5.0% (below 16% spell hit).

Final set: spell hit 12.1% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 7.6119, Hit 6.5513, SpellHaste -2.5251, SpellPenetration 1.4344, SpellPower 0.5566, ShadowPower 0.5566
- below 16% spell hit: Crit 7.9470, SpellHaste -2.0412, SpellPenetration 1.5308, SpellPower 0.5838, ShadowPower 0.5838, SpellDamage 0.5838
- above 16% spell hit: Crit 7.9310, SpellHaste -2.0635, SpellPenetration 1.5313, SpellPower 0.5838, ShadowPower 0.5838, SpellDamage 0.5838

## head (37 of 384 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of Conviction (280924) | 27.4 |  |  | 3.5 | 30.8 | 23.4 | 23.2 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 2 | Crown of the Hollow Queen (278615) | 30.2 |  |  |  | 30.2 | 25.0 | 24.8 | top | yes |
| 3 | Virtuous Cowl (226957) | 25.1 |  |  | 2.1 | 27.3 | 28.4 | 28.4 | top, current |  |
| 4 | Tempestwing Circlet (278280) | 27.1 |  |  |  | 27.1 | 28.3 | 28.2 | top |  |
| 5 | Shawl of the Seventh Vision (279484) | 27.9 |  |  |  | 27.9 | 22.6 | 22.5 | top |  |
| 6 | Hood of Twisted Renewal (278247) | 24.0 |  |  |  | 24.0 | 25.0 | 24.9 | top |  |
| 7 | Spellweaver's Turban (22267) | 24.9 |  |  |  | 24.9 | 19.3 | 19.2 | top, guide |  |
| 8 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 9 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 10 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top, guide |  |
| 11 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 12 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 13 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 14 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 15 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 16 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 17 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 18 | Circlet of Preserved Moments (278940) | 19.9 |  |  |  | 19.9 | 20.8 | 20.8 | top |  |
| 19 | Cap of the Scarlet Savant (12752) | 18.8 |  |  |  | 18.8 | 19.6 | 19.6 | top |  |
| 20 | Virtuous Crown (226947) | 16.7 |  |  | 2.1 | 18.8 | 19.5 | 19.5 | top |  |
| 21 | Opulent Crown of Shadow Wrath (14281, suffix 1859) | 18.4 |  |  |  | 18.4 | 19.3 | 19.3 | top |  |
| 22 | Crimson Felt Hat (18727) | 18.4 |  |  |  | 18.4 | 19.2 | 19.2 | guide |  |
| 23 | Felcloth Hood (14111) | 18.1 |  |  |  | 18.1 | 19.0 | 19.0 | guide |  |
| 24 | Brewmancer Nightcap (276877) | 17.7 |  |  |  | 17.7 | 18.5 | 18.5 | guide |  |
| 29 | Dreadmist Mask (16698) | 11.6 |  |  | 3.3 | 14.9 | 15.4 | 15.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Cowl of Dark Ambition (280072) | 14.6 |  |  |  | 14.6 | 15.3 | 15.3 | guide |  |
| 32 | Magister's Crown (16686) | 10.8 |  |  | 3.3 | 14.1 | 14.6 | 14.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | The Postmaster's Band (13390) | 12.3 |  |  | 1.7 | 13.9 | 14.5 | 14.4 | set partner |  |
| 36 | Halo of Conviction (280918) | 11.5 |  |  | 1.2 | 12.7 | 13.3 | 13.2 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 41 | Devout Crown (16693) | 7.8 |  |  | 3.3 | 11.1 | 11.4 | 11.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Sylvan Crown (22757) | 10.3 |  |  |  | 10.3 | 10.8 | 10.9 | guide |  |
| 45 | Mooncloth Circlet (14140) | 9.9 |  |  |  | 9.9 | 10.3 | 10.3 | guide |  |
| 49 | Ironweave Cowl (22302) | 9.0 |  |  |  | 9.0 | 9.5 | 9.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 53 | Crown of Caer Darrow (13986) | 5.2 |  |  |  | 5.2 | 5.4 | 5.3 | guide |  |
| 56 | Halo of Transcendence (16921) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | unvalued: Vestments of Transcendence: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 391 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 23.1 |  |  |  | 23.1 | 16.8 | 16.6 | top | yes |
| 2 | Shockseed Amulet (278546) | 20.7 |  |  |  | 20.7 | 21.7 | 21.7 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 14.4 |  |  |  | 14.4 | 8.3 | 8.2 | top |  |
| 4 | Orb of the Darkmoon (19426) | 12.6 |  |  |  | 12.6 | 13.2 | 13.2 | top, guide |  |
| 5 | Dark Advisor's Pendant (18691) | 12.6 |  |  |  | 12.6 | 13.2 | 13.2 | top, guide |  |
| 6 | Whisperchain Amulet (278453) | 12.5 |  |  |  | 12.5 | 13.1 | 13.1 | top |  |
| 7 | Nacreous Shell Necklace (22403) | 12.9 |  |  |  | 12.9 | 6.8 | 6.7 | top, current |  |
| 8 | Locket of Forbidden Love (279498) | 11.7 |  |  |  | 11.7 | 12.3 | 12.2 | top |  |
| 9 | Emberfury Talisman (12929) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 10 | Hunter's Trophy (278980) | 10.8 |  |  |  | 10.8 | 0.6 | 0.4 | top |  |
| 11 | Skywarden Pendant (278298) | 10.5 |  |  |  | 10.5 | 4.3 | 4.2 | top |  |
| 12 | Anastari Heirloom (18728) | 9.5 |  |  |  | 9.5 | 10.0 | 10.0 | top |  |
| 13 | Tempest Talisman (18317) | 9.6 |  |  |  | 9.6 | 10.0 | 10.0 | top |  |
| 14 | Star of Mystaria (12103) | 9.7 |  |  |  | 9.7 | 1.4 | 1.3 | top, guide |  |
| 15 | Beads of Ogre Mojo (22149) | 9.2 |  |  |  | 9.2 | 9.6 | 9.6 | top |  |
| 16 | Lady Maye's Pendant (14558) | 9.2 |  |  |  | 9.2 | 9.6 | 9.6 | top, guide |  |
| 17 | Umbrinoth's Heart (278913) | 9.0 |  |  |  | 9.0 | 9.5 | 9.4 | top |  |
| 18 | Seed of Unreason (278271) | 8.9 |  |  |  | 8.9 | 9.3 | 9.3 | top |  |
| 19 | Conqueror's Pendant (270126) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | top |  |
| 20 | Horn of Ve'han (275736) | 8.8 |  |  |  | 8.8 | 0.5 | 0.4 | top |  |
| 21 | Archlight Talisman (15856) | 8.4 |  |  |  | 8.4 | 8.8 | 8.8 | top |  |
| 22 | Demon Worshipper's Necklace (287035) | 8.0 |  |  |  | 8.0 | 8.4 | 8.3 | top |  |
| 23 | Illegible Dogtags (274384) | 8.0 |  |  |  | 8.0 | 8.4 | 8.4 | top |  |
| 24 | Eskhandar's Collar (18205) | 8.0 |  |  |  | 8.0 | 8.4 | 8.4 | top |  |
| 25 | Riptide Pendant (278933) | 7.9 |  |  |  | 7.9 | 8.3 | 8.3 | top |  |
| 26 | Museum Keeper's Chain (281636) | 7.9 |  |  |  | 7.9 | 8.3 | 8.2 | top |  |
| 84 | Drakefire Amulet (16309) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | guide |  |
| 91 | Lei of Lilies (1315) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 99 | Lady Alizabeth's Pendant (13002) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | guide |  |

## shoulder (31 of 354 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 32.3 |  |  |  | 32.3 | 23.7 | 23.5 | top | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 24.8 |  |  |  | 24.8 | 26.0 | 25.9 | top, current |  |
| 3 | Dreamless Sky Epaulets (278441) | 23.9 |  |  |  | 23.9 | 15.6 | 15.5 | top |  |
| 4 | Mantle of Conviction (280923) | 18.8 |  |  | 3.5 | 22.3 | 15.8 | 15.6 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 5 | Virtuous Epaulets (226955) | 19.2 |  |  | 2.1 | 21.3 | 15.5 | 15.4 | top, guide |  |
| 6 | Mantle of the Timbermaw (19050) | 19.0 |  |  |  | 19.0 | 19.8 | 19.8 | top, guide |  |
| 7 | Mantle of Conviction (273922) | 16.0 |  |  | 3.5 | 19.5 | 14.2 | 14.1 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 8 | Spritewing Mantle (278263) | 17.3 |  |  |  | 17.3 | 18.0 | 18.0 | top |  |
| 9 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 10 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top, guide |  |
| 11 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 12 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 13 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 14 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 15 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 16 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 17 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 18 | Felcloth Shoulders (14112) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top, guide |  |
| 19 | Argent Shoulders (19059) | 13.9 |  |  |  | 13.9 | 14.6 | 14.6 | top, guide |  |
| 20 | Shroud of the Nathrezim (18720) | 13.8 |  |  |  | 13.8 | 14.4 | 14.3 | top, guide |  |
| 21 | Burial Shawl (18681) | 13.6 |  |  |  | 13.6 | 14.2 | 14.2 | top, guide |  |
| 25 | Defiler's Epaulets (20176) | 9.7 |  |  | 2.6 | 12.3 | 12.8 | 12.8 | set partner |  |
| 26 | Dreadmist Mantle (16701) | 8.7 |  |  | 3.3 | 12.1 | 12.5 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Magister's Mantle (16689) | 7.8 |  |  | 3.3 | 11.2 | 11.5 | 11.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Pauldrons of Conviction (280917) | 9.1 |  |  | 1.2 | 10.3 | 10.7 | 10.7 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 33 | Necropile Mantle (14633) | 7.1 |  |  | 3.2 | 10.4 | 10.7 | 10.7 | set partner |  |
| 36 | Pauldrons of Conviction (273926) | 8.2 |  |  | 1.2 | 9.4 | 9.8 | 9.8 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 40 | Devout Mantle (16695) | 5.4 |  |  | 3.3 | 8.7 | 8.9 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Virtuous Mantle (226951) | 6.1 |  |  | 2.1 | 8.3 | 8.5 | 8.5 | guide |  |
| 46 | Ironweave Mantle (22305) | 7.1 |  |  |  | 7.1 | 7.5 | 7.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 62 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 937 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 22.9 |  |  |  | 22.9 | 17.4 | 17.3 | top | yes |
| 2 | Astral Veil (278539) | 19.5 |  |  |  | 19.5 | 13.1 | 12.9 | top |  |
| 3 | Fel Cape (279269) | 16.5 |  |  |  | 16.5 | 17.2 | 17.3 | top, guide |  |
| 4 | Arcanoweave Cloak (272411) | 16.6 |  |  |  | 16.6 | 10.7 | 10.5 | top, current |  |
| 5 | Sapphiron Drape (17078) | 15.7 |  |  |  | 15.7 | 16.4 | 16.4 | top |  |
| 6 | Eskhandar's Pelt (18204) | 14.5 |  |  |  | 14.5 | 8.4 | 8.3 | top |  |
| 7 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 8 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 9 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 10 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 11 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 12 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 13 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.2 | 12.2 | top, guide |  |
| 14 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 15 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 16 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 17 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 18 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 19 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 20 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 26 | Bonecaster's Cape of Shadow Wrath (14300, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 27 | Celestial Cape of Shadow Wrath (14313, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 31 | Hide of the Wild (18510) | 9.5 |  |  |  | 9.5 | 9.9 | 9.9 | guide |  |
| 37 | Heliotrope Cloak (18496) | 9.1 |  |  |  | 9.1 | 9.4 | 9.4 | guide |  |
| 38 | Spritecaster Cape (11623) | 8.8 |  |  |  | 8.8 | 9.2 | 9.2 | guide |  |
| 40 | Shroud of the Exile (15421) | 8.3 |  |  |  | 8.3 | 8.7 | 8.7 | guide |  |
| 41 | Amplifying Cloak (18350) | 8.3 |  |  |  | 8.3 | 8.7 | 8.7 | guide |  |
| 45 | Chromatic Cloak (18509) | 7.9 |  |  |  | 7.9 | 8.3 | 8.3 | guide |  |

## chest (34 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Garb of Conviction (280919) | 29.0 |  |  | 3.5 | 32.5 | 21.0 | 20.8 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 2 | Robe of Withered Boughs (278236) | 31.9 |  |  |  | 31.9 | 19.9 | 19.7 | top | yes |
| 3 | Vest of Unshackled Beasts (278541) | 27.6 |  |  |  | 27.6 | 29.1 | 29.0 | top |  |
| 4 | Darlissa's Embrace (278964) | 25.9 |  |  |  | 25.9 | 27.3 | 27.4 | top |  |
| 5 | Robe of Winter Night (14136) | 24.0 |  |  |  | 24.0 | 25.1 | 25.1 | top, current |  |
| 6 | Alanna's Embrace (13314) | 23.5 |  |  |  | 23.5 | 24.8 | 24.7 | top, guide |  |
| 7 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 8 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 9 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top, guide |  |
| 10 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 11 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 12 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 13 | Robes of Dark Summons (280057) | 23.9 |  |  |  | 23.9 | 13.0 | 12.8 | top, guide |  |
| 14 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 15 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 16 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 17 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 18 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 19 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 20 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 21 | Councillor's Tunic of Shadow Wrath (10104, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 24 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 25 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 26 | Felcloth Robe (14106) | 20.3 |  |  |  | 20.3 | 21.3 | 21.3 | guide |  |
| 33 | Robes of Conviction (280912) | 18.6 |  |  | 1.2 | 19.8 | 20.7 | 20.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 42 | Robe of Everlasting Night (18385) | 17.2 |  |  |  | 17.2 | 18.1 | 18.1 | guide |  |
| 44 | The Postmaster's Tunic (13388) | 13.3 |  |  | 1.7 | 15.0 | 15.6 | 15.6 | set partner |  |
| 45 | Truefaith Vestments (14154) | 14.3 |  |  |  | 14.3 | 15.0 | 15.0 | guide |  |
| 46 | Magister's Robes (16688) | 11.0 |  |  | 3.3 | 14.3 | 14.8 | 14.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Necropile Robe (14626) | 10.8 |  |  | 3.2 | 14.0 | 14.5 | 14.5 | set partner |  |
| 53 | Dreadmist Robe (16700) | 8.0 |  |  | 3.3 | 11.3 | 11.7 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Devout Robe (16690) | 7.8 |  |  | 3.3 | 11.1 | 11.4 | 11.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Ironweave Robe (22301) | 7.2 |  |  |  | 7.2 | 7.6 | 7.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 96 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (29 of 310 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 15.2 |  |  |  | 15.2 | 9.2 | 9.1 | top | yes |
| 2 | Bracers of the Unmade King (280208) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top, current |  |
| 4 | Dryad's Wrist Bindings (19596) | 12.2 |  |  |  | 12.2 | 12.8 | 12.8 | top, guide |  |
| 5 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 6 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 7 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 8 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 9 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 10 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 11 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 12 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 13 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 14 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 15 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 16 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 9.5 |  |  |  | 9.5 | 9.9 | 9.9 | top |  |
| 17 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 9.5 |  |  |  | 9.5 | 9.9 | 9.9 | top |  |
| 18 | Netherpearl Cuffs (254067) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | top, guide |  |
| 19 | Necropile Cuffs (14629) | 5.3 |  |  | 3.2 | 8.6 | 8.8 | 8.8 | top |  |
| 20 | Virtuous Wraps (226953) | 6.3 |  |  | 2.1 | 8.4 | 8.7 | 8.7 | top, guide |  |
| 21 | Sublime Wristguards (18497) | 8.3 |  |  |  | 8.3 | 8.7 | 8.7 | guide |  |
| 23 | Magister's Bindings (16683) | 4.9 |  |  | 3.3 | 8.3 | 8.5 | 8.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Dreadmist Bracers (16703) | 4.7 |  |  | 3.3 | 8.0 | 8.2 | 8.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Runecloth Cuffs (254123) | 7.6 |  |  |  | 7.6 | 7.9 | 7.9 | guide |  |
| 27 | Virtuous Bracers (226949) | 4.9 |  |  | 2.1 | 7.0 | 7.2 | 7.2 | guide |  |
| 28 | Devout Bracers (16697) | 3.6 |  |  | 3.3 | 6.9 | 7.1 | 7.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Shallow Bindings (275390) | 6.4 |  |  |  | 6.4 | 6.7 | 6.7 | guide |  |
| 33 | Manacle Cuffs (11962) | 6.1 |  |  |  | 6.1 | 6.3 | 6.3 | guide |  |
| 38 | Ironweave Bracers (22313) | 4.9 |  |  |  | 4.9 | 1.7 | 1.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (30 of 364 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 27.6 |  |  |  | 27.6 | 28.9 | 28.9 | top | yes |
| 2 | Mirewoven Mitts (278413) | 24.4 |  |  |  | 24.4 | 17.5 | 17.3 | top |  |
| 3 | Gloves of Conviction (280920) | 19.4 |  |  | 3.5 | 22.8 | 23.9 | 23.9 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 4 | Gloves of Conviction (273921) | 15.4 |  |  | 3.5 | 18.8 | 19.7 | 19.7 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 5 | Felcloth Gloves (18407) | 18.6 |  |  |  | 18.6 | 19.6 | 19.6 | top, current |  |
| 6 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top, guide |  |
| 7 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 8 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 9 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 10 | Sandworm Skin Gloves (20716) | 16.0 |  |  |  | 16.0 | 16.8 | 16.8 | top |  |
| 11 | Gloves of Flourishing Grace (278407) | 16.0 |  |  |  | 16.0 | 16.7 | 16.7 | top |  |
| 12 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 13 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 14 | Virtuous Hands (226958) | 12.8 |  |  | 2.1 | 14.9 | 15.5 | 15.5 | top, guide |  |
| 15 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 16 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 17 | Hands of Power (13253) | 14.1 |  |  |  | 14.1 | 14.7 | 14.7 | top, guide |  |
| 18 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 19 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 21 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 22 | Compound Gloves (287018) | 13.1 |  |  |  | 13.1 | 7.1 | 7.0 | top |  |
| 23 | Black Gloves (254101) | 12.3 |  |  |  | 12.3 | 12.9 | 12.9 | guide |  |
| 27 | Dreadmist Wraps (16705) | 8.2 |  |  | 3.3 | 11.6 | 5.2 | 5.1 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Mana Shaping Handwraps (22256) | 10.8 |  |  |  | 10.8 | 11.3 | 11.3 | guide |  |
| 32 | Magister's Gloves (16684) | 6.2 |  |  | 3.3 | 9.5 | 9.7 | 9.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Handguards of Conviction (280913) | 7.5 |  |  | 1.2 | 8.7 | 9.0 | 9.0 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 37 | Virtuous Mitts (226950) | 6.3 |  |  | 2.1 | 8.5 | 8.7 | 8.7 | set partner |  |
| 40 | Devout Gloves (16692) | 4.5 |  |  | 3.3 | 7.8 | 8.0 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Handguards of Conviction (273925) | 5.5 |  |  | 1.2 | 6.7 | 6.9 | 6.9 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 47 | Ironweave Gloves (22304) | 6.4 |  |  |  | 6.4 | 6.8 | 6.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (30 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 23.6 |  |  |  | 23.6 | 18.0 | 17.8 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 21.4 |  |  |  | 21.4 | 22.4 | 22.3 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 16.5 |  |  | 2.6 | 19.1 | 19.9 | 19.9 | top |  |
| 4 | Cincture of Possession (278428) | 18.0 |  |  |  | 18.0 | 19.0 | 19.0 | top |  |
| 5 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 6 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top, guide |  |
| 7 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 8 | Webwoven Sash (278659) | 16.6 |  |  |  | 16.6 | 10.6 | 10.5 | top |  |
| 9 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 10 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 11 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 12 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 13 | Magician's Cord (272393) | 14.4 |  |  |  | 14.4 | 15.1 | 15.1 | top, guide |  |
| 14 | Ban'thok Sash (11662) | 15.0 |  |  |  | 15.0 | 9.0 | 8.8 | top, guide |  |
| 15 | Defiler's Cloth Girdle (20165) | 13.5 |  |  |  | 13.5 | 14.2 | 14.1 | top |  |
| 16 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 17 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 18 | Belt of Restorative Gales (278272) | 13.3 |  |  |  | 13.3 | 13.9 | 13.8 | top |  |
| 19 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 20 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 21 | Black Waistcord (254087) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top, guide |  |
| 22 | Dustfeather Sash (12589) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 23 | Dreadmist Belt (16702) | 8.8 |  |  | 3.3 | 12.1 | 12.5 | 12.5 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Magister's Belt (16685) | 8.6 |  |  | 3.3 | 11.9 | 12.3 | 12.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Virtuous Cord (226954) | 8.4 |  |  | 2.1 | 10.6 | 10.9 | 10.9 | guide |  |
| 33 | Thuzadin Sash (18740) | 8.7 |  |  |  | 8.7 | 9.1 | 9.1 | guide |  |
| 34 | Devout Belt (16696) | 5.2 |  |  | 3.3 | 8.6 | 8.8 | 8.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Virtuous Belt (226948) | 6.1 |  |  | 2.1 | 8.3 | 8.5 | 8.5 | set partner |  |
| 36 | Wisdom of the Timbermaw (19047) | 8.1 |  |  |  | 8.1 | 8.5 | 8.5 | guide |  |
| 42 | Ironweave Belt (22306) | 6.4 |  |  |  | 6.4 | 6.8 | 6.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (30 of 396 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 39.5 |  |  |  | 39.5 | 34.7 | 34.5 | top | yes |
| 2 | Dreadspun Legwraps (278934) | 31.2 |  |  |  | 31.2 | 22.6 | 22.4 | top |  |
| 3 | Wildweave Pants (278389) | 29.1 |  |  |  | 29.1 | 19.7 | 19.5 | top |  |
| 4 | Pants of Conviction (280922) | 22.1 |  |  | 3.5 | 25.6 | 26.5 | 26.5 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 5 | Moonscribe Trousers (278520) | 26.2 |  |  |  | 26.2 | 20.7 | 20.5 | top |  |
| 6 | Pants of Conviction (273920) | 19.2 |  |  | 3.5 | 22.7 | 23.5 | 23.5 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 7 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 8 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top, guide |  |
| 9 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top, current |  |
| 10 | Leggings of Torment (22342) | 21.7 |  |  |  | 21.7 | 22.8 | 22.8 | top, guide |  |
| 11 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 21.7 |  |  |  | 21.7 | 22.8 | 22.8 | top |  |
| 12 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 13 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 14 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 15 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 16 | Legwraps of Gathering Flame (278970) | 19.2 |  |  |  | 19.2 | 20.1 | 20.1 | top |  |
| 17 | Outrider's Silk Leggings (22747) | 19.0 |  |  |  | 19.0 | 19.9 | 19.9 | top |  |
| 18 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 19 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 20 | Skyshroud Leggings (13170) | 18.8 |  |  |  | 18.8 | 19.7 | 19.7 | top, guide |  |
| 21 | Virtuous Leggings (226956) | 16.6 |  |  | 2.1 | 18.8 | 19.5 | 19.5 | guide |  |
| 27 | Magister's Leggings (16687) | 12.3 |  |  | 3.3 | 15.7 | 10.1 | 10.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Dreadmist Leggings (16699) | 9.2 |  |  | 3.3 | 12.5 | 12.9 | 12.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | The Postmaster's Trousers (13389) | 10.5 |  |  | 1.7 | 12.2 | 12.6 | 12.6 | set partner |  |
| 37 | Leggings of Conviction (280915) | 9.9 |  |  | 1.2 | 11.2 | 11.6 | 11.6 | guide: Vestments of Conviction: 3 piece bonus not modelled |  |
| 39 | Necropile Leggings (14632) | 7.7 |  |  | 3.2 | 10.9 | 11.3 | 11.3 | set partner |  |
| 44 | Virtuous Skirt (226946) | 8.3 |  |  | 2.1 | 10.5 | 10.8 | 10.8 | set partner |  |
| 45 | Leggings of Conviction (273924) | 9.0 |  |  | 1.2 | 10.3 | 10.6 | 10.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 46 | Devout Skirt (16694) | 7.0 |  |  | 3.3 | 10.3 | 10.6 | 10.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Ironweave Pants (22303) | 9.5 |  |  |  | 9.5 | 3.2 | 3.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (35 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 31.3 |  |  |  | 31.3 | 24.0 | 23.8 | top | yes |
| 2 | Treads of Conviction (280921) | 17.4 |  |  | 3.5 | 20.9 | 15.0 | 14.8 | top, guide: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Treads of Conviction (273923) | 15.3 |  |  | 3.5 | 18.8 | 13.4 | 13.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 4 | Virtuous Slippers (226959) | 14.9 |  |  | 2.1 | 17.0 | 17.7 | 17.7 | top, guide |  |
| 5 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 6 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top, guide |  |
| 7 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top, current |  |
| 8 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 9 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 10 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 11 | Footwraps of Serenity (278455) | 15.3 |  |  |  | 15.3 | 16.0 | 16.0 | top |  |
| 12 | Footpads of Final Judgment (278976) | 14.7 |  |  |  | 14.7 | 15.4 | 15.3 | top |  |
| 13 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 14 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 15 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 16 | Omnicast Boots (11822) | 13.1 |  |  |  | 13.1 | 13.7 | 13.7 | top, guide |  |
| 17 | Footwraps of the Fallen Watch (278254) | 13.0 |  |  |  | 13.0 | 13.6 | 13.6 | top |  |
| 18 | Black Sandals (254113) | 12.8 |  |  |  | 12.8 | 13.5 | 13.5 | top, guide |  |
| 19 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 20 | Opulent Boots of Shadow Wrath (14285, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 21 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 22 | Dragonrider Boots (18102) | 12.5 |  |  |  | 12.5 | 13.1 | 13.0 | guide |  |
| 23 | Venomspew Footpads (275606) | 12.2 |  |  |  | 12.2 | 12.8 | 12.8 | guide |  |
| 24 | Necropile Boots (14631) | 9.1 |  |  | 3.2 | 12.4 | 12.8 | 12.8 | set partner |  |
| 26 | Kayser's Boots of Precision (22231) | 11.7 |  |  |  | 11.7 | 5.5 | 5.4 | guide |  |
| 28 | Defiler's Cloth Boots (20159) | 8.3 |  |  | 2.6 | 11.0 | 11.4 | 11.4 | set partner |  |
| 29 | Boots of Conviction (280914) | 9.5 |  |  | 1.2 | 10.8 | 11.2 | 11.2 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 30 | Magister's Boots (16682) | 7.2 |  |  | 3.3 | 10.6 | 10.9 | 10.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Dreadmist Sandals (16704) | 6.5 |  |  | 3.3 | 9.9 | 10.2 | 10.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | The Postmaster's Treads (13391) | 7.6 |  |  | 1.7 | 9.3 | 9.6 | 9.6 | set partner |  |
| 34 | Boots of Conviction (273927) | 7.9 |  |  | 1.2 | 9.2 | 9.5 | 9.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 37 | Ironweave Boots (22311) | 8.7 |  |  |  | 8.7 | 2.3 | 2.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 39 | Virtuous Sandals (226952) | 6.1 |  |  | 2.1 | 8.2 | 8.5 | 8.4 | guide |  |
| 43 | Devout Sandals (16691) | 3.9 |  |  | 3.3 | 7.3 | 7.4 | 7.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Stormcloth Boots (10039) | 4.8 |  |  |  | 4.8 | 5.0 | 5.0 | unvalued: set not in the sim |  |

## finger (31 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 22.7 |  |  |  | 22.7 | 15.7 | 15.6 | top | yes |
| 2 | Warden's Signet of Brilliance (275982) | 17.4 |  |  |  | 17.4 | 18.3 | 18.3 | top, guide | yes |
| 3 | Band of the Bound Wyrm (278395) | 17.1 |  |  |  | 17.1 | 9.2 | 9.0 | top |  |
| 4 | Watcher's Signet of Brilliance (275977) | 16.3 |  |  |  | 16.3 | 17.0 | 17.0 | top |  |
| 5 | Don Rodrigo's Band (21563) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 6 | Don Mauricio's Band of Domination (22433) | 14.0 |  |  |  | 14.0 | 14.7 | 14.7 | top, guide |  |
| 7 | Eye of Orgrimmar (12545) | 13.9 |  |  |  | 13.9 | 14.6 | 14.6 | top, guide |  |
| 8 | Don Julio's Band (19325) | 14.5 |  |  |  | 14.5 | 8.4 | 8.3 | top, current |  |
| 9 | Tracker's Signet of Brilliance (275973) | 13.4 |  |  |  | 13.4 | 14.1 | 14.1 | top |  |
| 10 | Dragonslayer's Signet (18403) | 13.4 |  |  |  | 13.4 | 14.1 | 14.0 | top |  |
| 11 | Rune Band of Wizardry (22339) | 14.0 |  |  |  | 14.0 | 7.9 | 7.8 | top, current |  |
| 12 | Channeler's Ring (272406) | 13.6 |  |  |  | 13.6 | 7.5 | 7.3 | top, guide |  |
| 13 | Ring of Last Light (278311) | 13.2 |  |  |  | 13.2 | 8.4 | 8.3 | top |  |
| 14 | Initiate's Signet of Brilliance (275969) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 15 | Ring of Violet Diamonds (278921) | 12.0 |  |  |  | 12.0 | 12.6 | 12.6 | top |  |
| 16 | Maiden's Circle (13001) | 11.0 |  |  |  | 11.0 | 11.5 | 11.5 | top, guide |  |
| 17 | Band of Fallen Ambition (280212) | 10.5 |  |  |  | 10.5 | 0.2 | 0.0 | top |  |
| 18 | Band of the Damned (276073) | 9.9 |  |  |  | 9.9 | 10.4 | 10.4 | top, guide |  |
| 19 | Jereman's Bauble (275738) | 9.9 |  |  |  | 9.9 | 10.4 | 10.4 | top, guide |  |
| 20 | Gloomrunner's Ring (278426) | 10.2 |  |  |  | 10.2 | 0.6 | 0.5 | top |  |
| 21 | The Postmaster's Seal (13392) | 7.8 |  |  | 1.7 | 9.5 | 9.9 | 9.9 | top, guide |  |
| 22 | Nighthunt Signet (278547) | 9.3 |  |  |  | 9.3 | 9.7 | 9.7 | top |  |
| 23 | Astraea's Promise (278498) | 9.1 |  |  |  | 9.1 | 9.5 | 9.5 | top |  |
| 24 | Ring of Feral Hunger (279512) | 9.1 |  |  |  | 9.1 | 9.5 | 9.5 | top |  |
| 25 | Loop of Lingering Echoes (278433) | 8.9 |  |  |  | 8.9 | 9.3 | 9.3 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 8.8 |  |  |  | 8.8 | 9.3 | 9.3 | top |  |
| 34 | Ring of Demonic Guile (18314) | 8.0 |  |  |  | 8.0 | 1.6 | 1.4 | guide |  |
| 42 | Warden's Signet of Ferocity (275981) | 7.0 |  |  |  | 7.0 | 0.6 | 0.5 | guide |  |
| 50 | Tarnished Elven Ring (18500) | 6.6 |  |  |  | 6.6 | 0.1 | 0.0 | guide |  |
| 88 | Emperor's Seal of Intellect (11934, suffix 384) | 2.3 |  |  |  | 2.3 | 2.4 | 2.4 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 7.6 | 11.6 |  |  | 19.3 | 19.6 | 19.6 | top, current |  |
| 2 | Blackhand's Breadth (13965) | 7.6 | 9.0 |  |  | 16.6 | 17.0 | 17.0 | top |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 15.6 |  |  | 15.6 | 15.6 | 15.6 | top, current | yes |
| 4 | Weakness Analyzer (272438) | 10.0 | 3.7 |  |  | 13.7 | 14.2 | 14.2 | top, guide | yes |
| 5 | Infernal Lasso (219345) | 4.5 | 5.8 |  |  | 10.2 | 10.4 | 10.4 | top, guide |  |
| 6 | Prism of Duality (278304) | 7.9 | 1.7 |  |  | 9.5 | 1.8 | 1.7 | top |  |
| 7 | Briarwood Reed (12930) | 8.3 |  |  |  | 8.3 | 8.8 | 8.8 | top, guide |  |
| 8 | Jewel of the Guard Captain (270225) | 8.3 |  |  |  | 8.3 | 8.6 | 8.6 | top, guide |  |
| 9 | Bolt's Charged Eyeball (280032) | 0.0 | 7.5 |  |  | 7.5 | 7.5 | 7.5 | top |  |
| 10 | Smolderweb's Eye (13213) | 6.6 |  |  |  | 6.6 | 0.1 | 0.0 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | top, guide |  |
| 12 | Everlook Pathcarver (274759) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 14 | Draconic Infused Emblem (22268) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top, guide |  |
| 15 | Rune of the Guard Captain (19120) | 4.6 |  |  |  | 4.6 | 0.1 | 0.0 | top, guide |  |
| 16 | Royal Seal of Eldre'Thalas (18469) | 3.9 |  |  |  | 3.9 | 4.1 | 4.1 | top |  |
| 17 | Serenity Field (272439) | 3.9 | -0.0 |  |  | 3.9 | 4.1 | 4.1 | top |  |
| 18 | Uther's Strength (11302) | 3.3 |  |  |  | 3.3 | 3.5 | 3.5 | top |  |
| 19 | Cannonball Runner (13382) | 3.3 |  |  |  | 3.3 | 0.1 | 0.0 | top, unvalued: unmodelled use |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | top |  |
| 21 | Second Wind (11819) | 2.8 | -0.0 |  |  | 2.8 | 2.9 | 2.9 | top |  |
| 22 | Linken's Boomerang (11905) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | top |  |
| 23 | Adaptive Combat Assistant (272437) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | top |  |
| 26 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 27 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 35 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 95 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 113 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 116 | Burst of Knowledge (11832) | -0.0 | -0.0 |  |  | -0.1 | -0.1 | -0.1 | guide |  |
| 118 | Mindtap Talisman (18371) | -0.0 | -5.2 |  |  | -5.2 | -5.3 | -5.3 | guide |  |

## mainhand (39 of 555 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 73.4 | 0.3 |  |  | 73.7 | 77.2 | 77.2 | top, top two-hand |  |
| 2 | Ironbark Staff (20220) | 66.9 |  |  |  | 66.9 | 70.1 | 70.1 | top, top two-hand, guide |  |
| 3 | Astralthorn Dagger (278454) | 59.0 |  |  |  | 59.0 | 62.0 | 62.0 | top, top one-hand | yes |
| 4 | Mindfang (20214) | 56.8 |  |  |  | 56.8 | 59.6 | 59.6 | top, top one-hand, current |  |
| 5 | Dream's Divide (279513) | 58.0 |  |  |  | 58.0 | 54.1 | 54.0 | top, top one-hand |  |
| 6 | Parallax (278671) | 53.9 |  |  |  | 53.9 | 57.8 | 57.7 | top, top two-hand |  |
| 7 | Headmaster's Charge (13937) | 51.0 | 2.9 |  |  | 53.9 | 56.4 | 56.4 | top, top two-hand, guide |  |
| 8 | Hand of Edward the Odd (2243) | 52.0 |  |  |  | 52.0 | 54.5 | 54.4 | top, top one-hand |  |
| 9 | Nanaya's Control Spire (280023) | 51.4 |  |  |  | 51.4 | 54.0 | 54.0 | top, top two-hand, guide |  |
| 10 | Rod of the Ogre Magi (18534) | 51.0 |  |  |  | 51.0 | 53.4 | 53.4 | top, top two-hand, guide |  |
| 11 | Gallowsbough (278664) | 50.7 |  |  |  | 50.7 | 53.1 | 53.1 | top, top two-hand |  |
| 12 | Stoneflower Staff (18353) | 50.0 |  |  |  | 50.0 | 52.4 | 52.3 | top, top two-hand, guide |  |
| 13 | Blade of the New Moon (18372) | 49.5 |  |  |  | 49.5 | 51.9 | 51.9 | top, top one-hand, guide |  |
| 14 | Scepter of the Unholy (13349) | 49.1 |  |  |  | 49.1 | 51.5 | 51.6 | top, top one-hand, guide |  |
| 15 | Hand of the Zealous (276397) | 48.5 |  |  |  | 48.5 | 50.8 | 50.8 | top, top two-hand |  |
| 16 | Lord Valthalak's Staff of Command (22335) | 50.3 |  |  |  | 50.3 | 46.0 | 45.9 | top, top two-hand, guide |  |
| 17 | Witchblade (13964) | 47.0 |  |  |  | 47.0 | 49.4 | 49.3 | top, top one-hand, guide |  |
| 18 | Staff of Sorrow (280082) | 48.7 |  |  |  | 48.7 | 40.9 | 40.7 | top, top two-hand |  |
| 19 | Grove Subjugator's Blade (287034) | 45.7 |  |  |  | 45.7 | 47.9 | 47.9 | top, top one-hand, guide |  |
| 20 | Whiteout Staff (19101) | 45.6 |  |  |  | 45.6 | 47.8 | 47.8 | top, top two-hand |  |
| 21 | Kindling Stave (11750) | 43.1 |  |  |  | 43.1 | 45.1 | 45.1 | top |  |
| 23 | Mastersmith's Hammer (18048) | 44.7 |  |  |  | 44.7 | 40.2 | 40.1 | top one-hand, guide |  |
| 24 | Darkspear Insurgent's Spellblade (272083) | 41.9 |  |  |  | 41.9 | 43.9 | 43.9 | top one-hand |  |
| 26 | Elderwild Construction Hammer (281586) | 39.5 |  |  |  | 39.5 | 41.5 | 41.4 | top one-hand |  |
| 28 | Spire of the Stoneshaper (12532) | 38.7 |  |  |  | 38.7 | 40.6 | 40.6 | unvalued: unmodelled use |  |
| 85 | The Unstoppable Force (19323) | 15.8 |  |  |  | 15.8 | 16.5 | 16.5 | unvalued: unmodelled chance on hit |  |
| 93 | Heartseeker (12783) | 7.6 |  |  |  | 7.6 | 7.9 | 7.9 | guide |  |
| 97 | Greenhammer (279261) | 6.9 |  |  |  | 6.9 | 0.5 | 0.4 | guide |  |
| 133 | Fist of Stone (17733) | 0.3 |  |  |  | 0.3 | 0.4 | 0.4 | unvalued: unmodelled chance on hit |  |
| 149 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 156 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 157 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 158 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 160 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 172 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 176 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 192 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 193 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (25 of 530 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Shadow Force (19309) | 17.5 |  |  |  | 17.5 | 18.3 | 18.3 | top, current | yes |
| 2 | Therazane's Touch (19315) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 14.0 |  |  |  | 14.0 | 14.6 | 14.6 | top, unvalued: unmodelled use |  |
| 4 | Obsidian Bauble (18316) | 13.5 |  |  |  | 13.5 | 14.1 | 14.0 | top, guide |  |
| 5 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 6 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top, guide |  |
| 7 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 8 | Drakestone of Shadow Wrath (10796, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 9 | Spirit of Aquementas (11904) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 10 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 11 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 12 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 13 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 14 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 15 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 16 | Scepter of Interminable Focus (22329) | 12.0 |  |  |  | 12.0 | 9.2 | 9.1 | top, guide |  |
| 17 | Tome of the Lost (22253) | 11.3 |  |  |  | 11.3 | 11.8 | 11.8 | top, guide |  |
| 18 | Book of the Dead (13353) | 11.3 |  |  |  | 11.3 | 11.8 | 11.8 | top, guide: unmodelled use |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 39 | Penelope's Rose (15805) | 5.5 |  |  |  | 5.5 | 5.7 | 5.7 | guide |  |
| 46 | Testament of Hope (13315) | 3.3 |  |  |  | 3.3 | 3.5 | 3.5 | unvalued: unmodelled use |  |
| 56 | Lapidis Tankard of Tidesippe (4696) | 0.7 |  |  |  | 0.7 | 0.7 | 0.7 | guide: unmodelled use |  |
| 58 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |

## ranged (21 of 177 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 9.0 |  |  |  | 9.0 | 9.4 | 9.4 | top |  |
| 2 | Sorrow's Reflection (278667) | 8.4 |  |  |  | 8.4 | 8.8 | 8.8 | top |  |
| 3 | Skul's Ghastly Touch (13396) | 7.8 |  |  |  | 7.8 | 8.2 | 8.2 | top, guide |  |
| 4 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 7.2 |  |  |  | 7.2 | 7.6 | 7.6 | top, guide |  |
| 5 | Bonecreeper Stylus (13938) | 6.8 |  |  |  | 6.8 | 7.2 | 7.2 | top, guide |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 6.3 |  |  |  | 6.3 | 6.6 | 6.6 | top, current | yes |
| 7 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | top |  |
| 8 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | top |  |
| 9 | Oblivion's Touch (18761) | 6.0 |  |  |  | 6.0 | 6.3 | 6.3 | top, guide |  |
| 10 | Felflick's Fire Flicker (275837) | 5.9 |  |  |  | 5.9 | 6.2 | 6.2 | top, guide |  |
| 11 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 5.6 |  |  |  | 5.6 | 5.8 | 5.8 | top |  |
| 12 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 5.6 |  |  |  | 5.6 | 5.8 | 5.8 | top |  |
| 13 | Lethtendris's Wand (18301) | 5.0 |  |  |  | 5.0 | 5.3 | 5.3 | top |  |
| 14 | Greater Eternal Wand (249237) | 5.0 |  |  |  | 5.0 | 5.3 | 5.3 | top |  |
| 15 | Wand of Pale Light (278305) | 4.8 |  |  |  | 4.8 | 5.0 | 5.1 | top |  |
| 16 | Tidesong Wand (276735) | 4.5 |  |  |  | 4.5 | 4.7 | 4.7 | top |  |
| 17 | Lesser Eternal Wand (249232) | 4.5 |  |  |  | 4.5 | 4.7 | 4.7 | top |  |
| 18 | Sparklance Wand (280031) | 3.8 |  |  |  | 3.8 | 4.0 | 4.0 | top |  |
| 19 | Satyr's Touch (287036) | 3.6 |  |  |  | 3.6 | 0.4 | 0.3 | top |  |
| 20 | Torch of Light (279246) | 3.3 |  |  |  | 3.3 | 3.5 | 3.5 | top, guide |  |
| 21 | Noxious Shooter (17745) | 2.9 |  |  |  | 2.9 | 3.1 | 3.1 | top |  |

