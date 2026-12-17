# Shortlist: destruction

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `3838f2613d8d4ed7ca17`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 17.9% (above 16% spell hit).

Final set: spell hit 16.8% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 9.0913, SpellHaste 7.7099, SpellPenetration 1.0907, SpellPower 0.8192, SpellDamage 0.8192, ShadowPower 0.6861
- below 16% spell hit: Hit 9.5533, Crit 8.5145, SpellHaste 5.9540, SpellPenetration 1.0264, SpellPower 0.7852, SpellDamage 0.7852
- above 16% spell hit: Crit 9.0913, SpellHaste 7.7099, SpellPenetration 1.0907, SpellPower 0.8192, SpellDamage 0.8192, ShadowPower 0.6861

## head (35 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 27.5 |  |  | 4.4 | 31.8 | 40.1 | 31.8 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Crown of the Hollow Queen (278615) | 32.1 |  |  |  | 32.1 | 39.3 | 32.1 | top |  |
| 3 | Tempestwing Circlet (278280) | 39.0 |  |  |  | 39.0 | 35.5 | 39.0 | top |  |
| 4 | Spellweaver's Turban (22267) | 28.6 |  |  |  | 28.6 | 37.0 | 28.6 | top, guide |  |
| 5 | Shawl of the Seventh Vision (279484) | 27.1 |  |  |  | 27.1 | 35.6 | 27.1 | top |  |
| 6 | Hood of Twisted Renewal (278247) | 34.5 |  |  |  | 34.5 | 31.5 | 34.5 | top |  |
| 7 | Deathmist Mask (226909) | 21.5 |  |  | 3.5 | 25.0 | 32.3 | 25.0 | top, guide |  |
| 8 | Nemesis Skullcap (16929) | 31.4 |  |  |  | 31.4 | 29.3 | 31.4 | top |  |
| 9 | Circlet of Preserved Moments (278940) | 31.1 |  |  |  | 31.1 | 28.3 | 31.1 | top |  |
| 10 | Crimson Felt Hat (18727) | 28.6 |  |  |  | 28.6 | 26.9 | 28.6 | top, guide |  |
| 11 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 28.1 |  |  |  | 28.1 | 26.9 | 28.1 | top |  |
| 12 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 13 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top, guide |  |
| 14 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 15 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 16 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 25.4 |  |  |  | 25.4 | 24.3 | 25.4 | top |  |
| 17 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 25.4 |  |  |  | 25.4 | 24.3 | 25.4 | top |  |
| 18 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 24.7 |  |  |  | 24.7 | 23.6 | 24.7 | top |  |
| 19 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 24.7 |  |  |  | 24.7 | 23.6 | 24.7 | top |  |
| 20 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 24.7 |  |  |  | 24.7 | 23.6 | 24.7 | top |  |
| 21 | Dreadmist Mask (16698) | 19.4 |  |  | 4.9 | 24.3 | 22.2 | 24.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Felcloth Hood (14111) | 23.4 |  |  |  | 23.4 | 21.8 | 23.4 | guide |  |
| 24 | The Postmaster's Band (13390) | 20.5 |  |  | 2.6 | 23.1 | 20.9 | 23.1 | guide |  |
| 26 | Magister's Crown (16686) | 17.5 |  |  | 4.9 | 22.4 | 20.0 | 22.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Brewmancer Nightcap (276877) | 22.2 |  |  |  | 22.2 | 20.7 | 22.2 | guide |  |
| 28 | Spellpower Goggles Xtreme Plus (15999) | 22.1 |  |  |  | 22.1 | 21.2 | 22.1 | guide |  |
| 29 | Cowl of Dark Ambition (280072) | 21.7 |  |  |  | 21.7 | 19.9 | 21.7 | guide |  |
| 30 | Dreamweave Circlet (10041) | 21.4 |  |  |  | 21.4 | 20.0 | 21.4 | guide |  |
| 35 | Devout Crown (16693) | 14.3 |  |  | 4.9 | 19.2 | 17.3 | 19.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 19.0 |  |  |  | 19.0 | 17.3 | 19.0 | guide |  |
| 41 | Crown of Maldazzar (284065) | 16.5 |  |  |  | 16.5 | 15.7 | 16.5 | guide |  |
| 43 | Mooncloth Circlet (14140) | 15.7 |  |  |  | 15.7 | 15.1 | 15.7 | guide |  |
| 50 | Ironweave Cowl (22302) | 13.2 |  |  |  | 13.2 | 11.8 | 13.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 23.8 |  |  |  | 23.8 | 33.0 | 23.8 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 24.7 |  |  |  | 24.7 | 23.4 | 24.7 | top |  |
| 3 | Orb of the Darkmoon (19426) | 19.0 |  |  |  | 19.0 | 18.2 | 19.0 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 9.6 |  |  |  | 9.6 | 18.3 | 9.6 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 9.1 |  |  |  | 9.1 | 18.1 | 9.1 | top |  |
| 6 | Dark Advisor's Pendant (18691) | 16.0 |  |  |  | 16.0 | 14.8 | 16.0 | top, guide |  |
| 7 | Whisperchain Amulet (278453) | 15.6 |  |  |  | 15.6 | 14.8 | 15.6 | top |  |
| 8 | Hunter's Trophy (278980) | 0.0 |  |  |  | 0.0 | 15.3 | 0.0 | top |  |
| 9 | Umbrinoth's Heart (278913) | 14.8 |  |  |  | 14.8 | 13.6 | 14.8 | top |  |
| 10 | Star of Mystaria (12103) | 2.8 |  |  |  | 2.8 | 14.7 | 2.8 | top, guide |  |
| 11 | Lady Maye's Pendant (14558) | 14.4 |  |  |  | 14.4 | 12.7 | 14.4 | top |  |
| 12 | Beads of Ogre Mojo (22149) | 14.0 |  |  |  | 14.0 | 12.8 | 14.0 | top, guide |  |
| 13 | Emberfury Talisman (12929) | 14.0 |  |  |  | 14.0 | 13.2 | 14.0 | top, guide |  |
| 14 | Skywarden Pendant (278298) | 4.5 |  |  |  | 4.5 | 13.8 | 4.5 | top |  |
| 15 | Locket of Forbidden Love (279498) | 13.6 |  |  |  | 13.6 | 12.8 | 13.6 | top |  |
| 16 | Conqueror's Pendant (270126) | 13.2 |  |  |  | 13.2 | 12.3 | 13.2 | top |  |
| 17 | Tempest Talisman (18317) | 13.1 |  |  |  | 13.1 | 12.1 | 13.1 | top, guide |  |
| 18 | Demon Worshipper's Necklace (287035) | 12.7 |  |  |  | 12.7 | 11.4 | 12.7 | top, guide |  |
| 19 | Archlight Talisman (15856) | 12.7 |  |  |  | 12.7 | 11.6 | 12.7 | top, guide |  |
| 20 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 12.4 | 0.0 | top |  |
| 21 | Museum Keeper's Chain (281636) | 11.8 |  |  |  | 11.8 | 10.8 | 11.8 | top, guide |  |
| 22 | Illegible Dogtags (274384) | 11.8 |  |  |  | 11.8 | 11.1 | 11.8 | top, guide |  |
| 23 | Seed of Unreason (278271) | 11.6 |  |  |  | 11.6 | 10.4 | 11.6 | top |  |
| 24 | Jeweled Amulet of Cainwyn (1443) | 11.2 |  |  |  | 11.2 | 9.7 | 11.2 | top |  |
| 26 | Courier's Clasp (279833) | 10.2 |  |  |  | 10.2 | 9.2 | 10.2 | top |  |
| 27 | Frost's Whisper Pendant (281281) | 9.8 |  |  |  | 9.8 | 9.4 | 9.8 | top |  |
| 29 | Anastari Heirloom (18728) | 9.7 |  |  |  | 9.7 | 9.3 | 9.7 | guide |  |
| 66 | Lei of Lilies (1315) | 1.8 |  |  |  | 1.8 | 1.8 | 1.8 | unvalued: unmodelled use |  |
| 67 | Lady Alizabeth's Pendant (13002) | 1.8 |  |  |  | 1.8 | 1.8 | 1.8 | guide |  |

