# Shortlist: destruction_fire

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d298c90e6a55e567f433`, in 44s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 17.2% (above 16% spell hit).

Final set: spell hit 17.2% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 5.4608, SpellPenetration 1.1787, SpellPower 0.8010, SpellDamage 0.8010, FirePower 0.6181, Intellect 0.2087
- below 16% spell hit: Hit 8.8460, Crit 5.4746, SpellPenetration 1.1230, SpellPower 0.7699, SpellDamage 0.7699, FirePower 0.5888
- above 16% spell hit: Crit 5.4608, SpellPenetration 1.1787, SpellPower 0.8010, SpellDamage 0.8010, FirePower 0.6181, Intellect 0.2087

## head (34 of 394 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 25.9 |  |  | 5.2 | 31.1 | 40.2 | 31.1 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Spellweaver's Turban (22267) | 27.6 |  |  |  | 27.6 | 35.3 | 27.6 | top, guide |  |
| 3 | Deathmist Mask (226909) | 20.4 |  |  | 3.3 | 23.7 | 32.3 | 23.7 | top, guide |  |
| 4 | Crown of the Hollow Queen (278615) | 31.4 |  |  |  | 31.4 | 30.6 | 31.4 | top |  |
| 5 | Nemesis Skullcap (16929) | 30.5 |  |  |  | 30.5 | 29.7 | 30.5 | top |  |
| 6 | Eye of Flame (3075) | 29.5 |  |  |  | 29.5 | 28.3 | 29.5 | top |  |
| 7 | Crimson Felt Hat (18727) | 27.3 |  |  |  | 27.3 | 26.4 | 27.3 | top, guide |  |
| 8 | Master's Hat of Magic (10250, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top, guide |  |
| 9 | Eternal Crown of Magic (14332, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 10 | High Councillor's Circlet of Magic (10139, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 11 | Celestial Crown of Magic (14312, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 12 | Resplendent Circlet of Magic (14322, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 13 | Elegant Circlet of Magic (10219, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 14 | Bonecaster's Crown of Magic (14307, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 15 | Councillor's Circlet of Magic (10097, suffix 990527) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top |  |
| 16 | Dreadmist Mask (16698) | 17.7 |  |  | 4.8 | 22.5 | 22.2 | 22.5 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Mystical Headwrap of Magic (10175, suffix 990298) | 22.4 |  |  |  | 22.4 | 21.6 | 22.4 | top |  |
| 18 | Arachnidian Circlet of Magic (14293, suffix 990298) | 22.4 |  |  |  | 22.4 | 21.6 | 22.4 | top |  |
| 19 | Tempestwing Circlet (278280) | 21.8 |  |  |  | 21.8 | 22.0 | 21.8 | top |  |
| 20 | Opulent Crown of Magic (14281, suffix 990481) | 21.6 |  |  |  | 21.6 | 20.8 | 21.6 | top |  |
| 21 | Spellpower Goggles Xtreme Plus (15999) | 21.6 |  |  |  | 21.6 | 20.8 | 21.6 | guide |  |
| 22 | The Postmaster's Band (13390) | 18.5 |  |  | 2.4 | 20.9 | 20.7 | 20.9 | guide |  |
| 23 | Cowl of Dark Ambition (280072) | 20.9 |  |  |  | 20.9 | 20.4 | 20.9 | guide |  |
| 25 | Magister's Crown (16686) | 15.5 |  |  | 4.8 | 20.3 | 20.4 | 20.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Dreamweave Circlet (10041) | 20.0 |  |  |  | 20.0 | 19.3 | 20.0 | guide |  |
| 29 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 18.0 |  |  |  | 18.0 | 17.7 | 18.0 | guide |  |
| 32 | Devout Crown (16693) | 12.5 |  |  | 4.8 | 17.3 | 17.2 | 17.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Mooncloth Circlet (14140) | 15.5 |  |  |  | 15.5 | 14.7 | 15.5 | guide |  |
| 43 | Ironweave Cowl (22302) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 51 | Felcloth Hood (14111) | 7.6 |  |  |  | 7.6 | 7.7 | 7.6 | guide |  |
| 52 | Brewmancer Nightcap (276877) | 7.4 |  |  |  | 7.4 | 7.5 | 7.4 | guide |  |
| 55 | Crown of Maldazzar (284065) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | guide |  |
| 66 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 385 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 22.1 |  |  |  | 22.1 | 26.8 | 22.1 | top, current | yes |
| 2 | Orb of the Darkmoon (19426) | 18.8 |  |  |  | 18.8 | 18.0 | 18.8 | top, guide |  |
| 3 | Nacreous Shell Necklace (22403) | 9.2 |  |  |  | 9.2 | 17.8 | 9.2 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 5.8 |  |  |  | 5.8 | 14.6 | 5.8 | top |  |
| 5 | Star of Mystaria (12103) | 2.4 |  |  |  | 2.4 | 13.9 | 2.4 | top, guide |  |
| 6 | Beads of Ogre Mojo (22149) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top, guide |  |
| 7 | Lady Maye's Pendant (14558) | 13.2 |  |  |  | 13.2 | 13.1 | 13.2 | top |  |
| 8 | Conqueror's Pendant (270126) | 12.6 |  |  |  | 12.6 | 12.2 | 12.6 | top |  |
| 9 | Archlight Talisman (15856) | 12.0 |  |  |  | 12.0 | 11.8 | 12.0 | top, guide |  |
| 10 | Horn of Ve'han (275736) | 0.4 |  |  |  | 0.4 | 11.9 | 0.4 | top |  |
| 11 | Shockseed Amulet (278546) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top |  |
| 12 | Demon Worshipper's Necklace (287035) | 11.5 |  |  |  | 11.5 | 11.4 | 11.5 | top, guide |  |
| 13 | Whisperchain Amulet (278453) | 11.5 |  |  |  | 11.5 | 11.2 | 11.5 | top |  |
| 14 | Illegible Dogtags (274384) | 11.4 |  |  |  | 11.4 | 11.1 | 11.4 | top, guide |  |
| 15 | Museum Keeper's Chain (281636) | 11.3 |  |  |  | 11.3 | 11.1 | 11.3 | top, guide |  |
| 16 | Emberfury Talisman (12929) | 10.6 |  |  |  | 10.6 | 10.4 | 10.6 | top, guide |  |
| 17 | Everstaring Abomination Eye (284097) | 1.0 |  |  |  | 1.0 | 9.8 | 1.0 | top |  |
| 18 | Animated Chain Necklace (18723) | 9.7 |  |  |  | 9.7 | 9.3 | 9.7 | top |  |
| 19 | Frost's Whisper Pendant (281281) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top |  |
| 20 | Jeweled Amulet of Cainwyn (1443) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top |  |
| 22 | Courier's Clasp (279833) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 24 | Braided Seer Stones (282019) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top |  |
| 27 | Tempest Talisman (18317) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | top, guide |  |
| 28 | Elder Magus Pendant (18397) | 8.3 |  |  |  | 8.3 | 8.2 | 8.3 | top |  |
| 47 | Dark Advisor's Pendant (18691) | 5.7 |  |  |  | 5.7 | 5.8 | 5.7 | guide |  |
| 53 | Anastari Heirloom (18728) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | guide |  |
| 63 | Lei of Lilies (1315) | 1.7 |  |  |  | 1.7 | 1.5 | 1.7 | unvalued: unmodelled use |  |
| 64 | Lady Alizabeth's Pendant (13002) | 1.6 |  |  |  | 1.6 | 1.5 | 1.6 | guide |  |

## shoulder (35 of 350 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Spaulders (280882) | 19.9 |  |  | 5.2 | 25.2 | 33.8 | 25.2 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 30.2 |  |  |  | 30.2 | 29.6 | 30.2 | top |  |
| 3 | Dreamless Sky Epaulets (278441) | 20.3 |  |  |  | 20.3 | 28.8 | 20.3 | top, guide |  |
| 4 | Demonheart Spaulders (273942) | 18.7 |  |  |  | 18.7 | 26.4 | 18.7 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 21.8 |  |  |  | 21.8 | 21.5 | 21.8 | top, guide |  |
| 6 | Argent Shoulders (19059) | 20.6 |  |  |  | 20.6 | 19.8 | 20.6 | top, guide |  |
| 7 | Master's Mantle of Magic (10253, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.2 | 20.0 | top, guide |  |
| 8 | Eternal Spaulders of Magic (14335, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.2 | 20.0 | top |  |
| 9 | Burial Shawl (18681) | 19.5 |  |  |  | 19.5 | 19.1 | 19.5 | top, guide |  |
| 10 | Deathmist Mantle (226912) | 15.8 |  |  | 3.3 | 19.2 | 18.9 | 19.2 | top, guide |  |
| 11 | High Councillor's Mantle of Magic (10142, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 12 | Elegant Mantle of Magic (10210, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 13 | Resplendent Epaulets of Magic (14325, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 14 | Celestial Pauldrons of Magic (14316, suffix 990392) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top |  |
| 15 | Dreadmist Mantle (16701) | 12.5 |  |  | 4.8 | 17.3 | 17.2 | 17.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Councillor's Shoulders of Magic (10100, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 17 | Mystical Mantle of Magic (10172, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 18 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 19 | Defiler's Epaulets (20176) | 14.7 |  |  | 1.9 | 16.6 | 16.3 | 16.6 | top, guide |  |
| 20 | Thuzadin Mantle (22412) | 16.2 |  |  |  | 16.2 | 16.0 | 16.2 | top, guide |  |
| 21 | Magister's Mantle (16689) | 11.2 |  |  | 4.8 | 16.0 | 16.1 | 16.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Darkspear Shoulderpads (272103) | 15.8 |  |  |  | 15.8 | 15.9 | 15.8 | guide |  |
| 25 | Necropile Mantle (14633) | 11.0 |  |  | 4.6 | 15.6 | 15.4 | 15.6 | guide |  |
| 28 | Shroud of the Nathrezim (18720) | 15.1 |  |  |  | 15.1 | 15.1 | 15.1 | guide |  |
| 29 | Kentic Amice (11624) | 14.7 |  |  |  | 14.7 | 14.4 | 14.7 | guide |  |
| 30 | Sunderseer Mantle (13185) | 14.6 |  |  |  | 14.6 | 14.3 | 14.6 | guide |  |
| 31 | Rotgrip Mantle (17732) | 14.2 |  |  |  | 14.2 | 14.0 | 14.2 | guide |  |
| 32 | Soulstealer Mantle (13374) | 4.6 |  |  |  | 4.6 | 13.8 | 4.6 | guide |  |
| 33 | Devout Mantle (16695) | 8.5 |  |  | 4.8 | 13.3 | 13.4 | 13.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Ghostweave Mantle (254127) | 13.1 |  |  |  | 13.1 | 12.5 | 13.1 | guide |  |
| 36 | Runecloth Shoulders (13867) | 12.7 |  |  |  | 12.7 | 12.6 | 12.7 | guide |  |
| 42 | Ironweave Mantle (22305) | 10.2 |  |  |  | 10.2 | 10.0 | 10.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 47 | Deadwalker Mantle (14538) | 6.2 |  |  |  | 6.2 | 6.3 | 6.2 | guide |  |
| 48 | Felcloth Shoulders (14112) | 5.2 |  |  |  | 5.2 | 5.1 | 5.2 | guide |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (30 of 945 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 16.9 |  |  |  | 16.9 | 26.2 | 16.9 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 14.5 |  |  |  | 14.5 | 23.0 | 14.5 | top, guide |  |
| 3 | Sapphiron Drape (17078) | 18.2 |  |  |  | 18.2 | 17.9 | 18.2 | top |  |
| 4 | Decayer's Drape (278270) | 8.6 |  |  |  | 8.6 | 17.0 | 8.6 | top |  |
| 5 | Eskhandar's Pelt (18204) | 6.1 |  |  |  | 6.1 | 14.9 | 6.1 | top |  |
| 6 | Master's Cloak of Magic (10249, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 7 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 8 | Masterwork Cape of Magic (10267, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 9 | Supreme Cape of Magic (15437, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 10 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 13.8 |  |  |  | 13.8 | 13.0 | 13.8 | top, guide |  |
| 11 | Hide of the Wild (18510) | 13.6 |  |  |  | 13.6 | 13.3 | 13.6 | top, guide |  |
| 12 | Amplifying Cloak (18350) | 13.2 |  |  |  | 13.2 | 12.6 | 13.2 | top, guide |  |
| 13 | Spritecaster Cape (11623) | 13.2 |  |  |  | 13.2 | 12.8 | 13.2 | top, guide |  |
| 14 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 15 | Mageflame Cloak (13007) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top, guide |  |
| 16 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 17 | Mighty Cloak of Magic (10148, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 18 | Mercurial Cloak of Magic (10159, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 19 | Elegant Cloak of Magic (10212, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 20 | Nightshade Cloak of Magic (10224, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 21 | Magnificent Cloak of Magic (15671, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 22 | Triumphant Cloak of Magic (15681, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 24 | Shroud of the Exile (15421) | 12.6 |  |  |  | 12.6 | 12.3 | 12.6 | guide |  |
| 36 | Deep Woodlands Cloak (19121) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | guide |  |
| 37 | Frostwolf Advisor's Cloak (19085) | 11.6 |  |  |  | 11.6 | 11.2 | 11.6 | guide |  |
| 51 | Runecloth Cloak (13860) | 8.9 |  |  |  | 8.9 | 8.7 | 8.9 | guide |  |
| 52 | Cloak of Flames (3475) | 0.0 |  |  |  | 0.0 | 8.8 | 0.0 | guide |  |
| 53 | Fel Cape (279269) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | guide |  |
| 54 | Cloak of the Cosmos (18389) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | guide |  |
| 106 | Horseman's Unyielding Shroud (284100) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: set not in the sim |  |

## chest (34 of 836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Robes (280883) | 20.2 |  |  | 5.2 | 25.4 | 42.7 | 25.4 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Robe of the Void (14153) | 39.1 |  |  |  | 39.1 | 37.8 | 39.1 | top, guide: unmodelled use |  |
| 3 | Robes of Dark Summons (280057) | 17.4 |  |  |  | 17.4 | 32.6 | 17.4 | top, guide |  |
| 4 | Alanna's Embrace (13314) | 29.3 |  |  |  | 29.3 | 28.6 | 29.3 | top, guide |  |
| 5 | Robe of Withered Boughs (278236) | 28.4 |  |  |  | 28.4 | 27.7 | 28.4 | top |  |
| 6 | Master's Vest of Magic (10246, suffix 990589) | 27.2 |  |  |  | 27.2 | 26.2 | 27.2 | top, guide |  |
| 7 | Master's Robe of Magic (10254, suffix 990589) | 27.2 |  |  |  | 27.2 | 26.2 | 27.2 | top |  |
| 8 | Eternal Chestguard of Magic (14328, suffix 990589) | 27.2 |  |  |  | 27.2 | 26.2 | 27.2 | top |  |
| 9 | Eternal Wraps of Magic (14336, suffix 990589) | 27.2 |  |  |  | 27.2 | 26.2 | 27.2 | top |  |
| 10 | Vest of Unshackled Beasts (278541) | 26.4 |  |  |  | 26.4 | 25.9 | 26.4 | top |  |
| 11 | High Councillor's Tunic of Magic (10135, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 12 | High Councillor's Robe of Magic (10143, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 13 | Resplendent Tunic of Magic (14318, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 14 | Resplendent Robes of Magic (14326, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 15 | Elegant Robes of Magic (10215, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 16 | Elegant Tunic of Magic (10218, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 17 | Celestial Tunic of Magic (14308, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 18 | Celestial Silk Robes of Magic (14317, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 19 | Robe of Everlasting Night (18385) | 25.2 |  |  |  | 25.2 | 24.5 | 25.2 | top, guide |  |
| 22 | Bonecaster's Shroud of Magic (14303, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 23 | Bonecaster's Vest of Magic (14306, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 24 | Deathmist Robe (226906) | 20.3 |  |  | 3.3 | 23.6 | 23.2 | 23.6 | top |  |
| 33 | The Postmaster's Tunic (13388) | 20.0 |  |  | 2.4 | 22.4 | 22.0 | 22.4 | guide |  |
| 34 | Robes of Fiery Devastation (279266) | 22.1 |  |  |  | 22.1 | 21.7 | 22.1 | guide |  |
| 37 | Magister's Robes (16688) | 16.5 |  |  | 4.8 | 21.3 | 21.3 | 21.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Necropile Robe (14626) | 16.4 |  |  | 4.6 | 21.1 | 20.6 | 21.1 | guide |  |
| 39 | Robes of the Royal Crown (11924) | 20.9 |  |  |  | 20.9 | 20.3 | 20.9 | guide |  |
| 48 | Luxurious Smoking Jacket (276394) | 17.4 |  |  |  | 17.4 | 17.1 | 17.4 | guide |  |
| 49 | Devout Robe (16690) | 12.5 |  |  | 4.8 | 17.3 | 17.2 | 17.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Dreadmist Robe (16700) | 9.6 |  |  | 4.8 | 14.4 | 14.4 | 14.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Robe of Winter Night (14136) | 9.8 |  |  |  | 9.8 | 9.9 | 9.8 | guide |  |
| 73 | Ironweave Robe (22301) | 7.6 |  |  |  | 7.6 | 7.6 | 7.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 75 | Felcloth Robe (14106) | 6.9 |  |  |  | 6.9 | 6.8 | 6.9 | guide |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (34 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 20.8 |  |  |  | 20.8 | 28.7 | 20.8 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19595) | 20.2 |  |  |  | 20.2 | 19.6 | 20.2 | top, guide |  |
| 3 | Dryad's Wrist Bindings (19596) | 18.1 |  |  |  | 18.1 | 17.5 | 18.1 | top |  |
| 4 | Moonwake Bands (278210) | 15.6 |  |  |  | 15.6 | 15.1 | 15.6 | top |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 8 | Deathmist Bracers (226907) | 9.8 |  |  | 3.3 | 13.1 | 13.0 | 13.1 | top, guide |  |
| 9 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 10 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 11 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top, guide |  |
| 12 | Shackles of Lost Sisters (278505) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 13 | Resplendent Bracelets of Magic (14320, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 14 | Necropile Cuffs (14629) | 7.9 |  |  | 4.6 | 12.6 | 12.5 | 12.6 | top, guide |  |
| 15 | Sublime Wristguards (18497) | 12.5 |  |  |  | 12.5 | 12.2 | 12.5 | top, guide |  |
| 16 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | top |  |
| 17 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 18 | Mystical Bracers of Magic (10173, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 19 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 20 | Dreadmist Bracers (16703) | 7.1 |  |  | 4.8 | 11.9 | 11.9 | 11.9 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Runecloth Cuffs (254123) | 10.9 |  |  |  | 10.9 | 10.7 | 10.9 | guide |  |
| 24 | Devout Bracers (16697) | 6.0 |  |  | 4.8 | 10.8 | 10.7 | 10.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Magister's Bindings (16683) | 5.8 |  |  | 4.8 | 10.6 | 10.7 | 10.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cultist's Cuffs (284104) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | guide |  |
| 27 | Netherflame Cuffs (254065) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | guide |  |
| 29 | Manacle Cuffs (11962) | 8.7 |  |  |  | 8.7 | 8.8 | 8.7 | guide |  |
| 32 | Nethergeld Cuffs (254061) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | guide |  |
| 33 | Funeral Cuffs (12626) | 7.7 |  |  |  | 7.7 | 7.8 | 7.7 | guide |  |
| 35 | Earthenweave Cuffs (254131) | 7.3 |  |  |  | 7.3 | 6.9 | 7.3 | guide |  |
| 36 | Wyrmthalak's Shackles (13958) | 6.9 |  |  |  | 6.9 | 6.6 | 6.9 | guide |  |
| 38 | Ironweave Bracers (22313) | 2.2 |  |  |  | 2.2 | 6.7 | 2.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 39 | Aristocratic Cuffs (12546) | 6.3 |  |  |  | 6.3 | 6.4 | 6.3 | guide |  |
| 41 | Netherpearl Cuffs (254067) | 4.6 |  |  |  | 4.6 | 4.6 | 4.6 | guide |  |
| 43 | Magiskull Cuffs (13107) | 3.8 |  |  |  | 3.8 | 4.1 | 3.8 | guide |  |

## hands (30 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deathmist Wraps (226911) | 13.8 |  |  | 3.3 | 17.1 | 25.7 | 17.1 | top, guide |  |
| 2 | Demonheart Gloves (280888) | 20.4 |  |  | 5.2 | 25.7 | 25.5 | 25.7 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 3 | Sandworm Skin Gloves (20716) | 23.0 |  |  |  | 23.0 | 22.2 | 23.0 | top |  |
| 4 | Inferno Gloves (18408) | 22.3 |  |  |  | 22.3 | 21.4 | 22.3 | top, guide |  |
| 5 | Hands of Power (13253) | 21.0 |  |  |  | 21.0 | 20.3 | 21.0 | top, guide |  |
| 6 | Master's Gloves of Magic (10251, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.2 | 20.0 | top, guide |  |
| 7 | Eternal Gloves of Magic (14333, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.2 | 20.0 | top |  |
| 8 | Demonheart Gloves (273941) | 19.2 |  |  |  | 19.2 | 19.0 | 19.2 | top |  |
| 9 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top |  |
| 9 | High Councillor's Gloves of Magic (10140, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 10 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 11 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 12 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 13 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 14 | Compound Gloves (287018) | 9.4 |  |  |  | 9.4 | 17.9 | 9.4 | top |  |
| 15 | Earth Warder's Gloves (21318) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top, guide |  |
| 16 | Dreadmist Wraps (16705) | 3.6 |  |  | 4.8 | 8.4 | 17.2 | 8.4 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Councillor's Gloves of Magic (10099, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 18 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 19 | Gloves of Flourishing Grace (278407) | 16.3 |  |  |  | 16.3 | 16.2 | 16.3 | top |  |
| 20 | Mana Shaping Handwraps (22256) | 16.1 |  |  |  | 16.1 | 15.7 | 16.1 | top, guide |  |
| 21 | Mystical Gloves of Magic (10176, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 22 | Desert Bloom Gloves (20717) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 27 | Magister's Gloves (16684) | 10.1 |  |  | 4.8 | 14.9 | 14.7 | 14.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Raider Handwraps (272097) | 12.6 |  |  |  | 12.6 | 12.8 | 12.6 | guide |  |
| 30 | Devout Gloves (16692) | 7.9 |  |  | 4.8 | 12.7 | 12.5 | 12.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Black Gloves (254101) | 6.6 |  |  |  | 6.6 | 6.6 | 6.6 | guide |  |
| 53 | Ironweave Gloves (22304) | 6.5 |  |  |  | 6.5 | 6.5 | 6.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 54 | Felcloth Gloves (18407) | 6.4 |  |  |  | 6.4 | 6.3 | 6.4 | guide |  |
| 58 | Gloves of Shadowy Mist (18306) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | guide |  |

## waist (33 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 24.6 |  |  |  | 24.6 | 33.0 | 24.6 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 25.2 |  |  |  | 25.2 | 24.8 | 25.2 | top, guide |  |
| 3 | Webwoven Sash (278659) | 13.2 |  |  |  | 13.2 | 21.3 | 13.2 | top, guide |  |
| 4 | Ban'thok Sash (11662) | 12.1 |  |  |  | 12.1 | 20.7 | 12.1 | top, guide |  |
| 5 | Magician's Cord (272393) | 20.7 |  |  |  | 20.7 | 20.5 | 20.7 | top, guide |  |
| 6 | Defiler's Cloth Girdle (20163) | 18.2 |  |  | 1.9 | 20.1 | 19.8 | 20.1 | top, guide |  |
| 7 | Belt of Restorative Gales (278272) | 19.4 |  |  |  | 19.4 | 18.9 | 19.4 | top |  |
| 8 | Deathmist Belt (226905) | 15.9 |  |  | 3.3 | 19.2 | 18.8 | 19.2 | top, guide |  |
| 9 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top |  |
| 9 | Master's Belt of Magic (10255, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 10 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 18.5 |  |  |  | 18.5 | 17.7 | 18.5 | top |  |
| 10 | Eternal Cord of Magic (14337, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 11 | High Councillor's Sash of Magic (10144, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top, guide |  |
| 12 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 13 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 14 | Dreadmist Belt (16702) | 12.5 |  |  | 4.8 | 17.3 | 17.1 | 17.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Frostwolf Cloth Belt (19090) | 16.9 |  |  |  | 16.9 | 16.5 | 16.9 | top, guide |  |
| 16 | Bonecaster's Belt of Magic (14304, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 17 | Celestial Belt of Magic (14309, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 18 | Magister's Belt (16685) | 11.4 |  |  | 4.8 | 16.2 | 16.3 | 16.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Councillor's Sash of Magic (10103, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 20 | Mystical Belt of Magic (10180, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 21 | Opulent Belt of Magic (14286, suffix 990400) | 15.2 |  |  |  | 15.2 | 14.6 | 15.2 | top |  |
| 22 | Arachnidian Girdle of Magic (14289, suffix 990400) | 15.2 |  |  |  | 15.2 | 14.6 | 15.2 | top |  |
| 24 | Dustfeather Sash (12589) | 14.7 |  |  |  | 14.7 | 14.5 | 14.7 | guide |  |
| 27 | Valconian Sash (12083) | 13.9 |  |  |  | 13.9 | 13.3 | 13.9 | guide |  |
| 28 | Satyrmane Sash (17755) | 13.6 |  |  |  | 13.6 | 13.3 | 13.6 | guide |  |
| 29 | Thuzadin Sash (18740) | 13.5 |  |  |  | 13.5 | 13.2 | 13.5 | guide |  |
| 31 | Oddly Magical Belt (18475) | 13.3 |  |  |  | 13.3 | 12.8 | 13.3 | guide |  |
| 32 | Devout Belt (16696) | 8.3 |  |  | 4.8 | 13.1 | 13.2 | 13.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Wisdom of the Timbermaw (19047) | 12.5 |  |  |  | 12.5 | 12.3 | 12.5 | guide |  |
| 48 | Ironweave Belt (22306) | 6.5 |  |  |  | 6.5 | 6.5 | 6.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 49 | Black Waistcord (254087) | 5.8 |  |  |  | 5.8 | 5.9 | 5.8 | guide |  |

## legs (32 of 406 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Leggings (280886) | 22.6 |  |  | 5.2 | 27.9 | 38.0 | 27.9 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Wildweave Pants (278389) | 26.3 |  |  |  | 26.3 | 34.7 | 26.3 | top, guide |  |
| 3 | Demonheart Leggings (273940) | 21.5 |  |  |  | 21.5 | 30.8 | 21.5 | top |  |
| 4 | Moonscribe Trousers (278520) | 28.8 |  |  |  | 28.8 | 28.4 | 28.8 | top |  |
| 5 | Deathmist Leggings (226910) | 16.6 |  |  | 3.3 | 19.9 | 28.6 | 19.9 | top, guide |  |
| 6 | Outrider's Silk Leggings (22747) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top, guide |  |
| 7 | Skyshroud Leggings (13170) | 27.0 |  |  |  | 27.0 | 26.2 | 27.0 | top, guide |  |
| 8 | High Councillor's Pants of Magic (10141, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top, guide |  |
| 9 | Master's Leggings of Magic (10252, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 10 | Eternal Sarong of Magic (14334, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 11 | Elegant Leggings of Magic (10217, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 12 | Dreadspun Legwraps (278934) | 24.8 |  |  |  | 24.8 | 24.0 | 24.8 | top |  |
| 13 | Celestial Kilt of Magic (14315, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 14 | Resplendent Sarong of Magic (14324, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 15 | Magister's Leggings (16687) | 11.1 |  |  | 4.8 | 15.9 | 23.6 | 15.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Councillor's Pants of Magic (10101, suffix 990527) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top |  |
| 17 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top |  |
| 18 | Ghostweave Pants (14144) | 22.6 |  |  |  | 22.6 | 21.6 | 22.6 | top, guide |  |
| 19 | Mystical Leggings of Magic (10177, suffix 990298) | 22.4 |  |  |  | 22.4 | 21.6 | 22.4 | top |  |
| 20 | Arachnidian Legguards of Magic (14295, suffix 990298) | 22.4 |  |  |  | 22.4 | 21.6 | 22.4 | top |  |
| 21 | Duskwoven Pants of Magic (10064, suffix 990481) | 21.6 |  |  |  | 21.6 | 20.8 | 21.6 | top |  |
| 22 | Opulent Leggings of Magic (14283, suffix 990481) | 21.6 |  |  |  | 21.6 | 20.8 | 21.6 | top |  |
| 23 | Spellshock Leggings (9484) | 20.9 |  |  |  | 20.9 | 20.3 | 20.9 | guide |  |
| 25 | Spiritshroud Leggings (12965) | 20.5 |  |  |  | 20.5 | 19.9 | 20.5 | guide |  |
| 27 | Dreadmist Leggings (16699) | 15.0 |  |  | 4.8 | 19.8 | 19.4 | 19.8 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Threadbare Trousers (18346) | 19.1 |  |  |  | 19.1 | 18.4 | 19.1 | guide |  |
| 31 | The Postmaster's Trousers (13389) | 16.4 |  |  | 2.4 | 18.8 | 18.5 | 18.8 | guide |  |
| 33 | Devout Skirt (16694) | 12.0 |  |  | 4.8 | 16.8 | 16.6 | 16.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Necropile Leggings (14632) | 12.1 |  |  | 4.6 | 16.7 | 16.5 | 16.7 | guide |  |
| 43 | Ironweave Pants (22303) | 4.1 |  |  |  | 4.1 | 13.1 | 4.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 53 | Leggings of Torment (22342) | 10.2 |  |  |  | 10.2 | 10.3 | 10.2 | guide |  |
| 59 | Felcloth Pants (14107) | 7.3 |  |  |  | 7.3 | 7.4 | 7.3 | guide |  |

## feet (33 of 366 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Boots (280889) | 18.6 |  |  | 5.2 | 23.8 | 23.5 | 23.8 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Master's Boots of Magic (10247, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.2 | 20.0 | top, current | yes |
| 3 | Omnicast Boots (11822) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top, guide |  |
| 4 | Necropile Boots (14631) | 13.9 |  |  | 4.6 | 18.5 | 18.1 | 18.5 | top, guide |  |
| 5 | High Councillor's Boots of Magic (10137, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 6 | Eternal Boots of Magic (14329, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 7 | Fire Striders (13369) | 18.4 |  |  |  | 18.4 | 17.5 | 18.4 | top, guide |  |
| 8 | Venomspew Footpads (275606) | 18.3 |  |  |  | 18.3 | 17.6 | 18.3 | top, guide |  |
| 9 | Shriekstep Slippers (278463) | 7.8 |  |  |  | 7.8 | 18.2 | 7.8 | top, guide |  |
| 10 | Dragonrider Boots (18102) | 18.0 |  |  |  | 18.0 | 17.6 | 18.0 | top, guide |  |
| 11 | Elegant Boots of Magic (10211, suffix 990392) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top |  |
| 12 | Celestial Slippers of Magic (14310, suffix 990392) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top |  |
| 13 | Resplendent Boots of Magic (14319, suffix 990392) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top |  |
| 14 | Deathmist Sandals (226908) | 14.3 |  |  | 3.3 | 17.6 | 17.3 | 17.6 | top, guide |  |
| 15 | Demonheart Boots (273943) | 17.5 |  |  |  | 17.5 | 17.2 | 17.5 | top |  |
| 16 | Footwraps of the Fallen Watch (278254) | 17.2 |  |  |  | 17.2 | 16.5 | 17.2 | top |  |
| 17 | Councillor's Boots of Magic (10095, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 18 | Magister's Boots (16682) | 11.6 |  |  | 4.8 | 16.4 | 16.2 | 16.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Kayser's Boots of Precision (22231) | 7.4 |  |  |  | 7.4 | 16.4 | 7.4 | top, guide |  |
| 20 | Mystical Boots of Magic (10179, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 21 | Bonecaster's Boots of Magic (14299, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 24 | Arachnidian Footpads of Magic (14290, suffix 990400) | 15.2 |  |  |  | 15.2 | 14.6 | 15.2 | top |  |
| 25 | Dreadmist Sandals (16704) | 10.2 |  |  | 4.8 | 15.0 | 14.7 | 15.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Fiery Sandals (254111) | 14.8 |  |  |  | 14.8 | 14.3 | 14.8 | guide |  |
| 28 | Ghostweave Boots (254129) | 14.0 |  |  |  | 14.0 | 13.3 | 14.0 | guide |  |
| 29 | Defiler's Cloth Boots (20159) | 11.9 |  |  | 1.9 | 13.9 | 13.6 | 13.9 | guide |  |
| 30 | The Postmaster's Treads (13391) | 11.4 |  |  | 2.4 | 13.8 | 13.7 | 13.8 | guide |  |
| 33 | Ironweave Boots (22311) | 3.0 |  |  |  | 3.0 | 12.0 | 3.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 34 | Devout Sandals (16691) | 7.1 |  |  | 4.8 | 12.0 | 11.8 | 12.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ogreseer Tower Boots (13282) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | guide |  |
| 52 | Stormcloth Boots (10039) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | guide: set not in the sim |  |
| 53 | Maleki's Footwraps (18735) | 6.2 |  |  |  | 6.2 | 6.3 | 6.2 | guide |  |
| 54 | Black Sandals (254113) | 6.0 |  |  |  | 6.0 | 6.1 | 6.0 | guide |  |

## finger (31 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 11.8 |  |  |  | 11.8 | 22.0 | 11.8 | top, current | yes |
| 2 | Warden's Signet of Brilliance (275982) | 19.6 |  |  |  | 19.6 | 19.0 | 19.6 | top, guide |  |
| 3 | Rune Band of Wizardry (22339) | 10.7 |  |  |  | 10.7 | 19.1 | 10.7 | top, guide |  |
| 4 | Channeler's Ring (272406) | 10.1 |  |  |  | 10.1 | 18.9 | 10.1 | top, guide |  |
| 5 | Eye of Orgrimmar (12545) | 18.2 |  |  |  | 18.2 | 17.7 | 18.2 | top, current | yes |
| 6 | Watcher's Signet of Brilliance (275977) | 17.9 |  |  |  | 17.9 | 17.4 | 17.9 | top, guide |  |
| 7 | Flaming Band of Intellect (12926, suffix 176) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | top, guide |  |
| 8 | Maiden's Circle (13001) | 16.4 |  |  |  | 16.4 | 15.9 | 16.4 | top, guide |  |
| 9 | Ring of Violet Diamonds (278921) | 15.2 |  |  |  | 15.2 | 14.6 | 15.2 | top |  |
| 10 | Jereman's Bauble (275738) | 14.9 |  |  |  | 14.9 | 14.6 | 14.9 | top, guide |  |
| 11 | Band of the Damned (276073) | 14.8 |  |  |  | 14.8 | 14.5 | 14.8 | top, guide |  |
| 12 | The Postmaster's Seal (13392) | 12.3 |  |  | 2.4 | 14.7 | 14.3 | 14.7 | top, guide |  |
| 13 | Don Julio's Band (19325) | 5.9 |  |  |  | 5.9 | 14.7 | 5.9 | top, guide |  |
| 14 | Don Mauricio's Band of Domination (22433) | 14.7 |  |  |  | 14.7 | 14.3 | 14.7 | top, guide |  |
| 15 | Dragonslayer's Signet (18403) | 13.8 |  |  |  | 13.8 | 13.7 | 13.8 | top |  |
| 16 | Tracker's Signet of Brilliance (275973) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top, guide |  |
| 17 | Gloomrunner's Ring (278426) | 0.5 |  |  |  | 0.5 | 13.8 | 0.5 | top, guide |  |
| 18 | Ring of Feral Hunger (279512) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top |  |
| 19 | Astraea's Promise (278498) | 12.5 |  |  |  | 12.5 | 11.9 | 12.5 | top |  |
| 20 | Advisor's Ring (19518) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | top, guide |  |
| 21 | Votive Ring (278519) | 12.3 |  |  |  | 12.3 | 11.9 | 12.3 | top |  |
| 22 | Initiate's Signet of Brilliance (275969) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top, guide |  |
| 23 | Blood of the Martyr (17045) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top, guide |  |
| 24 | Deep Rooted Ring (19109) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top |  |
| 25 | Ring of Demonic Guile (18314) | 2.9 |  |  |  | 2.9 | 11.8 | 2.9 | guide |  |
| 27 | Don Rodrigo's Band (21563) | 11.6 |  |  |  | 11.6 | 11.3 | 11.6 | guide |  |
| 42 | Blessed Band of Light (272407) | 9.1 |  |  |  | 9.1 | 8.7 | 9.1 | guide |  |
| 46 | Runed Ring of Intellect (862, suffix 214) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | guide |  |
| 82 | Signet of the Soulless Rider (284102) | 0.8 |  |  |  | 0.8 | 5.1 | 0.8 | unvalued: set not in the sim |  |
| 138 | Band of the Better Half (284716) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: set not in the sim |  |
| 156 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Weakness Analyzer (272438) | 14.4 | 2.1 |  |  | 16.5 | 16.0 | 16.5 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.4 |  |  | 16.4 | 16.4 | 16.4 | top, current | yes |
| 3 | Royal Seal of Eldre'Thalas (18467) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 4 | Blackhand's Breadth (13965) | 5.5 | 6.7 |  |  | 12.1 | 12.1 | 12.1 | top |  |
| 5 | Briarwood Reed (12930) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top, guide |  |
| 6 | Prism of Duality (278304) | 0.0 |  |  |  | 0.0 | 10.6 | 0.0 | top, guide |  |
| 7 | Pimgib's Collar (18354) | 10.5 |  |  |  | 10.5 | 9.7 | 10.5 | top, guide |  |
| 8 | Draconic Infused Emblem (22268) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | top, guide |  |
| 9 | Jewel of the Guard Captain (270225) | 9.1 |  |  |  | 9.1 | 8.9 | 9.1 | top |  |
| 10 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 8.8 | 0.0 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top |  |
| 12 | Second Wind (11819) | 4.0 | 4.8 |  |  | 8.8 | 8.6 | 8.8 | top, guide |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | top, guide |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 15 | Bolt's Charged Eyeball (280032) | 0.0 | 7.4 |  |  | 7.4 | 7.4 | 7.4 | top |  |
| 16 | Infernal Lasso (219345) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top, unvalued: unmodelled use |  |
| 17 | Rune of the Guard Captain (19120) | 0.0 |  |  |  | 0.0 | 6.2 | 0.0 | top, guide |  |
| 18 | Eye of the Beast (13968) | 5.5 | 0.4 |  |  | 5.9 | 5.9 | 5.9 | top, guide |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 20 | Serenity Field (272439) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top |  |
| 21 | Smokey's Lighter (13171) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 22 | Uther's Strength (11302) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 23 | Burst of Knowledge (11832) | 1.6 | 3.0 |  |  | 4.6 | 4.3 | 4.6 | top |  |
| 24 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 4.4 | 0.0 | unvalued: unmodelled use |  |
| 33 | Ankh of Life (1713) | 1.1 |  |  |  | 1.1 | 0.9 | 1.1 | unvalued: unmodelled use |  |
| 36 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 37 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 39 | Seed of Eternity (278208) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 43 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (40 of 612 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20220) | 85.2 |  |  |  | 85.2 | 82.7 | 85.2 | top, top two-hand, guide |  |
| 2 | Soulrip Staff (278229) | 82.0 |  |  |  | 82.0 | 78.9 | 82.0 | top, top two-hand |  |
| 3 | Astralthorn Dagger (278454) | 81.4 |  |  |  | 81.4 | 78.2 | 81.4 | top, top one-hand |  |
| 4 | Eventide Blade (278221) | 81.1 |  |  |  | 81.1 | 78.2 | 81.1 | top, top one-hand, guide |  |
| 5 | Dream's Divide (279513) | 74.8 |  |  |  | 74.8 | 80.9 | 74.8 | top, top one-hand, current | yes |
| 6 | Headmaster's Charge (13937) | 75.0 | 1.8 |  |  | 76.8 | 73.8 | 76.8 | top, top two-hand, guide |  |
| 7 | Elemental Mage Staff (944) | 76.7 |  |  |  | 76.7 | 73.7 | 76.7 | top, top two-hand, guide |  |
| 8 | Mindfang (20214) | 76.3 |  |  |  | 76.3 | 73.5 | 76.3 | top, top one-hand, guide |  |
| 9 | Nanaya's Control Spire (280023) | 70.1 |  |  |  | 70.1 | 67.6 | 70.1 | top, top two-hand |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 62.9 |  |  |  | 62.9 | 69.8 | 62.9 | top, top two-hand, guide |  |
| 11 | Staff of Sorrow (280082) | 57.8 |  |  |  | 57.8 | 69.1 | 57.8 | top, top two-hand, guide |  |
| 12 | Rod of the Ogre Magi (18534) | 68.8 |  |  |  | 68.8 | 66.8 | 68.8 | top, top two-hand, guide |  |
| 13 | Stoneflower Staff (18353) | 66.5 |  |  |  | 66.5 | 64.7 | 66.5 | top, top two-hand, guide |  |
| 14 | Whiteout Staff (19101) | 65.5 |  |  |  | 65.5 | 63.5 | 65.5 | top, top two-hand, guide |  |
| 15 | Witchblade (13964) | 64.1 |  |  |  | 64.1 | 61.7 | 64.1 | top, top one-hand, guide |  |
| 16 | Trindlehaven Staff (13161) | 63.0 |  |  |  | 63.0 | 60.9 | 63.0 | top, top two-hand, guide |  |
| 17 | Darkspear Insurgent's Spellblade (272083) | 60.7 |  |  |  | 60.7 | 58.6 | 60.7 | top, top one-hand, guide |  |
| 18 | Dancing Sliver (15854) | 59.5 |  |  |  | 59.5 | 57.3 | 59.5 | top |  |
| 19 | Grove Subjugator's Blade (287034) | 59.3 |  |  |  | 59.3 | 57.3 | 59.3 | top, top one-hand, guide |  |
| 20 | Wisepaw Totem (274420) | 58.4 |  |  |  | 58.4 | 56.7 | 58.4 | top |  |
| 21 | Mind Carver (18396) | 57.7 |  |  |  | 57.7 | 55.4 | 57.7 | top one-hand, guide |  |
| 22 | Blade of Necromancy (22332) | 57.7 |  |  |  | 57.7 | 55.4 | 57.7 | top one-hand |  |
| 23 | Blade of Eternal Darkness (17780) | 49.7 | 7.6 |  |  | 57.3 | 55.3 | 57.3 | top one-hand, guide |  |
| 26 | Spire of the Stoneshaper (12532) | 55.6 |  |  |  | 55.6 | 53.8 | 55.6 | unvalued: unmodelled use |  |
| 28 | Arbiter's Blade (11784) | 49.4 |  |  |  | 49.4 | 53.8 | 49.4 | guide |  |
| 29 | Inventor's Focal Sword (17719) | 53.5 |  |  |  | 53.5 | 51.7 | 53.5 | guide |  |
| 37 | Holy War Sword of Magic (15221, suffix 990634) | 48.2 |  |  |  | 48.2 | 46.6 | 48.2 | guide |  |
| 42 | Solstice Staff of Magic (15278, suffix 990713) | 47.1 |  |  |  | 47.1 | 45.9 | 47.1 | guide |  |
| 77 | Blade of the New Moon (18372) | 16.7 |  |  |  | 16.7 | 16.5 | 16.7 | guide |  |
| 82 | Ironwood Blade (279259) | 0.5 |  |  |  | 0.5 | 9.3 | 0.5 | guide |  |
| 127 | Blade of Senseless Slaughter (284101) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | unvalued: set not in the sim |  |
| 134 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 136 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 140 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 141 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 144 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 145 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 149 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 173 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 189 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 541 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top, current | yes |
| 2 | Tome of Fiery Arcana (19311) | 22.9 |  |  |  | 22.9 | 21.8 | 22.9 | top, guide |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top, unvalued: unmodelled use |  |
| 4 | Spirit of Aquementas (11904) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 16.6 |  |  |  | 16.6 | 16.3 | 16.6 | top, guide |  |
| 6 | Tome of the Lost (22253) | 16.2 |  |  |  | 16.2 | 15.7 | 16.2 | top, guide |  |
| 7 | High Councillor's Scepter of Magic (15941, suffix 990400) | 15.2 |  |  |  | 15.2 | 14.6 | 15.2 | top, guide |  |
| 8 | Master's Rod of Magic (15942, suffix 990400) | 15.2 |  |  |  | 15.2 | 14.6 | 15.2 | top |  |
| 9 | Eternal Rod of Magic (15989, suffix 990400) | 15.2 |  |  |  | 15.2 | 14.6 | 15.2 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 14 | Drakestone of Fiery Wrath (10796, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 15 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 16 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 19 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | top |  |
| 20 | Scepter of Interminable Focus (22329) | 7.8 |  |  |  | 7.8 | 12.3 | 7.8 | top, guide |  |
| 21 | Despair's End (278405) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top, guide |  |
| 27 | Lei of the Lifegiver (19312) | 11.1 |  |  |  | 11.1 | 10.5 | 11.1 | guide |  |
| 41 | Book of the Dead (13353) | 7.3 |  |  |  | 7.3 | 7.3 | 7.3 | guide: unmodelled use |  |
| 45 | Tome of Shadow Force (19309) | 5.9 |  |  |  | 5.9 | 5.9 | 5.9 | guide |  |
| 48 | Globe of D'sak (13261) | 5.1 |  |  |  | 5.1 | 5.2 | 5.1 | guide |  |
| 53 | Tome of Sacrifice (18602) | 2.9 |  |  |  | 2.9 | 2.8 | 2.9 | guide |  |
| 57 | Lapidis Tankard of Tidesippe (4696) | 2.5 |  |  |  | 2.5 | 2.4 | 2.5 | guide: unmodelled use |  |
| 66 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (22 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top, current | yes |
| 2 | Bonecreeper Stylus (13938) | 9.9 |  |  |  | 9.9 | 9.6 | 9.9 | top, guide |  |
| 3 | Ritssyn's Wand of Bad Mojo (22408) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top, guide |  |
| 4 | Lunar Wand of Magic (15283, suffix 990144) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top, guide |  |
| 6 | Sorrow's Reflection (278667) | 8.5 |  |  |  | 8.5 | 8.3 | 8.5 | top |  |
| 7 | Pyric Caduceus (11748) | 8.3 |  |  |  | 8.3 | 7.9 | 8.3 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | top, guide |  |
| 9 | Glowstar Rod of Magic (15281, suffix 990148) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top |  |
| 10 | Dragon Finger of Magic (15282, suffix 990148) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top, guide |  |
| 13 | Ivory Wand of Magic (15279, suffix 990189) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 14 | Wizard's Hand of Magic (15280, suffix 990189) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 15 | Lesser Eternal Wand (249232) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top, guide |  |
| 16 | Wand of Pale Light (278305) | 6.0 |  |  |  | 6.0 | 5.8 | 6.0 | top |  |
| 17 | Torch of Light (279246) | 5.8 |  |  |  | 5.8 | 5.5 | 5.8 | top, guide |  |
| 18 | Satyr's Touch (287036) | 0.4 |  |  |  | 0.4 | 4.8 | 0.4 | top, guide |  |
| 19 | Noxious Shooter (17745) | 4.2 |  |  |  | 4.2 | 4.0 | 4.2 | top, guide |  |
| 20 | Wand of Eternal Light (22254) | 4.1 |  |  |  | 4.1 | 4.0 | 4.1 | top, guide |  |
| 21 | Tidesong Wand (276735) | 3.7 |  |  |  | 3.7 | 3.7 | 3.7 | top, guide |  |
| 23 | Skul's Ghastly Touch (13396) | 2.6 |  |  |  | 2.6 | 2.5 | 2.6 | guide |  |

