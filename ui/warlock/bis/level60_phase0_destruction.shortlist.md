# Shortlist: destruction

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `eceabfb1c2402346184e`, in 27s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 10.0% (below 16% spell hit).

Final set: spell hit 10.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Hit 8.8504, Crit 7.5859, SpellPenetration 0.9496, SpellPower 0.7476, SpellDamage 0.7476, ShadowPower 0.6219
- below 16% spell hit: Hit 9.6718, Crit 7.5414, SpellPenetration 0.9972, SpellPower 0.7732, SpellDamage 0.7732, ShadowPower 0.6449
- above 16% spell hit: Crit 8.1917, SpellPenetration 1.0436, SpellPower 0.7982, SpellDamage 0.7982, ShadowPower 0.6670, Intellect 0.2620

## head (31 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spellweaver's Turban (22267) | 34.0 |  |  |  | 34.0 | 36.8 | 27.2 | top, current | yes |
| 2 | Deathmist Mask (226909) | 27.0 |  |  | 2.9 | 29.9 | 32.3 | 23.6 | top, guide |  |
| 3 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 25.5 |  |  |  | 25.5 | 26.4 | 27.3 | top |  |
| 4 | Crimson Felt Hat (18727) | 24.8 |  |  |  | 24.8 | 26.8 | 27.2 | top, guide |  |
| 5 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 6 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top, guide |  |
| 7 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 8 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 9 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 23.0 |  |  |  | 23.0 | 23.9 | 24.7 | top |  |
| 10 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 23.0 |  |  |  | 23.0 | 23.9 | 24.7 | top |  |
| 11 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 22.4 |  |  |  | 22.4 | 23.2 | 24.0 | top |  |
| 12 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 22.4 |  |  |  | 22.4 | 23.2 | 24.0 | top |  |
| 13 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 22.4 |  |  |  | 22.4 | 23.2 | 24.0 | top |  |
| 14 | Felcloth Hood (14111) | 20.6 |  |  |  | 20.6 | 21.7 | 22.6 | top, guide |  |
| 15 | Dreadmist Mask (16698) | 15.4 |  |  | 4.5 | 19.9 | 22.3 | 22.5 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Opulent Crown of Shadow Wrath (14281, suffix 1859) | 20.5 |  |  |  | 20.5 | 21.3 | 22.0 | top |  |
| 17 | Cap of the Scarlet Savant (12752) | 19.1 |  |  |  | 19.1 | 19.9 | 21.6 | top |  |
| 18 | Spellpower Goggles Xtreme Plus (15999) | 20.2 |  |  |  | 20.2 | 20.9 | 21.6 | top, guide |  |
| 19 | The Postmaster's Band (13390) | 16.5 |  |  | 2.2 | 18.7 | 21.1 | 21.4 | top, guide |  |
| 20 | Brewmancer Nightcap (276877) | 19.6 |  |  |  | 19.6 | 20.6 | 21.4 | top, guide |  |
| 21 | Magister's Crown (16686) | 14.1 |  |  | 4.5 | 18.6 | 20.2 | 21.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Cowl of Dark Ambition (280072) | 18.8 |  |  |  | 18.8 | 20.1 | 21.0 | guide |  |
| 23 | Duskwoven Turban of Magic (10061, suffix 990496) | 19.4 |  |  |  | 19.4 | 20.1 | 20.8 | top |  |
| 24 | Abjurer's Hood of Shadow Wrath (9940, suffix 1858) | 19.3 |  |  |  | 19.3 | 20.0 | 20.7 | top |  |
| 25 | Dreamweave Circlet (10041) | 18.1 |  |  |  | 18.1 | 20.1 | 20.2 | guide |  |
| 27 | Devout Crown (16693) | 10.5 |  |  | 4.5 | 15.0 | 17.5 | 17.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Crown of Maldazzar (284065) | 14.9 |  |  |  | 14.9 | 15.5 | 16.0 | guide |  |
| 35 | Mooncloth Circlet (14140) | 13.3 |  |  |  | 13.3 | 15.0 | 14.6 | guide |  |
| 41 | Ironweave Cowl (22302) | 11.2 |  |  |  | 11.2 | 12.1 | 12.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 58 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nacreous Shell Necklace (22403) | 17.1 |  |  |  | 17.1 | 18.6 | 9.3 | top, guide | yes |
| 2 | Orb of the Darkmoon (19426) | 16.8 |  |  |  | 16.8 | 18.0 | 18.1 | top, current |  |
| 3 | Dark Advisor's Pendant (18691) | 14.0 |  |  |  | 14.0 | 14.8 | 15.4 | top, guide |  |
| 4 | Star of Mystaria (12103) | 13.2 |  |  |  | 13.2 | 15.1 | 2.3 | top, guide |  |
| 5 | Lady Maye's Pendant (14558) | 11.9 |  |  |  | 11.9 | 13.1 | 13.8 | top |  |
| 6 | Beads of Ogre Mojo (22149) | 12.1 |  |  |  | 12.1 | 12.9 | 13.5 | top, guide |  |
| 7 | Emberfury Talisman (12929) | 12.1 |  |  |  | 12.1 | 12.2 | 13.0 | top, guide |  |
| 8 | Horn of Ve'han (275736) | 11.5 |  |  |  | 11.5 | 12.6 | 0.0 | top |  |
| 9 | Conqueror's Pendant (270126) | 11.3 |  |  |  | 11.3 | 12.3 | 12.6 | top |  |
| 10 | Archlight Talisman (15856) | 10.9 |  |  |  | 10.9 | 11.7 | 12.2 | top, guide |  |
| 11 | Demon Worshipper's Necklace (287035) | 10.8 |  |  |  | 10.8 | 11.6 | 12.2 | top, guide |  |
| 12 | Tempest Talisman (18317) | 10.5 |  |  |  | 10.5 | 11.3 | 11.8 | top, guide |  |
| 13 | Illegible Dogtags (274384) | 10.5 |  |  |  | 10.5 | 11.0 | 11.4 | top, guide |  |
| 14 | Museum Keeper's Chain (281636) | 10.2 |  |  |  | 10.2 | 10.9 | 11.4 | top, guide |  |
| 15 | Everstaring Abomination Eye (284097) | 9.1 |  |  |  | 9.1 | 10.4 | 0.4 | top |  |
| 16 | Jeweled Amulet of Cainwyn (1443) | 8.4 |  |  |  | 8.4 | 10.2 | 10.2 | top |  |
| 17 | Beads of Ogre Might (22150) | 8.9 |  |  |  | 8.9 | 9.7 | 0.0 | top |  |
| 18 | Pendant of Celerity (22340) | 8.9 |  |  |  | 8.9 | 9.7 | 0.0 | top |  |
| 19 | Sentimental Locket (276740) | 8.9 |  |  |  | 8.9 | 9.7 | 0.0 | top |  |
| 20 | Frost's Whisper Pendant (281281) | 9.0 |  |  |  | 9.0 | 9.3 | 9.6 | top |  |
| 21 | Courier's Clasp (279833) | 8.2 |  |  |  | 8.2 | 9.4 | 9.5 | top |  |
| 22 | Anastari Heirloom (18728) | 8.7 |  |  |  | 8.7 | 9.1 | 9.4 | top, guide |  |
| 23 | Animated Chain Necklace (18723) | 8.5 |  |  |  | 8.5 | 9.4 | 9.3 | top |  |
| 24 | Braided Seer Stones (282019) | 7.9 |  |  |  | 7.9 | 9.0 | 8.7 | top |  |
| 25 | Elder Magus Pendant (18397) | 7.5 |  |  |  | 7.5 | 8.7 | 8.7 | top |  |
| 26 | Prismatic Pendant of the Elder (12048, suffix 990397) | 7.1 |  |  |  | 7.1 | 8.4 | 8.4 | top |  |
| 54 | Lei of Lilies (1315) | 0.6 |  |  |  | 0.6 | 1.9 | 1.0 | unvalued: unmodelled use |  |
| 55 | Lady Alizabeth's Pendant (13002) | 0.6 |  |  |  | 0.6 | 1.9 | 1.0 | guide |  |

