# Shortlist: shadow

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `4bd2aaf36cc6601ab044`, in 20s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 5.0% (below 16% spell hit).

Final set: spell hit 5.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 7.3448, Hit 6.3421, SpellPenetration 1.3765, SpellPower 0.5357, ShadowPower 0.5357, SpellDamage 0.5357
- below 16% spell hit: Crit 7.6681, SpellPenetration 1.4572, SpellPower 0.5578, ShadowPower 0.5578, SpellDamage 0.5578, Hit 0.2101
- above 16% spell hit: Crit 7.6588, SpellPenetration 1.4584, SpellPower 0.5579, ShadowPower 0.5579, SpellDamage 0.5579, Intellect 0.1493

## head (31 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 24.4 |  |  | 2.1 | 26.4 | 27.5 | 27.5 | top, current |  |
| 2 | Spellweaver's Turban (22267) | 24.0 |  |  |  | 24.0 | 18.6 | 18.4 | top, guide |  |
| 3 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 22.0 |  |  |  | 22.0 | 22.9 | 22.9 | top |  |
| 4 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 5 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top, guide |  |
| 6 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 7 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 8 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 9 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 10 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 19.3 |  |  |  | 19.3 | 20.1 | 20.1 | top |  |
| 11 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 19.3 |  |  |  | 19.3 | 20.1 | 20.1 | top |  |
| 12 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 19.3 |  |  |  | 19.3 | 20.1 | 20.1 | top |  |
| 13 | Virtuous Crown (226947) | 16.2 |  |  | 2.1 | 18.3 | 19.0 | 19.1 | top |  |
| 14 | Cap of the Scarlet Savant (12752) | 18.1 |  |  |  | 18.1 | 19.0 | 19.1 | top |  |
| 15 | Crimson Felt Hat (18727) | 17.8 |  |  |  | 17.8 | 18.5 | 18.6 | top, guide |  |
| 16 | Opulent Crown of Shadow Wrath (14281, suffix 1859) | 17.7 |  |  |  | 17.7 | 18.4 | 18.4 | top |  |
| 17 | Felcloth Hood (14111) | 17.5 |  |  |  | 17.5 | 18.2 | 18.2 | top, guide |  |
| 18 | Brewmancer Nightcap (276877) | 17.1 |  |  |  | 17.1 | 17.9 | 17.9 | top, guide |  |
| 19 | Abjurer's Hood of Shadow Wrath (9940, suffix 1858) | 16.6 |  |  |  | 16.6 | 17.3 | 17.3 | top |  |
| 20 | Duskwoven Turban of Shadow Wrath (10061, suffix 1858) | 16.6 |  |  |  | 16.6 | 17.3 | 17.3 | top |  |
| 22 | Dreadmist Mask (16698) | 11.3 |  |  | 3.2 | 14.5 | 15.1 | 15.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Cowl of Dark Ambition (280072) | 14.2 |  |  |  | 14.2 | 14.9 | 14.9 | guide |  |
| 25 | Magister's Crown (16686) | 10.5 |  |  | 3.2 | 13.7 | 14.3 | 14.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | The Postmaster's Band (13390) | 11.9 |  |  | 1.6 | 13.5 | 14.1 | 14.1 | set partner |  |
| 34 | Devout Crown (16693) | 7.6 |  |  | 3.2 | 10.8 | 11.2 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Sylvan Crown (22757) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | guide |  |
| 39 | Mooncloth Circlet (14140) | 9.6 |  |  |  | 9.6 | 10.0 | 10.0 | guide |  |
| 40 | Ironweave Cowl (22302) | 8.9 |  |  |  | 8.9 | 9.4 | 9.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 45 | Crown of Caer Darrow (13986) | 5.1 |  |  |  | 5.1 | 5.3 | 5.3 | guide |  |
| 60 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dark Advisor's Pendant (18691) | 12.2 |  |  |  | 12.2 | 12.7 | 12.7 | top, guide |  |
| 2 | Orb of the Darkmoon (19426) | 12.2 |  |  |  | 12.2 | 12.7 | 12.7 | top, guide |  |
| 3 | Nacreous Shell Necklace (22403) | 12.6 |  |  |  | 12.6 | 6.7 | 6.5 | top, current |  |
| 4 | Emberfury Talisman (12929) | 10.9 |  |  |  | 10.9 | 11.4 | 11.4 | top |  |
| 5 | Anastari Heirloom (18728) | 9.2 |  |  |  | 9.2 | 9.7 | 9.7 | top |  |
| 6 | Tempest Talisman (18317) | 9.2 |  |  |  | 9.2 | 9.7 | 9.7 | top |  |
| 7 | Star of Mystaria (12103) | 9.5 |  |  |  | 9.5 | 1.6 | 1.3 | top, guide |  |
| 8 | Lady Maye's Pendant (14558) | 8.9 |  |  |  | 8.9 | 9.4 | 9.4 | top, guide |  |
| 9 | Beads of Ogre Mojo (22149) | 8.9 |  |  |  | 8.9 | 9.3 | 9.4 | top |  |
| 10 | Horn of Ve'han (275736) | 8.6 |  |  |  | 8.6 | 0.7 | 0.4 | top |  |
| 11 | Conqueror's Pendant (270126) | 8.2 |  |  |  | 8.2 | 8.6 | 8.6 | top |  |
| 12 | Archlight Talisman (15856) | 8.1 |  |  |  | 8.1 | 8.5 | 8.5 | top |  |
| 13 | Demon Worshipper's Necklace (287035) | 7.7 |  |  |  | 7.7 | 8.1 | 8.1 | top |  |
| 14 | Illegible Dogtags (274384) | 7.7 |  |  |  | 7.7 | 8.1 | 8.1 | top |  |
| 15 | Museum Keeper's Chain (281636) | 7.7 |  |  |  | 7.7 | 8.1 | 8.1 | top |  |
| 16 | Mark of Fordring (15411) | 7.3 |  |  |  | 7.3 | 7.7 | 7.7 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 6.8 |  |  |  | 6.8 | 0.8 | 0.6 | top |  |
| 18 | Frost's Whisper Pendant (281281) | 6.4 |  |  |  | 6.4 | 6.7 | 6.7 | top |  |
| 19 | Beads of Ogre Might (22150) | 6.6 |  |  |  | 6.6 | 0.5 | 0.3 | top |  |
| 20 | Animated Chain Necklace (18723) | 6.2 |  |  |  | 6.2 | 6.5 | 6.5 | top |  |
| 21 | Pendant of Celerity (22340) | 6.3 |  |  |  | 6.3 | 0.2 | 0.0 | top |  |
| 23 | Jeweled Amulet of Cainwyn (1443) | 5.7 |  |  |  | 5.7 | 6.0 | 6.0 | top |  |
| 24 | Courier's Clasp (279833) | 5.7 |  |  |  | 5.7 | 5.9 | 5.9 | top |  |
| 25 | Braided Seer Stones (282019) | 5.4 |  |  |  | 5.4 | 5.6 | 5.6 | top |  |
| 26 | Prismatic Pendant of the Sorcerer (12048, suffix 990403) | 5.2 |  |  |  | 5.2 | 5.4 | 5.4 | top |  |
| 70 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 76 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 81 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (27 of 345 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 23.9 |  |  |  | 23.9 | 25.0 | 25.0 | top, current |  |
| 2 | Virtuous Epaulets (226955) | 18.6 |  |  | 2.1 | 20.7 | 15.1 | 14.9 | top, guide |  |
| 3 | Mantle of the Timbermaw (19050) | 18.3 |  |  |  | 18.3 | 19.1 | 19.1 | top, guide |  |
| 4 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top |  |
| 5 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top, guide |  |
| 6 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top |  |
| 7 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top |  |
| 8 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 9 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 10 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top |  |
| 11 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top |  |
| 12 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top |  |
| 13 | Felcloth Shoulders (14112) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top, guide |  |
| 14 | Shroud of the Nathrezim (18720) | 13.3 |  |  |  | 13.3 | 13.9 | 13.9 | top, guide |  |
| 15 | Argent Shoulders (19059) | 13.4 |  |  |  | 13.4 | 13.9 | 13.9 | top, guide |  |
| 16 | Burial Shawl (18681) | 13.1 |  |  |  | 13.1 | 13.7 | 13.7 | top, guide |  |
| 17 | Arachnidian Pauldrons of Shadow Wrath (14296, suffix 1853) | 12.9 |  |  |  | 12.9 | 13.4 | 13.4 | top |  |
| 18 | Duskwoven Amice of Shadow Wrath (10063, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 19 | Opulent Mantle of Shadow Wrath (14278, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 20 | Defiler's Epaulets (20176) | 9.5 |  |  | 2.6 | 12.0 | 12.5 | 12.6 | top |  |
| 21 | Dreadmist Mantle (16701) | 8.5 |  |  | 3.2 | 11.7 | 12.2 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Magister's Mantle (16689) | 7.6 |  |  | 3.2 | 10.8 | 11.2 | 11.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Necropile Mantle (14633) | 7.0 |  |  | 3.2 | 10.2 | 10.5 | 10.5 | set partner |  |
| 33 | Devout Mantle (16695) | 5.2 |  |  | 3.2 | 8.4 | 8.7 | 8.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Virtuous Mantle (226951) | 6.0 |  |  | 2.1 | 8.1 | 8.4 | 8.4 | guide |  |
| 37 | Ironweave Mantle (22305) | 7.0 |  |  |  | 7.0 | 7.4 | 7.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 53 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 923 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fel Cape (279269) | 16.0 |  |  |  | 16.0 | 16.7 | 16.7 | top, guide |  |
| 2 | Arcanoweave Cloak (272411) | 16.0 |  |  |  | 16.0 | 10.3 | 10.1 | top, current |  |
| 3 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 4 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top, guide |  |
| 5 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 6 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 7 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 8 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 9 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top, guide |  |
| 10 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 11 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 12 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 13 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 14 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 15 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 16 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 17 | Councillor's Cloak of Shadow Wrath (10098, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 21 | Engraved Cape of Shadow Wrath (10231, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 22 | Bonecaster's Cape of Shadow Wrath (14300, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 23 | Celestial Cape of Shadow Wrath (14313, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 24 | Grand Cloak of Shadow Wrath (15190, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 27 | Hide of the Wild (18510) | 9.2 |  |  |  | 9.2 | 9.6 | 9.7 | guide |  |
| 33 | Heliotrope Cloak (18496) | 8.7 |  |  |  | 8.7 | 9.2 | 9.2 | guide |  |
| 34 | Spritecaster Cape (11623) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | guide |  |
| 35 | Shroud of the Exile (15421) | 8.1 |  |  |  | 8.1 | 8.5 | 8.5 | guide |  |
| 36 | Amplifying Cloak (18350) | 8.0 |  |  |  | 8.0 | 8.3 | 8.3 | guide |  |
| 39 | Chromatic Cloak (18509) | 7.7 |  |  |  | 7.7 | 8.1 | 8.1 | guide |  |
| 84 | Horseman's Unyielding Shroud (284100) | 0.5 |  |  |  | 0.5 | 0.6 | 0.6 | unvalued: set not in the sim |  |

## chest (31 of 828 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Winter Night (14136) | 23.1 |  |  |  | 23.1 | 24.1 | 24.1 | top, current |  |
| 2 | Alanna's Embrace (13314) | 22.8 |  |  |  | 22.8 | 23.9 | 24.0 | top, guide |  |
| 3 | Robes of Dark Summons (280057) | 23.2 |  |  |  | 23.2 | 12.7 | 12.3 | top, guide |  |
| 4 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 22.0 |  |  |  | 22.0 | 22.9 | 22.9 | top |  |
| 5 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 22.0 |  |  |  | 22.0 | 22.9 | 22.9 | top |  |
| 6 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 22.0 |  |  |  | 22.0 | 22.9 | 22.9 | top, guide |  |
| 7 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 22.0 |  |  |  | 22.0 | 22.9 | 22.9 | top |  |
| 8 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 22.0 |  |  |  | 22.0 | 22.9 | 22.9 | top |  |
| 9 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 22.0 |  |  |  | 22.0 | 22.9 | 22.9 | top |  |
| 10 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 11 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 12 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 13 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 14 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 15 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 16 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 17 | Councillor's Tunic of Shadow Wrath (10104, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 18 | Mystical Robe of Shadow Wrath (10178, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 19 | Mystical Armor of Shadow Wrath (10181, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 20 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 21 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 22 | Felcloth Robe (14106) | 19.6 |  |  |  | 19.6 | 20.4 | 20.4 | guide |  |
| 33 | Robe of Everlasting Night (18385) | 16.7 |  |  |  | 16.7 | 17.5 | 17.5 | guide |  |
| 39 | The Postmaster's Tunic (13388) | 12.9 |  |  | 1.6 | 14.5 | 15.2 | 15.2 | set partner |  |
| 40 | Truefaith Vestments (14154) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | guide |  |
| 41 | Magister's Robes (16688) | 10.7 |  |  | 3.2 | 13.9 | 14.5 | 14.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Necropile Robe (14626) | 10.6 |  |  | 3.2 | 13.7 | 14.2 | 14.3 | set partner |  |
| 46 | Dreadmist Robe (16700) | 7.8 |  |  | 3.2 | 11.0 | 11.5 | 11.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Devout Robe (16690) | 7.6 |  |  | 3.2 | 10.8 | 11.2 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Ironweave Robe (22301) | 7.2 |  |  |  | 7.2 | 7.6 | 7.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 87 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 303 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 13.2 |  |  |  | 13.2 | 13.8 | 13.8 | top, current |  |
| 2 | Dryad's Wrist Bindings (19596) | 11.8 |  |  |  | 11.8 | 12.3 | 12.3 | top, guide |  |
| 3 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 4 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 5 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top, guide |  |
| 6 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 7 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top, guide |  |
| 8 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 9 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 10 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 11 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 12 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 13 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 14 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 9.1 |  |  |  | 9.1 | 9.5 | 9.5 | top |  |
| 15 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 9.1 |  |  |  | 9.1 | 9.5 | 9.5 | top |  |
| 16 | Necropile Cuffs (14629) | 5.2 |  |  | 3.2 | 8.4 | 8.6 | 8.7 | top |  |
| 17 | Netherpearl Cuffs (254067) | 8.2 |  |  |  | 8.2 | 8.6 | 8.6 | top, guide |  |
| 18 | Virtuous Wraps (226953) | 6.1 |  |  | 2.1 | 8.2 | 8.5 | 8.5 | top, guide |  |
| 19 | Sublime Wristguards (18497) | 8.1 |  |  |  | 8.1 | 8.4 | 8.4 | top, guide |  |
| 20 | Magister's Bindings (16683) | 4.8 |  |  | 3.2 | 8.0 | 8.3 | 8.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dreadmist Bracers (16703) | 4.6 |  |  | 3.2 | 7.8 | 8.1 | 8.1 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Runecloth Cuffs (254123) | 7.3 |  |  |  | 7.3 | 7.6 | 7.6 | guide |  |
| 24 | Virtuous Bracers (226949) | 4.8 |  |  | 2.1 | 6.8 | 7.1 | 7.1 | guide |  |
| 25 | Devout Bracers (16697) | 3.5 |  |  | 3.2 | 6.7 | 6.9 | 6.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Shallow Bindings (275390) | 6.2 |  |  |  | 6.2 | 6.5 | 6.5 | guide |  |
| 28 | Manacle Cuffs (11962) | 5.8 |  |  |  | 5.8 | 6.1 | 6.1 | guide |  |
| 32 | Ironweave Bracers (22313) | 4.8 |  |  |  | 4.8 | 1.9 | 1.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (27 of 357 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felcloth Gloves (18407) | 18.0 |  |  |  | 18.0 | 18.8 | 18.8 | top, current |  |
| 2 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top, guide |  |
| 3 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top |  |
| 4 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 5 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 6 | Sandworm Skin Gloves (20716) | 15.5 |  |  |  | 15.5 | 16.1 | 16.2 | top |  |
| 7 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 14.5 |  |  |  | 14.5 | 15.1 | 15.1 | top |  |
| 8 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 14.5 |  |  |  | 14.5 | 15.1 | 15.1 | top |  |
| 9 | Virtuous Hands (226958) | 12.4 |  |  | 2.1 | 14.5 | 15.0 | 15.1 | top, guide |  |
| 10 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top |  |
| 11 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top |  |
| 12 | Hands of Power (13253) | 13.6 |  |  |  | 13.6 | 14.2 | 14.2 | top, guide |  |
| 13 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 12.9 |  |  |  | 12.9 | 13.4 | 13.4 | top |  |
| 14 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 15 | Opulent Gloves of Shadow Wrath (14282, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 16 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 17 | Compound Gloves (287018) | 12.8 |  |  |  | 12.8 | 7.0 | 6.8 | top |  |
| 18 | Black Gloves (254101) | 11.9 |  |  |  | 11.9 | 12.5 | 12.5 | top, guide |  |
| 19 | Earth Warder's Gloves (21318) | 11.8 |  |  |  | 11.8 | 12.3 | 12.3 | top |  |
| 20 | Gordok's Handwraps (18369) | 11.5 |  |  |  | 11.5 | 12.0 | 12.0 | top |  |
| 21 | Dreadmist Wraps (16705) | 8.1 |  |  | 3.2 | 11.3 | 5.3 | 5.1 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Gloves of Shadowy Mist (18306) | 10.8 |  |  |  | 10.8 | 11.3 | 11.3 | top |  |
| 23 | Mana Shaping Handwraps (22256) | 10.5 |  |  |  | 10.5 | 10.9 | 11.0 | guide |  |
| 26 | Magister's Gloves (16684) | 6.0 |  |  | 3.2 | 9.2 | 9.5 | 9.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Virtuous Mitts (226950) | 6.2 |  |  | 2.1 | 8.3 | 8.5 | 8.6 | set partner |  |
| 34 | Devout Gloves (16692) | 4.4 |  |  | 3.2 | 7.6 | 7.8 | 7.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironweave Gloves (22304) | 6.3 |  |  |  | 6.3 | 6.7 | 6.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (28 of 312 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 22.8 |  |  |  | 22.8 | 17.4 | 17.2 | top, current |  |
| 2 | Belt of the Archmage (18405) | 20.7 |  |  |  | 20.7 | 21.6 | 21.6 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 16.0 |  |  | 2.6 | 18.5 | 19.2 | 19.2 | top |  |
| 4 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 5 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top, guide |  |
| 6 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 7 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 14.5 |  |  |  | 14.5 | 15.1 | 15.1 | top |  |
| 8 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 14.5 |  |  |  | 14.5 | 15.1 | 15.1 | top |  |
| 9 | Magician's Cord (272393) | 14.0 |  |  |  | 14.0 | 14.7 | 14.7 | top, guide |  |
| 10 | Ban'thok Sash (11662) | 14.6 |  |  |  | 14.6 | 8.8 | 8.6 | top, guide |  |
| 11 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top |  |
| 12 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top |  |
| 13 | Defiler's Cloth Girdle (20165) | 13.1 |  |  |  | 13.1 | 13.7 | 13.7 | top |  |
| 14 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 12.9 |  |  |  | 12.9 | 13.4 | 13.4 | top |  |
| 15 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 12.9 |  |  |  | 12.9 | 13.4 | 13.4 | top |  |
| 16 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 17 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 18 | Black Waistcord (254087) | 11.9 |  |  |  | 11.9 | 12.5 | 12.5 | top, guide |  |
| 19 | Dustfeather Sash (12589) | 11.7 |  |  |  | 11.7 | 12.4 | 12.4 | top |  |
| 20 | Dreadmist Belt (16702) | 8.5 |  |  | 3.2 | 11.7 | 12.2 | 12.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Frostwolf Cloth Belt (19090) | 11.5 |  |  |  | 11.5 | 12.0 | 12.0 | top |  |
| 22 | Magister's Belt (16685) | 8.3 |  |  | 3.2 | 11.5 | 12.0 | 12.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Virtuous Cord (226954) | 8.2 |  |  | 2.1 | 10.3 | 10.7 | 10.7 | guide |  |
| 29 | Thuzadin Sash (18740) | 8.5 |  |  |  | 8.5 | 8.9 | 8.9 | guide |  |
| 30 | Devout Belt (16696) | 5.1 |  |  | 3.2 | 8.3 | 8.6 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Virtuous Belt (226948) | 6.0 |  |  | 2.1 | 8.1 | 8.4 | 8.4 | set partner |  |
| 32 | Wisdom of the Timbermaw (19047) | 7.8 |  |  |  | 7.8 | 8.2 | 8.2 | guide |  |
| 37 | Ironweave Belt (22306) | 6.3 |  |  |  | 6.3 | 6.7 | 6.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (27 of 385 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top |  |
| 2 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top, guide |  |
| 3 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 21.4 |  |  |  | 21.4 | 22.3 | 22.3 | top, current |  |
| 4 | Leggings of Torment (22342) | 21.1 |  |  |  | 21.1 | 22.0 | 22.1 | top, guide |  |
| 5 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 20.9 |  |  |  | 20.9 | 21.8 | 21.8 | top |  |
| 6 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 7 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 19.8 |  |  |  | 19.8 | 20.6 | 20.6 | top |  |
| 8 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 19.3 |  |  |  | 19.3 | 20.1 | 20.1 | top |  |
| 9 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 19.3 |  |  |  | 19.3 | 20.1 | 20.1 | top |  |
| 10 | Outrider's Silk Leggings (22747) | 18.5 |  |  |  | 18.5 | 19.4 | 19.4 | top |  |
| 11 | Skyshroud Leggings (13170) | 18.2 |  |  |  | 18.2 | 19.0 | 19.0 | top, guide |  |
| 12 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 18.2 |  |  |  | 18.2 | 19.0 | 19.0 | top |  |
| 13 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 18.2 |  |  |  | 18.2 | 19.0 | 19.0 | top |  |
| 14 | Virtuous Leggings (226956) | 16.1 |  |  | 2.1 | 18.2 | 18.9 | 18.9 | top, guide |  |
| 15 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 17.7 |  |  |  | 17.7 | 18.4 | 18.4 | top |  |
| 16 | Opulent Leggings of Shadow Wrath (14283, suffix 1859) | 17.7 |  |  |  | 17.7 | 18.4 | 18.4 | top |  |
| 17 | Gaea's Leggings of Shadow Wrath (14274, suffix 1858) | 16.6 |  |  |  | 16.6 | 17.3 | 17.3 | top |  |
| 18 | Abjurer's Pants of Shadow Wrath (9942, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top |  |
| 19 | Felcloth Pants (14107) | 15.6 |  |  |  | 15.6 | 16.3 | 16.3 | top |  |
| 20 | Magister's Leggings (16687) | 12.0 |  |  | 3.2 | 15.2 | 10.0 | 9.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Spellshock Leggings (9484) | 14.1 |  |  |  | 14.1 | 14.7 | 14.7 | top |  |
| 26 | Dreadmist Leggings (16699) | 9.0 |  |  | 3.2 | 12.2 | 12.6 | 12.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | The Postmaster's Trousers (13389) | 10.2 |  |  | 1.6 | 11.8 | 12.3 | 12.3 | set partner |  |
| 29 | Necropile Leggings (14632) | 7.6 |  |  | 3.2 | 10.8 | 11.2 | 11.2 | set partner |  |
| 33 | Virtuous Skirt (226946) | 8.2 |  |  | 2.1 | 10.2 | 10.6 | 10.6 | set partner |  |
| 36 | Devout Skirt (16694) | 6.8 |  |  | 3.2 | 10.0 | 10.4 | 10.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironweave Pants (22303) | 9.4 |  |  |  | 9.4 | 3.5 | 3.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (28 of 359 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Slippers (226959) | 14.4 |  |  | 2.1 | 16.5 | 17.2 | 17.2 | top, guide |  |
| 2 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top |  |
| 3 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top, guide |  |
| 4 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 16.1 |  |  |  | 16.1 | 16.7 | 16.7 | top, current |  |
| 5 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 6 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 7 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 8 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 13.9 |  |  |  | 13.9 | 14.5 | 14.5 | top |  |
| 9 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 12.9 |  |  |  | 12.9 | 13.4 | 13.4 | top |  |
| 10 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 12.9 |  |  |  | 12.9 | 13.4 | 13.4 | top |  |
| 11 | Omnicast Boots (11822) | 12.7 |  |  |  | 12.7 | 13.3 | 13.3 | top, guide |  |
| 12 | Black Sandals (254113) | 12.5 |  |  |  | 12.5 | 13.1 | 13.1 | top, guide |  |
| 13 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 14 | Opulent Boots of Shadow Wrath (14285, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 15 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 16 | Dragonrider Boots (18102) | 12.1 |  |  |  | 12.1 | 12.6 | 12.7 | top, guide |  |
| 17 | Necropile Boots (14631) | 8.9 |  |  | 3.2 | 12.1 | 12.5 | 12.5 | top |  |
| 18 | Venomspew Footpads (275606) | 11.8 |  |  |  | 11.8 | 12.3 | 12.3 | top, guide |  |
| 19 | Maleki's Footwraps (18735) | 11.4 |  |  |  | 11.4 | 11.9 | 12.0 | top |  |
| 20 | Kayser's Boots of Precision (22231) | 11.4 |  |  |  | 11.4 | 5.6 | 5.4 | top, guide |  |
| 21 | Defiler's Cloth Boots (20159) | 8.2 |  |  | 2.6 | 10.7 | 11.1 | 11.2 | top |  |
| 22 | Magister's Boots (16682) | 7.0 |  |  | 3.2 | 10.3 | 10.6 | 10.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Dreadmist Sandals (16704) | 6.5 |  |  | 3.2 | 9.7 | 10.0 | 10.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | The Postmaster's Treads (13391) | 7.5 |  |  | 1.6 | 9.1 | 9.4 | 9.5 | set partner |  |
| 27 | Ironweave Boots (22311) | 8.5 |  |  |  | 8.5 | 2.6 | 2.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 28 | Virtuous Sandals (226952) | 6.0 |  |  | 2.1 | 8.0 | 8.3 | 8.3 | guide |  |
| 32 | Devout Sandals (16691) | 3.9 |  |  | 3.2 | 7.1 | 7.3 | 7.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Stormcloth Boots (10039) | 4.7 |  |  |  | 4.7 | 4.9 | 4.9 | unvalued: set not in the sim |  |

## finger (26 of 597 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Rodrigo's Band (21563) | 14.5 |  |  |  | 14.5 | 15.2 | 15.2 | top |  |
| 2 | Don Mauricio's Band of Domination (22433) | 13.6 |  |  |  | 13.6 | 14.2 | 14.2 | top, guide |  |
| 3 | Don Julio's Band (19325) | 14.1 |  |  |  | 14.1 | 8.3 | 8.1 | top, current | yes |
| 4 | Eye of Orgrimmar (12545) | 13.4 |  |  |  | 13.4 | 14.0 | 14.0 | top, guide |  |
| 5 | Rune Band of Wizardry (22339) | 13.6 |  |  |  | 13.6 | 7.8 | 7.6 | top, current | yes |
| 6 | Channeler's Ring (272406) | 13.1 |  |  |  | 13.1 | 7.3 | 7.1 | top, guide |  |
| 7 | Maiden's Circle (13001) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top, guide |  |
| 8 | Band of the Damned (276073) | 9.6 |  |  |  | 9.6 | 10.0 | 10.0 | top, guide |  |
| 9 | Jereman's Bauble (275738) | 9.6 |  |  |  | 9.6 | 10.0 | 10.0 | top, guide |  |
| 10 | The Postmaster's Seal (13392) | 7.6 |  |  | 1.6 | 9.2 | 9.5 | 9.5 | top, guide |  |
| 11 | Amalgam's Band (22326) | 8.4 |  |  |  | 8.4 | 8.8 | 8.8 | top |  |
| 12 | Blood of the Martyr (17045) | 8.2 |  |  |  | 8.2 | 8.6 | 8.6 | top |  |
| 13 | Deep Rooted Ring (19109) | 8.2 |  |  |  | 8.2 | 8.6 | 8.6 | top |  |
| 14 | Advisor's Ring (19518) | 7.8 |  |  |  | 7.8 | 8.1 | 8.1 | top |  |
| 15 | Painweaver Band (13098) | 7.7 |  |  |  | 7.7 | 8.1 | 8.1 | top |  |
| 16 | Fordring's Seal (16058) | 7.5 |  |  |  | 7.5 | 7.8 | 7.8 | top |  |
| 17 | Ring of Demonic Guile (18314) | 7.7 |  |  |  | 7.7 | 1.7 | 1.5 | top, guide |  |
| 18 | Band of the Penitent (13217) | 7.3 |  |  |  | 7.3 | 7.7 | 7.7 | top |  |
| 19 | Band of Rumination (18103) | 7.3 |  |  |  | 7.3 | 7.6 | 7.6 | top |  |
| 20 | Venomvessel Ring (280015) | 7.4 |  |  |  | 7.4 | 0.7 | 0.5 | top |  |
| 21 | Seal of Rivendare (13345) | 6.7 |  |  |  | 6.7 | 7.0 | 7.0 | top |  |
| 22 | Advisor's Ring (19519) | 6.7 |  |  |  | 6.7 | 6.9 | 6.9 | top |  |
| 27 | Tarnished Elven Ring (18500) | 6.3 |  |  |  | 6.3 | 0.2 | 0.0 | guide |  |
| 60 | Signet of the Soulless Rider (284102) | 3.2 |  |  |  | 3.2 | 0.1 | -0.0 | unvalued: set not in the sim |  |
| 62 | Emperor's Seal of Intellect (11934, suffix 384) | 2.2 |  |  |  | 2.2 | 2.4 | 2.4 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 7.3 | 8.7 |  |  | 16.1 | 16.4 | 16.4 | top |  |
| 2 | Eye of the Beast (13968) | 7.3 | 8.7 |  |  | 16.0 | 16.4 | 16.3 | top, current |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.2 |  |  | 16.2 | 16.2 | 16.2 | top, current |  |
| 4 | Weakness Analyzer (272438) | 9.6 | 3.6 |  |  | 13.2 | 13.6 | 13.6 | top, guide |  |
| 5 | Briarwood Reed (12930) | 8.0 |  |  |  | 8.0 | 8.4 | 8.4 | top, guide |  |
| 6 | Jewel of the Guard Captain (270225) | 8.0 |  |  |  | 8.0 | 8.3 | 8.3 | top, guide |  |
| 7 | Bolt's Charged Eyeball (280032) | 0.0 | 7.3 |  |  | 7.3 | 7.3 | 7.3 | top |  |
| 8 | Smolderweb's Eye (13213) | 6.3 |  |  |  | 6.3 | 0.2 | 0.0 | top, guide |  |
| 9 | Zarla's Snack Pouch (276744) | 5.9 |  |  |  | 5.9 | 6.1 | 6.1 | top, guide |  |
| 10 | Everlook Pathcarver (274759) | 0.0 | 6.0 |  |  | 6.0 | 6.0 | 6.0 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 12 | Draconic Infused Emblem (22268) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top, guide |  |
| 13 | Rune of the Guard Captain (19120) | 4.4 |  |  |  | 4.4 | 0.1 | 0.0 | top, guide |  |
| 14 | Royal Seal of Eldre'Thalas (18469) | 3.7 |  |  |  | 3.7 | 3.9 | 3.9 | top |  |
| 15 | Serenity Field (272439) | 3.7 | -0.0 |  |  | 3.7 | 3.9 | 3.9 | top |  |
| 16 | Uther's Strength (11302) | 3.2 |  |  |  | 3.2 | 3.3 | 3.3 | top |  |
| 17 | Cannonball Runner (13382) | 3.2 |  |  |  | 3.2 | 0.1 | 0.0 | top, unvalued: unmodelled use |  |
| 18 | Smokey's Lighter (13171) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | top |  |
| 19 | Second Wind (11819) | 2.7 | -0.0 |  |  | 2.7 | 2.8 | 2.8 | top |  |
| 20 | Linken's Boomerang (11905) | 0.0 | 1.1 |  |  | 1.1 | 1.1 | 1.1 | top |  |
| 21 | Adaptive Combat Assistant (272437) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | top |  |
| 22 | Scalding Flamehoof (280074) | 0.7 |  |  |  | 0.7 | 0.8 | 0.8 | top |  |
| 23 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | top, unvalued: unmodelled use |  |
| 24 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 31 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 32 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 33 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Mindtap Talisman (18371) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | guide |  |
| 103 | Burst of Knowledge (11832) | -0.0 | -0.0 |  |  | -0.1 | -0.1 | -0.1 | guide |  |

## mainhand (39 of 539 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 64.6 |  |  |  | 64.6 | 67.4 | 67.4 | top, top two-hand, guide |  |
| 2 | Mindfang (20214) | 54.8 |  |  |  | 54.8 | 57.1 | 57.1 | top, top one-hand, current |  |
| 3 | Headmaster's Charge (13937) | 49.4 | 2.7 |  |  | 52.1 | 54.2 | 54.2 | top, top two-hand, guide |  |
| 4 | Hand of Edward the Odd (2243) | 50.0 |  |  |  | 50.0 | 52.1 | 52.1 | top, top one-hand |  |
| 5 | Nanaya's Control Spire (280023) | 49.5 |  |  |  | 49.5 | 51.7 | 51.7 | top, top two-hand, guide |  |
| 6 | Rod of the Ogre Magi (18534) | 49.2 |  |  |  | 49.2 | 51.4 | 51.4 | top, top two-hand, guide |  |
| 7 | Stoneflower Staff (18353) | 48.2 |  |  |  | 48.2 | 50.3 | 50.3 | top, top two-hand, guide |  |
| 8 | Blade of the New Moon (18372) | 47.7 |  |  |  | 47.7 | 49.7 | 49.8 | top, top one-hand, guide |  |
| 9 | Scepter of the Unholy (13349) | 47.3 |  |  |  | 47.3 | 49.3 | 49.3 | top, top one-hand, guide |  |
| 10 | Hand of the Zealous (276397) | 46.9 |  |  |  | 46.9 | 48.9 | 48.9 | top, top two-hand |  |
| 11 | Lord Valthalak's Staff of Command (22335) | 48.7 |  |  |  | 48.7 | 44.4 | 44.2 | top, top two-hand, guide |  |
| 12 | Witchblade (13964) | 45.2 |  |  |  | 45.2 | 47.2 | 47.2 | top, top one-hand, guide |  |
| 13 | Staff of Sorrow (280082) | 46.9 |  |  |  | 46.9 | 39.3 | 39.0 | top, top two-hand |  |
| 14 | Whiteout Staff (19101) | 44.1 |  |  |  | 44.1 | 46.1 | 46.1 | top, top two-hand |  |
| 15 | Grove Subjugator's Blade (287034) | 44.0 |  |  |  | 44.0 | 45.9 | 45.9 | top, top one-hand, guide |  |
| 16 | Kindling Stave (11750) | 41.5 |  |  |  | 41.5 | 43.4 | 43.4 | top, top two-hand |  |
| 17 | Trindlehaven Staff (13161) | 41.4 |  |  |  | 41.4 | 43.3 | 43.3 | top, top two-hand |  |
| 18 | Mastersmith's Hammer (18048) | 43.2 |  |  |  | 43.2 | 38.6 | 38.4 | top, top one-hand, guide |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 40.4 |  |  |  | 40.4 | 42.1 | 42.2 | top, top one-hand |  |
| 20 | Wisepaw Totem (274420) | 39.3 |  |  |  | 39.3 | 41.1 | 41.1 | top |  |
| 21 | Elderwild Construction Hammer (281586) | 38.1 |  |  |  | 38.1 | 39.8 | 39.8 | top one-hand, top |  |
| 22 | Dancing Sliver (15854) | 38.1 |  |  |  | 38.1 | 39.7 | 39.7 | top |  |
| 23 | Spire of the Stoneshaper (12532) | 37.4 |  |  |  | 37.4 | 39.1 | 39.1 | unvalued: unmodelled use |  |
| 24 | Energetic Rod (18321) | 37.1 |  |  |  | 37.1 | 38.7 | 38.7 | top one-hand |  |
| 75 | The Unstoppable Force (19323) | 15.4 |  |  |  | 15.4 | 16.1 | 16.1 | unvalued: unmodelled chance on hit |  |
| 83 | Heartseeker (12783) | 7.3 |  |  |  | 7.3 | 7.7 | 7.7 | guide |  |
| 87 | Greenhammer (279261) | 6.8 |  |  |  | 6.8 | 0.7 | 0.5 | guide |  |
| 119 | Fist of Stone (17733) | 0.4 |  |  |  | 0.4 | 0.5 | 0.5 | unvalued: unmodelled chance on hit |  |
| 133 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 140 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 141 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 142 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 144 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 150 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 156 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 160 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 176 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 177 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 527 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Shadow Force (19309) | 16.9 |  |  |  | 16.9 | 17.6 | 17.6 | top, current |  |
| 2 | Therazane's Touch (19315) | 15.5 |  |  |  | 15.5 | 16.2 | 16.2 | top |  |
| 3 | Obsidian Bauble (18316) | 13.0 |  |  |  | 13.0 | 13.5 | 13.5 | top, guide |  |
| 4 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 5 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top, guide |  |
| 6 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 12.3 |  |  |  | 12.3 | 12.8 | 12.8 | top |  |
| 7 | Drakestone of Shadow Wrath (10796, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 8 | Spirit of Aquementas (11904) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top, guide |  |
| 9 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 10 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 11 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 12 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 13 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 14 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 11.2 |  |  |  | 11.2 | 11.7 | 11.7 | top |  |
| 15 | Scepter of Interminable Focus (22329) | 11.6 |  |  |  | 11.6 | 9.0 | 8.8 | top, guide |  |
| 16 | Book of the Dead (13353) | 11.0 |  |  |  | 11.0 | 11.5 | 11.5 | top, guide: unmodelled use |  |
| 17 | Tome of the Lost (22253) | 10.9 |  |  |  | 10.9 | 11.4 | 11.4 | top, guide |  |
| 18 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 19 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 20 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 10.7 |  |  |  | 10.7 | 11.2 | 11.2 | top |  |
| 21 | Abjurer's Crystal of Shadow Wrath (9944, suffix 1849) | 10.2 |  |  |  | 10.2 | 10.6 | 10.6 | top |  |
| 38 | Penelope's Rose (15805) | 5.3 |  |  |  | 5.3 | 5.5 | 5.5 | guide |  |
| 53 | Lapidis Tankard of Tidesippe (4696) | 0.7 |  |  |  | 0.7 | 0.7 | 0.7 | guide: unmodelled use |  |
| 55 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (21 of 174 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skul's Ghastly Touch (13396) | 7.5 |  |  |  | 7.5 | 7.8 | 7.8 | top, guide |  |
| 2 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 7.0 |  |  |  | 7.0 | 7.3 | 7.3 | top, guide |  |
| 3 | Bonecreeper Stylus (13938) | 6.6 |  |  |  | 6.6 | 6.9 | 6.9 | top, guide |  |
| 4 | Ritssyn's Wand of Bad Mojo (22408) | 6.1 |  |  |  | 6.1 | 6.3 | 6.4 | top, current |  |
| 5 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 5.9 |  |  |  | 5.9 | 6.1 | 6.1 | top |  |
| 6 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 5.9 |  |  |  | 5.9 | 6.1 | 6.1 | top |  |
| 7 | Oblivion's Touch (18761) | 5.8 |  |  |  | 5.8 | 6.1 | 6.1 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 5.7 |  |  |  | 5.7 | 5.9 | 5.9 | top, guide |  |
| 9 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 5.4 |  |  |  | 5.4 | 5.6 | 5.6 | top |  |
| 10 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 5.4 |  |  |  | 5.4 | 5.6 | 5.6 | top |  |
| 11 | Lethtendris's Wand (18301) | 4.8 |  |  |  | 4.8 | 5.0 | 5.0 | top |  |
| 12 | Greater Eternal Wand (249237) | 4.8 |  |  |  | 4.8 | 5.0 | 5.0 | top |  |
| 13 | Tidesong Wand (276735) | 4.3 |  |  |  | 4.3 | 4.6 | 4.6 | top |  |
| 14 | Lesser Eternal Wand (249232) | 4.3 |  |  |  | 4.3 | 4.5 | 4.5 | top |  |
| 15 | Sparklance Wand (280031) | 3.7 |  |  |  | 3.7 | 3.8 | 3.8 | top |  |
| 16 | Satyr's Touch (287036) | 3.5 |  |  |  | 3.5 | 0.5 | 0.4 | top |  |
| 17 | Torch of Light (279246) | 3.2 |  |  |  | 3.2 | 3.3 | 3.3 | top, guide |  |
| 18 | Noxious Shooter (17745) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | top |  |
| 19 | Serpentine Skuller (12605) | 2.8 |  |  |  | 2.8 | 2.9 | 2.9 | top |  |
| 20 | Wand of Eternal Light (22254) | 2.4 |  |  |  | 2.4 | 2.6 | 2.6 | top |  |
| 21 | Banshee Finger (13534) | 1.4 |  |  |  | 1.4 | 1.5 | 1.5 | top |  |

