# Shortlist: destruction_fire

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `2d25088ebddb9312d6f5`, in 22s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.8% (below 17% spell hit).

Final set: spell hit 14.7% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 5.6941, SpellHaste 5.2360, SpellPenetration 1.1858, SpellPower 0.8132, SpellDamage 0.8132, FirePower 0.6287
- below 17% spell hit: Hit 6.0468, Crit 5.8616, SpellHaste 5.3277, SpellPenetration 1.5123, SpellPower 0.8012, SpellDamage 0.8012
- above 17% spell hit: Crit 5.6482, SpellHaste 5.3990, SpellPenetration 1.1872, SpellPower 0.8137, SpellDamage 0.8137, FirePower 0.6292

## head (34 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 27.6 |  |  | 4.5 | 32.1 | 39.8 | 31.9 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Crown of the Hollow Queen (278615) | 32.0 |  |  |  | 32.0 | 38.7 | 31.8 | top |  |
| 3 | Spellweaver's Turban (22267) | 27.7 |  |  |  | 27.7 | 33.2 | 27.5 | top, guide |  |
| 4 | Tempestwing Circlet (278280) | 31.8 |  |  |  | 31.8 | 32.4 | 31.8 | top |  |
| 5 | Nemesis Skullcap (16929) | 30.7 |  |  |  | 30.7 | 30.7 | 30.8 | top |  |
| 6 | Deathmist Mask (226909) | 20.9 |  |  | 3.3 | 24.2 | 30.3 | 24.1 | top, guide |  |
| 7 | Eye of Flame (3075) | 29.6 |  |  |  | 29.6 | 29.4 | 29.7 | top |  |
| 8 | Circlet of Preserved Moments (278940) | 29.1 |  |  |  | 29.1 | 29.3 | 29.2 | top |  |
| 9 | Crimson Felt Hat (18727) | 27.3 |  |  |  | 27.3 | 27.2 | 27.4 | top, guide |  |
| 10 | Master's Hat of Magic (10250, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top, guide |  |
| 11 | Eternal Crown of Magic (14332, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top |  |
| 12 | High Councillor's Circlet of Magic (10139, suffix 990568) | 26.0 |  |  |  | 26.0 | 25.6 | 26.0 | top |  |
| 13 | Celestial Crown of Magic (14312, suffix 990568) | 26.0 |  |  |  | 26.0 | 25.6 | 26.0 | top |  |
| 14 | Resplendent Circlet of Magic (14322, suffix 990568) | 26.0 |  |  |  | 26.0 | 25.6 | 26.0 | top |  |
| 15 | Hood of Twisted Renewal (278247) | 24.9 |  |  |  | 24.9 | 25.7 | 25.0 | top |  |
| 16 | The Postmaster's Band (13390) | 18.4 |  |  | 6.2 | 24.6 | 25.0 | 24.7 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 17 | Elegant Circlet of Magic (10219, suffix 990537) | 24.4 |  |  |  | 24.4 | 24.0 | 24.4 | top |  |
| 18 | Bonecaster's Crown of Magic (14307, suffix 990537) | 24.4 |  |  |  | 24.4 | 24.0 | 24.4 | top |  |
| 19 | Councillor's Circlet of Magic (10097, suffix 990527) | 23.6 |  |  |  | 23.6 | 23.2 | 23.6 | top |  |
| 21 | Arachnidian Circlet of Magic (14293, suffix 990298) | 22.8 |  |  |  | 22.8 | 22.4 | 22.8 | top |  |
| 22 | Dreadmist Mask (16698) | 17.4 |  |  | 4.9 | 22.3 | 22.6 | 22.4 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Spellpower Goggles Xtreme Plus (15999) | 22.0 |  |  |  | 22.0 | 21.6 | 22.0 | guide |  |
| 25 | Cowl of Dark Ambition (280072) | 21.2 |  |  |  | 21.2 | 21.2 | 21.2 | guide |  |
| 27 | Magister's Crown (16686) | 15.7 |  |  | 4.9 | 20.6 | 21.0 | 20.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Dreamweave Circlet (10041) | 19.7 |  |  |  | 19.7 | 19.8 | 19.8 | guide |  |
| 30 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 18.3 |  |  |  | 18.3 | 18.4 | 18.4 | guide |  |
| 31 | Ironweave Cowl (22302) | 13.1 |  |  | 5.0 | 18.1 | 18.2 | 18.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Devout Crown (16693) | 12.0 |  |  | 4.9 | 16.9 | 17.4 | 17.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Mooncloth Circlet (14140) | 15.0 |  |  |  | 15.0 | 14.9 | 15.1 | guide |  |
| 52 | Felcloth Hood (14111) | 7.7 |  |  |  | 7.7 | 7.8 | 7.7 | guide |  |
| 53 | Brewmancer Nightcap (276877) | 7.5 |  |  |  | 7.5 | 7.6 | 7.6 | guide |  |
| 56 | Crown of Maldazzar (284065) | 5.1 |  |  |  | 5.1 | 5.1 | 5.1 | guide |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 23.5 |  |  |  | 23.5 | 29.7 | 23.3 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 22.0 |  |  |  | 22.0 | 22.9 | 21.9 | top |  |
| 3 | Orb of the Darkmoon (19426) | 18.7 |  |  |  | 18.7 | 18.5 | 18.7 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 9.5 |  |  |  | 9.5 | 15.4 | 9.3 | top, guide |  |
| 5 | Umbrinoth's Heart (278913) | 13.7 |  |  |  | 13.7 | 13.8 | 13.8 | top |  |
| 6 | Lady Maye's Pendant (14558) | 13.4 |  |  |  | 13.4 | 13.6 | 13.4 | top |  |
| 7 | Beads of Ogre Mojo (22149) | 13.4 |  |  |  | 13.4 | 13.5 | 13.4 | top, guide |  |
| 8 | Whisperchain Amulet (278453) | 12.7 |  |  |  | 12.7 | 12.8 | 12.7 | top |  |
| 9 | Conqueror's Pendant (270126) | 12.6 |  |  |  | 12.6 | 12.6 | 12.6 | top |  |
| 10 | Archlight Talisman (15856) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top, guide |  |
| 11 | Onyxia Tooth Pendant (18404) | 6.3 |  |  |  | 6.3 | 12.2 | 6.0 | top |  |
| 12 | Demon Worshipper's Necklace (287035) | 11.7 |  |  |  | 11.7 | 11.8 | 11.7 | top, guide |  |
| 13 | Illegible Dogtags (274384) | 11.6 |  |  |  | 11.6 | 11.5 | 11.6 | top, guide |  |
| 14 | Museum Keeper's Chain (281636) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top, guide |  |
| 15 | Emberfury Talisman (12929) | 10.9 |  |  |  | 10.9 | 11.0 | 10.8 | top, guide |  |
| 16 | Star of Mystaria (12103) | 2.4 |  |  |  | 2.4 | 10.1 | 2.1 | top, guide |  |
| 17 | Hunter's Trophy (278980) | 0.8 |  |  |  | 0.8 | 10.1 | 0.4 | top, conditional |  |
| 18 | Frost's Whisper Pendant (281281) | 9.8 |  |  |  | 9.8 | 9.6 | 9.8 | top |  |
| 19 | Animated Chain Necklace (18723) | 9.6 |  |  |  | 9.6 | 9.5 | 9.6 | top |  |
| 20 | Jeweled Amulet of Cainwyn (1443) | 9.2 |  |  |  | 9.2 | 9.5 | 9.3 | top |  |
| 22 | Locket of Forbidden Love (279498) | 8.9 |  |  |  | 8.9 | 9.2 | 8.9 | top |  |
| 23 | Tempest Talisman (18317) | 8.9 |  |  |  | 8.9 | 9.2 | 8.9 | top, guide |  |
| 24 | Courier's Clasp (279833) | 8.9 |  |  |  | 8.9 | 9.1 | 9.0 | top, conditional |  |
| 50 | Dark Advisor's Pendant (18691) | 5.7 |  |  |  | 5.7 | 5.9 | 5.8 | guide |  |
| 52 | Anastari Heirloom (18728) | 5.0 |  |  |  | 5.0 | 5.6 | 5.0 | guide |  |
| 69 | Lei of Lilies (1315) | 1.1 |  |  |  | 1.1 | 1.2 | 1.2 | unvalued: unmodelled use |  |
| 70 | Lady Alizabeth's Pendant (13002) | 1.0 |  |  |  | 1.0 | 1.1 | 1.1 | guide |  |
| 107 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (37 of 352 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 27.6 |  |  |  | 27.6 | 36.2 | 27.2 | top |  |
| 2 | Demonheart Spaulders (280882) | 22.5 |  |  | 4.5 | 27.0 | 33.1 | 26.8 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 3 | Rugged Mantle of the Timbermaw (227808) | 30.8 |  |  |  | 30.8 | 31.0 | 30.8 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 21.9 |  |  |  | 21.9 | 30.1 | 21.6 | top, guide |  |
| 5 | Demonheart Spaulders (273942) | 19.3 |  |  | 4.5 | 23.8 | 29.3 | 23.6 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 6 | Mantle of the Timbermaw (19050) | 22.3 |  |  |  | 22.3 | 22.5 | 22.3 | top, guide |  |
| 7 | Argent Shoulders (19059) | 20.7 |  |  |  | 20.7 | 20.4 | 20.7 | top, guide |  |
| 8 | Master's Mantle of Magic (10253, suffix 990447) | 20.3 |  |  |  | 20.3 | 20.0 | 20.3 | top, guide |  |
| 9 | Eternal Spaulders of Magic (14335, suffix 990447) | 20.3 |  |  |  | 20.3 | 20.0 | 20.3 | top |  |
| 10 | Spritewing Mantle (278263) | 19.8 |  |  |  | 19.8 | 20.3 | 19.8 | top |  |
| 11 | Deathmist Mantle (226912) | 16.0 |  |  | 3.3 | 19.3 | 20.2 | 19.4 | top, guide |  |
| 12 | Burial Shawl (18681) | 19.8 |  |  |  | 19.8 | 19.9 | 19.9 | top, guide |  |
| 13 | High Councillor's Mantle of Magic (10142, suffix 990454) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | top |  |
| 14 | Elegant Mantle of Magic (10210, suffix 990454) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | top |  |
| 15 | Resplendent Epaulets of Magic (14325, suffix 990454) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | top |  |
| 16 | Celestial Pauldrons of Magic (14316, suffix 990392) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | top |  |
| 17 | Legion Commander Mantle (278922) | 17.6 |  |  |  | 17.6 | 17.8 | 17.7 | top |  |
| 18 | Dreadmist Mantle (16701) | 12.7 |  |  | 4.9 | 17.6 | 17.7 | 17.6 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Councillor's Shoulders of Magic (10100, suffix 990428) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 21 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 22 | Defiler's Epaulets (20176) | 14.7 |  |  | 2.0 | 16.6 | 17.0 | 16.7 | top, guide |  |
| 23 | Magister's Mantle (16689) | 11.4 |  |  | 4.9 | 16.3 | 16.6 | 16.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Thuzadin Mantle (22412) | 16.5 |  |  |  | 16.5 | 16.6 | 16.5 | guide |  |
| 25 | Darkspear Shoulderpads (272103) | 16.1 |  |  |  | 16.1 | 16.5 | 16.2 | guide |  |
| 27 | Sunderseer Mantle (13185) | 14.3 |  |  |  | 14.3 | 15.6 | 14.4 | guide |  |
| 28 | Shroud of the Nathrezim (18720) | 15.1 |  |  |  | 15.1 | 15.6 | 15.2 | guide |  |
| 31 | Ironweave Mantle (22305) | 10.3 |  |  | 5.0 | 15.3 | 15.4 | 15.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Necropile Mantle (14633) | 10.7 |  |  | 4.4 | 15.1 | 15.3 | 15.2 | guide |  |
| 33 | Kentic Amice (11624) | 14.7 |  |  |  | 14.7 | 14.8 | 14.7 | guide |  |
| 34 | Rotgrip Mantle (17732) | 14.4 |  |  |  | 14.4 | 14.6 | 14.5 | guide |  |
| 36 | Devout Mantle (16695) | 8.3 |  |  | 4.9 | 13.2 | 13.6 | 13.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Runecloth Shoulders (13867) | 12.9 |  |  |  | 12.9 | 13.1 | 13.0 | guide |  |
| 39 | Ghostweave Mantle (254127) | 12.7 |  |  |  | 12.7 | 12.6 | 12.8 | guide |  |
| 42 | Soulstealer Mantle (13374) | 4.9 |  |  |  | 4.9 | 11.1 | 4.7 | guide |  |
| 48 | Deadwalker Mantle (14538) | 6.2 |  |  |  | 6.2 | 6.4 | 6.3 | guide |  |
| 51 | Felcloth Shoulders (14112) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | guide |  |
| 60 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (29 of 947 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 19.5 |  |  |  | 19.5 | 26.7 | 19.3 | top, current | yes |
| 2 | Astral Veil (278539) | 18.2 |  |  |  | 18.2 | 24.6 | 18.0 | top, guide |  |
| 3 | Arcanoweave Cloak (272411) | 15.0 |  |  |  | 15.0 | 20.7 | 14.7 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 20.2 |  |  |  | 20.2 | 20.3 | 20.2 | top |  |
| 5 | Drape of the Black March (278917) | 17.5 |  |  |  | 17.5 | 17.7 | 17.4 | top |  |
| 6 | Cloak of Wild Majesty (280205) | 17.2 |  |  |  | 17.2 | 17.4 | 17.5 | top |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top, guide |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 11 | Hide of the Wild (18510) | 13.8 |  |  |  | 13.8 | 13.9 | 13.9 | top, guide |  |
| 12 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 13.8 |  |  |  | 13.8 | 13.7 | 13.8 | top, guide |  |
| 13 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 14 | Mageflame Cloak (13007) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top, guide |  |
| 15 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 16 | Spritecaster Cape (11623) | 13.1 |  |  |  | 13.1 | 13.1 | 13.2 | top, guide |  |
| 17 | Mighty Cloak of Magic (10148, suffix 990225) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top |  |
| 18 | Mercurial Cloak of Magic (10159, suffix 990225) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top |  |
| 19 | Elegant Cloak of Magic (10212, suffix 990225) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top |  |
| 21 | Magnificent Cloak of Magic (15671, suffix 990225) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top |  |
| 23 | Amplifying Cloak (18350) | 12.8 |  |  |  | 12.8 | 12.8 | 12.9 | guide |  |
| 25 | Shroud of the Exile (15421) | 12.5 |  |  |  | 12.5 | 12.6 | 12.5 | guide |  |
| 27 | Eskhandar's Pelt (18204) | 6.3 |  |  |  | 6.3 | 12.3 | 6.0 | conditional |  |
| 38 | Deep Woodlands Cloak (19121) | 11.9 |  |  |  | 11.9 | 11.9 | 11.9 | guide |  |
| 39 | Frostwolf Advisor's Cloak (19085) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | guide |  |
| 48 | Fel Cape (279269) | 9.1 |  |  |  | 9.1 | 9.2 | 9.1 | guide |  |
| 49 | Cloak of the Cosmos (18389) | 8.9 |  |  |  | 8.9 | 9.1 | 9.0 | guide |  |
| 51 | Runecloth Cloak (13860) | 9.0 |  |  |  | 9.0 | 9.1 | 9.0 | guide |  |
| 70 | Cloak of Flames (3475) | 0.2 |  |  |  | 0.2 | 6.0 | 0.0 | guide |  |

## chest (33 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Void (14153) | 39.7 |  |  |  | 39.7 | 39.3 | 39.8 | top, guide: unmodelled use | yes |
| 2 | Robe of Withered Boughs (278236) | 27.9 |  |  |  | 27.9 | 39.3 | 27.4 | top |  |
| 3 | Demonheart Robes (280883) | 22.1 |  |  | 4.5 | 26.6 | 38.9 | 26.2 | top, current: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Vest of Unshackled Beasts (278541) | 35.7 |  |  |  | 35.7 | 37.4 | 35.8 | top, conditional |  |
| 5 | Darlissa's Embrace (278964) | 32.3 |  |  |  | 32.3 | 33.9 | 32.3 | top |  |
| 6 | Alanna's Embrace (13314) | 29.7 |  |  |  | 29.7 | 31.4 | 29.8 | top, guide |  |
| 7 | Robes of Dark Summons (280057) | 18.1 |  |  |  | 18.1 | 28.3 | 17.6 | top, guide |  |
| 8 | Master's Vest of Magic (10246, suffix 990589) | 27.6 |  |  |  | 27.6 | 27.2 | 27.7 | top, guide |  |
| 9 | Master's Robe of Magic (10254, suffix 990589) | 27.6 |  |  |  | 27.6 | 27.2 | 27.7 | top |  |
| 10 | Eternal Chestguard of Magic (14328, suffix 990589) | 27.6 |  |  |  | 27.6 | 27.2 | 27.7 | top |  |
| 11 | Eternal Wraps of Magic (14336, suffix 990589) | 27.6 |  |  |  | 27.6 | 27.2 | 27.7 | top |  |
| 12 | High Councillor's Tunic of Magic (10135, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top |  |
| 13 | High Councillor's Robe of Magic (10143, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top |  |
| 14 | Resplendent Tunic of Magic (14318, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top |  |
| 15 | Resplendent Robes of Magic (14326, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top |  |
| 16 | The Postmaster's Tunic (13388) | 19.9 |  |  | 6.2 | 26.1 | 26.3 | 26.2 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 17 | Elegant Robes of Magic (10215, suffix 990568) | 26.0 |  |  |  | 26.0 | 25.6 | 26.0 | top |  |
| 18 | Elegant Tunic of Magic (10218, suffix 990568) | 26.0 |  |  |  | 26.0 | 25.6 | 26.0 | top |  |
| 19 | Celestial Tunic of Magic (14308, suffix 990568) | 26.0 |  |  |  | 26.0 | 25.6 | 26.0 | top |  |
| 20 | Celestial Silk Robes of Magic (14317, suffix 990568) | 26.0 |  |  |  | 26.0 | 25.6 | 26.0 | top |  |
| 21 | Robe of Everlasting Night (18385) | 25.4 |  |  |  | 25.4 | 25.3 | 25.5 | top, guide |  |
| 22 | Deathmist Robe (226906) | 19.9 |  |  | 3.3 | 23.2 | 24.9 | 23.4 | set partner |  |
| 35 | Robes of Fiery Devastation (279266) | 22.5 |  |  |  | 22.5 | 22.7 | 22.6 | guide |  |
| 38 | Magister's Robes (16688) | 16.4 |  |  | 4.9 | 21.3 | 21.8 | 21.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Robes of the Royal Crown (11924) | 20.8 |  |  |  | 20.8 | 21.5 | 20.9 | guide |  |
| 44 | Necropile Robe (14626) | 16.2 |  |  | 4.4 | 20.5 | 20.7 | 20.6 | guide |  |
| 50 | Luxurious Smoking Jacket (276394) | 17.6 |  |  |  | 17.6 | 17.8 | 17.7 | guide |  |
| 52 | Devout Robe (16690) | 12.0 |  |  | 4.9 | 16.9 | 17.4 | 17.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Dreadmist Robe (16700) | 9.3 |  |  | 4.9 | 14.1 | 15.6 | 14.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Ironweave Robe (22301) | 7.7 |  |  | 5.0 | 12.7 | 13.9 | 12.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Robe of Winter Night (14136) | 9.9 |  |  |  | 9.9 | 10.1 | 10.0 | guide |  |
| 74 | Felcloth Robe (14106) | 6.9 |  |  |  | 6.9 | 6.9 | 6.9 | guide |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 21.4 |  |  |  | 21.4 | 26.8 | 21.2 | top, current | yes |
| 2 | Bracers of the Unmade King (280208) | 21.3 |  |  |  | 21.3 | 22.3 | 21.3 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 20.2 |  |  |  | 20.2 | 20.2 | 20.3 | top, guide |  |
| 4 | Moonwake Bands (278210) | 13.4 |  |  |  | 13.4 | 19.1 | 13.2 | top |  |
| 5 | Dryad's Wrist Bindings (19596) | 18.1 |  |  |  | 18.1 | 18.0 | 18.1 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top, guide |  |
| 7 | Master's Bracers of Magic (10248, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 9 | Deathmist Bracers (226907) | 9.9 |  |  | 3.3 | 13.2 | 13.7 | 13.2 | top, guide |  |
| 10 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 11 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 12 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top, guide |  |
| 13 | Resplendent Bracelets of Magic (14320, suffix 990225) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top |  |
| 14 | Shackles of Lost Sisters (278505) | 12.6 |  |  |  | 12.6 | 12.5 | 12.6 | top |  |
| 15 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | top |  |
| 16 | Sublime Wristguards (18497) | 12.4 |  |  |  | 12.4 | 12.5 | 12.5 | top, guide |  |
| 17 | Necropile Cuffs (14629) | 7.9 |  |  | 4.4 | 12.2 | 12.4 | 12.3 | top, guide |  |
| 18 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.2 |  |  |  | 12.2 | 12.0 | 12.2 | top |  |
| 19 | Mystical Bracers of Magic (10173, suffix 990235) | 12.2 |  |  |  | 12.2 | 12.0 | 12.2 | top |  |
| 20 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.2 |  |  |  | 12.2 | 12.0 | 12.2 | top |  |
| 21 | Dreadmist Bracers (16703) | 7.0 |  |  | 4.9 | 11.9 | 12.1 | 12.0 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Magister's Bindings (16683) | 5.6 |  |  | 4.9 | 10.5 | 11.5 | 10.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Runecloth Cuffs (254123) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | guide |  |
| 26 | Devout Bracers (16697) | 5.7 |  |  | 4.9 | 10.6 | 10.7 | 10.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Ironweave Bracers (22313) | 2.4 |  |  | 5.0 | 7.4 | 10.4 | 7.3 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Netherflame Cuffs (254065) | 10.2 |  |  |  | 10.2 | 10.2 | 10.2 | guide |  |
| 30 | Cultist's Cuffs (284104) | 10.1 |  |  |  | 10.1 | 10.0 | 10.2 | guide |  |
| 32 | Manacle Cuffs (11962) | 8.9 |  |  |  | 8.9 | 9.1 | 8.9 | guide |  |
| 34 | Funeral Cuffs (12626) | 7.8 |  |  |  | 7.8 | 8.1 | 7.9 | guide |  |
| 36 | Nethergeld Cuffs (254061) | 7.7 |  |  |  | 7.7 | 7.8 | 7.7 | guide |  |
| 37 | Earthenweave Cuffs (254131) | 7.0 |  |  |  | 7.0 | 6.9 | 7.0 | guide |  |
| 38 | Aristocratic Cuffs (12546) | 6.4 |  |  |  | 6.4 | 6.7 | 6.5 | guide |  |
| 39 | Wyrmthalak's Shackles (13958) | 6.4 |  |  |  | 6.4 | 6.4 | 6.5 | guide |  |
| 42 | Netherpearl Cuffs (254067) | 4.4 |  |  |  | 4.4 | 4.5 | 4.4 | guide |  |
| 44 | Magiskull Cuffs (13107) | 3.9 |  |  |  | 3.9 | 4.2 | 3.9 | guide |  |

## hands (29 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 32.3 |  |  |  | 32.3 | 32.5 | 32.3 | top, current | yes |
| 2 | Demonheart Gloves (280888) | 22.8 |  |  | 4.5 | 27.3 | 27.6 | 27.3 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Gloves (273941) | 19.6 |  |  | 4.5 | 24.1 | 24.4 | 24.1 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Deathmist Wraps (226911) | 14.2 |  |  | 3.3 | 17.5 | 23.4 | 17.3 | top, guide |  |
| 5 | Sandworm Skin Gloves (20716) | 23.3 |  |  |  | 23.3 | 23.1 | 23.4 | top |  |
| 6 | Grips of Tortured Worlds (278923) | 22.3 |  |  |  | 22.3 | 22.7 | 22.2 | top |  |
| 7 | Inferno Gloves (18408) | 22.7 |  |  |  | 22.7 | 22.5 | 22.7 | top, guide |  |
| 8 | Hands of Power (13253) | 21.0 |  |  |  | 21.0 | 20.9 | 21.1 | top, guide |  |
| 9 | Master's Gloves of Magic (10251, suffix 990447) | 20.3 |  |  |  | 20.3 | 20.0 | 20.3 | top, guide |  |
| 10 | Eternal Gloves of Magic (14333, suffix 990447) | 20.3 |  |  |  | 20.3 | 20.0 | 20.3 | top |  |
| 11 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 18.9 |  |  |  | 18.9 | 18.5 | 18.9 | top |  |
| 12 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | top |  |
| 13 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 18.2 |  |  |  | 18.2 | 17.9 | 18.2 | top |  |
| 14 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 18.2 |  |  |  | 18.2 | 17.9 | 18.2 | top |  |
| 15 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 18.2 |  |  |  | 18.2 | 17.9 | 18.2 | top |  |
| 16 | Gloves of Flourishing Grace (278407) | 17.8 |  |  |  | 17.8 | 18.1 | 17.8 | top |  |
| 17 | Earth Warder's Gloves (21318) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | top, guide |  |
| 18 | Councillor's Gloves of Magic (10099, suffix 990428) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 19 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 20 | Mystical Gloves of Magic (10176, suffix 990433) | 16.3 |  |  |  | 16.3 | 16.0 | 16.3 | top |  |
| 21 | Mana Shaping Handwraps (22256) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top, guide |  |
| 30 | Magister's Gloves (16684) | 9.6 |  |  | 4.9 | 14.5 | 14.8 | 14.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Dreadmist Wraps (16705) | 3.3 |  |  | 4.9 | 8.2 | 14.3 | 8.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Raider Handwraps (272097) | 12.8 |  |  |  | 12.8 | 13.3 | 12.9 | guide |  |
| 35 | Ironweave Gloves (22304) | 6.6 |  |  | 5.0 | 11.5 | 12.7 | 11.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Devout Gloves (16692) | 7.3 |  |  | 4.9 | 12.2 | 12.4 | 12.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Black Gloves (254101) | 6.4 |  |  |  | 6.4 | 6.6 | 6.4 | guide |  |
| 56 | Felcloth Gloves (18407) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | guide |  |
| 59 | Gloves of Shadowy Mist (18306) | 4.7 |  |  |  | 4.7 | 4.9 | 4.8 | guide |  |

## waist (31 of 323 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 25.2 |  |  |  | 25.2 | 31.2 | 25.1 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 25.8 |  |  |  | 25.8 | 26.0 | 25.8 | top, guide |  |
| 3 | Cincture of Possession (278428) | 21.8 |  |  |  | 21.8 | 23.5 | 21.8 | top |  |
| 4 | Magician's Cord (272393) | 21.0 |  |  |  | 21.0 | 21.3 | 21.1 | top, guide |  |
| 5 | Webwoven Sash (278659) | 14.9 |  |  |  | 14.9 | 20.8 | 14.7 | top, guide |  |
| 6 | Defiler's Cloth Girdle (20163) | 18.6 |  |  | 2.0 | 20.6 | 20.7 | 20.6 | top, guide |  |
| 7 | Belt of Restorative Gales (278272) | 20.1 |  |  |  | 20.1 | 20.3 | 20.3 | top |  |
| 8 | Deathmist Belt (226905) | 15.8 |  |  | 3.3 | 19.1 | 19.9 | 19.2 | top, guide |  |
| 9 | Defiance Waistcord (278986) | 18.5 |  |  |  | 18.5 | 18.9 | 18.6 | top |  |
| 10 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 18.9 |  |  |  | 18.9 | 18.5 | 18.9 | top |  |
| 11 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 18.9 |  |  |  | 18.9 | 18.5 | 18.9 | top |  |
| 12 | High Councillor's Sash of Magic (10144, suffix 990454) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | top, guide |  |
| 13 | Ban'thok Sash (11662) | 12.5 |  |  |  | 12.5 | 18.4 | 12.3 | top, guide |  |
| 14 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 18.2 |  |  |  | 18.2 | 17.9 | 18.2 | top |  |
| 15 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 18.2 |  |  |  | 18.2 | 17.9 | 18.2 | top |  |
| 16 | Dreadmist Belt (16702) | 12.3 |  |  | 4.9 | 17.2 | 17.7 | 17.3 | top, guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Frostwolf Cloth Belt (19090) | 17.2 |  |  |  | 17.2 | 17.2 | 17.2 | top, guide |  |
| 18 | Magister's Belt (16685) | 11.6 |  |  | 4.9 | 16.5 | 17.1 | 16.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Bonecaster's Belt of Magic (14304, suffix 990428) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 20 | Celestial Belt of Magic (14309, suffix 990428) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 21 | Councillor's Sash of Magic (10103, suffix 990433) | 16.3 |  |  |  | 16.3 | 16.0 | 16.3 | top |  |
| 22 | Mystical Belt of Magic (10180, suffix 990433) | 16.3 |  |  |  | 16.3 | 16.0 | 16.3 | top |  |
| 23 | Dustfeather Sash (12589) | 14.9 |  |  |  | 14.9 | 16.1 | 14.9 | guide |  |
| 29 | Valconian Sash (12083) | 14.1 |  |  |  | 14.1 | 13.9 | 14.1 | guide |  |
| 30 | Satyrmane Sash (17755) | 13.8 |  |  |  | 13.8 | 13.8 | 13.8 | guide |  |
| 31 | Oddly Magical Belt (18475) | 13.5 |  |  |  | 13.5 | 13.3 | 13.5 | guide |  |
| 32 | Thuzadin Sash (18740) | 13.2 |  |  |  | 13.2 | 13.4 | 13.3 | guide |  |
| 33 | Devout Belt (16696) | 8.1 |  |  | 4.9 | 12.9 | 13.4 | 13.1 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Ironweave Belt (22306) | 6.6 |  |  | 5.0 | 11.5 | 12.7 | 11.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Wisdom of the Timbermaw (19047) | 12.3 |  |  |  | 12.3 | 12.5 | 12.4 | guide |  |
| 50 | Black Waistcord (254087) | 5.9 |  |  |  | 5.9 | 6.0 | 5.9 | guide |  |

## legs (32 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 27.6 |  |  |  | 27.6 | 36.9 | 27.2 | top, guide |  |
| 2 | Demonheart Leggings (280886) | 23.9 |  |  | 4.5 | 28.4 | 36.2 | 28.2 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 3 | Moonscribe Trousers (278520) | 28.9 |  |  |  | 28.9 | 35.0 | 28.7 | top |  |
| 4 | Dreadspun Legwraps (278934) | 26.1 |  |  |  | 26.1 | 34.9 | 25.7 | top |  |
| 5 | Demonheart Leggings (273940) | 21.7 |  |  | 4.5 | 26.2 | 32.7 | 26.0 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 6 | Outrider's Silk Leggings (22747) | 28.2 |  |  |  | 28.2 | 28.3 | 28.3 | top, guide |  |
| 7 | Skyshroud Leggings (13170) | 27.4 |  |  |  | 27.4 | 27.3 | 27.4 | top, guide |  |
| 8 | High Councillor's Pants of Magic (10141, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top, guide |  |
| 9 | Master's Leggings of Magic (10252, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top |  |
| 10 | Eternal Sarong of Magic (14334, suffix 990558) | 26.8 |  |  |  | 26.8 | 26.4 | 26.9 | top |  |
| 11 | Deathmist Leggings (226910) | 17.1 |  |  | 3.3 | 20.4 | 26.4 | 20.2 | top, guide |  |
| 12 | Elegant Leggings of Magic (10217, suffix 990568) | 26.0 |  |  |  | 26.0 | 25.6 | 26.0 | top |  |
| 13 | Celestial Kilt of Magic (14315, suffix 990537) | 24.4 |  |  |  | 24.4 | 24.0 | 24.4 | top |  |
| 14 | Resplendent Sarong of Magic (14324, suffix 990537) | 24.4 |  |  |  | 24.4 | 24.0 | 24.4 | top |  |
| 15 | Councillor's Pants of Magic (10101, suffix 990527) | 23.6 |  |  |  | 23.6 | 23.2 | 23.6 | top |  |
| 16 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 23.6 |  |  |  | 23.6 | 23.2 | 23.6 | top |  |
| 17 | Legwraps of Gathering Flame (278970) | 22.5 |  |  |  | 22.5 | 22.8 | 22.5 | top |  |
| 18 | Mystical Leggings of Magic (10177, suffix 990298) | 22.8 |  |  |  | 22.8 | 22.4 | 22.8 | top |  |
| 19 | Arachnidian Legguards of Magic (14295, suffix 990298) | 22.8 |  |  |  | 22.8 | 22.4 | 22.8 | top |  |
| 20 | Lucid Slumber Leggings (278448) | 22.4 |  |  |  | 22.4 | 22.7 | 22.6 | top |  |
| 21 | The Postmaster's Trousers (13389) | 16.0 |  |  | 6.2 | 22.2 | 22.5 | 22.4 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 22 | Ghostweave Pants (14144) | 22.1 |  |  |  | 22.1 | 21.9 | 22.2 | guide |  |
| 25 | Spellshock Leggings (9484) | 21.2 |  |  |  | 21.2 | 21.1 | 21.2 | guide |  |
| 27 | Magister's Leggings (16687) | 10.5 |  |  | 4.9 | 15.4 | 21.0 | 15.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Spiritshroud Leggings (12965) | 20.1 |  |  |  | 20.1 | 20.3 | 20.2 | guide |  |
| 32 | Dreadmist Leggings (16699) | 14.3 |  |  | 4.9 | 19.2 | 19.4 | 19.3 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Threadbare Trousers (18346) | 19.4 |  |  |  | 19.4 | 19.1 | 19.4 | guide |  |
| 37 | Devout Skirt (16694) | 11.2 |  |  | 4.9 | 16.1 | 16.4 | 16.3 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Necropile Leggings (14632) | 11.7 |  |  | 4.4 | 16.1 | 16.4 | 16.2 | guide |  |
| 42 | Ironweave Pants (22303) | 4.4 |  |  | 5.0 | 9.4 | 15.4 | 9.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Leggings of Torment (22342) | 10.3 |  |  |  | 10.3 | 10.6 | 10.4 | guide |  |
| 60 | Felcloth Pants (14107) | 7.3 |  |  |  | 7.3 | 7.6 | 7.4 | guide |  |

## feet (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Boots (280889) | 19.9 |  |  | 4.5 | 24.4 | 24.5 | 24.5 | top, current: Demonheart Raiment: 3 piece bonus not modelled | yes |
| 2 | Demonheart Boots (273943) | 17.8 |  |  | 4.5 | 22.3 | 22.3 | 22.3 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Footpads of Final Judgment (278976) | 21.4 |  |  |  | 21.4 | 21.5 | 21.5 | top, conditional |  |
| 4 | Master's Boots of Magic (10247, suffix 990447) | 20.3 |  |  |  | 20.3 | 20.0 | 20.3 | top, guide |  |
| 5 | Footwraps of the Fallen Watch (278254) | 19.5 |  |  |  | 19.5 | 19.7 | 19.6 | top, conditional |  |
| 6 | Omnicast Boots (11822) | 19.1 |  |  |  | 19.1 | 19.1 | 19.2 | top, guide |  |
| 7 | Shriekstep Slippers (278463) | 11.0 |  |  |  | 11.0 | 18.9 | 10.7 | top, guide |  |
| 8 | High Councillor's Boots of Magic (10137, suffix 990454) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | top |  |
| 9 | Eternal Boots of Magic (14329, suffix 990454) | 18.7 |  |  |  | 18.7 | 18.4 | 18.7 | top |  |
| 10 | Fire Striders (13369) | 18.5 |  |  |  | 18.5 | 18.2 | 18.5 | top, guide |  |
| 11 | Dragonrider Boots (18102) | 18.2 |  |  |  | 18.2 | 18.3 | 18.3 | top, guide |  |
| 12 | Venomspew Footpads (275606) | 18.3 |  |  |  | 18.3 | 18.0 | 18.3 | top, guide |  |
| 13 | Necropile Boots (14631) | 13.7 |  |  | 4.4 | 18.1 | 18.2 | 18.1 | top, guide |  |
| 14 | Footwraps of Serenity (278455) | 17.7 |  |  |  | 17.7 | 18.1 | 17.8 | top |  |
| 15 | Elegant Boots of Magic (10211, suffix 990392) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | top |  |
| 16 | Celestial Slippers of Magic (14310, suffix 990392) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | top |  |
| 17 | Resplendent Boots of Magic (14319, suffix 990392) | 17.9 |  |  |  | 17.9 | 17.6 | 17.9 | top |  |
| 18 | The Postmaster's Treads (13391) | 11.3 |  |  | 6.2 | 17.6 | 17.8 | 17.6 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 19 | Deathmist Sandals (226908) | 14.1 |  |  | 3.3 | 17.4 | 17.5 | 17.5 | top, guide |  |
| 20 | Sayaadstep Sandals (278556) | 16.9 |  |  |  | 16.9 | 17.3 | 17.0 | top |  |
| 21 | Councillor's Boots of Magic (10095, suffix 990428) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top |  |
| 22 | Magister's Boots (16682) | 11.2 |  |  | 4.9 | 16.1 | 16.3 | 16.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Fiery Sandals (254111) | 15.0 |  |  |  | 15.0 | 15.0 | 15.0 | guide |  |
| 29 | Dreadmist Sandals (16704) | 9.9 |  |  | 4.9 | 14.8 | 14.9 | 14.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Ironweave Boots (22311) | 3.3 |  |  | 5.0 | 8.2 | 14.2 | 8.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Defiler's Cloth Boots (20159) | 12.1 |  |  | 2.0 | 14.0 | 14.1 | 14.1 | guide |  |
| 33 | Kayser's Boots of Precision (22231) | 7.8 |  |  |  | 7.8 | 13.9 | 7.6 | guide |  |
| 34 | Ghostweave Boots (254129) | 13.6 |  |  |  | 13.6 | 13.5 | 13.7 | guide |  |
| 38 | Devout Sandals (16691) | 6.5 |  |  | 4.9 | 11.4 | 11.7 | 11.5 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Ogreseer Tower Boots (13282) | 10.7 |  |  |  | 10.7 | 10.9 | 10.8 | guide |  |
| 53 | Stormcloth Boots (10039) | 6.9 |  |  |  | 6.9 | 6.8 | 6.9 | guide: set not in the sim |  |
| 55 | Maleki's Footwraps (18735) | 6.2 |  |  |  | 6.2 | 6.4 | 6.3 | guide |  |
| 56 | Black Sandals (254113) | 6.1 |  |  |  | 6.1 | 6.3 | 6.1 | guide |  |

## finger (31 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 19.1 |  |  |  | 19.1 | 27.1 | 18.9 | top, current | yes |
| 2 | Warden's Signet of Brilliance (275982) | 20.9 |  |  |  | 20.9 | 20.8 | 20.8 | top, current | yes |
| 3 | Band of the Bound Wyrm (278395) | 12.8 |  |  |  | 12.8 | 20.2 | 12.5 | top, guide |  |
| 4 | Eye of Orgrimmar (12545) | 18.5 |  |  |  | 18.5 | 19.1 | 18.5 | top, guide |  |
| 5 | The Postmaster's Seal (13392) | 12.0 |  |  | 6.2 | 18.2 | 18.2 | 18.3 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 6 | Watcher's Signet of Brilliance (275977) | 18.3 |  |  |  | 18.3 | 18.3 | 18.3 | top, guide |  |
| 7 | Ring of Violet Diamonds (278921) | 17.6 |  |  |  | 17.6 | 17.5 | 17.6 | top |  |
| 8 | Flaming Band of Intellect (12926, suffix 176) | 17.2 |  |  |  | 17.2 | 17.1 | 17.3 | top, guide |  |
| 9 | Rune Band of Wizardry (22339) | 11.1 |  |  |  | 11.1 | 16.7 | 10.9 | top, guide |  |
| 10 | Channeler's Ring (272406) | 10.5 |  |  |  | 10.5 | 16.5 | 10.3 | top, guide |  |
| 11 | Maiden's Circle (13001) | 16.4 |  |  |  | 16.4 | 16.4 | 16.5 | top, guide |  |
| 12 | Don Mauricio's Band of Domination (22433) | 15.0 |  |  |  | 15.0 | 15.1 | 15.0 | top, guide |  |
| 13 | Jereman's Bauble (275738) | 14.9 |  |  |  | 14.9 | 14.9 | 14.9 | top, guide |  |
| 14 | Band of the Damned (276073) | 14.8 |  |  |  | 14.8 | 14.9 | 14.9 | top, guide |  |
| 15 | Dragonslayer's Signet (18403) | 14.2 |  |  |  | 14.2 | 14.5 | 14.2 | top |  |
| 16 | Tracker's Signet of Brilliance (275973) | 14.1 |  |  |  | 14.1 | 14.2 | 14.1 | top, guide |  |
| 17 | Astraea's Promise (278498) | 13.9 |  |  |  | 13.9 | 14.1 | 14.1 | top |  |
| 18 | Don Rodrigo's Band (21563) | 11.9 |  |  |  | 11.9 | 13.7 | 11.8 | top, guide |  |
| 19 | Nighthunt Signet (278547) | 13.5 |  |  |  | 13.5 | 13.5 | 13.5 | top |  |
| 20 | Ring of Feral Hunger (279512) | 13.2 |  |  |  | 13.2 | 13.2 | 13.2 | top |  |
| 21 | Darkened Apotheosis Signet (280213) | 12.9 |  |  |  | 12.9 | 12.9 | 12.9 | top |  |
| 22 | Initiate's Signet of Brilliance (275969) | 12.4 |  |  |  | 12.4 | 12.5 | 12.4 | top, guide |  |
| 23 | Advisor's Ring (19518) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top, guide |  |
| 24 | Blood of the Martyr (17045) | 12.3 |  |  |  | 12.3 | 12.3 | 12.3 | top, guide |  |
| 26 | Don Julio's Band (19325) | 6.3 |  |  |  | 6.3 | 12.3 | 6.0 | guide |  |
| 36 | Gloomrunner's Ring (278426) | 0.9 |  |  |  | 0.9 | 9.6 | 0.5 | guide |  |
| 38 | Ring of Demonic Guile (18314) | 2.9 |  |  |  | 2.9 | 9.1 | 2.8 | guide |  |
| 39 | Blessed Band of Light (272407) | 8.9 |  |  |  | 8.9 | 8.8 | 8.9 | guide |  |
| 40 | Runed Ring of Intellect (862, suffix 214) | 8.7 |  |  |  | 8.7 | 8.9 | 8.7 | guide |  |
| 46 | Loop of Lingering Echoes (278433) | 7.6 |  |  |  | 7.6 | 7.9 | 7.6 | conditional |  |
| 160 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (70 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Weakness Analyzer (272438) | 14.6 | 2.4 |  |  | 17.0 | 16.8 | 17.0 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.6 |  |  | 16.6 | 16.6 | 16.6 | top, current | yes |
| 3 | Cannonball Runner (13382) | 0.1 | 13.0 |  |  | 13.1 | 16.0 | 13.0 | top, conditional |  |
| 4 | Prism of Duality (278304) | 0.3 | 7.9 |  |  | 8.2 | 15.2 | 7.9 | top, guide |  |
| 5 | Royal Seal of Eldre'Thalas (18467) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top, guide |  |
| 6 | Infernal Lasso (219345) | 6.5 | 6.4 |  |  | 12.9 | 12.8 | 12.9 | top |  |
| 7 | Blackhand's Breadth (13965) | 5.7 | 7.0 |  |  | 12.7 | 12.8 | 12.6 | top, conditional |  |
| 8 | Briarwood Reed (12930) | 12.2 |  |  |  | 12.2 | 12.0 | 12.2 | top, guide |  |
| 9 | Pimgib's Collar (18354) | 10.1 |  |  |  | 10.1 | 10.4 | 10.2 | top, guide |  |
| 10 | Jewel of the Guard Captain (270225) | 9.4 |  |  |  | 9.4 | 9.3 | 9.3 | top, conditional |  |
| 11 | Draconic Infused Emblem (22268) | 0.0 | 9.3 |  |  | 9.3 | 9.3 | 9.3 | top, guide |  |
| 12 | Zarla's Snack Pouch (276744) | 8.9 |  |  |  | 8.9 | 8.8 | 9.0 | top |  |
| 13 | Second Wind (11819) | 4.1 | 4.6 |  |  | 8.7 | 8.6 | 8.7 | top, guide |  |
| 14 | Everlook Delivery Bot (274760) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | top, guide |  |
| 15 | Inverted Stopwatch (278975) | 7.9 |  |  |  | 7.9 | 8.0 | 8.1 | top |  |
| 16 | Barov Peasant Caller (14022) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 17 | Left Tusk of Umbrinoth (278990) | 0.3 |  |  |  | 0.3 | 6.7 | 0.0 | top, conditional |  |
| 18 | Eye of the Beast (13968) | 5.7 | 0.7 |  |  | 6.4 | 6.6 | 6.4 | top, guide |  |
| 19 | Bolt's Charged Eyeball (280032) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top, conditional |  |
| 20 | Smolderweb's Eye (13213) | 0.2 |  |  |  | 0.2 | 6.0 | 0.0 | top, guide |  |
| 21 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 22 | Serenity Field (272439) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | top |  |
| 23 | Smokey's Lighter (13171) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | conditional |  |
| 26 | Rune of the Guard Captain (19120) | 0.2 |  |  |  | 0.2 | 4.2 | 0.0 | guide |  |
| 35 | Ankh of Life (1713) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | unvalued: unmodelled use |  |
| 37 | Golden Banana (270226) | 0.0 | 0.5 |  |  | 0.5 | 0.5 | 0.5 | conditional |  |
| 38 | Defiler's Talisman (20072) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | unvalued: unmodelled use |  |
| 39 | Defiler's Talisman (21115) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 41 | Seed of Eternity (278208) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 46 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 56 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 58 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 78 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 90 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 101 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 105 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 113 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 115 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 117 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 122 | Flamebreak Talisman (280071) | 0.0 | -0.2 |  |  | -0.2 | -0.2 | -0.2 | conditional |  |

## mainhand (46 of 617 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 96.2 | 4.8 |  |  | 101.1 | 100.6 | 101.1 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 97.1 |  |  |  | 97.1 | 96.8 | 97.6 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 86.9 |  |  |  | 86.9 | 86.4 | 86.8 | top, top two-hand, guide |  |
| 4 | Eventide Blade (278221) | 85.4 |  |  |  | 85.4 | 84.4 | 85.4 | top, top one-hand, current | yes |
| 5 | Astralthorn Dagger (278454) | 83.5 |  |  |  | 83.5 | 83.3 | 83.5 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 75.4 |  |  |  | 75.4 | 80.2 | 75.2 | top, top one-hand |  |
| 7 | Elemental Mage Staff (944) | 77.9 |  |  |  | 77.9 | 79.9 | 78.0 | top, top two-hand, guide |  |
| 8 | Mindfang (20214) | 77.6 |  |  |  | 77.6 | 76.7 | 77.6 | top, top one-hand, guide |  |
| 9 | Headmaster's Charge (13937) | 75.3 | 1.7 |  |  | 77.0 | 76.0 | 77.1 | top, top two-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 70.7 |  |  |  | 70.7 | 72.5 | 70.9 | top, top two-hand |  |
| 11 | Rod of the Ogre Magi (18534) | 69.6 |  |  |  | 69.6 | 69.3 | 69.7 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 64.1 |  |  |  | 64.1 | 69.4 | 63.9 | top, top two-hand, guide |  |
| 13 | Stoneflower Staff (18353) | 67.7 |  |  |  | 67.7 | 67.5 | 67.8 | top, top two-hand, guide |  |
| 14 | Whiteout Staff (19101) | 66.5 |  |  |  | 66.5 | 66.1 | 66.6 | top, top two-hand, guide |  |
| 15 | Staff of Sorrow (280082) | 58.2 |  |  |  | 58.2 | 66.5 | 58.0 | top, top two-hand, guide |  |
| 16 | Gallowsbough (278664) | 65.9 |  |  |  | 65.9 | 66.0 | 66.0 | top, top two-hand |  |
| 17 | Witchblade (13964) | 65.0 |  |  |  | 65.0 | 65.6 | 65.1 | top, top one-hand, guide |  |
| 18 | Felbrand (278985) | 64.3 |  |  |  | 64.3 | 63.8 | 64.5 | top, top one-hand |  |
| 19 | Trindlehaven Staff (13161) | 63.6 |  |  |  | 63.6 | 63.5 | 63.8 | top, guide |  |
| 20 | Darkspear Insurgent's Spellblade (272083) | 61.4 |  |  |  | 61.4 | 60.8 | 61.5 | top, top one-hand, guide |  |
| 21 | Grove Subjugator's Blade (287034) | 60.8 |  |  |  | 60.8 | 60.1 | 60.7 | top, top one-hand, guide |  |
| 24 | Mind Carver (18396) | 58.6 |  |  |  | 58.6 | 57.7 | 58.6 | top one-hand, guide |  |
| 25 | Blade of Necromancy (22332) | 58.6 |  |  |  | 58.6 | 57.7 | 58.6 | top one-hand |  |
| 27 | Blade of Eternal Darkness (17780) | 50.4 | 6.8 |  |  | 57.2 | 56.5 | 57.3 | guide |  |
| 28 | Spire of the Stoneshaper (12532) | 56.5 |  |  |  | 56.5 | 56.0 | 56.5 | unvalued: unmodelled use |  |
| 30 | Inventor's Focal Sword (17719) | 54.5 |  |  |  | 54.5 | 53.9 | 54.5 | guide |  |
| 32 | Arbiter's Blade (11784) | 50.3 |  |  |  | 50.3 | 53.8 | 50.2 | guide |  |
| 38 | Holy War Sword of Magic (15221, suffix 990634) | 48.9 |  |  |  | 48.9 | 48.5 | 49.0 | guide |  |
| 44 | Solstice Staff of Magic (15278, suffix 990713) | 47.8 |  |  |  | 47.8 | 47.7 | 47.9 | guide |  |
| 79 | Blade of the New Moon (18372) | 16.8 |  |  |  | 16.8 | 16.7 | 16.8 | guide |  |
| 83 | Secare'alas, Edge of Shattering Skies (278461) | 0.6 |  |  |  | 0.6 | 8.2 | 0.3 | conditional |  |
| 86 | Yjn'raathma, Sword of the Still Wind (278224) | 0.5 |  |  |  | 0.5 | 6.9 | 0.2 | conditional |  |
| 87 | Ironwood Blade (279259) | 0.7 |  |  |  | 0.7 | 6.5 | 0.5 | guide |  |
| 138 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 140 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 144 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 145 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 147 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 148 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 149 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 153 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 163 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 172 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 177 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 192 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 193 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 542 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 20.7 | 31.5 |  |  | 52.2 | 52.3 | 52.3 | top | yes |
| 2 | Book of the Dead (13353) | 6.9 | 31.5 |  |  | 38.4 | 38.8 | 38.5 | top, guide |  |
| 3 | Therazane's Touch (19315) | 23.6 |  |  |  | 23.6 | 23.2 | 23.6 | top, current |  |
| 4 | Tome of Fiery Arcana (19311) | 23.3 |  |  |  | 23.3 | 22.9 | 23.3 | top, guide |  |
| 5 | Spirit of Aquementas (11904) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top, guide |  |
| 6 | Obsidian Bauble (18316) | 17.0 |  |  |  | 17.0 | 17.0 | 17.0 | top, guide |  |
| 7 | Tome of the Lost (22253) | 16.4 |  |  |  | 16.4 | 16.4 | 16.5 | top, guide |  |
| 8 | High Councillor's Scepter of Magic (15941, suffix 990400) | 15.5 |  |  |  | 15.5 | 15.2 | 15.5 | top, guide |  |
| 9 | Master's Rod of Magic (15942, suffix 990400) | 15.5 |  |  |  | 15.5 | 15.2 | 15.5 | top |  |
| 10 | Eternal Rod of Magic (15989, suffix 990400) | 15.5 |  |  |  | 15.5 | 15.2 | 15.5 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 15 | Drakestone of Fiery Wrath (10796, suffix 1889) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 16 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 17 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 18 | Opulent Scepter of Magic (15984, suffix 990225) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top |  |
| 19 | Arachnidian Branch of Magic (15985, suffix 990225) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top |  |
| 20 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | top |  |
| 21 | Despair's End (278405) | 12.3 |  |  |  | 12.3 | 12.4 | 12.3 | top, guide |  |
| 27 | Scepter of Interminable Focus (22329) | 7.9 |  |  |  | 7.9 | 11.2 | 7.8 | guide |  |
| 28 | Lei of the Lifegiver (19312) | 10.9 |  |  |  | 10.9 | 11.0 | 11.0 | guide |  |
| 45 | Tome of Shadow Force (19309) | 6.0 |  |  |  | 6.0 | 6.0 | 6.0 | guide |  |
| 48 | Globe of D'sak (13261) | 5.1 |  |  |  | 5.1 | 5.3 | 5.1 | guide |  |
| 49 | Testament of Hope (13315) | 5.1 |  |  |  | 5.1 | 5.1 | 5.1 | unvalued: unmodelled use |  |
| 55 | Tome of Sacrifice (18602) | 2.9 |  |  |  | 2.9 | 2.9 | 2.9 | guide |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 1.8 |  |  |  | 1.8 | 2.0 | 1.9 | guide: unmodelled use |  |
| 67 | Furbolg Medicine Pouch (16768) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |

## ranged (22 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 13.1 |  |  |  | 13.1 | 13.0 | 13.1 | top, current | yes |
| 2 | Bonecreeper Stylus (13938) | 10.0 |  |  |  | 10.0 | 10.0 | 10.0 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 9.5 |  |  |  | 9.5 | 9.5 | 9.5 | top |  |
| 4 | Ritssyn's Wand of Bad Mojo (22408) | 9.1 |  |  |  | 9.1 | 9.0 | 9.1 | top, guide |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 8.9 |  |  |  | 8.9 | 8.8 | 9.0 | top, guide |  |
| 6 | Oblivion's Touch (18761) | 8.8 |  |  |  | 8.8 | 8.8 | 8.8 | top, guide |  |
| 7 | Pyric Caduceus (11748) | 8.3 |  |  |  | 8.3 | 8.2 | 8.3 | top, guide |  |
| 8 | Felflick's Fire Flicker (275837) | 7.7 |  |  |  | 7.7 | 7.9 | 7.7 | top, guide |  |
| 9 | Glowstar Rod of Magic (15281, suffix 990148) | 7.3 |  |  |  | 7.3 | 7.2 | 7.3 | top |  |
| 10 | Dragon Finger of Magic (15282, suffix 990148) | 7.3 |  |  |  | 7.3 | 7.2 | 7.3 | top, guide |  |
| 11 | Lethtendris's Wand (18301) | 7.3 |  |  |  | 7.3 | 7.2 | 7.3 | top, guide |  |
| 12 | Greater Eternal Wand (249237) | 7.3 |  |  |  | 7.3 | 7.2 | 7.3 | top, guide |  |
| 13 | Wand of Pale Light (278305) | 6.9 |  |  |  | 6.9 | 6.8 | 6.9 | top |  |
| 14 | Ivory Wand of Magic (15279, suffix 990189) | 6.5 |  |  |  | 6.5 | 6.4 | 6.5 | top |  |
| 15 | Wizard's Hand of Magic (15280, suffix 990189) | 6.5 |  |  |  | 6.5 | 6.4 | 6.5 | top |  |
| 16 | Lesser Eternal Wand (249232) | 6.5 |  |  |  | 6.5 | 6.4 | 6.5 | top, guide |  |
| 17 | Torch of Light (279246) | 5.4 |  |  |  | 5.4 | 5.4 | 5.4 | top, guide |  |
| 18 | Noxious Shooter (17745) | 4.3 |  |  |  | 4.3 | 4.2 | 4.3 | top, guide |  |
| 19 | Wand of Eternal Light (22254) | 4.0 |  |  |  | 4.0 | 4.2 | 4.0 | top, guide |  |
| 20 | Tidesong Wand (276735) | 3.8 |  |  |  | 3.8 | 4.0 | 3.8 | top, guide |  |
| 21 | Satyr's Touch (287036) | 0.5 |  |  |  | 0.5 | 3.4 | 0.4 | guide |  |
| 24 | Skul's Ghastly Touch (13396) | 2.6 |  |  |  | 2.6 | 2.6 | 2.6 | guide |  |

