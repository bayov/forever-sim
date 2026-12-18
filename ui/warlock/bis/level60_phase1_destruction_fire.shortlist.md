# Shortlist: destruction_fire

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ce90042ee19ad24dc007`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 17.9% (above 16% spell hit).

Final set: spell hit 16.7% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 5.5139, SpellHaste 4.7238, SpellPenetration 1.1890, SpellPower 0.8013, SpellDamage 0.8013, FirePower 0.6185
- below 16% spell hit: Hit 8.9068, Crit 5.5309, SpellHaste 4.6242, SpellPenetration 1.1325, SpellPower 0.7701, SpellDamage 0.7701
- above 16% spell hit: Crit 5.5139, SpellHaste 4.7238, SpellPenetration 1.1890, SpellPower 0.8013, SpellDamage 0.8013, FirePower 0.6185

## head (35 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 26.8 |  |  | 4.2 | 30.9 | 40.4 | 30.9 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Crown of the Hollow Queen (278615) | 31.1 |  |  |  | 31.1 | 39.6 | 31.1 | top |  |
| 3 | Spellweaver's Turban (22267) | 27.4 |  |  |  | 27.4 | 35.3 | 27.4 | top, guide |  |
| 4 | Deathmist Mask (226909) | 20.1 |  |  | 3.3 | 23.4 | 32.6 | 23.4 | top, guide |  |
| 5 | Tempestwing Circlet (278280) | 31.1 |  |  |  | 31.1 | 31.5 | 31.1 | top |  |
| 6 | Nemesis Skullcap (16929) | 30.3 |  |  |  | 30.3 | 29.8 | 30.3 | top |  |
| 7 | Eye of Flame (3075) | 29.3 |  |  |  | 29.3 | 28.5 | 29.3 | top |  |
| 8 | Circlet of Preserved Moments (278940) | 28.4 |  |  |  | 28.4 | 28.4 | 28.4 | top |  |
| 9 | Crimson Felt Hat (18727) | 27.1 |  |  |  | 27.1 | 26.5 | 27.1 | top, guide |  |
| 10 | Master's Hat of Magic (10250, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top, guide |  |
| 11 | Eternal Crown of Magic (14332, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 12 | High Councillor's Circlet of Magic (10139, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 13 | Celestial Crown of Magic (14312, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 14 | Resplendent Circlet of Magic (14322, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 15 | Hood of Twisted Renewal (278247) | 24.5 |  |  |  | 24.5 | 25.2 | 24.5 | top |  |
| 16 | Elegant Circlet of Magic (10219, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 17 | Bonecaster's Crown of Magic (14307, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 18 | Councillor's Circlet of Magic (10097, suffix 990527) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top |  |
| 19 | Dreadmist Mask (16698) | 17.2 |  |  | 4.8 | 22.0 | 22.5 | 22.0 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Mystical Headwrap of Magic (10175, suffix 990298) | 22.4 |  |  |  | 22.4 | 21.6 | 22.4 | top |  |
| 21 | Arachnidian Circlet of Magic (14293, suffix 990298) | 22.4 |  |  |  | 22.4 | 21.6 | 22.4 | top |  |
| 23 | Spellpower Goggles Xtreme Plus (15999) | 21.6 |  |  |  | 21.6 | 20.8 | 21.6 | guide |  |
| 24 | The Postmaster's Band (13390) | 18.1 |  |  | 2.4 | 20.5 | 21.0 | 20.5 | guide |  |
| 26 | Cowl of Dark Ambition (280072) | 20.7 |  |  |  | 20.7 | 20.6 | 20.7 | guide |  |
| 27 | Magister's Crown (16686) | 15.1 |  |  | 4.8 | 19.9 | 20.7 | 19.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Dreamweave Circlet (10041) | 19.7 |  |  |  | 19.7 | 19.5 | 19.7 | guide |  |
| 31 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 17.9 |  |  |  | 17.9 | 17.8 | 17.9 | guide |  |
| 33 | Devout Crown (16693) | 11.9 |  |  | 4.8 | 16.8 | 17.5 | 16.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Mooncloth Circlet (14140) | 15.2 |  |  |  | 15.2 | 14.8 | 15.2 | guide |  |
| 44 | Ironweave Cowl (22302) | 12.7 |  |  |  | 12.7 | 12.9 | 12.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 52 | Felcloth Hood (14111) | 7.5 |  |  |  | 7.5 | 7.8 | 7.5 | guide |  |
| 53 | Brewmancer Nightcap (276877) | 7.4 |  |  |  | 7.4 | 7.6 | 7.4 | guide |  |
| 57 | Crown of Maldazzar (284065) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | guide |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 22.8 |  |  |  | 22.8 | 32.0 | 22.8 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 3 | Orb of the Darkmoon (19426) | 18.6 |  |  |  | 18.6 | 18.0 | 18.6 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 9.1 |  |  |  | 9.1 | 18.0 | 9.1 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 5.8 |  |  |  | 5.8 | 14.7 | 5.8 | top |  |
| 6 | Hunter's Trophy (278980) | 0.4 |  |  |  | 0.4 | 14.7 | 0.4 | top |  |
| 7 | Star of Mystaria (12103) | 2.2 |  |  |  | 2.2 | 14.0 | 2.2 | top, guide |  |
| 8 | Umbrinoth's Heart (278913) | 13.7 |  |  |  | 13.7 | 13.7 | 13.7 | top |  |
| 9 | Lady Maye's Pendant (14558) | 13.0 |  |  |  | 13.0 | 13.3 | 13.0 | top |  |
| 10 | Beads of Ogre Mojo (22149) | 13.1 |  |  |  | 13.1 | 13.1 | 13.1 | top, guide |  |
| 11 | Conqueror's Pendant (270126) | 12.4 |  |  |  | 12.4 | 12.3 | 12.4 | top |  |
| 12 | Whisperchain Amulet (278453) | 12.4 |  |  |  | 12.4 | 12.2 | 12.4 | top |  |
| 13 | Horn of Ve'han (275736) | 0.4 |  |  |  | 0.4 | 12.0 | 0.4 | top |  |
| 14 | Archlight Talisman (15856) | 11.9 |  |  |  | 11.9 | 11.9 | 11.9 | top, guide |  |
| 15 | Skywarden Pendant (278298) | 3.0 |  |  |  | 3.0 | 11.9 | 3.0 | top |  |
| 16 | Demon Worshipper's Necklace (287035) | 11.4 |  |  |  | 11.4 | 11.5 | 11.4 | top, guide |  |
| 17 | Illegible Dogtags (274384) | 11.4 |  |  |  | 11.4 | 11.1 | 11.4 | top, guide |  |
| 18 | Museum Keeper's Chain (281636) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top, guide |  |
| 19 | Emberfury Talisman (12929) | 10.6 |  |  |  | 10.6 | 10.5 | 10.6 | top, guide |  |
| 20 | Everstaring Abomination Eye (284097) | 0.9 |  |  |  | 0.9 | 9.9 | 0.9 | top |  |
| 21 | Animated Chain Necklace (18723) | 9.6 |  |  |  | 9.6 | 9.3 | 9.6 | top |  |
| 22 | Jeweled Amulet of Cainwyn (1443) | 9.1 |  |  |  | 9.1 | 9.6 | 9.1 | top |  |
| 23 | Frost's Whisper Pendant (281281) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | top |  |
| 25 | Courier's Clasp (279833) | 8.9 |  |  |  | 8.9 | 9.1 | 8.9 | top |  |
| 26 | Tempest Talisman (18317) | 8.7 |  |  |  | 8.7 | 8.9 | 8.7 | top, guide |  |
| 29 | Braided Seer Stones (282019) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 50 | Dark Advisor's Pendant (18691) | 5.6 |  |  |  | 5.6 | 5.8 | 5.6 | guide |  |
| 55 | Anastari Heirloom (18728) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | guide |  |
| 67 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 1.6 | 1.5 | unvalued: unmodelled use |  |
| 69 | Lady Alizabeth's Pendant (13002) | 1.4 |  |  |  | 1.4 | 1.5 | 1.4 | guide |  |

## shoulder (37 of 351 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 26.8 |  |  |  | 26.8 | 39.3 | 26.8 | top |  |
| 2 | Demonheart Spaulders (280882) | 21.7 |  |  | 4.2 | 25.9 | 34.8 | 25.9 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 3 | Dreamless Sky Epaulets (278441) | 21.0 |  |  |  | 21.0 | 33.5 | 21.0 | top, guide |  |
| 4 | Demonheart Spaulders (273942) | 18.6 |  |  | 4.2 | 22.8 | 30.8 | 22.8 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 30.1 |  |  |  | 30.1 | 29.8 | 30.1 | top |  |
| 6 | Mantle of the Timbermaw (19050) | 21.7 |  |  |  | 21.7 | 21.7 | 21.7 | top, guide |  |
| 7 | Argent Shoulders (19059) | 20.5 |  |  |  | 20.5 | 19.8 | 20.5 | top, guide |  |
| 8 | Master's Mantle of Magic (10253, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.3 | 20.0 | top, guide |  |
| 9 | Eternal Spaulders of Magic (14335, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.3 | 20.0 | top |  |
| 10 | Spritewing Mantle (278263) | 19.1 |  |  |  | 19.1 | 19.7 | 19.1 | top |  |
| 11 | Burial Shawl (18681) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | top, guide |  |
| 12 | Deathmist Mantle (226912) | 15.7 |  |  | 3.3 | 19.0 | 19.0 | 19.0 | top, guide |  |
| 13 | High Councillor's Mantle of Magic (10142, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 14 | Elegant Mantle of Magic (10210, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 15 | Resplendent Epaulets of Magic (14325, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 16 | Celestial Pauldrons of Magic (14316, suffix 990392) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top |  |
| 17 | Dreadmist Mantle (16701) | 12.3 |  |  | 4.8 | 17.1 | 17.3 | 17.1 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Councillor's Shoulders of Magic (10100, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 19 | Mystical Mantle of Magic (10172, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 20 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 21 | Defiler's Epaulets (20176) | 14.4 |  |  | 2.0 | 16.3 | 16.6 | 16.3 | top, guide |  |
| 22 | Magister's Mantle (16689) | 11.0 |  |  | 4.8 | 15.8 | 16.3 | 15.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Thuzadin Mantle (22412) | 16.0 |  |  |  | 16.0 | 16.2 | 16.0 | top, guide |  |
| 24 | Darkspear Shoulderpads (272103) | 15.5 |  |  |  | 15.5 | 16.1 | 15.5 | guide |  |
| 26 | Necropile Mantle (14633) | 10.7 |  |  | 4.5 | 15.2 | 15.4 | 15.2 | guide |  |
| 27 | Shroud of the Nathrezim (18720) | 14.9 |  |  |  | 14.9 | 15.3 | 14.9 | guide |  |
| 30 | Sunderseer Mantle (13185) | 14.3 |  |  |  | 14.3 | 14.6 | 14.3 | guide |  |
| 31 | Kentic Amice (11624) | 14.5 |  |  |  | 14.5 | 14.5 | 14.5 | guide |  |
| 32 | Rotgrip Mantle (17732) | 14.0 |  |  |  | 14.0 | 14.2 | 14.0 | guide |  |
| 33 | Soulstealer Mantle (13374) | 4.3 |  |  |  | 4.3 | 14.1 | 4.3 | guide |  |
| 35 | Devout Mantle (16695) | 8.2 |  |  | 4.8 | 13.0 | 13.7 | 13.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Ghostweave Mantle (254127) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | guide |  |
| 38 | Runecloth Shoulders (13867) | 12.6 |  |  |  | 12.6 | 12.8 | 12.6 | guide |  |
| 44 | Ironweave Mantle (22305) | 10.1 |  |  |  | 10.1 | 10.1 | 10.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 47 | Deadwalker Mantle (14538) | 6.0 |  |  |  | 6.0 | 6.4 | 6.0 | guide |  |
| 49 | Felcloth Shoulders (14112) | 5.1 |  |  |  | 5.1 | 5.1 | 5.1 | guide |  |
| 59 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (29 of 946 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 19.1 |  |  |  | 19.1 | 27.2 | 19.1 | top | yes |
| 2 | Astral Veil (278539) | 17.6 |  |  |  | 17.6 | 27.1 | 17.6 | top, current |  |
| 3 | Arcanoweave Cloak (272411) | 14.4 |  |  |  | 14.4 | 23.1 | 14.4 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 19.7 |  |  |  | 19.7 | 19.5 | 19.7 | top |  |
| 5 | Cloak of Wild Majesty (280205) | 16.6 |  |  |  | 16.6 | 16.6 | 16.6 | top |  |
| 6 | Eskhandar's Pelt (18204) | 5.9 |  |  |  | 5.9 | 14.8 | 5.9 | top |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 11 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top, guide |  |
| 12 | Hide of the Wild (18510) | 13.5 |  |  |  | 13.5 | 13.4 | 13.5 | top, guide |  |
| 13 | Spritecaster Cape (11623) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top, guide |  |
| 14 | Amplifying Cloak (18350) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top, guide |  |
| 15 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 16 | Mageflame Cloak (13007) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top, guide |  |
| 17 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 18 | Mighty Cloak of Magic (10148, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 19 | Mercurial Cloak of Magic (10159, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 20 | Elegant Cloak of Magic (10212, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 22 | Magnificent Cloak of Magic (15671, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 24 | Shroud of Vitality (278317) | 12.4 |  |  |  | 12.4 | 12.4 | 12.4 | top |  |
| 25 | Shroud of the Exile (15421) | 12.4 |  |  |  | 12.4 | 12.4 | 12.4 | top, guide |  |
| 38 | Frostwolf Advisor's Cloak (19085) | 11.7 |  |  |  | 11.7 | 11.2 | 11.7 | guide |  |
| 39 | Deep Woodlands Cloak (19121) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | guide |  |
| 53 | Cloak of the Cosmos (18389) | 8.7 |  |  |  | 8.7 | 8.9 | 8.7 | guide |  |
| 55 | Cloak of Flames (3475) | 0.0 |  |  |  | 0.0 | 8.9 | 0.0 | guide |  |
| 56 | Fel Cape (279269) | 8.9 |  |  |  | 8.9 | 8.9 | 8.9 | guide |  |
| 57 | Runecloth Cloak (13860) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | guide |  |

## chest (34 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 26.8 |  |  |  | 26.8 | 44.1 | 26.8 | top |  |
| 2 | Demonheart Robes (280883) | 20.0 |  |  | 4.2 | 24.2 | 41.9 | 24.2 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 3 | Robe of the Void (14153) | 39.0 |  |  |  | 39.0 | 37.9 | 39.0 | top, guide: unmodelled use |  |
| 4 | Vest of Unshackled Beasts (278541) | 35.0 |  |  |  | 35.0 | 34.6 | 35.0 | top |  |
| 5 | Robes of Dark Summons (280057) | 17.4 |  |  |  | 17.4 | 32.7 | 17.4 | top, guide |  |
| 6 | Darlissa's Embrace (278964) | 31.9 |  |  |  | 31.9 | 30.6 | 31.9 | top |  |
| 7 | Alanna's Embrace (13314) | 29.1 |  |  |  | 29.1 | 28.8 | 29.1 | top, guide |  |
| 8 | Master's Vest of Magic (10246, suffix 990589) | 27.2 |  |  |  | 27.2 | 26.2 | 27.2 | top, guide |  |
| 9 | Master's Robe of Magic (10254, suffix 990589) | 27.2 |  |  |  | 27.2 | 26.2 | 27.2 | top |  |
| 10 | Eternal Chestguard of Magic (14328, suffix 990589) | 27.2 |  |  |  | 27.2 | 26.2 | 27.2 | top |  |
| 11 | Eternal Wraps of Magic (14336, suffix 990589) | 27.2 |  |  |  | 27.2 | 26.2 | 27.2 | top |  |
| 12 | High Councillor's Tunic of Magic (10135, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 13 | High Councillor's Robe of Magic (10143, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 14 | Resplendent Tunic of Magic (14318, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 15 | Resplendent Robes of Magic (14326, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 16 | Elegant Robes of Magic (10215, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 17 | Elegant Tunic of Magic (10218, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 18 | Celestial Tunic of Magic (14308, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 19 | Celestial Silk Robes of Magic (14317, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 20 | Robe of Everlasting Night (18385) | 25.0 |  |  |  | 25.0 | 24.6 | 25.0 | top, guide |  |
| 23 | Bonecaster's Shroud of Magic (14303, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 25 | Deathmist Robe (226906) | 19.8 |  |  | 3.3 | 23.1 | 23.4 | 23.1 | set partner |  |
| 34 | The Postmaster's Tunic (13388) | 19.6 |  |  | 2.4 | 22.0 | 22.2 | 22.0 | guide |  |
| 35 | Robes of Fiery Devastation (279266) | 21.9 |  |  |  | 21.9 | 22.0 | 21.9 | guide |  |
| 38 | Magister's Robes (16688) | 16.1 |  |  | 4.8 | 20.9 | 21.6 | 20.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Necropile Robe (14626) | 16.1 |  |  | 4.5 | 20.6 | 20.6 | 20.6 | guide |  |
| 44 | Robes of the Royal Crown (11924) | 20.6 |  |  |  | 20.6 | 20.4 | 20.6 | guide |  |
| 50 | Devout Robe (16690) | 11.9 |  |  | 4.8 | 16.8 | 17.5 | 16.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Luxurious Smoking Jacket (276394) | 17.2 |  |  |  | 17.2 | 17.3 | 17.2 | guide |  |
| 58 | Dreadmist Robe (16700) | 9.2 |  |  | 4.8 | 14.0 | 14.7 | 14.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Robe of Winter Night (14136) | 9.7 |  |  |  | 9.7 | 10.1 | 9.7 | guide |  |
| 74 | Ironweave Robe (22301) | 7.5 |  |  |  | 7.5 | 7.8 | 7.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 76 | Felcloth Robe (14106) | 6.9 |  |  |  | 6.9 | 6.8 | 6.9 | guide |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 20.8 |  |  |  | 20.8 | 28.7 | 20.8 | top, current | yes |
| 2 | Moonwake Bands (278210) | 13.3 |  |  |  | 13.3 | 21.8 | 13.3 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 20.0 |  |  |  | 20.0 | 19.7 | 20.0 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19596) | 17.9 |  |  |  | 17.9 | 17.5 | 17.9 | top |  |
| 5 | Bracers of the Unmade King (280208) | 16.7 |  |  |  | 16.7 | 16.5 | 16.7 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 7 | Master's Bracers of Magic (10248, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top |  |
| 9 | Deathmist Bracers (226907) | 9.6 |  |  | 3.3 | 12.9 | 13.1 | 12.9 | top, guide |  |
| 10 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 11 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 12 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top, guide |  |
| 13 | Resplendent Bracelets of Magic (14320, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.3 | 12.8 | top |  |
| 14 | Shackles of Lost Sisters (278505) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | top |  |
| 15 | Necropile Cuffs (14629) | 7.7 |  |  | 4.5 | 12.3 | 12.5 | 12.3 | top, guide |  |
| 16 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | top |  |
| 17 | Sublime Wristguards (18497) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top, guide |  |
| 18 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top |  |
| 19 | Mystical Bracers of Magic (10173, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top |  |
| 20 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top |  |
| 21 | Dreadmist Bracers (16703) | 6.9 |  |  | 4.8 | 11.7 | 12.0 | 11.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Magister's Bindings (16683) | 5.6 |  |  | 4.8 | 10.4 | 10.8 | 10.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Runecloth Cuffs (254123) | 10.8 |  |  |  | 10.8 | 10.8 | 10.8 | guide |  |
| 26 | Devout Bracers (16697) | 5.8 |  |  | 4.8 | 10.6 | 10.8 | 10.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Cultist's Cuffs (284104) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | guide |  |
| 29 | Netherflame Cuffs (254065) | 10.1 |  |  |  | 10.1 | 10.0 | 10.1 | guide |  |
| 31 | Manacle Cuffs (11962) | 8.6 |  |  |  | 8.6 | 8.9 | 8.6 | guide |  |
| 33 | Funeral Cuffs (12626) | 7.6 |  |  |  | 7.6 | 7.9 | 7.6 | guide |  |
| 35 | Nethergeld Cuffs (254061) | 7.6 |  |  |  | 7.6 | 7.7 | 7.6 | guide |  |
| 36 | Earthenweave Cuffs (254131) | 7.1 |  |  |  | 7.1 | 6.9 | 7.1 | guide |  |
| 37 | Ironweave Bracers (22313) | 2.1 |  |  |  | 2.1 | 6.9 | 2.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 38 | Wyrmthalak's Shackles (13958) | 6.7 |  |  |  | 6.7 | 6.6 | 6.7 | guide |  |
| 40 | Aristocratic Cuffs (12546) | 6.2 |  |  |  | 6.2 | 6.6 | 6.2 | guide |  |
| 42 | Netherpearl Cuffs (254067) | 4.4 |  |  |  | 4.4 | 4.6 | 4.4 | guide |  |
| 44 | Magiskull Cuffs (13107) | 3.6 |  |  |  | 3.6 | 4.2 | 3.6 | guide |  |

## hands (31 of 372 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 31.5 |  |  |  | 31.5 | 31.3 | 31.5 | top | yes |
| 2 | Demonheart Gloves (280888) | 22.2 |  |  | 4.2 | 26.3 | 26.4 | 26.3 | top, current: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Deathmist Wraps (226911) | 13.6 |  |  | 3.3 | 16.9 | 25.9 | 16.9 | top, guide |  |
| 4 | Demonheart Gloves (273941) | 19.1 |  |  | 4.2 | 23.2 | 23.3 | 23.2 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Sandworm Skin Gloves (20716) | 22.9 |  |  |  | 22.9 | 22.3 | 22.9 | top |  |
| 6 | Inferno Gloves (18408) | 22.2 |  |  |  | 22.2 | 21.5 | 22.2 | top, guide |  |
| 7 | Hands of Power (13253) | 20.8 |  |  |  | 20.8 | 20.4 | 20.8 | top, guide |  |
| 8 | Master's Gloves of Magic (10251, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.3 | 20.0 | top, guide |  |
| 9 | Eternal Gloves of Magic (14333, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.3 | 20.0 | top |  |
| 10 | Mirewoven Mitts (278413) | 8.5 |  |  |  | 8.5 | 19.6 | 8.5 | top |  |
| 11 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 18.6 |  |  |  | 18.6 | 17.7 | 18.6 | top |  |
| 11 | High Councillor's Gloves of Magic (10140, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 12 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 13 | Compound Gloves (287018) | 9.4 |  |  |  | 9.4 | 17.9 | 9.4 | top |  |
| 14 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 15 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 16 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 17 | Earth Warder's Gloves (21318) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top, guide |  |
| 18 | Gloves of Flourishing Grace (278407) | 17.2 |  |  |  | 17.2 | 17.4 | 17.2 | top |  |
| 19 | Dreadmist Wraps (16705) | 3.3 |  |  | 4.8 | 8.1 | 17.4 | 8.1 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Councillor's Gloves of Magic (10099, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 21 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 22 | Mystical Gloves of Magic (10176, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 23 | Mana Shaping Handwraps (22256) | 15.9 |  |  |  | 15.9 | 15.8 | 15.9 | top, guide |  |
| 28 | Magister's Gloves (16684) | 9.7 |  |  | 4.8 | 14.5 | 14.9 | 14.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Raider Handwraps (272097) | 12.3 |  |  |  | 12.3 | 13.0 | 12.3 | guide |  |
| 32 | Devout Gloves (16692) | 7.5 |  |  | 4.8 | 12.3 | 12.6 | 12.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Black Gloves (254101) | 6.4 |  |  |  | 6.4 | 6.7 | 6.4 | guide |  |
| 54 | Ironweave Gloves (22304) | 6.4 |  |  |  | 6.4 | 6.6 | 6.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 55 | Felcloth Gloves (18407) | 6.4 |  |  |  | 6.4 | 6.3 | 6.4 | guide |  |
| 59 | Gloves of Shadowy Mist (18306) | 4.8 |  |  |  | 4.8 | 4.8 | 4.8 | guide |  |

## waist (33 of 322 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 24.4 |  |  |  | 24.4 | 33.3 | 24.4 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 25.1 |  |  |  | 25.1 | 25.1 | 25.1 | top, guide |  |
| 3 | Webwoven Sash (278659) | 14.2 |  |  |  | 14.2 | 23.3 | 14.2 | top, guide |  |
| 4 | Cincture of Possession (278428) | 21.4 |  |  |  | 21.4 | 21.2 | 21.4 | top |  |
| 5 | Ban'thok Sash (11662) | 12.0 |  |  |  | 12.0 | 20.9 | 12.0 | top, guide |  |
| 6 | Magician's Cord (272393) | 20.4 |  |  |  | 20.4 | 20.7 | 20.4 | top, guide |  |
| 7 | Defiler's Cloth Girdle (20163) | 18.2 |  |  | 2.0 | 20.1 | 19.9 | 20.1 | top, guide |  |
| 8 | Belt of Restorative Gales (278272) | 20.1 |  |  |  | 20.1 | 20.1 | 20.1 | top |  |
| 9 | Deathmist Belt (226905) | 15.7 |  |  | 3.3 | 18.9 | 19.0 | 18.9 | top, guide |  |
| 10 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 18.6 |  |  |  | 18.6 | 17.7 | 18.6 | top |  |
| 10 | Master's Belt of Magic (10255, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 11 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 18.6 |  |  |  | 18.6 | 17.7 | 18.6 | top |  |
| 11 | Eternal Cord of Magic (14337, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 12 | High Councillor's Sash of Magic (10144, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top, guide |  |
| 13 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 14 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.1 | 17.9 | top |  |
| 15 | Dreadmist Belt (16702) | 12.2 |  |  | 4.8 | 17.0 | 17.2 | 17.0 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Frostwolf Cloth Belt (19090) | 16.8 |  |  |  | 16.8 | 16.6 | 16.8 | top, guide |  |
| 17 | Bonecaster's Belt of Magic (14304, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 18 | Celestial Belt of Magic (14309, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 19 | Magister's Belt (16685) | 11.2 |  |  | 4.8 | 16.0 | 16.5 | 16.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Councillor's Sash of Magic (10103, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 21 | Mystical Belt of Magic (10180, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.4 | 16.0 | top |  |
| 22 | Sash of the Broodmother (278548) | 15.4 |  |  |  | 15.4 | 15.3 | 15.4 | top |  |
| 25 | Dustfeather Sash (12589) | 14.5 |  |  |  | 14.5 | 14.7 | 14.5 | guide |  |
| 28 | Valconian Sash (12083) | 13.9 |  |  |  | 13.9 | 13.3 | 13.9 | guide |  |
| 30 | Satyrmane Sash (17755) | 13.5 |  |  |  | 13.5 | 13.4 | 13.5 | guide |  |
| 31 | Devout Belt (16696) | 8.0 |  |  | 4.8 | 12.8 | 13.4 | 12.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Oddly Magical Belt (18475) | 13.3 |  |  |  | 13.3 | 12.8 | 13.3 | guide |  |
| 33 | Thuzadin Sash (18740) | 13.2 |  |  |  | 13.2 | 13.3 | 13.2 | guide |  |
| 35 | Wisdom of the Timbermaw (19047) | 12.2 |  |  |  | 12.2 | 12.5 | 12.2 | guide |  |
| 48 | Ironweave Belt (22306) | 6.4 |  |  |  | 6.4 | 6.6 | 6.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 49 | Black Waistcord (254087) | 5.7 |  |  |  | 5.7 | 6.0 | 5.7 | guide |  |

## legs (33 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 26.5 |  |  |  | 26.5 | 40.7 | 26.5 | top, guide |  |
| 2 | Demonheart Leggings (280886) | 23.4 |  |  | 4.2 | 27.5 | 39.2 | 27.5 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 3 | Dreadspun Legwraps (278934) | 25.1 |  |  |  | 25.1 | 38.2 | 25.1 | top |  |
| 4 | Moonscribe Trousers (278520) | 27.8 |  |  |  | 27.8 | 37.1 | 27.8 | top |  |
| 5 | Demonheart Leggings (273940) | 21.1 |  |  | 4.2 | 25.3 | 35.2 | 25.3 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 6 | Deathmist Leggings (226910) | 16.4 |  |  | 3.3 | 19.7 | 28.8 | 19.7 | top, guide |  |
| 7 | Outrider's Silk Leggings (22747) | 27.8 |  |  |  | 27.8 | 27.7 | 27.8 | top, guide |  |
| 8 | Skyshroud Leggings (13170) | 26.8 |  |  |  | 26.8 | 26.3 | 26.8 | top, guide |  |
| 9 | High Councillor's Pants of Magic (10141, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top, guide |  |
| 10 | Master's Leggings of Magic (10252, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 11 | Eternal Sarong of Magic (14334, suffix 990558) | 26.4 |  |  |  | 26.4 | 25.4 | 26.4 | top |  |
| 12 | Elegant Leggings of Magic (10217, suffix 990568) | 25.6 |  |  |  | 25.6 | 24.6 | 25.6 | top |  |
| 13 | Celestial Kilt of Magic (14315, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 14 | Resplendent Sarong of Magic (14324, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.1 | 24.0 | top |  |
| 15 | Magister's Leggings (16687) | 10.6 |  |  | 4.8 | 15.4 | 23.8 | 15.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Leggings of Overwhelming Power (279495) | 13.8 |  |  |  | 13.8 | 23.3 | 13.8 | top |  |
| 17 | Councillor's Pants of Magic (10101, suffix 990527) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top |  |
| 18 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top |  |
| 19 | Lucid Slumber Leggings (278448) | 22.4 |  |  |  | 22.4 | 22.5 | 22.4 | top |  |
| 20 | Mystical Leggings of Magic (10177, suffix 990298) | 22.4 |  |  |  | 22.4 | 21.6 | 22.4 | top |  |
| 21 | Arachnidian Legguards of Magic (14295, suffix 990298) | 22.4 |  |  |  | 22.4 | 21.6 | 22.4 | top |  |
| 22 | Ghostweave Pants (14144) | 22.3 |  |  |  | 22.3 | 21.6 | 22.3 | top, guide |  |
| 23 | Legwraps of Gathering Flame (278970) | 21.9 |  |  |  | 21.9 | 22.0 | 21.9 | top |  |
| 27 | Spellshock Leggings (9484) | 20.8 |  |  |  | 20.8 | 20.4 | 20.8 | guide |  |
| 28 | Spiritshroud Leggings (12965) | 20.1 |  |  |  | 20.1 | 20.1 | 20.1 | guide |  |
| 31 | Dreadmist Leggings (16699) | 14.5 |  |  | 4.8 | 19.3 | 19.5 | 19.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Threadbare Trousers (18346) | 19.1 |  |  |  | 19.1 | 18.4 | 19.1 | guide |  |
| 34 | The Postmaster's Trousers (13389) | 15.9 |  |  | 2.4 | 18.3 | 18.7 | 18.3 | guide |  |
| 36 | Devout Skirt (16694) | 11.5 |  |  | 4.8 | 16.3 | 16.7 | 16.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Necropile Leggings (14632) | 11.7 |  |  | 4.5 | 16.2 | 16.6 | 16.2 | guide |  |
| 44 | Ironweave Pants (22303) | 3.9 |  |  |  | 3.9 | 13.3 | 3.9 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 54 | Leggings of Torment (22342) | 10.0 |  |  |  | 10.0 | 10.5 | 10.0 | guide |  |
| 60 | Felcloth Pants (14107) | 7.1 |  |  |  | 7.1 | 7.5 | 7.1 | guide |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Boots (280889) | 19.5 |  |  | 4.2 | 23.6 | 23.6 | 23.6 | top, guide: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Shriekstep Slippers (278463) | 10.3 |  |  |  | 10.3 | 22.5 | 10.3 | top, guide |  |
| 3 | Demonheart Boots (273943) | 17.3 |  |  | 4.2 | 21.5 | 21.5 | 21.5 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Footpads of Final Judgment (278976) | 20.9 |  |  |  | 20.9 | 20.9 | 20.9 | top |  |
| 5 | Master's Boots of Magic (10247, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.3 | 20.0 | top, current |  |
| 6 | Footwraps of the Fallen Watch (278254) | 19.4 |  |  |  | 19.4 | 19.4 | 19.4 | top |  |
| 7 | Omnicast Boots (11822) | 18.7 |  |  |  | 18.7 | 18.5 | 18.7 | top, guide |  |
| 8 | High Councillor's Boots of Magic (10137, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 9 | Eternal Boots of Magic (14329, suffix 990454) | 18.4 |  |  |  | 18.4 | 17.7 | 18.4 | top |  |
| 10 | Fire Striders (13369) | 18.3 |  |  |  | 18.3 | 17.5 | 18.3 | top, guide |  |
| 11 | Venomspew Footpads (275606) | 18.2 |  |  |  | 18.2 | 17.6 | 18.2 | top, guide |  |
| 12 | Necropile Boots (14631) | 13.6 |  |  | 4.5 | 18.1 | 18.1 | 18.1 | top, guide |  |
| 13 | Footwraps of Serenity (278455) | 17.7 |  |  |  | 17.7 | 17.9 | 17.7 | top |  |
| 14 | Dragonrider Boots (18102) | 17.8 |  |  |  | 17.8 | 17.8 | 17.8 | top, guide |  |
| 15 | Elegant Boots of Magic (10211, suffix 990392) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top |  |
| 16 | Celestial Slippers of Magic (14310, suffix 990392) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top |  |
| 17 | Resplendent Boots of Magic (14319, suffix 990392) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | top |  |
| 18 | Deathmist Sandals (226908) | 14.0 |  |  | 3.3 | 17.3 | 17.4 | 17.3 | top, guide |  |
| 19 | Sayaadstep Sandals (278556) | 16.6 |  |  |  | 16.6 | 17.2 | 16.6 | top |  |
| 20 | Councillor's Boots of Magic (10095, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top |  |
| 21 | Kayser's Boots of Precision (22231) | 7.2 |  |  |  | 7.2 | 16.6 | 7.2 | top, guide |  |
| 22 | Magister's Boots (16682) | 11.3 |  |  | 4.8 | 16.1 | 16.4 | 16.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Dreadmist Sandals (16704) | 10.0 |  |  | 4.8 | 14.8 | 14.8 | 14.8 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Fiery Sandals (254111) | 14.7 |  |  |  | 14.7 | 14.4 | 14.7 | guide |  |
| 31 | The Postmaster's Treads (13391) | 11.2 |  |  | 2.4 | 13.6 | 13.8 | 13.6 | guide |  |
| 32 | Defiler's Cloth Boots (20159) | 11.8 |  |  | 2.0 | 13.8 | 13.7 | 13.8 | guide |  |
| 33 | Ghostweave Boots (254129) | 13.8 |  |  |  | 13.8 | 13.3 | 13.8 | guide |  |
| 36 | Ironweave Boots (22311) | 2.8 |  |  |  | 2.8 | 12.1 | 2.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 37 | Devout Sandals (16691) | 6.8 |  |  | 4.8 | 11.6 | 11.9 | 11.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Ogreseer Tower Boots (13282) | 10.7 |  |  |  | 10.7 | 11.0 | 10.7 | guide |  |
| 54 | Stormcloth Boots (10039) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | guide: set not in the sim |  |
| 55 | Maleki's Footwraps (18735) | 6.0 |  |  |  | 6.0 | 6.4 | 6.0 | guide |  |
| 56 | Black Sandals (254113) | 5.9 |  |  |  | 5.9 | 6.2 | 5.9 | guide |  |

## finger (31 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 18.5 |  |  |  | 18.5 | 28.9 | 18.5 | top | yes |
| 2 | Band of the Bound Wyrm (278395) | 12.3 |  |  |  | 12.3 | 23.4 | 12.3 | top, current |  |
| 3 | Warden's Signet of Brilliance (275982) | 19.6 |  |  |  | 19.6 | 19.1 | 19.6 | top, guide | yes |
| 4 | Rune Band of Wizardry (22339) | 10.7 |  |  |  | 10.7 | 19.2 | 10.7 | top, guide |  |
| 5 | Channeler's Ring (272406) | 10.0 |  |  |  | 10.0 | 19.1 | 10.0 | top, guide |  |
| 6 | Eye of Orgrimmar (12545) | 18.2 |  |  |  | 18.2 | 17.8 | 18.2 | top, current |  |
| 7 | Watcher's Signet of Brilliance (275977) | 17.9 |  |  |  | 17.9 | 17.5 | 17.9 | top, guide |  |
| 8 | Ring of Violet Diamonds (278921) | 17.2 |  |  |  | 17.2 | 17.0 | 17.2 | top |  |
| 9 | Flaming Band of Intellect (12926, suffix 176) | 16.8 |  |  |  | 16.8 | 16.5 | 16.8 | top, guide |  |
| 10 | Maiden's Circle (13001) | 16.2 |  |  |  | 16.2 | 16.0 | 16.2 | top, guide |  |
| 11 | Don Julio's Band (19325) | 5.9 |  |  |  | 5.9 | 14.8 | 5.9 | top, guide |  |
| 12 | Don Mauricio's Band of Domination (22433) | 14.7 |  |  |  | 14.7 | 14.4 | 14.7 | top, guide |  |
| 13 | Jereman's Bauble (275738) | 14.7 |  |  |  | 14.7 | 14.7 | 14.7 | top, guide |  |
| 14 | Band of the Damned (276073) | 14.6 |  |  |  | 14.6 | 14.6 | 14.6 | top, guide |  |
| 15 | The Postmaster's Seal (13392) | 12.1 |  |  | 2.4 | 14.5 | 14.3 | 14.5 | top, guide |  |
| 16 | Band of Fallen Ambition (280212) | 0.0 |  |  |  | 0.0 | 14.3 | 0.0 | top |  |
| 17 | Astraea's Promise (278498) | 14.0 |  |  |  | 14.0 | 14.1 | 14.0 | top |  |
| 18 | Dragonslayer's Signet (18403) | 13.7 |  |  |  | 13.7 | 13.9 | 13.7 | top |  |
| 19 | Gloomrunner's Ring (278426) | 0.5 |  |  |  | 0.5 | 13.9 | 0.5 | top, guide |  |
| 20 | Tracker's Signet of Brilliance (275973) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top, guide |  |
| 21 | Nighthunt Signet (278547) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 23 | Ring of Feral Hunger (279512) | 12.9 |  |  |  | 12.9 | 12.8 | 12.9 | top |  |
| 24 | Darkened Apotheosis Signet (280213) | 12.6 |  |  |  | 12.6 | 12.5 | 12.6 | top |  |
| 25 | Advisor's Ring (19518) | 12.2 |  |  |  | 12.2 | 11.8 | 12.2 | top, guide |  |
| 26 | Initiate's Signet of Brilliance (275969) | 12.2 |  |  |  | 12.2 | 11.9 | 12.2 | top, guide |  |
| 28 | Blood of the Martyr (17045) | 12.0 |  |  |  | 12.0 | 12.0 | 12.0 | guide |  |
| 30 | Ring of Demonic Guile (18314) | 2.7 |  |  |  | 2.7 | 12.0 | 2.7 | guide |  |
| 31 | Don Rodrigo's Band (21563) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | guide |  |
| 46 | Blessed Band of Light (272407) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | guide |  |
| 48 | Runed Ring of Intellect (862, suffix 214) | 8.4 |  |  |  | 8.4 | 8.7 | 8.4 | guide |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (60 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Weakness Analyzer (272438) | 14.4 | 2.1 |  |  | 16.6 | 16.0 | 16.6 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.4 |  |  | 16.4 | 16.4 | 16.4 | top, current | yes |
| 3 | Royal Seal of Eldre'Thalas (18467) | 14.4 |  |  |  | 14.4 | 13.9 | 14.4 | top, guide |  |
| 4 | Prism of Duality (278304) | 0.0 | 3.0 |  |  | 3.0 | 13.7 | 3.0 | top, guide |  |
| 5 | Infernal Lasso (219345) | 6.4 | 6.1 |  |  | 12.5 | 12.2 | 12.5 | top |  |
| 6 | Blackhand's Breadth (13965) | 5.5 | 6.7 |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 7 | Briarwood Reed (12930) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top, guide |  |
| 8 | Pimgib's Collar (18354) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | top, guide |  |
| 9 | Jewel of the Guard Captain (270225) | 9.2 |  |  |  | 9.2 | 8.9 | 9.2 | top |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 9.2 |  |  | 9.2 | 9.2 | 9.2 | top, guide |  |
| 11 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 8.9 | 0.0 | top, guide |  |
| 12 | Second Wind (11819) | 4.0 | 4.8 |  |  | 8.8 | 8.7 | 8.8 | top, guide |  |
| 13 | Zarla's Snack Pouch (276744) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top |  |
| 14 | Barov Peasant Caller (14022) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | top, guide |  |
| 16 | Bolt's Charged Eyeball (280032) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 17 | Inverted Stopwatch (278975) | 7.1 |  |  |  | 7.1 | 6.9 | 7.1 | top |  |
| 18 | Rune of the Guard Captain (19120) | 0.0 |  |  |  | 0.0 | 6.2 | 0.0 | top, guide |  |
| 19 | Eye of the Beast (13968) | 5.5 | 0.4 |  |  | 6.0 | 6.0 | 6.0 | top, guide |  |
| 20 | Everlook Pathcarver (274759) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 21 | Serenity Field (272439) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top |  |
| 22 | Smokey's Lighter (13171) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 23 | Uther's Strength (11302) | 4.8 |  |  |  | 4.8 | 4.6 | 4.8 | top |  |
| 24 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 4.5 | 0.0 | unvalued: unmodelled use |  |
| 34 | Ankh of Life (1713) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | unvalued: unmodelled use |  |
| 37 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 38 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 40 | Seed of Eternity (278208) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 45 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 104 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (40 of 615 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 94.4 | 0.9 |  |  | 95.3 | 93.0 | 95.3 | top, top two-hand |  |
| 2 | Parallax (278671) | 94.7 |  |  |  | 94.7 | 92.3 | 94.7 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 85.2 |  |  |  | 85.2 | 83.0 | 85.2 | top, top two-hand, guide |  |
| 4 | Eventide Blade (278221) | 84.0 |  |  |  | 84.0 | 81.0 | 84.0 | top, top one-hand, guide | yes |
| 5 | Astralthorn Dagger (278454) | 82.3 |  |  |  | 82.3 | 79.1 | 82.3 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 73.9 |  |  |  | 73.9 | 80.3 | 73.9 | top, top one-hand, current |  |
| 7 | Headmaster's Charge (13937) | 74.8 | 1.8 |  |  | 76.6 | 73.8 | 76.6 | top, top two-hand, guide |  |
| 8 | Elemental Mage Staff (944) | 76.5 |  |  |  | 76.5 | 74.0 | 76.5 | top, top two-hand, guide |  |
| 9 | Mindfang (20214) | 76.3 |  |  |  | 76.3 | 73.6 | 76.3 | top, top one-hand, guide |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 62.7 |  |  |  | 62.7 | 70.1 | 62.7 | top, top two-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 69.8 |  |  |  | 69.8 | 68.0 | 69.8 | top, top two-hand |  |
| 12 | Staff of Sorrow (280082) | 57.4 |  |  |  | 57.4 | 69.3 | 57.4 | top, top two-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 68.5 |  |  |  | 68.5 | 67.0 | 68.5 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 66.3 |  |  |  | 66.3 | 65.1 | 66.3 | top, top two-hand, guide |  |
| 15 | Whiteout Staff (19101) | 65.2 |  |  |  | 65.2 | 63.8 | 65.2 | top, top two-hand, guide |  |
| 16 | Gallowsbough (278664) | 64.4 |  |  |  | 64.4 | 63.7 | 64.4 | top, top two-hand |  |
| 17 | Witchblade (13964) | 64.0 |  |  |  | 64.0 | 61.8 | 64.0 | top, top one-hand, guide |  |
| 18 | Trindlehaven Staff (13161) | 62.5 |  |  |  | 62.5 | 61.3 | 62.5 | top, guide |  |
| 19 | Darkspear Insurgent's Spellblade (272083) | 60.5 |  |  |  | 60.5 | 58.7 | 60.5 | top, top one-hand, guide |  |
| 20 | Grove Subjugator's Blade (287034) | 59.5 |  |  |  | 59.5 | 57.3 | 59.5 | top, top one-hand, guide |  |
| 21 | Dancing Sliver (15854) | 59.0 |  |  |  | 59.0 | 57.4 | 59.0 | top |  |
| 23 | Mind Carver (18396) | 57.7 |  |  |  | 57.7 | 55.4 | 57.7 | top one-hand, guide |  |
| 24 | Blade of Necromancy (22332) | 57.7 |  |  |  | 57.7 | 55.4 | 57.7 | top one-hand |  |
| 25 | Blade of Eternal Darkness (17780) | 49.7 | 7.9 |  |  | 57.6 | 55.6 | 57.6 | top one-hand, guide |  |
| 27 | Spire of the Stoneshaper (12532) | 55.4 |  |  |  | 55.4 | 54.0 | 55.4 | unvalued: unmodelled use |  |
| 29 | Arbiter's Blade (11784) | 49.4 |  |  |  | 49.4 | 53.9 | 49.4 | guide |  |
| 30 | Inventor's Focal Sword (17719) | 53.6 |  |  |  | 53.6 | 51.7 | 53.6 | guide |  |
| 39 | Holy War Sword of Magic (15221, suffix 990634) | 48.0 |  |  |  | 48.0 | 46.7 | 48.0 | guide |  |
| 43 | Solstice Staff of Magic (15278, suffix 990713) | 46.8 |  |  |  | 46.8 | 46.1 | 46.8 | guide |  |
| 78 | Blade of the New Moon (18372) | 16.7 |  |  |  | 16.7 | 16.5 | 16.7 | guide |  |
| 85 | Ironwood Blade (279259) | 0.5 |  |  |  | 0.5 | 9.4 | 0.5 | guide |  |
| 136 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 138 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 142 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 143 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 146 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 147 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 151 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 175 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 191 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 542 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 23.2 |  |  |  | 23.2 | 22.3 | 23.2 | top, current | yes |
| 2 | Tome of Fiery Arcana (19311) | 22.9 |  |  |  | 22.9 | 21.8 | 22.9 | top, guide |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 20.4 |  |  |  | 20.4 | 20.3 | 20.4 | top, unvalued: unmodelled use |  |
| 4 | Spirit of Aquementas (11904) | 16.8 |  |  |  | 16.8 | 16.2 | 16.8 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 16.6 |  |  |  | 16.6 | 16.4 | 16.6 | top, guide |  |
| 6 | Tome of the Lost (22253) | 16.1 |  |  |  | 16.1 | 15.8 | 16.1 | top, guide |  |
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
| 19 | Scepter of Interminable Focus (22329) | 7.7 |  |  |  | 7.7 | 12.5 | 7.7 | top, guide |  |
| 20 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 12.4 |  |  |  | 12.4 | 11.8 | 12.4 | top |  |
| 21 | Despair's End (278405) | 12.0 |  |  |  | 12.0 | 12.1 | 12.0 | top, guide |  |
| 22 | Abjurer's Crystal of Magic (9944, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top |  |
| 27 | Lei of the Lifegiver (19312) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | guide |  |
| 41 | Book of the Dead (13353) | 6.9 |  |  |  | 6.9 | 7.5 | 6.9 | guide: unmodelled use |  |
| 45 | Tome of Shadow Force (19309) | 5.9 |  |  |  | 5.9 | 5.9 | 5.9 | guide |  |
| 48 | Globe of D'sak (13261) | 4.9 |  |  |  | 4.9 | 5.3 | 4.9 | guide |  |
| 49 | Testament of Hope (13315) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | unvalued: unmodelled use |  |
| 55 | Tome of Sacrifice (18602) | 2.9 |  |  |  | 2.9 | 2.8 | 2.9 | guide |  |
| 58 | Lapidis Tankard of Tidesippe (4696) | 2.1 |  |  |  | 2.1 | 2.4 | 2.1 | guide: unmodelled use |  |
| 67 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (22 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.8 |  |  |  | 12.8 | 12.6 | 12.8 | top, current | yes |
| 2 | Bonecreeper Stylus (13938) | 9.8 |  |  |  | 9.8 | 9.6 | 9.8 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top |  |
| 4 | Ritssyn's Wand of Bad Mojo (22408) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | top, guide |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top, guide |  |
| 6 | Oblivion's Touch (18761) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | top, guide |  |
| 7 | Pyric Caduceus (11748) | 8.3 |  |  |  | 8.3 | 7.9 | 8.3 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | top, guide |  |
| 9 | Glowstar Rod of Magic (15281, suffix 990148) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top |  |
| 10 | Dragon Finger of Magic (15282, suffix 990148) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top, guide |  |
| 13 | Wand of Pale Light (278305) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | top |  |
| 14 | Ivory Wand of Magic (15279, suffix 990189) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 15 | Wizard's Hand of Magic (15280, suffix 990189) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 16 | Lesser Eternal Wand (249232) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | top, guide |  |
| 17 | Torch of Light (279246) | 5.6 |  |  |  | 5.6 | 5.5 | 5.6 | top, guide |  |
| 18 | Satyr's Touch (287036) | 0.4 |  |  |  | 0.4 | 4.8 | 0.4 | top, guide |  |
| 19 | Noxious Shooter (17745) | 4.2 |  |  |  | 4.2 | 4.0 | 4.2 | top, guide |  |
| 20 | Wand of Eternal Light (22254) | 3.9 |  |  |  | 3.9 | 4.1 | 3.9 | top, guide |  |
| 21 | Tidesong Wand (276735) | 3.7 |  |  |  | 3.7 | 3.8 | 3.7 | top, guide |  |
| 23 | Skul's Ghastly Touch (13396) | 2.6 |  |  |  | 2.6 | 2.5 | 2.6 | guide |  |

