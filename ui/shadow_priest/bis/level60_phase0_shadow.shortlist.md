# Shortlist: shadow

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2a484de7ad48ddc8c05f`, in 21s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 3.8% (below 16% spell hit).

Final set: spell hit 3.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 7.2402, Hit 6.3967, SpellPenetration 1.4743, SpellPower 0.5248, ShadowPower 0.5248, SpellDamage 0.5248
- below 16% spell hit: Crit 7.6778, SpellPenetration 1.5767, SpellPower 0.5512, ShadowPower 0.5512, SpellDamage 0.5512, Hit 0.1956
- above 16% spell hit: Crit 7.6861, SpellPenetration 1.5779, SpellPower 0.5513, ShadowPower 0.5513, SpellDamage 0.5513, Intellect 0.1420

## head (31 of 375 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 23.9 |  |  | 2.0 | 25.9 | 27.2 | 27.2 | top, current | yes |
| 2 | Spellweaver's Turban (22267) | 23.7 |  |  |  | 23.7 | 18.4 | 18.2 | top, guide |  |
| 3 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 21.5 |  |  |  | 21.5 | 22.6 | 22.6 | top |  |
| 4 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 5 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top, guide |  |
| 6 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 7 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 8 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 9 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 10 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 11 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 12 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 13 | Cap of the Scarlet Savant (12752) | 17.8 |  |  |  | 17.8 | 18.9 | 18.9 | top |  |
| 14 | Virtuous Crown (226947) | 15.9 |  |  | 2.0 | 17.9 | 18.8 | 18.8 | top |  |
| 15 | Crimson Felt Hat (18727) | 17.4 |  |  |  | 17.4 | 18.3 | 18.3 | top, guide |  |
| 16 | Opulent Crown of Shadow Wrath (14281, suffix 1859) | 17.3 |  |  |  | 17.3 | 18.2 | 18.2 | top |  |
| 17 | Felcloth Hood (14111) | 17.1 |  |  |  | 17.1 | 18.0 | 18.0 | top, guide |  |
| 18 | Brewmancer Nightcap (276877) | 16.7 |  |  |  | 16.7 | 17.6 | 17.6 | top, guide |  |
| 19 | Abjurer's Hood of Shadow Wrath (9940, suffix 1858) | 16.3 |  |  |  | 16.3 | 17.1 | 17.1 | top |  |
| 20 | Duskwoven Turban of Shadow Wrath (10061, suffix 1858) | 16.3 |  |  |  | 16.3 | 17.1 | 17.1 | top |  |
| 23 | Dreadmist Mask (16698) | 11.0 |  |  | 3.1 | 14.1 | 14.7 | 14.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Cowl of Dark Ambition (280072) | 13.8 |  |  |  | 13.8 | 14.6 | 14.6 | guide |  |
| 26 | Magister's Crown (16686) | 10.2 |  |  | 3.1 | 13.3 | 13.9 | 13.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | The Postmaster's Band (13390) | 11.6 |  |  | 1.6 | 13.2 | 13.8 | 13.8 | set partner |  |
| 33 | Devout Crown (16693) | 7.4 |  |  | 3.1 | 10.5 | 10.9 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Sylvan Crown (22757) | 9.8 |  |  |  | 9.8 | 10.3 | 10.3 | guide |  |
| 38 | Mooncloth Circlet (14140) | 9.4 |  |  |  | 9.4 | 9.9 | 9.9 | guide |  |
| 39 | Ironweave Cowl (22302) | 8.7 |  |  |  | 8.7 | 9.2 | 9.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 44 | Crown of Caer Darrow (13986) | 4.9 |  |  |  | 4.9 | 5.2 | 5.2 | guide |  |
| 59 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Orb of the Darkmoon (19426) | 12.0 |  |  |  | 12.0 | 12.6 | 12.6 | top, current |  |
| 2 | Dark Advisor's Pendant (18691) | 11.9 |  |  |  | 11.9 | 12.5 | 12.5 | top, guide |  |
| 3 | Nacreous Shell Necklace (22403) | 12.5 |  |  |  | 12.5 | 6.6 | 6.4 | top, guide | yes |
| 4 | Emberfury Talisman (12929) | 10.7 |  |  |  | 10.7 | 11.3 | 11.3 | top |  |
| 5 | Anastari Heirloom (18728) | 9.3 |  |  |  | 9.3 | 9.8 | 9.9 | top |  |
| 6 | Tempest Talisman (18317) | 9.1 |  |  |  | 9.1 | 9.6 | 9.6 | top |  |
| 7 | Star of Mystaria (12103) | 9.5 |  |  |  | 9.5 | 1.5 | 1.3 | top, guide |  |
| 8 | Lady Maye's Pendant (14558) | 8.7 |  |  |  | 8.7 | 9.2 | 9.2 | top, guide |  |
| 9 | Beads of Ogre Mojo (22149) | 8.7 |  |  |  | 8.7 | 9.2 | 9.2 | top |  |
| 10 | Horn of Ve'han (275736) | 8.7 |  |  |  | 8.7 | 0.7 | 0.4 | top |  |
| 11 | Conqueror's Pendant (270126) | 8.0 |  |  |  | 8.0 | 8.4 | 8.5 | top |  |
| 12 | Archlight Talisman (15856) | 7.9 |  |  |  | 7.9 | 8.4 | 8.4 | top |  |
| 13 | Illegible Dogtags (274384) | 7.5 |  |  |  | 7.5 | 7.9 | 7.9 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 7.5 |  |  |  | 7.5 | 7.9 | 7.9 | top |  |
| 15 | Museum Keeper's Chain (281636) | 7.5 |  |  |  | 7.5 | 7.9 | 7.9 | top |  |
| 16 | Mark of Fordring (15411) | 7.2 |  |  |  | 7.2 | 7.7 | 7.7 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 6.9 |  |  |  | 6.9 | 0.7 | 0.5 | top |  |
| 18 | Beads of Ogre Might (22150) | 6.7 |  |  |  | 6.7 | 0.5 | 0.3 | top |  |
| 19 | Frost's Whisper Pendant (281281) | 6.3 |  |  |  | 6.3 | 6.6 | 6.6 | top |  |
| 20 | Pendant of Celerity (22340) | 6.4 |  |  |  | 6.4 | 0.2 | 0.0 | top |  |
| 21 | Sentimental Locket (276740) | 6.4 |  |  |  | 6.4 | 0.2 | 0.0 | top |  |
| 22 | Animated Chain Necklace (18723) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | top |  |
| 23 | Jeweled Amulet of Cainwyn (1443) | 5.6 |  |  |  | 5.6 | 5.9 | 5.9 | top |  |
| 24 | Courier's Clasp (279833) | 5.5 |  |  |  | 5.5 | 5.8 | 5.8 | top |  |
| 25 | Braided Seer Stones (282019) | 5.2 |  |  |  | 5.2 | 5.5 | 5.5 | top |  |
| 26 | Prismatic Pendant of the Sorcerer (12048, suffix 990403) | 5.0 |  |  |  | 5.0 | 5.3 | 5.3 | top |  |
| 70 | Drakefire Amulet (16309) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 76 | Lei of Lilies (1315) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 81 | Lady Alizabeth's Pendant (13002) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | guide |  |

## shoulder (27 of 345 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 23.4 |  |  |  | 23.4 | 24.7 | 24.7 | top, current | yes |
| 2 | Virtuous Epaulets (226955) | 18.4 |  |  | 2.0 | 20.4 | 14.8 | 14.7 | top, guide |  |
| 3 | Mantle of the Timbermaw (19050) | 17.9 |  |  |  | 17.9 | 18.9 | 18.9 | top, guide |  |
| 4 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top |  |
| 5 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top, guide |  |
| 6 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top |  |
| 7 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top |  |
| 8 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 9 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 10 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 11 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 12 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 13 | Felcloth Shoulders (14112) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top, guide |  |
| 14 | Shroud of the Nathrezim (18720) | 13.1 |  |  |  | 13.1 | 13.8 | 13.8 | top, guide |  |
| 15 | Argent Shoulders (19059) | 13.1 |  |  |  | 13.1 | 13.8 | 13.8 | top, guide |  |
| 16 | Burial Shawl (18681) | 12.8 |  |  |  | 12.8 | 13.5 | 13.5 | top, guide |  |
| 17 | Arachnidian Pauldrons of Shadow Wrath (14296, suffix 1853) | 12.6 |  |  |  | 12.6 | 13.2 | 13.2 | top |  |
| 18 | Duskwoven Amice of Shadow Wrath (10063, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 19 | Opulent Mantle of Shadow Wrath (14278, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 20 | Defiler's Epaulets (20176) | 9.3 |  |  | 2.4 | 11.7 | 12.2 | 12.2 | top |  |
| 21 | Dreadmist Mantle (16701) | 8.3 |  |  | 3.1 | 11.5 | 11.9 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Magister's Mantle (16689) | 7.4 |  |  | 3.1 | 10.5 | 10.9 | 10.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Necropile Mantle (14633) | 6.8 |  |  | 3.1 | 9.9 | 10.3 | 10.3 | set partner |  |
| 33 | Devout Mantle (16695) | 5.1 |  |  | 3.1 | 8.2 | 8.5 | 8.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Virtuous Mantle (226951) | 5.9 |  |  | 2.0 | 7.9 | 8.2 | 8.2 | guide |  |
| 37 | Ironweave Mantle (22305) | 6.8 |  |  |  | 6.8 | 7.2 | 7.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 53 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 923 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Fel Cape (279269) | 15.7 |  |  |  | 15.7 | 16.6 | 16.6 | top, guide |  |
| 2 | Arcanoweave Cloak (272411) | 15.9 |  |  |  | 15.9 | 10.2 | 10.0 | top, current | yes |
| 3 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 4 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top, guide |  |
| 5 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 6 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 7 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 8 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 9 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top, guide |  |
| 10 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 11 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 12 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 13 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 14 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 15 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 16 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 17 | Councillor's Cloak of Shadow Wrath (10098, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 21 | Engraved Cape of Shadow Wrath (10231, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 22 | Bonecaster's Cape of Shadow Wrath (14300, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 23 | Celestial Cape of Shadow Wrath (14313, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 24 | Grand Cloak of Shadow Wrath (15190, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 27 | Hide of the Wild (18510) | 9.0 |  |  |  | 9.0 | 9.5 | 9.5 | guide |  |
| 33 | Heliotrope Cloak (18496) | 8.6 |  |  |  | 8.6 | 9.1 | 9.1 | guide |  |
| 34 | Spritecaster Cape (11623) | 8.3 |  |  |  | 8.3 | 8.8 | 8.8 | guide |  |
| 35 | Shroud of the Exile (15421) | 7.9 |  |  |  | 7.9 | 8.3 | 8.3 | guide |  |
| 36 | Amplifying Cloak (18350) | 7.9 |  |  |  | 7.9 | 8.2 | 8.2 | guide |  |
| 40 | Chromatic Cloak (18509) | 7.6 |  |  |  | 7.6 | 8.1 | 8.1 | guide |  |
| 84 | Horseman's Unyielding Shroud (284100) | 0.5 |  |  |  | 0.5 | 0.5 | 0.6 | unvalued: set not in the sim |  |

## chest (31 of 828 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Alanna's Embrace (13314) | 22.9 |  |  |  | 22.9 | 24.2 | 24.3 | top, guide |  |
| 2 | Robe of Winter Night (14136) | 22.6 |  |  |  | 22.6 | 23.8 | 23.8 | top, guide | yes |
| 3 | Robes of Dark Summons (280057) | 23.1 |  |  |  | 23.1 | 12.5 | 12.2 | top, current |  |
| 4 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 21.5 |  |  |  | 21.5 | 22.6 | 22.6 | top |  |
| 5 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 21.5 |  |  |  | 21.5 | 22.6 | 22.6 | top |  |
| 6 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 21.5 |  |  |  | 21.5 | 22.6 | 22.6 | top, guide |  |
| 7 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 21.5 |  |  |  | 21.5 | 22.6 | 22.6 | top |  |
| 8 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 21.5 |  |  |  | 21.5 | 22.6 | 22.6 | top |  |
| 9 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 21.5 |  |  |  | 21.5 | 22.6 | 22.6 | top |  |
| 10 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 11 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 12 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 13 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 14 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 15 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 16 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 17 | Councillor's Tunic of Shadow Wrath (10104, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 18 | Mystical Robe of Shadow Wrath (10178, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 19 | Mystical Armor of Shadow Wrath (10181, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 20 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 21 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 22 | Felcloth Robe (14106) | 19.2 |  |  |  | 19.2 | 20.1 | 20.1 | guide |  |
| 33 | Robe of Everlasting Night (18385) | 16.3 |  |  |  | 16.3 | 17.2 | 17.2 | guide |  |
| 39 | The Postmaster's Tunic (13388) | 12.6 |  |  | 1.6 | 14.2 | 14.9 | 14.9 | set partner |  |
| 40 | Truefaith Vestments (14154) | 13.6 |  |  |  | 13.6 | 14.3 | 14.4 | guide |  |
| 41 | Magister's Robes (16688) | 10.4 |  |  | 3.1 | 13.5 | 14.1 | 14.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Necropile Robe (14626) | 10.3 |  |  | 3.1 | 13.4 | 14.0 | 14.0 | set partner |  |
| 46 | Dreadmist Robe (16700) | 8.0 |  |  | 3.1 | 11.1 | 11.7 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Devout Robe (16690) | 7.4 |  |  | 3.1 | 10.5 | 10.9 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Ironweave Robe (22301) | 7.3 |  |  |  | 7.3 | 7.8 | 7.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 90 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 303 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 12.9 |  |  |  | 12.9 | 13.6 | 13.6 | top | yes |
| 2 | Dryad's Wrist Bindings (19596) | 11.6 |  |  |  | 11.6 | 12.2 | 12.2 | top, guide |  |
| 3 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 4 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 5 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top, guide |  |
| 6 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top, current |  |
| 7 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top, guide |  |
| 8 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 9 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 10 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 11 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 12 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 13 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 14 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 8.9 |  |  |  | 8.9 | 9.4 | 9.4 | top |  |
| 15 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 8.9 |  |  |  | 8.9 | 9.4 | 9.4 | top |  |
| 16 | Necropile Cuffs (14629) | 5.1 |  |  | 3.1 | 8.2 | 8.5 | 8.5 | top |  |
| 17 | Netherpearl Cuffs (254067) | 8.0 |  |  |  | 8.0 | 8.4 | 8.5 | top, guide |  |
| 18 | Magister's Bindings (16683) | 4.9 |  |  | 3.1 | 8.1 | 8.4 | 8.4 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Virtuous Wraps (226953) | 6.0 |  |  | 2.0 | 8.0 | 8.3 | 8.3 | top, guide |  |
| 20 | Sublime Wristguards (18497) | 7.9 |  |  |  | 7.9 | 8.3 | 8.3 | top, guide |  |
| 21 | Dreadmist Bracers (16703) | 4.5 |  |  | 3.1 | 7.6 | 7.9 | 7.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Runecloth Cuffs (254123) | 7.1 |  |  |  | 7.1 | 7.5 | 7.5 | guide |  |
| 24 | Virtuous Bracers (226949) | 4.7 |  |  | 2.0 | 6.7 | 6.9 | 6.9 | guide |  |
| 25 | Devout Bracers (16697) | 3.4 |  |  | 3.1 | 6.6 | 6.8 | 6.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Shallow Bindings (275390) | 6.1 |  |  |  | 6.1 | 6.4 | 6.4 | guide |  |
| 28 | Manacle Cuffs (11962) | 5.7 |  |  |  | 5.7 | 6.0 | 6.0 | guide |  |
| 32 | Ironweave Bracers (22313) | 4.8 |  |  |  | 4.8 | 1.8 | 1.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (27 of 357 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Felcloth Gloves (18407) | 17.7 |  |  |  | 17.7 | 18.6 | 18.6 | top, guide | yes |
| 2 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top, guide |  |
| 3 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top, current |  |
| 4 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 5 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 6 | Sandworm Skin Gloves (20716) | 15.1 |  |  |  | 15.1 | 15.9 | 15.9 | top |  |
| 7 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 14.2 |  |  |  | 14.2 | 14.9 | 14.9 | top |  |
| 8 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 14.2 |  |  |  | 14.2 | 14.9 | 14.9 | top |  |
| 9 | Virtuous Hands (226958) | 12.1 |  |  | 2.0 | 14.1 | 14.8 | 14.8 | top, guide |  |
| 10 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 11 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 12 | Hands of Power (13253) | 13.3 |  |  |  | 13.3 | 13.9 | 13.9 | top, guide |  |
| 13 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 12.6 |  |  |  | 12.6 | 13.2 | 13.2 | top |  |
| 14 | Compound Gloves (287018) | 12.7 |  |  |  | 12.7 | 6.9 | 6.7 | top |  |
| 15 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 16 | Opulent Gloves of Shadow Wrath (14282, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 17 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 18 | Black Gloves (254101) | 11.7 |  |  |  | 11.7 | 12.3 | 12.3 | top, guide |  |
| 19 | Earth Warder's Gloves (21318) | 11.5 |  |  |  | 11.5 | 12.1 | 12.1 | top |  |
| 20 | Gordok's Handwraps (18369) | 11.3 |  |  |  | 11.3 | 11.9 | 12.0 | top |  |
| 21 | Dreadmist Wraps (16705) | 8.1 |  |  | 3.1 | 11.2 | 5.1 | 5.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Gloves of Shadowy Mist (18306) | 10.6 |  |  |  | 10.6 | 11.1 | 11.1 | top |  |
| 23 | Mana Shaping Handwraps (22256) | 10.2 |  |  |  | 10.2 | 10.7 | 10.8 | guide |  |
| 26 | Magister's Gloves (16684) | 5.9 |  |  | 3.1 | 9.0 | 9.3 | 9.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Virtuous Mitts (226950) | 6.1 |  |  | 2.0 | 8.1 | 8.4 | 8.4 | set partner |  |
| 33 | Devout Gloves (16692) | 4.3 |  |  | 3.1 | 7.4 | 7.6 | 7.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironweave Gloves (22304) | 6.5 |  |  |  | 6.5 | 7.0 | 7.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (27 of 312 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 22.5 |  |  |  | 22.5 | 17.1 | 16.9 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 20.3 |  |  |  | 20.3 | 21.4 | 21.4 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 15.7 |  |  | 2.4 | 18.1 | 19.0 | 19.0 | top |  |
| 4 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 5 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top, guide |  |
| 6 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 7 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 14.2 |  |  |  | 14.2 | 14.9 | 14.9 | top |  |
| 8 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 14.2 |  |  |  | 14.2 | 14.9 | 14.9 | top |  |
| 9 | Ban'thok Sash (11662) | 14.4 |  |  |  | 14.4 | 8.6 | 8.5 | top, guide |  |
| 10 | Magician's Cord (272393) | 13.6 |  |  |  | 13.6 | 14.4 | 14.4 | top, guide |  |
| 11 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 12 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 13 | Defiler's Cloth Girdle (20165) | 12.9 |  |  |  | 12.9 | 13.6 | 13.6 | top |  |
| 14 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 12.6 |  |  |  | 12.6 | 13.2 | 13.2 | top |  |
| 15 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 12.6 |  |  |  | 12.6 | 13.2 | 13.2 | top |  |
| 16 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 17 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 18 | Dustfeather Sash (12589) | 11.8 |  |  |  | 11.8 | 12.5 | 12.5 | top |  |
| 19 | Black Waistcord (254087) | 11.6 |  |  |  | 11.6 | 12.2 | 12.3 | top, guide |  |
| 20 | Dreadmist Belt (16702) | 8.5 |  |  | 3.1 | 11.6 | 12.1 | 12.1 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Magister's Belt (16685) | 8.2 |  |  | 3.1 | 11.3 | 11.8 | 11.8 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Virtuous Cord (226954) | 8.0 |  |  | 2.0 | 10.0 | 10.5 | 10.5 | guide |  |
| 29 | Thuzadin Sash (18740) | 8.3 |  |  |  | 8.3 | 8.8 | 8.8 | guide |  |
| 30 | Devout Belt (16696) | 4.9 |  |  | 3.1 | 8.1 | 8.3 | 8.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Virtuous Belt (226948) | 5.9 |  |  | 2.0 | 7.9 | 8.2 | 8.2 | set partner |  |
| 32 | Wisdom of the Timbermaw (19047) | 7.7 |  |  |  | 7.7 | 8.0 | 8.0 | guide |  |
| 35 | Ironweave Belt (22306) | 6.5 |  |  |  | 6.5 | 7.0 | 7.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (27 of 385 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top |  |
| 2 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top, guide |  |
| 3 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 21.0 |  |  |  | 21.0 | 22.0 | 22.1 | top, current | yes |
| 4 | Leggings of Torment (22342) | 20.6 |  |  |  | 20.6 | 21.7 | 21.7 | top, guide |  |
| 5 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 20.5 |  |  |  | 20.5 | 21.5 | 21.5 | top |  |
| 6 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 7 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 19.4 |  |  |  | 19.4 | 20.4 | 20.4 | top |  |
| 8 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 9 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 18.9 |  |  |  | 18.9 | 19.8 | 19.8 | top |  |
| 10 | Outrider's Silk Leggings (22747) | 18.1 |  |  |  | 18.1 | 19.1 | 19.1 | top |  |
| 11 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 17.8 |  |  |  | 17.8 | 18.7 | 18.7 | top |  |
| 12 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 17.8 |  |  |  | 17.8 | 18.7 | 18.7 | top |  |
| 13 | Skyshroud Leggings (13170) | 17.8 |  |  |  | 17.8 | 18.7 | 18.7 | top, guide |  |
| 14 | Virtuous Leggings (226956) | 15.8 |  |  | 2.0 | 17.8 | 18.6 | 18.6 | top, guide |  |
| 15 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 17.3 |  |  |  | 17.3 | 18.2 | 18.2 | top |  |
| 16 | Opulent Leggings of Shadow Wrath (14283, suffix 1859) | 17.3 |  |  |  | 17.3 | 18.2 | 18.2 | top |  |
| 17 | Gaea's Leggings of Shadow Wrath (14274, suffix 1858) | 16.3 |  |  |  | 16.3 | 17.1 | 17.1 | top |  |
| 18 | Abjurer's Pants of Shadow Wrath (9942, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top |  |
| 19 | Felcloth Pants (14107) | 15.3 |  |  |  | 15.3 | 16.0 | 16.0 | top |  |
| 20 | Magister's Leggings (16687) | 11.9 |  |  | 3.1 | 15.0 | 9.8 | 9.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Spellshock Leggings (9484) | 13.8 |  |  |  | 13.8 | 14.5 | 14.5 | top |  |
| 27 | Dreadmist Leggings (16699) | 8.7 |  |  | 3.1 | 11.9 | 12.3 | 12.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | The Postmaster's Trousers (13389) | 10.0 |  |  | 1.6 | 11.5 | 12.1 | 12.1 | set partner |  |
| 30 | Necropile Leggings (14632) | 7.4 |  |  | 3.1 | 10.5 | 10.9 | 10.9 | set partner |  |
| 35 | Virtuous Skirt (226946) | 8.0 |  |  | 2.0 | 10.0 | 10.4 | 10.4 | set partner |  |
| 36 | Devout Skirt (16694) | 6.7 |  |  | 3.1 | 9.8 | 10.1 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironweave Pants (22303) | 9.3 |  |  |  | 9.3 | 3.3 | 3.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (28 of 358 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Slippers (226959) | 14.1 |  |  | 2.0 | 16.1 | 16.9 | 16.9 | top, guide |  |
| 2 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top |  |
| 3 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top, current |  |
| 4 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 15.7 |  |  |  | 15.7 | 16.5 | 16.5 | top | yes |
| 5 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 6 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 7 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 8 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 13.6 |  |  |  | 13.6 | 14.3 | 14.3 | top |  |
| 9 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 12.6 |  |  |  | 12.6 | 13.2 | 13.2 | top |  |
| 10 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 12.6 |  |  |  | 12.6 | 13.2 | 13.2 | top |  |
| 11 | Omnicast Boots (11822) | 12.4 |  |  |  | 12.4 | 13.1 | 13.1 | top, guide |  |
| 12 | Black Sandals (254113) | 12.2 |  |  |  | 12.2 | 12.8 | 12.9 | top, guide |  |
| 13 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 14 | Opulent Boots of Shadow Wrath (14285, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 15 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 16 | Dragonrider Boots (18102) | 11.8 |  |  |  | 11.8 | 12.4 | 12.4 | top, guide |  |
| 17 | Necropile Boots (14631) | 8.7 |  |  | 3.1 | 11.8 | 12.3 | 12.3 | top |  |
| 18 | Venomspew Footpads (275606) | 11.5 |  |  |  | 11.5 | 12.1 | 12.1 | top, guide |  |
| 19 | Maleki's Footwraps (18735) | 11.1 |  |  |  | 11.1 | 11.7 | 11.7 | top |  |
| 20 | Kayser's Boots of Precision (22231) | 11.3 |  |  |  | 11.3 | 5.4 | 5.2 | top, guide |  |
| 21 | Defiler's Cloth Boots (20159) | 8.0 |  |  | 2.4 | 10.4 | 10.8 | 10.8 | top |  |
| 22 | Magister's Boots (16682) | 6.9 |  |  | 3.1 | 10.0 | 10.4 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Dreadmist Sandals (16704) | 6.3 |  |  | 3.1 | 9.4 | 9.8 | 9.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | The Postmaster's Treads (13391) | 7.3 |  |  | 1.6 | 8.8 | 9.2 | 9.3 | set partner |  |
| 27 | Ironweave Boots (22311) | 8.5 |  |  |  | 8.5 | 2.5 | 2.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 28 | Virtuous Sandals (226952) | 5.8 |  |  | 2.0 | 7.8 | 8.1 | 8.2 | guide |  |
| 32 | Devout Sandals (16691) | 3.8 |  |  | 3.1 | 6.9 | 7.1 | 7.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Stormcloth Boots (10039) | 4.6 |  |  |  | 4.6 | 4.8 | 4.8 | unvalued: set not in the sim |  |

## finger (28 of 612 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 16.6 |  |  |  | 16.6 | 17.5 | 17.6 | top, guide | yes |
| 2 | Watcher's Signet of Brilliance (275977) | 15.5 |  |  |  | 15.5 | 16.4 | 16.4 | top, current | yes |
| 3 | Don Rodrigo's Band (21563) | 14.8 |  |  |  | 14.8 | 15.8 | 15.8 | top |  |
| 4 | Don Mauricio's Band of Domination (22433) | 13.4 |  |  |  | 13.4 | 14.2 | 14.2 | top, guide |  |
| 5 | Eye of Orgrimmar (12545) | 13.3 |  |  |  | 13.3 | 14.1 | 14.1 | top, current |  |
| 6 | Don Julio's Band (19325) | 14.0 |  |  |  | 14.0 | 8.3 | 8.1 | top |  |
| 7 | Tracker's Signet of Brilliance (275973) | 12.8 |  |  |  | 12.8 | 13.5 | 13.5 | top |  |
| 8 | Rune Band of Wizardry (22339) | 13.5 |  |  |  | 13.5 | 7.6 | 7.5 | top, guide |  |
| 9 | Channeler's Ring (272406) | 13.0 |  |  |  | 13.0 | 7.1 | 6.9 | top, guide |  |
| 10 | Initiate's Signet of Brilliance (275969) | 11.7 |  |  |  | 11.7 | 12.3 | 12.4 | top |  |
| 11 | Maiden's Circle (13001) | 10.4 |  |  |  | 10.4 | 10.9 | 10.9 | top, guide |  |
| 12 | Band of the Damned (276073) | 9.4 |  |  |  | 9.4 | 9.8 | 9.8 | top, guide |  |
| 13 | Jereman's Bauble (275738) | 9.4 |  |  |  | 9.4 | 9.8 | 9.8 | top, guide |  |
| 14 | The Postmaster's Seal (13392) | 7.5 |  |  | 1.6 | 9.0 | 9.4 | 9.4 | top, guide |  |
| 15 | Amalgam's Band (22326) | 8.2 |  |  |  | 8.2 | 8.7 | 8.7 | top |  |
| 16 | Blood of the Martyr (17045) | 8.0 |  |  |  | 8.0 | 8.4 | 8.5 | top |  |
| 17 | Deep Rooted Ring (19109) | 8.0 |  |  |  | 8.0 | 8.4 | 8.5 | top |  |
| 18 | Painweaver Band (13098) | 7.6 |  |  |  | 7.6 | 8.0 | 8.1 | top |  |
| 19 | Advisor's Ring (19518) | 7.6 |  |  |  | 7.6 | 8.0 | 8.0 | top |  |
| 20 | Ring of Demonic Guile (18314) | 7.7 |  |  |  | 7.7 | 1.6 | 1.4 | top, guide |  |
| 21 | Band of the Penitent (13217) | 7.2 |  |  |  | 7.2 | 7.7 | 7.7 | top |  |
| 22 | Fordring's Seal (16058) | 7.3 |  |  |  | 7.3 | 7.7 | 7.7 | top |  |
| 23 | Band of Rumination (18103) | 7.2 |  |  |  | 7.2 | 7.7 | 7.7 | top |  |
| 26 | Warden's Signet of Ferocity (275981) | 6.9 |  |  |  | 6.9 | 0.8 | 0.6 | guide |  |
| 36 | Tarnished Elven Ring (18500) | 6.4 |  |  |  | 6.4 | 0.2 | 0.0 | guide |  |
| 72 | Signet of the Soulless Rider (284102) | 3.2 |  |  |  | 3.2 | 0.1 | -0.0 | unvalued: set not in the sim |  |
| 74 | Emperor's Seal of Intellect (11934, suffix 384) | 2.2 |  |  |  | 2.2 | 2.3 | 2.3 | guide |  |
| 138 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 7.2 | 9.8 |  |  | 17.0 | 17.4 | 17.4 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.1 |  |  | 16.1 | 16.1 | 16.1 | top, current | yes |
| 3 | Blackhand's Breadth (13965) | 7.2 | 7.7 |  |  | 14.9 | 15.3 | 15.4 | top |  |
| 4 | Weakness Analyzer (272438) | 9.4 | 2.4 |  |  | 11.9 | 12.3 | 12.3 | top, guide |  |
| 5 | Briarwood Reed (12930) | 7.9 |  |  |  | 7.9 | 8.3 | 8.3 | top, guide |  |
| 6 | Jewel of the Guard Captain (270225) | 7.8 |  |  |  | 7.8 | 8.2 | 8.3 | top, guide |  |
| 7 | Bolt's Charged Eyeball (280032) | 0.0 | 7.4 |  |  | 7.4 | 7.4 | 7.4 | top |  |
| 8 | Everlook Delivery Bot (274760) | 0.0 | 6.9 |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 9 | Smolderweb's Eye (13213) | 6.4 |  |  |  | 6.4 | 0.2 | 0.0 | top, guide |  |
| 10 | Zarla's Snack Pouch (276744) | 5.8 |  |  |  | 5.8 | 6.1 | 6.1 | top, guide |  |
| 11 | Draconic Infused Emblem (22268) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top, guide |  |
| 12 | Rune of the Guard Captain (19120) | 4.5 |  |  |  | 4.5 | 0.1 | 0.0 | top, guide |  |
| 13 | Royal Seal of Eldre'Thalas (18469) | 3.7 |  |  |  | 3.7 | 3.9 | 3.9 | top |  |
| 14 | Smokey's Lighter (13171) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 15 | Serenity Field (272439) | 3.7 | -0.3 |  |  | 3.4 | 3.6 | 3.6 | top |  |
| 16 | Uther's Strength (11302) | 3.1 |  |  |  | 3.1 | 3.3 | 3.3 | top |  |
| 17 | Cannonball Runner (13382) | 3.2 |  |  |  | 3.2 | 0.1 | 0.0 | top, unvalued: unmodelled use |  |
| 18 | Everlook Pathcarver (274759) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | top |  |
| 19 | Second Wind (11819) | 2.6 | -0.0 |  |  | 2.6 | 2.7 | 2.7 | top |  |
| 20 | Linken's Boomerang (11905) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | top |  |
| 21 | Scalding Flamehoof (280074) | 0.7 |  |  |  | 0.7 | 0.7 | 0.7 | top |  |
| 22 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.5 | 0.5 | top, unvalued: unmodelled use |  |
| 23 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | top, unvalued: unmodelled use |  |
| 30 | Burst of Knowledge (11832) | -0.0 | 0.0 |  |  | 0.0 | -0.0 | -0.0 | guide |  |
| 33 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 34 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 101 | Mindtap Talisman (18371) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | guide |  |

## mainhand (39 of 539 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 63.4 |  |  |  | 63.4 | 66.7 | 66.8 | top, top two-hand, guide |  |
| 2 | Mindfang (20214) | 53.7 |  |  |  | 53.7 | 56.5 | 56.5 | top, top one-hand, guide | yes |
| 3 | Headmaster's Charge (13937) | 48.4 | 2.7 |  |  | 51.1 | 53.5 | 53.6 | top, top two-hand, guide |  |
| 4 | Nanaya's Control Spire (280023) | 49.2 |  |  |  | 49.2 | 51.8 | 51.8 | top, top two-hand, guide |  |
| 5 | Hand of Edward the Odd (2243) | 49.0 |  |  |  | 49.0 | 51.4 | 51.4 | top, top one-hand |  |
| 6 | Rod of the Ogre Magi (18534) | 48.2 |  |  |  | 48.2 | 50.8 | 50.8 | top, top two-hand, guide |  |
| 7 | Stoneflower Staff (18353) | 47.2 |  |  |  | 47.2 | 49.7 | 49.7 | top, top two-hand, guide |  |
| 8 | Blade of the New Moon (18372) | 46.7 |  |  |  | 46.7 | 49.1 | 49.1 | top, top one-hand, current |  |
| 9 | Scepter of the Unholy (13349) | 46.4 |  |  |  | 46.4 | 48.7 | 48.7 | top, top one-hand, guide |  |
| 10 | Hand of the Zealous (276397) | 45.9 |  |  |  | 45.9 | 48.3 | 48.4 | top, top two-hand |  |
| 11 | Lord Valthalak's Staff of Command (22335) | 47.8 |  |  |  | 47.8 | 43.7 | 43.6 | top, top two-hand, guide |  |
| 12 | Witchblade (13964) | 44.8 |  |  |  | 44.8 | 47.1 | 47.1 | top, top one-hand, guide |  |
| 13 | Staff of Sorrow (280082) | 46.3 |  |  |  | 46.3 | 38.8 | 38.5 | top, top two-hand |  |
| 14 | Grove Subjugator's Blade (287034) | 43.2 |  |  |  | 43.2 | 45.4 | 45.4 | top, top one-hand, guide |  |
| 15 | Whiteout Staff (19101) | 43.1 |  |  |  | 43.1 | 45.4 | 45.4 | top, top two-hand |  |
| 16 | Kindling Stave (11750) | 40.7 |  |  |  | 40.7 | 42.9 | 42.9 | top, top two-hand |  |
| 17 | Trindlehaven Staff (13161) | 40.5 |  |  |  | 40.5 | 42.6 | 42.6 | top, top two-hand |  |
| 18 | Mastersmith's Hammer (18048) | 42.5 |  |  |  | 42.5 | 38.1 | 37.9 | top, top one-hand, guide |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 39.6 |  |  |  | 39.6 | 41.6 | 41.6 | top, top one-hand |  |
| 20 | Wisepaw Totem (274420) | 38.4 |  |  |  | 38.4 | 40.4 | 40.5 | top |  |
| 21 | Elderwild Construction Hammer (281586) | 37.3 |  |  |  | 37.3 | 39.2 | 39.2 | top one-hand, top |  |
| 22 | Dancing Sliver (15854) | 37.3 |  |  |  | 37.3 | 39.1 | 39.2 | top |  |
| 23 | Spire of the Stoneshaper (12532) | 36.6 |  |  |  | 36.6 | 38.5 | 38.5 | unvalued: unmodelled use |  |
| 24 | Energetic Rod (18321) | 36.4 |  |  |  | 36.4 | 38.2 | 38.2 | top one-hand |  |
| 76 | The Unstoppable Force (19323) | 15.1 |  |  |  | 15.1 | 16.1 | 16.1 | unvalued: unmodelled chance on hit |  |
| 83 | Heartseeker (12783) | 7.2 |  |  |  | 7.2 | 7.7 | 7.7 | guide |  |
| 87 | Greenhammer (279261) | 6.8 |  |  |  | 6.8 | 0.7 | 0.5 | guide |  |
| 119 | Fist of Stone (17733) | 0.4 |  |  |  | 0.4 | 0.4 | 0.5 | unvalued: unmodelled chance on hit |  |
| 135 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 142 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 143 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 144 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 146 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 152 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 158 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 162 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 168 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 178 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 179 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (24 of 527 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Shadow Force (19309) | 16.5 |  |  |  | 16.5 | 17.4 | 17.4 | top, guide | yes |
| 2 | Therazane's Touch (19315) | 15.2 |  |  |  | 15.2 | 16.0 | 16.0 | top |  |
| 3 | Obsidian Bauble (18316) | 12.7 |  |  |  | 12.7 | 13.4 | 13.4 | top, guide |  |
| 4 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top |  |
| 5 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top, guide |  |
| 6 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 12.1 |  |  |  | 12.1 | 12.7 | 12.7 | top, current |  |
| 7 | Drakestone of Shadow Wrath (10796, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 8 | Spirit of Aquementas (11904) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top, guide |  |
| 9 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 10 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 11 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 12 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 13 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 14 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top |  |
| 15 | Scepter of Interminable Focus (22329) | 11.5 |  |  |  | 11.5 | 8.9 | 8.8 | top, guide |  |
| 16 | Book of the Dead (13353) | 10.7 |  |  |  | 10.7 | 11.3 | 11.3 | top, guide: unmodelled use |  |
| 17 | Tome of the Lost (22253) | 10.7 |  |  |  | 10.7 | 11.2 | 11.3 | top, guide |  |
| 18 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 19 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 20 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 10.5 |  |  |  | 10.5 | 11.0 | 11.0 | top |  |
| 21 | Abjurer's Crystal of Shadow Wrath (9944, suffix 1849) | 10.0 |  |  |  | 10.0 | 10.5 | 10.5 | top |  |
| 38 | Penelope's Rose (15805) | 5.2 |  |  |  | 5.2 | 5.4 | 5.4 | guide |  |
| 53 | Lapidis Tankard of Tidesippe (4696) | 0.7 |  |  |  | 0.7 | 0.7 | 0.7 | guide: unmodelled use |  |
| 55 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (21 of 174 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Skul's Ghastly Touch (13396) | 7.3 |  |  |  | 7.3 | 7.7 | 7.7 | top, guide |  |
| 2 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 6.8 |  |  |  | 6.8 | 7.2 | 7.2 | top, guide |  |
| 3 | Bonecreeper Stylus (13938) | 6.4 |  |  |  | 6.4 | 6.8 | 6.8 | top, guide |  |
| 4 | Ritssyn's Wand of Bad Mojo (22408) | 6.0 |  |  |  | 6.0 | 6.3 | 6.3 | top, current | yes |
| 5 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 5.8 |  |  |  | 5.8 | 6.1 | 6.1 | top |  |
| 6 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 5.8 |  |  |  | 5.8 | 6.1 | 6.1 | top |  |
| 7 | Felflick's Fire Flicker (275837) | 5.7 |  |  |  | 5.7 | 6.0 | 6.0 | top, guide |  |
| 8 | Oblivion's Touch (18761) | 5.7 |  |  |  | 5.7 | 6.0 | 6.0 | top, guide |  |
| 9 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 5.2 |  |  |  | 5.2 | 5.5 | 5.5 | top |  |
| 10 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 5.2 |  |  |  | 5.2 | 5.5 | 5.5 | top |  |
| 11 | Lethtendris's Wand (18301) | 4.7 |  |  |  | 4.7 | 5.0 | 5.0 | top |  |
| 12 | Greater Eternal Wand (249237) | 4.7 |  |  |  | 4.7 | 5.0 | 5.0 | top |  |
| 13 | Tidesong Wand (276735) | 4.3 |  |  |  | 4.3 | 4.5 | 4.5 | top |  |
| 14 | Lesser Eternal Wand (249232) | 4.2 |  |  |  | 4.2 | 4.4 | 4.4 | top |  |
| 15 | Sparklance Wand (280031) | 3.6 |  |  |  | 3.6 | 3.8 | 3.8 | top |  |
| 16 | Satyr's Touch (287036) | 3.5 |  |  |  | 3.5 | 0.5 | 0.4 | top |  |
| 17 | Torch of Light (279246) | 3.1 |  |  |  | 3.1 | 3.3 | 3.3 | top, guide |  |
| 18 | Serpentine Skuller (12605) | 2.9 |  |  |  | 2.9 | 3.2 | 3.2 | top |  |
| 19 | Noxious Shooter (17745) | 2.8 |  |  |  | 2.8 | 3.0 | 3.0 | top |  |
| 20 | Wand of Eternal Light (22254) | 2.4 |  |  |  | 2.4 | 2.5 | 2.5 | top |  |
| 21 | Banshee Finger (13534) | 1.5 |  |  |  | 1.5 | 1.6 | 1.6 | top |  |

