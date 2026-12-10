# Shortlist: mage_fire

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `78fd2398ef4e492b5e29`, in 21s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 13.0% (below 16% spell hit).

Final set: spell hit 16.5% (above 16% spell hit).

Weights per point (the six largest):

- current: Hit 12.8833, Crit 7.1009, SpellPenetration 1.4752, SpellPower 0.7293, SpellDamage 0.7293, FirePower 0.6731
- below 16% spell hit: Hit 12.8833, Crit 7.1009, SpellPenetration 1.4752, SpellPower 0.7293, SpellDamage 0.7293, FirePower 0.6731
- above 16% spell hit: Crit 7.2915, SpellPenetration 1.5546, SpellPower 0.7673, SpellDamage 0.7673, FirePower 0.7087, Intellect 0.2270

## head (29 of 418 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 32.6 |  |  | 6.8 | 39.3 | 39.3 | 39.5 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Sorcerer's Crown (226935) | 33.7 |  |  | 4.8 | 38.5 | 38.5 | 38.5 | top, current | yes |
| 3 | Spellweaver's Turban (22267) | 38.2 |  |  |  | 38.2 | 38.2 | 26.3 | top, guide |  |
| 4 | Eye of Flame (3075) | 32.7 |  |  |  | 32.7 | 32.7 | 33.5 | top, guide |  |
| 5 | Netherwind Crown (16914) | 32.1 |  |  |  | 32.1 | 32.1 | 31.7 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 6 | Crown of the Hollow Queen (278615) | 30.5 |  |  |  | 30.5 | 30.5 | 31.0 | top |  |
| 7 | Eternal Crown of Fiery Wrath (14332, suffix 1903) | 27.6 |  |  |  | 27.6 | 27.6 | 29.1 | top |  |
| 8 | High Councillor's Circlet of Fiery Wrath (10139, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 9 | Master's Hat of Fiery Wrath (10250, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 10 | Celestial Crown of Fiery Wrath (14312, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 11 | Resplendent Circlet of Fiery Wrath (14322, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 12 | Elegant Circlet of Fiery Wrath (10219, suffix 1900) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top |  |
| 13 | Bonecaster's Crown of Fiery Wrath (14307, suffix 1900) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top |  |
| 14 | Crimson Felt Hat (18727) | 25.6 |  |  |  | 25.6 | 25.6 | 26.0 | top, guide |  |
| 15 | Councillor's Circlet of Fiery Wrath (10097, suffix 1899) | 24.2 |  |  |  | 24.2 | 24.2 | 25.5 | top |  |
| 16 | Mystical Headwrap of Fiery Wrath (10175, suffix 1899) | 24.2 |  |  |  | 24.2 | 24.2 | 25.5 | top |  |
| 17 | Arachnidian Circlet of Fiery Wrath (14293, suffix 1899) | 24.2 |  |  |  | 24.2 | 24.2 | 25.5 | top |  |
| 18 | Tempestwing Circlet (278280) | 24.7 |  |  |  | 24.7 | 24.7 | 24.0 | top |  |
| 19 | Opulent Crown of Fiery Wrath (14281, suffix 1897) | 22.2 |  |  |  | 22.2 | 22.2 | 23.4 | top |  |
| 20 | Dreadmist Mask (16698) | 17.7 |  |  | 4.4 | 22.1 | 22.1 | 21.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Abjurer's Hood of Fiery Wrath (9940, suffix 1896) | 20.9 |  |  |  | 20.9 | 20.9 | 22.0 | top |  |
| 24 | The Postmaster's Band (13390) | 18.8 |  |  | 2.3 | 21.1 | 21.1 | 20.2 | guide |  |
| 26 | Magister's Crown (16686) | 16.3 |  |  | 4.4 | 20.7 | 20.7 | 19.6 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Cowl of Dark Ambition (280072) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | guide |  |
| 32 | Devout Crown (16693) | 13.2 |  |  | 4.4 | 17.6 | 17.6 | 16.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Mooncloth Circlet (14140) | 13.9 |  |  |  | 13.9 | 13.9 | 14.1 | guide |  |
| 45 | Ironweave Cowl (22302) | 12.2 |  |  |  | 12.2 | 12.2 | 11.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 63 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 382 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nacreous Shell Necklace (22403) | 21.7 |  |  |  | 21.7 | 21.7 | 8.7 | top, current | yes |
| 2 | Onyxia Tooth Pendant (18404) | 20.0 |  |  |  | 20.0 | 20.0 | 7.3 | top |  |
| 3 | Star of Mystaria (12103) | 19.4 |  |  |  | 19.4 | 19.4 | 2.1 | top, guide |  |
| 4 | Orb of the Darkmoon (19426) | 16.8 |  |  |  | 16.8 | 16.8 | 17.5 | top, guide |  |
| 5 | Horn of Ve'han (275736) | 16.7 |  |  |  | 16.7 | 16.7 | 0.0 | top |  |
| 6 | Shockseed Amulet (278546) | 14.3 |  |  |  | 14.3 | 14.3 | 14.2 | top |  |
| 7 | Everstaring Abomination Eye (284097) | 13.5 |  |  |  | 13.5 | 13.5 | 0.4 | top |  |
| 8 | Lady Maye's Pendant (14558) | 13.3 |  |  |  | 13.3 | 13.3 | 12.8 | top, guide |  |
| 9 | Beads of Ogre Might (22150) | 12.9 |  |  |  | 12.9 | 12.9 | 0.0 | top |  |
| 10 | Pendant of Celerity (22340) | 12.9 |  |  |  | 12.9 | 12.9 | 0.0 | top |  |
| 11 | Sentimental Locket (276740) | 12.9 |  |  |  | 12.9 | 12.9 | 0.0 | top |  |
| 12 | Skywarden Pendant (278298) | 12.9 |  |  |  | 12.9 | 12.9 | 0.0 | top |  |
| 13 | Beads of Ogre Mojo (22149) | 12.8 |  |  |  | 12.8 | 12.8 | 12.7 | top, guide |  |
| 14 | Whisperchain Amulet (278453) | 12.2 |  |  |  | 12.2 | 12.2 | 12.7 | top |  |
| 15 | Emberfury Talisman (12929) | 11.5 |  |  |  | 11.5 | 11.5 | 11.9 | top, guide |  |
| 16 | Demon Worshipper's Necklace (287035) | 11.6 |  |  |  | 11.6 | 11.6 | 11.4 | top |  |
| 17 | Archlight Talisman (15856) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 18 | Illegible Dogtags (274384) | 10.6 |  |  |  | 10.6 | 10.6 | 10.9 | top |  |
| 19 | Tempest Talisman (18317) | 10.8 |  |  |  | 10.8 | 10.8 | 10.6 | top |  |
| 20 | Museum Keeper's Chain (281636) | 10.8 |  |  |  | 10.8 | 10.8 | 10.7 | top |  |
| 21 | Jeweled Amulet of Cainwyn (1443) | 10.3 |  |  |  | 10.3 | 10.3 | 9.4 | top |  |
| 22 | Frost's Whisper Pendant (281281) | 8.8 |  |  |  | 8.8 | 8.8 | 9.2 | top |  |
| 23 | Animated Chain Necklace (18723) | 8.7 |  |  |  | 8.7 | 8.7 | 8.9 | top |  |
| 24 | Elder Magus Pendant (18397) | 8.5 |  |  |  | 8.5 | 8.5 | 8.1 | top |  |
| 25 | Pebble of Kajaro (19599) | 8.4 |  |  |  | 8.4 | 8.4 | 8.1 | top |  |
| 26 | Braided Seer Stones (282019) | 8.3 |  |  |  | 8.3 | 8.3 | 8.4 | top |  |
| 28 | High Order Pendant (281286) | 8.1 |  |  |  | 8.1 | 8.1 | 7.9 | top |  |
| 32 | Seed of Unreason (278271) | 8.0 |  |  |  | 8.0 | 8.0 | 7.9 | top |  |
| 65 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 1.5 | 1.1 | unvalued: unmodelled use |  |
| 66 | Lady Alizabeth's Pendant (13002) | 1.5 |  |  |  | 1.5 | 1.5 | 1.1 | guide |  |

## shoulder (33 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 32.6 |  |  | 6.8 | 39.3 | 39.3 | 26.7 | top, guide: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Dreamless Sky Epaulets (278441) | 32.4 |  |  |  | 32.4 | 32.4 | 19.4 | top |  |
| 3 | Rugged Mantle of the Timbermaw (227808) | 30.9 |  |  |  | 30.9 | 30.9 | 31.4 | top, current | yes |
| 4 | Manaflare Mantle (273906) | 30.3 |  |  |  | 30.3 | 30.3 | 18.9 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 23.1 |  |  |  | 23.1 | 23.1 | 23.3 | top, guide |  |
| 6 | Sorcerer's Mantle (226936) | 16.6 |  |  | 4.8 | 21.4 | 21.4 | 21.0 | top, guide |  |
| 7 | Master's Mantle of Fiery Wrath (10253, suffix 1895) | 20.2 |  |  |  | 20.2 | 20.2 | 21.3 | top |  |
| 8 | Eternal Spaulders of Fiery Wrath (14335, suffix 1895) | 20.2 |  |  |  | 20.2 | 20.2 | 21.3 | top |  |
| 9 | High Councillor's Mantle of Fiery Wrath (10142, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 10 | Elegant Mantle of Fiery Wrath (10210, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 11 | Resplendent Epaulets of Fiery Wrath (14325, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 12 | Argent Shoulders (19059) | 18.9 |  |  |  | 18.9 | 18.9 | 19.7 | top, guide |  |
| 13 | Celestial Pauldrons of Fiery Wrath (14316, suffix 1893) | 18.2 |  |  |  | 18.2 | 18.2 | 19.1 | top |  |
| 14 | Burial Shawl (18681) | 19.0 |  |  |  | 19.0 | 19.0 | 19.0 | top, guide |  |
| 15 | Soulstealer Mantle (13374) | 18.9 |  |  |  | 18.9 | 18.9 | 5.0 | top, guide |  |
| 16 | Councillor's Shoulders of Fiery Wrath (10100, suffix 1892) | 17.5 |  |  |  | 17.5 | 17.5 | 18.4 | top |  |
| 17 | Mystical Mantle of Fiery Wrath (10172, suffix 1892) | 17.5 |  |  |  | 17.5 | 17.5 | 18.4 | top |  |
| 18 | Bonecaster's Spaulders of Fiery Wrath (14298, suffix 1892) | 17.5 |  |  |  | 17.5 | 17.5 | 18.4 | top |  |
| 19 | Shroud of the Nathrezim (18720) | 17.4 |  |  |  | 17.4 | 17.4 | 16.9 | top, guide |  |
| 20 | Arachnidian Pauldrons of Fiery Wrath (14296, suffix 1891) | 16.2 |  |  |  | 16.2 | 16.2 | 17.0 | top |  |
| 21 | Highlander's Epaulets (20061) | 14.3 |  |  | 2.6 | 17.0 | 17.0 | 16.5 | top |  |
| 22 | Spritewing Mantle (278263) | 16.8 |  |  |  | 16.8 | 16.8 | 16.6 | top |  |
| 23 | Dreadmist Mantle (16701) | 12.2 |  |  | 4.4 | 16.5 | 16.5 | 16.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Magister's Mantle (16689) | 11.9 |  |  | 4.4 | 16.3 | 16.3 | 15.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Sunderseer Mantle (13185) | 16.0 |  |  |  | 16.0 | 16.0 | 15.5 | guide |  |
| 29 | Thuzadin Mantle (22412) | 15.9 |  |  |  | 15.9 | 15.9 | 15.6 | guide |  |
| 30 | Necropile Mantle (14633) | 10.5 |  |  | 4.3 | 14.7 | 14.7 | 14.3 | set partner |  |
| 31 | Rotgrip Mantle (17732) | 14.4 |  |  |  | 14.4 | 14.4 | 14.1 | guide |  |
| 33 | Devout Mantle (16695) | 9.6 |  |  | 4.4 | 14.0 | 14.0 | 12.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Diabolic Mantle (18757) | 12.6 |  |  |  | 12.6 | 12.6 | 13.0 | guide |  |
| 36 | Runecloth Shoulders (13867) | 12.9 |  |  |  | 12.9 | 12.9 | 12.6 | guide |  |
| 42 | Ironweave Mantle (22305) | 9.6 |  |  |  | 9.6 | 9.6 | 9.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 56 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 30.1 |  |  |  | 30.1 | 30.1 | 16.1 | top | yes |
| 2 | Arcanoweave Cloak (272411) | 26.8 |  |  |  | 26.8 | 26.8 | 14.1 | top, current |  |
| 3 | Decayer's Drape (278270) | 23.2 |  |  |  | 23.2 | 23.2 | 10.9 | top |  |
| 4 | Eskhandar's Pelt (18204) | 20.0 |  |  |  | 20.0 | 20.0 | 7.3 | top |  |
| 5 | Sapphiron Drape (17078) | 18.3 |  |  |  | 18.3 | 18.3 | 18.4 | top |  |
| 6 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 15.0 |  |  |  | 15.0 | 15.0 | 15.6 | top |  |
| 7 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 8 | Master's Cloak of Fiery Wrath (10249, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 9 | Adventurer's Cape of Fiery Wrath (10258, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 10 | Masterwork Cape of Fiery Wrath (10267, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 11 | Mageflame Cloak (13007) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top, guide |  |
| 12 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 13 | Supreme Cape of Fiery Wrath (15437, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 14 | Mighty Cloak of Fiery Wrath (10148, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 15 | Mercurial Cloak of Fiery Wrath (10159, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 16 | Elegant Cloak of Fiery Wrath (10212, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 17 | Nightshade Cloak of Fiery Wrath (10224, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 18 | Resplendent Cloak of Fiery Wrath (14321, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 19 | Magnificent Cloak of Fiery Wrath (15671, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 20 | Triumphant Cloak of Fiery Wrath (15681, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 26 | Bonecaster's Cape of Fiery Wrath (14300, suffix 1887) | 12.8 |  |  |  | 12.8 | 12.8 | 13.5 | top |  |
| 27 | Celestial Cape of Fiery Wrath (14313, suffix 1887) | 12.8 |  |  |  | 12.8 | 12.8 | 13.5 | top |  |
| 36 | Spritecaster Cape (11623) | 12.4 |  |  |  | 12.4 | 12.4 | 12.5 | guide |  |
| 37 | Amplifying Cloak (18350) | 12.3 |  |  |  | 12.3 | 12.3 | 12.5 | guide |  |
| 38 | Shroud of the Exile (15421) | 12.2 |  |  |  | 12.2 | 12.2 | 12.0 | guide |  |
| 47 | Sunborne Cape (12113) | 9.9 |  |  |  | 9.9 | 9.9 | 10.1 | guide |  |
| 136 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (31 of 899 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Archmage (14152) | 39.6 | 1.9 |  |  | 41.5 | 41.5 | 42.6 | top, current | yes |
| 2 | Robes of Dark Summons (280057) | 38.5 |  |  |  | 38.5 | 38.5 | 16.1 | top, guide |  |
| 3 | Sorcerer's Robes (226932) | 27.0 |  |  | 4.8 | 31.8 | 31.8 | 31.3 | top |  |
| 4 | Alanna's Embrace (13314) | 29.7 |  |  |  | 29.7 | 29.7 | 30.0 | top, guide |  |
| 5 | Master's Vest of Fiery Wrath (10246, suffix 1903) | 27.6 |  |  |  | 27.6 | 27.6 | 29.1 | top |  |
| 6 | Master's Robe of Fiery Wrath (10254, suffix 1903) | 27.6 |  |  |  | 27.6 | 27.6 | 29.1 | top |  |
| 7 | Eternal Chestguard of Fiery Wrath (14328, suffix 1903) | 27.6 |  |  |  | 27.6 | 27.6 | 29.1 | top |  |
| 8 | Eternal Wraps of Fiery Wrath (14336, suffix 1903) | 27.6 |  |  |  | 27.6 | 27.6 | 29.1 | top |  |
| 9 | High Councillor's Tunic of Fiery Wrath (10135, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 10 | High Councillor's Robe of Fiery Wrath (10143, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 11 | Resplendent Tunic of Fiery Wrath (14318, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 12 | Resplendent Robes of Fiery Wrath (14326, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 13 | Elegant Robes of Fiery Wrath (10215, suffix 1901) | 26.3 |  |  |  | 26.3 | 26.3 | 27.6 | top |  |
| 14 | Elegant Tunic of Fiery Wrath (10218, suffix 1901) | 26.3 |  |  |  | 26.3 | 26.3 | 27.6 | top |  |
| 15 | Celestial Tunic of Fiery Wrath (14308, suffix 1901) | 26.3 |  |  |  | 26.3 | 26.3 | 27.6 | top |  |
| 16 | Celestial Silk Robes of Fiery Wrath (14317, suffix 1901) | 26.3 |  |  |  | 26.3 | 26.3 | 27.6 | top |  |
| 17 | Vest of Unshackled Beasts (278541) | 27.4 |  |  |  | 27.4 | 27.4 | 27.3 | top |  |
| 18 | Robe of Withered Boughs (278236) | 26.6 |  |  |  | 26.6 | 26.6 | 26.9 | top |  |
| 19 | Councillor's Robes of Fiery Wrath (10102, suffix 1900) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top |  |
| 21 | Bonecaster's Shroud of Fiery Wrath (14303, suffix 1900) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top |  |
| 22 | Bonecaster's Vest of Fiery Wrath (14306, suffix 1900) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top |  |
| 27 | Robes of Fiery Devastation (279266) | 24.1 |  |  |  | 24.1 | 24.1 | 23.9 | guide |  |
| 32 | Robe of Everlasting Night (18385) | 23.8 |  |  |  | 23.8 | 23.8 | 24.0 | guide |  |
| 40 | The Postmaster's Tunic (13388) | 19.6 |  |  | 2.3 | 21.9 | 21.9 | 21.4 | set partner |  |
| 41 | Magister's Robes (16688) | 17.2 |  |  | 4.4 | 21.6 | 21.6 | 20.5 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Robes of the Royal Crown (11924) | 20.4 |  |  |  | 20.4 | 20.4 | 20.4 | guide |  |
| 45 | Necropile Robe (14626) | 15.4 |  |  | 4.3 | 19.7 | 19.7 | 19.4 | set partner |  |
| 48 | Devout Robe (16690) | 13.2 |  |  | 4.4 | 17.6 | 17.6 | 16.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Dreadmist Robe (16700) | 11.2 |  |  | 4.4 | 15.6 | 15.6 | 14.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Ironweave Robe (22301) | 8.6 |  |  |  | 8.6 | 8.6 | 8.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 98 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (28 of 337 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 35.1 |  |  |  | 35.1 | 35.1 | 23.4 | top | yes |
| 2 | Dryad's Wrist Bindings (19595) | 18.9 |  |  |  | 18.9 | 18.9 | 19.2 | top, current |  |
| 3 | Sorcerer's Bindings (226929) | 13.8 |  |  | 4.8 | 18.5 | 18.5 | 18.6 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19596) | 16.8 |  |  |  | 16.8 | 16.8 | 17.1 | top |  |
| 5 | High Councillor's Bracers of Fiery Wrath (10136, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 6 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 7 | Master's Bracers of Fiery Wrath (10248, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top, guide |  |
| 8 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 9 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 10 | Eternal Bindings of Fiery Wrath (14330, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 11 | Moonwake Bands (278210) | 14.9 |  |  |  | 14.9 | 14.9 | 14.6 | top |  |
| 12 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 13 | Resplendent Bracelets of Fiery Wrath (14320, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 14 | Councillor's Cuffs of Fiery Wrath (10096, suffix 1887) | 12.8 |  |  |  | 12.8 | 12.8 | 13.5 | top |  |
| 15 | Mystical Bracers of Fiery Wrath (10173, suffix 1887) | 12.8 |  |  |  | 12.8 | 12.8 | 13.5 | top |  |
| 16 | Bonecaster's Bindings of Fiery Wrath (14301, suffix 1887) | 12.8 |  |  |  | 12.8 | 12.8 | 13.5 | top |  |
| 17 | Sublime Wristguards (18497) | 12.1 |  |  |  | 12.1 | 12.1 | 11.9 | top, guide |  |
| 18 | Necropile Cuffs (14629) | 7.8 |  |  | 4.3 | 12.1 | 12.1 | 11.6 | top |  |
| 19 | Duskwoven Bracers of Fiery Wrath (10059, suffix 1886) | 11.4 |  |  |  | 11.4 | 11.4 | 12.0 | top |  |
| 20 | Arachnidian Bracelets of Fiery Wrath (14291, suffix 1886) | 11.4 |  |  |  | 11.4 | 11.4 | 12.0 | top |  |
| 21 | Dreadmist Bracers (16703) | 7.2 |  |  | 4.4 | 11.5 | 11.5 | 11.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Magister's Bindings (16683) | 7.1 |  |  | 4.4 | 11.5 | 11.5 | 10.9 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Netherflame Cuffs (254065) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | guide |  |
| 24 | Runecloth Cuffs (254123) | 10.8 |  |  |  | 10.8 | 10.8 | 10.7 | guide |  |
| 25 | Devout Bracers (16697) | 6.1 |  |  | 4.4 | 10.5 | 10.5 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Manacle Cuffs (11962) | 9.2 |  |  |  | 9.2 | 9.2 | 8.8 | guide |  |
| 28 | Ironweave Bracers (22313) | 8.6 |  |  |  | 8.6 | 8.6 | 1.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 29 | Shallow Bindings (275390) | 8.0 |  |  |  | 8.0 | 8.0 | 8.4 | guide |  |

## hands (27 of 379 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Gauntlets (226930) | 26.4 |  |  | 4.8 | 31.1 | 31.1 | 17.8 | top, current | yes |
| 2 | Manaflare Gloves (273905) | 25.9 |  |  |  | 25.9 | 25.9 | 13.9 | top |  |
| 3 | Inferno Gloves (18408) | 24.7 |  |  |  | 24.7 | 24.7 | 25.4 | top, guide |  |
| 4 | Sandworm Skin Gloves (20716) | 21.1 |  |  |  | 21.1 | 21.1 | 21.9 | top |  |
| 5 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 20.2 |  |  |  | 20.2 | 20.2 | 21.3 | top |  |
| 6 | Master's Gloves of Fiery Wrath (10251, suffix 1895) | 20.2 |  |  |  | 20.2 | 20.2 | 21.3 | top |  |
| 7 | Eternal Gloves of Fiery Wrath (14333, suffix 1895) | 20.2 |  |  |  | 20.2 | 20.2 | 21.3 | top |  |
| 8 | Dreadmist Wraps (16705) | 16.7 |  |  | 4.4 | 21.1 | 21.1 | 7.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Compound Gloves (287018) | 20.9 |  |  |  | 20.9 | 20.9 | 8.4 | top, guide |  |
| 10 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 11 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 12 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 13 | Resplendent Gauntlets of Fiery Wrath (14323, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 14 | Hands of Power (13253) | 20.0 |  |  |  | 20.0 | 20.0 | 20.3 | top, guide |  |
| 15 | Councillor's Gloves of Fiery Wrath (10099, suffix 1892) | 17.5 |  |  |  | 17.5 | 17.5 | 18.4 | top |  |
| 16 | Bonecaster's Gloves of Fiery Wrath (14302, suffix 1892) | 17.5 |  |  |  | 17.5 | 17.5 | 18.4 | top |  |
| 17 | Mystical Gloves of Fiery Wrath (10176, suffix 1891) | 16.2 |  |  |  | 16.2 | 16.2 | 17.0 | top |  |
| 18 | Earth Warder's Gloves (21318) | 16.0 |  |  |  | 16.0 | 16.0 | 16.9 | top |  |
| 19 | Fiery Gloves (254099) | 16.3 |  |  |  | 16.3 | 16.3 | 16.3 | top |  |
| 20 | Duskwoven Gloves of Fiery Wrath (10062, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 21 | Opulent Gloves of Fiery Wrath (14282, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 22 | Arachnidian Gloves of Fiery Wrath (14294, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 23 | Mana Shaping Handwraps (22256) | 15.4 |  |  |  | 15.4 | 15.4 | 15.3 | top |  |
| 25 | Magister's Gloves (16684) | 10.3 |  |  | 4.4 | 14.7 | 14.7 | 13.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Devout Gloves (16692) | 8.0 |  |  | 4.4 | 12.4 | 12.4 | 11.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Runecloth Gloves (13863) | 12.1 |  |  |  | 12.1 | 12.1 | 11.9 | guide |  |
| 47 | Ironweave Gloves (22304) | 7.5 |  |  |  | 7.5 | 7.5 | 7.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (28 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 37.2 |  |  |  | 37.2 | 37.2 | 24.2 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 26.1 |  |  |  | 26.1 | 26.1 | 26.3 | top, guide |  |
| 3 | Webwoven Sash (278659) | 24.7 |  |  |  | 24.7 | 24.7 | 11.7 | top |  |
| 4 | Ban'thok Sash (11662) | 24.4 |  |  |  | 24.4 | 24.4 | 11.5 | top, guide |  |
| 5 | Highlander's Cloth Girdle (20047) | 19.0 |  |  | 2.6 | 21.6 | 21.6 | 22.0 | top |  |
| 6 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 20.2 |  |  |  | 20.2 | 20.2 | 21.3 | top |  |
| 7 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 20.2 |  |  |  | 20.2 | 20.2 | 21.3 | top |  |
| 8 | Sorcerer's Belt (226934) | 16.3 |  |  | 4.8 | 21.1 | 21.1 | 21.0 | top, guide |  |
| 9 | High Councillor's Sash of Fiery Wrath (10144, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 10 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 11 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 12 | Magician's Cord (272393) | 20.5 |  |  |  | 20.5 | 20.5 | 20.0 | top, guide |  |
| 13 | Belt of Restorative Gales (278272) | 19.1 |  |  |  | 19.1 | 19.1 | 18.8 | top |  |
| 14 | Bonecaster's Belt of Fiery Wrath (14304, suffix 1892) | 17.5 |  |  |  | 17.5 | 17.5 | 18.4 | top |  |
| 15 | Celestial Belt of Fiery Wrath (14309, suffix 1892) | 17.5 |  |  |  | 17.5 | 17.5 | 18.4 | top |  |
| 16 | Clutch of Andros (13956) | 18.1 |  |  |  | 18.1 | 18.1 | 4.3 | top |  |
| 17 | Dreadmist Belt (16702) | 12.8 |  |  | 4.4 | 17.1 | 17.1 | 16.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Councillor's Sash of Fiery Wrath (10103, suffix 1891) | 16.2 |  |  |  | 16.2 | 16.2 | 17.0 | top |  |
| 19 | Mystical Belt of Fiery Wrath (10180, suffix 1891) | 16.2 |  |  |  | 16.2 | 16.2 | 17.0 | top |  |
| 20 | Magister's Belt (16685) | 12.4 |  |  | 4.4 | 16.7 | 16.7 | 16.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Opulent Belt of Fiery Wrath (14286, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 22 | Arachnidian Girdle of Fiery Wrath (14289, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 23 | Cincture of Possession (278428) | 16.1 |  |  |  | 16.1 | 16.1 | 16.1 | top |  |
| 24 | Stormpike Cloth Girdle (19094) | 15.9 |  |  |  | 15.9 | 15.9 | 16.1 | top, guide |  |
| 26 | Fiery Waistcord (254085) | 15.3 |  |  |  | 15.3 | 15.3 | 15.5 | guide |  |
| 28 | Devout Belt (16696) | 9.3 |  |  | 4.4 | 13.7 | 13.7 | 12.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Sash of the Burning Heart (11807) | 13.1 |  |  |  | 13.1 | 13.1 | 12.9 | guide |  |
| 46 | Ironweave Belt (22306) | 7.5 |  |  |  | 7.5 | 7.5 | 7.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (30 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 38.2 |  |  |  | 38.2 | 38.2 | 25.2 | top |  |
| 2 | Sorcerer's Leggings (226933) | 32.2 |  |  | 4.8 | 37.0 | 37.0 | 23.8 | top, current | yes |
| 3 | Master's Leggings of Fiery Wrath (10252, suffix 1903) | 27.6 |  |  |  | 27.6 | 27.6 | 29.1 | top |  |
| 4 | Moonscribe Trousers (278520) | 28.5 |  |  |  | 28.5 | 28.5 | 27.7 | top |  |
| 5 | High Councillor's Pants of Fiery Wrath (10141, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 6 | Elegant Leggings of Fiery Wrath (10217, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 7 | Eternal Sarong of Fiery Wrath (14334, suffix 1902) | 26.9 |  |  |  | 26.9 | 26.9 | 28.3 | top |  |
| 8 | Manaflare Pants (273904) | 28.1 |  |  |  | 28.1 | 28.1 | 28.1 | top |  |
| 9 | Magister's Leggings (16687) | 22.9 |  |  | 4.4 | 27.2 | 27.2 | 14.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Sentinel's Silk Leggings (22752) | 26.6 |  |  |  | 26.6 | 26.6 | 26.5 | top, guide |  |
| 11 | Councillor's Pants of Fiery Wrath (10101, suffix 1900) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top |  |
| 12 | Celestial Kilt of Fiery Wrath (14315, suffix 1900) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top |  |
| 13 | Resplendent Sarong of Fiery Wrath (14324, suffix 1900) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top |  |
| 14 | Skyshroud Leggings (13170) | 25.2 |  |  |  | 25.2 | 25.2 | 25.7 | top, guide |  |
| 15 | Mystical Leggings of Fiery Wrath (10177, suffix 1899) | 24.2 |  |  |  | 24.2 | 24.2 | 25.5 | top |  |
| 16 | Arachnidian Legguards of Fiery Wrath (14295, suffix 1899) | 24.2 |  |  |  | 24.2 | 24.2 | 25.5 | top |  |
| 17 | Bonecaster's Sarong of Fiery Wrath (14305, suffix 1899) | 24.2 |  |  |  | 24.2 | 24.2 | 25.5 | top |  |
| 18 | Dreadspun Legwraps (278934) | 24.4 |  |  |  | 24.4 | 24.4 | 24.9 | top |  |
| 19 | Duskwoven Pants of Fiery Wrath (10064, suffix 1897) | 22.2 |  |  |  | 22.2 | 22.2 | 23.4 | top |  |
| 20 | Opulent Leggings of Fiery Wrath (14283, suffix 1897) | 22.2 |  |  |  | 22.2 | 22.2 | 23.4 | top |  |
| 21 | Abjurer's Pants of Fiery Wrath (9942, suffix 1896) | 20.9 |  |  |  | 20.9 | 20.9 | 22.0 | top |  |
| 26 | Spiritshroud Leggings (12965) | 19.8 |  |  |  | 19.8 | 19.8 | 19.4 | guide |  |
| 27 | Dreadmist Leggings (16699) | 14.6 |  |  | 4.4 | 19.0 | 19.0 | 18.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | The Postmaster's Trousers (13389) | 16.4 |  |  | 2.3 | 18.8 | 18.8 | 17.9 | set partner |  |
| 29 | Leggings of Curation (280025) | 17.6 |  |  |  | 17.6 | 17.6 | 18.2 | guide |  |
| 32 | Ironweave Pants (22303) | 17.0 |  |  |  | 17.0 | 17.0 | 3.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 34 | Devout Skirt (16694) | 12.2 |  |  | 4.4 | 16.6 | 16.6 | 15.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Necropile Leggings (14632) | 12.0 |  |  | 4.3 | 16.2 | 16.2 | 15.4 | set partner |  |
| 38 | Incanter's Pantaloons (270127) | 14.9 |  |  |  | 14.9 | 14.9 | 14.6 | guide |  |
| 43 | Runecloth Pants (13865) | 12.1 |  |  |  | 12.1 | 12.1 | 12.2 | guide |  |

## feet (31 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 23.0 |  |  | 6.8 | 29.8 | 29.8 | 30.2 | top, guide: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Sorcerer's Sandals (226931) | 20.8 |  |  | 4.8 | 25.5 | 25.5 | 25.3 | top, current | yes |
| 3 | Manaflare Boots (273907) | 21.3 |  |  |  | 21.3 | 21.3 | 21.7 | top |  |
| 4 | Master's Boots of Fiery Wrath (10247, suffix 1895) | 20.2 |  |  |  | 20.2 | 20.2 | 21.3 | top |  |
| 5 | Fire Striders (13369) | 20.0 |  |  |  | 20.0 | 20.0 | 20.9 | top, guide |  |
| 6 | Kayser's Boots of Precision (22231) | 20.8 |  |  |  | 20.8 | 20.8 | 7.2 | top, guide |  |
| 7 | High Councillor's Boots of Fiery Wrath (10137, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 8 | Eternal Boots of Fiery Wrath (14329, suffix 1894) | 19.5 |  |  |  | 19.5 | 19.5 | 20.6 | top |  |
| 9 | Elegant Boots of Fiery Wrath (10211, suffix 1893) | 18.2 |  |  |  | 18.2 | 18.2 | 19.1 | top |  |
| 10 | Celestial Slippers of Fiery Wrath (14310, suffix 1893) | 18.2 |  |  |  | 18.2 | 18.2 | 19.1 | top |  |
| 11 | Resplendent Boots of Fiery Wrath (14319, suffix 1893) | 18.2 |  |  |  | 18.2 | 18.2 | 19.1 | top |  |
| 12 | Councillor's Boots of Fiery Wrath (10095, suffix 1892) | 17.5 |  |  |  | 17.5 | 17.5 | 18.4 | top |  |
| 13 | Omnicast Boots (11822) | 17.9 |  |  |  | 17.9 | 17.9 | 18.1 | top, guide |  |
| 14 | Dragonrider Boots (18102) | 17.5 |  |  |  | 17.5 | 17.5 | 17.4 | top, guide |  |
| 15 | Venomspew Footpads (275606) | 16.8 |  |  |  | 16.8 | 16.8 | 17.5 | top |  |
| 16 | Necropile Boots (14631) | 13.1 |  |  | 4.3 | 17.4 | 17.4 | 17.2 | top |  |
| 17 | Shriekstep Slippers (278463) | 17.2 |  |  |  | 17.2 | 17.2 | 1.3 | top |  |
| 18 | Mystical Boots of Fiery Wrath (10179, suffix 1891) | 16.2 |  |  |  | 16.2 | 16.2 | 17.0 | top |  |
| 19 | Bonecaster's Boots of Fiery Wrath (14299, suffix 1891) | 16.2 |  |  |  | 16.2 | 16.2 | 17.0 | top |  |
| 20 | Duskwoven Sandals of Fiery Wrath (10058, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 21 | Opulent Boots of Fiery Wrath (14285, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 22 | Arachnidian Footpads of Fiery Wrath (14290, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 23 | Fiery Sandals (254111) | 15.9 |  |  |  | 15.9 | 15.9 | 16.2 | guide |  |
| 24 | Magister's Boots (16682) | 11.8 |  |  | 4.4 | 16.2 | 16.2 | 15.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Ironweave Boots (22311) | 15.9 |  |  |  | 15.9 | 15.9 | 2.5 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 28 | Dreadmist Sandals (16704) | 9.5 |  |  | 4.4 | 13.8 | 13.8 | 13.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Highlander's Cloth Boots (20054) | 11.0 |  |  | 2.6 | 13.6 | 13.6 | 13.7 | set partner |  |
| 30 | The Postmaster's Treads (13391) | 11.3 |  |  | 2.3 | 13.6 | 13.6 | 13.1 | set partner |  |
| 32 | Ghostweave Boots (254129) | 12.9 |  |  |  | 12.9 | 12.9 | 13.2 | guide |  |
| 35 | Devout Sandals (16691) | 7.3 |  |  | 4.4 | 11.7 | 11.7 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Stormcloth Boots (10039) | 5.8 |  |  |  | 5.8 | 5.8 | 6.1 | unvalued: set not in the sim |  |

## finger (30 of 627 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 25.7 |  |  |  | 25.7 | 25.7 | 10.7 | top | yes |
| 2 | Channeler's Ring (272406) | 23.3 |  |  |  | 23.3 | 23.3 | 10.1 | top, current | yes |
| 3 | Rune Band of Wizardry (22339) | 22.4 |  |  |  | 22.4 | 22.4 | 10.0 | top, current |  |
| 4 | Warden's Signet of Brilliance (275982) | 19.5 |  |  |  | 19.5 | 19.5 | 20.3 | top, guide |  |
| 5 | Don Julio's Band (19325) | 20.0 |  |  |  | 20.0 | 20.0 | 7.3 | top |  |
| 6 | Gloomrunner's Ring (278426) | 19.3 |  |  |  | 19.3 | 19.3 | 0.0 | top |  |
| 7 | Flaming Band of Intellect (12926, suffix 176) | 18.9 |  |  |  | 18.9 | 18.9 | 19.3 | top, guide |  |
| 8 | Watcher's Signet of Brilliance (275977) | 18.0 |  |  |  | 18.0 | 18.0 | 18.8 | top |  |
| 9 | Songstone of Ironforge (12543) | 18.0 |  |  |  | 18.0 | 18.0 | 18.5 | top, guide |  |
| 10 | Ring of Demonic Guile (18314) | 16.5 |  |  |  | 16.5 | 16.5 | 3.0 | top, guide |  |
| 11 | Maiden's Circle (13001) | 15.6 |  |  |  | 15.6 | 15.6 | 15.8 | top, guide |  |
| 12 | Don Mauricio's Band of Domination (22433) | 15.1 |  |  |  | 15.1 | 15.1 | 15.7 | top, guide |  |
| 13 | Dragonslayer's Signet (18403) | 15.2 |  |  |  | 15.2 | 15.2 | 15.2 | top |  |
| 14 | Don Rodrigo's Band (21563) | 14.5 |  |  |  | 14.5 | 14.5 | 15.1 | top |  |
| 15 | Venomvessel Ring (280015) | 15.0 |  |  |  | 15.0 | 15.0 | 0.7 | top |  |
| 16 | Tracker's Signet of Brilliance (275973) | 14.4 |  |  |  | 14.4 | 14.4 | 15.0 | top |  |
| 17 | Jereman's Bauble (275738) | 14.7 |  |  |  | 14.7 | 14.7 | 14.5 | top, guide |  |
| 18 | Ring of Violet Diamonds (278921) | 13.9 |  |  |  | 13.9 | 13.9 | 14.6 | top |  |
| 19 | Band of the Damned (276073) | 14.6 |  |  |  | 14.6 | 14.6 | 14.4 | top, guide |  |
| 20 | The Postmaster's Seal (13392) | 11.5 |  |  | 2.3 | 13.8 | 13.8 | 13.8 | top |  |
| 21 | Initiate's Signet of Brilliance (275969) | 12.9 |  |  |  | 12.9 | 12.9 | 13.4 | top |  |
| 29 | Ring of Feral Hunger (279512) | 12.2 |  |  |  | 12.2 | 12.2 | 12.2 | top |  |
| 30 | Votive Ring (278519) | 11.8 |  |  |  | 11.8 | 11.8 | 11.5 | top |  |
| 31 | Blood of the Martyr (17045) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 32 | Deep Rooted Ring (19109) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | top |  |
| 33 | Lorekeeper's Ring (19522) | 11.1 |  |  |  | 11.1 | 11.1 | 11.5 | top |  |
| 36 | Seal of Rivendare (13345) | 10.5 |  |  |  | 10.5 | 10.5 | 10.0 | guide |  |
| 56 | Signet of the Soulless Rider (284102) | 7.3 |  |  |  | 7.3 | 7.3 | 0.7 | unvalued: set not in the sim |  |
| 118 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 158 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (63 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 7.1 | 9.2 |  |  | 16.3 | 16.3 | 16.4 | top, current |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 3 | Prism of Duality (278304) | 15.5 |  |  |  | 15.5 | 15.5 | 0.0 | top | yes |
| 4 | Weakness Analyzer (272438) | 13.1 | 1.0 |  |  | 14.2 | 14.2 | 14.8 | top, guide |  |
| 5 | Smolderweb's Eye (13213) | 12.9 |  |  |  | 12.9 | 12.9 | 0.0 | top, guide |  |
| 6 | Blackhand's Breadth (13965) | 7.1 | 4.6 |  |  | 11.7 | 11.7 | 11.9 | top |  |
| 7 | Briarwood Reed (12930) | 10.9 |  |  |  | 10.9 | 10.9 | 11.5 | top, guide |  |
| 8 | Cleansed Vilebranch Icon (270276) | 9.4 |  |  |  | 9.4 | 9.4 | 9.8 | top, guide |  |
| 9 | Bolt's Charged Eyeball (280032) | 0.0 | 9.1 |  |  | 9.1 | 9.1 | 9.1 | top |  |
| 10 | Cleansed Vilebranch Medallion (270275) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 8.0 |  |  |  | 8.0 | 8.0 | 8.4 | top, guide |  |
| 12 | Draconic Infused Emblem (22268) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | top, guide |  |
| 13 | Barov Peasant Caller (14023) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 14 | Cannonball Runner (13382) | 6.4 |  |  |  | 6.4 | 6.4 | 0.0 | top, unvalued: unmodelled use |  |
| 15 | Serenity Field (272439) | 5.1 | -0.1 |  |  | 5.0 | 5.0 | 5.3 | top |  |
| 16 | Everlook Delivery Bot (274760) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 17 | Uther's Strength (11302) | 4.4 |  |  |  | 4.4 | 4.4 | 4.6 | top |  |
| 18 | Second Wind (11819) | 3.6 | -0.5 |  |  | 3.2 | 3.2 | 3.3 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | top |  |
| 20 | Everlook Pathcarver (274759) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top |  |
| 21 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | top |  |
| 22 | Shard of the Scale (17064) | 2.3 |  |  |  | 2.3 | 2.3 | 1.8 | top |  |
| 23 | Royal Seal of Eldre'Thalas (18468) | 2.1 |  |  |  | 2.1 | 2.1 | 2.0 | top |  |
| 24 | Scalding Flamehoof (280074) | 1.5 |  |  |  | 1.5 | 1.5 | 1.2 | top |  |
| 28 | Ankh of Life (1713) | 1.2 |  |  |  | 1.2 | 1.2 | 0.9 | unvalued: unmodelled use |  |
| 31 | Thunderbrew's Boot Flask (744) | 0.8 |  |  |  | 0.8 | 0.8 | 0.6 | unvalued: unmodelled use |  |
| 34 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 80 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 95 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 99 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (35 of 621 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Elemental Mage Staff (944) | 86.3 |  |  |  | 86.3 | 86.3 | 89.2 | top, top two-hand, current |  |
| 2 | Ironbark Staff (20069) | 82.5 |  |  |  | 82.5 | 82.5 | 85.5 | top, top two-hand |  |
| 3 | Dream's Divide (279513) | 81.2 |  |  |  | 81.2 | 81.2 | 71.4 | top, top one-hand | yes |
| 4 | Eventide Blade (278221) | 75.7 |  |  |  | 75.7 | 75.7 | 79.4 | top, top one-hand |  |
| 5 | Soulrip Staff (278229) | 75.7 |  |  |  | 75.7 | 75.7 | 77.8 | top, top two-hand |  |
| 6 | Sageclaw (20070) | 71.3 |  |  |  | 71.3 | 71.3 | 74.8 | top, top one-hand, guide |  |
| 7 | Headmaster's Charge (13937) | 67.6 | 4.0 |  |  | 71.6 | 71.6 | 74.5 | top, top two-hand, guide |  |
| 8 | Staff of Sorrow (280082) | 73.6 |  |  |  | 73.6 | 73.6 | 55.6 | top, top two-hand, guide |  |
| 9 | Lord Valthalak's Staff of Command (22335) | 71.2 |  |  |  | 71.2 | 71.2 | 60.0 | top, top two-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 68.2 |  |  |  | 68.2 | 68.2 | 70.2 | top, top two-hand, guide |  |
| 11 | Rod of the Ogre Magi (18534) | 66.2 |  |  |  | 66.2 | 66.2 | 67.9 | top, top two-hand, guide |  |
| 12 | Stoneflower Staff (18353) | 64.8 |  |  |  | 64.8 | 64.8 | 66.4 | top, top two-hand, guide |  |
| 13 | Wit's Edge (276632) | 62.4 |  |  |  | 62.4 | 62.4 | 65.5 | top, top one-hand, guide |  |
| 14 | Witchblade (13964) | 60.6 |  |  |  | 60.6 | 60.6 | 63.3 | top, top one-hand, guide |  |
| 15 | Crackling Staff (19102) | 60.9 |  |  |  | 60.9 | 60.9 | 62.5 | top, top two-hand |  |
| 16 | Trindlehaven Staff (13161) | 59.3 |  |  |  | 59.3 | 59.3 | 60.5 | top, top two-hand |  |
| 17 | Grove Subjugator's Blade (287034) | 55.7 |  |  |  | 55.7 | 55.7 | 58.7 | top, top one-hand, guide |  |
| 18 | Flarethorn (22266) | 55.9 |  |  |  | 55.9 | 55.9 | 58.5 | top, top one-hand, guide |  |
| 19 | Blade of Eternal Darkness (17780) | 45.2 | 10.9 |  |  | 56.1 | 56.1 | 58.5 | top, top one-hand |  |
| 20 | Clever Expeditionary's Spellblade (271928) | 56.0 |  |  |  | 56.0 | 56.0 | 58.1 | top, top one-hand, guide |  |
| 21 | Dancing Sliver (15854) | 55.7 |  |  |  | 55.7 | 55.7 | 57.0 | top |  |
| 25 | Blade of Necromancy (22332) | 52.5 |  |  |  | 52.5 | 52.5 | 55.2 | top one-hand |  |
| 26 | Arbiter's Blade (11784) | 54.2 |  |  |  | 54.2 | 54.2 | 47.2 | top one-hand, guide |  |
| 29 | Spire of the Stoneshaper (12532) | 51.4 |  |  |  | 51.4 | 51.4 | 53.0 | unvalued: unmodelled use |  |
| 80 | Ironwood Blade (279259) | 12.9 |  |  |  | 12.9 | 12.9 | 0.0 | guide |  |
| 105 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 107 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 111 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 112 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 115 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 116 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 150 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 195 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (25 of 569 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Fiery Arcana (19311) | 24.9 |  |  |  | 24.9 | 24.9 | 26.2 | top, guide | yes |
| 2 | Therazane's Touch (19315) | 21.1 |  |  |  | 21.1 | 21.1 | 22.3 | top |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 19.1 |  |  |  | 19.1 | 19.1 | 19.0 | top, unvalued: unmodelled use |  |
| 4 | Obsidian Bauble (18316) | 17.0 |  |  |  | 17.0 | 17.0 | 17.2 | top, guide |  |
| 5 | Scepter of Interminable Focus (22329) | 16.5 |  |  |  | 16.5 | 16.5 | 9.7 | top, guide |  |
| 6 | High Councillor's Scepter of Fiery Wrath (15941, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 7 | Master's Rod of Fiery Wrath (15942, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 8 | Eternal Rod of Fiery Wrath (15989, suffix 1890) | 15.5 |  |  |  | 15.5 | 15.5 | 16.3 | top |  |
| 9 | Spirit of Aquementas (11904) | 15.3 |  |  |  | 15.3 | 15.3 | 16.1 | top, guide |  |
| 10 | Tome of the Lost (22253) | 15.1 |  |  |  | 15.1 | 15.1 | 15.4 | top, guide |  |
| 11 | Drakestone of Fiery Wrath (10796, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 12 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 13 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 14 | Elegant Scepter of Fiery Wrath (15940, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 15 | Bonecaster's Star of Fiery Wrath (15986, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 16 | Astral Orb of Fiery Wrath (15987, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 17 | Resplendent Orb of Fiery Wrath (15988, suffix 1889) | 14.1 |  |  |  | 14.1 | 14.1 | 14.9 | top |  |
| 18 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 19 | Opulent Scepter of Fiery Wrath (15984, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 20 | Arachnidian Branch of Fiery Wrath (15985, suffix 1888) | 13.5 |  |  |  | 13.5 | 13.5 | 14.2 | top |  |
| 21 | Abjurer's Crystal of Fiery Wrath (9944, suffix 1887) | 12.8 |  |  |  | 12.8 | 12.8 | 13.5 | top |  |
| 35 | Penelope's Rose (15805) | 9.1 |  |  |  | 9.1 | 9.1 | 8.6 | guide |  |
| 46 | Book of the Dead (13353) | 5.1 |  |  |  | 5.1 | 5.1 | 4.1 | unvalued: unmodelled use |  |
| 55 | Lapidis Tankard of Tidesippe (4696) | 2.9 |  |  |  | 2.9 | 2.9 | 2.3 | unvalued: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 11.4 |  |  |  | 11.4 | 11.4 | 11.6 | top |  |
| 2 | Bonecreeper Stylus (13938) | 9.4 |  |  |  | 9.4 | 9.4 | 9.6 | top, guide |  |
| 3 | Pyric Caduceus (11748) | 9.0 |  |  |  | 9.0 | 9.0 | 9.4 | top, guide |  |
| 4 | Lunar Wand of Fiery Wrath (15283, suffix 1883) | 8.8 |  |  |  | 8.8 | 8.8 | 9.2 | top |  |
| 5 | Sorrow's Reflection (278667) | 8.7 |  |  |  | 8.7 | 8.7 | 9.0 | top |  |
| 6 | Oblivion's Touch (18761) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.0 |  |  |  | 8.0 | 8.0 | 8.4 | top, current | yes |
| 8 | Glowstar Rod of Fiery Wrath (15281, suffix 1882) | 7.4 |  |  |  | 7.4 | 7.4 | 7.8 | top |  |
| 9 | Dragon Finger of Fiery Wrath (15282, suffix 1882) | 7.4 |  |  |  | 7.4 | 7.4 | 7.8 | top |  |
| 10 | Felflick's Fire Flicker (275837) | 7.3 |  |  |  | 7.3 | 7.3 | 7.7 | top, guide |  |
| 11 | Ivory Wand of Fiery Wrath (15279, suffix 1881) | 6.7 |  |  |  | 6.7 | 6.7 | 7.1 | top |  |
| 12 | Wizard's Hand of Fiery Wrath (15280, suffix 1881) | 6.7 |  |  |  | 6.7 | 6.7 | 7.1 | top |  |
| 13 | Lethtendris's Wand (18301) | 6.6 |  |  |  | 6.6 | 6.6 | 6.9 | top |  |
| 14 | Greater Eternal Wand (249237) | 6.6 |  |  |  | 6.6 | 6.6 | 6.9 | top |  |
| 15 | Satyr's Touch (287036) | 6.4 |  |  |  | 6.4 | 6.4 | 0.0 | top, guide |  |
| 16 | Lesser Eternal Wand (249232) | 5.8 |  |  |  | 5.8 | 5.8 | 6.1 | top |  |
| 17 | Torch of Light (279246) | 5.4 |  |  |  | 5.4 | 5.4 | 5.4 | top, guide |  |
| 18 | Wand of Pale Light (278305) | 5.1 |  |  |  | 5.1 | 5.1 | 5.4 | top |  |
| 19 | Tidesong Wand (276735) | 4.7 |  |  |  | 4.7 | 4.7 | 4.6 | top |  |
| 20 | Sparklance Wand (280031) | 4.3 |  |  |  | 4.3 | 4.3 | 4.3 | top |  |
| 21 | Wand of Eternal Light (22254) | 4.3 |  |  |  | 4.3 | 4.3 | 4.0 | top |  |

