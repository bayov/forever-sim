# Shortlist: demonology

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `03b3f1a79fa910fb480a`, in 47s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.2% (below 17% spell hit).

Final set: spell hit 16.7% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 9.1555, SpellHaste 7.0058, Hit 4.3661, SpellPenetration 1.2777, SpellPower 0.8080, SpellDamage 0.8080
- below 17% spell hit: Hit 10.0378, Crit 9.1555, SpellHaste 6.5785, SpellPenetration 1.2811, SpellPower 0.7903, SpellDamage 0.7903
- above 17% spell hit: Crit 9.4940, SpellHaste 6.2770, SpellPenetration 1.2920, SpellPower 0.8149, SpellDamage 0.8149, ShadowPower 0.8146

## head (36 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Skullcap (280887) | 32.7 |  |  | 5.9 | 38.5 | 44.9 | 33.5 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Crown of the Hollow Queen (278615) | 36.6 |  |  |  | 36.6 | 42.3 | 32.1 | top, current | yes |
| 3 | Shawl of the Seventh Vision (279484) | 35.7 |  |  |  | 35.7 | 39.9 | 31.1 | top |  |
| 4 | Tempestwing Circlet (278280) | 38.5 |  |  |  | 38.5 | 38.5 | 38.2 | top |  |
| 5 | Spellweaver's Turban (22267) | 32.3 |  |  |  | 32.3 | 36.7 | 27.7 | top, guide |  |
| 6 | Deathmist Mask (226909) | 25.5 |  |  | 3.4 | 29.0 | 35.1 | 24.2 | top, guide |  |
| 7 | Hood of Twisted Renewal (278247) | 34.1 |  |  |  | 34.1 | 33.7 | 33.8 | top |  |
| 8 | Eternal Crown of Shadow Wrath (14332, suffix 1865) | 33.1 |  |  |  | 33.1 | 32.4 | 33.4 | top |  |
| 9 | High Councillor's Circlet of Shadow Wrath (10139, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 10 | Master's Hat of Shadow Wrath (10250, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top, guide |  |
| 11 | Celestial Crown of Shadow Wrath (14312, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 12 | Resplendent Circlet of Shadow Wrath (14322, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 13 | Circlet of Preserved Moments (278940) | 30.6 |  |  |  | 30.6 | 30.9 | 30.2 | top |  |
| 14 | Nemesis Skullcap (16929) | 30.9 |  |  |  | 30.9 | 30.5 | 30.5 | top |  |
| 15 | Elegant Circlet of Shadow Wrath (10219, suffix 1862) | 29.9 |  |  |  | 29.9 | 29.2 | 30.1 | top |  |
| 16 | Bonecaster's Crown of Shadow Wrath (14307, suffix 1862) | 29.9 |  |  |  | 29.9 | 29.2 | 30.1 | top |  |
| 17 | Councillor's Circlet of Shadow Wrath (10097, suffix 1861) | 29.1 |  |  |  | 29.1 | 28.4 | 29.3 | top |  |
| 18 | Mystical Headwrap of Shadow Wrath (10175, suffix 1861) | 29.1 |  |  |  | 29.1 | 28.4 | 29.3 | top |  |
| 19 | Arachnidian Circlet of Shadow Wrath (14293, suffix 1861) | 29.1 |  |  |  | 29.1 | 28.4 | 29.3 | top |  |
| 20 | Crimson Felt Hat (18727) | 28.0 |  |  |  | 28.0 | 27.2 | 27.6 | top, guide |  |
| 21 | Felcloth Hood (14111) | 27.0 |  |  |  | 27.0 | 26.8 | 27.0 | top, guide |  |
| 23 | The Postmaster's Band (13390) | 20.0 |  |  | 6.2 | 26.2 | 26.2 | 25.4 | guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 24 | Brewmancer Nightcap (276877) | 25.6 |  |  |  | 25.6 | 25.4 | 25.7 | guide |  |
| 28 | Dreadmist Mask (16698) | 18.9 |  |  | 4.8 | 23.7 | 23.5 | 22.9 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Magister's Crown (16686) | 17.2 |  |  | 4.8 | 22.0 | 22.8 | 21.4 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Spellpower Goggles Xtreme Plus (15999) | 21.8 |  |  |  | 21.8 | 21.3 | 22.0 | guide |  |
| 31 | Cowl of Dark Ambition (280072) | 21.4 |  |  |  | 21.4 | 21.5 | 21.2 | guide |  |
| 32 | Dreamweave Circlet (10041) | 20.9 |  |  |  | 20.9 | 20.2 | 20.4 | guide |  |
| 34 | Crown of Maldazzar (284065) | 19.4 |  |  |  | 19.4 | 19.0 | 19.6 | guide |  |
| 35 | Dragonskin Cowl of Arcane Resistance (22225, suffix 1320) | 18.7 |  |  |  | 18.7 | 18.8 | 18.5 | guide |  |
| 37 | Headdress of the Damned (260195) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | guide |  |
| 38 | Devout Crown (16693) | 13.8 |  |  | 4.8 | 18.6 | 18.4 | 17.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironweave Cowl (22302) | 13.0 |  |  | 5.0 | 18.0 | 18.3 | 17.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Mooncloth Circlet (14140) | 15.2 |  |  |  | 15.2 | 14.1 | 14.8 | guide |  |
| 67 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 28.3 |  |  |  | 28.3 | 34.2 | 23.5 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 25.1 |  |  |  | 25.1 | 24.9 | 25.6 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 13.8 |  |  |  | 13.8 | 19.6 | 9.4 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 13.5 |  |  |  | 13.5 | 19.2 | 9.5 | top |  |
| 5 | Orb of the Darkmoon (19426) | 18.6 |  |  |  | 18.6 | 17.7 | 18.4 | top, guide |  |
| 6 | Dark Advisor's Pendant (18691) | 18.4 |  |  |  | 18.4 | 18.3 | 18.3 | top, guide |  |
| 7 | Hunter's Trophy (278980) | 7.0 |  |  |  | 7.0 | 16.1 | 0.0 | top, conditional |  |
| 8 | Whisperchain Amulet (278453) | 15.6 |  |  |  | 15.6 | 15.5 | 16.0 | top |  |
| 9 | Star of Mystaria (12103) | 8.3 |  |  |  | 8.3 | 15.5 | 2.2 | top, guide |  |
| 10 | Skywarden Pendant (278298) | 8.9 |  |  |  | 8.9 | 14.6 | 4.7 | top |  |
| 11 | Lady Maye's Pendant (14558) | 14.1 |  |  |  | 14.1 | 14.5 | 13.8 | top |  |
| 12 | Emberfury Talisman (12929) | 14.0 |  |  |  | 14.0 | 13.9 | 14.4 | top, guide |  |
| 13 | Umbrinoth's Heart (278913) | 14.4 |  |  |  | 14.4 | 13.8 | 13.8 | top |  |
| 14 | Locket of Forbidden Love (279498) | 13.7 |  |  |  | 13.7 | 13.7 | 14.2 | top |  |
| 15 | Beads of Ogre Mojo (22149) | 13.8 |  |  |  | 13.8 | 14.0 | 13.6 | top, guide |  |
| 16 | Horn of Ve'han (275736) | 5.7 |  |  |  | 5.7 | 13.0 | 0.0 | top |  |
| 17 | Tempest Talisman (18317) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | top, guide |  |
| 18 | Conqueror's Pendant (270126) | 12.9 |  |  |  | 12.9 | 12.6 | 12.7 | top |  |
| 19 | Demon Worshipper's Necklace (287035) | 12.5 |  |  |  | 12.5 | 12.7 | 12.3 | top, guide |  |
| 20 | Archlight Talisman (15856) | 12.5 |  |  |  | 12.5 | 12.6 | 12.3 | top, guide |  |
| 21 | Seed of Unreason (278271) | 11.6 |  |  |  | 11.6 | 11.9 | 11.8 | top |  |
| 22 | Museum Keeper's Chain (281636) | 11.7 |  |  |  | 11.7 | 11.8 | 11.5 | top, guide |  |
| 23 | Illegible Dogtags (274384) | 11.6 |  |  |  | 11.6 | 11.5 | 11.6 | top, guide |  |
| 24 | Anastari Heirloom (18728) | 11.4 |  |  |  | 11.4 | 11.3 | 11.5 | top, guide |  |
| 25 | Jeweled Amulet of Cainwyn (1443) | 10.8 |  |  |  | 10.8 | 10.7 | 10.1 | top |  |
| 30 | Courier's Clasp (279833) | 9.9 |  |  |  | 9.9 | 9.7 | 9.5 | conditional |  |
| 31 | Frost's Whisper Pendant (281281) | 9.7 |  |  |  | 9.7 | 9.5 | 9.8 | top |  |
| 69 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 0.7 | 1.0 | unvalued: unmodelled use |  |
| 70 | Lady Alizabeth's Pendant (13002) | 1.5 |  |  |  | 1.5 | 0.7 | 1.0 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (37 of 352 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 36.7 |  |  |  | 36.7 | 44.8 | 30.7 | top, current | yes |
| 2 | Demonheart Spaulders (280882) | 30.3 |  |  | 5.9 | 36.2 | 42.0 | 32.0 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | Demonheart Spaulders (273942) | 26.6 |  |  | 5.9 | 32.5 | 37.7 | 28.7 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Dreamless Sky Epaulets (278441) | 28.3 |  |  |  | 28.3 | 36.5 | 21.9 | top |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 35.1 |  |  |  | 35.1 | 35.1 | 35.3 | top, guide |  |
| 6 | Mantle of the Timbermaw (19050) | 26.5 |  |  |  | 26.5 | 26.6 | 26.7 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 24.4 |  |  |  | 24.4 | 25.1 | 24.3 | top |  |
| 8 | High Councillor's Mantle of Shadow Wrath (10142, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top |  |
| 9 | Master's Mantle of Shadow Wrath (10253, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top, guide |  |
| 10 | Resplendent Epaulets of Shadow Wrath (14325, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top |  |
| 11 | Eternal Spaulders of Shadow Wrath (14335, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top |  |
| 12 | Elegant Mantle of Shadow Wrath (10210, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 13 | Celestial Pauldrons of Shadow Wrath (14316, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 14 | Felcloth Shoulders (14112) | 21.5 |  |  |  | 21.5 | 20.8 | 21.5 | top, guide |  |
| 15 | Councillor's Shoulders of Shadow Wrath (10100, suffix 1854) | 21.0 |  |  |  | 21.0 | 20.5 | 21.2 | top |  |
| 16 | Mystical Mantle of Shadow Wrath (10172, suffix 1854) | 21.0 |  |  |  | 21.0 | 20.5 | 21.2 | top |  |
| 17 | Bonecaster's Spaulders of Shadow Wrath (14298, suffix 1854) | 21.0 |  |  |  | 21.0 | 20.5 | 21.2 | top |  |
| 18 | Argent Shoulders (19059) | 20.9 |  |  |  | 20.9 | 20.1 | 20.8 | top, guide |  |
| 19 | Burial Shawl (18681) | 20.6 |  |  |  | 20.6 | 20.7 | 20.4 | top, guide |  |
| 20 | Deathmist Mantle (226912) | 16.7 |  |  | 3.4 | 20.1 | 20.4 | 19.9 | top, guide |  |
| 21 | Shroud of the Nathrezim (18720) | 20.0 |  |  |  | 20.0 | 20.0 | 19.8 | guide |  |
| 25 | Defiler's Epaulets (20176) | 15.2 |  |  | 2.8 | 18.0 | 18.7 | 17.8 | guide |  |
| 27 | Dreadmist Mantle (16701) | 13.0 |  |  | 4.8 | 17.9 | 18.2 | 17.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Magister's Mantle (16689) | 12.5 |  |  | 4.8 | 17.4 | 17.9 | 17.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Darkspear Shoulderpads (272103) | 17.2 |  |  |  | 17.2 | 17.8 | 16.6 | guide |  |
| 30 | Thuzadin Mantle (22412) | 17.1 |  |  |  | 17.1 | 17.4 | 16.8 | guide |  |
| 31 | Deadwalker Mantle (14538) | 16.8 |  |  |  | 16.8 | 16.8 | 16.6 | guide |  |
| 32 | Soulstealer Mantle (13374) | 10.4 |  |  |  | 10.4 | 16.8 | 5.6 | guide |  |
| 33 | Necropile Mantle (14633) | 11.2 |  |  | 5.3 | 16.5 | 16.1 | 16.0 | guide |  |
| 34 | Sunderseer Mantle (13185) | 16.1 |  |  |  | 16.1 | 15.9 | 15.4 | guide |  |
| 35 | Rotgrip Mantle (17732) | 15.5 |  |  |  | 15.5 | 15.8 | 15.2 | guide |  |
| 36 | Ironweave Mantle (22305) | 10.3 |  |  | 5.0 | 15.3 | 15.5 | 15.1 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Kentic Amice (11624) | 15.5 |  |  |  | 15.5 | 15.3 | 15.1 | guide |  |
| 38 | Devout Mantle (16695) | 9.9 |  |  | 4.8 | 14.8 | 14.9 | 14.0 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Runecloth Shoulders (13867) | 13.8 |  |  |  | 13.8 | 14.1 | 13.6 | guide |  |
| 42 | Ghostweave Mantle (254127) | 13.3 |  |  |  | 13.3 | 12.4 | 13.0 | guide |  |
| 60 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (30 of 947 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 22.9 |  |  |  | 22.9 | 29.1 | 18.0 | top, current | yes |
| 2 | Decayer's Drape (278270) | 23.7 |  |  |  | 23.7 | 29.1 | 19.5 | top |  |
| 3 | Arcanoweave Cloak (272411) | 19.5 |  |  |  | 19.5 | 25.1 | 15.1 | top, guide |  |
| 4 | Drape of the Black March (278917) | 22.7 |  |  |  | 22.7 | 22.7 | 23.1 | top |  |
| 5 | Sapphiron Drape (17078) | 22.2 |  |  |  | 22.2 | 22.2 | 22.2 | top |  |
| 6 | Fel Cape (279269) | 21.3 |  |  |  | 21.3 | 21.0 | 21.7 | top, guide |  |
| 7 | Cloak of Wild Majesty (280205) | 19.9 |  |  |  | 19.9 | 19.0 | 18.3 | top |  |
| 8 | Eskhandar's Pelt (18204) | 13.5 |  |  |  | 13.5 | 19.2 | 9.5 | top, conditional |  |
| 9 | Archivist Cape of Shadow Wrath (13386, suffix 1851) | 17.7 |  |  |  | 17.7 | 17.8 | 18.0 | top, guide |  |
| 10 | High Councillor's Cloak of Shadow Wrath (10138, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 11 | Master's Cloak of Shadow Wrath (10249, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top, guide |  |
| 12 | Adventurer's Cape of Shadow Wrath (10258, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 13 | Masterwork Cape of Shadow Wrath (10267, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 14 | Eternal Cloak of Shadow Wrath (14331, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 15 | Supreme Cape of Shadow Wrath (15437, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 16 | Mighty Cloak of Shadow Wrath (10148, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 17 | Mercurial Cloak of Shadow Wrath (10159, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 18 | Elegant Cloak of Shadow Wrath (10212, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 19 | Nightshade Cloak of Shadow Wrath (10224, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 20 | Resplendent Cloak of Shadow Wrath (14321, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 21 | Magnificent Cloak of Shadow Wrath (15671, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 22 | Triumphant Cloak of Shadow Wrath (15681, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 33 | Hide of the Wild (18510) | 14.1 |  |  |  | 14.1 | 14.1 | 14.0 | guide |  |
| 39 | Spritecaster Cape (11623) | 13.6 |  |  |  | 13.6 | 13.2 | 13.3 | guide |  |
| 40 | Amplifying Cloak (18350) | 13.5 |  |  |  | 13.5 | 12.5 | 13.1 | guide |  |
| 41 | Shroud of the Exile (15421) | 13.2 |  |  |  | 13.2 | 12.9 | 12.8 | guide |  |
| 44 | Deep Woodlands Cloak (19121) | 12.2 |  |  |  | 12.2 | 12.2 | 12.1 | guide |  |
| 46 | Frostwolf Advisor's Cloak (19085) | 11.3 |  |  |  | 11.3 | 11.1 | 11.4 | guide |  |
| 52 | Cloak of the Cosmos (18389) | 9.5 |  |  |  | 9.5 | 9.8 | 9.3 | guide |  |
| 54 | Runecloth Cloak (13860) | 9.5 |  |  |  | 9.5 | 9.6 | 9.4 | guide |  |

## chest (35 of 837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Demonheart Robes (280883) | 30.8 |  |  | 5.9 | 36.7 | 48.8 | 27.3 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 2 | Robe of Withered Boughs (278236) | 36.3 |  |  |  | 36.3 | 47.5 | 27.5 | top, current | yes |
| 3 | Robe of the Void (14153) | 39.7 |  |  |  | 39.7 | 39.1 | 39.8 | top, guide: unmodelled use |  |
| 4 | Vest of Unshackled Beasts (278541) | 37.0 |  |  |  | 37.0 | 37.2 | 36.8 | top, conditional |  |
| 5 | Robe of Winter Night (14136) | 35.6 |  |  |  | 35.6 | 35.3 | 35.6 | top, guide |  |
| 6 | Robes of Dark Summons (280057) | 24.8 |  |  |  | 24.8 | 34.7 | 17.1 | top, guide |  |
| 7 | High Councillor's Tunic of Shadow Wrath (10135, suffix 1865) | 33.1 |  |  |  | 33.1 | 32.4 | 33.4 | top |  |
| 8 | High Councillor's Robe of Shadow Wrath (10143, suffix 1865) | 33.1 |  |  |  | 33.1 | 32.4 | 33.4 | top |  |
| 9 | Master's Vest of Shadow Wrath (10246, suffix 1865) | 33.1 |  |  |  | 33.1 | 32.4 | 33.4 | top, guide |  |
| 10 | Master's Robe of Shadow Wrath (10254, suffix 1865) | 33.1 |  |  |  | 33.1 | 32.4 | 33.4 | top |  |
| 11 | Eternal Chestguard of Shadow Wrath (14328, suffix 1865) | 33.1 |  |  |  | 33.1 | 32.4 | 33.4 | top |  |
| 12 | Eternal Wraps of Shadow Wrath (14336, suffix 1865) | 33.1 |  |  |  | 33.1 | 32.4 | 33.4 | top |  |
| 13 | Elegant Robes of Shadow Wrath (10215, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 14 | Elegant Tunic of Shadow Wrath (10218, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 15 | Celestial Tunic of Shadow Wrath (14308, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 16 | Celestial Silk Robes of Shadow Wrath (14317, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 17 | Resplendent Tunic of Shadow Wrath (14318, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 18 | Resplendent Robes of Shadow Wrath (14326, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 19 | Darlissa's Embrace (278964) | 31.9 |  |  |  | 31.9 | 31.4 | 32.2 | top |  |
| 20 | Alanna's Embrace (13314) | 30.5 |  |  |  | 30.5 | 30.7 | 30.3 | top, guide |  |
| 21 | Councillor's Robes of Shadow Wrath (10102, suffix 1862) | 29.9 |  |  |  | 29.9 | 29.2 | 30.1 | top |  |
| 25 | Bonecaster's Shroud of Shadow Wrath (14303, suffix 1862) | 29.9 |  |  |  | 29.9 | 29.2 | 30.1 | top |  |
| 26 | Bonecaster's Vest of Shadow Wrath (14306, suffix 1862) | 29.9 |  |  |  | 29.9 | 29.2 | 30.1 | top |  |
| 29 | Felcloth Robe (14106) | 29.1 |  |  |  | 29.1 | 28.4 | 29.3 | guide |  |
| 34 | The Postmaster's Tunic (13388) | 21.1 |  |  | 6.2 | 27.3 | 27.0 | 26.6 | guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 39 | Robe of Everlasting Night (18385) | 25.9 |  |  |  | 25.9 | 25.6 | 25.6 | guide |  |
| 44 | Deathmist Robe (226906) | 21.5 |  |  | 3.4 | 24.9 | 24.6 | 24.1 | guide |  |
| 45 | Magister's Robes (16688) | 18.2 |  |  | 4.8 | 23.1 | 23.3 | 22.3 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Necropile Robe (14626) | 16.6 |  |  | 5.3 | 21.9 | 21.3 | 21.3 | guide |  |
| 47 | Robes of the Royal Crown (11924) | 21.4 |  |  |  | 21.4 | 20.9 | 20.9 | guide |  |
| 51 | Luxurious Smoking Jacket (276394) | 18.7 |  |  |  | 18.7 | 19.0 | 18.4 | guide |  |
| 52 | Devout Robe (16690) | 13.8 |  |  | 4.8 | 18.6 | 18.4 | 17.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Dreadmist Robe (16700) | 10.6 |  |  | 4.8 | 15.5 | 15.6 | 14.7 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Ironweave Robe (22301) | 8.0 |  |  | 5.0 | 13.0 | 13.5 | 12.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 318 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 17.7 |  |  |  | 17.7 | 22.4 | 13.0 | top |  |
| 2 | Bracers of the Unmade King (280208) | 21.7 |  |  |  | 21.7 | 21.8 | 21.6 | top | yes |
| 3 | Dryad's Wrist Bindings (19595) | 20.7 |  |  |  | 20.7 | 20.2 | 20.4 | top, current |  |
| 4 | Dryad's Wrist Bindings (19596) | 18.4 |  |  |  | 18.4 | 17.9 | 18.2 | top |  |
| 5 | High Councillor's Bracers of Shadow Wrath (10136, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top, guide |  |
| 6 | Elegant Bracers of Shadow Wrath (10213, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 7 | Master's Bracers of Shadow Wrath (10248, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 8 | Flameweave Cuffs of Shadow Wrath (11766, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 9 | Tearfall Bracers of Shadow Wrath (13409, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top, guide |  |
| 10 | Eternal Bindings of Shadow Wrath (14330, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 11 | Celestial Bindings of Shadow Wrath (14311, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 12 | Resplendent Bracelets of Shadow Wrath (14320, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 13 | Councillor's Cuffs of Shadow Wrath (10096, suffix 1849) | 15.3 |  |  |  | 15.3 | 15.0 | 15.5 | top |  |
| 14 | Mystical Bracers of Shadow Wrath (10173, suffix 1849) | 15.3 |  |  |  | 15.3 | 15.0 | 15.5 | top |  |
| 15 | Bonecaster's Bindings of Shadow Wrath (14301, suffix 1849) | 15.3 |  |  |  | 15.3 | 15.0 | 15.5 | top |  |
| 16 | Deathmist Bracers (226907) | 10.3 |  |  | 3.4 | 13.7 | 13.9 | 13.5 | top, guide |  |
| 17 | Duskwoven Bracers of Shadow Wrath (10059, suffix 1848) | 13.7 |  |  |  | 13.7 | 13.4 | 13.8 | top |  |
| 18 | Arachnidian Bracelets of Shadow Wrath (14291, suffix 1848) | 13.7 |  |  |  | 13.7 | 13.4 | 13.8 | top |  |
| 19 | Necropile Cuffs (14629) | 8.3 |  |  | 5.3 | 13.5 | 13.6 | 13.2 | top, guide |  |
| 20 | Sublime Wristguards (18497) | 13.1 |  |  |  | 13.1 | 12.8 | 12.7 | top, guide |  |
| 21 | Netherpearl Cuffs (254067) | 12.9 |  |  |  | 12.9 | 12.6 | 12.7 | guide |  |
| 23 | Ironweave Bracers (22313) | 4.4 |  |  | 5.0 | 9.4 | 12.5 | 7.0 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Dreadmist Bracers (16703) | 7.6 |  |  | 4.8 | 12.4 | 12.4 | 12.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Runecloth Cuffs (254123) | 11.7 |  |  |  | 11.7 | 11.8 | 11.5 | guide |  |
| 26 | Magister's Bindings (16683) | 6.7 |  |  | 4.8 | 11.6 | 11.7 | 11.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Devout Bracers (16697) | 6.4 |  |  | 4.8 | 11.3 | 10.9 | 10.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Cultist's Cuffs (284104) | 10.5 |  |  |  | 10.5 | 9.8 | 10.3 | guide |  |
| 30 | Manacle Cuffs (11962) | 9.8 |  |  |  | 9.8 | 10.1 | 9.5 | guide |  |
| 34 | Funeral Cuffs (12626) | 8.7 |  |  |  | 8.7 | 9.0 | 8.5 | guide |  |
| 36 | Nethergeld Cuffs (254061) | 8.1 |  |  |  | 8.1 | 7.9 | 7.8 | guide |  |
| 37 | Aristocratic Cuffs (12546) | 7.4 |  |  |  | 7.4 | 7.8 | 7.1 | guide |  |
| 38 | Earthenweave Cuffs (254131) | 7.5 |  |  |  | 7.5 | 6.8 | 7.2 | guide |  |
| 40 | Wyrmthalak's Shackles (13958) | 7.1 |  |  |  | 7.1 | 6.2 | 6.7 | guide |  |
| 42 | Magiskull Cuffs (13107) | 4.7 |  |  |  | 4.7 | 5.2 | 4.3 | guide |  |
| 52 | Netherflame Cuffs (254065) | 2.4 |  |  |  | 2.4 | 2.4 | 2.1 | guide |  |

## hands (34 of 373 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 38.4 |  |  |  | 38.4 | 38.4 | 38.7 | top, current | yes |
| 2 | Mirewoven Mitts (278413) | 30.7 |  |  |  | 30.7 | 36.8 | 25.0 | top |  |
| 3 | Demonheart Gloves (280888) | 26.5 |  |  | 5.9 | 32.4 | 32.6 | 32.5 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 4 | Demonheart Gloves (273941) | 23.3 |  |  | 5.9 | 29.1 | 29.3 | 29.3 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Grips of Tortured Worlds (278923) | 27.5 |  |  |  | 27.5 | 28.8 | 28.1 | top |  |
| 6 | Deathmist Wraps (226911) | 18.5 |  |  | 3.4 | 21.9 | 27.7 | 17.3 | top, guide |  |
| 7 | Felcloth Gloves (18407) | 26.7 |  |  |  | 26.7 | 26.1 | 26.9 | top, guide |  |
| 8 | Master's Gloves of Shadow Wrath (10251, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top, guide |  |
| 9 | Eternal Gloves of Shadow Wrath (14333, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top |  |
| 10 | High Councillor's Gloves of Shadow Wrath (10140, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 11 | Resplendent Gauntlets of Shadow Wrath (14323, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 12 | Sandworm Skin Gloves (20716) | 23.2 |  |  |  | 23.2 | 22.9 | 23.3 | top |  |
| 13 | Elegant Gloves of Shadow Wrath (10214, suffix 1855) | 21.8 |  |  |  | 21.8 | 21.3 | 22.0 | top |  |
| 14 | Celestial Handwraps of Shadow Wrath (14314, suffix 1855) | 21.8 |  |  |  | 21.8 | 21.3 | 22.0 | top |  |
| 15 | Hands of Power (13253) | 21.9 |  |  |  | 21.9 | 21.3 | 21.5 | top, guide |  |
| 16 | Gloves of Flourishing Grace (278407) | 21.1 |  |  |  | 21.1 | 21.4 | 21.2 | top |  |
| 17 | Councillor's Gloves of Shadow Wrath (10099, suffix 1854) | 21.0 |  |  |  | 21.0 | 20.5 | 21.2 | top |  |
| 18 | Bonecaster's Gloves of Shadow Wrath (14302, suffix 1854) | 21.0 |  |  |  | 21.0 | 20.5 | 21.2 | top |  |
| 19 | Mystical Gloves of Shadow Wrath (10176, suffix 1853) | 19.4 |  |  |  | 19.4 | 19.0 | 19.6 | top |  |
| 20 | Black Gloves (254101) | 18.9 |  |  |  | 18.9 | 18.4 | 18.5 | top, guide |  |
| 21 | Duskwoven Gloves of Shadow Wrath (10062, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 23 | Arachnidian Gloves of Shadow Wrath (14294, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 24 | Compound Gloves (287018) | 13.3 |  |  |  | 13.3 | 18.7 | 9.0 | top |  |
| 25 | Dreadmist Wraps (16705) | 8.2 |  |  | 4.8 | 13.1 | 18.3 | 8.0 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Earth Warder's Gloves (21318) | 17.8 |  |  |  | 17.8 | 17.4 | 17.9 | guide |  |
| 27 | Mana Shaping Handwraps (22256) | 16.7 |  |  |  | 16.7 | 16.3 | 16.3 | guide |  |
| 28 | Gloves of Shadowy Mist (18306) | 16.1 |  |  |  | 16.1 | 16.2 | 16.4 | guide |  |
| 29 | Gordok's Handwraps (18369) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | guide |  |
| 30 | Magister's Gloves (16684) | 10.9 |  |  | 4.8 | 15.8 | 15.3 | 15.0 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Raider Handwraps (272097) | 13.9 |  |  |  | 13.9 | 14.6 | 13.4 | guide |  |
| 38 | Devout Gloves (16692) | 8.5 |  |  | 4.8 | 13.3 | 12.6 | 12.6 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Ironweave Gloves (22304) | 6.9 |  |  | 5.0 | 11.9 | 12.2 | 11.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Fiery Gloves (254099) | 3.6 |  |  |  | 3.6 | 3.4 | 3.1 | guide |  |
| 70 | Inferno Gloves (18408) | 2.5 |  |  |  | 2.5 | 2.8 | 2.3 | guide |  |

## waist (35 of 323 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 30.6 |  |  |  | 30.6 | 36.6 | 26.0 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 29.7 |  |  |  | 29.7 | 29.9 | 29.9 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 22.1 |  |  | 2.8 | 25.0 | 24.9 | 25.3 | top, guide |  |
| 4 | Webwoven Sash (278659) | 19.3 |  |  |  | 19.3 | 25.2 | 14.7 | top, conditional |  |
| 5 | High Councillor's Sash of Shadow Wrath (10144, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top, guide |  |
| 6 | Master's Belt of Shadow Wrath (10255, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 7 | Eternal Cord of Shadow Wrath (14337, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 8 | Defiance Waistcord (278986) | 23.2 |  |  |  | 23.2 | 22.4 | 22.7 | top |  |
| 9 | Cincture of Possession (278428) | 22.9 |  |  |  | 22.9 | 23.2 | 22.8 | top |  |
| 10 | Ban'thok Sash (11662) | 16.8 |  |  |  | 16.8 | 22.6 | 12.3 | top, guide |  |
| 11 | Magician's Cord (272393) | 22.0 |  |  |  | 22.0 | 22.4 | 21.6 | top, guide |  |
| 12 | Elegant Belt of Shadow Wrath (10216, suffix 1855) | 21.8 |  |  |  | 21.8 | 21.3 | 22.0 | top |  |
| 13 | Resplendent Belt of Shadow Wrath (14327, suffix 1855) | 21.8 |  |  |  | 21.8 | 21.3 | 22.0 | top |  |
| 14 | Belt of Restorative Gales (278272) | 21.8 |  |  |  | 21.8 | 21.1 | 21.1 | top |  |
| 15 | Bonecaster's Belt of Shadow Wrath (14304, suffix 1854) | 21.0 |  |  |  | 21.0 | 20.5 | 21.2 | top |  |
| 16 | Celestial Belt of Shadow Wrath (14309, suffix 1854) | 21.0 |  |  |  | 21.0 | 20.5 | 21.2 | top |  |
| 17 | Deathmist Belt (226905) | 16.6 |  |  | 3.4 | 20.1 | 19.8 | 19.6 | top, guide |  |
| 18 | Councillor's Sash of Shadow Wrath (10103, suffix 1853) | 19.4 |  |  |  | 19.4 | 19.0 | 19.6 | top |  |
| 19 | Mystical Belt of Shadow Wrath (10180, suffix 1853) | 19.4 |  |  |  | 19.4 | 19.0 | 19.6 | top |  |
| 20 | Opulent Belt of Shadow Wrath (14286, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 21 | Arachnidian Girdle of Shadow Wrath (14289, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 22 | Dreadmist Belt (16702) | 13.3 |  |  | 4.8 | 18.2 | 17.9 | 17.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Magister's Belt (16685) | 12.7 |  |  | 4.8 | 17.6 | 18.1 | 17.2 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Defiler's Cloth Girdle (20165) | 17.8 |  |  |  | 17.8 | 17.8 | 18.1 | top |  |
| 25 | Black Waistcord (254087) | 17.8 |  |  |  | 17.8 | 17.8 | 17.8 | guide |  |
| 26 | Frostwolf Cloth Belt (19090) | 17.3 |  |  |  | 17.3 | 17.3 | 17.2 | guide |  |
| 27 | Dustfeather Sash (12589) | 15.8 |  |  |  | 15.8 | 16.2 | 15.5 | guide |  |
| 28 | Clutch of Andros (13956) | 9.6 |  |  |  | 9.6 | 15.9 | 4.8 | guide |  |
| 30 | Devout Belt (16696) | 9.6 |  |  | 4.8 | 14.5 | 14.6 | 13.8 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Satyrmane Sash (17755) | 14.1 |  |  |  | 14.1 | 14.1 | 14.0 | guide |  |
| 32 | Thuzadin Sash (18740) | 14.1 |  |  |  | 14.1 | 13.7 | 13.5 | guide |  |
| 33 | Valconian Sash (12083) | 13.7 |  |  |  | 13.7 | 13.4 | 13.9 | guide |  |
| 35 | Wisdom of the Timbermaw (19047) | 13.6 |  |  |  | 13.6 | 13.4 | 13.1 | guide |  |
| 37 | Oddly Magical Belt (18475) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | guide |  |
| 40 | Ironweave Belt (22306) | 6.9 |  |  | 5.0 | 11.9 | 12.2 | 11.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (32 of 407 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Leggings of Overwhelming Power (279495) | 53.0 |  |  |  | 53.0 | 58.2 | 48.6 | top, current | yes |
| 2 | Dreadspun Legwraps (278934) | 35.4 |  |  |  | 35.4 | 43.9 | 29.2 | top |  |
| 3 | Wildweave Pants (278389) | 34.6 |  |  |  | 34.6 | 43.9 | 27.3 | top |  |
| 4 | Demonheart Leggings (280886) | 30.4 |  |  | 5.9 | 36.3 | 43.3 | 29.9 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 5 | Moonscribe Trousers (278520) | 34.2 |  |  |  | 34.2 | 40.4 | 29.3 | top |  |
| 6 | Demonheart Leggings (273940) | 27.2 |  |  | 5.9 | 33.1 | 39.0 | 27.6 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 7 | High Councillor's Pants of Shadow Wrath (10141, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top, guide |  |
| 8 | Master's Leggings of Shadow Wrath (10252, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 9 | Eternal Sarong of Shadow Wrath (14334, suffix 1864) | 32.3 |  |  |  | 32.3 | 31.6 | 32.6 | top |  |
| 10 | Leggings of Torment (22342) | 31.9 |  |  |  | 31.9 | 31.8 | 31.8 | top, guide |  |
| 11 | Elegant Leggings of Shadow Wrath (10217, suffix 1863) | 31.5 |  |  |  | 31.5 | 30.8 | 31.8 | top |  |
| 12 | Deathmist Leggings (226910) | 21.5 |  |  | 3.4 | 24.9 | 30.9 | 20.2 | top, guide |  |
| 13 | Celestial Kilt of Shadow Wrath (14315, suffix 1862) | 29.9 |  |  |  | 29.9 | 29.2 | 30.1 | top |  |
| 14 | Resplendent Sarong of Shadow Wrath (14324, suffix 1862) | 29.9 |  |  |  | 29.9 | 29.2 | 30.1 | top |  |
| 15 | Councillor's Pants of Shadow Wrath (10101, suffix 1861) | 29.1 |  |  |  | 29.1 | 28.4 | 29.3 | top |  |
| 16 | Bonecaster's Sarong of Shadow Wrath (14305, suffix 1861) | 29.1 |  |  |  | 29.1 | 28.4 | 29.3 | top |  |
| 17 | Outrider's Silk Leggings (22747) | 28.9 |  |  |  | 28.9 | 28.4 | 28.3 | top, guide |  |
| 18 | Mystical Leggings of Shadow Wrath (10177, suffix 1860) | 27.5 |  |  |  | 27.5 | 26.9 | 27.7 | top |  |
| 19 | Arachnidian Legguards of Shadow Wrath (14295, suffix 1860) | 27.5 |  |  |  | 27.5 | 26.9 | 27.7 | top |  |
| 20 | Skyshroud Leggings (13170) | 27.6 |  |  |  | 27.6 | 27.4 | 27.5 | top, guide |  |
| 21 | Duskwoven Pants of Shadow Wrath (10064, suffix 1859) | 26.7 |  |  |  | 26.7 | 26.1 | 26.9 | top |  |
| 25 | Magister's Leggings (16687) | 15.8 |  |  | 4.8 | 20.7 | 24.9 | 15.7 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Felcloth Pants (14107) | 24.3 |  |  |  | 24.3 | 24.2 | 24.2 | guide |  |
| 29 | The Postmaster's Trousers (13389) | 17.5 |  |  | 6.2 | 23.7 | 23.3 | 22.8 | guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 30 | Ghostweave Pants (14144) | 23.0 |  |  |  | 23.0 | 21.4 | 22.5 | guide |  |
| 31 | Spiritshroud Leggings (12965) | 21.4 |  |  |  | 21.4 | 20.6 | 20.6 | guide |  |
| 32 | Spellshock Leggings (9484) | 21.3 |  |  |  | 21.3 | 21.3 | 21.3 | guide |  |
| 33 | Dreadmist Leggings (16699) | 15.6 |  |  | 4.8 | 20.5 | 19.6 | 19.5 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Ironweave Pants (22303) | 8.5 |  |  | 5.0 | 13.5 | 19.7 | 8.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Threadbare Trousers (18346) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | guide |  |
| 38 | Necropile Leggings (14632) | 12.6 |  |  | 5.3 | 17.9 | 17.6 | 17.1 | guide |  |
| 40 | Devout Skirt (16694) | 12.9 |  |  | 4.8 | 17.7 | 16.8 | 16.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (37 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shriekstep Slippers (278463) | 40.0 |  |  |  | 40.0 | 47.3 | 34.2 | top, current | yes |
| 2 | Demonheart Boots (280889) | 20.1 |  |  | 5.9 | 25.9 | 26.1 | 25.7 | top, guide: Demonheart Raiment: 3 piece bonus not modelled |  |
| 3 | High Councillor's Boots of Shadow Wrath (10137, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top |  |
| 4 | Master's Boots of Shadow Wrath (10247, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top, guide |  |
| 5 | Eternal Boots of Shadow Wrath (14329, suffix 1857) | 24.2 |  |  |  | 24.2 | 23.7 | 24.4 | top |  |
| 6 | Demonheart Boots (273943) | 17.9 |  |  | 5.9 | 23.7 | 23.9 | 23.5 | top, unvalued: Demonheart Raiment: 3 piece bonus not modelled |  |
| 7 | Elegant Boots of Shadow Wrath (10211, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 8 | Celestial Slippers of Shadow Wrath (14310, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 9 | Resplendent Boots of Shadow Wrath (14319, suffix 1856) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top |  |
| 10 | Footpads of Final Judgment (278976) | 22.2 |  |  |  | 22.2 | 22.4 | 21.9 | top, conditional |  |
| 11 | Footwraps of Serenity (278455) | 22.1 |  |  |  | 22.1 | 21.2 | 21.6 | top |  |
| 12 | Councillor's Boots of Shadow Wrath (10095, suffix 1854) | 21.0 |  |  |  | 21.0 | 20.5 | 21.2 | top |  |
| 13 | Footwraps of the Fallen Watch (278254) | 20.4 |  |  |  | 20.4 | 19.8 | 19.8 | top, conditional |  |
| 14 | Mystical Boots of Shadow Wrath (10179, suffix 1853) | 19.4 |  |  |  | 19.4 | 19.0 | 19.6 | top |  |
| 15 | Bonecaster's Boots of Shadow Wrath (14299, suffix 1853) | 19.4 |  |  |  | 19.4 | 19.0 | 19.6 | top |  |
| 16 | Omnicast Boots (11822) | 19.5 |  |  |  | 19.5 | 19.5 | 19.4 | top, guide |  |
| 17 | Necropile Boots (14631) | 14.2 |  |  | 5.3 | 19.4 | 19.0 | 19.0 | top, guide |  |
| 18 | Dragonrider Boots (18102) | 19.0 |  |  |  | 19.0 | 19.1 | 18.7 | top, guide |  |
| 19 | Duskwoven Sandals of Shadow Wrath (10058, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 21 | Arachnidian Footpads of Shadow Wrath (14290, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 22 | Kayser's Boots of Precision (22231) | 12.6 |  |  |  | 12.6 | 18.7 | 7.8 | top, guide |  |
| 23 | Black Sandals (254113) | 18.6 |  |  |  | 18.6 | 18.6 | 18.6 | top, guide |  |
| 24 | Venomspew Footpads (275606) | 18.6 |  |  |  | 18.6 | 17.7 | 18.4 | guide |  |
| 26 | Ironweave Boots (22311) | 7.4 |  |  | 5.0 | 12.4 | 18.4 | 7.8 | guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | The Postmaster's Treads (13391) | 12.0 |  |  | 6.2 | 18.2 | 18.2 | 17.7 | guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 28 | Deathmist Sandals (226908) | 14.6 |  |  | 3.4 | 18.0 | 17.7 | 17.4 | guide |  |
| 29 | Magister's Boots (16682) | 12.5 |  |  | 4.8 | 17.4 | 16.9 | 16.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Maleki's Footwraps (18735) | 16.8 |  |  |  | 16.8 | 16.8 | 16.6 | guide |  |
| 31 | Dreadmist Sandals (16704) | 10.2 |  |  | 4.8 | 15.0 | 14.5 | 14.6 | guide: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Defiler's Cloth Boots (20159) | 11.9 |  |  | 2.8 | 14.7 | 14.8 | 14.6 | guide |  |
| 35 | Ghostweave Boots (254129) | 14.2 |  |  |  | 14.2 | 13.2 | 13.9 | guide |  |
| 37 | Devout Sandals (16691) | 7.7 |  |  | 4.8 | 12.5 | 11.8 | 11.7 | guide: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Ogreseer Tower Boots (13282) | 12.1 |  |  |  | 12.1 | 11.7 | 11.5 | guide |  |
| 42 | Swarmtender's Footpads (275609) | 11.3 |  |  |  | 11.3 | 11.1 | 11.4 | guide |  |
| 52 | Stormcloth Boots (10039) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | guide: set not in the sim |  |
| 61 | Fiery Sandals (254111) | 2.5 |  |  |  | 2.5 | 2.8 | 2.3 | guide |  |
| 74 | Fire Striders (13369) | 0.5 |  |  |  | 0.5 | 0.2 | 0.3 | guide |  |

## finger (33 of 635 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 24.5 |  |  |  | 24.5 | 31.3 | 19.2 | top, current | yes |
| 2 | Band of the Bound Wyrm (278395) | 17.8 |  |  |  | 17.8 | 24.9 | 12.2 | top, conditional |  |
| 3 | Warden's Signet of Brilliance (275982) | 23.7 |  |  |  | 23.7 | 23.4 | 24.2 | top, current | yes |
| 4 | Watcher's Signet of Brilliance (275977) | 21.3 |  |  |  | 21.3 | 21.0 | 21.7 | top, guide |  |
| 5 | Channeler's Ring (272406) | 15.5 |  |  |  | 15.5 | 21.5 | 10.9 | top, guide |  |
| 6 | Rune Band of Wizardry (22339) | 14.9 |  |  |  | 14.9 | 20.3 | 10.6 | top, guide |  |
| 7 | Don Julio's Band (19325) | 13.5 |  |  |  | 13.5 | 19.2 | 9.5 | top, guide |  |
| 8 | Eye of Orgrimmar (12545) | 19.0 |  |  |  | 19.0 | 18.9 | 19.0 | top, guide |  |
| 9 | The Postmaster's Seal (13392) | 12.5 |  |  | 6.2 | 18.7 | 17.9 | 18.3 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Don Mauricio's Band of Domination (22433) | 18.0 |  |  |  | 18.0 | 17.8 | 18.5 | top, guide |  |
| 11 | Ring of Violet Diamonds (278921) | 18.1 |  |  |  | 18.1 | 18.1 | 18.0 | top |  |
| 12 | Dragonslayer's Signet (18403) | 17.9 |  |  |  | 17.9 | 18.1 | 18.0 | top |  |
| 13 | Tracker's Signet of Brilliance (275973) | 17.2 |  |  |  | 17.2 | 17.1 | 17.6 | top, guide |  |
| 14 | Ring of Last Light (278311) | 12.6 |  |  |  | 12.6 | 17.2 | 9.5 | top |  |
| 15 | Maiden's Circle (13001) | 17.1 |  |  |  | 17.1 | 16.6 | 16.8 | top, guide |  |
| 16 | Band of Fallen Ambition (280212) | 7.0 |  |  |  | 7.0 | 16.1 | 0.0 | top |  |
| 17 | Initiate's Signet of Brilliance (275969) | 15.6 |  |  |  | 15.6 | 15.5 | 16.0 | top, guide |  |
| 18 | Don Rodrigo's Band (21563) | 15.5 |  |  |  | 15.5 | 15.6 | 16.0 | top, guide |  |
| 19 | Jereman's Bauble (275738) | 15.9 |  |  |  | 15.9 | 15.5 | 15.5 | top, guide |  |
| 20 | Band of the Damned (276073) | 15.8 |  |  |  | 15.8 | 15.5 | 15.4 | top, guide |  |
| 22 | Astraea's Promise (278498) | 14.9 |  |  |  | 14.9 | 14.3 | 14.3 | top |  |
| 23 | Ring of Demonic Guile (18314) | 7.9 |  |  |  | 7.9 | 14.3 | 3.4 | guide |  |
| 24 | Nighthunt Signet (278547) | 13.5 |  |  |  | 13.5 | 13.5 | 13.4 | top |  |
| 25 | Ring of Feral Hunger (279512) | 13.3 |  |  |  | 13.3 | 13.3 | 13.1 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 13.0 |  |  |  | 13.0 | 13.0 | 12.9 | top |  |
| 28 | Blood of the Martyr (17045) | 12.5 |  |  |  | 12.5 | 12.6 | 12.3 | top, guide |  |
| 29 | Deep Rooted Ring (19109) | 12.5 |  |  |  | 12.5 | 12.6 | 12.3 | top |  |
| 30 | Advisor's Ring (19518) | 12.1 |  |  |  | 12.1 | 12.2 | 12.3 | guide |  |
| 32 | Loop of Lingering Echoes (278433) | 11.6 |  |  |  | 11.6 | 11.9 | 11.8 | conditional |  |
| 48 | Runed Ring of Intellect (862, suffix 214) | 9.5 |  |  |  | 9.5 | 9.8 | 9.3 | guide |  |
| 54 | Blessed Band of Light (272407) | 8.9 |  |  |  | 8.9 | 8.3 | 8.7 | guide |  |
| 96 | Flaming Band of Intellect (12926, suffix 176) | 2.8 |  |  |  | 2.8 | 3.1 | 2.6 | guide |  |
| 122 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (69 of 122 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cannonball Runner (13382) | 2.2 | 19.5 |  |  | 21.7 | 24.5 | 19.5 | top, conditional | yes |
| 2 | Weakness Analyzer (272438) | 14.5 | 4.6 |  |  | 19.2 | 18.9 | 19.3 | top, current | yes |
| 3 | Prism of Duality (278304) | 5.2 | 6.9 |  |  | 12.1 | 18.9 | 6.9 | top, conditional |  |
| 4 | Blackhand's Breadth (13965) | 9.2 | 7.9 |  |  | 17.0 | 17.0 | 17.4 | top, conditional |  |
| 5 | Chained Essence of Eranikus (10455) | 0.0 | 16.6 |  |  | 16.6 | 16.6 | 16.6 | top, current |  |
| 6 | Royal Seal of Eldre'Thalas (18467) | 14.5 |  |  |  | 14.5 | 14.2 | 14.7 | top, guide |  |
| 7 | Eye of the Beast (13968) | 9.2 | 2.7 |  |  | 11.9 | 11.9 | 12.2 | top, guide |  |
| 8 | Briarwood Reed (12930) | 12.1 |  |  |  | 12.1 | 11.9 | 12.2 | top, guide |  |
| 9 | Infernal Lasso (219345) | 6.5 | 5.6 |  |  | 12.0 | 11.9 | 12.1 | top |  |
| 10 | Second Wind (11819) | 4.0 | 7.5 |  |  | 11.5 | 11.4 | 11.6 | top, guide |  |
| 11 | Jewel of the Guard Captain (270225) | 11.0 |  |  |  | 11.0 | 10.9 | 11.3 | top, conditional |  |
| 12 | Left Tusk of Umbrinoth (278990) | 4.8 |  |  |  | 4.8 | 11.0 | 0.0 | top, conditional |  |
| 13 | Inverted Stopwatch (278975) | 11.0 |  |  |  | 11.0 | 10.0 | 9.2 | top |  |
| 14 | Smolderweb's Eye (13213) | 4.4 |  |  |  | 4.4 | 10.0 | 0.0 | top, guide |  |
| 15 | Zarla's Snack Pouch (276744) | 8.9 |  |  |  | 8.9 | 8.7 | 9.0 | top |  |
| 16 | Everlook Delivery Bot (274760) | 0.0 | 9.0 |  |  | 9.0 | 9.0 | 9.0 | top, guide |  |
| 17 | Barov Peasant Caller (14022) | 0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | top |  |
| 18 | Draconic Infused Emblem (22268) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | top, guide |  |
| 19 | Rune of the Guard Captain (19120) | 3.1 |  |  |  | 3.1 | 7.0 | 0.0 | top, guide |  |
| 20 | Everlook Pathcarver (274759) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 21 | Burst of Knowledge (11832) | 1.6 | 4.3 |  |  | 5.9 | 6.7 | 6.1 | top, guide |  |
| 22 | Bolt's Charged Eyeball (280032) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top, conditional |  |
| 23 | Smokey's Lighter (13171) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top, conditional |  |
| 26 | Pimgib's Collar (18354) | 1.8 |  |  |  | 1.8 | 2.7 | 2.0 | guide |  |
| 34 | Ankh of Life (1713) | 1.2 |  |  |  | 1.2 | 0.5 | 0.8 | unvalued: unmodelled use |  |
| 38 | Golden Banana (270226) | 0.0 | 0.1 |  |  | 0.1 | 0.1 | 0.1 | conditional |  |
| 39 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 50 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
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
| 71 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 72 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 112 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 114 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 117 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 122 | Flamebreak Talisman (280071) | 0.0 | -0.6 |  |  | -0.6 | -0.6 | -0.6 | conditional |  |

## mainhand (45 of 617 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 102.7 | 4.1 |  |  | 106.8 | 105.7 | 107.8 | top, top two-hand, conditional |  |
| 2 | Parallax (278671) | 101.6 |  |  |  | 101.6 | 99.7 | 99.3 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 93.6 |  |  |  | 93.6 | 92.5 | 94.5 | top, top two-hand, guide |  |
| 4 | Eventide Blade (278221) | 88.3 |  |  |  | 88.3 | 86.6 | 89.4 | top, top one-hand, current | yes |
| 5 | Astralthorn Dagger (278454) | 83.0 |  |  |  | 83.0 | 81.3 | 83.7 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 79.0 |  |  |  | 79.0 | 83.3 | 75.1 | top, top one-hand |  |
| 7 | Mindfang (20214) | 80.3 |  |  |  | 80.3 | 78.7 | 81.2 | top, top one-hand, guide |  |
| 8 | Headmaster's Charge (13937) | 74.7 | 3.5 |  |  | 78.2 | 75.5 | 78.1 | top, top two-hand, guide |  |
| 9 | Rod of the Ogre Magi (18534) | 73.9 |  |  |  | 73.9 | 72.7 | 74.0 | top, top two-hand, guide |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 68.3 |  |  |  | 68.3 | 73.4 | 64.0 | top, top two-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 72.5 |  |  |  | 72.5 | 72.5 | 72.8 | top, top two-hand |  |
| 12 | Staff of Sorrow (280082) | 66.1 |  |  |  | 66.1 | 72.7 | 59.0 | top, top two-hand, guide |  |
| 13 | Stoneflower Staff (18353) | 72.4 |  |  |  | 72.4 | 71.9 | 72.6 | top, top two-hand, guide |  |
| 14 | Gallowsbough (278664) | 71.9 |  |  |  | 71.9 | 71.8 | 72.1 | top, top two-hand |  |
| 15 | Blade of the New Moon (18372) | 71.1 |  |  |  | 71.1 | 69.5 | 71.7 | top, top one-hand, guide |  |
| 16 | Felbrand (278985) | 70.7 |  |  |  | 70.7 | 69.0 | 69.6 | top, top one-hand |  |
| 17 | Whiteout Staff (19101) | 66.7 |  |  |  | 66.7 | 66.2 | 66.7 | top, top two-hand, guide |  |
| 18 | Witchblade (13964) | 65.5 |  |  |  | 65.5 | 64.5 | 65.9 | top, top one-hand, guide |  |
| 19 | Trindlehaven Staff (13161) | 64.6 |  |  |  | 64.6 | 64.8 | 64.7 | top, top two-hand, guide |  |
| 20 | Grove Subjugator's Blade (287034) | 63.1 |  |  |  | 63.1 | 62.5 | 64.3 | top, top one-hand, guide |  |
| 21 | Darkspear Insurgent's Spellblade (272083) | 61.7 |  |  |  | 61.7 | 60.5 | 61.8 | top one-hand, top, guide |  |
| 25 | Blade of Eternal Darkness (17780) | 50.1 | 8.3 |  |  | 58.4 | 57.3 | 58.8 | top one-hand, guide |  |
| 26 | Mind Carver (18396) | 58.2 |  |  |  | 58.2 | 56.9 | 58.7 | guide |  |
| 28 | Inventor's Focal Sword (17719) | 57.6 |  |  |  | 57.6 | 56.6 | 58.4 | guide |  |
| 29 | Spire of the Stoneshaper (12532) | 56.4 |  |  |  | 56.4 | 55.8 | 56.5 | unvalued: unmodelled use |  |
| 30 | Arbiter's Blade (11784) | 52.9 |  |  |  | 52.9 | 56.0 | 50.2 | guide |  |
| 39 | Holy War Sword of Magic (15221, suffix 990634) | 49.4 |  |  |  | 49.4 | 48.7 | 49.5 | guide |  |
| 42 | Solstice Staff of Magic (15278, suffix 990713) | 49.2 |  |  |  | 49.2 | 49.1 | 49.0 | guide |  |
| 79 | Elemental Mage Staff (944) | 17.4 |  |  |  | 17.4 | 18.3 | 17.0 | guide |  |
| 82 | Secare'alas, Edge of Shattering Skies (278461) | 5.7 |  |  |  | 5.7 | 13.0 | 0.0 | conditional |  |
| 83 | Yjn'raathma, Sword of the Still Wind (278224) | 4.8 |  |  |  | 4.8 | 11.0 | 0.0 | conditional |  |
| 86 | Ironwood Blade (279259) | 4.4 |  |  |  | 4.4 | 10.0 | 0.0 | guide |  |
| 113 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 115 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 119 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 120 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 122 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 123 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 124 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 129 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 140 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 151 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 156 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 172 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 173 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (32 of 542 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 21.5 | 31.1 |  |  | 52.6 | 52.3 | 52.2 | top | yes |
| 2 | Book of the Dead (13353) | 18.1 | 31.2 |  |  | 49.3 | 48.9 | 48.7 | top, guide |  |
| 3 | Tome of Shadow Force (19309) | 25.0 |  |  |  | 25.0 | 24.5 | 25.3 | top, current |  |
| 4 | Therazane's Touch (19315) | 23.4 |  |  |  | 23.4 | 22.9 | 23.6 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 19.2 |  |  |  | 19.2 | 19.2 | 19.3 | top, guide |  |
| 6 | High Councillor's Scepter of Shadow Wrath (15941, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top, guide |  |
| 7 | Master's Rod of Shadow Wrath (15942, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 8 | Eternal Rod of Shadow Wrath (15989, suffix 1852) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 9 | Spirit of Aquementas (11904) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top, guide |  |
| 10 | Drakestone of Shadow Wrath (10796, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 11 | Mystical Orb of Shadow Wrath (15938, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 12 | Councillor's Scepter of Shadow Wrath (15939, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 13 | Elegant Scepter of Shadow Wrath (15940, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 14 | Bonecaster's Star of Shadow Wrath (15986, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 15 | Astral Orb of Shadow Wrath (15987, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 16 | Resplendent Orb of Shadow Wrath (15988, suffix 1851) | 17.0 |  |  |  | 17.0 | 16.6 | 17.1 | top |  |
| 17 | Scepter of Interminable Focus (22329) | 14.3 |  |  |  | 14.3 | 17.0 | 12.0 | top, guide |  |
| 18 | Tome of the Lost (22253) | 16.5 |  |  |  | 16.5 | 16.4 | 16.5 | top, guide |  |
| 19 | Duskwoven Branch of Shadow Wrath (15936, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 20 | Opulent Scepter of Shadow Wrath (15984, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 21 | Arachnidian Branch of Shadow Wrath (15985, suffix 1850) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 24 | Globe of D'sak (13261) | 14.3 |  |  |  | 14.3 | 14.4 | 14.2 | guide |  |
| 29 | Lei of the Lifegiver (19312) | 10.7 |  |  |  | 10.7 | 11.0 | 10.9 | guide |  |
| 30 | Tome of Sacrifice (18602) | 10.5 |  |  |  | 10.5 | 10.3 | 10.6 | guide |  |
| 31 | Cloud Stone (17737) | 5.7 |  |  |  | 5.7 | 10.5 | 2.0 | guide |  |
| 32 | Milli's Lexicon (18536) | 10.1 |  |  |  | 10.1 | 10.5 | 10.3 | guide |  |
| 34 | Skull of Burning Shadows (13524) | 4.4 |  |  |  | 4.4 | 10.0 | 0.0 | guide |  |
| 47 | Testament of Hope (13315) | 5.3 |  |  |  | 5.3 | 5.0 | 5.2 | unvalued: unmodelled use |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 3.0 |  |  |  | 3.0 | 2.2 | 2.3 | guide: unmodelled use |  |
| 64 | Tome of Fiery Arcana (19311) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 65 | Shard of the Green Flame (18762) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 179 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 13.2 |  |  |  | 13.2 | 13.2 | 13.2 | top, current | yes |
| 2 | Skul's Ghastly Touch (13396) | 11.3 |  |  |  | 11.3 | 11.1 | 11.4 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 11.0 |  |  |  | 11.0 | 10.9 | 11.3 | top |  |
| 4 | Lunar Wand of Shadow Wrath (15283, suffix 1845) | 10.5 |  |  |  | 10.5 | 10.3 | 10.6 | top, guide |  |
| 5 | Bonecreeper Stylus (13938) | 10.3 |  |  |  | 10.3 | 10.2 | 10.2 | top, guide |  |
| 6 | Oblivion's Touch (18761) | 9.2 |  |  |  | 9.2 | 9.3 | 9.1 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.9 |  |  |  | 8.9 | 8.7 | 9.0 | top, guide |  |
| 8 | Glowstar Rod of Shadow Wrath (15281, suffix 1844) | 8.9 |  |  |  | 8.9 | 8.7 | 9.0 | top |  |
| 9 | Dragon Finger of Shadow Wrath (15282, suffix 1844) | 8.9 |  |  |  | 8.9 | 8.7 | 9.0 | top |  |
| 10 | Ivory Wand of Shadow Wrath (15279, suffix 1843) | 8.1 |  |  |  | 8.1 | 7.9 | 8.1 | top |  |
| 11 | Wizard's Hand of Shadow Wrath (15280, suffix 1843) | 8.1 |  |  |  | 8.1 | 7.9 | 8.1 | top |  |
| 12 | Felflick's Fire Flicker (275837) | 7.7 |  |  |  | 7.7 | 7.6 | 7.8 | top, guide |  |
| 13 | Lethtendris's Wand (18301) | 7.3 |  |  |  | 7.3 | 7.1 | 7.3 | top, guide |  |
| 14 | Greater Eternal Wand (249237) | 7.3 |  |  |  | 7.3 | 7.1 | 7.3 | top, guide |  |
| 15 | Lesser Eternal Wand (249232) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | top, guide |  |
| 16 | Wand of Pale Light (278305) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | top |  |
| 17 | Torch of Light (279246) | 5.9 |  |  |  | 5.9 | 5.2 | 5.6 | top, guide |  |
| 18 | Tidesong Wand (276735) | 5.7 |  |  |  | 5.7 | 5.8 | 5.8 | top, guide |  |
| 19 | Satyr's Touch (287036) | 2.2 |  |  |  | 2.2 | 5.0 | 0.0 | top, guide |  |
| 20 | Sparklance Wand (280031) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | top |  |
| 21 | Wand of Eternal Light (22254) | 4.5 |  |  |  | 4.5 | 4.8 | 4.4 | top, guide |  |
| 22 | Noxious Shooter (17745) | 4.0 |  |  |  | 4.0 | 4.0 | 4.1 | guide |  |
| 29 | Pyric Caduceus (11748) | 0.3 |  |  |  | 0.3 | 0.1 | 0.2 | guide |  |