## shoulder (36 of 351 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 30.4 |  |  |  | 30.4 | 43.3 | 30.4 | top |  |
| 2 | Demonheart Spaulders (280882) | 26.2 |  |  | 4.4 | 30.5 | 38.0 | 30.5 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 3 | Rugged Mantle of the Timbermaw (227808) | 35.4 |  |  |  | 35.4 | 32.9 | 35.4 | top |  |
| 4 | Demonheart Spaulders (273942) | 22.8 |  |  | 4.4 | 27.2 | 34.1 | 27.2 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Dreamless Sky Epaulets (278441) | 22.6 |  |  |  | 22.6 | 33.9 | 22.6 | top, guide |  |
| 6 | Mantle of the Timbermaw (19050) | 26.7 |  |  |  | 26.7 | 24.6 | 26.7 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 24.6 |  |  |  | 24.6 | 21.9 | 24.6 | top |  |
| 8 | Argent Shoulders (19059) | 21.3 |  |  |  | 21.3 | 20.5 | 21.3 | top, guide |  |
| 9 | Burial Shawl (18681) | 20.9 |  |  |  | 20.9 | 19.1 | 20.9 | top, guide |  |
| 10 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top |  |
| 11 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top, guide |  |
| 12 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top |  |
| 13 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top |  |
| 14 | Shroud of the Nathrezim (18720) | 20.3 |  |  |  | 20.3 | 18.4 | 20.3 | top, guide |  |
| 15 | Deathmist Mantle (226912) | 16.5 |  |  | 3.5 | 20.0 | 18.4 | 20.0 | top, guide |  |
| 16 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 17 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 18 | Defiler's Epaulets (20176) | 15.6 |  |  | 3.1 | 18.7 | 16.9 | 18.7 | top, guide |  |
| 19 | Felcloth Shoulders (14112) | 18.4 |  |  |  | 18.4 | 17.6 | 18.4 | top, guide |  |
| 20 | Dreadmist Mantle (16701) | 13.2 |  |  | 4.9 | 18.2 | 16.8 | 18.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 17.8 |  |  |  | 17.8 | 17.1 | 17.8 | top |  |
| 23 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 17.8 |  |  |  | 17.8 | 17.1 | 17.8 | top |  |
| 24 | Magister's Mantle (16689) | 12.8 |  |  | 4.9 | 17.7 | 15.9 | 17.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Darkspear Shoulderpads (272103) | 17.5 |  |  |  | 17.5 | 15.2 | 17.5 | guide |  |
| 26 | Thuzadin Mantle (22412) | 17.4 |  |  |  | 17.4 | 15.6 | 17.4 | guide |  |
| 28 | Necropile Mantle (14633) | 11.5 |  |  | 4.7 | 16.2 | 15.1 | 16.2 | guide |  |
| 29 | Sunderseer Mantle (13185) | 15.9 |  |  |  | 15.9 | 14.3 | 15.9 | guide |  |
| 30 | Kentic Amice (11624) | 15.8 |  |  |  | 15.8 | 14.5 | 15.8 | guide |  |
| 33 | Rotgrip Mantle (17732) | 15.7 |  |  |  | 15.7 | 14.1 | 15.7 | guide |  |
| 35 | Devout Mantle (16695) | 10.3 |  |  | 4.9 | 15.2 | 13.6 | 15.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Deadwalker Mantle (14538) | 14.8 |  |  |  | 14.8 | 13.5 | 14.8 | guide |  |
| 38 | Soulstealer Mantle (13374) | 6.2 |  |  |  | 6.2 | 14.3 | 6.2 | guide |  |
| 39 | Runecloth Shoulders (13867) | 14.1 |  |  |  | 14.1 | 12.6 | 14.1 | guide |  |
| 40 | Ghostweave Mantle (254127) | 13.7 |  |  |  | 13.7 | 13.2 | 13.7 | guide |  |
| 46 | Ironweave Mantle (22305) | 10.5 |  |  |  | 10.5 | 9.4 | 10.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 59 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 946 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 18.4 |  |  |  | 18.4 | 27.6 | 18.4 | top, current | yes |
| 2 | Decayer's Drape (278270) | 18.6 |  |  |  | 18.6 | 27.2 | 18.6 | top |  |
| 3 | Arcanoweave Cloak (272411) | 15.4 |  |  |  | 15.4 | 23.8 | 15.4 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 22.4 |  |  |  | 22.4 | 20.7 | 22.4 | top |  |
| 5 | Cloak of Wild Majesty (280205) | 20.5 |  |  |  | 20.5 | 17.7 | 20.5 | top |  |
| 6 | Fel Cape (279269) | 19.4 |  |  |  | 19.4 | 18.4 | 19.4 | top, guide |  |
| 7 | Eskhandar's Pelt (18204) | 9.1 |  |  |  | 9.1 | 18.1 | 9.1 | top |  |
| 8 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 15.4 |  |  |  | 15.4 | 14.6 | 15.4 | top, guide |  |
| 9 | Master's Cloak of Magic (10249, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top, guide |  |
| 10 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 11 | Masterwork Cape of Magic (10267, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 12 | Supreme Cape of Magic (15437, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 13 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 14 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 15 | Hide of the Wild (18510) | 14.3 |  |  |  | 14.3 | 13.1 | 14.3 | top, guide |  |
| 16 | Amplifying Cloak (18350) | 13.9 |  |  |  | 13.9 | 13.4 | 13.9 | top, guide |  |
| 17 | Spritecaster Cape (11623) | 13.9 |  |  |  | 13.9 | 13.0 | 13.9 | top, guide |  |
| 18 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 19 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 20 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 23 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 26 | Shroud of the Exile (15421) | 13.5 |  |  |  | 13.5 | 12.4 | 13.5 | guide |  |
| 38 | Deep Woodlands Cloak (19121) | 12.4 |  |  |  | 12.4 | 11.3 | 12.4 | guide |  |
| 45 | Frostwolf Advisor's Cloak (19085) | 11.5 |  |  |  | 11.5 | 11.0 | 11.5 | guide |  |
| 47 | Cloak of the Cosmos (18389) | 9.7 |  |  |  | 9.7 | 8.5 | 9.7 | guide |  |
| 48 | Runecloth Cloak (13860) | 9.6 |  |  |  | 9.6 | 8.8 | 9.6 | guide |  |
| 49 | Cloak of Flames (3475) | 0.0 |  |  |  | 0.0 | 9.6 | 0.0 | guide |  |
| 86 | Mageflame Cloak (13007) | 2.8 |  |  |  | 2.8 | 2.7 | 2.8 | guide |  |

## chest (34 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 28.0 |  |  |  | 28.0 | 45.2 | 28.0 | top |  |
| 2 | Demonheart Robes (280883) | 20.9 |  |  | 4.4 | 25.3 | 42.6 | 25.3 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 3 | Robe of the Void (14153) | 40.2 |  |  |  | 40.2 | 38.0 | 40.2 | top, guide: unmodelled use |  |
| 4 | Vest of Unshackled Beasts (278541) | 36.5 |  |  |  | 36.5 | 33.6 | 36.5 | top |  |
| 5 | Robes of Dark Summons (280057) | 17.2 |  |  |  | 17.2 | 33.7 | 17.2 | top, guide |  |
| 6 | Darlissa's Embrace (278964) | 31.1 |  |  |  | 31.1 | 29.7 | 31.1 | top |  |
| 7 | Robe of Winter Night (14136) | 30.8 |  |  |  | 30.8 | 28.8 | 30.8 | top, guide |  |
| 8 | Alanna's Embrace (13314) | 29.9 |  |  |  | 29.9 | 27.5 | 29.9 | top, guide |  |
| 9 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 28.1 |  |  |  | 28.1 | 26.9 | 28.1 | top |  |
| 10 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 28.1 |  |  |  | 28.1 | 26.9 | 28.1 | top |  |
| 11 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 28.1 |  |  |  | 28.1 | 26.9 | 28.1 | top, guide |  |
| 12 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 28.1 |  |  |  | 28.1 | 26.9 | 28.1 | top |  |
| 13 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 28.1 |  |  |  | 28.1 | 26.9 | 28.1 | top |  |
| 14 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 28.1 |  |  |  | 28.1 | 26.9 | 28.1 | top |  |
| 15 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 16 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 17 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 18 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 19 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 20 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 21 | Robe of Everlasting Night (18385) | 26.4 |  |  |  | 26.4 | 24.6 | 26.4 | top, guide |  |
| 26 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 25.4 |  |  |  | 25.4 | 24.3 | 25.4 | top |  |
| 30 | Felcloth Robe (14106) | 24.7 |  |  |  | 24.7 | 23.6 | 24.7 | guide |  |
| 35 | Deathmist Robe (226906) | 21.2 |  |  | 3.5 | 24.7 | 22.6 | 24.7 | set partner |  |
| 36 | The Postmaster's Tunic (13388) | 21.6 |  |  | 2.6 | 24.2 | 22.2 | 24.2 | guide |  |
| 37 | Magister's Robes (16688) | 18.7 |  |  | 4.9 | 23.6 | 21.3 | 23.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Necropile Robe (14626) | 17.1 |  |  | 4.7 | 21.7 | 20.4 | 21.7 | guide |  |
| 43 | Robes of the Royal Crown (11924) | 21.5 |  |  |  | 21.5 | 19.9 | 21.5 | guide |  |
| 51 | Devout Robe (16690) | 14.3 |  |  | 4.9 | 19.2 | 17.3 | 19.2 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Luxurious Smoking Jacket (276394) | 19.0 |  |  |  | 19.0 | 17.2 | 19.0 | guide |  |
| 59 | Dreadmist Robe (16700) | 10.4 |  |  | 4.9 | 15.3 | 13.7 | 15.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Robes of Fiery Devastation (279266) | 10.2 |  |  |  | 10.2 | 8.5 | 10.2 | guide |  |
| 76 | Ironweave Robe (22301) | 7.5 |  |  |  | 7.5 | 6.3 | 7.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 13.7 |  |  |  | 13.7 | 22.7 | 13.7 | top |  |
| 2 | Dryad's Wrist Bindings (19595) | 21.1 |  |  |  | 21.1 | 19.8 | 21.1 | top, current | yes |
| 3 | Dryad's Wrist Bindings (19596) | 18.8 |  |  |  | 18.8 | 17.7 | 18.8 | top |  |
| 4 | Bracers of the Unmade King (280208) | 17.0 |  |  |  | 17.0 | 15.6 | 17.0 | top |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top, guide |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 8 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 9 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 10 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top, guide |  |
| 11 | Black Court Bindings (279047) | 4.4 |  |  |  | 4.4 | 13.8 | 4.4 | top, guide |  |
| 12 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 13 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 14 | Deathmist Bracers (226907) | 10.2 |  |  | 3.5 | 13.7 | 12.6 | 13.7 | top, guide |  |
| 15 | Sublime Wristguards (18497) | 13.4 |  |  |  | 13.4 | 12.3 | 13.4 | top, guide |  |
| 16 | Necropile Cuffs (14629) | 8.5 |  |  | 4.7 | 13.1 | 12.2 | 13.1 | top, guide |  |
| 17 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | top |  |
| 18 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | top |  |
| 19 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | top |  |
| 20 | Shackles of Lost Sisters (278505) | 13.0 |  |  |  | 13.0 | 12.5 | 13.0 | top |  |
| 21 | Dreadmist Bracers (16703) | 7.8 |  |  | 4.9 | 12.7 | 11.8 | 12.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Runecloth Cuffs (254123) | 11.8 |  |  |  | 11.8 | 10.8 | 11.8 | guide |  |
| 25 | Devout Bracers (16697) | 6.7 |  |  | 4.9 | 11.6 | 10.9 | 11.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Netherpearl Cuffs (254067) | 11.5 |  |  |  | 11.5 | 10.6 | 11.5 | guide |  |
| 27 | Magister's Bindings (16683) | 6.6 |  |  | 4.9 | 11.5 | 10.5 | 11.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Cultist's Cuffs (284104) | 10.8 |  |  |  | 10.8 | 10.4 | 10.8 | guide |  |
| 30 | Manacle Cuffs (11962) | 10.0 |  |  |  | 10.0 | 8.7 | 10.0 | guide |  |
| 34 | Funeral Cuffs (12626) | 8.9 |  |  |  | 8.9 | 7.7 | 8.9 | guide |  |
| 35 | Nethergeld Cuffs (254061) | 8.3 |  |  |  | 8.3 | 7.6 | 8.3 | guide |  |
| 36 | Earthenweave Cuffs (254131) | 7.7 |  |  |  | 7.7 | 7.5 | 7.7 | guide |  |
| 37 | Aristocratic Cuffs (12546) | 7.5 |  |  |  | 7.5 | 6.3 | 7.5 | guide |  |
| 38 | Wyrmthalak's Shackles (13958) | 7.5 |  |  |  | 7.5 | 7.3 | 7.5 | guide |  |
| 41 | Ironweave Bracers (22313) | 2.3 |  |  |  | 2.3 | 6.5 | 2.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 42 | Magiskull Cuffs (13107) | 4.8 |  |  |  | 4.8 | 3.6 | 4.8 | guide |  |
| 43 | Netherflame Cuffs (254065) | 4.3 |  |  |  | 4.3 | 3.8 | 4.3 | guide |  |

## hands (28 of 372 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 38.6 |  |  |  | 38.6 | 35.8 | 38.6 | top |  |
| 2 | Mirewoven Mitts (278413) | 22.6 |  |  |  | 22.6 | 32.5 | 22.6 | top |  |
| 3 | Demonheart Gloves (280888) | 26.7 |  |  | 4.4 | 31.1 | 28.9 | 31.1 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 4 | Demonheart Gloves (273941) | 23.4 |  |  | 4.4 | 27.8 | 25.9 | 27.8 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Deathmist Wraps (226911) | 14.3 |  |  | 3.5 | 17.8 | 26.0 | 17.8 | top, guide |  |
| 6 | Sandworm Skin Gloves (20716) | 23.5 |  |  |  | 23.5 | 22.3 | 23.5 | top |  |
| 7 | Felcloth Gloves (18407) | 22.6 |  |  |  | 22.6 | 21.6 | 22.6 | top, guide |  |
| 8 | Hands of Power (13253) | 22.3 |  |  |  | 22.3 | 20.9 | 22.3 | top, guide |  |
| 9 | Gloves of Flourishing Grace (278407) | 21.2 |  |  |  | 21.2 | 19.4 | 21.2 | top |  |
| 10 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top, guide |  |
| 11 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top |  |
| 12 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 13 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 14 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top |  |
| 15 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top |  |
| 16 | Compound Gloves (287018) | 9.0 |  |  |  | 9.0 | 18.2 | 9.0 | top |  |
| 17 | Dreadmist Wraps (16705) | 4.2 |  |  | 4.9 | 9.1 | 18.0 | 9.1 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Earth Warder's Gloves (21318) | 18.0 |  |  |  | 18.0 | 17.3 | 18.0 | top, guide |  |
| 19 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 17.8 |  |  |  | 17.8 | 17.1 | 17.8 | top |  |
| 20 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 17.8 |  |  |  | 17.8 | 17.1 | 17.8 | top |  |
| 21 | Mana Shaping Handwraps (22256) | 17.0 |  |  |  | 17.0 | 15.7 | 17.0 | top, guide |  |
| 22 | Black Gloves (254101) | 16.8 |  |  |  | 16.8 | 15.5 | 16.8 | top, guide |  |
| 24 | Magister's Gloves (16684) | 11.3 |  |  | 4.9 | 16.2 | 15.1 | 16.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Raider Handwraps (272097) | 14.2 |  |  |  | 14.2 | 12.1 | 14.2 | guide |  |
| 32 | Gloves of Shadowy Mist (18306) | 14.0 |  |  |  | 14.0 | 13.3 | 14.0 | guide |  |
| 34 | Devout Gloves (16692) | 8.9 |  |  | 4.9 | 13.8 | 13.0 | 13.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Inferno Gloves (18408) | 6.9 |  |  |  | 6.9 | 6.2 | 6.9 | guide |  |
| 54 | Ironweave Gloves (22304) | 6.4 |  |  |  | 6.4 | 5.4 | 6.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (31 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 26.7 |  |  |  | 26.7 | 33.9 | 26.7 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 30.0 |  |  |  | 30.0 | 27.6 | 30.0 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 22.3 |  |  | 3.1 | 25.3 | 23.9 | 25.3 | top, guide |  |
| 4 | Webwoven Sash (278659) | 15.2 |  |  |  | 15.2 | 23.2 | 15.2 | top, guide |  |
| 5 | Belt of Restorative Gales (278272) | 22.4 |  |  |  | 22.4 | 20.7 | 22.4 | top |  |
| 6 | Magician's Cord (272393) | 22.3 |  |  |  | 22.3 | 20.1 | 22.3 | top, guide |  |
| 7 | Cincture of Possession (278428) | 22.3 |  |  |  | 22.3 | 20.3 | 22.3 | top |  |
| 8 | Ban'thok Sash (11662) | 12.7 |  |  |  | 12.7 | 21.1 | 12.7 | top, guide |  |
| 9 | Deathmist Belt (226905) | 16.6 |  |  | 3.5 | 20.1 | 18.7 | 20.1 | top, guide |  |
| 10 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top, guide |  |
| 11 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 12 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 13 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top |  |
| 14 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top |  |
| 15 | Dreadmist Belt (16702) | 13.5 |  |  | 4.9 | 18.4 | 17.1 | 18.4 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Defiler's Cloth Girdle (20165) | 17.9 |  |  |  | 17.9 | 16.7 | 17.9 | top |  |
| 17 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 17.8 |  |  |  | 17.8 | 17.1 | 17.8 | top |  |
| 18 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 17.8 |  |  |  | 17.8 | 17.1 | 17.8 | top |  |
| 19 | Magister's Belt (16685) | 12.8 |  |  | 4.9 | 17.7 | 15.9 | 17.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Frostwolf Cloth Belt (19090) | 17.6 |  |  |  | 17.6 | 16.3 | 17.6 | top, guide |  |
| 21 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 16.5 |  |  |  | 16.5 | 15.7 | 16.5 | top |  |
| 22 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 16.5 |  |  |  | 16.5 | 15.7 | 16.5 | top |  |
| 26 | Black Waistcord (254087) | 15.6 |  |  |  | 15.6 | 14.4 | 15.6 | guide |  |
| 27 | Dustfeather Sash (12589) | 15.4 |  |  |  | 15.4 | 13.8 | 15.4 | guide |  |
| 28 | Devout Belt (16696) | 10.0 |  |  | 4.9 | 14.9 | 13.4 | 14.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Thuzadin Sash (18740) | 14.5 |  |  |  | 14.5 | 13.3 | 14.5 | guide |  |
| 30 | Satyrmane Sash (17755) | 14.3 |  |  |  | 14.3 | 13.1 | 14.3 | guide |  |
| 33 | Wisdom of the Timbermaw (19047) | 14.0 |  |  |  | 14.0 | 12.7 | 14.0 | guide |  |
| 34 | Valconian Sash (12083) | 13.9 |  |  |  | 13.9 | 13.3 | 13.9 | guide |  |
| 36 | Oddly Magical Belt (18475) | 13.1 |  |  |  | 13.1 | 12.6 | 13.1 | guide |  |
| 48 | Ironweave Belt (22306) | 6.4 |  |  |  | 6.4 | 5.4 | 6.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (31 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 42.1 |  |  |  | 42.1 | 48.8 | 42.1 | top, current | yes |
| 2 | Dreadspun Legwraps (278934) | 29.1 |  |  |  | 29.1 | 41.5 | 29.1 | top |  |
| 3 | Wildweave Pants (278389) | 28.0 |  |  |  | 28.0 | 41.0 | 28.0 | top, guide |  |
| 4 | Demonheart Leggings (280886) | 25.4 |  |  | 4.4 | 29.7 | 40.0 | 29.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Moonscribe Trousers (278520) | 30.3 |  |  |  | 30.3 | 36.8 | 30.3 | top |  |
| 6 | Demonheart Leggings (273940) | 22.9 |  |  | 4.4 | 27.3 | 35.8 | 27.3 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 7 | Outrider's Silk Leggings (22747) | 29.5 |  |  |  | 29.5 | 27.2 | 29.5 | top, guide |  |
| 8 | Deathmist Leggings (226910) | 17.4 |  |  | 3.5 | 20.8 | 28.6 | 20.8 | top, guide |  |
| 9 | Skyshroud Leggings (13170) | 28.0 |  |  |  | 28.0 | 26.1 | 28.0 | top, guide |  |
| 10 | Leggings of Torment (22342) | 27.8 |  |  |  | 27.8 | 25.7 | 27.8 | top, guide |  |
| 11 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top, guide |  |
| 12 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 13 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 27.4 |  |  |  | 27.4 | 26.2 | 27.4 | top |  |
| 14 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 26.8 |  |  |  | 26.8 | 25.6 | 26.8 | top |  |
| 15 | Legwraps of Gathering Flame (278970) | 26.2 |  |  |  | 26.2 | 23.9 | 26.2 | top |  |
| 16 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 25.4 |  |  |  | 25.4 | 24.3 | 25.4 | top |  |
| 17 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 25.4 |  |  |  | 25.4 | 24.3 | 25.4 | top |  |
| 18 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 24.7 |  |  |  | 24.7 | 23.6 | 24.7 | top |  |
| 19 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 24.7 |  |  |  | 24.7 | 23.6 | 24.7 | top |  |
| 20 | Magister's Leggings (16687) | 12.4 |  |  | 4.9 | 17.3 | 24.7 | 17.3 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Lucid Slumber Leggings (278448) | 24.5 |  |  |  | 24.5 | 22.6 | 24.5 | top |  |
| 22 | Ghostweave Pants (14144) | 23.6 |  |  |  | 23.6 | 22.8 | 23.6 | top, guide |  |
| 27 | Spiritshroud Leggings (12965) | 22.0 |  |  |  | 22.0 | 20.2 | 22.0 | guide |  |
| 28 | Spellshock Leggings (9484) | 21.7 |  |  |  | 21.7 | 20.2 | 21.7 | guide |  |
| 30 | Felcloth Pants (14107) | 21.2 |  |  |  | 21.2 | 19.6 | 21.2 | guide |  |
| 31 | Dreadmist Leggings (16699) | 16.2 |  |  | 4.9 | 21.2 | 19.8 | 21.2 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | The Postmaster's Trousers (13389) | 18.0 |  |  | 2.6 | 20.7 | 18.9 | 20.7 | guide |  |
| 36 | Threadbare Trousers (18346) | 18.8 |  |  |  | 18.8 | 18.1 | 18.8 | guide |  |
| 37 | Devout Skirt (16694) | 13.5 |  |  | 4.9 | 18.4 | 17.1 | 18.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Necropile Leggings (14632) | 13.0 |  |  | 4.7 | 17.7 | 16.2 | 17.7 | guide |  |
| 50 | Ironweave Pants (22303) | 4.2 |  |  |  | 4.2 | 12.8 | 4.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 30.1 |  |  |  | 30.1 | 40.1 | 30.1 | top, current | yes |
| 2 | Demonheart Boots (280889) | 20.4 |  |  | 4.4 | 24.7 | 22.9 | 24.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Footpads of Final Judgment (278976) | 22.6 |  |  |  | 22.6 | 20.6 | 22.6 | top |  |
| 4 | Demonheart Boots (273943) | 18.2 |  |  | 4.4 | 22.5 | 20.9 | 22.5 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Footwraps of Serenity (278455) | 22.5 |  |  |  | 22.5 | 20.8 | 22.5 | top |  |
| 6 | Footwraps of the Fallen Watch (278254) | 20.9 |  |  |  | 20.9 | 19.3 | 20.9 | top |  |
| 7 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top |  |
| 8 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top, guide |  |
| 9 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 20.6 |  |  |  | 20.6 | 19.7 | 20.6 | top |  |
| 10 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 11 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 12 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 19.9 |  |  |  | 19.9 | 19.0 | 19.9 | top |  |
| 13 | Omnicast Boots (11822) | 19.8 |  |  |  | 19.8 | 18.3 | 19.8 | top, guide |  |
| 14 | Dragonrider Boots (18102) | 19.3 |  |  |  | 19.3 | 17.6 | 19.3 | top, guide |  |
| 15 | Necropile Boots (14631) | 14.5 |  |  | 4.7 | 19.2 | 18.1 | 19.2 | top, guide |  |
| 16 | Sayaadstep Sandals (278556) | 19.0 |  |  |  | 19.0 | 16.9 | 19.0 | top |  |
| 17 | Venomspew Footpads (275606) | 19.0 |  |  |  | 19.0 | 18.2 | 19.0 | top, guide |  |
| 18 | Deathmist Sandals (226908) | 15.0 |  |  | 3.5 | 18.4 | 17.1 | 18.4 | top, guide |  |
| 19 | Magister's Boots (16682) | 13.0 |  |  | 4.9 | 17.9 | 16.6 | 17.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 17.8 |  |  |  | 17.8 | 17.1 | 17.8 | top |  |
| 21 | Kayser's Boots of Precision (22231) | 8.4 |  |  |  | 8.4 | 16.5 | 8.4 | guide |  |
| 24 | Black Sandals (254113) | 16.3 |  |  |  | 16.3 | 15.0 | 16.3 | guide |  |
| 28 | Dreadmist Sandals (16704) | 10.5 |  |  | 4.9 | 15.4 | 14.7 | 15.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Defiler's Cloth Boots (20159) | 12.1 |  |  | 3.1 | 15.2 | 14.2 | 15.2 | guide |  |
| 31 | The Postmaster's Treads (13391) | 12.3 |  |  | 2.6 | 14.9 | 13.6 | 14.9 | guide |  |
| 32 | Maleki's Footwraps (18735) | 14.8 |  |  |  | 14.8 | 13.5 | 14.8 | guide |  |
| 33 | Ghostweave Boots (254129) | 14.6 |  |  |  | 14.6 | 14.1 | 14.6 | guide |  |
| 36 | Devout Sandals (16691) | 8.1 |  |  | 4.9 | 13.0 | 12.2 | 13.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Ogreseer Tower Boots (13282) | 12.6 |  |  |  | 12.6 | 11.4 | 12.6 | guide |  |
| 40 | Ironweave Boots (22311) | 3.1 |  |  |  | 3.1 | 11.9 | 3.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 52 | Stormcloth Boots (10039) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | guide: set not in the sim |  |
| 55 | Fiery Sandals (254111) | 5.2 |  |  |  | 5.2 | 4.5 | 5.2 | guide |  |
| 58 | Fire Striders (13369) | 4.4 |  |  |  | 4.4 | 4.3 | 4.4 | guide |  |

## finger (33 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 18.9 |  |  |  | 18.9 | 29.0 | 18.9 | top | yes |
| 2 | Band of the Bound Wyrm (278395) | 12.3 |  |  |  | 12.3 | 24.2 | 12.3 | top, current |  |
| 3 | Warden's Signet of Brilliance (275982) | 23.0 |  |  |  | 23.0 | 21.9 | 23.0 | top, guide | yes |
| 4 | Watcher's Signet of Brilliance (275977) | 21.4 |  |  |  | 21.4 | 20.3 | 21.4 | top, guide |  |
| 5 | Rune Band of Wizardry (22339) | 10.6 |  |  |  | 10.6 | 19.8 | 10.6 | top, guide |  |
| 6 | Channeler's Ring (272406) | 11.3 |  |  |  | 11.3 | 19.6 | 11.3 | top, guide |  |
| 7 | Eye of Orgrimmar (12545) | 18.9 |  |  |  | 18.9 | 17.7 | 18.9 | top, current |  |
| 8 | Ring of Violet Diamonds (278921) | 18.4 |  |  |  | 18.4 | 17.1 | 18.4 | top |  |
| 9 | Don Mauricio's Band of Domination (22433) | 18.1 |  |  |  | 18.1 | 17.2 | 18.1 | top, guide |  |
| 10 | Don Julio's Band (19325) | 9.1 |  |  |  | 9.1 | 18.1 | 9.1 | top, guide |  |
| 11 | Dragonslayer's Signet (18403) | 17.9 |  |  |  | 17.9 | 16.4 | 17.9 | top |  |
| 12 | Maiden's Circle (13001) | 17.4 |  |  |  | 17.4 | 16.3 | 17.4 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 17.3 |  |  |  | 17.3 | 16.4 | 17.3 | top, guide |  |
| 14 | Jereman's Bauble (275738) | 16.2 |  |  |  | 16.2 | 15.0 | 16.2 | top, guide |  |
| 15 | Ring of Last Light (278311) | 9.1 |  |  |  | 9.1 | 16.2 | 9.1 | top |  |
| 16 | Band of the Damned (276073) | 16.1 |  |  |  | 16.1 | 14.8 | 16.1 | top, guide |  |
| 17 | Initiate's Signet of Brilliance (275969) | 15.6 |  |  |  | 15.6 | 14.8 | 15.6 | top, guide |  |
| 18 | The Postmaster's Seal (13392) | 12.9 |  |  | 2.6 | 15.5 | 14.9 | 15.5 | top, guide |  |
| 19 | Astraea's Promise (278498) | 15.4 |  |  |  | 15.4 | 14.2 | 15.4 | top |  |
| 20 | Band of Fallen Ambition (280212) | 0.0 |  |  |  | 0.0 | 15.3 | 0.0 | top |  |
| 21 | Don Rodrigo's Band (21563) | 14.5 |  |  |  | 14.5 | 13.6 | 14.5 | top, guide |  |
| 22 | Gloomrunner's Ring (278426) | 0.0 |  |  |  | 0.0 | 14.3 | 0.0 | top, guide |  |
| 23 | Nighthunt Signet (278547) | 13.7 |  |  |  | 13.7 | 12.7 | 13.7 | top |  |
| 24 | Ring of Feral Hunger (279512) | 13.5 |  |  |  | 13.5 | 12.3 | 13.5 | top |  |
| 25 | Darkened Apotheosis Signet (280213) | 13.2 |  |  |  | 13.2 | 12.1 | 13.2 | top |  |
| 26 | Votive Ring (278519) | 13.1 |  |  |  | 13.1 | 12.1 | 13.1 | top |  |
| 27 | Blood of the Martyr (17045) | 12.7 |  |  |  | 12.7 | 11.6 | 12.7 | top, guide |  |
| 29 | Ring of Demonic Guile (18314) | 3.8 |  |  |  | 3.8 | 12.5 | 3.8 | guide |  |
| 30 | Advisor's Ring (19518) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | guide |  |
| 42 | Runed Ring of Intellect (862, suffix 214) | 9.7 |  |  |  | 9.7 | 8.5 | 9.7 | guide |  |
| 51 | Blessed Band of Light (272407) | 9.1 |  |  |  | 9.1 | 8.8 | 9.1 | guide |  |
| 82 | Flaming Band of Intellect (12926, suffix 176) | 6.0 |  |  |  | 6.0 | 5.2 | 6.0 | guide |  |
| 122 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 9.1 | 9.3 |  |  | 18.4 | 17.8 | 18.4 | top |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 17.8 |  |  | 17.8 | 17.8 | 17.8 | top, current | yes |
| 3 | Weakness Analyzer (272438) | 14.7 | 3.0 |  |  | 17.7 | 17.1 | 17.7 | top, current | yes |
| 4 | Royal Seal of Eldre'Thalas (18467) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top, guide |  |
| 5 | Infernal Lasso (219345) | 6.6 | 7.7 |  |  | 14.2 | 13.9 | 14.2 | top |  |
| 6 | Briarwood Reed (12930) | 12.3 |  |  |  | 12.3 | 11.8 | 12.3 | top, guide |  |
| 7 | Prism of Duality (278304) | 0.0 | 0.7 |  |  | 0.7 | 12.1 | 0.7 | top, guide |  |
| 8 | Second Wind (11819) | 4.1 | 7.6 |  |  | 11.7 | 11.5 | 11.7 | top, guide |  |
| 9 | Inverted Stopwatch (278975) | 11.6 |  |  |  | 11.6 | 8.9 | 11.6 | top |  |
| 10 | Jewel of the Guard Captain (270225) | 11.1 |  |  |  | 11.1 | 10.5 | 11.1 | top |  |
| 11 | Eye of the Beast (13968) | 9.1 | 1.7 |  |  | 10.7 | 10.2 | 10.7 | top, guide |  |
| 12 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 9.6 | 0.0 | top, guide |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 9.1 |  |  | 9.1 | 9.1 | 9.1 | top, guide |  |
| 14 | Zarla's Snack Pouch (276744) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top |  |
| 15 | Draconic Infused Emblem (22268) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, guide |  |
| 16 | Barov Peasant Caller (14022) | 0.0 | 7.4 |  |  | 7.4 | 7.4 | 7.4 | top |  |
| 17 | Burst of Knowledge (11832) | 2.0 | 5.4 |  |  | 7.3 | 6.9 | 7.3 | top |  |
| 18 | Bolt's Charged Eyeball (280032) | 0.0 | 7.3 |  |  | 7.3 | 7.3 | 7.3 | top |  |
| 19 | Rune of the Guard Captain (19120) | 0.0 |  |  |  | 0.0 | 6.7 | 0.0 | top, guide |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 21 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 22 | Serenity Field (272439) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | top |  |
| 23 | Uther's Strength (11302) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top |  |
| 24 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 4.8 | 0.0 | unvalued: unmodelled use |  |
| 26 | Pimgib's Collar (18354) | 4.1 |  |  |  | 4.1 | 3.6 | 4.1 | guide |  |
| 33 | Ankh of Life (1713) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | unvalued: unmodelled use |  |
| 38 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 110 | Seed of Eternity (278208) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (41 of 615 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Parallax (278671) | 103.7 |  |  |  | 103.7 | 95.0 | 103.7 | top, top two-hand |  |
| 2 | Soulrip Staff (278229) | 103.8 | -1.1 |  |  | 102.7 | 96.9 | 102.7 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 94.5 |  |  |  | 94.5 | 89.3 | 94.5 | top, top two-hand, guide |  |
| 4 | Eventide Blade (278221) | 89.4 |  |  |  | 89.4 | 85.5 | 89.4 | top, top one-hand, guide | yes |
| 5 | Astralthorn Dagger (278454) | 83.6 |  |  |  | 83.6 | 80.0 | 83.6 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 75.7 |  |  |  | 75.7 | 81.7 | 75.7 | top, top one-hand, current |  |
| 7 | Mindfang (20214) | 81.2 |  |  |  | 81.2 | 77.6 | 81.2 | top, top one-hand, guide |  |
| 8 | Headmaster's Charge (13937) | 76.1 | 3.4 |  |  | 79.5 | 76.4 | 79.5 | top, top two-hand, guide |  |
| 9 | Rod of the Ogre Magi (18534) | 75.0 |  |  |  | 75.0 | 70.6 | 75.0 | top, top two-hand, guide |  |
| 10 | Stoneflower Staff (18353) | 73.2 |  |  |  | 73.2 | 68.6 | 73.2 | top, top two-hand, guide |  |
| 11 | Gallowsbough (278664) | 72.6 |  |  |  | 72.6 | 67.5 | 72.6 | top, top two-hand |  |
| 12 | Nanaya's Control Spire (280023) | 72.6 |  |  |  | 72.6 | 68.1 | 72.6 | top, top two-hand |  |
| 13 | Staff of Sorrow (280082) | 60.8 |  |  |  | 60.8 | 71.8 | 60.8 | top, top two-hand, guide |  |
| 14 | Lord Valthalak's Staff of Command (22335) | 64.9 |  |  |  | 64.9 | 70.6 | 64.9 | top, top two-hand, guide |  |
| 15 | Whiteout Staff (19101) | 67.7 |  |  |  | 67.7 | 63.5 | 67.7 | top, top two-hand, guide |  |
| 16 | Trindlehaven Staff (13161) | 65.9 |  |  |  | 65.9 | 61.5 | 65.9 | top, top two-hand, guide |  |
| 17 | Witchblade (13964) | 65.6 |  |  |  | 65.6 | 62.3 | 65.6 | top, top one-hand, guide |  |
| 18 | Grove Subjugator's Blade (287034) | 63.6 |  |  |  | 63.6 | 60.7 | 63.6 | top, top one-hand, guide |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 62.7 |  |  |  | 62.7 | 59.5 | 62.7 | top, top one-hand, guide |  |
| 20 | Dancing Sliver (15854) | 62.5 |  |  |  | 62.5 | 59.4 | 62.5 | top |  |
| 21 | Kindling Stave (11750) | 61.6 |  |  |  | 61.6 | 58.2 | 61.6 | top |  |
| 23 | Blade of the New Moon (18372) | 60.4 |  |  |  | 60.4 | 57.7 | 60.4 | top one-hand, guide |  |
| 24 | Mind Carver (18396) | 59.0 |  |  |  | 59.0 | 56.5 | 59.0 | top one-hand, guide |  |
| 25 | Blade of Necromancy (22332) | 59.0 |  |  |  | 59.0 | 56.5 | 59.0 | top one-hand |  |
| 26 | Blade of Eternal Darkness (17780) | 50.8 | 7.6 |  |  | 58.4 | 56.3 | 58.4 | guide |  |
| 27 | Inventor's Focal Sword (17719) | 58.2 |  |  |  | 58.2 | 55.6 | 58.2 | guide |  |
| 28 | Spire of the Stoneshaper (12532) | 57.2 |  |  |  | 57.2 | 53.9 | 57.2 | unvalued: unmodelled use |  |
| 30 | Arbiter's Blade (11784) | 50.6 |  |  |  | 50.6 | 54.9 | 50.6 | guide |  |
| 39 | Holy War Sword of Magic (15221, suffix 990634) | 50.1 |  |  |  | 50.1 | 47.3 | 50.1 | guide |  |
| 41 | Solstice Staff of Magic (15278, suffix 990713) | 49.9 |  |  |  | 49.9 | 46.4 | 49.9 | guide |  |
| 74 | Elemental Mage Staff (944) | 29.4 |  |  |  | 29.4 | 26.7 | 29.4 | guide |  |
| 87 | Ironwood Blade (279259) | 0.0 |  |  |  | 0.0 | 9.6 | 0.0 | guide |  |
| 111 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 113 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 117 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 118 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 121 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 122 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 127 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 154 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 542 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 23.8 |  |  |  | 23.8 | 22.8 | 23.8 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 22.0 |  |  |  | 22.0 | 20.3 | 22.0 | top, unvalued: unmodelled use |  |
| 3 | Tome of Shadow Force (19309) | 21.3 |  |  |  | 21.3 | 20.3 | 21.3 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 19.4 |  |  |  | 19.4 | 18.0 | 19.4 | top, guide |  |
| 5 | Spirit of Aquementas (11904) | 17.2 |  |  |  | 17.2 | 16.5 | 17.2 | top, guide |  |
| 6 | Tome of the Lost (22253) | 16.7 |  |  |  | 16.7 | 15.6 | 16.7 | top, guide |  |
| 7 | Book of the Dead (13353) | 16.4 |  |  |  | 16.4 | 14.9 | 16.4 | top, guide: unmodelled use |  |
| 8 | Scepter of Interminable Focus (22329) | 12.3 |  |  |  | 12.3 | 15.9 | 12.3 | top, guide |  |
| 9 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | top, guide |  |
| 10 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | top |  |
| 11 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | top |  |
| 12 | Elegant Scepter of Magic (15940, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 13 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 14 | Astral Orb of Magic (15987, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 15 | Resplendent Orb of Magic (15988, suffix 990410) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 16 | Drakestone of Shadow Wrath (10796, suffix 1851) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 17 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 18 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 14.4 |  |  |  | 14.4 | 13.8 | 14.4 | top |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top |  |
| 24 | Globe of D'sak (13261) | 12.7 |  |  |  | 12.7 | 11.5 | 12.7 | guide |  |
| 25 | Despair's End (278405) | 12.7 |  |  |  | 12.7 | 11.4 | 12.7 | guide |  |
| 29 | Lei of the Lifegiver (19312) | 11.0 |  |  |  | 11.0 | 10.4 | 11.0 | guide |  |
| 38 | Tome of Sacrifice (18602) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | guide |  |
| 47 | Testament of Hope (13315) | 5.5 |  |  |  | 5.5 | 5.3 | 5.5 | unvalued: unmodelled use |  |
| 49 | Tome of Fiery Arcana (19311) | 4.9 |  |  |  | 4.9 | 4.8 | 4.9 | guide |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 3.3 |  |  |  | 3.3 | 3.0 | 3.3 | guide: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 13.4 |  |  |  | 13.4 | 12.5 | 13.4 | top, current | yes |
| 2 | Sorrow's Reflection (278667) | 11.1 |  |  |  | 11.1 | 10.5 | 11.1 | top |  |
| 3 | Bonecreeper Stylus (13938) | 10.4 |  |  |  | 10.4 | 9.7 | 10.4 | top, guide |  |
| 4 | Skul's Ghastly Touch (13396) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 9.3 |  |  |  | 9.3 | 8.6 | 9.3 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.9 |  |  |  | 6.9 | 6.6 | 6.9 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.9 |  |  |  | 6.9 | 6.6 | 6.9 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top, guide |  |
| 16 | Wand of Pale Light (278305) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top |  |
| 17 | Torch of Light (279246) | 6.2 |  |  |  | 6.2 | 6.0 | 6.2 | top, guide |  |
| 18 | Tidesong Wand (276735) | 5.7 |  |  |  | 5.7 | 5.1 | 5.7 | top, guide |  |
| 19 | Sparklance Wand (280031) | 5.0 |  |  |  | 5.0 | 4.7 | 5.0 | top |  |
| 20 | Satyr's Touch (287036) | 0.0 |  |  |  | 0.0 | 4.8 | 0.0 | top, guide |  |
| 21 | Wand of Eternal Light (22254) | 4.6 |  |  |  | 4.6 | 4.0 | 4.6 | top, guide |  |
| 22 | Noxious Shooter (17745) | 4.1 |  |  |  | 4.1 | 3.9 | 4.1 | guide |  |
| 24 | Pyric Caduceus (11748) | 2.1 |  |  |  | 2.1 | 2.0 | 2.1 | guide |  |

