# Shortlist: destruction

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c7db8cdd47072f8c0439`, in 2m18s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.2% (above 16% spell hit).

Final set: spell hit 16.2% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 8.7637, SpellHaste 7.1981, Hit 4.8391, SpellPenetration 1.1279, SpellPower 0.8245, SpellDamage 0.8245
- below 16% spell hit: Hit 10.7334, Crit 8.7367, SpellHaste 5.5938, SpellPenetration 1.0723, SpellPower 0.7983, SpellDamage 0.7983
- above 16% spell hit: Crit 8.9579, SpellHaste 6.2097, SpellPenetration 1.1412, SpellPower 0.8326, SpellDamage 0.8326, ShadowPower 0.6978

## head (35 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 33.5 |  |  | 6.6 | 40.1 | 45.7 | 35.1 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Crown of the Hollow Queen (278615) | 37.7 |  |  |  | 37.7 | 42.6 | 33.2 | top, current | yes |
| 3 | Tempestwing Circlet (278280) | 39.1 |  |  |  | 39.1 | 38.8 | 39.9 | top |  |
| 4 | Spellweaver's Turban (22267) | 33.3 |  |  |  | 33.3 | 38.9 | 29.1 | top, guide |  |
| 5 | Shawl of the Seventh Vision (279484) | 31.9 |  |  |  | 31.9 | 37.5 | 27.6 | top |  |
| 6 | Deathmist Mask (226909) | 27.0 |  |  | 3.5 | 30.5 | 35.9 | 25.9 | top, guide |  |
| 7 | Hood of Twisted Renewal (278247) | 34.1 |  |  |  | 34.1 | 34.3 | 35.0 | top |  |
| 8 | Nemesis Skullcap (16929) | 31.9 |  |  |  | 31.9 | 31.2 | 32.3 | top |  |
| 9 | Circlet of Preserved Moments (278940) | 31.9 |  |  |  | 31.9 | 31.0 | 32.2 | top |  |
| 10 | Crimson Felt Hat (18727) | 28.8 |  |  |  | 28.8 | 28.4 | 29.3 | top, guide |  |
| 11 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.4 | 28.6 | top |  |
| 12 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 13 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top, guide |  |
| 14 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 15 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 16 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 25.6 |  |  |  | 25.6 | 24.7 | 25.8 | top |  |
| 17 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 25.6 |  |  |  | 25.6 | 24.7 | 25.8 | top |  |
| 18 | Dreadmist Mask (16698) | 19.8 |  |  | 4.9 | 24.7 | 24.8 | 25.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.0 | 25.1 | top |  |
| 20 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.0 | 25.1 | top |  |
| 21 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.0 | 25.1 | top |  |
| 23 | Felcloth Hood (14111) | 23.8 |  |  |  | 23.8 | 23.0 | 24.0 | guide |  |
| 24 | The Postmaster's Band (13390) | 21.0 |  |  | 2.5 | 23.6 | 23.5 | 24.0 | guide |  |
| 25 | Magister's Crown (16686) | 18.3 |  |  | 4.9 | 23.2 | 22.8 | 23.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Brewmancer Nightcap (276877) | 22.5 |  |  |  | 22.5 | 21.8 | 22.7 | guide |  |
| 28 | Spellpower Goggles Xtreme Plus (15999) | 22.3 |  |  |  | 22.3 | 21.6 | 22.5 | guide |  |
| 29 | Cowl of Dark Ambition (280072) | 22.2 |  |  |  | 22.2 | 21.6 | 22.4 | guide |  |
| 30 | Dreamweave Circlet (10041) | 21.6 |  |  |  | 21.6 | 21.5 | 22.0 | guide |  |
| 33 | Devout Crown (16693) | 14.6 |  |  | 4.9 | 19.6 | 19.9 | 20.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 19.4 |  |  |  | 19.4 | 18.9 | 19.6 | guide |  |
| 42 | Crown of Maldazzar (284065) | 16.6 |  |  |  | 16.6 | 16.0 | 16.7 | guide |  |
| 45 | Mooncloth Circlet (14140) | 15.5 |  |  |  | 15.5 | 15.6 | 16.0 | guide |  |
| 50 | Ironweave Cowl (22302) | 13.7 |  |  |  | 13.7 | 13.3 | 13.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 29.4 |  |  |  | 29.4 | 35.2 | 24.3 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 24.5 |  |  |  | 24.5 | 23.9 | 24.9 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 14.7 |  |  |  | 14.7 | 20.3 | 10.0 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 13.6 |  |  |  | 13.6 | 19.5 | 9.0 | top |  |
| 5 | Orb of the Darkmoon (19426) | 18.9 |  |  |  | 18.9 | 18.7 | 19.3 | top, guide |  |
| 6 | Hunter's Trophy (278980) | 7.7 |  |  |  | 7.7 | 17.2 | 0.0 | top |  |
| 7 | Star of Mystaria (12103) | 9.1 |  |  |  | 9.1 | 17.0 | 3.0 | top, guide |  |
| 8 | Dark Advisor's Pendant (18691) | 16.3 |  |  |  | 16.3 | 15.8 | 16.4 | top, guide |  |
| 9 | Whisperchain Amulet (278453) | 15.4 |  |  |  | 15.4 | 15.1 | 15.6 | top |  |
| 10 | Umbrinoth's Heart (278913) | 14.9 |  |  |  | 14.9 | 14.9 | 15.3 | top |  |
| 11 | Skywarden Pendant (278298) | 9.2 |  |  |  | 9.2 | 15.1 | 4.5 | top |  |
| 12 | Lady Maye's Pendant (14558) | 14.9 |  |  |  | 14.9 | 14.5 | 15.1 | top |  |
| 13 | Beads of Ogre Mojo (22149) | 14.4 |  |  |  | 14.4 | 14.0 | 14.5 | top, guide |  |
| 14 | Horn of Ve'han (275736) | 6.3 |  |  |  | 6.3 | 14.0 | 0.0 | top |  |
| 15 | Emberfury Talisman (12929) | 13.7 |  |  |  | 13.7 | 13.5 | 14.0 | top, guide |  |
| 16 | Conqueror's Pendant (270126) | 13.4 |  |  |  | 13.4 | 13.2 | 13.6 | top |  |
| 17 | Locket of Forbidden Love (279498) | 13.1 |  |  |  | 13.1 | 13.1 | 13.4 | top |  |
| 18 | Tempest Talisman (18317) | 12.8 |  |  |  | 12.8 | 13.0 | 13.2 | top, guide |  |
| 19 | Demon Worshipper's Necklace (287035) | 13.1 |  |  |  | 13.1 | 12.7 | 13.2 | top, guide |  |
| 20 | Archlight Talisman (15856) | 13.0 |  |  |  | 13.0 | 12.6 | 13.1 | top, guide |  |
| 21 | Museum Keeper's Chain (281636) | 12.1 |  |  |  | 12.1 | 11.8 | 12.3 | top, guide |  |
| 22 | Illegible Dogtags (274384) | 11.9 |  |  |  | 11.9 | 11.6 | 12.1 | top, guide |  |
| 23 | Jeweled Amulet of Cainwyn (1443) | 11.5 |  |  |  | 11.5 | 11.6 | 11.8 | top |  |
| 24 | Seed of Unreason (278271) | 11.5 |  |  |  | 11.5 | 11.5 | 11.8 | top |  |
| 29 | Courier's Clasp (279833) | 10.4 |  |  |  | 10.4 | 10.4 | 10.6 | top |  |
| 30 | Animated Chain Necklace (18723) | 9.8 |  |  |  | 9.8 | 9.7 | 10.0 | top |  |
| 32 | Anastari Heirloom (18728) | 9.9 |  |  |  | 9.9 | 9.5 | 10.0 | guide |  |
| 66 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 2.1 | 1.8 | unvalued: unmodelled use |  |
| 67 | Lady Alizabeth's Pendant (13002) | 1.5 |  |  |  | 1.5 | 2.1 | 1.8 | guide |  |

## shoulder (34 of 351 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 37.5 |  |  |  | 37.5 | 45.6 | 30.6 | top, current | yes |
| 2 | Demonheart Spaulders (280882) | 31.1 |  |  | 6.6 | 37.7 | 43.1 | 33.2 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Spaulders (273942) | 27.2 |  |  | 6.6 | 33.8 | 38.7 | 29.8 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Dreamless Sky Epaulets (278441) | 29.9 |  |  |  | 29.9 | 37.6 | 23.4 | top, guide |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 35.6 |  |  |  | 35.6 | 34.8 | 36.1 | top |  |
| 6 | Mantle of the Timbermaw (19050) | 26.8 |  |  |  | 26.8 | 26.2 | 27.1 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 25.0 |  |  |  | 25.0 | 24.6 | 25.4 | top |  |
| 8 | Argent Shoulders (19059) | 21.3 |  |  |  | 21.3 | 20.9 | 21.7 | top, guide |  |
| 9 | Burial Shawl (18681) | 21.4 |  |  |  | 21.4 | 20.8 | 21.6 | top, guide |  |
| 10 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top |  |
| 11 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top, guide |  |
| 12 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top |  |
| 13 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top |  |
| 14 | Deathmist Mantle (226912) | 17.1 |  |  | 3.5 | 20.5 | 20.1 | 20.7 | top, guide |  |
| 15 | Shroud of the Nathrezim (18720) | 20.2 |  |  |  | 20.2 | 20.3 | 20.7 | top, guide |  |
| 16 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 17 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 18 | Defiler's Epaulets (20176) | 15.6 |  |  | 3.0 | 18.6 | 18.8 | 18.7 | top, guide |  |
| 19 | Dreadmist Mantle (16701) | 13.7 |  |  | 4.9 | 18.6 | 18.3 | 18.8 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Felcloth Shoulders (14112) | 18.4 |  |  |  | 18.4 | 18.0 | 18.8 | top, guide |  |
| 21 | Magister's Mantle (16689) | 13.3 |  |  | 4.9 | 18.3 | 18.0 | 18.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Darkspear Shoulderpads (272103) | 18.2 |  |  |  | 18.2 | 17.8 | 18.4 | guide |  |
| 26 | Thuzadin Mantle (22412) | 17.9 |  |  |  | 17.9 | 17.4 | 18.1 | guide |  |
| 27 | Soulstealer Mantle (13374) | 11.6 |  |  |  | 11.6 | 17.4 | 6.8 | guide |  |
| 29 | Sunderseer Mantle (13185) | 16.3 |  |  |  | 16.3 | 16.3 | 16.7 | guide |  |
| 30 | Necropile Mantle (14633) | 11.7 |  |  | 4.6 | 16.3 | 16.4 | 16.6 | guide |  |
| 31 | Kentic Amice (11624) | 16.1 |  |  |  | 16.1 | 15.9 | 16.4 | guide |  |
| 32 | Rotgrip Mantle (17732) | 16.2 |  |  |  | 16.2 | 15.8 | 16.4 | guide |  |
| 36 | Devout Mantle (16695) | 10.6 |  |  | 4.9 | 15.6 | 15.7 | 15.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Deadwalker Mantle (14538) | 15.1 |  |  |  | 15.1 | 14.7 | 15.3 | guide |  |
| 39 | Runecloth Shoulders (13867) | 14.5 |  |  |  | 14.5 | 14.1 | 14.6 | guide |  |
| 40 | Ghostweave Mantle (254127) | 13.6 |  |  |  | 13.6 | 13.6 | 13.9 | guide |  |
| 46 | Ironweave Mantle (22305) | 10.8 |  |  |  | 10.8 | 10.5 | 10.9 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 59 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 946 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 24.1 |  |  |  | 24.1 | 30.0 | 18.9 | top, current | yes |
| 2 | Decayer's Drape (278270) | 23.7 |  |  |  | 23.7 | 28.9 | 19.0 | top |  |
| 3 | Arcanoweave Cloak (272411) | 20.5 |  |  |  | 20.5 | 25.9 | 15.8 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 22.6 |  |  |  | 22.6 | 22.1 | 22.9 | top |  |
| 5 | Cloak of Wild Majesty (280205) | 20.2 |  |  |  | 20.2 | 18.5 | 19.5 | top |  |
| 6 | Eskhandar's Pelt (18204) | 13.6 |  |  |  | 13.6 | 19.5 | 9.0 | top |  |
| 7 | Fel Cape (279269) | 19.1 |  |  |  | 19.1 | 18.7 | 19.4 | top, guide |  |
| 8 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 15.0 |  |  |  | 15.0 | 15.0 | 15.0 | top, guide |  |
| 9 | Master's Cloak of Magic (10249, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top, guide |  |
| 10 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 11 | Masterwork Cape of Magic (10267, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 12 | Supreme Cape of Magic (15437, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 13 | Hide of the Wild (18510) | 14.6 |  |  |  | 14.6 | 14.2 | 14.8 | top, guide |  |
| 14 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.0 | 14.7 | top |  |
| 15 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.0 | 14.7 | top |  |
| 16 | Spritecaster Cape (11623) | 14.0 |  |  |  | 14.0 | 13.8 | 14.2 | top, guide |  |
| 17 | Amplifying Cloak (18350) | 13.7 |  |  |  | 13.7 | 13.9 | 14.2 | top, guide |  |
| 18 | Shroud of Vitality (278317) | 13.5 |  |  |  | 13.5 | 13.8 | 14.0 | top |  |
| 19 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 20 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 21 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 22 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 24 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 26 | Omenfur Pelt (278962) | 6.3 |  |  |  | 6.3 | 14.0 | 0.0 | top |  |
| 27 | Shroud of the Exile (15421) | 13.7 |  |  |  | 13.7 | 13.6 | 13.9 | top, guide |  |
| 38 | Deep Woodlands Cloak (19121) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | guide |  |
| 45 | Frostwolf Advisor's Cloak (19085) | 11.5 |  |  |  | 11.5 | 11.2 | 11.7 | guide |  |
| 46 | Cloak of Flames (3475) | 4.8 |  |  |  | 4.8 | 10.7 | 0.0 | guide |  |
| 51 | Cloak of the Cosmos (18389) | 10.1 |  |  |  | 10.1 | 9.8 | 10.2 | guide |  |
| 53 | Runecloth Cloak (13860) | 9.9 |  |  |  | 9.9 | 9.6 | 10.0 | guide |  |
| 85 | Mageflame Cloak (13007) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | guide |  |

## chest (33 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 38.1 |  |  |  | 38.1 | 49.1 | 28.7 | top, current | yes |
| 2 | Demonheart Robes (280883) | 31.1 |  |  | 6.6 | 37.7 | 48.9 | 28.2 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Robe of the Void (14153) | 40.7 |  |  |  | 40.7 | 39.5 | 41.1 | top, guide: unmodelled use |  |
| 4 | Vest of Unshackled Beasts (278541) | 37.4 |  |  |  | 37.4 | 36.3 | 37.8 | top |  |
| 5 | Robes of Dark Summons (280057) | 26.0 |  |  |  | 26.0 | 36.1 | 17.5 | top, guide |  |
| 6 | Darlissa's Embrace (278964) | 31.5 |  |  |  | 31.5 | 30.4 | 31.8 | top |  |
| 7 | Robe of Winter Night (14136) | 31.3 |  |  |  | 31.3 | 30.3 | 31.6 | top, guide |  |
| 8 | Alanna's Embrace (13314) | 30.7 |  |  |  | 30.7 | 29.8 | 31.1 | top, guide |  |
| 9 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.4 | 28.6 | top |  |
| 10 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.4 | 28.6 | top |  |
| 11 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.4 | 28.6 | top, guide |  |
| 12 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.4 | 28.6 | top |  |
| 13 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.4 | 28.6 | top |  |
| 14 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 28.3 |  |  |  | 28.3 | 27.4 | 28.6 | top |  |
| 15 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 16 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 17 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 18 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 19 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 20 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 21 | Robe of Everlasting Night (18385) | 26.7 |  |  |  | 26.7 | 26.2 | 27.1 | top, guide |  |
| 28 | Deathmist Robe (226906) | 21.7 |  |  | 3.5 | 25.2 | 25.2 | 25.7 | set partner |  |
| 31 | Felcloth Robe (14106) | 24.9 |  |  |  | 24.9 | 24.0 | 25.1 | guide |  |
| 36 | The Postmaster's Tunic (13388) | 22.0 |  |  | 2.5 | 24.5 | 24.4 | 25.0 | guide |  |
| 37 | Magister's Robes (16688) | 19.3 |  |  | 4.9 | 24.2 | 24.1 | 24.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Necropile Robe (14626) | 17.2 |  |  | 4.6 | 21.8 | 21.9 | 22.3 | guide |  |
| 43 | Robes of the Royal Crown (11924) | 21.8 |  |  |  | 21.8 | 21.5 | 22.2 | guide |  |
| 50 | Devout Robe (16690) | 14.6 |  |  | 4.9 | 19.6 | 19.9 | 20.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Luxurious Smoking Jacket (276394) | 19.5 |  |  |  | 19.5 | 19.0 | 19.7 | guide |  |
| 58 | Dreadmist Robe (16700) | 10.8 |  |  | 4.9 | 15.8 | 15.9 | 16.1 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Robes of Fiery Devastation (279266) | 10.8 |  |  |  | 10.8 | 10.7 | 11.0 | guide |  |
| 76 | Ironweave Robe (22301) | 8.0 |  |  |  | 8.0 | 7.8 | 8.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 18.4 |  |  |  | 18.4 | 24.4 | 13.9 | top |  |
| 2 | Dryad's Wrist Bindings (19595) | 21.3 |  |  |  | 21.3 | 21.0 | 21.7 | top, current | yes |
| 3 | Dryad's Wrist Bindings (19596) | 18.9 |  |  |  | 18.9 | 18.6 | 19.2 | top |  |
| 4 | Bracers of the Unmade King (280208) | 17.5 |  |  |  | 17.5 | 16.9 | 17.7 | top |  |
| 5 | Black Court Bindings (279047) | 9.3 |  |  |  | 9.3 | 15.1 | 4.4 | top, guide |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top, guide |  |
| 7 | Master's Bracers of Magic (10248, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 9 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.0 | 14.7 | top |  |
| 10 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.0 | 14.7 | top |  |
| 11 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.0 | 14.7 | top, guide |  |
| 12 | Deathmist Bracers (226907) | 10.6 |  |  | 3.5 | 14.1 | 13.8 | 14.2 | top, guide |  |
| 13 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 14 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 15 | Sublime Wristguards (18497) | 13.6 |  |  |  | 13.6 | 13.4 | 13.8 | top, guide |  |
| 16 | Necropile Cuffs (14629) | 8.7 |  |  | 4.6 | 13.3 | 13.3 | 13.5 | top, guide |  |
| 17 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 13.1 |  |  |  | 13.1 | 12.7 | 13.3 | top |  |
| 18 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 13.1 |  |  |  | 13.1 | 12.7 | 13.3 | top |  |
| 19 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 13.1 |  |  |  | 13.1 | 12.7 | 13.3 | top |  |
| 20 | Shackles of Lost Sisters (278505) | 12.8 |  |  |  | 12.8 | 13.0 | 13.2 | top |  |
| 21 | Dreadmist Bracers (16703) | 8.0 |  |  | 4.9 | 12.9 | 13.0 | 13.1 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Runecloth Cuffs (254123) | 12.1 |  |  |  | 12.1 | 11.8 | 12.3 | guide |  |
| 23 | Magister's Bindings (16683) | 6.8 |  |  | 4.9 | 11.8 | 11.9 | 12.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Devout Bracers (16697) | 6.7 |  |  | 4.9 | 11.7 | 11.9 | 12.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Netherpearl Cuffs (254067) | 11.6 |  |  |  | 11.6 | 11.5 | 11.9 | guide |  |
| 29 | Cultist's Cuffs (284104) | 10.7 |  |  |  | 10.7 | 10.7 | 11.0 | guide |  |
| 30 | Manacle Cuffs (11962) | 10.4 |  |  |  | 10.4 | 10.1 | 10.5 | guide |  |
| 33 | Funeral Cuffs (12626) | 9.2 |  |  |  | 9.2 | 9.0 | 9.3 | guide |  |
| 35 | Nethergeld Cuffs (254061) | 8.4 |  |  |  | 8.4 | 8.4 | 8.6 | guide |  |
| 36 | Aristocratic Cuffs (12546) | 7.9 |  |  |  | 7.9 | 7.7 | 8.0 | guide |  |
| 37 | Earthenweave Cuffs (254131) | 7.6 |  |  |  | 7.6 | 7.8 | 7.9 | guide |  |
| 38 | Ironweave Bracers (22313) | 4.9 |  |  |  | 4.9 | 7.8 | 2.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 39 | Wyrmthalak's Shackles (13958) | 7.3 |  |  |  | 7.3 | 7.7 | 7.7 | guide |  |
| 42 | Magiskull Cuffs (13107) | 5.2 |  |  |  | 5.2 | 5.2 | 5.3 | guide |  |
| 43 | Netherflame Cuffs (254065) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | guide |  |

## hands (28 of 372 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 38.7 |  |  |  | 38.7 | 37.9 | 39.2 | top, current | yes |
| 2 | Mirewoven Mitts (278413) | 28.6 |  |  |  | 28.6 | 35.5 | 23.3 | top |  |
| 3 | Demonheart Gloves (280888) | 26.9 |  |  | 6.6 | 33.5 | 33.0 | 33.8 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Demonheart Gloves (273941) | 23.5 |  |  | 6.6 | 30.1 | 29.7 | 30.4 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Deathmist Wraps (226911) | 19.5 |  |  | 3.5 | 23.0 | 28.5 | 18.3 | top, guide |  |
| 6 | Sandworm Skin Gloves (20716) | 23.8 |  |  |  | 23.8 | 23.1 | 24.0 | top |  |
| 7 | Felcloth Gloves (18407) | 22.8 |  |  |  | 22.8 | 22.0 | 23.0 | top, guide |  |
| 8 | Hands of Power (13253) | 22.5 |  |  |  | 22.5 | 22.2 | 22.9 | top, guide |  |
| 9 | Gloves of Flourishing Grace (278407) | 21.3 |  |  |  | 21.3 | 21.0 | 21.6 | top |  |
| 10 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top, guide |  |
| 11 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top |  |
| 12 | Dreadmist Wraps (16705) | 9.0 |  |  | 4.9 | 13.9 | 20.3 | 9.4 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 14 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 15 | Compound Gloves (287018) | 13.9 |  |  |  | 13.9 | 19.5 | 9.2 | top |  |
| 16 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 18.6 |  |  |  | 18.6 | 18.0 | 18.8 | top |  |
| 17 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 18.6 |  |  |  | 18.6 | 18.0 | 18.8 | top |  |
| 18 | Earth Warder's Gloves (21318) | 18.1 |  |  |  | 18.1 | 17.6 | 18.3 | top, guide |  |
| 19 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.3 | 18.1 | top |  |
| 20 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.3 | 18.1 | top |  |
| 21 | Mana Shaping Handwraps (22256) | 17.3 |  |  |  | 17.3 | 17.1 | 17.6 | top, guide |  |
| 22 | Black Gloves (254101) | 17.0 |  |  |  | 17.0 | 16.8 | 17.3 | top, guide |  |
| 24 | Magister's Gloves (16684) | 11.4 |  |  | 4.9 | 16.4 | 16.7 | 16.8 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Raider Handwraps (272097) | 14.9 |  |  |  | 14.9 | 14.6 | 15.0 | guide |  |
| 32 | Devout Gloves (16692) | 8.9 |  |  | 4.9 | 13.8 | 14.3 | 14.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Gloves of Shadowy Mist (18306) | 13.6 |  |  |  | 13.6 | 13.7 | 13.6 | guide |  |
| 52 | Inferno Gloves (18408) | 7.2 |  |  |  | 7.2 | 7.1 | 7.2 | guide |  |
| 53 | Ironweave Gloves (22304) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (31 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 32.2 |  |  |  | 32.2 | 37.4 | 27.6 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 30.2 |  |  |  | 30.2 | 29.6 | 30.6 | top, guide |  |
| 3 | Webwoven Sash (278659) | 20.5 |  |  |  | 20.5 | 26.0 | 15.8 | top, guide |  |
| 4 | Defiler's Cloth Girdle (20163) | 22.1 |  |  | 3.0 | 25.2 | 24.8 | 25.5 | top, guide |  |
| 5 | Ban'thok Sash (11662) | 17.8 |  |  |  | 17.8 | 23.3 | 13.1 | top, guide |  |
| 6 | Magician's Cord (272393) | 23.0 |  |  |  | 23.0 | 22.4 | 23.3 | top, guide |  |
| 7 | Cincture of Possession (278428) | 22.9 |  |  |  | 22.9 | 22.2 | 23.2 | top |  |
| 8 | Belt of Restorative Gales (278272) | 22.6 |  |  |  | 22.6 | 22.6 | 23.1 | top |  |
| 9 | Deathmist Belt (226905) | 16.9 |  |  | 3.5 | 20.4 | 20.3 | 20.8 | top, guide |  |
| 10 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top, guide |  |
| 11 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 12 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 13 | Dreadmist Belt (16702) | 13.7 |  |  | 4.9 | 18.7 | 18.7 | 19.0 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 18.6 |  |  |  | 18.6 | 18.0 | 18.8 | top |  |
| 15 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 18.6 |  |  |  | 18.6 | 18.0 | 18.8 | top |  |
| 16 | Magister's Belt (16685) | 13.3 |  |  | 4.9 | 18.3 | 18.0 | 18.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.3 | 18.1 | top |  |
| 18 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.3 | 18.1 | top |  |
| 19 | Frostwolf Cloth Belt (19090) | 17.9 |  |  |  | 17.9 | 17.4 | 18.1 | top, guide |  |
| 20 | Defiler's Cloth Girdle (20165) | 17.7 |  |  |  | 17.7 | 17.4 | 18.0 | top |  |
| 21 | Sash of the Broodmother (278548) | 16.4 |  |  |  | 16.4 | 16.4 | 16.8 | top |  |
| 22 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 16.6 |  |  |  | 16.6 | 16.0 | 16.7 | top |  |
| 25 | Dustfeather Sash (12589) | 16.0 |  |  |  | 16.0 | 15.6 | 16.2 | guide |  |
| 26 | Black Waistcord (254087) | 15.9 |  |  |  | 15.9 | 15.4 | 16.1 | guide |  |
| 29 | Devout Belt (16696) | 10.3 |  |  | 4.9 | 15.3 | 15.4 | 15.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Thuzadin Sash (18740) | 14.7 |  |  |  | 14.7 | 14.7 | 15.1 | guide |  |
| 31 | Satyrmane Sash (17755) | 14.6 |  |  |  | 14.6 | 14.2 | 14.8 | guide |  |
| 33 | Wisdom of the Timbermaw (19047) | 14.2 |  |  |  | 14.2 | 14.3 | 14.6 | guide |  |
| 35 | Valconian Sash (12083) | 14.0 |  |  |  | 14.0 | 13.6 | 14.2 | guide |  |
| 36 | Oddly Magical Belt (18475) | 13.2 |  |  |  | 13.2 | 12.8 | 13.3 | guide |  |
| 48 | Ironweave Belt (22306) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (31 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 47.6 |  |  |  | 47.6 | 52.2 | 43.3 | top, current | yes |
| 2 | Demonheart Leggings (280886) | 32.1 |  |  | 6.6 | 38.6 | 46.1 | 32.9 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Wildweave Pants (278389) | 36.4 |  |  |  | 36.4 | 45.1 | 29.0 | top, guide |  |
| 4 | Dreadspun Legwraps (278934) | 36.4 |  |  |  | 36.4 | 44.6 | 29.5 | top |  |
| 5 | Demonheart Leggings (273940) | 28.6 |  |  | 6.6 | 35.2 | 41.5 | 30.4 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 6 | Moonscribe Trousers (278520) | 36.1 |  |  |  | 36.1 | 41.2 | 31.6 | top |  |
| 7 | Deathmist Leggings (226910) | 22.7 |  |  | 3.5 | 26.2 | 31.7 | 21.6 | top, guide |  |
| 8 | Outrider's Silk Leggings (22747) | 29.9 |  |  |  | 29.9 | 29.5 | 30.4 | top, guide |  |
| 9 | Skyshroud Leggings (13170) | 28.4 |  |  |  | 28.4 | 27.6 | 28.7 | top, guide |  |
| 10 | Leggings of Torment (22342) | 28.4 |  |  |  | 28.4 | 27.5 | 28.7 | top, guide |  |
| 11 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top, guide |  |
| 12 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 13 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 27.6 |  |  |  | 27.6 | 26.7 | 27.9 | top |  |
| 14 | Magister's Leggings (16687) | 16.8 |  |  | 4.9 | 21.7 | 27.6 | 18.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 26.9 |  |  |  | 26.9 | 26.0 | 27.2 | top |  |
| 16 | Legwraps of Gathering Flame (278970) | 26.3 |  |  |  | 26.3 | 25.9 | 26.7 | top |  |
| 17 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 25.6 |  |  |  | 25.6 | 24.7 | 25.8 | top |  |
| 18 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 25.6 |  |  |  | 25.6 | 24.7 | 25.8 | top |  |
| 19 | Lucid Slumber Leggings (278448) | 24.7 |  |  |  | 24.7 | 24.8 | 25.4 | top |  |
| 20 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.0 | 25.1 | top |  |
| 21 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 24.9 |  |  |  | 24.9 | 24.0 | 25.1 | top |  |
| 22 | Ghostweave Pants (14144) | 23.4 |  |  |  | 23.4 | 23.5 | 24.1 | top, guide |  |
| 27 | Spiritshroud Leggings (12965) | 22.2 |  |  |  | 22.2 | 22.2 | 22.7 | guide |  |
| 28 | Spellshock Leggings (9484) | 22.0 |  |  |  | 22.0 | 21.4 | 22.3 | guide |  |
| 29 | Felcloth Pants (14107) | 21.6 |  |  |  | 21.6 | 21.0 | 21.9 | guide |  |
| 30 | Dreadmist Leggings (16699) | 16.3 |  |  | 4.9 | 21.2 | 21.7 | 21.8 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | The Postmaster's Trousers (13389) | 18.3 |  |  | 2.5 | 20.9 | 21.1 | 21.4 | guide |  |
| 36 | Threadbare Trousers (18346) | 19.0 |  |  |  | 19.0 | 18.4 | 19.1 | guide |  |
| 37 | Devout Skirt (16694) | 13.5 |  |  | 4.9 | 18.4 | 19.1 | 19.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Necropile Leggings (14632) | 13.3 |  |  | 4.6 | 17.9 | 18.1 | 18.3 | guide |  |
| 44 | Ironweave Pants (22303) | 9.4 |  |  |  | 9.4 | 15.3 | 4.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 37.0 |  |  |  | 37.0 | 43.7 | 31.0 | top, current | yes |
| 2 | Demonheart Boots (280889) | 20.9 |  |  | 6.6 | 27.5 | 26.9 | 27.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Boots (273943) | 18.6 |  |  | 6.6 | 25.2 | 24.7 | 25.4 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Footpads of Final Judgment (278976) | 23.1 |  |  |  | 23.1 | 22.5 | 23.4 | top |  |
| 5 | Footwraps of Serenity (278455) | 22.2 |  |  |  | 22.2 | 22.5 | 22.9 | top |  |
| 6 | Footwraps of the Fallen Watch (278254) | 21.1 |  |  |  | 21.1 | 21.1 | 21.6 | top |  |
| 7 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top |  |
| 8 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top, guide |  |
| 9 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 20.7 |  |  |  | 20.7 | 20.0 | 20.9 | top |  |
| 10 | Omnicast Boots (11822) | 20.2 |  |  |  | 20.2 | 19.6 | 20.4 | top, guide |  |
| 11 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 12 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 13 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 20.0 |  |  |  | 20.0 | 19.3 | 20.2 | top |  |
| 14 | Dragonrider Boots (18102) | 19.7 |  |  |  | 19.7 | 19.2 | 20.0 | top, guide |  |
| 15 | Sayaadstep Sandals (278556) | 19.5 |  |  |  | 19.5 | 19.5 | 19.9 | top |  |
| 16 | Necropile Boots (14631) | 14.7 |  |  | 4.6 | 19.3 | 19.3 | 19.6 | top, guide |  |
| 17 | Kayser's Boots of Precision (22231) | 13.7 |  |  |  | 13.7 | 19.4 | 8.9 | top, guide |  |
| 18 | Venomspew Footpads (275606) | 18.9 |  |  |  | 18.9 | 18.7 | 19.3 | top, guide |  |
| 19 | Deathmist Sandals (226908) | 15.2 |  |  | 3.5 | 18.7 | 18.7 | 19.0 | top, guide |  |
| 20 | Magister's Boots (16682) | 13.1 |  |  | 4.9 | 18.0 | 18.3 | 18.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 18.0 |  |  |  | 18.0 | 17.3 | 18.1 | top |  |
| 22 | Black Sandals (254113) | 16.6 |  |  |  | 16.6 | 16.1 | 16.8 | guide |  |
| 28 | Dreadmist Sandals (16704) | 10.6 |  |  | 4.9 | 15.5 | 15.6 | 15.8 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Defiler's Cloth Boots (20159) | 12.3 |  |  | 3.0 | 15.4 | 15.0 | 15.5 | guide |  |
| 31 | The Postmaster's Treads (13391) | 12.6 |  |  | 2.5 | 15.2 | 15.1 | 15.4 | guide |  |
| 32 | Maleki's Footwraps (18735) | 15.1 |  |  |  | 15.1 | 14.7 | 15.3 | guide |  |
| 34 | Ghostweave Boots (254129) | 14.5 |  |  |  | 14.5 | 14.6 | 14.9 | guide |  |
| 35 | Ironweave Boots (22311) | 8.2 |  |  |  | 8.2 | 14.1 | 3.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 37 | Devout Sandals (16691) | 8.0 |  |  | 4.9 | 13.0 | 13.5 | 13.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ogreseer Tower Boots (13282) | 12.7 |  |  |  | 12.7 | 12.9 | 13.1 | guide |  |
| 52 | Stormcloth Boots (10039) | 6.6 |  |  |  | 6.6 | 6.4 | 6.7 | guide: set not in the sim |  |
| 55 | Fiery Sandals (254111) | 5.4 |  |  |  | 5.4 | 5.4 | 5.5 | guide |  |
| 57 | Fire Striders (13369) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | guide |  |

## finger (33 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 25.1 |  |  |  | 25.1 | 31.6 | 19.5 | top, current | yes |
| 2 | Band of the Bound Wyrm (278395) | 18.7 |  |  |  | 18.7 | 25.9 | 12.5 | top, guide |  |
| 3 | Warden's Signet of Brilliance (275982) | 22.8 |  |  |  | 22.8 | 22.3 | 23.1 | top, current | yes |
| 4 | Channeler's Ring (272406) | 16.6 |  |  |  | 16.6 | 22.2 | 11.8 | top, guide |  |
| 5 | Watcher's Signet of Brilliance (275977) | 21.1 |  |  |  | 21.1 | 20.7 | 21.4 | top, guide |  |
| 6 | Rune Band of Wizardry (22339) | 15.6 |  |  |  | 15.6 | 21.1 | 10.8 | top, guide |  |
| 7 | Don Julio's Band (19325) | 13.6 |  |  |  | 13.6 | 19.5 | 9.0 | top, guide |  |
| 8 | Eye of Orgrimmar (12545) | 19.2 |  |  |  | 19.2 | 18.6 | 19.4 | top, guide |  |
| 9 | Ring of Violet Diamonds (278921) | 18.7 |  |  |  | 18.7 | 18.2 | 18.9 | top |  |
| 10 | Dragonslayer's Signet (18403) | 17.9 |  |  |  | 17.9 | 17.7 | 18.2 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 17.8 |  |  |  | 17.8 | 17.5 | 18.1 | top, guide |  |
| 12 | Maiden's Circle (13001) | 17.6 |  |  |  | 17.6 | 17.3 | 17.9 | top, guide |  |
| 13 | Ring of Last Light (278311) | 12.6 |  |  |  | 12.6 | 17.3 | 9.0 | top |  |
| 14 | Tracker's Signet of Brilliance (275973) | 17.0 |  |  |  | 17.0 | 16.7 | 17.3 | top, guide |  |
| 15 | Band of Fallen Ambition (280212) | 7.7 |  |  |  | 7.7 | 17.2 | 0.0 | top |  |
| 16 | Jereman's Bauble (275738) | 16.4 |  |  |  | 16.4 | 16.3 | 16.8 | top, guide |  |
| 17 | Band of the Damned (276073) | 16.3 |  |  |  | 16.3 | 16.1 | 16.6 | top, guide |  |
| 18 | Gloomrunner's Ring (278426) | 7.3 |  |  |  | 7.3 | 16.1 | 0.0 | top, guide |  |
| 19 | Astraea's Promise (278498) | 15.5 |  |  |  | 15.5 | 15.6 | 15.9 | top |  |
| 20 | The Postmaster's Seal (13392) | 12.8 |  |  | 2.5 | 15.4 | 15.5 | 15.8 | top, guide |  |
| 21 | Initiate's Signet of Brilliance (275969) | 15.4 |  |  |  | 15.4 | 15.1 | 15.6 | top, guide |  |
| 22 | Ring of Demonic Guile (18314) | 8.4 |  |  |  | 8.4 | 14.8 | 3.5 | guide |  |
| 23 | Don Rodrigo's Band (21563) | 14.4 |  |  |  | 14.4 | 14.1 | 14.7 | top, guide |  |
| 24 | Nighthunt Signet (278547) | 14.0 |  |  |  | 14.0 | 13.6 | 14.1 | top |  |
| 25 | Ring of Feral Hunger (279512) | 13.8 |  |  |  | 13.8 | 13.4 | 13.9 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 13.5 |  |  |  | 13.5 | 13.1 | 13.6 | top |  |
| 27 | Votive Ring (278519) | 13.2 |  |  |  | 13.2 | 13.3 | 13.6 | top |  |
| 28 | Blood of the Martyr (17045) | 13.0 |  |  |  | 13.0 | 12.6 | 13.1 | top, guide |  |
| 31 | Advisor's Ring (19518) | 12.0 |  |  |  | 12.0 | 12.2 | 12.0 | guide |  |
| 47 | Runed Ring of Intellect (862, suffix 214) | 10.1 |  |  |  | 10.1 | 9.8 | 10.2 | guide |  |
| 54 | Blessed Band of Light (272407) | 9.0 |  |  |  | 9.0 | 9.1 | 9.3 | guide |  |
| 82 | Flaming Band of Intellect (12926, suffix 176) | 6.3 |  |  |  | 6.3 | 6.2 | 6.3 | guide |  |
| 122 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (61 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Weakness Analyzer (272438) | 14.8 | 2.9 |  |  | 17.7 | 17.3 | 17.9 | top, current | yes |
| 2 | Blackhand's Breadth (13965) | 8.8 | 8.7 |  |  | 17.5 | 17.5 | 17.7 | top |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 17.5 |  |  | 17.5 | 17.5 | 17.5 | top, current | yes |
| 4 | Infernal Lasso (219345) | 6.6 | 8.7 |  |  | 15.3 | 15.1 | 15.4 | top |  |
| 5 | Royal Seal of Eldre'Thalas (18467) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top, guide |  |
| 6 | Prism of Duality (278304) | 5.8 | 1.7 |  |  | 7.5 | 14.6 | 1.7 | top, guide |  |
| 7 | Eye of the Beast (13968) | 8.8 | 4.7 |  |  | 13.5 | 13.4 | 13.7 | top, guide |  |
| 8 | Briarwood Reed (12930) | 12.4 |  |  |  | 12.4 | 12.0 | 12.5 | top, guide |  |
| 9 | Second Wind (11819) | 4.1 | 8.1 |  |  | 12.2 | 12.1 | 12.2 | top, guide |  |
| 10 | Jewel of the Guard Captain (270225) | 11.0 |  |  |  | 11.0 | 10.8 | 11.1 | top |  |
| 11 | Inverted Stopwatch (278975) | 10.8 |  |  |  | 10.8 | 8.4 | 9.3 | top |  |
| 12 | Smolderweb's Eye (13213) | 4.8 |  |  |  | 4.8 | 10.7 | 0.0 | top, guide |  |
| 13 | Bolt's Charged Eyeball (280032) | 0.0 | 10.6 |  |  | 10.6 | 10.6 | 10.6 | top |  |
| 14 | Zarla's Snack Pouch (276744) | 9.1 |  |  |  | 9.1 | 8.8 | 9.2 | top |  |
| 15 | Barov Peasant Caller (14022) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | top |  |
| 16 | Draconic Infused Emblem (22268) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, guide |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | top, guide |  |
| 18 | Smokey's Lighter (13171) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | top |  |
| 19 | Burst of Knowledge (11832) | 1.0 | 5.7 |  |  | 6.7 | 7.7 | 6.4 | top |  |
| 20 | Rune of the Guard Captain (19120) | 3.4 |  |  |  | 3.4 | 7.5 | 0.0 | top, guide |  |
| 21 | Everlook Pathcarver (274759) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 22 | Serenity Field (272439) | 5.8 |  |  |  | 5.8 | 5.6 | 5.8 | top |  |
| 23 | Cannonball Runner (13382) | 2.4 |  |  |  | 2.4 | 5.4 | 0.0 | unvalued: unmodelled use |  |
| 24 | Uther's Strength (11302) | 4.9 |  |  |  | 4.9 | 4.8 | 5.0 | top |  |
| 26 | Pimgib's Collar (18354) | 3.0 |  |  |  | 3.0 | 4.1 | 2.7 | guide |  |
| 33 | Ankh of Life (1713) | 1.2 |  |  |  | 1.2 | 1.7 | 1.5 | unvalued: unmodelled use |  |
| 39 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 85 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 111 | Seed of Eternity (278208) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (41 of 615 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 104.2 | -0.3 |  |  | 103.8 | 101.1 | 105.1 | top, top two-hand |  |
| 2 | Parallax (278671) | 103.4 |  |  |  | 103.4 | 98.0 | 102.2 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 94.7 |  |  |  | 94.7 | 92.3 | 95.8 | top, top two-hand, guide |  |
| 4 | Eventide Blade (278221) | 89.6 |  |  |  | 89.6 | 87.0 | 90.5 | top, top one-hand, current | yes |
| 5 | Astralthorn Dagger (278454) | 84.2 |  |  |  | 84.2 | 81.5 | 85.0 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 81.2 |  |  |  | 81.2 | 84.7 | 77.1 | top, top one-hand |  |
| 7 | Mindfang (20214) | 81.3 |  |  |  | 81.3 | 79.0 | 82.2 | top, top one-hand, guide |  |
| 8 | Headmaster's Charge (13937) | 76.2 | 3.7 |  |  | 79.9 | 78.3 | 81.1 | top, top two-hand, guide |  |
| 9 | Rod of the Ogre Magi (18534) | 75.3 |  |  |  | 75.3 | 73.8 | 76.4 | top, top two-hand, guide |  |
| 10 | Staff of Sorrow (280082) | 68.3 |  |  |  | 68.3 | 76.2 | 62.2 | top, top two-hand, guide |  |
| 11 | Stoneflower Staff (18353) | 73.8 |  |  |  | 73.8 | 71.9 | 74.7 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 70.6 |  |  |  | 70.6 | 74.6 | 66.5 | top, top two-hand, guide |  |
| 13 | Gallowsbough (278664) | 73.3 |  |  |  | 73.3 | 71.5 | 74.2 | top, top two-hand |  |
| 14 | Nanaya's Control Spire (280023) | 72.8 |  |  |  | 72.8 | 71.5 | 73.4 | top, top two-hand |  |
| 15 | Whiteout Staff (19101) | 68.7 |  |  |  | 68.7 | 66.7 | 69.4 | top, top two-hand, guide |  |
| 16 | Witchblade (13964) | 66.3 |  |  |  | 66.3 | 64.2 | 67.0 | top, top one-hand, guide |  |
| 17 | Trindlehaven Staff (13161) | 66.1 |  |  |  | 66.1 | 65.0 | 66.6 | top, top two-hand, guide |  |
| 18 | Grove Subjugator's Blade (287034) | 63.8 |  |  |  | 63.8 | 61.6 | 64.4 | top, top one-hand, guide |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 63.2 |  |  |  | 63.2 | 61.5 | 64.0 | top, top one-hand, guide |  |
| 20 | Dancing Sliver (15854) | 62.6 |  |  |  | 62.6 | 61.9 | 63.9 | top |  |
| 21 | Kindling Stave (11750) | 61.9 |  |  |  | 61.9 | 60.3 | 62.6 | top |  |
| 23 | Blade of the New Moon (18372) | 60.8 |  |  |  | 60.8 | 58.7 | 61.4 | top one-hand, guide |  |
| 24 | Mind Carver (18396) | 59.4 |  |  |  | 59.4 | 57.5 | 59.9 | top one-hand, guide |  |
| 25 | Blade of Necromancy (22332) | 59.4 |  |  |  | 59.4 | 57.5 | 59.9 | top one-hand |  |
| 26 | Blade of Eternal Darkness (17780) | 51.1 | 8.1 |  |  | 59.2 | 57.6 | 59.7 | top one-hand, guide |  |
| 27 | Inventor's Focal Sword (17719) | 58.2 |  |  |  | 58.2 | 56.6 | 58.9 | guide |  |
| 28 | Spire of the Stoneshaper (12532) | 58.0 |  |  |  | 58.0 | 56.2 | 58.6 | unvalued: unmodelled use |  |
| 30 | Arbiter's Blade (11784) | 54.4 |  |  |  | 54.4 | 56.9 | 51.5 | guide |  |
| 39 | Solstice Staff of Magic (15278, suffix 990713) | 50.8 |  |  |  | 50.8 | 49.4 | 51.4 | guide |  |
| 40 | Holy War Sword of Magic (15221, suffix 990634) | 50.7 |  |  |  | 50.7 | 49.1 | 51.2 | guide |  |
| 75 | Elemental Mage Staff (944) | 30.4 |  |  |  | 30.4 | 29.6 | 30.7 | guide |  |
| 86 | Ironwood Blade (279259) | 4.8 |  |  |  | 4.8 | 10.7 | 0.0 | guide |  |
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
| 1 | Therazane's Touch (19315) | 23.9 |  |  |  | 23.9 | 23.2 | 24.1 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 22.3 |  |  |  | 22.3 | 22.0 | 22.7 | top, unvalued: unmodelled use |  |
| 3 | Tome of Shadow Force (19309) | 21.4 |  |  |  | 21.4 | 20.7 | 21.6 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 19.5 |  |  |  | 19.5 | 19.1 | 19.8 | top, guide |  |
| 5 | Scepter of Interminable Focus (22329) | 14.4 |  |  |  | 14.4 | 17.6 | 12.4 | top, guide |  |
| 6 | Spirit of Aquementas (11904) | 17.3 |  |  |  | 17.3 | 16.8 | 17.5 | top, guide |  |
| 7 | Tome of the Lost (22253) | 17.0 |  |  |  | 17.0 | 16.5 | 17.2 | top, guide |  |
| 8 | Book of the Dead (13353) | 16.6 |  |  |  | 16.6 | 16.6 | 17.0 | top, guide: unmodelled use |  |
| 9 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 15.9 |  |  |  | 15.9 | 15.3 | 16.1 | top, guide |  |
| 10 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 15.9 |  |  |  | 15.9 | 15.3 | 16.1 | top |  |
| 11 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 15.9 |  |  |  | 15.9 | 15.3 | 16.1 | top |  |
| 12 | Elegant Scepter of Magic (15940, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 13 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 14 | Astral Orb of Magic (15987, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 15 | Resplendent Orb of Magic (15988, suffix 990410) | 14.8 |  |  |  | 14.8 | 14.4 | 15.0 | top |  |
| 16 | Drakestone of Shadow Wrath (10796, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.0 | 14.7 | top |  |
| 17 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.0 | 14.7 | top |  |
| 18 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 14.5 |  |  |  | 14.5 | 14.0 | 14.7 | top |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 13.8 |  |  |  | 13.8 | 13.3 | 14.0 | top |  |
| 24 | Despair's End (278405) | 13.1 |  |  |  | 13.1 | 12.7 | 13.2 | guide |  |
| 25 | Globe of D'sak (13261) | 13.0 |  |  |  | 13.0 | 12.7 | 13.2 | guide |  |
| 30 | Lei of the Lifegiver (19312) | 10.5 |  |  |  | 10.5 | 10.9 | 10.5 | guide |  |
| 38 | Tome of Sacrifice (18602) | 9.0 |  |  |  | 9.0 | 8.7 | 9.1 | guide |  |
| 48 | Testament of Hope (13315) | 5.4 |  |  |  | 5.4 | 5.5 | 5.6 | unvalued: unmodelled use |  |
| 49 | Tome of Fiery Arcana (19311) | 5.0 |  |  |  | 5.0 | 4.9 | 5.0 | guide |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 3.1 |  |  |  | 3.1 | 3.7 | 3.5 | guide: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 13.7 |  |  |  | 13.7 | 13.3 | 13.8 | top, current | yes |
| 2 | Sorrow's Reflection (278667) | 11.0 |  |  |  | 11.0 | 10.8 | 11.1 | top |  |
| 3 | Bonecreeper Stylus (13938) | 10.6 |  |  |  | 10.6 | 10.3 | 10.7 | top, guide |  |
| 4 | Skul's Ghastly Touch (13396) | 9.7 |  |  |  | 9.7 | 9.3 | 9.8 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 9.6 |  |  |  | 9.6 | 9.3 | 9.7 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 9.1 |  |  |  | 9.1 | 8.8 | 9.2 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 9.1 |  |  |  | 9.1 | 8.8 | 9.2 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.7 |  |  |  | 7.7 | 7.5 | 7.8 | top, guide |  |
| 9 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 7.6 |  |  |  | 7.6 | 7.3 | 7.7 | top |  |
| 10 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 7.6 |  |  |  | 7.6 | 7.3 | 7.7 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.4 |  |  |  | 7.4 | 7.2 | 7.5 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.4 |  |  |  | 7.4 | 7.2 | 7.5 | top, guide |  |
| 13 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 6.9 |  |  |  | 6.9 | 6.7 | 7.0 | top |  |
| 14 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 6.9 |  |  |  | 6.9 | 6.7 | 7.0 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.6 |  |  |  | 6.6 | 6.4 | 6.7 | top, guide |  |
| 16 | Wand of Pale Light (278305) | 6.6 |  |  |  | 6.6 | 6.4 | 6.7 | top |  |
| 17 | Torch of Light (279246) | 6.0 |  |  |  | 6.0 | 6.3 | 6.3 | top, guide |  |
| 18 | Tidesong Wand (276735) | 5.6 |  |  |  | 5.6 | 5.6 | 5.7 | top, guide |  |
| 19 | Satyr's Touch (287036) | 2.4 |  |  |  | 2.4 | 5.4 | 0.0 | top, guide |  |
| 20 | Sparklance Wand (280031) | 4.8 |  |  |  | 4.8 | 4.9 | 5.0 | top |  |
| 21 | Wand of Eternal Light (22254) | 4.6 |  |  |  | 4.6 | 4.7 | 4.6 | top, guide |  |
| 22 | Noxious Shooter (17745) | 4.1 |  |  |  | 4.1 | 4.0 | 4.2 | guide |  |
| 24 | Pyric Caduceus (11748) | 2.0 |  |  |  | 2.0 | 2.1 | 2.1 | guide |  |

