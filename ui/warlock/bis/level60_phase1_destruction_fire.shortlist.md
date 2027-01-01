# Shortlist: destruction_fire

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `caa7c85f442fedde4eab`, in 24s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 14.7% (below 17% spell hit).

Final set: spell hit 14.7% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 5.9653, SpellHaste 5.3247, Hit 3.5812, SpellPenetration 1.2940, SpellPower 0.8008, SpellDamage 0.8008
- below 17% spell hit: Crit 6.0294, Hit 5.9598, SpellHaste 5.0985, SpellPenetration 1.5454, SpellPower 0.7952, SpellDamage 0.7952
- above 17% spell hit: Crit 5.9154, SpellHaste 5.6447, SpellPenetration 1.2036, SpellPower 0.8073, SpellDamage 0.8073, FirePower 0.6230

## head (34 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 31.6 |  |  | 5.8 | 37.4 | 41.4 | 33.4 | top, current: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Crown of the Hollow Queen (278615) | 35.4 |  |  |  | 35.4 | 38.9 | 31.9 | top |  |
| 3 | Spellweaver's Turban (22267) | 30.7 |  |  |  | 30.7 | 33.3 | 27.9 | top, guide |  |
| 4 | Tempestwing Circlet (278280) | 32.2 |  |  |  | 32.2 | 33.2 | 33.0 | top |  |
| 5 | Nemesis Skullcap (16929) | 30.5 |  |  |  | 30.5 | 30.9 | 31.2 | top |  |
| 6 | Deathmist Mask (226909) | 24.3 |  |  | 3.3 | 27.6 | 30.5 | 24.4 | top, guide |  |
| 7 | Eye of Flame (3075) | 29.3 |  |  |  | 29.3 | 29.6 | 30.1 | top |  |
| 8 | Circlet of Preserved Moments (278940) | 29.0 |  |  |  | 29.0 | 29.5 | 29.4 | top |  |
| 9 | Crimson Felt Hat (18727) | 27.1 |  |  |  | 27.1 | 27.5 | 27.8 | top, guide |  |
| 10 | Hood of Twisted Renewal (278247) | 25.7 |  |  |  | 25.7 | 26.8 | 26.6 | top |  |
| 11 | Master's Hat of Magic (10250, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top, guide |  |
| 12 | Eternal Crown of Magic (14332, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top |  |
| 13 | High Councillor's Circlet of Magic (10139, suffix 990568) | 25.6 |  |  |  | 25.6 | 25.4 | 25.8 | top |  |
| 14 | Celestial Crown of Magic (14312, suffix 990568) | 25.6 |  |  |  | 25.6 | 25.4 | 25.8 | top |  |
| 15 | Resplendent Circlet of Magic (14322, suffix 990568) | 25.6 |  |  |  | 25.6 | 25.4 | 25.8 | top |  |
| 16 | The Postmaster's Band (13390) | 18.5 |  |  | 6.1 | 24.6 | 25.5 | 25.4 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 17 | Elegant Circlet of Magic (10219, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.9 | 24.2 | top |  |
| 18 | Bonecaster's Crown of Magic (14307, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.9 | 24.2 | top |  |
| 19 | Councillor's Circlet of Magic (10097, suffix 990527) | 23.2 |  |  |  | 23.2 | 23.1 | 23.4 | top |  |
| 20 | Dreadmist Mask (16698) | 17.5 |  |  | 4.8 | 22.3 | 23.2 | 23.2 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Arachnidian Circlet of Magic (14293, suffix 990298) | 22.4 |  |  |  | 22.4 | 22.3 | 22.6 | top |  |
| 24 | Spellpower Goggles Xtreme Plus (15999) | 21.6 |  |  |  | 21.6 | 21.5 | 21.8 | guide |  |
| 25 | Magister's Crown (16686) | 15.8 |  |  | 4.8 | 20.7 | 21.4 | 21.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cowl of Dark Ambition (280072) | 21.1 |  |  |  | 21.1 | 21.4 | 21.4 | guide |  |
| 28 | Dreamweave Circlet (10041) | 19.7 |  |  |  | 19.7 | 20.2 | 20.4 | guide |  |
| 30 | Ironweave Cowl (22302) | 13.1 |  |  | 5.3 | 18.4 | 18.7 | 18.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 18.2 |  |  |  | 18.2 | 18.5 | 18.5 | guide |  |
| 33 | Devout Crown (16693) | 12.2 |  |  | 4.8 | 17.0 | 18.1 | 18.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Mooncloth Circlet (14140) | 14.9 |  |  |  | 14.9 | 15.3 | 15.7 | guide |  |
| 52 | Felcloth Hood (14111) | 7.7 |  |  |  | 7.7 | 8.0 | 7.8 | guide |  |
| 53 | Brewmancer Nightcap (276877) | 7.6 |  |  |  | 7.6 | 7.8 | 7.7 | guide |  |
| 58 | Crown of Maldazzar (284065) | 5.1 |  |  |  | 5.1 | 5.1 | 5.1 | guide |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 26.9 |  |  |  | 26.9 | 29.5 | 23.2 | top, current |  |
| 2 | Shockseed Amulet (278546) | 22.4 |  |  |  | 22.4 | 23.1 | 22.2 | top |  |
| 3 | Orb of the Darkmoon (19426) | 18.5 |  |  |  | 18.5 | 18.6 | 19.0 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 12.8 |  |  |  | 12.8 | 15.4 | 9.4 | top, guide |  |
| 5 | Umbrinoth's Heart (278913) | 13.7 |  |  |  | 13.7 | 14.2 | 14.4 | top |  |
| 6 | Lady Maye's Pendant (14558) | 13.4 |  |  |  | 13.4 | 13.8 | 13.7 | top |  |
| 7 | Beads of Ogre Mojo (22149) | 13.3 |  |  |  | 13.3 | 13.6 | 13.5 | top, guide |  |
| 8 | Whisperchain Amulet (278453) | 12.9 |  |  |  | 12.9 | 12.9 | 12.9 | top |  |
| 9 | Conqueror's Pendant (270126) | 12.5 |  |  |  | 12.5 | 12.8 | 12.9 | top |  |
| 10 | Archlight Talisman (15856) | 12.1 |  |  |  | 12.1 | 12.3 | 12.3 | top, guide |  |
| 11 | Onyxia Tooth Pendant (18404) | 9.9 |  |  |  | 9.9 | 12.3 | 6.2 | top |  |
| 12 | Demon Worshipper's Necklace (287035) | 11.7 |  |  |  | 11.7 | 12.0 | 11.9 | top, guide |  |
| 13 | Museum Keeper's Chain (281636) | 11.4 |  |  |  | 11.4 | 11.6 | 11.6 | top, guide |  |
| 14 | Illegible Dogtags (274384) | 11.5 |  |  |  | 11.5 | 11.5 | 11.6 | top, guide |  |
| 15 | Emberfury Talisman (12929) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | top, guide |  |
| 16 | Star of Mystaria (12103) | 6.9 |  |  |  | 6.9 | 10.3 | 2.6 | top, guide |  |
| 17 | Jeweled Amulet of Cainwyn (1443) | 9.3 |  |  |  | 9.3 | 10.1 | 10.0 | top |  |
| 18 | Hunter's Trophy (278980) | 6.2 |  |  |  | 6.2 | 10.0 | 0.4 | top, conditional |  |
| 19 | Animated Chain Necklace (18723) | 9.5 |  |  |  | 9.5 | 9.6 | 9.9 | top |  |
| 20 | Frost's Whisper Pendant (281281) | 9.6 |  |  |  | 9.6 | 9.5 | 9.7 | top |  |
| 21 | Tempest Talisman (18317) | 9.2 |  |  |  | 9.2 | 9.6 | 9.5 | top, guide |  |
| 22 | Courier's Clasp (279833) | 9.0 |  |  |  | 9.0 | 9.4 | 9.5 | top, conditional |  |
| 23 | Locket of Forbidden Love (279498) | 9.3 |  |  |  | 9.3 | 9.4 | 9.3 | top |  |
| 49 | Dark Advisor's Pendant (18691) | 5.8 |  |  |  | 5.8 | 6.0 | 5.9 | guide |  |
| 55 | Anastari Heirloom (18728) | 5.2 |  |  |  | 5.2 | 5.7 | 5.0 | guide |  |
| 66 | Lei of Lilies (1315) | 1.2 |  |  |  | 1.2 | 1.6 | 1.9 | unvalued: unmodelled use |  |
| 67 | Lady Alizabeth's Pendant (13002) | 1.1 |  |  |  | 1.1 | 1.6 | 1.8 | guide |  |
| 107 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (36 of 352 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 32.6 |  |  |  | 32.6 | 36.1 | 27.3 | top |  |
| 2 | Demonheart Spaulders (280882) | 26.1 |  |  | 5.8 | 31.9 | 34.6 | 28.5 | top, current: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Rugged Mantle of the Timbermaw (227808) | 30.9 |  |  |  | 30.9 | 31.2 | 31.2 | top |  |
| 4 | Demonheart Spaulders (273942) | 22.6 |  |  | 5.8 | 28.4 | 30.8 | 25.3 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Dreamless Sky Epaulets (278441) | 26.5 |  |  |  | 26.5 | 30.2 | 21.8 | top, guide |  |
| 6 | Mantle of the Timbermaw (19050) | 22.5 |  |  |  | 22.5 | 22.8 | 22.6 | top, guide |  |
| 7 | Argent Shoulders (19059) | 20.4 |  |  |  | 20.4 | 20.5 | 20.9 | top, guide |  |
| 8 | Spritewing Mantle (278263) | 20.2 |  |  |  | 20.2 | 20.9 | 20.4 | top |  |
| 9 | Deathmist Mantle (226912) | 16.3 |  |  | 3.3 | 19.6 | 20.4 | 19.6 | top, guide |  |
| 10 | Master's Mantle of Magic (10253, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.9 | 20.2 | top, guide |  |
| 11 | Eternal Spaulders of Magic (14335, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.9 | 20.2 | top |  |
| 12 | Burial Shawl (18681) | 19.7 |  |  |  | 19.7 | 20.0 | 20.0 | top, guide |  |
| 13 | High Councillor's Mantle of Magic (10142, suffix 990454) | 18.4 |  |  |  | 18.4 | 18.3 | 18.6 | top |  |
| 14 | Elegant Mantle of Magic (10210, suffix 990454) | 18.4 |  |  |  | 18.4 | 18.3 | 18.6 | top |  |
| 15 | Resplendent Epaulets of Magic (14325, suffix 990454) | 18.4 |  |  |  | 18.4 | 18.3 | 18.6 | top |  |
| 16 | Legion Commander Mantle (278922) | 17.6 |  |  |  | 17.6 | 18.0 | 17.9 | top |  |
| 17 | Dreadmist Mantle (16701) | 12.7 |  |  | 4.8 | 17.5 | 17.8 | 17.7 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Celestial Pauldrons of Magic (14316, suffix 990392) | 17.6 |  |  |  | 17.6 | 17.5 | 17.8 | top |  |
| 19 | Defiler's Epaulets (20176) | 14.9 |  |  | 1.9 | 16.8 | 17.3 | 17.1 | top, guide |  |
| 22 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.7 | 17.0 | top |  |
| 23 | Magister's Mantle (16689) | 11.5 |  |  | 4.8 | 16.3 | 16.9 | 16.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Darkspear Shoulderpads (272103) | 16.2 |  |  |  | 16.2 | 16.8 | 16.5 | guide |  |
| 25 | Thuzadin Mantle (22412) | 16.4 |  |  |  | 16.4 | 16.8 | 16.7 | guide |  |
| 26 | Sunderseer Mantle (13185) | 14.8 |  |  |  | 14.8 | 16.3 | 15.2 | guide |  |
| 27 | Necropile Mantle (14633) | 10.8 |  |  | 4.9 | 15.7 | 16.2 | 16.3 | guide |  |
| 28 | Shroud of the Nathrezim (18720) | 15.5 |  |  |  | 15.5 | 16.2 | 16.0 | guide |  |
| 30 | Ironweave Mantle (22305) | 10.3 |  |  | 5.3 | 15.6 | 15.9 | 15.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Kentic Amice (11624) | 14.6 |  |  |  | 14.6 | 15.1 | 15.1 | guide |  |
| 35 | Rotgrip Mantle (17732) | 14.4 |  |  |  | 14.4 | 14.8 | 14.6 | guide |  |
| 36 | Devout Mantle (16695) | 8.5 |  |  | 4.8 | 13.3 | 14.1 | 13.9 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ghostweave Mantle (254127) | 12.6 |  |  |  | 12.6 | 12.9 | 13.3 | guide |  |
| 39 | Runecloth Shoulders (13867) | 12.9 |  |  |  | 12.9 | 13.3 | 13.1 | guide |  |
| 42 | Soulstealer Mantle (13374) | 8.5 |  |  |  | 8.5 | 11.4 | 5.1 | guide |  |
| 48 | Deadwalker Mantle (14538) | 6.3 |  |  |  | 6.3 | 6.6 | 6.4 | guide |  |
| 51 | Felcloth Shoulders (14112) | 5.0 |  |  |  | 5.0 | 5.2 | 5.3 | guide |  |
| 60 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (30 of 947 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 23.2 |  |  |  | 23.2 | 26.7 | 19.3 | top, current |  |
| 2 | Astral Veil (278539) | 21.8 |  |  |  | 21.8 | 24.5 | 18.0 | top, guide |  |
| 3 | Arcanoweave Cloak (272411) | 18.2 |  |  |  | 18.2 | 20.7 | 14.8 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 20.2 |  |  |  | 20.2 | 20.4 | 20.4 | top |  |
| 5 | Cloak of Wild Majesty (280205) | 17.3 |  |  |  | 17.3 | 17.5 | 18.1 | top |  |
| 6 | Drape of the Black March (278917) | 17.8 |  |  |  | 17.8 | 18.0 | 17.8 | top |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top, guide |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 11 | Hide of the Wild (18510) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top, guide |  |
| 12 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 13.8 |  |  |  | 13.8 | 13.8 | 13.9 | top, guide |  |
| 13 | Amplifying Cloak (18350) | 12.8 |  |  |  | 12.8 | 13.1 | 13.5 | top, guide |  |
| 14 | Spritecaster Cape (11623) | 13.1 |  |  |  | 13.1 | 13.3 | 13.5 | top, guide |  |
| 15 | Shroud of Vitality (278317) | 12.3 |  |  |  | 12.3 | 12.8 | 13.1 | top |  |
| 16 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top |  |
| 17 | Mageflame Cloak (13007) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top, guide |  |
| 18 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top |  |
| 19 | Shroud of the Exile (15421) | 12.5 |  |  |  | 12.5 | 12.9 | 13.0 | top, guide |  |
| 20 | Mighty Cloak of Magic (10148, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.7 | 12.9 | top |  |
| 21 | Mercurial Cloak of Magic (10159, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.7 | 12.9 | top |  |
| 22 | Elegant Cloak of Magic (10212, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.7 | 12.9 | top |  |
| 24 | Magnificent Cloak of Magic (15671, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.7 | 12.9 | top |  |
| 27 | Eskhandar's Pelt (18204) | 9.9 |  |  |  | 9.9 | 12.4 | 6.3 | conditional |  |
| 36 | Deep Woodlands Cloak (19121) | 11.8 |  |  |  | 11.8 | 12.0 | 12.0 | guide |  |
| 39 | Frostwolf Advisor's Cloak (19085) | 11.6 |  |  |  | 11.6 | 11.6 | 11.7 | guide |  |
| 48 | Fel Cape (279269) | 9.4 |  |  |  | 9.4 | 9.4 | 9.3 | guide |  |
| 49 | Cloak of the Cosmos (18389) | 9.0 |  |  |  | 9.0 | 9.3 | 9.2 | guide |  |
| 52 | Runecloth Cloak (13860) | 9.0 |  |  |  | 9.0 | 9.1 | 9.1 | guide |  |
| 70 | Cloak of Flames (3475) | 3.6 |  |  |  | 3.6 | 6.0 | 0.0 | guide |  |

## chest (33 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Robes (280883) | 29.0 |  |  | 5.8 | 34.9 | 40.2 | 27.6 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Robe of the Void (14153) | 39.2 |  |  |  | 39.2 | 39.2 | 39.6 | top, current: unmodelled use |  |
| 3 | Robe of Withered Boughs (278236) | 34.3 |  |  |  | 34.3 | 39.2 | 27.4 | top |  |
| 4 | Vest of Unshackled Beasts (278541) | 36.1 |  |  |  | 36.1 | 37.8 | 36.1 | top, conditional |  |
| 5 | Darlissa's Embrace (278964) | 32.5 |  |  |  | 32.5 | 33.9 | 32.2 | top |  |
| 6 | Alanna's Embrace (13314) | 30.1 |  |  |  | 30.1 | 31.8 | 30.0 | top, guide |  |
| 7 | Robes of Dark Summons (280057) | 23.8 |  |  |  | 23.8 | 28.0 | 17.5 | top, guide |  |
| 8 | Master's Vest of Magic (10246, suffix 990589) | 27.2 |  |  |  | 27.2 | 27.0 | 27.4 | top, guide |  |
| 9 | Master's Robe of Magic (10254, suffix 990589) | 27.2 |  |  |  | 27.2 | 27.0 | 27.4 | top |  |
| 10 | Eternal Chestguard of Magic (14328, suffix 990589) | 27.2 |  |  |  | 27.2 | 27.0 | 27.4 | top |  |
| 11 | Eternal Wraps of Magic (14336, suffix 990589) | 27.2 |  |  |  | 27.2 | 27.0 | 27.4 | top |  |
| 12 | The Postmaster's Tunic (13388) | 19.9 |  |  | 6.1 | 26.0 | 26.8 | 26.8 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 13 | High Councillor's Tunic of Magic (10135, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top |  |
| 14 | High Councillor's Robe of Magic (10143, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top |  |
| 15 | Resplendent Tunic of Magic (14318, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top |  |
| 16 | Resplendent Robes of Magic (14326, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top |  |
| 17 | Elegant Robes of Magic (10215, suffix 990568) | 25.6 |  |  |  | 25.6 | 25.4 | 25.8 | top |  |
| 18 | Elegant Tunic of Magic (10218, suffix 990568) | 25.6 |  |  |  | 25.6 | 25.4 | 25.8 | top |  |
| 19 | Celestial Tunic of Magic (14308, suffix 990568) | 25.6 |  |  |  | 25.6 | 25.4 | 25.8 | top |  |
| 20 | Celestial Silk Robes of Magic (14317, suffix 990568) | 25.6 |  |  |  | 25.6 | 25.4 | 25.8 | top |  |
| 21 | Deathmist Robe (226906) | 20.5 |  |  | 3.3 | 23.8 | 25.8 | 24.4 | top |  |
| 22 | Robe of Everlasting Night (18385) | 25.2 |  |  |  | 25.2 | 25.5 | 25.7 | top, guide |  |
| 31 | Robes of Fiery Devastation (279266) | 22.4 |  |  |  | 22.4 | 22.9 | 22.8 | guide |  |
| 36 | Magister's Robes (16688) | 16.6 |  |  | 4.8 | 21.4 | 22.3 | 22.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Robes of the Royal Crown (11924) | 20.9 |  |  |  | 20.9 | 22.0 | 21.4 | guide |  |
| 38 | Necropile Robe (14626) | 16.2 |  |  | 4.9 | 21.1 | 21.7 | 21.8 | guide |  |
| 50 | Devout Robe (16690) | 12.2 |  |  | 4.8 | 17.0 | 18.1 | 18.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Luxurious Smoking Jacket (276394) | 17.6 |  |  |  | 17.6 | 18.0 | 17.9 | guide |  |
| 54 | Dreadmist Robe (16700) | 9.9 |  |  | 4.8 | 14.7 | 16.3 | 15.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Ironweave Robe (22301) | 8.2 |  |  | 5.3 | 13.5 | 14.6 | 13.4 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Robe of Winter Night (14136) | 10.0 |  |  |  | 10.0 | 10.3 | 10.1 | guide |  |
| 76 | Felcloth Robe (14106) | 6.9 |  |  |  | 6.9 | 6.9 | 6.9 | guide |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 24.3 |  |  |  | 24.3 | 26.6 | 21.0 | top, current |  |
| 2 | Bracers of the Unmade King (280208) | 21.5 |  |  |  | 21.5 | 22.4 | 21.4 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 20.1 |  |  |  | 20.1 | 20.4 | 20.6 | top, guide |  |
| 4 | Moonwake Bands (278210) | 16.6 |  |  |  | 16.6 | 19.3 | 13.7 | top |  |
| 5 | Dryad's Wrist Bindings (19596) | 17.9 |  |  |  | 17.9 | 18.2 | 18.4 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top, guide |  |
| 7 | Master's Bracers of Magic (10248, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 9 | Deathmist Bracers (226907) | 10.0 |  |  | 3.3 | 13.4 | 13.9 | 13.4 | top, guide |  |
| 10 | Necropile Cuffs (14629) | 7.9 |  |  | 4.9 | 12.8 | 13.2 | 13.2 | top, guide |  |
| 11 | Shackles of Lost Sisters (278505) | 12.5 |  |  |  | 12.5 | 12.8 | 13.2 | top |  |
| 12 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top |  |
| 13 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top |  |
| 14 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top, guide |  |
| 15 | Resplendent Bracelets of Magic (14320, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.7 | 12.9 | top |  |
| 16 | Sublime Wristguards (18497) | 12.4 |  |  |  | 12.4 | 12.8 | 12.8 | top, guide |  |
| 17 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 12.3 |  |  |  | 12.3 | 12.2 | 12.5 | top |  |
| 18 | Dreadmist Bracers (16703) | 7.1 |  |  | 4.8 | 11.9 | 12.3 | 12.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.9 | 12.1 | top |  |
| 20 | Mystical Bracers of Magic (10173, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.9 | 12.1 | top |  |
| 21 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.0 |  |  |  | 12.0 | 11.9 | 12.1 | top |  |
| 22 | Magister's Bindings (16683) | 6.0 |  |  | 4.8 | 10.8 | 11.9 | 11.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Runecloth Cuffs (254123) | 11.0 |  |  |  | 11.0 | 11.2 | 11.2 | guide |  |
| 26 | Devout Bracers (16697) | 5.8 |  |  | 4.8 | 10.6 | 11.1 | 11.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Ironweave Bracers (22313) | 4.1 |  |  | 5.3 | 9.4 | 10.8 | 7.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Netherflame Cuffs (254065) | 10.1 |  |  |  | 10.1 | 10.4 | 10.5 | guide |  |
| 30 | Cultist's Cuffs (284104) | 10.0 |  |  |  | 10.0 | 10.2 | 10.5 | guide |  |
| 31 | Manacle Cuffs (11962) | 8.9 |  |  |  | 8.9 | 9.3 | 9.1 | guide |  |
| 34 | Funeral Cuffs (12626) | 7.9 |  |  |  | 7.9 | 8.2 | 8.1 | guide |  |
| 35 | Nethergeld Cuffs (254061) | 7.7 |  |  |  | 7.7 | 8.0 | 8.0 | guide |  |
| 37 | Earthenweave Cuffs (254131) | 6.9 |  |  |  | 6.9 | 7.2 | 7.4 | guide |  |
| 38 | Wyrmthalak's Shackles (13958) | 6.4 |  |  |  | 6.4 | 6.8 | 7.1 | guide |  |
| 40 | Aristocratic Cuffs (12546) | 6.5 |  |  |  | 6.5 | 6.9 | 6.7 | guide |  |
| 42 | Netherpearl Cuffs (254067) | 4.5 |  |  |  | 4.5 | 4.8 | 4.8 | guide |  |
| 43 | Magiskull Cuffs (13107) | 4.0 |  |  |  | 4.0 | 4.5 | 4.2 | guide |  |

## hands (29 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 32.5 |  |  |  | 32.5 | 32.9 | 32.7 | top, current |  |
| 2 | Demonheart Gloves (280888) | 23.0 |  |  | 5.8 | 28.8 | 29.2 | 29.0 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Gloves (273941) | 19.8 |  |  | 5.8 | 25.7 | 26.0 | 25.9 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Deathmist Wraps (226911) | 17.5 |  |  | 3.3 | 20.8 | 23.5 | 17.5 | top, guide |  |
| 5 | Sandworm Skin Gloves (20716) | 23.0 |  |  |  | 23.0 | 23.0 | 23.3 | top |  |
| 6 | Grips of Tortured Worlds (278923) | 22.7 |  |  |  | 22.7 | 22.8 | 22.2 | top |  |
| 7 | Inferno Gloves (18408) | 22.4 |  |  |  | 22.4 | 22.4 | 22.6 | top, guide |  |
| 8 | Hands of Power (13253) | 20.8 |  |  |  | 20.8 | 21.2 | 21.4 | top, guide |  |
| 9 | Master's Gloves of Magic (10251, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.9 | 20.2 | top, guide |  |
| 10 | Eternal Gloves of Magic (14333, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.9 | 20.2 | top |  |
| 11 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 18.5 |  |  |  | 18.5 | 18.4 | 18.7 | top |  |
| 12 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 18.4 |  |  |  | 18.4 | 18.3 | 18.6 | top |  |
| 13 | Gloves of Flourishing Grace (278407) | 18.0 |  |  |  | 18.0 | 18.4 | 18.2 | top |  |
| 14 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.8 | 18.1 | top |  |
| 15 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.8 | 18.1 | top |  |
| 16 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.8 | 18.1 | top |  |
| 17 | Earth Warder's Gloves (21318) | 17.6 |  |  |  | 17.6 | 17.5 | 17.8 | top, guide |  |
| 18 | Councillor's Gloves of Magic (10099, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.7 | 17.0 | top |  |
| 19 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.7 | 17.0 | top |  |
| 20 | Mana Shaping Handwraps (22256) | 16.0 |  |  |  | 16.0 | 16.4 | 16.5 | top, guide |  |
| 22 | Mystical Gloves of Magic (10176, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.9 | 16.1 | top |  |
| 24 | Magister's Gloves (16684) | 9.8 |  |  | 4.8 | 14.6 | 15.3 | 15.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Dreadmist Wraps (16705) | 6.8 |  |  | 4.8 | 11.6 | 14.7 | 8.8 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Raider Handwraps (272097) | 13.0 |  |  |  | 13.0 | 13.6 | 13.3 | guide |  |
| 33 | Ironweave Gloves (22304) | 7.0 |  |  | 5.3 | 12.3 | 13.4 | 12.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Devout Gloves (16692) | 7.4 |  |  | 4.8 | 12.2 | 13.0 | 13.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Black Gloves (254101) | 6.5 |  |  |  | 6.5 | 7.0 | 7.0 | guide |  |
| 56 | Felcloth Gloves (18407) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | guide |  |
| 60 | Gloves of Shadowy Mist (18306) | 4.9 |  |  |  | 4.9 | 5.1 | 5.0 | guide |  |

## waist (31 of 323 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 28.5 |  |  |  | 28.5 | 31.3 | 25.3 | top, current |  |
| 2 | Belt of the Archmage (18405) | 25.9 |  |  |  | 25.9 | 26.3 | 26.2 | top, guide |  |
| 3 | Cincture of Possession (278428) | 22.3 |  |  |  | 22.3 | 23.9 | 22.1 | top |  |
| 4 | Magician's Cord (272393) | 21.0 |  |  |  | 21.0 | 21.5 | 21.4 | top, guide |  |
| 5 | Belt of Restorative Gales (278272) | 20.1 |  |  |  | 20.1 | 20.9 | 21.1 | top |  |
| 6 | Webwoven Sash (278659) | 18.2 |  |  |  | 18.2 | 20.9 | 14.8 | top, guide |  |
| 7 | Defiler's Cloth Girdle (20163) | 18.8 |  |  | 1.9 | 20.7 | 20.8 | 20.8 | top, guide |  |
| 8 | Deathmist Belt (226905) | 16.0 |  |  | 3.3 | 19.3 | 20.4 | 19.7 | top, guide |  |
| 9 | Defiance Waistcord (278986) | 18.9 |  |  |  | 18.9 | 19.8 | 19.9 | top |  |
| 10 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 18.5 |  |  |  | 18.5 | 18.4 | 18.7 | top |  |
| 11 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 18.5 |  |  |  | 18.5 | 18.4 | 18.7 | top |  |
| 12 | High Councillor's Sash of Magic (10144, suffix 990454) | 18.4 |  |  |  | 18.4 | 18.3 | 18.6 | top, guide |  |
| 13 | Ban'thok Sash (11662) | 15.8 |  |  |  | 15.8 | 18.4 | 12.4 | top, guide |  |
| 14 | Dreadmist Belt (16702) | 12.5 |  |  | 4.8 | 17.3 | 18.1 | 17.8 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.8 | 18.1 | top |  |
| 16 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 17.9 |  |  |  | 17.9 | 17.8 | 18.1 | top |  |
| 17 | Magister's Belt (16685) | 11.8 |  |  | 4.8 | 16.6 | 17.4 | 16.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Frostwolf Cloth Belt (19090) | 17.1 |  |  |  | 17.1 | 17.2 | 17.3 | top, guide |  |
| 19 | Bonecaster's Belt of Magic (14304, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.7 | 17.0 | top |  |
| 20 | Celestial Belt of Magic (14309, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.7 | 17.0 | top |  |
| 21 | Dustfeather Sash (12589) | 15.3 |  |  |  | 15.3 | 16.4 | 15.2 | guide |  |
| 22 | Councillor's Sash of Magic (10103, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.9 | 16.1 | top |  |
| 23 | Mystical Belt of Magic (10180, suffix 990433) | 16.0 |  |  |  | 16.0 | 15.9 | 16.1 | top |  |
| 29 | Thuzadin Sash (18740) | 13.3 |  |  |  | 13.3 | 13.9 | 14.0 | guide |  |
| 30 | Valconian Sash (12083) | 13.9 |  |  |  | 13.9 | 13.8 | 14.0 | guide |  |
| 31 | Satyrmane Sash (17755) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | guide |  |
| 32 | Devout Belt (16696) | 8.3 |  |  | 4.8 | 13.1 | 13.8 | 13.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Oddly Magical Belt (18475) | 13.3 |  |  |  | 13.3 | 13.2 | 13.4 | guide |  |
| 35 | Ironweave Belt (22306) | 7.0 |  |  | 5.3 | 12.3 | 13.4 | 12.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Wisdom of the Timbermaw (19047) | 12.4 |  |  |  | 12.4 | 13.0 | 13.0 | guide |  |
| 50 | Black Waistcord (254087) | 6.0 |  |  |  | 6.0 | 6.2 | 6.1 | guide |  |

## legs (32 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Leggings (280886) | 28.3 |  |  | 5.8 | 34.1 | 38.0 | 30.4 | top, current: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Wildweave Pants (278389) | 32.8 |  |  |  | 32.8 | 37.0 | 27.4 | top, guide |  |
| 3 | Moonscribe Trousers (278520) | 32.2 |  |  |  | 32.2 | 35.2 | 29.1 | top |  |
| 4 | Dreadspun Legwraps (278934) | 31.2 |  |  |  | 31.2 | 34.9 | 26.0 | top |  |
| 5 | Demonheart Leggings (273940) | 25.3 |  |  | 5.8 | 31.2 | 34.5 | 28.0 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 6 | Outrider's Silk Leggings (22747) | 28.1 |  |  |  | 28.1 | 28.7 | 28.9 | top, guide |  |
| 7 | Skyshroud Leggings (13170) | 27.1 |  |  |  | 27.1 | 27.3 | 27.4 | top, guide |  |
| 8 | High Councillor's Pants of Magic (10141, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top, guide |  |
| 9 | Master's Leggings of Magic (10252, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top |  |
| 10 | Eternal Sarong of Magic (14334, suffix 990558) | 26.4 |  |  |  | 26.4 | 26.2 | 26.6 | top |  |
| 11 | Deathmist Leggings (226910) | 20.4 |  |  | 3.3 | 23.7 | 26.5 | 20.4 | top, guide |  |
| 12 | Elegant Leggings of Magic (10217, suffix 990568) | 25.6 |  |  |  | 25.6 | 25.4 | 25.8 | top |  |
| 13 | Celestial Kilt of Magic (14315, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.9 | 24.2 | top |  |
| 14 | Resplendent Sarong of Magic (14324, suffix 990537) | 24.0 |  |  |  | 24.0 | 23.9 | 24.2 | top |  |
| 15 | Lucid Slumber Leggings (278448) | 22.5 |  |  |  | 22.5 | 23.4 | 23.7 | top |  |
| 16 | Councillor's Pants of Magic (10101, suffix 990527) | 23.2 |  |  |  | 23.2 | 23.1 | 23.4 | top |  |
| 17 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 23.2 |  |  |  | 23.2 | 23.1 | 23.4 | top |  |
| 18 | The Postmaster's Trousers (13389) | 16.1 |  |  | 6.1 | 22.3 | 23.2 | 23.2 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 19 | Legwraps of Gathering Flame (278970) | 22.7 |  |  |  | 22.7 | 23.2 | 22.9 | top |  |
| 20 | Ghostweave Pants (14144) | 21.9 |  |  |  | 21.9 | 22.3 | 23.0 | top, guide |  |
| 21 | Mystical Leggings of Magic (10177, suffix 990298) | 22.4 |  |  |  | 22.4 | 22.3 | 22.6 | top |  |
| 22 | Arachnidian Legguards of Magic (14295, suffix 990298) | 22.4 |  |  |  | 22.4 | 22.3 | 22.6 | top |  |
| 25 | Magister's Leggings (16687) | 13.7 |  |  | 4.8 | 18.5 | 21.7 | 16.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Spellshock Leggings (9484) | 21.0 |  |  |  | 21.0 | 21.1 | 21.2 | guide |  |
| 27 | Spiritshroud Leggings (12965) | 20.1 |  |  |  | 20.1 | 20.9 | 21.1 | guide |  |
| 30 | Dreadmist Leggings (16699) | 14.4 |  |  | 4.8 | 19.2 | 20.2 | 20.4 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Threadbare Trousers (18346) | 19.1 |  |  |  | 19.1 | 19.0 | 19.3 | guide |  |
| 36 | Necropile Leggings (14632) | 11.9 |  |  | 4.9 | 16.8 | 17.6 | 17.5 | guide |  |
| 37 | Devout Skirt (16694) | 11.4 |  |  | 4.8 | 16.2 | 17.3 | 17.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Ironweave Pants (22303) | 7.9 |  |  | 5.3 | 13.2 | 15.9 | 9.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Leggings of Torment (22342) | 10.4 |  |  |  | 10.4 | 10.8 | 10.6 | guide |  |
| 60 | Felcloth Pants (14107) | 7.4 |  |  |  | 7.4 | 7.7 | 7.6 | guide |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Boots (280889) | 19.9 |  |  | 5.8 | 25.7 | 26.0 | 26.0 | top, current: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Demonheart Boots (273943) | 17.7 |  |  | 5.8 | 23.5 | 23.8 | 23.8 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Footpads of Final Judgment (278976) | 21.3 |  |  |  | 21.3 | 21.7 | 21.7 | top, conditional |  |
| 4 | Footwraps of the Fallen Watch (278254) | 19.5 |  |  |  | 19.5 | 20.1 | 20.3 | top, conditional |  |
| 5 | Master's Boots of Magic (10247, suffix 990447) | 20.0 |  |  |  | 20.0 | 19.9 | 20.2 | top, guide |  |
| 6 | Omnicast Boots (11822) | 19.0 |  |  |  | 19.0 | 19.2 | 19.2 | top, guide |  |
| 7 | Necropile Boots (14631) | 13.7 |  |  | 4.9 | 18.6 | 19.1 | 19.2 | top, guide |  |
| 8 | Shriekstep Slippers (278463) | 15.5 |  |  |  | 15.5 | 19.0 | 11.0 | top, guide |  |
| 9 | Footwraps of Serenity (278455) | 18.1 |  |  |  | 18.1 | 18.9 | 19.0 | top |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 18.4 |  |  |  | 18.4 | 18.3 | 18.6 | top |  |
| 11 | Eternal Boots of Magic (14329, suffix 990454) | 18.4 |  |  |  | 18.4 | 18.3 | 18.6 | top |  |
| 12 | Fire Striders (13369) | 18.2 |  |  |  | 18.2 | 18.2 | 18.6 | top, guide |  |
| 13 | Venomspew Footpads (275606) | 18.0 |  |  |  | 18.0 | 18.2 | 18.5 | top, guide |  |
| 14 | Dragonrider Boots (18102) | 18.2 |  |  |  | 18.2 | 18.5 | 18.4 | top, guide |  |
| 15 | Deathmist Sandals (226908) | 14.1 |  |  | 3.3 | 17.4 | 18.0 | 18.1 | top, guide |  |
| 16 | The Postmaster's Treads (13391) | 11.4 |  |  | 6.1 | 17.5 | 18.1 | 18.0 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 17 | Sayaadstep Sandals (278556) | 17.0 |  |  |  | 17.0 | 17.9 | 17.8 | top |  |
| 18 | Elegant Boots of Magic (10211, suffix 990392) | 17.6 |  |  |  | 17.6 | 17.5 | 17.8 | top |  |
| 19 | Celestial Slippers of Magic (14310, suffix 990392) | 17.6 |  |  |  | 17.6 | 17.5 | 17.8 | top |  |
| 20 | Resplendent Boots of Magic (14319, suffix 990392) | 17.6 |  |  |  | 17.6 | 17.5 | 17.8 | top |  |
| 21 | Magister's Boots (16682) | 11.3 |  |  | 4.8 | 16.1 | 16.9 | 17.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Councillor's Boots of Magic (10095, suffix 990428) | 16.8 |  |  |  | 16.8 | 16.7 | 17.0 | top |  |
| 25 | Dreadmist Sandals (16704) | 10.0 |  |  | 4.8 | 14.8 | 15.2 | 15.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Fiery Sandals (254111) | 14.9 |  |  |  | 14.9 | 15.0 | 15.1 | guide |  |
| 30 | Ironweave Boots (22311) | 6.7 |  |  | 5.3 | 12.0 | 14.7 | 8.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Ghostweave Boots (254129) | 13.5 |  |  |  | 13.5 | 13.8 | 14.2 | guide |  |
| 33 | Defiler's Cloth Boots (20159) | 12.0 |  |  | 1.9 | 13.9 | 14.1 | 14.1 | guide |  |
| 34 | Kayser's Boots of Precision (22231) | 11.2 |  |  |  | 11.2 | 14.0 | 7.8 | guide |  |
| 37 | Devout Sandals (16691) | 6.7 |  |  | 4.8 | 11.5 | 12.2 | 12.4 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Ogreseer Tower Boots (13282) | 10.8 |  |  |  | 10.8 | 11.5 | 11.5 | guide |  |
| 54 | Stormcloth Boots (10039) | 6.8 |  |  |  | 6.8 | 6.8 | 6.9 | guide: set not in the sim |  |
| 55 | Maleki's Footwraps (18735) | 6.3 |  |  |  | 6.3 | 6.6 | 6.4 | guide |  |
| 56 | Black Sandals (254113) | 6.2 |  |  |  | 6.2 | 6.4 | 6.3 | guide |  |

## finger (32 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 23.3 |  |  |  | 23.3 | 27.1 | 19.0 | top, current |  |
| 2 | Warden's Signet of Brilliance (275982) | 20.9 |  |  |  | 20.9 | 20.9 | 21.0 | top, current |  |
| 3 | Band of the Bound Wyrm (278395) | 17.0 |  |  |  | 17.0 | 20.0 | 12.4 | top, guide |  |
| 4 | Eye of Orgrimmar (12545) | 18.6 |  |  |  | 18.6 | 19.1 | 18.6 | top, guide |  |
| 5 | The Postmaster's Seal (13392) | 11.9 |  |  | 6.1 | 18.1 | 18.5 | 18.7 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Watcher's Signet of Brilliance (275977) | 18.4 |  |  |  | 18.4 | 18.4 | 18.4 | top, guide |  |
| 7 | Ring of Violet Diamonds (278921) | 17.4 |  |  |  | 17.4 | 17.6 | 17.6 | top |  |
| 8 | Flaming Band of Intellect (12926, suffix 176) | 17.0 |  |  |  | 17.0 | 17.2 | 17.3 | top, guide |  |
| 9 | Maiden's Circle (13001) | 16.3 |  |  |  | 16.3 | 16.5 | 16.7 | top, guide |  |
| 10 | Channeler's Ring (272406) | 13.9 |  |  |  | 13.9 | 16.6 | 10.5 | top, guide |  |
| 11 | Rune Band of Wizardry (22339) | 14.3 |  |  |  | 14.3 | 16.6 | 10.8 | top, guide |  |
| 12 | Jereman's Bauble (275738) | 14.8 |  |  |  | 14.8 | 15.2 | 15.3 | top, guide |  |
| 13 | Band of the Damned (276073) | 14.8 |  |  |  | 14.8 | 15.2 | 15.2 | top, guide |  |
| 14 | Don Mauricio's Band of Domination (22433) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top, guide |  |
| 15 | Astraea's Promise (278498) | 14.0 |  |  |  | 14.0 | 14.6 | 14.8 | top |  |
| 16 | Dragonslayer's Signet (18403) | 14.4 |  |  |  | 14.4 | 14.8 | 14.5 | top |  |
| 17 | Tracker's Signet of Brilliance (275973) | 14.3 |  |  |  | 14.3 | 14.3 | 14.3 | top, guide |  |
| 18 | Don Rodrigo's Band (21563) | 12.7 |  |  |  | 12.7 | 14.0 | 12.2 | top, guide |  |
| 19 | Nighthunt Signet (278547) | 13.4 |  |  |  | 13.4 | 13.5 | 13.5 | top |  |
| 20 | Ring of Feral Hunger (279512) | 13.1 |  |  |  | 13.1 | 13.3 | 13.3 | top |  |
| 21 | Darkened Apotheosis Signet (280213) | 12.8 |  |  |  | 12.8 | 13.0 | 13.0 | top |  |
| 22 | Votive Ring (278519) | 12.0 |  |  |  | 12.0 | 12.5 | 12.7 | top |  |
| 23 | Initiate's Signet of Brilliance (275969) | 12.6 |  |  |  | 12.6 | 12.6 | 12.6 | top, guide |  |
| 24 | Advisor's Ring (19518) | 12.3 |  |  |  | 12.3 | 12.4 | 12.5 | top, guide |  |
| 25 | Blood of the Martyr (17045) | 12.2 |  |  |  | 12.2 | 12.4 | 12.4 | guide |  |
| 27 | Don Julio's Band (19325) | 9.9 |  |  |  | 9.9 | 12.4 | 6.3 | guide |  |
| 37 | Gloomrunner's Ring (278426) | 5.9 |  |  |  | 5.9 | 9.5 | 0.5 | guide |  |
| 38 | Ring of Demonic Guile (18314) | 6.6 |  |  |  | 6.6 | 9.4 | 3.1 | guide |  |
| 39 | Blessed Band of Light (272407) | 8.8 |  |  |  | 8.8 | 9.0 | 9.3 | guide |  |
| 40 | Runed Ring of Intellect (862, suffix 214) | 8.7 |  |  |  | 8.7 | 9.0 | 8.9 | guide |  |
| 46 | Loop of Lingering Echoes (278433) | 8.0 |  |  |  | 8.0 | 8.3 | 8.0 | conditional |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Weakness Analyzer (272438) | 14.4 | 0.9 |  |  | 15.3 | 15.2 | 15.4 | top, current |  |
| 2 | Prism of Duality (278304) | 4.3 | 8.2 |  |  | 12.5 | 15.4 | 8.2 | top, guide |  |
| 3 | Royal Seal of Eldre'Thalas (18467) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top, current |  |
| 4 | Briarwood Reed (12930) | 12.0 |  |  |  | 12.0 | 11.9 | 12.1 | top, guide |  |
| 5 | Pimgib's Collar (18354) | 10.5 |  |  |  | 10.5 | 10.7 | 10.6 | top, guide |  |
| 6 | Infernal Lasso (219345) | 6.4 | 3.7 |  |  | 10.1 | 10.0 | 10.1 | top |  |
| 7 | Blackhand's Breadth (13965) | 6.0 | 3.6 |  |  | 9.6 | 9.7 | 9.5 | top, conditional |  |
| 8 | Jewel of the Guard Captain (270225) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | top, conditional |  |
| 9 | Cannonball Runner (13382) | 1.8 | 6.4 |  |  | 8.2 | 9.4 | 6.4 | top, conditional |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 9.0 |  |  | 9.0 | 9.0 | 9.0 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 8.8 |  |  |  | 8.8 | 8.7 | 8.9 | top |  |
| 12 | Inverted Stopwatch (278975) | 8.0 |  |  |  | 8.0 | 7.6 | 8.5 | top |  |
| 13 | Eye of the Beast (13968) | 6.0 | 1.7 |  |  | 7.7 | 7.8 | 7.6 | top, guide |  |
| 14 | Left Tusk of Umbrinoth (278990) | 3.9 |  |  |  | 3.9 | 6.6 | 0.0 | top, conditional |  |
| 15 | Bolt's Charged Eyeball (280032) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | top, conditional |  |
| 16 | Smolderweb's Eye (13213) | 3.6 |  |  |  | 3.6 | 6.0 | 0.0 | top, guide |  |
| 17 | Second Wind (11819) | 4.0 | 1.7 |  |  | 5.7 | 5.7 | 5.8 | top, guide |  |
| 18 | Serenity Field (272439) | 5.6 | 0.0 |  |  | 5.6 | 5.6 | 5.7 | top |  |
| 19 | Uther's Strength (11302) | 4.8 |  |  |  | 4.8 | 4.8 | 4.8 | top |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | top, conditional |  |
| 21 | Everlook Delivery Bot (274760) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | top, guide |  |
| 22 | Barov Peasant Caller (14022) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 23 | Rune of the Guard Captain (19120) | 2.5 |  |  |  | 2.5 | 4.2 | 0.0 | guide |  |
| 31 | Ankh of Life (1713) | 0.6 |  |  |  | 0.6 | 1.0 | 1.2 | unvalued: unmodelled use |  |
| 34 | Golden Banana (270226) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | conditional |  |
| 36 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 37 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 39 | Seed of Eternity (278208) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 44 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Chained Essence of Eranikus (10455) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 54 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 55 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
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
| 76 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 77 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 100 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 104 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 112 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 114 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 121 | Flamebreak Talisman (280071) | 0.0 | -0.1 |  |  | -0.1 | -0.1 | -0.1 | conditional |  |

## mainhand (47 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 95.7 | 5.1 |  |  | 100.8 | 100.9 | 101.5 | top, top two-hand, conditional |  |
| 2 | Key to the Kingdom (228166) | 97.8 |  |  |  | 97.8 | 99.8 | 99.0 | top, top two-hand |  |
| 3 | Parallax (278671) | 96.6 |  |  |  | 96.6 | 96.3 | 98.1 | top, top two-hand |  |
| 4 | Ironbark Staff (20220) | 86.4 |  |  |  | 86.4 | 86.5 | 87.0 | top, top two-hand, guide |  |
| 5 | Eventide Blade (278221) | 84.4 |  |  |  | 84.4 | 84.0 | 85.0 | top, top one-hand, current | yes |
| 6 | Astralthorn Dagger (278454) | 82.6 |  |  |  | 82.6 | 82.8 | 83.0 | top, top one-hand |  |
| 7 | Elemental Mage Staff (944) | 77.8 |  |  |  | 77.8 | 80.0 | 77.9 | top, top two-hand, guide |  |
| 8 | Dream's Divide (279513) | 77.6 |  |  |  | 77.6 | 79.7 | 74.7 | top, top one-hand |  |
| 9 | Headmaster's Charge (13937) | 74.3 | 3.0 |  |  | 77.3 | 77.4 | 78.8 | top, top two-hand, guide |  |
| 10 | Mindfang (20214) | 76.8 |  |  |  | 76.8 | 76.3 | 77.3 | top, top one-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 71.1 |  |  |  | 71.1 | 72.9 | 71.2 | top, top two-hand |  |
| 12 | Rod of the Ogre Magi (18534) | 69.2 |  |  |  | 69.2 | 69.7 | 70.3 | top, top two-hand, guide |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 66.7 |  |  |  | 66.7 | 69.2 | 63.8 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 67.3 |  |  |  | 67.3 | 67.6 | 68.0 | top, top two-hand, guide |  |
| 15 | Staff of Sorrow (280082) | 62.7 |  |  |  | 62.7 | 66.9 | 58.8 | top, guide |  |
| 16 | Whiteout Staff (19101) | 65.8 |  |  |  | 65.8 | 66.0 | 66.5 | top, top two-hand, guide |  |
| 17 | Gallowsbough (278664) | 65.8 |  |  |  | 65.8 | 66.4 | 66.5 | top |  |
| 18 | Witchblade (13964) | 64.6 |  |  |  | 64.6 | 65.4 | 64.8 | top, top one-hand, guide |  |
| 19 | Felbrand (278985) | 63.9 |  |  |  | 63.9 | 62.9 | 64.3 | top, top one-hand |  |
| 20 | Trindlehaven Staff (13161) | 63.3 |  |  |  | 63.3 | 63.8 | 64.0 | top, guide |  |
| 21 | Darkspear Insurgent's Spellblade (272083) | 60.7 |  |  |  | 60.7 | 60.7 | 61.5 | top one-hand, top, guide |  |
| 23 | Grove Subjugator's Blade (287034) | 60.1 |  |  |  | 60.1 | 59.5 | 60.1 | top one-hand, guide |  |
| 25 | Mind Carver (18396) | 57.7 |  |  |  | 57.7 | 57.3 | 58.1 | top one-hand, guide |  |
| 26 | Blade of Necromancy (22332) | 57.7 |  |  |  | 57.7 | 57.3 | 58.1 | top one-hand |  |
| 27 | Blade of Eternal Darkness (17780) | 49.7 | 7.9 |  |  | 57.6 | 57.2 | 58.0 | guide |  |
| 29 | Spire of the Stoneshaper (12532) | 55.8 |  |  |  | 55.8 | 55.9 | 56.4 | unvalued: unmodelled use |  |
| 31 | Inventor's Focal Sword (17719) | 54.0 |  |  |  | 54.0 | 53.7 | 54.4 | guide |  |
| 33 | Arbiter's Blade (11784) | 52.0 |  |  |  | 52.0 | 53.4 | 49.9 | guide |  |
| 41 | Holy War Sword of Magic (15221, suffix 990634) | 48.3 |  |  |  | 48.3 | 48.3 | 48.8 | guide |  |
| 44 | Solstice Staff of Magic (15278, suffix 990713) | 47.4 |  |  |  | 47.4 | 47.8 | 48.0 | guide |  |
| 80 | Blade of the New Moon (18372) | 16.7 |  |  |  | 16.7 | 16.7 | 16.8 | guide |  |
| 84 | Secare'alas, Edge of Shattering Skies (278461) | 5.0 |  |  |  | 5.0 | 8.1 | 0.3 | conditional |  |
| 87 | Yjn'raathma, Sword of the Still Wind (278224) | 4.2 |  |  |  | 4.2 | 6.8 | 0.2 | conditional |  |
| 88 | Ironwood Blade (279259) | 4.1 |  |  |  | 4.1 | 6.4 | 0.5 | guide |  |
| 140 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 142 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 146 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 147 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 149 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 150 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 151 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 155 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 165 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 174 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 179 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 194 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 195 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 542 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 20.6 | 16.4 |  |  | 37.0 | 37.5 | 37.6 | top, current |  |
| 2 | Book of the Dead (13353) | 7.1 | 16.4 |  |  | 23.5 | 24.2 | 24.1 | top, guide |  |
| 3 | Therazane's Touch (19315) | 23.2 |  |  |  | 23.2 | 23.1 | 23.4 | top, guide |  |
| 4 | Tome of Fiery Arcana (19311) | 22.8 |  |  |  | 22.8 | 22.7 | 23.0 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 17.0 |  |  |  | 17.0 | 17.2 | 17.1 | top, guide |  |
| 6 | Spirit of Aquementas (11904) | 16.8 |  |  |  | 16.8 | 16.7 | 17.0 | top, guide |  |
| 7 | Tome of the Lost (22253) | 16.3 |  |  |  | 16.3 | 16.4 | 16.5 | top, guide |  |
| 8 | High Councillor's Scepter of Magic (15941, suffix 990400) | 15.2 |  |  |  | 15.2 | 15.1 | 15.3 | top, guide |  |
| 9 | Master's Rod of Magic (15942, suffix 990400) | 15.2 |  |  |  | 15.2 | 15.1 | 15.3 | top |  |
| 10 | Eternal Rod of Magic (15989, suffix 990400) | 15.2 |  |  |  | 15.2 | 15.1 | 15.3 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 14.4 |  |  |  | 14.4 | 14.3 | 14.5 | top |  |
| 15 | Drakestone of Fiery Wrath (10796, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top |  |
| 16 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top |  |
| 17 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 13.0 |  |  |  | 13.0 | 12.9 | 13.1 | top |  |
| 18 | Opulent Scepter of Magic (15984, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.7 | 12.9 | top |  |
| 19 | Arachnidian Branch of Magic (15985, suffix 990225) | 12.8 |  |  |  | 12.8 | 12.7 | 12.9 | top |  |
| 20 | Despair's End (278405) | 12.3 |  |  |  | 12.3 | 12.6 | 12.5 | top, guide |  |
| 21 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 12.3 |  |  |  | 12.3 | 12.2 | 12.5 | top |  |
| 25 | Scepter of Interminable Focus (22329) | 10.0 |  |  |  | 10.0 | 11.7 | 8.6 | guide |  |
| 28 | Lei of the Lifegiver (19312) | 11.1 |  |  |  | 11.1 | 11.2 | 11.2 | guide |  |
| 45 | Tome of Shadow Force (19309) | 6.0 |  |  |  | 6.0 | 5.9 | 6.0 | guide |  |
| 48 | Globe of D'sak (13261) | 5.2 |  |  |  | 5.2 | 5.5 | 5.3 | guide |  |
| 49 | Testament of Hope (13315) | 5.1 |  |  |  | 5.1 | 5.2 | 5.3 | unvalued: unmodelled use |  |
| 56 | Tome of Sacrifice (18602) | 2.9 |  |  |  | 2.9 | 2.9 | 2.9 | guide |  |
| 57 | Lapidis Tankard of Tidesippe (4696) | 2.0 |  |  |  | 2.0 | 2.6 | 2.7 | guide: unmodelled use |  |
| 67 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (22 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top, current |  |
| 2 | Bonecreeper Stylus (13938) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 9.5 |  |  |  | 9.5 | 9.5 | 9.6 | top |  |
| 4 | Ritssyn's Wand of Bad Mojo (22408) | 9.0 |  |  |  | 9.0 | 8.9 | 9.1 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 8.8 |  |  |  | 8.8 | 8.9 | 8.9 | top, guide |  |
| 6 | Lunar Wand of Magic (15283, suffix 990144) | 8.8 |  |  |  | 8.8 | 8.7 | 8.9 | top, guide |  |
| 7 | Pyric Caduceus (11748) | 8.2 |  |  |  | 8.2 | 8.2 | 8.4 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.7 |  |  |  | 7.7 | 7.9 | 7.7 | top, guide |  |
| 9 | Glowstar Rod of Magic (15281, suffix 990148) | 7.2 |  |  |  | 7.2 | 7.2 | 7.3 | top |  |
| 10 | Dragon Finger of Magic (15282, suffix 990148) | 7.2 |  |  |  | 7.2 | 7.2 | 7.3 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.2 |  |  |  | 7.2 | 7.2 | 7.3 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.2 |  |  |  | 7.2 | 7.2 | 7.3 | top, guide |  |
| 13 | Wand of Pale Light (278305) | 6.8 |  |  |  | 6.8 | 6.8 | 6.9 | top |  |
| 14 | Ivory Wand of Magic (15279, suffix 990189) | 6.4 |  |  |  | 6.4 | 6.4 | 6.5 | top |  |
| 15 | Wizard's Hand of Magic (15280, suffix 990189) | 6.4 |  |  |  | 6.4 | 6.4 | 6.5 | top |  |
| 16 | Lesser Eternal Wand (249232) | 6.4 |  |  |  | 6.4 | 6.4 | 6.5 | top, guide |  |
| 17 | Torch of Light (279246) | 5.4 |  |  |  | 5.4 | 5.7 | 5.9 | top, guide |  |
| 18 | Wand of Eternal Light (22254) | 4.1 |  |  |  | 4.1 | 4.3 | 4.2 | top, guide |  |
| 19 | Noxious Shooter (17745) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | top, guide |  |
| 20 | Tidesong Wand (276735) | 4.0 |  |  |  | 4.0 | 4.1 | 4.0 | top, guide |  |
| 22 | Satyr's Touch (287036) | 2.1 |  |  |  | 2.1 | 3.3 | 0.4 | guide |  |
| 24 | Skul's Ghastly Touch (13396) | 2.6 |  |  |  | 2.6 | 2.6 | 2.6 | guide |  |

