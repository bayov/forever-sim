# Shortlist: destruction

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7f4b3db9ad1142639f9c`, in 26s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 12.0% (below 16% spell hit).

Final set: spell hit 12.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Hit 10.5417, Crit 7.5461, SpellPenetration 1.0001, SpellPower 0.7686, SpellDamage 0.7686, ShadowPower 0.6411
- below 16% spell hit: Hit 9.9024, Crit 7.8626, SpellPenetration 1.0216, SpellPower 0.7776, SpellDamage 0.7776, ShadowPower 0.6490
- above 16% spell hit: Crit 7.8972, SpellPenetration 1.0602, SpellPower 0.8010, SpellDamage 0.8010, ShadowPower 0.6697, MP5 0.3951

## head (30 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spellweaver's Turban (22267) | 37.2 |  |  |  | 37.2 | 37.3 | 28.3 | top, current |  |
| 2 | Deathmist Mask (226909) | 30.5 |  |  | 3.4 | 33.8 | 36.0 | 25.0 | top, guide |  |
| 3 | Crimson Felt Hat (18727) | 26.6 |  |  |  | 26.6 | 28.3 | 28.4 | top, guide |  |
| 4 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.5 | top |  |
| 5 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 6 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top, guide |  |
| 7 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 8 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 9 | Dreadmist Mask (16698) | 17.8 |  |  | 4.6 | 22.4 | 25.5 | 24.4 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 24.8 | top |  |
| 11 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 24.8 | top |  |
| 12 | The Postmaster's Band (13390) | 18.8 |  |  | 2.5 | 21.3 | 24.6 | 23.4 | top, guide |  |
| 13 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.4 | 24.1 | top |  |
| 14 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.4 | 24.1 | top |  |
| 15 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.4 | 24.1 | top |  |
| 16 | Magister's Crown (16686) | 16.1 |  |  | 4.6 | 20.7 | 24.0 | 22.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Felcloth Hood (14111) | 21.8 |  |  |  | 21.8 | 23.1 | 23.1 | top, guide |  |
| 18 | Cap of the Scarlet Savant (12752) | 20.2 |  |  |  | 20.2 | 23.0 | 21.8 | top |  |
| 19 | Cowl of Dark Ambition (280072) | 20.2 |  |  |  | 20.2 | 22.1 | 21.6 | top, guide |  |
| 20 | Opulent Crown of Shadow Wrath (14281, suffix 1859) | 21.2 |  |  |  | 21.2 | 21.4 | 22.1 | top |  |
| 21 | Brewmancer Nightcap (276877) | 20.6 |  |  |  | 20.6 | 21.7 | 21.8 | top, guide |  |
| 22 | Spellpower Goggles Xtreme Plus (15999) | 20.8 |  |  |  | 20.8 | 21.0 | 21.6 | top, guide |  |
| 23 | Dreamweave Circlet (10041) | 19.8 |  |  |  | 19.8 | 21.6 | 21.5 | guide |  |
| 25 | Devout Crown (16693) | 12.9 |  |  | 4.6 | 17.5 | 20.8 | 19.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 17.6 |  |  |  | 17.6 | 19.4 | 18.9 | guide |  |
| 35 | Crown of Maldazzar (284065) | 15.4 |  |  |  | 15.4 | 15.6 | 16.1 | guide |  |
| 36 | Mooncloth Circlet (14140) | 14.5 |  |  |  | 14.5 | 15.3 | 15.8 | guide |  |
| 40 | Ironweave Cowl (22302) | 12.3 |  |  |  | 12.3 | 14.0 | 13.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 59 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nacreous Shell Necklace (22403) | 19.5 |  |  |  | 19.5 | 19.8 | 9.6 | top, current |  |
| 2 | Orb of the Darkmoon (19426) | 17.7 |  |  |  | 17.7 | 18.2 | 18.8 | top, guide |  |
| 3 | Star of Mystaria (12103) | 16.2 |  |  |  | 16.2 | 16.4 | 3.1 | top, guide |  |
| 4 | Dark Advisor's Pendant (18691) | 14.8 |  |  |  | 14.8 | 15.9 | 15.8 | top, guide |  |
| 5 | Lady Maye's Pendant (14558) | 13.3 |  |  |  | 13.3 | 15.4 | 14.5 | top |  |
| 6 | Beads of Ogre Mojo (22149) | 13.0 |  |  |  | 13.0 | 14.5 | 14.0 | top, guide |  |
| 7 | Horn of Ve'han (275736) | 13.7 |  |  |  | 13.7 | 12.9 | 0.0 | top |  |
| 8 | Conqueror's Pendant (270126) | 12.3 |  |  |  | 12.3 | 13.3 | 13.2 | top |  |
| 9 | Demon Worshipper's Necklace (287035) | 11.7 |  |  |  | 11.7 | 13.3 | 12.7 | top, guide |  |
| 10 | Archlight Talisman (15856) | 11.8 |  |  |  | 11.8 | 13.0 | 12.6 | top, guide |  |
| 11 | Emberfury Talisman (12929) | 12.2 |  |  |  | 12.2 | 12.5 | 12.7 | top, guide |  |
| 12 | Jeweled Amulet of Cainwyn (1443) | 10.1 |  |  |  | 10.1 | 12.6 | 11.6 | top |  |
| 13 | Tempest Talisman (18317) | 11.2 |  |  |  | 11.2 | 12.4 | 12.1 | top, guide |  |
| 14 | Museum Keeper's Chain (281636) | 11.0 |  |  |  | 11.0 | 12.2 | 11.8 | top, guide |  |
| 15 | Illegible Dogtags (274384) | 11.0 |  |  |  | 11.0 | 11.6 | 11.6 | top, guide |  |
| 16 | Everstaring Abomination Eye (284097) | 11.1 |  |  |  | 11.1 | 10.7 | 0.9 | top |  |
| 17 | Courier's Clasp (279833) | 9.4 |  |  |  | 9.4 | 10.8 | 10.4 | top |  |
| 18 | Beads of Ogre Might (22150) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top |  |
| 19 | Pendant of Celerity (22340) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top |  |
| 20 | Sentimental Locket (276740) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top |  |
| 21 | Elder Magus Pendant (18397) | 8.6 |  |  |  | 8.6 | 10.0 | 9.6 | top |  |
| 22 | Prismatic Pendant of the Elder (12048, suffix 990397) | 8.3 |  |  |  | 8.3 | 10.0 | 9.4 | top |  |
| 23 | Animated Chain Necklace (18723) | 9.1 |  |  |  | 9.1 | 9.5 | 9.8 | top |  |
| 24 | Frost's Whisper Pendant (281281) | 9.2 |  |  |  | 9.2 | 9.3 | 9.6 | top |  |
| 25 | Anastari Heirloom (18728) | 9.1 |  |  |  | 9.1 | 9.2 | 9.5 | top, guide |  |
| 29 | Braided Seer Stones (282019) | 8.7 |  |  |  | 8.7 | 9.1 | 9.4 | top |  |
| 55 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 2.0 | 2.1 | unvalued: unmodelled use |  |
| 56 | Lady Alizabeth's Pendant (13002) | 1.5 |  |  |  | 1.5 | 2.0 | 2.1 | guide |  |

## shoulder (32 of 344 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 32.1 |  |  |  | 32.1 | 34.3 | 34.0 | top, current |  |
| 2 | Mantle of the Timbermaw (19050) | 23.9 |  |  |  | 23.9 | 25.8 | 25.4 | top, guide |  |
| 3 | Burial Shawl (18681) | 19.4 |  |  |  | 19.4 | 21.4 | 20.8 | top, guide |  |
| 4 | Argent Shoulders (19059) | 19.9 |  |  |  | 19.9 | 20.4 | 21.0 | top, guide |  |
| 5 | Deathmist Mantle (226912) | 15.3 |  |  | 3.4 | 18.7 | 20.6 | 19.9 | top, guide |  |
| 6 | Shroud of the Nathrezim (18720) | 17.8 |  |  |  | 17.8 | 20.2 | 19.4 | top, guide |  |
| 7 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top |  |
| 8 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top, guide |  |
| 9 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top |  |
| 10 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top |  |
| 11 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 12 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 13 | Defiler's Epaulets (20176) | 14.5 |  |  | 2.6 | 17.1 | 19.4 | 18.9 | top, guide |  |
| 14 | Darkspear Shoulderpads (272103) | 16.1 |  |  |  | 16.1 | 19.1 | 17.7 | top, guide |  |
| 15 | Magister's Mantle (16689) | 11.7 |  |  | 4.6 | 16.3 | 18.8 | 17.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Dreadmist Mantle (16701) | 12.3 |  |  | 4.6 | 16.9 | 18.6 | 17.9 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Thuzadin Mantle (22412) | 16.1 |  |  |  | 16.1 | 18.2 | 17.4 | top, guide |  |
| 18 | Felcloth Shoulders (14112) | 17.2 |  |  |  | 17.2 | 17.6 | 18.1 | top, guide |  |
| 19 | Soulstealer Mantle (13374) | 16.1 |  |  |  | 16.1 | 17.9 | 6.6 | top, guide |  |
| 20 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.4 | top |  |
| 21 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.4 | top |  |
| 22 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.4 | top |  |
| 23 | Sunderseer Mantle (13185) | 14.5 |  |  |  | 14.5 | 16.9 | 16.2 | top, guide |  |
| 24 | Rotgrip Mantle (17732) | 14.6 |  |  |  | 14.6 | 16.6 | 15.8 | guide |  |
| 25 | Devout Mantle (16695) | 9.3 |  |  | 4.6 | 13.9 | 16.6 | 15.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Kentic Amice (11624) | 14.6 |  |  |  | 14.6 | 16.4 | 15.9 | guide |  |
| 27 | Necropile Mantle (14633) | 10.6 |  |  | 4.1 | 14.7 | 16.3 | 15.9 | guide |  |
| 32 | Deadwalker Mantle (14538) | 13.7 |  |  |  | 13.7 | 15.0 | 14.7 | guide |  |
| 33 | Runecloth Shoulders (13867) | 13.0 |  |  |  | 13.0 | 14.8 | 14.1 | guide |  |
| 34 | Ghostweave Mantle (254127) | 12.7 |  |  |  | 12.7 | 13.3 | 13.7 | guide |  |
| 40 | Ironweave Mantle (22305) | 9.7 |  |  |  | 9.7 | 11.0 | 10.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 52 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 932 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 24.9 |  |  |  | 24.9 | 25.2 | 15.2 | top, current |  |
| 2 | Fel Cape (279269) | 17.2 |  |  |  | 17.2 | 17.6 | 17.9 | top, guide |  |
| 3 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 14.4 |  |  |  | 14.4 | 14.9 | 15.6 | top, guide |  |
| 4 | Hide of the Wild (18510) | 13.3 |  |  |  | 13.3 | 14.5 | 14.2 | top, guide |  |
| 5 | Master's Cloak of Magic (10249, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top, guide |  |
| 6 | Adventurer's Cape of Magic (10258, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 7 | Masterwork Cape of Magic (10267, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 8 | Supreme Cape of Magic (15437, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 9 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.1 | top |  |
| 10 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.1 | top |  |
| 11 | Amplifying Cloak (18350) | 12.9 |  |  |  | 12.9 | 13.6 | 14.0 | top, guide |  |
| 12 | Shroud of the Exile (15421) | 12.4 |  |  |  | 12.4 | 13.9 | 13.6 | top, guide |  |
| 13 | Spritecaster Cape (11623) | 12.9 |  |  |  | 12.9 | 13.9 | 13.9 | top, guide |  |
| 14 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 15 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 16 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 17 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 18 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 19 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 20 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 31 | Deep Woodlands Cloak (19121) | 11.5 |  |  |  | 11.5 | 12.6 | 12.3 | guide |  |
| 38 | Frostwolf Advisor's Cloak (19085) | 10.8 |  |  |  | 10.8 | 10.9 | 11.2 | guide |  |
| 39 | Cloak of Flames (3475) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | guide |  |
| 42 | Cloak of the Cosmos (18389) | 8.9 |  |  |  | 8.9 | 10.5 | 9.8 | guide |  |
| 43 | Runecloth Cloak (13860) | 8.9 |  |  |  | 8.9 | 9.9 | 9.6 | guide |  |
| 75 | Mageflame Cloak (13007) | 2.7 |  |  |  | 2.7 | 2.7 | 2.8 | guide |  |
| 125 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (31 of 829 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Void (14153) | 37.6 |  |  |  | 37.6 | 39.0 | 39.5 | top, current: unmodelled use |  |
| 2 | Robes of Dark Summons (280057) | 35.1 |  |  |  | 35.1 | 34.2 | 16.8 | top, guide |  |
| 3 | Robe of Winter Night (14136) | 28.7 |  |  |  | 28.7 | 30.3 | 30.4 | top, guide |  |
| 4 | Alanna's Embrace (13314) | 27.7 |  |  |  | 27.7 | 30.2 | 29.7 | top, guide |  |
| 5 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.5 | top |  |
| 6 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.5 | top |  |
| 7 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.5 | top, guide |  |
| 8 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.5 | top |  |
| 9 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.5 | top |  |
| 10 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 26.3 |  |  |  | 26.3 | 26.6 | 27.5 | top |  |
| 11 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 12 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 13 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 14 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 15 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 16 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 17 | Robe of Everlasting Night (18385) | 24.5 |  |  |  | 24.5 | 26.4 | 26.2 | top, guide |  |
| 18 | Deathmist Robe (226906) | 19.4 |  |  | 3.4 | 22.8 | 25.9 | 25.0 | top |  |
| 19 | Magister's Robes (16688) | 17.1 |  |  | 4.6 | 21.7 | 25.2 | 23.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | The Postmaster's Tunic (13388) | 19.9 |  |  | 2.5 | 22.3 | 25.1 | 24.3 | top, guide |  |
| 21 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 24.8 | top |  |
| 25 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 24.8 | top |  |
| 26 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 24.8 | top |  |
| 29 | Felcloth Robe (14106) | 23.1 |  |  |  | 23.1 | 23.4 | 24.1 | guide |  |
| 38 | Robes of the Royal Crown (11924) | 19.8 |  |  |  | 19.8 | 21.7 | 21.5 | guide |  |
| 39 | Necropile Robe (14626) | 15.7 |  |  | 4.1 | 19.8 | 21.7 | 21.4 | guide |  |
| 43 | Devout Robe (16690) | 12.9 |  |  | 4.6 | 17.5 | 20.8 | 19.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Luxurious Smoking Jacket (276394) | 17.6 |  |  |  | 17.6 | 19.7 | 19.0 | guide |  |
| 51 | Dreadmist Robe (16700) | 9.3 |  |  | 4.6 | 13.9 | 16.7 | 15.5 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Ironweave Robe (22301) | 6.8 |  |  |  | 6.8 | 8.5 | 7.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 92 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (33 of 311 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 19.6 |  |  |  | 19.6 | 21.0 | 21.0 | top, current |  |
| 2 | Dryad's Wrist Bindings (19596) | 17.5 |  |  |  | 17.5 | 18.5 | 18.7 | top |  |
| 3 | High Councillor's Bracers of Magic (10136, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top, guide |  |
| 4 | Master's Bracers of Magic (10248, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 5 | Eternal Bindings of Magic (14330, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 6 | Deathmist Bracers (226907) | 9.4 |  |  | 3.4 | 12.8 | 14.2 | 13.6 | top, guide |  |
| 7 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.1 | top |  |
| 8 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.1 | top |  |
| 9 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.1 | top, guide |  |
| 10 | Sublime Wristguards (18497) | 12.3 |  |  |  | 12.3 | 13.8 | 13.5 | top, guide |  |
| 11 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 12 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 13 | Necropile Cuffs (14629) | 7.8 |  |  | 4.1 | 11.9 | 13.3 | 12.8 | top, guide |  |
| 14 | Dreadmist Bracers (16703) | 7.1 |  |  | 4.6 | 11.7 | 13.2 | 12.6 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 12.2 |  |  |  | 12.2 | 12.3 | 12.7 | top |  |
| 16 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 12.2 |  |  |  | 12.2 | 12.3 | 12.7 | top |  |
| 17 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 12.2 |  |  |  | 12.2 | 12.3 | 12.7 | top |  |
| 18 | Magister's Bindings (16683) | 5.9 |  |  | 4.6 | 10.5 | 12.2 | 11.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Runecloth Cuffs (254123) | 11.0 |  |  |  | 11.0 | 12.2 | 11.8 | top, guide |  |
| 20 | Devout Bracers (16697) | 6.1 |  |  | 4.6 | 10.7 | 12.0 | 11.6 | top, guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Netherpearl Cuffs (254067) | 10.6 |  |  |  | 10.6 | 11.7 | 11.5 | top, guide |  |
| 22 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 10.9 |  |  |  | 10.9 | 11.0 | 11.4 | top |  |
| 23 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 10.9 |  |  |  | 10.9 | 11.0 | 11.4 | top |  |
| 24 | Manacle Cuffs (11962) | 9.2 |  |  |  | 9.2 | 10.9 | 10.1 | guide |  |
| 25 | Cultist's Cuffs (284104) | 10.0 |  |  |  | 10.0 | 10.4 | 10.8 | guide |  |
| 26 | Funeral Cuffs (12626) | 8.2 |  |  |  | 8.2 | 9.7 | 9.0 | guide |  |
| 29 | Nethergeld Cuffs (254061) | 7.6 |  |  |  | 7.6 | 8.7 | 8.4 | guide |  |
| 30 | Aristocratic Cuffs (12546) | 6.9 |  |  |  | 6.9 | 8.6 | 7.7 | guide |  |
| 31 | Ironweave Bracers (22313) | 7.3 |  |  |  | 7.3 | 7.9 | 2.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 32 | Earthenweave Cuffs (254131) | 7.1 |  |  |  | 7.1 | 7.6 | 7.8 | guide |  |
| 33 | Wyrmthalak's Shackles (13958) | 6.8 |  |  |  | 6.8 | 7.5 | 7.7 | guide |  |
| 36 | Magiskull Cuffs (13107) | 4.3 |  |  |  | 4.3 | 6.2 | 5.1 | guide |  |
| 37 | Netherflame Cuffs (254065) | 3.9 |  |  |  | 3.9 | 4.9 | 4.5 | guide |  |

## hands (27 of 366 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deathmist Wraps (226911) | 23.8 |  |  | 3.4 | 27.2 | 28.1 | 17.7 | top, current |  |
| 2 | Sandworm Skin Gloves (20716) | 22.0 |  |  |  | 22.0 | 22.8 | 23.1 | top |  |
| 3 | Hands of Power (13253) | 20.7 |  |  |  | 20.7 | 22.2 | 22.3 | top, guide |  |
| 4 | Felcloth Gloves (18407) | 21.2 |  |  |  | 21.2 | 21.4 | 22.1 | top, guide |  |
| 5 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top, guide |  |
| 6 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top |  |
| 7 | Dreadmist Wraps (16705) | 14.2 |  |  | 4.6 | 18.8 | 19.7 | 9.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 9 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 10 | Compound Gloves (287018) | 19.0 |  |  |  | 19.0 | 18.5 | 8.8 | top |  |
| 11 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 17.3 |  |  |  | 17.3 | 17.5 | 18.1 | top |  |
| 12 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 17.3 |  |  |  | 17.3 | 17.5 | 18.1 | top |  |
| 13 | Earth Warder's Gloves (21318) | 16.9 |  |  |  | 16.9 | 17.1 | 17.6 | top, guide |  |
| 14 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.4 | top |  |
| 15 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.4 | top |  |
| 16 | Mana Shaping Handwraps (22256) | 15.8 |  |  |  | 15.8 | 17.4 | 17.1 | top, guide |  |
| 17 | Black Gloves (254101) | 15.5 |  |  |  | 15.5 | 17.0 | 16.9 | top, guide |  |
| 18 | Magister's Gloves (16684) | 10.3 |  |  | 4.6 | 14.9 | 17.0 | 16.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.1 | top |  |
| 20 | Raider Handwraps (272097) | 13.0 |  |  |  | 13.0 | 16.0 | 14.5 | top, guide |  |
| 21 | Desert Bloom Gloves (20717) | 14.8 |  |  |  | 14.8 | 15.7 | 15.8 | top |  |
| 22 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.4 | top |  |
| 24 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.4 | top |  |
| 27 | Devout Gloves (16692) | 8.0 |  |  | 4.6 | 12.6 | 14.4 | 14.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Gloves of Shadowy Mist (18306) | 13.2 |  |  |  | 13.2 | 13.6 | 14.3 | guide |  |
| 46 | Inferno Gloves (18408) | 6.5 |  |  |  | 6.5 | 7.5 | 7.0 | guide |  |
| 48 | Ironweave Gloves (22304) | 5.8 |  |  |  | 5.8 | 7.1 | 6.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (29 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 35.3 |  |  |  | 35.3 | 37.3 | 26.6 | top, current |  |
| 2 | Belt of the Archmage (18405) | 27.0 |  |  |  | 27.0 | 29.2 | 28.7 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 19.8 |  |  | 2.6 | 22.4 | 23.5 | 23.5 | top, guide |  |
| 4 | Magician's Cord (272393) | 20.7 |  |  |  | 20.7 | 23.5 | 22.4 | top, guide |  |
| 5 | Ban'thok Sash (11662) | 22.3 |  |  |  | 22.3 | 22.9 | 12.6 | top, guide |  |
| 6 | Deathmist Belt (226905) | 15.3 |  |  | 3.4 | 18.7 | 20.6 | 20.1 | top, guide |  |
| 7 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top, guide |  |
| 8 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 9 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 10 | Dreadmist Belt (16702) | 12.3 |  |  | 4.6 | 16.9 | 18.9 | 18.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Magister's Belt (16685) | 11.7 |  |  | 4.6 | 16.3 | 18.7 | 17.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 17.3 |  |  |  | 17.3 | 17.5 | 18.1 | top |  |
| 13 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 17.3 |  |  |  | 17.3 | 17.5 | 18.1 | top |  |
| 14 | Frostwolf Cloth Belt (19090) | 16.4 |  |  |  | 16.4 | 17.6 | 17.4 | top, guide |  |
| 15 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.4 | top |  |
| 16 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.4 | top |  |
| 17 | Clutch of Andros (13956) | 15.4 |  |  |  | 15.4 | 16.8 | 5.7 | top |  |
| 18 | Defiler's Cloth Girdle (20165) | 15.7 |  |  |  | 15.7 | 16.7 | 16.6 | top |  |
| 19 | Dustfeather Sash (12589) | 14.2 |  |  |  | 14.2 | 16.2 | 15.5 | top, guide |  |
| 20 | Devout Belt (16696) | 9.0 |  |  | 4.6 | 13.6 | 16.2 | 15.1 | top, guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.1 | top |  |
| 22 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.1 | top |  |
| 23 | Black Waistcord (254087) | 14.5 |  |  |  | 14.5 | 15.6 | 15.4 | top, guide |  |
| 26 | Thuzadin Sash (18740) | 13.3 |  |  |  | 13.3 | 15.2 | 14.8 | guide |  |
| 27 | Wisdom of the Timbermaw (19047) | 12.9 |  |  |  | 12.9 | 14.9 | 14.3 | guide |  |
| 28 | Satyrmane Sash (17755) | 13.3 |  |  |  | 13.3 | 14.5 | 14.2 | guide |  |
| 30 | Valconian Sash (12083) | 13.1 |  |  |  | 13.1 | 13.2 | 13.6 | guide |  |
| 32 | Oddly Magical Belt (18475) | 12.3 |  |  |  | 12.3 | 12.4 | 12.8 | guide |  |
| 43 | Ironweave Belt (22306) | 5.8 |  |  |  | 5.8 | 7.1 | 6.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (27 of 398 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deathmist Leggings (226910) | 26.6 |  |  | 3.4 | 30.0 | 31.5 | 20.8 | top, guide |  |
| 2 | Outrider's Silk Leggings (22747) | 27.3 |  |  |  | 27.3 | 30.0 | 29.5 | top, current |  |
| 3 | Leggings of Torment (22342) | 25.8 |  |  |  | 25.8 | 27.9 | 27.5 | top, guide |  |
| 4 | Skyshroud Leggings (13170) | 26.1 |  |  |  | 26.1 | 27.7 | 27.6 | top, guide |  |
| 5 | Magister's Leggings (16687) | 20.7 |  |  | 4.6 | 25.3 | 27.3 | 17.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top, guide |  |
| 7 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 8 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 25.6 |  |  |  | 25.6 | 26.0 | 26.8 | top |  |
| 9 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 25.0 |  |  |  | 25.0 | 25.3 | 26.1 | top |  |
| 10 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 24.8 | top |  |
| 11 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 23.7 |  |  |  | 23.7 | 24.0 | 24.8 | top |  |
| 12 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.4 | 24.1 | top |  |
| 13 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 23.1 |  |  |  | 23.1 | 23.4 | 24.1 | top |  |
| 14 | Ghostweave Pants (14144) | 21.9 |  |  |  | 21.9 | 22.9 | 23.7 | top, guide |  |
| 15 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 21.8 |  |  |  | 21.8 | 22.1 | 22.8 | top |  |
| 16 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 21.8 |  |  |  | 21.8 | 22.1 | 22.8 | top |  |
| 17 | Spiritshroud Leggings (12965) | 20.2 |  |  |  | 20.2 | 22.7 | 22.3 | top, guide |  |
| 18 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 21.2 |  |  |  | 21.2 | 21.4 | 22.1 | top |  |
| 19 | Opulent Leggings of Shadow Wrath (14283, suffix 1859) | 21.2 |  |  |  | 21.2 | 21.4 | 22.1 | top |  |
| 20 | Dreadmist Leggings (16699) | 14.8 |  |  | 4.6 | 19.4 | 21.9 | 21.4 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | The Postmaster's Trousers (13389) | 16.5 |  |  | 2.5 | 19.0 | 21.9 | 21.0 | top, guide |  |
| 22 | Spellshock Leggings (9484) | 20.2 |  |  |  | 20.2 | 21.5 | 21.4 | top, guide |  |
| 23 | Felcloth Pants (14107) | 19.7 |  |  |  | 19.7 | 21.2 | 21.0 | top, guide |  |
| 28 | Devout Skirt (16694) | 12.2 |  |  | 4.6 | 16.8 | 19.4 | 18.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Necropile Leggings (14632) | 11.9 |  |  | 4.1 | 16.0 | 18.5 | 17.6 | guide |  |
| 32 | Threadbare Trousers (18346) | 17.7 |  |  |  | 17.7 | 17.9 | 18.4 | guide |  |
| 34 | Ironweave Pants (22303) | 14.3 |  |  |  | 14.3 | 15.3 | 4.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (33 of 358 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top |  |
| 2 | Master's Boots of Magic (10247, suffix 990447) | 19.2 |  |  |  | 19.2 | 19.4 | 20.0 | current |  |
| 2 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top, guide |  |
| 3 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 19.2 |  |  |  | 19.2 | 19.5 | 20.1 | top |  |
| 4 | Omnicast Boots (11822) | 18.4 |  |  |  | 18.4 | 19.9 | 19.6 | top, guide |  |
| 5 | Dragonrider Boots (18102) | 17.9 |  |  |  | 17.9 | 19.8 | 19.2 | top, guide |  |
| 6 | Kayser's Boots of Precision (22231) | 18.2 |  |  |  | 18.2 | 19.5 | 8.6 | top, guide |  |
| 7 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 8 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 9 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 18.6 |  |  |  | 18.6 | 18.8 | 19.4 | top |  |
| 10 | Deathmist Sandals (226908) | 13.7 |  |  | 3.4 | 17.1 | 19.1 | 18.6 | top, guide |  |
| 11 | Necropile Boots (14631) | 13.4 |  |  | 4.1 | 17.5 | 19.1 | 18.8 | top, guide |  |
| 12 | Venomspew Footpads (275606) | 17.7 |  |  |  | 17.7 | 18.2 | 18.8 | top, guide |  |
| 13 | Magister's Boots (16682) | 11.8 |  |  | 4.6 | 16.4 | 18.6 | 18.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 16.7 |  |  |  | 16.7 | 16.9 | 17.4 | top |  |
| 15 | Black Sandals (254113) | 15.1 |  |  |  | 15.1 | 16.2 | 16.1 | top, guide |  |
| 16 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.1 | top |  |
| 17 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 15.4 |  |  |  | 15.4 | 15.6 | 16.1 | top |  |
| 18 | The Postmaster's Treads (13391) | 11.3 |  |  | 2.5 | 13.8 | 15.7 | 15.0 | top, guide |  |
| 19 | Wolfrunner Shoes (13101) | 13.8 |  |  |  | 13.8 | 15.6 | 15.3 | top |  |
| 20 | Dreadmist Sandals (16704) | 9.7 |  |  | 4.6 | 14.3 | 15.5 | 15.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.4 | top |  |
| 22 | Opulent Boots of Shadow Wrath (14285, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.4 | top |  |
| 23 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.4 | top |  |
| 24 | Maleki's Footwraps (18735) | 13.7 |  |  |  | 13.7 | 15.0 | 14.7 | guide |  |
| 25 | Defiler's Cloth Boots (20159) | 11.2 |  |  | 2.6 | 13.8 | 14.8 | 14.6 | guide |  |
| 26 | Ghostweave Boots (254129) | 13.6 |  |  |  | 13.6 | 14.2 | 14.7 | guide |  |
| 27 | Ironweave Boots (22311) | 13.3 |  |  |  | 13.3 | 13.9 | 3.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 28 | Devout Sandals (16691) | 7.3 |  |  | 4.6 | 11.9 | 13.7 | 13.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Ogreseer Tower Boots (13282) | 11.5 |  |  |  | 11.5 | 13.5 | 12.9 | guide |  |
| 44 | Stormcloth Boots (10039) | 6.1 |  |  |  | 6.1 | 6.2 | 6.4 | guide: set not in the sim |  |
| 47 | Fiery Sandals (254111) | 4.8 |  |  |  | 4.8 | 5.8 | 5.3 | guide |  |
| 49 | Fire Striders (13369) | 4.2 |  |  |  | 4.2 | 4.4 | 4.5 | guide |  |

## finger (30 of 597 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Channeler's Ring (272406) | 21.0 |  |  |  | 21.0 | 22.0 | 11.4 | top, current | yes |
| 2 | Rune Band of Wizardry (22339) | 20.5 |  |  |  | 20.5 | 20.0 | 10.4 | top, current | yes |
| 3 | Eye of Orgrimmar (12545) | 17.6 |  |  |  | 17.6 | 18.6 | 18.6 | top, guide |  |
| 4 | Don Julio's Band (19325) | 18.1 |  |  |  | 18.1 | 17.8 | 7.9 | top, guide |  |
| 5 | Maiden's Circle (13001) | 16.2 |  |  |  | 16.2 | 17.3 | 17.4 | top, guide |  |
| 6 | Don Mauricio's Band of Domination (22433) | 16.0 |  |  |  | 16.0 | 16.4 | 16.7 | top, guide |  |
| 7 | Jereman's Bauble (275738) | 15.0 |  |  |  | 15.0 | 16.6 | 16.3 | top, guide |  |
| 8 | Band of the Damned (276073) | 14.9 |  |  |  | 14.9 | 16.5 | 16.2 | top, guide |  |
| 9 | The Postmaster's Seal (13392) | 11.9 |  |  | 2.5 | 14.4 | 15.3 | 15.5 | top, guide |  |
| 10 | Ring of Demonic Guile (18314) | 14.1 |  |  |  | 14.1 | 14.8 | 4.6 | top, guide |  |
| 11 | Don Rodrigo's Band (21563) | 12.5 |  |  |  | 12.5 | 13.0 | 13.2 | top, guide |  |
| 12 | Blood of the Martyr (17045) | 11.8 |  |  |  | 11.8 | 13.0 | 12.6 | top, guide |  |
| 13 | Deep Rooted Ring (19109) | 11.8 |  |  |  | 11.8 | 13.0 | 12.6 | top |  |
| 14 | Advisor's Ring (19518) | 11.7 |  |  |  | 11.7 | 12.2 | 12.8 | top, guide |  |
| 15 | Venomvessel Ring (280015) | 12.5 |  |  |  | 12.5 | 12.1 | 1.3 | top |  |
| 16 | Seal of Rivendare (13345) | 10.5 |  |  |  | 10.5 | 12.4 | 11.5 | top |  |
| 17 | Fordring's Seal (16058) | 10.7 |  |  |  | 10.7 | 11.5 | 11.4 | top |  |
| 18 | Advisor's Ring (19519) | 10.2 |  |  |  | 10.2 | 10.6 | 11.2 | top |  |
| 19 | Band of Mending (22334) | 10.0 |  |  |  | 10.0 | 11.1 | 11.0 | top |  |
| 20 | Amalgam's Band (22326) | 9.8 |  |  |  | 9.8 | 11.0 | 10.9 | top |  |
| 21 | Blackstone Ring (17713) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top |  |
| 22 | Tarnished Elven Ring (18500) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top |  |
| 23 | Cutthroat's Signet (272408) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top |  |
| 24 | Runed Ring of Intellect (862, suffix 214) | 8.9 |  |  |  | 8.9 | 10.5 | 9.8 | top, guide |  |
| 26 | Cyclopean Band (11824) | 9.1 |  |  |  | 9.1 | 10.1 | 9.9 | top |  |
| 29 | Band of Rumination (18103) | 8.8 |  |  |  | 8.8 | 9.5 | 9.9 | top |  |
| 36 | Blessed Band of Light (272407) | 8.5 |  |  |  | 8.5 | 8.9 | 9.2 | guide |  |
| 55 | Flaming Band of Intellect (12926, suffix 176) | 5.6 |  |  |  | 5.6 | 6.7 | 6.1 | guide |  |
| 58 | Signet of the Soulless Rider (284102) | 6.1 |  |  |  | 6.1 | 6.2 | 1.3 | unvalued: set not in the sim |  |
| 95 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 104 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 7.5 | 11.6 |  |  | 19.2 | 19.5 | 19.5 | top, current |  |
| 2 | Weakness Analyzer (272438) | 13.8 | 2.5 |  |  | 16.3 | 16.5 | 16.9 | top, current |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.8 |  |  | 16.8 | 16.8 | 16.8 | top |  |
| 4 | Blackhand's Breadth (13965) | 7.5 | 8.2 |  |  | 15.7 | 16.1 | 16.1 | top |  |
| 5 | Royal Seal of Eldre'Thalas (18467) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top, guide |  |
| 6 | Second Wind (11819) | 3.8 | 8.2 |  |  | 12.1 | 12.1 | 12.2 | top, guide |  |
| 7 | Briarwood Reed (12930) | 11.5 |  |  |  | 11.5 | 11.7 | 12.0 | top, guide |  |
| 8 | Everlook Delivery Bot (274760) | 0.0 | 10.6 |  |  | 10.6 | 10.6 | 10.6 | top, guide |  |
| 9 | Smolderweb's Eye (13213) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | top, guide |  |
| 10 | Jewel of the Guard Captain (270225) | 9.9 |  |  |  | 9.9 | 10.2 | 10.4 | top |  |
| 11 | Smokey's Lighter (13171) | 0.0 | 10.0 |  |  | 10.0 | 10.0 | 10.0 | top |  |
| 12 | Burst of Knowledge (11832) | 2.0 | 6.2 |  |  | 8.2 | 8.8 | 9.4 | top |  |
| 13 | Bolt's Charged Eyeball (280032) | 0.0 | 8.9 |  |  | 8.9 | 8.9 | 8.9 | top |  |
| 14 | Zarla's Snack Pouch (276744) | 8.5 |  |  |  | 8.5 | 8.6 | 8.8 | top |  |
| 15 | Everlook Pathcarver (274759) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 16 | Barov Peasant Caller (14022) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 17 | Draconic Infused Emblem (22268) | 0.0 | 7.4 |  |  | 7.4 | 7.4 | 7.4 | top, guide |  |
| 18 | Rune of the Guard Captain (19120) | 7.4 |  |  |  | 7.4 | 6.9 | 0.0 | top, guide |  |
| 19 | Serenity Field (272439) | 5.4 | 0.1 |  |  | 5.5 | 5.5 | 5.7 | top |  |
| 20 | Pimgib's Collar (18354) | 4.0 |  |  |  | 4.0 | 4.7 | 5.4 | top, guide |  |
| 21 | Cannonball Runner (13382) | 5.3 |  |  |  | 5.3 | 5.0 | 0.0 | top, unvalued: unmodelled use |  |
| 22 | Uther's Strength (11302) | 4.6 |  |  |  | 4.6 | 4.7 | 4.8 | top |  |
| 23 | Adaptive Combat Assistant (272437) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top |  |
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
| 1 | Ironbark Staff (20220) | 86.5 |  |  |  | 86.5 | 89.6 | 90.8 | top, top two-hand, guide |  |
| 2 | Mindfang (20214) | 75.2 |  |  |  | 75.2 | 76.3 | 78.4 | top, top one-hand, current |  |
| 3 | Headmaster's Charge (13937) | 71.1 | 2.6 |  |  | 73.7 | 75.3 | 77.5 | top, top two-hand, guide |  |
| 4 | Staff of Sorrow (280082) | 72.4 |  |  |  | 72.4 | 74.5 | 60.3 | top, top two-hand, guide |  |
| 5 | Lord Valthalak's Staff of Command (22335) | 71.2 |  |  |  | 71.2 | 73.5 | 63.9 | top, top two-hand, guide |  |
| 6 | Rod of the Ogre Magi (18534) | 69.0 |  |  |  | 69.0 | 72.6 | 73.1 | top, top two-hand, guide |  |
| 7 | Nanaya's Control Spire (280023) | 67.9 |  |  |  | 67.9 | 71.2 | 72.5 | top, top two-hand |  |
| 8 | Stoneflower Staff (18353) | 67.4 |  |  |  | 67.4 | 71.0 | 71.1 | top, top two-hand, guide |  |
| 9 | Whiteout Staff (19101) | 63.2 |  |  |  | 63.2 | 66.6 | 66.7 | top, top two-hand, guide |  |
| 10 | Trindlehaven Staff (13161) | 61.6 |  |  |  | 61.6 | 65.4 | 65.9 | top, top two-hand, guide |  |
| 11 | Witchblade (13964) | 61.4 |  |  |  | 61.4 | 63.0 | 64.3 | top, top one-hand, guide |  |
| 12 | Dancing Sliver (15854) | 58.1 |  |  |  | 58.1 | 61.2 | 62.2 | top, top two-hand |  |
| 13 | Darkspear Insurgent's Spellblade (272083) | 58.6 |  |  |  | 58.6 | 60.7 | 61.7 | top, top one-hand, guide |  |
| 14 | Grove Subjugator's Blade (287034) | 58.8 |  |  |  | 58.8 | 59.4 | 60.9 | top, top one-hand, guide |  |
| 15 | Wisepaw Totem (274420) | 56.6 |  |  |  | 56.6 | 59.7 | 59.7 | top |  |
| 16 | Kindling Stave (11750) | 56.7 |  |  |  | 56.7 | 58.9 | 59.5 | top |  |
| 17 | Blade of the New Moon (18372) | 56.4 |  |  |  | 56.4 | 57.1 | 58.9 | top, top one-hand, guide |  |
| 18 | Mind Carver (18396) | 55.3 |  |  |  | 55.3 | 56.0 | 57.7 | top, top one-hand, guide |  |
| 19 | Blade of Necromancy (22332) | 55.3 |  |  |  | 55.3 | 56.0 | 57.7 | top, top one-hand |  |
| 20 | Blade of Eternal Darkness (17780) | 47.7 | 7.5 |  |  | 55.1 | 55.7 | 57.1 | top, top one-hand, guide |  |
| 21 | Spire of the Stoneshaper (12532) | 53.5 |  |  |  | 53.5 | 55.9 | 56.3 | top, unvalued: unmodelled use |  |
| 22 | Inventor's Focal Sword (17719) | 53.7 |  |  |  | 53.7 | 54.5 | 56.0 | top one-hand, guide |  |
| 24 | Arbiter's Blade (11784) | 54.8 |  |  |  | 54.8 | 55.4 | 49.6 | top one-hand, guide |  |
| 25 | Blood-Etched Blade (11922) | 50.7 |  |  |  | 50.7 | 51.3 | 52.9 | top one-hand |  |
| 32 | Solstice Staff of Magic (15278, suffix 990713) | 46.6 |  |  |  | 46.6 | 49.9 | 49.4 | guide |  |
| 33 | Holy War Sword of Magic (15221, suffix 990634) | 46.9 |  |  |  | 46.9 | 48.7 | 49.2 | guide |  |
| 67 | Elemental Mage Staff (944) | 27.3 |  |  |  | 27.3 | 30.5 | 29.4 | guide |  |
| 78 | Ironwood Blade (279259) | 10.5 |  |  |  | 10.5 | 9.9 | 0.0 | guide |  |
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
| 1 | Therazane's Touch (19315) | 22.3 |  |  |  | 22.3 | 22.5 | 23.2 | top, current |  |
| 2 | Tome of Shadow Force (19309) | 19.9 |  |  |  | 19.9 | 20.1 | 20.8 | top, guide |  |
| 3 | Obsidian Bauble (18316) | 17.6 |  |  |  | 17.6 | 18.9 | 18.6 | top, guide |  |
| 4 | Book of the Dead (13353) | 15.0 |  |  |  | 15.0 | 17.2 | 16.6 | top, guide: unmodelled use |  |
| 5 | Spirit of Aquementas (11904) | 16.1 |  |  |  | 16.1 | 16.3 | 16.8 | top, guide |  |
| 6 | Scepter of Interminable Focus (22329) | 15.6 |  |  |  | 15.6 | 16.8 | 11.4 | top, guide |  |
| 7 | Tome of the Lost (22253) | 15.6 |  |  |  | 15.6 | 16.5 | 16.5 | top, guide |  |
| 8 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.4 | top, guide |  |
| 9 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.4 | top |  |
| 10 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 14.7 |  |  |  | 14.7 | 14.9 | 15.4 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 13.8 |  |  |  | 13.8 | 14.0 | 14.4 | top |  |
| 15 | Drakestone of Shadow Wrath (10796, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.1 | top |  |
| 16 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.1 | top |  |
| 17 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 13.5 |  |  |  | 13.5 | 13.6 | 14.1 | top |  |
| 18 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 19 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 20 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 12.8 |  |  |  | 12.8 | 13.0 | 13.4 | top |  |
| 21 | Globe of D'sak (13261) | 11.8 |  |  |  | 11.8 | 13.1 | 12.7 | top, guide |  |
| 23 | Abjurer's Crystal of Shadow Wrath (9944, suffix 1849) | 12.2 |  |  |  | 12.2 | 12.3 | 12.7 | top |  |
| 25 | Lei of the Lifegiver (19312) | 10.5 |  |  |  | 10.5 | 10.9 | 11.6 | guide |  |
| 38 | Tome of Sacrifice (18602) | 8.3 |  |  |  | 8.3 | 8.4 | 8.7 | guide |  |
| 47 | Tome of Fiery Arcana (19311) | 4.7 |  |  |  | 4.7 | 4.8 | 4.9 | guide |  |
| 52 | Lapidis Tankard of Tidesippe (4696) | 2.8 |  |  |  | 2.8 | 4.0 | 3.8 | guide: unmodelled use |  |
| 67 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (22 of 176 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bonecreeper Stylus (13938) | 9.7 |  |  |  | 9.7 | 10.4 | 10.3 | top, current |  |
| 2 | Oblivion's Touch (18761) | 8.7 |  |  |  | 8.7 | 9.5 | 9.3 | top, guide |  |
| 3 | Skul's Ghastly Touch (13396) | 9.0 |  |  |  | 9.0 | 9.1 | 9.4 | top, guide |  |
| 4 | Lunar Wand of Magic (15283, suffix 990144) | 8.5 |  |  |  | 8.5 | 8.6 | 8.8 | top, guide |  |
| 5 | Ritssyn's Wand of Bad Mojo (22408) | 8.5 |  |  |  | 8.5 | 8.6 | 8.8 | top, guide |  |
| 6 | Felflick's Fire Flicker (275837) | 7.1 |  |  |  | 7.1 | 7.2 | 7.5 | top, guide |  |
| 7 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.1 |  |  |  | 7.1 | 7.1 | 7.4 | top |  |
| 8 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.1 |  |  |  | 7.1 | 7.1 | 7.4 | top, guide |  |
| 9 | Lethtendris's Wand (18301) | 6.9 |  |  |  | 6.9 | 7.0 | 7.2 | top, guide |  |
| 10 | Greater Eternal Wand (249237) | 6.9 |  |  |  | 6.9 | 7.0 | 7.2 | top, guide |  |
| 11 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.4 |  |  |  | 6.4 | 6.5 | 6.7 | top |  |
| 12 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.4 |  |  |  | 6.4 | 6.5 | 6.7 | top |  |
| 13 | Lesser Eternal Wand (249232) | 6.1 |  |  |  | 6.1 | 6.2 | 6.4 | top, guide |  |
| 14 | Torch of Light (279246) | 5.7 |  |  |  | 5.7 | 6.2 | 6.4 | top, guide |  |
| 15 | Tidesong Wand (276735) | 4.8 |  |  |  | 4.8 | 5.4 | 5.1 | top, guide |  |
| 16 | Satyr's Touch (287036) | 5.3 |  |  |  | 5.3 | 5.0 | 0.0 | top, guide |  |
| 17 | Wand of Eternal Light (22254) | 4.3 |  |  |  | 4.3 | 5.2 | 5.0 | top, guide |  |
| 18 | Sparklance Wand (280031) | 4.2 |  |  |  | 4.2 | 4.5 | 4.5 | top |  |
| 19 | Noxious Shooter (17745) | 3.8 |  |  |  | 3.8 | 3.9 | 4.0 | top, guide |  |
| 20 | Nature's Breath (19118) | 1.5 |  |  |  | 1.5 | 2.2 | 1.8 | top |  |
| 21 | Pyric Caduceus (11748) | 1.9 |  |  |  | 1.9 | 2.1 | 2.1 | top, guide |  |
| 22 | Serpentine Skuller (12605) | 2.0 |  |  |  | 2.0 | 2.0 | 2.1 | top |  |