## shoulder (35 of 344 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 30.7 |  |  |  | 30.7 | 32.0 | 33.7 | top, current | yes |
| 2 | Mantle of the Timbermaw (19050) | 22.8 |  |  |  | 22.8 | 23.8 | 25.2 | top, guide |  |
| 3 | Argent Shoulders (19059) | 19.0 |  |  |  | 19.0 | 20.2 | 20.4 | top, guide |  |
| 4 | Burial Shawl (18681) | 18.1 |  |  |  | 18.1 | 19.3 | 20.2 | top, guide |  |
| 5 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 6 | Master's Mantle of Magic (10253, suffix 990447) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top, guide |  |
| 6 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 7 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 8 | Eternal Spaulders of Magic (14335, suffix 990447) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 8 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 9 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 10 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 11 | Deathmist Mantle (226912) | 14.0 |  |  | 2.9 | 16.9 | 18.0 | 18.8 | top, guide |  |
| 12 | Shroud of the Nathrezim (18720) | 16.3 |  |  |  | 16.3 | 17.8 | 18.5 | top, guide |  |
| 13 | Felcloth Shoulders (14112) | 16.4 |  |  |  | 16.4 | 17.4 | 17.7 | top, guide |  |
| 14 | Defiler's Epaulets (20176) | 12.5 |  |  | 2.4 | 14.9 | 17.1 | 17.5 | top, guide |  |
| 15 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 16.2 |  |  |  | 16.2 | 16.8 | 17.3 | top |  |
| 16 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 16.2 |  |  |  | 16.2 | 16.8 | 17.3 | top |  |
| 17 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 16.2 |  |  |  | 16.2 | 16.8 | 17.3 | top |  |
| 18 | Dreadmist Mantle (16701) | 11.2 |  |  | 4.5 | 15.6 | 16.6 | 17.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Thuzadin Mantle (22412) | 14.7 |  |  |  | 14.7 | 15.9 | 16.7 | top, guide |  |
| 20 | Darkspear Shoulderpads (272103) | 14.3 |  |  |  | 14.3 | 15.8 | 16.7 | top, guide |  |
| 21 | Magister's Mantle (16689) | 10.3 |  |  | 4.5 | 14.8 | 15.9 | 16.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Arachnidian Pauldrons of Magic (14296, suffix 990433) | 15.0 |  |  |  | 15.0 | 15.5 | 16.0 | top |  |
| 25 | Rotgrip Mantle (17732) | 13.2 |  |  |  | 13.2 | 14.4 | 15.1 | guide |  |
| 26 | Kentic Amice (11624) | 13.2 |  |  |  | 13.2 | 14.7 | 15.0 | guide |  |
| 27 | Soulstealer Mantle (13374) | 13.2 |  |  |  | 13.2 | 14.9 | 5.8 | guide |  |
| 28 | Necropile Mantle (14633) | 9.2 |  |  | 4.1 | 13.3 | 14.8 | 14.8 | guide |  |
| 29 | Sunderseer Mantle (13185) | 12.6 |  |  |  | 12.6 | 14.6 | 14.7 | guide |  |
| 30 | Deadwalker Mantle (14538) | 12.7 |  |  |  | 12.7 | 13.6 | 14.2 | guide |  |
| 32 | Devout Mantle (16695) | 7.5 |  |  | 4.5 | 11.9 | 13.7 | 13.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Runecloth Shoulders (13867) | 11.9 |  |  |  | 11.9 | 12.9 | 13.5 | guide |  |
| 34 | Ghostweave Mantle (254127) | 11.7 |  |  |  | 11.7 | 13.1 | 12.8 | guide |  |
| 39 | Ironweave Mantle (22305) | 8.9 |  |  |  | 8.9 | 9.6 | 10.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 52 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (29 of 932 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 22.4 |  |  |  | 22.4 | 24.0 | 14.9 | top, current | yes |
| 2 | Fel Cape (279269) | 16.9 |  |  |  | 16.9 | 17.2 | 18.2 | top, guide |  |
| 3 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 13.3 |  |  |  | 13.3 | 14.8 | 15.0 | top, guide |  |
| 4 | Master's Cloak of Magic (10249, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top, guide |  |
| 5 | Adventurer's Cape of Magic (10258, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 6 | Masterwork Cape of Magic (10267, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 7 | Supreme Cape of Magic (15437, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 8 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 13.1 |  |  |  | 13.1 | 13.5 | 14.0 | top |  |
| 9 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 13.1 |  |  |  | 13.1 | 13.5 | 14.0 | top |  |
| 10 | Hide of the Wild (18510) | 12.4 |  |  |  | 12.4 | 13.2 | 13.8 | top, guide |  |
| 11 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 12 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 13 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 14 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 15 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 16 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 17 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 18 | Amplifying Cloak (18350) | 11.8 |  |  |  | 11.8 | 13.3 | 12.9 | top, guide |  |
| 19 | Spritecaster Cape (11623) | 11.9 |  |  |  | 11.9 | 13.0 | 13.2 | top, guide |  |
| 20 | Shroud of the Exile (15421) | 11.2 |  |  |  | 11.2 | 12.5 | 12.7 | top, guide |  |
| 26 | Bonecaster's Cape of Shadow Wrath (14300, suffix 1849) | 11.8 |  |  |  | 11.8 | 12.3 | 12.7 | top |  |
| 27 | Celestial Cape of Shadow Wrath (14313, suffix 1849) | 11.8 |  |  |  | 11.8 | 12.3 | 12.7 | top |  |
| 31 | Deep Woodlands Cloak (19121) | 10.7 |  |  |  | 10.7 | 11.4 | 11.9 | guide |  |
| 37 | Frostwolf Advisor's Cloak (19085) | 10.5 |  |  |  | 10.5 | 10.8 | 11.2 | guide |  |
| 39 | Cloak of Flames (3475) | 8.9 |  |  |  | 8.9 | 9.7 | 0.0 | guide |  |
| 43 | Runecloth Cloak (13860) | 8.3 |  |  |  | 8.3 | 8.9 | 9.3 | guide |  |
| 44 | Cloak of the Cosmos (18389) | 8.0 |  |  |  | 8.0 | 8.8 | 9.3 | guide |  |
| 72 | Mageflame Cloak (13007) | 2.6 |  |  |  | 2.6 | 2.7 | 2.8 | guide |  |
| 125 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (32 of 829 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Void (14153) | 36.1 |  |  |  | 36.1 | 37.7 | 39.1 | top, current: unmodelled use | yes |
| 2 | Robes of Dark Summons (280057) | 31.6 |  |  |  | 31.6 | 33.6 | 16.8 | top, guide |  |
| 3 | Robe of Winter Night (14136) | 27.2 |  |  |  | 27.2 | 28.7 | 29.8 | top, guide |  |
| 4 | Alanna's Embrace (13314) | 25.9 |  |  |  | 25.9 | 27.6 | 28.8 | top, guide |  |
| 5 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 25.5 |  |  |  | 25.5 | 26.4 | 27.3 | top |  |
| 6 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 25.5 |  |  |  | 25.5 | 26.4 | 27.3 | top |  |
| 7 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 25.5 |  |  |  | 25.5 | 26.4 | 27.3 | top, guide |  |
| 8 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 25.5 |  |  |  | 25.5 | 26.4 | 27.3 | top |  |
| 9 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 25.5 |  |  |  | 25.5 | 26.4 | 27.3 | top |  |
| 10 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 25.5 |  |  |  | 25.5 | 26.4 | 27.3 | top |  |
| 11 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 12 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 13 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 14 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 15 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 16 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 17 | Robe of Everlasting Night (18385) | 22.9 |  |  |  | 22.9 | 24.6 | 25.3 | top, guide |  |
| 18 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 23.0 |  |  |  | 23.0 | 23.9 | 24.7 | top |  |
| 19 | Councillor's Tunic of Shadow Wrath (10104, suffix 1862) | 23.0 |  |  |  | 23.0 | 23.9 | 24.7 | top |  |
| 22 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 23.0 |  |  |  | 23.0 | 23.9 | 24.7 | top |  |
| 23 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 23.0 |  |  |  | 23.0 | 23.9 | 24.7 | top |  |
| 26 | Felcloth Robe (14106) | 22.4 |  |  |  | 22.4 | 23.2 | 24.0 | guide |  |
| 31 | Deathmist Robe (226906) | 16.9 |  |  | 2.9 | 19.8 | 22.4 | 22.6 | set partner |  |
| 32 | The Postmaster's Tunic (13388) | 17.8 |  |  | 2.2 | 20.0 | 22.2 | 22.5 | guide |  |
| 37 | Magister's Robes (16688) | 14.8 |  |  | 4.5 | 19.3 | 21.5 | 21.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Robes of the Royal Crown (11924) | 18.1 |  |  |  | 18.1 | 20.0 | 20.3 | guide |  |
| 43 | Necropile Robe (14626) | 14.0 |  |  | 4.1 | 18.1 | 20.1 | 20.0 | guide |  |
| 45 | Luxurious Smoking Jacket (276394) | 16.2 |  |  |  | 16.2 | 17.5 | 18.3 | guide |  |
| 46 | Devout Robe (16690) | 10.5 |  |  | 4.5 | 15.0 | 17.5 | 17.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Dreadmist Robe (16700) | 7.4 |  |  | 4.5 | 11.8 | 13.7 | 13.8 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Ironweave Robe (22301) | 5.8 |  |  |  | 5.8 | 6.6 | 7.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 92 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (33 of 311 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 18.3 |  |  |  | 18.3 | 19.8 | 20.1 | top, guide | yes |
| 2 | Dryad's Wrist Bindings (19596) | 16.4 |  |  |  | 16.4 | 17.6 | 17.9 | top |  |
| 3 | High Councillor's Bracers of Magic (10136, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top, current |  |
| 4 | Master's Bracers of Magic (10248, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 5 | Eternal Bindings of Magic (14330, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 6 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 13.1 |  |  |  | 13.1 | 13.5 | 14.0 | top |  |
| 7 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 13.1 |  |  |  | 13.1 | 13.5 | 14.0 | top |  |
| 8 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 13.1 |  |  |  | 13.1 | 13.5 | 14.0 | top, guide |  |
| 9 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 10 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 11 | Deathmist Bracers (226907) | 8.5 |  |  | 2.9 | 11.4 | 12.2 | 12.7 | top, guide |  |
| 12 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 11.8 |  |  |  | 11.8 | 12.3 | 12.7 | top |  |
| 13 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 11.8 |  |  |  | 11.8 | 12.3 | 12.7 | top |  |
| 14 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 11.8 |  |  |  | 11.8 | 12.3 | 12.7 | top |  |
| 15 | Sublime Wristguards (18497) | 11.2 |  |  |  | 11.2 | 12.4 | 12.6 | top, guide |  |
| 16 | Necropile Cuffs (14629) | 6.8 |  |  | 4.1 | 10.9 | 11.9 | 12.1 | top, guide |  |
| 17 | Dreadmist Bracers (16703) | 6.1 |  |  | 4.5 | 10.6 | 11.6 | 11.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Runecloth Cuffs (254123) | 10.2 |  |  |  | 10.2 | 10.9 | 11.4 | top, guide |  |
| 19 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 10.6 |  |  |  | 10.6 | 11.0 | 11.3 | top |  |
| 20 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 10.6 |  |  |  | 10.6 | 11.0 | 11.3 | top |  |
| 21 | Netherpearl Cuffs (254067) | 9.7 |  |  |  | 9.7 | 10.7 | 10.8 | guide |  |
| 22 | Devout Bracers (16697) | 5.0 |  |  | 4.5 | 9.4 | 10.7 | 10.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Magister's Bindings (16683) | 4.7 |  |  | 4.5 | 9.2 | 10.3 | 10.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Cultist's Cuffs (284104) | 9.3 |  |  |  | 9.3 | 10.3 | 10.1 | guide |  |
| 25 | Manacle Cuffs (11962) | 8.2 |  |  |  | 8.2 | 9.0 | 9.5 | guide |  |
| 28 | Funeral Cuffs (12626) | 7.2 |  |  |  | 7.2 | 8.0 | 8.5 | guide |  |
| 29 | Nethergeld Cuffs (254061) | 6.8 |  |  |  | 6.8 | 7.7 | 7.8 | guide |  |
| 30 | Earthenweave Cuffs (254131) | 6.4 |  |  |  | 6.4 | 7.4 | 7.1 | guide |  |
| 31 | Wyrmthalak's Shackles (13958) | 5.8 |  |  |  | 5.8 | 7.3 | 6.6 | guide |  |
| 34 | Aristocratic Cuffs (12546) | 5.9 |  |  |  | 5.9 | 6.7 | 7.1 | guide |  |
| 35 | Ironweave Bracers (22313) | 6.0 |  |  |  | 6.0 | 6.8 | 2.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 36 | Magiskull Cuffs (13107) | 3.3 |  |  |  | 3.3 | 4.1 | 4.5 | guide |  |
| 38 | Netherflame Cuffs (254065) | 3.2 |  |  |  | 3.2 | 4.0 | 3.9 | guide |  |

## hands (31 of 366 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deathmist Wraps (226911) | 21.1 |  |  | 2.9 | 24.0 | 25.8 | 16.7 | top, current | yes |
| 2 | Sandworm Skin Gloves (20716) | 21.2 |  |  |  | 21.2 | 22.1 | 22.9 | top |  |
| 3 | Felcloth Gloves (18407) | 20.5 |  |  |  | 20.5 | 21.3 | 22.0 | top, guide |  |
| 4 | Hands of Power (13253) | 19.3 |  |  |  | 19.3 | 20.9 | 21.3 | top, guide |  |
| 5 | Master's Gloves of Magic (10251, suffix 990447) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top, guide |  |
| 5 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 6 | Eternal Gloves of Magic (14333, suffix 990447) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 6 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 7 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 8 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 9 | Compound Gloves (287018) | 17.1 |  |  |  | 17.1 | 18.2 | 8.8 | top |  |
| 10 | Dreadmist Wraps (16705) | 11.2 |  |  | 4.5 | 15.7 | 18.0 | 7.8 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 16.8 |  |  |  | 16.8 | 17.4 | 18.0 | top |  |
| 12 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 16.8 |  |  |  | 16.8 | 17.4 | 18.0 | top |  |
| 13 | Earth Warder's Gloves (21318) | 16.4 |  |  |  | 16.4 | 17.0 | 17.6 | top, guide |  |
| 14 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 16.2 |  |  |  | 16.2 | 16.8 | 17.3 | top |  |
| 15 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 16.2 |  |  |  | 16.2 | 16.8 | 17.3 | top |  |
| 16 | Mana Shaping Handwraps (22256) | 14.4 |  |  |  | 14.4 | 15.9 | 16.1 | top, guide |  |
| 17 | Mystical Gloves of Magic (10176, suffix 990433) | 15.0 |  |  |  | 15.0 | 15.5 | 16.0 | top |  |
| 17 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 14.9 |  |  |  | 14.9 | 15.5 | 16.0 | top |  |
| 18 | Black Gloves (254101) | 14.1 |  |  |  | 14.1 | 15.6 | 15.8 | top, guide |  |
| 19 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 20 | Opulent Gloves of Shadow Wrath (14282, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 21 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 22 | Desert Bloom Gloves (20717) | 13.9 |  |  |  | 13.9 | 15.0 | 15.2 | top |  |
| 23 | Magister's Gloves (16684) | 8.5 |  |  | 4.5 | 13.0 | 15.0 | 14.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Gloves of Shadowy Mist (18306) | 12.0 |  |  |  | 12.0 | 13.5 | 13.7 | guide |  |
| 27 | Raider Handwraps (272097) | 11.3 |  |  |  | 11.3 | 12.7 | 13.5 | guide |  |
| 29 | Devout Gloves (16692) | 6.4 |  |  | 4.5 | 10.9 | 12.8 | 12.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Inferno Gloves (18408) | 5.9 |  |  |  | 5.9 | 6.4 | 6.7 | guide |  |
| 48 | Ironweave Gloves (22304) | 5.0 |  |  |  | 5.0 | 5.6 | 6.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (32 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 31.8 |  |  |  | 31.8 | 34.3 | 25.7 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 25.7 |  |  |  | 25.7 | 26.8 | 28.3 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 19.2 |  |  | 2.4 | 21.7 | 22.2 | 23.4 | top, guide |  |
| 4 | Magician's Cord (272393) | 18.9 |  |  |  | 18.9 | 20.4 | 21.5 | top, guide |  |
| 5 | Ban'thok Sash (11662) | 19.8 |  |  |  | 19.8 | 21.3 | 12.2 | top, guide |  |
| 6 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top, guide |  |
| 7 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 8 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 9 | Deathmist Belt (226905) | 13.7 |  |  | 2.9 | 16.6 | 18.3 | 18.5 | top, guide |  |
| 10 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 16.8 |  |  |  | 16.8 | 17.4 | 18.0 | top |  |
| 11 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 16.8 |  |  |  | 16.8 | 17.4 | 18.0 | top |  |
| 12 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 16.2 |  |  |  | 16.2 | 16.8 | 17.3 | top |  |
| 13 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 16.2 |  |  |  | 16.2 | 16.8 | 17.3 | top |  |
| 14 | Dreadmist Belt (16702) | 10.8 |  |  | 4.5 | 15.3 | 16.9 | 17.0 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Frostwolf Cloth Belt (19090) | 15.4 |  |  |  | 15.4 | 16.3 | 17.0 | top, guide |  |
| 16 | Defiler's Cloth Girdle (20165) | 15.3 |  |  |  | 15.3 | 15.7 | 16.7 | top |  |
| 17 | Magister's Belt (16685) | 10.3 |  |  | 4.5 | 14.8 | 15.9 | 16.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Councillor's Sash of Magic (10103, suffix 990433) | 15.0 |  |  |  | 15.0 | 15.5 | 16.0 | top |  |
| 18 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 14.9 |  |  |  | 14.9 | 15.5 | 16.0 | top |  |
| 19 | Mystical Belt of Magic (10180, suffix 990433) | 15.0 |  |  |  | 15.0 | 15.5 | 16.0 | top |  |
| 19 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 14.9 |  |  |  | 14.9 | 15.5 | 16.0 | top |  |
| 20 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 21 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 22 | Black Waistcord (254087) | 13.6 |  |  |  | 13.6 | 14.4 | 15.0 | guide |  |
| 23 | Dustfeather Sash (12589) | 12.9 |  |  |  | 12.9 | 14.0 | 14.8 | guide |  |
| 25 | Satyrmane Sash (17755) | 12.4 |  |  |  | 12.4 | 13.2 | 13.8 | guide |  |
| 26 | Valconian Sash (12083) | 12.7 |  |  |  | 12.7 | 13.1 | 13.6 | guide |  |
| 27 | Devout Belt (16696) | 7.3 |  |  | 4.5 | 11.7 | 13.5 | 13.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Thuzadin Sash (18740) | 11.8 |  |  |  | 11.8 | 13.5 | 13.5 | guide |  |
| 29 | Wisdom of the Timbermaw (19047) | 11.3 |  |  |  | 11.3 | 13.0 | 13.1 | guide |  |
| 30 | Oddly Magical Belt (18475) | 12.0 |  |  |  | 12.0 | 12.4 | 12.8 | guide |  |
| 43 | Ironweave Belt (22306) | 5.0 |  |  |  | 5.0 | 5.6 | 6.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (29 of 398 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deathmist Leggings (226910) | 23.6 |  |  | 2.9 | 26.5 | 28.5 | 19.6 | top, guide |  |
| 2 | Outrider's Silk Leggings (22747) | 25.0 |  |  |  | 25.0 | 27.4 | 28.0 | top, guide | yes |
| 3 | Skyshroud Leggings (13170) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top, guide |  |
| 4 | Leggings of Torment (22342) | 24.3 |  |  |  | 24.3 | 25.8 | 26.9 | top, guide |  |
| 5 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top, guide |  |
| 6 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 7 | Eternal Sarong of Magic (14334, suffix 990558) | 24.7 |  |  |  | 24.7 | 25.5 | 26.3 | current |  |
| 7 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 24.9 |  |  |  | 24.9 | 25.8 | 26.7 | top |  |
| 8 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 24.3 |  |  |  | 24.3 | 25.2 | 26.0 | top |  |
| 9 | Magister's Leggings (16687) | 17.0 |  |  | 4.5 | 21.5 | 24.8 | 15.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 23.0 |  |  |  | 23.0 | 23.9 | 24.7 | top |  |
| 11 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 23.0 |  |  |  | 23.0 | 23.9 | 24.7 | top |  |
| 12 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 22.4 |  |  |  | 22.4 | 23.2 | 24.0 | top |  |
| 13 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 22.4 |  |  |  | 22.4 | 23.2 | 24.0 | top |  |
| 14 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 21.1 |  |  |  | 21.1 | 21.9 | 22.7 | top |  |
| 15 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 21.1 |  |  |  | 21.1 | 21.9 | 22.7 | top |  |
| 16 | Ghostweave Pants (14144) | 20.2 |  |  |  | 20.2 | 22.6 | 22.1 | top, guide |  |
| 17 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 20.5 |  |  |  | 20.5 | 21.3 | 22.0 | top |  |
| 18 | Opulent Leggings of Shadow Wrath (14283, suffix 1859) | 20.5 |  |  |  | 20.5 | 21.3 | 22.0 | top |  |
| 19 | Spellshock Leggings (9484) | 19.2 |  |  |  | 19.2 | 20.2 | 21.0 | top, guide |  |
| 20 | Gaea's Leggings of Magic (14274, suffix 990496) | 19.4 |  |  |  | 19.4 | 20.1 | 20.8 | top |  |
| 21 | Spiritshroud Leggings (12965) | 18.0 |  |  |  | 18.0 | 20.5 | 20.4 | top, guide |  |
| 22 | Felcloth Pants (14107) | 18.5 |  |  |  | 18.5 | 19.6 | 20.5 | top, guide |  |
| 24 | Dreadmist Leggings (16699) | 12.5 |  |  | 4.5 | 17.0 | 19.7 | 19.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | The Postmaster's Trousers (13389) | 14.2 |  |  | 2.2 | 16.5 | 18.9 | 18.9 | guide |  |
| 27 | Threadbare Trousers (18346) | 17.2 |  |  |  | 17.2 | 17.8 | 18.4 | guide |  |
| 29 | Devout Skirt (16694) | 9.8 |  |  | 4.5 | 14.3 | 17.1 | 16.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Necropile Leggings (14632) | 10.0 |  |  | 4.1 | 14.1 | 16.1 | 16.0 | guide |  |
| 38 | Ironweave Pants (22303) | 11.8 |  |  |  | 11.8 | 13.3 | 3.9 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (34 of 357 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 2 | Master's Boots of Magic (10247, suffix 990447) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top, current | yes |
| 2 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 3 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 18.7 |  |  |  | 18.7 | 19.3 | 20.0 | top |  |
| 4 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 5 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 6 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 18.0 |  |  |  | 18.0 | 18.7 | 19.3 | top |  |
| 7 | Omnicast Boots (11822) | 17.3 |  |  |  | 17.3 | 18.3 | 19.1 | top, guide |  |
| 8 | Dragonrider Boots (18102) | 16.6 |  |  |  | 16.6 | 17.8 | 18.6 | top, guide |  |
| 9 | Venomspew Footpads (275606) | 16.8 |  |  |  | 16.8 | 18.0 | 18.1 | top, guide |  |
| 10 | Necropile Boots (14631) | 12.0 |  |  | 4.1 | 16.1 | 17.7 | 17.7 | top, guide |  |
| 11 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 16.2 |  |  |  | 16.2 | 16.8 | 17.3 | top |  |
| 12 | Kayser's Boots of Precision (22231) | 15.4 |  |  |  | 15.4 | 17.1 | 7.9 | top, guide |  |
| 13 | Deathmist Sandals (226908) | 12.1 |  |  | 2.9 | 15.0 | 16.8 | 16.8 | top, guide |  |
| 14 | Magister's Boots (16682) | 10.0 |  |  | 4.5 | 14.5 | 16.5 | 16.3 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Mystical Boots of Magic (10179, suffix 990433) | 15.0 |  |  |  | 15.0 | 15.5 | 16.0 | top |  |
| 15 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 14.9 |  |  |  | 14.9 | 15.5 | 16.0 | top |  |
| 16 | Bonecaster's Boots of Magic (14299, suffix 990433) | 15.0 |  |  |  | 15.0 | 15.5 | 16.0 | top |  |
| 16 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 14.9 |  |  |  | 14.9 | 15.5 | 16.0 | top |  |
| 17 | Black Sandals (254113) | 14.2 |  |  |  | 14.2 | 15.1 | 15.7 | top, guide |  |
| 18 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 19 | Opulent Boots of Shadow Wrath (14285, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 20 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 21 | Dreadmist Sandals (16704) | 8.5 |  |  | 4.5 | 13.0 | 14.4 | 14.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Maleki's Footwraps (18735) | 12.7 |  |  |  | 12.7 | 13.6 | 14.2 | top, guide |  |
| 23 | Defiler's Cloth Boots (20159) | 10.5 |  |  | 2.4 | 13.0 | 13.6 | 14.1 | guide |  |
| 25 | Ghostweave Boots (254129) | 12.5 |  |  |  | 12.5 | 14.0 | 13.7 | guide |  |
| 26 | The Postmaster's Treads (13391) | 9.9 |  |  | 2.2 | 12.1 | 13.5 | 13.8 | guide |  |
| 27 | Ironweave Boots (22311) | 11.0 |  |  |  | 11.0 | 12.3 | 2.9 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 28 | Devout Sandals (16691) | 5.6 |  |  | 4.5 | 10.1 | 12.1 | 11.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Ogreseer Tower Boots (13282) | 9.8 |  |  |  | 9.8 | 11.7 | 11.5 | guide |  |
| 43 | Stormcloth Boots (10039) | 6.0 |  |  |  | 6.0 | 6.2 | 6.4 | guide: set not in the sim |  |
| 46 | Fiery Sandals (254111) | 4.3 |  |  |  | 4.3 | 4.7 | 5.0 | guide |  |
| 48 | Fire Striders (13369) | 3.8 |  |  |  | 3.8 | 4.3 | 4.1 | guide |  |

## finger (29 of 612 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 20.3 |  |  |  | 20.3 | 20.7 | 21.8 | top, guide | yes |
| 2 | Watcher's Signet of Brilliance (275977) | 18.8 |  |  |  | 18.8 | 19.1 | 20.2 | top, current | yes |
| 3 | Channeler's Ring (272406) | 18.3 |  |  |  | 18.3 | 20.0 | 10.9 | top, current |  |
| 4 | Rune Band of Wizardry (22339) | 18.6 |  |  |  | 18.6 | 19.7 | 10.4 | top, guide |  |
| 5 | Eye of Orgrimmar (12545) | 16.7 |  |  |  | 16.7 | 17.6 | 18.3 | top, guide |  |
| 6 | Don Julio's Band (19325) | 16.4 |  |  |  | 16.4 | 17.2 | 8.2 | top, guide |  |
| 7 | Don Mauricio's Band of Domination (22433) | 15.8 |  |  |  | 15.8 | 16.0 | 17.0 | top, guide |  |
| 8 | Maiden's Circle (13001) | 15.1 |  |  |  | 15.1 | 16.3 | 16.6 | top, guide |  |
| 9 | Tracker's Signet of Brilliance (275973) | 15.1 |  |  |  | 15.1 | 15.3 | 16.2 | top, guide |  |
| 10 | Jereman's Bauble (275738) | 13.6 |  |  |  | 13.6 | 15.1 | 15.3 | top, guide |  |
| 11 | Band of the Damned (276073) | 13.6 |  |  |  | 13.6 | 15.0 | 15.3 | top, guide |  |
| 12 | Initiate's Signet of Brilliance (275969) | 13.6 |  |  |  | 13.6 | 13.7 | 14.6 | top, guide |  |
| 13 | The Postmaster's Seal (13392) | 10.8 |  |  | 2.2 | 13.0 | 14.5 | 14.2 | top, guide |  |
| 14 | Don Rodrigo's Band (21563) | 12.3 |  |  |  | 12.3 | 12.5 | 13.4 | top, guide |  |
| 15 | Ring of Demonic Guile (18314) | 11.0 |  |  |  | 11.0 | 13.4 | 3.6 | top, guide |  |
| 16 | Blood of the Martyr (17045) | 10.9 |  |  |  | 10.9 | 11.7 | 12.2 | top, guide |  |
| 17 | Deep Rooted Ring (19109) | 10.9 |  |  |  | 10.9 | 11.7 | 12.2 | top |  |
| 18 | Advisor's Ring (19518) | 10.7 |  |  |  | 10.7 | 12.1 | 12.2 | top, guide |  |
| 19 | Venomvessel Ring (280015) | 10.1 |  |  |  | 10.1 | 11.8 | 0.6 | top |  |
| 20 | Fordring's Seal (16058) | 10.1 |  |  |  | 10.1 | 10.7 | 11.2 | top |  |
| 21 | Warden's Signet of Resolve (275983) | 9.5 |  |  |  | 9.5 | 11.0 | 10.5 | top |  |
| 22 | Seal of Rivendare (13345) | 9.3 |  |  |  | 9.3 | 10.3 | 10.8 | top |  |
| 23 | Advisor's Ring (19519) | 9.2 |  |  |  | 9.2 | 10.6 | 10.6 | top |  |
| 24 | Amalgam's Band (22326) | 8.9 |  |  |  | 8.9 | 10.0 | 10.5 | top |  |
| 36 | Runed Ring of Intellect (862, suffix 214) | 8.0 |  |  |  | 8.0 | 8.8 | 9.3 | guide |  |
| 38 | Blessed Band of Light (272407) | 7.8 |  |  |  | 7.8 | 8.7 | 8.5 | guide |  |
| 65 | Signet of the Soulless Rider (284102) | 4.8 |  |  |  | 4.8 | 5.9 | 0.6 | unvalued: set not in the sim |  |
| 69 | Flaming Band of Intellect (12926, suffix 176) | 5.0 |  |  |  | 5.0 | 5.5 | 5.8 | guide |  |
| 106 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 104 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 7.6 | 17.8 |  |  | 25.4 | 25.3 | 26.0 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 13.5 | 2.3 |  |  | 15.7 | 16.2 | 16.6 | top, current | yes |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.1 |  |  | 16.1 | 16.1 | 16.1 | top |  |
| 4 | Blackhand's Breadth (13965) | 7.6 | 7.1 |  |  | 14.7 | 14.7 | 15.3 | top |  |
| 5 | Royal Seal of Eldre'Thalas (18467) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top, guide |  |
| 6 | Second Wind (11819) | 3.7 | 8.6 |  |  | 12.4 | 12.5 | 12.6 | top, guide |  |
| 7 | Briarwood Reed (12930) | 11.2 |  |  |  | 11.2 | 11.6 | 12.0 | top, guide |  |
| 8 | Jewel of the Guard Captain (270225) | 9.8 |  |  |  | 9.8 | 10.0 | 10.5 | top |  |
| 9 | Smolderweb's Eye (13213) | 8.9 |  |  |  | 8.9 | 9.7 | 0.0 | top, guide |  |
| 10 | Burst of Knowledge (11832) | 0.4 | 6.9 |  |  | 7.3 | 9.5 | 8.9 | top |  |
| 11 | Everlook Pathcarver (274759) | 0.0 | 9.1 |  |  | 9.1 | 9.1 | 9.1 | top |  |
| 12 | Zarla's Snack Pouch (276744) | 8.2 |  |  |  | 8.2 | 8.5 | 8.8 | top |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | top, guide |  |
| 14 | Smokey's Lighter (13171) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top |  |
| 15 | Barov Peasant Caller (14022) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 16 | Draconic Infused Emblem (22268) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top, guide |  |
| 17 | Rune of the Guard Captain (19120) | 6.2 |  |  |  | 6.2 | 6.8 | 0.0 | top, guide |  |
| 18 | Bolt's Charged Eyeball (280032) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | top |  |
| 19 | Serenity Field (272439) | 5.2 | 0.0 |  |  | 5.2 | 5.4 | 5.6 | top |  |
| 20 | Cannonball Runner (13382) | 4.4 |  |  |  | 4.4 | 4.8 | 0.0 | top, unvalued: unmodelled use |  |
| 21 | Uther's Strength (11302) | 4.5 |  |  |  | 4.5 | 4.6 | 4.8 | top |  |
| 22 | Pimgib's Collar (18354) | 2.2 |  |  |  | 2.2 | 4.7 | 4.1 | top, guide |  |
| 23 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 2.8 |  |  | 2.8 | 2.8 | 2.8 | top |  |
| 34 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (37 of 596 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 83.9 |  |  |  | 83.9 | 86.7 | 90.6 | top, top two-hand, guide |  |
| 2 | Mindfang (20214) | 73.4 |  |  |  | 73.4 | 75.6 | 78.4 | top, top one-hand, guide | yes |
| 3 | Headmaster's Charge (13937) | 68.1 | 2.7 |  |  | 70.8 | 74.8 | 75.9 | top, top two-hand, guide |  |
| 4 | Staff of Sorrow (280082) | 66.4 |  |  |  | 66.4 | 71.7 | 58.0 | top, top two-hand, guide |  |
| 5 | Rod of the Ogre Magi (18534) | 65.8 |  |  |  | 65.8 | 69.4 | 71.7 | top, top two-hand, guide |  |
| 6 | Nanaya's Control Spire (280023) | 63.6 |  |  |  | 63.6 | 68.5 | 70.5 | top, top two-hand |  |
| 7 | Lord Valthalak's Staff of Command (22335) | 66.8 |  |  |  | 66.8 | 70.4 | 63.0 | top, top two-hand, guide |  |
| 8 | Stoneflower Staff (18353) | 64.6 |  |  |  | 64.6 | 67.4 | 70.4 | top, top two-hand, guide |  |
| 9 | Whiteout Staff (19101) | 60.2 |  |  |  | 60.2 | 63.2 | 65.6 | top, top two-hand, guide |  |
| 10 | Trindlehaven Staff (13161) | 57.5 |  |  |  | 57.5 | 62.1 | 63.9 | top, top two-hand, guide |  |
| 11 | Witchblade (13964) | 59.2 |  |  |  | 59.2 | 61.6 | 63.7 | top, top one-hand, guide |  |
| 12 | Grove Subjugator's Blade (287034) | 58.0 |  |  |  | 58.0 | 58.9 | 61.8 | top, top one-hand, current |  |
| 13 | Darkspear Insurgent's Spellblade (272083) | 56.2 |  |  |  | 56.2 | 58.9 | 60.7 | top, top one-hand, guide |  |
| 14 | Dancing Sliver (15854) | 54.3 |  |  |  | 54.3 | 59.0 | 59.4 | top, top two-hand |  |
| 15 | Kindling Stave (11750) | 54.8 |  |  |  | 54.8 | 56.8 | 59.2 | top, top two-hand |  |
| 16 | Wisepaw Totem (274420) | 53.8 |  |  |  | 53.8 | 56.6 | 58.7 | top |  |
| 17 | Blade of the New Moon (18372) | 54.7 |  |  |  | 54.7 | 56.8 | 58.7 | top, top one-hand, guide |  |
| 18 | Blade of Eternal Darkness (17780) | 46.3 | 8.3 |  |  | 54.6 | 56.2 | 57.8 | top, top one-hand, guide |  |
| 19 | Mind Carver (18396) | 53.8 |  |  |  | 53.8 | 55.7 | 57.5 | top, top one-hand, guide |  |
| 20 | Blade of Necromancy (22332) | 53.8 |  |  |  | 53.8 | 55.7 | 57.5 | top, top one-hand |  |
| 21 | Inventor's Focal Sword (17719) | 52.4 |  |  |  | 52.4 | 53.9 | 56.1 | top one-hand, guide |  |
| 22 | Spire of the Stoneshaper (12532) | 51.2 |  |  |  | 51.2 | 53.6 | 55.5 | unvalued: unmodelled use |  |
| 24 | Arbiter's Blade (11784) | 52.0 |  |  |  | 52.0 | 54.4 | 49.2 | top one-hand, guide |  |
| 25 | Blood-Etched Blade (11922) | 49.3 |  |  |  | 49.3 | 51.0 | 52.7 | top one-hand |  |
| 31 | Holy War Sword of Magic (15221, suffix 990634) | 45.0 |  |  |  | 45.0 | 47.0 | 48.6 | guide |  |
| 33 | Solstice Staff of Magic (15278, suffix 990713) | 44.0 |  |  |  | 44.0 | 46.4 | 48.3 | guide |  |
| 68 | Elemental Mage Staff (944) | 25.3 |  |  |  | 25.3 | 27.0 | 28.3 | guide |  |
| 77 | Ironwood Blade (279259) | 8.9 |  |  |  | 8.9 | 9.7 | 0.0 | guide |  |
| 99 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 101 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 105 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 108 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 114 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 141 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 157 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 185 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (27 of 539 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 21.7 |  |  |  | 21.7 | 22.4 | 23.1 | top, guide | yes |
| 2 | Tome of Shadow Force (19309) | 19.3 |  |  |  | 19.3 | 20.0 | 20.7 | top, guide |  |
| 3 | Obsidian Bauble (18316) | 16.8 |  |  |  | 16.8 | 17.5 | 18.4 | top, guide |  |
| 4 | Spirit of Aquementas (11904) | 15.7 |  |  |  | 15.7 | 16.2 | 16.8 | top, current |  |
| 5 | Tome of the Lost (22253) | 14.8 |  |  |  | 14.8 | 15.6 | 16.2 | top, guide |  |
| 6 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top, guide |  |
| 7 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 8 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 14.3 |  |  |  | 14.3 | 14.8 | 15.3 | top |  |
| 9 | Scepter of Interminable Focus (22329) | 13.9 |  |  |  | 13.9 | 15.3 | 10.8 | top, guide |  |
| 10 | Book of the Dead (13353) | 13.3 |  |  |  | 13.3 | 15.2 | 15.3 | top, guide: unmodelled use |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 13.5 |  |  |  | 13.5 | 13.9 | 14.4 | top |  |
| 15 | Drakestone of Shadow Wrath (10796, suffix 1851) | 13.1 |  |  |  | 13.1 | 13.5 | 14.0 | top |  |
| 16 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 13.1 |  |  |  | 13.1 | 13.5 | 14.0 | top |  |
| 17 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 13.1 |  |  |  | 13.1 | 13.5 | 14.0 | top |  |
| 18 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 19 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 20 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | top |  |
| 21 | Abjurer's Crystal of Shadow Wrath (9944, suffix 1849) | 11.8 |  |  |  | 11.8 | 12.3 | 12.7 | top |  |
| 23 | Globe of D'sak (13261) | 10.9 |  |  |  | 10.9 | 11.7 | 12.2 | guide |  |
| 27 | Lei of the Lifegiver (19312) | 9.2 |  |  |  | 9.2 | 10.9 | 10.8 | guide |  |
| 36 | Tome of Sacrifice (18602) | 8.1 |  |  |  | 8.1 | 8.4 | 8.7 | guide |  |
| 46 | Tome of Fiery Arcana (19311) | 4.6 |  |  |  | 4.6 | 4.7 | 4.9 | guide |  |
| 50 | Lapidis Tankard of Tidesippe (4696) | 1.6 |  |  |  | 1.6 | 3.2 | 2.4 | guide: unmodelled use |  |
| 67 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 176 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bonecreeper Stylus (13938) | 9.2 |  |  |  | 9.2 | 9.7 | 10.1 | top, guide | yes |
| 2 | Skul's Ghastly Touch (13396) | 8.7 |  |  |  | 8.7 | 9.0 | 9.3 | top, guide |  |
| 3 | Oblivion's Touch (18761) | 8.1 |  |  |  | 8.1 | 8.6 | 9.0 | top, guide |  |
| 4 | Lunar Wand of Magic (15283, suffix 990144) | 8.2 |  |  |  | 8.2 | 8.5 | 8.8 | top, current |  |
| 5 | Ritssyn's Wand of Bad Mojo (22408) | 8.2 |  |  |  | 8.2 | 8.5 | 8.8 | top, guide |  |
| 6 | Felflick's Fire Flicker (275837) | 6.9 |  |  |  | 6.9 | 7.2 | 7.4 | top, guide |  |
| 7 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 6.8 |  |  |  | 6.8 | 7.1 | 7.3 | top |  |
| 8 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 6.8 |  |  |  | 6.8 | 7.1 | 7.3 | top, guide |  |
| 9 | Lethtendris's Wand (18301) | 6.7 |  |  |  | 6.7 | 7.0 | 7.2 | top, guide |  |
| 10 | Greater Eternal Wand (249237) | 6.7 |  |  |  | 6.7 | 7.0 | 7.2 | top, guide |  |
| 11 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.2 |  |  |  | 6.2 | 6.4 | 6.7 | top |  |
| 12 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.2 |  |  |  | 6.2 | 6.4 | 6.7 | top |  |
| 13 | Lesser Eternal Wand (249232) | 6.0 |  |  |  | 6.0 | 6.2 | 6.4 | top, guide |  |
| 14 | Torch of Light (279246) | 4.9 |  |  |  | 4.9 | 6.0 | 5.5 | top, guide |  |
| 15 | Tidesong Wand (276735) | 4.6 |  |  |  | 4.6 | 4.7 | 5.1 | top, guide |  |
| 16 | Satyr's Touch (287036) | 4.4 |  |  |  | 4.4 | 4.8 | 0.0 | top, guide |  |
| 17 | Wand of Eternal Light (22254) | 3.5 |  |  |  | 3.5 | 4.4 | 4.5 | top, guide |  |
| 18 | Sparklance Wand (280031) | 4.0 |  |  |  | 4.0 | 4.3 | 4.4 | top |  |
| 19 | Noxious Shooter (17745) | 3.7 |  |  |  | 3.7 | 3.9 | 4.0 | top, guide |  |
| 20 | Serpentine Skuller (12605) | 1.9 |  |  |  | 1.9 | 2.0 | 2.1 | top |  |
| 21 | Pyric Caduceus (11748) | 1.8 |  |  |  | 1.8 | 2.0 | 1.9 | top, guide |  |

