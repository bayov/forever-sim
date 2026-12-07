# Shortlist: shadow

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d60dddd58ac9c747608f`, in 49s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 5.0% (below 16% spell hit).

Final set: spell hit 5.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 7.6119, Hit 6.5748, SpellPenetration 1.4394, SpellPower 0.5566, ShadowPower 0.5566, SpellDamage 0.5566
- below 16% spell hit: Crit 7.9470, SpellPenetration 1.5362, SpellPower 0.5838, ShadowPower 0.5838, SpellDamage 0.5838, Hit 0.1530
- above 16% spell hit: Crit 7.9310, SpellPenetration 1.5369, SpellPower 0.5838, ShadowPower 0.5838, SpellDamage 0.5838, Intellect 0.1475

## head (31 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 25.3 |  |  | 2.1 | 27.4 | 28.5 | 28.5 | top, current | yes |
| 2 | Spellweaver's Turban (22267) | 24.9 |  |  |  | 24.9 | 19.4 | 19.2 | top, guide |  |
| 3 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 4 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 5 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top, guide |  |
| 6 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 7 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 8 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 9 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 10 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 11 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 12 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 13 | Virtuous Crown (226947) | 16.8 |  |  | 2.1 | 18.9 | 19.7 | 19.6 | top |  |
| 14 | Cap of the Scarlet Savant (12752) | 18.8 |  |  |  | 18.8 | 19.6 | 19.6 | top |  |
| 15 | Crimson Felt Hat (18727) | 18.4 |  |  |  | 18.4 | 19.3 | 19.3 | top, guide |  |
| 16 | Opulent Crown of Shadow Wrath (14281, suffix 1859) | 18.4 |  |  |  | 18.4 | 19.3 | 19.3 | top |  |
| 17 | Felcloth Hood (14111) | 18.1 |  |  |  | 18.1 | 19.0 | 19.0 | top, guide |  |
| 18 | Brewmancer Nightcap (276877) | 17.8 |  |  |  | 17.8 | 18.6 | 18.6 | top, guide |  |
| 19 | Abjurer's Hood of Shadow Wrath (9940, suffix 1858) | 17.3 |  |  |  | 17.3 | 18.1 | 18.1 | top |  |
| 20 | Duskwoven Turban of Shadow Wrath (10061, suffix 1858) | 17.3 |  |  |  | 17.3 | 18.1 | 18.1 | top |  |
| 23 | Dreadmist Mask (16698) | 11.7 |  |  | 3.3 | 15.0 | 15.5 | 15.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Cowl of Dark Ambition (280072) | 14.7 |  |  |  | 14.7 | 15.4 | 15.4 | guide |  |
| 26 | Magister's Crown (16686) | 10.8 |  |  | 3.3 | 14.2 | 14.7 | 14.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | The Postmaster's Band (13390) | 12.3 |  |  | 1.7 | 14.0 | 14.6 | 14.5 | set partner |  |
| 34 | Devout Crown (16693) | 7.9 |  |  | 3.3 | 11.2 | 11.5 | 11.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Sylvan Crown (22757) | 10.4 |  |  |  | 10.4 | 10.9 | 10.9 | guide |  |
| 38 | Mooncloth Circlet (14140) | 10.0 |  |  |  | 10.0 | 10.4 | 10.4 | guide |  |
| 40 | Ironweave Cowl (22302) | 9.2 |  |  |  | 9.2 | 9.7 | 9.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 45 | Crown of Caer Darrow (13986) | 5.2 |  |  |  | 5.2 | 5.4 | 5.4 | guide |  |
| 60 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Orb of the Darkmoon (19426) | 12.7 |  |  |  | 12.7 | 13.3 | 13.3 | top, guide |  |
| 2 | Dark Advisor's Pendant (18691) | 12.6 |  |  |  | 12.6 | 13.3 | 13.3 | top, guide |  |
| 3 | Nacreous Shell Necklace (22403) | 13.0 |  |  |  | 13.0 | 6.9 | 6.7 | top, current | yes |
| 4 | Emberfury Talisman (12929) | 11.3 |  |  |  | 11.3 | 11.8 | 11.8 | top |  |
| 5 | Anastari Heirloom (18728) | 9.6 |  |  |  | 9.6 | 10.1 | 10.2 | top |  |
| 6 | Tempest Talisman (18317) | 9.6 |  |  |  | 9.6 | 10.0 | 10.0 | top |  |
| 7 | Star of Mystaria (12103) | 9.8 |  |  |  | 9.8 | 1.5 | 1.3 | top, guide |  |
| 8 | Lady Maye's Pendant (14558) | 9.3 |  |  |  | 9.3 | 9.7 | 9.7 | top, guide |  |
| 9 | Beads of Ogre Mojo (22149) | 9.2 |  |  |  | 9.2 | 9.7 | 9.7 | top |  |
| 10 | Horn of Ve'han (275736) | 8.9 |  |  |  | 8.9 | 0.6 | 0.4 | top |  |
| 11 | Conqueror's Pendant (270126) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | top |  |
| 12 | Archlight Talisman (15856) | 8.4 |  |  |  | 8.4 | 8.8 | 8.8 | top |  |
| 13 | Illegible Dogtags (274384) | 8.0 |  |  |  | 8.0 | 8.4 | 8.4 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 8.0 |  |  |  | 8.0 | 8.4 | 8.3 | top |  |
| 15 | Museum Keeper's Chain (281636) | 8.0 |  |  |  | 8.0 | 8.3 | 8.3 | top |  |
| 16 | Mark of Fordring (15411) | 7.6 |  |  |  | 7.6 | 7.9 | 7.9 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 7.1 |  |  |  | 7.1 | 0.7 | 0.6 | top |  |
| 18 | Frost's Whisper Pendant (281281) | 6.7 |  |  |  | 6.7 | 7.0 | 7.0 | top |  |
| 19 | Beads of Ogre Might (22150) | 6.8 |  |  |  | 6.8 | 0.4 | 0.3 | top |  |
| 20 | Animated Chain Necklace (18723) | 6.4 |  |  |  | 6.4 | 6.7 | 6.8 | top |  |
| 21 | Pendant of Celerity (22340) | 6.6 |  |  |  | 6.6 | 0.2 | 0.0 | top |  |
| 23 | Jeweled Amulet of Cainwyn (1443) | 5.9 |  |  |  | 5.9 | 6.2 | 6.1 | top |  |
| 24 | Courier's Clasp (279833) | 5.9 |  |  |  | 5.9 | 6.1 | 6.1 | top |  |
| 25 | Braided Seer Stones (282019) | 5.6 |  |  |  | 5.6 | 5.8 | 5.8 | top |  |
| 26 | Prismatic Pendant of the Sorcerer (12048, suffix 990403) | 5.3 |  |  |  | 5.3 | 5.6 | 5.6 | top |  |
| 70 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 77 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 85 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (27 of 345 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 24.8 |  |  |  | 24.8 | 26.0 | 25.9 | top, current | yes |
| 2 | Virtuous Epaulets (226955) | 19.3 |  |  | 2.1 | 21.4 | 15.6 | 15.5 | top, guide |  |
| 3 | Mantle of the Timbermaw (19050) | 19.0 |  |  |  | 19.0 | 19.8 | 19.8 | top, guide |  |
| 4 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 5 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top, guide |  |
| 6 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 7 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 8 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 9 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 10 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 11 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 12 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 13 | Felcloth Shoulders (14112) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top, guide |  |
| 14 | Argent Shoulders (19059) | 13.9 |  |  |  | 13.9 | 14.6 | 14.6 | top, guide |  |
| 15 | Shroud of the Nathrezim (18720) | 13.8 |  |  |  | 13.8 | 14.4 | 14.3 | top, guide |  |
| 16 | Burial Shawl (18681) | 13.6 |  |  |  | 13.6 | 14.2 | 14.2 | top, guide |  |
| 17 | Arachnidian Pauldrons of Shadow Wrath (14296, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 18 | Duskwoven Amice of Shadow Wrath (10063, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 19 | Opulent Mantle of Shadow Wrath (14278, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 20 | Defiler's Epaulets (20176) | 9.8 |  |  | 2.7 | 12.5 | 12.9 | 12.9 | top |  |
| 21 | Dreadmist Mantle (16701) | 8.8 |  |  | 3.3 | 12.2 | 12.6 | 12.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Magister's Mantle (16689) | 7.9 |  |  | 3.3 | 11.2 | 11.6 | 11.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Necropile Mantle (14633) | 7.3 |  |  | 3.3 | 10.5 | 10.8 | 10.9 | set partner |  |
| 33 | Devout Mantle (16695) | 5.4 |  |  | 3.3 | 8.7 | 9.0 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Virtuous Mantle (226951) | 6.2 |  |  | 2.1 | 8.4 | 8.6 | 8.6 | guide |  |
| 37 | Ironweave Mantle (22305) | 7.3 |  |  |  | 7.3 | 7.6 | 7.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 53 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 924 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fel Cape (279269) | 16.6 |  |  |  | 16.6 | 17.4 | 17.4 | top, guide |  |
| 2 | Arcanoweave Cloak (272411) | 16.6 |  |  |  | 16.6 | 10.7 | 10.5 | top, current | yes |
| 3 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 4 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 5 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 6 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 7 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 8 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 9 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.2 | 12.2 | top, guide |  |
| 10 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 11 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 12 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 13 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 14 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 15 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 16 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 17 | Councillor's Cloak of Shadow Wrath (10098, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 21 | Engraved Cape of Shadow Wrath (10231, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 22 | Bonecaster's Cape of Shadow Wrath (14300, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 23 | Celestial Cape of Shadow Wrath (14313, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 24 | Grand Cloak of Shadow Wrath (15190, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 27 | Hide of the Wild (18510) | 9.6 |  |  |  | 9.6 | 10.0 | 10.0 | guide |  |
| 33 | Heliotrope Cloak (18496) | 9.1 |  |  |  | 9.1 | 9.4 | 9.4 | guide |  |
| 34 | Spritecaster Cape (11623) | 8.9 |  |  |  | 8.9 | 9.3 | 9.3 | guide |  |
| 35 | Shroud of the Exile (15421) | 8.4 |  |  |  | 8.4 | 8.8 | 8.8 | guide |  |
| 36 | Amplifying Cloak (18350) | 8.3 |  |  |  | 8.3 | 8.7 | 8.7 | guide |  |
| 39 | Chromatic Cloak (18509) | 8.0 |  |  |  | 8.0 | 8.4 | 8.4 | guide |  |
| 85 | Horseman's Unyielding Shroud (284100) | 0.5 |  |  |  | 0.5 | 0.6 | 0.6 | unvalued: set not in the sim |  |

## chest (31 of 828 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Winter Night (14136) | 24.0 |  |  |  | 24.0 | 25.1 | 25.1 | top, current | yes |
| 2 | Alanna's Embrace (13314) | 23.7 |  |  |  | 23.7 | 24.9 | 24.9 | top, guide |  |
| 3 | Robes of Dark Summons (280057) | 24.1 |  |  |  | 24.1 | 13.1 | 12.9 | top, guide |  |
| 4 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 5 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 6 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top, guide |  |
| 7 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 8 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 9 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 22.8 |  |  |  | 22.8 | 23.9 | 23.9 | top |  |
| 10 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 11 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 12 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 13 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 14 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 15 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 16 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 17 | Councillor's Tunic of Shadow Wrath (10104, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 18 | Mystical Robe of Shadow Wrath (10178, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 19 | Mystical Armor of Shadow Wrath (10181, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 20 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 21 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 22 | Felcloth Robe (14106) | 20.3 |  |  |  | 20.3 | 21.3 | 21.3 | guide |  |
| 33 | Robe of Everlasting Night (18385) | 17.3 |  |  |  | 17.3 | 18.2 | 18.1 | guide |  |
| 39 | The Postmaster's Tunic (13388) | 13.4 |  |  | 1.7 | 15.1 | 15.7 | 15.7 | set partner |  |
| 40 | Truefaith Vestments (14154) | 14.5 |  |  |  | 14.5 | 15.1 | 15.2 | guide |  |
| 41 | Magister's Robes (16688) | 11.1 |  |  | 3.3 | 14.4 | 14.9 | 14.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Necropile Robe (14626) | 10.9 |  |  | 3.3 | 14.2 | 14.7 | 14.7 | set partner |  |
| 46 | Dreadmist Robe (16700) | 8.1 |  |  | 3.3 | 11.5 | 11.9 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Devout Robe (16690) | 7.9 |  |  | 3.3 | 11.2 | 11.5 | 11.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Ironweave Robe (22301) | 7.4 |  |  |  | 7.4 | 7.9 | 7.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 87 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 303 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 13.7 |  |  |  | 13.7 | 14.4 | 14.4 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top, guide |  |
| 3 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 4 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 5 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 6 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 7 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 8 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 9 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 10 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 11 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 12 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 13 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 14 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 9.5 |  |  |  | 9.5 | 9.9 | 9.9 | top |  |
| 15 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 9.5 |  |  |  | 9.5 | 9.9 | 9.9 | top |  |
| 16 | Netherpearl Cuffs (254067) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | top, guide |  |
| 17 | Necropile Cuffs (14629) | 5.4 |  |  | 3.3 | 8.7 | 8.9 | 8.9 | top |  |
| 18 | Virtuous Wraps (226953) | 6.3 |  |  | 2.1 | 8.5 | 8.8 | 8.7 | top, guide |  |
| 19 | Sublime Wristguards (18497) | 8.4 |  |  |  | 8.4 | 8.7 | 8.7 | top, guide |  |
| 20 | Magister's Bindings (16683) | 5.0 |  |  | 3.3 | 8.3 | 8.6 | 8.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dreadmist Bracers (16703) | 4.8 |  |  | 3.3 | 8.1 | 8.3 | 8.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Runecloth Cuffs (254123) | 7.6 |  |  |  | 7.6 | 7.9 | 7.9 | guide |  |
| 24 | Virtuous Bracers (226949) | 4.9 |  |  | 2.1 | 7.1 | 7.3 | 7.3 | guide |  |
| 25 | Devout Bracers (16697) | 3.6 |  |  | 3.3 | 7.0 | 7.1 | 7.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Shallow Bindings (275390) | 6.5 |  |  |  | 6.5 | 6.8 | 6.8 | guide |  |
| 28 | Manacle Cuffs (11962) | 6.1 |  |  |  | 6.1 | 6.3 | 6.3 | guide |  |
| 32 | Ironweave Bracers (22313) | 5.0 |  |  |  | 5.0 | 1.9 | 1.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (27 of 357 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felcloth Gloves (18407) | 18.7 |  |  |  | 18.7 | 19.6 | 19.7 | top, current | yes |
| 2 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top, guide |  |
| 3 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 4 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 5 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 6 | Sandworm Skin Gloves (20716) | 16.1 |  |  |  | 16.1 | 16.8 | 16.9 | top |  |
| 7 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 8 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 9 | Virtuous Hands (226958) | 12.9 |  |  | 2.1 | 15.0 | 15.6 | 15.6 | top, guide |  |
| 10 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 11 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 12 | Hands of Power (13253) | 14.1 |  |  |  | 14.1 | 14.7 | 14.7 | top, guide |  |
| 13 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 14 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 15 | Opulent Gloves of Shadow Wrath (14282, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 16 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 17 | Compound Gloves (287018) | 13.3 |  |  |  | 13.3 | 7.2 | 7.1 | top |  |
| 18 | Black Gloves (254101) | 12.4 |  |  |  | 12.4 | 12.9 | 12.9 | top, guide |  |
| 19 | Earth Warder's Gloves (21318) | 12.2 |  |  |  | 12.2 | 12.8 | 12.8 | top |  |
| 20 | Gordok's Handwraps (18369) | 11.9 |  |  |  | 11.9 | 12.4 | 12.4 | top |  |
| 21 | Gloves of Shadowy Mist (18306) | 11.2 |  |  |  | 11.2 | 11.7 | 11.8 | top |  |
| 22 | Dreadmist Wraps (16705) | 8.4 |  |  | 3.3 | 11.7 | 5.3 | 5.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Mana Shaping Handwraps (22256) | 10.8 |  |  |  | 10.8 | 11.3 | 11.3 | guide |  |
| 26 | Magister's Gloves (16684) | 6.2 |  |  | 3.3 | 9.6 | 9.8 | 9.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Virtuous Mitts (226950) | 6.4 |  |  | 2.1 | 8.6 | 8.8 | 8.8 | set partner |  |
| 34 | Devout Gloves (16692) | 4.5 |  |  | 3.3 | 7.9 | 8.0 | 8.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironweave Gloves (22304) | 6.6 |  |  |  | 6.6 | 7.0 | 7.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (28 of 312 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 23.7 |  |  |  | 23.7 | 18.0 | 17.8 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 21.4 |  |  |  | 21.4 | 22.4 | 22.4 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 16.5 |  |  | 2.7 | 19.2 | 20.0 | 19.9 | top |  |
| 4 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 5 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top, guide |  |
| 6 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 7 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 8 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 15.0 |  |  |  | 15.0 | 15.8 | 15.8 | top |  |
| 9 | Magician's Cord (272393) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top, guide |  |
| 10 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 11 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 12 | Ban'thok Sash (11662) | 15.1 |  |  |  | 15.1 | 9.1 | 8.9 | top, guide |  |
| 13 | Defiler's Cloth Girdle (20165) | 13.6 |  |  |  | 13.6 | 14.2 | 14.2 | top |  |
| 14 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 15 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 16 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 17 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 18 | Black Waistcord (254087) | 12.3 |  |  |  | 12.3 | 12.9 | 12.9 | top, guide |  |
| 19 | Dustfeather Sash (12589) | 12.2 |  |  |  | 12.2 | 12.8 | 12.8 | top |  |
| 20 | Dreadmist Belt (16702) | 8.9 |  |  | 3.3 | 12.2 | 12.6 | 12.6 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Frostwolf Cloth Belt (19090) | 11.9 |  |  |  | 11.9 | 12.5 | 12.5 | top |  |
| 22 | Magister's Belt (16685) | 8.6 |  |  | 3.3 | 11.9 | 12.4 | 12.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Virtuous Cord (226954) | 8.5 |  |  | 2.1 | 10.7 | 11.0 | 11.0 | guide |  |
| 29 | Thuzadin Sash (18740) | 8.8 |  |  |  | 8.8 | 9.2 | 9.2 | guide |  |
| 30 | Devout Belt (16696) | 5.3 |  |  | 3.3 | 8.6 | 8.8 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Virtuous Belt (226948) | 6.2 |  |  | 2.1 | 8.4 | 8.6 | 8.6 | set partner |  |
| 32 | Wisdom of the Timbermaw (19047) | 8.1 |  |  |  | 8.1 | 8.5 | 8.5 | guide |  |
| 37 | Ironweave Belt (22306) | 6.6 |  |  |  | 6.6 | 7.0 | 7.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (27 of 385 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top |  |
| 2 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top, guide |  |
| 3 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 22.3 |  |  |  | 22.3 | 23.4 | 23.4 | top, current | yes |
| 4 | Leggings of Torment (22342) | 21.9 |  |  |  | 21.9 | 22.9 | 22.9 | top, guide |  |
| 5 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 21.7 |  |  |  | 21.7 | 22.8 | 22.8 | top |  |
| 6 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 7 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 20.6 |  |  |  | 20.6 | 21.6 | 21.6 | top |  |
| 8 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 9 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 20.0 |  |  |  | 20.0 | 21.0 | 21.0 | top |  |
| 10 | Outrider's Silk Leggings (22747) | 19.2 |  |  |  | 19.2 | 20.1 | 20.1 | top |  |
| 11 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 12 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 13 | Skyshroud Leggings (13170) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top, guide |  |
| 14 | Virtuous Leggings (226956) | 16.7 |  |  | 2.1 | 18.9 | 19.6 | 19.6 | top, guide |  |
| 15 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 18.4 |  |  |  | 18.4 | 19.3 | 19.3 | top |  |
| 16 | Opulent Leggings of Shadow Wrath (14283, suffix 1859) | 18.4 |  |  |  | 18.4 | 19.3 | 19.3 | top |  |
| 17 | Gaea's Leggings of Shadow Wrath (14274, suffix 1858) | 17.3 |  |  |  | 17.3 | 18.1 | 18.1 | top |  |
| 18 | Abjurer's Pants of Shadow Wrath (9942, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 19 | Felcloth Pants (14107) | 16.2 |  |  |  | 16.2 | 17.0 | 16.9 | top |  |
| 20 | Magister's Leggings (16687) | 12.4 |  |  | 3.3 | 15.8 | 10.2 | 10.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Spellshock Leggings (9484) | 14.6 |  |  |  | 14.6 | 15.3 | 15.3 | top |  |
| 27 | Dreadmist Leggings (16699) | 9.3 |  |  | 3.3 | 12.6 | 13.0 | 13.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | The Postmaster's Trousers (13389) | 10.6 |  |  | 1.7 | 12.3 | 12.7 | 12.7 | set partner |  |
| 30 | Necropile Leggings (14632) | 7.9 |  |  | 3.3 | 11.1 | 11.5 | 11.5 | set partner |  |
| 35 | Virtuous Skirt (226946) | 8.4 |  |  | 2.1 | 10.6 | 10.9 | 10.9 | set partner |  |
| 36 | Devout Skirt (16694) | 7.1 |  |  | 3.3 | 10.4 | 10.7 | 10.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironweave Pants (22303) | 9.7 |  |  |  | 9.7 | 3.4 | 3.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (28 of 359 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Slippers (226959) | 15.0 |  |  | 2.1 | 17.1 | 17.8 | 17.8 | top, guide |  |
| 2 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top |  |
| 3 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top, guide |  |
| 4 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | top, current | yes |
| 5 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 6 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 7 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 8 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 9 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 10 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top |  |
| 11 | Omnicast Boots (11822) | 13.2 |  |  |  | 13.2 | 13.8 | 13.8 | top, guide |  |
| 12 | Black Sandals (254113) | 12.9 |  |  |  | 12.9 | 13.6 | 13.6 | top, guide |  |
| 13 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 14 | Opulent Boots of Shadow Wrath (14285, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 15 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 16 | Dragonrider Boots (18102) | 12.5 |  |  |  | 12.5 | 13.1 | 13.1 | top, guide |  |
| 17 | Necropile Boots (14631) | 9.3 |  |  | 3.3 | 12.5 | 12.9 | 13.0 | top |  |
| 18 | Venomspew Footpads (275606) | 12.2 |  |  |  | 12.2 | 12.8 | 12.8 | top, guide |  |
| 19 | Maleki's Footwraps (18735) | 11.8 |  |  |  | 11.8 | 12.4 | 12.4 | top |  |
| 20 | Kayser's Boots of Precision (22231) | 11.8 |  |  |  | 11.8 | 5.6 | 5.5 | top, guide |  |
| 21 | Defiler's Cloth Boots (20159) | 8.5 |  |  | 2.7 | 11.1 | 11.5 | 11.5 | top |  |
| 22 | Magister's Boots (16682) | 7.3 |  |  | 3.3 | 10.6 | 10.9 | 10.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Dreadmist Sandals (16704) | 6.7 |  |  | 3.3 | 10.0 | 10.3 | 10.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | The Postmaster's Treads (13391) | 7.7 |  |  | 1.7 | 9.4 | 9.7 | 9.7 | set partner |  |
| 27 | Ironweave Boots (22311) | 8.8 |  |  |  | 8.8 | 2.5 | 2.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 29 | Virtuous Sandals (226952) | 6.2 |  |  | 2.1 | 8.3 | 8.5 | 8.5 | guide |  |
| 32 | Devout Sandals (16691) | 4.0 |  |  | 3.3 | 7.3 | 7.5 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Stormcloth Boots (10039) | 4.8 |  |  |  | 4.8 | 5.1 | 5.1 | unvalued: set not in the sim |  |

## finger (26 of 598 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Rodrigo's Band (21563) | 15.0 |  |  |  | 15.0 | 15.9 | 15.9 | top |  |
| 2 | Don Mauricio's Band of Domination (22433) | 14.1 |  |  |  | 14.1 | 14.8 | 14.8 | top, guide |  |
| 3 | Eye of Orgrimmar (12545) | 13.9 |  |  |  | 13.9 | 14.6 | 14.6 | top, guide |  |
| 4 | Don Julio's Band (19325) | 14.6 |  |  |  | 14.6 | 8.5 | 8.4 | top, current | yes |
| 5 | Rune Band of Wizardry (22339) | 14.1 |  |  |  | 14.1 | 8.0 | 7.9 | top, current | yes |
| 6 | Channeler's Ring (272406) | 13.6 |  |  |  | 13.6 | 7.5 | 7.3 | top, guide |  |
| 7 | Maiden's Circle (13001) | 11.0 |  |  |  | 11.0 | 11.5 | 11.5 | top, guide |  |
| 8 | Band of the Damned (276073) | 9.9 |  |  |  | 9.9 | 10.4 | 10.4 | top, guide |  |
| 9 | Jereman's Bauble (275738) | 9.9 |  |  |  | 9.9 | 10.4 | 10.4 | top, guide |  |
| 10 | The Postmaster's Seal (13392) | 7.9 |  |  | 1.7 | 9.6 | 9.9 | 9.9 | top, guide |  |
| 11 | Amalgam's Band (22326) | 8.7 |  |  |  | 8.7 | 9.0 | 9.0 | top |  |
| 12 | Blood of the Martyr (17045) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | top |  |
| 13 | Deep Rooted Ring (19109) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | top |  |
| 14 | Advisor's Ring (19518) | 8.1 |  |  |  | 8.1 | 8.5 | 8.5 | top |  |
| 15 | Painweaver Band (13098) | 8.0 |  |  |  | 8.0 | 8.3 | 8.3 | top |  |
| 16 | Fordring's Seal (16058) | 7.7 |  |  |  | 7.7 | 8.1 | 8.1 | top |  |
| 17 | Ring of Demonic Guile (18314) | 8.0 |  |  |  | 8.0 | 1.6 | 1.4 | top, guide |  |
| 18 | Band of the Penitent (13217) | 7.6 |  |  |  | 7.6 | 7.9 | 7.9 | top |  |
| 19 | Band of Rumination (18103) | 7.6 |  |  |  | 7.6 | 7.9 | 7.9 | top |  |
| 20 | Venomvessel Ring (280015) | 7.7 |  |  |  | 7.7 | 0.6 | 0.5 | top |  |
| 21 | Advisor's Ring (19519) | 6.9 |  |  |  | 6.9 | 7.2 | 7.2 | top |  |
| 22 | Seal of Rivendare (13345) | 6.9 |  |  |  | 6.9 | 7.2 | 7.2 | top |  |
| 27 | Tarnished Elven Ring (18500) | 6.6 |  |  |  | 6.6 | 0.2 | 0.0 | guide |  |
| 61 | Signet of the Soulless Rider (284102) | 3.3 |  |  |  | 3.3 | 0.0 | -0.0 | unvalued: set not in the sim |  |
| 63 | Emperor's Seal of Intellect (11934, suffix 384) | 2.3 |  |  |  | 2.3 | 2.4 | 2.4 | guide |  |
| 124 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 107 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 7.6 | 11.7 |  |  | 19.3 | 19.6 | 19.6 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 7.6 | 9.0 |  |  | 16.6 | 17.0 | 17.0 | top |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 15.6 |  |  | 15.6 | 15.6 | 15.6 | top, current | yes |
| 4 | Weakness Analyzer (272438) | 10.0 | 3.7 |  |  | 13.7 | 14.2 | 14.2 | top, guide |  |
| 5 | Briarwood Reed (12930) | 8.3 |  |  |  | 8.3 | 8.8 | 8.8 | top, guide |  |
| 6 | Jewel of the Guard Captain (270225) | 8.3 |  |  |  | 8.3 | 8.6 | 8.6 | top, guide |  |
| 7 | Bolt's Charged Eyeball (280032) | 0.0 | 7.5 |  |  | 7.5 | 7.5 | 7.5 | top |  |
| 8 | Smolderweb's Eye (13213) | 6.6 |  |  |  | 6.6 | 0.2 | 0.0 | top, guide |  |
| 9 | Zarla's Snack Pouch (276744) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | top, guide |  |
| 10 | Everlook Pathcarver (274759) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 12 | Draconic Infused Emblem (22268) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top, guide |  |
| 13 | Rune of the Guard Captain (19120) | 4.6 |  |  |  | 4.6 | 0.1 | 0.0 | top, guide |  |
| 14 | Royal Seal of Eldre'Thalas (18469) | 3.9 |  |  |  | 3.9 | 4.1 | 4.1 | top |  |
| 15 | Serenity Field (272439) | 3.9 | -0.0 |  |  | 3.9 | 4.1 | 4.1 | top |  |
| 16 | Uther's Strength (11302) | 3.3 |  |  |  | 3.3 | 3.5 | 3.5 | top |  |
| 17 | Cannonball Runner (13382) | 3.3 |  |  |  | 3.3 | 0.1 | 0.0 | top, unvalued: unmodelled use |  |
| 18 | Smokey's Lighter (13171) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | top |  |
| 19 | Second Wind (11819) | 2.8 | -0.0 |  |  | 2.8 | 2.9 | 2.9 | top |  |
| 20 | Linken's Boomerang (11905) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | top |  |
| 21 | Adaptive Combat Assistant (272437) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | top |  |
| 22 | Scalding Flamehoof (280074) | 0.7 |  |  |  | 0.7 | 0.8 | 0.8 | top |  |
| 23 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | top, unvalued: unmodelled use |  |
| 25 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 31 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 32 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 33 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 90 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 104 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 106 | Mindtap Talisman (18371) | -0.0 |  |  |  | -0.0 | -0.1 | -0.1 | guide |  |
| 107 | Burst of Knowledge (11832) | -0.0 | -0.0 |  |  | -0.1 | -0.1 | -0.1 | guide |  |

## mainhand (39 of 538 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 67.1 |  |  |  | 67.1 | 70.3 | 70.2 | top, top two-hand, guide |  |
| 2 | Mindfang (20214) | 56.9 |  |  |  | 56.9 | 59.7 | 59.7 | top, top one-hand, current | yes |
| 3 | Headmaster's Charge (13937) | 51.3 | 2.9 |  |  | 54.1 | 56.6 | 56.7 | top, top two-hand, guide |  |
| 4 | Hand of Edward the Odd (2243) | 52.0 |  |  |  | 52.0 | 54.5 | 54.4 | top, top one-hand |  |
| 5 | Nanaya's Control Spire (280023) | 51.4 |  |  |  | 51.4 | 54.0 | 54.0 | top, top two-hand, guide |  |
| 6 | Rod of the Ogre Magi (18534) | 51.1 |  |  |  | 51.1 | 53.5 | 53.5 | top, top two-hand, guide |  |
| 7 | Stoneflower Staff (18353) | 50.0 |  |  |  | 50.0 | 52.4 | 52.3 | top, top two-hand, guide |  |
| 8 | Blade of the New Moon (18372) | 49.6 |  |  |  | 49.6 | 52.0 | 52.0 | top, top one-hand, guide |  |
| 9 | Scepter of the Unholy (13349) | 49.2 |  |  |  | 49.2 | 51.6 | 51.6 | top, top one-hand, guide |  |
| 10 | Hand of the Zealous (276397) | 48.6 |  |  |  | 48.6 | 51.0 | 51.0 | top, top two-hand |  |
| 11 | Lord Valthalak's Staff of Command (22335) | 50.5 |  |  |  | 50.5 | 46.2 | 46.1 | top, top two-hand, guide |  |
| 12 | Witchblade (13964) | 47.0 |  |  |  | 47.0 | 49.4 | 49.4 | top, top one-hand, guide |  |
| 13 | Staff of Sorrow (280082) | 48.7 |  |  |  | 48.7 | 40.9 | 40.7 | top, top two-hand |  |
| 14 | Whiteout Staff (19101) | 45.8 |  |  |  | 45.8 | 48.0 | 48.0 | top, top two-hand |  |
| 15 | Grove Subjugator's Blade (287034) | 45.7 |  |  |  | 45.7 | 47.9 | 47.9 | top, top one-hand, guide |  |
| 16 | Kindling Stave (11750) | 43.1 |  |  |  | 43.1 | 45.2 | 45.2 | top, top two-hand |  |
| 17 | Trindlehaven Staff (13161) | 43.0 |  |  |  | 43.0 | 45.1 | 45.0 | top, top two-hand |  |
| 18 | Mastersmith's Hammer (18048) | 44.8 |  |  |  | 44.8 | 40.3 | 40.1 | top, top one-hand, guide |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 42.0 |  |  |  | 42.0 | 44.0 | 44.0 | top, top one-hand |  |
| 20 | Wisepaw Totem (274420) | 40.8 |  |  |  | 40.8 | 42.8 | 42.8 | top |  |
| 21 | Elderwild Construction Hammer (281586) | 39.6 |  |  |  | 39.6 | 41.5 | 41.5 | top one-hand, top |  |
| 22 | Dancing Sliver (15854) | 39.6 |  |  |  | 39.6 | 41.4 | 41.4 | top |  |
| 23 | Spire of the Stoneshaper (12532) | 38.9 |  |  |  | 38.9 | 40.8 | 40.8 | unvalued: unmodelled use |  |
| 24 | Energetic Rod (18321) | 38.6 |  |  |  | 38.6 | 40.4 | 40.4 | top one-hand |  |
| 75 | The Unstoppable Force (19323) | 15.9 |  |  |  | 15.9 | 16.6 | 16.6 | unvalued: unmodelled chance on hit |  |
| 82 | Heartseeker (12783) | 7.6 |  |  |  | 7.6 | 7.9 | 7.9 | guide |  |
| 86 | Greenhammer (279261) | 7.0 |  |  |  | 7.0 | 0.7 | 0.5 | guide |  |
| 118 | Fist of Stone (17733) | 0.4 |  |  |  | 0.4 | 0.4 | 0.5 | unvalued: unmodelled chance on hit |  |
| 132 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 139 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 140 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 141 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 143 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 149 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 155 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 159 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 165 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 175 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 176 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 527 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Shadow Force (19309) | 17.5 |  |  |  | 17.5 | 18.4 | 18.4 | top, current | yes |
| 2 | Therazane's Touch (19315) | 16.1 |  |  |  | 16.1 | 16.9 | 16.9 | top |  |
| 3 | Obsidian Bauble (18316) | 13.5 |  |  |  | 13.5 | 14.1 | 14.0 | top, guide |  |
| 4 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 5 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top, guide |  |
| 6 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 12.8 |  |  |  | 12.8 | 13.4 | 13.4 | top |  |
| 7 | Drakestone of Shadow Wrath (10796, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 8 | Spirit of Aquementas (11904) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 9 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 10 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 11 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 12 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 13 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 14 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top |  |
| 15 | Scepter of Interminable Focus (22329) | 12.0 |  |  |  | 12.0 | 9.2 | 9.1 | top, guide |  |
| 16 | Tome of the Lost (22253) | 11.3 |  |  |  | 11.3 | 11.9 | 11.9 | top, guide |  |
| 17 | Book of the Dead (13353) | 11.4 |  |  |  | 11.4 | 11.9 | 11.9 | top, guide: unmodelled use |  |
| 18 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 19 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 20 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 21 | Abjurer's Crystal of Shadow Wrath (9944, suffix 1849) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 38 | Penelope's Rose (15805) | 5.5 |  |  |  | 5.5 | 5.7 | 5.7 | guide |  |
| 53 | Lapidis Tankard of Tidesippe (4696) | 0.7 |  |  |  | 0.7 | 0.7 | 0.7 | guide: unmodelled use |  |
| 55 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (21 of 174 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skul's Ghastly Touch (13396) | 7.8 |  |  |  | 7.8 | 8.2 | 8.2 | top, guide |  |
| 2 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 7.2 |  |  |  | 7.2 | 7.6 | 7.6 | top, guide |  |
| 3 | Bonecreeper Stylus (13938) | 6.8 |  |  |  | 6.8 | 7.2 | 7.2 | top, guide |  |
| 4 | Ritssyn's Wand of Bad Mojo (22408) | 6.3 |  |  |  | 6.3 | 6.6 | 6.6 | top, current |  |
| 5 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | top |  |
| 6 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | top |  |
| 7 | Oblivion's Touch (18761) | 6.0 |  |  |  | 6.0 | 6.3 | 6.3 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 5.9 |  |  |  | 5.9 | 6.2 | 6.2 | top, guide |  |
| 9 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 5.6 |  |  |  | 5.6 | 5.8 | 5.8 | top |  |
| 10 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 5.6 |  |  |  | 5.6 | 5.8 | 5.8 | top |  |
| 11 | Lethtendris's Wand (18301) | 5.0 |  |  |  | 5.0 | 5.3 | 5.3 | top |  |
| 12 | Greater Eternal Wand (249237) | 5.0 |  |  |  | 5.0 | 5.3 | 5.3 | top |  |
| 13 | Tidesong Wand (276735) | 4.5 |  |  |  | 4.5 | 4.7 | 4.7 | top |  |
| 14 | Lesser Eternal Wand (249232) | 4.5 |  |  |  | 4.5 | 4.7 | 4.7 | top |  |
| 15 | Sparklance Wand (280031) | 3.8 |  |  |  | 3.8 | 4.0 | 4.0 | top |  |
| 16 | Satyr's Touch (287036) | 3.6 |  |  |  | 3.6 | 0.5 | 0.4 | top |  |
| 17 | Torch of Light (279246) | 3.3 |  |  |  | 3.3 | 3.5 | 3.5 | top, guide |  |
| 18 | Noxious Shooter (17745) | 3.0 |  |  |  | 3.0 | 3.1 | 3.1 | top |  |
| 19 | Serpentine Skuller (12605) | 2.9 |  |  |  | 2.9 | 3.1 | 3.1 | top |  |
| 20 | Wand of Eternal Light (22254) | 2.5 |  |  |  | 2.5 | 2.6 | 2.6 | top |  |
| 21 | Banshee Finger (13534) | 1.4 |  |  |  | 1.4 | 1.5 | 1.5 | top |  |

